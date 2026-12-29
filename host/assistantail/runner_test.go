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
			filepath.Join(".pinned-ailang", "v1.8.0", "ailang"),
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

	t.Run("fails_closed_without_ailang", func(t *testing.T) {
		badBin := filepath.Join(t.TempDir(), "nonexistent-ailang")
		if _, err := EvaluateEpisodeStatuses(ctx, badBin, []EpisodeStateInput{{ID: "ep-1", LaunchInProgress: true, SessionUnexpired: true}}); err == nil {
			t.Fatal("EvaluateEpisodeStatuses must fail closed when ailang binary is unavailable, got nil")
		}
		if _, err := EvaluateDuplicateLaunch(ctx, badBin, DuplicateLaunchInput{Preset: "p", TaskSHA256: "sha256:abc"}); err == nil {
			t.Fatal("EvaluateDuplicateLaunch must fail closed when ailang binary is unavailable, got nil")
		}
		if _, err := EvaluateRelatedEpisodes(ctx, badBin, RelatedEpisodesInput{
			TargetPreset: "p",
			Episodes:     []RelatedEpisodeCandidate{{ID: "ep-1", Preset: "p", Status: "running"}},
		}); err == nil {
			t.Fatal("EvaluateRelatedEpisodes must fail closed when ailang binary is unavailable, got nil")
		}
		if _, err := EvaluateUINotesSelect(ctx, badBin, UINotesSelectInput{TargetsSurfaceUI: true, SkipWithoutOpenBad: true}); err == nil {
			t.Fatal("EvaluateUINotesSelect must fail closed when ailang binary is unavailable, got nil")
		}
		if _, err := EvaluateUINotesResolution(ctx, badBin, UINotesResolutionInput{EpisodeID: "ep-1", PRMerged: true}); err == nil {
			t.Fatal("EvaluateUINotesResolution must fail closed when ailang binary is unavailable, got nil")
		}
	})
	t.Run("live_ailang", func(t *testing.T) {
		bin := resolvePinnedAilangForTest(t)
		runCases(t, bin)

		// Related episodes overlap (warning, not refusal)
		rel, err := EvaluateRelatedEpisodes(ctx, bin, RelatedEpisodesInput{
			TargetPreset: "ailang-world",
			TargetApp:    "files",
			Episodes: []RelatedEpisodeCandidate{
				{ID: "ep-run", Preset: "ailang-world", App: "files", Status: "running", TaskTitle: "Running work"},
				{ID: "ep-rev", Preset: "other", App: "files", Status: "awaiting_review", TaskTitle: "Waiting review"},
				{ID: "ep-done", Preset: "ailang-world", App: "files", Status: "finished", TaskTitle: "Old"},
			},
		})
		if err != nil {
			t.Fatalf("EvaluateRelatedEpisodes: %v", err)
		}
		if len(rel) != 2 || rel[0].ID != "ep-run" || rel[1].ID != "ep-rev" || rel[0].URL != "#review/ep-run" {
			t.Fatalf("unexpected related episodes: %+v", rel)
		}

		// UI notes select + opt-in skip gate
		selSkip, err := EvaluateUINotesSelect(ctx, bin, UINotesSelectInput{
			TargetsSurfaceUI:   true,
			SkipWithoutOpenBad: true,
			Notes: []UINoteCandidate{
				{ID: "fb-good", Status: "open", Sentiment: "good"},
				{ID: "fb-claimed", Status: "open", Sentiment: "bad", ClaimedEpisode: "ep-1", ClaimedEpisodeStatus: "running"},
				{ID: "fb-pr-open", Status: "open", Sentiment: "bad", ClaimedEpisode: "ep-2", ClaimedEpisodeStatus: "finished", ClaimedPROpen: true},
				{ID: "fb-resolved", Status: "resolved", Sentiment: "bad"},
			},
		})
		if err != nil {
			t.Fatalf("EvaluateUINotesSelect skip: %v", err)
		}
		if selSkip.ShouldRun || selSkip.ActionableBadCount != 0 || selSkip.SkipReason == "" {
			t.Fatalf("expected skip with 0 actionable bad notes, got %+v", selSkip)
		}
		selRun, err := EvaluateUINotesSelect(ctx, bin, UINotesSelectInput{
			TargetsSurfaceUI:   true,
			SkipWithoutOpenBad: true,
			Notes: []UINoteCandidate{
				{ID: "fb-open-bad", Status: "open", Sentiment: "bad"},
				{ID: "fb-failed-claim", Status: "open", Sentiment: "bad", ClaimedEpisode: "ep-old", ClaimedEpisodeStatus: "failed"},
			},
		})
		if err != nil {
			t.Fatalf("EvaluateUINotesSelect run: %v", err)
		}
		if !selRun.ShouldRun || selRun.ActionableBadCount != 2 || len(selRun.SelectableIDs) != 2 {
			t.Fatalf("expected run with 2 selectable bad notes, got %+v", selRun)
		}

		// UI notes resolution: only addressed + given notes resolve when PR merged
		resMerged, err := EvaluateUINotesResolution(ctx, bin, UINotesResolutionInput{
			EpisodeID:    "ep-1",
			PRMerged:     true,
			GivenNoteIDs: []string{"fb-1", "fb-2"},
			ClaimText:    "I also read fb-2.\n UI-Notes-Addressed: fb-1, fb-unassigned\nThanks",
			Notes: []UINoteCandidate{
				{ID: "fb-1", Status: "open", ClaimedEpisode: "ep-1"},
				{ID: "fb-2", Status: "open", ClaimedEpisode: "ep-1"},
				{ID: "fb-unassigned", Status: "open"},
			},
		})
		if err != nil {
			t.Fatalf("EvaluateUINotesResolution merged: %v", err)
		}
		if len(resMerged.ResolveIDs) != 1 || resMerged.ResolveIDs[0] != "fb-1" {
			t.Fatalf("expected only fb-1 resolved, got %+v", resMerged)
		}
		resUnmerged, err := EvaluateUINotesResolution(ctx, bin, UINotesResolutionInput{
			EpisodeID:    "ep-1",
			PRMerged:     false,
			GivenNoteIDs: []string{"fb-1"},
			ClaimText:    "UI-Notes-Addressed: fb-1",
			Notes:        []UINoteCandidate{{ID: "fb-1", Status: "open", ClaimedEpisode: "ep-1"}},
		})
		if err != nil {
			t.Fatalf("EvaluateUINotesResolution unmerged: %v", err)
		}
		if len(resUnmerged.ResolveIDs) != 0 || len(resUnmerged.ReleaseClaimIDs) != 1 {
			t.Fatalf("unmerged PR must resolve 0 notes and release claim, got %+v", resUnmerged)
		}
	})
}
