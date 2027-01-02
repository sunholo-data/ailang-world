package daemon

import (
	"encoding/json"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"testing"

	"github.com/sunholo-data/ailang-world/host/sketchtest"
)

func TestFilesStudioLawDrift(t *testing.T) {
	laws := sketchtest.Load(t, filepath.Join("..", "..", "design_docs", "sketches", "filesstudio.ail"), "sketches/filesstudio")
	const wantRows = 150
	count := sketchtest.Replay(t, laws, map[string]sketchtest.Mirror{
		"formatMode":          func(t testing.TB, a []any) any { return int64(FilesFormatMode(sketchtest.Str(t, a, 0))) },
		"exportTargetOk":      func(t testing.TB, a []any) any { return FilesExportTargetOk(sketchtest.Str(t, a, 0)) },
		"exportNeedsDocparse": func(t testing.TB, a []any) any { return FilesExportNeedsDocparse(sketchtest.Str(t, a, 0)) },
		"defaultExportExt":    func(t testing.TB, a []any) any { return FilesDefaultExportExt(sketchtest.Str(t, a, 0)) },
		"contentSizeOk":       func(t testing.TB, a []any) any { return FilesContentSizeOk(int(sketchtest.Int(t, a, 0))) },
		"runRefShapeOk":       func(t testing.TB, a []any) any { return AppRunRefShapeOk(sketchtest.Str(t, a, 0)) },
		"chainDepthOk":        func(t testing.TB, a []any) any { return AppRunChainDepthOk(int(sketchtest.Int(t, a, 0))) },
		"filesActionOk":       func(t testing.TB, a []any) any { return FilesActionOk(sketchtest.Str(t, a, 0)) },
		"appRunScopeValid":    func(t testing.TB, a []any) any { return AppRunScopeValid(sketchtest.Str(t, a, 0)) },
		"appRunScopeAllowsApp": func(t testing.TB, a []any) any {
			return AppRunScopeAllowsApp(sketchtest.Str(t, a, 0), sketchtest.Str(t, a, 1))
		},
		"appRunListLimitOk":     func(t testing.TB, a []any) any { return AppRunListLimitOk(int(sketchtest.Int(t, a, 0))) },
		"appRunReadMaxCharsOk":  func(t testing.TB, a []any) any { return AppRunReadMaxCharsOk(int(sketchtest.Int(t, a, 0))) },
		"appRunReadModeAllowed": func(t testing.TB, a []any) any { return AppRunReadModeAllowed(sketchtest.Str(t, a, 0)) },
	}, wantRows)
	if count != wantRows {
		t.Fatalf("parsed %d sketch rows, want exactly %d", count, wantRows)
	}
	t.Logf("replayed %d sketch rows over %d laws", count, len(laws))
}

func TestFilesStudioLawExportsMatchBinding(t *testing.T) {
	const source = "design_docs/sketches/filesstudio.ail"
	sketch, err := os.ReadFile(filepath.Join("..", "..", source))
	if err != nil {
		t.Fatal(err)
	}
	declaration := regexp.MustCompile(`(?m)^[ \t]*export\s+(?:pure\s+)?func\s+([\p{L}_][\p{L}\p{Nd}_]*)\s*(?:\[[^\]]*\]\s*)?\(`)
	var exports []string
	for _, match := range declaration.FindAllStringSubmatch(string(sketch), -1) {
		exports = append(exports, match[1])
	}
	const wantExports = 13
	if len(exports) != wantExports {
		t.Errorf("%s declares %d exported functions, want %d: %v", source, len(exports), wantExports, exports)
	}
	slices.Sort(exports)

	inventory, err := os.ReadFile(filepath.Join("..", "..", "design_docs", "semantic-laws.json"))
	if err != nil {
		t.Fatal(err)
	}
	var manifest struct {
		Bindings []struct {
			Source string          `json:"source"`
			Laws   json.RawMessage `json:"laws"`
		} `json:"bindings"`
	}
	if err := json.Unmarshal(inventory, &manifest); err != nil {
		t.Fatalf("read law inventory: %v", err)
	}
	var laws []string
	bindings := 0
	for _, binding := range manifest.Bindings {
		if binding.Source != source {
			continue
		}
		bindings++
		if err := json.Unmarshal(binding.Laws, &laws); err != nil {
			t.Fatalf("decode explicit laws for %s: %v", source, err)
		}
	}
	if bindings != 1 {
		t.Fatalf("found %d law bindings for %s, want exactly one", bindings, source)
	}
	slices.Sort(laws)
	if !slices.Equal(exports, laws) {
		t.Errorf("%s exports %v, binding lists %v", source, exports, laws)
	}
}
