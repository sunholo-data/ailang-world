package store

import (
	"fmt"
	"math"
	"reflect"
	"testing"

	"github.com/sunholo-data/ailang-world/host/approval"
)

func reservedOnboarding(t *testing.T) (confirmCase, OperatorOwner, *approval.SignedOnboardingAction) {
	t.Helper()
	k, o, p := claimedOnboarding(t, approval.OnboardingProfilePropose)
	checkOnboardingWrite(t, k, nil, func() error { return k.c.ReserveOnboarding(k.ctx, k.cas(), o, p, 1011) })
	k.row, _, _ = k.stored(t, 1011)
	return k, o, p
}

func checkStaging(t *testing.T, k confirmCase, inode any) {
	t.Helper()
	effects := migration14Dump(t, "stage", k.w.db, "SELECT phase, staging_ino, installed_ino, observed_at FROM onboarding_effects")
	want := []string{fmt.Sprintf("%#v", []any{"reserved", inode, nil, nil})}
	if !reflect.DeepEqual(effects, want) {
		t.Fatalf("stage receipt = %v, want %v", effects, want)
	}
}

func TestOnboardingStage(t *testing.T) {
	t.Run("once", func(t *testing.T) {
		k, o, _ := reservedOnboarding(t)
		cas := k.cas()
		stage := func(want error, cas OperatorCAS, ino uint64) {
			t.Helper()
			checkOnboardingWrite(t, k, want, func() error { return k.c.StageOnboarding(k.ctx, cas, o, ino, 1011) })
		}
		stage(ErrOperatorInput, cas, 0)
		foreign := cas
		foreign.Digest[0] ^= 1
		stage(ErrOperatorConflict, foreign, 42)
		k.exec(t, "UPDATE onboarding_effects SET path='foreign'")
		stage(ErrOperatorConflict, cas, 42)
		k.exec(t, "UPDATE onboarding_effects SET path='/config/profiles/demo.proposed.json'")
		stage(nil, cas, math.MaxUint64)
		k.reopen(t)
		checkStaging(t, k, "18446744073709551615")
		stage(ErrOperatorConflict, cas, 42)
		row, _, count := k.stored(t, 1011)
		if !reflect.DeepEqual(row, k.row) || row.Generation != 4 || count != 2 {
			t.Fatalf("stage changed action: %+v, counter %d", row, count)
		}
	})
	t.Run("stale", func(t *testing.T) {
		k, o, _ := reservedOnboarding(t)
		stage := func(want error, owner OperatorOwner, now int64) {
			t.Helper()
			checkOnboardingWrite(t, k, want, func() error { return k.c.StageOnboarding(k.ctx, k.cas(), owner, 42, now) })
		}
		stage(ErrOperatorRunner, o, 1021)
		newOwner := k.beat(t, 1021)
		stage(ErrOperatorRunner, o, 1021)
		stage(ErrOperatorConflict, newOwner, 1021)
		k.exec(t, fmt.Sprintf("UPDATE operator_runner_state SET generation=%d, seen_at=1600", o.Generation))
		stage(ErrOperatorExpired, o, 1600)
		checkStaging(t, k, nil)
	})
	t.Run("uncertain", func(t *testing.T) {
		k, o, p := reservedOnboarding(t)
		cas := k.cas()
		stale := cas
		stale.Generation--
		mark := func(want error, cas OperatorCAS, owner OperatorOwner) {
			t.Helper()
			checkOnboardingWrite(t, k, want, func() error { return k.c.UncertainOnboarding(k.ctx, cas, owner) })
		}
		mark(ErrOperatorConflict, stale, o)
		mark(ErrOperatorConflict, cas, OperatorOwner{"foreign", o.Generation})
		mark(ErrOperatorConflict, cas, OperatorOwner{o.Nonce, o.Generation + 1})
		checkOnboardingWrite(t, k, nil, func() error { return k.c.StageOnboarding(k.ctx, cas, o, 42, 1011) })
		k.exec(t, "DELETE FROM operator_runner_state")
		mark(nil, cas, o)
		k.reopen(t)
		k.row, _, _ = k.stored(t, 1601)
		if k.row.State != "uncertain" || k.row.Generation != 5 || k.row.Owner.String != o.Nonce || k.row.OwnerGeneration.Int64 != o.Generation || k.row.TerminalAt.Valid {
			t.Fatalf("uncertain row = %+v", k.row)
		}
		checkStaging(t, k, "42")
		checkOnboardingWrite(t, k, ErrOperatorConflict, func() error { return k.c.StageOnboarding(k.ctx, k.cas(), o, 43, 1601) })
		k.beat(t, 1011)
		checkOnboardingWrite(t, k, ErrOperatorConflict, func() error { return k.c.ReserveOnboarding(k.ctx, k.cas(), o, p, 1011) })
		k.beat(t, 1601)
		checkOnboardingWrite(t, k, ErrOperatorExpired, func() error { return k.c.ReserveOnboarding(k.ctx, k.cas(), o, p, 1601) })
		f := onboardingDraftFixture(t, k.w, approval.OnboardingProfilePropose, 2)
		checkOnboardingWrite(t, k, ErrOperatorConflict, func() error {
			_, err := k.c.RequestOnboardingDraft(k.ctx, f.request, 1601)
			return err
		})
	})
}
