package main

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"go/version"
	"io"
	"os"
	"path/filepath"
	"strings"

	"github.com/sunholo-data/ailang-world/host/approval"
	"github.com/sunholo-data/ailang-world/host/broker"
	"golang.org/x/sys/unix"
)

var onboardingExeReadCap int64 = 128 << 20

type onboardingExePin struct {
	ID     approval.OnboardingFileID `json:"id"`
	SHA256 string                    `json:"sha256"`
}

type onboardingGoPin struct {
	Version       string                    `json:"version"`
	Goroot        string                    `json:"goroot"`
	GorootID      approval.OnboardingFileID `json:"goroot_id"`
	BinID         approval.OnboardingFileID `json:"bin_id"`
	ModCache      string                    `json:"mod_cache"`
	ModCacheID    approval.OnboardingFileID `json:"mod_cache_id"`
	VersionSHA256 string                    `json:"version_sha256"`
	Go            onboardingExePin          `json:"go"`
	Gofmt         onboardingExePin          `json:"gofmt"`
	Digest        string                    `json:"digest"`
}

func (p onboardingGoPin) CatalogueDigest() string {
	p.Digest = ""
	raw, _ := json.Marshal(p)
	return serviceHash(raw)
}

type onboardingGoDraft struct {
	Bytes                              []byte
	Artifact, Project, Root, GoVersion string
	Toolchains                         []string
}

func openOnboardingDirExact(path string) (*os.File, approval.OnboardingFileID, error) {
	if _, ok := onboardingCleanAbsSegments(path); !ok {
		return nil, approval.OnboardingFileID{}, fmt.Errorf("unclean directory %q", path)
	}
	fd, err := unix.Open(path, onboardingDirFlags, 0)
	if err != nil {
		return nil, approval.OnboardingFileID{}, err
	}
	f := os.NewFile(uintptr(fd), path)
	var st unix.Stat_t
	if unix.Fstat(fd, &st) != nil || st.Mode&unix.S_IFMT != unix.S_IFDIR || st.Ino == 0 {
		_ = f.Close()
		return nil, approval.OnboardingFileID{}, fmt.Errorf("%s invalid directory", path)
	}
	if pfd, perr := unix.Open(filepath.Dir(path), onboardingDirFlags, 0); perr == nil {
		pf := os.NewFile(uintptr(pfd), filepath.Dir(path))
		exact, eerr := dirHasExactEntry(pf, filepath.Base(path))
		_ = pf.Close()
		if eerr != nil || !exact {
			_ = f.Close()
			return nil, approval.OnboardingFileID{}, fmt.Errorf("%s case alias", path)
		}
	}
	return f, onboardingStatID(st), nil
}

func readOnboardingDirEntries(dir *os.File) ([]string, error) {
	dup, err := unix.Dup(int(dir.Fd()))
	if err != nil {
		return nil, err
	}
	f := os.NewFile(uintptr(dup), dir.Name())
	defer f.Close()
	if _, err := unix.Seek(dup, 0, 0); err != nil {
		return nil, err
	}
	names, err := f.Readdirnames(4097)
	if err != nil && !errors.Is(err, io.EOF) || len(names) > 4096 {
		return nil, fmt.Errorf("readdir %s failed or exceeded 4096 entries", dir.Name())
	}
	return names, nil
}

func openOnboardingRegularAt(dir *os.File, name string) (*os.File, unix.Stat_t, error) {
	var st unix.Stat_t
	if exact, err := dirHasExactEntry(dir, name); err != nil || !exact {
		return nil, st, fmt.Errorf("%s missing exact entry", name)
	}
	fd, err := unix.Openat(int(dir.Fd()), name, unix.O_RDONLY|unix.O_NOFOLLOW|unix.O_NONBLOCK|unix.O_CLOEXEC, 0)
	if err != nil {
		return nil, st, err
	}
	f := os.NewFile(uintptr(fd), name)
	if unix.Fstat(fd, &st) != nil || st.Mode&unix.S_IFMT != unix.S_IFREG || st.Ino == 0 {
		_ = f.Close()
		return nil, st, fmt.Errorf("%s not regular", name)
	}
	return f, st, nil
}

func readOnboardingRegularAt(dir *os.File, name string, capBytes int64) ([]byte, approval.OnboardingFileID, error) {
	f, st, err := openOnboardingRegularAt(dir, name)
	if err != nil {
		return nil, approval.OnboardingFileID{}, err
	}
	defer f.Close()
	b, err := io.ReadAll(io.LimitReader(f, capBytes+1))
	if err != nil || int64(len(b)) > capBytes {
		return nil, approval.OnboardingFileID{}, fmt.Errorf("%s exceeds %d bytes", name, capBytes)
	}
	return b, onboardingStatID(st), nil
}

func hashOnboardingExeAt(dir *os.File, name string, capBytes int64) (onboardingExePin, error) {
	f, st, err := openOnboardingRegularAt(dir, name)
	if err != nil {
		return onboardingExePin{}, err
	}
	defer f.Close()
	h := sha256.New()
	n, err := io.Copy(h, io.LimitReader(f, capBytes+1))
	if st.Mode&0o111 == 0 || err != nil || n > capBytes {
		return onboardingExePin{}, fmt.Errorf("%s non-executable or oversize", name)
	}
	return onboardingExePin{ID: onboardingStatID(st), SHA256: "sha256:" + hex.EncodeToString(h.Sum(nil))}, nil
}

func captureOnboardingGoPin(goroot, modcache, ver string) (onboardingGoPin, error) {
	pin, _, err := probeOnboardingGoPin(goroot, modcache, ver)
	return pin, err
}

func probeOnboardingGoPin(goroot, modcache, ver string) (onboardingGoPin, []byte, error) {
	var pin onboardingGoPin
	if !version.IsValid(ver) || version.Lang(ver) == ver {
		return pin, nil, fmt.Errorf("invalid Go release %q", ver)
	}
	grFile, grID, err := openOnboardingDirExact(goroot)
	if err != nil {
		return pin, nil, err
	}
	defer grFile.Close()
	mcFile, mcID, err := openOnboardingDirExact(modcache)
	if err != nil {
		return pin, nil, err
	}
	defer mcFile.Close()
	exact, eerr := dirHasExactEntry(grFile, "bin")
	binFD, err := unix.Openat(int(grFile.Fd()), "bin", onboardingDirFlags, 0)
	if eerr != nil || !exact || err != nil {
		if err == nil {
			_ = unix.Close(binFD)
		}
		return pin, nil, errors.New("missing GOROOT/bin")
	}
	binFile := os.NewFile(uintptr(binFD), "bin")
	defer binFile.Close()
	var bst unix.Stat_t
	verBytes, _, verr := readOnboardingRegularAt(grFile, "VERSION", int64(previewReadCap))
	first, _, _ := strings.Cut(string(verBytes), "\n")
	if unix.Fstat(binFD, &bst) != nil || bst.Mode&unix.S_IFMT != unix.S_IFDIR || bst.Ino == 0 || verr != nil || strings.TrimSpace(first) != ver {
		return pin, nil, errors.New("invalid GOROOT/bin or VERSION")
	}
	goPin, gErr := hashOnboardingExeAt(binFile, "go", onboardingExeReadCap)
	fmtPin, fErr := hashOnboardingExeAt(binFile, "gofmt", onboardingExeReadCap)
	if gErr != nil || fErr != nil {
		return pin, nil, errors.Join(gErr, fErr)
	}
	pin = onboardingGoPin{Version: ver, Goroot: goroot, GorootID: grID, BinID: onboardingStatID(bst),
		ModCache: modcache, ModCacheID: mcID, VersionSHA256: serviceHash(verBytes), Go: goPin, Gofmt: fmtPin}
	pin.Digest = pin.CatalogueDigest()
	return pin, verBytes, nil
}

func verifyOnboardingGoPin(want onboardingGoPin) ([]byte, error) {
	got, verBytes, err := probeOnboardingGoPin(want.Goroot, want.ModCache, want.Version)
	if want.Digest == "" || want.Digest != want.CatalogueDigest() || err != nil || got != want {
		return nil, errors.New("Go toolchain drifted from pinned identity")
	}
	return verBytes, nil
}

func collectOnboardingGoProposal(w *onboardingWalk, project string, tools []onboardingGoPin) (onboardingGoDraft, error) {
	if w == nil || len(w.Dirs) == 0 || len(w.Dirs) != len(w.Chain) || !broker.ExecProjectOk(project) || len(tools) == 0 || len(tools) > 8 {
		return onboardingGoDraft{}, errors.New("invalid proposal inputs")
	}
	for _, d := range w.Dirs {
		entries, err := readOnboardingDirEntries(d)
		if err != nil {
			return onboardingGoDraft{}, err
		}
		for _, e := range entries {
			if strings.EqualFold(e, ".git") && e != ".git" {
				return onboardingGoDraft{}, errors.New("case-aliased .git")
			}
		}
		var st unix.Stat_t
		if err := unix.Fstatat(int(d.Fd()), ".git", &st, unix.AT_SYMLINK_NOFOLLOW); !errors.Is(err, os.ErrNotExist) {
			if err != nil || st.Mode&unix.S_IFMT != unix.S_IFDIR {
				return onboardingGoDraft{}, errors.New("linked worktree or non-directory .git")
			}
			gfd, err := unix.Openat(int(d.Fd()), ".git", onboardingDirFlags, 0)
			if err != nil {
				return onboardingGoDraft{}, err
			}
			var mst unix.Stat_t
			cErr := unix.Fstatat(gfd, "commondir", &mst, unix.AT_SYMLINK_NOFOLLOW)
			gErr := unix.Fstatat(gfd, "gitdir", &mst, unix.AT_SYMLINK_NOFOLLOW)
			_ = unix.Close(gfd)
			if !errors.Is(cErr, os.ErrNotExist) || !errors.Is(gErr, os.ErrNotExist) {
				return onboardingGoDraft{}, errors.New("linked worktree metadata")
			}
		}
	}
	dir := w.CheckoutDir()
	entries, err := readOnboardingDirEntries(dir)
	if err != nil {
		return onboardingGoDraft{}, err
	}
	for _, m := range []string{"pyproject.toml", "uv.lock", "package.json", "ailang.toml"} {
		var st unix.Stat_t
		for _, e := range entries {
			if strings.EqualFold(e, m) {
				return onboardingGoDraft{}, fmt.Errorf("competing marker %s", e)
			}
		}
		if err := unix.Fstatat(int(dir.Fd()), m, &st, unix.AT_SYMLINK_NOFOLLOW); !errors.Is(err, os.ErrNotExist) {
			return onboardingGoDraft{}, fmt.Errorf("competing marker %s", m)
		}
	}
	gomod, _, err := readOnboardingRegularAt(dir, "go.mod", int64(previewReadCap))
	if err != nil {
		return onboardingGoDraft{}, err
	}
	var lastErr error
	for _, pin := range tools {
		verBytes, err := verifyOnboardingGoPin(pin)
		if err != nil {
			return onboardingGoDraft{}, err
		}
		if data, err := buildGoPreviewBytes(newPreviewCheck(), project, pinnedGo{pin.Goroot, pin.ModCache, pin.Version}, verBytes, gomod); err == nil {
			return onboardingGoDraft{Bytes: data, Artifact: serviceHash(data), Project: project, Root: ".", GoVersion: pin.Version, Toolchains: []string{pin.Digest}}, nil
		} else {
			lastErr = err
		}
	}
	return onboardingGoDraft{}, lastErr
}
