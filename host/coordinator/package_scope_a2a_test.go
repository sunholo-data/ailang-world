package coordinator

import (
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/sunholo-data/ailang-world/host/authority"
	"github.com/sunholo-data/ailang-world/host/broker"
	"github.com/sunholo-data/ailang-world/host/hashref"
	"github.com/sunholo-data/ailang-world/host/store"
)

func packageA2ACall(t *testing.T, r *rig, dir string, expires, budget int64) Call {
	t.Helper()
	// Inject the trusted binding that authentication would hand to projection.
	binding := authority.SessionBinding{EpisodeID: fxEp, Caps: fxGrants(10), ExpiresAt: now + 1000}
	if dir != "" {
		binding.Caps = append(binding.Caps, broker.Capability{
			Effect: broker.EffectWorkspaceWrite, Scope: "package:" + dir, ExpiresAt: expires, Budget: budget,
		})
	}
	if err := broker.ValidatePackageWorkerGrantSet(binding.Caps); err != nil {
		t.Fatal(err)
	}
	call := r.call("fx", "shared", binding.Caps)
	call.EpisodeID = binding.EpisodeID
	return call
}

func TestPackageA2ATaskScope(t *testing.T) {
	fixture := func(t *testing.T, h *probe) (*rig, *Coordinator) {
		r, _ := fxRig(t, false)
		return r, r.fxCoordinator(r.st, &phaseRunner{plan: readPlan(false)}, broker.Registry{fxRead: h})
	}
	dispatch := func(t *testing.T, c *Coordinator, call Call) Result {
		t.Helper()
		res, err := c.Dispatch(boundedTestContext(t), call)
		if err != nil {
			t.Fatal(err)
		}
		return res
	}
	assertRetry := func(t *testing.T, first, retry Result) {
		t.Helper()
		if !retry.Reconciled || retry.InvocationID != first.InvocationID ||
			retry.RecordRef != first.RecordRef || retry.WorldRef != first.WorldRef ||
			string(retry.OutputBytes) != string(first.OutputBytes) {
			t.Fatalf("retry %q (reconciled=%v) did not return the original record %s for %q",
				retry.InvocationID, retry.Reconciled, first.RecordRef, first.InvocationID)
		}
	}
	t.Run("three-distinct-receipts", func(t *testing.T) {
		h := &probe{}
		r, c := fixture(t, h)
		var calls []Call
		var results []Result
		ids := make(map[string]bool)
		records := make(map[hashref.HashRef]bool)
		for _, dir := range []string{"", "packages/a", "packages/b"} {
			call := packageA2ACall(t, r, dir, now+100, 1)
			res := dispatch(t, c, call)
			if res.Reconciled || ids[res.InvocationID] || records[res.RecordRef] {
				t.Fatalf("package %q reused a receipt or record on its initial call: %q, %s", dir, res.InvocationID, res.RecordRef)
			}
			ids[res.InvocationID], records[res.RecordRef] = true, true
			calls, results = append(calls, call), append(results, res)
		}
		for i, call := range calls {
			assertRetry(t, results[i], dispatch(t, c, call))
		}
		if got := h.n.Load(); got != 3 {
			t.Fatalf("read executions = %d, want 3", got)
		}
	})
	t.Run("lead-key", func(t *testing.T) {
		r, c := fixture(t, &probe{})
		call := packageA2ACall(t, r, "", 0, 0)
		want := InvocationID(call.Surface, call.EpisodeID, call.TaskID)
		if got := dispatch(t, c, call).InvocationID; got != want {
			t.Fatalf("lead receipt ID = %q, want %q", got, want)
		}
	})
	for _, row := range []struct {
		name            string
		expires, budget int64
	}{
		{"retry-idempotent", now + 100, 1},
		{"replacement", now + 200, 3},
		{"expired-scope", now - 1, 1},
	} {
		t.Run(row.name, func(t *testing.T) {
			h := &probe{}
			r, c := fixture(t, h)
			first := dispatch(t, c, packageA2ACall(t, r, "packages/a", now+100, 1))
			retry := dispatch(t, c, packageA2ACall(t, r, "packages/a", row.expires, row.budget))
			intents, err := r.st.EpisodeEffectReceipts(boundedTestContext(t), fxEp, 10)
			if err != nil || len(intents) != 1 || h.n.Load() != 1 {
				t.Errorf("effect intents = %d, read executions = %d, err = %v, want exactly one intent and execution",
					len(intents), h.n.Load(), err)
			}
			assertRetry(t, first, retry)
		})
	}
	t.Run("concrete-spend-seed", func(t *testing.T) {
		r, c := fixture(t, &probe{})
		ctx := boundedTestContext(t)
		lead := packageA2ACall(t, r, "", 0, 0)
		lead.Grants = append(lead.Grants, broker.Capability{Effect: fxWrite, Scope: fxScope, ExpiresAt: now + 100, Budget: 3})
		a := packageA2ACall(t, r, "packages/a", now+100, 1)
		b := packageA2ACall(t, r, "packages/b", now+100, 1)
		renewed := packageA2ACall(t, r, "packages/a", now+200, 3)
		for _, call := range []Call{lead, a} {
			scope := call.Grants[1].Scope
			_, _, err := r.st.AppendNextEffectIntent(ctx, fxEp, store.EffectIntent{
				EpisodeID: fxEp, Effect: fxWrite, Scope: scope, Cost: 1, LogicalTime: now,
				RequestRef: hashref.SumSHA256([]byte(scope)),
			})
			if err != nil {
				t.Fatal(err)
			}
		}
		first := dispatch(t, c, a)
		for _, row := range []struct {
			call Call
			want int64
		}{{lead, 2}, {a, 0}, {b, 1}, {renewed, 2}} {
			got, err := c.seedGrants(ctx, fxEp, row.call.Grants)
			if err != nil {
				t.Fatal(err)
			}
			if got[1].Budget != row.want {
				t.Fatalf("concrete %s mutation budget (grant %d) = %d, want %d", got[1].Scope, row.call.Grants[1].Budget, got[1].Budget, row.want)
			}
			if got[0].Budget != 9 {
				t.Fatalf("shared worktree read budget for %s = %d, want 9", got[1].Scope, got[0].Budget)
			}
		}
		assertRetry(t, first, dispatch(t, c, renewed))
		rows, err := r.st.EpisodeEffectReceipts(ctx, fxEp, 10)
		if err != nil || len(rows) != 3 {
			t.Fatalf("retry must retain two seeded writes and one dispatched read, got %d intents, err=%v", len(rows), err)
		}
	})
	t.Run("in-flight", func(t *testing.T) {
		entered, release := make(chan struct{}), make(chan struct{})
		h := &probe{delay: func(ctx context.Context) error {
			close(entered)
			select {
			case <-release:
				return nil
			case <-ctx.Done():
				return ctx.Err()
			}
		}}
		r, c := fixture(t, h)
		a := packageA2ACall(t, r, "packages/a", now+100, 1)
		b := packageA2ACall(t, r, "packages/b", now+100, 1)
		ctx := boundedTestContext(t)
		done := make(chan error, 1)
		go func() { _, err := c.Dispatch(ctx, a); done <- err }()
		defer func() {
			close(release)
			if err := <-done; err != nil {
				t.Errorf("held call failed: %v", err)
			}
		}()
		select {
		case <-entered:
		case <-ctx.Done():
			t.Fatal("first call never reached the read handler")
		}
		var inFlight *InFlightError
		if _, err := c.Dispatch(ctx, a); !errors.As(err, &inFlight) || inFlight.InvocationID != "a2a:ep1:package:packages/a:shared" {
			t.Errorf("same-root retry = %v, want scoped InFlightError", err)
		}
		// With the episode lock held, a canceled sibling call can only pass
		// the flight check and reach the lock's cancellation branch.
		siblingCtx, cancel := context.WithCancel(ctx)
		cancel()
		if _, err := c.Dispatch(siblingCtx, b); !errors.Is(err, context.Canceled) ||
			!strings.HasPrefix(err.Error(), "coordinator: episode "+fxEp+" lock: ") {
			t.Errorf("other root = %v, want admission to the held episode lock", err)
		}
	})
}

// TestPackageA2AInvocationScope pins the two guards in Call.InvocationScope that
// the M5 rows do not reach: only an A2A call is scope-keyed (MCP keeps the
// host-generated legacy ID), and a reserved scope that fails the shared codec
// never becomes a key.
func TestPackageA2AInvocationScope(t *testing.T) {
	read := broker.Capability{Effect: "Workspace.Read", Scope: "worktree"}
	write := broker.Capability{Effect: "Workspace.Write", Scope: "package:packages/a"}
	for _, row := range []struct {
		name    string
		surface Surface
		grants  []broker.Capability
		want    string
	}{
		{"a2a-package", SurfaceA2A, []broker.Capability{read, write}, "package:packages/a"},
		{"a2a-legacy", SurfaceA2A, []broker.Capability{read}, ""},
		{"mcp-keeps-legacy", SurfaceMCP, []broker.Capability{read, write}, ""},
		{"a2a-wrong-effect", SurfaceA2A, []broker.Capability{read, {Effect: "Workspace.Read", Scope: "package:packages/a"}}, ""},
		{"a2a-misspelled-namespace", SurfaceA2A, []broker.Capability{read, {Effect: "Workspace.Write", Scope: "Package:packages/a"}}, ""},
	} {
		t.Run(row.name, func(t *testing.T) {
			call := Call{Surface: row.surface, EpisodeID: fxEp, TaskID: "shared", Grants: row.grants}
			if got := call.InvocationScope(); got != row.want {
				t.Fatalf("InvocationScope() = %q; want %q", got, row.want)
			}
			id := ScopedInvocationID(call.Surface, call.EpisodeID, call.TaskID, call.InvocationScope())
			legacy := InvocationID(call.Surface, call.EpisodeID, call.TaskID)
			if (row.want == "") != (id == legacy) {
				t.Fatalf("id %q vs legacy %q; want legacy iff no scope", id, legacy)
			}
		})
	}
}
