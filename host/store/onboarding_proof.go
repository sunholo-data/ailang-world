package store

import (
	"context"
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
