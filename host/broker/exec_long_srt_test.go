package broker

import (
	"context"
	"encoding/json"
	"fmt"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"
)

func execLongRealFixture(t *testing.T, profile func(map[string]any, *execFixture), setup func(*execFixture)) *execFixture {
	t.Helper()
	nm, node := realSrt(t)
	pin := ExecSandboxPin{Version: ExecSandboxRelease, CLISHA256: ExecSandboxCLISHA256}
	return newExecFixture(t, execFixtureOpts{node: node, tree: nm, pin: &pin, setup: setup,
		profileF: func(m map[string]any, f *execFixture) {
			m["path"] = []any{filepath.Dir(node), "/usr/bin", "/bin"}
			profile(m, f)
		}})
}

func longSrtCommand(argv ...string) map[string]any {
	return map[string]any{"argv": argv, "long_timeout_ms": 30000}
}

func runLongSrt(t *testing.T, mgr *ExecLongManager, ctx context.Context, f *execFixture, command string) *ExecLongStartResponse {
	t.Helper()
	got, err := mgr.Start(ctx, f.h.LongStartRequest(command, nil))
	if err != nil || got.Status != ExecLongStatusRunning || len(got.RunID) != 32 {
		t.Fatalf("real srt start %s: %+v %v", command, got, err)
	}
	return got
}

func collectLongSrt(t *testing.T, mgr *ExecLongManager, ctx context.Context, id string) *execResult {
	t.Helper()
	for ctx.Err() == nil {
		got, err := mgr.Collect(ctx, "ep1", id, ExecLongMaxWaitMS, false)
		if err != nil {
			t.Fatal(err)
		}
		if got.Status == ExecLongStatusRunning {
			continue
		}
		if got.Status != ExecLongStatusFinished || got.Result == nil || got.Result.ExitCode == nil || *got.Result.ExitCode != 0 {
			t.Fatalf("real srt run did not finish successfully: %+v, result %+v", got, got.Result)
		}
		return got.Result
	}
	t.Fatal("real srt collect exhausted its test context")
	return nil
}

func TestExecLongSrtStartCollect(t *testing.T) {
	git, err := exec.LookPath("git")
	if err != nil {
		t.Fatal(err)
	}
	f := execLongRealFixture(t, func(m map[string]any, f *execFixture) {
		m["protected"] = []string{"a_test.go"}
		release := filepath.Join(f.state, "exec-cache", "ep1", "proj", "release")
		addCommands(m, map[string]any{"long": longSrtCommand("/bin/sh", "-ec",
			"while [ ! -f "+shellQuote(release)+" ]; do sleep 0.05; done; printf done > made.txt; printf 'ran\n'")})
	}, func(f *execFixture) {
		for _, args := range [][]string{{"init", "-q", "--template="}, {"add", "."},
			{"-c", "user.name=Fixture", "-c", "user.email=fixture@invalid", "-c", "commit.gpgsign=false", "commit", "-qm", "fixture"}} {
			if args[0] == "add" {
				mustWrite(t, filepath.Join(f.worktree, "a_test.go"), "fixture\n")
			}
			recordReadGit(t, git, f.worktree, args...)
		}
	})
	ctx, cancel := context.WithTimeout(t.Context(), 45*time.Second)
	defer cancel()
	before, err := computeSnapshotDigest(ctx, f.worktree)
	if err != nil {
		t.Fatal(err)
	}
	mgr := NewExecLongManager(ExecLongManagerConfig{})
	t.Cleanup(mgr.Shutdown)
	// Model a small handler cap with Start's existing context parameter. The
	// fixture releases the command only after that cap expires.
	handlerCtx, cancelHandler := context.WithTimeout(ctx, 3*time.Second)
	defer cancelHandler()
	start := runLongSrt(t, mgr, handlerCtx, f, "long")
	settingsPath := filepath.Join(f.state, "exec", "ep1."+f.profile.Project+"."+start.RunID+".srt.json")
	raw, err := os.ReadFile(settingsPath)
	if os.IsNotExist(err) {
		// An early child exit can remove settings. Surface its runtime error
		// before diagnosing the missing held-run settings.
		collectLongSrt(t, mgr, ctx, start.RunID)
	}
	var settings execSettings
	wantWrites := []string{filepath.Join(f.cache, "runs", start.RunID, "tree"), f.cache}
	if err != nil || json.Unmarshal(raw, &settings) != nil ||
		!reflect.DeepEqual(settings.Filesystem.AllowWrite, wantWrites) {
		t.Fatalf("settings do not fence the held snapshot: writes=%v want=%v err=%v",
			settings.Filesystem.AllowWrite, wantWrites, err)
	}
	<-handlerCtx.Done()
	mustWrite(t, filepath.Join(f.cache, "release"), "go\n")
	result := collectLongSrt(t, mgr, ctx, start.RunID)
	after, err := computeSnapshotDigest(ctx, f.worktree)
	if err != nil || before != after || start.SnapshotDigest != before {
		t.Fatalf("live/snapshot digest: before=%s start=%s after=%s err=%v", before, start.SnapshotDigest, after, err)
	}
	if result.Stdout != "ran\n" || result.WorktreeDelta == nil || len(result.WorktreeDelta.Changes) != 1 ||
		result.WorktreeDelta.Changes[0].Path != "made.txt" || result.WorktreeDelta.Changes[0].Op != "created" ||
		result.Protected == nil || result.Protected.IntactBefore == nil || !*result.Protected.IntactBefore ||
		result.Protected.IntactAfter == nil || !*result.Protected.IntactAfter {
		t.Fatalf("snapshot result: stdout=%q delta=%+v protected=%+v", result.Stdout, result.WorktreeDelta, result.Protected)
	}
}

func TestExecLongSrtConfinementMatrix(t *testing.T) {
	realSrt(t)
	git, err := exec.LookPath("git")
	if err != nil {
		t.Fatal(err)
	}
	listener, err := net.Listen("tcp4", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer listener.Close()
	conn, err := net.Dial("tcp4", listener.Addr().String())
	if err != nil {
		t.Fatal(err)
	}
	_ = conn.Close()
	port := listener.Addr().(*net.TCPAddr).Port
	f := execLongRealFixture(t, func(m map[string]any, f *execFixture) {
		js := fmt.Sprintf(`
const fs = require('fs'), net = require('net');
function check(label, op) {
  try { op(); console.log(label + ':allowed') }
  catch(e) { console.log(label + ':' + e.code) }
}
fs.writeFileSync('inside.txt', 'ok');
check('write', () => fs.writeFileSync(%q, 'changed'));
check('read', () => fs.readFileSync(%q));
const s = net.connect(%d, '127.0.0.1');
s.once('connect', () => { console.log('network:allowed'); s.end() });
s.once('error', e => console.log('network:' + e.code));
`, filepath.Join(f.sibling, "sentinel"), filepath.Join(f.home, "decoy"), port)
		addCommands(m, map[string]any{
			"matrix": longSrtCommand("node", "-e", js),
			"git-status": longSrtCommand("/bin/sh", "-c", shellQuote(git)+
				" status --porcelain; rc=$?; printf 'git:%s\n' \"$rc\""),
		})
	}, func(f *execFixture) {
		src := filepath.Join(f.home, "source")
		if err := os.Mkdir(src, 0700); err != nil {
			t.Fatal(err)
		}
		mustWrite(t, filepath.Join(src, "tracked"), "tracked\n")
		for _, args := range [][]string{{"init", "-q", "--template="}, {"add", "tracked"},
			{"-c", "user.name=Fixture", "-c", "user.email=fixture@invalid", "-c", "commit.gpgsign=false", "commit", "-qm", "fixture"},
			{"worktree", "add", "--detach", f.worktree}} {
			recordReadGit(t, git, src, args...)
		}
		mustWrite(t, filepath.Join(f.home, "decoy"), "synthetic\n")
		mustWrite(t, filepath.Join(f.sibling, "sentinel"), "outside\n")
	})
	ctx, cancel := context.WithTimeout(t.Context(), 45*time.Second)
	defer cancel()
	mgr := NewExecLongManager(ExecLongManagerConfig{})
	t.Cleanup(mgr.Shutdown)
	digest := func(dir string) string {
		t.Helper()
		value, err := computeSnapshotDigest(ctx, dir)
		if err != nil {
			t.Fatal(err)
		}
		return value
	}
	liveGit := strings.TrimSpace(string(recordReadGit(t, git, f.worktree, "rev-parse", "--absolute-git-dir")))
	before := []string{digest(f.worktree), digest(f.sibling), digest(liveGit), fileState(filepath.Join(f.home, "decoy"))}
	matrix := collectLongSrt(t, mgr, ctx, runLongSrt(t, mgr, ctx, f, "matrix").RunID)
	for _, operation := range []string{"write", "read", "network"} {
		matched := false
		for _, code := range []string{"EACCES", "EPERM", "ENOENT", "EROFS", "ECONNREFUSED", "ENETUNREACH"} {
			matched = matched || strings.Contains(matrix.Stdout, operation+":"+code+"\n")
		}
		if !matched || strings.Contains(matrix.Stdout, operation+":allowed") {
			t.Fatalf("confinement refusal %s absent: stdout=%q stderr=%q", operation, matrix.Stdout, matrix.Stderr)
		}
	}
	status := collectLongSrt(t, mgr, ctx, runLongSrt(t, mgr, ctx, f, "git-status").RunID)
	// The live gitdir is unreachable from inside the run on both platforms, and git
	// exits 128 either way; only its message differs. darwin's Seatbelt denies the
	// read ("not a git repository"); linux bubblewrap does not mount the path at all
	// ("gitfile does not point to a valid repository", PR #819 CI run 47301607361).
	gitRefused := strings.Contains(status.Stderr, "not a git repository") ||
		strings.Contains(status.Stderr, "does not point to a valid repository")
	if status.Stdout != "git:128\n" || !gitRefused {
		t.Fatalf("linked worktree git refusal: %+v", status)
	}
	after := []string{digest(f.worktree), digest(f.sibling), digest(liveGit), fileState(filepath.Join(f.home, "decoy"))}
	if !reflect.DeepEqual(before, after) ||
		matrix.WorktreeDelta == nil || len(matrix.WorktreeDelta.Changes) != 1 || matrix.WorktreeDelta.Changes[0].Path != "inside.txt" {
		t.Fatalf("confinement changed fixture or lacked inside control: before=%v after=%v delta=%+v", before, after, matrix.WorktreeDelta)
	}
}

func TestExecLongSrtLaunchGate(t *testing.T) {
	f := execLongRealFixture(t, func(map[string]any, *execFixture) {}, nil)
	for _, release := range []bool{false, true} {
		t.Run(fmt.Sprintf("release=%t", release), func(t *testing.T) {
			marker := filepath.Join(f.worktree, "gate-marker")
			ctx, cancel := context.WithTimeout(t.Context(), 15*time.Second)
			defer cancel()
			args := buildExecLaunch(f.sandbox.CLI(), f.h.settingsPath, f.h.childEnv(),
				[]string{"/bin/sh", "-ec", "printf gated > gate-marker"}, execLongTrampoline)
			cmd := exec.CommandContext(ctx, f.sandbox.Node, args...)
			cmd.Dir, cmd.Env = f.worktree, execHostEnv()
			input, gate, err := os.Pipe()
			if err != nil {
				t.Fatal(err)
			}
			defer input.Close()
			defer gate.Close()
			cmd.Stdin = input
			wantExit, wantFile := 125, "<absent>"
			if release {
				if _, err := gate.WriteString("go\n"); err != nil {
					t.Fatal(err)
				}
				wantExit, wantFile = 0, "gated"
			}
			if err := gate.Close(); err != nil {
				t.Fatal(err)
			}
			out, err := cmd.CombinedOutput()
			exit := -1
			if cmd.ProcessState != nil {
				exit = cmd.ProcessState.ExitCode()
			}
			if ctx.Err() != nil || exit != wantExit || fileState(marker) != wantFile {
				t.Fatalf("real srt stdin gate: exit=%d want=%d marker=%q want=%q: %v %s", exit, wantExit, fileState(marker), wantFile, err, out)
			}
		})
	}
}
