package coordinator

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/sunholo-data/ailang-world/host/hashref"
	"github.com/sunholo-data/ailang-world/host/store"
	"github.com/sunholo-data/ailang-world/host/transitionreg"
)

type archiveObjects struct {
	*store.Store
	headReads int
	corrupt   func(*store.Object)
}

func (s *archiveObjects) GetRegistryHead(ctx context.Context, id string) (hashref.HashRef, bool, error) {
	s.headReads++
	return s.Store.GetRegistryHead(ctx, id)
}

func (s *archiveObjects) GetObject(ctx context.Context, ref hashref.HashRef) (store.Object, bool, error) {
	obj, ok, err := s.Store.GetObject(ctx, ref)
	if ok && s.corrupt != nil {
		s.corrupt(&obj)
	}
	return obj, ok, err
}

func TestPackageScopedReplayArchivedDescriptor(t *testing.T) {
	r := newRig(t, false)
	world := r.genesis()
	ctx := boundedTestContext(t)
	sourceRef := r.source(echoSrc)
	planBytes := []byte(canonical(t, planJSON(effectJSON("e1", fxWrite, "worktree-file", "1", `{"path":"a.txt"}`), "false", "null")))
	put := func(t *testing.T, raw string) hashref.HashRef {
		t.Helper()
		obj := store.Object{Hash: hashref.SumSHA256([]byte(raw)), SemanticID: transitionreg.SemanticIDV1, InterfaceHash: transitionreg.InterfaceHashV1, Payload: []byte(raw)}
		if err := r.st.PutObject(ctx, obj); err != nil {
			t.Fatal(err)
		}
		return obj.Hash
	}
	raw := canonical(t, `{"entries":[{"id":"ailang-write","transitionFn":"`+sourceRef.String()+`","interpreter":"`+r.interp.String()+`","semanticsEpoch":1,"access":{"effect":"Workspace.Write","scope":"worktree-file","cost":0},"declaredEffects":[{"effect":"Workspace.Write","scope":"worktree-file","cost":1}],"inputSchema":{},"outputSchema":{},"title":"","description":""}],"semanticID":"`+transitionreg.SemanticIDV1+`","interfaceHash":"`+transitionreg.InterfaceHashV1.String()+`","revision":1,"parent":""}`)
	ref := put(t, raw)
	d := transitionreg.Descriptor{ID: "ailang-write", TransitionFn: sourceRef, Interpreter: r.interp, SemanticsEpoch: 1}
	rec := recordV2{SkillID: d.ID, TransitionFn: sourceRef.String(), Interpreter: r.interp.String(), SemanticsEpoch: 1, Plan: hashref.SumSHA256(planBytes).String(), RegistryRef: ref.String()}
	checkout := filepath.Join(t.TempDir(), "a.txt")
	if err := os.WriteFile(checkout, []byte("original"), 0o600); err != nil {
		t.Fatal(err)
	}
	check := func(t *testing.T, record recordV2, corrupt func(*store.Object), want string) {
		t.Helper()
		objects := &archiveObjects{Store: r.st, corrupt: corrupt}
		err := verifyArchivedDescriptor(ctx, transitionreg.NewReader(objects), record, planBytes)
		if objects.headReads != 0 {
			t.Fatalf("historical registry head reads = %d, want zero", objects.headReads)
		}
		if want == "" && err != nil || want != "" && (err == nil || !strings.Contains(err.Error(), want)) {
			t.Fatalf("archive verification = %v, want %q", err, want)
		}
		r.assertHead(world.Ref)
		receipts, receiptErr := r.st.EpisodeEffectReceipts(ctx, fxEp, 1)
		spend, spendErr := r.st.EffectSpend(ctx, fxEp)
		body, readErr := os.ReadFile(checkout)
		if receiptErr != nil || spendErr != nil || readErr != nil || len(receipts) != 0 || len(spend) != 0 || string(body) != "original" {
			t.Fatalf("archive verification changed effect receipts, spend or checkout: %v %v %q (%v, %v, %v)", receipts, spend, body, receiptErr, spendErr, readErr)
		}
	}
	t.Run("moved-live-head", func(t *testing.T) {
		if err := r.st.SetRegistryHead(ctx, store.TransitionRegistryV1, ref); err != nil {
			t.Fatal(err)
		}
		moved := put(t, strings.ReplaceAll(raw, `"worktree-file"`, `"worktree"`))
		if err := r.st.CompareAndSetRegistryHead(ctx, store.TransitionRegistryV1, ref, moved); err != nil {
			t.Fatal(err)
		}
		check(t, rec, nil, "")
	})
	t.Run("hash-and-kind", func(t *testing.T) {
		check(t, rec, func(o *store.Object) { o.Payload = []byte(strings.Replace(raw, `"revision":1`, `"revision":0`, 1)) }, "object hash mismatch")
		check(t, rec, func(o *store.Object) { o.Hash = r.interp }, "object hash mismatch")
		check(t, rec, func(o *store.Object) { o.SemanticID = RecordV2 }, "semantic ID")
		check(t, rec, func(o *store.Object) { o.InterfaceHash = r.interp }, "interface hash")
		absent := rec
		absent.RegistryRef = put(t, " "+raw).String()
		check(t, absent, nil, "not canonical")
		absent.RegistryRef = hashref.SumSHA256([]byte("absent")).String()
		check(t, absent, nil, "is absent")
	})
	t.Run("descriptor-fields", func(t *testing.T) {
		for _, row := range []struct{ field, old, replacement, want string }{
			{"ID", "ailang-write", "ailang-edit", "ID mismatch"},
			{"source", sourceRef.String(), r.interp.String(), "fields mismatch"},
			{"interpreter", r.interp.String(), sourceRef.String(), "fields mismatch"},
			{"epoch", `"semanticsEpoch":1`, `"semanticsEpoch":2`, "fields mismatch"},
			{"access", `"cost":0`, `"cost":2`, "fields mismatch"},
			{"declaration", `"cost":1`, `"cost":2`, "fields mismatch"},
		} {
			t.Run(row.field, func(t *testing.T) {
				changed := rec
				changed.RegistryRef = put(t, strings.Replace(raw, row.old, row.replacement, 1)).String()
				check(t, changed, nil, "archived descriptor "+row.want)
			})
		}
	})
	t.Run("record-ref", func(t *testing.T) {
		selector := planEffectInvocation(world, SurfaceMCP, "call", fxEp, d, nil, nil, planBytes, nil, 1, ref)
		if got := selector.Objects[3].Payload; !strings.Contains(string(got), `"registryRef":"`+ref.String()+`"`) {
			t.Fatalf("selector record lacks captured archive reference: %s", got)
		}
		legacy := []byte(strings.ReplaceAll(string(planBytes), "worktree-file", "worktree"))
		withCapture := planEffectInvocation(world, SurfaceMCP, "call", fxEp, d, nil, nil, legacy, nil, 1, ref)
		withoutCapture := planEffectInvocation(world, SurfaceMCP, "call", fxEp, d, nil, nil, legacy, nil, 1)
		if got, want := string(withCapture.Objects[3].Payload), string(withoutCapture.Objects[3].Payload); got != want || strings.Contains(got, "registryRef") {
			t.Fatalf("legacy record bytes = %s, want unchanged %s", got, want)
		}
	})
}
