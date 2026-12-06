package daemon

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"net/textproto"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/sunholo-data/ailang-world/host/surfacefollow"
)

func newAppInputsTestDaemon(t *testing.T) (*Daemon, string) {
	t.Helper()
	ws := t.TempDir()
	db := filepath.Join(t.TempDir(), "world.db")
	d, err := New(boundedTestContext(t), Config{
		DBPath:         db,
		BindHost:       DefaultBindHost,
		WorkspaceRoot:  ws,
		SurfaceOrigins: []string{"http://localhost:7644"},
	})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = d.Close() })
	return d, ws
}

func makeMultipartUpload(t *testing.T, parts []struct {
	field    string
	filename string
	content  []byte
}) (*bytes.Buffer, string) {
	t.Helper()
	var buf bytes.Buffer
	mw := multipart.NewWriter(&buf)
	for _, p := range parts {
		h := make(textproto.MIMEHeader)
		h.Set("Content-Disposition", fmt.Sprintf(`form-data; name=%q; filename=%q`, p.field, p.filename))
		h.Set("Content-Type", "application/octet-stream")
		pw, err := mw.CreatePart(h)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := pw.Write(p.content); err != nil {
			t.Fatal(err)
		}
	}
	if err := mw.Close(); err != nil {
		t.Fatal(err)
	}
	return &buf, mw.FormDataContentType()
}

func newSameOriginUploadRequest(t *testing.T, body io.Reader, contentType string) *http.Request {
	t.Helper()
	req := httptest.NewRequest(http.MethodPost, "http://localhost:7644/surface/app-inputs", body)
	req.Host = "localhost:7644"
	req.Header.Set("Origin", "http://localhost:7644")
	req.Header.Set("Sec-Fetch-Site", "same-origin")
	req.Header.Set("Content-Type", contentType)
	return req
}

func assertAppInputSecurityHeaders(t *testing.T, w *httptest.ResponseRecorder) {
	t.Helper()
	want := map[string]string{
		"Content-Security-Policy": appInputsCSP,
		"Cache-Control":           "no-store",
		"X-Content-Type-Options":  "nosniff",
		"Referrer-Policy":         "no-referrer",
	}
	for k, v := range want {
		if got := w.Header().Get(k); got != v {
			t.Errorf("header %s = %q, want %q", k, got, v)
		}
	}
}

func TestSurfaceAppInputsUploadHappyPath(t *testing.T) {
	d, ws := newAppInputsTestDaemon(t)
	h := d.Handler()

	pdfBytes := []byte("%PDF-1.7 sample invoice content\n")
	txtBytes := []byte("notes for layout trial")
	body, ct := makeMultipartUpload(t, []struct {
		field    string
		filename string
		content  []byte
	}{
		{field: "files", filename: "Q4 Report (Final).pdf", content: pdfBytes},
		{field: "files", filename: "notes.txt", content: txtBytes},
	})

	w := httptest.NewRecorder()
	h.ServeHTTP(w, newSameOriginUploadRequest(t, body, ct))
	if w.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200; body=%s", w.Code, w.Body.String())
	}
	assertAppInputSecurityHeaders(t, w)

	var resp surfaceAppInputsResponse
	if err := json.Unmarshal(w.Body.Bytes(), &resp); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	if resp.Schema != SurfaceAppInputsSchema {
		t.Errorf("schema = %q, want %q", resp.Schema, SurfaceAppInputsSchema)
	}
	if len(resp.Files) != 2 {
		t.Fatalf("len(files) = %d, want 2", len(resp.Files))
	}

	sum0 := sha256.Sum256(pdfBytes)
	hex0 := hex.EncodeToString(sum0[:])
	f0 := resp.Files[0]
	if f0.Name != "Q4 Report (Final).pdf" || f0.Path != "inbox/Q4 Report (Final).pdf" || f0.StagedRef != "sha256:"+hex0 || f0.Bytes != int64(len(pdfBytes)) {
		t.Errorf("file[0] = %+v", f0)
	}
	stagedPath := filepath.Join(ws, "staged-inputs", hex0[:16], f0.Name)
	gotBytes, err := os.ReadFile(stagedPath)
	if err != nil {
		t.Fatalf("staged file missing at %s: %v", stagedPath, err)
	}
	if !bytes.Equal(gotBytes, pdfBytes) {
		t.Errorf("staged bytes mismatch: got %q, want %q", gotBytes, pdfBytes)
	}

	sum1 := sha256.Sum256(txtBytes)
	hex1 := hex.EncodeToString(sum1[:])
	f1 := resp.Files[1]
	if f1.Name != "notes.txt" || f1.Path != "inbox/notes.txt" || f1.StagedRef != "sha256:"+hex1 || f1.Bytes != int64(len(txtBytes)) {
		t.Errorf("file[1] = %+v", f1)
	}
}

func TestSurfaceAppInputsUploadOversize413(t *testing.T) {
	d, ws := newAppInputsTestDaemon(t)
	h := d.Handler()

	// Stream a single file slightly over 25 MiB without double-buffering.
	pr, pw := io.Pipe()
	mw := multipart.NewWriter(pw)
	ct := mw.FormDataContentType()
	go func() {
		defer pw.Close()
		part, err := mw.CreateFormFile("files", "huge.bin")
		if err != nil {
			_ = pw.CloseWithError(err)
			return
		}
		chunk := make([]byte, 1<<20) // 1 MiB
		for i := 0; i < 26; i++ {
			if _, err := part.Write(chunk); err != nil {
				return
			}
		}
		_ = mw.Close()
	}()

	w := httptest.NewRecorder()
	h.ServeHTTP(w, newSameOriginUploadRequest(t, pr, ct))
	if w.Code != http.StatusRequestEntityTooLarge {
		t.Fatalf("status = %d, want 413; body=%s", w.Code, w.Body.String())
	}
	assertAppInputSecurityHeaders(t, w)

	// Ensure no temp or final files remain in staged-inputs.
	entries, err := os.ReadDir(filepath.Join(ws, "staged-inputs"))
	if err == nil && len(entries) != 0 {
		t.Errorf("expected empty staged-inputs after 413, found %d entries", len(entries))
	}
}

func TestSurfaceAppInputsUploadBadFilenamesAndLimits(t *testing.T) {
	d, _ := newAppInputsTestDaemon(t)
	h := d.Handler()

	badNames := []string{
		"../secret.txt",
		"../../etc/passwd",
		"sub/file.pdf",
		`sub\file.pdf`,
		".env",
		".hidden",
		"..",
		"foo..bar.txt",
		"",
		"   ",
		"bad\x00name.txt",
		"bad\nname.txt",
		strings.Repeat("a", maxAppInputNameBytes+1) + ".txt",
	}
	for _, name := range badNames {
		body, ct := makeMultipartUpload(t, []struct {
			field    string
			filename string
			content  []byte
		}{{field: "files", filename: name, content: []byte("x")}})

		w := httptest.NewRecorder()
		h.ServeHTTP(w, newSameOriginUploadRequest(t, body, ct))
		if w.Code != http.StatusBadRequest {
			t.Errorf("filename %q: status = %d, want 400; body=%s", name, w.Code, w.Body.String())
		}
		assertAppInputSecurityHeaders(t, w)
	}

	// More than 10 files in one request must be refused.
	var eleven []struct {
		field    string
		filename string
		content  []byte
	}
	for i := 0; i < 11; i++ {
		eleven = append(eleven, struct {
			field    string
			filename string
			content  []byte
		}{field: "files", filename: fmt.Sprintf("f%d.txt", i), content: []byte("ok")})
	}
	body, ct := makeMultipartUpload(t, eleven)
	w := httptest.NewRecorder()
	h.ServeHTTP(w, newSameOriginUploadRequest(t, body, ct))
	if w.Code != http.StatusBadRequest {
		t.Errorf("11 files: status = %d, want 400; body=%s", w.Code, w.Body.String())
	}
}

func TestSurfaceAppInputsUploadGuards(t *testing.T) {
	d, _ := newAppInputsTestDaemon(t)
	h := d.Handler()

	body, ct := makeMultipartUpload(t, []struct {
		field    string
		filename string
		content  []byte
	}{{field: "files", filename: "ok.txt", content: []byte("hello")}})

	// 1. Misdirected Host -> 421
	req := httptest.NewRequest(http.MethodPost, "http://evil.example/surface/app-inputs", bytes.NewReader(body.Bytes()))
	req.Host = "evil.example"
	req.Header.Set("Origin", "http://127.0.0.1")
	req.Header.Set("Content-Type", ct)
	w := httptest.NewRecorder()
	h.ServeHTTP(w, req)
	if w.Code != http.StatusMisdirectedRequest {
		t.Errorf("bad Host: status = %d, want 421", w.Code)
	}

	// 2. Cross-origin -> 403
	req = httptest.NewRequest(http.MethodPost, "http://localhost:7644/surface/app-inputs", bytes.NewReader(body.Bytes()))
	req.Host = "localhost:7644"
	req.Header.Set("Origin", "https://evil.example")
	req.Header.Set("Content-Type", ct)
	w = httptest.NewRecorder()
	h.ServeHTTP(w, req)
	if w.Code != http.StatusForbidden {
		t.Errorf("cross-origin: status = %d, want 403", w.Code)
	}

	// 3. Wrong Content-Type -> 415
	req = httptest.NewRequest(http.MethodPost, "http://localhost:7644/surface/app-inputs", strings.NewReader("{}"))
	req.Host = "localhost:7644"
	req.Header.Set("Origin", "http://localhost:7644")
	req.Header.Set("Content-Type", "application/json")
	w = httptest.NewRecorder()
	h.ServeHTTP(w, req)
	if w.Code != http.StatusUnsupportedMediaType {
		t.Errorf("json content-type: status = %d, want 415", w.Code)
	}

	// 4. Cookie present -> 403
	req = newSameOriginUploadRequest(t, bytes.NewReader(body.Bytes()), ct)
	req.Header.Set("Cookie", "sid=abc")
	w = httptest.NewRecorder()
	h.ServeHTTP(w, req)
	if w.Code != http.StatusForbidden {
		t.Errorf("cookie header: status = %d, want 403", w.Code)
	}
}

func initTestGitRepoForInputs(t *testing.T, files map[string]string) string {
	t.Helper()
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("git not available")
	}
	dir := t.TempDir()
	run := func(args ...string) {
		t.Helper()
		cmd := exec.Command("git", append([]string{"-C", dir}, args...)...)
		cmd.Env = append(os.Environ(),
			"GIT_AUTHOR_NAME=Test",
			"GIT_AUTHOR_EMAIL=test@example.com",
			"GIT_COMMITTER_NAME=Test",
			"GIT_COMMITTER_EMAIL=test@example.com",
		)
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("git %v: %v\n%s", args, err, out)
		}
	}
	run("init", "-q")
	for rel, content := range files {
		full := filepath.Join(dir, filepath.FromSlash(rel))
		if err := os.MkdirAll(filepath.Dir(full), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(full, []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	run("add", ".")
	run("commit", "-q", "-m", "initial")
	return dir
}

func TestSurfaceRepoFilesListing(t *testing.T) {
	repoDir := initTestGitRepoForInputs(t, map[string]string{
		"README.md":           "# Repo",
		"docs/invoice.pdf":    "%PDF",
		"docs/Q4-Report.PDF":  "%PDF",
		"samples/layout.docx": "docx",
		"src/main.go":         "package main",
	})

	d, _ := newAppInputsTestDaemon(t)
	d.follow = &surfaceFollow{
		config: surfacefollow.Config{
			Repos: []surfacefollow.Repo{{ID: "docparse", Repo: repoDir, Branch: "main"}},
		},
	}
	h := d.Handler()

	// 1. List all files from default repo
	req := httptest.NewRequest(http.MethodGet, "http://localhost:7644/surface/repo-files.json", nil)
	req.Host = "localhost:7644"
	w := httptest.NewRecorder()
	h.ServeHTTP(w, req)
	if w.Code != http.StatusOK {
		t.Fatalf("GET repo-files: status = %d, want 200; body=%s", w.Code, w.Body.String())
	}
	assertAppInputSecurityHeaders(t, w)

	var resp surfaceRepoFilesResponse
	if err := json.Unmarshal(w.Body.Bytes(), &resp); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	if resp.Schema != SurfaceRepoFilesSchema || resp.Repo != "docparse" || resp.Total != 5 || len(resp.Files) != 5 {
		t.Fatalf("unexpected response: %+v", resp)
	}
	for _, f := range resp.Files {
		if strings.HasPrefix(f, "/") || strings.Contains(f, ".git/") || strings.Contains(f, "..") {
			t.Errorf("unsafe path returned: %q", f)
		}
	}

	// 2. Case-insensitive query filter ?repo=docparse&q=pdf
	req = httptest.NewRequest(http.MethodGet, "http://localhost:7644/surface/repo-files.json?repo=docparse&q=pdf", nil)
	req.Host = "localhost:7644"
	w = httptest.NewRecorder()
	h.ServeHTTP(w, req)
	if w.Code != http.StatusOK {
		t.Fatalf("filtered GET: status = %d, want 200", w.Code)
	}
	resp = surfaceRepoFilesResponse{}
	if err := json.Unmarshal(w.Body.Bytes(), &resp); err != nil {
		t.Fatal(err)
	}
	if resp.Total != 2 || len(resp.Files) != 2 {
		t.Errorf("filtered pdf = %+v, want 2 files", resp)
	}

	// 3. Unknown repo -> 404
	req = httptest.NewRequest(http.MethodGet, "http://localhost:7644/surface/repo-files.json?repo=missing", nil)
	req.Host = "localhost:7644"
	w = httptest.NewRecorder()
	h.ServeHTTP(w, req)
	if w.Code != http.StatusNotFound {
		t.Errorf("unknown repo: status = %d, want 404", w.Code)
	}

	// 4. Unknown query key -> 400
	req = httptest.NewRequest(http.MethodGet, "http://localhost:7644/surface/repo-files.json?bad=1", nil)
	req.Host = "localhost:7644"
	w = httptest.NewRecorder()
	h.ServeHTTP(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("unknown query key: status = %d, want 400", w.Code)
	}
}

func TestFilterSafeRepoFilesCapAndSanitization(t *testing.T) {
	var sb strings.Builder
	sb.WriteString(".git/config\x00")
	sb.WriteString("/etc/passwd\x00")
	sb.WriteString("../escape.txt\x00")
	sb.WriteString("a\\b.txt\x00")
	for i := 0; i < 250; i++ {
		fmt.Fprintf(&sb, "docs/file-%03d.pdf\x00", i)
	}
	files, total, truncated := filterSafeRepoFiles(sb.String(), "", maxRepoFilesListed)
	if total != 250 || len(files) != 200 || !truncated {
		t.Fatalf("got len=%d total=%d truncated=%v, want 200/250/true", len(files), total, truncated)
	}
}
