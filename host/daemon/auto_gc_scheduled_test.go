package daemon

import (
	"os"
	"os/exec"
	"path/filepath"
	"testing"
	"time"

	"github.com/sunholo-data/ailang-world/host/approval"
	"github.com/sunholo-data/ailang-world/host/schedule"
	"github.com/sunholo-data/ailang-world/host/store"
)

func TestEpisodeGCReapsSettledScheduledAndReadOnlyCaches(t *testing.T) {
	root := t.TempDir()
	ws := filepath.Join(root, "workspaces")
	execCache := filepath.Join(root, "exec-cache")
	for _, d := range []string{ws, execCache} {
		if err := os.MkdirAll(d, 0o700); err != nil {
			t.Fatal(err)
		}
	}

	git := func(dir string, args ...string) {
		t.Helper()
		cmd := exec.CommandContext(boundedTestContext(t), "git", args...)
		cmd.Dir = dir
		cmd.Env = append(os.Environ(),
			"GIT_AUTHOR_NAME=Fixture", "GIT_AUTHOR_EMAIL=fixture@example.net",
			"GIT_COMMITTER_NAME=Fixture", "GIT_COMMITTER_EMAIL=fixture@example.net")
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("git %v: %v: %s", args, err, out)
		}
	}

	git(root, "init", "-b", "main")
	if err := os.WriteFile(filepath.Join(root, "base.txt"), []byte("base\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	git(root, "add", "base.txt")
	git(root, "commit", "-m", "base")

	creds := filepath.Join(root, "credentials.db")
	if _, err := store.UpgradeCredentials(creds); err != nil {
		t.Fatal(err)
	}

	schedStore, err := schedule.Open(filepath.Join(root, "schedules.json"))
	if err != nil {
		t.Fatal(err)
	}
	baseNow := time.Date(2026, 12, 31, 12, 0, 0, 0, time.UTC)
	spec := approval.ScheduleSpec{
		Schema:          approval.ScheduleSchema,
		ID:              "mission-a",
		Name:            "Mission A",
		Preset:          "preset-a",
		PresetSHA256:    "0000000000000000000000000000000000000000000000000000000000000000",
		Task:            "Run scheduled mission",
		TriggerKind:     approval.TriggerInterval,
		EverySeconds:    3600,
		AllowAutonomous: true,
		Quotas: approval.QuotaPolicy{
			Daily:   approval.QuotaWindow{MaxRuns: 10, MaxCostUSD: 5.0},
			Weekly:  approval.QuotaWindow{MaxRuns: 50, MaxCostUSD: 25.0},
			Monthly: approval.QuotaWindow{MaxRuns: 200, MaxCostUSD: 100.0},
		},
	}
	if _, err := schedStore.Upsert(spec, baseNow); err != nil {
		t.Fatal(err)
	}

	makeWT := func(name string, modTime time.Time, dirty, unmerged, readOnlyMod bool) string {
		wt := filepath.Join(ws, name)
		git(root, "worktree", "add", "-b", "world/"+name, wt, "main")
		if unmerged {
			// Simulates a squash-merged PR: commit on episode branch is not an ancestor of main.
			if err := os.WriteFile(filepath.Join(wt, "change.txt"), []byte("feature\n"), 0o600); err != nil {
				t.Fatal(err)
			}
			git(wt, "add", "change.txt")
			git(wt, "commit", "-m", "squash-merged work")
		}
		if dirty {
			agentsDir := filepath.Join(wt, ".agents")
			if err := os.MkdirAll(agentsDir, 0o700); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(filepath.Join(agentsDir, ".world-session-meta.json"), []byte("{}"), 0o600); err != nil {
				t.Fatal(err)
			}
		}
		if readOnlyMod {
			roDir := filepath.Join(wt, "gomod-ro")
			if err := os.MkdirAll(roDir, 0o700); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(filepath.Join(roDir, "mod.go"), []byte("package p"), 0o444); err != nil {
				t.Fatal(err)
			}
			if err := os.Chmod(roDir, 0o555); err != nil {
				t.Fatal(err)
			}
		}
		if err := os.Chtimes(wt, modTime, modTime); err != nil {
			t.Fatal(err)
		}
		return wt
	}

	// 1. Settled scheduled episode (8h old, squash-merged, dirty .agents, read-only gomod) -> MUST BE REAPED
	epSettled := "sched-20261231t040000z-aaaa1111"
	wtSettled := makeWT(epSettled, baseNow.Add(-8*time.Hour), true, true, true)
	if err := schedStore.RecordStart("mission-a", epSettled, baseNow.Add(-8*time.Hour)); err != nil {
		t.Fatal(err)
	}
	if err := schedStore.RecordFinish("mission-a", epSettled, true, 0.25, "pr merged", baseNow.Add(-7*time.Hour)); err != nil {
		t.Fatal(err)
	}
	// Matching exec-cache with read-only Go module file -> MUST ALSO BE REAPED IN SAME PASS
	cacheSettled := filepath.Join(execCache, epSettled, "gomod")
	if err := os.MkdirAll(cacheSettled, 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(cacheSettled, "pkg.go"), []byte("package pkg"), 0o444); err != nil {
		t.Fatal(err)
	}
	if err := os.Chmod(cacheSettled, 0o555); err != nil {
		t.Fatal(err)
	}

	// 2. Pinned awaiting-review scheduled episode (10h old) -> MUST BE SKIPPED
	epPinned := "sched-20261231t020000z-bbbb2222"
	wtPinned := makeWT(epPinned, baseNow.Add(-10*time.Hour), true, true, false)
	if err := schedStore.RecordStart("mission-a", epPinned, baseNow.Add(-10*time.Hour)); err != nil {
		t.Fatal(err)
	}
	if err := schedStore.RecordFinish("mission-a", epPinned, true, 0.1, "needs review", baseNow.Add(-9*time.Hour)); err != nil {
		t.Fatal(err)
	}
	if _, err := schedStore.SetAwaitingReview("mission-a", epPinned, baseNow.Add(-9*time.Hour)); err != nil {
		t.Fatal(err)
	}

	// 3. Aged-out scheduled episode (80h old, absent from schedules.json ring buffer) -> MUST BE REAPED
	epAgedOut := "sched-20261227t000000z-cccc3333"
	wtAgedOut := makeWT(epAgedOut, baseNow.Add(-80*time.Hour), true, true, false)

	// 4. Interactive episode (80h old, dirty) -> MUST STILL BE PROTECTED
	epInteractive := "interactive-ep-dddd4444"
	wtInteractive := makeWT(epInteractive, baseNow.Add(-80*time.Hour), true, false, false)

	rep := RunEpisodeGC(boundedTestContext(t), EpisodeGCOptions{
		WorkspaceRoot:      ws,
		ExecCacheDir:       execCache,
		OlderThan:          72 * time.Hour,
		ScheduledOlderThan: 6 * time.Hour,
		Now:                baseNow,
		CredentialsPath:    creds,
		IsSettledScheduled: func(ep string) (bool, bool) {
			return ScheduleEpisodeGCStatus(schedStore, ep)
		},
	})

	if _, err := os.Stat(wtSettled); !os.IsNotExist(err) {
		t.Fatalf("settled scheduled worktree was not removed: err=%v rep=%+v", err, rep)
	}
	if _, err := os.Stat(filepath.Join(execCache, epSettled)); !os.IsNotExist(err) {
		t.Fatalf("orphaned read-only exec-cache was not removed: err=%v rep=%+v", err, rep)
	}
	if _, err := os.Stat(wtAgedOut); !os.IsNotExist(err) {
		t.Fatalf("aged-out scheduled worktree was not removed: err=%v rep=%+v", err, rep)
	}
	if _, err := os.Stat(wtPinned); err != nil {
		t.Fatalf("awaiting-review scheduled worktree was removed: %v", err)
	}
	if _, err := os.Stat(wtInteractive); err != nil {
		t.Fatalf("dirty interactive worktree was removed: %v", err)
	}
	if rep.ReclaimedBytes <= 0 {
		t.Fatalf("expected positive ReclaimedBytes, got %d", rep.ReclaimedBytes)
	}
}
