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
	"fmt"
	"strings"
	"sync"
	"time"

	"github.com/sunholo-data/ailang-world/host/ailworker"
)

//go:embed policy.ail
var policySource []byte

const evalTimeout = 30 * time.Second

func resolvePolicyBin(ailangBin string) (string, error) {
	if bin := strings.TrimSpace(ailangBin); bin != "" {
		return bin, nil
	}
	return ailworker.ResolveAilangBin()
}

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

// RelatedEpisodeCandidate is one classified episode summary passed to AILANG
// policy to detect running or awaiting_review overlap on the same app or preset.
type RelatedEpisodeCandidate struct {
	ID        string `json:"id"`
	Preset    string `json:"preset,omitempty"`
	App       string `json:"app,omitempty"`
	Status    string `json:"status"`
	TaskTitle string `json:"task_title,omitempty"`
}

// RelatedEpisode is one overlapping running/awaiting_review episode emitted by
// AILANG policy for assistant overlap warnings and launch cards.
type RelatedEpisode struct {
	ID        string `json:"id"`
	Preset    string `json:"preset,omitempty"`
	App       string `json:"app,omitempty"`
	Status    string `json:"status"`
	TaskTitle string `json:"task_title,omitempty"`
	URL       string `json:"url"`
}

// Envelope is the JSON input passed into assistantail/policy.ail.
type Envelope struct {
	Proposals   []json.RawMessage         `json:"proposals"`
	A2UICards   []json.RawMessage         `json:"a2ui_cards,omitempty"`
	Presets     []PresetSummary           `json:"presets"`
	Schedules   []ScheduleSummary         `json:"schedules"`
	Episodes    []RelatedEpisodeCandidate `json:"episodes,omitempty"`
	ActiveApp   string                    `json:"active_app,omitempty"`
	AppTitle    string                    `json:"app_title,omitempty"`
	SourceFiles []string                  `json:"source_files,omitempty"`
	AppRunRefs  []string                  `json:"app_run_refs,omitempty"`
	Commits     []CommitSummary           `json:"commits,omitempty"`
	Notes       []NoteSummary             `json:"notes,omitempty"`
	UserPrompt  string                    `json:"user_prompt,omitempty"`
}

// ValidatedAction is one Action Card approved and constructed by AILANG.
type ValidatedAction struct {
	Kind            string           `json:"kind"`
	Label           string           `json:"label"`
	Description     string           `json:"description,omitempty"`
	HowTo           string           `json:"how_to,omitempty"`
	Preset          string           `json:"preset,omitempty"`
	App             string           `json:"app,omitempty"`
	Task            string           `json:"task,omitempty"`
	RelatedEpisodes []RelatedEpisode `json:"related_episodes,omitempty"`
	ScheduleID      string           `json:"schedule_id,omitempty"`
	Command         string           `json:"command,omitempty"`
	Arg             string           `json:"arg,omitempty"`
	URL             string           `json:"url,omitempty"`
	Hash            string           `json:"hash,omitempty"`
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
	if len(env.Proposals) == 0 && len(env.A2UICards) == 0 {
		return Result{OK: true}, nil
	}
	bin, err := resolvePolicyBin(ailangBin)
	if err != nil {
		return Result{}, fmt.Errorf("assistantail: resolve ailang binary: %w", err)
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

// QuotaTier mirrors assistantail/policy.quotaTier (bound by policy_drift_test.go).
func QuotaTier(used, limit int) string {
	if limit <= 0 {
		return "unlimited"
	}
	if used >= limit {
		return "capped"
	}
	if used*4 >= limit*3 {
		return "warn"
	}
	return "ok"
}

// AgentProviderBucket mirrors assistantail/policy.agentProviderBucket (bound by policy_drift_test.go).
func AgentProviderBucket(agent string) string {
	switch agent {
	case "agy":
		return "google"
	case "codex":
		return "codex"
	case "claude":
		return "anthropic"
	default:
		return ""
	}
}

// AgentModelProviderBucket mirrors assistantail/policy.agentModelProviderBucket (bound by policy_drift_test.go).
func AgentModelProviderBucket(agent, model string) string {
	switch agent {
	case "agy":
		return "google"
	case "codex":
		return "codex"
	case "claude":
		return "anthropic"
	case "oma", "motoko":
		switch {
		case strings.HasPrefix(model, "openrouter:"), strings.HasPrefix(model, "openrouter/"):
			return "openrouter"
		case strings.HasPrefix(model, "ollama:"), strings.HasPrefix(model, "ollama/"):
			return "ollama"
		case strings.HasPrefix(model, "claude"), strings.HasPrefix(model, "anthropic/"):
			return "anthropic"
		case strings.HasPrefix(model, "gpt"), strings.HasPrefix(model, "openai/"):
			return "codex"
		case strings.HasPrefix(model, "gemini"), strings.HasPrefix(model, "vertex:gemini"), strings.HasPrefix(model, "google/"):
			return "google"
		default:
			return ""
		}
	default:
		return ""
	}
}

// ProviderQuotaAllows mirrors assistantail/policy.providerQuotaAllows (bound by policy_drift_test.go).
func ProviderQuotaAllows(state string, enforced bool) bool {
	if state == "over" {
		return false
	}
	if state == "unknown" && enforced {
		return false
	}
	return true
}

// ProviderQuotaAllowsForBucket mirrors assistantail/policy.providerQuotaAllowsForBucket
// (bound by policy_drift_test.go). Real "over" readings always block every provider;
// Anthropic "unknown" + enforced is admitted when a valid long-lived CLAUDE_CODE_OAUTH_TOKEN
// is configured because Anthropic setup-token credentials cannot read /api/oauth/usage (HTTP 403).
func ProviderQuotaAllowsForBucket(bucket, state string, enforced, hasExecutionToken bool) bool {
	if state == "over" {
		return false
	}
	if state == "unknown" && enforced {
		return bucket == "anthropic" && hasExecutionToken
	}
	return true
}

// NormalizeRunnerKind mirrors assistantail/policy.normalizeRunnerKind (bound by policy_drift_test.go).
func NormalizeRunnerKind(kind string) string {
	if kind == "cloud_run" {
		return "cloud_run"
	}
	return "local"
}

// CloudConcurrencyAllows mirrors assistantail/policy.cloudConcurrencyAllows (bound by policy_drift_test.go).
func CloudConcurrencyAllows(activeCloud, maxCloud int) bool {
	return maxCloud == 0 || activeCloud < maxCloud
}

// CloudResultBoundsVerdict mirrors assistantail/policy.cloudResultBoundsVerdict (bound by policy_drift_test.go).
func CloudResultBoundsVerdict(changedFiles, diffLines, maxFiles, maxLines int, bundleMatch bool) string {
	if !bundleMatch {
		return "bundle_mismatch"
	}
	if maxFiles > 0 && changedFiles > maxFiles {
		return "too_many_files"
	}
	if maxLines > 0 && diffLines > maxLines {
		return "too_many_lines"
	}
	return "ok"
}

// CloudEpisodeOverlayState mirrors assistantail/policy.cloudEpisodeOverlayState (bound by policy_drift_test.go).
func CloudEpisodeOverlayState(outcome string, isActive bool) string {
	if isActive {
		return "running"
	}
	if outcome == "ok" {
		return "ok"
	}
	if outcome == "failed" {
		return "failed"
	}
	return ""
}

// CloudEpisodeRetained mirrors assistantail/policy.cloudEpisodeRetained (bound by policy_drift_test.go).
func CloudEpisodeRetained(isActive bool, ageSeconds, windowSeconds int) bool {
	return isActive || (ageSeconds >= 0 && ageSeconds <= windowSeconds)
}

// ClearOrphanAllowed mirrors assistantail/policy.clearOrphanAllowed (bound by policy_drift_test.go).
func ClearOrphanAllowed(hasActiveEpisode, isCloudEpisode bool, earlyEndReason, blockedKind string, runnerLive bool) bool {
	return hasActiveEpisode && !isCloudEpisode && !runnerLive && (earlyEndReason == "count_absent" || blockedKind == "overlap")
}

// OutboxInboxLenOk mirrors assistantail/policy.outboxInboxLenOk (bound by policy_drift_test.go).
func OutboxInboxLenOk(n int) bool {
	return n >= 1 && n <= 64
}

// OutboxInboxByteOk mirrors assistantail/policy.outboxInboxByteOk (bound by policy_drift_test.go).
func OutboxInboxByteOk(b int, isFirst bool) bool {
	if isFirst {
		return (b >= 97 && b <= 122) || (b >= 48 && b <= 57)
	}
	return (b >= 97 && b <= 122) || (b >= 48 && b <= 57) || b == 46 || b == 95 || b == 45
}

// OutboxInboxIdentOk checks whether inbox satisfies the Z3-verified length and
// byte grammar (OutboxInboxLenOk + OutboxInboxByteOk).
func OutboxInboxIdentOk(inbox string) bool {
	if !OutboxInboxLenOk(len(inbox)) {
		return false
	}
	for i := 0; i < len(inbox); i++ {
		if !OutboxInboxByteOk(int(inbox[i]), i == 0) {
			return false
		}
	}
	return true
}

// OutboxAllowlistCountOk mirrors assistantail/policy.outboxAllowlistCountOk (bound by policy_drift_test.go).
func OutboxAllowlistCountOk(n int) bool {
	return n >= 1 && n <= 16
}

// OutboxTargetAdmitted mirrors assistantail/policy.outboxTargetAdmitted (bound by policy_drift_test.go).
func OutboxTargetAdmitted(targetNonEmpty, targetTrimmed, targetIdentOk, inAllowlist bool, allowlistCount int) bool {
	return targetNonEmpty && targetTrimmed && targetIdentOk && inAllowlist && allowlistCount >= 1 && allowlistCount <= 16
}

// OutboxBatchAdmitted mirrors assistantail/policy.outboxBatchAdmitted (bound by policy_drift_test.go).
func OutboxBatchAdmitted(msgIndex, maxMessages, bodyLen, titleLen int) bool {
	return msgIndex < maxMessages && bodyLen >= 1 && bodyLen <= 2000 && titleLen <= 160
}

// OutboxInboxAllowed mirrors assistantail/policy.outboxInboxAllowed (bound by policy_drift_test.go).
func OutboxInboxAllowed(target string, allowlist []string) bool {
	t := strings.TrimSpace(target)
	if t == "" || t != target {
		return false
	}
	for _, x := range allowlist {
		if x == target {
			return true
		}
	}
	return false
}

// ClassifySummarySignal mirrors assistantail/policy.classifySummarySignal (bound by policy_drift_test.go).
func ClassifySummarySignal(line string) string {
	t := strings.TrimSpace(line)
	s := t
	if strings.HasPrefix(t, "- ") || strings.HasPrefix(t, "* ") {
		s = strings.TrimSpace(t[2:])
	}
	switch {
	case strings.HasPrefix(s, "[DECISION]"):
		return "decision"
	case strings.HasPrefix(s, "[NEEDS-DESIGN]"):
		return "needs_design"
	case strings.HasPrefix(s, "[ROADMAP-GAP]"):
		return "roadmap_gap"
	case strings.HasPrefix(s, "[QUESTION]"):
		return "question"
	case strings.HasPrefix(s, "[HANDOFF:") && !strings.HasPrefix(s, "[HANDOFF:]") && strings.Contains(s, "]"):
		return "handoff"
	case strings.HasPrefix(s, "FIXED: #") || strings.HasPrefix(s, "FIXED:#"):
		return "fixed"
	default:
		return ""
	}
}

// NormalizeRoutingMode mirrors assistantail/policy.normalizeRoutingMode (bound by policy_drift_test.go).
func NormalizeRoutingMode(mode string) string {
	switch mode {
	case "cloud_first_headroom":
		return "cloud_first_headroom"
	case "most_headroom":
		return "most_headroom"
	default:
		return "ordered"
	}
}

// HeadroomCandidateBeats mirrors assistantail/policy.headroomCandidateBeats (bound by policy_drift_test.go).
func HeadroomCandidateBeats(candCloud bool, candHeadroomBps int, candAllowed, bestCloud bool, bestHeadroomBps int, bestAllowed bool, mode string) bool {
	switch mode {
	case "cloud_first_headroom":
		if !candAllowed {
			return false
		}
		if !bestAllowed {
			return true
		}
		if candCloud && !bestCloud {
			return true
		}
		if !candCloud && bestCloud {
			return false
		}
		return candHeadroomBps > bestHeadroomBps
	case "most_headroom":
		if !candAllowed {
			return false
		}
		if !bestAllowed {
			return true
		}
		return candHeadroomBps > bestHeadroomBps
	default:
		return false
	}
}

// EstimateCloudRunCostMicroUSD mirrors assistantail/policy.estimateCloudRunCostMicroUSD (bound by policy_drift_test.go).
func EstimateCloudRunCostMicroUSD(durationSec, vcpu, memGiB int) int64 {
	if durationSec <= 0 || vcpu <= 0 || memGiB <= 0 {
		return 0
	}
	return (int64(durationSec) * (int64(vcpu)*240 + int64(memGiB)*25)) / 10
}

// ReviewBriefSignalTag mirrors assistantail/policy.reviewBriefSignalTag (bound by policy_drift_test.go).
func ReviewBriefSignalTag(hasDecision, hasRoadmapGap, hasNeedsDesign, hasQuestion, deliveryDowngraded, deliveryFailed, awaitingReview, outcomeFailed bool) string {
	switch {
	case hasDecision:
		return "[DECISION]"
	case hasRoadmapGap:
		return "[ROADMAP-GAP]"
	case hasNeedsDesign:
		return "[NEEDS-DESIGN]"
	case hasQuestion:
		return "[QUESTION]"
	case deliveryFailed:
		return "[DELIVERY-FAILED]"
	case deliveryDowngraded:
		return "[DOWNGRADED]"
	case awaitingReview:
		return "[REVIEW-HOLD]"
	case outcomeFailed:
		return "[FAILED]"
	default:
		return "[fyi]"
	}
}

// ReviewBriefSignalTier mirrors assistantail/policy.reviewBriefSignalTier (bound by policy_drift_test.go).
func ReviewBriefSignalTier(tag string) string {
	switch tag {
	case "[DECISION]", "[ROADMAP-GAP]", "[NEEDS-DESIGN]", "[QUESTION]",
		"[DELIVERY-FAILED]", "[DOWNGRADED]", "[REVIEW-HOLD]", "[FAILED]":
		return "high"
	default:
		return "fyi"
	}
}

// ScheduleDeliveryNeedsNotice mirrors assistantail/policy.scheduleDeliveryNeedsNotice (bound by policy_drift_test.go).
func ScheduleDeliveryNeedsNotice(deliveryStatus string, awaitingReview bool) bool {
	return awaitingReview || deliveryStatus == "downgraded_to_draft" || deliveryStatus == "delivery_failed"
}

// EvaluateEpisodeStatuses classifies a batch of episodes via live AILANG
// assistantail/policy.ail. Fails closed (returns an error) if AILANG is
// unavailable or returns an error; there is no Go fallback.
func EvaluateEpisodeStatuses(ctx context.Context, ailangBin string, inputs []EpisodeStateInput) ([]EpisodeStatusResult, error) {
	if len(inputs) == 0 {
		return nil, nil
	}
	bin, err := resolvePolicyBin(ailangBin)
	if err != nil {
		return nil, fmt.Errorf("assistantail: resolve ailang binary: %w", err)
	}
	rawEnv, err := json.Marshal(evaluateEpisodesEnvelope{Episodes: inputs})
	if err != nil {
		return nil, fmt.Errorf("assistantail: marshal episodes: %w", err)
	}
	callCtx, cancel := context.WithTimeout(ctx, evalTimeout)
	defer cancel()
	var res evaluateEpisodesResponse
	if err := getPolicyWorker(bin).CallJSONString(callCtx, "evaluateEpisodes", map[string]any{
		"raw": string(rawEnv),
	}, &res); err != nil {
		return nil, fmt.Errorf("assistantail: evaluateEpisodes failed: %w", err)
	}
	if !res.OK {
		return nil, fmt.Errorf("assistantail: evaluateEpisodes policy error: %s", res.Error)
	}
	if len(res.Episodes) != len(inputs) {
		return nil, fmt.Errorf("assistantail: evaluateEpisodes returned %d results for %d inputs", len(res.Episodes), len(inputs))
	}
	return res.Episodes, nil
}

// EvaluateDuplicateLaunch decides whether a launch request conflicts with a
// currently running episode on the same preset and task digest via live AILANG
// assistantail/policy.ail. Fails closed (returns an error) if AILANG is
// unavailable or returns an error; there is no Go fallback.
func EvaluateDuplicateLaunch(ctx context.Context, ailangBin string, input DuplicateLaunchInput) (DuplicateLaunchResult, error) {
	bin, err := resolvePolicyBin(ailangBin)
	if err != nil {
		return DuplicateLaunchResult{}, fmt.Errorf("assistantail: resolve ailang binary: %w", err)
	}
	rawEnv, err := json.Marshal(input)
	if err != nil {
		return DuplicateLaunchResult{}, fmt.Errorf("assistantail: marshal duplicate launch: %w", err)
	}
	callCtx, cancel := context.WithTimeout(ctx, evalTimeout)
	defer cancel()
	var res DuplicateLaunchResult
	if err := getPolicyWorker(bin).CallJSONString(callCtx, "evaluateDuplicateLaunch", map[string]any{
		"raw": string(rawEnv),
	}, &res); err != nil {
		return DuplicateLaunchResult{}, fmt.Errorf("assistantail: evaluateDuplicateLaunch failed: %w", err)
	}
	if !res.OK {
		return res, fmt.Errorf("assistantail: evaluateDuplicateLaunch policy error: %s", res.Error)
	}
	return res, nil
}

// RelatedEpisodesInput is the JSON envelope passed to evaluateRelatedEpisodes.
type RelatedEpisodesInput struct {
	TargetPreset string                    `json:"target_preset,omitempty"`
	TargetApp    string                    `json:"target_app,omitempty"`
	Episodes     []RelatedEpisodeCandidate `json:"episodes"`
}

// RelatedEpisodesResult is the output of evaluateRelatedEpisodes.
type RelatedEpisodesResult struct {
	OK              bool             `json:"ok"`
	Error           string           `json:"error,omitempty"`
	RelatedEpisodes []RelatedEpisode `json:"related_episodes"`
}

// EvaluateRelatedEpisodes selects running or awaiting_review episodes that
// overlap the target preset or app via live AILANG assistantail/policy.ail.
func EvaluateRelatedEpisodes(ctx context.Context, ailangBin string, input RelatedEpisodesInput) ([]RelatedEpisode, error) {
	if len(input.Episodes) == 0 || (strings.TrimSpace(input.TargetPreset) == "" && strings.TrimSpace(input.TargetApp) == "") {
		return nil, nil
	}
	bin, err := resolvePolicyBin(ailangBin)
	if err != nil {
		return nil, fmt.Errorf("assistantail: resolve ailang binary: %w", err)
	}
	rawEnv, err := json.Marshal(input)
	if err != nil {
		return nil, fmt.Errorf("assistantail: marshal related episodes: %w", err)
	}
	callCtx, cancel := context.WithTimeout(ctx, evalTimeout)
	defer cancel()
	var res RelatedEpisodesResult
	if err := getPolicyWorker(bin).CallJSONString(callCtx, "evaluateRelatedEpisodes", map[string]any{
		"raw": string(rawEnv),
	}, &res); err != nil {
		return nil, fmt.Errorf("assistantail: evaluateRelatedEpisodes failed: %w", err)
	}
	if !res.OK {
		return nil, fmt.Errorf("assistantail: evaluateRelatedEpisodes policy error: %s", res.Error)
	}
	return res.RelatedEpisodes, nil
}

// UINoteCandidate is one UI feedback note projected for AILANG selection and
// resolution decisions.
type UINoteCandidate struct {
	ID                   string `json:"id"`
	Status               string `json:"status"`
	Sentiment            string `json:"sentiment,omitempty"`
	ClaimedEpisode       string `json:"claimed_episode,omitempty"`
	ClaimedEpisodeStatus string `json:"claimed_episode_status,omitempty"`
	ClaimedPROpen        bool   `json:"claimed_pr_open,omitempty"`
}

// UINotesSelectInput is the JSON envelope passed to evaluateUINotesSelect.
type UINotesSelectInput struct {
	TargetsSurfaceUI   bool              `json:"targets_surface_ui"`
	SkipWithoutOpenBad bool              `json:"skip_without_open_bad"`
	Notes              []UINoteCandidate `json:"notes"`
}

// UINotesSelectResult is the decision returned by evaluateUINotesSelect.
type UINotesSelectResult struct {
	OK                 bool     `json:"ok"`
	Error              string   `json:"error,omitempty"`
	SelectableIDs      []string `json:"selectable_ids"`
	ActionableBadCount int      `json:"actionable_bad_count"`
	ShouldRun          bool     `json:"should_run"`
	SkipReason         string   `json:"skip_reason"`
}

// EvaluateUINotesSelect selects actionable open "bad" UI feedback notes and
// decides whether a UI-notes schedule should run via live AILANG policy.
func EvaluateUINotesSelect(ctx context.Context, ailangBin string, input UINotesSelectInput) (UINotesSelectResult, error) {
	bin, err := resolvePolicyBin(ailangBin)
	if err != nil {
		return UINotesSelectResult{}, fmt.Errorf("assistantail: resolve ailang binary: %w", err)
	}
	rawEnv, err := json.Marshal(input)
	if err != nil {
		return UINotesSelectResult{}, fmt.Errorf("assistantail: marshal ui notes select: %w", err)
	}
	callCtx, cancel := context.WithTimeout(ctx, evalTimeout)
	defer cancel()
	var res UINotesSelectResult
	if err := getPolicyWorker(bin).CallJSONString(callCtx, "evaluateUINotesSelect", map[string]any{
		"raw": string(rawEnv),
	}, &res); err != nil {
		return UINotesSelectResult{}, fmt.Errorf("assistantail: evaluateUINotesSelect failed: %w", err)
	}
	if !res.OK {
		return res, fmt.Errorf("assistantail: evaluateUINotesSelect policy error: %s", res.Error)
	}
	return res, nil
}

// UINotesResolutionInput is the JSON envelope passed to evaluateUINotesResolution.
type UINotesResolutionInput struct {
	EpisodeID    string            `json:"episode_id"`
	PRMerged     bool              `json:"pr_merged"`
	GivenNoteIDs []string          `json:"given_note_ids"`
	ClaimText    string            `json:"claim_text"` // the episode's own final message
	Notes        []UINoteCandidate `json:"notes"`
}

// UINotesResolutionResult is the decision returned by evaluateUINotesResolution.
type UINotesResolutionResult struct {
	OK              bool     `json:"ok"`
	Error           string   `json:"error,omitempty"`
	ResolveIDs      []string `json:"resolve_ids"`
	ReleaseClaimIDs []string `json:"release_claim_ids"`
}

// EvaluateUINotesResolution decides which UI feedback notes to mark resolved
// and which episode claims to release upon PR confirmation via live AILANG policy.
func EvaluateUINotesResolution(ctx context.Context, ailangBin string, input UINotesResolutionInput) (UINotesResolutionResult, error) {
	bin, err := resolvePolicyBin(ailangBin)
	if err != nil {
		return UINotesResolutionResult{}, fmt.Errorf("assistantail: resolve ailang binary: %w", err)
	}
	rawEnv, err := json.Marshal(input)
	if err != nil {
		return UINotesResolutionResult{}, fmt.Errorf("assistantail: marshal ui notes resolution: %w", err)
	}
	callCtx, cancel := context.WithTimeout(ctx, evalTimeout)
	defer cancel()
	var res UINotesResolutionResult
	if err := getPolicyWorker(bin).CallJSONString(callCtx, "evaluateUINotesResolution", map[string]any{
		"raw": string(rawEnv),
	}, &res); err != nil {
		return UINotesResolutionResult{}, fmt.Errorf("assistantail: evaluateUINotesResolution failed: %w", err)
	}
	if !res.OK {
		return res, fmt.Errorf("assistantail: evaluateUINotesResolution policy error: %s", res.Error)
	}
	return res, nil
}
