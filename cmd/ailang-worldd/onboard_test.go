package main

import (
	"bytes"
	"encoding/json"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/sunholo-data/ailang-world/host/hashref"
	"github.com/sunholo-data/ailang-world/host/store"
)

// onboardFixture is setup's fixture (scratch HOME, in-memory releases, no
// network) and a process environment that finds nothing.
type onboardFixture struct {
	*setupFixture
	env onboardEnv
}

func newOnboardFixture(t *testing.T) *onboardFixture {
	t.Helper()
	f := &onboardFixture{setupFixture: newSetupFixture(t)}
	dir := t.TempDir()
	f.env = onboardEnv{exe: filepath.Join(dir, "ailang-worldd"), cwd: dir, path: "/nonexistent"}
	onboardExecutable(t, f.env.exe)
	return f
}

func onboardExecutable(t *testing.T, path string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte("#!/bin/sh\n"), 0o755); err != nil {
		t.Fatal(err)
	}
}

func (f *onboardFixture) json(t *testing.T, wantCode int, args ...string) onboardReport {
	t.Helper()
	var out, errw bytes.Buffer
	code := runOnboard(append([]string{"--json"}, args...), &out, &errw, f.env)
	if code != wantCode {
		t.Fatalf("onboard %q: exit %d, want %d\n%s%s", args, code, wantCode, out.String(), errw.String())
	}
	var r onboardReport
	if err := json.Unmarshal(out.Bytes(), &r); err != nil {
		t.Fatalf("not one JSON object: %v\n%s", err, out.String())
	}
	if r.Schema != "world/onboard/v1" || r.OK != (wantCode == exitOK) {
		t.Fatalf("schema %q ok %t", r.Schema, r.OK)
	}
	return r
}

func onboardIDs(steps []onboardStep) string {
	ids := []string{}
	for _, s := range steps {
		ids = append(ids, s.ID)
	}
	return strings.Join(ids, " ")
}

func onboardStepOf(t *testing.T, steps []onboardStep, id string) onboardStep {
	t.Helper()
	i := slices.IndexFunc(steps, func(s onboardStep) bool { return s.ID == id })
	if i < 0 {
		t.Fatalf("no step %q in %q", id, onboardIDs(steps))
	}
	return steps[i]
}

// seedWorldStore creates db with a transition registry head and/or a world head.
func seedWorldStore(t *testing.T, db string, registry, head bool) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(db), 0o700); err != nil {
		t.Fatal(err)
	}
	st, err := store.Open(db)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = st.Close() }()
	ctx := boundedTestContext(t)
	object := func(s string) store.Object {
		return store.Object{Hash: hashref.SumSHA256([]byte(s)), InterfaceHash: hashref.SumSHA256([]byte("test/seed")),
			SemanticID: "test/seed", Provenance: "onboard_test", Payload: []byte(s)}
	}
	if registry {
		o := object("registry")
		if err := st.PutObject(ctx, o); err != nil {
			t.Fatal(err)
		}
		if err := st.SetRegistryHead(ctx, store.TransitionRegistryV1, o.Hash); err != nil {
			t.Fatal(err)
		}
	}
	if head {
		o, entry := object("genesis"), hashref.SumSHA256([]byte("entry"))
		w := store.World{Ref: hashref.SumSHA256([]byte("world")), Revision: 0, StateRoot: o.Hash, LogHead: entry}
		if err := st.Commit(ctx, store.Commit{Objects: []store.Object{o}, NextWorld: w, Entry: store.LogEntry{Header: store.LogHeader{
			EntryIndex: 0, SemanticsEpoch: 1, TransitionFn: hashref.SumSHA256([]byte("fn")), Interpreter: hashref.SumSHA256([]byte("interp")),
			PrevEntryHash: hashref.SumSHA256([]byte("prev")), WrittenBy: "onboard_test"}, EntryHash: entry, TransitionRef: o.Hash}}); err != nil {
			t.Fatal(err)
		}
	}
}

// installedWorld records an installed service on a seeded store, with its credentials store.
func (f *onboardFixture) installedWorld(t *testing.T, registry, head bool) serviceRecord {
	t.Helper()
	r := pointerRecord(t, f.home, "127.0.0.1:7999")
	r.Credentials = filepath.Join(filepath.Dir(r.Store), "credentials.db")
	pointerSave(t, f.home, r)
	seedWorldStore(t, r.Store, registry, head)
	st, err := store.OpenCredentials(r.Credentials)
	if err != nil {
		t.Fatal(err)
	}
	if err := st.Close(); err != nil {
		t.Fatal(err)
	}
	return r
}

// serving holds the store's writer lock, as the daemon does.
func serving(t *testing.T, db string) {
	t.Helper()
	st, err := store.Open(db)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = st.Close() })
}

func TestOnboardDryRunListsEveryStepAndWritesNothing(t *testing.T) {
	f := newOnboardFixture(t)
	before := snapshot(t, f.home)
	r := f.json(t, exitOK, "--dry-run")
	if after := snapshot(t, f.home); !before.equal(after) {
		t.Fatalf("a dry run wrote under HOME: %v", after.names)
	}
	if n := f.src.Requests(); n != 0 {
		t.Fatalf("a dry run made %d requests", n)
	}
	if !r.DryRun || onboardIDs(r.Steps) != "transitions genesis service runner approver surface" {
		t.Fatalf("dry_run %t steps %q", r.DryRun, onboardIDs(r.Steps))
	}
	db, pin := filepath.Join(f.home, ".ailang", "world", "world.db"), filepath.Join(f.home, ".pinned-ailang", "ailang")
	for id, want := range map[string]string{
		"transitions": "world-publish transitions --store " + db + " --manifest packages/se-tools/transitions.json --ailang-bin " + pin,
		"genesis":     "world-publish genesis --store " + db + " --ailang-bin " + pin,
		"service":     f.env.exe + " service install",
		"runner":      "ailang-worldd service runner init && ailang-worldd service runner install --config ~/.ailang-world/runner.json",
		"approver":    "ailang-worldd approver enroll --name laptop --format webauthn --origin http://localhost:7644",
	} {
		if got := onboardStepOf(t, r.Steps, id).Commands; len(got) == 0 || got[0] != want {
			t.Errorf("%s: %q, want first %q", id, got, want)
		}
	}
	if s := onboardStepOf(t, r.Steps, "surface"); !strings.Contains(s.Title, "http://localhost:7644/surface#setup") || !strings.Contains(s.Title, "Apps recommended") {
		t.Errorf("surface: %q", s.Title)
	}
	if got := onboardStepOf(t, r.Shell, "path").Commands; !slices.Equal(got, []string{`export PATH="$HOME/.ailang-world/bin:$PATH"`}) {
		t.Errorf("PATH line %q", got)
	}
}

func TestOnboardPreparesOnceAndPrintsTheChecklist(t *testing.T) {
	f := newOnboardFixture(t)
	var out, errw bytes.Buffer
	if code := runOnboard(nil, &out, &errw, f.env); code != exitOK {
		t.Fatalf("exit %d\n%s%s", code, out.String(), errw.String())
	}
	for _, p := range []string{".pinned-ailang/ailang", ".pinned-ailang-tools/" + toolRelease() + "/ailang", ".ailang/world", ".ailang/world-ws",
		".ailang-world/hosts/bin/claude-world", ".ailang-world/hosts/bin/codex-world", ".ailang-world/hosts/bin/pi-world"} {
		if _, err := os.Stat(filepath.Join(f.home, p)); err != nil {
			t.Errorf("not prepared: %v", err)
		}
	}
	pointerContains(t, out.String(), "  1. Publish the World tools", "  2. Commit the genesis world", "  3. Install and start the World service",
		"  4. Install and start the operator runner", "  5. Enrol a passkey", "  6. Open http://localhost:7644/surface#setup")
	if strings.Contains(out.String(), "next (the attended steps") {
		t.Errorf("setup's own next-steps text was printed too:\n%s", out.String())
	}
	if _, err := os.Stat(filepath.Join(f.home, ".ailang", "world", "world.db")); err == nil {
		t.Error("onboard created the store")
	}
	requests, before := f.src.Requests(), snapshot(t, f.home)
	r := f.json(t, exitOK)
	if f.src.Requests() != requests || !before.equal(snapshot(t, f.home)) || len(r.Warnings) != 1 { // Codex's log-in note
		t.Fatalf("a second run was not a no-op: %d requests, warnings %q", f.src.Requests()-requests, r.Warnings)
	}
}

func TestOnboardFinishedMachineHasOnlyTheSetupPageLeft(t *testing.T) {
	f := newOnboardFixture(t)
	rec := f.installedWorld(t, true, true)
	seedApprover(t, rec.Credentials, "laptop", fixtureKeyOf(t, "ed25519.pub"), 100)
	rp := serviceEnv{paths: homeServicePaths(f.home)}.runnerPaths()
	pointerWrite(t, rp.Record, []byte("{}"))
	pointerWrite(t, rp.Plist, []byte("plist"))
	serving(t, rec.Store)
	r := f.json(t, exitOK)
	if r.Store != rec.Store || onboardIDs(r.Steps) != "surface" || !strings.Contains(r.Steps[0].Title, "http://localhost:7999/surface#setup") {
		t.Fatalf("store %s, steps %+v", r.Store, r.Steps)
	}
}

func TestOnboardPublishStepsStopAndRestartARunningService(t *testing.T) {
	for _, tc := range []struct {
		name           string
		registry, head bool
		serving        bool
		ids            string
		first          string // the first publish step, which must stop a running service
	}{
		{"both, serving", false, false, true, "transitions genesis service", "transitions"},
		{"genesis, serving", true, false, true, "genesis service", "genesis"},
		{"transitions, stopped", false, true, false, "transitions service", "transitions"},
		{"none, stopped", true, true, false, "service", ""},
		{"none, serving", true, true, true, "", ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			f := newOnboardFixture(t)
			rec := f.installedWorld(t, tc.registry, tc.head)
			if tc.serving {
				serving(t, rec.Store)
			}
			r := f.json(t, exitOK, "--dry-run")
			if want := strings.TrimSpace(tc.ids + " runner approver surface"); onboardIDs(r.Steps) != want {
				t.Fatalf("steps %q, want %q", onboardIDs(r.Steps), want)
			}
			stops := 0
			for _, s := range r.Steps {
				for i, c := range s.Commands {
					if c == "ailang-worldd service stop" {
						stops++
						if s.ID != tc.first || i != 0 {
							t.Errorf("service stop is command %d of %s", i, s.ID)
						}
					}
				}
			}
			if want := tc.serving && tc.first != ""; (stops == 1) != want {
				t.Errorf("%d service stop lines, want one: %t", stops, want)
			}
			if strings.Contains(tc.ids, "service") {
				if got := onboardStepOf(t, r.Steps, "service").Commands; !slices.Equal(got, []string{"ailang-worldd service start"}) {
					t.Errorf("service: %q", got)
				}
			}
		})
	}
}

// Only active approvers count, and a revoked name can never be enrolled again.
func TestOnboardRevokedApproverNeedsANewName(t *testing.T) {
	f := newOnboardFixture(t)
	rec := f.installedWorld(t, true, true)
	seedApprover(t, rec.Credentials, "laptop", fixtureKeyOf(t, "ed25519.pub"), 100)
	revokeSeeded(t, rec.Credentials, "laptop", 200)
	r := f.json(t, exitOK, "--dry-run")
	if got := onboardStepOf(t, r.Steps, "approver").Commands[0]; !strings.Contains(got, "--name laptop-2 ") {
		t.Fatalf("approver: %q", got)
	}
}

func TestOnboardFindsWorldPublishPathAndManifest(t *testing.T) {
	f := newOnboardFixture(t)
	bin := filepath.Join(f.home, ".ailang-world", "bin")
	beside := filepath.Join(filepath.Dir(f.env.exe), "world-publish")
	onboardExecutable(t, beside)
	release := filepath.Dir(f.env.exe)
	pointerWrite(t, filepath.Join(release, "packages", "se-tools", "transitions.json"), []byte("[]"))

	r := f.json(t, exitOK, "--dry-run")
	// The fixture's binary may sit behind a symlinked temporary directory.
	real, err := filepath.EvalSymlinks(beside)
	if err != nil {
		t.Fatal(err)
	}
	if got, want := onboardStepOf(t, r.Shell, "world-publish").Commands[0], "install -m 0755 "+real+" "+filepath.Join(bin, "world-publish"); !strings.HasSuffix(got, want) {
		t.Errorf("install line %q, want %q", got, want)
	}
	if got := onboardStepOf(t, r.Steps, "transitions").Commands[0]; !strings.HasPrefix(got, "world-publish transitions ") {
		t.Errorf("from the manifest's own root: %q", got)
	}

	f.env.cwd = f.home
	onboardExecutable(t, filepath.Join(bin, "world-publish"))
	f.env.path = "/nonexistent" + string(os.PathListSeparator) + bin
	r = f.json(t, exitOK, "--dry-run")
	if len(r.Shell) != 0 {
		t.Errorf("shell lines for a ready PATH: %+v", r.Shell)
	}
	if got := onboardStepOf(t, r.Steps, "transitions").Commands[0]; !strings.HasPrefix(got, "(cd ") || !strings.Contains(got, " && world-publish transitions ") {
		t.Errorf("from elsewhere: %q", got)
	}
}

// service install refuses a symlinked source, which is what Homebrew puts on PATH.
func TestOnboardNamesTheRealBinaryBehindASymlink(t *testing.T) {
	f := newOnboardFixture(t)
	real, err := filepath.EvalSymlinks(f.env.exe)
	if err != nil {
		t.Fatal(err)
	}
	link := filepath.Join(t.TempDir(), "ailang-worldd")
	if err := os.Symlink(real, link); err != nil {
		t.Fatal(err)
	}
	f.env.exe, f.env.path = link, filepath.Dir(link)
	r := f.json(t, exitOK, "--dry-run")
	if got, want := onboardStepOf(t, r.Steps, "service").Commands[0], "ailang-worldd service install --binary "+real; got != want {
		t.Fatalf("service: %q, want %q", got, want)
	}
}

func TestOnboardKeepsAChangedLauncher(t *testing.T) {
	f := newOnboardFixture(t)
	f.json(t, exitOK)
	launcher := filepath.Join(f.home, ".ailang-world", "hosts", "bin", "claude-world")
	if err := os.WriteFile(launcher, []byte("edited"), 0o700); err != nil {
		t.Fatal(err)
	}
	for _, args := range [][]string{nil, {"--dry-run"}} {
		r := f.json(t, exitOK, args...)
		if !strings.Contains(strings.Join(r.Warnings, "\n"), "ailang-worldd hosts init --replace") || len(r.Steps) != 6 {
			t.Errorf("%q: warnings %q, %d steps", args, r.Warnings, len(r.Steps))
		}
	}
	if got, _ := os.ReadFile(launcher); string(got) != "edited" {
		t.Fatalf("the edited launcher was overwritten: %q", got)
	}
}

func TestOnboardRefusesAMismatchingPin(t *testing.T) {
	f := newOnboardFixture(t)
	pin := filepath.Join(f.home, ".pinned-ailang", "ailang")
	pointerWrite(t, pin, []byte("some other ailang"))
	if r := f.json(t, exitUsage, "--dry-run"); r.Prepared[0].Status != "refused" {
		t.Errorf("dry run: %+v", r.Prepared[0])
	}
	if r := f.json(t, exitUsage); !strings.Contains(r.Error, "--replace") || len(r.Steps) != 0 {
		t.Errorf("error %q, steps %q", r.Error, onboardIDs(r.Steps))
	}
	if got, _ := os.ReadFile(pin); string(got) != "some other ailang" {
		t.Fatal("a refused run changed the pin")
	}
	if r := f.json(t, exitOK, "--replace"); r.Prepared[0].Status != "ok" {
		t.Errorf("--replace: %+v", r.Prepared[0])
	}
}

func TestOnboardUnreadableStoreIsReportedNotGuessed(t *testing.T) {
	f := newOnboardFixture(t)
	pointerWrite(t, filepath.Join(f.home, ".ailang", "world", "world.db"), []byte("not a database, and long enough to be read as a header"))
	r := f.json(t, exitOK, "--dry-run")
	if !strings.Contains(strings.Join(r.Warnings, "\n"), "cannot read the store") || strings.Contains(onboardIDs(r.Steps), "genesis") {
		t.Fatalf("warnings %q, steps %q", r.Warnings, onboardIDs(r.Steps))
	}
}

func TestOnboardLinuxServesInTheForeground(t *testing.T) {
	f := newOnboardFixture(t)
	for _, p := range pinTable {
		p.Platform = "linux/amd64"
		pinTable = append(pinTable, p)
	}
	setupPlatform = "linux/amd64" // newSetupFixture restores both
	r := f.json(t, exitOK, "--dry-run")
	if onboardIDs(r.Steps) != "transitions genesis service approver surface" {
		t.Fatalf("steps %q", onboardIDs(r.Steps))
	}
	if got := onboardStepOf(t, r.Steps, "service").Commands[0]; !strings.HasPrefix(got, f.env.exe+" serve --db ") {
		t.Fatalf("service: %q", got)
	}
}

func TestOnboardRefusals(t *testing.T) {
	f := newOnboardFixture(t)
	before := snapshot(t, f.home)
	for _, tc := range []struct {
		name string
		key  string
		argv []string
		code int
	}{
		{"registry key", "secret", []string{"onboard"}, exitFatal},
		{"addr", "", []string{"--addr", "http://127.0.0.1:7644", "onboard"}, exitUsage},
		{"argument", "", []string{"onboard", "now"}, exitUsage},
		{"store inside the workspace root", "", []string{"onboard", "--workspace-root", filepath.Join(f.home, "ws"), "--db", filepath.Join(f.home, "ws", "s", "world.db")}, exitUsage},
	} {
		t.Setenv("AILANG_REGISTRY_API_KEY", tc.key)
		var out, errw bytes.Buffer
		if code := run(tc.argv, &out, &errw); code != tc.code || errw.Len() == 0 {
			t.Errorf("%s: exit %d, want %d (%s)", tc.name, code, tc.code, errw.String())
		}
	}
	if !before.equal(snapshot(t, f.home)) || f.src.Requests() != 0 {
		t.Fatal("a refused onboard wrote or fetched something")
	}
}

// service install's review points at world-publish only when the store needs it.
func TestServiceInstallPublishReminder(t *testing.T) {
	for _, tc := range []struct {
		name                 string
		seed, registry, head bool
		want                 bool
	}{
		{"no store", false, false, false, true},
		{"empty", true, false, false, true},
		{"no head", true, true, false, true},
		{"no registry", true, false, true, true},
		{"populated", true, true, true, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			f := newServiceFixture(t)
			if tc.seed {
				seedWorldStore(t, f.db, tc.registry, tc.head)
			}
			term := &upgradeTerm{r: strings.NewReader("n\n")}
			f.env.terminal.openTerminal = func() (io.ReadWriteCloser, error) { return term, nil }
			if code, msg := f.run(f.args...); code != 1 || !strings.Contains(msg, "aborted (not confirmed)") {
				t.Fatalf("%d %s", code, msg)
			}
			if got := strings.Contains(term.String(), "Publish transitions with"); got != tc.want {
				t.Errorf("reminder printed: %t, want %t\n%s", got, tc.want, term.String())
			}
			if !strings.HasSuffix(term.String(), "\nProceed? [y/N] ") {
				t.Errorf("the prompt is not the last line:\n%s", term.String())
			}
		})
	}
}

func TestOnboardDocparseConnector(t *testing.T) {
	f := newOnboardFixture(t)
	dest := filepath.Join(f.home, ".ailang-world", "connectors", "docparse.connector.json")

	// Dry run reports would-prepare and writes nothing.
	dry := f.json(t, exitOK, "--dry-run")
	if _, err := os.Stat(dest); !os.IsNotExist(err) {
		t.Fatalf("dry-run created %s: %v", dest, err)
	}
	foundDry := false
	for _, it := range dry.Prepared {
		if it.Name == "docparse MCP" && it.Status == "would-prepare" {
			foundDry = true
		}
	}
	if !foundDry {
		t.Fatalf("dry-run missing docparse MCP would-prepare: %+v", dry.Prepared)
	}

	// Real onboard writes docparse.connector.json (0600) cleanly.
	r := f.json(t, exitOK)
	raw, err := os.ReadFile(dest)
	if err != nil {
		t.Fatalf("expected %s to be written: %v", dest, err)
	}
	if !strings.Contains(string(raw), `"transport": "docparse"`) {
		t.Fatalf("unexpected docparse manifest: %s", raw)
	}
	foundOK := false
	for _, it := range r.Prepared {
		if it.Name == "docparse MCP" && it.Status == "ok" {
			foundOK = true
		}
	}
	if !foundOK {
		t.Fatalf("onboard missing docparse MCP ok: %+v", r.Prepared)
	}

	// Operator edits to docparse.connector.json are never overwritten.
	custom := []byte(`{"schema":"world/connector/v1","name":"docparse","transport":"docparse","timeout_ms":45000,"tools":{}}`)
	if err := os.WriteFile(dest, custom, 0o600); err != nil {
		t.Fatal(err)
	}
	r2 := f.json(t, exitOK)
	after, err := os.ReadFile(dest)
	if err != nil || !bytes.Equal(after, custom) {
		t.Fatalf("operator edit overwritten: %s %v", after, err)
	}
	foundKept := false
	for _, it := range r2.Prepared {
		if it.Name == "docparse MCP" && it.Status == "kept" {
			foundKept = true
		}
	}
	if !foundKept {
		t.Fatalf("expected docparse MCP kept: %+v", r2.Prepared)
	}
}
