package daemon

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"mime"
	"mime/multipart"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/sunholo-data/ailang-world/host/toolprobe"
)

const (
	// AppRunSchema is the persisted record schema for world/app-run/v1 runs.
	AppRunSchema = "world/app-run/v1"
	// SurfaceAppRunsSchema is the response schema for GET /surface/app-runs.json.
	SurfaceAppRunsSchema = "world/surface-app-runs/v1"

	maxDocparseUploadBytes  = 25 << 20 // 25 MiB
	maxAppRunBlobBytes      = 50 << 20 // 50 MiB
	maxAppRunPreviewBytes   = 32 * 1024
	maxAppRunErrorBytes     = 4096
	defaultAppRunsLimit     = 20
	maxAppRunsLimit         = 100
	maxAppRunsOffset        = 100000
	maxAppRunsQueryLen      = 200
	docparseRunTimeout      = 25 * time.Second
	surfaceAppWriteDeadline = 95 * time.Second
)

// extendSurfaceAppWriteDeadline raises the per-request HTTP write deadline
// above the global 30s server WriteTimeout for long-running workbench handlers.
func extendSurfaceAppWriteDeadline(w http.ResponseWriter) {
	if err := http.NewResponseController(w).SetWriteDeadline(time.Now().Add(surfaceAppWriteDeadline)); err != nil && !errors.Is(err, http.ErrNotSupported) {
		_ = err
	}
}

var (
	appRunIDRe   = regexp.MustCompile(`^run-[0-9]+-[a-f0-9]{6}$`)
	appRunNameRe = regexp.MustCompile(`^[a-z0-9][a-z0-9_-]{0,63}$`)

	docparseConvertAllowedExts = map[string]struct{}{
		".md":   {},
		".docx": {},
		".pptx": {},
		".xlsx": {},
		".html": {},
		".odt":  {},
		".odp":  {},
		".ods":  {},
		".qmd":  {},
		".dxf":  {},
		".ifc":  {},
	}

	docparseReferenceAllowedExts = map[string]struct{}{
		".docx": {},
		".pptx": {},
		".odt":  {},
	}
)

// AppRunArtifact describes one input or output file recorded in an AppRunRecord.
type AppRunArtifact struct {
	Name        string `json:"name"`
	Bytes       int64  `json:"bytes"`
	SHA256      string `json:"sha256"`
	MimeType    string `json:"mime_type"`
	DownloadURL string `json:"download_url,omitempty"`
}

// AppRunRecord is the composable world/app-run/v1 metadata stored at
// <worldDir>/app-runs/<app>/<run-id>/run.json.
type AppRunRecord struct {
	Schema          string           `json:"schema"`
	ID              string           `json:"id"`
	App             string           `json:"app"`
	Action          string           `json:"action"`
	TargetFormat    string           `json:"target_format,omitempty"`
	Status          string           `json:"status"`
	Error           string           `json:"error,omitempty"`
	CreatedAt       string           `json:"created_at"`
	DurationMS      int64            `json:"duration_ms"`
	Inputs          []AppRunArtifact `json:"inputs"`
	Outputs         []AppRunArtifact `json:"outputs"`
	PreviewMarkdown string           `json:"preview_markdown,omitempty"`
	PreviewJSON     string           `json:"preview_json,omitempty"`
	ParentRunRef    string           `json:"parent_run_ref,omitempty"`
	ChainedApp      string           `json:"chained_app,omitempty"`
	ChainedRunID    string           `json:"chained_run_id,omitempty"`
	ChainTrail      []string         `json:"chain_trail,omitempty"`
	SourceRepo      string           `json:"source_repo,omitempty"`
	SourcePath      string           `json:"source_path,omitempty"`
}

type surfaceAppRunsResponse struct {
	Schema  string         `json:"schema"`
	Runs    []AppRunRecord `json:"runs"`
	Total   int            `json:"total"`
	Offset  int            `json:"offset"`
	Limit   int            `json:"limit"`
	HasMore bool           `json:"has_more"`
	Apps    []string       `json:"apps,omitempty"`
}

type appRunsQuery struct {
	App    string
	Status string
	Query  string
	Limit  int
	Offset int
}

type appRunsPage struct {
	Runs    []AppRunRecord
	Total   int
	Offset  int
	Limit   int
	HasMore bool
	Apps    []string
}

// appRunIndexEntry holds only lightweight metadata needed to filter, sort, and
// paginate runs without loading large preview_markdown/preview_json payloads
// for records outside the requested page.
type appRunIndexEntry struct {
	ID           string           `json:"id"`
	App          string           `json:"app"`
	Action       string           `json:"action"`
	TargetFormat string           `json:"target_format,omitempty"`
	Status       string           `json:"status"`
	Error        string           `json:"error,omitempty"`
	CreatedAt    string           `json:"created_at"`
	Inputs       []AppRunArtifact `json:"inputs"`
	Outputs      []AppRunArtifact `json:"outputs"`
	SourceRepo   string           `json:"source_repo,omitempty"`
	SourcePath   string           `json:"source_path,omitempty"`
	dirApp       string
	recPath      string
}

func (d *Daemon) appRunsRoot() string {
	if strings.TrimSpace(d.cfg.DBPath) == "" {
		return ""
	}
	return filepath.Join(filepath.Dir(filepath.Clean(d.cfg.DBPath)), "app-runs")
}

func docparseFallbackDirs() []string {
	dirs := []string{"/opt/homebrew/bin", "/usr/local/bin"}
	if home, err := os.UserHomeDir(); err == nil && home != "" {
		dirs = append([]string{
			filepath.Join(home, ".local", "bin"),
		}, dirs...)
		dirs = append(dirs, filepath.Join(home, "go", "bin"))
		pinnedRoot := filepath.Join(home, ".pinned-ailang")
		if entries, err := os.ReadDir(pinnedRoot); err == nil {
			for i := len(entries) - 1; i >= 0; i-- {
				if entries[i].IsDir() {
					dirs = append(dirs, filepath.Join(pinnedRoot, entries[i].Name()))
				}
			}
		}
	}
	return dirs
}

func resolveDocparseBinary(explicitBin, pathEnv string, fallbackDirs []string) (string, error) {
	if trimmed := strings.TrimSpace(explicitBin); trimmed != "" {
		if info, err := os.Stat(trimmed); err == nil && !info.IsDir() && info.Mode()&0o111 != 0 {
			return trimmed, nil
		}
		return "", fmt.Errorf("configured docparse binary %q is not executable", trimmed)
	}
	candidates := make([]string, 0, len(fallbackDirs)+6)
	for _, dir := range filepath.SplitList(pathEnv) {
		if dir != "" {
			candidates = append(candidates, dir)
		}
	}
	candidates = append(candidates, fallbackDirs...)
	for _, dir := range candidates {
		full := filepath.Join(dir, "docparse")
		if info, err := os.Stat(full); err == nil && !info.IsDir() && info.Mode()&0o111 != 0 {
			return full, nil
		}
	}
	return "", errors.New("docparse binary not found on PATH or standard install directories")
}

func (d *Daemon) runDocparse(ctx context.Context, workdir string, args []string) ([]byte, error) {
	if d.docparseRunner != nil {
		return d.docparseRunner(ctx, workdir, args)
	}
	fallback := docparseFallbackDirs()
	bin, err := resolveDocparseBinary(d.docparseBin, os.Getenv("PATH"), fallback)
	if err != nil {
		return nil, err
	}
	env := enrichedGHEnv(os.Environ(), fallback)
	stdout, stderr, err := toolprobe.OutputEnvBounded(ctx, bin, workdir, env, 8<<20, 64<<10, args...)
	if err != nil {
		detail := strings.TrimSpace(string(stderr))
		if detail == "" {
			detail = strings.TrimSpace(string(stdout))
		}
		if detail != "" {
			return stdout, fmt.Errorf("%s: %s", err.Error(), detail)
		}
	}
	return stdout, err
}

func rawFileHeaderFilename(fh *multipart.FileHeader) string {
	if fh == nil {
		return ""
	}
	if cd := fh.Header.Get("Content-Disposition"); cd != "" {
		if _, params, err := mime.ParseMediaType(cd); err == nil {
			if raw, ok := params["filename"]; ok {
				return raw
			}
		}
	}
	return fh.Filename
}

func detectArtifactMimeType(name string) string {
	ext := strings.ToLower(filepath.Ext(name))
	switch ext {
	case ".md", ".qmd":
		return "text/markdown; charset=utf-8"
	case ".txt", ".csv", ".tsv":
		return "text/plain; charset=utf-8"
	case ".json":
		return "application/json; charset=utf-8"
	case ".html", ".htm":
		return "text/html; charset=utf-8"
	case ".pdf":
		return "application/pdf"
	case ".docx":
		return "application/vnd.openxmlformats-officedocument.wordprocessingml.document"
	case ".pptx":
		return "application/vnd.openxmlformats-officedocument.presentationml.presentation"
	case ".xlsx":
		return "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet"
	case ".odt":
		return "application/vnd.oasis.opendocument.text"
	case ".odp":
		return "application/vnd.oasis.opendocument.presentation"
	case ".ods":
		return "application/vnd.oasis.opendocument.spreadsheet"
	case ".dxf":
		return "application/dxf"
	case ".ifc":
		return "application/x-step"
	case ".xml":
		return "application/xml; charset=utf-8"
	}
	if m := mime.TypeByExtension(ext); m != "" {
		return m
	}
	return "application/octet-stream"
}

func appRunBlobURL(app, runID, fileName string, download bool) string {
	q := url.Values{}
	q.Set("app", app)
	q.Set("run", runID)
	q.Set("file", fileName)
	if download {
		q.Set("download", "1")
	}
	return "/surface/app-runs/blob?" + q.Encode()
}

func formatAppRunRef(app, runID, fileName string) string {
	return "app-run:" + app + "/" + runID + "/" + fileName
}

func parseAppRunRef(ref string) (app, runID, fileName string, ok bool) {
	ref = strings.TrimSpace(ref)
	if !AppRunRefShapeOk(ref) {
		return "", "", "", false
	}
	body := strings.TrimPrefix(ref, "app-run:")
	parts := strings.Split(body, "/")
	if len(parts) != 3 {
		return "", "", "", false
	}
	app, runID, rawFile := parts[0], parts[1], parts[2]
	if !appRunNameRe.MatchString(app) || !appRunIDRe.MatchString(runID) {
		return "", "", "", false
	}
	safeFile, validFile := sanitizeAppInputFilename(rawFile)
	if !validFile {
		return "", "", "", false
	}
	return app, runID, safeFile, true
}

func resolveAppRunArtifact(runsRoot, ref string) (string, AppRunRecord, AppRunArtifact, error) {
	app, runID, safeFile, ok := parseAppRunRef(ref)
	if !ok {
		return "", AppRunRecord{}, AppRunArtifact{}, errors.New("invalid app-run reference (want app-run:<app>/<run-id>/<file>)")
	}
	runDir := filepath.Join(runsRoot, app, runID)
	outputsRoot := filepath.Join(runDir, "outputs")
	targetPath := filepath.Join(outputsRoot, safeFile)
	rel, relErr := filepath.Rel(outputsRoot, targetPath)
	if relErr != nil || !filepath.IsLocal(rel) || strings.HasPrefix(rel, "..") {
		return "", AppRunRecord{}, AppRunArtifact{}, errors.New("invalid app-run artifact path")
	}
	info, err := os.Lstat(targetPath)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return "", AppRunRecord{}, AppRunArtifact{}, errors.New("referenced app-run artifact not found")
		}
		return "", AppRunRecord{}, AppRunArtifact{}, err
	}
	if !info.Mode().IsRegular() {
		return "", AppRunRecord{}, AppRunArtifact{}, errors.New("referenced app-run artifact must be a regular file")
	}
	if info.Size() > maxDocparseUploadBytes {
		return "", AppRunRecord{}, AppRunArtifact{}, errors.New("referenced app-run artifact exceeds 25 MiB limit")
	}

	var rec AppRunRecord
	recPath := filepath.Join(runDir, "run.json")
	if raw, err := os.ReadFile(recPath); err == nil {
		_ = json.Unmarshal(raw, &rec)
	}
	if !AppRunChainDepthOk(len(rec.ChainTrail) + 1) {
		return "", AppRunRecord{}, AppRunArtifact{}, errors.New("app-run chain depth limit exceeded")
	}

	var matched AppRunArtifact
	for _, out := range rec.Outputs {
		if out.Name == safeFile {
			matched = out
			break
		}
	}
	if matched.SHA256 != "" {
		rawBytes, err := os.ReadFile(targetPath)
		if err != nil {
			return "", AppRunRecord{}, AppRunArtifact{}, err
		}
		sum := sha256.Sum256(rawBytes)
		if !strings.EqualFold(hex.EncodeToString(sum[:]), matched.SHA256) {
			return "", AppRunRecord{}, AppRunArtifact{}, errors.New("referenced app-run artifact failed SHA-256 verification")
		}
	}
	if matched.Name == "" {
		matched = AppRunArtifact{
			Name:        safeFile,
			Bytes:       info.Size(),
			MimeType:    detectArtifactMimeType(safeFile),
			DownloadURL: appRunBlobURL(app, runID, safeFile, true),
		}
	}
	return targetPath, rec, matched, nil
}

func newAppRunID(nowUnix int64) (string, error) {
	var randBuf [3]byte
	if _, err := rand.Read(randBuf[:]); err != nil {
		return "", err
	}
	return fmt.Sprintf("run-%d-%s", nowUnix, hex.EncodeToString(randBuf[:])), nil
}

func boundedUTF8Preview(data []byte, limit int) string {
	if len(data) == 0 {
		return ""
	}
	truncated := false
	if len(data) > limit {
		data = data[:limit]
		for len(data) > 0 && !utf8.Valid(data) {
			data = data[:len(data)-1]
		}
		truncated = true
	}
	if !utf8.Valid(data) {
		return ""
	}
	s := string(data)
	if truncated {
		return s + "\n… [truncated]"
	}
	return s
}

func deriveConvertOutputName(inputName, targetExt string) string {
	lower := strings.ToLower(inputName)
	stem := inputName
	switch {
	case strings.HasSuffix(lower, ".cad.json") && len(inputName) > len(".cad.json"):
		stem = inputName[:len(inputName)-len(".cad.json")]
	case strings.HasSuffix(lower, ".bim.json") && len(inputName) > len(".bim.json"):
		stem = inputName[:len(inputName)-len(".bim.json")]
	default:
		ext := filepath.Ext(inputName)
		if ext != "" && len(inputName) > len(ext) {
			stem = inputName[:len(inputName)-len(ext)]
		}
	}
	if stem == "" {
		stem = "output"
	}
	candidate := stem + targetExt
	if strings.EqualFold(candidate, inputName) {
		candidate = stem + "-converted" + targetExt
	}
	return candidate
}

func saveUploadedHeader(dstPath string, fh *multipart.FileHeader, maxBytes int64) (int64, string, error) {
	src, err := fh.Open()
	if err != nil {
		return 0, "", err
	}
	defer func() { _ = src.Close() }()

	f, err := os.OpenFile(dstPath, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0o600)
	if err != nil {
		return 0, "", err
	}
	hasher := sha256.New()
	n, copyErr := io.Copy(io.MultiWriter(f, hasher), io.LimitReader(src, maxBytes+1))
	closeErr := f.Close()
	if copyErr != nil {
		return 0, "", copyErr
	}
	if closeErr != nil {
		return 0, "", closeErr
	}
	if n > maxBytes {
		_ = os.Remove(dstPath)
		return 0, "", errors.New("uploaded file exceeds 25 MiB limit")
	}
	return n, hex.EncodeToString(hasher.Sum(nil)), nil
}

func copyAndHashFile(srcPath, dstPath string) (int64, string, error) {
	info, err := os.Lstat(srcPath)
	if err != nil {
		return 0, "", err
	}
	if !info.Mode().IsRegular() {
		return 0, "", errors.New("output entry is not a regular file")
	}
	src, err := os.Open(srcPath)
	if err != nil {
		return 0, "", err
	}
	defer func() { _ = src.Close() }()

	dst, err := os.OpenFile(dstPath, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0o600)
	if err != nil {
		return 0, "", err
	}
	hasher := sha256.New()
	n, copyErr := io.Copy(io.MultiWriter(dst, hasher), io.LimitReader(src, maxAppRunBlobBytes+1))
	closeErr := dst.Close()
	if copyErr != nil {
		_ = os.Remove(dstPath)
		return 0, "", copyErr
	}
	if closeErr != nil {
		_ = os.Remove(dstPath)
		return 0, "", closeErr
	}
	if n > maxAppRunBlobBytes {
		_ = os.Remove(dstPath)
		return 0, "", errors.New("output file exceeds maximum artifact size")
	}
	return n, hex.EncodeToString(hasher.Sum(nil)), nil
}

func writeAppRunRecordAtomic(runDir string, rec AppRunRecord) error {
	if err := os.MkdirAll(runDir, 0o700); err != nil {
		return err
	}
	raw, err := json.MarshalIndent(rec, "", "  ")
	if err != nil {
		return err
	}
	raw = append(raw, '\n')
	tmp, err := os.CreateTemp(runDir, ".run-*.json.tmp")
	if err != nil {
		return err
	}
	tmpPath := tmp.Name()
	cleanup := func() { _ = os.Remove(tmpPath) }
	if err := tmp.Chmod(0o600); err != nil {
		_ = tmp.Close()
		cleanup()
		return err
	}
	if _, err := tmp.Write(raw); err != nil {
		_ = tmp.Close()
		cleanup()
		return err
	}
	if err := tmp.Sync(); err != nil {
		_ = tmp.Close()
		cleanup()
		return err
	}
	if err := tmp.Close(); err != nil {
		cleanup()
		return err
	}
	return os.Rename(tmpPath, filepath.Join(runDir, "run.json"))
}

// handleSurfaceDocparseRun serves POST /surface/apps/docparse/run behind approvalRoute.
func (d *Daemon) handleSurfaceDocparseRun(w http.ResponseWriter, r *http.Request, origins []string) {
	setSurfaceInputHeaders(w)
	if r.URL.RawQuery != "" {
		writeApprovalRefusal(w, http.StatusBadRequest, "BadRequest", unknownSurfaceKeyMessage)
		return
	}
	origin, fetch, media := r.Header.Values("Origin"), r.Header.Values("Sec-Fetch-Site"), r.Header.Values("Content-Type")
	switch {
	case len(r.Header.Values("Authorization")) != 0 || len(r.Header.Values("Cookie")) != 0:
		writeApprovalRefusal(w, http.StatusForbidden, "Forbidden", "docparse run does not accept cookies or authorization headers")
		return
	case len(origin) != 1 || !allowedApprovalOrigin(r.Header.Get("Origin"), origins):
		writeApprovalRefusal(w, http.StatusForbidden, "CrossOrigin", crossOriginReason(r.Header.Get("Origin")))
		return
	case len(fetch) > 1 || !sameOriginFetch(r.Header.Get("Sec-Fetch-Site")):
		writeApprovalRefusal(w, http.StatusForbidden, "CrossOrigin", "Sec-Fetch-Site must be same-origin when sent")
		return
	}
	if len(media) != 1 {
		writeApprovalRefusal(w, http.StatusUnsupportedMediaType, "UnsupportedMediaType", "use multipart/form-data")
		return
	}
	mediaType, _, err := mime.ParseMediaType(media[0])
	if err != nil || mediaType != "multipart/form-data" {
		writeApprovalRefusal(w, http.StatusUnsupportedMediaType, "UnsupportedMediaType", "use multipart/form-data")
		return
	}
	extendSurfaceAppWriteDeadline(w)

	runsRoot := d.appRunsRoot()
	if runsRoot == "" {
		d.approvalInternal(w, r, errors.New("app-runs store path is not configured"))
		return
	}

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
	inputRunRef := strings.TrimSpace(r.FormValue("input_run_ref"))
	var mainFH *multipart.FileHeader
	var chainedSrcPath string
	var parentChainTrail []string
	var safeInputName string
	if len(fileHeaders) > 0 {
		mainFH = fileHeaders[0]
		var ok bool
		safeInputName, ok = sanitizeAppInputFilename(rawFileHeaderFilename(mainFH))
		if !ok {
			writeApprovalRefusal(w, http.StatusBadRequest, "BadFilename", "invalid filename: use a plain basename without slashes, '..', or leading '.'")
			return
		}
	} else if inputRunRef != "" {
		srcPath, parentRec, matchedArt, refErr := resolveAppRunArtifact(runsRoot, inputRunRef)
		if refErr != nil {
			writeApprovalRefusal(w, http.StatusBadRequest, "BadRequest", refErr.Error())
			return
		}
		chainedSrcPath = srcPath
		safeInputName = matchedArt.Name
		parentChainTrail = append([]string(nil), parentRec.ChainTrail...)
		if len(parentChainTrail) == 0 && parentRec.App != "" {
			parentChainTrail = append(parentChainTrail, parentRec.App)
		}
	} else {
		writeApprovalRefusal(w, http.StatusBadRequest, "BadRequest", "missing required file upload or input_run_ref")
		return
	}

	action := strings.ToLower(strings.TrimSpace(r.FormValue("action")))
	if action == "" {
		action = "parse"
	}
	if action != "parse" && action != "convert" {
		writeApprovalRefusal(w, http.StatusBadRequest, "BadRequest", "action must be \"parse\" or \"convert\"")
		return
	}

	var targetExt string
	var refFH *multipart.FileHeader
	var safeRefName string
	if action == "convert" {
		targetExt = strings.ToLower(strings.TrimSpace(r.FormValue("target_ext")))
		if _, allowed := docparseConvertAllowedExts[targetExt]; !allowed {
			writeApprovalRefusal(w, http.StatusBadRequest, "BadRequest", "unsupported target_ext: allowed values are .md, .docx, .pptx, .xlsx, .html, .odt, .odp, .ods, .qmd, .dxf, .ifc")
			return
		}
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
	}

	var randBuf [3]byte
	if _, err := rand.Read(randBuf[:]); err != nil {
		d.approvalInternal(w, r, err)
		return
	}
	nowUnix := d.approveNow()
	started := time.Now()
	runID := fmt.Sprintf("run-%d-%s", nowUnix, hex.EncodeToString(randBuf[:]))
	createdAt := time.Unix(nowUnix, 0).UTC().Format(time.RFC3339)

	tmpDir, err := os.MkdirTemp("", "world-docparse-run-*")
	if err != nil {
		d.approvalInternal(w, r, err)
		return
	}
	defer func() { _ = os.RemoveAll(tmpDir) }()

	inputPath := filepath.Join(tmpDir, safeInputName)
	var inBytes int64
	var inSHA string
	if mainFH != nil {
		inBytes, inSHA, err = saveUploadedHeader(inputPath, mainFH, maxDocparseUploadBytes)
	} else {
		inBytes, inSHA, err = copyAndHashFile(chainedSrcPath, inputPath)
	}
	if err != nil {
		writeApprovalRefusal(w, http.StatusBadRequest, "BadRequest", err.Error())
		return
	}
	inputs := []AppRunArtifact{{
		Name:     safeInputName,
		Bytes:    inBytes,
		SHA256:   inSHA,
		MimeType: detectArtifactMimeType(safeInputName),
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
		inputs = append(inputs, AppRunArtifact{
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

	var cliArgs []string
	var convertOutPath string
	if action == "parse" {
		cliArgs = []string{safeInputName, "--output-dir", outStageDir}
	} else {
		convertOutName := deriveConvertOutputName(safeInputName, targetExt)
		convertOutPath = filepath.Join(outStageDir, convertOutName)
		cliArgs = []string{safeInputName, "--convert", convertOutPath}
		if refPath != "" {
			cliArgs = append(cliArgs, "--reference-doc", refPath)
		}
	}

	runCtx, cancel := context.WithTimeout(r.Context(), docparseRunTimeout)
	defer cancel()
	stdoutBytes, runErr := d.runDocparse(runCtx, tmpDir, cliArgs)
	durationMS := time.Since(started).Milliseconds()

	runDir := filepath.Join(runsRoot, "docparse", runID)
	outputsDir := filepath.Join(runDir, "outputs")
	if err := os.MkdirAll(outputsDir, 0o700); err != nil {
		d.approvalInternal(w, r, err)
		return
	}

	var chainTrail []string
	if inputRunRef != "" {
		chainTrail = append(append([]string(nil), parentChainTrail...), "docparse")
	}

	rec := AppRunRecord{
		Schema:       AppRunSchema,
		ID:           runID,
		App:          "docparse",
		Action:       action,
		TargetFormat: targetExt,
		Status:       "ok",
		CreatedAt:    createdAt,
		DurationMS:   durationMS,
		Inputs:       inputs,
		Outputs:      []AppRunArtifact{},
		ParentRunRef: inputRunRef,
		ChainTrail:   chainTrail,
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
	} else {
		entries, readErr := os.ReadDir(outStageDir)
		if readErr != nil {
			d.approvalInternal(w, r, readErr)
			return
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
		sort.Strings(names)

		// If parse wrote to stdout instead of outStageDir, capture it as markdown.
		if action == "parse" && len(names) == 0 && len(stdoutBytes) > 0 {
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
			if rec.PreviewMarkdown == "" && (ext == ".md" || ext == ".txt" || ext == ".qmd") {
				if raw, err := os.ReadFile(dst); err == nil {
					rec.PreviewMarkdown = boundedUTF8Preview(raw, maxAppRunPreviewBytes)
				}
			}
			if rec.PreviewJSON == "" && ext == ".json" {
				if raw, err := os.ReadFile(dst); err == nil {
					rec.PreviewJSON = boundedUTF8Preview(raw, maxAppRunPreviewBytes)
				}
			}
		}

		if action == "convert" && len(rec.Outputs) == 0 && convertOutPath != "" {
			rec.Status = "error"
			rec.Error = "docparse convert completed without producing an output file"
		}
	}

	d.appRunsMu.Lock()
	writeErr := writeAppRunRecordAtomic(runDir, rec)
	d.appRunsMu.Unlock()
	if writeErr != nil {
		d.approvalInternal(w, r, writeErr)
		return
	}

	writeApprovalJSON(w, http.StatusOK, rec)
}

// handleSurfaceAppRuns serves GET /surface/app-runs.json behind approvalRoute.
func (d *Daemon) handleSurfaceAppRuns(w http.ResponseWriter, r *http.Request, _ []string) {
	setSurfaceInputHeaders(w)
	if len(r.Header.Values("Authorization")) != 0 || len(r.Header.Values("Cookie")) != 0 {
		writeApprovalRefusal(w, http.StatusForbidden, "Forbidden", "app-runs endpoint does not accept cookies or authorization headers")
		return
	}

	reqQuery := appRunsQuery{
		Limit: defaultAppRunsLimit,
	}
	if r.URL.RawQuery != "" {
		q, err := url.ParseQuery(r.URL.RawQuery)
		if err != nil {
			writeApprovalRefusal(w, http.StatusBadRequest, "BadRequest", unknownSurfaceKeyMessage)
			return
		}
		for k, vals := range q {
			if (k != "app" && k != "status" && k != "q" && k != "limit" && k != "offset") || len(vals) > 1 {
				writeApprovalRefusal(w, http.StatusBadRequest, "BadRequest", unknownSurfaceKeyMessage)
				return
			}
		}
		if rawApp := strings.TrimSpace(q.Get("app")); rawApp != "" {
			if !appRunNameRe.MatchString(rawApp) {
				writeApprovalRefusal(w, http.StatusBadRequest, "BadRequest", "invalid app parameter")
				return
			}
			reqQuery.App = rawApp
		}
		if rawStatus := strings.ToLower(strings.TrimSpace(q.Get("status"))); rawStatus != "" && rawStatus != "all" {
			if rawStatus != "ok" && rawStatus != "error" {
				writeApprovalRefusal(w, http.StatusBadRequest, "BadRequest", "status must be ok or error")
				return
			}
			reqQuery.Status = rawStatus
		}
		if rawQ := strings.TrimSpace(q.Get("q")); rawQ != "" {
			if utf8.RuneCountInString(rawQ) > maxAppRunsQueryLen {
				writeApprovalRefusal(w, http.StatusBadRequest, "BadRequest", fmt.Sprintf("q must be at most %d characters", maxAppRunsQueryLen))
				return
			}
			reqQuery.Query = rawQ
		}
		if rawLimit := strings.TrimSpace(q.Get("limit")); rawLimit != "" {
			parsed, err := strconv.Atoi(rawLimit)
			if err != nil || parsed < 1 || parsed > maxAppRunsLimit {
				writeApprovalRefusal(w, http.StatusBadRequest, "BadRequest", fmt.Sprintf("limit must be between 1 and %d", maxAppRunsLimit))
				return
			}
			reqQuery.Limit = parsed
		}
		if rawOffset := strings.TrimSpace(q.Get("offset")); rawOffset != "" {
			parsed, err := strconv.Atoi(rawOffset)
			if err != nil || parsed < 0 || parsed > maxAppRunsOffset {
				writeApprovalRefusal(w, http.StatusBadRequest, "BadRequest", fmt.Sprintf("offset must be between 0 and %d", maxAppRunsOffset))
				return
			}
			reqQuery.Offset = parsed
		}
	}

	runsRoot := d.appRunsRoot()
	if runsRoot == "" {
		d.approvalInternal(w, r, errors.New("app-runs store path is not configured"))
		return
	}

	d.appRunsMu.Lock()
	page, err := queryAppRunsLocked(runsRoot, reqQuery)
	d.appRunsMu.Unlock()
	if err != nil {
		d.approvalInternal(w, r, err)
		return
	}
	if page.Runs == nil {
		page.Runs = []AppRunRecord{}
	}

	writeApprovalJSON(w, http.StatusOK, surfaceAppRunsResponse{
		Schema:  SurfaceAppRunsSchema,
		Runs:    page.Runs,
		Total:   page.Total,
		Offset:  page.Offset,
		Limit:   page.Limit,
		HasMore: page.HasMore,
		Apps:    page.Apps,
	})
}

func appRunMatchesStatus(recStatus, wantStatus string) bool {
	switch wantStatus {
	case "", "all":
		return true
	case "ok":
		return recStatus == "ok"
	case "error":
		return recStatus != "ok"
	default:
		return false
	}
}

func appRunMatchesQuery(e appRunIndexEntry, qLower string) bool {
	if qLower == "" {
		return true
	}
	contains := func(s string) bool {
		return s != "" && strings.Contains(strings.ToLower(s), qLower)
	}
	if contains(e.ID) || contains(e.App) || contains(e.dirApp) || contains(e.Action) ||
		contains(e.TargetFormat) || contains(e.Status) || contains(e.Error) ||
		contains(e.SourceRepo) || contains(e.SourcePath) {
		return true
	}
	for _, in := range e.Inputs {
		if contains(in.Name) {
			return true
		}
	}
	for _, out := range e.Outputs {
		if contains(out.Name) {
			return true
		}
	}
	return false
}

func queryAppRunsLocked(runsRoot string, q appRunsQuery) (appRunsPage, error) {
	limit := q.Limit
	if limit <= 0 {
		limit = defaultAppRunsLimit
	}
	offset := q.Offset
	if offset < 0 {
		offset = 0
	}

	rootEntries, err := os.ReadDir(runsRoot)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return appRunsPage{
				Runs:   []AppRunRecord{},
				Offset: offset,
				Limit:  limit,
			}, nil
		}
		return appRunsPage{}, err
	}

	var allAppDirs []string
	for _, ent := range rootEntries {
		if ent.IsDir() && appRunNameRe.MatchString(ent.Name()) {
			allAppDirs = append(allAppDirs, ent.Name())
		}
	}
	sort.Strings(allAppDirs)

	var availableApps []string
	var scanApps []string
	entriesByApp := make(map[string][]os.DirEntry, len(allAppDirs))
	for _, app := range allAppDirs {
		appPath := filepath.Join(runsRoot, app)
		entries, readErr := os.ReadDir(appPath)
		if readErr != nil {
			if errors.Is(readErr, os.ErrNotExist) {
				continue
			}
			return appRunsPage{}, readErr
		}
		hasRunDir := false
		for _, ent := range entries {
			if ent.IsDir() && appRunIDRe.MatchString(ent.Name()) {
				hasRunDir = true
				break
			}
		}
		if !hasRunDir {
			continue
		}
		availableApps = append(availableApps, app)
		if q.App == "" || q.App == app {
			scanApps = append(scanApps, app)
			entriesByApp[app] = entries
		}
	}

	qLower := strings.ToLower(strings.TrimSpace(q.Query))
	var matched []appRunIndexEntry
	for _, app := range scanApps {
		appPath := filepath.Join(runsRoot, app)
		for _, ent := range entriesByApp[app] {
			if !ent.IsDir() || !appRunIDRe.MatchString(ent.Name()) {
				continue
			}
			recPath := filepath.Join(appPath, ent.Name(), "run.json")
			info, statErr := os.Lstat(recPath)
			if statErr != nil || !info.Mode().IsRegular() {
				continue
			}
			raw, fileErr := os.ReadFile(recPath)
			if fileErr != nil {
				continue
			}
			var idx appRunIndexEntry
			if unmarshalErr := json.Unmarshal(raw, &idx); unmarshalErr != nil {
				continue
			}
			if idx.ID == "" {
				continue
			}
			idx.dirApp = app
			idx.recPath = recPath
			if !appRunMatchesStatus(idx.Status, q.Status) {
				continue
			}
			if !appRunMatchesQuery(idx, qLower) {
				continue
			}
			matched = append(matched, idx)
		}
	}

	sort.Slice(matched, func(i, j int) bool {
		if matched[i].CreatedAt != matched[j].CreatedAt {
			return matched[i].CreatedAt > matched[j].CreatedAt
		}
		return matched[i].ID > matched[j].ID
	})

	total := len(matched)
	start := offset
	if start > total {
		start = total
	}
	end := start + limit
	if end > total {
		end = total
	}
	hasMore := end < total

	pageRuns := make([]AppRunRecord, 0, end-start)
	for _, entry := range matched[start:end] {
		raw, fileErr := os.ReadFile(entry.recPath)
		if fileErr != nil {
			continue
		}
		var rec AppRunRecord
		if unmarshalErr := json.Unmarshal(raw, &rec); unmarshalErr != nil {
			continue
		}
		if rec.ID == "" {
			continue
		}
		pageRuns = append(pageRuns, rec)
	}

	return appRunsPage{
		Runs:    pageRuns,
		Total:   total,
		Offset:  offset,
		Limit:   limit,
		HasMore: hasMore,
		Apps:    availableApps,
	}, nil
}

func listAppRunsLocked(runsRoot, appFilter string, limit int) ([]AppRunRecord, error) {
	page, err := queryAppRunsLocked(runsRoot, appRunsQuery{
		App:   appFilter,
		Limit: limit,
	})
	if err != nil {
		return nil, err
	}
	return page.Runs, nil
}

// handleSurfaceAppRunsBlob serves GET /surface/app-runs/blob behind approvalRoute.
func (d *Daemon) handleSurfaceAppRunsBlob(w http.ResponseWriter, r *http.Request, _ []string) {
	setSurfaceInputHeaders(w)
	w.Header().Set("X-Content-Type-Options", "nosniff")
	w.Header().Set("Cache-Control", "no-store")
	// Browser <a download> navigations always attach host-scoped cookies across
	// ports (e.g. sibling apps on the same Tailscale hostname), so ignore Cookie
	// headers on read-only blob downloads (matching handleSurfaceBlob) while still
	// refusing Authorization headers.
	if len(r.Header.Values("Authorization")) != 0 {
		writeApprovalRefusal(w, http.StatusForbidden, "Forbidden", "app-runs blob does not accept authorization headers")
		return
	}

	q, err := url.ParseQuery(r.URL.RawQuery)
	if err != nil {
		writeApprovalRefusal(w, http.StatusBadRequest, "BadRequest", unknownSurfaceKeyMessage)
		return
	}
	for k, vals := range q {
		if (k != "app" && k != "run" && k != "file" && k != "download") || len(vals) > 1 {
			writeApprovalRefusal(w, http.StatusBadRequest, "BadRequest", unknownSurfaceKeyMessage)
			return
		}
	}

	app := q.Get("app")
	runID := q.Get("run")
	fileName := q.Get("file")
	download := q.Get("download")

	if !appRunNameRe.MatchString(app) {
		writeApprovalRefusal(w, http.StatusBadRequest, "BadRequest", "invalid app parameter")
		return
	}
	if !appRunIDRe.MatchString(runID) {
		writeApprovalRefusal(w, http.StatusBadRequest, "BadRequest", "invalid run parameter")
		return
	}
	safeFile, ok := sanitizeAppInputFilename(fileName)
	if !ok {
		writeApprovalRefusal(w, http.StatusBadRequest, "BadFilename", "invalid file parameter")
		return
	}
	if download != "" && download != "0" && download != "1" {
		writeApprovalRefusal(w, http.StatusBadRequest, "BadRequest", "download must be 0 or 1")
		return
	}

	runsRoot := d.appRunsRoot()
	if runsRoot == "" {
		d.approvalInternal(w, r, errors.New("app-runs store path is not configured"))
		return
	}

	outputsRoot := filepath.Join(runsRoot, app, runID, "outputs")
	targetPath := filepath.Join(outputsRoot, safeFile)
	rel, relErr := filepath.Rel(outputsRoot, targetPath)
	if relErr != nil || !filepath.IsLocal(rel) || strings.HasPrefix(rel, "..") {
		writeApprovalRefusal(w, http.StatusBadRequest, "BadFilename", "invalid file path")
		return
	}

	info, err := os.Lstat(targetPath)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			writeApprovalRefusal(w, http.StatusNotFound, "NotFound", "artifact not found")
			return
		}
		d.approvalInternal(w, r, err)
		return
	}
	if !info.Mode().IsRegular() {
		writeApprovalRefusal(w, http.StatusForbidden, "Forbidden", "artifact must be a regular file")
		return
	}
	if info.Size() > maxAppRunBlobBytes {
		writeApprovalRefusal(w, http.StatusRequestEntityTooLarge, "TooLarge", "artifact exceeds maximum download size")
		return
	}

	data, err := os.ReadFile(targetPath)
	if err != nil {
		d.approvalInternal(w, r, err)
		return
	}
	sum := sha256.Sum256(data)

	w.Header().Set("Content-Type", detectArtifactMimeType(safeFile))
	w.Header().Set("X-World-SHA256", hex.EncodeToString(sum[:]))
	w.Header().Set("Content-Length", strconv.Itoa(len(data)))
	if download == "1" {
		w.Header().Set("Content-Disposition", mime.FormatMediaType("attachment", map[string]string{"filename": safeFile}))
	}
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write(data)
}
