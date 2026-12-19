package daemon

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"net/textproto"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func newAppRunsTestDaemon(t *testing.T) *Daemon {
	t.Helper()
	db := filepath.Join(t.TempDir(), "world.db")
	d, err := New(boundedTestContext(t), Config{
		DBPath:         db,
		BindHost:       DefaultBindHost,
		SurfaceOrigins: []string{"http://localhost:7644"},
	})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = d.Close() })
	return d
}

type docparseMultipartField struct {
	name     string
	filename string
	value    []byte
}

func makeDocparseMultipart(t *testing.T, fields []docparseMultipartField) (*bytes.Buffer, string) {
	t.Helper()
	var buf bytes.Buffer
	mw := multipart.NewWriter(&buf)
	for _, f := range fields {
		if f.filename != "" {
			h := make(textproto.MIMEHeader)
			h.Set("Content-Disposition", fmt.Sprintf(`form-data; name=%q; filename=%q`, f.name, f.filename))
			h.Set("Content-Type", "application/octet-stream")
			pw, err := mw.CreatePart(h)
			if err != nil {
				t.Fatal(err)
			}
			if _, err := pw.Write(f.value); err != nil {
				t.Fatal(err)
			}
		} else {
			if err := mw.WriteField(f.name, string(f.value)); err != nil {
				t.Fatal(err)
			}
		}
	}
	if err := mw.Close(); err != nil {
		t.Fatal(err)
	}
	return &buf, mw.FormDataContentType()
}

func newSameOriginDocparseRequest(t *testing.T, body *bytes.Buffer, contentType string) *http.Request {
	t.Helper()
	req := httptest.NewRequest(http.MethodPost, "http://localhost:7644/surface/apps/docparse/run", body)
	req.Host = "localhost:7644"
	req.Header.Set("Origin", "http://localhost:7644")
	req.Header.Set("Sec-Fetch-Site", "same-origin")
	req.Header.Set("Content-Type", contentType)
	return req
}

func TestSurfaceDocparseParseRunAndBlobDownload(t *testing.T) {
	d := newAppRunsTestDaemon(t)

	mdPayload := []byte("# Invoice Summary\n\nTotal: **$420.00**\n")
	jsonPayload := []byte(`{"blocks":[{"type":"heading","text":"Invoice Summary"}]}`)

	var gotArgs []string
	d.docparseRunner = func(_ context.Context, workdir string, args []string) ([]byte, error) {
		gotArgs = append([]string(nil), args...)
		// Expect: <input> --output-dir <dir>
		if len(args) != 3 || args[1] != "--output-dir" {
			return nil, fmt.Errorf("unexpected args: %v", args)
		}
		if _, err := os.Stat(filepath.Join(workdir, args[0])); err != nil {
			return nil, fmt.Errorf("input missing in workdir: %w", err)
		}
		outDir := args[2]
		if err := os.WriteFile(filepath.Join(outDir, "invoice.md"), mdPayload, 0o600); err != nil {
			return nil, err
		}
		if err := os.WriteFile(filepath.Join(outDir, "invoice.json"), jsonPayload, 0o600); err != nil {
			return nil, err
		}
		return nil, nil
	}

	h := d.Handler()
	pdfBytes := []byte("%PDF-1.7 invoice test content\n")
	body, ct := makeDocparseMultipart(t, []docparseMultipartField{
		{name: "file", filename: "invoice.pdf", value: pdfBytes},
		{name: "action", value: []byte("parse")},
	})

	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, newSameOriginDocparseRequest(t, body, ct))
	if rec.Code != http.StatusOK {
		t.Fatalf("POST /surface/apps/docparse/run status = %d, want 200: %s", rec.Code, rec.Body.String())
	}

	var run AppRunRecord
	if err := json.Unmarshal(rec.Body.Bytes(), &run); err != nil {
		t.Fatalf("decode run record: %v", err)
	}
	if run.Schema != AppRunSchema {
		t.Fatalf("schema = %q, want %q", run.Schema, AppRunSchema)
	}
	if !appRunIDRe.MatchString(run.ID) {
		t.Fatalf("unexpected run ID %q", run.ID)
	}
	if run.App != "docparse" || run.Action != "parse" || run.Status != "ok" {
		t.Fatalf("unexpected run header: %+v", run)
	}
	if len(gotArgs) != 3 || gotArgs[0] != "invoice.pdf" || gotArgs[1] != "--output-dir" {
		t.Fatalf("unexpected docparse CLI args: %v", gotArgs)
	}
	if len(run.Inputs) != 1 || run.Inputs[0].Name != "invoice.pdf" {
		t.Fatalf("unexpected inputs: %+v", run.Inputs)
	}
	if len(run.Outputs) != 2 {
		t.Fatalf("outputs len = %d, want 2: %+v", len(run.Outputs), run.Outputs)
	}
	if run.PreviewMarkdown != string(mdPayload) {
		t.Fatalf("preview_markdown = %q, want %q", run.PreviewMarkdown, string(mdPayload))
	}
	if run.PreviewJSON != string(jsonPayload) {
		t.Fatalf("preview_json = %q, want %q", run.PreviewJSON, string(jsonPayload))
	}

	// Verify GET /surface/app-runs.json returns the persisted run.
	listReq := httptest.NewRequest(http.MethodGet, "http://localhost:7644/surface/app-runs.json?app=docparse&limit=10", nil)
	listReq.Host = "localhost:7644"
	listRec := httptest.NewRecorder()
	h.ServeHTTP(listRec, listReq)
	if listRec.Code != http.StatusOK {
		t.Fatalf("GET /surface/app-runs.json status = %d, want 200: %s", listRec.Code, listRec.Body.String())
	}
	var listResp surfaceAppRunsResponse
	if err := json.Unmarshal(listRec.Body.Bytes(), &listResp); err != nil {
		t.Fatalf("decode app-runs list: %v", err)
	}
	if listResp.Schema != SurfaceAppRunsSchema || len(listResp.Runs) != 1 || listResp.Runs[0].ID != run.ID {
		t.Fatalf("unexpected app-runs response: %+v", listResp)
	}

	// Verify GET /surface/app-runs/blob?download=1 returns exact bytes + headers.
	var mdOut AppRunArtifact
	for _, o := range run.Outputs {
		if o.Name == "invoice.md" {
			mdOut = o
		}
	}
	if mdOut.DownloadURL == "" || !strings.Contains(mdOut.DownloadURL, "download=1") {
		t.Fatalf("missing download_url on output: %+v", mdOut)
	}
	blobReq := httptest.NewRequest(http.MethodGet, "http://localhost:7644"+mdOut.DownloadURL, nil)
	blobReq.Host = "localhost:7644"
	blobRec := httptest.NewRecorder()
	h.ServeHTTP(blobRec, blobReq)
	if blobRec.Code != http.StatusOK {
		t.Fatalf("GET blob status = %d, want 200: %s", blobRec.Code, blobRec.Body.String())
	}
	if !bytes.Equal(blobRec.Body.Bytes(), mdPayload) {
		t.Fatalf("blob body mismatch: got %q", blobRec.Body.String())
	}
	wantSum := sha256.Sum256(mdPayload)
	if got := blobRec.Header().Get("X-World-SHA256"); got != hex.EncodeToString(wantSum[:]) {
		t.Fatalf("X-World-SHA256 = %q, want %q", got, hex.EncodeToString(wantSum[:]))
	}
	if got := blobRec.Header().Get("X-Content-Type-Options"); got != "nosniff" {
		t.Fatalf("X-Content-Type-Options = %q, want nosniff", got)
	}
	if got := blobRec.Header().Get("Cache-Control"); got != "no-store" {
		t.Fatalf("Cache-Control = %q, want no-store", got)
	}
	if cd := blobRec.Header().Get("Content-Disposition"); !strings.Contains(cd, "attachment") || !strings.Contains(cd, "invoice.md") {
		t.Fatalf("Content-Disposition = %q, want attachment with invoice.md", cd)
	}
}

func TestSurfaceDocparseConvertRuns(t *testing.T) {
	d := newAppRunsTestDaemon(t)
	h := d.Handler()

	// 1. .cad.json -> .dxf
	t.Run("cad_json_to_dxf", func(t *testing.T) {
		dxfBytes := []byte("0\nSECTION\n2\nENTITIES\n0\nENDSEC\n0\nEOF\n")
		d.docparseRunner = func(_ context.Context, _ string, args []string) ([]byte, error) {
			if len(args) != 3 || args[0] != "bracket.cad.json" || args[1] != "--convert" {
				return nil, fmt.Errorf("unexpected args: %v", args)
			}
			if !strings.HasSuffix(args[2], "bracket.dxf") {
				return nil, fmt.Errorf("expected output ending in bracket.dxf, got %q", args[2])
			}
			return nil, os.WriteFile(args[2], dxfBytes, 0o600)
		}

		body, ct := makeDocparseMultipart(t, []docparseMultipartField{
			{name: "file", filename: "bracket.cad.json", value: []byte(`{"schema":"docparse-cad/v1"}`)},
			{name: "action", value: []byte("convert")},
			{name: "target_ext", value: []byte(".dxf")},
		})
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, newSameOriginDocparseRequest(t, body, ct))
		if rec.Code != http.StatusOK {
			t.Fatalf("status = %d, want 200: %s", rec.Code, rec.Body.String())
		}
		var run AppRunRecord
		if err := json.Unmarshal(rec.Body.Bytes(), &run); err != nil {
			t.Fatal(err)
		}
		if run.Status != "ok" || run.TargetFormat != ".dxf" || len(run.Outputs) != 1 || run.Outputs[0].Name != "bracket.dxf" {
			t.Fatalf("unexpected convert run: %+v", run)
		}
	})

	// 2. .md -> .docx with optional reference_doc
	t.Run("md_to_docx_with_reference_doc", func(t *testing.T) {
		docxBytes := []byte("PK\x03\x04fake-docx-content")
		var sawRefDoc bool
		d.docparseRunner = func(_ context.Context, _ string, args []string) ([]byte, error) {
			if len(args) != 5 || args[0] != "proposal.md" || args[1] != "--convert" || args[3] != "--reference-doc" {
				return nil, fmt.Errorf("unexpected args: %v", args)
			}
			if _, err := os.Stat(args[4]); err != nil {
				return nil, fmt.Errorf("reference_doc not staged: %w", err)
			}
			sawRefDoc = strings.HasSuffix(args[4], "brand-template.docx")
			return nil, os.WriteFile(args[2], docxBytes, 0o600)
		}

		body, ct := makeDocparseMultipart(t, []docparseMultipartField{
			{name: "file", filename: "proposal.md", value: []byte("# Proposal\n\nHello world.\n")},
			{name: "action", value: []byte("convert")},
			{name: "target_ext", value: []byte(".docx")},
			{name: "reference_doc", filename: "brand-template.docx", value: []byte("PK\x03\x04template")},
		})
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, newSameOriginDocparseRequest(t, body, ct))
		if rec.Code != http.StatusOK {
			t.Fatalf("status = %d, want 200: %s", rec.Code, rec.Body.String())
		}
		if !sawRefDoc {
			t.Fatal("expected docparse runner to receive staged --reference-doc")
		}
		var run AppRunRecord
		if err := json.Unmarshal(rec.Body.Bytes(), &run); err != nil {
			t.Fatal(err)
		}
		if run.Status != "ok" || len(run.Inputs) != 2 || len(run.Outputs) != 1 || run.Outputs[0].Name != "proposal.docx" {
			t.Fatalf("unexpected docx convert run: %+v", run)
		}
	})
}

func TestSurfaceDocparseRejectsBadInputsAndCrossOrigin(t *testing.T) {
	d := newAppRunsTestDaemon(t)
	d.docparseRunner = func(_ context.Context, _ string, _ []string) ([]byte, error) {
		t.Fatal("docparseRunner must not be invoked for rejected requests")
		return nil, nil
	}
	h := d.Handler()

	// Cross-origin POST
	t.Run("cross_origin", func(t *testing.T) {
		body, ct := makeDocparseMultipart(t, []docparseMultipartField{
			{name: "file", filename: "a.md", value: []byte("hi")},
		})
		req := httptest.NewRequest(http.MethodPost, "http://localhost:7644/surface/apps/docparse/run", body)
		req.Host = "localhost:7644"
		req.Header.Set("Origin", "https://evil.example")
		req.Header.Set("Sec-Fetch-Site", "cross-site")
		req.Header.Set("Content-Type", ct)
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, req)
		if rec.Code != http.StatusForbidden {
			t.Fatalf("cross-origin status = %d, want 403", rec.Code)
		}
	})

	// Path traversal filename
	for _, badName := range []string{"../evil.pdf", "sub/dir.pdf", ".hidden.pdf"} {
		t.Run("bad_filename_"+badName, func(t *testing.T) {
			body, ct := makeDocparseMultipart(t, []docparseMultipartField{
				{name: "file", filename: badName, value: []byte("x")},
			})
			rec := httptest.NewRecorder()
			h.ServeHTTP(rec, newSameOriginDocparseRequest(t, body, ct))
			if rec.Code != http.StatusBadRequest {
				t.Fatalf("filename %q status = %d, want 400: %s", badName, rec.Code, rec.Body.String())
			}
		})
	}

	// Unsupported target_ext
	t.Run("unsupported_target_ext", func(t *testing.T) {
		body, ct := makeDocparseMultipart(t, []docparseMultipartField{
			{name: "file", filename: "doc.md", value: []byte("# hi")},
			{name: "action", value: []byte("convert")},
			{name: "target_ext", value: []byte(".exe")},
		})
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, newSameOriginDocparseRequest(t, body, ct))
		if rec.Code != http.StatusBadRequest {
			t.Fatalf("unsupported target_ext status = %d, want 400", rec.Code)
		}
	})

	// Missing file
	t.Run("missing_file", func(t *testing.T) {
		body, ct := makeDocparseMultipart(t, []docparseMultipartField{
			{name: "action", value: []byte("parse")},
		})
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, newSameOriginDocparseRequest(t, body, ct))
		if rec.Code != http.StatusBadRequest {
			t.Fatalf("missing file status = %d, want 400", rec.Code)
		}
	})

	// Blob endpoint rejects invalid run ID, traversal file, and symlinks
	t.Run("blob_validation_and_symlink", func(t *testing.T) {
		for _, q := range []string{
			"app=docparse&run=../bad&file=a.md",
			"app=docparse&run=run-123-abcdef&file=../secret.txt",
			"app=../bad&run=run-123-abcdef&file=a.md",
		} {
			req := httptest.NewRequest(http.MethodGet, "http://localhost:7644/surface/app-runs/blob?"+q, nil)
			req.Host = "localhost:7644"
			rec := httptest.NewRecorder()
			h.ServeHTTP(rec, req)
			if rec.Code != http.StatusBadRequest {
				t.Fatalf("blob query %q status = %d, want 400", q, rec.Code)
			}
		}

		// Symlink inside outputs dir must be refused
		outDir := filepath.Join(d.appRunsRoot(), "docparse", "run-1700000000-abcdef", "outputs")
		if err := os.MkdirAll(outDir, 0o700); err != nil {
			t.Fatal(err)
		}
		outside := filepath.Join(t.TempDir(), "secret.txt")
		if err := os.WriteFile(outside, []byte("top-secret"), 0o600); err != nil {
			t.Fatal(err)
		}
		if err := os.Symlink(outside, filepath.Join(outDir, "link.txt")); err != nil {
			t.Fatal(err)
		}
		req := httptest.NewRequest(http.MethodGet, "http://localhost:7644/surface/app-runs/blob?app=docparse&run=run-1700000000-abcdef&file=link.txt", nil)
		req.Host = "localhost:7644"
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, req)
		if rec.Code != http.StatusForbidden {
			t.Fatalf("symlink blob status = %d, want 403", rec.Code)
		}

		// Browser <a download> carries host-scoped cookies across ports on Tailscale;
		// ambient Cookie headers must be ignored on blob downloads while Authorization stays refused.
		if err := os.WriteFile(filepath.Join(outDir, "ok.md"), []byte("# ok\n"), 0o600); err != nil {
			t.Fatal(err)
		}
		reqCookie := httptest.NewRequest(http.MethodGet, "http://localhost:7644/surface/app-runs/blob?app=docparse&run=run-1700000000-abcdef&file=ok.md&download=1", nil)
		reqCookie.Host = "localhost:7644"
		reqCookie.Header.Set("Cookie", "sibling_app=abc123")
		recCookie := httptest.NewRecorder()
		h.ServeHTTP(recCookie, reqCookie)
		if recCookie.Code != http.StatusOK {
			t.Fatalf("blob with ambient Cookie status = %d, want 200: %s", recCookie.Code, recCookie.Body.String())
		}
		reqAuth := httptest.NewRequest(http.MethodGet, "http://localhost:7644/surface/app-runs/blob?app=docparse&run=run-1700000000-abcdef&file=ok.md", nil)
		reqAuth.Host = "localhost:7644"
		reqAuth.Header.Set("Authorization", "Bearer secret")
		recAuth := httptest.NewRecorder()
		h.ServeHTTP(recAuth, reqAuth)
		if recAuth.Code != http.StatusForbidden {
			t.Fatalf("blob with Authorization status = %d, want 403", recAuth.Code)
		}
	})
}

func TestResolveDocparseBinary(t *testing.T) {
	dir := t.TempDir()
	bin := filepath.Join(dir, "docparse")
	if err := os.WriteFile(bin, []byte("#!/bin/sh\nexit 0\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	got, err := resolveDocparseBinary("", "", []string{dir})
	if err != nil {
		t.Fatalf("resolveDocparseBinary failed: %v", err)
	}
	if got != bin {
		t.Fatalf("got %q, want %q", got, bin)
	}
}

func TestRunDocparseSurfacesStderrOnFailure(t *testing.T) {
	dir := t.TempDir()
	bin := filepath.Join(dir, "docparse")
	script := "#!/bin/sh\necho 'docparse: unsupported docx XML element <w:sdt>' >&2\nexit 1\n"
	if err := os.WriteFile(bin, []byte(script), 0o755); err != nil {
		t.Fatal(err)
	}
	d := &Daemon{docparseBin: bin}
	_, err := d.runDocparse(boundedTestContext(t), dir, []string{"bad.docx"})
	if err == nil {
		t.Fatal("expected error from failing docparse binary")
	}
	if !strings.Contains(err.Error(), "unsupported docx XML element") {
		t.Fatalf("error = %q, want stderr diagnostic included", err.Error())
	}
}
