package store

import (
	"encoding/json"
	"errors"
	"testing"

	"github.com/sunholo-data/ailang-world/host/approval"
)

func TestOperatorHerdrReviewAbsent(t *testing.T) {
	h := OperatorHeartbeat{Catalogue: []byte(`{"sol":{}}`)}
	if got := h.HerdrReview(); got != (OperatorHerdrReview{Block: "executable"}) {
		t.Fatalf("absent _herdr must report only the executable blocker: %+v", got)
	}
}

func TestOperatorHerdrAdmission(t *testing.T) {
	for _, row := range []struct {
		name string
		fact approval.OperatorResolved
	}{
		{"missing-config-digest", approval.OperatorResolved{Name: "launch_destination", Value: "w472e4/w1/w1:p1/term_661a55834f43d1"}},
		{"missing-destination", approval.OperatorResolved{Name: "launch_herdr_config", Value: "sha256:" + hex64("fixture runner configuration")}},
	} {
		t.Run(row.name, func(t *testing.T) {
			facts := []approval.OperatorResolved{row.fact}
			f := newOperatorPinFixtureWithFacts(t, false, facts, startRecoveryTestContext(t))
			row := getOperator(t, f.c, f.in.Attempt.CAS.ID, pinNow)
			a, err := approval.DecodeOperatorAction(row.Action)
			if err != nil {
				t.Fatal(err)
			}
			a.Options.Headless = false
			a.Argv = approval.OperatorArgv(a.Kind, a.Episode, a.Options)
			proof := signOperatorPinAction(t, f.c, row, a)
			at := f.in.Attempt
			at.CAS.Digest, err = approval.OperatorSignatureDigest(a)
			if err != nil {
				t.Fatal(err)
			}
			before := f.snapshot(t)
			_, err = f.c.ReserveOperatorWorktree(f.ctx, at, "fixture-worktree", proof, func() int64 { return pinNow })
			f.assertRefused(t, before, err, ErrOperatorConflict)
		})
	}
}

func TestOperatorHerdrHandoff(t *testing.T) {
	digest := "sha256:" + hex64("fixture codex")
	destination := "w472e4/w1/w1:p1/term_661a55834f43d1"
	facts := []approval.OperatorResolved{
		{Name: "launch_binary_sha256", Value: digest},
		{Name: "launch_destination", Value: destination},
		{Name: "launch_herdr_config", Value: "sha256:" + hex64("fixture runner configuration")},
	}
	f := newOperatorPinFixtureWithFacts(t, false, facts, startRecoveryTestContext(t))
	id := f.in.Attempt.CAS.ID
	row := getOperator(t, f.c, id, pinNow)
	a, err := approval.DecodeOperatorAction(row.Action)
	if err != nil {
		t.Fatal(err)
	}
	a.Options.Headless = false
	a.Argv = approval.OperatorArgv(a.Kind, a.Episode, a.Options)
	f.proof = signOperatorPinAction(t, f.c, row, a)
	f.in.Attempt.CAS.Digest, err = approval.OperatorSignatureDigest(a)
	if err != nil {
		t.Fatal(err)
	}
	f.mint(t)
	now := func() int64 { return pinNow }
	for _, value := range []string{"files-identity", OperatorFilesPublished} {
		files, _, err := f.c.ReadOperatorFiles(f.ctx, id)
		if err != nil {
			t.Fatal(err)
		}
		if err := f.c.RecordOperatorFiles(f.ctx, files, value, f.proof, now); err != nil {
			t.Fatal(err)
		}
	}
	ready, err := f.c.ReadOperatorStartRecovery(f.ctx, id)
	if err != nil || ready.Window != OperatorStartPrepared {
		t.Fatalf("ready = %+v, %v", ready, err)
	}
	secret := [32]byte{1}
	if err := f.c.ReserveOperatorLaunch(f.ctx, ready, secret, f.proof, now); err != nil {
		t.Fatal(err)
	}
	key := OperatorStepKey{Action: ready.CAS, Kind: "herdr-handoff", Identity: destination, Owner: ready.Owner}
	step, err := f.c.OperatorStep(f.ctx, key)
	if err != nil || step.Phase != "reserved" || step.Version != 1 || len(step.Receipt) != 0 {
		t.Fatalf("pane must be durably reserved before send: %+v %v", step, err)
	}
	before := f.snapshot(t)
	f.assertRefused(t, before, f.c.ReserveOperatorLaunch(f.ctx, ready, secret, f.proof, now), ErrOperatorConflict)
	f.assertRefused(t, before, f.c.AuthorizeOperatorSpawn(f.ctx, id, [32]byte{2}, f.proof, now), ErrOperatorConflict)
	if _, _, err := f.c.ReadOperatorSpawnInput(f.ctx, id); err != nil {
		t.Fatal(err)
	}
	if err := f.c.AuthorizeOperatorSpawn(f.ctx, id, secret, f.proof, now); err != nil {
		t.Fatal(err)
	}
	f.assertRefused(t, f.snapshot(t), f.c.AuthorizeOperatorSpawn(f.ctx, id, secret, f.proof, now), ErrOperatorConflict)
	launch, err := f.c.ReadOperatorLaunch(f.ctx, id)
	if err != nil {
		t.Fatal(err)
	}
	receipt := OperatorLaunchReceipt{Run: id, Executable: digest, PID: 42, Birth: "fixture observed", Status: "launched"}
	if err := f.c.RecordOperatorLaunch(f.ctx, launch, receipt, nil, now()); err != nil {
		t.Fatal(err)
	}
	observed, err := f.c.OperatorStep(f.ctx, key)
	var got OperatorLaunchReceipt
	if err != nil || observed.Phase != "observed" || observed.Version != 2 || json.Unmarshal(observed.Receipt, &got) != nil || got != receipt {
		t.Fatalf("exact World receipt: %+v %v", observed, err)
	}
	launch, err = f.c.ReadOperatorLaunch(f.ctx, id)
	if err != nil {
		t.Fatal(err)
	}
	receipt.Status = "stopped"
	f.assertRefused(t, f.snapshot(t), f.c.RecordOperatorLaunch(f.ctx, launch, receipt, &EpisodeLaunch{Mode: "headless"}, now()), ErrOperatorConflict)
	if err := f.c.RecordOperatorLaunch(f.ctx, launch, receipt, &EpisodeLaunch{Mode: "interactive"}, now()); err != nil {
		t.Fatal(err)
	}
	if _, _, err := f.c.ReadOperatorSpawnInput(f.ctx, id); !errors.Is(err, ErrOperatorConflict) {
		t.Fatalf("completed ticket replay: %v", err)
	}
}
