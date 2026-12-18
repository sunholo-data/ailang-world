package store

import (
	"bytes"
	"context"
	"crypto/sha256"
	"database/sql"
	"errors"

	"github.com/sunholo-data/ailang-world/host/approval"
)

// onboardingApprover reads the enrollment named by the assertion on the caller's transaction.
// The returned facts include revoked keys so the proof law can judge their eligibility.
func onboardingApprover(ctx context.Context, tx *sql.Tx, raw []byte) (approval.Approver, error) {
	if len(raw) > approval.MaxPasskeyResponseBytes {
		return approval.Approver{}, ErrOperatorInput
	}
	resp, err := approval.ParseAssertionResponse(raw)
	if err != nil {
		return approval.Approver{}, err
	}
	const query = `SELECT a.name, a.format, a.public_key, a.enrolled_at, a.last_used_at, a.revoked_at, ` + passkeyColumns +
		` FROM approvers a JOIN webauthn_credentials w ON w.name = a.name WHERE w.credential_id = ?`
	var name, format string
	var pub []byte
	var enrolled int64
	var used, revoked sql.NullInt64
	row := tx.QueryRowContext(ctx, query, resp.RawID)
	p, err := scanPasskey(row.Scan, &name, &format, &pub, &enrolled, &used, &revoked)
	if errors.Is(err, sql.ErrNoRows) {
		return approval.Approver{}, ErrApproverUnknown
	}
	if err != nil {
		return approval.Approver{}, err
	}
	key, err := approval.ParseStoredCOSEKey(pub)
	if err != nil {
		return approval.Approver{}, err
	}
	return approval.Approver{Name: name, Format: format, EnrolledAt: enrolled, LastUsedAt: used.Int64, RevokedAt: revoked.Int64,
		Passkey: &approval.Passkey{RPID: p.RPID, Origin: p.Origin, CredentialID: p.CredentialID, Key: key,
			BackupEligible: p.BackupEligible, SignCount: uint32(p.SignCount)}}, nil
}

// onboardingVerification binds the verified assertion to its enrollment and transaction.
type onboardingVerification struct {
	signed *approval.SignedOnboardingAction
	ap     approval.Approver
	hash   [32]byte
	tx     *sql.Tx
}

func verifyOnboarding(ctx context.Context, tx *sql.Tx, row OnboardingActionRow, raw []byte, now int64) (onboardingVerification, error) {
	a, err := approval.DecodeOnboardingAction(row.Envelope.V)
	if err != nil {
		return onboardingVerification{}, err
	}
	ap, err := onboardingApprover(ctx, tx, raw)
	if err != nil {
		return onboardingVerification{}, err
	}
	signed, err := approval.ConfirmOnboardingAction(approval.OnboardingConfirmInput{
		Action: a, Admit: approval.AdmitInput{Now: now, CreatedAt: row.CreatedAt, ExpiresAt: row.ExpiresAt,
			StoredDigest: [32]byte(row.Digest.V), BytesDigest: sha256.Sum256(row.Envelope.V)},
		Challenge: [32]byte(row.Challenge.V), Artifact: raw, Format: approval.FormatWebAuthn, Approver: ap,
	})
	if err != nil {
		return onboardingVerification{}, err
	}
	return onboardingVerification{signed: signed, ap: ap, hash: sha256.Sum256(raw), tx: tx}, nil
}

func consumeOnboarding(ctx context.Context, tx *sql.Tx, proof onboardingVerification, row OnboardingActionRow, raw []byte, now int64) (string, error) {
	if proof.tx != tx {
		return "", approval.ErrNotVerified
	}
	a, err := decodeOnboardingFreeze(row.Envelope.V, row.Artifact.V)
	if err != nil {
		return "", err
	}
	if err := matchOnboardingFreeze(a, row, false); err != nil {
		return "", err
	}
	if sha256.Sum256(raw) != proof.hash {
		return "", approval.ErrNotVerified
	}
	signed, ap := proof.signed, proof.ap
	id, count, ok := signed.PasskeyUse()
	if !ok {
		return "", approval.ErrNotVerified
	}
	if count == 0 {
		return "", ErrSignCountRegression
	}
	if err := signed.Binds(a, [32]byte(row.Challenge.V), row.ExpiresAt); err != nil {
		return "", err
	}
	if !bytes.Equal(id, ap.Passkey.CredentialID) {
		return "", approval.ErrNotVerified
	}
	use := ApproverUse{Name: ap.Name, Format: ap.Format, PublicKey: ap.Passkey.Key.Canonical()}
	if err := useApprover(ctx, tx, use, now); err != nil {
		return "", err
	}
	useKey := PasskeyUse{CredentialID: id, SignCount: int64(count)}
	if err := usePasskey(ctx, tx, ap.Name, useKey); err != nil {
		return "", err
	}
	return signed.ApprovedBy(), nil
}
