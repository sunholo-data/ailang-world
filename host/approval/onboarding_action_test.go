package approval_test

// Row 269 Phase 2a S2a (design §2.2, §5 O03): the onboarding action envelope. Each checkpoint adds
// one family to TestOnboardingProof; S2a2 pins the canonical bytes of both kinds.

import (
	"strings"
	"testing"

	"github.com/sunholo-data/ailang-world/host/approval"
)

var obSHA = func(c string) string { return "sha256:" + strings.Repeat(c, 64) }

// obAction is a valid action of kind: profile-propose for fx-new, or preset-create for fx-preset.
func obAction(kind string) approval.OnboardingAction {
	a := approval.OnboardingAction{Schema: approval.OnboardingActionSchema, ID: "oa-" + strings.Repeat("1", 32), Kind: kind,
		Store: "/w/credentials.db", Service: approval.OnboardingService{Domain: "gui/501", Label: "dev.ailang.world",
			Record: obSHA("a"), Plist: obSHA("b"), Build: obSHA("c"), Address: "127.0.0.1:7644"},
		Policy: obSHA("d"), Checkout: "/r/fx", CheckoutChain: []approval.OnboardingFileID{{Dev: 1, Ino: 2}, {Dev: 1, Ino: 3}},
		Destination: "/p/profiles", DestinationID: approval.OnboardingFileID{Dev: 1, Ino: 9}, Artifact: obSHA("e"),
		Review: "Save profile proposal fx-new"}
	if kind == approval.OnboardingPresetCreate {
		a.Destination, a.Target, a.Review = "/p/presets", "fx-preset.json", "Create preset fx-preset"
		a.Preset = &approval.OnboardingPresetIntent{Checkout: "/r/fx", Name: "fx-preset", Base: "main", BaseOID: strings.Repeat("f", 40),
			Remote: "origin", RemoteURL: obSHA("7"), Agent: "codex", Mode: "headless", SeTools: true, Profile: "fx-active",
			ProfileSHA: obSHA("8"), HealthStartedAt: 1700000000, HealthBuild: obSHA("9")}
		return a
	}
	a.Target = "fx-new.proposed.json"
	a.Profile = &approval.OnboardingProfileIntent{Project: "fx-new", Root: ".", Toolchains: []string{obSHA("5"), obSHA("6")}}
	return a
}

// TestOnboardingProof is design §5 O03 over the pure law; each checkpoint adds one family.
func TestOnboardingProof(t *testing.T) {
	t.Run("envelope", obEnvelope)
}

func obEnvelope(t *testing.T) {
	head := func(kind string) string {
		return `{"schema":"world/onboarding-action/v1","id":"oa-11111111111111111111111111111111","kind":"` + kind + `",` +
			`"store":"/w/credentials.db","service":{"domain":"gui/501","label":"dev.ailang.world","record":"` + obSHA("a") +
			`","plist":"` + obSHA("b") + `","build":"` + obSHA("c") + `","address":"127.0.0.1:7644"},"policy":"` + obSHA("d") +
			`","checkout":"/r/fx","checkout_chain":[{"dev":1,"ino":2},{"dev":1,"ino":3}],`
	}
	for _, g := range []struct{ kind, want string }{
		{approval.OnboardingProfilePropose, head("profile-propose") + `"destination":"/p/profiles",` +
			`"destination_id":{"dev":1,"ino":9},"target":"fx-new.proposed.json","artifact":"` + obSHA("e") +
			`","profile":{"project":"fx-new","root":".","toolchains":["` + obSHA("5") + `","` + obSHA("6") + `"]},` +
			`"review":"Save profile proposal fx-new"}`},
		{approval.OnboardingPresetCreate, head("preset-create") + `"destination":"/p/presets",` +
			`"destination_id":{"dev":1,"ino":9},"target":"fx-preset.json","artifact":"` + obSHA("e") +
			`","preset":{"checkout":"/r/fx","name":"fx-preset","base":"main","base_oid":"` + strings.Repeat("f", 40) +
			`","remote":"origin","remote_url":"` + obSHA("7") + `","agent":"codex","model":"","mode":"headless",` +
			`"se_tools":true,"profile":"fx-active","profile_sha":"` + obSHA("8") + `","health_started_at":1700000000,` +
			`"health_build":"` + obSHA("9") + `"},"review":"Create preset fx-preset"}`},
	} {
		c, err := approval.CanonicalOnboardingAction(obAction(g.kind))
		if err != nil || string(c) != g.want {
			t.Fatalf("canonical bytes (%s):\n got %s\nwant %s (%v)", g.kind, c, g.want, err)
		}
	}
	if c, _ := approval.CanonicalOnboardingAction(approval.OnboardingAction{Review: "<&>"}); !strings.Contains(string(c), `"<&>"`) {
		t.Errorf("canonical bytes escape HTML: %s", c)
	}
}
