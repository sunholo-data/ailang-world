package daemon

import (
	"bytes"
	"context"
	"encoding/json"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/sunholo-data/ailang-world/host/surfacefollow"
)

func newFilesStudioTestDaemon(t *testing.T, runner func(ctx context.Context, workdir string, args []string) ([]byte, error)) *Daemon {
	t.Helper()
	dir := t.TempDir()
	dbPath := filepath.Join(dir, "world.db")
	d := &Daemon{
		cfg: Config{
			DBPath:        dbPath,
			WorkspaceRoot: dir,
		},
		docparseRunner: runner,
		approveNow:     func() int64 { return 1766740000 },
	}
	return d
}

func makeFilesMultipartUpload(t *testing.T, fieldName, filename string, data []byte, fields map[string]string) (*bytes.Buffer, string) {
	t.Helper()
	var buf bytes.Buffer
	mw := multipart.NewWriter(&buf)
	if fieldName != "" {
		fw, err := mw.CreateFormFile(fieldName, filename)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := fw.Write(data); err != nil {
			t.Fatal(err)
		}
	}
	for k, v := range fields {
		if err := mw.WriteField(k, v); err != nil {
			t.Fatal(err)
		}
	}
	if err := mw.Close(); err != nil {
		t.Fatal(err)
	}
	return &buf, mw.FormDataContentType()
}

func stubDocparseRunner(t *testing.T) func(ctx context.Context, workdir string, args []string) ([]byte, error) {
	t.Helper()
	return func(_ context.Context, workdir string, args []string) ([]byte, error) {
		// Parse mode: <input> --output-dir <dir>
		for i := 0; i < len(args)-1; i++ {
			if args[i] == "--output-dir" {
				outDir := args[i+1]
				input := args[0]
				stem := strings.TrimSuffix(input, filepath.Ext(input))
				md := "# Parsed " + input + "\n\nHello from AILANG Parse.\n"
				blocks := `{"format":"docx","blocks":[{"type":"heading","text":"Parsed ` + input + `"}]}`
				if err := os.WriteFile(filepath.Join(outDir, stem+".md"), []byte(md), 0o600); err != nil {
					return nil, err
				}
				if err := os.WriteFile(filepath.Join(outDir, stem+".json"), []byte(blocks), 0o600); err != nil {
					return nil, err
				}
				return []byte("ok"), nil
			}
			if args[i] == "--convert" {
				outPath := args[i+1]
				srcBytes, err := os.ReadFile(filepath.Join(workdir, args[0]))
				if err != nil {
					return nil, err
				}
				payload := append([]byte("PK-STUB-CONVERTED:"), srcBytes...)
				if err := os.WriteFile(outPath, payload, 0o600); err != nil {
					return nil, err
				}
				return []byte("converted"), nil
			}
		}
		return nil, os.ErrInvalid
	}
}

func TestSurfaceFilesOpenDirectAndChainedRoundTrip(t *testing.T) {
	d := newFilesStudioTestDaemon(t, stubDocparseRunner(t))
	origins := []string{"http://localhost:7644"}

	// 1. Open direct Markdown upload.
	buf, ct := makeFilesMultipartUpload(t, "file", "notes.md", []byte("# Notes\n\nDirect text.\n"), nil)
	req := httptest.NewRequest(http.MethodPost, "http://localhost:7644/surface/apps/files/open", buf)
	req.Header.Set("Origin", "http://localhost:7644")
	req.Header.Set("Sec-Fetch-Site", "same-origin")
	req.Header.Set("Content-Type", ct)
	rec := httptest.NewRecorder()
	d.handleSurfaceFilesOpen(rec, req, origins)
	if rec.Code != http.StatusOK {
		t.Fatalf("open direct md status=%d body=%s", rec.Code, rec.Body.String())
	}
	var openDirect surfaceFilesOpenResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &openDirect); err != nil {
		t.Fatal(err)
	}
	if openDirect.FormatMode != filesFormatDirect || openDirect.ChainedRun != nil || openDirect.Content != "# Notes\n\nDirect text.\n" {
		t.Fatalf("unexpected direct open response: %+v", openDirect)
	}

	// 2. Open .docx upload -> automatically chains docparse parse underneath!
	buf2, ct2 := makeFilesMultipartUpload(t, "file", "proposal.docx", []byte("FAKE-DOCX-BYTES"), nil)
	req2 := httptest.NewRequest(http.MethodPost, "http://localhost:7644/surface/apps/files/open", buf2)
	req2.Header.Set("Origin", "http://localhost:7644")
	req2.Header.Set("Sec-Fetch-Site", "same-origin")
	req2.Header.Set("Content-Type", ct2)
	rec2 := httptest.NewRecorder()
	d.handleSurfaceFilesOpen(rec2, req2, origins)
	if rec2.Code != http.StatusOK {
		t.Fatalf("open docx status=%d body=%s", rec2.Code, rec2.Body.String())
	}
	var openDocx surfaceFilesOpenResponse
	if err := json.Unmarshal(rec2.Body.Bytes(), &openDocx); err != nil {
		t.Fatal(err)
	}
	if openDocx.FormatMode != filesFormatDocparseEdit || openDocx.DefaultExportExt != ".docx" {
		t.Fatalf("unexpected docx mode/default: %+v", openDocx)
	}
	if openDocx.ChainedRun == nil || openDocx.ChainedRun.App != "docparse" || openDocx.ChainedRun.Action != "parse" {
		t.Fatalf("expected chained docparse parse run, got %+v", openDocx.ChainedRun)
	}
	if !strings.HasPrefix(openDocx.ParentRunRef, "app-run:docparse/") {
		t.Fatalf("expected app-run:docparse/ ref, got %q", openDocx.ParentRunRef)
	}
	if !strings.Contains(openDocx.Content, "Parsed proposal.docx") {
		t.Fatalf("expected parsed markdown content, got %q", openDocx.Content)
	}
	if !strings.Contains(openDocx.BlocksJSON, `"blocks"`) {
		t.Fatalf("expected parsed blocks_json, got %q", openDocx.BlocksJSON)
	}

	// 3. Edit and export back to .docx -> chains files -> docparse convert!
	exportReqBody, _ := json.Marshal(surfaceFilesRunRequest{
		Action:       "export",
		Filename:     "proposal.docx",
		Content:      openDocx.Content + "\n## Addendum\nEdited in World Document Studio.\n",
		TargetExt:    ".docx",
		ParentRunRef: openDocx.ParentRunRef,
	})
	req3 := httptest.NewRequest(http.MethodPost, "http://localhost:7644/surface/apps/files/run", bytes.NewReader(exportReqBody))
	req3.Header.Set("Origin", "http://localhost:7644")
	req3.Header.Set("Sec-Fetch-Site", "same-origin")
	req3.Header.Set("Content-Type", "application/json")
	rec3 := httptest.NewRecorder()
	d.handleSurfaceFilesRun(rec3, req3, origins)
	if rec3.Code != http.StatusOK {
		t.Fatalf("files export status=%d body=%s", rec3.Code, rec3.Body.String())
	}
	var exported AppRunRecord
	if err := json.Unmarshal(rec3.Body.Bytes(), &exported); err != nil {
		t.Fatal(err)
	}
	if exported.Status != "ok" || exported.App != "files" || exported.ChainedApp != "docparse" || exported.ChainedRunID == "" {
		t.Fatalf("unexpected exported run: %+v", exported)
	}
	wantTrail := []string{"docparse", "files", "docparse"}
	if !slices.Equal(exported.ChainTrail, wantTrail) {
		t.Fatalf("ChainTrail = %v, want %v", exported.ChainTrail, wantTrail)
	}
	if len(exported.Outputs) < 2 || exported.Outputs[0].Name != "proposal.docx" {
		t.Fatalf("expected proposal.docx first in outputs, got %+v", exported.Outputs)
	}

	// 4. Download the exported .docx blob via GET /surface/app-runs/blob.
	dlReq := httptest.NewRequest(http.MethodGet, "http://localhost:7644"+exported.Outputs[0].DownloadURL, nil)
	dlRec := httptest.NewRecorder()
	d.handleSurfaceAppRunsBlob(dlRec, dlReq, origins)
	if dlRec.Code != http.StatusOK || !bytes.Contains(dlRec.Body.Bytes(), []byte("Edited in World Document Studio.")) {
		t.Fatalf("download blob status=%d body=%q", dlRec.Code, dlRec.Body.String())
	}

	// 5. Re-open the saved .md output via open-run (app-run:files/...) and also pipe it into docparse directly!
	filesMdRef := formatAppRunRef("files", exported.ID, "proposal.md")
	reopenBody, _ := json.Marshal(surfaceFilesOpenRequest{
		Action:      "open-run",
		InputRunRef: filesMdRef,
	})
	req4 := httptest.NewRequest(http.MethodPost, "http://localhost:7644/surface/apps/files/open", bytes.NewReader(reopenBody))
	req4.Header.Set("Origin", "http://localhost:7644")
	req4.Header.Set("Sec-Fetch-Site", "same-origin")
	req4.Header.Set("Content-Type", "application/json")
	rec4 := httptest.NewRecorder()
	d.handleSurfaceFilesOpen(rec4, req4, origins)
	if rec4.Code != http.StatusOK {
		t.Fatalf("open-run status=%d body=%s", rec4.Code, rec4.Body.String())
	}
	var reopened surfaceFilesOpenResponse
	if err := json.Unmarshal(rec4.Body.Bytes(), &reopened); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(reopened.Content, "Edited in World Document Studio.") {
		t.Fatalf("reopened content mismatch: %q", reopened.Content)
	}

	// 6. Direct app-to-app chaining into POST /surface/apps/docparse/run via input_run_ref.
	dpBuf, dpCT := makeFilesMultipartUpload(t, "", "", nil, map[string]string{
		"input_run_ref": filesMdRef,
		"action":        "convert",
		"target_ext":    ".html",
	})
	dpReq := httptest.NewRequest(http.MethodPost, "http://localhost:7644/surface/apps/docparse/run", dpBuf)
	dpReq.Header.Set("Origin", "http://localhost:7644")
	dpReq.Header.Set("Sec-Fetch-Site", "same-origin")
	dpReq.Header.Set("Content-Type", dpCT)
	dpRec := httptest.NewRecorder()
	d.handleSurfaceDocparseRun(dpRec, dpReq, origins)
	if dpRec.Code != http.StatusOK {
		t.Fatalf("chained docparse run status=%d body=%s", dpRec.Code, dpRec.Body.String())
	}
	var dpRun AppRunRecord
	if err := json.Unmarshal(dpRec.Body.Bytes(), &dpRun); err != nil {
		t.Fatal(err)
	}
	if dpRun.ParentRunRef != filesMdRef || dpRun.Status != "ok" || len(dpRun.Outputs) != 1 || dpRun.Outputs[0].Name != "proposal.html" {
		t.Fatalf("unexpected chained docparse run: %+v", dpRun)
	}
}

func TestSurfaceFilesOpenRepoAndSecurityRefusals(t *testing.T) {
	// Set up a tiny git repo with README.md.
	repoDir := t.TempDir()
	runGit := func(args ...string) {
		t.Helper()
		cmd := exec.Command("git", append([]string{"-C", repoDir}, args...)...)
		cmd.Env = append(os.Environ(),
			"GIT_AUTHOR_NAME=Test", "GIT_AUTHOR_EMAIL=test@example.com",
			"GIT_COMMITTER_NAME=Test", "GIT_COMMITTER_EMAIL=test@example.com",
		)
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("git %v: %v\n%s", args, err, out)
		}
	}
	runGit("init")
	if err := os.WriteFile(filepath.Join(repoDir, "README.md"), []byte("# Repo Doc\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	runGit("add", "README.md")
	runGit("commit", "-m", "init")

	d := newFilesStudioTestDaemon(t, stubDocparseRunner(t))
	d.follow = &surfaceFollow{
		config: surfacefollow.Config{
			Repos: []surfacefollow.Repo{{ID: "demo", Repo: repoDir}},
		},
	}
	origins := []string{"http://localhost:7644"}

	// Valid repo open.
	body, _ := json.Marshal(surfaceFilesOpenRequest{Action: "open-repo", Repo: "demo", Path: "README.md"})
	req := httptest.NewRequest(http.MethodPost, "http://localhost:7644/surface/apps/files/open", bytes.NewReader(body))
	req.Header.Set("Origin", "http://localhost:7644")
	req.Header.Set("Sec-Fetch-Site", "same-origin")
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	d.handleSurfaceFilesOpen(rec, req, origins)
	if rec.Code != http.StatusOK {
		t.Fatalf("open-repo status=%d body=%s", rec.Code, rec.Body.String())
	}
	var resp surfaceFilesOpenResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &resp); err != nil {
		t.Fatal(err)
	}
	if resp.Content != "# Repo Doc\n" || resp.SourceRepo != "demo" || resp.SourcePath != "README.md" {
		t.Fatalf("unexpected open-repo resp: %+v", resp)
	}

	// Refusal 1: Path traversal rejected.
	badBody, _ := json.Marshal(surfaceFilesOpenRequest{Action: "open-repo", Repo: "demo", Path: "../etc/passwd"})
	badReq := httptest.NewRequest(http.MethodPost, "http://localhost:7644/surface/apps/files/open", bytes.NewReader(badBody))
	badReq.Header.Set("Origin", "http://localhost:7644")
	badReq.Header.Set("Sec-Fetch-Site", "same-origin")
	badReq.Header.Set("Content-Type", "application/json")
	badRec := httptest.NewRecorder()
	d.handleSurfaceFilesOpen(badRec, badReq, origins)
	if badRec.Code != http.StatusBadRequest {
		t.Fatalf("traversal status=%d, want 400", badRec.Code)
	}

	// Refusal 2: Unsupported extension rejected.
	exeBuf, exeCT := makeFilesMultipartUpload(t, "file", "malware.exe", []byte("MZ"), nil)
	exeReq := httptest.NewRequest(http.MethodPost, "http://localhost:7644/surface/apps/files/open", exeBuf)
	exeReq.Header.Set("Origin", "http://localhost:7644")
	exeReq.Header.Set("Sec-Fetch-Site", "same-origin")
	exeReq.Header.Set("Content-Type", exeCT)
	exeRec := httptest.NewRecorder()
	d.handleSurfaceFilesOpen(exeRec, exeReq, origins)
	if exeRec.Code != http.StatusBadRequest {
		t.Fatalf("unsupported ext status=%d, want 400", exeRec.Code)
	}

	// Refusal 3: Cookie header rejected.
	cookieReq := httptest.NewRequest(http.MethodPost, "http://localhost:7644/surface/apps/files/open", bytes.NewReader(body))
	cookieReq.Header.Set("Origin", "http://localhost:7644")
	cookieReq.Header.Set("Cookie", "sid=123")
	cookieReq.Header.Set("Content-Type", "application/json")
	cookieRec := httptest.NewRecorder()
	d.handleSurfaceFilesOpen(cookieRec, cookieReq, origins)
	if cookieRec.Code != http.StatusForbidden {
		t.Fatalf("cookie status=%d, want 403", cookieRec.Code)
	}
}
