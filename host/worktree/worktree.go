// Package worktree is World's one bounded, environment-scrubbed git site (row
// 138 M5, design_docs/planned/w-worldd-developer-cli.md §3.7). `ailang-worldd
// session new` uses it to make an episode's worktree before the session is
// minted (`git worktree add`), and to remove that worktree again when the mint
// fails (`git worktree remove`). `ailang-worldd surface-index` (row 188 M0a)
// uses Output for its read-only git calls (rev-parse, log, merge-base). All
// three launch through the one runGit.
//
// Why a package: the AC10 census (host/broker registry_publish_test.go)
// requires every production subprocess site to be DRIVEN and to scrub the
// registry credential, so the site lives in one small host package with an
// injectable git path the census can point at its env-dumping probe.
//
// The child environment is the process environment minus every registry
// variable (childenv.Scrubbed) and minus every GIT_* variable, so an ambient
// GIT_DIR, GIT_WORK_TREE, GIT_INDEX_FILE or GIT_CONFIG_* cannot redirect the
// git operation at a different repository (MUT-WORKTREE-ENV).
package worktree

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"

	"github.com/sunholo-data/ailang-world/host/childenv"
)

// Timeout bounds one local git invocation; CheckoutTimeout bounds full
// worktree checkouts of large repositories (e.g. tens of thousands of files);
// MaxNetworkTimeout bounds slow network operations like remote git clones in
// Cloud Run containers; WaitDelay bounds Wait after a kill.
const (
	Timeout           = 30 * time.Second
	CheckoutTimeout   = 2 * time.Minute
	MaxNetworkTimeout = 3 * time.Minute
	waitDelay         = 2 * time.Second
	// maxOutput caps the git output kept for an error message.
	maxOutput = 4096
	// MaxStdout caps the standard output Output returns (8 MiB): surface-index's
	// largest read, a git log of at most 2500 merges, sits well under it.
	// Output past it is refused, never truncated.
	MaxStdout = 8 << 20
)

type commandTimeoutKey struct{}

// WithCommandTimeout overrides the per-invocation cap (clamped to Timeout).
// The parent deadline still bounds the complete operation.
func WithCommandTimeout(ctx context.Context, timeout time.Duration) context.Context {
	return context.WithValue(ctx, commandTimeoutKey{}, min(timeout, Timeout))
}

// WithNetworkTimeout overrides the per-invocation cap for network git
// operations such as remote repository clones (clamped to MaxNetworkTimeout).
// The parent deadline still bounds the complete operation.
func WithNetworkTimeout(ctx context.Context, timeout time.Duration) context.Context {
	return context.WithValue(ctx, commandTimeoutKey{}, min(timeout, MaxNetworkTimeout))
}

// Env is the child environment: environ without registry, GIT_* or WORLD_SESSION variables.
// Like childenv.Scrubbed it is never nil, so exec never falls back to
// inheriting the process environment.
func Env(environ []string) []string {
	scrubbed := childenv.Scrubbed(environ)
	kept := make([]string, 0, len(scrubbed))
	for _, kv := range scrubbed {
		if strings.HasPrefix(kv, "GIT_") || strings.HasPrefix(kv, "WORLD_SESSION=") {
			continue
		}
		kept = append(kept, kv)
	}
	return kept
}

// withCheckoutTimeout applies CheckoutTimeout unless the caller already set an
// explicit per-invocation override via WithCommandTimeout / WithNetworkTimeout.
func withCheckoutTimeout(ctx context.Context) context.Context {
	if _, ok := ctx.Value(commandTimeoutKey{}).(time.Duration); ok {
		return ctx
	}
	return context.WithValue(ctx, commandTimeoutKey{}, CheckoutTimeout)
}

// Add runs `git -C repo worktree add --detach dir`, or with branch != ""
// `git -C repo worktree add -b branch dir`. An operator caller lends its
// held episode descriptor so it also covers Git if the parent is interrupted.
func Add(ctx context.Context, git, repo, dir, branch, startPoint string, inherited ...*os.File) error {
	args := []string{"-C", repo, "worktree", "add"}
	if branch != "" {
		args = append(args, "-b", branch, dir)
	} else {
		args = append(args, "--detach", dir)
	}
	if startPoint != "" {
		args = append(args, startPoint)
	}
	return runGit(withCheckoutTimeout(ctx), git, args, nil, inherited...)
}

// AddExisting checks out an existing branch; git refuses a branch held by another worktree.
func AddExisting(ctx context.Context, git, repo, dir, branch string) error {
	return runGit(withCheckoutTimeout(ctx), git, []string{"-C", repo, "worktree", "add", dir, branch}, nil)
}

// Output runs `git args...` and returns its standard output. Stderr is kept
// only for the error message; stdout over MaxStdout is an error.
func Output(ctx context.Context, git string, args []string) (string, error) {
	return gitOutput(ctx, git, args)
}

type isolatedGitEnvKey struct{}

type isolatedGitInput struct {
	env   []string
	stdin io.Reader
}

// RunIsolated gives the bounded, scrubbed Git seam explicit stdin and an
// optional inherited episode lock. No child reads from a terminal.
func RunIsolated(ctx context.Context, git string, args, env []string, stdin io.Reader, inherited ...*os.File) (string, error) {
	in := isolatedGitInput{childenv.Scrubbed(env), stdin}
	return gitOutput(context.WithValue(ctx, isolatedGitEnvKey{}, in), git, args, inherited...)
}

func gitOutput(ctx context.Context, git string, args []string, inherited ...*os.File) (string, error) {
	out := &capped{max: MaxStdout}
	if err := runGit(ctx, git, args, out, inherited...); err != nil {
		return "", err
	}
	if out.over {
		return "", fmt.Errorf("worktree: git %s: stdout is over the bound of %d bytes", strings.Join(args, " "), MaxStdout)
	}
	return out.buf.String(), nil
}

// IsLinked reports whether dir has the `.git` FILE a linked worktree carries
// ("gitdir: …"). It is the one test of "an episode is a git worktree": a
// directory failing it is refused by `session new` unless --allow-non-git,
// and is then reported degraded (row 185) by `session list` and /v1/health.
func IsLinked(dir string) bool {
	f, err := os.Open(filepath.Join(dir, ".git"))
	if err != nil {
		return false
	}
	defer func() { _ = f.Close() }()
	head := make([]byte, 8)
	n, _ := io.ReadFull(f, head)
	return string(head[:n]) == "gitdir: "
}

// Remove runs `git -C repo worktree remove --force dir`.
func Remove(ctx context.Context, git, repo, dir string) error {
	return runGit(ctx, git, []string{"-C", repo, "worktree", "remove", "--force", dir}, nil)
}

// RemoveRegistered removes only the named linked worktree, without forcing
// dirty/locked worktrees or pruning other registrations in the repository.
func RemoveRegistered(ctx context.Context, git, commonDir, dir string, held *os.File) error {
	return runGit(ctx, git, []string{"--git-dir", commonDir, "worktree", "remove", dir}, nil, held)
}

// RemoveRegisteredForce removes a verified registered linked worktree with
// --force (for settled scheduled episodes whose PRs were squash-merged or left
// untracked runtime/build files). Makes read-only entries (e.g. Go module
// caches) owner-writable first so git does not fail mid-delete.
func RemoveRegisteredForce(ctx context.Context, git, commonDir, dir string, held *os.File) error {
	_ = makeTreeWritable(dir)
	return runGit(ctx, git, []string{"--git-dir", commonDir, "worktree", "remove", "--force", dir}, nil, held)
}

func makeTreeWritable(root string) error {
	return filepath.WalkDir(root, func(p string, d os.DirEntry, err error) error {
		if err != nil {
			return nil
		}
		if d.Type()&os.ModeSymlink != 0 {
			return nil
		}
		if d.IsDir() {
			_ = os.Chmod(p, 0o700)
		} else {
			_ = os.Chmod(p, 0o600)
		}
		return nil
	})
}

// capped keeps the first max bytes written to it and notes any beyond, which
// it discards so the child never blocks on a full pipe.
type capped struct {
	buf  bytes.Buffer
	max  int
	over bool
}

func (c *capped) Write(p []byte) (int, error) {
	keep := p
	if room := c.max - c.buf.Len(); len(p) > room {
		c.over = true
		keep = p[:max(room, 0)]
	}
	c.buf.Write(keep)
	return len(p), nil
}

// runGit is the package's one git launch. With stdout nil, git's stdout and
// stderr both go to the error message (Add, Remove); otherwise stdout goes to
// stdout and only stderr to the message (Output).
func runGit(ctx context.Context, git string, args []string, stdout *capped, inherited ...*os.File) error {
	timeout, _ := ctx.Value(commandTimeoutKey{}).(time.Duration)
	if timeout == 0 {
		timeout = Timeout
	}
	runCtx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()
	cmd := exec.CommandContext(runCtx, git, args...)
	if approved, ok := ctx.Value(isolatedGitEnvKey{}).(isolatedGitInput); ok {
		cmd.Env, cmd.Stdin = approved.env, approved.stdin
	} else {
		cmd.Env = Env(os.Environ())
	}
	cmd.ExtraFiles = inherited
	cmd.WaitDelay = waitDelay
	if deadline, ok := runCtx.Deadline(); ok {
		// Short callers (session metadata) must not spend another two seconds
		// draining pipes inherited by a descendant after git is killed.
		cmd.WaitDelay = min(waitDelay, max(time.Millisecond, time.Until(deadline)/20))
	}
	msg := &capped{max: maxOutput + 1}
	cmd.Stdout, cmd.Stderr = msg, msg
	if stdout != nil {
		cmd.Stdout = stdout
	}
	ref, isolatedPush := ctx.Value(pushRefKey{}).(pushRef)
	if isolatedPush {
		cmd.Stdout = io.Discard
		cmd.Env = append(cmd.Env, "LC_ALL=C")
	}
	if err := cmd.Run(); err != nil {
		text := strings.TrimSpace(msg.buf.String())
		if len(text) > maxOutput {
			text = text[:maxOutput] + "…"
		}
		if runCtx.Err() != nil {
			return fmt.Errorf("worktree: git %s: timed out after %v: %w (%s)", strings.Join(args, " "), timeout, runCtx.Err(), text)
		}
		failure := fmt.Errorf("worktree: git %s: %w: %s", strings.Join(args, " "), err, text)
		var exit *exec.ExitError
		if isolatedPush && !msg.over && errors.As(err, &exit) && exit.ExitCode() == 1 && ref.rejected(msg.buf.String()) {
			return fmt.Errorf("%w: %w", ErrPushRejected, failure)
		}
		return failure
	}
	return nil
}
