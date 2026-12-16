package approval_test

// Row 269 Phase 2a S2a6 (design §2.3, §5 O03): the onboarding confirmation law, every refusal broken
// from a valid fixture on exactly one fact and asserted by its class and its cause.

import (
	"bytes"
	"crypto/sha256"
	"errors"
	"strings"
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

// obRewrite edits the action, then restores a consistent row (its own digest, its own assertion) so
// only the facts the edit breaks fail.
func obRewrite(t *testing.T, in *approval.OnboardingConfirmInput, e obEdit) {
	t.Helper()
	e(&in.Action)
	c, err := approval.CanonicalOnboardingAction(in.Action)
	if err != nil {
		t.Fatal(err)
	}
	d := sha256.Sum256(c)
	h, err := approval.OnboardingActionMessageHash(d, obC, in.Admit.ExpiresAt)
	if err != nil {
		t.Fatal(err)
	}
	in.Admit.StoredDigest, in.Admit.BytesDigest, in.Artifact = d, d, obPasskey.Assert(paOrigin, paRPID, h, 2)
}

func obConfirm(t *testing.T) {
	otherBytes := [32]byte{0x62}
	admit := func(v approval.Verdict) error { return &approval.NotAdmittedError{Verdict: v} }
	// resign re-signs the row's own expiry, so a lifetime row breaks nothing but the lifetime.
	resign := func(t *testing.T, in *approval.OnboardingConfirmInput, exp int64) {
		in.Admit.ExpiresAt, in.Artifact = exp, obAssert(t, in.Action, exp, 2)
	}
	type edit = func(*testing.T, *approval.OnboardingConfirmInput)
	// count re-signs with the assertion counter n over the enrolled counter stored.
	count := func(stored, n uint32) edit {
		return func(t *testing.T, in *approval.OnboardingConfirmInput) {
			in.Approver.Passkey.SignCount, in.Artifact = stored, obAssert(t, in.Action, obExp, n)
		}
	}
	// assert signs the valid message at origin and rpID with the Edit e.
	assert := func(origin, rpID string, e approvaltest.Edit) edit {
		return func(_ *testing.T, in *approval.OnboardingConfirmInput) {
			h, _ := approval.OnboardingActionMessageHash(in.Admit.StoredDigest, obC, obExp)
			in.Artifact = obPasskey.Assert(origin, rpID, h, 2, e)
		}
	}
	forged := func(t *testing.T, in *approval.OnboardingConfirmInput) {
		in.Artifact = obAssert(t, in.Action, obExp, 2, approvaltest.Edit{BadSignature: true})
	}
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
			{"counter replay", "counter", approval.ErrSignCountRegression, count(2, 2)},
			{"counter behind", "counter", approval.ErrSignCountRegression, count(5, 2)},
			{"counter reset to zero", "counter", approval.ErrSignCountRegression, count(5, 0)},
			{"no UV", "assertion", approval.ErrUserVerification, assert(paOrigin, paRPID, approvaltest.Edit{Clear: 0x04})},
			{"no UP", "assertion", approval.ErrUserPresence, assert(paOrigin, paRPID, approvaltest.Edit{Clear: 0x01})},
			{"another RP id", "assertion", approval.ErrRPIDHash, assert(paOrigin, "evil.ts.net", approvaltest.Edit{})},
			{"another origin", "assertion", approval.ErrOriginMismatch, assert("https://x.ts.net:8444", paRPID, approvaltest.Edit{})},
			{"cross-origin", "assertion", approval.ErrCrossOrigin, assert(paOrigin, paRPID, approvaltest.Edit{CrossOrigin: true})},
			{"a registration", "assertion", approval.ErrClientDataType, assert(paOrigin, paRPID, approvaltest.Edit{Type: "webauthn.create"})},
			{"a profile-activate action", "kind", nil, func(t *testing.T, in *approval.OnboardingConfirmInput) {
				obRewrite(t, in, func(a *approval.OnboardingAction) { a.Kind = "profile-activate" })
			}},
			{"a v0 schema", "schema", nil, func(t *testing.T, in *approval.OnboardingConfirmInput) {
				obRewrite(t, in, func(a *approval.OnboardingAction) { a.Schema = "world/onboarding-action/v0" })
			}},
			{"precedence: shape before admission", "review", nil, func(t *testing.T, in *approval.OnboardingConfirmInput) {
				obRewrite(t, in, func(a *approval.OnboardingAction) { a.Review = "" })
				in.Admit.Consumed = true
			}},
			{"precedence: format before assertion", "format", approval.ErrVerbFormat, func(t *testing.T, in *approval.OnboardingConfirmInput) {
				in.Format = approval.FormatSSH
				forged(t, in)
			}},
			{"precedence: admission before digest", "admission", admit(approval.RefuseConsumed), func(_ *testing.T, in *approval.OnboardingConfirmInput) {
				in.Admit.Consumed, in.Admit.StoredDigest, in.Admit.BytesDigest = true, otherBytes, otherBytes
			}},
			{"precedence: approver before assertion", "approver", approval.ErrApproverRevoked, func(t *testing.T, in *approval.OnboardingConfirmInput) {
				in.Approver.RevokedAt = 950
				forged(t, in)
			}},
		} {
			in := obIn(t, kind)
			r.edit(t, &in)
			obRefused(t, kind+" "+r.name, in, r.class, r.want)
		}
		// accepted: the lifetime boundary (600 accepted, 601 refused above) and below it, a counter that
		// advances (zero/zero is exempt), an approver enrolled at now.
		for name, e := range map[string]edit{"a 600 s lifetime": func(t *testing.T, in *approval.OnboardingConfirmInput) { resign(t, in, obCreated+600) },
			"a 300 s lifetime":   func(t *testing.T, in *approval.OnboardingConfirmInput) { resign(t, in, obCreated+300) },
			"enrolled at now":    func(_ *testing.T, in *approval.OnboardingConfirmInput) { in.Approver.EnrolledAt = obNow },
			"counter 1 then 2":   count(1, 2),
			"counter 0 then 0":   count(0, 0),
			"counter 0 then 1":   count(0, 1),
			"counter 7 then 300": count(7, 300)} {
			in := obIn(t, kind)
			e(t, &in)
			if s, err := approval.ConfirmOnboardingAction(in); s == nil || err != nil {
				t.Errorf("%s %s: %v", kind, name, err)
			}
		}
		obAccessors(t, kind)
	}
}

// obAccessors: the accepted control's Binds, ApprovedBy and PasskeyUse, and the unverified zero values.
func obAccessors(t *testing.T, kind string) {
	s, err := approval.ConfirmOnboardingAction(obIn(t, kind))
	if err != nil {
		t.Fatal(err)
	}
	a := obAction(kind)
	if err := s.Binds(a, obC, obExp); err != nil {
		t.Errorf("%s Binds its own action: %v", kind, err)
	}
	otherKind := obAction(approval.OnboardingPresetCreate)
	if kind == approval.OnboardingPresetCreate {
		otherKind = obAction(approval.OnboardingProfilePropose)
	}
	c2 := obC
	c2[0] ^= 1
	for _, r := range []struct {
		name, field string
		a           approval.OnboardingAction
		c           [32]byte
		exp         int64
	}{{"another digest", "digest", otherKind, obC, obExp}, {"another challenge", "challenge", a, c2, obExp}, {"another expiry", "expiry", a, obC, obExp + 1}} {
		var be *approval.BindingError
		if err := s.Binds(r.a, r.c, r.exp); !errors.As(err, &be) || be.Field != r.field {
			t.Errorf("%s Binds %s: %v", kind, r.name, err)
		}
	}
	if got := s.ApprovedBy(); got != "webauthn:mark-mac" {
		t.Errorf("%s ApprovedBy %q", kind, got)
	}
	if err := s.Binds(approval.OnboardingAction{}, obC, obExp); obClass(t, err) != "schema" {
		t.Errorf("%s Binds an invalid action: %v", kind, err)
	}
	in := obIn(t, kind)
	in.Approver.Name = "mark-air"
	if s, err := approval.ConfirmOnboardingAction(in); err != nil || s.ApprovedBy() != "webauthn:mark-air" {
		t.Errorf("%s ApprovedBy another approver: %v", kind, err)
	}
	cid, n, ok := s.PasskeyUse()
	if want := obPasskey.CredentialID(); !ok || n != 2 || !bytes.Equal(cid, want) {
		t.Fatalf("%s PasskeyUse %x %d %v", kind, cid, n, ok)
	}
	cid[0] ^= 0xff
	if again, _, _ := s.PasskeyUse(); !bytes.Equal(again, obPasskey.CredentialID()) {
		t.Errorf("%s PasskeyUse hands out the proof's own credential ID", kind)
	}
	cf := obIn(t, kind)
	s2, _ := approval.ConfirmOnboardingAction(cf)
	cf.Approver.Passkey.CredentialID[0] ^= 0xff
	if cid, _, _ := s2.PasskeyUse(); !bytes.Equal(cid, obPasskey.CredentialID()) {
		t.Errorf("%s proof aliases the input credential ID", kind)
	}
	for _, z := range []*approval.SignedOnboardingAction{nil, {}} {
		if _, _, ok := z.PasskeyUse(); z.Binds(a, obC, obExp) != approval.ErrNotVerified || z.ApprovedBy() != "" || ok {
			t.Errorf("%s an unverified proof binds or approves", kind)
		}
	}
}

func obCrossKind(t *testing.T) {
	assert := func(hash func([32]byte, [32]byte, int64) ([32]byte, error), d, c [32]byte, exp int64, key *approvaltest.Passkey) []byte {
		h, err := hash(d, c, exp)
		if err != nil {
			t.Fatal(err)
		}
		return key.Assert(paOrigin, paRPID, h, 2)
	}
	for name, hash := range map[string]func([32]byte, [32]byte, int64) ([32]byte, error){
		"V4 operator": approval.OperatorActionMessageHash,
		"A3 mint":     approval.MessageHash,
		"V3 verb":     approval.VerbMessageHash,
	} {
		in := obIn(t, approval.OnboardingProfilePropose)
		in.Artifact = assert(hash, in.Admit.StoredDigest, obC, obExp, obPasskey)
		obRefused(t, name+" assertion", in, "assertion", approval.ErrChallenge)
	}
	op := opIn(t, approval.FormatWebAuthn)
	op.Artifact = assert(approval.OnboardingActionMessageHash, op.Admit.StoredDigest, op.Challenge, op.Admit.ExpiresAt, opPasskey)
	if s, err := approval.ConfirmOperatorAction(op); s != nil || !errors.Is(err, approval.ErrChallenge) {
		t.Errorf("V4 confirm of an onboarding assertion: %v, %v", s, err)
	}
	mint := paInput(t, obPasskey)
	mint.Response = assert(approval.OnboardingActionMessageHash, mint.Admit.StoredDigest, mint.Challenge, mint.Admit.ExpiresAt, obPasskey)
	if s, err := approval.ApproveByAssertion(mint); s != nil || !errors.Is(err, approval.ErrChallenge) {
		t.Errorf("mint judge of an onboarding assertion: %v, %v", s, err)
	}
}

func obBinding(t *testing.T) {
	for name, edit := range map[string]obEdit{
		"id": func(a *approval.OnboardingAction) { a.ID = "oa-" + strings.Repeat("f", 32) },
		"kind": func(a *approval.OnboardingAction) {
			preset := obAction(approval.OnboardingPresetCreate)
			a.Kind, a.Target, a.Profile, a.Preset = preset.Kind, preset.Target, nil, preset.Preset
		},
		"store":              func(a *approval.OnboardingAction) { a.Store = "/o/credentials.db" },
		"service domain":     func(a *approval.OnboardingAction) { a.Service.Domain = "gui/502" },
		"service label":      func(a *approval.OnboardingAction) { a.Service.Label += "x" },
		"service record":     func(a *approval.OnboardingAction) { a.Service.Record = obSHA("0") },
		"service plist":      func(a *approval.OnboardingAction) { a.Service.Plist = obSHA("0") },
		"service build":      func(a *approval.OnboardingAction) { a.Service.Build = obSHA("0") },
		"service address":    func(a *approval.OnboardingAction) { a.Service.Address = "127.0.0.1:1" },
		"policy":             func(a *approval.OnboardingAction) { a.Policy = obSHA("0") },
		"checkout":           func(a *approval.OnboardingAction) { a.Checkout = "/r/other" },
		"checkout chain":     func(a *approval.OnboardingAction) { a.CheckoutChain[1].Ino++ },
		"destination":        func(a *approval.OnboardingAction) { a.Destination = "/p/other" },
		"destination id":     func(a *approval.OnboardingAction) { a.DestinationID.Ino++ },
		"target":             func(a *approval.OnboardingAction) { a.Target, a.Profile.Project = "fx-two.proposed.json", "fx-two" },
		"profile root":       func(a *approval.OnboardingAction) { a.Profile.Root = "sub" },
		"profile toolchains": func(a *approval.OnboardingAction) { a.Profile.Toolchains = a.Profile.Toolchains[:1] },
		"review":             func(a *approval.OnboardingAction) { a.Review += "!" },
		"preset intent mode": func(a *approval.OnboardingAction) { a.Preset.Mode = "interactive" },
		"preset intent base": func(a *approval.OnboardingAction) { a.Preset.Base = "dev" },
	} {
		kind := approval.OnboardingProfilePropose
		if strings.HasPrefix(name, "preset intent") {
			kind = approval.OnboardingPresetCreate
		}
		in := obIn(t, kind)
		edit(&in.Action)
		// Keep the row consistent with the edited action and retain the original assertion.
		d, err := approval.OnboardingSignatureDigest(in.Action)
		if err != nil {
			t.Fatalf("another %s: %v", name, err)
		}
		in.Admit.StoredDigest, in.Admit.BytesDigest = d, d
		obRefused(t, "another "+name, in, "assertion", approval.ErrChallenge)
	}
}

func obCheckIn(in approval.OnboardingConfirmInput) approval.OnboardingCheckInput {
	p := *in.Approver.Passkey
	p.SignCount = 2 // The confirmation recorded the assertion's counter.
	in.Approver.Passkey = &p
	return approval.OnboardingCheckInput{Action: in.Action, Challenge: in.Challenge, Expiry: in.Admit.ExpiresAt,
		Now: in.Admit.Now, Artifact: in.Artifact, Format: in.Format, Approver: in.Approver}
}

func obRecheck(t *testing.T) {
	const kind = approval.OnboardingProfilePropose
	for _, row := range []struct {
		name, class string
		cause       error
		edit        func(*approval.OnboardingCheckInput)
	}{
		{"now at expiry", "admission", nil, func(in *approval.OnboardingCheckInput) { in.Now = in.Expiry }},
		{"revoked since", "approver", approval.ErrApproverRevoked, func(in *approval.OnboardingCheckInput) { in.Approver.RevokedAt = obNow + 1 }},
		{"a counter the confirmation never recorded", "counter", approval.ErrOperatorCounter, func(in *approval.OnboardingCheckInput) { in.Approver.Passkey.SignCount = 1 }},
		{"ssh format", "format", approval.ErrVerbFormat, func(in *approval.OnboardingCheckInput) { in.Format = approval.FormatSSH }},
		{"another frozen action", "assertion", approval.ErrChallenge, func(in *approval.OnboardingCheckInput) { in.Action.Review += "!" }},
		{"an invalid frozen action", "review", nil, func(in *approval.OnboardingCheckInput) {
			invalid := obIn(t, kind)
			obRewrite(t, &invalid, func(a *approval.OnboardingAction) { a.Review = "" })
			in.Action, in.Artifact = invalid.Action, invalid.Artifact
		}},
	} {
		in := obCheckIn(obIn(t, kind))
		in.Now = obExp - 1
		row.edit(&in)
		s, err := approval.CheckOnboardingAction(in)
		if s != nil || obClass(t, err) != row.class || row.cause != nil && !errors.Is(err, row.cause) {
			t.Errorf("recheck %s: %v, %v; want class %q cause %v and no proof", row.name, s, err, row.class, row.cause)
		}
	}
	in := obCheckIn(obIn(t, kind))
	in.Approver.EnrolledAt = obCreated + 1
	if s, err := approval.CheckOnboardingAction(in); err != nil || s.Binds(in.Action, obC, obExp) != nil {
		t.Errorf("recheck approver enrolled after creation: %v", err)
	}
	in = obCheckIn(obIn(t, kind))
	in.Now, in.Approver.EnrolledAt = obExp-1, obExp
	if s, err := approval.CheckOnboardingAction(in); s != nil || obClass(t, err) != "approver" || !errors.Is(err, approval.ErrApproverClockBehind) {
		t.Errorf("recheck approver enrolled after now: %v %v", s, err)
	}
	in = obCheckIn(obIn(t, kind))
	in.Expiry = obCreated + 3600
	in.Artifact = obAssert(t, in.Action, in.Expiry, 2)
	if s, err := approval.CheckOnboardingAction(in); err != nil || s.Binds(in.Action, obC, in.Expiry) != nil {
		t.Errorf("recheck refused an unexpired recorded expiry: %v", err)
	}
}

func obSilent(t *testing.T) {
	in := obIn(t, approval.OnboardingProfilePropose)
	check := obCheckIn(in)
	if got := silent(t, func() {
		_, _ = approval.ConfirmOnboardingAction(in)
		_, _ = approval.CheckOnboardingAction(check)
		in.Format, check.Format = approval.FormatSSH, approval.FormatSSH
		_, _ = approval.ConfirmOnboardingAction(in)
		_, _ = approval.CheckOnboardingAction(check)
	}); got != "" {
		t.Errorf("an onboarding entry point wrote %q", got)
	}
}
