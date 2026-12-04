package broker

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
	"testing"
	"time"

	"github.com/sunholo-data/ailang-world/host/agentrun"
	"github.com/sunholo-data/ailang-world/host/procbound"
)

func gatedFixture(t *testing.T, marker string) (*execLongFixture, ExecLongStartRequest) {
	t.Helper()
	f := newExecLongFixture(t, func(p map[string]any) {
		p["commands"].(map[string]any)["quick"] = map[string]any{
			"argv":            []any{"/bin/sh", "-c", "wc -c > " + shellQuote(marker)},
			"long_timeout_ms": 30000,
		}
	}, ExecLongManagerConfig{})
	return f, f.startReq(t, "ep", "quick")
}

func fakeLongGateSandbox(t *testing.T, f *execLongFixture, script string) *ExecSandbox {
	t.Helper()
	node, _ := fakeNode(t, "#!/bin/sh\n"+script)
	tree := fakeSrtTree(t, "0.0.0-test", "// stub cli\n")
	sandbox, err := ArchiveExecSandbox(ExecSandboxConfig{
		NodeModules: tree,
		Node:        node,
		StateDir:    f.state,
		Pin:         fakePin(t, tree),
	})
	if err != nil {
		t.Fatalf("ArchiveExecSandbox: %v", err)
	}
	return sandbox
}

func TestExecLongGateHoldsUntilRelease(t *testing.T) {
	marker := filepath.Join(t.TempDir(), "marker")
	f, req := gatedFixture(t, marker)
	called := false
	ctx := observeLong(t, func(event string, rec execLongRecord) error {
		if event != "beforeRelease" {
			return nil
		}
		called = true
		if _, live := agentrun.ProcessIdentity(rec.PID); !live {
			t.Fatal("gated child is not alive")
		}
		if _, err := os.Stat(marker); !errors.Is(err, os.ErrNotExist) {
			t.Fatalf("command ran before release: %v", err)
		}
		if onDisk := readLongRecord(t, execLongRecordPath(f.state, "ep", rec.RunID)); onDisk.Status != ExecLongStatusRunning {
			t.Fatalf("release without durable running: %+v", onDisk)
		}
		return nil
	})
	res, err := f.mgr.Start(ctx, req)
	if err != nil || !called {
		t.Fatalf("never reached gate release: %+v, %v", res, err)
	}
	out, err := f.mgr.Collect(ctx, "ep", res.RunID, 8000, false)
	if err != nil || out.Result == nil || out.Result.ExitCode == nil || *out.Result.ExitCode != 0 {
		t.Fatalf("released command did not finish: %+v, %v", out, err)
	}
	if n := strings.TrimSpace(longRead(t, marker)); n != "0" {
		t.Fatalf("command stdin had %s bytes after release", n)
	}
	args := strings.Split(longRead(t, filepath.Join(f.base, "stub.argv")), "\x00")
	if len(args) < 11 || args[6] != execLongTrampoline || args[7] != "world-exec" ||
		!strings.Contains(strings.Join(args[8:], " "), "wc -c") {
		t.Fatalf("launch args: %q", args)
	}
}

func TestExecLongReleaseAfterChildExitCommitsAndCollects(t *testing.T) {
	marker := filepath.Join(t.TempDir(), "marker")
	f, req := gatedFixture(t, marker)
	exitNow := filepath.Join(f.base, "exit-now")
	req.Sandbox = fakeLongGateSandbox(t, f, "while [ ! -f "+shellQuote(exitNow)+" ]; do /bin/sleep 0.01; done\n"+
		"printf 'sandbox stdout'; printf 'sandbox stderr' >&2; exit 42\n")
	var pgid int
	ctx := observeLong(t, func(event string, rec execLongRecord) error {
		if event != "beforeRelease" {
			return nil
		}
		pgid = rec.PGID
		if err := os.WriteFile(exitNow, nil, 0o600); err != nil {
			t.Fatal(err)
		}
		// ProcessIdentity excludes zombies. Once the node exits, its gate
		// read end is closed and the release write must return EPIPE.
		for deadline := time.Now().Add(5 * time.Second); time.Now().Before(deadline); {
			if _, live := agentrun.ProcessIdentity(rec.PID); !live {
				return nil
			}
			time.Sleep(10 * time.Millisecond)
		}
		t.Fatal("sandbox node did not exit before gate release")
		return nil
	})
	started, err := f.mgr.Start(ctx, req)
	if err != nil || started == nil || started.Status != ExecLongStatusRunning {
		t.Fatalf("Start after sandbox exit = %+v, %v, want running", started, err)
	}
	out, err := f.mgr.Collect(ctx, req.Episode, started.RunID, 8000, false)
	if err != nil || out.Status != ExecLongStatusFinished || out.Result == nil ||
		out.Result.ExitCode == nil || *out.Result.ExitCode != 42 ||
		out.Result.Stdout != "sandbox stdout" || out.Result.Stderr != "sandbox stderr" {
		t.Fatalf("Collect after sandbox exit = %+v, %v, want exit 42 and sandbox output", out, err)
	}
	if _, err := os.Stat(marker); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("command ran after sandbox exit: %v", err)
	}
	if !procbound.GroupEmpty(pgid) {
		t.Fatalf("sandbox group %d remains after collection", pgid)
	}
}

func TestExecLongStartDeadlineKillsGatedChild(t *testing.T) {
	marker := filepath.Join(t.TempDir(), "marker")
	f, req := gatedFixture(t, marker)
	var gated execLongRecord
	var cancel context.CancelFunc
	ctx, cancel := context.WithCancel(observeLong(t, func(event string, rec execLongRecord) error {
		if event == "beforeRelease" {
			gated = rec
			cancel()
		}
		return nil
	}))
	defer cancel()
	if out, err := f.mgr.Start(ctx, req); out != nil || !errors.Is(err, context.Canceled) || gated.PGID == 0 {
		t.Fatalf("Start released after cancellation: %+v, %v", out, err)
	}
	requireLongGone(t, f, gated, marker)
}

func TestExecLongStartDeadlineGroupEmptyWithForkedMember(t *testing.T) {
	marker := filepath.Join(t.TempDir(), "marker")
	f, req := gatedFixture(t, marker)
	memberPath := filepath.Join(f.base, "member-pid")
	memberGate := filepath.Join(f.base, "member-gate")
	if err := syscall.Mkfifo(memberGate, 0o600); err != nil {
		t.Fatal(err)
	}
	req.Sandbox = fakeLongGateSandbox(t, f, "(IFS= read -r hold < "+shellQuote(memberGate)+") >/dev/null 2>&1 &\n"+
		"printf '%s\\n' \"$!\" > "+shellQuote(memberPath)+"\n"+
		"shift 4\nexec \"$@\"\n")
	var gated execLongRecord
	var cancel context.CancelFunc
	ctx, cancel := context.WithCancel(observeLong(t, func(event string, rec execLongRecord) error {
		if event != "beforeRelease" {
			return nil
		}
		for deadline := time.Now().Add(5 * time.Second); time.Now().Before(deadline); {
			data, err := os.ReadFile(memberPath)
			if err != nil && !errors.Is(err, os.ErrNotExist) {
				t.Fatal(err)
			}
			if pid, err := strconv.Atoi(strings.TrimSpace(string(data))); err == nil {
				pgid, err := syscall.Getpgid(pid)
				if err != nil || pid == rec.PID || pgid != rec.PGID {
					t.Fatalf("forked member %d: group %d, %v, want %d", pid, pgid, err, rec.PGID)
				}
				gated = rec
				// Stage the group signal so the forked member outlives the
				// leader's reap even on hosts that reap orphans promptly.
				originalKill := killGroup
				drained := make(chan error, 1)
				killGroup = func(group int) error {
					if group != rec.PGID {
						return originalKill(group)
					}
					err := syscall.Kill(rec.PID, syscall.SIGKILL)
					go func() {
						for deadline := time.Now().Add(time.Second); time.Now().Before(deadline); {
							if errors.Is(syscall.Kill(rec.PID, 0), syscall.ESRCH) {
								break
							}
							time.Sleep(10 * time.Millisecond)
						}
						time.Sleep(250 * time.Millisecond)
						drained <- originalKill(group)
					}()
					return err
				}
				t.Cleanup(func() {
					killGroup = originalKill
					select {
					case err := <-drained:
						if err != nil && !errors.Is(err, syscall.ESRCH) {
							t.Errorf("terminate fixture member: %v", err)
						}
					case <-time.After(2 * time.Second):
						_ = originalKill(rec.PGID)
						t.Error("timed out terminating fixture member")
					}
					waitForGroupEmpty(t, rec.PGID, 2*time.Second)
				})
				cancel()
				return nil
			}
			time.Sleep(10 * time.Millisecond)
		}
		t.Fatal("sandbox node did not fork before gate release")
		return nil
	}))
	defer cancel()
	if out, err := f.mgr.Start(ctx, req); out != nil || !errors.Is(err, context.Canceled) || gated.PGID == 0 {
		t.Fatalf("Start released after cancellation: %+v, %v", out, err)
	}
	requireLongGone(t, f, gated, marker)
}

func TestExecLongStartRefusesAfterDeadline(t *testing.T) {
	marker := filepath.Join(t.TempDir(), "marker")
	f, req := gatedFixture(t, marker)
	ctx, cancel := context.WithCancelCause(boundedTestContext(t))
	defer cancel(nil)
	var intent execLongRecord
	ctx = context.WithValue(ctx, execLongObserverKey{}, func(event string, rec execLongRecord) error {
		if event == "intent" {
			intent = rec
		}
		return nil
	})
	f.mgr.cloneFn = func(ctx context.Context, src, dst string, cap int64) error {
		err := copySnapshotTree(ctx, src, dst, cap)
		cancel(context.DeadlineExceeded)
		return err
	}
	if out, err := f.mgr.Start(ctx, req); out != nil || !errors.Is(err, context.Canceled) ||
		!errors.Is(context.Cause(ctx), context.DeadlineExceeded) || intent.RunID == "" {
		t.Fatalf("Start did not refuse late snapshot: %+v, %v", out, err)
	}
	requireLongGone(t, f, intent, marker)
	if _, err := os.Stat(filepath.Join(f.base, "stub.calls")); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("sandbox node started despite expired caller: %v", err)
	}
}

// The plain worktree's probes finish without calling Err. The first
// cancellation check after publishing the settings is the spawn boundary.
type longDeadlineAfterSettings struct {
	context.Context
	glob string
}

func (c longDeadlineAfterSettings) Err() error {
	if paths, _ := filepath.Glob(c.glob); len(paths) != 0 {
		return context.DeadlineExceeded
	}
	return c.Context.Err()
}

func TestExecLongStartChecksCtxImmediatelyBeforeSpawn(t *testing.T) {
	marker := filepath.Join(t.TempDir(), "marker")
	f, req := gatedFixture(t, marker)
	var intent execLongRecord
	spawned := false
	ctx := observeLong(t, func(event string, rec execLongRecord) error {
		switch event {
		case "intent":
			intent = rec
		case "beforeGatedRecord":
			spawned = true
		}
		return nil
	})
	out, err := f.mgr.Start(longDeadlineAfterSettings{Context: ctx, glob: filepath.Join(f.state, "exec", "*.srt.json")}, req)
	if out != nil || !errors.Is(err, context.DeadlineExceeded) || spawned || intent.RunID == "" {
		t.Fatalf("Start crossed expired spawn boundary: %+v, %v, spawned=%t", out, err, spawned)
	}
	requireLongGone(t, f, intent, marker)
}
