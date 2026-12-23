package main

import (
	"crypto/sha256"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/sunholo-data/ailang-world/host/sketchtest"
	"golang.org/x/sys/unix"
)

func TestOnboardingPathLaws(t *testing.T) {
	const name = "onboardingPathRefusal"
	path := "../../design_docs/sketches/onboarding.ail"
	laws := sketchtest.Pick(t, sketchtest.Load(t, path, "sketches/onboarding"), name)
	src, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	signature := "export func " + name + "("
	_, after, found := strings.Cut(string(src), "\n"+signature)
	contract, _, hasTests := strings.Cut(after, "\ntests [")
	if sum := fmt.Sprintf("%x", sha256.Sum256([]byte(signature+contract))); !found || !hasTests || sum != "74624764e9dfa55e40bc901eb3642f4e2789d52e1490b4ff962e7ba14ff9e3a0" {
		t.Fatalf("path law signature/contract SHA-256 = %s", sum)
	}
	if len(laws[name]) != 8 {
		t.Fatalf("path law rows = %d, want 8", len(laws[name]))
	}
	seen := map[string]bool{}
	for _, row := range laws[name] {
		key := fmt.Sprintf("%#v", row.Args)
		if len(row.Args) != 5 || seen[key] {
			t.Fatalf("invalid or duplicate path law input %v", row.Args)
		}
		seen[key] = true
	}
	if count := sketchtest.Replay(t, laws, map[string]sketchtest.Mirror{
		name: func(tb testing.TB, a []any) any {
			return onboardingPathRefusal(sketchtest.Bool(tb, a, 0), sketchtest.Bool(tb, a, 1), int(sketchtest.Int(tb, a, 2)), sketchtest.Bool(tb, a, 3), sketchtest.Bool(tb, a, 4))
		},
	}, 8); count != 8 {
		t.Fatalf("replayed %d rows", count)
	}
}

func obMust(t *testing.T, err error) {
	t.Helper()
	if err != nil {
		t.Fatal(err)
	}
}

func obFixture(t *testing.T) obFS {
	t.Helper()
	at, err := filepath.EvalSymlinks(t.TempDir())
	obMust(t, err)
	obMust(t, os.Chmod(at, 0700))
	base, err := os.Open(at)
	obMust(t, err)
	t.Cleanup(func() { obMust(t, base.Close()) })
	return obFS{Base: base, At: at, UID: uint64(os.Geteuid()), Open: unix.Openat, Hit: func(string, int) error { return nil }}
}

func TestOnboardingPaths(t *testing.T) {
	t.Run("names", testObNames)
}

func testObNames(t *testing.T) {
	f := obFixture(t)
	parent := int(f.Base.Fd())
	var calls, opened int
	f.Open = func(fd int, name string, flags int, mode uint32) (int, error) {
		calls++
		if fd != parent || name != "." || flags != unix.O_RDONLY|unix.O_DIRECTORY|unix.O_NOFOLLOW|unix.O_CLOEXEC || mode != 0 {
			t.Fatalf("unexpected directory scan open: %d %q %#x %o", fd, name, flags, mode)
		}
		var err error
		opened, err = unix.Openat(fd, name, flags, mode)
		return opened, err
	}
	scan := func(count int, want string) {
		t.Helper()
		before := calls
		names, err := f.names(parent)
		if calls != before+1 {
			t.Fatal("no fresh dot open recorded")
		}
		if want == "" {
			obMust(t, err)
			if len(names) != count || count != 0 && !exactEntry(names, "Repo") {
				t.Fatalf("names count/spelling = %d, want %d including Repo", len(names), count)
			}
		} else if err == nil || err.Error() != want || names != nil {
			t.Fatalf("scan error = %v, names=%d, want %s and nil", err, len(names), want)
		}
		var stat unix.Stat_t
		if err := unix.Fstat(opened, &stat); err != unix.EBADF {
			t.Fatalf("scan descriptor still open: %v", err)
		}
		obMust(t, unix.Fstat(parent, &stat))
	}
	scan(0, "")
	obMust(t, os.Mkdir(filepath.Join(f.At, "Repo"), 0700))
	scan(1, "")
	scan(1, "")
	for i := 1; i < 8192; i++ {
		obMust(t, os.WriteFile(filepath.Join(f.At, fmt.Sprint(i)), nil, 0600))
	}
	scan(8192, "")
	obMust(t, os.Mkdir(filepath.Join(f.At, "overflow"), 0700))
	scan(0, "unsafe")
	if !exactEntry([]string{"Repo"}, "Repo") || exactEntry([]string{"Repo"}, "repo") || exactEntry([]string{"Repo"}, "Rep") || exactEntry(nil, "Repo") {
		t.Fatal("synthetic exact spelling mismatch")
	}
	f.Open = func(int, string, int, uint32) (int, error) { return -1, unix.EACCES }
	if names, err := f.names(parent); err == nil || err.Error() != "unsafe" || names != nil {
		t.Fatalf("open error accepted: %v", err)
	}
	// A regular descriptor cannot supply a directory stream.
	f.Open = func(int, string, int, uint32) (int, error) {
		var err error
		opened, err = unix.Openat(parent, "1", unix.O_RDONLY, 0)
		return opened, err
	}
	names, err := f.names(parent)
	if err == nil || err.Error() != "unsafe" || names != nil {
		t.Fatalf("read error accepted: %v", err)
	}
	var stat unix.Stat_t
	if err := unix.Fstat(opened, &stat); err != unix.EBADF {
		t.Fatalf("failed scan descriptor still open: %v", err)
	}
	obMust(t, unix.Fstat(parent, &stat))
}
