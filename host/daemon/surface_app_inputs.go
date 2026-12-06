package daemon

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"io"
	"mime"
	"mime/multipart"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"unicode/utf8"

	"github.com/sunholo-data/ailang-world/host/surfacefollow"
)

// Staged local input upload & read-only repo file browser for World Apps.
// Both endpoints sit behind approvalRoute (Host checked against the surface
// origin set O, never under the frozen /v1/ table) with strict no-store,
// nosniff, Referrer-Policy, and default-src 'none' CSP headers.
const (
	SurfaceAppInputsSchema = "world/surface-app-inputs/v1"
	SurfaceRepoFilesSchema = "world/surface-repo-files/v1"

	maxAppInputFileBytes    int64 = 25 << 20 // 25 MiB per file
	maxAppInputFiles              = 10       // max 10 files per upload request
	maxAppInputRequestBytes int64 = maxAppInputFiles*maxAppInputFileBytes + (4 << 20)
	maxAppInputNameBytes          = 200

	maxRepoFilesListed     = 200
	maxRepoFilesQueryBytes = 200
	appInputsCSP           = "default-src 'none'; frame-ancestors 'none'"
)

type surfaceAppInputFile struct {
	Name      string `json:"name"`
	Path      string `json:"path"`
	StagedRef string `json:"staged_ref"`
	Bytes     int64  `json:"bytes"`
}

type surfaceAppInputsResponse struct {
	Schema string                `json:"schema"`
	Files  []surfaceAppInputFile `json:"files"`
}

type surfaceRepoFilesResponse struct {
	Schema    string   `json:"schema"`
	Repo      string   `json:"repo,omitempty"`
	Repos     []string `json:"repos"`
	Query     string   `json:"query,omitempty"`
	Files     []string `json:"files"`
	Total     int      `json:"total"`
	Truncated bool     `json:"truncated,omitempty"`
}

func setSurfaceInputHeaders(w http.ResponseWriter) {
	w.Header().Set("Content-Security-Policy", appInputsCSP)
	w.Header().Set("Referrer-Policy", "no-referrer")
}

// stagedInputsRoot returns the daemon's staged-inputs directory under
// WorkspaceRoot (or beside the store DB when WorkspaceRoot is unset).
func (d *Daemon) stagedInputsRoot() string {
	if root := strings.TrimSpace(d.cfg.WorkspaceRoot); root != "" {
		return filepath.Join(filepath.Clean(root), "staged-inputs")
	}
	if db := strings.TrimSpace(d.cfg.DBPath); db != "" {
		return filepath.Join(filepath.Dir(filepath.Clean(db)), "staged-inputs")
	}
	return ""
}

// rawPartFilename extracts the unstripped filename parameter from a multipart
// part's Content-Disposition header so traversal attempts like "../x" or
// "sub/x" are caught and refused rather than silently basename-stripped.
func rawPartFilename(part *multipart.Part) (string, bool) {
	cd := part.Header.Get("Content-Disposition")
	if cd == "" {
		return "", false
	}
	_, params, err := mime.ParseMediaType(cd)
	if err != nil {
		return "", false
	}
	name, ok := params["filename"]
	return name, ok
}

// sanitizeAppInputFilename validates a single uploaded file basename.
// It rejects empty names, path separators, traversal (".."), hidden dotfiles,
// null bytes, control characters, invalid UTF-8, and overlong names.
func sanitizeAppInputFilename(raw string) (string, bool) {
	if raw == "" || len(raw) > maxAppInputNameBytes || !utf8.ValidString(raw) {
		return "", false
	}
	if strings.TrimSpace(raw) == "" {
		return "", false
	}
	if strings.HasPrefix(raw, ".") || strings.Contains(raw, "..") {
		return "", false
	}
	if strings.ContainsAny(raw, "/\\") {
		return "", false
	}
	for _, r := range raw {
		if r == 0 || r < 0x20 || r == 0x7f {
			return "", false
		}
	}
	if filepath.Base(raw) != raw || !filepath.IsLocal(raw) {
		return "", false
	}
	return raw, true
}

// handleSurfaceAppInputs serves POST /surface/app-inputs behind approvalRoute.
// It accepts bounded multipart/form-data file uploads, stores them
// content-addressed under <stagedInputsRoot>/<sha256-prefix>/<safe-filename>,
// and returns inbox/<safe-filename> references for World App workspaces.
func (d *Daemon) handleSurfaceAppInputs(w http.ResponseWriter, r *http.Request, origins []string) {
	setSurfaceInputHeaders(w)
	if r.URL.RawQuery != "" {
		writeApprovalRefusal(w, http.StatusBadRequest, "BadRequest", unknownSurfaceKeyMessage)
		return
	}
	origin, fetch, media := r.Header.Values("Origin"), r.Header.Values("Sec-Fetch-Site"), r.Header.Values("Content-Type")
	switch {
	case len(r.Header.Values("Authorization")) != 0 || len(r.Header.Values("Cookie")) != 0:
		writeApprovalRefusal(w, http.StatusForbidden, "Forbidden", "upload inputs without a session or cookie header")
		return
	case len(origin) != 1 || !allowedApprovalOrigin(r.Header.Get("Origin"), origins):
		writeApprovalRefusal(w, http.StatusForbidden, "CrossOrigin", "use an exact surface origin")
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

	stagedRoot := d.stagedInputsRoot()
	if stagedRoot == "" {
		writeApprovalRefusal(w, http.StatusServiceUnavailable, "Unavailable", "staged input storage is not configured")
		return
	}
	absRoot, err := filepath.Abs(stagedRoot)
	if err != nil {
		d.approvalInternal(w, r, err)
		return
	}
	if err := os.MkdirAll(absRoot, 0o750); err != nil {
		d.approvalInternal(w, r, err)
		return
	}

	r.Body = http.MaxBytesReader(w, r.Body, maxAppInputRequestBytes)
	mr, err := r.MultipartReader()
	if err != nil {
		writeApprovalRefusal(w, http.StatusBadRequest, "BadRequest", "expected a valid multipart/form-data upload")
		return
	}

	uploaded := make([]surfaceAppInputFile, 0, 4)
	for {
		part, err := mr.NextPart()
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			var tooLarge *http.MaxBytesError
			if errors.As(err, &tooLarge) {
				writeApprovalRefusal(w, http.StatusRequestEntityTooLarge, "TooLarge", "upload exceeds the request size limit")
				return
			}
			writeApprovalRefusal(w, http.StatusBadRequest, "BadRequest", "malformed multipart upload")
			return
		}
		rawName, hasFilename := rawPartFilename(part)
		if !hasFilename {
			_, _ = io.Copy(io.Discard, io.LimitReader(part, 64<<10))
			_ = part.Close()
			continue
		}
		if len(uploaded) >= maxAppInputFiles {
			_ = part.Close()
			writeApprovalRefusal(w, http.StatusBadRequest, "TooManyFiles", "upload at most 10 files per request")
			return
		}
		safeName, ok := sanitizeAppInputFilename(rawName)
		if !ok {
			_ = part.Close()
			writeApprovalRefusal(w, http.StatusBadRequest, "BadFilename", "invalid filename: use a plain basename without slashes, '..', or leading '.'")
			return
		}

		staged, status, code, reason, saveErr := stageUploadedPart(absRoot, safeName, part)
		_ = part.Close()
		if saveErr != nil {
			d.approvalInternal(w, r, saveErr)
			return
		}
		if status != 0 {
			writeApprovalRefusal(w, status, code, reason)
			return
		}
		uploaded = append(uploaded, staged)
	}

	if len(uploaded) == 0 {
		writeApprovalRefusal(w, http.StatusBadRequest, "BadRequest", "upload at least one file")
		return
	}
	writeApprovalJSON(w, http.StatusOK, surfaceAppInputsResponse{
		Schema: SurfaceAppInputsSchema,
		Files:  uploaded,
	})
}

func stageUploadedPart(absRoot, safeName string, part io.Reader) (surfaceAppInputFile, int, string, string, error) {
	tmp, err := os.CreateTemp(absRoot, ".upload-*")
	if err != nil {
		return surfaceAppInputFile{}, 0, "", "", err
	}
	tmpPath := tmp.Name()
	cleanup := true
	defer func() {
		if cleanup {
			_ = os.Remove(tmpPath)
		}
	}()

	hasher := sha256.New()
	n, copyErr := io.Copy(io.MultiWriter(tmp, hasher), io.LimitReader(part, maxAppInputFileBytes+1))
	closeErr := tmp.Close()
	if copyErr != nil {
		var tooLarge *http.MaxBytesError
		if errors.As(copyErr, &tooLarge) {
			return surfaceAppInputFile{}, http.StatusRequestEntityTooLarge, "TooLarge", "file exceeds the 25 MiB per-file limit", nil
		}
		return surfaceAppInputFile{}, http.StatusBadRequest, "BadRequest", "uploaded file stream could not be read", nil
	}
	if n > maxAppInputFileBytes {
		return surfaceAppInputFile{}, http.StatusRequestEntityTooLarge, "TooLarge", "file exceeds the 25 MiB per-file limit", nil
	}
	if closeErr != nil {
		return surfaceAppInputFile{}, 0, "", "", closeErr
	}

	digest := hex.EncodeToString(hasher.Sum(nil))
	prefix := digest[:16]
	targetDir := filepath.Join(absRoot, prefix)
	targetPath := filepath.Join(targetDir, safeName)

	rel, relErr := filepath.Rel(absRoot, targetPath)
	if relErr != nil || !filepath.IsLocal(rel) || strings.HasPrefix(rel, "..") {
		return surfaceAppInputFile{}, http.StatusBadRequest, "BadFilename", "invalid target path", nil
	}
	if err := os.MkdirAll(targetDir, 0o750); err != nil {
		return surfaceAppInputFile{}, 0, "", "", err
	}
	if err := os.Chmod(tmpPath, 0o640); err != nil {
		return surfaceAppInputFile{}, 0, "", "", err
	}
	if err := os.Rename(tmpPath, targetPath); err != nil {
		return surfaceAppInputFile{}, 0, "", "", err
	}
	cleanup = false

	return surfaceAppInputFile{
		Name:      safeName,
		Path:      "inbox/" + safeName,
		StagedRef: "sha256:" + digest,
		Bytes:     n,
	}, 0, "", "", nil
}

// isSafeRepoRelativePath reports whether p is a safe relative file path from
// a repository tree (no absolute paths, no traversal, no .git internals).
func isSafeRepoRelativePath(p string) bool {
	if p == "" || len(p) > surfacefollow.MaxPreviewPath || !utf8.ValidString(p) {
		return false
	}
	if strings.HasPrefix(p, "/") || strings.Contains(p, "\\") || strings.ContainsRune(p, 0) {
		return false
	}
	if !filepath.IsLocal(p) {
		return false
	}
	for _, seg := range strings.Split(p, "/") {
		if seg == "" || seg == "." || seg == ".." || seg == ".git" {
			return false
		}
	}
	return true
}

func filterSafeRepoFiles(lsTreeOutput, query string, limit int) (files []string, total int, truncated bool) {
	files = make([]string, 0, min(limit, 64))
	qLower := strings.ToLower(strings.TrimSpace(query))
	for _, raw := range strings.Split(lsTreeOutput, "\x00") {
		if !isSafeRepoRelativePath(raw) {
			continue
		}
		if qLower != "" && !strings.Contains(strings.ToLower(raw), qLower) {
			continue
		}
		total++
		if len(files) < limit {
			files = append(files, raw)
		} else {
			truncated = true
		}
	}
	return files, total, truncated
}

// handleSurfaceRepoFiles serves GET /surface/repo-files.json?repo=<id>&q=<filter>
// behind approvalRoute. It returns up to 200 safe relative file paths from the
// followed repository's HEAD tree using read-only git helpers.
func (d *Daemon) handleSurfaceRepoFiles(w http.ResponseWriter, r *http.Request, _ []string) {
	setSurfaceInputHeaders(w)
	q, err := url.ParseQuery(r.URL.RawQuery)
	if err != nil {
		writeApprovalRefusal(w, http.StatusBadRequest, "BadRequest", unknownSurfaceKeyMessage)
		return
	}
	for k, vals := range q {
		if (k != "repo" && k != "q") || len(vals) > 1 {
			writeApprovalRefusal(w, http.StatusBadRequest, "BadRequest", unknownSurfaceKeyMessage)
			return
		}
	}
	repoID := q.Get("repo")
	filter := q.Get("q")
	if len(repoID) > 128 || strings.ContainsRune(repoID, 0) || !utf8.ValidString(repoID) {
		writeApprovalRefusal(w, http.StatusBadRequest, "BadRequest", "invalid repo parameter")
		return
	}
	if len(filter) > maxRepoFilesQueryBytes || strings.ContainsRune(filter, 0) || !utf8.ValidString(filter) {
		writeApprovalRefusal(w, http.StatusBadRequest, "BadRequest", "invalid q filter parameter")
		return
	}

	if d.follow == nil || len(d.follow.config.Repos) == 0 {
		if repoID != "" {
			writeApprovalRefusal(w, http.StatusNotFound, "NotFound", "no followed repository "+repoID)
			return
		}
		writeApprovalJSON(w, http.StatusOK, surfaceRepoFilesResponse{
			Schema: SurfaceRepoFilesSchema,
			Repos:  []string{},
			Query:  filter,
			Files:  []string{},
		})
		return
	}

	repoIDs := make([]string, 0, len(d.follow.config.Repos))
	var selected *surfacefollow.Repo
	for i := range d.follow.config.Repos {
		src := &d.follow.config.Repos[i]
		repoIDs = append(repoIDs, src.ID)
		if repoID == "" && selected == nil {
			selected = src
		} else if repoID != "" && src.ID == repoID {
			selected = src
		}
	}
	if selected == nil {
		writeApprovalRefusal(w, http.StatusNotFound, "NotFound", "no followed repository "+repoID)
		return
	}

	if d.follow.fileReads.Add(1) > 4 {
		d.follow.fileReads.Add(-1)
		writeApprovalRefusal(w, http.StatusServiceUnavailable, "Unavailable", "repository file listing is busy")
		return
	}
	defer d.follow.fileReads.Add(-1)

	ctx, cancel := context.WithTimeout(r.Context(), surfacefollow.CallTimeout)
	defer cancel()
	out, err := (surfacefollow.ReadGit{}).Git(ctx, []string{
		"-C", selected.Repo,
		"--no-optional-locks", "--no-pager", "--no-lazy-fetch",
		"--no-replace-objects", "--literal-pathspecs",
		"ls-tree", "-r", "-z", "--name-only", "--full-tree", "HEAD",
	})
	if err != nil {
		writeApprovalRefusal(w, http.StatusServiceUnavailable, "Unavailable", "repository file listing is unavailable")
		return
	}

	files, total, truncated := filterSafeRepoFiles(out, filter, maxRepoFilesListed)
	writeApprovalJSON(w, http.StatusOK, surfaceRepoFilesResponse{
		Schema:    SurfaceRepoFilesSchema,
		Repo:      selected.ID,
		Repos:     repoIDs,
		Query:     filter,
		Files:     files,
		Total:     total,
		Truncated: truncated,
	})
}
