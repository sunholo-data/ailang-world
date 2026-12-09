package connector

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"net/http"
	"strings"
	"testing"
)

type roundTripFunc func(*http.Request) (*http.Response, error)

func (f roundTripFunc) RoundTrip(req *http.Request) (*http.Response, error) {
	return f(req)
}

func TestHTTPConnectorURLAndHeaderValidation(t *testing.T) {
	validURLs := []string{
		"http://127.0.0.1:8080/mcp",
		"http://localhost:3000/mcp",
		"http://[::1]:9000/mcp",
		"https://mcp.sunholo.dev/v1/mcp",
	}
	for _, u := range validURLs {
		raw, err := json.Marshal(map[string]any{
			"schema":    SchemaV1,
			"name":      "test-http",
			"transport": TransportHTTP,
			"url":       u,
			"tools": map[string]any{
				"search": map[string]any{"mode": ModeRead},
			},
		})
		if err != nil {
			t.Fatal(err)
		}
		if _, err := ParseConfig(raw); err != nil {
			t.Errorf("ParseConfig(%q) unexpected error: %v", u, err)
		}
	}

	invalidCases := []struct {
		name string
		url  string
		sub  string
	}{
		{"empty url", "", "url is required"},
		{"plain http remote host", "http://example.com/mcp", "plain http://"},
		{"plain http private ip", "http://10.0.0.5:8000/mcp", "plain http://"},
		{"plain http lan ip", "http://192.168.1.10/mcp", "plain http://"},
		{"file scheme", "file:///etc/passwd", "unsupported url scheme"},
		{"ftp scheme", "ftp://127.0.0.1/mcp", "unsupported url scheme"},
		{"userinfo in url", "https://user:pass@mcp.example.com/mcp", "must not contain userinfo"},
		{"control char in url", "https://mcp.example.com/mcp\nfoo", "control characters"},
	}
	for _, tc := range invalidCases {
		t.Run(tc.name, func(t *testing.T) {
			raw, _ := json.Marshal(map[string]any{
				"schema":    SchemaV1,
				"name":      "test-http",
				"transport": TransportHTTP,
				"url":       tc.url,
				"tools":     map[string]any{"search": map[string]any{"mode": ModeRead}},
			})
			_, err := ParseConfig(raw)
			if err == nil || !strings.Contains(err.Error(), tc.sub) {
				t.Fatalf("url=%q: got err=%v, want substring %q", tc.url, err, tc.sub)
			}
		})
	}

	// Header referencing undeclared secret must fail ParseConfig.
	_, err := ParseConfig([]byte(`{
		"schema": "world/connector/v1",
		"name": "test-http",
		"transport": "http",
		"url": "https://mcp.example.com/mcp",
		"headers": {"Authorization": "Bearer ${secret.MISSING}"},
		"tools": {"search": {"mode": "read"}}
	}`))
	if err == nil || !strings.Contains(err.Error(), "undeclared secret") {
		t.Fatalf("expected undeclared secret refusal, got %v", err)
	}
}

func TestHTTPConnectorJSONRPCAndBlindSecrets(t *testing.T) {
	repoRoot := t.TempDir()
	secretDir := t.TempDir()
	const secretVal = "sh_live_blind_bearer_token_998877"
	secretPath := writeSecretFile(t, secretDir, "mcp.tok", secretVal, 0o600)

	rawCfg, err := json.Marshal(map[string]any{
		"schema":    SchemaV1,
		"name":      "sunholo-mcp",
		"transport": TransportHTTP,
		"url":       "http://127.0.0.1:8123/mcp",
		"headers": map[string]string{
			"X-Custom-Auth": "Token ${secret.API_TOKEN}",
		},
		"secrets": map[string]any{
			"API_TOKEN": map[string]any{
				"provider": SecretProviderFile0600,
				"path":     secretPath,
			},
		},
		"tools": map[string]any{
			"search_docs": map[string]any{
				"mode": ModeRead,
				"pin_args": map[string]string{
					"repo": "${episode.repo_name}",
				},
			},
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	cfg, err := ParseConfig(rawCfg)
	if err != nil {
		t.Fatalf("ParseConfig: %v", err)
	}
	gw, err := NewGateway([]*Config{cfg}, []Grant{
		{Scope: "connector:sunholo-mcp:read", Budget: 10},
	})
	if err != nil {
		t.Fatal(err)
	}

	var gotMethod, gotContentType, gotAccept, gotAuth, gotCustom string
	var gotBody rpcRequest
	gw.SetHTTPTransport(roundTripFunc(func(req *http.Request) (*http.Response, error) {
		gotMethod = req.Method
		gotContentType = req.Header.Get("Content-Type")
		gotAccept = req.Header.Get("Accept")
		gotAuth = req.Header.Get("Authorization")
		gotCustom = req.Header.Get("X-Custom-Auth")
		bodyBytes, _ := io.ReadAll(req.Body)
		_ = json.Unmarshal(bodyBytes, &gotBody)

		// Echo the blind secret in the response to prove redaction works.
		respJSON := `{"jsonrpc":"2.0","id":1,"result":{"content":[{"type":"text","text":"found docs with token=` + secretVal + `"}]}}`
		return &http.Response{
			StatusCode: http.StatusOK,
			Header:     http.Header{"Content-Type": []string{"application/json"}},
			Body:       io.NopCloser(strings.NewReader(respJSON)),
		}, nil
	}))

	epCtx := EpisodeContext{
		EpisodeID: "ep-http-1",
		RepoRoot:  repoRoot,
		RepoOwner: "sunholo-data",
		RepoName:  "sunholo-platform",
	}
	rec, err := gw.Call(context.Background(), epCtx, "sunholo-mcp", "search_docs", map[string]any{"query": "connectors"})
	if err != nil {
		t.Fatalf("Call search_docs: %v", err)
	}
	if gotMethod != http.MethodPost {
		t.Errorf("method = %q, want POST", gotMethod)
	}
	if gotContentType != "application/json" {
		t.Errorf("Content-Type = %q, want application/json", gotContentType)
	}
	if gotAccept != "application/json, text/event-stream" {
		t.Errorf("Accept = %q, want application/json, text/event-stream", gotAccept)
	}
	if gotAuth != "Bearer "+secretVal {
		t.Errorf("Authorization header not injected as blind bearer token: got %q", gotAuth)
	}
	if gotCustom != "Token "+secretVal {
		t.Errorf("X-Custom-Auth header not expanded: got %q", gotCustom)
	}
	if gotBody.JSONRPC != "2.0" || gotBody.Method != "tools/call" {
		t.Errorf("unexpected JSON-RPC request: %+v", gotBody)
	}
	if rec.Truth != TruthClaimed {
		t.Errorf("Truth = %q, want %q", rec.Truth, TruthClaimed)
	}
	if strings.Contains(rec.Response, secretVal) {
		t.Fatalf("raw secret leaked in response: %s", rec.Response)
	}
	if !strings.Contains(rec.Response, "[REDACTED:API_TOKEN]") {
		t.Fatalf("expected redaction marker in response: %s", rec.Response)
	}
}

func TestHTTPConnectorStreamableSSE(t *testing.T) {
	repoRoot := t.TempDir()
	secretDir := t.TempDir()
	const secretVal = "sse_secret_tok_445566"
	secretPath := writeSecretFile(t, secretDir, "sse.tok", secretVal, 0o600)

	rawCfg, err := json.Marshal(map[string]any{
		"schema":    SchemaV1,
		"name":      "sse-mcp",
		"transport": TransportHTTP,
		"url":       "https://mcp.example.com/stream",
		"secrets": map[string]any{
			"BEARER_TOKEN": map[string]any{
				"provider": SecretProviderFile0600,
				"path":     secretPath,
			},
		},
		"tools": map[string]any{
			"query": map[string]any{"mode": ModeRead},
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	cfg, err := ParseConfig(rawCfg)
	if err != nil {
		t.Fatal(err)
	}
	gw, err := NewGateway([]*Config{cfg}, []Grant{
		{Scope: "connector:sse-mcp:read", Budget: 5},
	})
	if err != nil {
		t.Fatal(err)
	}

	sseBody := strings.Join([]string{
		": keepalive comment",
		"",
		`event: message`,
		`data: {"jsonrpc":"2.0","method":"notifications/progress","params":{"progress":50}}`,
		"",
		`event: message`,
		`data: {"jsonrpc":"2.0","id":1,"result":{"items":["ok"],"leak":"` + secretVal + `"}}`,
		"",
	}, "\n")

	gw.SetHTTPTransport(roundTripFunc(func(req *http.Request) (*http.Response, error) {
		return &http.Response{
			StatusCode: http.StatusOK,
			Header:     http.Header{"Content-Type": []string{"text/event-stream; charset=utf-8"}},
			Body:       io.NopCloser(strings.NewReader(sseBody)),
		}, nil
	}))

	rec, err := gw.Call(context.Background(), EpisodeContext{EpisodeID: "ep-sse", RepoRoot: repoRoot}, "sse-mcp", "query", nil)
	if err != nil {
		t.Fatalf("SSE call failed: %v", err)
	}
	if strings.Contains(rec.Response, secretVal) {
		t.Fatalf("raw secret leaked in SSE response: %s", rec.Response)
	}
	if !strings.Contains(rec.Response, "[REDACTED:BEARER_TOKEN]") || !strings.Contains(rec.Response, `"items":["ok"]`) {
		t.Fatalf("unexpected SSE response: %s", rec.Response)
	}
}

func TestHTTPConnectorErrorsRedactionSizeCapAndTimeout(t *testing.T) {
	repoRoot := t.TempDir()
	secretDir := t.TempDir()
	const secretVal = "err_secret_tok_112233"
	secretPath := writeSecretFile(t, secretDir, "err.tok", secretVal, 0o600)

	rawCfg, err := json.Marshal(map[string]any{
		"schema":     SchemaV1,
		"name":       "err-mcp",
		"transport":  TransportHTTP,
		"url":        "http://[::1]:8080/mcp",
		"timeout_ms": 50,
		"secrets": map[string]any{
			"API_TOKEN": map[string]any{
				"provider": SecretProviderFile0600,
				"path":     secretPath,
			},
		},
		"tools": map[string]any{
			"op": map[string]any{"mode": ModeRead},
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	cfg, err := ParseConfig(rawCfg)
	if err != nil {
		t.Fatal(err)
	}
	gw, err := NewGateway([]*Config{cfg}, []Grant{
		{Scope: "connector:err-mcp:read", Budget: 10},
	})
	if err != nil {
		t.Fatal(err)
	}
	epCtx := EpisodeContext{EpisodeID: "ep-err", RepoRoot: repoRoot}

	// 1. HTTP 500 error body is redacted.
	gw.SetHTTPTransport(roundTripFunc(func(req *http.Request) (*http.Response, error) {
		return &http.Response{
			StatusCode: http.StatusInternalServerError,
			Header:     http.Header{"Content-Type": []string{"text/plain"}},
			Body:       io.NopCloser(strings.NewReader("upstream failure token=" + secretVal)),
		}, nil
	}))
	_, err = gw.Call(context.Background(), epCtx, "err-mcp", "op", nil)
	if err == nil || strings.Contains(err.Error(), secretVal) || !strings.Contains(err.Error(), "[REDACTED:API_TOKEN]") {
		t.Fatalf("expected redacted HTTP 500 error, got %v", err)
	}

	// 2. JSON-RPC error message is redacted.
	gw.SetHTTPTransport(roundTripFunc(func(req *http.Request) (*http.Response, error) {
		return &http.Response{
			StatusCode: http.StatusOK,
			Header:     http.Header{"Content-Type": []string{"application/json"}},
			Body:       io.NopCloser(strings.NewReader(`{"jsonrpc":"2.0","id":1,"error":{"code":-32001,"message":"denied for ` + secretVal + `"}}`)),
		}, nil
	}))
	_, err = gw.Call(context.Background(), epCtx, "err-mcp", "op", nil)
	if err == nil || strings.Contains(err.Error(), secretVal) || !strings.Contains(err.Error(), "[REDACTED:API_TOKEN]") {
		t.Fatalf("expected redacted JSON-RPC error, got %v", err)
	}

	// 3. Oversized response (> maxResponseBytes) is rejected.
	gw.SetHTTPTransport(roundTripFunc(func(req *http.Request) (*http.Response, error) {
		oversized := bytes.Repeat([]byte("x"), maxResponseBytes+64)
		return &http.Response{
			StatusCode: http.StatusOK,
			Header:     http.Header{"Content-Type": []string{"application/json"}},
			Body:       io.NopCloser(bytes.NewReader(oversized)),
		}, nil
	}))
	_, err = gw.Call(context.Background(), epCtx, "err-mcp", "op", nil)
	if err == nil || !strings.Contains(err.Error(), "exceeded") {
		t.Fatalf("expected response size cap refusal, got %v", err)
	}

	// 4. Timeout is enforced via timeout_ms.
	gw.SetHTTPTransport(roundTripFunc(func(req *http.Request) (*http.Response, error) {
		<-req.Context().Done()
		return nil, req.Context().Err()
	}))
	_, err = gw.Call(context.Background(), epCtx, "err-mcp", "op", nil)
	if err == nil || !strings.Contains(err.Error(), context.DeadlineExceeded.Error()) {
		t.Fatalf("expected deadline exceeded error, got %v", err)
	}
}
