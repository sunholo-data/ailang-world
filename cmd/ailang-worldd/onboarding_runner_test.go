package main

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"strconv"
	"testing"

	"github.com/sunholo-data/ailang-world/host/approval"
	"github.com/sunholo-data/ailang-world/host/store"
)

func TestOnboardingCatalogue(t *testing.T) {
	fx := newOnboardingPolicyFixture(t, true)
	fx.mustInstall(t)
	_ = os.Chmod(filepath.Dir(fx.env.runnerPaths().Record), 0700)
	cfgRaw, _ := json.Marshal(onboardingInstallConfig{
		Schema: onboardingConfigSchema, Roots: []onboardingRootSpec{{Name: "code", Path: fx.root.Path}},
		Go: []onboardingGoSpec{{Version: fx.pin.Version, Goroot: fx.pin.Goroot, ModCache: fx.pin.ModCache}},
	})
	installed, policyPath, err := fx.env.installOnboardingPolicy(cfgRaw)
	if err != nil {
		t.Fatal(err)
	}
	src, c := operatorStartSource{presets: fx.presets, profiles: fx.profiles, clock: fx.env.terminal.now}, fx.config
	var emptyPresets map[string]store.OperatorOnboardingCapability
	if raw := fx.env.readOperatorCatalogue(c, src); json.Unmarshal(raw, &emptyPresets) != nil ||
		emptyPresets[store.OperatorOnboardingCatalogueKey] != (store.OperatorOnboardingCapability{Kind: approval.OnboardingProfilePropose, Policy: installed.Digest}) {
		t.Fatalf("valid policy without presets did not publish _onboarding: %s", raw)
	}
	fx.env.runnerProcesses = func() ([]worldProcess, error) { return []worldProcess{{os.Getpid(), "ailang-worldd"}}, nil }
	fx.env.operatorCatalogue = func(runnerConfig) []byte { return fx.env.readOperatorCatalogue(c, src) }
	h := fx.heartbeat
	if fx.env.runnerTick(c, &h) != nil {
		t.Fatal("first runnerTick failed")
	}
	seen1, _ := runnerHeartbeat(c.Credentials, activationTestBudget)
	if fx.env.runnerTick(c, &h) != nil {
		t.Fatal("second runnerTick failed")
	}
	if seen2, err := runnerHeartbeat(c.Credentials, activationTestBudget); err != nil || seen2.CatalogueGeneration != seen1.CatalogueGeneration {
		t.Fatalf("catalogue generation drifted: %d -> %d (%v)", seen1.CatalogueGeneration, seen2.CatalogueGeneration, err)
	}
	_ = os.Chmod(policyPath, 0644)
	if got := fx.env.readOperatorCatalogue(c, src); string(got) != "{}" {
		t.Fatalf("invalid policy mode published _onboarding: %s", got)
	}

	r, rc, _, runner := operatorActivationFixtureWithRemote(t, fakeLaunchMarker, operatorStartTask, "")
	t.Cleanup(func() { _ = runner.Close() })
	r.env.domain = "gui/" + strconv.Itoa(os.Getuid())
	rPresets := filepath.Join(r.home, ".ailang-world", "presets")
	rProfiles := filepath.Join(r.home, "profiles")
	_ = os.MkdirAll(rPresets, 0700)
	_ = os.Chmod(rPresets, 0700)
	_ = os.MkdirAll(rProfiles, 0700)
	_ = os.Chmod(rProfiles, 0700)
	if entries, err := os.ReadDir(r.src.profiles); err == nil {
		for _, ent := range entries {
			if !ent.IsDir() {
				if data, err := os.ReadFile(filepath.Join(r.src.profiles, ent.Name())); err == nil {
					_ = os.WriteFile(filepath.Join(rProfiles, ent.Name()), data, 0600)
				}
			}
		}
	}
	r.src.profiles = rProfiles
	rec, _ := readServiceRecord(r.env.paths)
	plist := renderServicePlist(worldServiceLabel, r.env.paths, []string{
		r.env.paths.Binary, "serve", "--db", rec.Store, "--credentials-db", rec.Credentials,
		"--bind", rec.Address, "--workspace-root", rec.Workspace, "--exec-profiles-dir", r.src.profiles,
	}, r.home)
	rec.PlistText, rec.PlistSHA256 = plist, serviceHash([]byte(plist))
	recRaw, _ := json.Marshal(rec)
	_ = r.env.atomic(r.env.paths.Plist, []byte(plist), 0600)
	_ = r.env.atomic(r.env.paths.Record, recRaw, 0600)
	rRunnerDir := filepath.Dir(r.env.runnerPaths().Record)
	_ = os.Chmod(rRunnerDir, 0700)
	_, rRoot, rPin, _ := newOnboardingGoFixture(t, filepath.Join(r.home, "onb-rig"))
	rInst, err := r.env.installedOnboardingService()
	if err != nil {
		t.Fatal(err)
	}
	pBytes, _ := json.Marshal(onboardingPolicy{Schema: onboardingPolicySchema, Store: rInst.Credentials, Service: rInst.Service,
		ProfilesDir: r.src.profiles, ProfilesID: mustOnboardingID(t, r.src.profiles), PresetsDir: rPresets, PresetsID: mustOnboardingID(t, rPresets),
		Roots: []onboardingRoot{rRoot}, Go: []onboardingGoPin{rPin}})
	pBytes = append(pBytes, '\n')
	rPolPath := filepath.Join(rRunnerDir, onboardingPolicyFile)
	_ = os.WriteFile(rPolPath, pBytes, 0600)

	presetName, origPreset := r.action.Options.Preset, readStartFixtureFile(t, r.f.file)
	rc.FinishRemotes = []string{"origin"}
	withPreset := r.env.readOperatorCatalogue(rc, r.src)
	if _, err := (store.OperatorHeartbeat{Catalogue: withPreset}).StartReview(presetName); err != nil {
		t.Fatalf("_onboarding broke StartReview: %v", err)
	}
	var all map[string]json.RawMessage
	if json.Unmarshal(withPreset, &all) != nil || all[store.OperatorOnboardingCatalogueKey] == nil ||
		all[store.OperatorHerdrCatalogueKey] == nil || all[store.OperatorFinishCatalogueKey] == nil {
		t.Fatalf("missing _onboarding, _herdr or @finish: %s", withPreset)
	}
	capBytes, padPath := 16*approval.MaxOperatorActionBytes, filepath.Join(r.src.presets, "padding.json")
	var lp launchPreset
	_ = json.Unmarshal(origPreset, &lp)
	lp.Name = "padding"
	padRaw, _ := json.Marshal(lp)
	rc.PresetNames = []string{"padding", presetName}
	_ = os.Remove(rPolPath)
	seedStartFixtureFile(t, padPath, padRaw)
	baseSmall := r.env.readOperatorCatalogue(rc, r.src)
	seedStartFixtureFile(t, padPath, append(padRaw, bytes.Repeat([]byte(" "), capBytes-len(baseSmall)-20)...))
	_ = os.WriteFile(rPolPath, pBytes, 0600)
	all = nil
	if tight := r.env.readOperatorCatalogue(rc, r.src); json.Unmarshal(tight, &all) != nil ||
		all[store.OperatorFinishCatalogueKey] == nil || all[store.OperatorOnboardingCatalogueKey] != nil {
		t.Fatalf("_onboarding displaced @finish or overflowed: %d", len(tight))
	}
	seedStartFixtureFile(t, padPath, append(padRaw, bytes.Repeat([]byte(" "), capBytes+64)...))
	if over := r.env.readOperatorCatalogue(rc, r.src); string(over) != "{}" {
		t.Fatalf("oversize fallback leaked _onboarding: %s", over)
	}
}
