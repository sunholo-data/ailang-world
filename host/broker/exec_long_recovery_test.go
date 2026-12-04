package broker

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func seedLongRecord(t *testing.T, state, status, id string) (string, execLongRecord) {
	t.Helper()
	r := execLongRecord{Schema: execLongRecordSchema, RunID: strings.Repeat(id, 32),
		Episode: "ep", Status: status, Command: "quick", CreatedAtMS: 1000}
	if status == execLongGated || status == ExecLongStatusRunning {
		r.PID, r.PGID, r.Birth = 9123, 9123, "recorded-birth"
	}
	path := execLongRecordPath(state, r.Episode, r.RunID)
	if err := writeRunRecord(path, r, nil); err != nil {
		t.Fatal(err)
	}
	return path, r
}

func recoverStub(t *testing.T, state string, identity func(int) (string, bool)) (*ExecLongManager, ExecLongRecovery) {
	t.Helper()
	m := NewExecLongManager(ExecLongManagerConfig{})
	report, err := m.recover(state, time.Unix(100, 0), identity, func(pgid int) error {
		t.Fatalf("unexpected signal to group %d", pgid)
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	return m, report
}

func assertRecoveredAbandoned(t *testing.T, path, reason string) {
	t.Helper()
	r := readLongRecord(t, path)
	if r.Status != ExecLongStatusAbandoned || r.Reason != reason || r.Result != nil {
		t.Fatalf("recovered row = %+v, want abandoned with %q", r, reason)
	}
}

func TestExecLongRecoverPIDReuseGuard(t *testing.T) {
	state := canonicalTempDir(t)
	gated, _ := seedLongRecord(t, state, execLongGated, "a")
	running, _ := seedLongRecord(t, state, ExecLongStatusRunning, "b")
	reads := 0
	_, report := recoverStub(t, state, func(pid int) (string, bool) {
		reads++
		if pid != 9123 {
			t.Fatalf("unexpected pid %d", pid)
		}
		return "different-birth", true
	})
	if reads != 2 || report.Abandoned != 2 || len(report.Issues) != 0 {
		t.Fatalf("PID reuse report = %+v, reads=%d", report, reads)
	}
	assertRecoveredAbandoned(t, gated, "daemon restarted before launch")
	assertRecoveredAbandoned(t, running, "daemon restarted")
}

func TestExecLongRecoverDeadPID(t *testing.T) {
	state := canonicalTempDir(t)
	path, _ := seedLongRecord(t, state, ExecLongStatusRunning, "a")
	_, report := recoverStub(t, state, func(int) (string, bool) { return "", false })
	if report.Abandoned != 1 || len(report.Issues) != 0 {
		t.Fatalf("dead PID report = %+v", report)
	}
	assertRecoveredAbandoned(t, path, "daemon restarted")
}

func TestExecLongRecoverRefusesOutsideStatePaths(t *testing.T) {
	state, other := canonicalTempDir(t), canonicalTempDir(t)
	path, r := seedLongRecord(t, state, execLongIntent, "a")
	want := filepath.Join(other, "keep")
	longWrite(t, want, "unchanged")
	if err := os.Mkdir(filepath.Join(state, "exec"), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(other, filepath.Join(state, "exec", "redirect")); err != nil {
		t.Fatal(err)
	}
	r.Staged = execLongStaged{RunDir: other, SettingsPath: filepath.Join(state, "exec", "redirect", "keep"), GitDir: other}
	if err := writeRunRecord(path, r, nil); err != nil {
		t.Fatal(err)
	}
	_, report := recoverStub(t, state, func(int) (string, bool) {
		t.Fatal("looked up identity for intent")
		return "", false
	})
	if len(report.Issues) != 3 || report.Abandoned != 1 || longRead(t, want) != "unchanged" {
		t.Fatalf("confinement report = %+v", report)
	}
	for _, issue := range report.Issues {
		if !strings.HasPrefix(issue.Error(), "refused run artifact") {
			t.Fatalf("wrong refusal class: %v", issue)
		}
	}
	assertRecoveredAbandoned(t, path, "daemon restarted before launch")
}

func TestExecLongRecoverRemovesTempFiles(t *testing.T) {
	state := canonicalTempDir(t)
	path, _ := seedLongRecord(t, state, execLongIntent, "a")
	torn := filepath.Join(filepath.Dir(path), ".torn.json.tmp")
	longWrite(t, torn, "partial")
	_, report := recoverStub(t, state, func(int) (string, bool) { return "", false })
	if _, err := os.Stat(torn); !os.IsNotExist(err) || report.TempRemoved != 1 || report.Loaded != 1 {
		t.Fatalf("temp file = %v, report = %+v", err, report)
	}
	assertRecoveredAbandoned(t, path, "daemon restarted before launch")
}

func TestExecLongRecoverMalformedEntry(t *testing.T) {
	state := canonicalTempDir(t)
	path, _ := seedLongRecord(t, state, execLongIntent, "b")
	junk := filepath.Join(filepath.Dir(path), strings.Repeat("a", 32)+".json")
	longWrite(t, junk, "x")
	_, report := recoverStub(t, state, func(int) (string, bool) { return "", false })
	if len(report.Issues) != 1 || !strings.Contains(report.Issues[0].Error(), junk) ||
		report.Loaded != 1 || longRead(t, junk) != "x" {
		t.Fatalf("malformed record report = %+v", report)
	}
	assertRecoveredAbandoned(t, path, "daemon restarted before launch")
}

func TestExecLongCollectFromRegistryAfterRestart(t *testing.T) {
	f := newExecLongFixture(t, nil, ExecLongManagerConfig{})
	run := startLongGit(t, f, f.startReq(t, "ep", "quick"))
	ctx := boundedTestContext(t)
	first, err := f.mgr.Collect(ctx, "ep", run.runID, 8000, false)
	if err != nil || first.Result == nil {
		t.Fatalf("initial terminal result: %+v, %v", first, err)
	}
	bytesBefore := longRead(t, run.recordPath)
	m := NewExecLongManager(ExecLongManagerConfig{})
	report, err := m.Recover(f.state)
	if err != nil || report.Loaded != 1 || report.Abandoned != 0 || len(report.Issues) != 0 {
		t.Fatalf("recover = %+v, %v", report, err)
	}
	out, err := m.Collect(ctx, "ep", run.runID, 0, false)
	if err != nil || !bytes.Equal(longJSON(t, first), longJSON(t, out)) {
		t.Fatalf("recovered collect = %+v, want %+v (%v)", out, first, err)
	}
	for _, owner := range []*ExecLongManager{f.mgr, m} {
		out, err := owner.Collect(ctx, "other", run.runID, 0, true)
		requireRefusalCode(t, err, ExecLongRefusalOwnership)
		if out != nil || owner.ActiveCount() != 0 || longRead(t, run.recordPath) != bytesBefore {
			t.Fatalf("foreign collect changed state: %+v", out)
		}
	}
	// The timer is injected into the sweep. The registry still answers after
	// dropping the terminal object from the hot run table.
	f.mgr.mu.Lock()
	f.mgr.pruneRunsLocked(run.endedAt.Add(execLongRetention + time.Millisecond))
	hot := f.mgr.runs[run.runID]
	f.mgr.mu.Unlock()
	out, err = f.mgr.Collect(ctx, "ep", run.runID, 0, false)
	if hot != nil || err != nil || !bytes.Equal(longJSON(t, first), longJSON(t, out)) {
		t.Fatalf("pruned result = %+v, %v, hot=%v", out, err, hot != nil)
	}
	expired, err := m.recover(f.state, run.endedAt.Add(execLongRetention+time.Second), nil, nil)
	if err != nil || expired.Expired != 1 {
		t.Fatalf("expired report = %+v, %v", expired, err)
	}
	out, err = m.Collect(ctx, "ep", run.runID, 0, false)
	requireRefusalCode(t, err, ExecLongRefusalNotFound)
	if _, err := os.Stat(run.recordPath); out != nil || !os.IsNotExist(err) {
		t.Fatalf("expired registry result=%+v record stat=%v", out, err)
	}
}

func longJSON(t *testing.T, data any) []byte {
	t.Helper()
	b, err := json.Marshal(data)
	if err != nil {
		t.Fatal(err)
	}
	return b
}
