package daemon

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/sunholo-data/ailang-world/host/broker"
)

const (
	execLongStartTool   = "workspace-exec-start"
	execLongCollectTool = "workspace-exec-collect"
)

func newExecLongMCPRig(t *testing.T) (*seRig, string) {
	t.Helper()
	interp, tool := seToolBins(t)
	f := newWSFixture(t)
	home := canonicalTemp(t)
	t.Setenv("HOME", home)
	d := mustWSDaemon(t, Config{DBPath: f.db, WorkspaceRoot: f.root, AilangBin: interp, ToolAilangBin: tool})
	mgr := broker.NewExecLongManager(broker.ExecLongManagerConfig{MaxConcurrent: 1})
	t.Cleanup(mgr.Shutdown)
	profile := execProfile(t)
	for _, name := range []string{"hold", "where"} {
		command := profile.Commands["where"]
		command.LongTimeoutMS = 60000
		if name == "hold" {
			command.Argv = []string{"/bin/sh", "-ec",
				`while [ ! -f "$HOME/../release" ]; do sleep 0.05; done; printf 'long-result\n' > result.txt; cat result.txt`}
		}
		profile.Commands[name] = command
	}
	launches := filepath.Join(f.base, "launches.txt")
	d.workspace.exec = &workspaceExec{profile: profile, sandbox: stubExecSandbox(t, f.stateDir, launches), long: mgr, operatorHome: home}
	seGenesis(t, d)
	publishSeTools(t, d, f.db)
	srv := httptest.NewServer(d.Handler())
	t.Cleanup(srv.Close)
	return &seRig{t: t, f: f, d: d, srv: srv, client: &http.Client{Timeout: DefaultClientTimeout}}, launches
}

func (r *seRig) longGrant(ep string, budget int64) string {
	r.t.Helper()
	token, _ := contextSession(r.t, r.d, ep, contextNow, contextFarFuture, nil,
		contextGrant(broker.EffectWorkspaceExecLong, broker.WorkspaceScope, budget, contextFarFuture))
	return token
}

func (r *seRig) longTool(token, name string, args map[string]any) map[string]any {
	r.t.Helper()
	wire, _ := r.callOK(token, name, args)
	out := wire.Result.StructuredContent
	if out == nil {
		r.t.Fatalf("%s produced no structured output: %+v", name, wire.Result)
	}
	return out
}

func (r *seRig) longStart(token string) string {
	r.t.Helper()
	out := r.longTool(token, execLongStartTool, map[string]any{"command": "hold"})
	id, _ := out["run_id"].(string)
	if len(id) != 32 || out["status"] != "running" || out["snapshot_digest"] == nil {
		r.t.Fatalf("start did not return a running snapshot: %v", out)
	}
	r.assertEffectRecord(execLongStartTool, out, broker.EffectWorkspaceExecLong)
	rec, request := r.execRequest(out)
	if rec.Cost != 1 || rec.BudgetAfter != rec.BudgetBefore-1 ||
		!reflect.DeepEqual(request, map[string]any{"op": "start", "command": "hold"}) {
		r.t.Fatalf("start accounting and request: %+v %v", rec, request)
	}
	return id
}

func (r *seRig) longFinish(token, id string) map[string]any {
	r.t.Helper()
	release := filepath.Join(r.f.stateDir, "exec-cache", "ep1", "proj", "release")
	writeFile(r.t, release, "go")
	out := r.longTool(token, execLongCollectTool, map[string]any{"run_id": id, "wait_ms": 8000})
	result, ok := out["result"].(map[string]any)
	if out["run_id"] != id || out["status"] != "finished" || !ok ||
		result["exit_code"] != float64(0) || result["stdout"] != "long-result\n" {
		r.t.Fatalf("terminal collect: %v", out)
	}
	r.assertEffectRecord(execLongCollectTool, out, broker.EffectWorkspaceExecLong)
	rec, request := r.execRequest(out)
	if rec.Cost != 0 || rec.BudgetAfter != rec.BudgetBefore ||
		!reflect.DeepEqual(request, map[string]any{"op": "collect", "run_id": id, "wait_ms": float64(8000)}) {
		r.t.Fatalf("collect accounting and request: %+v %v", rec, request)
	}
	return out
}

func (r *seRig) longRegistry(ep, id string) string {
	r.t.Helper()
	return mustReadFile(r.t, filepath.Join(r.f.stateDir, "exec-runs", ep, id+".json"))
}

func TestExecLongMCPEndToEnd(t *testing.T) {
	r, launches := newExecLongMCPRig(t)
	token := r.longGrant("ep1", 1)
	if got := r.toolsList(token); !reflect.DeepEqual(got, []string{execLongCollectTool, execLongStartTool}) {
		t.Fatalf("long-only tools/list: %v", got)
	}
	defaults := r.mint("ep1", seGrantEffects...)
	if got := r.toolsList(defaults); !reflect.DeepEqual(got, seDefaultToolNames) {
		t.Fatalf("default tools/list: %v", got)
	}
	additive := r.mint("ep1", append(append([]string(nil), seGrantEffects...), broker.EffectWorkspaceExecLong)...)
	got := r.toolsList(additive)
	want := append(append([]string(nil), seDefaultToolNames[:10]...), execLongCollectTool, execLongStartTool)
	want = append(want, seDefaultToolNames[10:]...)
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("additive long tools/list: got %v, want %v", got, want)
	}
	before := r.entryCount()
	id := r.longStart(token)
	r.longFinish(token, id)
	if r.entryCount() != before+2 || strings.Count(mustReadFile(t, launches), "\n") != 1 {
		t.Fatalf("start/collect did not commit two entries and launch once")
	}
	if _, err := os.Stat(filepath.Join(r.f.root, "ep1", "result.txt")); !os.IsNotExist(err) {
		t.Fatalf("long run changed live worktree: %v", err)
	}
}

func TestExecLongMCPGrantAndBudget(t *testing.T) {
	r, launches := newExecLongMCPRig(t)
	before := r.entryCount()
	noGrant := r.mint("ep1", broker.EffectWorkspaceRead)
	wire, _ := r.call(noGrant, execLongStartTool, map[string]any{"command": "hold"})
	if wire.Error == nil || wire.Error.Code != -32602 || wire.Error.Message != `unknown tool "workspace-exec-start"` ||
		r.entryCount() != before || r.d.workspace.exec.long.ActiveCount() != 0 {
		t.Fatalf("missing long grant refusal changed state: %s entries=%d", wire.errText(), r.entryCount())
	}
	if _, err := os.Stat(launches); !os.IsNotExist(err) {
		t.Fatalf("ungranted start spawned: %v", err)
	}
	token := r.longGrant("ep1", 1)
	id := r.longStart(token)
	running := r.longRegistry("ep1", id)
	other := r.longGrant("ep2", 1)
	before = r.entryCount()
	out := r.longTool(other, execLongCollectTool, map[string]any{"run_id": id, "cancel": true})
	foreign, _ := r.execRequest(out)
	wantRefusal := fmt.Sprintf("long run %q does not belong to episode %q", id, "ep2")
	if out["ok"] != false || out["refused"] != wantRefusal || !foreign.Allowed ||
		foreign.Failed || foreign.Cost != 0 || foreign.BudgetBefore != 1 || foreign.BudgetAfter != 1 ||
		r.entryCount() != before+1 || r.longRegistry("ep1", id) != running || r.d.workspace.exec.long.ActiveCount() != 1 {
		t.Fatalf("foreign collect refusal or owner state: %v record=%+v", out, foreign)
	}
	result := r.longFinish(token, id)
	terminal := r.longRegistry("ep1", id)
	for range 3 {
		again := r.longTool(token, execLongCollectTool, map[string]any{"run_id": id})
		if !reflect.DeepEqual(result["result"], again["result"]) {
			t.Fatalf("repeated terminal result: %v", again)
		}
		rec, _ := r.execRequest(again)
		if !rec.Allowed || rec.Failed || rec.Cost != 0 || rec.BudgetBefore != 0 || rec.BudgetAfter != 0 {
			t.Fatalf("zero-budget collect record: %+v", rec)
		}
	}
	before = r.entryCount()
	out = r.longTool(token, execLongStartTool, map[string]any{"command": "hold"})
	rec, _ := r.effectRequestAny(out)
	entries, err := os.ReadDir(filepath.Join(r.f.stateDir, "exec-runs", "ep1"))
	if rec.Allowed || !strings.Contains(rec.Denial, "budget") || rec.BudgetBefore != 0 || rec.BudgetAfter != 0 ||
		r.entryCount() != before+1 || strings.Count(mustReadFile(t, launches), "\n") != 1 ||
		r.longRegistry("ep1", id) != terminal || err != nil || len(entries) != 1 {
		t.Fatalf("second-start budget refusal or unchanged run state: %+v entries=%v %v", rec, entries, err)
	}
}
