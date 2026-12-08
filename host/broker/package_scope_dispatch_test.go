package broker

import (
	"context"
	"errors"
	"testing"

	"github.com/sunholo-data/ailang-world/host/hashref"
	"github.com/sunholo-data/ailang-world/host/store"
)

func TestPackageScopeDescriptorShape(t *testing.T) {
	const write, del = EffectWorkspaceWrite, EffectWorkspaceDelete
	s := &Session{}
	for _, arm := range []struct {
		name  string
		edits []func(*Manifest)
	}{
		{"unlisted-id", []func(*Manifest){func(m *Manifest) { m.TransitionID = "package-write" }}},
		{"access-effect-and-cost", []func(*Manifest){func(m *Manifest) { m.Access.Effect = del }, func(m *Manifest) { m.Access.Cost = 1 }}},
		{"declared-triple", []func(*Manifest){func(m *Manifest) { m.Declared[0].Effect = del }, func(m *Manifest) { m.Declared[0].Scope = "worktree" }, func(m *Manifest) { m.Declared[0].Cost = 0 }}},
		{"extra-declaration", []func(*Manifest){func(m *Manifest) { m.Declared = append(m.Declared, Requirement{write, "worktree", 1}) }}},
	} {
		t.Run(arm.name, func(t *testing.T) {
			for _, edit := range arm.edits {
				m := Manifest{"ailang-write", Requirement{write, worktreeFileScope, 0}, []Requirement{{write, worktreeFileScope, 1}}}
				edit(&m)
				var shape fileSelectorShapeError
				if bound, err := s.Bind(m); bound != nil || !errors.As(err, &shape) {
					t.Errorf("want typed selector shape refusal for %+v, bound=%v err=%v", m, bound, err)
				}
			}
		})
	}
}

func TestPackageStagedSelectorDispatch(t *testing.T) {
	const write, pkg, payload = EffectWorkspaceWrite, "package:packages/a-b_0", `{"path":"packages/a-b_0/x.ail"}`
	selector := EffectRequest{write, worktreeFileScope, 1, 10}
	t.Run("replay-mode", func(t *testing.T) {
		st, ctx := openTestStore(t), boundedTestContext(t)
		grants := []Capability{{write, pkg, 20, 2}}
		reg := Registry{write: HandlerFunc(func(context.Context, EffectRequest, []byte) ([]byte, error) {
			return []byte("written"), nil
		})}
		_, recorded, err := NewSession(st, "replay-mode", grants, reg).invokeResolved(ctx, EffectRequest{write, pkg, 1, 10}, []byte(payload))
		if err != nil {
			t.Fatal(err)
		}
		replay := NewReplaySession(st, grants, nil, []hashref.HashRef{recorded})
		bound, err := replay.Bind(Manifest{"ailang-write", Requirement{write, worktreeFileScope, 0}, []Requirement{{write, worktreeFileScope, 1}}})
		if err != nil {
			t.Fatal(err)
		}
		out, ref, err := bound.requestFileSelector(ctx, selector, []byte(payload))
		if err == nil || err.Error() != "broker: staged file selector requires a live session" || out != nil || !ref.IsZero() || replay.next != 0 || replay.epoch != 0 {
			t.Fatalf("replay selector must refuse before consuming a record: out=%q ref=%v err=%v next=%d epoch=%d", out, ref, err, replay.next, replay.epoch)
		}
	})
	for _, arm := range []struct {
		name, scope  string
		budget, want int64
		requests     []EffectRequest
	}{
		{"original-triple", pkg, 2, 0, []EffectRequest{{EffectWorkspaceDelete, worktreeFileScope, 1, 10}, {write, worktreeFileScope, 0, 10}, {write, pkg, 1, 10}}},
		{"concrete-grant", pkg, 2, 1, []EffectRequest{selector}},
		{"concrete-grant/lead", "worktree", 2, 1, []EffectRequest{selector}},
		{"exhausted", pkg, 0, 0, []EffectRequest{selector}},
	} {
		t.Run(arm.name, func(t *testing.T) {
			st, ctx, calls := openTestStore(t), boundedTestContext(t), 0
			handler := HandlerFunc(func(_ context.Context, req EffectRequest, body []byte) ([]byte, error) {
				calls++
				if req != (EffectRequest{write, arm.scope, 1, 10}) || string(body) != payload {
					t.Errorf("handler got request %+v and payload %q", req, body)
				}
				return []byte("written"), nil
			})
			grants := []Capability{{write, arm.scope, 20, arm.budget}, {EffectWorkspaceDelete, arm.scope, 20, 2}}
			s := NewSession(st, arm.name, grants, Registry{write: handler, EffectWorkspaceDelete: handler})
			bound, err := s.Bind(Manifest{"ailang-write", Requirement{write, worktreeFileScope, 0}, []Requirement{{write, worktreeFileScope, 1}}})
			if err != nil {
				t.Fatal(err)
			}
			for _, req := range arm.requests {
				out, ref, err := bound.requestFileSelector(ctx, req, []byte(payload))
				var denied *DenialError
				var undeclared *UndeclaredEffectError
				switch {
				case req != selector && (!errors.As(err, &undeclared) || *undeclared != (UndeclaredEffectError{req.Effect, req.Scope, req.Cost}) || !ref.IsZero() || out != nil):
					t.Errorf("want original triple refusal for %+v, got %v, ref=%v, out=%q", req, err, ref, out)
				case arm.budget == 0 && (!errors.As(err, &denied) || denied.Decision.Label != LabelDeniedBudget || ref.IsZero() || out != nil):
					t.Errorf("want exact budget denial, got %v, ref=%v, out=%q", err, ref, out)
				case arm.want == 1 && (err != nil || ref.IsZero() || string(out) != "written"):
					t.Errorf("want dispatch for concrete scope %q, got %v, ref=%v, out=%q", arm.scope, err, ref, out)
				}
			}
			spend, err := st.EffectSpend(ctx, arm.name)
			snap := s.CapabilitySnapshot(10)
			if err != nil || int64(len(spend)) != arm.want || spend[store.EffectKey{Effect: write, Scope: arm.scope}] != arm.want ||
				snap.Epoch != arm.want || snap.grants[0].Budget != arm.budget-arm.want || int64(calls) != arm.want {
				t.Errorf("want %d concrete intents, debits and calls, got spend=%v ledger=%+v calls=%d err=%v", arm.want, spend, snap, calls, err)
			}
		})
	}
}
