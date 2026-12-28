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
	"regexp"
	"sort"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/sunholo-data/ailang-world/host/ailworker"
	"github.com/sunholo-data/ailang-world/host/assistantail"
	"github.com/sunholo-data/ailang-world/host/episodeguard"
	"github.com/sunholo-data/ailang-world/host/pins"
	"github.com/sunholo-data/ailang-world/host/schedule"
	"github.com/sunholo-data/ailang-world/host/store"
	"github.com/sunholo-data/ailang-world/host/toolprobe"
)

const (
	// SurfaceAssistantReplySchema is the response schema for POST /surface/apps/assistant/run.
	SurfaceAssistantReplySchema = "world/surface-assistant-reply/v1"
	// SurfaceAssistantCLISchema is the response schema for POST /surface/apps/assistant/cli.
	SurfaceAssistantCLISchema = "world/surface-assistant-cli/v1"

	maxAssistantRequestBytes       = 3 * 1024 * 1024 // 3 MiB (prompt + view_context + optional 2 MiB base64 PNG)
	maxAssistantCLIRequestBytes    = 8 * 1024        // 8 KiB
	maxAssistantViewContextBytes   = 16 * 1024       // 16 KiB
	maxAssistantScreenshotB64Bytes = 2 * 1024 * 1024 // 2 MiB base64 PNG
	maxAssistantPromptRunes        = 4000
	maxAssistantHistoryTurns       = 10
	maxAssistantTurnRunes          = 4000
	maxAssistantCLICommandsPerRun  = 3
	maxAssistantCLIOutputBytes     = 16 * 1024 // 16 KiB bounded output
	maxAssistantEpisodes           = 25
	assistantCLITimeout            = 10 * time.Second
	assistantLLMTimeout            = 60 * time.Second
	assistantPromptCLICommands     = "service_status|episode_list|allowance_list|schedule_list|app_list|doctor|episode_report|why"
)

var (
	assistantPNGMagic       = []byte{0x89, 0x50, 0x4e, 0x47, 0x0d, 0x0a, 0x1a, 0x0a}
	assistantEpisodePattern = regexp.MustCompile(`^[a-z0-9][a-z0-9-]{0,63}$`)
	assistantWhyRefPattern  = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9:._/-]{0,127}$`)
	assistantEpReportRe     = regexp.MustCompile(`(?i)\bepisode\s+report\s+([a-z0-9][a-z0-9-]{0,63})\b`)
	assistantExplicitWhyRe  = regexp.MustCompile(`(?i)(?:ailang-worldd\s+|run\s+|^)why\s+([A-Za-z0-9][A-Za-z0-9:._/-]{1,127})(?:\s|$|[?.!,])`)
)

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
	ActiveApp       string             `json:"active_app,omitempty"`
	AppState        map[string]any     `json:"app_state,omitempty"`
	AppRunRefs      []string           `json:"app_run_refs,omitempty"`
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

// AssistantCLICommand names one allowlisted read-only ailang-worldd inspection command.
type AssistantCLICommand struct {
	Command string `json:"command"`
	Arg     string `json:"arg,omitempty"`
}

// AssistantCLIResult holds the bounded output of one allowlisted read-only CLI command.
type AssistantCLIResult struct {
	Command    string `json:"command"`
	Arg        string `json:"arg,omitempty"`
	Display    string `json:"display"`
	OK         bool   `json:"ok"`
	Output     string `json:"output"`
	Truncated  bool   `json:"truncated,omitempty"`
	Error      string `json:"error,omitempty"`
	DurationMS int64  `json:"duration_ms"`
}

// AssistantA2UIKPI is one compact metric tile in an inline A2UI card.
type AssistantA2UIKPI struct {
	Label string `json:"label"`
	Value string `json:"value"`
	Tone  string `json:"tone,omitempty"` // "ok" | "warn" | "error" | "neutral"
}

// AssistantA2UICheckItem is one checklist row in an inline A2UI card.
type AssistantA2UICheckItem struct {
	Label  string `json:"label"`
	Status string `json:"status"` // "done" | "pending" | "blocked" | "warn"
	Detail string `json:"detail,omitempty"`
}

// AssistantA2UITable is a compact structured table in an inline A2UI card.
type AssistantA2UITable struct {
	Columns []string   `json:"columns"`
	Rows    [][]string `json:"rows"`
}

// AssistantA2UICard is a calm, DOM-only inline A2UI card (world/a2ui-view/v1).
type AssistantA2UICard struct {
	Title     string                   `json:"title"`
	Subtitle  string                   `json:"subtitle,omitempty"`
	Badge     string                   `json:"badge,omitempty"`
	KPIs      []AssistantA2UIKPI       `json:"kpis,omitempty"`
	Checklist []AssistantA2UICheckItem `json:"checklist,omitempty"`
	Table     *AssistantA2UITable      `json:"table,omitempty"`
}

type surfaceAssistantRunRequest struct {
	Prompt           string                 `json:"prompt"`
	Engine           string                 `json:"engine,omitempty"`
	History          []assistantHistoryTurn `json:"history,omitempty"`
	ViewContext      json.RawMessage        `json:"view_context,omitempty"`
	ScreenshotPNGB64 string                 `json:"screenshot_png_b64,omitempty"`
	CLICommands      []AssistantCLICommand  `json:"cli_commands,omitempty"`
}

type validatedAssistantRequest struct {
	Prompt         string
	Engine         string
	History        []assistantHistoryTurn
	ViewContextRaw []byte
	ViewContext    *assistantViewContext
	ScreenshotPNG  []byte
	CLICommands    []AssistantCLICommand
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
	Kind            string                        `json:"kind"` // "schedule_resume" | "schedule_run_now" | "episode_launch" | "open_url" | "open_hash" | "cli_inspect"
	Label           string                        `json:"label"`
	Description     string                        `json:"description,omitempty"`
	HowTo           string                        `json:"how_to,omitempty"`
	UITarget        *AssistantUITarget            `json:"ui_target,omitempty"`
	ScheduleID      string                        `json:"schedule_id,omitempty"`
	Preset          string                        `json:"preset,omitempty"`
	App             string                        `json:"app,omitempty"`
	Task            string                        `json:"task,omitempty"`
	TaskSHA256      string                        `json:"task_sha256,omitempty"`
	RelatedEpisodes []assistantail.RelatedEpisode `json:"related_episodes,omitempty"`
	URL             string                        `json:"url,omitempty"`
	Hash            string                        `json:"hash,omitempty"`
	Command         string                        `json:"command,omitempty"`
	Arg             string                        `json:"arg,omitempty"`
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

// AssistantEpisodeSummary is a bounded, secret-free summary of one recent episode
// exposed in the assistant snapshot and the read-only episode_list inspect tool.
type AssistantEpisodeSummary struct {
	ID         string `json:"id"`
	Preset     string `json:"preset,omitempty"`
	App        string `json:"app,omitempty"`
	Agent      string `json:"agent,omitempty"`
	TaskTitle  string `json:"task_title,omitempty"`
	TaskSHA256 string `json:"task_sha256,omitempty"`
	StartedAt  string `json:"started_at,omitempty"`
	EndedAt    string `json:"ended_at,omitempty"`
	ExitCode   *int   `json:"exit_code,omitempty"`
	Status     string `json:"status"` // "running" | "awaiting_review" | "finished" | "failed" | "unknown"
}

type assistantDaemonSnapshot struct {
	Status              string                    `json:"status"`
	ActiveSessions      int                       `json:"active_sessions"`
	ActiveEpisodes      []string                  `json:"active_episodes"`
	Episodes            []AssistantEpisodeSummary `json:"episodes"`
	ExecProfilesLoaded  int                       `json:"exec_profiles_loaded"`
	ExecProfileProjects []string                  `json:"exec_profile_projects"`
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
	ID                 string                   `json:"id"`
	Preset             string                   `json:"preset"`
	Paused             bool                     `json:"paused"`
	PauseReason        string                   `json:"pause_reason,omitempty"`
	LastOutcome        string                   `json:"last_outcome,omitempty"`
	LastDeliveryStatus string                   `json:"last_delivery_status,omitempty"`
	LastPRNumber       int                      `json:"last_pr_number,omitempty"`
	ActiveEpisode      string                   `json:"active_episode,omitempty"`
	Autonomy           schedule.AutonomySummary `json:"autonomy"`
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
	A2UICards     []AssistantA2UICard    `json:"a2ui_cards,omitempty"`
	CLIResults    []AssistantCLIResult   `json:"cli_results,omitempty"`
	Summary       AssistantHealthSummary `json:"summary"`
}

type surfaceAssistantCLIReply struct {
	Schema string             `json:"schema"`
	Result AssistantCLIResult `json:"result"`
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

	var cliCommands []AssistantCLICommand
	if len(req.CLICommands) > maxAssistantCLICommandsPerRun {
		return validatedAssistantRequest{}, fmt.Errorf("cli_commands exceeds %d items", maxAssistantCLICommandsPerRun)
	}
	for i, c := range req.CLICommands {
		cmdName := strings.ToLower(strings.TrimSpace(c.Command))
		arg := strings.TrimSpace(c.Arg)
		if _, _, err := buildAssistantCLIArgs(cmdName, arg); err != nil {
			return validatedAssistantRequest{}, fmt.Errorf("cli_commands[%d]: %w", i, err)
		}
		cliCommands = append(cliCommands, AssistantCLICommand{Command: cmdName, Arg: arg})
	}

	return validatedAssistantRequest{
		Prompt:         prompt,
		Engine:         engine,
		History:        history,
		ViewContextRaw: viewCtxRaw,
		ViewContext:    viewCtx,
		ScreenshotPNG:  screenshotPNG,
		CLICommands:    cliCommands,
	}, nil
}

// buildAssistantCLIArgs maps a strictly allowlisted read-only inspection command
// into exact argv tokens for ailang-worldd (zero shell interpolation).
func buildAssistantCLIArgs(command, arg string) (args []string, display string, err error) {
	cmd := strings.ToLower(strings.TrimSpace(command))
	cleanArg := strings.TrimSpace(arg)
	switch cmd {
	case "service_status":
		if cleanArg != "" {
			return nil, "", errors.New("service_status does not accept an argument")
		}
		return []string{"service", "status"}, "ailang-worldd service status", nil
	case "episode_list":
		if cleanArg != "" {
			return nil, "", errors.New("episode_list does not accept an argument")
		}
		return []string{"episode", "list"}, "world episode list (read-only)", nil
	case "allowance_list":
		if cleanArg != "" {
			return nil, "", errors.New("allowance_list does not accept an argument")
		}
		return []string{"allowance", "list"}, "ailang-worldd allowance list", nil
	case "schedule_list":
		if cleanArg != "" {
			return nil, "", errors.New("schedule_list does not accept an argument")
		}
		return []string{"schedule", "list"}, "ailang-worldd schedule list", nil
	case "app_list":
		if cleanArg != "" {
			return nil, "", errors.New("app_list does not accept an argument")
		}
		return []string{"app", "list"}, "ailang-worldd app list", nil
	case "doctor":
		if cleanArg != "" {
			return nil, "", errors.New("doctor does not accept an argument")
		}
		return []string{"doctor"}, "ailang-worldd doctor", nil
	case "episode_report":
		if !assistantEpisodePattern.MatchString(cleanArg) {
			return nil, "", errors.New("episode_report requires a valid episode_id matching ^[a-z0-9][a-z0-9-]{0,63}$")
		}
		return []string{"episode", "report", cleanArg}, "ailang-worldd episode report " + cleanArg, nil
	case "why":
		if cleanArg == "" || strings.HasPrefix(cleanArg, "-") || strings.Contains(cleanArg, "..") || !assistantWhyRefPattern.MatchString(cleanArg) {
			return nil, "", errors.New("why requires a safe ref (alphanumeric, :, -, ., _, /; must not start with -)")
		}
		return []string{"why", cleanArg}, "ailang-worldd why " + cleanArg, nil
	default:
		return nil, "", fmt.Errorf("unsupported read-only CLI command %q", command)
	}
}

func isLikelyWhyRef(ref string) bool {
	if ref == "" || strings.HasPrefix(ref, "-") || strings.Contains(ref, "..") || !assistantWhyRefPattern.MatchString(ref) {
		return false
	}
	// Require a structured ref marker (digit, colon, dash, slash, underscore, or dot) so
	// ordinary English questions like "why is..." never trigger the CLI why command.
	return strings.ContainsAny(ref, "0123456789:-/_.")
}

func isEpisodeStatusInquiry(lower string) bool {
	return promptMatchesAny(lower,
		"episode list", "list episodes", "recent episodes", "active episodes", "running episodes",
		"already running", "still running", "is this running", "is it running", "is that running",
		"what is running", "what's running", "whats running", "anything running", "currently running",
		"episodes running", "are any episodes", "what are the episodes", "what episodes are",
		"episode status", "check episodes", "check running",
		"did that finish", "did it finish", "did this finish", "did they finish",
		"has that finished", "has it finished", "has this finished", "have they finished",
		"did the episode", "are they done", "are they finished", "is it done", "is that done", "is this done",
		"will this duplicate", "would this duplicate", "worried it will duplicate", "worried about duplicate",
		"duplicate launch", "duplicate episode", "launch a duplicate", "cause a duplicate", "create a duplicate",
	)
}

func detectAssistantCLIIntents(prompt string) []AssistantCLICommand {
	trimmed := strings.TrimSpace(prompt)
	lower := strings.ToLower(trimmed)
	var out []AssistantCLICommand
	seen := map[string]struct{}{}
	add := func(cmd, arg string) {
		if len(out) >= maxAssistantCLICommandsPerRun {
			return
		}
		key := cmd + "|" + arg
		if _, ok := seen[key]; ok {
			return
		}
		if _, _, err := buildAssistantCLIArgs(cmd, arg); err != nil {
			return
		}
		seen[key] = struct{}{}
		out = append(out, AssistantCLICommand{Command: cmd, Arg: arg})
	}

	if promptMatchesAny(lower, "run doctor", "world doctor", "ailang-worldd doctor") || lower == "doctor" {
		add("doctor", "")
	}
	if promptMatchesAny(lower, "service status", "ailang-worldd service status") {
		add("service_status", "")
	}
	if isEpisodeStatusInquiry(lower) {
		add("episode_list", "")
	}
	if promptMatchesAny(lower, "allowance list", "list allowances", "ailang-worldd allowance list") {
		add("allowance_list", "")
	}
	if promptMatchesAny(lower, "schedule list", "list schedules", "ailang-worldd schedule list") {
		add("schedule_list", "")
	}
	if promptMatchesAny(lower, "app list", "list apps", "ailang-worldd app list") {
		add("app_list", "")
	}
	if m := assistantEpReportRe.FindStringSubmatch(trimmed); len(m) == 2 {
		add("episode_report", strings.ToLower(m[1]))
	}
	if m := assistantExplicitWhyRe.FindStringSubmatch(trimmed); len(m) == 2 {
		ref := strings.TrimRight(m[1], ".,;:?!")
		if isLikelyWhyRef(ref) {
			add("why", ref)
		}
	}
	return out
}

func detectAssistantCLIIntentsWithContext(prompt string, snap AssistantSnapshot, viewCtx *assistantViewContext) []AssistantCLICommand {
	base := detectAssistantCLIIntents(prompt)
	lower := strings.ToLower(strings.TrimSpace(prompt))
	if !isEpisodeStatusInquiry(lower) {
		return base
	}
	var extra []AssistantCLICommand
	addEpReport := func(ep string) {
		ep = strings.ToLower(strings.TrimSpace(ep))
		if ep == "" || !assistantEpisodePattern.MatchString(ep) {
			return
		}
		extra = append(extra, AssistantCLICommand{Command: "episode_report", Arg: ep})
	}
	if viewCtx != nil && strings.TrimSpace(viewCtx.ActiveEpisode) != "" {
		addEpReport(viewCtx.ActiveEpisode)
	}
	for _, ep := range snap.Daemon.Episodes {
		if ep.ID != "" && strings.Contains(lower, strings.ToLower(ep.ID)) {
			addEpReport(ep.ID)
		}
	}
	return mergeAssistantCLICommands(base, extra)
}

func mergeAssistantCLICommands(explicit, detected []AssistantCLICommand) []AssistantCLICommand {
	if len(explicit) == 0 && len(detected) == 0 {
		return nil
	}
	out := make([]AssistantCLICommand, 0, maxAssistantCLICommandsPerRun)
	seen := map[string]struct{}{}
	for _, list := range [][]AssistantCLICommand{explicit, detected} {
		for _, c := range list {
			if len(out) >= maxAssistantCLICommandsPerRun {
				return out
			}
			key := c.Command + "|" + c.Arg
			if _, ok := seen[key]; ok {
				continue
			}
			seen[key] = struct{}{}
			out = append(out, c)
		}
	}
	return out
}

func boundAssistantCLIOutput(raw string, maxBytes int) (string, bool) {
	if maxBytes <= 0 || len(raw) <= maxBytes {
		return raw, false
	}
	cut := maxBytes
	for cut > 0 && !utf8.RuneStart(raw[cut]) {
		cut--
	}
	return strings.TrimRight(raw[:cut], "\r\n") + "\n... [truncated]", true
}

func assistantCLIArtifactName(cmd string, idx int) string {
	var b strings.Builder
	for _, r := range strings.ToLower(cmd) {
		if (r >= 'a' && r <= 'z') || (r >= '0' && r <= '9') || r == '_' {
			b.WriteRune(r)
		}
	}
	clean := b.String()
	if clean == "" {
		clean = fmt.Sprintf("cmd_%d", idx)
	}
	return "cli_" + clean + ".txt"
}

func (d *Daemon) runAssistantCLI(ctx context.Context, command, arg string) AssistantCLIResult {
	started := time.Now()
	cmdName := strings.ToLower(strings.TrimSpace(command))
	cleanArg := strings.TrimSpace(arg)
	args, display, err := buildAssistantCLIArgs(cmdName, cleanArg)
	if err != nil {
		return AssistantCLIResult{
			Command:    cmdName,
			Arg:        cleanArg,
			Display:    display,
			OK:         false,
			Error:      err.Error(),
			DurationMS: time.Since(started).Milliseconds(),
		}
	}

	if cmdName == "episode_list" {
		episodes, runningIDs, activeSessions, err := d.collectAssistantEpisodesStrict(ctx)
		out := formatAssistantEpisodeListOutput(episodes, len(runningIDs), activeSessions)
		if err != nil {
			out = "Episode statuses could not be decided, so do not treat any episode as finished: " + err.Error() + "\n" + out
		}
		bounded, truncated := boundAssistantCLIOutput(out, maxAssistantCLIOutputBytes)
		return AssistantCLIResult{
			Command:    cmdName,
			Arg:        cleanArg,
			Display:    display,
			OK:         true,
			Output:     bounded,
			Truncated:  truncated,
			DurationMS: time.Since(started).Milliseconds(),
		}
	}

	if d.assistantCLIRunner != nil {
		cliCtx, cancel := context.WithTimeout(ctx, assistantCLITimeout)
		out, runErr := d.assistantCLIRunner(cliCtx, args)
		cancel()
		bounded, truncated := boundAssistantCLIOutput(strings.TrimSpace(out), maxAssistantCLIOutputBytes)
		res := AssistantCLIResult{
			Command:    cmdName,
			Arg:        cleanArg,
			Display:    display,
			OK:         runErr == nil,
			Output:     bounded,
			Truncated:  truncated,
			DurationMS: time.Since(started).Milliseconds(),
		}
		if runErr != nil {
			res.Error = assistantTruncateRunes(runErr.Error(), 240)
		}
		return res
	}

	if cmdName == "episode_report" && d.store != nil {
		cliCtx, cancel := context.WithTimeout(ctx, assistantCLITimeout)
		rep, found, repErr := d.episodeReport(cliCtx, cleanArg)
		cancel()
		if repErr != nil {
			return AssistantCLIResult{
				Command:    cmdName,
				Arg:        cleanArg,
				Display:    display,
				OK:         false,
				Error:      assistantTruncateRunes(repErr.Error(), 240),
				DurationMS: time.Since(started).Milliseconds(),
			}
		}
		if !found {
			return AssistantCLIResult{
				Command:    cmdName,
				Arg:        cleanArg,
				Display:    display,
				OK:         false,
				Error:      fmt.Sprintf("episode %q not found", cleanArg),
				DurationMS: time.Since(started).Milliseconds(),
			}
		}
		var buf bytes.Buffer
		WriteEpisodeReportText(&buf, rep)
		bounded, truncated := boundAssistantCLIOutput(strings.TrimSpace(buf.String()), maxAssistantCLIOutputBytes)
		return AssistantCLIResult{
			Command:    cmdName,
			Arg:        cleanArg,
			Display:    display,
			OK:         true,
			Output:     bounded,
			Truncated:  truncated,
			DurationMS: time.Since(started).Milliseconds(),
		}
	}

	bin, err := os.Executable()
	if err != nil || strings.TrimSpace(bin) == "" {
		return AssistantCLIResult{
			Command:    cmdName,
			Arg:        cleanArg,
			Display:    display,
			OK:         false,
			Error:      "unable to resolve ailang-worldd executable",
			DurationMS: time.Since(started).Milliseconds(),
		}
	}

	stdout, stderr, runErr := toolprobe.OutputEnvBoundedTimeout(ctx, assistantCLITimeout, bin, "", os.Environ(), 64<<10, 16<<10, args...)
	combined := strings.TrimSpace(string(stdout))
	errText := strings.TrimSpace(string(stderr))
	if combined == "" && errText != "" {
		combined = errText
	} else if runErr != nil && errText != "" && !strings.Contains(combined, errText) {
		combined = combined + "\n" + errText
	}
	bounded, truncated := boundAssistantCLIOutput(combined, maxAssistantCLIOutputBytes)
	res := AssistantCLIResult{
		Command:    cmdName,
		Arg:        cleanArg,
		Display:    display,
		OK:         runErr == nil,
		Output:     bounded,
		Truncated:  truncated,
		DurationMS: time.Since(started).Milliseconds(),
	}
	if runErr != nil {
		res.Error = assistantTruncateRunes(runErr.Error(), 240)
	}
	return res
}

func normalizeA2UITone(tone string) string {
	switch strings.ToLower(strings.TrimSpace(tone)) {
	case "ok", "warn", "error", "neutral":
		return strings.ToLower(strings.TrimSpace(tone))
	default:
		return "neutral"
	}
}

func normalizeA2UICheckStatus(status string) string {
	switch strings.ToLower(strings.TrimSpace(status)) {
	case "done", "pending", "blocked", "warn":
		return strings.ToLower(strings.TrimSpace(status))
	default:
		return "pending"
	}
}

func sanitizeAssistantA2UICard(raw AssistantA2UICard) (AssistantA2UICard, bool) {
	card := AssistantA2UICard{
		Title:    assistantTruncateRunes(strings.TrimSpace(raw.Title), 120),
		Subtitle: assistantTruncateRunes(strings.TrimSpace(raw.Subtitle), 200),
		Badge:    assistantTruncateRunes(strings.TrimSpace(raw.Badge), 40),
	}
	for _, k := range raw.KPIs {
		if len(card.KPIs) >= 8 {
			break
		}
		lbl := assistantTruncateRunes(strings.TrimSpace(k.Label), 64)
		val := assistantTruncateRunes(strings.TrimSpace(k.Value), 64)
		if lbl == "" && val == "" {
			continue
		}
		card.KPIs = append(card.KPIs, AssistantA2UIKPI{
			Label: lbl,
			Value: val,
			Tone:  normalizeA2UITone(k.Tone),
		})
	}
	for _, item := range raw.Checklist {
		if len(card.Checklist) >= 12 {
			break
		}
		lbl := assistantTruncateRunes(strings.TrimSpace(item.Label), 140)
		if lbl == "" {
			continue
		}
		card.Checklist = append(card.Checklist, AssistantA2UICheckItem{
			Label:  lbl,
			Status: normalizeA2UICheckStatus(item.Status),
			Detail: assistantTruncateRunes(strings.TrimSpace(item.Detail), 200),
		})
	}
	if raw.Table != nil && len(raw.Table.Columns) > 0 {
		cols := make([]string, 0, min(len(raw.Table.Columns), 8))
		for _, c := range raw.Table.Columns {
			if len(cols) >= 8 {
				break
			}
			cols = append(cols, assistantTruncateRunes(strings.TrimSpace(c), 64))
		}
		rows := make([][]string, 0, min(len(raw.Table.Rows), 25))
		for _, r := range raw.Table.Rows {
			if len(rows) >= 25 {
				break
			}
			row := make([]string, len(cols))
			for i := range cols {
				if i < len(r) {
					row[i] = assistantTruncateRunes(strings.TrimSpace(r[i]), 160)
				}
			}
			rows = append(rows, row)
		}
		card.Table = &AssistantA2UITable{Columns: cols, Rows: rows}
	}
	if card.Title == "" && len(card.KPIs) == 0 && len(card.Checklist) == 0 && card.Table == nil {
		return AssistantA2UICard{}, false
	}
	if card.Title == "" {
		card.Title = "World Overview"
	}
	return card, true
}

func parseAssistantA2UIBlock(rawJSON string) []AssistantA2UICard {
	trimmed := strings.TrimSpace(rawJSON)
	if trimmed == "" {
		return nil
	}
	var rawCards []AssistantA2UICard
	if strings.HasPrefix(trimmed, "[") {
		if err := json.Unmarshal([]byte(trimmed), &rawCards); err != nil {
			return nil
		}
	} else {
		var wrapper struct {
			Cards []AssistantA2UICard `json:"cards"`
		}
		if err := json.Unmarshal([]byte(trimmed), &wrapper); err == nil && len(wrapper.Cards) > 0 {
			rawCards = wrapper.Cards
		} else {
			var single AssistantA2UICard
			if err := json.Unmarshal([]byte(trimmed), &single); err != nil {
				return nil
			}
			rawCards = []AssistantA2UICard{single}
		}
	}
	out := make([]AssistantA2UICard, 0, min(len(rawCards), 4))
	for _, c := range rawCards {
		if len(out) >= 4 {
			break
		}
		if clean, ok := sanitizeAssistantA2UICard(c); ok {
			out = append(out, clean)
		}
	}
	return out
}

// extractAssistantA2UICards parses any ```world-a2ui ... ``` fenced JSON blocks
// from an assistant reply and strips the raw fence blocks from the prose markdown.
func extractAssistantA2UICards(markdown string) (string, []AssistantA2UICard) {
	lines := strings.Split(strings.ReplaceAll(markdown, "\r\n", "\n"), "\n")
	var kept []string
	var cards []AssistantA2UICard

	inBlock := false
	var buf []string
	for _, line := range lines {
		trimmed := strings.TrimSpace(line)
		if !inBlock {
			if strings.HasPrefix(strings.ToLower(trimmed), "```world-a2ui") {
				inBlock = true
				buf = buf[:0]
				continue
			}
			kept = append(kept, line)
		} else {
			if trimmed == "```" {
				inBlock = false
				parsed := parseAssistantA2UIBlock(strings.Join(buf, "\n"))
				for _, c := range parsed {
					if len(cards) < 4 {
						cards = append(cards, c)
					}
				}
				continue
			}
			buf = append(buf, line)
		}
	}
	if inBlock {
		// Unclosed fence: keep original lines rather than silently dropping user prose.
		kept = append(kept, "```world-a2ui")
		kept = append(kept, buf...)
	}

	cleaned := strings.TrimSpace(strings.Join(kept, "\n"))
	for strings.Contains(cleaned, "\n\n\n") {
		cleaned = strings.ReplaceAll(cleaned, "\n\n\n", "\n\n")
	}
	return cleaned, cards
}

func parseAssistantActionBlock(raw string) []json.RawMessage {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" {
		return nil
	}
	var arr []json.RawMessage
	if err := json.Unmarshal([]byte(trimmed), &arr); err == nil {
		out := make([]json.RawMessage, 0, min(len(arr), 4))
		for _, item := range arr {
			if len(out) >= 4 {
				break
			}
			t := bytes.TrimSpace(item)
			if len(t) > 0 && t[0] == '{' {
				out = append(out, t)
			}
		}
		return out
	}
	var obj map[string]any
	if err := json.Unmarshal([]byte(trimmed), &obj); err == nil && obj != nil {
		return []json.RawMessage{[]byte(trimmed)}
	}
	return nil
}

// extractAssistantActionProposals parses any ```world-action ... ``` fenced JSON
// blocks emitted by the AI and strips the raw fence from prose markdown.
// Every proposal is validated by the live-executed AILANG module host/assistantail/policy.ail.
func extractAssistantActionProposals(markdown string) (string, []json.RawMessage) {
	lines := strings.Split(strings.ReplaceAll(markdown, "\r\n", "\n"), "\n")
	var kept []string
	var proposals []json.RawMessage

	inBlock := false
	var buf []string
	for _, line := range lines {
		trimmed := strings.TrimSpace(line)
		if !inBlock {
			if strings.HasPrefix(strings.ToLower(trimmed), "```world-action") {
				inBlock = true
				buf = buf[:0]
				continue
			}
			kept = append(kept, line)
		} else {
			if trimmed == "```" {
				inBlock = false
				for _, p := range parseAssistantActionBlock(strings.Join(buf, "\n")) {
					if len(proposals) < 4 {
						proposals = append(proposals, p)
					}
				}
				continue
			}
			buf = append(buf, line)
		}
	}
	if inBlock {
		kept = append(kept, "```world-action")
		kept = append(kept, buf...)
	}

	cleaned := strings.TrimSpace(strings.Join(kept, "\n"))
	for strings.Contains(cleaned, "\n\n\n") {
		cleaned = strings.ReplaceAll(cleaned, "\n\n\n", "\n\n")
	}
	return cleaned, proposals
}

func (d *Daemon) resolveAssistantAilangBin() string {
	for _, cand := range []string{strings.TrimSpace(d.cfg.AilangBin), strings.TrimSpace(d.cfg.ToolAilangBin)} {
		if cand != "" {
			if _, err := os.Stat(cand); err == nil {
				return cand
			}
		}
	}
	if home, err := os.UserHomeDir(); err == nil && home != "" {
		for _, rel := range []string{
			filepath.Join(".pinned-ailang", pins.ReleaseFor(pins.RoleInterpreter).Release, "ailang"),
			filepath.Join(".pinned-ailang", "ailang"),
		} {
			p := filepath.Join(home, rel)
			if _, err := os.Stat(p); err == nil {
				return p
			}
		}
	}
	if bin, err := ailworker.ResolveAilangBin(); err == nil && bin != "" {
		return bin
	}
	return ""
}

func (d *Daemon) evaluateAssistantActionProposals(ctx context.Context, env assistantail.Envelope) (assistantail.Result, error) {
	if d.assistantPolicyRunner != nil {
		return d.assistantPolicyRunner(ctx, env)
	}
	bin := d.resolveAssistantAilangBin()
	if bin == "" {
		return assistantail.Result{}, errors.New("no pinned ailang binary available to evaluate assistant actions")
	}
	return assistantail.EvaluateProposals(ctx, bin, env)
}

func mergeValidatedAssistantActions(validated []assistantail.ValidatedAction, existing []AssistantAction) []AssistantAction {
	out := make([]AssistantAction, 0, len(validated)+len(existing))
	seen := make(map[string]struct{}, len(validated)+len(existing))
	keyOf := func(a AssistantAction) string {
		return a.Kind + "|" + a.Preset + "|" + a.ScheduleID + "|" + a.Command + "|" + a.Arg + "|" + a.URL + "|" + a.Hash
	}
	for _, va := range validated {
		taskDigest := ""
		if va.Kind == "episode_launch" && strings.TrimSpace(va.Task) != "" {
			taskDigest, _ = episodeguard.TaskTextDigests(va.Task)
		}
		a := AssistantAction{
			Kind:            va.Kind,
			Label:           va.Label,
			Description:     va.Description,
			HowTo:           va.HowTo,
			Preset:          va.Preset,
			App:             va.App,
			Task:            va.Task,
			TaskSHA256:      taskDigest,
			RelatedEpisodes: va.RelatedEpisodes,
			ScheduleID:      va.ScheduleID,
			Command:         va.Command,
			Arg:             va.Arg,
			URL:             va.URL,
			Hash:            va.Hash,
		}
		k := keyOf(a)
		if _, dup := seen[k]; dup {
			continue
		}
		seen[k] = struct{}{}
		out = append(out, a)
	}
	for _, a := range existing {
		k := keyOf(a)
		if _, dup := seen[k]; dup {
			continue
		}
		seen[k] = struct{}{}
		out = append(out, a)
	}
	return out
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
	if app := strings.TrimSpace(vc.ActiveApp); app != "" {
		parts = append(parts, "active_app="+app)
	}
	if len(vc.AppRunRefs) > 0 {
		refs := vc.AppRunRefs
		if len(refs) > 4 {
			refs = refs[:4]
		}
		parts = append(parts, "app_run_refs=["+assistantTruncateRunes(strings.Join(refs, ", "), 240)+"]")
	}
	if len(vc.AppState) > 0 {
		if raw, err := json.Marshal(vc.AppState); err == nil {
			parts = append(parts, "app_state="+assistantTruncateRunes(string(raw), 320))
		}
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

func normalizeTaskDigest(raw string) string {
	clean := strings.ToLower(strings.TrimSpace(raw))
	if clean == "" {
		return ""
	}
	if strings.HasPrefix(clean, "sha256:") {
		return clean
	}
	if len(clean) == 64 {
		isHex := true
		for _, r := range clean {
			if !((r >= '0' && r <= '9') || (r >= 'a' && r <= 'f')) {
				isHex = false
				break
			}
		}
		if isHex {
			return "sha256:" + clean
		}
	}
	return clean
}

func surfaceTaskDigests(trimmedTask string) (fileDigest, rawDigest string) {
	if trimmedTask == "" {
		return "", ""
	}
	fileSum := sha256.Sum256([]byte(trimmedTask + "\n"))
	rawSum := sha256.Sum256([]byte(trimmedTask))
	return "sha256:" + hex.EncodeToString(fileSum[:]), "sha256:" + hex.EncodeToString(rawSum[:])
}

func (d *Daemon) collectAssistantEpisodes(ctx context.Context) (episodes []AssistantEpisodeSummary, runningIDs []string, activeSessions int) {
	episodes, runningIDs, activeSessions, err := d.collectAssistantEpisodesStrict(ctx)
	if err != nil {
		fmt.Fprintf(d.errLog, "ailang-worldd: assistant episode statuses unavailable: %v\n", err)
	}
	return episodes, runningIDs, activeSessions
}

func (d *Daemon) collectAssistantEpisodesStrict(ctx context.Context) (episodes []AssistantEpisodeSummary, runningIDs []string, activeSessions int, evalErr error) {
	nowUnix := d.approveNow()
	nowTime := time.Unix(nowUnix, 0).UTC()

	type epCandidate struct {
		id               string
		start            *store.EpisodeStart
		sessionUnexpired bool
		sessionCreatedAt int64
	}

	candidates := map[string]*epCandidate{}
	ensureCandidate := func(id string) *epCandidate {
		id = strings.TrimSpace(id)
		if id == "" {
			return nil
		}
		if c, ok := candidates[id]; ok {
			return c
		}
		c := &epCandidate{id: id}
		candidates[id] = c
		return c
	}

	readCtx, cancel := context.WithTimeout(ctx, readDeadline)
	defer cancel()

	if d.credentialsPath != "" {
		ro, err := store.OpenCredentialsReadOnly(d.credentialsPath)
		if err == nil {
			if starts, err := ro.ListRecentEpisodeStarts(readCtx, maxAssistantEpisodes); err == nil {
				for i := range starts {
					st := starts[i]
					if c := ensureCandidate(st.Episode); c != nil {
						cp := st
						c.start = &cp
					}
				}
			}
			if rows, err := ro.ListSessions(readCtx, "", store.MaxListSessions); err == nil {
				for _, row := range rows {
					if row.ExpiresAt > nowUnix {
						activeSessions++
					}
					if row.EpisodeID == "" {
						continue
					}
					c := ensureCandidate(row.EpisodeID)
					if c == nil {
						continue
					}
					if row.ExpiresAt > nowUnix {
						c.sessionUnexpired = true
					}
					if row.CreatedAt > 0 && (c.sessionCreatedAt == 0 || row.CreatedAt < c.sessionCreatedAt) {
						c.sessionCreatedAt = row.CreatedAt
					}
				}
			}
			_ = ro.Close()
		}
	}

	inFlight, lastActivity, recentCommits := d.activity.episodeActivity(nowTime)
	for ep := range inFlight {
		ensureCandidate(ep)
	}
	for ep := range lastActivity {
		ensureCandidate(ep)
	}
	for ep := range recentCommits {
		ensureCandidate(ep)
	}

	if len(candidates) == 0 {
		return []AssistantEpisodeSummary{}, []string{}, activeSessions, nil
	}

	ordered := make([]*epCandidate, 0, len(candidates))
	for _, c := range candidates {
		ordered = append(ordered, c)
	}
	sort.Slice(ordered, func(i, j int) bool {
		si := ""
		if ordered[i].start != nil {
			si = ordered[i].start.StartedAt
		} else if ordered[i].sessionCreatedAt > 0 {
			si = time.Unix(ordered[i].sessionCreatedAt, 0).UTC().Format(time.RFC3339)
		}
		sj := ""
		if ordered[j].start != nil {
			sj = ordered[j].start.StartedAt
		} else if ordered[j].sessionCreatedAt > 0 {
			sj = time.Unix(ordered[j].sessionCreatedAt, 0).UTC().Format(time.RFC3339)
		}
		if si != sj {
			return si > sj
		}
		return ordered[i].id > ordered[j].id
	})
	// Cap before hitting d.store for finish lookups so reads remain strictly bounded.
	if len(ordered) > maxAssistantEpisodes*2 {
		ordered = ordered[:maxAssistantEpisodes*2]
	}

	finishes := make([]*EpisodeFinish, len(ordered))
	stateInputs := make([]assistantail.EpisodeStateInput, len(ordered))
	for i, c := range ordered {
		var fin *EpisodeFinish
		if d.store != nil {
			if f, err := d.readEpisodeFinish(readCtx, c.id); err == nil {
				fin = f
			}
		}
		finishes[i] = fin

		_, hasRecentAct := lastActivity[c.id]
		_, hasRecentCommit := recentCommits[c.id]
		recentAct := hasRecentAct || hasRecentCommit

		launchInProgress := false
		hasLaunchEnded := false
		exitUnproven := false
		launchExitZero := false
		launchReasonExit := false
		if c.start != nil {
			if c.start.LaunchesStarted > len(c.start.Launches) {
				launchInProgress = true
			}
			if len(c.start.Launches) > 0 {
				last := c.start.Launches[len(c.start.Launches)-1]
				if strings.TrimSpace(last.EndedAt) != "" {
					hasLaunchEnded = true
					exitUnproven = last.ExitUnproven
					launchExitZero = last.Exit == 0
					launchReasonExit = last.FinishReason == "exit"
				}
			}
		}
		finishOutcome := ""
		if fin != nil {
			finishOutcome = strings.TrimSpace(fin.Outcome)
		}
		stateInputs[i] = assistantail.EpisodeStateInput{
			ID:               c.id,
			HasFinish:        fin != nil,
			FinishOutcome:    finishOutcome,
			InFlight:         inFlight[c.id],
			LaunchInProgress: launchInProgress,
			RecentActivity:   recentAct,
			SessionUnexpired: c.sessionUnexpired,
			HasLaunchEnded:   hasLaunchEnded,
			ExitUnproven:     exitUnproven,
			LaunchExitZero:   launchExitZero,
			LaunchReasonExit: launchReasonExit,
		}
	}

	// Without a verdict the episodes are still listed, as "unknown", and the error is returned.
	statuses, evalErr := assistantail.EvaluateEpisodeStatuses(ctx, d.resolveAssistantAilangBin(), stateInputs)
	statusByID := make(map[string]string, len(statuses))
	for _, s := range statuses {
		statusByID[s.ID] = s.Status
	}

	episodes = make([]AssistantEpisodeSummary, 0, len(ordered))
	for i, c := range ordered {
		st := statusByID[c.id]
		if st == "" {
			st = "unknown"
		}
		sum := AssistantEpisodeSummary{
			ID:     c.id,
			Status: st,
		}
		if c.start != nil {
			sum.Preset = strings.TrimSpace(c.start.Preset.Name)
			if app := episodeStartApp(c.start); app != nil {
				sum.App = strings.TrimSpace(app.Name)
			}
			sum.Agent = strings.TrimSpace(c.start.Agent)
			sum.StartedAt = strings.TrimSpace(c.start.StartedAt)
			if c.start.Task != nil {
				sum.TaskTitle = assistantTruncateRunes(strings.TrimSpace(c.start.Task.Title), 140)
				sum.TaskSHA256 = normalizeTaskDigest(c.start.Task.SHA256)
			}
			launchInProgress := c.start.LaunchesStarted > len(c.start.Launches)
			if len(c.start.Launches) > 0 {
				if sum.StartedAt == "" {
					sum.StartedAt = strings.TrimSpace(c.start.Launches[0].StartedAt)
				}
				last := c.start.Launches[len(c.start.Launches)-1]
				if !launchInProgress && strings.TrimSpace(last.EndedAt) != "" {
					sum.EndedAt = strings.TrimSpace(last.EndedAt)
					code := last.Exit
					sum.ExitCode = &code
				}
			}
		}
		if sum.StartedAt == "" && c.sessionCreatedAt > 0 {
			sum.StartedAt = time.Unix(c.sessionCreatedAt, 0).UTC().Format(time.RFC3339)
		}
		if sum.EndedAt == "" && finishes[i] != nil && strings.TrimSpace(finishes[i].FinishedAt) != "" {
			sum.EndedAt = strings.TrimSpace(finishes[i].FinishedAt)
		}
		episodes = append(episodes, sum)
	}

	sort.Slice(episodes, func(i, j int) bool {
		ri := episodes[i].Status == "running"
		rj := episodes[j].Status == "running"
		if ri != rj {
			return ri
		}
		if episodes[i].StartedAt != episodes[j].StartedAt {
			return episodes[i].StartedAt > episodes[j].StartedAt
		}
		return episodes[i].ID > episodes[j].ID
	})
	if len(episodes) > maxAssistantEpisodes {
		episodes = episodes[:maxAssistantEpisodes]
	}

	runningIDs = []string{}
	for _, ep := range episodes {
		if ep.Status == "running" {
			runningIDs = append(runningIDs, ep.ID)
		}
	}
	sort.Strings(runningIDs)
	return episodes, runningIDs, activeSessions, evalErr
}

func formatAssistantEpisodeListOutput(episodes []AssistantEpisodeSummary, runningCount, activeSessions int) string {
	if len(episodes) == 0 {
		return fmt.Sprintf("No recent episodes recorded (0 running, %d unexpired session(s)).", activeSessions)
	}
	var b strings.Builder
	b.WriteString(fmt.Sprintf("Recent episodes (%d shown, %d running, %d unexpired session(s)):\n", len(episodes), runningCount, activeSessions))
	for _, ep := range episodes {
		b.WriteString(fmt.Sprintf("- %s | status=%s", ep.ID, ep.Status))
		if ep.Preset != "" {
			b.WriteString(" | preset=" + ep.Preset)
		}
		if ep.App != "" {
			b.WriteString(" | app=" + ep.App)
		}
		if ep.Agent != "" {
			b.WriteString(" | agent=" + ep.Agent)
		}
		if ep.TaskTitle != "" {
			b.WriteString(" | task=" + fmt.Sprintf("%q", ep.TaskTitle))
		}
		if ep.TaskSHA256 != "" {
			b.WriteString(" | task_sha256=" + ep.TaskSHA256)
		}
		if ep.StartedAt != "" {
			b.WriteString(" | started_at=" + ep.StartedAt)
		}
		if ep.EndedAt != "" {
			b.WriteString(" | ended_at=" + ep.EndedAt)
		}
		if ep.ExitCode != nil {
			b.WriteString(fmt.Sprintf(" | exit_code=%d", *ep.ExitCode))
		}
		b.WriteString("\n")
	}
	return strings.TrimRight(b.String(), "\n")
}

func duplicateRunningEpisodeGroups(episodes []AssistantEpisodeSummary) map[string][]string {
	groups := map[string][]string{}
	for _, ep := range episodes {
		if ep.Status != "running" || ep.Preset == "" || ep.TaskSHA256 == "" {
			continue
		}
		key := ep.Preset + "|" + ep.TaskSHA256
		groups[key] = append(groups[key], ep.ID)
	}
	dups := map[string][]string{}
	for key, ids := range groups {
		if len(ids) > 1 {
			sort.Strings(ids)
			dups[key] = ids
		}
	}
	return dups
}

func (d *Daemon) collectAssistantSnapshot(ctx context.Context) AssistantSnapshot {
	nowUnix := d.approveNow()
	nowTime := time.Unix(nowUnix, 0).UTC()

	snap := AssistantSnapshot{
		GeneratedAt: nowTime.Format(time.RFC3339),
		Daemon: assistantDaemonSnapshot{
			Status:              "running",
			ActiveEpisodes:      []string{},
			Episodes:            []AssistantEpisodeSummary{},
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

	// 2. Recent episodes (classified via AILANG policy), active sessions & standing allowances (read-only)
	snap.Daemon.Episodes, snap.Daemon.ActiveEpisodes, snap.Daemon.ActiveSessions = d.collectAssistantEpisodes(ctx)
	coveredPresets := map[string]bool{}
	if d.credentialsPath != "" {
		readCtx, cancel := context.WithTimeout(ctx, readDeadline)
		ro, err := store.OpenCredentialsReadOnly(d.credentialsPath)
		if err == nil {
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
				Autonomy:           st.AutonomySummary(rec.Spec.ID, nowTime, schedule.DefaultAutonomyWindowDays),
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

func pickWorldAppPreset(presets []assistantPresetSnapshot) (presetName string, allowanceActive bool) {
	// Prefer an installed preset named "world" or "ailang-world", or targeting repo "ailang-world"
	// (favoring one with an active standing allowance).
	bestName := ""
	bestActive := false
	for _, p := range presets {
		nameLower := strings.ToLower(strings.TrimSpace(p.Name))
		repoLower := strings.ToLower(strings.TrimSpace(p.Repo))
		isExact := nameLower == "world" || nameLower == "ailang-world"
		isWorldRepo := repoLower == "ailang-world" || strings.HasSuffix(repoLower, "/ailang-world")
		if !isExact && !isWorldRepo {
			continue
		}
		if bestName == "" || (p.AllowanceActive && !bestActive) || (isExact && bestName != "world" && bestName != "ailang-world") {
			bestName = p.Name
			bestActive = p.AllowanceActive
		}
	}
	if bestName == "" {
		return "ailang-world", false
	}
	return bestName, bestActive
}

func buildNewWorldAppTaskBrief(userPrompt string) string {
	clean := strings.TrimSpace(userPrompt)
	return fmt.Sprintf(
		"Build a new AILANG World App requested by the operator:\n\n"+
			"Operator request: %s\n\n"+
			"Follow the established World App architecture:\n"+
			"1. Backend endpoint (`POST /surface/apps/<app>/run`) behind `approvalRoute`, persisting inputs/outputs/preview in `world/app-run/v1` (`host/daemon/surface_app_runs.go`).\n"+
			"2. Register the app tile in the OS App Launcher (`/surface#apps` in `host/surfacepage/app/`) with a dedicated workbench view and `← All Apps` navigation.\n"+
			"3. Follow `design_docs/planned/w-mcp-app-marketplace-and-browser-confinement.md`: strict CSP, 100%% DOM-only rendering (zero `innerHTML`/`outerHTML`/`insertAdjacentHTML`), `credentials: 'omit'` + `cache: 'no-store'` on every `/surface/*` fetch, zero raw `os/exec` imports (`toolprobe` only), and zero bare `context.Background()`.\n"+
			"4. Add Go unit tests and Node DOM/security regression tests, run the full local CI gates, and open a PR against `dev`.",
		clean,
	)
}

func synthesizeAssistantResponse(prompt string, snap AssistantSnapshot, viewCtx *assistantViewContext, cliResults []AssistantCLIResult) (string, []AssistantAction, []AssistantA2UICard, AssistantHealthSummary) {
	summary := summarizeAssistantHealth(snap)
	lower := strings.ToLower(strings.TrimSpace(prompt))

	actions := []AssistantAction{}
	seenAction := map[string]struct{}{}
	addAction := func(a AssistantAction) {
		key := a.Kind + "|" + a.ScheduleID + "|" + a.Preset + "|" + a.URL + "|" + a.Hash + "|" + a.Command + "|" + a.Arg + "|" + a.Label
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

	// 5. Episode launch intent for installed presets (never emit for read-only status/duplicate checks)
	epStatusInquiry := isEpisodeStatusInquiry(lower)
	wantsLaunch := !epStatusInquiry && promptMatchesAny(lower, "session", "episode", "launch", "start", "fix", "work on")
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

	// 7. "Build a New World App" guided launcher
	wantsBuildApp := promptMatchesAny(lower,
		"build a new app",
		"build a new world app",
		"create a world app",
		"create a new app",
		"new world app",
		"new workbench for",
		"make an app for",
		"build an app for",
		"create an app for",
		"build a workbench",
	)
	if wantsBuildApp {
		targetPreset, hasAllowance := pickWorldAppPreset(snap.Presets)
		desc := fmt.Sprintf("Stages a confined %s episode following world/app-run/v1 + #apps OS App Launcher + browser confinement", targetPreset)
		var howTo string
		var uiTarget *AssistantUITarget
		if hasAllowance {
			desc += " · Active standing allowance"
			howTo = fmt.Sprintf("Top Bar → New episode → Select preset %q → Paste World App brief → Launch", targetPreset)
			uiTarget = &AssistantUITarget{
				Route:    "/surface",
				Selector: "#compose-btn",
				Label:    "New episode composer (" + targetPreset + ")",
			}
		} else {
			desc += " · Passkey / standing allowance required"
			howTo = fmt.Sprintf("Top Bar → Repos → Filter %q → Grant standing allowance → Launch episode", targetPreset)
			uiTarget = &AssistantUITarget{
				Route:    "/surface/repos?preset=" + url.QueryEscape(targetPreset),
				Selector: fmt.Sprintf(`[data-preset=%q]`, targetPreset),
				Label:    "Grant standing allowance for " + targetPreset,
			}
		}
		addAction(AssistantAction{
			Kind:        "episode_launch",
			Label:       "Build a New World App (" + targetPreset + ")",
			Description: desc,
			HowTo:       howTo,
			UITarget:    uiTarget,
			Preset:      targetPreset,
			Task:        buildNewWorldAppTaskBrief(prompt),
		})
	}

	// 8. Read-only CLI inspect action cards when diagnostics/CLI checks are requested
	wantsCLIInspect := promptMatchesAny(lower, "doctor", "diagnos", "cli ", "service status", "allowance list", "schedule list", "app list")
	if wantsCLIInspect {
		addAction(AssistantAction{
			Kind:        "cli_inspect",
			Label:       "Run ailang-worldd doctor",
			Description: "Read-only daemon and environment health check (audited via toolprobe)",
			HowTo:       "Assistant → Click Run check (or terminal: ailang-worldd doctor)",
			UITarget: &AssistantUITarget{
				Route:    "/surface",
				Hash:     "#assistant",
				Selector: "#assistant-workbench",
				Label:    "Run read-only doctor check",
			},
			Command: "doctor",
		})
		addAction(AssistantAction{
			Kind:        "cli_inspect",
			Label:       "Run ailang-worldd service status",
			Description: "Read-only service status inspection",
			HowTo:       "Assistant → Click Run check (or terminal: ailang-worldd service status)",
			UITarget: &AssistantUITarget{
				Route:    "/surface",
				Hash:     "#assistant",
				Selector: "#assistant-workbench",
				Label:    "Run read-only service status check",
			},
			Command: "service_status",
		})
	}

	// Build concise, factual Markdown answer strictly from live snapshot.
	var md strings.Builder
	var a2uiCards []AssistantA2UICard
	wantsFullStatus := promptMatchesAny(lower, "status", "health", "summary", "summarize", "overview", "warning", "attention")
	wantsEpisodes := wantsFullStatus || epStatusInquiry || promptMatchesAny(lower, "episode", "running", "duplicate")
	wantsView := promptMatchesAny(lower, "looking at", "this page", "this screen", "current view", "what am i", "screenshot", "capture", "screen")
	wantsSchedules := wantsFullStatus || promptMatchesAny(lower, "schedule", "paused", "cron", "catch up", "catch-up", "trigger", "nightly", "harm", "autonomy", "promote", "demote")
	wantsAllowances := wantsFullStatus || promptMatchesAny(lower, "allowance", "stale", "passkey", "grant", "renew")
	wantsPresets := !epStatusInquiry && promptMatchesAny(lower, "preset", "launch", "episode", "session", "start", "fix")
	wantsRepos := wantsFullStatus || promptMatchesAny(lower, "repo", "refused", "follow", "git")
	wantsUINotes := wantsFullStatus || promptMatchesAny(lower, "ui note", "notes", "feedback")
	wantsErrors := wantsFullStatus || promptMatchesAny(lower, "error", "fail", "telemetry", "bug", "broken", "issue")
	wantsRuns := wantsFullStatus || promptMatchesAny(lower, "workbench", "docparse", "agentq", "run", "recent", "app")

	isExplicitQuery := wantsFullStatus || wantsEpisodes || wantsView || wantsSchedules || wantsAllowances || wantsPresets || wantsRepos || wantsUINotes || wantsErrors || wantsRuns || wantsBuildApp || len(cliResults) > 0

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
		return md.String(), actions, a2uiCards, summary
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

	// Active & recent episodes
	if len(snap.Daemon.ActiveEpisodes) > 0 {
		md.WriteString(fmt.Sprintf("- **Running episodes (%d):** `%s` (%d unexpired session(s)).\n",
			len(snap.Daemon.ActiveEpisodes), strings.Join(snap.Daemon.ActiveEpisodes, "`, `"), snap.Daemon.ActiveSessions))
	} else {
		md.WriteString(fmt.Sprintf("- **Running episodes:** None running right now (%d unexpired session(s), %d exec profile(s) loaded).\n",
			snap.Daemon.ActiveSessions, snap.Daemon.ExecProfilesLoaded))
	}
	if wantsEpisodes && len(snap.Daemon.Episodes) > 0 {
		if dupGroups := duplicateRunningEpisodeGroups(snap.Daemon.Episodes); len(dupGroups) > 0 {
			keys := make([]string, 0, len(dupGroups))
			for k := range dupGroups {
				keys = append(keys, k)
			}
			sort.Strings(keys)
			for _, k := range keys {
				md.WriteString(fmt.Sprintf("- **Duplicate running task detected:** `%s` share an identical preset and task digest.\n",
					strings.Join(dupGroups[k], "`, `")))
			}
		}
		md.WriteString(fmt.Sprintf("\n#### Recent Episodes (%d)\n", len(snap.Daemon.Episodes)))
		for _, ep := range snap.Daemon.Episodes {
			var parts []string
			if ep.Preset != "" {
				parts = append(parts, "preset: `"+ep.Preset+"`")
			}
			if ep.App != "" {
				parts = append(parts, "app: `"+ep.App+"`")
			}
			if ep.Agent != "" {
				parts = append(parts, "agent: `"+ep.Agent+"`")
			}
			if ep.TaskTitle != "" {
				parts = append(parts, fmt.Sprintf("task: %q", ep.TaskTitle))
			}
			if ep.TaskSHA256 != "" {
				parts = append(parts, "digest: `"+ep.TaskSHA256+"`")
			}
			if ep.StartedAt != "" {
				parts = append(parts, "started: `"+ep.StartedAt+"`")
			}
			if ep.EndedAt != "" {
				parts = append(parts, "ended: `"+ep.EndedAt+"`")
			}
			if ep.ExitCode != nil {
				parts = append(parts, fmt.Sprintf("exit: `%d`", *ep.ExitCode))
			}
			detail := ""
			if len(parts) > 0 {
				detail = " — " + strings.Join(parts, " · ")
			}
			md.WriteString(fmt.Sprintf("- **`%s`** (`%s`)%s\n", ep.ID, ep.Status, detail))
		}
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
			if s.Autonomy.TotalRuns() > 0 {
				extra += fmt.Sprintf(" · harm(%dd): H0:%d/H1:%d/H2:%d/H3:%d (streak %d)",
					s.Autonomy.WindowDays,
					s.Autonomy.CountH0, s.Autonomy.CountH1, s.Autonomy.CountH2, s.Autonomy.CountH3,
					s.Autonomy.CleanStreakH0)
				if s.Autonomy.Hint != "" {
					extra += " · `" + s.Autonomy.Hint + "`"
				}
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

	// Guided "Build a New World App" section + Blueprint A2UI card
	if wantsBuildApp {
		md.WriteString("\n#### Build a New World App\n")
		md.WriteString("- Ready to stage a confined `ailang-world` episode using the **`world/app-run/v1`** persistence pattern, **OS App Launcher (`#apps`)**, and **`w-mcp-app-marketplace-and-browser-confinement.md`** guardrails (strict CSP, zero `innerHTML`, `credentials: 'omit'`, `approvalRoute`).\n")
		md.WriteString("- Click **Launch** on the pre-populated Action Card below to start the confined episode.\n")
		a2uiCards = append(a2uiCards, AssistantA2UICard{
			Title:    "New World App Blueprint",
			Subtitle: "world/app-run/v1 + #apps OS App Launcher",
			Badge:    "guided",
			Checklist: []AssistantA2UICheckItem{
				{Label: "Backend handler behind approvalRoute", Status: "pending", Detail: "POST /surface/apps/<app>/run persisting inputs & outputs in world/app-run/v1"},
				{Label: "DOM-only workbench UI", Status: "pending", Detail: "Zero innerHTML, strict CSP, credentials: 'omit' & cache: 'no-store'"},
				{Label: "Register tile in #apps OS Launcher", Status: "pending", Detail: "Dedicated screen + ← All Apps navigation"},
				{Label: "Verify & open PR against dev", Status: "pending", Detail: "Go + Node DOM regression tests & local CI gates"},
			},
		})
	}

	// Read-only CLI inspection outputs (included directly in instant replies)
	if len(cliResults) > 0 {
		md.WriteString("\n#### Read-Only CLI Inspection\n")
		for _, res := range cliResults {
			statusLabel := "ok"
			if !res.OK {
				statusLabel = "error"
			}
			md.WriteString(fmt.Sprintf("\n**`%s`** (%s · %dms)\n\n", res.Display, statusLabel, res.DurationMS))
			body := strings.TrimSpace(res.Output)
			if body == "" && res.Error != "" {
				body = res.Error
			}
			if body == "" {
				body = "(no output)"
			}
			md.WriteString("```text\n")
			md.WriteString(body)
			md.WriteString("\n```\n")
		}
	}

	// Compact Health A2UI card on explicit status queries
	if wantsFullStatus {
		epTone := "neutral"
		if summary.ActiveEpisodes > 0 {
			epTone = "ok"
		}
		pausedTone := "ok"
		if summary.PausedSchedules > 0 {
			pausedTone = "warn"
		}
		staleTone := "ok"
		if summary.StaleAllowances > 0 {
			staleTone = "warn"
		}
		errTone := "ok"
		if summary.RecentErrors > 0 || summary.RefusedRepos > 0 {
			errTone = "error"
		}
		a2uiCards = append(a2uiCards, AssistantA2UICard{
			Title:    "World Live Health",
			Subtitle: "Grounded in live daemon snapshot",
			Badge:    "world/a2ui-view/v1",
			KPIs: []AssistantA2UIKPI{
				{Label: "Active episodes", Value: fmt.Sprintf("%d", summary.ActiveEpisodes), Tone: epTone},
				{Label: "Paused schedules", Value: fmt.Sprintf("%d", summary.PausedSchedules), Tone: pausedTone},
				{Label: "Stale allowances", Value: fmt.Sprintf("%d", summary.StaleAllowances), Tone: staleTone},
				{Label: "UI errors / repos", Value: fmt.Sprintf("%d / %d", summary.RecentErrors, summary.RefusedRepos), Tone: errTone},
			},
		})
	}

	if len(actions) > 0 {
		md.WriteString("\nUse the **Action Cards** below to act directly from the Surface.\n")
	}

	return md.String(), actions, a2uiCards, summary
}

func orDash(s string) string {
	if strings.TrimSpace(s) == "" {
		return "—"
	}
	return s
}

func assistantEpisodeCandidates(episodes []AssistantEpisodeSummary) []assistantail.RelatedEpisodeCandidate {
	out := make([]assistantail.RelatedEpisodeCandidate, 0, len(episodes))
	for _, ep := range episodes {
		out = append(out, assistantail.RelatedEpisodeCandidate{
			ID:        ep.ID,
			Preset:    ep.Preset,
			App:       ep.App,
			Status:    ep.Status,
			TaskTitle: ep.TaskTitle,
		})
	}
	return out
}

func (d *Daemon) attachRelatedEpisodesToActions(ctx context.Context, snap AssistantSnapshot, viewCtx *assistantViewContext, actions []AssistantAction) error {
	activeApp := ""
	if viewCtx != nil {
		activeApp = strings.ToLower(strings.TrimSpace(viewCtx.ActiveApp))
	}
	cands := assistantEpisodeCandidates(snap.Daemon.Episodes)
	bin := d.resolveAssistantAilangBin()
	for i := range actions {
		if actions[i].Kind != "episode_launch" {
			continue
		}
		if actions[i].TaskSHA256 == "" && strings.TrimSpace(actions[i].Task) != "" {
			actions[i].TaskSHA256, _ = episodeguard.TaskTextDigests(actions[i].Task)
		}
		if len(actions[i].RelatedEpisodes) > 0 || len(cands) == 0 {
			continue
		}
		targetApp := strings.TrimSpace(actions[i].App)
		if targetApp == "" {
			targetApp = activeApp
		}
		related, err := assistantail.EvaluateRelatedEpisodes(ctx, bin, assistantail.RelatedEpisodesInput{
			TargetPreset: strings.TrimSpace(actions[i].Preset),
			TargetApp:    targetApp,
			Episodes:     cands,
		})
		if err != nil {
			return err
		}
		if len(related) > 0 {
			actions[i].RelatedEpisodes = related
		}
	}
	return nil
}

func (d *Daemon) formatAssistantOverlapContext(ctx context.Context, req validatedAssistantRequest, snap AssistantSnapshot, actions []AssistantAction) string {
	if len(snap.Daemon.Episodes) == 0 {
		return ""
	}
	type targetKey struct{ preset, app string }
	targets := []targetKey{}
	seenTarget := map[targetKey]bool{}
	addTarget := func(preset, app string) {
		k := targetKey{preset: strings.TrimSpace(preset), app: strings.ToLower(strings.TrimSpace(app))}
		if k.preset == "" && k.app == "" {
			return
		}
		if !seenTarget[k] {
			seenTarget[k] = true
			targets = append(targets, k)
		}
	}
	activeApp := ""
	if req.ViewContext != nil {
		activeApp = strings.ToLower(strings.TrimSpace(req.ViewContext.ActiveApp))
		addTarget(req.ViewContext.SelectedPreset, activeApp)
	}
	for _, a := range actions {
		if a.Kind == "episode_launch" {
			app := a.App
			if app == "" {
				app = activeApp
			}
			addTarget(a.Preset, app)
		}
	}
	// Also check any preset name mentioned in the operator prompt.
	lowerPrompt := strings.ToLower(req.Prompt)
	for _, p := range snap.Presets {
		if p.Name != "" && strings.Contains(lowerPrompt, strings.ToLower(p.Name)) {
			addTarget(p.Name, activeApp)
		}
	}
	if len(targets) == 0 {
		return ""
	}

	cands := assistantEpisodeCandidates(snap.Daemon.Episodes)
	bin := d.resolveAssistantAilangBin()
	seenEp := map[string]bool{}
	var matched []assistantail.RelatedEpisode
	for _, t := range targets {
		rel, err := assistantail.EvaluateRelatedEpisodes(ctx, bin, assistantail.RelatedEpisodesInput{
			TargetPreset: t.preset,
			TargetApp:    t.app,
			Episodes:     cands,
		})
		if err != nil {
			continue
		}
		for _, r := range rel {
			if !seenEp[r.ID] {
				seenEp[r.ID] = true
				matched = append(matched, r)
			}
		}
	}
	if len(matched) == 0 {
		return ""
	}
	var b strings.Builder
	b.WriteString("Already running or awaiting review for this app or preset (warn the operator about likely overlap before proposing more work):\n")
	for _, ep := range matched {
		b.WriteString(fmt.Sprintf("- %s (%s)", ep.ID, ep.Status))
		if ep.Preset != "" {
			b.WriteString(" | preset=" + ep.Preset)
		}
		if ep.App != "" {
			b.WriteString(" | app=" + ep.App)
		}
		if ep.TaskTitle != "" {
			b.WriteString(fmt.Sprintf(" | task=%q", ep.TaskTitle))
		}
		if ep.URL != "" {
			b.WriteString(" | link=" + ep.URL)
		}
		b.WriteByte('\n')
	}
	return strings.TrimRight(b.String(), "\n")
}

func formatOverlapWarningMarkdown(actions []AssistantAction) string {
	seen := map[string]bool{}
	var items []assistantail.RelatedEpisode
	for _, a := range actions {
		if a.Kind != "episode_launch" {
			continue
		}
		for _, ep := range a.RelatedEpisodes {
			if ep.ID != "" && !seen[ep.ID] {
				seen[ep.ID] = true
				items = append(items, ep)
			}
		}
	}
	if len(items) == 0 {
		return ""
	}
	var b strings.Builder
	b.WriteString("**Likely overlap:** Existing episode(s) are already running or awaiting review for this app/preset — review them before starting more work:\n")
	for _, ep := range items {
		line := fmt.Sprintf("- [`%s`](%s) (`%s`)", ep.ID, ep.URL, ep.Status)
		if ep.TaskTitle != "" {
			line += " — " + ep.TaskTitle
		}
		b.WriteString(line + "\n")
	}
	return strings.TrimRight(b.String(), "\n")
}

func buildAssistantLLMPrompt(req validatedAssistantRequest, snap AssistantSnapshot, actions []AssistantAction, cliResults []AssistantCLIResult, hasScreenshot bool, activeAppCtx string) string {
	return buildAssistantLLMPromptWithOverlap(req, snap, actions, cliResults, hasScreenshot, activeAppCtx, "")
}

func buildAssistantLLMPromptWithOverlap(req validatedAssistantRequest, snap AssistantSnapshot, actions []AssistantAction, cliResults []AssistantCLIResult, hasScreenshot bool, activeAppCtx, overlapCtx string) string {
	snapJSON, _ := json.Marshal(snap)
	var b strings.Builder
	b.WriteString("You are the AILANG World OS Assistant embedded in /surface and /surface/repos.\n")
	b.WriteString("CRITICAL EXECUTION RULE: Answer in ONE direct turn using ONLY the live World state JSON, active-app context, and read-only CLI inspection outputs below. Do NOT invoke any file, shell, search, web, or MCP tools during this turn. Do NOT propose an `episode_launch` merely to look up, check, or inspect World state — answer status, running-episode, completion, and duplicate-launch questions directly from `daemon.episodes` and `Read-Only World CLI Inspection Outputs`. Only emit a fenced ```world-action `episode_launch` block when the operator wants code edits or a genuinely new confined task (and never when an identical preset+task episode is already `running` in `daemon.episodes`).\n")
	b.WriteString("Answer the operator concisely in clean Markdown.\n")
	b.WriteString("Never invent episodes, schedules, PRs, presets, or errors that are not in the snapshot.\n")
	b.WriteString("Episode status accuracy: `daemon.episodes` classifies each recent episode as `running`, `awaiting_review`, `finished`, `failed`, or `unknown`. Only episodes with `status: \"running\"` are currently running — an unexpired session credential does NOT mean an episode is running. If `status` is `unknown`, state that its running state cannot be proven rather than guessing. Compare `preset`, `task_title`, and `task_sha256` directly to detect duplicate tasks.\n")
	b.WriteString("Overlap warning (same job, different wording): before proposing any `episode_launch` card, check the running and `awaiting_review` episodes for the same app or preset listed below (and in `daemon.episodes`). If any exist, explicitly warn the operator about the likely overlap — naming each episode ID, its status (`running` or `awaiting_review`), and its task title — before offering more work. Still allow offering the `episode_launch` card when the task wording or scope differs: overlap is a warning, not a refusal (only an identical preset+task digest is refused on launch).\n")
	b.WriteString("Never hand the operator `cli_inspect` cards for information that is already present in `daemon.episodes` or `Read-Only World CLI Inspection Outputs` — answer directly from that data instead.\n")
	b.WriteString("Never claim you executed mutations yourself — the Surface UI renders clickable Action Cards below your reply.\n")
	b.WriteString("When guiding the operator through UI steps, include concise \"How to do this yourself\" paths (e.g. `Top Bar → Repos → Filter \"world\" → Grant standing allowance`) matching the Action Card `how_to` / `ui_target` guidance.\n")
	b.WriteString("Optional structured A2UI cards: when metrics, checklists, or comparison tables make an answer clearer than prose, you MAY emit a fenced ```world-a2ui JSON block matching `{\"title\":\"...\",\"subtitle\":\"...\",\"badge\":\"...\",\"kpis\":[{\"label\":\"...\",\"value\":\"...\",\"tone\":\"ok|warn|error|neutral\"}],\"checklist\":[{\"label\":\"...\",\"status\":\"done|pending|blocked|warn\",\"detail\":\"...\"}],\"table\":{\"columns\":[\"...\"],\"rows\":[[\"...\"]]}}`. The UI renders it inline as a calm card and strips the raw JSON fence.\n")
	b.WriteString("Structured Action Proposals (validated by AILANG policy): whenever the operator wants to make a change, improve/simplify/fix/personalise an app, start a new episode, resume or run a schedule, or run a read-only World check not already provided below, emit a fenced ```world-action JSON block (one object or an array of up to 4 objects). Supported kinds:\n")
	b.WriteString("- `{\"kind\":\"episode_launch\",\"preset\":\"<installed preset name>\",\"app\":\"<active_app if evolving an app>\",\"label\":\"Short button title\",\"description\":\"What this confined episode will do\",\"task\":\"Concrete, actionable task brief for the confined episode\"}`\n")
	b.WriteString("- `{\"kind\":\"schedule_resume\",\"schedule_id\":\"<id>\",\"label\":\"Resume <id>\"}` or `schedule_run_now`\n")
	b.WriteString("- `{\"kind\":\"cli_inspect\",\"command\":\"" + assistantPromptCLICommands + "\",\"arg\":\"...\",\"label\":\"...\"}`\n")
	b.WriteString("- `{\"kind\":\"open_url\",\"url\":\"/surface/...\",\"label\":\"...\"}` or `{\"kind\":\"open_hash\",\"hash\":\"#...\",\"label\":\"...\"}`\n")
	b.WriteString("The daemon executes AILANG policy (assistantail/policy.ail) to validate every proposed action against the live snapshot and renders clickable Launch/Action Cards below your reply. Do NOT tell the user to manually copy/paste a brief when you can emit a ```world-action episode_launch block directly.\n\n")
	b.WriteString("Operator Primer (AILANG World):\n")
	b.WriteString("- Authority model: Standing allowances are bound to preset SHA-256 + exec profile digest. Stale allowances are renewed via a WebAuthn Passkey ceremony on /surface/repos. Binary `ailang-worldd service upgrade --pause` stays terminal-attended.\n")
	b.WriteString("- Schedules: Support `auto_merge_on_green_ci`, direct-merge fallback on green CI, circuit breaker pause on repeated failures, and safe `resume` / `run-now` actions via POST /surface/schedules.\n")
	b.WriteString("- Workbenches (world/app-run/v1): `#docparse` (offline document parsing/conversion), `#agentq` (local redacted DuckDB/Parquet session analytics), and `#assistant` (this workbench).\n")
	b.WriteString("- Episode launch: Installed presets with an active non-stale standing allowance can be launched from the UI via POST /surface/episode-launch; otherwise the operator grants/renews an allowance on /surface/repos.\n")
	b.WriteString("- Always cite exact IDs, PR numbers, preset names, and live counts from the snapshot.\n\n")
	b.WriteString("Live World Snapshot JSON:\n")
	b.Write(snapJSON)
	b.WriteString("\n")

	if len(cliResults) > 0 {
		b.WriteString("\nRead-Only World CLI Inspection Outputs:\n")
		for _, res := range cliResults {
			status := "ok"
			if !res.OK {
				status = "error"
			}
			b.WriteString(fmt.Sprintf("--- %s (%s, %dms) ---\n", res.Display, status, res.DurationMS))
			if res.Output != "" {
				b.WriteString(res.Output)
				b.WriteString("\n")
			}
			if res.Error != "" {
				b.WriteString("error: " + res.Error + "\n")
			}
		}
	}

	if vcSummary := formatAssistantViewContextSummary(req.ViewContext); vcSummary != "" {
		b.WriteString("\nCurrent Operator View Context:\n")
		b.WriteString(vcSummary)
		b.WriteString("\n")
	}
	if strings.TrimSpace(activeAppCtx) != "" {
		b.WriteString("\nActive World App Context (source files & recent evolution history):\n")
		b.WriteString(activeAppCtx)
		b.WriteString("\n")
	}
	if strings.TrimSpace(overlapCtx) != "" {
		b.WriteString("\nRelated Episodes Already Running or Awaiting Review:\n")
		b.WriteString(overlapCtx)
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

func (d *Daemon) assistantFallbackDirs() []string {
	dirs := []string{"/opt/homebrew/bin", "/usr/local/bin"}
	if home, err := os.UserHomeDir(); err == nil && home != "" {
		dirs = append([]string{filepath.Join(home, ".local", "bin")}, dirs...)
	}
	if d != nil {
		if nodeBin := strings.TrimSpace(d.cfg.ExecNode); nodeBin != "" && filepath.IsAbs(nodeBin) {
			dirs = append([]string{filepath.Dir(nodeBin)}, dirs...)
		}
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
		return "agy", []string{"-p", fullPrompt, "--effort", "low", "--disable-slash-commands", "--output-format", "text", "--print-timeout", "55s"}, nil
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

// invokeAssistantLLM runs one engine and returns its whole reply. A non-nil sink
// also receives the engine's stdout as the CLI writes it.
func (d *Daemon) invokeAssistantLLM(ctx context.Context, engine, fullPrompt, screenshotPath string, sink *assistantStreamSink) (string, error) {
	if d.assistantRunner != nil {
		out, err := d.assistantRunner(ctx, engine, fullPrompt)
		if err == nil {
			sink.delta([]byte(out))
		}
		return out, err
	}
	fallback := d.assistantFallbackDirs()
	env := enrichedGHEnv(os.Environ(), fallback)

	binName, args, err := buildAssistantLLMArgs(engine, fullPrompt, screenshotPath)
	if err != nil {
		return "", err
	}

	if engine == "claude" {
		extra, tokenErr := d.launchEnv(engine)
		if tokenErr != nil {
			return "", tokenErr
		}
		env = append(env, extra...)
	}

	bin, err := resolveAssistantBinary(binName, os.Getenv("PATH"), fallback)
	if err != nil {
		return "", err
	}
	stdout, stderr, err := toolprobe.StreamEnvBoundedTimeout(ctx, assistantLLMTimeout, bin, "", env, 2<<20, 64<<10, sink.delta, args...)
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

func assistantEngineLabel(engine string) string {
	switch engine {
	case "agy":
		return "Agy"
	case "codex":
		return "Codex"
	case "claude":
		return "Claude"
	}
	return engine
}

func formatAssistantFallbackError(engine string, err error) string {
	if err == nil {
		return engine + ": empty response"
	}
	var tokenErr *claudeTokenError
	if errors.As(err, &tokenErr) {
		return tokenErr.Error()
	}
	raw := strings.TrimSpace(err.Error())
	lower := strings.ToLower(raw)
	label := assistantEngineLabel(engine)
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

func (d *Daemon) runAssistantEngine(ctx context.Context, req validatedAssistantRequest, snap AssistantSnapshot, actions []AssistantAction, cliResults []AssistantCLIResult, deterministicMD, screenshotPath string) (replyMD, engineUsed, fallbackNote string) {
	return d.streamAssistantEngine(ctx, req, snap, actions, cliResults, deterministicMD, screenshotPath, "", nil)
}

// streamAssistantEngine is runAssistantEngine reporting to sink (nil: nobody). Each engine
// attempt starts with an "engine" or "fallback" status, which voids the deltas before it.
func (d *Daemon) streamAssistantEngine(ctx context.Context, req validatedAssistantRequest, snap AssistantSnapshot, actions []AssistantAction, cliResults []AssistantCLIResult, deterministicMD, screenshotPath, activeAppCtx string, sink *assistantStreamSink) (replyMD, engineUsed, fallbackNote string) {
	if req.Engine == "instant" {
		sink.delta([]byte(deterministicMD))
		return deterministicMD, "instant", ""
	}
	fullPrompt := buildAssistantLLMPromptWithOverlap(req, snap, actions, cliResults, screenshotPath != "", activeAppCtx, d.formatAssistantOverlapContext(ctx, req, snap, actions))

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
		sink.status("engine", eng, "Asking "+assistantEngineLabel(eng)+"…")
		llmCtx, cancel := context.WithTimeout(ctx, assistantLLMTimeout)
		out, err := d.invokeAssistantLLM(llmCtx, eng, fullPrompt, screenshotPath, sink)
		cancel()
		if err == nil && strings.TrimSpace(out) != "" {
			return strings.TrimSpace(out), eng, ""
		}
		errs = append(errs, formatAssistantFallbackError(eng, err))
	}

	sink.status("fallback", "instant", "No AI engine answered. Showing the instant summary…")
	sink.delta([]byte(deterministicMD))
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
	validated, bodyBytes, ok := d.admitAssistantRequest(w, r, origins)
	if !ok {
		return
	}
	reply, err := d.executeAssistantRun(r.Context(), validated, bodyBytes, nil)
	if err != nil {
		d.approvalInternal(w, r, err)
		return
	}
	writeApprovalJSON(w, http.StatusOK, reply)
}

// admitAssistantRequest applies the guards the run and stream routes share: origin, media
// type, size and request validation. When ok is false the refusal is already written.
func (d *Daemon) admitAssistantRequest(w http.ResponseWriter, r *http.Request, origins []string) (validated validatedAssistantRequest, bodyBytes []byte, ok bool) {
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

	if d.appRunsRoot() == "" {
		d.approvalInternal(w, r, errAppRunsUnconfigured)
		return
	}

	r.Body = http.MaxBytesReader(w, r.Body, maxAssistantRequestBytes)
	bodyBytes, err = io.ReadAll(r.Body)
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

	validated, err = validateAssistantRequest(req)
	if err != nil {
		writeApprovalRefusal(w, http.StatusBadRequest, "BadRequest", err.Error())
		return
	}
	return validated, bodyBytes, true
}

var errAppRunsUnconfigured = errors.New("app-runs store path is not configured")

// executeAssistantRun answers one admitted request and persists its app-run record. A non-nil
// sink receives progress while it works; the returned reply is the same either way.
func (d *Daemon) executeAssistantRun(ctx context.Context, validated validatedAssistantRequest, bodyBytes []byte, sink *assistantStreamSink) (surfaceAssistantReply, error) {
	var none surfaceAssistantReply
	runsRoot := d.appRunsRoot()
	if runsRoot == "" {
		return none, errAppRunsUnconfigured
	}
	sink.status("snapshot", validated.Engine, "Inspecting live World state…")

	var randBuf [3]byte
	if _, err := rand.Read(randBuf[:]); err != nil {
		return none, err
	}
	nowUnix := d.approveNow()
	started := time.Now()
	runID := fmt.Sprintf("run-%d-%s", nowUnix, hex.EncodeToString(randBuf[:]))
	createdAt := time.Unix(nowUnix, 0).UTC().Format(time.RFC3339)

	runDir := filepath.Join(runsRoot, "assistant", runID)
	inputsDir := filepath.Join(runDir, "inputs")
	outputsDir := filepath.Join(runDir, "outputs")
	if err := os.MkdirAll(inputsDir, 0o700); err != nil {
		return none, err
	}
	if err := os.MkdirAll(outputsDir, 0o700); err != nil {
		return none, err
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
		return none, err
	}
	runInputs = append(runInputs, promptArt)

	if len(validated.ViewContextRaw) > 0 {
		vcArt, _, err := writeAssistantInputFile(inputsDir, "view_context.json", "application/json; charset=utf-8", validated.ViewContextRaw)
		if err != nil {
			return none, err
		}
		runInputs = append(runInputs, vcArt)
	}

	var screenshotPath string
	if len(validated.ScreenshotPNG) > 0 {
		shotArt, shotPath, err := writeAssistantInputFile(inputsDir, "screenshot.png", "image/png", validated.ScreenshotPNG)
		if err != nil {
			return none, err
		}
		screenshotPath = shotPath
		runInputs = append(runInputs, shotArt)
	}

	snap := d.collectAssistantSnapshot(ctx)

	cliCommands := mergeAssistantCLICommands(validated.CLICommands, detectAssistantCLIIntentsWithContext(validated.Prompt, snap, validated.ViewContext))
	var cliResults []AssistantCLIResult
	var cliArtifacts []AppRunArtifact
	for i, cmd := range cliCommands {
		sink.status("inspect", validated.Engine, "Running a read-only World check…")
		res := d.runAssistantCLI(ctx, cmd.Command, cmd.Arg)
		cliResults = append(cliResults, res)
		var outBuf strings.Builder
		outBuf.WriteString("$ " + res.Display + "\n")
		if res.Output != "" {
			outBuf.WriteString(res.Output + "\n")
		}
		if res.Error != "" {
			outBuf.WriteString("error: " + res.Error + "\n")
		}
		artName := assistantCLIArtifactName(res.Command, i)
		cliArt, err := writeAssistantArtifact(outputsDir, runID, artName, []byte(outBuf.String()))
		if err != nil {
			return none, err
		}
		cliArtifacts = append(cliArtifacts, cliArt)
	}

	deterministicMD, actions, deterministicCards, summary := synthesizeAssistantResponse(validated.Prompt, snap, validated.ViewContext, cliResults)
	if validated.Engine == "instant" {
		d.enrichAssistantAppEvolution(ctx, validated.Prompt, validated.ViewContext, snap, &deterministicMD, &actions, &deterministicCards)
	}
	_ = d.attachRelatedEpisodesToActions(ctx, snap, validated.ViewContext, actions)
	if warnMD := formatOverlapWarningMarkdown(actions); warnMD != "" {
		deterministicMD = warnMD + "\n\n" + deterministicMD
	}
	activeAppCtx := d.formatActiveAppPromptContext(ctx, validated.ViewContext)
	rawReplyMD, engineUsed, fallbackNote := d.streamAssistantEngine(ctx, validated, snap, actions, cliResults, deterministicMD, screenshotPath, activeAppCtx, sink)
	replyMD, parsedCards := extractAssistantA2UICards(rawReplyMD)
	replyMD, rawProposals := extractAssistantActionProposals(replyMD)
	var ailCards []AssistantA2UICard
	if len(rawProposals) > 0 || len(parsedCards) > 0 {
		rawCardMsgs := make([]json.RawMessage, 0, len(parsedCards))
		for _, c := range parsedCards {
			if raw, err := json.Marshal(c); err == nil {
				rawCardMsgs = append(rawCardMsgs, raw)
			}
		}
		env := d.buildAssistantPolicyEnvelope(ctx, rawProposals, rawCardMsgs, snap, validated.ViewContext, validated.Prompt)
		if policyRes, err := d.evaluateAssistantActionProposals(ctx, env); err == nil && policyRes.OK {
			if len(policyRes.Actions) > 0 {
				actions = mergeValidatedAssistantActions(policyRes.Actions, actions)
			}
			for _, rawCard := range policyRes.A2UICards {
				var c AssistantA2UICard
				if json.Unmarshal(rawCard, &c) == nil && c.Title != "" {
					ailCards = append(ailCards, c)
				}
			}
			if policyRes.RecordEvolution && policyRes.EvolutionApp != "" {
				d.persistAssistantEvolutionNote(policyRes.EvolutionApp, validated.Prompt, validated.ViewContext)
			}
		}
	}
	_ = d.attachRelatedEpisodesToActions(ctx, snap, validated.ViewContext, actions)
	a2uiCards := ailCards
	if len(a2uiCards) == 0 {
		a2uiCards = parsedCards
	}
	if len(a2uiCards) == 0 && len(deterministicCards) > 0 {
		a2uiCards = deterministicCards
	}
	durationMS := time.Since(started).Milliseconds()

	replyBytes := []byte(replyMD)
	if len(replyBytes) == 0 || replyBytes[len(replyBytes)-1] != '\n' {
		replyBytes = append(replyBytes, '\n')
	}
	snapBytes, err := json.MarshalIndent(snap, "", "  ")
	if err != nil {
		return none, err
	}
	snapBytes = append(snapBytes, '\n')

	replyArt, err := writeAssistantArtifact(outputsDir, runID, "reply.md", replyBytes)
	if err != nil {
		return none, err
	}
	snapArt, err := writeAssistantArtifact(outputsDir, runID, "snapshot.json", snapBytes)
	if err != nil {
		return none, err
	}

	runOutputs := make([]AppRunArtifact, 0, 2+len(cliArtifacts))
	runOutputs = append(runOutputs, replyArt, snapArt)
	runOutputs = append(runOutputs, cliArtifacts...)

	rec := AppRunRecord{
		Schema:          AppRunSchema,
		ID:              runID,
		App:             "assistant",
		Action:          engineUsed,
		Status:          "ok",
		CreatedAt:       createdAt,
		DurationMS:      durationMS,
		Inputs:          runInputs,
		Outputs:         runOutputs,
		PreviewMarkdown: boundedUTF8Preview(replyBytes, maxAppRunPreviewBytes),
		PreviewJSON:     boundedUTF8Preview(snapBytes, maxAppRunPreviewBytes),
	}

	d.appRunsMu.Lock()
	writeErr := writeAppRunRecordAtomic(runDir, rec)
	d.appRunsMu.Unlock()
	if writeErr != nil {
		return none, writeErr
	}

	return surfaceAssistantReply{
		Schema:        SurfaceAssistantReplySchema,
		Run:           rec,
		ReplyMarkdown: replyMD,
		EngineUsed:    engineUsed,
		FallbackNote:  fallbackNote,
		Actions:       actions,
		A2UICards:     a2uiCards,
		CLIResults:    cliResults,
		Summary:       summary,
	}, nil
}

// handleSurfaceAssistantCLI serves POST /surface/apps/assistant/cli behind approvalRoute.
// It executes strictly allowlisted read-only ailang-worldd inspection commands via toolprobe.
func (d *Daemon) handleSurfaceAssistantCLI(w http.ResponseWriter, r *http.Request, origins []string) {
	setSurfaceInputHeaders(w)
	if r.URL.RawQuery != "" {
		writeApprovalRefusal(w, http.StatusBadRequest, "BadRequest", unknownSurfaceKeyMessage)
		return
	}
	origin, fetch, media := r.Header.Values("Origin"), r.Header.Values("Sec-Fetch-Site"), r.Header.Values("Content-Type")
	switch {
	case len(r.Header.Values("Authorization")) != 0 || len(r.Header.Values("Cookie")) != 0:
		writeApprovalRefusal(w, http.StatusForbidden, "Forbidden", "assistant cli does not accept cookies or authorization headers")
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

	r.Body = http.MaxBytesReader(w, r.Body, maxAssistantCLIRequestBytes)
	bodyBytes, err := io.ReadAll(r.Body)
	if err != nil {
		var tooLarge *http.MaxBytesError
		if errors.As(err, &tooLarge) {
			writeApprovalRefusal(w, http.StatusRequestEntityTooLarge, "TooLarge", "request body exceeds 8 KiB limit")
			return
		}
		writeApprovalRefusal(w, http.StatusBadRequest, "BadRequest", "failed to read request body")
		return
	}

	dec := json.NewDecoder(bytes.NewReader(bodyBytes))
	dec.DisallowUnknownFields()
	var req AssistantCLICommand
	if err := dec.Decode(&req); err != nil {
		writeApprovalRefusal(w, http.StatusBadRequest, "BadRequest", "invalid JSON request: "+err.Error())
		return
	}
	if err := dec.Decode(&struct{}{}); err != io.EOF {
		writeApprovalRefusal(w, http.StatusBadRequest, "BadRequest", "unexpected trailing JSON data")
		return
	}
	if _, _, err := buildAssistantCLIArgs(req.Command, req.Arg); err != nil {
		writeApprovalRefusal(w, http.StatusBadRequest, "BadRequest", err.Error())
		return
	}

	res := d.runAssistantCLI(r.Context(), req.Command, req.Arg)
	writeApprovalJSON(w, http.StatusOK, surfaceAssistantCLIReply{
		Schema: SurfaceAssistantCLISchema,
		Result: res,
	})
}
