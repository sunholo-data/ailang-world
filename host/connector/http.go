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
	neturl "net/url"
	"sort"
	"strconv"
	"strings"
	"time"
)

const maxHTTPErrorSnippetBytes = 512

// validateHTTPConnectorURL enforces that a `transport: "http"` connector URL is
// either HTTPS or plain HTTP strictly on a loopback address (127.0.0.1,
// localhost, or [::1]). Plain HTTP to any non-loopback host is refused.
func validateHTTPConnectorURL(raw string) (string, error) {
	if strings.TrimSpace(raw) == "" {
		return "", errors.New("url is required")
	}
	if containsControlChar(raw) {
		return "", errors.New("url contains control characters")
	}
	u, err := neturl.Parse(raw)
	if err != nil {
		return "", fmt.Errorf("invalid url: %w", err)
	}
	if u.Opaque != "" {
		return "", errors.New("url must not be opaque")
	}
	if u.User != nil {
		return "", errors.New("url must not contain userinfo (use file0600 secrets instead)")
	}
	host := strings.ToLower(u.Hostname())
	switch strings.ToLower(u.Scheme) {
	case "https":
		if host == "" {
			return "", errors.New("url must include a host")
		}
	case "http":
		if host == "" {
			return "", errors.New("url must include a host")
		}
		if host != "127.0.0.1" && host != "localhost" && host != "::1" {
			return "", fmt.Errorf("plain http:// url host %q refused (only loopback 127.0.0.1, localhost, [::1] or https:// allowed)", host)
		}
	default:
		return "", fmt.Errorf("unsupported url scheme %q (want http on loopback or https)", u.Scheme)
	}
	if p := u.Port(); p != "" {
		n, err := strconv.Atoi(p)
		if err != nil || n < 1 || n > 65535 {
			return "", fmt.Errorf("invalid url port %q", p)
		}
	}
	return u.String(), nil
}

func validateHTTPHeaders(headers map[string]string, secrets map[string]SecretSpec) error {
	for name, val := range headers {
		if name == "" {
			return errors.New("header name must not be empty")
		}
		for _, r := range name {
			if r <= 0x20 || r >= 0x7f || r == ':' {
				return fmt.Errorf("invalid header name %q", name)
			}
		}
		if containsControlChar(val) {
			return fmt.Errorf("header %q value contains control characters", name)
		}
		if err := validateHeaderSecretRefs(name, val, secrets); err != nil {
			return err
		}
	}
	return nil
}

func validateHeaderSecretRefs(headerName, tmpl string, secrets map[string]SecretSpec) error {
	rest := tmpl
	for {
		idx := strings.Index(rest, "${")
		if idx < 0 {
			return nil
		}
		rest = rest[idx+2:]
		end := strings.IndexByte(rest, '}')
		if end < 0 {
			return fmt.Errorf("header %q has unclosed template expression", headerName)
		}
		expr := rest[:end]
		rest = rest[end+1:]
		if !strings.HasPrefix(expr, "secret.") {
			return fmt.Errorf("header %q references unsupported template %q (only ${secret.<NAME>} is supported)", headerName, "${"+expr+"}")
		}
		secretName := strings.TrimPrefix(expr, "secret.")
		if _, ok := secrets[secretName]; !ok {
			return fmt.Errorf("header %q references undeclared secret %q", headerName, secretName)
		}
	}
}

func expandHeaderSecrets(tmpl string, secretMap map[string]string) string {
	out := tmpl
	for name, val := range secretMap {
		out = strings.ReplaceAll(out, "${secret."+name+"}", val)
	}
	return out
}

// callHTTPMCP sends a single MCP JSON-RPC 2.0 `tools/call` over Streamable HTTP
// (POST with Content-Type: application/json and Accept: application/json, text/event-stream),
// injecting blind host secrets into headers, enforcing timeout and response
// size caps, and redacting all secrets from responses and errors.
func callHTTPMCP(
	ctx context.Context,
	cfg *Config,
	rt http.RoundTripper,
	toolName string,
	args map[string]any,
	secrets []ResolvedSecret,
) (string, error) {
	targetURL, err := validateHTTPConnectorURL(cfg.URL)
	if err != nil {
		return "", fmt.Errorf("connector %s/%s: %w", cfg.Name, toolName, err)
	}

	timeout := defaultCallTimeout
	if cfg.TimeoutMS > 0 {
		timeout = time.Duration(cfg.TimeoutMS) * time.Millisecond
	}
	callCtx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()

	if args == nil {
		args = map[string]any{}
	}
	reqPayload := rpcRequest{
		JSONRPC: "2.0",
		ID:      1,
		Method:  "tools/call",
		Params: map[string]any{
			"name":      toolName,
			"arguments": args,
		},
	}
	reqBytes, err := json.Marshal(reqPayload)
	if err != nil {
		return "", fmt.Errorf("connector %s/%s: marshal request: %s", cfg.Name, toolName, Redact(err.Error(), secrets))
	}

	req, err := http.NewRequestWithContext(callCtx, http.MethodPost, targetURL, bytes.NewReader(reqBytes))
	if err != nil {
		return "", fmt.Errorf("connector %s/%s: build request: %s", cfg.Name, toolName, Redact(err.Error(), secrets))
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/json, text/event-stream")

	injectHTTPHeaders(req, cfg.Headers, secrets)

	client := &http.Client{
		Transport: rt,
		CheckRedirect: func(*http.Request, []*http.Request) error {
			return http.ErrUseLastResponse
		},
	}

	resp, err := client.Do(req)
	if err != nil {
		return "", fmt.Errorf("connector %s/%s: http request: %s", cfg.Name, toolName, Redact(err.Error(), secrets))
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(io.LimitReader(resp.Body, maxResponseBytes+1))
	if err != nil {
		return "", fmt.Errorf("connector %s/%s: read response: %s", cfg.Name, toolName, Redact(err.Error(), secrets))
	}
	if len(body) > maxResponseBytes {
		return "", fmt.Errorf("connector %s/%s: response exceeded %d bytes", cfg.Name, toolName, maxResponseBytes)
	}

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		snippet := strings.TrimSpace(string(body))
		if len(snippet) > maxHTTPErrorSnippetBytes {
			snippet = snippet[:maxHTTPErrorSnippetBytes]
		}
		if snippet != "" {
			return "", fmt.Errorf("connector %s/%s: HTTP %d: %s", cfg.Name, toolName, resp.StatusCode, Redact(snippet, secrets))
		}
		return "", fmt.Errorf("connector %s/%s: HTTP %d", cfg.Name, toolName, resp.StatusCode)
	}

	mediaType, _, _ := mime.ParseMediaType(resp.Header.Get("Content-Type"))
	var rpcResp *rpcResponse
	switch strings.ToLower(mediaType) {
	case "text/event-stream":
		rpcResp, err = parseStreamableHTTPSSE(body, "1")
		if err != nil {
			return "", fmt.Errorf("connector %s/%s: parse event-stream: %s", cfg.Name, toolName, Redact(err.Error(), secrets))
		}
	default:
		var parsed rpcResponse
		if err := json.Unmarshal(bytes.TrimSpace(body), &parsed); err != nil {
			return "", fmt.Errorf("connector %s/%s: decode json-rpc response: %s", cfg.Name, toolName, Redact(err.Error(), secrets))
		}
		rpcResp = &parsed
	}

	if rpcResp.Error != nil {
		return "", fmt.Errorf("connector %s/%s error %d: %s", cfg.Name, toolName, rpcResp.Error.Code, Redact(rpcResp.Error.Message, secrets))
	}
	if len(rpcResp.Result) == 0 {
		return "", fmt.Errorf("connector %s/%s: connector returned empty result", cfg.Name, toolName)
	}
	if err := checkMCPToolResultError(cfg.Name, toolName, rpcResp.Result, secrets); err != nil {
		return "", err
	}
	return Redact(string(rpcResp.Result), secrets), nil
}

func injectHTTPHeaders(req *http.Request, headers map[string]string, secrets []ResolvedSecret) {
	secretMap := make(map[string]string, len(secrets))
	for _, s := range secrets {
		secretMap[s.EnvName] = string(s.Value)
	}

	hasAuth := false
	if len(headers) > 0 {
		keys := make([]string, 0, len(headers))
		for k := range headers {
			keys = append(keys, k)
		}
		sort.Strings(keys)
		for _, k := range keys {
			if strings.EqualFold(k, "Authorization") {
				hasAuth = true
			}
			req.Header.Set(k, expandHeaderSecrets(headers[k], secretMap))
		}
	}

	if !hasAuth && len(secrets) > 0 {
		for _, key := range []string{"BEARER_TOKEN", "MCP_BEARER_TOKEN", "API_TOKEN", "AUTHORIZATION_BEARER"} {
			if val, ok := secretMap[key]; ok && val != "" {
				req.Header.Set("Authorization", "Bearer "+val)
				return
			}
		}
		if len(secrets) == 1 && len(secrets[0].Value) > 0 {
			req.Header.Set("Authorization", "Bearer "+string(secrets[0].Value))
		}
	}
}

// parseStreamableHTTPSSE extracts the JSON-RPC 2.0 response matching wantID
// from an MCP Streamable HTTP `text/event-stream` response body.
func parseStreamableHTTPSSE(body []byte, wantID string) (*rpcResponse, error) {
	sc := bufio.NewScanner(bytes.NewReader(body))
	sc.Buffer(make([]byte, 64<<10), maxResponseBytes)

	var dataLines []string
	var matched *rpcResponse

	flush := func() bool {
		if len(dataLines) == 0 {
			return false
		}
		payload := strings.TrimSpace(strings.Join(dataLines, "\n"))
		dataLines = dataLines[:0]
		if payload == "" || payload == "[DONE]" {
			return false
		}
		var resp rpcResponse
		if err := json.Unmarshal([]byte(payload), &resp); err != nil {
			return false
		}
		if len(resp.ID) == 0 {
			return false // notification
		}
		idStr := strings.Trim(strings.TrimSpace(string(resp.ID)), `"`)
		if idStr == wantID {
			matched = &resp
			return true
		}
		return false
	}

	for sc.Scan() {
		line := strings.TrimRight(sc.Text(), "\r")
		if line == "" {
			if flush() {
				return matched, nil
			}
			continue
		}
		if strings.HasPrefix(line, ":") {
			continue // SSE comment
		}
		if strings.HasPrefix(line, "data:") {
			val := strings.TrimPrefix(line, "data:")
			val = strings.TrimPrefix(val, " ")
			dataLines = append(dataLines, val)
		}
	}
	if err := sc.Err(); err != nil {
		return nil, err
	}
	if flush() {
		return matched, nil
	}
	return nil, errors.New("no matching JSON-RPC response in event-stream")
}
