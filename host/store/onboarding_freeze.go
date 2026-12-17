package store

import (
	"bytes"
	"context"
	"crypto/sha256"
	"database/sql"
	"fmt"
	"strconv"

	"github.com/sunholo-data/ailang-world/host/approval"
)

var (
	errFreezeSize = fmt.Errorf("%w: onboarding file must contain 1 to 65536 bytes", ErrOperatorInput)
	errFreezeLF   = fmt.Errorf("%w: onboarding file must end in LF", ErrOperatorInput)
	errFreezeTag  = fmt.Errorf("%w: onboarding file SHA-256 mismatch", ErrOperatorInput)
)

func decodeOnboardingFreeze(raw, file []byte) (approval.OnboardingAction, error) {
	a, err := approval.DecodeOnboardingAction(raw)
	if err != nil {
		return approval.OnboardingAction{}, fmt.Errorf("%w: %w", ErrOperatorInput, err)
	}
	if len(file) == 0 || len(file) > 65536 {
		return approval.OnboardingAction{}, errFreezeSize
	}
	if !bytes.HasSuffix(file, []byte{10}) {
		trailing := len(file) - (bytes.LastIndexByte(file, 10) + 1)
		return approval.OnboardingAction{}, fmt.Errorf("%w (trailing byte count %d)", errFreezeLF, trailing)
	}
	tag := fmt.Sprintf("sha256:%x", sha256.Sum256(file))
	if a.Artifact != tag {
		return approval.OnboardingAction{}, fmt.Errorf("%w: %s", errFreezeTag, tag)
	}
	return a, nil
}

func matchOnboardingFreeze(a approval.OnboardingAction, row OnboardingActionRow, stale bool) error {
	current := !(a.ID != row.ID || a.Kind != row.Kind || a.Store != row.Store ||
		strconv.FormatUint(a.DestinationID.Dev, 10) != row.DestDev ||
		strconv.FormatUint(a.DestinationID.Ino, 10) != row.DestIno || a.Target != row.Basename)
	// Earlier facts are clear for this inert comparison after decode.
	class := approval.OnboardingActionRefusal(approval.OnboardingFacts{
		SchemaOK: true, StringsOK: true, IDOK: true, Kind: a.Kind,
		BindingOK: true, PathsOK: true, ArtifactOK: true, IntentOK: true, ReviewOK: true, TooLarge: false,
		PasskeyOK: true, Admitted: true, DigestBound: true, LifetimeOK: true,
		ApproverOK: true, AssertionOK: true, CounterOK: true,
		IdentityCurrent: current, ConflictFree: !stale,
	})
	switch class {
	case "":
		return nil
	case "conflict":
		return &approval.OnboardingRefusalError{Class: class, Err: ErrOperatorConflict}
	default:
		return &approval.OnboardingRefusalError{Class: class, Err: ErrOperatorInput}
	}
}

// Freeze a draft into a requested action with the exact review bytes.
func (c *Credentials) FreezeOnboardingDraft(ctx context.Context, id string, generation int64, inputDigest [32]byte, raw, file []byte, challenge [32]byte, now int64) (OnboardingActionRow, error) {
	if err := c.onboardingAccess(ctx); err != nil {
		return OnboardingActionRow{}, err
	}
	if c.lock == nil {
		return OnboardingActionRow{}, ErrOperatorInput
	}
	a, err := decodeOnboardingFreeze(raw, file)
	if err != nil {
		return OnboardingActionRow{}, err
	}
	digest := sha256.Sum256(raw)
	tx, err := c.db.BeginTx(ctx, nil)
	if err != nil {
		return OnboardingActionRow{}, err
	}
	defer tx.Rollback()
	const lookup = `SELECT ` + onboardingColumns + ` FROM onboarding_actions WHERE id = ?`
	row, err := scanOnboardingAction(tx.QueryRowContext(ctx, lookup, id))
	if err != nil {
		return OnboardingActionRow{}, err
	}
	if row.Store != c.lock.dbPath {
		return OnboardingActionRow{}, ErrOperatorInput
	}
	if row.State == "expired" {
		return OnboardingActionRow{}, ErrOperatorExpired
	}
	stale := row.State != "draft" || row.Generation != generation || !bytes.Equal(row.InputDigest, inputDigest[:])
	if err := matchOnboardingFreeze(a, row, stale); err != nil {
		return OnboardingActionRow{}, err
	}
	if now < row.CreatedAt {
		return OnboardingActionRow{}, ErrOperatorInput
	}
	if now >= row.ExpiresAt {
		return OnboardingActionRow{}, ErrOperatorExpired
	}
	if err := freezeOnboardingCAS(ctx, tx, id, generation, inputDigest, raw, digest, challenge, file, now); err != nil {
		return OnboardingActionRow{}, err
	}
	row, err = scanOnboardingAction(tx.QueryRowContext(ctx, lookup, id))
	if err != nil {
		return OnboardingActionRow{}, err
	}
	return row, tx.Commit()
}

func freezeOnboardingCAS(ctx context.Context, tx *sql.Tx, id string, generation int64, inputDigest [32]byte, raw []byte, digest, challenge [32]byte, file []byte, now int64) error {
	res, err := tx.ExecContext(ctx, `UPDATE onboarding_actions
		SET state = 'requested', envelope = ?, digest = ?, challenge = ?, artifact = ?, generation = generation + 1
		WHERE id = ? AND state = 'draft' AND generation = ? AND input_digest = ? AND expires_at > ? AND created_at <= ?`,
		raw, digest[:], challenge[:], file, id, generation, inputDigest[:], now, now)
	return operatorChangedOne(res, err)
}
