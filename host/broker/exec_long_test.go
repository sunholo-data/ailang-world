package broker

import (
	"context"
	"encoding/json"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/sunholo-data/ailang-world/host/procbound"
)

type execLongFixture struct {
	base    string
	root    string
	state   string
	home    string
	sandbox *ExecSandbox
	profile *ExecProfile
	mgr     *ExecLongManager
}

func newExecLongFixture(t *testing.T, mutateProfile func(m map[string]any), cfg ExecLongManagerConfig) *execLongFixture {
	t.Helper()
	base := canonicalTempDir(t)
	f := &execLongFixture{
		base:  base,
		root:  filepath.Join(base, "workspace"),
		state: filepath.Join(base, "state"),
		home:  filepath.Join(base, "home"),
	}
	for _, d := range []string{f.root, f.state, f.home} {
		if err := os.MkdirAll(d, 0o755); err != nil {
			t.Fatal(err)
		}
	}
	node, _, _, _ := stubNode(t, base)
	tree := fakeSrtTree(t, "0.0.0-test", "// stub cli\n")
	sb, err := ArchiveExecSandbox(ExecSandboxConfig{
		NodeModules: tree,
		Node:        node,
		StateDir:    f.state,
		Pin:         fakePin(t, tree),
	})
	if err != nil {
		t.Fatalf("ArchiveExecSandbox: %v", err)
	}
	f.sandbox = sb

	m := map[string]any{
		"profile":    ExecProfileVersion,
		"project":    "proj",
		"root":       ".",
		"path":       []any{"/usr/bin", "/bin"},
		"timeout_ms": 9000,
		"commands": map[string]any{
			"short-only": map[string]any{
				"argv": []any{"/bin/sh", "-c", "echo short"},
			},
			"quick": map[string]any{
				"argv":            []any{"/bin/sh", "-c", "sleep 0.12; echo 'hello-out'; echo 'hello-err' >&2; printf 'snapshot-artifact\n' > created.txt"},
				"long_timeout_ms": 30000,
			},
			"fail-exit": map[string]any{
				"argv":            []any{"/bin/sh", "-c", "echo failing; exit 7"},
				"long_timeout_ms": 30000,
			},
			"slow-timeout": map[string]any{
				"argv":            []any{"/bin/sh", "-c", "sleep 60 & echo ready; wait"},
				"long_timeout_ms": 250,
			},
			"sleep-long": map[string]any{
				"argv":            []any{"/bin/sh", "-c", "sleep 60 & sleep 60 & echo sleeping; wait"},
				"long_timeout_ms": 60000,
			},
			"big-output": map[string]any{
				"argv":            []any{"/bin/sh", "-c", "yes 0123456789abcdef | head -c 150000; echo tail-err >&2"},
				"long_timeout_ms": 30000,
			},
			"runaway": map[string]any{
				"argv":            []any{"/bin/sh", "-c", "yes 0123456789abcdef | head -c 500000"},
				"long_timeout_ms": 30000,
			},
			"touch-protected": map[string]any{
				"argv":            []any{"/bin/sh", "-c", "echo ok"},
				"long_timeout_ms": 30000,
			},
		},
	}
	if mutateProfile != nil {
		mutateProfile(m)
	}
	data, err := json.Marshal(m)
	if err != nil {
		t.Fatal(err)
	}
	p, err := ParseExecProfile(data)
	if err != nil {
		t.Fatalf("ParseExecProfile: %v", err)
	}
	f.profile = p
	f.mgr = NewExecLongManager(cfg)
	t.Cleanup(func() { f.mgr.Shutdown() })
	return f
}

func (f *execLongFixture) episodeDir(t *testing.T, ep string) string {
	t.Helper()
	wt := filepath.Join(f.root, ep)
	if err := os.MkdirAll(wt, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(wt, "README.md"), []byte("initial content\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	return wt
}

func (f *execLongFixture) startReq(t *testing.T, ep, cmd string, args ...string) ExecLongStartRequest {
	t.Helper()
	return ExecLongStartRequest{
		Episode:       ep,
		Command:       cmd,
		Args:          args,
		Profile:       f.profile,
		Sandbox:       f.sandbox,
		Worktree:      f.episodeDir(t, ep),
		WorkspaceRoot: f.root,
		StateDir:      f.state,
		OperatorHome:  f.home,
	}
}

func requireRefusalCode(t *testing.T, err error, wantCode string) *ExecLongRefusalError {
	t.Helper()
	if err == nil {
		t.Fatalf("got nil error, want *ExecLongRefusalError(%q)", wantCode)
	}
	var ref *ExecLongRefusalError
	if !errors.As(err, &ref) {
		t.Fatalf("got error %T (%v), want *ExecLongRefusalError(%q)", err, err, wantCode)
	}
	if ref.Code != wantCode {
		t.Fatalf("refusal code = %q (%s), want %q", ref.Code, ref.Why, wantCode)
	}
	return ref
}

func waitForGroupEmpty(t *testing.T, pgid int, timeout time.Duration) {
	t.Helper()
	deadline := time.Now().Add(timeout)
	for time.Now().Before(deadline) {
		if procbound.GroupEmpty(pgid) {
			return
		}
		time.Sleep(15 * time.Millisecond)
	}
	t.Fatalf("process group %d is still non-empty after %s", pgid, timeout)
}

// TestExecProfileLongTimeout covers profile parsing & validation of
// long_timeout_ms, digest coverage, operator cap enforcement, and refusal of
// short-only / over-cap commands at Start.
func TestExecProfileLongTimeout(t *testing.T) {
	bin := fakeToolDir(t, "go")
	cmd := func(m map[string]any) map[string]any {
		return m["commands"].(map[string]any)["test"].(map[string]any)
	}

	t.Run("absent-is-short-only", func(t *testing.T) {
		p, err := ParseExecProfile(profileJSON(t, bin, nil))
		if err != nil {
			t.Fatalf("ParseExecProfile: %v", err)
		}
		if p.Commands["test"].LongTimeoutMS != 0 {
			t.Fatalf("LongTimeoutMS = %d, want 0", p.Commands["test"].LongTimeoutMS)
		}
	})

	t.Run("explicit-zero-and-valid-caps", func(t *testing.T) {
		baseData := profileJSON(t, bin, func(m map[string]any) {
			cmd(m)["long_timeout_ms"] = 0
		})
		p0, err := ParseExecProfile(baseData)
		if err != nil {
			t.Fatalf("ParseExecProfile(0): %v", err)
		}
		if p0.Commands["test"].LongTimeoutMS != 0 {
			t.Fatalf("LongTimeoutMS = %d, want 0", p0.Commands["test"].LongTimeoutMS)
		}

		longData := profileJSON(t, bin, func(m map[string]any) {
			cmd(m)["long_timeout_ms"] = ExecLongMaxTimeoutMS
		})
		pMax, err := ParseExecProfile(longData)
		if err != nil {
			t.Fatalf("ParseExecProfile(max): %v", err)
		}
		if pMax.Commands["test"].LongTimeoutMS != ExecLongMaxTimeoutMS {
			t.Fatalf("LongTimeoutMS = %d, want %d", pMax.Commands["test"].LongTimeoutMS, ExecLongMaxTimeoutMS)
		}
		if pMax.Digest == p0.Digest {
			t.Fatalf("profile digest did not cover long_timeout_ms")
		}
		if err := pMax.ValidateLongTimeoutCap(ExecLongMaxTimeoutMS); err != nil {
			t.Fatalf("ValidateLongTimeoutCap(max): %v", err)
		}
		if err := pMax.ValidateLongTimeoutCap(60_000); err == nil {
			t.Fatalf("ValidateLongTimeoutCap(60000) accepted %d", ExecLongMaxTimeoutMS)
		}
	})

	t.Run("refusals", func(t *testing.T) {
		for _, tc := range []struct {
			name string
			val  any
		}{
			{"negative", -1},
			{"over-default-cap", ExecLongMaxTimeoutMS + 1},
			{"string-type", "5m"},
			{"bool-type", true},
		} {
			t.Run(tc.name, func(t *testing.T) {
				_, err := ParseExecProfile(profileJSON(t, bin, func(m map[string]any) {
					cmd(m)["long_timeout_ms"] = tc.val
				}))
				var perr *ExecProfileError
				if !errors.As(err, &perr) || perr.Field != "commands.test.long_timeout_ms" {
					t.Fatalf("err = %v, want *ExecProfileError on commands.test.long_timeout_ms", err)
				}
			})
		}
	})

	t.Run("operator-cap-via-ParseExecProfileWithLongMax", func(t *testing.T) {
		data := profileJSON(t, bin, func(m map[string]any) {
			cmd(m)["long_timeout_ms"] = 120_000
		})
		if _, err := ParseExecProfileWithLongMax(data, 60_000); err == nil {
			t.Fatalf("ParseExecProfileWithLongMax(60000) accepted 120000")
		}
		p, err := ParseExecProfileWithLongMax(data, 120_000)
		if err != nil {
			t.Fatalf("ParseExecProfileWithLongMax(120000): %v", err)
		}
		if p.Commands["test"].LongTimeoutMS != 120_000 {
			t.Fatalf("LongTimeoutMS = %d, want 120000", p.Commands["test"].LongTimeoutMS)
		}
	})

	t.Run("start-refuses-short-only-and-over-operator-cap", func(t *testing.T) {
		f := newExecLongFixture(t, nil, ExecLongManagerConfig{MaxTimeoutMS: 10_000})
		ctx := boundedTestContext(t)

		_, err := f.mgr.Start(ctx, f.startReq(t, "ep1", "short-only"))
		requireRefusalCode(t, err, ExecLongRefusalShortOnly)

		// quick has long_timeout_ms=30000 > MaxTimeoutMS=10000
		_, err = f.mgr.Start(ctx, f.startReq(t, "ep1", "quick"))
		requireRefusalCode(t, err, ExecLongRefusalCapExceeded)

		if f.mgr.ActiveCount() != 0 {
			t.Fatalf("ActiveCount = %d after refusals, want 0", f.mgr.ActiveCount())
		}
	})
}

// TestExecLongStartCollectFinished tests Start -> running -> Collect(wait_ms) ->
// finished with exit code, stdout/stderr, snapshot isolation, worktree_delta,
// deterministic snapshot_digest, and snapshot cleanup.
func TestExecLongStartCollectFinished(t *testing.T) {
	f := newExecLongFixture(t, nil, ExecLongManagerConfig{})
	ctx := boundedTestContext(t)

	wt := f.episodeDir(t, "ep1")
	req := ExecLongStartRequest{
		Episode:       "ep1",
		Command:       "quick",
		Profile:       f.profile,
		Sandbox:       f.sandbox,
		Worktree:      wt,
		WorkspaceRoot: f.root,
		StateDir:      f.state,
		OperatorHome:  f.home,
	}

	t0 := time.Now()
	started, err := f.mgr.Start(ctx, req)
	if err != nil {
		t.Fatalf("Start: %v", err)
	}
	if time.Since(t0) > 5*time.Second {
		t.Fatalf("Start took %s, must return immediately", time.Since(t0))
	}
	if len(started.RunID) != 32 {
		t.Fatalf("RunID = %q (len %d), want 32 hex chars", started.RunID, len(started.RunID))
	}
	if started.Status != ExecLongStatusRunning {
		t.Fatalf("Status = %q, want %q", started.Status, ExecLongStatusRunning)
	}
	if !strings.HasPrefix(started.SnapshotDigest, "sha256:") {
		t.Fatalf("SnapshotDigest = %q, want sha256: prefix", started.SnapshotDigest)
	}
	if started.StartedAtMS <= 0 || started.CapMS != 30000 {
		t.Fatalf("StartedAtMS=%d CapMS=%d, want >0 and 30000", started.StartedAtMS, started.CapMS)
	}

	// Non-blocking poll (and negative wait_ms clamp) sees running or finished cleanly.
	poll0, err := f.mgr.Collect(ctx, "ep1", started.RunID, -100, false)
	if err != nil {
		t.Fatalf("Collect(wait=-100): %v", err)
	}
	if poll0.Status != ExecLongStatusRunning && poll0.Status != ExecLongStatusFinished {
		t.Fatalf("poll0.Status = %q", poll0.Status)
	}

	// Long-poll wait_ms > 8000 is clamped cleanly and returns once finished.
	done, err := f.mgr.Collect(ctx, "ep1", started.RunID, 20_000, false)
	if err != nil {
		t.Fatalf("Collect(wait=20000): %v", err)
	}
	if done.Status != ExecLongStatusFinished {
		t.Fatalf("Status = %q, want %q", done.Status, ExecLongStatusFinished)
	}
	if done.Result == nil {
		t.Fatalf("Result is nil for finished run")
	}
	if done.Result.ExitCode == nil || *done.Result.ExitCode != 0 {
		t.Fatalf("ExitCode = %v, want 0", done.Result.ExitCode)
	}
	if !strings.Contains(done.Result.Stdout, "hello-out") || !strings.Contains(done.Result.Stderr, "hello-err") {
		t.Fatalf("stdout=%q stderr=%q, want hello-out and hello-err", done.Result.Stdout, done.Result.Stderr)
	}
	if done.Result.TimedOut {
		t.Fatalf("TimedOut = true, want false")
	}
	// Live worktree must NOT contain created.txt (D-145-4), while worktree_delta reports it!
	if _, err := os.Stat(filepath.Join(wt, "created.txt")); !os.IsNotExist(err) {
		t.Fatalf("live worktree was mutated: created.txt exists (err=%v)", err)
	}
	if done.Result.WorktreeDelta == nil || len(done.Result.WorktreeDelta.Changes) == 0 {
		t.Fatalf("WorktreeDelta = %+v, want created.txt change on snapshot", done.Result.WorktreeDelta)
	}
	foundCreated := false
	for _, ch := range done.Result.WorktreeDelta.Changes {
		if ch.Path == "created.txt" && ch.Op == "created" {
			foundCreated = true
		}
	}
	if !foundCreated {
		t.Fatalf("WorktreeDelta.Changes = %+v, want created.txt op=created", done.Result.WorktreeDelta.Changes)
	}
	// Snapshot directory must be cleaned up on reap.
	snapDir := filepath.Join(f.state, "exec-cache", "ep1", "proj", "runs", started.RunID)
	if _, err := os.Stat(snapDir); !os.IsNotExist(err) {
		t.Fatalf("snapshot dir %s was not cleaned up after reap", snapDir)
	}
	if f.mgr.ActiveCount() != 0 {
		t.Fatalf("ActiveCount = %d after finish, want 0", f.mgr.ActiveCount())
	}

	// Deterministic snapshot_digest: second run on unchanged worktree has identical digest,
	// and non-zero exit code is preserved.
	req2 := req
	req2.Command = "fail-exit"
	started2, err := f.mgr.Start(ctx, req2)
	if err != nil {
		t.Fatalf("Start(fail-exit): %v", err)
	}
	if started2.SnapshotDigest != started.SnapshotDigest {
		t.Fatalf("SnapshotDigest changed on identical tree: %q vs %q", started2.SnapshotDigest, started.SnapshotDigest)
	}
	done2, err := f.mgr.Collect(ctx, "ep1", started2.RunID, 5000, false)
	if err != nil {
		t.Fatalf("Collect(fail-exit): %v", err)
	}
	if done2.Status != ExecLongStatusFinished || done2.Result == nil || done2.Result.ExitCode == nil || *done2.Result.ExitCode != 7 {
		t.Fatalf("fail-exit collect = %+v (result=%+v), want status=finished exit=7", done2, done2.Result)
	}

	// Modifying the live worktree changes snapshot_digest.
	if err := os.WriteFile(filepath.Join(wt, "README.md"), []byte("modified content\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	started3, err := f.mgr.Start(ctx, req2)
	if err != nil {
		t.Fatalf("Start(modified): %v", err)
	}
	if started3.SnapshotDigest == started.SnapshotDigest {
		t.Fatalf("SnapshotDigest did not change after worktree edit")
	}
	_, _ = f.mgr.Collect(ctx, "ep1", started3.RunID, 5000, false)
}

// TestExecLongTimeoutKillsProcessGroup verifies that exceeding long_timeout_ms
// kills the entire process group (including forked grandchildren), reports
// status=timed_out and TimedOut=true, cleans up snapshot, and releases the slot.
func TestExecLongTimeoutKillsProcessGroup(t *testing.T) {
	f := newExecLongFixture(t, nil, ExecLongManagerConfig{})
	ctx := boundedTestContext(t)

	started, err := f.mgr.Start(ctx, f.startReq(t, "ep1", "slow-timeout"))
	if err != nil {
		t.Fatalf("Start: %v", err)
	}
	f.mgr.mu.Lock()
	pgid := f.mgr.runs[started.RunID].pgid
	snapDir := f.mgr.runs[started.RunID].snapshotDir
	f.mgr.mu.Unlock()

	res, err := f.mgr.Collect(ctx, "ep1", started.RunID, 5000, false)
	if err != nil {
		t.Fatalf("Collect: %v", err)
	}
	if res.Status != ExecLongStatusTimedOut {
		t.Fatalf("Status = %q, want %q", res.Status, ExecLongStatusTimedOut)
	}
	if res.Result == nil || !res.Result.TimedOut || res.Result.ExitCode != nil {
		t.Fatalf("Result = %+v, want TimedOut=true and ExitCode=nil", res.Result)
	}
	waitForGroupEmpty(t, pgid, 2*time.Second)
	if _, err := os.Stat(snapDir); !os.IsNotExist(err) {
		t.Fatalf("snapshot dir %s was not cleaned up on timeout", snapDir)
	}
	if f.mgr.ActiveCount() != 0 {
		t.Fatalf("ActiveCount = %d after timeout, want 0", f.mgr.ActiveCount())
	}
}

// TestExecLongCancelKillsProcessGroup verifies Collect(..., cancel=true) kills
// -pgid with SIGKILL, transitions to status=cancelled, and cleans up.
func TestExecLongCancelKillsProcessGroup(t *testing.T) {
	f := newExecLongFixture(t, nil, ExecLongManagerConfig{})
	ctx := boundedTestContext(t)

	started, err := f.mgr.Start(ctx, f.startReq(t, "ep1", "sleep-long"))
	if err != nil {
		t.Fatalf("Start: %v", err)
	}
	f.mgr.mu.Lock()
	pgid := f.mgr.runs[started.RunID].pgid
	snapDir := f.mgr.runs[started.RunID].snapshotDir
	f.mgr.mu.Unlock()

	poll, err := f.mgr.Collect(ctx, "ep1", started.RunID, 0, false)
	if err != nil {
		t.Fatalf("Collect(running): %v", err)
	}
	if poll.Status != ExecLongStatusRunning {
		t.Fatalf("Status = %q, want %q", poll.Status, ExecLongStatusRunning)
	}

	cancelled, err := f.mgr.Collect(ctx, "ep1", started.RunID, 0, true)
	if err != nil {
		t.Fatalf("Collect(cancel=true): %v", err)
	}
	if cancelled.Status != ExecLongStatusCancelled {
		t.Fatalf("Status = %q, want %q", cancelled.Status, ExecLongStatusCancelled)
	}
	if cancelled.Result == nil || cancelled.Result.TimedOut {
		t.Fatalf("Result = %+v, want non-nil result with TimedOut=false", cancelled.Result)
	}
	waitForGroupEmpty(t, pgid, 2*time.Second)
	if _, err := os.Stat(snapDir); !os.IsNotExist(err) {
		t.Fatalf("snapshot dir %s was not cleaned up on cancel", snapDir)
	}
	if f.mgr.ActiveCount() != 0 {
		t.Fatalf("ActiveCount = %d after cancel, want 0", f.mgr.ActiveCount())
	}
}

// TestExecLongConcurrencyCaps verifies max 1 concurrent long run per episode,
// max 2 process-wide, zero procbound slots consumed, and immediate slot reuse
// after cancellation.
func TestExecLongConcurrencyCaps(t *testing.T) {
	f := newExecLongFixture(t, nil, ExecLongManagerConfig{})
	ctx := boundedTestContext(t)

	r1, err := f.mgr.Start(ctx, f.startReq(t, "ep1", "sleep-long"))
	if err != nil {
		t.Fatalf("Start ep1: %v", err)
	}

	// Second concurrent start in the same episode must refuse naming r1.RunID.
	_, err = f.mgr.Start(ctx, f.startReq(t, "ep1", "sleep-long"))
	refEp := requireRefusalCode(t, err, ExecLongRefusalEpisodeBusy)
	if !strings.Contains(refEp.Why, r1.RunID) {
		t.Fatalf("episode busy refusal %q does not name running run id %q", refEp.Why, r1.RunID)
	}

	// Second episode uses the second pool slot.
	r2, err := f.mgr.Start(ctx, f.startReq(t, "ep2", "sleep-long"))
	if err != nil {
		t.Fatalf("Start ep2: %v", err)
	}
	if f.mgr.ActiveCount() != 2 {
		t.Fatalf("ActiveCount = %d, want 2", f.mgr.ActiveCount())
	}

	// D-145-5: long runs must NOT consume procbound's 8 slots.
	if out := procbound.Outstanding(); out != 0 {
		t.Fatalf("procbound.Outstanding() = %d while 2 long runs active, want 0", out)
	}

	// Third episode must refuse with pool-full.
	_, err = f.mgr.Start(ctx, f.startReq(t, "ep3", "sleep-long"))
	requireRefusalCode(t, err, ExecLongRefusalPoolFull)

	// Cancelling ep1 frees a slot so ep3 can start.
	if _, err := f.mgr.Collect(ctx, "ep1", r1.RunID, 0, true); err != nil {
		t.Fatalf("Cancel ep1: %v", err)
	}
	r3, err := f.mgr.Start(ctx, f.startReq(t, "ep3", "sleep-long"))
	if err != nil {
		t.Fatalf("Start ep3 after ep1 cancel: %v", err)
	}
	if f.mgr.ActiveCount() != 2 {
		t.Fatalf("ActiveCount = %d, want 2", f.mgr.ActiveCount())
	}

	// Clean up both active runs.
	_, _ = f.mgr.Collect(ctx, "ep2", r2.RunID, 0, true)
	_, _ = f.mgr.Collect(ctx, "ep3", r3.RunID, 0, true)
	if f.mgr.ActiveCount() != 0 {
		t.Fatalf("ActiveCount = %d after cleanup, want 0", f.mgr.ActiveCount())
	}
}

// TestExecLongCrossEpisodeRefusal verifies an episode cannot collect or cancel
// another episode's run_id, and unknown run_ids refuse cleanly.
func TestExecLongCrossEpisodeRefusal(t *testing.T) {
	f := newExecLongFixture(t, nil, ExecLongManagerConfig{})
	ctx := boundedTestContext(t)

	r1, err := f.mgr.Start(ctx, f.startReq(t, "ep1", "sleep-long"))
	if err != nil {
		t.Fatalf("Start ep1: %v", err)
	}

	// Another episode cannot inspect or cancel ep1's run.
	_, err = f.mgr.Collect(ctx, "ep2", r1.RunID, 0, false)
	requireRefusalCode(t, err, ExecLongRefusalOwnership)

	_, err = f.mgr.Collect(ctx, "ep2", r1.RunID, 0, true)
	requireRefusalCode(t, err, ExecLongRefusalOwnership)

	// Unknown run_id refuses cleanly.
	_, err = f.mgr.Collect(ctx, "ep1", "00000000000000000000000000000000", 0, false)
	requireRefusalCode(t, err, ExecLongRefusalNotFound)

	// Verify ep1's run is still running (unaffected by ep2's refused cancel) and ep1 can cancel it.
	still, err := f.mgr.Collect(ctx, "ep1", r1.RunID, 0, false)
	if err != nil || still.Status != ExecLongStatusRunning {
		t.Fatalf("ep1 run status = %+v (err=%v), want still running", still, err)
	}
	done, err := f.mgr.Collect(ctx, "ep1", r1.RunID, 0, true)
	if err != nil || done.Status != ExecLongStatusCancelled {
		t.Fatalf("ep1 cancel = %+v (err=%v), want cancelled", done, err)
	}
}

// TestExecLongShutdownAbandonsAndCleansUp verifies Shutdown kills active child
// process groups, marks active runs abandoned, preserves already-finished runs,
// removes temporary snapshot dirs, and refuses new starts.
func TestExecLongShutdownAbandonsAndCleansUp(t *testing.T) {
	f := newExecLongFixture(t, nil, ExecLongManagerConfig{})
	ctx := boundedTestContext(t)

	// 1. Start and finish one run first.
	finishedStart, err := f.mgr.Start(ctx, f.startReq(t, "ep1", "fail-exit"))
	if err != nil {
		t.Fatalf("Start finished run: %v", err)
	}
	if _, err := f.mgr.Collect(ctx, "ep1", finishedStart.RunID, 5000, false); err != nil {
		t.Fatalf("Collect finished run: %v", err)
	}

	// 2. Start a long-running child with grandchildren.
	activeStart, err := f.mgr.Start(ctx, f.startReq(t, "ep2", "sleep-long"))
	if err != nil {
		t.Fatalf("Start active run: %v", err)
	}
	f.mgr.mu.Lock()
	pgid := f.mgr.runs[activeStart.RunID].pgid
	snapDir := f.mgr.runs[activeStart.RunID].snapshotDir
	settingsPath := f.mgr.runs[activeStart.RunID].settingsPath
	f.mgr.mu.Unlock()

	// 3. Shutdown must kill active child, mark abandoned, clean up snapshot & settings.
	f.mgr.Shutdown()

	waitForGroupEmpty(t, pgid, 2*time.Second)
	if _, err := os.Stat(snapDir); !os.IsNotExist(err) {
		t.Fatalf("snapshot dir %s still exists after Shutdown", snapDir)
	}
	if _, err := os.Stat(settingsPath); !os.IsNotExist(err) {
		t.Fatalf("settings file %s still exists after Shutdown", settingsPath)
	}
	if f.mgr.ActiveCount() != 0 {
		t.Fatalf("ActiveCount = %d after Shutdown, want 0", f.mgr.ActiveCount())
	}

	abandoned, err := f.mgr.Collect(ctx, "ep2", activeStart.RunID, 0, false)
	if err != nil {
		t.Fatalf("Collect abandoned: %v", err)
	}
	if abandoned.Status != ExecLongStatusAbandoned || abandoned.Result != nil || abandoned.Reason == "" {
		t.Fatalf("abandoned = %+v, want status=abandoned reason!=empty result=nil", abandoned)
	}

	// Already-finished run stays finished.
	stillFinished, err := f.mgr.Collect(ctx, "ep1", finishedStart.RunID, 0, false)
	if err != nil || stillFinished.Status != ExecLongStatusFinished || stillFinished.Result == nil {
		t.Fatalf("finished run after Shutdown = %+v (err=%v), want finished with result", stillFinished, err)
	}

	// New Start after Shutdown refuses.
	_, err = f.mgr.Start(ctx, f.startReq(t, "ep1", "quick"))
	requireRefusalCode(t, err, ExecLongRefusalShutdown)
}

// TestExecLongFallbackCopyAndOutputCapture verifies non-APFS fallback copy,
// snapshot size cap refusal, bounded head/tail truncation, runaway output cap,
// and protected-path verification on a git worktree snapshot.
func TestExecLongFallbackCopyAndOutputCapture(t *testing.T) {
	t.Run("fallback-copy-and-size-cap", func(t *testing.T) {
		f := newExecLongFixture(t, nil, ExecLongManagerConfig{SnapshotMaxBytes: 1024})
		f.mgr.cloneFn = func(_ctx context.Context, src, dst string, maxBytes int64) error {
			return copySnapshotTree(_ctx, src, dst, maxBytes)
		}
		ctx := boundedTestContext(t)

		// Small worktree fits inside 1024-byte cap.
		started, err := f.mgr.Start(ctx, f.startReq(t, "ep1", "fail-exit"))
		if err != nil {
			t.Fatalf("Start with fallback copy: %v", err)
		}
		done, err := f.mgr.Collect(ctx, "ep1", started.RunID, 5000, false)
		if err != nil || done.Status != ExecLongStatusFinished {
			t.Fatalf("Collect = %+v (err=%v), want finished", done, err)
		}

		// Oversized worktree refuses with snapshot-too-large and releases slot.
		wt := f.episodeDir(t, "ep2")
		if err := os.WriteFile(filepath.Join(wt, "big.bin"), make([]byte, 4096), 0o644); err != nil {
			t.Fatal(err)
		}
		_, err = f.mgr.Start(ctx, ExecLongStartRequest{
			Episode:       "ep2",
			Command:       "fail-exit",
			Profile:       f.profile,
			Sandbox:       f.sandbox,
			Worktree:      wt,
			WorkspaceRoot: f.root,
			StateDir:      f.state,
			OperatorHome:  f.home,
		})
		requireRefusalCode(t, err, ExecLongRefusalSnapshotSize)
		if f.mgr.ActiveCount() != 0 {
			t.Fatalf("ActiveCount = %d after snapshot refusal, want 0", f.mgr.ActiveCount())
		}
	})

	t.Run("head-tail-truncation-and-runaway-cap", func(t *testing.T) {
		f := newExecLongFixture(t, nil, ExecLongManagerConfig{})
		ctx := boundedTestContext(t)

		// 150 KB stdout > 8 KiB + 56 KiB -> truncated with exact byte count and sha256.
		s1, err := f.mgr.Start(ctx, f.startReq(t, "ep1", "big-output"))
		if err != nil {
			t.Fatalf("Start big-output: %v", err)
		}
		c1, err := f.mgr.Collect(ctx, "ep1", s1.RunID, 5000, false)
		if err != nil || c1.Status != ExecLongStatusFinished || c1.Result == nil {
			t.Fatalf("Collect big-output = %+v (err=%v)", c1, err)
		}
		if !c1.Result.StdoutTruncated || c1.Result.StdoutBytes != 150000 || c1.Result.StdoutSHA256 == "" {
			t.Fatalf("stdout truncated=%v bytes=%d sha=%q", c1.Result.StdoutTruncated, c1.Result.StdoutBytes, c1.Result.StdoutSHA256)
		}
		if !strings.Contains(c1.Result.Stdout, "bytes omitted") {
			t.Fatalf("expected truncation marker in stdout")
		}

		// Runaway output cap (128 KiB) kills child and sets Limit="output".
		req := f.startReq(t, "ep1", "runaway")
		req.MaxOutputBytes = 128 << 10
		s2, err := f.mgr.Start(ctx, req)
		if err != nil {
			t.Fatalf("Start runaway: %v", err)
		}
		c2, err := f.mgr.Collect(ctx, "ep1", s2.RunID, 5000, false)
		if err != nil || c2.Result == nil {
			t.Fatalf("Collect runaway = %+v (err=%v)", c2, err)
		}
		if c2.Result.Limit == nil || *c2.Result.Limit != "output" {
			t.Fatalf("Limit = %v, want \"output\"", c2.Result.Limit)
		}
	})

	t.Run("protected-path-check-on-git-snapshot", func(t *testing.T) {
		if _, err := exec.LookPath("git"); err != nil {
			t.Skip("git not available")
		}
		f := newExecLongFixture(t, func(m map[string]any) {
			m["protected"] = []any{"*_test.go"}
		}, ExecLongManagerConfig{})
		wt := filepath.Join(f.root, "ep-git")
		if err := os.MkdirAll(wt, 0o755); err != nil {
			t.Fatal(err)
		}
		runGit := func(args ...string) string {
			cmd := exec.Command("git", append([]string{"-C", wt, "-c", "user.name=Fixture", "-c", "user.email=fixture@invalid"}, args...)...)
			cmd.Env = gitEnv()
			out, err := cmd.CombinedOutput()
			if err != nil {
				t.Fatalf("git %v: %v\n%s", args, err, out)
			}
			return strings.TrimSpace(string(out))
		}
		runGit("init")
		runGit("config", "--local", "maintenance.auto", "false")
		runGit("config", "--local", "gc.auto", "0")
		if runGit("config", "--get", "maintenance.auto") != "false" || runGit("config", "--get", "gc.auto") != "0" {
			t.Fatal("snapshot fixture still permits automatic Git maintenance")
		}
		if err := os.WriteFile(filepath.Join(wt, "foo_test.go"), []byte("package foo\n"), 0o644); err != nil {
			t.Fatal(err)
		}
		runGit("add", "foo_test.go")
		runGit("commit", "-m", "init")

		ctx := boundedTestContext(t)
		started, err := f.mgr.Start(ctx, ExecLongStartRequest{
			Episode:       "ep-git",
			Command:       "touch-protected",
			Profile:       f.profile,
			Sandbox:       f.sandbox,
			Worktree:      wt,
			WorkspaceRoot: f.root,
			StateDir:      f.state,
			OperatorHome:  f.home,
		})
		if err != nil {
			t.Fatalf("Start git snapshot: %v", err)
		}
		done, err := f.mgr.Collect(ctx, "ep-git", started.RunID, 5000, false)
		if err != nil || done.Result == nil || done.Result.Protected == nil {
			t.Fatalf("Collect git snapshot = %+v (err=%v), want Protected record", done, err)
		}
		prot := done.Result.Protected
		if prot.Error != "" || prot.IntactBefore == nil || !*prot.IntactBefore || prot.IntactAfter == nil || !*prot.IntactAfter {
			t.Fatalf("Protected = %+v, want intact before and after with no error", prot)
		}
	})
}

func driveExecLongHostNode(t *testing.T, probe string) {
	t.Helper()
	f := newExecLongFixture(t, nil, ExecLongManagerConfig{})
	tree := fakeSrtTree(t, "0.0.0-test", "// stub cli\n")
	// Start identifies the live node before it opens the gate, so the node must
	// hold until then, as the real one does. A probe that exits first is a zombie.
	node := filepath.Join(t.TempDir(), "gated-probe")
	body := "#!/bin/sh\nIFS= read -r g || exit 125\nexec " + shellQuote(probe) + "\n"
	if err := os.WriteFile(node, []byte(body), 0o700); err != nil {
		t.Fatal(err)
	}
	sb, err := ArchiveExecSandbox(ExecSandboxConfig{
		NodeModules: tree,
		Node:        node,
		StateDir:    f.state,
		Pin:         fakePin(t, tree),
	})
	if err != nil {
		t.Fatalf("driveExecLongHostNode ArchiveExecSandbox: %v", err)
	}
	wt := f.episodeDir(t, "ep-ac10-host")
	ctx := boundedTestContext(t)
	started, err := f.mgr.Start(ctx, ExecLongStartRequest{
		Episode:       "ep-ac10-host",
		Command:       "quick",
		Profile:       f.profile,
		Sandbox:       sb,
		Worktree:      wt,
		WorkspaceRoot: f.root,
		StateDir:      f.state,
		OperatorHome:  f.home,
	})
	if err != nil {
		t.Fatalf("driveExecLongHostNode Start: %v", err)
	}
	if _, err := f.mgr.Collect(ctx, "ep-ac10-host", started.RunID, 5000, false); err != nil {
		t.Fatalf("driveExecLongHostNode Collect: %v", err)
	}
}

func driveExecLongChild(t *testing.T, probe string) {
	t.Helper()
	f := newExecLongFixture(t, func(m map[string]any) {
		m["path"] = []any{filepath.Dir(probe), "/usr/bin", "/bin"}
		m["commands"].(map[string]any)["probe"] = map[string]any{
			"argv":            []any{filepath.Base(probe)},
			"long_timeout_ms": 30000,
		}
	}, ExecLongManagerConfig{})
	wt := f.episodeDir(t, "ep-ac10-child")
	ctx := boundedTestContext(t)
	started, err := f.mgr.Start(ctx, ExecLongStartRequest{
		Episode:       "ep-ac10-child",
		Command:       "probe",
		Profile:       f.profile,
		Sandbox:       f.sandbox,
		Worktree:      wt,
		WorkspaceRoot: f.root,
		StateDir:      f.state,
		OperatorHome:  f.home,
	})
	if err != nil {
		t.Fatalf("driveExecLongChild Start: %v", err)
	}
	if _, err := f.mgr.Collect(ctx, "ep-ac10-child", started.RunID, 5000, false); err != nil {
		t.Fatalf("driveExecLongChild Collect: %v", err)
	}
}
