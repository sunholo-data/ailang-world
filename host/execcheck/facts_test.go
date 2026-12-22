package execcheck

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
	"testing"
	"time"

	"github.com/sunholo-data/ailang-world/host/worktree"
)

func putFile(t *testing.T, path, contents string, mode os.FileMode) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(contents), mode); err != nil {
		t.Fatal(err)
	}
}

func gitOut(t *testing.T, repo string, args ...string) string {
	t.Helper()
	out, err := worktree.Output(t.Context(), "git", append([]string{"-C", repo}, args...))
	if err != nil {
		t.Fatal(err)
	}
	return strings.TrimSpace(out)
}

func gitRepo(t *testing.T) string {
	t.Helper()
	t.Setenv("HOME", t.TempDir())
	repo := t.TempDir()
	gitOut(t, repo, "init", "-q", "-b", "main")
	putFile(t, filepath.Join(repo, "scripts/run"), "tracked", 0600)
	putFile(t, filepath.Join(repo, ".gitignore"), ".venv/\n", 0600)
	gitOut(t, repo, "add", "scripts/run", ".gitignore")
	gitOut(t, repo, "-c", "user.name=test", "-c", "user.email=test@example.invalid", "-c", "commit.gpgsign=false", "-c", "core.hooksPath="+t.TempDir(), "commit", "-qm", "fixture")
	putFile(t, filepath.Join(repo, ".venv/bin/python"), "ignored", 0600)
	gitOut(t, repo, "--no-lazy-fetch", "ls-tree", "HEAD")
	return repo
}

func TestFactsTree(t *testing.T) {
	repo := gitRepo(t)
	for _, base := range []string{"main", "absent"} {
		rows := []*fact{{path: "scripts/run"}, {path: ".venv/bin/python"}, {path: "scripts/absent"}}
		if err := fillTree(t.Context(), repo, base, rows); err != nil {
			t.Fatal(err)
		}
		for i, row := range rows {
			if base == "main" && (!row.known || row.inBaseTree != (i == 0) || row.inCheckout != (i < 2)) || base == "absent" && row.known {
				t.Errorf("%s: %+v", base, row)
			}
		}
	}
	t.Run("dir-and-child", func(t *testing.T) {
		rows := []*fact{{path: "scripts"}, {path: "scripts/run"}, {path: "scripts/absent"}}
		if err := fillTree(t.Context(), repo, "main", rows); err != nil {
			t.Fatal(err)
		}
		for i, row := range rows {
			if !row.known || row.inBaseTree != (i < 2) || row.inCheckout != (i < 2) {
				t.Errorf("%+v", row)
			}
		}
	})
}

func TestFactsCancelled(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	dir := t.TempDir()
	pidfile := filepath.Join(dir, "pid")
	gate := filepath.Join(dir, "gate")
	putFile(t, filepath.Join(dir, "git"), "#!/bin/sh\n[ -e '"+gate+"' ] || exit 0\necho $$ > '"+pidfile+"'\nexec /bin/sleep 20\n", 0700)
	t.Setenv("PATH", dir+":"+os.Getenv("PATH"))
	if _, err := worktree.Output(t.Context(), "git", nil); err != nil {
		t.Fatal(err)
	}
	putFile(t, gate, "", 0600)
	row := &fact{path: "scripts/run"}
	ctx, cancel := context.WithTimeout(t.Context(), 2*time.Second)
	defer cancel()
	start := time.Now()
	err := fillTree(ctx, dir, "main", []*fact{row})
	if elapsed := time.Since(start); elapsed >= 6*time.Second {
		t.Errorf("elapsed %v exceeds 6s", elapsed)
	}
	if !errors.Is(err, context.DeadlineExceeded) || row.known {
		t.Errorf("%+v %v", row, err)
	}
	data, err := os.ReadFile(pidfile)
	if err != nil {
		t.Fatal(err)
	}
	pid, err := strconv.Atoi(strings.TrimSpace(string(data)))
	if err != nil || pid <= 0 {
		t.Fatal("invalid pid", err)
	}
	if err := syscall.Kill(pid, 0); err != syscall.ESRCH {
		t.Errorf("git still exists: %v", err)
	}
	if err := os.Remove(pidfile); err != nil {
		t.Fatal(err)
	}
	cancel()
	if err := fillTree(ctx, dir, "main", []*fact{row}); err == nil || row.known {
		t.Errorf("pre-cancelled: %+v %v", row, err)
	}
	if _, err := os.Stat(pidfile); !os.IsNotExist(err) {
		t.Fatal("pre-cancelled git ran", err)
	}
}

func TestFactsNoLazyFetch(t *testing.T) {
	repo := gitRepo(t)
	gitOut(t, repo, "config", "extensions.partialClone", "origin")
	gitOut(t, repo, "config", "remote.origin.promisor", "true")
	gitOut(t, repo, "config", "remote.origin.url", "probe::local")
	gitOut(t, repo, "config", "protocol.probe.allow", "always")
	dir := t.TempDir()
	marker := filepath.Join(dir, "called")
	putFile(t, filepath.Join(dir, "git-remote-probe"), "#!/bin/sh\ntouch '"+marker+"'\nexit 1\n", 0700)
	t.Setenv("PATH", dir+":"+os.Getenv("PATH"))
	hash := gitOut(t, repo, "rev-parse", "HEAD:scripts")
	if err := os.Remove(filepath.Join(repo, ".git/objects", hash[:2], hash[2:])); err != nil {
		t.Fatal(err)
	}
	if _, err := worktree.Output(t.Context(), "git", []string{"--literal-pathspecs", "-C", repo, "ls-tree", "-t", "-z", "--name-only", "refs/heads/main", "--", "scripts/run"}); err == nil {
		t.Fatal("flagless control succeeded")
	}
	if err := os.Remove(marker); err != nil {
		t.Fatal("flagless control did not invoke helper", err)
	}
	row := &fact{path: "scripts/run"}
	if err := fillTree(t.Context(), repo, "main", []*fact{row}); err != nil || row.known {
		t.Errorf("%+v %v", row, err)
	}
	if _, err := os.Stat(marker); !os.IsNotExist(err) {
		t.Fatal("remote helper invoked", err)
	}
}

func TestPathHopsCap(t *testing.T) {
	home, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	t.Setenv("HOME", home)
	putFile(t, filepath.Join(home, "0"), "end", 0600)
	for i := 1; i <= 41; i++ {
		makeLink(t, strconv.Itoa(i-1), filepath.Join(home, strconv.Itoa(i)))
	}
	if hops, err := PathHops(filepath.Join(home, "40")); err != nil || len(hops) != 41 || hops[len(hops)-1] != filepath.Join(home, "0") {
		t.Fatalf("40 links: %v %v", hops, err)
	}
	// Check the over-cap finite chain first so a removed cap fails before the loop.
	if _, err := PathHops(filepath.Join(home, "41")); err == nil || !strings.Contains(err.Error(), "too many symlinks") {
		t.Fatalf("41 links: %v", err)
	}
	makeLink(t, "loop", filepath.Join(home, "loop"))
	if _, err := PathHops(filepath.Join(home, "loop")); err == nil || !strings.Contains(err.Error(), "too many symlinks") {
		t.Fatalf("loop: %v", err)
	}
}
