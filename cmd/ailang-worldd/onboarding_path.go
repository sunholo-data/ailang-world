package main

import (
	"errors"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"unicode/utf8"

	"github.com/sunholo-data/ailang-world/host/approval"
	"golang.org/x/sys/unix"
)

const onboardingDirFlags = unix.O_RDONLY | unix.O_DIRECTORY | unix.O_NOFOLLOW | unix.O_CLOEXEC

// onboardingPathRefusal mirrors design_docs/sketches/onboarding.ail's onboardingPathRefusal.
func onboardingPathRefusal(cleanAbs, underRoot bool, chainLen int, directoryOk, exactCase, identityOk bool) string {
	switch {
	case !cleanAbs:
		return "shape"
	case !underRoot:
		return "root"
	case chainLen < 1 || chainLen > 64:
		return "depth"
	case !directoryOk:
		return "entry"
	case !exactCase:
		return "case"
	case !identityOk:
		return "identity"
	default:
		return ""
	}
}

type onboardingPathError struct{ Class, Why string }

func (e *onboardingPathError) Error() string { return "onboarding path (" + e.Class + "): " + e.Why }

type onboardingRoot struct {
	Name string                    `json:"name"`
	Path string                    `json:"path"`
	ID   approval.OnboardingFileID `json:"id"`
}

type onboardingWalk struct {
	RootName, RootPath, Checkout string
	Dirs                         []*os.File
	Chain                        []approval.OnboardingFileID
}

func (w *onboardingWalk) CheckoutDir() *os.File { return w.Dirs[len(w.Dirs)-1] }
func (w *onboardingWalk) Close() {
	if w != nil {
		for i := len(w.Dirs) - 1; i >= 0; i-- {
			if w.Dirs[i] != nil {
				_ = w.Dirs[i].Close()
				w.Dirs[i] = nil
			}
		}
	}
}

func onboardingStatID(st unix.Stat_t) approval.OnboardingFileID {
	return approval.OnboardingFileID{Dev: uint64(st.Dev), Ino: st.Ino}
}

func onboardingCleanAbsSegments(raw string) ([]string, bool) {
	if len(raw) < 2 || raw[0] != '/' || !utf8.ValidString(raw) || strings.ContainsFunc(raw, func(r rune) bool { return r < 0x20 || r == 0x7f }) {
		return nil, false
	}
	segs := strings.Split(raw[1:], "/")
	if slices.ContainsFunc(segs, func(s string) bool { return s == "" || s == "." || s == ".." }) {
		return nil, false
	}
	return segs, true
}

func dirHasExactEntry(dir *os.File, want string) (bool, error) {
	dup, err := unix.Dup(int(dir.Fd()))
	if err != nil {
		return false, err
	}
	f := os.NewFile(uintptr(dup), dir.Name())
	defer f.Close()
	if _, err := unix.Seek(dup, 0, 0); err != nil {
		return false, err
	}
	for {
		names, err := f.Readdirnames(256)
		if slices.Contains(names, want) {
			return true, nil
		}
		if errors.Is(err, io.EOF) {
			return false, nil
		}
		if err != nil {
			return false, err
		}
	}
}

func walkOnboardingCheckout(roots []onboardingRoot, raw string, wantChain []approval.OnboardingFileID) (*onboardingWalk, error) {
	return walkOnboardingCheckoutAt(roots, raw, wantChain, unix.Openat)
}

func walkOnboardingCheckoutAt(roots []onboardingRoot, raw string, wantChain []approval.OnboardingFileID, openat operatorOpenat) (*onboardingWalk, error) {
	var w *onboardingWalk
	chainLen := 0
	fail := func(clean, under, dirOK, exact, idOK bool, why string) (*onboardingWalk, error) {
		w.Close()
		return nil, &onboardingPathError{onboardingPathRefusal(clean, under, chainLen, dirOK, exact, idOK), why}
	}
	segs, ok := onboardingCleanAbsSegments(raw)
	if !ok {
		return fail(false, false, false, false, false, "unclean path")
	}
	var best *onboardingRoot
	var bestSegs []string
	for i := range roots {
		if rSegs, rOK := onboardingCleanAbsSegments(roots[i].Path); rOK && len(segs) >= len(rSegs) && slices.Equal(segs[:len(rSegs)], rSegs) && (best == nil || len(rSegs) > len(bestSegs)) {
			best, bestSegs = &roots[i], rSegs
		}
	}
	if best == nil {
		return fail(true, false, false, false, false, "outside approved roots")
	}
	rel := segs[len(bestSegs):]
	if chainLen = 1 + len(rel); chainLen < 1 || chainLen > 64 {
		return fail(true, true, false, false, false, "chain depth outside 1..64")
	}
	rootFD, err := unix.Open(best.Path, onboardingDirFlags, 0)
	var st unix.Stat_t
	if err != nil {
		return fail(true, true, false, false, false, err.Error())
	}
	w = &onboardingWalk{RootName: best.Name, RootPath: best.Path, Checkout: raw, Dirs: []*os.File{os.NewFile(uintptr(rootFD), best.Path)}}
	if unix.Fstat(rootFD, &st) != nil || st.Mode&unix.S_IFMT != unix.S_IFDIR {
		return fail(true, true, false, false, false, "root not a directory")
	}
	if pfd, perr := unix.Open(filepath.Dir(best.Path), onboardingDirFlags, 0); perr == nil {
		pf := os.NewFile(uintptr(pfd), filepath.Dir(best.Path))
		exact, eerr := dirHasExactEntry(pf, filepath.Base(best.Path))
		_ = pf.Close()
		if eerr == nil && !exact {
			return fail(true, true, true, false, false, "root case alias")
		}
	}
	if rootID := onboardingStatID(st); best.ID.Ino == 0 || rootID.Ino == 0 || rootID != best.ID {
		return fail(true, true, true, true, false, "root identity drifted")
	} else {
		w.Chain = append(w.Chain, rootID)
	}
	for _, seg := range rel {
		parent := w.CheckoutDir()
		nextFD, err := openat(int(parent.Fd()), seg, onboardingDirFlags, 0)
		if err != nil {
			return fail(true, true, false, false, false, err.Error())
		}
		w.Dirs = append(w.Dirs, os.NewFile(uintptr(nextFD), filepath.Join(parent.Name(), seg)))
		var cst unix.Stat_t
		exact, eerr := dirHasExactEntry(parent, seg)
		if unix.Fstat(nextFD, &cst) != nil || cst.Mode&unix.S_IFMT != unix.S_IFDIR || eerr != nil {
			return fail(true, true, false, false, false, "component invalid")
		}
		if !exact {
			return fail(true, true, true, false, false, "component case alias")
		}
		if id := onboardingStatID(cst); id.Ino == 0 {
			return fail(true, true, true, true, false, "zero inode")
		} else {
			w.Chain = append(w.Chain, id)
		}
	}
	if wantChain != nil && !slices.Equal(w.Chain, wantChain) {
		return fail(true, true, true, true, false, "checkout chain drifted")
	}
	return w, nil
}
