package main

import (
	"bytes"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"os"
	"slices"
	"strings"

	"github.com/sunholo-data/ailang-world/host/approval"
	"github.com/sunholo-data/ailang-world/host/broker"
	"golang.org/x/sys/unix"
)

type onboardingPublishGate string

const (
	gateBeforeClaim     onboardingPublishGate = "claim"
	gateBeforeReserve   onboardingPublishGate = "reserve"
	gateBeforeCreate    onboardingPublishGate = "create"
	gateBeforeChmod     onboardingPublishGate = "chmod"
	gateBeforeWrite     onboardingPublishGate = "write"
	gateBeforeSyncStage onboardingPublishGate = "sync_stage"
	gateBeforePinStage  onboardingPublishGate = "pin_stage"
	gateBeforeLink      onboardingPublishGate = "link"
	gateBeforeSyncLink  onboardingPublishGate = "sync_link"
	gateBeforeCleanup   onboardingPublishGate = "cleanup"
	gateBeforeSyncClean onboardingPublishGate = "sync_cleanup"
	gateBeforeObserve   onboardingPublishGate = "observe"
)

type onboardingFileOps struct {
	openat    func(dirfd int, path string, flags int, mode uint32) (int, error)
	write     func(f *os.File, b []byte) (int, error)
	fchmod    func(fd int, mode uint32) error
	fsyncFile func(fd int) error
	fsyncDir  func(fd int) error
	fstat     func(fd int, stat *unix.Stat_t) error
	linkat    func(olddirfd int, oldpath string, newdirfd int, newpath string, flags int) error
	unlinkat  func(dirfd int, path string, flags int) error
}

func (e serviceEnv) fileOps() onboardingFileOps {
	ops := onboardingFileOps{
		openat:    unix.Openat,
		write:     func(f *os.File, b []byte) (int, error) { return f.Write(b) },
		fchmod:    unix.Fchmod,
		fsyncFile: unix.Fsync,
		fsyncDir:  unix.Fsync,
		fstat:     unix.Fstat,
		linkat:    unix.Linkat,
		unlinkat:  unix.Unlinkat,
	}
	if o := e.onboardingOps; o != nil {
		if o.openat != nil {
			ops.openat = o.openat
		}
		if o.write != nil {
			ops.write = o.write
		}
		if o.fchmod != nil {
			ops.fchmod = o.fchmod
		}
		if o.fsyncFile != nil {
			ops.fsyncFile = o.fsyncFile
		}
		if o.fsyncDir != nil {
			ops.fsyncDir = o.fsyncDir
		}
		if o.fstat != nil {
			ops.fstat = o.fstat
		}
		if o.linkat != nil {
			ops.linkat = o.linkat
		}
		if o.unlinkat != nil {
			ops.unlinkat = o.unlinkat
		}
	}
	return ops
}

func newOnboardingStageName(actionID string) (string, error) {
	var nonce [8]byte
	if _, err := rand.Read(nonce[:]); err != nil {
		return "", err
	}
	name := ".onboarding-stage-" + actionID + "-" + hex.EncodeToString(nonce[:]) + ".tmp"
	if strings.HasSuffix(strings.ToLower(name), ".json") || !strings.HasPrefix(name, ".onboarding-stage-") {
		return "", errors.New("invalid onboarding stage filename")
	}
	return name, nil
}

func checkOnboardingDestNames(destDir *os.File, project, target string, publishedStage *approval.OnboardingFileID) error {
	wantProposed, wantActive := project+".proposed.json", project+".json"
	if target != wantProposed {
		return fmt.Errorf("unexpected proposal target %q", target)
	}
	entries, err := readOnboardingDirEntries(destDir)
	if err != nil {
		return err
	}
	var st unix.Stat_t
	if slices.ContainsFunc(entries, func(e string) bool { return strings.EqualFold(e, wantActive) }) ||
		!errors.Is(unix.Fstatat(int(destDir.Fd()), wantActive, &st, unix.AT_SYMLINK_NOFOLLOW), os.ErrNotExist) {
		return errors.New("active profile target collision")
	}
	if publishedStage == nil {
		if slices.ContainsFunc(entries, func(e string) bool { return strings.EqualFold(e, wantProposed) }) ||
			!errors.Is(unix.Fstatat(int(destDir.Fd()), wantProposed, &st, unix.AT_SYMLINK_NOFOLLOW), os.ErrNotExist) {
			return errors.New("proposed profile target collision")
		}
		return nil
	}
	foundExact := false
	for _, e := range entries {
		if strings.EqualFold(e, wantProposed) {
			if e != wantProposed {
				return errors.New("proposed profile case-alias collision")
			}
			foundExact = true
		}
	}
	if !foundExact || unix.Fstatat(int(destDir.Fd()), wantProposed, &st, unix.AT_SYMLINK_NOFOLLOW) != nil ||
		st.Mode&(unix.S_IFMT|0777) != (unix.S_IFREG|0600) || onboardingStatID(st) != *publishedStage {
		return errors.New("published proposal identity or mode drifted")
	}
	return nil
}

func verifyOnboardingFrozenProfileBytes(project, target, wantArtifact string, frozenBytes []byte) error {
	if !broker.ExecProjectOk(project) || target != project+".proposed.json" {
		return errors.New("invalid onboarding proposal project or target")
	}
	if len(frozenBytes) == 0 || len(frozenBytes) > previewReadCap || !bytes.HasSuffix(frozenBytes, []byte("\n")) ||
		serviceHash(frozenBytes) != wantArtifact {
		return errors.New("invalid frozen proposal bytes or digest")
	}
	parsed, err := broker.ParseExecProfile(frozenBytes)
	if err != nil || parsed.Project != project || parsed.Root != "." || parsed.Digest != wantArtifact {
		return errors.New("frozen proposal failed exec profile validation")
	}
	return nil
}

// stageAndLinkOnboardingFile stages frozenBytes at mode 0600 under a held destination FD,
// persists the staging inode before atomic no-replace Linkat, syncs the directory, unlinks
// only the proven private stage, syncs again, and verifies final contents, mode, inode and names.
func stageAndLinkOnboardingFile(
	destPath string,
	wantDestID approval.OnboardingFileID,
	actionID, project, target string,
	frozenBytes []byte,
	wantArtifact string,
	ops onboardingFileOps,
	gate func(onboardingPublishGate, *approval.OnboardingFileID) error,
	pinStage func(approval.OnboardingFileID) error,
) (approval.OnboardingFileID, []byte, error) {
	var zeroID approval.OnboardingFileID
	if err := verifyOnboardingFrozenProfileBytes(project, target, wantArtifact, frozenBytes); err != nil {
		return zeroID, nil, err
	}
	if wantDestID.Ino == 0 {
		return zeroID, nil, errors.New("invalid destination directory inode")
	}
	destDir, destID, err := openOnboardingDirExact(destPath)
	if err != nil {
		return zeroID, nil, err
	}
	defer destDir.Close()
	if destID != wantDestID {
		return zeroID, nil, errors.New("destination directory identity drifted")
	}
	if err := checkOnboardingDestNames(destDir, project, target, nil); err != nil {
		return zeroID, nil, err
	}
	stageName, err := newOnboardingStageName(actionID)
	if err != nil {
		return zeroID, nil, err
	}
	checkDestFD := func() error {
		var dst unix.Stat_t
		if err := ops.fstat(int(destDir.Fd()), &dst); err != nil || dst.Mode&unix.S_IFMT != unix.S_IFDIR || onboardingStatID(dst) != wantDestID {
			return errors.New("held destination directory drifted")
		}
		return nil
	}

	if err := gate(gateBeforeCreate, nil); err != nil {
		return zeroID, nil, err
	}
	if err := checkDestFD(); err != nil {
		return zeroID, nil, err
	}
	sfd, err := ops.openat(int(destDir.Fd()), stageName, unix.O_RDWR|unix.O_CREAT|unix.O_EXCL|unix.O_NOFOLLOW|unix.O_CLOEXEC, 0600)
	if err != nil {
		return zeroID, nil, err
	}
	stageFile := os.NewFile(uintptr(sfd), stageName)
	defer func() {
		if stageFile != nil {
			_ = stageFile.Close()
		}
	}()
	var st unix.Stat_t
	if err := ops.fstat(int(stageFile.Fd()), &st); err != nil || st.Mode&unix.S_IFMT != unix.S_IFREG ||
		st.Ino == 0 || uint64(st.Dev) != wantDestID.Dev || st.Nlink != 1 {
		return zeroID, nil, errors.New("created stage file identity invalid")
	}
	stageID := onboardingStatID(st)

	if err := gate(gateBeforeChmod, nil); err != nil {
		return zeroID, nil, err
	}
	if err := ops.fchmod(int(stageFile.Fd()), 0600); err != nil {
		return zeroID, nil, err
	}
	if err := ops.fstat(int(stageFile.Fd()), &st); err != nil || onboardingStatID(st) != stageID ||
		st.Mode&(unix.S_IFMT|0777) != (unix.S_IFREG|0600) {
		return zeroID, nil, errors.New("stage file mode verification failed")
	}

	if err := gate(gateBeforeWrite, nil); err != nil {
		return zeroID, nil, err
	}
	n, err := ops.write(stageFile, frozenBytes)
	if err != nil || n != len(frozenBytes) {
		return zeroID, nil, errors.New("stage file write incomplete")
	}

	if err := gate(gateBeforeSyncStage, nil); err != nil {
		return zeroID, nil, err
	}
	if err := ops.fsyncFile(int(stageFile.Fd())); err != nil {
		return zeroID, nil, err
	}
	if err := ops.fstat(int(stageFile.Fd()), &st); err != nil || onboardingStatID(st) != stageID ||
		st.Mode&(unix.S_IFMT|0777) != (unix.S_IFREG|0600) || st.Size != int64(len(frozenBytes)) || st.Nlink != 1 {
		return zeroID, nil, errors.New("stage file post-sync stat invalid")
	}

	if err := gate(gateBeforePinStage, nil); err != nil {
		return zeroID, nil, err
	}
	if err := pinStage(stageID); err != nil {
		return zeroID, nil, err
	}

	if err := gate(gateBeforeLink, nil); err != nil {
		return zeroID, nil, err
	}
	if err := checkDestFD(); err != nil {
		return zeroID, nil, err
	}
	if err := checkOnboardingDestNames(destDir, project, target, nil); err != nil {
		return zeroID, nil, err
	}
	if err := ops.fstat(int(stageFile.Fd()), &st); err != nil || onboardingStatID(st) != stageID ||
		st.Mode&(unix.S_IFMT|0777) != (unix.S_IFREG|0600) || st.Size != int64(len(frozenBytes)) || st.Nlink != 1 {
		return zeroID, nil, errors.New("private stage witness drifted before link")
	}
	stageBack, stageEntryID, err := readOnboardingRegularAt(destDir, stageName, int64(previewReadCap))
	if err != nil || stageEntryID != stageID || !bytes.Equal(stageBack, frozenBytes) {
		return zeroID, nil, errors.New("private stage readback mismatch before link")
	}
	if err := ops.linkat(int(destDir.Fd()), stageName, int(destDir.Fd()), target, 0); err != nil {
		return zeroID, nil, err
	}

	if err := gate(gateBeforeSyncLink, &stageID); err != nil {
		return zeroID, nil, err
	}
	if err := ops.fsyncDir(int(destDir.Fd())); err != nil {
		return zeroID, nil, err
	}

	if err := gate(gateBeforeCleanup, &stageID); err != nil {
		return zeroID, nil, err
	}
	var stageEntrySt unix.Stat_t
	exactStage, eerr := dirHasExactEntry(destDir, stageName)
	if eerr != nil || !exactStage ||
		unix.Fstatat(int(destDir.Fd()), stageName, &stageEntrySt, unix.AT_SYMLINK_NOFOLLOW) != nil ||
		stageEntrySt.Mode&(unix.S_IFMT|0777) != (unix.S_IFREG|0600) || onboardingStatID(stageEntrySt) != stageID {
		return zeroID, nil, errors.New("private stage identity unverified before cleanup")
	}
	if err := ops.unlinkat(int(destDir.Fd()), stageName, 0); err != nil {
		return zeroID, nil, err
	}

	if err := gate(gateBeforeSyncClean, &stageID); err != nil {
		return zeroID, nil, err
	}
	if err := ops.fsyncDir(int(destDir.Fd())); err != nil {
		return zeroID, nil, err
	}

	if err := ops.fstat(int(stageFile.Fd()), &st); err != nil || onboardingStatID(st) != stageID ||
		st.Mode&(unix.S_IFMT|0777) != (unix.S_IFREG|0600) || st.Size != int64(len(frozenBytes)) || st.Nlink != 1 {
		return zeroID, nil, errors.New("stage witness post-cleanup state invalid")
	}
	if err := stageFile.Close(); err != nil {
		stageFile = nil
		return zeroID, nil, err
	}
	stageFile = nil

	if err := checkDestFD(); err != nil {
		return zeroID, nil, err
	}
	entries, err := readOnboardingDirEntries(destDir)
	if err != nil {
		return zeroID, nil, err
	}
	if slices.Contains(entries, stageName) ||
		!errors.Is(unix.Fstatat(int(destDir.Fd()), stageName, &stageEntrySt, unix.AT_SYMLINK_NOFOLLOW), os.ErrNotExist) {
		return zeroID, nil, errors.New("private stage entry remained after cleanup")
	}
	if err := checkOnboardingDestNames(destDir, project, target, &stageID); err != nil {
		return zeroID, nil, err
	}
	tf, tst, err := openOnboardingRegularAt(destDir, target)
	if err != nil {
		return zeroID, nil, err
	}
	_ = tf.Close()
	if onboardingStatID(tst) != stageID || tst.Mode&(unix.S_IFMT|0777) != (unix.S_IFREG|0600) ||
		tst.Nlink != 1 || tst.Size != int64(len(frozenBytes)) {
		return zeroID, nil, errors.New("installed proposal stat mismatch")
	}
	finalBytes, finalID, err := readOnboardingRegularAt(destDir, target, int64(previewReadCap))
	if err != nil || finalID != stageID || !bytes.Equal(finalBytes, frozenBytes) {
		return zeroID, nil, errors.New("installed proposal readback mismatch")
	}
	return stageID, finalBytes, nil
}
