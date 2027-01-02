package main

// Row 189 M3a/M3b (design_docs/planned/w-world-onboarding.md §3.1,
// D-WORLD-85: D-189-2 = A, D-189-4 = A): `ailang-worldd episode start`
// provisions an episode on any repo in one attended act and prints the launch
// line for its agent.
//
//  1. Validate everything first: the episode grammar, the repo, the profile,
//     the task file, the session and MCP config files (which must not exist
//     yet) — prepareMint and the checks here — and THEN the daemon on --addr:
//     its /v1/health must report this binary's build identity, the tool
//     binary this build pins, the credentials store this mint writes and, with
//     --profile, the profile with the digest the file has now (AC3). No
//     daemon serving is a refusal that prints the serve line to run; starting
//     one is M3c, not this verb.
//  2. Run session new's path unchanged — provisionEpisode, the one
//     fence-and-mint function: TTY fence, y/N naming the worktree, every grant
//     and the profile digest, the credentials lock, the worktree, the mint,
//     the rollback.
//  3. The token goes to <sessions-dir>/<episode>.session, written once
//     (O_EXCL, 0600, the directory 0700), as session new --out writes it.
//  4. For claude, a private 0600 MCP config <sessions-dir>/<episode>.mcp.json
//     (scripts/floor/arms.py's claude_mcp_config shape); then the launch
//     line: the bare claude argv, or for codex the WORLD_SESSION form, which
//     reads the token from the session file. The token itself is never
//     printed (AC4).
//
// It never execs the agent, commits, pushes or opens a PR.

import (
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"math"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"time"

	"github.com/sunholo-data/ailang-world/host/broker"
	"github.com/sunholo-data/ailang-world/host/container"
	"github.com/sunholo-data/ailang-world/host/daemon"
	"github.com/sunholo-data/ailang-world/host/pins"
	"github.com/sunholo-data/ailang-world/host/store"
	"github.com/sunholo-data/ailang-world/host/verbs"
)

const episodeHelp = `episode finish <episode> --preset <name>: attended local checks, commit and body; see episode finish --help.

Interactive launch (default) and headless launch:
  ailang-worldd episode launch <episode> --preset NAME [--presets-dir D] [--headless]
  --launch             launch after mint (requires a launch preset; --task only with --headless)
  --hosts-dir D        hosts init output directory for interactive launch
  ailang-worldd episode start --resume <episode> --preset NAME
      [--presets-dir D] [--exec-profiles-dir D]
  Resume re-mints an expired session with the pinned start and a fresh terminal y.
  --headless           select headless mode (on start, requires --launch)

Launch presets:
  ailang-worldd episode start [episode] --preset NAME [--presets-dir D] [--task FILE]
      [--agent claude|codex] [--model M] [--ttl S] [--branch EXISTING]
Presets pin the base, grants and checks. Overrides are named at the terminal.
--preset se-tools retains the existing grant-set meaning.

usage: ailang-worldd episode start <episode> --repo <dir> [--branch <name>] [--profile <project>]
           [--task <file>] [--agent claude|codex] [--model <m>] [--ttl 3600]
           [--preset se-tools] [--grant EFFECT=SCOPE:BUDGET]... [--budget 50]
           [--db <path>] [--credentials-db <path>] [--workspace-root <dir>]
           [--sessions-dir <dir>] [--exec-profiles-dir <dir>] [--addr 127.0.0.1:7644 (or service.json's address)] [--request]
       ailang-worldd [--addr <url>] episode report <episode> [--json] [--follow] [--interval 2s]
           (a client verb: see 'ailang-worldd episode report --help')
       ailang-worldd [--addr <url>] episode present <episode> [--json]
           (publish a deterministic A2UI Review Brief: see 'ailang-worldd episode present --help')
       ailang-worldd episode export-patch <episode> [--out <file>] [--base <rev>] [--workspace-root <dir>] [--include-untracked] [--json]
           (read-only unattended patch export: see 'ailang-worldd episode export-patch --help')
       ailang-worldd episode run-remote --request <gs://...|file> [--work-dir <dir>] [--hmac-key-env WORLD_CLOUD_HMAC_KEY] [--out-dir <dir>]
           (in-container Cloud Run executor: see 'ailang-worldd episode run-remote --help')

ATTENDED, like session new: start one World episode on a repo and print the
launch line for its agent. In order:
  1. validate everything (the episode, --repo, --profile, --task, and that the
     session and MCP config files do not exist yet), then GET /v1/health on
     --addr: refused unless the daemon is this binary's build (the same
     executable sha256, or else the same clean vcs revision),
     serves the tool binary this build pins, reads the credentials store this
     mint writes and, with --profile, has loaded that profile with the digest
     the file has now. No daemon serving: refused, naming service start for
     the home service or a serve line for a scratch daemon
     (episode start never starts or restarts a daemon);
  2. session new's own path, unchanged: the /dev/tty fence, a y/N naming the
     worktree (on --branch, default world/<episode>), every grant and the
     profile's project and digest, then the worktree and the mint;
  3. the token is written once to <sessions-dir>/<episode>.session (0600; the
     directory 0700); an existing file is refused before the terminal opens;
  4. for claude, a private 0600 MCP config <sessions-dir>/<episode>.mcp.json,
     then the launch line: the bare claude argv (no native tools, only World's
     MCP tools the grants cover), or for codex the WORLD_SESSION form.
With --launch it runs the agent after mint; otherwise it prints the launch line.
It never commits, pushes or opens a PR. The token is never
printed; it lives only in the .session file and the .mcp.json (delete the
.mcp.json after the run).

  --repo <dir>          the git repository the worktree is added from
  --branch <name>       the worktree's new branch (default world/<episode>)
  --profile <project>   bind the session to <exec-profiles-dir>/<project>.json
                        (as session new --profile) and grant Workspace.Exec
  --task <file>         the task file to hand the agent (its path is printed)
  --agent claude|codex  the launch line to print (default claude)
  --model <m>           passed to the agent in the launch line
  --ttl N               session lifetime in seconds (default 3600)
  --preset, --grant, --budget
                        exactly as session new. Default (neither --preset nor
                        --grant): the se-tools preset without Workspace.Exec,
                        plus Workspace.Exec with --profile, each --budget calls
  --db, --credentials-db, --workspace-root
                        exactly as session new
  --sessions-dir <dir>  default ~/.ailang/world/sessions
  --exec-profiles-dir <dir>
                        where --profile looks (default ~/.ailang-world-exec/profiles)
  --addr host:port      the serving daemon (default 127.0.0.1:7644 or service.json's address; loopback only)
  --request             store a mint request instead of minting: no terminal, no worktree,
                        no token. It prints the request id; 'ailang-worldd approve <id>' mints
                        it after a y/N. It expires in 10 minutes. Not with --launch, --headless,
                        --resume or a launch preset.
`

// defaultEpisodeAddr is the home service fallback; service.json's address takes precedence.
const defaultEpisodeAddr = daemon.DefaultBind

// worldMCPServer is the MCP server name every launch uses (arms.py MCP_SERVER).
const worldMCPServer = "world"

// worldToolAccess are the se-tools transitions and the ACCESS requirement each
// declares (packages/se-tools/transitions.json `access`), in manifest order. A launch
// pre-approves (--allowedTools) exactly the tools the daemon will serve the session:
// the daemon admits a tool by broker.Allows on its access requirement
// (host/transitionreg Request.Allowed), and allowedTools asks that same question with
// that same function, the broker law in sketches/effectbroker.ail. A tool's other
// declared effects (ailang-run's Ailang.RunEnv and Ailang.RunNet) are per-call options
// the broker gates on each call. Requiring them here used to keep ailang-run out of a
// headless run whose session held only Ailang.Run, so the agent's first call stalled on a
// permission prompt nobody could answer (the row 274 docparse-convert demo, 2026-11-29).
// TestEpisodeToolEffectsMatchTheManifest re-derives the table from the manifest.
var worldToolAccess = []struct {
	tool   string
	access broker.Requirement
}{
	{"ailang-read", broker.Requirement{Effect: broker.EffectWorkspaceRead, Scope: "worktree"}},
	{"ailang-write", broker.Requirement{Effect: broker.EffectWorkspaceWrite, Scope: "worktree"}},
	{"ailang-edit", broker.Requirement{Effect: broker.EffectWorkspaceWrite, Scope: "worktree"}},
	{"ailang-delete", broker.Requirement{Effect: broker.EffectWorkspaceDelete, Scope: "worktree"}},
	{"ailang-check", broker.Requirement{Effect: broker.EffectAilangCheck, Scope: "worktree"}},
	{"ailang-verify", broker.Requirement{Effect: broker.EffectAilangCheck, Scope: "worktree"}},
	{"ailang-run", broker.Requirement{Effect: broker.EffectAilangRun, Scope: "worktree"}},
	{"builtins-search", broker.Requirement{Effect: broker.EffectAilangDiscover, Scope: "worktree"}},
	{"examples-search", broker.Requirement{Effect: broker.EffectAilangDiscover, Scope: "worktree"}},
	{"ailang-cli", broker.Requirement{Effect: broker.EffectAilangCLI, Scope: "worktree"}},
	{"workspace-exec", broker.Requirement{Effect: broker.EffectWorkspaceExec, Scope: "worktree"}},
	{"workspace-search", broker.Requirement{Effect: broker.EffectWorkspaceRead, Scope: "worktree"}},
	{"workspace-list", broker.Requirement{Effect: broker.EffectWorkspaceRead, Scope: "worktree"}},
	{"skill-list", broker.Requirement{Effect: broker.EffectAilangDiscover, Scope: "skills"}},
	{"skill-read", broker.Requirement{Effect: broker.EffectAilangDiscover, Scope: "skills"}},
	{"episode-status", broker.Requirement{Effect: broker.EffectWorkspaceRead, Scope: "episode"}},
	{"workspace-diff", broker.Requirement{Effect: broker.EffectWorkspaceRead, Scope: "episode"}},
	{"world-status", broker.Requirement{Effect: broker.EffectWorkspaceRead, Scope: "episode"}},
	{"world-history", broker.Requirement{Effect: broker.EffectWorkspaceRead, Scope: "history"}},
	{"workspace-exec-start", broker.Requirement{Effect: broker.EffectWorkspaceExecLong, Scope: "worktree"}},
	{"workspace-exec-collect", broker.Requirement{Effect: broker.EffectWorkspaceExecLong, Scope: "worktree"}},
}

// Test seams: this binary's build identity, and the /v1/health fetch.
var (
	episodeSelfBuild  = daemon.CurrentBuild
	fetchDaemonHealth = getDaemonHealth
)

func defaultSessionsDir() string {
	home, err := os.UserHomeDir()
	if err != nil || home == "" {
		home = "."
	}
	return filepath.Join(home, ".ailang", "world", "sessions")
}

// runEpisode dispatches the `episode` verb family. addr is the global
// --addr, which only `episode report` (a client verb) uses.
func runEpisode(addr string, args []string, stdout, stderr io.Writer) int {
	if len(args) == 0 {
		fmt.Fprint(stderr, episodeHelp)
		return exitUsage
	}
	switch args[0] {
	case "start":
		return runEpisodeStart(args[1:], stdout, stderr, realSessionEnv())
	case "launch":
		return runEpisodeLaunch(args[1:], stdout, stderr)
	case "finish":
		return runEpisodeFinish(args[1:], stdout, stderr, realSessionEnv())
	case "report":
		return runEpisodeReport(addr, args[1:], stdout, stderr)
	case "present":
		return runEpisodePresent(addr, args[1:], stdout, stderr)
	case "export-patch":
		return runEpisodeExportPatch(args[1:], stdout, stderr)
	case "run-remote":
		return runEpisodeRunRemote(args[1:], stdout, stderr)
	case "gc":
		return runEpisodeGC(args[1:], stdout, stderr)
	case "--help", "-help", "-h", "help":
		fmt.Fprint(stdout, episodeHelp)
		return exitOK
	default:
		fmt.Fprintf(stderr, "ailang-worldd episode: unknown subcommand %q\n\n", args[0])
		fmt.Fprint(stderr, episodeHelp)
		return exitUsage
	}
}

// episodeContainerGate is the container gate check for `episode start --ephemeral-container`
// (w-ple M1). Production always uses container.CheckRuntimeGate; tests may override it.
var episodeContainerGate = container.CheckRuntimeGate

// episodeFlagSetSeen, when set (tests only), is shown each episode start and finish flag set as built,
// before any parse: row 243 V4 S1's TestOperatorFlagParity holds host/verbs' mirror to them.
var episodeFlagSetSeen func(fs *flag.FlagSet)

func runEpisodeStart(args []string, stdout, stderr io.Writer, env sessionEnv) int {
	def := defaultWorldPaths()
	fs := flag.NewFlagSet("ailang-worldd episode start", flag.ContinueOnError)
	fs.SetOutput(stderr)
	fs.Usage = func() {}
	db := fs.String("db", def.db, "existing world store")
	credsDB := fs.String("credentials-db", "", credentialsDBUsage)
	wsRoot := fs.String("workspace-root", def.workspaceRoot, "workspace root")
	repo := fs.String("repo", "", "git repository the worktree is added from")
	branch := fs.String("branch", "", "the worktree's new branch (default world/<episode>)")
	profile := fs.String("profile", "", "bind the session to this exec profile's project")
	profilesDir := fs.String("exec-profiles-dir", defaultExecProfilesDir(), "where --profile looks")
	task := fs.String("task", "", "the task file to hand the agent")
	agent := fs.String("agent", "claude", "claude, codex, agy, oma or motoko")
	model := fs.String("model", "", "the agent's model")
	ttl := fs.Int64("ttl", 3600, "session lifetime in seconds")
	preset := fs.String("preset", "", "launch preset, or se-tools grant set")
	presetsDir := fs.String("presets-dir", defaultPresetsDir(), "launch presets")
	resume := fs.String("resume", "", "resume an expired episode")
	fs.String("hosts-dir", defaultHostsDir(), "hosts init output directory")
	launch := fs.Bool("launch", false, "launch after the attended mint")
	headless := fs.Bool("headless", false, "headless launch; requires --launch")
	interactive := fs.Bool("interactive", false, "interactive launch (overrides preset mode); requires --launch")
	fromAllowance := fs.Bool("from-allowance", false, "draw session from an approved standing allowance (no y/N prompt; requires --preset)")
	request := fs.Bool("request", false, "store a mint request instead of minting (no terminal; approve it with ailang-worldd approve <id>)")
	var grantSpecs multiFlag
	fs.Var(&grantSpecs, "grant", "EFFECT=SCOPE:BUDGET, repeatable")
	budget := fs.Int64("budget", 50, "budget of each preset grant")
	sessionsDir := fs.String("sessions-dir", defaultSessionsDir(), "where the session file and the MCP config are written")
	addr := fs.String("addr", defaultServiceBind(), "the serving daemon, host:port")
	ephemeralContainer := fs.Bool("ephemeral-container", false, "unattended single-episode container mint (Linux-only, gated by container fence)")
	acpFlag := fs.Bool("acp", false, "launch headless via Agent Client Protocol (ACP) over stdio; requires --launch")
	acpCmd := fs.String("acp-cmd", "", "explicit ACP harness command (implies --acp); requires --launch")
	confirmDuplicate := fs.Bool("confirm-duplicate", false, "allow starting an episode even when an identical preset+task episode is already running")
	launchID := fs.String("launch-id", "", "durable server launch identifier to bind to this episode")
	if episodeFlagSetSeen != nil {
		episodeFlagSetSeen(fs)
	}
	positional, err := verbs.ParseInterleaved(fs, args)
	if err != nil {
		if errors.Is(err, flag.ErrHelp) {
			fmt.Fprint(stdout, episodeHelp)
			return exitOK
		}
		for _, arg := range args {
			if arg == "--resume" || strings.HasPrefix(arg, "--resume=") {
				fmt.Fprintln(stderr, presetRefusal("--resume takes only --preset, --presets-dir and --exec-profiles-dir", "resume reuses the pinned start", "ailang-worldd episode start --resume "+*resume+" --preset "+*preset))
				return exitUsage
			}
		}
		fmt.Fprint(stderr, episodeHelp)
		return exitUsage
	}
	fail := func(format string, a ...any) int {
		fmt.Fprintf(stderr, "ailang-worldd episode start: "+format+"\n", a...)
		return exitUsage
	}

	useACP := *acpFlag || strings.TrimSpace(*acpCmd) != ""
	resumeSet := false
	fs.Visit(func(f *flag.Flag) { resumeSet = resumeSet || f.Name == "resume" })
	if *ephemeralContainer {
		switch {
		case *request:
			return fail("--ephemeral-container cannot be combined with --request")
		case resumeSet:
			return fail("--ephemeral-container cannot be combined with --resume")
		case *fromAllowance:
			return fail("--ephemeral-container cannot be combined with --from-allowance")
		case *launch || *headless || *interactive || useACP:
			return fail("--ephemeral-container cannot be combined with --launch, --headless, --interactive, or --acp")
		}
		credPath := *credsDB
		if credPath == "" {
			var cerr error
			credPath, cerr = store.DefaultCredentialsPath(*db)
			if cerr != nil {
				return fail("refusing: %v", cerr)
			}
		}
		if err := episodeContainerGate(*addr, *db, credPath, *wsRoot); err != nil {
			return fail("refusing: %v", err)
		}
	}

	if *request {
		why := "a request carries no launch callbacks or start records (row 201 §2.5)"
		switch {
		case resumeSet:
			return fail("--request cannot be combined with --resume: %s; fix: drop --request", why)
		case *launch:
			return fail("--request cannot be combined with --launch: %s; fix: drop --launch, then run the launch line approve prints", why)
		case *headless:
			return fail("--request cannot be combined with --headless: %s; fix: drop --headless", why)
		case *interactive:
			return fail("--request cannot be combined with --interactive: %s; fix: drop --interactive", why)
		case useACP:
			return fail("--request cannot be combined with --acp: %s; fix: drop --acp", why)
		case *preset != "" && *preset != "se-tools":
			return fail("--request cannot be combined with a launch preset (--preset %s): %s; fix: use --grant or --preset se-tools", *preset, why)
		}
	}
	if resumeSet {
		return runEpisodeResume(fs, positional, *resume, *preset, *presetsDir, *profilesDir, stdout, stderr, env)
	}
	if *headless && *interactive {
		return fail("%v", presetRefusal("--headless and --interactive are mutually exclusive", "choose one launch mode", "drop --headless or --interactive"))
	}
	if useACP && *interactive {
		return fail("%v", presetRefusal("--acp and --interactive are mutually exclusive", "ACP launches run headless over stdio", "drop --acp or --interactive"))
	}
	if *headless && !*launch {
		return fail("%v", presetRefusal("--headless requires --launch on episode start", "headless selects a launch mode", "add --launch with a launch preset"))
	}
	if useACP && !*launch {
		return fail("%v", presetRefusal("--acp requires --launch on episode start", "ACP selects a launch protocol", "add --launch with a launch preset"))
	}
	if *interactive && !*launch {
		return fail("%v", presetRefusal("--interactive requires --launch on episode start", "interactive selects a launch mode", "add --launch with a launch preset"))
	}
	if (*launch || *headless || *interactive || useACP) && (*preset == "" || *preset == "se-tools") {
		return fail("%v", presetRefusal("--launch, --headless, --interactive, and --acp require a launch preset", "the launch settings and task must be pinned", "use --preset <name>"))
	}

	if *fromAllowance && (*preset == "" || *preset == "se-tools") {
		return fail("%v", presetRefusal("--from-allowance requires a launch preset", "standing allowances are bound per preset (D-WORLD-96)", "use --preset <name>"))
	}
	if *fromAllowance && *request {
		return fail("--from-allowance cannot be combined with --request")
	}

	// Launch presets validate before daemon contact and share the existing fence.
	if *preset != "" && *preset != "se-tools" {
		return runPresetEpisodeStart(fs, positional, *preset, *presetsDir, *profilesDir, *task, grantSpecs, *fromAllowance, *confirmDuplicate, *launchID, stdout, stderr, env)
	}

	// 1. Validate everything before the daemon check and the fence.
	if len(positional) != 1 {
		fmt.Fprint(stderr, episodeHelp)
		return exitUsage
	}
	episode := positional[0]
	if !workspaceEpisodePattern.MatchString(episode) {
		return fail("episode %q does not match %s", episode, workspaceEpisodePattern)
	}
	if *agent != "claude" && *agent != "codex" && *agent != "agy" && *agent != "oma" && *agent != "motoko" {
		return fail("--agent %q: want claude, codex, agy, oma or motoko", *agent)
	}
	hostPort, err := loopbackAddr(*addr)
	if err != nil {
		return fail("--addr %v", err)
	}
	taskPath := ""
	if *task != "" {
		if taskPath, err = filepath.Abs(*task); err == nil {
			var info os.FileInfo
			if info, err = os.Stat(taskPath); err == nil && !info.Mode().IsRegular() {
				err = errors.New("not a regular file")
			}
		}
		if err != nil {
			return fail("--task %s: %v", *task, err)
		}
	}
	if *ttl < 0 || *budget < 0 {
		return fail("--ttl and --budget must be non-negative")
	}
	grants, err := episodeStartGrants(*preset, grantSpecs, *budget, *profile != "")
	if err != nil {
		return fail("%v", err)
	}
	sessDir, err := filepath.Abs(*sessionsDir)
	if err != nil {
		return fail("--sessions-dir: %v", err)
	}
	sessionFile := filepath.Join(sessDir, episode+".session")
	mcpFile := ""
	if *agent == "claude" {
		mcpFile = filepath.Join(sessDir, episode+".mcp.json")
	}
	for _, f := range []string{sessionFile, mcpFile} {
		if f == "" {
			continue
		}
		if _, err := os.Lstat(f); err == nil {
			return fail("%s already exists: episode start writes it once, never over a file; "+
				"if that episode is done, delete it (and revoke its credential: ailang-worldd session revoke --episode %s), or pick another episode", f, episode)
		}
	}
	if *branch == "" {
		*branch = "world/" + episode
	}
	req, err := prepareMint(mintOptions{verb: "episode start", episode: episode, db: *db, credsDB: *credsDB,
		wsRoot: *wsRoot, repo: *repo, branch: *branch, grants: grants, ttl: *ttl,
		outPath: sessionFile, outDirCreate: true, profile: *profile, profilesDir: *profilesDir})
	if err != nil {
		return fail("%v", err)
	}
	req.ephemeralContainer = *ephemeralContainer
	// ...then the daemon (AC3), still before the fence.
	homeService, isService := homeServiceRecord()
	isService = isService && serviceAddressMatches(hostPort, homeService)
	health, err := fetchDaemonHealth(hostPort)
	if err != nil {
		var down *daemonUnreachableError
		if errors.As(err, &down) {
			if isService {
				return fail("refusing: the World service is not serving at %s\n  why: %v; episode start reuses a serving daemon and never starts one\n  next: ailang-worldd service start (ailang-worldd service status shows why it stopped)", hostPort, down.err)
			}
			return fail("refusing: no daemon is serving on %s (%v). episode start reuses a serving daemon and never starts one: "+
				"start it in another terminal, then run this again:\n  %s", hostPort, down.err, serveLine(req, hostPort))
		}
		return fail("refusing: %v", err)
	}
	self := episodeSelfBuild()
	if isService && !daemon.SameBuild(self, health.Build) {
		installed := serviceFileHash(homeService.Binary)
		path, _ := os.Executable()
		if self.ExecutableSHA256 != installed {
			return fail("refusing: this ailang-worldd (%s, sha %s) is not the installed one (%s)\n  why: episode start requires the daemon's own build, and the World service runs %s\n  next: run %s episode start …, or install this one: %s service upgrade", path, pointerSHA7(self.ExecutableSHA256), pointerSHA7(installed), homeService.Binary, homeService.Binary, path)
		}
		return fail("refusing: the World service is running build %s; the installed binary is %s (restart pending)\n  why: the installed file was replaced without a restart\n  next: ailang-worldd service stop, then ailang-worldd service start", pointerSHA7(health.Build.ExecutableSHA256), pointerSHA7(installed))
	}
	if err := checkDaemon(health, req, hostPort, self); err != nil {
		return fail("refusing: %v", err)
	}
	effectLock, err := terminalEpisodeLock(req.credPath, episode, nil)
	if err != nil {
		return fail("refusing: %v", err)
	}
	defer effectLock.Close()
	if *request {
		return createMintRequest(req, health.Build, hostPort, *agent, *model, taskPath, mcpFile, stdout, stderr, env)
	}
	if mcpFile != "" {
		req.afterToken = func(token string) error { return writeMCPConfig(mcpFile, hostPort, token) }
	}

	// 2.-3. session new's path, unchanged.
	if code := provisionEpisode(req, effectLock, stdout, stderr, env); code != exitOK {
		return code
	}

	// 4. The launch line; the token itself is never printed.
	printLaunch(stdout, launchInfo{episode: episode, agent: *agent, model: *model, addr: hostPort, worktree: req.dir,
		branch: *branch, reused: req.reuse, sessionFile: sessionFile, mcpFile: mcpFile, task: taskPath, grants: grants})
	return exitOK
}

// episodeStartGrants is session new's grant set when --preset or --grant is
// given; otherwise the se-tools preset without Workspace.Exec, plus
// Workspace.Exec when the session is bound to a profile.
func episodeStartGrants(preset string, specs []string, budget int64, withExec bool) ([]broker.Capability, error) {
	if preset != "" || len(specs) > 0 {
		return sessionNewGrants(preset, specs, budget)
	}
	var grants []broker.Capability
	for _, g := range sePresetGrants {
		if g.Effect == broker.EffectWorkspaceExec && !withExec {
			continue
		}
		g.Budget = budget
		grants = append(grants, g)
	}
	return grants, nil
}

// loopbackAddr accepts host:port or http://host:port[/] on a loopback host.
func loopbackAddr(addr string) (string, error) {
	a := strings.TrimSuffix(strings.TrimPrefix(addr, "http://"), "/")
	host, port, err := net.SplitHostPort(a)
	if err != nil {
		return "", fmt.Errorf("%q is not host:port: %v", addr, err)
	}
	if host != "127.0.0.1" && host != "::1" && host != "localhost" {
		return "", fmt.Errorf("%q is not a loopback address (the daemon serves loopback only)", addr)
	}
	return net.JoinHostPort(host, port), nil
}

// daemonUnreachableError is a /v1/health request that reached no daemon.
type daemonUnreachableError struct {
	addr string
	err  error
}

func (e *daemonUnreachableError) Error() string {
	return fmt.Sprintf("no daemon on %s: %v", e.addr, e.err)
}

// getDaemonHealth is GET http://<addr>/v1/health, bounded and unredirected.
// 25s covers transient local host load spikes (e.g. concurrent go test / tsc
// runs on the Studio) without failing scheduled episode starts or service checks.
func getDaemonHealth(addr string) (daemon.HealthResponse, error) {
	client := &http.Client{Timeout: 25 * time.Second,
		CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	resp, err := client.Get("http://" + addr + "/v1/health")
	if err != nil {
		return daemon.HealthResponse{}, &daemonUnreachableError{addr: addr, err: err}
	}
	defer func() { _ = resp.Body.Close() }()
	body, err := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	if err != nil {
		return daemon.HealthResponse{}, fmt.Errorf("the daemon on %s: read /v1/health: %v", addr, err)
	}
	if resp.StatusCode != http.StatusOK {
		return daemon.HealthResponse{}, fmt.Errorf("the daemon on %s answered /v1/health with %s", addr, resp.Status)
	}
	var h daemon.HealthResponse
	if err := json.Unmarshal(body, &h); err != nil {
		return daemon.HealthResponse{}, fmt.Errorf("the daemon on %s: /v1/health is not a World health body: %v", addr, err)
	}
	return h, nil
}

// pinnedToolRef is the tool binary this build pins for this platform, in
// the archive's "sha256:<hex>" form: what a matching daemon serves.
func pinnedToolRef() (string, string, error) {
	rel := pins.ReleaseFor(pins.RoleTool)
	a, ok := rel.Assets[setupPlatform]
	if !ok {
		return "", rel.Release, fmt.Errorf("this build pins no tool binary for %s", setupPlatform)
	}
	return "sha256:" + a.BinarySHA256, rel.Release, nil
}

// checkDaemon is AC3: the serving daemon must be this build, serve this
// build's tool pin, read this mint's credentials store and, for a bound
// session, have loaded the profile's current bytes.
func checkDaemon(h daemon.HealthResponse, r *mintRequest, addr string, self daemon.BuildIdentity) error {
	if !daemon.SameBuild(self, h.Build) {
		why := ""
		switch {
		case !h.Build.Known() && h.CredentialsDB == "":
			why = " (it reports no build identity: a build from before row 189)"
		case !self.Known() || !h.Build.Known() || self.VCSModified || h.Build.VCSModified:
			why = " (the executables' sha256 differ, and there is no clean vcs revision on both sides to compare: " +
				"a go run, a dirty tree or a build in a git worktree carries none, so only the same binary file matches)"
		}
		return fmt.Errorf("the daemon on %s is build %s; this ailang-worldd is build %s%s. Rebuild it from this checkout "+
			"(go build -o <bin> ./cmd/ailang-worldd), stop the daemon and start serve again with that binary, then run this again "+
			"(the episodes it serves pause while it restarts)", addr, h.Build, self, why)
	}
	if !r.ephemeralContainer {
		want, release, err := pinnedToolRef()
		if err != nil {
			return err
		}
		if h.ToolRef != want {
			got := h.ToolRef
			if got == "" {
				got = "none"
			}
			return fmt.Errorf("the daemon on %s serves the tool binary %s; this build pins AILANG %s (%s). "+
				"Rebuild the daemon or restart serve with --tool-ailang-bin naming the pinned binary (ailang-worldd setup installs it)",
				addr, got, release, want)
		}
	}
	if same, _ := store.SameDatabase(h.CredentialsDB, r.credPath); h.CredentialsDB == "" || !same {
		return fmt.Errorf("the daemon on %s reads session credentials from %q, but this mint would write %s, which it never reads; "+
			"pass the daemon's --db/--credentials-db", addr, h.CredentialsDB, r.credPath)
	}
	if r.prof == nil {
		return nil
	}
	for _, x := range h.ExecProfilesExcluded {
		if x.Project == r.prof.Project {
			return fmt.Errorf("the daemon on %s left exec profile %s out at startup: %s; fix %s and restart serve once",
				addr, x.Project, x.Reason, x.File)
		}
	}
	for _, p := range h.ExecProfiles {
		if p.Project != r.prof.Project {
			continue
		}
		if p.Digest != r.prof.Digest {
			return fmt.Errorf("exec profile %s changed since the daemon on %s loaded it (daemon %s, %s now %s): "+
				"restart serve so it loads the bytes you are about to confirm", p.Project, addr, p.Digest, r.profFile, r.prof.Digest)
		}
		return nil
	}
	return fmt.Errorf("the daemon on %s has not loaded exec profile %s (loaded: %s); serve loads its --exec-profiles-dir at startup: "+
		"put %s there and restart serve once", addr, r.prof.Project, loadedProjects(h.ExecProfiles), r.profFile)
}

func loadedProjects(ps []daemon.HealthExecProfile) string {
	if len(ps) == 0 {
		return "none"
	}
	names := make([]string, 0, len(ps))
	for _, p := range ps {
		names = append(names, p.Project)
	}
	return strings.Join(names, ", ")
}

// serveLine is the serve command a matching daemon runs with, for the
// refusal when none serves: the paths this mint uses and setup's pin paths.
func serveLine(r *mintRequest, addr string) string {
	def := defaultWorldPaths()
	roles := pinRoles(def.interpDir, def.toolsDir)
	self := "ailang-worldd"
	if exe, err := os.Executable(); err == nil {
		self = exe
	}
	root := filepath.Dir(r.dir)
	parts := []string{shellQuote(self), "serve", "--db", shellQuote(r.db), "--credentials-db", shellQuote(r.credPath),
		"--bind", addr, "--ailang-bin", shellQuote(roles[0].dest), "--workspace-root", shellQuote(root),
		"--tool-ailang-bin", shellQuote(roles[1].dest)}
	if r.prof != nil {
		parts = append(parts, "--exec-sandbox", "<node_modules holding "+broker.ExecSandboxPackage+"@"+broker.ExecSandboxRelease+">",
			"--exec-profiles-dir", shellQuote(filepath.Dir(r.profFile)))
	}
	return strings.Join(parts, " ")
}

// writeMCPConfig writes the claude MCP config once, mode 0600: arms.py's
// claude_mcp_config, the one place besides the session file the token lives.
func mcpConfigBytes(addr, token string) ([]byte, error) {
	body, err := json.Marshal(map[string]any{"mcpServers": map[string]any{worldMCPServer: map[string]any{
		"type": "http", "url": "http://" + addr + "/mcp/",
		"headers": map[string]string{"Authorization": "Bearer " + token}}}})
	return append(body, '\n'), err
}

func writeMCPConfig(path, addr, token string) error {
	body, err := mcpConfigBytes(addr, token)
	if err != nil {
		return err
	}
	f, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o600)
	if err != nil {
		return fmt.Errorf("write the MCP config %s: %w", path, errors.Unwrap(err))
	}
	if _, err := f.Write(body); err != nil {
		_ = f.Close()
		_ = os.Remove(path)
		return fmt.Errorf("write the MCP config %s: %w", path, err)
	}
	return f.Close()
}

type launchInfo struct {
	episode, agent, model, addr string
	worktree, branch            string
	reused                      bool
	sessionFile, mcpFile, task  string
	grants                      []broker.Capability
}

// allowedTools are the mcp__world__<tool> names the daemon will serve a session
// holding grants: broker.Allows on each tool's access requirement (effect name, scope,
// budget), as host/transitionreg Request.Allowed decides (see worldToolAccess). Expiry is
// not this function's question: the grants come from the preset or the start record and
// carry no expiry, and launch refuses a dead session separately (F9). So each grant is
// judged live here.
func allowedTools(grants []broker.Capability) []string {
	live := make([]broker.Capability, len(grants))
	for i, g := range grants {
		g.ExpiresAt = math.MaxInt64
		live[i] = g
	}
	snap := broker.NewCapabilitySnapshot(live, 0)
	var out []string
	for _, t := range worldToolAccess {
		if broker.Allows(snap, t.access).Allowed {
			out = append(out, "mcp__"+worldMCPServer+"__"+t.tool)
		}
	}
	if broker.Allows(snap, broker.Requirement{Effect: broker.EffectWorkspaceRead, Scope: "worktree"}).Allowed {
		out = append(out,
			"mcp__"+worldMCPServer+"__workspace-read-image",
			"mcp__"+worldMCPServer+"__workspace-checkpoint-diff",
			"mcp__"+worldMCPServer+"__workspace-git",
			"mcp__"+worldMCPServer+"__episode-summary",
		)
	}
	if broker.Allows(snap, broker.Requirement{Effect: broker.EffectWorkspaceWrite, Scope: "worktree"}).Allowed {
		out = append(out,
			"mcp__"+worldMCPServer+"__workspace-checkpoint",
			"mcp__"+worldMCPServer+"__workspace-restore",
		)
	}
	for _, g := range live {
		if g.Effect == broker.EffectWorkspaceRead && daemon.AppRunScopeValid(g.Scope) &&
			broker.Allows(snap, broker.Requirement{Effect: broker.EffectWorkspaceRead, Scope: g.Scope}).Allowed {
			out = append(out,
				"mcp__"+worldMCPServer+"__app-run-list",
				"mcp__"+worldMCPServer+"__app-run-read",
			)
			break
		}
	}
	return out
}

func printLaunch(w io.Writer, l launchInfo) {
	where := l.worktree + " on branch " + l.branch
	if l.reused {
		where = l.worktree + " (existing worktree)"
	}
	fmt.Fprintf(w, "\nepisode %s is ready: worktree %s; session file %s (0600)\n", l.episode, where, l.sessionFile)
	fmt.Fprintln(w, "launch the agent from an empty directory, never the worktree: it reaches the worktree only through World's tools.")
	var argv []string
	switch l.agent {
	case "agy":
		argv = []string{"WORLD_SESSION=\"$(cat " + shellQuote(l.sessionFile) + ")\"",
			shellQuote(filepath.Join(defaultHostsDir(), "bin", "agy-world"))}
		if l.model != "" {
			argv = append(argv, "--model", shellQuote(l.model))
		}
	case "oma":
		argv = []string{"WORLD_SESSION=\"$(cat " + shellQuote(l.sessionFile) + ")\"",
			shellQuote(filepath.Join(defaultHostsDir(), "bin", "oma-world"))}
		if l.model != "" {
			argv = append(argv, "-m", shellQuote(l.model))
		}
	case "motoko":
		argv = []string{"WORLD_SESSION=\"$(cat " + shellQuote(l.sessionFile) + ")\"",
			"WORKDIR=" + shellQuote(l.worktree)}
		if l.model != "" {
			argv = append(argv, "MODEL="+shellQuote(l.model))
		}
		argv = append(argv, "motoko", "--headless")
	case "codex":
		url := "http://" + l.addr + "/mcp/"
		argv = []string{"WORLD_SESSION=\"$(cat " + shellQuote(l.sessionFile) + ")\"", "codex", "exec", "--ignore-user-config",
			"--skip-git-repo-check", "-s", "read-only", "--disable", "shell_tool", "--disable", "unified_exec",
			"-c", "web_search=disabled",
			"-c", "mcp_servers." + worldMCPServer + ".url=" + url,
			"-c", "mcp_servers." + worldMCPServer + ".bearer_token_env_var=WORLD_SESSION",
			"-c", "mcp_servers." + worldMCPServer + ".required=true",
			"-c", "mcp_servers." + worldMCPServer + ".default_tools_approval_mode=approve"}
		if l.model != "" {
			argv = append(argv, "-m", shellQuote(l.model))
		}
	default:
		argv = []string{"claude", "--tools", "''", "--strict-mcp-config", "--mcp-config", shellQuote(l.mcpFile),
			"--allowedTools", shellQuote(strings.Join(allowedTools(l.grants), ","))}
		if l.model != "" {
			argv = append(argv, "--model", shellQuote(l.model))
		}
	}
	fmt.Fprintf(w, "  %s\n", strings.Join(argv, " "))
	if l.task != "" {
		fmt.Fprintf(w, "task: %s\n", l.task)
	}
	if l.mcpFile != "" {
		fmt.Fprintf(w, "after the run, delete %s (it holds the token); session revoke --episode %s ends the session.\n", l.mcpFile, l.episode)
	}
	fmt.Fprintf(w, "watch it: ailang-worldd --addr http://%s provenance --episode %s\n", l.addr, l.episode)
}

var shellSafe = regexp.MustCompile(`^[A-Za-z0-9_./,:=@%+-]+$`)

// shellQuote quotes s for a POSIX shell when it needs quoting.
func shellQuote(s string) string {
	if shellSafe.MatchString(s) {
		return s
	}
	return "'" + strings.ReplaceAll(s, "'", `'\''`) + "'"
}
