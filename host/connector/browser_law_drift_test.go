package connector

import (
	"path/filepath"
	"testing"

	"github.com/sunholo-data/ailang-world/host/sketchtest"
)

// TestBrowserConfinementLawDrift parses design_docs/sketches/browserconfinement.ail
// and replays every inline test row against its Go mirror in browser_law.go.
func TestBrowserConfinementLawDrift(t *testing.T) {
	laws := sketchtest.Load(t, filepath.Join("..", "..", "design_docs", "sketches", "browserconfinement.ail"), "sketches/browserconfinement")
	n := sketchtest.Replay(t, laws, map[string]sketchtest.Mirror{
		"browserToolModeAllowed": func(tb testing.TB, a []any) any {
			return BrowserToolModeAllowed(sketchtest.Str(tb, a, 0), sketchtest.Str(tb, a, 1))
		},
		"browserFlagForbidden": func(tb testing.TB, a []any) any {
			return BrowserFlagForbidden(sketchtest.Str(tb, a, 0))
		},
		"browserCaptureExtKind": func(tb testing.TB, a []any) any {
			return BrowserCaptureExtKind(sketchtest.Str(tb, a, 0))
		},
		"browserCaptureArtifactRefusal": func(tb testing.TB, a []any) any {
			return BrowserCaptureArtifactRefusal(
				sketchtest.Bool(tb, a, 0),
				sketchtest.Bool(tb, a, 1),
				sketchtest.Bool(tb, a, 2),
				sketchtest.Bool(tb, a, 3),
				int(sketchtest.Int(tb, a, 4)),
				int(sketchtest.Int(tb, a, 5)),
				int(sketchtest.Int(tb, a, 6)),
				int(sketchtest.Int(tb, a, 7)),
			)
		},
		"browserArgPathRefusal": func(tb testing.TB, a []any) any {
			return BrowserArgPathRefusal(
				sketchtest.Bool(tb, a, 0),
				sketchtest.Bool(tb, a, 1),
				sketchtest.Bool(tb, a, 2),
				sketchtest.Bool(tb, a, 3),
				sketchtest.Bool(tb, a, 4),
				sketchtest.Bool(tb, a, 5),
				sketchtest.Bool(tb, a, 6),
				sketchtest.Bool(tb, a, 7),
			)
		},
		"browserProfileIsolationOk": func(tb testing.TB, a []any) any {
			return BrowserProfileIsolationOk(
				sketchtest.Bool(tb, a, 0),
				sketchtest.Bool(tb, a, 1),
				sketchtest.Bool(tb, a, 2),
				sketchtest.Bool(tb, a, 3),
				sketchtest.Bool(tb, a, 4),
			)
		},
	}, 78)
	t.Logf("evaluated %d browserconfinement sketch rows", n)
}
