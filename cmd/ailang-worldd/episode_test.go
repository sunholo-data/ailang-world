package main

// Row 189 M2/M3 (w-world-onboarding §3.1, AC2-AC4, D-189-2 A): episode start
// and session new --profile. The daemon check is driven through the
// fetchDaemonHealth and episodeSelfBuild seams here; episode_loopback_test.go
// drives the real HTTP fetch and the real /dev/tty.

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/sunholo-data/ailang-world/host/broker"
	"github.com/sunholo-data/ailang-world/host/daemon"
	"github.com/sunholo-data/ailang-world/host/worktree"
)

// testBuild is the build identity the stubbed daemon and this binary share.
var testBuild = daemon.BuildIdentity{VCSRevision: "0123456789abcdef0123456789abcdef01234567"}

// writeTestProfile writes <dir>/<project>.json, a minimal profile the
// daemon's own loader accepts; extra lands inside the object, so a different
// extra is different bytes (a different digest).
func writeTestProfile(t *testing.T, dir, project, extra string) *broker.ExecProfile {
	t.Helper()
	if err := os.MkdirAll(dir, 0o700); err != nil {
		t.Fatal(err)
	}
	data := []byte(fmt.Sprintf(`{"profile": "world/exec-profile/v1", "project": %q, "path": ["/usr/bin", "/bin"], "timeout_ms": 9000, `+
		`"commands": {"true": {"argv": ["sh", "-c", "exit 0"]}}%s}`, project, extra))
	if err := os.WriteFile(filepath.Join(dir, project+".json"), data, 0o600); err != nil {
		t.Fatal(err)
	}
	p, err := broker.ParseExecProfile(data)
	if err != nil {
		t.Fatalf("test profile does not parse: %v", err)
	}
	return p
}

// matchingHealth is the /v1/health of a daemon episode start accepts for f.
func matchingHealth(t *testing.T, f episodeFixture, profilesDir string, profiles ...*broker.ExecProfile) daemon.HealthResponse {
	t.Helper()
	ref, _, err := pinnedToolRef()
	if err != nil {
		t.Skipf("SKIP %s: %v", t.Name(), err)
	}
	cred, err := credentialsFor(f.db, "")
	if err != nil {
		t.Fatal(err)
	}
	h := daemon.HealthResponse{Status: "ok", Build: testBuild, ToolRef: ref, CredentialsDB: cred, ExecProfiles: []daemon.HealthExecProfile{}}
	for _, p := range profiles {
		h.ExecProfiles = append(h.ExecProfiles, daemon.HealthExecProfile{Project: p.Project, Digest: p.Digest,
			File: filepath.Join(profilesDir, p.Project+".json")})
	}
	return h
}

// stubDaemon answers the daemon check with h (or err) and makes this binary
// testBuild.
func stubDaemon(t *testing.T, h daemon.HealthResponse, err error) {
	t.Helper()
	oldFetch, oldSelf := fetchDaemonHealth, episodeSelfBuild
	t.Cleanup(func() { fetchDaemonHealth, episodeSelfBuild = oldFetch, oldSelf })
	fetchDaemonHealth = func(string) (daemon.HealthResponse, error) { return h, err }
	episodeSelfBuild = func() daemon.BuildIdentity { return testBuild }
}

type episodeRun struct {
	f        episodeFixture
	sessions string
	profiles string
}

func newEpisodeRun(t *testing.T) episodeRun {
	t.Setenv("HOME", t.TempDir())
	base := t.TempDir()
	return episodeRun{f: newEpisodeFixture(t), sessions: filepath.Join(base, "sessions"), profiles: filepath.Join(base, "profiles")}
}

func (r episodeRun) args(ep string, extra ...string) []string {
	return append([]string{ep, "--db", r.f.db, "--workspace-root", r.f.ws, "--repo", r.f.repo,
		"--sessions-dir", r.sessions, "--exec-profiles-dir", r.profiles}, extra...)
}

// spyEnv records whether the terminal was opened, then has none.
func spyEnv(opened *bool) sessionEnv {
	return sessionEnv{openTerminal: func() (io.ReadWriteCloser, error) { *opened = true; return nil, os.ErrNotExist },
		now: func() int64 { return 1000 }}
}

// assertNoSessionFiles: neither the sessions dir nor its files exist.
func (r episodeRun) assertNoSessionFiles(t *testing.T) {
	t.Helper()
	if _, err := os.Lstat(r.sessions); !errors.Is(err, os.ErrNotExist) {
		t.Errorf("the sessions directory %s exists (err %v)", r.sessions, err)
	}
}

// AC4 and the happy path: worktree on world/<ep>, a bound credential, the
// session file and the MCP config at 0600 in a 0700 dir, the launch line —
// and the token in no other file and on neither stream.
func TestEpisodeStartProvisionsAndPrintsTheLaunchWithTheTokenInTwoFilesOnly(t *testing.T) {
	r := newEpisodeRun(t)
	p := writeTestProfile(t, r.profiles, "proj", "")
	stubDaemon(t, matchingHealth(t, r.f, r.profiles, p), nil)
	task := filepath.Join(t.TempDir(), "task.md")
	if err := os.WriteFile(task, []byte("do the thing\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	now := time.Now().Unix()
	term := &promptTerm{in: strings.NewReader("y\n")}
	env := sessionEnv{openTerminal: func() (io.ReadWriteCloser, error) { return term, nil }, now: func() int64 { return now }}
	var stdout, stderr bytes.Buffer
	code := runEpisodeStart(r.args("ep1", "--profile", "proj", "--task", task, "--model", "claude-opus-5-5"), &stdout, &stderr, env)
	if code != exitOK {
		t.Fatalf("episode start rc %d\nstdout %s\nstderr %s", code, stdout.String(), stderr.String())
	}
	sessionFile, mcpFile := filepath.Join(r.sessions, "ep1.session"), filepath.Join(r.sessions, "ep1.mcp.json")
	tok, err := os.ReadFile(sessionFile)
	if err != nil || !isHex64(string(tok)) {
		t.Fatalf("session file: %q %v", tok, err)
	}
	token := string(tok)
	for path, want := range map[string]os.FileMode{r.sessions: 0o700, sessionFile: 0o600, mcpFile: 0o600} {
		if info, err := os.Stat(path); err != nil || info.Mode().Perm() != want {
			t.Errorf("%s: mode %v (%v), want %v", path, info.Mode().Perm(), err, want)
		}
	}
	var mcp struct {
		MCPServers map[string]struct {
			Type, URL string
			Headers   map[string]string
		} `json:"mcpServers"`
	}
	raw, _ := os.ReadFile(mcpFile)
	if err := json.Unmarshal(raw, &mcp); err != nil || mcp.MCPServers["world"].URL != "http://"+defaultEpisodeAddr+"/mcp/" ||
		mcp.MCPServers["world"].Headers["Authorization"] != "Bearer "+token || mcp.MCPServers["world"].Type != "http" {
		t.Fatalf("MCP config %s: %v", raw, err)
	}

	// The credential is bound, and the y/N named the digest and the grant.
	rows := r.f.rows(t)
	if len(rows) != 1 || rows[0].Project != "proj" || rows[0].ProfileDigest != p.Digest {
		t.Fatalf("rows = %+v, want one bound to proj %s", rows, p.Digest)
	}
	for _, want := range []string{"exec profile proj " + p.Digest, "Workspace.Exec=worktree:50", "on new branch world/ep1"} {
		if !strings.Contains(term.out.String(), want) {
			t.Errorf("the y/N lacks %q: %s", want, term.out.String())
		}
	}
	branch := exec.Command(r.f.git, "-C", filepath.Join(r.f.ws, "ep1"), "rev-parse", "--abbrev-ref", "HEAD")
	branch.Env = worktree.Env(os.Environ())
	if out, err := branch.Output(); err != nil || strings.TrimSpace(string(out)) != "world/ep1" {
		t.Fatalf("worktree branch %q %v, want world/ep1", out, err)
	}
	for _, want := range []string{"claude --tools '' --strict-mcp-config --mcp-config " + mcpFile, "--allowedTools ",
		"mcp__world__workspace-exec", "mcp__world__ailang-read", "--model claude-opus-5-5", "task: " + task} {
		if !strings.Contains(stdout.String(), want) {
			t.Errorf("the launch lacks %q:\n%s", want, stdout.String())
		}
	}

	// AC4: the token is on neither stream, not on the terminal, and in no
	// file of the worktree, the sessions dir or the store dir but the two.
	for name, s := range map[string]string{"stdout": stdout.String(), "stderr": stderr.String(), "terminal": term.out.String()} {
		if strings.Contains(s, token) {
			t.Errorf("the token is on %s", name)
		}
	}
	var holders []string
	for _, root := range []string{filepath.Join(r.f.ws, "ep1"), r.sessions, filepath.Dir(r.f.db)} {
		_ = filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
			if err != nil || d.IsDir() {
				return err
			}
			if b, err := os.ReadFile(path); err == nil && bytes.Contains(b, []byte(token)) {
				holders = append(holders, path)
			}
			return nil
		})
	}
	if len(holders) != 2 || !contains(holders, sessionFile) || !contains(holders, mcpFile) {
		t.Fatalf("the token is in %v, want exactly the session file and the MCP config", holders)
	}
	// Instrument control: the grep finds a token where one is.
	if b, _ := os.ReadFile(sessionFile); !bytes.Contains(b, []byte(token)) {
		t.Fatal("instrument failure: the grep cannot see the token in the session file")
	}
}

// AC2 (MUT-FENCE-BYPASS kept): no controlling terminal -> no worktree, no
// row, no sessions dir, no file — after the daemon check passed.
func TestEpisodeStartWithoutATerminalProvisionsNothing(t *testing.T) {
	r := newEpisodeRun(t)
	p := writeTestProfile(t, r.profiles, "proj", "")
	stubDaemon(t, matchingHealth(t, r.f, r.profiles, p), nil)
	var stdout, stderr bytes.Buffer
	code := runEpisodeStart(r.args("ep1", "--profile", "proj"), &stdout, &stderr, noTerminalEnv(1000))
	if code != exitUsage || !strings.Contains(stderr.String(), "refusing: no controlling terminal") {
		t.Fatalf("rc %d stderr %q", code, stderr.String())
	}
	r.f.assertNothingProvisioned(t, "ep1")
	r.assertNoSessionFiles(t)
}

// AC3: a daemon that is not this build, not this tool pin, not this
// credentials store, or without the profile's current bytes is refused
// before the terminal opens, naming the fix. Control: the matching daemon
// gets as far as the terminal.
func TestEpisodeStartRefusesAMismatchedDaemonBeforeTheTerminal(t *testing.T) {
	r := newEpisodeRun(t)
	p := writeTestProfile(t, r.profiles, "proj", "")
	good := matchingHealth(t, r.f, r.profiles, p)
	mutate := func(m func(*daemon.HealthResponse)) daemon.HealthResponse {
		h := good
		h.ExecProfiles = append([]daemon.HealthExecProfile(nil), good.ExecProfiles...)
		m(&h)
		return h
	}
	for name, tc := range map[string]struct {
		h    daemon.HealthResponse
		want string
	}{
		"older build, no identity": {daemon.HealthResponse{Status: "ok", DBPath: r.f.db}, "Rebuild it from this checkout"},
		"other revision":           {mutate(func(h *daemon.HealthResponse) { h.Build.VCSRevision = "feedface" }), "Rebuild it from this checkout"},
		"dirty build":              {mutate(func(h *daemon.HealthResponse) { h.Build.VCSModified = true }), "Rebuild"},
		"other tool binary":        {mutate(func(h *daemon.HealthResponse) { h.ToolRef = "sha256:" + strings.Repeat("0", 64) }), "--tool-ailang-bin"},
		"no tool binary":           {mutate(func(h *daemon.HealthResponse) { h.ToolRef = "" }), "serves the tool binary none"},
		"other credentials store":  {mutate(func(h *daemon.HealthResponse) { h.CredentialsDB = "/elsewhere/credentials.db" }), "which it never reads"},
		"profile not loaded":       {mutate(func(h *daemon.HealthResponse) { h.ExecProfiles = nil }), "has not loaded exec profile proj"},
		"profile changed":          {mutate(func(h *daemon.HealthResponse) { h.ExecProfiles[0].Digest = "sha256:" + strings.Repeat("e", 64) }), "restart serve so it loads"},
		"profile left out": {mutate(func(h *daemon.HealthResponse) {
			h.ExecProfiles = nil
			h.ExecProfilesExcluded = []daemon.HealthExecExclusion{{Project: "proj", File: "/p/proj.json", Reason: "arm7-toolchain: exit 3"}}
		}), "arm7-toolchain: exit 3"},
	} {
		t.Run(name, func(t *testing.T) {
			stubDaemon(t, tc.h, nil)
			opened := false
			var stdout, stderr bytes.Buffer
			code := runEpisodeStart(r.args("ep1", "--profile", "proj"), &stdout, &stderr, spyEnv(&opened))
			if code != exitUsage || !strings.Contains(stderr.String(), tc.want) || !strings.Contains(stderr.String(), "refusing") {
				t.Fatalf("rc %d stderr %q, want a refusal naming %q", code, stderr.String(), tc.want)
			}
			if opened {
				t.Fatal("the daemon check ran after the terminal fence")
			}
			r.f.assertNothingProvisioned(t, "ep1")
			r.assertNoSessionFiles(t)
		})
	}
	// Control: the matching daemon passes the check and reaches the fence.
	stubDaemon(t, good, nil)
	opened := false
	var stdout, stderr bytes.Buffer
	if code := runEpisodeStart(r.args("ep1", "--profile", "proj"), &stdout, &stderr, spyEnv(&opened)); !opened || code != exitUsage {
		t.Fatalf("the matching daemon did not reach the terminal: rc %d %s", code, stderr.String())
	}
	// The build rule: the same executable bytes match, stamped or not (a
	// build in a git worktree carries no vcs.revision: the grader's case);
	// other bytes match only on one clean revision.
	exe := func(n string) string { return "sha256:" + strings.Repeat(n, 64) }
	for name, tc := range map[string]struct {
		self, daemon daemon.BuildIdentity
		match        bool
	}{
		"same bytes, no stamp":        {daemon.BuildIdentity{ExecutableSHA256: exe("a")}, daemon.BuildIdentity{ExecutableSHA256: exe("a")}, true},
		"other bytes, same clean rev": {daemon.BuildIdentity{VCSRevision: "abc", ExecutableSHA256: exe("a")}, daemon.BuildIdentity{VCSRevision: "abc", ExecutableSHA256: exe("b")}, true},
		"other bytes, no stamps":      {daemon.BuildIdentity{ExecutableSHA256: exe("a")}, daemon.BuildIdentity{ExecutableSHA256: exe("b")}, false},
		"other bytes, dirty revision": {daemon.BuildIdentity{VCSRevision: "abc", VCSModified: true, ExecutableSHA256: exe("a")}, daemon.BuildIdentity{VCSRevision: "abc", VCSModified: true, ExecutableSHA256: exe("b")}, false},
		"no identity here (go run)":   {daemon.BuildIdentity{}, testBuild, false},
	} {
		t.Run("build "+name, func(t *testing.T) {
			h := good
			h.Build = tc.daemon
			stubDaemon(t, h, nil)
			episodeSelfBuild = func() daemon.BuildIdentity { return tc.self }
			opened := false
			var stdout, stderr bytes.Buffer
			code := runEpisodeStart(r.args("ep1", "--profile", "proj"), &stdout, &stderr, spyEnv(&opened))
			if tc.match {
				if !opened || strings.Contains(stderr.String(), "Rebuild it from this checkout") {
					t.Fatalf("a matching build did not reach the terminal: rc %d %s", code, stderr.String())
				}
				return
			}
			if code != exitUsage || opened || !strings.Contains(stderr.String(), "Rebuild it from this checkout") {
				t.Fatalf("a mismatched build: rc %d opened %v %s, want the rebuild refusal", code, opened, stderr.String())
			}
			if !tc.self.Known() && !strings.Contains(stderr.String(), "only the same binary file matches") {
				t.Fatalf("the refusal does not say why: %s", stderr.String())
			}
			r.f.assertNothingProvisioned(t, "ep1")
			r.assertNoSessionFiles(t)
		})
	}
}

// AC3, no daemon: refused before the terminal, printing the serve line.
func TestEpisodeStartRefusesWhenNoDaemonServes(t *testing.T) {
	r := newEpisodeRun(t)
	stubDaemon(t, daemon.HealthResponse{}, &daemonUnreachableError{addr: defaultEpisodeAddr, err: errors.New("connection refused")})
	opened := false
	var stdout, stderr bytes.Buffer
	code := runEpisodeStart(r.args("ep1"), &stdout, &stderr, spyEnv(&opened))
	cred, _ := credentialsFor(r.f.db, "")
	for _, want := range []string{"no daemon is serving on " + defaultEpisodeAddr, "never starts one",
		" serve --db " + r.f.db, "--credentials-db " + cred, "--bind " + defaultEpisodeAddr, "--workspace-root ", "--tool-ailang-bin "} {
		if !strings.Contains(stderr.String(), want) {
			t.Errorf("refusal lacks %q:\n%s", want, stderr.String())
		}
	}
	if code != exitUsage || opened {
		t.Fatalf("rc %d, terminal opened %v", code, opened)
	}
	r.f.assertNothingProvisioned(t, "ep1")
	r.assertNoSessionFiles(t)
}

// Step 3: an existing session file (or MCP config) refuses before the
// terminal, and is left as it was. Control: removing it lets the run reach
// the terminal.
func TestEpisodeStartRefusesAnExistingSessionFileBeforeTheTerminal(t *testing.T) {
	r := newEpisodeRun(t)
	stubDaemon(t, matchingHealth(t, r.f, r.profiles), nil)
	if err := os.MkdirAll(r.sessions, 0o700); err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"ep1.session", "ep1.mcp.json"} {
		path := filepath.Join(r.sessions, name)
		if err := os.WriteFile(path, []byte("earlier"), 0o600); err != nil {
			t.Fatal(err)
		}
		opened := false
		var stdout, stderr bytes.Buffer
		code := runEpisodeStart(r.args("ep1"), &stdout, &stderr, spyEnv(&opened))
		if code != exitUsage || opened || !strings.Contains(stderr.String(), path+" already exists") {
			t.Fatalf("%s: rc %d opened %v stderr %q", name, code, opened, stderr.String())
		}
		if b, _ := os.ReadFile(path); string(b) != "earlier" {
			t.Fatalf("%s was changed: %q", name, b)
		}
		r.f.assertNothingProvisioned(t, "ep1")
		_ = os.Remove(path)
	}
	opened := false
	var stdout, stderr bytes.Buffer
	_ = runEpisodeStart(r.args("ep1"), &stdout, &stderr, spyEnv(&opened))
	if !opened {
		t.Fatalf("with the files gone the run did not reach the terminal: %s", stderr.String())
	}
	// A sessions dir others can read is refused too.
	if err := os.Chmod(r.sessions, 0o755); err != nil {
		t.Fatal(err)
	}
	opened = false
	stderr.Reset()
	if code := runEpisodeStart(r.args("ep1"), &stdout, &stderr, spyEnv(&opened)); code != exitUsage || opened || !strings.Contains(stderr.String(), "chmod 700") {
		t.Fatalf("a 0755 sessions dir: rc %d opened %v %s", code, opened, stderr.String())
	}
}

// The default grants: se-tools without Workspace.Exec, plus it with
// --profile; the launch allows exactly the tools those grants cover.
func TestEpisodeStartDefaultGrantsAndAllowedTools(t *testing.T) {
	without, err := episodeStartGrants("", nil, 50, false)
	if err != nil || hasGrant(without, broker.EffectWorkspaceExec) || len(without) != len(sePresetGrants)-1 {
		t.Fatalf("grants without --profile = %v %v", without, err)
	}
	with, _ := episodeStartGrants("", nil, 50, true)
	if !hasGrant(with, broker.EffectWorkspaceExec) || len(with) != len(sePresetGrants) {
		t.Fatalf("grants with --profile = %v", with)
	}
	if tools := strings.Join(allowedTools(without), ","); strings.Contains(tools, "workspace-exec") || !strings.Contains(tools, "mcp__world__ailang-run") {
		t.Fatalf("allowed without exec: %s", tools)
	}
	asMCPNames := func(ids []string) []string {
		out := make([]string, len(ids))
		for i, id := range ids {
			out[i] = "mcp__" + worldMCPServer + "__" + id
		}
		slices.Sort(out)
		return out
	}
	checkTools := func(label string, grants []broker.Capability, ids []string) {
		t.Helper()
		got, want := slices.Sorted(slices.Values(allowedTools(grants))), asMCPNames(ids)
		if !slices.Equal(got, want) {
			t.Fatalf("%s allowed tools = %v, want %v", label, got, want)
		}
	}
	checkTools("default", with, cliDefaultSeToolNames)
	withSkills := append(slices.Clone(with), broker.Capability{Effect: broker.EffectAilangDiscover, Scope: "skills", Budget: 50})
	checkTools("default plus skills", withSkills, append(slices.Clone(cliDefaultSeToolNames), "skill-list", "skill-read"))
	withEpisode := append(slices.Clone(withSkills), broker.Capability{Effect: broker.EffectWorkspaceRead, Scope: "episode", Budget: 50})
	checkTools("default plus skills and episode", withEpisode,
		append(slices.Clone(cliDefaultSeToolNames), "skill-list", "skill-read", "episode-status", "workspace-diff", "world-status"))
	withHistory := append(slices.Clone(withEpisode), broker.Capability{Effect: broker.EffectWorkspaceRead, Scope: "history", Budget: 50})
	onlyLong, err := episodeStartGrants("", []string{"Workspace.ExecLong=worktree:3"}, 50, true)
	if err != nil || len(onlyLong) != 1 || onlyLong[0].Budget != 3 {
		t.Fatalf("explicit long grant: %v %v", onlyLong, err)
	}
	longTools := []string{"workspace-exec-start", "workspace-exec-collect"}
	checkTools("long only", onlyLong, longTools)
	checkTools("default plus long", append(slices.Clone(with), onlyLong...), append(slices.Clone(cliDefaultSeToolNames), longTools...))
	checkTools("published", append(slices.Clone(withHistory), onlyLong...), append(slices.Clone(cliSeToolNames), "workspace-read-image", "workspace-checkpoint-diff", "workspace-git", "episode-summary", "workspace-checkpoint", "workspace-restore"))
	onlyHistory, err := episodeStartGrants("", []string{"Workspace.Read=history:3"}, 50, true)
	if err != nil || len(onlyHistory) != 1 || onlyHistory[0].Scope != "history" || onlyHistory[0].Budget != 3 {
		t.Fatalf("explicit history grant: %v %v", onlyHistory, err)
	}
	checkTools("history only", onlyHistory, []string{"world-history"})
	onlyEpisode, _ := episodeStartGrants("", []string{"Workspace.Read=episode:3"}, 50, true)
	checkTools("episode only", onlyEpisode, []string{"episode-status", "workspace-diff", "world-status"})
	// Explicit grants are taken exactly, as session new takes them.
	only, _ := episodeStartGrants("", []string{"Workspace.Read=worktree:3"}, 50, true)
	if len(only) != 1 || strings.Join(allowedTools(only), ",") != "mcp__world__ailang-read,mcp__world__workspace-search,mcp__world__workspace-list,mcp__world__workspace-read-image,mcp__world__workspace-checkpoint-diff,mcp__world__workspace-git,mcp__world__episode-summary" {
		t.Fatalf("explicit grants = %v, tools %v", only, allowedTools(only))
	}
	onlyAppRuns, _ := episodeStartGrants("", []string{"Workspace.Read=app-runs:10"}, 50, true)
	if got := strings.Join(allowedTools(onlyAppRuns), ","); got != "mcp__world__app-run-list,mcp__world__app-run-read" {
		t.Fatalf("app-runs wildcard tools = %q, want app-run-list,app-run-read", got)
	}
	onlyDocparseRuns, _ := episodeStartGrants("", []string{"Workspace.Read=app-runs:docparse:5"}, 50, true)
	if got := strings.Join(allowedTools(onlyDocparseRuns), ","); got != "mcp__world__app-run-list,mcp__world__app-run-read" {
		t.Fatalf("app-runs:docparse tools = %q, want app-run-list,app-run-read", got)
	}
}

// worldToolAccess is the manifest's (tool, access requirement) table: effect, scope and
// cost, in manifest order.
func TestEpisodeToolEffectsMatchTheManifest(t *testing.T) {
	raw, err := os.ReadFile(filepath.Join("..", "..", "packages", "se-tools", "transitions.json"))
	if err != nil {
		t.Fatal(err)
	}
	var manifest []struct {
		ID     string `json:"id"`
		Access struct {
			Effect string `json:"effect"`
			Scope  string `json:"scope"`
			Cost   int64  `json:"cost"`
		} `json:"access"`
	}
	if err := json.Unmarshal(raw, &manifest); err != nil || len(manifest) == 0 {
		t.Fatalf("instrument failure: %v, %d transitions", err, len(manifest))
	}
	var want, got []string
	for _, d := range manifest {
		want = append(want, fmt.Sprintf("%s=%s/%s/%d", d.ID, d.Access.Effect, d.Access.Scope, d.Access.Cost))
	}
	for _, te := range worldToolAccess {
		got = append(got, fmt.Sprintf("%s=%s/%s/%d", te.tool, te.access.Effect, te.access.Scope, te.access.Cost))
	}
	if strings.Join(got, " ") != strings.Join(want, " ") {
		t.Fatalf("tool table %v\nmanifest   %v", got, want)
	}
}

// The row 274 demo regression: a session holding Ailang.Run but not Ailang.RunEnv or
// Ailang.RunNet (docparse-convert v1's grants) pre-approves ailang-run, as the daemon
// serves it; the broker still refuses Env and Net per call without their grants. A grant
// for another scope pre-approves nothing.
func TestAllowedToolsFollowTheAccessEffect(t *testing.T) {
	app := []broker.Capability{
		{Effect: broker.EffectWorkspaceRead, Scope: "worktree", Budget: 2000},
		{Effect: broker.EffectWorkspaceWrite, Scope: "worktree", Budget: 500},
		{Effect: broker.EffectAilangRun, Scope: "worktree", Budget: 500},
		{Effect: broker.EffectWorkspaceExec, Scope: "worktree", Budget: 100},
	}
	got := strings.Join(allowedTools(app), ",")
	want := "mcp__world__ailang-read,mcp__world__ailang-write,mcp__world__ailang-edit,mcp__world__ailang-run," +
		"mcp__world__workspace-exec,mcp__world__workspace-search,mcp__world__workspace-list,mcp__world__workspace-read-image," +
		"mcp__world__workspace-checkpoint-diff,mcp__world__workspace-git,mcp__world__episode-summary,mcp__world__workspace-checkpoint,mcp__world__workspace-restore"
	if got != want {
		t.Fatalf("docparse-convert v1 grants pre-approve\n %s\nwant\n %s", got, want)
	}
	other := []broker.Capability{{Effect: broker.EffectAilangRun, Scope: "/tmp", Budget: 5}}
	if tools := allowedTools(other); len(tools) != 0 {
		t.Fatalf("a grant for another scope pre-approved %v", tools)
	}
}

func stagedPackageToolNames(grants []broker.Capability) []string {
	snap := broker.NewCapabilitySnapshot(grants, 1)
	var names []string
	for _, row := range worldToolAccess {
		switch row.tool {
		case "ailang-write", "ailang-edit", "ailang-delete":
			row.access.Scope = "worktree-file"
		}
		if broker.Allows(snap, row.access).Allowed {
			names = append(names, row.tool)
		}
	}
	return names
}

func TestPackageWorkerExpectedNameTables(t *testing.T) {
	const scope = "package:packages/san"
	read := broker.Capability{Effect: "Workspace.Read", Scope: "worktree", Budget: 2, ExpiresAt: 10}
	write := broker.Capability{Effect: "Workspace.Write", Scope: scope, Budget: 2, ExpiresAt: 10}
	del := broker.Capability{Effect: "Workspace.Delete", Scope: scope, Budget: 2, ExpiresAt: 10}
	episode := broker.Capability{Effect: "Workspace.Read", Scope: "episode", Budget: 2, ExpiresAt: 10}
	for _, row := range []struct {
		grants []broker.Capability
		names  string
	}{
		{[]broker.Capability{read, write, del}, "ailang-read,ailang-write,ailang-edit,ailang-delete,workspace-search,workspace-list"},
		{[]broker.Capability{write}, "ailang-write,ailang-edit"},
		{[]broker.Capability{del}, "ailang-delete"},
		{[]broker.Capability{episode}, "episode-status,workspace-diff,world-status"},
	} {
		before := slices.Clone(row.grants)
		if got := strings.Join(stagedPackageToolNames(row.grants), ","); got != row.names || !slices.Equal(row.grants, before) {
			t.Errorf("staged access for %+v = %q, want %q and unchanged grants (%+v)", before, got, row.names, row.grants)
		}
	}
}

// D-189-2 A at the mint: session new --profile names the project and its
// digest on the y/N line, records both, and session list shows them.
// Control: a session minted without --profile is unbound everywhere.
func TestSessionNewProfileBindsAndNamesTheDigest(t *testing.T) {
	r := newEpisodeRun(t)
	p := writeTestProfile(t, r.profiles, "proj", "")
	now := time.Now().Unix()
	term := &promptTerm{in: strings.NewReader("y\n")}
	env := sessionEnv{openTerminal: func() (io.ReadWriteCloser, error) { return term, nil }, now: func() int64 { return now }}
	var stdout, stderr bytes.Buffer
	code := runSessionNew(r.f.args("ep1", "--grant", "Workspace.Exec=worktree:5", "--profile", "proj", "--exec-profiles-dir", r.profiles), &stdout, &stderr, env)
	if code != exitOK {
		t.Fatalf("rc %d %s", code, stderr.String())
	}
	if !strings.Contains(term.out.String(), "bound to exec profile proj "+p.Digest) {
		t.Fatalf("the y/N does not name the project and digest: %s", term.out.String())
	}
	// Control: an unbound mint for another episode.
	plain := &promptTerm{in: strings.NewReader("y\n")}
	env.openTerminal = func() (io.ReadWriteCloser, error) { return plain, nil }
	if code := runSessionNew(r.f.args("ep2", "--grant", "Workspace.Read=worktree:5"), &stdout, &stderr, env); code != exitOK {
		t.Fatalf("unbound: rc %d %s", code, stderr.String())
	}
	if strings.Contains(plain.out.String(), "exec profile") {
		t.Fatalf("an unbound y/N names a profile: %s", plain.out.String())
	}
	for _, row := range r.f.rows(t) {
		bound := row.Project == "proj" && row.ProfileDigest == p.Digest
		if bound != (row.EpisodeID == "ep1") || (row.EpisodeID == "ep2" && (row.Project != "" || row.ProfileDigest != "")) {
			t.Fatalf("row %+v", row)
		}
	}
	var out, errw bytes.Buffer
	if code := runSessionList([]string{"--db", r.f.db}, &out, &errw, testMintEnv("", now)); code != exitOK {
		t.Fatal(errw.String())
	}
	for _, line := range strings.Split(out.String(), "\n") {
		switch {
		case strings.Contains(line, " ep1 "):
			if !strings.Contains(line, "profile proj "+p.Digest) {
				t.Errorf("list does not show the binding: %q", line)
			}
		case strings.Contains(line, " ep2 "):
			if strings.Contains(line, "profile") {
				t.Errorf("list shows a binding for an unbound credential: %q", line)
			}
		}
	}
	out.Reset()
	if code := runSessionList([]string{"--db", r.f.db, "--json", "--episode", "ep1"}, &out, &errw, testMintEnv("", now)); code != exitOK {
		t.Fatal(errw.String())
	}
	var listing []sessionListing
	if err := json.Unmarshal(out.Bytes(), &listing); err != nil || len(listing) != 1 || listing[0].Project != "proj" || listing[0].ProfileDigest != p.Digest {
		t.Fatalf("json listing %s %v", out.String(), err)
	}
}

// A profile that is missing, does not parse or names another project, an
// episode already bound to other bytes, and no terminal at all: each refuses
// with nothing provisioned.
func TestSessionNewProfileRefusals(t *testing.T) {
	r := newEpisodeRun(t)
	writeTestProfile(t, r.profiles, "proj", "")
	if err := os.WriteFile(filepath.Join(r.profiles, "broken.json"), []byte(`{"profile": `), 0o600); err != nil {
		t.Fatal(err)
	}
	other := writeTestProfile(t, t.TempDir(), "other", "")
	raw, _ := json.Marshal(map[string]any{"profile": broker.ExecProfileVersion, "project": other.Project, "path": []string{"/bin"},
		"timeout_ms": 9000, "commands": map[string]any{"true": map[string]any{"argv": []string{"sh"}}}})
	if err := os.WriteFile(filepath.Join(r.profiles, "misnamed.json"), raw, 0o600); err != nil {
		t.Fatal(err)
	}
	for name, tc := range map[string]struct{ profile, want string }{
		"missing":  {"nope", "nope.json"},
		"broken":   {"broken", "broken.json"},
		"misnamed": {"misnamed", `declares project "other"`},
	} {
		t.Run(name, func(t *testing.T) {
			opened := false
			var stdout, stderr bytes.Buffer
			code := runSessionNew(r.f.args("ep1", "--grant", "Workspace.Exec=worktree:5", "--profile", tc.profile, "--exec-profiles-dir", r.profiles), &stdout, &stderr, spyEnv(&opened))
			if code != exitUsage || opened || !strings.Contains(stderr.String(), tc.want) {
				t.Fatalf("rc %d opened %v stderr %q, want %q", code, opened, stderr.String(), tc.want)
			}
			r.f.assertNothingProvisioned(t, "ep1")
		})
	}
	// No terminal with a good profile: the fence refuses (the grader's case).
	var stdout, stderr bytes.Buffer
	if code := runSessionNew(r.f.args("ep1", "--grant", "Workspace.Exec=worktree:5", "--profile", "proj", "--exec-profiles-dir", r.profiles), &stdout, &stderr, noTerminalEnv(1000)); code != exitUsage ||
		!strings.Contains(stderr.String(), "no controlling terminal") {
		t.Fatalf("no terminal: rc %d %s", code, stderr.String())
	}
	r.f.assertNothingProvisioned(t, "ep1")

	// One episode, one profile: once ep1 is bound, other bytes are refused
	// before the fence until the old credential is revoked.
	now := time.Now().Unix()
	if code := runSessionNew(r.f.args("ep1", "--grant", "Workspace.Exec=worktree:5", "--profile", "proj", "--exec-profiles-dir", r.profiles), &stdout, &stderr, testMintEnv("y\n", now)); code != exitOK {
		t.Fatalf("first bound mint: %s", stderr.String())
	}
	writeTestProfile(t, r.profiles, "proj", `, "root": "."`)
	opened := false
	stderr.Reset()
	code := runSessionNew([]string{"ep1", "--db", r.f.db, "--workspace-root", r.f.ws, "--grant", "Workspace.Exec=worktree:5", "--profile", "proj", "--exec-profiles-dir", r.profiles}, &stdout, &stderr, spyEnv(&opened))
	if code != exitUsage || opened || !strings.Contains(stderr.String(), "revoke it first") {
		t.Fatalf("re-mint over a live binding: rc %d opened %v %s", code, opened, stderr.String())
	}
}

// clockTerm advances the injected clock while the y/N is being read, as a review left
// open for hours does.
type clockTerm struct {
	promptTerm
	clock *int64
	wait  int64
}

func (c *clockTerm) Read(p []byte) (int, error) {
	*c.clock += c.wait
	c.wait = 0
	return c.promptTerm.Read(p)
}

// The row 274 demo regression (F2): a start review left open longer than the session
// lifetime mints a session that expires +ttl after the y, not after the review.
func TestEpisodeStartClockStartsAtTheConfirmation(t *testing.T) {
	r := newEpisodeRun(t)
	p := writeTestProfile(t, r.profiles, "proj", "")
	stubDaemon(t, matchingHealth(t, r.f, r.profiles, p), nil)
	reviewed := time.Now().Unix()
	clock := reviewed
	const waited = 13 * 3600 // the demo: reviewed 22:14, confirmed 11:07 the next day
	term := &clockTerm{promptTerm: promptTerm{in: strings.NewReader("y\n")}, clock: &clock, wait: waited}
	env := sessionEnv{openTerminal: func() (io.ReadWriteCloser, error) { return term, nil }, now: func() int64 { return clock }}
	var stdout, stderr bytes.Buffer
	code := runEpisodeStart(r.args("ep1", "--profile", "proj", "--ttl", "14400"), &stdout, &stderr, env)
	if code != exitOK {
		t.Fatalf("episode start rc %d\nstdout %s\nstderr %s", code, stdout.String(), stderr.String())
	}
	rows := r.f.rows(t)
	if len(rows) != 1 {
		t.Fatalf("rows = %+v", rows)
	}
	confirmed := reviewed + waited
	if got, want := rows[0].ExpiresAt, confirmed+14400; got != want {
		t.Fatalf("session expires at %d (%+ds from the y), want %d: +ttl from the confirmation, not the review", got, got-confirmed, want)
	}
	var grants []broker.Capability
	if err := json.Unmarshal([]byte(rows[0].GrantsJSON), &grants); err != nil || len(grants) == 0 {
		t.Fatalf("grants %q: %v", rows[0].GrantsJSON, err)
	}
	for _, g := range grants {
		if g.ExpiresAt != confirmed+14400 {
			t.Fatalf("grant %s expires at %d, want %d", g.Effect, g.ExpiresAt, confirmed+14400)
		}
	}
}

func TestAllowedToolsKeepSkillScopeDistinct(t *testing.T) {
	caps := []broker.Capability{{Effect: broker.EffectAilangDiscover, Scope: "worktree", Budget: 5}}
	if got := strings.Join(allowedTools(caps), ","); got != "mcp__world__builtins-search,mcp__world__examples-search" {
		t.Fatalf("default discovery allowedTools = %s", got)
	}
	caps[0].Scope = "skills"
	if got := strings.Join(allowedTools(caps), ","); got != "mcp__world__skill-list,mcp__world__skill-read" {
		t.Fatalf("skills discovery allowedTools = %s", got)
	}
}

func TestSessionNewExecLongWithoutProfileNotes(t *testing.T) {
	r := newEpisodeRun(t)
	var out, errOut bytes.Buffer
	code := runSessionNew(r.f.args("ep1", "--grant", "Workspace.ExecLong=worktree:1"), &out, &errOut, noTerminalEnv(1000))
	if code != exitUsage || !strings.Contains(errOut.String(), "Workspace.ExecLong requires --profile for long runs") ||
		!strings.Contains(errOut.String(), "no controlling terminal") {
		t.Fatalf("session new note: exit %d: %s", code, &errOut)
	}
	if entries, err := os.ReadDir(r.f.ws); err != nil || len(entries) != 0 || out.Len() != 0 {
		t.Fatalf("session without terminal changed workspace: %v %v %s", entries, err, &out)
	}
}
