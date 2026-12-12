package main

import (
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

// TestProfilePreviewQuickstartLineRunsVerbatim runs QUICKSTART's preview line: the shell expands
