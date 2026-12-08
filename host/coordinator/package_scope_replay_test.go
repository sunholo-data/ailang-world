package coordinator

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/sunholo-data/ailang-world/host/broker"
	"github.com/sunholo-data/ailang-world/host/hashref"
	"github.com/sunholo-data/ailang-world/host/store"
	"github.com/sunholo-data/ailang-world/host/transitionreg"
)

func replayRig(t *testing.T, plan string) (*rig, hashref.HashRef) {
	t.Helper()
	bin := os.Getenv("WORLD_TOOL_AILANG_BIN")
	if bin == "" {
		t.Skip("WORLD_TOOL_AILANG_BIN is unset: archived replay needs the pinned interpreter")
	}
	t.Setenv("AILANG_BIN", bin)
	r := newRig(t, true)
	r.genesis()
	return r, r.source(fmt.Sprintf("module transitions/replay\n\nexport func main(input: string) -> string = %q\n", plan))
}

const replayPath, replayChild, replayScope = "packages/san/example.ail", "example.ail", "package:packages/san"

func checkSelectorReplay(t *testing.T, scope, remainder, fault, wantError string) {
	t.Helper()
	payload := func(path string) string { return fmt.Sprintf(`{"content":"new","op":"write","path":%q}`, path) }
	plan := mustCanon(t, planJSON(effectJSON("e1", fxWrite, "worktree-file", "1", payload(replayPath)), "false", "null"))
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
		second := effectJSON("e2", fxWrite, fxScope, "1", payload(replayPath))
		plan = mustCanon(t, planJSON(effectJSON("e1", fxWrite, "worktree-file", "1", payload(replayPath))+","+second, "true", "null"))
		record.Scope, record.Selector, record.ResolvedRemainder = fxScope, "", ""
		record.RequestRef = put(object("fixture", broker.EffectRequestV1, []byte(fmt.Sprintf("15:Workspace.Write8:worktree1:%d:%s", now, payload(replayPath)))))
		refs = append(refs, put(object("fixture", broker.EffectRecordV1, broker.EncodeRecord(record))))
		outBytes = []byte(fmt.Sprintf(`{"world":{"effects":[{"id":"e1","record":%q,"status":"ok"},{"id":"e2","record":%q,"status":"ok"}],"plan":%q}}`, ref, refs[1], hashref.SumSHA256(plan)))
	}
	res, err := c.commitEffectInvocation(ctx, SurfaceMCP, "replay", fxEp, d, []byte("{}"), outBytes, nil, plan, archiveRef, refs, now, nil)
	must(err)
	if fault == "multi-effect" {
		obj, ok, err := r.st.GetObject(ctx, res.RecordRef)
		if err != nil || !ok || obj.SemanticID != RecordV2 || strings.Contains(string(obj.Payload), `"registryRef":`) {
			t.Fatalf("committed multi-effect record must omit registryRef: %s (%v)", obj.Payload, err)
		}
		return
	}
	if fault == "removed-live-state" {
		root, err := filepath.EvalSymlinks(t.TempDir())
		must(err)
		packageDir := filepath.Join(root, filepath.Dir(replayPath))
		must(os.MkdirAll(packageDir, 0o700))
		creds, err := store.OpenCredentials(filepath.Join(root, "credentials.db"))
		must(err)
		t.Cleanup(func() { must(creds.Close()) })
		must(creds.MintSession(ctx, store.SessionRow{CredentialID: "old", EpisodeID: fxEp,
			GrantsJSON: string(mustJSON([]broker.Capability{broker.ReplayGrant(record, now)})), ExpiresAt: now + 1, CreatedAt: now}))
		must(os.Rename(packageDir, filepath.Join(root, "retired")))
		must(creds.RevokeSession(ctx, "old"))
		t.Setenv("WORLD_REPLAY_TEST_WORKTREE", root)
		c.cfg.Binder = func(string, []broker.Capability) transitionreg.Binder {
			t.Fatal("replay entered live dispatch (credentials, tree, preflight, policy or child)")
			return nil
		}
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
	})
}

func TestPackageScopedReplayLegacyPlan(t *testing.T) {
	r, source := replayRig(t, readPlan(false))
	r.describe("legacy", source, "Invoke", fxReadReq)
	r.publish()
	ctx := boundedTestContext(t)
	c := r.fxCoordinator(r.st, r.runner, broker.Registry{fxRead: &probe{}})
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
	out, err := c.replay(ctx, res.InvocationID, r.replayBinder(), transitionreg.NewReader(r.st))
	if err != nil || string(out) != string(res.OutputBytes) {
		t.Fatalf("committed legacy output: got %q (%v), want %q", out, err, res.OutputBytes)
	}
}
