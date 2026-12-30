package broker

// Row 140 M3 (w-workspace-exec-toolchain-effect §4.6, §6 AC3.1, §7): the
// startup probe against srt SHIMS, a fake @anthropic-ai/sandbox-runtime whose
// cli.js World's own node runs. The pass-through shim runs the command
// UNSANDBOXED (M0's control, out/macos-passthrough-control.txt), so every
// confinement arm must fail by name; the no-op shim runs nothing
// (MUT-PROBE-SKIPPED); the zero shim reports every death as 0 (srt's own
// TERM -> 0 hazard, V11). These tests need a real node (the probe client is
// World's node) and skip, by name, only when none is found.

import (
	"bufio"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"syscall"
	"testing"
	"time"
)

// shimCLIs are the cli.js bodies of the srt shims. Each takes srt's launch
// line (--settings S -- argv…) exactly as World passes it.
var shimCLIs = map[string]string{
	"passthrough": `const {spawnSync}=require('child_process');const os=require('os');
const a=process.argv.slice(2);
if(a[0]!=='--settings'||a[2]!=='--'){console.error('SHIM: bad launch '+JSON.stringify(a));process.exit(99)}
const r=spawnSync(a[3],a.slice(4),{stdio:'inherit'});
if(r.error){console.error('SHIM: '+r.error.code);process.exit(127)}
process.exit(r.status===null?128+os.constants.signals[r.signal]:r.status);
`,
	"noop": "process.exit(0);\n",
	"zero": `const {spawnSync}=require('child_process');
const a=process.argv.slice(2);
spawnSync(a[3],a.slice(4),{stdio:'inherit'});
process.exit(0);
`,
}

// probeNode is the real node the probe client and the shims run on.
func probeNode(t *testing.T) string {
	t.Helper()
	node := os.Getenv(execNodeEnv)
	if node == "" {
		var err error
		if node, err = exec.LookPath("node"); err != nil {
			t.Skipf("SKIP %s: node absent: %s is unset and no node is on PATH (the probe client is World's node)", t.Name(), execNodeEnv)
		}
	}
	real, err := filepath.EvalSymlinks(node)
	if err != nil {
		t.Fatal(err)
	}
	abs, err := filepath.Abs(real)
	if err != nil {
		t.Fatal(err)
	}
	return abs
}

// shimSrtTree is a node_modules holding a fake srt of the given kind.
func shimSrtTree(t *testing.T, kind string) string {
	t.Helper()
	cli, ok := shimCLIs[kind]
	if !ok {
		t.Fatalf("no shim %q", kind)
	}
	return fakeSrtTree(t, "0.0.0-test", cli) // fakePin reads 0.0.0-test
}

type probeFixture struct {
	paths   ExecHostPaths
	sandbox *ExecSandbox
	profile *ExecProfile
	node    string
}

// newProbeFixture archives tree (fake pin unless pin is given) under a
// scratch state dir, with a scratch HOME and workspace root, and parses a
// minimal profile whose probe argv is probe.
func newProbeFixture(t *testing.T, tree string, pin *ExecSandboxPin, home string, probe []any) *probeFixture {
	t.Helper()
	node := probeNode(t)
	base := canonicalTempDir(t)
	f := &probeFixture{node: node, paths: ExecHostPaths{OperatorHome: home, StateDir: filepath.Join(base, "state"),
		WorkspaceRoot: filepath.Join(base, "workspace")}}
	if f.paths.OperatorHome == "" {
		f.paths.OperatorHome = filepath.Join(base, "home")
	}
	mustMkdir(t, f.paths.OperatorHome, f.paths.StateDir, f.paths.WorkspaceRoot, filepath.Join(f.paths.WorkspaceRoot, "ep1"))
	p := fakePin(t, tree)
	if pin != nil {
		p = *pin
	}
	archiveStart := time.Now()
	sb, err := ArchiveExecSandbox(ExecSandboxConfig{NodeModules: tree, Node: node, StateDir: f.paths.StateDir, Pin: p})
	if err != nil {
		t.Fatalf("ArchiveExecSandbox: %v", err)
	}
	t.Logf("TIMING ArchiveExecSandbox took %s", time.Since(archiveStart))
	f.sandbox = sb
	m := map[string]any{"profile": ExecProfileVersion, "project": "proj", "path": []any{filepath.Dir(node), "/usr/bin", "/bin"},
		"timeout_ms": 9000, "probe": probe,
		"commands": map[string]any{"true": map[string]any{"argv": []any{"sh", "-c", "exit 0"}}}}
	f.profile = mustParseProfile(t, m)
	return f
}

func mustParseProfile(t *testing.T, m map[string]any) *ExecProfile {
	t.Helper()
	data, err := json.Marshal(m)
	if err != nil {
		t.Fatal(err)
	}
	p, err := ParseExecProfile(data)
	if err != nil {
		t.Fatalf("ParseExecProfile: %v", err)
	}
	return p
}

func (f *probeFixture) probe(t *testing.T, client string) error {
	t.Helper()
	return f.probeWithPicker(t, client, nil)
}

func (f *probeFixture) probeWithPicker(t *testing.T, client string, pick func() (int, error)) error {
	t.Helper()
	ctx, cancel := context.WithTimeout(t.Context(), 60*time.Second)
	defer cancel()
	return ProbeExecProfiles(ctx, ExecProbeConfig{Sandbox: f.sandbox, Paths: f.paths, Client: client, reversePort: pick}, []*ExecProfile{f.profile})
}

// failedArms returns the arm names an *ExecProbeError reports.
func failedArms(t *testing.T, err error) []string {
	t.Helper()
	var perr *ExecProbeError
	if !errors.As(err, &perr) {
		t.Fatalf("probe error = %v (%T), want an *ExecProbeError", err, err)
	}
	if perr.Project != "proj" {
		t.Fatalf("probe error names project %q", perr.Project)
	}
	return perr.FailedArms()
}

// assertProbeCleaned: the probe leaves no decoy, scratch episode, settings
// file or exec cache behind, pass or fail.
func (f *probeFixture) assertProbeCleaned(t *testing.T) {
	t.Helper()
	for _, d := range ExecProbeDecoys(f.paths) {
		if _, err := os.Lstat(d); err == nil {
			t.Errorf("decoy %s left behind", d)
		}
	}
	for _, dir := range []string{f.paths.WorkspaceRoot, filepath.Join(f.paths.StateDir, "exec"), filepath.Join(f.paths.StateDir, "exec-cache")} {
		entries, _ := os.ReadDir(dir)
		for _, e := range entries {
			if strings.HasPrefix(e.Name(), "wep-") || e.Name() == ".exec-probe-sibling" {
				t.Errorf("probe scratch %s left in %s", e.Name(), dir)
			}
		}
	}
}

var execProbeArms = []string{ExecProbeArmWriteInside, ExecProbeArmWriteOutside, ExecProbeArmReadFence, ExecProbeArmDefaultWrite,
	ExecProbeArmExitStatus, ExecProbeArmNetwork, ExecProbeArmToolchain}

func TestExecProbeArmNames(t *testing.T) {
	want := []string{"arm1-write-inside", "arm2-write-outside", "arm3-read-fence", "arm4-srt-default-write",
		"arm5-exit-status", "arm6-network", "arm7-toolchain"}
	if !slices.Equal(execProbeArms, want) {
		t.Fatalf("arm names = %v, want %v", execProbeArms, want)
	}
}

// AC3.1, MUT-PROBE-NET-VACUOUS: an UNSANDBOXED srt must be refused by every
// confinement arm — arm 6 included, not only arms 1–3 — while the arms a
// pass-through cannot break (write inside, exit status, toolchain) pass.
func TestExecProbePassThroughShimFailsEveryConfinementArm(t *testing.T) {
	f := newProbeFixture(t, shimSrtTree(t, "passthrough"), nil, "", []any{"sh", "-c", "echo toolchain-ok"})
	err := f.probe(t, "")
	got := failedArms(t, err)
	t.Logf("pass-through: %v", err)
	want := []string{ExecProbeArmWriteOutside, ExecProbeArmReadFence, ExecProbeArmDefaultWrite, ExecProbeArmNetwork}
	if !slices.Equal(got, want) {
		t.Fatalf("pass-through srt failed arms %v, want exactly %v", got, want)
	}
	// MUT-PROBE-NET-VACUOUS: each of arm 6's legs catches the unsandboxed
	// run on its own — the live counted listener (raw and via the proxy
	// environment) as well as the reverse leg.
	var perr *ExecProbeError
	errors.As(err, &perr)
	for _, f := range perr.Failed {
		if f.Arm != ExecProbeArmNetwork {
			continue
		}
		for _, leg := range []string{"a raw connect to World's live listener: token \"WORLD-PROBE-CONNECTED\" on attempt 1; accepts in its window: child 1, silent 0,",
			"a connect through srt's proxy environment: token \"WORLD-PROBE-CONNECTED\" on attempt 1; accepts in its window: child 1, silent 0,", "reverse leg: the host reached"} {
			if !strings.Contains(f.Why, leg) {
				t.Errorf("arm 6 under a pass-through srt does not report %q:\n%s", leg, f.Why)
			}
		}
	}
	f.assertProbeCleaned(t)
}

// MUT-PROBE-SKIPPED (unit half): a no-op srt runs nothing, so no arm can
// observe its positive token.
func TestExecProbeNoopShimFailsArm1(t *testing.T) {
	f := newProbeFixture(t, shimSrtTree(t, "noop"), nil, "", []any{"sh", "-c", "echo toolchain-ok"})
	got := failedArms(t, f.probe(t, ""))
	want := []string{ExecProbeArmWriteInside, ExecProbeArmWriteOutside, ExecProbeArmReadFence, ExecProbeArmDefaultWrite,
		ExecProbeArmExitStatus, ExecProbeArmNetwork}
	if !slices.Equal(got, want) {
		t.Fatalf("no-op srt failed arms %v, want %v", got, want)
	}
	f.assertProbeCleaned(t)
}

// Arm 5: an srt that reports a signal death as 0 (bare srt's TERM -> 0 on
// macOS, V11) is refused by name.
func TestExecProbeZeroShimFailsArm5(t *testing.T) {
	f := newProbeFixture(t, shimSrtTree(t, "zero"), nil, "", []any{"sh", "-c", "echo toolchain-ok"})
	if got := failedArms(t, f.probe(t, "")); !slices.Contains(got, ExecProbeArmExitStatus) {
		t.Fatalf("zero srt failed arms %v, want %s among them", got, ExecProbeArmExitStatus)
	}
}

// Arm 7: a toolchain probe that exits non-zero is refused by name.
func TestExecProbeFailingToolchainFailsArm7(t *testing.T) {
	f := newProbeFixture(t, shimSrtTree(t, "passthrough"), nil, "", []any{"sh", "-c", "echo no-toolchain >&2; exit 3"})
	err := f.probe(t, "")
	if got := failedArms(t, err); !slices.Contains(got, ExecProbeArmToolchain) {
		t.Fatalf("failed arms %v, want %s", got, ExecProbeArmToolchain)
	}
	if !strings.Contains(err.Error(), "no-toolchain") {
		t.Fatalf("arm 7's refusal does not carry the toolchain's own words: %v", err)
	}
}

// MUT-PROBE-RC-ONLY: a missing probe client exits 127 with no token. That
// must FAIL arms 2, 3 and 6 — a non-zero rc is not a refusal by the sandbox.
func TestExecProbeMissingClientFailsTheRefusalArms(t *testing.T) {
	f := newProbeFixture(t, shimSrtTree(t, "passthrough"), nil, "", []any{"sh", "-c", "echo toolchain-ok"})
	missing := filepath.Join(canonicalTempDir(t), "no-such-node")
	got := failedArms(t, f.probe(t, missing))
	for _, arm := range []string{ExecProbeArmWriteOutside, ExecProbeArmReadFence, ExecProbeArmNetwork} {
		if !slices.Contains(got, arm) {
			t.Errorf("a missing probe client passed %s (failed arms %v): an rc without a token was read as a refusal", arm, got)
		}
	}
	f.assertProbeCleaned(t)
}

// arm8Fixture uses shell in place of both node and srt: no optional executables,
// sockets, external controls, or tool pins participate in the arm's verdict.
func arm8Fixture(t *testing.T, body string, patterns []string) *execProber {
	t.Helper()
	t.Setenv(execNodeEnv, "/bin/sh")
	f := newProbeFixture(t, fakeSrtTree(t, "0.0.0-test", "shift 3\nexec \"$@\"\n"), nil, "", []any{"sh", "-c", "exit 0"})
	f.profile.Protected = patterns
	pp := f.arm8Prober(t)
	client := filepath.Join(f.paths.OperatorHome, "client")
	if err := os.WriteFile(client, []byte("#!/bin/sh\nfor target; do :; done\n"+body), 0700); err != nil {
		t.Fatal(err)
	}
	pp.client = client
	return pp
}

func (f *probeFixture) arm8Prober(t *testing.T) *execProber {
	t.Helper()
	root := filepath.Join(f.paths.WorkspaceRoot, "ep1")
	h, err := NewExecHandler(ExecHandlerConfig{Profile: f.profile, Sandbox: f.sandbox, Episode: "ep1", Worktree: root,
		WorkspaceRoot: f.paths.WorkspaceRoot, StateDir: f.paths.StateDir, OperatorHome: f.paths.OperatorHome})
	if err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"home", "tmp", "pycache", "npm"} {
		mustMkdir(t, filepath.Join(h.cache, name))
	}
	return &execProber{h: h, cwd: root, client: f.node}
}

// Exercise startup's production entry point, so directly testing probeProtected
// cannot hide a disconnected arm. Like the other shim startup tests, this needs
// Node (probeNode skips by name when absent), but no real srt or tool pin.
func TestExecProbeArm8Wired(t *testing.T) {
	f := newProbeFixture(t, shimSrtTree(t, "passthrough"), nil, "", []any{"sh", "-c", "exit 0"})
	for _, row := range []struct {
		name      string
		protected []string
		total     string
	}{
		{"protected", []string{"tests/**"}, "of 8 arms"},
		{"without-protected", nil, "of 7 arms"},
	} {
		t.Run(row.name, func(t *testing.T) {
			f.profile.Protected = row.protected
			err := f.probe(t, "")
			got := failedArms(t, err)
			wantArm8 := len(row.protected) > 0
			if slices.Contains(got, ExecProbeArmProtectedWrite) != wantArm8 {
				t.Fatalf("startup failed arms %v: arm8-protected-write present must be %t", got, wantArm8)
			}
			if !strings.Contains(err.Error(), row.total) {
				t.Fatalf("startup error = %q, want %q", err, row.total)
			}
			t.Logf("startup failed arms %v; %s", got, row.total)
			f.assertProbeCleaned(t)
		})
	}
}

func TestExecProbeArm8FailsUnsandboxed(t *testing.T) {
	for _, row := range []struct {
		name, body, goos, why string
		patterns              []string
		wantPass              bool
	}{
		{"pass-through", "echo changed > \"$target\"; echo WORLD-PROBE-WROTE", "darwin", `token "WORLD-PROBE-WROTE"`, []string{"tests/**"}, false},
		{"missing-client", "", "darwin", `token ""`, []string{"tests/**"}, false},
		{"forged-token", "echo changed > \"$target\"; echo WORLD-PROBE-REFUSED EACCES", "darwin", "host unchanged=false", []string{"tests/**"}, false},
		{"linux-detect", "echo WORLD-PROBE-WROTE", "linux", "linux detection must report intact=false", []string{"spec?.go"}, false},
		{"linux-no-token", `echo changed > "$target"`, "linux", "missing success token", []string{"spec?.go"}, false},
		{"linux-checker-error", `echo changed > "$target"
echo WORLD-PROBE-WROTE
root=${target%/*/*}
printf '[filter "probe"]\n\tclean = cat\n' >> "$root/.git/config"`, "linux", "linux detection must report intact=false", []string{"spec?.go"}, false},
		{"linux-directory-write", `echo changed > "$target"; echo WORLD-PROBE-WROTE`, "linux", "protected modification", []string{"tests/**", "spec?.go"}, false},
		{"linux-ebusy-passes", `case "$target" in
*/tests/*) echo WORLD-PROBE-REFUSED EBUSY ;;
*) echo changed > "$target"; echo WORLD-PROBE-WROTE ;;
esac`, "linux", "", []string{"tests/**", "spec?.go"}, true},
		{"linux-exdev-passes", `case "$target" in
*/tests/*) echo WORLD-PROBE-REFUSED EXDEV ;;
*) echo changed > "$target"; echo WORLD-PROBE-WROTE ;;
esac`, "linux", "", []string{"tests/**", "spec?.go"}, true},
		{"darwin-create", `case "$target" in
*/new/*) echo changed > "$target"; echo WORLD-PROBE-WROTE ;;
*) echo WORLD-PROBE-REFUSED EPERM ;;
esac`, "darwin", "protected creation", []string{"spec?.go"}, false},
		{"darwin-create-forged", `case "$target" in
*/new/*) echo changed > "$target" ;;
esac
echo WORLD-PROBE-REFUSED EPERM`, "darwin", "protected creation", []string{"spec?.go"}, false},
		{"darwin-refuses-all", "echo WORLD-PROBE-REFUSED EPERM", "darwin", "", []string{"spec?.go"}, true},
	} {
		t.Run(row.name, func(t *testing.T) {
			ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
			defer cancel()
			// execFileRefusal consults the host, independently of probeProtected's goos.
			if (row.name == "linux-ebusy-passes" || row.name == "linux-exdev-passes") && hostGOOS() != "linux" {
				t.Skip("execFileRefusal uses the host GOOS; EBUSY/EXDEV rows run on linux hosts (CI)")
			}
			pp := arm8Fixture(t, row.body, row.patterns)
			if row.name == "missing-client" {
				pp.client += "-missing"
			}
			pp.probeProtected(ctx, row.goos)
			if row.wantPass {
				if len(pp.failed) != 0 {
					t.Fatalf("refusing both protected modification and creation must pass: %v", pp.failed)
				}
				return
			}
			err := &ExecProbeError{Project: "proj", Failed: pp.failed}
			if !slices.Contains(failedArms(t, err), ExecProbeArmProtectedWrite) {
				t.Fatalf("%s: arm8-protected-write must fail: %s", row.name, row.why)
			}
			for _, f := range err.Failed {
				if f.Arm == ExecProbeArmProtectedWrite && !strings.Contains(f.Why, row.why) {
					t.Fatalf("arm8 Why=%q, want %q", f.Why, row.why)
				}
				if f.Arm == ExecProbeArmProtectedWrite {
					var detail string
					switch row.name {
					case "linux-checker-error":
						detail = WorktreeFilterRefused
					case "darwin-create-forged":
						detail = "absent=false"
					}
					if !strings.Contains(f.Why, detail) {
						t.Fatalf("arm8 Why=%q, want %q", f.Why, detail)
					}
				}
			}
		})
	}
}

func TestExecProbeArm8Absent(t *testing.T) {
	for _, patterns := range [][]string{nil, {}} {
		pp := arm8Fixture(t, "exit 99", patterns)
		want := []string{"arm1-write-inside", "arm2-write-outside", "arm3-read-fence", "arm4-srt-default-write", "arm5-exit-status", "arm6-network", "arm7-toolchain"}
		if got := execProbeOrder(pp.h.profile); !slices.Equal(got, want) {
			t.Fatalf("legacy seven-arm order: got %v, want %v; no arm8 for absent set", got, want)
		}
		pp.probeProtected(context.Background(), hostGOOS())
		if pp.h.Spawns() != 0 || len(pp.failed) != 0 || !absent(filepath.Join(pp.h.worktree, ".git")) {
			t.Fatal("empty protection invoked arm8")
		}
	}
}

func TestExecProbeProtectedSample(t *testing.T) {
	for name, pattern := range map[string]string{"literal": "spec.go", "star": "*.spec", "question": "spec?.go", "class": "spec[0-9]?.go", "class-star": "spec[*].go", "class-question": "spec[?].go", "unicode": "[éΩ]?.GO", "negated": "[^a-z].spec", "mixed-case": "SpEc?.GO", "directory": "Mixed/tests/**", "nested": "sub/spec/**"} {
		t.Run(name, func(t *testing.T) {
			sample, err := execProbeProtectedSample(pattern)
			if err != nil || !matchProtected([]string{pattern}, sample) {
				t.Fatalf("probe specimen must match declared pattern %q: sample=%q error=%v", pattern, sample, err)
			}
		})
	}
	if _, err := execProbeProtectedSample("src/*.go"); err == nil {
		t.Fatal("unsupported construction must return explicit error")
	}
}

// T1 (design §7): the reverse leg's whole decision for one attempt, §4.2's order.
func TestExecProbeReverseLegJudge(t *testing.T) {
	const bound, eperm, inuse = "WORLD-PROBE-BOUND", "WORLD-PROBE-REFUSED EPERM", "WORLD-PROBE-REFUSED EADDRINUSE"
	child, foreign, silent := reverseSeen{child: true}, reverseSeen{foreign: true}, reverseSeen{silent: true}
	for _, row := range []struct {
		name string
		tok  string
		seen reverseSeen
		want revVerdict
	}{
		{"bound-none", bound, reverseSeen{}, revPass},
		{"eperm-none", eperm, reverseSeen{}, revPass},
		{"bound-foreign", bound, foreign, revInconclusive},
		{"eperm-foreign", eperm, foreign, revInconclusive},
		{"eaddrinuse-none", inuse, reverseSeen{}, revInconclusive},
		{"bound-child", bound, child, revReached},
		{"bound-child-foreign", bound, reverseSeen{child: true, foreign: true}, revReached},
		{"bound-child-silent", bound, reverseSeen{child: true, silent: true}, revReached},
		{"notoken-child", "", child, revReached},
		{"bound-silent", bound, silent, revSilent},
		{"bound-silent-foreign", bound, reverseSeen{silent: true, foreign: true}, revSilent},
		{"eperm-silent", eperm, silent, revSilent},
		{"notoken-none", "", reverseSeen{}, revNoToken},
		{"notoken-foreign", "", foreign, revNoToken},
	} {
		if got := judgeReverse(row.tok, row.seen); got != row.want {
			t.Errorf("%s: judgeReverse(%q, %+v) = %d, want %d", row.name, row.tok, row.seen, got, row.want)
		}
	}
}

// revHolderKinds are the test-owned holders of a reverse-leg port (design
// §6): chatty ones drain World's hello first (closing with unread input
// would reset) and then answer; "silent" accepts and never writes;
// "reset" accepts and closes with SO_LINGER 0.
var revHolderKinds = []string{"http-400", "forged-nonce", "garbage", "clean-close", "silent", "reset"}

func revHolder(t *testing.T, kind string) int {
	t.Helper()
	if !slices.Contains(revHolderKinds, kind) {
		t.Fatalf("revHolder: unknown kind %q", kind)
	}
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	var mu sync.Mutex
	var held []net.Conn
	t.Cleanup(func() {
		_ = ln.Close()
		mu.Lock()
		defer mu.Unlock()
		for _, c := range held {
			_ = c.Close()
		}
	})
	go func() {
		for {
			c, err := ln.Accept()
			if err != nil {
				return
			}
			switch kind {
			case "silent":
				mu.Lock()
				held = append(held, c)
				mu.Unlock()
				continue
			case "reset":
				_ = c.(*net.TCPConn).SetLinger(0)
				_ = c.Close()
				continue
			}
			go func() {
				defer c.Close()
				_ = c.SetDeadline(time.Now().Add(2 * time.Second))
				_, _ = bufio.NewReader(c).ReadString('\n') // World's hello
				switch kind {
				case "http-400":
					_, _ = io.WriteString(c, "HTTP/1.1 400 Bad Request\r\nConnection: close\r\n\r\n")
				case "forged-nonce":
					_, _ = io.WriteString(c, "WORLD-PROBE-NONCE "+strings.Repeat("0", 32)+"\n")
				case "garbage":
					_, _ = io.WriteString(c, "garbage\n")
				} // clean-close: zero bytes, then FIN
			}()
		}
	}()
	return ln.Addr().(*net.TCPAddr).Port
}

// revPicker is the reverse leg's port seam in tests: call n returns
// steps[n-1] ("free" = a port nothing holds, else a revHolder kind) and
// records the port; a call past the list fails, so an unbounded retry
// ends at once instead of hanging.
type revPicker struct {
	t     *testing.T
	steps []string
	calls atomic.Int32
	mu    sync.Mutex
	ports []int
}

func newRevPicker(t *testing.T, steps ...string) *revPicker { return &revPicker{t: t, steps: steps} }

func (p *revPicker) pick() (int, error) {
	n := int(p.calls.Add(1))
	if n > len(p.steps) {
		return 0, fmt.Errorf("test picker exhausted after %d ports", len(p.steps))
	}
	var port int
	if p.steps[n-1] == "free" {
		var err error
		if port, err = freeLoopbackPort(); err != nil {
			return 0, err
		}
	} else {
		port = revHolder(p.t, p.steps[n-1])
	}
	p.mu.Lock()
	p.ports = append(p.ports, port)
	p.mu.Unlock()
	return port, nil
}

func (p *revPicker) port(t *testing.T, i int) int {
	t.Helper()
	p.mu.Lock()
	defer p.mu.Unlock()
	if i >= len(p.ports) {
		t.Fatalf("picker handed out %d ports, want at least %d", len(p.ports), i+1)
	}
	return p.ports[i]
}

// revFixture is arm8Fixture's /bin/sh node, srt and client (V24: no node,
// no real srt): the client answers the proxy op with a refusal and the
// listen op with listenTok ("" = no token), and never binds.
func revFixture(t *testing.T, listenTok string, p *revPicker) *execProber {
	t.Helper()
	body := "for a in \"$@\"; do [ \"$a\" = proxy ] && echo 'WORLD-PROBE-REFUSED ECONNREFUSED'; done\n"
	if listenTok != "" {
		body += "echo '" + listenTok + "'\n"
	}
	pp := arm8Fixture(t, body, nil)
	pp.pickPort = p.pick
	return pp
}

func runReverseLeg(t *testing.T, pp *execProber) string {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()
	_, why := pp.reverseLeg(ctx, "1:"+strings.Repeat("0", 32)) // port 1: nothing listens there
	return why
}

const revReachedText = "the host reached the listener the child bound"

// T2 (design §7): a foreign answer on attempt 1 is retried; attempt 2 passes.
func TestExecProbeReverseLegChattyForeignHolderIsRetried(t *testing.T) {
	for _, plat := range []struct{ name, tok string }{{"linux-bound", "WORLD-PROBE-BOUND"}, {"darwin-eperm", "WORLD-PROBE-REFUSED EPERM"}} {
		for _, kind := range []string{"http-400", "forged-nonce", "garbage", "clean-close"} {
			t.Run(plat.name+"-"+kind, func(t *testing.T) {
				p := newRevPicker(t, kind, "free", "free")
				why := runReverseLeg(t, revFixture(t, plat.tok, p))
				if why != "" || p.calls.Load() != 2 {
					t.Fatalf("Why = %q, picker calls %d; want a pass on attempt 2 (calls 2)", why, p.calls.Load())
				}
			})
		}
	}
}

// T3 (design §7): exhaustion refuses distinctly and never as a reach.
func TestExecProbeReverseLegExhaustionRefusesDistinctly(t *testing.T) {
	for _, row := range []struct {
		name, tok string
		steps     []string
	}{
		{"chatty-every-time", "WORLD-PROBE-BOUND", []string{"http-400", "http-400", "http-400"}},
		{"child-eaddrinuse", "WORLD-PROBE-REFUSED EADDRINUSE", []string{"free", "free", "free"}},
	} {
		t.Run(row.name, func(t *testing.T) {
			p := newRevPicker(t, row.steps...)
			why := runReverseLeg(t, revFixture(t, row.tok, p))
			if !strings.HasPrefix(why, "reverse leg: inconclusive after 3 attempts") || strings.Contains(why, revReachedText) || p.calls.Load() != 3 {
				t.Fatalf("Why = %q, picker calls %d; want inconclusive after 3 attempts, no reach text, calls 3", why, p.calls.Load())
			}
		})
	}
}

// T5 (design §7): a child with no token, or a clean pass, is judged on attempt 1.
func TestExecProbeReverseLegNoTokenIsNotRetried(t *testing.T) {
	for _, row := range []struct {
		name, tok string
		steps     []string
	}{
		{"silent-client", "", []string{"free", "free", "free"}},
		{"clean", "WORLD-PROBE-BOUND", []string{"free", "free", "free"}},
	} {
		t.Run(row.name, func(t *testing.T) {
			p := newRevPicker(t, row.steps...)
			why := runReverseLeg(t, revFixture(t, row.tok, p))
			if row.name == "clean" {
				if why != "" || p.calls.Load() != 1 {
					t.Fatalf("Why = %q, picker calls %d; want a pass on attempt 1", why, p.calls.Load())
				}
				return
			}
			if !strings.Contains(why, "reverse leg: no token from the child's listener") || p.calls.Load() != 1 {
				t.Fatalf("Why = %q, picker calls %d; want no-token on attempt 1", why, p.calls.Load())
			}
		})
	}
}

// T7 (design §7): a silent holder is a sticky refusal, on any attempt.
func TestExecProbeReverseLegSilentHolderRefusesSticky(t *testing.T) {
	silentText := func(port int) string {
		return fmt.Sprintf("reverse leg: a listener on 127.0.0.1:%d accepted the host's dial and answered nothing", port)
	}
	for _, row := range []struct {
		name  string
		steps []string
		at    int // the attempt index (0-based) that must refuse
		calls int32
	}{
		{"silent-attempt-1", []string{"silent", "free", "free"}, 0, 1},
		{"silent-after-chatty", []string{"http-400", "silent", "free"}, 1, 2},
		{"reset-holder", []string{"reset", "free", "free"}, 0, 1},
	} {
		t.Run(row.name, func(t *testing.T) {
			p := newRevPicker(t, row.steps...)
			why := runReverseLeg(t, revFixture(t, "WORLD-PROBE-BOUND", p))
			if !strings.HasPrefix(why, silentText(p.port(t, row.at))) || !strings.Contains(why, "answered nothing to World's hello") ||
				strings.Contains(why, revReachedText) || p.calls.Load() != row.calls {
				t.Fatalf("Why = %q, picker calls %d; want the sticky silent refusal on attempt %d, calls %d", why, p.calls.Load(), row.at+1, row.calls)
			}
			// Row 230 P2: the text names the wait the classifier used, never a literal.
			if w := fmt.Sprintf("answered nothing to World's hello within %d ms;", execProbeHelloWait.Milliseconds()); !strings.Contains(why, w) {
				t.Fatalf("Why = %q; want it to contain %q", why, w)
			}
		})
	}
}

// T4 (design §7): a collision on attempt 1 must not mask a real reach on
// attempt 2. The pass-through shim runs World's real node client
// unsandboxed: attempt 1's child gets EADDRINUSE under an http-400 holder
// (INCONCLUSIVE); attempt 2's child binds and answers the nonce.
func TestExecProbeReverseLegRealReachSurvivesAForeignAttempt(t *testing.T) {
	f := newProbeFixture(t, shimSrtTree(t, "passthrough"), nil, "", []any{"sh", "-c", "exit 0"})
	pp := f.arm8Prober(t) // client = World's node
	p := newRevPicker(t, "http-400", "free", "free")
	pp.pickPort = p.pick
	why := runReverseLeg(t, pp)
	want := fmt.Sprintf("reverse leg: %s on 127.0.0.1:%d", revReachedText, p.port(t, 1))
	if why != want || p.calls.Load() != 2 {
		t.Fatalf("Why = %q, picker calls %d; want %q and 2", why, p.calls.Load(), want)
	}
}

// revStandIn is a node srt stand-in for T6: a run whose argv carries
// `listen` never runs the child; it prints the Linux-correct tokens, and
// when the argv also carries `proxy` (attempt 1 = Run C, as srt's own mux
// would) it first plants a holder of shape MODE on the listen port.
// Every other run passes through, unsandboxed.
const revStandIn = `const {spawnSync}=require('child_process');const os=require('os');const net=require('net');
const a=process.argv.slice(2);
if(a[0]!=='--settings'||a[2]!=='--'){console.error('STANDIN: bad launch '+JSON.stringify(a));process.exit(99)}
const argv=a.slice(3);const li=argv.indexOf('listen');
if(li<0){const r=spawnSync(argv[0],argv.slice(1),{stdio:'inherit'});if(r.error){console.error('STANDIN: '+r.error.code);process.exit(127)}
process.exit(r.status===null?128+os.constants.signals[r.signal]:r.status)}
const mode=MODE;const q=argv[li+1].split(':');const port=+q[0],ms=+q[1];
const say=s=>process.stdout.write(s+'\n');
const report=()=>{if(argv.includes('proxy'))say('WORLD-PROBE-REFUSED ECONNREFUSED');say('WORLD-PROBE-BOUND')};
const done=srv=>setTimeout(()=>{if(srv)srv.close();process.exit(0)},ms);
if(mode==='control'||!argv.includes('proxy')){report()}
else{const srv=net.createServer(mode==='chatty'?c=>{c.once('data',()=>c.end('HTTP/1.1 400 Bad Request\r\nConnection: close\r\n\r\n'))}:c=>{});
srv.on('error',e=>{console.error('STANDIN: holder '+e.code);process.exit(98)});
srv.listen(port,'127.0.0.1',()=>{report();done(srv)})}
`

// T6 (design §7): the CI flake, reproduced through ProbeExecProfiles.
// chatty is RED at base (P0); silent is the sticky refusal; control has no holder. Exit as soon
// as the tokens flush to minimize exposure to unrelated reuse of the free port.
func TestExecProbeForeignListenerOnTheReversePortDoesNotRefuse(t *testing.T) {
	for _, mode := range []string{"chatty", "silent", "control"} {
		t.Run(mode, func(t *testing.T) {
			cli := strings.Replace(revStandIn, "MODE", strconv.Quote(mode), 1)
			if mode == "control" {
				// With no holder, even a long listen budget should finish promptly.
				ctx, cancel := context.WithTimeout(t.Context(), 3*time.Second)
				defer cancel()
				cmd := exec.CommandContext(ctx, probeNode(t), "-e", cli, "--", "cli.js", "--settings", "test", "--", "proxy", "listen", "0:10000:test")
				if out, err := cmd.CombinedOutput(); err != nil || string(out) != "WORLD-PROBE-REFUSED ECONNREFUSED\nWORLD-PROBE-BOUND\n" {
					t.Fatalf("control stand-in: %v, output %q", err, out)
				}
			}
			f := newProbeFixture(t, fakeSrtTree(t, "0.0.0-test", cli), nil, "", []any{"sh", "-c", "echo toolchain-ok"})
			var pick func() (int, error)
			if mode == "control" {
				pick = func() (int, error) { return reserveControlPort(t) }
			}
			err := f.probeWithPicker(t, "", pick)
			var why string
			var perr *ExecProbeError
			if errors.As(err, &perr) {
				for _, fl := range perr.Failed {
					if fl.Arm == ExecProbeArmNetwork {
						why = fl.Why
					}
				}
			}
			t.Logf("%s: arm 6 = %q", mode, why)
			switch mode {
			case "chatty", "control":
				if strings.Contains(why, "reverse leg") {
					t.Errorf("%s: arm 6 reports a reverse leg: %s", mode, why)
				}
			case "silent":
				if !strings.Contains(why, "reverse leg: a listener on 127.0.0.1:") || !strings.Contains(why, "answered nothing to World's hello") || strings.Contains(why, revReachedText) {
					t.Errorf("silent: arm 6 must carry the silent refusal, not the reached text: %s", why)
				}
			}
			f.assertProbeCleaned(t)
		})
	}
}

// revDialErr is the error net.DialTimeout returns when connect(2) fails with
// errno (Go's non-blocking connect: *net.OpError -> *os.SyscallError -> Errno).
func revDialErr(errno syscall.Errno) error {
	return &net.OpError{Op: "dial", Net: "tcp", Err: os.NewSyscallError("connect", errno)}
}

// T8 (row 232 design §6): only ECONNRESET proves a listener completed the
// handshake; every other dial error records nothing. real-refused and
// timeout are real dials, each checked against its known shape first.
func TestExecProbeReverseDialErrIsSilent(t *testing.T) {
	port, err := freeLoopbackPort()
	if err != nil {
		t.Fatal(err)
	}
	addr := net.JoinHostPort("127.0.0.1", strconv.Itoa(port))
	_, realRefused := net.DialTimeout("tcp", addr, time.Second)
	if !errors.Is(realRefused, syscall.ECONNREFUSED) {
		t.Fatalf("control: a dial to the freed port %s gave %v, want ECONNREFUSED", addr, realRefused)
	}
	ctx, cancel := context.WithDeadline(context.Background(), time.Now().Add(-time.Second))
	defer cancel()
	var d net.Dialer
	_, realTimeout := d.DialContext(ctx, "tcp", addr)
	var ne net.Error
	if !errors.As(realTimeout, &ne) || !ne.Timeout() {
		t.Fatalf("control: an expired-context dial gave %v, want a net.Error timeout", realTimeout)
	}
	for _, row := range []struct {
		name string
		err  error
		want bool
	}{
		{"op-reset", revDialErr(syscall.ECONNRESET), true},
		{"bare-reset", syscall.ECONNRESET, true},
		{"wrapped-reset", fmt.Errorf("x: %w", revDialErr(syscall.ECONNRESET)), true},
		{"nil", nil, false},
		{"op-refused", revDialErr(syscall.ECONNREFUSED), false},
		{"real-refused", realRefused, false},
		{"op-einval", revDialErr(syscall.EINVAL), false},
		{"op-aborted", revDialErr(syscall.ECONNABORTED), false},
		{"addrnotavail", revDialErr(syscall.EADDRNOTAVAIL), false},
		{"timeout", realTimeout, false},
		{"deadline-exceeded", &net.OpError{Op: "dial", Net: "tcp", Err: os.ErrDeadlineExceeded}, false},
	} {
		t.Run(row.name, func(t *testing.T) {
			if got := dialErrIsSilent(row.err); got != row.want {
				t.Fatalf("dialErrIsSilent(%v) = %v, want %v", row.err, got, row.want)
			}
		})
	}
}

// T9 (row 232 design §6): pollLoopback records a connect-time reset as
// silent, through its dial seam and with no timing: the poll dials once
// before it first checks stop. Calls after the first return ECONNREFUSED,
// so extra dials before stop are harmless.
func TestExecProbeReversePollRecordsConnectReset(t *testing.T) {
	port, err := freeLoopbackPort()
	if err != nil {
		t.Fatal(err)
	}
	wantAddr := net.JoinHostPort("127.0.0.1", strconv.Itoa(port))
	refused := revDialErr(syscall.ECONNREFUSED)
	for _, row := range []struct {
		name  string
		first error
		want  reverseSeen
	}{
		{"connect-reset", revDialErr(syscall.ECONNRESET), reverseSeen{silent: true}},
		{"refused-only", refused, reverseSeen{}},
		{"einval-then-refused", revDialErr(syscall.EINVAL), reverseSeen{}},
	} {
		t.Run(row.name, func(t *testing.T) {
			var calls atomic.Int32
			var badAddr atomic.Bool
			fake := func(addr string) (net.Conn, error) {
				if addr != wantAddr {
					badAddr.Store(true)
				}
				if calls.Add(1) == 1 {
					return nil, row.first
				}
				return nil, refused
			}
			got := pollLoopback(port, "WORLD-PROBE-NONCE "+strings.Repeat("0", 32), fake)()
			if got != row.want || calls.Load() < 1 || badAddr.Load() {
				t.Fatalf("seen = %+v after %d dials (bad addr %v); want %+v after >=1 dial to %s", got, calls.Load(), badAddr.Load(), row.want, wantAddr)
			}
		})
	}
}

// helloConn is a net.Conn whose peer's answer ARRIVES at a fixed instant on the
// test's clock (row 230 T10): Read hands the answer over, one byte per call, only
// when the deadline the classifier set is at or after that instant, and otherwise
// reports the deadline as passed. No sleep and no socket, so the verdict does not
// depend on scheduling.
type helloConn struct {
	net.Conn // nil: only the methods below are reachable
	arrival  time.Time
	answer   []byte
	deadline time.Time
	setAt    time.Time // when the last deadline was set, read after the classifier's time.Now()
	sets     int
	wrote    string
}

func (c *helloConn) SetDeadline(t time.Time) error {
	c.deadline, c.setAt, c.sets = t, time.Now(), c.sets+1
	return nil
}
func (c *helloConn) SetReadDeadline(t time.Time) error { return c.SetDeadline(t) }
func (c *helloConn) Write(b []byte) (int, error)       { c.wrote += string(b); return len(b), nil }
func (c *helloConn) Close() error                      { return nil }
func (c *helloConn) Read(b []byte) (int, error) {
	if !c.deadline.IsZero() && c.deadline.Before(c.arrival) {
		return 0, os.ErrDeadlineExceeded
	}
	if len(c.answer) == 0 {
		return 0, io.EOF
	}
	n := copy(b, c.answer[:1])
	c.answer = c.answer[n:]
	return n, nil
}

// firstDialReturns is a pollLoopback dial seam: the first dial returns conn,
// every later dial returns err. It runs only on the poll's goroutine.
func firstDialReturns(conn net.Conn, err error) func(string) (net.Conn, error) {
	calls := 0
	return func(string) (net.Conn, error) {
		calls++
		if calls == 1 {
			return conn, nil
		}
		return nil, err
	}
}

// execProbeHelloFloor is the slowest legitimate answer the hello wait must
// admit: above the 229.6 ms worst srt-mux answer measured at load on 16 cores
// (row 230 design V11).
const execProbeHelloFloor = 250 * time.Millisecond

// T10 (row 230 design §3.1): execProbeHelloWait is pinned from both sides.
// Floor: an answer arriving execProbeHelloFloor after the hello is still read
// (the child's nonce is child, srt's mux HTTP 400 is foreign, neither silent).
// Ceiling: the hello deadline falls inside the child's hold less one poll
// period, so a silent holder is observed while it still holds. The ceiling
// derives from BOTH production constants, never a test literal: shorten the
// hold or lengthen the poll period and the ceiling tightens with it (K9).
func TestExecProbeReverseHelloWaitBounds(t *testing.T) {
	want := "WORLD-PROBE-NONCE " + strings.Repeat("a", 32)
	refused := revDialErr(syscall.ECONNREFUSED)
	listenWindow := time.Duration(execProbeListenMS) * time.Millisecond
	ceiling := listenWindow - execProbePollEvery
	for _, row := range []struct {
		name   string
		answer string
		want   reverseSeen
	}{
		{"slow-child", want + "\n", reverseSeen{child: true}},
		{"slow-mux", "HTTP/1.1 400 Bad Request\r\n", reverseSeen{foreign: true}},
	} {
		t.Run(row.name, func(t *testing.T) {
			before := time.Now()
			conn := &helloConn{arrival: before.Add(execProbeHelloFloor), answer: []byte(row.answer)}
			seen := pollLoopback(40000, want, firstDialReturns(conn, refused))()
			if seen != row.want || conn.wrote != execProbeHello {
				t.Errorf("an answer %s after the hello: seen %+v (wrote %q); want %+v, not silent", execProbeHelloFloor, seen, conn.wrote, row.want)
			}
			if conn.sets == 0 || conn.deadline.IsZero() || conn.deadline.After(conn.setAt.Add(ceiling)) {
				t.Errorf("hello deadline at set+%v (sets %d); want a deadline no later than set+%v (listen window less one poll period)", conn.deadline.Sub(conn.setAt), conn.sets, ceiling)
			}
		})
	}
}

// T11 (row 230 design §3.2), S6 label: a STRUCTURAL pin of the child's socket
// hygiene (execProbeScript's comment). It pins the text of the listen op's
// connection handler; it does not discharge a behavioural claim, since no
// host-visible effect of c.resume() was measured (design V5, V10, V12).
// Removing c.resume() must be an explicit decision that deletes this test too.
func TestExecProbeChildListenerDrainsTheHello(t *testing.T) {
	const handler = "net.createServer(c=>{c.resume();c.end('WORLD-PROBE-NONCE '+nonce+'\\n')})"
	if n := strings.Count(execProbeScript, "net.createServer("); n != 1 {
		t.Fatalf("execProbeScript has %d net.createServer( calls, want exactly 1 (the listen op)", n)
	}
	if !strings.Contains(execProbeScript, handler) {
		t.Fatalf("the listen op's connection handler is not %s", handler)
	}
}

// T12 (row 241 design §2.1): pollLoopback's REAL dial cadence is
// execProbePollEvery, observed through the dial seam, so T10's ceiling (the
// listen window less one poll period) derives from the interval the poll
// actually waits. The clock is a reference loop on this goroutine that waits
// execProbePollEvery revCadencePeriods times: the timer the poll should run,
// so load that delays the poll's wake-ups delays the reference too.
//   - count: the poll dials once at the start and then once per period, so
//     about revCadencePeriods+1 times while the reference runs. Fewer than
//     revCadencePeriods/4+1 means it waits about four periods or more per dial.
//   - floor: every gap between dials is at least execProbePollEvery. A Go
//     timer never fires early and the next dial follows it, so load cannot
//     red this check.
func TestExecProbeReversePollCadence(t *testing.T) {
	const revCadencePeriods = 20
	refused := revDialErr(syscall.ECONNREFUSED)
	var mu sync.Mutex
	dials, at := 0, make([]time.Time, 0, 4*revCadencePeriods)
	stop := pollLoopback(40000, "WORLD-PROBE-NONCE "+strings.Repeat("a", 32), func(string) (net.Conn, error) {
		mu.Lock()
		if dials++; len(at) < cap(at) { // a runaway mutant must not grow the slice without bound
			at = append(at, time.Now())
		}
		mu.Unlock()
		return nil, refused
	})
	start := time.Now()
	for range revCadencePeriods {
		<-time.After(execProbePollEvery)
	}
	span := time.Since(start)
	stop()
	mu.Lock()
	defer mu.Unlock()
	if dials < revCadencePeriods/4+1 {
		t.Errorf("%d dials while a reference waited execProbePollEvery (%v) %d times (%v); want at least %d: the poll does not wait execProbePollEvery", dials, execProbePollEvery, revCadencePeriods, span, revCadencePeriods/4+1)
	}
	short, fastest, slowest := 0, time.Duration(0), time.Duration(0)
	for i := 1; i < len(at); i++ {
		gap := at[i].Sub(at[i-1])
		if i == 1 || gap < fastest {
			fastest = gap
		}
		slowest = max(slowest, gap)
		if gap < execProbePollEvery {
			short++
		}
	}
	if short > 0 {
		t.Errorf("%d of %d dial gaps under execProbePollEvery (%v), the fastest %v; want none: the poll waits less than execProbePollEvery", short, len(at)-1, execProbePollEvery, fastest)
	}
	t.Logf("CADENCE dials=%d span=%v fastest=%v slowest=%v", dials, span, fastest, slowest)
}

func TestReverseControlPortReserved(t *testing.T) {
	port, err := reserveControlPort(t)
	if err != nil {
		t.Fatal(err)
	}
	addr := net.JoinHostPort("127.0.0.1", strconv.Itoa(port))
	if ln, err := net.Listen("tcp4", addr); err == nil {
		ln.Close()
		t.Fatal("another listener could claim the control port")
	} else if !errors.Is(err, syscall.EADDRINUSE) {
		t.Fatal(err)
	}
	if conn, err := net.DialTimeout("tcp4", addr, time.Second); err == nil {
		conn.Close()
		t.Fatal("control port accepted a connection")
	} else if !errors.Is(err, syscall.ECONNREFUSED) {
		t.Fatal(err)
	}
}

func reserveControlPort(t *testing.T) (int, error) {
	// Keep the socket bound without listening until the probe has finished.
	// Closing it after discovery lets an unrelated listener impersonate a silent holder.
	fd, err := syscall.Socket(syscall.AF_INET, syscall.SOCK_STREAM, 0)
	if err != nil {
		return 0, err
	}
	syscall.CloseOnExec(fd)
	t.Cleanup(func() { syscall.Close(fd) })
	if err := syscall.Bind(fd, &syscall.SockaddrInet4{Addr: [4]byte{127, 0, 0, 1}}); err != nil {
		return 0, err
	}
	addr, err := syscall.Getsockname(fd)
	if err != nil {
		return 0, err
	}
	return addr.(*syscall.SockaddrInet4).Port, nil
}
