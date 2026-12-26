package connector

import (
	"bufio"
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"syscall"
	"testing"
	"time"
)

// TestHelperPersistentMockMCPServer is executed as a subprocess by
// session-scoped stdio tests (invoked with GO_WANT_PERSISTENT_MOCK_MCP=1).
// It reports its OS PID and an incrementing call sequence number so the parent
// test can prove that one warm child process is reused across multiple calls.
func TestHelperPersistentMockMCPServer(t *testing.T) {
	if os.Getenv("GO_WANT_PERSISTENT_MOCK_MCP") != "1" {
		return
	}
	sc := bufio.NewScanner(os.Stdin)
	sc.Buffer(make([]byte, 64<<10), 1<<20)
	callSeq := 0
	for sc.Scan() {
		line := strings.TrimSpace(sc.Text())
		if line == "" {
			continue
		}
		var req struct {
			ID     json.RawMessage `json:"id"`
			Method string          `json:"method"`
			Params json.RawMessage `json:"params"`
		}
		if err := json.Unmarshal([]byte(line), &req); err != nil {
			continue
		}
		if len(req.ID) == 0 {
			continue // notification
		}
		switch req.Method {
		case "initialize":
			fmt.Printf(`{"jsonrpc":"2.0","id":%s,"result":{"protocolVersion":"2024-11-05","capabilities":{"tools":{}}}}`+"\n", string(req.ID))
		case "tools/call":
			callSeq++
			var p struct {
				Name      string         `json:"name"`
				Arguments map[string]any `json:"arguments"`
			}
			_ = json.Unmarshal(req.Params, &p)
			if p.Name == "hang" {
				time.Sleep(10 * time.Second)
				continue
			}
			if p.Name == "echo_error" {
				msg := "browser error secret=" + os.Getenv("BROWSER_TEST_SECRET")
				b, _ := json.Marshal(msg)
				fmt.Printf(`{"jsonrpc":"2.0","id":%s,"error":{"code":-32000,"message":%s}}`+"\n", string(req.ID), string(b))
				continue
			}
			payload := map[string]any{
				"pid":         os.Getpid(),
				"call_seq":    callSeq,
				"tool":        p.Name,
				"args":        p.Arguments,
				"leaked_tok":  os.Getenv("BROWSER_TEST_SECRET"),
				"ambient_key": os.Getenv("AMBIENT_PROVIDER_API_KEY"),
			}
			res, _ := json.Marshal(payload)
			fmt.Printf(`{"jsonrpc":"2.0","id":%s,"result":%s}`+"\n", string(req.ID), string(res))
		}
	}
	os.Exit(0)
}

func TestGatewayStdioSessionScopedReuseAndClose(t *testing.T) {
	exe, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	repoRoot := t.TempDir()
	secretDir := t.TempDir()
	secretVal := "browser_secret_token_xyz987"
	secretPath := writeSecretFile(t, secretDir, "browser.tok", secretVal, 0o600)

	t.Setenv("AMBIENT_PROVIDER_API_KEY", "sk-ambient-must-not-leak")

	cfgJSON, err := json.Marshal(map[string]any{
		"schema":          SchemaV1,
		"name":            "browser",
		"transport":       TransportStdio,
		"session_scoped":  true,
		"allowed_domains": []string{"localhost", "127.0.0.1"},
		"command":         []string{"/usr/bin/env", "GO_WANT_PERSISTENT_MOCK_MCP=1", exe, "-test.run=TestHelperPersistentMockMCPServer"},
		"secrets": map[string]any{
			"BROWSER_TEST_SECRET": map[string]any{
				"provider": SecretProviderFile0600,
				"path":     secretPath,
			},
		},
		"tools": map[string]any{
			"browser_navigate": map[string]any{"mode": ModeRead},
			"browser_snapshot": map[string]any{"mode": ModeRead},
			"echo_error":       map[string]any{"mode": ModeRead},
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	cfg, err := ParseConfig(cfgJSON)
	if err != nil {
		t.Fatalf("ParseConfig: %v", err)
	}

	gw, err := NewGateway([]*Config{cfg}, []Grant{{Scope: "connector:browser:read", Budget: 10}})
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = gw.Close() }()

	epCtx := EpisodeContext{EpisodeID: "ep-browser", RepoRoot: repoRoot}

	// Call #1: navigate to allowlisted loopback URL
	rec1, err := gw.Call(context.Background(), epCtx, "browser", "browser_navigate", map[string]any{
		"url": "http://127.0.0.1:7644/surface",
	})
	if err != nil {
		t.Fatalf("Call #1 browser_navigate: %v", err)
	}
	if strings.Contains(rec1.Response, secretVal) {
		t.Fatalf("secret leaked in response #1: %s", rec1.Response)
	}
	if !strings.Contains(rec1.Response, "[REDACTED:BROWSER_TEST_SECRET]") {
		t.Fatalf("expected redaction marker in response #1: %s", rec1.Response)
	}
	if strings.Contains(rec1.Response, "sk-ambient-must-not-leak") {
		t.Fatalf("ambient key leaked into session child: %s", rec1.Response)
	}

	var out1 struct {
		PID     int `json:"pid"`
		CallSeq int `json:"call_seq"`
	}
	if err := json.Unmarshal([]byte(rec1.Response), &out1); err != nil {
		t.Fatalf("decode response #1: %v (%s)", err, rec1.Response)
	}
	if out1.PID <= 0 || out1.CallSeq != 1 {
		t.Fatalf("unexpected call #1 payload: %+v", out1)
	}

	// Call #2: snapshot — must reuse the EXACT same child PID with call_seq == 2!
	rec2, err := gw.Call(context.Background(), epCtx, "browser", "browser_snapshot", nil)
	if err != nil {
		t.Fatalf("Call #2 browser_snapshot: %v", err)
	}
	var out2 struct {
		PID     int `json:"pid"`
		CallSeq int `json:"call_seq"`
	}
	if err := json.Unmarshal([]byte(rec2.Response), &out2); err != nil {
		t.Fatalf("decode response #2: %v (%s)", err, rec2.Response)
	}
	if out2.PID != out1.PID {
		t.Fatalf("expected persistent child reuse (same PID): call1=%d, call2=%d", out1.PID, out2.PID)
	}
	if out2.CallSeq != 2 {
		t.Fatalf("expected call_seq=2 on reused child, got %d", out2.CallSeq)
	}

	// Call #3: upstream error must redact secrets and NOT break the warm session.
	_, err = gw.Call(context.Background(), epCtx, "browser", "echo_error", nil)
	if err == nil {
		t.Fatal("expected error from echo_error")
	}
	if strings.Contains(err.Error(), secretVal) {
		t.Fatalf("secret leaked in error: %v", err)
	}
	if !strings.Contains(err.Error(), "[REDACTED:BROWSER_TEST_SECRET]") {
		t.Fatalf("expected redaction marker in error: %v", err)
	}

	// Close Gateway cleanly and verify child process is terminated and reaped.
	if err := gw.Close(); err != nil {
		t.Fatalf("Gateway.Close: %v", err)
	}

	// After Close(), child PID must no longer exist (reaped).
	if err := syscall.Kill(out1.PID, 0); err == nil {
		t.Fatalf("expected child pid %d to be terminated and reaped after Gateway.Close()", out1.PID)
	}

	// Subsequent call after Close() must refuse cleanly.
	if _, err := gw.Call(context.Background(), epCtx, "browser", "browser_snapshot", nil); err == nil {
		t.Fatal("expected error calling session-scoped connector after Gateway.Close()")
	}
}

func TestGatewayStdioSessionScopedTimeoutRecyclesChild(t *testing.T) {
	exe, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	cfgJSON, err := json.Marshal(map[string]any{
		"schema":         SchemaV1,
		"name":           "browser-timeout",
		"transport":      TransportStdio,
		"session_scoped": true,
		"timeout_ms":     350,
		"command":        []string{"/usr/bin/env", "GO_WANT_PERSISTENT_MOCK_MCP=1", exe, "-test.run=TestHelperPersistentMockMCPServer"},
		"tools": map[string]any{
			"browser_snapshot": map[string]any{"mode": ModeRead},
			"hang":             map[string]any{"mode": ModeRead},
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	cfg, err := ParseConfig(cfgJSON)
	if err != nil {
		t.Fatalf("ParseConfig: %v", err)
	}
	gw, err := NewGateway([]*Config{cfg}, []Grant{{Scope: "connector:browser-timeout:read", Budget: 5}})
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = gw.Close() }()

	epCtx := EpisodeContext{EpisodeID: "ep-timeout"}

	rec1, err := gw.Call(context.Background(), epCtx, "browser-timeout", "browser_snapshot", nil)
	if err != nil {
		t.Fatalf("initial call failed: %v", err)
	}
	var out1 struct {
		PID int `json:"pid"`
	}
	_ = json.Unmarshal([]byte(rec1.Response), &out1)

	// Trigger timeout on hang tool; hung child must be killed and evicted.
	_, err = gw.Call(context.Background(), epCtx, "browser-timeout", "hang", nil)
	if err == nil || !strings.Contains(err.Error(), "deadline exceeded") {
		t.Fatalf("expected deadline exceeded error, got %v", err)
	}
	if err := syscall.Kill(out1.PID, 0); err == nil {
		t.Fatalf("expected timed-out child pid %d to be killed and reaped", out1.PID)
	}

	// Next call spawns a fresh child with a new PID.
	rec2, err := gw.Call(context.Background(), epCtx, "browser-timeout", "browser_snapshot", nil)
	if err != nil {
		t.Fatalf("recovery call failed: %v", err)
	}
	var out2 struct {
		PID     int `json:"pid"`
		CallSeq int `json:"call_seq"`
	}
	_ = json.Unmarshal([]byte(rec2.Response), &out2)
	if out2.PID == out1.PID || out2.CallSeq != 1 {
		t.Fatalf("expected fresh respawned child after timeout, got oldPID=%d new=%+v", out1.PID, out2)
	}
}

func TestGatewayBrowserURLGuardBlocksBeforeTransportAndBudget(t *testing.T) {
	exe, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	cfgJSON, err := json.Marshal(map[string]any{
		"schema":          SchemaV1,
		"name":            "browser",
		"transport":       TransportStdio,
		"session_scoped":  true,
		"allowed_domains": []string{"localhost", "127.0.0.1", "*.example.com"},
		"command":         []string{"/usr/bin/env", "GO_WANT_PERSISTENT_MOCK_MCP=1", exe, "-test.run=TestHelperPersistentMockMCPServer"},
		"tools": map[string]any{
			"browser_navigate": map[string]any{"mode": ModeRead},
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	cfg, err := ParseConfig(cfgJSON)
	if err != nil {
		t.Fatalf("ParseConfig: %v", err)
	}
	gw, err := NewGateway([]*Config{cfg}, []Grant{{Scope: "connector:browser:read", Budget: 1}})
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = gw.Close() }()

	epCtx := EpisodeContext{EpisodeID: "ep-guard"}

	// All three URL argument names (url, target_url, href) must be checked BEFORE transport & budget.
	blockedCalls := []map[string]any{
		{"url": "file:///etc/passwd"},
		{"target_url": "https://169.254.169.254/latest/meta-data/"},
		{"href": "javascript:alert(1)"},
		{"url": "https://evil.org/phish"},
		{"url": "http://docs.example.com/plain-http-blocked"},
		{"url": 12345},
	}
	for _, args := range blockedCalls {
		if _, err := gw.Call(context.Background(), epCtx, "browser", "browser_navigate", args); err == nil {
			t.Fatalf("expected blocked call for args %#v", args)
		}
	}

	// Budget of 1 was NOT burned by refused calls, so one valid call succeeds.
	rec, err := gw.Call(context.Background(), epCtx, "browser", "browser_navigate", map[string]any{
		"url": "https://docs.example.com/guide",
	})
	if err != nil {
		t.Fatalf("expected valid allowlisted https URL to succeed, got %v", err)
	}
	if !strings.Contains(rec.Response, "docs.example.com") {
		t.Fatalf("unexpected response: %s", rec.Response)
	}
}

func TestValidateBrowserURL(t *testing.T) {
	tests := []struct {
		name    string
		rawURL  string
		allowed []string
		wantOK  bool
	}{
		// Allowed cases
		{"exact https domain", "https://example.com/docs?q=1", []string{"example.com"}, true},
		{"wildcard subdomain", "https://docs.example.com/page", []string{"*.example.com"}, true},
		{"deep wildcard subdomain", "https://a.b.example.com:8443/", []string{"*.example.com"}, true},
		{"loopback 127.0.0.1 http", "http://127.0.0.1:7644/surface", []string{"127.0.0.1"}, true},
		{"loopback localhost http", "http://localhost:3000/app", []string{"localhost"}, true},
		{"loopback localhost https", "https://localhost:3000/app", []string{"localhost"}, true},
		{"case insensitive host & scheme", "HTTPS://Docs.Example.COM/Path", []string{"*.example.com"}, true},

		// Scheme attacks
		{"file scheme blocked", "file:///etc/passwd", []string{"localhost", "127.0.0.1"}, false},
		{"javascript scheme blocked", "javascript:alert(1)", []string{"example.com"}, false},
		{"data scheme blocked", "data:text/html,<script>alert(1)</script>", []string{"example.com"}, false},
		{"chrome scheme blocked", "chrome://settings", []string{"settings"}, false},
		{"ftp scheme blocked", "ftp://example.com/file", []string{"example.com"}, false},
		{"about scheme blocked", "about:blank", []string{"blank"}, false},
		{"plain http non-loopback blocked", "http://example.com/", []string{"example.com"}, false},
		{"plain http wildcard blocked", "http://docs.example.com/", []string{"*.example.com"}, false},

		// Loopback not explicitly allowed
		{"127.0.0.1 not in allowlist", "http://127.0.0.1:7644/", []string{"example.com"}, false},
		{"localhost not in allowlist", "http://localhost:3000/", []string{"example.com"}, false},

		// Allowlist mismatch & wildcard boundary
		{"bare apex does not match wildcard", "https://example.com/", []string{"*.example.com"}, false},
		{"suffix spoof blocked", "https://notexample.com/", []string{"*.example.com"}, false},
		{"unlisted domain blocked", "https://attacker.io/", []string{"example.com", "localhost"}, false},
		{"empty allowlist fail-closed", "https://example.com/", nil, false},
		{"trailing dot fqdn blocked", "https://example.com./", []string{"example.com"}, false},

		// Userinfo / backslash / whitespace / control chars
		{"userinfo credentials blocked", "https://user:pass@example.com/", []string{"example.com"}, false},
		{"userinfo host confusion blocked", "https://example.com@evil.com/", []string{"example.com"}, false},
		{"backslash confusion blocked", `https://evil.com\@example.com/`, []string{"example.com"}, false},
		{"whitespace blocked", "https://example.com/a b", []string{"example.com"}, false},
		{"control char blocked", "https://example.com/a\nb", []string{"example.com"}, false},
		{"empty url blocked", "", []string{"example.com"}, false},

		// Cloud metadata & SSRF (ALWAYS blocked even if present in allowlist slice)
		{"aws imds http blocked", "http://169.254.169.254/latest/meta-data/", []string{"169.254.169.254", "localhost"}, false},
		{"aws imds https blocked", "https://169.254.169.254/latest/meta-data/", []string{"169.254.169.254"}, false},
		{"ipv4-mapped ipv6 imds https blocked", "https://[::ffff:169.254.169.254]/latest/meta-data/", []string{"127.0.0.1", "localhost"}, false},
		{"ipv4-mapped ipv6 imds http blocked", "http://[::ffff:169.254.169.254]/latest/meta-data/", []string{"127.0.0.1", "localhost"}, false},
		{"gcp metadata blocked even if listed", "https://metadata.google.internal/computeMetadata/v1/", []string{"metadata.google.internal", "*.google.internal"}, false},
		{"gcp metadata trailing dot blocked", "https://metadata.google.internal./computeMetadata/v1/", []string{"*.google.internal"}, false},
		{"aws ecs metadata blocked", "https://169.254.170.2/v2/credentials", []string{"169.254.170.2"}, false},
		{"unspecified 0.0.0.0 blocked", "http://0.0.0.0:8080/", []string{"0.0.0.0", "localhost"}, false},
		{"ipv6 link-local blocked", "https://[fe80::1]/", []string{"localhost"}, false},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			err := ValidateBrowserURL(tc.rawURL, tc.allowed)
			if tc.wantOK && err != nil {
				t.Fatalf("ValidateBrowserURL(%q, %v) = %v, want nil", tc.rawURL, tc.allowed, err)
			}
			if !tc.wantOK && err == nil {
				t.Fatalf("ValidateBrowserURL(%q, %v) = nil, want error", tc.rawURL, tc.allowed)
			}
		})
	}
}

func TestConfigAllowedDomainsAndBrowserConnectorManifest(t *testing.T) {
	// 1. Shipped apps/browser/browser.connector.json loads cleanly via LoadConfig.
	cfgPath := filepath.Join("..", "..", "apps", "browser", "browser.connector.json")
	cfg, err := LoadConfig(cfgPath, "")
	if err != nil {
		t.Fatalf("LoadConfig(%s): %v", cfgPath, err)
	}
	if cfg.Name != "browser" || cfg.Transport != TransportStdio || !cfg.SessionScoped {
		t.Fatalf("unexpected browser connector config: %+v", cfg)
	}
	if len(cfg.AllowedDomains) != 2 || cfg.AllowedDomains[0] != "localhost" || cfg.AllowedDomains[1] != "127.0.0.1" {
		t.Fatalf("unexpected allowed_domains: %v", cfg.AllowedDomains)
	}
	wantTools := []string{"browser_navigate", "browser_snapshot", "browser_take_screenshot", "browser_console_messages"}
	if len(cfg.Tools) != len(wantTools) {
		t.Fatalf("tools count = %d, want %d", len(cfg.Tools), len(wantTools))
	}
	for _, tn := range wantTools {
		spec, ok := cfg.Tools[tn]
		if !ok || spec.Mode != ModeRead {
			t.Fatalf("tool %q = %+v (ok=%v), want mode=read", tn, spec, ok)
		}
	}

	// 2. Reject session_scoped on non-stdio transport.
	_, err = ParseConfig([]byte(`{
		"schema": "world/connector/v1",
		"name": "bad-http",
		"transport": "http",
		"url": "https://example.com/mcp",
		"session_scoped": true,
		"tools": {"ping": {"mode": "read"}}
	}`))
	if err == nil || !strings.Contains(err.Error(), "session_scoped") {
		t.Fatalf("expected session_scoped transport refusal, got %v", err)
	}

	// 3. Reject malformed / dangerous allowed_domains entries.
	badDomains := []string{
		"",
		"*",
		"*.",
		"*.com",
		"*.*.example.com",
		"sub.*.example.com",
		"https://example.com",
		"http://localhost",
		"example.com/path",
		"example.com:443",
		"user@example.com",
		"example.com\n",
		"exam ple.com",
		".example.com",
		"example.com.",
		"169.254.169.254",
		"metadata.google.internal",
		"10.0.0.1",
		"*.127.0.0.1",
	}
	for _, bad := range badDomains {
		raw, _ := json.Marshal(map[string]any{
			"schema":          SchemaV1,
			"name":            "browser",
			"transport":       TransportStdio,
			"command":         []string{"/usr/bin/env", "true"},
			"allowed_domains": []string{bad},
			"tools":           map[string]any{"browser_snapshot": map[string]any{"mode": ModeRead}},
		})
		if _, err := ParseConfig(raw); err == nil {
			t.Errorf("ParseConfig unexpectedly accepted invalid allowed_domains entry %q", bad)
		}
	}
}
