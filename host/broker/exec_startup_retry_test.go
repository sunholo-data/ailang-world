package broker

import (
	"crypto/sha256"
	"errors"
	"fmt"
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
	writeDirProfile(t, dir, "good.json", "good", bin)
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
			assertRetryClassDigest(t, dir, h, forbidden, tc.env)
		})
	}
	retryOK(t, os.WriteFile(file, []byte("{"), 0600))
	var startup *ExecStartupError
	var profile *ExecProfileError
	if _, err := loadExecProfileFile(file, h, forbidden); !errors.As(err, &startup) || startup.EnvDependent || !errors.As(err, &profile) || profile.EnvDependent {
		t.Fatalf("malformed JSON: %v", err)
	}
	assertRetryClassDigest(t, dir, h, forbidden, false)
	retryOK(t, os.WriteFile(file, retryJSON(t, bin, nil), 0600))
	if p, err := loadExecProfileFile(file, h, forbidden); err != nil || p == nil {
		t.Fatalf("valid control: %v", err)
	}
}

func assertRetryClassDigest(t *testing.T, dir string, h ExecHostPaths, forbidden []namedRoot, env bool) {
	t.Helper()
	st := &ExecStartup{Profiles: map[string]*ExecProfile{}, Sources: map[string]string{}}
	_, err := loadExecProfilesDir(dir, h, forbidden, st, nil)
	retryOK(t, err)
	if len(st.Excluded) != 1 || st.Profiles["good"] == nil || (st.Excluded[0].StartupSHA256 != "") != env {
		t.Fatalf("want digest=%v, exclusions=%+v loaded=%v", env, st.Excluded, st.Profiles)
	}
}

func TestRetryExcludedAdmitsOnlyStartupBytes(t *testing.T) {
	dir, bin, h, forbidden := dirFixture(t)
	file := filepath.Join(dir, "proj.json")
	missing := filepath.Join(dir, "missing")
	data := retryJSON(t, bin, func(m map[string]any) {
		m["read_roots"] = []string{missing}
		m["commands"].(map[string]any)["test"].(map[string]any)["long_timeout_ms"] = 12000
	})
	retryOK(t, os.WriteFile(file, data, 0600))
	writeDirProfile(t, dir, "good.json", "good", bin)
	st := &ExecStartup{Profiles: map[string]*ExecProfile{}, Sources: map[string]string{}, LongMaxTimeoutMS: 20000}
	_, err := loadExecProfilesDir(dir, h, forbidden, st, nil)
	retryOK(t, err)
	if len(st.Excluded) != 1 || st.Profiles["good"] == nil {
		t.Fatalf("startup: %+v", st)
	}
	x := st.Excluded[0]
	if x.StartupSHA256 != fmt.Sprintf("%x", sha256.Sum256(data)) || x.File != file || x.Project != "proj" {
		t.Fatalf("startup exclusion: %+v", x)
	}
	in := ExecLoadInputs{Paths: h, forbidden: forbidden, LongMaxTimeoutMS: st.LongMaxTimeoutMS, sources: st.Sources}
	reject := func(x ExecProfileExclusion, in ExecLoadInputs, loaded map[string]*ExecProfile, want string, exact bool) {
		t.Helper()
		p, source, err := RetryExcluded(x, in, loaded)
		if p != nil || source != "" || err == nil || !strings.Contains(err.Error(), want) || (exact && err.Error() != want) {
			t.Fatalf("retry = %v %q %v, want %q", p, source, err, want)
		}
	}
	mustMkdir(t, missing)
	p, source, err := RetryExcluded(x, in, st.Profiles)
	if err != nil || p == nil || p.Project != "proj" || source != file || p.Digest != "sha256:"+x.StartupSHA256 {
		t.Fatalf("repaired: %v %q %v", p, source, err)
	}
	const changed = "changed since startup; restart serve to load it"
	empty := x
	empty.StartupSHA256 = ""
	reject(empty, in, st.Profiles, changed, true)
	lower := in
	lower.LongMaxTimeoutMS = 10000
	reject(x, lower, st.Profiles, "long_timeout_ms", false)
	reject(x, in, map[string]*ExecProfile{"proj": p}, "already configured", false)
	retryOK(t, os.WriteFile(file, append(append([]byte(nil), data...), ' '), 0600))
	reject(x, in, st.Profiles, changed, true)
	retryOK(t, os.Remove(file))
	reject(x, in, st.Profiles, changed, true)
	forbiddenFile := filepath.Join(h.WorkspaceRoot, "proj.json")
	retryOK(t, os.WriteFile(forbiddenFile, data, 0600))
	retryOK(t, os.Symlink(forbiddenFile, file))
	reject(x, in, st.Profiles, "inside the workspace root", false)
}
