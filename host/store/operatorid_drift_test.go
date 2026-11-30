package store

import (
	"path/filepath"
	"testing"

	"github.com/sunholo-data/ailang-world/host/sketchtest"
)

// Row 275 follow-up A (coding-standards S3, D-WORLD-127): the operator retry-key grammar is bound
// to design_docs/sketches/approvallaw.ail's operationIdOk by replaying its rows through
// ValidOperatorOperationID.
func TestOperatorOperationIDLaw(t *testing.T) {
	all := sketchtest.Load(t, filepath.Join("..", "..", "design_docs", "sketches", "approvallaw.ail"), "sketches/approvallaw")
	n := sketchtest.Replay(t, sketchtest.Pick(t, all, "operationIdOk"), map[string]sketchtest.Mirror{
		"operationIdOk": func(tb testing.TB, a []any) any {
			return ValidOperatorOperationID(sketchtest.Str(tb, a, 0))
		},
	}, 7)
	t.Logf("evaluated %d operation id rows", n)
}
