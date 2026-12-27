package connector

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"mime"
	"net/http"
	"os/exec"
	"sort"
	"strings"
	"time"
)

// UpstreamTool describes one tool returned by an MCP server's `tools/list`.
type UpstreamTool struct {
	Name       string   `json:"name"`
	Properties []string `json:"properties"`
	Required   []string `json:"required"`
}

// Live contract status constants matching host/connector/contract.ail.
const (
	ContractStatusOK              = "ok"
	ContractStatusMismatch        = "mismatch"
	ContractStatusUnreachable     = "unreachable"
	ContractStatusUnauthenticated = "unauthenticated"
	ContractStatusNotRecorded     = "not_recorded"
)

// ListToolsError distinguishes transport/connectivity failures ("unreachable")
// from authentication/authorization failures ("unauthenticated") during live
// `tools/list` probing. Detail is always redacted against all secrets.
type ListToolsError struct {
	Kind   string // ContractStatusUnreachable | ContractStatusUnauthenticated
	Detail string
}

func (e *ListToolsError) Error() string {
	return fmt.Sprintf("%s: %s", e.Kind, e.Detail)
}

type mcpToolsListResult struct {
	Tools []struct {
		Name        string `json:"name"`
		InputSchema struct {
			Properties map[string]any `json:"properties"`
			Required   []string       `json:"required"`
		} `json:"inputSchema"`
	} `json:"tools"`
}

func parseMCPToolsListResult(raw json.RawMessage) ([]UpstreamTool, error) {
	var parsed mcpToolsListResult
	if err := json.Unmarshal(raw, &parsed); err != nil {
		return nil, err
	}
	out := make([]UpstreamTool, 0, len(parsed.Tools))
	for _, t := range parsed.Tools {
		name := strings.TrimSpace(t.Name)
		if name == "" {
			continue
		}
		props := make([]string, 0, len(t.InputSchema.Properties))
		for k := range t.InputSchema.Properties {
			props = append(props, k)
		}
		sort.Strings(props)
		reqs := make([]string, 0, len(t.InputSchema.Required))
		for _, r := range t.InputSchema.Required {
			if tr := strings.TrimSpace(r); tr != "" {
				reqs = append(reqs, tr)
			}
		}
		sort.Strings(reqs)
		out = append(out, UpstreamTool{
			Name:       name,
			Properties: props,
			Required:   reqs,
		})
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Name < out[j].Name })
	return out, nil
}

// ListTools performs a read-only MCP `tools/list` query against a stdio or
// Streamable HTTP connector, returning its advertised tool names and argument
// schemas. Never mutates upstream state and redacts all secrets from errors.
func ListTools(ctx context.Context, cfg *Config, secrets []ResolvedSecret, rt http.RoundTripper) ([]UpstreamTool, error) {
	if cfg == nil {
		return nil, &ListToolsError{Kind: ContractStatusUnreachable, Detail: "nil connector config"}
	}
	switch cfg.Transport {
	case TransportHTTP:
		return listHTTPTools(ctx, cfg, secrets, rt)
	case TransportStdio:
		return listStdioTools(ctx, cfg, secrets)
	default:
		return nil, &ListToolsError{Kind: ContractStatusUnreachable, Detail: fmt.Sprintf("transport %q does not support MCP tools/list", cfg.Transport)}
	}
}

func listHTTPTools(ctx context.Context, cfg *Config, secrets []ResolvedSecret, rt http.RoundTripper) ([]UpstreamTool, error) {
	targetURL, err := validateHTTPConnectorURL(cfg.URL)
	if err != nil {
		return nil, &ListToolsError{Kind: ContractStatusUnreachable, Detail: err.Error()}
	}
	timeout := defaultCallTimeout
	if cfg.TimeoutMS > 0 {
		timeout = time.Duration(cfg.TimeoutMS) * time.Millisecond
	}
	callCtx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()

	client := &http.Client{
		Transport: rt,
		CheckRedirect: func(*http.Request, []*http.Request) error {
			return http.ErrUseLastResponse
		},
	}

	sendRPC := func(id int, method string, params any, sessionID string) (*rpcResponse, string, error) {
		payload := rpcRequest{
			JSONRPC: "2.0",
			ID:      id,
			Method:  method,
			Params:  params,
		}
		rawReq, err := json.Marshal(payload)
		if err != nil {
			return nil, "", &ListToolsError{Kind: ContractStatusUnreachable, Detail: Redact(err.Error(), secrets)}
		}
		req, err := http.NewRequestWithContext(callCtx, http.MethodPost, targetURL, bytes.NewReader(rawReq))
		if err != nil {
			return nil, "", &ListToolsError{Kind: ContractStatusUnreachable, Detail: Redact(err.Error(), secrets)}
		}
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("Accept", "application/json, text/event-stream")
		if sessionID != "" {
			req.Header.Set("Mcp-Session-Id", sessionID)
		}
		injectHTTPHeaders(req, cfg.Headers, secrets)

		resp, err := client.Do(req)
		if err != nil {
			return nil, "", &ListToolsError{Kind: ContractStatusUnreachable, Detail: Redact(err.Error(), secrets)}
		}
		defer resp.Body.Close()

		body, err := io.ReadAll(io.LimitReader(resp.Body, maxResponseBytes+1))
		if err != nil {
			return nil, "", &ListToolsError{Kind: ContractStatusUnreachable, Detail: Redact(err.Error(), secrets)}
		}
		if len(body) > maxResponseBytes {
			return nil, "", &ListToolsError{Kind: ContractStatusUnreachable, Detail: fmt.Sprintf("response exceeded %d bytes", maxResponseBytes)}
		}
		if resp.StatusCode == http.StatusUnauthorized || resp.StatusCode == http.StatusForbidden {
			snippet := boundUTF8Error(strings.TrimSpace(Redact(string(body), secrets)), maxHTTPErrorSnippetBytes)
			if snippet != "" {
				return nil, "", &ListToolsError{Kind: ContractStatusUnauthenticated, Detail: fmt.Sprintf("HTTP %d: %s", resp.StatusCode, snippet)}
			}
			return nil, "", &ListToolsError{Kind: ContractStatusUnauthenticated, Detail: fmt.Sprintf("HTTP %d", resp.StatusCode)}
		}
		if resp.StatusCode < 200 || resp.StatusCode >= 300 {
			snippet := boundUTF8Error(strings.TrimSpace(Redact(string(body), secrets)), maxHTTPErrorSnippetBytes)
			if snippet != "" {
				return nil, "", &ListToolsError{Kind: ContractStatusUnreachable, Detail: fmt.Sprintf("HTTP %d: %s", resp.StatusCode, snippet)}
			}
			return nil, "", &ListToolsError{Kind: ContractStatusUnreachable, Detail: fmt.Sprintf("HTTP %d", resp.StatusCode)}
		}

		nextSession := strings.TrimSpace(resp.Header.Get("Mcp-Session-Id"))
		if nextSession == "" {
			nextSession = sessionID
		}
		mediaType, _, _ := mime.ParseMediaType(resp.Header.Get("Content-Type"))
		var rpcResp *rpcResponse
		switch strings.ToLower(mediaType) {
		case "text/event-stream":
			rpcResp, err = parseStreamableHTTPSSE(body, fmt.Sprintf("%d", id))
			if err != nil {
				return nil, nextSession, &ListToolsError{Kind: ContractStatusUnreachable, Detail: Redact(err.Error(), secrets)}
			}
		default:
			var parsed rpcResponse
			if err := json.Unmarshal(bytes.TrimSpace(body), &parsed); err != nil {
				return nil, nextSession, &ListToolsError{Kind: ContractStatusUnreachable, Detail: Redact(err.Error(), secrets)}
			}
			rpcResp = &parsed
		}
		if rpcResp.Error != nil {
			msg := Redact(rpcResp.Error.Message, secrets)
			kind := ContractStatusUnreachable
			if looksLikeAuthError(msg) {
				kind = ContractStatusUnauthenticated
			}
			return nil, nextSession, &ListToolsError{Kind: kind, Detail: fmt.Sprintf("JSON-RPC error %d: %s", rpcResp.Error.Code, msg)}
		}
		return rpcResp, nextSession, nil
	}

	// Best-effort initialize to obtain any Mcp-Session-Id for stateful HTTP MCP servers.
	sessionID := ""
	if _, sid, initErr := sendRPC(1, "initialize", map[string]any{
		"protocolVersion": "2024-11-05",
		"capabilities":    map[string]any{},
		"clientInfo":      map[string]any{"name": "ailang-world-doctor", "version": "1.0.0"},
	}, ""); initErr != nil {
		var lerr *ListToolsError
		if errors.As(initErr, &lerr) && lerr.Kind == ContractStatusUnauthenticated {
			return nil, initErr
		}
		// Some stateless servers reject initialize or only accept tools/list; try tools/list next.
	} else {
		sessionID = sid
	}

	listResp, _, err := sendRPC(2, "tools/list", map[string]any{}, sessionID)
	if err != nil {
		return nil, err
	}
	if len(listResp.Result) == 0 {
		return nil, &ListToolsError{Kind: ContractStatusUnreachable, Detail: "empty tools/list result"}
	}
	tools, err := parseMCPToolsListResult(listResp.Result)
	if err != nil {
		return nil, &ListToolsError{Kind: ContractStatusUnreachable, Detail: Redact(err.Error(), secrets)}
	}
	return tools, nil
}

func listStdioTools(ctx context.Context, cfg *Config, secrets []ResolvedSecret) ([]UpstreamTool, error) {
	timeout := defaultCallTimeout
	if cfg.TimeoutMS > 0 {
		timeout = time.Duration(cfg.TimeoutMS) * time.Millisecond
	}
	callCtx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()

	cmd := exec.CommandContext(callCtx, cfg.Command[0], cfg.Command[1:]...)
	cmd.Env = buildStdioConnectorEnv(cfg, secrets)

	stdin, err := cmd.StdinPipe()
	if err != nil {
		return nil, &ListToolsError{Kind: ContractStatusUnreachable, Detail: err.Error()}
	}
	stdout, err := cmd.StdoutPipe()
	if err != nil {
		return nil, &ListToolsError{Kind: ContractStatusUnreachable, Detail: err.Error()}
	}
	var stderrBuf bytes.Buffer
	cmd.Stderr = &limitedWriter{w: &stderrBuf, limit: 64 << 10}

	if err := cmd.Start(); err != nil {
		return nil, &ListToolsError{Kind: ContractStatusUnreachable, Detail: fmt.Sprintf("start %q: %s", cfg.Command[0], Redact(err.Error(), secrets))}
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
				kind := ContractStatusUnreachable
				if looksLikeAuthError(detail) {
					kind = ContractStatusUnauthenticated
				}
				if detail != "" {
					return nil, &ListToolsError{Kind: kind, Detail: fmt.Sprintf("read response: %v (stderr: %s)", err, boundUTF8Error(detail, maxMCPErrorMessageBytes))}
				}
				return nil, &ListToolsError{Kind: kind, Detail: fmt.Sprintf("read response: %v", err)}
			}
			trimmed := bytes.TrimSpace(line)
			if len(trimmed) == 0 {
				continue
			}
			var resp rpcResponse
			if err := json.Unmarshal(trimmed, &resp); err != nil {
				continue
			}
			if len(resp.ID) == 0 {
				continue
			}
			if strings.TrimSpace(string(resp.ID)) == wantID {
				return &resp, nil
			}
		}
	}

	if err := send(rpcRequest{
		JSONRPC: "2.0",
		ID:      1,
		Method:  "initialize",
		Params: map[string]any{
			"protocolVersion": "2024-11-05",
			"capabilities":    map[string]any{},
			"clientInfo":      map[string]any{"name": "ailang-world-doctor", "version": "1.0.0"},
		},
	}); err != nil {
		return nil, &ListToolsError{Kind: ContractStatusUnreachable, Detail: Redact(err.Error(), secrets)}
	}
	initResp, err := readResp("1")
	if err != nil {
		return nil, err
	}
	if initResp.Error != nil {
		msg := Redact(initResp.Error.Message, secrets)
		kind := ContractStatusUnreachable
		if looksLikeAuthError(msg) {
			kind = ContractStatusUnauthenticated
		}
		return nil, &ListToolsError{Kind: kind, Detail: fmt.Sprintf("initialize error %d: %s", initResp.Error.Code, msg)}
	}
	_ = send(rpcRequest{JSONRPC: "2.0", Method: "notifications/initialized"})

	if err := send(rpcRequest{
		JSONRPC: "2.0",
		ID:      2,
		Method:  "tools/list",
		Params:  map[string]any{},
	}); err != nil {
		return nil, &ListToolsError{Kind: ContractStatusUnreachable, Detail: Redact(err.Error(), secrets)}
	}
	listResp, err := readResp("2")
	if err != nil {
		return nil, err
	}
	if listResp.Error != nil {
		msg := Redact(listResp.Error.Message, secrets)
		kind := ContractStatusUnreachable
		if looksLikeAuthError(msg) {
			kind = ContractStatusUnauthenticated
		}
		return nil, &ListToolsError{Kind: kind, Detail: fmt.Sprintf("tools/list error %d: %s", listResp.Error.Code, msg)}
	}
	if len(listResp.Result) == 0 {
		return nil, &ListToolsError{Kind: ContractStatusUnreachable, Detail: "empty tools/list result"}
	}
	tools, err := parseMCPToolsListResult(listResp.Result)
	if err != nil {
		return nil, &ListToolsError{Kind: ContractStatusUnreachable, Detail: Redact(err.Error(), secrets)}
	}
	return tools, nil
}

func looksLikeAuthError(msg string) bool {
	low := strings.ToLower(msg)
	for _, tok := range []string{
		"invalid_token",
		"unauthorized",
		"unauthenticated",
		"authentication",
		"forbidden",
		"invalid credentials",
		"could not find default credentials",
		"access denied",
		"permission denied",
		"bad credentials",
		"token expired",
	} {
		if strings.Contains(low, tok) {
			return true
		}
	}
	return false
}
