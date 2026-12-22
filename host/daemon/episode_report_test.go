package daemon

// Row 198: the episode report on a seeded store. reportSeed commits real
// coordinator-shaped invocations (journal intent, then a Commit carrying the
// v2 record, plan, effect records and results, whose outcome lands in the
// same transaction) so the report reads exactly what a served episode leaves.

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"image"
	"image/color"
	"image/png"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/sunholo-data/ailang-world/host/broker"
	"github.com/sunholo-data/ailang-world/host/coordinator"
	"github.com/sunholo-data/ailang-world/host/hashref"
	"github.com/sunholo-data/ailang-world/host/store"
)

// seededEffect is one planned effect of a seeded call; result nil means no
// result object (a denied or failed effect).
type seededEffect struct {
	effect, scope, denial string
	cost, before          int64
	allowed, failed       bool
	result                map[string]any
}

type reportSeed struct {
	t    *testing.T
	d    *Daemon
	head store.World
	// input, when set, is the next call's input object (readCall sets it);
	// otherwise the input is {"task": <invocation id>}.
	input map[string]any
}

func reportObject(semantic string, payload []byte) store.Object {
	return store.Object{Hash: hashref.SumSHA256(payload), InterfaceHash: hashref.SumSHA256([]byte(semantic)),
		SemanticID: semantic, Provenance: "episode-report-test", Payload: payload}
}

func mustMarshal(t *testing.T, v any) []byte {
	t.Helper()
	b, err := json.Marshal(v)
	if err != nil {
		t.Fatal(err)
	}
	return b
}

func newReportSeed(t *testing.T) *reportSeed {
	d := newHandlerDaemon(t)
	return &reportSeed{t: t, d: d, head: seedGenesisEmbedded(t, d, "report")}
}

// intentFor builds the commit and its journal intent for one call.
func (s *reportSeed) build(surface, episode, task, tool string, effects []seededEffect, planResult map[string]any) (store.Commit, store.JournalIntent) {
	t := s.t
	id := string(surface) + ":" + episode + ":" + task
	index := s.head.Revision + 1
	in := map[string]any{"task": id}
	if s.input != nil {
		in = s.input
	}
	input := reportObject(coordinator.InputV1, mustMarshal(t, in))
	var objects []store.Object
	var recordRefs []string
	var planned []map[string]any
	for i, e := range effects {
		req := reportObject(broker.EffectRequestV1, mustMarshal(t, map[string]any{"req": id, "i": i}))
		rec := broker.EffectRecord{Effect: e.effect, Scope: e.scope, Cost: e.cost, BudgetBefore: e.before,
			BudgetAfter: e.before, Allowed: e.allowed, Failed: e.failed, Denial: e.denial, RequestRef: req.Hash}
		if e.allowed {
			rec.BudgetAfter = e.before - e.cost
		}
		objects = append(objects, req)
		if e.result != nil {
			res := reportObject(broker.EffectResultV1, mustMarshal(t, e.result))
			rec.ResultRef = res.Hash
			objects = append(objects, res)
		}
		if !broker.RecordConsistent(rec) {
			t.Fatalf("seeded effect record %+v is not consistent", rec)
		}
		ro := reportObject(broker.EffectRecordV1, broker.EncodeRecord(rec))
		objects = append(objects, ro)
		recordRefs = append(recordRefs, ro.Hash.String())
		planned = append(planned, map[string]any{"id": fmt.Sprintf("e%d", i+1), "effect": e.effect, "scope": e.scope, "cost": e.cost})
	}
	if recordRefs == nil {
		recordRefs = []string{}
	}
	if planned == nil {
		planned = []map[string]any{}
	}
	plan := reportObject(coordinator.EffectPlanV1, mustMarshal(t, map[string]any{
		"plan": "world/effect-plan/v1", "effects": planned, "finish": false, "result": planResult}))
	output := reportObject(coordinator.OutputV1, mustMarshal(t, map[string]any{"out": id}))
	fn := hashref.SumSHA256([]byte("fn-" + tool))
	interp := hashref.SumSHA256([]byte("interpreter"))
	record := reportObject(coordinator.RecordV2, mustMarshal(t, map[string]any{
		"invocationId": id, "episodeId": episode, "skillId": tool, "transitionFn": fn.String(),
		"interpreter": interp.String(), "semanticsEpoch": 1, "input": input.Hash.String(),
		"output": output.Hash.String(), "plan": plan.Hash.String(), "effects": recordRefs}))
	objects = append(objects, input, output, plan, record)
	entryHash := hashref.SumSHA256([]byte(fmt.Sprintf("entry-%d-%s", index, id)))
	next := store.World{Ref: hashref.SumSHA256([]byte(fmt.Sprintf("world-%d-%s", index, id))), Revision: index,
		StateRoot: output.Hash, LogHead: entryHash}
	c := store.Commit{InvocationID: id, ObservedHead: s.head.Ref, Objects: objects, NextWorld: next,
		Entry: store.LogEntry{Header: store.LogHeader{EntryIndex: index, SemanticsEpoch: 1, TransitionFn: fn,
			Interpreter: interp, PrevEntryHash: s.head.LogHead, WrittenBy: "coordinator:" + surface},
			EntryHash: entryHash, TransitionRef: record.Hash}}
	intent := store.JournalIntent{InvocationID: id, WorldRef: next.Ref, EntryHash: entryHash, ObservedHead: s.head.Ref,
		PrevEntryHash: s.head.LogHead, TransitionFn: fn, TransitionRef: record.Hash, Interpreter: interp,
		LogicalTime: 1_800_000_000 + index}
	return c, intent
}

// call commits one invocation and returns its entry index.
func (s *reportSeed) call(surface, episode, task, tool string, effects []seededEffect, planResult map[string]any) int64 {
	s.t.Helper()
	c, intent := s.build(surface, episode, task, tool, effects, planResult)
	ctx := boundedTestContext(s.t)
	if _, _, err := s.d.store.AppendIntent(ctx, intent.InvocationID, intent); err != nil {
		s.t.Fatalf("AppendIntent %s: %v", intent.InvocationID, err)
	}
	if err := s.d.store.Commit(ctx, c); err != nil {
		s.t.Fatalf("Commit %s: %v", intent.InvocationID, err)
	}
	s.head = c.NextWorld
	return c.Entry.Header.EntryIndex
}

// readCall commits one ailang-read call whose input object is input, as the
// MCP surface records a read's arguments.
func (s *reportSeed) readCall(episode, task string, input map[string]any, effects []seededEffect, planResult map[string]any) int64 {
	s.t.Helper()
	s.input = input
	defer func() { s.input = nil }()
	return s.call("mcp", episode, task, "ailang-read", effects, planResult)
}

// pending journals an intent whose commit never lands.
func (s *reportSeed) pending(surface, episode, task, tool string) {
	s.t.Helper()
	_, intent := s.build(surface, episode, task, tool, nil, map[string]any{"ok": true})
	if _, _, err := s.d.store.AppendIntent(boundedTestContext(s.t), intent.InvocationID, intent); err != nil {
		s.t.Fatalf("AppendIntent %s: %v", intent.InvocationID, err)
	}
}

func read(before int64, result map[string]any) []seededEffect {
	return []seededEffect{{effect: broker.EffectWorkspaceRead, scope: "worktree", cost: 1, before: before, allowed: true, result: result}}
}

// seedTwoEpisodes interleaves ep-a, ep-b and ep-a:x (whose ids share ep-a's
// "mcp:ep-a:" key range) on one daemon, the friction #6 shape.
func seedTwoEpisodes(t *testing.T) *reportSeed {
	s := newReportSeed(t)
	okRead := map[string]any{"ok": true, "content": "x"}
	ran := func(effect string, before int64, result map[string]any) []seededEffect {
		return []seededEffect{{effect: effect, scope: "worktree", cost: 1, before: before, allowed: true, result: result}}
	}
	// Entry 1.
	s.call("mcp", "ep-a", "1", "ailang-read", read(50, okRead), nil)
	// Entry 2: the other episode.
	s.call("mcp", "ep-b", "1", "ailang-write", ran(broker.EffectWorkspaceWrite, 50, map[string]any{"ok": true}), nil)
	// Entry 3: a refusal plan, no effect.
	s.call("mcp", "ep-a", "2", "ailang-read", nil, map[string]any{"ok": false, "refused": `missing required argument "path"`})
	// Entry 4: allowed, but the handler answered ok:false.
	s.call("mcp", "ep-a", "3", "ailang-cli", ran(broker.EffectAilangCLI, 50,
		map[string]any{"ok": false, "refused": "fmt write refuses: save formatted stdout with ailang-write"}), nil)
	// Entry 5: the other episode.
	s.call("mcp", "ep-b", "2", "ailang-read", read(50, okRead), nil)
	// Entry 6: a failing command is not a refusal.
	s.call("mcp", "ep-a", "4", "workspace-exec", ran(broker.EffectWorkspaceExec, 600, map[string]any{"exit_code": 1, "stdout": "FAIL"}), nil)
	// Entry 7.
	s.call("mcp", "ep-a", "5", "ailang-read", read(49, okRead), nil)
	// Entry 8: denied by the broker.
	s.call("mcp", "ep-a", "6", "workspace-exec",
		[]seededEffect{{effect: broker.EffectWorkspaceExec, scope: "worktree", cost: 1, before: 599, denial: "scope"}}, nil)
	// Entry 9: episode ep-a:x, inside ep-a's key range.
	s.call("mcp", "ep-a:x", "1", "ailang-read", read(50, okRead), nil)
	// Entry 10: ep-a over A2A.
	s.call("a2a", "ep-a", "7", "ailang-edit", ran(broker.EffectWorkspaceWrite, 50, map[string]any{"ok": true}), nil)
	// An intent whose commit never landed.
	s.pending("mcp", "ep-a", "8", "ailang-read")
	return s
}

func reportFor(t *testing.T, d *Daemon, episode string) EpisodeReport {
	t.Helper()
	ctx, cancel := context.WithTimeout(boundedTestContext(t), readDeadline)
	defer cancel()
	rep, ok, err := buildEpisodeReport(ctx, d.intents, d.reads, episode)
	if err != nil || !ok {
		t.Fatalf("report %s: ok=%v err=%v", episode, ok, err)
	}
	return rep
}

func TestEpisodeReportCountsCallsByTool(t *testing.T) {
	s := seedTwoEpisodes(t)
	rep := reportFor(t, s.d, "ep-a")
	want := map[string]int{"ailang-read": 3, "ailang-cli": 1, "workspace-exec": 2, "ailang-edit": 1}
	if rep.TotalCalls != 7 || !reflect.DeepEqual(rep.CallsByTool, want) {
		t.Fatalf("total %d calls_by_tool %v, want 7 %v", rep.TotalCalls, rep.CallsByTool, want)
	}
	if rep.Entries != [2]int64{1, 10} {
		t.Errorf("entries = %v, want [1 10]", rep.Entries)
	}
	if !reflect.DeepEqual(rep.BySurface, map[string]int{"mcp": 6, "a2a": 1}) {
		t.Errorf("calls_by_surface = %v", rep.BySurface)
	}
	if rep.Uncommitted != 1 {
		t.Errorf("uncommitted_intents = %d, want 1 (the pending intent is not a call)", rep.Uncommitted)
	}
	if rep.FirstAt != "2027-01-15T08:00:01Z" || rep.LastAt != "2027-01-15T08:00:10Z" {
		t.Errorf("first_at/last_at = %s/%s", rep.FirstAt, rep.LastAt)
	}
}

func TestEpisodeReportEffectsAndBudgets(t *testing.T) {
	s := seedTwoEpisodes(t)
	rep := reportFor(t, s.d, "ep-a")
	wantEffects := []ReportEffect{
		{broker.EffectAilangCLI, "allowed", 1},
		{broker.EffectWorkspaceExec, "allowed", 1},
		{broker.EffectWorkspaceExec, "denied:scope", 1},
		{broker.EffectWorkspaceRead, "allowed", 2},
		{broker.EffectWorkspaceWrite, "allowed", 1},
	}
	if !reflect.DeepEqual(rep.Effects, wantEffects) {
		t.Errorf("effects = %+v\nwant %+v", rep.Effects, wantEffects)
	}
	wantBudgets := []ReportBudget{
		{broker.EffectAilangCLI, "worktree", 50, 1, 49},
		{broker.EffectWorkspaceExec, "worktree", 600, 1, 599},
		{broker.EffectWorkspaceRead, "worktree", 50, 2, 48},
		{broker.EffectWorkspaceWrite, "worktree", 50, 1, 49},
	}
	if !reflect.DeepEqual(rep.Budgets, wantBudgets) {
		t.Errorf("budgets = %+v\nwant %+v", rep.Budgets, wantBudgets)
	}
}

func TestEpisodeReportPlanRefusal(t *testing.T) {
	s := seedTwoEpisodes(t)
	rep := reportFor(t, s.d, "ep-a")
	want := ReportRefusals{Count: 1, ByTool: map[string]int{"ailang-read": 1},
		First: []ReportRefusal{{Entry: 3, Tool: "ailang-read", Reason: `missing required argument "path"`}}}
	if !reflect.DeepEqual(rep.PlanRefusals, want) {
		t.Errorf("plan_refusals = %+v, want %+v", rep.PlanRefusals, want)
	}
}

func TestEpisodeReportHandlerOkFalse(t *testing.T) {
	s := seedTwoEpisodes(t)
	rep := reportFor(t, s.d, "ep-a")
	// Entry 4's effect record says allowed; only its result says ok:false.
	// Entry 6's exec exited 1 with no ok field: not a refusal.
	want := ReportRefusals{Count: 1, ByTool: map[string]int{"ailang-cli": 1},
		First: []ReportRefusal{{Entry: 4, Tool: "ailang-cli", Reason: "fmt write refuses: save formatted stdout with ailang-write"}}}
	if !reflect.DeepEqual(rep.HandlerRefusals, want) {
		t.Errorf("handler_refusals = %+v, want %+v", rep.HandlerRefusals, want)
	}
}

func TestEpisodeReportKeepsInterleavedEpisodesApart(t *testing.T) {
	s := seedTwoEpisodes(t)
	b := reportFor(t, s.d, "ep-b")
	if b.TotalCalls != 2 || b.Entries != [2]int64{2, 5} ||
		!reflect.DeepEqual(b.CallsByTool, map[string]int{"ailang-write": 1, "ailang-read": 1}) {
		t.Errorf("ep-b: total %d entries %v tools %v, want 2 [2 5] {write 1, read 1}", b.TotalCalls, b.Entries, b.CallsByTool)
	}
	x := reportFor(t, s.d, "ep-a:x")
	if x.TotalCalls != 1 || x.Entries != [2]int64{9, 9} {
		t.Errorf("ep-a:x: total %d entries %v, want 1 [9 9]", x.TotalCalls, x.Entries)
	}
	if a := reportFor(t, s.d, "ep-a"); a.CallsByTool["ailang-write"] != 0 || a.TotalCalls != 7 {
		t.Errorf("ep-a absorbed another episode's calls: %v", a.CallsByTool)
	}
	ctx, cancel := context.WithTimeout(boundedTestContext(t), readDeadline)
	defer cancel()
	if _, ok, err := buildEpisodeReport(ctx, s.d.intents, s.d.reads, "ep"); ok || err != nil {
		t.Errorf("episode ep (a prefix of ep-a, ep-b) reported calls: ok=%v err=%v", ok, err)
	}
}

func TestEpisodeReportRESTRoute(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	s := seedTwoEpisodes(t)
	rec := requestRecorder(t, s.d, http.MethodGet, "/v1/episodes/ep-a/report", nil)
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, body=%s", rec.Code, rec.Body)
	}
	want, err := json.Marshal(reportFor(t, s.d, "ep-a"))
	if err != nil {
		t.Fatal(err)
	}
	var got, wantAny any
	if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
		t.Fatal(err)
	}
	_ = json.Unmarshal(want, &wantAny)
	if !reflect.DeepEqual(got, wantAny) {
		t.Errorf("REST body differs from the report:\n got %s\nwant %s", rec.Body, want)
	}
	for _, key := range []string{"episode", "entries", "total_calls", "calls_by_tool", "effects", "budgets",
		"plan_refusals", "handler_refusals", "reads", "first_at", "last_at"} {
		if _, ok := got.(map[string]any)[key]; !ok {
			t.Errorf("REST body lacks %q", key)
		}
	}
	for _, key := range []string{"review", "review_local"} {
		if _, ok := got.(map[string]any)[key]; ok {
			t.Fatalf("no-port response contains %s", key)
		}
	}
	for _, tc := range []struct {
		origin, link string
		local        bool
	}{
		{"", "http://localhost:7123/surface#review/ep-a", true},
		{"https://one.ts.net:8453", "https://one.ts.net:8453/surface#review/ep-a", false},
	} {
		s.d.cfg.SurfaceOrigins = nil
		if tc.origin != "" {
			s.d.cfg.SurfaceOrigins = []string{tc.origin}
		}
		rec := requestRecorder(t, s.d, http.MethodGet, "http://127.0.0.1:7123/v1/episodes/ep-a/report", nil)
		var fields map[string]any
		if rec.Code != 200 || json.Unmarshal(rec.Body.Bytes(), &fields) != nil {
			t.Fatal("report response invalid", rec.Code)
		}
		if fields["review"] != tc.link {
			t.Errorf("review: got %v want %s", fields["review"], tc.link)
		}
		flag, present := fields["review_local"]
		if (tc.local && flag != true) || (!tc.local && present) {
			t.Errorf("review_local: got %v present %t for %s", flag, present, tc.link)
		}
		delete(fields, "review")
		delete(fields, "review_local")
		if !reflect.DeepEqual(fields, wantAny) {
			t.Fatal("report old fields differ")
		}
	}
	s.d.cfg.SurfaceOrigins = nil
	// A colon in the episode is one path segment, escaped or not.
	if rec := requestRecorder(t, s.d, http.MethodGet, "/v1/episodes/ep-a%3Ax/report", nil); rec.Code != http.StatusOK {
		t.Errorf("ep-a:x: status %d body=%s", rec.Code, rec.Body)
	}
	assertErrorClass(t, requestRecorder(t, s.d, http.MethodGet, "/v1/episodes/nobody/report", nil), http.StatusNotFound, "NotFound")
	if rec := requestRecorder(t, s.d, http.MethodPost, "/v1/episodes/ep-a/report", nil); rec.Code != http.StatusMethodNotAllowed {
		t.Errorf("POST: status %d, want 405", rec.Code)
	}
	// R1: as open as its GET siblings, never behind the commit gate.
	if s.d.isProtected(httptest.NewRequest(http.MethodGet, "/v1/episodes/ep-a/report", nil)) {
		t.Error("the report route is protected; row 199 closes R1 for every /v1 read together")
	}
	s.d.readDeadline = expiredReadDeadline
	assertErrorClass(t, requestRecorder(t, s.d, http.MethodGet, "/v1/episodes/ep-a/report", nil), http.StatusServiceUnavailable, "Timeout")
}

// Row 188 M0b: reads come from the ailang-read calls' recorded input objects.

var readOK = map[string]any{"ok": true, "content": "x"}

func assertReads(t *testing.T, got, want ReportReads) {
	t.Helper()
	if !reflect.DeepEqual(got, want) {
		t.Errorf("reads = %+v\nwant %+v", got, want)
	}
}

func TestEpisodeReportReadsCountPerPathInFirstEntryOrder(t *testing.T) {
	s := newReportSeed(t)
	b1 := s.readCall("r", "1", map[string]any{"path": "b.go"}, read(50, readOK), nil)
	a := s.readCall("r", "2", map[string]any{"path": "a.go"}, read(49, readOK), nil)
	s.readCall("r", "3", map[string]any{"path": "b.go"}, read(48, readOK), nil)
	// Another tool's input naming a path is not a read.
	s.input = map[string]any{"path": "c.go", "content": "y"}
	s.call("mcp", "r", "4", "ailang-write", []seededEffect{{effect: broker.EffectWorkspaceWrite, scope: "worktree",
		cost: 1, before: 50, allowed: true, result: map[string]any{"ok": true}}}, nil)
	s.input = nil
	assertReads(t, reportFor(t, s.d, "r").Reads, ReportReads{Count: 3,
		Files: []ReportRead{{Path: "b.go", Count: 2, FirstEntry: b1}, {Path: "a.go", Count: 1, FirstEntry: a}}})
}

func TestEpisodeReportRangedReadCountsAsItsPath(t *testing.T) {
	s := newReportSeed(t)
	e := s.readCall("r", "1", map[string]any{"path": "host/x.go", "offset": 10, "limit": 40}, read(50, readOK), nil)
	assertReads(t, reportFor(t, s.d, "r").Reads, ReportReads{Count: 1,
		Files: []ReportRead{{Path: "host/x.go", Count: 1, FirstEntry: e}}})
}

func TestEpisodeReportHandlerRefusedReadIsNotARead(t *testing.T) {
	s := newReportSeed(t)
	s.readCall("r", "1", map[string]any{"path": "missing.go"}, read(50, map[string]any{"ok": false, "refused": "no such file"}), nil)
	rep := reportFor(t, s.d, "r")
	assertReads(t, rep.Reads, ReportReads{Files: []ReportRead{}})
	if rep.HandlerRefusals.Count != 1 {
		t.Errorf("handler_refusals = %d, want 1", rep.HandlerRefusals.Count)
	}
}

func TestEpisodeReportPlanRefusedReadIsNotARead(t *testing.T) {
	s := newReportSeed(t)
	s.readCall("r", "1", map[string]any{"path": "a.go", "offset": -1}, nil, map[string]any{"ok": false, "refused": "offset must be positive"})
	e := s.readCall("r", "2", map[string]any{"path": "a.go"}, read(50, readOK), nil)
	rep := reportFor(t, s.d, "r")
	assertReads(t, rep.Reads, ReportReads{Count: 1, Files: []ReportRead{{Path: "a.go", Count: 1, FirstEntry: e}}})
	if rep.PlanRefusals.Count != 1 {
		t.Errorf("plan_refusals = %d, want 1", rep.PlanRefusals.Count)
	}
}

func TestEpisodeReportNonLocalReadIsUnlistedAndNeverEchoed(t *testing.T) {
	for _, path := range []string{"/etc/passwd", "../x"} {
		t.Run(path, func(t *testing.T) {
			s := newReportSeed(t)
			s.readCall("r", "1", map[string]any{"path": path}, read(50, readOK), nil)
			rep := reportFor(t, s.d, "r")
			assertReads(t, rep.Reads, ReportReads{Files: []ReportRead{}, Unlisted: 1})
			body := string(mustMarshal(t, rep))
			if strings.Contains(body, `"`+path+`"`) {
				t.Errorf("the report echoes %q: %s", path, body)
			}
		})
	}
}

// The cap is tested at a lowered value: reportReadFiles is a package
// variable, so the test commits 4 calls rather than 1001.
func TestEpisodeReportReadsCapTruncates(t *testing.T) {
	saved := reportReadFiles
	reportReadFiles = 3
	t.Cleanup(func() { reportReadFiles = saved })
	s := newReportSeed(t)
	var want []ReportRead
	for i := 0; i < reportReadFiles+1; i++ {
		p := fmt.Sprintf("f%d.go", i)
		e := s.readCall("r", fmt.Sprint(i), map[string]any{"path": p}, read(int64(50-i), readOK), nil)
		want = append(want, ReportRead{Path: p, Count: 1, FirstEntry: e})
	}
	got := reportFor(t, s.d, "r").Reads
	if len(got.Files) != reportReadFiles {
		t.Errorf("len(files) = %d, want %d", len(got.Files), reportReadFiles)
	}
	assertReads(t, got, ReportReads{Count: reportReadFiles, Files: want[:reportReadFiles], Truncated: 1})
}

func TestEpisodeReportNoReadsMarshalsAnEmptyFileList(t *testing.T) {
	s := newReportSeed(t)
	s.call("mcp", "r", "1", "ailang-write", []seededEffect{{effect: broker.EffectWorkspaceWrite, scope: "worktree",
		cost: 1, before: 50, allowed: true, result: map[string]any{"ok": true}}}, nil)
	rep := reportFor(t, s.d, "r")
	assertReads(t, rep.Reads, ReportReads{Files: []ReportRead{}})
	body := string(mustMarshal(t, rep))
	if !strings.Contains(body, `"reads":{"count":0,"files":[],"truncated":0,"unlisted":0}`) {
		t.Errorf(`want "files":[] in %s`, body)
	}
}

func TestEpisodeReportIncludesDaemonProjectedMCPTools(t *testing.T) {
	env := newCheckpointTestEnv(t, nil, nil)
	epRoot := env.addWorktree("ep-daemon")
	env.addWorktree("ep-daemon2")

	// Write a tiny valid PNG inside the episode worktree for workspace-read-image.
	img := image.NewNRGBA(image.Rect(0, 0, 16, 16))
	img.Set(0, 0, color.NRGBA{R: 255, G: 0, B: 0, A: 255})
	var pngBuf bytes.Buffer
	if err := png.Encode(&pngBuf, img); err != nil {
		t.Fatalf("encode png: %v", err)
	}
	imgPath := filepath.Join(epRoot, "drawings", "plan.png")
	if err := os.MkdirAll(filepath.Dir(imgPath), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(imgPath, pngBuf.Bytes(), 0o600); err != nil {
		t.Fatal(err)
	}

	far := time.Now().Unix() + 3600
	tok := env.mint("ep-daemon",
		broker.Capability{Effect: broker.EffectWorkspaceRead, Scope: broker.WorkspaceScope, Budget: 50, ExpiresAt: far},
		broker.Capability{Effect: broker.EffectWorkspaceWrite, Scope: broker.WorkspaceScope, Budget: 50, ExpiresAt: far},
	)
	tokOther := env.mint("ep-daemon2",
		broker.Capability{Effect: broker.EffectWorkspaceWrite, Scope: broker.WorkspaceScope, Budget: 10, ExpiresAt: far},
	)

	// 1. workspace-checkpoint (x2)
	scCP1, _, isErr := env.callTool(tok, "workspace-checkpoint", map[string]any{"label": "cp1"})
	if isErr || scCP1["ok"] != true {
		t.Fatalf("workspace-checkpoint #1 failed: isErr=%v sc=%+v", isErr, scCP1)
	}
	cp1ID := scCP1["checkpoint_id"].(string)

	if err := os.WriteFile(filepath.Join(epRoot, "tracked.txt"), []byte("modified\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	scCP2, _, isErr := env.callTool(tok, "workspace-checkpoint", map[string]any{"label": "cp2"})
	if isErr || scCP2["ok"] != true {
		t.Fatalf("workspace-checkpoint #2 failed: isErr=%v sc=%+v", isErr, scCP2)
	}

	// 2. workspace-checkpoint-diff (x1)
	scDiff, _, isErr := env.callTool(tok, "workspace-checkpoint-diff", map[string]any{"since_checkpoint_id": cp1ID})
	if isErr || scDiff["ok"] != true {
		t.Fatalf("workspace-checkpoint-diff failed: isErr=%v sc=%+v", isErr, scDiff)
	}

	// 3. workspace-restore (x1)
	scRest, _, isErr := env.callTool(tok, "workspace-restore", map[string]any{"checkpoint_id": cp1ID})
	if isErr || scRest["ok"] != true {
		t.Fatalf("workspace-restore failed: isErr=%v sc=%+v", isErr, scRest)
	}

	// 4. episode-summary (x2)
	for i := 0; i < 2; i++ {
		scSum, _, isErr := env.callTool(tok, "episode-summary", map[string]any{})
		if isErr || scSum["ok"] != true {
			t.Fatalf("episode-summary #%d failed: isErr=%v sc=%+v", i+1, isErr, scSum)
		}
	}

	// 5. workspace-read-image (x1)
	scImg, _, isErr := env.callTool(tok, "workspace-read-image", map[string]any{"path": "drawings/plan.png"})
	if isErr || scImg["ok"] != true {
		t.Fatalf("workspace-read-image failed: isErr=%v sc=%+v", isErr, scImg)
	}

	// Non-MCP HTTP workspace-blob fetch should NOT appear as an MCP tool in calls_by_tool.
	blobReq := httptest.NewRequest(http.MethodGet, "/v1/workspace/blob?path=tracked.txt", nil)
	blobReq.Header.Set("Authorization", "Bearer "+tok)
	blobRec := httptest.NewRecorder()
	env.d.Handler().ServeHTTP(blobRec, blobReq)
	if blobRec.Code != http.StatusOK {
		t.Fatalf("GET /v1/workspace/blob status = %d: %s", blobRec.Code, blobRec.Body.String())
	}

	// Sibling episode whose prefix overlaps ep-daemon must stay isolated.
	scOther, _, isErr := env.callTool(tokOther, "workspace-checkpoint", map[string]any{"label": "other"})
	if isErr || scOther["ok"] != true {
		t.Fatalf("other episode workspace-checkpoint failed: isErr=%v sc=%+v", isErr, scOther)
	}

	rec := requestRecorder(t, env.d, http.MethodGet, "/v1/episodes/ep-daemon/report", nil)
	if rec.Code != http.StatusOK {
		t.Fatalf("GET /v1/episodes/ep-daemon/report status = %d: %s", rec.Code, rec.Body.String())
	}
	var rep EpisodeReport
	if err := json.Unmarshal(rec.Body.Bytes(), &rep); err != nil {
		t.Fatalf("unmarshal report: %v", err)
	}

	wantTools := map[string]int{
		"workspace-checkpoint":      2,
		"workspace-restore":         1,
		"workspace-checkpoint-diff": 1,
		"episode-summary":           2,
		"workspace-read-image":      1,
	}
	if rep.TotalCalls != 7 || !reflect.DeepEqual(rep.CallsByTool, wantTools) {
		t.Fatalf("total=%d calls_by_tool=%v, want 7 %v", rep.TotalCalls, rep.CallsByTool, wantTools)
	}
	if !reflect.DeepEqual(rep.BySurface, map[string]int{"mcp": 7}) {
		t.Errorf("calls_by_surface = %v, want {mcp:7}", rep.BySurface)
	}
	wantEffects := []ReportEffect{
		{Effect: broker.EffectWorkspaceRead, Decision: "allowed", Count: 4},
		{Effect: broker.EffectWorkspaceWrite, Decision: "allowed", Count: 3},
	}
	if !reflect.DeepEqual(rep.Effects, wantEffects) {
		t.Errorf("effects = %+v, want %+v", rep.Effects, wantEffects)
	}

	// Check Write budget matches the 3 debits (2 checkpoints + 1 restore) out of 50.
	var writeBudget *ReportBudget
	for i := range rep.Budgets {
		if rep.Budgets[i].Effect == broker.EffectWorkspaceWrite && rep.Budgets[i].Scope == broker.WorkspaceScope {
			writeBudget = &rep.Budgets[i]
		}
	}
	if writeBudget == nil || writeBudget.Used != 3 || writeBudget.Left != 47 || writeBudget.Minted != 50 {
		t.Errorf("Workspace.Write budget = %+v, want minted=50 used=3 left=47", writeBudget)
	}

	// Text table must list all 5 daemon-projected MCP tools.
	var text bytes.Buffer
	WriteEpisodeReportText(&text, rep)
	rendered := text.String()
	for tool := range wantTools {
		if !strings.Contains(rendered, tool) {
			t.Errorf("rendered report missing tool %q:\n%s", tool, rendered)
		}
	}
}

func TestEpisodeReportDaemonMCPToolsMixedWithCoordinatorAndHandlerRefusal(t *testing.T) {
	s := newReportSeed(t)
	ctx := boundedTestContext(t)

	// Coordinator calls at entries 1..2:
	//   Workspace.Write: 50 -> 49
	//   Workspace.Read:  50 -> 49
	s.call("mcp", "ep-mix", "1", "ailang-write", []seededEffect{{
		effect: broker.EffectWorkspaceWrite, scope: broker.WorkspaceScope, cost: 1, before: 50, allowed: true,
		result: map[string]any{"ok": true},
	}}, nil)
	s.call("mcp", "ep-mix", "2", "ailang-read", []seededEffect{{
		effect: broker.EffectWorkspaceRead, scope: broker.WorkspaceScope, cost: 1, before: 50, allowed: true,
		result: map[string]any{"ok": true},
	}}, nil)

	// Daemon-projected MCP tool: workspace-checkpoint (Workspace.Write: 49 -> 48, ok:true).
	if err := s.d.recordCheckpointEffect(
		ctx, "ep-mix", broker.EffectWorkspaceWrite, "workspace-checkpoint",
		map[string]any{"op": "workspace-checkpoint", "label": "before-edit"},
		map[string]any{"ok": true, "checkpoint_id": "cp-001-deadbeef"},
		49, 48, 1_800_000_010,
	); err != nil {
		t.Fatalf("recordCheckpointEffect ok: %v", err)
	}

	// Daemon-projected MCP tool with handler refusal (ok:false) on workspace-restore (48 -> 47).
	if err := s.d.recordCheckpointEffect(
		ctx, "ep-mix", broker.EffectWorkspaceWrite, "workspace-restore",
		map[string]any{"op": "workspace-restore", "checkpoint_id": "cp-999-00000000"},
		map[string]any{"ok": false, "refused": "checkpoint not found"},
		48, 47, 1_800_000_011,
	); err != nil {
		t.Fatalf("recordCheckpointEffect refusal: %v", err)
	}

	// Daemon-projected MCP tool: episode-summary (Workspace.Read: 49 -> 48, ok:true).
	if err := s.d.recordCheckpointEffect(
		ctx, "ep-mix", broker.EffectWorkspaceRead, "episode-summary",
		map[string]any{"op": "episode-summary"},
		map[string]any{"ok": true, "total_modified": 1},
		49, 48, 1_800_000_012,
	); err != nil {
		t.Fatalf("recordCheckpointEffect summary: %v", err)
	}

	// Prefix-overlapping episode ep-mix:sub must stay isolated from ep-mix.
	if err := s.d.recordCheckpointEffect(
		ctx, "ep-mix:sub", broker.EffectWorkspaceWrite, "workspace-checkpoint",
		map[string]any{"op": "workspace-checkpoint", "label": "sub"},
		map[string]any{"ok": true, "checkpoint_id": "cp-001-11111111"},
		50, 49, 1_800_000_012,
	); err != nil {
		t.Fatalf("recordCheckpointEffect ep-mix:sub: %v", err)
	}

	// Uncommitted daemon effect intent (no outcome yet) counts as uncommitted_intents.
	reqPayload := mustMarshal(t, map[string]any{"op": "workspace-checkpoint-diff"})
	reqObj := reportObject(workspaceCheckpointRequestV1, reqPayload)
	if err := s.d.store.PutObject(ctx, reqObj); err != nil {
		t.Fatal(err)
	}
	if _, _, err := s.d.store.AppendNextEffectIntent(ctx, "ep-mix", store.EffectIntent{
		EpisodeID:   "ep-mix",
		Effect:      broker.EffectWorkspaceRead,
		Scope:       broker.WorkspaceScope,
		Cost:        1,
		RequestRef:  reqObj.Hash,
		LogicalTime: 1_800_000_013,
	}); err != nil {
		t.Fatal(err)
	}

	rep := reportFor(t, s.d, "ep-mix")

	// Entries must remain the coordinator log entries [1, 2], not [0, 2].
	if rep.Entries != [2]int64{1, 2} {
		t.Errorf("entries = %v, want [1 2]", rep.Entries)
	}
	wantTools := map[string]int{
		"ailang-write":         1,
		"ailang-read":          1,
		"workspace-checkpoint": 1,
		"workspace-restore":    1,
		"episode-summary":      1,
	}
	if rep.TotalCalls != 5 || !reflect.DeepEqual(rep.CallsByTool, wantTools) {
		t.Fatalf("total=%d calls_by_tool=%v, want 5 %v", rep.TotalCalls, rep.CallsByTool, wantTools)
	}
	if rep.Uncommitted != 1 {
		t.Errorf("uncommitted_intents = %d, want 1", rep.Uncommitted)
	}
	wantEffects := []ReportEffect{
		{Effect: broker.EffectWorkspaceRead, Decision: "allowed", Count: 2},
		{Effect: broker.EffectWorkspaceWrite, Decision: "allowed", Count: 3},
	}
	if !reflect.DeepEqual(rep.Effects, wantEffects) {
		t.Errorf("effects = %+v, want %+v", rep.Effects, wantEffects)
	}
	wantBudgets := []ReportBudget{
		{Effect: broker.EffectWorkspaceRead, Scope: broker.WorkspaceScope, Minted: 50, Used: 2, Left: 48},
		{Effect: broker.EffectWorkspaceWrite, Scope: broker.WorkspaceScope, Minted: 50, Used: 3, Left: 47},
	}
	if !reflect.DeepEqual(rep.Budgets, wantBudgets) {
		t.Errorf("budgets = %+v, want %+v", rep.Budgets, wantBudgets)
	}
	wantRefusals := ReportRefusals{
		Count:  1,
		ByTool: map[string]int{"workspace-restore": 1},
		First:  []ReportRefusal{{Entry: 0, Tool: "workspace-restore", Reason: "checkpoint not found"}},
	}
	if !reflect.DeepEqual(rep.HandlerRefusals, wantRefusals) {
		t.Errorf("handler_refusals = %+v, want %+v", rep.HandlerRefusals, wantRefusals)
	}
}
