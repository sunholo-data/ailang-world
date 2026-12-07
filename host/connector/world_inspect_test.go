package connector

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

func TestWorldInspectParseConfigAndStarterFile(t *testing.T) {
	// Reject non-read mode on world-inspect.
	_, err := ParseConfig([]byte(`{
		"schema": "world/connector/v1",
		"name": "world-inspect",
		"transport": "world-inspect",
		"tools": {
			"service_status": {"mode": "write"}
		}
	}`))
	if err == nil || !strings.Contains(err.Error(), `must have mode "read"`) {
		t.Fatalf("expected read-only mode enforcement, got %v", err)
	}

	path := filepath.Join("..", "..", "apps", "world-assistant", "world-inspect.connector.json")
	cfg, err := LoadConfig(path, "")
	if err != nil {
		t.Fatalf("LoadConfig(%s): %v", path, err)
	}
	if cfg.Name != "world-inspect" {
		t.Errorf("name = %q, want world-inspect", cfg.Name)
	}
	if cfg.Transport != TransportWorldInspect {
		t.Errorf("transport = %q, want %q", cfg.Transport, TransportWorldInspect)
	}
	wantTools := []string{
		"service_status",
		"session_list",
		"allowance_list",
		"app_list",
		"episode_report",
		"why",
		"surface_resources",
		"loopback_screenshot",
	}
	if len(cfg.Tools) != len(wantTools) {
		t.Fatalf("tools len = %d, want %d", len(cfg.Tools), len(wantTools))
	}
	for _, tn := range wantTools {
		spec, ok := cfg.Tools[tn]
		if !ok {
			t.Errorf("missing tool %q", tn)
			continue
		}
		if spec.Mode != ModeRead {
			t.Errorf("tool %q mode = %q, want %q", tn, spec.Mode, ModeRead)
		}
	}
}

func TestWorldInspectAllToolsAndValidation(t *testing.T) {
	path := filepath.Join("..", "..", "apps", "world-assistant", "world-inspect.connector.json")
	cfg, err := LoadConfig(path, "")
	if err != nil {
		t.Fatal(err)
	}
	gw, err := NewGateway([]*Config{cfg}, []Grant{
		{Scope: "connector:world-inspect:read", Budget: 50},
	})
	if err != nil {
		t.Fatal(err)
	}

	var gotBin string
	var gotArgs []string
	var lastUserDataDir string
	gw.SetInspectRunner(func(ctx context.Context, bin string, args []string) (string, error) {
		gotBin = bin
		gotArgs = append([]string(nil), args...)
		// Simulate headless Chrome writing the screenshot file when invoked with --screenshot=...
		for _, a := range args {
			if strings.HasPrefix(a, "--user-data-dir=") {
				lastUserDataDir = strings.TrimPrefix(a, "--user-data-dir=")
				if _, err := os.Stat(lastUserDataDir); err != nil {
					return "", errors.New("expected temporary user-data-dir to exist during run")
				}
			}
			if strings.HasPrefix(a, "--screenshot=") {
				shotPath := strings.TrimPrefix(a, "--screenshot=")
				if err := os.WriteFile(shotPath, []byte("\x89PNG\r\n\x1a\nFAKEPNGDATA"), 0o600); err != nil {
					return "", err
				}
			}
		}
		return `{"ok":true}`, nil
	})

	var gotHTTPURL string
	var gotCookieHeader string
	gw.SetInspectHTTP(func(ctx context.Context, req *http.Request) (*http.Response, error) {
		gotHTTPURL = req.URL.String()
		gotCookieHeader = req.Header.Get("Cookie")
		return &http.Response{
			StatusCode: http.StatusOK,
			Body:       io.NopCloser(strings.NewReader(`{"schema":"world/surface-resources/v1","warnings":[]}`)),
			Header:     make(http.Header),
		}, nil
	})

	repoRoot := t.TempDir()
	epCtx := EpisodeContext{EpisodeID: "ep-inspect", RepoRoot: repoRoot}

	// 1-4. Simple CLI read tools.
	cliCases := []struct {
		tool string
		args map[string]any
		want []string
	}{
		{"service_status", nil, []string{"service", "status"}},
		{"session_list", nil, []string{"session", "list"}},
		{"allowance_list", nil, []string{"allowance", "list"}},
		{"app_list", nil, []string{"app", "list", "--json"}},
		{"episode_report", map[string]any{"episode": "ep-2026-01"}, []string{"episode", "report", "ep-2026-01", "--json"}},
		{"why", map[string]any{"entry": 42}, []string{"why", "42"}},
	}
	for _, tc := range cliCases {
		rec, err := gw.Call(context.Background(), epCtx, "world-inspect", tc.tool, tc.args)
		if err != nil {
			t.Fatalf("%s: %v", tc.tool, err)
		}
		if rec.Truth != TruthClaimed {
			t.Fatalf("%s truth = %q, want %q", tc.tool, rec.Truth, TruthClaimed)
		}
		if gotBin == "" {
			t.Fatalf("%s: expected non-empty daemon binary path", tc.tool)
		}
		if !reflect.DeepEqual(gotArgs, tc.want) {
			t.Fatalf("%s args = %v, want %v", tc.tool, gotArgs, tc.want)
		}
	}

	// 7. surface_resources default port and custom port.
	rec, err := gw.Call(context.Background(), epCtx, "world-inspect", "surface_resources", nil)
	if err != nil {
		t.Fatalf("surface_resources default: %v", err)
	}
	if gotHTTPURL != "http://127.0.0.1:7644/surface/resources.json" {
		t.Fatalf("surface_resources default URL = %q", gotHTTPURL)
	}
	if gotCookieHeader != "" {
		t.Fatalf("expected no Cookie header, got %q", gotCookieHeader)
	}
	if !strings.Contains(rec.Response, "world/surface-resources/v1") {
		t.Fatalf("unexpected surface_resources response: %s", rec.Response)
	}

	if _, err := gw.Call(context.Background(), epCtx, "world-inspect", "surface_resources", map[string]any{"port": 8080}); err != nil {
		t.Fatalf("surface_resources custom port: %v", err)
	}
	if gotHTTPURL != "http://127.0.0.1:8080/surface/resources.json" {
		t.Fatalf("surface_resources custom URL = %q", gotHTTPURL)
	}

	// 8. loopback_screenshot happy path (default out_path & clamped dimensions).
	lastUserDataDir = ""
	rec, err = gw.Call(context.Background(), epCtx, "world-inspect", "loopback_screenshot", map[string]any{
		"url":    "http://127.0.0.1:7644/surface#heads",
		"width":  100,  // clamped to 320
		"height": 9999, // clamped to 2560
	})
	if err != nil {
		t.Fatalf("loopback_screenshot: %v", err)
	}
	if lastUserDataDir == "" {
		t.Fatal("expected --user-data-dir flag to be passed to headless Chrome")
	}
	if _, err := os.Stat(lastUserDataDir); !os.IsNotExist(err) {
		t.Fatalf("expected temp --user-data-dir %q to be cleaned up, stat err=%v", lastUserDataDir, err)
	}
	var shotResp struct {
		OK     bool   `json:"ok"`
		URL    string `json:"url"`
		Path   string `json:"path"`
		Bytes  int64  `json:"bytes"`
		Width  int    `json:"width"`
		Height int    `json:"height"`
	}
	if err := json.Unmarshal([]byte(rec.Response), &shotResp); err != nil {
		t.Fatalf("unmarshal screenshot response: %v (%s)", err, rec.Response)
	}
	if !shotResp.OK || shotResp.Path != "out/review/screenshot.png" || shotResp.Width != 320 || shotResp.Height != 2560 || shotResp.Bytes <= 0 {
		t.Fatalf("unexpected screenshot result: %+v", shotResp)
	}
	wantAbs := filepath.Join(repoRoot, "out", "review", "screenshot.png")
	if _, err := os.Stat(wantAbs); err != nil {
		t.Fatalf("expected screenshot file at %s: %v", wantAbs, err)
	}

	// Verify localhost URL and custom out_path work too.
	rec, err = gw.Call(context.Background(), epCtx, "world-inspect", "loopback_screenshot", map[string]any{
		"url":      "http://localhost:7644/surface",
		"out_path": "out/review/before.png",
	})
	if err != nil {
		t.Fatalf("loopback_screenshot localhost: %v", err)
	}
	if !strings.Contains(rec.Response, `"path":"out/review/before.png"`) {
		t.Fatalf("unexpected custom path response: %s", rec.Response)
	}

	// Argument validation refusals.
	badCalls := []struct {
		name string
		tool string
		args map[string]any
		sub  string
	}{
		{"episode_report missing", "episode_report", nil, "missing required argument"},
		{"episode_report leading dash", "episode_report", map[string]any{"episode": "--all"}, "must not start with '-'"},
		{"episode_report whitespace", "episode_report", map[string]any{"episode": "ep 1"}, "must not contain whitespace"},
		{"episode_report control char", "episode_report", map[string]any{"episode": "ep\n1"}, "control characters"},
		{"why missing", "why", nil, "missing required integer argument"},
		{"why zero", "why", map[string]any{"entry": 0}, "positive integer"},
		{"why negative", "why", map[string]any{"entry": -3}, "positive integer"},
		{"surface_resources invalid port 0", "surface_resources", map[string]any{"port": 0}, "between 1 and 65535"},
		{"surface_resources invalid port high", "surface_resources", map[string]any{"port": 70000}, "between 1 and 65535"},
		{"surface_resources non-int port", "surface_resources", map[string]any{"port": "abc"}, "between 1 and 65535"},
	}
	for _, tc := range badCalls {
		t.Run(tc.name, func(t *testing.T) {
			_, err := gw.Call(context.Background(), epCtx, "world-inspect", tc.tool, tc.args)
			if err == nil || !strings.Contains(err.Error(), tc.sub) {
				t.Fatalf("got err=%v, want substring %q", err, tc.sub)
			}
		})
	}
}

func TestWorldInspectLoopbackScreenshotSecurityRefusals(t *testing.T) {
	path := filepath.Join("..", "..", "apps", "world-assistant", "world-inspect.connector.json")
	cfg, err := LoadConfig(path, "")
	if err != nil {
		t.Fatal(err)
	}
	gw, err := NewGateway([]*Config{cfg}, []Grant{
		{Scope: "connector:world-inspect:read", Budget: 50},
	})
	if err != nil {
		t.Fatal(err)
	}
	called := false
	gw.SetInspectRunner(func(ctx context.Context, bin string, args []string) (string, error) {
		called = true
		return "", nil
	})

	repoRoot := t.TempDir()
	epCtx := EpisodeContext{EpisodeID: "ep-sec", RepoRoot: repoRoot}

	cases := []struct {
		name string
		ep   EpisodeContext
		args map[string]any
		sub  string
	}{
		{"missing url", epCtx, map[string]any{}, "missing required argument"},
		{"https external", epCtx, map[string]any{"url": "https://example.com"}, `only "http" loopback URLs`},
		{"https loopback", epCtx, map[string]any{"url": "https://127.0.0.1:7644/"}, `only "http" loopback URLs`},
		{"non-loopback ip", epCtx, map[string]any{"url": "http://10.0.0.1:7644/surface"}, "only 127.0.0.1 or localhost allowed"},
		{"file scheme", epCtx, map[string]any{"url": "file:///etc/passwd"}, `only "http" loopback URLs`},
		{"userinfo in url", epCtx, map[string]any{"url": "http://user:pass@127.0.0.1:7644/"}, "must not contain userinfo"},
		{"control char in url", epCtx, map[string]any{"url": "http://127.0.0.1:7644/\nfoo"}, "control characters"},
		{"path traversal", epCtx, map[string]any{"url": "http://127.0.0.1:7644/", "out_path": "../escape.png"}, `must not contain ".."`},
		{"nested traversal", epCtx, map[string]any{"url": "http://127.0.0.1:7644/", "out_path": "out/../../escape.png"}, `must not contain ".."`},
		{"absolute out_path", epCtx, map[string]any{"url": "http://127.0.0.1:7644/", "out_path": "/etc/passwd.png"}, "must be a relative path"},
		{"backslash out_path", epCtx, map[string]any{"url": "http://127.0.0.1:7644/", "out_path": `out\review\shot.png`}, "backslashes"},
		{"non-png out_path", epCtx, map[string]any{"url": "http://127.0.0.1:7644/", "out_path": "out/review/shot.jpg"}, `must end with ".png"`},
		{"control char out_path", epCtx, map[string]any{"url": "http://127.0.0.1:7644/", "out_path": "out/review/a\nb.png"}, "control characters"},
		{"empty repo root", EpisodeContext{EpisodeID: "ep-noroot"}, map[string]any{"url": "http://127.0.0.1:7644/"}, "repo root is required"},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			called = false
			_, err := gw.Call(context.Background(), tc.ep, "world-inspect", "loopback_screenshot", tc.args)
			if err == nil || !strings.Contains(err.Error(), tc.sub) {
				t.Fatalf("got err=%v, want substring %q", err, tc.sub)
			}
			if called {
				t.Fatal("runner must not be invoked on refused screenshot request")
			}
		})
	}
}

func TestWorldInspectSurfaceResourcesBoundedReadAndRedaction(t *testing.T) {
	repoRoot := t.TempDir()
	secretDir := t.TempDir()
	const secretVal = "world_inspect_secret_token_xyz"
	secretPath := writeSecretFile(t, secretDir, "inspect.tok", secretVal, 0o600)

	rawCfg, err := json.Marshal(map[string]any{
		"schema":    SchemaV1,
		"name":      "world-inspect",
		"transport": TransportWorldInspect,
		"secrets": map[string]any{
			"INSPECT_SECRET": map[string]any{
				"provider": SecretProviderFile0600,
				"path":     secretPath,
			},
		},
		"tools": map[string]any{
			"surface_resources": map[string]any{"mode": ModeRead},
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	cfg, err := ParseConfig(rawCfg)
	if err != nil {
		t.Fatal(err)
	}
	gw, err := NewGateway([]*Config{cfg}, []Grant{{Scope: "connector:world-inspect:read", Budget: 10}})
	if err != nil {
		t.Fatal(err)
	}
	epCtx := EpisodeContext{EpisodeID: "ep-bound", RepoRoot: repoRoot}

	// 1. Oversized 512 KiB response is bounded to 256 KiB and redacted.
	bigBody := append([]byte(secretVal+":"), bytes.Repeat([]byte("a"), 512<<10)...)
	gw.SetInspectHTTP(func(ctx context.Context, req *http.Request) (*http.Response, error) {
		return &http.Response{
			StatusCode: http.StatusOK,
			Body:       io.NopCloser(bytes.NewReader(bigBody)),
			Header:     make(http.Header),
		}, nil
	})
	rec, err := gw.Call(context.Background(), epCtx, "world-inspect", "surface_resources", nil)
	if err != nil {
		t.Fatalf("surface_resources bounded: %v", err)
	}
	if strings.Contains(rec.Response, secretVal) {
		t.Fatal("secret leaked in surface_resources response")
	}
	if !strings.Contains(rec.Response, "[REDACTED:INSPECT_SECRET]") {
		t.Fatal("expected redaction marker in surface_resources response")
	}
	// Redacted replacement is slightly shorter than secretVal, so length stays <= maxSurfaceResourcesBytes.
	if len(rec.Response) > maxSurfaceResourcesBytes {
		t.Fatalf("response length = %d, want <= %d", len(rec.Response), maxSurfaceResourcesBytes)
	}

	// 2. Non-200 HTTP error body is redacted.
	gw.SetInspectHTTP(func(ctx context.Context, req *http.Request) (*http.Response, error) {
		return &http.Response{
			StatusCode: http.StatusInternalServerError,
			Body:       io.NopCloser(strings.NewReader("fail with " + secretVal)),
			Header:     make(http.Header),
		}, nil
	})
	_, err = gw.Call(context.Background(), epCtx, "world-inspect", "surface_resources", nil)
	if err == nil {
		t.Fatal("expected HTTP 500 error")
	}
	if strings.Contains(err.Error(), secretVal) {
		t.Fatalf("secret leaked in HTTP error: %v", err)
	}
	if !strings.Contains(err.Error(), "[REDACTED:INSPECT_SECRET]") {
		t.Fatalf("expected redaction marker in HTTP error: %v", err)
	}
}
