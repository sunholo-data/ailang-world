package store

import (
	"crypto/sha256"
	"encoding/binary"
	"fmt"
	"reflect"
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
