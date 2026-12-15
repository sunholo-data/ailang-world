package approval_test

// Row 269 Phase 2a S2a (design §2.2, §5 O03): the onboarding action envelope. Each checkpoint adds
// one family to TestOnboardingProof; S2a2 pins the canonical bytes of both kinds.

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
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
	t.Run("intent", obIntent)
	t.Run("decode", obDecode)
	t.Run("confirm", obConfirm)
	t.Run("crosskind", obCrossKind)
	t.Run("binding", obBinding)
	t.Run("recheck", obRecheck)
	t.Run("silent", obSilent)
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
		{"a valid kind as a prefix", "kind", func(a *approval.OnboardingAction) { a.Kind = "profile-propose-x" }},
		{"a kind in the wrong case", "kind", func(a *approval.OnboardingAction) { a.Kind = "Preset-Create" }},
		{"a prefix of a valid kind", "kind", func(a *approval.OnboardingAction) { a.Kind = "profile" }},
		{"a space-padded kind", "kind", func(a *approval.OnboardingAction) { a.Kind = " profile-propose" }},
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
		{"system domain with a uid", "binding", func(a *approval.OnboardingAction) { a.Service.Domain = "system/0" }},
		{"bad label", "binding", func(a *approval.OnboardingAction) { a.Service.Label = "world" }},
		{"upper-case label", "binding", func(a *approval.OnboardingAction) { a.Service.Label = "Dev.Ailang.World" }},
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
		{"1 chain identity is accepted", "", func(a *approval.OnboardingAction) { a.CheckoutChain = obChain(1) }},
		{"64 chain identities are accepted", "", func(a *approval.OnboardingAction) { a.CheckoutChain = obChain(64) }},
		{"chain identity without inode", "paths", func(a *approval.OnboardingAction) { a.CheckoutChain[1].Ino = 0 }},
		{"relative destination", "paths", func(a *approval.OnboardingAction) { a.Destination = "p/profiles" }},
		{"unclean destination", "paths", func(a *approval.OnboardingAction) { a.Destination = "/p/profiles/" }},
		{"destination /", "paths", func(a *approval.OnboardingAction) { a.Destination = "/" }},
		{"destination without inode", "paths", func(a *approval.OnboardingAction) { a.DestinationID.Ino = 0 }},
		{"target with a separator", "paths", func(a *approval.OnboardingAction) { a.Target = "a/b.proposed.json" }},
		{"a 256-byte target", "paths", func(a *approval.OnboardingAction) { a.Target = strings.Repeat("a", 242) + ".proposed.json" }},
		{"a 255-byte target passes paths", "intent", func(a *approval.OnboardingAction) { a.Target = strings.Repeat("a", 241) + ".proposed.json" }},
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

func obIntent(t *testing.T) {
	p := func(f func(*approval.OnboardingProfileIntent)) obEdit {
		return func(a *approval.OnboardingAction) { f(a.Profile) }
	}
	obRows(t, approval.OnboardingProfilePropose, []struct {
		name, class string
		edit        obEdit
	}{
		{"project grammar", "intent", p(func(i *approval.OnboardingProfileIntent) { i.Project = "Fx-New" })},
		{"project is not the target's", "intent", p(func(i *approval.OnboardingProfileIntent) { i.Project = "fx-other" })},
		{"absolute root", "intent", p(func(i *approval.OnboardingProfileIntent) { i.Root = "/r/fx" })},
		{"parent root", "intent", p(func(i *approval.OnboardingProfileIntent) { i.Root = "../fx" })},
		{"the parent itself", "intent", p(func(i *approval.OnboardingProfileIntent) { i.Root = ".." })},
		{"unclean root", "intent", p(func(i *approval.OnboardingProfileIntent) { i.Root = "sub/" })},
		{"no toolchain", "intent", p(func(i *approval.OnboardingProfileIntent) { i.Toolchains = nil })},
		{"nine toolchains", "intent", p(func(i *approval.OnboardingProfileIntent) {
			i.Toolchains = []string{obSHA("1"), obSHA("2"), obSHA("3"), obSHA("4"), obSHA("5"), obSHA("6"), obSHA("7"), obSHA("8"), obSHA("9")}
		})},
		{"untagged toolchain", "intent", p(func(i *approval.OnboardingProfileIntent) { i.Toolchains[1] = "go1.26.6" })},
		{"untagged toolchain that sorts above its predecessor", "intent", p(func(i *approval.OnboardingProfileIntent) {
			i.Toolchains = []string{obSHA("5"), "zz-go1.26.6"}
		})},
		{"descending toolchains", "intent", p(func(i *approval.OnboardingProfileIntent) {
			i.Toolchains[0], i.Toolchains[1] = i.Toolchains[1], i.Toolchains[0]
		})},
		{"a repeated toolchain", "intent", p(func(i *approval.OnboardingProfileIntent) { i.Toolchains[1] = i.Toolchains[0] })},
	})
	a := obAction(approval.OnboardingProfilePropose)
	a.Profile.Root, a.Profile.Toolchains = "sub/dir", []string{obSHA("1"), obSHA("2"), obSHA("3"), obSHA("4"), obSHA("5"), obSHA("6"), obSHA("7"), obSHA("8")}
	if err := a.Validate(); err != nil {
		t.Errorf("a sub-directory root and eight toolchains: %v", err)
	}
	q := func(f func(*approval.OnboardingPresetIntent)) obEdit {
		return func(a *approval.OnboardingAction) { f(a.Preset) }
	}
	obRows(t, approval.OnboardingPresetCreate, []struct {
		name, class string
		edit        obEdit
	}{
		{"another checkout", "intent", q(func(i *approval.OnboardingPresetIntent) { i.Checkout = "/r/other" })},
		{"name grammar", "intent", q(func(i *approval.OnboardingPresetIntent) { i.Name = "Fx" })},
		{"the se-tools name", "intent", func(a *approval.OnboardingAction) { a.Preset.Name, a.Target = "se-tools", "se-tools.json" }},
		{"a 52-byte name", "intent", func(a *approval.OnboardingAction) {
			a.Preset.Name = strings.Repeat("a", 52)
			a.Target = a.Preset.Name + ".json"
		}},
		{"name is not the target's", "intent", q(func(i *approval.OnboardingPresetIntent) { i.Name = "fx-other" })},
		{"base with a space", "intent", q(func(i *approval.OnboardingPresetIntent) { i.Base = "ma in" })},
		{"short base OID", "intent", q(func(i *approval.OnboardingPresetIntent) { i.BaseOID = "abc" })},
		{"a dashed base is accepted", "", q(func(i *approval.OnboardingPresetIntent) { i.Base = "feature/x-y" })},
		{"a 65-byte remote", "intent", q(func(i *approval.OnboardingPresetIntent) { i.Remote = strings.Repeat("r", 65) })},
		{"a 64-byte remote is accepted", "", q(func(i *approval.OnboardingPresetIntent) { i.Remote = strings.Repeat("r", 64) })},
		{"remote with a slash", "intent", q(func(i *approval.OnboardingPresetIntent) { i.Remote = "a/b" })},
		{"untagged remote URL", "intent", q(func(i *approval.OnboardingPresetIntent) { i.RemoteURL = "https://x" })},
		{"unknown agent", "intent", q(func(i *approval.OnboardingPresetIntent) { i.Agent = "gemini" })},
		{"model with a space", "intent", q(func(i *approval.OnboardingPresetIntent) { i.Model = "o 3" })},
		{"unknown mode", "intent", q(func(i *approval.OnboardingPresetIntent) { i.Mode = "daemon" })},
		{"profile grammar", "intent", q(func(i *approval.OnboardingPresetIntent) { i.Profile = "Fx" })},
		{"profile without se-tools", "intent", q(func(i *approval.OnboardingPresetIntent) { i.SeTools = false })},
		{"profile without its sha", "intent", q(func(i *approval.OnboardingPresetIntent) { i.ProfileSHA = "" })},
		{"profile without started_at", "intent", q(func(i *approval.OnboardingPresetIntent) { i.HealthStartedAt = 0 })},
		{"profile without a build", "intent", q(func(i *approval.OnboardingPresetIntent) { i.HealthBuild = "b" })},
		{"no profile, a sha", "intent", q(func(i *approval.OnboardingPresetIntent) { i.Profile, i.HealthStartedAt, i.HealthBuild = "", 0, "" })},
		{"no profile, started_at", "intent", q(func(i *approval.OnboardingPresetIntent) { i.Profile, i.ProfileSHA, i.HealthBuild = "", "", "" })},
		{"no profile, a build", "intent", q(func(i *approval.OnboardingPresetIntent) { i.Profile, i.ProfileSHA, i.HealthStartedAt = "", "", 0 })},
	})
	b := obAction(approval.OnboardingPresetCreate)
	b.Preset.Profile, b.Preset.ProfileSHA, b.Preset.HealthStartedAt, b.Preset.HealthBuild, b.Preset.SeTools = "", "", 0, "", false
	b.Preset.Agent, b.Preset.Mode, b.Preset.Model, b.Preset.BaseOID = "claude", "interactive", "claude-opus-5-5", strings.Repeat("0", 64)
	if err := b.Validate(); err != nil {
		t.Errorf("a preset without a profile, claude interactive, a SHA-256 base: %v", err)
	}
	b.Preset.Name = strings.Repeat("a", 51)
	if b.Target = b.Preset.Name + ".json"; b.Validate() != nil {
		t.Errorf("a 51-byte preset name: %v", b.Validate())
	}
}

func obDecode(t *testing.T) {
	for _, kind := range []string{approval.OnboardingProfilePropose, approval.OnboardingPresetCreate} {
		c, _ := approval.CanonicalOnboardingAction(obAction(kind))
		if a, err := approval.DecodeOnboardingAction(c); err != nil || a.Validate() != nil {
			t.Fatalf("%s round trip: %v", kind, err)
		} else if back, _ := approval.CanonicalOnboardingAction(a); !bytes.Equal(back, c) {
			t.Fatalf("%s round trip changed the bytes", kind)
		}
	}
	good, _ := approval.CanonicalOnboardingAction(obAction(approval.OnboardingProfilePropose))
	sub := func(old, new string) []byte { return bytes.Replace(good, []byte(old), []byte(new), 1) }
	for _, r := range []struct {
		name string
		b    []byte
		want error
	}{
		{"canonical but over the cap", func() []byte {
			a := obAction(approval.OnboardingProfilePropose)
			a.Review = strings.Repeat("r", approval.MaxOnboardingActionBytes)
			c, _ := approval.CanonicalOnboardingAction(a)
			return c
		}(), approval.ErrOnboardingDecode},
		{"invalid UTF-8", sub(`"review":"S`, "\"review\":\"\xff"), approval.ErrOperatorUTF8},
		{"a NUL byte", sub(`"review":"S`, "\"review\":\"\x00"), approval.ErrOperatorNUL},
		{"an array", []byte(`[` + string(good) + `]`), approval.ErrOperatorShape},
		{"a repeated key", sub(`"kind":`, `"kind":"x","kind":`), approval.ErrOperatorDuplicateKey},
		{"a repeated nested key", sub(`"label":`, `"label":"x","label":`), approval.ErrOperatorDuplicateKey},
		{"trailing data", append(bytes.Clone(good), `{}`...), approval.ErrOperatorTrailing},
		{"an unknown key", sub(`"review":`, `"why":"x","review":`), approval.ErrOnboardingDecode},
		{"a type error", sub(`"dev":1`, `"dev":"1"`), approval.ErrOnboardingDecode},
		{"whitespace", sub(`"id":`, `"id": `), approval.ErrNotCanonical},
		{"reordered keys", sub(`"schema":"world/onboarding-action/v1","id":"oa-11111111111111111111111111111111"`,
			`"id":"oa-11111111111111111111111111111111","schema":"world/onboarding-action/v1"`), approval.ErrNotCanonical},
		{"a null preset", sub(`"review":`, `"preset":null,"review":`), approval.ErrNotCanonical},
		{"an escaped slash", sub(`"/w/credentials.db"`, `"\/w\/credentials.db"`), approval.ErrNotCanonical},
	} {
		if _, err := approval.DecodeOnboardingAction(r.b); !errors.Is(err, r.want) || !errors.Is(err, approval.ErrOnboardingDecode) {
			t.Errorf("decode %s: %v, want %v", r.name, err, r.want)
		}
	}
	if _, err := approval.DecodeOnboardingAction(sub(`"kind":"profile-propose"`, `"kind":"profile-activate"`)); obClass(t, err) != "kind" || errors.Is(err, approval.ErrOnboardingDecode) {
		t.Errorf("decode a profile-activate action: %v", err)
	}
	d, err := approval.OnboardingSignatureDigest(obAction(approval.OnboardingProfilePropose))
	if err != nil || d != sha256.Sum256(good) {
		t.Fatalf("signature digest %x %v", d, err)
	}
	bad := obAction(approval.OnboardingProfilePropose)
	bad.Review = ""
	if _, err := approval.OnboardingSignatureDigest(bad); obClass(t, err) != "review" {
		t.Errorf("an invalid action has a digest: %v", err)
	}
	gd, gc := [32]byte(bytes.Repeat([]byte{0x11}, 32)), [32]byte(bytes.Repeat([]byte{0x22}, 32))
	if gm, err := approval.OnboardingActionMessage(gd, gc, 0x0102030405060708); err != nil || hex.EncodeToString(gm) != "776f726c642d6f6e626f617264696e672d616374696f6e2f763100111111111111111111111111111111111111111111111111111111111111111122222222222222222222222222222222222222222222222222222222222222220102030405060708" {
		t.Errorf("message golden %x %v", gm, err)
	}
	c := [32]byte{0x6f, 0x62}
	m, err := approval.OnboardingActionMessage(d, c, 1600)
	want := append(append(append([]byte("world-onboarding-action/v1\x00"), d[:]...), c[:]...), binary.BigEndian.AppendUint64(nil, 1600)...)
	if err != nil || !bytes.Equal(m, want) || len(m) != 99 || approval.OnboardingActionMessageLen != 99 {
		t.Errorf("message %x (%d bytes) %v", m, len(m), err)
	}
	if h, err := approval.OnboardingActionMessageHash(d, c, 1600); err != nil || h != sha256.Sum256(m) {
		t.Errorf("message hash %x %v", h, err)
	}
	for name, h := range map[string]func([32]byte, [32]byte, int64) ([32]byte, error){"V4 operator": approval.OperatorActionMessageHash,
		"A3 mint": approval.MessageHash, "V3 verb": approval.VerbMessageHash} {
		if other, _ := h(d, c, 1600); other == sha256.Sum256(m) {
			t.Errorf("the onboarding challenge equals the %s challenge", name)
		}
	}
	if zm, err := approval.OnboardingActionMessage(d, c, 0); err != nil || len(zm) != 99 {
		t.Errorf("zero expiry is accepted: %d bytes, %v", len(zm), err)
	}
	if _, err := approval.OnboardingActionMessage(d, c, -1); !errors.Is(err, approval.ErrNegativeExpiry) {
		t.Errorf("negative expiry: %v", err)
	}
	if _, err := approval.OnboardingActionMessageHash(d, c, -1); !errors.Is(err, approval.ErrNegativeExpiry) {
		t.Errorf("negative expiry hash: %v", err)
	}
	x := obAction(approval.OnboardingProfilePropose)
	c0, _ := approval.CanonicalOnboardingAction(x)
	x.Review += strings.Repeat("r", approval.MaxOnboardingActionBytes-len(c0))
	cx, _ := approval.CanonicalOnboardingAction(x)
	if got, err := approval.DecodeOnboardingAction(cx); len(cx) != approval.MaxOnboardingActionBytes || err != nil || got.Review != x.Review {
		t.Errorf("decode at exactly %d canonical bytes: %v", len(cx), err)
	}
	x.Review += "r"
	cx, _ = approval.CanonicalOnboardingAction(x)
	if _, err := approval.DecodeOnboardingAction(cx); len(cx) != approval.MaxOnboardingActionBytes+1 || !errors.Is(err, approval.ErrOnboardingDecode) {
		t.Errorf("decode at %d canonical bytes: %v", len(cx), err)
	}
}
