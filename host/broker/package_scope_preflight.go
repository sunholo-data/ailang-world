package broker

import (
	"os"
	"path/filepath"
	"strings"

	"golang.org/x/sys/unix"
)

type packageFileIdentity struct{ dev, ino uint64 }

type packageScopePreflightInput struct {
	worktree, scope, moduleRoot, requestPath string
	parentIdentity, rootIdentity             packageFileIdentity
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
)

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
		if err := packageExactEntry(current, part); err != nil {
			return "", err
		}
		current = filepath.Join(current, part)
	}
	for i, part := range parts {
		next := filepath.Join(current, part)
		info, err := os.Lstat(next)
		final := i == len(parts)-1
		if final && os.IsNotExist(err) {
			return remainder, nil
		}
		if err != nil {
			return "", packageUnverifiedPath
		}
		if info.Mode()&os.ModeSymlink != 0 {
			return "", packageSymlink
		}
		if err := packageExactEntry(current, part); err != nil {
			return "", err
		}
		if (!final && !info.IsDir()) || (final && !info.Mode().IsRegular()) {
			return "", packageUnverifiedPath
		}
		current = next
	}
	return remainder, nil
}

func packageDirectoryIdentity(path string) (packageFileIdentity, bool) {
	var stat unix.Stat_t
	if err := unix.Lstat(path, &stat); err != nil || stat.Mode&unix.S_IFMT != unix.S_IFDIR {
		return packageFileIdentity{}, false
	}
	return packageFileIdentity{dev: uint64(stat.Dev), ino: uint64(stat.Ino)}, true
}

// Directory lookup can accept an alias spelling even when Lstat succeeds.
func packageExactEntry(dir, name string) error {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return packageUnverifiedPath
	}
	for _, entry := range entries {
		if entry.Name() == name {
			return nil
		}
	}
	return packageEntrySpelling
}
