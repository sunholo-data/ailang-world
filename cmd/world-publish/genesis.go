package main

import (
	"context"
	"fmt"
	"io"
	"time"

	"github.com/sunholo-data/ailang-world/host/archive"
	"github.com/sunholo-data/ailang-world/host/hashref"
	"github.com/sunholo-data/ailang-world/host/store"
	"github.com/sunholo-data/ailang-world/host/transitionreg"
	"github.com/sunholo-data/ailang-world/host/why"
)

const (
	// genesisSemanticID names the one object a genesis commit carries.
	genesisSemanticID = "world/genesis/v1"
	// genesisPayload is that object's fixed content.
	genesisPayload = `{"semanticId":"world/genesis/v1","revision":0}`
	// genesisWrittenBy is the entry header's WrittenBy and the object's provenance.
	genesisWrittenBy = "world-publish:genesis"
	// genesisStepBudget bounds each of the verb's two store phases (the pre-gate
	// read and the post-gate write); no budget runs while the operator types.
	genesisStepBudget = 10 * time.Second
)

// runGenesis is the local, attended, single-writer commit of a store's first
// world: log entry 0, observing no head. Like `transitions` it is not the
// network package publish, so --live is refused. A store that already has a
// world is refused before anyone is asked to type.
func runGenesis(opts options, in io.Reader, out, errw io.Writer, env environment) int {
	if serr := refuseLiveOnReadOnlyVerb("genesis", opts.live); serr != nil {
		return report(errw, serr)
	}
	if serr := requireStorePath(opts.store); serr != nil {
		return report(errw, serr)
	}
	if (opts.ailangBin == "") == (opts.interpreterRef == "") {
		fmt.Fprintln(errw, "world-publish genesis: pass exactly one of --ailang-bin <path> or --interpreter-ref <ref>")
		return exitUsage
	}
	fail := func(err error) int {
		fmt.Fprintln(errw, "world-publish genesis: "+err.Error())
		return exitError
	}

	db, err := store.Open(opts.store)
	if err != nil {
		if store.IsWriterAlreadyActive(err) {
			for _, line := range writerLockHelp("genesis", opts.store) {
				fmt.Fprintln(errw, line)
			}
		}
		return report(errw, storeOpenFailed(opts.store, err))
	}
	defer func() { _ = db.Close() }()

	readCtx, cancelRead := context.WithTimeout(context.Background(), genesisStepBudget)
	defer cancelRead()
	head, ok, err := db.SelectedHead(readCtx)
	if err != nil {
		return fail(err)
	}
	if ok {
		return report(errw, &stopError{Fence: fenceStore, Reason: "already-has-head",
			Detail: fmt.Sprintf("%s already has a world (selected head %s); genesis is only a store's first commit, and nothing was written", opts.store, head)})
	}

	// THE GATE: the fence stack `transitions` uses, with a phrase for THIS write.
	if serr := requireAttendedLocalWrite(in, out, env.getenv, env.probe(),
		"Type exactly, to commit the LOCAL genesis world (log entry 0) to this store:",
		genesisPhrase(opts.store)); serr != nil {
		return report(errw, serr)
	}

	arch := archive.New(opts.store)
	interpreter, err := pinnedInterpreter(opts, arch, errw)
	if err != nil {
		return fail(err)
	}
	writeCtx, cancelWrite := context.WithTimeout(context.Background(), genesisStepBudget)
	defer cancelWrite()
	if err := bootstrapFreshEpoch(writeCtx, db, arch, interpreter, out); err != nil {
		return fail(err)
	}
	epochs, release, err := transitionreg.NewPublisher(db, arch).EpochsForInterpreter(writeCtx, interpreter)
	if err != nil {
		return fail(err)
	}
	if len(epochs) != 1 {
		return fail(fmt.Errorf("interpreter release %q must be nominated by exactly one epoch in %s, and is nominated by %v; no world was committed",
			release, transitionreg.EpochRegistrySemanticID, epochs))
	}
	commit, err := genesisCommit(interpreter, epochs[0])
	if err != nil {
		return fail(err)
	}
	if err := db.Commit(writeCtx, commit); err != nil {
		return fail(err)
	}
	fmt.Fprintf(out, "committed the genesis world to %s\n", opts.store)
	fmt.Fprintf(out, "  selectedHead %s\n", commit.NextWorld.Ref)
	fmt.Fprintf(out, "  entry 0      %s (semantics epoch %d, interpreter %s)\n", commit.Entry.EntryHash, epochs[0], interpreter)
	return exitOK
}

// genesisPhrase is the line an operator types to confirm the genesis commit. It
// names the store, so it cannot be reused for another one.
func genesisPhrase(storePath string) string {
	return "commit genesis world to " + storePath
}

// genesisCommit is the genesis world for an interpreter and its epoch. It is
// pure: the same two inputs give the same bytes and refs in every store. The
// entry hash and world ref use the coordinator's canonical encodings, through
// host/why, which recomputes them.
func genesisCommit(interpreter hashref.HashRef, epoch int64) (store.Commit, error) {
	obj := store.Object{
		Hash:          hashref.SumSHA256([]byte(genesisPayload)),
		InterfaceHash: hashref.SumSHA256([]byte(genesisSemanticID)),
		SemanticID:    genesisSemanticID, Provenance: genesisWrittenBy, Payload: []byte(genesisPayload),
	}
	// Entry 0 has no predecessor, but the store requires a real content address.
	header := store.LogHeader{
		EntryIndex: 0, SemanticsEpoch: epoch, TransitionFn: obj.Hash, Interpreter: interpreter,
		PrevEntryHash: hashref.SumSHA256([]byte("genesis")), WrittenBy: genesisWrittenBy,
	}
	entryHash, err := hashref.Parse(why.SumJSON(why.EntryWire{
		EntryIndex: header.EntryIndex, SemanticsEpoch: header.SemanticsEpoch,
		TransitionFn: header.TransitionFn.String(), Interpreter: header.Interpreter.String(),
		PrevEntryHash: header.PrevEntryHash.String(), WrittenBy: header.WrittenBy,
		TransitionRef: obj.Hash.String(),
	}))
	if err != nil {
		return store.Commit{}, fmt.Errorf("genesis entry hash: %w", err)
	}
	world := store.World{Revision: 0, StateRoot: obj.Hash, LogHead: entryHash}
	world.Ref, err = hashref.Parse(why.SumJSON(why.WorldWire{
		Revision: world.Revision, StateRoot: world.StateRoot.String(), LogHead: world.LogHead.String(),
	}))
	if err != nil {
		return store.Commit{}, fmt.Errorf("genesis world ref: %w", err)
	}
	return store.Commit{
		Objects: []store.Object{obj}, NextWorld: world,
		Entry: store.LogEntry{Header: header, EntryHash: entryHash, TransitionRef: obj.Hash},
	}, nil
}
