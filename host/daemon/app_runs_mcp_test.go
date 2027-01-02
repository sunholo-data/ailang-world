package daemon

import (
	"bytes"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"image"
	"image/color"
	"image/png"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/sunholo-data/ailang-world/host/broker"
)

func seedAppRunFixture(t *testing.T, runsRoot, app, runID, createdAt, action string, parentRef string, chainTrail []string, files map[string][]byte) AppRunRecord {
	t.Helper()
	runDir := filepath.Join(runsRoot, app, runID)
	outDir := filepath.Join(runDir, "outputs")
	if err := os.MkdirAll(outDir, 0o700); err != nil {
		t.Fatal(err)
	}
	var outputs []AppRunArtifact
	names := make([]string, 0, len(files))
	for name := range files {
		names = append(names, name)
	}
	slices.Sort(names)
	for _, name := range names {
		data := files[name]
		if err := os.WriteFile(filepath.Join(outDir, name), data, 0o600); err != nil {
			t.Fatal(err)
		}
		sum := sha256.Sum256(data)
		outputs = append(outputs, AppRunArtifact{
			Name:        name,
			Bytes:       int64(len(data)),
			SHA256:      hex.EncodeToString(sum[:]),
			MimeType:    detectArtifactMimeType(name),
			DownloadURL: appRunBlobURL(app, runID, name, true),
		})
	}
	rec := AppRunRecord{
		Schema:       AppRunSchema,
		ID:           runID,
		App:          app,
		Action:       action,
		Status:       "ok",
		CreatedAt:    createdAt,
		DurationMS:   42,
		Inputs:       []AppRunArtifact{},
		Outputs:      outputs,
		ParentRunRef: parentRef,
		ChainTrail:   chainTrail,
	}
	raw, err := json.MarshalIndent(rec, "", "  ")
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(runDir, "run.json"), raw, 0o600); err != nil {
		t.Fatal(err)
	}
	return rec
}

func makeTinyPNG(t *testing.T, w, h int) []byte {
	t.Helper()
	img := image.NewRGBA(image.Rect(0, 0, w, h))
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			img.Set(x, y, color.RGBA{R: 0x20, G: 0x90, B: 0xe0, A: 0xff})
		}
	}
	var buf bytes.Buffer
	if err := png.Encode(&buf, img); err != nil {
		t.Fatal(err)
	}
	return buf.Bytes()
}

func TestAppRunMCPToolsEndToEnd(t *testing.T) {
	env := newBlobTestEnv(t, nil)
	runsRoot := env.d.appRunsRoot()
	if runsRoot == "" {
		t.Fatal("appRunsRoot() is empty")
	}

	mdBody := []byte("# Q4 Revenue Analysis\n\nTotal: £42,000 across 3 regions — verified.\n")
	mdSum := sha256.Sum256(mdBody)
	mdSHA := hex.EncodeToString(mdSum[:])

	csvBody := []byte("region,amount\nuk,20000\neu,22000\n")
	pngBody := makeTinyPNG(t, 16, 12)
	pngSum := sha256.Sum256(pngBody)
	pngSHA := hex.EncodeToString(pngSum[:])
	binBody := []byte{0x50, 0x4b, 0x03, 0x04, 0x00, 0x01, 0xff, 0xfe}
	binSum := sha256.Sum256(binBody)
	binSHA := hex.EncodeToString(binSum[:])

	seedAppRunFixture(t, runsRoot, "bigquery", "run-1700000100-aaaa11", "2026-12-30T10:00:00Z", "query", "", nil, map[string][]byte{
		"results.csv": csvBody,
	})
	seedAppRunFixture(t, runsRoot, "docparse", "run-1700000200-bbbb22", "2026-12-30T11:00:00Z", "parse",
		"app-run:bigquery/run-1700000100-aaaa11/results.csv",
		[]string{"app-run:bigquery/run-1700000100-aaaa11/results.csv"},
		map[string][]byte{
			"report.md":    mdBody,
			"package.docx": binBody,
		})
	seedAppRunFixture(t, runsRoot, "browser", "run-1700000300-cccc33", "2026-12-30T12:00:00Z", "screenshot", "", nil, map[string][]byte{
		"capture.png": pngBody,
	})

	// Plant an undeclared stray file in docparse outputs/ and a symlink target outside runsRoot.
	outsideFile := filepath.Join(t.TempDir(), "secret.txt")
	if err := os.WriteFile(outsideFile, []byte("top-secret\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(runsRoot, "docparse", "run-1700000200-bbbb22", "outputs", "stray.txt"), []byte("unverified"), 0o600); err != nil {
		t.Fatal(err)
	}
	// Plant a symlinked artifact that IS listed in run.json to confirm symlink rejection before read.
	symDir := filepath.Join(runsRoot, "docparse", "run-1700000250-dddd44")
	symOut := filepath.Join(symDir, "outputs")
	if err := os.MkdirAll(symOut, 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(outsideFile, filepath.Join(symOut, "leak.txt")); err != nil {
		t.Fatal(err)
	}
	secSum := sha256.Sum256([]byte("top-secret\n"))
	symRec := AppRunRecord{
		Schema:    AppRunSchema,
		ID:        "run-1700000250-dddd44",
		App:       "docparse",
		Action:    "parse",
		Status:    "ok",
		CreatedAt: "2026-12-30T11:30:00Z",
		Outputs: []AppRunArtifact{{
			Name:     "leak.txt",
			Bytes:    11,
			SHA256:   hex.EncodeToString(secSum[:]),
			MimeType: "text/plain",
		}},
	}
	symRecRaw, _ := json.Marshal(symRec)
	if err := os.WriteFile(filepath.Join(symDir, "run.json"), symRecRaw, 0o600); err != nil {
		t.Fatal(err)
	}

	// Plant a tampered artifact whose bytes were modified after run.json recorded its digest.
	seedAppRunFixture(t, runsRoot, "docparse", "run-1700000260-eeee55", "2026-12-30T11:40:00Z", "parse", "", nil, map[string][]byte{
		"tampered.md": []byte("original trusted content\n"),
	})
	if err := os.WriteFile(filepath.Join(runsRoot, "docparse", "run-1700000260-eeee55", "outputs", "tampered.md"), []byte("evil modified content\n"), 0o600); err != nil {
		t.Fatal(err)
	}

	now := time.Now().Unix()
	tokWorktreeOnly := env.mint("ep-wt", broker.Capability{
		Effect: broker.EffectWorkspaceRead, Scope: broker.WorkspaceScope, Budget: 10, ExpiresAt: now + 3600,
	})
	tokWildcard := env.mint("ep-wild", broker.Capability{
		Effect: broker.EffectWorkspaceRead, Scope: "app-runs", Budget: 20, ExpiresAt: now + 3600,
	})
	tokDocparseOnly := env.mint("ep-doc", broker.Capability{
		Effect: broker.EffectWorkspaceRead, Scope: "app-runs:docparse", Budget: 10, ExpiresAt: now + 3600,
	})
	tokTightBudget := env.mint("ep-budget", broker.Capability{
		Effect: broker.EffectWorkspaceRead, Scope: "app-runs", Budget: 2, ExpiresAt: now + 3600,
	})

	postMCP := func(token, body string) map[string]any {
		t.Helper()
		req := httptest.NewRequest(http.MethodPost, "/mcp/", strings.NewReader(body))
		req.Header.Set("Authorization", "Bearer "+token)
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("Accept", "application/json, text/event-stream")
		w := httptest.NewRecorder()
		env.d.Handler().ServeHTTP(w, req)
		if w.Code != http.StatusOK {
			t.Fatalf("POST /mcp/ HTTP %d: %s", w.Code, w.Body.String())
		}
		raw := strings.TrimSpace(w.Body.String())
		raw = strings.TrimPrefix(raw, "event: message\ndata: ")
		var out map[string]any
		if err := json.Unmarshal([]byte(raw), &out); err != nil {
			t.Fatalf("decode MCP response %q: %v", raw, err)
		}
		return out
	}

	listToolNames := func(token string) []string {
		t.Helper()
		resp := postMCP(token, `{"jsonrpc":"2.0","id":1,"method":"tools/list"}`)
		var names []string
		for _, item := range resp["result"].(map[string]any)["tools"].([]any) {
			names = append(names, item.(map[string]any)["name"].(string))
		}
		slices.Sort(names)
		return names
	}

	callTool := func(token, name string, args map[string]any) (content []map[string]any, sc map[string]any, meta map[string]any, isErr bool) {
		t.Helper()
		reqBody, _ := json.Marshal(map[string]any{
			"jsonrpc": "2.0",
			"id":      1,
			"method":  "tools/call",
			"params": map[string]any{
				"name":      name,
				"arguments": args,
			},
		})
		resp := postMCP(token, string(reqBody))
		if resp["error"] != nil {
			t.Fatalf("unexpected JSON-RPC error for %s: %+v", name, resp["error"])
		}
		res := resp["result"].(map[string]any)
		isErr, _ = res["isError"].(bool)
		sc, _ = res["structuredContent"].(map[string]any)
		meta, _ = res["_meta"].(map[string]any)
		if rawC, ok := res["content"].([]any); ok {
			for _, item := range rawC {
				content = append(content, item.(map[string]any))
			}
		}
		return content, sc, meta, isErr
	}

	// 1. Visibility: absent from Workspace.Read@worktree, present on app-runs and app-runs:docparse.
	wtTools := listToolNames(tokWorktreeOnly)
	if slices.Contains(wtTools, "app-run-list") || slices.Contains(wtTools, "app-run-read") {
		t.Fatalf("worktree-only session leaked app-run tools: %v", wtTools)
	}
	for _, tok := range []string{tokWildcard, tokDocparseOnly} {
		tools := listToolNames(tok)
		if !slices.Contains(tools, "app-run-list") || !slices.Contains(tools, "app-run-read") {
			t.Fatalf("app-runs session missing tools: %v", tools)
		}
	}

	// 2. Wildcard app-run-list returns runs newest-first across all apps with composable refs.
	_, sc, meta, isErr := callTool(tokWildcard, "app-run-list", map[string]any{"limit": 10})
	if isErr || sc["ok"] != true || sc["schema"] != AppRunListSchema {
		t.Fatalf("app-run-list failed: isErr=%v sc=%+v", isErr, sc)
	}
	runs := sc["runs"].([]any)
	if len(runs) != 5 {
		t.Fatalf("expected 5 runs, got %d: %+v", len(runs), runs)
	}
	first := runs[0].(map[string]any)
	if first["app"] != "browser" || first["id"] != "run-1700000300-cccc33" {
		t.Fatalf("newest run = %+v, want browser/run-1700000300-cccc33", first)
	}
	firstOuts := first["outputs"].([]any)
	if firstOuts[0].(map[string]any)["ref"] != "app-run:browser/run-1700000300-cccc33/capture.png" {
		t.Fatalf("unexpected output ref: %+v", firstOuts[0])
	}
	if br := meta["budget_remaining"].(map[string]any); br["Workspace.Read@app-runs"] != float64(19) {
		t.Fatalf("budget_remaining = %+v, want 19", br)
	}

	// 3. Per-app scope (app-runs:docparse): omitting app lists ONLY docparse runs; requesting bigquery refuses.
	_, scDoc, _, isErrDoc := callTool(tokDocparseOnly, "app-run-list", map[string]any{})
	if isErrDoc || scDoc["ok"] != true {
		t.Fatalf("per-app list failed: isErr=%v sc=%+v", isErrDoc, scDoc)
	}
	for _, r := range scDoc["runs"].([]any) {
		if r.(map[string]any)["app"] != "docparse" {
			t.Fatalf("app-runs:docparse leaked non-docparse run: %+v", r)
		}
	}
	_, scCrossList, _, isErrCrossList := callTool(tokDocparseOnly, "app-run-list", map[string]any{"app": "bigquery"})
	if !isErrCrossList || scCrossList["ok"] != false {
		t.Fatalf("expected cross-app list refusal, got isErr=%v sc=%+v", isErrCrossList, scCrossList)
	}
	_, scCrossRead, _, isErrCrossRead := callTool(tokDocparseOnly, "app-run-read", map[string]any{
		"ref": "app-run:bigquery/run-1700000100-aaaa11/results.csv",
	})
	if !isErrCrossRead || scCrossRead["ok"] != false {
		t.Fatalf("expected cross-app read refusal, got isErr=%v sc=%+v", isErrCrossRead, scCrossRead)
	}

	// 4. app-run-read text mode: verifies SHA-256, returns UTF-8 content and chain provenance.
	_, scText, _, isErrText := callTool(tokDocparseOnly, "app-run-read", map[string]any{
		"ref":             "app-run:docparse/run-1700000200-bbbb22/report.md",
		"expected_sha256": mdSHA,
	})
	if isErrText || scText["ok"] != true || scText["verified"] != true || scText["sha256"] != mdSHA || scText["content"] != string(mdBody) || scText["truncated"] != false {
		t.Fatalf("app-run-read text failed: isErr=%v sc=%+v", isErrText, scText)
	}
	runMeta := scText["run"].(map[string]any)
	if runMeta["parent_run_ref"] != "app-run:bigquery/run-1700000100-aaaa11/results.csv" {
		t.Fatalf("missing parent_run_ref in run meta: %+v", runMeta)
	}

	// 5. app-run-read text mode UTF-8 truncation at max_chars.
	longText := strings.Repeat("λ", 300)
	seedAppRunFixture(t, runsRoot, "docparse", "run-1700000270-ffff66", "2026-12-30T11:50:00Z", "parse", "", nil, map[string][]byte{
		"long.md": []byte(longText),
	})
	_, scTrunc, _, isErrTrunc := callTool(tokDocparseOnly, "app-run-read", map[string]any{
		"ref":       "app-run:docparse/run-1700000270-ffff66/long.md",
		"max_chars": 256,
	})
	if isErrTrunc || scTrunc["truncated"] != true || len([]rune(scTrunc["content"].(string))) != 256 {
		t.Fatalf("app-run-read truncation failed: isErr=%v sc=%+v", isErrTrunc, scTrunc)
	}

	// 6. app-run-read binary file: refused in text mode, verified in metadata mode.
	_, scBinText, _, isErrBinText := callTool(tokDocparseOnly, "app-run-read", map[string]any{
		"ref": "app-run:docparse/run-1700000200-bbbb22/package.docx",
	})
	if !isErrBinText || !strings.Contains(scBinText["refused"].(string), "binary") {
		t.Fatalf("expected binary refusal in text mode, got isErr=%v sc=%+v", isErrBinText, scBinText)
	}
	_, scMeta, _, isErrMeta := callTool(tokDocparseOnly, "app-run-read", map[string]any{
		"ref":  "app-run:docparse/run-1700000200-bbbb22/package.docx",
		"mode": "metadata",
	})
	if isErrMeta || scMeta["ok"] != true || scMeta["verified"] != true || scMeta["sha256"] != binSHA || scMeta["bytes"] != float64(len(binBody)) {
		t.Fatalf("app-run-read metadata failed: isErr=%v sc=%+v", isErrMeta, scMeta)
	}

	// 7. app-run-read image mode: lifts verified PNG into native MCP image content block.
	imgContent, scImg, _, isErrImg := callTool(tokWildcard, "app-run-read", map[string]any{
		"ref":  "app-run:browser/run-1700000300-cccc33/capture.png",
		"mode": "image",
	})
	if isErrImg || scImg["ok"] != true || scImg["verified"] != true || scImg["sha256"] != pngSHA || scImg["width"] != float64(16) || scImg["height"] != float64(12) {
		t.Fatalf("app-run-read image failed: isErr=%v sc=%+v", isErrImg, scImg)
	}
	if _, leaked := scImg["world_image_content"]; leaked {
		t.Fatalf("world_image_content leaked in structuredContent")
	}
	if len(imgContent) != 2 || imgContent[0]["type"] != "image" || imgContent[0]["mimeType"] != "image/png" {
		t.Fatalf("expected image + text content blocks, got %+v", imgContent)
	}
	decodedPNG, err := base64.StdEncoding.DecodeString(imgContent[0]["data"].(string))
	if err != nil || !bytes.Equal(decodedPNG, pngBody) {
		t.Fatalf("decoded image bytes mismatch")
	}

	// 8. Fail-closed security checks: expected_sha256 mismatch, tampered bytes, undeclared file, symlink, bad args.
	refusalCases := []struct {
		name string
		tool string
		args map[string]any
		want string
	}{
		{"expected_sha256 mismatch", "app-run-read", map[string]any{
			"ref":             "app-run:docparse/run-1700000200-bbbb22/report.md",
			"expected_sha256": strings.Repeat("0", 64),
		}, "does not match expected_sha256"},
		{"tampered bytes", "app-run-read", map[string]any{
			"ref": "app-run:docparse/run-1700000260-eeee55/tampered.md",
		}, "failed SHA-256 verification"},
		{"undeclared stray file", "app-run-read", map[string]any{
			"ref": "app-run:docparse/run-1700000200-bbbb22/stray.txt",
		}, "not declared with a verified SHA-256"},
		{"symlink escape", "app-run-read", map[string]any{
			"ref": "app-run:docparse/run-1700000250-dddd44/leak.txt",
		}, "symlinks are not allowed"},
		{"path traversal ref", "app-run-read", map[string]any{
			"ref": "app-run:docparse/../etc/passwd",
		}, "invalid app-run reference"},
		{"bad mode", "app-run-read", map[string]any{
			"ref":  "app-run:docparse/run-1700000200-bbbb22/report.md",
			"mode": "raw",
		}, "unsupported mode"},
		{"max_chars too small", "app-run-read", map[string]any{
			"ref":       "app-run:docparse/run-1700000200-bbbb22/report.md",
			"max_chars": 10,
		}, "max_chars"},
		{"limit out of range", "app-run-list", map[string]any{
			"limit": 101,
		}, "limit"},
		{"unknown arg", "app-run-list", map[string]any{
			"bogus": true,
		}, "unknown argument"},
	}
	for _, tc := range refusalCases {
		_, scBad, _, isErrBad := callTool(tokWildcard, tc.tool, tc.args)
		refused, _ := scBad["refused"].(string)
		if !isErrBad || scBad["ok"] != false || !strings.Contains(refused, tc.want) {
			t.Errorf("%s: isErr=%v sc=%+v, want refused containing %q", tc.name, isErrBad, scBad, tc.want)
		}
	}

	// 9. Budget enforcement under concurrency: Budget=2 allows exactly 2 calls across 6 concurrent callers.
	var okCount, errCount atomic.Int32
	var wg sync.WaitGroup
	for i := 0; i < 6; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			_, scConc, _, isErrConc := callTool(tokTightBudget, "app-run-list", map[string]any{"limit": 1})
			if !isErrConc && scConc["ok"] == true {
				okCount.Add(1)
			} else {
				errCount.Add(1)
			}
		}()
	}
	wg.Wait()
	if okCount.Load() != 2 || errCount.Load() != 4 {
		t.Fatalf("concurrent budget enforcement: ok=%d err=%d, want ok=2 err=4", okCount.Load(), errCount.Load())
	}

	// 10. Provenance: GET /v1/episodes/ep-wild/report records app-run-list and app-run-read calls + Workspace.Read effects.
	repRec := requestRecorder(t, env.d, http.MethodGet, "/v1/episodes/ep-wild/report", nil)
	if repRec.Code != http.StatusOK {
		t.Fatalf("GET /v1/episodes/ep-wild/report status = %d: %s", repRec.Code, repRec.Body.String())
	}
	var rep EpisodeReport
	if err := json.Unmarshal(repRec.Body.Bytes(), &rep); err != nil {
		t.Fatalf("unmarshal EpisodeReport: %v", err)
	}
	if rep.CallsByTool["app-run-list"] != 1 || rep.CallsByTool["app-run-read"] != 1 {
		t.Fatalf("episode report calls_by_tool = %+v, want app-run-list=1 app-run-read=1", rep.CallsByTool)
	}
	if rep.BySurface["mcp"] != 2 {
		t.Fatalf("episode report calls_by_surface = %+v, want mcp=2", rep.BySurface)
	}
	foundReadEffect := false
	for _, eff := range rep.Effects {
		if eff.Effect == broker.EffectWorkspaceRead && eff.Decision == "allowed" && eff.Count == 2 {
			foundReadEffect = true
		}
	}
	if !foundReadEffect {
		t.Fatalf("episode report effects = %+v, want Workspace.Read allowed count=2", rep.Effects)
	}
}
