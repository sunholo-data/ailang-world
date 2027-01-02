package main

import (
	"bytes"
	"context"
	"crypto/sha256"
	"errors"
	"os"
	"path/filepath"
	"strconv"

	"github.com/sunholo-data/ailang-world/host/approval"
	"github.com/sunholo-data/ailang-world/host/store"
	"golang.org/x/sys/unix"
)

func checkHeldRunnerLock(lock *os.File) error {
	if lock == nil {
		return errors.New("onboarding recovery requires the runner kernel lock")
	}
	var st unix.Stat_t
	if err := unix.Fstat(int(lock.Fd()), &st); err != nil ||
		st.Mode&(unix.S_IFMT|0777) != (unix.S_IFREG|0600) || int(st.Uid) != os.Getuid() {
		return errors.New("invalid runner kernel lock handle")
	}
	return nil
}

// recoverOnboardingProfile reconciles abandoned pre-reservation claims without file effects
// and inspects post-reservation actions under the runner kernel lock without repeating staging or link.
func (e serviceEnv) recoverOnboardingProfile(ctx context.Context, actionID string, lock *os.File) (bool, error) {
	if err := checkHeldRunnerLock(lock); err != nil {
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
	row, rErr := ro.ReadOnboardingAction(ctx, actionID, now)
	var eff store.OnboardingEffectRow
	var effCount int
	var effErr error
	if rErr == nil {
		eff, effCount, effErr = ro.ReadOnboardingEffect(ctx, actionID)
	}
	_ = ro.Close()
	if rErr != nil {
		return false, rErr
	}
	if row.Kind != approval.OnboardingProfilePropose || row.Store != pol.Store {
		return false, store.ErrOperatorInput
	}
	switch row.State {
	case "succeeded", "failed", "expired", "cancelled":
		return false, nil
	case "claimed":
		if effErr != nil {
			return false, effErr
		}
		if effCount != 0 {
			return false, store.ErrOperatorConflict
		}
		if row.ExpiresAt <= now {
			werr := runnerWrite(pol.Store, func(wr *store.Credentials) error {
				return wr.ExpireClaimedOnboarding(ctx, row.ID, row.Generation, e.terminal.now())
			})
			return werr == nil, ignoreOnboardingTurnRace(werr)
		}
		werr := runnerWrite(pol.Store, func(wr *store.Credentials) error {
			return wr.CancelClaimedOnboarding(ctx, row.ID, row.Generation, e.terminal.now())
		})
		return werr == nil, ignoreOnboardingTurnRace(werr)
	case "running", "uncertain":
		// Fall through to inspection-only post-reservation observation.
	default:
		return false, nil
	}

	recOwner := store.OperatorOwner{Nonce: row.Owner.String, Generation: row.OwnerGeneration.Int64}
	retainUncertain := func() (bool, error) {
		if row.State == "running" && len(row.Digest.V) == 32 && row.Owner.Valid && row.OwnerGeneration.Valid {
			cas := store.OperatorCAS{ID: row.ID, Digest: [32]byte(row.Digest.V), Generation: row.Generation}
			werr := runnerWrite(pol.Store, func(wr *store.Credentials) error {
				return wr.UncertainOnboarding(ctx, cas, recOwner)
			})
			return werr == nil, ignoreOnboardingTurnRace(werr)
		}
		return false, nil
	}

	if effErr != nil || effCount != 1 || eff.Phase != "reserved" || !eff.HasStagingIno || eff.StagingIno == 0 ||
		eff.HasInstalledIno || eff.ObservedAt.Valid || !row.Envelope.Valid || !row.Artifact.Valid ||
		len(row.Digest.V) != 32 || !row.ConfirmedAt.Valid || !row.Owner.Valid || !row.OwnerGeneration.Valid {
		return retainUncertain()
	}
	digest := sha256.Sum256(row.Envelope.V)
	if !bytes.Equal(digest[:], row.Digest.V) {
		return retainUncertain()
	}
	frozen, err := approval.DecodeOnboardingAction(row.Envelope.V)
	if err != nil || frozen.ID != row.ID || frozen.Kind != approval.OnboardingProfilePropose ||
		frozen.Store != pol.Store || frozen.Destination != pol.ProfilesDir ||
		frozen.DestinationID != pol.ProfilesID || frozen.Target != row.Basename ||
		frozen.Profile == nil || frozen.Target != frozen.Profile.Project+".proposed.json" ||
		row.DestDev != strconv.FormatUint(pol.ProfilesID.Dev, 10) ||
		row.DestIno != strconv.FormatUint(pol.ProfilesID.Ino, 10) ||
		verifyOnboardingFrozenProfileBytes(frozen.Profile.Project, frozen.Target, frozen.Artifact, row.Artifact.V) != nil {
		return retainUncertain()
	}
	fileHash := sha256.Sum256(row.Artifact.V)
	if !bytes.Equal(eff.Digest, fileHash[:]) || eff.Path != filepath.Join(frozen.Destination, frozen.Target) {
		return retainUncertain()
	}

	destDir, destID, err := openOnboardingDirExact(frozen.Destination)
	if err != nil {
		return retainUncertain()
	}
	defer destDir.Close()
	if destID != frozen.DestinationID || destID != pol.ProfilesID {
		return retainUncertain()
	}
	stageID := approval.OnboardingFileID{Dev: frozen.DestinationID.Dev, Ino: eff.StagingIno}
	if err := checkOnboardingDestNames(destDir, frozen.Profile.Project, frozen.Target, &stageID); err != nil {
		return retainUncertain()
	}
	tf, tst, err := openOnboardingRegularAt(destDir, frozen.Target)
	if err != nil {
		return retainUncertain()
	}
	defer tf.Close()
	if onboardingStatID(tst) != stageID || tst.Mode&(unix.S_IFMT|0777) != (unix.S_IFREG|0600) ||
		tst.Size != int64(len(row.Artifact.V)) {
		return retainUncertain()
	}
	data, readID, err := readOnboardingRegularAt(destDir, frozen.Target, int64(previewReadCap))
	if err != nil || readID != stageID || !bytes.Equal(data, row.Artifact.V) {
		return retainUncertain()
	}

	ops := e.fileOps()
	var dst unix.Stat_t
	var tst2 unix.Stat_t
	if ops.fsyncFile(int(tf.Fd())) != nil || ops.fsyncDir(int(destDir.Fd())) != nil ||
		ops.fstat(int(destDir.Fd()), &dst) != nil || onboardingStatID(dst) != pol.ProfilesID ||
		ops.fstat(int(tf.Fd()), &tst2) != nil || onboardingStatID(tst2) != stageID ||
		tst2.Mode&(unix.S_IFMT|0777) != (unix.S_IFREG|0600) || tst2.Size != int64(len(row.Artifact.V)) {
		return retainUncertain()
	}

	obsAt := max(e.terminal.now(), max(row.ConfirmedAt.Int64, eff.ReservedAt))
	cas := store.OperatorCAS{ID: row.ID, Digest: digest, Generation: row.Generation}
	werr := runnerWrite(pol.Store, func(wr *store.Credentials) error {
		return wr.ObserveOnboarding(ctx, cas, recOwner, stageID, data, obsAt)
	})
	return werr == nil, ignoreOnboardingTurnRace(werr)
}
