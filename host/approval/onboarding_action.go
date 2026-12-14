package approval

// Row 269 Phase 2a S2a (design_docs/planned/w-ui-profile-propose-and-presets.md §2.2): the onboarding
// action a passkey confirms, a sibling of the V4 operator action with its own schema and kinds.
// Pure: no I/O, no clock, no randomness. No production caller yet (S2b stores it, S2c serves it).

import (
	"bytes"
	"encoding/json"
	"fmt"
	"path"
	"reflect"
	"regexp"
	"strconv"
	"strings"
	"unicode/utf8"
)

var (
	sha256Tag        = regexp.MustCompile(`^sha256:[0-9a-f]{64}$`)
	launchdDomain    = regexp.MustCompile(`^(gui|user)/[0-9]{1,10}$`)
	launchdLabel     = regexp.MustCompile(`^[a-z0-9-]+(\.[a-z0-9-]+)+$`)
	loopbackAddress  = regexp.MustCompile(`^(127\.0\.0\.1|\[::1\]):([1-9][0-9]{0,4})$`)
	onboardingTarget = regexp.MustCompile(`^[a-z0-9][a-z0-9.-]{0,254}$`)
)

func cleanAbs(p string) bool { return path.IsAbs(p) && path.Clean(p) == p }

// loopback reports an IPv4 or IPv6 loopback host with a port from 1 to 65535.
func loopback(addr string) bool {
	m := loopbackAddress.FindStringSubmatch(addr)
	if m == nil {
		return false
	}
	n, err := strconv.Atoi(m[2])
	return err == nil && n <= 65535
}

// The envelope's schema and the cap on its canonical bytes.
const (
	OnboardingActionSchema   = "world/onboarding-action/v1"
	MaxOnboardingActionBytes = 128 << 10
)

// OnboardingService is the installed service identity an action pins (design §2.2).
type OnboardingService struct {
	Domain  string `json:"domain"`  // launchd domain, gui/<uid> or user/<uid>
	Label   string `json:"label"`   // launchd label
	Record  string `json:"record"`  // sha256: of the install record
	Plist   string `json:"plist"`   // sha256: of the installed plist
	Build   string `json:"build"`   // sha256: of the installed binary
	Address string `json:"address"` // the configured loopback address
}

// OnboardingFileID is a filesystem identity.
type OnboardingFileID struct {
	Dev uint64 `json:"dev"`
	Ino uint64 `json:"ino"`
}

// OnboardingAction is one onboarding action. Its canonical JSON (CanonicalOnboardingAction), in this
// field order, is what is digested, stored and signed. Exactly one intent is set, the kind's.
type OnboardingAction struct {
	Schema        string                   `json:"schema"`         // OnboardingActionSchema
	ID            string                   `json:"id"`             // ^oa-[0-9a-f]{32}$
	Kind          string                   `json:"kind"`           // profile-propose or preset-create
	Store         string                   `json:"store"`          // the served credentials store, absolute and clean
	Service       OnboardingService        `json:"service"`        // the installed service identity
	Policy        string                   `json:"policy"`         // sha256: of the raw onboarding.json
	Checkout      string                   `json:"checkout"`       // the canonical checkout path
	CheckoutChain []OnboardingFileID       `json:"checkout_chain"` // root to checkout, 1 to 64 identities
	Destination   string                   `json:"destination"`    // the profiles or presets directory
	DestinationID OnboardingFileID         `json:"destination_id"` // its identity
	Target        string                   `json:"target"`         // the basename the effect creates
	Artifact      string                   `json:"artifact"`       // sha256: of the reviewed bytes
	Profile       *OnboardingProfileIntent `json:"profile,omitempty"`
	Preset        *OnboardingPresetIntent  `json:"preset,omitempty"`
	Review        string                   `json:"review"` // the exact review text the card displays
}

// OnboardingProfileIntent is profile-propose's intent (design §2.3), in its declared order.
type OnboardingProfileIntent struct {
	Project    string   `json:"project"`
	Root       string   `json:"root"`       // the effective relative profile root
	Toolchains []string `json:"toolchains"` // selected toolchain identities, sha256:, ascending
}

// OnboardingPresetIntent is preset-create's intent (design §2.5), in its declared order.
type OnboardingPresetIntent struct {
	Checkout        string `json:"checkout"`
	Name            string `json:"name"`
	Base            string `json:"base"`
	BaseOID         string `json:"base_oid"`
	Remote          string `json:"remote"`
	RemoteURL       string `json:"remote_url"` // sha256: of the remote URL
	Agent           string `json:"agent"`
	Model           string `json:"model"`
	Mode            string `json:"mode"`
	SeTools         bool   `json:"se_tools"`
	Profile         string `json:"profile"`
	ProfileSHA      string `json:"profile_sha"`
	HealthStartedAt int64  `json:"health_started_at"`
	HealthBuild     string `json:"health_build"`
}

// CanonicalOnboardingAction is the compact JSON of a in struct field order, HTML escaping off, no
// trailing newline (CanonicalOperatorAction's settings). It does not call Validate.
func CanonicalOnboardingAction(a OnboardingAction) ([]byte, error) {
	var buf bytes.Buffer
	enc := json.NewEncoder(&buf)
	enc.SetEscapeHTML(false)
	if err := enc.Encode(a); err != nil {
		return nil, err
	}
	return bytes.TrimSuffix(buf.Bytes(), []byte("\n")), nil
}

// OnboardingRefusalError is a refused onboarding action: the law's class and the failed check.
type OnboardingRefusalError struct {
	Class string
	Err   error
}

func (e *OnboardingRefusalError) Error() string {
	return fmt.Sprintf("approval: onboarding action refused (%s): %v", e.Class, e.Err)
}

func (e *OnboardingRefusalError) Unwrap() error { return e.Err }

// onboardingJudgement records the first failure per class; facts() derives the law's facts.
type onboardingJudgement map[string]error

func (j onboardingJudgement) fail(class, format string, args ...any) {
	if _, seen := j[class]; !seen {
		j[class] = fmt.Errorf(format, args...)
	}
}

// facts holds every fact S2a4a does not check true: later checkpoints add their checks.
func (j onboardingJudgement) facts(kind string) OnboardingFacts {
	ok := func(c string) bool { _, bad := j[c]; return !bad }
	return OnboardingFacts{SchemaOK: ok("schema"), StringsOK: ok("strings"), IDOK: ok("id"), Kind: kind, BindingOK: ok("binding"),
		PathsOK: ok("paths"), ArtifactOK: ok("artifact"), IntentOK: ok("intent"), ReviewOK: ok("review"), TooLarge: !ok("size"),
		PasskeyOK: ok("format"), Admitted: ok("admission"), DigestBound: ok("digest"), LifetimeOK: ok("lifetime"),
		ApproverOK: ok("approver"), AssertionOK: ok("assertion"), CounterOK: ok("counter"),
		IdentityCurrent: ok("identity"), ConflictFree: ok("conflict")}
}

// verdict is the law's class over j, or nil. Go never decides precedence.
func (j onboardingJudgement) verdict(kind string) error {
	if c := OnboardingActionRefusal(j.facts(kind)); c != "" {
		why := j[c]
		if c == "kind" {
			why = fmt.Errorf("kind is %q, want %s or %s", kind, OnboardingProfilePropose, OnboardingPresetCreate)
		}
		return &OnboardingRefusalError{Class: c, Err: why}
	}
	return nil
}

// Validate refuses an action the daemon or the runner must never act on, with the law's class.
func (a OnboardingAction) Validate() error {
	j := onboardingJudgement{}
	a.shape(j)
	return j.verdict(a.Kind)
}

// shape records every common check independently: the law, not this order, decides precedence.
func (a OnboardingAction) shape(j onboardingJudgement) {
	if a.Schema != OnboardingActionSchema {
		j.fail("schema", "schema is %q, want %q", a.Schema, OnboardingActionSchema)
	}
	// The intents are pointers, which stringLeaves does not descend: walk them explicitly.
	leaves := func(v any, prefix string) {
		_ = stringLeaves(reflect.ValueOf(v), prefix, func(p, s string) error {
			if !utf8.ValidString(s) {
				j.fail("strings", "%s is not valid UTF-8", p)
			}
			for _, r := range s {
				if r < 0x20 || r == 0x7f { // a control character; only the review text may hold a line feed
					if r != '\n' || p != "review" {
						j.fail("strings", "%s holds the control character %U", p, r)
					}
				}
			}
			return nil
		})
	}
	leaves(a, "")
	if a.Profile != nil {
		leaves(*a.Profile, "profile")
	}
	if a.Preset != nil {
		leaves(*a.Preset, "preset")
	}
	if !operatorActionIDPattern.MatchString(a.ID) {
		j.fail("id", "id %q does not match %s", a.ID, operatorActionIDPattern)
	}
	if a.Kind == OnboardingProfilePropose && (a.Profile == nil || a.Preset != nil) ||
		a.Kind == OnboardingPresetCreate && (a.Preset == nil || a.Profile != nil) {
		j.fail("intent", "a %s action carries exactly its own intent", a.Kind)
	}
	// Binding, paths and artifact follow the intent check here though the law puts them before it:
	// the Go order differs from the law order on purpose, so the precedence rows can witness that
	// Go never decides (a return after the first failing check would be observable).
	s := a.Service
	switch {
	case !cleanAbs(a.Store):
		j.fail("binding", "store %q is not absolute and clean", a.Store)
	case !launchdDomain.MatchString(s.Domain) || !launchdLabel.MatchString(s.Label):
		j.fail("binding", "service domain %q or label %q", s.Domain, s.Label)
	case !sha256Tag.MatchString(s.Record) || !sha256Tag.MatchString(s.Plist) || !sha256Tag.MatchString(s.Build):
		j.fail("binding", "service record, plist and build are sha256: digests")
	case !loopback(s.Address):
		j.fail("binding", "service address %q is not a loopback host:port", s.Address)
	case !sha256Tag.MatchString(a.Policy):
		j.fail("binding", "policy %q is not a sha256: digest", a.Policy)
	}
	switch {
	case !cleanAbs(a.Checkout) || a.Checkout == "/":
		j.fail("paths", "checkout %q is not an absolute, clean directory below /", a.Checkout)
	case len(a.CheckoutChain) < 1 || len(a.CheckoutChain) > 64:
		j.fail("paths", "checkout_chain has %d identities, want 1 to 64", len(a.CheckoutChain))
	case !cleanAbs(a.Destination) || a.Destination == "/":
		j.fail("paths", "destination %q is not an absolute, clean directory below /", a.Destination)
	case a.DestinationID.Ino == 0:
		j.fail("paths", "destination_id has no inode")
	case !onboardingTarget.MatchString(a.Target) || strings.Contains(a.Target, ".."):
		j.fail("paths", "target %q is not a plain basename", a.Target)
	case a.Kind == OnboardingProfilePropose && !strings.HasSuffix(a.Target, ".proposed.json"),
		a.Kind == OnboardingPresetCreate && (!strings.HasSuffix(a.Target, ".json") || strings.HasSuffix(a.Target, ".proposed.json")):
		j.fail("paths", "target %q is not a %s file name", a.Target, a.Kind)
	}
	for i, id := range a.CheckoutChain {
		if id.Ino == 0 {
			j.fail("paths", "checkout_chain[%d] has no inode", i)
		}
	}
	if !sha256Tag.MatchString(a.Artifact) {
		j.fail("artifact", "artifact %q is not a sha256: digest", a.Artifact)
	}
	if a.Review == "" {
		j.fail("review", "review is empty")
	}
	if c, err := CanonicalOnboardingAction(a); err != nil || len(c) > MaxOnboardingActionBytes {
		j.fail("size", "canonical action is %d bytes, at most %d", len(c), MaxOnboardingActionBytes)
	}
}
