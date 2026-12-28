package main

import (
	"bytes"
	"crypto/sha256"
	"database/sql"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/sunholo-data/ailang-world/host/approval"
	"github.com/sunholo-data/ailang-world/host/store"
	"golang.org/x/sys/unix"
)

func init() {
	onboardingProposalSubtests = append(onboardingProposalSubtests, struct {
		name string
		fn   func(*testing.T)
	}{"once", testOnboardingProposalOnce})
}

func runOneOnboardingLoopTick(t *testing.T, r *onboardingPublishRig, cfg runnerConfig, hb store.OperatorHeartbeat) int {
	t.Helper()
	rec, err := readServiceRecord(r.fx.env.paths)
	if err != nil {
		t.Fatal(err)
	}
	ticks := make(chan time.Time)
	close(ticks)
	src := operatorStartSource{presets: r.fx.presets, profiles: r.fx.profiles, workspace: rec.Workspace, clock: r.fx.env.terminal.now}
	return r.fx.env.runOperatorPreparationLoop(io.Discard, cfg, hb, src, nil, ticks, r.lock)
}

func testOnboardingProposalOnce(t *testing.T) {
	ctx := activationTestContext(t)

	// 1. Default-off control + end-to-end loop with double taps, lost replies, held episode lock (kills D4.1), V4 alongside, and reconnect.
	t.Run("default-off-and-exactly-once", func(t *testing.T) {
		r := newOnboardingPublishRig(t)
		// Hold a V4 OperatorEpisodeLock on the project name to prove onboarding never uses an episode lock (kills D4.1).
		epLock, err := store.OpenOperatorEpisodeLock(r.pol.Store, "loopproj")
		if err != nil {
			t.Fatal(err)
		}
		defer epLock.Close()

		// Enqueue with duplicate retry (lost draft reply) -> links to the exact same row.
		req := store.OnboardingRequest{
			ID: fmt.Sprintf("oa-%032x", 1), OperationID: fmt.Sprintf("%032x", 1),
			Kind: approval.OnboardingProfilePropose, Store: r.pol.Store, DestinationID: r.pol.ProfilesID,
			Target: "loopproj.proposed.json",
			Input:  []byte(fmt.Sprintf(`{"checkout":%q,"project":"loopproj"}`, r.fx.repo)),
		}
		var first, retry store.OnboardingActionRow
		for _, dst := range []*store.OnboardingActionRow{&first, &retry} {
			if err := runnerWrite(r.pol.Store, func(wr *store.Credentials) (werr error) {
				*dst, werr = wr.RequestOnboardingDraft(ctx, req, r.clock.Load())
				return werr
			}); err != nil {
				t.Fatal(err)
			}
		}
		if first.ID != retry.ID || retry.Generation != 1 {
			t.Fatalf("lost draft reply created second row: %+v vs %+v", first, retry)
		}

		// Default-off runner loop must NOT touch onboarding drafts.
		if rc := runOneOnboardingLoopTick(t, r, r.fx.config, r.hb); rc != exitOK {
			t.Fatalf("default-off tick rc=%d", rc)
		}
		if got := r.readRow(t, first.ID); got.State != "draft" {
			t.Fatalf("default-off loop touched onboarding draft: %s", got.State)
		}

		// Enable internal hook and count syscalls across freeze, confirm double-tap, publish, and reconnect.
		var stageWrites, realLinks int
		base := defaultOnboardingFileOps()
		ops := base
		ops.write = func(f *os.File, b []byte) (int, error) {
			stageWrites++
			return base.write(f, b)
		}
		ops.linkat = func(od int, op string, nd int, np string, fl int) error {
			realLinks++
			return base.linkat(od, op, nd, np, fl)
		}
		cfg := r.fx.config
		cfg.onboardingEnabled = true
		cfg.onboardingOps = &ops

		// Seed a V4 episode start request alongside to exercise V4 + onboarding in the same runner loop.
		v4Action := approval.OperatorAction{
			Schema: approval.OperatorActionSchema, ID: "oa-" + strings.Repeat("e", 32),
			Kind: "start", Episode: "ep-v4-side", Store: r.pol.Store, Review: "review", Task: "side task",
			Options:    approval.OperatorOptions{Preset: "sol", Headless: true},
			Resolution: []approval.OperatorResolved{{Name: "agent", Value: "codex"}},
		}
		v4Action.Argv = approval.OperatorArgv(v4Action.Kind, v4Action.Episode, v4Action.Options)
		if err := runnerWrite(r.pol.Store, func(wr *store.Credentials) error {
			_, err := wr.RequestOperatorAction(ctx, store.OperatorRequest{
				Action: v4Action, OperationID: strings.Repeat("d", 32), CreatedAt: r.clock.Load(), ExpiresAt: r.clock.Load() + 600,
			}, r.clock.Load())
			return err
		}); err != nil {
			t.Fatal(err)
		}

		// Tick 1 freezes draft -> requested, zero file effects.
		if rc := runOneOnboardingLoopTick(t, r, cfg, r.hb); rc != exitOK {
			t.Fatalf("freeze tick rc=%d", rc)
		}
		reqRow := r.readRow(t, first.ID)
		if reqRow.State != "requested" || stageWrites != 0 || realLinks != 0 {
			t.Fatalf("after freeze tick: state=%s writes=%d links=%d", reqRow.State, stageWrites, realLinks)
		}

		// Double-tap confirm (same assertion replayed + competing assertion refused): counter advances once (1 -> 2).
		r.signCount++
		msgHash, err := approval.OnboardingActionMessageHash(sha256.Sum256(reqRow.Envelope.V), [32]byte(reqRow.Challenge.V), reqRow.ExpiresAt)
		if err != nil {
			t.Fatal(err)
		}
		raw1 := r.passkey.Assert(onboardingTestOrigin, onboardingTestRPID, msgHash, r.signCount)
		raw2 := r.passkey.Assert(onboardingTestOrigin, onboardingTestRPID, msgHash, r.signCount+1)
		cas := store.OperatorCAS{ID: reqRow.ID, Generation: reqRow.Generation, Digest: [32]byte(reqRow.Digest.V)}
		for tap := range 2 {
			if err := runnerWrite(r.pol.Store, func(wr *store.Credentials) error {
				_, cerr := wr.ConfirmOnboarding(ctx, cas, raw1, r.clock.Load())
				return cerr
			}); err != nil {
				t.Fatalf("tap %d: %v", tap, err)
			}
		}
		if err := runnerWrite(r.pol.Store, func(wr *store.Credentials) error {
			_, cerr := wr.ConfirmOnboarding(ctx, cas, raw2, r.clock.Load())
			return cerr
		}); !errors.Is(err, store.ErrOperatorConflict) {
			t.Fatalf("competing second assertion = %v, want ErrOperatorConflict", err)
		}

		// Tick 2 claims, reserves, stages, links, and observes receipt.
		if rc := runOneOnboardingLoopTick(t, r, cfg, r.hb); rc != exitOK {
			t.Fatalf("publish tick rc=%d", rc)
		}
		// Reconnect with a new runner heartbeat owner and run Tick 3: must not redispatch (kills D4.1).
		r.clock.Add(1)
		reconnected := store.OperatorHeartbeat{
			Owner: store.OperatorOwner{Nonce: "reconnected-runner"}, Protocol: store.OperatorRunnerProtocol,
			Build: r.fx.config.Executables[r.fx.env.paths.Binary], Readiness: "start",
		}
		if rc := runOneOnboardingLoopTick(t, r, cfg, reconnected); rc != exitOK {
			t.Fatalf("reconnect tick rc=%d", rc)
		}

		finalRow := r.readRow(t, first.ID)
		eff, hasEff := r.readEffect(t, first.ID)
		ro, err := store.OpenCredentialsReadOnly(runnerDB(r.pol.Store))
		if err != nil {
			t.Fatal(err)
		}
		_, pk, ok, pkErr := ro.PasskeyByCredentialID(ctx, r.passkey.CredentialID())
		v4After, v4Err := ro.OperatorAction(ctx, v4Action.ID, r.clock.Load())
		_ = ro.Close()
		// Generation 1(draft)->2(requested,confirmed)->3(claimed)->4(running)->5(succeeded) == 1 claim + 1 receipt.
		if finalRow.State != "succeeded" || finalRow.Generation != 5 || !hasEff || eff.Phase != "observed" ||
			stageWrites != 1 || realLinks != 1 || pkErr != nil || !ok || pk.SignCount != 2 ||
			v4Err != nil || v4After.State != "requested" {
			t.Fatalf("counts mismatch: state=%s gen=%d eff=%+v writes=%d links=%d signCount=%d v4=%s(%v)",
				finalRow.State, finalRow.Generation, eff, stageWrites, realLinks, pk.SignCount, v4After.State, v4Err)
		}
	})

	// 2. Fault barrier after EACH real syscall, including a lost successful Linkat response recovered on reconnect.
	barriers := []struct {
		name         string
		wantRecovers bool
	}{
		{"after-stage-open", false},
		{"after-fchmod", false},
		{"after-write", false},
		{"after-file-fsync", false},
		{"after-linkat", true},
		{"after-dir-fsync-1", true},
		{"after-unlinkat", true},
		{"after-dir-fsync-2", true},
	}
	for _, bc := range barriers {
		t.Run("barrier-"+bc.name, func(t *testing.T) {
			r := newOnboardingPublishRig(t)
			row := r.prepareConfirmed(t, "barproj")
			base := defaultOnboardingFileOps()
			var writes, links int
			tripped := false
			trip := func(tag string) error {
				if tag == bc.name && !tripped {
					tripped = true
					return errors.New("injected barrier after " + tag)
				}
				return nil
			}
			ops := base
			ops.openat = func(dfd int, p string, fl int, m uint32) (int, error) {
				fd, err := base.openat(dfd, p, fl, m)
				if err == nil && strings.HasPrefix(p, onboardingStagePrefix) {
					if berr := trip("after-stage-open"); berr != nil {
						_ = unix.Close(fd)
						return -1, berr
					}
				}
				return fd, err
			}
			ops.fchmod = func(fd int, m uint32) error {
				if err := base.fchmod(fd, m); err != nil {
					return err
				}
				return trip("after-fchmod")
			}
			ops.write = func(f *os.File, b []byte) (int, error) {
				writes++
				n, err := base.write(f, b)
				if err != nil {
					return n, err
				}
				return n, trip("after-write")
			}
			dirSyncCount := 0
			ops.fsync = func(fd int) error {
				if err := base.fsync(fd); err != nil {
					return err
				}
				var st unix.Stat_t
				if unix.Fstat(fd, &st) == nil && st.Mode&unix.S_IFMT == unix.S_IFDIR {
					dirSyncCount++
					if dirSyncCount == 1 {
						return trip("after-dir-fsync-1")
					}
					return trip("after-dir-fsync-2")
				}
				return trip("after-file-fsync")
			}
			ops.linkat = func(od int, op string, nd int, np string, fl int) error {
				links++
				if err := base.linkat(od, op, nd, np, fl); err != nil {
					return err
				}
				return trip("after-linkat")
			}
			ops.unlinkat = func(dfd int, p string, fl int) error {
				if err := base.unlinkat(dfd, p, fl); err != nil {
					return err
				}
				return trip("after-unlinkat")
			}

			cfg := r.fx.config
			cfg.onboardingEnabled = true
			cfg.onboardingOps = &ops
			if rc := runOneOnboardingLoopTick(t, r, cfg, r.hb); rc != exitOK || !tripped {
				t.Fatalf("%s tick 1: rc=%d tripped=%t", bc.name, rc, tripped)
			}
			if mid := r.readRow(t, row.ID); mid.State != "uncertain" {
				t.Fatalf("%s after fault: state=%s, want uncertain", bc.name, mid.State)
			}

			// Reconnect a new runner with clean ops and run tick 2.
			r.clock.Add(1)
			cleanOps := base
			cleanOps.write = func(f *os.File, b []byte) (int, error) { writes++; return base.write(f, b) }
			cleanOps.linkat = func(od int, op string, nd int, np string, fl int) error {
				links++
				return base.linkat(od, op, nd, np, fl)
			}
			cfg.onboardingOps = &cleanOps
			reconn := store.OperatorHeartbeat{
				Owner: store.OperatorOwner{Nonce: "reconn-" + bc.name}, Protocol: store.OperatorRunnerProtocol,
				Build: r.fx.config.Executables[r.fx.env.paths.Binary], Readiness: "start",
			}
			if rc := runOneOnboardingLoopTick(t, r, cfg, reconn); rc != exitOK {
				t.Fatalf("%s tick 2: rc=%d", bc.name, rc)
			}
			got := r.readRow(t, row.ID)
			eff, hasEff := r.readEffect(t, row.ID)
			if bc.wantRecovers {
				out, rErr := os.ReadFile(filepath.Join(r.fx.profiles, "barproj.proposed.json"))
				if got.State != "succeeded" || !hasEff || eff.Phase != "observed" || links != 1 || writes != 1 ||
					rErr != nil || !bytes.Equal(out, row.Artifact.V) {
					t.Fatalf("%s expected single recovery: state=%s eff=%+v links=%d writes=%d err=%v",
						bc.name, got.State, eff, links, writes, rErr)
				}
			} else if got.State != "uncertain" || links != 0 || writes > 1 {
				t.Fatalf("%s pre-link fault must stay uncertain without retry: state=%s links=%d writes=%d",
					bc.name, got.State, links, writes)
			}
		})
	}

	// 3. Cancellation routing across both families (draft, requested, confirmed, claimed -> cancelled; running/uncertain/ambiguous -> refused).
	t.Run("cancellation-both-families", func(t *testing.T) {
		r := newOnboardingPublishRig(t)
		r.fx.env.terminal.openTerminal = func() (io.ReadWriteCloser, error) {
			return &fakeTerm{r: strings.NewReader("y\n")}, nil
		}

		// Cancel onboarding in draft, requested, confirmed, and claimed states.
		for i, state := range []string{"draft", "requested", "confirmed", "claimed"} {
			proj := fmt.Sprintf("canc%d", i)
			id := fmt.Sprintf("oa-%032x", 100+i)
			if err := runnerWrite(r.pol.Store, func(wr *store.Credentials) error {
				_, err := wr.RequestOnboardingDraft(ctx, store.OnboardingRequest{
					ID: id, OperationID: fmt.Sprintf("%032x", 100+i),
					Kind: approval.OnboardingProfilePropose, Store: r.pol.Store, DestinationID: r.pol.ProfilesID,
					Target: proj + ".proposed.json",
					Input:  []byte(fmt.Sprintf(`{"checkout":%q,"project":%q}`, r.fx.repo, proj)),
				}, r.clock.Load())
				return err
			}); err != nil {
				t.Fatal(err)
			}
			if state != "draft" {
				var cur string
				if did, err := r.fx.env.runOnboardingDraftTurn(ctx, &cur, nil); err != nil || !did {
					t.Fatalf("%s freeze: %t %v", state, did, err)
				}
			}
			if state == "confirmed" || state == "claimed" {
				reqRow := r.readRow(t, id)
				r.signCount++
				mh, _ := approval.OnboardingActionMessageHash(sha256.Sum256(reqRow.Envelope.V), [32]byte(reqRow.Challenge.V), reqRow.ExpiresAt)
				raw := r.passkey.Assert(onboardingTestOrigin, onboardingTestRPID, mh, r.signCount)
				if err := runnerWrite(r.pol.Store, func(wr *store.Credentials) error {
					_, err := wr.ConfirmOnboarding(ctx, store.OperatorCAS{ID: id, Generation: reqRow.Generation, Digest: [32]byte(reqRow.Digest.V)}, raw, r.clock.Load())
					return err
				}); err != nil {
					t.Fatal(err)
				}
			}
			if state == "claimed" {
				r.beat(t)
				cRow := r.readRow(t, id)
				if err := runnerWrite(r.pol.Store, func(wr *store.Credentials) error {
					return wr.ClaimOnboarding(ctx, store.OperatorCAS{ID: id, Generation: cRow.Generation, Digest: [32]byte(cRow.Digest.V)}, r.hb.Owner, r.clock.Load())
				}); err != nil {
					t.Fatal(err)
				}
			}
			if code, msg := r.fx.command("cancel", id); code != 0 {
				t.Fatalf("cancel %s failed: code=%d msg=%s", state, code, msg)
			}
			if got := r.readRow(t, id); got.State != "cancelled" {
				t.Fatalf("cancel %s: state=%s, want cancelled", state, got.State)
			}
		}

		// Running and uncertain (post-reservation) must refuse cancellation.
		resRow := r.prepareConfirmed(t, "postres")
		simulateCrashAtBoundary(t, r, resRow, "stage-open") // leaves running + reserved
		if code, _ := r.fx.command("cancel", resRow.ID); code == 0 || r.readRow(t, resRow.ID).State != "running" {
			t.Fatalf("cancel running unexpectedly succeeded: state=%s", r.readRow(t, resRow.ID).State)
		}
		var guardOps = noDispatchRecoveryOps(t)
		_, _ = r.fx.env.recoverOnboardingAction(ctx, resRow.ID, r.hb.Owner, r.lock, &guardOps)
		if code, _ := r.fx.command("cancel", resRow.ID); code == 0 || r.readRow(t, resRow.ID).State != "uncertain" {
			t.Fatalf("cancel uncertain unexpectedly succeeded: state=%s", r.readRow(t, resRow.ID).State)
		}

		// Ambiguous ID present in BOTH operator_actions and onboarding_actions must fail closed without cancelling either!
		ambID := "oa-" + strings.Repeat("9", 32)
		v4 := approval.OperatorAction{
			Schema: approval.OperatorActionSchema, ID: ambID, Kind: "start", Episode: "ep-amb",
			Store: r.pol.Store, Review: "rev", Task: "amb task",
			Options:    approval.OperatorOptions{Preset: "sol", Headless: true},
			Resolution: []approval.OperatorResolved{{Name: "agent", Value: "codex"}},
		}
		v4.Argv = approval.OperatorArgv(v4.Kind, v4.Episode, v4.Options)
		if err := runnerWrite(r.pol.Store, func(wr *store.Credentials) error {
			_, err := wr.RequestOperatorAction(ctx, store.OperatorRequest{
				Action: v4, OperationID: strings.Repeat("8", 32), CreatedAt: r.clock.Load(), ExpiresAt: r.clock.Load() + 600,
			}, r.clock.Load())
			return err
		}); err != nil {
			t.Fatal(err)
		}
		rawDBConn, _ := sql.Open("sqlite", runnerDB(r.pol.Store))
		defer rawDBConn.Close()
		inBytes := []byte(fmt.Sprintf(`{"checkout":%q,"project":"ambproj"}`, r.fx.repo))
		inSum := onboardingInputDigest(approval.OnboardingProfilePropose, "ambproj.proposed.json", inBytes)
		if _, err := rawDBConn.ExecContext(ctx, `INSERT INTO onboarding_actions
			(id, operation_id, kind, store, dest_dev, dest_ino, basename, input, input_digest, created_at, expires_at, state, generation)
			VALUES (?, ?, ?, ?, '1', '1', 'ambproj.proposed.json', ?, ?, ?, ?, 'draft', 1)`,
			ambID, strings.Repeat("7", 32), approval.OnboardingProfilePropose, r.pol.Store, inBytes, inSum[:], r.clock.Load(), r.clock.Load()+600); err != nil {
			t.Fatal(err)
		}
		if code, _ := r.fx.command("cancel", ambID); code == 0 {
			t.Fatal("ambiguous ID cancellation must fail closed")
		}
		var opState, onbState string
		_ = rawDBConn.QueryRowContext(ctx, "SELECT state FROM operator_actions WHERE id = ?", ambID).Scan(&opState)
		_ = rawDBConn.QueryRowContext(ctx, "SELECT state FROM onboarding_actions WHERE id = ?", ambID).Scan(&onbState)
		if opState != "requested" || onbState != "draft" {
			t.Fatalf("ambiguous cancel mutated state: operator=%s onboarding=%s", opState, onbState)
		}
	})
}
