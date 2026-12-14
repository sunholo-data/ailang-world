package approval

// Row 269 Phase 2a S2a6 (design §2.3, plan decisions 2 and 6): the pure law of an onboarding-action
// confirmation, operator_signed.go's shape over the onboarding message, passkeys only. Every check is
// evaluated and recorded in the onboardingJudgement; only OnboardingActionRefusal picks the class. The
// counter (W15) is recorded as a fact after the assertion steps. No I/O; now is an input.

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
// the approver is already refused. W15: a confirmation must advance the counter (0/0 is exempt).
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
	} else if p := in.Approver.Passkey; (ad.SignCount != 0 || p.SignCount != 0) && ad.SignCount <= p.SignCount { // W15
		j.fail("counter", "%w: enrolled %d, this assertion %d", ErrSignCountRegression, p.SignCount, ad.SignCount)
	}
	return ad
}

// Binds reports whether s is a verified confirmation of exactly this action, challenge and expiry.
func (s *SignedOnboardingAction) Binds(a OnboardingAction, challenge [32]byte, expiry int64) error {
	if s == nil || !s.ok {
		return ErrNotVerified
	}
	d, err := OnboardingSignatureDigest(a)
	switch {
	case err != nil:
		return err
	case s.digest != d:
		return &BindingError{Field: "digest"}
	case s.challenge != challenge:
		return &BindingError{Field: "challenge"}
	case s.expiry != expiry:
		return &BindingError{Field: "expiry"}
	}
	return nil
}

// ApprovedBy is format ":" name ("webauthn:mark-mac"); "" unless verified.
func (s *SignedOnboardingAction) ApprovedBy() string {
	if s == nil || !s.ok {
		return ""
	}
	return s.format + ":" + s.name
}

// PasskeyUse is the credential ID (a copy) and the assertion's counter a confirmation CAS binds; ok
// only for a verified webauthn confirmation.
func (s *SignedOnboardingAction) PasskeyUse() (credentialID []byte, signCount uint32, ok bool) {
	if s == nil || !s.ok || s.format != FormatWebAuthn {
		return nil, 0, false
	}
	return bytes.Clone(s.credentialID), s.signCount, true
}
