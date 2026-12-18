package store

import (
	"context"
	"database/sql"
)

func confirmOnboardingCAS(ctx context.Context, tx *sql.Tx, cas OnboardingActionRow, raw []byte, by string, now int64) error {
	res, err := tx.ExecContext(ctx, `UPDATE onboarding_actions SET state = 'confirmed', assertion = ?, approved_by = ?, confirmed_at = ?
		WHERE id = ? AND state = 'requested' AND generation = ? AND digest = ? AND created_at <= ? AND expires_at > ?`,
		raw, by, now, cas.ID, cas.Generation, cas.Digest.V, now, now)
	return operatorChangedOne(res, err)
}
