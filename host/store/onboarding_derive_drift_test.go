package store

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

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
	}, 28)
	covered := map[string]bool{}
	for _, r := range laws["onboardingActionRefusal"] {
		covered[r.Want.(string)] = true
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
	_, after, _ := strings.Cut(string(src), "export func onboardingActionRefusal(")
	ensures, _, _ := strings.Cut(after, "\ntests [")
	_, ensures, _ = strings.Cut(ensures, "ensures {")
	var code []string
	for _, l := range strings.Split(ensures, "\n") {
		if !strings.HasPrefix(strings.TrimSpace(l), "--") {
			code = append(code, l)
		}
	}
	ensures = strings.Join(code, "\n")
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
