package approval

import (
	"path/filepath"
	"testing"

	"github.com/sunholo-data/ailang-world/host/sketchtest"
)

// TestApprovalEvidenceLawDrift parses design_docs/sketches/approvalevidence.ail
// and replays every inline test row against its Go mirror in evidence_law.go.
func TestApprovalEvidenceLawDrift(t *testing.T) {
	laws := sketchtest.Load(t, filepath.Join("..", "..", "design_docs", "sketches", "approvalevidence.ail"), "sketches/approvalevidence")
	n := sketchtest.Replay(t, laws, map[string]sketchtest.Mirror{
		"evidenceKindOk": func(tb testing.TB, a []any) any {
			return EvidenceKindOk(sketchtest.Str(tb, a, 0))
		},
		"evidenceDigestShapeOk": func(tb testing.TB, a []any) any {
			return EvidenceDigestShapeOk(sketchtest.Str(tb, a, 0))
		},
		"evidenceItemRefusal": func(tb testing.TB, a []any) any {
			return EvidenceItemRefusal(
				sketchtest.Bool(tb, a, 0),
				sketchtest.Bool(tb, a, 1),
				sketchtest.Bool(tb, a, 2),
				sketchtest.Bool(tb, a, 3),
				sketchtest.Bool(tb, a, 4),
			)
		},
		"evidenceFreshness": func(tb testing.TB, a []any) any {
			return EvidenceFreshness(
				sketchtest.Bool(tb, a, 0),
				sketchtest.Bool(tb, a, 1),
				sketchtest.Bool(tb, a, 2),
				sketchtest.Bool(tb, a, 3),
			)
		},
		"evidenceApprovalGate": func(tb testing.TB, a []any) any {
			return EvidenceApprovalGate(
				sketchtest.Bool(tb, a, 0),
				sketchtest.Bool(tb, a, 1),
				sketchtest.Bool(tb, a, 2),
				sketchtest.Bool(tb, a, 3),
			)
		},
	}, 41)
	t.Logf("evaluated %d approvalevidence sketch rows", n)
}
