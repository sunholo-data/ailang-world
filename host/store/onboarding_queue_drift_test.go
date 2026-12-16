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

func TestOnboardingQueueLaws(t *testing.T) {
	const queue, expiry = "onboardingQueueDecision", "onboardingExpired"
	path := filepath.Join("..", "..", "design_docs", "sketches", "onboarding.ail")
	laws := sketchtest.Pick(t, sketchtest.Load(t, path, "sketches/onboarding"), queue, expiry)
	src, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	for _, spec := range []struct {
		name       string
		rows, args int
		golden     string
	}{
		{queue, 8, 4, "8d90d0038d5ba757fe32cc2248e3c1112aebc4585fb938a40af89d63663da888"},
		{expiry, 12, 3, "5f8f7ac68a5bfffd9003ff95dab51b40918f3b109c767173146e8faba0bd10f4"},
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
	sketchtest.Replay(t, laws, map[string]sketchtest.Mirror{
		queue: func(tb testing.TB, a []any) any {
			return onboardingQueueDecision(sketchtest.Bool(tb, a, 0), sketchtest.Bool(tb, a, 1),
				sketchtest.Bool(tb, a, 2), int(sketchtest.Int(tb, a, 3)))
		},
		expiry: func(tb testing.TB, a []any) any {
			return onboardingExpired(sketchtest.Str(tb, a, 0), sketchtest.Int(tb, a, 1), sketchtest.Int(tb, a, 2))
		},
	}, 20)
}
