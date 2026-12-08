package broker

import (
	"context"
	"errors"
	"fmt"
	"path/filepath"
	"strings"
	"testing"

	"github.com/sunholo-data/ailang-world/host/store"
)

func TestPackageGrantCutBrokerFence(t *testing.T) {
	t.Run("lead-delete-selector", func(t *testing.T) {
		const now, episode = 10, "lead-delete"
		const effect, payload = EffectWorkspaceDelete, `{"op":"delete","path":"packages/san/ok.ail"}`
		st := openTestStore(t)
		ctx := boundedTestContext(t)
		calls := 0
		s := NewSession(st, episode, []Capability{{effect, "worktree", 20, 2}}, Registry{
			effect: HandlerFunc(func(_ context.Context, req EffectRequest, body []byte) ([]byte, error) {
				calls++
				if req != (EffectRequest{effect, "worktree", 1, now}) || string(body) != payload {
					t.Errorf("legacy handler received %+v, %s", req, body)
				}
				return []byte("deleted"), nil
			}),
		})
		for _, scope := range []string{worktreeFileScope, "worktree"} {
			m := Manifest{TransitionID: "ailang-delete", Access: Requirement{effect, scope, 0},
				Declared: []Requirement{{effect, scope, 1}}}
			if got := Allows(s.CapabilitySnapshot(now), m.Access); !got.Allowed || got.Remaining != 2 {
				t.Fatalf("lead Delete access for %q = %+v", scope, got)
			}
			bound, err := s.Bind(m)
			if err != nil {
				t.Fatal(err)
			}
			out, ref, err := bound.Request(ctx, EffectRequest{effect, scope, 1, now}, []byte(payload))
			spend, spendErr := st.EffectSpend(ctx, episode)
			epoch := s.CapabilitySnapshot(now).Epoch
			if scope == worktreeFileScope {
				want := fmt.Sprintf("broker: reserved scope %q is disabled for live invocation", scope)
				if fmt.Sprint(err) != want || out != nil || !ref.IsZero() || calls != 0 || epoch != 0 || len(spend) != 0 || spendErr != nil {
					t.Fatalf("selector Delete must refuse before intent, debit and handler: err=%v, ref=%v, calls=%d, epoch=%d, spend=%v, spendErr=%v", err, ref, calls, epoch, spend, spendErr)
				}
			} else if err != nil || string(out) != "deleted" || ref.IsZero() || calls != 1 || epoch != 1 ||
				spendErr != nil || len(spend) != 1 || spend[store.EffectKey{Effect: effect, Scope: scope}] != 1 {
				t.Fatalf("legacy Delete must run once: out=%s, err=%v, ref=%v, calls=%d, epoch=%d, spend=%v, spendErr=%v", out, err, ref, calls, epoch, spend, spendErr)
			}
		}
	})
}

func packageDeleteSelector() (Manifest, EffectRequest) {
	const effect = EffectWorkspaceDelete
	return Manifest{TransitionID: "ailang-delete", Access: Requirement{effect, worktreeFileScope, 0},
		Declared: []Requirement{{effect, worktreeFileScope, 1}}}, EffectRequest{effect, worktreeFileScope, 1, 10}
}

func TestPackageScopeBindFixtures(t *testing.T) {
	const scope, payload = "package:packages/san", `{"op":"delete","path":"packages/san/ok.ail"}`
	st, ctx := openTestStore(t), boundedTestContext(t)
	want := EffectRequest{EffectWorkspaceDelete, scope, 1, 10}
	s := NewSession(st, "worker-delete", []Capability{{want.Effect, scope, 20, 2}}, Registry{
		want.Effect: HandlerFunc(func(_ context.Context, req EffectRequest, body []byte) ([]byte, error) {
			if req != want || string(body) != payload {
				t.Fatalf("bound Delete = %+v %s, want %+v %s", req, body, want, payload)
			}
			return []byte("deleted"), nil
		}),
	})
	m, req := packageDeleteSelector()
	bound, err := s.Bind(m)
	if err != nil {
		t.Fatal(err)
	}
	before := s.CapabilitySnapshot(want.Now)
	out, ref, err := bound.requestFileSelector(ctx, req, []byte(payload))
	after := s.CapabilitySnapshot(want.Now)
	spend, spendErr := st.EffectSpend(ctx, "worker-delete")
	if err != nil || string(out) != "deleted" || ref.IsZero() || before.Epoch != 0 || before.Grants()[0].Budget != 2 ||
		after.Epoch != 1 || after.Grants()[0].Budget != 1 || spendErr != nil || len(spend) != 1 || spend[store.EffectKey{Effect: want.Effect, Scope: scope}] != 1 {
		t.Fatalf("staged Delete = %q, %v, %v, ledger = %v (%v)", out, ref, err, spend, spendErr)
	}
}

func TestPackageScopeBindExactTriple(t *testing.T) {
	const now, packageScope = 10, "package:packages/a-b_0"
	write := EffectWorkspaceWrite
	selector := EffectRequest{Effect: write, Scope: worktreeFileScope, Cost: 1, Now: now}
	manifest := func(id, effect string) Manifest {
		return Manifest{TransitionID: id, Access: Requirement{effect, worktreeFileScope, 0},
			Declared: []Requirement{{effect, worktreeFileScope, 1}}}
	}
	pkg := Capability{write, packageScope, 20, 2}
	worktree := Capability{write, "worktree", 20, 2}
	expired := Capability{write, packageScope, now, 2}
	malformed := Capability{write, "package:packages/A", 20, 2}
	exhausted := Capability{write, packageScope, 20, 0}
	deleteGrant := Capability{EffectWorkspaceDelete, packageScope, 20, 2}
	bind := func(t *testing.T, m Manifest, grants ...Capability) *BoundInvoker {
		t.Helper()
		b, err := NewSession(nil, "", grants, nil).Bind(m)
		if err != nil {
			t.Fatal(err)
		}
		return b
	}
	for _, row := range []struct {
		name, id string
		grant    Capability
		other    []Capability
	}{
		{"write_package", "ailang-write", pkg, nil},
		{"edit_worktree", "ailang-edit", worktree, []Capability{expired}},
		{"delete_package", "ailang-delete", deleteGrant, nil},
	} {
		t.Run(row.name, func(t *testing.T) {
			m := manifest(row.id, row.grant.Effect)
			grants := append(row.other, row.grant)
			if got := Allows(NewCapabilitySnapshot(grants, now), m.Access); !got.Allowed || got.Remaining != 2 {
				t.Fatalf("selector admission = %+v, want allowed with budget 2", got)
			}
			req := EffectRequest{Effect: row.grant.Effect, Scope: worktreeFileScope, Cost: 1, Now: now}
			want := req
			want.Scope = row.grant.Scope
			if got, err := bind(t, m, grants...).resolveFileSelector(req); err != nil || got != want {
				t.Fatalf("resolved request = %+v, %v, want %+v", got, err, want)
			}
		})
	}

	for _, row := range []struct {
		name   string
		change func(*Manifest)
	}{
		{"unlisted_ID", func(m *Manifest) { m.TransitionID = "package-write" }},
		{"unpaired_selector", func(m *Manifest) { m.Access.Scope = "worktree" }},
		{"missing_selector_declaration", func(m *Manifest) { m.Declared[0].Scope = "worktree" }},
		{"empty_declaration", func(m *Manifest) { m.Declared = nil }},
		{"extra_declaration", func(m *Manifest) { m.Declared = append(m.Declared, Requirement{"extra", "worktree", 1}) }},
		{"wrong_effect_for_ID", func(m *Manifest) { *m = manifest("ailang-edit", EffectWorkspaceDelete) }},
		{"wrong_access_cost", func(m *Manifest) { m.Access.Cost = 1 }},
		{"wrong_declared_cost", func(m *Manifest) { m.Declared[0].Cost = 0 }},
	} {
		t.Run(row.name, func(t *testing.T) {
			m := manifest("ailang-write", write)
			row.change(&m)
			if _, err := NewSession(nil, "", nil, nil).Bind(m); err == nil {
				t.Fatalf("%s refused: Bind accepted %+v", row.name, m)
			}
		})
	}

	m := manifest("ailang-write", write)
	for _, row := range []struct {
		name                string
		grants              []Capability
		admission, noSelect string
	}{
		{"wrong_grant", []Capability{deleteGrant}, LabelDeniedEffectName, "no live grant"},
		{"expired_grant", []Capability{expired}, LabelDeniedExpired, "no live grant"},
		{"malformed_scope", []Capability{malformed}, LabelDeniedScope, "no live grant"},
		{"mixed_scopes", []Capability{pkg, worktree}, "allowed:2", "ambiguous"},
		{"two_packages", []Capability{pkg, {write, "package:other", 20, 2}}, "allowed:2", "ambiguous"},
		{"zero_budget", []Capability{exhausted}, "allowed:0", LabelDeniedBudget},
	} {
		t.Run(row.name, func(t *testing.T) {
			_, err := bind(t, m, row.grants...).resolveFileSelector(selector)
			got := Allows(NewCapabilitySnapshot(row.grants, now), m.Access)
			if err == nil || !strings.Contains(err.Error(), row.noSelect) || got.Label != row.admission {
				t.Fatalf("%s refused: resolution = %v, admission = %+v; want %q and %q",
					row.name, err, got, row.noSelect, row.admission)
			}
		})
	}

	t.Run("literal_worktree", func(t *testing.T) {
		if got := Allows(NewCapabilitySnapshot([]Capability{pkg}, now), Requirement{write, "worktree", 0}); got.Allowed || got.Label != LabelDeniedScope {
			t.Fatalf("literal worktree denies package grant: got %+v", got)
		}
	})
	t.Run("selector_access_shape", func(t *testing.T) {
		read := Capability{"Workspace.Read", "worktree", 20, 2}
		for _, req := range []Requirement{{write, worktreeFileScope, 1}, {read.Effect, worktreeFileScope, 0}} {
			if got := Allows(NewCapabilitySnapshot([]Capability{pkg, read}, now), req); got.Allowed {
				t.Fatalf("invalid selector admission %+v = %+v", req, got)
			}
		}
	})
	for _, row := range []struct {
		name string
		req  EffectRequest
	}{
		{"concrete_request", EffectRequest{write, packageScope, 1, now}},
		{"changed_effect", EffectRequest{EffectWorkspaceDelete, worktreeFileScope, 1, now}},
		{"changed_cost", EffectRequest{write, worktreeFileScope, 0, now}},
	} {
		t.Run(row.name, func(t *testing.T) {
			_, err := bind(t, m, pkg, deleteGrant).resolveFileSelector(row.req)
			var undeclared *UndeclaredEffectError
			if !errors.As(err, &undeclared) || *undeclared != (UndeclaredEffectError{row.req.Effect, row.req.Scope, row.req.Cost}) {
				t.Fatalf("%s undeclared: got %v for %+v", row.name, err, row.req)
			}
		})
	}

	t.Run("live_invocation", func(t *testing.T) {
		st, err := store.Open(filepath.Join(t.TempDir(), "world.db"))
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { _ = st.Close() })
		ctx := boundedTestContext(t)
		calls := 0
		// Exact grants for both reserved forms make dispatch observable if the guard is removed.
		s := NewSession(st, "selector-staging", []Capability{pkg, {write, worktreeFileScope, 20, 2}}, Registry{
			write: HandlerFunc(func(context.Context, EffectRequest, []byte) ([]byte, error) {
				calls++
				return []byte("dispatched"), nil
			}),
		})
		b, err := s.Bind(m)
		if err != nil {
			t.Fatal(err)
		}
		concrete := selector
		concrete.Scope = packageScope
		_, boundRef, boundErr := b.Request(ctx, selector, nil)
		_, selectorRef, selectorErr := s.Invoke(ctx, selector, nil)
		_, packageRef, packageErr := s.Invoke(ctx, concrete, nil)
		spend, spendErr := st.EffectSpend(ctx, "selector-staging")
		epoch := s.CapabilitySnapshot(now).Epoch
		wantSelector := fmt.Sprintf("broker: reserved scope %q is disabled for live invocation", worktreeFileScope)
		wantPackage := fmt.Sprintf("broker: reserved scope %q is disabled for live invocation", packageScope)
		if fmt.Sprint(boundErr) != wantSelector || fmt.Sprint(selectorErr) != wantSelector || fmt.Sprint(packageErr) != wantPackage ||
			!boundRef.IsZero() || !selectorRef.IsZero() || !packageRef.IsZero() || calls != 0 || epoch != 0 || len(spend) != 0 || spendErr != nil {
			t.Fatalf("staging refusal and zero intent, debit and handler: errors=%v/%v/%v refs=%v/%v/%v calls=%d epoch=%d spend=%v err=%v",
				boundErr, selectorErr, packageErr, boundRef, selectorRef, packageRef, calls, epoch, spend, spendErr)
		}
	})
}
