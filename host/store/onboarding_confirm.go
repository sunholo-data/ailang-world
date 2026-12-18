package store

import (
	"bytes"
	"context"
	"database/sql"
)

func confirmOnboardingCAS(ctx context.Context, tx *sql.Tx, cas OnboardingActionRow, raw []byte, by string, now int64) error {
	res, err := tx.ExecContext(ctx, `UPDATE onboarding_actions SET state = 'confirmed', assertion = ?, approved_by = ?, confirmed_at = ?
		WHERE id = ? AND state = 'requested' AND generation = ? AND digest = ? AND created_at <= ? AND expires_at > ?`,
		raw, by, now, cas.ID, cas.Generation, cas.Digest.V, now, now)
	return operatorChangedOne(res, err)
}

// beginOnboardingWrite opens the one transaction of an onboarding write under a fresh deadline.
func (c *Credentials) beginOnboardingWrite(ctx context.Context) (*sql.Tx, error) {
	if err := c.onboardingAccess(ctx); err != nil {
		return nil, err
	}
	if c.lock == nil {
		return nil, ErrOperatorInput
	}
	return c.db.BeginTx(ctx, nil)
}

// onboardingWriteRow reads an action by id on the writer's transaction and checks its store.
func (c *Credentials) onboardingWriteRow(ctx context.Context, tx *sql.Tx, id string) (OnboardingActionRow, error) {
	row, err := scanOnboardingAction(tx.QueryRowContext(ctx, `SELECT `+onboardingColumns+` FROM onboarding_actions WHERE id = ?`, id))
	if err != nil {
		return OnboardingActionRow{}, err
	}
	if row.Store != c.lock.dbPath {
		return OnboardingActionRow{}, ErrOperatorInput
	}
	return row, nil
}

// ConfirmOnboarding verifies the assertion and confirms a requested action in one transaction.
// A retry with the same bytes returns the stored projection without a write; on any error the row is unusable.
func (c *Credentials) ConfirmOnboarding(ctx context.Context, cas OperatorCAS, assertion []byte, now int64) (OnboardingActionRow, error) {
	tx, err := c.beginOnboardingWrite(ctx)
	if err != nil {
		return OnboardingActionRow{}, err
	}
	defer tx.Rollback()
	row, err := c.onboardingWriteRow(ctx, tx, cas.ID)
	if err != nil {
		return OnboardingActionRow{}, err
	}
	if !bytes.Equal(row.Digest.V, cas.Digest[:]) {
		return OnboardingActionRow{}, ErrOperatorConflict
	}
	if row.Assertion.Valid {
		if !bytes.Equal(row.Assertion.V, assertion) {
			return OnboardingActionRow{}, ErrOperatorConflict
		}
		if onboardingExpired(row.State, row.ExpiresAt, now) {
			row.State, row.TerminalAt = "expired", sql.NullInt64{Int64: row.ExpiresAt, Valid: true}
		}
		return row, nil
	}
	if row.State == "expired" {
		return OnboardingActionRow{}, ErrOperatorExpired
	}
	if onboardingExpired(row.State, row.ExpiresAt, now) {
		return OnboardingActionRow{}, ErrOperatorExpired
	}
	if row.State != "requested" {
		return OnboardingActionRow{}, ErrOperatorConflict
	}
	if row.Generation != cas.Generation {
		return OnboardingActionRow{}, ErrOperatorConflict
	}
	if len(row.Challenge.V) != 32 {
		return OnboardingActionRow{}, ErrOperatorInput
	}
	raw := bytes.Clone(assertion)
	proof, err := verifyOnboarding(ctx, tx, row, raw, now)
	if err != nil {
		return OnboardingActionRow{}, err
	}
	by, err := consumeOnboarding(ctx, tx, proof, row, raw, now)
	if err != nil {
		return OnboardingActionRow{}, err
	}
	if err := confirmOnboardingCAS(ctx, tx, row, raw, by, now); err != nil {
		return OnboardingActionRow{}, err
	}
	row, err = c.onboardingWriteRow(ctx, tx, cas.ID)
	if err != nil {
		return OnboardingActionRow{}, err
	}
	return row, tx.Commit()
}
