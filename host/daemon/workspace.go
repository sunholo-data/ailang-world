package daemon

// Row 134 M4b (w-software-engineering-domain §4.3, D-SE-1 A, D-SE-4 A): the
// production handler registry for the software-engineering tools.
//
// `serve --workspace-root DIR --tool-ailang-bin PATH` binds episode E to the
// worktree DIR/E. For each episode the daemon renders the §4.3 policy at
// <db-dir>/policies/E.toml (mode 0600), points AILANG_CACHE_DIR at
// <db-dir>/cache/E (and TMPDIR at its tmp/, row 197), and binds the
// Workspace.*/Ailang.* effect names (ailangToolEffects) to
// one broker.AilangToolHandler running the ARCHIVED tool binary. Anything
// short of that — a flag missing, an episode id outside the grammar, a
// worktree that is absent, not a directory, or reached through a symlink —
// leaves the AILANG names unbound, so the coordinator refuses a declared
// AILANG effect (R8) before the plan or any effect runs. Row 152: the two
// families are bound independently. Workspace.Exec needs only the episode
// worktree, so it is bound whenever that resolves, even when the AILANG
// handler cannot be built (module root, package cache, policy, summary).
// No confinement is added here:
// path, symlink, .git and deny-glob confinement stay AILANG's own (§4.3).

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"maps"
	"strings"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"sort"
	"sync"
	"time"

	"github.com/sunholo-data/ailang-world/host/archive"
	"github.com/sunholo-data/ailang-world/host/broker"
	"github.com/sunholo-data/ailang-world/host/hashref"
	"github.com/sunholo-data/ailang-world/host/pins"
	"github.com/sunholo-data/ailang-world/host/taskbridge"
	"github.com/sunholo-data/ailang-world/host/worktree"
)

// ToolBinaryRelease is the only tool-binary release the confinement matrix
// and the run outcome shapes were measured on (V32–V39, V49, V52–V63 on
// v0.51.0; re-proved on v0.52.1 by the row-134 design §13, V69–V80, in row 135
// M0; on v0.54.15 by row 139 D7's compatibility gate; on v0.64.1 by the same gate,
// attended 2026-11-29). A different release
// changes those facts, so startup refuses it (R-SE-8: never widen; stay on the
// last binary that passed AC4.1).
// Since row 139 M1 it is the release manifest's `tool` role
// (pins/ailang-releases.json); a var only because it is derived.
var ToolBinaryRelease = pins.VersionLine(pins.RoleTool)

// workspaceHandlerBudget bounds one episode handler's construction: the
// policy write plus the one `policy-tool` summary subprocess (~0.1 s, M4a).
// It is a var only as a test seam (production value 3 s; tests set it with
// withHandlerBudget, never concurrently with a build).
var workspaceHandlerBudget = 3 * time.Second

// episodeIDPattern is the §4.3 episode grammar: an episode id names one
// directory directly under the workspace root, never a path.
var episodeIDPattern = regexp.MustCompile(`^[a-z0-9][a-z0-9-]{0,63}$`)

// ailangToolEffects are the nine effect names an episode's AILANG tool
// handler serves: row 134's six, row 135's Ailang.RunEnv and Ailang.RunNet,
// and row 191a's Workspace.Delete. All nine are bound together whenever the
// episode's AILANG handler is built (R8 refuses a plan whose declared effects
// lack a handler, and ailang-run declares all three run effects); the
// operator's run allowlist is enforced inside the handler, never by leaving a
// name unregistered (§4.2). When the handler cannot be built (row 152) none of
// the nine is bound and R8 refuses only the AILANG transitions.
var ailangToolEffects = []string{
	broker.EffectWorkspaceRead, broker.EffectWorkspaceWrite, broker.EffectWorkspaceDelete, broker.EffectAilangCheck,
	broker.EffectAilangRun, broker.EffectAilangRunEnv, broker.EffectAilangRunNet,
	broker.EffectAilangDiscover, broker.EffectAilangCLI,
}

// workspaceEffects are the eleven names an episode's registry binds: the nine
// above plus row 140's Workspace.Exec, bound whenever the episode worktree
// resolves, independently of the AILANG handler (row 152; workspace-exec
// declares only it). With no exec profile configured its handler is
// broker.ExecUnconfiguredHandler: a typed refusal that spawns nothing, never
// an unregistered name; with one, the episode's broker.ExecHandler.
var workspaceEffects = append(append([]string(nil), ailangToolEffects...), broker.EffectWorkspaceExec, broker.EffectWorkspaceExecLong)

// workspaceTools is the resolved --workspace-root/--tool-ailang-bin pair.
// The zero value (either half missing) serves no effect.
type workspaceTools struct {
	root     string // canonical workspace root, "" when --workspace-root is unset
	bin      string // archived tool binary path, "" when --tool-ailang-bin is unset
	binRef   hashref.HashRef
	stateDir string // canonical <db-dir>: policies/ and cache/ live here
	// examplesDir is the canonical --examples-dir, "" when none is configured
	// (examples-search then refuses, broker.NoExamplesCorpusRefusal).
	examplesDir string
	skillsDir   string
	// runCaps is the operator's ailang-run allowlist (row 135 §4.6), handed
	// to every episode's handler; the zero value admits IO/FS runs only.
	runCaps broker.RunCapsConfig
	// exec is the Workspace.Exec configuration (row 140): nil, the default,
	// binds the typed unconfigured refusal (broker.ExecUnconfiguredHandler).
	// The `serve --exec-*` flags fill it after their startup checks and the
	// startup probe (configureExec).
	exec *workspaceExec
	// moduleRoot and episodeModuleRoot are the --workspace-module-root and
	// --workspace-episode-module-root values (row 141 M1), validated at
	// startup; empty means the episode worktree itself is the sandbox.
	moduleRoot        string
	episodeModuleRoot map[string]string
	// packageCache and packageCacheDigest are the canonical
	// --workspace-package-cache and its startup digest (row 141 M2); "" when
	// unset.
	packageCache       string
	packageCacheDigest string
	errLog             io.Writer
	ephemeralContainer bool
	taskBridge         *taskbridge.Client
	taskBridgeMCPPorts []int

	// mu guards handler and ailangBuild only. It is never held across the
	// AILANG build's subprocess, so one episode's stuck build blocks neither
	// another episode nor exec construction (row 152 M2).
	mu          sync.Mutex
	handler     map[string]episodeTool  // episode id -> constructed handler
	ailangBuild map[string]*ailangBuild // episode id -> the build in flight

	packageTools sync.Map // package binding digest -> *broker.StagedPackageFileTool

	// execMu guards execH only. It is never held with mu, so exec
	// construction never waits behind an AILANG build (row 152).
	execMu sync.Mutex
	execH  map[string]episodeTool // episode id -> constructed exec handler

	// bindingFor reads an episode's minted exec profile binding at request
	// time (row 189 M2); nil means every episode is unbound. New wires it to
	// Daemon.episodeBinding.
	bindingFor func(episodeID string) (execBinding, error)
	contextFor func(episodeID, epRoot string) broker.Handler
	historyFor func(episodeID, epRoot string) broker.Handler
}

// ailangBuild is one in-flight AILANG handler build. Callers for the same
// episode, module root and protected set share it: the first runs the build, the rest wait on
// done and take its result. A failure is never cached: the entry is dropped
// when the build returns, so the next Binder open builds again.
type ailangBuild struct {
	root      string
	protected []string // copied rebased set used by this build
	denyRead  []string // copied rebased set used by this build
	done      chan struct{}
	tool      broker.Handler
	err       error
	waiters   int // callers joined onto this build; written under mu, read by tests
}

// workspaceExec is the verified exec profiles and the archived sandbox that
// runs them (row 140 §4.6).
type workspaceExec struct {
	long      *broker.ExecLongManager
	toolState *broker.ExecToolState
	tools     map[string]string // immutable real paths captured at startup (row 223a)
	// profile is the episode default: the only profile, when exactly one is
	// configured (nil with several, or beside a left-out one).
	profile *broker.ExecProfile
	// byProject is every loaded profile; episodeProject the
	// --exec-episode-project map.
	byProject      map[string]*broker.ExecProfile
	episodeProject map[string]string
	// sources is each loaded profile's file; excluded the profiles directory's
	// left-out profiles (row 189 M2), with excludedWhy their reasons by project.
	mu                    sync.RWMutex
	reprobeMu             sync.Mutex
	loadInputs            broker.ExecLoadInputs
	retryOne              func(broker.ExecProfileExclusion, broker.ExecLoadInputs, map[string]*broker.ExecProfile) (*broker.ExecProfile, string, error)
	retryLoads            map[string]retryLoad
	outOfTimeDeadlineUnix int64
	sources               map[string]string
	excluded              []broker.ExecProfileExclusion
	excludedWhy           map[string]string
	outOfTimeProfiles     []*broker.ExecProfile
	outOfTimeSources      map[string]string
	probeEach             func(context.Context, broker.ExecProbeConfig, []*broker.ExecProfile) ([]error, error)
	probeConfig           broker.ExecProbeConfig
	sandbox               *broker.ExecSandbox
	outerContainer        bool
	maxOutputBytes        int64  // 0 = broker.DefaultExecMaxOutputBytes
	operatorHome          string // "" = os.UserHomeDir, as the probe resolved it
}

// profileFor selects an episode's profile at request time (row 189 M2), in
// this order:
//  1. the binding its session credential was minted with: that project's
//     profile, refused when the daemon has not loaded it (naming why it was
//     left out) or when its digest is not the minted one — the human confirmed
//     those bytes and no others;
//  2. for an unbound episode, its --exec-episode-project mapping;
//  3. the only profile.
//
// It returns the profile, or nil and the refusal the call answers.
func (e *workspaceExec) profileFor(episodeID string, b execBinding) (*broker.ExecProfile, string) {
	e.mu.RLock()
	defer e.mu.RUnlock()
	project := ""
	switch {
	case b.bound():
		project = b.Project
	default:
		mapped, ok := e.episodeProject[episodeID]
		if !ok {
			if e.profile == nil {
				return nil, broker.ExecNoEpisodeProfileRefusal(episodeID)
			}
			return e.profile, ""
		}
		project = mapped
	}
	if why, left := e.excludedWhy[project]; left {
		return nil, broker.ExecProfileNotLoadedRefusal(episodeID, project, why)
	}
	p := e.byProject[project]
	if p == nil {
		return nil, broker.ExecProfileNotLoadedRefusal(episodeID, project, "")
	}
	if b.bound() && p.Digest != b.Digest {
		return nil, broker.ExecProfileDigestMismatchRefusal(episodeID, project, b.Digest, p.Digest)
	}
	return p, ""
}

// healthProfiles is /v1/health's view of the exec profiles: every loaded one
// with its digest and file, by project, and the left-out ones with reasons.
// Loaded is [] (never null) when exec is off.
func (w *workspaceTools) healthProfiles() ([]HealthExecProfile, []HealthExecExclusion) {
	loaded := []HealthExecProfile{}
	if w == nil || w.exec == nil {
		return loaded, nil
	}
	w.exec.mu.RLock()
	defer w.exec.mu.RUnlock()
	for _, project := range sortedProjects(w.exec.byProject) {
		loaded = append(loaded, HealthExecProfile{Project: project, Digest: w.exec.byProject[project].Digest, File: w.exec.sources[project]})
	}
	var excluded []HealthExecExclusion
	for _, x := range w.exec.excluded {
		excluded = append(excluded, HealthExecExclusion{Project: x.Project, File: x.File, Reason: x.Reason, OutOfTime: x.OutOfTime})
	}
	return loaded, excluded
}

func sortedProjects(m map[string]*broker.ExecProfile) []string {
	out := make([]string, 0, len(m))
	for k := range m {
		out = append(out, k)
	}
	sort.Strings(out)
	return out
}

// execStartupHook adjusts the exec startup config before it runs. It is nil
// in production; tests use it for the srt shims' pin and the probe client.
var execStartupHook func(*broker.ExecStartupConfig)

// configureExec applies the --exec-* flags (row 140 §4.3, §4.6): they need
// the workspace tools, and broker.StartExec verifies the profiles, the
// placement of the confinement stack and the pin, and runs the startup probe
// for every profile. Any refusal stops startup; nothing is enabled partly.
func (w *workspaceTools) configureExec(ctx context.Context, cfg Config) error {
	sc := broker.ExecStartupConfig{ProfileFiles: cfg.ExecProfiles, ProfilesDir: cfg.ExecProfilesDir,
		EpisodeProjects: cfg.ExecEpisodeProjects, SandboxDir: cfg.ExecSandbox, Node: cfg.ExecNode, MaxOutputBytes: cfg.ExecMaxOutputBytes,
		LongMaxTimeoutMS: cfg.ExecLongMaxMS, LongMaxConcurrent: cfg.ExecLongMaxConcurrent,
		EphemeralContainer: cfg.EphemeralContainer}
	if len(sc.ProfileFiles)+len(sc.EpisodeProjects) == 0 && sc.ProfilesDir == "" && sc.SandboxDir == "" && sc.Node == "" && sc.MaxOutputBytes == 0 &&
		sc.LongMaxTimeoutMS == 0 && sc.LongMaxConcurrent == 0 {
		return nil
	}
	if (sc.LongMaxTimeoutMS != 0 || sc.LongMaxConcurrent != 0) && len(sc.ProfileFiles) == 0 && sc.ProfilesDir == "" {
		_, err := broker.StartExec(ctx, sc)
		return err
	}
	if !w.enabled() {
		return fmt.Errorf("the --exec-* flags need the workspace tools (--workspace-root and --tool-ailang-bin): " +
			"workspace-exec runs in an episode worktree")
	}
	sc.Paths = broker.ExecHostPaths{StateDir: w.stateDir, WorkspaceRoot: w.root}
	if execStartupHook != nil {
		execStartupHook(&sc)
	}
	st, err := broker.StartExec(ctx, sc)
	if err != nil {
		return err
	}
	long := broker.NewExecLongManager(broker.ExecLongManagerConfig{
		MaxTimeoutMS: st.LongMaxTimeoutMS, MaxConcurrent: st.LongMaxConcurrent,
	})
	report, err := long.Recover(w.stateDir)
	if err != nil {
		if st.Tools != nil {
			st.Tools.Close()
		}
		return fmt.Errorf("recover workspace exec long: %w", err)
	}
	for _, issue := range report.Issues {
		fmt.Fprintf(w.errLog, "ailang-worldd: workspace exec long recovery: %v\n", issue)
	}
	if report.Loaded+report.Expired+report.TempRemoved > 0 {
		fmt.Fprintf(w.errLog, "ailang-worldd: workspace exec long recovery: loaded=%d abandoned=%d expired=%d temp_removed=%d\n",
			report.Loaded, report.Abandoned, report.Expired, report.TempRemoved)
	}
	w.exec = &workspaceExec{long: long, toolState: st.Tools, profile: st.Only, byProject: st.Profiles, episodeProject: st.EpisodeProjects,
		sources: st.Sources, excluded: st.Excluded, excludedWhy: map[string]string{},
		loadInputs: st.LoadInputs, retryLoads: map[string]retryLoad{}, retryOne: broker.RetryExcluded,
		outOfTimeProfiles: st.OutOfTimeProfiles, outOfTimeSources: st.OutOfTimeSources, probeConfig: st.ProbeConfig, probeEach: broker.ProbeExecProfilesEach,
		sandbox: st.Sandbox, outerContainer: st.OuterContainer, maxOutputBytes: st.MaxOutputBytes, operatorHome: st.OperatorHome}
	w.exec.tools = captureExecTools(w.exec)
	// Row 189 M2: a left-out directory profile does not stop the daemon; it
	// is named here and in /v1/health, and a mint or an exec naming it
	// refuses with the reason.
	now := cfg.ApprovalClock
	if now == nil {
		now = func() int64 { return time.Now().Unix() }
	}
	deadline := now() + int64(excludedLoadRetryMaxPending/time.Second)
	for _, x := range st.Excluded {
		if x.StartupSHA256 != "" {
			w.exec.retryLoads[x.Project] = retryLoad{x, deadline}
		}
		w.exec.excludedWhy[x.Project] = x.Reason
		logExecProfileExclusion(w.errLog, x)
	}
	return nil
}

var outOfTimeReprobeDelay = 3 * time.Second
var outOfTimePendingMax = 5 * time.Minute
var excludedLoadRetryInterval = time.Minute
var excludedLoadRetryMaxPending = 24 * time.Hour

type retryLoad struct {
	x            broker.ExecProfileExclusion
	deadlineUnix int64
}

func (d *Daemon) execProfileRetryPending(project string, nowUnix int64) bool {
	if d.workspace == nil || d.workspace.exec == nil {
		return false
	}
	e := d.workspace.exec
	e.mu.RLock()
	defer e.mu.RUnlock()
	if load, ok := e.retryLoads[project]; ok {
		return nowUnix < load.deadlineUnix
	}
	return nowUnix < e.outOfTimeDeadlineUnix && slices.ContainsFunc(e.outOfTimeProfiles, func(p *broker.ExecProfile) bool { return p.Project == project })
}

func (d *Daemon) execRetryStopped() bool {
	select {
	case <-d.aguiStop:
		return true
	default:
		return false
	}
}

// startExcludedLoadRetry owns the periodic load pass. Closing aguiStop
// signals it without joining a potentially stuck filesystem read.
func (d *Daemon) startExcludedLoadRetry() <-chan struct{} {
	if d.workspace == nil || d.workspace.exec == nil {
		return nil
	}
	e := d.workspace.exec
	e.mu.RLock()
	empty := len(e.retryLoads) == 0
	e.mu.RUnlock()
	if empty {
		return nil
	}
	interval := excludedLoadRetryInterval
	done := make(chan struct{})
	go func() {
		defer close(done)
		ticker := time.NewTicker(interval)
		defer ticker.Stop()
		for {
			select {
			case <-d.aguiStop:
				return
			case <-ticker.C:
				if !d.retryExcludedLoads() {
					return
				}
			}
		}
	}()
	return done
}

func (d *Daemon) retryExcludedLoads() bool {
	e := d.workspace.exec
	e.reprobeMu.Lock()
	defer e.reprobeMu.Unlock()
	e.mu.RLock()
	loads, loaded := maps.Clone(e.retryLoads), maps.Clone(e.byProject)
	e.mu.RUnlock()
	for _, project := range slices.Sorted(maps.Keys(loads)) {
		if d.execRetryStopped() {
			break
		}
		load := loads[project]
		var p *broker.ExecProfile
		var source string
		var err error
		expiredBeforeRead := d.approveNow() >= load.deadlineUnix
		if !expiredBeforeRead {
			p, source, err = e.retryOne(load.x, e.loadInputs, loaded)
		}
		e.mu.Lock()
		if d.execRetryStopped() {
			e.mu.Unlock()
			break
		}
		if _, present := e.retryLoads[project]; !present {
			e.mu.Unlock()
			continue
		}
		var message string
		switch {
		case expiredBeforeRead || d.approveNow() >= load.deadlineUnix:
			delete(e.retryLoads, project)
			message = "load retry given up"
		case e.byProject[project] != nil:
			delete(e.retryLoads, project)
			message = "load retry stopped: project already loaded"
		case err != nil:
			var typed *broker.ExecStartupError
			if !errors.As(err, &typed) || !typed.EnvDependent {
				delete(e.retryLoads, project)
				message = "load retry stopped: " + err.Error()
			} else if e.excludedWhy[project] != err.Error() {
				message = "load retry failed: " + err.Error()
			}
			x := load.x
			x.Reason = err.Error()
			e.updateExclusion(x)
		default:
			e.outOfTimeProfiles = append(e.outOfTimeProfiles, p)
			if e.outOfTimeSources == nil {
				e.outOfTimeSources = map[string]string{}
			}
			e.outOfTimeSources[project] = source
			message = "loaded on retry; probing"
		}
		e.mu.Unlock()
		if message != "" && d.errLog != nil {
			fmt.Fprintf(d.errLog, "ailang-worldd: exec profile %q %s\n", project, message)
		}
	}
	d.reprobeOutOfTimeProfiles()
	e.mu.RLock()
	defer e.mu.RUnlock()
	return !d.execRetryStopped() && len(e.retryLoads) > 0
}

// startOutOfTimeReprobe schedules a one-shot background re-probe for any
// directory exec profiles that ran out of the 9 s startup budget under load.
// Profiles that pass all probe arms are promoted live without a restart.
func (d *Daemon) startOutOfTimeReprobe() <-chan struct{} {
	if d.workspace == nil || d.workspace.exec == nil || len(d.workspace.exec.outOfTimeProfiles) == 0 {
		return nil
	}
	d.workspace.exec.outOfTimeDeadlineUnix = d.approveNow() + int64(outOfTimePendingMax/time.Second)
	delay := outOfTimeReprobeDelay
	done := make(chan struct{})
	go func() {
		defer close(done)
		timer := time.NewTimer(delay)
		defer timer.Stop()
		select {
		case <-d.aguiStop:
		case <-timer.C:
		}
		e := d.workspace.exec
		e.reprobeMu.Lock()
		defer e.reprobeMu.Unlock()
		d.reprobeOutOfTimeProfiles()
	}()
	return done
}

func (d *Daemon) reprobeOutOfTimeProfiles() {
	e := d.workspace.exec
	e.mu.RLock()
	pending := append([]*broker.ExecProfile(nil), e.outOfTimeProfiles...)
	sources := maps.Clone(e.outOfTimeSources)
	cfg := e.probeConfig
	e.mu.RUnlock()
	if len(pending) == 0 {
		return
	}
	defer func() {
		e.mu.Lock()
		for _, p := range e.outOfTimeProfiles {
			delete(e.retryLoads, p.Project)
		}
		e.outOfTimeProfiles, e.outOfTimeSources = nil, nil
		e.mu.Unlock()
	}()
	if d.execRetryStopped() {
		return
	}
	budget := time.Duration(len(pending)) * 20 * time.Second
	if budget < 30*time.Second {
		budget = 30 * time.Second
	}
	if budget > 3*time.Minute {
		budget = 3 * time.Minute
	}
	ctx, cancel := context.WithTimeout(context.Background(), budget)
	watchDone := make(chan struct{})
	defer func() { cancel(); <-watchDone }()
	go func() {
		defer close(watchDone)
		select {
		case <-d.aguiStop:
			cancel()
		case <-ctx.Done():
		}
	}()
	errs, err := e.probeEach(ctx, cfg, pending)
	if err != nil {
		if d.errLog != nil {
			fmt.Fprintf(d.errLog, "ailang-worldd: background exec re-probe aborted: %v\n", err)
		}
		return
	}
	for i, p := range pending {
		// Keep per-profile results even when a sibling spent the probe budget.
		if d.execRetryStopped() {
			return
		}
		var finish func(bool)
		failure := errs[i]
		if failure == nil {
			finish, failure = e.toolState.PrepareProfile(p)
		}
		e.mu.Lock()
		load, retry := e.retryLoads[p.Project]
		expired := retry && d.approveNow() >= load.deadlineUnix
		stopped := d.execRetryStopped()
		commit := !stopped && !expired && failure == nil
		if finish != nil {
			finish(commit)
		}
		if commit {
			if e.byProject == nil {
				e.byProject = map[string]*broker.ExecProfile{}
			}
			if e.sources == nil {
				e.sources = map[string]string{}
			}
			e.byProject[p.Project], e.sources[p.Project] = p, sources[p.Project]
			delete(e.excludedWhy, p.Project)
			e.excluded = slices.DeleteFunc(e.excluded, func(x broker.ExecProfileExclusion) bool { return x.Project == p.Project })
		} else if !stopped && !expired {
			var probeErr *broker.ExecProbeError
			spent := errors.As(failure, &probeErr) && probeErr.OutOfTime()
			e.updateExclusion(broker.ExecProfileExclusion{Project: p.Project, File: sources[p.Project], Reason: failure.Error(), OutOfTime: spent})
		}
		delete(e.retryLoads, p.Project)
		e.outOfTimeProfiles = slices.DeleteFunc(e.outOfTimeProfiles, func(staged *broker.ExecProfile) bool { return staged.Project == p.Project })
		delete(e.outOfTimeSources, p.Project)
		e.mu.Unlock()
		if d.errLog != nil {
			if commit {
				fmt.Fprintf(d.errLog, "ailang-worldd: exec profile %q re-probed ok after startup\n", p.Project)
			}
			if expired {
				fmt.Fprintf(d.errLog, "ailang-worldd: exec profile %q load retry given up\n", p.Project)
			}
		}
	}
}

// updateExclusion updates both exclusion views with e.mu held.
func (e *workspaceExec) updateExclusion(x broker.ExecProfileExclusion) {
	e.excludedWhy[x.Project] = x.Reason
	for i := range e.excluded {
		if e.excluded[i].Project == x.Project {
			e.excluded[i] = x
			return
		}
	}
	e.excluded = append(e.excluded, x)
}

// logExecProfileExclusion keeps late-recording advice observational.
func logExecProfileExclusion(out io.Writer, x broker.ExecProfileExclusion) {
	fmt.Fprintf(out, "ailang-worldd: exec profile %q (%s) left out: %s\n", x.Project, x.File, x.Reason)
	if x.OutOfTime {
		// Row 256: observation only; a genuine refusal can be recorded late.
		fmt.Fprintf(out, "ailang-worldd: exec profile %q: %s Review the failure reasons and restart serve if appropriate.\n",
			x.Project, broker.ExecProbeDeadlineObservation)
	}
}

// execFailedHandler answers every call with the error that kept the
// episode's exec handler from being built: a recorded failure, never a run
// and never an unbound name (R8).
type execFailedHandler struct{ err error }

func (h execFailedHandler) Execute(context.Context, broker.EffectRequest, []byte) ([]byte, error) {
	return nil, h.err
}

type episodeTool struct {
	root string // the canonical worktree the handler is bound to
	h    broker.Handler
	// profile is the exec profile an exec handler is bound to (nil for the
	// AILANG handler): a new binding for the episode builds a new handler.
	profile   *broker.ExecProfile
	protected []string // copied rebased set for an AILANG handler
	denyRead  []string // copied rebased set for an AILANG handler
}

// WorkspaceStateError is the AC4.5 daemon-half refusal: the daemon's own
// state (the store, the archived binaries, the rendered policies, the tool
// cache) must not be reachable from inside the workspace root, where an
// agent's writes land — an agent that can edit its own policy has no policy.
type WorkspaceStateError struct {
	What string
	Err  error
}

func (e *WorkspaceStateError) Error() string { return fmt.Sprintf("%s: %v", e.What, e.Err) }
func (e *WorkspaceStateError) Unwrap() error { return e.Err }

// resolveWorkspaceRoot canonicalises --workspace-root and refuses a root
// that is not a directory or that contains the daemon's state directory or
// any path under it (D4).
func resolveWorkspaceRoot(root, dbPath string) (canonicalRoot, stateDir string, err error) {
	abs, err := filepath.Abs(root)
	if err != nil {
		return "", "", err
	}
	canonicalRoot, err = filepath.EvalSymlinks(abs)
	if err != nil {
		return "", "", fmt.Errorf("resolve --workspace-root: %w", err)
	}
	if info, err := os.Stat(canonicalRoot); err != nil || !info.IsDir() {
		return "", "", fmt.Errorf("--workspace-root %q is not a directory", root)
	}
	stateDir, err = canonicalStateDir(dbPath)
	if err != nil {
		return "", "", err
	}
	db, err := filepath.Abs(dbPath)
	if err != nil {
		return "", "", err
	}
	for _, p := range []struct{ what, path string }{
		{"the store directory", stateDir},
		{"the store", db},
		{"the artifact archive", archive.New(db).Root()},
		{"the policy directory", filepath.Join(stateDir, "policies")},
		{"the tool cache directory", filepath.Join(stateDir, "cache")},
	} {
		if err := broker.CheckPolicyOutsideRoot(p.path, canonicalRoot); err != nil {
			return "", "", &WorkspaceStateError{What: p.what + " is inside --workspace-root", Err: err}
		}
	}
	return canonicalRoot, stateDir, nil
}

// resolveExamplesDir canonicalises --examples-dir and refuses one that is not
// a directory or that lies inside the canonical workspace root: a corpus an
// agent can write is a corpus it can poison for every later search.
func resolveExamplesDir(dir, canonicalRoot string) (string, error) {
	abs, err := filepath.Abs(dir)
	if err != nil {
		return "", err
	}
	resolved, err := filepath.EvalSymlinks(abs)
	if err != nil {
		return "", fmt.Errorf("resolve --examples-dir: %w", err)
	}
	if info, err := os.Stat(resolved); err != nil || !info.IsDir() {
		return "", fmt.Errorf("--examples-dir %q is not a directory", dir)
	}
	if err := broker.CheckPolicyOutsideRoot(resolved, canonicalRoot); err != nil {
		return "", &WorkspaceStateError{What: "the examples corpus is inside --workspace-root", Err: err}
	}
	return resolved, nil
}

// ResolveSkillsDir canonicalises the opt-in corpus and keeps it outside the
// agent-writable workspace. An unset corpus is represented by an empty path.
func ResolveSkillsDir(dir, workspaceRoot string) (string, error) {
	if dir == "" {
		return "", nil
	}
	abs, err := filepath.Abs(dir)
	if err != nil {
		return "", err
	}
	resolved, err := filepath.EvalSymlinks(abs)
	if err != nil {
		return "", fmt.Errorf("resolve --skills-dir: %w", err)
	}
	if info, err := os.Stat(resolved); err != nil || !info.IsDir() {
		return "", fmt.Errorf("--skills-dir %q is not a directory", dir)
	}
	root, err := filepath.Abs(workspaceRoot)
	if err != nil {
		return "", err
	}
	// Check the selected path and the captured canonical result. Re-resolving
	// the selected path alone could see a different operator symlink target.
	for _, candidate := range []string{abs, resolved} {
		if err := broker.CheckPolicyOutsideRoot(candidate, root); err != nil {
			return "", &WorkspaceStateError{What: "the skills corpus is inside --workspace-root", Err: err}
		}
	}
	// A case-insensitive filesystem can spell the same workspace with
	// different bytes. Compare the canonical corpus ancestry by identity too.
	workspace, err := os.Stat(root)
	if err != nil {
		return "", err
	}
	for ancestor := resolved; ; ancestor = filepath.Dir(ancestor) {
		info, err := os.Stat(ancestor)
		if err != nil {
			return "", err
		}
		if os.SameFile(info, workspace) {
			err := &broker.PolicyInsideWorkspaceError{Path: resolved, Root: root}
			return "", &WorkspaceStateError{What: "the skills corpus is inside --workspace-root", Err: err}
		}
		if ancestor == filepath.Dir(ancestor) {
			break
		}
	}
	return resolved, nil
}

// canonicalStateDir is <db-dir> with symlinks resolved (it exists once the
// store is open; before that its parent may be all that exists).
func canonicalStateDir(dbPath string) (string, error) {
	abs, err := filepath.Abs(dbPath)
	if err != nil {
		return "", err
	}
	dir := filepath.Dir(abs)
	if resolved, err := filepath.EvalSymlinks(dir); err == nil {
		return resolved, nil
	}
	return dir, nil
}

// archiveToolBinary archives --tool-ailang-bin exactly as --ailang-bin is
// archived (content-addressed, read-only, version probed from the archived
// bytes) and refuses any release but ToolBinaryRelease. It returns the
// archived path: the handler never runs the configured path or a PATH lookup.
func archiveToolBinary(a *archive.Archive, bin string, ephemeralContainer bool) (string, hashref.HashRef, error) {
	ref, err := a.Archive(bin)
	if err != nil {
		return "", hashref.HashRef{}, err
	}
	m, err := a.ReadManifest(ref)
	if err != nil {
		return "", hashref.HashRef{}, err
	}
	got := releaseFromVersion(m.Version)
	if ephemeralContainer {
		if !strings.HasPrefix(got, "AILANG v") {
			return "", hashref.HashRef{}, fmt.Errorf("ephemeral container tool binary is %q; expected an AILANG v* release", got)
		}
	} else if got != ToolBinaryRelease {
		return "", hashref.HashRef{}, fmt.Errorf("tool binary is %q; only %q is measured for the workspace tools", got, ToolBinaryRelease)
	}
	path, err := a.Resolve(ref)
	if err != nil {
		return "", hashref.HashRef{}, err
	}
	if err := verifyArchivedTool(path, ref); err != nil {
		return "", hashref.HashRef{}, err
	}
	return path, ref, nil
}

// verifyArchivedTool re-hashes the archived bytes against their address, as
// the capsule does for the interpreter before every run.
func verifyArchivedTool(path string, ref hashref.HashRef) error {
	f, err := os.Open(path)
	if err != nil {
		return err
	}
	defer func() { _ = f.Close() }()
	h := sha256.New()
	if _, err := io.Copy(h, f); err != nil {
		return err
	}
	if got := hex.EncodeToString(h.Sum(nil)); ref.Algo() != hashref.AlgoSHA256 || got != ref.Digest() {
		return fmt.Errorf("archived tool binary %s hashes to sha256:%s, not %s", path, got, ref)
	}
	return nil
}

// enabled reports whether both flags were given.
func (w *workspaceTools) enabled() bool { return w != nil && w.root != "" && w.bin != "" }

// ailangRefusalHandler answers every AILANG tool effect call with
// {ok:false, refused: why} so external MCP clients see the real refusal reason
// (for example a missing package in the workspace package cache) instead of a
// bare JSON-RPC -32603 "host callback failed".
type ailangRefusalHandler struct{ why string }

func (r ailangRefusalHandler) Execute(_ context.Context, _ broker.EffectRequest, _ []byte) ([]byte, error) {
	return json.Marshal(map[string]any{"ok": false, "refused": r.why})
}

// registry is workspaceRegistry(episodeID) of §4.3: Workspace.Exec bound to
// the episode's own handler whenever the worktree resolves, plus the nine
// AILANG tool effect names bound to the episode's AILANG handler when it can
// be built (or to ailangRefusalHandler carrying the operator refusal line on
// an episodeRefusal). A flag missing or an unsafe worktree yields an empty
// registry.
func (w *workspaceTools) registry(episodeID string) broker.Registry {
	if !w.enabled() {
		return broker.Registry{}
	}
	epRoot, ok := w.episodeRoot(episodeID)
	if !ok {
		return broker.Registry{}
	}
	reg := make(broker.Registry, len(workspaceEffects))
	// The AILANG family first, exec second: today's operator-line order.
	if h, err := w.ailangFamily(episodeID, epRoot); err != nil {
		var refusal *episodeRefusal
		if errors.As(err, &refusal) {
			fmt.Fprintln(w.errLog, refusal.line)
			rh := ailangRefusalHandler{why: refusal.line}
			for _, name := range ailangToolEffects {
				reg[name] = rh
			}
		} else {
			fmt.Fprintf(w.errLog, "ailang-worldd: workspace tools unavailable for episode %q: %v\n", episodeID, err)
		}
	} else {
		for _, name := range ailangToolEffects {
			reg[name] = h
		}
	}
	if h, ok := reg[broker.EffectWorkspaceRead]; ok && w.contextFor != nil {
		reg[broker.EffectWorkspaceRead] = workspaceReadRouter{worktree: h, episode: w.contextFor(episodeID, epRoot),
			history: w.historyFor(episodeID, epRoot)}
	}
	short := w.execHandler(episodeID, epRoot)
	reg[broker.EffectWorkspaceExec] = short
	reg[broker.EffectWorkspaceExecLong] = w.execLongHandler(short)
	if w.ephemeralContainer && w.taskBridge != nil {
		reg[broker.EffectTaskHTTP] = w.taskHTTPHandler()
	}
	return reg
}

func (w *workspaceTools) taskHTTPHandler() broker.Handler {
	if w.taskBridge == nil || len(w.taskBridgeMCPPorts) == 0 {
		return broker.TaskHTTPUnconfiguredHandler{}
	}
	h, err := broker.NewTaskHTTPHandler(broker.TaskHTTPHandlerConfig{
		Bridge:             w.taskBridge,
		AllowedPorts:       w.taskBridgeMCPPorts,
		EphemeralContainer: w.ephemeralContainer,
	})
	if err != nil {
		return execFailedHandler{err: err}
	}
	return h
}

func (w *workspaceTools) execLongHandler(short broker.Handler) broker.Handler {
	switch h := short.(type) {
	case *broker.ExecHandler:
		if w.exec != nil && w.exec.long != nil {
			return broker.NewExecLongHandler(w.exec.long, h)
		}
		return broker.ExecLongUnconfiguredHandler{}
	case broker.ExecRefusalHandler:
		return broker.ExecLongUnconfiguredHandler{Why: h.Why}
	case broker.ExecUnconfiguredHandler:
		return broker.ExecLongUnconfiguredHandler{}
	default:
		return short
	}
}

// ailangFamily resolves the episode's module root and builds (or fetches)
// its AILANG tool handler: the inputs only the nine AILANG names need.
func (w *workspaceTools) ailangFamily(episodeID, epRoot string) (broker.Handler, error) {
	sandbox, err := w.sandboxRoot(episodeID, epRoot)
	if err != nil {
		return nil, err
	}
	return w.episodeHandler(episodeID, sandbox)
}

// execHandler is the episode's Workspace.Exec handler: the typed refusal
// when no profile is configured, else a broker.ExecHandler bound to the
// episode worktree, built once (it renders and verifies the episode's srt
// settings) and cached like the AILANG tool handler.
func (w *workspaceTools) execHandler(episodeID, epRoot string) broker.Handler {
	if w.exec == nil {
		return broker.ExecUnconfiguredHandler{}
	}
	// The binding is read per request (row 189 M2): a mint since the last
	// call takes effect at once, with no restart.
	var b execBinding
	if w.bindingFor != nil {
		var err error
		if b, err = w.bindingFor(episodeID); err != nil {
			var conflict *bindingConflictError
			if errors.As(err, &conflict) {
				return broker.ExecRefusalHandler{Why: err.Error()}
			}
			fmt.Fprintf(w.errLog, "ailang-worldd: workspace-exec unavailable for episode %q: %v\n", episodeID, err)
			return execFailedHandler{err: err}
		}
	}
	profile, why := w.exec.profileFor(episodeID, b)
	if profile == nil {
		return broker.ExecRefusalHandler{Why: why}
	}
	w.execMu.Lock()
	defer w.execMu.Unlock()
	if cached, ok := w.execEntryLocked(episodeID); ok && cached.root == epRoot && cached.profile == profile {
		return cached.h
	}
	var h broker.Handler
	mode := ""
	if w.exec.outerContainer {
		mode = broker.ExecSandboxOuterContainer
	}
	var tb broker.TaskBridgeClient
	if w.taskBridge != nil {
		tb = w.taskBridge
	}
	eh, err := broker.NewExecHandler(broker.ExecHandlerConfig{Tools: w.exec.toolState, Profile: profile, Sandbox: w.exec.sandbox,
		Episode: episodeID, Worktree: epRoot, WorkspaceRoot: w.root, StateDir: w.stateDir,
		OperatorHome: w.exec.operatorHome, MaxOutputBytes: w.exec.maxOutputBytes, Log: w.errLog,
		EphemeralContainer: w.exec.outerContainer, ExecSandboxMode: mode, TaskBridge: tb})
	if err != nil {
		fmt.Fprintf(w.errLog, "ailang-worldd: workspace-exec unavailable for episode %q: %v\n", episodeID, err)
		return execFailedHandler{err: err}
	}
	// Row 257: the exec cache seed copy starts at bind, on its own clock.
	eh.StartSeed()
	h = eh
	if w.execH == nil {
		w.execH = map[string]episodeTool{}
	}
	w.execH[episodeID] = episodeTool{root: epRoot, h: h, profile: profile}
	return h
}

// episodeRoot applies the episode grammar and requires root/episode to be a
// real directory: EvalSymlinks(root/episode) must be exactly root/episode, so
// a symlink can redirect an episode neither out of the root nor onto a
// sibling episode's worktree (a strictly narrower reading of §4.3's "a
// directory inside EvalSymlinks(root)").
func (w *workspaceTools) episodeRoot(episodeID string) (string, bool) {
	if !episodeIDPattern.MatchString(episodeID) {
		return "", false
	}
	want := filepath.Join(w.root, episodeID)
	resolved, err := filepath.EvalSymlinks(want)
	if err != nil || resolved != want {
		return "", false
	}
	if info, err := os.Stat(resolved); err != nil || !info.IsDir() {
		return "", false
	}
	return resolved, true
}

// degradedEpisodes lists the episode directories under the workspace root
// that are not git worktrees (row 185): real directories in the episode
// grammar failing worktree.IsLinked, in ReadDir's lexical order. A symlink
// or a name outside the grammar is no episode (episodeRoot refuses it), so
// it is not listed. nil without --workspace-root.
func (w *workspaceTools) degradedEpisodes() []string {
	if w == nil || w.root == "" {
		return nil
	}
	ents, err := os.ReadDir(w.root)
	if err != nil {
		return nil
	}
	var out []string
	for _, e := range ents {
		if !e.IsDir() || !episodeIDPattern.MatchString(e.Name()) {
			continue
		}
		if !worktree.IsLinked(filepath.Join(w.root, e.Name())) {
			out = append(out, e.Name())
		}
	}
	return out
}

// episodeHandler returns the episode's AILANG handler (sandbox is the module
// root: <worktree>/REL, the worktree itself by default). A success is cached
// per episode. The build runs one summary subprocess, so concurrent callers for
// the same episode and protected set share one in-flight build and w.mu is never
// held across it. A failure is returned to every caller joined to that build
// and is not cached.
func (w *workspaceTools) episodeHandler(episodeID, sandbox string) (broker.Handler, error) {
	var protected, denyRead []string
	if w.exec != nil {
		var b execBinding
		if w.bindingFor != nil {
			var err error
			if b, err = w.bindingFor(episodeID); err != nil {
				return nil, err
			}
		}
		if profile, _ := w.exec.profileFor(episodeID, b); profile != nil {
			rel, err := filepath.Rel(filepath.Join(w.root, episodeID), sandbox)
			if err != nil {
				return nil, err
			}
			slashRel := filepath.ToSlash(rel)
			protected = broker.RebaseProtectedForSandbox(profile.Protected, slashRel)
			denyRead = broker.RebaseProtectedForSandbox(profile.DenyRead, slashRel)
		}
	}
	w.mu.Lock()
	if cached, ok := w.handler[episodeID]; ok && cached.root == sandbox && slices.Equal(cached.protected, protected) && slices.Equal(cached.denyRead, denyRead) {
		w.mu.Unlock()
		return cached.h, nil
	}
	if b, ok := w.ailangBuild[episodeID]; ok {
		if b.root != sandbox || !slices.Equal(b.protected, protected) || !slices.Equal(b.denyRead, denyRead) {
			// Different policies share a path: finish the old build before replacing it.
			w.mu.Unlock()
			<-b.done
			return w.episodeHandler(episodeID, sandbox)
		}
		b.waiters++
		w.mu.Unlock()
		<-b.done
		return b.tool, b.err
	}
	b := &ailangBuild{root: sandbox, protected: slices.Clone(protected), denyRead: slices.Clone(denyRead), done: make(chan struct{})}
	if w.ailangBuild == nil {
		w.ailangBuild = map[string]*ailangBuild{}
	}
	w.ailangBuild[episodeID] = b
	w.mu.Unlock()

	// The budget bounds the whole build, mkdirs through the summary
	// subprocess. The root context stays in this function: the production
	// context-root census (host/store/context_roots_test.go) pins it here.
	ctx, cancel := context.WithTimeout(context.Background(), workspaceHandlerBudget)
	tool, err := w.buildAilangHandler(ctx, episodeID, sandbox, protected, denyRead)
	cancel()

	w.mu.Lock()
	if err == nil {
		if w.handler == nil {
			w.handler = map[string]episodeTool{}
		}
		w.handler[episodeID] = episodeTool{root: sandbox, h: tool, protected: slices.Clone(protected), denyRead: slices.Clone(denyRead)}
	}
	if w.ailangBuild[episodeID] == b {
		delete(w.ailangBuild, episodeID)
	}
	b.tool, b.err = tool, err
	close(b.done)
	w.mu.Unlock()
	return tool, err
}

// buildAilangHandler is the lock-free body of the build: directories, package
// cache link, lock coverage, policy render and write, and the constructor's
// one policy-tool summary subprocess, bounded by ctx.
func (w *workspaceTools) buildAilangHandler(ctx context.Context, episodeID, sandbox string, protected, denyRead []string) (broker.Handler, error) {
	policyDir := filepath.Join(w.stateDir, "policies")
	cacheDir := filepath.Join(w.stateDir, "cache", episodeID)
	for _, dir := range []string{policyDir, cacheDir} {
		if err := os.MkdirAll(dir, 0o700); err != nil {
			return nil, err
		}
	}
	if err := w.linkPackageCache(episodeID, cacheDir); err != nil {
		return nil, err
	}
	if err := w.checkLockCoverage(episodeID, sandbox); err != nil {
		return nil, err
	}
	policyPath := filepath.Join(policyDir, episodeID+".toml")
	policy, err := broker.RenderEpisodePolicy(sandbox, protected)
	if err != nil {
		return nil, err
	}
	if err := writePolicy(policyPath, policy); err != nil {
		return nil, err
	}
	h, err := broker.NewAilangToolHandler(ctx, broker.AilangToolConfig{
		Bin: w.bin, BinRef: w.binRef, PolicyPath: policyPath, Root: sandbox, CacheDir: cacheDir,
		Protected: protected, DenyRead: denyRead, ExamplesDir: w.examplesDir, SkillsDir: w.skillsDir, RunCaps: w.runCaps, PackageCacheDigest: w.packageCacheDigest,
	})
	if err != nil {
		return nil, err
	}
	return verifiedTool{path: w.bin, ref: w.binRef, h: h}, nil
}

// runCapsStartupBudget bounds the startup check of the run variants: one
// policy-tool summary per extra capability class (~0.1 s each).
const runCapsStartupBudget = 10 * time.Second

// configureRunCaps applies the --run-* flags (row 135 §4.3 gate 2, §4.6):
// the allowlist must validate, needs the workspace tools, and every variant
// it can produce is rendered once against the workspace root and verified by
// the tool binary's own `policy-tool summary` — a variant the policy layer
// refuses at load (V35) is a startup refusal, not a first-call failure.
func (w *workspaceTools) configureRunCaps(parent context.Context, cfg Config) error {
	op := broker.RunCapsConfig{Allow: cfg.RunAllowCaps, NetAllow: cfg.RunNetAllow, NetAllowHTTP: cfg.RunNetAllowHTTP}
	if len(op.Allow) == 0 && len(op.NetAllow) == 0 && !op.NetAllowHTTP {
		return nil
	}
	if err := op.Validate(); err != nil {
		return err
	}
	if !w.enabled() {
		return fmt.Errorf("--run-allow-caps, --run-net-allow and --run-net-allow-http need the workspace tools " +
			"(--workspace-root and --tool-ailang-bin)")
	}
	checkDir := filepath.Join(w.stateDir, "policies", ".run-caps-check")
	cacheDir := filepath.Join(w.stateDir, "cache", ".run-caps-check")
	for _, dir := range []string{checkDir, cacheDir} {
		if err := os.MkdirAll(dir, 0o700); err != nil {
			return err
		}
	}
	defer func() { _ = os.RemoveAll(checkDir) }()
	ctx, cancel := context.WithTimeout(parent, runCapsStartupBudget)
	defer cancel()
	if err := broker.VerifyRunCaps(ctx, broker.AilangToolConfig{
		Bin: w.bin, BinRef: w.binRef, PolicyPath: filepath.Join(checkDir, "root.toml"), Root: w.root, CacheDir: cacheDir,
		RunCaps: op,
	}); err != nil {
		return err
	}
	w.runCaps = op
	return nil
}

// writePolicy replaces path with data at mode 0600, atomically.
func writePolicy(path string, data []byte) error {
	tmp, err := os.CreateTemp(filepath.Dir(path), ".policy-*.tmp")
	if err != nil {
		return err
	}
	defer func() { _ = os.Remove(tmp.Name()) }()
	if err := tmp.Chmod(0o600); err != nil {
		_ = tmp.Close()
		return err
	}
	if _, err := tmp.Write(data); err != nil {
		_ = tmp.Close()
		return err
	}
	if err := tmp.Sync(); err != nil {
		_ = tmp.Close()
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	return os.Rename(tmp.Name(), path)
}

// verifiedTool re-verifies the archived tool bytes before every execution,
// as the capsule does for the interpreter: a binary changed on disk after
// startup is a handler failure (recorded `failed`), never a silent run.
type verifiedTool struct {
	path string
	ref  hashref.HashRef
	h    broker.Handler
}

func (v verifiedTool) Execute(ctx context.Context, req broker.EffectRequest, payload []byte) ([]byte, error) {
	if err := verifyArchivedTool(v.path, v.ref); err != nil {
		return nil, err
	}
	return v.h.Execute(ctx, req, payload)
}

// healthExecTools reports immutable startup resolutions, never fresh lookups.
// This host boundary cannot be an AILANG package: it observes process launch paths.
func (w *workspaceTools) healthExecTools() map[string]string {
	tools := map[string]string{}
	if w != nil && w.exec != nil {
		if w.exec.toolState != nil {
			return w.exec.toolState.Accepted()
		}
		for name, path := range w.exec.tools {
			tools[name] = path
		}
	}
	return tools
}

func (w *workspaceTools) healthExecToolStatus() map[string]broker.ExecToolStatus {
	if w != nil && w.exec != nil && w.exec.toolState != nil {
		_, status := w.exec.toolState.Health()
		return status
	}
	return nil
}

func captureExecTools(e *workspaceExec) map[string]string {
	tools := map[string]string{}
	for _, project := range sortedProjects(e.byProject) {
		p := e.byProject[project]
		ids := make([]string, 0, len(p.Commands))
		for id := range p.Commands {
			ids = append(ids, id)
		}
		sort.Strings(ids)
		for _, id := range ids {
			command := p.Commands[id]
			if len(command.Argv) == 0 {
				continue
			}
			path := command.Argv0
			if real, err := filepath.EvalSymlinks(path); err == nil {
				path = real
			}
			tools[command.Argv[0]] = path
		}
	}
	if e.sandbox != nil {
		tools["node"] = e.sandbox.Node
	}
	return tools
}
