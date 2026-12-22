package daemon

import (
	"bytes"
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"mime"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/sunholo-data/ailang-world/host/store"
	"github.com/sunholo-data/ailang-world/host/toolprobe"
)

const (
	// SurfaceAssistantReplySchema is the response schema for POST /surface/apps/assistant/run.
	SurfaceAssistantReplySchema = "world/surface-assistant-reply/v1"

	maxAssistantRequestBytes       = 3 * 1024 * 1024 // 3 MiB (prompt + view_context + optional 2 MiB base64 PNG)
	maxAssistantViewContextBytes   = 16 * 1024       // 16 KiB
	maxAssistantScreenshotB64Bytes = 2 * 1024 * 1024 // 2 MiB base64 PNG
	maxAssistantPromptRunes        = 4000
	maxAssistantHistoryTurns       = 10
	maxAssistantTurnRunes          = 4000
	assistantLLMTimeout            = 60 * time.Second
)

var assistantPNGMagic = []byte{0x89, 0x50, 0x4e, 0x47, 0x0d, 0x0a, 0x1a, 0x0a}

type assistantViewport struct {
	W int `json:"w,omitempty"`
	H int `json:"h,omitempty"`
}

type assistantViewContext struct {
	URL             string             `json:"url,omitempty"`
	Pathname        string             `json:"pathname,omitempty"`
	Hash            string             `json:"hash,omitempty"`
	Title           string             `json:"title,omitempty"`
	ActiveAngle     string             `json:"active_angle,omitempty"`
	ActiveEpisode   string             `json:"active_episode,omitempty"`
	VisibleHeadings []string           `json:"visible_headings,omitempty"`
	VisibleAlerts   []string           `json:"visible_alerts,omitempty"`
	SelectedPreset  string             `json:"selected_preset,omitempty"`
	Viewport        *assistantViewport `json:"viewport,omitempty"`
}

type assistantHistoryTurn struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

type surfaceAssistantRunRequest struct {
	Prompt           string                 `json:"prompt"`
	Engine           string                 `json:"engine,omitempty"`
	History          []assistantHistoryTurn `json:"history,omitempty"`
	ViewContext      json.RawMessage        `json:"view_context,omitempty"`
	ScreenshotPNGB64 string                 `json:"screenshot_png_b64,omitempty"`
}

type validatedAssistantRequest struct {
	Prompt         string
	Engine         string
	History        []assistantHistoryTurn
	ViewContextRaw []byte
	ViewContext    *assistantViewContext
	ScreenshotPNG  []byte
}

// AssistantUITarget describes a UI location to navigate to and spotlight for "Watch & Learn".
type AssistantUITarget struct {
	Route    string `json:"route,omitempty"`
	Hash     string `json:"hash,omitempty"`
	Selector string `json:"selector,omitempty"`
	Label    string `json:"label,omitempty"`
}

// AssistantAction describes one clickable, verified action card returned by the Assistant.
type AssistantAction struct {
	Kind        string             `json:"kind"` // "schedule_resume" | "schedule_run_now" | "episode_launch" | "open_url" | "open_hash"
	Label       string             `json:"label"`
	Description string             `json:"description,omitempty"`
	HowTo       string             `json:"how_to,omitempty"`
	UITarget    *AssistantUITarget `json:"ui_target,omitempty"`
	ScheduleID  string             `json:"schedule_id,omitempty"`
	Preset      string             `json:"preset,omitempty"`
	Task        string             `json:"task,omitempty"`
	URL         string             `json:"url,omitempty"`
	Hash        string             `json:"hash,omitempty"`
}

// AssistantHealthSummary carries compact counts for the Surface Assistant health strip.
type AssistantHealthSummary struct {
	ActiveEpisodes   int `json:"active_episodes"`
	PausedSchedules  int `json:"paused_schedules"`
	StaleAllowances  int `json:"stale_allowances"`
	RefusedRepos     int `json:"refused_repos"`
	OpenUINotes      int `json:"open_ui_notes"`
	RecentErrors     int `json:"recent_errors"`
	TotalSchedules   int `json:"total_schedules"`
	ActiveAllowances int `json:"active_allowances"`
	InstalledPresets int `json:"installed_presets"`
}

type assistantDaemonSnapshot struct {
	Status              string   `json:"status"`
	ActiveSessions      int      `json:"active_sessions"`
	ActiveEpisodes      []string `json:"active_episodes"`
	ExecProfilesLoaded  int      `json:"exec_profiles_loaded"`
	ExecProfileProjects []string `json:"exec_profile_projects"`
}

type assistantRepoIssue struct {
	ID             string `json:"id"`
	State          string `json:"state"`
	FailureClass   string `json:"failure_class,omitempty"`
	FailureMessage string `json:"failure_message,omitempty"`
}

type assistantReposSnapshot struct {
	Total  int                  `json:"total"`
	Issues []assistantRepoIssue `json:"issues"`
}

type assistantScheduleSnapshot struct {
	ID                 string `json:"id"`
	Preset             string `json:"preset"`
	Paused             bool   `json:"paused"`
	PauseReason        string `json:"pause_reason,omitempty"`
	LastOutcome        string `json:"last_outcome,omitempty"`
	LastDeliveryStatus string `json:"last_delivery_status,omitempty"`
	LastPRNumber       int    `json:"last_pr_number,omitempty"`
	ActiveEpisode      string `json:"active_episode,omitempty"`
}

type assistantStaleAllowance struct {
	ID          string `json:"id"`
	Preset      string `json:"preset"`
	StaleReason string `json:"stale_reason"`
}

type assistantAllowancesSnapshot struct {
	ActiveCount int                       `json:"active_count"`
	Stale       []assistantStaleAllowance `json:"stale"`
}

type assistantPresetSnapshot struct {
	Name            string `json:"name"`
	Repo            string `json:"repo,omitempty"`
	Agent           string `json:"agent,omitempty"`
	Profile         string `json:"profile,omitempty"`
	AllowanceActive bool   `json:"allowance_active"`
}

type assistantUIFeedbackNote struct {
	ID        string `json:"id"`
	Sentiment string `json:"sentiment"`
	Comment   string `json:"comment"`
	Selector  string `json:"selector,omitempty"`
}

type assistantUIFeedbackSnapshot struct {
	OpenCount int                       `json:"open_count"`
	OpenNotes []assistantUIFeedbackNote `json:"open_notes"`
}

type assistantUIErrorItem struct {
	Kind    string `json:"kind"`
	At      string `json:"at,omitempty"`
	Route   string `json:"route,omitempty"`
	Status  int    `json:"status,omitempty"`
	Message string `json:"message,omitempty"`
}

type assistantUITelemetrySnapshot struct {
	RecentErrorCount int                    `json:"recent_error_count"`
	RecentErrors     []assistantUIErrorItem `json:"recent_errors"`
}

type assistantAppRunItem struct {
	App       string `json:"app"`
	ID        string `json:"id"`
	Action    string `json:"action,omitempty"`
	Status    string `json:"status"`
	Error     string `json:"error,omitempty"`
	CreatedAt string `json:"created_at,omitempty"`
}

// AssistantSnapshot is the compact, secret-free live daemon state snapshot
// gathered by collectAssistantSnapshot.
type AssistantSnapshot struct {
	GeneratedAt   string                       `json:"generated_at"`
	Daemon        assistantDaemonSnapshot      `json:"daemon"`
	Repos         assistantReposSnapshot       `json:"repos"`
	Schedules     []assistantScheduleSnapshot  `json:"schedules"`
	Allowances    assistantAllowancesSnapshot  `json:"allowances"`
	Presets       []assistantPresetSnapshot    `json:"presets"`
	UIFeedback    assistantUIFeedbackSnapshot  `json:"ui_feedback"`
	UITelemetry   assistantUITelemetrySnapshot `json:"ui_telemetry"`
	RecentAppRuns []assistantAppRunItem        `json:"recent_app_runs"`
}

type surfaceAssistantReply struct {
	Schema        string                 `json:"schema"`
	Run           AppRunRecord           `json:"run"`
	ReplyMarkdown string                 `json:"reply_markdown"`
	EngineUsed    string                 `json:"engine_used"`
	FallbackNote  string                 `json:"fallback_note,omitempty"`
	Actions       []AssistantAction      `json:"actions"`
	Summary       AssistantHealthSummary `json:"summary"`
}

func validateAssistantRequest(req surfaceAssistantRunRequest) (validatedAssistantRequest, error) {
	prompt := strings.TrimSpace(req.Prompt)
	if prompt == "" {
		return validatedAssistantRequest{}, errors.New("prompt is required")
	}
	if !utf8.ValidString(prompt) || strings.ContainsRune(prompt, 0) {
		return validatedAssistantRequest{}, errors.New("prompt must be valid UTF-8 without NUL bytes")
	}
	if utf8.RuneCountInString(prompt) > maxAssistantPromptRunes {
		return validatedAssistantRequest{}, fmt.Errorf("prompt exceeds %d characters", maxAssistantPromptRunes)
	}

	engine := strings.ToLower(strings.TrimSpace(req.Engine))
	if engine == "" {
		engine = "auto"
	}
	switch engine {
	case "auto", "instant", "agy", "codex", "claude":
	default:
		return validatedAssistantRequest{}, errors.New(`engine must be one of "auto", "instant", "agy", "codex", or "claude"`)
	}

	if len(req.History) > maxAssistantHistoryTurns {
		return validatedAssistantRequest{}, fmt.Errorf("history exceeds %d turns", maxAssistantHistoryTurns)
	}
	history := make([]assistantHistoryTurn, 0, len(req.History))
	for i, turn := range req.History {
		role := strings.ToLower(strings.TrimSpace(turn.Role))
		if role != "user" && role != "assistant" {
			return validatedAssistantRequest{}, fmt.Errorf("history[%d].role must be user or assistant", i)
		}
		content := strings.TrimSpace(turn.Content)
		if content == "" {
			return validatedAssistantRequest{}, fmt.Errorf("history[%d].content must not be empty", i)
		}
		if !utf8.ValidString(content) || strings.ContainsRune(content, 0) {
			return validatedAssistantRequest{}, fmt.Errorf("history[%d].content must be valid UTF-8 without NUL bytes", i)
		}
		if utf8.RuneCountInString(content) > maxAssistantTurnRunes {
			content = assistantTruncateRunes(content, maxAssistantTurnRunes)
		}
		history = append(history, assistantHistoryTurn{Role: role, Content: content})
	}

	var viewCtxRaw []byte
	var viewCtx *assistantViewContext
	trimmedVC := bytes.TrimSpace(req.ViewContext)
	if len(trimmedVC) > 0 && !bytes.Equal(trimmedVC, []byte("null")) {
		if len(trimmedVC) > maxAssistantViewContextBytes {
			return validatedAssistantRequest{}, fmt.Errorf("view_context exceeds %d bytes", maxAssistantViewContextBytes)
		}
		if !utf8.Valid(trimmedVC) || bytes.IndexByte(trimmedVC, 0) >= 0 {
			return validatedAssistantRequest{}, errors.New("view_context must be valid UTF-8 without NUL bytes")
		}
		var obj map[string]any
		if err := json.Unmarshal(trimmedVC, &obj); err != nil || obj == nil {
			return validatedAssistantRequest{}, errors.New("view_context must be a JSON object")
		}
		var parsed assistantViewContext
		if err := json.Unmarshal(trimmedVC, &parsed); err != nil {
			return validatedAssistantRequest{}, fmt.Errorf("invalid view_context: %w", err)
		}
		prettyVC, err := json.MarshalIndent(obj, "", "  ")
		if err != nil {
			return validatedAssistantRequest{}, fmt.Errorf("marshal view_context: %w", err)
		}
		viewCtxRaw = append(prettyVC, '\n')
		viewCtx = &parsed
	}

	var screenshotPNG []byte
	rawShot := strings.TrimSpace(req.ScreenshotPNGB64)
	if rawShot != "" {
		const pngDataPrefix = "data:image/png;base64,"
		if strings.HasPrefix(strings.ToLower(rawShot), pngDataPrefix) {
			rawShot = rawShot[len(pngDataPrefix):]
		}
		if len(rawShot) > maxAssistantScreenshotB64Bytes {
			return validatedAssistantRequest{}, fmt.Errorf("screenshot_png_b64 exceeds %d bytes", maxAssistantScreenshotB64Bytes)
		}
		decoded, err := base64.StdEncoding.DecodeString(rawShot)
		if err != nil {
			decoded, err = base64.RawStdEncoding.DecodeString(rawShot)
			if err != nil {
				return validatedAssistantRequest{}, errors.New("screenshot_png_b64 must be valid base64")
			}
		}
		if len(decoded) < len(assistantPNGMagic) || !bytes.Equal(decoded[:len(assistantPNGMagic)], assistantPNGMagic) {
			return validatedAssistantRequest{}, errors.New("screenshot_png_b64 must be a valid PNG image")
		}
		screenshotPNG = decoded
	}

	return validatedAssistantRequest{
		Prompt:         prompt,
		Engine:         engine,
		History:        history,
		ViewContextRaw: viewCtxRaw,
		ViewContext:    viewCtx,
		ScreenshotPNG:  screenshotPNG,
	}, nil
}

func formatAssistantViewContextSummary(vc *assistantViewContext) string {
	if vc == nil {
		return ""
	}
	var parts []string
	route := strings.TrimSpace(vc.Pathname) + strings.TrimSpace(vc.Hash)
	if route == "" {
		route = strings.TrimSpace(vc.URL)
	}
	if route != "" {
		parts = append(parts, "route="+route)
	}
	if a := strings.TrimSpace(vc.ActiveAngle); a != "" {
		parts = append(parts, "angle="+a)
	}
	if t := strings.TrimSpace(vc.Title); t != "" {
		parts = append(parts, "title="+assistantTruncateRunes(t, 80))
	}
	if ep := strings.TrimSpace(vc.ActiveEpisode); ep != "" {
		parts = append(parts, "episode="+ep)
	}
	if pr := strings.TrimSpace(vc.SelectedPreset); pr != "" {
		parts = append(parts, "selected_preset="+pr)
	}
	if vc.Viewport != nil && vc.Viewport.W > 0 && vc.Viewport.H > 0 {
		parts = append(parts, fmt.Sprintf("viewport=%dx%d", vc.Viewport.W, vc.Viewport.H))
	}
	if len(vc.VisibleHeadings) > 0 {
		h := vc.VisibleHeadings
		if len(h) > 6 {
			h = h[:6]
		}
		parts = append(parts, "headings=["+assistantTruncateRunes(strings.Join(h, " | "), 240)+"]")
	}
	if len(vc.VisibleAlerts) > 0 {
		al := vc.VisibleAlerts
		if len(al) > 4 {
			al = al[:4]
		}
		parts = append(parts, "alerts=["+assistantTruncateRunes(strings.Join(al, " | "), 240)+"]")
	}
	return strings.Join(parts, "; ")
}

func assistantTruncateRunes(s string, maxRunes int) string {
	if maxRunes <= 0 || utf8.RuneCountInString(s) <= maxRunes {
		return s
	}
	var b strings.Builder
	count := 0
	for _, r := range s {
		if count >= maxRunes {
			break
		}
		b.WriteRune(r)
		count++
	}
	return b.String()
}

func (d *Daemon) collectAssistantSnapshot(ctx context.Context) AssistantSnapshot {
	nowUnix := d.approveNow()
	nowTime := time.Unix(nowUnix, 0).UTC()

	snap := AssistantSnapshot{
		GeneratedAt: nowTime.Format(time.RFC3339),
		Daemon: assistantDaemonSnapshot{
			Status:              "running",
			ActiveEpisodes:      []string{},
			ExecProfileProjects: []string{},
		},
		Repos: assistantReposSnapshot{
			Issues: []assistantRepoIssue{},
		},
		Schedules: []assistantScheduleSnapshot{},
		Allowances: assistantAllowancesSnapshot{
			Stale: []assistantStaleAllowance{},
		},
		Presets: []assistantPresetSnapshot{},
		UIFeedback: assistantUIFeedbackSnapshot{
			OpenNotes: []assistantUIFeedbackNote{},
		},
		UITelemetry: assistantUITelemetrySnapshot{
			RecentErrors: []assistantUIErrorItem{},
		},
		RecentAppRuns: []assistantAppRunItem{},
	}

	// 1. Exec profiles loaded
	profiles := d.readSurfaceProfiles()
	activeProfiles := make(map[string]surfaceProfileEntry, len(profiles))
	for _, pr := range profiles {
		if pr.State == "active" {
			activeProfiles[pr.Project] = pr
			snap.Daemon.ExecProfileProjects = append(snap.Daemon.ExecProfileProjects, pr.Project)
		}
	}
	sort.Strings(snap.Daemon.ExecProfileProjects)
	snap.Daemon.ExecProfilesLoaded = len(snap.Daemon.ExecProfileProjects)

	// 2. Active sessions & standing allowances from credentials.db (read-only)
	coveredPresets := map[string]bool{}
	if d.credentialsPath != "" {
		readCtx, cancel := context.WithTimeout(ctx, readDeadline)
		ro, err := store.OpenCredentialsReadOnly(d.credentialsPath)
		if err == nil {
			if rows, err := ro.ListSessions(readCtx, "", store.MaxListSessions); err == nil {
				epSeen := map[string]struct{}{}
				for _, row := range rows {
					if row.ExpiresAt > nowUnix {
						snap.Daemon.ActiveSessions++
						if row.EpisodeID != "" {
							epSeen[row.EpisodeID] = struct{}{}
						}
					}
				}
				for ep := range epSeen {
					snap.Daemon.ActiveEpisodes = append(snap.Daemon.ActiveEpisodes, ep)
				}
				sort.Strings(snap.Daemon.ActiveEpisodes)
			}

			if alRows, err := ro.ListAllowances(readCtx, false); err == nil {
				presetsDirOK := surfaceDirExists(d.presetsDir)
				profilesDirOK := surfaceDirExists(d.execProfilesDir)
				for _, row := range alRows {
					if nowUnix >= row.ExpiresAt {
						continue
					}
					snap.Allowances.ActiveCount++
					stale, reason := d.checkSurfaceAllowanceStale(row, activeProfiles, presetsDirOK, profilesDirOK)
					if stale {
						snap.Allowances.Stale = append(snap.Allowances.Stale, assistantStaleAllowance{
							ID:          row.AllowanceID,
							Preset:      row.PresetName,
							StaleReason: reason,
						})
					} else {
						coveredPresets[row.PresetName] = true
					}
				}
			}
			_ = ro.Close()
		}
		cancel()
	}

	// 3. Installed presets (read-only)
	if surfaceDirExists(d.presetsDir) {
		if entries, err := os.ReadDir(d.presetsDir); err == nil {
			for _, ent := range entries {
				if ent.IsDir() || !strings.HasSuffix(ent.Name(), ".json") {
					continue
				}
				name := strings.TrimSuffix(ent.Name(), ".json")
				if !isValidLaunchPresetName(name) {
					continue
				}
				raw, err := os.ReadFile(filepath.Join(d.presetsDir, ent.Name()))
				if err != nil {
					continue
				}
				var doc struct {
					Name    string `json:"name"`
					Repo    string `json:"repo"`
					Agent   string `json:"agent"`
					Profile string `json:"profile"`
				}
				if json.Unmarshal(raw, &doc) != nil {
					continue
				}
				presetName := strings.TrimSpace(doc.Name)
				if presetName == "" {
					presetName = name
				}
				snap.Presets = append(snap.Presets, assistantPresetSnapshot{
					Name:            presetName,
					Repo:            strings.TrimSpace(doc.Repo),
					Agent:           strings.TrimSpace(doc.Agent),
					Profile:         strings.TrimSpace(doc.Profile),
					AllowanceActive: coveredPresets[presetName] || coveredPresets[name],
				})
			}
			sort.Slice(snap.Presets, func(i, j int) bool {
				return snap.Presets[i].Name < snap.Presets[j].Name
			})
		}
	}

	// 4. Repos & follow status
	if d.follow != nil {
		fs := d.followSnapshot()
		snap.Repos.Total = len(fs.Status.Repos)
		for _, r := range fs.Status.Repos {
			if r.State != "fresh" || r.LastFailure != nil {
				issue := assistantRepoIssue{
					ID:    r.ID,
					State: r.State,
				}
				if r.LastFailure != nil {
					issue.FailureClass = r.LastFailure.Class
					issue.FailureMessage = r.LastFailure.Text
				}
				snap.Repos.Issues = append(snap.Repos.Issues, issue)
			}
		}
	}

	// 5. Schedules
	if st, err := d.scheduleStore(); err == nil && st != nil {
		for _, rec := range st.List() {
			snap.Schedules = append(snap.Schedules, assistantScheduleSnapshot{
				ID:                 rec.Spec.ID,
				Preset:             rec.Spec.Preset,
				Paused:             rec.Paused,
				PauseReason:        rec.PauseReason,
				LastOutcome:        rec.LastOutcome,
				LastDeliveryStatus: rec.LastDeliveryStatus,
				LastPRNumber:       rec.LastPRNumber,
				ActiveEpisode:      rec.ActiveEpisode,
			})
		}
	}

	// 6. UI feedback (open notes)
	if fbPath := d.uiFeedbackPath(); fbPath != "" {
		d.uiFeedbackMu.Lock()
		items, err := readUIFeedbackLocked(fbPath)
		d.uiFeedbackMu.Unlock()
		if err == nil {
			for i := len(items) - 1; i >= 0; i-- {
				it := items[i]
				if it.Status != "open" {
					continue
				}
				snap.UIFeedback.OpenCount++
				if len(snap.UIFeedback.OpenNotes) < 5 {
					snap.UIFeedback.OpenNotes = append(snap.UIFeedback.OpenNotes, assistantUIFeedbackNote{
						ID:        it.ID,
						Sentiment: it.Sentiment,
						Comment:   assistantTruncateRunes(it.Comment, 180),
						Selector:  it.Selector,
					})
				}
			}
		}
	}

	// 7. UI telemetry (recent js_error / http_error events)
	if telPath := d.uiTelemetryPath(); telPath != "" {
		d.uiTelemetryMu.Lock()
		events, err := readUITelemetryLocked(telPath)
		d.uiTelemetryMu.Unlock()
		if err == nil {
			for i := len(events) - 1; i >= 0; i-- {
				ev := events[i]
				if ev.Kind != "js_error" && ev.Kind != "http_error" {
					continue
				}
				snap.UITelemetry.RecentErrorCount++
				if len(snap.UITelemetry.RecentErrors) < 5 {
					snap.UITelemetry.RecentErrors = append(snap.UITelemetry.RecentErrors, assistantUIErrorItem{
						Kind:    ev.Kind,
						At:      ev.At,
						Route:   ev.Route,
						Status:  ev.Status,
						Message: assistantTruncateRunes(ev.Message, 180),
					})
				}
			}
		}
	}

	// 8. Recent app runs across docparse & agentq
	if runsRoot := d.appRunsRoot(); runsRoot != "" {
		d.appRunsMu.Lock()
		runs, err := listAppRunsLocked(runsRoot, "", 25)
		d.appRunsMu.Unlock()
		if err == nil {
			for _, run := range runs {
				if run.App != "docparse" && run.App != "agentq" {
					continue
				}
				snap.RecentAppRuns = append(snap.RecentAppRuns, assistantAppRunItem{
					App:       run.App,
					ID:        run.ID,
					Action:    run.Action,
					Status:    run.Status,
					Error:     assistantTruncateRunes(run.Error, 180),
					CreatedAt: run.CreatedAt,
				})
				if len(snap.RecentAppRuns) >= 5 {
					break
				}
			}
		}
	}

	return snap
}

func summarizeAssistantHealth(snap AssistantSnapshot) AssistantHealthSummary {
	paused := 0
	for _, s := range snap.Schedules {
		if s.Paused {
			paused++
		}
	}
	return AssistantHealthSummary{
		ActiveEpisodes:   len(snap.Daemon.ActiveEpisodes),
		PausedSchedules:  paused,
		StaleAllowances:  len(snap.Allowances.Stale),
		RefusedRepos:     len(snap.Repos.Issues),
		OpenUINotes:      snap.UIFeedback.OpenCount,
		RecentErrors:     snap.UITelemetry.RecentErrorCount,
		TotalSchedules:   len(snap.Schedules),
		ActiveAllowances: snap.Allowances.ActiveCount,
		InstalledPresets: len(snap.Presets),
	}
}

func promptMatchesAny(lowerPrompt string, keywords ...string) bool {
	for _, kw := range keywords {
		if strings.Contains(lowerPrompt, kw) {
			return true
		}
	}
	return false
}

func synthesizeAssistantResponse(prompt string, snap AssistantSnapshot, viewCtx *assistantViewContext) (string, []AssistantAction, AssistantHealthSummary) {
	summary := summarizeAssistantHealth(snap)
	lower := strings.ToLower(strings.TrimSpace(prompt))

	actions := []AssistantAction{}
	seenAction := map[string]struct{}{}
	addAction := func(a AssistantAction) {
		key := a.Kind + "|" + a.ScheduleID + "|" + a.Preset + "|" + a.URL + "|" + a.Hash + "|" + a.Label
		if _, exists := seenAction[key]; exists {
			return
		}
		seenAction[key] = struct{}{}
		actions = append(actions, a)
	}

	// 1. Paused schedules -> Resume action cards
	for _, s := range snap.Schedules {
		if s.Paused {
			desc := strings.TrimSpace(s.PauseReason)
			if desc == "" {
				desc = "Paused schedule for preset " + s.Preset
			}
			addAction(AssistantAction{
				Kind:        "schedule_resume",
				Label:       "Resume " + s.ID,
				Description: desc,
				HowTo:       fmt.Sprintf("Top Bar → Repos → Scheduled Tasks → Resume %s", s.ID),
				UITarget: &AssistantUITarget{
					Route:    "/surface/repos",
					Selector: "#schedules",
					Label:    "Scheduled Tasks — Resume " + s.ID,
				},
				ScheduleID: s.ID,
			})
		}
	}

	// 2. Schedule run-now intent
	wantsRunSchedule := promptMatchesAny(lower, "run ", "catch up", "catch-up", "trigger", "kick ")
	if wantsRunSchedule {
		matchedSpecific := false
		for _, s := range snap.Schedules {
			idLower := strings.ToLower(s.ID)
			presetLower := strings.ToLower(s.Preset)
			if (idLower != "" && strings.Contains(lower, idLower)) || (presetLower != "" && strings.Contains(lower, presetLower)) {
				matchedSpecific = true
				addAction(AssistantAction{
					Kind:        "schedule_run_now",
					Label:       "Run " + s.ID + " now",
					Description: "Trigger an immediate scheduled episode for " + s.Preset,
					HowTo:       fmt.Sprintf("Top Bar → Repos → Scheduled Tasks → Run %s now", s.ID),
					UITarget: &AssistantUITarget{
						Route:    "/surface/repos",
						Selector: "#schedules",
						Label:    "Scheduled Tasks — Run " + s.ID + " now",
					},
					ScheduleID: s.ID,
				})
			}
		}
		if !matchedSpecific && promptMatchesAny(lower, "schedule", "catch up", "catch-up") {
			added := 0
			for _, s := range snap.Schedules {
				if !s.Paused && added < 3 {
					addAction(AssistantAction{
						Kind:        "schedule_run_now",
						Label:       "Run " + s.ID + " now",
						Description: "Trigger an immediate scheduled episode for " + s.Preset,
						HowTo:       fmt.Sprintf("Top Bar → Repos → Scheduled Tasks → Run %s now", s.ID),
						UITarget: &AssistantUITarget{
							Route:    "/surface/repos",
							Selector: "#schedules",
							Label:    "Scheduled Tasks — Run " + s.ID + " now",
						},
						ScheduleID: s.ID,
					})
					added++
				}
			}
		}
	}

	// 3. Stale allowances -> Passkey renewal on /surface/repos
	for _, al := range snap.Allowances.Stale {
		desc := strings.TrimSpace(al.StaleReason)
		if desc == "" {
			desc = "Standing allowance digest drift"
		}
		addAction(AssistantAction{
			Kind:        "open_url",
			Label:       "Renew stale " + al.Preset + " (Passkey)",
			Description: desc,
			HowTo:       fmt.Sprintf("Top Bar → Repos → Filter %q → Revoke & Re-grant (Passkey)", al.Preset),
			UITarget: &AssistantUITarget{
				Route:    "/surface/repos?preset=" + url.QueryEscape(al.Preset),
				Selector: fmt.Sprintf(`[data-preset=%q]`, al.Preset),
				Label:    "Renew stale allowance for " + al.Preset,
			},
			URL: "/surface/repos",
		})
	}

	// 4. Refused / non-fresh repos -> Inspect on /surface
	if len(snap.Repos.Issues) > 0 {
		ids := make([]string, 0, len(snap.Repos.Issues))
		for _, r := range snap.Repos.Issues {
			ids = append(ids, r.ID)
		}
		addAction(AssistantAction{
			Kind:        "open_url",
			Label:       "Inspect refused repos",
			Description: "Non-fresh repos: " + strings.Join(ids, ", "),
			HowTo:       "Top Bar → Heads → Now status bar to inspect non-fresh repos",
			UITarget: &AssistantUITarget{
				Route:    "/surface",
				Hash:     "#heads",
				Selector: "#head-status-toggle",
				Label:    "Inspect repo & head status",
			},
			URL: "/surface",
		})
	}

	// 5. Episode launch intent for installed presets
	wantsLaunch := promptMatchesAny(lower, "session", "episode", "launch", "start", "fix", "work on")
	if wantsLaunch && len(snap.Presets) > 0 {
		for _, p := range snap.Presets {
			nameLower := strings.ToLower(p.Name)
			repoLower := strings.ToLower(p.Repo)
			matched := (nameLower != "" && strings.Contains(lower, nameLower)) ||
				(repoLower != "" && strings.Contains(lower, repoLower))
			if matched {
				desc := fmt.Sprintf("Repo: %s · Agent: %s", orDash(p.Repo), orDash(p.Agent))
				var howTo string
				var uiTarget *AssistantUITarget
				if p.AllowanceActive {
					desc += " · Active standing allowance"
					howTo = fmt.Sprintf("Top Bar → New episode → Select preset %q → Launch", p.Name)
					uiTarget = &AssistantUITarget{
						Route:    "/surface",
						Selector: "#compose-btn",
						Label:    "New episode composer (" + p.Name + ")",
					}
				} else {
					desc += " · Passkey / standing allowance required"
					howTo = fmt.Sprintf("Top Bar → Repos → Filter %q → Grant standing allowance", p.Name)
					uiTarget = &AssistantUITarget{
						Route:    "/surface/repos?preset=" + url.QueryEscape(p.Name),
						Selector: fmt.Sprintf(`[data-preset=%q]`, p.Name),
						Label:    "Grant standing allowance for " + p.Name,
					}
				}
				addAction(AssistantAction{
					Kind:        "episode_launch",
					Label:       "Launch " + p.Name + " episode",
					Description: desc,
					HowTo:       howTo,
					UITarget:    uiTarget,
					Preset:      p.Name,
					Task:        strings.TrimSpace(prompt),
				})
			}
		}
	}

	// 6. Workbench jump cards (Docparse & AgentQ)
	if promptMatchesAny(lower, "docparse", "parse", "convert", "pdf", "docx", "pptx", "xlsx", "document") {
		addAction(AssistantAction{
			Kind:        "open_hash",
			Label:       "Open Docparse Workbench",
			Description: "Parse or convert documents offline into Markdown, JSON, or DOCX",
			HowTo:       "Top Bar → Apps → Docparse Workbench",
			UITarget: &AssistantUITarget{
				Route:    "/surface",
				Hash:     "#apps",
				Selector: "#docparse-workbench",
				Label:    "Docparse Workbench",
			},
			Hash: "#docparse",
		})
	}
	if promptMatchesAny(lower, "session", "token", "analytics", "agentq", "duckdb", "transcript", "grep") {
		addAction(AssistantAction{
			Kind:        "open_hash",
			Label:       "Open Agent Session Search",
			Description: "Query local redacted session analytics and transcripts",
			HowTo:       "Top Bar → Apps → Agent Session Search (AgentQ)",
			UITarget: &AssistantUITarget{
				Route:    "/surface",
				Hash:     "#apps",
				Selector: "#agentq-workbench",
				Label:    "Agent Session Search",
			},
			Hash: "#agentq",
		})
	}

	// Build concise, factual Markdown answer strictly from live snapshot.
	var md strings.Builder
	wantsFullStatus := promptMatchesAny(lower, "status", "health", "summary", "summarize", "overview", "warning", "attention")
	wantsView := promptMatchesAny(lower, "looking at", "this page", "this screen", "current view", "what am i", "screenshot", "capture", "screen")
	wantsSchedules := wantsFullStatus || promptMatchesAny(lower, "schedule", "paused", "cron", "catch up", "catch-up", "trigger", "nightly")
	wantsAllowances := wantsFullStatus || promptMatchesAny(lower, "allowance", "stale", "passkey", "grant", "renew")
	wantsPresets := promptMatchesAny(lower, "preset", "launch", "episode", "session", "start", "fix")
	wantsRepos := wantsFullStatus || promptMatchesAny(lower, "repo", "refused", "follow", "git")
	wantsUINotes := wantsFullStatus || promptMatchesAny(lower, "ui note", "notes", "feedback")
	wantsErrors := wantsFullStatus || promptMatchesAny(lower, "error", "fail", "telemetry", "bug", "broken", "issue")
	wantsRuns := wantsFullStatus || promptMatchesAny(lower, "workbench", "docparse", "agentq", "run", "recent", "app")

	isExplicitQuery := wantsFullStatus || wantsView || wantsSchedules || wantsAllowances || wantsPresets || wantsRepos || wantsUINotes || wantsErrors || wantsRuns

	if !isExplicitQuery {
		// Conversational prompt in instant/fallback mode: return a short, calm summary
		// instead of dumping every full list.
		md.WriteString("### AILANG World\n\n")
		if len(snap.Daemon.ActiveEpisodes) > 0 {
			md.WriteString(fmt.Sprintf("- **Daemon:** running · %d active episode(s) (`%s`, %d session(s)).\n",
				len(snap.Daemon.ActiveEpisodes), strings.Join(snap.Daemon.ActiveEpisodes, "`, `"), snap.Daemon.ActiveSessions))
		} else {
			md.WriteString(fmt.Sprintf("- **Daemon:** running · 0 active episodes (%d exec profile(s) loaded).\n", snap.Daemon.ExecProfilesLoaded))
		}
		var flags []string
		if summary.PausedSchedules > 0 {
			flags = append(flags, fmt.Sprintf("%d paused schedule(s)", summary.PausedSchedules))
		}
		if summary.StaleAllowances > 0 {
			flags = append(flags, fmt.Sprintf("%d stale allowance(s)", summary.StaleAllowances))
		}
		if summary.RefusedRepos > 0 {
			flags = append(flags, fmt.Sprintf("%d repo issue(s)", summary.RefusedRepos))
		}
		if summary.RecentErrors > 0 {
			flags = append(flags, fmt.Sprintf("%d recent UI error(s)", summary.RecentErrors))
		}
		if summary.OpenUINotes > 0 {
			flags = append(flags, fmt.Sprintf("%d open UI note(s)", summary.OpenUINotes))
		}
		if len(flags) == 0 {
			md.WriteString("- **Health:** All clear — no paused schedules, stale allowances, or recent UI errors.\n")
		} else {
			md.WriteString("- **Attention:** " + strings.Join(flags, ", ") + ".\n")
		}
		if viewCtx != nil {
			if route := strings.TrimSpace(viewCtx.Pathname) + strings.TrimSpace(viewCtx.Hash); route != "" {
				md.WriteString(fmt.Sprintf("- **Current view:** `%s`.\n", route))
			}
		}
		md.WriteString("- Ask for **status**, **schedules**, **allowances**, **errors**, **UI notes**, or **recent runs** for full details.\n")
		if len(actions) > 0 {
			md.WriteString("\nUse the **Action Cards** below to act directly from the Surface.\n")
		}
		return md.String(), actions, summary
	}

	md.WriteString("### AILANG World Live Status\n\n")

	if viewCtx != nil {
		if vcSummary := formatAssistantViewContextSummary(viewCtx); vcSummary != "" {
			if wantsView {
				md.WriteString("#### Current View\n")
				route := strings.TrimSpace(viewCtx.Pathname) + strings.TrimSpace(viewCtx.Hash)
				if route == "" {
					route = orDash(viewCtx.URL)
				}
				md.WriteString(fmt.Sprintf("- **Route:** `%s`", route))
				if a := strings.TrimSpace(viewCtx.ActiveAngle); a != "" {
					md.WriteString(fmt.Sprintf(" · **Angle:** `%s`", a))
				}
				if t := strings.TrimSpace(viewCtx.Title); t != "" {
					md.WriteString(fmt.Sprintf(" · **Title:** %s", assistantTruncateRunes(t, 80)))
				}
				md.WriteString("\n")
				if ep := strings.TrimSpace(viewCtx.ActiveEpisode); ep != "" {
					md.WriteString(fmt.Sprintf("- **Active episode in view:** `%s`\n", ep))
				}
				if pr := strings.TrimSpace(viewCtx.SelectedPreset); pr != "" {
					md.WriteString(fmt.Sprintf("- **Selected preset:** `%s`\n", pr))
				}
				if len(viewCtx.VisibleHeadings) > 0 {
					md.WriteString(fmt.Sprintf("- **Visible sections:** %s\n", strings.Join(viewCtx.VisibleHeadings, ", ")))
				}
				if len(viewCtx.VisibleAlerts) > 0 {
					md.WriteString(fmt.Sprintf("- **Visible alerts:** %s\n", strings.Join(viewCtx.VisibleAlerts, "; ")))
				}
				if viewCtx.Viewport != nil && viewCtx.Viewport.W > 0 && viewCtx.Viewport.H > 0 {
					md.WriteString(fmt.Sprintf("- **Viewport:** %dx%d\n", viewCtx.Viewport.W, viewCtx.Viewport.H))
				}
				md.WriteString("\n")
			} else {
				md.WriteString(fmt.Sprintf("- **Current view:** %s\n", vcSummary))
			}
		}
	}

	// Executive health line
	if summary.PausedSchedules == 0 && summary.StaleAllowances == 0 && summary.RefusedRepos == 0 && summary.RecentErrors == 0 {
		md.WriteString("- **Health:** All clear — no paused schedules, stale allowances, refused repos, or recent UI errors.\n")
	} else {
		var alerts []string
		if summary.PausedSchedules > 0 {
			alerts = append(alerts, fmt.Sprintf("%d paused schedule(s)", summary.PausedSchedules))
		}
		if summary.StaleAllowances > 0 {
			alerts = append(alerts, fmt.Sprintf("%d stale allowance(s)", summary.StaleAllowances))
		}
		if summary.RefusedRepos > 0 {
			alerts = append(alerts, fmt.Sprintf("%d repo issue(s)", summary.RefusedRepos))
		}
		if summary.RecentErrors > 0 {
			alerts = append(alerts, fmt.Sprintf("%d recent UI error(s)", summary.RecentErrors))
		}
		md.WriteString("- **Attention needed:** " + strings.Join(alerts, ", ") + ".\n")
	}

	// Active episodes & profiles
	if len(snap.Daemon.ActiveEpisodes) > 0 {
		md.WriteString(fmt.Sprintf("- **Active episodes (%d):** `%s` (%d active session(s)).\n",
			len(snap.Daemon.ActiveEpisodes), strings.Join(snap.Daemon.ActiveEpisodes, "`, `"), snap.Daemon.ActiveSessions))
	} else {
		md.WriteString(fmt.Sprintf("- **Active episodes:** None running right now (%d exec profile(s) loaded).\n", snap.Daemon.ExecProfilesLoaded))
	}

	// Schedules
	if wantsSchedules && len(snap.Schedules) > 0 {
		md.WriteString(fmt.Sprintf("\n#### Schedules (%d total, %d paused)\n", len(snap.Schedules), summary.PausedSchedules))
		for _, s := range snap.Schedules {
			state := "active"
			if s.Paused {
				state = "paused"
				if s.PauseReason != "" {
					state += " — " + s.PauseReason
				}
			} else if s.ActiveEpisode != "" {
				state = "running `" + s.ActiveEpisode + "`"
			}
			extra := ""
			if s.LastOutcome != "" {
				extra += " · last: " + s.LastOutcome
			}
			if s.LastDeliveryStatus != "" {
				extra += " · delivery: " + s.LastDeliveryStatus
			}
			if s.LastPRNumber > 0 {
				extra += fmt.Sprintf(" (PR #%d)", s.LastPRNumber)
			}
			md.WriteString(fmt.Sprintf("- **`%s`** (`%s`): %s%s\n", s.ID, s.Preset, state, extra))
		}
	}

	// Stale allowances
	if wantsAllowances {
		if len(snap.Allowances.Stale) > 0 {
			md.WriteString(fmt.Sprintf("\n#### Stale Standing Allowances (%d of %d active)\n", len(snap.Allowances.Stale), snap.Allowances.ActiveCount))
			for _, al := range snap.Allowances.Stale {
				md.WriteString(fmt.Sprintf("- **`%s`** (`%s`): %s — renew via Passkey on `/surface/repos`.\n", al.Preset, al.ID, al.StaleReason))
			}
		} else {
			md.WriteString(fmt.Sprintf("- **Standing allowances:** %d active, 0 stale.\n", snap.Allowances.ActiveCount))
		}
	}

	// Installed presets
	if len(snap.Presets) > 0 && (wantsPresets || (wantsFullStatus && len(snap.Presets) <= 6)) {
		md.WriteString(fmt.Sprintf("\n#### Installed Presets (%d)\n", len(snap.Presets)))
		for _, p := range snap.Presets {
			cov := "needs Passkey/allowance"
			if p.AllowanceActive {
				cov = "standing allowance active"
			}
			md.WriteString(fmt.Sprintf("- **`%s`** (repo: `%s`, agent: `%s`, %s)\n", p.Name, orDash(p.Repo), orDash(p.Agent), cov))
		}
	}

	// Refused repos
	if wantsRepos && len(snap.Repos.Issues) > 0 {
		md.WriteString(fmt.Sprintf("\n#### Repo Follow Issues (%d of %d)\n", len(snap.Repos.Issues), snap.Repos.Total))
		for _, r := range snap.Repos.Issues {
			detail := r.State
			if r.FailureClass != "" {
				detail += " (" + r.FailureClass + ")"
			}
			if r.FailureMessage != "" {
				detail += ": " + r.FailureMessage
			}
			md.WriteString(fmt.Sprintf("- **`%s`**: %s\n", r.ID, detail))
		}
	}

	// Open UI notes & recent errors
	if wantsUINotes && snap.UIFeedback.OpenCount > 0 {
		md.WriteString(fmt.Sprintf("\n#### Open UI Notes (%d)\n", snap.UIFeedback.OpenCount))
		for _, n := range snap.UIFeedback.OpenNotes {
			sel := ""
			if n.Selector != "" {
				sel = " on `" + n.Selector + "`"
			}
			md.WriteString(fmt.Sprintf("- `[%s]` %s%s\n", n.Sentiment, n.Comment, sel))
		}
	}
	if wantsErrors && snap.UITelemetry.RecentErrorCount > 0 {
		md.WriteString(fmt.Sprintf("\n#### Recent UI Errors (%d)\n", snap.UITelemetry.RecentErrorCount))
		for _, ev := range snap.UITelemetry.RecentErrors {
			route := ""
			if ev.Route != "" {
				route = " (" + ev.Route + ")"
			}
			md.WriteString(fmt.Sprintf("- `%s`%s: %s\n", ev.Kind, route, orDash(ev.Message)))
		}
	}

	// Recent Docparse & AgentQ runs
	if wantsRuns && len(snap.RecentAppRuns) > 0 {
		md.WriteString(fmt.Sprintf("\n#### Recent Workbench Runs (%d)\n", len(snap.RecentAppRuns)))
		for _, r := range snap.RecentAppRuns {
			errPart := ""
			if r.Error != "" {
				errPart = " — " + r.Error
			}
			md.WriteString(fmt.Sprintf("- **`%s`** `%s` (%s): `%s`%s\n", r.App, r.ID, orDash(r.Action), r.Status, errPart))
		}
	}

	if len(actions) > 0 {
		md.WriteString("\nUse the **Action Cards** below to act directly from the Surface.\n")
	}

	return md.String(), actions, summary
}

func orDash(s string) string {
	if strings.TrimSpace(s) == "" {
		return "—"
	}
	return s
}

func buildAssistantLLMPrompt(req validatedAssistantRequest, snap AssistantSnapshot, actions []AssistantAction, hasScreenshot bool) string {
	snapJSON, _ := json.Marshal(snap)
	var b strings.Builder
	b.WriteString("You are the AILANG World OS Assistant embedded in /surface and /surface/repos.\n")
	b.WriteString("Answer the operator concisely in clean Markdown using ONLY the live World state JSON and any attached view context below.\n")
	b.WriteString("Never invent episodes, schedules, PRs, presets, or errors that are not in the snapshot.\n")
	b.WriteString("Never claim you executed mutations yourself — the Surface UI renders clickable Action Cards below your reply.\n")
	b.WriteString("When guiding the operator through UI steps, include concise \"How to do this yourself\" paths (e.g. `Top Bar → Repos → Filter \"world\" → Grant standing allowance`) matching the Action Card `how_to` / `ui_target` guidance.\n\n")
	b.WriteString("Operator Primer (AILANG World):\n")
	b.WriteString("- Authority model: Standing allowances are bound to preset SHA-256 + exec profile digest. Stale allowances are renewed via a WebAuthn Passkey ceremony on /surface/repos. Binary `ailang-worldd service upgrade --pause` stays terminal-attended.\n")
	b.WriteString("- Schedules: Support `auto_merge_on_green_ci`, direct-merge fallback on green CI, circuit breaker pause on repeated failures, and safe `resume` / `run-now` actions via POST /surface/schedules.\n")
	b.WriteString("- Workbenches (world/app-run/v1): `#docparse` (offline document parsing/conversion), `#agentq` (local redacted DuckDB/Parquet session analytics), and `#assistant` (this workbench).\n")
	b.WriteString("- Episode launch: Installed presets with an active non-stale standing allowance can be launched from the UI via POST /surface/episode-launch; otherwise the operator grants/renews an allowance on /surface/repos.\n")
	b.WriteString("- Always cite exact IDs, PR numbers, preset names, and live counts from the snapshot.\n\n")
	b.WriteString("Live World Snapshot JSON:\n")
	b.Write(snapJSON)
	b.WriteString("\n")

	if vcSummary := formatAssistantViewContextSummary(req.ViewContext); vcSummary != "" {
		b.WriteString("\nCurrent Operator View Context:\n")
		b.WriteString(vcSummary)
		b.WriteString("\n")
	}
	if hasScreenshot {
		b.WriteString("\nAttached Viewport Screenshot: A PNG screenshot of the operator's current screen is attached. Inspect it directly for layout, alert, or visual questions.\n")
	}

	if len(actions) > 0 {
		actionLabels := make([]string, 0, len(actions))
		for _, a := range actions {
			item := a.Label
			if a.HowTo != "" {
				item += " (how_to: " + a.HowTo + ")"
			}
			actionLabels = append(actionLabels, item)
		}
		b.WriteString("\nAction Cards that will be shown below your reply (each includes Watch & Learn `how_to` + `ui_target` spotlight): " + strings.Join(actionLabels, "; ") + "\n")
	}

	if len(req.History) > 0 {
		b.WriteString("\nRecent conversation:\n")
		for _, h := range req.History {
			b.WriteString(h.Role + ": " + h.Content + "\n")
		}
	}

	b.WriteString("\nOperator question:\n")
	b.WriteString(req.Prompt)
	b.WriteString("\n")
	return b.String()
}

func assistantFallbackDirs() []string {
	dirs := []string{"/opt/homebrew/bin", "/usr/local/bin"}
	if home, err := os.UserHomeDir(); err == nil && home != "" {
		dirs = append([]string{filepath.Join(home, ".local", "bin")}, dirs...)
	}
	return dirs
}

func resolveAssistantBinary(name, pathEnv string, fallbackDirs []string) (string, error) {
	candidates := make([]string, 0, len(fallbackDirs)+6)
	for _, dir := range filepath.SplitList(pathEnv) {
		if dir != "" {
			candidates = append(candidates, dir)
		}
	}
	candidates = append(candidates, fallbackDirs...)
	for _, dir := range candidates {
		full := filepath.Join(dir, name)
		if info, err := os.Stat(full); err == nil && !info.IsDir() && info.Mode()&0o111 != 0 {
			return full, nil
		}
	}
	return "", fmt.Errorf("%s binary not found on PATH or standard install directories", name)
}

func buildAssistantLLMArgs(engine, fullPrompt, screenshotPath string) (binName string, args []string, err error) {
	switch engine {
	case "agy":
		return "agy", []string{"-p", fullPrompt, "--disable-slash-commands", "--output-format", "text", "--print-timeout", "55s"}, nil
	case "codex":
		args = []string{"exec", "--sandbox", "read-only", "--skip-git-repo-check", "--ephemeral"}
		if strings.TrimSpace(screenshotPath) != "" {
			args = append(args, "-i", screenshotPath)
		}
		args = append(args, fullPrompt)
		return "codex", args, nil
	case "claude":
		return "claude", []string{"-p", fullPrompt, "--no-session-persistence", "--tools", ""}, nil
	default:
		return "", nil, fmt.Errorf("unsupported assistant LLM engine %q", engine)
	}
}

func (d *Daemon) invokeAssistantLLM(ctx context.Context, engine, fullPrompt, screenshotPath string) (string, error) {
	if d.assistantRunner != nil {
		return d.assistantRunner(ctx, engine, fullPrompt)
	}
	fallback := assistantFallbackDirs()
	env := enrichedGHEnv(os.Environ(), fallback)

	binName, args, err := buildAssistantLLMArgs(engine, fullPrompt, screenshotPath)
	if err != nil {
		return "", err
	}

	bin, err := resolveAssistantBinary(binName, os.Getenv("PATH"), fallback)
	if err != nil {
		return "", err
	}
	stdout, stderr, err := toolprobe.OutputEnvBoundedTimeout(ctx, assistantLLMTimeout, bin, "", env, 2<<20, 64<<10, args...)
	if err != nil {
		detail := strings.TrimSpace(string(stderr))
		if detail == "" {
			detail = strings.TrimSpace(string(stdout))
		}
		if detail != "" {
			return "", fmt.Errorf("%s: %s", err.Error(), assistantTruncateRunes(detail, 240))
		}
		return "", err
	}
	reply := strings.TrimSpace(string(stdout))
	if reply == "" {
		return "", fmt.Errorf("%s returned empty output", engine)
	}
	return reply, nil
}

func formatAssistantFallbackError(engine string, err error) string {
	if err == nil {
		return engine + ": empty response"
	}
	raw := strings.TrimSpace(err.Error())
	lower := strings.ToLower(raw)
	label := engine
	switch engine {
	case "agy":
		label = "Agy"
	case "codex":
		label = "Codex"
	case "claude":
		label = "Claude"
	}
	switch {
	case strings.Contains(lower, "401") ||
		strings.Contains(lower, "token_expired") ||
		strings.Contains(lower, "refresh token was revoked") ||
		strings.Contains(lower, "refresh_token_reused") ||
		strings.Contains(lower, "not logged in") ||
		strings.Contains(lower, "unauthorized") ||
		strings.Contains(lower, "authentication failed"):
		return fmt.Sprintf("%s auth expired (run %s login)", label, engine)
	case strings.Contains(lower, "binary not found"):
		return fmt.Sprintf("%s CLI not found", label)
	case strings.Contains(lower, "deadline exceeded") || strings.Contains(lower, "timed out"):
		return fmt.Sprintf("%s timed out", label)
	case strings.Contains(lower, "was read as a value of --tools"):
		return fmt.Sprintf("%s CLI rejected arguments", label)
	}
	// Strip noisy multiline stderr down to a concise first line.
	if nl := strings.IndexAny(raw, "\r\n"); nl >= 0 {
		raw = strings.TrimSpace(raw[:nl])
	}
	return fmt.Sprintf("%s: %s", engine, assistantTruncateRunes(raw, 100))
}

func (d *Daemon) runAssistantEngine(ctx context.Context, req validatedAssistantRequest, snap AssistantSnapshot, actions []AssistantAction, deterministicMD, screenshotPath string) (replyMD, engineUsed, fallbackNote string) {
	if req.Engine == "instant" {
		return deterministicMD, "instant", ""
	}
	fullPrompt := buildAssistantLLMPrompt(req, snap, actions, screenshotPath != "")

	engines := []string{req.Engine}
	if req.Engine == "auto" {
		if screenshotPath != "" {
			engines = []string{"codex", "agy", "claude"}
		} else {
			engines = []string{"agy", "codex", "claude"}
		}
	}

	var errs []string
	for _, eng := range engines {
		llmCtx, cancel := context.WithTimeout(ctx, assistantLLMTimeout)
		out, err := d.invokeAssistantLLM(llmCtx, eng, fullPrompt, screenshotPath)
		cancel()
		if err == nil && strings.TrimSpace(out) != "" {
			return strings.TrimSpace(out), eng, ""
		}
		errs = append(errs, formatAssistantFallbackError(eng, err))
	}

	return deterministicMD, "instant", "Using instant mode (" + strings.Join(errs, "; ") + ")"
}

func writeAssistantInputFile(inputsDir, name, mimeType string, data []byte) (AppRunArtifact, string, error) {
	dst := filepath.Join(inputsDir, name)
	if err := os.WriteFile(dst, data, 0o600); err != nil {
		return AppRunArtifact{}, "", err
	}
	sum := sha256.Sum256(data)
	return AppRunArtifact{
		Name:     "inputs/" + name,
		Bytes:    int64(len(data)),
		SHA256:   hex.EncodeToString(sum[:]),
		MimeType: mimeType,
	}, dst, nil
}

func writeAssistantArtifact(outputsDir, runID, name string, data []byte) (AppRunArtifact, error) {
	dst := filepath.Join(outputsDir, name)
	if err := os.WriteFile(dst, data, 0o600); err != nil {
		return AppRunArtifact{}, err
	}
	sum := sha256.Sum256(data)
	return AppRunArtifact{
		Name:        name,
		Bytes:       int64(len(data)),
		SHA256:      hex.EncodeToString(sum[:]),
		MimeType:    detectArtifactMimeType(name),
		DownloadURL: appRunBlobURL("assistant", runID, name, true),
	}, nil
}

// handleSurfaceAssistantRun serves POST /surface/apps/assistant/run behind approvalRoute.
func (d *Daemon) handleSurfaceAssistantRun(w http.ResponseWriter, r *http.Request, origins []string) {
	setSurfaceInputHeaders(w)
	if r.URL.RawQuery != "" {
		writeApprovalRefusal(w, http.StatusBadRequest, "BadRequest", unknownSurfaceKeyMessage)
		return
	}
	origin, fetch, media := r.Header.Values("Origin"), r.Header.Values("Sec-Fetch-Site"), r.Header.Values("Content-Type")
	switch {
	case len(r.Header.Values("Authorization")) != 0 || len(r.Header.Values("Cookie")) != 0:
		writeApprovalRefusal(w, http.StatusForbidden, "Forbidden", "assistant run does not accept cookies or authorization headers")
		return
	case len(origin) != 1 || !allowedApprovalOrigin(r.Header.Get("Origin"), origins):
		writeApprovalRefusal(w, http.StatusForbidden, "CrossOrigin", crossOriginReason(r.Header.Get("Origin")))
		return
	case len(fetch) > 1 || !sameOriginFetch(r.Header.Get("Sec-Fetch-Site")):
		writeApprovalRefusal(w, http.StatusForbidden, "CrossOrigin", "Sec-Fetch-Site must be same-origin when sent")
		return
	}
	if len(media) != 1 {
		writeApprovalRefusal(w, http.StatusUnsupportedMediaType, "UnsupportedMediaType", "use application/json")
		return
	}
	mediaType, _, err := mime.ParseMediaType(media[0])
	if err != nil || mediaType != "application/json" {
		writeApprovalRefusal(w, http.StatusUnsupportedMediaType, "UnsupportedMediaType", "use application/json")
		return
	}
	extendSurfaceAppWriteDeadline(w)

	runsRoot := d.appRunsRoot()
	if runsRoot == "" {
		d.approvalInternal(w, r, errors.New("app-runs store path is not configured"))
		return
	}

	r.Body = http.MaxBytesReader(w, r.Body, maxAssistantRequestBytes)
	bodyBytes, err := io.ReadAll(r.Body)
	if err != nil {
		var tooLarge *http.MaxBytesError
		if errors.As(err, &tooLarge) {
			writeApprovalRefusal(w, http.StatusRequestEntityTooLarge, "TooLarge", "request body exceeds 3 MiB limit")
			return
		}
		writeApprovalRefusal(w, http.StatusBadRequest, "BadRequest", "failed to read request body")
		return
	}

	dec := json.NewDecoder(bytes.NewReader(bodyBytes))
	dec.DisallowUnknownFields()
	var req surfaceAssistantRunRequest
	if err := dec.Decode(&req); err != nil {
		writeApprovalRefusal(w, http.StatusBadRequest, "BadRequest", "invalid JSON request: "+err.Error())
		return
	}
	if err := dec.Decode(&struct{}{}); err != io.EOF {
		writeApprovalRefusal(w, http.StatusBadRequest, "BadRequest", "unexpected trailing JSON data")
		return
	}

	validated, err := validateAssistantRequest(req)
	if err != nil {
		writeApprovalRefusal(w, http.StatusBadRequest, "BadRequest", err.Error())
		return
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

	runDir := filepath.Join(runsRoot, "assistant", runID)
	inputsDir := filepath.Join(runDir, "inputs")
	outputsDir := filepath.Join(runDir, "outputs")
	if err := os.MkdirAll(inputsDir, 0o700); err != nil {
		d.approvalInternal(w, r, err)
		return
	}
	if err := os.MkdirAll(outputsDir, 0o700); err != nil {
		d.approvalInternal(w, r, err)
		return
	}

	inputName := assistantTruncateRunes(strings.ReplaceAll(validated.Prompt, "\n", " "), 72)
	reqSum := sha256.Sum256(bodyBytes)
	runInputs := []AppRunArtifact{{
		Name:     inputName,
		Bytes:    int64(len(bodyBytes)),
		SHA256:   hex.EncodeToString(reqSum[:]),
		MimeType: "application/json; charset=utf-8",
	}}

	promptBytes := []byte(validated.Prompt)
	if len(promptBytes) == 0 || promptBytes[len(promptBytes)-1] != '\n' {
		promptBytes = append(promptBytes, '\n')
	}
	promptArt, _, err := writeAssistantInputFile(inputsDir, "prompt.txt", "text/plain; charset=utf-8", promptBytes)
	if err != nil {
		d.approvalInternal(w, r, err)
		return
	}
	runInputs = append(runInputs, promptArt)

	if len(validated.ViewContextRaw) > 0 {
		vcArt, _, err := writeAssistantInputFile(inputsDir, "view_context.json", "application/json; charset=utf-8", validated.ViewContextRaw)
		if err != nil {
			d.approvalInternal(w, r, err)
			return
		}
		runInputs = append(runInputs, vcArt)
	}

	var screenshotPath string
	if len(validated.ScreenshotPNG) > 0 {
		shotArt, shotPath, err := writeAssistantInputFile(inputsDir, "screenshot.png", "image/png", validated.ScreenshotPNG)
		if err != nil {
			d.approvalInternal(w, r, err)
			return
		}
		screenshotPath = shotPath
		runInputs = append(runInputs, shotArt)
	}

	snap := d.collectAssistantSnapshot(r.Context())
	deterministicMD, actions, summary := synthesizeAssistantResponse(validated.Prompt, snap, validated.ViewContext)
	replyMD, engineUsed, fallbackNote := d.runAssistantEngine(r.Context(), validated, snap, actions, deterministicMD, screenshotPath)
	durationMS := time.Since(started).Milliseconds()

	replyBytes := []byte(replyMD)
	if len(replyBytes) == 0 || replyBytes[len(replyBytes)-1] != '\n' {
		replyBytes = append(replyBytes, '\n')
	}
	snapBytes, err := json.MarshalIndent(snap, "", "  ")
	if err != nil {
		d.approvalInternal(w, r, err)
		return
	}
	snapBytes = append(snapBytes, '\n')

	replyArt, err := writeAssistantArtifact(outputsDir, runID, "reply.md", replyBytes)
	if err != nil {
		d.approvalInternal(w, r, err)
		return
	}
	snapArt, err := writeAssistantArtifact(outputsDir, runID, "snapshot.json", snapBytes)
	if err != nil {
		d.approvalInternal(w, r, err)
		return
	}

	rec := AppRunRecord{
		Schema:          AppRunSchema,
		ID:              runID,
		App:             "assistant",
		Action:          engineUsed,
		Status:          "ok",
		CreatedAt:       createdAt,
		DurationMS:      durationMS,
		Inputs:          runInputs,
		Outputs:         []AppRunArtifact{replyArt, snapArt},
		PreviewMarkdown: boundedUTF8Preview(replyBytes, maxAppRunPreviewBytes),
		PreviewJSON:     boundedUTF8Preview(snapBytes, maxAppRunPreviewBytes),
	}

	d.appRunsMu.Lock()
	writeErr := writeAppRunRecordAtomic(runDir, rec)
	d.appRunsMu.Unlock()
	if writeErr != nil {
		d.approvalInternal(w, r, writeErr)
		return
	}

	writeApprovalJSON(w, http.StatusOK, surfaceAssistantReply{
		Schema:        SurfaceAssistantReplySchema,
		Run:           rec,
		ReplyMarkdown: replyMD,
		EngineUsed:    engineUsed,
		FallbackNote:  fallbackNote,
		Actions:       actions,
		Summary:       summary,
	})
}
