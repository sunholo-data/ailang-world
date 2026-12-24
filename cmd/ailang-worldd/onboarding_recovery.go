package main

import (
	"context"
	"os"
	"strings"

	"github.com/sunholo-data/ailang-world/host/approval"
	"github.com/sunholo-data/ailang-world/host/store"
	"golang.org/x/sys/unix"
)

func (e serviceEnv) recoverOnboardingAction(ctx context.Context, id string, currentOwner store.OperatorOwner,
	lock *os.File, ops *onboardingFileOps) (bool, error) {
	if lock == nil || id == "" {
		return false, store.ErrOperatorInput
	}
	snap, err := e.installedOnboardingService()
	if err != nil {
		return false, err
	}
	pol, err := e.readInstalledOnboardingPolicy(false)
	if err != nil {
		return false, err
	}
	ro, err := store.OpenCredentialsReadOnly(runnerDB(pol.Store))
	if err != nil {
		return false, err
	}
	now := e.terminal.now()
	row, rErr := ro.ReadOnboardingAction(ctx, id, now)
	if rErr != nil {
		_ = ro.Close()
		return false, rErr
	}
	eff, hasEff, effErr := ro.ReadOnboardingEffect(ctx, id)
	hb, hbErr := ro.OperatorHeartbeat(ctx)
	_ = ro.Close()

	if row.Store != pol.Store || row.Kind != approval.OnboardingProfilePropose {
		return false, store.ErrOperatorInput
	}
	if row.State == "claimed" {
		if effErr != nil || hasEff {
			return false, store.ErrOperatorConflict
		}
		if row.ExpiresAt <= now {
			werr := runnerWrite(pol.Store, func(wr *store.Credentials) error {
				return wr.ExpireClaimedOnboarding(ctx, row.ID, row.Generation, e.terminal.now())
			})
			return werr == nil, ignoreOnboardingTurnRace(werr)
		}
		if hbErr != nil || hb.Owner != currentOwner || currentOwner.Nonce == "" || currentOwner.Generation <= 0 {
			return false, store.ErrOperatorRunner
		}
		if !row.Owner.Valid || !row.OwnerGeneration.Valid ||
			row.Owner.String != currentOwner.Nonce || row.OwnerGeneration.Int64 != currentOwner.Generation {
			werr := runnerWrite(pol.Store, func(wr *store.Credentials) error {
				return wr.CancelClaimedOnboarding(ctx, row.ID, row.Generation, e.terminal.now())
			})
			return werr == nil, ignoreOnboardingTurnRace(werr)
		}
		return false, nil
	}
	if row.State != "running" && row.State != "uncertain" {
		return false, nil
	}
	if len(row.Digest.V) != 32 || !row.Owner.Valid || !row.OwnerGeneration.Valid {
		return false, store.ErrOperatorConflict
	}
	cas := store.OperatorCAS{ID: row.ID, Generation: row.Generation, Digest: [32]byte(row.Digest.V)}
	recordedOwner := store.OperatorOwner{Nonce: row.Owner.String, Generation: row.OwnerGeneration.Int64}
	retainUncertain := func() (bool, error) {
		if row.State != "running" {
			return false, nil
		}
		werr := runnerWrite(pol.Store, func(wr *store.Credentials) error {
			return wr.UncertainOnboarding(ctx, cas, recordedOwner)
		})
		return werr == nil, ignoreOnboardingTurnRace(werr)
	}
	if effErr != nil || !hasEff || eff.Phase != "reserved" || !eff.HasStagingIno || eff.StagingIno == 0 ||
		!row.Envelope.Valid || !row.Artifact.Valid {
		return retainUncertain()
	}
	action, aErr := approval.DecodeOnboardingAction(row.Envelope.V)
	_, activeName, nErr := onboardingTargetNames(row.Basename)
	if aErr != nil || nErr != nil || action.ID != row.ID || action.Kind != approval.OnboardingProfilePropose ||
		action.Store != pol.Store || action.Service != pol.Service || action.Policy != pol.Digest ||
		action.Destination != pol.ProfilesDir || action.DestinationID != pol.ProfilesID ||
		action.Target != row.Basename || serviceHash(row.Artifact.V) != action.Artifact {
		return retainUncertain()
	}
	destDir, destID, dErr := openOnboardingDirExact(action.Destination)
	if dErr != nil || destID != action.DestinationID {
		if dErr == nil {
			_ = destDir.Close()
		}
		return retainUncertain()
	}
	defer destDir.Close()
	fops := defaultOnboardingFileOps()
	if ops != nil {
		fops = *ops
	}
	wantID := approval.OnboardingFileID{Dev: action.DestinationID.Dev, Ino: eff.StagingIno}
	if _, err := verifyOnboardingInstalledFile(destDir, action.DestinationID, snap.UID, wantID, "", action.Target, activeName, row.Artifact.V, fops, false); err != nil {
		return retainUncertain()
	}
	dfd := int(destDir.Fd())
	tfd, err := fops.openat(dfd, action.Target, unix.O_RDONLY|unix.O_NOFOLLOW|unix.O_NONBLOCK|unix.O_CLOEXEC, 0)
	if err != nil {
		return retainUncertain()
	}
	tf := os.NewFile(uintptr(tfd), action.Target)
	var tst unix.Stat_t
	statErr, syncErr := fops.fstat(tfd, &tst), fops.fsync(tfd)
	_ = tf.Close()
	if statErr != nil || syncErr != nil || onboardingStatID(tst) != wantID {
		return retainUncertain()
	}
	entries, eErr := readOnboardingDirEntries(destDir)
	if eErr != nil {
		return retainUncertain()
	}
	stagePrefix := onboardingStagePrefix + row.ID + "."
	for _, entry := range entries {
		if strings.HasPrefix(entry, stagePrefix) && strings.HasSuffix(entry, ".tmp") {
			var sst unix.Stat_t
			if fops.fstatat(dfd, entry, &sst, unix.AT_SYMLINK_NOFOLLOW) == nil &&
				sst.Mode&unix.S_IFMT == unix.S_IFREG && onboardingStatID(sst) == wantID {
				if fops.unlinkat(dfd, entry, 0) != nil {
					return retainUncertain()
				}
			}
		}
	}
	if fops.fsync(dfd) != nil {
		return retainUncertain()
	}
	readback, vErr := verifyOnboardingInstalledFile(destDir, action.DestinationID, snap.UID, wantID, "", action.Target, activeName, row.Artifact.V, fops, true)
	if vErr != nil {
		return retainUncertain()
	}
	werr := runnerWrite(pol.Store, func(wr *store.Credentials) error {
		return wr.ObserveOnboarding(ctx, cas, recordedOwner, wantID, readback, e.terminal.now())
	})
	if werr != nil {
		return retainUncertain()
	}
	return true, nil
}
