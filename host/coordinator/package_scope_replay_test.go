package coordinator

import (
	"fmt"
	"os"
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
	put := func(o store.Object) hashref.HashRef {
		must(r.st.PutObject(ctx, o))
		return o.Hash
	}
	d := transitionreg.Descriptor{ID: "ailang-write", TransitionFn: source, Interpreter: r.interp, SemanticsEpoch: 1,
		InputSchema: []byte("{}"), OutputSchema: []byte("{}"), Access: transitionreg.EffectRequirement{Effect: fxWrite, Scope: fxScope},
		DeclaredEffects: []transitionreg.EffectRequirement{{Effect: fxWrite, Scope: fxScope, Cost: 1}}}
	raw, err := transitionreg.EncodeRevision(transitionreg.Revision{
		SemanticID: transitionreg.SemanticIDV1, InterfaceHash: transitionreg.InterfaceHashV1, Revision: 1, Entries: []transitionreg.Descriptor{d}})
	must(err)
	raw = []byte(strings.ReplaceAll(string(raw), `"worktree"`, `"worktree-file"`))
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
	ref := put(object("fixture", broker.EffectRecordV1, broker.EncodeRecord(record)))
	outBytes := []byte(fmt.Sprintf(`{"ok":true,"world":{"effects":[{"id":"e1","record":%q,"status":"ok"}],"plan":%q}}`, ref, hashref.SumSHA256(plan)))
	c := r.coordinator(r.st, r.runner)
	res, err := c.commitEffectInvocation(ctx, SurfaceMCP, "replay", fxEp, d, []byte("{}"), outBytes, nil, plan, archiveRef, []hashref.HashRef{ref}, now, nil)
	must(err)
	objects := &archiveObjects{Store: r.st, corrupt: func(o *store.Object) {
		if fault == "corrupt-bytes" && o.Hash == req.Hash {
			o.Payload = append(o.Payload, ' ')
		}
	}}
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
}

func TestPackageScopedConcurrentBudgetReplay(t *testing.T) {
	t.Run("illegal-concrete-tuple", func(t *testing.T) {
		checkSelectorReplay(t, "history", replayPath, "", "invalid concrete selector tuple")
	})
}
