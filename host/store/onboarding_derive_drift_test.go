package store

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
	"unicode"

	"github.com/sunholo-data/ailang-world/host/approval"
	"github.com/sunholo-data/ailang-world/host/sketchtest"
)

// Row 269 Phase 2a S2 (design §4, O12): the onboarding action's laws are bound to
// design_docs/sketches/onboarding.ail by replaying the sketch's own rows. S2a binds
// onboardingActionRefusal to approval.OnboardingActionRefusal, the one place the envelope
// validator and the confirmation law take a refusal class from.

var onboardingClasses = []string{"schema", "strings", "id", "kind", "binding", "paths", "artifact", "intent", "review",
	"size", "format", "admission", "digest", "lifetime", "approver", "assertion", "counter", "identity", "conflict"}

func TestOnboardingDerivationLaws(t *testing.T) {
	path := filepath.Join("..", "..", "design_docs", "sketches", "onboarding.ail")
	laws := sketchtest.Pick(t, sketchtest.Load(t, path, "sketches/onboarding"), "onboardingActionRefusal")
	b := func(tb testing.TB, a []any, i int) bool { return sketchtest.Bool(tb, a, i) }
	n := sketchtest.Replay(t, laws, map[string]sketchtest.Mirror{
		"onboardingActionRefusal": func(tb testing.TB, a []any) any {
			return approval.OnboardingActionRefusal(approval.OnboardingFacts{SchemaOK: b(tb, a, 0), StringsOK: b(tb, a, 1), IDOK: b(tb, a, 2),
				Kind: sketchtest.Str(tb, a, 3), BindingOK: b(tb, a, 4), PathsOK: b(tb, a, 5), ArtifactOK: b(tb, a, 6), IntentOK: b(tb, a, 7),
				ReviewOK: b(tb, a, 8), TooLarge: b(tb, a, 9), PasskeyOK: b(tb, a, 10), Admitted: b(tb, a, 11), DigestBound: b(tb, a, 12),
				LifetimeOK: b(tb, a, 13), ApproverOK: b(tb, a, 14), AssertionOK: b(tb, a, 15), CounterOK: b(tb, a, 16),
				IdentityCurrent: b(tb, a, 17), ConflictFree: b(tb, a, 18)})
		},
	}, 41)
	covered, seen := map[string]bool{}, map[string]int{}
	for _, r := range laws["onboardingActionRefusal"] {
		covered[r.Want.(string)] = true
		if k := fmt.Sprint(r.Args); seen[k] != 0 {
			t.Errorf("duplicate-row check failed: onboardingActionRefusal rows at sketch lines %d and %d have identical arguments", seen[k], r.Line)
		} else {
			seen[k] = r.Line
		}
	}
	for _, c := range append([]string{""}, onboardingClasses...) {
		if !covered[c] {
			t.Errorf("no onboardingActionRefusal row returns %q: every class needs one", c)
		}
	}
	if len(covered) != len(onboardingClasses)+1 {
		t.Errorf("onboardingActionRefusal rows return %d classes, want %d", len(covered), len(onboardingClasses)+1)
	}
	src, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	_, after, _ := strings.Cut(string(src), "func onboardingShapeClass(")
	ensures, _, _ := strings.Cut(after, "\ntests [")
	var code []string
	for _, l := range strings.Split(ensures, "\n") {
		if !strings.HasPrefix(strings.TrimSpace(l), "--") {
			code = append(code, l)
		}
	}
	ensures = strings.Join(code, "\n")
	contract := ensures
	_, ensures, _ = strings.Cut(ensures, "ensures {")
	// The contract is pinned: Z3 proves a weakened one just as happily, so any edit to it must change
	// this constant in the same diff. It covers the two class helpers, the law's signature, any
	// requires and the ensures; comment lines and whitespace do not count.
	const contractGolden = "b224ba3a5a334ca13667b2a314402d2d161b6e32bf6dbd5774ecb23bdc4cd88b"
	sum := sha256.Sum256([]byte(strings.Join(strings.Fields(contract), " ")))
	if got := hex.EncodeToString(sum[:]); got != contractGolden {
		t.Errorf("golden check failed: onboardingActionRefusal's contract hashes to %s, want %s", got, contractGolden)
	}
	// strings.Fields collapses whitespace inside a literal, so the golden cannot see one change: none may have any.
	lits := regexp.MustCompile(`"(?:[^"\\]|\\.)*"`).FindAllString(contract, -1)
	for _, l := range lits {
		if strings.IndexFunc(l, unicode.IsSpace) >= 0 {
			t.Errorf("literal-whitespace check failed: the contract window has the string literal %s with whitespace", l)
		}
	}
	t.Logf("%d string literals in the contract window", len(lits))
	if regexp.MustCompile(`\btrue\b`).MatchString(ensures) {
		t.Errorf("true-token check failed: onboardingActionRefusal's ensures contains a bare true")
	}
	depth, top := 0, 1
	for i, c := range ensures {
		switch {
		case c == '(':
			depth++
		case c == ')':
			depth--
		case c == '&' && depth == 0 && strings.HasPrefix(ensures[i:], "&&"):
			top++
		}
	}
	if top != 6 {
		t.Errorf("conjunct-count check failed: onboardingActionRefusal's ensures has %d top-level conjuncts, want 6", top)
	}
	for _, name := range []string{"schemaOk", "stringsOk", "idOk", "kind", "bindingOk", "pathsOk", "artifactOk", "intentOk",
		"reviewOk", "tooLarge", "passkeyOk", "admitted", "digestBound", "lifetimeOk", "approverOk", "assertionOk", "counterOk",
		"identityCurrent", "conflictFree", `result == ""`, `result == "schema"`, "onboardingShapeClass(result)",
		"onboardingProofClass(result)", `result == "identity"`, `result == "conflict"`} {
		if !strings.Contains(ensures, name) {
			t.Errorf("onboardingActionRefusal's ensures does not name %q: a vacuous contract would still verify", name)
		}
	}
	t.Logf("%d sketch rows replayed", n)
}
