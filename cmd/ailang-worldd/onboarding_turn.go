package main

import (
	"context"
	"crypto/rand"
	"errors"
	"fmt"
	"io"

	"github.com/sunholo-data/ailang-world/host/store"
)

func (e serviceEnv) runOnboardingDraftTurn(ctx context.Context, cursor *string, errOut io.Writer) (bool, error) {
	return e.runOnboardingDraftTurnWithRand(ctx, cursor, errOut, rand.Reader)
}

func (e serviceEnv) runOnboardingDraftTurnWithRand(ctx context.Context, cursor *string, errOut io.Writer, rng io.Reader) (bool, error) {
	if cursor == nil || rng == nil {
		return false, errors.New("nil onboarding cursor or challenge reader")
	}
	pol, err := e.readInstalledOnboardingPolicy(true)
	if err != nil {
		return false, err
	}
	ro, err := store.OpenCredentialsReadOnly(runnerDB(pol.Store))
	if err != nil {
		return false, err
	}
	defer ro.Close()
	now := e.terminal.now()
	item, next, err := ro.NextOnboardingProfileWork(ctx, pol.Store, *cursor, now)
	if errors.Is(err, store.ErrOperatorMissing) {
		*cursor = ""
		return false, nil
	}
	if err != nil {
		return false, err
	}
	*cursor = next
	if item.Class == store.OnboardingWorkClaimed && item.Row.ExpiresAt <= now {
		werr := runnerWrite(pol.Store, func(wr *store.Credentials) error {
			return wr.ExpireClaimedOnboarding(ctx, item.Row.ID, item.Row.Generation, e.terminal.now())
		})
		return werr == nil, ignoreOnboardingTurnRace(werr)
	}
	if item.Class != store.OnboardingWorkDraft {
		return false, nil
	}
	var inputDigest [32]byte
	copy(inputDigest[:], item.Row.InputDigest)
	prepared, err := buildOnboardingProfileDraft(item.Row, pol)
	if err != nil {
		var ref *onboardingDraftRefusal
		if !errors.As(err, &ref) {
			return false, err
		}
		if errOut != nil {
			fmt.Fprintf(errOut, "onboarding draft %s (%s): %v\n", item.Row.ID, item.Row.Basename, err)
		}
		werr := runnerWrite(pol.Store, func(wr *store.Credentials) error {
			return wr.FailOnboarding(ctx, item.Row.ID, item.Row.Generation, store.OperatorOwner{}, e.terminal.now())
		})
		return werr == nil, ignoreOnboardingTurnRace(werr)
	}
	var challenge [32]byte
	if _, err := io.ReadFull(rng, challenge[:]); err != nil || challenge == ([32]byte{}) {
		return false, errors.New("onboarding challenge generation failed")
	}
	werr := runnerWrite(pol.Store, func(wr *store.Credentials) error {
		_, ferr := wr.FreezeOnboardingDraft(ctx, item.Row.ID, item.Row.Generation, inputDigest, prepared.Canonical, prepared.File, challenge, e.terminal.now())
		return ferr
	})
	return werr == nil, ignoreOnboardingTurnRace(werr)
}

func ignoreOnboardingTurnRace(err error) error {
	if errors.Is(err, store.ErrOperatorExpired) || errors.Is(err, store.ErrOperatorConflict) {
		return nil
	}
	return err
}
