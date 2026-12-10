package worktree

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func runTestGit(t *testing.T, git, dir string, args ...string) string {
	t.Helper()
	full := append([]string{"-C", dir}, args...)
	out, err := Output(testCtx(t), git, full)
	if err != nil {
		t.Fatalf("git %v: %v", full, err)
	}
	return strings.TrimSpace(out)
}

// setupOriginAndClone creates a bare origin repository with a `dev` branch,
// clones it into a local checkout on `dev`, and returns (bare, local, peer, initialSHA).
func setupOriginAndClone(t *testing.T, git string) (bare, local, peer, initialSHA string) {
	t.Helper()
	root := t.TempDir()
	bare = filepath.Join(root, "origin.git")
	local = filepath.Join(root, "local")
	peer = filepath.Join(root, "peer")

	if _, err := Output(testCtx(t), git, []string{"init", "--bare", "-q", bare}); err != nil {
		t.Fatalf("init bare: %v", err)
	}
	if _, err := Output(testCtx(t), git, []string{"clone", "-q", bare, peer}); err != nil {
		t.Fatalf("clone peer: %v", err)
	}
	runTestGit(t, git, peer, "checkout", "-q", "-b", "dev")
	if err := os.WriteFile(filepath.Join(peer, "README.md"), []byte("v1\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	runTestGit(t, git, peer, "add", "README.md")
	runTestGit(t, git, peer, "-c", "user.email=test@example.invalid", "-c", "user.name=test", "commit", "-q", "-m", "initial")
	runTestGit(t, git, peer, "push", "-q", "-u", "origin", "dev")
	initialSHA = runTestGit(t, git, peer, "rev-parse", "HEAD")

	if _, err := Output(testCtx(t), git, []string{"clone", "-q", "-b", "dev", bare, local}); err != nil {
		t.Fatalf("clone local: %v", err)
	}
	return bare, local, peer, initialSHA
}

func TestResolveFreshBaseOriginAheadWithDirtyLocalCheckout(t *testing.T) {
	git := gitBin(t)
	_, local, peer, initialSHA := setupOriginAndClone(t, git)

	// Simulate human uncommitted edits (modified tracked file + untracked file)
	// in the local checkout on `dev`.
	if err := os.WriteFile(filepath.Join(local, "README.md"), []byte("human wip edit\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(local, "untracked.txt"), []byte("local notes\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	// Advance origin/dev via peer (e.g. a merged PR).
	if err := os.WriteFile(filepath.Join(peer, "merged.txt"), []byte("from origin\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	runTestGit(t, git, peer, "add", "merged.txt")
	runTestGit(t, git, peer, "-c", "user.email=test@example.invalid", "-c", "user.name=test", "commit", "-q", "-m", "merged PR")
	runTestGit(t, git, peer, "push", "-q", "origin", "dev")
	remoteSHA := runTestGit(t, git, peer, "rev-parse", "HEAD")
	if remoteSHA == initialSHA {
		t.Fatal("expected remoteSHA to advance")
	}

	ctx := testCtx(t)
	res, err := ResolveFreshBase(ctx, git, local, "origin", "dev")
	if err != nil {
		t.Fatalf("ResolveFreshBase: %v", err)
	}
	if !res.Fetched || !res.FromRemote || res.SHA != remoteSHA || res.Ref != "refs/remotes/origin/dev" {
		t.Fatalf("got %+v, want Fetched=true FromRemote=true SHA=%s Ref=refs/remotes/origin/dev", res, remoteSHA)
	}

	// Create a new episode worktree from res.SHA.
	wt := filepath.Join(t.TempDir(), "ep-fresh")
	if err := Add(ctx, git, local, wt, "world/ep-fresh", res.SHA); err != nil {
		t.Fatalf("Add: %v", err)
	}
	wtHead := runTestGit(t, git, wt, "rev-parse", "HEAD")
	if wtHead != remoteSHA {
		t.Fatalf("worktree HEAD=%s, want %s", wtHead, remoteSHA)
	}
	if got, err := os.ReadFile(filepath.Join(wt, "merged.txt")); err != nil || string(got) != "from origin\n" {
		t.Fatalf("worktree missing origin file: %q %v", got, err)
	}

	// Verify local checkout's `dev` branch and dirty files were NOT touched.
	if localHead := runTestGit(t, git, local, "rev-parse", "refs/heads/dev"); localHead != initialSHA {
		t.Fatalf("local refs/heads/dev mutated to %s, want %s", localHead, initialSHA)
	}
	if got, err := os.ReadFile(filepath.Join(local, "README.md")); err != nil || string(got) != "human wip edit\n" {
		t.Fatalf("local dirty tracked file disturbed: %q %v", got, err)
	}
	if got, err := os.ReadFile(filepath.Join(local, "untracked.txt")); err != nil || string(got) != "local notes\n" {
		t.Fatalf("local untracked file disturbed: %q %v", got, err)
	}
}

func TestResolveFreshBaseOfflineAndNoRemoteFallback(t *testing.T) {
	git := gitBin(t)
	ctx := testCtx(t)

	// Case 1: repo with no origin remote at all.
	noRemote := newRepo(t, git)
	runTestGit(t, git, noRemote, "branch", "dev")
	localSHA := runTestGit(t, git, noRemote, "rev-parse", "refs/heads/dev")

	res, err := ResolveFreshBase(ctx, git, noRemote, "", "dev")
	if err != nil {
		t.Fatalf("ResolveFreshBase(no remote): %v", err)
	}
	if res.FromRemote || res.Fetched || res.SHA != localSHA || res.Ref != "refs/heads/dev" {
		t.Fatalf("no remote: got %+v, want local %s", res, localSHA)
	}

	// Case 2: repo with unreachable origin remote (offline / broken URL).
	runTestGit(t, git, noRemote, "remote", "add", "origin", filepath.Join(t.TempDir(), "does-not-exist.git"))
	res, err = ResolveFreshBase(ctx, git, noRemote, "origin", "dev")
	if err != nil {
		t.Fatalf("ResolveFreshBase(unreachable remote): %v", err)
	}
	if res.FromRemote || res.Fetched || res.SHA != localSHA || res.Ref != "refs/heads/dev" {
		t.Fatalf("unreachable remote: got %+v, want local %s", res, localSHA)
	}
}

func TestResolveFreshBasePreservesLocalAheadAndDivergedCommits(t *testing.T) {
	git := gitBin(t)
	ctx := testCtx(t)

	// Subcase A: local dev has unpushed commits ahead of origin/dev.
	t.Run("local_ahead", func(t *testing.T) {
		_, local, _, _ := setupOriginAndClone(t, git)
		if err := os.WriteFile(filepath.Join(local, "local-only.txt"), []byte("unpushed\n"), 0o644); err != nil {
			t.Fatal(err)
		}
		runTestGit(t, git, local, "add", "local-only.txt")
		runTestGit(t, git, local, "-c", "user.email=test@example.invalid", "-c", "user.name=test", "commit", "-q", "-m", "local unpushed")
		localAhead := runTestGit(t, git, local, "rev-parse", "refs/heads/dev")

		res, err := ResolveFreshBase(ctx, git, local, "origin", "dev")
		if err != nil {
			t.Fatalf("ResolveFreshBase: %v", err)
		}
		if !res.Fetched {
			t.Fatalf("expected fetch to succeed, got %+v", res)
		}
		if res.FromRemote || res.SHA != localAhead || res.Ref != "refs/heads/dev" {
			t.Fatalf("local ahead regressed: got %+v, want local %s", res, localAhead)
		}
	})

	// Subcase B: local dev and origin/dev have diverged (both have unique commits).
	t.Run("diverged", func(t *testing.T) {
		_, local, peer, _ := setupOriginAndClone(t, git)
		// Local unpushed commit.
		if err := os.WriteFile(filepath.Join(local, "local-branch.txt"), []byte("local\n"), 0o644); err != nil {
			t.Fatal(err)
		}
		runTestGit(t, git, local, "add", "local-branch.txt")
		runTestGit(t, git, local, "-c", "user.email=test@example.invalid", "-c", "user.name=test", "commit", "-q", "-m", "local diverged")
		localDiverged := runTestGit(t, git, local, "rev-parse", "refs/heads/dev")

		// Distinct remote commit.
		if err := os.WriteFile(filepath.Join(peer, "remote-branch.txt"), []byte("remote\n"), 0o644); err != nil {
			t.Fatal(err)
		}
		runTestGit(t, git, peer, "add", "remote-branch.txt")
		runTestGit(t, git, peer, "-c", "user.email=test@example.invalid", "-c", "user.name=test", "commit", "-q", "-m", "remote diverged")
		runTestGit(t, git, peer, "push", "-q", "origin", "dev")

		res, err := ResolveFreshBase(ctx, git, local, "origin", "dev")
		if err != nil {
			t.Fatalf("ResolveFreshBase: %v", err)
		}
		if !res.Fetched || res.FromRemote || res.SHA != localDiverged {
			t.Fatalf("diverged: got %+v, want Fetched=true FromRemote=false SHA=%s", res, localDiverged)
		}
	})
}

func TestResolveFreshBaseInvalidBase(t *testing.T) {
	git := gitBin(t)
	repo := newRepo(t, git)
	if _, err := ResolveFreshBase(testCtx(t), git, repo, "origin", "nonexistent"); err == nil {
		t.Fatal("expected error for missing base branch")
	}
	if _, err := ResolveFreshBase(testCtx(t), git, repo, "origin", "--flag"); err == nil {
		t.Fatal("expected error for flag-like base branch")
	}
}
