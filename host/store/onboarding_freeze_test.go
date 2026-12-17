package store

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"errors"
	"fmt"
	"reflect"
	"strconv"
	"strings"
	"testing"

	"github.com/sunholo-data/ailang-world/host/approval"
)

type onboardingFixture struct {
	request     OnboardingRequest
	file        []byte
	envelope    []byte
	challenge   [32]byte
	inputDigest [32]byte
}

func onboardingDraftFixture(t *testing.T, c *Credentials, kind string, n int) onboardingFixture {
	t.Helper()
	key := fmt.Sprintf("%032x", n)
	tag := func(s string) string { return fmt.Sprintf("sha256:%x", sha256.Sum256([]byte(s))) }
	f := onboardingFixture{
		request: OnboardingRequest{ID: "oa-" + key, OperationID: key, Kind: kind, Store: c.lock.dbPath,
			DestinationID: approval.OnboardingFileID{Dev: 1 << 63, Ino: 1<<63 + 1},
			Input:         []byte("{\"name\":\"demo\"}\n")},
		file:      []byte("{\"name\":\"demo\",\"rendered\":true}\n"),
		challenge: sha256.Sum256([]byte("challenge-" + key)),
	}
	a := approval.OnboardingAction{
		Schema: approval.OnboardingActionSchema, ID: f.request.ID, Kind: kind, Store: f.request.Store,
		Service: approval.OnboardingService{Domain: "gui/501", Label: "dev.ailang.world", Address: "127.0.0.1:7644",
			Record: tag("record"), Plist: tag("plist"), Build: tag("build")},
		Policy: tag("policy"), Checkout: "/repo/demo",
		CheckoutChain: []approval.OnboardingFileID{{Dev: 1, Ino: 2}, {Dev: 1, Ino: 3}},
		DestinationID: f.request.DestinationID, Artifact: fmt.Sprintf("sha256:%x", sha256.Sum256(f.file)),
	}
	switch kind {
	case approval.OnboardingProfilePropose:
		f.request.Target = "demo.proposed.json"
		a.Destination, a.Review = "/config/profiles", "Save profile proposal demo"
		a.Profile = &approval.OnboardingProfileIntent{Project: "demo", Root: ".", Toolchains: []string{tag("toolchain")}}
	case approval.OnboardingPresetCreate:
		f.request.Target = "demo.json"
		a.Destination, a.Review = "/config/presets", "Create preset demo"
		a.Preset = &approval.OnboardingPresetIntent{Checkout: a.Checkout, Name: "demo", Base: "main", BaseOID: strings.Repeat("f", 40),
			Remote: "origin", RemoteURL: tag("remote"), Agent: "codex", Mode: "headless", SeTools: true, Profile: "active",
			ProfileSHA: tag("profile"), HealthStartedAt: 900, HealthBuild: a.Service.Build}
	default:
		t.Fatalf("A6 fixture %s before admission: unsupported kind", kind)
	}
	a.Target = f.request.Target
	var err error
	f.envelope, err = approval.CanonicalOnboardingAction(a)
	if err != nil {
		t.Fatalf("A6 fixture %s before admission: canonical envelope: %v", kind, err)
	}
	if decoded, err := approval.DecodeOnboardingAction(f.envelope); err != nil || !reflect.DeepEqual(decoded, a) {
		t.Fatalf("A6 fixture %s before admission: envelope round trip differs: %v", kind, err)
	}
	frame := binary.BigEndian.AppendUint32(nil, uint32(len(kind)))
	frame = binary.BigEndian.AppendUint32(append(frame, kind...), uint32(len(f.request.Target)))
	frame = binary.BigEndian.AppendUint32(append(frame, f.request.Target...), uint32(len(f.request.Input)))
	f.inputDigest = sha256.Sum256(append(frame, f.request.Input...))
	return f
}

func TestOnboardingFreeze(t *testing.T) {
	fixture := func(t *testing.T, label, kind string) (*Credentials, onboardingFixture, approval.OnboardingAction) {
		t.Helper()
		c := openTestCredentials(t)
		f := onboardingDraftFixture(t, c, kind, 1)
		a, err := approval.DecodeOnboardingAction(f.envelope)
		if err != nil {
			t.Fatalf("%s setup: decode fixture: %v", label, err)
		}
		return c, f, a
	}
	admit := func(t *testing.T, label string, c *Credentials, r OnboardingRequest) OnboardingActionRow {
		t.Helper()
		ctx := testCtx(t)
		if _, err := c.RequestOnboardingDraft(ctx, r, 1000); err != nil {
			t.Fatalf("%s setup: admit draft: %v", label, err)
		}
		row, err := c.ReadOnboardingAction(ctx, r.ID, 1001)
		if err != nil || row.ID != r.ID || row.State != "draft" || row.CreatedAt != 1000 || row.Generation != 1 || row.ExpiresAt != 1600 {
			t.Fatalf("%s setup: read draft with generation 1 and expiry 1600: %+v, %v", label, row, err)
		}
		return row
	}
	encode := func(t *testing.T, label string, a approval.OnboardingAction, valid bool) []byte {
		t.Helper()
		raw, err := approval.CanonicalOnboardingAction(a)
		if err != nil {
			t.Fatalf("%s setup: canonical encode: %v", label, err)
		}
		if valid {
			if decoded, err := approval.DecodeOnboardingAction(raw); err != nil || !reflect.DeepEqual(decoded, a) {
				t.Fatalf("%s setup: strict round trip differs: %v", label, err)
			}
		}
		return raw
	}
	t.Run("F2", func(t *testing.T) {
		for _, tc := range []struct {
			name string
			size int
			want error
		}{
			{"max", 65536, nil}, {"over", 65537, errFreezeSize}, {"empty", 0, errFreezeSize},
			{"lf", 1, errFreezeLF}, {"tag", 0, errFreezeTag},
		} {
			t.Run(tc.name, func(t *testing.T) {
				label := "F2/" + tc.name
				c, f, want := fixture(t, label, approval.OnboardingProfilePropose)
				row := admit(t, label, c, f.request)
				if tc.name == "tag" {
					f.file[0] ^= 1
				} else {
					f.file = bytes.Repeat([]byte{'x'}, tc.size)
					if tc.size > 1 {
						f.file[tc.size-1] = '\n'
					}
					want.Artifact = fmt.Sprintf("sha256:%x", sha256.Sum256(f.file))
					f.envelope = encode(t, label, want, true)
				}
				got, err := decodeOnboardingFreeze(f.envelope, f.file)
				if tc.want == nil {
					if err != nil || !reflect.DeepEqual(got, want) {
						t.Fatalf("%s: want decoded action preserved at size limit, got %+v, %v", label, got, err)
					}
					if err := matchOnboardingFreeze(got, row, false); err != nil {
						t.Fatalf("%s: want current draft match, got %v", label, err)
					}
					return
				}
				if !errors.Is(err, ErrOperatorInput) || !reflect.DeepEqual(got, approval.OnboardingAction{}) {
					t.Fatalf("%s: want zero action and %v wrapping input, got %+v, %v", label, tc.want, got, err)
				}
				for _, cause := range []error{errFreezeSize, errFreezeLF, errFreezeTag} {
					if errors.Is(err, cause) != (cause == tc.want) {
						t.Fatalf("%s: want only %v as file cause, got %v", label, tc.want, err)
					}
				}
			})
		}
	})
	t.Run("F3", func(t *testing.T) {
		for _, name := range []string{"profile-propose", "preset-create", "trailing", "shape", "id", "kind",
			"store", "device", "inode", "target", "stale", "identity-stale"} {
			t.Run(name, func(t *testing.T) {
				label, kind := "F3/"+name, approval.OnboardingProfilePropose
				if name == "preset-create" {
					kind = approval.OnboardingPresetCreate
				}
				c, f, want := fixture(t, label, kind)
				mismatch := name
				switch name {
				case "id", "identity-stale":
					want.ID, mismatch = "oa-"+strings.Repeat("2", 32), "id"
				case "store":
					want.Store += ".other"
				case "kind":
					f.request.Kind = approval.OnboardingPresetCreate
				case "device":
					f.request.DestinationID.Dev++
				case "inode":
					f.request.DestinationID.Ino++
				case "target":
					f.request.Target = "other.proposed.json"
				case "shape":
					want.Review = ""
				}
				row := admit(t, label, c, f.request)
				for _, component := range []struct{ name, envelope, draft string }{
					{"id", want.ID, row.ID}, {"kind", want.Kind, row.Kind}, {"store", want.Store, row.Store},
					{"device", strconv.FormatUint(want.DestinationID.Dev, 10), row.DestDev},
					{"inode", strconv.FormatUint(want.DestinationID.Ino, 10), row.DestIno},
					{"target", want.Target, row.Basename},
				} {
					if (component.envelope != component.draft) != (component.name == mismatch) {
						t.Fatalf("%s setup: unexpected identity comparison for %s: %q vs %q", label, component.name, component.envelope, component.draft)
					}
				}
				switch name {
				case "id", "identity-stale", "store", "shape":
					f.envelope = encode(t, label, want, name != "shape")
				case "trailing":
					f.envelope = append(f.envelope, ' ')
				}
				got, err := decodeOnboardingFreeze(f.envelope, f.file)
				var refusal *approval.OnboardingRefusalError
				switch name {
				case "trailing", "shape":
					if !errors.Is(err, ErrOperatorInput) || !reflect.DeepEqual(got, approval.OnboardingAction{}) ||
						errors.Is(err, approval.ErrOnboardingDecode) != (name == "trailing") {
						t.Fatalf("%s: want zero action and input with strict decode only for trailing, got %+v, %v", label, got, err)
					}
					if name == "shape" && (!errors.As(err, &refusal) || refusal.Class != "review") {
						t.Fatalf("%s: want typed review refusal, got %v", label, err)
					}
					return
				}
				if err != nil || !reflect.DeepEqual(got, want) {
					t.Fatalf("%s: want decoded action preserved, got %+v, %v", label, got, err)
				}
				err = matchOnboardingFreeze(got, row, name == "stale" || name == "identity-stale")
				switch name {
				case "profile-propose", "preset-create":
					if err != nil {
						t.Fatalf("%s: want current draft match, got %v", label, err)
					}
				default:
					class, cause, other := "identity", ErrOperatorInput, ErrOperatorConflict
					if name == "stale" {
						class, cause, other = "conflict", ErrOperatorConflict, ErrOperatorInput
					}
					if !errors.Is(err, cause) || errors.Is(err, other) || !errors.As(err, &refusal) || refusal.Class != class {
						t.Fatalf("%s: want typed %s refusal wrapping %v, got %v", label, class, cause, err)
					}
				}
			})
		}
	})
}
