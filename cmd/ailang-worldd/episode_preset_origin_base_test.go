package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/sunholo-data/ailang-world/host/worktree"
)

// TestPresetStartFetchesOriginBaseWithoutTouchingDirtyCheckout proves end-to-end
// that `episode start --preset` fetches origin/<base> and starts new episode
// worktrees from origin/<base> when it is ahead of local <base>, without
// mutating the human's dirty local checkout or local <base> ref — while
// `--branch <existing>` (used by `branch_mode: "continue"`) still checks out
// the existing mission branch directly.
func TestPresetStartFetchesOriginBaseWithoutTouchingDirtyCheckout(t *testing.T) {
	f := newPresetFixture(t)
	ctx := presetTestContext(t)

	// Replace the fake example.invalid origin with a real temporary bare origin
	// seeded from f.r.f.repo's `dev` branch.
	bare := filepath.Join(t.TempDir(), "origin.git")
	if _, err := worktree.Output(ctx, f.r.f.git, []string{"init", "--bare", "-q", bare}); err != nil {
		t.Fatalf("init bare: %v", err)
	}
	presetGit(t, f.r.f, "remote", "set-url", "origin", bare)
	presetGit(t, f.r.f, "push", "-q", "origin", "dev")

	// Leave dirty uncommitted work in the main checkout.
	dirtyPath := filepath.Join(f.r.f.repo, "human-wip.txt")
	if err := os.WriteFile(dirtyPath, []byte("do not touch\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	// Push a newer commit to origin/dev from a separate peer clone.
	peer := filepath.Join(t.TempDir(), "peer")
	if _, err := worktree.Output(ctx, f.r.f.git, []string{"clone", "-q", "-b", "dev", bare, peer}); err != nil {
		t.Fatalf("clone peer: %v", err)
	}
	if err := os.WriteFile(filepath.Join(peer, "from-origin.txt"), []byte("newer\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	for _, args := range [][]string{
		{"-C", peer, "add", "from-origin.txt"},
		{"-C", peer, "-c", "user.email=test@example.invalid", "-c", "user.name=test", "commit", "-q", "-m", "origin advance"},
		{"-C", peer, "push", "-q", "origin", "dev"},
	} {
		if _, err := worktree.Output(ctx, f.r.f.git, args); err != nil {
			t.Fatalf("git %v: %v", args, err)
		}
	}
	remoteOut, err := worktree.Output(ctx, f.r.f.git, []string{"-C", peer, "rev-parse", "HEAD"})
	if err != nil {
		t.Fatal(err)
	}
	remoteSHA := strings.TrimSpace(remoteOut)
	if remoteSHA == f.base {
		t.Fatal("expected remoteSHA to differ from stale local dev")
	}

	// 1. Fresh episode start should branch from origin/dev (remoteSHA).
	var out, errOut bytes.Buffer
	if code := runEpisodeStart(f.args("ep-fresh", "--task", f.task), &out, &errOut, presetEnv(&promptTerm{in: strings.NewReader("y\n")})); code != exitOK {
		t.Fatalf("fresh episode start failed (%d): %s", code, errOut.String())
	}
	wtFresh := filepath.Join(f.r.f.ws, "ep-fresh")
	headOut, err := worktree.Output(ctx, f.r.f.git, []string{"-C", wtFresh, "rev-parse", "HEAD"})
	if err != nil || strings.TrimSpace(headOut) != remoteSHA {
		t.Fatalf("ep-fresh HEAD=%q, want origin/dev %s: %v", strings.TrimSpace(headOut), remoteSHA, err)
	}
	startRec := readPresetStart(t, f, "ep-fresh")
	if startRec == nil || startRec.Base.SHA != remoteSHA {
		t.Fatalf("recorded start.Base.SHA=%+v, want %s", startRec, remoteSHA)
	}

	// Main checkout's local `dev` ref and dirty file remain untouched.
	if localDev := presetGit(t, f.r.f, "rev-parse", "refs/heads/dev"); localDev != f.base {
		t.Fatalf("local dev mutated to %s, want %s", localDev, f.base)
	}
	if got, err := os.ReadFile(dirtyPath); err != nil || string(got) != "do not touch\n" {
		t.Fatalf("dirty file in main checkout disturbed: %q %v", got, err)
	}

	// 2. Existing mission branch (`branch_mode: "continue"` subsequent fire):
	// create world/mission/docs-mission at a distinct mission commit, then
	// start with --branch world/mission/docs-mission and confirm it continues
	// from the mission branch rather than resetting to origin/dev.
	if err := os.WriteFile(filepath.Join(wtFresh, "mission-step1.txt"), []byte("step 1\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	for _, args := range [][]string{
		{"-C", wtFresh, "add", "mission-step1.txt"},
		{"-C", wtFresh, "-c", "user.email=test@example.invalid", "-c", "user.name=test", "commit", "-q", "-m", "mission step 1"},
	} {
		if _, err := worktree.Output(ctx, f.r.f.git, args); err != nil {
			t.Fatalf("git %v: %v", args, err)
		}
	}
	missionHeadOut, err := worktree.Output(ctx, f.r.f.git, []string{"-C", wtFresh, "rev-parse", "HEAD"})
	if err != nil {
		t.Fatal(err)
	}
	missionSHA := strings.TrimSpace(missionHeadOut)
	presetGit(t, f.r.f, "update-ref", "refs/heads/world/mission/docs-mission", missionSHA)

	out.Reset()
	errOut.Reset()
	if code := runEpisodeStart(f.args("ep-cont", "--branch", "world/mission/docs-mission", "--task", f.task), &out, &errOut, presetEnv(&promptTerm{in: strings.NewReader("y\n")})); code != exitOK {
		t.Fatalf("continue episode start failed (%d): %s", code, errOut.String())
	}
	wtCont := filepath.Join(f.r.f.ws, "ep-cont")
	contHead, err := worktree.Output(ctx, f.r.f.git, []string{"-C", wtCont, "rev-parse", "HEAD"})
	if err != nil || strings.TrimSpace(contHead) != missionSHA {
		t.Fatalf("ep-cont HEAD=%q, want mission branch %s: %v", strings.TrimSpace(contHead), missionSHA, err)
	}
	contBranch, err := worktree.Output(ctx, f.r.f.git, []string{"-C", wtCont, "branch", "--show-current"})
	if err != nil || strings.TrimSpace(contBranch) != "world/mission/docs-mission" {
		t.Fatalf("ep-cont branch=%q, want world/mission/docs-mission: %v", strings.TrimSpace(contBranch), err)
	}
}
