package main

import (
	"bytes"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"os"
	"slices"
	"strings"

	"github.com/sunholo-data/ailang-world/host/approval"
	"github.com/sunholo-data/ailang-world/host/broker"
	"github.com/sunholo-data/ailang-world/host/verbs"
	"golang.org/x/sys/unix"
)

const onboardingStagePrefix = ".onboarding-stage."

type onboardingFileOps struct {
	openat   func(dirfd int, path string, flags int, mode uint32) (int, error)
	write    func(f *os.File, b []byte) (int, error)
	fchmod   func(fd int, mode uint32) error
	fsync    func(fd int) error
	fstat    func(fd int, st *unix.Stat_t) error
	fstatat  func(dirfd int, path string, st *unix.Stat_t, flags int) error
	linkat   func(olddirfd int, oldpath string, newdirfd int, newpath string, flags int) error
	unlinkat func(dirfd int, path string, flags int) error
}

func defaultOnboardingFileOps() onboardingFileOps {
	return onboardingFileOps{
		openat:   unix.Openat,
		write:    func(f *os.File, b []byte) (int, error) { return f.Write(b) },
		fchmod:   unix.Fchmod,
		fsync:    unix.Fsync,
		fstat:    unix.Fstat,
		fstatat:  unix.Fstatat,
		linkat:   unix.Linkat,
		unlinkat: unix.Unlinkat,
	}
}

func onboardingTargetNames(target string) (project, active string, err error) {
	if !strings.HasSuffix(target, ".proposed.json") || strings.Contains(target, "/") {
		return "", "", errors.New("onboarding target must be <project>.proposed.json")
	}
	project = strings.TrimSuffix(target, ".proposed.json")
	if !broker.ExecProjectOk(project) || !verbs.EpisodeIDPattern.MatchString(project) {
		return "", "", errors.New("invalid onboarding project name")
	}
	return project, project + ".json", nil
}

func verifyOnboardingInstalledFile(destDir *os.File, destID approval.OnboardingFileID, uid int, wantID approval.OnboardingFileID,
	stageName, target, activeName string, artifact []byte, ops onboardingFileOps, requireUnlinkedStage bool) ([]byte, error) {
	dfd := int(destDir.Fd())
	var dst unix.Stat_t
	if ops.fstat(dfd, &dst) != nil || dst.Mode&unix.S_IFMT != unix.S_IFDIR || onboardingStatID(dst) != destID || int(dst.Uid) != uid {
		return nil, errors.New("destination directory identity changed")
	}
	if requireUnlinkedStage && stageName != "" {
		var sst unix.Stat_t
		if !errors.Is(ops.fstatat(dfd, stageName, &sst, unix.AT_SYMLINK_NOFOLLOW), os.ErrNotExist) {
			return nil, errors.New("private stage still present")
		}
	}
	entries, err := readOnboardingDirEntries(destDir)
	if err != nil {
		return nil, err
	}
	exactTarget, foldTarget, foldActive := 0, 0, 0
	for _, e := range entries {
		if e == target {
			exactTarget++
		}
		if strings.EqualFold(e, target) {
			foldTarget++
		}
		if strings.EqualFold(e, activeName) {
			foldActive++
		}
	}
	var ast unix.Stat_t
	if exactTarget != 1 || foldTarget != 1 || foldActive != 0 ||
		!errors.Is(ops.fstatat(dfd, activeName, &ast, unix.AT_SYMLINK_NOFOLLOW), os.ErrNotExist) {
		return nil, errors.New("competing target or active profile entry present")
	}
	tfd, err := ops.openat(dfd, target, unix.O_RDONLY|unix.O_NOFOLLOW|unix.O_NONBLOCK|unix.O_CLOEXEC, 0)
	if err != nil {
		return nil, err
	}
	tf := os.NewFile(uintptr(tfd), target)
	defer tf.Close()
	var tst unix.Stat_t
	if ops.fstat(tfd, &tst) != nil || tst.Mode&(unix.S_IFMT|0777) != (unix.S_IFREG|0600) ||
		int(tst.Uid) != uid || onboardingStatID(tst) != wantID || tst.Size != int64(len(artifact)) ||
		(requireUnlinkedStage && tst.Nlink != 1) || tst.Nlink < 1 {
		return nil, errors.New("installed file metadata or inode mismatch")
	}
	data, err := io.ReadAll(io.LimitReader(tf, int64(previewReadCap)+1))
	if err != nil || !bytes.Equal(data, artifact) {
		return nil, errors.New("installed file bytes mismatch")
	}
	return data, nil
}

func stageAndPublishOnboardingFile(destDir *os.File, destID approval.OnboardingFileID, uid int, actionID, target string,
	artifact []byte, ops onboardingFileOps, pinStage func(uint64) error, gate func(string) error) (approval.OnboardingFileID, []byte, error) {
	var zeroID approval.OnboardingFileID
	_, activeName, err := onboardingTargetNames(target)
	if err != nil || destDir == nil || destID.Ino == 0 || len(artifact) == 0 || len(artifact) > previewReadCap || !bytes.HasSuffix(artifact, []byte("\n")) {
		return zeroID, nil, errors.New("invalid onboarding publication inputs")
	}
	dfd := int(destDir.Fd())
	var dst unix.Stat_t
	if ops.fstat(dfd, &dst) != nil || dst.Mode&unix.S_IFMT != unix.S_IFDIR || onboardingStatID(dst) != destID || int(dst.Uid) != uid {
		return zeroID, nil, errors.New("destination directory invalid")
	}
	var nonce [8]byte
	if _, err := io.ReadFull(rand.Reader, nonce[:]); err != nil {
		return zeroID, nil, err
	}
	stageName := fmt.Sprintf("%s%s.%s.tmp", onboardingStagePrefix, actionID, hex.EncodeToString(nonce[:]))
	if err := gate("stage-open"); err != nil {
		return zeroID, nil, err
	}
	sfd, err := ops.openat(dfd, stageName, unix.O_RDWR|unix.O_CREAT|unix.O_EXCL|unix.O_NOFOLLOW|unix.O_CLOEXEC, 0600)
	if err != nil {
		return zeroID, nil, err
	}
	sf := os.NewFile(uintptr(sfd), stageName)
	defer func() {
		if sf != nil {
			_ = sf.Close()
		}
	}()
	if err := gate("stage-chmod"); err != nil {
		return zeroID, nil, err
	}
	var st unix.Stat_t
	if ops.fchmod(sfd, 0600) != nil || ops.fstat(sfd, &st) != nil ||
		st.Mode&(unix.S_IFMT|0777) != (unix.S_IFREG|0600) || int(st.Uid) != uid || st.Ino == 0 || uint64(st.Dev) != destID.Dev {
		return zeroID, nil, errors.New("stage chmod or mode verification failed")
	}
	if err := gate("stage-write"); err != nil {
		return zeroID, nil, err
	}
	if n, err := ops.write(sf, artifact); err != nil || n != len(artifact) {
		return zeroID, nil, errors.New("stage write incomplete")
	}
	if err := gate("stage-sync"); err != nil {
		return zeroID, nil, err
	}
	if ops.fsync(sfd) != nil || ops.fstat(sfd, &st) != nil ||
		st.Mode&(unix.S_IFMT|0777) != (unix.S_IFREG|0600) || int(st.Uid) != uid ||
		st.Size != int64(len(artifact)) || st.Ino == 0 || uint64(st.Dev) != destID.Dev {
		return zeroID, nil, errors.New("stage fsync or stat verification failed")
	}
	stageID := onboardingStatID(st)
	if err := gate("stage-pin"); err != nil {
		return zeroID, nil, err
	}
	if err := pinStage(stageID.Ino); err != nil {
		return zeroID, nil, err
	}
	if err := gate("link"); err != nil {
		return zeroID, nil, err
	}
	var st1, st2, cst unix.Stat_t
	stageBytes, rErr := io.ReadAll(io.NewSectionReader(sf, 0, int64(len(artifact))+1))
	entries, eErr := readOnboardingDirEntries(destDir)
	if rErr != nil || eErr != nil || !bytes.Equal(stageBytes, artifact) ||
		ops.fstat(sfd, &st1) != nil || ops.fstatat(dfd, stageName, &st2, unix.AT_SYMLINK_NOFOLLOW) != nil ||
		onboardingStatID(st1) != stageID || onboardingStatID(st2) != stageID ||
		st1.Mode&(unix.S_IFMT|0777) != (unix.S_IFREG|0600) || st2.Mode&(unix.S_IFMT|0777) != (unix.S_IFREG|0600) ||
		int(st1.Uid) != uid || st1.Size != int64(len(artifact)) ||
		slices.ContainsFunc(entries, func(e string) bool { return strings.EqualFold(e, target) || strings.EqualFold(e, activeName) }) ||
		!errors.Is(ops.fstatat(dfd, target, &cst, unix.AT_SYMLINK_NOFOLLOW), os.ErrNotExist) ||
		!errors.Is(ops.fstatat(dfd, activeName, &cst, unix.AT_SYMLINK_NOFOLLOW), os.ErrNotExist) {
		return zeroID, nil, errors.New("pre-link stage witness or target check failed")
	}
	if err := ops.linkat(dfd, stageName, dfd, target, 0); err != nil {
		return zeroID, nil, err
	}
	if err := gate("dir-sync-1"); err != nil {
		return zeroID, nil, err
	}
	if err := ops.fsync(dfd); err != nil {
		return zeroID, nil, err
	}
	if err := gate("stage-unlink"); err != nil {
		return zeroID, nil, err
	}
	var ust unix.Stat_t
	if ops.fstatat(dfd, stageName, &ust, unix.AT_SYMLINK_NOFOLLOW) != nil ||
		onboardingStatID(ust) != stageID || ust.Mode&unix.S_IFMT != unix.S_IFREG {
		return zeroID, nil, errors.New("stage witness drifted before unlink")
	}
	if err := ops.unlinkat(dfd, stageName, 0); err != nil {
		return zeroID, nil, err
	}
	if err := gate("dir-sync-2"); err != nil {
		return zeroID, nil, err
	}
	if err := ops.fsync(dfd); err != nil {
		return zeroID, nil, err
	}
	clErr := sf.Close()
	sf = nil
	if clErr != nil {
		return zeroID, nil, clErr
	}
	readback, err := verifyOnboardingInstalledFile(destDir, destID, uid, stageID, stageName, target, activeName, artifact, ops, true)
	if err != nil {
		return zeroID, nil, err
	}
	return stageID, readback, nil
}
