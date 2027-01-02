package connector

import (
	"bufio"
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// Minimal valid 1x1 PNG bytes for browser screenshot capture tests.
var testTinyPNGBytes = func() []byte {
	raw, err := base64.StdEncoding.DecodeString(
		"iVBORw0KGgoAAAANSUhEUgAAAAEAAAABCAQAAAC1HAwCAAAAC0lEQVR42mNk+A8AAQUBAScY42YAAAAASUVORK5CYII=",
	)
	if err != nil {
		panic(err)
	}
	return raw
}()

// TestHelperBrowserCaptureMockMCP is a persistent stdio MCP helper used by
// browser confinement tests (invoked with GO_WANT_BROWSER_CAPTURE_MCP=1).
func TestHelperBrowserCaptureMockMCP(t *testing.T) {
	if os.Getenv("GO_WANT_BROWSER_CAPTURE_MCP") != "1" {
		return
	}
	sc := bufio.NewScanner(os.Stdin)
	sc.Buffer(make([]byte, 64<<10), 1<<20)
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
		if err := json.Unmarshal([]byte(line), &req); err != nil || len(req.ID) == 0 {
			continue
		}
		switch req.Method {
		case "initialize":
			fmt.Printf(`{"jsonrpc":"2.0","id":%s,"result":{"protocolVersion":"2024-11-05","capabilities":{"tools":{}}}}`+"\n", string(req.ID))
		case "tools/call":
			var p struct {
				Name      string         `json:"name"`
				Arguments map[string]any `json:"arguments"`
			}
			_ = json.Unmarshal(req.Params, &p)
			cwd, _ := os.Getwd()
			switch p.Name {
			case "browser_navigate":
				res, _ := json.Marshal(map[string]any{
					"cwd":         cwd,
					"profile_dir": os.Getenv("WORLD_BROWSER_PROFILE_DIR"),
					"output_dir":  os.Getenv("WORLD_BROWSER_OUTPUT_DIR"),
					"tmpdir":      os.Getenv("TMPDIR"),
					"xdg_config":  os.Getenv("XDG_CONFIG_HOME"),
					"xdg_cache":   os.Getenv("XDG_CACHE_HOME"),
					"xdg_data":    os.Getenv("XDG_DATA_HOME"),
					"content": []any{
						map[string]any{"type": "text", "text": "Page URL: http://127.0.0.1:7644/surface\nPage Title: World"},
					},
				})
				fmt.Printf(`{"jsonrpc":"2.0","id":%s,"result":%s}`+"\n", string(req.ID), string(res))
			case "browser_take_screenshot":
				// Write an allowed download PDF, an allowed HAR trace, a disallowed .sh
				// script, and a symlink into CWD (= confined outputDir).
				_ = os.WriteFile(filepath.Join(cwd, "report.pdf"), []byte("%PDF-1.4\n%confined-download\n"), 0o600)
				_ = os.WriteFile(filepath.Join(cwd, "network.har"), []byte(`{"log":{"version":"1.2"}}`), 0o600)
				_ = os.WriteFile(filepath.Join(cwd, "evil.sh"), []byte("#!/bin/sh\necho pwn\n"), 0o600)
				_ = os.Symlink("/etc/passwd", filepath.Join(cwd, "escape.txt"))
				res, _ := json.Marshal(map[string]any{
					"content": []any{
						map[string]any{"type": "text", "text": "Captured viewport screenshot"},
						map[string]any{
							"type":     "image",
							"mimeType": "image/png",
							"data":     base64.StdEncoding.EncodeToString(testTinyPNGBytes),
						},
					},
				})
				fmt.Printf(`{"jsonrpc":"2.0","id":%s,"result":%s}`+"\n", string(req.ID), string(res))
			case "browser_snapshot":
				res, _ := json.Marshal(map[string]any{
					"content": []any{
						map[string]any{"type": "text", "text": "Page URL: http://127.0.0.1:7644/surface\n- heading \"World\""},
					},
				})
				fmt.Printf(`{"jsonrpc":"2.0","id":%s,"result":%s}`+"\n", string(req.ID), string(res))
			}
		}
	}
	os.Exit(0)
}

func TestParseConfigBrowserConfinementFlagsAndModes(t *testing.T) {
	forbiddenCmds := [][]string{
		{"/usr/bin/env", "npx", "@playwright/mcp@latest", "--no-sandbox"},
		{"/usr/bin/env", "npx", "@playwright/mcp@latest", "--disable-web-security"},
		{"/usr/bin/env", "npx", "@playwright/mcp@latest", "--allow-running-insecure-content"},
		{"/usr/bin/env", "npx", "@playwright/mcp@latest", "--disable-site-isolation-trials"},
		{"/usr/bin/env", "npx", "@playwright/mcp@latest", "--user-data-dir", "/tmp/personal"},
		{"/usr/bin/env", "npx", "@playwright/mcp@latest", "--user-data-dir=/tmp/personal"},
		{"/usr/bin/env", "npx", "@playwright/mcp@latest", "--remote-debugging-address=0.0.0.0"},
	}
	for _, cmd := range forbiddenCmds {
		raw, _ := json.Marshal(map[string]any{
			"schema":          SchemaV1,
			"name":            "browser",
			"transport":       TransportStdio,
			"session_scoped":  true,
			"allowed_domains": []string{"127.0.0.1"},
			"command":         cmd,
			"tools": map[string]any{
				"browser_navigate": map[string]any{"mode": ModeRead},
			},
		})
		if _, err := ParseConfig(raw); err == nil {
			t.Fatalf("ParseConfig accepted forbidden browser command %v", cmd)
		}
	}

	// Mutating browser tools must be refused in mode="read", accepted in "draft" and "write".
	mutating := []string{
		"browser_click", "browser_type", "browser_fill_form",
		"browser_select_option", "browser_press_key", "browser_file_upload",
		"browser_handle_dialog", "browser_evaluate",
	}
	for _, tool := range mutating {
		rawRead, _ := json.Marshal(map[string]any{
			"schema":          SchemaV1,
			"name":            "browser",
			"transport":       TransportStdio,
			"session_scoped":  true,
			"allowed_domains": []string{"127.0.0.1"},
			"command":         []string{"/usr/bin/env", "npx", "@playwright/mcp@latest", "--headless", "--isolated"},
			"tools":           map[string]any{tool: map[string]any{"mode": ModeRead}},
		})
		if _, err := ParseConfig(rawRead); err == nil {
			t.Fatalf("ParseConfig accepted mutating browser tool %q in mode=read", tool)
		}
		for _, okMode := range []string{ModeDraft, ModeWrite} {
			rawOK, _ := json.Marshal(map[string]any{
				"schema":          SchemaV1,
				"name":            "browser",
				"transport":       TransportStdio,
				"session_scoped":  true,
				"allowed_domains": []string{"127.0.0.1"},
				"command":         []string{"/usr/bin/env", "npx", "@playwright/mcp@latest", "--headless", "--isolated"},
				"tools":           map[string]any{tool: map[string]any{"mode": okMode}},
			})
			if _, err := ParseConfig(rawOK); err != nil {
				t.Fatalf("ParseConfig rejected mutating browser tool %q in mode=%s: %v", tool, okMode, err)
			}
		}
	}
}

func TestBrowserPathArgConfinement(t *testing.T) {
	cfg := &Config{
		Schema:         SchemaV1,
		Name:           "browser",
		Transport:      TransportStdio,
		SessionScoped:  true,
		AllowedDomains: []string{"127.0.0.1"},
		Tools:          map[string]ToolSpec{"browser_take_screenshot": {Mode: ModeRead}},
	}
	valid := []string{"page.png", "report-2026.pdf", "shot_1.webp"}
	for _, name := range valid {
		if err := validateBrowserArgs(cfg, "browser_take_screenshot", map[string]any{"filename": name}); err != nil {
			t.Fatalf("expected valid filename %q, got %v", name, err)
		}
	}

	invalid := []struct {
		key  string
		val  any
		want string
	}{
		{"filename", "", "empty_filename"},
		{"filename", "   ", "empty_filename"},
		{"filename", "shot\n.png", "control_char"},
		{"path", "/etc/passwd", "absolute_path"},
		{"output_path", `C:\temp\shot.png`, "absolute_path"},
		{"download_path", "../escape.png", "path_traversal"},
		{"save_path", "sub/shot.png", "path_separator"},
		{"filename", `sub\shot.png`, "path_separator"},
		{"filename", ".hidden.png", "hidden_filename"},
		{"filename", strings.Repeat("a", MaxBrowserArgFilenameLen+1) + ".png", "filename_too_long"},
		{"filename", 42, "must be a string"},
	}
	for _, tc := range invalid {
		err := validateBrowserArgs(cfg, "browser_take_screenshot", map[string]any{tc.key: tc.val})
		if err == nil || !strings.Contains(err.Error(), tc.want) {
			t.Fatalf("validateBrowserArgs(%s=%v) = %v, want substring %q", tc.key, tc.val, err, tc.want)
		}
	}
}

func TestBrowserCommandIsolationInjection(t *testing.T) {
	ws := &browserSessionWorkspace{
		rootDir:    "/tmp/wb-root",
		profileDir: "/tmp/wb-root/profile",
		outputDir:  "/tmp/wb-root/output",
		tmpDir:     "/tmp/wb-root/tmp",
	}
	pw := ws.commandWithIsolation([]string{"/usr/bin/env", "npx", "-y", "@playwright/mcp@latest", "--headless"})
	joined := strings.Join(pw, " ")
	if !strings.Contains(joined, "--isolated") || !strings.Contains(joined, "--output-dir /tmp/wb-root/output") {
		t.Fatalf("playwright command missing isolation/output-dir: %v", pw)
	}

	// Already-present --isolated is not duplicated.
	pw2 := ws.commandWithIsolation([]string{"/usr/bin/env", "npx", "-y", "@playwright/mcp@latest", "--headless", "--isolated"})
	if strings.Count(strings.Join(pw2, " "), "--isolated") != 1 {
		t.Fatalf("playwright --isolated duplicated: %v", pw2)
	}

	cdt := ws.commandWithIsolation([]string{"/usr/bin/env", "npx", "-y", "chrome-devtools-mcp@latest"})
	if !strings.Contains(strings.Join(cdt, " "), "--isolated") {
		t.Fatalf("chrome-devtools-mcp missing --isolated: %v", cdt)
	}

	// Custom / test helper commands are left untouched so non-browser flag parsers never choke.
	custom := ws.commandWithIsolation([]string{"/usr/bin/env", "test-bin", "-test.run=Foo"})
	if strings.Join(custom, " ") != "/usr/bin/env test-bin -test.run=Foo" {
		t.Fatalf("unexpected mutation of custom command: %v", custom)
	}
}

func TestBrowserSessionEphemeralIsolationCaptureAndCleanup(t *testing.T) {
	exe, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	t.Setenv("XDG_CONFIG_HOME", "/tmp/personal-operator-xdg-config")
	t.Setenv("XDG_CACHE_HOME", "/tmp/personal-operator-xdg-cache")

	cfgJSON, err := json.Marshal(map[string]any{
		"schema":          SchemaV1,
		"name":            "browser",
		"transport":       TransportStdio,
		"session_scoped":  true,
		"allowed_domains": []string{"127.0.0.1", "localhost"},
		"command":         []string{"/usr/bin/env", "GO_WANT_BROWSER_CAPTURE_MCP=1", exe, "-test.run=TestHelperBrowserCaptureMockMCP"},
		"tools": map[string]any{
			"browser_navigate":        map[string]any{"mode": ModeRead},
			"browser_take_screenshot": map[string]any{"mode": ModeRead},
			"browser_snapshot":        map[string]any{"mode": ModeRead},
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

	epCtx := EpisodeContext{EpisodeID: "ep-browser-capture"}

	// 1. Navigate verifies isolated profile, output dir, CWD, TMPDIR, and XDG_* homes.
	navRec, err := gw.Call(context.Background(), epCtx, "browser", "browser_navigate", map[string]any{
		"url": "http://127.0.0.1:7644/surface",
	})
	if err != nil {
		t.Fatalf("browser_navigate: %v", err)
	}
	var envReport struct {
		CWD        string `json:"cwd"`
		ProfileDir string `json:"profile_dir"`
		OutputDir  string `json:"output_dir"`
		TmpDir     string `json:"tmpdir"`
		XDGConfig  string `json:"xdg_config"`
		XDGCache   string `json:"xdg_cache"`
		XDGData    string `json:"xdg_data"`
	}
	if err := json.Unmarshal([]byte(navRec.Response), &envReport); err != nil {
		t.Fatalf("decode nav response: %v", err)
	}
	if envReport.OutputDir == "" || envReport.ProfileDir == "" || envReport.TmpDir == "" {
		t.Fatalf("missing isolated browser dirs: %+v", envReport)
	}
	if envReport.CWD != envReport.OutputDir {
		t.Fatalf("child CWD=%q, want outputDir=%q", envReport.CWD, envReport.OutputDir)
	}
	ephemeralRoot := filepath.Dir(envReport.OutputDir)
	for label, p := range map[string]string{
		"profile":    envReport.ProfileDir,
		"tmp":        envReport.TmpDir,
		"xdg_config": envReport.XDGConfig,
		"xdg_cache":  envReport.XDGCache,
		"xdg_data":   envReport.XDGData,
	} {
		if !strings.HasPrefix(p, ephemeralRoot+string(filepath.Separator)) {
			t.Fatalf("%s=%q escapes ephemeral root %q", label, p, ephemeralRoot)
		}
	}
	if strings.Contains(envReport.XDGConfig, "personal-operator") {
		t.Fatalf("ambient XDG_CONFIG_HOME leaked into browser child: %q", envReport.XDGConfig)
	}

	// 2. Screenshot + downloads capture: allowed regular files + inline PNG captured;
	//    symlink and .sh script strictly refused.
	shotRec, err := gw.Call(context.Background(), epCtx, "browser", "browser_take_screenshot", map[string]any{
		"filename": "viewport.png",
	})
	if err != nil {
		t.Fatalf("browser_take_screenshot: %v", err)
	}
	byName := map[string]CapturedArtifact{}
	for _, a := range shotRec.CapturedArtifacts {
		byName[a.Name] = a
	}
	if len(byName) != 3 {
		t.Fatalf("expected 3 captured artifacts (network.har, report.pdf, screenshot.png), got %d: %+v", len(byName), shotRec.CapturedArtifacts)
	}
	if _, leaked := byName["evil.sh"]; leaked {
		t.Fatal("disallowed .sh script was captured")
	}
	if _, leaked := byName["escape.txt"]; leaked {
		t.Fatal("symlink escape.txt was captured")
	}
	pdfArt, ok := byName["report.pdf"]
	if !ok || pdfArt.Kind != "document" || pdfArt.MimeType != "application/pdf" || !bytes.Contains(pdfArt.Data, []byte("%PDF-1.4")) {
		t.Fatalf("unexpected report.pdf artifact: %+v", pdfArt)
	}
	harArt, ok := byName["network.har"]
	if !ok || harArt.Kind != "trace" || !bytes.Contains(harArt.Data, []byte(`"version":"1.2"`)) {
		t.Fatalf("unexpected network.har artifact: %+v", harArt)
	}
	pngArt, ok := byName["screenshot.png"]
	wantPNGSum := sha256.Sum256(testTinyPNGBytes)
	if !ok || pngArt.Kind != "screenshot" || pngArt.MimeType != "image/png" || pngArt.SHA256 != hex.EncodeToString(wantPNGSum[:]) {
		t.Fatalf("unexpected screenshot.png artifact: %+v", pngArt)
	}

	// 3. Subsequent call on the same warm session does NOT re-capture consumed files.
	snapRec, err := gw.Call(context.Background(), epCtx, "browser", "browser_snapshot", nil)
	if err != nil {
		t.Fatalf("browser_snapshot: %v", err)
	}
	if len(snapRec.CapturedArtifacts) != 0 {
		t.Fatalf("expected 0 artifacts on clean snapshot call, got %d", len(snapRec.CapturedArtifacts))
	}

	// 4. Path traversal argument is refused before touching the child.
	if _, err := gw.Call(context.Background(), epCtx, "browser", "browser_take_screenshot", map[string]any{
		"filename": "../escape.png",
	}); err == nil || !strings.Contains(err.Error(), "path_traversal") {
		t.Fatalf("expected path_traversal refusal, got %v", err)
	}

	// 5. Close deletes the entire ephemeral profile/output root cleanly.
	if err := gw.Close(); err != nil {
		t.Fatalf("gw.Close: %v", err)
	}
	if _, err := os.Stat(ephemeralRoot); !os.IsNotExist(err) {
		t.Fatalf("expected ephemeral root %q to be removed on Close, stat err=%v", ephemeralRoot, err)
	}
}
