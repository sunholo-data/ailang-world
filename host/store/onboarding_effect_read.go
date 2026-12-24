package store

import (
	"bytes"
	"context"
	"database/sql"
	"errors"
	"path/filepath"
	"strconv"
)

// OnboardingEffectRow carries the durable effect reservation or observation for an onboarding action.
type OnboardingEffectRow struct {
	ActionID, Phase, Path string
	Identity, Digest      [32]byte
	ReservedAt            int64
	ObservedAt            sql.NullInt64
	StagingIno            uint64
	HasStagingIno         bool
	InstalledIno          uint64
	HasInstalledIno       bool
}

func parseCanonicalPositiveUint64(raw sql.NullString) (uint64, bool, error) {
	if !raw.Valid {
		return 0, false, nil
	}
	v, err := strconv.ParseUint(raw.String, 10, 64)
	if err != nil || v == 0 || strconv.FormatUint(v, 10) != raw.String {
		return 0, false, ErrOperatorConflict
	}
	return v, true, nil
}

// ReadOnboardingEffect reads the single bound effect record for id. It returns ok == false before reservation,
// and ErrOperatorConflict when durable effect evidence is missing after reservation or inconsistent.
func (c *Credentials) ReadOnboardingEffect(ctx context.Context, id string) (OnboardingEffectRow, bool, error) {
	if err := c.onboardingAccess(ctx); err != nil {
		return OnboardingEffectRow{}, false, err
	}
	tx, err := c.db.BeginTx(ctx, &sql.TxOptions{ReadOnly: true})
	if err != nil {
		return OnboardingEffectRow{}, false, err
	}
	defer tx.Rollback()
	row, err := scanOnboardingAction(tx.QueryRowContext(ctx, `SELECT `+onboardingColumns+` FROM onboarding_actions WHERE id = ?`, id))
	if err != nil {
		return OnboardingEffectRow{}, false, err
	}
	var count int
	if err := tx.QueryRowContext(ctx, `SELECT count(*) FROM onboarding_effects WHERE action_id = ?`, id).Scan(&count); err != nil {
		return OnboardingEffectRow{}, false, err
	}
	if count == 0 {
		if row.State == "running" || row.State == "uncertain" || row.State == "succeeded" {
			return OnboardingEffectRow{}, false, ErrOperatorConflict
		}
		return OnboardingEffectRow{}, false, nil
	}
	if count != 1 || len(row.Digest.V) != 32 {
		return OnboardingEffectRow{}, false, ErrOperatorConflict
	}
	a, fileHash, err := onboardingBinding(row)
	if err != nil {
		return OnboardingEffectRow{}, false, ErrOperatorConflict
	}
	identity := onboardingEffectID([32]byte(row.Digest.V))
	e, _, err := readOnboardingEffect(ctx, tx, row.ID, identity)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return OnboardingEffectRow{}, false, ErrOperatorConflict
		}
		return OnboardingEffectRow{}, false, err
	}
	stagingIno, hasStage, sErr := parseCanonicalPositiveUint64(e.staging)
	installedIno, hasInst, iErr := parseCanonicalPositiveUint64(e.installed)
	if sErr != nil || iErr != nil || e.path != filepath.Join(a.Destination, a.Target) ||
		!bytes.Equal(e.digest, fileHash[:]) || e.reserved < row.ConfirmedAt.Int64 ||
		(e.phase == "reserved" && (e.observed.Valid || hasInst)) ||
		(e.phase == "observed" && (!e.observed.Valid || !hasStage || !hasInst || installedIno != stagingIno || e.observed.Int64 < e.reserved)) ||
		(e.phase != "reserved" && e.phase != "observed") {
		return OnboardingEffectRow{}, false, ErrOperatorConflict
	}
	return OnboardingEffectRow{
		ActionID: row.ID, Phase: e.phase, Path: e.path, Identity: identity, Digest: fileHash,
		ReservedAt: e.reserved, ObservedAt: e.observed,
		StagingIno: stagingIno, HasStagingIno: hasStage, InstalledIno: installedIno, HasInstalledIno: hasInst,
	}, true, nil
}
