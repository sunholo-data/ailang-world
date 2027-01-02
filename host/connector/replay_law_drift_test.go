package connector

import (
	"path/filepath"
	"testing"

	"github.com/sunholo-data/ailang-world/host/sketchtest"
)

// TestConnectorReplayLawDrift parses design_docs/sketches/connectorreplay.ail
// and replays every inline test row against its Go mirror in replay_law.go.
func TestConnectorReplayLawDrift(t *testing.T) {
	laws := sketchtest.Load(t, filepath.Join("..", "..", "design_docs", "sketches", "connectorreplay.ail"), "sketches/connectorreplay")
	n := sketchtest.Replay(t, laws, map[string]sketchtest.Mirror{
		"connectorEffectAllowed": func(tb testing.TB, a []any) any {
			return ConnectorEffectAllowed(sketchtest.Str(tb, a, 0))
		},
		"connectorModeAllowed": func(tb testing.TB, a []any) any {
			return ConnectorModeAllowed(sketchtest.Str(tb, a, 0))
		},
		"connectorTruthLabelOk": func(tb testing.TB, a []any) any {
			return ConnectorTruthLabelOk(sketchtest.Str(tb, a, 0))
		},
		"connectorReplayModeOk": func(tb testing.TB, a []any) any {
			return ConnectorReplayModeOk(sketchtest.Str(tb, a, 0))
		},
		"connectorReplayRecordEligible": func(tb testing.TB, a []any) any {
			return ConnectorReplayRecordEligible(
				sketchtest.Bool(tb, a, 0),
				sketchtest.Bool(tb, a, 1),
				sketchtest.Bool(tb, a, 2),
				sketchtest.Bool(tb, a, 3),
				sketchtest.Bool(tb, a, 4),
				sketchtest.Bool(tb, a, 5),
				sketchtest.Bool(tb, a, 6),
				sketchtest.Bool(tb, a, 7),
				sketchtest.Bool(tb, a, 8),
			)
		},
		"connectorReplayLookupRefusal": func(tb testing.TB, a []any) any {
			return ConnectorReplayLookupRefusal(
				sketchtest.Bool(tb, a, 0),
				int(sketchtest.Int(tb, a, 1)),
				int(sketchtest.Int(tb, a, 2)),
			)
		},
		"connectorAuditSummaryRefusal": func(tb testing.TB, a []any) any {
			return ConnectorAuditSummaryRefusal(
				sketchtest.Bool(tb, a, 0),
				sketchtest.Bool(tb, a, 1),
				sketchtest.Bool(tb, a, 2),
				sketchtest.Bool(tb, a, 3),
				sketchtest.Bool(tb, a, 4),
				sketchtest.Bool(tb, a, 5),
				sketchtest.Bool(tb, a, 6),
				sketchtest.Bool(tb, a, 7),
				sketchtest.Bool(tb, a, 8),
			)
		},
		"connectorStatusBadge": func(tb testing.TB, a []any) any {
			return ConnectorStatusBadge(
				sketchtest.Bool(tb, a, 0),
				sketchtest.Bool(tb, a, 1),
				sketchtest.Bool(tb, a, 2),
			)
		},
	}, 59)
	t.Logf("evaluated %d connectorreplay sketch rows", n)
}
