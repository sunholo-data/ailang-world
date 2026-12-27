package main

// Row 138 M4 (design_docs/planned/w-worldd-developer-cli.md §3.6): `doctor`
// names, in one read-only pass, every snag the attended ritual used to
// rediscover by hand (P6): the API-key guard, the two TTY fences, missing or
// drifted pins, a busy port, a held writer lock, a missing head or transition
// registry, the examples corpus and the workspace layout.
//
// READ-ONLY BY CONSTRUCTION. doctor never creates a store, a lock file or a
// directory: the writer lock is probed with store.WriterLockHeld (a shared,
// non-blocking flock on the lock file opened read-only; absent lock file =
// free) and the store is read through store.OpenReadOnly, which takes no lock
// and applies no schema. MUT-DOCTOR-OPENS-STORE (store.Open in place of
// either) is killed by TestDoctorLockProbeCreatesNothing. Pins are hashed,
// never executed. The full pass also reads local trees with git --no-lazy-fetch ls-tree
// through the scrubbed, bounded host/worktree site. An optional host --version uses the driven, scrubbed
// toolprobe site; the full service check also queries the supervisor through its seam.

import (
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"io/fs"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"time"

	"github.com/sunholo-data/ailang-world/host/broker"
	"github.com/sunholo-data/ailang-world/host/connector"
	"github.com/sunholo-data/ailang-world/host/daemon"
	"github.com/sunholo-data/ailang-world/host/execcheck"
	"github.com/sunholo-data/ailang-world/host/pinfetch"
	"github.com/sunholo-data/ailang-world/host/store"
	"github.com/sunholo-data/ailang-world/host/worktree"
)

const doctorHelp = `usage: ailang-worldd [--addr <url>] doctor [--db <path>] [--workspace-root <dir>]
           [--session <file>] [--host <claude|codex|pi>] [--hosts-dir <dir>]
           [--profile <exec profile json>] [--json] [--quick] [--credentials-db <path>]
           [--interpreter-dir <dir>] [--tools-dir <dir>] [--examples-dir <dir>] [--skills-dir <dir>]
           [--connectors-dir <dir>] [--online]

Checks this machine for everything World needs, read-only, and prints one
line per check: ✓ fine, ! worth knowing (with a fix), ✗ broken (with a fix).

  api key      AILANG_REGISTRY_API_KEY is unset (doctor could not run otherwise:
               every verb refuses while it is set)
  tty          /dev/tty opens, so the attended steps (world-publish, session
               new/mint) can read the confirmation you type
  pins         both pinned binaries present and hashing to the compiled-in
               digests (never executed); stale tarballs and old binaries noted
  daemon       what answers at --addr: a worldd (its store and interpreter),
               a foreign listener, or nothing
  exec profiles  each exec profile the daemon left out at startup, with its
               reason: ✗, because that project's exec calls refuse; a probe
               recorded after its deadline gets observation-only advice
  exec check   full pass only, files on disk against local preset bases and grants.
               Warnings do not change the exit code.
  service      installed service, supervisor and build identity (full pass only)
  store        exists (never created), writer lock held or free, world head
               and transition registry present
  examples     the examples corpus examples-search reads
  workspace    the workspace root; each child a git worktree with a valid
               episode name
  connectors   every installed connector in --connectors-dir checked for empty
               or placeholder values, permissions, secret source and live
               verification status (read-only; never invokes 1Password offline)
  --online     the release .sha256 of both pins is reachable and matches, and
               every ready connector's tools/list matches declared tools & args

Defaults: --db ~/.ailang/world/world.db, --workspace-root ~/.ailang/world-ws,
the pin directories of 'setup', --examples-dir ~/.ailang/examples.
--session checks the private token file and reads credentials read-only.
--host runs the host's --version (the only exec in --quick), with a 5 s
timeout and an empty environment except PATH and HOME, and verifies launch digests.
--profile resolves commands through its path and checks startup exec tool paths.
--quick checks only daemon (and its left-out exec profiles), session and host;
healthy checks finish under 2 s.
--json prints JSON lines plus {"failed": n}.
Exit: 0 no ✗; daemon 10, session 11, host 12, exec 13, otherwise 1.
The first failing dependency class wins in daemon, session, host, exec order.
`

// doctorStoreBudget bounds doctor's read-only store reads.
const doctorStoreBudget = 3 * time.Second

// doctorProbeTimeout bounds the daemon health probe.
const doctorProbeTimeout = 2 * time.Second

// ttyObservation is what the attended fences look at: whether /dev/tty opens.
// Since 2026-10-06 that is the only terminal fact either fence decides on —
// world-publish, like session new/mint, reads the typed line from /dev/tty
// itself when stdin is something else — so stdin's identity is not observed.
type ttyObservation struct {
	cttyErr error
}

// observeTTY opens /dev/tty READ-ONLY and closes it at once. It is the only
// place doctor touches the terminal; tests replace it.
var observeTTY = func() ttyObservation {
	var o ttyObservation
	tty, err := os.OpenFile("/dev/tty", os.O_RDONLY, 0)
	if err != nil {
		o.cttyErr = err
		return o
	}
	_ = tty.Close()
	return o
}

type doctorMark string

const (
	markOK   doctorMark = "✓"
	markWarn doctorMark = "!"
	markFail doctorMark = "✗"
)

type doctorReport struct {
	w              io.Writer
	fails          int
	asJSON         bool
	classCode      int
	execToolStatus map[string]broker.ExecToolStatus
	execTools      map[string]string
	credentialsDB  string
	serviceBuild   daemon.BuildIdentity
	excluded       map[string]bool
}

func (r *doctorReport) add(mark doctorMark, name, detail, fix string) {
	if mark == markFail && fix == "" {
		fix = "inspect the named path and correct its permissions or configuration, then run doctor again"
	}
	class, code := doctorClass(name)
	if mark == markFail && (r.classCode == 0 || code >= 10 && (r.classCode < 10 || code < r.classCode)) {
		r.classCode = code
	}
	if r.asJSON {
		label := map[doctorMark]string{markOK: "ok", markWarn: "warn", markFail: "fail"}[mark]
		_ = json.NewEncoder(r.w).Encode(map[string]any{"check": name, "mark": label, "detail": detail, "fix": fix, "class": class})
	} else {
		fmt.Fprintf(r.w, "%s %-10s %s\n", mark, name, detail)
		if fix != "" {
			fmt.Fprintf(r.w, "  %-10s fix: %s\n", "", fix)
		}
	}
	if mark == markFail {
		r.fails++
	}
}

func runDoctor(addr string, args []string, stdout, stderr io.Writer) int {
	def := defaultWorldPaths()
	fs := flag.NewFlagSet("ailang-worldd doctor", flag.ContinueOnError)
	fs.SetOutput(stderr)
	fs.Usage = func() {}
	db := fs.String("db", def.db, "world store path")
	wsRoot := fs.String("workspace-root", def.workspaceRoot, "workspace root")
	interpDir := fs.String("interpreter-dir", def.interpDir, "interpreter pin directory")
	toolsDir := fs.String("tools-dir", def.toolsDir, "tool pin parent directory")
	skillsDir := fs.String("skills-dir", "", "operator knowledge skills corpus (opt-in)")
	examplesDir := fs.String("examples-dir", "", "examples corpus (default ~/.ailang/examples)")
	connectorsDir := fs.String("connectors-dir", defaultConnectorsDir(), "host-side MCP connector configs directory")
	session := fs.String("session", "", "session token file (0600)")
	host := fs.String("host", "", "claude, codex or pi")
	hostsDir := fs.String("hosts-dir", defaultHostsDir(), "launch settings directory")
	profile := fs.String("profile", "", "exec profile JSON")
	credsDB := fs.String("credentials-db", "", credentialsDBUsage)
	asJSON := fs.Bool("json", false, "one JSON object per check")
	quick := fs.Bool("quick", false, "only daemon, session and host")
	online := fs.Bool("online", false, "check the release .sha256 of both pins")
	if code, done := parseVerbFlags(fs, args, doctorHelp, stdout, stderr); done {
		return code
	}
	if fs.NArg() > 0 {
		fmt.Fprintf(stderr, "ailang-worldd doctor: unexpected argument %q\n", fs.Arg(0))
		return exitUsage
	}
	r := &doctorReport{w: stdout, asJSON: *asJSON}

	// Named dependency classes always precede the slower machine inventory.
	healthDB := doctorDaemon(r, addr, *db)
	if !*quick {
		doctorService(r, addr)
	}
	project := ""
	if *session != "" {
		creds := *credsDB
		if creds == "" {
			creds = r.credentialsDB
		}
		project = doctorSession(r, *db, creds, *session, time.Now())
	}
	if *host != "" {
		doctorHost(r, *host, *hostsDir)
		if *host == "pi" {
			doctorPiAdapter(r, *hostsDir)
		}
	}
	if !*quick {
		profileFile := *profile
		if profileFile == "" {
			if project == "" {
				cwd, _ := os.Getwd()
				project = filepath.Base(cwd)
			}
			candidate := filepath.Join(defaultExecProfilesDir(), project+".json")
			if _, err := os.Stat(candidate); err == nil {
				profileFile = candidate
			}
		}
		doctorExecTools(r, profileFile, r.execTools)
		doctorExecCheck(r, *db, *wsRoot)
		r.add(markOK, "api key", "AILANG_REGISTRY_API_KEY is unset", "")
		doctorTTY(r, observeTTY())
		roles := doctorPins(r, *interpDir, *toolsDir)
		doctorStore(r, *db, healthDB)
		doctorExamples(r, resolveExamplesDefault(*examplesDir, os.UserHomeDir))
		doctorSkills(r, *skillsDir, *wsRoot)
		doctorWorkspace(r, *wsRoot, *db)
		doctorConnectors(r, *connectorsDir, *online)
		if *online {
			doctorOnline(r, roles)
		}
	}
	if r.asJSON {
		_ = json.NewEncoder(stdout).Encode(map[string]int{"failed": r.fails})
	} else if r.fails > 0 {
		fmt.Fprintf(stdout, "%d check(s) failed\n", r.fails)
	} else {
		fmt.Fprintln(stdout, "no check failed")
	}
	if r.fails > 0 {
		return r.classCode
	}
	return exitOK
}

func doctorTTY(r *doctorReport, o ttyObservation) {
	if o.cttyErr != nil {
		r.add(markWarn, "tty", fmt.Sprintf("no controlling terminal (%v): world-publish and session new/mint will refuse here", o.cttyErr),
			"run the attended steps yourself from a terminal window (an IDE terminal pane works); an agent cannot run them")
		return
	}
	r.add(markOK, "tty", "/dev/tty opens: world-publish and session new/mint read your confirmation from it (no stdin redirect needed)", "")
}

// doctorPins hashes both pins against the table; it never executes them.
func doctorPins(r *doctorReport, interpDir, toolsDir string) []pinRole {
	roles := pinRoles(interpDir, toolsDir)
	for _, role := range roles {
		pin, err := lookupPin(role.release, setupPlatform)
		if err != nil {
			r.add(markFail, "pins", fmt.Sprintf("%s: %v", role.name, err), "")
			continue
		}
		label := fmt.Sprintf("%s AILANG %s", role.name, pin.Release)
		info, err := os.Lstat(role.dest)
		switch {
		case errors.Is(err, os.ErrNotExist):
			r.add(markFail, "pins", label+": missing at "+role.dest, "ailang-worldd setup")
			continue
		case err != nil:
			r.add(markFail, "pins", fmt.Sprintf("%s: %v", label, err), "")
			continue
		case !info.Mode().IsRegular():
			r.add(markFail, "pins", label+": "+role.dest+" is not a regular file", "ailang-worldd setup --replace")
			continue
		}
		sum, err := pinfetch.HashFile(role.dest)
		if err != nil {
			r.add(markFail, "pins", fmt.Sprintf("%s: hash %s: %v", label, role.dest, err), "")
			continue
		}
		if sum != pin.BinarySHA256 {
			r.add(markFail, "pins", fmt.Sprintf("%s: %s has sha256 %s, the pin is %s", label, role.dest, sum, pin.BinarySHA256),
				"ailang-worldd setup --replace (keeps the old file as ailang.prev-<sha8>)")
			continue
		}
		r.add(markOK, "pins", fmt.Sprintf("%s at %s (sha256 %s…)", label, role.dest, sum[:12]), "")
		if stale := staleFiles(filepath.Dir(role.dest)); len(stale) > 0 {
			r.add(markWarn, "pins", fmt.Sprintf("%s: stale files beside the pin: %s", role.name, strings.Join(stale, ", ")),
				"delete them; setup keeps no tarball")
		}
	}
	return roles
}

// staleFiles names what is neither the pin nor its pin.json.
func staleFiles(dir string) []string {
	ents, err := os.ReadDir(dir)
	if err != nil {
		return nil
	}
	var out []string
	for _, e := range ents {
		if e.Name() == "ailang" || e.Name() == pinfetch.RecordName || e.IsDir() {
			continue
		}
		out = append(out, e.Name())
	}
	sort.Strings(out)
	return out
}

// doctorDaemon reports what answers at addr; it returns the worldd's db_path
// ("" when no worldd answered).
func doctorDaemon(r *doctorReport, addr, db string) string {
	ctx, cancel := budgetContext(doctorProbeTimeout + time.Second)
	defer cancel()
	c := newClient(addr)
	c.timeout = doctorProbeTimeout
	status, body, err := c.do(ctx, http.MethodGet, "/v1/health", nil)
	if err != nil {
		fix := "start World: ailang-worldd serve --db " + shellQuote(db) + " …"
		if service, ok := homeServiceRecord(); ok && serviceAddressMatches(addr, service) {
			fix = "ailang-worldd service start"
			if _, err := os.Stat(service.Plist); os.IsNotExist(err) {
				fix = "ailang-worldd service install"
			}
		}
		r.add(markFail, "daemon", "nothing is listening at "+addr, fix)
		return ""
	}
	var h struct {
		Build              daemon.BuildIdentity             `json:"build"`
		Status             string                           `json:"status"`
		DaemonVersion      string                           `json:"daemon_version"`
		DBPath             string                           `json:"db_path"`
		InterpreterVersion string                           `json:"interpreter_version"`
		ExecTools          map[string]string                `json:"exec_tools"`
		ExecToolStatus     map[string]broker.ExecToolStatus `json:"exec_tool_status"`
		CredentialsDB      string                           `json:"credentials_db"`
		ExecExcluded       []daemon.HealthExecExclusion     `json:"exec_profiles_excluded"`
	}
	if status != http.StatusOK || json.Unmarshal(body, &h) != nil || h.DaemonVersion == "" {
		r.add(markFail, "daemon", fmt.Sprintf("something that is not ailang-worldd answers at %s (HTTP %d)", addr, status),
			"stop it, or serve on another --bind and pass --addr")
		return ""
	}
	r.serviceBuild = h.Build
	r.execTools, r.execToolStatus, r.credentialsDB = h.ExecTools, h.ExecToolStatus, h.CredentialsDB
	detail := fmt.Sprintf("ailang-worldd %s at %s, store %s", h.DaemonVersion, addr, h.DBPath)
	if h.InterpreterVersion != "" {
		detail += ", interpreter " + firstLine(h.InterpreterVersion)
	}
	if !sameStorePath(h.DBPath, db) {
		r.add(markFail, "daemon", detail+"; doctor --db "+db+" differs", "pass --db "+shellQuote(h.DBPath)+" to inspect the running store, or restart World with --db "+shellQuote(db))
		return h.DBPath
	}
	r.add(markOK, "daemon", detail, "")
	r.excluded = map[string]bool{}
	for _, x := range h.ExecExcluded {
		r.excluded[x.Project] = true
	}
	doctorExecProfiles(r, h.ExecExcluded)
	return h.DBPath
}

// doctorExecProfiles names each exec profile the daemon left out at startup
// (row 256): its exec calls refuse, so it is a failure. Timestamps establish
// no cause: review the reasons even when every failure was recorded late.
func doctorExecProfiles(r *doctorReport, excluded []daemon.HealthExecExclusion) {
	for _, x := range excluded {
		detail := fmt.Sprintf("%s (%s) was left out at startup: %s", x.Project, x.File, oneLine(x.Reason, 240-len("…")))
		fix := "review " + x.File + " and the failure reasons; correct the profile if needed, then restart World if appropriate (ailang-worldd service stop, then service start; or restart serve)"
		if x.OutOfTime {
			detail = fmt.Sprintf("%s (%s) was left out at startup: %s Reason: %s",
				x.Project, x.File, broker.ExecProbeDeadlineObservation, oneLine(x.Reason, 240-len("…")))
			fix = "Review the failure reasons and restart World if appropriate (ailang-worldd service stop, then service start; or restart serve)"
		}
		r.add(markFail, "exec profiles", detail, fix)
	}
}

// doctorExecCheck compares active disk profiles with local presets and trees.
func doctorExecCheck(r *doctorReport, db, workspaceRoot string) {
	ctx, cancel := budgetContext(3 * time.Second)
	defer cancel()
	dir := defaultExecProfilesDir()
	profiles := map[string]*broker.ExecProfile{}
	omitted := map[string]string{}
	line := func(s string) string { return strings.Join(strings.Fields(s), " ") }
	warn := func(stem string, err error) {
		omitted[stem] = "invalid profile"
		r.add(markWarn, "exec check", line(fmt.Sprintf("files on disk: %s not checked (%s)", stem, err)), "")
	}
	entries, err := os.ReadDir(dir)
	if err != nil && !os.IsNotExist(err) {
		r.add(markWarn, "exec check", line("files on disk: "+err.Error()), "")
	}
	for _, entry := range entries {
		name := entry.Name()
		if !strings.HasSuffix(name, broker.ExecProfileSuffix) || strings.HasSuffix(name, broker.ExecProposedSuffix) {
			continue
		}
		stem := strings.TrimSuffix(name, broker.ExecProfileSuffix)
		if r.excluded[stem] {
			omitted[stem] = "excluded"
			continue
		}
		if ctx.Err() != nil {
			omitted[stem] = "budget spent"
			continue
		}
		info, err := os.Stat(filepath.Join(dir, name))
		if err != nil {
			warn(stem, err)
			continue
		}
		if !info.Mode().IsRegular() {
			warn(stem, errors.New("not a regular profile file"))
			continue
		}
		raw, err := os.ReadFile(filepath.Join(dir, name))
		if err != nil {
			warn(stem, err)
			continue
		}
		p, err := broker.ParseExecProfile(raw)
		if err != nil {
			warn(stem, err)
			continue
		}
		if p.Project != stem {
			warn(stem, errors.New("project differs from filename"))
			continue
		}
		profiles[stem] = p
	}
	home, _ := os.UserHomeDir()
	state, _ := filepath.Abs(filepath.Dir(db))
	root, _ := filepath.Abs(workspaceRoot)
	report := execcheck.Scan(ctx, profiles, execcheck.Inputs{Home: home, PresetsDir: defaultPresetsDir(), StateDir: state, WorkspaceRoot: root})
	for project, reason := range report.Unchecked {
		omitted[project] = reason
	}
	names := func(values []string) string {
		if len(values) == 0 {
			return "-"
		}
		sort.Strings(values)
		return line(strings.Join(values, ","))
	}
	for _, f := range report.Findings {
		path := f.Path
		if path == "" {
			path = "-"
		}
		r.add(markWarn, "exec check", line(fmt.Sprintf("files on disk: %s %s commands=%s presets=%s path=%s (%s)", f.Project, f.Code, names(f.Commands), names(f.Presets), path, f.Detail)), line(f.Fix))
	}
	var skipped []string
	for project, reason := range omitted {
		skipped = append(skipped, project+" ("+reason+")")
	}
	if len(report.Findings) == 0 {
		r.add(markOK, "exec check", fmt.Sprintf("files on disk: %d checked, not checked: %s", len(profiles)-len(report.Unchecked), names(skipped)), "")
	} else if len(skipped) > 0 {
		r.add(markWarn, "exec check", "files on disk: not checked: "+names(skipped), "")
	}
}

func firstLine(s string) string {
	s, _, _ = strings.Cut(strings.TrimSpace(s), "\n")
	return s
}

func sameStorePath(a, b string) bool {
	ca, errA := filepath.Abs(a)
	cb, errB := filepath.Abs(b)
	if errA != nil || errB != nil {
		return a == b
	}
	if ra, err := filepath.EvalSymlinks(ca); err == nil {
		ca = ra
	}
	if rb, err := filepath.EvalSymlinks(cb); err == nil {
		cb = rb
	}
	return ca == cb
}

// doctorStore inspects the store without creating or locking anything.
func doctorStore(r *doctorReport, db, healthDB string) {
	// The lock probe runs first and on a missing store too: it creates
	// nothing (an absent lock file is "free"), which is exactly what
	// TestDoctorLockProbeCreatesNothing pins.
	held, lockErr := store.WriterLockHeld(db)
	info, err := os.Stat(db)
	if errors.Is(err, os.ErrNotExist) {
		r.add(markWarn, "store", db+" does not exist yet (doctor never creates it)",
			"world-publish transitions --store "+db+" … creates it (the attended publish)")
		return
	}
	if err != nil || !info.Mode().IsRegular() {
		r.add(markFail, "store", fmt.Sprintf("%s is not a readable regular file (%v)", db, err), "")
		return
	}
	switch {
	case lockErr != nil:
		r.add(markFail, "store", fmt.Sprintf("writer lock probe: %v", lockErr), "")
	case held && healthDB != "" && sameStorePath(healthDB, db):
		r.add(markWarn, "store", "writer lock held by the running daemon",
			"stop it before world-publish (it needs the world writer lock); session new/mint/revoke use the credentials store's own lock and work while it serves")
	case held:
		r.add(markWarn, "store", "writer lock held by another process",
			"stop that writer before world-publish; session new/mint/revoke use the credentials store's own lock")
	default:
		r.add(markOK, "store", "writer lock free ("+db+")", "")
	}

	ro, err := store.OpenReadOnly(db)
	if err != nil {
		r.add(markFail, "store", fmt.Sprintf("cannot read %s: %v", db, err), "")
		return
	}
	defer func() { _ = ro.Close() }()
	ctx, cancel := context.WithTimeout(context.Background(), doctorStoreBudget)
	defer cancel()
	if head, ok, err := ro.SelectedHead(ctx); err != nil {
		r.add(markFail, "store", fmt.Sprintf("read the world head: %v", err), "")
	} else if !ok {
		r.add(markWarn, "store", "no world head yet: a tool call has nothing to commit on",
			"world-publish genesis --store "+db+" --ailang-bin <pin> commits one (attended; stop the daemon first)")
	} else {
		r.add(markOK, "store", "world head "+head.String(), "")
	}
	if ref, ok, err := ro.GetRegistryHead(ctx, store.TransitionRegistryV1); err != nil {
		r.add(markFail, "store", fmt.Sprintf("read the transition registry: %v", err), "")
	} else if !ok {
		r.add(markWarn, "store", "no transition registry: no tool is published in this store",
			"world-publish transitions --store "+db+" --manifest packages/se-tools/transitions.json …")
	} else {
		r.add(markOK, "store", "transition registry "+ref.String(), "")
	}
}

func doctorExamples(r *doctorReport, dir string) {
	if dir == "" {
		r.add(markWarn, "examples", "no examples corpus (~/.ailang/examples is absent): examples-search will refuse",
			"pass serve --examples-dir <dir>")
		return
	}
	n := 0
	_ = filepath.WalkDir(dir, func(_ string, d fs.DirEntry, err error) error {
		if err == nil && !d.IsDir() && strings.HasSuffix(d.Name(), ".ail") {
			n++
		}
		return nil
	})
	if n == 0 {
		r.add(markWarn, "examples", dir+" holds no .ail file: examples-search will find nothing", "")
		return
	}
	r.add(markOK, "examples", fmt.Sprintf("%d .ail files in %s", n, dir), "")
}

func doctorSkills(r *doctorReport, dir, workspaceRoot string) {
	resolved, err := daemon.ResolveSkillsDir(dir, workspaceRoot)
	switch {
	case err != nil:
		r.add(markFail, "skills", err.Error(), "pass a --skills-dir outside --workspace-root")
	case resolved == "":
		r.add(markOK, "skills", "operator skills corpus is disabled", "")
	default:
		r.add(markOK, "skills", resolved, "")
	}
}

// workspaceEpisodePattern is the daemon's episode grammar (host/daemon
// workspace.go episodeIDPattern; TestDoctorEpisodeGrammarMatchesTheDaemon).
var workspaceEpisodePattern = regexp.MustCompile(`^[a-z0-9][a-z0-9-]{0,63}$`)

func doctorWorkspace(r *doctorReport, root, db string) {
	info, err := os.Lstat(root)
	if errors.Is(err, os.ErrNotExist) {
		r.add(markWarn, "workspace", root+" does not exist", "ailang-worldd setup (creates it, mode 0700)")
		return
	}
	if err != nil || !info.IsDir() {
		r.add(markFail, "workspace", root+" is not a directory (a symlink is refused by serve too)", "")
		return
	}
	absRoot, _ := filepath.Abs(root)
	absStore, _ := filepath.Abs(filepath.Dir(db))
	if within(absRoot, absStore) {
		r.add(markFail, "workspace", fmt.Sprintf("%s contains the store directory %s: serve refuses this", root, absStore),
			"move the store or the workspace root apart")
		return
	}
	ents, err := os.ReadDir(root)
	if err != nil {
		r.add(markFail, "workspace", fmt.Sprintf("read %s: %v", root, err), "")
		return
	}
	var good []string
	var bad []string
	for _, e := range ents {
		name := e.Name()
		switch {
		case !workspaceEpisodePattern.MatchString(name):
			bad = append(bad, name+" (not a valid episode name)")
		case e.Type()&fs.ModeSymlink != 0 || !e.IsDir():
			bad = append(bad, name+" (not a real directory)")
		case !isGitWorktree(filepath.Join(root, name)):
			bad = append(bad, name+" (not a git worktree)")
		default:
			good = append(good, name)
		}
	}
	r.add(markOK, "workspace", fmt.Sprintf("%s: %d episode worktree(s)%s", root, len(good), listSuffix(good)), "")
	if len(bad) > 0 {
		r.add(markWarn, "workspace", "not usable as episodes: "+strings.Join(bad, ", "),
			"an episode is <root>/<ep>, a git worktree (session new makes one)")
	}
}

func listSuffix(names []string) string {
	if len(names) == 0 {
		return ""
	}
	return ": " + strings.Join(names, ", ")
}

// isGitWorktree reports whether dir has the `.git` FILE a linked worktree
// carries ("gitdir: …"); host/worktree.IsLinked, shared with the daemon.
func isGitWorktree(dir string) bool { return worktree.IsLinked(dir) }

func doctorOnline(r *doctorReport, roles []pinRole) {
	ctx, cancel := budgetContext(time.Minute)
	defer cancel()
	src := setupSource()
	for _, role := range roles {
		pin, err := lookupPin(role.release, setupPlatform)
		if err != nil {
			continue
		}
		sum, err := pinfetch.ReleaseChecksum(ctx, src, pin)
		switch {
		case err != nil:
			r.add(markFail, "online", fmt.Sprintf("%s AILANG %s: %v", role.name, pin.Release, err), "")
		case sum != pin.TarballSHA256:
			r.add(markFail, "online", fmt.Sprintf("%s AILANG %s: the release .sha256 says %s, the compiled-in pin is %s",
				role.name, pin.Release, sum, pin.TarballSHA256), "do not install; report it")
		default:
			r.add(markOK, "online", fmt.Sprintf("%s AILANG %s: release .sha256 reachable and matches the pin", role.name, pin.Release), "")
		}
	}
}

// doctorConnectorHTTPTransport is an internal test seam for doctor --online
// live connector tool-contract probing without real network access.
var doctorConnectorHTTPTransport http.RoundTripper

// doctorConnectors runs the shared readiness check on every installed
// connector config in dir (strictly read-only; never creates files and never
// invokes 1Password offline). When online is true, it also probes `tools/list`
// on each ready stdio/HTTP connector and compares declared tools and sent args.
func doctorConnectors(r *doctorReport, dir string, online bool) {
	dir = strings.TrimSpace(dir)
	if dir == "" {
		return
	}
	ents, err := os.ReadDir(dir)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			r.add(markOK, "connectors", fmt.Sprintf("no connectors installed in %s", dir), "")
			return
		}
		r.add(markFail, "connectors", fmt.Sprintf("read %s: %v", dir, err), "check directory permissions")
		return
	}
	var files []string
	for _, e := range ents {
		if e.IsDir() {
			continue
		}
		name := e.Name()
		if strings.HasPrefix(name, ".") || !strings.HasSuffix(name, ".json") || strings.HasSuffix(name, ".proposed.json") {
			continue
		}
		files = append(files, name)
	}
	sort.Strings(files)
	if len(files) == 0 {
		r.add(markOK, "connectors", fmt.Sprintf("no connectors installed in %s", dir), "")
		return
	}

	ctx, cancel := budgetContext(time.Minute)
	defer cancel()

	for _, name := range files {
		full := filepath.Join(dir, name)
		cfg, loadErr := connector.LoadConfig(full, "")
		if loadErr != nil {
			r.add(markFail, "connectors", fmt.Sprintf("%s: invalid config: %v", name, loadErr), "fix or re-run: ailang-worldd connector setup <name>")
			continue
		}
		rep, repErr := connector.EvaluateReadiness(cfg, connector.ReadinessOptions{ConnectorsDir: dir})
		if repErr != nil {
			r.add(markFail, "connectors", fmt.Sprintf("%s: readiness check error: %v", cfg.Name, repErr), "")
			continue
		}
		if !rep.Ready {
			r.add(markFail, "connectors", fmt.Sprintf("%s (source=%s): %v", cfg.Name, rep.SecretSource, rep.NotReadyError()),
				fmt.Sprintf("ailang-worldd connector setup %s", cfg.Name))
			continue
		}
		verifyLabel := "not yet verified live"
		if rep.VerifiedLive {
			verifyLabel = "verified live " + rep.VerifiedAt
		}
		r.add(markOK, "connectors", fmt.Sprintf("%s: ready (transport=%s, source=%s, %s)", cfg.Name, cfg.Transport, rep.SecretSource, verifyLabel), "")

		if online && (cfg.Transport == connector.TransportHTTP || cfg.Transport == connector.TransportStdio) {
			contractRep, cerr := connector.CheckLiveToolContract(ctx, cfg, connector.ReadinessOptions{ConnectorsDir: dir}, doctorConnectorHTTPTransport)
			if cerr != nil {
				r.add(markFail, "connector-online", fmt.Sprintf("%s: contract check error: %v", cfg.Name, cerr), "")
				continue
			}
			switch contractRep.Status {
			case connector.ContractStatusOK:
				r.add(markOK, "connector-online", fmt.Sprintf("%s: live tools/list matches %d declared tool(s) and sent arguments", cfg.Name, len(cfg.Tools)), "")
			case connector.ContractStatusUnreachable:
				r.add(markFail, "connector-online", fmt.Sprintf("%s: %s", cfg.Name, contractRep.Summary()), "check network connectivity and connector URL or command")
			case connector.ContractStatusUnauthenticated:
				r.add(markFail, "connector-online", fmt.Sprintf("%s: %s", cfg.Name, contractRep.Summary()), fmt.Sprintf("ailang-worldd connector setup %s", cfg.Name))
			case connector.ContractStatusMismatch:
				r.add(markFail, "connector-online", fmt.Sprintf("%s: %s", cfg.Name, contractRep.Summary()), "update the connector config or app request builder to match upstream tools/list")
			default:
				r.add(markWarn, "connector-online", fmt.Sprintf("%s: %s", cfg.Name, contractRep.Summary()), "")
			}
		}
	}
}
