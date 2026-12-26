// Package assistantail embeds and executes the Z3-verified AILANG Assistant
// Action Policy module (policy.ail) on the pinned released `ailang` binary.
//
// Go stays strictly the thin I/O boundary: it serializes the raw AI-proposed
// actions + live World snapshot summary into JSON, invokes `ailang run` with
// zero FS/Net/Env capabilities (`--caps IO` only), and decodes the validated
// Action Cards and evolution intent returned by AILANG.
package assistantail

import (
	"context"
	_ "embed"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/sunholo-data/ailang-world/host/toolprobe"
)

//go:embed policy.ail
var policySource []byte

const evalTimeout = 10 * time.Second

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

// EvaluateProposals runs assistantail/policy.ail via the pinned `ailang` binary
// (`--caps IO` only, isolated temp module dir) and returns the validated actions
// and A2UI cards.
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
	// policy.ail entrypoint is `main(raw: string)`, so --args-file carries a JSON string.
	argJSON, err := json.Marshal(string(rawEnv))
	if err != nil {
		return Result{}, fmt.Errorf("assistantail: encode arg string: %w", err)
	}

	tmpDir, err := os.MkdirTemp("", "world-asst-ail-*")
	if err != nil {
		return Result{}, fmt.Errorf("assistantail: create temp dir: %w", err)
	}
	defer os.RemoveAll(tmpDir)

	modDir := filepath.Join(tmpDir, "assistantail")
	if err := os.MkdirAll(modDir, 0o700); err != nil {
		return Result{}, fmt.Errorf("assistantail: create module dir: %w", err)
	}
	policyPath := filepath.Join(modDir, "policy.ail")
	if err := os.WriteFile(policyPath, policySource, 0o600); err != nil {
		return Result{}, fmt.Errorf("assistantail: write policy.ail: %w", err)
	}
	argsPath := filepath.Join(tmpDir, "args.json")
	if err := os.WriteFile(argsPath, argJSON, 0o600); err != nil {
		return Result{}, fmt.Errorf("assistantail: write args.json: %w", err)
	}

	runEnv := []string{
		"PATH=" + os.Getenv("PATH"),
		"HOME=" + tmpDir,
		"TMPDIR=" + tmpDir,
	}
	stdout, stderr, err := toolprobe.OutputEnvBoundedTimeout(
		ctx,
		evalTimeout,
		bin,
		"",
		runEnv,
		128<<10,
		32<<10,
		"run",
		"--chdir", tmpDir,
		"--quiet",
		"--caps", "IO",
		"--entry", "main",
		"--args-file", argsPath,
		"assistantail/policy.ail",
	)
	if err != nil {
		detail := strings.TrimSpace(string(stderr))
		if detail != "" {
			return Result{}, fmt.Errorf("assistantail: ailang run failed: %w (%s)", err, detail)
		}
		return Result{}, fmt.Errorf("assistantail: ailang run failed: %w", err)
	}

	out := strings.TrimSpace(string(stdout))
	idx := strings.IndexByte(out, '{')
	if idx < 0 {
		return Result{}, fmt.Errorf("assistantail: no JSON output from policy.ail: %q", out)
	}
	var res Result
	if err := json.Unmarshal([]byte(out[idx:]), &res); err != nil {
		return Result{}, fmt.Errorf("assistantail: parse policy output: %w", err)
	}
	if !res.OK {
		return res, fmt.Errorf("assistantail: policy error: %s", res.Error)
	}
	return res, nil
}
