package approval

// Row 269 Phase 2a S2a (design_docs/planned/w-ui-profile-propose-and-presets.md §2.2): the onboarding
// action a passkey confirms, a sibling of the V4 operator action with its own schema and kinds.
// Pure: no I/O, no clock, no randomness. No production caller yet (S2b stores it, S2c serves it).

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"encoding/json"
	"errors"
	"fmt"
	"path"
	"reflect"
	"regexp"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"
)

var (
	sha256Tag        = regexp.MustCompile(`^sha256:[0-9a-f]{64}$`)
	launchdDomain    = regexp.MustCompile(`^(gui|user)/[0-9]{1,10}$`)
	launchdLabel     = regexp.MustCompile(`^[a-z0-9-]+(\.[a-z0-9-]+)+$`)
	loopbackAddress  = regexp.MustCompile(`^(127\.0\.0\.1|\[::1\]):([1-9][0-9]{0,4})$`)
	onboardingTarget = regexp.MustCompile(`^[a-z0-9][a-z0-9.-]{0,254}$`)
	gitRef           = regexp.MustCompile(`^[A-Za-z0-9._/-]{1,255}$`)
	gitOID           = regexp.MustCompile(`^([0-9a-f]{40}|[0-9a-f]{64})$`)
	gitRemote        = regexp.MustCompile(`^[A-Za-z0-9._-]{1,64}$`)
	agentModel       = regexp.MustCompile(`^[A-Za-z0-9._:/-]{0,128}$`)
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

// The envelope's schema and canonical cap, and the message a passkey signs: prefix, NUL, the
// envelope's SHA-256, the challenge, the expiry (uint64 big-endian).
const (
	OnboardingActionSchema     = "world/onboarding-action/v1"
	MaxOnboardingActionBytes   = 128 << 10
	OnboardingActionPrefix     = "world-onboarding-action/v1"
	OnboardingActionMessageLen = len(OnboardingActionPrefix) + 1 + 32 + 32 + 8
)

// OnboardingActionLifetime is the longest a confirmation request may live (ExpiresAt − CreatedAt).
const OnboardingActionLifetime = 10 * time.Minute

// ErrOnboardingDecode wraps every refusal of DecodeOnboardingAction before Validate.
var ErrOnboardingDecode = errors.New("approval: onboarding action is not strict canonical JSON")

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

// facts holds every fact S2a4b does not check true: later checkpoints add their checks.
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
	switch { // the intent the action carries; a second one is already refused above
	case a.Profile != nil:
		a.Profile.check(j, a.Target)
	case a.Preset != nil:
		a.Preset.check(j, a.Target, a.Checkout)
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

// check is profile-propose's intent rule: the exec project grammar, the target it names, a clean
// relative root and 1 to 8 ascending toolchain identities.
func (p OnboardingProfileIntent) check(j onboardingJudgement, target string) {
	switch {
	case !episodePattern.MatchString(p.Project) || target != p.Project+".proposed.json":
		j.fail("intent", "profile.project %q does not name target %q", p.Project, target)
	case path.IsAbs(p.Root) || path.Clean(p.Root) != p.Root || p.Root == ".." || strings.HasPrefix(p.Root, "../"):
		j.fail("intent", "profile.root %q is not a clean relative root", p.Root)
	case len(p.Toolchains) < 1 || len(p.Toolchains) > 8:
		j.fail("intent", "profile.toolchains has %d identities, want 1 to 8", len(p.Toolchains))
	}
	for i, t := range p.Toolchains {
		if !sha256Tag.MatchString(t) || i > 0 && p.Toolchains[i-1] >= t {
			j.fail("intent", "profile.toolchains[%d] is not an ascending sha256: identity", i)
		}
	}
}

// check is preset-create's intent rule (design §2.5): the action's checkout, a launch preset name
// naming the target, Git facts, a catalogue agent and mode, and a profile pin only with se-tools.
func (p OnboardingPresetIntent) check(j onboardingJudgement, target, checkout string) {
	pinned := p.Profile != ""
	switch {
	case p.Checkout != checkout:
		j.fail("intent", "preset.checkout %q is not the action's %q", p.Checkout, checkout)
	case p.Name == "se-tools" || len(p.Name) > operatorPresetMax || !episodePattern.MatchString(p.Name) || target != p.Name+".json":
		j.fail("intent", "preset.name %q does not name target %q", p.Name, target)
	case !gitRef.MatchString(p.Base) || !gitOID.MatchString(p.BaseOID) || !gitRemote.MatchString(p.Remote) || !sha256Tag.MatchString(p.RemoteURL):
		j.fail("intent", "preset base, base_oid, remote or remote_url is malformed")
	case p.Agent != "codex" && p.Agent != "agy" && p.Agent != "claude" && p.Agent != "oma" && p.Agent != "motoko", !agentModel.MatchString(p.Model),
		p.Mode != "headless" && p.Mode != "interactive":
		j.fail("intent", "preset agent %q, model %q or mode %q", p.Agent, p.Model, p.Mode)
	case pinned && (!episodePattern.MatchString(p.Profile) || !p.SeTools || !sha256Tag.MatchString(p.ProfileSHA) ||
		p.HealthStartedAt <= 0 || !sha256Tag.MatchString(p.HealthBuild)):
		j.fail("intent", "preset profile %q needs se_tools, its raw sha256 and the health pin", p.Profile)
	case !pinned && (p.ProfileSHA != "" || p.HealthStartedAt != 0 || p.HealthBuild != ""):
		j.fail("intent", "a preset without a profile carries no profile or health pin")
	}
}

// DecodeOnboardingAction is the strict inverse of CanonicalOnboardingAction: over-limit input,
// invalid UTF-8, NUL, a non-object, a repeated key, trailing data, an unknown key, a type error and
// bytes that do not re-encode identically are refused (ErrOnboardingDecode), then Validate.
func DecodeOnboardingAction(b []byte) (OnboardingAction, error) {
	refuse := func(err error) (OnboardingAction, error) {
		return OnboardingAction{}, fmt.Errorf("%w: %w", ErrOnboardingDecode, err)
	}
	switch {
	case len(b) > MaxOnboardingActionBytes:
		return refuse(fmt.Errorf("%d bytes, at most %d", len(b), MaxOnboardingActionBytes))
	case !utf8.Valid(b):
		return refuse(ErrOperatorUTF8)
	case bytes.IndexByte(b, 0) >= 0:
		return refuse(ErrOperatorNUL)
	}
	if err := strictObject(b); err != nil {
		return refuse(err)
	}
	dec := json.NewDecoder(bytes.NewReader(b))
	dec.DisallowUnknownFields()
	var a OnboardingAction
	if err := dec.Decode(&a); err != nil {
		return refuse(err)
	}
	if c, err := CanonicalOnboardingAction(a); err != nil || !bytes.Equal(c, b) {
		return refuse(ErrNotCanonical)
	}
	return a, a.Validate()
}

// OnboardingSignatureDigest is the SHA-256 of a's canonical bytes, the digest the message signs.
func OnboardingSignatureDigest(a OnboardingAction) ([32]byte, error) {
	if err := a.Validate(); err != nil {
		return [32]byte{}, err
	}
	c, err := CanonicalOnboardingAction(a)
	if err != nil {
		return [32]byte{}, err
	}
	return sha256.Sum256(c), nil
}

// OnboardingActionMessage is the 99-byte message a confirmation signs (design §2.2).
func OnboardingActionMessage(digest, challenge [32]byte, expiry int64) ([]byte, error) {
	if expiry < 0 {
		return nil, ErrNegativeExpiry
	}
	m := make([]byte, 0, OnboardingActionMessageLen)
	m = append(append(append(append(m, OnboardingActionPrefix...), 0), digest[:]...), challenge[:]...)
	return binary.BigEndian.AppendUint64(m, uint64(expiry)), nil
}

// OnboardingActionMessageHash is the SHA-256 of OnboardingActionMessage: the passkey's challenge,
// which the browser sends base64url-encoded without padding.
func OnboardingActionMessageHash(digest, challenge [32]byte, expiry int64) ([32]byte, error) {
	m, err := OnboardingActionMessage(digest, challenge, expiry)
	if err != nil {
		return [32]byte{}, err
	}
	return sha256.Sum256(m), nil
}
