package broker

import (
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"testing"

	"github.com/sunholo-data/ailang-world/host/agentrun"
)

func TestExecLongIntentBeforeArtifacts(t *testing.T) {
	f, req, release, _ := longGitFixture(t, "linked", "echo run > run.txt")
	var events []string
	ctx := observeLong(t, func(event string, rec execLongRecord) error {
		switch event {
		case "intent", "mkdir", "beforeGatedRecord", "gated", "running", "beforeRelease":
			events = append(events, event)
		}
		if event == "intent" || event == "mkdir" {
			onDisk := readLongRecord(t, execLongRecordPath(f.state, req.Episode, rec.RunID))
			if onDisk.Status != execLongIntent || onDisk.Staged != rec.Staged || onDisk.Staged.BaseSHA == "" ||
				onDisk.Staged.RunDir == "" || onDisk.Staged.SettingsPath == "" || onDisk.Staged.GitDir == "" {
				t.Fatalf("intent lost staged paths or base: %+v", onDisk)
			}
			if event == "intent" {
				if _, err := os.Stat(rec.Staged.RunDir); !errors.Is(err, os.ErrNotExist) {
					t.Fatalf("intent written after artifact: %v", err)
				}
			}
		}
		return nil
	})
	resp, err := f.mgr.Start(ctx, req)
	want := []string{"intent", "mkdir", "beforeGatedRecord", "gated", "running", "beforeRelease"}
	if err != nil || !reflect.DeepEqual(events, want) {
		t.Fatalf("events = %v, Start error = %v", events, err)
	}
	longWrite(t, release, "go")
	if out, err := f.mgr.Collect(ctx, req.Episode, resp.RunID, 8000, false); err != nil || out.Status != ExecLongStatusFinished {
		t.Fatalf("released run did not finish: %+v, %v", out, err)
	}
}

func TestExecLongRegistryGatedRecord(t *testing.T) {
	f := newExecLongFixture(t, nil, ExecLongManagerConfig{})
	req := f.startReq(t, "ep", "quick")
	var gated execLongRecord
	ctx := observeLong(t, func(event string, rec execLongRecord) error {
		path := execLongRecordPath(f.state, req.Episode, rec.RunID)
		if event == "gated" {
			gated = readLongRecord(t, path)
		}
		if event == "beforeRelease" {
			running := readLongRecord(t, path)
			birth, live := agentrun.ProcessIdentity(rec.PID)
			if gated.Status != execLongGated || running.Status != ExecLongStatusRunning ||
				!live || birth == "" || running.Birth != birth || gated.Birth != birth ||
				gated.PID != rec.PID || running.PGID != running.PID || gated.PGID != running.PGID {
				t.Fatalf("durable records mismatch process: gated %+v running %+v live=%v birth=%q", gated, running, live, birth)
			}
			for name, mode := range map[string]os.FileMode{path: 0o600, filepath.Dir(path): 0o700} {
				st, err := os.Stat(name)
				if err != nil || st.Mode().Perm() != mode {
					t.Fatalf("record permissions %s: %v, %v", name, st, err)
				}
			}
		}
		return nil
	})
	if _, err := f.mgr.Start(ctx, req); err != nil || gated.Status == "" {
		t.Fatalf("Start = %v, gated = %+v", err, gated)
	}
}

func TestExecLongRegistryWriteFailureKillsRun(t *testing.T) {
	for _, state := range []string{execLongIntent, execLongGated, ExecLongStatusRunning} {
		t.Run(state, func(t *testing.T) {
			marker := filepath.Join(t.TempDir(), "marker")
			f, req, release, _ := longGitFixture(t, "linked", "echo run > "+shellQuote(marker))
			longWrite(t, release, "ready")
			var interrupted execLongRecord
			injected := errors.New("injected registry write failure")
			ctx := observeLong(t, func(event string, rec execLongRecord) error {
				if event == "write-"+state {
					interrupted = rec
					return injected
				}
				return nil
			})
			if out, err := f.mgr.Start(ctx, req); out != nil || !errors.Is(err, injected) || interrupted.Status != state {
				t.Fatalf("Start did not report %s write failure: %+v, %v", state, out, err)
			}
			requireLongGone(t, f, interrupted, marker)
		})
	}
}

func TestExecLongRegistryTerminalRewrite(t *testing.T) {
	f := newExecLongFixture(t, nil, ExecLongManagerConfig{})
	run := startLongGit(t, f, f.startReq(t, "ep", "quick"))
	if _, err := f.mgr.Collect(boundedTestContext(t), "ep", run.runID, 8000, false); err != nil {
		t.Fatal(err)
	}
	rec := readLongRecord(t, run.recordPath)
	if rec.Status != ExecLongStatusFinished || rec.Result == nil || rec.Result.ExitCode == nil ||
		*rec.Result.ExitCode != 0 || rec.EndedAtMS < rec.StartedAtMS {
		t.Fatalf("terminal record = %+v", rec)
	}
}

func TestExecLongShutdownPersistsAbandoned(t *testing.T) {
	f := newExecLongFixture(t, nil, ExecLongManagerConfig{})
	run := startLongGit(t, f, f.startReq(t, "ep", "sleep-long"))
	f.mgr.Shutdown()
	rec := readLongRecord(t, run.recordPath)
	if rec.Status != ExecLongStatusAbandoned || rec.Reason != "daemon restarted" || rec.Result != nil {
		t.Fatalf("shutdown record = %+v", rec)
	}
}
