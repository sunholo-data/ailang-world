package approval

// Row 269 Phase 2a S2a (design_docs/planned/w-ui-profile-propose-and-presets.md §2.2, §4): the
// onboarding action's refusal order, mirroring design_docs/sketches/onboarding.ail
// onboardingActionRefusal (TestOnboardingDerivationLaws replays the sketch's rows). Pure: the
// validator and the proof law set facts, and only this function picks the class.

// OnboardingFacts are the decoded facts onboardingActionRefusal judges. The zero value refuses.
type OnboardingFacts struct {
	SchemaOK, StringsOK, IDOK                    bool
	Kind                                         string
	BindingOK, PathsOK, ArtifactOK, IntentOK     bool
	ReviewOK, TooLarge                           bool
	PasskeyOK, Admitted, DigestBound, LifetimeOK bool
	ApproverOK, AssertionOK, CounterOK           bool
	IdentityCurrent, ConflictFree                bool
}

// The onboarding action kinds (design §2.2): a closed set; the parent's profile-activate is gone.
const (
	OnboardingProfilePropose = "profile-propose"
	OnboardingPresetCreate   = "preset-create"
)

// OnboardingActionRefusal is onboardingActionRefusal: shape, then proof, then policy/identity, then
// conflict; "" when every fact holds.
func OnboardingActionRefusal(f OnboardingFacts) string {
	kindOK := f.Kind == OnboardingProfilePropose || f.Kind == OnboardingPresetCreate
	for _, c := range []struct {
		ok    bool
		class string
	}{{f.SchemaOK, "schema"}, {f.StringsOK, "strings"}, {f.IDOK, "id"}, {kindOK, "kind"}, {f.BindingOK, "binding"},
		{f.PathsOK, "paths"}, {f.ArtifactOK, "artifact"}, {f.IntentOK, "intent"}, {f.ReviewOK, "review"}, {!f.TooLarge, "size"},
		{f.PasskeyOK, "format"}, {f.Admitted, "admission"}, {f.DigestBound, "digest"}, {f.LifetimeOK, "lifetime"},
		{f.ApproverOK, "approver"}, {f.AssertionOK, "assertion"}, {f.CounterOK, "counter"},
		{f.IdentityCurrent, "identity"}, {f.ConflictFree, "conflict"}} {
		if !c.ok {
			return c.class
		}
	}
	return ""
}
