package main

import (
	"crypto/sha256"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/sunholo-data/ailang-world/host/approval"
	"github.com/sunholo-data/ailang-world/host/sketchtest"
	"golang.org/x/sys/unix"
)

var onboardingPathSubtests []struct {
	name string
	fn   func(*testing.T)
}

func evalTempDir(t *testing.T) string {
	t.Helper()
	dir, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	return dir
}

func mustOnboardingID(t *testing.T, p string) approval.OnboardingFileID {
	t.Helper()
	var st unix.Stat_t
	if err := unix.Lstat(p, &st); err != nil {
		t.Fatal(err)
	}
	return onboardingStatID(st)
}

func TestOnboardingPathLaws(t *testing.T) {
	path := filepath.Join("..", "..", "design_docs", "sketches", "onboarding.ail")
	laws := sketchtest.Pick(t, sketchtest.Load(t, path, "sketches/onboarding"), "onboardingPathRefusal")
	src, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	const sig, wantSHA = "export func onboardingPathRefusal(", "f4442d78f908ac98f1ebd2bb92ad1a02f4ad9b5e5711b4109c85d2c56a6d584c"
	_, after, found := strings.Cut(string(src), "\n"+sig)
	contract, _, hasTests := strings.Cut(after, "\ntests [")
	if got := fmt.Sprintf("%x", sha256.Sum256([]byte(sig+contract))); !found || !hasTests || got != wantSHA {
		t.Fatalf("contract SHA-256 = %s, want %s", got, wantSHA)
	}
	seen, classes := map[string]int{}, map[string]bool{}
	for _, r := range laws["onboardingPathRefusal"] {
		k := fmt.Sprintf("%#v", r.Args)
		if prev, dup := seen[k]; len(r.Args) != 6 || dup {
			t.Fatalf("bad/dup row at %d (prev %d)", r.Line, prev)
		}
		seen[k], classes[r.Want.(string)] = r.Line, true
	}
	if len(classes) != 7 {
		t.Fatalf("covered classes = %v, want 7", classes)
	}
	if n := sketchtest.Replay(t, laws, map[string]sketchtest.Mirror{
		"onboardingPathRefusal": func(tb testing.TB, a []any) any {
			return onboardingPathRefusal(sketchtest.Bool(tb, a, 0), sketchtest.Bool(tb, a, 1),
				int(sketchtest.Int(tb, a, 2)), sketchtest.Bool(tb, a, 3), sketchtest.Bool(tb, a, 4), sketchtest.Bool(tb, a, 5))
		},
	}, 14); n != 14 {
		t.Fatalf("replayed %d rows, want 14", n)
	}
}

func TestOnboardingPaths(t *testing.T) {
	t.Run("walk", testOnboardingPathsWalk)
	for _, sub := range onboardingPathSubtests {
		t.Run(sub.name, sub.fn)
	}
}

func assertPathClass(t *testing.T, err error, want string) {
	t.Helper()
	var pe *onboardingPathError
	if !errors.As(err, &pe) || pe.Class != want {
		t.Fatalf("got err=%v, want class %q", err, want)
	}
}

func testOnboardingPathsWalk(t *testing.T) {
	anchor := evalTempDir(t)
	rootDir, outside := filepath.Join(anchor, "Roots"), filepath.Join(anchor, "outside")
	repoDir, deep := filepath.Join(rootDir, "Team", "Service"), rootDir
	for i := range 64 {
		deep = filepath.Join(deep, fmt.Sprintf("d%02d", i))
	}
	for _, d := range []string{repoDir, filepath.Join(anchor, "Roots-evil"), outside, deep} {
		_ = os.MkdirAll(d, 0700)
	}
	_ = os.WriteFile(filepath.Join(rootDir, "plain.txt"), []byte("x"), 0600)
	for link, dst := range map[string]string{"out-link": outside, "in-link": repoDir, "mid-link": filepath.Join(rootDir, "Team")} {
		_ = os.Symlink(dst, filepath.Join(rootDir, link))
	}
	linkRoot := filepath.Join(anchor, "root-link")
	_ = os.Symlink(rootDir, linkRoot)
	roots := []onboardingRoot{{Name: "main", Path: rootDir, ID: mustOnboardingID(t, rootDir)}}
	for _, tc := range []struct {
		p    string
		want int
	}{{rootDir, 1}, {repoDir, 3}, {filepath.Dir(deep), 64}} {
		w, err := walkOnboardingCheckout(roots, tc.p, nil)
		if err != nil || len(w.Chain) != tc.want || len(w.Dirs) != tc.want || w.Checkout != tc.p {
			t.Fatalf("walk %s: %+v, %v", tc.p, w, err)
		}
		chain := append([]approval.OnboardingFileID(nil), w.Chain...)
		w.Close()
		reopened, err := walkOnboardingCheckout(roots, tc.p, chain)
		if err != nil || !reflect.DeepEqual(reopened.Chain, chain) {
			t.Fatalf("reopen %s: %v", tc.p, err)
		}
		reopened.Close()
		if len(chain) > 1 {
			chain[1].Ino++
			_, err = walkOnboardingCheckout(roots, tc.p, chain)
			assertPathClass(t, err, "identity")
		}
	}
	for _, tc := range []struct{ p, want string }{
		{deep, "depth"}, {"", "shape"}, {"Team/Service", "shape"}, {"/", "shape"}, {rootDir + "/", "shape"},
		{rootDir + "//Team", "shape"}, {rootDir + "/./Team", "shape"}, {rootDir + "/Team/../Team", "shape"}, {rootDir + "/Team\x00", "shape"},
		{anchor, "root"}, {filepath.Join(anchor, "Roots-evil"), "root"}, {"/unlisted/repo", "root"},
		{filepath.Join(rootDir, "missing"), "entry"}, {filepath.Join(rootDir, "plain.txt"), "entry"},
		{filepath.Join(rootDir, "out-link"), "entry"}, {filepath.Join(rootDir, "in-link"), "entry"}, {filepath.Join(rootDir, "mid-link", "Service"), "entry"},
	} {
		_, err := walkOnboardingCheckout(roots, tc.p, nil)
		assertPathClass(t, err, tc.want)
	}
	_, err := walkOnboardingCheckout(nil, repoDir, nil)
	assertPathClass(t, err, "root")
	_, err = walkOnboardingCheckout([]onboardingRoot{{Name: "l", Path: linkRoot, ID: roots[0].ID}}, linkRoot, nil)
	assertPathClass(t, err, "entry")
	_, err = walkOnboardingCheckoutAt(roots, filepath.Join(rootDir, "team", "Service"), nil, func(fd int, name string, flags int, mode uint32) (int, error) {
		if strings.EqualFold(name, "Team") {
			name = "Team"
		}
		return unix.Openat(fd, name, flags, mode)
	})
	assertPathClass(t, err, "case")
	if _, statErr := os.Stat(filepath.Join(rootDir, "team")); statErr == nil {
		_, err = walkOnboardingCheckout(roots, filepath.Join(rootDir, "team", "Service"), nil)
		assertPathClass(t, err, "case")
	}
	_, err = walkOnboardingCheckout([]onboardingRoot{{Name: "m", Path: rootDir, ID: approval.OnboardingFileID{Dev: roots[0].ID.Dev, Ino: roots[0].ID.Ino + 1}}}, repoDir, nil)
	assertPathClass(t, err, "identity")
	_, err = walkOnboardingCheckout([]onboardingRoot{{Name: "z", Path: rootDir}}, repoDir, nil)
	assertPathClass(t, err, "identity")
}

func TestOnboardingDirectoryScansPreserveHeldDirectory(t *testing.T) {
	for _, scan := range []string{"exact", "list"} {
		t.Run(scan, func(t *testing.T) {
			path := filepath.Join(evalTempDir(t), "checkout")
			if err := os.MkdirAll(filepath.Join(path, "original"), 0700); err != nil {
				t.Fatal(err)
			}
			dir, err := os.Open(path)
			if err != nil {
				t.Fatal(err)
			}
			defer dir.Close()
			// A scan must stay anchored to the held directory even after a rename.
			if err := os.Rename(path, path+".moved"); err != nil {
				t.Fatal(err)
			}
			if err := os.MkdirAll(filepath.Join(path, "replacement"), 0700); err != nil {
				t.Fatal(err)
			}
			if scan == "exact" {
				if ok, err := dirHasExactEntry(dir, "original"); err != nil || !ok {
					t.Fatalf("held entry found = %v, err = %v", ok, err)
				}
			} else {
				names, err := readOnboardingDirEntries(dir)
				if err != nil || !reflect.DeepEqual(names, []string{"original"}) {
					t.Fatalf("scan = %v, err = %v", names, err)
				}
			}
			names, err := dir.Readdirnames(-1)
			if err != nil || !reflect.DeepEqual(names, []string{"original"}) {
				t.Fatalf("scan consumed caller's directory stream: %v, err = %v", names, err)
			}
		})
	}
}

func TestOnboardingDirectoryRejectsReplacedParent(t *testing.T) {
	parent := filepath.Join(evalTempDir(t), "parent")
	root := filepath.Join(parent, "checkout")
	if err := os.MkdirAll(root, 0700); err != nil {
		t.Fatal(err)
	}
	roots := []onboardingRoot{{Name: "main", Path: root, ID: mustOnboardingID(t, root)}}
	// The root still resolves to its pinned inode, but its parent no longer
	// opens with O_NOFOLLOW. Neither path may skip the spelling check.
	if err := os.Rename(parent, parent+".moved"); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(parent+".moved", parent); err != nil {
		t.Fatal(err)
	}
	if dir, _, err := openOnboardingDirExact(root); err == nil {
		dir.Close()
		t.Error("exact open accepted a replaced parent")
	}
	w, err := walkOnboardingCheckout(roots, root, nil)
	defer w.Close()
	assertPathClass(t, err, "entry")
}
