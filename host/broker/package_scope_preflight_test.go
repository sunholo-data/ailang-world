package broker

import (
	"io/fs"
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
		if got, err := preflightPackageScope(in, "write"); got != want || err != wantErr {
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
	t.Run("nested-package-alias", func(t *testing.T) {
		in, root := fixture(t)
		makeChild(t, root, "sub/ailang.toml")
		must(t, os.Symlink("sub", filepath.Join(root, "alias")))
		in.requestPath = dir + "/alias/file.ail"
		check(t, in, "", packageSymlink)
	})
	t.Run("case-variant", func(t *testing.T) {
		in, root := fixture(t)
		makeChild(t, root, "case-probe")
		variant, err := os.Lstat(filepath.Join(root, "CASE-PROBE"))
		if os.IsNotExist(err) {
			t.Skip("case probe: CASE-PROBE did not resolve to case-probe on this volume")
		}
		must(t, err)
		original, err := os.Lstat(filepath.Join(root, "case-probe"))
		must(t, err)
		if !os.SameFile(original, variant) {
			t.Fatal("case probe: CASE-PROBE resolved to a different file")
		}
		t.Log("case probe: CASE-PROBE and case-probe resolve to the same file")
		makeChild(t, root, "sub/AILANG.TOML")
		makeChild(t, root, "sub/x.ail")
		in.requestPath = dir + "/SUB/x.ail"
		check(t, in, "", packageNestedBoundary)
	})
	t.Run("folded-manifest", func(t *testing.T) {
		in, root := fixture(t)
		makeChild(t, root, "sub/AILANG.TOML")
		check(t, in, "", packageNestedBoundary)
	})
	t.Run("manifested-subroot", func(t *testing.T) {
		in, root := fixture(t)
		makeChild(t, root, "sub/deep/ailang.toml")
		in.requestPath = dir + "/sub/deep/new.ail"
		check(t, in, "", packageNestedBoundary)
	})
	t.Run("late-manifest", func(t *testing.T) {
		in, root := fixture(t)
		check(t, in, child, nil)
		makeChild(t, root, "sub/ailang.toml")
		check(t, in, "", packageNestedBoundary)
	})
	t.Run("reserved-subroot", func(t *testing.T) {
		in, _ := fixture(t)
		in.reservedSubroots = []string{dir + "/sub"}
		check(t, in, "", packageNestedBoundary)
	})
	t.Run("folded-reservation", func(t *testing.T) {
		in, root := fixture(t)
		const rel = "caf\u00e9/sub/x.ail"
		makeChild(t, root, rel)
		in.requestPath = dir + "/" + rel
		in.reservedSubroots = []string{dir + "/cafe\u0301/\u017fub"}
		check(t, in, "", packageNestedBoundary)
	})
	t.Run("nested-manifest-create", func(t *testing.T) {
		in, root := fixture(t)
		for _, rel := range []string{"sub/ailang.toml", "sub/AILANG.TOML"} {
			in.requestPath = dir + "/" + rel
			check(t, in, "", packageNestedBoundary)
		}
		in.requestPath = dir + "/ailang.toml"
		check(t, in, "ailang.toml", nil)
		makeChild(t, root, "ailang.toml")
		check(t, in, "ailang.toml", nil)
	})
	t.Run("prospective-protection", func(t *testing.T) {
		in, _ := fixture(t)
		const rel = "sub/new.ail"
		in.requestPath = dir + "/" + rel
		for _, row := range []struct {
			name, pattern string
		}{
			{"rebased-directory", "PACKAGES/SAN/SUB/**"},
			{"basename", "NEW.*"},
			{"ancestor", "packages/**"},
		} {
			t.Run(row.name, func(t *testing.T) {
				in := in
				var err error
				in.protected, err = ParseProtectedPatterns([]string{row.pattern})
				must(t, err)
				check(t, in, "", packageProtectedPath)
			})
		}
		var err error
		in.protected, err = ParseProtectedPatterns([]string{"sub/**"})
		must(t, err)
		check(t, in, rel, nil)
	})
	t.Run("root-spelling", func(t *testing.T) {
		// The grant grammar is lowercase, so the alias lives on disk: the grant
		// names packages/san while the physical directory is Packages/san.
		worktree, err := filepath.EvalSymlinks(t.TempDir())
		must(t, err)
		makeChild(t, filepath.Join(worktree, "Packages/san"), child)
		root := filepath.Join(worktree, dir)
		if _, err := os.Lstat(root); os.IsNotExist(err) {
			t.Skip("case probe: packages did not resolve to Packages on this volume")
		}
		t.Log("case probe: packages resolves to Packages")
		in := packageScopePreflightInput{
			worktree: worktree, scope: "package:" + dir, moduleRoot: worktree, requestPath: dir + "/" + child,
			parentIdentity: record(t, filepath.Dir(root)), rootIdentity: record(t, root),
		}
		check(t, in, "", packageEntrySpelling)
	})
	t.Run("fifo-final", func(t *testing.T) {
		in, root := fixture(t)
		must(t, syscall.Mkfifo(filepath.Join(root, "sub/pipe"), 0o600))
		in.requestPath = dir + "/sub/pipe"
		check(t, in, "", packageUnverifiedPath)
	})
	t.Run("manifested-directory-final", func(t *testing.T) {
		in, root := fixture(t)
		makeChild(t, root, "sub/ailang.toml")
		in.requestPath = dir + "/sub"
		check(t, in, "", packageNestedBoundary)
	})
	t.Run("entry-spelling", func(t *testing.T) {
		in := in
		in.requestPath = dir + "/sub/File.ail"
		check(t, in, "", packageEntrySpelling)
	})
	t.Run("missing-suffix-veto", func(t *testing.T) {
		in := in
		in.reservedSubroots = []string{dir + "/MISSING/ReSeRvEd"}
		for _, rel := range []string{"missing/reserved/x.ail", "missing/inner/AILANG.TOML"} {
			in.requestPath = dir + "/" + rel
			if got, err := preflightPackageScope(in, "write"); got != "" || err != packageNestedBoundary {
				t.Errorf("missing suffix %q: got %q, %v, want nested-package", rel, got, err)
			}
		}
		if !absent(filepath.Join(root, "missing")) {
			t.Fatal("vetoed suffix appeared")
		}
	})
	t.Run("missing-suffix-fold", func(t *testing.T) {
		// Supply a folded competitor for the absent first entry via the listing.
		list := func(fs.FS, string) ([]fs.DirEntry, error) { return os.ReadDir(filepath.Join(root, "sub")) }
		err := walkPackageScopeTarget(root, dir, "write", []string{"FILE.ail", "x.ail"}, nil, list)
		if err != packageEntrySpelling || !absent(filepath.Join(root, "FILE.ail")) {
			t.Fatalf("absent ancestor with a folded competitor: got %v, want entry-spelling with no creation", err)
		}
	})
	t.Run("entry-appeared-after-lstat", func(t *testing.T) {
		_, root := fixture(t)
		target := filepath.Join(root, "appeared.ail")
		list := func(dir fs.FS, name string) ([]fs.DirEntry, error) {
			must(t, os.WriteFile(target, []byte("appeared"), 0o600))
			return fs.ReadDir(dir, name)
		}
		err := walkPackageScopeTarget(root, dir, "write", []string{"appeared.ail"}, nil, list)
		if err != packageUnverifiedPath || string(mustRead(t, target)) != "appeared" {
			t.Fatalf("entry appearing after Lstat must be unverified: got %v", err)
		}
	})
	t.Run("missing-suffix-protected", func(t *testing.T) {
		in := in
		in.requestPath = dir + "/missing/deep/x.ail"
		in.protected = []string{"PACKAGES/SAN/MISSING/**"}
		check(t, in, "", packageProtectedPath)
		if !absent(filepath.Join(root, "missing")) {
			t.Fatal("protected suffix appeared")
		}
	})
	t.Run("edit-delete-missing-parent", func(t *testing.T) {
		in := in
		in.requestPath = dir + "/missing/deep/x.ail"
		for _, op := range []string{"edit", "delete"} {
			if got, err := preflightPackageScope(in, op); got != "" || err != packageUnverifiedPath || !absent(filepath.Join(root, "missing")) {
				t.Errorf("%s crossed a missing parent: got %q, %v, want unverified-path with no creation", op, got, err)
			}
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
		{"missing-intermediate", dir + "/missing/new.ail", "missing/new.ail", nil},
		{"backslash-component", dir + "/sub\\file.ail", "", packagePathSyntax},
		{"colon-component", dir + "/sub/a:b.ail", "", packagePathSyntax},
		{"nul-component", dir + "/sub/a\x00.ail", "", packagePathSyntax},
		{"directory-final", dir + "/sub", "", packageUnverifiedPath},
	} {
		t.Run(row.name, func(t *testing.T) {
			in := in
			in.requestPath = row.path
			check(t, in, row.remainder, row.want)
		})
	}
}
