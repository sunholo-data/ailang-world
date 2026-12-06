package connector

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"strings"
	"time"
)

const (
	defaultCallTimeout = 15 * time.Second
	maxResponseBytes   = 2 << 20 // 2 MiB
)

type rpcRequest struct {
	JSONRPC string `json:"jsonrpc"`
	ID      any    `json:"id,omitempty"`
	Method  string `json:"method"`
	Params  any    `json:"params,omitempty"`
}

type rpcResponse struct {
	JSONRPC string          `json:"jsonrpc"`
	ID      json.RawMessage `json:"id"`
	Result  json.RawMessage `json:"result,omitempty"`
	Error   *rpcError       `json:"error,omitempty"`
}

type rpcError struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
}

// callStdioMCP invokes a single tool call against a stdio MCP server in a
// minimal allowlisted environment containing only core POSIX vars plus the
// connector's resolved secrets. All output and error strings are redacted.
func callStdioMCP(ctx context.Context, cfg *Config, toolName string, args map[string]any, secrets []ResolvedSecret) (string, error) {
	timeout := defaultCallTimeout
	if cfg.TimeoutMS > 0 {
		timeout = time.Duration(cfg.TimeoutMS) * time.Millisecond
	}
	callCtx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()

	cmd := exec.CommandContext(callCtx, cfg.Command[0], cfg.Command[1:]...)
	cmd.Env = buildConnectorEnv(secrets)

	stdin, err := cmd.StdinPipe()
	if err != nil {
		return "", fmt.Errorf("connector %s: stdin pipe: %w", cfg.Name, err)
	}
	stdout, err := cmd.StdoutPipe()
	if err != nil {
		return "", fmt.Errorf("connector %s: stdout pipe: %w", cfg.Name, err)
	}
	var stderrBuf bytes.Buffer
	cmd.Stderr = &limitedWriter{w: &stderrBuf, limit: 64 << 10}

	if err := cmd.Start(); err != nil {
		return "", fmt.Errorf("connector %s: start %q: %s", cfg.Name, cfg.Command[0], Redact(err.Error(), secrets))
	}
	defer func() {
		_ = stdin.Close()
		if cmd.Process != nil {
			_ = cmd.Process.Kill()
		}
		_ = cmd.Wait()
	}()

	reader := bufio.NewReader(io.LimitReader(stdout, maxResponseBytes))
	send := func(req rpcRequest) error {
		b, err := json.Marshal(req)
		if err != nil {
			return err
		}
		_, err = stdin.Write(append(b, '\n'))
		return err
	}
	readResp := func(wantID string) (*rpcResponse, error) {
		for {
			line, err := reader.ReadBytes('\n')
			if err != nil {
				detail := strings.TrimSpace(Redact(stderrBuf.String(), secrets))
				if detail != "" {
					return nil, fmt.Errorf("read response: %w (stderr: %s)", err, detail)
				}
				return nil, fmt.Errorf("read response: %w", err)
			}
			trimmed := bytes.TrimSpace(line)
			if len(trimmed) == 0 {
				continue
			}
			var resp rpcResponse
			if err := json.Unmarshal(trimmed, &resp); err != nil {
				continue // ignore non-JSON log lines on stdout
			}
			if len(resp.ID) == 0 {
				continue // notification
			}
			if strings.TrimSpace(string(resp.ID)) == wantID {
				return &resp, nil
			}
		}
	}

	// 1. MCP initialize handshake
	if err := send(rpcRequest{
		JSONRPC: "2.0",
		ID:      1,
		Method:  "initialize",
		Params: map[string]any{
			"protocolVersion": "2024-11-05",
			"capabilities":    map[string]any{},
			"clientInfo":      map[string]any{"name": "ailang-world-connector", "version": "1.0.0"},
		},
	}); err != nil {
		return "", fmt.Errorf("connector %s: send initialize: %s", cfg.Name, Redact(err.Error(), secrets))
	}
	initResp, err := readResp("1")
	if err != nil {
		return "", fmt.Errorf("connector %s: initialize: %s", cfg.Name, Redact(err.Error(), secrets))
	}
	if initResp.Error != nil {
		return "", fmt.Errorf("connector %s: initialize error %d: %s", cfg.Name, initResp.Error.Code, Redact(initResp.Error.Message, secrets))
	}
	_ = send(rpcRequest{JSONRPC: "2.0", Method: "notifications/initialized"})

	// 2. tools/call
	if err := send(rpcRequest{
		JSONRPC: "2.0",
		ID:      2,
		Method:  "tools/call",
		Params: map[string]any{
			"name":      toolName,
			"arguments": args,
		},
	}); err != nil {
		return "", fmt.Errorf("connector %s: send tools/call: %s", cfg.Name, Redact(err.Error(), secrets))
	}
	callResp, err := readResp("2")
	if err != nil {
		return "", fmt.Errorf("connector %s/%s: %s", cfg.Name, toolName, Redact(err.Error(), secrets))
	}
	if callResp.Error != nil {
		return "", fmt.Errorf("connector %s/%s error %d: %s", cfg.Name, toolName, callResp.Error.Code, Redact(callResp.Error.Message, secrets))
	}
	if len(callResp.Result) == 0 {
		return "", errors.New("connector returned empty result")
	}
	return Redact(string(callResp.Result), secrets), nil
}

// buildConnectorEnv constructs a minimal allowlisted environment for a host
// connector subprocess — never inheriting ambient daemon API keys.
func buildConnectorEnv(secrets []ResolvedSecret) []string {
	baseKeys := []string{"PATH", "HOME", "USER", "TMPDIR", "LANG", "LC_ALL"}
	env := make([]string, 0, len(baseKeys)+len(secrets))
	for _, k := range baseKeys {
		if v := os.Getenv(k); v != "" {
			env = append(env, k+"="+v)
		}
	}
	for _, s := range secrets {
		env = append(env, s.EnvName+"="+string(s.Value))
	}
	return env
}

type limitedWriter struct {
	w     *bytes.Buffer
	limit int
}

func (l *limitedWriter) Write(p []byte) (int, error) {
	if l.w.Len() >= l.limit {
		return len(p), nil
	}
	rem := l.limit - l.w.Len()
	if len(p) > rem {
		p = p[:rem]
	}
	_, _ = l.w.Write(p)
	return len(p), nil
}
