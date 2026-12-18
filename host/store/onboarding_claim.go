package store

import (
	"context"
	"crypto/sha256"
	"database/sql"

	"github.com/sunholo-data/ailang-world/host/approval"
)

func claimOnboardingCAS(ctx context.Context, tx *sql.Tx, cas OperatorCAS, runner OperatorOwner, now int64) error {
	res, err := tx.ExecContext(ctx, `UPDATE onboarding_actions SET state = 'claimed', owner = ?, owner_generation = ?, generation = generation + 1
		WHERE id = ? AND state = 'confirmed' AND generation = ? AND digest = ? AND confirmed_at <= ? AND expires_at > ?`,
		runner.Nonce, runner.Generation, cas.ID, cas.Generation, cas.Digest[:], now, now)
	return operatorChangedOne(res, err)
}

// ClaimOnboarding claims a confirmed action for the runner whose heartbeat is current, in one transaction.
// A due or swept action is refused before readiness, and a claimed action is never reclaimed.
func (c *Credentials) ClaimOnboarding(ctx context.Context, cas OperatorCAS, runner OperatorOwner, now int64) error {
	tx, err := c.beginOnboardingWrite(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	row, err := c.onboardingWriteRow(ctx, tx, cas.ID)
	if err != nil {
		return err
	}
	if row.State == "expired" {
		return ErrOperatorExpired
	}
	if onboardingExpired(row.State, row.ExpiresAt, now) {
		return ErrOperatorExpired
	}
	if row.State != "confirmed" {
		return ErrOperatorConflict
	}
	a, err := approval.DecodeOnboardingAction(row.Envelope.V)
	if err != nil {
		return err
	}
	if sha256.Sum256(row.Envelope.V) != cas.Digest {
		return ErrOperatorConflict
	}
	if err := onboardingRunner(ctx, tx, runner, a, now); err != nil {
		return err
	}
	if err := claimOnboardingCAS(ctx, tx, cas, runner, now); err != nil {
		return err
	}
	return tx.Commit()
}
