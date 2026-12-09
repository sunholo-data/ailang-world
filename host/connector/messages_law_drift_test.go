package connector

import (
	"path/filepath"
	"testing"

	"github.com/sunholo-data/ailang-world/host/sketchtest"
)

func TestMessagesLawDrift(t *testing.T) {
	laws := sketchtest.Load(t, filepath.Join("..", "..", "design_docs", "sketches", "messagesauthority.ail"), "sketches/messagesauthority")
	const wantRows = 37
	count := sketchtest.Replay(t, laws, map[string]sketchtest.Mirror{
		"toolClass": func(t testing.TB, a []any) any { return int64(ToolClass(sketchtest.Str(t, a, 0))) },
		"modeAdmitted": func(t testing.TB, a []any) any {
			return ModeAdmitted(sketchtest.Str(t, a, 0), sketchtest.Str(t, a, 1))
		},
		"draftArgAllowed": func(t testing.TB, a []any) any { return DraftArgAllowed(sketchtest.Str(t, a, 0)) },
		"draftSizeOk": func(t testing.TB, a []any) any {
			return DraftSizeOk(int(sketchtest.Int(t, a, 0)), int(sketchtest.Int(t, a, 1)))
		},
		"correlationOk": func(t testing.TB, a []any) any { return CorrelationOk(sketchtest.Str(t, a, 0)) },
		"senderStamp":   func(t testing.TB, a []any) any { return SenderStamp(sketchtest.Str(t, a, 0)) },
	}, wantRows)
	if count != wantRows {
		t.Fatalf("parsed %d sketch rows, want exactly %d", count, wantRows)
	}
	t.Logf("replayed %d sketch rows over %d laws", count, len(laws))
}
