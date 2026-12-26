package main

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/sunholo-data/ailang-world/host/daemon"
	"github.com/sunholo-data/ailang-world/host/pinfetch"
	"github.com/sunholo-data/ailang-world/host/pins"
)

// fakeRelease is an in-memory pinfetch.Source: no network at all.
type fakeRelease struct {
	assets map[string][]byte // "<release>/<asset>" -> bytes
	count  atomic.Int64
}

func (f *fakeRelease) Open(_ context.Context, release, asset string, _ time.Duration) (io.ReadCloser, error) {
	f.count.Add(1)
	b, ok := f.assets[release+"/"+asset]
	if !ok {
		return nil, fmt.Errorf("fake release: no %s/%s", release, asset)
	}
	return io.NopCloser(bytes.NewReader(b)), nil
}
func (f *fakeRelease) Describe(release, asset string) string {
	return "fake://" + release + "/" + asset
}
func (f *fakeRelease) Requests() int64 { return f.count.Load() }

func sha256Hex(b []byte) string {
	s := sha256.Sum256(b)
	return hex.EncodeToString(s[:])
}

func fixtureTarball(t *testing.T, binary []byte) []byte {
	t.Helper()
	var buf bytes.Buffer
	gz := gzip.NewWriter(&buf)
	tw := tar.NewWriter(gz)
	if err := tw.WriteHeader(&tar.Header{Name: "ailang", Typeflag: tar.TypeReg, Mode: 0o755, Size: int64(len(binary))}); err != nil {
		t.Fatal(err)
	}
	_, _ = tw.Write(binary)
	_ = tw.Close()
	_ = gz.Close()
	return buf.Bytes()
}

// setupFixture swaps the pin table, the source and the platform for a small
// fixture release pair, and HOME for a scratch directory.
type setupFixture struct {
	home     string
	src      *fakeRelease
	binaries map[string][]byte // release -> binary
}

func newSetupFixture(t *testing.T) *setupFixture {
	t.Helper()
	home := t.TempDir()
	t.Setenv("HOME", home)
	f := &setupFixture{home: home, src: &fakeRelease{assets: map[string][]byte{}}, binaries: map[string][]byte{}}
	var table []pinfetch.Pin
	for _, rel := range []string{interpreterRelease, toolRelease()} {
		bin := []byte("#!/bin/sh\necho fixture AILANG " + rel + "\n")
		tb := fixtureTarball(t, bin)
		asset := "darwin.arm64.ailang.tar.gz"
		f.src.assets[rel+"/"+asset] = tb
		f.src.assets[rel+"/"+asset+".sha256"] = []byte(sha256Hex(tb) + "  " + asset + "\n")
		f.binaries[rel] = bin
		table = append(table, pinfetch.Pin{Release: rel, Platform: "darwin/arm64", Asset: asset,
			TarballSHA256: sha256Hex(tb), BinarySHA256: sha256Hex(bin)})
	}
	oldTable, oldSrc, oldPlat := pinTable, setupSource, setupPlatform
	pinTable, setupPlatform = table, "darwin/arm64"
	setupSource = func() pinfetch.Source { return f.src }
	t.Cleanup(func() { pinTable, setupSource, setupPlatform = oldTable, oldSrc, oldPlat })
	return f
}

func runSetupCLI(t *testing.T, args ...string) (int, string, string) {
	t.Helper()
	var out, errw bytes.Buffer
	code := run(append([]string{"setup"}, args...), &out, &errw)
	return code, out.String(), errw.String()
}

// useInterpreterRelease points the interpreter role at rel for one test; call
// it before newSetupFixture, which builds the pin table.
func useInterpreterRelease(t *testing.T, rel string) {
	t.Helper()
	old := interpreterRelease
	interpreterRelease = rel
	t.Cleanup(func() { interpreterRelease = old })
}

// When both roles share a pin, setup fetches it once and installs the second
// role from the first's file: same bytes, 0755, its own pin.json, and a
// mismatching existing file still needs --replace.
func TestSetupFetchesASharedPinOnce(t *testing.T) {
	useInterpreterRelease(t, toolRelease())
	f := newSetupFixture(t)
	interp := filepath.Join(f.home, ".pinned-ailang", "ailang")
	tool := filepath.Join(f.home, ".pinned-ailang-tools", toolRelease(), "ailang")
	if err := os.MkdirAll(filepath.Dir(tool), 0o755); err != nil {
		t.Fatal(err)
	}
	old := []byte("an older tool binary")
	if err := os.WriteFile(tool, old, 0o755); err != nil {
		t.Fatal(err)
	}

	if code, out, errOut := runSetupCLI(t); code != exitUsage || !strings.Contains(errOut, "--replace") {
		t.Fatalf("a mismatching tool without --replace: rc %d\n%s%s", code, out, errOut)
	}
	if got, _ := os.ReadFile(tool); !bytes.Equal(got, old) {
		t.Fatal("the refused run changed the existing tool binary")
	}
	if n := f.src.Requests(); n != 2 {
		t.Fatalf("installing the interpreter made %d requests, want 2 (one .sha256 + one tarball)", n)
	}

	// The interpreter is now only checked, not installed; it is reused all the same.
	code, out, errOut := runSetupCLI(t, "--replace")
	if code != exitOK || !strings.Contains(out, "kept the old file as") {
		t.Fatalf("--replace: rc %d\n%s%s", code, out, errOut)
	}
	if n := f.src.Requests(); n != 2 {
		t.Fatalf("the shared pin was fetched again: %d requests, want still 2", n)
	}
	for _, path := range []string{interp, tool} {
		got, err := os.ReadFile(path)
		if err != nil || !bytes.Equal(got, f.binaries[toolRelease()]) {
			t.Fatalf("%s: installed bytes differ (%v)", path, err)
		}
		if info, err := os.Stat(path); err != nil || info.Mode().Perm() != 0o755 {
			t.Fatalf("%s: %v (%v), want mode 0755", path, info, err)
		}
		if _, err := os.Stat(filepath.Join(filepath.Dir(path), pinfetch.RecordName)); err != nil {
			t.Fatalf("%s has no provenance record: %v", path, err)
		}
	}
}

// Two different pins are still fetched separately.
func TestSetupFetchesDistinctPinsSeparately(t *testing.T) {
	useInterpreterRelease(t, "v0.0.1-other")
	f := newSetupFixture(t)
	if code, out, errOut := runSetupCLI(t); code != exitOK {
		t.Fatalf("rc %d\n%s%s", code, out, errOut)
	}
	if n := f.src.Requests(); n != 4 {
		t.Fatalf("two distinct pins made %d requests, want 4", n)
	}
}

// AC3.1 + AC3.6 through the verb: both pins installed with pin.json and no
// tarball, the store dir and workspace root made 0700, and a second run makes
// zero requests.
func TestSetupInstallsBothPinsThenMakesNoRequest(t *testing.T) {
	f := newSetupFixture(t)
	code, out, errOut := runSetupCLI(t)
	if code != exitOK {
		t.Fatalf("setup rc %d\nstdout:\n%s\nstderr:\n%s", code, out, errOut)
	}
	interp := filepath.Join(f.home, ".pinned-ailang", "ailang")
	tool := filepath.Join(f.home, ".pinned-ailang-tools", toolRelease(), "ailang")
	for rel, path := range map[string]string{interpreterRelease: interp, toolRelease(): tool} {
		got, err := os.ReadFile(path)
		if err != nil || !bytes.Equal(got, f.binaries[rel]) {
			t.Fatalf("%s: installed bytes differ (%v)", path, err)
		}
		ents, _ := os.ReadDir(filepath.Dir(path))
		var names []string
		for _, e := range ents {
			names = append(names, e.Name())
		}
		if strings.Join(names, ",") != "ailang,pin.json" {
			t.Fatalf("%s holds %v, want [ailang pin.json]", filepath.Dir(path), names)
		}
	}
	for _, d := range []string{filepath.Join(f.home, ".ailang", "world"), filepath.Join(f.home, ".ailang", "world-ws")} {
		info, err := os.Stat(d)
		if err != nil || !info.IsDir() || info.Mode().Perm() != 0o700 {
			t.Fatalf("%s: %v %v, want a 0700 directory", d, info, err)
		}
	}
	if _, err := os.Stat(filepath.Join(f.home, ".ailang", "world", "world.db")); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("setup created the store itself (stat err %v); it must create only the directory", err)
	}
	for _, want := range []string{"installed " + interp, "installed " + tool, "next (the attended steps", "world-publish transitions --store"} {
		if !strings.Contains(out, want) {
			t.Errorf("setup stdout lacks %q:\n%s", want, out)
		}
	}
	want := int64(4) // two .sha256 + two tarballs
	if interpreterRelease == toolRelease() {
		want = 2 // one shared pin, fetched once
	}
	if n := f.src.Requests(); n != want {
		t.Fatalf("first run made %d requests, want %d", n, want)
	}

	code, out, errOut = runSetupCLI(t)
	if code != exitOK {
		t.Fatalf("second setup rc %d: %s", code, errOut)
	}
	if n := f.src.Requests(); n != want {
		t.Fatalf("second run made %d more request(s), want 0", n-want)
	}
	if strings.Count(out, "present") != 2 {
		t.Fatalf("second run should report both pins present:\n%s", out)
	}
}

// AC3.2 through the verb: a consistently tampered release exits 3 and
// installs nothing.
func TestSetupDigestMismatchExits3AndInstallsNothing(t *testing.T) {
	f := newSetupFixture(t)
	evil := fixtureTarball(t, []byte("trojan"))
	asset := "darwin.arm64.ailang.tar.gz"
	f.src.assets[interpreterRelease+"/"+asset] = evil
	f.src.assets[interpreterRelease+"/"+asset+".sha256"] = []byte(sha256Hex(evil) + "\n")
	code, out, errOut := runSetupCLI(t)
	if code != exitIntegrity {
		t.Fatalf("rc %d, want %d\n%s%s", code, exitIntegrity, out, errOut)
	}
	if !strings.Contains(errOut, sha256Hex(evil)) || !strings.Contains(errOut, "compiled-in pin") {
		t.Fatalf("refusal does not name the digests:\n%s", errOut)
	}
	if _, err := os.Stat(filepath.Join(f.home, ".pinned-ailang", "ailang")); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("a refused interpreter was installed (stat err %v)", err)
	}
}

func TestSetupRefusesUnsupportedPlatformBeforeAnyRequest(t *testing.T) {
	f := newSetupFixture(t)
	setupPlatform = "windows/amd64"
	code, _, errOut := runSetupCLI(t)
	if code != exitUsage || !strings.Contains(errOut, "windows/amd64 is not supported") || !strings.Contains(errOut, "darwin/arm64 and linux/amd64") {
		t.Fatalf("rc %d stderr %q", code, errOut)
	}
	if f.src.Requests() != 0 {
		t.Fatalf("an unsupported platform still made %d request(s)", f.src.Requests())
	}
}

func TestSetupRefusesAWorkspaceRootThatContainsTheStore(t *testing.T) {
	f := newSetupFixture(t)
	ws := filepath.Join(f.home, "ws")
	code, _, errOut := runSetupCLI(t, "--workspace-root", ws, "--db", filepath.Join(ws, "store", "world.db"))
	if code != exitUsage || !strings.Contains(errOut, "contains the store directory") {
		t.Fatalf("rc %d stderr %q", code, errOut)
	}
	if f.src.Requests() != 0 {
		t.Fatalf("a refused layout still made %d request(s)", f.src.Requests())
	}
}

func TestSetupFromDirInstallsOffline(t *testing.T) {
	f := newSetupFixture(t)
	dir := t.TempDir()
	asset := "darwin.arm64.ailang.tar.gz"
	for _, rel := range []string{interpreterRelease, toolRelease()} {
		_ = os.MkdirAll(filepath.Join(dir, rel), 0o755)
		_ = os.WriteFile(filepath.Join(dir, rel, asset), f.src.assets[rel+"/"+asset], 0o644)
		_ = os.WriteFile(filepath.Join(dir, rel, asset+".sha256"), f.src.assets[rel+"/"+asset+".sha256"], 0o644)
	}
	code, out, errOut := runSetupCLI(t, "--from-dir", dir)
	if code != exitOK {
		t.Fatalf("rc %d\n%s%s", code, out, errOut)
	}
	if f.src.Requests() != 0 {
		t.Fatalf("--from-dir made %d network-source request(s)", f.src.Requests())
	}
	got, _ := os.ReadFile(filepath.Join(f.home, ".pinned-ailang-tools", toolRelease(), "ailang"))
	if !bytes.Equal(got, f.binaries[toolRelease()]) {
		t.Fatal("--from-dir did not install the tool pin from <dir>/<release>/")
	}
}

func TestSetupHelpExitsZero(t *testing.T) {
	code, out, _ := runSetupCLI(t, "--help")
	if code != exitOK || !strings.Contains(out, "usage: ailang-worldd setup") {
		t.Fatalf("rc %d out %q", code, out)
	}
}

// AC3.7: the compiled table covers daemon.ToolBinaryRelease and the
// interpreter release on darwin/arm64 and linux/amd64, and the interpreter
// release and digests are bound to the other places that pin them.
func TestPinTableCoversBothReleases(t *testing.T) {
	if len(pinTable) != 4 {
		t.Fatalf("pin table has %d rows, want 4 (2 releases × 2 platforms)", len(pinTable))
	}
	hex64 := regexp.MustCompile(`^[0-9a-f]{64}$`)
	for _, rel := range []string{interpreterRelease, toolRelease()} {
		for _, plat := range supportedPlatforms {
			p, err := lookupPin(rel, plat)
			if err != nil {
				t.Fatalf("%v", err)
			}
			if !hex64.MatchString(p.TarballSHA256) || !hex64.MatchString(p.BinarySHA256) {
				t.Errorf("%s %s: malformed digests %+v", rel, plat, p)
			}
			wantAsset := map[string]string{"darwin/arm64": "darwin.arm64.ailang.tar.gz", "linux/amd64": "linux.x64.ailang.tar.gz"}[plat]
			if p.Asset != wantAsset {
				t.Errorf("%s %s: asset %q, want %q", rel, plat, p.Asset, wantAsset)
			}
		}
	}
	if fmt.Sprint(supportedPlatforms) != "[darwin/arm64 linux/amd64]" {
		t.Fatalf("supported platforms %v (D-CLI-2)", supportedPlatforms)
	}

	// Row 139 M1: the table is the release manifest, row for row. The
	// cross-checks this test used to make by text search (fences.go, ci.yml,
	// verify_world_package.sh) now live in host/pins'
	// TestReleaseLiteralsExplainedByManifest, which covers EVERY V7 site against
	// the same manifest — so the two cannot disagree about which file pins what.
	m := pins.Current()
	if got, want := interpreterRelease, pins.ReleaseFor(pins.RoleInterpreter).Release; got != want {
		t.Fatalf("interpreterRelease %s, manifest interpreter role %s", got, want)
	}
	if got, want := daemon.ToolBinaryRelease, pins.VersionLine(pins.RoleTool); got != want {
		t.Fatalf("daemon.ToolBinaryRelease %q, manifest tool role %q", got, want)
	}
	for _, p := range pinTable {
		r, ok := m.Lookup(p.Release)
		if !ok {
			t.Fatalf("pin row %s is not a manifest release", p.Release)
		}
		a := r.Assets[p.Platform]
		if a.Asset != p.Asset || a.TarballSHA256 != p.TarballSHA256 || a.BinarySHA256 != p.BinarySHA256 {
			t.Errorf("pin row %s %s = %+v, manifest %+v", p.Release, p.Platform, p, a)
		}
	}
}
