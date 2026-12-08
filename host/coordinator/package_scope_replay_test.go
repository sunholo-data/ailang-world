package coordinator

import (
	"errors"
	"fmt"
	"reflect"
	"strings"
	"testing"

	"github.com/sunholo-data/ailang-world/host/broker"
	"github.com/sunholo-data/ailang-world/host/hashref"
	"github.com/sunholo-data/ailang-world/host/store"
	"github.com/sunholo-data/ailang-world/host/transitionreg"
)

func replayRig(t *testing.T, plan string) (*rig, hashref.HashRef) {
	t.Helper()
	r := newRig(t, true)
	r.genesis()
	return r, r.source(fmt.Sprintf("module transitions/replay\n\nexport func main(input: string) -> string = %q\n", plan))
}

const replayPath, replayChild, replayScope = "packages/san/example.ail", "example.ail", "package:packages/san"

func checkSelectorReplay(t *testing.T, scope, remainder, fault, wantError string) {
	t.Helper()
	payload := func(path string) string { return fmt.Sprintf(`{"content":"new","op":"write","path":%q}`, path) }
	effects := effectJSON("e1", fxWrite, "worktree-file", "1", payload(replayPath))
	if fault == "multi-effect" {
		effects += "," + effectJSON("e2", fxWrite, fxScope, "1", payload(replayPath))
	}
	plan := mustCanon(t, planJSON(effects, "false", "null"))
	r, source := replayRig(t, string(plan))
	ctx := boundedTestContext(t)
	must := func(err error) {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
	}
	objects := &archiveObjects{Store: r.st, corrupt: func(o *store.Object) {
		if fault == "corrupt-result" && o.SemanticID == broker.EffectResultV1 {
			o.SemanticID = broker.EffectRequestV1
		}
	}}
	put := func(o store.Object) hashref.HashRef {
		// The broker reads results from the concrete store.
		objects.corrupt(&o)
		must(r.st.PutObject(ctx, o))
		return o.Hash
	}
	d := transitionreg.Descriptor{ID: "ailang-write", TransitionFn: source, Interpreter: r.interp, SemanticsEpoch: 1,
		InputSchema: []byte("{}"), OutputSchema: []byte("{}"), Access: transitionreg.EffectRequirement{Effect: fxWrite, Scope: fxScope},
		DeclaredEffects: []transitionreg.EffectRequirement{{Effect: fxWrite, Scope: fxScope, Cost: 1}}}
	raw, err := transitionreg.EncodeRevision(transitionreg.Revision{
		SemanticID: transitionreg.SemanticIDV1, InterfaceHash: transitionreg.InterfaceHashV1, Revision: 1, Entries: []transitionreg.Descriptor{d}})
	must(err)
	if fault != "wrong-revision" {
		raw = []byte(strings.ReplaceAll(string(raw), `"worktree"`, `"worktree-file"`))
	}
	archiveRef := put(store.Object{Hash: hashref.SumSHA256(raw), Payload: raw,
		SemanticID: transitionreg.SemanticIDV1, InterfaceHash: transitionreg.InterfaceHashV1})
	requestPath := replayPath
	if fault == "child-path" {
		requestPath = replayChild
	}
	req := object("fixture", broker.EffectRequestV1, []byte(fmt.Sprintf("15:Workspace.Write%d:%s1:%d:%s", len(scope), scope, now, payload(requestPath))))
	if fault == "wrong-kind" {
		req.SemanticID = broker.EffectResultV1
	}
	if fault != "missing-object" {
		put(req)
	}
	record := broker.EffectRecord{Effect: fxWrite, Scope: scope, Cost: 1, BudgetBefore: 2, BudgetAfter: 1,
		Allowed: true, RequestRef: req.Hash, Selector: "worktree-file", ResolvedRemainder: remainder,
		ResultRef: put(object("fixture", broker.EffectResultV1, []byte(`{"ok":true}`)))}
	if fault == "removed-live-state" {
		record.Failed, record.Failure, record.ResultRef = true, broker.FailPackageScopeDenied+": protected-path", hashref.HashRef{}
		record.BudgetBefore, record.BudgetAfter = 1, 0
	}
	ref := put(object("fixture", broker.EffectRecordV1, broker.EncodeRecord(record)))
	outBytes := []byte(fmt.Sprintf(`{"ok":true,"world":{"effects":[{"id":"e1","record":%q,"status":"ok"}],"plan":%q}}`, ref, hashref.SumSHA256(plan)))
	c := r.coordinator(r.st, r.runner)
	if fault == "removed-live-state" {
		outBytes = []byte(fmt.Sprintf(`{"world":{"effects":[{"id":"e1","reason":%q,"record":%q,"status":"failed"}],"plan":%q}}`, record.Failure, ref, hashref.SumSHA256(plan)))
	}
	refs := []hashref.HashRef{ref}
	if fault == "multi-effect" {
		record.Scope, record.Selector, record.ResolvedRemainder = fxScope, "", ""
		record.RequestRef = put(object("fixture", broker.EffectRequestV1, []byte(fmt.Sprintf("15:Workspace.Write8:worktree1:%d:%s", now, payload(replayPath)))))
		refs = append(refs, put(object("fixture", broker.EffectRecordV1, broker.EncodeRecord(record))))
		outBytes = []byte(fmt.Sprintf(`{"world":{"effects":[{"id":"e1","record":%q,"status":"ok"},{"id":"e2","record":%q,"status":"ok"}],"plan":%q}}`, ref, refs[1], hashref.SumSHA256(plan)))
	}
	res, err := c.commitEffectInvocation(ctx, SurfaceMCP, "replay", fxEp, d, []byte("{}"), outBytes, nil, plan, archiveRef, refs, now, nil)
	must(err)
	if fault == "multi-effect" {
		before := snapshotReplayState(t, r, res)
		if before.record.SemanticID != RecordV2 || strings.Contains(string(before.record.Payload), `"registryRef":`) {
			t.Fatalf("committed multi-effect record must omit registryRef: %s", before.record.Payload)
		}
		got, err := c.replay(ctx, res.InvocationID, r.replayBinder(), transitionreg.NewReader(objects))
		var divergence *ReplayDivergenceError
		if got != nil || !errors.As(err, &divergence) || divergence.Stage != "plan" ||
			!strings.Contains(divergence.Reason, "archived registry reference") {
			t.Fatalf("mixed plan replay = %q, %v, want plan divergence at archived registry reference", got, err)
		}
		if !reflect.DeepEqual(snapshotReplayState(t, r, res), before) || objects.headReads != 0 {
			t.Fatal("rejected mixed plan changed state or read the live registry head")
		}
		return
	}
	objects.corrupt = func(o *store.Object) {
		if fault == "corrupt-bytes" && o.Hash == req.Hash {
			o.Payload = append(o.Payload, ' ')
		}
	}
	c.cfg.Store = objects
	if out, err := c.Replay(ctx, res.InvocationID, r.replayBinder()); out != nil || err == nil || !strings.Contains(err.Error(), "file selector replay is disabled") {
		t.Fatalf("public replay admitted the archived selector plan: %q, %v", out, err)
	}
	got, err := c.replay(ctx, res.InvocationID, r.replayBinder(), transitionreg.NewReader(objects))
	if wantError != "" && (err == nil || !strings.Contains(err.Error(), wantError) || got != nil) {
		t.Errorf("replayed %q with error %v, want refusal %q", got, err, wantError)
	}
	if wantError == "" && (err != nil || string(got) != string(outBytes)) {
		t.Fatalf("replay of archived worktree path: got %q (%v), want %q", got, err, outBytes)
	}
	if fault == "removed-live-state" {
		denial := put(object("fixture", broker.EffectRecordV1, broker.EncodeRecord(broker.EffectRecord{
			Effect: fxWrite, Scope: scope, Cost: 1, Selector: "worktree-file", RequestRef: req.Hash, Denial: broker.LabelDeniedBudget,
		})))
		inv, err := r.replayBinder()([]broker.Capability{broker.ReplayGrant(record, now)}, []hashref.HashRef{ref, denial}).
			Bind(broker.Manifest{Declared: []broker.Requirement{{Effect: fxWrite, Scope: scope, Cost: 1}}})
		must(err)
		request := broker.EffectRequest{Effect: fxWrite, Scope: scope, Cost: 1, Now: now}
		out, gotRef, err := inv.ReplayFileSelector(ctx, request, []byte(payload(replayPath)), objects.GetObject)
		var failed *broker.EffectFailedError
		if !errors.As(err, &failed) || failed.Reason != record.Failure || out != nil || gotRef != ref {
			t.Fatalf("recorded package refusal lost its typed failure: %q, %s, %v", out, gotRef, err)
		}
		_, gotRef, err = inv.ReplayFileSelector(ctx, request, []byte(payload(replayPath)), objects.GetObject)
		var denied *broker.DenialError
		if !errors.As(err, &denied) || denied.Decision.Label != broker.LabelDeniedBudget || gotRef != denial {
			t.Fatalf("recorded package refusal did not consume one unit: %s, %v", gotRef, err)
		}
	}
	r.assertHead(res.WorldRef)
	rows, err := r.st.EpisodeEffectReceipts(ctx, fxEp, 2)
	spend, spendErr := r.st.EffectSpend(ctx, fxEp)
	if err != nil || len(rows) != 0 || spendErr != nil || len(spend) != 0 || objects.headReads != 0 {
		t.Fatalf("replay changed effect receipts or spend, or read the live head: %v (%v), %v (%v), reads=%d", rows, err, spend, spendErr, objects.headReads)
	}
}

func TestPackageScopedReplayOriginalRequestRef(t *testing.T) {
	t.Run("missing-object", func(t *testing.T) {
		checkSelectorReplay(t, replayScope, replayChild, "missing-object", "original request object unavailable")
	})
	t.Run("wrong-kind", func(t *testing.T) {
		checkSelectorReplay(t, replayScope, replayChild, "wrong-kind", "original request object identity mismatch")
	})
	t.Run("changed-hash-and-bytes", func(t *testing.T) {
		const want = "original request ref or bytes mismatch"
		checkSelectorReplay(t, replayScope, replayChild, "child-path", want)
		checkSelectorReplay(t, replayScope, replayChild, "corrupt-bytes", want)
		checkSelectorReplay(t, replayScope, replayChild, "", "")
	})
	t.Run("worktree-frame", func(t *testing.T) {
		checkSelectorReplay(t, replayScope, replayChild, "", "")
		checkSelectorReplay(t, replayScope, replayPath, "", "historical selector remainder mismatch")
	})
	t.Run("corrupt-result", func(t *testing.T) {
		checkSelectorReplay(t, replayScope, replayChild, "corrupt-result", "invalid selector result object")
	})
	t.Run("wrong-archived-revision", func(t *testing.T) {
		checkSelectorReplay(t, replayScope, replayChild, "wrong-revision", "archived descriptor fields mismatch")
	})
}

func TestPackageScopedConcurrentBudgetReplay(t *testing.T) {
	t.Run("illegal-concrete-tuple", func(t *testing.T) {
		checkSelectorReplay(t, "history", replayPath, "", "invalid concrete selector tuple")
	})
	t.Run("removed-live-state", func(t *testing.T) {
		checkSelectorReplay(t, replayScope, "", "removed-live-state", "")
	})
	t.Run("multi-effect-plan", func(t *testing.T) {
		checkSelectorReplay(t, replayScope, replayChild, "multi-effect", "")
		// L1 caps v1 plans at one effect.
		checkPackageReplayLegacy(t, false)
	})
}

type replayState struct {
	receipt store.Receipt
	effects []store.Receipt
	spend   map[store.EffectKey]int64
	record  store.Object
}

func snapshotReplayState(t *testing.T, r *rig, res Result) replayState {
	t.Helper()
	r.assertHead(res.WorldRef)
	ctx := boundedTestContext(t)
	receipt, found, receiptErr := r.st.GetReceipt(ctx, res.InvocationID)
	effects, effectsErr := r.st.EpisodeEffectReceipts(ctx, fxEp, 3)
	spend, spendErr := r.st.EffectSpend(ctx, fxEp)
	record, stored, objectErr := r.st.GetObject(ctx, res.RecordRef)
	if !found || !stored || errors.Join(receiptErr, effectsErr, spendErr, objectErr) != nil {
		t.Fatalf("replay snapshot: receipt=%t record=%t errors=%v", found, stored, errors.Join(receiptErr, effectsErr, spendErr, objectErr))
	}
	return replayState{receipt, effects, spend, record}
}

func TestPackageScopedReplayLegacyPlan(t *testing.T) {
	checkPackageReplayLegacy(t, true)
}

func checkPackageReplayLegacy(t *testing.T, withArchive bool) {
	t.Helper()
	r, source := replayRig(t, readPlan(false))
	r.describe("legacy", source, "Invoke", fxReadReq)
	r.publish()
	ctx := boundedTestContext(t)
	handler := &probe{}
	c := r.fxCoordinator(r.st, r.runner, broker.Registry{fxRead: handler})
	res, err := c.Dispatch(ctx, r.call("legacy", "legacy", append(fxGrants(2), grants...)))
	if err != nil {
		t.Fatal(err)
	}
	rec := r.recordV2(res.RecordRef)
	for _, ref := range []hashref.HashRef{res.RecordRef, hashref.MustParse(rec.Effects[0])} {
		obj, ok, err := r.st.GetObject(ctx, ref)
		raw := string(obj.Payload)
		if err != nil || !ok || strings.Contains(raw, `"registryRef":`) ||
			strings.Contains(raw, `"selector":`) || strings.Contains(raw, `"resolvedRemainder":`) {
			t.Fatalf("expected committed legacy record shape: %s (found=%v, err=%v)", raw, ok, err)
		}
	}
	before := snapshotReplayState(t, r, res)
	if len(before.effects) != 1 || r.spend() != 1 || handler.n.Load() != 1 {
		t.Fatalf("Read did not commit one effect: receipts=%d, spend=%d, calls=%d", len(before.effects), r.spend(), handler.n.Load())
	}
	var out []byte
	if withArchive {
		out, err = c.replay(ctx, res.InvocationID, r.replayBinder(), transitionreg.NewReader(r.st))
	} else {
		out, err = c.Replay(ctx, res.InvocationID, r.replayBinder())
	}
	if err != nil || string(out) != string(res.OutputBytes) {
		t.Fatalf("committed legacy output: got %q (%v), want %q", out, err, res.OutputBytes)
	}
	if handler.n.Load() != 1 || !reflect.DeepEqual(snapshotReplayState(t, r, res), before) {
		t.Fatal("selector-free replay changed receipts, spend, record, or handler calls")
	}
}
