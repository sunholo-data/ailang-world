package store

import (
	"bytes"
	"context"
	"crypto/sha256"
	"errors"
	"path/filepath"

	"github.com/sunholo-data/ailang-world/host/approval"
)

func onboardingBinding(row OnboardingActionRow) (approval.OnboardingAction, [32]byte, error) {
	a, err := decodeOnboardingFreeze(row.Envelope.V, row.Artifact.V)
	digest := sha256.Sum256(row.Envelope.V)
	if err != nil || matchOnboardingFreeze(a, row, false) != nil ||
		a.Kind != approval.OnboardingProfilePropose || !bytes.Equal(row.Digest.V, digest[:]) ||
		len(row.Challenge.V) != 32 || !row.ConfirmedAt.Valid || !row.Assertion.Valid ||
		len(row.Assertion.V) == 0 || !row.ApprovedBy.Valid || row.ApprovedBy.String == "" || row.ExpiresAt <= 0 {
		return approval.OnboardingAction{}, [32]byte{}, ErrOperatorInput
	}
	return a, sha256.Sum256(row.Artifact.V), nil
}

func onboardingEffectID(digest [32]byte) [32]byte {
	return sha256.Sum256(append([]byte("world/onboarding-effect/v1\x00"), digest[:]...))
}

// ReserveOnboarding durably reserves the single publication before any filesystem effect.
func (c *Credentials) ReserveOnboarding(ctx context.Context, cas OperatorCAS, o OperatorOwner, proof *approval.SignedOnboardingAction, now int64) error {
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
	if err != nil || now < 0 || now < row.ConfirmedAt.Int64 {
		return ErrOperatorInput
	}
	if !bytes.Equal(row.Digest.V, cas.Digest[:]) {
		return ErrOperatorConflict
	}
	_, counter, ok := proof.PasskeyUse()
	proofOK := ok && counter != 0 && proof.Binds(a, [32]byte(row.Challenge.V), row.ExpiresAt) == nil &&
		proof.ApprovedBy() == row.ApprovedBy.String
	runnerErr := onboardingRunner(ctx, tx, o, a, now)
	if runnerErr != nil && !errors.Is(runnerErr, ErrOperatorRunner) {
		return runnerErr
	}
	var effectCount int
	if err := tx.QueryRowContext(ctx, `SELECT count(*) FROM onboarding_effects WHERE action_id = ?`, row.ID).Scan(&effectCount); err != nil {
		return err
	}
	switch onboardingInstallRefusal(true, proofOK, runnerErr == nil, effectCount == 0, now, row.ExpiresAt) {
	case "proof":
		return approval.ErrNotVerified
	case "expired":
		return ErrOperatorExpired
	case "identity":
		return ErrOperatorRunner
	case "":
	default:
		return ErrOperatorConflict
	}
	res, err := tx.ExecContext(ctx, `UPDATE onboarding_actions SET state = 'running', generation = generation + 1
		WHERE id = ? AND state = 'claimed' AND generation = ? AND digest = ? AND owner = ? AND owner_generation = ?
		AND confirmed_at <= ? AND expires_at > ?`, cas.ID, cas.Generation, cas.Digest[:], o.Nonce, o.Generation, now, now)
	if err := operatorChangedOne(res, err); err != nil {
		return err
	}
	identity := onboardingEffectID(cas.Digest)
	res, err = tx.ExecContext(ctx, `INSERT INTO onboarding_effects
		(identity, action_id, phase, reserved_at, path, digest) VALUES (?, ?, 'reserved', ?, ?, ?)`,
		identity[:], row.ID, now, filepath.Join(a.Destination, a.Target), fileHash[:])
	if err := operatorChangedOne(res, err); err != nil {
		return err
	}
	return tx.Commit()
}
