package main

import (
	"context"
	"crypto/sha256"
	"errors"
	"io"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/sunholo-data/ailang-world/host/approval"
	"github.com/sunholo-data/ailang-world/host/store"
	"golang.org/x/sys/unix"
)

const onboardingTurnBudget = 10 * time.Second

func (e serviceEnv) recoverOnboardingProfile(
	ctx context.Context,
	pol onboardingValidatedPolicy,
	uid int,
	row store.OnboardingActionRow,
	lock *os.File,
	ops onboardingFileOps,
) (bool, error) {
	if lock == nil {
		return false, errors.New("onboarding recovery requires the runner kernel lock")
	}
	ops = defaultOnboardingFileOps(ops)
	now := e.terminal.now()
	ro, err := store.OpenCredentialsReadOnly(runnerDB(pol.Store))
	if err != nil {
		return false, err
	}
	cur, err := ro.ReadOnboardingAction(ctx, row.ID, now)
	if err != nil {
		_ = ro.Close()
		return false, err
	}
	eff, effErr := ro.ReadOnboardingEffect(ctx, row.ID)
	_ = ro.Close()

	switch cur.State {
	case "claimed":
		if !errors.Is(effErr, store.ErrOperatorMissing) {
			if effErr == nil {
				return false, store.ErrOperatorConflict
			}
			return false, effErr
		}
		if cur.ExpiresAt <= now {
			werr := runnerWrite(pol.Store, func(wr *store.Credentials) error {
				return wr.ExpireClaimedOnboarding(ctx, cur.ID, cur.Generation, e.terminal.now())
			})
			return werr == nil, ignoreOnboardingTurnRace(werr)
		}
		if !cur.Owner.Valid || !cur.OwnerGeneration.Valid {
			return false, store.ErrOperatorConflict
		}
		rowOwner := store.OperatorOwner{Nonce: cur.Owner.String, Generation: cur.OwnerGeneration.Int64}
		werr := runnerWrite(pol.Store, func(wr *store.Credentials) error {
			return wr.FailOnboarding(ctx, cur.ID, cur.Generation, rowOwner, e.terminal.now())
		})
		return werr == nil, ignoreOnboardingTurnRace(werr)

	case "running", "uncertain":
		if !cur.Owner.Valid || !cur.OwnerGeneration.Valid || !cur.Digest.Valid || len(cur.Digest.V) != 32 ||
			!cur.Envelope.Valid || !cur.Artifact.Valid {
			return false, store.ErrOperatorConflict
		}
		cas := store.OperatorCAS{ID: cur.ID, Generation: cur.Generation, Digest: [32]byte(cur.Digest.V)}
		rowOwner := store.OperatorOwner{Nonce: cur.Owner.String, Generation: cur.OwnerGeneration.Int64}
		keepUncertain := func() (bool, error) {
			if cur.State == "running" {
				werr := runnerWrite(pol.Store, func(wr *store.Credentials) error {
					return wr.UncertainOnboarding(ctx, cas, rowOwner)
				})
				return werr == nil, ignoreOnboardingTurnRace(werr)
			}
			return false, nil
		}
		if effErr != nil || eff.Phase != "reserved" || !eff.StagingIno.Valid || eff.StagingIno.String == "" {
			return keepUncertain()
		}
		wantIno, err := strconv.ParseUint(eff.StagingIno.String, 10, 64)
		if err != nil || wantIno == 0 {
			return keepUncertain()
		}
		action, err := approval.DecodeOnboardingAction(cur.Envelope.V)
		if err != nil || action.Kind != approval.OnboardingProfilePropose || action.Profile == nil ||
			action.Store != pol.Store || action.Destination != pol.ProfilesDir || action.DestinationID != pol.ProfilesID ||
			action.Target != cur.Basename || filepath.Join(action.Destination, action.Target) != eff.Path ||
			sha256.Sum256(cur.Artifact.V) != eff.Digest {
			return keepUncertain()
		}
		destDir, destID, err := openOnboardingDestDir(pol, action)
		if err != nil {
			return keepUncertain()
		}
		defer destDir.Close()
		installedID, verifiedBytes, err := verifyOnboardingPublishedTarget(
			destDir, destID, uid, action.Profile.Project, action.Target, wantIno, cur.Artifact.V, ops,
		)
		if err != nil {
			return keepUncertain()
		}
		if err := syncOnboardingPublishedTarget(destDir, action.Target, installedID, ops); err != nil {
			return keepUncertain()
		}
		if err := cleanupProvenOnboardingStage(destDir, cur.ID, installedID, ops); err != nil {
			return keepUncertain()
		}
		installedID, verifiedBytes, err = verifyOnboardingPublishedTarget(
			destDir, destID, uid, action.Profile.Project, action.Target, wantIno, cur.Artifact.V, ops,
		)
		if err != nil {
			return keepUncertain()
		}
		werr := runnerWrite(pol.Store, func(wr *store.Credentials) error {
			return wr.ObserveOnboarding(ctx, cas, rowOwner, installedID, verifiedBytes, e.terminal.now())
		})
		return werr == nil, ignoreOnboardingTurnRace(werr)

	default:
		return false, nil
	}
}

func syncOnboardingPublishedTarget(destDir *os.File, target string, wantID approval.OnboardingFileID, ops onboardingFileOps) error {
	tf, st, err := openOnboardingRegularAt(destDir, target)
	if err != nil {
		return err
	}
	defer tf.Close()
	if onboardingStatID(st) != wantID {
		return errors.New("published onboarding target drifted before sync")
	}
	if err := ops.fsync(int(tf.Fd())); err != nil {
		return err
	}
	return ops.fsync(int(destDir.Fd()))
}

func cleanupProvenOnboardingStage(destDir *os.File, actionID string, installedID approval.OnboardingFileID, ops onboardingFileOps) error {
	entries, err := readOnboardingDirEntries(destDir)
	if err != nil {
		return err
	}
	prefix := onboardingStagePrefix + actionID + "."
	dirFD := int(destDir.Fd())
	for _, name := range entries {
		if !strings.HasPrefix(name, prefix) || !strings.HasSuffix(name, onboardingStageSuffix) {
			continue
		}
		var st unix.Stat_t
		if err := ops.fstatat(dirFD, name, &st, unix.AT_SYMLINK_NOFOLLOW); err != nil {
			continue
		}
		if onboardingStatID(st) == installedID && st.Nlink >= 2 {
			if err := ops.unlinkat(dirFD, name, 0); err != nil {
				return err
			}
			if err := ops.fsync(dirFD); err != nil {
				return err
			}
		}
	}
	return nil
}

func (e serviceEnv) runOnboardingTurn(
	ctx context.Context,
	h store.OperatorHeartbeat,
	cursor *string,
	stops <-chan os.Signal,
	lock *os.File,
	errOut io.Writer,
	hooks *onboardingPublishHooks,
) (bool, error) {
	select {
	case <-stops:
		return false, errOperatorDraining
	default:
	}
	if cursor == nil || lock == nil {
		return false, errors.New("onboarding turn requires cursor and runner kernel lock")
	}
	snap, err := e.installedOnboardingService()
	if err != nil {
		return false, err
	}
	pol, err := e.readInstalledOnboardingPolicy(true)
	if err != nil {
		return false, err
	}
	ro, err := store.OpenCredentialsReadOnly(runnerDB(pol.Store))
	if err != nil {
		return false, err
	}
	now := e.terminal.now()
	item, next, err := ro.NextOnboardingProfileWork(ctx, pol.Store, *cursor, now)
	_ = ro.Close()
	if errors.Is(err, store.ErrOperatorMissing) {
		*cursor = ""
		return false, nil
	}
	if err != nil {
		return false, err
	}
	*cursor = next
	switch item.Class {
	case store.OnboardingWorkDraft:
		return e.processOnboardingDraft(ctx, pol, item.Row, errOut, hooks.reader())
	case store.OnboardingWorkConfirmed:
		perr := e.publishOnboardingProfile(ctx, item.Row, h.Owner, hooks)
		return perr == nil, ignoreOnboardingTurnRace(perr)
	case store.OnboardingWorkClaimed, store.OnboardingWorkObserve:
		return e.recoverOnboardingProfile(ctx, pol, snap.UID, item.Row, lock, hooks.ops())
	default:
		return false, nil
	}
}
