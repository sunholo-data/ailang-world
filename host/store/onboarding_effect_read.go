package store

import (
	"context"
	"database/sql"
	"errors"
)

// OnboardingEffectRow is the durable reservation and observation record for one onboarding action.
type OnboardingEffectRow struct {
	Identity     [32]byte
	ActionID     string
	Phase        string
	ReservedAt   int64
	ObservedAt   sql.NullInt64
	Path         string
	StagingIno   sql.NullString
	InstalledIno sql.NullString
	Digest       [32]byte
}

// ReadOnboardingEffect reads the unique effect row for actionID.
// It returns ErrOperatorMissing when no effect exists, and ErrOperatorConflict if the evidence is ambiguous.
func (c *Credentials) ReadOnboardingEffect(ctx context.Context, actionID string) (OnboardingEffectRow, error) {
	if err := c.onboardingAccess(ctx); err != nil {
		return OnboardingEffectRow{}, err
	}
	if actionID == "" {
		return OnboardingEffectRow{}, ErrOperatorInput
	}
	var count int
	if err := c.db.QueryRowContext(ctx, `SELECT count(*) FROM onboarding_effects WHERE action_id = ?`, actionID).Scan(&count); err != nil {
		return OnboardingEffectRow{}, err
	}
	if count == 0 {
		return OnboardingEffectRow{}, ErrOperatorMissing
	}
	if count != 1 {
		return OnboardingEffectRow{}, ErrOperatorConflict
	}
	var row OnboardingEffectRow
	var identity, digest []byte
	err := c.db.QueryRowContext(ctx, `SELECT identity, action_id, phase, reserved_at, observed_at, path, staging_ino, installed_ino, digest
		FROM onboarding_effects WHERE action_id = ?`, actionID).Scan(
		&identity, &row.ActionID, &row.Phase, &row.ReservedAt, &row.ObservedAt, &row.Path, &row.StagingIno, &row.InstalledIno, &digest,
	)
	if errors.Is(err, sql.ErrNoRows) {
		return OnboardingEffectRow{}, ErrOperatorMissing
	}
	if err != nil {
		return OnboardingEffectRow{}, err
	}
	if len(identity) != 32 || len(digest) != 32 {
		return OnboardingEffectRow{}, ErrOperatorConflict
	}
	copy(row.Identity[:], identity)
	copy(row.Digest[:], digest)
	return row, nil
}
