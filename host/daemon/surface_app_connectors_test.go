package daemon

import (
	"context"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/sunholo-data/ailang-world/host/ailworker"
	"github.com/sunholo-data/ailang-world/host/connector"
)

func newSurfaceConnectorTestDaemon(t *testing.T, connectorsDir string) (*Daemon, http.Handler) {
	t.Helper()
	db := filepath.Join(t.TempDir(), "world.db")
	// The policy binary is process-wide: an earlier test's daemon may have set it
	// to a fake that is gone by now. Production builds one daemon per process.
	ailworker.SetDefaultBin("")
	d, err := New(boundedTestContext(t), Config{
		DBPath:         db,
		BindHost:       DefaultBindHost,
		SurfaceOrigins: []string{"http://localhost:7644"},
		ConnectorsDir:  connectorsDir,
	})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = d.Close() })

	mux := http.NewServeMux()
	mux.HandleFunc("GET /surface/apps/connectors.json", d.approvalRoute(d.handleSurfaceAppConnectors))
	mux.HandleFunc("POST /surface/apps/connectors/call", d.approvalRoute(d.handleSurfaceAppConnectorCall))
	mux.Handle("/", d.Handler())
	return d, mux
}

func writeTestConnectorJSON(t *testing.T, dir, filename string, cfg map[string]any) string {
	t.Helper()
	raw, err := json.MarshalIndent(cfg, "", "  ")
	if err != nil {
		t.Fatal(err)
	}
	full := filepath.Join(dir, filename)
	if err := os.WriteFile(full, raw, 0o600); err != nil {
		t.Fatal(err)
	}
	return full
}

func TestSurfaceAppConnectorsListTemplatesAndSecretStatus(t *testing.T) {
	connDir := t.TempDir()
	secretDir := t.TempDir()

	// 1. Valid 0600 secret for bigquery (content must NEVER leak!)
	const secretValue = "bq-top-secret-key-do-not-leak-849201"
	bqSecret := filepath.Join(secretDir, "bigquery-sa.json")
	if err := os.WriteFile(bqSecret, []byte(secretValue), 0o600); err != nil {
		t.Fatal(err)
	}
	writeTestConnectorJSON(t, connDir, "bigquery.connector.json", map[string]any{
		"schema":    connector.SchemaV1,
		"name":      "bigquery",
		"transport": connector.TransportStdio,
		"command":   []string{"/usr/bin/true"},
		"secrets": map[string]any{
			"GOOGLE_APPLICATION_CREDENTIALS": map[string]any{
				"provider": connector.SecretProviderFile0600,
				"path":     bqSecret,
			},
		},
		"tools": map[string]any{
			"execute_sql_readonly": map[string]any{
				"mode":        connector.ModeRead,
				"description": "Run read-only SQL",
			},
		},
	})

	// 2. Sentry with missing secret file
	missingSecret := filepath.Join(secretDir, "does-not-exist-token")
	writeTestConnectorJSON(t, connDir, "sentry.json", map[string]any{
		"schema":    connector.SchemaV1,
		"name":      "sentry",
		"transport": connector.TransportStdio,
		"command":   []string{"/usr/bin/true"},
		"secrets": map[string]any{
			"SENTRY_AUTH_TOKEN": map[string]any{
				"provider": connector.SecretProviderFile0600,
				"path":     missingSecret,
			},
		},
		"tools": map[string]any{
			"list_issues": map[string]any{
				"mode":        connector.ModeRead,
				"description": "List Sentry issues",
			},
		},
	})

	// 3. Custom connector with invalid perms (0644 instead of 0600)
	badPermSecret := filepath.Join(secretDir, "bad-perms.txt")
	if err := os.WriteFile(badPermSecret, []byte("should-not-be-read-perm"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.Chmod(badPermSecret, 0o644); err != nil {
		t.Fatal(err)
	}
	writeTestConnectorJSON(t, connDir, "custom.json", map[string]any{
		"schema":    connector.SchemaV1,
		"name":      "custom",
		"transport": connector.TransportStdio,
		"command":   []string{"/usr/bin/true"},
		"secrets": map[string]any{
			"CUSTOM_TOKEN": map[string]any{
				"provider": connector.SecretProviderFile0600,
				"path":     badPermSecret,
			},
		},
		"tools": map[string]any{
			"ping": map[string]any{"mode": connector.ModeRead},
		},
	})

	// 4. Broken JSON file (must surface error cleanly) and .proposed.json (must be ignored)
	if err := os.WriteFile(filepath.Join(connDir, "broken.json"), []byte(`{"schema":"wrong"`), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(connDir, "ignored.proposed.json"), []byte(`{"not":"loaded"}`), 0o600); err != nil {
		t.Fatal(err)
	}

	_, h := newSurfaceConnectorTestDaemon(t, connDir)

	// Rejects Cookie header
	cookieReq := httptest.NewRequest(http.MethodGet, "http://localhost:7644/surface/apps/connectors.json", nil)
	cookieReq.Host = "localhost:7644"
	cookieReq.Header.Set("Cookie", "sid=abc")
	cookieRec := httptest.NewRecorder()
	h.ServeHTTP(cookieRec, cookieReq)
	if cookieRec.Code != http.StatusForbidden {
		t.Fatalf("cookie status=%d, want 403", cookieRec.Code)
	}

	// Rejects unexpected query string
	qReq := httptest.NewRequest(http.MethodGet, "http://localhost:7644/surface/apps/connectors.json?foo=bar", nil)
	qReq.Host = "localhost:7644"
	qRec := httptest.NewRecorder()
	h.ServeHTTP(qRec, qReq)
	if qRec.Code != http.StatusBadRequest {
		t.Fatalf("query status=%d, want 400", qRec.Code)
	}

	// Normal GET
	req := httptest.NewRequest(http.MethodGet, "http://localhost:7644/surface/apps/connectors.json", nil)
	req.Host = "localhost:7644"
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("status=%d, want 200: %s", rec.Code, rec.Body.String())
	}

	bodyStr := rec.Body.String()
	if strings.Contains(bodyStr, secretValue) || strings.Contains(bodyStr, "should-not-be-read-perm") {
		t.Fatalf("connector list leaked secret content: %s", bodyStr)
	}
	if strings.Contains(bodyStr, bqSecret) || strings.Contains(bodyStr, badPermSecret) {
		t.Fatalf("connector list leaked host secret path: %s", bodyStr)
	}

	var resp surfaceAppConnectorsResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &resp); err != nil {
		t.Fatalf("unmarshal response: %v", err)
	}
	if resp.Schema != SurfaceAppConnectorsSchema {
		t.Fatalf("schema=%q, want %q", resp.Schema, SurfaceAppConnectorsSchema)
	}

	byName := map[string]surfaceAppConnectorEntry{}
	for _, c := range resp.Connectors {
		byName[c.Name] = c
	}
	if _, found := byName["ignored.proposed"]; found {
		t.Fatalf("expected *.proposed.json to be skipped")
	}

	bq := byName["bigquery"]
	if !bq.Installed || bq.SecretStatus != secretStatusReady || bq.Digest == "" || len(bq.Tools) != 1 {
		t.Fatalf("unexpected bigquery entry: %+v", bq)
	}

	sentry := byName["sentry"]
	if !sentry.Installed || sentry.SecretStatus != secretStatusMissingSecret || !strings.Contains(sentry.SetupHint, "connector setup sentry") {
		t.Fatalf("unexpected sentry entry: %+v", sentry)
	}

	custom := byName["custom"]
	if !custom.Installed || custom.SecretStatus != secretStatusInvalidPerms {
		t.Fatalf("unexpected custom entry: %+v", custom)
	}

	broken := byName["broken"]
	if !broken.Installed || broken.Error == "" {
		t.Fatalf("expected broken config error, got: %+v", broken)
	}

	// Browser and analytics were not installed, so they must appear as built-in uninstalled templates with setup_hint.
	browser := byName["browser"]
	if browser.Installed || browser.SetupHint == "" || len(browser.Tools) == 0 {
		t.Fatalf("expected uninstalled browser template with setup_hint, got: %+v", browser)
	}
	analytics := byName["analytics"]
	if analytics.Installed || !strings.Contains(analytics.SetupHint, "connector setup analytics") || len(analytics.Tools) != 5 {
		t.Fatalf("expected uninstalled analytics template with 5 read-only tools and setup_hint, got: %+v", analytics)
	}
	blender := byName["blender"]
	if blender.Installed || !strings.Contains(blender.SetupHint, "connector setup blender") || len(blender.Tools) != 5 {
		t.Fatalf("expected uninstalled blender template with 5 read-only tools and setup_hint, got: %+v", blender)
	}
}

func TestSurfaceAppConnectorCallSecurityAndReadOnly(t *testing.T) {
	connDir := t.TempDir()
	writeTestConnectorJSON(t, connDir, "mixed.json", map[string]any{
		"schema":    connector.SchemaV1,
		"name":      "mixed",
		"transport": connector.TransportStdio,
		"command":   []string{"/usr/bin/true"},
		"tools": map[string]any{
			"read_items":  map[string]any{"mode": connector.ModeRead},
			"draft_item":  map[string]any{"mode": connector.ModeDraft},
			"delete_item": map[string]any{"mode": connector.ModeWrite},
		},
	})

	_, h := newSurfaceConnectorTestDaemon(t, connDir)

	post := func(body string, mutate func(*http.Request)) *httptest.ResponseRecorder {
		req := httptest.NewRequest(http.MethodPost, "http://localhost:7644/surface/apps/connectors/call", strings.NewReader(body))
		req.Host = "localhost:7644"
		req.Header.Set("Origin", "http://localhost:7644")
		req.Header.Set("Sec-Fetch-Site", "same-origin")
		req.Header.Set("Content-Type", "application/json")
		if mutate != nil {
			mutate(req)
		}
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, req)
		return rec
	}

	// Security headers
	if rec := post(`{"connector":"mixed","tool":"read_items"}`, func(r *http.Request) { r.Header.Set("Cookie", "a=1") }); rec.Code != http.StatusForbidden {
		t.Fatalf("cookie status=%d, want 403", rec.Code)
	}
	if rec := post(`{"connector":"mixed","tool":"read_items"}`, func(r *http.Request) { r.Header.Set("Authorization", "Bearer x") }); rec.Code != http.StatusForbidden {
		t.Fatalf("auth status=%d, want 403", rec.Code)
	}
	if rec := post(`{"connector":"mixed","tool":"read_items"}`, func(r *http.Request) { r.Header.Set("Origin", "https://evil.example") }); rec.Code != http.StatusForbidden {
		t.Fatalf("cross-origin status=%d, want 403", rec.Code)
	}
	if rec := post(`{"connector":"mixed","tool":"read_items"}`, func(r *http.Request) { r.Header.Set("Sec-Fetch-Site", "cross-site") }); rec.Code != http.StatusForbidden {
		t.Fatalf("sec-fetch-site status=%d, want 403", rec.Code)
	}
	if rec := post(`{"connector":"mixed","tool":"read_items"}`, func(r *http.Request) { r.Header.Set("Content-Type", "text/plain") }); rec.Code != http.StatusUnsupportedMediaType {
		t.Fatalf("content-type status=%d, want 415", rec.Code)
	}

	// Unknown field rejected
	if rec := post(`{"connector":"mixed","tool":"read_items","extra":1}`, nil); rec.Code != http.StatusBadRequest {
		t.Fatalf("unknown field status=%d, want 400", rec.Code)
	}

	// Body > 64 KiB rejected
	huge := `{"connector":"mixed","tool":"read_items","args":{"q":"` + strings.Repeat("a", 70*1024) + `"}}`
	if rec := post(huge, nil); rec.Code != http.StatusRequestEntityTooLarge {
		t.Fatalf("oversized status=%d, want 413", rec.Code)
	}

	// Unknown connector rejected
	if rec := post(`{"connector":"missing","tool":"read_items"}`, nil); rec.Code != http.StatusNotFound {
		t.Fatalf("missing connector status=%d, want 404", rec.Code)
	}

	// Disallowed tool rejected
	if rec := post(`{"connector":"mixed","tool":"unlisted_tool"}`, nil); rec.Code != http.StatusForbidden {
		t.Fatalf("unlisted tool status=%d, want 403", rec.Code)
	}

	// Strictly read-only: refuse write and draft modes with 403 Forbidden
	if rec := post(`{"connector":"mixed","tool":"delete_item"}`, nil); rec.Code != http.StatusForbidden {
		t.Fatalf("write tool status=%d, want 403: %s", rec.Code, rec.Body.String())
	}
	if rec := post(`{"connector":"mixed","tool":"draft_item"}`, nil); rec.Code != http.StatusForbidden {
		t.Fatalf("draft tool status=%d, want 403: %s", rec.Code, rec.Body.String())
	}

	// Secret not ready refused with 412 PreconditionFailed without leaking secret path
	missingSecretPath := filepath.Join(t.TempDir(), "never-created-secret.json")
	writeTestConnectorJSON(t, connDir, "needsecret.json", map[string]any{
		"schema":    connector.SchemaV1,
		"name":      "needsecret",
		"transport": connector.TransportStdio,
		"command":   []string{"/usr/bin/true"},
		"secrets": map[string]any{
			"NEED_TOKEN": map[string]any{
				"provider": connector.SecretProviderFile0600,
				"path":     missingSecretPath,
			},
		},
		"tools": map[string]any{
			"read_data": map[string]any{"mode": connector.ModeRead},
		},
	})
	if rec := post(`{"connector":"needsecret","tool":"read_data"}`, nil); rec.Code != http.StatusPreconditionFailed {
		t.Fatalf("missing secret status=%d, want 412: %s", rec.Code, rec.Body.String())
	} else if strings.Contains(rec.Body.String(), missingSecretPath) {
		t.Fatalf("missing secret refusal leaked host path: %s", rec.Body.String())
	}
}

func TestSurfaceAppConnectorCallRedactionAndAppRunPersistence(t *testing.T) {
	connDir := t.TempDir()
	secretDir := t.TempDir()

	const secretVal = "SUPER_SECRET_SA_KEY_999"
	secretPath := filepath.Join(secretDir, "bq.json")
	if err := os.WriteFile(secretPath, []byte(secretVal), 0o600); err != nil {
		t.Fatal(err)
	}

	writeTestConnectorJSON(t, connDir, "bigquery.connector.json", map[string]any{
		"schema":    connector.SchemaV1,
		"name":      "bigquery",
		"transport": connector.TransportStdio,
		"command":   []string{"/usr/bin/true"},
		"secrets": map[string]any{
			"GOOGLE_APPLICATION_CREDENTIALS": map[string]any{
				"provider": connector.SecretProviderFile0600,
				"path":     secretPath,
			},
		},
		"tools": map[string]any{
			"execute_sql_readonly": map[string]any{
				"mode":        connector.ModeRead,
				"description": "Execute read-only SQL",
			},
		},
	})

	surfaceConnectorCallFn = func(_ context.Context, cfg *connector.Config, toolName string, args map[string]any) (*connector.CallRecord, error) {
		if cfg.Name != "bigquery" || toolName != "execute_sql_readonly" {
			return nil, fmt.Errorf("unexpected call %s/%s", cfg.Name, toolName)
		}
		return &connector.CallRecord{
			Connector:       cfg.Name,
			ConnectorDigest: cfg.Digest,
			Tool:            toolName,
			Mode:            connector.ModeRead,
			EffectiveArgs:   args,
			RequestSHA256:   "sha256:1111",
			ResponseSHA256:  "sha256:2222",
			Response:        `{"rows":[{"id":1,"debug":"leaked ` + secretVal + `"}]}`,
			Truth:           connector.TruthClaimed,
			DurationMS:      42,
		}, nil
	}
	t.Cleanup(func() { surfaceConnectorCallFn = nil })

	d, h := newSurfaceConnectorTestDaemon(t, connDir)

	req := httptest.NewRequest(http.MethodPost, "http://localhost:7644/surface/apps/connectors/call",
		strings.NewReader(`{"connector":"bigquery","tool":"execute_sql_readonly","args":{"sql":"SELECT 1","limit":50}}`))
	req.Host = "localhost:7644"
	req.Header.Set("Origin", "http://localhost:7644")
	req.Header.Set("Sec-Fetch-Site", "same-origin")
	req.Header.Set("Content-Type", "application/json")

	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("call status=%d, want 200: %s", rec.Code, rec.Body.String())
	}

	if strings.Contains(rec.Body.String(), secretVal) {
		t.Fatalf("HTTP response leaked secret: %s", rec.Body.String())
	}

	var reply surfaceAppConnectorCallReply
	if err := json.Unmarshal(rec.Body.Bytes(), &reply); err != nil {
		t.Fatalf("unmarshal reply: %v", err)
	}
	if reply.Schema != SurfaceAppConnectorCallSchema {
		t.Fatalf("schema=%q, want %q", reply.Schema, SurfaceAppConnectorCallSchema)
	}
	if reply.Truth != connector.TruthClaimed || reply.Mode != connector.ModeRead {
		t.Fatalf("unexpected truth/mode: %+v", reply)
	}
	if reply.Run.Schema != AppRunSchema || reply.Run.Status != "ok" || reply.Run.App != "bigquery" {
		t.Fatalf("unexpected run record: %+v", reply.Run)
	}
	wantRef := formatAppRunRef("bigquery", reply.Run.ID, "output.json")
	if reply.RunRef != wantRef {
		t.Fatalf("run_ref=%q, want %q", reply.RunRef, wantRef)
	}
	if !strings.Contains(reply.Response, "[REDACTED:GOOGLE_APPLICATION_CREDENTIALS]") {
		t.Fatalf("expected redacted placeholder in response, got: %s", reply.Response)
	}

	// Verify persisted files on disk contain zero secret leakage.
	outPath := filepath.Join(d.appRunsRoot(), "bigquery", reply.Run.ID, "outputs", "output.json")
	outRaw, err := os.ReadFile(outPath)
	if err != nil {
		t.Fatalf("read persisted output.json: %v", err)
	}
	if strings.Contains(string(outRaw), secretVal) {
		t.Fatalf("persisted output.json leaked secret: %s", string(outRaw))
	}
	sum := sha256.Sum256(outRaw)
	if len(reply.Run.Outputs) != 1 || reply.Run.Outputs[0].SHA256 != hex.EncodeToString(sum[:]) {
		t.Fatalf("output artifact sha mismatch: %+v", reply.Run.Outputs)
	}

	// Verify GET /surface/app-runs.json?app=bigquery&limit=10 lists the run.
	listReq := httptest.NewRequest(http.MethodGet, "http://localhost:7644/surface/app-runs.json?app=bigquery&limit=10", nil)
	listReq.Host = "localhost:7644"
	listRec := httptest.NewRecorder()
	h.ServeHTTP(listRec, listReq)
	if listRec.Code != http.StatusOK {
		t.Fatalf("app-runs list status=%d: %s", listRec.Code, listRec.Body.String())
	}
	var runsResp surfaceAppRunsResponse
	if err := json.Unmarshal(listRec.Body.Bytes(), &runsResp); err != nil {
		t.Fatalf("unmarshal app-runs: %v", err)
	}
	if len(runsResp.Runs) != 1 || runsResp.Runs[0].ID != reply.Run.ID {
		t.Fatalf("expected 1 bigquery run %q, got %+v", reply.Run.ID, runsResp.Runs)
	}

	// Verify GET /surface/app-runs/blob downloads output.json.
	blobReq := httptest.NewRequest(http.MethodGet, "http://localhost:7644"+reply.Run.Outputs[0].DownloadURL, nil)
	blobReq.Host = "localhost:7644"
	blobRec := httptest.NewRecorder()
	h.ServeHTTP(blobRec, blobReq)
	if blobRec.Code != http.StatusOK || !strings.Contains(blobRec.Body.String(), SurfaceConnectorOutputSchema) {
		t.Fatalf("blob download failed: status=%d body=%s", blobRec.Code, blobRec.Body.String())
	}
}

func TestSurfaceAppConnectorCallRealStdioGatewayRoundTrip(t *testing.T) {
	connDir := t.TempDir()
	scriptDir := t.TempDir()
	secretDir := t.TempDir()

	const secretVal = "LIVE_STDIO_TOKEN_XYZ"
	secretPath := filepath.Join(secretDir, "token")
	if err := os.WriteFile(secretPath, []byte(secretVal), 0o600); err != nil {
		t.Fatal(err)
	}

	// Minimal POSIX shell JSON-RPC MCP stub that answers initialize and tools/call.
	stubPath := filepath.Join(scriptDir, "fake-mcp.sh")
	stubScript := `#!/bin/sh
while IFS= read -r line; do
  case "$line" in
    *'"method":"initialize"'*)
      printf '{"jsonrpc":"2.0","id":1,"result":{"protocolVersion":"2024-11-05","capabilities":{},"serverInfo":{"name":"stub","version":"1"}}}\n'
      ;;
    *'"method":"tools/call"'*)
      printf '{"jsonrpc":"2.0","id":2,"result":{"issues":[{"id":"S-1","token":"%s"}]}}\n' "$SENTRY_AUTH_TOKEN"
      ;;
  esac
done
`
	if err := os.WriteFile(stubPath, []byte(stubScript), 0o700); err != nil {
		t.Fatal(err)
	}

	writeTestConnectorJSON(t, connDir, "sentry.connector.json", map[string]any{
		"schema":     connector.SchemaV1,
		"name":       "sentry",
		"transport":  connector.TransportStdio,
		"command":    []string{stubPath},
		"timeout_ms": 5000,
		"secrets": map[string]any{
			"SENTRY_AUTH_TOKEN": map[string]any{
				"provider": connector.SecretProviderFile0600,
				"path":     secretPath,
			},
		},
		"tools": map[string]any{
			"list_issues": map[string]any{
				"mode":        connector.ModeRead,
				"description": "List Sentry issues",
			},
		},
	})

	_, h := newSurfaceConnectorTestDaemon(t, connDir)

	req := httptest.NewRequest(http.MethodPost, "http://localhost:7644/surface/apps/connectors/call",
		strings.NewReader(`{"connector":"sentry","tool":"list_issues","args":{"project":"ailang-world","level":"error"}}`))
	req.Host = "localhost:7644"
	req.Header.Set("Origin", "http://localhost:7644")
	req.Header.Set("Sec-Fetch-Site", "same-origin")
	req.Header.Set("Content-Type", "application/json")

	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("real stdio call status=%d, want 200: %s", rec.Code, rec.Body.String())
	}
	body := rec.Body.String()
	if strings.Contains(body, secretVal) {
		t.Fatalf("real stdio response leaked secret: %s", body)
	}
	if !strings.Contains(body, "[REDACTED:SENTRY_AUTH_TOKEN]") {
		t.Fatalf("expected redacted token marker in response: %s", body)
	}
	if !strings.Contains(body, "S-1") {
		t.Fatalf("expected stub issue id S-1 in response: %s", body)
	}
}

func TestSurfaceAppConnectorCallBrowserAutoNavigateSession(t *testing.T) {
	connDir := t.TempDir()
	scriptDir := t.TempDir()

	// Session-scoped MCP stub that remembers the last navigated URL across calls
	// inside the same process and returns it when browser_snapshot is invoked.
	stubPath := filepath.Join(scriptDir, "fake-browser-mcp.sh")
	stubScript := `#!/bin/sh
nav_url="about:blank"
while IFS= read -r line; do
  case "$line" in
    *'"method":"initialize"'*)
      printf '{"jsonrpc":"2.0","id":1,"result":{"protocolVersion":"2024-11-05","capabilities":{},"serverInfo":{"name":"browser-stub","version":"1"}}}\n'
      ;;
    *'"name":"browser_navigate"'*)
      nav_url=$(printf '%s' "$line" | sed -n 's/.*"url":"\([^"]*\)".*/\1/p')
      id=$(printf '%s' "$line" | sed -n 's/.*"id":\([0-9]*\).*/\1/p')
      printf '{"jsonrpc":"2.0","id":%s,"result":{"navigated":"%s"}}\n' "$id" "$nav_url"
      ;;
    *'"name":"browser_snapshot"'*)
      id=$(printf '%s' "$line" | sed -n 's/.*"id":\([0-9]*\).*/\1/p')
      printf '{"jsonrpc":"2.0","id":%s,"result":{"snapshot":"page:%s"}}\n' "$id" "$nav_url"
      ;;
  esac
done
`
	if err := os.WriteFile(stubPath, []byte(stubScript), 0o700); err != nil {
		t.Fatal(err)
	}

	writeTestConnectorJSON(t, connDir, "browser.connector.json", map[string]any{
		"schema":          connector.SchemaV1,
		"name":            "browser",
		"transport":       connector.TransportStdio,
		"session_scoped":  true,
		"allowed_domains": []string{"127.0.0.1", "localhost"},
		"command":         []string{stubPath},
		"timeout_ms":      5000,
		"tools": map[string]any{
			"browser_navigate": map[string]any{"mode": connector.ModeRead},
			"browser_snapshot": map[string]any{"mode": connector.ModeRead},
		},
	})

	_, h := newSurfaceConnectorTestDaemon(t, connDir)

	req := httptest.NewRequest(http.MethodPost, "http://localhost:7644/surface/apps/connectors/call",
		strings.NewReader(`{"connector":"browser","tool":"browser_snapshot","args":{"url":"http://127.0.0.1:7644/surface"}}`))
	req.Host = "localhost:7644"
	req.Header.Set("Origin", "http://localhost:7644")
	req.Header.Set("Sec-Fetch-Site", "same-origin")
	req.Header.Set("Content-Type", "application/json")

	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("browser call status=%d, want 200: %s", rec.Code, rec.Body.String())
	}
	var reply surfaceAppConnectorCallReply
	if err := json.Unmarshal(rec.Body.Bytes(), &reply); err != nil {
		t.Fatalf("unmarshal reply: %v", err)
	}
	if reply.Error != "" {
		t.Fatalf("unexpected browser error: %s", reply.Error)
	}
	if !strings.Contains(reply.Response, "page:http://127.0.0.1:7644/surface") {
		t.Fatalf("expected browser_snapshot to observe navigated URL on same session, got: %s", reply.Response)
	}

	// Disallowed domain must fail closed during browser_navigate before reaching snapshot.
	blockedReq := httptest.NewRequest(http.MethodPost, "http://localhost:7644/surface/apps/connectors/call",
		strings.NewReader(`{"connector":"browser","tool":"browser_snapshot","args":{"url":"https://evil.example/secret"}}`))
	blockedReq.Host = "localhost:7644"
	blockedReq.Header.Set("Origin", "http://localhost:7644")
	blockedReq.Header.Set("Sec-Fetch-Site", "same-origin")
	blockedReq.Header.Set("Content-Type", "application/json")

	blockedRec := httptest.NewRecorder()
	h.ServeHTTP(blockedRec, blockedReq)
	if blockedRec.Code != http.StatusOK {
		t.Fatalf("blocked browser status=%d: %s", blockedRec.Code, blockedRec.Body.String())
	}
	var blockedReply surfaceAppConnectorCallReply
	if err := json.Unmarshal(blockedRec.Body.Bytes(), &blockedReply); err != nil {
		t.Fatalf("unmarshal blocked reply: %v", err)
	}
	if blockedReply.Error == "" || !strings.Contains(blockedReply.Error, "allowed_domains") {
		t.Fatalf("expected allowed_domains block error, got: %+v", blockedReply)
	}
}

func TestSurfaceAppConnectorBlenderCapturesPNGAndGLBToAppRun(t *testing.T) {
	connDir := t.TempDir()
	writeTestConnectorJSON(t, connDir, "blender.connector.json", map[string]any{
		"schema":     connector.SchemaV1,
		"name":       "blender",
		"transport":  connector.TransportStdio,
		"command":    []string{"/usr/bin/true"},
		"timeout_ms": 5000,
		"tools": map[string]any{
			"render_scene": map[string]any{"mode": connector.ModeRead},
			"export_glb":   map[string]any{"mode": connector.ModeRead},
		},
	})

	pngBytes := []byte{0x89, 'P', 'N', 'G', '\r', '\n', 0x1a, '\n', 0, 0, 0, 1}
	glbBytes := []byte{'g', 'l', 'T', 'F', 2, 0, 0, 0, 12, 0, 0, 0}
	mcpResp, err := json.Marshal(map[string]any{
		"content": []any{
			map[string]any{
				"type": "text",
				"text": `{"scene":"Studio","render_time_ms":420}`,
			},
			map[string]any{
				"type":     "image",
				"mimeType": "image/png",
				"data":     base64.StdEncoding.EncodeToString(pngBytes),
			},
			map[string]any{
				"type": "resource",
				"resource": map[string]any{
					"name":     "hero_asset.glb",
					"mimeType": "model/gltf-binary",
					"blob":     base64.StdEncoding.EncodeToString(glbBytes),
				},
			},
		},
	})
	if err != nil {
		t.Fatal(err)
	}

	surfaceConnectorCallFn = func(_ context.Context, cfg *connector.Config, toolName string, args map[string]any) (*connector.CallRecord, error) {
		return &connector.CallRecord{
			Connector:       cfg.Name,
			ConnectorDigest: cfg.Digest,
			Tool:            toolName,
			Mode:            connector.ModeRead,
			EffectiveArgs:   args,
			RequestSHA256:   "sha256:req-blender",
			ResponseSHA256:  "sha256:resp-blender",
			Response:        string(mcpResp),
			Truth:           connector.TruthClaimed,
			DurationMS:      85,
		}, nil
	}
	t.Cleanup(func() { surfaceConnectorCallFn = nil })

	_, h := newSurfaceConnectorTestDaemon(t, connDir)

	req := httptest.NewRequest(http.MethodPost, "http://localhost:7644/surface/apps/connectors/call",
		strings.NewReader(`{"connector":"blender","tool":"render_scene","args":{"engine":"BLENDER_EEVEE_NEXT","width":1024,"height":768,"samples":32,"output_name":"hero.png"}}`))
	req.Host = "localhost:7644"
	req.Header.Set("Origin", "http://localhost:7644")
	req.Header.Set("Sec-Fetch-Site", "same-origin")
	req.Header.Set("Content-Type", "application/json")

	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("blender call status=%d, want 200: %s", rec.Code, rec.Body.String())
	}

	var reply surfaceAppConnectorCallReply
	if err := json.Unmarshal(rec.Body.Bytes(), &reply); err != nil {
		t.Fatalf("unmarshal reply: %v", err)
	}
	if reply.Error != "" || reply.Run.Status != "ok" {
		t.Fatalf("unexpected blender reply: %+v", reply)
	}
	if strings.Contains(reply.Run.PreviewJSON, base64.StdEncoding.EncodeToString(glbBytes)) {
		t.Fatalf("expected PreviewJSON to strip base64 GLB blob, got: %s", reply.Run.PreviewJSON)
	}

	byName := map[string]AppRunArtifact{}
	for _, out := range reply.Run.Outputs {
		byName[out.Name] = out
	}
	pngArt, ok := byName["hero.png"]
	if !ok || pngArt.MimeType != "image/png" || pngArt.Bytes != int64(len(pngBytes)) || len(pngArt.SHA256) != 64 {
		t.Fatalf("missing or invalid hero.png artifact: %+v", reply.Run.Outputs)
	}
	glbArt, ok := byName["hero_asset.glb"]
	if !ok || glbArt.MimeType != "model/gltf-binary" || glbArt.Bytes != int64(len(glbBytes)) || len(glbArt.SHA256) != 64 {
		t.Fatalf("missing or invalid hero_asset.glb artifact: %+v", reply.Run.Outputs)
	}

	// Verify both artifacts are served cleanly via /surface/app-runs/blob with exact MIME & bytes.
	for _, tc := range []struct {
		art      AppRunArtifact
		wantBody []byte
		wantMime string
	}{
		{pngArt, pngBytes, "image/png"},
		{glbArt, glbBytes, "model/gltf-binary"},
	} {
		blobReq := httptest.NewRequest(http.MethodGet, "http://localhost:7644"+tc.art.DownloadURL, nil)
		blobReq.Host = "localhost:7644"
		blobRec := httptest.NewRecorder()
		h.ServeHTTP(blobRec, blobReq)
		if blobRec.Code != http.StatusOK {
			t.Fatalf("blob %s status=%d, want 200: %s", tc.art.Name, blobRec.Code, blobRec.Body.String())
		}
		if gotMime := blobRec.Header().Get("Content-Type"); gotMime != tc.wantMime {
			t.Fatalf("blob %s Content-Type=%q, want %q", tc.art.Name, gotMime, tc.wantMime)
		}
		if string(blobRec.Body.Bytes()) != string(tc.wantBody) {
			t.Fatalf("blob %s bytes mismatch", tc.art.Name)
		}
		if gotSHA := blobRec.Header().Get("X-World-SHA256"); gotSHA != tc.art.SHA256 {
			t.Fatalf("blob %s X-World-SHA256=%q, want %q", tc.art.Name, gotSHA, tc.art.SHA256)
		}
	}
}
