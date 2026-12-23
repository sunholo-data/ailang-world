package store

import (
	"bytes"
	"context"
	"database/sql"
	"errors"
	"path/filepath"
	"strconv"

	"github.com/sunholo-data/ailang-world/host/approval"
)

type onboardingEffect struct {
	phase, path        string
	digest             []byte
	reserved           int64
	observed           sql.NullInt64
	staging, installed sql.NullString
}

func readOnboardingEffect(ctx context.Context, tx *sql.Tx, id string, identity [32]byte) (e onboardingEffect, count int, err error) {
	if err = tx.QueryRowContext(ctx, `SELECT count(*) FROM onboarding_effects WHERE action_id = ?`, id).Scan(&count); err != nil {
		return
	}
	err = tx.QueryRowContext(ctx, `SELECT phase, path, digest, reserved_at, observed_at, staging_ino, installed_ino
		FROM onboarding_effects WHERE action_id = ? AND identity = ?`, id, identity[:]).
		Scan(&e.phase, &e.path, &e.digest, &e.reserved, &e.observed, &e.staging, &e.installed)
	if errors.Is(err, sql.ErrNoRows) {
		err = ErrOperatorConflict
	}
	return
}

func (e onboardingEffect) bound(a approval.OnboardingAction, fileHash [32]byte, confirmed, now int64) bool {
	return e.phase == "reserved" && e.path == filepath.Join(a.Destination, a.Target) &&
		bytes.Equal(e.digest, fileHash[:]) && !e.observed.Valid && !e.installed.Valid &&
		confirmed <= e.reserved && e.reserved <= now
}

// StageOnboarding pins the private staging inode once, before publication.
func (c *Credentials) StageOnboarding(ctx context.Context, cas OperatorCAS, o OperatorOwner, ino uint64, now int64) error {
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
	if err != nil || ino == 0 || now < 0 || now < row.ConfirmedAt.Int64 {
		return ErrOperatorInput
	}
	if row.State != "running" || row.Generation != cas.Generation || !bytes.Equal(row.Digest.V, cas.Digest[:]) ||
		row.Owner.String != o.Nonce || row.OwnerGeneration.Int64 != o.Generation {
		return ErrOperatorConflict
	}
	if now >= row.ExpiresAt {
		return ErrOperatorExpired
	}
	if err := onboardingRunner(ctx, tx, o, a, now); err != nil {
		return err
	}
	identity := onboardingEffectID(cas.Digest)
	e, count, err := readOnboardingEffect(ctx, tx, row.ID, identity)
	if err != nil {
		return err
	}
	if count != 1 || !e.bound(a, fileHash, row.ConfirmedAt.Int64, now) {
		return ErrOperatorConflict
	}
	res, err := tx.ExecContext(ctx, `UPDATE onboarding_effects SET staging_ino = ?
		WHERE action_id = ? AND identity = ? AND phase = 'reserved' AND staging_ino IS NULL`,
		strconv.FormatUint(ino, 10), row.ID, identity[:])
	if err := operatorChangedOne(res, err); err != nil {
		return err
	}
	return tx.Commit()
}

// UncertainOnboarding preserves a reserved action for observation, even after expiry.
func (c *Credentials) UncertainOnboarding(ctx context.Context, cas OperatorCAS, o OperatorOwner) error {
	tx, err := c.beginOnboardingWrite(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if _, err := c.onboardingWriteRow(ctx, tx, cas.ID); err != nil {
		return err
	}
	res, err := tx.ExecContext(ctx, `UPDATE onboarding_actions SET state = 'uncertain', generation = generation + 1
		WHERE id = ? AND state = 'running' AND generation = ? AND digest = ? AND owner = ? AND owner_generation = ?`,
		cas.ID, cas.Generation, cas.Digest[:], o.Nonce, o.Generation)
	if err := operatorChangedOne(res, err); err != nil {
		return err
	}
	return tx.Commit()
}
