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
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/sunholo-data/ailang-world/host/agentrun"
	"github.com/sunholo-data/ailang-world/host/approval"
	"github.com/sunholo-data/ailang-world/host/assistantail"
	"github.com/sunholo-data/ailang-world/host/store"
)

const (
	// SurfaceEpisodeLaunchSchema is the response schema for POST /surface/episode-launch.
	SurfaceEpisodeLaunchSchema = "world/surface-episode-launch/v1"

	// DuplicateEpisodeRunningClass is the refusal error class returned when an
	// episode on the same preset with an identical task digest is still running.
	DuplicateEpisodeRunningClass = "DuplicateEpisodeRunning"

	maxEpisodeLaunchBodyBytes   = 64 * 1024 // 64 KiB
	maxEpisodeLaunchModelBytes  = 128
	pendingEpisodeLaunchWindowS = 60
)

type surfaceEpisodeLaunchRequest struct {
	Preset           string `json:"preset"`
	Task             string `json:"task"`
	Agent            string `json:"agent,omitempty"`
	Model            string `json:"model,omitempty"`
	ConfirmDuplicate bool   `json:"confirm_duplicate,omitempty"`
}

type duplicateEpisodeLaunchRefusal struct {
	V              int    `json:"v"`
	Error          string `json:"error"`
	Reason         string `json:"reason"`
	RunningEpisode string `json:"running_episode,omitempty"`
	Preset         string `json:"preset,omitempty"`
	TaskSHA256     string `json:"task_sha256,omitempty"`
}

type pendingEpisodeLaunch struct {
	Seq        uint64
	Preset     string
	TaskSHA256 string
	StartedAt  int64
}

type surfaceEpisodeLaunchResponse struct {
	Schema   string `json:"schema"`
	Status   string `json:"status"`
	Preset   string `json:"preset"`
	TaskFile string `json:"task_file"`
}

type episodeLaunchExec struct {
	Binary   string
	Args     []string
	Env      []string
	LogPath  string
	TaskFile string
	Preset   string
}

func defaultEpisodeLauncher(req episodeLaunchExec) error {
	logFile, err := os.OpenFile(req.LogPath, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o600)
	if err != nil {
		return fmt.Errorf("open launch log %s: %w", req.LogPath, err)
	}
	cmd, err := agentrun.StartDetached(req.Binary, req.Args, logFile, req.Env...)
	if err != nil {
		_ = logFile.Close()
		return fmt.Errorf("start episode launcher: %w", err)
	}
	_ = logFile.Close()
	go func() {
		_ = cmd.Wait()
	}()
	return nil
}

func isValidLaunchPresetName(name string) bool {
	if !safePresetNameRe.MatchString(name) {
		return false
	}
	if strings.Contains(name, "..") || strings.ContainsAny(name, `/\`) {
		return false
	}
	return filepath.Base(name) == name && filepath.IsLocal(name)
}

func isValidLaunchModel(model string) bool {
	if model == "" {
		return true
	}
	if len(model) > maxEpisodeLaunchModelBytes || !utf8.ValidString(model) {
		return false
	}
	if strings.HasPrefix(model, "-") {
		return false
	}
	for _, r := range model {
		if r == 0 || r < 0x20 || r == 0x7f {
			return false
		}
	}
	return true
}

func pendingEpisodeLaunchKey(preset, taskDigest string) string {
	return preset + "\x00" + taskDigest
}

// checkAndReserveEpisodeLaunch serializes duplicate detection and reservation
// across concurrent POST /surface/episode-launch requests so two near-simultaneous
// launches for the same preset + task digest cannot both slip past before the
// spawned child writes episode_starts.
func (d *Daemon) checkAndReserveEpisodeLaunch(
	ctx context.Context,
	preset, trimmedTask string,
	now int64,
	confirmDuplicate bool,
) (allowed bool, runningEpisode, taskDigest string, release func()) {
	fileDigest, rawDigest := surfaceTaskDigests(trimmedTask)
	key := pendingEpisodeLaunchKey(preset, fileDigest)

	d.episodeLaunchMu.Lock()
	defer d.episodeLaunchMu.Unlock()

	episodes, _, _ := d.collectAssistantEpisodes(ctx)

	// Prune expired pending launches or ones that have already materialized in
	// credentials.db (whether running or already ended).
	for k, p := range d.pendingEpisodeLaunches {
		if now-p.StartedAt > pendingEpisodeLaunchWindowS || p.StartedAt > now+5 {
			delete(d.pendingEpisodeLaunches, k)
			continue
		}
		for _, ep := range episodes {
			if ep.Preset != p.Preset {
				continue
			}
			epDigest := normalizeTaskDigest(ep.TaskSHA256)
			if epDigest == "" || (epDigest != p.TaskSHA256 && !(p.Preset == preset && p.TaskSHA256 == fileDigest && epDigest == rawDigest)) {
				continue
			}
			if ep.StartedAt != "" {
				if ts, err := time.Parse(time.RFC3339, ep.StartedAt); err == nil && ts.Unix() >= p.StartedAt-2 {
					delete(d.pendingEpisodeLaunches, k)
					break
				}
			}
		}
	}

	candidates := make([]assistantail.DuplicateCandidate, 0, len(episodes)+1)
	for _, ep := range episodes {
		candidates = append(candidates, assistantail.DuplicateCandidate{
			ID:         ep.ID,
			Preset:     ep.Preset,
			TaskSHA256: normalizeTaskDigest(ep.TaskSHA256),
			Status:     ep.Status,
		})
	}
	if p, ok := d.pendingEpisodeLaunches[key]; ok {
		candidates = append(candidates, assistantail.DuplicateCandidate{
			ID:         "",
			Preset:     p.Preset,
			TaskSHA256: p.TaskSHA256,
			Status:     "running",
		})
	}

	decision, _ := assistantail.EvaluateDuplicateLaunch(ctx, d.resolveAssistantAilangBin(), assistantail.DuplicateLaunchInput{
		Preset:           preset,
		TaskSHA256:       fileDigest,
		AltTaskSHA256:    rawDigest,
		ConfirmDuplicate: confirmDuplicate,
		Episodes:         candidates,
	})
	if !decision.Allowed {
		return false, decision.RunningEpisode, fileDigest, nil
	}

	if d.pendingEpisodeLaunches == nil {
		d.pendingEpisodeLaunches = make(map[string]pendingEpisodeLaunch)
	}
	d.pendingEpisodeLaunchSeq++
	seq := d.pendingEpisodeLaunchSeq
	d.pendingEpisodeLaunches[key] = pendingEpisodeLaunch{
		Seq:        seq,
		Preset:     preset,
		TaskSHA256: fileDigest,
		StartedAt:  now,
	}
	release = func() {
		d.episodeLaunchMu.Lock()
		defer d.episodeLaunchMu.Unlock()
		if cur, ok := d.pendingEpisodeLaunches[key]; ok && cur.Seq == seq {
			delete(d.pendingEpisodeLaunches, key)
		}
	}
	return true, "", fileDigest, release
}

// handleSurfaceEpisodeLaunch serves POST /surface/episode-launch behind approvalRoute.
// It validates the preset and active standing allowance, writes the task brief to
// <worldDir>/sessions/, and asynchronously spawns `ailang-worldd run <preset> --headless --task <file>`.
func (d *Daemon) handleSurfaceEpisodeLaunch(w http.ResponseWriter, r *http.Request, origins []string) {
	setSurfaceInputHeaders(w)
	if r.URL.RawQuery != "" {
		writeApprovalRefusal(w, http.StatusBadRequest, "BadRequest", unknownSurfaceKeyMessage)
		return
	}
	if len(r.Header.Values("Authorization")) != 0 || len(r.Header.Values("Cookie")) != 0 {
		writeApprovalRefusal(w, http.StatusForbidden, "Forbidden", "launch episodes without a session or cookie header")
		return
	}
	origin := r.Header.Values("Origin")
	if len(origin) != 1 || !allowedApprovalOrigin(r.Header.Get("Origin"), origins) {
		writeApprovalRefusal(w, http.StatusForbidden, "CrossOrigin", crossOriginReason(r.Header.Get("Origin")))
		return
	}
	fetch := r.Header.Values("Sec-Fetch-Site")
	if len(fetch) > 1 || !sameOriginFetch(r.Header.Get("Sec-Fetch-Site")) {
		writeApprovalRefusal(w, http.StatusForbidden, "CrossOrigin", "Sec-Fetch-Site must be same-origin when sent")
		return
	}
	if !jsonMediaType(r.Header.Get("Content-Type")) {
		writeApprovalRefusal(w, http.StatusUnsupportedMediaType, "UnsupportedMediaType", "the body must be application/json")
		return
	}

	raw, err := io.ReadAll(http.MaxBytesReader(w, r.Body, maxEpisodeLaunchBodyBytes))
	if err != nil {
		var tooLarge *http.MaxBytesError
		if errors.As(err, &tooLarge) {
			writeApprovalRefusal(w, http.StatusRequestEntityTooLarge, "TooLarge", fmt.Sprintf("the body is over %d bytes", maxEpisodeLaunchBodyBytes))
			return
		}
		writeApprovalRefusal(w, http.StatusBadRequest, "BadRequest", "could not read request body")
		return
	}

	dec := json.NewDecoder(strings.NewReader(string(raw)))
	dec.DisallowUnknownFields()
	var body surfaceEpisodeLaunchRequest
	if err := dec.Decode(&body); err != nil {
		writeApprovalRefusal(w, http.StatusBadRequest, "BadRequest", "invalid JSON body: "+err.Error())
		return
	}
	var trailing any
	if err := dec.Decode(&trailing); !errors.Is(err, io.EOF) {
		writeApprovalRefusal(w, http.StatusBadRequest, "BadRequest", "invalid JSON body: unexpected trailing data")
		return
	}

	preset := strings.TrimSpace(body.Preset)
	if !isValidLaunchPresetName(preset) {
		writeApprovalRefusal(w, http.StatusBadRequest, "BadRequest", "invalid preset name")
		return
	}
	task := strings.TrimSpace(body.Task)
	if task == "" {
		writeApprovalRefusal(w, http.StatusBadRequest, "BadRequest", "task brief is required")
		return
	}
	if !utf8.ValidString(task) || strings.ContainsRune(task, 0) {
		writeApprovalRefusal(w, http.StatusBadRequest, "BadRequest", "task brief must be valid UTF-8 without NUL bytes")
		return
	}
	agent := strings.TrimSpace(body.Agent)
	if agent != "" && !appLaunchAgentOk(agent) {
		writeApprovalRefusal(w, http.StatusBadRequest, "BadRequest", "agent must be agy, claude, or codex")
		return
	}
	model := strings.TrimSpace(body.Model)
	if !isValidLaunchModel(model) {
		writeApprovalRefusal(w, http.StatusBadRequest, "BadRequest", "invalid model override")
		return
	}

	if d.presetsDir == "" {
		writeApprovalRefusal(w, http.StatusConflict, "NoPresets", "presets directory is not configured")
		return
	}
	absPresetsDir, err := filepath.Abs(d.presetsDir)
	if err != nil {
		d.approvalInternal(w, r, err)
		return
	}
	presetPath := filepath.Join(absPresetsDir, preset+".json")
	rel, relErr := filepath.Rel(absPresetsDir, presetPath)
	if relErr != nil || !filepath.IsLocal(rel) || strings.HasPrefix(rel, "..") {
		writeApprovalRefusal(w, http.StatusBadRequest, "BadRequest", "invalid preset name")
		return
	}
	presetRaw, err := os.ReadFile(presetPath)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			writeApprovalRefusal(w, http.StatusNotFound, "NotFound", "preset "+preset+" not found")
			return
		}
		d.approvalInternal(w, r, err)
		return
	}
	var presetDoc struct {
		Name   string           `json:"name"`
		Repo   string           `json:"repo"`
		Grants []approval.Grant `json:"grants"`
	}
	if err := json.Unmarshal(presetRaw, &presetDoc); err != nil {
		writeApprovalRefusal(w, http.StatusBadRequest, "BadRequest", "preset JSON is malformed: "+err.Error())
		return
	}
	if strings.TrimSpace(presetDoc.Repo) == "" || len(presetDoc.Grants) == 0 {
		writeApprovalRefusal(w, http.StatusBadRequest, "BadRequest", "preset must declare repo and grants")
		return
	}
	presetSum := sha256.Sum256(presetRaw)
	presetSHA256 := hex.EncodeToString(presetSum[:])

	// Check active standing allowance and remaining daily budget before spawning.
	ctx, cancel := d.readCtx(r)
	defer cancel()
	ro, err := store.OpenCredentialsReadOnly(d.credentialsPath)
	if err != nil {
		d.approvalInternal(w, r, err)
		return
	}
	defer func() { _ = ro.Close() }()

	now := d.approveNow()
	al, ok, err := ro.GetActiveAllowance(ctx, preset)
	if err != nil {
		if isOlderStore(err) {
			ok = false
		} else {
			d.approvalInternal(w, r, err)
			return
		}
	}
	if !ok || al.RevokedAt != nil || now >= al.ExpiresAt {
		writeApprovalRefusal(
			w,
			http.StatusForbidden,
			"AllowanceRequired",
			fmt.Sprintf("no active standing allowance covers preset %q; grant one at /surface/repos before launching from the UI", preset),
		)
		return
	}
	if al.PresetSHA256 != "" && al.PresetSHA256 != presetSHA256 {
		writeApprovalRefusal(
			w,
			http.StatusForbidden,
			"AllowanceDrift",
			fmt.Sprintf("standing allowance for preset %q does not match the current preset file; renew it at /surface/repos", preset),
		)
		return
	}
	dayKey := approval.AllowanceDayKey(now)
	drawsToday, err := ro.CountAllowanceDraws(ctx, al.AllowanceID, dayKey)
	if err != nil && !isOlderStore(err) {
		d.approvalInternal(w, r, err)
		return
	}
	if al.MaxPerDay > 0 && drawsToday >= al.MaxPerDay {
		writeApprovalRefusal(
			w,
			http.StatusForbidden,
			"AllowanceExhausted",
			fmt.Sprintf("daily standing allowance for preset %q is exhausted (%d/%d used today); adjust or renew it at /surface/repos", preset, drawsToday, al.MaxPerDay),
		)
		return
	}
	_ = ro.Close()

	allowed, runningEp, taskDigest, releasePending := d.checkAndReserveEpisodeLaunch(ctx, preset, task, now, body.ConfirmDuplicate)
	if !allowed {
		reason := fmt.Sprintf("an episode for preset %q with the same task is already running", preset)
		if runningEp != "" {
			reason = fmt.Sprintf("episode %s for preset %q with the same task is already running", runningEp, preset)
		} else {
			reason = fmt.Sprintf("a launch for preset %q with the same task was just started and is already running", preset)
		}
		writeApprovalJSON(w, http.StatusConflict, duplicateEpisodeLaunchRefusal{
			V:              1,
			Error:          DuplicateEpisodeRunningClass,
			Reason:         reason,
			RunningEpisode: runningEp,
			Preset:         preset,
			TaskSHA256:     taskDigest,
		})
		return
	}
	launched := false
	defer func() {
		if !launched && releasePending != nil {
			releasePending()
		}
	}()

	env, tokenErr := d.launchEnv(presetAgent(agent, presetRaw, presetSHA256))
	if tokenErr != nil {
		writeApprovalRefusal(w, http.StatusConflict, "ClaudeTokenUnavailable", tokenErr.Error())
		return
	}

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

	tmpTask, err := os.CreateTemp(sessionsDir, "surface-launch-*.task.md")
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
	if _, err := io.WriteString(tmpTask, task+"\n"); err != nil {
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
	logName := fmt.Sprintf("launch-%s-%s-%s.log",
		preset,
		time.Unix(now, 0).UTC().Format("20060102T150405Z"),
		hex.EncodeToString(randSuffix[:]),
	)
	logPath := filepath.Join(launchDir, logName)

	bin, err := os.Executable()
	if err != nil || strings.TrimSpace(bin) == "" {
		bin = "ailang-worldd"
	}
	args := []string{"run", preset, "--headless", "--task", taskPath}
	if agent != "" {
		args = append(args, "--agent", agent)
	}
	if model != "" {
		args = append(args, "--model", model)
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
		Env:      env,
		LogPath:  logPath,
		TaskFile: taskPath,
		Preset:   preset,
	}); err != nil {
		_ = os.Remove(taskPath)
		d.approvalInternal(w, r, err)
		return
	}

	launched = true
	writeApprovalJSON(w, http.StatusAccepted, surfaceEpisodeLaunchResponse{
		Schema:   SurfaceEpisodeLaunchSchema,
		Status:   "launched",
		Preset:   preset,
		TaskFile: taskPath,
	})
}
