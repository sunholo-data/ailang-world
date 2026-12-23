package store

import (
	"context"
	"crypto/sha256"
	"errors"
	"fmt"
	"reflect"
	"testing"

	"github.com/sunholo-data/ailang-world/host/approval"
)

func claimedOnboarding(t *testing.T, kind string) (confirmCase, OperatorOwner, *approval.SignedOnboardingAction) {
	t.Helper()
	k := newConfirmCase(t, kind)
	k.row = k.confirm(t)
	o := k.beat(t, 1011)
	k.claim(t, nil, k.cas(), o, 1011)
	k.row, _, _ = k.stored(t, 1011)
	if k.row.State != "claimed" || k.row.Generation != 3 {
		t.Fatalf("claim: %+v", k.row)
	}
	return k, o, storedOnboardingProof(t, k, "", false)
}

func storedOnboardingProof(t *testing.T, k confirmCase, signer string, otherChallenge bool) *approval.SignedOnboardingAction {
	t.Helper()
	tx, err := k.w.db.BeginTx(k.ctx, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer tx.Rollback()
	ap, err := onboardingApprover(k.ctx, tx, k.row.Assertion.V)
	if err != nil {
		t.Fatal(err)
	}
	a, err := approval.DecodeOnboardingAction(k.row.Envelope.V)
	if err != nil {
		t.Fatal(err)
	}
	if signer != "" {
		ap.Name = signer
	}
	challenge, raw := [32]byte(k.row.Challenge.V), k.row.Assertion.V
	if otherChallenge {
		challenge[0] ^= 1
		row := k.row
		row.Challenge.V = challenge[:]
		raw = k.assert(t, row, 2)
	}
	p, err := approval.CheckOnboardingAction(approval.OnboardingCheckInput{Action: a, Challenge: challenge,
		Expiry: k.row.ExpiresAt, Now: 1011, Artifact: raw, Format: approval.FormatWebAuthn, Approver: ap})
	if err != nil {
		t.Fatal(err)
	}
	return p
}

func checkOnboardingWrite(t *testing.T, k confirmCase, want error, call func() error) {
	t.Helper()
	before := k.durable(t)
	err := call()
	if !errors.Is(err, want) || (want != nil && err.Error() != want.Error()) {
		t.Fatalf("write: %v, want %v", err, want)
	}
	if want != nil && !reflect.DeepEqual(before, k.durable(t)) {
		t.Fatal("refusal changed durable state")
	}
}

func TestOnboardingReserve(t *testing.T) {
	const profile = approval.OnboardingProfilePropose
	t.Run("once", func(t *testing.T) {
		k, o, p := claimedOnboarding(t, profile)
		start, results := make(chan struct{}), make(chan error, 2)
		for range 2 {
			ctx := testCtx(t)
			go func() {
				<-start
				results <- k.c.ReserveOnboarding(ctx, k.cas(), o, p, 1011)
			}()
		}
		close(start)
		a, b := <-results, <-results
		if !(a == nil && b == ErrOperatorConflict || b == nil && a == ErrOperatorConflict) {
			t.Fatalf("race: %v, %v", a, b)
		}
		k.reopen(t)
		row, _, count := k.stored(t, 1011)
		if row.State != "running" || row.Generation != 4 || row.Owner.String != o.Nonce || row.OwnerGeneration.Int64 != o.Generation || count != 2 {
			t.Fatalf("running row: %+v, counter %d", row, count)
		}
		identity := sha256.Sum256(append([]byte("world/onboarding-effect/v1\x00"), row.Digest.V...))
		hash := sha256.Sum256(row.Artifact.V)
		got := migration14Dump(t, "reserved", k.w.db, "SELECT * FROM onboarding_effects")
		want := fmt.Sprintf("%#v", []any{identity[:], row.ID, "reserved", int64(1011), nil, "/config/profiles/demo.proposed.json", nil, nil, hash[:]})
		if !reflect.DeepEqual(got, []string{want}) {
			t.Fatalf("reservation receipt = %v, want %s", got, want)
		}
		k.row = row
		checkOnboardingWrite(t, k, ErrOperatorConflict, func() error { return k.c.ReserveOnboarding(k.ctx, k.cas(), o, p, 1011) })
	})
	t.Run("owner", func(t *testing.T) {
		k, o, p := claimedOnboarding(t, profile)
		cas := k.cas()
		refuse := func(want error, cas OperatorCAS, owner OperatorOwner) {
			t.Helper()
			checkOnboardingWrite(t, k, want, func() error { return k.c.ReserveOnboarding(k.ctx, cas, owner, p, 1011) })
		}
		refuse(ErrOperatorRunner, cas, OperatorOwner{"wrong", o.Generation})
		refuse(ErrOperatorRunner, cas, OperatorOwner{o.Nonce, o.Generation + 1})
		stale := cas
		stale.Generation--
		refuse(ErrOperatorConflict, stale, o)
		stale = cas
		stale.Digest[0] ^= 1
		refuse(ErrOperatorConflict, stale, o)
		newOwner := k.beat(t, 1011)
		refuse(ErrOperatorConflict, cas, newOwner)
		refuse(ErrOperatorRunner, cas, o)
		k.exec(t, "UPDATE onboarding_actions SET state='failed', owner=NULL, owner_generation=NULL, terminal_at=1011")
		refuse(ErrOperatorConflict, cas, newOwner)
	})
	t.Run("proof", func(t *testing.T) {
		k, o, _ := claimedOnboarding(t, profile)
		for _, p := range []*approval.SignedOnboardingAction{nil, {}, storedOnboardingProof(t, k, "", true), storedOnboardingProof(t, k, "other", false)} {
			checkOnboardingWrite(t, k, approval.ErrNotVerified, func() error { return k.c.ReserveOnboarding(k.ctx, k.cas(), o, p, 1011) })
		}
	})
	t.Run("foreign", func(t *testing.T) {
		k, o, p := claimedOnboarding(t, profile)
		k.exec(t, "INSERT INTO onboarding_effects(identity,action_id,phase,reserved_at,path,digest) VALUES(zeroblob(32),'"+k.row.ID+"','reserved',1011,'foreign',zeroblob(32))")
		checkOnboardingWrite(t, k, ErrOperatorConflict, func() error { return k.c.ReserveOnboarding(k.ctx, k.cas(), o, p, 1011) })
	})
	t.Run("abort", func(t *testing.T) {
		k, o, p := claimedOnboarding(t, profile)
		k.exec(t, "CREATE TRIGGER stop_reserve BEFORE INSERT ON onboarding_effects BEGIN SELECT RAISE(ABORT,'stop reserve'); END")
		before := k.durable(t)
		if err := k.c.ReserveOnboarding(k.ctx, k.cas(), o, p, 1011); err == nil || !reflect.DeepEqual(before, k.durable(t)) {
			t.Fatalf("insert abort did not roll back reservation: %v", err)
		}
	})
	t.Run("guards", func(t *testing.T) {
		for _, tc := range []struct {
			now  int64
			want error
		}{{1009, ErrOperatorInput}, {1599, nil}, {1600, ErrOperatorExpired}} {
			t.Run(fmt.Sprint(tc.now), func(t *testing.T) {
				k, o, p := claimedOnboarding(t, profile)
				k.exec(t, fmt.Sprintf("UPDATE operator_runner_state SET seen_at=%d", tc.now))
				checkOnboardingWrite(t, k, tc.want, func() error { return k.c.ReserveOnboarding(k.ctx, k.cas(), o, p, tc.now) })
			})
		}
		k, o, p := claimedOnboarding(t, profile)
		cas := k.cas()
		cas.ID = "absent"
		checkOnboardingWrite(t, k, ErrOperatorMissing, func() error { return k.c.ReserveOnboarding(k.ctx, cas, o, p, 1011) })
		checkOnboardingWrite(t, k, ErrNoDeadline, func() error { return k.c.ReserveOnboarding(context.Background(), k.cas(), o, p, 1011) })
		k.c.version = 13
		var older *OlderCredentialsStoreError
		if err := k.c.ReserveOnboarding(k.ctx, k.cas(), o, p, 1011); !errors.As(err, &older) || older.Version != 13 || older.Need != 14 || older.Feature != "onboarding actions" {
			t.Fatalf("old store: %v", err)
		}
		k.c.version = 14
		r, err := OpenCredentialsReadOnly(k.path)
		if err != nil {
			t.Fatal(err)
		}
		defer r.Close()
		checkOnboardingWrite(t, k, ErrOperatorInput, func() error { return r.ReserveOnboarding(k.ctx, k.cas(), o, p, 1011) })
		k.reseal(t, append(k.row.Envelope.V, '\n'), k.cas().Digest)
		checkOnboardingWrite(t, k, ErrOperatorInput, func() error { return k.c.ReserveOnboarding(k.ctx, k.cas(), o, p, 1011) })
		preset, po, pp := claimedOnboarding(t, approval.OnboardingPresetCreate)
		checkOnboardingWrite(t, preset, ErrOperatorInput, func() error { return preset.c.ReserveOnboarding(preset.ctx, preset.cas(), po, pp, 1011) })
	})
}
