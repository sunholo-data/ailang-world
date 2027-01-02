package main

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
)

func TestOnboardingFixtureInstall(t *testing.T) {
	fx := newOnboardingPolicyFixture(t, true)
	fx.mustInstall(t)
	runnerDir := filepath.Dir(fx.env.runnerPaths().Record)
	_ = os.Chmod(runnerDir, 0700)
	aliasRoot := filepath.Join(fx.home, "root-alias")
	_ = os.Symlink(fx.root.Path, aliasRoot)
	cfg := onboardingInstallConfig{
		Schema: onboardingConfigSchema,
		Roots:  []onboardingRootSpec{{Name: "code", Path: aliasRoot}},
		Go:     []onboardingGoSpec{{Version: fx.pin.Version, Goroot: fx.pin.Goroot, ModCache: fx.pin.ModCache}},
	}
	cfgRaw, _ := json.Marshal(cfg)
	installed, path, err := fx.env.installOnboardingPolicy(cfgRaw)
	wantPath := filepath.Join(runnerDir, "onboarding.json")
	if err != nil || path != wantPath {
		t.Fatalf("first install: path=%q err=%v", path, err)
	}
	st, err := os.Lstat(wantPath)
	firstBytes, rerr := os.ReadFile(wantPath)
	if err != nil || !st.Mode().IsRegular() || st.Mode().Perm() != 0600 || rerr != nil || len(firstBytes) == 0 ||
		firstBytes[len(firstBytes)-1] != '\n' || serviceHash(firstBytes) != installed.Digest {
		t.Fatalf("mode/bytes invalid: st=%v err=%v", st, err)
	}
	if installed.Roots[0].Path != fx.root.Path || installed.Roots[0].ID != fx.root.ID || installed.ProfilesDir != fx.profiles || installed.PresetsDir != fx.presets {
		t.Fatalf("canonical capture mismatch: %+v", installed)
	}
	if readBack, err := fx.env.readInstalledOnboardingPolicy(true); err != nil || readBack.Digest != installed.Digest {
		t.Fatalf("readback failed: %+v, err=%v", readBack, err)
	}
	firstID := mustOnboardingID(t, wantPath)
	if _, _, err := fx.env.installOnboardingPolicy(append(bytes.TrimSuffix(cfgRaw, []byte("}")), []byte(`,"profiles_dir":"/tmp/evil"}`)...)); err == nil {
		t.Fatal("supplied profiles_dir destination accepted")
	}
	for _, tc := range []struct {
		name  string
		setup func() func()
		input []byte
	}{
		{"loaded-runner", func() func() { fx.ctl.loaded = true; return func() { fx.ctl.loaded = false } }, cfgRaw},
		{"loose-runner-dir", func() func() { _ = os.Chmod(runnerDir, 0755); return func() { _ = os.Chmod(runnerDir, 0700) } }, cfgRaw},
		{"shadowed-root-path", func() func() { return func() {} },
			bytes.Replace(cfgRaw, []byte(`"path":`), []byte(`"path":"relative","PATH":`), 1)},
		{"empty-roots", func() func() { return func() {} }, []byte(`{"schema":"world/onboarding-config/v1","roots":[],"go":[]}`)},
		{"symlink-target", func() func() {
			bak := wantPath + ".bak"
			_ = os.Rename(wantPath, bak)
			_ = os.Symlink(filepath.Join(fx.home, "elsewhere"), wantPath)
			return func() { _ = os.Remove(wantPath); _ = os.Rename(bak, wantPath) }
		}, cfgRaw},
	} {
		restore := tc.setup()
		_, _, err := fx.env.installOnboardingPolicy(tc.input)
		restore()
		afterBytes, rerr := os.ReadFile(wantPath)
		if err == nil || rerr != nil || !bytes.Equal(afterBytes, firstBytes) || mustOnboardingID(t, wantPath) != firstID {
			t.Fatalf("%s failed to refuse or preserve onboarding.json (err=%v)", tc.name, err)
		}
	}
	_ = os.Chmod(wantPath, 0644)
	if _, err := fx.env.readInstalledOnboardingPolicy(true); err == nil {
		t.Fatal("0644 onboarding.json accepted")
	}
	_ = os.Chmod(wantPath, 0600)
	secondRoot := filepath.Join(fx.home, "rig", "more-repos")
	_ = os.MkdirAll(secondRoot, 0700)
	cfg2Raw, _ := json.Marshal(onboardingInstallConfig{
		Schema: onboardingConfigSchema,
		Roots:  []onboardingRootSpec{{Name: "code", Path: fx.root.Path}, {Name: "more", Path: secondRoot}},
		Go:     cfg.Go,
	})
	replaced, _, err := fx.env.installOnboardingPolicy(cfg2Raw)
	if st2, sErr := os.Lstat(wantPath); err != nil || len(replaced.Roots) != 2 || replaced.Digest == installed.Digest || sErr != nil || st2.Mode().Perm() != 0600 {
		t.Fatalf("atomic replace failed: %+v, err=%v", replaced, err)
	}
}
