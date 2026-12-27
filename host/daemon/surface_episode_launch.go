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
	"github.com/sunholo-data/ailang-world/host/episodeguard"
	"github.com/sunholo-data/ailang-world/host/store"
)

const (
	// SurfaceEpisodeLaunchSchema is the response schema for POST /surface/episode-launch.
	SurfaceEpisodeLaunchSchema = "world/surface-episode-launch/v1"

	// SurfaceEpisodeLaunchesSchema is the response schema for GET /surface/episode-launches.json.
	SurfaceEpisodeLaunchesSchema = "world/surface-episode-launches/v1"

	// DuplicateEpisodeRunningClass is the refusal error class returned when an
	// episode on the same preset with an identical task digest is still running.
	DuplicateEpisodeRunningClass = "DuplicateEpisodeRunning"

	maxEpisodeLaunchBodyBytes  = 64 * 1024 // 64 KiB
	maxEpisodeLaunchModelBytes = 128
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

type surfaceEpisodeLaunchResponse struct {
	Schema     string `json:"schema"`
	Status     string `json:"status"`
	LaunchID   string `json:"launch_id"`
	Episode    string `json:"episode,omitempty"`
	Preset     string `json:"preset"`
	TaskFile   string `json:"task_file"`
	TaskSHA256 string `json:"task_sha256,omitempty"`
}

type surfaceEpisodeLaunchStatusItem struct {
	LaunchID   string `json:"launch_id"`
	EpisodeID  string `json:"episode_id,omitempty"`
	Preset     string `json:"preset"`
	TaskSHA256 string `json:"task_sha256,omitempty"`
	Source     string `json:"source,omitempty"`
	Status     string `json:"status"` // "launching" | "running" | "awaiting_review" | "finished" | "failed" | "unknown"
	Running    bool   `json:"running"`
	StartedAt  string `json:"started_at,omitempty"`
	EndedAt    string `json:"ended_at,omitempty"`
	Error      string `json:"error,omitempty"`
}

type surfaceEpisodeLaunchesResponse struct {
	Schema   string                           `json:"schema"`
	Now      int64                            `json:"now"`
	Launches []surfaceEpisodeLaunchStatusItem `json:"launches"`
	Episodes []AssistantEpisodeSummary        `json:"episodes"`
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

func (d *Daemon) episodeFinishReader() episodeguard.FinishReader {
	if d == nil || d.store == nil {
		return nil
	}
	return func(ctx context.Context, episode string) (bool, string, error) {
		fin, err := d.readEpisodeFinish(ctx, episode)
		if err != nil || fin == nil {
			return false, "", err
		}
		return true, strings.TrimSpace(fin.Outcome), nil
	}
}

// checkAndReserveEpisodeLaunch delegates duplicate detection and cross-process
// launch reservation to the single shared episodeguard package.
func (d *Daemon) checkAndReserveEpisodeLaunch(
	ctx context.Context,
	preset, episodeID, trimmedTask string,
	now int64,
	confirmDuplicate bool,
	source string,
) (episodeguard.Reservation, error) {
	fileDigest, rawDigest := episodeguard.TaskTextDigests(trimmedTask)
	check := d.episodeGuardCheck
	if check == nil {
		check = episodeguard.CheckAndReserve
	}
	return check(ctx, episodeguard.Request{
		CredentialsPath:  d.credentialsPath,
		WorldDBPath:      d.cfg.DBPath,
		AilangBin:        d.resolveAssistantAilangBin(),
		Preset:           preset,
		EpisodeID:        episodeID,
		TaskSHA256:       fileDigest,
		AltTaskSHA256:    rawDigest,
		ConfirmDuplicate: confirmDuplicate,
		Source:           source,
		Now:              now,
		Activity:         d.activity.episodeActivity,
		ReadFinish:       d.episodeFinishReader(),
	})
}

func (d *Daemon) checkEpisodeDuplicateOnly(ctx context.Context, preset, trimmedTask string, now int64) error {
	fileDigest, rawDigest := episodeguard.TaskTextDigests(trimmedTask)
	check := d.episodeGuardCheck
	if check == nil {
		check = episodeguard.CheckAndReserve
	}
	_, err := check(ctx, episodeguard.Request{
		CredentialsPath: d.credentialsPath,
		WorldDBPath:     d.cfg.DBPath,
		AilangBin:       d.resolveAssistantAilangBin(),
		Preset:          preset,
		TaskSHA256:      fileDigest,
		AltTaskSHA256:   rawDigest,
		DryRun:          true,
		Source:          "operator",
		Now:             now,
		Activity:        d.activity.episodeActivity,
		ReadFinish:      d.episodeFinishReader(),
	})
	return err
}

func writeDuplicateEpisodeRefusal(w http.ResponseWriter, dupErr *episodeguard.DuplicateError) {
	writeApprovalJSON(w, http.StatusConflict, duplicateEpisodeLaunchRefusal{
		V:              1,
		Error:          DuplicateEpisodeRunningClass,
		Reason:         dupErr.Error(),
		RunningEpisode: dupErr.RunningEpisode,
		Preset:         dupErr.Preset,
		TaskSHA256:     dupErr.TaskSHA256,
	})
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

	guardRes, guardErr := d.checkAndReserveEpisodeLaunch(ctx, preset, "", task, now, body.ConfirmDuplicate, "surface")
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
	if guardRes.LaunchID != "" {
		args = append(args, "--launch-id", guardRes.LaunchID)
	}
	if body.ConfirmDuplicate {
		args = append(args, "--confirm-duplicate")
	}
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
		_ = guardRes.MarkFailed(err.Error(), now)
		launched = true // already marked failed; don't overwrite with released
		d.approvalInternal(w, r, err)
		return
	}

	launched = true
	writeApprovalJSON(w, http.StatusAccepted, surfaceEpisodeLaunchResponse{
		Schema:     SurfaceEpisodeLaunchSchema,
		Status:     "launched",
		LaunchID:   guardRes.LaunchID,
		Preset:     preset,
		TaskFile:   taskPath,
		TaskSHA256: guardRes.TaskSHA256,
	})
}

// handleSurfaceEpisodeLaunches serves GET /surface/episode-launches.json behind
// approvalRoute. It returns server-owned status for every durable launch_id
// (resolving each to its real episode_id once materialized) alongside the
// classified episode list from the single AILANG status classifier.
func (d *Daemon) handleSurfaceEpisodeLaunches(w http.ResponseWriter, r *http.Request, _ []string) {
	setSurfaceInputHeaders(w)
	if r.URL.RawQuery != "" {
		writeApprovalRefusal(w, http.StatusBadRequest, "BadRequest", unknownSurfaceKeyMessage)
		return
	}
	if len(r.Header.Values("Authorization")) != 0 || len(r.Header.Values("Cookie")) != 0 {
		writeApprovalRefusal(w, http.StatusForbidden, "Forbidden", "episode launches endpoint does not accept cookies or authorization headers")
		return
	}

	ctx, cancel := d.readCtx(r)
	defer cancel()
	now := d.approveNow()

	episodes, _, _, err := d.collectAssistantEpisodesStrict(ctx)
	if err != nil {
		d.approvalInternal(w, r, err)
		return
	}
	epByID := make(map[string]AssistantEpisodeSummary, len(episodes))
	for _, ep := range episodes {
		epByID[ep.ID] = ep
	}

	records, err := episodeguard.ListLaunches(d.credentialsPath)
	if err != nil {
		d.approvalInternal(w, r, err)
		return
	}

	items := make([]surfaceEpisodeLaunchStatusItem, 0, len(records))
	for _, rec := range records {
		if rec.State == "released" {
			continue
		}
		item := surfaceEpisodeLaunchStatusItem{
			LaunchID:   rec.LaunchID,
			EpisodeID:  rec.EpisodeID,
			Preset:     rec.Preset,
			TaskSHA256: rec.TaskSHA256,
			Source:     rec.Source,
			StartedAt:  time.Unix(rec.StartedAt, 0).UTC().Format(time.RFC3339),
			Error:      rec.Error,
		}

		// Resolve to a real episode either by bound EpisodeID or by exact
		// preset + exact task digest started at/after the launch timestamp
		// (never by preset prefix).
		var matched *AssistantEpisodeSummary
		if rec.EpisodeID != "" {
			if ep, ok := epByID[rec.EpisodeID]; ok {
				cp := ep
				matched = &cp
			}
		} else if rec.State == "launching" {
			for i := range episodes {
				ep := episodes[i]
				if ep.Preset != rec.Preset || ep.TaskSHA256 == "" {
					continue
				}
				epDigest := episodeguard.NormalizeDigest(ep.TaskSHA256)
				if epDigest != rec.TaskSHA256 && (rec.AltTaskSHA256 == "" || epDigest != rec.AltTaskSHA256) {
					continue
				}
				if ts, parseErr := time.Parse(time.RFC3339, ep.StartedAt); parseErr == nil && ts.Unix() >= rec.StartedAt-2 {
					cp := ep
					matched = &cp
					_ = episodeguard.BindEpisode(d.credentialsPath, rec.LaunchID, ep.ID, ep.Status == "running", now)
					break
				}
			}
		}

		switch {
		case matched != nil:
			item.EpisodeID = matched.ID
			item.Status = matched.Status
			item.Running = matched.Status == "running"
			if matched.StartedAt != "" {
				item.StartedAt = matched.StartedAt
			}
			item.EndedAt = matched.EndedAt
			// During the brief startup handoff between session mint and
			// BeginEpisodeLaunch, an episode's status is "unknown" while its
			// launch record is still "launching" inside the startup window.
			if rec.State == "launching" && matched.Status == "unknown" && now-rec.StartedAt <= episodeguard.PendingWindowSeconds {
				item.Status = "launching"
				item.Running = true
			}
		case rec.State == "failed":
			item.Status = "failed"
			item.Running = false
		case rec.State == "launching":
			if now-rec.StartedAt <= episodeguard.PendingWindowSeconds {
				item.Status = "launching"
				item.Running = true
			} else {
				item.Status = "failed"
				item.Running = false
				if item.Error == "" {
					item.Error = "launch did not materialize"
				}
			}
		default:
			item.Status = "unknown"
			item.Running = false
		}
		items = append(items, item)
	}

	writeApprovalJSON(w, http.StatusOK, surfaceEpisodeLaunchesResponse{
		Schema:   SurfaceEpisodeLaunchesSchema,
		Now:      now,
		Launches: items,
		Episodes: episodes,
	})
}
