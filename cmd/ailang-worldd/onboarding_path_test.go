package main

import (
	"crypto/sha256"
	"fmt"
	"os"
	"path/filepath"
	"slices"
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
	return obFS{Base: base, At: at, UID: uint64(os.Geteuid()), Open: unix.Openat, Stat: unix.Fstat, Entry: unix.Fstatat, Hit: func(string, int) error { return nil }}
}

func TestOnboardingPaths(t *testing.T) {
	t.Run("names", testObNames)
	t.Run("walk", testObWalk)
	t.Run("race", testObRace)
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

func testObWalk(t *testing.T) {
	t.Run("dir", testObDir)
	long := "/" + strings.Repeat(strings.Repeat("a", 255)+"/", 15) + strings.Repeat("b", 255)
	for _, tc := range []struct {
		path string
		ok   bool
	}{
		{"/a", true}, {"/a/b", true}, {"/" + strings.Repeat("é", 127) + "a", true},
		{"", false}, {"/", false}, {"a", false}, {"//a", false}, {"/a/", false}, {"/a//b", false}, {"/a/.", false}, {"/a/../b", false},
		{"/a\x00", false}, {"/a\x01", false}, {"/a\x1f", false}, {"/a\x7f", false}, {"/\xff", false},
		{"/" + strings.Repeat("a", 255), true}, {"/" + strings.Repeat("a", 256), false},
		{strings.Repeat("/a", 128), true}, {strings.Repeat("/a", 129), false},
		{long, true}, {long + "a", false}, {long[:len(long)-1] + "/a", false},
	} {
		parts, ok := obParts(tc.path)
		if ok != tc.ok || ok && "/"+strings.Join(parts, "/") != tc.path || !ok && parts != nil {
			t.Fatalf("raw syntax boundary len=%d path suffix %q: %v, want %v", len(tc.path), filepath.Base(tc.path), ok, tc.ok)
		}
	}
}

func obClosed(t *testing.T, fd int) {
	t.Helper()
	var s unix.Stat_t
	if err := unix.Fstat(fd, &s); err != unix.EBADF {
		t.Fatalf("owned descriptor %d remains open: %v", fd, err)
	}
}

func testObRace(t *testing.T) {
	t.Run("anchor", testObAnchor)
	t.Run("descent", testObDescent)
	for _, variant := range []string{"normal", "flags", "link", "substitute", "late", "rename-parent", "before-error", "after-error", "pre-error", "stat-error", "post-error", "pre-spelling", "post-spelling", "mode", "inode", "owner"} {
		t.Run(variant, func(t *testing.T) {
			f := obFixture(t)
			parent := int(f.Base.Fd())
			repo := filepath.Join(f.At, "Repo")
			other := filepath.Join(f.At, "Other")
			obMust(t, os.Mkdir(repo, 0700))
			obMust(t, os.Mkdir(other, 0700))
			var st unix.Stat_t
			obMust(t, unix.Lstat(repo, &st))
			want := obIdentity(st)
			if variant == "link" {
				obMust(t, os.Remove(repo))
				obMust(t, os.Symlink(other, repo))
			}
			childFD, opens := -1, 0
			f.Open = func(fd int, name string, flags int, mode uint32) (int, error) {
				if name == "." {
					return unix.Openat(fd, name, flags, mode)
				}
				opens++
				if fd != parent || name != "Repo" || flags != unix.O_RDONLY|unix.O_DIRECTORY|unix.O_CLOEXEC|unix.O_NOFOLLOW || mode != 0 {
					t.Fatalf("child Openat parent/name/flags: %d %q %#x %o", fd, name, flags, mode)
				}
				if variant == "substitute" {
					name = "Other"
				}
				var err error
				childFD, err = unix.Openat(fd, name, flags, mode)
				return childFD, err
			}
			f.Hit = func(op string, fd int) error {
				switch {
				case variant == "late" && op == "after-stat":
					obMust(t, os.Rename(repo, repo+".old"))
					obMust(t, os.Mkdir(repo, 0700))
				case variant == "rename-parent" && op == "before-open":
					moved := f.At + ".moved"
					obMust(t, os.Rename(f.At, moved))
					t.Cleanup(func() { obMust(t, os.RemoveAll(f.At)); obMust(t, os.Rename(moved, f.At)) })
					obMust(t, os.Mkdir(f.At, 0700))
					obMust(t, os.Mkdir(repo, 0700))
				case variant == "post-spelling" && op == "after-stat":
					obMust(t, os.Rename(repo, repo+".old"))
				case variant == "before-error" && op == "before-open", variant == "after-error" && op == "after-stat":
					return unix.EIO
				}
				return nil
			}
			entries := 0
			f.Entry = func(fd int, name string, s *unix.Stat_t, flags int) error {
				entries++
				if fd != parent || name != "Repo" || flags != unix.AT_SYMLINK_NOFOLLOW {
					t.Fatal("entry lookup lost parent/name/no-follow")
				}
				if variant == "pre-error" && entries == 1 || variant == "post-error" && entries == 2 {
					return unix.EIO
				}
				err := unix.Fstatat(fd, name, s, flags)
				switch variant {
				case "link":
					s.Mode &^= 0022
				case "post-spelling":
					if entries == 2 {
						*s = st
						return nil
					}
				case "mode":
					s.Mode |= 0020
				case "inode":
					s.Ino = 0
				case "owner":
					s.Uid = uint32(f.UID + 1)
				}
				return err
			}
			f.Stat = func(fd int, s *unix.Stat_t) error {
				if variant == "stat-error" {
					return unix.EIO
				}
				return unix.Fstat(fd, s)
			}
			name := "Repo"
			if variant == "pre-spelling" {
				name = "repo"
			}
			child, id, err := f.step(parent, name)
			if variant == "normal" || variant == "flags" || variant == "rename-parent" {
				obMust(t, err)
				if child == nil || id != want || entries != 2 || opens != 1 {
					t.Fatalf("step evidence %+v, want %+v (%d lookups/%d opens)", id, want, entries, opens)
				}
				obMust(t, unix.Fstat(int(child.Fd()), &st))
				obMust(t, child.Close())
			} else {
				if err == nil || err.Error() != "unsafe" || child != nil || id != (obID{}) {
					t.Fatalf("unsafe step accepted: %v %+v", err, id)
				}
				switch variant {
				case "link", "before-error", "pre-error", "pre-spelling", "mode", "inode", "owner":
					if opens != 0 {
						t.Fatal("unsafe entry attempted child open")
					}
				}
			}
			if childFD >= 0 {
				obClosed(t, childFD)
			}
			obMust(t, unix.Fstat(parent, &st))
		})
	}
}

func obMakeDir(t *testing.T, path string) {
	t.Helper()
	obMust(t, os.MkdirAll(path, 0700))
}

func obDirPin(t *testing.T, f obFS, path string) obDir {
	t.Helper()
	held, err := f.dir(path)
	obMust(t, err)
	obMust(t, held.File.Close())
	return held.Dir
}

func testObDir(t *testing.T) {
	f := obFixture(t)
	repo := filepath.Join(f.At, "Repo")
	leaf := filepath.Join(repo, "middle", "leaf")
	obMakeDir(t, leaf)
	obMust(t, os.Symlink(leaf, filepath.Join(repo, "in")))
	obMust(t, os.Symlink(f.At, filepath.Join(repo, "out")))
	obMust(t, os.WriteFile(filepath.Join(repo, "file"), nil, 0600))
	obMust(t, unix.Mkfifo(filepath.Join(repo, "fifo"), 0600))
	for _, tc := range []struct{ path, want string }{
		{f.At + "/../" + filepath.Base(f.At), "shape"},
		{f.At + "Sibling", "outside"},
		{f.At + "/repo", "unsafe"},
		{repo + "/in", "unsafe"},
		{repo + "/out", "unsafe"},
		{repo + "/file", "unsafe"},
		{repo + "/fifo", "unsafe"},
	} {
		got, err := f.dir(tc.path)
		if err == nil || err.Error() != tc.want || got.File != nil || got.Dir.Path != "" || got.Dir.Chain != nil {
			t.Fatalf("dir %q: %+v %v, want zero and %s", tc.path, got, err, tc.want)
		}
	}
	for _, mode := range []os.FileMode{0720, 0702} {
		obMust(t, os.Chmod(repo, mode))
		if held, err := f.dir(leaf); err == nil || err.Error() != "unsafe" || held.File != nil {
			t.Fatalf("unsafe parent %o accepted: %v", mode, err)
		}
	}
	obMust(t, os.Chmod(repo, 0700))
	for _, path := range []string{f.At, leaf} {
		held, err := f.dir(path)
		obMust(t, err)
		var want []obID
		for p := path; ; p = filepath.Dir(p) {
			var st unix.Stat_t
			obMust(t, unix.Lstat(p, &st))
			want = append([]obID{obIdentity(st)}, want...)
			if p == f.At {
				break
			}
		}
		var st unix.Stat_t
		obMust(t, unix.Fstat(int(held.File.Fd()), &st))
		if held.Dir.Path != path || !slices.Equal(held.Dir.Chain, want) || obIdentity(st) != want[len(want)-1] || held.File.Fd() == f.Base.Fd() {
			t.Fatalf("directory pin %+v, want %s %+v", held.Dir, path, want)
		}
		obMust(t, held.File.Close())
		obMust(t, unix.Fstat(int(f.Base.Fd()), &st))
	}
}

func testObDescent(t *testing.T) {
	f := obFixture(t)
	leaf := f.At + "/Repo/middle/leaf"
	obMakeDir(t, leaf)
	for _, path := range []string{filepath.Dir(leaf), leaf} {
		held, err := f.dir(path)
		obMust(t, err)
		var alive unix.Stat_t
		obMust(t, unix.Fstat(int(held.File.Fd()), &alive))
		obMust(t, held.File.Close())
	}
	// A failed descent must close its last owned directory, while leaving the anchor open.
	fd := -1
	f.Open = func(parent int, name string, flags int, mode uint32) (int, error) {
		if name == "leaf" {
			return -1, unix.EIO
		}
		child, err := unix.Openat(parent, name, flags, mode)
		if name == "middle" {
			fd = child
		}
		return child, err
	}
	if held, err := f.dir(leaf); err == nil || err.Error() != "unsafe" || held.File != nil || fd < 0 {
		t.Fatalf("failed descent: %+v %v, last FD %d", held, err, fd)
	}
	obClosed(t, fd)
	var st unix.Stat_t
	obMust(t, unix.Fstat(int(f.Base.Fd()), &st))
}

func testObAnchor(t *testing.T) {
	f := obFixture(t)
	slash, err := os.Open("/")
	obMust(t, err)
	atSlash := f
	atSlash.At, atSlash.Base = "/", slash
	held, err := atSlash.dir("/")
	obMust(t, err)
	if held.Dir.Path != "/" || len(held.Dir.Chain) != 1 || held.File.Fd() == slash.Fd() {
		t.Fatal("absolute root anchor not independently held")
	}
	obMust(t, held.File.Close())
	obMust(t, slash.Close())
	obMakeDir(t, f.At+"/Other")
	for _, variant := range []string{"stat-error", "unsafe-mode", "zero-inode", "wrong-owner", "dot-substitute", "anchor-pin"} {
		t.Run(variant, func(t *testing.T) {
			probe := f
			baseFD := int(f.Base.Fd())
			probe.Stat = func(fd int, st *unix.Stat_t) error {
				err := unix.Fstat(fd, st)
				if fd == baseFD {
					switch variant {
					case "stat-error":
						return unix.EIO
					case "anchor-pin":
						st.Mode ^= 0100
					case "unsafe-mode":
						st.Mode |= 0002
					case "zero-inode":
						st.Ino = 0
					case "wrong-owner":
						st.Uid = uint32(f.UID + 1)
					}
				}
				return err
			}
			opened := -1
			probe.Open = func(fd int, name string, flags int, mode uint32) (int, error) {
				if variant == "dot-substitute" {
					name = "Other"
				} else if variant != "anchor-pin" {
					t.Fatal("untrusted anchor attempted open")
				}
				var err error
				opened, err = unix.Openat(fd, name, flags, mode)
				return opened, err
			}
			got, err := probe.dir(f.At)
			if err == nil || err.Error() != "unsafe" || got.File != nil || got.Dir.Chain != nil {
				t.Fatalf("anchor %s accepted: %+v %v", variant, got, err)
			}
			if opened >= 0 {
				obClosed(t, opened)
			}
			var stat unix.Stat_t
			obMust(t, unix.Fstat(baseFD, &stat))
		})
	}
}
