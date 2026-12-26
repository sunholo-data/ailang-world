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
