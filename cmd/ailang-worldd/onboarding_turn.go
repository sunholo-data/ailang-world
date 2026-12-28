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
	return e.processOnboardingDraft(ctx, pol, item.Row, errOut, rng)
}

func (e serviceEnv) processOnboardingDraft(ctx context.Context, pol onboardingValidatedPolicy, row store.OnboardingActionRow, errOut io.Writer, rng io.Reader) (bool, error) {
	if rng == nil {
		rng = rand.Reader
	}
	var inputDigest [32]byte
	copy(inputDigest[:], row.InputDigest)
	prepared, err := buildOnboardingProfileDraft(row, pol)
	if err != nil {
		var ref *onboardingDraftRefusal
		if !errors.As(err, &ref) {
			return false, err
		}
		if errOut != nil {
			fmt.Fprintf(errOut, "onboarding draft %s (%s): %v\n", row.ID, row.Basename, err)
		}
		werr := runnerWrite(pol.Store, func(wr *store.Credentials) error {
			return wr.FailOnboarding(ctx, row.ID, row.Generation, store.OperatorOwner{}, e.terminal.now())
		})
		return werr == nil, ignoreOnboardingTurnRace(werr)
	}
	var challenge [32]byte
	if _, err := io.ReadFull(rng, challenge[:]); err != nil || challenge == ([32]byte{}) {
		return false, errors.New("onboarding challenge generation failed")
	}
	werr := runnerWrite(pol.Store, func(wr *store.Credentials) error {
		_, ferr := wr.FreezeOnboardingDraft(ctx, row.ID, row.Generation, inputDigest, prepared.Canonical, prepared.File, challenge, e.terminal.now())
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
