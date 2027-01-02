// Package schedule manages the durable standing-schedule and multi-window quota
// ledger for AILANG World (design_docs/planned/w-standing-schedules-and-quotas.md).
//
// It stores schedules and bounded run history atomically (temp file + rename,
// mode 0600) in a dedicated JSON file (e.g. <worldDir>/schedules.json) so it
// never alters credentials.db schema versions.
package schedule

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"sync"
	"time"

	"github.com/sunholo-data/ailang-world/host/approval"
)

const (
	// StoreSchema is the on-disk schema version of schedules.json.
	StoreSchema = "world/schedules-store/v1"

	// MaxRunHistory caps retained run records so schedules.json stays bounded.
	MaxRunHistory = 500

	// Run outcome values recorded in RunRecord.Outcome.
	OutcomeRunning = "running"
	OutcomeOK      = "ok"
	OutcomeFailed  = "failed"
	OutcomeSkipped = "skipped"

	// Harm grade levels recorded in RunRecord.HarmGrade (Issue #1210).
	HarmH0 = "H0"
	HarmH1 = "H1"
	HarmH2 = "H2"
	HarmH3 = "H3"

	// DefaultAutonomyWindowDays is the default rolling window for AutonomySummary.
	DefaultAutonomyWindowDays = 30
)

var (
	// ErrNotFound is returned when a schedule ID does not exist in the store.
	ErrNotFound = errors.New("schedule: not found")
)

// WorldReportSummary stores compact World MCP tool-call telemetry reported by
// an ephemeral in-container ailang-worldd sidecar (e.g. Cloud Run executor).
type WorldReportSummary struct {
	TotalCalls      int            `json:"total_calls"`
	CallsByTool     map[string]int `json:"calls_by_tool,omitempty"`
	CheckCalls      int            `json:"check_calls,omitempty"`
	VerifyCalls     int            `json:"verify_calls,omitempty"`
	PlanRefusals    int            `json:"plan_refusals,omitempty"`
	HandlerRefusals int            `json:"handler_refusals,omitempty"`
	FirstAt         string         `json:"first_at,omitempty"`
	LastAt          string         `json:"last_at,omitempty"`
}

func cloneWorldReport(r *WorldReportSummary) *WorldReportSummary {
	if r == nil {
		return nil
	}
	cp := *r
	if len(r.CallsByTool) > 0 {
		cp.CallsByTool = make(map[string]int, len(r.CallsByTool))
		for k, v := range r.CallsByTool {
			cp.CallsByTool[k] = v
		}
	}
	return &cp
}

// ScheduleRecord combines a validated ScheduleSpec with its runtime state.
type ScheduleRecord struct {
	Blocked                     BlockState                   `json:"blocked,omitzero"`
	Spec                        approval.ScheduleSpec        `json:"spec"`
	Paused                      bool                         `json:"paused,omitempty"`
	PauseReason                 string                       `json:"pause_reason,omitempty"`
	Breaker                     approval.CircuitBreakerState `json:"breaker,omitempty"`
	ActiveEpisode               string                       `json:"active_episode,omitempty"`
	ActiveCloudExecution        string                       `json:"active_cloud_execution,omitempty"`
	ActiveCloudResultURI        string                       `json:"active_cloud_result_uri,omitempty"`
	ActiveCloudPreset           string                       `json:"active_cloud_preset,omitempty"`
	AwaitingReviewEpisode       string                       `json:"awaiting_review_episode,omitempty"`
	LastRunAtUnix               int64                        `json:"last_run_at_unix,omitempty"`
	LastOutcome                 string                       `json:"last_outcome,omitempty"`
	NextRunAtUnix               int64                        `json:"next_run_at_unix,omitempty"`
	LastMissionCommit           string                       `json:"last_mission_commit,omitempty"`
	LastDeliveryStatus          string                       `json:"last_delivery_status,omitempty"`
	LastPRNumber                int                          `json:"last_pr_number,omitempty"`
	LastPRURL                   string                       `json:"last_pr_url,omitempty"`
	LastDeliveryNote            string                       `json:"last_delivery_note,omitempty"`
	LastDeliveryAllowedPathsSHA string                       `json:"last_delivery_allowed_paths_sha,omitempty"`
	LastWorldReport             *WorldReportSummary          `json:"last_world_report,omitempty"`
	CreatedAtUnix               int64                        `json:"created_at_unix"`
	UpdatedAtUnix               int64                        `json:"updated_at_unix"`
}

// RunRecord captures one scheduled run (or skipped trigger) for quota accounting.
type RunRecord struct {
	ScheduleID     string              `json:"schedule_id"`
	EpisodeID      string              `json:"episode_id,omitempty"`
	PresetUsed     string              `json:"preset_used,omitempty"`
	StartedAtUnix  int64               `json:"started_at_unix"`
	FinishedAtUnix int64               `json:"finished_at_unix,omitempty"`
	Outcome        string              `json:"outcome"`
	CostUSD        float64             `json:"cost_usd,omitempty"`
	Reason         string              `json:"reason,omitempty"`
	HarmGrade      string              `json:"harm_grade,omitempty"`
	HarmReason     string              `json:"harm_reason,omitempty"`
	Runner         string              `json:"runner,omitempty"`
	CloudExecution string              `json:"cloud_execution,omitempty"`
	Branch         string              `json:"branch,omitempty"`
	PRNumber       int                 `json:"pr_number,omitempty"`
	PRURL          string              `json:"pr_url,omitempty"`
	DeliveryStatus string              `json:"delivery_status,omitempty"`
	DeliveryNote   string              `json:"delivery_note,omitempty"`
	WorldReport    *WorldReportSummary `json:"world_report,omitempty"`
}

// AutonomySummary aggregates rolling harm-grade evidence for a schedule's
// (preset, action_type) pair to inform promotion and demotion on the autonomy ladder.
type AutonomySummary struct {
	Preset        string `json:"preset"`
	ActionType    string `json:"action_type"`
	CleanStreakH0 int    `json:"clean_streak_h0"`
	CountH0       int    `json:"h0"`
	CountH1       int    `json:"h1"`
	CountH2       int    `json:"h2"`
	CountH3       int    `json:"h3"`
	WindowDays    int    `json:"window_days"`
	Hint          string `json:"hint,omitempty"`
}

// TotalRuns returns the total number of graded runs in the summary window.
func (a AutonomySummary) TotalRuns() int {
	return a.CountH0 + a.CountH1 + a.CountH2 + a.CountH3
}

// ComputeHarmGrade classifies a completed or skipped scheduled run into H0..H3.
//   - H3: circuit breaker tripped (or repeated breaker pause)
//   - H2: delivery review friction (downgraded_to_draft, failed, delivery_failed)
//   - H1: contained episode failure
//   - H0: clean run or clean skip
func ComputeHarmGrade(outcome, deliveryStatus, reason string, breakerTripped bool) (grade, harmReason string) {
	if breakerTripped {
		return HarmH3, "circuit breaker tripped"
	}
	switch deliveryStatus {
	case "downgraded_to_draft", "failed", "delivery_failed":
		return HarmH2, "delivery review friction (" + deliveryStatus + ")"
	}
	switch outcome {
	case OutcomeFailed:
		return HarmH1, "contained episode failure"
	case OutcomeOK:
		return HarmH0, "clean run"
	case OutcomeSkipped:
		return HarmH0, "clean skip"
	default:
		return "", ""
	}
}

type storeFile struct {
	Schema    string                    `json:"schema"`
	Schedules map[string]ScheduleRecord `json:"schedules"`
	Runs      []RunRecord               `json:"runs,omitempty"`
}

// Store provides thread-safe, atomically persisted access to standing schedules
// and their rolling multi-window quota ledger.
type Store struct {
	mu          sync.Mutex
	path        string
	data        storeFile
	fileLoaded  bool
	fileModTime time.Time
	fileSize    int64
}

// Open loads an existing schedules.json or initializes an empty in-memory store
// when path does not exist yet.
func Open(path string) (*Store, error) {
	s := &Store{
		path: path,
		data: storeFile{
			Schema:    StoreSchema,
			Schedules: map[string]ScheduleRecord{},
		},
	}
	if path == "" {
		return s, nil
	}
	if err := s.loadLocked(); err != nil {
		return nil, err
	}
	return s, nil
}

func (s *Store) loadLocked() error {
	info, err := os.Stat(s.path)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			s.fileLoaded = false
			s.fileModTime = time.Time{}
			s.fileSize = 0
			s.data = storeFile{
				Schema:    StoreSchema,
				Schedules: map[string]ScheduleRecord{},
			}
			return nil
		}
		return fmt.Errorf("schedule: stat %s: %w", s.path, err)
	}
	raw, err := os.ReadFile(s.path)
	if err != nil {
		return fmt.Errorf("schedule: read %s: %w", s.path, err)
	}
	if len(raw) == 0 {
		s.fileLoaded = true
		s.fileModTime = info.ModTime()
		s.fileSize = info.Size()
		s.data = storeFile{
			Schema:    StoreSchema,
			Schedules: map[string]ScheduleRecord{},
		}
		return nil
	}
	var parsed storeFile
	if err := json.Unmarshal(raw, &parsed); err != nil {
		return fmt.Errorf("schedule: parse %s: %w", s.path, err)
	}
	if parsed.Schema != "" && parsed.Schema != StoreSchema {
		return fmt.Errorf("schedule: unsupported schema %q (want %q)", parsed.Schema, StoreSchema)
	}
	if parsed.Schedules == nil {
		parsed.Schedules = map[string]ScheduleRecord{}
	}
	parsed.Schema = StoreSchema
	s.data = parsed
	s.fileLoaded = true
	s.fileModTime = info.ModTime()
	s.fileSize = info.Size()
	return nil
}

// reloadIfChangedLocked hot-reloads schedules.json whenever an external writer
// (e.g. `ailang-worldd schedule add`) creates, updates, or removes the file.
func (s *Store) reloadIfChangedLocked() error {
	if s.path == "" {
		return nil
	}
	info, err := os.Stat(s.path)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			if s.fileLoaded {
				return s.loadLocked()
			}
			return nil
		}
		return err
	}
	if !s.fileLoaded || !info.ModTime().Equal(s.fileModTime) || info.Size() != s.fileSize {
		return s.loadLocked()
	}
	return nil
}

// SetBlocked persists a change in the schedule's block reason.
func (s *Store) SetBlocked(id, kind, detail string, now time.Time) (bool, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if err := s.reloadIfChangedLocked(); err != nil {
		return false, err
	}
	old, ok := s.data.Schedules[id]
	if !ok {
		return false, fmt.Errorf("%w: %s", ErrNotFound, id)
	}
	if kind == "" {
		detail = ""
	}
	if !BlockChanged(old.Blocked.Kind, old.Blocked.Detail, kind, detail) {
		return false, nil
	}
	rec := old
	rec.Blocked = BlockState{}
	if kind != "" {
		rec.Blocked = BlockState{Kind: kind, Detail: detail, SinceUnix: now.Unix()}
	}
	s.data.Schedules[id] = rec
	if err := s.saveLocked(); err != nil {
		s.data.Schedules[id] = old
		return false, err
	}
	return true, nil
}

// Path returns the backing file path of the store.
func (s *Store) Path() string {
	return s.path
}

// List returns all schedules sorted deterministically by ID.
func (s *Store) List() []ScheduleRecord {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.reloadIfChangedLocked()
	out := make([]ScheduleRecord, 0, len(s.data.Schedules))
	for _, rec := range s.data.Schedules {
		out = append(out, rec)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Spec.ID < out[j].Spec.ID })
	return out
}

// Get returns a single schedule by ID.
func (s *Store) Get(id string) (ScheduleRecord, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.reloadIfChangedLocked()
	rec, ok := s.data.Schedules[id]
	return rec, ok
}

// Runs returns a copy of recent run records (optionally filtered to scheduleID
// when non-empty).
func (s *Store) Runs(scheduleID string) []RunRecord {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.reloadIfChangedLocked()
	out := make([]RunRecord, 0, len(s.data.Runs))
	for _, r := range s.data.Runs {
		if scheduleID != "" && r.ScheduleID != scheduleID {
			continue
		}
		out = append(out, r)
	}
	return out
}

// Upsert validates spec, inserts or updates the schedule, recomputes its next
// scheduled wakeup, and persists atomically.
func (s *Store) Upsert(spec approval.ScheduleSpec, now time.Time) (ScheduleRecord, error) {
	if spec.Schema == "" {
		spec.Schema = approval.ScheduleSchema
	}
	if spec.OverlapPolicy == "" {
		spec.OverlapPolicy = "skip"
	}
	if err := spec.Validate(); err != nil {
		return ScheduleRecord{}, err
	}
	nowUTC := now.UTC()
	nowUnix := nowUTC.Unix()

	s.mu.Lock()
	defer s.mu.Unlock()
	if err := s.reloadIfChangedLocked(); err != nil {
		return ScheduleRecord{}, err
	}

	rec, exists := s.data.Schedules[spec.ID]
	if !exists {
		rec = ScheduleRecord{
			CreatedAtUnix: nowUnix,
		}
	}
	rec.Blocked = BlockState{}
	rec.Spec = spec
	rec.UpdatedAtUnix = nowUnix
	rec.NextRunAtUnix = computeNextRun(spec, rec.LastRunAtUnix, nowUTC)

	s.data.Schedules[spec.ID] = rec
	if err := s.saveLocked(); err != nil {
		return ScheduleRecord{}, err
	}
	return rec, nil
}

// Remove deletes a schedule by ID.
func (s *Store) Remove(id string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if err := s.reloadIfChangedLocked(); err != nil {
		return err
	}
	if _, ok := s.data.Schedules[id]; !ok {
		return fmt.Errorf("%w: %s", ErrNotFound, id)
	}
	delete(s.data.Schedules, id)
	return s.saveLocked()
}

// SetPaused pauses or resumes a schedule. Resuming clears any circuit-breaker
// pause and resets consecutive failures so the operator explicitly regains control.
func (s *Store) SetPaused(id string, paused bool, reason string, now time.Time) (ScheduleRecord, error) {
	nowUTC := now.UTC()
	nowUnix := nowUTC.Unix()

	s.mu.Lock()
	defer s.mu.Unlock()
	if err := s.reloadIfChangedLocked(); err != nil {
		return ScheduleRecord{}, err
	}
	rec, ok := s.data.Schedules[id]
	if !ok {
		return ScheduleRecord{}, fmt.Errorf("%w: %s", ErrNotFound, id)
	}
	rec.Blocked = BlockState{}
	rec.Paused = paused
	if paused {
		rec.PauseReason = reason
	} else {
		rec.PauseReason = ""
		rec.AwaitingReviewEpisode = ""
		rec.Breaker.Paused = false
		rec.Breaker.PauseReason = ""
		rec.Breaker.PausedAtUnix = 0
		rec.Breaker.CooldownUntilUnix = 0
		rec.Breaker.ConsecutiveFailures = 0
		rec.NextRunAtUnix = computeNextRun(rec.Spec, rec.LastRunAtUnix, nowUTC)
	}
	rec.UpdatedAtUnix = nowUnix
	s.data.Schedules[id] = rec
	if err := s.saveLocked(); err != nil {
		return ScheduleRecord{}, err
	}
	return rec, nil
}

// SetAwaitingReview records (or clears, when episodeID is empty) the finished
// episode whose unmerged worktree is awaiting operator review before the next
// scheduled run may fire.
func (s *Store) SetAwaitingReview(id, episodeID string, now time.Time) (ScheduleRecord, error) {
	nowUnix := now.UTC().Unix()

	s.mu.Lock()
	defer s.mu.Unlock()
	if err := s.reloadIfChangedLocked(); err != nil {
		return ScheduleRecord{}, err
	}
	rec, ok := s.data.Schedules[id]
	if !ok {
		return ScheduleRecord{}, fmt.Errorf("%w: %s", ErrNotFound, id)
	}
	if rec.AwaitingReviewEpisode != episodeID {
		rec.Blocked = BlockState{}
	}
	rec.AwaitingReviewEpisode = episodeID
	rec.UpdatedAtUnix = nowUnix
	s.data.Schedules[id] = rec
	if err := s.saveLocked(); err != nil {
		return ScheduleRecord{}, err
	}
	return rec, nil
}

// AllowedPathsDigest returns a deterministic, order- and duplicate-insensitive
// SHA-256 hex digest of a schedule's delivery_guardrails.allowed_paths list.
// Even an empty list yields a non-empty digest so records stamped at downgrade
// time are distinguishable from legacy records with no recorded digest.
func AllowedPathsDigest(allowedPaths []string) string {
	h := sha256.New()
	if len(allowedPaths) > 0 {
		sorted := append([]string(nil), allowedPaths...)
		sort.Strings(sorted)
		prev := ""
		for i, p := range sorted {
			if i > 0 && p == prev {
				continue
			}
			prev = p
			_, _ = fmt.Fprintf(h, "%d:%s\n", len(p), p)
		}
	}
	return hex.EncodeToString(h.Sum(nil))
}

// RecordDelivery records the host-side mission-branch commit and delivery outcome
// (worktree_only, chained, draft_pr, merged, downgraded_to_draft, etc.) for schedule id.
func (s *Store) RecordDelivery(id, commitSHA, status string, prNumber int, prURL, note string, now time.Time) error {
	nowUnix := now.UTC().Unix()

	s.mu.Lock()
	defer s.mu.Unlock()
	if err := s.reloadIfChangedLocked(); err != nil {
		return err
	}
	rec, ok := s.data.Schedules[id]
	if !ok {
		return fmt.Errorf("%w: %s", ErrNotFound, id)
	}
	if commitSHA != "" {
		rec.LastMissionCommit = commitSHA
	}
	rec.LastDeliveryStatus = status
	if prNumber > 0 {
		rec.LastPRNumber = prNumber
	}
	if prURL != "" {
		rec.LastPRURL = prURL
	}
	rec.LastDeliveryNote = note
	if status == "downgraded_to_draft" {
		rec.LastDeliveryAllowedPathsSHA = AllowedPathsDigest(rec.Spec.DeliveryGuardrails.AllowedPaths)
	} else {
		rec.LastDeliveryAllowedPathsSHA = ""
	}
	rec.UpdatedAtUnix = nowUnix
	s.data.Schedules[id] = rec
	for i := len(s.data.Runs) - 1; i >= 0; i-- {
		r := &s.data.Runs[i]
		if r.ScheduleID == id && r.Outcome != OutcomeSkipped {
			r.DeliveryStatus = status
			r.DeliveryNote = note
			if prNumber > 0 {
				r.PRNumber = prNumber
			}
			if prURL != "" {
				r.PRURL = prURL
			}
			break
		}
	}
	return s.saveLocked()
}

// RecordWorldReport attaches World MCP tool-call telemetry from an episode
// report to the schedule's latest summary and matching RunRecord.
func (s *Store) RecordWorldReport(scheduleID, episodeID string, rep *WorldReportSummary) error {
	if rep == nil {
		return nil
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if err := s.reloadIfChangedLocked(); err != nil {
		return err
	}
	rec, ok := s.data.Schedules[scheduleID]
	if !ok {
		return fmt.Errorf("%w: %s", ErrNotFound, scheduleID)
	}
	rec.LastWorldReport = cloneWorldReport(rep)
	s.data.Schedules[scheduleID] = rec
	for i := len(s.data.Runs) - 1; i >= 0; i-- {
		r := &s.data.Runs[i]
		if r.ScheduleID == scheduleID && (episodeID == "" || r.EpisodeID == episodeID) {
			r.WorldReport = cloneWorldReport(rep)
			break
		}
	}
	return s.saveLocked()
}

// RecordHarmGrade updates the harm grade and reason on the matching RunRecord
// (latest run for scheduleID, optionally matched by episodeID) and persists atomically.
func (s *Store) RecordHarmGrade(scheduleID, episodeID, grade, reason string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if err := s.reloadIfChangedLocked(); err != nil {
		return err
	}
	if _, ok := s.data.Schedules[scheduleID]; !ok {
		return fmt.Errorf("%w: %s", ErrNotFound, scheduleID)
	}
	for i := len(s.data.Runs) - 1; i >= 0; i-- {
		r := &s.data.Runs[i]
		if r.ScheduleID == scheduleID && (episodeID == "" || r.EpisodeID == episodeID) {
			r.HarmGrade = grade
			r.HarmReason = reason
			return s.saveLocked()
		}
	}
	return nil
}

// AutonomySummary computes rolling harm-grade counts and consecutive H0 streak
// for scheduleID over windowDays (defaulting to 30 when <= 0).
func (s *Store) AutonomySummary(scheduleID string, now time.Time, windowDays int) AutonomySummary {
	if windowDays <= 0 {
		windowDays = DefaultAutonomyWindowDays
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	s.reloadIfChangedLocked()

	rec := s.data.Schedules[scheduleID]
	actionType := rec.Spec.DeliveryMode
	if actionType == "" {
		actionType = approval.DeliveryModeWorktreeOnly
	}
	summary := AutonomySummary{
		Preset:     rec.Spec.Preset,
		ActionType: actionType,
		WindowDays: windowDays,
	}

	cutoff := now.UTC().Add(-time.Duration(windowDays) * 24 * time.Hour).Unix()
	for _, r := range s.data.Runs {
		if r.ScheduleID != scheduleID || r.Outcome == OutcomeRunning || r.StartedAtUnix < cutoff {
			continue
		}
		grade := r.HarmGrade
		if grade == "" {
			grade, _ = ComputeHarmGrade(r.Outcome, "", r.Reason, false)
		}
		switch grade {
		case HarmH0:
			summary.CountH0++
		case HarmH1:
			summary.CountH1++
		case HarmH2:
			summary.CountH2++
		case HarmH3:
			summary.CountH3++
		}
	}

	for i := len(s.data.Runs) - 1; i >= 0; i-- {
		r := s.data.Runs[i]
		if r.ScheduleID != scheduleID || r.Outcome == OutcomeRunning || r.StartedAtUnix < cutoff {
			continue
		}
		grade := r.HarmGrade
		if grade == "" {
			grade, _ = ComputeHarmGrade(r.Outcome, "", r.Reason, false)
		}
		if grade == HarmH0 {
			summary.CleanStreakH0++
		} else {
			break
		}
	}

	switch {
	case summary.CountH3 > 0 || summary.CountH2 >= 2:
		summary.Hint = "demote_watch"
	case summary.ActionType == approval.DeliveryModeAutoDraftPR && summary.CleanStreakH0 >= 10 && summary.CountH2 == 0 && summary.CountH3 == 0:
		summary.Hint = "promote_ready"
	}
	return summary
}

// Usage computes rolling UTC daily (since 00:00 UTC today), 7-day weekly, and
// 30-day monthly run counts and USD spend for scheduleID, ignoring skipped runs.
func (s *Store) Usage(scheduleID string, now time.Time) approval.QuotaUsage {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.reloadIfChangedLocked()
	return s.usageLocked(scheduleID, now)
}

func (s *Store) usageLocked(scheduleID string, now time.Time) approval.QuotaUsage {
	u := now.UTC()
	dayStart := time.Date(u.Year(), u.Month(), u.Day(), 0, 0, 0, 0, time.UTC).Unix()
	weekStart := u.Add(-7 * 24 * time.Hour).Unix()
	monthStart := u.Add(-30 * 24 * time.Hour).Unix()

	var usage approval.QuotaUsage
	for _, r := range s.data.Runs {
		if r.ScheduleID != scheduleID || r.Outcome == OutcomeSkipped {
			continue
		}
		if r.StartedAtUnix >= monthStart {
			usage.MonthlyRuns++
			usage.MonthlyCostUSD += r.CostUSD
		}
		if r.StartedAtUnix >= weekStart {
			usage.WeeklyRuns++
			usage.WeeklyCostUSD += r.CostUSD
		}
		if r.StartedAtUnix >= dayStart {
			usage.DailyRuns++
			usage.DailyCostUSD += r.CostUSD
		}
	}
	return usage
}

// DueRefusal gives the stable kind and detail alongside the existing diagnostic.
type DueRefusal struct {
	Kind, Detail, Text string
}

// EvaluateDue checks whether schedule id is eligible and due to fire at now.
// It checks: existence, pause state, overlap guard, preset digest drift,
// circuit breaker, multi-window quotas, and trigger timing.
//
// A failed reload leaves the schedule unevaluated so stale state cannot
// authorize a launch or overwrite the file with an automatic pause.
// If preset drift triggers PauseOnDrift, the schedule is auto-paused and persisted.
func (s *Store) EvaluateDue(id string, currentPresetSHA string, activeLive bool, now time.Time) (bool, DueRefusal) {
	nowUTC := now.UTC()
	nowUnix := nowUTC.Unix()

	s.mu.Lock()
	defer s.mu.Unlock()
	if err := s.reloadIfChangedLocked(); err != nil {
		return false, DueRefusal{Text: err.Error()}
	}

	rec, ok := s.data.Schedules[id]
	if !ok {
		return false, DueRefusal{Text: "schedule not found"}
	}
	if rec.Paused {
		if rec.PauseReason != "" {
			return false, DueRefusal{Kind: "paused", Text: "paused: " + rec.PauseReason}
		}
		return false, DueRefusal{Kind: "paused", Text: "paused"}
	}
	if rec.AwaitingReviewEpisode != "" {
		return false, DueRefusal{"awaiting_review", rec.AwaitingReviewEpisode, fmt.Sprintf("awaiting review of episode %s", rec.AwaitingReviewEpisode)}
	}
	if activeLive && rec.Spec.OverlapPolicy != "allow" {
		return false, DueRefusal{"overlap", rec.ActiveEpisode, "previous episode is still live"}
	}
	presetDrifted := rec.Spec.PresetSHA256 != "" && currentPresetSHA != "" && rec.Spec.PresetSHA256 != currentPresetSHA
	if okBreaker, reason := approval.EvaluateCircuitBreaker(rec.Spec.CircuitBreaker, rec.Breaker, presetDrifted, nowUnix); !okBreaker {
		if presetDrifted && rec.Spec.CircuitBreaker.PauseOnDrift {
			rec.Blocked = BlockState{}
			rec.Paused = true
			rec.PauseReason = reason
			rec.Breaker.Paused = true
			rec.Breaker.PauseReason = reason
			rec.Breaker.PausedAtUnix = nowUnix
			rec.UpdatedAtUnix = nowUnix
			s.data.Schedules[id] = rec
			_ = s.saveLocked()
		}
		ref := DueRefusal{Text: reason}
		if rec.Spec.CircuitBreaker.Validate() == nil {
			switch {
			case rec.Paused || rec.Breaker.Paused:
				ref.Kind = "paused"
			case rec.Breaker.CooldownUntilUnix > 0 && nowUnix < rec.Breaker.CooldownUntilUnix:
				ref.Kind, ref.Detail = "cooldown", strconv.FormatInt(rec.Breaker.CooldownUntilUnix, 10)
			case rec.Spec.CircuitBreaker.MaxConsecutiveFailures > 0 && rec.Breaker.ConsecutiveFailures >= rec.Spec.CircuitBreaker.MaxConsecutiveFailures:
				ref.Kind, ref.Detail = "breaker_limit", strconv.Itoa(rec.Spec.CircuitBreaker.MaxConsecutiveFailures)
			}
		}
		return false, ref
	}
	usage := s.usageLocked(id, nowUTC)
	if q := approval.EvaluateQuota(rec.Spec.Quotas, usage); !q.Allowed {
		if q.Window == "" {
			return false, DueRefusal{Text: q.Reason}
		}
		return false, DueRefusal{"quota", q.Window, q.Reason}
	}
	switch rec.Spec.TriggerKind {
	case "event":
		return false, DueRefusal{Kind: "event", Text: "event-triggered schedule requires an explicit trigger"}
	case "cron", "interval":
		if rec.NextRunAtUnix == 0 {
			return false, DueRefusal{Kind: "not_due", Text: "no next scheduled run"}
		}
		if nowUnix < rec.NextRunAtUnix {
			return false, DueRefusal{Kind: "not_due", Text: "not yet due"}
		}
		return true, DueRefusal{}
	default:
		return false, DueRefusal{Text: fmt.Sprintf("unsupported trigger kind %q", rec.Spec.TriggerKind)}
	}
}

// RecordStart records the start of an episode for scheduleID, advances
// LastRunAtUnix and NextRunAtUnix, and persists atomically.
func (s *Store) RecordStart(scheduleID, episodeID string, now time.Time) error {
	return s.RecordStartWithPreset(scheduleID, episodeID, "", now)
}

// RecordStartWithPreset records the start of an episode for scheduleID along with
// the preset (primary or fallback) that actually launched, advances LastRunAtUnix
// and NextRunAtUnix, and persists atomically.
func (s *Store) RecordStartWithPreset(scheduleID, episodeID, presetUsed string, now time.Time) error {
	return s.recordStart(scheduleID, episodeID, presetUsed, "", "", now)
}

// RecordStartCloud records the start of a Cloud Run scheduled episode along with
// its execution handle and GCS result URI, advancing LastRunAtUnix and NextRunAtUnix.
func (s *Store) RecordStartCloud(scheduleID, episodeID, presetUsed, cloudExecution, cloudResultURI string, now time.Time) error {
	return s.recordStart(scheduleID, episodeID, presetUsed, cloudExecution, cloudResultURI, now)
}

func (s *Store) recordStart(scheduleID, episodeID, presetUsed, cloudExecution, cloudResultURI string, now time.Time) error {
	nowUTC := now.UTC()
	nowUnix := nowUTC.Unix()

	s.mu.Lock()
	defer s.mu.Unlock()
	if err := s.reloadIfChangedLocked(); err != nil {
		return err
	}
	rec, ok := s.data.Schedules[scheduleID]
	if !ok {
		return fmt.Errorf("%w: %s", ErrNotFound, scheduleID)
	}
	rec.Blocked = BlockState{}
	rec.ActiveEpisode = episodeID
	rec.ActiveCloudExecution = cloudExecution
	rec.ActiveCloudResultURI = cloudResultURI
	if cloudExecution != "" {
		rec.ActiveCloudPreset = presetUsed
	} else {
		rec.ActiveCloudPreset = ""
	}
	rec.AwaitingReviewEpisode = ""
	rec.LastRunAtUnix = nowUnix
	rec.LastOutcome = OutcomeRunning
	rec.NextRunAtUnix = computeNextRun(rec.Spec, nowUnix, nowUTC)
	rec.UpdatedAtUnix = nowUnix
	s.data.Schedules[scheduleID] = rec

	runRec := RunRecord{
		ScheduleID:    scheduleID,
		EpisodeID:     episodeID,
		PresetUsed:    presetUsed,
		StartedAtUnix: nowUnix,
		Outcome:       OutcomeRunning,
	}
	if cloudExecution != "" {
		runRec.Runner = "cloud_run"
		runRec.CloudExecution = cloudExecution
		if rec.Spec.BranchMode == approval.BranchModeContinue && rec.Spec.MissionBranch != "" {
			runRec.Branch = rec.Spec.MissionBranch
		} else if episodeID != "" {
			runRec.Branch = "world/" + episodeID
		}
	}
	s.data.Runs = append(s.data.Runs, runRec)
	s.pruneRunsLocked()
	return s.saveLocked()
}

// RecordSkip records a skipped scheduled trigger (for example due to memory
// admission gate or all fallback presets lacking an active standing allowance).
// Skipped runs are ignored by quota usage accounting and NEVER increment
// circuit-breaker consecutive failures or alter NextRunAtUnix / Blocked.
func (s *Store) RecordSkip(scheduleID, reason string, now time.Time) error {
	nowUTC := now.UTC()
	nowUnix := nowUTC.Unix()

	s.mu.Lock()
	defer s.mu.Unlock()
	if err := s.reloadIfChangedLocked(); err != nil {
		return err
	}
	rec, ok := s.data.Schedules[scheduleID]
	if !ok {
		return fmt.Errorf("%w: %s", ErrNotFound, scheduleID)
	}
	rec.LastOutcome = OutcomeSkipped
	rec.UpdatedAtUnix = nowUnix
	s.data.Schedules[scheduleID] = rec

	grade, harmReason := ComputeHarmGrade(OutcomeSkipped, "", reason, false)
	s.data.Runs = append(s.data.Runs, RunRecord{
		ScheduleID:     scheduleID,
		StartedAtUnix:  nowUnix,
		FinishedAtUnix: nowUnix,
		Outcome:        OutcomeSkipped,
		Reason:         reason,
		HarmGrade:      grade,
		HarmReason:     harmReason,
	})
	s.pruneRunsLocked()
	return s.saveLocked()
}

// RecordQuotaFailover finishes a running episode as OutcomeSkipped when a
// mid-run provider quota/rate-limit/auth failure triggers automatic failover to
// a fallback preset. It clears ActiveEpisode and Blocked, preserves PresetUsed
// on the skipped run record, and NEVER increments circuit-breaker consecutive
// failures, pauses the schedule, sets AwaitingReviewEpisode, or counts toward
// rolling quota usage.
func (s *Store) RecordQuotaFailover(scheduleID, episodeID, reason string, now time.Time) error {
	nowUTC := now.UTC()
	nowUnix := nowUTC.Unix()

	s.mu.Lock()
	defer s.mu.Unlock()
	if err := s.reloadIfChangedLocked(); err != nil {
		return err
	}
	rec, ok := s.data.Schedules[scheduleID]
	if !ok {
		return fmt.Errorf("%w: %s", ErrNotFound, scheduleID)
	}
	if rec.ActiveEpisode == episodeID || episodeID == "" {
		rec.ActiveEpisode = ""
		rec.ActiveCloudExecution = ""
		rec.ActiveCloudResultURI = ""
		rec.ActiveCloudPreset = ""
	}
	rec.Blocked = BlockState{}
	rec.LastOutcome = OutcomeSkipped
	rec.UpdatedAtUnix = nowUnix
	s.data.Schedules[scheduleID] = rec

	grade, harmReason := ComputeHarmGrade(OutcomeSkipped, "", reason, false)
	updated := false
	for i := len(s.data.Runs) - 1; i >= 0; i-- {
		r := &s.data.Runs[i]
		if r.ScheduleID == scheduleID && (episodeID == "" || r.EpisodeID == episodeID) && r.Outcome == OutcomeRunning {
			r.FinishedAtUnix = nowUnix
			r.Outcome = OutcomeSkipped
			r.Reason = reason
			r.HarmGrade = grade
			r.HarmReason = harmReason
			updated = true
			break
		}
	}
	if !updated {
		s.data.Runs = append(s.data.Runs, RunRecord{
			ScheduleID:     scheduleID,
			EpisodeID:      episodeID,
			StartedAtUnix:  nowUnix,
			FinishedAtUnix: nowUnix,
			Outcome:        OutcomeSkipped,
			Reason:         reason,
			HarmGrade:      grade,
			HarmReason:     harmReason,
		})
	}
	s.pruneRunsLocked()
	return s.saveLocked()
}

// RecordFinish records completion of a scheduled episode, updates cost and
// circuit-breaker state (auto-pausing if max consecutive failures is reached),
// and persists atomically.
func (s *Store) RecordFinish(scheduleID, episodeID string, succeeded bool, costUSD float64, reason string, now time.Time) error {
	nowUTC := now.UTC()
	nowUnix := nowUTC.Unix()

	s.mu.Lock()
	defer s.mu.Unlock()
	if err := s.reloadIfChangedLocked(); err != nil {
		return err
	}
	rec, ok := s.data.Schedules[scheduleID]
	if !ok {
		return fmt.Errorf("%w: %s", ErrNotFound, scheduleID)
	}
	outcome := OutcomeOK
	if !succeeded {
		outcome = OutcomeFailed
	}
	if rec.ActiveEpisode == episodeID || episodeID == "" {
		rec.ActiveEpisode = ""
		rec.ActiveCloudExecution = ""
		rec.ActiveCloudResultURI = ""
		rec.ActiveCloudPreset = ""
	}
	rec.Blocked = BlockState{}
	rec.LastOutcome = outcome
	rec.Breaker = approval.RecordOutcome(rec.Spec.CircuitBreaker, rec.Breaker, succeeded, reason, nowUnix)
	if rec.Breaker.Paused {
		rec.Paused = true
		rec.PauseReason = rec.Breaker.PauseReason
	}
	rec.UpdatedAtUnix = nowUnix
	s.data.Schedules[scheduleID] = rec

	breakerTripped := !succeeded && rec.Breaker.Paused
	grade, harmReason := ComputeHarmGrade(outcome, "", reason, breakerTripped)
	updated := false
	for i := len(s.data.Runs) - 1; i >= 0; i-- {
		r := &s.data.Runs[i]
		if r.ScheduleID == scheduleID && (episodeID == "" || r.EpisodeID == episodeID) && r.Outcome == OutcomeRunning {
			r.FinishedAtUnix = nowUnix
			r.Outcome = outcome
			r.CostUSD = costUSD
			r.Reason = reason
			r.HarmGrade = grade
			r.HarmReason = harmReason
			updated = true
			break
		}
	}
	if !updated {
		s.data.Runs = append(s.data.Runs, RunRecord{
			ScheduleID:     scheduleID,
			EpisodeID:      episodeID,
			StartedAtUnix:  nowUnix,
			FinishedAtUnix: nowUnix,
			Outcome:        outcome,
			CostUSD:        costUSD,
			Reason:         reason,
			HarmGrade:      grade,
			HarmReason:     harmReason,
		})
	}
	s.pruneRunsLocked()
	return s.saveLocked()
}

func (s *Store) pruneRunsLocked() {
	if len(s.data.Runs) > MaxRunHistory {
		s.data.Runs = append([]RunRecord(nil), s.data.Runs[len(s.data.Runs)-MaxRunHistory:]...)
	}
}

func computeNextRun(spec approval.ScheduleSpec, lastRunAtUnix int64, nowUTC time.Time) int64 {
	switch spec.TriggerKind {
	case "cron":
		expr, err := approval.ParseCron(spec.CronExpr)
		if err != nil {
			return 0
		}
		next, ok := expr.NextAfter(nowUTC)
		if !ok {
			return 0
		}
		return next.Unix()
	case "interval":
		if spec.EverySeconds <= 0 {
			return 0
		}
		base := lastRunAtUnix
		if base <= 0 {
			return nowUTC.Unix() + spec.EverySeconds
		}
		return base + spec.EverySeconds
	default:
		return 0
	}
}

func (s *Store) saveLocked() error {
	if s.path == "" {
		return nil
	}
	dir := filepath.Dir(s.path)
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return fmt.Errorf("schedule: mkdir %s: %w", dir, err)
	}
	raw, err := json.MarshalIndent(s.data, "", "  ")
	if err != nil {
		return fmt.Errorf("schedule: marshal: %w", err)
	}
	raw = append(raw, '\n')
	tmp, err := os.CreateTemp(dir, ".schedules-*.tmp")
	if err != nil {
		return fmt.Errorf("schedule: create temp: %w", err)
	}
	tmpName := tmp.Name()
	if err := tmp.Chmod(0o600); err != nil {
		_ = tmp.Close()
		_ = os.Remove(tmpName)
		return fmt.Errorf("schedule: chmod temp: %w", err)
	}
	if _, err := tmp.Write(raw); err != nil {
		_ = tmp.Close()
		_ = os.Remove(tmpName)
		return fmt.Errorf("schedule: write temp: %w", err)
	}
	if err := tmp.Sync(); err != nil {
		_ = tmp.Close()
		_ = os.Remove(tmpName)
		return fmt.Errorf("schedule: sync temp: %w", err)
	}
	if err := tmp.Close(); err != nil {
		_ = os.Remove(tmpName)
		return fmt.Errorf("schedule: close temp: %w", err)
	}
	if err := os.Rename(tmpName, s.path); err != nil {
		_ = os.Remove(tmpName)
		return fmt.Errorf("schedule: rename: %w", err)
	}
	if info, err := os.Stat(s.path); err == nil {
		s.fileLoaded = true
		s.fileModTime = info.ModTime()
		s.fileSize = info.Size()
	}
	return nil
}
