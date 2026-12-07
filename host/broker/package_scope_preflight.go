package broker

import (
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"syscall"
)

type packageFileIdentity struct{ dev, ino uint64 }

type packageScopePreflightInput struct {
	worktree, scope, moduleRoot, requestPath string
	parentIdentity, rootIdentity             packageFileIdentity
	reservedSubroots                         []string // Worktree-relative package directories.
	protected                                []string // Canonical worktree-relative protected set.
}

type packageScopeRefusal string

const (
	packageModuleRoot     packageScopeRefusal = "module-root"
	packagePathPrefix     packageScopeRefusal = "path-prefix"
	packagePathSyntax     packageScopeRefusal = "path-syntax"
	packageRootAlias      packageScopeRefusal = "root-alias"
	packageRootIdentity   packageScopeRefusal = "root-identity"
	packageParentIdentity packageScopeRefusal = "parent-identity"
	packageEntrySpelling  packageScopeRefusal = "entry-spelling"
	packageSymlink        packageScopeRefusal = "symlink"
	packageUnverifiedPath packageScopeRefusal = "unverified-path"
	packageNestedBoundary packageScopeRefusal = "nested-package"
	packageProtectedPath  packageScopeRefusal = "protected-path"
)

const packageManifestName = "ailang.toml"

func (r packageScopeRefusal) Error() string { return "PackageScopeDenied: " + string(r) }

// preflightPackageScope checks the path frame against fresh filesystem facts.
// A missing final entry is a prospective write target. The caller still owns
// the operation-specific checks.
func preflightPackageScope(in packageScopePreflightInput) (string, error) {
	if in.moduleRoot != in.worktree || !cleanAbs(in.worktree) {
		return "", packageModuleRoot
	}
	dir, ok := strings.CutPrefix(in.scope, "package:")
	if !ok || ValidateGrantScope(EffectWorkspaceWrite, in.scope) != nil {
		return "", packagePathSyntax
	}
	remainder, ok := packageSourceRemainder(dir, in.requestPath)
	if !ok {
		return "", packagePathPrefix
	}
	parts := strings.Split(remainder, "/")
	for _, part := range parts {
		if part == "" || part == "." || part == ".." || strings.ContainsAny(part, "\\:\x00") {
			return "", packagePathSyntax
		}
	}

	root := filepath.Join(in.worktree, filepath.FromSlash(dir))
	resolved, err := filepath.EvalSymlinks(root)
	if err != nil {
		return "", packageUnverifiedPath
	}
	if resolved != root {
		return "", packageRootAlias
	}
	if current, ok := packageDirectoryIdentity(root); !ok || current != in.rootIdentity {
		return "", packageRootIdentity
	}
	if current, ok := packageDirectoryIdentity(filepath.Dir(root)); !ok || current != in.parentIdentity {
		return "", packageParentIdentity
	}
	current := in.worktree
	for _, part := range strings.Split(dir, "/") {
		if err := packageExactEntry(os.DirFS(current), part, fs.ReadDir, false); err != nil {
			return "", err
		}
		current = filepath.Join(current, part)
	}
	pathErr := walkPackageScopeTarget(root, dir, parts, in.reservedSubroots)
	protected := matchProtected(RebaseProtectedForSandbox(in.protected, dir), remainder)
	if PackageSourceAllowed(true, protected, pathErr == packageNestedBoundary, pathErr == nil) {
		return remainder, nil
	}
	if pathErr != nil {
		return "", pathErr
	}
	return "", packageProtectedPath
}

func walkPackageScopeTarget(current, dir string, parts, reservedSubroots []string) error {
	for i, part := range parts {
		next := filepath.Join(current, part)
		info, err := os.Lstat(next)
		final := i == len(parts)-1
		if err != nil && !(final && os.IsNotExist(err)) {
			return packageUnverifiedPath
		}
		if info != nil && info.Mode()&os.ModeSymlink != 0 {
			return packageSymlink
		}
		dir += "/" + part
		for _, reserved := range reservedSubroots {
			if foldProtectedKey(dir) == foldProtectedKey(reserved) {
				return packageNestedBoundary
			}
		}
		if final && i > 0 && foldProtectedKey(part) == foldProtectedKey(packageManifestName) {
			return packageNestedBoundary
		}
		if final && os.IsNotExist(err) {
			return nil
		}
		if info.IsDir() {
			// Check the physical directory before exact spelling, so a filesystem
			// case alias cannot hide the nested package boundary.
			if err := checkPackageManifest(next); err != nil {
				return err
			}
		}
		if err := packageExactEntry(os.DirFS(current), part, fs.ReadDir, false); err != nil {
			return err
		}
		if (!final && !info.IsDir()) || (final && !info.Mode().IsRegular()) {
			return packageUnverifiedPath
		}
		current = next
	}
	return nil
}

func checkPackageManifest(dir string) error {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return packageUnverifiedPath
	}
	for _, entry := range entries {
		if foldProtectedKey(entry.Name()) == foldProtectedKey(packageManifestName) {
			return packageNestedBoundary
		}
	}
	return nil
}

func packageDirectoryIdentity(path string) (packageFileIdentity, bool) {
	return packageDirectoryIdentityInfo(os.Lstat(path))
}

func packageDirectoryIdentityInfo(info os.FileInfo, err error) (packageFileIdentity, bool) {
	if err != nil || !info.IsDir() {
		return packageFileIdentity{}, false
	}
	stat := info.Sys().(*syscall.Stat_t)
	return packageFileIdentity{dev: uint64(stat.Dev), ino: uint64(stat.Ino)}, true
}

// Directory lookup can accept an alias spelling even when Lstat succeeds.
func packageExactEntry(dir fs.FS, name string, list func(fs.FS, string) ([]fs.DirEntry, error), rejectFolded bool) error {
	entries, err := list(dir, ".")
	if err != nil {
		return packageUnverifiedPath
	}
	err = packageEntrySpelling
	if rejectFolded {
		err = fs.ErrNotExist
	}
	for _, entry := range entries {
		if entry.Name() == name {
			err = nil
		} else if rejectFolded && foldProtectedKey(entry.Name()) == foldProtectedKey(name) {
			return packageEntrySpelling
		}
	}
	return err
}
