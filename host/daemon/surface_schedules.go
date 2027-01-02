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
	"math"
	"net/http"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"sort"
	"strconv"
	"strings"
	"sync"
	"syscall"
	"time"
	"unicode/utf8"

	"github.com/sunholo-data/ailang-world/host/approval"
	"github.com/sunholo-data/ailang-world/host/assistantail"
	"github.com/sunholo-data/ailang-world/host/broker"
	"github.com/sunholo-data/ailang-world/host/cloudrunner"
	"github.com/sunholo-data/ailang-world/host/episodeguard"
	"github.com/sunholo-data/ailang-world/host/schedule"
	"github.com/sunholo-data/ailang-world/host/store"
	"github.com/sunholo-data/ailang-world/host/surface"
	"github.com/sunholo-data/ailang-world/host/toolprobe"
)

const (
	// SurfaceSchedulesSchema is the response schema for GET /surface/schedules.json.
	SurfaceSchedulesSchema = "world/surface-schedules/v1"

	maxSchedulesPostBytes   = 64 * 1024 // 64 KiB
	schedulerTickInterval   = 30 * time.Second
	maxLocalLaunchesPerTick = 1
)

type earlyEndWait struct {
	Episode   string `json:"-"`
	Reason    string `json:"reason"`
	SinceUnix int64  `json:"since_unix"`
}

type surfaceScheduleItem struct {
	EarlyEndWait          *earlyEndWait                `json:"early_end_wait,omitempty"`
	Blocked               schedule.BlockState          `json:"blocked,omitzero"`
	Spec                  approval.ScheduleSpec        `json:"spec"`
	Paused                bool                         `json:"paused"`
	PauseReason           string                       `json:"pause_reason,omitempty"`
	Breaker               approval.CircuitBreakerState `json:"breaker"`
	ActiveEpisode         string                       `json:"active_episode,omitempty"`
	AwaitingReviewEpisode string                       `json:"awaiting_review_episode,omitempty"`
	LastRunAtUnix         int64                        `json:"last_run_at_unix,omitempty"`
	LastOutcome           string                       `json:"last_outcome,omitempty"`
	NextRunAtUnix         int64                        `json:"next_run_at_unix,omitempty"`
	LastMissionCommit     string                       `json:"last_mission_commit,omitempty"`
	LastDeliveryStatus    string                       `json:"last_delivery_status,omitempty"`
	LastPRNumber          int                          `json:"last_pr_number,omitempty"`
	LastPRURL             string                       `json:"last_pr_url,omitempty"`
	LastDeliveryNote      string                       `json:"last_delivery_note,omitempty"`
	LastSignalTag         string                       `json:"last_signal_tag,omitempty"`
	LastSignalTier        string                       `json:"last_signal_tier,omitempty"`
	LastSignalEpisode     string                       `json:"last_signal_episode,omitempty"`
	LastSignalSummary     string                       `json:"last_signal_summary,omitempty"`
	LastWorldReport       *schedule.WorldReportSummary `json:"last_world_report,omitempty"`
	RunnerKind            string                       `json:"runner_kind"`
	CloudJob              string                       `json:"cloud_job,omitempty"`
	CloudExecution        string                       `json:"cloud_execution,omitempty"`
	Usage                 approval.QuotaUsage          `json:"usage"`
	Autonomy              schedule.AutonomySummary     `json:"autonomy"`
}

type surfaceSchedulesResponse struct {
	Schema            string                `json:"schema"`
	Now               int64                 `json:"now"`
	CloudCostTodayUSD float64               `json:"cloud_cost_today_usd,omitempty"`
	CloudCostWeekUSD  float64               `json:"cloud_cost_week_usd,omitempty"`
	Schedules         []surfaceScheduleItem `json:"schedules"`
}

type surfaceSchedulesPostBody struct {
	V                int                    `json:"v,omitempty"`
	Action           string                 `json:"action"`
	ID               string                 `json:"id,omitempty"`
	Reason           string                 `json:"reason,omitempty"`
	Spec             *approval.ScheduleSpec `json:"spec,omitempty"`
	ConfirmDuplicate bool                   `json:"confirm_duplicate,omitempty"`
}

func (d *Daemon) schedulesPath() string {
	if strings.TrimSpace(d.cfg.DBPath) == "" {
		return ""
	}
	return filepath.Join(filepath.Dir(filepath.Clean(d.cfg.DBPath)), "schedules.json")
}

func (d *Daemon) scheduleStore() (*schedule.Store, error) {
	d.schedulerMu.Lock()
	defer d.schedulerMu.Unlock()
	if d.schedules != nil {
		return d.schedules, nil
	}
	path := d.schedulesPath()
	if path == "" {
		return nil, errors.New("schedules store path is not configured")
	}
	st, err := schedule.Open(path)
	if err != nil {
		return nil, err
	}
	d.schedules = st
	return st, nil
}

func (d *Daemon) startScheduler(ctx context.Context) {
	d.schedulerMu.Lock()
	if d.schedules == nil || d.schedulerCancel != nil {
		d.schedulerMu.Unlock()
		return
	}
	loopCtx, cancel := context.WithCancel(ctx)
	done := make(chan struct{})
	d.schedulerCancel = cancel
	d.schedulerDone = done
	d.schedulerMu.Unlock()

	go func() {
		defer close(done)
		ticker := time.NewTicker(schedulerTickInterval)
		defer ticker.Stop()
		for {
			select {
			case <-loopCtx.Done():
				return
			case <-ticker.C:
				now := time.Unix(d.approveNow(), 0).UTC()
				d.runSchedulerTick(loopCtx, now)
			}
		}
	}()
}

func (d *Daemon) stopScheduler() {
	d.schedulerMu.Lock()
	cancel, done := d.schedulerCancel, d.schedulerDone
	d.schedulerCancel = nil
	d.schedulerDone = nil
	d.schedulerMu.Unlock()
	if cancel == nil {
		return
	}
	cancel()
	if done == nil {
		return
	}
	timer := time.NewTimer(2 * time.Second)
	defer timer.Stop()
	select {
	case <-done:
	case <-timer.C:
		fmt.Fprintln(d.errLog, "ailang-worldd: scheduler loop did not stop within 2s")
	}
}

func (d *Daemon) readSchedulePreset(preset string) ([]byte, string) {
	if d.presetsDir == "" || !isValidLaunchPresetName(preset) {
		return nil, ""
	}
	absPresetsDir, err := filepath.Abs(d.presetsDir)
	if err != nil {
		return nil, ""
	}
	presetPath := filepath.Join(absPresetsDir, preset+".json")
	rel, err := filepath.Rel(absPresetsDir, presetPath)
	if err != nil || !filepath.IsLocal(rel) || strings.HasPrefix(rel, "..") {
		return nil, ""
	}
	raw, err := os.ReadFile(presetPath)
	if err != nil {
		return nil, ""
	}
	sum := sha256.Sum256(raw)
	return raw, hex.EncodeToString(sum[:])
}

func (d *Daemon) presetSHA256(preset string) string {
	_, sha := d.readSchedulePreset(preset)
	return sha
}

func presetAgent(override string, raw []byte, sha string) string {
	if agent := strings.TrimSpace(override); agent != "" {
		return agent
	}
	// Guard callers against mismatched bytes and digest. The launcher checks later file changes.
	sum := sha256.Sum256(raw)
	if raw == nil || hex.EncodeToString(sum[:]) != sha {
		return ""
	}
	var doc struct {
		Agent string `json:"agent"`
	}
	if json.Unmarshal(raw, &doc) != nil || !appLaunchAgentOk(doc.Agent) {
		return ""
	}
	return doc.Agent
}

func presetModel(raw []byte, sha string) string {
	sum := sha256.Sum256(raw)
	if raw == nil || hex.EncodeToString(sum[:]) != sha {
		return ""
	}
	var doc struct {
		Model string `json:"model"`
	}
	if json.Unmarshal(raw, &doc) != nil {
		return ""
	}
	return strings.TrimSpace(doc.Model)
}

func presetProfile(raw []byte) string {
	var doc struct {
		Profile string `json:"profile"`
	}
	if json.Unmarshal(raw, &doc) != nil || !broker.ExecProjectOk(doc.Profile) {
		return ""
	}
	return doc.Profile
}

func (d *Daemon) execProfileLeftOut(project string) bool {
	_, excluded := d.workspace.healthProfiles()
	return slices.ContainsFunc(excluded, func(x HealthExecExclusion) bool { return x.Project == project })
}

// schedulerLaunchGraceSeconds is the startup window after RecordStart during
// which a freshly spawned `ailang-worldd run` may not yet have minted its
// session row in credentials.db. After this window, 0 minted sessions means the
// launch crashed before minting and must be reconciled as failed.
const schedulerLaunchGraceSeconds int64 = 120

const schedulerUnreadLimitSeconds int64 = approval.AllowanceMaxTTLSeconds + 30*60

func (d *Daemon) episodeSessionState(ctx context.Context, episodeID string, nowUnix int64) (live, everMinted bool, last *store.EpisodeLaunch, operator bool, err error) {
	if episodeID == "" || d.credentialsPath == "" {
		return false, false, nil, false, errors.New("episode state unavailable")
	}
	readCtx := ctx
	var cancel context.CancelFunc
	if _, hasDeadline := readCtx.Deadline(); !hasDeadline {
		deadline := d.readDeadline
		if deadline <= 0 {
			deadline = readDeadline
		}
		readCtx, cancel = context.WithTimeout(readCtx, deadline)
		defer cancel()
	}
	ro, err := store.OpenCredentialsReadOnlyContext(readCtx, d.credentialsPath)
	if err != nil {
		return false, false, nil, false, err
	}
	defer func() { _ = ro.Close() }()

	rows, err := ro.ListEpisodeSessions(readCtx, episodeID)
	if err != nil {
		return false, false, nil, false, err
	}
	everMinted = len(rows) > 0
	for _, r := range rows {
		if r.ExpiresAt > nowUnix {
			return true, true, nil, false, nil
		}
	}
	start, err := ro.EpisodeStart(readCtx, episodeID)
	if err != nil {
		return false, false, nil, false, err
	}
	if start != nil && len(start.Launches) > 0 {
		last = &start.Launches[len(start.Launches)-1]
	}
	if d.store == nil {
		return false, everMinted, last, false, errors.New("episode finish store unavailable")
	}
	fin, err := d.readEpisodeFinish(readCtx, episodeID)
	return false, everMinted, last, fin != nil, err
}

type earlyEndState struct {
	openLock func(string, string) (*store.OperatorEpisodeLock, error)
	waits    map[string]earlyEndWait // protected by schedulerMu
}

// probeEpisodeEnd returns a proof and its release function only while both
// the operator lock and the request admission guard are held.
func (d *Daemon) probeEpisodeEnd(ctx context.Context, ep string, now time.Time) (last *store.EpisodeLaunch, release func(), why string) {
	openLock := d.earlyEnd.openLock
	if openLock == nil {
		openLock = store.OpenOperatorEpisodeLock
	}
	lock, lockErr := openLock(d.credentialsPath, ep)
	if errors.Is(lockErr, syscall.EWOULDBLOCK) {
		return nil, nil, "lock_held"
	}
	if lockErr != nil {
		return nil, nil, "lock_error"
	}
	defer func() {
		if release == nil {
			_ = lock.Close()
		}
	}()
	deadline := d.readDeadline
	if deadline <= 0 {
		deadline = readDeadline
	}
	readCtx, cancel := context.WithTimeout(ctx, deadline)
	defer cancel()
	ro, readErr := store.OpenCredentialsReadOnlyContext(readCtx, d.credentialsPath)
	if readErr != nil {
		return nil, nil, "read_error"
	}
	defer ro.Close()
	start, readErr := ro.EpisodeStart(readCtx, ep)
	if readErr != nil {
		return nil, nil, "read_error"
	}
	if start == nil || start.LaunchesStarted == 0 {
		return nil, nil, "count_absent"
	}
	if start.LaunchesStarted < len(start.Launches) {
		return nil, nil, "read_error"
	}
	if start.LaunchesStarted > len(start.Launches) {
		return nil, nil, "count_ahead"
	}
	if len(start.Resumes) != 0 {
		return nil, nil, "resumed"
	}
	if slices.ContainsFunc(start.Launches, func(l store.EpisodeLaunch) bool { return l.ExitUnproven }) {
		return nil, nil, "exit_unproven"
	}
	last = &start.Launches[len(start.Launches)-1]
	ended, err := time.Parse(time.RFC3339, last.EndedAt)
	if err != nil || d.store == nil {
		return nil, nil, "read_error"
	}
	fin, err := d.readEpisodeFinish(readCtx, ep)
	if err != nil {
		return nil, nil, "read_error"
	}
	if fin != nil {
		return nil, nil, "finish_record_present"
	}
	if !filepath.IsAbs(last.Transcript) || filepath.Base(last.Transcript) != ep+".transcript.jsonl" {
		return nil, nil, "read_error"
	}
	marker := filepath.Join(filepath.Dir(last.Transcript), ep+".launch.lock")
	_, err = os.Lstat(marker)
	if err == nil {
		return nil, nil, "launch_lock_left"
	}
	if !errors.Is(err, os.ErrNotExist) || readCtx.Err() != nil {
		return nil, nil, "read_error"
	}
	reopen, why := d.activity.closeQuietEpisode(ep, now, ended, start.LaunchesStarted, len(start.Launches))
	if reopen == nil {
		return nil, nil, why
	}
	return last, sync.OnceFunc(func() { reopen(); _ = lock.Close() }), ""
}

func (d *Daemon) checkStandingAllowanceForPreset(ctx context.Context, preset, presetSHA string, nowUnix int64) (status int, class, reason string, ok bool) {
	if d.credentialsPath == "" {
		return http.StatusForbidden, "AllowanceRequired", fmt.Sprintf("no active standing allowance covers preset %q", preset), false
	}
	readCtx := ctx
	var cancel context.CancelFunc
	if _, hasDeadline := readCtx.Deadline(); !hasDeadline {
		deadline := d.readDeadline
		if deadline <= 0 {
			deadline = readDeadline
		}
		readCtx, cancel = context.WithTimeout(readCtx, deadline)
		defer cancel()
	}
	ro, err := store.OpenCredentialsReadOnly(d.credentialsPath)
	if err != nil {
		return http.StatusInternalServerError, "Internal", err.Error(), false
	}
	defer func() { _ = ro.Close() }()

	al, found, err := ro.GetActiveAllowance(readCtx, preset)
	if err != nil {
		if isOlderStore(err) {
			found = false
		} else {
			return http.StatusInternalServerError, "Internal", err.Error(), false
		}
	}
	if !found || al.RevokedAt != nil || nowUnix >= al.ExpiresAt {
		return http.StatusForbidden, "AllowanceRequired",
			fmt.Sprintf("no active standing allowance covers preset %q; grant one at /surface/repos", preset), false
	}
	if al.PresetSHA256 != "" && presetSHA != "" && al.PresetSHA256 != presetSHA {
		return http.StatusForbidden, "AllowanceDrift",
			fmt.Sprintf("standing allowance for preset %q does not match the current preset file; renew it at /surface/repos", preset), false
	}
	dayKey := approval.AllowanceDayKey(nowUnix)
	drawsToday, err := ro.CountAllowanceDraws(readCtx, al.AllowanceID, dayKey)
	if err != nil && !isOlderStore(err) {
		return http.StatusInternalServerError, "Internal", err.Error(), false
	}
	if al.MaxPerDay > 0 && drawsToday >= al.MaxPerDay {
		return http.StatusForbidden, "AllowanceExhausted",
			fmt.Sprintf("daily standing allowance for preset %q is exhausted (%d/%d used today); adjust or renew it at /surface/repos", preset, drawsToday, al.MaxPerDay), false
	}
	return http.StatusOK, "", "", true
}

func scheduleTargetsSurfaceUI(spec approval.ScheduleSpec) bool {
	if strings.TrimSpace(spec.ID) == "world-ui-polish" {
		return true
	}
	for _, p := range spec.DeliveryGuardrails.AllowedPaths {
		if strings.HasPrefix(strings.TrimSpace(p), "host/surfacepage") {
			return true
		}
	}
	return false
}

func (d *Daemon) spawnScheduledEpisode(ctx context.Context, rec schedule.ScheduleRecord, now time.Time) (episodeID, taskPath string, err error) {
	raw, sha := d.readSchedulePreset(rec.Spec.Preset)
	env, err := d.launchEnv(presetAgent(rec.Spec.Agent, raw, sha))
	if err != nil {
		return "", "", err
	}
	return d.spawnScheduledEpisodeWithPreset(ctx, rec, rec.Spec.Preset, now, env)
}

func (d *Daemon) spawnScheduledEpisodeWithPreset(ctx context.Context, rec schedule.ScheduleRecord, presetOverride string, now time.Time, env []string) (episodeID, taskPath string, err error) {
	return d.spawnScheduledEpisodeWithOptions(ctx, rec, presetOverride, now, env, false)
}

func (d *Daemon) spawnScheduledEpisodeWithOptions(ctx context.Context, rec schedule.ScheduleRecord, presetOverride string, now time.Time, env []string, confirmDuplicate bool) (episodeID, taskPath string, err error) {
	spec := rec.Spec
	preset := strings.TrimSpace(presetOverride)
	if preset == "" {
		preset = strings.TrimSpace(spec.Preset)
	}
	if !isValidLaunchPresetName(preset) {
		return "", "", fmt.Errorf("invalid preset name %q", preset)
	}
	task := strings.TrimSpace(spec.Task)
	if task == "" || !utf8.ValidString(task) || strings.ContainsRune(task, 0) {
		return "", "", errors.New("invalid task brief")
	}
	var assignedUINoteIDs []string
	if scheduleTargetsSurfaceUI(spec) {
		// Held until the notes are claimed, so two launches cannot pick the same one.
		d.uiNoteAssignMu.Lock()
		defer d.uiNoteAssignMu.Unlock()
		var feedbackSection string
		feedbackSection, assignedUINoteIDs, err = d.actionableUIFeedbackForPrompt(ctx, now)
		if err != nil {
			return "", "", err
		}
		if feedbackSection != "" {
			task = task + "\n\n" + feedbackSection
		}
	}
	agent := strings.TrimSpace(spec.Agent)
	if agent != "" && !appLaunchAgentOk(agent) {
		return "", "", fmt.Errorf("invalid agent %q", agent)
	}
	model := strings.TrimSpace(spec.Model)
	if !isValidLaunchModel(model) {
		return "", "", fmt.Errorf("invalid model %q", model)
	}

	nowUTC := now.UTC()
	var randSuffix [4]byte
	_, _ = rand.Read(randSuffix[:])
	randHex := hex.EncodeToString(randSuffix[:])
	episodeID = fmt.Sprintf("sched-%s-%s", nowUTC.Format("20060102t150405z"), randHex)

	// Shared duplicate-launch guard: runs BEFORE writing any task file,
	// claiming UI notes, spawning, drawing allowance, or creating a worktree.
	guardRes, guardErr := d.checkAndReserveEpisodeLaunch(ctx, preset, episodeID, task, nowUTC.Unix(), confirmDuplicate, "schedule")
	if guardErr != nil {
		return "", "", guardErr
	}
	launched := false
	defer func() {
		if !launched {
			_ = guardRes.Release(nowUTC.Unix())
		}
	}()

	if err := d.claimUINotes(episodeID, preset, assignedUINoteIDs, nowUTC); err != nil {
		return "", "", err
	}
	claimant := episodeID // a failed return clears the named result
	defer func() {
		if err != nil {
			_ = d.releaseUINoteClaims(claimant)
		}
	}()

	worldDir := filepath.Dir(filepath.Clean(d.cfg.DBPath))
	sessionsDir := filepath.Join(worldDir, "sessions")
	if err := os.MkdirAll(sessionsDir, 0o700); err != nil {
		return "", "", err
	}
	launchDir := filepath.Join(worldDir, "launch")
	if err := os.MkdirAll(launchDir, 0o700); err != nil {
		return "", "", err
	}

	tmpTask, err := os.CreateTemp(sessionsDir, "sched-launch-*.task.md")
	if err != nil {
		return "", "", err
	}
	taskPath = tmpTask.Name()
	if err := tmpTask.Chmod(0o600); err != nil {
		_ = tmpTask.Close()
		_ = os.Remove(taskPath)
		return "", "", err
	}
	if _, err := io.WriteString(tmpTask, task+"\n"); err != nil {
		_ = tmpTask.Close()
		_ = os.Remove(taskPath)
		return "", "", err
	}
	if err := tmpTask.Close(); err != nil {
		_ = os.Remove(taskPath)
		return "", "", err
	}

	logName := fmt.Sprintf("sched-%s-%s-%s.log",
		preset,
		nowUTC.Format("20060102T150405Z"),
		randHex,
	)
	logPath := filepath.Join(launchDir, logName)

	bin, err := os.Executable()
	if err != nil || strings.TrimSpace(bin) == "" {
		bin = "ailang-worldd"
	}
	args := []string{"run", preset, "--headless", "--episode", episodeID, "--task", taskPath}
	if guardRes.LaunchID != "" {
		args = append(args, "--launch-id", guardRes.LaunchID)
	}
	if confirmDuplicate {
		args = append(args, "--confirm-duplicate")
	}
	if effectiveBranchMode(spec) == approval.BranchModeContinue {
		missionBranch := missionBranchForSpec(spec)
		if d.missionBranchExists(ctx, rec, missionBranch) {
			args = append(args, "--branch", missionBranch)
		}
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
		_ = guardRes.MarkFailed(err.Error(), nowUTC.Unix())
		launched = true
		return "", "", err
	}
	launched = true
	return episodeID, taskPath, nil
}

func (d *Daemon) episodeWorktreeDir(episodeID string) string {
	if d == nil || episodeID == "" || !surface.EpisodeGrammar.MatchString(episodeID) {
		return ""
	}
	root := strings.TrimSpace(d.workspace.root)
	if root == "" {
		root = strings.TrimSpace(d.cfg.WorkspaceRoot)
	}
	if root == "" {
		return ""
	}
	return filepath.Join(root, episodeID)
}

func (d *Daemon) isEpisodeFinished(ctx context.Context, episodeID string) bool {
	if d == nil || d.store == nil || episodeID == "" {
		return false
	}
	readCtx := ctx
	var cancel context.CancelFunc
	if _, hasDeadline := readCtx.Deadline(); !hasDeadline {
		deadline := d.readDeadline
		if deadline <= 0 {
			deadline = readDeadline
		}
		readCtx, cancel = context.WithTimeout(readCtx, deadline)
		defer cancel()
	}
	fin, err := d.readEpisodeFinish(readCtx, episodeID)
	return err == nil && fin != nil
}

// isEpisodeFinishedOrCleaned reports whether an episode previously flagged as
// awaiting review has been recorded as finished in the store or had its
// worktree directory removed from disk.
func (d *Daemon) isEpisodeFinishedOrCleaned(ctx context.Context, episodeID string) bool {
	if episodeID == "" {
		return true
	}
	if d.isEpisodeFinished(ctx, episodeID) {
		return true
	}
	if wtDir := d.episodeWorktreeDir(episodeID); wtDir != "" {
		if _, err := os.Stat(wtDir); errors.Is(err, os.ErrNotExist) {
			return true
		}
	}
	return false
}

// episodeHasPendingReview reports whether a completed scheduled episode
// produced changes (or left an uncleaned worktree on disk) that have not yet
// been finished by an operator.
func (d *Daemon) episodeHasPendingReview(ctx context.Context, episodeID string) bool {
	if d == nil || episodeID == "" {
		return false
	}
	if d.isEpisodeFinished(ctx, episodeID) {
		return false
	}
	hasWrites := false
	if d.intents != nil && d.reads != nil {
		readCtx := ctx
		var cancel context.CancelFunc
		if _, hasDeadline := readCtx.Deadline(); !hasDeadline {
			deadline := d.readDeadline
			if deadline <= 0 {
				deadline = readDeadline
			}
			readCtx, cancel = context.WithTimeout(readCtx, deadline)
			defer cancel()
		}
		if rep, found, err := d.episodeReport(readCtx, episodeID); err == nil && found {
			if rep.Finish != nil {
				return false
			}
			if len(rep.Writes.Written) > 0 || len(rep.Writes.Produced) > 0 {
				hasWrites = true
			}
		}
	}
	if wtDir := d.episodeWorktreeDir(episodeID); wtDir != "" {
		info, err := os.Stat(wtDir)
		if err != nil {
			return false
		}
		if info.IsDir() {
			return true
		}
	}
	return hasWrites
}

// logScheduleRefusal tracks distinct diagnostics independently of durable blocks.
func (d *Daemon) logScheduleRefusal(id, lineType, message, reason string) {
	key := lineType + " " + id
	if message == "" {
		delete(d.schedulerLogReasons, key)
		return
	}
	if d.schedulerLogReasons[key] != reason {
		if d.schedulerLogReasons == nil {
			d.schedulerLogReasons = make(map[string]string)
		}
		d.schedulerLogReasons[key] = reason
		fmt.Fprintln(d.errLog, message)
	}
}

// scheduleBlockErrorKey excludes volatile paths from filesystem diagnostics.
func scheduleBlockErrorKey(err error) string {
	var path *os.PathError
	var link *os.LinkError
	var call *os.SyscallError
	var errno syscall.Errno
	switch {
	case errors.As(err, &errno):
		return errno.Error()
	case errors.As(err, &path):
		return scheduleBlockErrorKey(errors.Unwrap(path))
	case errors.As(err, &link):
		return scheduleBlockErrorKey(errors.Unwrap(link))
	case errors.As(err, &call):
		return scheduleBlockErrorKey(errors.Unwrap(call))
	default:
		return err.Error()
	}
}

// noteEarlyEnd is called by the scheduler tick. It keeps only the current
// episode's reason in memory, and reports changes through the tick's deduper.
func (d *Daemon) noteEarlyEnd(id, ep, why string, now int64) {
	d.schedulerMu.Lock()
	if why == "" {
		delete(d.earlyEnd.waits, id)
	} else if prev := d.earlyEnd.waits[id]; prev.Episode != ep || prev.Reason != why {
		if d.earlyEnd.waits == nil {
			d.earlyEnd.waits = make(map[string]earlyEndWait)
		}
		d.earlyEnd.waits[id] = earlyEndWait{Episode: ep, Reason: why, SinceUnix: now}
	}
	d.schedulerMu.Unlock()
	if why == "" {
		d.logScheduleRefusal(id, "early end", "", "")
	} else {
		d.logScheduleRefusal(id, "early end", fmt.Sprintf("ailang-worldd: scheduler %s episode %s waiting: %s", id, ep, why), ep+"/"+why)
	}
}

func (d *Daemon) forgetScheduleRefusals(id string) {
	d.noteEarlyEnd(id, "", "", 0)
	d.forgetScheduleBriefSignal(id)
	d.logScheduleRefusal(id, "not evaluated", "", "")
	d.logScheduleRefusal(id, "record block failed", "", "")
	d.logScheduleRefusal(id, "episode unread", "", "")
}

func (d *Daemon) recordScheduleBlock(ctx context.Context, rec schedule.ScheduleRecord, kind, detail string, now time.Time) bool {
	if ctx.Err() != nil {
		return false
	}
	if rec.Paused || rec.Spec.TriggerKind == approval.TriggerEvent || !schedule.ScheduleOverdue(rec.NextRunAtUnix, now.Unix()) || kind == "paused" || kind == "event" || kind == "not_due" {
		kind, detail = "", ""
	}
	changed, err := d.schedules.SetBlocked(rec.Spec.ID, kind, detail, now)
	if errors.Is(err, schedule.ErrNotFound) {
		d.forgetScheduleRefusals(rec.Spec.ID)
		return false
	}
	if err != nil {
		d.logScheduleRefusal(rec.Spec.ID, "record block failed", fmt.Sprintf("ailang-worldd: scheduler record block %s failed: %v", rec.Spec.ID, err), scheduleBlockErrorKey(err))
		return false
	}
	d.logScheduleRefusal(rec.Spec.ID, "record block failed", "", "")
	if changed && kind != "" {
		suffix := ""
		if kind == "awaiting_review" && rec.LastPRURL != "" {
			switch rec.LastDeliveryStatus {
			case "draft_pr", "downgraded_to_draft", "awaiting_ci", "auto_merge_armed", "merged":
				suffix = " " + rec.LastPRURL
			}
		}
		fmt.Fprintf(d.errLog, "ailang-worldd: scheduler %s not launched: %s %s (since %s)%s\n", rec.Spec.ID, kind, detail, now.UTC().Format(time.RFC3339), suffix)
	}
	return changed
}

// defaultFreeMemoryMB returns available host memory in MiB without using raw os/exec.
func defaultFreeMemoryMB(ctx context.Context) (int64, error) {
	switch runtime.GOOS {
	case "linux":
		raw, err := os.ReadFile("/proc/meminfo")
		if err != nil {
			return 0, err
		}
		return parseProcMemInfoAvailableMB(raw)
	case "darwin":
		bin := "/usr/bin/vm_stat"
		if _, err := os.Stat(bin); err != nil {
			bin = "vm_stat"
		}
		raw, err := toolprobe.OutputEnv(ctx, bin, "", os.Environ())
		if err != nil {
			return 0, err
		}
		return parseVMStatFreeMB(raw)
	default:
		return 0, fmt.Errorf("free memory check unsupported on %s", runtime.GOOS)
	}
}

func parseProcMemInfoAvailableMB(raw []byte) (int64, error) {
	var memFreeKB, buffersKB, cachedKB int64
	var hasMemFree bool
	for _, line := range strings.Split(string(raw), "\n") {
		key, rest, ok := strings.Cut(line, ":")
		if !ok {
			continue
		}
		fields := strings.Fields(rest)
		if len(fields) == 0 {
			continue
		}
		val, err := strconv.ParseInt(fields[0], 10, 64)
		if err != nil || val < 0 {
			continue
		}
		switch strings.TrimSpace(key) {
		case "MemAvailable":
			return val / 1024, nil
		case "MemFree":
			memFreeKB = val
			hasMemFree = true
		case "Buffers":
			buffersKB = val
		case "Cached":
			cachedKB = val
		}
	}
	if hasMemFree {
		return (memFreeKB + buffersKB + cachedKB) / 1024, nil
	}
	return 0, errors.New("could not parse /proc/meminfo")
}

func parseVMStatFreeMB(raw []byte) (int64, error) {
	var pageSize int64 = 4096
	var availPages int64
	var found bool
	for _, line := range strings.Split(string(raw), "\n") {
		if idx := strings.Index(line, "page size of "); idx >= 0 {
			rest := line[idx+len("page size of "):]
			if end := strings.Index(rest, " bytes"); end > 0 {
				if parsed, err := strconv.ParseInt(strings.TrimSpace(rest[:end]), 10, 64); err == nil && parsed > 0 {
					pageSize = parsed
				}
			}
			continue
		}
		key, rest, ok := strings.Cut(line, ":")
		if !ok {
			continue
		}
		switch strings.TrimSpace(key) {
		case "Pages free", "Pages inactive", "Pages speculative":
			valStr := strings.TrimSuffix(strings.TrimSpace(rest), ".")
			val, err := strconv.ParseInt(valStr, 10, 64)
			if err != nil || val < 0 {
				continue
			}
			availPages += val
			found = true
		}
	}
	if !found {
		return 0, errors.New("could not parse vm_stat output")
	}
	return (availPages * pageSize) / (1024 * 1024), nil
}

func (d *Daemon) checkMemoryAdmission(ctx context.Context, minFreeMB int64) (allowed bool, reason string) {
	if minFreeMB <= 0 {
		return true, ""
	}
	freeFn := d.freeMemoryMB
	if freeFn == nil {
		freeFn = defaultFreeMemoryMB
	}
	freeMB, err := freeFn(ctx)
	if err != nil {
		return false, fmt.Sprintf("admission: free memory check failed: %v", err)
	}
	if freeMB < minFreeMB {
		return false, fmt.Sprintf("admission: free memory %dMB < %dMB", freeMB, minFreeMB)
	}
	return true, ""
}

func schedulePresetCandidates(spec approval.ScheduleSpec) []string {
	cands := make([]string, 0, 1+len(spec.FallbackPresets))
	cands = append(cands, spec.Preset)
	cands = append(cands, spec.FallbackPresets...)
	return cands
}

type routedPresetCandidate struct {
	preset      string
	isCloud     bool
	headroomBps int
	allowed     bool
}

// orderedSchedulePresetCandidates orders [spec.Preset, ...spec.FallbackPresets]
// according to spec.RoutingMode using live cached provider quota headroom and
// cloud_run runner tier. It strictly reorders within the schedule's declared
// candidate set and never introduces external presets.
func (d *Daemon) orderedSchedulePresetCandidates(ctx context.Context, spec approval.ScheduleSpec) []string {
	base := schedulePresetCandidates(spec)
	mode := assistantail.NormalizeRoutingMode(spec.RoutingMode)
	if mode == approval.RoutingModeOrdered || len(base) <= 1 {
		return base
	}
	byBucket := d.providerQuotaSnapshotForRouting(ctx)
	scored := make([]routedPresetCandidate, len(base))
	for i, cand := range base {
		raw, sha := d.readSchedulePreset(cand)
		runnerSpec, runnerErr := presetRunnerSpec(raw)
		isCloud := runnerErr == nil && runnerSpec != nil && runnerSpec.IsCloudRun()
		headroomBps := 0
		allowed := true
		if byBucket != nil {
			candAgent := presetAgent(spec.Agent, raw, sha)
			candModel := presetModel(raw, sha)
			if bucket := assistantail.AgentModelProviderBucket(candAgent, candModel); bucket != "" {
				if item, ok := byBucket[bucket]; ok {
					allowed = assistantail.ProviderQuotaAllows(item.State, item.Enforced)
					headroomBps = providerQuotaHeadroomBps(item)
				}
			}
		}
		scored[i] = routedPresetCandidate{
			preset:      cand,
			isCloud:     isCloud,
			headroomBps: headroomBps,
			allowed:     allowed,
		}
	}
	sort.SliceStable(scored, func(i, j int) bool {
		return assistantail.HeadroomCandidateBeats(
			scored[i].isCloud, scored[i].headroomBps, scored[i].allowed,
			scored[j].isCloud, scored[j].headroomBps, scored[j].allowed,
			mode,
		)
	})
	out := make([]string, len(scored))
	for i, s := range scored {
		out[i] = s.preset
	}
	return out
}

const providerQuotaLogTailBytes int64 = 8 * 1024 // 8 KiB

var providerQuotaSignals = []string{
	"rate limit",
	"rate_limit",
	"too many requests",
	"quota exceeded",
	"insufficient_quota",
	"overloaded",
	"resource_exhausted",
	"token_expired",
	"refresh token was revoked",
	"401 unauthorized",
	"usage limit",
}

func isASCIIAlnum(b byte) bool {
	return (b >= '0' && b <= '9') || (b >= 'a' && b <= 'z') || (b >= 'A' && b <= 'Z')
}

func containsHTTP429(lower string) bool {
	for offset := 0; offset < len(lower); {
		rel := strings.Index(lower[offset:], "429")
		if rel < 0 {
			return false
		}
		idx := offset + rel
		offset = idx + 3

		if idx > 0 && (isASCIIAlnum(lower[idx-1]) || lower[idx-1] == '.') {
			continue
		}
		if idx+3 < len(lower) && isASCIIAlnum(lower[idx+3]) {
			continue
		}
		if idx > 0 && lower[idx-1] == ':' {
			prefix := lower[:idx]
			if !strings.HasSuffix(prefix, `"code":`) &&
				!strings.HasSuffix(prefix, `"status":`) &&
				!strings.HasSuffix(prefix, `"status_code":`) &&
				!strings.HasSuffix(prefix, `"error":`) &&
				!strings.HasSuffix(prefix, "code:") &&
				!strings.HasSuffix(prefix, "status:") &&
				!strings.HasSuffix(prefix, "error:") &&
				!strings.HasSuffix(prefix, "http:") {
				continue
			}
		}
		return true
	}
	return false
}

func containsProviderQuotaSignal(text string) bool {
	if strings.TrimSpace(text) == "" {
		return false
	}
	lower := strings.ToLower(text)
	for _, sig := range providerQuotaSignals {
		if strings.Contains(lower, sig) {
			return true
		}
	}
	return containsHTTP429(lower)
}

// isProviderQuotaFailure reports whether a failed episode's exit status,
// finish reason, or bounded log tail indicates a provider quota, rate-limit,
// overload, or auth-expiry error rather than a normal task/test/build failure.
func isProviderQuotaFailure(exitCode int, finishReason, logTail string) bool {
	if exitCode == 0 && strings.EqualFold(strings.TrimSpace(finishReason), "exit") {
		return false
	}
	if int64(len(logTail)) > providerQuotaLogTailBytes {
		logTail = logTail[int64(len(logTail))-providerQuotaLogTailBytes:]
	}
	return containsProviderQuotaSignal(finishReason) || containsProviderQuotaSignal(logTail)
}

func readFileTail(path string, maxBytes int64) string {
	if strings.TrimSpace(path) == "" || maxBytes <= 0 {
		return ""
	}
	f, err := os.Open(path)
	if err != nil {
		return ""
	}
	defer func() { _ = f.Close() }()
	info, err := f.Stat()
	if err != nil || !info.Mode().IsRegular() {
		return ""
	}
	size := info.Size()
	if size == 0 {
		return ""
	}
	start := int64(0)
	if size > maxBytes {
		start = size - maxBytes
	}
	if _, err := f.Seek(start, io.SeekStart); err != nil {
		return ""
	}
	buf, err := io.ReadAll(io.LimitReader(f, maxBytes))
	if err != nil {
		return ""
	}
	return string(buf)
}

func (d *Daemon) episodeFailureLogPaths(episodeID, preset string, last *store.EpisodeLaunch) []string {
	var paths []string
	if strings.TrimSpace(d.cfg.DBPath) != "" && isValidLaunchPresetName(preset) && strings.HasPrefix(episodeID, "sched-") {
		rest := strings.TrimPrefix(episodeID, "sched-")
		if ts, randHex, ok := strings.Cut(rest, "-"); ok && ts != "" && randHex != "" {
			logName := fmt.Sprintf("sched-%s-%s-%s.log", preset, strings.ToUpper(ts), randHex)
			if filepath.IsLocal(logName) && filepath.Base(logName) == logName {
				launchDir := filepath.Join(filepath.Dir(filepath.Clean(d.cfg.DBPath)), "launch")
				paths = append(paths, filepath.Join(launchDir, logName))
			}
		}
	}
	if last != nil && filepath.IsAbs(last.Transcript) && filepath.Base(last.Transcript) == episodeID+".transcript.jsonl" {
		paths = append(paths, last.Transcript)
	}
	return paths
}

func (d *Daemon) isEpisodeProviderQuotaFailure(episodeID, preset string, last *store.EpisodeLaunch) bool {
	exitCode := -1
	finishReason := ""
	if last != nil {
		exitCode = last.Exit
		finishReason = last.FinishReason
	}
	if isProviderQuotaFailure(exitCode, finishReason, "") {
		return true
	}
	for _, p := range d.episodeFailureLogPaths(episodeID, preset, last) {
		if tail := readFileTail(p, providerQuotaLogTailBytes); tail != "" && isProviderQuotaFailure(exitCode, finishReason, tail) {
			return true
		}
	}
	return false
}

// isCredentialsWriterLockText reports whether text indicates transient
// contention on credentials.db's single-writer lock (row 322). Requiring both
// the writer-lock phrase and a credentials-store marker avoids misclassifying
// world.db lock errors or unrelated log mentions of credentials.
func isCredentialsWriterLockText(text string) bool {
	if strings.TrimSpace(text) == "" {
		return false
	}
	lower := strings.ToLower(text)
	return strings.Contains(lower, "another process already holds the writer lock") &&
		strings.Contains(lower, "credentials")
}

func isCredentialsWriterLockError(err error, credsPath string) bool {
	if err == nil {
		return false
	}
	msg := err.Error()
	if isCredentialsWriterLockText(msg) {
		return true
	}
	if store.IsWriterAlreadyActive(err) && strings.TrimSpace(credsPath) != "" {
		base := strings.ToLower(filepath.Base(filepath.Clean(credsPath)))
		if base != "" && base != "." && strings.Contains(strings.ToLower(msg), base) {
			return true
		}
	}
	return false
}

func (d *Daemon) isEpisodeCredentialsLockFailure(episodeID, preset string, last *store.EpisodeLaunch) bool {
	if last != nil && isCredentialsWriterLockText(last.FinishReason) {
		return true
	}
	for _, p := range d.episodeFailureLogPaths(episodeID, preset, last) {
		if tail := readFileTail(p, providerQuotaLogTailBytes); tail != "" && isCredentialsWriterLockText(tail) {
			return true
		}
	}
	return false
}

func scheduleRunPresetUsed(runs []schedule.RunRecord, episodeID, fallbackPreset string) string {
	for i := len(runs) - 1; i >= 0; i-- {
		if runs[i].EpisodeID == episodeID {
			if p := strings.TrimSpace(runs[i].PresetUsed); p != "" {
				return p
			}
			break
		}
	}
	return strings.TrimSpace(fallbackPreset)
}

func remainingFallbackPresets(spec approval.ScheduleSpec, usedPreset string) []string {
	candidates := schedulePresetCandidates(spec)
	idx := slices.Index(candidates, usedPreset)
	if idx < 0 || idx+1 >= len(candidates) {
		return nil
	}
	return candidates[idx+1:]
}

func (d *Daemon) tryMidRunQuotaFailover(ctx context.Context, rec schedule.ScheduleRecord, finishedEpisode, usedPreset, finishReason string, nowUTC time.Time) bool {
	remaining := remainingFallbackPresets(rec.Spec, usedPreset)
	if len(remaining) == 0 {
		return false
	}
	nowUnix := nowUTC.Unix()
	for _, cand := range remaining {
		raw, candSHA := d.readSchedulePreset(cand)
		if _, _, _, ok := d.checkStandingAllowanceForPreset(ctx, cand, candSHA, nowUnix); !ok {
			continue
		}
		if project := presetProfile(raw); project != "" && d.execProfileLeftOut(project) && d.execProfileRetryPending(project, nowUnix) {
			continue
		}
		candAgent := presetAgent(rec.Spec.Agent, raw, candSHA)
		candModel := presetModel(raw, candSHA)
		if bucket := assistantail.AgentModelProviderBucket(candAgent, candModel); bucket != "" {
			if okQuota, _ := d.providerQuotaAllowsBucket(ctx, bucket); !okQuota {
				continue
			}
		}
		env, tokenErr := d.launchEnv(candAgent)
		if tokenErr != nil {
			continue
		}
		newEpisodeID, _, spawnErr := d.spawnScheduledEpisodeWithPreset(ctx, rec, cand, nowUTC, env)
		if spawnErr != nil {
			fmt.Fprintf(d.errLog, "ailang-worldd: scheduler mid-run failover launch %s (preset %s) failed: %v\n", rec.Spec.ID, cand, spawnErr)
			continue
		}
		failoverReason := fmt.Sprintf("mid-run quota failover %s -> %s: %s", usedPreset, cand, finishReason)
		if err := d.schedules.RecordQuotaFailover(rec.Spec.ID, finishedEpisode, failoverReason, nowUTC); err != nil {
			fmt.Fprintf(d.errLog, "ailang-worldd: scheduler record quota failover %s failed: %v\n", rec.Spec.ID, err)
			return true
		}
		fmt.Fprintf(d.errLog, "ailang-worldd: scheduler %s mid-run quota failover %s -> %s\n", rec.Spec.ID, usedPreset, cand)
		if err := d.schedules.RecordStartWithPreset(rec.Spec.ID, newEpisodeID, cand, nowUTC); err != nil {
			fmt.Fprintf(d.errLog, "ailang-worldd: scheduler record start %s failed: %v\n", rec.Spec.ID, err)
		}
		return true
	}
	return false
}

// runSchedulerTick reconciles finished scheduled episodes and launches any due
// schedules whose standing allowance, quotas, and circuit breaker permit execution.
func (d *Daemon) runSchedulerTick(ctx context.Context, now time.Time) {
	if d.schedules == nil {
		return
	}
	nowUTC := now.UTC()
	nowUnix := nowUTC.Unix()

	d.reconcileUINoteClaims(ctx, nowUTC)

	records := d.schedules.List()
	sort.SliceStable(records, func(i, j int) bool {
		return schedule.CatchupOrderBefore(
			records[i].ActiveEpisode != "", records[i].NextRunAtUnix,
			records[j].ActiveEpisode != "", records[j].NextRunAtUnix,
		)
	})
	localLaunchesThisTick := 0
	lastLocalLaunchID := ""
	for key := range d.schedulerLogReasons {
		if id := strings.TrimPrefix(strings.TrimPrefix(strings.TrimPrefix(strings.TrimPrefix(key, "early end "), "not evaluated "), "record block failed "), "episode unread "); !slices.ContainsFunc(records, func(rec schedule.ScheduleRecord) bool {
			return rec.Spec.ID == id
		}) {
			delete(d.schedulerLogReasons, key)
			if strings.HasPrefix(key, "early end ") {
				d.noteEarlyEnd(id, "", "", nowUnix)
			}
		}
	}
	for _, rec := range records {
		if ctx.Err() != nil {
			return
		}
		activeLive := false
		justSetAwaitingReview := false
		justDelivered := false
		if rec.ActiveEpisode == "" {
			d.noteEarlyEnd(rec.Spec.ID, "", "", nowUnix)
		}
		if rec.ActiveEpisode != "" && rec.ActiveCloudExecution != "" {
			var keepGoing bool
			rec, activeLive, keepGoing = d.reconcileCloudActiveEpisode(ctx, rec, nowUTC)
			if !keepGoing {
				if ctx.Err() != nil {
					return
				}
				continue
			}
		} else if rec.ActiveEpisode != "" && !func() bool {
			live, everMinted, last, operator, err := d.episodeSessionState(ctx, rec.ActiveEpisode, nowUnix)
			if err != nil && rec.LastOutcome == schedule.OutcomeRunning {
				d.noteEarlyEnd(rec.Spec.ID, "", "", nowUnix)
				if ctx.Err() != nil {
					return false
				}
				if nowUnix < rec.LastRunAtUnix+schedulerUnreadLimitSeconds {
					d.logScheduleRefusal(rec.Spec.ID, "episode unread", fmt.Sprintf("ailang-worldd: scheduler %s episode %s unread; retrying", rec.Spec.ID, rec.ActiveEpisode), rec.ActiveEpisode)
					return false
				}
			}
			d.logScheduleRefusal(rec.Spec.ID, "episode unread", "", "")
			if err == nil && live && rec.LastOutcome == schedule.OutcomeRunning {
				entry, release, why := d.probeEpisodeEnd(ctx, rec.ActiveEpisode, nowUTC)
				if release != nil {
					defer release()
					live, everMinted, last, operator = false, true, entry, false
				}
				d.noteEarlyEnd(rec.Spec.ID, rec.ActiveEpisode, why, nowUnix)
			} else {
				d.noteEarlyEnd(rec.Spec.ID, "", "", nowUnix)
			}
			if err == nil && live {
				activeLive = true
			} else if err == nil && !operator && !everMinted && rec.LastRunAtUnix > 0 && nowUnix-rec.LastRunAtUnix < schedulerLaunchGraceSeconds {
				// Freshly launched subprocess may still be minting its session.
				activeLive = true
			} else if rec.LastOutcome == schedule.OutcomeRunning {
				finishedEpisode := rec.ActiveEpisode
				id := rec.Spec.ID
				outcome, reason := schedule.OutcomeFailed, "episode launch failed before session mint (check launch log)"
				if err != nil {
					reason = "the episode's state could not be read"
				} else if everMinted || operator {
					entry := store.EpisodeLaunch{}
					if last != nil {
						entry = *last
					}
					outcome = schedule.EpisodeOutcome(entry.EndedAt != "", entry.Exit, entry.FinishReason)
					switch {
					case outcome == schedule.OutcomeOK:
						reason = "episode completed"
					case entry.EndedAt == "":
						reason = "a launch has no recorded end"
					default:
						reason = fmt.Sprintf("agent exit %d (%s)", entry.Exit, entry.FinishReason)
					}
					if operator {
						if last == nil {
							outcome, reason = schedule.OutcomeOK, "finished by operator"
						} else {
							reason += " (finished by operator)"
						}
					}
				}
				if err == nil && !everMinted && !operator {
					usedPreset := scheduleRunPresetUsed(d.schedules.Runs(id), finishedEpisode, rec.Spec.Preset)
					lockContended := d.isEpisodeCredentialsLockFailure(finishedEpisode, usedPreset, last)
					if !schedule.LaunchFailureTripsBreaker(everMinted, operator, err != nil, lockContended) {
						lockReason := "credentials store writer lock contention before session mint (non-punitive)"
						if rErr := d.schedules.RecordQuotaFailover(id, finishedEpisode, lockReason, nowUTC); rErr != nil {
							fmt.Fprintf(d.errLog, "ailang-worldd: scheduler record lock-contention skip %s failed: %v\n", id, rErr)
							return false
						}
						fmt.Fprintf(d.errLog, "ailang-worldd: scheduler %s episode %s hit credentials writer lock before mint; skipped without tripping breaker\n", id, finishedEpisode)
						return false
					}
				}
				if err == nil && !operator && outcome == schedule.OutcomeFailed && len(rec.Spec.FallbackPresets) > 0 {
					usedPreset := scheduleRunPresetUsed(d.schedules.Runs(id), finishedEpisode, rec.Spec.Preset)
					if d.isEpisodeProviderQuotaFailure(finishedEpisode, usedPreset, last) {
						if d.tryMidRunQuotaFailover(ctx, rec, finishedEpisode, usedPreset, reason, nowUTC) {
							localLaunchesThisTick++
							lastLocalLaunchID = id
							return false
						}
					}
				}
				readableFailedAuto := err == nil && everMinted && !operator && outcome == schedule.OutcomeFailed && effectiveDeliveryMode(rec.Spec) == approval.DeliveryModeAutoMergeOnGreen
				if rec.Spec.PauseUntilFinished && effectiveBranchMode(rec.Spec) == approval.BranchModeContinue && (err != nil || readableFailedAuto) {
					if _, err := d.schedules.SetAwaitingReview(id, finishedEpisode, nowUTC); err != nil {
						fmt.Fprintf(d.errLog, "ailang-worldd: scheduler review %s failed: %v\n", id, err)
						return false
					}
					justSetAwaitingReview = true
				}
				if err := d.schedules.RecordFinish(id, finishedEpisode, outcome == schedule.OutcomeOK, 0, reason, nowUTC); err != nil {
					fmt.Fprintf(d.errLog, "ailang-worldd: scheduler record finish %s failed: %v\n", id, err)
					return false
				}
				var exists bool
				rec, exists = d.schedules.Get(id)
				if !exists {
					d.forgetScheduleRefusals(id)
					return false
				}
				if rec.LastOutcome != outcome || rec.ActiveEpisode != "" {
					return false
				}
				if err != nil {
					return false
				}
				if everMinted && !operator {
					branchMode := effectiveBranchMode(rec.Spec)
					deliveryMode := effectiveDeliveryMode(rec.Spec)
					var deliveryRes schedulerDeliveryResult
					var deliveryErr error
					if branchMode == approval.BranchModeContinue || deliveryMode != approval.DeliveryModeWorktreeOnly {
						justDelivered = true
						deliveryRes, deliveryErr = d.runSchedulerDelivery(ctx, rec, finishedEpisode, nowUTC)
						if deliveryErr != nil {
							fmt.Fprintf(d.errLog, "ailang-worldd: scheduler delivery %s (%s) failed: %v\n", rec.Spec.ID, finishedEpisode, deliveryErr)
							_ = d.schedules.RecordDelivery(rec.Spec.ID, deliveryRes.CommitSHA, "delivery_failed", deliveryRes.PRNumber, deliveryRes.PRURL, deliveryErr.Error(), nowUTC)
							grade, harmReason := schedule.ComputeHarmGrade(rec.LastOutcome, "failed", deliveryErr.Error(), rec.Breaker.Paused)
							_ = d.schedules.RecordHarmGrade(rec.Spec.ID, finishedEpisode, grade, harmReason)
						} else if deliveryRes.Status != "" {
							_ = d.schedules.RecordDelivery(rec.Spec.ID, deliveryRes.CommitSHA, deliveryRes.Status, deliveryRes.PRNumber, deliveryRes.PRURL, deliveryRes.Note, nowUTC)
							if err := d.recordUINotePR(finishedEpisode, deliveryRes.PRNumber, deliveryRes.PRURL); err != nil {
								fmt.Fprintf(d.errLog, "ailang-worldd: record UI note PR for %s failed: %v\n", finishedEpisode, err)
							}
							grade, harmReason := schedule.ComputeHarmGrade(rec.LastOutcome, deliveryRes.Status, deliveryRes.Note, rec.Breaker.Paused)
							_ = d.schedules.RecordHarmGrade(rec.Spec.ID, finishedEpisode, grade, harmReason)
						}
						if updated, ok := d.schedules.Get(rec.Spec.ID); ok {
							rec = updated
						}
					}

					needsReview := false
					if rec.Spec.PauseUntilFinished {
						switch {
						case deliveryRes.NeedsReview:
							needsReview = true
						case deliveryErr != nil:
							needsReview = true
						case branchMode == approval.BranchModeContinue && deliveryErr == nil:
							// Chained mission branch succeeded without downgrade: keep advancing overnight.
							needsReview = false
						case deliveryMode == approval.DeliveryModeAutoMergeOnGreen && (deliveryRes.Status == "merged" || deliveryRes.Status == "auto_merge_armed"):
							needsReview = false
						case d.episodeHasPendingReview(ctx, finishedEpisode):
							needsReview = true
						}
					}
					if needsReview && rec.AwaitingReviewEpisode != finishedEpisode {
						if updated, err := d.schedules.SetAwaitingReview(rec.Spec.ID, finishedEpisode, nowUTC); err == nil {
							rec = updated
						}
						justSetAwaitingReview = true
					}
				}
				rec, exists = d.schedules.Get(id)
				if !exists {
					d.forgetScheduleRefusals(id)
					return false
				}
				if !operator {
					summaryMD, _ := d.uiNoteClaimText(ctx, finishedEpisode, nowUTC)
					d.presentFinishedScheduledEpisodeWithSummary(ctx, rec, finishedEpisode, rec.LastOutcome, summaryMD)
					if len(rec.Spec.OutboxInboxes) > 0 {
						d.emitSettlementOutbox(ctx, rec, settlementOutboxInput{
							EpisodeID:    finishedEpisode,
							SummaryMD:    summaryMD,
							DeliveryNote: rec.LastDeliveryNote,
							PRURL:        rec.LastPRURL,
							OriginInbox:  outboxOriginInbox(rec.Spec),
						})
					}
				}
			}
			return true
		}() {
			if ctx.Err() != nil {
				return
			}
			continue
		}

		if rec.AwaitingReviewEpisode != "" {
			if !rec.Spec.PauseUntilFinished || d.isEpisodeFinishedOrCleaned(ctx, rec.AwaitingReviewEpisode) {
				if updated, err := d.schedules.SetAwaitingReview(rec.Spec.ID, "", nowUTC); err == nil {
					rec = updated
				}
			} else if !justSetAwaitingReview {
				if updated, cleared := d.reconcileAwaitingCIPR(ctx, rec, nowUTC); cleared {
					rec = updated
				} else {
					rec = updated
					d.recordScheduleBlock(ctx, rec, "awaiting_review", rec.AwaitingReviewEpisode, nowUTC)
					continue
				}
			} else {
				d.recordScheduleBlock(ctx, rec, "awaiting_review", rec.AwaitingReviewEpisode, nowUTC)
				continue
			}
		}

		if rec.AwaitingReviewEpisode == "" && !justDelivered && (rec.LastDeliveryStatus == "awaiting_ci" || rec.LastDeliveryStatus == "downgraded_to_draft") && rec.LastPRNumber > 0 {
			if updated, reconciled := d.reconcileAwaitingCIPR(ctx, rec, nowUTC); reconciled {
				rec = updated
			}
		}

		primaryRaw, currentSHA := d.readSchedulePreset(rec.Spec.Preset)
		due, ref := d.schedules.EvaluateDue(rec.Spec.ID, currentSHA, activeLive, nowUTC)
		if due || ref.Kind != "" {
			d.logScheduleRefusal(rec.Spec.ID, "not evaluated", "", "")
		}
		if !due {
			if ref.Kind == "" {
				if _, exists := d.schedules.Get(rec.Spec.ID); !exists {
					d.forgetScheduleRefusals(rec.Spec.ID)
					continue
				}
				d.logScheduleRefusal(rec.Spec.ID, "not evaluated", fmt.Sprintf("ailang-worldd: scheduler %s not evaluated: %s", rec.Spec.ID, ref.Text), ref.Text)
			}
			d.recordScheduleBlock(ctx, rec, ref.Kind, ref.Detail, nowUTC)
			continue
		}
		if okMem, memReason := d.checkMemoryAdmission(ctx, rec.Spec.MinFreeMemoryMB); !okMem {
			if d.recordScheduleBlock(ctx, rec, "admission", memReason, nowUTC) {
				_ = d.schedules.RecordSkip(rec.Spec.ID, memReason, nowUTC)
			}
			continue
		}

		if rec.Spec.SkipWithoutOpenBadUINotes {
			run, reason, err := d.uiNotesScheduleShouldRun(ctx, rec.Spec, nowUTC)
			if err != nil {
				run, reason = false, "could not read UI notes: "+err.Error()
			}
			if !run {
				if d.recordScheduleBlock(ctx, rec, "ui_notes", reason, nowUTC) {
					_ = d.schedules.RecordSkip(rec.Spec.ID, reason, nowUTC)
				}
				continue
			}
		}

		declaredCandidates := schedulePresetCandidates(rec.Spec)
		candidates := d.orderedSchedulePresetCandidates(ctx, rec.Spec)
		routingMode := assistantail.NormalizeRoutingMode(rec.Spec.RoutingMode)
		var (
			launched            bool
			staggered           bool
			lockContendedLaunch bool
			singleBlockKind     string
			singleBlockDetail   string
			skipReasons         []string
			lastLaunchErr       error
		)
		for i, cand := range candidates {
			raw, candSHA := primaryRaw, currentSHA
			if cand != rec.Spec.Preset {
				raw, candSHA = d.readSchedulePreset(cand)
			}
			if _, class, _, ok := d.checkStandingAllowanceForPreset(ctx, cand, candSHA, nowUnix); !ok {
				if singleBlockKind == "" {
					singleBlockKind, singleBlockDetail = "allowance", class
				}
				skipReasons = append(skipReasons, fmt.Sprintf("%s: %s", cand, class))
				continue
			}
			runnerSpec, runnerErr := presetRunnerSpec(raw)
			if runnerErr != nil {
				if singleBlockKind == "" {
					singleBlockKind, singleBlockDetail = "cloud_dispatch", runnerErr.Error()
				}
				skipReasons = append(skipReasons, fmt.Sprintf("%s: invalid runner (%v)", cand, runnerErr))
				continue
			}
			candAgent := presetAgent(rec.Spec.Agent, raw, candSHA)
			candModel := presetModel(raw, candSHA)
			if bucket := assistantail.AgentModelProviderBucket(candAgent, candModel); bucket != "" {
				if okQuota, quotaReason := d.providerQuotaAllowsBucket(ctx, bucket); !okQuota {
					if singleBlockKind == "" {
						singleBlockKind, singleBlockDetail = "provider_quota", quotaReason
					}
					skipReasons = append(skipReasons, fmt.Sprintf("%s (%s): %s", cand, bucket, quotaReason))
					continue
				}
			}
			if runnerSpec != nil && runnerSpec.IsCloudRun() {
				if blocked, detail, skipReason := d.checkCloudConcurrency(cand, *runnerSpec); blocked {
					if singleBlockKind == "" {
						singleBlockKind, singleBlockDetail = "cloud_concurrency", detail
					}
					skipReasons = append(skipReasons, skipReason)
					continue
				}
				episodeID, execRef, dispatchErr := d.dispatchCloudScheduledEpisode(ctx, rec, cand, candSHA, raw, *runnerSpec, nowUTC)
				if dispatchErr != nil {
					fmt.Fprintf(d.errLog, "ailang-worldd: scheduler cloud dispatch %s (preset %s) failed: %v\n", rec.Spec.ID, cand, dispatchErr)
					if singleBlockKind == "" {
						singleBlockKind, singleBlockDetail = "cloud_dispatch", dispatchErr.Error()
					}
					skipReasons = append(skipReasons, fmt.Sprintf("%s: cloud_dispatch (%v)", cand, dispatchErr))
					continue
				}
				if routingMode != approval.RoutingModeOrdered && cand != declaredCandidates[i] {
					fmt.Fprintf(d.errLog, "ailang-worldd: scheduler %s headroom-routed to %s (mode=%s, primary=%s, runner=cloud_run)\n", rec.Spec.ID, cand, routingMode, rec.Spec.Preset)
				} else if i > 0 && cand != rec.Spec.Preset {
					fmt.Fprintf(d.errLog, "ailang-worldd: scheduler %s falling back from %s to cloud preset %s\n", rec.Spec.ID, rec.Spec.Preset, cand)
				}
				if err := d.schedules.RecordStartCloud(rec.Spec.ID, episodeID, cand, execRef.Name, execRef.ResultURI, nowUTC); err != nil {
					fmt.Fprintf(d.errLog, "ailang-worldd: scheduler record cloud start %s failed: %v\n", rec.Spec.ID, err)
				}
				launched = true
				break
			}
			if project := presetProfile(raw); project != "" && d.execProfileLeftOut(project) && d.execProfileRetryPending(project, nowUnix) {
				if singleBlockKind == "" {
					singleBlockKind, singleBlockDetail = "exec_profile", project
				}
				skipReasons = append(skipReasons, fmt.Sprintf("%s: exec_profile(%s)", cand, project))
				continue
			}
			env, tokenErr := d.launchEnv(candAgent)
			if tokenErr != nil {
				if singleBlockKind == "" {
					singleBlockKind, singleBlockDetail = "claude_token", tokenErr.Error()
				}
				skipReasons = append(skipReasons, fmt.Sprintf("%s: %s", cand, tokenErr.Error()))
				continue
			}
			if !schedule.LocalLaunchBurstAdmitted(localLaunchesThisTick, maxLocalLaunchesPerTick) {
				singleBlockKind = "launch_stagger"
				singleBlockDetail = fmt.Sprintf("1 local launch per tick (after %s)", lastLocalLaunchID)
				staggered = true
				break
			}
			episodeID, _, err := d.spawnScheduledEpisodeWithPreset(ctx, rec, cand, nowUTC, env)
			if err != nil {
				var dupErr *episodeguard.DuplicateError
				if errors.As(err, &dupErr) {
					if singleBlockKind == "" {
						singleBlockKind, singleBlockDetail = "duplicate", dupErr.Error()
					}
					skipReasons = append(skipReasons, fmt.Sprintf("%s: duplicate (%s)", cand, dupErr.RunningEpisode))
					continue
				}
				if lockContended := isCredentialsWriterLockError(err, d.credentialsPath); !schedule.LaunchFailureTripsBreaker(false, false, false, lockContended) {
					fmt.Fprintf(d.errLog, "ailang-worldd: scheduler launch %s (preset %s) hit credentials writer lock; skipped without tripping breaker: %v\n", rec.Spec.ID, cand, err)
					singleBlockKind = "credentials_lock"
					singleBlockDetail = err.Error()
					lockContendedLaunch = true
					break
				}
				fmt.Fprintf(d.errLog, "ailang-worldd: scheduler launch %s (preset %s) failed: %v\n", rec.Spec.ID, cand, err)
				lastLaunchErr = err
				skipReasons = append(skipReasons, fmt.Sprintf("%s: launch_failed", cand))
				continue
			}
			if routingMode != approval.RoutingModeOrdered && cand != declaredCandidates[i] {
				fmt.Fprintf(d.errLog, "ailang-worldd: scheduler %s headroom-routed to %s (mode=%s, primary=%s, runner=local)\n", rec.Spec.ID, cand, routingMode, rec.Spec.Preset)
			} else if i > 0 && cand != rec.Spec.Preset {
				fmt.Fprintf(d.errLog, "ailang-worldd: scheduler %s falling back from %s to preset %s\n", rec.Spec.ID, rec.Spec.Preset, cand)
			}
			if err := d.schedules.RecordStartWithPreset(rec.Spec.ID, episodeID, cand, nowUTC); err != nil {
				fmt.Fprintf(d.errLog, "ailang-worldd: scheduler record start %s failed: %v\n", rec.Spec.ID, err)
			}
			localLaunchesThisTick++
			lastLocalLaunchID = rec.Spec.ID
			launched = true
			break
		}
		if !launched {
			if staggered {
				d.recordScheduleBlock(ctx, rec, singleBlockKind, singleBlockDetail, nowUTC)
			} else if lockContendedLaunch {
				if d.recordScheduleBlock(ctx, rec, "credentials_lock", singleBlockDetail, nowUTC) {
					_ = d.schedules.RecordSkip(rec.Spec.ID, "credentials_lock: "+singleBlockDetail, nowUTC)
				}
			} else if lastLaunchErr != nil {
				_ = d.schedules.RecordFinish(rec.Spec.ID, "", false, 0, lastLaunchErr.Error(), nowUTC)
			} else if singleBlockKind == "duplicate" {
				reason := "duplicate: " + singleBlockDetail
				if d.recordScheduleBlock(ctx, rec, "duplicate", singleBlockDetail, nowUTC) {
					_ = d.schedules.RecordSkip(rec.Spec.ID, reason, nowUTC)
				}
			} else if len(rec.Spec.FallbackPresets) == 0 {
				if singleBlockKind == "provider_quota" || singleBlockKind == "cloud_concurrency" || singleBlockKind == "cloud_dispatch" {
					if d.recordScheduleBlock(ctx, rec, singleBlockKind, singleBlockDetail, nowUTC) {
						_ = d.schedules.RecordSkip(rec.Spec.ID, singleBlockKind+": "+singleBlockDetail, nowUTC)
					}
				} else {
					d.recordScheduleBlock(ctx, rec, singleBlockKind, singleBlockDetail, nowUTC)
				}
			} else {
				combined := strings.Join(skipReasons, "; ")
				kind := "allowance"
				switch singleBlockKind {
				case "claude_token", "provider_quota", "cloud_concurrency", "cloud_dispatch":
					kind = singleBlockKind
				}
				if d.recordScheduleBlock(ctx, rec, kind, combined, nowUTC) {
					_ = d.schedules.RecordSkip(rec.Spec.ID, "all presets unavailable: "+combined, nowUTC)
				}
			}
		}
	}
}

func (d *Daemon) buildSurfaceScheduleItem(st *schedule.Store, rec schedule.ScheduleRecord, now time.Time) surfaceScheduleItem {
	d.schedulerMu.Lock()
	wait, found := d.earlyEnd.waits[rec.Spec.ID]
	d.schedulerMu.Unlock()
	runnerKind, cloudJob, cloudExec := d.scheduleRunnerInfo(rec)
	briefSig := d.scheduleBriefSignalFor(rec)
	item := surfaceScheduleItem{
		Blocked:               rec.Blocked,
		Spec:                  rec.Spec,
		Paused:                rec.Paused,
		PauseReason:           rec.PauseReason,
		Breaker:               rec.Breaker,
		ActiveEpisode:         rec.ActiveEpisode,
		AwaitingReviewEpisode: rec.AwaitingReviewEpisode,
		LastRunAtUnix:         rec.LastRunAtUnix,
		LastOutcome:           rec.LastOutcome,
		NextRunAtUnix:         rec.NextRunAtUnix,
		LastMissionCommit:     rec.LastMissionCommit,
		LastDeliveryStatus:    rec.LastDeliveryStatus,
		LastPRNumber:          rec.LastPRNumber,
		LastPRURL:             rec.LastPRURL,
		LastDeliveryNote:      rec.LastDeliveryNote,
		LastSignalTag:         briefSig.Tag,
		LastSignalTier:        briefSig.Tier,
		LastSignalEpisode:     briefSig.EpisodeID,
		LastSignalSummary:     briefSig.Summary,
		LastWorldReport:       rec.LastWorldReport,
		RunnerKind:            runnerKind,
		CloudJob:              cloudJob,
		CloudExecution:        cloudExec,
		Usage:                 st.Usage(rec.Spec.ID, now),
		Autonomy:              st.AutonomySummary(rec.Spec.ID, now, schedule.DefaultAutonomyWindowDays),
	}
	if found && rec.LastOutcome == schedule.OutcomeRunning && rec.ActiveEpisode != "" && wait.Episode == rec.ActiveEpisode {
		item.EarlyEndWait = &wait
	}
	return item
}

// handleSurfaceSchedules serves GET /surface/schedules.json behind approvalRoute.
func (d *Daemon) handleSurfaceSchedules(w http.ResponseWriter, r *http.Request, _ []string) {
	setSurfaceInputHeaders(w)
	if r.URL.RawQuery != "" {
		writeApprovalRefusal(w, http.StatusBadRequest, "BadRequest", unknownSurfaceKeyMessage)
		return
	}
	if len(r.Header.Values("Authorization")) != 0 || len(r.Header.Values("Cookie")) != 0 {
		writeApprovalRefusal(w, http.StatusForbidden, "Forbidden", "schedules endpoint does not accept cookies or authorization headers")
		return
	}
	nowUnix := d.approveNow()
	now := time.Unix(nowUnix, 0).UTC()
	resp := surfaceSchedulesResponse{
		Schema:    SurfaceSchedulesSchema,
		Now:       nowUnix,
		Schedules: []surfaceScheduleItem{},
	}
	st, err := d.scheduleStore()
	if err != nil {
		d.approvalInternal(w, r, err)
		return
	}
	for _, rec := range st.List() {
		resp.Schedules = append(resp.Schedules, d.buildSurfaceScheduleItem(st, rec, now))
	}
	dayStart := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, time.UTC).Unix()
	weekStart := now.Add(-7 * 24 * time.Hour).Unix()
	var cloudToday, cloudWeek float64
	for _, run := range st.Runs("") {
		if run.Outcome == schedule.OutcomeSkipped || run.Runner != cloudrunner.RunnerKindCloudRun || run.CostUSD <= 0 {
			continue
		}
		if run.StartedAtUnix >= weekStart {
			cloudWeek += run.CostUSD
		}
		if run.StartedAtUnix >= dayStart {
			cloudToday += run.CostUSD
		}
	}
	resp.CloudCostTodayUSD = math.Round(cloudToday*1e6) / 1e6
	resp.CloudCostWeekUSD = math.Round(cloudWeek*1e6) / 1e6
	writeApprovalJSON(w, http.StatusOK, resp)
}

// handleSurfaceSchedulesPost serves POST /surface/schedules behind approvalRoute.
// Supported actions: "upsert", "pause", "resume", "remove", "run-now", "clear-orphan".
func (d *Daemon) handleSurfaceSchedulesPost(w http.ResponseWriter, r *http.Request, origins []string) {
	setSurfaceInputHeaders(w)
	if r.URL.RawQuery != "" {
		writeApprovalRefusal(w, http.StatusBadRequest, "BadRequest", unknownSurfaceKeyMessage)
		return
	}
	if len(r.Header.Values("Authorization")) != 0 || len(r.Header.Values("Cookie")) != 0 {
		writeApprovalRefusal(w, http.StatusForbidden, "Forbidden", "schedules mutation does not accept cookies or authorization headers")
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

	raw, err := io.ReadAll(http.MaxBytesReader(w, r.Body, maxSchedulesPostBytes))
	if err != nil {
		var tooLarge *http.MaxBytesError
		if errors.As(err, &tooLarge) {
			writeApprovalRefusal(w, http.StatusRequestEntityTooLarge, "TooLarge", fmt.Sprintf("the body is over %d bytes", maxSchedulesPostBytes))
			return
		}
		writeApprovalRefusal(w, http.StatusBadRequest, "BadRequest", "could not read request body")
		return
	}

	dec := json.NewDecoder(strings.NewReader(string(raw)))
	dec.DisallowUnknownFields()
	var body surfaceSchedulesPostBody
	if err := dec.Decode(&body); err != nil {
		writeApprovalRefusal(w, http.StatusBadRequest, "BadRequest", "invalid JSON body: "+err.Error())
		return
	}
	var trailing any
	if err := dec.Decode(&trailing); !errors.Is(err, io.EOF) {
		writeApprovalRefusal(w, http.StatusBadRequest, "BadRequest", "invalid JSON body: unexpected trailing data")
		return
	}
	if body.V != 0 && body.V != 1 {
		writeApprovalRefusal(w, http.StatusBadRequest, "BadRequest", fmt.Sprintf("unsupported version v=%d", body.V))
		return
	}

	st, err := d.scheduleStore()
	if err != nil {
		d.approvalInternal(w, r, err)
		return
	}
	nowUnix := d.approveNow()
	now := time.Unix(nowUnix, 0).UTC()

	switch body.Action {
	case "upsert":
		if body.Spec == nil {
			writeApprovalRefusal(w, http.StatusBadRequest, "BadRequest", "upsert requires spec")
			return
		}
		spec := *body.Spec
		if spec.Schema == "" {
			spec.Schema = approval.ScheduleSchema
		}
		if spec.PresetSHA256 == "" {
			spec.PresetSHA256 = d.presetSHA256(spec.Preset)
		}
		rec, err := st.Upsert(spec, now)
		if err != nil {
			writeApprovalRefusal(w, http.StatusBadRequest, "BadRequest", err.Error())
			return
		}
		writeApprovalJSON(w, http.StatusOK, map[string]any{
			"v":        1,
			"schedule": d.buildSurfaceScheduleItem(st, rec, now),
		})

	case "pause", "resume":
		id := strings.TrimSpace(body.ID)
		if id == "" {
			writeApprovalRefusal(w, http.StatusBadRequest, "BadRequest", body.Action+" requires id")
			return
		}
		reason := strings.TrimSpace(body.Reason)
		if body.Action == "pause" && reason == "" {
			reason = "paused from surface"
		}
		rec, err := st.SetPaused(id, body.Action == "pause", reason, now)
		if err != nil {
			if errors.Is(err, schedule.ErrNotFound) {
				writeApprovalRefusal(w, http.StatusNotFound, "NotFound", "schedule not found: "+id)
				return
			}
			d.approvalInternal(w, r, err)
			return
		}
		writeApprovalJSON(w, http.StatusOK, map[string]any{
			"v":        1,
			"schedule": d.buildSurfaceScheduleItem(st, rec, now),
		})

	case "remove":
		id := strings.TrimSpace(body.ID)
		if id == "" {
			writeApprovalRefusal(w, http.StatusBadRequest, "BadRequest", "remove requires id")
			return
		}
		if err := st.Remove(id); err != nil {
			if errors.Is(err, schedule.ErrNotFound) {
				writeApprovalRefusal(w, http.StatusNotFound, "NotFound", "schedule not found: "+id)
				return
			}
			d.approvalInternal(w, r, err)
			return
		}
		writeApprovalJSON(w, http.StatusOK, map[string]any{
			"v":       1,
			"removed": true,
			"id":      id,
		})

	case "run-now":
		id := strings.TrimSpace(body.ID)
		if id == "" {
			writeApprovalRefusal(w, http.StatusBadRequest, "BadRequest", "run-now requires id")
			return
		}
		rec, ok := st.Get(id)
		if !ok {
			writeApprovalRefusal(w, http.StatusNotFound, "NotFound", "schedule not found: "+id)
			return
		}
		ctx, cancel := d.readCtx(r)
		defer cancel()

		if rec.Spec.PauseUntilFinished && effectiveBranchMode(rec.Spec) == approval.BranchModeContinue && rec.AwaitingReviewEpisode != "" {
			writeApprovalRefusal(w, http.StatusConflict, "AwaitingReview", "awaiting review of episode "+rec.AwaitingReviewEpisode)
			return
		}
		if rec.ActiveEpisode != "" {
			if rec.ActiveCloudExecution != "" {
				if rec.Spec.OverlapPolicy != "allow" {
					writeApprovalRefusal(w, http.StatusConflict, "OverlapActive", "previous cloud scheduled episode is still live")
					return
				}
			} else {
				live, _, _, _, err := d.episodeSessionState(ctx, rec.ActiveEpisode, nowUnix)
				if err != nil {
					d.approvalInternal(w, r, err)
					return
				}
				if live {
					if rec.Spec.OverlapPolicy != "allow" {
						writeApprovalRefusal(w, http.StatusConflict, "OverlapActive", "previous scheduled episode is still live")
						return
					}
				} else if rec.LastOutcome == schedule.OutcomeRunning {
					writeApprovalRefusal(w, http.StatusConflict, "PreviousFinishing", "the previous episode has ended and is being finished; try again in a minute")
					return
				}
			}
		}

		usage := st.Usage(id, now)
		if q := approval.EvaluateQuota(rec.Spec.Quotas, usage); !q.Allowed {
			writeApprovalRefusal(w, http.StatusForbidden, "QuotaExceeded", q.Reason)
			return
		}

		if okMem, memReason := d.checkMemoryAdmission(ctx, rec.Spec.MinFreeMemoryMB); !okMem {
			writeApprovalRefusal(w, http.StatusServiceUnavailable, "AdmissionRefused", memReason)
			return
		}

		candidates := d.orderedSchedulePresetCandidates(ctx, rec.Spec)
		var (
			selectedPreset string
			selectedEnv    []string
			selectedCloud  *cloudrunner.RunnerSpec
			selectedRaw    []byte
			selectedSHA    string
			firstToken     string
			lastStatus     int
			lastClass      string
			lastReason     string
			skipReasons    []string
		)
		for _, cand := range candidates {
			raw, candSHA := d.readSchedulePreset(cand)
			status, class, reason, allowed := d.checkStandingAllowanceForPreset(ctx, cand, candSHA, nowUnix)
			if allowed {
				runnerSpec, runnerErr := presetRunnerSpec(raw)
				if runnerErr != nil {
					status, class, reason = http.StatusBadRequest, "InvalidRunner", runnerErr.Error()
				} else if runnerSpec != nil && runnerSpec.IsCloudRun() {
					if blocked, detail, _ := d.checkCloudConcurrency(cand, *runnerSpec); !blocked {
						selectedPreset = cand
						selectedCloud = runnerSpec
						selectedRaw = raw
						selectedSHA = candSHA
						break
					} else {
						status, class, reason = http.StatusTooManyRequests, "CloudConcurrency", fmt.Sprintf("cloud concurrency cap reached for %s", detail)
					}
				} else {
					env, tokenErr := d.launchEnv(presetAgent(rec.Spec.Agent, raw, candSHA))
					if tokenErr == nil {
						selectedPreset, selectedEnv = cand, env
						break
					}
					status, class, reason = http.StatusConflict, "ClaudeTokenUnavailable", tokenErr.Error()
					if len(skipReasons) == 0 {
						firstToken = reason
					}
				}
			}
			lastStatus, lastClass, lastReason = status, class, reason
			skipReasons = append(skipReasons, fmt.Sprintf("%s: %s", cand, class))
		}
		if selectedPreset == "" {
			if firstToken != "" {
				writeApprovalRefusal(w, http.StatusConflict, "ClaudeTokenUnavailable", firstToken)
				return
			}
			if len(rec.Spec.FallbackPresets) == 0 {
				if lastStatus == http.StatusInternalServerError {
					d.approvalInternal(w, r, errors.New(lastReason))
					return
				}
				writeApprovalRefusal(w, lastStatus, lastClass, lastReason)
				return
			}
			writeApprovalRefusal(w, http.StatusForbidden, "AllowanceRequired", "all presets unavailable: "+strings.Join(skipReasons, "; "))
			return
		}

		if selectedCloud != nil {
			episodeID, execRef, err := d.dispatchCloudScheduledEpisode(ctx, rec, selectedPreset, selectedSHA, selectedRaw, *selectedCloud, now)
			if err != nil {
				writeApprovalRefusal(w, http.StatusBadGateway, "CloudDispatchFailed", err.Error())
				return
			}
			if err := st.RecordStartCloud(id, episodeID, selectedPreset, execRef.Name, execRef.ResultURI, now); err != nil {
				d.approvalInternal(w, r, err)
				return
			}
			updated, _ := st.Get(id)
			writeApprovalJSON(w, http.StatusAccepted, map[string]any{
				"v":               1,
				"status":          "launched",
				"id":              id,
				"episode_id":      episodeID,
				"preset_used":     selectedPreset,
				"cloud_execution": execRef.Name,
				"schedule":        d.buildSurfaceScheduleItem(st, updated, now),
			})
			return
		}

		episodeID, taskFile, err := d.spawnScheduledEpisodeWithOptions(ctx, rec, selectedPreset, now, selectedEnv, body.ConfirmDuplicate)
		if err != nil {
			var dupErr *episodeguard.DuplicateError
			if errors.As(err, &dupErr) {
				writeDuplicateEpisodeRefusal(w, dupErr)
				return
			}
			d.approvalInternal(w, r, err)
			return
		}
		if err := st.RecordStartWithPreset(id, episodeID, selectedPreset, now); err != nil {
			d.approvalInternal(w, r, err)
			return
		}
		updated, _ := st.Get(id)
		writeApprovalJSON(w, http.StatusAccepted, map[string]any{
			"v":           1,
			"status":      "launched",
			"id":          id,
			"episode_id":  episodeID,
			"preset_used": selectedPreset,
			"task_file":   taskFile,
			"schedule":    d.buildSurfaceScheduleItem(st, updated, now),
		})

	case "clear-orphan":
		id := strings.TrimSpace(body.ID)
		if id == "" {
			writeApprovalRefusal(w, http.StatusBadRequest, "BadRequest", "clear-orphan requires id")
			return
		}
		rec, ok := st.Get(id)
		if !ok {
			writeApprovalRefusal(w, http.StatusNotFound, "NotFound", "schedule not found: "+id)
			return
		}
		ep := strings.TrimSpace(rec.ActiveEpisode)
		if ep == "" {
			writeApprovalRefusal(w, http.StatusConflict, "NoActiveEpisode", "schedule has no active episode to clear")
			return
		}
		if strings.TrimSpace(rec.ActiveCloudExecution) != "" {
			writeApprovalRefusal(w, http.StatusConflict, "CloudEpisodeManaged", "active episode is a Cloud Run execution and reconciles via Cloud Run API")
			return
		}
		ctx, cancel := d.readCtx(r)
		defer cancel()

		d.schedulerMu.Lock()
		wait, hasWait := d.earlyEnd.waits[id]
		d.schedulerMu.Unlock()
		earlyReason := ""
		if hasWait && wait.Episode == ep {
			earlyReason = wait.Reason
		}

		runnerLive := false
		inFlight, lastActivity, activityUntil := d.activity.episodeActivity(now)
		if inFlight[ep] || activityUntil[ep].After(now) {
			runnerLive = true
		} else if ts, ok := lastActivity[ep]; ok && !ts.After(now) && now.Sub(ts) <= surface.DefaultWorkingWindow {
			runnerLive = true
		}
		if !runnerLive {
			_, everMinted, _, _, stateErr := d.episodeSessionState(ctx, ep, nowUnix)
			if stateErr == nil && !everMinted && rec.LastRunAtUnix > 0 && nowUnix-rec.LastRunAtUnix < schedulerLaunchGraceSeconds {
				runnerLive = true
			}
		}
		if !runnerLive {
			_, release, probeWhy := d.probeEpisodeEnd(ctx, ep, now)
			if release != nil {
				release()
			}
			switch probeWhy {
			case "lock_held", "count_ahead", "launch_lock_left", "in_flight", "not_quiet":
				runnerLive = true
			}
		}

		if !assistantail.ClearOrphanAllowed(ep != "", false, earlyReason, rec.Blocked.Kind, runnerLive) {
			if runnerLive {
				writeApprovalRefusal(w, http.StatusConflict, "EpisodeStillLive", "active local episode still has a live or freshly starting runner process")
				return
			}
			writeApprovalRefusal(w, http.StatusConflict, "NotOrphaned", "active episode is not in an orphaned overlap or count_absent state")
			return
		}

		revoked := 0
		if d.credentialsPath != "" {
			if _, statErr := os.Stat(d.credentialsPath); statErr == nil {
				if credErr := d.withCredentialsWriter(func(wr *store.Credentials) error {
					rows, listErr := wr.ListEpisodeSessions(ctx, ep)
					if listErr != nil {
						return listErr
					}
					for _, row := range rows {
						if err := wr.RevokeSession(ctx, row.CredentialID); err == nil {
							revoked++
						}
					}
					return nil
				}); credErr != nil {
					d.approvalInternal(w, r, credErr)
					return
				}
			}
		}
		d.noteEarlyEnd(id, "", "", nowUnix)
		if err := st.RecordFinish(id, ep, false, 0, "cleared orphaned local session from UI", now); err != nil {
			d.approvalInternal(w, r, err)
			return
		}
		updated, _ := st.Get(id)
		writeApprovalJSON(w, http.StatusOK, map[string]any{
			"v":                1,
			"cleared_episode":  ep,
			"revoked_sessions": revoked,
			"schedule":         d.buildSurfaceScheduleItem(st, updated, now),
		})

	default:
		writeApprovalRefusal(w, http.StatusBadRequest, "BadRequest", "action must be upsert, pause, resume, remove, run-now, or clear-orphan")
	}
}
