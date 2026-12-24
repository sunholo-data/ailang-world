package store

import "context"

func (c *Credentials) ExpireClaimedOnboarding(ctx context.Context, id string, generation, now int64) error {
	tx, err := c.beginOnboardingWrite(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	row, err := c.onboardingPreEffectRow(ctx, tx, id)
	if err != nil {
		return err
	}
	if row.State != "claimed" || row.Generation != generation || row.ExpiresAt > now {
		return ErrOperatorConflict
	}
	res, err := tx.ExecContext(ctx, `UPDATE onboarding_actions SET state = 'expired', owner = NULL, owner_generation = NULL,
		terminal_at = expires_at, generation = generation + 1
		WHERE id = ? AND state = 'claimed' AND generation = ? AND expires_at <= ?`, id, generation, now)
	if err := operatorChangedOne(res, err); err != nil {
		return err
	}
	return tx.Commit()
}
