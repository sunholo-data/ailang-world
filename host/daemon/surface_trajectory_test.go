package daemon

import (
	"encoding/json"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/sunholo-data/ailang-world/host/broker"
	"github.com/sunholo-data/ailang-world/host/egressproxy"
	"github.com/sunholo-data/ailang-world/host/hashref"
	"github.com/sunholo-data/ailang-world/host/store"
	"github.com/sunholo-data/ailang-world/host/surface"
	"github.com/sunholo-data/ailang-world/host/surfacepage"
)

func TestSurfaceTrajectoryPrivateTranscriptAndNodeScope(t *testing.T) {
	cfg, _ := followFixture(t, 2)
	d := newFollowDaemon(t, cfg)
	injectFollow(d, followSnapshotFor(t, "trajectory", []string{"repo0", "repo1"}, nil))
	start := overlayStart("wa1", d.follow.config.Repos[0].Repo, time.Now())
	const secret = "raw-host-private-prompt"
	const raw = `{"type":"system","subtype":"init","cwd":"/private/work"}
{"type":"assistant","message":{"content":"` + secret + `"}}
{"type":"result","result":"ghp_fakeprivatevalue123","subtype":"success"}
`
	digest := hashref.SumSHA256([]byte(raw))
	start.Launches = []store.EpisodeLaunch{{Mode: "interactive", TranscriptState: "kept",
		Transcript: "/must/not/use/transcript.jsonl", TranscriptSHA256: digest.String()}}
	mintSurfaceTaskStart(t, d, start)
	dir := filepath.Join(filepath.Dir(d.cfg.DBPath), "sessions")
	if err := os.Mkdir(dir, 0700); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(dir, "wa1.transcript.jsonl")
	if err := os.WriteFile(path, []byte(raw), 0600); err != nil {
		t.Fatal(err)
	}

	get := func(brane, at string) (int, string) {
		t.Helper()
		q := url.Values{"brane": {brane}, "at": {at}}
		res := followRequest(d, "/surface/trajectory.json?"+q.Encode())
		return res.Code, res.Body.String()
	}
	status, body := get("repo0:brane:shared", "repo0:episode:wa1")
	if status != 200 || strings.Contains(body, secret) || strings.Contains(body, "ghp_") ||
		strings.Contains(body, "/private") || strings.Contains(body, "/must/") {
		t.Fatalf("projection status %d or unsanitized response %s", status, body)
	}
	var out surfaceTrajectory
	if err := json.Unmarshal([]byte(body), &out); err != nil {
		t.Fatal(err)
	}
	if out.SourceState != "repo0:episode:wa1" || out.Episode != "wa1" ||
		!out.Harness.Available || len(out.Harness.Events) != 3 || out.Harness.Events[1].Kind != "assistant-event" ||
		!out.World.Available || len(out.World.Calls) != 0 || strings.Contains(body, "rawTranscript") {
		t.Fatalf("unexpected trajectory: %+v", out)
	}
	if code, _ := get("repo1:brane:shared", "repo1:episode:wa1"); code != 404 {
		t.Fatalf("wrong repo: status %d", code)
	}
	if code, _ := get("repo1:brane:shared", "repo0:episode:wa1"); code != 400 {
		t.Fatalf("mixed repos: status %d", code)
	}
	if err := os.WriteFile(path, []byte(raw+"tampered"), 0600); err != nil {
		t.Fatal(err)
	}
	status, body = get("repo0:brane:shared", "repo0:episode:wa1")
	if status != 200 || strings.Contains(body, "rawTranscript") || !strings.Contains(body, `"harness":{"available":false,"events":[]}`) {
		t.Fatalf("tampered file was offered: %d %s", status, body)
	}
}

func TestSurfaceTrajectoryMergeResolvesOnlyVerifiedLinkedStep(t *testing.T) {
	cfg, _ := followFixture(t, 1)
	d := newFollowDaemon(t, cfg)
	snapshot := followSnapshotFor(t, "trajectory-landed", []string{"repo0"}, nil)
	injectFollow(d, snapshot)
	var step surface.State
	for _, s := range snapshot.Envelope.Repos[0].Index.States {
		if s.Kind == surface.KindStep && s.PR > 0 && s.Brane != "" {
			step = s
			break
		}
	}
	if step.ID == "" {
		t.Fatal("fixture lacks a landed PR step")
	}
	start := overlayStart("wa1", d.follow.config.Repos[0].Repo, time.Now())
	mintSurfaceTaskStart(t, d, start)
	q := url.Values{"brane": {"repo0:brane:shared"}, "at": {"repo0:commit:" + step.Merge}}
	endpoint := "/surface/trajectory.json?" + q.Encode()
	front := func() surfacepage.StackFront {
		t.Helper()
		res := followRequest(d, "/surface/stack.json?"+q.Encode())
		var st surfacepage.FollowStack
		if res.Code != 200 || json.Unmarshal(res.Body.Bytes(), &st) != nil {
			t.Fatalf("merge stack: %d %s", res.Code, res.Body)
		}
		return st.Front
	}
	if got := front(); got.TrajectoryEpisode != "" {
		t.Fatalf("merge before trusted alias: %+v", got)
	}
	if got := followRequest(d, endpoint); got.Code != 404 {
		t.Fatalf("merge without alias: %d %s", got.Code, got.Body)
	}
	snapshot.Envelope.Open.Episodes = nil
	snapshot.Envelope.Open.Aliases = []surface.EpisodeAlias{{ID: "repo0:episode:wa1", Target: "repo0:commit:" + step.ID}}
	if err := surface.ValidateFollow(snapshot.Envelope); err != nil {
		t.Fatal(err)
	}
	if got := front(); got.TrajectoryEpisode != "wa1" || got.Run != nil || got.TaskBody != "" {
		t.Fatalf("linked episode may expose trajectory only: %+v", got)
	}
	got := followRequest(d, endpoint)
	var data surfaceTrajectory
	if got.Code != 200 || json.Unmarshal(got.Body.Bytes(), &data) != nil ||
		data.Episode != "wa1" || data.SourceState != "repo0:commit:"+step.ID {
		t.Fatalf("linked merge: %d %s", got.Code, got.Body)
	}
}

// A scrubbed transcript (the token-in-stream refusal) projects no harness events, at any
// point in time. The surface no longer offers a raw transcript of any kind.
func TestSurfaceTrajectoryScrubbedTranscriptProjectsNoEvents(t *testing.T) {
	cfg, _ := followFixture(t, 1)
	d := newFollowDaemon(t, cfg)
	dir := filepath.Join(filepath.Dir(cfg.DBPath), "sessions")
	if err := os.Mkdir(dir, 0700); err != nil {
		t.Fatal(err)
	}
	data := []byte(`{"world_refusal":"session token in agent stream; scrubbed"}` + "\n")
	digest := hashref.SumSHA256(data)
	if err := os.WriteFile(filepath.Join(dir, "e1.transcript.jsonl"), data, 0600); err != nil {
		t.Fatal(err)
	}
	start := &store.EpisodeStart{Episode: "e1", Agent: "codex", Launches: []store.EpisodeLaunch{
		{Mode: "interactive", TranscriptState: "scrubbed", TranscriptSHA256: digest.String(), EndedAt: "2026-10-21T09:01:00Z"},
	}}
	ctx := boundedTestContext(t)
	if h := d.readTrajectoryHarness(ctx, start, time.Time{}); h.Available || len(h.Events) != 0 {
		t.Fatalf("scrubbed transcript projected events: %+v", h)
	}
	if h := d.readTrajectoryHarness(ctx, start, time.Date(2026, 10, 21, 9, 0, 0, 0, time.UTC)); h.Available || len(h.Events) != 0 {
		t.Fatalf("later launch leaked into history: %+v", h)
	}
}

func TestSurfaceTrajectoryCommittedCallsStayInSelectedEpisodeHistory(t *testing.T) {
	seed := seedTwoEpisodes(t)
	ctx := boundedTestContext(t)
	got := readTrajectoryWorld(ctx, seed.d.intents, seed.d.reads, "ep-a", time.Time{})
	if !got.Available || got.Truncated || len(got.Calls) != 7 || got.Calls[0].Entry != 1 ||
		got.Calls[6].Entry != 10 || got.Calls[6].Surface != "a2a" || got.Calls[6].Tool != "ailang-edit" {
		t.Fatalf("unexpected committed evidence: %+v", got)
	}
	got = readTrajectoryWorld(ctx, seed.d.intents, seed.d.reads, "ep-a", time.Unix(1_800_000_007, 0))
	for _, call := range got.Calls {
		if call.Entry > 7 || call.Entry == 2 || call.Entry == 5 {
			t.Fatalf("later or other episode call leaked: %+v", call)
		}
	}
	if len(got.Calls) == 0 {
		t.Fatalf("no calls before cutoff: %+v", got)
	}
}

func TestSurfaceTrajectoryHarnessCapsProjectedEvents(t *testing.T) {
	const line = `{"type":"response_item","payload":{"type":"function_call","arguments":"private"}}` + "\n"
	data := []byte(strings.Repeat(line, maxTrajectoryEvents+1))
	start := &store.EpisodeStart{Launches: []store.EpisodeLaunch{{}}}
	got := projectTrajectoryHarness(boundedTestContext(t), start, time.Time{}, data, []hashref.HashRef{hashref.SumSHA256(data)})
	if !got.Available || !got.Truncated || len(got.Events) != maxTrajectoryEvents ||
		got.Events[0] != (trajectoryEvent{Kind: "tool-called", Launch: 1}) {
		t.Fatalf("harness count %d, available %v, truncated %v", len(got.Events), got.Available, got.Truncated)
	}
}

func TestSurfaceTrajectoryAgyTranscriptProjectsWithoutPrivateContent(t *testing.T) {
	cfg, _ := followFixture(t, 1)
	d := newFollowDaemon(t, cfg)
	injectFollow(d, followSnapshotFor(t, "trajectory-agy", []string{"repo0"}, nil))
	start := overlayStart("wa1", d.follow.config.Repos[0].Repo, time.Now())
	start.Agent = "agy"
	const secret = "agy-private-thinking-secret"
	const raw = `{"step_index":0,"type":"USER_INPUT","created_at":"2026-11-24T10:00:00Z","content":"` + secret + `"}
{"step_index":1,"type":"PLANNER_RESPONSE","created_at":"2026-11-24T10:00:01Z","thinking":"` + secret + `","tool_calls":[{"name":"call_mcp_tool"}]}
{"step_index":2,"type":"GENERIC","created_at":"2026-11-24T10:00:02Z","content":"tool output"}
{"step_index":3,"type":"PLANNER_RESPONSE","created_at":"2026-11-24T10:00:03Z","content":"done"}
`
	digest := hashref.SumSHA256([]byte(raw))
	start.Launches = []store.EpisodeLaunch{{Mode: "interactive", TranscriptState: "kept",
		Transcript: "/must/not/leak/transcript.jsonl", TranscriptSHA256: digest.String()}}
	mintSurfaceTaskStart(t, d, start)
	dir := filepath.Join(filepath.Dir(d.cfg.DBPath), "sessions")
	if err := os.MkdirAll(dir, 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "wa1.transcript.jsonl"), []byte(raw), 0o600); err != nil {
		t.Fatal(err)
	}
	q := url.Values{"brane": {"repo0:brane:shared"}, "at": {"repo0:episode:wa1"}}
	res := followRequest(d, "/surface/trajectory.json?"+q.Encode())
	if res.Code != 200 || strings.Contains(res.Body.String(), secret) || strings.Contains(res.Body.String(), "/must/") {
		t.Fatalf("status %d or unsanitized body: %s", res.Code, res.Body.String())
	}
	var out surfaceTrajectory
	if err := json.Unmarshal(res.Body.Bytes(), &out); err != nil {
		t.Fatal(err)
	}
	wantKinds := []string{"turn-started", "tool-called", "tool-result", "assistant-event"}
	if !out.Harness.Available || len(out.Harness.Events) != len(wantKinds) {
		t.Fatalf("unexpected agy trajectory: %+v", out.Harness)
	}
	for i, want := range wantKinds {
		if out.Harness.Events[i].Kind != want || out.Harness.Events[i].At == "" {
			t.Errorf("event[%d] = %+v, want kind %q with timestamp", i, out.Harness.Events[i], want)
		}
	}
}

func TestSurfaceTrajectoryHarnessReadsRunningLaunch(t *testing.T) {
	cfg, _ := followFixture(t, 1)
	d := newFollowDaemon(t, cfg)
	ctx := boundedTestContext(t)
	worldDir := filepath.Dir(cfg.DBPath)
	const secret = "wld_abcdefghijklmnop1234"
	const raw = `{"type":"system","subtype":"init","timestamp":"2026-12-25T10:00:00Z"}
{"type":"assistant","timestamp":"2026-12-25T10:00:05Z","message":{"content":"` + secret + `"}}
`
	writeInflightStdout(t, worldDir, ".e1.stdout-1", raw, 0)
	start := &store.EpisodeStart{Episode: "e1", Agent: "claude", LaunchesStarted: 1}

	got := d.readTrajectoryHarness(ctx, start, time.Time{})
	if !got.Available || got.Truncated || len(got.Events) != 2 ||
		got.Events[0] != (trajectoryEvent{Launch: 1, Kind: "session-started", At: "2026-12-25T10:00:00Z"}) ||
		got.Events[1].Kind != "assistant-event" {
		t.Fatalf("running launch: %+v", got)
	}
	if body := string(mustMarshal(t, got)); strings.Contains(body, "wld_") || strings.Contains(body, "redacted") {
		t.Fatalf("private content left the daemon: %s", body)
	}
	if past := d.readTrajectoryHarness(ctx, start, time.Date(2026, 12, 25, 10, 0, 1, 0, time.UTC)); len(past.Events) != 1 {
		t.Fatalf("later event leaked into history: %+v", past)
	}

	// A second launch is running and the first one's transcript is not on disk.
	sealed := []byte(raw)
	start.Launches = []store.EpisodeLaunch{{Mode: "headless", TranscriptState: "kept", TranscriptSHA256: hashref.SumSHA256(sealed).String()}}
	if got = d.readTrajectoryHarness(ctx, start, time.Time{}); got.Available {
		t.Fatalf("no launch is running: %+v", got)
	}
	start.LaunchesStarted = 2
	if got = d.readTrajectoryHarness(ctx, start, time.Time{}); !got.Available || got.Events[0].Launch != 2 {
		t.Fatalf("second launch: %+v", got)
	}

	// Once a sealed transcript is there, only its digest decides.
	path := filepath.Join(worldDir, "sessions", "e1.transcript.jsonl")
	if err := os.WriteFile(path, append(sealed, "tampered"...), 0o600); err != nil {
		t.Fatal(err)
	}
	if got = d.readTrajectoryHarness(ctx, start, time.Time{}); got.Available {
		t.Fatalf("tampered transcript was replaced by the running one: %+v", got)
	}
	if err := os.WriteFile(path, sealed, 0o600); err != nil {
		t.Fatal(err)
	}
	if got = d.readTrajectoryHarness(ctx, start, time.Time{}); !got.Available || got.Events[0].Launch != 1 {
		t.Fatalf("sealed transcript: %+v", got)
	}
}

func TestSurfaceTrajectoryHarnessRunningLaunchBounds(t *testing.T) {
	cfg, _ := followFixture(t, 1)
	d := newFollowDaemon(t, cfg)
	ctx := boundedTestContext(t)
	worldDir := filepath.Dir(cfg.DBPath)

	agy := `{"event":"step_update","step_update":{"step_index":1,"state":"ACTIVE","step_type":"tool"}}
{"event":"step_update","step_update":{"step_index":1,"state":"DONE","step_type":"tool"}}
{"event":"step_update","step_update":{"step_index":2,"state":"DONE","step_type":"agent_response"}}
`
	writeInflightStdout(t, worldDir, ".e1.stdout-1", agy, 0)
	got := d.readTrajectoryHarness(ctx, &store.EpisodeStart{Episode: "e1", Agent: "agy"}, time.Time{})
	if len(got.Events) != 2 || got.Events[0].Kind != "tool-result" || got.Events[1].Kind != "assistant-event" {
		t.Fatalf("agy stream: %+v", got)
	}

	many := `{"type":"thread.started"}` + "\n" + strings.Repeat(`{"type":"item.completed"}`+"\n", maxTrajectoryEvents)
	writeInflightStdout(t, worldDir, ".e2.stdout-1", many, 0)
	got = d.readTrajectoryHarness(ctx, &store.EpisodeStart{Episode: "e2", Agent: "codex"}, time.Time{})
	if len(got.Events) != maxTrajectoryEvents || !got.Truncated || !got.Latest || got.Events[0].Kind != "item-completed" {
		t.Fatalf("%d events, truncated %v, latest %v", len(got.Events), got.Truncated, got.Latest)
	}

	target := filepath.Join(t.TempDir(), "elsewhere.jsonl")
	if err := os.WriteFile(target, []byte(many), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(target, filepath.Join(worldDir, "sessions", ".e3.stdout-1")); err != nil {
		t.Fatal(err)
	}
	if got = d.readTrajectoryHarness(ctx, &store.EpisodeStart{Episode: "e3", Agent: "codex"}, time.Time{}); got.Available {
		t.Fatalf("followed a symlink: %+v", got)
	}
}

func TestSurfaceTrajectoryCallMetaSanitizesTargetsAndStatus(t *testing.T) {
	cfg, _ := followFixture(t, 1)
	d := newFollowDaemon(t, cfg)
	ctx := boundedTestContext(t)
	putJSON := func(semanticID string, v any) string {
		t.Helper()
		obj := reportObject(semanticID, mustMarshal(t, v))
		if err := d.store.PutObject(ctx, obj); err != nil {
			t.Fatal(err)
		}
		return obj.Hash.String()
	}

	lookups := 64
	safeIn := putJSON("world/input/v1", map[string]any{"path": "host/surfacepage/app/app.css", "offset": 1, "limit": 100, "pattern": "top-secret-token"})
	target, status := trajectoryCallMeta(ctx, d.reads, &lookups, "ailang-read", safeIn, nil)
	if target != "host/surfacepage/app/app.css:1-100" || status != "refused" {
		t.Fatalf("ranged read meta = (%q, %q)", target, status)
	}

	unsafeIn := putJSON("world/input/v1", map[string]any{"path": "../outside/secret.txt", "pattern": "top-secret-token"})
	target, status = trajectoryCallMeta(ctx, d.reads, &lookups, "workspace-search", unsafeIn, nil)
	if target != "" || strings.Contains(target, "secret") {
		t.Fatalf("unsafe path leaked into target: %q (status %q)", target, status)
	}

	execIn := putJSON("world/input/v1", map[string]any{"command": "go-test", "args": []string{"./host/surfacepage/"}})
	target, _ = trajectoryCallMeta(ctx, d.reads, &lookups, "workspace-exec", execIn, nil)
	if target != "go-test" {
		t.Fatalf("exec command target = %q, want go-test", target)
	}
}

func TestSurfaceTrajectoryEgressProxyAuditAndRedaction(t *testing.T) {
	cfg, _ := followFixture(t, 1)
	d := newFollowDaemon(t, cfg)
	injectFollow(d, followSnapshotFor(t, "trajectory-egress", []string{"repo0"}, nil))
	start := overlayStart("wa1", d.follow.config.Repos[0].Repo, time.Now())
	mintSurfaceTaskStart(t, d, start)

	ctx := boundedTestContext(t)

	// 1. Episode-scoped egress proxy JSONL audit log: valid records project safely,
	//    foreign-episode and invalid (Secret.Read) records are dropped, and response
	//    bodies/headers never leak into /surface/trajectory.json.
	dir := filepath.Join(filepath.Dir(d.cfg.DBPath), "sessions")
	if err := os.MkdirAll(dir, 0o700); err != nil {
		t.Fatal(err)
	}
	records := []egressproxy.EffectRecord{
		{
			Schema:          egressproxy.RecordSchema,
			Effect:          egressproxy.EffectNetProxy,
			EpisodeID:       "wa1",
			TimestampUnix:   1700000100,
			Handle:          "github-ro",
			Host:            "api.github.com",
			Method:          "GET",
			Path:            "/repos/sunholo-data/ailang-world",
			StatusCode:      200,
			BudgetRemaining: 4,
			RedactionCount:  2,
			Replayed:        true,
			ResponseBody:    []byte(`{"never_leak_body":"opaque_payload_marker"}`),
		},
		{
			Schema:          egressproxy.RecordSchema,
			Effect:          egressproxy.EffectNetProxy,
			EpisodeID:       "other-episode",
			TimestampUnix:   1700000101,
			Handle:          "other-handle",
			Host:            "api.github.com",
			Method:          "GET",
			Path:            "/repos/other/repo",
			StatusCode:      200,
			BudgetRemaining: 1,
		},
		{
			Schema:          egressproxy.RecordSchema,
			Effect:          "Secret.Read",
			EpisodeID:       "wa1",
			TimestampUnix:   1700000102,
			Handle:          "forbidden-handle",
			Host:            "api.github.com",
			Method:          "GET",
			Path:            "/repos/bad",
			StatusCode:      200,
			BudgetRemaining: 1,
		},
	}
	jsonl, err := egressproxy.EncodeRecordsJSONL(records)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "wa1.egress.jsonl"), jsonl, 0o600); err != nil {
		t.Fatal(err)
	}

	q := url.Values{"brane": {"repo0:brane:shared"}, "at": {"repo0:episode:wa1"}}
	res := followRequest(d, "/surface/trajectory.json?"+q.Encode())
	if res.Code != 200 {
		t.Fatalf("trajectory status = %d body=%s", res.Code, res.Body.String())
	}
	body := res.Body.String()
	for _, forbidden := range []string{"opaque_payload_marker", "other-handle", "forbidden-handle"} {
		if strings.Contains(body, forbidden) {
			t.Fatalf("trajectory leaked %q:\n%s", forbidden, body)
		}
	}
	var out surfaceTrajectory
	if err := json.Unmarshal([]byte(body), &out); err != nil {
		t.Fatal(err)
	}
	if out.Egress == nil || !out.Egress.Available || len(out.Egress.Calls) != 1 {
		t.Fatalf("unexpected egress section: %+v", out.Egress)
	}
	c0 := out.Egress.Calls[0]
	if c0.Handle != "github-ro" || c0.Host != "api.github.com" || c0.Method != "GET" ||
		c0.Path != "/repos/sunholo-data/ailang-world" || c0.StatusCode != 200 ||
		c0.BudgetRemaining == nil || *c0.BudgetRemaining != 4 ||
		c0.RedactionCount != 2 || c0.RedactionBadge != "redacted" || !c0.Replayed {
		t.Fatalf("unexpected projected egress call: %+v", c0)
	}

	// 2. Brokered Net.Proxy effect record on a World tool call projects egress metadata
	//    and method+host+path target without leaking response body.
	putObj := func(semanticID string, payload []byte) hashref.HashRef {
		t.Helper()
		obj := reportObject(semanticID, payload)
		if err := d.store.PutObject(ctx, obj); err != nil {
			t.Fatal(err)
		}
		return obj.Hash
	}
	reqHash := putObj(broker.EffectRequestV1, []byte(`{"method":"POST","host":"bigquery.googleapis.com"}`))
	resPayload := mustMarshal(t, egressproxy.EffectRecord{
		Schema:          egressproxy.RecordSchema,
		Effect:          egressproxy.EffectNetProxy,
		Handle:          "bq-ro",
		Host:            "bigquery.googleapis.com",
		Method:          "POST",
		Path:            "/bigquery/v2/queries",
		StatusCode:      200,
		BudgetRemaining: 9,
		RedactionCount:  1,
		ResponseBody:    []byte(`{"secret_echo_never_leaks":true}`),
	})
	resHash := putObj(broker.EffectResultV1, resPayload)
	fx := broker.EffectRecord{
		Effect:       egressproxy.EffectNetProxy,
		Scope:        "secret:bq-ro",
		Cost:         1,
		Allowed:      true,
		BudgetBefore: 10,
		BudgetAfter:  9,
		RequestRef:   reqHash,
		ResultRef:    resHash,
	}
	fxHash := putObj(broker.EffectRecordV1, broker.EncodeRecord(fx))
	lookups := 64
	target, status, reason, eg, _ := trajectoryCallDetails(ctx, d.reads, &lookups, "egress-fetch", "", "", []string{fxHash.String()})
	if target != "POST bigquery.googleapis.com/bigquery/v2/queries" || status != "ok" || reason != "" || eg == nil {
		t.Fatalf("brokered egress call details = (%q, %q, %q, %+v)", target, status, reason, eg)
	}
	if eg.Handle != "bq-ro" || eg.Host != "bigquery.googleapis.com" || eg.BudgetRemaining == nil || *eg.BudgetRemaining != 9 || eg.RedactionCount != 1 || eg.RedactionBadge != "redacted" {
		t.Fatalf("unexpected brokered egress metadata: %+v", eg)
	}
}
