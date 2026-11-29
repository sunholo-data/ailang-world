package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/sunholo-data/ailang-world/host/pins"
	"github.com/sunholo-data/ailang-world/host/transitionreg"
)

func writeServiceVerdict(t *testing.T, dir, release string, golden, allPass bool) string {
	t.Helper()
	path := filepath.Join(dir, fmt.Sprintf("verdict-%s-%t-%t.json", release, golden, allPass))
	b, _ := json.Marshal(map[string]any{
		"schema": pins.VerdictSchema, "release": release, "platform": "darwin/arm64",
		"binary_sha256": strings.Repeat("a", 64), "tarball_sha256": strings.Repeat("b", 64),
		"golden_identical": golden, "checks": []map[string]any{{"name": "replay", "pass": allPass}},
		"all_pass": allPass, "produced_at": "2026-11-29T00:00:00Z"})
	if err := os.WriteFile(path, b, 0600); err != nil {
		t.Fatal(err)
	}
	return path
}

func serviceTestRegistry(t *testing.T, candidates ...string) transitionreg.EpochRegistry {
	t.Helper()
	var r transitionreg.EpochRegistry
	b, _ := json.Marshal(map[string]any{"semantic_id": transitionreg.EpochRegistrySemanticID, "epochs": []map[string]any{{"epoch": 1, "candidates": candidates}}})
	if err := json.Unmarshal(b, &r); err != nil {
		t.Fatal(err)
	}
	return r
}

// nominationRun is what the world-publish seam saw when it ran.
type nominationRun struct {
	args                []string
	stops, boots        int
	binary, plist       string
	liveWritesBeforeRun []string
}

type nominateFixture struct {
	*replaceFixture
	verdict, worldPublish, argvFile string
	registry                        transitionreg.EpochRegistry
	registryFound                   bool
	registryErr                     error
	runs                            []nominationRun
}

// newNominateFixture stages a loaded replace (or, with loaded false, a first install)
// whose interpreter pin the store's registry does not admit yet. world-publish is a
// real script run through the production subprocess seam; it records its argv and
// exits with exit.
func newNominateFixture(t *testing.T, loaded bool, exit int) *nominateFixture {
	t.Helper()
	var rf *replaceFixture
	if loaded {
		rf = newReplaceFixture(t, "y\n")
	} else {
		f := newServiceFixture(t)
		rf = &replaceFixture{serviceFixture: f, args: append([]string(nil), f.args...), term: &upgradeTerm{r: strings.NewReader("y\n")}}
		f.env.terminal.openTerminal = func() (io.ReadWriteCloser, error) { rf.opens++; return rf.term, nil }
	}
	nf := &nominateFixture{replaceFixture: rf, registry: serviceTestRegistry(t, "AILANG v0.0.1"), registryFound: true}
	dir := t.TempDir()
	nf.verdict = writeServiceVerdict(t, dir, interpreterRelease, true, true)
	nf.argvFile = filepath.Join(dir, "argv")
	nf.worldPublish = filepath.Join(dir, "world-publish")
	quoted := "'" + strings.ReplaceAll(nf.argvFile, "'", "'\\''") + "'"
	script := fmt.Sprintf("#!/bin/sh\nprintf '%%s\\n' \"$@\" > %s\necho nominated-by-stub\necho STOP fence=stub reason=refused >&2\nexit %d\n", quoted, exit)
	if err := os.WriteFile(nf.worldPublish, []byte(script), 0755); err != nil {
		t.Fatal(err)
	}
	rf.env.epochRegistry = func(db string) (transitionreg.EpochRegistry, bool, error) {
		return nf.registry, nf.registryFound, nf.registryErr
	}
	rf.env.worldPublish = func(bin string, args []string, home string) ([]byte, error) {
		run := nominationRun{args: args, stops: rf.ctl.stops - rf.stopsBefore, boots: rf.ctl.boots - rf.bootsBefore,
			binary: serviceFileHash(rf.env.paths.Binary), plist: serviceFileHash(rf.env.paths.Plist)}
		for _, p := range rf.writes {
			if p == rf.env.paths.Binary || p == rf.env.paths.Plist || p == rf.env.paths.Record {
				run.liveWritesBeforeRun = append(run.liveWritesBeforeRun, p)
			}
		}
		nf.runs = append(nf.runs, run)
		return serviceWorldPublish(bin, args, home)
	}
	rf.args = append(rf.args, "--nominate-candidate", nf.verdict, "--world-publish", nf.worldPublish)
	rf.writes = nil
	return nf
}

func (nf *nominateFixture) wantArgs() []string {
	return []string{"epoch", "nominate", "--store", nf.db, "--release", interpreterRelease, "--candidate",
		"--gate-verdict", nf.verdict, "--binary", filepath.Join(nf.home, "interpreter", "ailang")}
}

func TestHomeServiceReplaceNominatesInTheStoppedWindow(t *testing.T) {
	nf := newNominateFixture(t, true, 0)
	code, msg := nf.run(nf.args...)
	if code != 0 || !strings.Contains(msg, "World service replaced") || !strings.Contains(msg, "nominated-by-stub") {
		t.Fatalf("%d %s", code, msg)
	}
	if nf.opens != 1 || strings.Count(nf.term.String(), "Proceed? [y/N]") != 1 || len(nf.runs) != 1 {
		t.Fatalf("opens=%d runs=%d\n%s", nf.opens, len(nf.runs), nf.term.String())
	}
	run := nf.runs[0]
	if run.stops != 1 || run.boots != 0 || run.binary != nf.oldBinary || run.plist != nf.oldPlist || len(run.liveWritesBeforeRun) != 0 {
		t.Fatalf("the nomination did not run after the stop and before the writes: %+v", run)
	}
	if strings.Join(run.args, "\x00") != strings.Join(nf.wantArgs(), "\x00") {
		t.Fatalf("argv %q, want %q", run.args, nf.wantArgs())
	}
	got, err := os.ReadFile(nf.argvFile)
	if err != nil || string(got) != strings.Join(nf.wantArgs(), "\n")+"\n" {
		t.Fatalf("world-publish received %q (%v)", got, err)
	}
	if nf.ctl.boots-nf.bootsBefore != 1 || serviceFileHash(nf.env.paths.Binary) != serviceFileHash(nf.source) {
		t.Fatal("the new service was not booted on the new files")
	}
	command := nf.worldPublish + " " + strings.Join(nf.wantArgs(), " ")
	for _, want := range []string{command, "skipped if the store's epoch registry already admits " + interpreterRelease} {
		if !strings.Contains(nf.term.String(), want) {
			t.Fatalf("review lacks %q:\n%s", want, nf.term.String())
		}
	}
	t.Logf("review:\n%s\nresult:\n%s", nf.term.String(), msg)
}

func TestHomeServiceNominationSkipped(t *testing.T) {
	rel, _ := pins.Current().Lookup(interpreterRelease)
	for _, arm := range []string{"already admitted", "no registry"} {
		t.Run(arm, func(t *testing.T) {
			nf := newNominateFixture(t, true, 0)
			want := "already admits " + interpreterRelease
			if arm == "already admitted" {
				nf.registry = serviceTestRegistry(t, "AILANG v0.0.1", rel.Version)
			} else {
				nf.registryFound, want = false, "no epoch registry yet"
			}
			code, msg := nf.run(nf.args...)
			if code != 0 || len(nf.runs) != 0 || !strings.Contains(msg, "epoch nomination skipped: ") || !strings.Contains(msg, want) {
				t.Fatalf("%d runs=%d %s", code, len(nf.runs), msg)
			}
			if _, err := os.Stat(nf.argvFile); !errors.Is(err, os.ErrNotExist) {
				t.Fatal("world-publish ran")
			}
		})
	}
}

func TestHomeServiceNominationRefusedRestoresTheOldService(t *testing.T) {
	for _, arm := range []string{"nonzero exit", "registry unreadable"} {
		t.Run(arm, func(t *testing.T) {
			nf := newNominateFixture(t, true, 3)
			want := "STOP fence=stub reason=refused"
			if arm == "registry unreadable" {
				nf.registryErr, want = errors.New("disk on fire"), "cannot read the store's epoch registry: disk on fire"
			}
			code, msg := nf.run(nf.args...)
			if code != 2 || !strings.Contains(msg, "the previous service ("+serviceShort(nf.oldBinary)+") was restored and is serving") ||
				!strings.Contains(msg, "the epoch nomination was refused: ") || !strings.Contains(msg, want) {
				t.Fatalf("%d %s", code, msg)
			}
			nf.unchanged(t)
			for _, p := range nf.writes {
				if p == nf.env.paths.Binary || p == nf.env.paths.Plist || p == nf.env.paths.Record {
					t.Fatalf("a refused nomination wrote %s", p)
				}
			}
			if nf.ctl.stops-nf.stopsBefore != 1 || nf.ctl.boots-nf.bootsBefore != 1 || nf.ctl.running != nf.oldBinary {
				t.Fatalf("stops=%d boots=%d", nf.ctl.stops-nf.stopsBefore, nf.ctl.boots-nf.bootsBefore)
			}
		})
	}
}

func TestHomeServiceNominatedThenBootFailsSaysTheRegistryKeepsIt(t *testing.T) {
	nf := newNominateFixture(t, true, 0)
	nf.ctl.onBoot = func() error {
		if nf.ctl.boots == nf.bootsBefore+1 {
			nf.ctl.running = "sha256:wrong"
		}
		return nil
	}
	code, msg := nf.run(nf.args...)
	if code != 2 || len(nf.runs) != 1 || !strings.Contains(msg, "was restored and is serving") ||
		!strings.Contains(msg, "keeps the "+interpreterRelease+" nomination (it is append-only, so there is no undo); the previous interpreter stays admitted") {
		t.Fatalf("%d %s", code, msg)
	}
	nf.unchanged(t)
}

func TestHomeServiceNominationRefusedBeforeThePrompt(t *testing.T) {
	for _, arm := range []string{"other release", "goldens differ", "not all pass", "malformed", "verdict only", "world-publish only", "relative", "world-publish missing"} {
		t.Run(arm, func(t *testing.T) {
			nf := newNominateFixture(t, true, 0)
			dir := t.TempDir()
			args := append([]string(nil), nf.args[:len(nf.args)-4]...)
			verdict, wp, want := nf.verdict, nf.worldPublish, ""
			switch arm {
			case "other release":
				verdict, want = writeServiceVerdict(t, dir, "v0.0.1", true, true), "is for v0.0.1; the interpreter pin is "+interpreterRelease
			case "goldens differ":
				verdict, want = writeServiceVerdict(t, dir, interpreterRelease, false, true), "--new-epoch nomination, which is attended"
			case "not all pass":
				verdict, want = writeServiceVerdict(t, dir, interpreterRelease, true, false), "did not pass every check"
			case "malformed":
				verdict = filepath.Join(dir, "bad.json")
				os.WriteFile(verdict, []byte(`{"schema":"nope"}`), 0600)
				want = "is not a " + pins.VerdictSchema + " verdict"
			case "verdict only":
				wp, want = "", "given together or not at all"
			case "world-publish only":
				verdict, want = "", "given together or not at all"
			case "relative":
				wp, want = "world-publish", "must be absolute paths"
			case "world-publish missing":
				wp, want = filepath.Join(dir, "absent"), "is not a regular file"
			}
			if verdict != "" {
				args = append(args, "--nominate-candidate", verdict)
			}
			if wp != "" {
				args = append(args, "--world-publish", wp)
			}
			code, msg := nf.run(args...)
			if code != 1 || !strings.Contains(msg, "refusing the epoch nomination") || !strings.Contains(msg, want) ||
				strings.Contains(nf.term.String(), "Proceed?") || nf.ctl.stops != nf.stopsBefore || len(nf.writes) != 0 || len(nf.runs) != 0 {
				t.Fatalf("%d %s writes=%v", code, msg, nf.writes)
			}
			nf.unchanged(t)
		})
	}
}

func TestHomeServiceFirstInstallNominatesBeforeTheFirstBoot(t *testing.T) {
	nf := newNominateFixture(t, false, 0)
	code, msg := nf.run(nf.args...)
	if code != 0 || len(nf.runs) != 1 || nf.runs[0].boots != 0 || nf.runs[0].binary != "" || len(nf.runs[0].liveWritesBeforeRun) != 0 {
		t.Fatalf("%d runs=%+v %s", code, nf.runs, msg)
	}
	if strings.Join(nf.runs[0].args, "\x00") != strings.Join(nf.wantArgs(), "\x00") || nf.ctl.boots != 1 {
		t.Fatalf("%q boots=%d", nf.runs[0].args, nf.ctl.boots)
	}

	refused := newNominateFixture(t, false, 3)
	code, msg = refused.run(refused.args...)
	if code != 2 || !strings.Contains(msg, "the epoch nomination was refused") || !strings.Contains(msg, "no service file was written") || refused.ctl.boots != 0 {
		t.Fatalf("%d %s", code, msg)
	}
	for _, p := range []string{refused.env.paths.Binary, refused.env.paths.Plist, refused.env.paths.Record} {
		if _, err := os.Stat(p); !errors.Is(err, os.ErrNotExist) {
			t.Fatalf("a refused nomination wrote %s", p)
		}
	}
}

// The production registry reader opens the store read-only: a missing store and a
// store without a head both report no registry.
func TestServiceEpochRegistryReader(t *testing.T) {
	db := filepath.Join(t.TempDir(), "world.db")
	if _, found, err := serviceEpochRegistry(db); found || err != nil {
		t.Fatalf("missing store: %t %v", found, err)
	}
	closeStore, err := storeForServiceTest(db)
	if err != nil {
		t.Fatal(err)
	}
	closeStore()
	if _, found, err := serviceEpochRegistry(db); found || err != nil {
		t.Fatalf("fresh store: %t %v", found, err)
	}
}
