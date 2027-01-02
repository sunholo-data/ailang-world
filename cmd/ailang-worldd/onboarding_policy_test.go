package main

import (
	"bytes"
	"encoding/json"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"github.com/sunholo-data/ailang-world/host/approval"
)

func init() {
	onboardingPathSubtests = append(onboardingPathSubtests, struct {
		name string
		fn   func(*testing.T)
	}{"policy", testOnboardingPathsPolicy})
}

type onboardingPolicyFixture struct {
	*operatorServiceFixture
	sandbox, profiles, presets, repo string
	root                             onboardingRoot
	pin                              onboardingGoPin
	policy                           onboardingPolicy
}

func newOnboardingPolicyFixture(t *testing.T, explicitProfiles bool) *onboardingPolicyFixture {
	t.Helper()
	sf := newServiceFixture(t)
	sf.env.domain = "gui/" + strconv.Itoa(os.Getuid())
	sandbox, presets := filepath.Join(sf.home, "sandbox"), filepath.Join(sf.home, ".ailang-world", "presets")
	profiles := filepath.Join(sf.home, ".ailang-world-exec", "profiles")
	if explicitProfiles {
		profiles = filepath.Join(sf.home, "custom-profiles")
	}
	for _, d := range []string{sandbox, profiles, presets} {
		_ = os.MkdirAll(d, 0700)
	}
	sf.args = append(sf.args, "--exec-sandbox", sandbox)
	if explicitProfiles {
		sf.args = append(sf.args, "--exec-profiles-dir", profiles)
	}
	of := operatorServiceFrom(t, sf)
	repo, root, pin, _ := newOnboardingGoFixture(t, filepath.Join(sf.home, "rig"))
	inst, err := of.env.installedOnboardingService()
	if err != nil {
		t.Fatal(err)
	}
	pol := onboardingPolicy{Schema: onboardingPolicySchema, Store: inst.Credentials, Service: inst.Service,
		ProfilesDir: profiles, ProfilesID: mustOnboardingID(t, profiles), PresetsDir: presets, PresetsID: mustOnboardingID(t, presets),
		Roots: []onboardingRoot{root}, Go: []onboardingGoPin{pin}}
	return &onboardingPolicyFixture{operatorServiceFixture: of, sandbox: sandbox, profiles: profiles, presets: presets, repo: repo, root: root, pin: pin, policy: pol}
}

func testOnboardingPathsPolicy(t *testing.T) {
	for _, explicit := range []bool{false, true} {
		fx := newOnboardingPolicyFixture(t, explicit)
		raw, _ := json.Marshal(fx.policy)
		got, err := fx.env.validateOnboardingPolicy(raw, true)
		if err != nil || got.Digest != serviceHash(raw) || got.ProfilesDir != fx.profiles || got.PresetsDir != fx.presets {
			t.Fatalf("explicit=%t valid policy failed: %+v, err=%v", explicit, got, err)
		}
	}
	if _, err := operatorService(t).env.installedOnboardingService(); err == nil {
		t.Fatal("service without profiles dir admitted")
	}
	fx := newOnboardingPolicyFixture(t, true)
	mustRefuseBytes := func(name string, raw []byte) {
		t.Helper()
		if _, err := fx.env.validateOnboardingPolicy(raw, true); err == nil {
			t.Fatalf("%s accepted", name)
		}
	}
	baseRaw, _ := json.Marshal(fx.policy)
	mustRefuseBytes("empty", nil)
	mustRefuseBytes("trailing", append(append([]byte(nil), baseRaw...), 'x'))
	mustRefuseBytes("unknown-key", append(bytes.TrimSuffix(baseRaw, []byte("}")), []byte(`,"extra":1}`)...))
	mustRefuseBytes("dup-key", bytes.Replace(baseRaw, []byte(`"schema":"world/onboarding-policy/v1"`), []byte(`"schema":"bad","schema":"world/onboarding-policy/v1"`), 1))
	mustRefuseBytes("oversize", append(append([]byte(nil), baseRaw...), bytes.Repeat([]byte(" "), onboardingPolicyMaxBytes)...))

	mustRefuseMut := func(name string, mut func(*onboardingPolicy)) {
		t.Helper()
		cp := fx.policy
		cp.Roots = append([]onboardingRoot(nil), fx.policy.Roots...)
		cp.Go = append([]onboardingGoPin(nil), fx.policy.Go...)
		mut(&cp)
		raw, _ := json.Marshal(cp)
		mustRefuseBytes(name, raw)
	}
	mustRefuseMut("bad-schema", func(p *onboardingPolicy) { p.Schema = "world/onboarding-policy/v0" })
	mustRefuseMut("empty-roots", func(p *onboardingPolicy) { p.Roots = nil })
	mustRefuseMut("empty-go", func(p *onboardingPolicy) { p.Go = nil })
	mustRefuseMut("dup-root-name", func(p *onboardingPolicy) { p.Roots = append(p.Roots, p.Roots[0]) })
	mustRefuseMut("overlap-roots", func(p *onboardingPolicy) {
		p.Roots = append(p.Roots, onboardingRoot{Name: "nested", Path: fx.repo, ID: mustOnboardingID(t, fx.repo)})
	})
	mustRefuseMut("case-overlap", func(p *onboardingPolicy) {
		p.Roots = []onboardingRoot{{Name: "alias", Path: filepath.Join(filepath.Dir(fx.profiles), strings.ToUpper(filepath.Base(fx.profiles))), ID: p.ProfilesID}}
	})
	r, _ := readServiceRecord(fx.env.paths)
	for name, area := range map[string]string{
		"workspace": r.Workspace, "state": filepath.Dir(r.Store), "worktrees": filepath.Join(filepath.Dir(r.Store), "worktrees"),
		"exec-cache": filepath.Join(filepath.Dir(r.Store), "exec-cache"), "profiles": fx.profiles, "presets": fx.presets, "service": filepath.Dir(fx.env.paths.Record),
	} {
		_ = os.MkdirAll(area, 0700)
		id := mustOnboardingID(t, area)
		mustRefuseMut("overlap-"+name, func(p *onboardingPolicy) { p.Roots = []onboardingRoot{{Name: "bad", Path: area, ID: id}} })
	}
	mustRefuseMut("dest-overlap", func(p *onboardingPolicy) { p.ProfilesDir, p.ProfilesID = p.PresetsDir, p.PresetsID })
	mustRefuseMut("store-drift", func(p *onboardingPolicy) { p.Store = filepath.Join(fx.home, "other.db") })
	mustRefuseMut("svc-domain", func(p *onboardingPolicy) { p.Service.Domain = "user/999999" })
	mustRefuseMut("svc-label", func(p *onboardingPolicy) { p.Service.Label = "com.other.job" })
	mustRefuseMut("svc-record", func(p *onboardingPolicy) { p.Service.Record = serviceHash([]byte("x")) })
	mustRefuseMut("svc-plist", func(p *onboardingPolicy) { p.Service.Plist = serviceHash([]byte("x")) })
	mustRefuseMut("svc-build", func(p *onboardingPolicy) { p.Service.Build = serviceHash([]byte("x")) })
	mustRefuseMut("svc-addr", func(p *onboardingPolicy) { p.Service.Address = "127.0.0.1:9999" })
	mustRefuseMut("profiles-ino", func(p *onboardingPolicy) { p.ProfilesID.Ino++ })
	mustRefuseMut("presets-ino", func(p *onboardingPolicy) { p.PresetsID.Ino++ })
	mustRefuseMut("root-ino", func(p *onboardingPolicy) { p.Roots[0].ID.Ino++ })
	mustRefuseMut("go-ino", func(p *onboardingPolicy) { p.Go[0].GorootID.Ino++; p.Go[0].Digest = p.Go[0].CatalogueDigest() })

	parent := filepath.Dir(fx.root.Path)
	_ = os.Chmod(parent, 0777)
	mustRefuseBytes("writable-parent", baseRaw)
	_ = os.Chmod(parent, 0700)

	if _, err := fx.env.validateOnboardingPolicyWith(baseRaw, true, func(p string) (*os.File, approval.OnboardingFileID, error) {
		if p == fx.profiles {
			return nil, approval.OnboardingFileID{}, os.ErrInvalid
		}
		return openOnboardingDirExact(p)
	}); err == nil {
		t.Fatal("destination alias accepted")
	}
	origClient := fx.env.client
	fx.env.client = &http.Client{Transport: serviceTransport(func(*http.Request) (*http.Response, error) {
		return &http.Response{StatusCode: 302, Header: http.Header{"Location": []string{"http://127.0.0.1:7644/v1/health"}}, Body: io.NopCloser(strings.NewReader(""))}, nil
	})}
	mustRefuseBytes("redirected-health", baseRaw)
	fx.env.client = &http.Client{Transport: serviceTransport(func(*http.Request) (*http.Response, error) {
		return &http.Response{StatusCode: 200, Body: io.NopCloser(strings.NewReader(`{"status":"ok"`)), Header: make(http.Header)}, nil
	})}
	mustRefuseBytes("truncated-health", baseRaw)
	fx.env.client = origClient
}

func TestStrictOnboardingJSONFieldNames(t *testing.T) {
	for _, raw := range []string{
		`{"schema":"bad","\u017fchema":"good"}`,
		`{"service":{"Address":"localhost"}}`,
		`{"roots":[{"path":"first","PATH":"second"}]}`,
	} {
		if err := strictOnboardingJSON([]byte(raw), onboardingPolicyMaxBytes, new(onboardingPolicy)); err == nil {
			t.Errorf("accepted noncanonical field in %s", raw)
		}
	}
}
