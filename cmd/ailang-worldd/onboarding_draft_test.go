package main

import (
	"bytes"
	"crypto/sha256"
	"database/sql"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"github.com/sunholo-data/ailang-world/host/approval"
	"github.com/sunholo-data/ailang-world/host/broker"
	"github.com/sunholo-data/ailang-world/host/daemon"
	"github.com/sunholo-data/ailang-world/host/store"
)

func testOnboardingDraftRow(id, opID, kind, storePath string, dest approval.OnboardingFileID, target string, input []byte) store.OnboardingActionRow {
	sum := onboardingInputDigest(kind, target, input)
	return store.OnboardingActionRow{
		ID: id, OperationID: opID, Kind: kind, Store: storePath,
		DestDev: strconv.FormatUint(dest.Dev, 10), DestIno: strconv.FormatUint(dest.Ino, 10),
		Basename: target, Input: input, InputDigest: sum[:], CreatedAt: 1000, ExpiresAt: 1600, Generation: 1, State: "draft",
	}
}

func TestOnboardingDraft(t *testing.T) {
	example := &broker.ExecProfile{
		Project:   "demo",
		Root:      ".",
		Digest:    "sha256:" + strings.Repeat("a", 64),
		Probe:     broker.ExecProfileCommand{ExecCommand: broker.ExecCommand{Argv: []string{"go", "version"}}},
		ReadRoots: []string{"/opt/go", "/rig/modcache"},
		Commands: map[string]broker.ExecProfileCommand{
			"gofmt-l": {ExecCommand: broker.ExecCommand{Argv: []string{"gofmt", "-l"}}},
			"go-test": {ExecCommand: broker.ExecCommand{Argv: []string{"go", "test", "-count=1"}}},
		},
		Protected: []string{".github/**"},
		DenyRead:  []string{"secrets/**"},
	}
	wantRender := strings.Join([]string{
		"Propose exec profile demo (inert until attended terminal activation)", "checkout: /rig/src/demo",
		"marker: go.mod (sha256:" + strings.Repeat("b", 64) + ")", "target: /rig/profiles/demo.proposed.json",
		"artifact: sha256:" + strings.Repeat("a", 64), "probe: go version",
		"commands:", "  go-test: go test -count=1", "  gofmt-l: gofmt -l",
		"read_roots:", "  /opt/go", "  /rig/modcache", "protected:", "  .github/**", "deny_read:", "  secrets/**",
	}, "\n")
	if got := renderOnboardingProfileReview("/rig/src/demo", "sha256:"+strings.Repeat("b", 64), "/rig/profiles", "demo.proposed.json", example); got != wantRender {
		t.Fatalf("pinned review mismatch:\ngot:\n%s\nwant:\n%s", got, wantRender)
	}

	fx := newOnboardingPolicyFixture(t, true)
	fx.mustInstall(t)
	_ = os.Chmod(filepath.Dir(fx.env.runnerPaths().Record), 0700)
	invocations := filepath.Join(t.TempDir(), "invoked")
	for _, exe := range []string{"go", "gofmt"} {
		writeExe(t, filepath.Join(fx.pin.Goroot, "bin", exe), "echo invoked >> '"+invocations+"'\nexit 99\n")
	}
	var err error
	if fx.pin, err = captureOnboardingGoPin(fx.pin.Goroot, fx.pin.ModCache, fx.pin.Version); err != nil {
		t.Fatal(err)
	}
	cfgRaw, _ := json.Marshal(onboardingInstallConfig{Schema: onboardingConfigSchema, Roots: []onboardingRootSpec{{Name: "code", Path: fx.root.Path}}, Go: []onboardingGoSpec{{Version: fx.pin.Version, Goroot: fx.pin.Goroot, ModCache: fx.pin.ModCache}}})
	if _, _, err := fx.env.installOnboardingPolicy(cfgRaw); err != nil {
		t.Fatal(err)
	}
	pol, err := fx.env.readInstalledOnboardingPolicy(true)
	if err != nil {
		t.Fatal(err)
	}
	baseRow := testOnboardingDraftRow("oa-"+strings.Repeat("1", 32), strings.Repeat("2", 32), approval.OnboardingProfilePropose, pol.Store, pol.ProfilesID, "myapp.proposed.json", []byte(`{"checkout":"`+fx.repo+`","project":"myapp"}`))
	prepared, err := buildOnboardingProfileDraft(baseRow, pol)
	if err != nil {
		t.Fatalf("valid draft failed: %v", err)
	}
	if _, sErr := os.Stat(invocations); !errors.Is(sErr, os.ErrNotExist) {
		t.Fatal("draft builder invoked toolchain binary")
	}
	if wantS1, err := previewGoProposal(newPreviewCheck(), fx.repo, "myapp", pinnedGo{fx.pin.Goroot, fx.pin.ModCache, fx.pin.Version}); err != nil || !bytes.Equal(prepared.File, wantS1) || !bytes.HasSuffix(prepared.File, []byte("\n")) {
		t.Fatalf("draft bytes differ from S1 preview (err=%v)", err)
	}
	if prepared.Action.Profile == nil || prepared.Action.Profile.Root != "." || len(prepared.Action.Profile.Toolchains) != 1 || prepared.Action.Profile.Toolchains[0] != fx.pin.Digest || !strings.Contains(prepared.Action.Review, prepared.MarkerSHA) {
		t.Fatalf("pinned action fields incomplete: %+v", prepared.Action)
	}

	sum := sha256.Sum256(prepared.Canonical)
	frozen := baseRow
	frozen.State, frozen.Envelope, frozen.Digest, frozen.Artifact = "claimed", sql.Null[[]byte]{V: prepared.Canonical, Valid: true}, sql.Null[[]byte]{V: sum[:], Valid: true}, sql.Null[[]byte]{V: prepared.File, Valid: true}
	if err := recheckOnboardingProfileDraft(frozen, pol); err != nil {
		t.Fatalf("clean recheck failed: %v", err)
	}
	gomodPath := filepath.Join(fx.repo, "go.mod")
	origGomod, _ := os.ReadFile(gomodPath)
	_ = os.WriteFile(gomodPath, append(append([]byte(nil), origGomod...), []byte("// drift\n")...), 0600)
	if recheckOnboardingProfileDraft(frozen, pol) == nil {
		t.Fatal("marker comment drift accepted")
	}
	_ = os.WriteFile(gomodPath, origGomod, 0600)

	mustRefuse := func(name string, r store.OnboardingActionRow, p onboardingValidatedPolicy) {
		t.Helper()
		var ref *onboardingDraftRefusal
		if _, err := buildOnboardingProfileDraft(r, p); !errors.As(err, &ref) {
			t.Fatalf("%s: got %v, want *onboardingDraftRefusal", name, err)
		}
	}
	mustRefuse("bad-project", testOnboardingDraftRow(baseRow.ID, baseRow.OperationID, baseRow.Kind, pol.Store, pol.ProfilesID, "Bad_Proj.proposed.json", []byte(`{"checkout":"`+fx.repo+`","project":"Bad_Proj"}`)), pol)
	badTarget := baseRow
	badTarget.Basename = "other.proposed.json"
	mustRefuse("bad-target", badTarget, pol)
	dupKey := baseRow
	dupKey.Input = []byte(`{"checkout":"` + fx.repo + `","project":"myapp","project":"myapp"}`)
	mustRefuse("dup-key", dupKey, pol)
	for _, collide := range []string{"myapp.proposed.json", "myapp.json", "MYAPP.JSON", "MyApp.Proposed.Json"} {
		p := filepath.Join(fx.profiles, collide)
		_ = os.Symlink("/nonexistent", p)
		mustRefuse("collision-"+collide, baseRow, pol)
		_ = os.Remove(p)
	}
	loadedPol := pol
	loadedPol.Health.ExecProfiles = []daemon.HealthExecProfile{{Project: "myapp", Digest: prepared.Action.Artifact, File: "myapp.json"}}
	mustRefuse("health-loaded", baseRow, loadedPol)
	exclPol := pol
	exclPol.Health.ExecProfilesExcluded = []daemon.HealthExecExclusion{{File: "MYAPP.JSON", Reason: "probe failed"}}
	mustRefuse("health-excluded", baseRow, exclPol)
	driftPol := pol
	driftPol.Go = append([]onboardingGoPin(nil), pol.Go...)
	driftPol.Go[0].VersionSHA256 = serviceHash([]byte("tampered"))
	mustRefuse("tool-drift", baseRow, driftPol)
}
