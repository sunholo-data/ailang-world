package main

import (
	"path/filepath"
	"strings"
	"testing"

	"github.com/sunholo-data/ailang-world/host/archive"
	"github.com/sunholo-data/ailang-world/host/hashref"
	"github.com/sunholo-data/ailang-world/host/store"
	"github.com/sunholo-data/ailang-world/host/transitionreg"
	"github.com/sunholo-data/ailang-world/host/why"
)

func genesisFlags(t *testing.T) map[string]string {
	t.Helper()
	return map[string]string{"store": filepath.Join(t.TempDir(), "world.db"), "ailang-bin": fakeInterpreter(t)}
}

// driveGenesis runs the verb at a satisfied terminal, typing the right phrase.
func driveGenesis(t *testing.T, flags map[string]string) armResult {
	t.Helper()
	return drive(t, invocation{verb: "genesis", flags: flags}, "commit genesis world to "+flags["store"]+"\n", noEnv, satisfiedProbe(t))
}

func openGenesisStore(t *testing.T, path string) *store.Store {
	t.Helper()
	db, err := store.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = db.Close() })
	return db
}

// requireNoGenesisWrite asserts the store has neither a world nor an epoch registry.
func requireNoGenesisWrite(t *testing.T, path string) {
	t.Helper()
	db := openGenesisStore(t, path)
	if head, ok, err := db.SelectedHead(boundedTestContext(t)); err != nil || ok {
		t.Fatalf("selected head = (%s, %v, %v), want none", head, ok, err)
	}
	if head, ok, err := db.GetRegistryHead(boundedTestContext(t), store.EpochRegistryV1); err != nil || ok {
		t.Fatalf("epoch registry head = (%s, %v, %v), want none", head, ok, err)
	}
}

func TestGenesisCommitsEntryZeroOnAFreshStore(t *testing.T) {
	flags := genesisFlags(t)
	res := driveGenesis(t, flags)
	if res.code != exitOK {
		t.Fatalf("genesis = (%d, %q, %q), want exit 0", res.code, res.stdout, res.stderr)
	}
	db := openGenesisStore(t, flags["store"])
	ctx := boundedTestContext(t)
	head, ok, err := db.SelectedHead(ctx)
	if err != nil || !ok {
		t.Fatalf("SelectedHead = (%v, %v), want the genesis world", ok, err)
	}
	entry, ok, err := db.GetLogEntry(ctx, 0)
	if err != nil || !ok {
		t.Fatalf("GetLogEntry(0) = (%v, %v)", ok, err)
	}
	world, ok, err := db.GetWorld(ctx, head)
	if err != nil || !ok || world.Revision != 0 || world.LogHead != entry.EntryHash {
		t.Fatalf("world = %+v (%v, %v), want revision 0 at entry 0's hash", world, ok, err)
	}
	if entry.Header.EntryIndex != 0 || entry.Header.SemanticsEpoch != 1 || entry.Header.WrittenBy != genesisWrittenBy {
		t.Fatalf("entry header = %+v", entry.Header)
	}
	if _, err := archive.New(flags["store"]).Resolve(entry.Header.Interpreter); err != nil {
		t.Fatalf("entry 0 names an interpreter that is not archived: %v", err)
	}
	// What `why 0` checks: the transition object resolves and hashes to its ref.
	obj, ok, err := db.GetObject(ctx, entry.TransitionRef)
	if err != nil || !ok || obj.SemanticID != "world/genesis/v1" || hashref.SumSHA256(obj.Payload) != entry.TransitionRef {
		t.Fatalf("transition object = %+v (%v, %v)", obj, ok, err)
	}
	// Both refs are recomputable from the stored rows alone.
	h := entry.Header
	if got := why.SumJSON(why.EntryWire{EntryIndex: h.EntryIndex, SemanticsEpoch: h.SemanticsEpoch, TransitionFn: h.TransitionFn.String(),
		Interpreter: h.Interpreter.String(), PrevEntryHash: h.PrevEntryHash.String(), WrittenBy: h.WrittenBy, TransitionRef: entry.TransitionRef.String()}); got != entry.EntryHash.String() {
		t.Fatalf("recomputed entry hash %s, stored %s", got, entry.EntryHash)
	}
	if got := why.SumJSON(why.WorldWire{Revision: world.Revision, StateRoot: world.StateRoot.String(), LogHead: world.LogHead.String()}); got != head.String() {
		t.Fatalf("recomputed world ref %s, selected %s", got, head)
	}
	for _, want := range []string{"selectedHead " + head.String(), entry.EntryHash.String(), "bootstrapped semantics epoch 1"} {
		if !strings.Contains(res.stdout, want) {
			t.Errorf("stdout lacks %q:\n%s", want, res.stdout)
		}
	}
}

// The same interpreter gives the same genesis world in another store, including
// one named by --interpreter-ref whose registry already nominates the release.
func TestGenesisIsDeterministicAndAcceptsAnArchivedRef(t *testing.T) {
	first := genesisFlags(t)
	if res := driveGenesis(t, first); res.code != exitOK {
		t.Fatalf("first genesis = (%d, %q)", res.code, res.stderr)
	}
	second := map[string]string{"store": filepath.Join(t.TempDir(), "world.db")}
	ref, err := archive.New(second["store"]).Archive(first["ailang-bin"])
	if err != nil {
		t.Fatal(err)
	}
	second["interpreter-ref"] = ref.String()
	bootstrapEpochRegistry(t, second["store"], "test-interpreter-version")
	res := driveGenesis(t, second)
	if res.code != exitOK || strings.Contains(res.stdout, "bootstrapped") {
		t.Fatalf("second genesis = (%d, %q, %q), want exit 0 on the existing registry", res.code, res.stdout, res.stderr)
	}
	a, _, _ := openGenesisStore(t, first["store"]).SelectedHead(boundedTestContext(t))
	b, _, _ := openGenesisStore(t, second["store"]).SelectedHead(boundedTestContext(t))
	if a.IsZero() || a != b {
		t.Fatalf("genesis heads differ: %s and %s", a, b)
	}
}

func TestGenesisRefusesAStoreWithAHead(t *testing.T) {
	flags := genesisFlags(t)
	if res := driveGenesis(t, flags); res.code != exitOK {
		t.Fatalf("first genesis = (%d, %q)", res.code, res.stderr)
	}
	res := driveGenesis(t, flags)
	head, _, err := openGenesisStore(t, flags["store"]).SelectedHead(boundedTestContext(t))
	if err != nil {
		t.Fatal(err)
	}
	if res.code != exitStop || stopLine(res.stderr) != "STOP fence=store reason=already-has-head" || !strings.Contains(res.stderr, head.String()) {
		t.Fatalf("second genesis = (%d, %q), want STOP naming the head %s", res.code, res.stderr, head)
	}
	if strings.Contains(res.stdout, "Type exactly") {
		t.Fatalf("the operator was asked to type before the refusal: %q", res.stdout)
	}
}

func TestGenesisFences(t *testing.T) {
	flags := genesisFlags(t)
	right := genesisPhrase(flags["store"]) + "\n"
	inv := invocation{verb: "genesis", flags: flags}
	live := invocation{verb: "genesis", flags: flags, bools: []string{"live"}}
	for _, c := range []struct {
		name string
		res  armResult
		want string
	}{
		{"no terminal", drive(t, inv, right, noEnv, noTTYProbe(t)), "STOP fence=tty reason=no-controlling-terminal"},
		{"ci", drive(t, inv, right, ciEnv, satisfiedProbe(t)), "STOP fence=ci reason=ci"},
		{"live", drive(t, live, right, noEnv, satisfiedProbe(t)), "STOP fence=mode reason=genesis-is-read-only"},
		{"package phrase", drive(t, inv, attendedPhrase+"\n", noEnv, satisfiedProbe(t)), "STOP fence=confirmation reason=mismatch"},
		{"other store", drive(t, inv, genesisPhrase(flags["store"]+".other")+"\n", noEnv, satisfiedProbe(t)), "STOP fence=confirmation reason=mismatch"},
	} {
		if c.res.code != exitStop || stopLine(c.res.stderr) != c.want {
			t.Errorf("%s = (%d, %q), want %q", c.name, c.res.code, c.res.stderr, c.want)
		}
	}
	for name, extra := range map[string]map[string]string{
		"neither pin": {},
		"both pins":   {"ailang-bin": flags["ailang-bin"], "interpreter-ref": "sha256:" + strings.Repeat("ab", 32)},
	} {
		extra["store"] = flags["store"]
		if res := driveGenesis(t, extra); res.code != exitUsage || strings.Contains(res.stdout, "Type exactly") {
			t.Errorf("%s = (%d, %q, %q), want usage before the prompt", name, res.code, res.stdout, res.stderr)
		}
	}
	requireNoGenesisWrite(t, flags["store"])
}

func TestGenesisWriterLockedNamesTheService(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	flags := genesisFlags(t)
	openGenesisStore(t, flags["store"])
	writeLockHelpRecord(t, home, flags["store"], false)
	assertServiceWriterRefusal(t, "genesis", driveGenesis(t, flags))
}

// An existing registry is never rewritten: a release it does not nominate, or
// nominates twice, commits no world.
func TestGenesisNeedsOneNominatingEpoch(t *testing.T) {
	t.Run("unnominated", func(t *testing.T) {
		flags := genesisFlags(t)
		bootstrapEpochRegistry(t, flags["store"], "some-other-release")
		requireGenesisEpochRefusal(t, flags)
	})
	t.Run("ambiguous", func(t *testing.T) {
		const release = "test-interpreter-version"
		flags := genesisFlags(t)
		bootstrapEpochRegistry(t, flags["store"], release)
		db, err := store.Open(flags["store"])
		if err != nil {
			t.Fatal(err)
		}
		ctx := boundedTestContext(t)
		reg, head, _, err := transitionreg.LoadEpochRegistry(ctx, db)
		if err != nil {
			t.Fatal(err)
		}
		// Nominate refuses a second nomination, so write the revision directly.
		two := reg.Epochs[0]
		two.Epoch = 2
		reg.Epochs = append(reg.Epochs, two)
		payload, err := reg.Encode()
		if err != nil {
			t.Fatal(err)
		}
		obj := store.Object{Hash: hashref.SumSHA256(payload), InterfaceHash: hashref.SumSHA256([]byte(store.EpochRegistryV1)),
			SemanticID: store.EpochRegistryV1, Provenance: "genesis_test", Payload: payload}
		if err := db.PutObject(ctx, obj); err != nil {
			t.Fatal(err)
		}
		if err := db.SetRegistryHead(ctx, store.EpochRegistryV1, obj.Hash); err != nil {
			t.Fatalf("move the head from %s: %v", head, err)
		}
		if err := db.Close(); err != nil {
			t.Fatal(err)
		}
		requireGenesisEpochRefusal(t, flags)
	})
}

func requireGenesisEpochRefusal(t *testing.T, flags map[string]string) {
	t.Helper()
	before := epochRegistryHead(t, flags["store"])
	res := driveGenesis(t, flags)
	if res.code != exitError || !strings.Contains(res.stderr, "nominated by exactly one epoch") {
		t.Fatalf("genesis = (%d, %q), want exit 1 refusing the epoch", res.code, res.stderr)
	}
	if after := epochRegistryHead(t, flags["store"]); after != before {
		t.Fatalf("the refusal moved the epoch registry: %s -> %s", before, after)
	}
	db := openGenesisStore(t, flags["store"])
	if _, ok, err := db.SelectedHead(boundedTestContext(t)); err != nil || ok {
		t.Fatalf("a refused genesis selected a head (%v, %v)", ok, err)
	}
}
