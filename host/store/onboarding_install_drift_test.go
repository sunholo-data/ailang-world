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

func TestOnboardingInstallLaws(t *testing.T) {
	const install, receipt = "onboardingInstallRefusal", "onboardingReceiptMatches"
	path := filepath.Join("..", "..", "design_docs", "sketches", "onboarding.ail")
	laws := sketchtest.Pick(t, sketchtest.Load(t, path, "sketches/onboarding"), install, receipt)
	src, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	for _, spec := range []struct {
		name       string
		rows, args int
		golden     string
	}{
		{install, 7, 6, "ce3977a68dd3467f62c5bbfeb35bfe1ae19b2580eec7dc9060303c989a69f976"},
		{receipt, 6, 4, "0ae52f08456e4329b92c6fcadd1bbb563724be3930c12984e1fb3c81bffecdb0"},
	} {
		signature := "export func " + spec.name + "("
		_, after, found := strings.Cut(string(src), "\n"+signature)
		contract, _, hasTests := strings.Cut(after, "\ntests [")
		if sum := fmt.Sprintf("%x", sha256.Sum256([]byte(signature+contract))); !found || !hasTests || sum != spec.golden {
			t.Fatalf("%s signature/contract SHA-256 = %s, want %s", spec.name, sum, spec.golden)
		}
		rows := laws[spec.name]
		if len(rows) != spec.rows {
			t.Fatalf("%s row count = %d, want %d", spec.name, len(rows), spec.rows)
		}
		seen := map[string]int{}
		for _, row := range rows {
			if len(row.Args) != spec.args {
				t.Fatalf("sketch line %d %s: got %d arguments, want %d", row.Line, spec.name, len(row.Args), spec.args)
			}
			key := fmt.Sprintf("%#v", row.Args)
			if line, duplicate := seen[key]; duplicate {
				t.Fatalf("%s duplicate input %v at sketch lines %d and %d", spec.name, row.Args, line, row.Line)
			}
			seen[key] = row.Line
		}
	}
	if count := sketchtest.Replay(t, laws, map[string]sketchtest.Mirror{
		install: func(tb testing.TB, a []any) any {
			return onboardingInstallRefusal(sketchtest.Bool(tb, a, 0), sketchtest.Bool(tb, a, 1),
				sketchtest.Bool(tb, a, 2), sketchtest.Bool(tb, a, 3), sketchtest.Int(tb, a, 4), sketchtest.Int(tb, a, 5))
		},
		receipt: func(tb testing.TB, a []any) any {
			return onboardingReceiptMatches(int(sketchtest.Int(tb, a, 0)), sketchtest.Bool(tb, a, 1),
				sketchtest.Bool(tb, a, 2), sketchtest.Bool(tb, a, 3))
		},
	}, 13); count != 13 {
		t.Fatalf("replayed %d rows, want 13", count)
	}
}
