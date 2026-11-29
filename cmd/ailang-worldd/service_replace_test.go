package main

import (
	"errors"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/sunholo-data/ailang-world/host/daemon"
)

// replaceFixture installs the service, leaves it loaded and serving (it holds its port
// while loaded and the store's writer lock until booted out), and stages a different
// source binary and a changed plist for `service install --replace`.
type replaceFixture struct {
	*serviceFixture
	term                           *upgradeTerm
	opens                          int
	args                           []string
	oldBinary, oldPlist, oldRecord string
	bootsBefore, stopsBefore       int
	storeReleased                  bool
}

func newReplaceFixture(t *testing.T, answer string) *replaceFixture {
	t.Helper()
	f := newServiceFixture(t)
	if code, msg := f.run(f.args...); code != 0 {
		t.Fatalf("install: %d %s", code, msg)
	}
	rf := &replaceFixture{serviceFixture: f}
	f.env.portFree = func(string) error {
		if f.ctl.loaded {
			return errors.New("address already in use")
		}
		return nil
	}
	closeStore, err := storeForServiceTest(f.db)
	if err != nil {
		t.Fatal(err)
	}
	release := func() {
		if closeStore != nil {
			closeStore()
			closeStore = nil
			rf.storeReleased = true
		}
	}
	t.Cleanup(release)
	f.ctl.onStop = release
	if err := os.WriteFile(f.source, []byte("replacement binary"), 0700); err != nil {
		t.Fatal(err)
	}
	rf.term = &upgradeTerm{r: strings.NewReader(answer)}
	f.env.terminal.openTerminal = func() (io.ReadWriteCloser, error) { rf.opens++; return rf.term, nil }
	rf.args = append(append([]string(nil), f.args...), "--replace", "--workspace-package-cache", filepath.Join(f.home, "pkgs"))
	rf.oldBinary, rf.oldPlist, rf.oldRecord = serviceFileHash(f.env.paths.Binary), serviceFileHash(f.env.paths.Plist), serviceFileHash(f.env.paths.Record)
	rf.bootsBefore, rf.stopsBefore = f.ctl.boots, f.ctl.stops
	f.writes = nil
	return rf
}

func (rf *replaceFixture) unchanged(t *testing.T) {
	t.Helper()
	if serviceFileHash(rf.env.paths.Binary) != rf.oldBinary || serviceFileHash(rf.env.paths.Plist) != rf.oldPlist || serviceFileHash(rf.env.paths.Record) != rf.oldRecord {
		t.Fatal("the installed files changed")
	}
}

func TestHomeServiceReplaceLoaded(t *testing.T) {
	rf := newReplaceFixture(t, "y\n")
	code, msg := rf.run(rf.args...)
	if code != 0 || !strings.Contains(msg, "World service replaced at 127.0.0.1:7644") {
		t.Fatalf("%d %s", code, msg)
	}
	if rf.opens != 1 || strings.Count(rf.term.String(), "Proceed? [y/N]") != 1 {
		t.Fatalf("want one prompt, got opens=%d:\n%s", rf.opens, rf.term.String())
	}
	if rf.ctl.stops-rf.stopsBefore != 1 || rf.ctl.boots-rf.bootsBefore != 1 || !rf.storeReleased {
		t.Fatalf("stops=%d boots=%d released=%t", rf.ctl.stops-rf.stopsBefore, rf.ctl.boots-rf.bootsBefore, rf.storeReleased)
	}
	to := serviceFileHash(rf.source)
	for _, want := range []string{"binary: " + serviceShort(rf.oldBinary) + " → " + serviceShort(to),
		"will be stopped (10 s drain) and restarted on the new files", "--- approved plist", rf.env.paths.Binary + ".prev"} {
		if !strings.Contains(rf.term.String(), want) {
			t.Fatalf("review lacks %q:\n%s", want, rf.term.String())
		}
	}
	b, _ := os.ReadFile(rf.env.paths.Plist)
	if !strings.Contains(string(b), "--workspace-package-cache") {
		t.Fatalf("new plist not installed:\n%s", b)
	}
	r, err := readServiceRecord(rf.env.paths)
	if err != nil || r.BinarySHA256 != to || r.PreviousSHA256 != rf.oldBinary || serviceFileHash(rf.env.paths.Binary) != to || rf.ctl.running != to {
		t.Fatalf("%+v %v", r, err)
	}
	prev := rf.env.replacePrevious()
	for i, want := range []string{rf.oldBinary, rf.oldPlist, rf.oldRecord} {
		if serviceFileHash(prev[i]) != want {
			t.Fatalf("%s was not kept", prev[i])
		}
	}
	// launchd must never see a second plist with World's label.
	for _, p := range rf.writes {
		if filepath.Dir(p) == filepath.Dir(rf.env.paths.Plist) && p != rf.env.paths.Plist {
			t.Fatalf("wrote %s beside the plist", p)
		}
	}
	t.Logf("review:\n%s\nresult:\n%s", rf.term.String(), msg)
}

func TestHomeServiceReplaceNotConfirmed(t *testing.T) {
	for _, answer := range []string{"n\n", "yes\n", "\n"} {
		rf := newReplaceFixture(t, answer)
		code, msg := rf.run(rf.args...)
		if code != 1 || !strings.Contains(msg, "aborted") || rf.ctl.stops != rf.stopsBefore || rf.ctl.boots != rf.bootsBefore || len(rf.writes) != 0 {
			t.Fatalf("%q: %d %s stops=%d writes=%v", answer, code, msg, rf.ctl.stops-rf.stopsBefore, rf.writes)
		}
		rf.unchanged(t)
	}
}

func TestHomeServiceReplaceActive(t *testing.T) {
	rf := newReplaceFixture(t, "y\n")
	rf.active = daemon.HealthActive{InFlight: 1, Sessions: []daemon.HealthActiveSession{{Episode: "w223e", LastCallUnix: 83}}}
	code, msg := rf.run(rf.args...)
	if code != 1 || !strings.Contains(msg, "w223e (last call 40 s ago)") || !strings.Contains(msg, "service install --replace --pause") ||
		strings.Contains(rf.term.String(), "Proceed?") || rf.ctl.stops != rf.stopsBefore || len(rf.writes) != 0 {
		t.Fatalf("%d %s writes=%v", code, msg, rf.writes)
	}
	rf.unchanged(t)
	if code, msg := rf.run(append(rf.args, "--pause")...); code != 0 {
		t.Fatalf("--pause: %d %s", code, msg)
	}
	if !strings.Contains(rf.term.String(), "--pause will interrupt: 1 episodes are working: w223e (last call 40 s ago); 1 calls in flight") {
		t.Fatal(rf.term.String())
	}
}

func TestHomeServiceReplaceRollback(t *testing.T) {
	for _, arm := range []string{"restored", "old service fails", "prev tampered"} {
		t.Run(arm, func(t *testing.T) {
			restoreFails := arm == "old service fails"
			rf := newReplaceFixture(t, "y\n")
			os.MkdirAll(filepath.Dir(rf.env.paths.Log), 0700)
			os.WriteFile(rf.env.paths.Log, []byte("new build refused to serve\n"), 0600)
			rf.ctl.onBoot = func() error {
				if rf.ctl.boots == rf.bootsBefore+1 || restoreFails {
					rf.ctl.running = "sha256:wrong"
				}
				if arm == "prev tampered" {
					os.WriteFile(rf.env.replacePrevious()[0], []byte("tampered"), 0755)
				}
				return nil
			}
			code, msg := rf.run(rf.args...)
			prev := rf.env.replacePrevious()
			if arm == "prev tampered" {
				// A .prev that no longer matches the reviewed file is never installed.
				if code != 3 || rf.ctl.boots-rf.bootsBefore != 1 || serviceFileHash(rf.env.paths.Binary) != serviceFileHash(rf.source) ||
					!strings.Contains(msg, "restoring "+rf.env.paths.Binary+" from "+prev[0]+" failed: its sha256 differs") ||
					!strings.Contains(msg, "copy the .prev files") || rf.ctl.loaded {
					t.Fatalf("%d %s", code, msg)
				}
				t.Log(msg)
				return
			}
			if rf.ctl.boots-rf.bootsBefore != 2 || rf.opens != 1 {
				t.Fatalf("boots=%d opens=%d %s", rf.ctl.boots-rf.bootsBefore, rf.opens, msg)
			}
			rf.unchanged(t)
			for i, want := range []string{rf.oldBinary, rf.oldPlist, rf.oldRecord} {
				if serviceFileHash(prev[i]) != want {
					t.Fatalf("%s was not kept", prev[i])
				}
			}
			if !restoreFails {
				if code != 2 || !strings.Contains(msg, "replacement failed; the previous service ("+serviceShort(rf.oldBinary)+") was restored and is serving") ||
					!strings.Contains(msg, "new build refused to serve") || rf.ctl.running != rf.oldBinary || !rf.ctl.loaded {
					t.Fatalf("%d %s", code, msg)
				}
			} else if code != 3 || !strings.Contains(msg, "restoring the previous service failed too") || !strings.Contains(msg, prev[0]) ||
				!strings.Contains(msg, "the previous files are back in place") || rf.ctl.loaded {
				t.Fatalf("%d %s", code, msg)
			}
			if strings.Contains(msg, "World service replaced") || !strings.Contains(msg, "  why:") || !strings.Contains(msg, "  next:") {
				t.Fatal(msg)
			}
			t.Log(msg)
		})
	}
}

func TestHomeServiceReplaceDrainTimeout(t *testing.T) {
	rf := newReplaceFixture(t, "y\n")
	// The stopped process never lets go of its port, so nothing can serve there again.
	stopped, release := false, rf.ctl.onStop
	rf.ctl.onStop = func() { release(); stopped, rf.serving = true, false }
	rf.env.portFree = func(string) error {
		if stopped || rf.ctl.loaded {
			return errors.New("still draining")
		}
		return nil
	}
	code, msg := rf.run(rf.args...)
	if code != 3 || !strings.Contains(msg, "did not release its port or store") || !strings.Contains(msg, "no file was replaced") {
		t.Fatalf("%d %s", code, msg)
	}
	rf.unchanged(t)
}

func TestHomeServiceReplaceRefusesUnproven(t *testing.T) {
	for _, kind := range []string{"foreign build", "no record", "other store", "unproven free port", "no --replace"} {
		t.Run(kind, func(t *testing.T) {
			rf := newReplaceFixture(t, "y\n")
			args, contains := rf.args, "127.0.0.1:7644 is in use"
			switch kind {
			case "foreign build":
				rf.mismatch = true
			case "no record":
				os.Remove(rf.env.paths.Record)
			case "other store": // health proves the port but names another store: the lock refusal stays.
				rf.healthDB = filepath.Join(rf.home, "elsewhere.db")
				contains = "another process holds the writer lock on " + rf.db
			case "unproven free port":
				rf.mismatch = true
				rf.env.portFree = func(string) error { return nil }
				rf.ctl.onStop()
				contains = "provably this service: /v1/health at 127.0.0.1:7644 reports build other"
			case "no --replace":
				args = rf.serviceFixture.args
				contains = "service install --replace (one review stops"
			}
			rf.writes = nil
			code, msg := rf.run(args...)
			if code != 1 || !strings.Contains(msg, contains) || strings.Contains(rf.term.String(), "Proceed?") ||
				rf.ctl.stops != rf.stopsBefore || len(rf.writes) != 0 {
				t.Fatalf("%d %s writes=%v", code, msg, rf.writes)
			}
			if kind != "no record" {
				rf.unchanged(t)
			}
		})
	}
}

// promptHook runs fn when the prompt's answer is read, as another attended change would.
type promptHook struct {
	fn func()
	r  io.Reader
}

func (p *promptHook) Read(b []byte) (int, error) {
	if p.fn != nil {
		p.fn()
		p.fn = nil
	}
	return p.r.Read(b)
}

func TestHomeServiceReplaceChangedDuringPrompt(t *testing.T) {
	rf := newReplaceFixture(t, "")
	rf.term.r = &promptHook{fn: func() { os.WriteFile(rf.env.paths.Binary, []byte("changed meanwhile"), 0755) }, r: strings.NewReader("y\n")}
	code, msg := rf.run(rf.args...)
	if code != 1 || !strings.Contains(msg, "service changed during confirmation") || rf.ctl.stops != rf.stopsBefore || rf.ctl.boots != rf.bootsBefore {
		t.Fatalf("%d %s", code, msg)
	}
	if _, err := os.Stat(rf.env.replacePrevious()[0]); !errors.Is(err, os.ErrNotExist) {
		t.Fatal("kept a .prev for a refused replacement")
	}
}
