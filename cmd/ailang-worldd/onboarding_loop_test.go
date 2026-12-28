package main

import (
	"bytes"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sync/atomic"
	"testing"
	"time"

	"github.com/sunholo-data/ailang-world/host/approval"
	"github.com/sunholo-data/ailang-world/host/store"
)

func init() {
	onboardingProposalSubtests = append(onboardingProposalSubtests, struct {
		name string
		fn   func(*testing.T)
	}{"once", testOnboardingProposalOnce})
}

func testOnboardingProposalOnce(t *testing.T) {
	if realServiceEnv().onboardingLoop {
		t.Fatal("production serviceEnv enabled onboardingLoop by default")
	}

	runLoopTicks := func(t *testing.T, pf *onboardingPublishFixture, nonce string, n int, hooks *onboardingPublishHooks) int {
		t.Helper()
		e := pf.env
		e.onboardingLoop = true
		e.onboardingHooks = hooks
		e.operatorCatalogue = func(c runnerConfig) []byte {
			cat, _ := json.Marshal(map[string]any{
				store.OperatorOnboardingCatalogueKey: store.OperatorOnboardingCapability{
					Kind:   approval.OnboardingProfilePropose,
					Policy: pf.pol.Digest,
				},
			})
			return cat
		}
		ticks := make(chan time.Time, n)
		for range n - 1 {
			ticks <- time.Unix(pf.clock.Load(), 0)
		}
		close(ticks)
		r, err := readServiceRecord(e.paths)
		if err != nil {
			t.Fatal(err)
		}
		hb := store.OperatorHeartbeat{
			Owner:     store.OperatorOwner{Nonce: nonce},
			Protocol:  store.OperatorRunnerProtocol,
			Build:     pf.pol.Service.Build,
			Readiness: "start",
		}
		return e.runOperatorPreparationLoop(io.Discard, pf.config, hb, operatorStartSource{workspace: r.Workspace, clock: e.terminal.now}, nil, ticks, pf.lock)
	}

	t.Run("double_tap_lost_link_reply_and_reconnect_publishes_once", func(t *testing.T) {
		pf := newOnboardingPublishFixture(t)
		repoDir := filepath.Join(pf.root.Path, "onceproj")
		_ = os.MkdirAll(repoDir, 0700)
		_ = os.WriteFile(filepath.Join(repoDir, "go.mod"), []byte("module example.com/onceproj\n\ngo 1.26\n"), 0600)
		id, opID := "oa-00000000000000000000000000000101", "00000000000000000000000000000101"
		if err := runnerWrite(pf.pol.Store, func(wr *store.Credentials) error {
			_, err := wr.RequestOnboardingDraft(pf.ctx, store.OnboardingRequest{
				ID: id, OperationID: opID, Kind: approval.OnboardingProfilePropose,
				Store: pf.pol.Store, DestinationID: pf.pol.ProfilesID,
				Target: "onceproj.proposed.json",
				Input:  []byte(fmt.Sprintf(`{"checkout":%q,"project":"onceproj"}`, repoDir)),
			}, pf.clock.Load())
			return err
		}); err != nil {
			t.Fatal(err)
		}

		// Tick 1 freezes the draft through the real preparation loop.
		if rc := runLoopTicks(t, pf, "runner-1", 1, nil); rc != exitOK {
			t.Fatalf("draft tick rc=%d", rc)
		}
		frozen := pf.readRow(t, id)
		if frozen.State != "requested" {
			t.Fatalf("after tick 1 state=%q, want requested", frozen.State)
		}

		// Double-tap confirmation with the same assertion bytes.
		beforeCount := pf.passkeySignCount(t)
		digest := [32]byte(frozen.Digest.V)
		msgHash, err := approval.OnboardingActionMessageHash(digest, [32]byte(frozen.Challenge.V), frozen.ExpiresAt)
		if err != nil {
			t.Fatal(err)
		}
		assertion := pf.key.Assert("http://localhost:7644", "localhost", msgHash, beforeCount+1)
		for tap := range 2 {
			if err := runnerWrite(pf.pol.Store, func(wr *store.Credentials) error {
				_, cerr := wr.ConfirmOnboarding(pf.ctx, store.OperatorCAS{ID: frozen.ID, Generation: frozen.Generation, Digest: digest}, assertion, pf.clock.Load())
				return cerr
			}); err != nil {
				t.Fatalf("tap %d: %v", tap, err)
			}
		}
		if gotCount := pf.passkeySignCount(t); gotCount != beforeCount+1 {
			t.Fatalf("sign count after double tap = %d, want %d", gotCount, beforeCount+1)
		}

		// Count real syscalls across BOTH runner incarnations; inject a lost successful link reply on runner-1.
		base := defaultOnboardingFileOps(onboardingFileOps{})
		var claims, writes, links atomic.Int32
		countingOps := onboardingFileOps{
			write: func(fd int, p []byte) (int, error) {
				writes.Add(1)
				return base.write(fd, p)
			},
			linkat: func(od int, op string, nd int, np string, fl int) error {
				links.Add(1)
				return base.linkat(od, op, nd, np, fl)
			},
		}
		hooks1 := &onboardingPublishHooks{
			fileOps: countingOps,
			afterStep: func(s string) error {
				if s == "claim" {
					claims.Add(1)
				}
				if s == "link" {
					return errOnboardingSimulatedCrash // lost successful link response
				}
				return nil
			},
		}
		if rc := runLoopTicks(t, pf, "runner-1", 1, hooks1); rc != exitOK {
			t.Fatalf("runner-1 rc=%d", rc)
		}
		if mid := pf.readRow(t, id); mid.State != "running" {
			t.Fatalf("after lost link state=%q, want running", mid.State)
		}

		// Runner-2 reconnects under the same kernel lock and recovers by observation only.
		hooks2 := &onboardingPublishHooks{
			fileOps: countingOps,
			afterStep: func(s string) error {
				if s == "claim" {
					claims.Add(1)
				}
				return nil
			},
		}
		if rc := runLoopTicks(t, pf, "runner-2", 2, hooks2); rc != exitOK {
			t.Fatalf("runner-2 rc=%d", rc)
		}

		final := pf.readRow(t, id)
		if final.State != "succeeded" || final.Owner.Valid {
			t.Fatalf("final row: %+v", final)
		}
		eff, err := pf.readEffect(t, id)
		if err != nil || eff.Phase != "observed" || !eff.InstalledIno.Valid || eff.InstalledIno != eff.StagingIno {
			t.Fatalf("final effect: %+v (%v)", eff, err)
		}
		if claims.Load() != 1 || writes.Load() != 1 || links.Load() != 1 {
			t.Fatalf("exact-once violated: claims=%d writes=%d links=%d", claims.Load(), writes.Load(), links.Load())
		}
		if gotCount := pf.passkeySignCount(t); gotCount != beforeCount+1 {
			t.Fatalf("passkey counter changed during recovery: %d", gotCount)
		}
		raw, err := os.ReadFile(filepath.Join(pf.profiles, "onceproj.proposed.json"))
		if err != nil || !bytes.Equal(raw, frozen.Artifact.V) {
			t.Fatalf("published bytes mismatch: %v", err)
		}
	})

	t.Run("cancellation_routing_and_ambiguity_fail_closed", func(t *testing.T) {
		pf := newOnboardingPublishFixture(t)
		now := pf.clock.Load()

		// 1. Confirmed onboarding action cancels via runnerCancel and loop does not publish.
		confirmed := pf.prepareConfirmed(t, "cancelconf")
		if err := runnerCancel(pf.config, confirmed.ID, now); err != nil {
			t.Fatalf("cancel confirmed onboarding: %v", err)
		}
		if got := pf.readRow(t, confirmed.ID); got.State != "cancelled" {
			t.Fatalf("state=%q want cancelled", got.State)
		}
		if rc := runLoopTicks(t, pf, "runner-cancel", 1, nil); rc != exitOK {
			t.Fatalf("loop after cancel rc=%d", rc)
		}
		if _, err := os.Lstat(filepath.Join(pf.profiles, "cancelconf.proposed.json")); !errors.Is(err, os.ErrNotExist) {
			t.Fatalf("cancelled onboarding was published: %v", err)
		}

		// 2. Claimed (pre-reservation) onboarding action cancels via runnerCancel.
		pf.beat(t, "runner-a")
		claimed := pf.prepareConfirmed(t, "cancelclaim")
		if err := pf.env.publishOnboardingProfile(pf.ctx, claimed, pf.owner, &onboardingPublishHooks{
			afterStep: func(s string) error {
				if s == "claim" {
					return errOnboardingSimulatedCrash
				}
				return nil
			},
		}); !errors.Is(err, errOnboardingSimulatedCrash) {
			t.Fatalf("claim cut err=%v", err)
		}
		if err := runnerCancel(pf.config, claimed.ID, now); err != nil {
			t.Fatalf("cancel claimed onboarding: %v", err)
		}
		if got := pf.readRow(t, claimed.ID); got.State != "cancelled" || got.Owner.Valid {
			t.Fatalf("claimed cancel row: %+v", got)
		}

		// 3. Running (post-reservation) onboarding action refuses cancellation.
		running := pf.prepareConfirmed(t, "cancelrun")
		if err := pf.env.publishOnboardingProfile(pf.ctx, running, pf.owner, &onboardingPublishHooks{
			afterStep: func(s string) error {
				if s == "reserve" {
					return errOnboardingSimulatedCrash
				}
				return nil
			},
		}); !errors.Is(err, errOnboardingSimulatedCrash) {
			t.Fatalf("reserve cut err=%v", err)
		}
		if err := runnerCancel(pf.config, running.ID, now); !errors.Is(err, store.ErrOperatorConflict) {
			t.Fatalf("cancel running onboarding = %v, want ErrOperatorConflict", err)
		}

		// 4. Ambiguous ID in BOTH operator_actions and onboarding_actions fails closed.
		ambig := pf.prepareConfirmed(t, "cancelambig")
		rawDB, err := sql.Open("sqlite", pf.pol.Store)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := rawDB.ExecContext(pf.ctx, `INSERT INTO operator_actions
			(id, episode_id, kind, review, digest, action, challenge, created_at, expires_at, state, generation)
			VALUES (?, 'ambigep', 'start', zeroblob(32), zeroblob(32), x'7b7d', zeroblob(32), ?, ?, 'requested', 1)`,
			ambig.ID, now, now+600); err != nil {
			_ = rawDB.Close()
			t.Fatal(err)
		}
		_ = rawDB.Close()
		if err := runnerCancel(pf.config, ambig.ID, now); !errors.Is(err, store.ErrOperatorConflict) {
			t.Fatalf("ambiguous cancel = %v, want ErrOperatorConflict", err)
		}
		if got := pf.readRow(t, ambig.ID); got.State != "confirmed" {
			t.Fatalf("ambiguous cancel mutated onboarding row: %q", got.State)
		}
		ro, err := store.OpenCredentialsReadOnly(runnerDB(pf.pol.Store))
		if err != nil {
			t.Fatal(err)
		}
		defer ro.Close()
		if opRow, err := ro.OperatorAction(pf.ctx, ambig.ID, now); err != nil || opRow.State != "requested" {
			t.Fatalf("ambiguous cancel mutated operator row: %+v (%v)", opRow, err)
		}
	})

	t.Run("coexists_with_v4_without_episode_lock", func(t *testing.T) {
		pf := newOnboardingPublishFixture(t)
		now := pf.clock.Load()
		// Insert a V4 requested action alongside a confirmed onboarding action.
		opAct := approval.OperatorAction{
			Schema: approval.OperatorActionSchema, ID: "oa-00000000000000000000000000000202", Kind: "start", Episode: "v4coexist",
			Store: pf.config.Credentials, Review: "review", Task: "task",
			Options:    approval.OperatorOptions{Preset: "sol", Headless: true},
			Resolution: []approval.OperatorResolved{{Name: "agent", Value: "codex"}},
		}
		opAct.Argv = approval.OperatorArgv(opAct.Kind, opAct.Episode, opAct.Options)
		if err := runnerWrite(pf.pol.Store, func(wr *store.Credentials) error {
			_, err := wr.RequestOperatorAction(pf.ctx, store.OperatorRequest{
				Action: opAct, OperationID: "bbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbb", CreatedAt: now, ExpiresAt: now + 600,
			}, now)
			return err
		}); err != nil {
			t.Fatal(err)
		}
		onb := pf.prepareConfirmed(t, "coexist")
		if rc := runLoopTicks(t, pf, "runner-coexist", 1, nil); rc != exitOK {
			t.Fatalf("coexist loop rc=%d", rc)
		}
		if got := pf.readRow(t, onb.ID); got.State != "succeeded" {
			t.Fatalf("onboarding state=%q want succeeded", got.State)
		}
		// No episode lock file should be created for the onboarding action.
		if _, err := os.Lstat(pf.pol.Store + ".operator-episode-" + onb.ID + ".lock"); !errors.Is(err, os.ErrNotExist) {
			t.Fatalf("unexpected episode lock for onboarding: %v", err)
		}
		// V4 action remains untouched and cancellable independently.
		if err := runnerCancel(pf.config, opAct.ID, now); err != nil {
			t.Fatalf("V4 cancel alongside onboarding: %v", err)
		}
	})
}
