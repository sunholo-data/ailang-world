package why

import (
	"bytes"
	"context"
	"encoding/json"
	"net/url"
	"strings"
	"testing"

	"github.com/sunholo-data/ailang-world/host/broker"
	"github.com/sunholo-data/ailang-world/host/coordinator"
	"github.com/sunholo-data/ailang-world/host/egressproxy"
	"github.com/sunholo-data/ailang-world/host/hashref"
)

func TestWhyEgressAuditLineAndValidation(t *testing.T) {
	bb, ba := int64(5), int64(4)
	rec := egressproxy.EffectRecord{
		Schema:          egressproxy.RecordSchema,
		Effect:          egressproxy.EffectNetProxy,
		EpisodeID:       "ep-1",
		TimestampUnix:   1700000000,
		Handle:          "github-ro",
		Host:            "api.github.com",
		Method:          "GET",
		Path:            "/repos/sunholo-data/ailang-world",
		StatusCode:      200,
		RequestDigest:   "sha256:" + strings.Repeat("a", 64),
		ResponseDigest:  "sha256:" + strings.Repeat("b", 64),
		ResponseBody:    []byte(`{"should_never_appear_in_audit":"nope"}`),
		BudgetRemaining: 4,
		RedactionCount:  2,
		Replayed:        true,
	}
	raw, err := json.Marshal(rec)
	if err != nil {
		t.Fatal(err)
	}
	audit := parseEgressAudit(raw, &bb, &ba)
	if audit == nil {
		t.Fatal("parseEgressAudit returned nil for valid record")
	}
	wantLine := "egress: GET api.github.com/repos/sunholo-data/ailang-world · handle world-secret:github-ro · status 200 · budget 5→4 (4 left) · redacted 2 · replayed"
	if got := egressLine(audit); got != wantLine {
		t.Fatalf("egressLine =\n  %q\nwant:\n  %q", got, wantLine)
	}
	if audit.RedactionBadge != "redacted" {
		t.Fatalf("RedactionBadge = %q, want redacted", audit.RedactionBadge)
	}
	auditJSON, err := json.Marshal(audit)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(auditJSON), "should_never_appear_in_audit") {
		t.Fatalf("EgressAudit JSON leaked response body: %s", auditJSON)
	}

	// Clean (0 redactions) and wrapped under {"egress": ...} without broker budget pair.
	rec.RedactionCount = 0
	rec.Replayed = false
	wrapped, _ := json.Marshal(map[string]any{"egress": rec})
	cleanAudit := parseEgressAudit(wrapped, nil, nil)
	if cleanAudit == nil || cleanAudit.RedactionBadge != "clean" {
		t.Fatalf("wrapped clean audit = %+v", cleanAudit)
	}
	wantClean := "egress: GET api.github.com/repos/sunholo-data/ailang-world · handle world-secret:github-ro · status 200 · budget 4 left · clean (0 redacted)"
	if got := egressLine(cleanAudit); got != wantClean {
		t.Fatalf("clean egressLine = %q, want %q", got, wantClean)
	}

	// Invalid records (e.g. Secret.Read, localhost, negative redactions) are refused.
	for _, bad := range []egressproxy.EffectRecord{
		{Schema: "wrong", Effect: egressproxy.EffectNetProxy, Handle: "gh", Host: "api.github.com", Method: "GET", Path: "/", StatusCode: 200},
		{Schema: egressproxy.RecordSchema, Effect: "Secret.Read", Handle: "gh", Host: "api.github.com", Method: "GET", Path: "/", StatusCode: 200},
		{Schema: egressproxy.RecordSchema, Effect: egressproxy.EffectNetProxy, Handle: "gh", Host: "localhost", Method: "GET", Path: "/", StatusCode: 200},
		{Schema: egressproxy.RecordSchema, Effect: egressproxy.EffectNetProxy, Handle: "gh", Host: "api.github.com", Method: "GET", Path: "/", StatusCode: 200, RedactionCount: -1},
	} {
		b, _ := json.Marshal(bad)
		if got := parseEgressAudit(b, nil, nil); got != nil {
			t.Fatalf("parseEgressAudit accepted invalid record %+v -> %+v", bad, got)
		}
	}
}

func TestWhyWalkDisplaysNetProxyEffectAndStandaloneRecord(t *testing.T) {
	objects := map[string]Object{}
	putObj := func(semantic string, payload []byte) string {
		ref := Sum(payload)
		objects[ref] = Object{Hash: ref, SemanticID: semantic, Payload: payload}
		return ref
	}

	egRec := egressproxy.EffectRecord{
		Schema:          egressproxy.RecordSchema,
		Effect:          egressproxy.EffectNetProxy,
		EpisodeID:       "ep-egress",
		TimestampUnix:   1700000500,
		Handle:          "github-ro",
		Host:            "api.github.com",
		Method:          "GET",
		Path:            "/repos/sunholo-data/ailang-world",
		StatusCode:      200,
		RequestDigest:   "sha256:" + strings.Repeat("1", 64),
		ResponseDigest:  "sha256:" + strings.Repeat("2", 64),
		BudgetRemaining: 4,
		RedactionCount:  3,
	}
	egPayload, _ := json.Marshal(egRec)

	// Entry 1: v2 coordinator invocation carrying a Net.Proxy effect record.
	inRef := putObj(coordinator.InputV1, []byte(`{"handle":"github-ro","path":"/repos/sunholo-data/ailang-world"}`))
	reqRef := putObj(broker.EffectRequestV1, []byte(`{"method":"GET","host":"api.github.com"}`))
	resRef := putObj(broker.EffectResultV1, egPayload)
	fx := broker.EffectRecord{
		Effect:       egressproxy.EffectNetProxy,
		Scope:        "secret:github-ro",
		Cost:         1,
		Allowed:      true,
		BudgetBefore: 5,
		BudgetAfter:  4,
		RequestRef:   hashref.MustParse(reqRef),
		ResultRef:    hashref.MustParse(resRef),
	}
	fxRef := putObj(broker.EffectRecordV1, broker.EncodeRecord(fx))
	planRef := putObj(coordinator.EffectPlanV1, []byte(`{"effects":[{"id":"e1","effect":"Net.Proxy","scope":"secret:github-ro","cost":1}]}`))
	outBytes, _ := json.Marshal(map[string]any{
		"world": map[string]any{
			"plan":    planRef,
			"effects": []map[string]any{{"record": fxRef}},
		},
	})
	outRef := putObj(coordinator.OutputV1, outBytes)
	invBytes, _ := json.Marshal(map[string]any{
		"invocationId":   "mcp:ep-egress:1",
		"episodeId":      "ep-egress",
		"skillId":        "egress-fetch",
		"transitionFn":   "egress.fetch",
		"interpreter":    "sha256:pin",
		"semanticsEpoch": 1,
		"input":          inRef,
		"output":         outRef,
		"plan":           planRef,
		"effects":        []string{fxRef},
	})
	recRef := putObj(coordinator.RecordV2, invBytes)
	e1Header := Header{
		EntryIndex:     1,
		SemanticsEpoch: 1,
		TransitionFn:   "egress.fetch",
		Interpreter:    "sha256:pin",
		PrevEntryHash:  "sha256:genesis",
		WrittenBy:      "coordinator",
	}
	e1Hash := SumJSON(EntryWire{
		EntryIndex: 1, SemanticsEpoch: 1, TransitionFn: e1Header.TransitionFn,
		Interpreter: e1Header.Interpreter, PrevEntryHash: e1Header.PrevEntryHash,
		WrittenBy: e1Header.WrittenBy, TransitionRef: recRef,
	})
	e1 := Entry{Header: e1Header, EntryHash: e1Hash, TransitionRef: recRef}
	w1Ref := SumJSON(WorldWire{Revision: 1, StateRoot: outRef, LogHead: e1Hash})

	// Entry 2: standalone world/egress-proxy-record/v1 log entry (distinct payload so its content address differs from resRef).
	egRec2 := egRec
	egRec2.TimestampUnix = 1700000501
	egPayload2, _ := json.Marshal(egRec2)
	standaloneRef := putObj(egressproxy.RecordSchema, egPayload2)
	e2 := Entry{
		Header: Header{
			EntryIndex: 2, SemanticsEpoch: 1, TransitionFn: "egress.proxy",
			Interpreter: "sha256:pin", PrevEntryHash: e1Hash, WrittenBy: "egressproxy",
		},
		EntryHash:     "sha256:" + strings.Repeat("e", 64),
		TransitionRef: standaloneRef,
	}

	entries := map[string]Entry{"1": e1, "2": e2}
	worlds := map[string]World{w1Ref: {Ref: w1Ref, Revision: 1, StateRoot: outRef, LogHead: e1Hash}}

	getter := func(_ context.Context, path string) (int, []byte, error) {
		switch {
		case path == "/v1/health":
			b, _ := json.Marshal(Health{InterpreterRef: "sha256:pin", InterpreterVersion: "AILANG v1.8.0"})
			return 200, b, nil
		case strings.HasPrefix(path, "/v1/log/"):
			id := strings.TrimPrefix(path, "/v1/log/")
			if e, ok := entries[id]; ok {
				b, _ := json.Marshal(e)
				return 200, b, nil
			}
			return 404, nil, nil
		case strings.HasPrefix(path, "/v1/objects/"):
			rawRef := strings.TrimSuffix(strings.TrimPrefix(path, "/v1/objects/"), "?payload=true")
			ref, _ := url.PathUnescape(rawRef)
			if o, ok := objects[ref]; ok {
				b, _ := json.Marshal(o)
				return 200, b, nil
			}
			return 404, nil, nil
		case strings.HasPrefix(path, "/v1/worlds/"):
			rawRef := strings.TrimPrefix(path, "/v1/worlds/")
			ref, _ := url.PathUnescape(rawRef)
			if w, ok := worlds[ref]; ok {
				b, _ := json.Marshal(w)
				return 200, b, nil
			}
			return 404, nil, nil
		default:
			return 404, nil, nil
		}
	}

	r := Reader{Ctx: context.Background(), Get: getter}

	// Coordinator v2 entry with Net.Proxy effect.
	ch, err := r.BuildChain(e1, nil)
	if err != nil {
		t.Fatalf("BuildChain(e1): %v", err)
	}
	if !ch.OK {
		t.Fatalf("chain e1 not OK: %+v", ch)
	}
	var buf bytes.Buffer
	printChain(&buf, ch)
	text := buf.String()
	for _, want := range []string{
		"egress: GET api.github.com/repos/sunholo-data/ailang-world",
		"handle world-secret:github-ro",
		"status 200",
		"budget 5→4 (4 left)",
		"redacted 3",
	} {
		if !strings.Contains(text, want) {
			t.Fatalf("why text output missing %q:\n%s", want, text)
		}
	}

	// JSON output carries structured egress audit block.
	ans := Run(r, Target{Kind: "index", Index: 1}, Options{JSON: true})
	if ans.Exit != 0 {
		t.Fatalf("Run JSON exit=%d stderr=%s", ans.Exit, ans.Stderr)
	}
	if !strings.Contains(ans.Stdout, `"handle": "github-ro"`) || !strings.Contains(ans.Stdout, `"redaction_count": 3`) {
		t.Fatalf("Run JSON missing egress block:\n%s", ans.Stdout)
	}

	// Standalone world/egress-proxy-record/v1 entry.
	ch2, err := r.BuildChain(e2, nil)
	if err != nil {
		t.Fatalf("BuildChain(e2): %v", err)
	}
	var buf2 bytes.Buffer
	printChain(&buf2, ch2)
	if !strings.Contains(buf2.String(), "egress: GET api.github.com/repos/sunholo-data/ailang-world · handle world-secret:github-ro · status 200 · budget 4 left · redacted 3") {
		t.Fatalf("standalone why text output unexpected:\n%s", buf2.String())
	}
}
