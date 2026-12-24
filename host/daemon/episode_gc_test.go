package daemon

import (
	"bytes"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
	"time"

	"github.com/sunholo-data/ailang-world/host/store"
)

func TestRunEpisodeGCPrunesFinishedExecCacheEvenWithDirtyWorktree(t *testing.T) {
	root := t.TempDir()
	repo := filepath.Join(root, "repo")
	ws := filepath.Join(root, "world-ws")
	cacheDir := filepath.Join(root, "exec-cache")
	for _, d := range []string{repo, ws, cacheDir} {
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
			"GIT_COMMITTER_NAME=Fixture", "GIT_COMMITTER_EMAIL=fixture@example.net",
		)
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("git %v: %v\n%s", args, err, out)
		}
	}
	git(repo, "init", "-b", "main")
	if err := os.WriteFile(filepath.Join(repo, "README.md"), []byte("hello\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	git(repo, "add", "README.md")
	git(repo, "commit", "-m", "base")

	addDirtyWorktree := func(ep string) string {
		t.Helper()
		wt := filepath.Join(ws, ep)
		git(repo, "worktree", "add", "-b", "world/"+ep, wt, "main")
		if err := os.WriteFile(filepath.Join(wt, "wip.txt"), []byte("dirty\n"), 0o600); err != nil {
			t.Fatal(err)
		}
		return wt
	}

	makeExecCache := func(ep string, payloadSize int, modTime time.Time) string {
		t.Helper()
		dir := filepath.Join(cacheDir, ep)
		if err := os.MkdirAll(dir, 0o700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(dir, "gocache.bin"), bytes.Repeat([]byte("a"), payloadSize), 0o600); err != nil {
			t.Fatal(err)
		}
		if err := os.Chtimes(dir, modTime, modTime); err != nil {
			t.Fatal(err)
		}
		return dir
	}

	now := time.Unix(1_700_000_000, 0)
	staleTime := now.Add(-2 * time.Hour)
	recentTime := now.Add(-20 * time.Minute)
	oldWTTime := now.Add(-100 * time.Hour)

	creds := filepath.Join(root, "credentials.db")
	c, err := store.OpenCredentials(creds)
	if err != nil {
		t.Fatal(err)
	}
	ctx := boundedTestContext(t)

	// 1. Finished episode (expired session) with dirty worktree + exec-cache older than 1h.
	//    Worktree MUST be skipped (dirty); exec-cache MUST be removed and bytes reclaimed.
	dirtyWT := addDirtyWorktree("ep-finished-dirty")
	if err := os.Chtimes(dirtyWT, oldWTTime, oldWTTime); err != nil {
		t.Fatal(err)
	}
	dirtyCache := makeExecCache("ep-finished-dirty", 4096, staleTime)
	if err := c.MintSession(ctx, store.SessionRow{
		CredentialID: "cred-expired-1",
		EpisodeID:    "ep-finished-dirty",
		GrantsJSON:   "[]",
		CreatedAt:    now.Add(-4 * time.Hour).Unix(),
		ExpiresAt:    now.Add(-1 * time.Hour).Unix(), // expired
	}); err != nil {
		t.Fatal(err)
	}

	// 2. Active episode (live session in credentials.db) with dirty worktree + old exec-cache.
	//    BOTH worktree and exec-cache MUST be skipped.
	liveWT := addDirtyWorktree("ep-live-db")
	if err := os.Chtimes(liveWT, oldWTTime, oldWTTime); err != nil {
		t.Fatal(err)
	}
	liveCache := makeExecCache("ep-live-db", 2048, staleTime)
	if err := c.MintSession(ctx, store.SessionRow{
		CredentialID: "cred-live-1",
		EpisodeID:    "ep-live-db",
		GrantsJSON:   "[]",
		CreatedAt:    now.Add(-3 * time.Hour).Unix(),
		ExpiresAt:    now.Add(2 * time.Hour).Unix(), // still live
	}); err != nil {
		t.Fatal(err)
	}

	// 3. Active episode via in-memory IsActive hook (even without credentials.db session).
	//    BOTH worktree and exec-cache MUST be skipped.
	memActiveWT := addDirtyWorktree("ep-live-mem")
	if err := os.Chtimes(memActiveWT, oldWTTime, oldWTTime); err != nil {
		t.Fatal(err)
	}
	memActiveCache := makeExecCache("ep-live-mem", 2048, staleTime)

	// 4. Finished episode with dirty worktree + recent exec-cache (<1h grace period).
	//    BOTH worktree and exec-cache MUST be skipped.
	recentWT := addDirtyWorktree("ep-recent-dirty")
	if err := os.Chtimes(recentWT, oldWTTime, oldWTTime); err != nil {
		t.Fatal(err)
	}
	recentCache := makeExecCache("ep-recent-dirty", 1024, recentTime)

	if err := c.Close(); err != nil {
		t.Fatal(err)
	}

	// Fail-closed check: missing CredentialsPath must NOT delete exec-cache when worktree exists.
	failClosedRep := RunEpisodeGC(ctx, EpisodeGCOptions{
		WorkspaceRoot:   ws,
		ExecCacheDir:    cacheDir,
		OlderThan:       72 * time.Hour,
		Now:             now,
		CredentialsPath: "",
	})
	if len(failClosedRep.Removed) != 0 {
		t.Fatalf("fail-closed GC removed items without credentials.db: %+v", failClosedRep)
	}
	if _, err := os.Stat(dirtyCache); err != nil {
		t.Fatalf("fail-closed GC deleted dirtyCache: %v", err)
	}

	// Real GC pass with credentials.db + IsActive.
	rep := RunEpisodeGC(ctx, EpisodeGCOptions{
		WorkspaceRoot:   ws,
		ExecCacheDir:    cacheDir,
		OlderThan:       72 * time.Hour,
		Now:             now,
		CredentialsPath: creds,
		IsActive:        func(ep string) bool { return ep == "ep-live-mem" },
	})

	if len(rep.Removed) != 1 {
		t.Fatalf("want exactly 1 removed item (ep-finished-dirty exec-cache), got %+v", rep)
	}
	if rep.Removed[0].Kind != "exec-cache" || rep.Removed[0].Name != "ep-finished-dirty" {
		t.Fatalf("unexpected removed item: %+v", rep.Removed[0])
	}
	if rep.ReclaimedBytes != 4096 {
		t.Fatalf("reclaimed bytes = %d, want 4096", rep.ReclaimedBytes)
	}

	// Verify filesystem state.
	if _, err := os.Stat(dirtyCache); !errors.Is(err, os.ErrNotExist) {
		t.Errorf("ep-finished-dirty exec-cache still exists: %v", err)
	}
	for _, keep := range []struct {
		label string
		path  string
	}{
		{"ep-finished-dirty worktree", dirtyWT},
		{"ep-live-db worktree", liveWT},
		{"ep-live-db exec-cache", liveCache},
		{"ep-live-mem worktree", memActiveWT},
		{"ep-live-mem exec-cache", memActiveCache},
		{"ep-recent-dirty worktree", recentWT},
		{"ep-recent-dirty exec-cache", recentCache},
	} {
		if _, err := os.Stat(keep.path); err != nil {
			t.Errorf("%s was unexpectedly removed: %v", keep.label, err)
		}
	}

	// Verify skipped items include both worktree and exec-cache for active episodes.
	skipped := map[string]string{}
	for _, it := range rep.Skipped {
		skipped[it.Kind+":"+it.Name] = it.Reason
	}
	for _, want := range []struct {
		key    string
		reason string
	}{
		{"worktree:ep-finished-dirty", "dirty worktree (uncommitted or untracked files)"},
		{"worktree:ep-live-db", "dirty worktree (uncommitted or untracked files)"},
		{"exec-cache:ep-live-db", "active session"},
		{"worktree:ep-live-mem", "active session"},
		{"exec-cache:ep-live-mem", "active session"},
		{"worktree:ep-recent-dirty", "dirty worktree (uncommitted or untracked files)"},
	} {
		if got, ok := skipped[want.key]; !ok || got != want.reason {
			t.Errorf("skipped[%q] = %q (present=%v), want %q", want.key, got, ok, want.reason)
		}
	}
	if _, ok := skipped["exec-cache:ep-recent-dirty"]; !ok {
		t.Errorf("expected exec-cache:ep-recent-dirty in skipped, got %+v", rep.Skipped)
	}
}
