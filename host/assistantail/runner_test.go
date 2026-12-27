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
		Commits:     []CommitSummary{{ShortSHA: "3ea4f57e", Subject: "feat(assistant,ailang): live AILANG policy"}},
		Notes:       []NoteSummary{{Status: "noted", Note: "Use cleaner icons"}},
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
	if len(res.A2UICards) != 1 || !strings.Contains(string(res.A2UICards[0]), `"Document Studio Evolution"`) {
		t.Fatalf("expected AILANG-built Evolution A2UI card, got %+v", res.A2UICards)
	}
	if len(res.Rejected) != 3 {
		t.Fatalf("expected 3 rejected proposals, got %d (%+v)", len(res.Rejected), res.Rejected)
	}

	// Verify AILANG A2UI card sanitization normalizes invalid tones/statuses and drops empty cards.
	cardEnv := Envelope{
		A2UICards: []json.RawMessage{
			json.RawMessage(`{"title":"Live Health","kpis":[{"label":"Episodes","value":"2","tone":"BOGUS"}],"checklist":[{"label":"Allowance","status":"INVALID"}]}`),
			json.RawMessage(`{}`),
		},
	}
	cardRes, err := EvaluateProposals(ctx, bin, cardEnv)
	if err != nil {
		t.Fatalf("EvaluateProposals a2ui cards failed: %v", err)
	}
	if len(cardRes.A2UICards) != 1 {
		t.Fatalf("expected 1 sanitized A2UI card, got %d", len(cardRes.A2UICards))
	}
	gotCard := string(cardRes.A2UICards[0])
	if !strings.Contains(gotCard, `"tone":"neutral"`) || !strings.Contains(gotCard, `"status":"pending"`) {
		t.Fatalf("expected AILANG to normalize tone/status, got %s", gotCard)
	}
}

func TestEvaluateEpisodeStatusesAndDuplicateLaunch(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	// Exercise the drift-bound mirror directly (always runs even without pinned binary).
	runCases := func(t *testing.T, bin string) {
		t.Helper()
		statuses, err := EvaluateEpisodeStatuses(ctx, bin, []EpisodeStateInput{
			{ID: "ep-running", LaunchInProgress: true, SessionUnexpired: true},
			{ID: "ep-ended-unexpired", HasLaunchEnded: true, LaunchExitZero: true, LaunchReasonExit: true, SessionUnexpired: true},
			{ID: "ep-finished", HasFinish: true, FinishOutcome: "done", SessionUnexpired: true},
			{ID: "ep-failed", HasLaunchEnded: true, LaunchExitZero: false, LaunchReasonExit: true, SessionUnexpired: true},
			{ID: "ep-bare-session", SessionUnexpired: true},
			{ID: "ep-unproven", HasLaunchEnded: true, ExitUnproven: true, LaunchExitZero: true, LaunchReasonExit: true},
		})
		if err != nil {
			t.Fatalf("EvaluateEpisodeStatuses: %v", err)
		}
		want := map[string]string{
			"ep-running":         "running",
			"ep-ended-unexpired": "awaiting_review",
			"ep-finished":        "finished",
			"ep-failed":          "failed",
			"ep-bare-session":    "unknown",
			"ep-unproven":        "unknown",
		}
		if len(statuses) != len(want) {
			t.Fatalf("got %d statuses, want %d", len(statuses), len(want))
		}
		for _, s := range statuses {
			if s.Status != want[s.ID] {
				t.Errorf("%s: status = %q, want %q", s.ID, s.Status, want[s.ID])
			}
			if s.Running != (s.Status == "running") {
				t.Errorf("%s: running = %v for status %q", s.ID, s.Running, s.Status)
			}
		}

		// Duplicate running -> refused unless confirmed.
		dupRes, err := EvaluateDuplicateLaunch(ctx, bin, DuplicateLaunchInput{
			Preset:     "ailang-world",
			TaskSHA256: "sha256:abc",
			Episodes: []DuplicateCandidate{
				{ID: "ep-ended", Preset: "ailang-world", TaskSHA256: "sha256:abc", Status: "awaiting_review"},
				{ID: "ep-run", Preset: "ailang-world", TaskSHA256: "sha256:abc", Status: "running"},
			},
		})
		if err != nil {
			t.Fatalf("EvaluateDuplicateLaunch: %v", err)
		}
		if dupRes.Allowed || !dupRes.Duplicate || dupRes.RunningEpisode != "ep-run" {
			t.Fatalf("unexpected duplicate refusal: %+v", dupRes)
		}

		// Confirmed duplicate -> allowed.
		confRes, err := EvaluateDuplicateLaunch(ctx, bin, DuplicateLaunchInput{
			Preset:           "ailang-world",
			TaskSHA256:       "sha256:abc",
			ConfirmDuplicate: true,
			Episodes: []DuplicateCandidate{
				{ID: "ep-run", Preset: "ailang-world", TaskSHA256: "sha256:abc", Status: "running"},
			},
		})
		if err != nil {
			t.Fatalf("EvaluateDuplicateLaunch confirm: %v", err)
		}
		if !confRes.Allowed || !confRes.Duplicate || confRes.RunningEpisode != "ep-run" {
			t.Fatalf("unexpected confirmed duplicate result: %+v", confRes)
		}

		// Ended identical episode -> allowed without confirm.
		endedRes, err := EvaluateDuplicateLaunch(ctx, bin, DuplicateLaunchInput{
			Preset:     "ailang-world",
			TaskSHA256: "sha256:abc",
			Episodes: []DuplicateCandidate{
				{ID: "ep-ended", Preset: "ailang-world", TaskSHA256: "sha256:abc", Status: "awaiting_review"},
			},
		})
		if err != nil {
			t.Fatalf("EvaluateDuplicateLaunch ended: %v", err)
		}
		if !endedRes.Allowed || endedRes.Duplicate {
			t.Fatalf("expected ended duplicate to be allowed: %+v", endedRes)
		}
	}

	t.Run("mirror", func(t *testing.T) { runCases(t, "") })
	t.Run("live_ailang", func(t *testing.T) {
		bin := resolvePinnedAilangForTest(t)
		runCases(t, bin)
	})
}
