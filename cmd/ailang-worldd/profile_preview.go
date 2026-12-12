package main

// Row 269 Phase 2a S1a (design_docs/planned/w-ui-profile-propose-and-presets.md §2.1, §6):
// the Go mirror of design_docs/sketches/onboarding.ail's refusal law (goPreviewRefusal) and
// its size predicate (previewSizeOk), replayed by TestProfilePreviewLaws. This checkpoint
// ships only these laws; the `profile preview` command that applies them arrives in later
// checkpoints (S1b-S1d).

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
