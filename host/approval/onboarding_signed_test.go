package approval_test

// Row 269 Phase 2a S2a6 (design §2.3, §5 O03): the onboarding confirmation law, every refusal broken
// from a valid fixture on exactly one fact and asserted by its class and its cause.

import (
	"errors"
	"testing"

	"github.com/sunholo-data/ailang-world/host/approval"
	"github.com/sunholo-data/ailang-world/host/approval/approvaltest"
)

var (
	obPasskey = approvaltest.NewPasskey(approval.AlgEdDSA, 84)
	obC       = [32]byte{0x6f, 0x6e}
)

const obCreated, obExp, obNow = int64(1000), int64(1600), int64(1010)

// obAssert is obPasskey's assertion (counter count) of action a's message: challenge obC, expiry exp.
func obAssert(t *testing.T, a approval.OnboardingAction, exp int64, count uint32, e ...approvaltest.Edit) []byte {
	t.Helper()
	d, err := approval.OnboardingSignatureDigest(a)
	if err != nil {
		t.Fatal(err)
	}
	h, err := approval.OnboardingActionMessageHash(d, obC, exp)
	if err != nil {
		t.Fatal(err)
	}
	return obPasskey.Assert(paOrigin, paRPID, h, count, e...)
}

// obIn is a valid confirmation of the kind's action by mark-mac (stored counter 1, assertion 2),
// created 1000, expiring 1600, now 1010.
func obIn(t *testing.T, kind string) approval.OnboardingConfirmInput {
	t.Helper()
	a := obAction(kind)
	d, err := approval.OnboardingSignatureDigest(a)
	if err != nil {
		t.Fatal(err)
	}
	return approval.OnboardingConfirmInput{Action: a, Challenge: obC, Format: approval.FormatWebAuthn,
		Admit:    approval.AdmitInput{Now: obNow, CreatedAt: obCreated, ExpiresAt: obExp, StoredDigest: d, BytesDigest: d},
		Artifact: obAssert(t, a, obExp, 2), Approver: paApprover(t, obPasskey)}
}

// obRefused wants a confirmation refused with the law's class, its cause (an admission verdict when
// want is a *NotAdmittedError; skipped when nil) and no proof.
func obRefused(t *testing.T, name string, in approval.OnboardingConfirmInput, class string, want error) {
	t.Helper()
	s, err := approval.ConfirmOnboardingAction(in)
	var na, wna *approval.NotAdmittedError
	ok := want == nil || errors.Is(err, want)
	if errors.As(want, &wna) {
		ok = errors.As(err, &na) && na.Verdict == wna.Verdict
	}
	if s != nil || obClass(t, err) != class || !ok {
		t.Errorf("%s: %v, %v; want class %q cause %v and no proof", name, s, err, class, want)
	}
}

func obConfirm(t *testing.T) {
	otherBytes := [32]byte{0x62}
	admit := func(v approval.Verdict) error { return &approval.NotAdmittedError{Verdict: v} }
	// resign re-signs the row's own expiry, so a lifetime row breaks nothing but the lifetime.
	resign := func(t *testing.T, in *approval.OnboardingConfirmInput, exp int64) {
		in.Admit.ExpiresAt, in.Artifact = exp, obAssert(t, in.Action, exp, 2)
	}
	type edit = func(*testing.T, *approval.OnboardingConfirmInput)
	for _, kind := range []string{approval.OnboardingProfilePropose, approval.OnboardingPresetCreate} {
		otherKind := approval.OnboardingPresetCreate
		if kind == otherKind {
			otherKind = approval.OnboardingProfilePropose
		}
		other, _ := approval.OnboardingSignatureDigest(obAction(otherKind))
		if s, err := approval.ConfirmOnboardingAction(obIn(t, kind)); s == nil || err != nil {
			t.Errorf("%s accepted control: %v", kind, err)
		}
		for _, r := range []struct {
			name, class string
			want        error
			edit        edit
		}{
			{"ssh format", "format", approval.ErrVerbFormat, func(_ *testing.T, in *approval.OnboardingConfirmInput) { in.Format = approval.FormatSSH }},
			{"typed format", "format", approval.ErrVerbFormat, func(_ *testing.T, in *approval.OnboardingConfirmInput) { in.Format = "typed" }},
			{"consumed", "admission", admit(approval.RefuseConsumed), func(_ *testing.T, in *approval.OnboardingConfirmInput) { in.Admit.Consumed = true }},
			{"clock behind the row", "admission", admit(approval.RefuseClockBehind), func(_ *testing.T, in *approval.OnboardingConfirmInput) { in.Admit.Now = obCreated - 1 }},
			{"expiry equals now", "admission", admit(approval.RefuseExpired), func(_ *testing.T, in *approval.OnboardingConfirmInput) { in.Admit.Now = obExp }},
			{"expired", "admission", admit(approval.RefuseExpired), func(_ *testing.T, in *approval.OnboardingConfirmInput) { in.Admit.Now = obExp + 1 }},
			{"stored bytes differ", "admission", admit(approval.RefuseDigestMismatch), func(_ *testing.T, in *approval.OnboardingConfirmInput) { in.Admit.BytesDigest[0] ^= 1 }},
			{"the row's digest is another action's", "digest", nil, func(_ *testing.T, in *approval.OnboardingConfirmInput) {
				in.Admit.StoredDigest, in.Admit.BytesDigest = other, other
			}},
			{"the row stores other bytes", "digest", nil, func(_ *testing.T, in *approval.OnboardingConfirmInput) {
				in.Admit.StoredDigest, in.Admit.BytesDigest = otherBytes, otherBytes
			}},
			{"a 601 s lifetime", "lifetime", approval.ErrOperatorLifetime, func(t *testing.T, in *approval.OnboardingConfirmInput) { resign(t, in, obCreated+601) }},
			{"revoked", "approver", approval.ErrApproverRevoked, func(_ *testing.T, in *approval.OnboardingConfirmInput) { in.Approver.RevokedAt = 950 }},
			{"enrolled after now", "approver", approval.ErrApproverClockBehind, func(_ *testing.T, in *approval.OnboardingConfirmInput) { in.Approver.EnrolledAt = obNow + 1 }},
			{"an ssh approver", "approver", approval.ErrApproverNotPasskey, func(_ *testing.T, in *approval.OnboardingConfirmInput) { in.Approver.Format = approval.FormatSSH }},
			{"no enrolled passkey", "approver", approval.ErrApproverNotPasskey, func(_ *testing.T, in *approval.OnboardingConfirmInput) { in.Approver.Passkey = nil }},
			{"a bad approver name", "approver", approval.ErrApproverName, func(_ *testing.T, in *approval.OnboardingConfirmInput) { in.Approver.Name = "Mark Mac" }},
			{"no proof", "assertion", approval.ErrPasskeyResponse, func(_ *testing.T, in *approval.OnboardingConfirmInput) { in.Artifact = nil }},
			{"a malformed assertion", "assertion", approval.ErrPasskeyResponse, func(_ *testing.T, in *approval.OnboardingConfirmInput) { in.Artifact = []byte("{}") }},
			{"an SSHSIG", "assertion", approval.ErrPasskeyResponse, func(_ *testing.T, in *approval.OnboardingConfirmInput) {
				in.Artifact = approvaltest.NewSigner(85).Sign(approval.OperatorActionNamespace, []byte("m"))
			}},
			{"forged", "assertion", approval.ErrBadSignature, func(t *testing.T, in *approval.OnboardingConfirmInput) {
				in.Artifact = obAssert(t, in.Action, obExp, 2, approvaltest.Edit{BadSignature: true})
			}},
			{"unknown credential", "assertion", approval.ErrCredentialIDMismatch, func(t *testing.T, in *approval.OnboardingConfirmInput) {
				in.Artifact = obAssert(t, in.Action, obExp, 2, approvaltest.Edit{RawID: []byte("another-credential")})
			}},
			{"another challenge", "assertion", approval.ErrChallenge, func(_ *testing.T, in *approval.OnboardingConfirmInput) { in.Challenge[0] ^= 1 }},
			{"another expiry", "assertion", approval.ErrChallenge, func(t *testing.T, in *approval.OnboardingConfirmInput) {
				in.Artifact = obAssert(t, in.Action, obExp+1, 2)
			}},
		} {
			in := obIn(t, kind)
			r.edit(t, &in)
			obRefused(t, kind+" "+r.name, in, r.class, r.want)
		}
		in := obIn(t, kind)
		resign(t, &in, obCreated+600) // the boundary: 600 accepted, 601 refused (above)
		if s, err := approval.ConfirmOnboardingAction(in); s == nil || err != nil {
			t.Errorf("%s a 600 s lifetime: %v", kind, err)
		}
	}
}
