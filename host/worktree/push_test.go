package worktree

import (
	"context"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/sunholo-data/ailang-world/host/childenv"
)

func TestPushLocalNeverForces(t *testing.T) {
	git, err := exec.LookPath("git")
	if err != nil {
		t.Skip("git unavailable")
	}
	ctx := context.Background()
	root := t.TempDir()
	repo, remote := filepath.Join(root, "repo"), filepath.Join(root, "remote.git")
	query := func(args ...string) string {
		t.Helper()
		out, err := Output(ctx, git, args)
		if err != nil {
			t.Fatal(err)
		}
		return strings.TrimSpace(out)
	}
	query("init", "-q", repo)
	query("init", "--bare", "-q", remote)
	query("-C", repo, "config", "user.name", "Fixture")
	query("-C", repo, "config", "user.email", "fixture@example.invalid")
	query("-C", repo, "config", "commit.gpgsign", "false")
	query("-C", repo, "-c", "user.name=Fixture", "-c", "user.email=fixture@invalid", "commit", "--allow-empty", "-qm", "base")
	base := query("-C", repo, "rev-parse", "HEAD")
	query("-C", repo, "-c", "user.name=Fixture", "-c", "user.email=fixture@invalid", "commit", "--allow-empty", "-qm", "remote tip")
	tip := query("-C", repo, "rev-parse", "HEAD")
	if err := Push(ctx, git, repo, remote, tip, "world/ep1"); err != nil {
		t.Fatal(err)
	}
	query("-C", repo, "reset", "--hard", base)
	if err := os.WriteFile(filepath.Join(repo, "different"), []byte("local branch"), 0o600); err != nil {
		t.Fatal(err)
	}
	query("-C", repo, "add", "different")
	query("-C", repo, "-c", "user.name=Fixture", "-c", "user.email=fixture@invalid", "commit", "-qm", "diverged")
	sha := query("-C", repo, "rev-parse", "HEAD")
	if err := Push(ctx, git, repo, remote, sha, "world/ep1"); err == nil {
		t.Fatal("non-fast-forward push succeeded")
	}
	if got := query("--git-dir", remote, "rev-parse", "refs/heads/world/ep1"); got != tip {
		t.Fatal("remote was forced")
	}
	for _, branch := range []string{"+main", "-f", "a:b"} {
		if err := Push(ctx, git, repo, remote, sha, branch); err == nil {
			t.Fatal("accepted unsafe branch")
		}
	}
}

// Row 243 V4 S11 M1: the operator runner's push is Push with leading config and RunIsolated's
// scrubbed environment: the config is applied, the push is still non-force, and the same
// destination validation refuses before any Git runs.
func TestPushIsolatedAppliesConfigAndNeverForces(t *testing.T) {
	git, err := exec.LookPath("git")
	if err != nil {
		t.Skip("git unavailable")
	}
	ctx := context.Background()
	root := t.TempDir()
	repo, remote := filepath.Join(root, "repo"), filepath.Join(root, "remote.git")
	query := func(args ...string) string {
		t.Helper()
		out, err := Output(ctx, git, args)
		if err != nil {
			t.Fatal(err)
		}
		return strings.TrimSpace(out)
	}
	query("init", "-q", repo)
	query("init", "--bare", "-q", remote)
	query("-C", repo, "config", "user.name", "Fixture")
	query("-C", repo, "config", "user.email", "fixture@example.invalid")
	query("-C", repo, "-c", "user.name=Fixture", "-c", "user.email=fixture@invalid", "commit", "--allow-empty", "-qm", "base")
	base := query("-C", repo, "rev-parse", "HEAD")
	query("-C", repo, "-c", "user.name=Fixture", "-c", "user.email=fixture@invalid", "commit", "--allow-empty", "-qm", "tip")
	tip := query("-C", repo, "rev-parse", "HEAD")
	env := []string{"HOME=" + root, "PATH=" + os.Getenv("PATH"), "GIT_CONFIG_NOSYSTEM=1", "GIT_CONFIG_GLOBAL=/dev/null"}
	if err := PushIsolated(ctx, git, []string{"-c", "protocol.file.allow=never"}, env, repo, remote, tip, "world/ep1"); err == nil {
		t.Fatal("the leading config was not applied")
	}
	if err := PushIsolated(ctx, git, nil, env, repo, remote, tip, "world/ep1"); err != nil {
		t.Fatal(err)
	}
	if err := PushIsolated(ctx, git, nil, env, repo, remote, base, "world/ep1"); err == nil ||
		query("--git-dir", remote, "rev-parse", "refs/heads/world/ep1") != tip {
		t.Fatal("a non-fast-forward isolated push moved the remote")
	}
	for _, branch := range []string{"+main", "-f", "a:b"} {
		if err := PushIsolated(ctx, git, nil, env, repo, remote, tip, branch); err == nil || !strings.Contains(err.Error(), "invalid push destination") {
			t.Fatalf("accepted unsafe branch %q: %v", branch, err)
		}
	}
}

func TestPushIsolatedPassesAllowlistedEnv(t *testing.T) {
	ctx := context.Background()
	dir := t.TempDir()
	git := filepath.Join(dir, "git")
	log := git + ".env"
	script := `#!/bin/sh
printf '%s\n' "${HOME-}" "${PATH-}" "${GIT_TERMINAL_PROMPT-}" "${SSH_AUTH_SOCK-}" "${GIT_SSH_COMMAND-}" "${` + childenv.CredentialVariable + `-}" >> "${0}.env"
`
	if err := os.WriteFile(git, []byte(script), 0o700); err != nil {
		t.Fatal(err)
	}
	path := dir + ":/usr/bin:/bin"
	socket := filepath.Join(dir, "fixture.sock")
	const ssh = "/usr/bin/ssh -o BatchMode=yes"
	env := []string{"HOME=" + dir, "PATH=" + path, "GIT_TERMINAL_PROMPT=0",
		"SSH_AUTH_SOCK=" + socket, "GIT_SSH_COMMAND=" + ssh, childenv.CredentialVariable + "=fixture-only"}
	t.Setenv(childenv.CredentialVariable, "ambient-fixture-only")
	sha := strings.Repeat("a", 40)
	if err := PushIsolated(ctx, git, nil, env, dir, "/fixture.git", sha, "world/ep1"); err != nil {
		t.Fatal(err)
	}
	want := strings.Join([]string{dir, path, "0", socket, ssh, "", ""}, "\n")
	got, err := os.ReadFile(log)
	if err != nil || string(got) != want {
		t.Fatalf("push child did not receive the scrubbed allowlist: %q (%v)", got, err)
	}
	if err := PushIsolated(ctx, git, nil, env, dir, "/fixture.git", sha, "+world/ep1"); err == nil ||
		!strings.Contains(err.Error(), "invalid push destination") {
		t.Fatalf("unsafe destination: %v", err)
	}
	after, err := os.ReadFile(log)
	if err != nil || string(after) != string(got) {
		t.Fatalf("refusal changed the child log: %q (%v)", after, err)
	}
}

func TestPushIsolatedDefinitiveRejection(t *testing.T) {
	git, err := exec.LookPath("git")
	if err != nil {
		t.Skip("git unavailable")
	}
	ctx := context.Background()
	root := t.TempDir()
	repo, remote := filepath.Join(root, "repo"), filepath.Join(root, "remote.git")
	env := []string{"HOME=" + root, "PATH=" + os.Getenv("PATH"), "GIT_CONFIG_NOSYSTEM=1", "GIT_CONFIG_GLOBAL=/dev/null"}
	query := func(args ...string) string {
		t.Helper()
		out, err := RunIsolated(ctx, git, args, env, nil)
		if err != nil {
			t.Fatal(err)
		}
		return strings.TrimSpace(out)
	}
	query("init", "-q", repo)
	query("init", "--bare", "-q", remote)
	query("-C", repo, "-c", "user.name=Fixture", "-c", "user.email=fixture@invalid", "commit", "--allow-empty", "-qm", "base")
	base := query("-C", repo, "rev-parse", "HEAD")
	query("-C", repo, "-c", "user.name=Fixture", "-c", "user.email=fixture@invalid", "commit", "--allow-empty", "-qm", "tip")
	tip := query("-C", repo, "rev-parse", "HEAD")
	const branch = "world/rejection"
	query("-C", repo, "push", "-q", remote, tip+":refs/heads/"+branch, tip+":refs/heads/another")
	refs := func() string { return query("--git-dir="+remote, "for-each-ref", "--format=%(refname) %(objectname)") }
	before := refs()
	assert := func(t *testing.T, ctx context.Context, tool, dest, sha, diagnostic string, rejected bool) {
		t.Helper()
		err := PushIsolated(ctx, tool, nil, env, repo, dest, sha, branch)
		if err == nil || !strings.Contains(err.Error(), diagnostic) || errors.Is(err, ErrPushRejected) != rejected {
			t.Fatalf("want rejection=%v and diagnostic %q, got %v", rejected, diagnostic, err)
		}
		if refs() != before || query("-C", repo, "rev-parse", "HEAD") != tip {
			t.Fatal("refusal moved a local or bare-remote ref")
		}
	}
	wrapper := func(t *testing.T, script string) string {
		t.Helper()
		path := filepath.Join(t.TempDir(), "git")
		if err := os.WriteFile(path, []byte("#!/bin/sh\n"+script+"\n"), 0700); err != nil {
			t.Fatal(err)
		}
		return path
	}
	gitWord := strconv.Quote(git)
	t.Run("non-fast-forward", func(t *testing.T) {
		assert(t, ctx, git, remote, base, "(non-fast-forward)", true)
	})
	t.Run("wrong-exit", func(t *testing.T) {
		tool := wrapper(t, gitWord+` "$@"; exit 128`)
		assert(t, ctx, tool, remote, base, "(non-fast-forward)", false)
	})
	t.Run("wrong-stream", func(t *testing.T) {
		tool := wrapper(t, `exec `+gitWord+` "$@" 2>&1`)
		assert(t, ctx, tool, remote, base, "exit status 1", false)
	})
	t.Run("wrong-ref", func(t *testing.T) {
		tool := wrapper(t, "exec "+gitWord+" -C "+strconv.Quote(repo)+" push "+strconv.Quote(remote)+" "+base+":refs/heads/another")
		assert(t, ctx, tool, remote, base, "another (non-fast-forward)", false)
	})
	t.Run("truncated", func(t *testing.T) {
		tool := wrapper(t, gitWord+` "$@"; rc=$?; printf '%s' `+strings.Repeat("x", maxOutput+32)+` >&2; exit "$rc"`)
		assert(t, ctx, tool, remote, base, "…", false)
	})
	t.Run("transport", func(t *testing.T) {
		assert(t, ctx, git, remote+".missing", base, "Could not read from remote repository", false)
	})
	t.Run("deadline", func(t *testing.T) {
		assert(t, WithCommandTimeout(ctx, -time.Nanosecond), git, remote, base, "deadline exceeded", false)
	})
	t.Run("pre-receive", func(t *testing.T) {
		hook := filepath.Join(remote, "hooks", "pre-receive")
		if err := os.MkdirAll(filepath.Dir(hook), 0700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(hook, []byte("#!/bin/sh\nexit 1\n"), 0700); err != nil {
			t.Fatal(err)
		}
		// The tip already exists at branch. Try a new branch at the same tip
		// so receive-pack runs the hook before installing the new ref.
		query("--git-dir="+remote, "update-ref", "-d", "refs/heads/"+branch, tip)
		before = refs()
		assert(t, ctx, git, remote, tip, "(pre-receive hook declined)", true)
		t.Run("wrong-ref", func(t *testing.T) {
			tool := wrapper(t, "exec "+gitWord+" -C "+strconv.Quote(repo)+" push "+strconv.Quote(remote)+" "+tip+":refs/heads/third")
			assert(t, ctx, tool, remote, tip, "third (pre-receive hook declined)", false)
		})
	})
}
