package authority

import (
	"bytes"
	"crypto/sha256"
	"errors"
	"fmt"
	"path/filepath"
	"strings"
	"testing"

	"github.com/sunholo-data/ailang-world/host/approval"
	"github.com/sunholo-data/ailang-world/host/approval/approvaltest"
	"github.com/sunholo-data/ailang-world/host/store"
)

type obRig struct {
	ro     *store.Credentials
	row    store.OnboardingActionRow
	action approval.OnboardingAction
}

// obOpen is a requested onboarding action of kind (multi-line review) frozen on a jgRig store, read on a
// read-only handle. cancel cancels it at its frozen generation before the handle opens; each pre then runs
// on the writer, with the frozen row, before it does.
func obOpen(t *testing.T, kind string, cancel bool, pre ...func(path string, w *store.Credentials, frozen store.OnboardingActionRow)) obRig {
	t.Helper()
	path, _ := jgRig(t)
	path, err := filepath.EvalSymlinks(path) // the store's own path: a request's Store is its resolved dbPath
	if err != nil {
		t.Fatal(err)
	}
	ctx := boundedTestContext(t)
	w, err := store.OpenCredentials(path)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = w.Close() }()
	tag := func(s string) string { return fmt.Sprintf("sha256:%x", sha256.Sum256([]byte(s))) }
	req := store.OnboardingRequest{ID: "oa-" + strings.Repeat("a", 32), OperationID: strings.Repeat("b", 32), Kind: kind, Store: path,
		DestinationID: approval.OnboardingFileID{Dev: 1 << 63, Ino: 1<<63 + 1}, Input: []byte("{}\n")}
	file, challenge := []byte("{\"rendered\":true}\n"), sha256.Sum256([]byte("challenge"))
	a := approval.OnboardingAction{Schema: approval.OnboardingActionSchema, ID: req.ID, Kind: kind, Store: path,
		Service: approval.OnboardingService{Domain: "gui/501", Label: "dev.ailang.world", Address: "127.0.0.1:7644",
			Record: tag("record"), Plist: tag("plist"), Build: tag("build")},
		Policy: tag("policy"), Checkout: "/repo/demo", CheckoutChain: []approval.OnboardingFileID{{Dev: 1, Ino: 2}, {Dev: 1, Ino: 3}},
		DestinationID: req.DestinationID, Artifact: fmt.Sprintf("sha256:%x", sha256.Sum256(file))}
	if kind == approval.OnboardingProfilePropose {
		req.Target, a.Destination, a.Review = "demo.proposed.json", "/config/profiles", "Save profile proposal demo\nunder /config/profiles"
		a.Profile = &approval.OnboardingProfileIntent{Project: "demo", Root: ".", Toolchains: []string{tag("toolchain")}}
	} else {
		req.Target, a.Destination, a.Review = "demo.json", "/config/presets", "Create preset demo\nfrom main"
		a.Preset = &approval.OnboardingPresetIntent{Checkout: a.Checkout, Name: "demo", Base: "main", BaseOID: strings.Repeat("f", 40),
			Remote: "origin", RemoteURL: tag("remote"), Agent: "codex", Mode: "headless", SeTools: true, Profile: "active",
			ProfileSHA: tag("profile"), HealthStartedAt: 900, HealthBuild: a.Service.Build}
	}
	a.Target = req.Target
	env, err := approval.CanonicalOnboardingAction(a)
	if err != nil {
		t.Fatalf("setup: canonical: %v", err)
	}
	draft, err := w.RequestOnboardingDraft(ctx, req, 1000)
	if err != nil {
		t.Fatalf("setup: request: %v", err)
	}
	row, err := w.FreezeOnboardingDraft(ctx, req.ID, draft.Generation, [32]byte(draft.InputDigest), env, file, challenge, 1001)
	if err != nil {
		t.Fatalf("setup: freeze: %v", err)
	}
	if cancel {
		if err := w.CancelOnboarding(ctx, req.ID, row.Generation, 1005); err != nil {
			t.Fatalf("setup: cancel: %v", err)
		}
	}
	for _, p := range pre {
		p(path, w, row)
	}
	ro, err := store.OpenCredentialsReadOnly(path)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = ro.Close() })
	if row, err = ro.ReadOnboardingAction(ctx, req.ID, 1002); err != nil || len(row.Digest.V) != 32 {
		t.Fatalf("setup: read: %+v, %v", row, err)
	}
	return obRig{ro: ro, row: row, action: a}
}

// obSQL is a pre that runs stmt on the store.
func obSQL(t *testing.T, stmt string) func(string, *store.Credentials, store.OnboardingActionRow) {
	return func(path string, _ *store.Credentials, _ store.OnboardingActionRow) { jgExec(t, path, stmt) }
}

// obAssert is pk's assertion at count over the domain hash of the row's envelope digest, challenge and expiry.
func obAssert(t *testing.T, row store.OnboardingActionRow, pk *approvaltest.Passkey, hash func(d, c [32]byte, e int64) ([32]byte, error), count uint32) []byte {
	t.Helper()
	h, err := hash(sha256.Sum256(row.Envelope.V), [32]byte(row.Challenge.V), row.ExpiresAt)
	if err != nil {
		t.Fatal(err)
	}
	return pk.Assert(jgOrigin, jgRPID, h, count)
}

// obSign is jgPasskey's assertion at count 2 over the domain hash h of the row's digest, challenge and expiry.
func obSign(t *testing.T, r obRig, hash func(d, c [32]byte, e int64) ([32]byte, error)) []byte {
	t.Helper()
	return obAssert(t, r.row, jgPasskey, hash, 2)
}

// obUse is the passkey's stored counter and last use.
func obUse(t *testing.T, r obRig) [2]int64 {
	t.Helper()
	a, p, ok, err := r.ro.PasskeyByCredentialID(boundedTestContext(t), jgPasskey.CredentialID())
	if err != nil || !ok {
		t.Fatalf("passkey lookup: %v %v", ok, err)
	}
	return [2]int64{int64(p.SignCount), a.LastUsedAt}
}

// obJudge judges row with raw at 1010 and requires the counter (1) and last use unchanged.
func obJudge(t *testing.T, r obRig, row store.OnboardingActionRow, raw []byte) (*approval.SignedOnboardingAction, error) {
	t.Helper()
	return obJudgeAt(t, r, row, raw, 1010, 1)
}

// obJudgeAt judges row with raw at now and requires the counter (stored at count) and last use unchanged.
func obJudgeAt(t *testing.T, r obRig, row store.OnboardingActionRow, raw []byte, now, count int64) (*approval.SignedOnboardingAction, error) {
	t.Helper()
	before := obUse(t, r)
	s, err := JudgeOnboardingAction(boundedTestContext(t), r.ro, row, raw, now)
	if after := obUse(t, r); after != before || before != [2]int64{count, before[1]} {
		t.Fatalf("counter and last use %v, then %v", before, after)
	}
	return s, err
}

// obRefused wants no proof, a *JudgeError at step, and want: an error class or an admission verdict.
func obRefused(t *testing.T, name string, s *approval.SignedOnboardingAction, err error, step string, want any) {
	t.Helper()
	var je *JudgeError
	var na *approval.NotAdmittedError
	ok := s == nil && errors.As(err, &je) && je.Step == step
	switch w := want.(type) {
	case error:
		ok = ok && errors.Is(err, w)
	case approval.Verdict:
		ok = ok && errors.As(err, &na) && na.Verdict == w
	}
	if !ok {
		t.Errorf("%s: %v, %v; want step %s, %v and no proof", name, s, err, step, want)
	}
}

func TestOnboardingJudge(t *testing.T) {
	for _, kind := range []string{approval.OnboardingProfilePropose, approval.OnboardingPresetCreate} {
		t.Run(kind, func(t *testing.T) {
			r := obOpen(t, kind, false)
			s, err := obJudge(t, r, r.row, obSign(t, r, approval.OnboardingActionMessageHash))
			if err != nil || s == nil {
				t.Fatalf("%v, %v", s, err)
			}
			id, count, ok := s.PasskeyUse()
			if s.ApprovedBy() != "webauthn:mark-mac" || !ok || count != 2 || !bytes.Equal(id, jgPasskey.CredentialID()) ||
				s.Binds(r.action, [32]byte(r.row.Challenge.V), r.row.ExpiresAt) != nil {
				t.Fatalf("%q %v %d %x: %v", s.ApprovedBy(), ok, count, id, s.Binds(r.action, [32]byte(r.row.Challenge.V), r.row.ExpiresAt))
			}
		})
	}
	t.Run("mint", func(t *testing.T) { obSibling(t, approval.MessageHash) })
	t.Run("allowance", func(t *testing.T) {
		obSibling(t, func(_, c [32]byte, e int64) ([32]byte, error) { // the grant: the mint message over its own payload digest
			return approval.MessageHash(sha256.Sum256([]byte("grant")), c, e)
		})
	})
	t.Run("start", func(t *testing.T) { obSibling(t, approval.OperatorActionMessageHash) })
	t.Run("finish", func(t *testing.T) { obSibling(t, approval.VerbMessageHash) })
	t.Run("shape", func(t *testing.T) {
		r := obOpen(t, approval.OnboardingProfilePropose, false)
		row := r.row
		row.Envelope.V = append(bytes.Clone(r.row.Envelope.V), ' ')
		s, err := obJudge(t, r, row, obSign(t, r, approval.OnboardingActionMessageHash))
		obRefused(t, "trailing space", s, err, JudgeStepRequest, approval.ErrOnboardingDecode)
		row = r.row
		row.Digest.V = bytes.Repeat([]byte{7}, 32)
		s, err = obJudge(t, r, row, obSign(t, r, approval.OnboardingActionMessageHash))
		obRefused(t, "row digest", s, err, JudgeStepLaw, approval.RefuseDigestMismatch)
	})
	t.Run("length", func(t *testing.T) {
		r := obOpen(t, approval.OnboardingProfilePropose, false)
		raw := obSign(t, r, approval.OnboardingActionMessageHash)
		for name, edit := range map[string]func(*store.OnboardingActionRow){
			"digest 31":    func(w *store.OnboardingActionRow) { w.Digest.V = w.Digest.V[:31] },
			"digest 33":    func(w *store.OnboardingActionRow) { w.Digest.V = append(bytes.Clone(w.Digest.V), 0) },
			"challenge 31": func(w *store.OnboardingActionRow) { w.Challenge.V = w.Challenge.V[:31] },
			"challenge 33": func(w *store.OnboardingActionRow) { w.Challenge.V = append(bytes.Clone(w.Challenge.V), 0) },
		} {
			row := r.row
			row.Digest.V, row.Challenge.V = bytes.Clone(r.row.Digest.V), bytes.Clone(r.row.Challenge.V)
			edit(&row)
			s, err := obJudge(t, r, row, raw)
			obRefused(t, name, s, err, JudgeStepRequest, nil)
		}
	})
	t.Run("consumed", func(t *testing.T) {
		r := obOpen(t, approval.OnboardingProfilePropose, true)
		s, err := obJudge(t, r, r.row, obSign(t, r, approval.OnboardingActionMessageHash))
		obRefused(t, "cancelled", s, err, JudgeStepLaw, approval.RefuseConsumed)
		r = obOpen(t, approval.OnboardingProfilePropose, false, func(_ string, w *store.Credentials, frozen store.OnboardingActionRow) {
			cas := store.OperatorCAS{ID: frozen.ID, Digest: [32]byte(frozen.Digest.V), Generation: frozen.Generation}
			if _, err := w.ConfirmOnboarding(boundedTestContext(t), cas, obAssert(t, frozen, jgPasskey, approval.OnboardingActionMessageHash, 2), 1010); err != nil {
				t.Fatalf("setup: confirm: %v", err)
			}
		})
		s, err = obJudgeAt(t, r, r.row, obAssert(t, r.row, jgPasskey, approval.OnboardingActionMessageHash, 3), 1010, 2)
		obRefused(t, "confirmed", s, err, JudgeStepLaw, approval.RefuseConsumed)
	})
	t.Run("parse", func(t *testing.T) {
		r := obOpen(t, approval.OnboardingProfilePropose, false)
		for name, raw := range map[string][]byte{"ssh": jgSigner.Sign(approval.Namespace, []byte("m")), "typed": []byte("y\n"), "empty": nil} {
			s, err := obJudge(t, r, r.row, raw)
			obRefused(t, name, s, err, JudgeStepParse, approval.ErrPasskeyResponse)
			s, err = obRecheck(t, r, r.action, raw, 1020, "webauthn:mark-mac", 1)
			obRefused(t, name+" recheck", s, err, JudgeStepParse, approval.ErrPasskeyResponse)
		}
	})
	t.Run("unknown", func(t *testing.T) {
		r, stranger := obOpen(t, approval.OnboardingProfilePropose, false), approvaltest.NewPasskey(approval.AlgEdDSA, 67)
		s, err := obJudge(t, r, r.row, obAssert(t, r.row, stranger, approval.OnboardingActionMessageHash, 2))
		obRefused(t, "stranger", s, err, JudgeStepUnknownKey, ErrNotEnrolled)
		if je := (*JudgeError)(nil); !errors.As(err, &je) || !bytes.Equal(je.RawID, stranger.CredentialID()) {
			t.Errorf("raw ID: %v, want %x", err, stranger.CredentialID())
		}
	})
	t.Run("closed", func(t *testing.T) { // no counter read-back: it needs the handle this child closes
		r := obOpen(t, approval.OnboardingProfilePropose, false)
		_ = r.ro.Close()
		s, err := JudgeOnboardingAction(boundedTestContext(t), r.ro, r.row, obSign(t, r, approval.OnboardingActionMessageHash), 1010)
		obRefused(t, "closed", s, err, JudgeStepStore, nil)
	})
	t.Run("key", func(t *testing.T) {
		r := obOpen(t, approval.OnboardingProfilePropose, false, obSQL(t, `UPDATE approvers SET public_key = X'00' WHERE name = 'mark-mac'`))
		s, err := obJudge(t, r, r.row, obSign(t, r, approval.OnboardingActionMessageHash))
		obRefused(t, "stored key", s, err, JudgeStepStoredKey, approval.ErrCOSEKey)
		if je := (*JudgeError)(nil); !errors.As(err, &je) || je.Approver != "mark-mac" {
			t.Errorf("approver: %v, want mark-mac", err)
		}
	})
	t.Run("counter", func(t *testing.T) {
		r := obOpen(t, approval.OnboardingProfilePropose, false)
		s, err := obJudge(t, r, r.row, obAssert(t, r.row, jgPasskey, approval.OnboardingActionMessageHash, 1))
		obRefused(t, "equal counter", s, err, JudgeStepLaw, approval.ErrSignCountRegression)
	})
	t.Run("revoked", func(t *testing.T) {
		r := obOpen(t, approval.OnboardingProfilePropose, false, obSQL(t, `UPDATE approvers SET revoked_at = 950 WHERE name = 'mark-mac'`))
		s, err := obJudge(t, r, r.row, obSign(t, r, approval.OnboardingActionMessageHash))
		obRefused(t, "revoked", s, err, JudgeStepLaw, approval.ErrApproverRevoked)
	})
	t.Run("expiry", func(t *testing.T) {
		r := obOpen(t, approval.OnboardingProfilePropose, false)
		s, err := obJudgeAt(t, r, r.row, obSign(t, r, approval.OnboardingActionMessageHash), r.row.ExpiresAt, 1)
		obRefused(t, "at expiry", s, err, JudgeStepLaw, approval.RefuseExpired)
	})
	t.Run("recheck", func(t *testing.T) {
		var raw []byte
		r := obConfirmed(t, &raw)
		s, err := obRecheck(t, r, r.action, raw, 1020, "webauthn:mark-mac", 2)
		obProved(t, r, s, err, 2)
		raw = nil // the live counter raised past the assertion's: the webauthn_credentials sign_count
		r = obConfirmed(t, &raw, obSQL(t, `UPDATE webauthn_credentials SET sign_count = 7 WHERE name = 'mark-mac'`))
		s, err = obRecheck(t, r, r.action, raw, 1020, "webauthn:mark-mac", 7)
		obProved(t, r, s, err, 2)
	})
	t.Run("signer", func(t *testing.T) {
		var raw []byte
		r := obConfirmed(t, &raw)
		for _, by := range []string{"webauthn:mark-ssh", "ssh:mark-mac", ""} {
			s, err := obRecheck(t, r, r.action, raw, 1020, by, 2)
			obRefused(t, "signer "+by, s, err, JudgeStepLaw, ErrOperatorApprover)
		}
	})
	t.Run("moved", func(t *testing.T) {
		var raw []byte
		r := obConfirmed(t, &raw, obSQL(t, `UPDATE approvers SET revoked_at = 1015 WHERE name = 'mark-mac'`))
		s, err := obRecheck(t, r, r.action, raw, 1020, "webauthn:mark-mac", 2)
		obRefused(t, "revoked since", s, err, JudgeStepLaw, approval.ErrApproverRevoked)
	})
	t.Run("forged", func(t *testing.T) {
		var raw []byte
		r := obConfirmed(t, &raw)
		a := r.action
		a.Review += " now"
		s, err := obRecheck(t, r, a, raw, 1020, "webauthn:mark-mac", 2)
		obRefused(t, "altered review", s, err, JudgeStepLaw, approval.ErrChallenge)
	})
	t.Run("late", func(t *testing.T) {
		var raw []byte
		r := obConfirmed(t, &raw)
		s, err := obRecheck(t, r, r.action, raw, r.row.ExpiresAt, "webauthn:mark-mac", 2)
		obRefused(t, "at expiry", s, err, JudgeStepLaw, approval.RefuseExpired)
	})
	t.Run("lost", func(t *testing.T) {
		r := obOpen(t, approval.OnboardingProfilePropose, false)
		s, err := obRecheck(t, r, r.action, obSign(t, r, approval.OnboardingActionMessageHash), 1020, "webauthn:mark-mac", 1)
		obRefused(t, "never confirmed", s, err, JudgeStepLaw, approval.ErrOperatorCounter)
		stranger := approvaltest.NewPasskey(approval.AlgEdDSA, 67)
		s, err = obRecheck(t, r, r.action, obAssert(t, r.row, stranger, approval.OnboardingActionMessageHash, 2), 1020, "webauthn:mark-mac", 1)
		obRefused(t, "stranger", s, err, JudgeStepUnknownKey, ErrNotEnrolled)
		if je := (*JudgeError)(nil); !errors.As(err, &je) || !bytes.Equal(je.RawID, stranger.CredentialID()) {
			t.Errorf("raw ID: %v, want %x", err, stranger.CredentialID())
		}
	})
}

// obConfirmed is a profile-propose rig confirmed on the writer at 1010 by jgPasskey at count 2, then each
// pre; raw is the row's stored assertion column, read on the read-only handle.
func obConfirmed(t *testing.T, raw *[]byte, pre ...func(string, *store.Credentials, store.OnboardingActionRow)) obRig {
	t.Helper()
	confirm := func(_ string, w *store.Credentials, frozen store.OnboardingActionRow) {
		*raw = obAssert(t, frozen, jgPasskey, approval.OnboardingActionMessageHash, 2)
		cas := store.OperatorCAS{ID: frozen.ID, Digest: [32]byte(frozen.Digest.V), Generation: frozen.Generation}
		if _, err := w.ConfirmOnboarding(boundedTestContext(t), cas, *raw, 1010); err != nil {
			t.Fatalf("setup: confirm: %v", err)
		}
	}
	r := obOpen(t, approval.OnboardingProfilePropose, false, append([]func(string, *store.Credentials, store.OnboardingActionRow){confirm}, pre...)...)
	stored, err := r.ro.ReadOnboardingAction(boundedTestContext(t), r.row.ID, 1010)
	if err != nil || !stored.Assertion.Valid {
		t.Fatalf("setup: stored assertion: %+v, %v", stored, err)
	}
	*raw = stored.Assertion.V
	return r
}

// obRecheck rechecks raw as by at now against a, the row's challenge and expiry, and requires the counter
// (stored at count) and last use unchanged.
func obRecheck(t *testing.T, r obRig, a approval.OnboardingAction, raw []byte, now int64, by string, count int64) (*approval.SignedOnboardingAction, error) {
	t.Helper()
	before := obUse(t, r)
	s, err := RecheckOnboardingAction(boundedTestContext(t), r.ro, a, [32]byte(r.row.Challenge.V), r.row.ExpiresAt, now, raw, by)
	if after := obUse(t, r); after != before || before != [2]int64{count, before[1]} {
		t.Fatalf("counter and last use %v, then %v", before, after)
	}
	return s, err
}

// obProved wants the recheck's proof: webauthn:mark-mac, jgPasskey at count, bound to the rig's action.
func obProved(t *testing.T, r obRig, s *approval.SignedOnboardingAction, err error, count uint32) {
	t.Helper()
	if err != nil || s == nil {
		t.Fatalf("%v, %v", s, err)
	}
	id, n, ok := s.PasskeyUse()
	if s.ApprovedBy() != "webauthn:mark-mac" || !ok || n != count || !bytes.Equal(id, jgPasskey.CredentialID()) ||
		s.Binds(r.action, [32]byte(r.row.Challenge.V), r.row.ExpiresAt) != nil {
		t.Fatalf("%q %v %d %x: %v", s.ApprovedBy(), ok, n, id, s.Binds(r.action, [32]byte(r.row.Challenge.V), r.row.ExpiresAt))
	}
}

// obSibling is the same enrolment signing another domain over the row's digest, challenge and expiry.
func obSibling(t *testing.T, hash func(d, c [32]byte, e int64) ([32]byte, error)) {
	t.Helper()
	r := obOpen(t, approval.OnboardingProfilePropose, false)
	s, err := obJudge(t, r, r.row, obSign(t, r, hash))
	obRefused(t, "sibling domain", s, err, JudgeStepLaw, approval.ErrChallenge)
}
