package store

import (
	"errors"
	"reflect"
	"testing"

	"github.com/sunholo-data/ailang-world/host/approval"
)

// TestOnboardingStoredEvidence damages one stored fact at a time and requires each writer to
// refuse it by its own check, with nothing changed.
func TestOnboardingStoredEvidence(t *testing.T) {
	const otherRunner = "UPDATE operator_runner_state SET owner='other'"
	t.Run("reserve", func(t *testing.T) {
		for _, tc := range []struct {
			name string
			want error
			edit func(*testing.T, *confirmCase, *OperatorCAS, *OperatorOwner)
		}{
			{"digest", ErrOperatorInput, func(t *testing.T, k *confirmCase, cas *OperatorCAS, _ *OperatorOwner) {
				cas.Digest[0] ^= 1
				k.reseal(t, k.row.Envelope.V, cas.Digest)
			}},
			{"target", ErrOperatorInput, func(t *testing.T, k *confirmCase, _ *OperatorCAS, _ *OperatorOwner) {
				k.exec(t, "DROP TRIGGER onboarding_immutable_draft", "UPDATE onboarding_actions SET basename='other.proposed.json'")
			}},
			{"signer", ErrOperatorInput, func(t *testing.T, k *confirmCase, _ *OperatorCAS, _ *OperatorOwner) {
				k.exec(t, "UPDATE onboarding_actions SET approved_by=''")
			}},
			{"counter", approval.ErrNotVerified, func(t *testing.T, k *confirmCase, _ *OperatorCAS, _ *OperatorOwner) {
				k.exec(t, "UPDATE webauthn_credentials SET sign_count=0")
				k.row.Assertion.V = k.assert(t, k.row, 0)
			}},
			{"runner", ErrOperatorConflict, func(t *testing.T, k *confirmCase, _ *OperatorCAS, o *OperatorOwner) {
				k.exec(t, otherRunner)
				o.Nonce = "other"
			}},
		} {
			t.Run(tc.name, func(t *testing.T) {
				k, o, _ := claimedOnboarding(t, approval.OnboardingProfilePropose)
				cas := k.cas()
				tc.edit(t, &k, &cas, &o)
				p := storedOnboardingProof(t, k, "", false)
				checkOnboardingWrite(t, k, tc.want, func() error { return k.c.ReserveOnboarding(k.ctx, cas, o, p, 1011) })
			})
		}
	})
	t.Run("unreadable", func(t *testing.T) {
		k, o, p := claimedOnboarding(t, approval.OnboardingProfilePropose)
		before := k.durable(t)
		k.exec(t, "ALTER TABLE operator_runner_state RENAME TO away")
		err := k.c.ReserveOnboarding(k.ctx, k.cas(), o, p, 1011)
		k.exec(t, "ALTER TABLE away RENAME TO operator_runner_state")
		if err == nil || errors.Is(err, ErrOperatorRunner) || !reflect.DeepEqual(before, k.durable(t)) {
			t.Fatalf("unreadable heartbeat: %v, want the database error and no change", err)
		}
	})
	t.Run("caller", func(t *testing.T) {
		k, o, _ := reservedOnboarding(t)
		stale, foreign := k.cas(), k.cas()
		stale.Generation--
		foreign.Digest[0] ^= 1
		checkOnboardingWrite(t, k, ErrOperatorConflict, func() error { return k.c.StageOnboarding(k.ctx, stale, o, 42, 1011) })
		checkOnboardingWrite(t, k, ErrOperatorConflict, func() error { return k.c.UncertainOnboarding(k.ctx, foreign, o) })
		k.exec(t, otherRunner)
		checkOnboardingWrite(t, k, ErrOperatorConflict, func() error {
			return k.c.StageOnboarding(k.ctx, k.cas(), OperatorOwner{"other", o.Generation}, 42, 1011)
		})
		checkOnboardingWrite(t, k, nil, func() error { return k.c.UncertainOnboarding(k.ctx, k.cas(), o) })
		k.row, _, _ = k.stored(t, 1011)
		checkOnboardingWrite(t, k, ErrOperatorConflict, func() error { return k.c.UncertainOnboarding(k.ctx, k.cas(), o) })
	})
	for name, damage := range map[string]string{
		"digest":    "UPDATE onboarding_effects SET digest=zeroblob(32)",
		"installed": "UPDATE onboarding_effects SET installed_ino='42'",
		"order":     "UPDATE onboarding_effects SET reserved_at=1009",
		"second": `INSERT INTO onboarding_effects(identity,action_id,phase,reserved_at,path,digest)
			SELECT zeroblob(32),action_id,phase,reserved_at,path,digest FROM onboarding_effects`,
	} {
		t.Run("effect/"+name, func(t *testing.T) {
			k, o, _ := reservedOnboarding(t)
			k.exec(t, damage)
			checkOnboardingWrite(t, k, ErrOperatorConflict, func() error { return k.c.StageOnboarding(k.ctx, k.cas(), o, 42, 1011) })
			k, o, installed := stagedOnboarding(t)
			k.exec(t, damage)
			checkOnboardingWrite(t, k, ErrOperatorConflict, func() error { return k.c.ObserveOnboarding(k.ctx, k.cas(), o, installed, k.row.Artifact.V, 1012) })
		})
	}
}
