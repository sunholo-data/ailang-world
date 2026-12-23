// Package agentrun starts agent subprocesses and their supervising workers.
// Output goes to private staging files or the caller\'s controlling terminal.
package agentrun

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
	"slices"
	"strings"
	"syscall"
	"time"

	"github.com/sunholo-data/ailang-world/host/childenv"
	"github.com/sunholo-data/ailang-world/host/procbound"
)

// StartWorker starts a worker in its own process group with a scrubbed environment.
// The caller owns supervision and must call Wait on the returned command.
func StartWorker(path string, args []string, stdin io.Reader, stderr io.Writer, files []*os.File) (*exec.Cmd, error) {
	return StartWorkerStdio(path, args, stdin, nil, stderr, files)
}

// StartWorkerStdio starts a worker in its own process group with a scrubbed
// environment and explicit stdin, stdout, and stderr streams. The caller owns
// supervision and must call Wait on the returned command.
func StartWorkerStdio(path string, args []string, stdin io.Reader, stdout, stderr io.Writer, files []*os.File, omitEnv ...string) (*exec.Cmd, error) {
	cmd := exec.Command(path, args...)
	cmd.Env = childenv.Scrubbed(os.Environ())
	for _, key := range omitEnv {
		cmd.Env = slices.DeleteFunc(cmd.Env, func(kv string) bool { return strings.HasPrefix(kv, key+"=") })
	}
	cmd.Stdin, cmd.Stdout, cmd.Stderr = stdin, stdout, stderr
	cmd.ExtraFiles = files
	cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
	if err := cmd.Start(); err != nil {
		return nil, err
	}
	return cmd, nil
}

// StartDetached starts a detached background subprocess in its own session with
// a scrubbed environment, redirecting stdout and stderr to logFile. The caller
// must wait on the returned command (e.g. in a goroutine) to reap it.
//
// When launched from a launchd/systemd daemon whose PATH is minimal
// (/usr/bin:/bin:/usr/sbin:/sbin), StartDetached appends standard user and
// Homebrew bin directories so headless agent CLIs (codex, claude, agy, ailang)
// remain discoverable without mutating the daemon's own environment.
func StartDetached(path string, args []string, logFile *os.File, extraEnv ...string) (*exec.Cmd, error) {
	cmd := exec.Command(path, args...)
	cmd.Env = append(childenv.Scrubbed(enrichDetachedPath(os.Environ())), childenv.Scrubbed(extraEnv)...)
	cmd.Stdout = logFile
	cmd.Stderr = logFile
	cmd.Stdin = nil
	cmd.SysProcAttr = &syscall.SysProcAttr{Setsid: true}
	if err := cmd.Start(); err != nil {
		return nil, err
	}
	return cmd, nil
}

// enrichDetachedPath ensures PATH contains standard Homebrew and user bin
// directories that launchd strips, preserving any existing PATH order first.
func enrichDetachedPath(env []string) []string {
	home := ""
	for _, kv := range env {
		if v, ok := strings.CutPrefix(kv, "HOME="); ok && v != "" {
			home = v
		}
	}
	if home == "" {
		if h, err := os.UserHomeDir(); err == nil {
			home = h
		}
	}
	extras := []string{"/opt/homebrew/bin", "/usr/local/bin"}
	if home != "" {
		extras = append(extras,
			filepath.Join(home, ".local", "bin"),
			filepath.Join(home, "go", "bin"),
		)
	}

	out := make([]string, 0, len(env)+1)
	foundPath := false
	for _, kv := range env {
		if val, ok := strings.CutPrefix(kv, "PATH="); ok {
			foundPath = true
			out = append(out, "PATH="+appendMissingPathDirs(val, extras))
			continue
		}
		out = append(out, kv)
	}
	if !foundPath {
		base := "/usr/bin:/bin:/usr/sbin:/sbin"
		out = append(out, "PATH="+appendMissingPathDirs(base, extras))
	}
	return out
}

func appendMissingPathDirs(current string, extras []string) string {
	seen := make(map[string]struct{})
	parts := make([]string, 0, len(extras)+4)
	for _, dir := range filepath.SplitList(current) {
		if dir == "" {
			continue
		}
		clean := filepath.Clean(dir)
		if _, dup := seen[clean]; dup {
			continue
		}
		seen[clean] = struct{}{}
		parts = append(parts, dir)
	}
	for _, dir := range extras {
		if dir == "" {
			continue
		}
		clean := filepath.Clean(dir)
		if _, dup := seen[clean]; dup {
			continue
		}
		seen[clean] = struct{}{}
		parts = append(parts, dir)
	}
	return strings.Join(parts, string(os.PathListSeparator))
}

type Result struct {
	ExitCode int
	Reason   string
}

// Run takes an already scrubbed environment, allowing Codex's child-only token.
// Stdin is /dev/null. Cancellation and the wall cap kill the entire group;
// received terminal signals are forwarded, then bounded by the same wall cap.
func Run(ctx context.Context, argv []string, dir string, env []string, stdout, stderr *os.File, timeout time.Duration) (Result, error) {
	return run(ctx, argv, dir, env, stdout, stderr, nil, timeout, LaunchHooks{})
}

// LaunchHooks issues a durable effect grant before exec and records the
// actual child after exec. Files retain the owner's kernel exclusions.
type LaunchHooks struct {
	Files   []*os.File
	Before  func() error
	Started func(pid int) error
}

func RunObserved(ctx context.Context, argv []string, dir string, env []string, stdout, stderr *os.File, timeout time.Duration, hooks LaunchHooks) (Result, error) {
	return run(ctx, argv, dir, env, stdout, stderr, nil, timeout, hooks)
}

// RunInteractive runs in the terminal foreground group. Terminal signals already
// reach the child; only SIGTERM is forwarded. Cancellation kills only its pid.
func RunInteractive(ctx context.Context, argv []string, dir string, env []string, tty *os.File, timeout time.Duration) (Result, error) {
	return RunInteractiveObserved(ctx, argv, dir, env, tty, timeout, LaunchHooks{})
}

// RunInteractiveObserved uses the same foreground TTY with durable spawn hooks.
func RunInteractiveObserved(ctx context.Context, argv []string, dir string, env []string, tty *os.File, timeout time.Duration, hooks LaunchHooks) (Result, error) {
	if tty == nil {
		return Result{ExitCode: -1, Reason: "exit"}, errors.New("agentrun: terminal required")
	}
	return run(ctx, argv, dir, env, tty, tty, tty, timeout, hooks)
}

func run(ctx context.Context, argv []string, dir string, env []string, stdout, stderr, tty *os.File, timeout time.Duration, hooks LaunchHooks) (Result, error) {
	r := Result{ExitCode: -1, Reason: "exit"}
	if len(argv) == 0 || timeout <= 0 || stdout == nil || stderr == nil {
		return r, fmt.Errorf("agentrun: argv, output files and positive wall cap required")
	}
	runCtx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()
	cmd := exec.CommandContext(runCtx, argv[0], argv[1:]...)
	cmd.Dir, cmd.Env = dir, env
	cmd.Stdout, cmd.Stderr = stdout, stderr
	cmd.ExtraFiles = hooks.Files
	if tty == nil {
		cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
		cmd.Cancel = func() error { return syscall.Kill(-cmd.Process.Pid, syscall.SIGKILL) }
	} else {
		cmd.Stdin = tty
		cmd.Cancel = func() error { return syscall.Kill(cmd.Process.Pid, syscall.SIGKILL) }
	}
	cmd.WaitDelay = 100 * time.Millisecond
	signals := make(chan os.Signal, 2)
	if tty == nil {
		signal.Notify(signals, syscall.SIGINT, syscall.SIGTERM)
	} else {
		signal.Notify(signals, syscall.SIGINT, syscall.SIGQUIT, syscall.SIGHUP, syscall.SIGTERM)
	}
	defer signal.Stop(signals)
	release, err := procbound.Admit()
	if err != nil {
		return r, err
	}
	if hooks.Before != nil {
		if err := hooks.Before(); err != nil {
			release()
			return r, err
		}
	}
	if err := cmd.Start(); err != nil {
		release()
		return r, err
	}
	var receiptErr error
	if hooks.Started != nil {
		receiptErr = hooks.Started(cmd.Process.Pid)
		if receiptErr != nil {
			_ = cmd.Cancel()
		}
	}
	done := make(chan struct{})
	forwarded := make(chan bool, 1)
	go func() {
		seen := false
		for {
			select {
			case sig := <-signals:
				if tty == nil {
					seen = true
					_ = syscall.Kill(-cmd.Process.Pid, sig.(syscall.Signal))
				} else if sig == syscall.SIGTERM {
					seen = true
					_ = syscall.Kill(cmd.Process.Pid, syscall.SIGTERM)
				}
			case <-done:
				forwarded <- seen
				return
			}
		}
	}()
	err = procbound.Wait(cmd.Wait, timeout+time.Second, release)
	close(done)
	seen := <-forwarded
	if errors.Is(err, procbound.ErrCleanupIncomplete) {
		return r, errors.Join(receiptErr, err)
	}
	if cmd.ProcessState != nil {
		r.ExitCode = cmd.ProcessState.ExitCode()
	}
	if tty != nil && ctx.Err() != nil {
		r.Reason = "canceled"
	} else if runCtx.Err() != nil {
		r.Reason = "timeout"
	} else if seen || r.ExitCode < 0 {
		r.Reason = "signal"
	}
	if tty != nil {
		var exit *exec.ExitError
		if errors.As(err, &exit) || runCtx.Err() != nil {
			return r, receiptErr
		}
		return r, errors.Join(err, receiptErr)
	}
	// A child that backgrounds descendants must not leave them running.
	killErr := syscall.Kill(-cmd.Process.Pid, syscall.SIGKILL)
	// darwin: a descendant just killed by the wall cap is reparented and stays a
	// zombie until launchd reaps it, so give the reap a second before calling a
	// zombie-only group (EPERM) a cleanup failure.
	groupGone := func() bool {
		for deadline := time.Now().Add(time.Second); ; time.Sleep(10 * time.Millisecond) {
			if procbound.GroupEmpty(cmd.Process.Pid) {
				return true
			}
			if time.Now().After(deadline) {
				return false
			}
		}
	}
	if killErr != nil && !procbound.NothingToKill(killErr, groupGone) {
		return r, errors.Join(receiptErr, err, killErr)
	}
	var exit *exec.ExitError
	if errors.As(err, &exit) || runCtx.Err() != nil {
		return r, receiptErr
	}
	return r, errors.Join(receiptErr, err)
}
