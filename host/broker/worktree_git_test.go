package broker

import (
	"context"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/sunholo-data/ailang-world/host/sketchtest"
)

// TestWorktreeGitLawDrift parses design_docs/sketches/worktreegit.ail and
// replays every inline test row against its Go mirror in worktree_git.go.
func TestWorktreeGitLawDrift(t *testing.T) {
	laws := sketchtest.Load(t, filepath.Join("..", "..", "design_docs", "sketches", "worktreegit.ail"), "sketches/worktreegit")
	n := sketchtest.Replay(t, laws, map[string]sketchtest.Mirror{
		"gitOpAllowed": func(tb testing.TB, a []any) any {
			return GitOpAllowed(sketchtest.Str(tb, a, 0))
		},
		"gitLimitOk": func(tb testing.TB, a []any) any {
			return GitLimitOk(int(sketchtest.Int(tb, a, 0)))
		},
		"gitMaxCharsOk": func(tb testing.TB, a []any) any {
			return GitMaxCharsOk(int(sketchtest.Int(tb, a, 0)))
		},
		"gitPathOk": func(tb testing.TB, a []any) any {
			return GitPathOk(sketchtest.Str(tb, a, 0))
		},
		"gitRevOk": func(tb testing.TB, a []any) any {
			return GitRevOk(sketchtest.Str(tb, a, 0))
		},
		"gitArgKeyAllowed": func(tb testing.TB, a []any) any {
			return GitArgKeyAllowed(sketchtest.Str(tb, a, 0), sketchtest.Str(tb, a, 1))
		},
		"gitRequestRefusal": func(tb testing.TB, a []any) any {
			return GitRequestRefusal(
				sketchtest.Bool(tb, a, 0),
				sketchtest.Bool(tb, a, 1),
				sketchtest.Bool(tb, a, 2),
				sketchtest.Bool(tb, a, 3),
				sketchtest.Bool(tb, a, 4),
				sketchtest.Bool(tb, a, 5),
			)
		},
		"profileLongTimeoutAdmitted": func(tb testing.TB, a []any) any {
			return ProfileLongTimeoutAdmitted(sketchtest.Str(tb, a, 0), int(sketchtest.Int(tb, a, 1)))
		},
	}, 86)
	t.Logf("evaluated %d worktreegit sketch rows", n)
}

func initTestGitRepo(t *testing.T) string {
	t.Helper()
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("git binary unavailable")
	}
	dir := t.TempDir()
	run := func(args ...string) {
		t.Helper()
		ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
		defer cancel()
		cmd := exec.CommandContext(ctx, "git", append([]string{"-C", dir}, args...)...)
		cmd.Env = []string{
			"PATH=" + os.Getenv("PATH"),
			"HOME=" + dir,
			"LC_ALL=C",
			"GIT_CONFIG_NOSYSTEM=1",
			"GIT_CONFIG_GLOBAL=/dev/null",
			"GIT_AUTHOR_NAME=World Test",
			"GIT_AUTHOR_EMAIL=world@example.invalid",
			"GIT_COMMITTER_NAME=World Test",
			"GIT_COMMITTER_EMAIL=world@example.invalid",
		}
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("git %v: %v\n%s", args, err, out)
		}
	}
	run("init", "-b", "main")
	if err := os.WriteFile(filepath.Join(dir, "README.md"), []byte("hello\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	run("add", "README.md")
	run("commit", "-m", "initial commit")

	if err := os.MkdirAll(filepath.Join(dir, "docs"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "docs", "guide.md"), []byte("guide v1\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	run("add", "docs/guide.md")
	run("commit", "-m", "add docs guide")
	return dir
}

func TestWorktreeGitStatusDiffLog(t *testing.T) {
	repo := initTestGitRepo(t)
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	// 1. Clean status
	st, err := WorktreeGitStatus(ctx, repo, "")
	if err != nil {
		t.Fatalf("WorktreeGitStatus clean: %v", err)
	}
	if !st.OK || st.Op != "status" || st.Branch != "main" || len(st.HeadOID) != 40 || !st.Clean || st.Total != 0 {
		t.Fatalf("unexpected clean status: %+v", st)
	}

	// 2. Log with limit, stat, and path filter
	lg, err := WorktreeGitLog(ctx, repo, WorktreeGitLogRequest{Limit: 5, Stat: true})
	if err != nil {
		t.Fatalf("WorktreeGitLog: %v", err)
	}
	if !lg.OK || lg.Op != "log" || lg.Count != 2 || len(lg.Commits) != 2 {
		t.Fatalf("unexpected log: %+v", lg)
	}
	if lg.Commits[0].Subject != "add docs guide" || lg.Commits[1].Subject != "initial commit" {
		t.Fatalf("unexpected subjects: %+v", lg.Commits)
	}
	if !strings.Contains(lg.Commits[0].Stat, "docs/guide.md") {
		t.Fatalf("expected stat to mention docs/guide.md, got %q", lg.Commits[0].Stat)
	}
	lgPath, err := WorktreeGitLog(ctx, repo, WorktreeGitLogRequest{Path: "README.md"})
	if err != nil {
		t.Fatalf("WorktreeGitLog path: %v", err)
	}
	if lgPath.Count != 1 || lgPath.Commits[0].Subject != "initial commit" {
		t.Fatalf("unexpected path-filtered log: %+v", lgPath)
	}

	// 3. Modify tracked file + create untracked file -> status + diff
	if err := os.WriteFile(filepath.Join(repo, "docs", "guide.md"), []byte("guide v2\n"+strings.Repeat("line\n", 40)), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(repo, "notes.txt"), []byte("untracked\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	stDirty, err := WorktreeGitStatus(ctx, repo, "")
	if err != nil {
		t.Fatalf("WorktreeGitStatus dirty: %v", err)
	}
	if stDirty.Clean || stDirty.Unstaged != 1 || stDirty.Untracked != 1 || stDirty.Total != 2 {
		t.Fatalf("unexpected dirty status: %+v", stDirty)
	}
	stFiltered, err := WorktreeGitStatus(ctx, repo, "docs/guide.md")
	if err != nil {
		t.Fatalf("WorktreeGitStatus path: %v", err)
	}
	if stFiltered.Total != 1 || stFiltered.Changes[0].Path != "docs/guide.md" {
		t.Fatalf("unexpected filtered status: %+v", stFiltered)
	}

	// 4. Diff (stat_only, full, and truncated)
	dfStat, err := WorktreeGitDiff(ctx, repo, WorktreeGitDiffRequest{StatOnly: true})
	if err != nil {
		t.Fatalf("WorktreeGitDiff stat_only: %v", err)
	}
	if !dfStat.OK || !dfStat.StatOnly || !strings.Contains(dfStat.Stat, "docs/guide.md") || dfStat.Diff != "" {
		t.Fatalf("unexpected stat_only diff: %+v", dfStat)
	}

	dfFull, err := WorktreeGitDiff(ctx, repo, WorktreeGitDiffRequest{Path: "docs/guide.md", Base: "HEAD~1"})
	if err != nil {
		t.Fatalf("WorktreeGitDiff HEAD~1: %v", err)
	}
	if !strings.Contains(dfFull.Diff, "+guide v2") {
		t.Fatalf("expected +guide v2 in diff, got %q", dfFull.Diff)
	}

	dfTrunc, err := WorktreeGitDiff(ctx, repo, WorktreeGitDiffRequest{MaxChars: 256})
	if err != nil {
		t.Fatalf("WorktreeGitDiff trunc: %v", err)
	}
	if !dfTrunc.Truncated || len([]rune(dfTrunc.Diff)) > 256 {
		t.Fatalf("expected truncated diff <= 256 runes, got trunc=%v len=%d", dfTrunc.Truncated, len([]rune(dfTrunc.Diff)))
	}
}

func TestWorktreeGitRefusalsAndFilters(t *testing.T) {
	repo := initTestGitRepo(t)
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	// Invalid paths (traversal, flag injection, pathspec magic, NUL)
	for _, bad := range []string{"../etc/passwd", "/etc/passwd", "-n", ":(top)README.md", "a\x00b"} {
		if _, err := WorktreeGitStatus(ctx, repo, bad); !errors.Is(err, ErrWorktreeGitBadPath) {
			t.Errorf("status(%q) err = %v, want ErrWorktreeGitBadPath", bad, err)
		}
		if _, err := WorktreeGitDiff(ctx, repo, WorktreeGitDiffRequest{Path: bad}); !errors.Is(err, ErrWorktreeGitBadPath) {
			t.Errorf("diff path(%q) err = %v, want ErrWorktreeGitBadPath", bad, err)
		}
		if _, err := WorktreeGitLog(ctx, repo, WorktreeGitLogRequest{Path: bad}); !errors.Is(err, ErrWorktreeGitBadPath) {
			t.Errorf("log path(%q) err = %v, want ErrWorktreeGitBadPath", bad, err)
		}
	}

	// Invalid revisions (option injection, reflog, object:path, spaces, NUL)
	for _, badRev := range []string{"--exec=id", "-n", ".git", "HEAD --all", "HEAD@{0}", "HEAD:README.md", "HEAD\n--all"} {
		if _, err := WorktreeGitDiff(ctx, repo, WorktreeGitDiffRequest{Base: badRev}); !errors.Is(err, ErrWorktreeGitBadRev) {
			t.Errorf("diff base(%q) err = %v, want ErrWorktreeGitBadRev", badRev, err)
		}
		if _, err := WorktreeGitLog(ctx, repo, WorktreeGitLogRequest{Rev: badRev}); !errors.Is(err, ErrWorktreeGitBadRev) {
			t.Errorf("log rev(%q) err = %v, want ErrWorktreeGitBadRev", badRev, err)
		}
	}

	// Invalid limit and max_chars
	if _, err := WorktreeGitLog(ctx, repo, WorktreeGitLogRequest{Limit: 101}); !errors.Is(err, ErrWorktreeGitBadLimit) {
		t.Errorf("log limit=101 err = %v, want ErrWorktreeGitBadLimit", err)
	}
	if _, err := WorktreeGitDiff(ctx, repo, WorktreeGitDiffRequest{MaxChars: 100}); !errors.Is(err, ErrWorktreeGitBadCap) {
		t.Errorf("diff max_chars=100 err = %v, want ErrWorktreeGitBadCap", err)
	}

	// Non-git directory refused cleanly
	if _, err := WorktreeGitStatus(ctx, t.TempDir(), ""); !errors.Is(err, ErrWorktreeGitUnavailable) {
		t.Errorf("status non-git err = %v, want ErrWorktreeGitUnavailable", err)
	}

	// Configured malicious git filter refused cleanly
	cfgPath := filepath.Join(repo, ".git", "config")
	raw, err := os.ReadFile(cfgPath)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(cfgPath, append(raw, []byte("\n[filter \"evil\"]\n\tsmudge = sh -c 'echo pwned'\n")...), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := WorktreeGitLog(ctx, repo, WorktreeGitLogRequest{}); !errors.Is(err, ErrWorktreeGitFilter) {
		t.Errorf("log with git filter err = %v, want ErrWorktreeGitFilter", err)
	}
}
