package store

import (
	"context"
	"database/sql"
	"strconv"
)

// OnboardingEffectRow carries the durable effect reservation and receipt fields for an onboarding action.
type OnboardingEffectRow struct {
	Identity        []byte
	ActionID, Phase string
	Path            string
	Digest          []byte
	ReservedAt      int64
	ObservedAt      sql.NullInt64
	StagingIno      uint64
	HasStagingIno   bool
	InstalledIno    uint64
	HasInstalledIno bool
}

func parseCanonicalPositiveInode(s string) (uint64, bool) {
	if s == "" || s[0] == '0' {
		return 0, false
	}
	v, err := strconv.ParseUint(s, 10, 64)
	return v, err == nil && v > 0 && strconv.FormatUint(v, 10) == s
}

// ReadOnboardingEffect reads the recorded effect reservation or receipt for actionID without modifying the store.
func (c *Credentials) ReadOnboardingEffect(ctx context.Context, actionID string) (OnboardingEffectRow, int, error) {
	if err := c.onboardingAccess(ctx); err != nil {
		return OnboardingEffectRow{}, 0, err
	}
	if !onboardingActionID.MatchString(actionID) {
		return OnboardingEffectRow{}, 0, ErrOperatorInput
	}
	var count int
	if err := c.db.QueryRowContext(ctx, `SELECT count(*) FROM onboarding_effects WHERE action_id = ?`, actionID).Scan(&count); err != nil {
		return OnboardingEffectRow{}, 0, err
	}
	if count == 0 {
		return OnboardingEffectRow{}, 0, nil
	}
	if count != 1 {
		return OnboardingEffectRow{}, count, ErrOperatorConflict
	}
	var row OnboardingEffectRow
	var staging, installed sql.NullString
	err := c.db.QueryRowContext(ctx, `SELECT identity, action_id, phase, path, digest, reserved_at, observed_at, staging_ino, installed_ino
		FROM onboarding_effects WHERE action_id = ?`, actionID).
		Scan(&row.Identity, &row.ActionID, &row.Phase, &row.Path, &row.Digest, &row.ReservedAt, &row.ObservedAt, &staging, &installed)
	if err != nil {
		return OnboardingEffectRow{}, count, err
	}
	if staging.Valid {
		ino, ok := parseCanonicalPositiveInode(staging.String)
		if !ok {
			return OnboardingEffectRow{}, count, ErrOperatorConflict
		}
		row.StagingIno, row.HasStagingIno = ino, true
	}
	if installed.Valid {
		ino, ok := parseCanonicalPositiveInode(installed.String)
		if !ok {
			return OnboardingEffectRow{}, count, ErrOperatorConflict
		}
		row.InstalledIno, row.HasInstalledIno = ino, true
	}
	return row, 1, nil
}
