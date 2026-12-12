package main

// Row 269 Phase 2a S1 (design_docs/planned/w-ui-profile-propose-and-presets.md §2.1, §6):
// the Go mirror of design_docs/sketches/onboarding.ail's refusal law (goPreviewRefusal) and
// its size predicate (previewSizeOk), replayed by TestProfilePreviewLaws, plus the generator
// core: previewGoProposal assembles the Go proposal through init's own assembleProposal and
// proposalBytes, so its bytes are init's. The `profile preview` command, argument checks,
// pinned-toolchain, marker and version checks and the output cap arrive in S1c-S1d.

import "fmt"

// previewReadCap bounds every read and the printed document (onboarding.ail previewSizeOk).
var previewReadCap = 64 << 10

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

// previewGoProposal is the static Go generator: the bytes come from init's own
// assembleProposal and proposalBytes. The checks that precede it arrive in S1c-S1d.
func previewGoProposal(c *previewCheck, repo, project string, g pinnedGo) ([]byte, error) {
	found := []initDetected{{kind: initKindGo, dir: ".", markers: []string{"go.mod"}, commands: []string{"go-test", "go-vet", "gofmt-l"}}}
	p, _, err := assembleProposal(project, ".", found, nil, func(initDetected) (initResolved, error) {
		return goResolved(g.goroot, g.modcache, g.version, "pinned facts gave"), nil
	})
	var data []byte
	if err == nil {
		data, _, err = proposalBytes(p)
	}
	if err != nil {
		return nil, c.refuse(func(f *goPreviewFacts) { f.parses = false }, "%v", err)
	}
	return data, nil
}
