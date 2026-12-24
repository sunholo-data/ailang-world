package store

import (
	"context"

	"github.com/sunholo-data/ailang-world/host/approval"
)

func (c *Credentials) FailOnboarding(ctx context.Context, id string, generation int64, runner OperatorOwner, now int64) error {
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
	case row.Kind != approval.OnboardingProfilePropose || now < row.CreatedAt || (row.State == "draft" && runner != (OperatorOwner{})):
		return ErrOperatorInput
	case row.State == "expired" || ((row.State == "draft" || row.State == "claimed") && row.ExpiresAt <= now):
		return ErrOperatorExpired
	case (row.State != "draft" && row.State != "claimed") || row.Generation != generation:
		return ErrOperatorConflict
	case row.State == "claimed" && (runner.Nonce == "" || runner.Generation <= 0 || row.Owner.String != runner.Nonce || row.OwnerGeneration.Int64 != runner.Generation):
		return ErrOperatorRunner
	}
	res, err := tx.ExecContext(ctx, `UPDATE onboarding_actions SET state = 'failed', owner = NULL, owner_generation = NULL,
		terminal_at = ?, generation = generation + 1
		WHERE id = ? AND kind = ? AND state IN ('draft','claimed') AND generation = ? AND created_at <= ? AND expires_at > ?`,
		now, id, approval.OnboardingProfilePropose, generation, now, now)
	if err := operatorChangedOne(res, err); err != nil {
		return err
	}
	return tx.Commit()
}
