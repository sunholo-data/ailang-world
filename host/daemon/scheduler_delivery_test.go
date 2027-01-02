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
	if err := wr.MintSessionWithStart(boundedTestContext(t), store.SessionRow{
		CredentialID: credHex,
		EpisodeID:    episodeID,
		GrantsJSON:   `[{"effect":"Workspace.Read","scope":"worktree","budget":10}]`,
		CreatedAt:    createdAt,
		ExpiresAt:    expiresAt,
	}, successfulScheduleStart(episodeID)); err != nil {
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
		if rec.LastOutcome != schedule.OutcomeOK || rec.ActiveEpisode != "" {
			t.Fatalf("delivery received stale schedule: %+v", rec)
		}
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

type fakeGHConfig struct {
	prURL          string
	checksJSON     string
	checksErr      string
	prStateJSON    string
	prStateErr     string
	prFilesJSON    string
	prFilesErr     string
	prReadyErr     string
	autoMergeErr   string
	directMergeErr string
}

// installFakeGH puts a fake `gh` executable on PATH for the duration of the test
// and returns the path to its invocation log file.
func installFakeGH(t *testing.T, cfg fakeGHConfig) string {
	t.Helper()
	binDir := t.TempDir()
	logPath := filepath.Join(binDir, "gh.log")
	checksFile := filepath.Join(binDir, "checks.json")
	if err := os.WriteFile(checksFile, []byte(cfg.checksJSON), 0o600); err != nil {
		t.Fatal(err)
	}
	stateFile := filepath.Join(binDir, "state.json")
	if err := os.WriteFile(stateFile, []byte(cfg.prStateJSON), 0o600); err != nil {
		t.Fatal(err)
	}
	filesFile := filepath.Join(binDir, "files.json")
	if err := os.WriteFile(filesFile, []byte(cfg.prFilesJSON), 0o600); err != nil {
		t.Fatal(err)
	}
	if cfg.prURL == "" {
		cfg.prURL = "https://github.com/sunholo-data/ailang-world/pull/42"
	}

	var b strings.Builder
	b.WriteString("#!/bin/sh\n")
	b.WriteString("set -eu\n")
	b.WriteString("printf '%s\\n' \"$*\" >> " + strconvQuoteSH(logPath) + "\n")
	b.WriteString("case \"$*\" in\n")
	b.WriteString("  \"pr list \"*)\n")
	b.WriteString("    printf '[]\\n'\n")
	b.WriteString("    exit 0\n")
	b.WriteString("    ;;\n")
	b.WriteString("  \"pr create \"*)\n")
	b.WriteString("    printf '%s\\n' " + strconvQuoteSH(cfg.prURL) + "\n")
	b.WriteString("    exit 0\n")
	b.WriteString("    ;;\n")
	b.WriteString("  \"pr view \"*\"--json state\"*)\n")
	if cfg.prStateErr != "" {
		b.WriteString("    printf '%s\\n' " + strconvQuoteSH(cfg.prStateErr) + " >&2\n")
		b.WriteString("    exit 1\n")
	} else if cfg.prStateJSON != "" {
		b.WriteString("    cat " + strconvQuoteSH(stateFile) + "\n")
		b.WriteString("    exit 0\n")
	} else if cfg.checksErr != "" {
		b.WriteString("    printf '%s\\n' " + strconvQuoteSH(cfg.checksErr) + " >&2\n")
		b.WriteString("    exit 1\n")
	} else {
		b.WriteString("    cat " + strconvQuoteSH(checksFile) + "\n")
		b.WriteString("    exit 0\n")
	}
	b.WriteString("    ;;\n")
	b.WriteString("  \"pr view \"*\"--json isDraft,files,changedFiles,additions,deletions\"*)\n")
	if cfg.prFilesErr != "" {
		b.WriteString("    printf '%s\\n' " + strconvQuoteSH(cfg.prFilesErr) + " >&2\n")
		b.WriteString("    exit 1\n")
	} else {
		b.WriteString("    cat " + strconvQuoteSH(filesFile) + "\n")
		b.WriteString("    exit 0\n")
	}
	b.WriteString("    ;;\n")
	b.WriteString("  \"pr view \"*)\n")
	if cfg.checksErr != "" {
		b.WriteString("    printf '%s\\n' " + strconvQuoteSH(cfg.checksErr) + " >&2\n")
		b.WriteString("    exit 1\n")
	} else {
		b.WriteString("    cat " + strconvQuoteSH(checksFile) + "\n")
		b.WriteString("    exit 0\n")
	}
	b.WriteString("    ;;\n")
	b.WriteString("  \"pr merge \"*\"--auto\"*)\n")
	if cfg.autoMergeErr != "" {
		b.WriteString("    printf '%s\\n' " + strconvQuoteSH(cfg.autoMergeErr) + " >&2\n")
		b.WriteString("    exit 1\n")
	} else {
		b.WriteString("    exit 0\n")
	}
	b.WriteString("    ;;\n")
	b.WriteString("  \"pr merge \"*)\n")
	if cfg.directMergeErr != "" {
		b.WriteString("    printf '%s\\n' " + strconvQuoteSH(cfg.directMergeErr) + " >&2\n")
		b.WriteString("    exit 1\n")
	} else {
		b.WriteString("    exit 0\n")
	}
	b.WriteString("    ;;\n")
	b.WriteString("  \"pr ready --undo \"*)\n")
	b.WriteString("    exit 0\n")
	b.WriteString("    ;;\n")
	b.WriteString("  \"pr ready \"*)\n")
	if cfg.prReadyErr != "" {
		b.WriteString("    printf '%s\\n' " + strconvQuoteSH(cfg.prReadyErr) + " >&2\n")
		b.WriteString("    exit 1\n")
	} else {
		b.WriteString("    exit 0\n")
	}
	b.WriteString("    ;;\n")
	b.WriteString("  *)\n")
	b.WriteString("    printf 'unexpected gh args: %s\\n' \"$*\" >&2\n")
	b.WriteString("    exit 2\n")
	b.WriteString("    ;;\n")
	b.WriteString("esac\n")

	ghPath := filepath.Join(binDir, "gh")
	if err := os.WriteFile(ghPath, []byte(b.String()), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", binDir+string(os.PathListSeparator)+os.Getenv("PATH"))
	return logPath
}

func strconvQuoteSH(s string) string {
	return "'" + strings.ReplaceAll(s, "'", "'\"'\"'") + "'"
}

func readFakeGHLog(t *testing.T, logPath string) []string {
	t.Helper()
	raw, err := os.ReadFile(logPath)
	if err != nil {
		if os.IsNotExist(err) {
			return nil
		}
		t.Fatal(err)
	}
	trimmed := strings.TrimSpace(string(raw))
	if trimmed == "" {
		return nil
	}
	return strings.Split(trimmed, "\n")
}

func initTestGitRepoWithOriginForDelivery(t *testing.T) string {
	t.Helper()
	ctx := boundedTestContext(t)
	tmp := t.TempDir()
	bareDir := filepath.Join(tmp, "origin.git")
	if _, err := worktree.Output(ctx, "git", []string{"init", "--bare", "-b", "main", bareDir}); err != nil {
		t.Fatalf("git init --bare: %v", err)
	}
	repoDir := filepath.Join(tmp, "repo")
	if err := os.MkdirAll(repoDir, 0o755); err != nil {
		t.Fatal(err)
	}
	if _, err := worktree.Output(ctx, "git", []string{"init", "-b", "main", repoDir}); err != nil {
		t.Fatalf("git init: %v", err)
	}
	if _, err := worktree.Output(ctx, "git", []string{"-C", repoDir, "remote", "add", "origin", bareDir}); err != nil {
		t.Fatalf("git remote add origin: %v", err)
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
	if _, err := worktree.Output(ctx, "git", []string{"-C", repoDir, "push", "-u", "origin", "main"}); err != nil {
		t.Fatalf("git push origin main: %v", err)
	}
	return repoDir
}

func TestClassifyPRChecks(t *testing.T) {
	ctx := boundedTestContext(t)
	wtDir := t.TempDir()

	cases := []struct {
		name       string
		prNum      int
		checksJSON string
		checksErr  string
		want       string
	}{
		{
			name:       "empty-rollup-brand-new-pr-is-pending",
			prNum:      42,
			checksJSON: `{"statusCheckRollup":[]}`,
			want:       "pending",
		},
		{
			name:      "no-checks-reported-error-is-pending",
			prNum:     42,
			checksErr: "no checks reported on the branch",
			want:      "pending",
		},
		{
			name:  "invalid-pr-num-is-pending",
			prNum: 0,
			want:  "pending",
		},
		{
			name:       "checkrun-in-progress-is-pending",
			prNum:      42,
			checksJSON: `{"statusCheckRollup":[{"status":"COMPLETED","conclusion":"SUCCESS"},{"status":"IN_PROGRESS","conclusion":""}]}`,
			want:       "pending",
		},
		{
			name:       "checkrun-queued-is-pending",
			prNum:      42,
			checksJSON: `{"statusCheckRollup":[{"status":"QUEUED","conclusion":""}]}`,
			want:       "pending",
		},
		{
			name:       "status-context-pending-is-pending",
			prNum:      42,
			checksJSON: `{"statusCheckRollup":[{"state":"PENDING"}]}`,
			want:       "pending",
		},
		{
			name:       "checkrun-failure-is-failed",
			prNum:      42,
			checksJSON: `{"statusCheckRollup":[{"status":"COMPLETED","conclusion":"SUCCESS"},{"status":"COMPLETED","conclusion":"FAILURE"}]}`,
			want:       "failed",
		},
		{
			name:       "checkrun-cancelled-overrides-pending",
			prNum:      42,
			checksJSON: `{"statusCheckRollup":[{"status":"IN_PROGRESS","conclusion":""},{"status":"COMPLETED","conclusion":"CANCELLED"}]}`,
			want:       "failed",
		},
		{
			name:       "checkrun-timed-out-is-failed",
			prNum:      42,
			checksJSON: `{"statusCheckRollup":[{"status":"COMPLETED","conclusion":"TIMED_OUT"}]}`,
			want:       "failed",
		},
		{
			name:       "status-context-failure-is-failed",
			prNum:      42,
			checksJSON: `{"statusCheckRollup":[{"state":"FAILURE"}]}`,
			want:       "failed",
		},
		{
			name:       "all-passing-skipped-neutral-is-green",
			prNum:      42,
			checksJSON: `{"statusCheckRollup":[{"status":"COMPLETED","conclusion":"SUCCESS"},{"status":"COMPLETED","conclusion":"SKIPPED"},{"status":"COMPLETED","conclusion":"NEUTRAL"},{"state":"SUCCESS"}]}`,
			want:       "green",
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			installFakeGH(t, fakeGHConfig{
				checksJSON: tc.checksJSON,
				checksErr:  tc.checksErr,
			})
			got := classifyPRChecks(ctx, wtDir, tc.prNum)
			if got != tc.want {
				t.Fatalf("classifyPRChecks() = %q, want %q", got, tc.want)
			}
		})
	}
}

func TestDefaultSchedulerDeliveryAutoMergeOnGreenCI(t *testing.T) {
	setupDeliveryCase := func(t *testing.T, relFilePath string, ghCfg fakeGHConfig) (approvalRig, string, string, string) {
		t.Helper()
		a, presetsDir, _ := setupEpisodeLaunchRig(t)
		ctx := boundedTestContext(t)
		repoDir := initTestGitRepoWithOriginForDelivery(t)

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
		a.d.episodeLauncher = func(req episodeLaunchExec) error { return nil }

		spec := approval.ScheduleSpec{
			Schema:             approval.ScheduleSchema,
			ID:                 "auto-merge-ci",
			Name:               "Auto Merge CI",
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
			t.Fatalf("Upsert: %v", err)
		}

		ep1 := "sched-20261209t090000z-eeee5555"
		wt1 := filepath.Join(wsRoot, ep1)
		if err := worktree.Add(ctx, "git", repoDir, wt1, "world/"+ep1, "main"); err != nil {
			t.Fatalf("worktree.Add: %v", err)
		}
		fullPath := filepath.Join(wt1, relFilePath)
		if err := os.MkdirAll(filepath.Dir(fullPath), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(fullPath, []byte("updated content\n"), 0o644); err != nil {
			t.Fatal(err)
		}
		if err := a.d.schedules.RecordStart("auto-merge-ci", ep1, base); err != nil {
			t.Fatal(err)
		}
		seedFinishedEpisodeSession(t, a, strings.Repeat("e", 64), ep1, base.Unix(), base.Add(time.Minute).Unix())

		logPath := installFakeGH(t, ghCfg)
		return a, ep1, logPath, presetSHA
	}

	t.Run("static-guardrail-fail-downgrades-to-draft", func(t *testing.T) {
		a, ep1, logPath, _ := setupDeliveryCase(t, "host/secret.go", fakeGHConfig{
			prURL:      "https://github.com/sunholo-data/ailang-world/pull/501",
			checksJSON: `{"statusCheckRollup":[{"status":"COMPLETED","conclusion":"SUCCESS"}]}`,
		})
		ctx := boundedTestContext(t)
		base := time.Unix(a.d.approveNow(), 0).UTC()

		a.d.runSchedulerTick(ctx, base.Add(2*time.Minute))

		rec, _ := a.d.schedules.Get("auto-merge-ci")
		if rec.LastDeliveryStatus != "downgraded_to_draft" || rec.LastPRNumber != 501 {
			t.Fatalf("got status=%q pr=%d, want downgraded_to_draft pr=501", rec.LastDeliveryStatus, rec.LastPRNumber)
		}
		if !strings.Contains(rec.LastDeliveryNote, "outside allowed_paths") {
			t.Fatalf("expected allowed_paths reason, got %q", rec.LastDeliveryNote)
		}
		if rec.AwaitingReviewEpisode != ep1 {
			t.Fatalf("AwaitingReviewEpisode = %q, want %q", rec.AwaitingReviewEpisode, ep1)
		}
		cmds := readFakeGHLog(t, logPath)
		if !slices.Contains(cmds, "pr ready --undo 501") {
			t.Fatalf("expected pr ready --undo 501, got %v", cmds)
		}
		for _, c := range cmds {
			if strings.HasPrefix(c, "pr merge ") || strings.HasPrefix(c, "pr view ") {
				t.Fatalf("static guardrail failure must not call %q (all cmds: %v)", c, cmds)
			}
		}
	})

	t.Run("ci-pending-auto-merge-armed", func(t *testing.T) {
		a, _, logPath, _ := setupDeliveryCase(t, "docs/guide.md", fakeGHConfig{
			prURL:      "https://github.com/sunholo-data/ailang-world/pull/502",
			checksJSON: `{"statusCheckRollup":[]}`,
		})
		ctx := boundedTestContext(t)
		base := time.Unix(a.d.approveNow(), 0).UTC()

		a.d.runSchedulerTick(ctx, base.Add(2*time.Minute))

		rec, _ := a.d.schedules.Get("auto-merge-ci")
		if rec.LastDeliveryStatus != "auto_merge_armed" || rec.LastPRNumber != 502 {
			t.Fatalf("got status=%q pr=%d note=%q, want auto_merge_armed pr=502", rec.LastDeliveryStatus, rec.LastPRNumber, rec.LastDeliveryNote)
		}
		if rec.AwaitingReviewEpisode != "" {
			t.Fatalf("auto_merge_armed must not set AwaitingReviewEpisode, got %q", rec.AwaitingReviewEpisode)
		}
		cmds := readFakeGHLog(t, logPath)
		if !slices.Contains(cmds, "pr merge 502 --auto --squash --delete-branch") {
			t.Fatalf("expected pr merge --auto, got %v", cmds)
		}
		if slices.Contains(cmds, "pr ready --undo 502") {
			t.Fatalf("auto_merge_armed must not downgrade to draft, got %v", cmds)
		}
	})

	t.Run("ci-pending-auto-merge-unavailable-leaves-open-awaiting-ci", func(t *testing.T) {
		a, ep1, logPath, _ := setupDeliveryCase(t, "docs/guide.md", fakeGHConfig{
			prURL:        "https://github.com/sunholo-data/ailang-world/pull/503",
			checksJSON:   `{"statusCheckRollup":[{"status":"IN_PROGRESS","conclusion":""}]}`,
			autoMergeErr: "Pull request Auto merge is not allowed for this repository",
		})
		ctx := boundedTestContext(t)
		base := time.Unix(a.d.approveNow(), 0).UTC()

		a.d.runSchedulerTick(ctx, base.Add(2*time.Minute))

		rec, _ := a.d.schedules.Get("auto-merge-ci")
		if rec.LastDeliveryStatus != "awaiting_ci" || rec.LastPRNumber != 503 {
			t.Fatalf("got status=%q pr=%d note=%q, want awaiting_ci pr=503", rec.LastDeliveryStatus, rec.LastPRNumber, rec.LastDeliveryNote)
		}
		if !strings.Contains(rec.LastDeliveryNote, "gh pr merge --auto unavailable") {
			t.Fatalf("expected unavailable note, got %q", rec.LastDeliveryNote)
		}
		if rec.AwaitingReviewEpisode != ep1 {
			t.Fatalf("awaiting_ci must set AwaitingReviewEpisode=%q, got %q", ep1, rec.AwaitingReviewEpisode)
		}
		cmds := readFakeGHLog(t, logPath)
		if !slices.Contains(cmds, "pr merge 503 --auto --squash --delete-branch") {
			t.Fatalf("expected pr merge --auto attempt, got %v", cmds)
		}
		if slices.Contains(cmds, "pr ready --undo 503") {
			t.Fatalf("awaiting_ci must leave PR open (not downgrade to draft), got %v", cmds)
		}
	})

	t.Run("ci-failed-downgrades-to-draft", func(t *testing.T) {
		a, ep1, logPath, _ := setupDeliveryCase(t, "docs/guide.md", fakeGHConfig{
			prURL:      "https://github.com/sunholo-data/ailang-world/pull/504",
			checksJSON: `{"statusCheckRollup":[{"status":"COMPLETED","conclusion":"FAILURE"}]}`,
		})
		ctx := boundedTestContext(t)
		base := time.Unix(a.d.approveNow(), 0).UTC()

		a.d.runSchedulerTick(ctx, base.Add(2*time.Minute))

		rec, _ := a.d.schedules.Get("auto-merge-ci")
		if rec.LastDeliveryStatus != "downgraded_to_draft" || rec.LastPRNumber != 504 {
			t.Fatalf("got status=%q pr=%d, want downgraded_to_draft pr=504", rec.LastDeliveryStatus, rec.LastPRNumber)
		}
		if rec.LastDeliveryNote != "CI checks failed (require_green_ci)" {
			t.Fatalf("LastDeliveryNote = %q, want CI checks failed (require_green_ci)", rec.LastDeliveryNote)
		}
		if rec.AwaitingReviewEpisode != ep1 {
			t.Fatalf("AwaitingReviewEpisode = %q, want %q", rec.AwaitingReviewEpisode, ep1)
		}
		cmds := readFakeGHLog(t, logPath)
		if !slices.Contains(cmds, "pr ready --undo 504") {
			t.Fatalf("expected pr ready --undo 504, got %v", cmds)
		}
		for _, c := range cmds {
			if strings.HasPrefix(c, "pr merge ") {
				t.Fatalf("failed CI must not call %q (all cmds: %v)", c, cmds)
			}
		}
	})

	t.Run("ci-green-squash-merges", func(t *testing.T) {
		a, _, logPath, _ := setupDeliveryCase(t, "docs/guide.md", fakeGHConfig{
			prURL:      "https://github.com/sunholo-data/ailang-world/pull/505",
			checksJSON: `{"statusCheckRollup":[{"status":"COMPLETED","conclusion":"SUCCESS"}]}`,
		})
		ctx := boundedTestContext(t)
		base := time.Unix(a.d.approveNow(), 0).UTC()

		a.d.runSchedulerTick(ctx, base.Add(2*time.Minute))

		rec, _ := a.d.schedules.Get("auto-merge-ci")
		if rec.LastDeliveryStatus != "merged" || rec.LastPRNumber != 505 {
			t.Fatalf("got status=%q pr=%d note=%q, want merged pr=505", rec.LastDeliveryStatus, rec.LastPRNumber, rec.LastDeliveryNote)
		}
		if rec.AwaitingReviewEpisode != "" {
			t.Fatalf("merged must not set AwaitingReviewEpisode, got %q", rec.AwaitingReviewEpisode)
		}
		cmds := readFakeGHLog(t, logPath)
		if !slices.Contains(cmds, "pr merge 505 --squash --delete-branch") {
			t.Fatalf("expected direct pr merge --squash --delete-branch, got %v", cmds)
		}
		if slices.Contains(cmds, "pr ready --undo 505") {
			t.Fatalf("merged must not downgrade to draft, got %v", cmds)
		}
	})
}

func TestResolveGHBinaryAndEnrichedEnv(t *testing.T) {
	dirPrimary := t.TempDir()
	dirFallback := t.TempDir()
	fallbackGH := filepath.Join(dirFallback, "gh")
	if err := os.WriteFile(fallbackGH, []byte("#!/bin/sh\nexit 0\n"), 0o755); err != nil {
		t.Fatal(err)
	}

	// Minimal launchd PATH without gh falls back to extra dirs (e.g. /opt/homebrew/bin).
	if got := resolveGHBinary(dirPrimary, []string{dirFallback}); got != fallbackGH {
		t.Fatalf("resolveGHBinary fallback = %q, want %q", got, fallbackGH)
	}

	// Explicit PATH entry takes precedence over fallback dirs.
	primaryGH := filepath.Join(dirPrimary, "gh")
	if err := os.WriteFile(primaryGH, []byte("#!/bin/sh\nexit 0\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	if got := resolveGHBinary(dirPrimary, []string{dirFallback}); got != primaryGH {
		t.Fatalf("resolveGHBinary primary = %q, want %q", got, primaryGH)
	}

	env := enrichedGHEnv([]string{"HOME=/tmp", "PATH=/usr/bin:/bin"}, []string{"/opt/homebrew/bin", "/usr/bin"})
	var gotPath string
	for _, kv := range env {
		if strings.HasPrefix(kv, "PATH=") {
			gotPath = strings.TrimPrefix(kv, "PATH=")
		}
	}
	wantPath := strings.Join([]string{"/usr/bin", "/bin", "/opt/homebrew/bin"}, string(os.PathListSeparator))
	if gotPath != wantPath {
		t.Fatalf("enrichedGHEnv PATH = %q, want %q", gotPath, wantPath)
	}
}

func TestMissionBranchExistsResetsMergedAndClosedPR(t *testing.T) {
	setupRepoAndDaemon := func(t *testing.T, missionBranch string) (*Daemon, string) {
		t.Helper()
		a, presetsDir, _ := setupEpisodeLaunchRig(t)
		ctx := boundedTestContext(t)
		repoDir := initTestGitRepoForDelivery(t)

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

		// Create the local mission branch pointing to HEAD (simulating a prior sprint).
		if _, err := worktree.Output(ctx, "git", []string{"-C", repoDir, "branch", missionBranch}); err != nil {
			t.Fatalf("git branch %s: %v", missionBranch, err)
		}
		return a.d, repoDir
	}

	const missionBranch = "world/mission/docs-mission"

	cases := []struct {
		name           string
		lastPRNumber   int
		ghCfg          fakeGHConfig
		wantExists     bool
		wantBranchGone bool
		wantNoGHCalls  bool
	}{
		{
			name:           "merged-deletes-local-branch-and-returns-false",
			lastPRNumber:   13,
			ghCfg:          fakeGHConfig{prStateJSON: `{"state":"MERGED"}`},
			wantExists:     false,
			wantBranchGone: true,
		},
		{
			name:           "closed-deletes-local-branch-and-returns-false",
			lastPRNumber:   14,
			ghCfg:          fakeGHConfig{prStateJSON: `{"state":"CLOSED"}`},
			wantExists:     false,
			wantBranchGone: true,
		},
		{
			name:           "open-preserves-local-branch-and-returns-true",
			lastPRNumber:   15,
			ghCfg:          fakeGHConfig{prStateJSON: `{"state":"OPEN"}`},
			wantExists:     true,
			wantBranchGone: false,
		},
		{
			name:           "gh-offline-preserves-local-branch-and-returns-true",
			lastPRNumber:   16,
			ghCfg:          fakeGHConfig{prStateErr: "error connecting to api.github.com"},
			wantExists:     true,
			wantBranchGone: false,
		},
		{
			name:           "no-pr-number-preserves-local-branch-without-calling-gh",
			lastPRNumber:   0,
			ghCfg:          fakeGHConfig{prStateJSON: `{"state":"MERGED"}`},
			wantExists:     true,
			wantBranchGone: false,
			wantNoGHCalls:  true,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			d, repoDir := setupRepoAndDaemon(t, missionBranch)
			ctx := boundedTestContext(t)
			logPath := installFakeGH(t, tc.ghCfg)

			rec := schedule.ScheduleRecord{
				Spec: approval.ScheduleSpec{
					ID:         "docs-mission",
					Preset:     "demo-preset",
					BranchMode: approval.BranchModeContinue,
				},
				LastPRNumber: tc.lastPRNumber,
			}

			got := d.missionBranchExists(ctx, rec, missionBranch)
			if got != tc.wantExists {
				t.Fatalf("missionBranchExists() = %v, want %v", got, tc.wantExists)
			}

			_, refErr := worktree.Output(ctx, "git", []string{"-C", repoDir, "show-ref", "--verify", "refs/heads/" + missionBranch})
			branchGone := refErr != nil
			if branchGone != tc.wantBranchGone {
				t.Fatalf("local branch %s gone = %v, want %v", missionBranch, branchGone, tc.wantBranchGone)
			}

			cmds := readFakeGHLog(t, logPath)
			if tc.wantNoGHCalls && len(cmds) != 0 {
				t.Fatalf("expected no gh calls, got %v", cmds)
			}
		})
	}
}

func TestSchedulerTickAutoClearsAwaitingCIPROnMerge(t *testing.T) {
	setupAwaitingCI := func(t *testing.T) (approvalRig, string, string, string, *[]episodeLaunchExec) {
		t.Helper()
		a, presetsDir, _ := setupEpisodeLaunchRig(t)
		ctx := boundedTestContext(t)
		repoDir := initTestGitRepoForDelivery(t)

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

		const schedID = "aipla-ux"
		const missionBranch = "world/mission/" + schedID
		if _, err := worktree.Output(ctx, "git", []string{"-C", repoDir, "branch", missionBranch}); err != nil {
			t.Fatalf("git branch %s: %v", missionBranch, err)
		}

		spec := approval.ScheduleSpec{
			Schema:             approval.ScheduleSchema,
			ID:                 schedID,
			Name:               "AIPLA UX",
			Preset:             "demo-preset",
			PresetSHA256:       presetSHA,
			Task:               "Polish UX",
			TriggerKind:        approval.TriggerInterval,
			EverySeconds:       600,
			AllowAutonomous:    true,
			PauseUntilFinished: true,
			BranchMode:         approval.BranchModeContinue,
			DeliveryMode:       approval.DeliveryModeAutoMergeOnGreen,
			Quotas:             approval.QuotaPolicy{Daily: approval.QuotaWindow{MaxRuns: 10}},
		}
		if _, err := a.d.schedules.Upsert(spec, base); err != nil {
			t.Fatalf("Upsert: %v", err)
		}

		ep1 := "sched-20261209t090000z-ffff6666"
		wt1 := filepath.Join(wsRoot, ep1)
		if err := os.MkdirAll(wt1, 0o755); err != nil {
			t.Fatal(err)
		}
		if err := a.d.schedules.RecordStart(schedID, ep1, base); err != nil {
			t.Fatal(err)
		}
		if err := a.d.schedules.RecordFinish(schedID, ep1, true, 0, "episode completed", base.Add(time.Minute)); err != nil {
			t.Fatal(err)
		}
		if err := a.d.schedules.RecordDelivery(schedID, strings.Repeat("f", 40), "awaiting_ci", 13, "https://github.com/sunholo-data/ailang-world/pull/13", "PR #13 open awaiting green CI", base.Add(time.Minute)); err != nil {
			t.Fatal(err)
		}
		if _, err := a.d.schedules.SetAwaitingReview(schedID, ep1, base.Add(time.Minute)); err != nil {
			t.Fatal(err)
		}
		return a, repoDir, schedID, ep1, &launched
	}

	t.Run("merged-unblocks-resets-branch-and-launches-fresh", func(t *testing.T) {
		a, repoDir, schedID, ep1, launched := setupAwaitingCI(t)
		ctx := boundedTestContext(t)
		base := time.Unix(a.d.approveNow(), 0).UTC()
		missionBranch := "world/mission/" + schedID

		// Tick 1: PR #13 is still OPEN -> must remain blocked on ep1.
		installFakeGH(t, fakeGHConfig{prStateJSON: `{"state":"OPEN"}`})
		a.d.runSchedulerTick(ctx, base.Add(15*time.Minute))

		rec, _ := a.d.schedules.Get(schedID)
		if rec.AwaitingReviewEpisode != ep1 {
			t.Fatalf("OPEN PR must remain awaiting review, got %q", rec.AwaitingReviewEpisode)
		}
		if rec.LastDeliveryStatus != "awaiting_ci" {
			t.Fatalf("OPEN PR LastDeliveryStatus = %q, want awaiting_ci", rec.LastDeliveryStatus)
		}
		if len(*launched) != 0 {
			t.Fatalf("OPEN PR must not launch, got %d launches", len(*launched))
		}

		// Tick 2: PR #13 is now MERGED -> clears awaiting_review_episode, marks merged,
		// deletes stale local mission branch, and launches fresh without --branch.
		installFakeGH(t, fakeGHConfig{prStateJSON: `{"state":"MERGED"}`})
		a.d.runSchedulerTick(ctx, base.Add(16*time.Minute))

		rec, _ = a.d.schedules.Get(schedID)
		if rec.AwaitingReviewEpisode != "" {
			t.Fatalf("MERGED PR must clear AwaitingReviewEpisode, got %q", rec.AwaitingReviewEpisode)
		}
		if rec.LastDeliveryStatus != "merged" {
			t.Fatalf("MERGED PR LastDeliveryStatus = %q, want merged", rec.LastDeliveryStatus)
		}
		if _, err := worktree.Output(ctx, "git", []string{"-C", repoDir, "show-ref", "--verify", "refs/heads/" + missionBranch}); err == nil {
			t.Fatalf("expected stale local branch %s to be deleted after merge", missionBranch)
		}
		if len(*launched) != 1 {
			t.Fatalf("expected next iteration to launch after merge, got %d launches", len(*launched))
		}
		if slices.Contains((*launched)[0].Args, "--branch") {
			t.Fatalf("expected fresh launch without --branch after merge, got args %v", (*launched)[0].Args)
		}
	})

	t.Run("closed-unblocks-resets-branch-and-launches-fresh", func(t *testing.T) {
		a, repoDir, schedID, _, launched := setupAwaitingCI(t)
		ctx := boundedTestContext(t)
		base := time.Unix(a.d.approveNow(), 0).UTC()
		missionBranch := "world/mission/" + schedID

		installFakeGH(t, fakeGHConfig{prStateJSON: `{"state":"CLOSED"}`})
		a.d.runSchedulerTick(ctx, base.Add(15*time.Minute))

		rec, _ := a.d.schedules.Get(schedID)
		if rec.AwaitingReviewEpisode != "" {
			t.Fatalf("CLOSED PR must clear AwaitingReviewEpisode, got %q", rec.AwaitingReviewEpisode)
		}
		if rec.LastDeliveryStatus != "closed" {
			t.Fatalf("CLOSED PR LastDeliveryStatus = %q, want closed", rec.LastDeliveryStatus)
		}
		if _, err := worktree.Output(ctx, "git", []string{"-C", repoDir, "show-ref", "--verify", "refs/heads/" + missionBranch}); err == nil {
			t.Fatalf("expected stale local branch %s to be deleted after close", missionBranch)
		}
		if len(*launched) != 1 {
			t.Fatalf("expected next iteration to launch after close, got %d launches", len(*launched))
		}
		if slices.Contains((*launched)[0].Args, "--branch") {
			t.Fatalf("expected fresh launch without --branch after close, got args %v", (*launched)[0].Args)
		}
	})

	t.Run("open-green-ci-direct-merges-and-unblocks", func(t *testing.T) {
		a, repoDir, schedID, ep1, launched := setupAwaitingCI(t)
		ctx := boundedTestContext(t)
		base := time.Unix(a.d.approveNow(), 0).UTC()
		missionBranch := "world/mission/" + schedID

		// Tick 1: OPEN + failed check -> must NOT merge, stays awaiting_ci.
		logPath := installFakeGH(t, fakeGHConfig{
			prStateJSON: `{"state":"OPEN"}`,
			checksJSON:  `{"statusCheckRollup":[{"status":"COMPLETED","conclusion":"FAILURE"}]}`,
		})
		a.d.runSchedulerTick(ctx, base.Add(15*time.Minute))
		rec, _ := a.d.schedules.Get(schedID)
		if rec.AwaitingReviewEpisode != ep1 || rec.LastDeliveryStatus != "awaiting_ci" {
			t.Fatalf("failed CI must remain awaiting_ci, got awaiting=%q status=%q", rec.AwaitingReviewEpisode, rec.LastDeliveryStatus)
		}
		if raw, _ := os.ReadFile(logPath); strings.Contains(string(raw), "pr merge") {
			t.Fatalf("failed CI must not invoke pr merge, log:\n%s", string(raw))
		}

		// Tick 2: OPEN + all checks green -> directly runs `gh pr merge 13 --squash --delete-branch`,
		// marks merged, deletes stale local branch, clears awaiting_review_episode, and launches fresh.
		logPath = installFakeGH(t, fakeGHConfig{
			prStateJSON: `{"state":"OPEN"}`,
			checksJSON:  `{"statusCheckRollup":[{"status":"COMPLETED","conclusion":"SUCCESS"},{"status":"COMPLETED","conclusion":"SUCCESS"}]}`,
		})
		a.d.runSchedulerTick(ctx, base.Add(16*time.Minute))
		rec, _ = a.d.schedules.Get(schedID)
		if rec.AwaitingReviewEpisode != "" {
			t.Fatalf("direct-merged PR must clear AwaitingReviewEpisode, got %q", rec.AwaitingReviewEpisode)
		}
		if rec.LastDeliveryStatus != "merged" {
			t.Fatalf("direct-merged PR LastDeliveryStatus = %q, want merged", rec.LastDeliveryStatus)
		}
		rawLog, _ := os.ReadFile(logPath)
		if !strings.Contains(string(rawLog), "pr merge 13 --squash --delete-branch") {
			t.Fatalf("expected direct gh pr merge 13 --squash --delete-branch, log:\n%s", string(rawLog))
		}
		if _, err := worktree.Output(ctx, "git", []string{"-C", repoDir, "show-ref", "--verify", "refs/heads/" + missionBranch}); err == nil {
			t.Fatalf("expected stale local branch %s to be deleted after direct merge", missionBranch)
		}
		if len(*launched) != 1 {
			t.Fatalf("expected next iteration to launch after direct merge, got %d launches", len(*launched))
		}
		if slices.Contains((*launched)[0].Args, "--branch") {
			t.Fatalf("expected fresh launch without --branch after direct merge, got args %v", (*launched)[0].Args)
		}
	})
}

func TestReconcileAwaitingReviewSelfHealsDraftPRs(t *testing.T) {
	setupDraftAwaiting := func(t *testing.T, deliveryMode, deliveryStatus string) (approvalRig, string, string, string, *[]episodeLaunchExec) {
		t.Helper()
		a, presetsDir, _ := setupEpisodeLaunchRig(t)
		ctx := boundedTestContext(t)
		repoDir := initTestGitRepoForDelivery(t)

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

		const schedID = "draft-self-heal"
		const missionBranch = "world/mission/" + schedID
		if _, err := worktree.Output(ctx, "git", []string{"-C", repoDir, "branch", missionBranch}); err != nil {
			t.Fatalf("git branch %s: %v", missionBranch, err)
		}

		spec := approval.ScheduleSpec{
			Schema:             approval.ScheduleSchema,
			ID:                 schedID,
			Name:               "Draft Self Heal",
			Preset:             "demo-preset",
			PresetSHA256:       presetSHA,
			Task:               "Fix issue",
			TriggerKind:        approval.TriggerInterval,
			EverySeconds:       600,
			AllowAutonomous:    true,
			PauseUntilFinished: true,
			BranchMode:         approval.BranchModeContinue,
			DeliveryMode:       deliveryMode,
			Quotas:             approval.QuotaPolicy{Daily: approval.QuotaWindow{MaxRuns: 10}},
		}
		if _, err := a.d.schedules.Upsert(spec, base); err != nil {
			t.Fatalf("Upsert: %v", err)
		}

		ep1 := "sched-20261209t090000z-eeee5555"
		wt1 := filepath.Join(wsRoot, ep1)
		if err := os.MkdirAll(wt1, 0o755); err != nil {
			t.Fatal(err)
		}
		if err := a.d.schedules.RecordStart(schedID, ep1, base); err != nil {
			t.Fatal(err)
		}
		if err := a.d.schedules.RecordFinish(schedID, ep1, true, 0, "episode completed", base.Add(time.Minute)); err != nil {
			t.Fatal(err)
		}
		if err := a.d.schedules.RecordDelivery(schedID, strings.Repeat("e", 40), deliveryStatus, 27, "https://github.com/sunholo-data/ailang-world/pull/27", "draft PR #27", base.Add(time.Minute)); err != nil {
			t.Fatal(err)
		}
		if _, err := a.d.schedules.SetAwaitingReview(schedID, ep1, base.Add(time.Minute)); err != nil {
			t.Fatal(err)
		}
		return a, repoDir, schedID, ep1, &launched
	}

	t.Run("downgraded-to-draft-merged-clears-and-updates-status", func(t *testing.T) {
		a, repoDir, schedID, _, launched := setupDraftAwaiting(t, approval.DeliveryModeAutoMergeOnGreen, "downgraded_to_draft")
		ctx := boundedTestContext(t)
		base := time.Unix(a.d.approveNow(), 0).UTC()
		missionBranch := "world/mission/" + schedID

		installFakeGH(t, fakeGHConfig{prStateJSON: `{"state":"MERGED"}`})
		a.d.runSchedulerTick(ctx, base.Add(15*time.Minute))

		rec, _ := a.d.schedules.Get(schedID)
		if rec.AwaitingReviewEpisode != "" {
			t.Fatalf("MERGED downgraded_to_draft PR must clear AwaitingReviewEpisode, got %q", rec.AwaitingReviewEpisode)
		}
		if rec.LastDeliveryStatus != "merged" {
			t.Fatalf("MERGED downgraded_to_draft PR LastDeliveryStatus = %q, want merged", rec.LastDeliveryStatus)
		}
		if _, err := worktree.Output(ctx, "git", []string{"-C", repoDir, "show-ref", "--verify", "refs/heads/" + missionBranch}); err == nil {
			t.Fatalf("expected stale local branch %s to be deleted after merge", missionBranch)
		}
		if len(*launched) != 1 {
			t.Fatalf("expected next iteration to launch after merge, got %d launches", len(*launched))
		}
		if slices.Contains((*launched)[0].Args, "--branch") {
			t.Fatalf("expected fresh launch without --branch after merge, got args %v", (*launched)[0].Args)
		}
	})

	t.Run("downgraded-to-draft-closed-clears-and-updates-status", func(t *testing.T) {
		a, repoDir, schedID, _, launched := setupDraftAwaiting(t, approval.DeliveryModeAutoMergeOnGreen, "downgraded_to_draft")
		ctx := boundedTestContext(t)
		base := time.Unix(a.d.approveNow(), 0).UTC()
		missionBranch := "world/mission/" + schedID

		installFakeGH(t, fakeGHConfig{prStateJSON: `{"state":"CLOSED"}`})
		a.d.runSchedulerTick(ctx, base.Add(15*time.Minute))

		rec, _ := a.d.schedules.Get(schedID)
		if rec.AwaitingReviewEpisode != "" {
			t.Fatalf("CLOSED downgraded_to_draft PR must clear AwaitingReviewEpisode, got %q", rec.AwaitingReviewEpisode)
		}
		if rec.LastDeliveryStatus != "closed" {
			t.Fatalf("CLOSED downgraded_to_draft PR LastDeliveryStatus = %q, want closed", rec.LastDeliveryStatus)
		}
		if _, err := worktree.Output(ctx, "git", []string{"-C", repoDir, "show-ref", "--verify", "refs/heads/" + missionBranch}); err == nil {
			t.Fatalf("expected stale local branch %s to be deleted after close", missionBranch)
		}
		if len(*launched) != 1 {
			t.Fatalf("expected next iteration to launch after close, got %d launches", len(*launched))
		}
		if slices.Contains((*launched)[0].Args, "--branch") {
			t.Fatalf("expected fresh launch without --branch after close, got args %v", (*launched)[0].Args)
		}
	})

	t.Run("downgraded-to-draft-open-stays-awaiting-and-never-auto-merges", func(t *testing.T) {
		a, repoDir, schedID, ep1, launched := setupDraftAwaiting(t, approval.DeliveryModeAutoMergeOnGreen, "downgraded_to_draft")
		ctx := boundedTestContext(t)
		base := time.Unix(a.d.approveNow(), 0).UTC()
		missionBranch := "world/mission/" + schedID

		// Even with green CI checks and DeliveryModeAutoMergeOnGreen, an OPEN downgraded_to_draft PR must NOT auto-merge.
		logPath := installFakeGH(t, fakeGHConfig{
			prStateJSON: `{"state":"OPEN"}`,
			checksJSON:  `{"statusCheckRollup":[{"status":"COMPLETED","conclusion":"SUCCESS"}]}`,
		})
		a.d.runSchedulerTick(ctx, base.Add(15*time.Minute))

		rec, _ := a.d.schedules.Get(schedID)
		if rec.AwaitingReviewEpisode != ep1 {
			t.Fatalf("OPEN downgraded_to_draft PR must remain awaiting review, got %q", rec.AwaitingReviewEpisode)
		}
		if rec.LastDeliveryStatus != "downgraded_to_draft" {
			t.Fatalf("OPEN downgraded_to_draft PR LastDeliveryStatus = %q, want downgraded_to_draft", rec.LastDeliveryStatus)
		}
		if len(*launched) != 0 {
			t.Fatalf("OPEN downgraded_to_draft PR must not launch, got %d launches", len(*launched))
		}
		if _, err := worktree.Output(ctx, "git", []string{"-C", repoDir, "show-ref", "--verify", "refs/heads/" + missionBranch}); err != nil {
			t.Fatalf("expected local branch %s to be preserved while PR is OPEN: %v", missionBranch, err)
		}
		rawLog, _ := os.ReadFile(logPath)
		if strings.Contains(string(rawLog), "pr merge") {
			t.Fatalf("OPEN downgraded_to_draft PR must never invoke pr merge, log:\n%s", string(rawLog))
		}
	})

	t.Run("draft-pr-merged-clears-awaiting-review", func(t *testing.T) {
		a, repoDir, schedID, _, launched := setupDraftAwaiting(t, approval.DeliveryModeAutoDraftPR, "draft_pr")
		ctx := boundedTestContext(t)
		base := time.Unix(a.d.approveNow(), 0).UTC()
		missionBranch := "world/mission/" + schedID

		installFakeGH(t, fakeGHConfig{prStateJSON: `{"state":"MERGED"}`})
		a.d.runSchedulerTick(ctx, base.Add(15*time.Minute))

		rec, _ := a.d.schedules.Get(schedID)
		if rec.AwaitingReviewEpisode != "" {
			t.Fatalf("MERGED draft_pr must clear AwaitingReviewEpisode, got %q", rec.AwaitingReviewEpisode)
		}
		if rec.LastDeliveryStatus != "merged" {
			t.Fatalf("MERGED draft_pr LastDeliveryStatus = %q, want merged", rec.LastDeliveryStatus)
		}
		if _, err := worktree.Output(ctx, "git", []string{"-C", repoDir, "show-ref", "--verify", "refs/heads/" + missionBranch}); err == nil {
			t.Fatalf("expected stale local branch %s to be deleted after merge", missionBranch)
		}
		if len(*launched) != 1 {
			t.Fatalf("expected next iteration to launch after merge, got %d launches", len(*launched))
		}
	})
}

func traceScheduleTools(t *testing.T, list string, failUndo bool) string {
	t.Helper()
	dir := t.TempDir()
	log := filepath.Join(dir, "calls")
	scheduleTestOK(t, os.WriteFile(log, nil, 0o600))
	git := `#!/bin/sh
shift 2
while [ "$1" = -c ]; do shift 2; done
printf 'git %s\n' "$1" >> ` + strconvQuoteSH(log) + `
case "$1" in
 status) echo ' M file';;
 rev-parse) echo aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa;;
 symbolic-ref) echo mission;;
 diff) printf '1\t1\tfile\n';;
 add|commit|checkout|update-ref|push|fetch|merge|log) ;;
 *) exit 2;;
esac
`
	gh := `#!/bin/sh
case "$2" in
 create) draft=; for arg in "$@"; do [ "$arg" != --draft ] || draft=" --draft"; done
 printf 'pr create --head %s%s\n' "$4" "$draft" >> ` + strconvQuoteSH(log) + `
 echo https://example.test/pull/42; exit 0;;
esac
printf '%s\n' "$*" >> ` + strconvQuoteSH(log) + `
case "$*" in
 'pr list --head '*)
  [ ` + strconvQuoteSH(list) + ` != error ] || exit 1
  echo ` + strconvQuoteSH(list) + `;;
 'pr ready --undo 42') ` + map[bool]string{true: "exit 1", false: "exit 0"}[failUndo] + `;;
 'pr view 42 --json state') echo '{"state":"OPEN"}';;
 'pr view 42 --json statusCheckRollup') echo '{"statusCheckRollup":[{"state":"SUCCESS"}]}';;
 'pr merge 42 --squash --delete-branch') ;;
 *) exit 2;;
esac
`
	scheduleTestOK(t, os.WriteFile(filepath.Join(dir, "git"), []byte(git), 0o755))
	scheduleTestOK(t, os.WriteFile(filepath.Join(dir, "gh"), []byte(gh), 0o755))
	t.Setenv("PATH", dir+string(os.PathListSeparator)+os.Getenv("PATH"))
	return log
}

const tracedOpenPR = `[{"number":42,"url":"https://example.test/pull/42"}]`
const tracedHEAD = "aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa"
const tracedLocal = "git status\ngit add\ngit commit\ngit rev-parse\ngit symbolic-ref\ngit checkout\ngit update-ref"
const tracedList = "pr list --head mission --state open --json number,url"

func tracedDelivery(t *testing.T, outcome, mode, list string, failUndo bool) (schedulerDeliveryResult, error, string) {
	t.Helper()
	t.Setenv("HOME", t.TempDir())
	a, due, _, _ := blockedTickRig(t)
	scheduleTestOK(t, os.MkdirAll(a.d.episodeWorktreeDir(reviewEpisode), 0o700))
	rec, _ := a.d.schedules.Get("s")
	rec.Spec.BranchMode, rec.Spec.MissionBranch, rec.Spec.DeliveryMode = approval.BranchModeContinue, "mission", mode
	rec.Spec.AllowAutonomous, rec.LastOutcome = true, outcome
	log := traceScheduleTools(t, list, failUndo)
	res, err := a.d.defaultSchedulerDeliveryRunner(boundedTestContext(t), rec, reviewEpisode, due)
	return res, err, strings.Join(readFakeGHLog(t, log), "\n")
}

func TestFailedDeliveryDraftsThePRBeforePush(t *testing.T) {
	for _, outcome := range []string{"failed", "ok"} {
		t.Run(outcome, func(t *testing.T) {
			res, err, trace := tracedDelivery(t, outcome, approval.DeliveryModeAutoMergeOnGreen, tracedOpenPR, false)
			scheduleTestOK(t, err)
			want := tracedLocal + "\n" + tracedList + "\npr ready --undo 42\ngit push"
			if outcome == "ok" {
				want = tracedLocal + "\ngit push\n" + tracedList + "\ngit rev-parse\ngit diff\npr view 42 --json statusCheckRollup\npr merge 42 --squash --delete-branch\ngit fetch\ngit merge"
			}
			if trace != want {
				t.Fatalf("trace:\n%s\nwant:\n%s", trace, want)
			}
			if res.CommitSHA != tracedHEAD || res.PRNumber != 42 || res.PRURL != "https://example.test/pull/42" ||
				(outcome == "failed" && (res.Status != "downgraded_to_draft" || !res.NeedsReview || res.Note != "episode failed, review required")) ||
				(outcome == "ok" && (res.Status != "merged" || res.NeedsReview)) {
				t.Fatalf("delivery: %+v", res)
			}
		})
	}
}

func TestFailedDeliveryDoesNotPushWhenDraftFails(t *testing.T) {
	for _, list := range []string{"error", "null", "{", "[{}]", "[" + tracedOpenPR[1:len(tracedOpenPR)-1] + "," + tracedOpenPR[1:len(tracedOpenPR)-1] + "]", tracedOpenPR} {
		t.Run(list, func(t *testing.T) {
			res, err, trace := tracedDelivery(t, "failed", approval.DeliveryModeAutoMergeOnGreen, list, true)
			want, prefix := tracedLocal+"\n"+tracedList, "gh pr list: invalid open PR result"
			if list == "error" {
				prefix = "gh pr list:"
			} else if list == tracedOpenPR {
				want, prefix = want+"\npr ready --undo 42", "gh pr ready --undo:"
			}
			if err == nil || !strings.HasPrefix(err.Error(), prefix) || res.CommitSHA != tracedHEAD || trace != want {
				t.Fatalf("delivery=%+v err=%v trace=%s", res, err, trace)
			}
		})
	}
}

func TestFailedDeliveryCreatesDraftPR(t *testing.T) {
	res, err, trace := tracedDelivery(t, "failed", approval.DeliveryModeAutoMergeOnGreen, "[]", false)
	scheduleTestOK(t, err)
	if trace != tracedLocal+"\n"+tracedList+"\ngit push\ngit log\npr create --head mission --draft" ||
		res.CommitSHA != tracedHEAD || res.PRNumber != 42 || res.PRURL != "https://example.test/pull/42" || res.Status != "downgraded_to_draft" || !res.NeedsReview || res.Note != "episode failed, review required" {
		t.Fatalf("delivery=%+v trace=%s", res, trace)
	}
}

func TestFailedDeliveryOtherModes(t *testing.T) {
	for _, tc := range []struct{ outcome, mode, list, status, suffix string }{
		{"failed", approval.DeliveryModeWorktreeOnly, "error", "chained", ""},
		{"failed", approval.DeliveryModeAutoDraftPR, tracedOpenPR, "draft_pr", "\ngit push\n" + tracedList},
		{"failed", approval.DeliveryModeAutoDraftPR, "error", "draft_pr", "\ngit push\n" + tracedList + "\ngit log\npr create --head mission --draft"},
		{"ok", approval.DeliveryModeAutoMergeOnGreen, "error", "merged", "\ngit push\n" + tracedList + "\ngit log\npr create --head mission\ngit rev-parse\ngit diff\npr view 42 --json statusCheckRollup\npr merge 42 --squash --delete-branch\ngit fetch\ngit merge"},
	} {
		t.Run(tc.mode+tc.list, func(t *testing.T) {
			res, err, trace := tracedDelivery(t, tc.outcome, tc.mode, tc.list, false)
			scheduleTestOK(t, err)
			if res.Status != tc.status || res.NeedsReview || res.CommitSHA != tracedHEAD || trace != tracedLocal+tc.suffix {
				t.Fatalf("delivery=%+v trace=%s", res, trace)
			}
		})
	}
}

func TestTickFailedDeliveryReview(t *testing.T) {
	for _, pauseUntilFinished := range []bool{true, false} {
		for _, tc := range []struct {
			name, branch, list, status, prefix string
			failUndo                           bool
		}{
			{"open", approval.BranchModeContinue, tracedOpenPR, "downgraded_to_draft", "episode failed, review required", false},
			{"lookup", approval.BranchModeFresh, "error", "delivery_failed", "gh pr list:", false},
			{"undo", approval.BranchModeContinue, tracedOpenPR, "delivery_failed", "gh pr ready --undo:", true},
			{"create", approval.BranchModeContinue, "[]", "downgraded_to_draft", "episode failed, review required", false},
		} {
			modeName := "hands-free"
			if pauseUntilFinished {
				modeName = "pause-until-finished"
			}
			t.Run(modeName+"/"+tc.name, func(t *testing.T) {
				t.Setenv("HOME", t.TempDir())
				a, due, launched, _ := blockedTickRig(t)
				st := a.d.schedules
				rec, _ := st.Get("s")
				rec.Spec.BranchMode, rec.Spec.MissionBranch, rec.Spec.DeliveryMode = tc.branch, "mission", approval.DeliveryModeAutoMergeOnGreen
				rec.Spec.AllowAutonomous, rec.Spec.PauseUntilFinished, rec.Spec.CircuitBreaker.MaxConsecutiveFailures = true, pauseUntilFinished, 1
				_, err := st.Upsert(rec.Spec, due)
				scheduleTestOK(t, err)
				scheduleTestOK(t, os.MkdirAll(a.d.episodeWorktreeDir(reviewEpisode), 0700))
				scheduleTestOK(t, st.RecordStart("s", reviewEpisode, due))
				start := successfulScheduleStart(reviewEpisode)
				start.Launches[0].Exit = 1
				mintScheduleSession(a, due, due.Add(30*time.Second), start, false)
				log := traceScheduleTools(t, tc.list, tc.failUndo)
				wantPreReview := ""
				if pauseUntilFinished && tc.branch == approval.BranchModeContinue {
					wantPreReview = reviewEpisode
				}
				a.d.schedulerDeliveryRunner = func(ctx context.Context, got schedule.ScheduleRecord, ep string, now time.Time) (schedulerDeliveryResult, error) {
					if got.ActiveEpisode != "" || !got.Paused || !got.Breaker.Paused || got.LastOutcome != "failed" || got.AwaitingReviewEpisode != wantPreReview {
						t.Fatalf("runner before delivery: %+v (want awaiting=%q)", got, wantPreReview)
					}
					return a.d.defaultSchedulerDeliveryRunner(ctx, got, ep, now)
				}
				a.d.runSchedulerTick(boundedTestContext(t), due.Add(time.Minute))
				reopened, err := schedule.Open(st.Path())
				scheduleTestOK(t, err)
				rec, _ = reopened.Get("s")
				trace := strings.Join(readFakeGHLog(t, log), "\n")
				wantReview := ""
				if pauseUntilFinished {
					wantReview = reviewEpisode
				}
				if *launched != 0 || rec.LastOutcome != "failed" || !rec.Paused || !rec.Breaker.Paused || rec.AwaitingReviewEpisode != wantReview || rec.LastDeliveryStatus != tc.status || rec.LastMissionCommit != tracedHEAD || !strings.HasPrefix(rec.LastDeliveryNote, tc.prefix) || strings.Contains(trace, "pr merge") {
					t.Fatalf("record=%+v launches=%d trace=%s", rec, *launched, trace)
				}
				switch tc.name {
				case "open":
					if trace != tracedLocal+"\n"+tracedList+"\npr ready --undo 42\ngit push" || rec.LastPRNumber != 42 || rec.LastPRURL != "https://example.test/pull/42" {
						t.Fatalf("open downgrade trace: %s", trace)
					}
				case "lookup", "undo":
					if strings.Contains(trace, "git push") || strings.Contains(trace, "pr create") || !strings.Contains(trace, tracedList) {
						t.Fatalf("unsafe or missing lookup: %s", trace)
					}
				case "create":
					if trace != tracedLocal+"\n"+tracedList+"\ngit push\ngit log\npr create --head mission --draft" || rec.LastPRNumber != 42 {
						t.Fatalf("draft trace: %s", trace)
					}
				}
			})
		}
	}
}

func TestHandsFreeAutoMergeNeverBlocksAwaitingReview(t *testing.T) {
	setupHandsFreeCase := func(t *testing.T, relFilePath string, ghCfg fakeGHConfig) (approvalRig, string, string, *[]episodeLaunchExec) {
		t.Helper()
		a, presetsDir, _ := setupEpisodeLaunchRig(t)
		ctx := boundedTestContext(t)
		repoDir := initTestGitRepoWithOriginForDelivery(t)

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
			ID:                 "hands-free-auto",
			Name:               "Hands-Free Auto Merge",
			Preset:             "demo-preset",
			PresetSHA256:       presetSHA,
			Task:               "Update docs autonomously",
			TriggerKind:        approval.TriggerInterval,
			EverySeconds:       600,
			AllowAutonomous:    true,
			PauseUntilFinished: false,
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
			t.Fatalf("Upsert: %v", err)
		}

		ep1 := "sched-20261209t090000z-aaaa7777"
		wt1 := filepath.Join(wsRoot, ep1)
		if err := worktree.Add(ctx, "git", repoDir, wt1, "world/"+ep1, "main"); err != nil {
			t.Fatalf("worktree.Add: %v", err)
		}
		fullPath := filepath.Join(wt1, relFilePath)
		if err := os.MkdirAll(filepath.Dir(fullPath), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(fullPath, []byte("hands-free update\n"), 0o644); err != nil {
			t.Fatal(err)
		}
		if err := a.d.schedules.RecordStart("hands-free-auto", ep1, base); err != nil {
			t.Fatal(err)
		}
		seedFinishedEpisodeSession(t, a, strings.Repeat("1", 64), ep1, base.Unix(), base.Add(time.Minute).Unix())

		logPath := installFakeGH(t, ghCfg)
		return a, ep1, logPath, &launched
	}

	t.Run("guardrail-downgrade-records-status-without-blocking", func(t *testing.T) {
		a, _, logPath, launched := setupHandsFreeCase(t, "host/secret.go", fakeGHConfig{
			prURL:      "https://github.com/sunholo-data/ailang-world/pull/601",
			checksJSON: `{"statusCheckRollup":[{"status":"COMPLETED","conclusion":"SUCCESS"}]}`,
		})
		ctx := boundedTestContext(t)
		base := time.Unix(a.d.approveNow(), 0).UTC()

		a.d.runSchedulerTick(ctx, base.Add(2*time.Minute))

		rec, _ := a.d.schedules.Get("hands-free-auto")
		if rec.LastDeliveryStatus != "downgraded_to_draft" || rec.LastPRNumber != 601 {
			t.Fatalf("got status=%q pr=%d, want downgraded_to_draft pr=601", rec.LastDeliveryStatus, rec.LastPRNumber)
		}
		if !strings.Contains(rec.LastDeliveryNote, "outside allowed_paths") {
			t.Fatalf("expected guardrail reason in LastDeliveryNote, got %q", rec.LastDeliveryNote)
		}
		if rec.AwaitingReviewEpisode != "" {
			t.Fatalf("hands-free downgrade must not set AwaitingReviewEpisode, got %q", rec.AwaitingReviewEpisode)
		}
		if runs := a.d.schedules.Runs("hands-free-auto"); len(runs) != 1 || runs[0].HarmGrade == "" {
			t.Fatalf("expected harm grade recorded, got runs=%+v", runs)
		}
		cmds := readFakeGHLog(t, logPath)
		if !slices.Contains(cmds, "pr ready --undo 601") {
			t.Fatalf("expected pr ready --undo 601, got %v", cmds)
		}
		for _, c := range cmds {
			if strings.HasPrefix(c, "pr merge ") {
				t.Fatalf("guardrail downgrade must not merge, got %v", cmds)
			}
		}

		// Next due tick launches hands-free without operator intervention.
		a.d.runSchedulerTick(ctx, base.Add(15*time.Minute))
		if len(*launched) != 1 {
			t.Fatalf("expected next scheduled tick to launch hands-free, got %d launches", len(*launched))
		}
	})

	t.Run("failed-ci-downgrades-without-blocking", func(t *testing.T) {
		a, _, logPath, launched := setupHandsFreeCase(t, "docs/guide.md", fakeGHConfig{
			prURL:      "https://github.com/sunholo-data/ailang-world/pull/602",
			checksJSON: `{"statusCheckRollup":[{"status":"COMPLETED","conclusion":"FAILURE"}]}`,
		})
		ctx := boundedTestContext(t)
		base := time.Unix(a.d.approveNow(), 0).UTC()

		a.d.runSchedulerTick(ctx, base.Add(2*time.Minute))

		rec, _ := a.d.schedules.Get("hands-free-auto")
		if rec.LastDeliveryStatus != "downgraded_to_draft" || rec.LastPRNumber != 602 {
			t.Fatalf("got status=%q pr=%d, want downgraded_to_draft pr=602", rec.LastDeliveryStatus, rec.LastPRNumber)
		}
		if rec.LastDeliveryNote != "CI checks failed (require_green_ci)" {
			t.Fatalf("LastDeliveryNote = %q, want CI checks failed (require_green_ci)", rec.LastDeliveryNote)
		}
		if rec.AwaitingReviewEpisode != "" {
			t.Fatalf("hands-free failed CI must not set AwaitingReviewEpisode, got %q", rec.AwaitingReviewEpisode)
		}
		cmds := readFakeGHLog(t, logPath)
		if !slices.Contains(cmds, "pr ready --undo 602") {
			t.Fatalf("expected pr ready --undo 602, got %v", cmds)
		}

		a.d.runSchedulerTick(ctx, base.Add(15*time.Minute))
		if len(*launched) != 1 {
			t.Fatalf("expected next scheduled tick to launch hands-free, got %d launches", len(*launched))
		}
	})

	t.Run("awaiting-ci-leaves-pr-open-and-does-not-block", func(t *testing.T) {
		a, _, logPath, launched := setupHandsFreeCase(t, "docs/guide.md", fakeGHConfig{
			prURL:        "https://github.com/sunholo-data/ailang-world/pull/603",
			prStateJSON:  `{"state":"OPEN"}`,
			checksJSON:   `{"statusCheckRollup":[{"status":"IN_PROGRESS","conclusion":""}]}`,
			autoMergeErr: "Pull request Auto merge is not allowed for this repository",
		})
		ctx := boundedTestContext(t)
		base := time.Unix(a.d.approveNow(), 0).UTC()

		a.d.runSchedulerTick(ctx, base.Add(2*time.Minute))

		rec, _ := a.d.schedules.Get("hands-free-auto")
		if rec.LastDeliveryStatus != "awaiting_ci" || rec.LastPRNumber != 603 {
			t.Fatalf("got status=%q pr=%d note=%q, want awaiting_ci pr=603", rec.LastDeliveryStatus, rec.LastPRNumber, rec.LastDeliveryNote)
		}
		if rec.AwaitingReviewEpisode != "" {
			t.Fatalf("hands-free awaiting_ci must not set AwaitingReviewEpisode, got %q", rec.AwaitingReviewEpisode)
		}
		cmds := readFakeGHLog(t, logPath)
		if slices.Contains(cmds, "pr view 603 --json state") {
			t.Fatalf("delivery tick must skip reconcileAwaitingCIPR on the same tick, got %v", cmds)
		}
		if slices.Contains(cmds, "pr ready --undo 603") {
			t.Fatalf("awaiting_ci must not downgrade PR to draft, got %v", cmds)
		}

		// Subsequent due tick reconciles PR #603 (still OPEN/pending) and still launches next run!
		a.d.runSchedulerTick(ctx, base.Add(15*time.Minute))
		if len(*launched) != 1 {
			t.Fatalf("expected next scheduled tick to launch hands-free while PR awaits CI, got %d launches", len(*launched))
		}
		cmds = readFakeGHLog(t, logPath)
		if !slices.Contains(cmds, "pr view 603 --json state") {
			t.Fatalf("expected subsequent tick to check awaiting_ci PR state, got %v", cmds)
		}
	})

	t.Run("delivery-error-records-failure-without-blocking", func(t *testing.T) {
		a, _, _, launched := setupHandsFreeCase(t, "docs/guide.md", fakeGHConfig{})
		ctx := boundedTestContext(t)
		base := time.Unix(a.d.approveNow(), 0).UTC()

		a.d.schedulerDeliveryRunner = func(context.Context, schedule.ScheduleRecord, string, time.Time) (schedulerDeliveryResult, error) {
			return schedulerDeliveryResult{CommitSHA: tracedHEAD}, os.ErrPermission
		}

		a.d.runSchedulerTick(ctx, base.Add(2*time.Minute))

		rec, _ := a.d.schedules.Get("hands-free-auto")
		if rec.LastDeliveryStatus != "delivery_failed" || rec.LastMissionCommit != tracedHEAD {
			t.Fatalf("got status=%q commit=%q, want delivery_failed", rec.LastDeliveryStatus, rec.LastMissionCommit)
		}
		if rec.AwaitingReviewEpisode != "" {
			t.Fatalf("hands-free delivery error must not set AwaitingReviewEpisode, got %q", rec.AwaitingReviewEpisode)
		}
		if runs := a.d.schedules.Runs("hands-free-auto"); len(runs) != 1 || runs[0].HarmGrade == "" {
			t.Fatalf("expected harm grade recorded on delivery error, got runs=%+v", runs)
		}

		a.d.runSchedulerTick(ctx, base.Add(15*time.Minute))
		if len(*launched) != 1 {
			t.Fatalf("expected next scheduled tick to launch hands-free after delivery error, got %d launches", len(*launched))
		}
	})
}

func TestHandsFreeNonBlockingReconcileAwaitingCIPR(t *testing.T) {
	a, presetsDir, _ := setupEpisodeLaunchRig(t)
	ctx := boundedTestContext(t)
	repoDir := initTestGitRepoForDelivery(t)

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

	base := time.Unix(a.d.approveNow(), 0).UTC()
	seedStandingAllowance(t, a, "demo-preset", presetSHA, 10, base.Unix()+86400*7)

	var launched []episodeLaunchExec
	a.d.episodeLauncher = func(req episodeLaunchExec) error {
		launched = append(launched, req)
		return nil
	}

	const schedID = "hands-free-ci-merge"
	const missionBranch = "world/mission/" + schedID
	if _, err := worktree.Output(ctx, "git", []string{"-C", repoDir, "branch", missionBranch}); err != nil {
		t.Fatalf("git branch %s: %v", missionBranch, err)
	}

	spec := approval.ScheduleSpec{
		Schema:             approval.ScheduleSchema,
		ID:                 schedID,
		Name:               "Hands-Free CI Merge",
		Preset:             "demo-preset",
		PresetSHA256:       presetSHA,
		Task:               "Ship docs",
		TriggerKind:        approval.TriggerInterval,
		EverySeconds:       600,
		AllowAutonomous:    true,
		PauseUntilFinished: false,
		BranchMode:         approval.BranchModeContinue,
		DeliveryMode:       approval.DeliveryModeAutoMergeOnGreen,
		Quotas:             approval.QuotaPolicy{Daily: approval.QuotaWindow{MaxRuns: 10}},
	}
	if _, err := a.d.schedules.Upsert(spec, base); err != nil {
		t.Fatalf("Upsert: %v", err)
	}

	ep1 := "sched-20261209t090000z-bbbb8888"
	if err := a.d.schedules.RecordStart(schedID, ep1, base); err != nil {
		t.Fatal(err)
	}
	if err := a.d.schedules.RecordFinish(schedID, ep1, true, 0, "episode completed", base.Add(time.Minute)); err != nil {
		t.Fatal(err)
	}
	if err := a.d.schedules.RecordDelivery(schedID, strings.Repeat("a", 40), "awaiting_ci", 701, "https://github.com/sunholo-data/ailang-world/pull/701", "PR #701 open awaiting green CI", base.Add(time.Minute)); err != nil {
		t.Fatal(err)
	}

	// Verify AwaitingReviewEpisode is empty.
	rec, _ := a.d.schedules.Get(schedID)
	if rec.AwaitingReviewEpisode != "" {
		t.Fatalf("expected empty AwaitingReviewEpisode, got %q", rec.AwaitingReviewEpisode)
	}

	// Tick 1 (before due): CI still pending -> does not merge, remains awaiting_ci.
	logPath := installFakeGH(t, fakeGHConfig{
		prStateJSON: `{"state":"OPEN"}`,
		checksJSON:  `{"statusCheckRollup":[{"status":"IN_PROGRESS","conclusion":""}]}`,
	})
	a.d.runSchedulerTick(ctx, base.Add(5*time.Minute))
	rec, _ = a.d.schedules.Get(schedID)
	if rec.LastDeliveryStatus != "awaiting_ci" || rec.AwaitingReviewEpisode != "" {
		t.Fatalf("pending CI: status=%q awaiting=%q", rec.LastDeliveryStatus, rec.AwaitingReviewEpisode)
	}
	if raw, _ := os.ReadFile(logPath); strings.Contains(string(raw), "pr merge") {
		t.Fatalf("pending CI must not merge, log:\n%s", string(raw))
	}

	// Tick 2 (still before due): CI turns green -> non-blocking reconcile squash-merges PR #701
	// even though AwaitingReviewEpisode == "", and resets stale local mission branch.
	logPath = installFakeGH(t, fakeGHConfig{
		prStateJSON: `{"state":"OPEN"}`,
		checksJSON:  `{"statusCheckRollup":[{"status":"COMPLETED","conclusion":"SUCCESS"}]}`,
	})
	a.d.runSchedulerTick(ctx, base.Add(6*time.Minute))
	rec, _ = a.d.schedules.Get(schedID)
	if rec.LastDeliveryStatus != "merged" || rec.AwaitingReviewEpisode != "" {
		t.Fatalf("green CI: status=%q awaiting=%q, want merged and empty", rec.LastDeliveryStatus, rec.AwaitingReviewEpisode)
	}
	if raw, _ := os.ReadFile(logPath); !strings.Contains(string(raw), "pr merge 701 --squash --delete-branch") {
		t.Fatalf("expected squash-merge of PR #701, log:\n%s", string(raw))
	}
	if _, err := worktree.Output(ctx, "git", []string{"-C", repoDir, "show-ref", "--verify", "refs/heads/" + missionBranch}); err == nil {
		t.Fatalf("expected stale local branch %s to be deleted after merge", missionBranch)
	}

	// Tick 3 (past due): launches fresh without --branch.
	a.d.runSchedulerTick(ctx, base.Add(15*time.Minute))
	if len(launched) != 1 {
		t.Fatalf("expected 1 launch, got %d", len(launched))
	}
	if slices.Contains(launched[0].Args, "--branch") {
		t.Fatalf("expected fresh launch without --branch after merge, got %v", launched[0].Args)
	}
}

func TestHandsFreeTickSelfHealsPreExistingAwaitingReview(t *testing.T) {
	a, presetsDir, _ := setupEpisodeLaunchRig(t)
	ctx := boundedTestContext(t)
	repoDir := initTestGitRepoForDelivery(t)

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

	const schedID = "self-heal-hands-free"
	spec := approval.ScheduleSpec{
		Schema:             approval.ScheduleSchema,
		ID:                 schedID,
		Name:               "Self-Heal Hands-Free",
		Preset:             "demo-preset",
		PresetSHA256:       presetSHA,
		Task:               "Keep shipping",
		TriggerKind:        approval.TriggerInterval,
		EverySeconds:       600,
		AllowAutonomous:    true,
		PauseUntilFinished: false,
		DeliveryMode:       approval.DeliveryModeAutoMergeOnGreen,
		Quotas:             approval.QuotaPolicy{Daily: approval.QuotaWindow{MaxRuns: 10}},
	}
	if _, err := a.d.schedules.Upsert(spec, base); err != nil {
		t.Fatalf("Upsert: %v", err)
	}

	// Simulate pre-upgrade schedules.json state where awaiting_review_episode + blocked were set
	// AND the old worktree still exists on disk (so isEpisodeFinishedOrCleaned is false).
	ep1 := "sched-20261209t090000z-cccc9999"
	if err := os.MkdirAll(filepath.Join(wsRoot, ep1), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := a.d.schedules.RecordStart(schedID, ep1, base); err != nil {
		t.Fatal(err)
	}
	if err := a.d.schedules.RecordFinish(schedID, ep1, true, 0, "episode completed", base.Add(time.Minute)); err != nil {
		t.Fatal(err)
	}
	if err := a.d.schedules.RecordDelivery(schedID, strings.Repeat("c", 40), "downgraded_to_draft", 801, "https://github.com/sunholo-data/ailang-world/pull/801", "outside allowed_paths", base.Add(time.Minute)); err != nil {
		t.Fatal(err)
	}
	if _, err := a.d.schedules.SetAwaitingReview(schedID, ep1, base.Add(time.Minute)); err != nil {
		t.Fatal(err)
	}
	if _, err := a.d.schedules.SetBlocked(schedID, "awaiting_review", ep1, base.Add(10*time.Minute)); err != nil {
		t.Fatal(err)
	}

	// Next due tick self-heals AwaitingReviewEpisode + Blocked and immediately launches!
	a.d.runSchedulerTick(ctx, base.Add(15*time.Minute))

	rec, _ := a.d.schedules.Get(schedID)
	if rec.AwaitingReviewEpisode != "" {
		t.Fatalf("expected pre-existing AwaitingReviewEpisode to self-heal, got %q", rec.AwaitingReviewEpisode)
	}
	if rec.Blocked != (schedule.BlockState{}) {
		t.Fatalf("expected Blocked to clear on self-heal, got %+v", rec.Blocked)
	}
	if len(launched) != 1 {
		t.Fatalf("expected due hands-free schedule to launch immediately after self-heal, got %d launches", len(launched))
	}
}

func TestScheduledPRTitleUsesCommitHeadlineAndBody(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()

	dir := t.TempDir()
	runGit := func(args ...string) {
		full := append([]string{"-C", dir, "-c", "user.name=Test", "-c", "user.email=test@invalid"}, args...)
		if _, err := worktree.Output(ctx, "git", full); err != nil {
			t.Fatalf("git %v: %v", args, err)
		}
	}
	runGit("init", "-b", "dev")
	if err := os.WriteFile(filepath.Join(dir, "a.txt"), []byte("hello\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	runGit("add", "-A")
	runGit("commit", "-m", "fix(prompts): correct std/map costs (#3112)\n\nFixes #3112\nUpdated active prompt.")

	spec := approval.ScheduleSpec{
		ID:     "ailang-backlog",
		Name:   "AILANG Core Backlog & Bug-Fix Mission (cloud)",
		Preset: "ailang-backlog-cloud",
	}
	title, body := scheduledPRTitleAndBody(ctx, dir, spec, "sched-ep1", "dev")
	if title != "fix(prompts): correct std/map costs (#3112)" {
		t.Fatalf("title = %q, want commit headline", title)
	}
	if !strings.Contains(body, "Fixes #3112") || !strings.Contains(body, "World-Provenance: schedule=ailang-backlog episode=sched-ep1") {
		t.Fatalf("body missing commit body or provenance: %q", body)
	}

	// Generic auto-commit falls back to schedule title.
	if err := os.WriteFile(filepath.Join(dir, "a.txt"), []byte("hello2\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	runGit("add", "-A")
	runGit("commit", "-m", "mission(ailang-backlog): episode sched-ep2")
	fallbackTitle, _ := scheduledPRTitleAndBody(ctx, dir, spec, "sched-ep2", "dev")
	wantFallback := "mission(ailang-backlog): AILANG Core Backlog & Bug-Fix Mission (cloud)"
	if fallbackTitle != wantFallback {
		t.Fatalf("fallback title = %q, want %q", fallbackTitle, wantFallback)
	}
}

func TestSchedulerDeliveryExcludesVerifierResults(t *testing.T) {
	ctx := boundedTestContext(t)
	repo := initTestGitRepoForDelivery(t)
	d := &Daemon{workspace: &workspaceTools{root: filepath.Dir(repo)}}
	dir := d.episodeWorktreeDir(reviewEpisode)
	scheduleTestOK(t, os.Rename(repo, dir))
	git := func(args ...string) string {
		t.Helper()
		out, err := worktree.Output(ctx, "git", append([]string{"-C", dir}, args...))
		scheduleTestOK(t, err)
		return strings.TrimSpace(out)
	}
	write := func(name string) {
		t.Helper()
		path := filepath.Join(dir, name)
		scheduleTestOK(t, os.MkdirAll(filepath.Dir(path), 0755))
		scheduleTestOK(t, os.WriteFile(path, []byte("episode output\n"), 0644))
	}
	deliver := func() string {
		t.Helper()
		res, err := d.defaultSchedulerDeliveryRunner(ctx, schedule.ScheduleRecord{}, reviewEpisode, time.Time{})
		scheduleTestOK(t, err)
		return res.CommitSHA
	}

	base := git("rev-parse", "HEAD")
	write("tests/results/report.json")
	write("tests/results/run/log")
	git("add", "tests/results/report.json")
	if got := deliver(); got != base {
		t.Fatalf("verifier output alone advanced HEAD from %s to %s", base, got)
	}

	write("tests/results.md")
	write("tests/results-extra/example")
	scheduleTestOK(t, os.Remove(filepath.Join(dir, "README.md")))
	head := deliver()
	if got := git("diff", "--name-only", base, head); got != "README.md\ntests/results-extra/example\ntests/results.md" {
		t.Fatalf("unexpected delivered paths %q", got)
	}
	if got := git("diff", "--cached", "--name-only"); got != "tests/results/report.json" {
		t.Fatalf("staged verifier output changed: %q", got)
	}
	if got := git("ls-files", "--others", "--exclude-standard"); got != "tests/results/run/log" {
		t.Fatalf("untracked verifier output changed: %q", got)
	}
}

func TestSchedulerRecheckDowngradedPROnAllowedPathsChange(t *testing.T) {
	type rig struct {
		a             approvalRig
		repoDir       string
		schedID       string
		ep1           string
		spec          approval.ScheduleSpec
		base          time.Time
		missionBranch string
		launched      *[]episodeLaunchExec
	}

	setupDowngraded := func(t *testing.T, allowedPaths []string, outcomeOK bool, deliveryNote string) rig {
		t.Helper()
		a, presetsDir, _ := setupEpisodeLaunchRig(t)
		ctx := boundedTestContext(t)
		repoDir := initTestGitRepoForDelivery(t)

		presetBytes, err := json.Marshal(map[string]any{
			"name": "docs-preset",
			"repo": repoDir,
			"base": "main",
		})
		scheduleTestOK(t, err)
		scheduleTestOK(t, os.WriteFile(filepath.Join(presetsDir, "docs-preset.json"), presetBytes, 0o600))
		sum := sha256.Sum256(presetBytes)
		presetSHA := hex.EncodeToString(sum[:])

		wsRoot := filepath.Join(t.TempDir(), "workspaces")
		scheduleTestOK(t, os.MkdirAll(wsRoot, 0o755))
		a.d.cfg.WorkspaceRoot = wsRoot
		a.d.workspace.root = wsRoot

		base := time.Unix(a.d.approveNow(), 0).UTC()
		seedStandingAllowance(t, a, "docs-preset", presetSHA, 10, base.Unix()+86400*7)

		var launched []episodeLaunchExec
		a.d.episodeLauncher = func(req episodeLaunchExec) error {
			launched = append(launched, req)
			return nil
		}

		const schedID = "docs-mission"
		const missionBranch = "world/mission/" + schedID
		_, err = worktree.Output(ctx, "git", []string{"-C", repoDir, "branch", missionBranch})
		scheduleTestOK(t, err)

		spec := approval.ScheduleSpec{
			Schema:             approval.ScheduleSchema,
			ID:                 schedID,
			Name:               "Docs Mission",
			Preset:             "docs-preset",
			PresetSHA256:       presetSHA,
			Task:               "Sync docs",
			TriggerKind:        approval.TriggerInterval,
			EverySeconds:       600,
			AllowAutonomous:    true,
			PauseUntilFinished: true,
			BranchMode:         approval.BranchModeContinue,
			DeliveryMode:       approval.DeliveryModeAutoMergeOnGreen,
			DeliveryGuardrails: approval.DeliveryGuardrails{
				AllowedPaths:    allowedPaths,
				MaxFiles:        10,
				MaxChangedLines: 500,
				RequireGreenCI:  true,
			},
			Quotas: approval.QuotaPolicy{Daily: approval.QuotaWindow{MaxRuns: 10}},
		}
		_, err = a.d.schedules.Upsert(spec, base)
		scheduleTestOK(t, err)

		ep1 := "sched-20261231t100000z-aaaa1111"
		scheduleTestOK(t, os.MkdirAll(filepath.Join(wsRoot, ep1), 0o755))
		scheduleTestOK(t, a.d.schedules.RecordStart(schedID, ep1, base))
		scheduleTestOK(t, a.d.schedules.RecordFinish(schedID, ep1, outcomeOK, 0, "episode finished", base.Add(time.Minute)))
		scheduleTestOK(t, a.d.schedules.RecordDelivery(schedID, strings.Repeat("a", 40), "downgraded_to_draft", 2793, "https://github.com/sunholo-data/ailang-world/pull/2793", deliveryNote, base.Add(time.Minute)))
		_, err = a.d.schedules.SetAwaitingReview(schedID, ep1, base.Add(time.Minute))
		scheduleTestOK(t, err)

		return rig{
			a:             a,
			repoDir:       repoDir,
			schedID:       schedID,
			ep1:           ep1,
			spec:          spec,
			base:          base,
			missionBranch: missionBranch,
			launched:      &launched,
		}
	}

	const prFilesDocsAndLog = `{"isDraft":true,"changedFiles":2,"additions":12,"deletions":3,"files":[{"path":"docs/guide.md","additions":10,"deletions":2},{"path":"design_docs/docs-mission-log.md","additions":2,"deletions":1}]}`
	const greenChecks = `{"statusCheckRollup":[{"status":"COMPLETED","conclusion":"SUCCESS"}]}`
	const pendingChecks = `{"statusCheckRollup":[{"status":"IN_PROGRESS","conclusion":""}]}`
	const failedChecks = `{"statusCheckRollup":[{"status":"COMPLETED","conclusion":"FAILURE"}]}`

	t.Run("unchanged-allowed-paths-does-not-recheck-or-promote", func(t *testing.T) {
		r := setupDowngraded(t, []string{"docs/**"}, true, `changed path "design_docs/docs-mission-log.md" is outside allowed_paths`)
		ctx := boundedTestContext(t)
		logPath := installFakeGH(t, fakeGHConfig{
			prStateJSON: `{"state":"OPEN"}`,
			prFilesJSON: prFilesDocsAndLog,
			checksJSON:  greenChecks,
		})

		r.a.d.runSchedulerTick(ctx, r.base.Add(15*time.Minute))

		rec, _ := r.a.d.schedules.Get(r.schedID)
		if rec.LastDeliveryStatus != "downgraded_to_draft" || rec.AwaitingReviewEpisode != r.ep1 {
			t.Fatalf("expected unchanged allowed_paths to remain downgraded awaiting review, got %+v", rec)
		}
		cmds := readFakeGHLog(t, logPath)
		for _, c := range cmds {
			if strings.Contains(c, "--json isDraft,files") || strings.Contains(c, "pr ready") || strings.Contains(c, "pr merge") {
				t.Fatalf("unchanged allowed_paths must not inspect files, ready, or merge; got gh cmds %v", cmds)
			}
		}
	})

	t.Run("widened-allowed-paths-with-green-ci-promotes-and-merges", func(t *testing.T) {
		r := setupDowngraded(t, []string{"docs/**"}, true, `changed path "design_docs/docs-mission-log.md" is outside allowed_paths`)
		ctx := boundedTestContext(t)

		// Operator widens allowed_paths to include design_docs/docs-mission-log.md.
		r.spec.DeliveryGuardrails.AllowedPaths = []string{"docs/**", "design_docs/docs-mission-log.md"}
		_, err := r.a.d.schedules.Upsert(r.spec, r.base.Add(5*time.Minute))
		scheduleTestOK(t, err)

		logPath := installFakeGH(t, fakeGHConfig{
			prStateJSON: `{"state":"OPEN"}`,
			prFilesJSON: prFilesDocsAndLog,
			checksJSON:  greenChecks,
		})

		r.a.d.runSchedulerTick(ctx, r.base.Add(15*time.Minute))

		rec, _ := r.a.d.schedules.Get(r.schedID)
		if rec.LastDeliveryStatus != "merged" {
			t.Fatalf("expected merged after allowed_paths re-check, got %q (note=%q)", rec.LastDeliveryStatus, rec.LastDeliveryNote)
		}
		if rec.AwaitingReviewEpisode != "" {
			t.Fatalf("expected AwaitingReviewEpisode cleared after merge, got %q", rec.AwaitingReviewEpisode)
		}
		if rec.LastDeliveryAllowedPathsSHA != "" {
			t.Fatalf("expected LastDeliveryAllowedPathsSHA cleared after merge, got %q", rec.LastDeliveryAllowedPathsSHA)
		}
		if _, err := worktree.Output(ctx, "git", []string{"-C", r.repoDir, "show-ref", "--verify", "refs/heads/" + r.missionBranch}); err == nil {
			t.Fatalf("expected stale local mission branch %s to be deleted after merge", r.missionBranch)
		}
		if len(*r.launched) != 1 {
			t.Fatalf("expected next scheduled run to launch immediately after unblock, got %d launches", len(*r.launched))
		}
		cmds := readFakeGHLog(t, logPath)
		joined := strings.Join(cmds, "\n")
		if !strings.Contains(joined, "pr ready 2793") || !strings.Contains(joined, "pr merge 2793 --squash --delete-branch") {
			t.Fatalf("expected gh pr ready and gh pr merge, got:\n%s", joined)
		}
	})

	t.Run("widened-allowed-paths-with-pending-ci-arms-auto-merge", func(t *testing.T) {
		r := setupDowngraded(t, []string{"docs/**"}, true, `changed path "design_docs/docs-mission-log.md" is outside allowed_paths`)
		ctx := boundedTestContext(t)

		r.spec.DeliveryGuardrails.AllowedPaths = []string{"docs/**", "design_docs/**"}
		_, err := r.a.d.schedules.Upsert(r.spec, r.base.Add(5*time.Minute))
		scheduleTestOK(t, err)

		logPath := installFakeGH(t, fakeGHConfig{
			prStateJSON: `{"state":"OPEN"}`,
			prFilesJSON: prFilesDocsAndLog,
			checksJSON:  pendingChecks,
		})

		r.a.d.runSchedulerTick(ctx, r.base.Add(15*time.Minute))

		rec, _ := r.a.d.schedules.Get(r.schedID)
		if rec.LastDeliveryStatus != "auto_merge_armed" {
			t.Fatalf("expected auto_merge_armed, got %q (note=%q)", rec.LastDeliveryStatus, rec.LastDeliveryNote)
		}
		if rec.AwaitingReviewEpisode != "" {
			t.Fatalf("expected AwaitingReviewEpisode cleared on auto_merge_armed, got %q", rec.AwaitingReviewEpisode)
		}
		cmds := strings.Join(readFakeGHLog(t, logPath), "\n")
		if !strings.Contains(cmds, "pr ready 2793") || !strings.Contains(cmds, "pr merge 2793 --auto --squash --delete-branch") {
			t.Fatalf("expected gh pr ready + --auto merge, got:\n%s", cmds)
		}
	})

	t.Run("widened-allowed-paths-with-pending-ci-and-no-auto-merge-moves-to-awaiting-ci-then-merges", func(t *testing.T) {
		r := setupDowngraded(t, []string{"docs/**"}, true, `changed path "design_docs/docs-mission-log.md" is outside allowed_paths`)
		ctx := boundedTestContext(t)

		r.spec.DeliveryGuardrails.AllowedPaths = []string{"docs/**", "design_docs/**"}
		_, err := r.a.d.schedules.Upsert(r.spec, r.base.Add(5*time.Minute))
		scheduleTestOK(t, err)

		installFakeGH(t, fakeGHConfig{
			prStateJSON:  `{"state":"OPEN"}`,
			prFilesJSON:  prFilesDocsAndLog,
			checksJSON:   pendingChecks,
			autoMergeErr: "auto-merge not enabled on repo",
		})

		r.a.d.runSchedulerTick(ctx, r.base.Add(15*time.Minute))

		rec, _ := r.a.d.schedules.Get(r.schedID)
		if rec.LastDeliveryStatus != "awaiting_ci" {
			t.Fatalf("expected awaiting_ci when --auto unavailable, got %q", rec.LastDeliveryStatus)
		}
		if rec.AwaitingReviewEpisode != r.ep1 {
			t.Fatalf("expected AwaitingReviewEpisode preserved while awaiting_ci, got %q", rec.AwaitingReviewEpisode)
		}

		// Subsequent tick once CI turns green squash-merges via the normal awaiting_ci path.
		installFakeGH(t, fakeGHConfig{
			prStateJSON: `{"state":"OPEN"}`,
			checksJSON:  greenChecks,
		})
		r.a.d.runSchedulerTick(ctx, r.base.Add(20*time.Minute))

		rec, _ = r.a.d.schedules.Get(r.schedID)
		if rec.LastDeliveryStatus != "merged" || rec.AwaitingReviewEpisode != "" {
			t.Fatalf("expected awaiting_ci PR to merge once green, got status=%q awaiting=%q", rec.LastDeliveryStatus, rec.AwaitingReviewEpisode)
		}
	})

	t.Run("widened-allowed-paths-still-violating-updates-note-and-stops-looping", func(t *testing.T) {
		r := setupDowngraded(t, []string{"docs/**"}, true, `changed path "design_docs/docs-mission-log.md" is outside allowed_paths`)
		ctx := boundedTestContext(t)

		// Widen to README.md, still excluding design_docs/docs-mission-log.md.
		r.spec.DeliveryGuardrails.AllowedPaths = []string{"docs/**", "README.md"}
		_, err := r.a.d.schedules.Upsert(r.spec, r.base.Add(5*time.Minute))
		scheduleTestOK(t, err)

		logPath1 := installFakeGH(t, fakeGHConfig{
			prStateJSON: `{"state":"OPEN"}`,
			prFilesJSON: prFilesDocsAndLog,
			checksJSON:  greenChecks,
		})
		r.a.d.runSchedulerTick(ctx, r.base.Add(15*time.Minute))

		rec, _ := r.a.d.schedules.Get(r.schedID)
		if rec.LastDeliveryStatus != "downgraded_to_draft" || rec.AwaitingReviewEpisode != r.ep1 {
			t.Fatalf("still-violating PR must stay downgraded_to_draft awaiting review, got %+v", rec)
		}
		if rec.LastDeliveryAllowedPathsSHA != schedule.AllowedPathsDigest(r.spec.DeliveryGuardrails.AllowedPaths) {
			t.Fatalf("expected LastDeliveryAllowedPathsSHA updated to current digest, got %q", rec.LastDeliveryAllowedPathsSHA)
		}
		cmds1 := strings.Join(readFakeGHLog(t, logPath1), "\n")
		if strings.Contains(cmds1, "pr ready") || strings.Contains(cmds1, "pr merge") {
			t.Fatalf("still-violating PR must never call pr ready or pr merge:\n%s", cmds1)
		}

		// Next tick with no further allowed_paths change must not re-fetch PR files.
		logPath2 := installFakeGH(t, fakeGHConfig{
			prStateJSON: `{"state":"OPEN"}`,
			prFilesJSON: prFilesDocsAndLog,
			checksJSON:  greenChecks,
		})
		r.a.d.runSchedulerTick(ctx, r.base.Add(20*time.Minute))
		cmds2 := strings.Join(readFakeGHLog(t, logPath2), "\n")
		if strings.Contains(cmds2, "--json isDraft,files") {
			t.Fatalf("subsequent tick with unchanged allowed_paths must not re-fetch files:\n%s", cmds2)
		}
	})

	t.Run("widened-allowed-paths-with-failed-ci-stays-draft", func(t *testing.T) {
		r := setupDowngraded(t, []string{"docs/**"}, true, `changed path "design_docs/docs-mission-log.md" is outside allowed_paths`)
		ctx := boundedTestContext(t)

		r.spec.DeliveryGuardrails.AllowedPaths = []string{"docs/**", "design_docs/**"}
		_, err := r.a.d.schedules.Upsert(r.spec, r.base.Add(5*time.Minute))
		scheduleTestOK(t, err)

		logPath := installFakeGH(t, fakeGHConfig{
			prStateJSON: `{"state":"OPEN"}`,
			prFilesJSON: prFilesDocsAndLog,
			checksJSON:  failedChecks,
		})
		r.a.d.runSchedulerTick(ctx, r.base.Add(15*time.Minute))

		rec, _ := r.a.d.schedules.Get(r.schedID)
		if rec.LastDeliveryStatus != "downgraded_to_draft" || !strings.Contains(rec.LastDeliveryNote, "CI checks failed") {
			t.Fatalf("red CI must stay downgraded_to_draft with CI note, got status=%q note=%q", rec.LastDeliveryStatus, rec.LastDeliveryNote)
		}
		cmds := strings.Join(readFakeGHLog(t, logPath), "\n")
		if strings.Contains(cmds, "pr ready") || strings.Contains(cmds, "pr merge") {
			t.Fatalf("red CI must never call pr ready or pr merge:\n%s", cmds)
		}
	})

	t.Run("invalid-line-counts-retry-without-promoting", func(t *testing.T) {
		r := setupDowngraded(t, []string{"docs/**"}, true, `changed path "design_docs/docs-mission-log.md" is outside allowed_paths`)
		ctx := boundedTestContext(t)
		r.spec.DeliveryGuardrails.AllowedPaths = []string{"docs/**", "design_docs/**"}
		_, err := r.a.d.schedules.Upsert(r.spec, r.base.Add(5*time.Minute))
		scheduleTestOK(t, err)

		for i, diff := range []string{
			`{"changedFiles":1,"additions":1,"files":[{"path":"docs/a","additions":1,"deletions":600}]}`,
			`{"changedFiles":1,"additions":null,"deletions":0,"files":[{"path":"docs/a","additions":null,"deletions":0}]}`,
			`{"changedFiles":1,"additions":1,"deletions":0,"files":[{"path":"docs/a","additions":601,"deletions":0}]}`,
			`{"changedFiles":1,"additions":1,"deletions":0,"files":[{"path":"docs/a","additions":1,"deletions":-1}]}`,
			`{"changedFiles":1,"additions":1,"deletions":0,"files":[{"path":"docs/a","additions":1}]}`,
			`{"changedFiles":1,"additions":2,"deletions":0,"files":[{"path":"docs/a","additions":1,"deletions":0}]}`,
		} {
			logPath := installFakeGH(t, fakeGHConfig{
				prStateJSON: `{"state":"OPEN"}`,
				prFilesJSON: diff,
				checksJSON:  greenChecks,
			})
			r.a.d.runSchedulerTick(ctx, r.base.Add(15*time.Minute+time.Duration(i)*time.Second))
			cmds := strings.Join(readFakeGHLog(t, logPath), "\n")
			if !strings.Contains(cmds, "--json isDraft,files") || strings.Contains(cmds, "pr ready") || strings.Contains(cmds, "pr merge") {
				t.Fatalf("expected diff lookup without promotion for %s, got:\n%s", diff, cmds)
			}
			rec, _ := r.a.d.schedules.Get(r.schedID)
			if rec.LastDeliveryStatus != "downgraded_to_draft" || rec.AwaitingReviewEpisode != r.ep1 {
				t.Fatalf("invalid counts must leave PR awaiting review, got %+v", rec)
			}
		}

		// Explicit zeros are valid for a binary-only change.
		installFakeGH(t, fakeGHConfig{
			prStateJSON: `{"state":"OPEN"}`,
			prFilesJSON: `{"isDraft":true,"changedFiles":1,"additions":0,"deletions":0,"files":[{"path":"docs/image.png","additions":0,"deletions":0}]}`,
			checksJSON:  greenChecks,
		})
		r.a.d.runSchedulerTick(ctx, r.base.Add(20*time.Minute))
		rec, _ := r.a.d.schedules.Get(r.schedID)
		if rec.LastDeliveryStatus != "merged" {
			t.Fatalf("expected retry to merge valid zero-line diff, got %s", rec.LastDeliveryStatus)
		}
	})

	t.Run("truncated-pr-file-list-fails-closed", func(t *testing.T) {
		r := setupDowngraded(t, []string{"docs/**"}, true, `changed path "design_docs/docs-mission-log.md" is outside allowed_paths`)
		ctx := boundedTestContext(t)

		r.spec.DeliveryGuardrails.AllowedPaths = []string{"docs/**", "design_docs/**"}
		_, err := r.a.d.schedules.Upsert(r.spec, r.base.Add(5*time.Minute))
		scheduleTestOK(t, err)

		logPath := installFakeGH(t, fakeGHConfig{
			prStateJSON: `{"state":"OPEN"}`,
			prFilesJSON: `{"isDraft":true,"changedFiles":120,"additions":12,"deletions":3,"files":[{"path":"docs/guide.md","additions":10,"deletions":2}]}`,
			checksJSON:  greenChecks,
		})
		r.a.d.runSchedulerTick(ctx, r.base.Add(15*time.Minute))

		rec, _ := r.a.d.schedules.Get(r.schedID)
		if rec.LastDeliveryStatus != "downgraded_to_draft" || rec.AwaitingReviewEpisode != r.ep1 {
			t.Fatalf("truncated PR file list must fail closed in draft, got %+v", rec)
		}
		cmds := strings.Join(readFakeGHLog(t, logPath), "\n")
		if strings.Contains(cmds, "pr ready") || strings.Contains(cmds, "pr merge") {
			t.Fatalf("truncated PR file list must never call pr ready or pr merge:\n%s", cmds)
		}
	})

	t.Run("non-allowed-paths-downgrade-or-failed-episode-never-promotes", func(t *testing.T) {
		for _, tc := range []struct {
			name      string
			outcomeOK bool
			note      string
		}{
			{"ci-failure-downgrade", true, "CI checks failed (require_green_ci)"},
			{"failed-episode-downgrade", false, `changed path "design_docs/docs-mission-log.md" is outside allowed_paths`},
		} {
			t.Run(tc.name, func(t *testing.T) {
				r := setupDowngraded(t, []string{"docs/**"}, tc.outcomeOK, tc.note)
				ctx := boundedTestContext(t)

				r.spec.DeliveryGuardrails.AllowedPaths = []string{"docs/**", "design_docs/**"}
				_, err := r.a.d.schedules.Upsert(r.spec, r.base.Add(5*time.Minute))
				scheduleTestOK(t, err)

				logPath := installFakeGH(t, fakeGHConfig{
					prStateJSON: `{"state":"OPEN"}`,
					prFilesJSON: prFilesDocsAndLog,
					checksJSON:  greenChecks,
				})
				r.a.d.runSchedulerTick(ctx, r.base.Add(15*time.Minute))

				rec, _ := r.a.d.schedules.Get(r.schedID)
				if rec.LastDeliveryStatus != "downgraded_to_draft" || rec.AwaitingReviewEpisode != r.ep1 {
					t.Fatalf("must stay downgraded_to_draft awaiting review, got %+v", rec)
				}
				cmds := strings.Join(readFakeGHLog(t, logPath), "\n")
				if strings.Contains(cmds, "--json isDraft,files") || strings.Contains(cmds, "pr ready") || strings.Contains(cmds, "pr merge") {
					t.Fatalf("must not recheck or promote, got:\n%s", cmds)
				}
			})
		}
	})

	t.Run("transient-pr-ready-error-retries-on-next-tick", func(t *testing.T) {
		r := setupDowngraded(t, []string{"docs/**"}, true, `changed path "design_docs/docs-mission-log.md" is outside allowed_paths`)
		ctx := boundedTestContext(t)

		r.spec.DeliveryGuardrails.AllowedPaths = []string{"docs/**", "design_docs/**"}
		_, err := r.a.d.schedules.Upsert(r.spec, r.base.Add(5*time.Minute))
		scheduleTestOK(t, err)

		installFakeGH(t, fakeGHConfig{
			prStateJSON: `{"state":"OPEN"}`,
			prFilesJSON: prFilesDocsAndLog,
			checksJSON:  greenChecks,
			prReadyErr:  "temporary 502 from GitHub",
		})
		r.a.d.runSchedulerTick(ctx, r.base.Add(15*time.Minute))

		rec, _ := r.a.d.schedules.Get(r.schedID)
		if rec.LastDeliveryStatus != "downgraded_to_draft" || rec.AwaitingReviewEpisode != r.ep1 {
			t.Fatalf("transient pr ready error must keep downgraded_to_draft, got %+v", rec)
		}

		// Next tick succeeds once GitHub recovers because LastDeliveryAllowedPathsSHA was not advanced.
		installFakeGH(t, fakeGHConfig{
			prStateJSON: `{"state":"OPEN"}`,
			prFilesJSON: prFilesDocsAndLog,
			checksJSON:  greenChecks,
		})
		r.a.d.runSchedulerTick(ctx, r.base.Add(20*time.Minute))

		rec, _ = r.a.d.schedules.Get(r.schedID)
		if rec.LastDeliveryStatus != "merged" || rec.AwaitingReviewEpisode != "" {
			t.Fatalf("retry after transient pr ready error must merge, got status=%q awaiting=%q", rec.LastDeliveryStatus, rec.AwaitingReviewEpisode)
		}
	})

	t.Run("legacy-record-without-allowed-paths-sha-rechecks-once-and-promotes", func(t *testing.T) {
		r := setupDowngraded(t, []string{"docs/**", "design_docs/**"}, true, `changed path "design_docs/docs-mission-log.md" is outside allowed_paths`)
		ctx := boundedTestContext(t)

		// Strip last_delivery_allowed_paths_sha from schedules.json to simulate a pre-upgrade record on disk.
		schedPath := r.a.d.schedulesPath()
		raw, err := os.ReadFile(schedPath)
		scheduleTestOK(t, err)
		var doc map[string]any
		scheduleTestOK(t, json.Unmarshal(raw, &doc))
		schedulesMap := doc["schedules"].(map[string]any)
		entry := schedulesMap[r.schedID].(map[string]any)
		delete(entry, "last_delivery_allowed_paths_sha")
		rewritten, err := json.MarshalIndent(doc, "", "  ")
		scheduleTestOK(t, err)
		scheduleTestOK(t, os.WriteFile(schedPath, rewritten, 0o600))
		future := time.Now().Add(2 * time.Second)
		scheduleTestOK(t, os.Chtimes(schedPath, future, future))

		installFakeGH(t, fakeGHConfig{
			prStateJSON: `{"state":"OPEN"}`,
			prFilesJSON: prFilesDocsAndLog,
			checksJSON:  greenChecks,
		})
		r.a.d.runSchedulerTick(ctx, r.base.Add(15*time.Minute))

		rec, _ := r.a.d.schedules.Get(r.schedID)
		if rec.LastDeliveryStatus != "merged" || rec.AwaitingReviewEpisode != "" {
			t.Fatalf("legacy record without digest must re-check and merge, got status=%q awaiting=%q", rec.LastDeliveryStatus, rec.AwaitingReviewEpisode)
		}
	})

	t.Run("hands-free-schedule-rechecks-downgraded-pr-on-allowed-paths-change", func(t *testing.T) {
		r := setupDowngraded(t, []string{"docs/**"}, true, `changed path "design_docs/docs-mission-log.md" is outside allowed_paths`)
		ctx := boundedTestContext(t)

		// Convert to hands-free (PauseUntilFinished=false) and clear AwaitingReviewEpisode.
		r.spec.PauseUntilFinished = false
		r.spec.DeliveryGuardrails.AllowedPaths = []string{"docs/**", "design_docs/**"}
		_, err := r.a.d.schedules.Upsert(r.spec, r.base.Add(5*time.Minute))
		scheduleTestOK(t, err)
		_, err = r.a.d.schedules.SetAwaitingReview(r.schedID, "", r.base.Add(5*time.Minute))
		scheduleTestOK(t, err)

		installFakeGH(t, fakeGHConfig{
			prStateJSON: `{"state":"OPEN"}`,
			prFilesJSON: prFilesDocsAndLog,
			checksJSON:  greenChecks,
		})
		r.a.d.runSchedulerTick(ctx, r.base.Add(15*time.Minute))

		rec, _ := r.a.d.schedules.Get(r.schedID)
		if rec.LastDeliveryStatus != "merged" {
			t.Fatalf("hands-free schedule must re-check and merge downgraded PR on allowed_paths change, got %q", rec.LastDeliveryStatus)
		}
	})
}

func TestDefaultSchedulerDeliveryNoCommitsAheadReturnsNoChanges(t *testing.T) {
	a, presetsDir, _ := setupEpisodeLaunchRig(t)
	ctx := boundedTestContext(t)
	repoDir := initTestGitRepoWithOriginForDelivery(t)

	presetBytes, err := json.Marshal(map[string]any{
		"name": "noop-preset",
		"repo": repoDir,
		"base": "main",
	})
	scheduleTestOK(t, err)
	scheduleTestOK(t, os.WriteFile(filepath.Join(presetsDir, "noop-preset.json"), presetBytes, 0o600))
	sum := sha256.Sum256(presetBytes)
	presetSHA := hex.EncodeToString(sum[:])

	wsRoot := filepath.Join(t.TempDir(), "workspaces")
	scheduleTestOK(t, os.MkdirAll(wsRoot, 0o755))
	a.d.cfg.WorkspaceRoot = wsRoot
	a.d.workspace.root = wsRoot

	ep := "sched-20261231t220000z-noop0001"
	wtDir := a.d.episodeWorktreeDir(ep)
	_, err = worktree.Output(ctx, "git", []string{"-C", repoDir, "worktree", "add", "--detach", wtDir, "origin/main"})
	scheduleTestOK(t, err)
	t.Cleanup(func() {
		_, _ = worktree.Output(context.Background(), "git", []string{"-C", repoDir, "worktree", "remove", "--force", wtDir})
	})

	// Verifier artifacts alone must not create a commit or attempt a push/PR.
	scheduleTestOK(t, os.MkdirAll(filepath.Join(wtDir, "tests", "results"), 0o755))
	scheduleTestOK(t, os.WriteFile(filepath.Join(wtDir, "tests", "results", "report.json"), []byte("{}\n"), 0o644))

	logPath := installFakeGH(t, fakeGHConfig{prURL: "https://github.com/org/repo/pull/999"})
	rec := schedule.ScheduleRecord{
		Spec: approval.ScheduleSpec{
			Schema:          approval.ScheduleSchema,
			ID:              "local-noop",
			Name:            "Local Noop",
			Preset:          "noop-preset",
			PresetSHA256:    presetSHA,
			AllowAutonomous: true,
			DeliveryMode:    approval.DeliveryModeAutoMergeOnGreen,
		},
	}

	res, err := a.d.defaultSchedulerDeliveryRunner(ctx, rec, ep, time.Now().UTC())
	if err != nil {
		t.Fatalf("defaultSchedulerDeliveryRunner(0 commits ahead) error = %v, want nil", err)
	}
	if res.Status != "no_changes" || res.PRNumber != 0 || res.PRURL != "" {
		t.Fatalf("defaultSchedulerDeliveryRunner(0 commits ahead) = %+v, want Status=no_changes PRNumber=0", res)
	}
	if cmds := readFakeGHLog(t, logPath); len(cmds) != 0 {
		t.Fatalf("expected zero gh invocations on 0-commit episode, got %v", cmds)
	}
	refs, err := worktree.Output(ctx, "git", []string{"-C", repoDir, "ls-remote", "--heads", "origin", "world/" + ep})
	scheduleTestOK(t, err)
	if strings.TrimSpace(refs) != "" {
		t.Fatalf("expected no remote branch pushed for 0-commit episode, got %q", refs)
	}
}

func TestRunGHSurfacesStderrOnFailure(t *testing.T) {
	ctx := boundedTestContext(t)
	binDir := t.TempDir()
	script := "#!/bin/sh\necho 'GraphQL: No commits between dev and world/sched-1' >&2\nexit 1\n"
	scheduleTestOK(t, os.WriteFile(filepath.Join(binDir, "gh"), []byte(script), 0o755))
	t.Setenv("PATH", binDir)

	_, err := runGH(ctx, t.TempDir(), "pr", "create")
	if err == nil {
		t.Fatal("expected error from failing gh")
	}
	if !strings.Contains(err.Error(), "No commits between dev and world/sched-1") {
		t.Fatalf("runGH error = %q, want stderr diagnostic included", err.Error())
	}
}
