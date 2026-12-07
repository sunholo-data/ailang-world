package broker

import (
	"path/filepath"
	"testing"

	"github.com/sunholo-data/ailang-world/host/sketchtest"
)

func TestPackageScopeContainsRejectsEmptyRoot(t *testing.T) {
	if !PackageSourceContains("packages/san", "packages/san/x") {
		t.Fatal("canonical descendant was refused")
	}
	// The empty root is outside the AILANG law's precondition.
	if PackageSourceContains("", "/x") {
		t.Fatal(`PackageSourceContains("", "/x") = true, want false`)
	}
}

func TestPackageScopeLawDrift(t *testing.T) {
	path := filepath.Join("..", "..", "packages", "se-tools", "se_tools", "package_scope.ail")
	laws := sketchtest.Pick(t, sketchtest.Load(t, path, "se_tools/package_scope"),
		"packageSourceContains", "packageReservationOverlap", "packageSourceAllowed",
		"packageEffectSelectable", "packageStateAllowed", "packageWorkerGrantAllowed")
	count := sketchtest.Replay(t, laws, map[string]sketchtest.Mirror{
		"packageSourceContains": func(tb testing.TB, a []any) any {
			return PackageSourceContains(sketchtest.Str(tb, a, 0), sketchtest.Str(tb, a, 1))
		},
		"packageReservationOverlap": func(tb testing.TB, a []any) any {
			return PackageReservationOverlap(sketchtest.Str(tb, a, 0), sketchtest.Str(tb, a, 1))
		},
		"packageSourceAllowed": func(tb testing.TB, a []any) any {
			return PackageSourceAllowed(sketchtest.Bool(tb, a, 0), sketchtest.Bool(tb, a, 1),
				sketchtest.Bool(tb, a, 2), sketchtest.Bool(tb, a, 3))
		},
		"packageEffectSelectable": func(tb testing.TB, a []any) any {
			return PackageEffectSelectable(sketchtest.Str(tb, a, 0), sketchtest.Str(tb, a, 1), sketchtest.Bool(tb, a, 2))
		},
		"packageStateAllowed": func(tb testing.TB, a []any) any {
			return PackageStateAllowed(sketchtest.Bool(tb, a, 0), sketchtest.Bool(tb, a, 1),
				sketchtest.Str(tb, a, 2), sketchtest.Bool(tb, a, 3), sketchtest.Bool(tb, a, 4))
		},
		"packageWorkerGrantAllowed": func(tb testing.TB, a []any) any {
			return PackageWorkerGrantAllowed(sketchtest.Str(tb, a, 0), sketchtest.Str(tb, a, 1),
				sketchtest.Bool(tb, a, 2), sketchtest.Bool(tb, a, 3))
		},
	}, 42)
	t.Logf("replayed %d inline rows across %d laws", count, len(laws))
	if t.Failed() {
		return // The frame rewrite depends on the containment law.
	}

	const root = "packages/san"
	for _, row := range []struct {
		path string
		want string
		ok   bool
	}{
		{"packages/san/x", "x", true},
		{"packages/san/packages/san/x", "packages/san/x", true},
		{"packages/san-extra/x", "", false},
		{"packages/san", "", false},
		{"packages/san/", "", false},
		{"x", "", false},
	} {
		if got, ok := packageSourceRemainder(root, row.path); got != row.want || ok != row.ok {
			t.Fatalf("packageSourceRemainder(%q, %q) = (%q, %t), want (%q, %t)",
				root, row.path, got, ok, row.want, row.ok)
		}
	}
}
