package store

import (
	"bytes"
	"context"
	"crypto/sha256"
	"database/sql"
	"errors"
	"fmt"
	"reflect"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/sunholo-data/ailang-world/host/approval"
	"modernc.org/sqlite"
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

// direct drives claimOnboardingCAS on a rolled-back tx: a hit changes one row; a miss changes none, leaves the row
// identical and is the typed conflict, never a SQLite code.
func (k confirmCase) direct(t *testing.T, cas OperatorCAS, o OperatorOwner, now int64, hit bool) {
	t.Helper()
	tx, err := k.w.db.BeginTx(k.ctx, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer tx.Rollback()
	snap := func() (row OnboardingActionRow, n int64) {
		if err := tx.QueryRowContext(k.ctx, "SELECT total_changes()").Scan(&n); err != nil {
			t.Fatal(err)
		}
		row, err := scanOnboardingAction(tx.QueryRowContext(k.ctx, `SELECT `+onboardingColumns+` FROM onboarding_actions WHERE id = ?`, k.row.ID))
		if err != nil {
			t.Fatal(err)
		}
		return row, n
	}
	stored, before := snap()
	err = claimOnboardingCAS(k.ctx, tx, cas, o, now)
	after, total := snap()
	delta := total - before
	if hit {
		if err != nil || delta != 1 {
			t.Fatalf("direct hit at %d: %d rows, %v", now, delta, err)
		}
		return
	}
	var se *sqlite.Error
	if errors.As(err, &se) && !errors.Is(err, ErrOperatorConflict) {
		t.Fatalf("direct miss at %d: SQLite code %d (%v) is not the typed conflict", now, se.Code(), err)
	}
	if delta != 0 || !errors.Is(err, ErrOperatorConflict) || !reflect.DeepEqual(after, stored) {
		t.Fatalf("direct miss at %d: %d rows, %v, row %+v, want 0 rows, ErrOperatorConflict and %+v", now, delta, err, after, stored)
	}
}

// directCancel drives cancelOnboardingCAS on a rolled-back tx: a hit changes one row; a miss changes none, leaves the
// row identical and is the typed conflict, never a SQLite code.
func (k confirmCase) directCancel(t *testing.T, id string, generation, now int64, hit bool) {
	t.Helper()
	tx, err := k.w.db.BeginTx(k.ctx, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer tx.Rollback()
	snap := func() (row OnboardingActionRow, n int64) {
		if err := tx.QueryRowContext(k.ctx, "SELECT total_changes()").Scan(&n); err != nil {
			t.Fatal(err)
		}
		row, err := scanOnboardingAction(tx.QueryRowContext(k.ctx, `SELECT `+onboardingColumns+` FROM onboarding_actions WHERE id = ?`, k.row.ID))
		if err != nil {
			t.Fatal(err)
		}
		return row, n
	}
	stored, before := snap()
	err = cancelOnboardingCAS(k.ctx, tx, id, generation, now)
	after, total := snap()
	delta := total - before
	if hit {
		if err != nil || delta != 1 {
			t.Fatalf("direct cancel hit at %d: %d rows, %v", now, delta, err)
		}
		return
	}
	var se *sqlite.Error
	if errors.As(err, &se) && !errors.Is(err, ErrOperatorConflict) {
		t.Fatalf("direct cancel miss at %d: SQLite code %d (%v) is not the typed conflict", now, se.Code(), err)
	}
	if delta != 0 || !errors.Is(err, ErrOperatorConflict) || !reflect.DeepEqual(after, stored) {
		t.Fatalf("direct cancel miss at %d: %d rows, %v, row %+v, want 0 rows, ErrOperatorConflict and %+v", now, delta, err, after, stored)
	}
}

func (k confirmCase) state(t *testing.T) (s string, terminal sql.NullInt64) {
	t.Helper()
	if err := k.w.db.QueryRowContext(k.ctx, `SELECT state, terminal_at FROM onboarding_actions WHERE id = ?`, k.row.ID).Scan(&s, &terminal); err != nil {
		t.Fatal(err)
	}
	return s, terminal
}

func (k confirmCase) expire(t *testing.T) {
	t.Helper()
	tx, err := k.w.db.BeginTx(k.ctx, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer tx.Rollback()
	if n, err := sweepOnboardingActions(k.ctx, tx, 1600); n != 1 || err != nil {
		t.Fatalf("sweep at 1600: %d, %v", n, err)
	}
	if err := tx.Commit(); err != nil {
		t.Fatal(err)
	}
	if s, term := k.state(t); s != "expired" || term.Int64 != 1600 {
		t.Fatalf("swept state = %q at %v, want expired at 1600", s, term)
	}
}

// cancel calls the public path and requires `want` (nil: success); a refusal leaves durable state alone and is never a bare SQLite code.
func (k confirmCase) cancel(t *testing.T, want error, id string, generation, now int64) {
	t.Helper()
	before := k.durable(t)
	err := k.c.CancelOnboarding(k.ctx, id, generation, now)
	var se *sqlite.Error
	if errors.As(err, &se) && !errors.Is(err, want) {
		t.Fatalf("cancel at %d: SQLite code %d (%v) is not the typed %v", now, se.Code(), err, want)
	}
	if want == nil && err != nil || want != nil && !errors.Is(err, want) {
		t.Fatalf("cancel at %d: %v, want %v", now, err, want)
	}
	if after := k.durable(t); want != nil && !reflect.DeepEqual(before, after) {
		t.Fatalf("refused cancel changed durable state: %v, want %v", after, before)
	}
}

// action reads the whole stored row of `id` from the writer's connection.
func (k confirmCase) action(t *testing.T, id string) OnboardingActionRow {
	t.Helper()
	row, err := scanOnboardingAction(k.w.db.QueryRowContext(k.ctx, `SELECT `+onboardingColumns+` FROM onboarding_actions WHERE id = ?`, id))
	if err != nil {
		t.Fatal(err)
	}
	return row
}

// reconnectSlot is one competitor's own result, read only after raceTwo joins.
type reconnectSlot struct {
	row OnboardingActionRow
	err error
}

// both runs call(i, ctx) twice through raceTwo, each competitor with its own deadline and its own slot.
func both(t *testing.T, mode string, call func(i int, ctx context.Context) (OnboardingActionRow, error)) (out [2]reconnectSlot) {
	t.Helper()
	ctx := [2]context.Context{testCtx(t), testCtx(t)}
	raceTwo(mode, func() { out[0].row, out[0].err = call(0, ctx[0]) }, func() { out[1].row, out[1].err = call(1, ctx[1]) })
	return out
}

// tally installs AFTER UPDATE triggers in this fixture's disposable store only: mark-mac counter updates, transitions to
// confirmed and to claimed each append one s2c9 row to package_reservations (a reopened store admits no extra table).
func (k confirmCase) tally(t *testing.T) {
	t.Helper()
	log := func(what string) string {
		return `BEGIN INSERT INTO package_reservations VALUES ('s2c9', '` + what + `:' || (SELECT count(*) FROM package_reservations), '', '', '', ''); END`
	}
	k.exec(t, `CREATE TRIGGER test_s2c9_key AFTER UPDATE OF sign_count ON webauthn_credentials WHEN NEW.name = 'mark-mac' `+log("key"),
		`CREATE TRIGGER test_s2c9_confirmed AFTER UPDATE OF state ON onboarding_actions WHEN NEW.state = 'confirmed' AND OLD.state <> 'confirmed' `+log("confirmed"),
		`CREATE TRIGGER test_s2c9_claimed AFTER UPDATE OF state ON onboarding_actions WHEN NEW.state = 'claimed' AND OLD.state <> 'claimed' `+log("claimed"))
}

// events reads the trigger counts (mark-mac key uses, confirmations, claims) and the action and effect row counts.
func (k confirmCase) events(t *testing.T) (n [5]int) {
	t.Helper()
	log := `SELECT count(*) FROM package_reservations WHERE episode_id = 's2c9' AND scope LIKE '`
	for i, q := range []string{log + `key:%'`, log + `confirmed:%'`, log + `claimed:%'`, `SELECT count(*) FROM onboarding_actions`, `SELECT count(*) FROM onboarding_effects`} {
		if err := k.w.db.QueryRowContext(k.ctx, q).Scan(&n[i]); err != nil {
			t.Fatal(err)
		}
	}
	return n
}

// reconnect runs O04's dropped and doubled replies for both kinds, with the pairs run in order or raced by `mode`.
func reconnect(t *testing.T, mode string) {
	for _, kind := range []string{approval.OnboardingProfilePropose, approval.OnboardingPresetCreate} {
		k := newConfirmCase(t, kind)
		k.tally(t)
		want := func(step string, n [5]int) {
			t.Helper()
			if got := k.events(t); got != n {
				t.Fatalf("%s %s: key uses, confirmations, claims, actions, effects = %v, want %v", kind, step, got, n)
			}
		}
		f := onboardingDraftFixture(t, k.w, kind, 1)
		retry := func(i int, ctx context.Context) (OnboardingActionRow, error) {
			r := f.request
			r.ID = "oa-" + strings.Repeat(string(rune('a'+i)), 32)
			return k.w.RequestOnboardingDraft(ctx, r, 1002)
		}
		for _, s := range both(t, mode, retry) {
			if s.err != nil || s.row.ID != k.row.ID {
				t.Fatalf("%s request: %v, id %q, want the original %q", kind, s.err, s.row.ID, k.row.ID)
			}
		}
		k.reopen(t)
		if again, err := retry(2, k.ctx); err != nil || again.ID != k.row.ID {
			t.Fatalf("%s lost request reply: %v, id %q, want the original %q", kind, err, again.ID, k.row.ID)
		}
		cas := k.cas()
		confirms := both(t, mode, func(_ int, ctx context.Context) (OnboardingActionRow, error) {
			return k.w.ConfirmOnboarding(ctx, cas, k.raw, 1010)
		})
		done := confirms[0].row
		if confirms[0].err != nil || confirms[1].err != nil || done.State != "confirmed" || !reflect.DeepEqual(confirms[0].row, confirms[1].row) {
			t.Fatalf("%s double confirm: %+v, want one confirmed row twice", kind, confirms)
		}
		want("double confirm", [5]int{1, 1, 0, 1, 0})
		k.reopen(t)
		if again, err := k.c.ConfirmOnboarding(k.ctx, cas, k.raw, 1010); err != nil || !reflect.DeepEqual(again, done) {
			t.Fatalf("%s lost confirmation reply: %+v, %v, want %+v", kind, again, err, done)
		}
		want("lost confirmation reply", [5]int{1, 1, 0, 1, 0})
		claim, o := OperatorCAS{ID: done.ID, Digest: [32]byte(done.Digest.V), Generation: done.Generation}, k.beat(t, 1011)
		wins := 0
		for _, s := range both(t, mode, func(_ int, ctx context.Context) (OnboardingActionRow, error) {
			return OnboardingActionRow{}, k.w.ClaimOnboarding(ctx, claim, o, 1011)
		}) {
			if s.err == nil {
				wins++
			} else if !errors.Is(s.err, ErrOperatorConflict) {
				t.Fatalf("%s claim loser: %v, want ErrOperatorConflict", kind, s.err)
			}
		}
		if wins != 1 {
			t.Fatalf("%s claims: %d winners, want exactly 1", kind, wins)
		}
		k.reopen(t)
		if err := k.c.ClaimOnboarding(k.ctx, claim, o, 1011); !errors.Is(err, ErrOperatorConflict) {
			t.Fatalf("%s lost claim reply: %v, want ErrOperatorConflict", kind, err)
		}
		if got, used, _ := k.stored(t, 1011); got.State != "claimed" || got.Owner.String != o.Nonce || got.Generation != 3 || used.Int64 != 1010 {
			t.Fatalf("%s retried claim left %+v, last use %v, want claimed by %+v at generation 3, last use 1010", kind, got, used, o)
		}
		want("claims", [5]int{1, 1, 1, 1, 0})
		if again, err := k.c.ConfirmOnboarding(k.ctx, cas, k.raw, 1012); err != nil || again.State != "claimed" {
			t.Fatalf("%s reconfirm after claim: %+v, %v, want the claimed row", kind, again, err)
		}
		want("reconfirm after claim", [5]int{1, 1, 1, 1, 0})
		if _, used, _ := k.stored(t, 1012); used.Int64 != 1010 {
			t.Fatalf("%s reconfirm after claim moved last use to %v, want 1010", kind, used)
		}
	}
}

// readyClaim is a confirmed fixture with the tally installed, the CAS taken from the confirmed row and a heartbeat at 1011.
func readyClaim(t *testing.T, kind string) (k confirmCase, cas OperatorCAS, o OperatorOwner) {
	t.Helper()
	k = newConfirmCase(t, kind)
	k.tally(t)
	row := k.confirm(t)
	return k, OperatorCAS{ID: row.ID, Digest: [32]byte(row.Digest.V), Generation: row.Generation}, k.beat(t, 1011)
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
	t.Run("combined", func(t *testing.T) {
		cases, accepted := 0, 0
		for _, kind := range []string{pp, pc} {
			for _, ready := range []string{kind, "none"} {
				for _, age := range []int64{-1, 0, 9, 10} {
					for _, compat := range []struct {
						name string
						edit []string
					}{
						{"normal", nil},
						{"protocol2", []string{"UPDATE operator_runner_state SET protocol = 2"}},
						{"wrongBuild", []string{"UPDATE operator_runner_state SET build = 'other'"}},
						{"bothWrong", []string{"UPDATE operator_runner_state SET protocol = 2, build = 'other'"}},
					} {
						for _, present := range []bool{true, false} {
							name := fmt.Sprintf("%s/ready=%s/age=%d/%s/present=%t", kind, ready, age, compat.name, present)
							t.Run(name, func(t *testing.T) {
								cases++
								k := newConfirmCase(t, kind)
								k.confirm(t)
								o := k.beat(t, 1011)
								k.exec(t, fmt.Sprintf("UPDATE operator_runner_state SET readiness = '%s', seen_at = %d", ready, 1011-age))
								k.exec(t, compat.edit...)
								if !present {
									k.exec(t, "DELETE FROM operator_runner_state")
								}
								want := ErrOperatorRunner
								if present && ready == kind && compat.name == "normal" && (age == 0 || age == 9) {
									want = nil
								}
								k.claim(t, want, k.cas(), o, 1011)
								if want == nil {
									got, _, _ := k.stored(t, 1011)
									if got.State != "claimed" || got.Owner.String != o.Nonce || got.OwnerGeneration.Int64 != o.Generation || got.Generation != 3 {
										t.Fatalf("claim did not persist owner and state: %+v", got)
									}
									accepted++
								}
							})
						}
					}
				}
			}
		}
		if cases != 128 || accepted != 4 {
			t.Fatalf("combined cases=%d accepted=%d, want 128 and 4", cases, accepted)
		}
	})
	t.Run("catalogue", func(t *testing.T) {
		cases, accepted := 0, 0
		for _, kind := range []string{pp, pc} {
			for _, capMode := range []string{"absent", "malformed", "wrongKind", "wrongPolicy", "valid"} {
				refusedK := newConfirmCase(t, kind)
				refusedK.confirm(t)
				t.Cleanup(func() { _ = refusedK.w.Close(); _ = refusedK.c.Close() })
				for _, ready := range []string{"start", "both", "finish", "none"} {
					for _, age := range []int64{-1, 0, 9, 10} {
						for _, compat := range []struct {
							name string
							edit []string
						}{{"normal", nil}, {"protocol2", []string{"UPDATE operator_runner_state SET protocol = 2"}}, {"wrongBuild", []string{"UPDATE operator_runner_state SET build = 'other'"}}} {
							okCase := kind == pp && (ready == "start" || ready == "both") && (age == 0 || age == 9) && compat.name == "normal" && capMode == "valid"
							k := refusedK
							if okCase {
								k = newConfirmCase(t, kind)
								k.confirm(t)
							}
							a, err := approval.DecodeOnboardingAction(k.row.Envelope.V)
							if err != nil {
								t.Fatal(err)
							}
							cats := map[string]string{
								"absent": `{}`, "malformed": `{"_onboarding":"bad"}`,
								"wrongKind":   `{"_onboarding":{"kind":"both","policy":"` + a.Policy + `"}}`,
								"wrongPolicy": `{"_onboarding":{"kind":"profile-propose","policy":"sha256:` + strings.Repeat("0", 64) + `"}}`,
								"valid":       `{"_onboarding":{"kind":"profile-propose","policy":"` + a.Policy + `"}}`,
							}
							k.exec(t, "DELETE FROM operator_runner_state")
							if _, err := k.w.PutOperatorHeartbeat(k.ctx, OperatorHeartbeat{Owner: OperatorOwner{Nonce: "runner"}, Protocol: OperatorRunnerProtocol, Build: a.Service.Build, Readiness: ready, SeenAt: 1011 - age, Catalogue: []byte(cats[capMode])}); err != nil {
								t.Fatal(err)
							}
							h, _ := k.w.OperatorHeartbeat(k.ctx)
							k.exec(t, compat.edit...)
							cases++
							if okCase {
								accepted++
								k.claim(t, nil, k.cas(), h.Owner, 1011)
								_ = k.w.Close()
								_ = k.c.Close()
							} else {
								k.claim(t, ErrOperatorRunner, k.cas(), h.Owner, 1011)
							}
						}
					}
				}
			}
		}
		if cases != 480 || accepted != 4 {
			t.Fatalf("catalogue cases=%d accepted=%d, want 480 and 4", cases, accepted)
		}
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
		for _, c := range []struct {
			name string
			edit func(*OperatorCAS)
			want error
		}{
			{"key", func(c *OperatorCAS) { c.ID = "absent" }, ErrOperatorMissing},
			{"revision", func(c *OperatorCAS) { c.Generation = 1 }, ErrOperatorConflict},
			{"digest", func(c *OperatorCAS) { c.Digest[0] ^= 1 }, ErrOperatorConflict},
		} {
			t.Run(c.name, func(t *testing.T) {
				k := newConfirmCase(t, pp)
				k.confirm(t)
				o, bad := k.beat(t, 1011), k.cas()
				c.edit(&bad)
				k.direct(t, bad, o, 1011, false)
				k.direct(t, k.cas(), o, 1011, true)
				k.claim(t, c.want, bad, o, 1011)
			})
		}
		t.Run("state", func(t *testing.T) {
			k := newConfirmCase(t, pp)
			k.confirm(t)
			o := k.beat(t, 1011)
			k.direct(t, k.cas(), o, 1011, true)
			k.exec(t, `UPDATE onboarding_actions SET state = 'cancelled', terminal_at = 1011 WHERE id = '`+k.row.ID+`'`)
			k.direct(t, k.cas(), o, 1011, false)
			k.claim(t, ErrOperatorConflict, k.cas(), o, 1011)
		})
		t.Run("early", func(t *testing.T) {
			k := newConfirmCase(t, pp)
			k.confirm(t)
			o := k.beat(t, 1009)
			k.direct(t, k.cas(), o, 1009, false)
			k.direct(t, k.cas(), o, 1010, true)
			k.claim(t, ErrOperatorConflict, k.cas(), o, 1009)
		})
		t.Run("due", func(t *testing.T) {
			k := newConfirmCase(t, pp)
			k.confirm(t)
			k.direct(t, k.cas(), k.beat(t, 1599), 1599, true)
			o := k.beat(t, 1600)
			k.direct(t, k.cas(), o, 1600, false)
			k.claim(t, ErrOperatorExpired, k.cas(), o, 1600)
		})
		t.Run("expiry", func(t *testing.T) {
			k := newConfirmCase(t, pp)
			k.confirm(t)
			k.claim(t, ErrOperatorExpired, k.cas(), k.beat(t, 1600), 1600)
			if s, term := k.state(t); s != "confirmed" || term.Valid {
				t.Fatalf("refused claim left %q at %v, want confirmed until a sweep", s, term)
			}
			k.expire(t)
		})
		t.Run("swept", func(t *testing.T) {
			k := newConfirmCase(t, pp)
			k.confirm(t)
			o := k.beat(t, 1599)
			k.expire(t)
			k.claim(t, ErrOperatorExpired, k.cas(), o, 1599)
			twin := newConfirmCase(t, pp)
			twin.confirm(t)
			twin.claim(t, nil, twin.cas(), twin.beat(t, 1599), 1599)
		})
		t.Run("deadline", func(t *testing.T) {
			k := newConfirmCase(t, pp)
			k.confirm(t)
			o, live := k.beat(t, 1011), k.ctx
			k.ctx = t.Context()
			k.claim(t, ErrNoDeadline, k.cas(), o, 1011)
			k.ctx = live
			k.claim(t, nil, k.cas(), o, 1011)
		})
		t.Run("old", func(t *testing.T) {
			k := newConfirmCase(t, pp)
			k.confirm(t)
			o, version := k.beat(t, 1011), k.c.version
			k.c.version = 13
			before, err := k.durable(t), k.c.ClaimOnboarding(k.ctx, k.cas(), o, 1011)
			var older *OlderCredentialsStoreError
			if !errors.As(err, &older) || older.Version != 13 || older.Need != 14 || !reflect.DeepEqual(before, k.durable(t)) {
				t.Fatalf("err = %v, want the older-store error for 13, need 14 and no durable change", err)
			}
			k.c.version = version
			k.claim(t, nil, k.cas(), o, 1011)
		})
		t.Run("reader", func(t *testing.T) {
			k := newConfirmCase(t, pp)
			k.confirm(t)
			o := k.beat(t, 1011)
			r, err := OpenCredentialsReadOnly(k.path)
			if err != nil {
				t.Fatal(err)
			}
			t.Cleanup(func() { _ = r.Close() })
			k.c = r
			k.claim(t, ErrOperatorInput, k.cas(), o, 1011)
			k.c = k.w
			k.claim(t, nil, k.cas(), o, 1011)
		})
		t.Run("begin", func(t *testing.T) {
			k := newConfirmCase(t, pp)
			k.confirm(t)
			o, live := k.beat(t, 1011), k.ctx
			var cancel context.CancelFunc
			k.ctx, cancel = context.WithTimeout(context.Background(), time.Minute)
			cancel()
			k.claim(t, context.Canceled, k.cas(), o, 1011)
			k.ctx = live
			k.claim(t, nil, k.cas(), o, 1011)
		})
		t.Run("missing", func(t *testing.T) {
			k := newConfirmCase(t, pp)
			k.confirm(t)
			o := k.beat(t, 1011)
			absent := k.cas()
			absent.ID = "absent"
			k.claim(t, ErrOperatorMissing, absent, o, 1011)
			k.claim(t, nil, k.cas(), o, 1011)
		})
		t.Run("foreign", func(t *testing.T) {
			k := newConfirmCase(t, pp)
			k.confirm(t)
			o := k.beat(t, 1011)
			k.exec(t, `DROP TRIGGER onboarding_immutable_draft`, `UPDATE onboarding_actions SET store = store || '.other'`)
			k.claim(t, ErrOperatorInput, k.cas(), o, 1011)
			k.exec(t, `UPDATE onboarding_actions SET store = replace(store, '.other', '')`)
			k.claim(t, nil, k.cas(), o, 1011)
		})
		t.Run("generation", func(t *testing.T) {
			k := newConfirmCase(t, pp)
			k.confirm(t)
			k.beat(t, 1011)
			o := k.beat(t, 1011)
			if o != (OperatorOwner{Nonce: "runner", Generation: 2}) {
				t.Fatalf("owner = %+v, want runner at generation 2", o)
			}
			for _, g := range []int64{3, 1} {
				k.claim(t, ErrOperatorRunner, k.cas(), OperatorOwner{Nonce: "runner", Generation: g}, 1011)
			}
			k.claim(t, nil, k.cas(), o, 1011)
			k.reopen(t)
			if got, _, _ := k.stored(t, 1011); got.State != "claimed" || got.OwnerGeneration.Int64 != 2 || got.Generation != 3 {
				t.Fatalf("claimed = %+v, want owner generation 2 at generation 3", got)
			}
		})
		t.Run("aged", func(t *testing.T) {
			k := newConfirmCase(t, pp)
			k.confirm(t)
			k.claim(t, nil, k.cas(), k.beat(t, 1590), 1599)
			twin := newConfirmCase(t, pp)
			twin.confirm(t)
			twin.claim(t, ErrOperatorRunner, twin.cas(), twin.beat(t, 1589), 1599)
		})
	})
	t.Run("cancel", func(t *testing.T) {
		for _, live := range []string{"draft", "requested", "confirmed"} {
			t.Run(live, func(t *testing.T) {
				k := newConfirmCase(t, pp)
				id, generation := k.row.ID, k.row.Generation
				switch live {
				case "draft":
					f := onboardingDraftFixture(t, k.w, pc, 2)
					draft, err := k.w.RequestOnboardingDraft(k.ctx, f.request, 1000)
					if err != nil {
						t.Fatal(err)
					}
					id, generation = draft.ID, draft.Generation
				case "confirmed":
					generation = k.confirm(t).Generation
				}
				before := k.action(t, id)
				if before.State != live {
					t.Fatalf("fixture state = %q, want %q", before.State, live)
				}
				k.cancel(t, nil, id, generation, 1599)
				k.reopen(t)
				want := before
				want.State, want.TerminalAt, want.Generation = "cancelled", sql.NullInt64{Int64: 1599, Valid: true}, generation+1
				if got := k.action(t, id); !reflect.DeepEqual(got, want) {
					t.Fatalf("cancelled %s = %+v, want %+v", live, got, want)
				}
				cas := OperatorCAS{ID: id, Generation: generation + 1}
				k.claim(t, ErrOperatorConflict, cas, k.beat(t, 1599), 1599)
			})
		}
		t.Run("claimed", func(t *testing.T) {
			k := newConfirmCase(t, pp)
			k.confirm(t)
			k.claim(t, nil, k.cas(), k.beat(t, 1011), 1011)
			claimed := k.action(t, k.row.ID)
			if claimed.State != "claimed" || claimed.Generation != 3 || !claimed.Owner.Valid {
				t.Fatalf("fixture = %+v, want claimed at generation 3 with an owner", claimed)
			}
			k.cancel(t, ErrOperatorConflict, k.row.ID, 3, 1599)
			k.reopen(t)
			if got := k.action(t, k.row.ID); !reflect.DeepEqual(got, claimed) {
				t.Fatalf("cancel changed the claimed action: %+v, want %+v", got, claimed)
			}
			twin := newConfirmCase(t, pp)
			twin.confirm(t)
			twin.cancel(t, nil, twin.row.ID, 2, 1599)
		})
		t.Run("ignore", func(t *testing.T) {
			k := newConfirmCase(t, pp)
			k.confirm(t)
			k.exec(t, `CREATE TRIGGER test_s2c7_ignore BEFORE UPDATE OF state ON onboarding_actions BEGIN SELECT RAISE(IGNORE); END`)
			k.cancel(t, ErrOperatorConflict, k.row.ID, 2, 1599)
			k.exec(t, `DROP TRIGGER test_s2c7_ignore`)
			k.cancel(t, nil, k.row.ID, 2, 1599)
		})
		t.Run("retained", func(t *testing.T) {
			k := newConfirmCase(t, pp)
			k.confirm(t)
			k.cancel(t, nil, k.row.ID, 2, 1599)
			k.reopen(t)
			got, err := k.c.ConfirmOnboarding(k.ctx, k.cas(), k.raw, 1599)
			if _, used, count := k.stored(t, 1599); err != nil || got.State != "cancelled" || used.Int64 != 1010 || count != 2 {
				t.Fatalf("retry = %+v, %v; last use %v, count %d; want cancelled with use 1010 and count 2", got, err, used, count)
			}
		})
		t.Run("deadline", func(t *testing.T) {
			k := newConfirmCase(t, pp)
			k.confirm(t)
			live := k.ctx
			k.ctx = t.Context()
			k.cancel(t, ErrNoDeadline, k.row.ID, 2, 1599)
			k.ctx = live
			k.cancel(t, nil, k.row.ID, 2, 1599)
		})
		t.Run("old", func(t *testing.T) {
			k := newConfirmCase(t, pp)
			k.confirm(t)
			version := k.c.version
			k.c.version = 13
			before, err := k.durable(t), k.c.CancelOnboarding(k.ctx, k.row.ID, 2, 1599)
			var older *OlderCredentialsStoreError
			if !errors.As(err, &older) || older.Version != 13 || older.Need != 14 || !reflect.DeepEqual(before, k.durable(t)) {
				t.Fatalf("err = %v, want the older-store error for 13, need 14 and no durable change", err)
			}
			k.c.version = version
			k.cancel(t, nil, k.row.ID, 2, 1599)
		})
		t.Run("reader", func(t *testing.T) {
			k := newConfirmCase(t, pp)
			k.confirm(t)
			r, err := OpenCredentialsReadOnly(k.path)
			if err != nil {
				t.Fatal(err)
			}
			t.Cleanup(func() { _ = r.Close() })
			k.c = r
			k.cancel(t, ErrOperatorInput, k.row.ID, 2, 1599)
			k.c = k.w
			k.cancel(t, nil, k.row.ID, 2, 1599)
		})
		t.Run("begin", func(t *testing.T) {
			k := newConfirmCase(t, pp)
			k.confirm(t)
			live := k.ctx
			var cancel context.CancelFunc
			k.ctx, cancel = context.WithTimeout(context.Background(), time.Minute)
			cancel()
			k.cancel(t, context.Canceled, k.row.ID, 2, 1599)
			k.ctx = live
			k.cancel(t, nil, k.row.ID, 2, 1599)
		})
		t.Run("missing", func(t *testing.T) {
			k := newConfirmCase(t, pp)
			k.cancel(t, ErrOperatorMissing, "absent", k.row.Generation, 1599)
			k.cancel(t, nil, k.row.ID, k.row.Generation, 1599)
		})
		t.Run("foreign", func(t *testing.T) {
			k := newConfirmCase(t, pp)
			k.exec(t, `DROP TRIGGER onboarding_immutable_draft`, `UPDATE onboarding_actions SET store = store || '.other'`)
			k.cancel(t, ErrOperatorInput, k.row.ID, k.row.Generation, 1599)
			k.exec(t, `UPDATE onboarding_actions SET store = replace(store, '.other', '')`)
			k.cancel(t, nil, k.row.ID, k.row.Generation, 1599)
		})
		t.Run("key", func(t *testing.T) {
			k := newConfirmCase(t, pp)
			k.confirm(t)
			k.directCancel(t, "absent", 2, 1599, false)
			k.directCancel(t, k.row.ID, 2, 1599, true)
			k.cancel(t, ErrOperatorMissing, "absent", 2, 1599)
			k.cancel(t, nil, k.row.ID, 2, 1599)
		})
		t.Run("stale", func(t *testing.T) {
			k := newConfirmCase(t, pp)
			k.confirm(t)
			k.directCancel(t, k.row.ID, 1, 1599, false)
			k.directCancel(t, k.row.ID, 2, 1599, true)
			k.cancel(t, ErrOperatorConflict, k.row.ID, 1, 1599)
			k.cancel(t, nil, k.row.ID, 2, 1599)
		})
		t.Run("early", func(t *testing.T) {
			k := newConfirmCase(t, pp)
			k.confirm(t)
			k.directCancel(t, k.row.ID, 2, 999, false)
			k.directCancel(t, k.row.ID, 2, 1000, true)
			k.cancel(t, ErrOperatorConflict, k.row.ID, 2, 999)
			k.cancel(t, nil, k.row.ID, 2, 1599)
		})
		t.Run("due", func(t *testing.T) {
			k := newConfirmCase(t, pp)
			k.confirm(t)
			k.directCancel(t, k.row.ID, 2, 1600, false)
			k.directCancel(t, k.row.ID, 2, 1599, true)
			k.cancel(t, ErrOperatorConflict, k.row.ID, 2, 1600)
			k.cancel(t, nil, k.row.ID, 2, 1599)
		})
	})
	t.Run("reconnect", func(t *testing.T) {
		t.Run("sequential", func(t *testing.T) { reconnect(t, "sequential") })
		t.Run("race", func(t *testing.T) { reconnect(t, "race") })
		t.Run("changed", func(t *testing.T) {
			for _, kind := range []string{pp, pc} {
				k := newConfirmCase(t, kind)
				k.tally(t)
				r, before := onboardingDraftFixture(t, k.w, kind, 1).request, k.dump(t)
				r.Input = bytes.Clone(r.Input)
				r.Input[0] ^= 1
				if _, err := k.w.RequestOnboardingDraft(k.ctx, r, 1002); !errors.Is(err, ErrOperatorConflict) || !reflect.DeepEqual(before, k.dump(t)) {
					t.Fatalf("%s altered request: %v, want ErrOperatorConflict and no durable change", kind, err)
				}
				k.confirm(t)
				k.refuse(t, ErrOperatorConflict, k.assert(t, k.row, 3), 1011)
				if n := k.events(t); n != [5]int{1, 1, 0, 1, 0} {
					t.Fatalf("%s changed assertion: key uses, confirmations, claims, actions, effects = %v, want [1 1 0 1 0]", kind, n)
				}
			}
		})
		t.Run("target", func(t *testing.T) {
			for _, kind := range []string{pp, pc} {
				k, cas, o := readyClaim(t, kind)
				k.claim(t, nil, cas, o, 1011)
				same, before := onboardingDraftFixture(t, k.w, kind, 2).request, k.dump(t)
				if _, err := k.w.RequestOnboardingDraft(k.ctx, same, 1012); !errors.Is(err, ErrOperatorConflict) || !reflect.DeepEqual(before, k.dump(t)) {
					if se := (*sqlite.Error)(nil); errors.As(err, &se) {
						t.Fatalf("%s competing operation on a claimed target: SQLite %d, not the typed conflict: %v", kind, se.Code(), err)
					}
					t.Fatalf("%s competing operation on a claimed target: %v, want ErrOperatorConflict and no durable change", kind, err)
				}
				for n, edit := range []func(*OnboardingRequest){func(r *OnboardingRequest) { r.DestinationID.Ino++ }, func(r *OnboardingRequest) { r.Target = "other.json" }} {
					r := onboardingDraftFixture(t, k.w, kind, 3+n).request
					edit(&r)
					if row, err := k.w.RequestOnboardingDraft(k.ctx, r, 1012); err != nil || row.ID != r.ID || row.State != "draft" {
						t.Fatalf("%s distinct destination %d: %+v, %v, want an admitted draft", kind, n, row, err)
					}
				}
				before = k.dump(t)
				_, err := k.w.db.ExecContext(k.ctx, `INSERT INTO onboarding_actions (id, operation_id, kind, store, dest_dev, dest_ino, basename, input, input_digest, created_at, expires_at, state, generation)
					VALUES ('oa-dup', 'dup', ?, ?, ?, ?, ?, x'01', zeroblob(32), 1012, 1612, 'draft', 1)`,
					kind, same.Store, strconv.FormatUint(same.DestinationID.Dev, 10), strconv.FormatUint(same.DestinationID.Ino, 10), same.Target)
				var se *sqlite.Error
				if !errors.As(err, &se) || se.Code() != 2067 || errors.Is(err, ErrOperatorConflict) || !reflect.DeepEqual(before, k.dump(t)) {
					t.Fatalf("%s direct duplicate of an active target: %v, want SQLite 2067 and no durable change", kind, err)
				}
			}
		})
		t.Run("cap", func(t *testing.T) {
			for _, kind := range []string{pp, pc} {
				k, cas, o := readyClaim(t, kind)
				for i := 1; i <= 15; i++ {
					putOperator(t, k.w, operatorRequest(t, k.w, 100+i, fmt.Sprintf("ep-%d", i), "start"), 1002)
				}
				extra := func(n int, edit func(*OnboardingRequest)) OnboardingRequest {
					r := onboardingDraftFixture(t, k.w, kind, n).request
					edit(&r)
					return r
				}
				other := func(r *OnboardingRequest) { r.DestinationID.Ino++ }
				before := k.dump(t)
				if _, err := k.w.RequestOnboardingDraft(k.ctx, extra(2, other), 1012); !errors.Is(err, ErrOperatorCapacity) || !reflect.DeepEqual(before, k.dump(t)) {
					t.Fatalf("%s request #17 at 15 V4 + 1 confirmed: %v, want ErrOperatorCapacity and no durable change", kind, err)
				}
				operatorCounts(t, k.w, 15, 15)
				if row, err := k.w.RequestOnboardingDraft(k.ctx, extra(1, func(*OnboardingRequest) {}), 1012); err != nil || row.ID != k.row.ID || row.State != "confirmed" {
					t.Fatalf("%s retry at capacity: %+v, %v, want the original confirmed row %q", kind, row, err, k.row.ID)
				}
				k.claim(t, nil, cas, o, 1011)
				before = k.dump(t)
				if _, err := k.w.RequestOnboardingDraft(k.ctx, extra(3, func(*OnboardingRequest) {}), 1012); !errors.Is(err, ErrOperatorConflict) || !reflect.DeepEqual(before, k.dump(t)) {
					t.Fatalf("%s claimed action's destination: %v, want ErrOperatorConflict (target retained)", kind, err)
				}
				if row, err := k.w.RequestOnboardingDraft(k.ctx, extra(2, other), 1012); err != nil || row.ID != extra(2, other).ID || row.State != "draft" {
					t.Fatalf("%s request #17 after the claim: %+v, %v, want an admitted draft (slot freed)", kind, row, err)
				}
			}
		})
		t.Run("cancel-first", func(t *testing.T) {
			for _, kind := range []string{pp, pc} {
				k, cas, o := readyClaim(t, kind)
				k.cancel(t, nil, cas.ID, cas.Generation, 1011)
				k.claim(t, ErrOperatorConflict, cas, o, 1011)
				if s, term := k.state(t); s != "cancelled" || !term.Valid || term.Int64 != 1011 {
					t.Fatalf("%s after cancel then claim: %q terminal %v, want cancelled at 1011", kind, s, term)
				}
				if n := k.events(t); n != [5]int{1, 1, 0, 1, 0} {
					t.Fatalf("%s cancel first: key uses, confirmations, claims, actions, effects = %v, want [1 1 0 1 0]", kind, n)
				}
			}
		})
		t.Run("claim-first", func(t *testing.T) {
			for _, kind := range []string{pp, pc} {
				k, cas, o := readyClaim(t, kind)
				k.claim(t, nil, cas, o, 1011)
				k.cancel(t, ErrOperatorConflict, cas.ID, cas.Generation, 1011)
				if got, _, _ := k.stored(t, 1011); got.State != "claimed" || got.Owner.String != o.Nonce || got.TerminalAt.Valid {
					t.Fatalf("%s after claim then cancel: %+v, want claimed by %+v, not terminal", kind, got, o)
				}
				if n := k.events(t); n != [5]int{1, 1, 1, 1, 0} {
					t.Fatalf("%s claim first: key uses, confirmations, claims, actions, effects = %v, want [1 1 1 1 0]", kind, n)
				}
			}
		})
		t.Run("duel", func(t *testing.T) {
			for _, kind := range []string{pp, pc} {
				k, cas, o := readyClaim(t, kind)
				out := both(t, "race", func(i int, ctx context.Context) (OnboardingActionRow, error) {
					ctx = context.WithValue(ctx, "duel", true)
					if i == 0 {
						return OnboardingActionRow{}, k.w.CancelOnboarding(ctx, cas.ID, cas.Generation, 1011)
					}
					return OnboardingActionRow{}, k.w.ClaimOnboarding(ctx, cas, o, 1011)
				})
				wins, winner := 0, 0
				for i, s := range out {
					if s.err == nil {
						wins, winner = wins+1, i
					} else if !errors.Is(s.err, ErrOperatorConflict) {
						t.Fatalf("%s duel loser %d: %v, want ErrOperatorConflict", kind, i, s.err)
					}
				}
				got, _, _ := k.stored(t, 1011)
				if wins != 1 || winner == 0 && (got.State != "cancelled" || got.TerminalAt != sql.NullInt64{Int64: 1011, Valid: true}) || winner == 1 && (got.State != "claimed" || got.Owner.String != o.Nonce) {
					t.Fatalf("%s duel: %d winners (last %d), durable %q owner %q terminal %v, want one winner and its status", kind, wins, winner, got.State, got.Owner.String, got.TerminalAt)
				}
				if n := k.events(t); n != [5]int{1, 1, winner, 1, 0} {
					t.Fatalf("%s duel: key uses, confirmations, claims, actions, effects = %v, want [1 1 %d 1 0]", kind, n, winner)
				}
			}
		})
	})
}
