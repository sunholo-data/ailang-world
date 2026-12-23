package connector

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

var tinyValidPNG = []byte{
	0x89, 0x50, 0x4e, 0x47, 0x0d, 0x0a, 0x1a, 0x0a, 0x00, 0x00, 0x00, 0x0d, 0x49, 0x48, 0x44, 0x52,
	0x00, 0x00, 0x00, 0x01, 0x00, 0x00, 0x00, 0x01, 0x08, 0x06, 0x00, 0x00, 0x00, 0x1f, 0x15, 0xc4,
	0x89, 0x00, 0x00, 0x00, 0x0a, 0x49, 0x44, 0x41, 0x54, 0x78, 0x9c, 0x63, 0x00, 0x01, 0x00, 0x00,
	0x05, 0x00, 0x01, 0x0d, 0x0a, 0x2d, 0xb4, 0x00, 0x00, 0x00, 0x00, 0x49, 0x45, 0x4e, 0x44, 0xae,
	0x42, 0x60, 0x82,
}

func mustChromeConfig(t *testing.T, downloadMode, actMode string) *Config {
	t.Helper()
	raw, err := json.Marshal(map[string]any{
		"schema": SchemaV1, "name": "chrome", "transport": TransportChrome, "timeout_ms": 20000,
		"tools": map[string]any{
			"screenshot": map[string]any{"mode": ModeRead, "description": "Capture an isolated screenshot."},
			"dump_dom":   map[string]any{"mode": ModeRead, "description": "Dump rendered DOM HTML."},
			"download":   map[string]any{"mode": downloadMode, "description": "Download an artifact."},
			"act":        map[string]any{"mode": actMode, "description": "Propose or execute a gated browser action."},
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	cfg, err := ParseConfig(raw)
	if err != nil {
		t.Fatalf("ParseConfig(chrome): %v", err)
	}
	return cfg
}

func TestChromeParseConfigValidation(t *testing.T) {
	shippedPath := filepath.Join("..", "..", "apps", "chrome", "chrome.connector.json")
	shippedCfg, err := LoadConfig(shippedPath, "")
	if err != nil {
		t.Fatalf("LoadConfig(%s): %v", shippedPath, err)
	}
	if shippedCfg.Name != "chrome" || shippedCfg.Transport != TransportChrome || len(shippedCfg.Tools) != 4 {
		t.Fatalf("unexpected shipped chrome connector config: %+v", shippedCfg)
	}

	cfg := mustChromeConfig(t, ModeWrite, ModeDraft)
	if cfg.Transport != TransportChrome {
		t.Fatalf("transport = %q, want %q", cfg.Transport, TransportChrome)
	}

	badCases := []struct {
		name  string
		tools map[string]any
		extra map[string]any
		want  string
	}{
		{"screenshot write refused", map[string]any{"screenshot": map[string]any{"mode": ModeWrite}}, nil, `chrome tool "screenshot" must have mode "read"`},
		{"dump_dom draft refused", map[string]any{"dump_dom": map[string]any{"mode": ModeDraft}}, nil, `chrome tool "dump_dom" must have mode "read"`},
		{"download read refused", map[string]any{"download": map[string]any{"mode": ModeRead}}, nil, `chrome tool "download" must have mode "write" or "draft"`},
		{"act read refused", map[string]any{"act": map[string]any{"mode": ModeRead}}, nil, `chrome tool "act" must have mode "write" or "draft"`},
		{"unknown chrome tool refused", map[string]any{"eval_arbitrary_js": map[string]any{"mode": ModeRead}}, nil, `unsupported chrome tool "eval_arbitrary_js"`},
		{"messages_store on chrome refused", map[string]any{"screenshot": map[string]any{"mode": ModeRead}}, map[string]any{"messages_store": map[string]any{"backend": "local"}}, `messages_store is only valid with transport`},
	}
	for _, tc := range badCases {
		t.Run(tc.name, func(t *testing.T) {
			doc := map[string]any{"schema": SchemaV1, "name": "chrome", "transport": TransportChrome, "tools": tc.tools}
			for k, v := range tc.extra {
				doc[k] = v
			}
			raw, _ := json.Marshal(doc)
			if _, err := ParseConfig(raw); err == nil || !strings.Contains(err.Error(), tc.want) {
				t.Fatalf("got err=%v, want substring %q", err, tc.want)
			}
		})
	}
}

func TestChromeDomainAllowlistProjectionAndRefusals(t *testing.T) {
	cfg := mustChromeConfig(t, ModeWrite, ModeDraft)

	for _, badScope := range []string{
		"connector:chrome:read",
		"connector:chrome:screenshot",
		"connector:chrome:browse:*",
		"connector:chrome:browse:*.*",
		"connector:chrome:browse:*.com",
		"connector:chrome:browse:https://sunholo.com",
		"connector:chrome:browse:10.0.0.1",
	} {
		gw, err := NewGateway([]*Config{cfg}, []Grant{{Scope: badScope, Budget: 5}})
		if err != nil {
			t.Fatal(err)
		}
		if pts := gw.ProjectedTools(); len(pts) != 0 {
			t.Fatalf("bad scope %q projected tools: %+v", badScope, pts)
		}
		runnerCalls := 0
		gw.SetChromeRunner(func(context.Context, string, []string) (string, error) { runnerCalls++; return "", nil })
		if _, err := gw.Call(context.Background(), EpisodeContext{}, "chrome", "screenshot", map[string]any{"url": "https://docs.sunholo.com/"}); err == nil {
			t.Fatalf("bad scope %q unexpectedly authorized screenshot", badScope)
		}
		if runnerCalls != 0 {
			t.Fatalf("bad scope %q invoked runner %d times", badScope, runnerCalls)
		}
	}

	gw, err := NewGateway([]*Config{cfg}, []Grant{
		{Scope: "connector:chrome:browse:*.sunholo.com", Budget: 10},
		{Scope: "connector:chrome:browse:127.0.0.1", Budget: 10},
	})
	if err != nil {
		t.Fatal(err)
	}
	pts := gw.ProjectedTools()
	if len(pts) != 2 || pts[0].Tool != "dump_dom" || pts[1].Tool != "screenshot" {
		t.Fatalf("projected tools = %+v, want [dump_dom screenshot]", pts)
	}
	for _, pt := range pts {
		if !strings.Contains(pt.Description, "127.0.0.1") || !strings.Contains(pt.Description, "*.sunholo.com") {
			t.Fatalf("projected tool %s missing granted domains in description: %q", pt.Tool, pt.Description)
		}
	}

	runnerCalls := 0
	gw.SetChromeRunner(func(_ context.Context, _ string, args []string) (string, error) {
		runnerCalls++
		for _, a := range args {
			if out, ok := strings.CutPrefix(a, "--screenshot="); ok {
				if err := os.WriteFile(out, tinyValidPNG, 0o600); err != nil {
					return "", err
				}
			}
		}
		return "", nil
	})

	for _, okURL := range []string{"https://docs.sunholo.com/guide", "https://a.b.sunholo.com/app?tab=1", "http://127.0.0.1:7644/surface"} {
		if _, err := gw.Call(context.Background(), EpisodeContext{EpisodeID: "ep-1"}, "chrome", "screenshot", map[string]any{"url": okURL}); err != nil {
			t.Fatalf("allowed url %q failed: %v", okURL, err)
		}
	}
	if runnerCalls != 3 {
		t.Fatalf("runnerCalls = %d, want 3", runnerCalls)
	}

	beforeCalls := runnerCalls
	for _, tc := range []struct {
		name string
		args map[string]any
	}{
		{"empty url", map[string]any{"url": ""}},
		{"flag injection url", map[string]any{"url": "--remote-debugging-port=9222"}},
		{"bare apex not matched by subdomain glob", map[string]any{"url": "https://sunholo.com/"}},
		{"suffix lookalike domain", map[string]any{"url": "https://evil-sunholo.com/"}},
		{"ungranted domain", map[string]any{"url": "https://example.org/"}},
		{"plain http on external allowlisted domain", map[string]any{"url": "http://docs.sunholo.com/"}},
		{"file scheme", map[string]any{"url": "file:///etc/passwd"}},
		{"javascript scheme", map[string]any{"url": "javascript:alert(1)"}},
		{"data scheme", map[string]any{"url": "data:text/html,<h1>x</h1>"}},
		{"chrome scheme", map[string]any{"url": "chrome://settings"}},
		{"userinfo in url", map[string]any{"url": "https://user:secret@docs.sunholo.com/"}},
		{"cloud metadata ip", map[string]any{"url": "https://169.254.169.254/latest/meta-data"}},
		{"private rfc1918 ip", map[string]any{"url": "https://192.168.1.1/"}},
		{"ungranted localhost", map[string]any{"url": "http://localhost:7644/surface"}},
		{"unknown extra arg", map[string]any{"url": "https://docs.sunholo.com/", "bogus": true}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := gw.Call(context.Background(), EpisodeContext{EpisodeID: "ep-1"}, "chrome", "screenshot", tc.args); err == nil {
				t.Fatalf("expected refusal for %s (%v), got nil", tc.name, tc.args)
			}
		})
	}
	if runnerCalls != beforeCalls {
		t.Fatalf("refused calls invoked runner: got %d, want %d", runnerCalls, beforeCalls)
	}
}

func TestChromeEphemeralProfileScreenshotAppRunAndWorktree(t *testing.T) {
	tmp := t.TempDir()
	worktree := filepath.Join(tmp, "worktree")
	appRunsDir := filepath.Join(tmp, "app-runs")
	if err := os.MkdirAll(worktree, 0o700); err != nil {
		t.Fatal(err)
	}
	cfg := mustChromeConfig(t, ModeWrite, ModeDraft)
	gw, err := NewGateway([]*Config{cfg}, []Grant{
		{Scope: "connector:chrome:browse:*.sunholo.com", Budget: 10},
		{Scope: "connector:chrome:browse:127.0.0.1", Budget: 10},
	})
	if err != nil {
		t.Fatal(err)
	}

	var seenProfiles []string
	var seenArgs [][]string
	gw.SetChromeRunner(func(_ context.Context, _ string, args []string) (string, error) {
		seenArgs = append(seenArgs, append([]string(nil), args...))
		var profileDir, shotOut string
		for _, a := range args {
			if p, ok := strings.CutPrefix(a, "--user-data-dir="); ok {
				profileDir = p
			}
			if s, ok := strings.CutPrefix(a, "--screenshot="); ok {
				shotOut = s
			}
		}
		if info, statErr := os.Stat(profileDir); statErr != nil || !info.IsDir() {
			t.Fatalf("ephemeral profile dir %q missing during run: %v", profileDir, statErr)
		}
		if err := os.WriteFile(filepath.Join(profileDir, "Cookies"), []byte("ephemeral"), 0o600); err != nil {
			return "", err
		}
		seenProfiles = append(seenProfiles, profileDir)
		return "", os.WriteFile(shotOut, tinyValidPNG, 0o600)
	})

	epCtx := EpisodeContext{EpisodeID: "ep-browser-1", Worktree: worktree, RepoRoot: worktree, AppRunsDir: appRunsDir}
	rec1, err := gw.Call(context.Background(), epCtx, "chrome", "screenshot", map[string]any{
		"url": "https://docs.sunholo.com/welcome", "out_path": "out/review/welcome.png", "width": 1440, "height": 900,
	})
	if err != nil {
		t.Fatalf("screenshot 1 failed: %v", err)
	}
	rec2, err := gw.Call(context.Background(), epCtx, "chrome", "screenshot", map[string]any{"url": "http://127.0.0.1:7644/surface"})
	if err != nil {
		t.Fatalf("screenshot 2 failed: %v", err)
	}

	if len(seenProfiles) != 2 || seenProfiles[0] == seenProfiles[1] {
		t.Fatalf("expected 2 distinct ephemeral --user-data-dir directories, got %v", seenProfiles)
	}
	for i, p := range seenProfiles {
		if _, err := os.Stat(p); !errors.Is(err, os.ErrNotExist) {
			t.Fatalf("ephemeral profile[%d] %q was not wiped after call (err=%v)", i, p, err)
		}
	}

	joinedFlags := strings.Join(seenArgs[0], " ")
	for _, requiredFlag := range []string{
		"--headless=new", "--incognito", "--no-first-run", "--no-default-browser-check",
		"--disable-extensions", "--disable-sync", "--password-store=basic", "--use-mock-keychain",
		"--window-size=1440,900", "MAP * ~NOTFOUND", "EXCLUDE *.sunholo.com", "EXCLUDE 127.0.0.1",
	} {
		if !strings.Contains(joinedFlags, requiredFlag) {
			t.Fatalf("chrome args missing %q: %v", requiredFlag, seenArgs[0])
		}
	}

	var resp1 map[string]any
	if err := json.Unmarshal([]byte(rec1.Response), &resp1); err != nil {
		t.Fatal(err)
	}
	runID1, _ := resp1["run_id"].(string)
	if !strings.HasPrefix(runID1, "run-") || resp1["worktree_path"] != "out/review/welcome.png" {
		t.Fatalf("unexpected screenshot 1 response: %v", resp1)
	}
	if wtBytes, err := os.ReadFile(filepath.Join(worktree, "out", "review", "welcome.png")); err != nil || !bytes.Equal(wtBytes, tinyValidPNG) {
		t.Fatalf("worktree PNG mismatch: err=%v", err)
	}

	wantSum := sha256.Sum256(tinyValidPNG)
	wantHex := hex.EncodeToString(wantSum[:])
	runJSONBytes, err := os.ReadFile(filepath.Join(appRunsDir, "chrome", runID1, "run.json"))
	if err != nil {
		t.Fatalf("read run.json: %v", err)
	}
	var runRec chromeAppRunRecord
	if err := json.Unmarshal(runJSONBytes, &runRec); err != nil {
		t.Fatal(err)
	}
	if runRec.Schema != "world/app-run/v1" || runRec.App != "chrome" || runRec.Action != "screenshot" || runRec.Status != "ok" ||
		len(runRec.Outputs) != 1 || runRec.Outputs[0].Name != "screenshot.png" || runRec.Outputs[0].SHA256 != wantHex ||
		runRec.Outputs[0].MimeType != "image/png" || !strings.Contains(runRec.Outputs[0].DownloadURL, "download=1") {
		t.Fatalf("unexpected run.json: %+v", runRec)
	}
	if appRunBlob, err := os.ReadFile(filepath.Join(appRunsDir, "chrome", runID1, "outputs", "screenshot.png")); err != nil || !bytes.Equal(appRunBlob, tinyValidPNG) {
		t.Fatalf("app-run PNG blob mismatch: err=%v", err)
	}

	var resp2 map[string]any
	if err := json.Unmarshal([]byte(rec2.Response), &resp2); err != nil {
		t.Fatal(err)
	}
	if _, hasWT := resp2["worktree_path"]; hasWT {
		t.Fatalf("expected no worktree_path when out_path omitted, got %v", resp2["worktree_path"])
	}

	if err := os.Symlink(t.TempDir(), filepath.Join(worktree, "escape-link")); err != nil {
		t.Fatal(err)
	}
	for _, badPath := range []string{"../outside.png", "/abs/path.png", ".git/hooks/shot.png", ".harness/shot.png", "selfcheck/shot.png", ".agents/shot.png", "out/not-a-png.txt", "escape-link/shot.png"} {
		if _, err := gw.Call(context.Background(), epCtx, "chrome", "screenshot", map[string]any{"url": "https://docs.sunholo.com/welcome", "out_path": badPath}); err == nil {
			t.Fatalf("bad out_path %q unexpectedly succeeded", badPath)
		}
	}

	pkgCtx := epCtx
	pkgCtx.PackageDir = "pkg/ui"
	if err := os.MkdirAll(filepath.Join(worktree, "pkg", "ui"), 0o700); err != nil {
		t.Fatal(err)
	}
	if _, err := gw.Call(context.Background(), pkgCtx, "chrome", "screenshot", map[string]any{"url": "https://docs.sunholo.com/welcome", "out_path": "out/outside-pkg.png"}); err == nil {
		t.Fatal("expected refusal when out_path escapes PackageDir")
	}
	if _, err := gw.Call(context.Background(), pkgCtx, "chrome", "screenshot", map[string]any{"url": "https://docs.sunholo.com/welcome", "out_path": "pkg/ui/shot.png"}); err != nil {
		t.Fatalf("valid PackageDir out_path failed: %v", err)
	}
}

func TestChromeDumpDOMBoundedRedactedAndAppRun(t *testing.T) {
	tmp := t.TempDir()
	repoRoot := filepath.Join(tmp, "repo")
	appRunsDir := filepath.Join(tmp, "app-runs")
	if err := os.MkdirAll(repoRoot, 0o700); err != nil {
		t.Fatal(err)
	}
	secretFile := filepath.Join(tmp, "token.secret")
	const secretVal = "super-secret-browser-token-9911"
	if err := os.WriteFile(secretFile, []byte(secretVal+"\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	rawCfg, _ := json.Marshal(map[string]any{
		"schema": SchemaV1, "name": "chrome", "transport": TransportChrome,
		"secrets": map[string]any{"BROWSER_TOK": map[string]any{"provider": SecretProviderFile0600, "path": secretFile}},
		"tools":   map[string]any{"dump_dom": map[string]any{"mode": ModeRead}},
	})
	cfg, err := ParseConfig(rawCfg)
	if err != nil {
		t.Fatal(err)
	}
	gw, err := NewGateway([]*Config{cfg}, []Grant{{Scope: "connector:chrome:browse:docs.sunholo.com", Budget: 3}})
	if err != nil {
		t.Fatal(err)
	}
	gw.SetChromeRunner(func(_ context.Context, _ string, args []string) (string, error) {
		if !strings.Contains(strings.Join(args, " "), "--dump-dom") {
			t.Fatalf("expected --dump-dom in args: %v", args)
		}
		return "<html><body>token=" + secretVal + " " + strings.Repeat("A", 3000) + "</body></html>", nil
	})

	rec, err := gw.Call(context.Background(), EpisodeContext{EpisodeID: "ep-dom", RepoRoot: repoRoot, Worktree: repoRoot, AppRunsDir: appRunsDir}, "chrome", "dump_dom", map[string]any{"url": "https://docs.sunholo.com/page", "max_bytes": 1024})
	if err != nil {
		t.Fatalf("dump_dom failed: %v", err)
	}
	if strings.Contains(rec.Response, secretVal) || !strings.Contains(rec.Response, "[REDACTED:BROWSER_TOK]") {
		t.Fatalf("dump_dom failed secret redaction: %s", rec.Response)
	}
	var parsed map[string]any
	if err := json.Unmarshal([]byte(rec.Response), &parsed); err != nil || parsed["truncated"] != true {
		t.Fatalf("expected truncated=true, err=%v parsed=%v", err, parsed)
	}
	runID, _ := parsed["run_id"].(string)
	domArtifact, err := os.ReadFile(filepath.Join(appRunsDir, "chrome", runID, "outputs", "dom.html"))
	if err != nil || strings.Contains(string(domArtifact), secretVal) {
		t.Fatalf("stored dom.html artifact missing or leaked secret: err=%v", err)
	}
}

func TestChromeWriteAndDraftGatingAndDownloadCapture(t *testing.T) {
	tmp := t.TempDir()
	worktree := filepath.Join(tmp, "worktree")
	appRunsDir := filepath.Join(tmp, "app-runs")
	if err := os.MkdirAll(worktree, 0o700); err != nil {
		t.Fatal(err)
	}
	cfg := mustChromeConfig(t, ModeWrite, ModeDraft)

	gwBrowseOnly, _ := NewGateway([]*Config{cfg}, []Grant{{Scope: "connector:chrome:browse:*.sunholo.com", Budget: 5}})
	for _, tool := range []string{"download", "act"} {
		if _, err := gwBrowseOnly.Call(context.Background(), EpisodeContext{}, "chrome", tool, map[string]any{"url": "https://docs.sunholo.com/report.pdf", "action": "submit"}); err == nil {
			t.Fatalf("browse-only session unexpectedly allowed %s", tool)
		}
	}

	gwActWithoutDomain, _ := NewGateway([]*Config{cfg}, []Grant{{Scope: "connector:chrome:act", Budget: 5}})
	if pts := gwActWithoutDomain.ProjectedTools(); len(pts) != 0 {
		t.Fatalf("act without domain allowlist projected tools: %+v", pts)
	}
	if _, err := gwActWithoutDomain.Call(context.Background(), EpisodeContext{}, "chrome", "download", map[string]any{"url": "https://docs.sunholo.com/report.pdf"}); err == nil {
		t.Fatal("act without domain allowlist unexpectedly allowed download")
	}

	gw, err := NewGateway([]*Config{cfg}, []Grant{
		{Scope: "connector:chrome:browse:*.sunholo.com", Budget: 5},
		{Scope: "connector:chrome:act", Budget: 5},
	})
	if err != nil {
		t.Fatal(err)
	}
	if pts := gw.ProjectedTools(); len(pts) != 4 {
		t.Fatalf("projected tools count = %d, want 4", len(pts))
	}

	draftRec, err := gw.Call(context.Background(), EpisodeContext{EpisodeID: "ep-act"}, "chrome", "act", map[string]any{
		"url": "https://app.sunholo.com/forms/submit", "action": "click", "selector": "#confirm-btn",
	})
	if err != nil || draftRec.Draft == nil || draftRec.Mode != ModeDraft {
		t.Fatalf("expected DraftProposal for draft act: err=%v rec=%+v", err, draftRec)
	}
	if _, err := gw.Call(context.Background(), EpisodeContext{EpisodeID: "ep-act"}, "chrome", "act", map[string]any{"url": "https://evil.example/forms/submit", "action": "click"}); err == nil {
		t.Fatal("draft act on ungranted domain unexpectedly succeeded")
	}

	pdfBytes := []byte("%PDF-1.7\nconfined-download-test-payload\n%%EOF\n")
	gw.SetChromeHTTP(func(_ context.Context, req *http.Request) (*http.Response, error) {
		switch req.URL.String() {
		case "https://docs.sunholo.com/dl/latest":
			h := http.Header{"Location": {"https://cdn.sunholo.com/releases/report.pdf"}}
			return &http.Response{StatusCode: http.StatusFound, Header: h, Body: io.NopCloser(strings.NewReader(""))}, nil
		case "https://cdn.sunholo.com/releases/report.pdf":
			h := http.Header{"Content-Type": {"application/pdf"}}
			return &http.Response{StatusCode: http.StatusOK, Header: h, Body: io.NopCloser(bytes.NewReader(pdfBytes))}, nil
		case "https://docs.sunholo.com/dl/evil-redirect":
			h := http.Header{"Location": {"https://evil.example/exfil.bin"}}
			return &http.Response{StatusCode: http.StatusFound, Header: h, Body: io.NopCloser(strings.NewReader(""))}, nil
		default:
			t.Fatalf("unexpected HTTP fetch to %q", req.URL.String())
			return nil, errors.New("unexpected url")
		}
	})

	epCtx := EpisodeContext{EpisodeID: "ep-dl", Worktree: worktree, RepoRoot: worktree, AppRunsDir: appRunsDir}
	dlRec, err := gw.Call(context.Background(), epCtx, "chrome", "download", map[string]any{
		"url": "https://docs.sunholo.com/dl/latest", "out_path": "out/downloads/report.pdf",
	})
	if err != nil {
		t.Fatalf("allowlisted download failed: %v", err)
	}
	var dlResp map[string]any
	_ = json.Unmarshal([]byte(dlRec.Response), &dlResp)
	runID, _ := dlResp["run_id"].(string)
	wantSum := sha256.Sum256(pdfBytes)
	if dlResp["sha256"] != hex.EncodeToString(wantSum[:]) {
		t.Fatalf("download sha256 = %v, want %x", dlResp["sha256"], wantSum)
	}
	if got, err := os.ReadFile(filepath.Join(appRunsDir, "chrome", runID, "outputs", "report.pdf")); err != nil || !bytes.Equal(got, pdfBytes) {
		t.Fatalf("app-run downloaded PDF mismatch: err=%v", err)
	}
	if got, err := os.ReadFile(filepath.Join(worktree, "out", "downloads", "report.pdf")); err != nil || !bytes.Equal(got, pdfBytes) {
		t.Fatalf("worktree downloaded PDF mismatch: err=%v", err)
	}
	if _, err := gw.Call(context.Background(), epCtx, "chrome", "download", map[string]any{"url": "https://docs.sunholo.com/dl/evil-redirect"}); err == nil {
		t.Fatal("redirect to ungranted domain unexpectedly succeeded")
	}
}

func TestChromeDownloadCapSSRFRedirectSpecificityAndWriteAct(t *testing.T) {
	tmp := t.TempDir()
	repoRoot := filepath.Join(tmp, "repo")
	appRunsDir := filepath.Join(tmp, "app-runs")
	_ = os.MkdirAll(repoRoot, 0o700)
	secretFile := filepath.Join(tmp, "act.secret")
	const secretVal = "act-response-secret-4422"
	if err := os.WriteFile(secretFile, []byte(secretVal), 0o600); err != nil {
		t.Fatal(err)
	}

	rawCfg, _ := json.Marshal(map[string]any{
		"schema": SchemaV1, "name": "chrome", "transport": TransportChrome,
		"secrets": map[string]any{"ACT_SECRET": map[string]any{"provider": SecretProviderFile0600, "path": secretFile}},
		"tools": map[string]any{
			"screenshot": map[string]any{"mode": ModeRead},
			"download":   map[string]any{"mode": ModeWrite},
			"act":        map[string]any{"mode": ModeWrite},
		},
	})
	cfg, err := ParseConfig(rawCfg)
	if err != nil {
		t.Fatal(err)
	}

	gwSpec, _ := NewGateway([]*Config{cfg}, []Grant{
		{Scope: "connector:chrome:browse:*.sunholo.com", Budget: 1},
		{Scope: "connector:chrome:browse:docs.sunholo.com", Budget: 1},
	})
	gwSpec.SetChromeRunner(func(_ context.Context, _ string, args []string) (string, error) {
		for _, a := range args {
			if out, ok := strings.CutPrefix(a, "--screenshot="); ok {
				_ = os.WriteFile(out, tinyValidPNG, 0o600)
			}
		}
		return "", nil
	})
	if _, err := gwSpec.Call(context.Background(), EpisodeContext{}, "chrome", "screenshot", map[string]any{"url": "https://docs.sunholo.com/1"}); err != nil {
		t.Fatalf("call 1 (exact scope): %v", err)
	}
	if gwSpec.budgets["connector:chrome:browse:docs.sunholo.com"] != 0 || gwSpec.budgets["connector:chrome:browse:*.sunholo.com"] != 1 {
		t.Fatalf("expected exact scope debited first, got budgets=%v", gwSpec.budgets)
	}
	if _, err := gwSpec.Call(context.Background(), EpisodeContext{}, "chrome", "screenshot", map[string]any{"url": "https://docs.sunholo.com/2"}); err != nil {
		t.Fatalf("call 2 (wildcard fallback): %v", err)
	}
	if _, err := gwSpec.Call(context.Background(), EpisodeContext{}, "chrome", "screenshot", map[string]any{"url": "https://docs.sunholo.com/3"}); !errors.Is(err, ErrBudgetExhausted) {
		t.Fatalf("call 3 got %v, want ErrBudgetExhausted", err)
	}

	gwAct, _ := NewGateway([]*Config{cfg}, []Grant{{Scope: "connector:chrome:act:*.sunholo.com", Budget: 10}})
	gwAct.SetChromeHTTP(func(_ context.Context, req *http.Request) (*http.Response, error) {
		switch req.URL.String() {
		case "https://docs.sunholo.com/oversize.bin":
			return &http.Response{StatusCode: http.StatusOK, Header: make(http.Header), Body: io.NopCloser(bytes.NewReader(make([]byte, maxChromeDownloadBytes+1)))}, nil
		case "https://docs.sunholo.com/redir-loopback":
			return &http.Response{StatusCode: http.StatusFound, Header: http.Header{"Location": {"http://127.0.0.1:7644/surface"}}, Body: io.NopCloser(strings.NewReader(""))}, nil
		case "https://docs.sunholo.com/redir-metadata":
			return &http.Response{StatusCode: http.StatusFound, Header: http.Header{"Location": {"https://169.254.169.254/latest/meta-data"}}, Body: io.NopCloser(strings.NewReader(""))}, nil
		case "https://app.sunholo.com/api/submit":
			return &http.Response{StatusCode: http.StatusOK, Header: make(http.Header), Body: io.NopCloser(strings.NewReader("submitted ok; echo=" + secretVal))}, nil
		default:
			return nil, errors.New("unexpected url " + req.URL.String())
		}
	})

	epCtx := EpisodeContext{EpisodeID: "ep-act-write", RepoRoot: repoRoot, Worktree: repoRoot, AppRunsDir: appRunsDir}
	for _, badDL := range []string{"https://docs.sunholo.com/oversize.bin", "https://docs.sunholo.com/redir-loopback", "https://docs.sunholo.com/redir-metadata"} {
		if _, err := gwAct.Call(context.Background(), epCtx, "chrome", "download", map[string]any{"url": badDL}); err == nil {
			t.Fatalf("expected download refusal for %q, got nil", badDL)
		}
	}
	if _, err := gwAct.Call(context.Background(), epCtx, "chrome", "act", map[string]any{"url": "https://app.sunholo.com/api/submit", "action": "submit", "method": "TRACE"}); err == nil {
		t.Fatal("expected refusal for unsupported method TRACE")
	}
	actRec, err := gwAct.Call(context.Background(), epCtx, "chrome", "act", map[string]any{"url": "https://app.sunholo.com/api/submit", "action": "submit", "method": "POST", "value": `{"confirm":true}`})
	if err != nil || strings.Contains(actRec.Response, secretVal) || !strings.Contains(actRec.Response, "[REDACTED:ACT_SECRET]") {
		t.Fatalf("write-mode act failed or leaked secret: err=%v resp=%s", err, actRec.Response)
	}
}

func TestChromeBudgetExhaustionAndPinArgsOrder(t *testing.T) {
	raw, _ := json.Marshal(map[string]any{
		"schema": SchemaV1, "name": "chrome", "transport": TransportChrome,
		"tools": map[string]any{"screenshot": map[string]any{"mode": ModeRead, "pin_args": map[string]string{"url": "https://docs.sunholo.com/pinned"}}},
	})
	cfg, _ := ParseConfig(raw)
	gw, _ := NewGateway([]*Config{cfg}, []Grant{{Scope: "connector:chrome:browse:docs.sunholo.com", Budget: 1}})
	gw.SetChromeRunner(func(_ context.Context, _ string, args []string) (string, error) {
		for _, a := range args {
			if out, ok := strings.CutPrefix(a, "--screenshot="); ok {
				_ = os.WriteFile(out, tinyValidPNG, 0o600)
			}
		}
		return "", nil
	})

	var pinErr *PinMismatchError
	if _, err := gw.Call(context.Background(), EpisodeContext{}, "chrome", "screenshot", map[string]any{"url": "https://docs.sunholo.com/other"}); !errors.As(err, &pinErr) {
		t.Fatalf("expected *PinMismatchError, got %v", err)
	}
	if _, err := gw.Call(context.Background(), EpisodeContext{}, "chrome", "screenshot", nil); err != nil {
		t.Fatalf("first pinned call failed: %v", err)
	}
	if _, err := gw.Call(context.Background(), EpisodeContext{}, "chrome", "screenshot", nil); !errors.Is(err, ErrBudgetExhausted) {
		t.Fatalf("second call got err=%v, want ErrBudgetExhausted", err)
	}
}
