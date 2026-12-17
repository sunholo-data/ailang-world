package store

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
)

const onboardingColumns = `id, operation_id, kind, store, dest_dev, dest_ino, basename, input, input_digest,
	created_at, expires_at, generation, state, envelope, digest, challenge, artifact, assertion,
	approved_by, confirmed_at, owner, owner_generation, terminal_at`

// OnboardingActionRow carries the durable action, including nullable review and execution fields.
type OnboardingActionRow struct {
	ID, OperationID, Kind, Store, DestDev, DestIno, Basename, State string
	Input, InputDigest                                              []byte
	CreatedAt, ExpiresAt, Generation                                int64
	Envelope, Digest, Challenge, Artifact, Assertion                sql.Null[[]byte]
	ApprovedBy, Owner                                               sql.NullString
	ConfirmedAt, OwnerGeneration, TerminalAt                        sql.NullInt64
}

func (c *Credentials) onboardingAccess(ctx context.Context) error {
	if err := requireDeadline(ctx); err != nil {
		return err
	}
	if c.version < onboardingVersion {
		return &OlderCredentialsStoreError{Path: c.display, Version: c.version, Need: onboardingVersion, Feature: "onboarding actions"}
	}
	return nil
}

func scanOnboardingAction(row *sql.Row) (a OnboardingActionRow, err error) {
	err = row.Scan(&a.ID, &a.OperationID, &a.Kind, &a.Store, &a.DestDev, &a.DestIno, &a.Basename,
		&a.Input, &a.InputDigest, &a.CreatedAt, &a.ExpiresAt, &a.Generation, &a.State, &a.Envelope,
		&a.Digest, &a.Challenge, &a.Artifact, &a.Assertion, &a.ApprovedBy, &a.ConfirmedAt, &a.Owner,
		&a.OwnerGeneration, &a.TerminalAt)
	if errors.Is(err, sql.ErrNoRows) {
		err = ErrOperatorMissing
	}
	return a, err
}

// ReadOnboardingAction reads an action and projects pending expiry without changing the store.
func (c *Credentials) ReadOnboardingAction(ctx context.Context, id string, now int64) (OnboardingActionRow, error) {
	if err := c.onboardingAccess(ctx); err != nil {
		return OnboardingActionRow{}, err
	}
	row, err := scanOnboardingAction(c.db.QueryRowContext(ctx, `SELECT `+onboardingColumns+` FROM onboarding_actions WHERE id = ?`, id))
	if err == nil && onboardingExpired(row.State, row.ExpiresAt, now) {
		row.State, row.TerminalAt = "expired", sql.NullInt64{Int64: row.ExpiresAt, Valid: true}
	}
	return row, err
}

const onboardingDueIDs = `SELECT id FROM onboarding_actions
	WHERE state IN ('draft','requested','confirmed')
	AND expires_at <= ?`

func sweepOnboardingActions(ctx context.Context, tx *sql.Tx, now int64) (int, error) {
	rows, err := tx.QueryContext(ctx, onboardingDueIDs, now)
	if err != nil {
		return 0, err
	}
	defer rows.Close()
	var ids []string
	for rows.Next() {
		var id string
		if err := rows.Scan(&id); err != nil {
			return 0, err
		}
		ids = append(ids, id)
	}
	if err := errors.Join(rows.Err(), rows.Close()); err != nil {
		return 0, err
	}

	for _, id := range ids {
		result, err := tx.ExecContext(ctx, `UPDATE onboarding_actions SET state = 'expired', terminal_at = expires_at
			WHERE id = ? AND state IN ('draft','requested','confirmed')
			AND expires_at <= ?`, id, now)
		if err := operatorChangedOne(result, err); err != nil {
			return 0, fmt.Errorf("expire onboarding action %q: %w", id, err)
		}
	}
	return len(ids), nil
}
