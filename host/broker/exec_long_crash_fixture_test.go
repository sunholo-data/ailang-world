package broker

import (
	"encoding/json"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"syscall"
	"testing"
	"time"

	"github.com/sunholo-data/ailang-world/host/agentrun"
	"github.com/sunholo-data/ailang-world/host/procbound"
)

type longCrashReady struct {
	State, Path  string
	Record       execLongRecord
	Sibling      int
	SiblingBirth string
}

func TestLongRunHelperProcess(t *testing.T) {
	mode, dir := os.Getenv("WORLD_LONG_CRASH_MODE"), os.Getenv("WORLD_LONG_CRASH_DIR")
	if mode == "" {
		t.Skip("re-executed by the exec-long crash cases")
	}
	marker, status := filepath.Join(dir, "marker"), filepath.Join(dir, "status")
	f := newExecLongFixture(t, func(p map[string]any) {
		p["commands"].(map[string]any)["quick"] = map[string]any{
			"argv":            []any{"/bin/sh", "-c", "echo started > " + shellQuote(marker) + "; exec /bin/sleep 60"},
			"long_timeout_ms": 60000,
		}
	}, ExecLongManagerConfig{})
	node := longRead(t, f.sandbox.Node)
	tail := "\"$@\"\nrc=$?\nprintf '%s\\n' \"$rc\" > " + shellQuote(status) + "\nexit \"$rc\"\n"
	if mode == "gated" {
		// Hold the stub before it reads stdin so EOF cannot race the
		// identity-match branch in Recover.
		tail = strings.Replace(tail, "exit \"$rc\"\n", "exec /bin/sleep 60\n", 1)
	}
	node = strings.Replace(node, "exec \"$@\"\n", tail, 1)
	if err := os.WriteFile(f.sandbox.Node, []byte(node), 0o755); err != nil {
		t.Fatal(err)
	}
	var err error
	f.sandbox.NodeSHA256, err = sha256File(f.sandbox.Node)
	if err != nil {
		t.Fatal(err)
	}
	req := f.startReq(t, "ep", "quick")
	repo := canonicalTempDir(t)
	longWrite(t, filepath.Join(repo, "README.md"), "fixture")
	longGit(t, repo, "init", "-q")
	longGit(t, repo, "add", "README.md")
	longGit(t, repo, "commit", "-qm", "base")
	if err := os.RemoveAll(req.Worktree); err != nil {
		t.Fatal(err)
	}
	longGit(t, repo, "worktree", "add", "-qb", "fixture", req.Worktree)
	ready := func(rec execLongRecord) {
		row := longCrashReady{State: f.state, Path: execLongRecordPath(f.state, req.Episode, rec.RunID), Record: rec}
		if mode == "sole" {
			sibling := exec.Command("/bin/sleep", "60")
			sibling.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
			if err := sibling.Start(); err != nil {
				t.Fatal(err)
			}
			t.Cleanup(func() { _ = sibling.Process.Kill(); _ = sibling.Wait() })
			row.Sibling = sibling.Process.Pid
			row.SiblingBirth, _ = agentrun.ProcessIdentity(row.Sibling)
		}
		tmp := filepath.Join(dir, "ready.tmp")
		longWrite(t, tmp, string(longJSON(t, row)))
		if err := os.Rename(tmp, filepath.Join(dir, "ready")); err != nil {
			t.Fatal(err)
		}
		<-boundedTestContext(t).Done()
		t.Fatal("crash controller did not kill helper before deadline")
	}
	ctx := observeLong(t, func(event string, rec execLongRecord) error {
		if (mode == "intent" && event == "beforeGatedRecord") ||
			(mode == "gated" && event == "write-running") ||
			(mode == "sole" && event == "beforeRelease") {
			ready(rec)
		}
		return nil
	})
	out, err := f.mgr.Start(ctx, req)
	if err != nil {
		t.Fatal(err)
	}
	if mode != "released" {
		t.Fatalf("missed pause for %q", mode)
	}
	waitLongCrash(t, func() bool {
		_, err := os.Stat(marker)
		return err == nil
	}, "launched command marker")
	ready(readLongRecord(t, execLongRecordPath(f.state, req.Episode, out.RunID)))
}

func waitLongCrash(t *testing.T, pred func() bool, label string) {
	t.Helper()
	limit := time.Now().Add(10 * time.Second)
	if d, ok := t.Deadline(); ok && d.Before(limit) {
		limit = d
	}
	timer := time.NewTimer(time.Until(limit))
	defer timer.Stop()
	tick := time.NewTicker(10 * time.Millisecond)
	defer tick.Stop()
	for !pred() {
		select {
		case <-timer.C:
			t.Fatalf("deadline waiting for %s", label)
		case <-tick.C:
		}
	}
}

func crashLongRun(t *testing.T, mode, state string) (string, longCrashReady) {
	t.Helper()
	exe, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	dir := canonicalTempDir(t)
	cmd := exec.Command(exe, "-test.run=^TestLongRunHelperProcess$", "-test.timeout=35s")
	cmd.Env = []string{"PATH=" + os.Getenv("PATH"), "TMPDIR=" + dir, "HOME=" + dir,
		"WORLD_LONG_CRASH_MODE=" + mode, "WORLD_LONG_CRASH_DIR=" + dir}
	log, err := os.Create(filepath.Join(dir, "helper.log"))
	if err != nil {
		t.Fatal(err)
	}
	defer log.Close()
	cmd.Stdout, cmd.Stderr = log, log
	if err := cmd.Start(); err != nil {
		t.Fatalf("start crash helper: %v", err)
	}
	var waitErr error
	done := make(chan struct{})
	go func() { waitErr = cmd.Wait(); close(done) }()
	var ready longCrashReady
	t.Cleanup(func() {
		if cmd.Process != nil {
			_ = cmd.Process.Kill()
		}
		waitLongCrash(t, func() bool {
			select {
			case <-done:
				return true
			default:
				return false
			}
		}, "helper reap")
		for _, process := range []struct {
			pid   int
			birth string
		}{{ready.Record.PID, ready.Record.Birth}, {ready.Sibling, ready.SiblingBirth}} {
			if birth, live := agentrun.ProcessIdentity(process.pid); live && birth == process.birth {
				if err := killGroup(process.pid); err != nil && !errors.Is(err, syscall.ESRCH) {
					t.Errorf("cleanup owned group %d: %v", process.pid, err)
				}
			}
			if process.pid > 1 {
				waitLongCrash(t, func() bool { return procbound.GroupEmpty(process.pid) }, "owned group reap")
			}
		}
	})
	waitLongCrash(t, func() bool {
		select {
		case <-done:
			t.Fatalf("crash helper terminated before readiness: %v\n%s", waitErr, longRead(t, log.Name()))
		default:
		}
		b, err := os.ReadFile(filepath.Join(dir, "ready"))
		return err == nil && json.Unmarshal(b, &ready) == nil
	}, "helper readiness")
	r := readLongRecord(t, ready.Path)
	if r.Status != state || ready.Record.PID < 2 || ready.Record.PID != ready.Record.PGID {
		t.Fatalf("crash precondition: disk %+v handshake %+v, want %s", r, ready, state)
	}
	if birth, live := agentrun.ProcessIdentity(ready.Record.PID); !live || birth != ready.Record.Birth {
		t.Fatalf("crash precondition: owned gated/long process vanished (%q)", birth)
	}
	if err := cmd.Process.Kill(); err != nil {
		t.Fatalf("SIGKILL helper: %v", err)
	}
	waitLongCrash(t, func() bool {
		select {
		case <-done:
			return true
		default:
			return false
		}
	}, "SIGKILL helper reap")
	var exit *exec.ExitError
	if !errors.As(waitErr, &exit) || exit.Sys().(syscall.WaitStatus).Signal() != syscall.SIGKILL {
		t.Fatalf("helper was not SIGKILLed: %v", waitErr)
	}
	return dir, ready
}

func requireCrashAbandoned(t *testing.T, ready longCrashReady, reason string) {
	t.Helper()
	fresh := NewExecLongManager(ExecLongManagerConfig{})
	report, err := fresh.Recover(ready.State)
	if err != nil || len(report.Issues) != 0 || report.Abandoned != 1 {
		t.Fatalf("crash recovery = %+v, %v", report, err)
	}
	if !procbound.GroupEmpty(ready.Record.PGID) {
		t.Fatalf("recovered process group %d is not empty", ready.Record.PGID)
	}
	for _, path := range []string{ready.Record.Staged.RunDir, ready.Record.Staged.SettingsPath, ready.Record.Staged.GitDir} {
		if _, err := os.Lstat(path); !errors.Is(err, os.ErrNotExist) {
			t.Fatalf("recovery left artifact %q: %v", path, err)
		}
	}
	out, err := fresh.Collect(boundedTestContext(t), "ep", ready.Record.RunID, 0, false)
	if err != nil || out.Status != ExecLongStatusAbandoned || out.Reason != reason || out.Result != nil {
		t.Fatalf("crash collect = %+v, %v, want %q", out, err, reason)
	}
}
