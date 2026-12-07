package daemon

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestSurfaceDirectoryPopulatedAndNoSecrets(t *testing.T) {
	example, err := os.ReadFile(filepath.Join("..", "..", "docs", "examples", "apps", "docparse-convert.json"))
	if err != nil {
		t.Fatal(err)
	}

	tmp := t.TempDir()
	appsDir := filepath.Join(tmp, "apps")
	connDir := filepath.Join(tmp, "connectors")
	pkgDir := filepath.Join(tmp, "pkgcache")
	secretFile := filepath.Join(tmp, "top-secret-token.txt")
	const secretValue = "SUPER_SECRET_TOKEN_VALUE_9999"
	const secretEnvName = "MY_PRIVATE_API_TOKEN"
	const argToken = "sk-live-do-not-expose-in-directory"

	for _, dir := range []string{appsDir, connDir, pkgDir} {
		if err := os.MkdirAll(dir, 0o700); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.WriteFile(secretFile, []byte(secretValue+"\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(appsDir, "docparse-convert.json"), example, 0o600); err != nil {
		t.Fatal(err)
	}

	ghConn := `{
		"schema": "world/connector/v1",
		"name": "github-read",
		"transport": "gh-read",
		"tools": {
			"get_pr": {"mode": "read", "description": "Read PR"},
			"list_issues": {"mode": "read", "description": "List issues"}
		}
	}`
	stdioConn := fmt.Sprintf(`{
		"schema": "world/connector/v1",
		"name": "ailang-messages",
		"transport": "stdio",
		"command": ["/opt/private/bin/ailang-mcp-server", "--api-key", %q],
		"secrets": {
			%q: {"provider": "file0600", "path": %q}
		},
		"tools": {
			"messages_read": {"mode": "read"},
			"messages_list": {"mode": "read"}
		}
	}`, argToken, secretEnvName, secretFile)

	if err := os.WriteFile(filepath.Join(connDir, "github-read.json"), []byte(ghConn), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(connDir, "ailang-messages.json"), []byte(stdioConn), 0o600); err != nil {
		t.Fatal(err)
	}

	// Seed two AILANG packages (out of lexical order by name to test deterministic sort).
	pkgA := filepath.Join(pkgDir, "sunholo", "zpkg", "0.2.0")
	pkgB := filepath.Join(pkgDir, "acme", "alpha", "1.0.0")
	for _, dir := range []string{pkgA, pkgB} {
		if err := os.MkdirAll(dir, 0o700); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.WriteFile(filepath.Join(pkgA, "ailang.toml"), []byte(
		"[package]\nname = \"sunholo/zpkg\" # inline comment\nversion = \"0.2.0\"\ndescription = \"Z package helper\"\n\n[exports]\nmodules = [\"sunholo/zpkg/core\"]\n",
	), 0o600); err != nil {
		t.Fatal(err)
	}
	// Fallback name/version from <ns>/<name>/<ver>/ailang.toml when omitted in manifest.
	if err := os.WriteFile(filepath.Join(pkgB, "ailang.toml"), []byte(
		"[package]\ndescription = 'Alpha utility package'\n",
	), 0o600); err != nil {
		t.Fatal(err)
	}

	d := &Daemon{
		appsDir:      appsDir,
		connectors:   newDaemonConnectors(connDir, nil, nil),
		cfg:          Config{WorkspacePackageCache: pkgDir},
		readDeadline: 5 * time.Second,
	}

	req := httptest.NewRequest(http.MethodGet, "http://127.0.0.1:7644/surface/directory.json", nil)
	rec := httptest.NewRecorder()
	d.handleSurfaceDirectory(rec, req, nil)

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, body = %s", rec.Code, rec.Body.String())
	}
	if got := rec.Header().Get("Cache-Control"); got != "no-store" {
		t.Errorf("Cache-Control = %q, want no-store", got)
	}

	raw := rec.Body.String()
	for _, forbidden := range []string{
		secretValue,
		secretEnvName,
		secretFile,
		argToken,
		"/opt/private/bin",
		appsDir,
		connDir,
		pkgDir,
	} {
		if strings.Contains(raw, forbidden) {
			t.Fatalf("directory response leaked sensitive/host value %q: %s", forbidden, raw)
		}
	}

	var resp surfaceDirectoryResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &resp); err != nil {
		t.Fatalf("unmarshal response: %v", err)
	}
	if resp.Schema != SurfaceDirectorySchema {
		t.Fatalf("schema = %q, want %q", resp.Schema, SurfaceDirectorySchema)
	}
	if resp.Truncated != nil {
		t.Fatalf("truncated = %+v, want nil", resp.Truncated)
	}

	if len(resp.Apps) != 1 {
		t.Fatalf("apps count = %d, want 1 (%+v)", len(resp.Apps), resp.Apps)
	}
	app := resp.Apps[0]
	if app.Name != "docparse-convert" || !app.Valid || app.Agent != "claude" || app.Mode != "headless" ||
		app.OutputsSummary != "out/**/*.md" || app.Description == "" {
		t.Errorf("unexpected app entry: %+v", app)
	}

	if len(resp.Connectors) != 2 {
		t.Fatalf("connectors count = %d, want 2 (%+v)", len(resp.Connectors), resp.Connectors)
	}
	c0, c1 := resp.Connectors[0], resp.Connectors[1]
	if c0.Name != "ailang-messages" || c0.Transport != "stdio" || c0.CommandSummary != "ailang-mcp-server" ||
		c0.ToolCount != 2 || len(c0.Tools) != 2 || c0.Tools[0] != "messages_list" || c0.Tools[1] != "messages_read" {
		t.Errorf("unexpected connector[0]: %+v", c0)
	}
	if c1.Name != "github-read" || c1.Transport != "gh-read" || c1.CommandSummary != "gh-read" ||
		c1.ToolCount != 2 || len(c1.Tools) != 2 || c1.Tools[0] != "get_pr" || c1.Tools[1] != "list_issues" {
		t.Errorf("unexpected connector[1]: %+v", c1)
	}

	if len(resp.Packages) != 2 {
		t.Fatalf("packages count = %d, want 2 (%+v)", len(resp.Packages), resp.Packages)
	}
	p0, p1 := resp.Packages[0], resp.Packages[1]
	if p0.Name != "acme/alpha" || p0.Version != "1.0.0" || p0.Description != "Alpha utility package" {
		t.Errorf("unexpected package[0]: %+v", p0)
	}
	if p1.Name != "sunholo/zpkg" || p1.Version != "0.2.0" || p1.Description != "Z package helper" {
		t.Errorf("unexpected package[1]: %+v", p1)
	}
}

func TestSurfaceDirectoryFailSoftEmpty(t *testing.T) {
	missing := filepath.Join(t.TempDir(), "does-not-exist")
	d := &Daemon{
		appsDir: missing,
		cfg:     Config{WorkspacePackageCache: missing},
	}

	req := httptest.NewRequest(http.MethodGet, "http://127.0.0.1:7644/surface/directory.json", nil)
	rec := httptest.NewRecorder()
	d.handleSurfaceDirectory(rec, req, nil)

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, body = %s", rec.Code, rec.Body.String())
	}
	body := rec.Body.String()
	for _, want := range []string{`"schema":"world/surface-directory/v1"`, `"apps":[]`, `"connectors":[]`, `"packages":[]`} {
		if !strings.Contains(body, want) {
			t.Errorf("expected %s in %s", want, body)
		}
	}
}

func TestSurfaceDirectoryRejectsQuery(t *testing.T) {
	d := &Daemon{}
	req := httptest.NewRequest(http.MethodGet, "http://127.0.0.1:7644/surface/directory.json?x=1", nil)
	rec := httptest.NewRecorder()
	d.handleSurfaceDirectory(rec, req, nil)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, want 400", rec.Code)
	}
}

func TestSurfaceDirectoryPackageScanBounded(t *testing.T) {
	pkgDir := t.TempDir()
	const total = maxDirectoryPackages + 5
	for i := 0; i < total; i++ {
		dir := filepath.Join(pkgDir, "ns", fmt.Sprintf("pkg-%03d", i), "0.1.0")
		if err := os.MkdirAll(dir, 0o700); err != nil {
			t.Fatal(err)
		}
		toml := fmt.Sprintf("[package]\nname = \"ns/pkg-%03d\"\nversion = \"0.1.0\"\n", i)
		if err := os.WriteFile(filepath.Join(dir, "ailang.toml"), []byte(toml), 0o600); err != nil {
			t.Fatal(err)
		}
	}

	d := &Daemon{cfg: Config{WorkspacePackageCache: pkgDir}}
	req := httptest.NewRequest(http.MethodGet, "http://127.0.0.1:7644/surface/directory.json", nil)
	rec := httptest.NewRecorder()
	d.handleSurfaceDirectory(rec, req, nil)
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, body = %s", rec.Code, rec.Body.String())
	}

	var resp surfaceDirectoryResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &resp); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	if len(resp.Packages) != maxDirectoryPackages {
		t.Fatalf("packages len = %d, want %d", len(resp.Packages), maxDirectoryPackages)
	}
	if resp.Truncated == nil || !resp.Truncated.Packages {
		t.Fatalf("expected truncated.packages=true, got %+v", resp.Truncated)
	}
	for i := 1; i < len(resp.Packages); i++ {
		if resp.Packages[i-1].Name > resp.Packages[i].Name {
			t.Fatalf("packages not sorted at index %d: %q > %q", i, resp.Packages[i-1].Name, resp.Packages[i].Name)
		}
	}
}

func TestSurfaceDirectoryRouteApprovalGuard(t *testing.T) {
	tmp := t.TempDir()
	d, err := New(boundedTestContext(t), Config{
		BindHost:        "127.0.0.1",
		DBPath:          filepath.Join(tmp, "world.db"),
		CredentialsPath: filepath.Join(tmp, "credentials.db"),
		SurfaceOrigins:  []string{"http://localhost:7644"},
	})
	if err != nil {
		t.Fatalf("daemon.New: %v", err)
	}
	defer d.Close()

	h := d.Handler()

	// Configured surface origin host is accepted.
	req := httptest.NewRequest(http.MethodGet, "http://localhost:7644/surface/directory.json", nil)
	req.Host = "localhost:7644"
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("surface origin status = %d, body = %s", rec.Code, rec.Body.String())
	}

	// Non-allowlisted host is refused by approvalRoute.
	bad := httptest.NewRequest(http.MethodGet, "http://evil.example/surface/directory.json", nil)
	bad.Host = "evil.example"
	badRec := httptest.NewRecorder()
	h.ServeHTTP(badRec, bad)
	if badRec.Code != http.StatusMisdirectedRequest {
		t.Fatalf("expected approvalRoute to refuse foreign host with 421, got %d", badRec.Code)
	}
}
