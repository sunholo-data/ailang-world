package main

import (
	"crypto/sha256"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/sunholo-data/ailang-world/host/approval"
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
	return newObFS(base, at, uint64(os.Geteuid()))
}

func TestOnboardingPaths(t *testing.T) {
	t.Run("names", testObNames)
	t.Run("walk", testObWalk)
	t.Run("race", testObRace)
	t.Run("pins", testObPins)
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
	t.Run("checkout", testObCheckout)
	t.Run("owner", testObCheckoutOwner)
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
	for _, variant := range []string{"normal", "flags", "link", "substitute", "chmod", "late-chmod", "late", "rename-parent", "before-error", "after-error", "pre-error", "stat-error", "post-error", "pre-spelling", "post-spelling", "mode", "inode", "owner"} {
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
				case variant == "chmod" && op == "before-open":
					obMust(t, os.Chmod(repo, 0500))
				case variant == "chmod" && op == "after-stat":
					obMust(t, os.Chmod(repo, 0700))
				case variant == "late-chmod" && op == "after-stat":
					obMust(t, os.Chmod(repo, 0500))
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
		{"/", "shape"},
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

func obCheck(t *testing.T, f obFS, root obDir, path string, prior []approval.OnboardingFileID, want string) []approval.OnboardingFileID {
	t.Helper()
	open := f.Open
	opened := map[int]bool{}
	f.Open = func(parent int, name string, flags int, mode uint32) (int, error) {
		fd, err := open(parent, name, flags, mode)
		if err == nil {
			opened[fd] = true
		}
		return fd, err
	}
	defer func() {
		for fd := range opened {
			obClosed(t, fd)
		}
		var stat unix.Stat_t
		obMust(t, unix.Fstat(int(f.Base.Fd()), &stat))
	}()
	base, leaf, ids, err := f.checkout(root, path, prior)
	if want != "" {
		if err == nil || err.Error() != want || base.File != nil || leaf.File != nil || ids != nil || base.Dir.Path != "" || leaf.Dir.Path != "" || base.Dir.Chain != nil || leaf.Dir.Chain != nil {
			t.Fatalf("checkout %q: %v, want %s and zero outputs", path, err, want)
		}
		return nil
	}
	obMust(t, err)
	defer base.File.Close()
	defer leaf.File.Close()
	if base.File == nil || leaf.File == nil || base.File.Fd() == leaf.File.Fd() || base.File.Fd() == f.Base.Fd() || leaf.File.Fd() == f.Base.Fd() || base.Dir.Path != root.Path || leaf.Dir.Path != path || !slices.Equal(base.Dir.Chain, root.Chain) {
		t.Fatalf("checkout handle or display mismatch: %+v %+v", base, leaf)
	}
	var st unix.Stat_t
	obMust(t, unix.Fstat(int(base.File.Fd()), &st))
	if obIdentity(st) != root.Chain[len(root.Chain)-1] {
		t.Fatalf("root handle identity mismatch: %+v", obIdentity(st))
	}
	obMust(t, unix.Fstat(int(leaf.File.Fd()), &st))
	if len(ids) == 0 || ids[len(ids)-1] != (approval.OnboardingFileID{Dev: uint64(st.Dev), Ino: st.Ino}) {
		t.Fatalf("checkout leaf ID mismatch: %+v", ids)
	}
	var expected []approval.OnboardingFileID
	for p := path; ; p = filepath.Dir(p) {
		obMust(t, unix.Lstat(p, &st))
		expected = append([]approval.OnboardingFileID{{Dev: uint64(st.Dev), Ino: st.Ino}}, expected...)
		if p == root.Path {
			break
		}
	}
	if !slices.Equal(ids, expected) {
		t.Fatalf("checkout IDs %+v want %+v", ids, expected)
	}
	return ids
}

func testObCheckout(t *testing.T) {
	f := obFixture(t)
	repo := filepath.Join(f.At, "Repo")
	obMakeDir(t, repo)
	root := obDirPin(t, f, repo)
	leaf := repo + strings.Repeat("/x", 63)
	obMakeDir(t, leaf+"/x")
	for _, p := range []string{repo, leaf} {
		ids := obCheck(t, f, root, p, nil, "")
		obCheck(t, f, root, p, ids, "")
	}
	refuse := f
	refuse.Open = func(int, string, int, uint32) (int, error) {
		t.Fatal("syntax, containment or depth performed an open")
		return -1, unix.EIO
	}
	for _, tc := range []struct{ path, want string }{
		{repo + "/x/..", "shape"}, {repo + "Sibling", "outside"}, {f.At + "/repo", "outside"}, {leaf + "/x", "depth"},
	} {
		obCheck(t, refuse, root, tc.path, nil, tc.want)
	}
	bad := root
	bad.Path = f.At + "Sibling"
	obCheck(t, refuse, bad, bad.Path, nil, "outside")
	bad.Path = repo + "/."
	obCheck(t, refuse, bad, repo, nil, "shape")
}

func testObPins(t *testing.T) {
	f := obFixture(t)
	rootPath := filepath.Join(f.At, "ancestor", "Repo")
	leaf := filepath.Join(rootPath, "middle", "leaf")
	obMakeDir(t, leaf)
	root := obDirPin(t, f, rootPath)
	prior := obCheck(t, f, root, leaf, nil, "")
	guard := f
	guard.Open = func(parent int, name string, flags int, mode uint32) (int, error) {
		if name == "middle" {
			t.Fatal("descended after root pin mismatch")
		}
		return unix.Openat(parent, name, flags, mode)
	}
	for i := range root.Chain {
		for _, field := range []string{"dev", "ino", "uid", "mode"} {
			damaged := obDir{root.Path, slices.Clone(root.Chain)}
			id := &damaged.Chain[i]
			switch field {
			case "dev":
				id.Dev++
			case "ino":
				id.Ino++
			case "uid":
				id.UID++
			case "mode":
				id.Mode ^= 0100
			}
			obCheck(t, guard, damaged, leaf, prior, "identity")
		}
	}
	obCheck(t, guard, obDir{root.Path, nil}, leaf, prior, "identity")
	obCheck(t, guard, obDir{root.Path, root.Chain[1:]}, leaf, prior, "identity")
	obCheck(t, guard, obDir{root.Path, append(slices.Clone(root.Chain), root.Chain[0])}, leaf, prior, "identity")
	rootOrder := slices.Clone(root.Chain)
	rootOrder[0], rootOrder[1] = rootOrder[1], rootOrder[0]
	obCheck(t, guard, obDir{root.Path, rootOrder}, leaf, prior, "identity")
	obCheck(t, guard, root, leaf, []approval.OnboardingFileID{}, "identity")
	for i := range prior {
		for _, dev := range []bool{false, true} {
			bad := slices.Clone(prior)
			if dev {
				bad[i].Dev++
			} else {
				bad[i].Ino++
			}
			if i == 0 {
				obCheck(t, guard, root, leaf, bad, "identity")
			} else {
				obCheck(t, f, root, leaf, bad, "identity")
			}
		}
	}
	obCheck(t, f, root, leaf, prior[:len(prior)-1], "identity")
	obCheck(t, f, root, leaf, append(slices.Clone(prior), prior[0]), "identity")
	reordered := slices.Clone(prior)
	reordered[1], reordered[2] = reordered[2], reordered[1]
	obCheck(t, f, root, leaf, reordered, "identity")
	for p := leaf; p != f.At; p = filepath.Dir(p) {
		old := p + ".old"
		obMust(t, os.Rename(p, old))
		obMakeDir(t, leaf)
		obCheck(t, f, root, leaf, prior, "identity")
		obMust(t, os.RemoveAll(p))
		obMust(t, os.Rename(old, p))
	}
}

func testObCheckoutOwner(t *testing.T) {
	f := obFixture(t)
	f.UID = 4242
	rootPath := f.At + "/Repo"
	leaf := rootPath + "/leaf"
	obMakeDir(t, leaf)
	var st unix.Stat_t
	obMust(t, unix.Lstat(rootPath, &st))
	rootIno := st.Ino
	obMust(t, unix.Lstat(leaf, &st))
	leafIno := st.Ino
	for _, target := range []uint64{rootIno, leafIno} {
		fix := func(st *unix.Stat_t) {
			st.Uid = uint32(f.UID)
			if st.Ino == target {
				st.Uid = 0
			}
		}
		f.Stat = func(fd int, st *unix.Stat_t) error { err := unix.Fstat(fd, st); fix(st); return err }
		f.Entry = func(fd int, name string, st *unix.Stat_t, flags int) error {
			err := unix.Fstatat(fd, name, st, flags)
			fix(st)
			return err
		}
		root := obDirPin(t, f, rootPath)
		obCheck(t, f, root, leaf, nil, "unsafe")
	}
}
