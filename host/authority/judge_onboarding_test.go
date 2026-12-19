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
	"github.com/sunholo-data/ailang-world/host/store"
)

type obRig struct {
	ro     *store.Credentials
	row    store.OnboardingActionRow
	action approval.OnboardingAction
}

// obOpen is a requested onboarding action of kind (multi-line review) frozen on a jgRig store, read on a
// read-only handle. cancel cancels it at its frozen generation before the handle opens.
func obOpen(t *testing.T, kind string, cancel bool) obRig {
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

// obSign is jgPasskey's assertion at count over the domain hash h of the row's digest, challenge and expiry.
func obSign(t *testing.T, r obRig, hash func(d, c [32]byte, e int64) ([32]byte, error)) []byte {
	t.Helper()
	h, err := hash(sha256.Sum256(r.row.Envelope.V), [32]byte(r.row.Challenge.V), r.row.ExpiresAt)
	if err != nil {
		t.Fatal(err)
	}
	return jgPasskey.Assert(jgOrigin, jgRPID, h, 2)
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

// obJudge judges row with raw at 1010 and requires the counter and last use unchanged.
func obJudge(t *testing.T, r obRig, row store.OnboardingActionRow, raw []byte) (*approval.SignedOnboardingAction, error) {
	t.Helper()
	before := obUse(t, r)
	s, err := JudgeOnboardingAction(boundedTestContext(t), r.ro, row, raw, 1010)
	if after := obUse(t, r); after != before || before != [2]int64{1, before[1]} {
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
		obSibling(t, func(d, c [32]byte, e int64) ([32]byte, error) {
			m, err := approval.AllowanceMessage(d, c, e)
			return sha256.Sum256(m), err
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
	})
}

// obSibling is the same enrolment signing another domain over the row's digest, challenge and expiry.
func obSibling(t *testing.T, hash func(d, c [32]byte, e int64) ([32]byte, error)) {
	t.Helper()
	r := obOpen(t, approval.OnboardingProfilePropose, false)
	s, err := obJudge(t, r, r.row, obSign(t, r, hash))
	obRefused(t, "sibling domain", s, err, JudgeStepLaw, approval.ErrChallenge)
}
