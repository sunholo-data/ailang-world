package store

import "context"

func (c *Credentials) CancelClaimedOnboarding(ctx context.Context, id string, generation, now int64) error {
	tx, err := c.beginOnboardingWrite(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	row, err := c.onboardingPreEffectRow(ctx, tx, id)
	if err != nil {
		return err
	}
	switch {
	case now < row.CreatedAt:
		return ErrOperatorInput
	case row.State == "expired" || (row.State == "claimed" && row.ExpiresAt <= now):
		return ErrOperatorExpired
	case row.State != "claimed" || row.Generation != generation:
		return ErrOperatorConflict
	}
	res, err := tx.ExecContext(ctx, `UPDATE onboarding_actions SET state = 'cancelled', owner = NULL, owner_generation = NULL,
		terminal_at = ?, generation = generation + 1
		WHERE id = ? AND state = 'claimed' AND generation = ? AND created_at <= ? AND expires_at > ?`, now, id, generation, now, now)
	if err := operatorChangedOne(res, err); err != nil {
		return err
	}
	return tx.Commit()
}
