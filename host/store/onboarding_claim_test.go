package store

import (
	"context"
	"crypto/sha256"
	"database/sql"
	"errors"
	"reflect"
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
		t.Fatalf("selection of %q: %v", ready, err)
	}
	if err := r.selected(r.a.Kind); !errors.Is(err, sql.ErrNoRows) {
		t.Fatalf("selected %q: %v, want sql.ErrNoRows", r.a.Kind, err)
	}
	return r.h.Available(r.a.Service.Build, r.a.Kind, runnerNow)
}

// beat publishes a fresh heartbeat for the action's kind and build seen at `at` and returns its owner.
func (k confirmCase) beat(t *testing.T, at int64) OperatorOwner {
	t.Helper()
	a, err := approval.DecodeOnboardingAction(k.row.Envelope.V)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := k.w.PutOperatorHeartbeat(k.ctx, OperatorHeartbeat{Owner: OperatorOwner{Nonce: "runner"}, Protocol: OperatorRunnerProtocol,
		Build: a.Service.Build, Readiness: a.Kind, SeenAt: at}); err != nil {
		t.Fatal(err)
	}
	h, err := k.w.OperatorHeartbeat(k.ctx)
	if err != nil {
		t.Fatal(err)
	}
	return h.Owner
}

// durable is the confirm dump plus the heartbeat row: the state a refused claim must leave alone.
func (k confirmCase) durable(t *testing.T) [][]string {
	t.Helper()
	return append(k.dump(t), migration14Dump(t, "claim", k.w.db, "SELECT * FROM operator_runner_state"))
}

// claim calls the public path under the cas and requires `want` (nil: success), refusing with no durable change.
func (k confirmCase) claim(t *testing.T, want error, cas OperatorCAS, o OperatorOwner, now int64) {
	t.Helper()
	before := k.durable(t)
	err := k.c.ClaimOnboarding(k.ctx, cas, o, now)
	if want == nil && err != nil || want != nil && !errors.Is(err, want) {
		t.Fatalf("claim at %d: %v, want %v", now, err, want)
	}
	if after := k.durable(t); want != nil && !reflect.DeepEqual(before, after) {
		t.Fatalf("refused claim changed durable state: %v, want %v", after, before)
	}
}

// reseal drops the review freeze of this fixture's store only (it forbids editing the frozen
// envelope) and stores `envelope` under the digest column `digest`.
func (k confirmCase) reseal(t *testing.T, envelope []byte, digest [32]byte) {
	t.Helper()
	k.exec(t, `DROP TRIGGER IF EXISTS onboarding_immutable_review`)
	if _, err := k.w.db.ExecContext(k.ctx, `UPDATE onboarding_actions SET envelope = ?, digest = ? WHERE id = ?`, envelope, digest[:], k.row.ID); err != nil {
		t.Fatal(err)
	}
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
			runnerRun(t, pp, pp, 0, "UPDATE operator_runner_state SET generation = 2", nil, false)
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
	t.Run("claim", func(t *testing.T) {
		for _, kind := range []string{pp, pc} {
			t.Run(kind, func(t *testing.T) {
				k := newConfirmCase(t, kind)
				was := k.confirm(t)
				o := k.beat(t, 1599)
				k.claim(t, nil, k.cas(), o, 1599)
				k.reopen(t)
				got, _, _ := k.stored(t, 1599)
				if got.State != "claimed" || got.Owner.String != o.Nonce || got.OwnerGeneration.Int64 != o.Generation || got.Generation != 3 || got.ConfirmedAt.Int64 != 1010 ||
					!reflect.DeepEqual(got.Assertion, was.Assertion) || !reflect.DeepEqual(got.ApprovedBy, was.ApprovedBy) {
					t.Fatalf("claimed = %+v, want claimed by %+v at generation 3 with the proof of %+v", got, o, was)
				}
				k.claim(t, ErrOperatorConflict, OperatorCAS{ID: got.ID, Digest: k.cas().Digest, Generation: 3}, o, 1599)
			})
		}
		t.Run("cancelled", func(t *testing.T) {
			k := newConfirmCase(t, pp)
			k.confirm(t)
			k.claim(t, ErrOperatorRunner, k.cas(), OperatorOwner{Nonce: "runner", Generation: 1}, 1011)
			k.exec(t, `UPDATE onboarding_actions SET state = 'cancelled', terminal_at = 1011 WHERE id = '`+k.row.ID+`'`)
			k.claim(t, ErrOperatorConflict, k.cas(), OperatorOwner{Nonce: "runner", Generation: 1}, 1011)
		})
		t.Run("requested", func(t *testing.T) {
			k := newConfirmCase(t, pp)
			k.claim(t, ErrOperatorConflict, k.cas(), OperatorOwner{Nonce: "runner", Generation: 1}, 1011)
			k.confirm(t)
			k.claim(t, ErrOperatorRunner, k.cas(), OperatorOwner{Nonce: "runner", Generation: 1}, 1011)
		})
		t.Run("decode", func(t *testing.T) {
			for _, good := range []bool{true, false} {
				k := newConfirmCase(t, pp)
				k.confirm(t)
				o := k.beat(t, 1011)
				a, err := approval.DecodeOnboardingAction(k.row.Envelope.V)
				if err != nil {
					t.Fatal(err)
				}
				a.Review += "!"
				changed, err := approval.CanonicalOnboardingAction(a)
				if err != nil {
					t.Fatal(err)
				}
				if good {
					k.reseal(t, changed, sha256.Sum256(changed))
					k.claim(t, nil, OperatorCAS{ID: k.row.ID, Digest: sha256.Sum256(changed), Generation: 2}, o, 1011)
					continue
				}
				k.reseal(t, []byte("{}"), [32]byte(k.row.Digest.V))
				k.claim(t, approval.ErrOnboardingDecode, k.cas(), o, 1011)
			}
		})
		t.Run("hash", func(t *testing.T) {
			k := newConfirmCase(t, pp)
			k.confirm(t)
			o := k.beat(t, 1011)
			a, err := approval.DecodeOnboardingAction(k.row.Envelope.V)
			if err != nil {
				t.Fatal(err)
			}
			a.Review += "!"
			changed, err := approval.CanonicalOnboardingAction(a)
			if err != nil {
				t.Fatal(err)
			}
			k.reseal(t, changed, [32]byte(k.row.Digest.V))
			k.claim(t, ErrOperatorConflict, k.cas(), o, 1011)
			k.reseal(t, changed, sha256.Sum256(changed))
			k.claim(t, nil, OperatorCAS{ID: k.row.ID, Digest: sha256.Sum256(changed), Generation: 2}, o, 1011)
		})
		t.Run("offline", func(t *testing.T) {
			k := newConfirmCase(t, pp)
			k.confirm(t)
			k.claim(t, ErrOperatorRunner, k.cas(), OperatorOwner{Nonce: "runner", Generation: 1}, 1011)
			k.claim(t, nil, k.cas(), k.beat(t, 1011), 1011)
		})
		t.Run("ignore", func(t *testing.T) {
			k := newConfirmCase(t, pp)
			k.confirm(t)
			o := k.beat(t, 1011)
			k.exec(t, `CREATE TRIGGER test_s2c6_ignore BEFORE UPDATE OF state ON onboarding_actions BEGIN SELECT RAISE(IGNORE); END`)
			k.claim(t, ErrOperatorConflict, k.cas(), o, 1011)
			k.exec(t, `DROP TRIGGER test_s2c6_ignore`)
			k.claim(t, nil, k.cas(), o, 1011)
		})
	})
}
