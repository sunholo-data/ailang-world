package broker

import (
	"context"
	"crypto/sha256"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"syscall"
	"testing"
	"time"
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
	testPostParsePathClasses(t)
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
	placed := filepath.Join(h.WorkspaceRoot, "tool")
	retryOK(t, os.WriteFile(placed, []byte("tool"), 0700))
	hashDenied := filepath.Join(dir, "hash-denied")
	retryOK(t, os.WriteFile(hashDenied, []byte("tool"), 0100))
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
		{"argv-chain-placement", func(m map[string]any) { command(m, placed) }, false, false},
		{"hash-denied", func(m map[string]any) { command(m, hashDenied) }, true, true},
		{"missing-command", func(m map[string]any) { command(m, missing) }, true, true},
		{"missing-bare", func(m map[string]any) { command(m, "world-no-such-tool") }, true, true},
		{"illegal-path-only", func(m map[string]any) { command(m, "world-no-such-tool"); m["path"] = []string{equal} }, false, true},
		{"legal-path-alternative", func(m map[string]any) { command(m, "world-no-such-tool"); m["path"] = []string{equal, dir} }, true, true},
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
	// Malformed bytes naming the very same repairable root still have no digest.
	malformed := retryJSON(t, bin, root(loop))
	retryOK(t, os.WriteFile(file, malformed[:len(malformed)-1], 0600))
	if _, err := loadExecProfileFile(file, h, forbidden); !errors.As(err, &startup) || startup.EnvDependent || !errors.As(err, &profile) || profile.EnvDependent {
		t.Fatalf("malformed loop profile: %v", err)
	}
	assertRetryClassDigest(t, dir, h, forbidden, false)
	retryOK(t, os.WriteFile(file, retryJSON(t, bin, nil), 0000))
	retryOK(t, os.Chmod(file, 0000))
	if p, err := loadExecProfileFile(file, h, forbidden); p != nil || !errors.As(err, &startup) || startup.EnvDependent {
		t.Fatalf("unreadable file: %v %v", p, err)
	}
	assertRetryClassDigest(t, dir, h, forbidden, false)
	retryOK(t, os.Chmod(file, 0600))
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

func TestRetryExcludedRefusesFIFO(t *testing.T) {
	dir, bin, h, forbidden := dirFixture(t)
	file := filepath.Join(dir, "proj.json")
	data := retryJSON(t, bin, func(m map[string]any) {
		m["read_roots"] = []string{filepath.Join(dir, "missing")}
	})
	retryOK(t, os.WriteFile(file, data, 0600))
	st := &ExecStartup{Profiles: map[string]*ExecProfile{}, Sources: map[string]string{}}
	_, err := loadExecProfilesDir(dir, h, forbidden, st, nil)
	retryOK(t, err)
	if len(st.Excluded) != 1 || st.Excluded[0].StartupSHA256 == "" {
		t.Fatal("startup did not retain the excluded profile")
	}
	x := st.Excluded[0]
	retryOK(t, os.Remove(file))
	retryOK(t, syscall.Mkfifo(file, 0600))
	done := make(chan struct{})
	go func() {
		defer close(done)
		p, source, err := RetryExcluded(x, ExecLoadInputs{Paths: h, forbidden: forbidden}, st.Profiles)
		if p != nil || source != "" || err == nil || err.Error() != "changed since startup; restart serve to load it" {
			t.Errorf("FIFO retry = %v %q %v", p, source, err)
		}
	}()
	t.Cleanup(func() {
		select {
		case <-done:
			return
		default:
		}
		// Release a reader stuck opening the FIFO, including under mutation.
		writerDone := make(chan struct{})
		go func() {
			defer close(writerDone)
			writer, err := os.OpenFile(file, os.O_WRONLY, 0)
			if err == nil {
				err = writer.Close()
			}
			if err != nil {
				t.Error(err)
			}
		}()
		select {
		case <-writerDone:
		case <-time.After(30 * time.Second):
			t.Fatal("FIFO cleanup writer did not finish")
		}
		select {
		case <-done:
		case <-time.After(30 * time.Second):
			t.Fatal("FIFO cleanup did not release retry")
		}
	})
	select {
	case <-done:
	case <-time.After(30 * time.Second):
		t.Fatal("retry blocked on replacement FIFO")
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
	var startup *ExecStartupError
	if p, source, err := RetryExcluded(x, in, st.Profiles); p != nil || source != "" || !errors.As(err, &startup) || !startup.EnvDependent {
		t.Fatalf("unrepaired retry: %v %q %v", p, source, err)
	}
	retryOK(t, os.Symlink(h.WorkspaceRoot, missing))
	reject(x, in, st.Profiles, "read_roots", false)
	retryOK(t, os.Remove(missing))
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

	for _, kind := range []string{"command", "seed"} {
		t.Run(kind, func(t *testing.T) {
			dir, bin, h, forbidden := dirFixture(t)
			file := filepath.Join(dir, "proj.json")
			missing := filepath.Join(dir, "missing")
			target, allowed, want := h.StateDir, bin, "inside the state dir"
			if kind == "command" {
				target = filepath.Join(h.WorkspaceRoot, "tool")
				retryOK(t, os.WriteFile(target, []byte("tool"), 0700))
				allowed, want = filepath.Join(bin, "go"), "inside the workspace root"
			}
			data := retryJSON(t, bin, func(m map[string]any) {
				if kind == "command" {
					m["commands"].(map[string]any)["test"].(map[string]any)["argv"] = []string{missing}
					m["probe"] = []string{filepath.Join(bin, "go"), "--version"}
				} else {
					m["caches"] = map[string]any{"SEED": map[string]any{"seed": missing}}
				}
			})
			retryOK(t, os.WriteFile(file, data, 0600))
			writeDirProfile(t, dir, "good.json", "good", bin)
			st := &ExecStartup{Profiles: map[string]*ExecProfile{}, Sources: map[string]string{}}
			_, err := loadExecProfilesDir(dir, h, forbidden, st, nil)
			retryOK(t, err)
			if len(st.Excluded) != 1 || st.Profiles["good"] == nil || st.Excluded[0].Project != "proj" || st.Excluded[0].StartupSHA256 != fmt.Sprintf("%x", sha256.Sum256(data)) {
				t.Fatalf("startup: %+v", st)
			}
			in := ExecLoadInputs{Paths: h, forbidden: forbidden, sources: st.Sources}
			retryOK(t, os.Symlink(target, missing))
			p, source, err := RetryExcluded(st.Excluded[0], in, st.Profiles)
			var startup *ExecStartupError
			if p != nil || source != "" || !errors.As(err, &startup) || startup.EnvDependent || !strings.Contains(err.Error(), want) {
				t.Fatalf("forbidden retry: %v %q %v, want %q", p, source, err, want)
			}
			retryOK(t, os.Remove(missing))
			retryOK(t, os.Symlink(allowed, missing))
			p, source, err = RetryExcluded(st.Excluded[0], in, st.Profiles)
			if err != nil || p == nil || p.Project != "proj" || source != file || p.Digest != "sha256:"+st.Excluded[0].StartupSHA256 {
				t.Fatalf("allowed retry: %v %q %v", p, source, err)
			}
		})
	}
}

func TestLoadErrorClassCommandOrder(t *testing.T) {
	dir, bin, h, forbidden := dirFixture(t)
	file := filepath.Join(dir, "proj.json")
	writeDirProfile(t, dir, "good.json", "good", bin)
	missing := filepath.Join(dir, "missing")
	for _, tc := range []struct {
		name, second, wantID string
		env                  bool
	}{
		{"mixed", "relative/bad", "z", false},
		{"repairable", missing + "-other", "a", true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			commands := map[string]any{
				"a": map[string]any{"argv": []string{missing}},
				"z": map[string]any{"argv": []string{tc.second}},
			}
			// Use the original single-command diagnostic as the expected reason.
			single := retryJSON(t, bin, func(m map[string]any) {
				m["commands"] = map[string]any{tc.wantID: commands[tc.wantID]}
			})
			_, err := loadExecProfileBytes(file, single, ExecLoadInputs{Paths: h, forbidden: forbidden})
			var startup *ExecStartupError
			if !errors.As(err, &startup) || startup.EnvDependent != tc.env || !strings.Contains(err.Error(), "commands."+tc.wantID+".argv") {
				t.Fatalf("single command: %v", err)
			}
			want := err.Error()
			data := retryJSON(t, bin, func(m map[string]any) { m["commands"] = commands })
			retryOK(t, os.WriteFile(file, data, 0600))
			for i := 0; i < 50; i++ {
				st := &ExecStartup{Profiles: map[string]*ExecProfile{}, Sources: map[string]string{}}
				_, err := loadExecProfilesDir(dir, h, forbidden, st, nil)
				retryOK(t, err)
				if len(st.Excluded) != 1 || st.Profiles["good"] == nil || st.Profiles["proj"] != nil || st.Excluded[0].Reason != want || (st.Excluded[0].StartupSHA256 != "") != tc.env {
					t.Fatalf("load %d: exclusions=%+v loaded=%v, want %q digest=%v", i, st.Excluded, st.Profiles, want, tc.env)
				}
			}
		})
	}
}

func TestLoadErrorClassPostParseCommandOrder(t *testing.T) {
	dir, bin, h, forbidden := dirFixture(t)
	file := filepath.Join(dir, "proj.json")
	in := ExecLoadInputs{Paths: h, forbidden: forbidden}
	missing := filepath.Join(dir, "missing")
	placed := filepath.Join(h.WorkspaceRoot, "tool")
	retryOK(t, os.WriteFile(placed, []byte("tool"), 0700))
	for _, tc := range []struct {
		name, second, wantPath, reason string
		env                            bool
	}{
		{"mixed", placed, placed, "inside the workspace root", false},
		{"repairable", missing + "-other", missing, "no such file or directory", true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			p, err := ParseExecProfile(retryJSON(t, bin, nil))
			retryOK(t, err)
			retryOK(t, checkExecProfilePaths(file, p, in))
			p.Commands = map[string]ExecProfileCommand{"single": {Argv0: tc.wantPath}}
			err = checkExecProfilePaths(file, p, in)
			var startup *ExecStartupError
			if !errors.As(err, &startup) || startup.EnvDependent != tc.env || !strings.Contains(err.Error(), tc.reason) {
				t.Fatalf("single command path: %v", err)
			}
			want := err.Error()
			p.Commands = map[string]ExecProfileCommand{"a": {Argv0: missing}, "z": {Argv0: tc.second}}
			for i := 0; i < 50; i++ {
				err := checkExecProfilePaths(file, p, in)
				var startup *ExecStartupError
				if !errors.As(err, &startup) || startup.EnvDependent != tc.env || err.Error() != want {
					t.Fatalf("path check %d: %v, want %q env=%v", i, err, want, tc.env)
				}
			}
		})
	}
}

func TestRetryExcludedSkipsWrongStemAndUnreadable(t *testing.T) {
	dir, bin, h, forbidden := dirFixture(t)
	writeDirProfile(t, dir, "good.json", "good", bin)
	writeDirProfile(t, dir, "wrong.json", "other", bin)
	writeDirProfile(t, dir, "dup.json", "dup", bin)
	writeDirProfile(t, dir, "new.proposed.json", "new", bin)
	missing := filepath.Join(dir, "missing")
	broken := func(name, project string) string {
		file := filepath.Join(dir, name+".json")
		retryOK(t, os.WriteFile(file, retryJSON(t, bin, func(m map[string]any) { m["project"] = project; m["read_roots"] = []string{missing} }), 0600))
		return file
	}
	flagged := broken("broken-dup", "broken-dup")
	broken("eligible", "eligible")
	broken("foo", "bar")
	retryOK(t, os.Symlink(missing, filepath.Join(dir, "dangling.json")))
	unreadable := writeDirProfile(t, dir, "unreadable.json", "unreadable", bin)
	retryOK(t, os.Chmod(unreadable, 0000))
	t.Cleanup(func() { retryOK(t, os.Chmod(unreadable, 0600)) })
	st := &ExecStartup{Profiles: map[string]*ExecProfile{"dup": {Project: "dup"}, "broken-dup": {Project: "broken-dup"}}, Sources: map[string]string{"dup": "/flagged", "broken-dup": "/flagged"}}
	_, err := loadExecProfilesDir(dir, h, forbidden, st, nil)
	retryOK(t, err)
	want := map[string]bool{"wrong": false, "dup": false, "broken-dup": false, "dangling": false, "unreadable": false, "eligible": true, "foo": true}
	if len(st.Excluded) != len(want) || st.Profiles["good"] == nil || st.Profiles["new"] != nil {
		t.Fatalf("startup exclusions: %+v", st.Excluded)
	}
	for _, x := range st.Excluded {
		env, ok := want[x.Project]
		if !ok || (x.StartupSHA256 != "") != env {
			t.Fatalf("unexpected digest: %+v", x)
		}
		if x.Project == "foo" {
			mustMkdir(t, missing)
			p, source, err := RetryExcluded(x, ExecLoadInputs{Paths: h, forbidden: forbidden}, st.Profiles)
			if p != nil || source != "" || err == nil || !strings.Contains(err.Error(), "not its file name") {
				t.Fatalf("repaired mismatch: %v %q %v", p, source, err)
			}
			retryOK(t, os.Remove(missing))
		}
	}
	cfg := ExecStartupConfig{Paths: h, ProfilesDir: dir, SandboxDir: ExecSandboxOuterContainer, EphemeralContainer: true}
	ctx := context.Background()
	outer, err := StartExec(ctx, cfg)
	retryOK(t, err)
	if outer.Profiles["good"] == nil || len(outer.Excluded) == 0 || outer.LoadInputs.Paths != h || outer.LoadInputs.LongMaxTimeoutMS != ExecLongMaxTimeoutMS || len(outer.LoadInputs.forbidden) != 3 || outer.LoadInputs.sources["good"] != outer.Sources["good"] {
		t.Fatal("outer control missing")
	}
	outer.Sources["good"] = "changed"
	if outer.LoadInputs.sources["good"] == "changed" {
		t.Fatal("startup source snapshot aliased")
	}
	for _, x := range outer.Excluded {
		if x.StartupSHA256 != "" {
			t.Fatalf("outer digest: %+v", x)
		}
	}
	// A probe failure never retains the load digest, even for an out-of-time probe.
	good := st.Profiles["good"]
	retryOK(t, st.applyProbe([]*ExecProfile{good}, 0, []error{&ExecProbeError{Project: "good", Failed: []ExecProbeArmFailure{{Arm: ExecProbeArmToolchain, Why: "deadline", spent: true}}}}))
	if last := st.Excluded[len(st.Excluded)-1]; last.StartupSHA256 != "" || !last.OutOfTime {
		t.Fatal("probe failure retained digest")
	}
	cfg.ProfileFiles = []string{flagged}
	if st, err := StartExec(ctx, cfg); st != nil || err == nil {
		t.Fatalf("flagged broken profile admitted: %v %v", st, err)
	}
}

func testPostParsePathClasses(t *testing.T) {
	dir, bin, h, forbidden := dirFixture(t)
	file := filepath.Join(dir, "proj.json")
	loop := filepath.Join(dir, "loop")
	retryOK(t, os.Symlink(loop, loop))
	nonexec := filepath.Join(dir, "nonexec")
	retryOK(t, os.WriteFile(nonexec, []byte("file"), 0600))
	placed := filepath.Join(h.WorkspaceRoot, "tool")
	retryOK(t, os.WriteFile(placed, []byte("tool"), 0700))
	equal := filepath.Join(dir, "x=y")
	retryOK(t, os.WriteFile(equal, []byte("tool"), 0700))
	equalLink := filepath.Join(dir, "equals-link")
	retryOK(t, os.Symlink(equal, equalLink))
	in := ExecLoadInputs{Paths: h, forbidden: forbidden}
	raw := retryJSON(t, bin, nil)
	for _, tc := range []struct {
		name, path string
		env        bool
	}{
		{"argv-loop", loop, true},
		{"argv-nonexec", nonexec, true},
		{"argv-invalid", filepath.Join(dir, "x\x00"), false},
		{"argv-overlong", filepath.Join(dir, strings.Repeat("x", 300)), false},
		{"argv-placement", placed, false},
		{"argv-resolved-equals", equalLink, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			p, err := ParseExecProfile(raw)
			retryOK(t, err)
			retryOK(t, checkExecProfilePaths(file, p, in))
			p.Probe.Argv0 = tc.path
			var startup *ExecStartupError
			if err := checkExecProfilePaths(file, p, in); !errors.As(err, &startup) || startup.EnvDependent != tc.env {
				t.Fatalf("post-parse %s: %v, want env=%v", tc.name, err, tc.env)
			}
		})
	}
}
