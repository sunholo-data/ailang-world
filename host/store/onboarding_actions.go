package store

import (
	"bytes"
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/binary"
	"errors"
	"fmt"
	"math"
	"regexp"
	"strconv"

	"github.com/sunholo-data/ailang-world/host/approval"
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

var (
	onboardingActionID = regexp.MustCompile(`^oa-[0-9a-f]{32}$`)
	onboardingBasename = regexp.MustCompile(`^[a-z0-9][a-z0-9.-]{0,254}$`)
)

// OnboardingRequest carries the candidate ID, retry key, resolved target and exact draft input.
type OnboardingRequest struct {
	ID, OperationID, Kind, Store string
	DestinationID                approval.OnboardingFileID
	Target                       string
	Input                        []byte
}

// RequestOnboardingDraft records inert work or returns the original action for a matching retry.
func (c *Credentials) RequestOnboardingDraft(ctx context.Context, r OnboardingRequest, now int64) (OnboardingActionRow, error) {
	if err := c.onboardingAccess(ctx); err != nil {
		return OnboardingActionRow{}, err
	}
	if !ValidOperatorOperationID(r.OperationID) ||
		!onboardingActionID.MatchString(r.ID) ||
		r.Kind != approval.OnboardingProfilePropose && r.Kind != approval.OnboardingPresetCreate ||
		r.DestinationID.Ino == 0 ||
		!onboardingBasename.MatchString(r.Target) ||
		c.lock == nil || r.Store != c.lock.dbPath ||
		now <= 0 ||
		now > math.MaxInt64-600 ||
		len(r.Input) == 0 ||
		len(r.Input) > 131072 {
		return OnboardingActionRow{}, ErrOperatorInput
	}
	hash := sha256.New()
	for _, part := range [][]byte{[]byte(r.Kind), []byte(r.Target), r.Input} {
		hash.Write(binary.BigEndian.AppendUint32(nil, uint32(len(part))))
		hash.Write(part)
	}
	sum := hash.Sum(nil)

	tx, err := c.db.BeginTx(ctx, nil)
	if err != nil {
		return OnboardingActionRow{}, err
	}
	defer tx.Rollback()
	if _, err := sweepOnboardingActions(ctx, tx, now); err != nil {
		return OnboardingActionRow{}, err
	}
	row, err := scanOnboardingAction(tx.QueryRowContext(ctx, `SELECT `+onboardingColumns+` FROM onboarding_actions WHERE operation_id = ?`, r.OperationID))
	seen := err == nil
	if !seen && !errors.Is(err, ErrOperatorMissing) {
		return OnboardingActionRow{}, err
	}
	same := bytes.Equal(row.InputDigest, sum[:])
	pending, idBusy, targetBusy := 0, false, false
	dev, ino := strconv.FormatUint(r.DestinationID.Dev, 10), strconv.FormatUint(r.DestinationID.Ino, 10)
	if !seen {
		pending, idBusy, err = onboardingQueueFacts(ctx, tx, c.version, now, r.ID, "")
		if err != nil {
			return OnboardingActionRow{}, err
		}
		if err := tx.QueryRowContext(ctx, `SELECT EXISTS(SELECT 1 FROM onboarding_actions
			WHERE store = ? AND dest_dev = ? AND dest_ino = ? AND basename = ? AND terminal_at IS NULL)`,
			r.Store, dev, ino, r.Target).Scan(&targetBusy); err != nil {
			return OnboardingActionRow{}, err
		}
	}
	switch onboardingQueueDecision(seen, same, idBusy || targetBusy, pending) {
	case "link":
		// Keep the row found by the retry lookup.
	case "conflict":
		return OnboardingActionRow{}, ErrOperatorConflict
	case "capacity":
		return OnboardingActionRow{}, ErrOperatorCapacity
	case "admit":
		row, err = scanOnboardingAction(tx.QueryRowContext(ctx, `INSERT INTO onboarding_actions
			(id, operation_id, kind, store, dest_dev, dest_ino, basename, input, input_digest, created_at, expires_at, state, generation)
			VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, 'draft', 1) RETURNING `+onboardingColumns,
			r.ID, r.OperationID, r.Kind, r.Store, dev, ino, r.Target, r.Input, sum[:], now, now+600))
		if err != nil {
			return OnboardingActionRow{}, err
		}
	default:
		return OnboardingActionRow{}, ErrOperatorConflict
	}
	return row, tx.Commit()
}
