package authority

// Row 269 S2c8 (S2c8a): the read-only onboarding confirmation judge, beside the operator judges, on a
// read-only handle with judge.go's step names. It takes no approver: it reads the enrolled passkey the
// assertion names from ro (passkeyApprover), so the law judges the store's key, enrolment, revocation and
// counter, never a caller's. It writes nothing. HTTP crossings are S2e; S3 rechecks before each effect.

import (
	"context"
	"crypto/sha256"
	"errors"

	"github.com/sunholo-data/ailang-world/host/approval"
	"github.com/sunholo-data/ailang-world/host/store"
)

// JudgeOnboardingAction judges a requested onboarding row: the stored envelope strictly decoded, the
// passkey assertion's enrolled approver on ro, then approval.ConfirmOnboardingAction. It returns the
// proof or a *JudgeError, and never a proof with an error.
func JudgeOnboardingAction(ctx context.Context, ro *store.Credentials, row store.OnboardingActionRow, raw []byte, now int64) (*approval.SignedOnboardingAction, error) {
	if len(row.Digest.V) != 32 || len(row.Challenge.V) != 32 {
		return nil, &JudgeError{Step: JudgeStepRequest, Err: errors.New("authority: the onboarding row's digest or challenge is not 32 bytes")}
	}
	action, err := approval.DecodeOnboardingAction(row.Envelope.V)
	if err != nil {
		return nil, &JudgeError{Step: JudgeStepRequest, Err: err}
	}
	resp, err := approval.ParseAssertionResponse(raw)
	if err != nil {
		return nil, &JudgeError{Step: JudgeStepParse, Err: err}
	}
	a, err := passkeyApprover(ctx, ro, resp)
	if err != nil {
		return nil, err
	}
	s, err := approval.ConfirmOnboardingAction(approval.OnboardingConfirmInput{Action: action,
		Admit: approval.AdmitInput{
			Now:          now,
			CreatedAt:    row.CreatedAt,
			ExpiresAt:    row.ExpiresAt,
			Consumed:     row.State != "requested",
			StoredDigest: [32]byte(row.Digest.V),
			BytesDigest:  sha256.Sum256(row.Envelope.V),
		}, Challenge: [32]byte(row.Challenge.V), Artifact: raw, Format: approval.FormatWebAuthn, Approver: a})
	if err != nil {
		return nil, &JudgeError{
			Step: JudgeStepLaw,
			Err:  err,
		}
	}
	return s, nil
}
