// Package capsule runs untrusted AILANG transition source beneath the M3
// process isolation floor.
//
// The floor is intentionally narrow. It does not contain a malicious native
// interpreter, provide OS-enforced network isolation, impose memory or CPU
// limits, or use chroot, containers, or microVMs. Its trust anchor is the
// content-hash-pinned released interpreter; the untrusted input is transition
// source.
package capsule

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"sync"
	"syscall"
	"time"

	"github.com/sunholo-data/ailang-world/host/archive"
	"github.com/sunholo-data/ailang-world/host/hashref"
	"github.com/sunholo-data/ailang-world/host/procbound"
)

const (
	capsuleExecTimeout    = 60 * time.Second
	maxCapsuleOutputBytes = int64(8 << 20)
	entryModulePath       = archive.CapsuleEntryPath
	entryFn               = "main"
	argsFile              = "args.json"
)

// Config supplies the injectable bounds used by the shipped execution path.
// Zero values select the production defaults.
type Config struct {
	ExecTimeout    time.Duration
	MaxOutputBytes int64
	// Log receives the operator line a cold (template-less) run writes
	// (row 153). Nil discards it.
	Log io.Writer
}

// Entry pins both the interpreter and the canonical transition source.
type Entry struct {
	Interpreter hashref.HashRef
	Source      []byte
	// Args is one JSON value handed to the entry function through
	// --args-file (w-transition-invocation-coordinator). Nil keeps the legacy
	// argument-less run.
	Args []byte
}

// Result contains the exact stdout and stderr streams produced by a capsule.
type Result struct {
	Stdout []byte
	Stderr []byte
}

// childProcess is the narrow slice of *os.Process the output lifecycle needs.
// Production supplies the real child; tests supply a fake whose Kill and Wait
// write their own observables.
type childProcess interface {
	Kill() error
	Wait() error
	// GroupEmpty reports whether the child's process group has no members
	// left; collectOutput asks only after Wait.
	GroupEmpty() bool
}

type cmdChild struct {
	cmd      *exec.Cmd
	deadline time.Time // the call's cleanup deadline
	release  func()    // the procbound reservation, freed when the child is reaped
}

// Kill is the overflow kill. It is group-wide for the same reason Cancel is:
// a forked grandchild inherits the pipes, so killing only the direct child
// leaves the drains blocked until the deadline (queue row 24).
func (c cmdChild) Kill() error { return killGroup(c.cmd.Process.Pid) }

// GroupEmpty probes the child's group with signal 0 (procbound.GroupEmpty).
func (c cmdChild) GroupEmpty() bool { return procbound.GroupEmpty(c.cmd.Process.Pid) }

// Wait is bounded by the cleanup deadline: a child that survived a failed kill
// is left to a background reaper and reported as procbound.ErrCleanupIncomplete.
func (c cmdChild) Wait() error {
	return procbound.Wait(c.cmd.Wait, time.Until(c.deadline), c.release)
}

// killGroup SIGKILLs the child's whole process group. Both the overflow kill
// and the ctx Cancel use it; it is a package-level seam so tests can observe
// or fail the kill.
var killGroup = func(pgid int) error {
	return syscall.Kill(-pgid, syscall.SIGKILL)
}

// pipeCloseGrace bounds the one case the group kill cannot reach: a
// descendant that left the process group (setsid) and still holds the pipes.
// execTimeout+pipeCloseGrace after Start the parent's read ends are closed, so
// the drains return; Wait is then bounded by a further pipeCloseGrace, so Run
// returns within execTimeout+2*pipeCloseGrace even if every kill fails.
// exec.Cmd.WaitDelay cannot do this here: its timer is only consumed by Wait,
// which runs after the drains.
const pipeCloseGrace = time.Second

// HashMismatchError means the resolved interpreter bytes no longer match the
// entry's content address. Execution is refused before the child is started.
type HashMismatchError struct {
	Ref  hashref.HashRef
	Path string
	Got  hashref.HashRef
}

func (e *HashMismatchError) Error() string {
	return fmt.Sprintf("capsule: interpreter hash mismatch at %q: got %q, want %q",
		e.Path, e.Got.String(), e.Ref.String())
}

// TimeoutError means the capsule exceeded its wall-clock allowance.
type TimeoutError struct {
	Limit time.Duration
}

func (e *TimeoutError) Error() string {
	return fmt.Sprintf("capsule: execution exceeded wall-clock limit %s", e.Limit)
}

// errOutputLimit is the internal sentinel a capped read returns, so an overflow
// stays distinguishable from an unrelated pipe failure all the way out.
var errOutputLimit = errors.New("capsule: output limit exceeded")

// OutputLimitError means stdout or stderr exceeded the byte cap.
type OutputLimitError struct {
	Limit int64
}

func (e *OutputLimitError) Error() string {
	return fmt.Sprintf("capsule: output exceeded %d-byte limit", e.Limit)
}

func (e *OutputLimitError) Unwrap() error { return errOutputLimit }

// ExecError reports an interpreter failure without discarding its bounded
// output streams.
type ExecError struct {
	Path   string
	Stderr []byte
	Err    error
}

func (e *ExecError) Error() string {
	return fmt.Sprintf("capsule: interpreter run failed at %q (stderr: %q): %v",
		e.Path, string(e.Stderr), e.Err)
}

func (e *ExecError) Unwrap() error { return e.Err }

// Runner resolves interpreters from the artifact archive and applies F1-F6.
type Runner struct {
	archive        *archive.Archive
	execTimeout    time.Duration
	maxOutputBytes int64
	caps           string
	cs             *coldState
}

// New constructs a Runner. The archive is authoritative: callers cannot
// provide an ambient executable path at execution time.
func New(a *archive.Archive, cfg Config) *Runner {
	timeout := cfg.ExecTimeout
	if timeout == 0 {
		timeout = capsuleExecTimeout
	}
	outputLimit := cfg.MaxOutputBytes
	if outputLimit == 0 {
		outputLimit = maxCapsuleOutputBytes
	}
	log := cfg.Log
	if log == nil {
		log = io.Discard
	}
	return &Runner{archive: a, execTimeout: timeout, maxOutputBytes: outputLimit, caps: "", cs: &coldState{log: log}}
}

// Run stages and executes one pinned transition under the six-part floor.
func (r *Runner) Run(entry Entry) (Result, error) {
	return r.RunContext(context.Background(), entry)
}

// RunContext is Run bounded also by the caller's ctx: the child's context is
// derived from ctx, so the earlier of the caller's deadline and the exec
// allowance kills the process group.
func (r *Runner) RunContext(parent context.Context, entry Entry) (Result, error) {
	execPath, err := r.archive.Resolve(entry.Interpreter)
	if err != nil {
		return Result{}, err
	}
	if err := verifyExecutable(execPath, entry.Interpreter); err != nil {
		return Result{}, err
	}

	root, err := os.MkdirTemp("", "world-capsule-*")
	if err != nil {
		return Result{}, fmt.Errorf("capsule: create root: %w", err)
	}
	defer func() { _ = os.RemoveAll(root) }()

	srcPath := filepath.Join(root, filepath.FromSlash(entryModulePath))
	if err := os.MkdirAll(filepath.Dir(srcPath), 0o755); err != nil {
		return Result{}, fmt.Errorf("capsule: create source directory: %w", err)
	}
	if err := os.WriteFile(srcPath, entry.Source, 0o644); err != nil {
		return Result{}, fmt.Errorf("capsule: stage source: %w", err)
	}

	cacheDir, cold, err := r.seedCache(root, entry.Interpreter, entry.Source)
	if err != nil {
		return Result{}, err
	}

	args := []string{"run", "--quiet", "--caps", r.caps, "--entry", entryFn}
	if entry.Args != nil {
		if err := os.WriteFile(filepath.Join(root, argsFile), entry.Args, 0o644); err != nil {
			return Result{}, fmt.Errorf("capsule: stage args: %w", err)
		}
		args = append(args, "--args-file", argsFile)
	}
	args = append(args, entryModulePath)

	ctx, cancel := context.WithTimeout(parent, r.execTimeout)
	defer cancel()
	cmd := exec.CommandContext(ctx, execPath, args...)
	cmd.Dir = root
	// AILANG_RELAX_MODULES=1 is the publish check's own shape
	// (host/archive/check.go): a source's module header need not name the
	// fixed staging path, so what publication checked is what runs.
	// AILANG_CACHE_DIR is the run's private copy of the compile-cache template
	// (never the template itself: a warm run writes to its cache too).
	cmd.Env = []string{"AILANG_FS_SANDBOX=" + root, "AILANG_RELAX_MODULES=1", archive.CacheDirEnv + "=" + cacheDir}
	// Same correction as host/broker's runBounded: kill the whole process group,
	// or a forked grandchild keeps the inherited pipes open and outlives F5/F6.
	cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
	cmd.Cancel = func() error {
		if cmd.Process == nil {
			return nil
		}
		return killGroup(cmd.Process.Pid)
	}

	stdoutPipe, err := cmd.StdoutPipe()
	if err != nil {
		return Result{}, fmt.Errorf("capsule: stdout pipe: %w", err)
	}
	stderrPipe, err := cmd.StderrPipe()
	if err != nil {
		return Result{}, fmt.Errorf("capsule: stderr pipe: %w", err)
	}
	release, err := procbound.Admit()
	if err != nil {
		return Result{}, err
	}
	if err := cmd.Start(); err != nil {
		release()
		// Start refuses an already-expired context with its error. Staging
		// under load can outlast a short allowance before the child exists;
		// that is still the wall-clock bound, not an interpreter exec failure.
		if errors.Is(err, context.DeadlineExceeded) && errors.Is(ctx.Err(), context.DeadlineExceeded) {
			return Result{}, &TimeoutError{Limit: r.execTimeout}
		}
		return Result{}, &ExecError{Path: execPath, Err: err}
	}
	started := time.Now()
	closer := time.AfterFunc(r.execTimeout+pipeCloseGrace, func() {
		_ = stdoutPipe.Close()
		_ = stderrPipe.Close()
	})
	defer closer.Stop()
	res, runErr, err := collectOutput(ctx, stdoutPipe, stderrPipe, r.maxOutputBytes, r.execTimeout,
		cmdChild{cmd: cmd, deadline: started.Add(r.execTimeout + 2*pipeCloseGrace), release: release})
	if err != nil {
		return res, err
	}
	if runErr != nil {
		return res, &ExecError{Path: execPath, Stderr: res.Stderr, Err: runErr}
	}
	if cold && !archive.CacheIncomplete(string(res.Stderr)) {
		r.promoteCold(cacheDir, entry.Interpreter, entry.Source)
	}
	return res, nil
}

// collectOutput coordinates the post-Start output lifecycle. The caller owns
// the finite cleanup bound and must arrange that cancellation makes both
// supplied readers and Wait return. collectOutput neither makes an arbitrary
// io.Reader cancellable nor makes Wait() error bounded. Production supplies
// that property via context.WithTimeout, exec.CommandContext, and cmd.Cancel's
// group-wide SIGKILL. Queue row 24 (w-host-subprocess-cleanup-boundary) closed
// that residual: the overflow kill is group-wide, a failed kill and an
// incomplete cleanup are joined behind the typed error (withCleanupFailures),
// and one cleanup deadline (execTimeout + 2·pipeCloseGrace) bounds the drains
// (the pipe closer in Run) and the direct-child wait (procbound). Declared
// residuals: a setsid escapee is disowned, not killed; a child that survives a
// failed kill is reaped later by procbound's background waiter. The same
// grandchild shapes in archive and replay are follow-on row A
// (w-archive-replay-grandchild-bound); the pkgproj descendant leak is
// follow-on row B (w-pkgproj-quality-descendant-leak).
func collectOutput(ctx context.Context, stdoutPipe, stderrPipe io.Reader, limit int64, execTimeout time.Duration, child childProcess) (Result, error, error) {
	var stdout, stderr []byte
	var stdoutErr, stderrErr error
	var killOnce sync.Once
	var killErr error
	var wg sync.WaitGroup
	// F6 must not decay into F5. Past the cap nothing drains the pipe, so an
	// unkilled child blocks in write() until the wall clock expires and the
	// caller is told "timeout" for what is really an overflow. Kill on overflow,
	// exactly as host/broker's runBounded already does for handler subprocesses.
	drain := func(pipe io.Reader, dst *[]byte, dstErr *error) {
		defer wg.Done()
		*dst, *dstErr = readCapped(pipe, limit)
		if errors.Is(*dstErr, errOutputLimit) {
			killOnce.Do(func() { killErr = child.Kill() })
		}
	}
	wg.Add(2)
	go drain(stdoutPipe, &stdout, &stdoutErr)
	go drain(stderrPipe, &stderr, &stderrErr)
	// Reads must complete before Wait, which closes the pipes (os/exec).
	wg.Wait()
	runErr := child.Wait()

	// Overflow outranks the deadline: killing the child is what let Wait return,
	// and that must not be reported as a wall-clock expiry.
	if errors.Is(stdoutErr, errOutputLimit) || errors.Is(stderrErr, errOutputLimit) {
		// The group leader may already be an unreaped zombie when the overflow
		// kill fires: kill(-pgid) then answers ESRCH (linux: an empty group)
		// or EPERM (darwin: zombies only). Neither is a failure when the group
		// is empty after the reap; every other kill error is still joined.
		var killFailure error
		if killErr != nil && !procbound.NothingToKill(killErr, child.GroupEmpty) {
			killFailure = fmt.Errorf("capsule: overflow kill: %w", killErr)
		}
		return Result{Stdout: stdout, Stderr: stderr}, runErr,
			withCleanupFailures(&OutputLimitError{Limit: limit}, killFailure, runErr)
	}
	if errors.Is(ctx.Err(), context.DeadlineExceeded) {
		return Result{Stdout: stdout, Stderr: stderr}, runErr,
			withCleanupFailures(&TimeoutError{Limit: execTimeout}, nil, runErr)
	}
	if stdoutErr != nil || stderrErr != nil {
		return Result{Stdout: stdout, Stderr: stderr}, runErr,
			fmt.Errorf("capsule: read output: %w", errors.Join(stdoutErr, stderrErr))
	}
	return Result{Stdout: stdout, Stderr: stderr}, runErr, nil
}

// withCleanupFailures keeps the typed error primary (errors.As-reachable) and
// joins a failed kill and an incomplete cleanup behind it. With neither it
// returns primary itself, so the typed error's identity is unchanged.
func withCleanupFailures(primary, killFailure, waitErr error) error {
	errs := []error{primary}
	if killFailure != nil {
		errs = append(errs, killFailure)
	}
	if errors.Is(waitErr, procbound.ErrCleanupIncomplete) {
		errs = append(errs, waitErr)
	}
	if len(errs) == 1 {
		return primary
	}
	return errors.Join(errs...)
}

func verifyExecutable(path string, ref hashref.HashRef) error {
	data, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	got, err := hashref.Sum(ref.Algo(), data)
	if err != nil {
		return err
	}
	if got.Digest() != ref.Digest() {
		return &HashMismatchError{Ref: ref, Path: path, Got: got}
	}
	return nil
}

func readCapped(pipe io.Reader, limit int64) ([]byte, error) {
	data, err := io.ReadAll(io.LimitReader(pipe, limit+1))
	// Overflow is decided before err: ReadAll can report both, and an over-cap
	// read is an overflow whatever else went wrong on the way.
	if int64(len(data)) > limit {
		return data[:limit], errOutputLimit
	}
	if err != nil {
		return data, err
	}
	return bytes.Clone(data), nil
}
