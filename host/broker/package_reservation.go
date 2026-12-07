package broker

import (
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"

	"github.com/sunholo-data/ailang-world/host/store"
	"golang.org/x/sys/unix"
)

// PackageReservationReview holds the physical facts checked before approval.
type PackageReservationReview struct {
	parent, leaf, scope string
	parentID, rootID    packageFileIdentity
	existing            bool
}

// String renders the saved physical facts for the attended mint prompt.
func (r PackageReservationReview) String() string {
	state := "missing"
	if r.existing {
		state = fmt.Sprintf("existing (device %d, inode %d)", r.rootID.dev, r.rootID.ino)
	}
	return fmt.Sprintf("physical parent %q (device %d, inode %d), package root %q, leaf %s",
		r.parent, r.parentID.dev, r.parentID.ino, filepath.Join(r.parent, r.leaf), state)
}

// ReviewPackageReservation inspects the prospective reservation without creating it.
func ReviewPackageReservation(worktree, scope, moduleRoot string) (PackageReservationReview, error) {
	return reviewPackageReservation(worktree, scope, moduleRoot, fs.ReadDir)
}

func reviewPackageReservation(worktree, scope, moduleRoot string, list func(fs.FS, string) ([]fs.DirEntry, error)) (review PackageReservationReview, err error) {
	if !cleanAbs(worktree) || (moduleRoot != "" && moduleRoot != worktree) {
		return review, packageModuleRoot
	}
	dir, ok := strings.CutPrefix(scope, "package:")
	if !ok || ValidateGrantScope(EffectWorkspaceWrite, scope) != nil {
		return review, packagePathSyntax
	}
	path := filepath.Join(worktree, dir)
	review.parent, review.leaf = filepath.Dir(path), filepath.Base(path)
	parent, id, err := openPackageReservationParent(review.parent, nil)
	if err != nil {
		return review, err
	}
	defer parent.Close()
	review.scope, review.parentID = scope, id
	review.rootID, review.existing, err = packageReservationLeaf(parent, review.leaf, list)
	return review, err
}

func openPackageReservationParent(path string, expected *packageFileIdentity) (parent *os.Root, id packageFileIdentity, err error) {
	for current := path; current != filepath.Dir(current); current = filepath.Dir(current) {
		if _, ok := packageDirectoryIdentity(current); !ok {
			return nil, id, packageUnverifiedPath
		}
		if err := packageExactEntry(os.DirFS(filepath.Dir(current)), filepath.Base(current), fs.ReadDir, true); err != nil {
			return nil, id, err
		}
	}
	parent, err = os.OpenRoot(path)
	if err != nil {
		return nil, id, err
	}
	id, ok := packageDirectoryIdentityInfo(parent.Stat("."))
	if !ok || (expected != nil && id != *expected) {
		parent.Close()
		return nil, id, packageParentIdentity
	}
	return parent, id, nil
}

func packageReservationLeaf(parent *os.Root, name string, list func(fs.FS, string) ([]fs.DirEntry, error)) (id packageFileIdentity, exists bool, err error) {
	spelling := packageExactEntry(parent.FS(), name, list, true)
	if spelling != nil && spelling != fs.ErrNotExist {
		return id, false, spelling
	}
	info, err := parent.Lstat(name)
	if spelling == fs.ErrNotExist && os.IsNotExist(err) {
		return id, false, nil
	}
	id, ok := packageDirectoryIdentityInfo(info, err)
	if spelling != nil || !ok {
		return id, false, packageUnverifiedPath
	}
	return id, true, nil
}

// Create revalidates the approved leaf and returns cleanup only for a new leaf.
// Call cleanup only after a definitive rollback.
func (r PackageReservationReview) Create() (row store.PackageReservation, cleanup func() error, err error) {
	parent, _, err := openPackageReservationParent(r.parent, &r.parentID)
	if err != nil {
		return row, nil, err
	}
	defer parent.Close()
	id, exists, err := packageReservationLeaf(parent, r.leaf, fs.ReadDir)
	if err == nil && (exists != r.existing || id != r.rootID) {
		err = packageRootIdentity
	}
	if err != nil {
		return row, nil, err
	}
	if !exists {
		if err := parent.Mkdir(r.leaf, 0o700); err != nil {
			return row, nil, err
		}
		var ok bool
		if id, ok = packageDirectoryIdentityInfo(parent.Lstat(r.leaf)); !ok {
			return row, nil, packageRootIdentity
		}
		cleanup = func() error { return r.cleanup(id) }
	}
	return store.PackageReservation{Scope: r.scope, ParentDev: r.parentID.dev, ParentIno: r.parentID.ino, RootDev: id.dev, RootIno: id.ino}, cleanup, nil
}

func (r PackageReservationReview) cleanup(created packageFileIdentity) error {
	parent, _, err := openPackageReservationParent(r.parent, &r.parentID)
	if err != nil {
		return fmt.Errorf("cannot verify cleanup parent: %w", err)
	}
	defer parent.Close()
	dir, err := parent.Open(".")
	if err != nil {
		return fmt.Errorf("cannot open cleanup parent: %w", err)
	}
	defer dir.Close()
	if id, ok := packageDirectoryIdentityInfo(parent.Lstat(r.leaf)); !ok || id != created {
		return fmt.Errorf("cleanup leaf replaced or unverifiable: %w", packageRootIdentity)
	}
	// A directory-only removal enforces emptiness in the kernel.
	return unix.Unlinkat(int(dir.Fd()), r.leaf, unix.AT_REMOVEDIR)
}
