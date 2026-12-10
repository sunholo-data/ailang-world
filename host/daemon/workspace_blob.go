package daemon

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/base64"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"image"
	"image/draw"
	_ "image/gif"
	"image/jpeg"
	"image/png"
	"io"
	"math"
	"net/http"
	"os"
	"path"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/sunholo-data/ailang-world/host/authority"
	"github.com/sunholo-data/ailang-world/host/broker"
	"github.com/sunholo-data/ailang-world/host/hashref"
	"github.com/sunholo-data/ailang-world/host/projection"
	"github.com/sunholo-data/ailang-world/host/store"
)

const (
	// maxWorkspaceBlobBytes is the hard size cap for GET /v1/workspace/blob
	// and workspace-read-image inputs (20 MiB).
	maxWorkspaceBlobBytes = 20 << 20

	minImageMaxDim = 64
	maxImageMaxDim = 8192

	workspaceBlobRequestV1 = "world/workspace-blob-request/v1"
	workspaceBlobResultV1  = "world/workspace-blob-result/v1"
)

type workspaceBlobError struct {
	status int
	reason string
}

func (e *workspaceBlobError) Error() string { return e.reason }

type workspaceBlobResult struct {
	Path            string
	Data            []byte
	SHA256          string
	ContentType     string
	BudgetRemaining map[string]int64
}

func (d *Daemon) lockBlobEpisode(ctx context.Context, episodeID string) (func(), error) {
	v, _ := d.blobLocks.LoadOrStore(episodeID, make(chan struct{}, 1))
	slot := v.(chan struct{})
	select {
	case slot <- struct{}{}:
		return func() { <-slot }, nil
	case <-ctx.Done():
		return nil, ctx.Err()
	}
}

// validateWorkspaceBlobPath validates a worktree-relative path for confined
// binary reads. Rejects empty paths, control/NUL characters, backslashes,
// absolute paths, ".." traversal, "." root, and any ".git" path segment.
func validateWorkspaceBlobPath(raw string) (string, error) {
	if raw == "" || strings.TrimSpace(raw) == "" {
		return "", &workspaceBlobError{status: http.StatusBadRequest, reason: "path is required"}
	}
	for _, r := range raw {
		if r < 0x20 || r == 0x7f {
			return "", &workspaceBlobError{status: http.StatusBadRequest, reason: "path contains invalid control characters"}
		}
	}
	if strings.Contains(raw, `\`) {
		return "", &workspaceBlobError{status: http.StatusBadRequest, reason: "path must not contain backslashes"}
	}
	if strings.HasPrefix(raw, "/") || filepath.IsAbs(raw) {
		return "", &workspaceBlobError{status: http.StatusBadRequest, reason: "path must be relative to the episode worktree"}
	}
	for _, seg := range strings.Split(raw, "/") {
		if seg == ".." {
			return "", &workspaceBlobError{status: http.StatusBadRequest, reason: `path must not contain ".." segments`}
		}
	}
	cleaned := path.Clean(raw)
	if cleaned == "." || cleaned == ".." || strings.HasPrefix(cleaned, "../") || strings.HasPrefix(cleaned, "/") {
		return "", &workspaceBlobError{status: http.StatusBadRequest, reason: "path must stay within the episode worktree"}
	}
	for _, seg := range strings.Split(cleaned, "/") {
		if strings.EqualFold(seg, ".git") {
			return "", &workspaceBlobError{status: http.StatusForbidden, reason: "access to .git is forbidden"}
		}
	}
	return cleaned, nil
}

// episodeDenyRead returns the episode's canonical deny_read patterns (if an
// exec profile is configured for the episode).
func (w *workspaceTools) episodeDenyRead(episodeID string) ([]string, error) {
	if w == nil || w.exec == nil {
		return nil, nil
	}
	var b execBinding
	if w.bindingFor != nil {
		var err error
		if b, err = w.bindingFor(episodeID); err != nil {
			return nil, err
		}
	}
	if profile, _ := w.exec.profileFor(episodeID, b); profile != nil {
		return profile.DenyRead, nil
	}
	return nil, nil
}

// readConfinedLocalFile reads cleanRel from epRoot while rejecting any symlink
// along the path or at the leaf, enforcing regular-file checks and maxBytes.
func readConfinedLocalFile(epRoot, cleanRel string, maxBytes int64) ([]byte, error) {
	cur := epRoot
	for _, seg := range strings.Split(cleanRel, "/") {
		cur = filepath.Join(cur, seg)
		info, err := os.Lstat(cur)
		if err != nil {
			if os.IsNotExist(err) {
				return nil, os.ErrNotExist
			}
			return nil, &workspaceBlobError{status: http.StatusForbidden, reason: "path cannot be accessed"}
		}
		if info.Mode()&os.ModeSymlink != 0 {
			return nil, &workspaceBlobError{status: http.StatusForbidden, reason: "symlinks are not allowed"}
		}
	}
	resolved, err := filepath.EvalSymlinks(cur)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, os.ErrNotExist
		}
		return nil, &workspaceBlobError{status: http.StatusForbidden, reason: "path cannot be resolved within worktree"}
	}
	rel, err := filepath.Rel(epRoot, resolved)
	if err != nil || rel == "." || rel == ".." || strings.HasPrefix(rel, ".."+string(filepath.Separator)) {
		return nil, &workspaceBlobError{status: http.StatusForbidden, reason: "path escapes episode worktree"}
	}
	info, err := os.Lstat(resolved)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, os.ErrNotExist
		}
		return nil, &workspaceBlobError{status: http.StatusForbidden, reason: "file cannot be inspected"}
	}
	if info.Mode()&os.ModeSymlink != 0 {
		return nil, &workspaceBlobError{status: http.StatusForbidden, reason: "symlinks are not allowed"}
	}
	if info.IsDir() {
		return nil, &workspaceBlobError{status: http.StatusBadRequest, reason: "path is a directory"}
	}
	if !info.Mode().IsRegular() {
		return nil, &workspaceBlobError{status: http.StatusForbidden, reason: "path is not a regular file"}
	}
	if info.Size() > maxBytes {
		return nil, &workspaceBlobError{status: http.StatusRequestEntityTooLarge, reason: fmt.Sprintf("file exceeds maximum size of %d bytes", maxBytes)}
	}
	f, err := os.Open(resolved)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, os.ErrNotExist
		}
		return nil, &workspaceBlobError{status: http.StatusForbidden, reason: "file cannot be opened"}
	}
	defer func() { _ = f.Close() }()
	data, err := io.ReadAll(io.LimitReader(f, maxBytes+1))
	if err != nil {
		return nil, fmt.Errorf("read workspace blob: %w", err)
	}
	if int64(len(data)) > maxBytes {
		return nil, &workspaceBlobError{status: http.StatusRequestEntityTooLarge, reason: fmt.Sprintf("file exceeds maximum size of %d bytes", maxBytes)}
	}
	return data, nil
}

func detectBlobContentType(cleanRel string, data []byte) string {
	ext := strings.ToLower(path.Ext(cleanRel))
	detected := http.DetectContentType(data)
	// Strip charset parameter when comparing base MIME type.
	base := detected
	if idx := strings.Index(base, ";"); idx >= 0 {
		base = strings.TrimSpace(base[:idx])
	}
	extMime := map[string]string{
		".png":  "image/png",
		".jpg":  "image/jpeg",
		".jpeg": "image/jpeg",
		".webp": "image/webp",
		".gif":  "image/gif",
		".pdf":  "application/pdf",
		".svg":  "image/svg+xml",
		".bmp":  "image/bmp",
		".tif":  "image/tiff",
		".tiff": "image/tiff",
		".json": "application/json",
	}
	if want, ok := extMime[ext]; ok {
		// Prefer extension MIME for types http.DetectContentType misclassifies
		// (e.g. .svg as text/xml or text/plain, .json as text/plain, empty/short
		// files as text/plain or application/octet-stream).
		if ext == ".svg" || ext == ".json" || base == "application/octet-stream" || base == "text/plain" || base == "text/xml" {
			return want
		}
	}
	return detected
}

// readWorkspaceBlob enforces Workspace.Read grant & budget, strict worktree
// confinement, deny_read globs, symlink rejection, size cap, and optional
// M2 taskbridge remote reads, then debits 1 Workspace.Read budget unit.
func (d *Daemon) readWorkspaceBlob(ctx context.Context, binding *authority.SessionBinding, rawPath, opKind string) (*workspaceBlobResult, error) {
	if binding == nil {
		return nil, &workspaceBlobError{status: http.StatusUnauthorized, reason: "missing session binding"}
	}
	cleanRel, err := validateWorkspaceBlobPath(rawPath)
	if err != nil {
		return nil, err
	}
	if d.workspace == nil || (d.workspace.root == "" && !(d.workspace.ephemeralContainer && d.workspace.taskBridge != nil)) {
		return nil, &workspaceBlobError{status: http.StatusNotFound, reason: "workspace is not configured on this daemon"}
	}

	// Enforce episode deny_read policy before touching disk or bridge.
	denyRead, err := d.workspace.episodeDenyRead(binding.EpisodeID)
	if err != nil {
		return nil, &workspaceBlobError{status: http.StatusForbidden, reason: "episode policy binding error"}
	}
	if len(denyRead) > 0 && broker.MatchProtected(denyRead, cleanRel) {
		return nil, &workspaceBlobError{status: http.StatusForbidden, reason: "path is denied by episode deny_read policy"}
	}

	// Serialize grant spend check + durable debit per episode.
	release, err := d.lockBlobEpisode(ctx, binding.EpisodeID)
	if err != nil {
		return nil, err
	}
	defer release()

	now := time.Now().Unix()
	spend, err := d.store.EffectSpend(ctx, binding.EpisodeID)
	if err != nil {
		return nil, fmt.Errorf("daemon: read effect spend: %w", err)
	}
	seeded := make([]broker.Capability, len(binding.Caps))
	copy(seeded, binding.Caps)
	for i := range seeded {
		if spent := spend[store.EffectKey{Effect: seeded[i].Effect, Scope: seeded[i].Scope}]; spent > 0 {
			seeded[i].Budget = max(seeded[i].Budget-spent, 0)
		}
	}
	dec := broker.Allows(
		broker.NewCapabilitySnapshot(seeded, now),
		broker.Requirement{Effect: broker.EffectWorkspaceRead, Scope: broker.WorkspaceScope, Cost: 1},
	)
	if !dec.Allowed {
		return nil, &workspaceBlobError{
			status: http.StatusForbidden,
			reason: fmt.Sprintf("Workspace.Read not authorized (%s)", dec.Label),
		}
	}

	// Read bytes from local worktree, falling back to M2 taskbridge when configured.
	var data []byte
	var readErr error
	hasBridge := d.workspace.ephemeralContainer && d.workspace.taskBridge != nil
	if d.workspace.root != "" {
		if epRoot, ok := d.workspace.episodeRoot(binding.EpisodeID); ok {
			data, readErr = readConfinedLocalFile(epRoot, cleanRel, maxWorkspaceBlobBytes)
			if errors.Is(readErr, os.ErrNotExist) && hasBridge {
				data, readErr = readRemoteBridgeBlob(ctx, d.workspace.taskBridge.ReadFile, cleanRel, maxWorkspaceBlobBytes)
			}
		} else if hasBridge {
			data, readErr = readRemoteBridgeBlob(ctx, d.workspace.taskBridge.ReadFile, cleanRel, maxWorkspaceBlobBytes)
		} else {
			return nil, &workspaceBlobError{status: http.StatusNotFound, reason: "episode worktree not found"}
		}
	} else {
		data, readErr = readRemoteBridgeBlob(ctx, d.workspace.taskBridge.ReadFile, cleanRel, maxWorkspaceBlobBytes)
	}
	if readErr != nil {
		if errors.Is(readErr, os.ErrNotExist) {
			return nil, &workspaceBlobError{status: http.StatusNotFound, reason: "file not found"}
		}
		return nil, readErr
	}

	sum := sha256.Sum256(data)
	shaHex := hex.EncodeToString(sum[:])
	contentType := detectBlobContentType(cleanRel, data)

	// Record durable Workspace.Read debit (cost 1) in store.
	if err := d.recordWorkspaceBlobRead(ctx, binding.EpisodeID, opKind, cleanRel, len(data), shaHex, contentType, dec.Remaining+1, dec.Remaining, now); err != nil {
		return nil, err
	}

	// Build updated remaining budget map matching coordinator.remainingBudgets.
	remaining := make(map[string]int64, len(seeded))
	for _, g := range seeded {
		b := g.Budget
		if g.Effect == broker.EffectWorkspaceRead && g.Scope == broker.WorkspaceScope {
			b = max(b-1, 0)
		}
		key := g.Effect
		if g.Scope != "" {
			key += "@" + g.Scope
		}
		if prev, ok := remaining[key]; !ok || b > prev {
			remaining[key] = b
		}
	}

	return &workspaceBlobResult{
		Path:            cleanRel,
		Data:            data,
		SHA256:          shaHex,
		ContentType:     contentType,
		BudgetRemaining: remaining,
	}, nil
}

func readRemoteBridgeBlob(ctx context.Context, readFn func(context.Context, string) ([]byte, error), cleanRel string, maxBytes int64) ([]byte, error) {
	data, err := readFn(ctx, cleanRel)
	if err != nil {
		msg := strings.ToLower(err.Error())
		switch {
		case errors.Is(err, os.ErrNotExist) || strings.Contains(msg, "not found") || strings.Contains(msg, "no such file"):
			return nil, &workspaceBlobError{status: http.StatusNotFound, reason: "file not found"}
		case strings.Contains(msg, "exceeds") || strings.Contains(msg, "too large") || strings.Contains(msg, "limit"):
			return nil, &workspaceBlobError{status: http.StatusRequestEntityTooLarge, reason: err.Error()}
		case strings.Contains(msg, "denied") || strings.Contains(msg, "forbidden") || strings.Contains(msg, "refused") || strings.Contains(msg, "symlink"):
			return nil, &workspaceBlobError{status: http.StatusForbidden, reason: err.Error()}
		default:
			return nil, fmt.Errorf("taskbridge read %q: %w", cleanRel, err)
		}
	}
	if int64(len(data)) > maxBytes {
		return nil, &workspaceBlobError{status: http.StatusRequestEntityTooLarge, reason: fmt.Sprintf("file exceeds maximum size of %d bytes", maxBytes)}
	}
	return data, nil
}

func (d *Daemon) recordWorkspaceBlobRead(
	ctx context.Context,
	episodeID, opKind, cleanRel string,
	nBytes int,
	shaHex, contentType string,
	budgetBefore, budgetAfter, now int64,
) error {
	reqPayload, err := json.Marshal(map[string]any{
		"op":   opKind,
		"path": cleanRel,
	})
	if err != nil {
		return fmt.Errorf("daemon: encode blob request: %w", err)
	}
	reqRef := hashref.SumSHA256(reqPayload)
	if err := d.store.PutObject(ctx, store.Object{
		Hash:          reqRef,
		InterfaceHash: hashref.SumSHA256([]byte(workspaceBlobRequestV1)),
		SemanticID:    workspaceBlobRequestV1,
		Provenance:    "daemon:" + opKind,
		Payload:       reqPayload,
	}); err != nil {
		return fmt.Errorf("daemon: store blob request: %w", err)
	}

	resPayload, err := json.Marshal(map[string]any{
		"ok":           true,
		"path":         cleanRel,
		"bytes":        nBytes,
		"sha256":       shaHex,
		"content_type": contentType,
	})
	if err != nil {
		return fmt.Errorf("daemon: encode blob result: %w", err)
	}
	resRef := hashref.SumSHA256(resPayload)
	if err := d.store.PutObject(ctx, store.Object{
		Hash:          resRef,
		InterfaceHash: hashref.SumSHA256([]byte(workspaceBlobResultV1)),
		SemanticID:    workspaceBlobResultV1,
		Provenance:    "daemon:" + opKind,
		Payload:       resPayload,
	}); err != nil {
		return fmt.Errorf("daemon: store blob result: %w", err)
	}

	invID, _, err := d.store.AppendNextEffectIntent(ctx, episodeID, store.EffectIntent{
		EpisodeID:   episodeID,
		Effect:      broker.EffectWorkspaceRead,
		Scope:       broker.WorkspaceScope,
		Cost:        1,
		RequestRef:  reqRef,
		LogicalTime: now,
	})
	if err != nil {
		return fmt.Errorf("daemon: append workspace blob intent: %w", err)
	}

	recPayload := broker.EncodeRecord(broker.EffectRecord{
		Effect:       broker.EffectWorkspaceRead,
		Scope:        broker.WorkspaceScope,
		Cost:         1,
		BudgetBefore: budgetBefore,
		BudgetAfter:  budgetAfter,
		Allowed:      true,
		Failed:       false,
		RequestRef:   reqRef,
		ResultRef:    resRef,
	})
	recRef := hashref.SumSHA256(recPayload)
	if err := d.store.PutObject(ctx, store.Object{
		Hash:          recRef,
		InterfaceHash: hashref.SumSHA256([]byte(broker.EffectRecordV1)),
		SemanticID:    broker.EffectRecordV1,
		Provenance:    "daemon:" + opKind,
		Payload:       recPayload,
	}); err != nil {
		return fmt.Errorf("daemon: store workspace blob record: %w", err)
	}

	if _, _, err := d.store.AppendEffectOutcome(ctx, invID, store.EffectOutcome{
		InvocationID: invID,
		Status:       "succeeded",
		RecordRef:    recRef,
		LogicalTime:  now,
	}); err != nil {
		return fmt.Errorf("daemon: append workspace blob outcome: %w", err)
	}
	return nil
}

// handleWorkspaceBlob serves GET/HEAD /v1/workspace/blob?path=<relpath>.
func (d *Daemon) handleWorkspaceBlob(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet && r.Method != http.MethodHead {
		w.Header().Set("Allow", http.MethodGet+", "+http.MethodHead)
		writeWorkspaceBlobRefusal(w, http.StatusMethodNotAllowed, "use GET or HEAD for workspace blobs")
		return
	}
	ctx, cancel := d.readCtx(r)
	defer cancel()

	out, err := d.resolver.ResolveContext(ctx, r.Header.Get("Authorization"), time.Now().Unix())
	if err != nil {
		if timedOut(ctx, err) {
			writeWorkspaceBlobRefusal(w, http.StatusGatewayTimeout, "session lookup timed out")
		} else {
			writeWorkspaceBlobRefusal(w, http.StatusServiceUnavailable, "session lookup failed")
		}
		return
	}
	if out.Denied != nil {
		writeWorkspaceBlobRefusal(w, http.StatusUnauthorized, msgFor(*out.Denied))
		return
	}

	rawPath := r.URL.Query().Get("path")
	blob, err := d.readWorkspaceBlob(ctx, out.Success, rawPath, "workspace-blob")
	if err != nil {
		var berr *workspaceBlobError
		if errors.As(err, &berr) {
			writeWorkspaceBlobRefusal(w, berr.status, berr.reason)
			return
		}
		if timedOut(ctx, err) {
			writeWorkspaceBlobRefusal(w, http.StatusGatewayTimeout, "workspace blob read timed out")
			return
		}
		d.writeInternalError(w, r, err)
		return
	}

	w.Header().Set("Content-Type", blob.ContentType)
	w.Header().Set("X-World-SHA256", blob.SHA256)
	w.Header().Set("X-World-Bytes", strconv.Itoa(len(blob.Data)))
	w.Header().Set("X-Content-Type-Options", "nosniff")
	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("Content-Length", strconv.Itoa(len(blob.Data)))
	w.WriteHeader(http.StatusOK)
	if r.Method != http.MethodHead {
		_, _ = w.Write(blob.Data)
	}
}

func writeWorkspaceBlobRefusal(w http.ResponseWriter, status int, reason string) {
	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("X-Content-Type-Options", "nosniff")
	writeJSON(w, status, map[string]any{
		"ok":      false,
		"refused": reason,
	})
}

// ---------------------------------------------------------------------------
// Native MCP workspace-read-image provider (pure Go stdlib image processing)
// ---------------------------------------------------------------------------

type daemonWorkspaceImageProvider struct {
	d *Daemon
}

func (d *Daemon) workspaceImageProvider() projection.WorkspaceImageProvider {
	return &daemonWorkspaceImageProvider{d: d}
}

func (p *daemonWorkspaceImageProvider) CanReadImage(binding *authority.SessionBinding) bool {
	if p == nil || p.d == nil || binding == nil {
		return false
	}
	if p.d.workspace == nil || (p.d.workspace.root == "" && !(p.d.workspace.ephemeralContainer && p.d.workspace.taskBridge != nil)) {
		return false
	}
	dec := broker.Allows(
		broker.NewCapabilitySnapshot(binding.Caps, time.Now().Unix()),
		broker.Requirement{Effect: broker.EffectWorkspaceRead, Scope: broker.WorkspaceScope, Cost: 0},
	)
	return dec.Allowed
}

type imageCropRect struct {
	X int
	Y int
	W int
	H int
}

type imageReadArgs struct {
	Path   string
	MaxDim int
	Crop   *imageCropRect
}

func parseImageReadArgs(args map[string]any) (imageReadArgs, error) {
	var out imageReadArgs
	for k := range args {
		switch k {
		case "path", "max_dim", "crop":
		default:
			return out, fmt.Errorf("unknown argument %q", k)
		}
	}
	rawPath, ok := args["path"].(string)
	if !ok || strings.TrimSpace(rawPath) == "" {
		return out, errors.New(`missing required string argument "path"`)
	}
	out.Path = rawPath

	if rawMax, exists := args["max_dim"]; exists && rawMax != nil {
		v, err := parseStrictInt(rawMax, "max_dim")
		if err != nil {
			return out, err
		}
		if v < 0 {
			return out, errors.New(`argument "max_dim" must be >= 0`)
		}
		if v > 0 {
			if v < minImageMaxDim {
				v = minImageMaxDim
			}
			if v > maxImageMaxDim {
				v = maxImageMaxDim
			}
		}
		out.MaxDim = v
	}

	if rawCrop, exists := args["crop"]; exists && rawCrop != nil {
		cm, ok := rawCrop.(map[string]any)
		if !ok || cm == nil {
			return out, errors.New(`argument "crop" must be an object with integer fields x, y, w, h`)
		}
		for k := range cm {
			switch k {
			case "x", "y", "w", "h":
			default:
				return out, fmt.Errorf(`unknown crop field %q`, k)
			}
		}
		x, err := parseRequiredInt(cm, "x")
		if err != nil {
			return out, err
		}
		y, err := parseRequiredInt(cm, "y")
		if err != nil {
			return out, err
		}
		w, err := parseRequiredInt(cm, "w")
		if err != nil {
			return out, err
		}
		h, err := parseRequiredInt(cm, "h")
		if err != nil {
			return out, err
		}
		if x < 0 || y < 0 || w <= 0 || h <= 0 {
			return out, errors.New(`crop requires x >= 0, y >= 0, w > 0, h > 0`)
		}
		out.Crop = &imageCropRect{X: x, Y: y, W: w, H: h}
	}
	return out, nil
}

func parseRequiredInt(m map[string]any, field string) (int, error) {
	raw, exists := m[field]
	if !exists || raw == nil {
		return 0, fmt.Errorf(`crop missing required integer field %q`, field)
	}
	return parseStrictInt(raw, "crop."+field)
}

func parseStrictInt(raw any, name string) (int, error) {
	switch n := raw.(type) {
	case int:
		return n, nil
	case int64:
		return int(n), nil
	case float64:
		if math.IsNaN(n) || math.IsInf(n, 0) || math.Trunc(n) != n {
			return 0, fmt.Errorf("argument %q must be an integer", name)
		}
		return int(n), nil
	case json.Number:
		v, err := n.Int64()
		if err != nil {
			return 0, fmt.Errorf("argument %q must be an integer", name)
		}
		return int(v), nil
	default:
		return 0, fmt.Errorf("argument %q must be an integer", name)
	}
}

func isSupportedImageExt(ext string) bool {
	switch strings.ToLower(ext) {
	case ".png", ".jpg", ".jpeg", ".gif", ".webp":
		return true
	default:
		return false
	}
}

func marshalImageRefusal(reason string) ([]byte, error) {
	return json.Marshal(map[string]any{
		"ok":      false,
		"refused": reason,
	})
}

func (p *daemonWorkspaceImageProvider) ReadImage(ctx context.Context, binding *authority.SessionBinding, args map[string]any) ([]byte, map[string]int64, error) {
	parsed, err := parseImageReadArgs(args)
	if err != nil {
		out, mErr := marshalImageRefusal(err.Error())
		return out, nil, mErr
	}
	ext := strings.ToLower(path.Ext(parsed.Path))
	if !isSupportedImageExt(ext) {
		out, mErr := marshalImageRefusal(fmt.Sprintf("unsupported image extension %q (supported: .png, .jpg, .jpeg, .gif, .webp)", ext))
		return out, nil, mErr
	}

	blob, err := p.d.readWorkspaceBlob(ctx, binding, parsed.Path, "workspace-read-image")
	if err != nil {
		var berr *workspaceBlobError
		if errors.As(err, &berr) {
			out, mErr := marshalImageRefusal(berr.reason)
			return out, nil, mErr
		}
		return nil, nil, err
	}

	// WebP: Go stdlib does not include a WebP decoder, so support zero-copy
	// pass-through when crop/max_dim are omitted and refuse transforms cleanly.
	if ext == ".webp" || blob.ContentType == "image/webp" {
		if parsed.Crop != nil || parsed.MaxDim > 0 {
			out, mErr := marshalImageRefusal("crop and max_dim are not supported for webp images; omit crop and max_dim to read raw webp")
			return out, blob.BudgetRemaining, mErr
		}
		w, h := parseWebPDimensions(blob.Data)
		return buildImageToolPayload(blob.Path, blob.Data, "image/webp", w, h, w, h, blob.SHA256, blob.BudgetRemaining)
	}

	cfg, format, err := image.DecodeConfig(bytes.NewReader(blob.Data))
	if err != nil {
		out, mErr := marshalImageRefusal(fmt.Sprintf("failed to decode image header: %v", err))
		return out, blob.BudgetRemaining, mErr
	}
	origW, origH := cfg.Width, cfg.Height
	if origW <= 0 || origH <= 0 {
		out, mErr := marshalImageRefusal("image has invalid dimensions")
		return out, blob.BudgetRemaining, mErr
	}

	if parsed.Crop != nil {
		if parsed.Crop.X+parsed.Crop.W > origW || parsed.Crop.Y+parsed.Crop.H > origH {
			out, mErr := marshalImageRefusal(fmt.Sprintf(
				"crop rectangle (%d,%d %dx%d) exceeds image bounds (%dx%d)",
				parsed.Crop.X, parsed.Crop.Y, parsed.Crop.W, parsed.Crop.H, origW, origH,
			))
			return out, blob.BudgetRemaining, mErr
		}
	}

	// Fast path: no crop and no downscale needed -> pass through raw bytes with zero re-encoding.
	if parsed.Crop == nil && (parsed.MaxDim == 0 || max(origW, origH) <= parsed.MaxDim) {
		mimeType := mimeForImageFormat(format, blob.ContentType)
		return buildImageToolPayload(blob.Path, blob.Data, mimeType, origW, origH, origW, origH, blob.SHA256, blob.BudgetRemaining)
	}

	// Transform path: decode, optional crop, optional proportional downscale, re-encode.
	src, _, err := image.Decode(bytes.NewReader(blob.Data))
	if err != nil {
		out, mErr := marshalImageRefusal(fmt.Sprintf("failed to decode image: %v", err))
		return out, blob.BudgetRemaining, mErr
	}

	bounds := src.Bounds()
	cropRect := bounds
	if parsed.Crop != nil {
		cropRect = image.Rect(
			bounds.Min.X+parsed.Crop.X,
			bounds.Min.Y+parsed.Crop.Y,
			bounds.Min.X+parsed.Crop.X+parsed.Crop.W,
			bounds.Min.Y+parsed.Crop.Y+parsed.Crop.H,
		)
	}
	working := toNRGBA(src, cropRect)

	curW, curH := working.Bounds().Dx(), working.Bounds().Dy()
	if parsed.MaxDim > 0 && max(curW, curH) > parsed.MaxDim {
		dstW, dstH := scaledDimensions(curW, curH, parsed.MaxDim)
		working = downscaleNRGBA(working, dstW, dstH)
	}

	outW, outH := working.Bounds().Dx(), working.Bounds().Dy()
	var buf bytes.Buffer
	outMime := "image/png"
	if format == "jpeg" && isOpaqueNRGBA(working) {
		if err := jpeg.Encode(&buf, working, &jpeg.Options{Quality: 90}); err != nil {
			out, mErr := marshalImageRefusal(fmt.Sprintf("failed to encode jpeg: %v", err))
			return out, blob.BudgetRemaining, mErr
		}
		outMime = "image/jpeg"
	} else {
		if err := png.Encode(&buf, working); err != nil {
			out, mErr := marshalImageRefusal(fmt.Sprintf("failed to encode png: %v", err))
			return out, blob.BudgetRemaining, mErr
		}
	}

	outBytes := buf.Bytes()
	outSum := sha256.Sum256(outBytes)
	outSHA := hex.EncodeToString(outSum[:])
	return buildImageToolPayload(blob.Path, outBytes, outMime, outW, outH, origW, origH, outSHA, blob.BudgetRemaining)
}

func buildImageToolPayload(
	relPath string,
	imgBytes []byte,
	mimeType string,
	width, height, origWidth, origHeight int,
	shaHex string,
	budgetRemaining map[string]int64,
) ([]byte, map[string]int64, error) {
	payload, err := json.Marshal(map[string]any{
		"ok":          true,
		"path":        relPath,
		"width":       width,
		"height":      height,
		"orig_width":  origWidth,
		"orig_height": origHeight,
		"bytes":       len(imgBytes),
		"sha256":      shaHex,
		"mime_type":   mimeType,
		"world_image_content": map[string]string{
			"data":     base64.StdEncoding.EncodeToString(imgBytes),
			"mimeType": mimeType,
		},
	})
	if err != nil {
		return nil, budgetRemaining, err
	}
	return payload, budgetRemaining, nil
}

func mimeForImageFormat(format, fallback string) string {
	switch format {
	case "png":
		return "image/png"
	case "jpeg":
		return "image/jpeg"
	case "gif":
		return "image/gif"
	default:
		return fallback
	}
}

func scaledDimensions(w, h, maxDim int) (int, int) {
	if w <= maxDim && h <= maxDim {
		return w, h
	}
	if w >= h {
		dstW := maxDim
		dstH := int(math.Round(float64(h) * float64(maxDim) / float64(w)))
		if dstH < 1 {
			dstH = 1
		}
		return dstW, dstH
	}
	dstH := maxDim
	dstW := int(math.Round(float64(w) * float64(maxDim) / float64(h)))
	if dstW < 1 {
		dstW = 1
	}
	return dstW, dstH
}

func toNRGBA(src image.Image, rect image.Rectangle) *image.NRGBA {
	dst := image.NewNRGBA(image.Rect(0, 0, rect.Dx(), rect.Dy()))
	draw.Draw(dst, dst.Bounds(), src, rect.Min, draw.Src)
	return dst
}

func isOpaqueNRGBA(img *image.NRGBA) bool {
	w, h := img.Bounds().Dx(), img.Bounds().Dy()
	for y := 0; y < h; y++ {
		row := img.Pix[y*img.Stride : y*img.Stride+w*4]
		for x := 3; x < len(row); x += 4 {
			if row[x] != 0xff {
				return false
			}
		}
	}
	return true
}

// downscaleNRGBA performs area-box resampling in pure Go stdlib, preserving
// crisp lines and text on high-resolution technical drawings.
func downscaleNRGBA(src *image.NRGBA, dstW, dstH int) *image.NRGBA {
	srcW := src.Bounds().Dx()
	srcH := src.Bounds().Dy()
	dst := image.NewNRGBA(image.Rect(0, 0, dstW, dstH))

	scaleX := float64(srcW) / float64(dstW)
	scaleY := float64(srcH) / float64(dstH)

	for dy := 0; dy < dstH; dy++ {
		sy0 := float64(dy) * scaleY
		sy1 := float64(dy+1) * scaleY
		iy0 := int(math.Floor(sy0))
		iy1 := int(math.Ceil(sy1))
		if iy0 < 0 {
			iy0 = 0
		}
		if iy1 > srcH {
			iy1 = srcH
		}
		dstRow := dst.Pix[dy*dst.Stride:]

		for dx := 0; dx < dstW; dx++ {
			sx0 := float64(dx) * scaleX
			sx1 := float64(dx+1) * scaleX
			ix0 := int(math.Floor(sx0))
			ix1 := int(math.Ceil(sx1))
			if ix0 < 0 {
				ix0 = 0
			}
			if ix1 > srcW {
				ix1 = srcW
			}

			var sumR, sumG, sumB, sumA, totalW float64
			for sy := iy0; sy < iy1; sy++ {
				wy := math.Min(float64(sy+1), sy1) - math.Max(float64(sy), sy0)
				if wy <= 0 {
					continue
				}
				srcRow := src.Pix[sy*src.Stride:]
				for sx := ix0; sx < ix1; sx++ {
					wx := math.Min(float64(sx+1), sx1) - math.Max(float64(sx), sx0)
					if wx <= 0 {
						continue
					}
					w := wx * wy
					off := sx * 4
					a := float64(srcRow[off+3])
					wa := w * a
					sumR += float64(srcRow[off]) * wa
					sumG += float64(srcRow[off+1]) * wa
					sumB += float64(srcRow[off+2]) * wa
					sumA += a * w
					totalW += w
				}
			}

			doff := dx * 4
			if totalW > 0 {
				avgA := sumA / totalW
				if sumA > 0 {
					dstRow[doff] = clampByte(math.Round(sumR / sumA))
					dstRow[doff+1] = clampByte(math.Round(sumG / sumA))
					dstRow[doff+2] = clampByte(math.Round(sumB / sumA))
				}
				dstRow[doff+3] = clampByte(math.Round(avgA))
			}
		}
	}
	return dst
}

func clampByte(v float64) uint8 {
	if v <= 0 {
		return 0
	}
	if v >= 255 {
		return 255
	}
	return uint8(v)
}

// parseWebPDimensions extracts width and height from a RIFF/WEBP header
// (VP8X, VP8L, or VP8) without external decoders. Returns (0, 0) if unknown.
func parseWebPDimensions(data []byte) (int, int) {
	if len(data) < 30 || string(data[0:4]) != "RIFF" || string(data[8:12]) != "WEBP" {
		return 0, 0
	}
	chunk := string(data[12:16])
	switch chunk {
	case "VP8X":
		if len(data) < 30 {
			return 0, 0
		}
		w := 1 + (int(data[24]) | int(data[25])<<8 | int(data[26])<<16)
		h := 1 + (int(data[27]) | int(data[28])<<8 | int(data[29])<<16)
		return w, h
	case "VP8L":
		if len(data) < 25 || data[20] != 0x2f {
			return 0, 0
		}
		bits := binary.LittleEndian.Uint32(data[21:25])
		w := int(bits&0x3fff) + 1
		h := int((bits>>14)&0x3fff) + 1
		return w, h
	case "VP8 ":
		if len(data) < 30 || data[23] != 0x9d || data[24] != 0x01 || data[25] != 0x2a {
			return 0, 0
		}
		w := int(binary.LittleEndian.Uint16(data[26:28]) & 0x3fff)
		h := int(binary.LittleEndian.Uint16(data[28:30]) & 0x3fff)
		return w, h
	default:
		return 0, 0
	}
}
