package broker

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func retryOK(t *testing.T, err error) {
	t.Helper()
	if err != nil {
		t.Fatal(err)
	}
}

func retryJSON(t *testing.T, bin string, edit func(map[string]any)) []byte {
	t.Helper()
	return profileJSON(t, bin, func(m map[string]any) {
		m["project"] = "proj"
		delete(m, "read_roots")
		delete(m, "caches")
		if edit != nil {
			edit(m)
		}
	})
}

func TestLoadErrorClassDecidesRetry(t *testing.T) {
	dir, bin, h, forbidden := dirFixture(t)
	file := filepath.Join(dir, "proj.json")
	missing := filepath.Join(dir, "missing")
	loop := filepath.Join(dir, "loop")
	retryOK(t, os.Symlink(loop, loop))
	equal := filepath.Join(dir, "a=b")
	retryOK(t, os.WriteFile(equal, []byte("tool"), 0700))
	locked := filepath.Join(dir, "locked")
	mustMkdir(t, locked)
	retryOK(t, os.Chmod(locked, 0000))
	t.Cleanup(func() { retryOK(t, os.Chmod(locked, 0700)) })
	workspaceLink := filepath.Join(dir, "workspace-link")
	retryOK(t, os.Symlink(h.WorkspaceRoot, workspaceLink))
	command := func(m map[string]any, argv string) {
		m["commands"] = map[string]any{"test": map[string]any{"argv": []string{argv}}}
	}
	root := func(path string) func(map[string]any) {
		return func(m map[string]any) { m["read_roots"] = []string{path} }
	}
	seed := func(path string) func(map[string]any) {
		return func(m map[string]any) { m["caches"] = map[string]any{"SEED": map[string]any{"seed": path}} }
	}
	for _, tc := range []struct {
		name       string
		edit       func(map[string]any)
		env        bool
		profileErr bool
	}{
		{"unknown", func(m map[string]any) { m["extra"] = true }, false, true},
		{"project", func(m map[string]any) { m["project"] = "BAD" }, false, true},
		{"command", func(m map[string]any) { m["commands"] = map[string]any{"test": map[string]any{"argv": []string{}}} }, false, true},
		{"probe", func(m map[string]any) { m["probe"] = []string{} }, false, true},
		{"slash", func(m map[string]any) { command(m, "a/b") }, false, true},
		{"equals", func(m map[string]any) { command(m, equal) }, false, true},
		{"missing-equals", func(m map[string]any) { command(m, equal+"missing") }, false, true},
		{"missing-command", func(m map[string]any) { command(m, missing) }, true, true},
		{"missing-bare", func(m map[string]any) { command(m, "world-no-such-tool") }, true, true},
		{"missing-probe", func(m map[string]any) { m["probe"] = []string{missing} }, true, true},
		{"loop-root", root(loop), true, true},
		{"overlong-root", root(filepath.Join(dir, strings.Repeat("x", 300))), false, true},
		{"nul-root", root(filepath.Join(dir, "nul\x00")), false, true},
		{"missing-root", root(missing), true, true},
		{"notdir-root", root(filepath.Join(equal, "child")), true, true},
		{"denied-root", root(filepath.Join(locked, "child")), true, true},
		{"literal-root", root(h.WorkspaceRoot), false, true},
		{"resolved-root", root(workspaceLink), false, true},
		{"missing-seed", seed(missing), true, false},
		{"file-seed", seed(equal), true, false},
		{"placed-seed", seed(h.StateDir), false, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			retryOK(t, os.WriteFile(file, retryJSON(t, bin, tc.edit), 0600))
			p, err := loadExecProfileFile(file, h, forbidden)
			var startup *ExecStartupError
			var profile *ExecProfileError
			if p != nil || !errors.As(err, &startup) || startup.EnvDependent != tc.env || errors.As(err, &profile) != tc.profileErr || (profile != nil && profile.EnvDependent != tc.env) {
				t.Fatalf("profile=%v error=%v startup=%+v field=%+v want env=%v", p, err, startup, profile, tc.env)
			}
		})
	}
	retryOK(t, os.WriteFile(file, []byte("{"), 0600))
	var startup *ExecStartupError
	var profile *ExecProfileError
	if _, err := loadExecProfileFile(file, h, forbidden); !errors.As(err, &startup) || startup.EnvDependent || !errors.As(err, &profile) || profile.EnvDependent {
		t.Fatalf("malformed JSON: %v", err)
	}
	retryOK(t, os.WriteFile(file, retryJSON(t, bin, nil), 0600))
	if p, err := loadExecProfileFile(file, h, forbidden); err != nil || p == nil {
		t.Fatalf("valid control: %v", err)
	}
}
