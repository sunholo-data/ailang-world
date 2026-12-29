package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/sunholo-data/ailang-world/host/authority"
	"github.com/sunholo-data/ailang-world/host/daemon"
	"github.com/sunholo-data/ailang-world/host/episodeguard"
	"github.com/sunholo-data/ailang-world/host/store"
	"github.com/sunholo-data/ailang-world/host/worktree"
)

// episodeGuardCheck is the shared duplicate-launch guard invoked by CLI and
// operator-runner episode starts; tests may wrap it without bypassing production wiring.
var episodeGuardCheck = episodeguard.CheckAndReserve

func derivePresetEpisode(name, root, sessions string, now int64) (string, error) {
	base := name + "-" + time.Unix(now, 0).Local().Format("0601021504")
	for n := 1; n <= 9; n++ {
		id := base
		if n > 1 {
			id += "-" + strconv.Itoa(n)
		}
		free := true
		for _, path := range []string{filepath.Join(root, id), filepath.Join(sessions, id+".session")} {
			_, err := os.Lstat(path)
			if err == nil {
				free = false
			} else if !errors.Is(err, os.ErrNotExist) {
				return "", err
			}
		}
		if free {
			if !workspaceEpisodePattern.MatchString(id) {
				return "", fmt.Errorf("derived episode %s exceeds episode grammar; pass an episode id", id)
			}
			return id, nil
		}
	}
	return "", presetRefusal(base+" … -9 all exist (F5)", "every derived id is occupied", "pass an episode id")
}

func checkPresetDaemon(h daemon.HealthResponse, req *mintRequest, p *resolvedPreset, addr string) error {
	if same, _ := store.SameDatabase(h.DBPath, p.Daemon.DB); !same {
		return presetRefusal(fmt.Sprintf("the daemon serves store %s; preset %s names %s (F6)", h.DBPath, p.Name, p.Daemon.DB), "a preset must bind the served store", "fix the preset daemon, or run service status")
	}
	return checkDaemon(h, req, addr, episodeSelfBuild())
}

type presetStartOverride struct {
	name, value string
}

type presetStartInput struct {
	episodes                         []string
	workspaceRoot, hostsDir          string
	launching, headless, interactive bool
	acp                              bool
	acpCmd                           string
	overrides                        []presetStartOverride
	readTask                         func() (source string, data []byte, err error)
}

type presetStartRead struct {
	mint          *mintRequest
	preset        *resolvedPreset
	health        daemon.HealthResponse
	taskCopy, mcp string
	task          []byte
	launchMode    string
	launchWall    time.Duration
	launchBinary  string
}

// resolvePresetStart reads the local preset, Git, credential and daemon inputs
// for review. It does not lock, prompt, provision files, mint or launch. The
// terminal supplies a task-file reader. A runner can supply frozen inline bytes.
func resolvePresetStart(ctx context.Context, name, dir, profilesDir string, input presetStartInput, now func() int64) (*presetStartRead, error) {
	p, err := loadLaunchPreset(ctx, name, dir, profilesDir, input.workspaceRoot)
	if err != nil {
		return nil, err
	}
	if p.Preset.App != nil {
		pin, _, err := publishedApp(ctx, p.Daemon.DB, p.Preset.App.Name)
		if err != nil {
			return nil, err
		}
		if pin != *p.Preset.App {
			return nil, errors.New("app publication changed; resolve the launch preset again")
		}
		if len(input.overrides) > 0 || (input.interactive && p.Preset.Launch.Mode != "interactive") || (input.headless && p.Preset.Launch.Mode != "headless") {
			return nil, errors.New("app starts use the published launch settings")
		}
	}
	acpOpts := acpLaunchOptions{enabled: input.acp, cmd: input.acpCmd}
	useACP := acpOpts.active(p.Preset)
	var mode string
	var wall time.Duration
	if input.launching {
		if useACP && input.interactive {
			return nil, errors.New("--acp and --interactive are mutually exclusive")
		}
		mode, wall, err = launchMode(p.Preset, input.headless || useACP, input.interactive)
		if err != nil {
			return nil, err
		}
		if mode == "headless" && input.readTask == nil {
			return nil, presetRefusal("--launch needs --task", "headless launch runs the pinned task", "add --task <file>")
		}
	}
	if len(input.episodes) > 1 {
		return nil, errors.New("expected at most one episode id")
	}
	ep := ""
	if len(input.episodes) == 1 {
		ep = input.episodes[0]
	} else {
		ep, err = derivePresetEpisode(name, p.Daemon.WorkspaceRoot, p.Daemon.SessionsDir, now())
		if err != nil {
			return nil, err
		}
	}
	if !workspaceEpisodePattern.MatchString(ep) {
		return nil, fmt.Errorf("episode %q does not match %s", ep, workspaceEpisodePattern)
	}
	agent, model, ttl, branch := p.Preset.Agent, p.Preset.Model, p.Preset.TTLS, "world/"+ep
	overrides := []string{}
	overrideLines := []string{}
	modelOverridden := false
	for _, override := range input.overrides {
		switch override.name {
		case "agent":
			overrideLines = append(overrideLines, "agent "+override.value+" (preset: "+agent+")")
			agent = override.value
		case "model":
			overrideLines = append(overrideLines, "model "+override.value+" (preset: "+model+")")
			model = override.value
			modelOverridden = true
		case "ttl":
			overrideLines = append(overrideLines, "ttl "+override.value+" (preset: "+strconv.FormatInt(ttl, 10)+")")
			ttl, _ = strconv.ParseInt(override.value, 10, 64)
		case "branch":
			overrideLines = append(overrideLines, "branch "+override.value+" (preset: "+branch+")")
			branch = override.value
		}
		overrides = append(overrides, override.name)
	}
	if agent != p.Preset.Agent && !modelOverridden && model != "" {
		overrideLines = append(overrideLines, "model <default for "+agent+"> (cleared preset "+p.Preset.Agent+" model: "+model+")")
		model = ""
	}
	if agent != "claude" && agent != "codex" && agent != "agy" && agent != "oma" && agent != "motoko" {
		return nil, errors.New("agent must be claude, codex, agy, oma or motoko")
	}
	if !useACP && input.launching && mode == "headless" && agent == "oma" {
		useACP = true
	}
	var binary string
	if input.launching {
		if useACP {
			binary, _, err = resolveACPCommandWithModel(agent, input.acpCmd, model)
		} else {
			binary, err = launchBinary(agent)
		}
		if err != nil {
			return nil, err
		}
		if mode == "interactive" {
			if _, err := launchLauncher(agent, input.hostsDir, p.Daemon.Addr); err != nil {
				return nil, err
			}
		}
		launchDir := filepath.Join(filepath.Dir(p.Daemon.SessionsDir), "launch", ep)
		if err := validateLaunchDir(launchDir, p.Daemon.WorkspaceRoot, filepath.Join(p.Daemon.WorkspaceRoot, ep), p.Daemon.SessionsDir); err != nil {
			return nil, err
		}
		if err := launchLockCheck(filepath.Join(p.Daemon.SessionsDir, ep+".launch.lock")); err != nil {
			return nil, err
		}
	}
	if ttl < 0 {
		return nil, errors.New("ttl must be non-negative")
	}
	git, err := sessionGit()
	if err != nil {
		return nil, err
	}
	query := func(args ...string) (string, error) {
		s, err := worktree.Output(ctx, git, append([]string{"-C", p.Preset.Repo}, args...))
		return strings.TrimSpace(s), err
	}
	if _, err := query("check-ref-format", "refs/heads/"+branch); err != nil {
		return nil, err
	}
	existing := false
	if _, err := query("show-ref", "--verify", "refs/heads/"+branch); err == nil {
		existing = true
	}
	branchOverridden := false
	for _, o := range overrides {
		if o == "branch" {
			branchOverridden = true
		}
	}
	if existing && !branchOverridden {
		return nil, errors.New("derived branch already exists; pass --branch explicitly or choose another episode")
	}
	if existing {
		list, err := query("worktree", "list", "--porcelain")
		if err != nil {
			return nil, err
		}
		if strings.Contains("\n"+list+"\n", "\nbranch refs/heads/"+branch+"\n") {
			return nil, fmt.Errorf("existing branch %s is checked out in another worktree; choose a free branch", branch)
		}
	} else {
		// When branching a new worktree from base, prefer a freshly fetched
		// <remote>/<base> if it is strictly ahead of local <base>, without
		// touching the main checkout's working tree or local branch ref.
		if fresh, err := worktree.ResolveFreshBase(ctx, git, p.Preset.Repo, p.Preset.Remote, p.Preset.Base); err == nil && fresh.FromRemote {
			p.BaseSHA = fresh.SHA
			p.Lag = "from " + p.Preset.Remote + "/" + p.Preset.Base
		}
	}
	sessionFile := filepath.Join(p.Daemon.SessionsDir, ep+".session")
	taskCopy := filepath.Join(p.Daemon.SessionsDir, ep+".task.md")
	mcp := ""
	if agent == "claude" {
		mcp = filepath.Join(p.Daemon.SessionsDir, ep+".mcp.json")
	}
	if mode == "interactive" || useACP {
		mcp = ""
	}
	for _, path := range []string{sessionFile, taskCopy, mcp} {
		if path == "" {
			continue
		}
		if _, err := os.Lstat(path); err == nil {
			return nil, fmt.Errorf("%s already exists; choose another episode", path)
		} else if !errors.Is(err, os.ErrNotExist) {
			return nil, err
		}
	}
	var taskData []byte
	var taskRecord *store.StartTask
	if input.readTask != nil {
		var path string
		path, taskData, err = input.readTask()
		if err != nil {
			return nil, err
		}
		taskRecord = &store.StartTask{Path: path, SHA256: serviceHash(taskData), Title: store.StartTaskTitle(taskData)}
	}
	req, err := prepareMint(mintOptions{verb: "episode start", episode: ep, db: p.Daemon.DB, credsDB: p.Daemon.CredentialsDB,
		wsRoot: p.Daemon.WorkspaceRoot, repo: p.Preset.Repo, branch: branch, grants: p.Grants, ttl: ttl,
		outPath: sessionFile, outDirCreate: true, profile: p.Preset.Profile, profilesDir: profilesDir})
	if err != nil {
		return nil, err
	}
	if req.prof != nil && req.prof.Digest != p.ProfileDigest {
		return nil, errors.New("exec profile changed during validation; run episode start again")
	}
	if req.reuse {
		return nil, errors.New("launch preset episode already has a worktree; choose another episode")
	}
	// A CLI never upgrades an older credentials store.
	if _, err := os.Stat(req.credPath); err == nil {
		ro, err := store.OpenCredentialsReadOnly(req.credPath)
		if err != nil {
			return nil, err
		}
		version := ro.Version()
		_ = ro.Close()
		if version < store.CredentialsBindingWriteVersion {
			return nil, &store.UnboundCredentialsStoreError{Path: req.credPath}
		}
	}
	req.startPoint, req.existingBranch = p.BaseSHA, existing
	req.start = p.startRecord(ep, branch, agent, model, ttl, existing, overrides, taskRecord)
	req.start.StartedAt = time.Unix(now(), 0).Format(time.RFC3339)
	var prompt strings.Builder
	fmt.Fprintf(&prompt, "episode %s from preset %s (%s, %s)\n  repo      %s, remote %s = %s\n  base      %s @ %s (%s)\n",
		ep, name, p.SHA256, p.Path, p.Preset.Repo, p.Preset.Remote, p.RemoteURL, p.Preset.Base, p.BaseSHA, p.Lag)
	class := "new branch"
	if existing {
		class = "existing branch"
	}
	fmt.Fprintf(&prompt, "  worktree  %s on %s %s\n  agent     %s %s\n", req.dir, class, branch, agent, model)
	if taskRecord != nil {
		fmt.Fprintf(&prompt, "  task      %s %q (%s)\n", taskRecord.Path, taskRecord.Title, taskRecord.SHA256)
	}
	fmt.Fprintf(&prompt, "  committer %s\n", displayCommitter(p.Preset.Committer))
	fmt.Fprintf(&prompt, "  profile   %s %s\n", p.Preset.Profile, p.ProfileDigest)
	for _, c := range p.Checks {
		class := "UNSANDBOXED: finish asks again"
		if !c.Unsandboxed {
			class = "sandboxed: " + c.Exec
		}
		fmt.Fprintf(&prompt, "  check     %s (%s)\n", c.Name, class)
	}
	fmt.Fprintf(&prompt, "  grants    %s\n  session   %ds\n", grantList(p.Grants), ttl)
	for _, line := range overrideLines {
		fmt.Fprintln(&prompt, "  override  "+line)
	}
	req.presetPrompt = prompt.String()
	h, err := fetchDaemonHealth(p.Daemon.Addr)
	if err != nil {
		return nil, err
	}
	if err := checkPresetDaemon(h, req, p, p.Daemon.Addr); err != nil {
		return nil, err
	}
	return &presetStartRead{mint: req, preset: p, health: h, taskCopy: taskCopy, mcp: mcp,
		task: taskData, launchMode: mode, launchWall: wall, launchBinary: binary}, nil
}

// startRecord is the exact mint input shared by the live read and the runner catalogue.
func (p *resolvedPreset) startRecord(ep, branch, agent, model string, ttl int64, existing bool, overrides []string, task *store.StartTask) *store.EpisodeStart {
	return &store.EpisodeStart{Schema: "world/episode-start/v1", Episode: ep,
		Preset: store.StartPreset{Name: p.Name, Path: p.Path, SHA256: p.SHA256, Bytes: p.File}, Repo: p.Preset.Repo,
		Remote: store.StartRemote{Name: p.Preset.Remote, URL: p.RemoteURL}, Base: store.StartBase{Branch: p.Preset.Base, SHA: p.BaseSHA},
		Branch: branch, BranchExisted: existing, Agent: agent, Model: model, Overrides: overrides, Task: task, Checks: p.Checks, TTLS: ttl}
}

func readPresetStartTask(task string) (string, []byte, error) {
	path, err := filepath.Abs(task)
	if err != nil {
		return "", nil, err
	}
	info, err := os.Stat(path)
	if err != nil {
		return "", nil, err
	}
	if !info.Mode().IsRegular() {
		return "", nil, errors.New("task must be a regular file")
	}
	data, err := os.ReadFile(path)
	return path, data, err
}

func runPresetEpisodeStart(fs *flag.FlagSet, pos []string, name, dir, profilesDir, task string, specs []string, fromAllowance, confirmDuplicate bool, launchID string, out, errOut io.Writer, env sessionEnv) int {
	fail := func(err error) int {
		fmt.Fprintln(errOut, "ailang-worldd episode start: "+err.Error())
		return exitUsage
	}
	if len(specs) != 0 {
		return fail(presetRefusal("grants come from preset "+name+" (F7)", "grants and checks are closed", "edit the preset, or drop --preset"))
	}
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	input := presetStartInput{
		episodes: pos, workspaceRoot: defaultWorldPaths().workspaceRoot, hostsDir: fs.Lookup("hosts-dir").Value.String(),
		launching: fs.Lookup("launch").Value.String() == "true", headless: fs.Lookup("headless").Value.String() == "true",
		interactive: fs.Lookup("interactive").Value.String() == "true",
		acp:         fs.Lookup("acp").Value.String() == "true",
		acpCmd:      fs.Lookup("acp-cmd").Value.String(),
	}
	fs.Visit(func(f *flag.Flag) {
		switch f.Name {
		case "agent", "model", "ttl", "branch":
			input.overrides = append(input.overrides, presetStartOverride{f.Name, f.Value.String()})
		}
	})
	if task != "" {
		input.readTask = func() (string, []byte, error) { return readPresetStartTask(task) }
	}
	read, err := resolvePresetStart(ctx, name, dir, profilesDir, input, env.now)
	if err != nil {
		if launchID != "" {
			if p, pErr := loadLaunchPreset(ctx, name, dir, profilesDir, input.workspaceRoot); pErr == nil {
				if credPath, cErr := credentialsFor(p.Daemon.DB, p.Daemon.CredentialsDB); cErr == nil {
					_ = episodeguard.MarkFailed(credPath, launchID, err.Error(), env.now())
				}
			}
		}
		return fail(err)
	}
	req, p := read.mint, read.preset
	if fromAllowance {
		req.fromAllowance = &authority.AllowanceMintRequest{
			PresetName:   name,
			PresetSHA256: strings.TrimPrefix(p.SHA256, "sha256:"),
			Repo:         filepath.Clean(p.Preset.Repo),
			Start:        *req.start,
		}
	}
	ep := req.episode

	// Shared duplicate-launch guard: runs BEFORE worktree creation, session mint,
	// or standing-allowance draw across every start route.
	var guardRes episodeguard.Reservation
	if req.start != nil && req.start.Task != nil && strings.TrimSpace(req.start.Task.SHA256) != "" {
		exactDigest, altDigest := episodeguard.TaskBytesDigests(read.task)
		if exactDigest == "" {
			exactDigest = req.start.Task.SHA256
		}
		var guardErr error
		guardRes, guardErr = episodeGuardCheck(ctx, episodeguard.Request{
			CredentialsPath:  req.credPath,
			WorldDBPath:      req.db,
			Preset:           name,
			EpisodeID:        ep,
			TaskSHA256:       exactDigest,
			AltTaskSHA256:    altDigest,
			ConfirmDuplicate: confirmDuplicate,
			ExistingLaunchID: launchID,
			Source:           "cli",
			Now:              env.now(),
		})
		if guardErr != nil {
			if launchID != "" {
				_ = episodeguard.MarkFailed(req.credPath, launchID, guardErr.Error(), env.now())
			}
			var dupErr *episodeguard.DuplicateError
			if errors.As(guardErr, &dupErr) {
				return fail(presetRefusal(dupErr.Error(), "an identical preset+task episode is already running", "pass --confirm-duplicate to start another episode anyway"))
			}
			fmt.Fprintln(errOut, "ailang-worldd episode start: "+guardErr.Error())
			return exitFatal
		}
	}
	provisioned := false
	defer func() {
		if provisioned {
			return
		}
		if launchID != "" {
			_ = guardRes.MarkFailed("episode start did not complete", env.now())
		} else {
			_ = guardRes.Release(env.now())
		}
	}()

	effectLock, err := terminalEpisodeLock(req.credPath, ep, nil)
	if err != nil {
		return fail(err)
	}
	defer effectLock.Close()
	taskRecord, taskCopy, taskData, mcp := req.start.Task, read.taskCopy, read.task, read.mcp
	req.afterToken = func(token string) error {
		if taskRecord != nil {
			f, err := os.OpenFile(taskCopy, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o600)
			if err != nil {
				return err
			}
			_, err = f.Write(taskData)
			closeErr := f.Close()
			if err != nil {
				_ = os.Remove(taskCopy)
				return err
			}
			if closeErr != nil {
				_ = os.Remove(taskCopy)
				return closeErr
			}
		}
		if mcp != "" {
			if err := writeMCPConfig(mcp, p.Daemon.Addr, token); err != nil {
				_ = os.Remove(taskCopy)
				return err
			}
		}
		return nil
	}
	if code := provisionEpisode(req, effectLock, out, errOut, env); code != exitOK {
		return code
	}
	provisioned = true
	_ = guardRes.BindEpisode(ep, input.launching, env.now())
	if input.launching {
		code := launchEpisode(ep, name, dir, input.headless, input.interactive, out, errOut, effectLock, input.hostsDir, acpLaunchOptions{enabled: input.acp, cmd: input.acpCmd})
		if code != exitOK {
			_ = guardRes.MarkFailed(fmt.Sprintf("episode launch exited %d", code), env.now())
		}
		return code
	}
	taskPath := ""
	if taskRecord != nil {
		taskPath = taskRecord.Path
	}
	printLaunch(out, launchInfo{episode: ep, agent: req.start.Agent, model: req.start.Model, addr: p.Daemon.Addr, worktree: req.dir,
		branch: req.branch, sessionFile: req.outPath, mcpFile: mcp, task: taskPath, grants: p.Grants})
	return exitOK
}
