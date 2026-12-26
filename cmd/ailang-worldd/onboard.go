package main

// `onboard` does every unattended part of a first install in one command
// (setup's pins and directories, hosts init) and then prints only the attended
// steps this machine still needs. It inspects the store, the service, the
// runner and the approvers read-only, and it never runs a human act: every
// publish, install and enrolment stays behind its own confirmation.

import (
	"bytes"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/sunholo-data/ailang-world/apps"
	"github.com/sunholo-data/ailang-world/host/pinfetch"
	"github.com/sunholo-data/ailang-world/host/store"
)

const onboardHelp = `usage: ailang-worldd onboard [--dry-run] [--json] [--db <path>] [--workspace-root <dir>]
           [--interpreter-dir <dir>] [--tools-dir <dir>] [--from-dir <dir>] [--replace]

Prepares this machine for AILANG World, then lists the steps only you can do.
It runs setup (both pinned AILANG binaries, verified; the store directory; the
workspace root) and hosts init (the claude-world, codex-world and pi-world
launchers; changed files are kept, never overwritten). Then it looks, read-only,
at the store, the World service, the operator runner and the enrolled approvers,
and prints the remaining steps in order. Finished steps are left out, so run it
again at any time. It publishes, installs and enrols nothing itself.

  --dry-run                report what would be prepared; no write, no network
  --json                   print one JSON object (world/onboard/v1)
  --db <path>              world store (default: the installed service's store,
                           or ~/.ailang/world/world.db)
  --workspace-root <dir>   default: the installed service's, or ~/.ailang/world-ws
  --interpreter-dir, --tools-dir, --from-dir, --replace   as for setup

Exit: 0 prepared (steps may remain); 1 usage or a refusal; 2 a directory could
not be made; 3 a digest mismatch (nothing installed).
`

// onboardStoreBudget bounds each read-only inspection.
const onboardStoreBudget = 3 * time.Second

const onboardManifest = "packages/se-tools/transitions.json"

// onboardEnv is what onboard reads from its process, as a test seam.
type onboardEnv struct {
	exe, cwd, path string
}

func realOnboardEnv() onboardEnv {
	exe, _ := os.Executable()
	cwd, _ := os.Getwd()
	return onboardEnv{exe: exe, cwd: cwd, path: os.Getenv("PATH")}
}

type onboardItem struct {
	Name   string `json:"name"`
	Status string `json:"status"` // ok, would-prepare, kept, missing or refused
	Detail string `json:"detail"`
}

type onboardStep struct {
	ID       string   `json:"id"`
	Title    string   `json:"title"`
	Commands []string `json:"commands"`
	Notes    []string `json:"notes"`
}

type onboardReport struct {
	Schema   string        `json:"schema"`
	OK       bool          `json:"ok"`
	DryRun   bool          `json:"dry_run"`
	Store    string        `json:"store"`
	Prepared []onboardItem `json:"prepared"`
	Warnings []string      `json:"warnings"`
	Shell    []onboardStep `json:"shell"` // unattended shell lines to run before Steps
	Steps    []onboardStep `json:"steps"` // the attended steps still needed, in order
	Error    string        `json:"error,omitempty"`

	text io.Writer // nil with --json
}

func (r *onboardReport) item(name, status, format string, a ...any) {
	it := onboardItem{name, status, fmt.Sprintf(format, a...)}
	r.Prepared = append(r.Prepared, it)
	if r.text != nil {
		mark := markWarn
		switch status {
		case "ok":
			mark = markOK
		case "refused":
			mark = markFail
		}
		fmt.Fprintf(r.text, "%s %-15s %s\n", mark, it.Name, it.Detail)
	}
}

func (r *onboardReport) warn(format string, a ...any) {
	r.Warnings = append(r.Warnings, fmt.Sprintf(format, a...))
}

func (r *onboardReport) step(id, title string, commands []string, notes ...string) {
	r.Steps = append(r.Steps, onboardStep{id, title, append([]string{}, commands...), append([]string{}, notes...)})
}

func runOnboard(args []string, stdout, stderr io.Writer, env onboardEnv) int {
	def := defaultWorldPaths()
	record, installed := homeServiceRecord()
	dbDefault, rootDefault := def.db, def.workspaceRoot
	if installed {
		dbDefault, rootDefault = record.Store, record.Workspace
	}
	fs := flag.NewFlagSet("ailang-worldd onboard", flag.ContinueOnError)
	fs.SetOutput(stderr)
	fs.Usage = func() {}
	dryRun := fs.Bool("dry-run", false, "report only; write nothing")
	asJSON := fs.Bool("json", false, "print one JSON object")
	db := fs.String("db", dbDefault, "world store path")
	root := fs.String("workspace-root", rootDefault, "workspace root")
	interpDir := fs.String("interpreter-dir", def.interpDir, "interpreter pin directory")
	toolsDir := fs.String("tools-dir", def.toolsDir, "tool pin parent directory")
	fromDir := fs.String("from-dir", "", "install the pins offline from this directory")
	replace := fs.Bool("replace", false, "replace a mismatching existing pinned binary")
	if code, done := parseVerbFlags(fs, args, onboardHelp, stdout, stderr); done {
		return code
	}
	if fs.NArg() > 0 {
		fmt.Fprintf(stderr, "ailang-worldd onboard: unexpected argument %q\n", fs.Arg(0))
		return exitUsage
	}
	// The printed commands are run from other directories, so every path is absolute.
	for _, p := range []*string{db, root, interpDir, toolsDir} {
		abs, err := filepath.Abs(*p)
		if err != nil {
			fmt.Fprintf(stderr, "ailang-worldd onboard: %s: %v\n", *p, err)
			return exitUsage
		}
		*p = abs
	}

	r := &onboardReport{Schema: "world/onboard/v1", OK: true, DryRun: *dryRun, Store: *db,
		Prepared: []onboardItem{}, Warnings: []string{}, Shell: []onboardStep{}, Steps: []onboardStep{}}
	if !*asJSON {
		r.text = stdout
		if *dryRun {
			fmt.Fprintln(stdout, "AILANG World onboarding (dry run: nothing is written)")
		} else {
			fmt.Fprintln(stdout, "AILANG World onboarding")
		}
	}

	code := r.pins(*dryRun, *replace, *fromDir, *db, *root, *interpDir, *toolsDir, stderr)
	if code == exitOK {
		code = r.hosts(*dryRun)
	}
	if code == exitOK {
		code = r.connectors(*dryRun)
	}
	r.OK = code == exitOK
	if r.Error == "" {
		p := onboardPlan{env: env, def: def, db: *db, root: *root, interpDir: *interpDir, toolsDir: *toolsDir,
			record: record, installed: installed, darwin: strings.HasPrefix(setupPlatform, "darwin/")}
		p.build(r)
	}
	if *asJSON {
		enc := json.NewEncoder(stdout)
		enc.SetEscapeHTML(false) // the commands hold && and must read as typed
		enc.SetIndent("", "  ")
		_ = enc.Encode(r)
		return code
	}
	if r.Error == "" {
		r.print(stdout)
	}
	return code
}

// pins is setup, or with dryRun a hash of what is already there. A failure sets
// r.Error: without verified pins the remaining steps would only fail.
func (r *onboardReport) pins(dryRun, replace bool, fromDir, db, root, interpDir, toolsDir string, stderr io.Writer) int {
	fail := func(code int, msg string) int {
		r.Error = strings.TrimSpace(msg)
		return code
	}
	roles := pinRoles(interpDir, toolsDir)
	before := make([]string, len(roles)) // "present", "missing" or "differs"
	for i, role := range roles {
		pin, err := lookupPin(role.release, setupPlatform)
		if err != nil {
			fmt.Fprintf(stderr, "ailang-worldd onboard: %v\n", err)
			return fail(exitUsage, err.Error())
		}
		sum, err := pinfetch.HashFile(role.dest)
		switch {
		case err == nil && sum == pin.BinarySHA256:
			before[i] = "present"
		case errors.Is(err, os.ErrNotExist):
			before[i] = "missing"
		default:
			before[i] = "differs"
		}
	}
	storeDir := filepath.Dir(db)
	if within(root, storeDir) {
		msg := fmt.Sprintf("refusing: the workspace root %s contains the store directory %s; an agent's worktree must never reach the store", root, storeDir)
		fmt.Fprintf(stderr, "ailang-worldd onboard: %s\n", msg)
		return fail(exitUsage, msg)
	}
	dirs := []struct{ name, path string }{{"store directory", storeDir}, {"workspace root", root}}

	if dryRun {
		code := exitOK
		for i, role := range roles {
			switch {
			case before[i] == "present":
				r.item(role.name, "ok", "AILANG %s present %s", role.release, role.dest)
			case before[i] == "missing":
				r.item(role.name, "would-prepare", "AILANG %s would be installed at %s", role.release, role.dest)
			case replace:
				r.item(role.name, "would-prepare", "%s would be replaced by AILANG %s (the old file is kept)", role.dest, role.release)
			default:
				r.item(role.name, "refused", "%s is not AILANG %s; onboard --replace replaces it and keeps the old file", role.dest, role.release)
				code = exitUsage
			}
		}
		for _, d := range dirs {
			if info, err := os.Stat(d.path); err == nil && info.IsDir() {
				r.item(d.name, "ok", "%s", d.path)
			} else {
				r.item(d.name, "would-prepare", "%s would be created", d.path)
			}
		}
		return code
	}

	args := []string{"--db", db, "--workspace-root", root, "--interpreter-dir", interpDir, "--tools-dir", toolsDir}
	if fromDir != "" {
		args = append(args, "--from-dir", fromDir)
	}
	if replace {
		args = append(args, "--replace")
	}
	out := io.Discard
	if r.text != nil {
		out = r.text // setup reports each pin as it lands: a download takes a while
	}
	var errText bytes.Buffer
	if code := runSetup(args, out, io.MultiWriter(stderr, &errText), true); code != exitOK {
		return fail(code, errText.String())
	}
	text := r.text
	r.text = nil // setup has printed these
	for i, role := range roles {
		done := map[string]string{"present": "present", "missing": "installed", "differs": "replaced"}[before[i]]
		r.item(role.name, "ok", "AILANG %s %s %s", role.release, done, role.dest)
	}
	for _, d := range dirs {
		r.item(d.name, "ok", "%s", d.path)
	}
	r.text = text
	return exitOK
}

// hosts is `hosts init` without --replace. A launcher that differs is kept: the
// checklist still follows, with the command that refreshes it.
func (r *onboardReport) hosts(dryRun bool) int {
	const refresh = "ailang-worldd hosts init --replace"
	dir := defaultHostsDir()
	kept := func() {
		r.item("agent launchers", "kept", "%s has files that differ from this build's; nothing there was changed", dir)
		r.warn("the agent launchers in %s differ from the ones this build writes (normal once after service install or an upgrade); refresh them with: %s", dir, refresh)
	}
	if dryRun {
		missing, changed := 0, 0
		files := hostFiles(dir, defaultServiceAddr())
		for name, want := range files {
			got, err := os.ReadFile(filepath.Join(dir, name))
			switch {
			case errors.Is(err, os.ErrNotExist):
				missing++
			case err != nil || !bytes.Equal(got, want):
				changed++
			}
		}
		switch {
		case changed > 0:
			kept()
		case missing > 0:
			r.item("agent launchers", "would-prepare", "%d of %d files would be written in %s", missing, len(files), dir)
		default:
			r.item("agent launchers", "ok", "%s", dir)
		}
		return exitOK
	}
	var out, errw bytes.Buffer
	code := runHosts([]string{"init"}, &out, &errw)
	for _, line := range strings.Split(out.String(), "\n") {
		if note, ok := strings.CutPrefix(line, "! "); ok {
			r.warn("%s", note)
		}
	}
	switch why := strings.TrimSpace(errw.String()); {
	case code == exitOK:
		r.item("agent launchers", "ok", "claude-world, codex-world, pi-world in %s", filepath.Join(dir, "bin"))
	case strings.Contains(why, "differs; use --replace"):
		kept()
		return exitOK
	default:
		r.item("agent launchers", "refused", "%s", why)
	}
	return code
}

// connectors installs built-in read/convert connector manifests (docparse) into
// ~/.ailang-world/connectors without overwriting operator edits.
func (r *onboardReport) connectors(dryRun bool) int {
	want, ok := apps.BuiltinConnectorManifest("docparse")
	if !ok {
		return exitOK
	}
	dir := defaultConnectorsDir()
	dest := filepath.Join(dir, "docparse.connector.json")
	got, err := os.ReadFile(dest)
	switch {
	case err == nil && bytes.Equal(got, want):
		r.item("docparse MCP", "ok", "%s", dest)
		return exitOK
	case err == nil:
		r.item("docparse MCP", "kept", "%s differs from this build's; kept as edited", dest)
		return exitOK
	case !errors.Is(err, os.ErrNotExist):
		r.item("docparse MCP", "refused", "%v", err)
		return exitFatal
	}
	if dryRun {
		r.item("docparse MCP", "would-prepare", "would write %s (connector__docparse__parse/formats/convert)", dest)
		return exitOK
	}
	if err := os.MkdirAll(dir, 0o700); err != nil {
		r.item("docparse MCP", "refused", "mkdir %s: %v", dir, err)
		return exitFatal
	}
	if err := os.WriteFile(dest, want, 0o600); err != nil {
		r.item("docparse MCP", "refused", "write %s: %v", dest, err)
		return exitFatal
	}
	r.item("docparse MCP", "ok", "%s (connector__docparse__parse/formats/convert)", dest)
	return exitOK
}

// onboardPlan turns the read-only inspection into the checklist.
type onboardPlan struct {
	env                           onboardEnv
	def                           worldPaths
	db, root, interpDir, toolsDir string
	record                        serviceRecord
	installed, darwin             bool
}

func (p onboardPlan) build(r *onboardReport) {
	home, _ := os.UserHomeDir()
	paths := homeServicePaths(home)
	binDir := filepath.Dir(paths.Binary)
	roles := pinRoles(p.interpDir, p.toolsDir)
	exe := p.env.exe
	if real, err := filepath.EvalSymlinks(exe); err == nil {
		exe = real
	}

	registry, head, held, err := onboardStore(p.db)
	publish := err == nil && (!registry || !head)
	if err != nil {
		r.warn("cannot read the store %s: %v; its publish steps are not listed. Check it with: ailang-worldd doctor", p.db, err)
	}
	ours := p.installed && sameStorePath(p.record.Store, p.db)
	if p.installed && !ours {
		r.warn("the installed World service uses another store, %s; the publish steps below are for %s", p.record.Store, p.db)
	}

	p.shell(r, exe, binDir, publish)

	// Before the service exists, `ailang-worldd` may not be on PATH, or may be another build.
	worldd, invoked := shellQuote(p.env.exe), p.env.exe
	if found := onboardLookPath(p.env.path, "ailang-worldd"); found != "" && sameStorePath(found, p.env.exe) {
		worldd, invoked = "ailang-worldd", found
	}
	after := worldd // what the steps after the service call: its installed binary
	if p.darwin {
		after = "ailang-worldd"
	}

	// 1, 2: publish. world-publish needs the writer lock the daemon holds.
	stop, lockNote := []string{}, []string{}
	if held && ours {
		stop = append(stop, after+" service stop")
	} else if held {
		lockNote = append(lockNote, "another process holds this store's writer lock; stop that daemon first")
	}
	if err == nil && !registry {
		command := fmt.Sprintf("world-publish transitions --store %s --manifest %s --ailang-bin %s",
			shellQuote(p.db), onboardManifest, shellQuote(roles[0].dest))
		notes := append([]string{}, lockNote...)
		switch dir := onboardPackages(p.env.cwd, exe); {
		case dir == "":
			notes = append(notes, "run it from the root of an ailang-world checkout or unpacked release: the manifest names its sources relative to there")
		case !sameStorePath(dir, p.env.cwd):
			command = "(cd " + shellQuote(dir) + " && " + command + ")"
		}
		r.step("transitions", "Publish the World tools to your store (you type a confirmation)", append(stop, command), notes...)
		stop, lockNote = []string{}, []string{}
	}
	if err == nil && !head {
		command := fmt.Sprintf("world-publish genesis --store %s --ailang-bin %s", shellQuote(p.db), shellQuote(roles[0].dest))
		r.step("genesis", "Commit the genesis world (you type a confirmation)", append(stop, command), lockNote...)
	}

	// 3: the daemon.
	switch {
	case p.darwin && !p.installed:
		command := worldd + " service install"
		for _, f := range [][3]string{{"--db", p.db, p.def.db}, {"--workspace-root", p.root, p.def.workspaceRoot},
			{"--interpreter-dir", p.interpDir, p.def.interpDir}, {"--tools-dir", p.toolsDir, p.def.toolsDir}} {
			if f[1] != f[2] {
				command += " " + f[0] + " " + shellQuote(f[1])
			}
		}
		// service install copies a regular file only; a Homebrew command is a symlink.
		if info, err := os.Lstat(invoked); err == nil && info.Mode()&os.ModeSymlink != 0 {
			command += " --binary " + shellQuote(exe)
		}
		notes := []string{"this copies the daemon to " + paths.Binary}
		if held {
			notes = append(notes, "stop the daemon that is using this store first; install refuses while it runs")
		}
		commands := []string{command}
		if !sameStorePath(exe, paths.Binary) {
			commands = append(commands, "ailang-worldd hosts init --replace")
			notes = append(notes, "hosts init --replace then points the agent launchers at the installed daemon")
		}
		r.step("service", "Install and start the World service (you type y)", commands, notes...)
	case p.darwin && ours && (!held || publish):
		r.step("service", "Start the World service", []string{"ailang-worldd service start"})
	case !p.darwin && (!held || publish):
		r.step("service", "Start the daemon and leave it running; use another terminal for the rest", []string{
			fmt.Sprintf("%s serve --db %s --ailang-bin %s --workspace-root %s --tool-ailang-bin %s", worldd,
				shellQuote(p.db), shellQuote(roles[0].dest), shellQuote(p.root), shellQuote(roles[1].dest))},
			"the background service is macOS-only")
	}

	// 4: the operator runner, a launchd job like the service.
	if p.darwin {
		p.runner(r, home, binDir)
	}

	// 5: approvers.
	bind := defaultServiceBind()
	origin := "http://localhost" + bind[strings.LastIndex(bind, ":"):]
	creds := filepath.Join(filepath.Dir(p.db), "credentials.db")
	flags := ""
	if p.db != p.def.db {
		flags = " --db " + shellQuote(p.db)
	}
	if ours && !sameStorePath(p.record.Credentials, creds) {
		creds = p.record.Credentials
		flags += " --credentials-db " + shellQuote(creds)
	}
	if active, used, err := onboardApprovers(creds); err != nil {
		r.warn("cannot read the approvers in %s: %v; check them with: ailang-worldd approver list%s", creds, err, flags)
	} else if active == 0 {
		name := "laptop"
		for i := 2; used[name]; i++ { // a revoked name is never reusable
			name = fmt.Sprintf("laptop-%d", i)
		}
		r.step("approver", "Enrol a passkey, so you can approve requests in the browser",
			[]string{fmt.Sprintf("%s approver enroll --name %s --format webauthn --origin %s%s", after, name, origin, flags)},
			"World must be running: open the printed link, create the passkey, then type the code it shows")
	}

	// 6: the page itself, always: its settings live with the browser user.
	where := "Open " + origin + "/surface#setup"
	if app := filepath.Join(home, "Applications", "World.app"); p.darwin && onboardIsDir(app) {
		where += " (or " + app + ")"
	}
	r.step("surface", where+" to pick your default start screen (Apps recommended) and add your repos", nil)
}

// shell lists the lines that make the later commands runnable by name.
func (p onboardPlan) shell(r *onboardReport, exe, binDir string, publish bool) {
	const name = "world-publish"
	dest, beside := filepath.Join(binDir, name), filepath.Join(filepath.Dir(exe), name)
	add := func(id, title, command string, notes ...string) {
		r.Shell = append(r.Shell, onboardStep{id, title, []string{command}, append([]string{}, notes...)})
	}
	found := onboardLookPath(p.env.path, name)
	switch {
	case onboardIsExecutable(dest):
		r.item(name, "ok", "%s", dest)
	case onboardIsExecutable(beside):
		r.item(name, "ok", "%s (beside this binary, not in %s)", beside, binDir)
		add(name, "Install world-publish alongside ailang-worldd",
			fmt.Sprintf("mkdir -p %s && install -m 0755 %s %s", shellQuote(binDir), shellQuote(beside), shellQuote(dest)))
	case found != "":
		r.item(name, "ok", "%s", found)
	default:
		r.item(name, "missing", "not beside this binary, in %s or on PATH", binDir)
		if publish {
			add(name, "Build world-publish",
				fmt.Sprintf("mkdir -p %s && go build -o %s ./cmd/world-publish", shellQuote(binDir), shellQuote(dest)),
				"run it from the root of an ailang-world checkout; a release archive ships it prebuilt")
		}
	}
	for _, dir := range filepath.SplitList(p.env.path) {
		if dir != "" && sameStorePath(dir, binDir) {
			r.item("PATH", "ok", "%s is on PATH", binDir)
			return
		}
	}
	r.item("PATH", "missing", "%s is not on PATH", binDir)
	add("path", "Put World's commands on PATH", `export PATH="$HOME/.ailang-world/bin:$PATH"`,
		"run it here, and add the same line to ~/.zshrc (or your shell's rc file)")
}

func (p onboardPlan) runner(r *onboardReport, home, binDir string) {
	rp := serviceEnv{paths: homeServicePaths(home)}.runnerPaths()
	_, recordErr := os.Lstat(rp.Record)
	_, plistErr := os.Lstat(rp.Plist)
	if recordErr == nil && plistErr == nil {
		return
	}
	const initVerb = "ailang-worldd service runner init"
	command, notes := "ailang-worldd service runner install --config ~/.ailang-world/runner.json", []string{}
	if _, err := os.Lstat(filepath.Join(filepath.Dir(rp.Record), "runner.json")); err == nil {
		notes = append(notes, "~/.ailang-world/runner.json already exists; review it, or rewrite it with "+initVerb+" --replace")
	} else {
		command = initVerb + " && " + command
		launchable := 0
		for _, name := range presetNames(filepath.Join(filepath.Dir(rp.Record), "presets")) {
			if name != "se-tools" { // a grant set, not a launch preset
				launchable++
			}
		}
		if launchable == 0 {
			notes = append(notes, "it needs a launch preset first: ailang-worldd preset init <name> --repo <your repo> --base <branch>")
		}
		if onboardLookPath(p.env.path, "gh") == "" && !onboardIsExecutable(filepath.Join(binDir, "gh")) {
			notes = append(notes, "it needs the GitHub CLI: brew install gh && gh auth login")
		}
	}
	r.step("runner", "Install and start the operator runner (you type y)",
		[]string{command, "ailang-worldd service runner start"}, notes...)
}

func (r *onboardReport) print(w io.Writer) {
	for _, s := range r.Warnings {
		fmt.Fprintf(w, "%s %s\n", markWarn, s)
	}
	body := func(s onboardStep) {
		for _, c := range s.Commands {
			fmt.Fprintf(w, "       %s\n", c)
		}
		for _, n := range s.Notes {
			fmt.Fprintf(w, "     - %s\n", n)
		}
	}
	if len(r.Shell) > 0 {
		fmt.Fprintln(w, "\nfirst, in this shell:")
		for _, s := range r.Shell {
			fmt.Fprintf(w, "  *  %s\n", s.Title)
			body(s)
		}
	}
	fmt.Fprintln(w, "\nremaining steps, in order:")
	for i, s := range r.Steps {
		fmt.Fprintf(w, "  %d. %s\n", i+1, s.Title)
		body(s)
	}
	fmt.Fprintln(w, "\nRun onboard again to see what is left; ailang-worldd doctor checks the running World.")
}

// onboardStore reads whether db has a transition registry and a world head, and
// whether a daemon holds its writer lock. It creates nothing.
func onboardStore(db string) (registry, head, held bool, err error) {
	// First, because the lock probe fails when even the directory is missing.
	if _, err = os.Stat(db); errors.Is(err, os.ErrNotExist) {
		return false, false, false, nil
	}
	if held, err = store.WriterLockHeld(db); err != nil {
		return false, false, false, err
	}
	ro, err := store.OpenReadOnly(db)
	if err != nil {
		return false, false, held, err
	}
	defer func() { _ = ro.Close() }()
	ctx, cancel := budgetContext(onboardStoreBudget)
	defer cancel()
	if _, registry, err = ro.GetRegistryHead(ctx, store.TransitionRegistryV1); err != nil {
		return false, false, held, err
	}
	_, head, err = ro.SelectedHead(ctx)
	return registry, head, held, err
}

// onboardApprovers counts creds' active approvers and names every one ever enrolled.
func onboardApprovers(creds string) (active int, used map[string]bool, err error) {
	used = map[string]bool{}
	if _, err := os.Stat(creds); errors.Is(err, os.ErrNotExist) {
		return 0, used, nil
	}
	ro, err := store.OpenCredentialsReadOnly(creds)
	if err != nil {
		return 0, used, err
	}
	defer func() { _ = ro.Close() }()
	ctx, cancel := budgetContext(onboardStoreBudget)
	defer cancel()
	rows, err := ro.ListApprovers(ctx)
	for _, row := range rows {
		used[row.Name] = true
		if row.RevokedAt == 0 {
			active++
		}
	}
	return active, used, err
}

// onboardPackages finds the directory the se-tools manifest's paths are relative
// to: a checkout or an unpacked release above cwd or the binary, or the share
// directory a package manager installs. "" when there is none.
func onboardPackages(cwd, exe string) string {
	has := func(dir string) bool {
		info, err := os.Stat(filepath.Join(dir, filepath.FromSlash(onboardManifest)))
		return err == nil && info.Mode().IsRegular()
	}
	for _, start := range []string{cwd, filepath.Dir(exe)} {
		if !filepath.IsAbs(start) {
			continue
		}
		for dir := start; ; dir = filepath.Dir(dir) {
			if has(dir) {
				return dir
			}
			if dir == filepath.Dir(dir) {
				break
			}
		}
	}
	if share := filepath.Join(filepath.Dir(filepath.Dir(exe)), "share", "ailang-world"); has(share) {
		return share
	}
	return ""
}

// onboardLookPath is the first executable called name on path, "" when none.
func onboardLookPath(path, name string) string {
	for _, dir := range filepath.SplitList(path) {
		if p := filepath.Join(dir, name); filepath.IsAbs(dir) && onboardIsExecutable(p) {
			return p
		}
	}
	return ""
}

func onboardIsExecutable(path string) bool {
	info, err := os.Stat(path)
	return err == nil && info.Mode().IsRegular() && info.Mode().Perm()&0o111 != 0
}

func onboardIsDir(path string) bool {
	info, err := os.Stat(path)
	return err == nil && info.IsDir()
}
