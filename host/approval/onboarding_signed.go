package approval

// Row 269 Phase 2a S2a6 (design §2.3, plan decisions 2 and 6): the pure law of an onboarding-action
// confirmation, operator_signed.go's shape over the onboarding message, passkeys only. Every check is
// evaluated and recorded in the onboardingJudgement; only OnboardingActionRefusal picks the class. The
// counter (W15) and the accessors land in S2a7. No I/O; now is an input.

import (
	"bytes"
	"crypto/sha256"
	"time"
)

// SignedOnboardingAction is a verified onboarding-action confirmation. Its fields are unexported, so
// only ConfirmOnboardingAction returns one with ok set; the zero value binds nothing.
type SignedOnboardingAction struct {
	ok                bool
	digest, challenge [32]byte
	expiry            int64
	name, format      string
	credentialID      []byte
	signCount         uint32
}

// OnboardingConfirmInput is what ConfirmOnboardingAction judges: the stored action (strictly decoded),
// the row's admission input (StoredDigest is the row's digest column, BytesDigest the SHA-256 of its
// stored bytes), its challenge, the passkey assertion, its format and the enrolled approver it names.
type OnboardingConfirmInput struct {
	Action    OnboardingAction
	Admit     AdmitInput
	Challenge [32]byte
	Artifact  []byte
	Format    string // FormatWebAuthn; SSH and typed are refused
	Approver  Approver
}

// ConfirmOnboardingAction is the onboarding confirmation law: the action's shape, admission (P1), the
// row's digest, the lifetime (at most OnboardingActionLifetime), then the proof. Each is recorded
// whatever the others say, and the bound law picks the class.
func ConfirmOnboardingAction(in OnboardingConfirmInput) (*SignedOnboardingAction, error) {
	j := onboardingJudgement{}
	in.Action.shape(j)
	if v := Admit(in.Admit); v != Admitted {
		j.fail("admission", "%w", &NotAdmittedError{Verdict: v})
	}
	d, err := onboardingDigest(in.Action)
	if err != nil || in.Admit.StoredDigest != d {
		j.fail("digest", "%w", &BindingError{Field: "digest"})
	}
	if in.Admit.ExpiresAt-in.Admit.CreatedAt > int64(OnboardingActionLifetime/time.Second) {
		j.fail("lifetime", "%w", ErrOperatorLifetime)
	}
	ad := onboardingProof(j, d, in)
	if err := j.verdict(in.Action.Kind); err != nil {
		return nil, err
	}
	p := in.Approver.Passkey
	return &SignedOnboardingAction{ok: true, digest: d, challenge: in.Challenge, expiry: in.Admit.ExpiresAt,
		name: in.Approver.Name, format: FormatWebAuthn, credentialID: bytes.Clone(p.CredentialID), signCount: ad.SignCount}, nil
}

// onboardingDigest is the SHA-256 of a's canonical bytes without Validate: the shape is judged apart.
func onboardingDigest(a OnboardingAction) ([32]byte, error) {
	c, err := CanonicalOnboardingAction(a)
	return sha256.Sum256(c), err
}

// onboardingProof records the format, the approver (P2-P5, P3w, judged at now) and the assertion
// (W1-W14 over the onboarding message hash). The assertion needs the approver's passkey; without one
// the approver is already refused. W15 (the counter) is S2a7's.
func onboardingProof(j onboardingJudgement, d [32]byte, in OnboardingConfirmInput) AuthData {
	if in.Format != FormatWebAuthn {
		j.fail("format", "%w: %q", ErrVerbFormat, in.Format)
	}
	if err := checkApprover(AdmitInput{Now: in.Admit.Now}, in.Approver, FormatWebAuthn); err != nil {
		j.fail("approver", "%w", err)
	}
	if in.Approver.Passkey == nil {
		return AuthData{}
	}
	h, hErr := OnboardingActionMessageHash(d, in.Challenge, in.Admit.ExpiresAt)
	ad, err := assertionSteps(in.Artifact, in.Approver, h, hErr)
	if err != nil {
		j.fail("assertion", "%w", err)
	}
	return ad
}
