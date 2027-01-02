package daemon

import (
	"bytes"
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/sunholo-data/ailang-world/host/approval"
	"github.com/sunholo-data/ailang-world/host/episodeguard"
	"github.com/sunholo-data/ailang-world/host/hashref"
	"github.com/sunholo-data/ailang-world/host/store"
	"github.com/sunholo-data/ailang-world/host/surface"
)

// Row 295 M3 (design_docs/planned/w-evidence-backed-approvals.md §6 M3):
// POST /surface/review-followup posts a structured "Request changes" follow-up
// turn from #review/<id> with referenced evidence items onto the episode's
// immutable note chain, and optionally resumes a paused episode on its branch
// when an active standing allowance covers the episode's preset.

const (
	SurfaceReviewFollowUpSchema = "world/surface-review-followup/v1"

	maxReviewFollowUpBodyBytes     = 16 << 10 // 16 KiB
	maxReviewFollowUpRefs          = 16
	maxReviewFollowUpRefFieldBytes = 256
)

type reviewEvidenceRef struct {
	ID     string `json:"id"`
	Kind   string `json:"kind,omitempty"`
	Title  string `json:"title,omitempty"`
	Path   string `json:"path,omitempty"`
	Digest string `json:"digest,omitempty"`
}

type surfaceReviewFollowUpRequest struct {
	Episode        string              `json:"episode"`
	Message        string              `json:"message"`
	EvidenceRefs   []reviewEvidenceRef `json:"evidence_refs,omitempty"`
	EvidenceDigest string              `json:"evidence_digest,omitempty"`
	Resume         bool                `json:"resume,omitempty"`
}

type surfaceReviewFollowUpResponse struct {
	Schema           string        `json:"schema"`
	Episode          string        `json:"episode"`
	Mode             string        `json:"mode"`
	NoteRef          string        `json:"noteRef"`
	EvidenceDigest   string        `json:"evidenceDigest,omitempty"`
	EvidenceRefCount int           `json:"evidenceRefCount"`
	LaunchID         string        `json:"launchId,omitempty"`
	Preset           string        `json:"preset,omitempty"`
	Branch           string        `json:"branch,omitempty"`
	Entry            liveFeedEntry `json:"entry"`
}

func validateReviewEvidenceRefs(raw []reviewEvidenceRef) ([]reviewEvidenceRef, bool) {
	if len(raw) == 0 {
		return nil, true
	}
	out := make([]reviewEvidenceRef, 0, len(raw))
	seen := make(map[string]struct{}, len(raw))
	for _, r := range raw {
		for _, field := range []string{r.ID, r.Kind, r.Title, r.Path, r.Digest} {
			if !utf8.ValidString(field) || strings.ContainsRune(field, 0) || len(field) > maxReviewFollowUpRefFieldBytes {
				return nil, false
			}
		}
		id := sanitizeLiveNoteText(r.ID)
		kind := strings.TrimSpace(r.Kind)
		title := sanitizeLiveNoteText(r.Title)
		p := sanitizeLiveNoteText(r.Path)
		dig := strings.TrimSpace(r.Digest)
		if id == "" && p == "" {
			return nil, false
		}
		if kind != "" && !approval.EvidenceKindOk(kind) {
			return nil, false
		}
		if dig != "" && !approval.EvidenceDigestOk(dig) {
			return nil, false
		}
		key := id + "|" + p
		if _, dup := seen[key]; dup {
			continue
		}
		seen[key] = struct{}{}
		out = append(out, reviewEvidenceRef{
			ID:     id,
			Kind:   kind,
			Title:  title,
			Path:   p,
			Digest: dig,
		})
	}
	return out, true
}

func formatChangeRequestNoteMessage(message string, refs []reviewEvidenceRef, evidenceDigest string) string {
	var b strings.Builder
	b.WriteString("[Request changes] ")
	b.WriteString(message)
	if len(refs) > 0 {
		b.WriteString("\n\nReferenced evidence:")
		for _, ref := range refs {
			b.WriteString("\n- ")
			if ref.Kind != "" {
				b.WriteString("[")
				b.WriteString(ref.Kind)
				b.WriteString("] ")
			}
			label := ref.Title
			if label == "" {
				label = ref.Path
			}
			if label == "" {
				label = ref.ID
			}
			b.WriteString(label)
			if ref.Path != "" && ref.Path != label {
				b.WriteString(" (")
				b.WriteString(ref.Path)
				b.WriteString(")")
			}
			if short := approval.ShortEvidenceDigest(ref.Digest); short != "" {
				b.WriteString(" · ")
				b.WriteString(short)
			}
		}
	}
	if short := approval.ShortEvidenceDigest(evidenceDigest); short != "" {
		b.WriteString("\n\nReviewed evidence digest: ")
		b.WriteString(short)
	}
	return b.String()
}

func formatChangeRequestNoteDetail(noteRef, evidenceDigest string, refCount int) string {
	parts := []string{"Requested changes (" + EpisodeNoteV1 + ")"}
	if refCount == 1 {
		parts = append(parts, "1 evidence ref")
	} else if refCount > 1 {
		parts = append(parts, fmt.Sprintf("%d evidence refs", refCount))
	}
	if short := approval.ShortEvidenceDigest(evidenceDigest); short != "" {
		parts = append(parts, short)
	}
	parts = append(parts, noteRef)
	return strings.Join(parts, " · ")
}

func formatReviewFollowUpTaskBrief(start *store.EpisodeStart, noteRef, message string, refs []reviewEvidenceRef, evidenceDigest string) string {
	var b strings.Builder
	b.WriteString("# Review Follow-Up Turn (Requested Changes)\n\n")
	b.WriteString("Episode: ")
	b.WriteString(start.Episode)
	b.WriteString("\n")
	if strings.TrimSpace(start.Branch) != "" {
		b.WriteString("Branch: ")
		b.WriteString(strings.TrimSpace(start.Branch))
		b.WriteString("\n")
	}
	b.WriteString("Change-Request Note: ")
	b.WriteString(noteRef)
	b.WriteString("\n")
	if evidenceDigest != "" {
		b.WriteString("Reviewed Evidence Digest: ")
		b.WriteString(evidenceDigest)
		b.WriteString("\n")
	}
	b.WriteString("\n## Requested Changes\n\n")
	b.WriteString(message)
	b.WriteString("\n")
	if len(refs) > 0 {
		b.WriteString("\n## Referenced Evidence Items\n\n")
		for _, ref := range refs {
			b.WriteString("- ")
			if ref.Kind != "" {
				b.WriteString("[" + ref.Kind + "] ")
			}
			if ref.Title != "" {
				b.WriteString(ref.Title)
			} else if ref.Path != "" {
				b.WriteString(ref.Path)
			} else {
				b.WriteString(ref.ID)
			}
			if ref.ID != "" {
				b.WriteString(" (`" + ref.ID + "`)")
			}
			if ref.Path != "" {
				b.WriteString(" path=`" + ref.Path + "`")
			}
			if ref.Digest != "" {
				b.WriteString(" digest=`" + ref.Digest + "`")
			}
			b.WriteString("\n")
		}
	}
	b.WriteString("\nAddress every requested change above on this branch, re-run verification checks, and leave the branch ready for re-review.\n")
	return b.String()
}

type followUpEligibility struct {
	sessionLive  bool
	preset       string
	presetRaw    []byte
	presetSHA256 string
	hasPreset    bool
	hasAllowance bool
	allowanceWhy string
}

func (d *Daemon) inspectFollowUpEligibility(ctx context.Context, start *store.EpisodeStart, now int64) (followUpEligibility, error) {
	var out followUpEligibility
	if start == nil {
		return out, nil
	}
	preset := strings.TrimSpace(start.Preset.Name)
	if isValidLaunchPresetName(preset) && d.presetsDir != "" {
		if absPresetsDir, err := filepath.Abs(d.presetsDir); err == nil {
			presetPath := filepath.Join(absPresetsDir, preset+".json")
			if rel, relErr := filepath.Rel(absPresetsDir, presetPath); relErr == nil && filepath.IsLocal(rel) && !strings.HasPrefix(rel, "..") {
				if raw, readErr := os.ReadFile(presetPath); readErr == nil {
					var presetDoc struct {
						Repo   string           `json:"repo"`
						Grants []approval.Grant `json:"grants"`
					}
					if json.Unmarshal(raw, &presetDoc) == nil && strings.TrimSpace(presetDoc.Repo) != "" && len(presetDoc.Grants) > 0 {
						sum := sha256.Sum256(raw)
						out.preset = preset
						out.presetRaw = raw
						out.presetSHA256 = hex.EncodeToString(sum[:])
						out.hasPreset = true
					}
				}
			}
		}
	}
	if d.credentialsPath == "" {
		if out.hasPreset {
			out.allowanceWhy = fmt.Sprintf("no active standing allowance covers preset %q; grant one at /surface/repos before resuming from Review", out.preset)
		}
		return out, nil
	}
	ro, err := store.OpenCredentialsReadOnly(d.credentialsPath)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			if out.hasPreset {
				out.allowanceWhy = fmt.Sprintf("no active standing allowance covers preset %q; grant one at /surface/repos before resuming from Review", out.preset)
			}
			return out, nil
		}
		return out, err
	}
	defer func() { _ = ro.Close() }()

	if sessions, sErr := ro.ListSessions(ctx, start.Episode, nodePermissionSessionLimit); sErr == nil {
		for _, s := range sessions {
			if now < s.ExpiresAt {
				out.sessionLive = true
				break
			}
		}
	}
	if !out.hasPreset {
		return out, nil
	}
	al, ok, err := ro.GetActiveAllowance(ctx, out.preset)
	if err != nil {
		if isOlderStore(err) {
			ok = false
		} else {
			return out, err
		}
	}
	if !ok || al.RevokedAt != nil || now >= al.ExpiresAt {
		out.allowanceWhy = fmt.Sprintf("no active standing allowance covers preset %q; grant one at /surface/repos before resuming from Review", out.preset)
		return out, nil
	}
	if al.PresetSHA256 != "" && al.PresetSHA256 != out.presetSHA256 {
		out.allowanceWhy = fmt.Sprintf("standing allowance for preset %q does not match the current preset file; renew it at /surface/repos", out.preset)
		return out, nil
	}
	dayKey := approval.AllowanceDayKey(now)
	drawsToday, err := ro.CountAllowanceDraws(ctx, al.AllowanceID, dayKey)
	if err != nil && !isOlderStore(err) {
		return out, err
	}
	if al.MaxPerDay > 0 && drawsToday >= al.MaxPerDay {
		out.allowanceWhy = fmt.Sprintf("daily standing allowance for preset %q is exhausted (%d/%d used today); adjust or renew it at /surface/repos", out.preset, drawsToday, al.MaxPerDay)
		return out, nil
	}
	out.hasAllowance = true
	return out, nil
}

// handleSurfaceReviewFollowUp serves POST /surface/review-followup behind approvalRoute.
func (d *Daemon) handleSurfaceReviewFollowUp(w http.ResponseWriter, r *http.Request, origins []string) {
	raw, ok := readOperatorPOST(w, r, origins, maxReviewFollowUpBodyBytes)
	if !ok {
		return
	}
	var body surfaceReviewFollowUpRequest
	dec := json.NewDecoder(bytes.NewReader(raw))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&body); err != nil {
		writeApprovalRefusal(w, http.StatusBadRequest, "BadRequest", "send JSON with episode and message")
		return
	}
	var extra any
	if err := dec.Decode(&extra); err != io.EOF {
		writeApprovalRefusal(w, http.StatusBadRequest, "BadRequest", "send a single JSON object")
		return
	}

	episodeOk := surface.EpisodeGrammar.MatchString(body.Episode)
	msg := sanitizeLiveNoteText(body.Message)
	messageOk := utf8.ValidString(body.Message) && !strings.ContainsRune(body.Message, 0) && msg != "" && len(msg) <= maxEpisodeNoteBytes
	refCountOk := len(body.EvidenceRefs) <= maxReviewFollowUpRefs
	refs, refsOk := validateReviewEvidenceRefs(body.EvidenceRefs)
	evDigest := strings.TrimSpace(body.EvidenceDigest)
	digestOk := evDigest == "" || approval.EvidenceDigestOk(evDigest)

	if refusal := approval.ChangeRequestRefusal(episodeOk, messageOk, refCountOk, refsOk, digestOk); refusal != "allow" {
		switch refusal {
		case "invalid_episode":
			writeApprovalRefusal(w, http.StatusBadRequest, "BadRequest", "expected a valid episode id")
		case "empty_message":
			writeApprovalRefusal(w, http.StatusBadRequest, "BadRequest", "change request message must be non-empty UTF-8 text within 4000 bytes")
		case "too_many_refs":
			writeApprovalRefusal(w, http.StatusBadRequest, "BadRequest", fmt.Sprintf("at most %d evidence references are allowed", maxReviewFollowUpRefs))
		case "invalid_ref":
			writeApprovalRefusal(w, http.StatusBadRequest, "BadRequest", "evidence reference must carry a valid id or path, optional canonical kind, and optional sha256 digest")
		case "invalid_digest":
			writeApprovalRefusal(w, http.StatusBadRequest, "BadRequest", "evidence_digest must be a valid sha256:<64hex> digest")
		default:
			writeApprovalRefusal(w, http.StatusBadRequest, "BadRequest", "change request refused: "+refusal)
		}
		return
	}

	if d.store == nil {
		writeApprovalRefusal(w, http.StatusServiceUnavailable, "Unavailable", "world store is unavailable")
		return
	}

	d.humanMu.Lock()
	defer d.humanMu.Unlock()

	ctx, cancel := context.WithTimeout(r.Context(), d.commitBudget)
	defer cancel()

	start, err := d.readEpisodeStart(ctx, body.Episode)
	if err != nil {
		d.approvalInternal(w, r, err)
		return
	}
	if start == nil || start.Episode != body.Episode || (d.follow != nil && !d.followOwnsRepo(start.Repo)) {
		writeApprovalRefusal(w, http.StatusNotFound, "NotFound", "no verified episode "+body.Episode)
		return
	}

	now := d.approveNow()
	elig, err := d.inspectFollowUpEligibility(ctx, start, now)
	if err != nil {
		d.approvalInternal(w, r, err)
		return
	}
	mode := approval.ChangeRequestDispatchMode(elig.sessionLive, body.Resume, elig.hasPreset, elig.hasAllowance)
	switch mode {
	case "refuse_no_preset":
		writeApprovalRefusal(w, http.StatusConflict, "NoPreset", "episode has no installed preset to resume; uncheck resume to record changes as a note")
		return
	case "refuse_no_allowance":
		why := elig.allowanceWhy
		if why == "" {
			why = fmt.Sprintf("no active standing allowance covers preset %q; grant one at /surface/repos", elig.preset)
		}
		writeApprovalRefusal(w, http.StatusForbidden, "AllowanceRequired", why)
		return
	}

	// Pre-validate launch env before persisting note if a resume launch was requested,
	// so missing Claude token fails closed without leaving an unexpected partial state.
	var launchEnv []string
	if mode == "note_and_resume" {
		launchEnv, err = d.launchEnv(presetAgent("", elig.presetRaw, elig.presetSHA256))
		if err != nil {
			writeApprovalRefusal(w, http.StatusConflict, "ClaudeTokenUnavailable", err.Error())
			return
		}
	}

	// Record the structured follow-up turn on the episode's immutable note chain.
	formattedNote := formatChangeRequestNoteMessage(msg, refs, evDigest)
	headName := episodeNotesHead(body.Episode)
	prev, _, err := d.store.GetRegistryHead(ctx, headName)
	if err != nil {
		d.approvalInternal(w, r, err)
		return
	}
	nowUTC := time.Unix(now, 0).UTC()
	note := episodeNote{
		Episode:        body.Episode,
		Message:        formattedNote,
		CreatedAt:      nowUTC.Format(time.RFC3339),
		Actor:          "human",
		Previous:       prev.String(),
		Kind:           "change_request",
		EvidenceDigest: evDigest,
		EvidenceRefs:   refs,
	}
	payload, err := json.Marshal(note)
	if err != nil {
		d.approvalInternal(w, r, err)
		return
	}
	obj := store.Object{
		Hash:          hashref.SumSHA256(payload),
		InterfaceHash: hashref.SumSHA256([]byte(EpisodeNoteV1)),
		SemanticID:    EpisodeNoteV1,
		Provenance:    episodeNoteProvenance,
		Payload:       payload,
	}
	if err := d.store.PutObject(ctx, obj); err != nil {
		d.approvalInternal(w, r, err)
		return
	}
	if err := d.store.CompareAndSetRegistryHead(ctx, headName, prev, obj.Hash); err != nil {
		if store.IsRegistryCASConflict(err) {
			writeApprovalRefusal(w, http.StatusConflict, "Conflict", "the episode note head changed while recording; try again")
			return
		}
		d.approvalInternal(w, r, err)
		return
	}

	entry := liveFeedEntry{
		ID:      "note:" + obj.Hash.Digest()[:16],
		Kind:    "note",
		Actor:   "human",
		At:      note.CreatedAt,
		Title:   "Requested changes",
		Summary: formattedNote,
		Status:  "recorded",
		Ref:     obj.Hash.String(),
		Detail:  formatChangeRequestNoteDetail(obj.Hash.String(), evDigest, len(refs)),
	}

	resp := surfaceReviewFollowUpResponse{
		Schema:           SurfaceReviewFollowUpSchema,
		Episode:          body.Episode,
		Mode:             mode,
		NoteRef:          obj.Hash.String(),
		EvidenceDigest:   evDigest,
		EvidenceRefCount: len(refs),
		Branch:           strings.TrimSpace(start.Branch),
		Entry:            entry,
	}

	if mode != "note_and_resume" {
		writeApprovalJSON(w, http.StatusCreated, resp)
		return
	}

	taskBrief := formatReviewFollowUpTaskBrief(start, obj.Hash.String(), msg, refs, evDigest)
	guardRes, guardErr := d.checkAndReserveEpisodeLaunch(ctx, elig.preset, "", taskBrief, now, false, "review-followup")
	if guardErr != nil {
		var dupErr *episodeguard.DuplicateError
		if errors.As(guardErr, &dupErr) {
			writeDuplicateEpisodeRefusal(w, dupErr)
			return
		}
		d.approvalInternal(w, r, guardErr)
		return
	}
	launched := false
	defer func() {
		if !launched {
			_ = guardRes.Release(now)
		}
	}()

	worldDir := filepath.Dir(filepath.Clean(d.cfg.DBPath))
	sessionsDir := filepath.Join(worldDir, "sessions")
	if err := os.MkdirAll(sessionsDir, 0o700); err != nil {
		d.approvalInternal(w, r, err)
		return
	}
	launchDir := filepath.Join(worldDir, "launch")
	if err := os.MkdirAll(launchDir, 0o700); err != nil {
		d.approvalInternal(w, r, err)
		return
	}

	tmpTask, err := os.CreateTemp(sessionsDir, "review-followup-*.task.md")
	if err != nil {
		d.approvalInternal(w, r, err)
		return
	}
	taskPath := tmpTask.Name()
	if err := tmpTask.Chmod(0o600); err != nil {
		_ = tmpTask.Close()
		_ = os.Remove(taskPath)
		d.approvalInternal(w, r, err)
		return
	}
	if _, err := io.WriteString(tmpTask, taskBrief); err != nil {
		_ = tmpTask.Close()
		_ = os.Remove(taskPath)
		d.approvalInternal(w, r, err)
		return
	}
	if err := tmpTask.Close(); err != nil {
		_ = os.Remove(taskPath)
		d.approvalInternal(w, r, err)
		return
	}

	var randSuffix [4]byte
	_, _ = rand.Read(randSuffix[:])
	logName := fmt.Sprintf("review-followup-%s-%s-%s.log",
		elig.preset,
		nowUTC.Format("20060102T150405Z"),
		hex.EncodeToString(randSuffix[:]),
	)
	logPath := filepath.Join(launchDir, logName)

	bin, err := os.Executable()
	if err != nil || strings.TrimSpace(bin) == "" {
		bin = "ailang-worldd"
	}
	args := []string{"run", elig.preset, "--headless", "--task", taskPath}
	if branch := strings.TrimSpace(start.Branch); branch != "" {
		args = append(args, "--branch", branch)
	}
	if guardRes.LaunchID != "" {
		args = append(args, "--launch-id", guardRes.LaunchID)
	}
	if d.presetsDir != "" {
		args = append(args, "--presets-dir", d.presetsDir)
	}
	if d.execProfilesDir != "" {
		args = append(args, "--exec-profiles-dir", d.execProfilesDir)
	}

	launcher := d.episodeLauncher
	if launcher == nil {
		launcher = defaultEpisodeLauncher
	}
	if err := launcher(episodeLaunchExec{
		Binary:   bin,
		Args:     args,
		Env:      launchEnv,
		LogPath:  logPath,
		TaskFile: taskPath,
		Preset:   elig.preset,
	}); err != nil {
		_ = os.Remove(taskPath)
		_ = guardRes.MarkFailed(err.Error(), now)
		launched = true
		d.approvalInternal(w, r, err)
		return
	}

	launched = true
	resp.LaunchID = guardRes.LaunchID
	resp.Preset = elig.preset
	writeApprovalJSON(w, http.StatusAccepted, resp)
}
