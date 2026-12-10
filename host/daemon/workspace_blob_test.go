package daemon

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"image"
	"image/color"
	"image/jpeg"
	"image/png"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/sunholo-data/ailang-world/host/broker"
	"github.com/sunholo-data/ailang-world/host/store"
)

func makeQuadrantPNG(t *testing.T, w, h int) []byte {
	t.Helper()
	img := image.NewNRGBA(image.Rect(0, 0, w, h))
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			var c color.NRGBA
			switch {
			case x < w/2 && y < h/2:
				c = color.NRGBA{R: 255, G: 0, B: 0, A: 255} // top-left red
			case x >= w/2 && y < h/2:
				c = color.NRGBA{R: 0, G: 255, B: 0, A: 255} // top-right green
			case x < w/2 && y >= h/2:
				c = color.NRGBA{R: 0, G: 0, B: 255, A: 255} // bottom-left blue
			default:
				c = color.NRGBA{R: 255, G: 255, B: 0, A: 255} // bottom-right yellow
			}
			img.SetNRGBA(x, y, c)
		}
	}
	var buf bytes.Buffer
	if err := png.Encode(&buf, img); err != nil {
		t.Fatal(err)
	}
	return buf.Bytes()
}

func makeSolidJPEG(t *testing.T, w, h int) []byte {
	t.Helper()
	img := image.NewRGBA(image.Rect(0, 0, w, h))
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			img.SetRGBA(x, y, color.RGBA{R: 40, G: 120, B: 200, A: 255})
		}
	}
	var buf bytes.Buffer
	if err := jpeg.Encode(&buf, img, &jpeg.Options{Quality: 90}); err != nil {
		t.Fatal(err)
	}
	return buf.Bytes()
}

func makeMinimalWebP(w, h int) []byte {
	// Minimal RIFF/WEBP VP8X header (30 bytes) with canvas dimensions (w, h).
	buf := make([]byte, 30)
	copy(buf[0:4], "RIFF")
	buf[4] = 22
	copy(buf[8:12], "WEBP")
	copy(buf[12:16], "VP8X")
	buf[16] = 10
	wm1 := w - 1
	hm1 := h - 1
	buf[24] = byte(wm1)
	buf[25] = byte(wm1 >> 8)
	buf[26] = byte(wm1 >> 16)
	buf[27] = byte(hm1)
	buf[28] = byte(hm1 >> 8)
	buf[29] = byte(hm1 >> 16)
	return buf
}

type blobTestEnv struct {
	t       *testing.T
	d       *Daemon
	epRoot  string
	outside string
}

func newBlobTestEnv(t *testing.T, denyRead []string) *blobTestEnv {
	t.Helper()
	dir := t.TempDir()
	wsRoot := filepath.Join(dir, "workspaces")
	epRoot := filepath.Join(wsRoot, "ep1")
	outside := filepath.Join(dir, "outside")
	for _, p := range []string{epRoot, outside} {
		if err := os.MkdirAll(p, 0o700); err != nil {
			t.Fatal(err)
		}
	}
	dbPath := filepath.Join(dir, "world.db")
	d, err := New(boundedTestContext(t), Config{
		DBPath:        dbPath,
		BindHost:      "127.0.0.1",
		WorkspaceRoot: wsRoot,
		ErrorLog:      io.Discard,
	})
	if err != nil {
		t.Fatalf("daemon.New: %v", err)
	}
	t.Cleanup(func() { _ = d.Close() })
	if len(denyRead) > 0 {
		d.workspace.exec = &workspaceExec{
			profile: &broker.ExecProfile{
				Project:  "test",
				DenyRead: denyRead,
			},
		}
	}
	return &blobTestEnv{t: t, d: d, epRoot: epRoot, outside: outside}
}

func (e *blobTestEnv) mint(episode string, grants ...broker.Capability) string {
	e.t.Helper()
	now := time.Now().Unix()
	tok, _ := contextSession(e.t, e.d, episode, now, now+3600, nil, grants...)
	return tok
}

func (e *blobTestEnv) writeWorktreeFile(rel string, data []byte) {
	e.t.Helper()
	full := filepath.Join(e.epRoot, filepath.FromSlash(rel))
	if err := os.MkdirAll(filepath.Dir(full), 0o700); err != nil {
		e.t.Fatal(err)
	}
	if err := os.WriteFile(full, data, 0o600); err != nil {
		e.t.Fatal(err)
	}
}

func TestWorkspaceBlobHTTP(t *testing.T) {
	env := newBlobTestEnv(t, []string{"secret/**", "*.secret"})
	pngBytes := makeQuadrantPNG(t, 120, 80)
	env.writeWorktreeFile("drawings/A-101.png", pngBytes)
	env.writeWorktreeFile(".git/config", []byte("[core]\n"))
	env.writeWorktreeFile("secret/key.png", pngBytes)
	env.writeWorktreeFile("notes.secret", []byte("top-secret"))

	outsideFile := filepath.Join(env.outside, "leak.png")
	if err := os.WriteFile(outsideFile, pngBytes, 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(outsideFile, filepath.Join(env.epRoot, "link.png")); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(env.outside, filepath.Join(env.epRoot, "linkdir")); err != nil {
		t.Fatal(err)
	}

	now := time.Now().Unix()
	tokRead := env.mint("ep1", broker.Capability{
		Effect: broker.EffectWorkspaceRead, Scope: broker.WorkspaceScope, Budget: 2, ExpiresAt: now + 3600,
	})
	tokEpisodeOnly := env.mint("ep1", broker.Capability{
		Effect: broker.EffectWorkspaceRead, Scope: "episode", Budget: 10, ExpiresAt: now + 3600,
	})
	tokWriteOnly := env.mint("ep1", broker.Capability{
		Effect: broker.EffectWorkspaceWrite, Scope: broker.WorkspaceScope, Budget: 10, ExpiresAt: now + 3600,
	})

	doReq := func(method, urlPath, token string) *httptest.ResponseRecorder {
		req := httptest.NewRequest(method, urlPath, nil)
		if token != "" {
			req.Header.Set("Authorization", "Bearer "+token)
		}
		w := httptest.NewRecorder()
		env.d.Handler().ServeHTTP(w, req)
		return w
	}

	// 1. Auth denials -> 401 JSON {ok:false, refused:...}
	for _, tc := range []struct {
		name  string
		token string
	}{
		{"absent", ""},
		{"malformed", "not-a-64-hex-token"},
		{"unknown", strings.Repeat("a", 64)},
	} {
		w := doReq(http.MethodGet, "/v1/workspace/blob?path=drawings/A-101.png", tc.token)
		if w.Code != http.StatusUnauthorized {
			t.Fatalf("auth %s: status = %d, want 401 (%s)", tc.name, w.Code, w.Body.String())
		}
		var body map[string]any
		if err := json.Unmarshal(w.Body.Bytes(), &body); err != nil || body["ok"] != false || body["refused"] == "" {
			t.Fatalf("auth %s: body = %s, want {ok:false, refused:...}", tc.name, w.Body.String())
		}
	}

	// 2. Missing Workspace.Read@worktree grant -> 403
	for _, tc := range []struct {
		name  string
		token string
	}{
		{"episode-only", tokEpisodeOnly},
		{"write-only", tokWriteOnly},
	} {
		w := doReq(http.MethodGet, "/v1/workspace/blob?path=drawings/A-101.png", tc.token)
		if w.Code != http.StatusForbidden {
			t.Fatalf("grant %s: status = %d, want 403 (%s)", tc.name, w.Code, w.Body.String())
		}
	}

	// 3. Invalid paths -> 400
	for _, bad := range []string{
		"/v1/workspace/blob",
		"/v1/workspace/blob?path=",
		"/v1/workspace/blob?path=/etc/passwd",
		"/v1/workspace/blob?path=../outside/leak.png",
		"/v1/workspace/blob?path=drawings/../../etc/passwd",
		"/v1/workspace/blob?path=drawings%5CA-101.png",
		"/v1/workspace/blob?path=drawings/A-101.png%00.txt",
		"/v1/workspace/blob?path=drawings", // directory
	} {
		w := doReq(http.MethodGet, bad, tokRead)
		if w.Code != http.StatusBadRequest {
			t.Fatalf("bad path %q: status = %d, want 400 (%s)", bad, w.Code, w.Body.String())
		}
	}

	// 4. Confinement refusals (.git, symlinks, deny_read) -> 403
	for _, denied := range []string{
		".git",
		".git/config",
		"link.png",
		"linkdir/leak.png",
		"secret/key.png",
		"notes.secret",
	} {
		w := doReq(http.MethodGet, "/v1/workspace/blob?path="+denied, tokRead)
		if w.Code != http.StatusForbidden {
			t.Fatalf("denied path %q: status = %d, want 403 (%s)", denied, w.Code, w.Body.String())
		}
	}

	// 5. Not found -> 404
	if w := doReq(http.MethodGet, "/v1/workspace/blob?path=drawings/missing.png", tokRead); w.Code != http.StatusNotFound {
		t.Fatalf("missing file: status = %d, want 404 (%s)", w.Code, w.Body.String())
	}

	// 6. Oversized file (>20 MiB) -> 413
	hugePath := filepath.Join(env.epRoot, "huge.bin")
	f, err := os.Create(hugePath)
	if err != nil {
		t.Fatal(err)
	}
	if err := f.Truncate(maxWorkspaceBlobBytes + 1); err != nil {
		_ = f.Close()
		t.Fatal(err)
	}
	_ = f.Close()
	if w := doReq(http.MethodGet, "/v1/workspace/blob?path=huge.bin", tokRead); w.Code != http.StatusRequestEntityTooLarge {
		t.Fatalf("oversized file: status = %d, want 413 (%s)", w.Code, w.Body.String())
	}

	// 7. Happy path GET -> 200 OK with raw bytes, headers, and 1 budget debit.
	wantSum := sha256.Sum256(pngBytes)
	wantSHA := hex.EncodeToString(wantSum[:])
	w := doReq(http.MethodGet, "/v1/workspace/blob?path=drawings/A-101.png", tokRead)
	if w.Code != http.StatusOK {
		t.Fatalf("GET happy path: status = %d (%s)", w.Code, w.Body.String())
	}
	if !bytes.Equal(w.Body.Bytes(), pngBytes) {
		t.Fatalf("GET body mismatch: got %d bytes, want %d", w.Body.Len(), len(pngBytes))
	}
	if got := w.Header().Get("Content-Type"); got != "image/png" {
		t.Fatalf("Content-Type = %q, want image/png", got)
	}
	if got := w.Header().Get("X-World-SHA256"); got != wantSHA {
		t.Fatalf("X-World-SHA256 = %q, want %q", got, wantSHA)
	}
	if got := w.Header().Get("X-World-Bytes"); got != strconv.Itoa(len(pngBytes)) {
		t.Fatalf("X-World-Bytes = %q, want %d", got, len(pngBytes))
	}
	if got := w.Header().Get("X-Content-Type-Options"); got != "nosniff" {
		t.Fatalf("X-Content-Type-Options = %q, want nosniff", got)
	}
	if got := w.Header().Get("Cache-Control"); got != "no-store" {
		t.Fatalf("Cache-Control = %q, want no-store", got)
	}

	// 8. Happy path HEAD -> 200 OK, empty body, same headers, debits 2nd budget unit.
	wh := doReq(http.MethodHead, "/v1/workspace/blob?path=drawings/A-101.png", tokRead)
	if wh.Code != http.StatusOK || wh.Body.Len() != 0 {
		t.Fatalf("HEAD happy path: status = %d bodyLen = %d", wh.Code, wh.Body.Len())
	}
	if wh.Header().Get("X-World-SHA256") != wantSHA || wh.Header().Get("X-World-Bytes") != strconv.Itoa(len(pngBytes)) {
		t.Fatalf("HEAD headers mismatch: sha=%q bytes=%q", wh.Header().Get("X-World-SHA256"), wh.Header().Get("X-World-Bytes"))
	}

	// 9. Budget exhausted (2 of 2 spent) -> 403.
	w3 := doReq(http.MethodGet, "/v1/workspace/blob?path=drawings/A-101.png", tokRead)
	if w3.Code != http.StatusForbidden {
		t.Fatalf("budget exhausted: status = %d, want 403 (%s)", w3.Code, w3.Body.String())
	}
	spend, err := env.d.store.EffectSpend(boundedTestContext(t), "ep1")
	if err != nil {
		t.Fatal(err)
	}
	if got := spend[store.EffectKey{Effect: broker.EffectWorkspaceRead, Scope: broker.WorkspaceScope}]; got != 2 {
		t.Fatalf("durable Workspace.Read spend = %d, want 2", got)
	}
}

func TestWorkspaceReadImageMCP(t *testing.T) {
	env := newBlobTestEnv(t, []string{"secret/**"})
	pngBytes := makeQuadrantPNG(t, 400, 200)
	jpegBytes := makeSolidJPEG(t, 300, 150)
	webpBytes := makeMinimalWebP(320, 240)
	env.writeWorktreeFile("drawings/A-101.png", pngBytes)
	env.writeWorktreeFile("drawings/photo.jpg", jpegBytes)
	env.writeWorktreeFile("drawings/sheet.webp", webpBytes)
	env.writeWorktreeFile("secret/hidden.png", pngBytes)

	now := time.Now().Unix()
	tokRead := env.mint("ep1", broker.Capability{
		Effect: broker.EffectWorkspaceRead, Scope: broker.WorkspaceScope, Budget: 10, ExpiresAt: now + 3600,
	})
	tokEpisodeOnly := env.mint("ep1", broker.Capability{
		Effect: broker.EffectWorkspaceRead, Scope: "episode", Budget: 10, ExpiresAt: now + 3600,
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

	callReadImage := func(token string, args map[string]any) (content []map[string]any, sc map[string]any, meta map[string]any, isError bool) {
		t.Helper()
		reqBody, _ := json.Marshal(map[string]any{
			"jsonrpc": "2.0",
			"id":      1,
			"method":  "tools/call",
			"params": map[string]any{
				"name":      "workspace-read-image",
				"arguments": args,
			},
		})
		resp := postMCP(token, string(reqBody))
		if resp["error"] != nil {
			t.Fatalf("unexpected JSON-RPC error: %+v", resp["error"])
		}
		res := resp["result"].(map[string]any)
		isError, _ = res["isError"].(bool)
		sc, _ = res["structuredContent"].(map[string]any)
		meta, _ = res["_meta"].(map[string]any)
		if rawC, ok := res["content"].([]any); ok {
			for _, item := range rawC {
				content = append(content, item.(map[string]any))
			}
		}
		return content, sc, meta, isError
	}

	// 1. Visibility: present for Workspace.Read@worktree, absent for Workspace.Read@episode.
	listRead := postMCP(tokRead, `{"jsonrpc":"2.0","id":1,"method":"tools/list"}`)
	found := false
	for _, item := range listRead["result"].(map[string]any)["tools"].([]any) {
		if item.(map[string]any)["name"] == "workspace-read-image" {
			found = true
		}
	}
	if !found {
		t.Fatalf("tools/list missing workspace-read-image for Workspace.Read@worktree")
	}
	listEp := postMCP(tokEpisodeOnly, `{"jsonrpc":"2.0","id":1,"method":"tools/list"}`)
	for _, item := range listEp["result"].(map[string]any)["tools"].([]any) {
		if item.(map[string]any)["name"] == "workspace-read-image" {
			t.Fatalf("tools/list leaked workspace-read-image for Workspace.Read@episode")
		}
	}

	// 2. Fast pass-through (no crop, no max_dim): raw bytes preserved bit-for-bit.
	rawSum := sha256.Sum256(pngBytes)
	rawSHA := hex.EncodeToString(rawSum[:])
	content, sc, meta, isErr := callReadImage(tokRead, map[string]any{"path": "drawings/A-101.png"})
	if isErr || sc["ok"] != true || sc["sha256"] != rawSHA || sc["width"] != float64(400) || sc["height"] != float64(200) {
		t.Fatalf("pass-through failed: isErr=%v sc=%+v", isErr, sc)
	}
	if _, leaked := sc["world_image_content"]; leaked {
		t.Fatalf("world_image_content leaked in structuredContent")
	}
	if len(content) != 2 || content[0]["type"] != "image" || content[0]["mimeType"] != "image/png" || content[1]["type"] != "text" {
		t.Fatalf("unexpected MCP content blocks: %+v", content)
	}
	decoded, err := base64.StdEncoding.DecodeString(content[0]["data"].(string))
	if err != nil || !bytes.Equal(decoded, pngBytes) {
		t.Fatalf("pass-through base64 image did not match raw PNG bytes")
	}
	if br := meta["budget_remaining"].(map[string]any); br["Workspace.Read@worktree"] != float64(9) {
		t.Fatalf("budget_remaining = %+v, want 9", br)
	}

	// 3. max_dim >= orig dims never upscales (still zero-copy pass-through).
	_, scNoUp, _, isErr := callReadImage(tokRead, map[string]any{"path": "drawings/A-101.png", "max_dim": 1000})
	if isErr || scNoUp["sha256"] != rawSHA || scNoUp["width"] != float64(400) {
		t.Fatalf("max_dim=1000 unexpectedly re-encoded/upscaled: %+v", scNoUp)
	}

	// 4. max_dim downscales proportionally (400x200 -> 100x50).
	contentScaled, scScaled, _, isErr := callReadImage(tokRead, map[string]any{"path": "drawings/A-101.png", "max_dim": 100})
	if isErr || scScaled["width"] != float64(100) || scScaled["height"] != float64(50) || scScaled["orig_width"] != float64(400) || scScaled["orig_height"] != float64(200) {
		t.Fatalf("max_dim=100 mismatch: isErr=%v sc=%+v", isErr, scScaled)
	}
	scaledBytes, _ := base64.StdEncoding.DecodeString(contentScaled[0]["data"].(string))
	scaledImg, _, err := image.Decode(bytes.NewReader(scaledBytes))
	if err != nil || scaledImg.Bounds().Dx() != 100 || scaledImg.Bounds().Dy() != 50 {
		t.Fatalf("decoded scaled image bounds = %v err=%v, want 100x50", scaledImg, err)
	}

	// 5. max_dim clamped to min 64 (max_dim=10 -> 64x32).
	_, scClamp, _, isErr := callReadImage(tokRead, map[string]any{"path": "drawings/A-101.png", "max_dim": 10})
	if isErr || scClamp["width"] != float64(64) || scClamp["height"] != float64(32) {
		t.Fatalf("max_dim clamp mismatch: isErr=%v sc=%+v", isErr, scClamp)
	}

	// 6. crop at native resolution (bottom-right yellow quadrant: x=220, y=120, w=80, h=40).
	contentCrop, scCrop, _, isErr := callReadImage(tokRead, map[string]any{
		"path": "drawings/A-101.png",
		"crop": map[string]any{"x": 220, "y": 120, "w": 80, "h": 40},
	})
	if isErr || scCrop["width"] != float64(80) || scCrop["height"] != float64(40) || scCrop["orig_width"] != float64(400) {
		t.Fatalf("crop mismatch: isErr=%v sc=%+v", isErr, scCrop)
	}
	cropBytes, _ := base64.StdEncoding.DecodeString(contentCrop[0]["data"].(string))
	cropImg, _, err := image.Decode(bytes.NewReader(cropBytes))
	if err != nil {
		t.Fatalf("decode cropped image: %v", err)
	}
	r, g, b, _ := cropImg.At(40, 20).RGBA()
	if r>>8 < 250 || g>>8 < 250 || b>>8 > 5 {
		t.Fatalf("cropped pixel = (%d,%d,%d), want yellow (255,255,0)", r>>8, g>>8, b>>8)
	}

	// 7. crop + max_dim combined (crop 300x150 then downscale to max_dim=100 -> 100x50).
	_, scBoth, _, isErr := callReadImage(tokRead, map[string]any{
		"path":    "drawings/A-101.png",
		"crop":    map[string]any{"x": 50, "y": 25, "w": 300, "h": 150},
		"max_dim": 100,
	})
	if isErr || scBoth["width"] != float64(100) || scBoth["height"] != float64(50) {
		t.Fatalf("crop+max_dim mismatch: isErr=%v sc=%+v", isErr, scBoth)
	}

	// 8. JPEG downscale re-encodes as image/jpeg.
	contentJPG, scJPG, _, isErr := callReadImage(tokRead, map[string]any{"path": "drawings/photo.jpg", "max_dim": 120})
	if isErr || contentJPG[0]["mimeType"] != "image/jpeg" || scJPG["width"] != float64(120) || scJPG["height"] != float64(60) {
		t.Fatalf("jpeg downscale mismatch: isErr=%v mime=%v sc=%+v", isErr, contentJPG[0]["mimeType"], scJPG)
	}

	// 9. WebP pass-through works; WebP with max_dim refuses cleanly.
	contentWebP, scWebP, _, isErr := callReadImage(tokRead, map[string]any{"path": "drawings/sheet.webp"})
	if isErr || contentWebP[0]["mimeType"] != "image/webp" || scWebP["width"] != float64(320) || scWebP["height"] != float64(240) {
		t.Fatalf("webp pass-through mismatch: isErr=%v mime=%v sc=%+v", isErr, contentWebP[0]["mimeType"], scWebP)
	}
	_, scWebPRef, _, isErr := callReadImage(tokRead, map[string]any{"path": "drawings/sheet.webp", "max_dim": 100})
	if !isErr || scWebPRef["ok"] != false {
		t.Fatalf("webp with max_dim should refuse: isErr=%v sc=%+v", isErr, scWebPRef)
	}

	// 10. Out-of-bounds crop, deny_read, and unsupported extension refuse cleanly with isError:true.
	for _, tc := range []struct {
		name string
		args map[string]any
	}{
		{"oob-crop", map[string]any{"path": "drawings/A-101.png", "crop": map[string]any{"x": 350, "y": 0, "w": 100, "h": 50}}},
		{"deny-read", map[string]any{"path": "secret/hidden.png"}},
		{"bad-ext", map[string]any{"path": "drawings/notes.txt"}},
	} {
		_, scRef, _, isErr := callReadImage(tokRead, tc.args)
		if !isErr || scRef["ok"] != false || scRef["refused"] == "" {
			t.Fatalf("%s should refuse: isErr=%v sc=%+v", tc.name, isErr, scRef)
		}
	}
}

func TestReadRemoteBridgeBlobClassification(t *testing.T) {
	ctx := context.Background()
	data, err := readRemoteBridgeBlob(ctx, func(_ context.Context, rel string) ([]byte, error) {
		return []byte("hello:" + rel), nil
	}, "drawings/A-101.png", maxWorkspaceBlobBytes)
	if err != nil || string(data) != "hello:drawings/A-101.png" {
		t.Fatalf("remote ok: data=%q err=%v", data, err)
	}

	for _, tc := range []struct {
		name       string
		err        error
		wantStatus int
	}{
		{"not-found", errors.New("file not found"), http.StatusNotFound},
		{"too-large", errors.New("payload exceeds limit"), http.StatusRequestEntityTooLarge},
		{"denied", errors.New("path denied by policy"), http.StatusForbidden},
	} {
		_, err := readRemoteBridgeBlob(ctx, func(_ context.Context, _ string) ([]byte, error) {
			return nil, tc.err
		}, "a.png", maxWorkspaceBlobBytes)
		var berr *workspaceBlobError
		if !errors.As(err, &berr) || berr.status != tc.wantStatus {
			t.Fatalf("remote %s: err=%v, want status %d", tc.name, err, tc.wantStatus)
		}
	}
}
