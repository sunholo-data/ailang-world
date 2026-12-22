package broker

// Row 140 M3 (design_docs/planned/w-workspace-exec-toolchain-effect.md §4.3,
// §4.6): the `serve --exec-*` startup. StartExec turns the operator's flags
// into verified exec configuration or refuses, naming the flag and the
// field: the profile files are read once, the read_roots rules that need the
// host's paths are applied to the literal path and its realpath, the
// confinement stack (srt, node, libnode, profiles, cache seeds) must lie out
// of every agent-writable root, srt is archived and checked against its pin,
// and every profile passes the startup probe (exec_probe.go). Nothing here
// runs an agent command.

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"strconv"
	"strings"
	"syscall"
	"time"
)

// ExecMinNode is srt's `engines` floor (§4.6: node ≥ 20.11).
var ExecMinNode = [2]int{20, 11}

// ExecStartupConfig is the `serve --exec-*` flags (§4.6).
type ExecStartupConfig struct {
	ProfileFiles []string // --exec-profile, repeatable
	// ProfilesDir is --exec-profiles-dir (row 189 M2, D-189-2 A): every
	// <project>.json in it except *.proposed.json is loaded. Unlike a
	// --exec-profile, a directory profile that fails to load or probe is
	// left out (ExecStartup.Excluded) instead of refusing startup.
	ProfilesDir       string
	EpisodeProjects   []string // --exec-episode-project EP=PROJECT, repeatable
	SandboxDir        string   // --exec-sandbox: srt's node_modules (or its package dir)
	Node              string   // --exec-node; "" = node on the operator's PATH
	MaxOutputBytes    int64    // --exec-max-output-bytes; 0 = DefaultExecMaxOutputBytes
	LongMaxTimeoutMS  int      // --exec-long-max-ms; 0 = ExecLongMaxTimeoutMS (30 min)
	LongMaxConcurrent int      // --exec-long-max-concurrent; 0 = DefaultExecLongMaxConcurrent (2)
	// Paths are the canonical state dir and workspace root; an empty
	// OperatorHome is the canonical os.UserHomeDir.
	Paths ExecHostPaths
	// Pin is the srt release required; the zero value is the production pin.
	Pin ExecSandboxPin
	// ProbeClient overrides the probe client (a test seam; "" = the node).
	ProbeClient string
	// EphemeralContainer gates --exec-sandbox=outer-container (w-ple M1).
	EphemeralContainer bool
}

// configured reports whether any exec flag was given.
func (c ExecStartupConfig) configured() bool {
	return len(c.ProfileFiles) > 0 || c.ProfilesDir != "" || len(c.EpisodeProjects) > 0 || c.SandboxDir != "" || c.Node != "" || c.MaxOutputBytes != 0 ||
		c.LongMaxTimeoutMS != 0 || c.LongMaxConcurrent != 0
}

// ExecStartup is the verified exec configuration `serve` binds.
type ExecStartup struct {
	Profiles map[string]*ExecProfile // by project
	// Only is the profile when exactly one is configured: loaded, and none
	// left out (a left-out sibling must never make another project's profile
	// every episode's default).
	Only            *ExecProfile
	EpisodeProjects map[string]string // episode -> project
	// Sources is each loaded profile's file (its realpath), by project.
	Sources map[string]string
	// Excluded are the profiles directory's left-out profiles, in file order.
	Excluded          []ExecProfileExclusion
	OutOfTimeProfiles []*ExecProfile
	OutOfTimeSources  map[string]string
	ProbeConfig       ExecProbeConfig
	Sandbox           *ExecSandbox
	Tools             *ExecToolState
	MaxOutputBytes    int64
	LongMaxTimeoutMS  int
	LongMaxConcurrent int
	OperatorHome      string
	OuterContainer    bool
	LoadInputs        ExecLoadInputs
}

// ExecLoadInputs captures the host admission inputs used at startup.
type ExecLoadInputs struct {
	Paths            ExecHostPaths
	forbidden        []namedRoot
	LongMaxTimeoutMS int
	sources          map[string]string
}

// ExecProfileExclusion is one profile of --exec-profiles-dir that `serve` left
// out: it failed to load (parse, placement, read_roots, cache seeds) or the
// startup probe, or it named a project another profile already configures.
// Project is the file's stem, which a loaded directory profile must equal, so
// a mint or an exec naming it can be refused with Reason.
type ExecProfileExclusion struct {
	File    string
	Project string
	Reason  string
	// OutOfTime (row 256): every failed arm was recorded at or after the
	// startup deadline (ExecProbeError.OutOfTime). This establishes no cause;
	// the profile is left out exactly as for any other failure.
	OutOfTime     bool
	StartupSHA256 string `json:"-"`
}

// ExecProfileSuffix and ExecProposedSuffix name the profiles directory's
// files: <project>.json is active; <project>.proposed.json (D-189-5, written
// by `profile init`) is inert until the operator renames it.
const (
	ExecProfileSuffix  = ".json"
	ExecProposedSuffix = ".proposed.json"
)

// ExecStartupError is a startup refusal naming the flag (and its value).
type ExecStartupError struct {
	Flag         string
	Value        string
	Err          error
	EnvDependent bool
}

func (e *ExecStartupError) Error() string {
	if e.Value == "" {
		return fmt.Sprintf("%s: %v", e.Flag, e.Err)
	}
	return fmt.Sprintf("%s %s: %v", e.Flag, e.Value, e.Err)
}

func (e *ExecStartupError) Unwrap() error { return e.Err }

func startupErr(flag, value, format string, args ...any) error {
	return &ExecStartupError{Flag: flag, Value: value, Err: fmt.Errorf(format, args...)}
}

func repairablePathCause(err error) bool {
	return err == nil || errors.Is(err, syscall.ENOENT) || errors.Is(err, syscall.ENOTDIR) ||
		errors.Is(err, syscall.EACCES) || errors.Is(err, syscall.ELOOP)
}

func repairableHostPath(path string) bool {
	_, err := os.Stat(path)
	return repairablePathCause(err)
}

func profileStartupErr(file string, err error) error {
	var pe *ExecProfileError
	return &ExecStartupError{Flag: "--exec-profile", Value: file, Err: err, EnvDependent: errors.As(err, &pe) && pe.EnvDependent}
}

func hostPathStartupErr(file, path, format string, args ...any) error {
	return &ExecStartupError{Flag: "--exec-profile", Value: file, Err: fmt.Errorf(format, args...), EnvDependent: repairableHostPath(path)}
}

// execStartupBudget bounds the node version check.
const execNodeVersionBudget = 5 * time.Second

// StartExec verifies the exec flags and probes every profile (§4.3, §4.6).
// It returns nil, nil when no exec flag is set.
func StartExec(ctx context.Context, cfg ExecStartupConfig) (*ExecStartup, error) {
	if !cfg.configured() {
		return nil, nil
	}
	if len(cfg.ProfileFiles) == 0 && cfg.ProfilesDir == "" {
		for _, f := range []struct {
			flag string
			set  bool
		}{{"--exec-sandbox", cfg.SandboxDir != ""}, {"--exec-node", cfg.Node != ""},
			{"--exec-episode-project", len(cfg.EpisodeProjects) > 0}, {"--exec-max-output-bytes", cfg.MaxOutputBytes != 0},
			{"--exec-long-max-ms", cfg.LongMaxTimeoutMS != 0}, {"--exec-long-max-concurrent", cfg.LongMaxConcurrent != 0}} {
			if f.set {
				return nil, startupErr(f.flag, "", "needs --exec-profile or --exec-profiles-dir (it configures workspace-exec, which is off without a profile)")
			}
		}
	}
	if cfg.SandboxDir == "" {
		return nil, startupErr("--exec-sandbox", "", "is required with --exec-profile or --exec-profiles-dir: an installed %s@%s (node_modules)",
			ExecSandboxPackage, ExecSandboxRelease)
	}
	maxOut := cfg.MaxOutputBytes
	if maxOut == 0 {
		maxOut = DefaultExecMaxOutputBytes
	}
	if maxOut < 1 {
		return nil, startupErr("--exec-max-output-bytes", strconv.FormatInt(cfg.MaxOutputBytes, 10), "must be at least 1")
	}
	longMaxMS := cfg.LongMaxTimeoutMS
	if longMaxMS == 0 {
		longMaxMS = ExecLongMaxTimeoutMS
	}
	if longMaxMS < 1 {
		return nil, startupErr("--exec-long-max-ms", strconv.Itoa(cfg.LongMaxTimeoutMS), "must be at least 1")
	}
	longMaxConc := cfg.LongMaxConcurrent
	if longMaxConc == 0 {
		longMaxConc = DefaultExecLongMaxConcurrent
	}
	if longMaxConc < 1 {
		return nil, startupErr("--exec-long-max-concurrent", strconv.Itoa(cfg.LongMaxConcurrent), "must be at least 1")
	}
	paths := cfg.Paths
	if paths.OperatorHome == "" {
		h, err := os.UserHomeDir()
		if err == nil {
			h, err = filepath.EvalSymlinks(h)
		}
		if err != nil {
			return nil, fmt.Errorf("exec: the operator HOME: %w", err)
		}
		paths.OperatorHome = h
	}
	forbidden := []namedRoot{{"an exec cache", filepath.Join(paths.StateDir, "exec-cache")},
		{"the state dir", paths.StateDir}, {"the workspace root", paths.WorkspaceRoot}}

	outerContainer := cfg.SandboxDir == ExecSandboxOuterContainer
	if outerContainer {
		if !cfg.EphemeralContainer {
			return nil, startupErr("--exec-sandbox", cfg.SandboxDir, "outer-container is only admitted with --ephemeral-container")
		}
		if cfg.Node != "" {
			return nil, startupErr("--exec-node", cfg.Node, "cannot be combined with --exec-sandbox=outer-container")
		}
	}

	var configuredNode, node, nodeModules string
	if !outerContainer {
		configuredNode = cfg.Node
		if configuredNode == "" {
			var err error
			configuredNode, err = execNodePath("")
			if err != nil {
				return nil, err
			}
		}
		var err error
		node, err = resolveExecNode(ctx, configuredNode, forbidden)
		if err != nil {
			return nil, err
		}
		nodeModules, err = resolveExecSandboxDir(cfg.SandboxDir, forbidden)
		if err != nil {
			return nil, err
		}
	}
	st := &ExecStartup{Profiles: map[string]*ExecProfile{}, EpisodeProjects: map[string]string{}, Sources: map[string]string{},
		MaxOutputBytes: maxOut, LongMaxTimeoutMS: longMaxMS, LongMaxConcurrent: longMaxConc, OperatorHome: paths.OperatorHome,
		OuterContainer: outerContainer, LoadInputs: ExecLoadInputs{Paths: paths, forbidden: forbidden, LongMaxTimeoutMS: longMaxMS}}
	var order []*ExecProfile
	flaggedFiles := map[string]string{} // realpath -> the flag value
	for _, file := range cfg.ProfileFiles {
		p, err := loadExecProfileFileWithLongMax(file, paths, forbidden, longMaxMS)
		if err != nil {
			return nil, err
		}
		if _, dup := st.Profiles[p.Project]; dup {
			return nil, startupErr("--exec-profile", file, "project %q is configured twice", p.Project)
		}
		st.Profiles[p.Project] = p
		real := realpathOr(file)
		st.Sources[p.Project] = real
		flaggedFiles[real] = file
		order = append(order, p)
	}
	flagged := len(order)
	if cfg.ProfilesDir != "" {
		loaded, err := loadExecProfilesDir(cfg.ProfilesDir, paths, forbidden, st, flaggedFiles)
		if err != nil {
			return nil, err
		}
		order = append(order, loaded...)
	}
	excludedProject := func(project string) bool {
		for _, x := range st.Excluded {
			if x.Project == project {
				return true
			}
		}
		return false
	}
	for _, pair := range cfg.EpisodeProjects {
		ep, project, ok := strings.Cut(pair, "=")
		switch {
		case !ok:
			return nil, startupErr("--exec-episode-project", pair, "is not EP=PROJECT")
		case !execEpisodePattern.MatchString(ep):
			return nil, startupErr("--exec-episode-project", pair, "episode %q is outside the episode grammar %s", ep, execEpisodePattern)
		case st.Profiles[project] == nil && !excludedProject(project):
			// A left-out directory profile is still a configured project:
			// the mapping stands, and that episode's exec refuses with the
			// reason instead of taking every other episode down with it.
			return nil, startupErr("--exec-episode-project", pair, "names no configured profile (projects: %s)",
				strings.Join(sortedKeys(st.Profiles), ", "))
		case st.EpisodeProjects[ep] != "":
			return nil, startupErr("--exec-episode-project", pair, "maps episode %q a second time", ep)
		}
		st.EpisodeProjects[ep] = project
	}
	if outerContainer {
		st.LoadInputs.sources = maps.Clone(st.Sources)
		if len(st.Profiles) == 1 && len(st.Excluded) == 0 {
			for _, p := range st.Profiles {
				st.Only = p
			}
		}
		return st, nil
	}
	pin := cfg.Pin
	if pin == (ExecSandboxPin{}) {
		pin = ExecSandboxPin{Version: ExecSandboxRelease, CLISHA256: ExecSandboxCLISHA256}
	}
	var err error
	st.Sandbox, err = ArchiveExecSandbox(ExecSandboxConfig{NodeModules: nodeModules, Node: node, StateDir: paths.StateDir, Pin: pin})
	if err != nil {
		return nil, &ExecStartupError{Flag: "--exec-sandbox", Value: cfg.SandboxDir, Err: err}
	}
	st.ProbeConfig = ExecProbeConfig{Sandbox: st.Sandbox, Paths: paths, MaxOutputBytes: maxOut, Client: cfg.ProbeClient}
	errs, err := ProbeExecProfilesEach(ctx, st.ProbeConfig, order)
	if err != nil {
		return nil, err
	}
	if err := st.applyProbe(order, flagged, errs); err != nil {
		return nil, err
	}
	st.LoadInputs.sources = maps.Clone(st.Sources)
	st.Tools, err = NewExecToolState(ExecToolStateConfig{Node: configuredNode, Sandbox: st.Sandbox, Profiles: st.Profiles,
		ProbeConfig: ExecProbeConfig{Paths: paths, MaxOutputBytes: maxOut, Client: cfg.ProbeClient}})
	if err != nil {
		return nil, err
	}
	return st, nil
}

// applyProbe applies the startup probe's per-profile results (errs[i] is
// order[i]'s): a failed --exec-profile (the first flagged of order) refuses
// startup, as before; a failed directory profile is left out with the probe's
// reason and every other profile serves. Only is set last, from what remains.
func (st *ExecStartup) applyProbe(order []*ExecProfile, flagged int, errs []error) error {
	if err := errors.Join(errs[:flagged]...); err != nil {
		return err
	}
	for i := flagged; i < len(order); i++ {
		if errs[i] == nil {
			continue
		}
		p := order[i]
		var probeErr *ExecProbeError
		spent := errors.As(errs[i], &probeErr) && probeErr.OutOfTime()
		src := st.Sources[p.Project]
		st.Excluded = append(st.Excluded, ExecProfileExclusion{File: src, Project: p.Project, Reason: errs[i].Error(),
			OutOfTime: spent})
		if spent {
			if st.OutOfTimeSources == nil {
				st.OutOfTimeSources = map[string]string{}
			}
			st.OutOfTimeProfiles = append(st.OutOfTimeProfiles, p)
			st.OutOfTimeSources[p.Project] = src
		}
		delete(st.Profiles, p.Project)
		delete(st.Sources, p.Project)
	}
	if len(st.Profiles) == 1 && len(st.Excluded) == 0 {
		for _, p := range st.Profiles {
			st.Only = p
		}
	}
	return nil
}

// realpathOr is path's absolute, symlink-free form, or path itself when it
// does not resolve (the loader has already refused that case).
func realpathOr(path string) string {
	abs, err := filepath.Abs(path)
	if err == nil {
		abs, err = filepath.EvalSymlinks(abs)
	}
	if err != nil {
		return path
	}
	return abs
}

// loadExecProfilesDir loads the profiles directory (row 189 M2): every
// <project>.json in it, in name order, except *.proposed.json. The directory
// itself must resolve to a directory outside every agent-writable root, or
// startup refuses. A file that is also a --exec-profile is skipped (it is
// already loaded); any other file that fails to load, whose project is not
// its file stem, or whose project is already configured is left out in
// st.Excluded, and the rest load. It returns the loaded profiles in order.
func loadExecProfilesDir(dir string, paths ExecHostPaths, forbidden []namedRoot, st *ExecStartup, flaggedFiles map[string]string) ([]*ExecProfile, error) {
	abs, err := filepath.Abs(dir)
	if err == nil {
		abs, err = filepath.EvalSymlinks(abs)
	}
	if err != nil {
		return nil, startupErr("--exec-profiles-dir", dir, "does not resolve: %v", err)
	}
	if info, err := os.Stat(abs); err != nil || !info.IsDir() {
		return nil, startupErr("--exec-profiles-dir", dir, "is not a directory")
	}
	if err := checkPlacement("--exec-profiles-dir", dir, abs, forbidden); err != nil {
		return nil, err
	}
	ents, err := os.ReadDir(abs)
	if err != nil {
		return nil, startupErr("--exec-profiles-dir", dir, "%v", err)
	}
	in := ExecLoadInputs{Paths: paths, forbidden: forbidden, LongMaxTimeoutMS: st.LongMaxTimeoutMS}
	var loaded []*ExecProfile
	for _, e := range ents {
		name := e.Name()
		if e.IsDir() || !strings.HasSuffix(name, ExecProfileSuffix) || strings.HasSuffix(name, ExecProposedSuffix) {
			continue
		}
		file := filepath.Join(abs, name)
		if _, dup := flaggedFiles[realpathOr(file)]; dup {
			continue
		}
		stem := strings.TrimSuffix(name, ExecProfileSuffix)
		data, err := readExecProfile(file, forbidden, false)
		var p *ExecProfile
		if err == nil {
			p, err = loadExecProfileBytes(file, data, in)
		}
		if why := admitDirProfile(stem, p, err, st.Profiles, st.Sources); why != "" {
			x := ExecProfileExclusion{File: file, Project: stem, Reason: why}
			var loadErr *ExecStartupError
			if data != nil && !st.OuterContainer && st.Profiles[stem] == nil && errors.As(err, &loadErr) && loadErr.EnvDependent {
				sum := sha256.Sum256(data)
				x.StartupSHA256 = hex.EncodeToString(sum[:])
			}
			st.Excluded = append(st.Excluded, x)
			continue
		}
		st.Profiles[p.Project] = p
		st.Sources[p.Project] = file
		loaded = append(loaded, p)
	}
	return loaded, nil
}

func admitDirProfile(stem string, p *ExecProfile, err error, loaded map[string]*ExecProfile, sources map[string]string) string {
	switch {
	case err != nil:
		return err.Error()
	case p.Project != stem:
		return fmt.Sprintf("its project is %q, not its file name %q: a directory profile is <project>.json", p.Project, stem)
	case loaded[p.Project] != nil:
		return fmt.Sprintf("project %q is already configured by %s", p.Project, sources[p.Project])
	default:
		return ""
	}
}

// RetryExcluded admits only the exact profile bytes retained at startup.
func RetryExcluded(x ExecProfileExclusion, in ExecLoadInputs, loaded map[string]*ExecProfile) (*ExecProfile, string, error) {
	changed := errors.New("changed since startup; restart serve to load it")
	if x.StartupSHA256 == "" {
		return nil, "", changed
	}
	data, err := readExecProfile(x.File, in.forbidden, true)
	if err != nil {
		var readErr *profileReadError
		if errors.As(err, &readErr) {
			return nil, "", changed
		}
		return nil, "", err
	}
	sum := sha256.Sum256(data)
	if hex.EncodeToString(sum[:]) != x.StartupSHA256 {
		return nil, "", changed
	}
	p, err := loadExecProfileBytes(x.File, data, in)
	if err != nil {
		return nil, "", err
	}
	if why := admitDirProfile(x.Project, p, nil, loaded, in.sources); why != "" {
		return nil, "", errors.New(why)
	}
	return p, x.File, nil
}

// execEpisodePattern is the daemon's episode grammar (§4.3).
var execEpisodePattern = regexp.MustCompile(`^[a-z0-9][a-z0-9-]{0,63}$`)

type namedRoot struct{ name, path string }

// checkPlacement refuses a confinement-stack path whose realpath lies inside
// an agent-writable root (§4.6 Integrity: placement).
func checkPlacement(flag, value, real string, forbidden []namedRoot) error {
	for _, r := range forbidden {
		if r.path != "" && pathWithin(real, r.path) {
			return startupErr(flag, value, "resolves to %s, inside %s %s: the confinement stack (srt, node, libnode, profiles, "+
				"cache seeds) must lie outside the workspace root, the state dir and every exec cache", real, r.name, r.path)
		}
	}
	return nil
}

// checkExecChainPlacement checks the configured spelling and every component
// before following a link, including links in parent directories. Checking
// only EvalSymlinks' final result would trust an agent-writable steering link.
func checkExecChainPlacement(flag, value, path string, forbidden []namedRoot) error {
	abs, err := filepath.Abs(path)
	if err != nil {
		return startupErr(flag, value, "does not resolve: %v", err)
	}
	if err := checkPlacement(flag, value, abs, forbidden); err != nil {
		return err
	}
	pending := strings.Split(abs, string(filepath.Separator))
	prefix := string(filepath.Separator)
	links := 0
	for len(pending) > 0 {
		part := pending[0]
		pending = pending[1:]
		if part == "" || part == "." {
			continue
		}
		if part == ".." {
			prefix = filepath.Dir(prefix)
			continue
		}
		candidate := filepath.Join(prefix, part)
		if err := checkPlacement(flag, value, candidate, forbidden); err != nil {
			return err
		}
		info, err := os.Lstat(candidate)
		if err != nil {
			return startupErr(flag, value, "does not resolve: %v", err)
		}
		if info.Mode()&os.ModeSymlink == 0 {
			prefix = candidate
			continue
		}
		links++
		if links > 255 {
			return startupErr(flag, value, "too many symlinks")
		}
		target, err := os.Readlink(candidate)
		if err != nil {
			return startupErr(flag, value, "does not resolve: %v", err)
		}
		if filepath.IsAbs(target) {
			prefix = string(filepath.Separator)
		}
		// Do not Clean a link's target: a/../b must visit a first,
		// because a itself may be a symlink into a forbidden root.
		pending = append(strings.Split(target, string(filepath.Separator)), pending...)
	}
	return nil
}

// resolveExecNode resolves --exec-node once (default: node on PATH), checks
// its placement (the binary, its directory and its libnode) and its version.
func resolveExecNode(ctx context.Context, flagValue string, forbidden []namedRoot) (string, error) {
	found, err := execNodePath(flagValue)
	if err != nil {
		return "", err
	}
	if err := checkExecChainPlacement("--exec-node", flagValue, found, forbidden); err != nil {
		return "", err
	}
	abs, err := filepath.Abs(found)
	if err == nil {
		abs, err = filepath.EvalSymlinks(abs)
	}
	if err != nil {
		return "", startupErr("--exec-node", flagValue, "does not resolve: %v", err)
	}
	if info, err := os.Stat(abs); err != nil || !info.Mode().IsRegular() || info.Mode().Perm()&0o111 == 0 {
		return "", startupErr("--exec-node", flagValue, "%s is not an executable file", abs)
	}
	for _, p := range []string{abs, filepath.Dir(abs)} {
		if err := checkPlacement("--exec-node", flagValue, p, forbidden); err != nil {
			return "", err
		}
	}
	libs, err := libnodeDigests(abs)
	if err != nil {
		return "", &ExecStartupError{Flag: "--exec-node", Value: flagValue, Err: err}
	}
	for _, l := range libs {
		if err := checkExecChainPlacement("--exec-node", flagValue, l.Path, forbidden); err != nil {
			return "", err
		}
	}
	if err := checkExecNodeVersion(ctx, abs); err != nil {
		return "", startupErr("--exec-node", flagValue, "%v", err)
	}
	return abs, nil
}

func execNodePath(flagValue string) (string, error) {
	name := flagValue
	if name == "" {
		name = "node"
	}
	found := name
	if !strings.Contains(name, "/") {
		p, err := exec.LookPath(name)
		if err != nil {
			return "", startupErr("--exec-node", flagValue, "node does not resolve on PATH: %v", err)
		}
		found = p
	}
	return filepath.Abs(found)
}

func checkExecNodeVersion(ctx context.Context, abs string) error {
	vctx, cancel := context.WithTimeout(ctx, execNodeVersionBudget)
	defer cancel()
	out, err := runBounded(vctx, handlerBounds{execTimeout: execNodeVersionBudget}, handlerCommand{
		path: abs, args: []string{"--version"}, dir: "/", env: execHostEnv()})
	if err != nil {
		var exited *HandlerExitError
		if errors.As(err, &exited) && len(exited.Output) > 0 {
			return fmt.Errorf("%s (--version failed)", firstExecFailure(string(exited.Output)))
		}
		return fmt.Errorf("%s --version: %w", abs, err)
	}
	version := strings.TrimSpace(string(out))
	major, minor, ok := parseNodeVersion(version)
	if !ok {
		return fmt.Errorf("%s --version printed %q, not vMAJOR.MINOR.PATCH", abs, version)
	}
	if major < ExecMinNode[0] || (major == ExecMinNode[0] && minor < ExecMinNode[1]) {
		return fmt.Errorf("version %s is below %d.%d (srt's engines)", version, ExecMinNode[0], ExecMinNode[1])
	}
	return nil
}

func parseNodeVersion(v string) (int, int, bool) {
	parts := strings.Split(strings.TrimPrefix(v, "v"), ".")
	if !strings.HasPrefix(v, "v") || len(parts) != 3 {
		return 0, 0, false
	}
	major, err1 := strconv.Atoi(parts[0])
	minor, err2 := strconv.Atoi(parts[1])
	return major, minor, err1 == nil && err2 == nil
}

// resolveExecSandboxDir accepts srt's node_modules dir, or the package dir
// inside one, and returns the node_modules dir World archives whole (V42).
func resolveExecSandboxDir(dir string, forbidden []namedRoot) (string, error) {
	abs, err := filepath.Abs(dir)
	if err == nil {
		abs, err = filepath.EvalSymlinks(abs)
	}
	if err != nil {
		return "", startupErr("--exec-sandbox", dir, "does not resolve: %v", err)
	}
	nm := abs
	if _, err := os.Stat(filepath.Join(abs, "@anthropic-ai", "sandbox-runtime", "package.json")); err != nil {
		var pkg struct{ Name string }
		raw, rerr := os.ReadFile(filepath.Join(abs, "package.json"))
		if rerr != nil || json.Unmarshal(raw, &pkg) != nil || pkg.Name != ExecSandboxPackage ||
			filepath.Base(filepath.Dir(abs)) != "@anthropic-ai" {
			return "", startupErr("--exec-sandbox", dir, "is neither a node_modules holding %s nor that package's directory "+
				"(install it with npm install %s@%s)", ExecSandboxPackage, ExecSandboxPackage, ExecSandboxRelease)
		}
		nm = filepath.Dir(filepath.Dir(abs))
	}
	if err := checkPlacement("--exec-sandbox", dir, nm, forbidden); err != nil {
		return "", err
	}
	return nm, nil
}

// loadExecProfileFile reads one --exec-profile once (§4.6 "Profile"):
// placement, the in-memory loader, the read_roots host rules and each cache
// seed's placement.
func loadExecProfileFile(file string, h ExecHostPaths, forbidden []namedRoot) (*ExecProfile, error) {
	return loadExecProfileFileWithLongMax(file, h, forbidden, ExecLongMaxTimeoutMS)
}

func loadExecProfileFileWithLongMax(file string, h ExecHostPaths, forbidden []namedRoot, longMaxMS int) (*ExecProfile, error) {
	data, err := readExecProfile(file, forbidden, false)
	if err != nil {
		return nil, err
	}
	return loadExecProfileBytes(file, data, ExecLoadInputs{Paths: h, forbidden: forbidden, LongMaxTimeoutMS: longMaxMS})
}

// profileReadError identifies an unavailable file, separately from placement.
type profileReadError struct{ error }

func (e *profileReadError) Unwrap() error { return e.error }

func readExecProfile(file string, forbidden []namedRoot, regularOnly bool) ([]byte, error) {
	abs, err := filepath.Abs(file)
	if err == nil {
		abs, err = filepath.EvalSymlinks(abs)
	}
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return nil, &profileReadError{startupErr("--exec-profile", file, "does not exist")}
		}
		return nil, &profileReadError{startupErr("--exec-profile", file, "does not resolve: %v", err)}
	}
	if err := checkPlacement("--exec-profile", file, abs, forbidden); err != nil {
		return nil, err
	}
	// A retry must not block the entire pass on a replacement FIFO or device.
	if regularOnly {
		info, err := os.Stat(abs)
		if err != nil {
			return nil, &profileReadError{startupErr("--exec-profile", file, "%v", err)}
		}
		if !info.Mode().IsRegular() {
			return nil, &profileReadError{startupErr("--exec-profile", file, "is not a regular file")}
		}
	}
	data, err := os.ReadFile(abs)
	if err != nil {
		return nil, &profileReadError{startupErr("--exec-profile", file, "%v", err)}
	}
	return data, nil
}

func loadExecProfileBytes(file string, data []byte, in ExecLoadInputs) (*ExecProfile, error) {
	p, err := ParseExecProfileWithLongMax(data, in.LongMaxTimeoutMS)
	if err != nil {
		return nil, profileStartupErr(file, err)
	}
	if err := checkExecProfilePaths(file, p, in); err != nil {
		return nil, err
	}
	return p, nil
}

func checkExecProfilePaths(file string, p *ExecProfile, in ExecLoadInputs) error {
	commands := []ExecProfileCommand{p.Probe}
	for _, id := range sortedKeys(p.Commands) {
		commands = append(commands, p.Commands[id])
	}
	var firstRepairable error
	for _, c := range commands {
		if err := checkExecCommandPath(file, c, in.forbidden); err != nil {
			var startup *ExecStartupError
			if !errors.As(err, &startup) || !startup.EnvDependent {
				return err
			}
			if firstRepairable == nil {
				firstRepairable = err
			}
		}
	}
	if firstRepairable != nil {
		return firstRepairable
	}
	if err := CheckExecReadRoots(p.ReadRoots, in.Paths); err != nil {
		return profileStartupErr(file, err)
	}
	for _, name := range sortedKeys(p.Caches) {
		seed := p.Caches[name].Seed
		if seed == "" {
			continue
		}
		real, err := filepath.EvalSymlinks(seed)
		if err != nil {
			return hostPathStartupErr(file, seed, "exec profile: caches.%s.seed: %q does not resolve: %v", name, seed, err)
		}
		if info, err := os.Stat(real); err != nil || !info.IsDir() {
			return hostPathStartupErr(file, seed, "exec profile: caches.%s.seed: %q is not a directory", name, seed)
		}
		if err := checkPlacement("--exec-profile", file+" caches."+name+".seed", real, in.forbidden); err != nil {
			return err
		}
	}
	return nil
}

func checkExecCommandPath(file string, c ExecProfileCommand, forbidden []namedRoot) error {
	real, err := filepath.EvalSymlinks(c.Argv0)
	if err != nil {
		return hostPathStartupErr(file, c.Argv0, "argv[0] %s: %v", c.Argv0, err)
	}
	if _, _, err := resolveArgv0(real, nil); err != nil {
		var pathErr *argvPathError
		return &ExecStartupError{Flag: "--exec-profile", Value: file, Err: fmt.Errorf("argv[0] %s: %v", c.Argv0, err), EnvDependent: errors.As(err, &pathErr) && repairableHostPath(c.Argv0)}
	}
	return checkExecChainPlacement("--exec-profile", file+" argv[0] "+c.Argv0, c.Argv0, forbidden)
}

// ExecHostPaths are the canonical host paths the exec fence is drawn
// around: all three are denied for reading inside the sandbox (§4.4).
type ExecHostPaths struct {
	OperatorHome  string
	StateDir      string
	WorkspaceRoot string
}

// ExecProbeDecoys are the startup probe's three fixed decoys (§4.6 arm 3):
// World plants them unsandboxed before the probe and removes them after;
// they do not depend on any profile.
func ExecProbeDecoys(h ExecHostPaths) []string {
	return []string{
		filepath.Join(h.OperatorHome, ".ailang-worldd-exec-probe-decoy"),
		filepath.Join(h.StateDir, "exec-probe", "decoy"),
		filepath.Join(h.WorkspaceRoot, ".exec-probe-sibling", "decoy"),
	}
}

// pathFold reports whether the host's filesystem compares names without
// case: APFS does (V6), so on darwin every containment test folds case and
// refuses the wider class.
var pathFold = runtime.GOOS == "darwin"

func pathEq(a, b string) bool {
	if pathFold {
		return strings.EqualFold(a, b)
	}
	return a == b
}

// pathWithin reports p equal to or lexically inside dir.
func pathWithin(p, dir string) bool {
	if pathEq(p, dir) || dir == "/" {
		return true
	}
	prefix := strings.TrimSuffix(dir, "/") + "/"
	return len(p) > len(prefix) && pathEq(p[:len(prefix)], prefix)
}

// CheckExecReadRoots applies §4.3's read_roots rules [REVISED r1]: an entry
// is refused when its literal path or its realpath equals or is an ancestor
// of the operator HOME, the state dir or the workspace root; lies inside the
// state dir or the workspace root; equals or contains a probe decoy; or is
// /. srt's own precedence is narrower and platform-specific (V36), and World
// adds each root's realpath to allowRead, so the whole class is refused.
func CheckExecReadRoots(roots []string, h ExecHostPaths) error {
	for _, r := range roots {
		if err := readRootOk(r, r, h); err != nil {
			return err
		}
		real, err := filepath.EvalSymlinks(r)
		if err != nil {
			return &ExecProfileError{Field: "read_roots", Why: fmt.Sprintf("%q does not resolve: %v", r, err), EnvDependent: repairableHostPath(r)}
		}
		if err := readRootOk(r, real, h); err != nil {
			return err
		}
	}
	return nil
}

func readRootOk(entry, p string, h ExecHostPaths) error {
	via := ""
	if p != entry {
		via = fmt.Sprintf(" (its realpath %q)", p)
	}
	if p == "/" {
		return profileErr("read_roots", "%q%s is \"/\"", entry, via)
	}
	for _, d := range []struct{ name, path string }{
		{"the operator HOME", h.OperatorHome}, {"the state dir", h.StateDir}, {"the workspace root", h.WorkspaceRoot},
	} {
		if pathWithin(d.path, p) {
			return profileErr("read_roots", "%q%s equals or is an ancestor of %s %s, which it would re-open", entry, via, d.name, d.path)
		}
	}
	for _, d := range []struct{ name, path string }{{"the state dir", h.StateDir}, {"the workspace root", h.WorkspaceRoot}} {
		if pathWithin(p, d.path) {
			return profileErr("read_roots", "%q%s lies inside %s %s", entry, via, d.name, d.path)
		}
	}
	for _, decoy := range ExecProbeDecoys(h) {
		if pathWithin(decoy, p) {
			return profileErr("read_roots", "%q%s equals or contains the probe decoy %s", entry, via, decoy)
		}
	}
	return nil
}
