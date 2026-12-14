package approval_test

// Row 269 Phase 2a S2a (design §2.2, §5 O03): the onboarding action envelope. Each checkpoint adds
// one family to TestOnboardingProof; S2a2 pins the canonical bytes of both kinds.

import (
	"errors"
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

// obChain is n checkout identities with distinct nonzero inodes.
func obChain(n int) []approval.OnboardingFileID {
	c := make([]approval.OnboardingFileID, n)
	for i := range c {
		c[i] = approval.OnboardingFileID{Dev: 1, Ino: uint64(i + 2)}
	}
	return c
}

type obEdit = func(*approval.OnboardingAction)

// obClass is the law's class of a refusal, "" when there is none.
func obClass(t *testing.T, err error) string {
	t.Helper()
	var re *approval.OnboardingRefusalError
	if err == nil {
		return ""
	} else if !errors.As(err, &re) {
		t.Fatalf("an unclassed refusal: %v", err)
	}
	return re.Class
}

func obRows(t *testing.T, kind string, rows []struct {
	name, class string
	edit        obEdit
}) {
	t.Helper()
	for _, r := range rows {
		a := obAction(kind)
		r.edit(&a)
		if got := obClass(t, a.Validate()); got != r.class {
			t.Errorf("%s %s: class %q, want %q (%v)", kind, r.name, got, r.class, a.Validate())
		}
	}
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
	// A valid preset with no profile pin: every field that may be zero is zero, and each is still written.
	z := obAction(approval.OnboardingPresetCreate)
	z.Preset.SeTools, z.Preset.Profile, z.Preset.ProfileSHA, z.Preset.HealthStartedAt, z.Preset.HealthBuild = false, "", "", 0, ""
	zWant := head("preset-create") + `"destination":"/p/presets","destination_id":{"dev":1,"ino":9},"target":"fx-preset.json","artifact":"` +
		obSHA("e") + `","preset":{"checkout":"/r/fx","name":"fx-preset","base":"main","base_oid":"` + strings.Repeat("f", 40) +
		`","remote":"origin","remote_url":"` + obSHA("7") + `","agent":"codex","model":"","mode":"headless","se_tools":false,` +
		`"profile":"","profile_sha":"","health_started_at":0,"health_build":""},"review":"Create preset fx-preset"}`
	if c, err := approval.CanonicalOnboardingAction(z); err != nil || string(c) != zWant {
		t.Fatalf("canonical bytes (zero-field preset):\n got %s\nwant %s (%v)", c, zWant, err)
	}
	for _, k := range []string{approval.OnboardingProfilePropose, approval.OnboardingPresetCreate} {
		if a := obAction(k); a.Validate() != nil {
			t.Errorf("valid %s fixture refused: %v", k, a.Validate())
		}
	}
	if z.Validate() != nil {
		t.Errorf("valid zero-field preset refused: %v", z.Validate())
	}
	if c, _ := approval.CanonicalOnboardingAction(approval.OnboardingAction{Review: "<&>"}); !strings.Contains(string(c), `"<&>"`) {
		t.Errorf("canonical bytes escape HTML: %s", c)
	}
	obRows(t, approval.OnboardingProfilePropose, []struct {
		name, class string
		edit        obEdit
	}{
		{"schema v0", "schema", func(a *approval.OnboardingAction) { a.Schema = "world/onboarding-action/v0" }},
		{"V4 schema", "schema", func(a *approval.OnboardingAction) { a.Schema = approval.OperatorActionSchema }},
		{"NUL in review", "strings", func(a *approval.OnboardingAction) { a.Review += "\x00" }},
		{"invalid UTF-8 in a service field", "strings", func(a *approval.OnboardingAction) { a.Service.Label = "\xff" }},
		{"NUL in the profile intent", "strings", func(a *approval.OnboardingAction) { a.Profile.Root = "\x00" }},
		{"ESC in review", "strings", func(a *approval.OnboardingAction) { a.Review += "\x1b" }},
		{"CR in review", "strings", func(a *approval.OnboardingAction) { a.Review += "\r" }},
		{"TAB in review", "strings", func(a *approval.OnboardingAction) { a.Review += "\t" }},
		{"DEL in a service field", "strings", func(a *approval.OnboardingAction) { a.Service.Label = "dev\x7f" }},
		{"LF in the profile intent", "strings", func(a *approval.OnboardingAction) { a.Profile.Project = "fx\nnew" }},
		{"LF in a service field", "strings", func(a *approval.OnboardingAction) { a.Service.Label = "dev\nworld" }},
		{"short id", "id", func(a *approval.OnboardingAction) { a.ID = "oa-short" }},
		{"upper-case id", "id", func(a *approval.OnboardingAction) { a.ID = "oa-" + strings.Repeat("A", 32) }},
		{"profile-activate", "kind", func(a *approval.OnboardingAction) { a.Kind = "profile-activate" }},
		{"V4 start kind", "kind", func(a *approval.OnboardingAction) { a.Kind = "start" }},
		{"no intent", "intent", func(a *approval.OnboardingAction) { a.Profile = nil }},
		{"both intents", "intent", func(a *approval.OnboardingAction) { a.Preset = obAction(approval.OnboardingPresetCreate).Preset }},
		{"empty review", "review", func(a *approval.OnboardingAction) { a.Review = "" }},
		{"LF in review is accepted", "", func(a *approval.OnboardingAction) { a.Review = "Save profile proposal\nfx-new" }},
		{"over 128 KiB", "size", func(a *approval.OnboardingAction) { a.Review = strings.Repeat("r", approval.MaxOnboardingActionBytes) }},
		{"precedence: schema before kind and review", "schema", func(a *approval.OnboardingAction) { a.Schema, a.Kind, a.Review = "", "x", "" }},
		{"relative store", "binding", func(a *approval.OnboardingAction) { a.Store = "w/credentials.db" }},
		{"unclean store", "binding", func(a *approval.OnboardingAction) { a.Store = "/w/../w/credentials.db" }},
		{"doubled separator in store", "binding", func(a *approval.OnboardingAction) { a.Store = "/w//credentials.db" }},
		{"system domain", "binding", func(a *approval.OnboardingAction) { a.Service.Domain = "system" }},
		{"bad label", "binding", func(a *approval.OnboardingAction) { a.Service.Label = "world" }},
		{"untagged record", "binding", func(a *approval.OnboardingAction) { a.Service.Record = strings.Repeat("a", 64) }},
		{"short plist", "binding", func(a *approval.OnboardingAction) { a.Service.Plist = "sha256:" + strings.Repeat("b", 63) }},
		{"upper-case build", "binding", func(a *approval.OnboardingAction) { a.Service.Build = "sha256:" + strings.Repeat("C", 64) }},
		{"non-loopback address", "binding", func(a *approval.OnboardingAction) { a.Service.Address = "10.0.0.1:7644" }},
		{"port 65536", "binding", func(a *approval.OnboardingAction) { a.Service.Address = "127.0.0.1:65536" }},
		{"untagged policy", "binding", func(a *approval.OnboardingAction) { a.Policy = "d" }},
		{"IPv6 loopback is accepted", "", func(a *approval.OnboardingAction) { a.Service.Address = "[::1]:7644" }},
		{"port 65535 is accepted", "", func(a *approval.OnboardingAction) { a.Service.Address = "127.0.0.1:65535" }},
		{"user domain is accepted", "", func(a *approval.OnboardingAction) { a.Service.Domain = "user/501" }},
		{"relative checkout", "paths", func(a *approval.OnboardingAction) { a.Checkout = "r/fx" }},
		{"root checkout", "paths", func(a *approval.OnboardingAction) { a.Checkout = "/" }},
		{"no checkout chain", "paths", func(a *approval.OnboardingAction) { a.CheckoutChain = nil }},
		{"65 chain identities", "paths", func(a *approval.OnboardingAction) { a.CheckoutChain = obChain(65) }},
		{"64 chain identities are accepted", "", func(a *approval.OnboardingAction) { a.CheckoutChain = obChain(64) }},
		{"chain identity without inode", "paths", func(a *approval.OnboardingAction) { a.CheckoutChain[1].Ino = 0 }},
		{"relative destination", "paths", func(a *approval.OnboardingAction) { a.Destination = "p/profiles" }},
		{"unclean destination", "paths", func(a *approval.OnboardingAction) { a.Destination = "/p/profiles/" }},
		{"destination /", "paths", func(a *approval.OnboardingAction) { a.Destination = "/" }},
		{"destination without inode", "paths", func(a *approval.OnboardingAction) { a.DestinationID.Ino = 0 }},
		{"target with a separator", "paths", func(a *approval.OnboardingAction) { a.Target = "a/b.proposed.json" }},
		{"dot-dot target", "paths", func(a *approval.OnboardingAction) { a.Target = "fx..proposed.json" }},
		{"an active profile name", "paths", func(a *approval.OnboardingAction) { a.Target = "fx-new.json" }},
		{"untagged artifact", "artifact", func(a *approval.OnboardingAction) { a.Artifact = strings.Repeat("e", 64) }},
		{"precedence: binding before artifact", "binding", func(a *approval.OnboardingAction) { a.Policy, a.Artifact = "", "" }},
		{"precedence: binding before intent", "binding", func(a *approval.OnboardingAction) { a.Store, a.Profile = "w/credentials.db", nil }},
		{"precedence: paths before intent", "paths", func(a *approval.OnboardingAction) { a.Checkout, a.Profile = "/", nil }},
		{"precedence: artifact before intent", "artifact", func(a *approval.OnboardingAction) { a.Artifact, a.Profile = strings.Repeat("e", 64), nil }},
		{"precedence: intent before size", "intent", func(a *approval.OnboardingAction) {
			a.Profile, a.Review = nil, strings.Repeat("r", approval.MaxOnboardingActionBytes)
		}},
	})
	obRows(t, approval.OnboardingPresetCreate, []struct {
		name, class string
		edit        obEdit
	}{
		{"a proposal name for a preset", "paths", func(a *approval.OnboardingAction) { a.Target = "fx-preset.proposed.json" }},
		{"a preset target without .json", "paths", func(a *approval.OnboardingAction) { a.Target = "fx-preset" }},
		{"the profile intent on a preset", "intent", func(a *approval.OnboardingAction) {
			a.Preset, a.Profile = nil, obAction(approval.OnboardingProfilePropose).Profile
		}},
		{"NUL in the preset intent", "strings", func(a *approval.OnboardingAction) { a.Preset.Model = "\x00" }},
		{"C0 control in the preset intent", "strings", func(a *approval.OnboardingAction) { a.Preset.Model = "\x01" }},
	})
	a := obAction(approval.OnboardingPresetCreate)
	c, _ := approval.CanonicalOnboardingAction(a)
	a.Review += strings.Repeat("r", approval.MaxOnboardingActionBytes-len(c))
	if c, _ := approval.CanonicalOnboardingAction(a); len(c) != approval.MaxOnboardingActionBytes || a.Validate() != nil {
		t.Errorf("an action of exactly %d bytes: %v", len(c), a.Validate())
	}
	if a.Review += "r"; obClass(t, a.Validate()) != "size" {
		t.Errorf("an action one byte over the cap: %v", a.Validate())
	}
}
