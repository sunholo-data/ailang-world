package store

import (
	"bytes"
	"crypto/sha256"
	"database/sql"
	"fmt"
	"reflect"
	"testing"

	"github.com/sunholo-data/ailang-world/host/approval"
)

func stagedOnboarding(t *testing.T) (confirmCase, OperatorOwner, approval.OnboardingFileID) {
	t.Helper()
	k, o, _ := reservedOnboarding(t)
	checkOnboardingWrite(t, k, nil, func() error { return k.c.StageOnboarding(k.ctx, k.cas(), o, 42, 1011) })
	return k, o, approval.OnboardingFileID{Dev: 1 << 63, Ino: 42}
}

func TestOnboardingObservation(t *testing.T) {
	t.Run("success", func(t *testing.T) {
		for _, state := range []string{"running", "uncertain"} {
			t.Run(state, func(t *testing.T) {
				k, o, installed := stagedOnboarding(t)
				if state == "uncertain" {
					checkOnboardingWrite(t, k, nil, func() error { return k.c.UncertainOnboarding(k.ctx, k.cas(), o) })
					k.row, _, _ = k.stored(t, 1601)
				}
				k.beat(t, 1601) // A successor's live heartbeat confers no observation authority.
				checkOnboardingWrite(t, k, nil, func() error { return k.c.ObserveOnboarding(k.ctx, k.cas(), o, installed, k.row.Artifact.V, 1601) })
				k.reopen(t)
				row, used, count := k.stored(t, 1601)
				want := k.row
				want.State, want.Generation = "succeeded", want.Generation+1
				want.Owner, want.OwnerGeneration, want.TerminalAt = sql.NullString{}, sql.NullInt64{}, sql.NullInt64{Int64: 1601, Valid: true}
				if !reflect.DeepEqual(row, want) || count != 2 || used.Int64 != 1010 {
					t.Fatalf("observed row = %+v, want %+v; counter %d, used %v", row, want, count, used)
				}
				identity := sha256.Sum256(append([]byte("world/onboarding-effect/v1\x00"), row.Digest.V...))
				hash := sha256.Sum256(row.Artifact.V)
				receipt := fmt.Sprintf("%#v", []any{identity[:], row.ID, "observed", int64(1011), int64(1601), "/config/profiles/demo.proposed.json", "42", "42", hash[:]})
				if got := migration14Dump(t, "observed", k.w.db, "SELECT * FROM onboarding_effects"); !reflect.DeepEqual(got, []string{receipt}) {
					t.Fatalf("observed receipt = %v, want %s", got, receipt)
				}
				k.row = row
				checkOnboardingWrite(t, k, ErrOperatorConflict, func() error { return k.c.ObserveOnboarding(k.ctx, k.cas(), o, installed, k.row.Artifact.V, 1601) })
				f := onboardingDraftFixture(t, k.w, approval.OnboardingProfilePropose, 2)
				if newRow, err := k.c.RequestOnboardingDraft(k.ctx, f.request, 1601); err != nil || newRow.ID != f.request.ID || newRow.State != "draft" {
					t.Fatalf("released target: %+v, %v", newRow, err)
				}
			})
		}
	})
	t.Run("inode", func(t *testing.T) {
		for _, bad := range []approval.OnboardingFileID{{Dev: 1 << 63, Ino: 43}, {Dev: 1, Ino: 42}, {Dev: 1 << 63, Ino: 0}} {
			k, o, _ := stagedOnboarding(t)
			checkOnboardingWrite(t, k, ErrOperatorConflict, func() error { return k.c.ObserveOnboarding(k.ctx, k.cas(), o, bad, k.row.Artifact.V, 1012) })
		}
		k, o, installed := stagedOnboarding(t)
		k.exec(t, "UPDATE onboarding_effects SET staging_ino=NULL")
		checkOnboardingWrite(t, k, ErrOperatorConflict, func() error { return k.c.ObserveOnboarding(k.ctx, k.cas(), o, installed, k.row.Artifact.V, 1012) })
		k.exec(t, "UPDATE onboarding_effects SET staging_ino='042'")
		checkOnboardingWrite(t, k, ErrOperatorConflict, func() error { return k.c.ObserveOnboarding(k.ctx, k.cas(), o, installed, k.row.Artifact.V, 1012) })
	})
	t.Run("bytes", func(t *testing.T) {
		k, o, installed := stagedOnboarding(t)
		flipped := bytes.Clone(k.row.Artifact.V)
		flipped[0] ^= 1
		for _, data := range [][]byte{flipped, k.row.Artifact.V[:len(k.row.Artifact.V)-1]} {
			checkOnboardingWrite(t, k, ErrOperatorConflict, func() error { return k.c.ObserveOnboarding(k.ctx, k.cas(), o, installed, data, 1012) })
		}
	})
	t.Run("multiple", func(t *testing.T) {
		k, o, installed := stagedOnboarding(t)
		k.exec(t, "INSERT INTO onboarding_effects(identity,action_id,phase,reserved_at,path,digest) SELECT zeroblob(32),action_id,phase,reserved_at,path,digest FROM onboarding_effects")
		checkOnboardingWrite(t, k, ErrOperatorConflict, func() error { return k.c.ObserveOnboarding(k.ctx, k.cas(), o, installed, k.row.Artifact.V, 1012) })
	})
	t.Run("abort", func(t *testing.T) {
		k, o, installed := stagedOnboarding(t)
		k.exec(t, "CREATE TRIGGER stop_observe BEFORE UPDATE OF state ON onboarding_actions WHEN NEW.state='succeeded' BEGIN SELECT RAISE(ABORT,'stop observe'); END")
		before := k.durable(t)
		if err := k.c.ObserveOnboarding(k.ctx, k.cas(), o, installed, k.row.Artifact.V, 1012); err == nil || !reflect.DeepEqual(before, k.durable(t)) {
			t.Fatalf("final action abort leaked observation: %v", err)
		}
		k.reopen(t)
		checkStaging(t, k, "42")
	})
	t.Run("guards", func(t *testing.T) {
		k, o, installed := stagedOnboarding(t)
		cas := k.cas()
		observe := func(cas OperatorCAS, owner OperatorOwner, now int64) {
			t.Helper()
			checkOnboardingWrite(t, k, ErrOperatorConflict, func() error { return k.c.ObserveOnboarding(k.ctx, cas, owner, installed, k.row.Artifact.V, now) })
		}
		stale := cas
		stale.Generation--
		observe(stale, o, 1012)
		stale = cas
		stale.Digest[0] ^= 1
		observe(stale, o, 1012)
		observe(cas, OperatorOwner{"wrong", o.Generation}, 1012)
		observe(cas, OperatorOwner{o.Nonce, o.Generation + 1}, 1012)
		observe(cas, o, 1010)
		k.exec(t, "UPDATE onboarding_effects SET phase='observed', observed_at=1012")
		observe(cas, o, 1012)
		k.exec(t, "DELETE FROM onboarding_effects")
		observe(cas, o, 1012)
	})
}
