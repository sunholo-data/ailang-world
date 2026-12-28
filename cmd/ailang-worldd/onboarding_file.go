package main

import (
	"bytes"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"os"
	"slices"
	"strings"

	"github.com/sunholo-data/ailang-world/host/approval"
	"github.com/sunholo-data/ailang-world/host/broker"
	"golang.org/x/sys/unix"
)

const (
	onboardingStagePrefix = ".onboarding-stage."
	onboardingStageSuffix = ".tmp"
)

type onboardingFileOps struct {
	openat   func(dirfd int, path string, flags int, mode uint32) (int, error)
	fchmod   func(fd int, mode uint32) error
	write    func(fd int, p []byte) (int, error)
	fsync    func(fd int) error
	fstat    func(fd int, st *unix.Stat_t) error
	fstatat  func(dirfd int, path string, st *unix.Stat_t, flags int) error
	linkat   func(olddirfd int, oldpath string, newdirfd int, newpath string, flags int) error
	unlinkat func(dirfd int, path string, flags int) error
}

func defaultOnboardingFileOps(in onboardingFileOps) onboardingFileOps {
	if in.openat == nil {
		in.openat = unix.Openat
	}
	if in.fchmod == nil {
		in.fchmod = unix.Fchmod
	}
	if in.write == nil {
		in.write = unix.Write
	}
	if in.fsync == nil {
		in.fsync = unix.Fsync
	}
	if in.fstat == nil {
		in.fstat = unix.Fstat
	}
	if in.fstatat == nil {
		in.fstatat = unix.Fstatat
	}
	if in.linkat == nil {
		in.linkat = unix.Linkat
	}
	if in.unlinkat == nil {
		in.unlinkat = unix.Unlinkat
	}
	return in
}

func onboardingStageName(actionID string, rng io.Reader) (string, error) {
	if rng == nil {
		rng = rand.Reader
	}
	var raw [16]byte
	if _, err := io.ReadFull(rng, raw[:]); err != nil {
		return "", err
	}
	name := onboardingStagePrefix + actionID + "." + hex.EncodeToString(raw[:]) + onboardingStageSuffix
	if !strings.HasPrefix(name, onboardingStagePrefix) || !strings.HasSuffix(name, onboardingStageSuffix) || strings.HasSuffix(name, ".json") {
		return "", errors.New("invalid onboarding staging filename")
	}
	return name, nil
}

func writeAllOnboardingFD(fd int, data []byte, ops onboardingFileOps) error {
	for len(data) > 0 {
		n, err := ops.write(fd, data)
		if err != nil {
			return err
		}
		if n <= 0 || n > len(data) {
			return io.ErrShortWrite
		}
		data = data[n:]
	}
	return nil
}

func preadBoundedOnboardingFD(fd int, capBytes int64) ([]byte, error) {
	var out []byte
	buf := make([]byte, 4096)
	var off int64
	for {
		n, err := unix.Pread(fd, buf, off)
		if n > 0 {
			out = append(out, buf[:n]...)
			off += int64(n)
			if int64(len(out)) > capBytes {
				return nil, fmt.Errorf("file exceeds %d bytes", capBytes)
			}
		}
		if err != nil {
			return nil, err
		}
		if n == 0 {
			return out, nil
		}
	}
}

func openOnboardingDestDir(pol onboardingValidatedPolicy, action approval.OnboardingAction) (*os.File, approval.OnboardingFileID, error) {
	if action.Kind != approval.OnboardingProfilePropose || action.Profile == nil ||
		!broker.ExecProjectOk(action.Profile.Project) ||
		action.Target != action.Profile.Project+".proposed.json" ||
		action.Destination != pol.ProfilesDir || action.DestinationID != pol.ProfilesID {
		return nil, approval.OnboardingFileID{}, errors.New("onboarding destination or target mismatch")
	}
	df, id, err := openOnboardingDirExact(action.Destination)
	if err != nil {
		return nil, approval.OnboardingFileID{}, err
	}
	if id != action.DestinationID || id != pol.ProfilesID {
		_ = df.Close()
		return nil, approval.OnboardingFileID{}, errors.New("onboarding destination identity drifted")
	}
	return df, id, nil
}

func checkOnboardingDestFree(destDir *os.File, project, target string, ops onboardingFileOps) error {
	wantActive := project + ".json"
	if target != project+".proposed.json" {
		return errors.New("onboarding target must be proposed filename")
	}
	entries, err := readOnboardingDirEntries(destDir)
	if err != nil {
		return err
	}
	if slices.ContainsFunc(entries, func(e string) bool { return strings.EqualFold(e, target) || strings.EqualFold(e, wantActive) }) {
		return errors.New("onboarding destination target or active file already exists")
	}
	var st unix.Stat_t
	dirFD := int(destDir.Fd())
	if !errors.Is(ops.fstatat(dirFD, target, &st, unix.AT_SYMLINK_NOFOLLOW), os.ErrNotExist) {
		return errors.New("onboarding destination target exists")
	}
	if !errors.Is(ops.fstatat(dirFD, wantActive, &st, unix.AT_SYMLINK_NOFOLLOW), os.ErrNotExist) {
		return errors.New("onboarding active profile exists")
	}
	return nil
}

func verifyOnboardingRegularFD(fd int, wantDev, wantIno uint64, wantUID int, wantBytes []byte, ops onboardingFileOps) (approval.OnboardingFileID, error) {
	var st unix.Stat_t
	if err := ops.fstat(fd, &st); err != nil {
		return approval.OnboardingFileID{}, err
	}
	id := onboardingStatID(st)
	if st.Mode&(unix.S_IFMT|0777) != (unix.S_IFREG|0600) || int(st.Uid) != wantUID ||
		id.Ino == 0 || id.Dev != wantDev || (wantIno != 0 && id.Ino != wantIno) ||
		st.Size != int64(len(wantBytes)) {
		return approval.OnboardingFileID{}, errors.New("onboarding file mode, owner, size or identity mismatch")
	}
	got, err := preadBoundedOnboardingFD(fd, int64(previewReadCap))
	if err != nil || len(got) > previewReadCap || !bytes.Equal(got, wantBytes) || sha256.Sum256(got) != sha256.Sum256(wantBytes) {
		return approval.OnboardingFileID{}, errors.New("onboarding file bytes mismatch")
	}
	var st2 unix.Stat_t
	if err := ops.fstat(fd, &st2); err != nil || onboardingStatID(st2) != id || st2.Mode&(unix.S_IFMT|0777) != (unix.S_IFREG|0600) {
		return approval.OnboardingFileID{}, errors.New("onboarding file changed during readback")
	}
	return id, nil
}

func verifyOnboardingPublishedTarget(destDir *os.File, destID approval.OnboardingFileID, uid int, project, target string, wantIno uint64, wantBytes []byte, ops onboardingFileOps) (approval.OnboardingFileID, []byte, error) {
	wantActive := project + ".json"
	if target != project+".proposed.json" {
		return approval.OnboardingFileID{}, nil, errors.New("onboarding target must be proposed filename")
	}
	entries, err := readOnboardingDirEntries(destDir)
	if err != nil {
		return approval.OnboardingFileID{}, nil, err
	}
	foundExact := false
	for _, e := range entries {
		if e == target {
			foundExact = true
			continue
		}
		if strings.EqualFold(e, target) || strings.EqualFold(e, wantActive) {
			return approval.OnboardingFileID{}, nil, errors.New("competing onboarding destination name present")
		}
	}
	if !foundExact {
		return approval.OnboardingFileID{}, nil, os.ErrNotExist
	}
	var st unix.Stat_t
	if !errors.Is(ops.fstatat(int(destDir.Fd()), wantActive, &st, unix.AT_SYMLINK_NOFOLLOW), os.ErrNotExist) {
		return approval.OnboardingFileID{}, nil, errors.New("competing active profile present")
	}
	f, _, err := openOnboardingRegularAt(destDir, target)
	if err != nil {
		return approval.OnboardingFileID{}, nil, err
	}
	defer f.Close()
	id, err := verifyOnboardingRegularFD(int(f.Fd()), destID.Dev, wantIno, uid, wantBytes, ops)
	if err != nil {
		return approval.OnboardingFileID{}, nil, err
	}
	return id, bytes.Clone(wantBytes), nil
}

func stageAndPublishOnboardingFile(
	destDir *os.File,
	destID approval.OnboardingFileID,
	uid int,
	action approval.OnboardingAction,
	frozen []byte,
	ops onboardingFileOps,
	rng io.Reader,
	guard func(gate string, rewalk bool) error,
	pinStage func(ino uint64) error,
	afterStep func(step string) error,
) (approval.OnboardingFileID, []byte, error) {
	ops = defaultOnboardingFileOps(ops)
	dirFD := int(destDir.Fd())
	if err := guard("create", false); err != nil {
		return approval.OnboardingFileID{}, nil, err
	}
	stageName, err := onboardingStageName(action.ID, rng)
	if err != nil {
		return approval.OnboardingFileID{}, nil, err
	}
	stageFD, err := ops.openat(dirFD, stageName, unix.O_RDWR|unix.O_CREAT|unix.O_EXCL|unix.O_NOFOLLOW|unix.O_CLOEXEC, 0600)
	if err != nil {
		return approval.OnboardingFileID{}, nil, err
	}
	stageFile := os.NewFile(uintptr(stageFD), stageName)
	defer stageFile.Close()

	if err := guard("chmod", false); err != nil {
		return approval.OnboardingFileID{}, nil, err
	}
	if err := ops.fchmod(stageFD, 0600); err != nil {
		return approval.OnboardingFileID{}, nil, err
	}
	var st unix.Stat_t
	if err := ops.fstat(stageFD, &st); err != nil || st.Mode&(unix.S_IFMT|0777) != (unix.S_IFREG|0600) ||
		int(st.Uid) != uid || uint64(st.Dev) != destID.Dev || st.Ino == 0 {
		return approval.OnboardingFileID{}, nil, errors.New("onboarding stage mode or identity check failed")
	}

	if err := guard("write", false); err != nil {
		return approval.OnboardingFileID{}, nil, err
	}
	if err := writeAllOnboardingFD(stageFD, frozen, ops); err != nil {
		return approval.OnboardingFileID{}, nil, err
	}

	if err := guard("fsync_stage", false); err != nil {
		return approval.OnboardingFileID{}, nil, err
	}
	if err := ops.fsync(stageFD); err != nil {
		return approval.OnboardingFileID{}, nil, err
	}
	stageID, err := verifyOnboardingRegularFD(stageFD, destID.Dev, 0, uid, frozen, ops)
	if err != nil {
		return approval.OnboardingFileID{}, nil, err
	}

	if err := guard("stage_pin", false); err != nil {
		return approval.OnboardingFileID{}, nil, err
	}
	if err := pinStage(stageID.Ino); err != nil {
		return approval.OnboardingFileID{}, nil, err
	}
	if err := afterStep("stage_pin"); err != nil {
		return approval.OnboardingFileID{}, nil, err
	}

	if err := guard("link", true); err != nil {
		return approval.OnboardingFileID{}, nil, err
	}
	if _, err := verifyOnboardingRegularFD(stageFD, destID.Dev, stageID.Ino, uid, frozen, ops); err != nil {
		return approval.OnboardingFileID{}, nil, err
	}
	if err := ops.fstatat(dirFD, stageName, &st, unix.AT_SYMLINK_NOFOLLOW); err != nil || onboardingStatID(st) != stageID {
		return approval.OnboardingFileID{}, nil, errors.New("onboarding stage entry drifted before link")
	}
	if err := checkOnboardingDestFree(destDir, action.Profile.Project, action.Target, ops); err != nil {
		return approval.OnboardingFileID{}, nil, err
	}
	if err := ops.linkat(dirFD, stageName, dirFD, action.Target, 0); err != nil {
		return approval.OnboardingFileID{}, nil, err
	}
	if err := afterStep("link"); err != nil {
		return approval.OnboardingFileID{}, nil, err
	}

	if err := guard("fsync_dir_link", false); err != nil {
		return approval.OnboardingFileID{}, nil, err
	}
	if err := ops.fsync(dirFD); err != nil {
		return approval.OnboardingFileID{}, nil, err
	}
	if err := afterStep("fsync_dir_link"); err != nil {
		return approval.OnboardingFileID{}, nil, err
	}

	if err := guard("unlink_stage", false); err != nil {
		return approval.OnboardingFileID{}, nil, err
	}
	if err := ops.fstatat(dirFD, stageName, &st, unix.AT_SYMLINK_NOFOLLOW); err != nil ||
		onboardingStatID(st) != stageID || st.Nlink < 2 {
		return approval.OnboardingFileID{}, nil, errors.New("onboarding stage provenance missing before cleanup")
	}
	if err := ops.unlinkat(dirFD, stageName, 0); err != nil {
		return approval.OnboardingFileID{}, nil, err
	}
	if err := afterStep("unlink_stage"); err != nil {
		return approval.OnboardingFileID{}, nil, err
	}

	if err := guard("fsync_dir_clean", false); err != nil {
		return approval.OnboardingFileID{}, nil, err
	}
	if err := ops.fsync(dirFD); err != nil {
		return approval.OnboardingFileID{}, nil, err
	}
	if err := afterStep("fsync_dir_clean"); err != nil {
		return approval.OnboardingFileID{}, nil, err
	}

	return verifyOnboardingPublishedTarget(destDir, destID, uid, action.Profile.Project, action.Target, stageID.Ino, frozen, ops)
}
