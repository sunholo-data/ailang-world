package broker

// Row 145 (design_docs/planned/w-workspace-exec-long-run-lane.md, D-WORLD-84 all A):
// asynchronous long-running execution lane (`Workspace.ExecLong`) that removes the
// 9-second handler ceiling for builds and test suites without changing World's frozen
// D7 deadlines (HandlerCap 10 s, invokeDeadline 20 s, writeTimeout 30 s).
//
// Each long run:
//   - admits only commands whose profile entry sets `long_timeout_ms` (0 = short-only),
//     bounded by the operator ceiling (`--exec-long-max-ms`, default 30 min = 1_800_000 ms);
//   - runs inside its own bounded admission pool (max 1 per episode, max 2 process-wide,
//     outside procbound's 8 slots so long runs never starve short tool calls — D-145-5);
//   - snapshots the live worktree at Start (APFS `cp -c -R` on macOS with clean fallback
//     copy when APFS clone is unavailable), computes a deterministic `snapshot_digest`,
//     rebases srt settings onto the snapshot so the live worktree is never written
//     (D-145-4), and cleans up snapshot dirs on reap or Shutdown;
//   - spawns the child in its own process group (Setpgid: true) with the same srt/trampoline
//     launch shape and 8 KiB head / 56 KiB tail / 64 MiB runaway capture as short exec;
//   - is collected via Collect(ctx, episode, runID, waitMS, cancel) with strict episode
//     ownership, wait_ms clamped to 0..8000 ms, group-wide SIGKILL cancellation, and the
//     full terminal execResult (including worktree_delta and protected-path check on the
//     snapshot);
//   - cleanly kills active process groups, marks active runs `abandoned`, and removes
//     temporary snapshots on Shutdown.

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"syscall"
	"time"

	"github.com/sunholo-data/ailang-world/host/agentrun"
	"github.com/sunholo-data/ailang-world/host/procbound"
)

// EffectWorkspaceExecLong is the effect name for the long-run exec lane
// (workspace-exec-start and workspace-exec-collect, D-145-1 = A).
const EffectWorkspaceExecLong = "Workspace.ExecLong"

const (
	// DefaultExecLongMaxConcurrent is the default process-wide pool cap
	// (--exec-long-max-concurrent, D-145-5 = A).
	DefaultExecLongMaxConcurrent = 2

	// DefaultExecLongMaxPerEpisode is the per-episode concurrent long-run cap
	// (D-145-5 = A).
	DefaultExecLongMaxPerEpisode = 1

	// ExecLongMaxWaitMS is the maximum long-poll wait in Collect (§4.1, §4.8),
	// leaving headroom inside the 10 s HandlerCap.
	ExecLongMaxWaitMS = 8000

	// DefaultExecLongSnapshotMaxBytes caps non-APFS fallback copies (§4.4).
	DefaultExecLongSnapshotMaxBytes = 512 << 20

	// execLongSnapshotTimeout bounds one worktree clone during Start.
	execLongSnapshotTimeout = 8 * time.Second

	// execLongCancelWaitFloor is the minimum time Collect(cancel=true) waits
	// for the process group kill + reap before returning, unless ctx expires first.
	execLongCancelWaitFloor = 3 * time.Second

	execLongRetention = 24 * time.Hour
)

// Long-run lifecycle states (§4.1).
const (
	ExecLongStatusRunning   = "running"
	ExecLongStatusFinished  = "finished"
	ExecLongStatusTimedOut  = "timed_out"
	ExecLongStatusCancelled = "cancelled"
	ExecLongStatusAbandoned = "abandoned"
)

// Typed refusal codes for ExecLongRefusalError.
const (
	ExecLongRefusalShortOnly    = "short-only"
	ExecLongRefusalCapExceeded  = "cap-exceeded"
	ExecLongRefusalEpisodeBusy  = "episode-busy"
	ExecLongRefusalPoolFull     = "pool-full"
	ExecLongRefusalNotFound     = "not-found"
	ExecLongRefusalOwnership    = "wrong-episode"
	ExecLongRefusalBadCommand   = "bad-command"
	ExecLongRefusalBadArgs      = "bad-args"
	ExecLongRefusalShutdown     = "shutting-down"
	ExecLongRefusalSnapshotSize = "snapshot-too-large"
)

// ExecLongRefusalError is a policy, grammar, ownership, or pool-cap refusal
// from ExecLongManager (distinct from infrastructure/sandbox failures).
type ExecLongRefusalError struct {
	Code string
	Why  string
}

func (e *ExecLongRefusalError) Error() string { return e.Why }

// ExecLongManagerConfig configures the process-wide long-run execution pool.
type ExecLongManagerConfig struct {
	// MaxConcurrent is the process-wide active long-run cap
	// (--exec-long-max-concurrent); 0 uses DefaultExecLongMaxConcurrent (2).
	MaxConcurrent int
	// MaxPerEpisode is the per-episode active long-run cap; 0 uses
	// DefaultExecLongMaxPerEpisode (1).
	MaxPerEpisode int
	// MaxTimeoutMS is the operator wall-clock ceiling (--exec-long-max-ms);
	// 0 uses ExecLongMaxTimeoutMS (30 min = 1_800_000 ms).
	MaxTimeoutMS int
	// SnapshotMaxBytes caps non-APFS fallback copies; 0 uses
	// DefaultExecLongSnapshotMaxBytes (512 MiB).
	SnapshotMaxBytes int64
}

// ExecLongStartRequest describes one workspace-exec-start invocation.
type ExecLongStartRequest struct {
	Episode        string
	Command        string
	Args           []string
	Profile        *ExecProfile
	Sandbox        *ExecSandbox
	Tools          *ExecToolState // optional; nil retains fixed Sandbox/Profile
	Worktree       string         // canonical live episode worktree
	WorkspaceRoot  string         // canonical workspace root (denied for reading)
	StateDir       string         // canonical World state dir (holds cache/runs/exec)
	OperatorHome   string         // canonical operator $HOME ("" = os.UserHomeDir)
	MaxOutputBytes int64          // 0 = DefaultExecMaxOutputBytes (64 MiB)
	Baseline       *protectedBaseline
}

// LongStartRequest builds an ExecLongStartRequest from an existing ExecHandler
// so callers share the exact same profile, sandbox, paths, and baseline.
func (h *ExecHandler) LongStartRequest(command string, args []string) ExecLongStartRequest {
	return ExecLongStartRequest{
		Episode:        h.episode,
		Command:        command,
		Args:           args,
		Profile:        h.profile,
		Sandbox:        h.sandbox,
		Tools:          h.tools,
		Worktree:       h.worktree,
		WorkspaceRoot:  h.workspaceRoot,
		StateDir:       h.stateDir,
		OperatorHome:   h.operatorHome,
		MaxOutputBytes: h.maxOutput,
		Baseline:       h.baseline,
	}
}

// ExecLongStartResponse is returned immediately by Start (§4.1, §4.2).
type ExecLongStartResponse struct {
	RunID          string            `json:"run_id"`
	Status         string            `json:"status"`
	SnapshotDigest string            `json:"snapshot_digest"`
	StartedAtMS    int64             `json:"started_at_ms"`
	CapMS          int               `json:"cap_ms"`
	Argv           []string          `json:"argv,omitempty"`
	Profile        execResultProfile `json:"profile"`
	Sandbox        execResultSandbox `json:"sandbox"`
}

// ExecLongCollectResponse is returned by Collect (§4.1, §4.2).
type ExecLongCollectResponse struct {
	RunID     string      `json:"run_id"`
	Status    string      `json:"status"`
	ElapsedMS int64       `json:"elapsed_ms"`
	Reason    string      `json:"reason,omitempty"`
	Result    *execResult `json:"result,omitempty"`
}

// ExecLongManager owns the bounded pool of asynchronous long runs outside
// procbound (D-145-5).
type ExecLongManager struct {
	maxConcurrent    int
	maxPerEpisode    int
	maxTimeoutMS     int
	snapshotMaxBytes int64

	// cloneFn is a test seam for worktree snapshotting; nil uses snapshotWorktreeDir.
	cloneFn func(ctx context.Context, src, dst string, maxBytes int64) error

	mu              sync.Mutex
	shuttingDown    bool
	activeCount     int
	activeByEpisode map[string][]string // episode -> active run IDs
	runs            map[string]*execLongRun
	registry        map[string]execLongRecordRef

	startingWg sync.WaitGroup // in-flight Start calls before registration
	wg         sync.WaitGroup // active run supervisor goroutines
}

type execLongRun struct {
	runID             string
	episode           string
	command           string
	argv              []string
	profileMeta       execResultProfile
	sandboxMeta       execResultSandbox
	startedAt         time.Time
	capMS             int
	pgid              int
	cmd               *exec.Cmd
	capture           *captureHeadTail
	snapshotDir       string // <cache>/runs/<run_id> (removed on reap/shutdown)
	snapshotTree      string // <cache>/runs/<run_id>/tree
	settingsPath      string
	gitScope          gitScope
	recordPath        string
	record            execLongRecord // <state>/exec/<ep>.<proj>.<run_id>.srt.json
	snapshotDigest    string
	probe             *worktreeProbe
	baseline          *protectedBaseline
	protectedPatterns []string
	protectedBefore   protectedCheck

	done     chan struct{}
	cancelCh chan string // buffered(1): ExecLongStatusCancelled or ExecLongStatusAbandoned

	// Fields below are protected by ExecLongManager.mu.
	status    string
	reason    string
	elapsedMS int64
	endedAt   time.Time
	result    *execResult
	recordErr error
}

// NewExecLongManager creates a bounded long-run execution manager.
func NewExecLongManager(cfg ExecLongManagerConfig) *ExecLongManager {
	maxConc := cfg.MaxConcurrent
	if maxConc <= 0 {
		maxConc = DefaultExecLongMaxConcurrent
	}
	maxPerEp := cfg.MaxPerEpisode
	if maxPerEp <= 0 {
		maxPerEp = DefaultExecLongMaxPerEpisode
	}
	maxTimeout := cfg.MaxTimeoutMS
	if maxTimeout <= 0 {
		maxTimeout = ExecLongMaxTimeoutMS
	}
	snapMax := cfg.SnapshotMaxBytes
	if snapMax <= 0 {
		snapMax = DefaultExecLongSnapshotMaxBytes
	}
	return &ExecLongManager{
		maxConcurrent:    maxConc,
		maxPerEpisode:    maxPerEp,
		maxTimeoutMS:     maxTimeout,
		snapshotMaxBytes: snapMax,
		activeByEpisode:  map[string][]string{},
		runs:             map[string]*execLongRun{},
		registry:         map[string]execLongRecordRef{},
	}
}

// ActiveCount reports the number of currently active (reserved or running) long runs.
func (m *ExecLongManager) ActiveCount() int {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.activeCount
}

// Start validates a long-capable command, enforces per-episode and pool caps,
// snapshots the worktree, renders snapshot-rebased srt settings, spawns the
// child in its own process group outside procbound, and returns immediately.
func (m *ExecLongManager) Start(ctx context.Context, req ExecLongStartRequest) (*ExecLongStartResponse, error) {
	if req.Profile == nil || req.Sandbox == nil {
		return nil, fmt.Errorf("broker: exec long start needs a profile and a verified sandbox")
	}
	if !execProjectPattern.MatchString(req.Episode) {
		return nil, fmt.Errorf("broker: exec long start: episode id %q is outside the grammar", req.Episode)
	}
	if req.Worktree == "" || req.StateDir == "" {
		return nil, fmt.Errorf("broker: exec long start: worktree and state dir are required")
	}
	if req.Command == "" {
		return nil, &ExecLongRefusalError{
			Code: ExecLongRefusalBadCommand,
			Why:  fmt.Sprintf("command is required; profile %q commands: %s", req.Profile.Project, strings.Join(sortedKeys(req.Profile.Commands), ", ")),
		}
	}
	if !execCommandIDPattern.MatchString(req.Command) {
		return nil, &ExecLongRefusalError{
			Code: ExecLongRefusalBadCommand,
			Why:  fmt.Sprintf("command %q must match %s", req.Command, execCommandIDPattern),
		}
	}
	profile := req.Profile
	cmd, ok := profile.Commands[req.Command]
	if !ok {
		return nil, &ExecLongRefusalError{
			Code: ExecLongRefusalBadCommand,
			Why:  fmt.Sprintf("command %q is not a command of exec profile %q (available: %s)", req.Command, profile.Project, strings.Join(sortedKeys(profile.Commands), ", ")),
		}
	}
	if cmd.LongTimeoutMS <= 0 {
		return nil, &ExecLongRefusalError{
			Code: ExecLongRefusalShortOnly,
			Why:  fmt.Sprintf("command %q is short-only: profile %q sets no long_timeout_ms (D-145-3)", req.Command, profile.Project),
		}
	}
	if cmd.LongTimeoutMS > m.maxTimeoutMS {
		return nil, &ExecLongRefusalError{
			Code: ExecLongRefusalCapExceeded,
			Why:  fmt.Sprintf("command %q long_timeout_ms %d exceeds operator cap %d ms (D-145-3)", req.Command, cmd.LongTimeoutMS, m.maxTimeoutMS),
		}
	}
	normalized, err := MatchExecArgs(cmd.ExecCommand, req.Args)
	if err != nil {
		return nil, &ExecLongRefusalError{
			Code: ExecLongRefusalBadArgs,
			Why:  fmt.Sprintf("command %q: %v", req.Command, err),
		}
	}

	sandbox := req.Sandbox
	if req.Tools != nil {
		var resolvedProfile *ExecProfile
		var why string
		sandbox, resolvedProfile, why, err = req.Tools.resolve(ctx, profile.Project, req.Worktree)
		if err != nil {
			return nil, execFailure(FailExecTools, "the per-call re-check of the exec tools failed", err, execDisclosedFor(sandbox, cmd))
		}
		if why != "" {
			return nil, &ExecLongRefusalError{Code: ExecLongRefusalBadCommand, Why: why}
		}
		if resolvedProfile == nil {
			return nil, &ExecLongRefusalError{Code: ExecLongRefusalBadCommand, Why: fmt.Sprintf("unknown exec project %q", profile.Project)}
		}
		profile = resolvedProfile
		cmd = profile.Commands[req.Command]
		if cmd.LongTimeoutMS <= 0 {
			return nil, &ExecLongRefusalError{
				Code: ExecLongRefusalShortOnly,
				Why:  fmt.Sprintf("command %q is short-only: profile %q sets no long_timeout_ms (D-145-3)", req.Command, profile.Project),
			}
		}
		if cmd.LongTimeoutMS > m.maxTimeoutMS {
			return nil, &ExecLongRefusalError{
				Code: ExecLongRefusalCapExceeded,
				Why:  fmt.Sprintf("command %q long_timeout_ms %d exceeds operator cap %d ms (D-145-3)", req.Command, cmd.LongTimeoutMS, m.maxTimeoutMS),
			}
		}
	}

	emitted := EmitExecArgs(cmd.ExecCommand, normalized)
	seen := execDisclosedFor(sandbox, cmd)
	if err := sandbox.Verify(); err != nil {
		return nil, execFailure(FailExecStackDrift, "unreadable", err, seen)
	}
	if err := verifyFileDigest(cmd.Argv0, cmd.Argv0SHA256); err != nil {
		return nil, execFailure(FailExecStackDrift, "unreadable", err, seen)
	}

	// Reserve episode + process-wide pool slot atomically before snapshotting.
	runID, err := mintExecLongRunID()
	if err != nil {
		return nil, fmt.Errorf("broker: exec long start: mint run id: %w", err)
	}
	m.mu.Lock()
	if m.shuttingDown {
		m.mu.Unlock()
		return nil, &ExecLongRefusalError{
			Code: ExecLongRefusalShutdown,
			Why:  "exec long manager is shutting down",
		}
	}
	if active := m.activeByEpisode[req.Episode]; len(active) >= m.maxPerEpisode {
		m.mu.Unlock()
		return nil, &ExecLongRefusalError{
			Code: ExecLongRefusalEpisodeBusy,
			Why:  fmt.Sprintf("episode %q already has an active long run %s (limit %d)", req.Episode, active[0], m.maxPerEpisode),
		}
	}
	if m.activeCount >= m.maxConcurrent {
		m.mu.Unlock()
		return nil, &ExecLongRefusalError{
			Code: ExecLongRefusalPoolFull,
			Why:  fmt.Sprintf("long-run pool is full (%d/%d active)", m.activeCount, m.maxConcurrent),
		}
	}
	m.pruneRunsLocked(time.Now())
	m.activeCount++
	m.activeByEpisode[req.Episode] = append(m.activeByEpisode[req.Episode], runID)
	m.startingWg.Add(1)
	m.mu.Unlock()

	committed := false
	var cleanupSnapshotDir, cleanupSettingsPath, cleanupGitdir, recordPath string
	defer func() {
		if !committed {
			removeSnapshotDir(cleanupGitdir)
			if cleanupSnapshotDir != "" {
				removeSnapshotDir(cleanupSnapshotDir)
			}
			if cleanupSettingsPath != "" {
				_ = os.Remove(cleanupSettingsPath)
			}
			if recordPath != "" {
				_ = os.Remove(recordPath)
			}
			m.mu.Lock()
			m.releaseSlotLocked(req.Episode, runID)
			m.mu.Unlock()
		}
		m.startingWg.Done()
	}()

	home := req.OperatorHome
	if home == "" {
		h, err := os.UserHomeDir()
		if err != nil {
			return nil, fmt.Errorf("broker: exec long start: operator HOME: %w", err)
		}
		if home, err = filepath.EvalSymlinks(h); err != nil {
			return nil, fmt.Errorf("broker: exec long start: operator HOME: %w", err)
		}
	}
	worktreeCanon, err := filepath.EvalSymlinks(req.Worktree)
	if err != nil {
		return nil, fmt.Errorf("broker: exec long start: resolve worktree: %w", err)
	}
	stateCanon, err := filepath.EvalSymlinks(req.StateDir)
	if err != nil {
		return nil, fmt.Errorf("broker: exec long start: resolve state dir: %w", err)
	}
	workspaceRoot := req.WorkspaceRoot
	if workspaceRoot == "" {
		workspaceRoot = filepath.Dir(worktreeCanon)
	} else if wr, err := filepath.EvalSymlinks(workspaceRoot); err == nil {
		workspaceRoot = wr
	}

	cacheDir := filepath.Join(stateCanon, "exec-cache", req.Episode, profile.Project)
	if err := prepareExecLongCache(cacheDir, profile); err != nil {
		return nil, execFailure(FailExecCache, "the episode cache cannot be prepared", err, seen)
	}

	runDir := filepath.Join(cacheDir, "runs", runID)
	settingsPath := filepath.Join(stateCanon, "exec", req.Episode+"."+profile.Project+"."+runID+".srt.json")
	gitBase, err := captureSnapshotGitBase(ctx, worktreeCanon)
	if err != nil {
		return nil, fmt.Errorf("broker: exec long start: capture snapshot git base: %w", err)
	}
	staged := execLongStaged{RunDir: runDir, SettingsPath: settingsPath, BaseSHA: gitBase.sha}
	if gitBase.common != "" {
		staged.GitDir = filepath.Join(stateCanon, "exec-runs", req.Episode, runID+".gitdir")
	}
	recordPath = execLongRecordPath(stateCanon, req.Episode, runID)
	recordedArgv := append(append([]string(nil), cmd.Argv...), emitted...)
	rec := execLongRecord{
		Schema: execLongRecordSchema, RunID: runID, Episode: req.Episode,
		Status: execLongIntent, Command: req.Command, Argv: recordedArgv,
		Staged: staged, CreatedAtMS: time.Now().UnixMilli(),
	}
	if err := publishExecLongStart(ctx, recordPath, rec); err != nil {
		return nil, err
	}
	cleanupSnapshotDir = runDir
	if err := os.MkdirAll(runDir, 0o700); err != nil {
		return nil, execFailure(FailExecCache, "the run snapshot directory cannot be created", err, seen)
	}
	if err := observeExecLong(ctx, "mkdir", rec); err != nil {
		return nil, err
	}
	snapshotTree := filepath.Join(runDir, "tree")

	clone := m.cloneFn
	if clone == nil {
		clone = snapshotWorktreeDir
	}
	if err := clone(ctx, worktreeCanon, snapshotTree, m.snapshotMaxBytes); err != nil {
		var tooLarge *execSnapshotTooLargeError
		if errors.As(err, &tooLarge) {
			return nil, &ExecLongRefusalError{
				Code: ExecLongRefusalSnapshotSize,
				Why:  tooLarge.Error(),
			}
		}
		return nil, fmt.Errorf("broker: exec long start: snapshot worktree: %w", err)
	}
	snapshotCanon, err := filepath.EvalSymlinks(snapshotTree)
	if err != nil {
		return nil, fmt.Errorf("broker: exec long start: resolve snapshot: %w", err)
	}
	var scope gitScope
	if gitBase.common != "" {
		cleanupGitdir = staged.GitDir
		scope = gitScope{root: snapshotCanon, gitDir: cleanupGitdir, workTree: snapshotCanon}
		if err := gitBase.init(ctx, scope); err != nil {
			return nil, fmt.Errorf("broker: exec long start: initialize snapshot gitdir: %w", err)
		}
	}
	snapshotDigest, err := computeSnapshotDigest(ctx, snapshotCanon)
	if err != nil {
		return nil, fmt.Errorf("broker: exec long start: digest snapshot: %w", err)
	}

	cwd, err := projectDirInRoot(snapshotCanon, profile.Root)
	if err != nil {
		return nil, execFailure(FailProjectRoot, fmt.Sprintf("root %q is not a directory inside the snapshot", profile.Root), err, seen)
	}

	readRoots := []string{}
	for _, r := range profile.ReadRoots {
		real, err := filepath.EvalSymlinks(r)
		if err != nil {
			return nil, fmt.Errorf("broker: exec long start: read_root %q: %w", r, err)
		}
		readRoots = append(readRoots, r, real)
	}

	settingsBytes, err := renderExecSettings(execSettingsSpec{
		Worktree:      snapshotCanon,
		Cache:         cacheDir,
		OperatorHome:  home,
		StateDir:      stateCanon,
		WorkspaceRoot: workspaceRoot,
		ReadRoots:     dedupe(readRoots),
		Protected:     profile.Protected,
		DenyRead:      profile.DenyRead,
		SeccompDir:    sandbox.SeccompDir(hostGOOS(), hostGOARCH()),
		GOOS:          hostGOOS(),
	})
	if err != nil {
		return nil, err
	}
	if err := os.MkdirAll(filepath.Dir(settingsPath), 0o700); err != nil {
		return nil, err
	}
	cleanupSettingsPath = settingsPath
	settingsDigest, err := writeExecSettings(settingsPath, settingsBytes)
	if err != nil {
		return nil, execFailure(FailExecSettingsDrift, "unreadable", err, seen)
	}

	// Row 184 & Row 156 probes on the snapshot before spawning the child.
	probeCtx := scope.withContext(ctx)
	probe := beginWorktreeDelta(probeCtx, snapshotCanon)
	var baseline *protectedBaseline
	var beforeProtected protectedCheck
	if len(profile.Protected) > 0 {
		if req.Baseline != nil {
			bCopy := *req.Baseline
			baseline = &bCopy
		} else {
			bCtx, bCancel := context.WithTimeout(probeCtx, protectedBaselineTimeout)
			b := captureProtectedBaseline(bCtx, "", snapshotCanon, profile.Protected)
			bCancel()
			baseline = &b
		}
		if baseline.err == nil {
			beforeProtected = checkProtectedInRoot(probeCtx, snapshotCanon, baseline, profile.Protected)
		}
	}

	// Check shutdown before spawning the child process.
	m.mu.Lock()
	if m.shuttingDown {
		m.mu.Unlock()
		return nil, &ExecLongRefusalError{
			Code: ExecLongRefusalShutdown,
			Why:  "exec long manager is shutting down",
		}
	}
	m.mu.Unlock()

	maxOutput := req.MaxOutputBytes
	if maxOutput <= 0 {
		maxOutput = DefaultExecMaxOutputBytes
	}
	capture := newCaptureHeadTail(execHeadBytes, execTailBytes, maxOutput)
	argvExec := append(append([]string{cmd.Argv0}, cmd.Argv[1:]...), emitted...)
	launch := buildExecLaunch(sandbox.CLI(), settingsPath, buildExecChildEnv(cacheDir, profile), argvExec, execLongTrampoline)

	cmdExec := exec.Command(sandbox.Node, launch...)
	cmdExec.Dir = cwd
	cmdExec.Env = execHostEnv()
	cmdExec.Stdout = capture.stdout
	cmdExec.Stderr = capture.stderr
	cmdExec.WaitDelay = pipeCloseGrace
	cmdExec.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}

	gateRead, gateWrite, err := os.Pipe()
	if err != nil {
		return nil, err
	}
	defer gateRead.Close()
	defer gateWrite.Close()
	cmdExec.Stdin = gateRead

	if err := ctx.Err(); err != nil {
		return nil, err
	}
	if err := cmdExec.Start(); err != nil {
		return nil, execFailure(FailSandboxStart, "the sandbox could not be started", err, seen)
	}
	_ = gateRead.Close()
	startedAt := time.Now()
	pgid := cmdExec.Process.Pid
	defer func() {
		if !committed {
			_ = killGroup(pgid)
			_ = gateWrite.Close()
			reaped := make(chan struct{})
			go func() {
				_ = cmdExec.Wait()
				close(reaped)
			}()
			timer := time.NewTimer(2 * pipeCloseGrace)
			defer timer.Stop()
			select {
			case <-reaped:
			case <-timer.C:
				return
			}
			// Descendants can remain in the group until their new parent reaps them.
			tick := time.NewTicker(10 * time.Millisecond)
			defer tick.Stop()
			for !procbound.GroupEmpty(pgid) {
				select {
				case <-timer.C:
					return
				case <-tick.C:
				}
			}
		}
	}()
	rec.PID, rec.PGID = pgid, pgid
	rec.SpawnedAtMS = startedAt.UnixMilli()
	birth, live := agentrun.ProcessIdentity(pgid)
	if !live || birth == "" {
		return nil, execFailure(FailSandboxStart, "cannot identify gated sandbox process", nil, seen)
	}
	rec.Birth = birth
	if err := observeExecLong(ctx, "beforeGatedRecord", rec); err != nil {
		return nil, err
	}
	rec.Status = execLongGated
	if err := publishExecLongStart(ctx, recordPath, rec); err != nil {
		return nil, err
	}
	rec.Status = ExecLongStatusRunning
	rec.StartedAtMS, rec.CapMS = startedAt.UnixMilli(), cmd.LongTimeoutMS
	rec.DeadlineMS = rec.StartedAtMS + int64(rec.CapMS)
	if err := publishExecLongStart(ctx, recordPath, rec); err != nil {
		return nil, err
	}
	if err := observeExecLong(ctx, "beforeRelease", rec); err != nil {
		return nil, err
	}

	configuredArgv0 := cmd.ConfiguredArgv0
	if configuredArgv0 == "" {
		configuredArgv0 = cmd.Argv0
	}
	configuredNode := sandbox.NodeConfigured
	if configuredNode == "" {
		configuredNode = sandbox.Node
	}
	profileMeta := execResultProfile{
		Project:     profile.Project,
		Digest:      profile.Digest,
		Command:     req.Command,
		Argv0:       configuredArgv0,
		Argv0Target: cmd.Argv0,
		Argv0SHA256: cmd.Argv0SHA256,
	}
	sandboxMeta := execResultSandbox{
		Node:           configuredNode,
		NodeTarget:     sandbox.Node,
		NodeSHA256:     sandbox.NodeSHA256,
		Runtime:        ExecSandboxPackage,
		Version:        sandbox.Version,
		CLISHA256:      sandbox.CLISHA256,
		SettingsDigest: settingsDigest,
		ReadFence:      true,
		Network:        "none",
	}

	run := &execLongRun{
		runID:             runID,
		episode:           req.Episode,
		command:           req.Command,
		argv:              recordedArgv,
		profileMeta:       profileMeta,
		sandboxMeta:       sandboxMeta,
		startedAt:         startedAt,
		capMS:             cmd.LongTimeoutMS,
		pgid:              pgid,
		cmd:               cmdExec,
		capture:           capture,
		snapshotDir:       runDir,
		snapshotTree:      snapshotCanon,
		settingsPath:      settingsPath,
		gitScope:          scope,
		recordPath:        recordPath,
		record:            rec,
		snapshotDigest:    snapshotDigest,
		probe:             probe,
		baseline:          baseline,
		protectedPatterns: append([]string(nil), profile.Protected...),
		protectedBefore:   beforeProtected,
		done:              make(chan struct{}),
		cancelCh:          make(chan string, 1),
		status:            ExecLongStatusRunning,
	}

	m.mu.Lock()
	if m.shuttingDown {
		m.mu.Unlock()
		return nil, &ExecLongRefusalError{
			Code: ExecLongRefusalShutdown,
			Why:  "exec long manager is shutting down",
		}
	}
	if err := ctx.Err(); err != nil {
		m.mu.Unlock()
		return nil, err
	}
	// EPIPE means the gated sandbox exited before the command could run.
	// The running record is durable, so let supervision collect its exit result.
	if _, err := gateWrite.WriteString("go\n"); err != nil && !errors.Is(err, syscall.EPIPE) {
		m.mu.Unlock()
		return nil, fmt.Errorf("broker: exec long: release gate: %w", err)
	}
	_ = gateWrite.Close()
	m.runs[runID] = run
	m.wg.Add(1)
	committed = true
	m.mu.Unlock()

	runCtx, cancelRun := context.WithDeadline(context.Background(), startedAt.Add(time.Duration(cmd.LongTimeoutMS)*time.Millisecond))
	go m.superviseRun(run, runCtx, cancelRun)

	return &ExecLongStartResponse{
		RunID:          runID,
		Status:         ExecLongStatusRunning,
		SnapshotDigest: snapshotDigest,
		StartedAtMS:    startedAt.UnixMilli(),
		CapMS:          cmd.LongTimeoutMS,
		Argv:           append([]string(nil), recordedArgv...),
		Profile:        profileMeta,
		Sandbox:        sandboxMeta,
	}, nil
}

// Collect checks or long-polls a long run's status, optionally cancelling it.
// Episode ownership is strictly enforced; waitMS is clamped to 0..8000 ms.
func (m *ExecLongManager) Collect(ctx context.Context, episode, runID string, waitMS int, cancel bool) (*ExecLongCollectResponse, error) {
	if waitMS < 0 {
		waitMS = 0
	}
	if waitMS > ExecLongMaxWaitMS {
		waitMS = ExecLongMaxWaitMS
	}

	m.mu.Lock()
	m.pruneRunsLocked(time.Now())
	run, ok := m.runs[runID]
	if !ok {
		ref, known := m.registry[runID]
		m.mu.Unlock()
		if !known {
			return nil, &ExecLongRefusalError{
				Code: ExecLongRefusalNotFound,
				Why:  fmt.Sprintf("unknown long run %q", runID),
			}
		}
		if ref.episode != episode {
			return nil, execLongWrongEpisode(runID, episode)
		}
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		rec, err := readRunRecord(ref.path)
		if err != nil {
			return nil, fmt.Errorf("broker: exec long: collect registry: %w", err)
		}
		return &ExecLongCollectResponse{RunID: rec.RunID, Status: rec.Status, ElapsedMS: rec.ElapsedMS, Reason: rec.Reason, Result: rec.Result}, nil
	}
	if run.episode != episode {
		m.mu.Unlock()
		return nil, execLongWrongEpisode(runID, episode)
	}
	done := run.done
	alreadyTerminal := run.status != ExecLongStatusRunning
	m.mu.Unlock()

	if cancel && !alreadyTerminal {
		select {
		case run.cancelCh <- ExecLongStatusCancelled:
		default:
		}
		waitDur := time.Duration(waitMS) * time.Millisecond
		if waitDur < execLongCancelWaitFloor {
			waitDur = execLongCancelWaitFloor
		}
		timer := time.NewTimer(waitDur)
		select {
		case <-done:
		case <-timer.C:
		case <-ctx.Done():
		}
		timer.Stop()
	} else if !alreadyTerminal && waitMS > 0 {
		timer := time.NewTimer(time.Duration(waitMS) * time.Millisecond)
		select {
		case <-done:
		case <-timer.C:
		case <-ctx.Done():
		}
		timer.Stop()
	}

	m.mu.Lock()
	defer m.mu.Unlock()
	elapsed := run.elapsedMS
	if run.status == ExecLongStatusRunning {
		elapsed = time.Since(run.startedAt).Milliseconds()
	}
	resp := &ExecLongCollectResponse{
		RunID:     run.runID,
		Status:    run.status,
		ElapsedMS: elapsed,
		Reason:    run.reason,
	}
	if run.recordErr != nil {
		return nil, run.recordErr
	}
	if run.result != nil {
		resCopy := *run.result
		resp.Result = &resCopy
	}
	return resp, nil
}

func execLongWrongEpisode(runID, episode string) error {
	return &ExecLongRefusalError{
		Code: ExecLongRefusalOwnership,
		Why:  fmt.Sprintf("long run %q does not belong to episode %q", runID, episode),
	}
}

// Shutdown kills every active long-run process group, marks active runs
// `abandoned`, removes temporary snapshot directories and settings files, and
// waits for all supervisors to reap their children. Safe to call multiple times.
func (m *ExecLongManager) Shutdown() {
	m.mu.Lock()
	m.shuttingDown = true
	m.mu.Unlock()

	// Wait for any Start calls that passed the shutdown check before it flipped.
	m.startingWg.Wait()

	m.mu.Lock()
	active := make([]*execLongRun, 0, len(m.runs))
	for _, ids := range m.activeByEpisode {
		for _, id := range ids {
			if r, ok := m.runs[id]; ok {
				active = append(active, r)
			}
		}
	}
	m.mu.Unlock()

	for _, r := range active {
		select {
		case r.cancelCh <- ExecLongStatusAbandoned:
		default:
		}
	}

	m.wg.Wait()
}

func (m *ExecLongManager) superviseRun(run *execLongRun, runCtx context.Context, cancelRun context.CancelFunc) {
	defer m.wg.Done()
	defer cancelRun()

	waitCh := make(chan error, 1)
	go func() {
		waitCh <- run.cmd.Wait()
	}()

	reapAfterKill := func() error {
		_ = killGroup(run.pgid)
		timer := time.NewTimer(2 * pipeCloseGrace)
		defer timer.Stop()
		select {
		case err := <-waitCh:
			return err
		case <-timer.C:
			// Keep draining in the background so cmd.Wait eventually reaps the
			// direct child even if a signal is delayed.
			go func() { <-waitCh }()
			return nil
		}
	}

	var (
		status   string
		reason   string
		waitErr  error
		timedOut bool
		overflow bool
	)

	select {
	case waitErr = <-waitCh:
		status = ExecLongStatusFinished
		select {
		case <-run.capture.over:
			overflow = true
		default:
		}
	case <-runCtx.Done():
		status = ExecLongStatusTimedOut
		timedOut = true
		waitErr = reapAfterKill()
	case <-run.capture.over:
		status = ExecLongStatusFinished
		overflow = true
		waitErr = reapAfterKill()
	case cause := <-run.cancelCh:
		if cause == ExecLongStatusAbandoned {
			status = ExecLongStatusAbandoned
			reason = "daemon restarted"
		} else {
			status = ExecLongStatusCancelled
		}
		waitErr = reapAfterKill()
	}

	durationMS := time.Since(run.startedAt).Milliseconds()
	var res *execResult
	if status != ExecLongStatusAbandoned {
		r := execResult{
			DurationMS: durationMS,
			TimedOut:   timedOut,
			Argv:       append([]string(nil), run.argv...),
			Profile:    run.profileMeta,
			Sandbox:    run.sandboxMeta,
		}
		switch code, exited := handlerExitStatus(waitErr); {
		case timedOut:
			// ExitCode stays nil on timeout, matching short ExecHandler.
		case overflow:
			limit := "output"
			r.Limit = &limit
		case waitErr == nil:
			zero := 0
			r.ExitCode = &zero
		case exited:
			r.ExitCode = &code
		}
		out, errOut := run.capture.stdout.snapshot(), run.capture.stderr.snapshot()
		r.Stdout, r.StdoutBytes, r.StdoutTruncated, r.StdoutSHA256 = out.Text, out.Bytes, out.Truncated, out.SHA256
		r.Stderr, r.StderrBytes, r.StderrTruncated, r.StderrSHA256 = errOut.Text, errOut.Bytes, errOut.Truncated, errOut.SHA256

		if run.baseline != nil || run.probe != nil {
			finalizeCtx, cancelFinalize := context.WithTimeout(context.Background(), 10*time.Second)
			if run.baseline != nil {
				var after protectedCheck
				if run.baseline.err == nil {
					after = checkProtectedInRoot(run.gitScope.withContext(finalizeCtx), run.snapshotTree, run.baseline, run.protectedPatterns)
				}
				record := buildProtectedRecord(*run.baseline, run.protectedPatterns, protectedEnforced(hostGOOS()), run.protectedBefore, after)
				r.Protected = &record
			}
			if run.probe != nil {
				r.WorktreeDelta = run.probe.finish(finalizeCtx)
			}
			cancelFinalize()
		}
		res = &r
	}

	endedAt := time.Now()
	rec := run.record
	rec.Status, rec.Reason, rec.Result = status, reason, res
	rec.EndedAtMS, rec.ElapsedMS = endedAt.UnixMilli(), durationMS

	// Clean up run-scoped snapshot tree and settings file once terminal results
	// have been captured (or immediately on abandonment).
	removeSnapshotDir(run.snapshotDir)
	removeSnapshotDir(run.gitScope.gitDir)
	_ = os.Remove(run.settingsPath)
	recordErr := writeRunRecord(run.recordPath, rec, nil)

	m.mu.Lock()
	run.status = status
	run.reason = reason
	run.elapsedMS = durationMS
	run.endedAt = endedAt
	run.recordErr = recordErr
	if recordErr == nil {
		m.registry[run.runID] = execLongRecordRef{episode: run.episode, path: run.recordPath}
	}
	run.result = res
	m.releaseSlotLocked(run.episode, run.runID)
	close(run.done)
	m.mu.Unlock()
}

func (m *ExecLongManager) pruneRunsLocked(now time.Time) {
	for id, run := range m.runs {
		if !run.endedAt.IsZero() && now.Sub(run.endedAt) > execLongRetention {
			delete(m.runs, id)
		}
	}
}

func (m *ExecLongManager) releaseSlotLocked(episode, runID string) {
	if ids, ok := m.activeByEpisode[episode]; ok {
		kept := ids[:0]
		removed := false
		for _, id := range ids {
			if id == runID {
				removed = true
				continue
			}
			kept = append(kept, id)
		}
		if len(kept) == 0 {
			delete(m.activeByEpisode, episode)
		} else {
			m.activeByEpisode[episode] = kept
		}
		if removed && m.activeCount > 0 {
			m.activeCount--
		}
	}
}

func mintExecLongRunID() (string, error) {
	var buf [16]byte
	if _, err := rand.Read(buf[:]); err != nil {
		return "", err
	}
	return hex.EncodeToString(buf[:]), nil
}

func execDisclosedFor(sb *ExecSandbox, cmd ExecProfileCommand) execDisclosed {
	if sb == nil {
		return execDisclosed{paths: []string{cmd.Argv0, cmd.ConfiguredArgv0}}
	}
	return execDisclosed{archive: sb.Dir, paths: []string{sb.Node, sb.NodeConfigured, cmd.Argv0, cmd.ConfiguredArgv0}}
}

func prepareExecLongCache(cacheDir string, profile *ExecProfile) error {
	for _, d := range []string{"home", "pycache", "npm"} {
		if err := os.MkdirAll(filepath.Join(cacheDir, d), 0o700); err != nil {
			return &HandlerFailure{Class: FailExecCache, Detail: d + ": cannot be created", Err: err}
		}
	}
	if err := ensureExecTmpDir(filepath.Join(cacheDir, "tmp")); err != nil {
		return err
	}
	for _, name := range sortedKeys(profile.Caches) {
		if profile.Caches[name].Seed != "" {
			continue
		}
		if err := os.MkdirAll(filepath.Join(cacheDir, name), 0o700); err != nil {
			return &HandlerFailure{Class: FailExecCache, Detail: name + ": cannot be created", Err: err}
		}
	}
	return nil
}

func projectDirInRoot(root, relRoot string) (string, error) {
	want := filepath.Join(root, relRoot)
	got, err := filepath.EvalSymlinks(want)
	if err != nil || got != want {
		return "", fmt.Errorf("broker: exec long: project root %q is not a directory inside the snapshot (%v)", want, err)
	}
	if info, err := os.Stat(got); err != nil || !info.IsDir() {
		return "", fmt.Errorf("broker: exec long: project root %q is not a directory", want)
	}
	return got, nil
}

func buildExecChildEnv(cacheDir string, profile *ExecProfile) []string {
	kv := []string{
		"HOME=" + filepath.Join(cacheDir, "home"),
		"TMPDIR=" + filepath.Join(cacheDir, "tmp"),
		"PATH=" + strings.Join(profile.Path, ":"),
		"LANG=C.UTF-8",
		"LC_ALL=C.UTF-8",
		"PYTHONPYCACHEPREFIX=" + filepath.Join(cacheDir, "pycache"),
		"npm_config_cache=" + filepath.Join(cacheDir, "npm"),
		"CI=1",
		"NO_COLOR=1",
	}
	for _, name := range sortedKeys(profile.Env) {
		kv = append(kv, name+"="+profile.Env[name])
	}
	for _, name := range sortedKeys(profile.Caches) {
		kv = append(kv, name+"="+filepath.Join(cacheDir, name))
	}
	return kv
}

func buildExecLaunch(cliPath, settingsPath string, childEnv, argv []string, trampoline string) []string {
	line := []string{cliPath, "--settings", settingsPath, "--", "/bin/sh", "-c", trampoline, "world-exec"}
	line = append(line, childEnv...)
	return append(line, argv...)
}

func checkProtectedInRoot(ctx context.Context, root string, baseline *protectedBaseline, patterns []string) protectedCheck {
	git, err := worktreeGit()
	if err != nil {
		return protectedCheck{err: err}
	}
	return checkProtected(ctx, git, root, baseline.base, patterns, baseline.ignored)
}

type execSnapshotTooLargeError struct {
	Bytes int64
	Limit int64
}

func (e *execSnapshotTooLargeError) Error() string {
	return fmt.Sprintf("worktree snapshot copy exceeded size limit (%d bytes > %d bytes limit)", e.Bytes, e.Limit)
}

// snapshotWorktreeDir clones src to dst: on darwin it tries APFS clonefile
// (`cp -c -R`), falling back cleanly to a size-bounded recursive copy when
// APFS clone is unavailable (non-APFS volume, cross-device, or non-darwin OS).
func snapshotWorktreeDir(ctx context.Context, src, dst string, maxBytes int64) error {
	if runtime.GOOS == "darwin" {
		if err := cloneAPFS(ctx, src, dst); err == nil {
			return nil
		}
		removeSnapshotDir(dst)
	}
	return copySnapshotTree(ctx, src, dst, maxBytes)
}

func cloneAPFS(ctx context.Context, src, dst string) error {
	cpPath := "/bin/cp"
	if _, err := os.Stat(cpPath); err != nil {
		var lookErr error
		cpPath, lookErr = exec.LookPath("cp")
		if lookErr != nil {
			return lookErr
		}
	}
	timeout := execLongSnapshotTimeout
	if deadline, ok := ctx.Deadline(); ok {
		if rem := time.Until(deadline); rem < timeout {
			timeout = rem
		}
	}
	if timeout <= 0 {
		return context.DeadlineExceeded
	}
	_, err := runBounded(ctx, handlerBounds{execTimeout: timeout}, handlerCommand{
		path: cpPath,
		args: []string{"-c", "-R", "--", src, dst},
		dir:  filepath.Dir(dst),
		env:  execHostEnv(),
	})
	return err
}

// copySnapshotTree recursively copies src to dst preserving directories,
// regular file permissions, and symlinks without following symlinks. It stops
// and returns *execSnapshotTooLargeError if total copied bytes exceed maxBytes.
func copySnapshotTree(ctx context.Context, src, dst string, maxBytes int64) error {
	var copied int64
	return filepath.WalkDir(src, func(p string, d fs.DirEntry, err error) error {
		if ctxErr := ctx.Err(); ctxErr != nil {
			return ctxErr
		}
		if err != nil {
			return err
		}
		rel, err := filepath.Rel(src, p)
		if err != nil {
			return err
		}
		target := filepath.Join(dst, rel)
		switch t := d.Type(); {
		case t&fs.ModeSymlink != 0:
			link, err := os.Readlink(p)
			if err != nil {
				return err
			}
			return os.Symlink(link, target)
		case t.IsDir():
			info, err := d.Info()
			if err != nil {
				return err
			}
			mode := info.Mode().Perm() | 0o700
			return os.MkdirAll(target, mode)
		case t.IsRegular():
			info, err := d.Info()
			if err != nil {
				return err
			}
			if maxBytes > 0 && copied+info.Size() > maxBytes {
				return &execSnapshotTooLargeError{Bytes: copied + info.Size(), Limit: maxBytes}
			}
			in, err := os.Open(p)
			if err != nil {
				return err
			}
			out, err := os.OpenFile(target, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, info.Mode().Perm())
			if err != nil {
				_ = in.Close()
				return err
			}
			var n int64
			if maxBytes > 0 {
				rem := maxBytes - copied
				n, err = io.Copy(out, io.LimitReader(snapshotReader{ctx, in}, rem+1))
				if err == nil && n > rem {
					_ = out.Close()
					_ = in.Close()
					return &execSnapshotTooLargeError{Bytes: copied + n, Limit: maxBytes}
				}
			} else {
				n, err = io.Copy(out, snapshotReader{ctx, in})
			}
			closeErr := out.Close()
			_ = in.Close()
			if err != nil {
				return err
			}
			if closeErr != nil {
				return closeErr
			}
			copied += n
			return nil
		default:
			// Skip special files (sockets/FIFOs) rather than blocking on open.
			return nil
		}
	})
}

type snapshotReader struct {
	ctx context.Context
	in  io.Reader
}

func (r snapshotReader) Read(p []byte) (int, error) {
	if err := r.ctx.Err(); err != nil {
		return 0, err
	}
	return r.in.Read(p)
}

// computeSnapshotDigest computes a deterministic "sha256:<hex>" over the
// snapshot working tree in lexical order (skipping .git internals).
func computeSnapshotDigest(ctx context.Context, root string) (string, error) {
	h := sha256.New()
	err := filepath.WalkDir(root, func(p string, d fs.DirEntry, err error) error {
		if ctxErr := ctx.Err(); ctxErr != nil {
			return ctxErr
		}
		if err != nil {
			return err
		}
		if p == root {
			return nil
		}
		if d.Name() == ".git" {
			if d.IsDir() {
				return fs.SkipDir
			}
			return nil
		}
		rel, err := filepath.Rel(root, p)
		if err != nil {
			return err
		}
		rel = filepath.ToSlash(rel)
		switch t := d.Type(); {
		case t&fs.ModeSymlink != 0:
			target, err := os.Readlink(p)
			if err != nil {
				return err
			}
			fmt.Fprintf(h, "l %s %s\n", target, rel)
		case t.IsDir():
			fmt.Fprintf(h, "d  %s\n", rel)
		case t.IsRegular():
			info, err := d.Info()
			if err != nil {
				return err
			}
			file, err := os.Open(p)
			if err != nil {
				return err
			}
			hash := sha256.New()
			_, err = io.Copy(hash, snapshotReader{ctx, file})
			_ = file.Close()
			if err != nil {
				return err
			}
			sum := hex.EncodeToString(hash.Sum(nil))
			kind := "f"
			if info.Mode().Perm()&0o111 != 0 {
				kind = "x"
			}
			fmt.Fprintf(h, "%s %s %s\n", kind, sum, rel)
		}
		return nil
	})
	if err != nil {
		return "", err
	}
	return "sha256:" + hex.EncodeToString(h.Sum(nil)), nil
}

// removeSnapshotDir removes dir even if a command created read-only files or
// subdirectories inside the snapshot.
func removeSnapshotDir(dir string) {
	if dir == "" {
		return
	}
	if err := os.RemoveAll(dir); err == nil {
		return
	}
	_ = filepath.WalkDir(dir, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return nil
		}
		if d.IsDir() {
			_ = os.Chmod(p, 0o700)
		}
		return nil
	})
	_ = os.RemoveAll(dir)
}
