package broker

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"testing"

	"golang.org/x/sys/unix"
)

func TestPackageReservationLeaf(t *testing.T) {
	for _, test := range []struct {
		name                   string
		wantReview, wantCreate error
	}{
		{"missing-parent", packageUnverifiedPath, nil},
		{"folded-leaf-occupied", packageEntrySpelling, nil},
		{"leaf-symlink", packageUnverifiedPath, nil},
		{"module-root-differs", packageModuleRoot, nil},
		{"ancestor-symlink", packageUnverifiedPath, nil},
		{"swapped-parent-handle", nil, packageParentIdentity},
		{"leaf-appeared", nil, packageRootIdentity},
		{"cleanup-replaced", nil, nil},
		{"cleanup-populated", nil, nil},
		{"fresh-create-cleanup", nil, nil},
		{"interrupted-create", nil, nil},
	} {
		t.Run(test.name, func(t *testing.T) {
			absent := func(path string) {
				t.Helper()
				_, err := os.Lstat(path)
				v24Need(t, os.IsNotExist(err), "%s should be absent, got %v", path, err)
			}
			worktree, err := filepath.EvalSymlinks(t.TempDir())
			v24Must(t, err)
			parent := filepath.Join(worktree, "packages")
			leaf := filepath.Join(parent, "san")
			scope, moduleRoot := "package:packages/san", ""
			if test.name != "missing-parent" {
				v24Must(t, os.Mkdir(parent, 0o700))
			}
			list := fs.ReadDir
			afterReview := func() {}
			switch test.name {
			case "folded-leaf-occupied":
				// Supply the physical entry through the listing only.
				v24Must(t, os.Mkdir(filepath.Join(worktree, "San"), 0o700))
				list = func(fs.FS, string) ([]fs.DirEntry, error) { return os.ReadDir(worktree) }
			case "leaf-symlink":
				v24Must(t, os.Mkdir(filepath.Join(parent, "target"), 0o700))
				v24Must(t, os.Symlink("target", leaf))
			case "module-root-differs":
				moduleRoot = filepath.Join(worktree, "other-module")
				v24Must(t, os.Mkdir(moduleRoot, 0o700))
			case "ancestor-symlink":
				v24Must(t, os.MkdirAll(filepath.Join(worktree, "target", "inner"), 0o700))
				v24Must(t, os.Symlink("../target", filepath.Join(parent, "alias")))
				scope = "package:packages/alias/inner/san"
				leaf = filepath.Join(worktree, "target", "inner", "san")
			case "swapped-parent-handle":
				afterReview = func() {
					v24Must(t, os.Rename(parent, parent+"-old"))
					v24Must(t, os.Mkdir(parent, 0o700))
				}
			case "leaf-appeared":
				afterReview = func() { v24Must(t, os.Mkdir(leaf, 0o700)) }
			case "interrupted-create":
				v24Must(t, os.Mkdir(leaf, 0o700))
			}
			review, err := reviewPackageReservation(worktree, scope, moduleRoot, list)
			v24Need(t, err == test.wantReview, "review error = %v, want %v", err, test.wantReview)
			if test.wantReview != nil {
				if test.name == "missing-parent" {
					absent(parent)
				}
				if test.name == "module-root-differs" || test.name == "ancestor-symlink" {
					absent(leaf)
				}
				return
			}
			afterReview()
			before, _ := packageDirectoryIdentity(leaf)
			row, cleanup, err := review.Create()
			v24Need(t, err == test.wantCreate, "create error = %v, want %v", err, test.wantCreate)
			switch test.name {
			case "swapped-parent-handle":
				absent(leaf)
				absent(filepath.Join(parent+"-old", "san"))
			case "leaf-appeared", "interrupted-create":
				after, ok := packageDirectoryIdentity(leaf)
				v24Need(t, ok && after == before && cleanup == nil && review.existing == (test.name == "interrupted-create"),
					"existing leaf identity, review state, or cleanup changed")
			default:
				after, ok := packageDirectoryIdentity(leaf)
				v24Need(t, ok && row.RootDev == after.dev && row.RootIno == after.ino && cleanup != nil,
					"fresh create did not return the new identity and cleanup")
				switch test.name {
				case "cleanup-replaced":
					v24Must(t, os.Rename(leaf, leaf+"-old"))
					v24Must(t, os.Mkdir(leaf, 0o700))
					replacement, _ := packageDirectoryIdentity(leaf)
					err := cleanup()
					current, ok := packageDirectoryIdentity(leaf)
					v24Need(t, errors.Is(err, packageRootIdentity) && ok && current == replacement, "replacement must survive cleanup, got %v", err)
				case "cleanup-populated":
					file := filepath.Join(leaf, "keep")
					v24Must(t, os.WriteFile(file, []byte("keep"), 0o600))
					err := cleanup()
					data, readErr := os.ReadFile(file)
					v24Need(t, errors.Is(err, unix.ENOTEMPTY) && readErr == nil && string(data) == "keep",
						"populated leaf must survive cleanup, got %v (read %v)", err, readErr)
				case "fresh-create-cleanup":
					v24Must(t, cleanup())
					absent(leaf)
				}
			}
		})
	}
}
