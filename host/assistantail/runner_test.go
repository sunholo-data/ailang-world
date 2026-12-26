package assistantail

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func resolvePinnedAilangForTest(t *testing.T) string {
	t.Helper()
	if env := strings.TrimSpace(os.Getenv("AILANG_BIN")); env != "" {
		if _, err := os.Stat(env); err == nil {
			return env
		}
	}
	if home, err := os.UserHomeDir(); err == nil && home != "" {
		for _, rel := range []string{
			filepath.Join(".pinned-ailang", "v1.6.3", "ailang"),
			filepath.Join(".pinned-ailang", "ailang"),
		} {
			p := filepath.Join(home, rel)
			if _, err := os.Stat(p); err == nil {
				return p
			}
		}
	}
	t.Skip("pinned ailang binary not found in environment or ~/.pinned-ailang")
	return ""
}

func TestEvaluateProposalsLiveAILANG(t *testing.T) {
	bin := resolvePinnedAilangForTest(t)
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	env := Envelope{
		Proposals: []json.RawMessage{
			json.RawMessage(`{"kind":"episode_launch","preset":"ailang-world","app":"files","label":"Simplify Document Studio UI","task":"Use clean icons and tooltips in Document Studio."}`),
			json.RawMessage(`{"kind":"shell_exec","command":"rm -rf /"}`),
			json.RawMessage(`{"kind":"episode_launch","preset":"hallucinated","task":"bad"}`),
			json.RawMessage(`{"kind":"open_url","url":"https://evil.example/surface","label":"Phish"}`),
		},
		Presets:     []PresetSummary{{Name: "ailang-world", AllowanceActive: true}},
		Schedules:   []ScheduleSummary{{ID: "heartbeat", Paused: false}},
		ActiveApp:   "files",
		AppTitle:    "Document Studio",
		SourceFiles: []string{"apps/files/app.json", "host/surfacepage/app/files-workbench.js"},
		AppRunRefs:  []string{"app-run:files/run-123"},
		UserPrompt:  "can we simplify the ui to icons?",
	}

	res, err := EvaluateProposals(ctx, bin, env)
	if err != nil {
		t.Fatalf("EvaluateProposals failed: %v", err)
	}
	if !res.OK {
		t.Fatalf("expected OK=true, got %+v", res)
	}
	if len(res.Actions) != 1 {
		t.Fatalf("expected 1 accepted action, got %d (%+v)", len(res.Actions), res.Actions)
	}
	act := res.Actions[0]
	if act.Kind != "episode_launch" || act.Preset != "ailang-world" {
		t.Fatalf("unexpected action: %+v", act)
	}
	if !strings.Contains(act.Task, "host/surfacepage/app/files-workbench.js") || !strings.Contains(act.Task, "app-run:files/run-123") {
		t.Fatalf("expected AILANG to enrich task with source files and app-run refs, got: %q", act.Task)
	}
	if !strings.Contains(act.Description, "Active standing allowance") {
		t.Fatalf("expected allowance status in description, got: %q", act.Description)
	}
	if !res.RecordEvolution || res.EvolutionApp != "files" {
		t.Fatalf("expected RecordEvolution=true for files, got %v / %q", res.RecordEvolution, res.EvolutionApp)
	}
	if len(res.Rejected) != 3 {
		t.Fatalf("expected 3 rejected proposals, got %d (%+v)", len(res.Rejected), res.Rejected)
	}
}
