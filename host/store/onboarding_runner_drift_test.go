package store

import (
	"crypto/sha256"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/sunholo-data/ailang-world/host/sketchtest"
)

func TestOnboardingReadinessLaws(t *testing.T) {
	const law, golden = "onboardingRunnerAdmits", "3ba09b1fa4a6080111906356c8a9629864ce68653246d777ecb32f96296dbf62"
	path := filepath.Join("..", "..", "design_docs", "sketches", "onboarding.ail")
	laws := sketchtest.Pick(t, sketchtest.Load(t, path, "sketches/onboarding"), law)
	src, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	sig := "export func " + law + "("
	_, after, found := strings.Cut(string(src), "\n"+sig)
	contract, _, hasTests := strings.Cut(after, "\ntests [")
	if sum := fmt.Sprintf("%x", sha256.Sum256([]byte(sig+contract))); !found || !hasTests || sum != golden {
		t.Fatalf("%s contract SHA-256 = %s, want %s", law, sum, golden)
	}
	if len(laws[law]) != 12 {
		t.Fatalf("%s row count = %d, want 12", law, len(laws[law]))
	}
	seen := map[string]int{}
	for _, row := range laws[law] {
		key := fmt.Sprintf("%#v", row.Args)
		if len(row.Args) != 8 || seen[key] != 0 {
			t.Fatalf("line %d invalid or duplicate args %v", row.Line, row.Args)
		}
		seen[key] = row.Line
	}
	if n := sketchtest.Replay(t, laws, map[string]sketchtest.Mirror{law: func(tb testing.TB, a []any) any {
		return onboardingRunnerAdmits(sketchtest.Bool(tb, a, 0), sketchtest.Bool(tb, a, 1), sketchtest.Bool(tb, a, 2),
			sketchtest.Bool(tb, a, 3), sketchtest.Bool(tb, a, 4), sketchtest.Str(tb, a, 5), sketchtest.Str(tb, a, 6), sketchtest.Bool(tb, a, 7))
	}}, 12); n != 12 {
		t.Fatalf("replayed %d rows, want 12", n)
	}
}
