package main

// Row 269 Phase 2a S1 (design_docs/planned/w-ui-profile-propose-and-presets.md §2.1, §6):
// the Go mirror of design_docs/sketches/onboarding.ail's refusal law (goPreviewRefusal) and
// its size predicate (previewSizeOk), replayed by TestProfilePreviewLaws, plus the generator
// core: previewGoProposal assembles the Go proposal through init's own assembleProposal and
// proposalBytes, so its bytes are init's. `ailang-worldd profile preview` and its argument
// checks (project grammar, clean absolute paths, a full release version, a directory repo)
// come first, then the pinned toolchain, the root go.mod (read without following a link,
// under previewReadCap), the other-marker refusal, the version comparisons and the output cap.

import (
	"errors"
	"flag"
	"fmt"
	"go/version"
	"io"
	"os"
	"path/filepath"
	"strings"
	"syscall"

	"github.com/sunholo-data/ailang-world/host/broker"
)

// previewReadCap bounds every read and the printed document (onboarding.ail previewSizeOk).
var previewReadCap = 64 << 10

// previewOverCap is the size fact for a read or document that ran past previewReadCap.
const previewOverCap = 65537

// Refusal codes, in goPreviewRefusal's precedence order.
const (
	previewOK = iota
	previewMissingArg
	previewInvalidArg
	previewToolUnpinned
	previewMarkerMissing
	previewMarkerLinked
	previewMarkerOversize
	previewMarkerUnsupported
	previewToolChanged
	previewUnrepresentable
)

var previewClass = [...]string{"", "missing-argument", "invalid-argument", "toolchain-unpinned", "marker-missing",
	"marker-linked", "marker-oversize", "marker-unsupported", "toolchain-changed", "unrepresentable"}

// goPreviewFacts are goPreviewRefusal's decoded inputs.
type goPreviewFacts struct {
	argsPresent, argsValid, toolPinned, markerPresent, markerRegular bool
	markerBytes                                                      int
	otherMarkers, toolSame, parses                                   bool
	outBytes                                                         int
}

func previewSizeOk(n int) bool { return n >= 0 && n <= 65536 }

// goPreviewRefusal mirrors onboarding.ail's goPreviewRefusal.
func goPreviewRefusal(f goPreviewFacts) int {
	switch {
	case !f.argsPresent:
		return previewMissingArg
	case !f.argsValid:
		return previewInvalidArg
	case !f.toolPinned:
		return previewToolUnpinned
	case !f.markerPresent:
		return previewMarkerMissing
	case !f.markerRegular:
		return previewMarkerLinked
	case !previewSizeOk(f.markerBytes):
		return previewMarkerOversize
	case f.otherMarkers:
		return previewMarkerUnsupported
	case !f.toolSame:
		return previewToolChanged
	case !f.parses || !previewSizeOk(f.outBytes):
		return previewUnrepresentable
	}
	return previewOK
}

// pinnedGo is the operator's Go facts: what go env would print in the repo root.
type pinnedGo struct{ goroot, modcache, version string }

// previewRefusal is a refused preview: the class goPreviewRefusal chose and why.
type previewRefusal struct {
	code int
	why  string
}

func (r *previewRefusal) Error() string { return previewClass[r.code] + ": " + r.why }

// previewCheck starts with every fact holding; the first failed check clears its fact, and
// goPreviewRefusal alone turns the facts into the refusal class.
type previewCheck struct{ f goPreviewFacts }

func newPreviewCheck() *previewCheck {
	return &previewCheck{goPreviewFacts{argsPresent: true, argsValid: true, toolPinned: true, markerPresent: true,
		markerRegular: true, toolSame: true, parses: true}}
}

func (c *previewCheck) refuse(clear func(*goPreviewFacts), format string, a ...any) error {
	clear(&c.f)
	return &previewRefusal{goPreviewRefusal(c.f), fmt.Sprintf(format, a...)}
}

func runProfilePreview(args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("ailang-worldd profile preview", flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	repo := fs.String("repo", "", "")
	project := fs.String("project", "", "")
	goroot := fs.String("go-root", "", "")
	modcache := fs.String("go-mod-cache", "", "")
	goVersion := fs.String("go-version", "", "")
	fail := func(err error) int {
		fmt.Fprintf(stderr, "ailang-worldd profile preview: refused (%v)\n", err)
		return exitUsage
	}
	c := newPreviewCheck()
	if err := fs.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			fmt.Fprint(stdout, profileHelp)
			return exitOK
		}
		return fail(c.refuse(func(f *goPreviewFacts) { f.argsValid = false }, "%v", err))
	}
	for _, a := range []struct{ name, v string }{{"--repo", *repo}, {"--project", *project}, {"--go-root", *goroot},
		{"--go-mod-cache", *modcache}, {"--go-version", *goVersion}} {
		if a.v == "" {
			return fail(c.refuse(func(f *goPreviewFacts) { f.argsPresent = false }, "%s is required", a.name))
		}
	}
	if fs.NArg() > 0 {
		return fail(c.refuse(func(f *goPreviewFacts) { f.argsValid = false }, "unexpected argument %q", fs.Arg(0)))
	}
	data, err := previewGoProposal(c, *repo, *project, pinnedGo{*goroot, *modcache, *goVersion})
	if err != nil {
		return fail(err)
	}
	_, _ = stdout.Write(data)
	return exitOK
}

// previewGoProposal is the static Go generator: argument shape first, then the bytes from
// init's own assembleProposal and proposalBytes. Checks run in goPreviewRefusal's order.
func previewGoProposal(c *previewCheck, repo, project string, g pinnedGo) ([]byte, error) {
	invalid := func(f *goPreviewFacts) { f.argsValid = false }
	unpinned := func(f *goPreviewFacts) { f.toolPinned = false }
	if !broker.ExecProjectOk(project) {
		return nil, c.refuse(invalid, "--project %q is outside %s", project, broker.ExecProjectGrammar)
	}
	for _, p := range []struct{ name, v string }{{"--repo", repo}, {"--go-root", g.goroot}, {"--go-mod-cache", g.modcache}} {
		if !filepath.IsAbs(p.v) || filepath.Clean(p.v) != p.v {
			return nil, c.refuse(invalid, "%s %q is not a clean absolute path", p.name, p.v)
		}
	}
	if !version.IsValid(g.version) || version.Lang(g.version) == g.version {
		return nil, c.refuse(invalid, "--go-version %q is not a release such as go1.26.6", g.version)
	}
	if info, err := os.Lstat(repo); err != nil || !info.IsDir() {
		return nil, c.refuse(invalid, "--repo %s is not a directory (no link is followed)", repo)
	}
	for _, exe := range []string{"go", "gofmt"} {
		if info, err := os.Lstat(filepath.Join(g.goroot, "bin", exe)); err != nil || !info.Mode().IsRegular() || info.Mode().Perm()&0o111 == 0 {
			return nil, c.refuse(unpinned, "%s is not a regular executable", filepath.Join(g.goroot, "bin", exe))
		}
	}
	if info, err := os.Lstat(g.modcache); err != nil || !info.IsDir() {
		return nil, c.refuse(unpinned, "--go-mod-cache %s is not a directory", g.modcache)
	}
	rootVersion, err := previewRead(newPreviewCheck(), filepath.Join(g.goroot, "VERSION"))
	if err != nil {
		return nil, c.refuse(unpinned, "GOROOT VERSION: %v", err)
	}
	gomod, err := previewRead(c, filepath.Join(repo, "go.mod"))
	if err != nil {
		return nil, err
	}
	for _, m := range []string{"pyproject.toml", "uv.lock", "package.json", "ailang.toml"} {
		if _, err := os.Lstat(filepath.Join(repo, m)); err == nil {
			return nil, c.refuse(func(f *goPreviewFacts) { f.otherMarkers = true }, "%s holds %s: preview proposes only a go.mod root", repo, m)
		}
	}
	return buildGoPreviewBytes(c, project, g, rootVersion, gomod)
}

func buildGoPreviewBytes(c *previewCheck, project string, g pinnedGo, rootVersion, gomod []byte) ([]byte, error) {
	data, _, err := buildGoPreviewProfile(c, project, g, rootVersion, gomod)
	return data, err
}

func buildGoPreviewProfile(c *previewCheck, project string, g pinnedGo, rootVersion, gomod []byte) ([]byte, *broker.ExecProfile, error) {
	changed := func(f *goPreviewFacts) { f.toolSame = false }
	if first, _, _ := strings.Cut(string(rootVersion), "\n"); strings.TrimSpace(first) != g.version {
		return nil, nil, c.refuse(changed, "GOROOT VERSION is %q, not --go-version %s", first, g.version)
	}
	for _, line := range strings.Split(string(gomod), "\n") {
		line, _, _ := strings.Cut(line, "//")
		f := strings.Fields(line)
		if len(f) != 2 {
			continue
		}
		if f[0] == "toolchain" && (!version.IsValid(f[1]) || f[1] != g.version) ||
			f[0] == "go" && (!version.IsValid("go"+f[1]) || version.Compare("go"+f[1], g.version) > 0) {
			return nil, nil, c.refuse(changed, "go.mod says %q; go would not run %s there", strings.TrimSpace(line), g.version)
		}
	}
	p, _, err := assembleProposal(project, ".", goRootDetected(), nil, func(initDetected) (initResolved, error) {
		return goResolved(g.goroot, g.modcache, g.version, "pinned facts gave"), nil
	})
	var data []byte
	var parsed *broker.ExecProfile
	if err == nil {
		data, parsed, err = proposalBytes(p)
	}
	if err != nil {
		return nil, nil, c.refuse(func(f *goPreviewFacts) { f.parses = false }, "%v", err)
	}
	if len(data) > previewReadCap {
		return nil, nil, c.refuse(func(f *goPreviewFacts) { f.outBytes = previewOverCap }, "the proposal is %d bytes, over %d", len(data), previewReadCap)
	}
	return data, parsed, nil
}

// previewRead reads a regular file without following a link (O_NOFOLLOW on the last
// component; O_NONBLOCK so a FIFO cannot hang it) and refuses more than previewReadCap bytes.
func previewRead(c *previewCheck, path string) ([]byte, error) {
	f, err := os.OpenFile(path, os.O_RDONLY|syscall.O_NOFOLLOW|syscall.O_NONBLOCK, 0)
	switch {
	case errors.Is(err, os.ErrNotExist):
		return nil, c.refuse(func(f *goPreviewFacts) { f.markerPresent = false }, "%s does not exist", path)
	case err != nil:
		return nil, c.refuse(func(f *goPreviewFacts) { f.markerRegular = false }, "open %s: %v (no link is followed)", path, err)
	}
	defer f.Close()
	if info, err := f.Stat(); err != nil || !info.Mode().IsRegular() {
		return nil, c.refuse(func(f *goPreviewFacts) { f.markerRegular = false }, "%s is not a regular file", path)
	}
	data, err := io.ReadAll(io.LimitReader(f, int64(previewReadCap)+1))
	if err != nil || len(data) > previewReadCap {
		why := fmt.Sprintf("%s: over %d bytes", path, previewReadCap)
		if err != nil {
			why += fmt.Sprintf(" (%v)", err)
		}
		return nil, c.refuse(func(f *goPreviewFacts) { f.markerBytes = previewOverCap }, "%s", why)
	}
	return data, nil
}
