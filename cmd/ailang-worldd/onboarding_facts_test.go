package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"syscall"
	"testing"
)

func init() {
	onboardingPathSubtests = append(onboardingPathSubtests, struct {
		name string
		fn   func(*testing.T)
	}{"facts", testOnboardingPathsFacts})
}

func newOnboardingGoFixture(t *testing.T, anchor string) (repo string, root onboardingRoot, pin onboardingGoPin, counter string) {
	t.Helper()
	rootsDir, goroot, modcache := filepath.Join(anchor, "checkouts"), filepath.Join(anchor, "go1.26.6"), filepath.Join(anchor, "gomodcache")
	repo, counter = filepath.Join(rootsDir, "svc"), filepath.Join(anchor, "invoked")
	for _, d := range []string{repo, filepath.Join(goroot, "bin"), modcache, filepath.Join(repo, ".git", "objects")} {
		_ = os.MkdirAll(d, 0700)
	}
	script := []byte("#!/bin/sh\necho ran >> " + counter + "\nexit 99\n")
	for _, exe := range []string{"go", "gofmt"} {
		_ = os.WriteFile(filepath.Join(goroot, "bin", exe), script, 0700)
	}
	_ = os.WriteFile(filepath.Join(goroot, "VERSION"), []byte("go1.26.6\ntime 2026-01-01T00:00:00Z\n"), 0600)
	_ = os.WriteFile(filepath.Join(repo, "go.mod"), []byte("module example.com/svc\n\ngo 1.26.0\n"), 0600)
	var err error
	if pin, err = captureOnboardingGoPin(goroot, modcache, "go1.26.6"); err != nil {
		t.Fatal(err)
	}
	return repo, onboardingRoot{Name: "code", Path: rootsDir, ID: mustOnboardingID(t, rootsDir)}, pin, counter
}

func testOnboardingPathsFacts(t *testing.T) {
	anchor := evalTempDir(t)
	repo, root, pin, counter := newOnboardingGoFixture(t, anchor)
	walk := func(p string) *onboardingWalk {
		t.Helper()
		w, err := walkOnboardingCheckout([]onboardingRoot{root}, p, nil)
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(w.Close)
		return w
	}
	draft, err := collectOnboardingGoProposal(walk(repo), "svc-proj", []onboardingGoPin{pin})
	if err != nil {
		t.Fatalf("valid facts: %v", err)
	}
	var out, errBuf bytes.Buffer
	if rc := runProfilePreview([]string{"--repo", repo, "--project", "svc-proj", "--go-root", pin.Goroot, "--go-mod-cache", pin.ModCache, "--go-version", pin.Version}, &out, &errBuf); rc != 0 {
		t.Fatalf("preview rc=%d err=%s", rc, errBuf.String())
	}
	if !bytes.Equal(draft.Bytes, out.Bytes()) || draft.Artifact != serviceHash(out.Bytes()) || draft.Root != "." || len(draft.Toolchains) != 1 || draft.Toolchains[0] != pin.Digest {
		t.Fatalf("draft mismatch: %+v", draft)
	}
	if _, err := os.Stat(counter); !os.IsNotExist(err) {
		t.Fatal("child executable invoked")
	}
	checkBadPin := func(mutate func(*onboardingGoPin)) {
		bad := pin
		mutate(&bad)
		if bad.Digest == pin.Digest {
			bad.Digest = bad.CatalogueDigest()
		}
		if _, err := collectOnboardingGoProposal(walk(repo), "svc-proj", []onboardingGoPin{bad}); err == nil {
			t.Fatalf("drifted pin accepted: %+v", bad)
		}
	}
	checkBadPin(func(p *onboardingGoPin) { p.Digest = "sha256:" + strings.Repeat("0", 64) })
	checkBadPin(func(p *onboardingGoPin) { p.GorootID.Ino++ })
	checkBadPin(func(p *onboardingGoPin) { p.BinID.Ino++ })
	checkBadPin(func(p *onboardingGoPin) { p.ModCacheID.Ino++ })
	checkBadPin(func(p *onboardingGoPin) { p.VersionSHA256 = serviceHash([]byte("other")) })
	checkBadPin(func(p *onboardingGoPin) { p.Go.ID.Ino++ })
	checkBadPin(func(p *onboardingGoPin) { p.Go.SHA256 = serviceHash([]byte("other")) })
	checkBadPin(func(p *onboardingGoPin) { p.Gofmt.ID.Ino++ })
	checkBadPin(func(p *onboardingGoPin) { p.Gofmt.SHA256 = serviceHash([]byte("other")) })

	savedExeCap := onboardingExeReadCap
	onboardingExeReadCap = 8
	_, capErr := collectOnboardingGoProposal(walk(repo), "svc-proj", []onboardingGoPin{pin})
	onboardingExeReadCap = savedExeCap
	if capErr == nil {
		t.Fatal("oversize executable accepted")
	}
	for _, m := range []string{"pyproject.toml", "uv.lock", "package.json", "ailang.toml"} {
		mp := filepath.Join(repo, m)
		_ = os.WriteFile(mp, []byte("{}"), 0600)
		_, err := collectOnboardingGoProposal(walk(repo), "svc-proj", []onboardingGoPin{pin})
		_ = os.Remove(mp)
		if err == nil {
			t.Fatalf("competing marker %s accepted", m)
		}
	}
	gomodPath, verPath, outsideMod := filepath.Join(repo, "go.mod"), filepath.Join(pin.Goroot, "VERSION"), filepath.Join(anchor, "outside.mod")
	origMod, _ := os.ReadFile(gomodPath)
	origVer, _ := os.ReadFile(verPath)
	_ = os.WriteFile(outsideMod, origMod, 0600)
	for _, badMod := range [][]byte{
		append([]byte("module example.com/svc\n\ngo 1.26.0\n//"), bytes.Repeat([]byte("a"), 65536)...),
		[]byte("module example.com/svc\n\ngo 1.99.0\n"),
		[]byte("module example.com/svc\n\ntoolchain go1.25.0\n"),
	} {
		_ = os.WriteFile(gomodPath, badMod, 0600)
		if _, err := collectOnboardingGoProposal(walk(repo), "svc-proj", []onboardingGoPin{pin}); err == nil {
			t.Fatalf("bad go.mod accepted (%d bytes)", len(badMod))
		}
	}
	_ = os.Remove(gomodPath)
	_ = os.Symlink(outsideMod, gomodPath)
	if _, err := collectOnboardingGoProposal(walk(repo), "svc-proj", []onboardingGoPin{pin}); err == nil {
		t.Fatal("symlinked go.mod accepted")
	}
	_ = os.Remove(gomodPath)
	_ = syscall.Mkfifo(gomodPath, 0600)
	if _, err := collectOnboardingGoProposal(walk(repo), "svc-proj", []onboardingGoPin{pin}); err == nil {
		t.Fatal("FIFO go.mod accepted")
	}
	_ = os.Remove(gomodPath)
	_ = os.WriteFile(gomodPath, origMod, 0600)

	_ = os.WriteFile(verPath, append([]byte("go1.26.6\n"), bytes.Repeat([]byte("v"), 65536)...), 0600)
	if _, err := captureOnboardingGoPin(pin.Goroot, pin.ModCache, "go1.26.6"); err == nil {
		t.Fatal("oversize VERSION accepted")
	}
	_ = os.Remove(verPath)
	_ = os.Symlink(outsideMod, verPath)
	if _, err := captureOnboardingGoPin(pin.Goroot, pin.ModCache, "go1.26.6"); err == nil {
		t.Fatal("symlinked VERSION accepted")
	}
	_ = os.Remove(verPath)
	_ = os.WriteFile(verPath, origVer, 0600)

	_ = os.WriteFile(filepath.Join(repo, ".git", "commondir"), []byte("../..\n"), 0600)
	if _, err := collectOnboardingGoProposal(walk(repo), "svc-proj", []onboardingGoPin{pin}); err == nil {
		t.Fatal("commondir linked worktree accepted")
	}
	_ = os.RemoveAll(filepath.Join(repo, ".git"))
	_ = os.WriteFile(filepath.Join(repo, ".git"), []byte("gitdir: /tmp/main/.git/worktrees/ep1\n"), 0600)
	if _, err := collectOnboardingGoProposal(walk(repo), "svc-proj", []onboardingGoPin{pin}); err == nil {
		t.Fatal(".git file linked worktree accepted")
	}
	sub := filepath.Join(repo, "sub")
	_ = os.MkdirAll(sub, 0700)
	_ = os.WriteFile(filepath.Join(sub, "go.mod"), origMod, 0600)
	if _, err := collectOnboardingGoProposal(walk(sub), "svc-proj", []onboardingGoPin{pin}); err == nil {
		t.Fatal("subdirectory inside linked worktree accepted")
	}
}
