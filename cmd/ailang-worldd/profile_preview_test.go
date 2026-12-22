package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"strings"
	"syscall"
	"testing"

	"github.com/sunholo-data/ailang-world/host/sketchtest"
)

// Row 269 Phase 2a S1 (w-ui-profile-propose-and-presets.md §5 O12).

// TestProfilePreviewLaws replays onboarding.ail's goPreviewRefusal and previewSizeOk rows
// through the Go mirrors, and requires the contract to name every fact (O12).
func TestProfilePreviewLaws(t *testing.T) {
	path := filepath.Join("..", "..", "design_docs", "sketches", "onboarding.ail")
	laws := sketchtest.Pick(t, sketchtest.Load(t, path, "sketches/onboarding"), "previewSizeOk", "goPreviewRefusal")
	n := sketchtest.Replay(t, laws, map[string]sketchtest.Mirror{
		"previewSizeOk": func(tb testing.TB, a []any) any { return previewSizeOk(int(sketchtest.Int(tb, a, 0))) },
		"goPreviewRefusal": func(tb testing.TB, a []any) any {
			return int64(goPreviewRefusal(goPreviewFacts{argsPresent: sketchtest.Bool(tb, a, 0), argsValid: sketchtest.Bool(tb, a, 1),
				toolPinned: sketchtest.Bool(tb, a, 2), markerPresent: sketchtest.Bool(tb, a, 3), markerRegular: sketchtest.Bool(tb, a, 4),
				markerBytes: int(sketchtest.Int(tb, a, 5)), otherMarkers: sketchtest.Bool(tb, a, 6), toolSame: sketchtest.Bool(tb, a, 7),
				parses: sketchtest.Bool(tb, a, 8), outBytes: int(sketchtest.Int(tb, a, 9))}))
		},
	}, 25)
	codes := map[int64]bool{}
	for _, r := range laws["goPreviewRefusal"] {
		codes[r.Want.(int64)] = true
	}
	if len(codes) != len(previewClass) {
		t.Errorf("goPreviewRefusal rows cover codes %v; every one of the %d classes needs a row", codes, len(previewClass))
	}
	if previewReadCap != 65536 {
		t.Errorf("previewReadCap %d is not previewSizeOk's 65536", previewReadCap)
	}
	src, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	_, after, _ := strings.Cut(string(src), "export func goPreviewRefusal(")
	ensures, _, _ := strings.Cut(after, "\ntests [")
	_, ensures, _ = strings.Cut(ensures, "ensures {")
	var code []string
	for _, l := range strings.Split(ensures, "\n") {
		if !strings.HasPrefix(strings.TrimSpace(l), "--") {
			code = append(code, l)
		}
	}
	ensures = strings.Join(code, "\n")
	for _, fact := range []string{"argsPresent", "argsValid", "toolPinned", "markerPresent", "markerRegular", "markerBytes",
		"otherMarkers", "toolSame", "parses", "outBytes", "result == 0", "result == 1", "result == 2", "result == 3"} {
		if !strings.Contains(ensures, fact) {
			t.Errorf("goPreviewRefusal's ensures does not name %q: a vacuous contract would still verify", fact)
		}
	}
	t.Logf("%d sketch rows replayed", n)
}

// previewFix is goFixture plus what preview pins: GOROOT/VERSION, a counting fake go,
// and a HOME holding the default profiles dir.
type previewFix struct {
	repo, mod, goroot, version, counter, home string
}

func newPreviewFix(t *testing.T) previewFix {
	t.Helper()
	repo, mod := goFixture(t, true)
	goroot := filepath.Join(mod, "golang.org", "toolchain@v0.0.1-go1.26.6.fixture")
	counter := filepath.Join(t.TempDir(), "go-invocations")
	writeExe(t, filepath.Join(goroot, "bin", "go"), "echo x >> '"+counter+"'\nif [ \"$1\" = env ]; then printf '%s\\n%s\\n%s\\n' '"+
		goroot+"' '"+mod+"' go1.26.6; exit 0; fi\necho go version go1.26.6\n")
	writeExe(t, filepath.Join(goroot, "bin", "gofmt"), "echo x >> '"+counter+"'\n")
	writeFile(t, filepath.Join(goroot, "VERSION"), "go1.26.6\ntime 2026-12-01T00:00:00Z\n")
	home := t.TempDir()
	if err := os.MkdirAll(filepath.Join(home, ".ailang-world-exec", "profiles"), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("HOME", home)
	return previewFix{repo: repo, mod: mod, goroot: goroot, version: "go1.26.6", counter: counter, home: home}
}

func (f previewFix) args(project string) []string {
	return []string{"--repo", f.repo, "--project", project, "--go-root", f.goroot, "--go-mod-cache", f.mod, "--go-version", f.version}
}

func (f previewFix) invocations(t *testing.T) int {
	t.Helper()
	raw, err := os.ReadFile(f.counter)
	if os.IsNotExist(err) {
		return 0
	}
	if err != nil {
		t.Fatal(err)
	}
	return strings.Count(string(raw), "x\n")
}

// inventory is every entry under the roots: path, mode, size, and a hash or link target.
func inventory(t *testing.T, roots ...string) []string {
	t.Helper()
	var out []string
	for _, root := range roots {
		_ = filepath.WalkDir(root, func(p string, d fs.DirEntry, err error) error {
			info, lerr := os.Lstat(p)
			if err != nil || lerr != nil {
				t.Fatalf("inventory %s: %v %v", p, err, lerr)
			}
			line := fmt.Sprintf("%s %v %d", p, info.Mode(), info.Size())
			if info.Mode().IsRegular() {
				raw, _ := os.ReadFile(p)
				line += fmt.Sprintf(" %x", sha256.Sum256(raw))
			} else if info.Mode()&os.ModeSymlink != 0 {
				dest, _ := os.Readlink(p)
				line += " -> " + dest
			}
			out = append(out, line)
			return nil
		})
	}
	return out
}

func runPreviewCLI(args ...string) (int, string, string) {
	var out, errw bytes.Buffer
	code := run(append([]string{"profile", "preview"}, args...), &out, &errw)
	return code, out.String(), errw.String()
}

func symlink(t *testing.T, target, link string) {
	t.Helper()
	if err := os.Symlink(target, link); err != nil {
		t.Fatal(err)
	}
}

func remove(t *testing.T, p string) {
	t.Helper()
	if err := os.Remove(p); err != nil {
		t.Fatal(err)
	}
}

func moveAside(t *testing.T, p string) {
	t.Helper()
	if err := os.Rename(p, p+".aside"); err != nil {
		t.Fatal(err)
	}
}

// TestProfilePreview is O01's core: the generator's bytes, direct and through the command,
// are real init's bytes, with no toolchain program run and no file touched.
func TestProfilePreview(t *testing.T) {
	f := newPreviewFix(t)
	initDir := t.TempDir()
	if code, _, errs := runProfileInitCLI("--repo", f.repo, "--project", "go-fixture", "--profiles-dir", initDir); code != exitOK {
		t.Fatalf("init exit %d: %s", code, errs)
	}
	want, err := os.ReadFile(filepath.Join(initDir, "go-fixture.proposed.json"))
	if err != nil {
		t.Fatal(err)
	}
	var preview initProposal
	if err := json.Unmarshal(want, &preview); err != nil || preview.Commands["go-test"].LongTimeoutMS != 1200000 ||
		preview.Commands["go-vet"].LongTimeoutMS != 600000 || preview.Commands["gofmt-l"].LongTimeoutMS != 0 ||
		strings.Count(string(want), `"long_timeout_ms"`) != 2 {
		t.Fatalf("init long limits: %v, %s", err, want)
	}
	if n := f.invocations(t); n != 1 {
		t.Fatalf("control: init ran the fake go %d times, want 1 (the counter is the non-execution instrument)", n)
	}
	if err := os.Remove(f.counter); err != nil {
		t.Fatal(err)
	}
	out, err := previewGoProposal(newPreviewCheck(), f.repo, "go-fixture", pinnedGo{f.goroot, f.mod, f.version})
	if err != nil || !bytes.Equal(out, want) || !bytes.HasSuffix(out, []byte("}\n")) {
		t.Fatalf("preview bytes differ from profile init's file (%v)\npreview:\n%q\ninit:\n%q", err, out, want)
	}
	p, _, err := assembleProposal("go-fixture", ".", []initDetected{{kind: initKindGo, dir: ".", markers: []string{"go.mod"},
		commands: []string{"go-test", "go-vet", "gofmt-l"}}}, nil, func(initDetected) (initResolved, error) {
		return goResolved(f.goroot, f.mod, f.version, "test"), nil
	})
	if err != nil {
		t.Fatal(err)
	}
	if built, _, err := proposalBytes(p); err != nil || !bytes.Equal(built, want) {
		t.Fatalf("the shared builder gives %q (%v), init wrote %q", built, err, want)
	}
	if n := f.invocations(t); n != 0 {
		t.Fatalf("preview ran a toolchain program %d times", n)
	}
	// The command: exit 0, init's bytes on stdout, no program run, nothing under repo, cache or HOME changed.
	roots := []string{f.repo, f.mod, f.home}
	before := inventory(t, roots...)
	if code, cliOut, errs := runPreviewCLI(f.args("go-fixture")...); code != exitOK || errs != "" || cliOut != string(want) {
		t.Fatalf("preview exit %d, stderr %q, stdout %q; want init's %q", code, errs, cliOut, want)
	}
	// A second project name: the bytes carry the project (init's file for it is the oracle).
	otherDir := t.TempDir()
	if code, _, errs := runProfileInitCLI("--repo", f.repo, "--project", "other-fixture", "--profiles-dir", otherDir); code != exitOK {
		t.Fatalf("init other-fixture exit %d: %s", code, errs)
	}
	otherWant, _ := os.ReadFile(filepath.Join(otherDir, "other-fixture.proposed.json"))
	if err := os.Remove(f.counter); err != nil {
		t.Fatal(err)
	}
	if _, cliOut, _ := runPreviewCLI(f.args("other-fixture")...); cliOut != string(otherWant) || cliOut == string(want) {
		t.Fatalf("preview for other-fixture printed %q, want init's %q", cliOut, otherWant)
	}
	if n := f.invocations(t); n != 0 {
		t.Fatalf("the preview command ran a toolchain program %d times", n)
	}
	if after := inventory(t, roots...); !reflect.DeepEqual(before, after) {
		t.Fatalf("preview changed the fixtures:\nbefore %v\nafter  %v", before, after)
	}
	var help, helpErr bytes.Buffer
	synopsis := "ailang-worldd profile preview --repo <abs> --project <name> --go-root <abs> --go-mod-cache <abs> --go-version <goX.Y.Z>"
	if code := run([]string{"profile", "preview", "--help"}, &help, &helpErr); code != exitOK || !strings.Contains(help.String(), synopsis) {
		t.Fatalf("profile preview --help: exit %d, stdout %q, stderr %q", code, help.String(), helpErr.String())
	}
	if !strings.Contains(profileHelp, synopsis) {
		t.Fatalf("profileHelp lacks the preview synopsis %q", synopsis)
	}
	// init cleans go env's paths before they reach the shared builder: a go that prints
	// unclean GOROOT and GOMODCACHE still gives the bytes preview prints for the clean facts.
	writeExe(t, filepath.Join(f.goroot, "bin", "go"), "if [ \"$1\" = env ]; then printf '%s\\n%s\\n%s\\n' '"+f.goroot+"/' '"+
		f.mod+"/./' go1.26.6; exit 0; fi\n")
	uncleanDir := t.TempDir()
	if code, _, errs := runProfileInitCLI("--repo", f.repo, "--project", "go-fixture", "--profiles-dir", uncleanDir); code != exitOK {
		t.Fatalf("init over unclean go env: exit %d: %s", code, errs)
	}
	if got, _ := os.ReadFile(filepath.Join(uncleanDir, "go-fixture.proposed.json")); !bytes.Equal(got, want) {
		t.Fatalf("init over unclean go env wrote %q, want %q", got, want)
	}
	// The parser refuses a path entry holding ':' (exec_profile.go:263): unrepresentable.
	bad := filepath.Join(f.mod, "go:root")
	for _, exe := range []string{"go", "gofmt"} {
		writeExe(t, filepath.Join(bad, "bin", exe), "exit 0\n")
	}
	writeFile(t, filepath.Join(bad, "VERSION"), "go1.26.6\n")
	_, err = previewGoProposal(newPreviewCheck(), f.repo, "go-fixture", pinnedGo{bad, f.mod, f.version})
	var ref *previewRefusal
	if !errors.As(err, &ref) || ref.code != previewUnrepresentable || !strings.HasPrefix(err.Error(), "unrepresentable: ") {
		t.Fatalf("a go-root the parser refuses gave %v, want an unrepresentable refusal", err)
	}

	if !strings.Contains(profileHelp, "profile <init|preview|list|activate>") {
		t.Fatal("profileHelp lacks the usage line naming every profile subcommand")
	}
	std := func(f previewFix) []string { return f.args("go-fixture") }
	gomodOf := func(n int) string { // a go.mod of exactly n bytes: the fixture text padded with newlines
		base := "module example.com/fixture\n\ngo 1.26\n"
		return base + strings.Repeat("\n", n-len(base))
	}
	in := func(f previewFix, parts ...string) string {
		return filepath.Join(append([]string{f.repo}, parts...)...)
	}
	rows := []struct {
		name, class string
		args        func(previewFix) []string
		setup       func(*testing.T, previewFix)
	}{
		{"no --repo", "missing-argument", func(f previewFix) []string { return dropFlag(f.args("go-fixture"), "--repo") }, nil},
		{"no --project", "missing-argument", func(f previewFix) []string { return dropFlag(f.args("go-fixture"), "--project") }, nil},
		{"no --go-root", "missing-argument", func(f previewFix) []string { return dropFlag(f.args("go-fixture"), "--go-root") }, nil},
		{"no --go-mod-cache", "missing-argument", func(f previewFix) []string { return dropFlag(f.args("go-fixture"), "--go-mod-cache") }, nil},
		{"no --go-version", "missing-argument", func(f previewFix) []string { return dropFlag(f.args("go-fixture"), "--go-version") }, nil},
		{"relative --repo", "invalid-argument", func(f previewFix) []string { return replaceFlag(f.args("go-fixture"), "--repo", "repo") }, nil},
		{"unclean --go-root", "invalid-argument", func(f previewFix) []string { return replaceFlag(f.args("go-fixture"), "--go-root", f.goroot+"/") }, nil},
		{"relative --go-mod-cache", "invalid-argument", func(f previewFix) []string { return replaceFlag(f.args("go-fixture"), "--go-mod-cache", "gomod") }, nil},
		{"project grammar", "invalid-argument", func(f previewFix) []string { return f.args("Go_Fixture") }, nil},
		{"language-only version", "invalid-argument", func(f previewFix) []string { return replaceFlag(f.args("go-fixture"), "--go-version", "go1.26") }, nil},
		{"unprefixed version", "invalid-argument", func(f previewFix) []string { return replaceFlag(f.args("go-fixture"), "--go-version", "1.26.6") }, nil},
		{"positional", "invalid-argument", func(f previewFix) []string { return append(f.args("go-fixture"), "extra") }, nil},
		{"profiles dir flag", "invalid-argument", func(f previewFix) []string { return append(f.args("go-fixture"), "--profiles-dir", f.home) }, nil},
		{"repo is a link", "invalid-argument", func(f previewFix) []string {
			return replaceFlag(f.args("go-fixture"), "--repo", filepath.Join(filepath.Dir(f.repo), "repo-link"))
		}, func(t *testing.T, f previewFix) { symlink(t, f.repo, filepath.Join(filepath.Dir(f.repo), "repo-link")) }},
		{"precedence: missing before invalid", "missing-argument", func(f previewFix) []string {
			return append(replaceFlag(dropFlag(f.args("go-fixture"), "--go-version"), "--repo", "repo"), "extra")
		}, nil},
		{"nonexistent --repo", "invalid-argument", func(f previewFix) []string {
			return replaceFlag(f.args("go-fixture"), "--repo", filepath.Join(f.home, "absent-repo"))
		}, nil},
		{"no gofmt", "toolchain-unpinned", std, func(t *testing.T, f previewFix) { remove(t, filepath.Join(f.goroot, "bin", "gofmt")) }},
		{"go is a link", "toolchain-unpinned", std, func(t *testing.T, f previewFix) {
			moveAside(t, filepath.Join(f.goroot, "bin", "go"))
			symlink(t, filepath.Join(f.goroot, "bin", "go.aside"), filepath.Join(f.goroot, "bin", "go"))
		}},
		{"go is not executable", "toolchain-unpinned", std, func(t *testing.T, f previewFix) {
			if err := os.Chmod(filepath.Join(f.goroot, "bin", "go"), 0o644); err != nil {
				t.Fatal(err)
			}
		}},
		{"no VERSION", "toolchain-unpinned", std, func(t *testing.T, f previewFix) { remove(t, filepath.Join(f.goroot, "VERSION")) }},
		{"no module cache", "toolchain-unpinned", func(f previewFix) []string {
			return replaceFlag(f.args("go-fixture"), "--go-mod-cache", filepath.Join(f.home, "absent"))
		}, nil},
		{"module cache is a regular file", "toolchain-unpinned", func(f previewFix) []string {
			return replaceFlag(f.args("go-fixture"), "--go-mod-cache", filepath.Join(f.home, "cache-file"))
		}, func(t *testing.T, f previewFix) { writeFile(t, filepath.Join(f.home, "cache-file"), "x\n") }},
		{"no go.mod", "marker-missing", std, func(t *testing.T, f previewFix) { moveAside(t, in(f, "go.mod")) }},
		{"go.mod is a link", "marker-linked", std, func(t *testing.T, f previewFix) {
			moveAside(t, in(f, "go.mod"))
			symlink(t, in(f, "go.mod.aside"), in(f, "go.mod"))
		}},
		{"go.mod is a directory", "marker-linked", std, func(t *testing.T, f previewFix) {
			moveAside(t, in(f, "go.mod"))
			if err := os.Mkdir(in(f, "go.mod"), 0o755); err != nil {
				t.Fatal(err)
			}
		}},
		{"go.mod is a fifo", "marker-linked", std, func(t *testing.T, f previewFix) {
			moveAside(t, in(f, "go.mod"))
			if err := syscall.Mkfifo(in(f, "go.mod"), 0o644); err != nil {
				t.Fatal(err)
			}
		}},
		{"go.mod over the cap", "marker-oversize", std, func(t *testing.T, f previewFix) {
			writeFile(t, in(f, "go.mod"), "module example.com/fixture\n\ngo 1.26\n"+strings.Repeat("\n", 65536))
		}},
		{"go.mod one byte over the cap", "marker-oversize", std, func(t *testing.T, f previewFix) { writeFile(t, in(f, "go.mod"), gomodOf(65537)) }},
		{"pyproject.toml too", "marker-unsupported", std, func(t *testing.T, f previewFix) { writeFile(t, in(f, "pyproject.toml"), "{}\n") }},
		{"uv.lock too", "marker-unsupported", std, func(t *testing.T, f previewFix) { writeFile(t, in(f, "uv.lock"), "{}\n") }},
		{"package.json too", "marker-unsupported", std, func(t *testing.T, f previewFix) { writeFile(t, in(f, "package.json"), "{}\n") }},
		{"ailang.toml too", "marker-unsupported", std, func(t *testing.T, f previewFix) { writeFile(t, in(f, "ailang.toml"), "{}\n") }},
		{"VERSION differs", "toolchain-changed", std, func(t *testing.T, f previewFix) { writeFile(t, filepath.Join(f.goroot, "VERSION"), "go1.26.5\n") }},
		{"go.mod toolchain line", "toolchain-changed", std, func(t *testing.T, f previewFix) {
			writeFile(t, in(f, "go.mod"), "module example.com/fixture\n\ngo 1.26\n\ntoolchain go1.27.0\n")
		}},
		{"go.mod newer go line", "toolchain-changed", std, func(t *testing.T, f previewFix) {
			writeFile(t, in(f, "go.mod"), "module example.com/fixture\n\ngo 1.27\n")
		}},
		{"go line with a comment", "toolchain-changed", std, func(t *testing.T, f previewFix) {
			writeFile(t, in(f, "go.mod"), "module example.com/fixture\n\ngo 1.27 // newer\n")
		}},
		{"go line not a version", "toolchain-changed", std, func(t *testing.T, f previewFix) {
			writeFile(t, in(f, "go.mod"), "module example.com/fixture\n\ngo banana\n")
		}},
		{"other marker before go line (J24b)", "marker-unsupported", std, func(t *testing.T, f previewFix) {
			writeFile(t, in(f, "go.mod"), "module example.com/fixture\n\ngo 1.27\n")
			writeFile(t, in(f, "uv.lock"), "x\n")
		}},
		{"--repo a regular file, no gofmt (J4)", "invalid-argument", func(f previewFix) []string {
			return replaceFlag(f.args("go-fixture"), "--repo", filepath.Join(f.home, "repo-file"))
		}, func(t *testing.T, f previewFix) {
			writeFile(t, filepath.Join(f.home, "repo-file"), "x\n")
			remove(t, filepath.Join(f.goroot, "bin", "gofmt"))
		}},
		{"VERSION is a link (J1)", "toolchain-unpinned", std, func(t *testing.T, f previewFix) {
			moveAside(t, filepath.Join(f.goroot, "VERSION"))
			symlink(t, filepath.Join(f.goroot, "VERSION.aside"), filepath.Join(f.goroot, "VERSION"))
		}},
		{"go-root the parser refuses", "unrepresentable", func(f previewFix) []string {
			return replaceFlag(f.args("go-fixture"), "--go-root", filepath.Join(f.mod, "go:root"))
		}, func(t *testing.T, f previewFix) {
			for _, exe := range []string{"go", "gofmt"} {
				writeExe(t, filepath.Join(f.mod, "go:root", "bin", exe), "echo x >> '"+f.counter+"'\n")
			}
			writeFile(t, filepath.Join(f.mod, "go:root", "VERSION"), "go1.26.6\n")
		}},
		{"output over the cap", "unrepresentable", std, func(t *testing.T, f previewFix) {
			old := previewReadCap
			previewReadCap = 600
			t.Cleanup(func() { previewReadCap = old })
		}},
		{"precedence: unpinned before marker (P2)", "toolchain-unpinned", std, func(t *testing.T, f previewFix) {
			remove(t, filepath.Join(f.goroot, "bin", "gofmt"))
			moveAside(t, in(f, "go.mod"))
		}},
		{"precedence: VERSION before go.mod (P3)", "toolchain-unpinned", std, func(t *testing.T, f previewFix) {
			remove(t, filepath.Join(f.goroot, "VERSION"))
			moveAside(t, in(f, "go.mod"))
		}},
		{"precedence: marker before changed (P4)", "marker-unsupported", std, func(t *testing.T, f previewFix) {
			writeFile(t, in(f, "uv.lock"), "x\n")
			writeFile(t, filepath.Join(f.goroot, "VERSION"), "go1.26.5\n")
		}},
		{"precedence: missing go.mod before other marker (P5)", "marker-missing", std, func(t *testing.T, f previewFix) {
			moveAside(t, in(f, "go.mod"))
			writeFile(t, in(f, "uv.lock"), "x\n")
		}},
		{"precedence: oversize go.mod before other marker (P6)", "marker-oversize", std, func(t *testing.T, f previewFix) {
			writeFile(t, in(f, "go.mod"), gomodOf(65537))
			writeFile(t, in(f, "uv.lock"), "x\n")
		}},
	}
	for _, r := range rows {
		t.Run(r.name, func(t *testing.T) {
			f := newPreviewFix(t)
			if r.setup != nil {
				r.setup(t, f)
			}
			before := inventory(t, f.repo, f.mod, f.home)
			code, out, errs := runPreviewCLI(r.args(f)...)
			if code != exitUsage || out != "" || !strings.HasPrefix(errs, "ailang-worldd profile preview: refused ("+r.class+": ") {
				t.Fatalf("exit %d, stdout %q, stderr %q; want exit %d and refusal class %s", code, out, errs, exitUsage, r.class)
			}
			if n := f.invocations(t); n != 0 {
				t.Fatalf("a refusal ran a toolchain program %d times", n)
			}
			if after := inventory(t, f.repo, f.mod, f.home); !reflect.DeepEqual(before, after) {
				t.Fatalf("a refusal changed the fixtures:\nbefore %v\nafter  %v", before, after)
			}
		})
	}
	t.Run("oversize message names no error", func(t *testing.T) {
		f := newPreviewFix(t)
		writeFile(t, in(f, "go.mod"), gomodOf(65537))
		if _, _, errs := runPreviewCLI(f.args("go-fixture")...); !strings.HasSuffix(errs, "go.mod: over 65536 bytes)\n") || strings.Contains(errs, "nil") {
			t.Fatalf("oversize refusal says %q, want it to end in %q", errs, "go.mod: over 65536 bytes)")
		}
	})
	// Boundaries that must succeed (exit 0, the pristine bytes): the cap is inclusive, and a go line equal to the pin, or a VERSION line with a CR or space, is not a change.
	ok := []struct {
		name  string
		setup func(*testing.T, previewFix)
	}{
		{"go.mod of exactly the cap", func(t *testing.T, f previewFix) { writeFile(t, in(f, "go.mod"), gomodOf(65536)) }},
		{"go line equal to the pin", func(t *testing.T, f previewFix) {
			writeFile(t, in(f, "go.mod"), "module example.com/fixture\n\ngo 1.26.6\n")
		}},
		{"VERSION first line with CR and space", func(t *testing.T, f previewFix) {
			writeFile(t, filepath.Join(f.goroot, "VERSION"), "go1.26.6 \r\ntime x\n")
		}},
	}
	for _, r := range ok {
		t.Run(r.name, func(t *testing.T) {
			f := newPreviewFix(t)
			_, base, _ := runPreviewCLI(f.args("go-fixture")...)
			r.setup(t, f)
			if code, out, errs := runPreviewCLI(f.args("go-fixture")...); code != exitOK || errs != "" || out != base || base == "" {
				t.Fatalf("exit %d, stderr %q, stdout %q; want exit 0 and %q", code, errs, out, base)
			}
		})
	}
	t.Run("output cap is inclusive", func(t *testing.T) {
		f := newPreviewFix(t)
		_, doc, _ := runPreviewCLI(f.args("go-fixture")...)
		old := previewReadCap
		t.Cleanup(func() { previewReadCap = old })
		previewReadCap = len(doc)
		if code, out, _ := runPreviewCLI(f.args("go-fixture")...); code != exitOK || out != doc || doc == "" {
			t.Fatalf("a cap of exactly the document's %d bytes gave exit %d, stdout %q", len(doc), code, out)
		}
		previewReadCap = len(doc) - 1
		if code, out, errs := runPreviewCLI(f.args("go-fixture")...); code != exitUsage || out != "" || !strings.HasPrefix(errs, "ailang-worldd profile preview: refused (unrepresentable: ") {
			t.Fatalf("a cap one byte short gave exit %d, stdout %q, stderr %q", code, out, errs)
		}
	})
}

// TestProfilePreviewQuickstartLineRunsVerbatim runs QUICKSTART's preview line: the shell expands
// exactly that line's arguments against disposable fixtures, and the output is init's bytes.
func TestProfilePreviewQuickstartLineRunsVerbatim(t *testing.T) {
	raw, err := os.ReadFile("../../docs/QUICKSTART.md")
	if err != nil {
		t.Fatal(err)
	}
	var lines []string
	for _, l := range quickstartCommandLines(string(raw)) {
		if strings.HasPrefix(l, "/tmp/ailang-worldd profile preview ") {
			lines = append(lines, l)
		}
	}
	if len(lines) != 1 {
		t.Fatalf("QUICKSTART holds %d profile preview lines, want 1: %q", len(lines), lines)
	}
	f := newPreviewFix(t)
	project := filepath.Join(f.home, "dev", "my-project")
	if err := os.MkdirAll(filepath.Dir(project), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.Rename(f.repo, project); err != nil {
		t.Fatal(err)
	}
	sh := exec.Command("/bin/sh", "-c", `printf '%s\0' `+strings.TrimPrefix(lines[0], "/tmp/ailang-worldd "))
	sh.Env = []string{"HOME=" + f.home, "GOROOT_PIN=" + f.goroot, "GOMODCACHE_PIN=" + f.mod, "GOVERSION_PIN=" + f.version, "PATH=/usr/bin:/bin"}
	argv, err := sh.Output()
	if err != nil {
		t.Fatalf("the shell could not expand %q: %v", lines[0], err)
	}
	var out, errw bytes.Buffer
	if code := run(strings.Split(strings.TrimSuffix(string(argv), "\x00"), "\x00"), &out, &errw); code != exitOK {
		t.Fatalf("QUICKSTART's line %q exit %d: %s", lines[0], code, errw.String())
	}
	want, err := previewGoProposal(newPreviewCheck(), project, "my-project", pinnedGo{f.goroot, f.mod, f.version})
	if err != nil || out.String() != string(want) {
		t.Fatalf("QUICKSTART's line printed %q, want %q (%v)", out.String(), want, err)
	}
	if n := f.invocations(t); n != 0 {
		t.Fatalf("QUICKSTART's line ran a toolchain program %d times", n)
	}
}
