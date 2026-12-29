package pins

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"testing"
)

// The canonical manifest is pins/ailang-releases.json; this package embeds a
// copy because go:embed cannot reach the repo root. Drift reds here.
func TestEmbeddedManifestMatchesCanonical(t *testing.T) {
	canonical, err := os.ReadFile(filepath.Join(repoRoot(t), "pins", "ailang-releases.json"))
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(canonical, Embedded()) {
		t.Fatal("host/pins/ailang-releases.json differs from pins/ailang-releases.json: copy the canonical file over the embedded one (cp pins/ailang-releases.json host/pins/)")
	}
}

// Today's pins, restated independently of the manifest: all five exclusive roles
// moved together to v1.8.0 on 2026-12-29 (after v1.6.3 on 2026-12-25, v1.5.0 on 2026-12-23, v1.0.0 on 2026-12-14, v1.0.0-rc.5/rc.4 on 2026-12-07 and v0.64.1 from row 275 S2 on
// 2026-11-29), and v0.41.0, v1.6.3, v1.5.0, v1.0.0, v1.0.0-rc.5, v1.0.0-rc.4, v0.64.1, v0.54.15 (the tool from row 139 D7) and
// v0.52.1 (the tool from row 135 M0) are kept as retired history with their assets.
func TestCurrentManifestIsTodaysPins(t *testing.T) {
	m := Current()
	for role, want := range map[string]string{RoleInterpreter: "v1.8.0", RoleProof: "v1.8.0",
		RoleFrozenCompiler: "v1.8.0", RoleGatePrimary: "v1.8.0", RoleTool: "v1.8.0"} {
		if got := ReleaseFor(role).Release; got != want {
			t.Errorf("role %s held by %s, want %s", role, got, want)
		}
	}
	var observed, retired []string
	for _, r := range m.Holders(RoleObserved) {
		observed = append(observed, r.Release)
	}
	for _, r := range m.Holders(RoleRetired) {
		retired = append(retired, r.Release)
	}
	if strings.Join(observed, " ") != "v0.41.0 v1.8.0 v1.6.3 v1.5.0 v1.0.0 v1.0.0-rc.5 v1.0.0-rc.4 v0.64.1 v0.33.0 v0.30.0 v0.60.4" {
		t.Errorf("observed releases %v", observed)
	}
	if strings.Join(retired, " ") != "v0.41.0 v1.6.3 v1.5.0 v1.0.0 v1.0.0-rc.5 v1.0.0-rc.4 v0.64.1 v0.54.15 v0.52.1" {
		t.Errorf("retired releases %v, want [v0.41.0 v1.6.3 v1.5.0 v1.0.0 v1.0.0-rc.5 v1.0.0-rc.4 v0.64.1 v0.54.15 v0.52.1] (D7 and row 275 S2: superseded binaries stay in the manifest for history)", retired)
	}
	if got := VersionLine(RoleTool); got != "AILANG v1.8.0" {
		t.Errorf("tool version line %q", got)
	}
	if r := ReleaseFor(RoleTool); r.Commit != "0779af9" {
		t.Errorf("tool commit %q, want 0779af9", r.Commit)
	}
	// The pre-M1 digests (cmd/ailang-worldd/pins.go at c9ff55e), restated, and
	// the v0.54.15 digests the operator measured from the published release
	// and checked against its .sha256 files (row 139 D7, 2026-10-17), the
	// v0.64.1 digests measured the same way (row 275 S2 and the tool move, 2026-11-29),
	// the v1.0.0-rc.5 digests measured the same way (attended 2026-12-07),
	// the v1.0.0 digests measured the same way (attended 2026-12-14),
	// the v1.5.0 digests measured the same way (2026-12-23),
	// the v1.6.3 digests measured the same way (2026-12-25),
	// and the v1.8.0 digests measured the same way (2026-12-29).
	want := map[string][2]string{
		"v0.41.0 darwin/arm64":     {"b08f3cdea137222ea8df71c53d1a1353ef7c942fd2a307de5d7a17b8fb598e0b", "1a67b0146858450182f48082299956ea5b08cdf30131979b188b339fcedb5b9f"},
		"v0.41.0 linux/amd64":      {"fa0045dee577942f91f045b2e52d324d34db6087d31802bdabeb4b30a26faa56", "8e7a275da6f26c38127352518ce7cdf855375dadff49547216ed90790ed25fb5"},
		"v0.52.1 darwin/arm64":     {"576236fe152e8f6ee614529d2d12d7212b16743b0443e9774fa5f89c8fa7579e", "0dd70a1d00360be0b7b4c667054c71fdc4ea87aa3deb79710cf56f18ffe1a8f5"},
		"v0.52.1 linux/amd64":      {"c682c30f629ca2305f5b09c49ee2b9d43bf73beb68b095b51e19fc31a46f883f", "97dcd4a51bd4197ef22be05fa0bff7b24591b1c7a2a6a2250413abfbc3070f30"},
		"v0.54.15 darwin/arm64":    {"710945da1baee47fea61bb2eeb9f2018a90c491fa2c6591d5f8dd7ce4e281382", "d821dad0d6e906604182a8b5bb29d60e57c872395ba11ad9e8a7f34e440ac043"},
		"v0.54.15 linux/amd64":     {"877316981bdbf108dacacafc733720333e718a912e0d215564baa37c4cac4945", "db0f9dac038fbc99212c2d3effc30d1e8a98496c6a481384c1c21a8091ddd63c"},
		"v0.64.1 darwin/arm64":     {"18ab6a938582689d8cd432793e12188c201d61c3b08c3969f1728aefcfd95f53", "67c2d9b602f8bc73358a69b1d02b56c32800fd4bf7610d2a960f59001949488b"},
		"v0.64.1 linux/amd64":      {"f6fc21b471238bc2e7ea62535830e006d3455156485512d3dc6bea96c716cbca", "d3fc8b1f8c14ca5c5724eca8241854b5b0a36be157b25a7bbfbffa735126b07d"},
		"v1.0.0-rc.4 darwin/arm64": {"26508d2d594f47cf7ab86699b45f172858b15ea1a42b70efa0d67aced1b802cf", "770b3c59abfa077b22532b76e1ffd96716906057bb093ac5f00930b4f706c06e"},
		"v1.0.0-rc.4 linux/amd64":  {"6ae86f8bf8530d5a5caf1d16cc42c8cc397a3626a50ddc25579ae7bec02de0e2", "4cfcb551fd9141d3c4c7a25d3b3b50fcabefc32c9878348e1a0db36e9ff02651"},
		"v1.0.0-rc.5 darwin/arm64": {"580ff069dcef4cab05d79b416bd91977e7bd50f4f42bcfd17c2ad00401c75e1a", "7e01f825fbd2e1dc56b7e1b57cff20a1ec12f1be43d935adb5c7770012a1667b"},
		"v1.0.0-rc.5 linux/amd64":  {"15a3bd204cbb8005b316aa05d0eb82f66be6706a13ad81951fff059a8af6deb0", "e1326c67a356616f0d715dd1859a86313e9f6cc392e3723480698322b70ffea9"},
		"v1.0.0 darwin/arm64":      {"c822ade7b0de436fdcfada56fd1fe71c452d11de5884a19809bf0f5d534c0fa1", "9d9788f1b1f88be993ccac998fdc180f71268e340758cf56b42ea9a5d352ccba"},
		"v1.0.0 linux/amd64":       {"4752af62cf2d9f327f1f859a8ba8da6b2a8e687a9724a40ad1a9c44e8d879f82", "df3db0153a1d63c3034272f2f1f2f81d057733123d257382362736b29db35583"},
		"v1.5.0 darwin/arm64":      {"1ad580ca6923394a004078097e240d34c4f94f961621778eda29964158787f5a", "d4b70359609b5bafbbc5e67ca4d2d6659b5d87b3e8a7afddfab67f777511b3c4"},
		"v1.5.0 linux/amd64":       {"709b82c549695b2f6b3e64e2e88c1e8fe20920ab5f7981002eccd4088a73a236", "6db424358b5fcbd5320706c6b3cd2541f59f837aed01a7d333f117ab36242fa2"},
		"v1.6.3 darwin/arm64":      {"7245d169328b767550e5d95fc423d144363ac2e5c2007f8dbd8fc458061a303e", "68d5b2b809f240b03ea7da2dd72d2ff3584ef76308097497a6f2d4ec9f683264"},
		"v1.6.3 linux/amd64":       {"ca231b7638e4896756c7e4114f3f9548cc18b78239807c38b39490fb72de1af3", "3e4dd985a9235305868ed3c2c6d866164c5c41011d186d0b9a21aee15c3ac29c"},
		"v1.8.0 darwin/arm64":      {"c7328000c6d985aeb320040320731b8c94cbd5ff9cf3cd8bd9ed0148e3733b8a", "91130ec3667a7580284983d190ca28959c7861cabce075bd4330fb27505eb2d3"},
		"v1.8.0 linux/amd64":       {"37b0d5fb1a972b6a236311c87fcef21693b45ffdd1ad51bbac4f67c364e4c1db", "9eb4ad26560897b23a766e9f208c335e15fc8e51665de4984964d39b74a6baaa"},
	}
	n := 0
	for _, r := range m.Releases {
		for plat, a := range r.Assets {
			n++
			w, ok := want[r.Release+" "+plat]
			if !ok || a.TarballSHA256 != w[0] || a.BinarySHA256 != w[1] {
				t.Errorf("%s %s digests %+v, want %v", r.Release, plat, a, w)
			}
		}
	}
	if n != len(want) {
		t.Errorf("manifest carries %d platform assets, want %d", n, len(want))
	}
}

func TestParseRefusesMalformedManifests(t *testing.T) {
	if _, err := Parse(Embedded()); err != nil {
		t.Fatalf("control: embedded manifest refused: %v", err)
	}
	mutate := func(f func(map[string]any)) []byte {
		var v map[string]any
		if err := json.Unmarshal(Embedded(), &v); err != nil {
			t.Fatal(err)
		}
		f(v)
		b, _ := json.Marshal(v)
		return b
	}
	// Releases are found by name, not position, so a manifest that gains a
	// row does not silently retarget a case.
	rel := func(v map[string]any, name string) map[string]any {
		for _, r := range v["releases"].([]any) {
			if r := r.(map[string]any); r["release"] == name {
				return r
			}
		}
		t.Fatalf("no release %s in the embedded manifest", name)
		return nil
	}
	role := func(name, since, evidence string) map[string]any {
		return map[string]any{"role": name, "since": since, "evidence": evidence}
	}
	tool := ReleaseFor(RoleTool).Release
	cases := map[string][]byte{
		"wrong schema":     mutate(func(v map[string]any) { v["schema"] = "world/ailang-releases/v0" }),
		"unknown field":    mutate(func(v map[string]any) { v["extra"] = true }),
		"bad version line": mutate(func(v map[string]any) { rel(v, "v0.41.0")["version"] = "AILANG v0.41.1" }),
		"bad digest": mutate(func(v map[string]any) {
			rel(v, "v0.41.0")["assets"].(map[string]any)["linux/amd64"].(map[string]any)["binary_sha256"] = "00"
		}),
		"wrong asset name": mutate(func(v map[string]any) {
			rel(v, tool)["assets"].(map[string]any)["linux/amd64"].(map[string]any)["asset"] = "linux.amd64.tar.gz"
		}),
		"missing platform": mutate(func(v map[string]any) { delete(rel(v, tool)["assets"].(map[string]any), "darwin/arm64") }),
		"tool role twice": mutate(func(v map[string]any) {
			rel(v, "v0.41.0")["roles"] = append(rel(v, "v0.41.0")["roles"].([]any), role("tool", "2026-10-16", "x"))
		}),
		"release with no role": mutate(func(v map[string]any) { rel(v, tool)["roles"] = []any{} }),
		// The tool retires with no successor: an exclusive role held by none.
		"tool role absent":  mutate(func(v map[string]any) { rel(v, tool)["roles"] = []any{role("retired", "2026-10-17", "x")} }),
		"unknown role":      mutate(func(v map[string]any) { rel(v, "v0.33.0")["roles"].([]any)[0].(map[string]any)["role"] = "nightly" }),
		"role without date": mutate(func(v map[string]any) { rel(v, "v0.33.0")["roles"].([]any)[0].(map[string]any)["since"] = "" }),
		"duplicate release": mutate(func(v map[string]any) {
			rel(v, "v0.30.0")["version"] = "AILANG v0.33.0"
			rel(v, "v0.30.0")["release"] = "v0.33.0"
		}),
		"malformed release": mutate(func(v map[string]any) {
			rel(v, "v0.30.0")["version"] = "AILANG 0.30.0"
			rel(v, "v0.30.0")["release"] = "0.30.0"
		}),
		"third platform": mutate(func(v map[string]any) { v["platforms"] = []any{"darwin/arm64", "linux/amd64", "linux/arm64"} }),
	}
	for name, b := range cases {
		if _, err := Parse(b); err == nil {
			t.Errorf("%s: accepted", name)
		}
	}
	// The retired role (row 139 D7). Each refusal must be for its own reason,
	// so the message is asserted, not just the error.
	retiredCases := map[string]struct {
		b    []byte
		want string
	}{
		"retired release without its assets": {mutate(func(v map[string]any) { delete(rel(v, "v0.52.1"), "assets") }),
			"v0.52.1 holds a binary role but has 0 platform assets"},
		"retired release still holding an exclusive role": {mutate(func(v map[string]any) {
			rel(v, "v0.52.1")["roles"] = []any{role("retired", "2026-10-17", "x"), role("tool", "2026-10-03", "x")}
			rel(v, tool)["roles"] = []any{role("retired", "2026-10-17", "x")}
		}), "v0.52.1 is retired but still holds exclusive role tool"},
		"retired without evidence": {mutate(func(v map[string]any) {
			rel(v, "v0.52.1")["roles"].([]any)[0].(map[string]any)["evidence"] = ""
		}), "v0.52.1 role retired needs a since date and evidence"},
		"retired twice on one release": {mutate(func(v map[string]any) {
			rel(v, "v0.52.1")["roles"] = append(rel(v, "v0.52.1")["roles"].([]any), role("retired", "2026-10-17", "y"))
		}), "v0.52.1: role retired twice"},
	}
	for name, tc := range retiredCases {
		_, err := Parse(tc.b)
		if err == nil || !strings.Contains(err.Error(), tc.want) {
			t.Errorf("%s: err = %v, want %q", name, err, tc.want)
		}
	}
	// Positive control: retired is NOT exclusive. Several retired releases, one
	// of them also observed, parse; Holders lists them in manifest order.
	several := mutate(func(v map[string]any) {
		r := rel(v, "v0.33.0")
		r["assets"] = rel(v, "v0.52.1")["assets"]
		r["roles"] = append(r["roles"].([]any), role("retired", "2026-10-17", "control"))
	})
	m, err := Parse(several)
	if err != nil {
		t.Fatalf("control: two retired releases refused: %v", err)
	}
	var names []string
	for _, r := range m.Holders(RoleRetired) {
		names = append(names, r.Release)
	}
	if strings.Join(names, " ") != "v0.41.0 v1.6.3 v1.5.0 v1.0.0 v1.0.0-rc.5 v1.0.0-rc.4 v0.64.1 v0.54.15 v0.52.1 v0.33.0" {
		t.Fatalf("control: retired holders %v, want [v0.41.0 v1.6.3 v1.5.0 v1.0.0 v1.0.0-rc.5 v1.0.0-rc.4 v0.64.1 v0.54.15 v0.52.1 v0.33.0]", names)
	}
}

// verify_world_package.sh pins the frozen compiler's BINARY bytes per
// platform; those must be the manifest's frozen-compiler digests.
func TestVerifyWorldPackageDigestsMatchManifest(t *testing.T) {
	src, err := os.ReadFile(filepath.Join(repoRoot(t), "scripts", "verify_world_package.sh"))
	if err != nil {
		t.Fatal(err)
	}
	fc := ReleaseFor(RoleFrozenCompiler)
	re := regexp.MustCompile(`(?m)^\s*(Darwin/arm64|Linux/x86_64)\) printf '%s' '([0-9a-f]{64})' ;;$`)
	got := map[string]string{}
	for _, m := range re.FindAllStringSubmatch(string(src), -1) {
		got[m[1]] = m[2]
	}
	for uname, plat := range map[string]string{"Darwin/arm64": "darwin/arm64", "Linux/x86_64": "linux/amd64"} {
		if got[uname] != fc.Assets[plat].BinarySHA256 {
			t.Errorf("verify_world_package.sh %s pins %q, manifest frozen-compiler %s binary is %s", uname, got[uname], fc.Release, fc.Assets[plat].BinarySHA256)
		}
	}
	if len(got) != 2 {
		t.Errorf("verify_world_package.sh platform table has %d rows, want 2", len(got))
	}
}

// ci.yml installs exactly the frozen-compiler, gate-primary and tool releases,
// each from the manifest's linux/amd64 asset.
func TestCIInstallsMatchManifest(t *testing.T) {
	src, err := os.ReadFile(filepath.Join(repoRoot(t), ".github", "workflows", "ci.yml"))
	if err != nil {
		t.Fatal(err)
	}
	m := Current()
	base := regexp.MustCompile(`base="https://github.com/sunholo-data/ailang/releases/download/(v[0-9]+\.[0-9]+\.[0-9]+(?:-rc\.[0-9]+)?)"`)
	asset := regexp.MustCompile(`"\$base/([a-z0-9.]+\.tar\.gz)"`)
	var installed []string
	lines := strings.Split(string(src), "\n")
	for i, line := range lines {
		mm := base.FindStringSubmatch(line)
		if mm == nil {
			continue
		}
		installed = append(installed, mm[1])
		r, ok := m.Lookup(mm[1])
		if !ok {
			t.Errorf("ci.yml:%d installs %s, not in the manifest", i+1, mm[1])
			continue
		}
		next := lines[i+1]
		am := asset.FindStringSubmatch(next)
		if am == nil || am[1] != r.Assets["linux/amd64"].Asset {
			t.Errorf("ci.yml:%d fetches %q for %s, manifest linux/amd64 asset is %q", i+2, next, mm[1], r.Assets["linux/amd64"].Asset)
		}
	}
	// Job order: ailang-verify (frozen compiler), go-verify (gate primary, then the floor tool),
	// go-race-verify (gate primary again; row 181 moved the -race leg into its own job).
	want := []string{ReleaseFor(RoleFrozenCompiler).Release, ReleaseFor(RoleGatePrimary).Release, ReleaseFor(RoleTool).Release, ReleaseFor(RoleGatePrimary).Release}
	if strings.Join(installed, " ") != strings.Join(want, " ") {
		t.Errorf("ci.yml installs %v (in order), manifest frozen-compiler/gate-primary/tool/gate-primary(race job) are %v", installed, want)
	}
	// The tool install pins the manifest's linux/amd64 tarball AND binary
	// digests (row 139 D7), on top of the release's own .sha256.
	ta := ReleaseFor(RoleTool).Assets["linux/amd64"]
	for _, line := range []string{
		`echo "` + ta.TarballSHA256 + `  tool.tar.gz" | sha256sum -c -`,
		`echo "` + ta.BinarySHA256 + `  $dir/ailang" | sha256sum -c -`,
	} {
		if strings.Count(string(src), line) != 1 {
			t.Errorf("ci.yml's tool install lacks the manifest digest check %q", line)
		}
	}
	// Every sha256 ci.yml carries is the z3 pin or a manifest digest, so a
	// stale digest left behind by a release move reds here.
	known := map[string]bool{}
	for _, r := range m.Releases {
		for _, a := range r.Assets {
			known[a.TarballSHA256], known[a.BinarySHA256] = true, true
		}
	}
	hex := regexp.MustCompile(`\b[0-9a-f]{64}\b`)
	for i, line := range lines {
		if strings.HasPrefix(strings.TrimSpace(line), "Z3_SHA:") {
			continue
		}
		for _, d := range hex.FindAllString(line, -1) {
			if !known[d] {
				t.Errorf("ci.yml:%d carries sha256 %s, which is no manifest digest", i+1, d)
			}
		}
	}
}

// ailang_release_observed.txt lists exactly the manifest's observed releases.
func TestObservedReleasesFileMatchesManifest(t *testing.T) {
	src, err := os.ReadFile(filepath.Join(repoRoot(t), "scripts", "testdata", "ailang_release_observed.txt"))
	if err != nil {
		t.Fatal(err)
	}
	var got []string
	for _, line := range strings.Split(string(src), "\n") {
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		got = append(got, line)
	}
	var want []string
	for _, r := range Current().Holders(RoleObserved) {
		want = append(want, r.Release)
	}
	sort.Strings(got)
	sort.Strings(want)
	if len(got) == 0 || strings.Join(got, " ") != strings.Join(want, " ") {
		t.Errorf("ailang_release_observed.txt lists %v, manifest observed role %v", got, want)
	}
}
