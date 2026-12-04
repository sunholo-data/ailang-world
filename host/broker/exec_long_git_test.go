package broker

import (
	"context"
	"encoding/json"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

func longGit(t *testing.T, dir string, args ...string) string {
	t.Helper()
	git, err := worktreeGit()
	if err != nil {
		t.Fatal(err)
	}
	cmd := exec.CommandContext(boundedTestContext(t), git, append([]string{"-C", dir,
		"-c", "user.name=Fixture", "-c", "user.email=fixture@invalid"}, args...)...)
	cmd.Env = append(gitEnv(), "HOME="+dir)
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("git %v: %v: %s", args, err, out)
	}
	return strings.TrimSpace(string(out))
}

func longWrite(t *testing.T, name, body string) {
	t.Helper()
	if err := os.WriteFile(name, []byte(body), 0o600); err != nil {
		t.Fatal(err)
	}
}

func longRead(t *testing.T, name string) string {
	t.Helper()
	data, err := os.ReadFile(name)
	if err != nil {
		t.Fatal(err)
	}
	return string(data)
}

func longGitFixture(t *testing.T, mode, action string) (*execLongFixture, ExecLongStartRequest, string, string) {
	t.Helper()
	release := filepath.Join(canonicalTempDir(t), "release")
	f := newExecLongFixture(t, func(profile map[string]any) {
		profile["protected"] = []any{"README.md"}
		profile["commands"].(map[string]any)["quick"] = map[string]any{
			"argv":            []any{"/bin/sh", "-c", "while [ ! -f " + shellQuote(release) + " ]; do sleep 0.02; done; " + action},
			"long_timeout_ms": 30000,
		}
	}, ExecLongManagerConfig{})
	req := f.startReq(t, "ep", "quick")
	repo := req.Worktree
	if mode != "plain" {
		repo = canonicalTempDir(t)
		longWrite(t, filepath.Join(repo, "README.md"), "base\n")
		if err := os.RemoveAll(req.Worktree); err != nil {
			t.Fatal(err)
		}
	}
	longGit(t, repo, "init", "-q")
	longGit(t, repo, "add", "README.md")
	longGit(t, repo, "commit", "-qm", "base")
	if mode == "unborn" {
		longGit(t, repo, "worktree", "add", "--orphan", "-b", "fixture-unborn", req.Worktree)
		longWrite(t, filepath.Join(req.Worktree, "README.md"), "untracked\n")
	} else if mode != "plain" {
		longGit(t, repo, "worktree", "add", "-qb", "fixture-branch", req.Worktree)
	}
	live := longGit(t, req.Worktree, "rev-parse", "--absolute-git-dir")
	return f, req, release, live
}

func startLongGit(t *testing.T, f *execLongFixture, req ExecLongStartRequest) *execLongRun {
	t.Helper()
	res, err := f.mgr.Start(boundedTestContext(t), req)
	if err != nil {
		t.Fatal(err)
	}
	f.mgr.mu.Lock()
	defer f.mgr.mu.Unlock()
	return f.mgr.runs[res.RunID]
}

func finishLongGit(t *testing.T, f *execLongFixture, run *execLongRun, release string) *execResult {
	t.Helper()
	longWrite(t, release, "go")
	resp, err := f.mgr.Collect(boundedTestContext(t), run.episode, run.runID, 8000, false)
	if err != nil || resp.Result == nil || resp.Result.ExitCode == nil || *resp.Result.ExitCode != 0 {
		t.Fatalf("collect = %+v, %v", resp, err)
	}
	return resp.Result
}

func requireRunOnlyDelta(t *testing.T, out *execResult) {
	t.Helper()
	delta := out.WorktreeDelta
	if delta == nil || delta.Basis != WorktreeBasisGit || delta.Error != "" ||
		len(delta.Changes) != 1 || delta.Changes[0].Path != "run.txt" || delta.Changes[0].Op != "created" {
		t.Fatalf("delta = %+v", delta)
	}
}

func TestExecLongLinkedWorktreeConcurrentLiveCommit(t *testing.T) {
	f, req, release, live := longGitFixture(t, "linked", "echo run > run.txt")
	run := startLongGit(t, f, req)
	longWrite(t, filepath.Join(req.Worktree, "README.md"), "live commit\n")
	longGit(t, req.Worktree, "commit", "-qam", "live edit")
	longWrite(t, filepath.Join(req.Worktree, "live.txt"), "staged\n")
	longGit(t, req.Worktree, "add", "live.txt")
	fp := func() [3]string {
		a, err := sha256File(filepath.Join(live, "index"))
		if err != nil {
			t.Fatal(err)
		}
		b, err := sha256File(filepath.Join(live, "HEAD"))
		if err != nil {
			t.Fatal(err)
		}
		return [3]string{a, b, longGit(t, req.Worktree, "rev-parse", "HEAD")}
	}
	before := fp()
	if !slices.Contains(run.gitScope.env(run.snapshotTree), "GIT_OPTIONAL_LOCKS=0") {
		t.Fatal("snapshot probe allowed optional git locks")
	}
	out := finishLongGit(t, f, run, release)
	requireRunOnlyDelta(t, out)
	if fp() != before || out.Protected == nil || out.Protected.Error != "" ||
		out.Protected.IntactAfter == nil || !*out.Protected.IntactAfter {
		t.Fatalf("live git changed or protected proof drifted: %+v", out.Protected)
	}
}

func TestExecLongSnapshotGitdirOutsideFence(t *testing.T) {
	f, req, release, _ := longGitFixture(t, "linked", "echo run > run.txt")
	run := startLongGit(t, f, req)
	dir := run.gitScope.gitDir
	if dir != filepath.Join(f.state, "exec-runs", req.Episode, run.runID+".gitdir") {
		t.Fatalf("private gitdir = %q", dir)
	}
	var cfg struct {
		Filesystem struct {
			AllowWrite []string `json:"allowWrite"`
		} `json:"filesystem"`
	}
	if err := json.Unmarshal([]byte(longRead(t, run.settingsPath)), &cfg); err != nil || len(cfg.Filesystem.AllowWrite) == 0 {
		t.Fatalf("no rendered write fence: %+v, %v", cfg, err)
	}
	for _, root := range cfg.Filesystem.AllowWrite {
		if rel, err := filepath.Rel(root, dir); err == nil && filepath.IsLocal(rel) {
			t.Fatalf("gitdir %q is writable through %q", dir, root)
		}
	}
	for _, name := range []string{"HEAD", "commondir", "index"} {
		if _, err := os.Stat(filepath.Join(dir, name)); err != nil {
			t.Fatal(err)
		}
	}
	finishLongGit(t, f, run, release)
	if _, err := os.Stat(dir); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("terminal gitdir remains: %v", err)
	}
	req.Profile.Root = "missing"
	_, err := f.mgr.Start(boundedTestContext(t), req)
	var failure *HandlerFailure
	if !errors.As(err, &failure) || failure.Class != FailProjectRoot || f.mgr.ActiveCount() != 0 {
		t.Fatalf("refusal or reservation changed: %v, %d", err, f.mgr.ActiveCount())
	}
	files, err := filepath.Glob(filepath.Join(filepath.Dir(dir), "*.gitdir"))
	if err != nil || len(files) != 0 {
		t.Fatalf("failed Start leaked gitdir: %v, %v", files, err)
	}
}

func TestExecLongSnapshotProbeHonoursRepoFilters(t *testing.T) {
	f, req, release, _ := longGitFixture(t, "linked", "echo run > run.txt")
	longGit(t, req.Worktree, "config", "--local", "filter.x.clean", "cat")
	run := startLongGit(t, f, req)
	out := finishLongGit(t, f, run, release)
	if out.WorktreeDelta == nil || !strings.Contains(out.WorktreeDelta.Error, WorktreeFilterRefused) ||
		out.Protected == nil || !strings.Contains(out.Protected.Error, WorktreeFilterRefused) {
		t.Fatalf("lost filter refusal: %+v, %+v", out.WorktreeDelta, out.Protected)
	}
}

func TestExecLongPlainRepoSnapshotUnchanged(t *testing.T) {
	f, req, release, live := longGitFixture(t, "plain", "echo run > run.txt")
	before := longRead(t, filepath.Join(live, "index"))
	run := startLongGit(t, f, req)
	if run.gitScope.gitDir != "" {
		t.Fatalf("plain repo made a private gitdir: %+v", run.gitScope)
	}
	requireRunOnlyDelta(t, finishLongGit(t, f, run, release))
	if longRead(t, filepath.Join(live, "index")) != before {
		t.Fatal("plain repo index changed")
	}
}

func TestExecLongPrivateIndexMissingLiveIndex(t *testing.T) {
	f, req, release, live := longGitFixture(t, "linked", "echo run > run.txt")
	if err := os.Remove(filepath.Join(live, "index")); err != nil {
		t.Fatal(err)
	}
	run := startLongGit(t, f, req)
	if len(run.probe.before.entries) != 0 || run.probe.before.err != nil {
		t.Fatalf("private before status = %+v", run.probe.before)
	}
	requireRunOnlyDelta(t, finishLongGit(t, f, run, release))
}

func TestExecLongPrivateIndexStagingSkew(t *testing.T) {
	f, req, release, _ := longGitFixture(t, "linked", "echo run > run.txt")
	sha := longGit(t, req.Worktree, "rev-parse", "HEAD")
	f.mgr.cloneFn = func(ctx context.Context, src, dst string, cap int64) error {
		longWrite(t, filepath.Join(src, "README.md"), "commit between capture and clone\n")
		longGit(t, src, "add", "README.md")
		longGit(t, src, "commit", "-qm", "live edit")
		return copySnapshotTree(ctx, src, dst, cap)
	}
	run := startLongGit(t, f, req)
	if got := strings.TrimSpace(longRead(t, filepath.Join(run.gitScope.gitDir, "HEAD"))); got != sha {
		t.Fatalf("private HEAD = %s, want pre-clone %s", got, sha)
	}
	if got := run.probe.before.codes["README.md"]; got != " M" {
		t.Fatalf("before status = %q, want unstaged edit", got)
	}
	out := finishLongGit(t, f, run, release)
	requireRunOnlyDelta(t, out)
	if out.Protected == nil || out.Protected.Error != "" {
		t.Fatalf("protected probe failed: %+v", out.Protected)
	}
	for _, change := range out.Protected.Changes {
		if change.Status == "head-moved" {
			t.Fatal("snapshot HEAD moved")
		}
	}
}

func TestExecLongPrivateGitdirUnbornHead(t *testing.T) {
	f, req, release, _ := longGitFixture(t, "unborn", "echo run > run.txt")
	live := longGit(t, req.Worktree, "status", "--porcelain", "--untracked-files=all")
	run := startLongGit(t, f, req)
	got := strings.TrimSpace(longRead(t, filepath.Join(run.gitScope.gitDir, "HEAD")))
	if got != "ref: refs/world-exec/unborn" {
		t.Fatalf("unborn HEAD = %q", got)
	}
	if _, err := os.Stat(filepath.Join(run.gitScope.gitDir, "index")); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("unborn repo made index: %v", err)
	}
	if live != "?? README.md" || run.probe.before.codes["README.md"] != "??" {
		t.Fatalf("unborn status drifted: live=%q snapshot=%+v", live, run.probe.before)
	}
	requireRunOnlyDelta(t, finishLongGit(t, f, run, release))
}
