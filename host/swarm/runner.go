package swarm

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sync"
	"time"

	"github.com/sunholo-data/ailang-world/host/acp"
)

const (
	defaultRevokeTimeout = 10 * time.Second
	defaultCancelTimeout = 2 * time.Second
)

// WorkerLaunch contains the resolved execution inputs for a single swarm worker.
type WorkerLaunch struct {
	EpisodeID      string
	Worker         WorkerSpec
	PackageDir     string
	WorktreeDir    string
	WorldURL       string
	WorlddBin      string
	ChildToken     string
	ChildCredID    string
	TranscriptPath string
	BoardPath      string
	Prompt         string
}

// WorkerRunOutput captures the ACP session completion details of one worker.
type WorkerRunOutput struct {
	SessionID  string
	StopReason string
}

// WorkerDriver executes one narrowed swarm worker and streams its transcript.
type WorkerDriver interface {
	RunWorker(ctx context.Context, launch WorkerLaunch) (WorkerRunOutput, error)
}

// ACPWorkerDriver runs each worker via host/acp with WorldOnlyPermissionPolicy,
// synchronous Initialize + NewSession attaching World's mcp-stdio bridge with
// the worker's narrowed child token, Prompt, streaming acp.session_update
// transcripts, and Cancel on context cancellation.
type ACPWorkerDriver struct {
	// Stderr receives agent stderr output when launching subprocesses. Defaults
	// to io.Discard.
	Stderr io.Writer

	// OnUpdate, if non-nil, receives every session/update notification tagged
	// with the worker's name.
	OnUpdate func(workerName string, update acp.SessionUpdateParams)

	// Now provides the clock for ACP transcript timestamps. Defaults to time.Now.
	Now func() time.Time

	// StartClient optionally overrides subprocess startup (primarily for
	// in-process io.Pipe tests). When nil, acp.StartStdio is used.
	StartClient func(launch WorkerLaunch, opts acp.Options) (client *acp.Client, cleanup func() error, err error)
}

// WorldMCPServerConfig builds the ACP MCPServerConfig attaching World's
// mcp-stdio bridge authenticated with the worker's narrowed child token.
func WorldMCPServerConfig(worlddBin, worldURL, childToken string) acp.MCPServerConfig {
	bin := worlddBin
	if bin == "" {
		bin = DefaultWorlddBin
	}
	return acp.MCPServerConfig{
		Name:    "world",
		Command: bin,
		Args:    []string{"mcp-stdio", "--addr", normalizeWorldURL(worldURL)},
		Env: []acp.EnvVariable{
			{Name: "WORLD_SESSION", Value: childToken},
		},
	}
}

// RunWorker executes the full ACP lifecycle for one swarm worker.
func (d *ACPWorkerDriver) RunWorker(ctx context.Context, launch WorkerLaunch) (WorkerRunOutput, error) {
	var transcriptFile *os.File
	var transcriptWriter io.Writer
	if launch.TranscriptPath != "" {
		if err := os.MkdirAll(filepath.Dir(launch.TranscriptPath), 0o700); err != nil {
			return WorkerRunOutput{}, fmt.Errorf("swarm: create transcript dir for %s: %w", launch.Worker.Name, err)
		}
		f, err := os.OpenFile(launch.TranscriptPath, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o600)
		if err != nil {
			return WorkerRunOutput{}, fmt.Errorf("swarm: open transcript for %s: %w", launch.Worker.Name, err)
		}
		transcriptFile = f
		transcriptWriter = f
		defer func() { _ = transcriptFile.Close() }()
	}

	opts := acp.Options{
		TranscriptWriter: transcriptWriter,
		PermissionPolicy: acp.WorldOnlyPermissionPolicy,
		Now:              d.Now,
	}
	if d.OnUpdate != nil {
		workerName := launch.Worker.Name
		opts.OnUpdate = func(u acp.SessionUpdateParams) {
			d.OnUpdate(workerName, u)
		}
	}

	client, cleanup, err := d.start(launch, opts)
	if err != nil {
		return WorkerRunOutput{}, err
	}
	defer func() {
		_ = client.Close()
		if cleanup != nil {
			_ = cleanup()
		}
	}()

	if _, err := client.Initialize(ctx); err != nil {
		return WorkerRunOutput{}, fmt.Errorf("swarm: worker %s initialize: %w", launch.Worker.Name, err)
	}

	mcpServers := []acp.MCPServerConfig{
		WorldMCPServerConfig(launch.WorlddBin, launch.WorldURL, launch.ChildToken),
	}
	sess, err := client.NewSession(ctx, launch.WorktreeDir, mcpServers)
	if err != nil {
		return WorkerRunOutput{}, fmt.Errorf("swarm: worker %s session/new: %w", launch.Worker.Name, err)
	}

	// Send session/cancel if ctx cancels while Prompt is in flight.
	promptDone := make(chan struct{})
	cancelDone := make(chan struct{})
	go func() {
		defer close(cancelDone)
		select {
		case <-ctx.Done():
			cancelCtx, cancel := context.WithTimeout(detachedContext{}, defaultCancelTimeout)
			_ = client.Cancel(cancelCtx, sess.SessionID)
			cancel()
		case <-promptDone:
		}
	}()

	res, err := client.Prompt(ctx, sess.SessionID, launch.Prompt)
	close(promptDone)
	<-cancelDone
	if err != nil {
		return WorkerRunOutput{SessionID: sess.SessionID}, fmt.Errorf("swarm: worker %s prompt: %w", launch.Worker.Name, err)
	}

	return WorkerRunOutput{
		SessionID:  sess.SessionID,
		StopReason: res.StopReason,
	}, nil
}

func (d *ACPWorkerDriver) start(launch WorkerLaunch, opts acp.Options) (*acp.Client, func() error, error) {
	if d.StartClient != nil {
		return d.StartClient(launch, opts)
	}
	cmdArgs, err := launch.Worker.ResolvedCommand()
	if err != nil {
		return nil, nil, err
	}
	stderr := d.Stderr
	if stderr == nil {
		stderr = io.Discard
	}
	client, cmd, err := acp.StartStdio(cmdArgs[0], cmdArgs[1:], stderr, opts)
	if err != nil {
		return nil, nil, fmt.Errorf("swarm: start worker %s (%s): %w", launch.Worker.Name, cmdArgs[0], err)
	}
	cleanup := func() error {
		if cmd == nil || cmd.Process == nil {
			return nil
		}
		return cmd.Wait()
	}
	return client, cleanup, nil
}

// WorkerResult records the outcome of a single worker in a swarm run.
type WorkerResult struct {
	Name              string        `json:"name"`
	Agent             string        `json:"agent"`
	PackageDir        string        `json:"package_dir"`
	ChildCredentialID string        `json:"child_credential_id,omitempty"`
	SessionID         string        `json:"session_id,omitempty"`
	StopReason        string        `json:"stop_reason,omitempty"`
	TranscriptPath    string        `json:"transcript_path,omitempty"`
	Duration          time.Duration `json:"duration"`
	Revoked           bool          `json:"revoked"`
	Err               error         `json:"-"`
	Error             string        `json:"error,omitempty"`
}

// SwarmResult is the structured aggregate outcome of Runner.Run.
type SwarmResult struct {
	EpisodeID string         `json:"episode_id"`
	Workers   []WorkerResult `json:"workers"`
	Board     []BoardMessage `json:"board"`
}

// Runner coordinates M3 narrowing, shared board logging, concurrent worker
// execution, and fail-closed child token revocation.
type Runner struct {
	Narrower      Narrower
	Driver        WorkerDriver
	RevokeTimeout time.Duration
	Now           func() time.Time
}

// NewRunner creates a Runner with default HTTPNarrower and ACPWorkerDriver when
// either argument is nil.
func NewRunner(narrower Narrower, driver WorkerDriver) *Runner {
	if narrower == nil {
		narrower = &HTTPNarrower{}
	}
	if driver == nil {
		driver = &ACPWorkerDriver{}
	}
	return &Runner{
		Narrower:      narrower,
		Driver:        driver,
		RevokeTimeout: defaultRevokeTimeout,
		Now:           time.Now,
	}
}

// Run validates spec, narrows all worker tokens upfront (revoking already
// narrowed tokens fail-closed if any narrow fails), posts checkout entries,
// executes all workers concurrently, guarantees child token revocation on exit,
// and returns the structured SwarmResult.
func (r *Runner) Run(ctx context.Context, spec SwarmSpec) (SwarmResult, error) {
	if err := spec.Validate(); err != nil {
		return SwarmResult{EpisodeID: spec.EpisodeID}, err
	}

	narrower := r.Narrower
	if narrower == nil {
		narrower = &HTTPNarrower{}
	}
	driver := r.Driver
	if driver == nil {
		driver = &ACPWorkerDriver{}
	}
	nowFn := r.Now
	if nowFn == nil {
		nowFn = time.Now
	}

	board, err := openBoardWithClock(spec.BoardPath, nowFn)
	if err != nil {
		return SwarmResult{EpisodeID: spec.EpisodeID}, err
	}

	normDirs := make([]string, len(spec.Workers))
	for i, w := range spec.Workers {
		normDir, err := NormalizePackageDir(w.PackageDir)
		if err != nil {
			return SwarmResult{EpisodeID: spec.EpisodeID}, err
		}
		normDirs[i] = normDir
	}

	// Step 1: Narrow all worker tokens upfront. Fail closed on any error by
	// revoking every already-narrowed child token immediately.
	children := make([]NarrowedChild, 0, len(spec.Workers))
	for i, w := range spec.Workers {
		child, narrowErr := narrower.Narrow(ctx, NarrowRequest{
			WorldURL:        spec.WorldURL,
			ParentToken:     spec.ParentToken,
			PackageDir:      normDirs[i],
			BudgetOverrides: w.BudgetOverrides,
			TTLSeconds:      spec.TTLSeconds,
		})
		if narrowErr != nil {
			var revokeErrs []error
			for j := len(children) - 1; j >= 0; j-- {
				revCtx, revCancel := context.WithTimeout(detachedContext{}, r.revokeTimeout())
				if revErr := narrower.Revoke(revCtx, RevokeRequest{
					WorldURL:          spec.WorldURL,
					ParentToken:       spec.ParentToken,
					ChildCredentialID: children[j].ChildCredentialID,
					Reclaim:           true,
				}); revErr != nil {
					revokeErrs = append(revokeErrs, fmt.Errorf("revoke %s: %w", spec.Workers[j].Name, revErr))
				}
				revCancel()
			}
			_, _ = board.Post(BoardMessage{
				From:       "coordinator",
				Kind:       KindError,
				PackageDir: normDirs[i],
				Body:       fmt.Sprintf("narrow failed for worker %s: %v", w.Name, narrowErr),
			})
			allErrs := append([]error{fmt.Errorf("swarm: narrow worker %s: %w", w.Name, narrowErr)}, revokeErrs...)
			return SwarmResult{
				EpisodeID: spec.EpisodeID,
				Board:     board.Snapshot(),
			}, errors.Join(allErrs...)
		}
		children = append(children, child)
	}

	// Step 2: Post checkout entries on the shared board for every narrowed worker.
	for i, w := range spec.Workers {
		if _, err := board.Post(BoardMessage{
			From:       "coordinator",
			Kind:       KindCheckout,
			PackageDir: normDirs[i],
			Body:       fmt.Sprintf("checked out package:%s for worker %s (child %s)", normDirs[i], w.Name, children[i].ChildCredentialID),
		}); err != nil {
			// Revoke all narrowed tokens before returning.
			for j := len(children) - 1; j >= 0; j-- {
				revCtx, revCancel := context.WithTimeout(detachedContext{}, r.revokeTimeout())
				_ = narrower.Revoke(revCtx, RevokeRequest{
					WorldURL:          spec.WorldURL,
					ParentToken:       spec.ParentToken,
					ChildCredentialID: children[j].ChildCredentialID,
					Reclaim:           true,
				})
				revCancel()
			}
			return SwarmResult{
				EpisodeID: spec.EpisodeID,
				Board:     board.Snapshot(),
			}, err
		}
	}

	// Step 3: Launch all workers concurrently and guarantee revocation on exit.
	results := make([]WorkerResult, len(spec.Workers))
	sessionsDir := spec.sessionsDir()
	worlddBin := spec.worlddBin()

	var wg sync.WaitGroup
	wg.Add(len(spec.Workers))
	for i := range spec.Workers {
		idx := i
		w := spec.Workers[idx]
		pkgDir := normDirs[idx]
		child := children[idx]

		go func() {
			defer wg.Done()
			started := nowFn()

			var transcriptPath string
			if sessionsDir != "" {
				transcriptPath = filepath.Join(sessionsDir, fmt.Sprintf("%s.worker-%s.transcript.jsonl", spec.EpisodeID, w.Name))
			}

			res := WorkerResult{
				Name:              w.Name,
				Agent:             w.Agent,
				PackageDir:        pkgDir,
				ChildCredentialID: child.ChildCredentialID,
				TranscriptPath:    transcriptPath,
			}

			var runOut WorkerRunOutput
			var runErr error

			defer func() {
				revCtx, revCancel := context.WithTimeout(detachedContext{}, r.revokeTimeout())
				revErr := narrower.Revoke(revCtx, RevokeRequest{
					WorldURL:          spec.WorldURL,
					ParentToken:       spec.ParentToken,
					ChildCredentialID: child.ChildCredentialID,
					Reclaim:           true,
				})
				revCancel()
				if revErr == nil {
					res.Revoked = true
				}

				res.SessionID = runOut.SessionID
				res.StopReason = runOut.StopReason
				res.Duration = nowFn().Sub(started)

				combinedErr := errors.Join(runErr, revErr)
				res.Err = combinedErr
				if combinedErr != nil {
					res.Error = combinedErr.Error()
					_, _ = board.Post(BoardMessage{
						From:       "coordinator",
						Kind:       KindError,
						PackageDir: pkgDir,
						Body:       fmt.Sprintf("worker %s failed: %v", w.Name, combinedErr),
					})
				} else {
					_, _ = board.Post(BoardMessage{
						From:       "coordinator",
						Kind:       KindCheckin,
						PackageDir: pkgDir,
						Body:       fmt.Sprintf("worker %s completed (stop_reason=%s, session=%s)", w.Name, runOut.StopReason, runOut.SessionID),
					})
				}
				results[idx] = res
			}()

			launch := WorkerLaunch{
				EpisodeID:      spec.EpisodeID,
				Worker:         w,
				PackageDir:     pkgDir,
				WorktreeDir:    spec.WorktreeDir,
				WorldURL:       spec.WorldURL,
				WorlddBin:      worlddBin,
				ChildToken:     child.Token,
				ChildCredID:    child.ChildCredentialID,
				TranscriptPath: transcriptPath,
				BoardPath:      spec.BoardPath,
				Prompt:         buildWorkerPrompt(w, pkgDir, spec.BoardPath),
			}
			runOut, runErr = driver.RunWorker(ctx, launch)
		}()
	}

	wg.Wait()

	var errs []error
	for _, wr := range results {
		if wr.Err != nil {
			errs = append(errs, fmt.Errorf("worker %s: %w", wr.Name, wr.Err))
		}
	}

	return SwarmResult{
		EpisodeID: spec.EpisodeID,
		Workers:   results,
		Board:     board.Snapshot(),
	}, errors.Join(errs...)
}

func (r *Runner) revokeTimeout() time.Duration {
	if r != nil && r.RevokeTimeout > 0 {
		return r.RevokeTimeout
	}
	return defaultRevokeTimeout
}

func buildWorkerPrompt(w WorkerSpec, pkgDir, boardPath string) string {
	if boardPath == "" {
		return fmt.Sprintf("You are swarm worker %q confined to package:%s.\n\nTask:\n%s", w.Name, pkgDir, w.Task)
	}
	return fmt.Sprintf("You are swarm worker %q confined to package:%s (shared board: %s).\n\nTask:\n%s", w.Name, pkgDir, boardPath, w.Task)
}

// detachedContext is a non-cancelable base context used solely as the parent
// of a bounded context.WithTimeout for fail-closed cleanup (revoking child
// tokens and sending session/cancel after parent ctx cancellation) without
// introducing a bare context.Background() root.
type detachedContext struct{}

func (detachedContext) Deadline() (time.Time, bool) { return time.Time{}, false }
func (detachedContext) Done() <-chan struct{}       { return nil }
func (detachedContext) Err() error                  { return nil }
func (detachedContext) Value(any) any               { return nil }
