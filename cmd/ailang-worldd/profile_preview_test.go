package main

import (
	"bytes"
	"errors"
	"os"
	"path/filepath"
	"strings"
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

// TestProfilePreview is O01's core, through a direct call (the command arrives in S1c): the
// generator's bytes are real init's bytes, with no toolchain program run.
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
}
