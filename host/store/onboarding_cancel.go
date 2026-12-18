package store

import (
	"context"
	"database/sql"
)

func cancelOnboardingCAS(ctx context.Context, tx *sql.Tx, id string, generation, now int64) error {
	res, err := tx.ExecContext(ctx, `UPDATE onboarding_actions SET state = 'cancelled', terminal_at = ?, generation = generation + 1
		WHERE id = ? AND state IN ('draft','requested','confirmed') AND generation = ? AND created_at <= ? AND expires_at > ?`,
		now, id, generation, now, now)
	return operatorChangedOne(res, err)
}

// CancelOnboarding cancels an action that is still draft, requested or confirmed at the observed generation, in one
// transaction. A claimed or terminal action is never cancelled here; the statement's own guard decides.
func (c *Credentials) CancelOnboarding(ctx context.Context, id string, generation, now int64) error {
	tx, err := c.beginOnboardingWrite(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if _, err := c.onboardingWriteRow(ctx, tx, id); err != nil {
		return err
	}
	if err := cancelOnboardingCAS(ctx, tx, id, generation, now); err != nil {
		return err
	}
	return tx.Commit()
}
