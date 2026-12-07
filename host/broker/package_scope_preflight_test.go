package broker

import (
	"os"
	"path/filepath"
	"syscall"
	"testing"
)

func TestPackageScopeVetoes(t *testing.T) {
	const dir = "packages/san"
	const child = "sub/file.ail"
	must := func(t *testing.T, err error) {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
	}
	record := func(t *testing.T, path string) packageFileIdentity {
		t.Helper()
		info, err := os.Stat(path)
		must(t, err)
		stat := info.Sys().(*syscall.Stat_t)
		return packageFileIdentity{dev: uint64(stat.Dev), ino: uint64(stat.Ino)}
	}
	makeChild := func(t *testing.T, root, rel string) {
		t.Helper()
		target := filepath.Join(root, rel)
		must(t, os.MkdirAll(filepath.Dir(target), 0o700))
		must(t, os.WriteFile(target, []byte("test\n"), 0o600))
	}
	fixture := func(t *testing.T) (packageScopePreflightInput, string) {
		t.Helper()
		worktree, err := filepath.EvalSymlinks(t.TempDir())
		must(t, err)
		root := filepath.Join(worktree, dir)
		makeChild(t, root, child)
		return packageScopePreflightInput{
			worktree: worktree, scope: "package:" + dir, moduleRoot: worktree, requestPath: dir + "/" + child,
			parentIdentity: record(t, filepath.Dir(root)), rootIdentity: record(t, root),
		}, root
	}
	check := func(t *testing.T, in packageScopePreflightInput, want string, wantErr error) {
		t.Helper()
		if got, err := preflightPackageScope(in); got != want || err != wantErr {
			t.Fatalf("preflight(%q) = %q, %v, want %q, %v", in.requestPath, got, err, want, wantErr)
		}
	}

	in, root := fixture(t)
	t.Run("valid-child", func(t *testing.T) { check(t, in, child, nil) })
	t.Run("strip-once", func(t *testing.T) {
		in := in
		remainder := dir + "/" + child
		makeChild(t, root, remainder)
		in.requestPath = dir + "/" + remainder
		check(t, in, remainder, nil)
	})
	t.Run("module-override", func(t *testing.T) {
		in := in
		in.moduleRoot = root
		check(t, in, "", packageModuleRoot)
	})
	t.Run("root-replaced", func(t *testing.T) {
		in, root := fixture(t)
		check(t, in, child, nil)
		must(t, os.Rename(root, root+"-old"))
		makeChild(t, root, child)
		check(t, in, "", packageRootIdentity)
	})
	t.Run("parent-replaced", func(t *testing.T) {
		in, root := fixture(t)
		check(t, in, child, nil)
		parent := filepath.Dir(root)
		must(t, os.Rename(parent, parent+"-old"))
		must(t, os.Mkdir(parent, 0o700))
		must(t, os.Rename(filepath.Join(parent+"-old", filepath.Base(root)), root))
		check(t, in, "", packageParentIdentity)
	})
	t.Run("alias-root", func(t *testing.T) {
		in := in
		must(t, os.Symlink(".", filepath.Join(in.worktree, "alias")))
		in.scope = "package:alias/" + dir
		in.requestPath = "alias/" + in.requestPath
		check(t, in, "", packageRootAlias)
	})
	for _, row := range []struct{ name, entry string }{{"in-root-link", "sub"}, {"final-link", child}} {
		t.Run(row.name, func(t *testing.T) {
			in, root := fixture(t)
			check(t, in, child, nil)
			target := filepath.Join(root, row.entry)
			must(t, os.Rename(target, target+"-real"))
			must(t, os.Symlink(filepath.Base(target)+"-real", target))
			check(t, in, "", packageSymlink)
		})
	}
	t.Run("entry-spelling", func(t *testing.T) {
		in := in
		in.requestPath = dir + "/sub/File.ail"
		_, err := os.Lstat(filepath.Join(root, "sub/File.ail"))
		if os.IsNotExist(err) {
			check(t, in, "sub/File.ail", nil)
		} else {
			must(t, err)
			check(t, in, "", packageEntrySpelling)
		}
	})
	for _, row := range []struct {
		name, path, remainder string
		want                  error
	}{
		{"missing-write-suffix", dir + "/sub/new.ail", "sub/new.ail", nil},
		{"dot", dir + "/sub/./file.ail", "", packagePathSyntax},
		{"dotdot", dir + "/sub/../sub/file.ail", "", packagePathSyntax},
		{"escape", dir + "/../../outside.ail", "", packagePathSyntax},
		{"duplicate-slash", dir + "//" + child, "", packagePathSyntax},
		{"outside-prefix", "packages/san-extra/x", "", packagePathPrefix},
		{"bare-root", dir, "", packagePathPrefix},
		{"empty-remainder", dir + "/", "", packagePathPrefix},
		{"missing-intermediate", dir + "/missing/new.ail", "", packageUnverifiedPath},
	} {
		t.Run(row.name, func(t *testing.T) {
			in := in
			in.requestPath = row.path
			check(t, in, row.remainder, row.want)
		})
	}
}
