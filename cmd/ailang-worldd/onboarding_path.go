package main

import (
	"errors"
	"io"
	"os"
	"runtime"
	"slices"
	"strings"
	"unicode/utf8"

	"github.com/sunholo-data/ailang-world/host/approval"
	"golang.org/x/sys/unix"
)

func onboardingPathRefusal(shape, inside bool, depth int, walked, current bool) string {
	switch {
	case !shape:
		return "shape"
	case !inside:
		return "outside"
	case depth < 1 || depth > 64:
		return "depth"
	case !walked:
		return "unsafe"
	case !current:
		return "identity"
	default:
		return ""
	}
}

type obFS struct {
	Base  *os.File
	At    string
	UID   uint64
	Open  operatorOpenat
	Hit   func(string, int) error
	Stat  func(int, *unix.Stat_t) error
	Entry func(int, string, *unix.Stat_t, int) error
}

// newObFS fills every seam with the real call, so no field is nil outside a test.
func newObFS(base *os.File, at string, uid uint64) obFS {
	return obFS{Base: base, At: at, UID: uid, Open: unix.Openat, Stat: unix.Fstat, Entry: unix.Fstatat,
		Hit: func(string, int) error { return nil }}
}

const obDirFlags = unix.O_RDONLY | unix.O_DIRECTORY | unix.O_NOFOLLOW | unix.O_CLOEXEC

func (f obFS) names(parent int) ([]string, error) {
	// A fresh open has an independent directory cursor.
	fd, err := f.Open(parent, ".", obDirFlags, 0)
	if err != nil {
		return nil, errors.New("unsafe")
	}
	stream := os.NewFile(uintptr(fd), ".")
	defer stream.Close()
	names, err := stream.Readdirnames(8193)
	if len(names) > 8192 || err != nil && !(err == io.EOF && len(names) == 0) {
		return nil, errors.New("unsafe")
	}
	return names, nil
}

func exactEntry(names []string, name string) bool {
	for _, entry := range names {
		if entry == name {
			return true
		}
	}
	return false
}

type obID struct {
	Dev  uint64 `json:"dev"`
	Ino  uint64 `json:"ino"`
	UID  uint64 `json:"uid"`
	Mode uint64 `json:"mode"`
}

type obDir struct {
	Path  string `json:"path"`
	Chain []obID `json:"chain"`
}

type obHeld struct {
	File *os.File
	Dir  obDir
}

func obParts(path string) ([]string, bool) {
	if len(path) < 2 || len(path) > 4096 || path[0] != '/' || !utf8.ValidString(path) {
		return nil, false
	}
	for i := range len(path) {
		if path[i] < 32 || path[i] == 127 {
			return nil, false
		}
	}
	parts := strings.Split(path[1:], "/")
	if len(parts) > 128 {
		return nil, false
	}
	for _, part := range parts {
		if part == "" || part == "." || part == ".." || len(part) > 255 {
			return nil, false
		}
	}
	return parts, true
}

func obIdentity(st unix.Stat_t) obID {
	id := operatorFileStat(st)
	return obID{id.Dev, id.Inode, id.UID, id.Mode}
}

func (f obFS) trustedDir(id obID) bool {
	return id.Ino != 0 && id.Mode&unix.S_IFMT == unix.S_IFDIR &&
		id.Mode&0022 == 0 && (id.UID == f.UID || id.UID == 0)
}

func (f obFS) entryID(parent int, name string) (obID, error) {
	if name != "." {
		names, err := f.names(parent)
		if err != nil || !exactEntry(names, name) {
			return obID{}, errors.New("unsafe")
		}
	}
	var st unix.Stat_t
	if err := f.Entry(parent, name, &st, unix.AT_SYMLINK_NOFOLLOW); err != nil {
		return obID{}, errors.New("unsafe")
	}
	id := obIdentity(st)
	if !f.trustedDir(id) {
		return obID{}, errors.New("unsafe")
	}
	return id, nil
}

func (f obFS) step(parent int, name string) (*os.File, obID, error) {
	before, err := f.entryID(parent, name)
	if err != nil {
		return nil, obID{}, err
	}
	if err := f.Hit("before-open", parent); err != nil {
		return nil, obID{}, errors.New("unsafe")
	}
	fd, err := f.Open(parent, name, obDirFlags, 0)
	if err != nil {
		return nil, obID{}, errors.New("unsafe")
	}
	child := os.NewFile(uintptr(fd), name)
	var st unix.Stat_t
	statErr := f.Stat(fd, &st)
	hitErr := f.Hit("after-stat", fd)
	after, err := f.entryID(parent, name)
	if statErr != nil || hitErr != nil || err != nil || obIdentity(st) != before || after != before {
		child.Close()
		return nil, obID{}, errors.New("unsafe")
	}
	return child, before, nil
}

func obPrefix(root, path []string) bool {
	return len(root) <= len(path) && slices.Equal(root, path[:len(root)])
}

func (f obFS) anchorParts() ([]string, bool) {
	if f.At == "/" {
		return nil, true
	}
	return obParts(f.At)
}

func (f obFS) walk(parent *os.File, suffix []string, chain []obID, path string) (obHeld, error) {
	chain = slices.Clone(chain)
	held := parent
	if len(suffix) == 0 {
		suffix = []string{"."}
	}
	for _, name := range suffix {
		next, id, err := f.step(int(held.Fd()), name)
		runtime.KeepAlive(held)
		if held != parent {
			held.Close()
		}
		if err != nil {
			return obHeld{}, err
		}
		if name == "." {
			if id != chain[len(chain)-1] {
				next.Close()
				return obHeld{}, errors.New("unsafe")
			}
		} else {
			chain = append(chain, id)
		}
		held = next
	}
	return obHeld{held, obDir{path, chain}}, nil
}

func (f obFS) dir(path string) (obHeld, error) {
	parts, shape := obParts(path)
	if path == "/" && f.At == "/" {
		shape = true
	}
	anchor, ok := f.anchorParts()
	if !shape || !ok {
		return obHeld{}, errors.New("shape")
	}
	if !obPrefix(anchor, parts) {
		return obHeld{}, errors.New("outside")
	}
	var st unix.Stat_t
	defer runtime.KeepAlive(f.Base)
	if err := f.Stat(int(f.Base.Fd()), &st); err != nil || !f.trustedDir(obIdentity(st)) {
		return obHeld{}, errors.New("unsafe")
	}
	return f.walk(f.Base, parts[len(anchor):], []obID{obIdentity(st)}, path)
}

// checkout returns the held root and leaf with the leaf's identities below the root.
// A directory above the root renamed after its own step is not noticed here: callers
// compare a second checkout before they act.
func (f obFS) checkout(root obDir, path string, prior []approval.OnboardingFileID) (obHeld, obHeld, []approval.OnboardingFileID, error) {
	rootParts, rootOK := obParts(root.Path)
	parts, pathOK := obParts(path)
	anchor, anchorOK := f.anchorParts()
	shape := rootOK && pathOK && anchorOK
	inside := shape && obPrefix(anchor, rootParts) && obPrefix(rootParts, parts)
	depth := 0
	if inside {
		depth = len(parts) - len(rootParts) + 1
	}
	refuse := func(walked, current bool) (obHeld, obHeld, []approval.OnboardingFileID, error) {
		return obHeld{}, obHeld{}, nil, errors.New(onboardingPathRefusal(shape, inside, depth, walked, current))
	}
	if !shape || !inside || depth < 1 || depth > 64 {
		return refuse(false, false)
	}
	base, err := f.dir(root.Path)
	if err != nil {
		return refuse(false, false)
	}
	keepBase := false
	defer func() {
		if !keepBase {
			base.File.Close()
		}
	}()
	last := base.Dir.Chain[len(base.Dir.Chain)-1]
	if last.UID != f.UID {
		return refuse(false, false)
	}
	first := approval.OnboardingFileID{Dev: last.Dev, Ino: last.Ino}
	if !slices.Equal(root.Chain, base.Dir.Chain) || prior != nil && (len(prior) == 0 || prior[0] != first) {
		return refuse(true, false)
	}
	leaf, err := f.walk(base.File, parts[len(rootParts):], base.Dir.Chain, path)
	if err != nil {
		return refuse(false, false)
	}
	keepLeaf := false
	defer func() {
		if !keepLeaf {
			leaf.File.Close()
		}
	}()
	if leaf.Dir.Chain[len(leaf.Dir.Chain)-1].UID != f.UID {
		return refuse(false, false)
	}
	ids := make([]approval.OnboardingFileID, 0, depth)
	for _, id := range leaf.Dir.Chain[len(base.Dir.Chain)-1:] {
		ids = append(ids, approval.OnboardingFileID{Dev: id.Dev, Ino: id.Ino})
	}
	current := prior == nil || slices.Equal(prior, ids)
	if verdict := onboardingPathRefusal(shape, inside, depth, true, current); verdict != "" {
		return obHeld{}, obHeld{}, nil, errors.New(verdict)
	}
	keepBase, keepLeaf = true, true
	return base, leaf, ids, nil
}
