package store

import (
	"bytes"
	"context"
	"crypto/sha256"
	"database/sql"
	"errors"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/sunholo-data/ailang-world/host/approval"
	"github.com/sunholo-data/ailang-world/host/approval/approvaltest"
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

// confirmCase drives the public path: w is the writer (and the dump), c the handle under test.
type confirmCase struct {
	w, c *Credentials
	ctx  context.Context
	row  OnboardingActionRow
	key  *approvaltest.Passkey
	raw  []byte
	path string
}

func newConfirmCase(t *testing.T, kind string) confirmCase {
	t.Helper()
	c, row, key, raw := onboardingProofRig(t, kind)
	return confirmCase{c, c, testCtx(t), row, key, raw, c.lock.dbPath}
}

func (k confirmCase) cas() OperatorCAS {
	return OperatorCAS{ID: k.row.ID, Digest: [32]byte(k.row.Digest.V), Generation: k.row.Generation}
}

func (k confirmCase) dump(t *testing.T) (out [][]string) {
	t.Helper()
	for _, q := range []string{"onboarding_actions", "approvers", "webauthn_credentials", "onboarding_effects"} {
		out = append(out, migration14Dump(t, "confirm", k.w.db, "SELECT * FROM "+q))
	}
	return out
}

func (k confirmCase) exec(t *testing.T, queries ...string) {
	t.Helper()
	for _, q := range queries {
		if _, err := k.w.db.ExecContext(k.ctx, q); err != nil {
			t.Fatal(err)
		}
	}
}

func (k confirmCase) assert(t *testing.T, row OnboardingActionRow, count uint32, edits ...approvaltest.Edit) []byte {
	t.Helper()
	h, err := approval.OnboardingActionMessageHash([32]byte(row.Digest.V), [32]byte(row.Challenge.V), row.ExpiresAt)
	if err != nil {
		t.Fatal(err)
	}
	return k.key.Assert("http://localhost:7644", "localhost", h, count, edits...)
}

// refuse calls the public path and requires the typed cause, no usable row and no durable change
// (witness: the raw rows, last use and stored counter compared after the call).
func (k confirmCase) refuse(t *testing.T, want error, raw []byte, now int64) error {
	t.Helper()
	before := k.dump(t)
	got, err := k.c.ConfirmOnboarding(k.ctx, k.cas(), raw, now)
	if err == nil || (want != nil && !errors.Is(err, want)) || !reflect.DeepEqual(got, OnboardingActionRow{}) {
		t.Fatalf("err = %v, row %+v; want %v and no row", err, got, want)
	}
	if after := k.dump(t); !reflect.DeepEqual(before, after) {
		t.Fatalf("refusal changed durable state: %v, want %v", after, before)
	}
	return err
}

// stored reads the durable action, last use and counter through a fresh read-only handle.
func (k confirmCase) stored(t *testing.T, now int64) (row OnboardingActionRow, used sql.NullInt64, count int64) {
	t.Helper()
	r, err := OpenCredentialsReadOnly(k.path)
	if err != nil {
		t.Fatal(err)
	}
	defer r.Close()
	if row, err = r.ReadOnboardingAction(k.ctx, k.row.ID, now); err != nil {
		t.Fatal(err)
	}
	if err := r.db.QueryRow(`SELECT (SELECT last_used_at FROM approvers WHERE name = 'mark-mac'), sign_count FROM webauthn_credentials WHERE name = 'mark-mac'`).Scan(&used, &count); err != nil {
		t.Fatal(err)
	}
	return row, used, count
}

func (k *confirmCase) reopen(t *testing.T) {
	t.Helper()
	if err := k.w.Close(); err != nil {
		t.Fatal(err)
	}
	c, err := OpenCredentials(k.path)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = c.Close() })
	k.w, k.c = c, c
}

// advance confirms a second action of the other kind with the same key at count 3 and time 1011.
func (k confirmCase) advance(t *testing.T) {
	t.Helper()
	f := onboardingDraftFixture(t, k.w, approval.OnboardingPresetCreate, 2)
	if _, err := k.w.RequestOnboardingDraft(k.ctx, f.request, 1000); err != nil {
		t.Fatal(err)
	}
	row, err := k.w.FreezeOnboardingDraft(k.ctx, f.request.ID, 1, f.inputDigest, f.envelope, f.file, f.challenge, 1001)
	if err != nil {
		t.Fatal(err)
	}
	cas := OperatorCAS{ID: row.ID, Digest: sha256.Sum256(f.envelope), Generation: row.Generation}
	if _, err := k.w.ConfirmOnboarding(k.ctx, cas, k.assert(t, row, 3), 1011); err != nil {
		t.Fatal(err)
	}
}

// confirm succeeds at 1010, then proves the durable row, signer, reparsed ID and count 2 after
// mutating the caller's input and the returned buffers independently.
func (k confirmCase) confirm(t *testing.T) OnboardingActionRow {
	t.Helper()
	input := bytes.Clone(k.raw)
	got, err := k.c.ConfirmOnboarding(k.ctx, k.cas(), input, 1010)
	if err != nil {
		t.Fatal(err)
	}
	want := bytes.Clone(k.raw)
	row, used, count := k.stored(t, 1010)
	resp, perr := approval.ParseAssertionResponse(row.Assertion.V)
	if row.State != "confirmed" || !bytes.Equal(row.Assertion.V, want) || row.ApprovedBy.String != "webauthn:mark-mac" || row.ConfirmedAt.Int64 != 1010 ||
		row.Generation != 2 || row.Owner.Valid || perr != nil || !bytes.Equal(resp.RawID, k.key.CredentialID()) || used.Int64 != 1010 || count != 2 || !reflect.DeepEqual(got, row) {
		t.Fatalf("stored = %+v, used %v, count %d, %v; returned %+v", row, used, count, perr, got)
	}
	input[0] ^= 1
	got.Assertion.V[0] ^= 1
	got.Envelope.V[0] ^= 1
	if again, _, _ := k.stored(t, 1010); !reflect.DeepEqual(again, row) {
		t.Fatalf("mutating the input or returned buffers changed the durable row: %+v", again)
	}
	return row
}

func TestOnboardingConfirmation(t *testing.T) {
	const profile = approval.OnboardingProfilePropose
	bad := []byte("not an assertion")
	for _, kind := range []string{profile, approval.OnboardingPresetCreate} {
		t.Run(kind, func(t *testing.T) { newConfirmCase(t, kind).confirm(t) })
	}
	t.Run("deadline", func(t *testing.T) {
		k := newConfirmCase(t, profile)
		k.ctx = t.Context()
		k.refuse(t, ErrNoDeadline, k.raw, 1010)
	})
	t.Run("old", func(t *testing.T) {
		k := newConfirmCase(t, profile)
		k.c.version = 13
		var older *OlderCredentialsStoreError
		if err := k.refuse(t, nil, k.raw, 1010); !errors.As(err, &older) || older.Version != 13 || older.Need != 14 {
			t.Fatalf("err = %v, want the older-store error for 13, need 14", err)
		}
	})
	t.Run("reader", func(t *testing.T) {
		k := newConfirmCase(t, profile)
		r, err := OpenCredentialsReadOnly(k.path)
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { _ = r.Close() })
		k.c = r
		k.refuse(t, ErrOperatorInput, k.raw, 1010)
	})
	t.Run("begin", func(t *testing.T) {
		k := newConfirmCase(t, profile)
		live, cancel := k.ctx, func() {}
		k.ctx, cancel = context.WithTimeout(context.Background(), time.Minute)
		cancel()
		k.refuse(t, context.Canceled, k.raw, 1010)
		k.ctx = live
		k.confirm(t)
	})
	t.Run("missing", func(t *testing.T) {
		k := newConfirmCase(t, profile)
		k.row.ID = "absent"
		k.refuse(t, ErrOperatorMissing, k.raw, 1010)
	})
	t.Run("foreign", func(t *testing.T) {
		k := newConfirmCase(t, profile)
		k.confirm(t)
		k.exec(t, `DROP TRIGGER onboarding_immutable_draft`, `UPDATE onboarding_actions SET store = store || '.other'`)
		k.refuse(t, ErrOperatorInput, k.raw, 1020)
	})
	t.Run("digest", func(t *testing.T) {
		k := newConfirmCase(t, profile)
		orig := k.row
		k.row.Digest.V = append([]byte{orig.Digest.V[0] ^ 1}, orig.Digest.V[1:]...)
		k.refuse(t, ErrOperatorConflict, k.raw, 1010)
		k.row = orig
		k.confirm(t)
		k.row.Digest.V = append([]byte{orig.Digest.V[0] ^ 1}, orig.Digest.V[1:]...)
		k.refuse(t, ErrOperatorConflict, k.raw, 1020)
	})
	t.Run("state", func(t *testing.T) {
		k := newConfirmCase(t, profile)
		k.exec(t, `UPDATE onboarding_actions SET state = 'cancelled', terminal_at = 1001`)
		k.refuse(t, ErrOperatorConflict, bad, 1010)
		k.refuse(t, ErrOperatorConflict, bad, 1599)
	})
	t.Run("generation", func(t *testing.T) {
		k := newConfirmCase(t, profile)
		k.row.Generation--
		k.refuse(t, ErrOperatorConflict, bad, 1010)
	})
	t.Run("due", func(t *testing.T) {
		k := newConfirmCase(t, profile)
		k.refuse(t, ErrOperatorExpired, bad, 1600)
		k.exec(t, `UPDATE onboarding_actions SET state = 'expired', terminal_at = expires_at`)
		k.refuse(t, ErrOperatorExpired, bad, 1599)
	})
	t.Run("challenge", func(t *testing.T) {
		k := newConfirmCase(t, profile)
		conn, err := k.w.db.Conn(k.ctx)
		if err != nil {
			t.Fatal(err)
		}
		for _, q := range []string{`PRAGMA ignore_check_constraints = 1`, `DROP TRIGGER onboarding_immutable_review`,
			`UPDATE onboarding_actions SET challenge = challenge || x'00'`, `PRAGMA ignore_check_constraints = 0`} {
			if _, err := conn.ExecContext(k.ctx, q); err != nil {
				t.Fatal(err)
			}
		}
		if err := conn.Close(); err != nil {
			t.Fatal(err)
		}
		k.refuse(t, ErrOperatorInput, k.raw, 1010)
	})
	t.Run("invalid", func(t *testing.T) {
		k := newConfirmCase(t, profile)
		var refusal *approval.OnboardingRefusalError
		if err := k.refuse(t, approval.ErrBadSignature, k.assert(t, k.row, 2, approvaltest.Edit{BadSignature: true}), 1010); !errors.As(err, &refusal) || refusal.Class != "assertion" {
			t.Fatalf("err = %v, want the assertion class", err)
		}
		var admission *approval.NotAdmittedError
		if err := k.refuse(t, nil, k.raw, 999); !errors.As(err, &admission) || admission.Verdict != approval.RefuseClockBehind {
			t.Fatalf("err = %v, want RefuseClockBehind", err)
		}
	})
	t.Run("swapped", func(t *testing.T) {
		k := newConfirmCase(t, profile)
		k.exec(t, `DROP TRIGGER onboarding_immutable_review`, `UPDATE onboarding_actions SET artifact = x'616c74657265640a'`)
		k.refuse(t, errFreezeTag, k.raw, 1010)
	})
	t.Run("repeat", func(t *testing.T) {
		k := newConfirmCase(t, profile)
		first := k.confirm(t)
		k.reopen(t)
		for i, used := range []int64{1010, 1011} {
			again, err := k.c.ConfirmOnboarding(k.ctx, k.cas(), k.raw, 1020)
			row, last, count := k.stored(t, 1020)
			if err != nil || !reflect.DeepEqual(again, first) || !reflect.DeepEqual(row, first) || last.Int64 != used || count != int64(2+i) {
				t.Fatalf("replay %d: %+v, %v; stored last use %v, count %d; want %+v, last use %d, count %d", i, again, err, last, count, first, used, 2+i)
			}
			if i == 0 {
				k.advance(t)
			}
		}
	})
	t.Run("changed", func(t *testing.T) {
		k := newConfirmCase(t, profile)
		k.confirm(t)
		k.refuse(t, ErrOperatorConflict, append(bytes.Clone(k.raw), ' '), 1020)
	})
	t.Run("expired", func(t *testing.T) {
		k := newConfirmCase(t, profile)
		k.confirm(t)
		before := k.dump(t)
		got, err := k.c.ConfirmOnboarding(k.ctx, k.cas(), k.raw, 1600)
		if err != nil || got.State != "expired" || got.TerminalAt.Int64 != 1600 || !reflect.DeepEqual(before, k.dump(t)) {
			t.Fatalf("replay at expiry: %+v, %v; want projected expired at 1600 and no durable write", got, err)
		}
	})
	t.Run("ignore", func(t *testing.T) {
		k := newConfirmCase(t, profile)
		k.exec(t, `CREATE TRIGGER test_s2c4_ignore BEFORE UPDATE OF state ON onboarding_actions BEGIN SELECT RAISE(IGNORE); END`)
		k.refuse(t, ErrOperatorConflict, k.raw, 1010)
	})
	t.Run("reread", func(t *testing.T) {
		k := newConfirmCase(t, profile)
		k.exec(t, `CREATE TRIGGER test_s2c4_reread AFTER UPDATE ON onboarding_actions BEGIN DELETE FROM onboarding_actions WHERE id = new.id; END`)
		k.refuse(t, ErrOperatorMissing, k.raw, 1010)
	})
	t.Run("split", func(t *testing.T) { newConfirmCase(t, profile).confirm(t) })
	t.Run("rollback", func(t *testing.T) {
		k := newConfirmCase(t, profile)
		k.exec(t, `CREATE TRIGGER test_s2c4_rollback BEFORE UPDATE OF approved_by ON onboarding_actions
			WHEN (SELECT sign_count FROM webauthn_credentials WHERE name = 'mark-mac') >= 2 BEGIN SELECT RAISE(ABORT, 'fixture-s2c4-rollback'); END`)
		err := k.refuse(t, nil, k.raw, 1010)
		var se *sqlite.Error
		if !errors.As(err, &se) || se.Code() != 1811 || !strings.Contains(err.Error(), "fixture-s2c4-rollback") || errors.Is(err, ErrOperatorConflict) {
			t.Fatalf("err = %v, want SQLite 1811 with the fixture marker and not ErrOperatorConflict", err)
		}
		k.reopen(t)
		row, used, count := k.stored(t, 1010)
		if row.State != "requested" || row.Assertion.Valid || row.ApprovedBy.Valid || row.ConfirmedAt.Valid || used.Valid || count != 1 {
			t.Fatalf("stored = %+v, last use %v, count %d; want requested, no approval, no last use, count 1", row, used, count)
		}
	})
}
