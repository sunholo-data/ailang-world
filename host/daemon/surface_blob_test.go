package daemon

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/sunholo-data/ailang-world/host/surface"
	"github.com/sunholo-data/ailang-world/host/surfacefollow"
)

func TestSurfaceBlobSecurityAndMediaContract(t *testing.T) {
	cfg, _ := followFixture(t, 2)
	d := newFollowDaemon(t, cfg)
	source := d.follow.config.Repos[0]
	git := func(args ...string) string {
		t.Helper()
		cmd := exec.Command("git", append([]string{"-C", source.Repo}, args...)...)
		out, err := cmd.CombinedOutput()
		if err != nil {
			t.Fatalf("git %v: %v\n%s", args, err, out)
		}
		return strings.TrimSpace(string(out))
	}
	writeBytes := func(path string, data []byte) {
		t.Helper()
		full := filepath.Join(source.Repo, path)
		if err := os.MkdirAll(filepath.Dir(full), 0o700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(full, data, 0o600); err != nil {
			t.Fatal(err)
		}
		git("add", "--", path)
	}

	pngBefore := []byte{0x89, 'P', 'N', 'G', '\r', '\n', 0x1a, '\n', 0, 0, 0, 1, 'B'}
	pngAfter := []byte{0x89, 'P', 'N', 'G', '\r', '\n', 0x1a, '\n', 0, 0, 0, 1, 'A', 'F', 'T'}
	svgBytes := []byte(`<?xml version="1.0"?><svg xmlns="http://www.w3.org/2000/svg" width="4" height="4"></svg>`)
	mp4Bytes := append([]byte{0x00, 0x00, 0x00, 0x18, 'f', 't', 'y', 'p', 'i', 's', 'o', 'm'}, []byte("0123456789abcdef")...)
	wavBytes := append([]byte("RIFF\x24\x00\x00\x00WAVEfmt "), []byte("0123456789")...)
	spoofPNG := []byte("<html><script>alert(1)</script></html>")
	htmlBytes := []byte("<!doctype html><script>alert(1)</script>")
	deletedPNG := []byte{0x89, 'P', 'N', 'G', '\r', '\n', 0x1a, '\n', 'D', 'E', 'L'}

	git("init", "-q", "-b", source.Branch)
	git("config", "user.name", "World Test")
	git("config", "user.email", "world@example.invalid")
	git("config", "commit.gpgSign", "false")
	writeBytes(source.Charter, []byte("220. **surface-outputs** · goal\n"))
	writeBytes("unchanged.png", pngBefore)
	writeBytes("img/pic.png", pngBefore)
	writeBytes("img/gone.png", deletedPNG)
	git("commit", "-qm", "base")

	git("switch", "-qc", "topic")
	writeBytes("img/pic.png", pngAfter)
	git("commit", "-qm", "topic")
	step := git("rev-parse", "HEAD")

	git("switch", "-q", source.Branch)
	git("merge", "--no-ff", "--no-commit", "topic")
	writeBytes("img/pic.png", pngAfter)
	writeBytes("img/icon.svg", svgBytes)
	writeBytes("media/clip.mp4", mp4Bytes)
	writeBytes("media/tone.wav", wavBytes)
	writeBytes("img/spoof.png", spoofPNG)
	writeBytes("report.html", htmlBytes)
	writeBytes("huge.bin", bytes.Repeat([]byte{'X'}, surfacefollow.MaxBlobBytes+1))
	if err := os.Symlink("/etc/passwd", filepath.Join(source.Repo, "escape.png")); err != nil {
		t.Fatal(err)
	}
	git("add", "--", "escape.png")
	git("rm", "-q", "--", "img/gone.png")
	git("commit", "-qm", "Merge pull request #9 from owner/topic/row220")
	merge := git("rev-parse", "HEAD")

	part, err := d.follow.collector.BuildPinned(boundedTestContext(t), source, merge)
	if err != nil {
		t.Fatal(err)
	}
	snap := &surfacefollow.Snapshot{Envelope: surface.FollowIndex{
		Schema: surface.FollowSchema, Generation: "g-blob", Repos: []surface.FollowPartition{part},
	}}
	d.follow.snapshot = func() *surfacefollow.Snapshot { return snap }

	// Mutate worktree after publication; blob route must only read immutable git objects.
	writeBytes("img/pic.png", []byte("mutated"))
	git("commit", "-qm", "after publication")

	endpoint := func(repo, lane, id, path, side string) string {
		q := url.Values{"brane": {repo + ":brane:" + lane}, "at": {repo + ":commit:" + id}, "path": {path}}
		if side != "" {
			q.Set("side", side)
		}
		return "/surface/blob?" + q.Encode()
	}
	get := func(target string, headers map[string]string) *httptest.ResponseRecorder {
		t.Helper()
		req := httptest.NewRequest(http.MethodGet, target, nil)
		for k, v := range headers {
			req.Header.Set(k, v)
		}
		w := httptest.NewRecorder()
		d.Handler().ServeHTTP(w, req)
		return w
	}
	assertSecurityHeaders := func(w *httptest.ResponseRecorder, wantType, wantDisp string) {
		t.Helper()
		if got := w.Header().Get("Content-Type"); got != wantType {
			t.Fatalf("Content-Type = %q, want %q", got, wantType)
		}
		if got := w.Header().Get("Content-Disposition"); got != wantDisp {
			t.Fatalf("Content-Disposition = %q, want %q", got, wantDisp)
		}
		if got := w.Header().Get("X-Content-Type-Options"); got != "nosniff" {
			t.Fatalf("X-Content-Type-Options = %q", got)
		}
		if got := w.Header().Get("Content-Security-Policy"); got != "default-src 'none'; sandbox" {
			t.Fatalf("CSP = %q", got)
		}
		if got := w.Header().Get("Cache-Control"); got != "no-store" {
			t.Fatalf("Cache-Control = %q", got)
		}
	}

	// Modified PNG: after (default) and before (first parent) both served inline; step maps to its merge.
	for _, sel := range [][2]string{{"shared", merge}, {"row-220", step}} {
		w := get(endpoint(source.ID, sel[0], sel[1], "img/pic.png", ""), nil)
		if w.Code != http.StatusOK || !bytes.Equal(w.Body.Bytes(), pngAfter) {
			t.Fatalf("after PNG %v: status=%d len=%d", sel, w.Code, w.Body.Len())
		}
		assertSecurityHeaders(w, "image/png", "inline")

		wb := get(endpoint(source.ID, sel[0], sel[1], "img/pic.png", "before"), nil)
		if wb.Code != http.StatusOK || !bytes.Equal(wb.Body.Bytes(), pngBefore) {
			t.Fatalf("before PNG %v: status=%d len=%d", sel, wb.Code, wb.Body.Len())
		}
		assertSecurityHeaders(wb, "image/png", "inline")
	}

	// SVG served inline with sandbox CSP (never as text/html).
	w := get(endpoint(source.ID, "shared", merge, "img/icon.svg", "after"), nil)
	if w.Code != http.StatusOK || !bytes.Equal(w.Body.Bytes(), svgBytes) {
		t.Fatalf("SVG status=%d", w.Code)
	}
	assertSecurityHeaders(w, "image/svg+xml", "inline")

	// Video with Range support (206 Partial Content).
	w = get(endpoint(source.ID, "shared", merge, "media/clip.mp4", "after"), map[string]string{"Range": "bytes=0-7"})
	if w.Code != http.StatusPartialContent || !bytes.Equal(w.Body.Bytes(), mp4Bytes[:8]) {
		t.Fatalf("Range MP4: status=%d body=%x", w.Code, w.Body.Bytes())
	}
	assertSecurityHeaders(w, "video/mp4", "inline")
	if got := w.Header().Get("Content-Range"); !strings.HasPrefix(got, "bytes 0-7/") {
		t.Fatalf("Content-Range = %q", got)
	}

	// Audio served inline.
	w = get(endpoint(source.ID, "shared", merge, "media/tone.wav", "after"), nil)
	if w.Code != http.StatusOK || !bytes.Equal(w.Body.Bytes(), wavBytes) {
		t.Fatalf("WAV status=%d", w.Code)
	}
	assertSecurityHeaders(w, "audio/wav", "inline")

	// Spoofed PNG (magic mismatch) -> downgraded to octet-stream attachment.
	w = get(endpoint(source.ID, "shared", merge, "img/spoof.png", "after"), nil)
	if w.Code != http.StatusOK || !bytes.Equal(w.Body.Bytes(), spoofPNG) {
		t.Fatalf("spoof PNG status=%d", w.Code)
	}
	assertSecurityHeaders(w, "application/octet-stream", `attachment; filename=spoof.png`)

	// HTML -> never served inline, always octet-stream attachment.
	w = get(endpoint(source.ID, "shared", merge, "report.html", "after"), nil)
	if w.Code != http.StatusOK || !bytes.Equal(w.Body.Bytes(), htmlBytes) {
		t.Fatalf("HTML status=%d", w.Code)
	}
	assertSecurityHeaders(w, "application/octet-stream", `attachment; filename=report.html`)

	// Deleted PNG: before succeeds, after is 404.
	w = get(endpoint(source.ID, "shared", merge, "img/gone.png", "before"), nil)
	if w.Code != http.StatusOK || !bytes.Equal(w.Body.Bytes(), deletedPNG) {
		t.Fatalf("deleted PNG before: status=%d", w.Code)
	}
	if w := get(endpoint(source.ID, "shared", merge, "img/gone.png", "after"), nil); w.Code != http.StatusNotFound {
		t.Fatalf("deleted PNG after: status=%d, want 404", w.Code)
	}

	// Added file has no before copy -> 404.
	if w := get(endpoint(source.ID, "shared", merge, "img/icon.svg", "before"), nil); w.Code != http.StatusNotFound {
		t.Fatalf("added SVG before: status=%d, want 404", w.Code)
	}

	// Oversized blob -> 413 Request Entity Too Large.
	if w := get(endpoint(source.ID, "shared", merge, "huge.bin", "after"), nil); w.Code != http.StatusRequestEntityTooLarge {
		t.Fatalf("oversized blob: status=%d, want 413: %s", w.Code, w.Body.String())
	}

	// Symlink escaping worktree -> 404 (never serves /etc/passwd).
	if w := get(endpoint(source.ID, "shared", merge, "escape.png", "after"), nil); w.Code != http.StatusNotFound {
		t.Fatalf("symlink blob: status=%d, want 404", w.Code)
	}

	// Unlisted file, traversal, wrong lane, wrong repo, unindexed commit -> 404.
	for _, target := range []string{
		endpoint(source.ID, "shared", merge, "unchanged.png", "after"),
		endpoint(source.ID, "shared", merge, "../etc/passwd", "after"),
		endpoint(source.ID, "row-220", merge, "img/pic.png", "after"),
		endpoint("repo1", "shared", merge, "img/pic.png", "after"),
		endpoint(source.ID, "shared", git("rev-parse", "HEAD"), "img/pic.png", "after"),
	} {
		if w := get(target, nil); w.Code != http.StatusNotFound {
			t.Fatalf("GET %s = %d, want 404", target, w.Code)
		}
	}

	// download=1 forces Content-Disposition: attachment; filename="<safeBasename>" while keeping security headers intact.
	w = get(endpoint(source.ID, "shared", merge, "img/pic.png", "after")+"&download=1", nil)
	if w.Code != http.StatusOK || !bytes.Equal(w.Body.Bytes(), pngAfter) {
		t.Fatalf("download=1 PNG after: status=%d len=%d", w.Code, w.Body.Len())
	}
	assertSecurityHeaders(w, "image/png", `attachment; filename="pic.png"`)

	w = get(endpoint(source.ID, "shared", merge, "img/pic.png", "before")+"&download=1", nil)
	if w.Code != http.StatusOK || !bytes.Equal(w.Body.Bytes(), pngBefore) {
		t.Fatalf("download=1 PNG before: status=%d len=%d", w.Code, w.Body.Len())
	}
	assertSecurityHeaders(w, "image/png", `attachment; filename="pic.png"`)

	// Bad queries -> 400.
	for _, target := range []string{
		endpoint(source.ID, "shared", merge, "img/pic.png", "middle"),
		endpoint(source.ID, "shared", merge, "\x00", "after"),
		endpoint(source.ID, "shared", merge, "img/pic.png", "after") + "&extra=1",
		endpoint(source.ID, "shared", merge, "img/pic.png", "after") + "&path=other",
		endpoint(source.ID, "shared", merge, "img/pic.png", "after") + "&download=0",
		endpoint(source.ID, "shared", merge, "img/pic.png", "after") + "&download=yes",
		endpoint(source.ID, "shared", merge, "img/pic.png", "after") + "&download=1&download=1",
		"/surface/blob?brane=bad&at=bad&path=img/pic.png",
	} {
		if w := get(target, nil); w.Code != http.StatusBadRequest {
			t.Fatalf("GET %s = %d, want 400", target, w.Code)
		}
	}

	// Non-GET/HEAD -> 405.
	pw := httptest.NewRecorder()
	d.Handler().ServeHTTP(pw, httptest.NewRequest(http.MethodPost, endpoint(source.ID, "shared", merge, "img/pic.png", "after"), nil))
	if pw.Code != http.StatusMethodNotAllowed {
		t.Fatalf("POST /surface/blob = %d, want 405", pw.Code)
	}

	// Verify file.json reports image metadata + sha256 + blobAvailable for PNG and SVG.
	fq := url.Values{"brane": {source.ID + ":brane:shared"}, "at": {source.ID + ":commit:" + merge}, "path": {"img/pic.png"}}
	fw := followRequest(d, "/surface/file.json?"+fq.Encode())
	if fw.Code != http.StatusOK {
		t.Fatalf("file.json PNG: %d %s", fw.Code, fw.Body.String())
	}
	var fp surfacefollow.FilePreview
	if err := json.Unmarshal(fw.Body.Bytes(), &fp); err != nil {
		t.Fatal(err)
	}
	if fp.Kind != "image" || fp.Mime != "image/png" || !fp.BlobAvailable || fp.SHA256 == nil || fp.SHA256.After == "" || fp.Text != nil {
		t.Fatalf("unexpected PNG FilePreview: %+v", fp)
	}
	fq.Set("path", "img/icon.svg")
	fw = followRequest(d, "/surface/file.json?"+fq.Encode())
	if fw.Code != http.StatusOK {
		t.Fatalf("file.json SVG: %d", fw.Code)
	}
	fp = surfacefollow.FilePreview{}
	if err := json.Unmarshal(fw.Body.Bytes(), &fp); err != nil {
		t.Fatal(err)
	}
	if fp.Kind != "image" || fp.Mime != "image/svg+xml" || !fp.BlobAvailable || fp.Text == nil {
		t.Fatalf("unexpected SVG FilePreview: %+v", fp)
	}
}

func TestSurfaceEpisodeBlobServesOnlyVerifiedCommittedOutputs(t *testing.T) {
	seed := newReportSeed(t)
	d := seed.d
	repo, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	git := func(args ...string) string {
		t.Helper()
		cmd := exec.Command("git", append([]string{"-C", repo}, args...)...)
		out, err := cmd.CombinedOutput()
		if err != nil {
			t.Fatalf("git %v: %v: %s", args, err, out)
		}
		return strings.TrimSpace(string(out))
	}
	writeBytes := func(path string, data []byte) {
		t.Helper()
		if err := os.WriteFile(filepath.Join(repo, path), data, 0o600); err != nil {
			t.Fatal(err)
		}
		git("add", "--", path)
	}
	readPNG := []byte{0x89, 'P', 'N', 'G', '\r', '\n', 0x1a, '\n', 'R', 'E', 'A', 'D'}
	writeSVG := []byte(`<svg xmlns="http://www.w3.org/2000/svg"><rect width="1" height="1"/></svg>`)
	git("init", "-q", "-b", "dev")
	git("config", "user.name", "World Test")
	git("config", "user.email", "world@example.invalid")
	git("config", "commit.gpgSign", "false")
	writeBytes("input.png", readPNG)
	writeBytes("secret.png", readPNG)
	git("commit", "-qm", "base")
	base := git("rev-parse", "HEAD")
	writeBytes("out.svg", writeSVG)
	git("commit", "-qm", "finish")
	finish := git("rev-parse", "HEAD")
	// Mutable post-finish edit must never be served.
	writeBytes("out.svg", []byte("<svg>mutable</svg>"))

	d.follow = &surfaceFollow{config: surfacefollow.Config{Repos: []surfacefollow.Repo{{ID: "repo0", Repo: repo, Branch: "dev"}}}}
	injectFollow(d, followSnapshotFor(t, "episode-blob", []string{"repo0"}, nil))
	start := overlayStart("wa1", repo, time.Now())
	start.Base.SHA = base
	mintSurfaceTaskStart(t, d, start)

	seed.readCall("wa1", "read", map[string]any{"path": "input.png", "offset": 1},
		read(50, map[string]any{"ok": true, "content": "x", "total_lines": 1}), nil)
	commitEpisodeFileProof(t, seed, "svg-write", "write", "out.svg", string(writeSVG))

	blobReq := func(source, path, side string) *httptest.ResponseRecorder {
		q := url.Values{"brane": {"repo0:brane:shared"}, "at": {"repo0:episode:wa1"}, "path": {path}, "source": {source}}
		if side != "" {
			q.Set("side", side)
		}
		return followRequest(d, "/surface/blob?"+q.Encode())
	}

	// Episode read serves immutable base PNG inline.
	w := blobReq("episode-read", "input.png", "")
	if w.Code != http.StatusOK || !bytes.Equal(w.Body.Bytes(), readPNG) || w.Header().Get("Content-Type") != "image/png" {
		t.Fatalf("episode-read PNG: code=%d ct=%q", w.Code, w.Header().Get("Content-Type"))
	}
	// Unlisted file and before-side refused.
	if w := blobReq("episode-read", "secret.png", ""); w.Code != http.StatusNotFound {
		t.Fatalf("unlisted episode blob: %d, want 404", w.Code)
	}
	if w := blobReq("episode-read", "input.png", "before"); w.Code != http.StatusNotFound {
		t.Fatalf("episode before blob: %d, want 404", w.Code)
	}
	// Write without trusted finish is 404.
	if w := blobReq("episode-write", "out.svg", ""); w.Code != http.StatusNotFound {
		t.Fatalf("episode-write before finish: %d, want 404", w.Code)
	}
	// With trusted finish, verified SVG is served from finish commit (not mutable worktree).
	putFinish(t, d, EpisodeFinish{Episode: "wa1", Commit: finish, Outcome: "done"}, finishProvenance)
	w = blobReq("episode-write", "out.svg", "")
	if w.Code != http.StatusOK || !bytes.Equal(w.Body.Bytes(), writeSVG) || w.Header().Get("Content-Type") != "image/svg+xml" {
		t.Fatalf("episode-write SVG: code=%d ct=%q body=%s", w.Code, w.Header().Get("Content-Type"), w.Body.String())
	}
	if got := w.Header().Get("Content-Disposition"); got != "inline" {
		t.Fatalf("episode-write inline Content-Disposition = %q, want inline", got)
	}

	// download=1 works on episode-read and episode-write blobs with attachment disposition and security headers intact.
	for _, tc := range []struct {
		source   string
		path     string
		wantBody []byte
		wantDisp string
	}{
		{"episode-read", "input.png", readPNG, `attachment; filename="input.png"`},
		{"episode-write", "out.svg", writeSVG, `attachment; filename="out.svg"`},
	} {
		q := url.Values{
			"brane": {"repo0:brane:shared"}, "at": {"repo0:episode:wa1"},
			"path": {tc.path}, "source": {tc.source}, "download": {"1"},
		}
		dw := followRequest(d, "/surface/blob?"+q.Encode())
		if dw.Code != http.StatusOK || !bytes.Equal(dw.Body.Bytes(), tc.wantBody) {
			t.Fatalf("%s download=1: code=%d len=%d", tc.source, dw.Code, dw.Body.Len())
		}
		if got := dw.Header().Get("Content-Disposition"); got != tc.wantDisp {
			t.Fatalf("%s Content-Disposition = %q, want %q", tc.source, got, tc.wantDisp)
		}
		if got := dw.Header().Get("X-Content-Type-Options"); got != "nosniff" {
			t.Fatalf("%s X-Content-Type-Options = %q", tc.source, got)
		}
		if got := dw.Header().Get("Content-Security-Policy"); got != surfaceBlobCSP {
			t.Fatalf("%s CSP = %q", tc.source, got)
		}
	}
}

func TestSafeBlobFilenameSanitizesUnsafeChars(t *testing.T) {
	cases := [][2]string{
		{"dir/sub/report.pdf", "report.pdf"},
		{`win\dir\file.png`, "file.png"},
		{`bad"name;evil.txt`, "bad_name_evil.txt"},
		{"line\r\nbreak.txt", "line__break.txt"},
		{"café.txt", "caf_.txt"},
		{"..", "blob"},
		{"", "blob"},
	}
	for _, tc := range cases {
		if got := safeBlobFilename(tc[0]); got != tc[1] {
			t.Fatalf("safeBlobFilename(%q) = %q, want %q", tc[0], got, tc[1])
		}
	}
}
