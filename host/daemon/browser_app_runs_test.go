package daemon

import (
	"bufio"
	"bytes"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"fmt"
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

var daemonTestTinyPNG = func() []byte {
	raw, err := base64.StdEncoding.DecodeString(
		"iVBORw0KGgoAAAANSUhEUgAAAAEAAAABCAQAAAC1HAwCAAAAC0lEQVR42mNk+A8AAQUBAScY42YAAAAASUVORK5CYII=",
	)
	if err != nil {
		panic(err)
	}
	return raw
}()

// TestHelperDaemonBrowserMCP is spawned by browser app-run tests via
// GO_WANT_DAEMON_BROWSER_MCP=1. It writes a downloaded PDF and HAR trace into
// its confined output CWD and returns an inline PNG MCP image content block.
func TestHelperDaemonBrowserMCP(t *testing.T) {
	if os.Getenv("GO_WANT_DAEMON_BROWSER_MCP") != "1" {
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
			case "browser_take_screenshot":
				_ = os.WriteFile(filepath.Join(cwd, "invoice.pdf"), []byte("%PDF-1.4\n%browser-download\n"), 0o600)
				_ = os.WriteFile(filepath.Join(cwd, "trace.json"), []byte(`{"status":200,"url":"http://127.0.0.1:7644/surface"}`), 0o600)
				_ = os.WriteFile(filepath.Join(cwd, "dropper.sh"), []byte("#!/bin/sh\necho blocked\n"), 0o600)
				res, _ := json.Marshal(map[string]any{
					"content": []any{
						map[string]any{"type": "text", "text": "Page URL: http://127.0.0.1:7644/surface\nCaptured screenshot"},
						map[string]any{
							"type":     "image",
							"mimeType": "image/png",
							"data":     base64.StdEncoding.EncodeToString(daemonTestTinyPNG),
						},
					},
				})
				fmt.Printf(`{"jsonrpc":"2.0","id":%s,"result":%s}`+"\n", string(req.ID), string(res))
			default:
				res, _ := json.Marshal(map[string]any{
					"content": []any{
						map[string]any{"type": "text", "text": "Page URL: http://127.0.0.1:7644/surface\nOK"},
					},
				})
				fmt.Printf(`{"jsonrpc":"2.0","id":%s,"result":%s}`+"\n", string(req.ID), string(res))
			}
		}
	}
	os.Exit(0)
}

func TestDaemonBrowserMCPCaptureIntoAppRunsAndAgentRead(t *testing.T) {
	exe, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	tmp := t.TempDir()
	connDir := filepath.Join(tmp, "connectors")
	wsRoot := filepath.Join(tmp, "ws")
	if err := os.MkdirAll(connDir, 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Join(wsRoot, "ep-browser-1"), 0o700); err != nil {
		t.Fatal(err)
	}
	browserCfg, err := json.Marshal(map[string]any{
		"schema":          connector.SchemaV1,
		"name":            "browser",
		"transport":       connector.TransportStdio,
		"session_scoped":  true,
		"allowed_domains": []string{"127.0.0.1", "localhost"},
		"command":         []string{"/usr/bin/env", "GO_WANT_DAEMON_BROWSER_MCP=1", exe, "-test.run=TestHelperDaemonBrowserMCP"},
		"tools": map[string]any{
			"browser_navigate":        map[string]any{"mode": connector.ModeRead},
			"browser_take_screenshot": map[string]any{"mode": connector.ModeRead},
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(connDir, "browser.json"), browserCfg, 0o600); err != nil {
		t.Fatal(err)
	}

	var logBuf bytes.Buffer
	d, err := New(boundedTestContext(t), Config{
		BindHost:        "127.0.0.1",
		SurfaceOrigins:  []string{"http://localhost:7644"},
		DBPath:          filepath.Join(tmp, "world.db"),
		CredentialsPath: filepath.Join(tmp, "credentials.db"),
		WorkspaceRoot:   wsRoot,
		ConnectorsDir:   connDir,
		ErrorLog:        &logBuf,
	})
	if err != nil {
		t.Fatalf("daemon.New: %v", err)
	}
	defer d.Close()

	now := time.Now().Unix()
	tok, _, _, err := authority.Mint(boundedTestContext(t), testCreds(t, d), "ep-browser-1",
		[]broker.Capability{
			{Effect: EffectMcpCall, Scope: "connector:browser:read", Budget: 5, ExpiresAt: now + 3600},
			{Effect: broker.EffectWorkspaceRead, Scope: "app-runs:browser", Budget: 5, ExpiresAt: now + 3600},
		},
		3600, now, nil)
	if err != nil {
		t.Fatal(err)
	}

	handler := d.Handler()
	postMCP := func(body string) *httptest.ResponseRecorder {
		req := httptest.NewRequest("POST", "/mcp/", strings.NewReader(body))
		req.Header.Set("Authorization", "Bearer "+tok)
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("Accept", "application/json, text/event-stream")
		w := httptest.NewRecorder()
		handler.ServeHTTP(w, req)
		return w
	}

	// 1. Agent calls connector__browser__browser_take_screenshot.
	callW := postMCP(`{"jsonrpc":"2.0","id":1,"method":"tools/call","params":{"name":"connector__browser__browser_take_screenshot","arguments":{"filename":"viewport.png"}}}`)
	if callW.Code != 200 {
		t.Fatalf("browser_take_screenshot HTTP %d: %s", callW.Code, callW.Body.String())
	}
	callText := extractMCPToolText(t, callW.Body.Bytes())
	var callRec connector.CallRecord
	if err := json.Unmarshal([]byte(callText), &callRec); err != nil {
		t.Fatalf("unmarshal CallRecord: %v (%s)", err, callText)
	}
	if callRec.AppRunID == "" || callRec.AppRunRef == "" {
		t.Fatalf("expected AppRunID and AppRunRef on browser CallRecord, got %+v", callRec)
	}
	artByName := map[string]connector.ArtifactRef{}
	for _, a := range callRec.Artifacts {
		artByName[a.Name] = a
	}
	if len(artByName) != 3 {
		t.Fatalf("expected 3 persisted browser artifacts (invoice.pdf, trace.json, screenshot.png), got %+v", callRec.Artifacts)
	}
	if _, leaked := artByName["dropper.sh"]; leaked {
		t.Fatal("disallowed dropper.sh must not be persisted to app-runs")
	}
	shotRef, ok := artByName["screenshot.png"]
	if !ok || shotRef.Kind != "screenshot" || shotRef.MimeType != "image/png" {
		t.Fatalf("unexpected screenshot artifact ref: %+v", shotRef)
	}
	wantPNGHex := sha256.Sum256(daemonTestTinyPNG)
	if shotRef.SHA256 != hex.EncodeToString(wantPNGHex[:]) {
		t.Fatalf("screenshot sha256=%q, want %q", shotRef.SHA256, hex.EncodeToString(wantPNGHex[:]))
	}
	pdfRef, ok := artByName["invoice.pdf"]
	if !ok || pdfRef.Kind != "document" || pdfRef.MimeType != "application/pdf" {
		t.Fatalf("unexpected invoice.pdf artifact ref: %+v", pdfRef)
	}
	traceRef, ok := artByName["trace.json"]
	if !ok || traceRef.Kind != "trace" {
		t.Fatalf("unexpected trace.json artifact ref: %+v", traceRef)
	}

	// Verify run.json persisted with EpisodeID and stripped image base64 in preview_json.
	runJSONPath := filepath.Join(d.appRunsRoot(), "browser", callRec.AppRunID, "run.json")
	runRaw, err := os.ReadFile(runJSONPath)
	if err != nil {
		t.Fatalf("read run.json: %v", err)
	}
	var runRec AppRunRecord
	if err := json.Unmarshal(runRaw, &runRec); err != nil {
		t.Fatalf("unmarshal run.json: %v", err)
	}
	if runRec.Schema != AppRunSchema || runRec.EpisodeID != "ep-browser-1" || runRec.App != "browser" {
		t.Fatalf("unexpected run.json metadata: %+v", runRec)
	}
	if strings.Contains(runRec.PreviewJSON, base64.StdEncoding.EncodeToString(daemonTestTinyPNG)) {
		t.Fatalf("preview_json should strip inline base64 image data: %s", runRec.PreviewJSON)
	}

	// 2. Agent discovers the captured run via app-run-list.
	listW := postMCP(`{"jsonrpc":"2.0","id":2,"method":"tools/call","params":{"name":"app-run-list","arguments":{"app":"browser","limit":5}}}`)
	if listW.Code != 200 || !strings.Contains(listW.Body.String(), callRec.AppRunID) || !strings.Contains(listW.Body.String(), "invoice.pdf") {
		t.Fatalf("app-run-list missing browser run (HTTP %d): %s", listW.Code, listW.Body.String())
	}

	// 3. Agent reads screenshot.png back via app-run-read (mode="image", SHA-256 verified).
	readImgBody, _ := json.Marshal(map[string]any{
		"jsonrpc": "2.0",
		"id":      3,
		"method":  "tools/call",
		"params": map[string]any{
			"name": "app-run-read",
			"arguments": map[string]any{
				"ref":             shotRef.Ref,
				"expected_sha256": shotRef.SHA256,
				"mode":            "image",
			},
		},
	})
	readImgW := postMCP(string(readImgBody))
	if readImgW.Code != 200 || !strings.Contains(readImgW.Body.String(), `"type":"image"`) || !strings.Contains(readImgW.Body.String(), `"image/png"`) {
		t.Fatalf("app-run-read mode=image failed (HTTP %d): %s", readImgW.Code, readImgW.Body.String())
	}

	// 4. Agent reads trace.json back via app-run-read (mode="text", SHA-256 verified).
	readTraceBody, _ := json.Marshal(map[string]any{
		"jsonrpc": "2.0",
		"id":      4,
		"method":  "tools/call",
		"params": map[string]any{
			"name": "app-run-read",
			"arguments": map[string]any{
				"ref":             traceRef.Ref,
				"expected_sha256": traceRef.SHA256,
				"mode":            "text",
			},
		},
	})
	readTraceW := postMCP(string(readTraceBody))
	if readTraceW.Code != 200 || !strings.Contains(readTraceW.Body.String(), `http://127.0.0.1:7644/surface`) {
		t.Fatalf("app-run-read trace.json failed (HTTP %d): %s", readTraceW.Code, readTraceW.Body.String())
	}

	// 5. Human downloads invoice.pdf in 1 click via /surface/app-runs/blob?download=1.
	dlReq := httptest.NewRequest("GET", pdfRef.DownloadURL, nil)
	dlReq.Host = "localhost:7644"
	dlW := httptest.NewRecorder()
	handler.ServeHTTP(dlW, dlReq)
	if dlW.Code != 200 {
		t.Fatalf("download invoice.pdf HTTP %d: %s", dlW.Code, dlW.Body.String())
	}
	if !strings.Contains(dlW.Header().Get("Content-Disposition"), "attachment") {
		t.Fatalf("expected attachment Content-Disposition, got %q", dlW.Header().Get("Content-Disposition"))
	}
	if !bytes.Contains(dlW.Body.Bytes(), []byte("%browser-download")) {
		t.Fatalf("unexpected downloaded PDF body: %q", dlW.Body.String())
	}

	// 6. Surface UI POST /surface/apps/connectors/call also captures both
	//    downloaded files and inline screenshots into world/app-run/v1.
	surfReq := httptest.NewRequest("POST", "/surface/apps/connectors/call", strings.NewReader(`{"connector":"browser","tool":"browser_take_screenshot","args":{}}`))
	surfReq.Host = "localhost:7644"
	surfReq.Header.Set("Origin", "http://localhost:7644")
	surfReq.Header.Set("Sec-Fetch-Site", "same-origin")
	surfReq.Header.Set("Content-Type", "application/json")
	surfW := httptest.NewRecorder()
	handler.ServeHTTP(surfW, surfReq)
	if surfW.Code != 200 {
		t.Fatalf("surface browser call HTTP %d: %s", surfW.Code, surfW.Body.String())
	}
	var surfReply surfaceAppConnectorCallReply
	if err := json.Unmarshal(surfW.Body.Bytes(), &surfReply); err != nil {
		t.Fatalf("decode surface reply: %v", err)
	}
	surfNames := map[string]bool{}
	for _, o := range surfReply.Run.Outputs {
		surfNames[o.Name] = true
	}
	for _, want := range []string{"output.json", "invoice.pdf", "trace.json", "screenshot.png"} {
		if !surfNames[want] {
			t.Fatalf("surface browser run missing output %q; got %+v", want, surfReply.Run.Outputs)
		}
	}
	if surfNames["dropper.sh"] {
		t.Fatal("surface browser run must not persist disallowed dropper.sh")
	}
}

// extractMCPToolText extracts the first text content block from a JSON-RPC MCP
// tools/call response (supporting both plain JSON and Streamable HTTP SSE framing).
func extractMCPToolText(t *testing.T, raw []byte) string {
	t.Helper()
	payload := bytes.TrimSpace(raw)
	for _, line := range bytes.Split(payload, []byte("\n")) {
		trimmed := bytes.TrimSpace(line)
		if bytes.HasPrefix(trimmed, []byte("data:")) {
			payload = bytes.TrimSpace(bytes.TrimPrefix(trimmed, []byte("data:")))
			break
		}
	}
	var env struct {
		Result struct {
			Content []struct {
				Type string `json:"type"`
				Text string `json:"text"`
			} `json:"content"`
		} `json:"result"`
	}
	if err := json.Unmarshal(payload, &env); err != nil {
		t.Fatalf("unmarshal MCP envelope: %v (%s)", err, string(raw))
	}
	for _, c := range env.Result.Content {
		if c.Type == "text" {
			return c.Text
		}
	}
	t.Fatalf("MCP response had no text content block: %s", string(raw))
	return ""
}
