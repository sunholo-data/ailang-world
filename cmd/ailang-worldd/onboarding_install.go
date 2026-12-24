package main

import (
	"bytes"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"

	"golang.org/x/sys/unix"
)

const (
	onboardingConfigSchema = "world/onboarding-config/v1"
	onboardingPolicyFile   = "onboarding.json"
)

type onboardingRootSpec struct {
	Name string `json:"name"`
	Path string `json:"path"`
}

type onboardingGoSpec struct {
	Version  string `json:"version"`
	Goroot   string `json:"goroot"`
	ModCache string `json:"mod_cache"`
}

type onboardingInstallConfig struct {
	Schema string               `json:"schema"`
	Roots  []onboardingRootSpec `json:"roots"`
	Go     []onboardingGoSpec   `json:"go"`
}

func openOnboardingRunnerDir(e serviceEnv, snap onboardingServiceSnapshot) (*os.File, string, error) {
	runnerDir := filepath.Dir(e.runnerPaths().Record)
	if err := runnerPath(snap.Anchor, runnerDir, snap.UID, true, 0700); err != nil {
		return nil, "", err
	}
	df, id, err := openOnboardingDirExact(runnerDir)
	if err != nil {
		return nil, "", err
	}
	var st unix.Stat_t
	if unix.Fstat(int(df.Fd()), &st) != nil || onboardingStatID(st) != id || st.Mode&(unix.S_IFMT|0777) != (unix.S_IFDIR|0700) || int(st.Uid) != snap.UID {
		_ = df.Close()
		return nil, "", errors.New("runner state directory must be operator-owned 0700")
	}
	return df, runnerDir, nil
}

func readOnboardingPolicyBytesAt(dir *os.File, uid int) ([]byte, error) {
	var st unix.Stat_t
	if err := unix.Fstatat(int(dir.Fd()), onboardingPolicyFile, &st, unix.AT_SYMLINK_NOFOLLOW); err != nil ||
		st.Mode&(unix.S_IFMT|0777) != (unix.S_IFREG|0600) || int(st.Uid) != uid {
		return nil, errors.New("onboarding.json must be an operator-owned 0600 regular file")
	}
	raw, id, err := readOnboardingRegularAt(dir, onboardingPolicyFile, onboardingPolicyMaxBytes)
	if err != nil || id != onboardingStatID(st) {
		return nil, errors.New("onboarding.json unreadable or changed during read")
	}
	return raw, nil
}

func (e serviceEnv) readInstalledOnboardingPolicy(liveHealth bool) (onboardingValidatedPolicy, error) {
	var out onboardingValidatedPolicy
	snap, err := e.installedOnboardingService()
	if err != nil {
		return out, err
	}
	df, _, err := openOnboardingRunnerDir(e, snap)
	if err != nil {
		return out, err
	}
	defer df.Close()
	raw, err := readOnboardingPolicyBytesAt(df, snap.UID)
	if err != nil {
		return out, err
	}
	return e.validateOnboardingPolicy(raw, liveHealth)
}

func (e serviceEnv) installOnboardingPolicy(configRaw []byte) (onboardingValidatedPolicy, string, error) {
	var out onboardingValidatedPolicy
	var cfg onboardingInstallConfig
	if strictOnboardingJSON(configRaw, onboardingPolicyMaxBytes, &cfg) != nil || cfg.Schema != onboardingConfigSchema ||
		len(cfg.Roots) < 1 || len(cfg.Roots) > 32 || len(cfg.Go) < 1 || len(cfg.Go) > 8 {
		return out, "", errors.New("invalid onboarding install config")
	}
	snap, err := e.installedOnboardingService()
	if err != nil {
		return out, "", err
	}
	if _, err := e.checkOnboardingHealth(snap); err != nil {
		return out, "", err
	}
	rc, _, err := e.installedRunner()
	if err != nil || rc.UID != snap.UID || rc.Home != snap.Home || rc.World != snap.World || rc.Credentials != snap.Credentials || rc.Address != snap.Service.Address {
		return out, "", errors.New("installed runner differs from World service")
	}
	if _, err := e.controller.Print(e.domain, runnerLabel); !errors.Is(err, errServiceNotLoaded) {
		return out, "", errors.New("operator runner must be stopped")
	}
	df, runnerDir, err := openOnboardingRunnerDir(e, snap)
	if err != nil {
		return out, "", err
	}
	defer df.Close()
	lock, err := runnerLifecycleLock(runnerDir)
	if err != nil {
		return out, "", err
	}
	defer lock.Close()
	var est unix.Stat_t
	if err := unix.Fstatat(int(df.Fd()), onboardingPolicyFile, &est, unix.AT_SYMLINK_NOFOLLOW); err == nil {
		if est.Mode&unix.S_IFMT != unix.S_IFREG || int(est.Uid) != snap.UID {
			return out, "", errors.New("existing onboarding.json is not regular")
		}
	} else if !errors.Is(err, os.ErrNotExist) {
		return out, "", err
	}
	profF, profID, err1 := openOnboardingDirExact(snap.ProfilesDir)
	if err1 == nil {
		_ = profF.Close()
	}
	presF, presID, err2 := openOnboardingDirExact(snap.PresetsDir)
	if err2 == nil {
		_ = presF.Close()
	}
	if err1 != nil || err2 != nil {
		return out, "", errors.Join(err1, err2)
	}
	roots := make([]onboardingRoot, 0, len(cfg.Roots))
	for _, r := range cfg.Roots {
		_, ok := onboardingCleanAbsSegments(r.Path)
		canon, err := filepath.EvalSymlinks(r.Path)
		if !ok || err != nil {
			return out, "", errors.New("invalid root path")
		}
		rf, rid, err := openOnboardingDirExact(canon)
		if err != nil {
			return out, "", err
		}
		_ = rf.Close()
		roots = append(roots, onboardingRoot{Name: r.Name, Path: canon, ID: rid})
	}
	pins := make([]onboardingGoPin, 0, len(cfg.Go))
	for _, g := range cfg.Go {
		_, gOK := onboardingCleanAbsSegments(g.Goroot)
		_, mOK := onboardingCleanAbsSegments(g.ModCache)
		grCanon, gErr := filepath.EvalSymlinks(g.Goroot)
		mcCanon, mErr := filepath.EvalSymlinks(g.ModCache)
		if !gOK || !mOK || gErr != nil || mErr != nil {
			return out, "", errors.New("invalid Go toolchain path")
		}
		pin, err := captureOnboardingGoPin(grCanon, mcCanon, g.Version)
		if err != nil {
			return out, "", err
		}
		pins = append(pins, pin)
	}
	raw, _ := json.MarshalIndent(onboardingPolicy{
		Schema: onboardingPolicySchema, Store: snap.Credentials, Service: snap.Service,
		ProfilesDir: snap.ProfilesDir, ProfilesID: profID, PresetsDir: snap.PresetsDir, PresetsID: presID,
		Roots: roots, Go: pins,
	}, "", "  ")
	raw = append(raw, '\n')
	validated, err := e.validateOnboardingPolicy(raw, true)
	if err != nil {
		return out, "", err
	}
	var nonce [8]byte
	_, _ = rand.Read(nonce[:])
	stage := ".onboarding.stage." + hex.EncodeToString(nonce[:])
	sfd, err := unix.Openat(int(df.Fd()), stage, unix.O_WRONLY|unix.O_CREAT|unix.O_EXCL|unix.O_NOFOLLOW|unix.O_CLOEXEC, 0600)
	if err != nil {
		return out, "", err
	}
	sf := os.NewFile(uintptr(sfd), stage)
	n, wErr := sf.Write(raw)
	cErr, sErr := sf.Chmod(0600), sf.Sync()
	clErr := sf.Close()
	if wErr != nil || n != len(raw) || cErr != nil || sErr != nil || clErr != nil {
		_ = unix.Unlinkat(int(df.Fd()), stage, 0)
		return out, "", errors.New("stage write failed")
	}
	target := filepath.Join(runnerDir, onboardingPolicyFile)
	e.note(target)
	if err := unix.Renameat(int(df.Fd()), stage, int(df.Fd()), onboardingPolicyFile); err != nil {
		_ = unix.Unlinkat(int(df.Fd()), stage, 0)
		return out, "", err
	}
	if back, err := readOnboardingPolicyBytesAt(df, snap.UID); df.Sync() != nil || err != nil || !bytes.Equal(back, raw) {
		return out, "", errors.New("installed policy readback mismatch")
	}
	return validated, target, nil
}
