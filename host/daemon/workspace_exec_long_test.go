package daemon

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/sunholo-data/ailang-world/host/broker"
	"github.com/sunholo-data/ailang-world/host/procbound"
)

func TestDaemonBindsExecLongAndShutsItDown(t *testing.T) {
	for _, closeOnly := range []bool{false, true} {
		name := "shutdown"
		if closeOnly {
			name = "close"
		}
		t.Run(name, func(t *testing.T) {
			f := newWSFixture(t)
			home := canonicalTemp(t)
			t.Setenv("HOME", home)
			d := mustWSDaemon(t, Config{DBPath: f.db, WorkspaceRoot: f.root, ToolAilangBin: fakeToolBin(t, f.logDir, ToolBinaryRelease)})
			profile := execProfile(t)
			cmd := profile.Commands["where"]
			cmd.Argv = []string{"/bin/sh", "-c", "exec /bin/sleep 60"}
			cmd.LongTimeoutMS = 60000
			profile.Commands["where"] = cmd
			m := broker.NewExecLongManager(broker.ExecLongManagerConfig{})
			t.Cleanup(m.Shutdown)
			d.workspace.exec = &workspaceExec{profile: profile, sandbox: stubExecSandbox(t, f.stateDir), long: m, operatorHome: home}
			h := d.workspace.registry("ep1")[broker.EffectWorkspaceExecLong]
			if _, ok := h.(*broker.ExecLongHandler); !ok {
				t.Fatalf("long workspace effect bound %T", h)
			}
			req := broker.EffectRequest{Effect: broker.EffectWorkspaceExecLong, Scope: broker.WorkspaceScope, Cost: 1}
			raw, err := h.Execute(boundedTestContext(t), req, []byte(`{"op":"start","command":"where"}`))
			var started broker.ExecLongStartResponse
			if err != nil || json.Unmarshal(raw, &started) != nil || started.RunID == "" || m.ActiveCount() != 1 {
				t.Fatalf("start = %s, %v, active=%d", raw, err, m.ActiveCount())
			}
			path := filepath.Join(f.stateDir, "exec-runs", "ep1", started.RunID+".json")
			type record struct {
				PGID   int
				Status string
			}
			read := func() record {
				b, err := os.ReadFile(path)
				var row record
				if err != nil || json.Unmarshal(b, &row) != nil {
					t.Fatalf("read durable run: %s %v", b, err)
				}
				return row
			}
			live := read()
			if live.PGID < 2 || procbound.GroupEmpty(live.PGID) || live.Status != broker.ExecLongStatusRunning {
				t.Fatalf("running precondition = %+v", live)
			}
			if closeOnly {
				err = d.Close()
			} else {
				err = d.Shutdown()
			}
			if got := read(); err != nil || got.Status != broker.ExecLongStatusAbandoned ||
				m.ActiveCount() != 0 {
				t.Fatalf("daemon teardown = %+v, %v, active=%d", got, err, m.ActiveCount())
			}
			// Teardown SIGKILLs the group and reaps its own child; init reaps the
			// child's orphans a moment later, and a zombie still counts as a member.
			for deadline := time.Now().Add(2 * time.Second); !procbound.GroupEmpty(live.PGID); time.Sleep(time.Millisecond) {
				if time.Now().After(deadline) {
					t.Fatalf("process group %d outlived daemon teardown", live.PGID)
				}
			}
		})
	}
}

func TestDaemonRecoversExecLongAtStartup(t *testing.T) {
	f := newWSFixture(t)
	home := canonicalTemp(t)
	t.Setenv("HOME", home)
	stack := canonicalTemp(t)
	dirProfiles := filepath.Join(stack, "profiles")
	mkdirs(t, dirProfiles)
	nm := filepath.Join(stack, "node_modules")
	pin := writeSrtTree(t, nm, "0.0.0-test", "// registry recovery fixture; no profile is probed\n")
	node := fakeNodeScript(t, filepath.Join(stack, "node"), "v22.12.0")
	r := &execRig{t: t, f: f, pin: &pin, cfg: Config{DBPath: f.db, WorkspaceRoot: f.root,
		ToolAilangBin: fakeToolBin(t, f.logDir, ToolBinaryRelease), ExecProfilesDir: dirProfiles,
		ExecSandbox: nm, ExecNode: node, ExecLongMaxMS: 42000, ExecLongMaxConcurrent: 3}}

	id := strings.Repeat("a", 32)
	dir := filepath.Join(r.f.stateDir, "exec-runs", "ep1")
	mkdirs(t, dir)
	path := filepath.Join(dir, id+".json")
	input := `{"schema":"world/exec-long-run/v1","run_id":"` + id + `","episode":"ep1","status":"intent","command":"test","staged":{},"created_at_ms":1}`
	writeFile(t, path, input)
	d, err := r.start()
	if err != nil {
		t.Fatal(err)
	}
	if d.workspace.exec.long == nil {
		t.Fatal("startup did not construct a manager")
	}
	data, err := os.ReadFile(path)
	if err != nil || !strings.Contains(string(data), `"status":"abandoned"`) {
		t.Fatalf("startup did not recover registry: %s, %v", data, err)
	}
}

func TestDaemonExecLongFlagsRequireProfile(t *testing.T) {
	for _, tc := range []struct {
		name string
		cfg  Config
	}{
		{"--exec-long-max-ms", Config{ExecLongMaxMS: 42000}},
		{"--exec-long-max-concurrent", Config{ExecLongMaxConcurrent: 3}},
	} {
		var w workspaceTools
		err := w.configureExec(boundedTestContext(t), tc.cfg)
		var refusal *broker.ExecStartupError
		if !errors.As(err, &refusal) || refusal.Flag != tc.name || !strings.Contains(err.Error(), "needs --exec-profile") || w.exec != nil {
			t.Fatalf("missing-profile refusal = %v, exec=%+v", err, w.exec)
		}
	}
}
