package daemon

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"mime"
	"mime/multipart"
	"net/http"
	"os"
	"path"
	"path/filepath"
	"sort"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/sunholo-data/ailang-world/host/surfacefollow"
	"github.com/sunholo-data/ailang-world/host/worldappail"
)

const (
	// SurfaceFilesOpenSchema is the response schema for POST /surface/apps/files/open.
	SurfaceFilesOpenSchema = "world/surface-files-open/v1"

	maxFilesOpenJSONBytes = 16 * 1024
	maxFilesRunJSONBytes  = maxFilesStudioContentBytes + (64 * 1024)
)

type surfaceFilesOpenRequest struct {
	Action      string `json:"action"`
	Repo        string `json:"repo,omitempty"`
	Path        string `json:"path,omitempty"`
	InputRunRef string `json:"input_run_ref,omitempty"`
}

type surfaceFilesOpenResponse struct {
	Schema           string        `json:"schema"`
	Filename         string        `json:"filename"`
	Ext              string        `json:"ext"`
	FormatMode       int           `json:"format_mode"`
	FormatLabel      string        `json:"format_label"`
	Editable         bool          `json:"editable"`
	DefaultExportExt string        `json:"default_export_ext"`
	Content          string        `json:"content"`
	BlocksJSON       string        `json:"blocks_json,omitempty"`
	Bytes            int64         `json:"bytes"`
	SHA256           string        `json:"sha256"`
	SourceKind       string        `json:"source_kind"`
	SourceRepo       string        `json:"source_repo,omitempty"`
	SourcePath       string        `json:"source_path,omitempty"`
	ParentRunRef     string        `json:"parent_run_ref,omitempty"`
	ChainTrail       []string      `json:"chain_trail,omitempty"`
	ChainedRun       *AppRunRecord `json:"chained_run,omitempty"`
}

type surfaceFilesRunRequest struct {
	Action       string `json:"action"`
	Filename     string `json:"filename"`
	Content      string `json:"content"`
	TargetExt    string `json:"target_ext,omitempty"`
	ParentRunRef string `json:"parent_run_ref,omitempty"`
	SourceRepo   string `json:"source_repo,omitempty"`
	SourcePath   string `json:"source_path,omitempty"`
}

func filesFormatLabel(mode int) string {
	switch mode {
	case filesFormatDirect:
		return "Direct text"
	case filesFormatDocparseEdit:
		return "AILANG Parse (round-trip)"
	case filesFormatDocparseExtract:
		return "AILANG Parse (extract)"
	default:
		return "Unsupported"
	}
}

func validateSurfaceFilesPostHeaders(w http.ResponseWriter, r *http.Request, origins []string) bool {
	setSurfaceInputHeaders(w)
	if r.URL.RawQuery != "" {
		writeApprovalRefusal(w, http.StatusBadRequest, "BadRequest", unknownSurfaceKeyMessage)
		return false
	}
	origin, fetch := r.Header.Values("Origin"), r.Header.Values("Sec-Fetch-Site")
	switch {
	case len(r.Header.Values("Authorization")) != 0 || len(r.Header.Values("Cookie")) != 0:
		writeApprovalRefusal(w, http.StatusForbidden, "Forbidden", "files studio endpoint does not accept cookies or authorization headers")
		return false
	case len(origin) != 1 || !allowedApprovalOrigin(r.Header.Get("Origin"), origins):
		writeApprovalRefusal(w, http.StatusForbidden, "CrossOrigin", crossOriginReason(r.Header.Get("Origin")))
		return false
	case len(fetch) > 1 || !sameOriginFetch(r.Header.Get("Sec-Fetch-Site")):
		writeApprovalRefusal(w, http.StatusForbidden, "CrossOrigin", "Sec-Fetch-Site must be same-origin when sent")
		return false
	}
	return true
}

func sanitizeRepoRelativePath(raw string) (string, bool) {
	if raw == "" || len(raw) > 512 || !utf8.ValidString(raw) {
		return "", false
	}
	if strings.HasPrefix(raw, "/") || strings.HasPrefix(raw, "-") || strings.Contains(raw, "\\") {
		return "", false
	}
	for _, r := range raw {
		if r == 0 || r < 0x20 || r == 0x7f {
			return "", false
		}
	}
	for _, seg := range strings.Split(raw, "/") {
		if seg == "" || seg == "." || seg == ".." {
			return "", false
		}
	}
	cleaned := path.Clean(raw)
	if cleaned == "." || cleaned == ".." || strings.HasPrefix(cleaned, "../") || strings.HasPrefix(cleaned, "/") {
		return "", false
	}
	return cleaned, true
}

// chainDocparseParseBytes writes input bytes to an isolated temp directory, runs
// local offline docparse parse, persists a real world/app-run/v1 docparse run,
// and returns the parsed markdown, JSON blocks preview, and persisted run record.
func (d *Daemon) chainDocparseParseBytes(
	ctx context.Context,
	runsRoot, safeInputName string,
	rawBytes []byte,
	parentRunRef string,
	parentTrail []string,
	sourceRepo, sourcePath string,
) (markdown string, blocksJSON string, rec AppRunRecord, mdArtifactName string, err error) {
	nowUnix := d.approveNow()
	started := time.Now()
	runID, idErr := newAppRunID(nowUnix)
	if idErr != nil {
		return "", "", AppRunRecord{}, "", idErr
	}
	createdAt := time.Unix(nowUnix, 0).UTC().Format(time.RFC3339)

	tmpDir, err := os.MkdirTemp("", "world-files-parse-*")
	if err != nil {
		return "", "", AppRunRecord{}, "", err
	}
	defer func() { _ = os.RemoveAll(tmpDir) }()

	inPath := filepath.Join(tmpDir, safeInputName)
	if err := os.WriteFile(inPath, rawBytes, 0o600); err != nil {
		return "", "", AppRunRecord{}, "", err
	}
	inSum := sha256.Sum256(rawBytes)
	inputs := []AppRunArtifact{{
		Name:     safeInputName,
		Bytes:    int64(len(rawBytes)),
		SHA256:   hex.EncodeToString(inSum[:]),
		MimeType: detectArtifactMimeType(safeInputName),
	}}

	outStageDir := filepath.Join(tmpDir, "out")
	if err := os.MkdirAll(outStageDir, 0o700); err != nil {
		return "", "", AppRunRecord{}, "", err
	}

	runCtx, cancel := context.WithTimeout(ctx, docparseRunTimeout)
	defer cancel()
	stdoutBytes, runErr := d.runDocparse(runCtx, tmpDir, []string{safeInputName, "--output-dir", outStageDir})
	durationMS := time.Since(started).Milliseconds()

	runDir := filepath.Join(runsRoot, "docparse", runID)
	outputsDir := filepath.Join(runDir, "outputs")
	if err := os.MkdirAll(outputsDir, 0o700); err != nil {
		return "", "", AppRunRecord{}, "", err
	}

	trail := append([]string(nil), parentTrail...)
	trail = append(trail, "docparse")

	rec = AppRunRecord{
		Schema:       AppRunSchema,
		ID:           runID,
		App:          "docparse",
		Action:       "parse",
		Status:       "ok",
		CreatedAt:    createdAt,
		DurationMS:   durationMS,
		Inputs:       inputs,
		Outputs:      []AppRunArtifact{},
		ParentRunRef: parentRunRef,
		ChainTrail:   trail,
		SourceRepo:   sourceRepo,
		SourcePath:   sourcePath,
	}

	if runErr != nil {
		msg := strings.TrimSpace(runErr.Error())
		if outText := strings.TrimSpace(string(stdoutBytes)); outText != "" && !strings.Contains(msg, outText) {
			msg = msg + ": " + outText
		}
		if len(msg) > maxAppRunErrorBytes {
			msg = msg[:maxAppRunErrorBytes] + "…"
		}
		rec.Status = "error"
		rec.Error = msg
		d.appRunsMu.Lock()
		_ = writeAppRunRecordAtomic(runDir, rec)
		d.appRunsMu.Unlock()
		return "", "", rec, "", errors.New(msg)
	}

	entries, readErr := os.ReadDir(outStageDir)
	if readErr != nil {
		return "", "", AppRunRecord{}, "", readErr
	}
	var names []string
	for _, ent := range entries {
		if ent.IsDir() {
			continue
		}
		safeOut, ok := sanitizeAppInputFilename(ent.Name())
		if !ok {
			continue
		}
		names = append(names, safeOut)
	}
	sort.Slice(names, func(i, j int) bool {
		ei := strings.ToLower(filepath.Ext(names[i]))
		ej := strings.ToLower(filepath.Ext(names[j]))
		if (ei == ".md") != (ej == ".md") {
			return ei == ".md"
		}
		return names[i] < names[j]
	})
	if len(names) == 0 && len(stdoutBytes) > 0 {
		fallbackName := deriveConvertOutputName(safeInputName, ".md")
		if err := os.WriteFile(filepath.Join(outStageDir, fallbackName), stdoutBytes, 0o600); err == nil {
			names = append(names, fallbackName)
		}
	}

	for _, name := range names {
		src := filepath.Join(outStageDir, name)
		dst := filepath.Join(outputsDir, name)
		n, sum, copyErr := copyAndHashFile(src, dst)
		if copyErr != nil {
			continue
		}
		rec.Outputs = append(rec.Outputs, AppRunArtifact{
			Name:        name,
			Bytes:       n,
			SHA256:      sum,
			MimeType:    detectArtifactMimeType(name),
			DownloadURL: appRunBlobURL("docparse", runID, name, true),
		})
		ext := strings.ToLower(filepath.Ext(name))
		if markdown == "" && (ext == ".md" || ext == ".txt" || ext == ".qmd") {
			if raw, err := os.ReadFile(dst); err == nil {
				if FilesContentSizeOk(len(raw)) && utf8.Valid(raw) {
					markdown = string(raw)
				} else {
					markdown = boundedUTF8Preview(raw, maxFilesStudioContentBytes)
				}
				rec.PreviewMarkdown = boundedUTF8Preview(raw, maxAppRunPreviewBytes)
				mdArtifactName = name
			}
		}
		if blocksJSON == "" && ext == ".json" {
			if raw, err := os.ReadFile(dst); err == nil {
				blocksJSON = boundedUTF8Preview(raw, maxAppRunPreviewBytes)
				rec.PreviewJSON = blocksJSON
			}
		}
	}

	if markdown == "" && blocksJSON != "" {
		markdown = blocksJSON
	}
	if mdArtifactName == "" && len(rec.Outputs) > 0 {
		mdArtifactName = rec.Outputs[0].Name
	}

	d.appRunsMu.Lock()
	writeErr := writeAppRunRecordAtomic(runDir, rec)
	d.appRunsMu.Unlock()
	if writeErr != nil {
		return "", "", AppRunRecord{}, "", writeErr
	}
	return markdown, blocksJSON, rec, mdArtifactName, nil
}

// handleSurfaceFilesOpen serves POST /surface/apps/files/open behind approvalRoute.
// It opens a local upload, a followed repository HEAD file, or an existing
// world/app-run/v1 artifact — chaining AILANG Parse (docparse) automatically
// whenever the file format is a rich Office/PDF/CAD/BIM document.
func (d *Daemon) handleSurfaceFilesOpen(w http.ResponseWriter, r *http.Request, origins []string) {
	if !validateSurfaceFilesPostHeaders(w, r, origins) {
		return
	}
	extendSurfaceAppWriteDeadline(w)

	runsRoot := d.appRunsRoot()
	if runsRoot == "" {
		d.approvalInternal(w, r, errors.New("app-runs store path is not configured"))
		return
	}

	media := r.Header.Values("Content-Type")
	if len(media) != 1 {
		writeApprovalRefusal(w, http.StatusUnsupportedMediaType, "UnsupportedMediaType", "use application/json or multipart/form-data")
		return
	}
	mediaType, _, err := mime.ParseMediaType(media[0])
	if err != nil {
		writeApprovalRefusal(w, http.StatusUnsupportedMediaType, "UnsupportedMediaType", "invalid Content-Type header")
		return
	}

	var safeName string
	var rawBytes []byte
	var sourceKind, sourceRepo, sourcePath, parentRunRef string
	var parentTrail []string

	switch mediaType {
	case "multipart/form-data":
		r.Body = http.MaxBytesReader(w, r.Body, maxDocparseUploadBytes)
		if err := r.ParseMultipartForm(maxDocparseUploadBytes); err != nil {
			var tooLarge *http.MaxBytesError
			if errors.As(err, &tooLarge) {
				writeApprovalRefusal(w, http.StatusRequestEntityTooLarge, "TooLarge", "upload exceeds the 25 MiB limit")
				return
			}
			writeApprovalRefusal(w, http.StatusBadRequest, "BadRequest", "invalid multipart/form-data upload")
			return
		}
		defer func() {
			if r.MultipartForm != nil {
				_ = r.MultipartForm.RemoveAll()
			}
		}()

		fileHeaders := r.MultipartForm.File["file"]
		if len(fileHeaders) == 0 {
			writeApprovalRefusal(w, http.StatusBadRequest, "BadRequest", "missing required file upload")
			return
		}
		fh := fileHeaders[0]
		var ok bool
		safeName, ok = sanitizeAppInputFilename(rawFileHeaderFilename(fh))
		if !ok {
			writeApprovalRefusal(w, http.StatusBadRequest, "BadFilename", "invalid filename: use a plain basename without slashes, '..', or leading '.'")
			return
		}
		src, err := fh.Open()
		if err != nil {
			writeApprovalRefusal(w, http.StatusBadRequest, "BadRequest", "unable to open uploaded file")
			return
		}
		rawBytes, err = io.ReadAll(io.LimitReader(src, maxDocparseUploadBytes+1))
		_ = src.Close()
		if err != nil {
			writeApprovalRefusal(w, http.StatusBadRequest, "BadRequest", "unable to read uploaded file")
			return
		}
		if int64(len(rawBytes)) > maxDocparseUploadBytes {
			writeApprovalRefusal(w, http.StatusRequestEntityTooLarge, "TooLarge", "upload exceeds the 25 MiB limit")
			return
		}
		sourceKind = "upload"

	case "application/json":
		r.Body = http.MaxBytesReader(w, r.Body, maxFilesOpenJSONBytes)
		var req surfaceFilesOpenRequest
		dec := json.NewDecoder(r.Body)
		dec.DisallowUnknownFields()
		if err := dec.Decode(&req); err != nil {
			writeApprovalRefusal(w, http.StatusBadRequest, "BadRequest", "invalid JSON request body")
			return
		}
		action := strings.ToLower(strings.TrimSpace(req.Action))
		if action != "open-repo" && action != "open-run" {
			writeApprovalRefusal(w, http.StatusBadRequest, "BadRequest", `action must be "open-repo" or "open-run"`)
			return
		}

		switch action {
		case "open-repo":
			repoID := strings.TrimSpace(req.Repo)
			relPath, ok := sanitizeRepoRelativePath(strings.TrimSpace(req.Path))
			if repoID == "" || !ok {
				writeApprovalRefusal(w, http.StatusBadRequest, "BadRequest", "repo and a valid relative path are required")
				return
			}
			if d.follow == nil || len(d.follow.config.Repos) == 0 {
				writeApprovalRefusal(w, http.StatusNotFound, "NotFound", "no followed repository "+repoID)
				return
			}
			var selected *surfacefollow.Repo
			for i := range d.follow.config.Repos {
				if d.follow.config.Repos[i].ID == repoID {
					selected = &d.follow.config.Repos[i]
					break
				}
			}
			if selected == nil {
				writeApprovalRefusal(w, http.StatusNotFound, "NotFound", "no followed repository "+repoID)
				return
			}
			baseName := path.Base(relPath)
			var baseOK bool
			safeName, baseOK = sanitizeAppInputFilename(baseName)
			if !baseOK {
				writeApprovalRefusal(w, http.StatusBadRequest, "BadFilename", "repository file basename cannot be opened in Document Studio")
				return
			}
			if d.follow.fileReads.Add(1) > 4 {
				d.follow.fileReads.Add(-1)
				writeApprovalRefusal(w, http.StatusServiceUnavailable, "Unavailable", "repository file reader is busy")
				return
			}
			ctx, cancel := context.WithTimeout(r.Context(), surfacefollow.CallTimeout)
			out, gitErr := (surfacefollow.ReadGit{}).Git(ctx, []string{
				"-C", selected.Repo,
				"--no-optional-locks", "--no-pager",
				"--no-replace-objects",
				"cat-file", "blob", "HEAD:" + relPath,
			})
			cancel()
			d.follow.fileReads.Add(-1)
			if gitErr != nil {
				writeApprovalRefusal(w, http.StatusNotFound, "NotFound", "repository file not found at HEAD")
				return
			}
			if int64(len(out)) > maxDocparseUploadBytes {
				writeApprovalRefusal(w, http.StatusRequestEntityTooLarge, "TooLarge", "repository file exceeds 25 MiB limit")
				return
			}
			rawBytes = []byte(out)
			sourceKind = "repo"
			sourceRepo = selected.ID
			sourcePath = relPath

		case "open-run":
			ref := strings.TrimSpace(req.InputRunRef)
			absPath, parentRec, matchedArt, refErr := resolveAppRunArtifact(runsRoot, ref)
			if refErr != nil {
				writeApprovalRefusal(w, http.StatusBadRequest, "BadRequest", refErr.Error())
				return
			}
			data, readErr := os.ReadFile(absPath)
			if readErr != nil {
				d.approvalInternal(w, r, readErr)
				return
			}
			safeName = matchedArt.Name
			rawBytes = data
			sourceKind = "app-run"
			parentRunRef = ref
			sourceRepo = parentRec.SourceRepo
			sourcePath = parentRec.SourcePath
			parentTrail = append([]string(nil), parentRec.ChainTrail...)
			if len(parentTrail) == 0 && parentRec.App != "" {
				parentTrail = append(parentTrail, parentRec.App)
			}
			// Opening a raw docs connector envelope (.json) in Studio hands over a
			// structured Markdown document instead of raw world/connector-output/v1 JSON.
			if strings.EqualFold(parentRec.App, "docs") && strings.EqualFold(filepath.Ext(safeName), ".json") {
				rawSum := sha256.Sum256(rawBytes)
				rawSHA := hex.EncodeToString(rawSum[:])
				mdContent, mdErr := d.formatDocsConnectorMarkdown(r.Context(), rawBytes, parentRec.Action, nil)
				if mdErr != nil {
					writeApprovalRefusal(w, http.StatusBadGateway, "DocsFormatFailed", mdErr.Error())
					return
				}
				mdName := deriveFilesSavedName(safeName, ".md")
				trail := append([]string(nil), parentTrail...)
				writeApprovalJSON(w, http.StatusOK, surfaceFilesOpenResponse{
					Schema:           SurfaceFilesOpenSchema,
					Filename:         mdName,
					Ext:              ".md",
					FormatMode:       filesFormatDirect,
					FormatLabel:      "Gemini Docs (Markdown)",
					Editable:         true,
					DefaultExportExt: ".md",
					Content:          mdContent,
					Bytes:            int64(len(mdContent)),
					SHA256:           rawSHA,
					SourceKind:       sourceKind,
					SourceRepo:       sourceRepo,
					SourcePath:       sourcePath,
					ParentRunRef:     parentRunRef,
					ChainTrail:       trail,
				})
				return
			}
		}

	default:
		writeApprovalRefusal(w, http.StatusUnsupportedMediaType, "UnsupportedMediaType", "use application/json or multipart/form-data")
		return
	}

	ext := strings.ToLower(filepath.Ext(safeName))
	mode := FilesFormatMode(ext)
	if mode == filesFormatUnsupported {
		writeApprovalRefusal(w, http.StatusBadRequest, "UnsupportedFormat",
			fmt.Sprintf("unsupported file format %q — open Markdown, text, code, Office (DOCX/PPTX/XLSX/ODT), PDF, EPUB, HTML, or CAD/BIM files", ext))
		return
	}

	rawSum := sha256.Sum256(rawBytes)
	rawSHA := hex.EncodeToString(rawSum[:])

	if mode == filesFormatDirect {
		if !FilesContentSizeOk(len(rawBytes)) {
			writeApprovalRefusal(w, http.StatusRequestEntityTooLarge, "TooLarge", "text document exceeds 4 MiB editor limit")
			return
		}
		if !utf8.Valid(rawBytes) {
			writeApprovalRefusal(w, http.StatusBadRequest, "InvalidUTF8", "file is not valid UTF-8 text")
			return
		}
		trail := append([]string(nil), parentTrail...)
		writeApprovalJSON(w, http.StatusOK, surfaceFilesOpenResponse{
			Schema:           SurfaceFilesOpenSchema,
			Filename:         safeName,
			Ext:              ext,
			FormatMode:       mode,
			FormatLabel:      filesFormatLabel(mode),
			Editable:         true,
			DefaultExportExt: FilesDefaultExportExt(ext),
			Content:          string(rawBytes),
			Bytes:            int64(len(rawBytes)),
			SHA256:           rawSHA,
			SourceKind:       sourceKind,
			SourceRepo:       sourceRepo,
			SourcePath:       sourcePath,
			ParentRunRef:     parentRunRef,
			ChainTrail:       trail,
		})
		return
	}

	// Rich/binary format: chain through AILANG Parse (docparse) underneath!
	mdContent, blocksJSON, dpRec, mdArtName, parseErr := d.chainDocparseParseBytes(
		r.Context(), runsRoot, safeName, rawBytes, parentRunRef, parentTrail, sourceRepo, sourcePath,
	)
	if parseErr != nil {
		writeApprovalRefusal(w, http.StatusUnprocessableEntity, "ParseFailed", "docparse parse failed: "+parseErr.Error())
		return
	}

	chainedRef := parentRunRef
	if mdArtName != "" {
		chainedRef = formatAppRunRef("docparse", dpRec.ID, mdArtName)
	}
	writeApprovalJSON(w, http.StatusOK, surfaceFilesOpenResponse{
		Schema:           SurfaceFilesOpenSchema,
		Filename:         safeName,
		Ext:              ext,
		FormatMode:       mode,
		FormatLabel:      filesFormatLabel(mode),
		Editable:         true,
		DefaultExportExt: FilesDefaultExportExt(ext),
		Content:          mdContent,
		BlocksJSON:       blocksJSON,
		Bytes:            int64(len(rawBytes)),
		SHA256:           rawSHA,
		SourceKind:       sourceKind,
		SourceRepo:       sourceRepo,
		SourcePath:       sourcePath,
		ParentRunRef:     chainedRef,
		ChainTrail:       dpRec.ChainTrail,
		ChainedRun:       &dpRec,
	})
}

func deriveFilesSavedName(rawFilename, targetExt string) string {
	safe, ok := sanitizeAppInputFilename(strings.TrimSpace(rawFilename))
	if !ok {
		safe = "document" + targetExt
	}
	ext := filepath.Ext(safe)
	stem := safe
	if ext != "" && len(safe) > len(ext) {
		stem = safe[:len(safe)-len(ext)]
	}
	if stem == "" {
		stem = "document"
	}
	return stem + targetExt
}

// handleSurfaceFilesRun serves POST /surface/apps/files/run behind approvalRoute.
// It saves immutable Markdown/text revisions in world/app-run/v1 and — when
// exporting to Office/HTML/Quarto/CAD/BIM formats — chains AILANG Parse
// (docparse --convert) underneath, linking both runs with SHA-256 provenance.
func (d *Daemon) handleSurfaceFilesRun(w http.ResponseWriter, r *http.Request, origins []string) {
	if !validateSurfaceFilesPostHeaders(w, r, origins) {
		return
	}
	extendSurfaceAppWriteDeadline(w)

	runsRoot := d.appRunsRoot()
	if runsRoot == "" {
		d.approvalInternal(w, r, errors.New("app-runs store path is not configured"))
		return
	}

	media := r.Header.Values("Content-Type")
	if len(media) != 1 {
		writeApprovalRefusal(w, http.StatusUnsupportedMediaType, "UnsupportedMediaType", "use application/json or multipart/form-data")
		return
	}
	mediaType, _, err := mime.ParseMediaType(media[0])
	if err != nil {
		writeApprovalRefusal(w, http.StatusUnsupportedMediaType, "UnsupportedMediaType", "invalid Content-Type header")
		return
	}

	var req surfaceFilesRunRequest
	var refFH *multipart.FileHeader
	var safeRefName string

	switch mediaType {
	case "application/json":
		r.Body = http.MaxBytesReader(w, r.Body, maxFilesRunJSONBytes)
		dec := json.NewDecoder(r.Body)
		dec.DisallowUnknownFields()
		if err := dec.Decode(&req); err != nil {
			var tooLarge *http.MaxBytesError
			if errors.As(err, &tooLarge) {
				writeApprovalRefusal(w, http.StatusRequestEntityTooLarge, "TooLarge", "document exceeds 4 MiB limit")
				return
			}
			writeApprovalRefusal(w, http.StatusBadRequest, "BadRequest", "invalid JSON request body")
			return
		}
	case "multipart/form-data":
		r.Body = http.MaxBytesReader(w, r.Body, maxDocparseUploadBytes+maxFilesRunJSONBytes)
		if err := r.ParseMultipartForm(maxDocparseUploadBytes + maxFilesRunJSONBytes); err != nil {
			writeApprovalRefusal(w, http.StatusBadRequest, "BadRequest", "invalid multipart/form-data request")
			return
		}
		defer func() {
			if r.MultipartForm != nil {
				_ = r.MultipartForm.RemoveAll()
			}
		}()
		req.Action = r.FormValue("action")
		req.Filename = r.FormValue("filename")
		req.Content = r.FormValue("content")
		req.TargetExt = r.FormValue("target_ext")
		req.ParentRunRef = r.FormValue("parent_run_ref")
		req.SourceRepo = r.FormValue("source_repo")
		req.SourcePath = r.FormValue("source_path")
		if refs := r.MultipartForm.File["reference_doc"]; len(refs) > 0 {
			refFH = refs[0]
			var refOK bool
			safeRefName, refOK = sanitizeAppInputFilename(rawFileHeaderFilename(refFH))
			if !refOK {
				writeApprovalRefusal(w, http.StatusBadRequest, "BadFilename", "invalid reference_doc filename")
				return
			}
			refExt := strings.ToLower(filepath.Ext(safeRefName))
			if _, allowed := docparseReferenceAllowedExts[refExt]; !allowed {
				writeApprovalRefusal(w, http.StatusBadRequest, "BadRequest", "reference_doc must be a .docx, .pptx, or .odt file")
				return
			}
		}
	default:
		writeApprovalRefusal(w, http.StatusUnsupportedMediaType, "UnsupportedMediaType", "use application/json or multipart/form-data")
		return
	}

	action := strings.ToLower(strings.TrimSpace(req.Action))
	if action == "" {
		action = "save"
	}
	if action != "save" && action != "export" {
		writeApprovalRefusal(w, http.StatusBadRequest, "BadRequest", `action must be "save" or "export"`)
		return
	}
	if !FilesContentSizeOk(len(req.Content)) || !utf8.ValidString(req.Content) {
		writeApprovalRefusal(w, http.StatusBadRequest, "BadRequest", "document content must be valid UTF-8 up to 4 MiB")
		return
	}

	targetExt := strings.ToLower(strings.TrimSpace(req.TargetExt))
	if targetExt == "" {
		targetExt = ".md"
	}
	if !FilesExportTargetOk(targetExt) {
		writeApprovalRefusal(w, http.StatusBadRequest, "BadRequest", "unsupported target_ext")
		return
	}

	parentRef := strings.TrimSpace(req.ParentRunRef)
	var parentTrail []string
	if parentRef != "" {
		_, parentRec, _, refErr := resolveAppRunArtifact(runsRoot, parentRef)
		if refErr != nil {
			writeApprovalRefusal(w, http.StatusBadRequest, "BadRequest", "parent_run_ref: "+refErr.Error())
			return
		}
		parentTrail = append([]string(nil), parentRec.ChainTrail...)
		if len(parentTrail) == 0 && parentRec.App != "" {
			parentTrail = append(parentTrail, parentRec.App)
		}
	}

	nowUnix := d.approveNow()
	started := time.Now()
	filesRunID, err := newAppRunID(nowUnix)
	if err != nil {
		d.approvalInternal(w, r, err)
		return
	}
	createdAt := time.Unix(nowUnix, 0).UTC().Format(time.RFC3339)

	// Decide export routing via live-executed apps/files/app.ail when a pinned AILANG binary
	// is available (falling back to the drift-bound mirror only when no binary is configured).
	needsDocparse := FilesExportNeedsDocparse(targetExt)
	if action == "export" {
		if bin := d.resolveAssistantAilangBin(); bin != "" {
			if planResp, planErr := worldappail.RunInDirs(r.Context(), bin, d.appAILSearchDirs(), worldappail.Request{
				App:    "files",
				Action: "export_plan",
				Params: map[string]any{
					"filename":      req.Filename,
					"export_ext":    targetExt,
					"content_bytes": len(req.Content),
					"chain_depth":   len(parentTrail),
				},
			}); planErr == nil {
				if !planResp.OK {
					writeApprovalRefusal(w, http.StatusBadRequest, "BadRequest", planResp.Error)
					return
				}
				needsDocparse = planResp.Chain != nil && planResp.Chain.NextApp == "docparse"
			}
		}
	}

	// Decide the saved source filename (direct format for save, or .md intermediate before docparse convert).
	sourceExt := targetExt
	if action == "export" && needsDocparse {
		// Keep .json intact for CAD/BIM specs, otherwise author as .md for docparse convert.
		if targetExt == ".dxf" || targetExt == ".ifc" {
			sourceExt = ".json"
		} else {
			sourceExt = ".md"
		}
	}
	sourceName := deriveFilesSavedName(req.Filename, sourceExt)

	filesRunDir := filepath.Join(runsRoot, "files", filesRunID)
	filesOutDir := filepath.Join(filesRunDir, "outputs")
	if err := os.MkdirAll(filesOutDir, 0o700); err != nil {
		d.approvalInternal(w, r, err)
		return
	}

	contentBytes := []byte(req.Content)
	sourcePathOnDisk := filepath.Join(filesOutDir, sourceName)
	if err := os.WriteFile(sourcePathOnDisk, contentBytes, 0o600); err != nil {
		d.approvalInternal(w, r, err)
		return
	}
	srcSum := sha256.Sum256(contentBytes)
	srcSHA := hex.EncodeToString(srcSum[:])

	filesTrail := append(append([]string(nil), parentTrail...), "files")

	rec := AppRunRecord{
		Schema:          AppRunSchema,
		ID:              filesRunID,
		App:             "files",
		Action:          action,
		TargetFormat:    targetExt,
		Status:          "ok",
		CreatedAt:       createdAt,
		Inputs:          []AppRunArtifact{{Name: sourceName, Bytes: int64(len(contentBytes)), SHA256: srcSHA, MimeType: detectArtifactMimeType(sourceName)}},
		Outputs:         []AppRunArtifact{{Name: sourceName, Bytes: int64(len(contentBytes)), SHA256: srcSHA, MimeType: detectArtifactMimeType(sourceName), DownloadURL: appRunBlobURL("files", filesRunID, sourceName, true)}},
		PreviewMarkdown: boundedUTF8Preview(contentBytes, maxAppRunPreviewBytes),
		ParentRunRef:    parentRef,
		ChainTrail:      filesTrail,
		SourceRepo:      strings.TrimSpace(req.SourceRepo),
		SourcePath:      strings.TrimSpace(req.SourcePath),
	}

	// If exporting to an Office/HTML/Quarto/CAD/BIM target, chain into docparse --convert!
	if action == "export" && needsDocparse {
		dpRunID, idErr := newAppRunID(d.approveNow())
		if idErr != nil {
			d.approvalInternal(w, r, idErr)
			return
		}
		tmpDir, tmpErr := os.MkdirTemp("", "world-files-export-*")
		if tmpErr != nil {
			d.approvalInternal(w, r, tmpErr)
			return
		}
		defer func() { _ = os.RemoveAll(tmpDir) }()

		dpInputName := sourceName
		if targetExt == ".dxf" && !strings.HasSuffix(strings.ToLower(dpInputName), ".cad.json") {
			dpInputName = strings.TrimSuffix(dpInputName, filepath.Ext(dpInputName)) + ".cad.json"
		} else if targetExt == ".ifc" && !strings.HasSuffix(strings.ToLower(dpInputName), ".bim.json") {
			dpInputName = strings.TrimSuffix(dpInputName, filepath.Ext(dpInputName)) + ".bim.json"
		}
		if err := os.WriteFile(filepath.Join(tmpDir, dpInputName), contentBytes, 0o600); err != nil {
			d.approvalInternal(w, r, err)
			return
		}

		dpInputs := []AppRunArtifact{{
			Name:     dpInputName,
			Bytes:    int64(len(contentBytes)),
			SHA256:   srcSHA,
			MimeType: detectArtifactMimeType(dpInputName),
		}}

		var refPath string
		if refFH != nil {
			refDir := filepath.Join(tmpDir, "ref")
			if err := os.MkdirAll(refDir, 0o700); err != nil {
				d.approvalInternal(w, r, err)
				return
			}
			refPath = filepath.Join(refDir, safeRefName)
			refBytes, refSHA, refErr := saveUploadedHeader(refPath, refFH, maxDocparseUploadBytes)
			if refErr != nil {
				writeApprovalRefusal(w, http.StatusBadRequest, "BadRequest", "reference_doc: "+refErr.Error())
				return
			}
			dpInputs = append(dpInputs, AppRunArtifact{
				Name:     safeRefName,
				Bytes:    refBytes,
				SHA256:   refSHA,
				MimeType: detectArtifactMimeType(safeRefName),
			})
		}

		outStageDir := filepath.Join(tmpDir, "out")
		if err := os.MkdirAll(outStageDir, 0o700); err != nil {
			d.approvalInternal(w, r, err)
			return
		}
		exportOutName := deriveFilesSavedName(req.Filename, targetExt)
		exportOutPath := filepath.Join(outStageDir, exportOutName)
		cliArgs := []string{dpInputName, "--convert", exportOutPath}
		if refPath != "" {
			cliArgs = append(cliArgs, "--reference-doc", refPath)
		}

		dpStarted := time.Now()
		runCtx, cancel := context.WithTimeout(r.Context(), docparseRunTimeout)
		stdoutBytes, runErr := d.runDocparse(runCtx, tmpDir, cliArgs)
		cancel()
		dpDuration := time.Since(dpStarted).Milliseconds()

		dpRunDir := filepath.Join(runsRoot, "docparse", dpRunID)
		dpOutDir := filepath.Join(dpRunDir, "outputs")
		if err := os.MkdirAll(dpOutDir, 0o700); err != nil {
			d.approvalInternal(w, r, err)
			return
		}

		filesSelfRef := formatAppRunRef("files", filesRunID, sourceName)
		dpTrail := append(append([]string(nil), filesTrail...), "docparse")
		dpRec := AppRunRecord{
			Schema:       AppRunSchema,
			ID:           dpRunID,
			App:          "docparse",
			Action:       "convert",
			TargetFormat: targetExt,
			Status:       "ok",
			CreatedAt:    time.Unix(d.approveNow(), 0).UTC().Format(time.RFC3339),
			DurationMS:   dpDuration,
			Inputs:       dpInputs,
			Outputs:      []AppRunArtifact{},
			ParentRunRef: filesSelfRef,
			ChainTrail:   dpTrail,
			SourceRepo:   rec.SourceRepo,
			SourcePath:   rec.SourcePath,
		}

		if runErr != nil {
			msg := strings.TrimSpace(runErr.Error())
			if outText := strings.TrimSpace(string(stdoutBytes)); outText != "" && !strings.Contains(msg, outText) {
				msg = msg + ": " + outText
			}
			if len(msg) > maxAppRunErrorBytes {
				msg = msg[:maxAppRunErrorBytes] + "…"
			}
			dpRec.Status = "error"
			dpRec.Error = msg
			rec.Status = "error"
			rec.Error = "chained docparse convert failed: " + msg
		} else {
			n, sum, copyErr := copyAndHashFile(exportOutPath, filepath.Join(dpOutDir, exportOutName))
			if copyErr != nil {
				dpRec.Status = "error"
				dpRec.Error = "docparse convert completed without producing " + exportOutName
				rec.Status = "error"
				rec.Error = dpRec.Error
			} else {
				dpArt := AppRunArtifact{
					Name:        exportOutName,
					Bytes:       n,
					SHA256:      sum,
					MimeType:    detectArtifactMimeType(exportOutName),
					DownloadURL: appRunBlobURL("docparse", dpRunID, exportOutName, true),
				}
				dpRec.Outputs = append(dpRec.Outputs, dpArt)
				// Also surface the exported artifact first on the files run record for 1-click download.
				if _, _, mirrorErr := copyAndHashFile(exportOutPath, filepath.Join(filesOutDir, exportOutName)); mirrorErr == nil {
					rec.Outputs = append([]AppRunArtifact{{
						Name:        exportOutName,
						Bytes:       n,
						SHA256:      sum,
						MimeType:    detectArtifactMimeType(exportOutName),
						DownloadURL: appRunBlobURL("files", filesRunID, exportOutName, true),
					}}, rec.Outputs...)
				}
			}
		}

		d.appRunsMu.Lock()
		_ = writeAppRunRecordAtomic(dpRunDir, dpRec)
		d.appRunsMu.Unlock()

		rec.ChainedApp = "docparse"
		rec.ChainedRunID = dpRunID
		rec.ChainTrail = dpTrail
	}

	rec.DurationMS = time.Since(started).Milliseconds()
	d.appRunsMu.Lock()
	writeErr := writeAppRunRecordAtomic(filesRunDir, rec)
	d.appRunsMu.Unlock()
	if writeErr != nil {
		d.approvalInternal(w, r, writeErr)
		return
	}

	writeApprovalJSON(w, http.StatusOK, rec)
}
