package daemon

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"net/http"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/sunholo-data/ailang-world/host/approval"
	"github.com/sunholo-data/ailang-world/host/schedule"
	"github.com/sunholo-data/ailang-world/host/store"
	"github.com/sunholo-data/ailang-world/host/worktree"
)

func seedFinishedEpisodeSession(t *testing.T, a approvalRig, credHex, episodeID string, createdAt, expiresAt int64) {
	t.Helper()
	wr, err := store.OpenCredentials(a.d.credentialsPath)
	if err != nil {
		t.Fatalf("OpenCredentials: %v", err)
	}
	defer func() { _ = wr.Close() }()
	if err := wr.MintSession(boundedTestContext(t), store.SessionRow{
		CredentialID: credHex,
		EpisodeID:    episodeID,
		GrantsJSON:   `[{"effect":"Workspace.Read","scope":"worktree","budget":10}]`,
		CreatedAt:    createdAt,
		ExpiresAt:    expiresAt,
	}); err != nil {
		t.Fatalf("MintSession(%s): %v", episodeID, err)
	}
}

func initTestGitRepoForDelivery(t *testing.T) string {
	t.Helper()
	ctx := boundedTestContext(t)
	repoDir := filepath.Join(t.TempDir(), "repo")
	if err := os.MkdirAll(repoDir, 0o755); err != nil {
		t.Fatal(err)
	}
	if _, err := worktree.Output(ctx, "git", []string{"init", "-b", "main", repoDir}); err != nil {
		t.Fatalf("git init: %v", err)
	}
	if err := os.WriteFile(filepath.Join(repoDir, "README.md"), []byte("# mission repo\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := worktree.Output(ctx, "git", []string{"-C", repoDir, "add", "README.md"}); err != nil {
		t.Fatalf("git add: %v", err)
	}
	if _, err := worktree.Output(ctx, "git", []string{
		"-C", repoDir,
		"-c", "user.name=Test",
		"-c", "user.email=test@invalid",
		"commit", "-m", "initial commit",
	}); err != nil {
		t.Fatalf("git commit: %v", err)
	}
	return repoDir
}

func TestChainedMissionBranchContinuesOvernightAndPassesBranchFlag(t *testing.T) {
	a, presetsDir, _ := setupEpisodeLaunchRig(t)
	ctx := boundedTestContext(t)
	repoDir := initTestGitRepoForDelivery(t)

	// Point demo-preset at our real temporary git repo.
	presetBytes, err := json.Marshal(map[string]any{
		"name": "demo-preset",
		"repo": repoDir,
		"base": "main",
	})
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(presetsDir, "demo-preset.json"), presetBytes, 0o600); err != nil {
		t.Fatal(err)
	}
	sum := sha256.Sum256(presetBytes)
	presetSHA := hex.EncodeToString(sum[:])

	wsRoot := filepath.Join(t.TempDir(), "workspaces")
	if err := os.MkdirAll(wsRoot, 0o755); err != nil {
		t.Fatal(err)
	}
	a.d.cfg.WorkspaceRoot = wsRoot
	a.d.workspace.root = wsRoot

	base := time.Unix(a.d.approveNow(), 0).UTC()
	seedStandingAllowance(t, a, "demo-preset", presetSHA, 10, base.Unix()+86400*7)

	var launched []episodeLaunchExec
	a.d.episodeLauncher = func(req episodeLaunchExec) error {
		launched = append(launched, req)
		return nil
	}

	spec := approval.ScheduleSpec{
		Schema:             approval.ScheduleSchema,
		ID:                 "chained-mission",
		Name:               "Chained Mission",
		Preset:             "demo-preset",
		PresetSHA256:       presetSHA,
		Task:               "Advance the mission backlog",
		TriggerKind:        approval.TriggerInterval,
		EverySeconds:       600,
		AllowAutonomous:    true,
		PauseUntilFinished: true,
		BranchMode:         approval.BranchModeContinue,
		DeliveryMode:       approval.DeliveryModeWorktreeOnly,
		Quotas: approval.QuotaPolicy{
			Daily: approval.QuotaWindow{MaxRuns: 10},
		},
	}
	if _, err := a.d.schedules.Upsert(spec, base); err != nil {
		t.Fatalf("Upsert: %v", err)
	}

	// Simulate iteration 1 running in a real linked worktree with a dirty change.
	ep1 := "sched-20261209t090000z-aaaa1111"
	wt1 := filepath.Join(wsRoot, ep1)
	if err := worktree.Add(ctx, "git", repoDir, wt1, "world/"+ep1, "main"); err != nil {
		t.Fatalf("worktree.Add: %v", err)
	}
	if err := os.WriteFile(filepath.Join(wt1, "item1.txt"), []byte("completed item 1\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := a.d.schedules.RecordStart("chained-mission", ep1, base); err != nil {
		t.Fatal(err)
	}
	// Mark ep1's session as expired so runSchedulerTick reconciles it as OutcomeOK.
	seedFinishedEpisodeSession(t, a, strings.Repeat("a", 64), ep1, base.Unix(), base.Add(time.Minute).Unix())

	// Tick at base+15m (past interval): reconciles ep1 -> commits + advances world/mission/chained-mission
	// -> does NOT set awaiting_review_episode -> immediately launches iteration 2 with --branch!
	tickAt := base.Add(15 * time.Minute)
	a.d.runSchedulerTick(ctx, tickAt)

	rec, ok := a.d.schedules.Get("chained-mission")
	if !ok {
		t.Fatalf("schedule missing")
	}
	if rec.AwaitingReviewEpisode != "" {
		t.Fatalf("chained branch must not set awaiting_review_episode, got %q", rec.AwaitingReviewEpisode)
	}
	if rec.LastDeliveryStatus != "chained" {
		t.Fatalf("LastDeliveryStatus = %q, want chained", rec.LastDeliveryStatus)
	}
	if len(rec.LastMissionCommit) != 40 {
		t.Fatalf("LastMissionCommit = %q, want 40-char SHA", rec.LastMissionCommit)
	}

	// Verify the commit in repoDir carries the World-Provenance trailer and mission branch points to it.
	branchRef, err := worktree.Output(ctx, "git", []string{"-C", repoDir, "rev-parse", "refs/heads/world/mission/chained-mission"})
	if err != nil {
		t.Fatalf("mission branch missing: %v", err)
	}
	if strings.TrimSpace(branchRef) != rec.LastMissionCommit {
		t.Fatalf("mission branch SHA = %q, want %q", strings.TrimSpace(branchRef), rec.LastMissionCommit)
	}
	commitBody, err := worktree.Output(ctx, "git", []string{"-C", repoDir, "log", "-1", "--format=%B", rec.LastMissionCommit})
	if err != nil {
		t.Fatalf("git log: %v", err)
	}
	if !strings.Contains(commitBody, "World-Provenance: schedule=chained-mission episode="+ep1) {
		t.Fatalf("commit message missing World-Provenance trailer: %q", commitBody)
	}

	// Verify iteration 2 was spawned with --branch world/mission/chained-mission.
	if len(launched) != 1 {
		t.Fatalf("launched count = %d, want 1", len(launched))
	}
	branchIdx := slices.Index(launched[0].Args, "--branch")
	if branchIdx < 0 || branchIdx+1 >= len(launched[0].Args) || launched[0].Args[branchIdx+1] != "world/mission/chained-mission" {
		t.Fatalf("expected --branch world/mission/chained-mission in launch args, got %v", launched[0].Args)
	}

	// Verify GET /surface/schedules.json exposes the delivery fields.
	respRec := getSurfaceSchedules(a)
	if respRec.Code != http.StatusOK {
		t.Fatalf("GET status = %d, want 200", respRec.Code)
	}
	var resp surfaceSchedulesResponse
	if err := json.Unmarshal(respRec.Body.Bytes(), &resp); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	if len(resp.Schedules) != 1 {
		t.Fatalf("schedules len = %d, want 1", len(resp.Schedules))
	}
	item := resp.Schedules[0]
	if item.LastMissionCommit != rec.LastMissionCommit || item.LastDeliveryStatus != "chained" {
		t.Fatalf("surface schedule missing delivery fields: %+v", item)
	}
}

func TestDeliveryAutoDraftPRRecordsPRAndContinues(t *testing.T) {
	a, _, presetSHA := setupEpisodeLaunchRig(t)
	ctx := boundedTestContext(t)
	base := time.Unix(a.d.approveNow(), 0).UTC()
	seedStandingAllowance(t, a, "demo-preset", presetSHA, 10, base.Unix()+86400*7)

	var launched []episodeLaunchExec
	a.d.episodeLauncher = func(req episodeLaunchExec) error {
		launched = append(launched, req)
		return nil
	}

	commitSHA := strings.Repeat("b", 40)
	a.d.schedulerDeliveryRunner = func(_ context.Context, rec schedule.ScheduleRecord, episodeID string, _ time.Time) (schedulerDeliveryResult, error) {
		return schedulerDeliveryResult{
			CommitSHA: commitSHA,
			Status:    "draft_pr",
			PRNumber:  99,
			PRURL:     "https://github.com/sunholo-data/ailang-world/pull/99",
			Note:      "draft PR #99 updated on world/mission/" + rec.Spec.ID,
		}, nil
	}

	spec := approval.ScheduleSpec{
		Schema:             approval.ScheduleSchema,
		ID:                 "draft-pr-loop",
		Name:               "Draft PR Loop",
		Preset:             "demo-preset",
		PresetSHA256:       presetSHA,
		Task:               "Work next doc item",
		TriggerKind:        approval.TriggerInterval,
		EverySeconds:       600,
		AllowAutonomous:    true,
		PauseUntilFinished: true,
		BranchMode:         approval.BranchModeContinue,
		DeliveryMode:       approval.DeliveryModeAutoDraftPR,
		Quotas:             approval.QuotaPolicy{Daily: approval.QuotaWindow{MaxRuns: 10}},
	}
	if _, err := a.d.schedules.Upsert(spec, base); err != nil {
		t.Fatal(err)
	}
	ep1 := "sched-20261209t090000z-bbbb2222"
	if err := a.d.schedules.RecordStart("draft-pr-loop", ep1, base); err != nil {
		t.Fatal(err)
	}
	seedFinishedEpisodeSession(t, a, strings.Repeat("b", 64), ep1, base.Unix(), base.Add(time.Minute).Unix())

	a.d.runSchedulerTick(ctx, base.Add(15*time.Minute))

	rec, _ := a.d.schedules.Get("draft-pr-loop")
	if rec.LastDeliveryStatus != "draft_pr" || rec.LastPRNumber != 99 || rec.LastPRURL != "https://github.com/sunholo-data/ailang-world/pull/99" || rec.LastMissionCommit != commitSHA {
		t.Fatalf("unexpected delivery state: %+v", rec)
	}
	if rec.AwaitingReviewEpisode != "" {
		t.Fatalf("draft_pr with branch_mode=continue should not block loop, got awaiting=%q", rec.AwaitingReviewEpisode)
	}
	if len(launched) != 1 {
		t.Fatalf("expected next iteration to launch, got %d launches", len(launched))
	}

	respRec := getSurfaceSchedules(a)
	var resp surfaceSchedulesResponse
	if err := json.Unmarshal(respRec.Body.Bytes(), &resp); err != nil {
		t.Fatal(err)
	}
	item := resp.Schedules[0]
	if item.LastPRNumber != 99 || item.LastPRURL != "https://github.com/sunholo-data/ailang-world/pull/99" || item.LastDeliveryStatus != "draft_pr" {
		t.Fatalf("surface schedule PR fields mismatch: %+v", item)
	}
}

func TestDeliveryAutoMergeOnGreenCISucceedsAndDowngrades(t *testing.T) {
	t.Run("merged-when-guardrails-pass", func(t *testing.T) {
		a, _, presetSHA := setupEpisodeLaunchRig(t)
		ctx := boundedTestContext(t)
		base := time.Unix(a.d.approveNow(), 0).UTC()
		seedStandingAllowance(t, a, "demo-preset", presetSHA, 10, base.Unix()+86400*7)
		a.d.episodeLauncher = func(req episodeLaunchExec) error { return nil }

		commitSHA := strings.Repeat("c", 40)
		a.d.schedulerDeliveryRunner = func(_ context.Context, rec schedule.ScheduleRecord, _ string, _ time.Time) (schedulerDeliveryResult, error) {
			g := rec.Spec.DeliveryGuardrails
			g.RequireGreenCI = true
			ok, reason := approval.EvaluateDeliveryGuardrails(g, []string{"docs/readme.md"}, 25, true)
			if !ok || !rec.Spec.AllowAutonomous {
				return schedulerDeliveryResult{
					CommitSHA:   commitSHA,
					Status:      "downgraded_to_draft",
					PRNumber:    101,
					PRURL:       "https://github.com/sunholo-data/ailang-world/pull/101",
					Note:        reason,
					NeedsReview: true,
				}, nil
			}
			return schedulerDeliveryResult{
				CommitSHA: commitSHA,
				Status:    "merged",
				PRNumber:  101,
				PRURL:     "https://github.com/sunholo-data/ailang-world/pull/101",
				Note:      "squash-merged PR #101 on green CI",
			}, nil
		}

		spec := approval.ScheduleSpec{
			Schema:             approval.ScheduleSchema,
			ID:                 "auto-merge-ok",
			Name:               "Auto Merge Docs",
			Preset:             "demo-preset",
			PresetSHA256:       presetSHA,
			Task:               "Update docs",
			TriggerKind:        approval.TriggerInterval,
			EverySeconds:       600,
			AllowAutonomous:    true,
			PauseUntilFinished: true,
			DeliveryMode:       approval.DeliveryModeAutoMergeOnGreen,
			DeliveryGuardrails: approval.DeliveryGuardrails{
				AllowedPaths:    []string{"docs/**"},
				MaxFiles:        5,
				MaxChangedLines: 200,
				RequireGreenCI:  true,
			},
			Quotas: approval.QuotaPolicy{Daily: approval.QuotaWindow{MaxRuns: 10}},
		}
		if _, err := a.d.schedules.Upsert(spec, base); err != nil {
			t.Fatal(err)
		}
		ep1 := "sched-20261209t090000z-cccc3333"
		_ = a.d.schedules.RecordStart("auto-merge-ok", ep1, base)
		seedFinishedEpisodeSession(t, a, strings.Repeat("c", 64), ep1, base.Unix(), base.Add(time.Minute).Unix())

		a.d.runSchedulerTick(ctx, base.Add(2*time.Minute))

		rec, _ := a.d.schedules.Get("auto-merge-ok")
		if rec.LastDeliveryStatus != "merged" || rec.LastPRNumber != 101 {
			t.Fatalf("expected merged PR #101, got %+v", rec)
		}
		if rec.AwaitingReviewEpisode != "" {
			t.Fatalf("merged episode must not set awaiting_review_episode, got %q", rec.AwaitingReviewEpisode)
		}
	})

	t.Run("downgraded-to-draft-surfaces-in-needs-you", func(t *testing.T) {
		a, _, presetSHA := setupEpisodeLaunchRig(t)
		ctx := boundedTestContext(t)
		base := time.Unix(a.d.approveNow(), 0).UTC()
		seedStandingAllowance(t, a, "demo-preset", presetSHA, 10, base.Unix()+86400*7)

		var launched []episodeLaunchExec
		a.d.episodeLauncher = func(req episodeLaunchExec) error {
			launched = append(launched, req)
			return nil
		}

		commitSHA := strings.Repeat("d", 40)
		a.d.schedulerDeliveryRunner = func(_ context.Context, rec schedule.ScheduleRecord, _ string, _ time.Time) (schedulerDeliveryResult, error) {
			g := rec.Spec.DeliveryGuardrails
			g.RequireGreenCI = true
			// Violates allowed_paths (touches host/daemon/daemon.go).
			ok, reason := approval.EvaluateDeliveryGuardrails(g, []string{"host/daemon/daemon.go"}, 15, true)
			if !ok {
				return schedulerDeliveryResult{
					CommitSHA:   commitSHA,
					Status:      "downgraded_to_draft",
					PRNumber:    102,
					PRURL:       "https://github.com/sunholo-data/ailang-world/pull/102",
					Note:        reason,
					NeedsReview: true,
				}, nil
			}
			return schedulerDeliveryResult{CommitSHA: commitSHA, Status: "merged", PRNumber: 102}, nil
		}

		spec := approval.ScheduleSpec{
			Schema:             approval.ScheduleSchema,
			ID:                 "auto-merge-guardrail-fail",
			Name:               "Auto Merge Guarded",
			Preset:             "demo-preset",
			PresetSHA256:       presetSHA,
			Task:               "Update docs only",
			TriggerKind:        approval.TriggerInterval,
			EverySeconds:       600,
			AllowAutonomous:    true,
			PauseUntilFinished: true,
			BranchMode:         approval.BranchModeContinue,
			DeliveryMode:       approval.DeliveryModeAutoMergeOnGreen,
			DeliveryGuardrails: approval.DeliveryGuardrails{
				AllowedPaths:    []string{"docs/**"},
				MaxFiles:        5,
				MaxChangedLines: 200,
				RequireGreenCI:  true,
			},
			Quotas: approval.QuotaPolicy{Daily: approval.QuotaWindow{MaxRuns: 10}},
		}
		if _, err := a.d.schedules.Upsert(spec, base); err != nil {
			t.Fatal(err)
		}
		ep1 := "sched-20261209t090000z-dddd4444"
		_ = a.d.schedules.RecordStart("auto-merge-guardrail-fail", ep1, base)
		seedFinishedEpisodeSession(t, a, strings.Repeat("d", 64), ep1, base.Unix(), base.Add(time.Minute).Unix())

		// Even past the interval, downgrade MUST set AwaitingReviewEpisode and block next launch!
		a.d.runSchedulerTick(ctx, base.Add(15*time.Minute))

		rec, _ := a.d.schedules.Get("auto-merge-guardrail-fail")
		if rec.LastDeliveryStatus != "downgraded_to_draft" || rec.LastPRNumber != 102 {
			t.Fatalf("expected downgraded_to_draft PR #102, got %+v", rec)
		}
		if !strings.Contains(rec.LastDeliveryNote, "outside allowed_paths") {
			t.Fatalf("expected guardrail reason in LastDeliveryNote, got %q", rec.LastDeliveryNote)
		}
		if rec.AwaitingReviewEpisode != ep1 {
			t.Fatalf("downgraded_to_draft must set AwaitingReviewEpisode=%q, got %q", ep1, rec.AwaitingReviewEpisode)
		}
		if len(launched) != 0 {
			t.Fatalf("downgraded schedule must not launch next iteration, got %d launches", len(launched))
		}
	})
}

func TestDeliveryHelpers(t *testing.T) {
	if got := parsePRNumberFromURL("https://github.com/sunholo-data/ailang-world/pull/925\n"); got != 925 {
		t.Fatalf("parsePRNumberFromURL = %d, want 925", got)
	}
	if got := parsePRNumberFromURL("not-a-pr-url"); got != 0 {
		t.Fatalf("parsePRNumberFromURL invalid = %d, want 0", got)
	}

	files, lines, err := parseNumstat("10\t2\tdocs/a.md\n5\t0\tdesign_docs/b.md\n-\t-\tassets/logo.png\n")
	if err != nil {
		t.Fatal(err)
	}
	if len(files) != 3 || lines != 17 {
		t.Fatalf("parseNumstat = (%v, %d), want 3 files and 17 lines", files, lines)
	}

	spec := approval.ScheduleSpec{ID: "nightly"}
	if got := missionBranchForSpec(spec); got != "world/mission/nightly" {
		t.Fatalf("default missionBranch = %q, want world/mission/nightly", got)
	}
	spec.MissionBranch = "feat/custom-mission"
	if got := missionBranchForSpec(spec); got != "feat/custom-mission" {
		t.Fatalf("explicit missionBranch = %q, want feat/custom-mission", got)
	}
}
