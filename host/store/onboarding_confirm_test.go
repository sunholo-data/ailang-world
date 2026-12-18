package store

import (
	"bytes"
	"context"
	"database/sql"
	"errors"
	"reflect"
	"strings"
	"testing"

	"github.com/sunholo-data/ailang-world/host/approval"
	"modernc.org/sqlite"
)

const confirmSigner = "mark-mac"

type confirmFixture struct {
	ctx context.Context
	tx  *sql.Tx
	row OnboardingActionRow
	raw []byte
	id  []byte
}

// confirmRig opens a rolled-back transaction over the S2c1 frozen fixture.
func confirmRig(t *testing.T) confirmFixture {
	t.Helper()
	c, row, key, raw := onboardingProofRig(t, approval.OnboardingProfilePropose)
	ctx := testCtx(t)
	tx, err := c.db.BeginTx(ctx, nil)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := tx.Rollback(); err != nil {
			t.Error(err)
		}
	})
	return confirmFixture{ctx, tx, row, raw, key.CredentialID()}
}

func (f confirmFixture) read(t *testing.T, id string) OnboardingActionRow {
	t.Helper()
	row, err := scanOnboardingAction(f.tx.QueryRowContext(f.ctx, `SELECT `+onboardingColumns+` FROM onboarding_actions WHERE id = ?`, id))
	if err != nil {
		t.Fatal(err)
	}
	return row
}

func (f confirmFixture) changes(t *testing.T) int64 {
	t.Helper()
	var n int64
	if err := f.tx.QueryRowContext(f.ctx, "SELECT total_changes()").Scan(&n); err != nil {
		t.Fatal(err)
	}
	return n
}

func (f confirmFixture) exec(t *testing.T, query string) {
	t.Helper()
	if _, err := f.tx.ExecContext(f.ctx, query); err != nil {
		t.Fatal(err)
	}
}

// miss calls the real writer and returns its error after proving, on the same
// transaction, that it changed no row and no byte of the action.
func (f confirmFixture) miss(t *testing.T, cas OnboardingActionRow, now int64) error {
	t.Helper()
	before, stored := f.changes(t), f.read(t, f.row.ID)
	err := confirmOnboardingCAS(f.ctx, f.tx, cas, f.raw, confirmSigner, now)
	if delta := f.changes(t) - before; delta != 0 {
		t.Fatalf("writer changed %d rows on a miss: %v", delta, err)
	}
	if after := f.read(t, f.row.ID); !reflect.DeepEqual(after, stored) {
		t.Fatalf("miss changed the row: %+v, want %+v", after, stored)
	}
	return err
}

func (f confirmFixture) conflict(t *testing.T, label string, cas OnboardingActionRow, now int64) {
	t.Helper()
	err := f.miss(t, cas, now)
	var se *sqlite.Error
	if errors.As(err, &se) && !errors.Is(err, ErrOperatorConflict) {
		t.Fatalf("%s: SQLite code %d (%v) is not the typed conflict", label, se.Code(), err)
	}
	if !errors.Is(err, ErrOperatorConflict) {
		t.Fatalf("%s: err = %v, want ErrOperatorConflict", label, err)
	}
}

func TestOnboardingConfirmationCAS(t *testing.T) {
	t.Run("exact", func(t *testing.T) {
		for _, now := range []int64{1000, 1599} {
			f := confirmRig(t)
			frozen := f.read(t, f.row.ID)
			before := f.changes(t)
			if err := confirmOnboardingCAS(f.ctx, f.tx, f.row, f.raw, confirmSigner, now); err != nil {
				t.Fatalf("now %d: %v", now, err)
			}
			if delta := f.changes(t) - before; delta != 1 {
				t.Fatalf("now %d: writer changed %d rows, want 1", now, delta)
			}
			got := f.read(t, f.row.ID)
			if !got.Assertion.Valid || !bytes.Equal(got.Assertion.V, f.raw) || got.ApprovedBy.String != confirmSigner || got.ConfirmedAt.Int64 != now {
				t.Fatalf("now %d: stored proof = %+v", now, got)
			}
			resp, err := approval.ParseAssertionResponse(got.Assertion.V)
			if err != nil || !bytes.Equal(resp.RawID, f.id) {
				t.Fatalf("now %d: stored credential = %x, %v; want %x", now, resp.RawID, err, f.id)
			}
			auth, err := approval.ParseAuthData(resp.AuthenticatorData, false)
			if err != nil || auth.SignCount != 2 {
				t.Fatalf("now %d: stored signed count = %d, %v; want 2", now, auth.SignCount, err)
			}
			frozen.State, frozen.Assertion, frozen.ApprovedBy = "confirmed", got.Assertion, got.ApprovedBy
			frozen.ConfirmedAt = sql.NullInt64{Int64: now, Valid: true}
			if got.Generation != 2 || !reflect.DeepEqual(got, frozen) {
				t.Fatalf("now %d: row = %+v, want only the proof fields changed on %+v", now, got, frozen)
			}
		}
	})
	t.Run("key", func(t *testing.T) {
		f := confirmRig(t)
		cas := f.row
		cas.ID = "absent"
		f.conflict(t, "absent id", cas, 1000)
	})
	t.Run("state", func(t *testing.T) {
		f := confirmRig(t)
		f.exec(t, `UPDATE onboarding_actions SET state = 'cancelled', terminal_at = 1001 WHERE id = '`+f.row.ID+`'`)
		cancelled := f.read(t, f.row.ID)
		if cancelled.State != "cancelled" || cancelled.Generation != f.row.Generation || !bytes.Equal(cancelled.Digest.V, f.row.Digest.V) {
			t.Fatalf("fixture = %+v", cancelled)
		}
		f.conflict(t, "cancelled state", cancelled, 1000)
	})
	t.Run("revision", func(t *testing.T) {
		f := confirmRig(t)
		cas := f.row
		cas.Generation--
		f.conflict(t, "lower generation", cas, 1000)
	})
	t.Run("digest", func(t *testing.T) {
		f := confirmRig(t)
		cas := f.row
		cas.Digest.V = bytes.Clone(f.row.Digest.V)
		cas.Digest.V[0] ^= 1
		f.conflict(t, "flipped digest", cas, 1000)
	})
	t.Run("early", func(t *testing.T) {
		f := confirmRig(t)
		f.conflict(t, "before creation", f.row, 999)
	})
	t.Run("due", func(t *testing.T) {
		f := confirmRig(t)
		f.conflict(t, "at expiry", f.row, 1600)
	})
	t.Run("ignore", func(t *testing.T) {
		f := confirmRig(t)
		f.exec(t, `CREATE TRIGGER test_s2c3_ignore BEFORE UPDATE ON onboarding_actions BEGIN SELECT RAISE(IGNORE); END`)
		f.conflict(t, "ignored update", f.row, 1000)
	})
	t.Run("abort", func(t *testing.T) {
		f := confirmRig(t)
		f.exec(t, `CREATE TRIGGER test_s2c3_abort BEFORE UPDATE ON onboarding_actions BEGIN SELECT RAISE(ABORT, 'fixture-s2c3-abort'); END`)
		err := f.miss(t, f.row, 1000)
		var se *sqlite.Error
		if !errors.As(err, &se) || se.Code() != 1811 || !strings.Contains(err.Error(), "fixture-s2c3-abort") || errors.Is(err, ErrOperatorConflict) {
			t.Fatalf("err = %v, want SQLite 1811 with the fixture marker and not ErrOperatorConflict", err)
		}
	})
}
