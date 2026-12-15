package approval

// Row 269 Phase 2a (design §2.3, plan decisions 2 and 6): the pure laws of onboarding-action
// confirmation and runner recheck, over the onboarding message, passkeys only. Every check is
// evaluated and recorded in the onboardingJudgement; only OnboardingActionRefusal picks the class. The
// counter (W15 or R2) is recorded as a fact after the assertion steps. No I/O; now is an input.

import (
	"bytes"
	"crypto/sha256"
	"time"
)

// SignedOnboardingAction is a verified onboarding-action confirmation. Its fields are unexported, so
// only ConfirmOnboardingAction and CheckOnboardingAction return one with ok set; the zero value binds nothing.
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

// OnboardingCheckInput is the runner's frozen action, recorded challenge and expiry, clock, stored
// assertion and format, and current approver.
type OnboardingCheckInput struct {
	Action      OnboardingAction
	Challenge   [32]byte
	Expiry, Now int64
	Artifact    []byte
	Format      string
	Approver    Approver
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
	return onboardingProof(j, d, OnboardingCheckInput{Action: in.Action, Challenge: in.Challenge,
		Expiry: in.Admit.ExpiresAt, Now: in.Admit.Now, Artifact: in.Artifact, Format: in.Format, Approver: in.Approver}, true)
}

// CheckOnboardingAction rechecks the runner's frozen action before an effect. It checks expiry (R1),
// the current approver, the assertion, and whether confirmation recorded its counter (R2).
func CheckOnboardingAction(in OnboardingCheckInput) (*SignedOnboardingAction, error) {
	j := onboardingJudgement{}
	in.Action.shape(j)
	if in.Now >= in.Expiry { // R1
		j.fail("admission", "%w", &NotAdmittedError{Verdict: RefuseExpired})
	}
	d, err := onboardingDigest(in.Action)
	if err != nil {
		j.fail("digest", "%w", err)
	}
	return onboardingProof(j, d, in, false)
}

// onboardingDigest is the SHA-256 of a's canonical bytes without Validate: the shape is judged apart.
func onboardingDigest(a OnboardingAction) ([32]byte, error) {
	c, err := CanonicalOnboardingAction(a)
	return sha256.Sum256(c), err
}

// onboardingProof records the format, the approver (P2-P5, P3w, judged at now) and the assertion
// (W1-W14 over the onboarding message hash). The assertion needs the approver's passkey; without one
// the approver is already refused. W15 checks the counter advances (0/0 is exempt). R2 checks the
// stored counter is at or past the assertion's counter.
func onboardingProof(j onboardingJudgement, d [32]byte, in OnboardingCheckInput, confirm bool) (*SignedOnboardingAction, error) {
	if in.Format != FormatWebAuthn {
		j.fail("format", "%w: %q", ErrVerbFormat, in.Format)
	}
	if err := checkApprover(AdmitInput{Now: in.Now}, in.Approver, FormatWebAuthn); err != nil {
		j.fail("approver", "%w", err)
	}
	var count uint32
	p := in.Approver.Passkey
	if p != nil {
		h, hErr := OnboardingActionMessageHash(d, in.Challenge, in.Expiry)
		ad, err := assertionSteps(in.Artifact, in.Approver, h, hErr)
		count = ad.SignCount
		switch {
		case err != nil:
			j.fail("assertion", "%w", err)
		case confirm && (ad.SignCount != 0 || p.SignCount != 0) && ad.SignCount <= p.SignCount: // W15
			j.fail("counter", "%w: enrolled %d, this assertion %d", ErrSignCountRegression, p.SignCount, ad.SignCount)
		case !confirm && ad.SignCount > p.SignCount: // R2
			j.fail("counter", "%w: enrolled %d, this assertion %d", ErrOperatorCounter, p.SignCount, ad.SignCount)
		}
	}
	if err := j.verdict(in.Action.Kind); err != nil {
		return nil, err
	}
	return &SignedOnboardingAction{ok: true, digest: d, challenge: in.Challenge, expiry: in.Expiry,
		name: in.Approver.Name, format: FormatWebAuthn, credentialID: bytes.Clone(p.CredentialID), signCount: count}, nil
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
