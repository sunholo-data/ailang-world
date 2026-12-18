package store

import (
	"context"
	"database/sql"
	"errors"
	"testing"

	"github.com/sunholo-data/ailang-world/host/approval"
)

const runnerNow = 1010

type runnerRig struct {
	ctx context.Context
	tx  *sql.Tx
	a   approval.OnboardingAction
	h   OperatorHeartbeat
}

// runnerRun publishes readiness `ready` seen `age` seconds ago, applies the tx-local `edit`, calls
// onboardingRunner for an action of `kind` and checks accept or ErrOperatorRunner. The call must write
// nothing: total_changes() on the same connection is equal before and after.
func runnerRun(t *testing.T, kind, ready string, age int64, edit string, mod func(*OperatorOwner), accept bool) *runnerRig {
	t.Helper()
	c, ctx := openTestCredentials(t), testCtx(t)
	a, err := approval.DecodeOnboardingAction(onboardingDraftFixture(t, c, kind, 1).envelope)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := c.PutOperatorHeartbeat(ctx, OperatorHeartbeat{Owner: OperatorOwner{Nonce: "runner"}, Protocol: OperatorRunnerProtocol,
		Build: a.Service.Build, Readiness: ready, SeenAt: runnerNow - age}); err != nil {
		t.Fatal(err)
	}
	h, err := c.OperatorHeartbeat(ctx)
	if err != nil {
		t.Fatal(err)
	}
	tx, err := c.db.BeginTx(ctx, nil)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = tx.Rollback() })
	if edit != "" {
		if _, err := tx.ExecContext(ctx, edit); err != nil {
			t.Fatal(err)
		}
	}
	owner := h.Owner
	if mod != nil {
		mod(&owner)
	}
	changes := func() (n int64) {
		if err := tx.QueryRowContext(ctx, "SELECT total_changes()").Scan(&n); err != nil {
			t.Fatal(err)
		}
		return n
	}
	before := changes()
	err = onboardingRunner(ctx, tx, owner, a, runnerNow)
	if after := changes(); after != before {
		t.Fatalf("onboardingRunner wrote: total_changes %d -> %d", before, after)
	}
	if accept && err != nil || !accept && !errors.Is(err, ErrOperatorRunner) {
		t.Fatalf("%s %q age %d edit %q accept=%t: %v", kind, ready, age, edit, accept, err)
	}
	return &runnerRig{ctx, tx, a, h}
}

// selected drives the SELECT constant directly, so a changed selection is not masked by Available.
func (r *runnerRig) selected(kind string) error {
	dest := make([]any, 6)
	for i := range dest {
		dest[i] = new(any)
	}
	return r.tx.QueryRowContext(r.ctx, onboardingRunnerSelect, kind).Scan(dest...)
}

// bySelection requires the row to exist for `ready` and not for the action's kind, and returns Available.
func (r *runnerRig) bySelection(t *testing.T, ready string) bool {
	t.Helper()
	if err := r.selected(ready); err != nil {
		t.Fatalf("fixture row for %q: %v", ready, err)
	}
	if err := r.selected(r.a.Kind); !errors.Is(err, sql.ErrNoRows) {
		t.Fatalf("selected %q: %v, want sql.ErrNoRows", r.a.Kind, err)
	}
	return r.h.Available(r.a.Service.Build, r.a.Kind, runnerNow)
}

func TestOnboardingClaim(t *testing.T) {
	pp, pc := approval.OnboardingProfilePropose, approval.OnboardingPresetCreate
	t.Run("runner", func(t *testing.T) {
		t.Run("absent", func(t *testing.T) {
			runnerRun(t, pp, pp, 0, "", nil, true)
			runnerRun(t, pp, pp, 0, "DELETE FROM operator_runner_state", nil, false)
		})
		t.Run("fault", func(t *testing.T) {
			r := runnerRun(t, pp, pp, 0, "", nil, true)
			if err := r.tx.Rollback(); err != nil {
				t.Fatal(err)
			}
			err := onboardingRunner(r.ctx, r.tx, r.h.Owner, r.a, runnerNow)
			if !errors.Is(err, sql.ErrTxDone) || errors.Is(err, ErrOperatorRunner) {
				t.Fatalf("closed tx: %v, want sql.ErrTxDone alone", err)
			}
		})
		t.Run("paused", func(t *testing.T) {
			if runnerRun(t, pp, "none", 0, "", nil, false).bySelection(t, "none") {
				t.Fatal("paused heartbeat is available")
			}
			runnerRun(t, pp, pp, 0, "", nil, true)
		})
		t.Run("kind", func(t *testing.T) {
			for _, kinds := range [][2]string{{pp, pc}, {pc, pp}} {
				if runnerRun(t, kinds[0], kinds[1], 0, "", nil, false).bySelection(t, kinds[1]) {
					t.Fatalf("%s heartbeat is available to a %s action", kinds[1], kinds[0])
				}
				runnerRun(t, kinds[0], kinds[0], 0, "", nil, true)
			}
		})
		t.Run("wildcard", func(t *testing.T) {
			if !runnerRun(t, pp, "both", 0, "", nil, false).bySelection(t, "both") {
				t.Fatal("Available must accept both, so the refusal comes from the selection")
			}
			runnerRun(t, pp, pp, 0, "", nil, true)
		})
		t.Run("owner", func(t *testing.T) {
			runnerRun(t, pp, pp, 0, "", func(o *OperatorOwner) {}, true)
			runnerRun(t, pp, pp, 0, "", func(o *OperatorOwner) { o.Nonce = "other" }, false)
		})
		t.Run("generation", func(t *testing.T) {
			runnerRun(t, pp, pp, 0, "", func(o *OperatorOwner) {}, true)
			runnerRun(t, pp, pp, 0, "", func(o *OperatorOwner) { o.Generation++ }, false)
		})
		t.Run("stale", func(t *testing.T) {
			runnerRun(t, pp, pp, 9, "", nil, true)
			runnerRun(t, pp, pp, 10, "", nil, false)
		})
		t.Run("skew", func(t *testing.T) {
			runnerRun(t, pp, pp, 0, "", nil, true)
			runnerRun(t, pp, pp, -1, "", nil, false)
		})
		t.Run("protocol", func(t *testing.T) {
			runnerRun(t, pp, pp, 0, "", nil, true)
			runnerRun(t, pp, pp, 0, "UPDATE operator_runner_state SET protocol = 2", nil, false)
		})
		t.Run("build", func(t *testing.T) {
			runnerRun(t, pp, pp, 0, "", nil, true)
			runnerRun(t, pp, pp, 0, "UPDATE operator_runner_state SET build = 'other'", nil, false)
		})
		t.Run("empty", func(t *testing.T) {
			runnerRun(t, pp, pp, 0, "", nil, true)
			runnerRun(t, pp, pp, 0, "UPDATE operator_runner_state SET owner = ''", func(o *OperatorOwner) { o.Nonce = "" }, false)
		})
		t.Run("zero", func(t *testing.T) {
			runnerRun(t, pp, pp, 0, "", nil, true)
			runnerRun(t, pp, pp, 0, "UPDATE operator_runner_state SET generation = 0", func(o *OperatorOwner) { o.Generation = 0 }, false)
		})
		t.Run("fresh", func(t *testing.T) {
			for _, kind := range []string{pp, pc} {
				runnerRun(t, kind, kind, 9, "", nil, true)
				runnerRun(t, kind, kind, 10, "", nil, false)
			}
		})
		t.Run("now", func(t *testing.T) {
			for _, kind := range []string{pp, pc} {
				runnerRun(t, kind, kind, 0, "", nil, true)
				runnerRun(t, kind, kind, -1, "", nil, false)
			}
		})
	})
}
