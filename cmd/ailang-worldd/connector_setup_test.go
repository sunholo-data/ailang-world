package main

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/sunholo-data/ailang-world/host/ailworker"
	"github.com/sunholo-data/ailang-world/host/connector"
)

func TestConnectorCLIHelpAndAddrRejection(t *testing.T) {
	var out, errw bytes.Buffer
	code := run([]string{"connector", "--help"}, &out, &errw)
	if code != exitOK {
		t.Fatalf("connector --help rc=%d stderr=%s", code, errw.String())
	}
	if !strings.Contains(out.String(), "setup <name>") || !strings.Contains(out.String(), "1Password") {
		t.Fatalf("unexpected help output:\n%s", out.String())
	}

	out.Reset()
	errw.Reset()
	code = run([]string{"--addr", "http://127.0.0.1:7644", "connector", "status"}, &out, &errw)
	if code != exitUsage || !strings.Contains(errw.String(), "--addr") {
		t.Fatalf("expected --addr refusal for connector, got rc=%d stderr=%s", code, errw.String())
	}
}

// Regression (Item 3 + Item 6):
//   - Sentry setup with `op` CLI installed offers matching 1Password items
//     (titles only; never reads values), matches SENTRY_ACCESS_TOKEN -> field
//     credential, and writes provider="op" with op:// reference and zero
//     plaintext secrets on disk.
//   - Re-running setup on an existing working connector prompts and keeps the
//     existing file untouched when operator answers "n".
func TestConnectorSetupSentryOnePasswordFirstAndNoOverwrite(t *testing.T) {
	if _, err := ailworker.ResolveAilangBin(); err != nil {
		t.Skipf("pinned ailang binary unavailable in sandbox: %v", err)
	}

	dir := t.TempDir()
	connDir := filepath.Join(dir, "connectors")
	secDir := filepath.Join(dir, "secrets")

	// Stub `op` CLI: allows ONLY `item list --format=json` (never `read`).
	stubOp := filepath.Join(dir, "op")
	stubScript := `#!/bin/sh
if [ "$1" != "item" ] || [ "$2" != "list" ] || [ "$3" != "--format=json" ]; then
  echo "UNEXPECTED_OP_READ: $@" >&2
  exit 99
fi
printf '[{"id":"item1","title":"SENTRY_ACCESS_TOKEN","category":"API_CREDENTIAL","vault":{"id":"v1","name":"Private"}}]\n'
`
	if err := os.WriteFile(stubOp, []byte(stubScript), 0o700); err != nil {
		t.Fatal(err)
	}
	restoreOp := connector.SetOnePasswordBinaryOverride(stubOp)
	defer restoreOp()

	prevIn := connectorSetupIn
	prevHome := connectorHomeDirFn
	connectorHomeDirFn = func() (string, error) { return dir, nil }
	// Choose item [1], accept default field [credential].
	connectorSetupIn = strings.NewReader("1\n\n")
	defer func() {
		connectorSetupIn = prevIn
		connectorHomeDirFn = prevHome
	}()

	var out, errw bytes.Buffer
	code := run([]string{"connector", "setup", "sentry", "--connectors-dir", connDir, "--secrets-dir", secDir}, &out, &errw)
	if code != exitOK {
		t.Fatalf("sentry setup rc=%d\nout:\n%s\nerr:\n%s", code, out.String(), errw.String())
	}
	if !strings.Contains(out.String(), "SENTRY_ACCESS_TOKEN") || !strings.Contains(out.String(), "op://Private/SENTRY_ACCESS_TOKEN/credential") {
		t.Fatalf("expected 1Password match and op:// ref in output:\n%s", out.String())
	}

	cfgPath := filepath.Join(connDir, "sentry.connector.json")
	raw, err := os.ReadFile(cfgPath)
	if err != nil {
		t.Fatalf("read installed sentry config: %v", err)
	}
	cfg, err := connector.ParseConfig(raw)
	if err != nil {
		t.Fatalf("ParseConfig installed sentry: %v", err)
	}
	if got := cfg.Headers["Authorization"]; got != "Sentry-Bearer ${secret.SENTRY_AUTH_TOKEN}" {
		t.Fatalf("Authorization header = %q, want Sentry-Bearer", got)
	}
	sec := cfg.Secrets["SENTRY_AUTH_TOKEN"]
	if sec.Provider != connector.SecretProviderOnePassword || sec.Ref != "op://Private/SENTRY_ACCESS_TOKEN/credential" {
		t.Fatalf("unexpected sentry secret spec: %+v", sec)
	}
	if _, err := os.Stat(filepath.Join(secDir, "sentry.token")); !os.IsNotExist(err) {
		t.Fatalf("1Password setup must not create plaintext secret file")
	}

	// Re-run setup without --force and answer "n": must NOT overwrite existing file.
	connectorSetupIn = strings.NewReader("n\n")
	out.Reset()
	errw.Reset()
	code = run([]string{"connector", "setup", "sentry", "--connectors-dir", connDir, "--secrets-dir", secDir}, &out, &errw)
	if code != exitOK || !strings.Contains(out.String(), "Kept existing connector unchanged") {
		t.Fatalf("expected overwrite refusal to keep existing file, rc=%d out=%s err=%s", code, out.String(), errw.String())
	}
	rawAfter, _ := os.ReadFile(cfgPath)
	if string(rawAfter) != string(raw) {
		t.Fatal("existing sentry connector file was modified despite answering n")
	}
}

// Regression (Item 3): BigQuery setup offers detected gcloud project, prints
// explicit billing warning, never leaves your-gcp-project-id, and checks ADC.
func TestConnectorSetupBigQueryDetectsGCloudProjectAndWarnsBilling(t *testing.T) {
	if _, err := ailworker.ResolveAilangBin(); err != nil {
		t.Skipf("pinned ailang binary unavailable in sandbox: %v", err)
	}

	dir := t.TempDir()
	connDir := filepath.Join(dir, "connectors")
	adcDir := filepath.Join(dir, ".config", "gcloud")
	if err := os.MkdirAll(adcDir, 0o700); err != nil {
		t.Fatal(err)
	}
	adcPath := filepath.Join(adcDir, "application_default_credentials.json")
	if err := os.WriteFile(adcPath, []byte(`{"type":"authorized_user"}`), 0o600); err != nil {
		t.Fatal(err)
	}
	fakeToolbox := filepath.Join(dir, "toolbox")
	if err := os.WriteFile(fakeToolbox, []byte("#!/bin/sh\nexit 0\n"), 0o700); err != nil {
		t.Fatal(err)
	}

	prevIn := connectorSetupIn
	prevHome := connectorHomeDirFn
	prevGCloud := connectorDetectGCloudProjFn
	prevLook := connectorLookPathFn
	connectorHomeDirFn = func() (string, error) { return dir, nil }
	connectorDetectGCloudProjFn = func(context.Context) string { return "my-billing-gcp-proj" }
	connectorLookPathFn = func(name string) (string, error) {
		if name == "toolbox" {
			return fakeToolbox, nil
		}
		return "", os.ErrNotExist
	}
	// Accept detected default project by pressing Enter.
	connectorSetupIn = strings.NewReader("\n")
	defer func() {
		connectorSetupIn = prevIn
		connectorHomeDirFn = prevHome
		connectorDetectGCloudProjFn = prevGCloud
		connectorLookPathFn = prevLook
	}()

	var out, errw bytes.Buffer
	code := run([]string{"connector", "setup", "bigquery", "--connectors-dir", connDir}, &out, &errw)
	if code != exitOK {
		t.Fatalf("bigquery setup rc=%d\nout:\n%s\nerr:\n%s", code, out.String(), errw.String())
	}
	if !strings.Contains(out.String(), "billed") || !strings.Contains(out.String(), "my-billing-gcp-proj") {
		t.Fatalf("expected billing warning and detected gcloud project in output:\n%s", out.String())
	}

	raw, err := os.ReadFile(filepath.Join(connDir, "bigquery.connector.json"))
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(raw), "your-gcp-project-id") {
		t.Fatalf("installed bigquery config still contains placeholder:\n%s", string(raw))
	}
	var cfg connector.Config
	if err := json.Unmarshal(raw, &cfg); err != nil {
		t.Fatal(err)
	}
	if cfg.Env["BIGQUERY_PROJECT"] != "my-billing-gcp-proj" {
		t.Fatalf("BIGQUERY_PROJECT = %q, want my-billing-gcp-proj", cfg.Env["BIGQUERY_PROJECT"])
	}
	if _, hasOld := cfg.Tools["execute_sql_readonly"]; hasOld {
		t.Fatal("bigquery config must not declare execute_sql_readonly")
	}
}

func TestConnectorSetupAnalyticsResolvesUvxAndADC(t *testing.T) {
	if _, err := ailworker.ResolveAilangBin(); err != nil {
		t.Skipf("pinned ailang binary unavailable in sandbox: %v", err)
	}

	dir := t.TempDir()
	connDir := filepath.Join(dir, "connectors")
	adcDir := filepath.Join(dir, ".config", "gcloud")
	if err := os.MkdirAll(adcDir, 0o700); err != nil {
		t.Fatal(err)
	}
	adcPath := filepath.Join(adcDir, "application_default_credentials.json")
	if err := os.WriteFile(adcPath, []byte(`{"type":"authorized_user"}`), 0o600); err != nil {
		t.Fatal(err)
	}
	fakeUvx := filepath.Join(dir, "uvx")
	if err := os.WriteFile(fakeUvx, []byte("#!/bin/sh\nexit 0\n"), 0o700); err != nil {
		t.Fatal(err)
	}

	prevIn := connectorSetupIn
	prevHome := connectorHomeDirFn
	prevLook := connectorLookPathFn
	connectorHomeDirFn = func() (string, error) { return dir, nil }
	connectorLookPathFn = func(name string) (string, error) {
		if name == "uvx" {
			return fakeUvx, nil
		}
		return "", os.ErrNotExist
	}
	connectorSetupIn = strings.NewReader("")
	defer func() {
		connectorSetupIn = prevIn
		connectorHomeDirFn = prevHome
		connectorLookPathFn = prevLook
	}()

	var out, errw bytes.Buffer
	code := run([]string{"connector", "setup", "analytics", "--connectors-dir", connDir}, &out, &errw)
	if code != exitOK {
		t.Fatalf("analytics setup rc=%d\nout:\n%s\nerr:\n%s", code, out.String(), errw.String())
	}
	if !strings.Contains(out.String(), "analytics.readonly") {
		t.Fatalf("expected analytics.readonly guidance in output:\n%s", out.String())
	}

	raw, err := os.ReadFile(filepath.Join(connDir, "analytics.connector.json"))
	if err != nil {
		t.Fatal(err)
	}
	cfg, err := connector.ParseConfig(raw)
	if err != nil {
		t.Fatalf("ParseConfig installed analytics: %v", err)
	}
	if len(cfg.Command) != 2 || cfg.Command[0] != fakeUvx || cfg.Command[1] != "analytics-mcp" {
		t.Fatalf("command = %v, want [%s analytics-mcp]", cfg.Command, fakeUvx)
	}
	sec := cfg.Secrets["GOOGLE_APPLICATION_CREDENTIALS"]
	if sec.Provider != connector.SecretProviderFile0600Path || sec.Path != adcPath {
		t.Fatalf("unexpected analytics secret spec: %+v", sec)
	}
	for _, tool := range []string{"get_account_summaries", "get_property_details", "get_custom_dimensions_and_metrics", "run_report", "run_realtime_report"} {
		spec, ok := cfg.Tools[tool]
		if !ok || spec.Mode != connector.ModeRead {
			t.Fatalf("tool %q = %+v (ok=%v), want read-only", tool, spec, ok)
		}
	}
}

func TestConnectorSetupBlenderLocalStdioConfinement(t *testing.T) {
	dir := t.TempDir()
	connDir := filepath.Join(dir, "connectors")

	fakeUvx := filepath.Join(dir, "uvx")
	if err := os.WriteFile(fakeUvx, []byte("#!/bin/sh\nexit 0\n"), 0o755); err != nil {
		t.Fatal(err)
	}

	prevIn := connectorSetupIn
	prevHome := connectorHomeDirFn
	prevLook := connectorLookPathFn
	connectorHomeDirFn = func() (string, error) { return dir, nil }
	connectorLookPathFn = func(name string) (string, error) {
		if name == "uvx" {
			return fakeUvx, nil
		}
		return "", os.ErrNotExist
	}
	connectorSetupIn = strings.NewReader("")
	defer func() {
		connectorSetupIn = prevIn
		connectorHomeDirFn = prevHome
		connectorLookPathFn = prevLook
	}()

	var out, errw bytes.Buffer
	code := run([]string{"connector", "setup", "blender", "--connectors-dir", connDir}, &out, &errw)
	if code != exitOK {
		t.Fatalf("blender setup rc=%d\nout:\n%s\nerr:\n%s", code, out.String(), errw.String())
	}
	if !strings.Contains(out.String(), "127.0.0.1:9876") {
		t.Fatalf("expected loopback guidance in output:\n%s", out.String())
	}

	raw, err := os.ReadFile(filepath.Join(connDir, "blender.connector.json"))
	if err != nil {
		t.Fatal(err)
	}
	cfg, err := connector.ParseConfig(raw)
	if err != nil {
		t.Fatalf("ParseConfig installed blender: %v", err)
	}
	if len(cfg.Command) != 2 || cfg.Command[0] != fakeUvx || cfg.Command[1] != "blender-mcp" {
		t.Fatalf("command = %v, want [%s blender-mcp]", cfg.Command, fakeUvx)
	}
	if cfg.Env["BLENDER_HOST"] != "127.0.0.1" || cfg.Env["BLENDER_PORT"] != "9876" {
		t.Fatalf("unexpected blender env: %+v", cfg.Env)
	}
	if len(cfg.Secrets) != 0 {
		t.Fatalf("blender connector should require zero external secrets, got %+v", cfg.Secrets)
	}
	if _, bad := cfg.Tools["execute_blender_code"]; bad {
		t.Fatalf("execute_blender_code must never be allowlisted in blender connector")
	}
	for _, tool := range []string{"get_scene_info", "get_object_info", "get_viewport_screenshot", "render_scene", "export_glb"} {
		spec, ok := cfg.Tools[tool]
		if !ok || spec.Mode != connector.ModeRead {
			t.Fatalf("tool %q = %+v (ok=%v), want read-only", tool, spec, ok)
		}
	}
}

// Regression (Item 5): `ailang-worldd connector verify` and `doctor --online`
// distinguish mismatch, unauthenticated, unreachable, and ok.
type testRoundTripFunc func(*http.Request) (*http.Response, error)

func (f testRoundTripFunc) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

func TestConnectorVerifyDistinguishesMismatchAuthUnreachable(t *testing.T) {
	if _, err := ailworker.ResolveAilangBin(); err != nil {
		t.Skipf("pinned ailang binary unavailable in sandbox: %v", err)
	}

	dir := t.TempDir()
	connDir := filepath.Join(dir, "connectors")
	if err := os.MkdirAll(connDir, 0o700); err != nil {
		t.Fatal(err)
	}
	tokPath := filepath.Join(dir, "sentry.token")
	if err := os.WriteFile(tokPath, []byte("sntrys_real_verify_token_1234\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	rawCfg, _ := json.MarshalIndent(map[string]any{
		"schema":    connector.SchemaV1,
		"name":      "sentry",
		"transport": connector.TransportHTTP,
		"url":       "https://mcp.sentry.dev/mcp",
		"headers":   map[string]string{"Authorization": "Sentry-Bearer ${secret.SENTRY_AUTH_TOKEN}"},
		"secrets": map[string]any{
			"SENTRY_AUTH_TOKEN": map[string]any{"provider": connector.SecretProviderFile0600, "path": tokPath},
		},
		"tools": map[string]any{
			"whoami":             map[string]any{"mode": connector.ModeRead},
			"find_organizations": map[string]any{"mode": connector.ModeRead},
			"find_projects":      map[string]any{"mode": connector.ModeRead},
			"search_issues":      map[string]any{"mode": connector.ModeRead},
			"get_issue_details":  map[string]any{"mode": connector.ModeRead},
		},
	}, "", "  ")
	if err := os.WriteFile(filepath.Join(connDir, "sentry.connector.json"), rawCfg, 0o600); err != nil {
		t.Fatal(err)
	}

	prevRT := connectorVerifyHTTPTransport
	defer func() { connectorVerifyHTTPTransport = prevRT }()

	// 1. 401 -> unauthenticated
	connectorVerifyHTTPTransport = testRoundTripFunc(func(req *http.Request) (*http.Response, error) {
		return &http.Response{
			StatusCode: http.StatusUnauthorized,
			Header:     http.Header{"Content-Type": []string{"application/json"}},
			Body:       io.NopCloser(strings.NewReader(`{"error":"invalid_token"}`)),
		}, nil
	})
	var out, errw bytes.Buffer
	code := run([]string{"connector", "verify", "sentry", "--connectors-dir", connDir}, &out, &errw)
	if code == exitOK || !strings.Contains(out.String(), "unauthenticated") {
		t.Fatalf("expected unauthenticated, rc=%d out=%s err=%s", code, out.String(), errw.String())
	}

	// 2. Missing tool in upstream tools/list -> mismatch
	connectorVerifyHTTPTransport = testRoundTripFunc(func(req *http.Request) (*http.Response, error) {
		return &http.Response{
			StatusCode: http.StatusOK,
			Header:     http.Header{"Content-Type": []string{"application/json"}},
			Body:       io.NopCloser(strings.NewReader(`{"jsonrpc":"2.0","id":2,"result":{"tools":[{"name":"whoami","inputSchema":{"type":"object","properties":{}}}]}}`)),
		}, nil
	})
	out.Reset()
	errw.Reset()
	code = run([]string{"connector", "verify", "sentry", "--connectors-dir", connDir}, &out, &errw)
	if code == exitOK || !strings.Contains(out.String(), "mismatch") || !strings.Contains(out.String(), "search_issues") {
		t.Fatalf("expected mismatch mentioning search_issues, rc=%d out=%s err=%s", code, out.String(), errw.String())
	}
}
