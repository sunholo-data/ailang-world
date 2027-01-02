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
	"path/filepath"
	"sort"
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
func callStdioMCP(ctx context.Context, cfg *Config, toolName string, args map[string]any, secrets []ResolvedSecret) (string, []CapturedArtifact, error) {
	timeout := defaultCallTimeout
	if cfg.TimeoutMS > 0 {
		timeout = time.Duration(cfg.TimeoutMS) * time.Millisecond
	}
	callCtx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()

	browserWS, err := newBrowserSessionWorkspace(cfg)
	if err != nil {
		return "", nil, err
	}
	defer browserWS.Cleanup()

	argv := cfg.Command
	env := buildStdioConnectorEnv(cfg, secrets)
	if browserWS != nil {
		argv = browserWS.commandWithIsolation(cfg.Command)
		env = browserWS.applyEnvOverrides(env)
	}
	cmd := exec.CommandContext(callCtx, argv[0], argv[1:]...)
	cmd.Env = env
	if browserWS != nil {
		cmd.Dir = browserWS.outputDir
	}

	stdin, err := cmd.StdinPipe()
	if err != nil {
		return "", nil, fmt.Errorf("connector %s: stdin pipe: %w", cfg.Name, err)
	}
	stdout, err := cmd.StdoutPipe()
	if err != nil {
		return "", nil, fmt.Errorf("connector %s: stdout pipe: %w", cfg.Name, err)
	}
	var stderrBuf bytes.Buffer
	cmd.Stderr = &limitedWriter{w: &stderrBuf, limit: 64 << 10}

	if err := cmd.Start(); err != nil {
		return "", nil, fmt.Errorf("connector %s: start %q: %s", cfg.Name, cfg.Command[0], Redact(err.Error(), secrets))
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
		return "", nil, fmt.Errorf("connector %s: send initialize: %s", cfg.Name, Redact(err.Error(), secrets))
	}
	initResp, err := readResp("1")
	if err != nil {
		return "", nil, fmt.Errorf("connector %s: initialize: %s", cfg.Name, Redact(err.Error(), secrets))
	}
	if initResp.Error != nil {
		return "", nil, fmt.Errorf("connector %s: initialize error %d: %s", cfg.Name, initResp.Error.Code, Redact(initResp.Error.Message, secrets))
	}
	_ = send(rpcRequest{JSONRPC: "2.0", Method: "notifications/initialized"})

	var before map[string]outputDirEntry
	if browserWS != nil {
		before = browserWS.snapshotOutputDir()
	}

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
		return "", nil, fmt.Errorf("connector %s: send tools/call: %s", cfg.Name, Redact(err.Error(), secrets))
	}
	callResp, err := readResp("2")
	if err != nil {
		return "", nil, fmt.Errorf("connector %s/%s: %s", cfg.Name, toolName, Redact(err.Error(), secrets))
	}
	if callResp.Error != nil {
		return "", nil, fmt.Errorf("connector %s/%s error %d: %s", cfg.Name, toolName, callResp.Error.Code, Redact(callResp.Error.Message, secrets))
	}
	if len(callResp.Result) == 0 {
		return "", nil, errors.New("connector returned empty result")
	}
	if err := checkMCPToolResultError(cfg.Name, toolName, callResp.Result, secrets); err != nil {
		return "", nil, err
	}
	redacted := Redact(string(callResp.Result), secrets)
	var artifacts []CapturedArtifact
	if browserWS != nil {
		artifacts = browserWS.collectNewArtifacts(before, redacted)
	}
	return redacted, artifacts, nil
}

// buildStdioConnectorEnv builds the minimal environment for a stdio MCP server:
// core POSIX vars with cfg.Command[0]'s directory and standard Homebrew/local
// bins on PATH (so `#!/usr/bin/env node` inside nvm/Homebrew npx works under
// launchd), plus validated non-secret cfg.Env entries and resolved secrets.
func buildStdioConnectorEnv(cfg *Config, secrets []ResolvedSecret) []string {
	env := buildConnectorEnv(nil)
	var extraDirs []string
	if cfg != nil && len(cfg.Command) > 0 && filepath.IsAbs(cfg.Command[0]) {
		extraDirs = append(extraDirs, filepath.Dir(cfg.Command[0]))
	}
	if home := strings.TrimSpace(os.Getenv("HOME")); home != "" {
		extraDirs = append(extraDirs, filepath.Join(home, ".local", "bin"), filepath.Join(home, ".ailang", "bin"))
	}
	extraDirs = append(extraDirs, "/opt/homebrew/bin", "/usr/local/bin")
	env = augmentEnvPath(env, extraDirs)
	if cfg != nil && len(cfg.Env) > 0 {
		keys := make([]string, 0, len(cfg.Env))
		for k := range cfg.Env {
			keys = append(keys, k)
		}
		sort.Strings(keys)
		for _, k := range keys {
			env = append(env, k+"="+cfg.Env[k])
		}
	}
	for _, s := range secrets {
		env = append(env, s.EnvName+"="+string(s.Value))
	}
	return env
}

func augmentEnvPath(env []string, prepend []string) []string {
	idx := -1
	cur := ""
	for i, kv := range env {
		if strings.HasPrefix(kv, "PATH=") {
			idx = i
			cur = strings.TrimPrefix(kv, "PATH=")
			break
		}
	}
	seen := make(map[string]struct{})
	var parts []string
	add := func(d string) {
		d = strings.TrimSpace(d)
		if d == "" {
			return
		}
		if _, ok := seen[d]; ok {
			return
		}
		seen[d] = struct{}{}
		parts = append(parts, d)
	}
	for _, d := range prepend {
		add(d)
	}
	for _, d := range filepath.SplitList(cur) {
		add(d)
	}
	joined := "PATH=" + strings.Join(parts, string(os.PathListSeparator))
	if idx >= 0 {
		env[idx] = joined
		return env
	}
	return append(env, joined)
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
