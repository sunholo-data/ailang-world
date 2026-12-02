package main

import (
	"bufio"
	"bytes"
	"context"
	"io"
	"os"
	"path/filepath"
	"reflect"
	"regexp"
	"strings"
	"testing"
	"time"

	"github.com/sunholo-data/ailang-world/host/broker"
	"github.com/sunholo-data/ailang-world/host/daemon"
	"github.com/sunholo-data/ailang-world/host/workbench"
)

// TestMain removes the registry credential from this package's test process.
//
// It is not a convenience. run() now REFUSES to start when the credential is
// ambient (Decision 4), and the credential IS ambient in the mission
// operator's shell — so without this every test below would pass in CI and
// fail locally, which is the worst possible property for a gate. Unsetting it
// here makes the suite host-independent and leaves the ambient behaviour to
// the one test that sets it deliberately,
// TestRunRefusesAnAmbientRegistryCredential.
func TestMain(m *testing.M) {
	if err := os.Unsetenv(broker.RegistryCredentialVariable); err != nil {
		panic(err)
	}
	// Row 138: an operator's ambient WORLD_SESSION would silently become the
	// session of every call/tools/commit test below.
	if err := os.Unsetenv(sessionEnvVar); err != nil {
		panic(err)
	}
	if len(os.Args) == 3 && os.Args[1] == "operator-herdr-worker" {
		os.Exit(runLiveHerdrTestWorker(os.Args[2]))
	}
	os.Exit(m.Run())
}

// TestRunRefusesAnAmbientRegistryCredential is MUT-SM-AMBIENT-KEY's gate and
// its mandatory negative control: the SAME invocation, differing only in the
// environment. Identical outcomes in both arms would mean the check never read
// the environment.
//
// The invocation is `serve` (no --db), not `help` as it was until 2026-10-06:
// help is now deliberately exempt (TestHelpIsNeverBlockedByTheRegistryKeyGuard),
// so it can no longer show the refusal. `serve` with no flags is the verb the
// guard exists for, and its key-absent outcome (usage, "--db is required") is
// distinguishable from the refusal (fatal).
func TestRunRefusesAnAmbientRegistryCredential(t *testing.T) {
	const sentinel = "worldd-ambient-sentinel-not-a-real-key"

	t.Setenv(broker.RegistryCredentialVariable, sentinel)
	var stdout, stderr bytes.Buffer
	if got := run([]string{"serve"}, &stdout, &stderr); got != exitFatal {
		t.Fatalf("ambient arm exit = %d, want %d (fatal)", got, exitFatal)
	}
	if !strings.Contains(stderr.String(), broker.RegistryCredentialVariable) {
		t.Errorf("refusal %q does not name the variable", stderr.String())
	}
	if strings.Contains(stderr.String(), sentinel) || strings.Contains(stdout.String(), sentinel) {
		t.Fatal("the startup refusal printed the credential value")
	}

	// NEGATIVE CONTROL: same args, same streams, variable absent.
	t.Setenv(broker.RegistryCredentialVariable, "")
	stdout.Reset()
	stderr.Reset()
	if got := run([]string{"serve"}, &stdout, &stderr); got != exitUsage {
		t.Fatalf("NEGATIVE CONTROL failed: absent-variable arm exit = %d, want %d; "+
			"the same outcome in both arms means the check never read the environment",
			got, exitUsage)
	}
}

// TestRunExitCodes pins Decision 5's exit-code contract and the flag-placement
// rule. Each case asserts the CODE, not merely "an error happened", because the
// exit code is the whole machine-readable surface of a CLI.
func TestRunExitCodes(t *testing.T) {
	db := filepath.Join(t.TempDir(), "world.db")

	cases := []struct {
		name string
		args []string
		want int
	}{
		// --addr is a GLOBAL CLIENT flag. Accepting it on serve would silently
		// ignore an operator's intent, so it is a usage error.
		{"addr is not a serve flag", []string{"--addr", "http://127.0.0.1:1", "serve", "--db", db}, exitUsage},
		{"serve rejects --addr as a serve flag", []string{"serve", "--addr", "http://127.0.0.1:1", "--db", db}, exitUsage},
		{"serve requires --db", []string{"serve"}, exitUsage},
		{"serve rejects a malformed --bind", []string{"serve", "--db", db, "--bind", "not-a-hostport"}, exitUsage},
		{"no arguments", nil, exitUsage},
		{"unknown verb", []string{"nope"}, exitUsage},
		{"help", []string{"help"}, exitOK},
		// A non-loopback bind is a FATAL startup refusal, not a usage error:
		// the flags were well-formed, the policy refused.
		{"non-loopback bind is fatal", []string{"serve", "--db", db, "--bind", "0.0.0.0:0"}, exitFatal},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			var stdout, stderr bytes.Buffer
			if got := run(c.args, &stdout, &stderr); got != c.want {
				t.Fatalf("run(%q) = %d, want %d (stderr: %s)", c.args, got, c.want, stderr.String())
			}
		})
	}
}

// TestClientVerbsAgainstLiveDaemon drives the health and head verbs against a
// real in-process daemon on an ephemeral loopback port, asserting the printed
// CONTENT and the exit codes — a verb that printed nothing and returned 0 would
// fail. It also exercises the --addr global flag end to end.
func TestClientVerbsAgainstLiveDaemon(t *testing.T) {
	dbPath := filepath.Join(t.TempDir(), "world.db")
	cfg := daemon.Config{DBPath: dbPath, BindHost: daemon.DefaultBindHost, BindPort: 0}

	pr, pw := io.Pipe()
	ctx, cancel := context.WithCancel(boundedTestContext(t))
	defer cancel()
	ran := make(chan error, 1)
	go func() {
		err := daemon.Run(ctx, cfg, pw)
		_ = pw.Close()
		ran <- err
	}()

	line, err := bufio.NewReader(pr).ReadString('\n')
	if err != nil {
		t.Fatalf("read listen announcement: %v", err)
	}
	url := strings.TrimSpace(strings.TrimPrefix(line, daemon.ListenAnnouncePrefix))

	// health: exit 0 and the daemon's own facts on stdout.
	var stdout, stderr bytes.Buffer
	if code := run([]string{"--addr", url, "health"}, &stdout, &stderr); code != exitOK {
		t.Fatalf("health exit = %d, want %d (stderr: %s)", code, exitOK, stderr.String())
	}
	if !strings.Contains(stdout.String(), dbPath) {
		t.Fatalf("health stdout = %q, want it to carry the db path %q", stdout.String(), dbPath)
	}
	if !strings.Contains(stdout.String(), `"daemon_version"`) {
		t.Fatalf("health stdout = %q, want a daemon_version field", stdout.String())
	}

	// head: no head has been selected yet, so the daemon answers 404 and the
	// client reports a client error (exit 1) rather than a false success.
	stdout.Reset()
	stderr.Reset()
	if code := run([]string{"--addr", url, "head"}, &stdout, &stderr); code != exitUsage {
		t.Fatalf("head exit = %d, want %d (stdout %q stderr %q)", code, exitUsage, stdout.String(), stderr.String())
	}
	if !strings.Contains(stderr.String(), "404") {
		t.Fatalf("head stderr = %q, want it to report the 404 status", stderr.String())
	}

	cancel()
	select {
	case err := <-ran:
		if err != nil {
			t.Fatalf("daemon.Run returned %v, want a clean shutdown", err)
		}
	case <-time.After(30 * time.Second):
		t.Fatal("daemon.Run did not return after cancellation")
	}
}

// TestClientCallIsBounded proves the D7 client deadline is real and injectable:
// the client dials a port nothing is listening on with a tiny timeout and must
// return an error quickly rather than hang. The injectable field is what lets
// M2.C's deadline test run in milliseconds instead of 30 s.
func TestClientCallIsBounded(t *testing.T) {
	c := newClient("http://127.0.0.1:1")
	if c.timeout != daemon.DefaultClientTimeout {
		t.Fatalf("newClient timeout = %s, want the D7 default %s", c.timeout, daemon.DefaultClientTimeout)
	}
	c.timeout = 100 * time.Millisecond

	start := time.Now()
	_, _, err := c.get("/v1/health")
	elapsed := time.Since(start)

	if err == nil {
		t.Fatal("client call to a dead port returned no error")
	}
	if elapsed > 10*time.Second {
		t.Fatalf("client call took %s — it is not bounded by the injected deadline", elapsed)
	}
}

func TestServeWorkbenchStillFlag(t *testing.T) {
	var stdout, stderr bytes.Buffer
	if code := run([]string{"serve", "--help"}, &stdout, &stderr); code != exitOK {
		t.Fatalf("serve help: exit %d, stderr %q", code, stderr.String())
	}
	if !regexp.MustCompile(`(?m)^\s+--workbench-still\b`).MatchString(stdout.String() + stderr.String()) {
		t.Fatal("serve help lacks --workbench-still")
	}
	got := captureServeConfig(t)
	for _, explicit := range []bool{false, true} {
		stdout.Reset()
		stderr.Reset()
		args := []string{"serve", "--db", filepath.Join(t.TempDir(), "world.db")}
		if explicit {
			args = append(args, "--workbench-still")
		}
		if code := run(args, &stdout, &stderr); code != exitOK {
			t.Fatalf("serve explicit=%v: exit %d, stderr %q", explicit, code, stderr.String())
		}
		var body bytes.Buffer
		if err := workbench.Render(&body, workbench.Page{Still: got.WorkbenchStill}); err != nil {
			t.Fatal(err)
		}
		if !explicit && strings.Count(body.String(), `<script src="/workbench/live.js" defer></script>`) != 1 {
			t.Fatal("default configuration must emit exactly one live script")
		}
		if got.WorkbenchStill != explicit {
			t.Fatalf("WorkbenchStill = %v, want %v", got.WorkbenchStill, explicit)
		}
		if explicit && strings.Count(body.String(), "<script") != 0 {
			t.Fatal("explicit still configuration must emit zero scripts")
		}
	}
	stdout.Reset()
	stderr.Reset()
	if code := run([]string{"serve", "--db", "/x/world.db", "--workbench-still=notabool"}, &stdout, &stderr); code != exitUsage || !strings.Contains(stderr.String(), "notabool") {
		t.Fatalf("invalid bool: exit %d, stderr %q; want usage refusal", code, stderr.String())
	}
}

// Row 134 M4b: `serve --help` documents --workspace-root/--tool-ailang-bin,
// and serve passes them to the daemon: a workspace root holding the store is
// refused at startup (AC4.5) with the fatal exit code.
func TestServeWorkspaceFlags(t *testing.T) {
	var stdout, stderr bytes.Buffer
	if got := run([]string{"help"}, &stdout, &stderr); got != exitOK {
		t.Fatalf("help exit = %d", got)
	}
	for _, flag := range []string{"--workspace-root <dir>", "--tool-ailang-bin <path>", daemon.ToolBinaryRelease} {
		if !strings.Contains(stdout.String(), flag) {
			t.Errorf("serve --help lacks %q", flag)
		}
	}
	dir := t.TempDir()
	stdout.Reset()
	stderr.Reset()
	// The absent --ailang-bin guarantees a later startup failure, so a serve
	// that skipped the workspace check fails (with the wrong message) instead
	// of serving forever.
	got := run([]string{"serve", "--db", filepath.Join(dir, "world.db"), "--bind", "127.0.0.1:0", "--workspace-root", dir,
		"--ailang-bin", filepath.Join(dir, "absent-interpreter")}, &stdout, &stderr)
	if got != exitFatal || !strings.Contains(stderr.String(), "the workspace root is refused") {
		t.Fatalf("serve with the store inside --workspace-root: exit %d, stderr %q; want %d and the AC4.5 refusal", got, stderr.String(), exitFatal)
	}
}

// TestServeProofFlags pins the row-105 serve flags: the help text, the real
// startup refusal without --ailang-bin, the Config wiring, the unset default,
// and the refusal of an empty identity.
func TestServeProofFlags(t *testing.T) {
	var stdout, stderr bytes.Buffer
	if got := run([]string{"serve", "--help"}, &stdout, &stderr); got != 0 {
		t.Fatalf("serve --help: exit %d, stderr %q", got, stderr.String())
	}
	flags := stdout.String() + stderr.String()
	if i := strings.Index(flags, "serve flags:"); i >= 0 {
		flags = flags[i:]
	}
	for _, re := range []string{`(?m)^\s+--proof-key-file\b`, `(?m)^\s+--proof-required-identity\b`} {
		if !regexp.MustCompile(re).MatchString(flags) {
			t.Errorf("serve --help lacks a flag matching %s", re)
		}
	}

	dir := t.TempDir()
	key := filepath.Join(dir, "proof.key")
	if err := os.WriteFile(key, []byte(strings.Repeat("K", 32)), 0o600); err != nil {
		t.Fatalf("write key: %v", err)
	}
	stdout.Reset()
	stderr.Reset()
	// No --ailang-bin: New refuses at StageConfig before Listen, so no socket binds.
	if got := run([]string{"serve", "--db", filepath.Join(dir, "world.db"), "--bind", "127.0.0.1:0",
		"--proof-key-file", key, "--proof-required-identity", "world/types.ail"}, &stdout, &stderr); got != exitFatal ||
		!strings.Contains(stderr.String(), "the workbench grade validator needs the pinned interpreter; --ailang-bin is unset") {
		t.Fatalf("proof key without --ailang-bin: exit %d, stderr %q; want %d and the pinned-interpreter refusal", got, stderr.String(), exitFatal)
	}

	got := captureServeConfig(t)
	stdout.Reset()
	stderr.Reset()
	if code := run([]string{"serve", "--db", "/x/world.db", "--proof-key-file", "/k/proof.key",
		"--proof-required-identity", "a", "--proof-required-identity", "b"}, &stdout, &stderr); code != 0 {
		t.Fatalf("serve with proof flags: exit %d, stderr %q", code, stderr.String())
	}
	if got.ProofKeyFile != "/k/proof.key" || !reflect.DeepEqual(got.ProofRequiredIdentities, []string{"a", "b"}) {
		t.Fatalf("wiring: ProofKeyFile %q, ProofRequiredIdentities %#v; want %q and [a b]", got.ProofKeyFile, got.ProofRequiredIdentities, "/k/proof.key")
	}

	*got = daemon.Config{}
	if code := run([]string{"serve", "--db", "/x/world.db"}, &stdout, &stderr); code != 0 {
		t.Fatalf("serve without proof flags: exit %d, stderr %q", code, stderr.String())
	}
	if got.ProofKeyFile != "" || got.ProofRequiredIdentities != nil {
		t.Fatalf("unset: ProofKeyFile %q, ProofRequiredIdentities %#v; want empty and nil", got.ProofKeyFile, got.ProofRequiredIdentities)
	}

	stdout.Reset()
	stderr.Reset()
	if code := run([]string{"serve", "--db", "/x/world.db", "--proof-required-identity", ""}, &stdout, &stderr); code != exitUsage ||
		!strings.Contains(stderr.String(), "is empty") {
		t.Fatalf("empty identity: exit %d, stderr %q; want %d and %q", code, stderr.String(), exitUsage, "is empty")
	}
}
