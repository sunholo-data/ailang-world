package daemon

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"image"
	"image/color"
	"image/png"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/sunholo-data/ailang-world/host/authority"
	"github.com/sunholo-data/ailang-world/host/broker"
	"github.com/sunholo-data/ailang-world/host/connector"
)

func makeTestPNGBytes(t *testing.T, w, h int) []byte {
	t.Helper()
	img := image.NewNRGBA(image.Rect(0, 0, w, h))
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			img.SetNRGBA(x, y, color.NRGBA{R: 30, G: 140, B: 220, A: 255})
		}
	}
	var buf bytes.Buffer
	if err := png.Encode(&buf, img); err != nil {
		t.Fatal(err)
	}
	return buf.Bytes()
}

func TestDaemonChromeBrowserMCPEndToEndAppRunsAndReadImage(t *testing.T) {
	tmp := t.TempDir()
	connDir := filepath.Join(tmp, "connectors")
	wsRoot := filepath.Join(tmp, "ws")
	epID := "ep-chrome-e2e"
	epDir := filepath.Join(wsRoot, epID)
	if err := os.MkdirAll(connDir, 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Join(epDir, "pkg", "ui"), 0o700); err != nil {
		t.Fatal(err)
	}

	shippedConnector, err := os.ReadFile(filepath.Join("..", "..", "apps", "chrome", "chrome.connector.json"))
	if err != nil {
		t.Fatalf("read apps/chrome/chrome.connector.json: %v", err)
	}
	if err := os.WriteFile(filepath.Join(connDir, "chrome.json"), shippedConnector, 0o600); err != nil {
		t.Fatal(err)
	}

	var logBuf bytes.Buffer
	dbPath := filepath.Join(tmp, "world.db")
	credPath := filepath.Join(tmp, "credentials.db")
	d, err := New(boundedTestContext(t), Config{
		BindHost:        DefaultBindHost,
		SurfaceOrigins:  []string{"http://localhost:7644"},
		DBPath:          dbPath,
		CredentialsPath: credPath,
		WorkspaceRoot:   wsRoot,
		ConnectorsDir:   connDir,
		ErrorLog:        &logBuf,
	})
	if err != nil {
		t.Fatalf("daemon.New: %v", err)
	}
	defer d.Close()

	pngBytes := makeTestPNGBytes(t, 64, 48)
	pngSum := sha256.Sum256(pngBytes)
	pngHex := hex.EncodeToString(pngSum[:])
	pdfBytes := []byte("%PDF-1.7\nbrowser-e2e-artifact\n%%EOF\n")
	pdfSum := sha256.Sum256(pdfBytes)
	pdfHex := hex.EncodeToString(pdfSum[:])

	d.connectors.setChromeRunner(func(_ context.Context, _ string, args []string) (string, error) {
		for _, a := range args {
			if out, ok := strings.CutPrefix(a, "--screenshot="); ok {
				if err := os.WriteFile(out, pngBytes, 0o600); err != nil {
					return "", err
				}
			}
		}
		return "<html><body><h1>Sunholo Confined Browser</h1></body></html>", nil
	})
	d.connectors.setChromeHTTP(func(_ context.Context, req *http.Request) (*http.Response, error) {
		h := make(http.Header)
		h.Set("Content-Type", "application/pdf")
		return &http.Response{
			StatusCode: http.StatusOK,
			Header:     h,
			Body:       io.NopCloser(bytes.NewReader(pdfBytes)),
		}, nil
	})

	// 1. Directory summary reports transport "chrome" and command_summary "chrome".
	dirConnectors := d.readDirectoryConnectors()
	if len(dirConnectors) != 1 || dirConnectors[0].Name != "chrome" || dirConnectors[0].Transport != connector.TransportChrome || dirConnectors[0].CommandSummary != "chrome" {
		t.Fatalf("unexpected directory connectors: %+v", dirConnectors)
	}

	now := time.Now().Unix()
	exp := now + 3600
	tokFull, _, _, err := authority.Mint(boundedTestContext(t), testCreds(t, d), epID,
		[]broker.Capability{
			{Effect: "Workspace.Read", Scope: "worktree", Budget: 20, ExpiresAt: exp},
			{Effect: "Workspace.Write", Scope: "worktree", Budget: 20, ExpiresAt: exp},
			{Effect: EffectMcpCall, Scope: "connector:chrome:browse:*.sunholo.com", Budget: 10, ExpiresAt: exp},
			{Effect: EffectMcpCall, Scope: "connector:chrome:act", Budget: 10, ExpiresAt: exp},
		},
		3600, now, nil)
	if err != nil {
		t.Fatal(err)
	}

	// Read-only session (no Workspace.Write) can capture into world/app-run/v1,
	// but MUST NOT write into the worktree via out_path.
	tokReadOnly, _, _, err := authority.Mint(boundedTestContext(t), testCreds(t, d), epID,
		[]broker.Capability{
			{Effect: "Workspace.Read", Scope: "worktree", Budget: 10, ExpiresAt: exp},
			{Effect: EffectMcpCall, Scope: "connector:chrome:browse:*.sunholo.com", Budget: 5, ExpiresAt: exp},
		},
		3600, now+1, nil)
	if err != nil {
		t.Fatal(err)
	}

	handler := d.Handler()
	postMCP := func(tok string, payload any) *httptest.ResponseRecorder {
		raw, _ := json.Marshal(payload)
		req := httptest.NewRequest(http.MethodPost, "/mcp/", bytes.NewReader(raw))
		req.Header.Set("Authorization", "Bearer "+tok)
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("Accept", "application/json, text/event-stream")
		w := httptest.NewRecorder()
		handler.ServeHTTP(w, req)
		return w
	}

	// 2. tools/list projects all 4 chrome tools plus workspace-read-image.
	listResp := postMCP(tokFull, map[string]any{"jsonrpc": "2.0", "id": 1, "method": "tools/list", "params": map[string]any{}})
	if listResp.Code != http.StatusOK {
		t.Fatalf("tools/list HTTP %d: %s", listResp.Code, listResp.Body.String())
	}
	for _, wantTool := range []string{
		"connector__chrome__screenshot",
		"connector__chrome__dump_dom",
		"connector__chrome__download",
		"connector__chrome__act",
		"workspace-read-image",
	} {
		if !strings.Contains(listResp.Body.String(), `"`+wantTool+`"`) {
			t.Fatalf("tools/list missing %q: %s", wantTool, listResp.Body.String())
		}
	}

	// 3. tools/call connector__chrome__screenshot captures into world/app-run/v1 AND worktree,
	//    and workspace-read-image immediately inspects the captured PNG!
	shotCall := postMCP(tokFull, map[string]any{
		"jsonrpc": "2.0",
		"id":      2,
		"method":  "tools/call",
		"params": map[string]any{
			"name": "connector__chrome__screenshot",
			"arguments": map[string]any{
				"url":      "https://docs.sunholo.com/visual-qa",
				"out_path": "out/review/visual-qa.png",
			},
		},
	})
	if shotCall.Code != http.StatusOK || strings.Contains(shotCall.Body.String(), `"isError":true`) {
		t.Fatalf("connector__chrome__screenshot failed (%d): %s", shotCall.Code, shotCall.Body.String())
	}

	imgReadCall := postMCP(tokFull, map[string]any{
		"jsonrpc": "2.0",
		"id":      3,
		"method":  "tools/call",
		"params": map[string]any{
			"name": "workspace-read-image",
			"arguments": map[string]any{
				"path": "out/review/visual-qa.png",
			},
		},
	})
	if imgReadCall.Code != http.StatusOK || strings.Contains(imgReadCall.Body.String(), `"isError":true`) || !strings.Contains(imgReadCall.Body.String(), `"image/png"`) {
		t.Fatalf("workspace-read-image on captured screenshot failed (%d): %s", imgReadCall.Code, imgReadCall.Body.String())
	}

	// 4. tools/call connector__chrome__download captures PDF into world/app-run/v1.
	dlCall := postMCP(tokFull, map[string]any{
		"jsonrpc": "2.0",
		"id":      4,
		"method":  "tools/call",
		"params": map[string]any{
			"name": "connector__chrome__download",
			"arguments": map[string]any{
				"url": "https://docs.sunholo.com/assets/guide.pdf",
			},
		},
	})
	if dlCall.Code != http.StatusOK || strings.Contains(dlCall.Body.String(), `"isError":true`) {
		t.Fatalf("connector__chrome__download failed (%d): %s", dlCall.Code, dlCall.Body.String())
	}

	// 5. GET /surface/app-runs.json?app=chrome lists both recorded runs and
	//    GET /surface/app-runs/blob downloads both artifacts with matching X-World-SHA256!
	runsReq := httptest.NewRequest(http.MethodGet, "http://localhost:7644/surface/app-runs.json?app=chrome", nil)
	runsW := httptest.NewRecorder()
	handler.ServeHTTP(runsW, runsReq)
	if runsW.Code != http.StatusOK {
		t.Fatalf("GET /surface/app-runs.json?app=chrome HTTP %d: %s", runsW.Code, runsW.Body.String())
	}
	var runsResp surfaceAppRunsResponse
	if err := json.Unmarshal(runsW.Body.Bytes(), &runsResp); err != nil {
		t.Fatalf("unmarshal /surface/app-runs.json: %v", err)
	}
	if len(runsResp.Runs) != 2 {
		t.Fatalf("expected 2 chrome app-runs, got %d: %+v", len(runsResp.Runs), runsResp.Runs)
	}

	seenActions := map[string]string{}
	for _, run := range runsResp.Runs {
		if run.Schema != AppRunSchema || run.App != "chrome" || run.Status != "ok" || len(run.Outputs) != 1 {
			t.Fatalf("unexpected chrome AppRunRecord: %+v", run)
		}
		out := run.Outputs[0]
		seenActions[run.Action] = out.SHA256

		blobReq := httptest.NewRequest(http.MethodGet, "http://localhost:7644"+out.DownloadURL, nil)
		blobW := httptest.NewRecorder()
		handler.ServeHTTP(blobW, blobReq)
		if blobW.Code != http.StatusOK {
			t.Fatalf("GET %s HTTP %d: %s", out.DownloadURL, blobW.Code, blobW.Body.String())
		}
		if gotSHA := blobW.Header().Get("X-World-SHA256"); gotSHA != out.SHA256 {
			t.Fatalf("blob X-World-SHA256 = %q, want %q", gotSHA, out.SHA256)
		}
		if !strings.Contains(blobW.Header().Get("Content-Disposition"), "attachment") {
			t.Fatalf("expected attachment Content-Disposition on %s, got %q", out.DownloadURL, blobW.Header().Get("Content-Disposition"))
		}
	}
	if seenActions["screenshot"] != pngHex || seenActions["download"] != pdfHex {
		t.Fatalf("recorded action digests = %+v, want screenshot=%s download=%s", seenActions, pngHex, pdfHex)
	}

	// 6. Read-only session (no Workspace.Write) refuses out_path worktree writes,
	//    while omitting out_path still captures into world/app-run/v1.
	roWriteAttempt := postMCP(tokReadOnly, map[string]any{
		"jsonrpc": "2.0",
		"id":      5,
		"method":  "tools/call",
		"params": map[string]any{
			"name": "connector__chrome__screenshot",
			"arguments": map[string]any{
				"url":      "https://docs.sunholo.com/visual-qa",
				"out_path": "out/review/smuggled.png",
			},
		},
	})
	if !strings.Contains(roWriteAttempt.Body.String(), `"error":`) && !strings.Contains(roWriteAttempt.Body.String(), `"isError":true`) {
		t.Fatalf("expected read-only session to refuse out_path write, got: %s", roWriteAttempt.Body.String())
	}
	if !strings.Contains(logBuf.String(), "requires a Workspace.Write grant") {
		t.Fatalf("expected operator refusal log naming Workspace.Write grant, got: %s", logBuf.String())
	}
	if _, statErr := os.Stat(filepath.Join(epDir, "out", "review", "smuggled.png")); !os.IsNotExist(statErr) {
		t.Fatalf("read-only session created worktree file: statErr=%v", statErr)
	}

	roAppRunOnly := postMCP(tokReadOnly, map[string]any{
		"jsonrpc": "2.0",
		"id":      6,
		"method":  "tools/call",
		"params": map[string]any{
			"name": "connector__chrome__screenshot",
			"arguments": map[string]any{
				"url": "https://docs.sunholo.com/read-only-check",
			},
		},
	})
	if roAppRunOnly.Code != http.StatusOK || strings.Contains(roAppRunOnly.Body.String(), `"isError":true`) {
		t.Fatalf("read-only session app-run-only screenshot failed (%d): %s", roAppRunOnly.Code, roAppRunOnly.Body.String())
	}

	// 7. Package-narrowed SessionBinding (`Workspace.Write` on `package:pkg/ui`)
	//    narrows EpisodeContext.PackageDir, refusing out_path outside pkg/ui.
	pkgBinding := &authority.SessionBinding{
		EpisodeID: epID,
		CreatedAt: now + 2,
		ExpiresAt: now + 3602,
		Caps: []broker.Capability{
			{Effect: "Workspace.Write", Scope: "package:pkg/ui", Budget: 5},
			{Effect: EffectMcpCall, Scope: "connector:chrome:browse:*.sunholo.com", Budget: 5},
		},
	}
	if _, err := d.connectors.Call(boundedTestContext(t), pkgBinding, "chrome", "screenshot", map[string]any{
		"url":      "https://docs.sunholo.com/visual-qa",
		"out_path": "out/outside-pkg.png",
	}); err == nil {
		t.Fatal("expected package-scoped binding to refuse out/outside-pkg.png")
	}
	if _, err := d.connectors.Call(boundedTestContext(t), pkgBinding, "chrome", "screenshot", map[string]any{
		"url":      "https://docs.sunholo.com/visual-qa",
		"out_path": "pkg/ui/shot.png",
	}); err != nil {
		t.Fatalf("package-scoped binding failed valid pkg/ui/shot.png: %v", err)
	}
}
