// Package assistantail embeds and executes the Z3-verified AILANG Assistant
// Action Policy module (policy.ail) on the pinned released `ailang` binary.
//
// Go stays strictly the thin I/O boundary: it serializes the raw AI-proposed
// actions + live World snapshot summary into JSON, invokes `evaluateEnvelope`
// on a warm zero-capability `ailang serve-api --mcp --verify-contracts` worker
// (~1ms per call), and decodes the validated Action Cards and evolution intent
// returned by AILANG.
package assistantail

import (
	"context"
	_ "embed"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"sync"
	"time"

	"github.com/sunholo-data/ailang-world/host/ailworker"
)

//go:embed policy.ail
var policySource []byte

const evalTimeout = 10 * time.Second

var (
	policyWorkersMu sync.Mutex
	policyWorkers   = map[string]*ailworker.Worker{}
)

func getPolicyWorker(bin string) *ailworker.Worker {
	policyWorkersMu.Lock()
	defer policyWorkersMu.Unlock()
	if w, ok := policyWorkers[bin]; ok {
		return w
	}
	w := ailworker.NewWithBin(bin, "assistantail/policy.ail", policySource)
	policyWorkers[bin] = w
	return w
}

// PresetSummary is the live preset projection passed to AILANG policy.
type PresetSummary struct {
	Name            string `json:"name"`
	AllowanceActive bool   `json:"allowance_active"`
}

// ScheduleSummary is the live schedule projection passed to AILANG policy.
type ScheduleSummary struct {
	ID     string `json:"id"`
	Paused bool   `json:"paused"`
}

// CommitSummary is one recent git commit passed to AILANG for Evolution A2UI cards.
type CommitSummary struct {
	ShortSHA string `json:"short_sha"`
	Subject  string `json:"subject"`
}

// NoteSummary is one persisted evolution note passed to AILANG for Evolution A2UI cards.
type NoteSummary struct {
	Status string `json:"status"`
	Note   string `json:"note"`
}

// Envelope is the JSON input passed into assistantail/policy.ail.
type Envelope struct {
	Proposals   []json.RawMessage `json:"proposals"`
	A2UICards   []json.RawMessage `json:"a2ui_cards,omitempty"`
	Presets     []PresetSummary   `json:"presets"`
	Schedules   []ScheduleSummary `json:"schedules"`
	ActiveApp   string            `json:"active_app,omitempty"`
	AppTitle    string            `json:"app_title,omitempty"`
	SourceFiles []string          `json:"source_files,omitempty"`
	AppRunRefs  []string          `json:"app_run_refs,omitempty"`
	Commits     []CommitSummary   `json:"commits,omitempty"`
	Notes       []NoteSummary     `json:"notes,omitempty"`
	UserPrompt  string            `json:"user_prompt,omitempty"`
}

// ValidatedAction is one Action Card approved and constructed by AILANG.
type ValidatedAction struct {
	Kind        string `json:"kind"`
	Label       string `json:"label"`
	Description string `json:"description,omitempty"`
	HowTo       string `json:"how_to,omitempty"`
	Preset      string `json:"preset,omitempty"`
	Task        string `json:"task,omitempty"`
	ScheduleID  string `json:"schedule_id,omitempty"`
	Command     string `json:"command,omitempty"`
	Arg         string `json:"arg,omitempty"`
	URL         string `json:"url,omitempty"`
	Hash        string `json:"hash,omitempty"`
}

// RejectedProposal records why AILANG refused one AI-proposed action.
type RejectedProposal struct {
	Reason string `json:"reason"`
}

// Result is the JSON output emitted by assistantail/policy.ail.
type Result struct {
	OK              bool               `json:"ok"`
	Error           string             `json:"error,omitempty"`
	Actions         []ValidatedAction  `json:"actions"`
	A2UICards       []json.RawMessage  `json:"a2ui_cards"`
	RecordEvolution bool               `json:"record_evolution"`
	EvolutionApp    string             `json:"evolution_app"`
	Rejected        []RejectedProposal `json:"rejected"`
}

// EvaluateProposals runs assistantail/policy.ail via a warm zero-capability
// `ailang serve-api --mcp --verify-contracts` worker (~1ms per warm call) and
// returns the validated actions and A2UI cards.
func EvaluateProposals(ctx context.Context, ailangBin string, env Envelope) (Result, error) {
	bin := strings.TrimSpace(ailangBin)
	if bin == "" {
		return Result{}, errors.New("assistantail: ailang binary path is empty")
	}
	if len(env.Proposals) == 0 && len(env.A2UICards) == 0 {
		return Result{OK: true}, nil
	}

	rawEnv, err := json.Marshal(env)
	if err != nil {
		return Result{}, fmt.Errorf("assistantail: marshal envelope: %w", err)
	}

	callCtx, cancel := context.WithTimeout(ctx, evalTimeout)
	defer cancel()

	var res Result
	if err := getPolicyWorker(bin).CallJSONString(callCtx, "evaluateEnvelope", map[string]any{
		"raw": string(rawEnv),
	}, &res); err != nil {
		return Result{}, fmt.Errorf("assistantail: evaluateEnvelope failed: %w", err)
	}
	if !res.OK {
		return res, fmt.Errorf("assistantail: policy error: %s", res.Error)
	}
	return res, nil
}

// EpisodeStateInput holds the typed World record signals for classifying one
// episode's lifecycle status in assistantail/policy.ail.
type EpisodeStateInput struct {
	ID               string `json:"id"`
	HasFinish        bool   `json:"has_finish"`
	FinishOutcome    string `json:"finish_outcome,omitempty"`
	FinishFailed     bool   `json:"finish_failed,omitempty"`
	InFlight         bool   `json:"in_flight"`
	LaunchInProgress bool   `json:"launch_in_progress"`
	RecentActivity   bool   `json:"recent_activity"`
	SessionUnexpired bool   `json:"session_unexpired"`
	HasLaunchEnded   bool   `json:"has_launch_ended"`
	ExitUnproven     bool   `json:"exit_unproven"`
	LaunchExitZero   bool   `json:"launch_exit_zero"`
	LaunchReasonExit bool   `json:"launch_reason_exit"`
}

// EpisodeStatusResult is one classified episode returned by evaluateEpisodes.
type EpisodeStatusResult struct {
	ID      string `json:"id"`
	Status  string `json:"status"`
	Running bool   `json:"running"`
}

type evaluateEpisodesEnvelope struct {
	Episodes []EpisodeStateInput `json:"episodes"`
}

type evaluateEpisodesResponse struct {
	OK       bool                  `json:"ok"`
	Error    string                `json:"error,omitempty"`
	Episodes []EpisodeStatusResult `json:"episodes"`
}

// DuplicateCandidate is one existing episode summary passed into
// evaluateDuplicateLaunch in assistantail/policy.ail.
type DuplicateCandidate struct {
	ID         string `json:"id"`
	Preset     string `json:"preset"`
	TaskSHA256 string `json:"task_sha256"`
	Status     string `json:"status"`
}

// DuplicateLaunchInput is the JSON envelope passed to evaluateDuplicateLaunch.
type DuplicateLaunchInput struct {
	Preset           string               `json:"preset"`
	TaskSHA256       string               `json:"task_sha256"`
	AltTaskSHA256    string               `json:"alt_task_sha256,omitempty"`
	ConfirmDuplicate bool                 `json:"confirm_duplicate"`
	Episodes         []DuplicateCandidate `json:"episodes"`
}

// DuplicateLaunchResult is the decision returned by evaluateDuplicateLaunch.
type DuplicateLaunchResult struct {
	OK             bool   `json:"ok"`
	Error          string `json:"error,omitempty"`
	Allowed        bool   `json:"allowed"`
	Duplicate      bool   `json:"duplicate"`
	RunningEpisode string `json:"running_episode"`
}

// CLICommandAllowed mirrors assistantail/policy.cliCommandAllowed (bound by policy_drift_test.go).
func CLICommandAllowed(cmd string) bool {
	switch cmd {
	case "service_status", "episode_list", "allowance_list", "schedule_list", "app_list", "doctor", "episode_report", "why":
		return true
	default:
		return false
	}
}

// FinishOutcomeFailed mirrors assistantail/policy.finishOutcomeFailed (bound by policy_drift_test.go).
func FinishOutcomeFailed(outcome string) bool {
	switch outcome {
	case "push-failed", "pr-failed", "ambiguous", "failed", "error":
		return true
	default:
		return false
	}
}

// ClassifyEpisodeStatus mirrors assistantail/policy.classifyEpisodeStatus (bound by policy_drift_test.go).
func ClassifyEpisodeStatus(
	hasFinish, finishFailed, inFlight, launchInProgress, recentActivity,
	sessionUnexpired, hasLaunchEnded, exitUnproven, launchExitZero, launchReasonExit bool,
) string {
	if hasFinish {
		if finishFailed {
			return "failed"
		}
		return "finished"
	}
	if inFlight {
		return "running"
	}
	if launchInProgress {
		if sessionUnexpired || recentActivity {
			return "running"
		}
		return "unknown"
	}
	if hasLaunchEnded {
		if exitUnproven {
			return "unknown"
		}
		if launchReasonExit && launchExitZero {
			return "awaiting_review"
		}
		return "failed"
	}
	if recentActivity && sessionUnexpired {
		return "running"
	}
	return "unknown"
}

// EpisodeIsRunning mirrors assistantail/policy.episodeIsRunning (bound by policy_drift_test.go).
func EpisodeIsRunning(status string) bool {
	return status == "running"
}

// EpisodeMatchesDuplicate mirrors assistantail/policy.episodeMatchesDuplicate (bound by policy_drift_test.go).
func EpisodeMatchesDuplicate(reqPreset, reqTaskDigest, epPreset, epTaskDigest, epStatus string) bool {
	return reqPreset != "" && reqTaskDigest != "" && reqPreset == epPreset && reqTaskDigest == epTaskDigest && epStatus == "running"
}

// DuplicateLaunchAllowed mirrors assistantail/policy.duplicateLaunchAllowed (bound by policy_drift_test.go).
func DuplicateLaunchAllowed(hasRunningDuplicate, confirmDuplicate bool) bool {
	return !hasRunningDuplicate || confirmDuplicate
}

// EvaluateEpisodeStatuses classifies a batch of episodes via live AILANG
// assistantail/policy.ail when ailangBin is available, falling back to the
// drift-bound pure mirror when no pinned binary is configured.
func EvaluateEpisodeStatuses(ctx context.Context, ailangBin string, inputs []EpisodeStateInput) ([]EpisodeStatusResult, error) {
	if len(inputs) == 0 {
		return nil, nil
	}
	bin := strings.TrimSpace(ailangBin)
	if bin != "" {
		rawEnv, err := json.Marshal(evaluateEpisodesEnvelope{Episodes: inputs})
		if err != nil {
			return nil, fmt.Errorf("assistantail: marshal episodes: %w", err)
		}
		callCtx, cancel := context.WithTimeout(ctx, evalTimeout)
		defer cancel()
		var res evaluateEpisodesResponse
		if err := getPolicyWorker(bin).CallJSONString(callCtx, "evaluateEpisodes", map[string]any{
			"raw": string(rawEnv),
		}, &res); err == nil && res.OK && len(res.Episodes) == len(inputs) {
			return res.Episodes, nil
		}
	}
	out := make([]EpisodeStatusResult, len(inputs))
	for i, in := range inputs {
		finishFailed := in.FinishFailed || FinishOutcomeFailed(in.FinishOutcome)
		st := ClassifyEpisodeStatus(
			in.HasFinish,
			finishFailed,
			in.InFlight,
			in.LaunchInProgress,
			in.RecentActivity,
			in.SessionUnexpired,
			in.HasLaunchEnded,
			in.ExitUnproven,
			in.LaunchExitZero,
			in.LaunchReasonExit,
		)
		out[i] = EpisodeStatusResult{
			ID:      in.ID,
			Status:  st,
			Running: EpisodeIsRunning(st),
		}
	}
	return out, nil
}

// EvaluateDuplicateLaunch decides whether a launch request conflicts with a
// currently running episode on the same preset and task digest, via live
// AILANG assistantail/policy.ail when ailangBin is available, falling back to
// the drift-bound pure mirror otherwise.
func EvaluateDuplicateLaunch(ctx context.Context, ailangBin string, input DuplicateLaunchInput) (DuplicateLaunchResult, error) {
	bin := strings.TrimSpace(ailangBin)
	if bin != "" {
		rawEnv, err := json.Marshal(input)
		if err != nil {
			return DuplicateLaunchResult{}, fmt.Errorf("assistantail: marshal duplicate launch: %w", err)
		}
		callCtx, cancel := context.WithTimeout(ctx, evalTimeout)
		defer cancel()
		var res DuplicateLaunchResult
		if err := getPolicyWorker(bin).CallJSONString(callCtx, "evaluateDuplicateLaunch", map[string]any{
			"raw": string(rawEnv),
		}, &res); err == nil && res.OK {
			return res, nil
		}
	}
	hasDup := false
	runningID := ""
	for _, ep := range input.Episodes {
		matchesPrimary := EpisodeMatchesDuplicate(input.Preset, input.TaskSHA256, ep.Preset, ep.TaskSHA256, ep.Status)
		matchesAlt := input.AltTaskSHA256 != "" && EpisodeMatchesDuplicate(input.Preset, input.AltTaskSHA256, ep.Preset, ep.TaskSHA256, ep.Status)
		if matchesPrimary || matchesAlt {
			hasDup = true
			runningID = ep.ID
			break
		}
	}
	return DuplicateLaunchResult{
		OK:             true,
		Allowed:        DuplicateLaunchAllowed(hasDup, input.ConfirmDuplicate),
		Duplicate:      hasDup,
		RunningEpisode: runningID,
	}, nil
}
