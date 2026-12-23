package store

import (
	"bytes"
	"context"
	"crypto/sha256"
	"strconv"

	"github.com/sunholo-data/ailang-world/host/approval"
)

// ObserveOnboarding records an already observed publication under the runner's exclusive lock.
// It never renews authority to dispatch, including when the action is uncertain or expired.
func (c *Credentials) ObserveOnboarding(ctx context.Context, cas OperatorCAS, o OperatorOwner, installed approval.OnboardingFileID, data []byte, now int64) error {
	tx, err := c.beginOnboardingWrite(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	row, err := c.onboardingWriteRow(ctx, tx, cas.ID)
	if err != nil {
		return err
	}
	a, fileHash, err := onboardingBinding(row)
	if err != nil {
		return err
	}
	identity := onboardingEffectID([32]byte(row.Digest.V))
	e, count, err := readOnboardingEffect(ctx, tx, row.ID, identity)
	if err != nil {
		return err
	}
	bound := e.bound(a, fileHash, row.ConfirmedAt.Int64, now)
	installedIno := strconv.FormatUint(installed.Ino, 10)
	inode := installed.Dev == a.DestinationID.Dev && installed.Ino > 0 && e.staging.Valid && e.staging.String == installedIno
	exact := len(data) <= 65536 && bytes.Equal(data, row.Artifact.V) && sha256.Sum256(data) == fileHash
	if !onboardingReceiptMatches(count, bound, inode, exact) {
		return ErrOperatorConflict
	}
	res, err := tx.ExecContext(ctx, `UPDATE onboarding_effects SET phase = 'observed', installed_ino = ?, observed_at = ?
		WHERE identity = ? AND action_id = ? AND phase = 'reserved'`, installedIno, now, identity[:], row.ID)
	if err := operatorChangedOne(res, err); err != nil {
		return err
	}
	res, err = tx.ExecContext(ctx, `UPDATE onboarding_actions SET state = 'succeeded', owner = NULL, owner_generation = NULL,
		terminal_at = ?, generation = generation + 1
		WHERE id = ? AND state IN ('running','uncertain') AND generation = ? AND digest = ? AND owner = ? AND owner_generation = ?`,
		now, cas.ID, cas.Generation, cas.Digest[:], o.Nonce, o.Generation)
	if err := operatorChangedOne(res, err); err != nil {
		return err
	}
	return tx.Commit()
}
