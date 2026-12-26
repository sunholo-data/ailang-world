// Package toolprobe is the one bounded, environment-scrubbed subprocess site
// `ailang-worldd profile init` (row 189 M4) uses to ask a repo's own
// toolchain where it lives: `go env GOROOT GOMODCACHE GOVERSION` and `uv
// python find`.
//
// Why a package: the AC10 census (host/broker registry_publish_test.go)
// requires every production subprocess site to be DRIVEN and to scrub the
// registry credential, and a site in package main cannot be driven from
// there, so the site lives here (as host/worktree's does) with an injectable
// binary path the census can point at its env-dumping probe.
//
// The child environment is the process environment minus every registry
// variable (childenv.Scrubbed).
package toolprobe

import (
	"bytes"
	"context"
	"errors"
	"os"
	"os/exec"
	"time"

	"github.com/sunholo-data/ailang-world/host/childenv"
)

// Timeout bounds one probe; waitDelay bounds Wait after a kill.
const (
	Timeout   = 30 * time.Second
	waitDelay = 2 * time.Second
)

// Output runs bin with args in dir and returns its standard output, as
// exec.Cmd.Output does: a non-zero exit is an *exec.ExitError carrying the
// child's stderr.
func Output(ctx context.Context, bin, dir string, args ...string) ([]byte, error) {
	return OutputEnv(ctx, bin, dir, os.Environ(), args...)
}

// OutputEnv shares the AC10 driven subprocess site and always scrubs credentials.
// Doctor supplies only PATH and HOME; launcher tests supply their explicit fixture env.
func OutputEnv(ctx context.Context, bin, dir string, env []string, args ...string) ([]byte, error) {
	runCtx, cancel := context.WithTimeout(ctx, Timeout)
	defer cancel()
	return probeCommand(runCtx, bin, dir, env, args).Output()
}

func probeCommand(ctx context.Context, bin, dir string, env, args []string) *exec.Cmd {
	cmd := exec.CommandContext(ctx, bin, args...)
	cmd.Dir = dir
	cmd.Env = childenv.Scrubbed(env)
	cmd.Stdin = nil
	cmd.WaitDelay = waitDelay
	return cmd
}

// ErrOutputTooLarge indicates that the probe exceeded its stdout limit.
var ErrOutputTooLarge = errors.New("tool output exceeded its cap")

// OutputEnvBounded cancels the command on stdout overflow and discards both
// streams. A stderr overflow discards only the diagnostic.
func OutputEnvBounded(ctx context.Context, bin, dir string, env []string, stdoutCap, stderrCap int, args ...string) ([]byte, []byte, error) {
	return OutputEnvBoundedTimeout(ctx, Timeout, bin, dir, env, stdoutCap, stderrCap, args...)
}

// OutputEnvBoundedTimeout behaves like OutputEnvBounded with an explicit
// timeout (falling back to Timeout if timeout <= 0).
func OutputEnvBoundedTimeout(ctx context.Context, timeout time.Duration, bin, dir string, env []string, stdoutCap, stderrCap int, args ...string) ([]byte, []byte, error) {
	return StreamEnvBoundedTimeout(ctx, timeout, bin, dir, env, stdoutCap, stderrCap, nil, args...)
}

// StreamEnvBoundedTimeout behaves like OutputEnvBoundedTimeout and also hands
// each stdout chunk to onStdout as the child writes it. Calls are sequential,
// never exceed stdoutCap bytes in total, and have all returned when it returns.
// onStdout must not retain the chunk.
func StreamEnvBoundedTimeout(ctx context.Context, timeout time.Duration, bin, dir string, env []string, stdoutCap, stderrCap int, onStdout func([]byte), args ...string) ([]byte, []byte, error) {
	if timeout <= 0 {
		timeout = Timeout
	}
	runCtx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()
	cmd := probeCommand(runCtx, bin, dir, env, args)
	stdout := cappedOutput{left: max(0, stdoutCap), overflow: cancel, tee: onStdout}
	stderr := cappedOutput{left: max(0, stderrCap)}
	cmd.Stdout, cmd.Stderr = &stdout, &stderr
	err := cmd.Run()
	if stdout.exceeded {
		return nil, nil, ErrOutputTooLarge
	}
	if stderr.exceeded {
		return stdout.buf.Bytes(), nil, err
	}
	return stdout.buf.Bytes(), stderr.buf.Bytes(), err
}

type cappedOutput struct {
	buf      bytes.Buffer
	left     int
	exceeded bool
	overflow func()
	tee      func([]byte)
}

func (w *cappedOutput) Write(p []byte) (int, error) {
	n := min(len(p), w.left)
	_, _ = w.buf.Write(p[:n])
	w.left -= n
	if w.tee != nil && n > 0 {
		w.tee(p[:n])
	}
	if n != len(p) && !w.exceeded {
		w.exceeded = true
		if w.overflow != nil {
			w.overflow()
		}
	}
	return len(p), nil
}
