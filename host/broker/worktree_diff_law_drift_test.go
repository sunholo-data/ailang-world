package broker

import (
	"os"
	"testing"
)

func TestWorktreeDiffLawDrift(t *testing.T) {
	raw, err := os.ReadFile("../../packages/se-tools/se_tools/workspace_diff.ail")
	if err != nil {
		t.Fatal(err)
	}
	laws := parseExecSketchTests(t, string(raw))
	mirrors := map[string]func(*testing.T, []any) bool{
		"noDotDotSegment": func(t *testing.T, a []any) bool { return execNoDotDotSegment(xString(t, a, 0)) },
		"pathOk": func(t *testing.T, a []any) bool {
			return execPathOk(xString(t, a, 0)) && worktreeDiffPathOK(xString(t, a, 0))
		},
		"baseShaShapeOk": func(t *testing.T, a []any) bool { return worktreeDiffBaseShapeOK(xString(t, a, 0)) },
		"changeCountOk":  func(t *testing.T, a []any) bool { return worktreeDiffChangeCountOK(int(xInt(t, a, 0))) },
		"maxCharsOk":     func(t *testing.T, a []any) bool { return worktreeDiffMaxCharsOK(int(xInt(t, a, 0))) },
	}
	for name, mirror := range mirrors {
		rows := laws[name]
		if len(rows) < 4 {
			t.Fatalf("drift parser found only %d rows for %s", len(rows), name)
		}
		for _, row := range rows {
			if actual := mirror(t, row.args); actual != row.want {
				t.Errorf("workspace diff %s:%d: Go = %v, AILANG = %v", name, row.line, actual, row.want)
			}
		}
	}
}
