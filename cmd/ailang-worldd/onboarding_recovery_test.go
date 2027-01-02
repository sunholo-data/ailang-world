package main

import (
	"bytes"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sync/atomic"
	"testing"

	"golang.org/x/sys/unix"
)

func TestOnboardingRecovery(t *testing.T) {
	errCut := errors.New("injected cut")
	r := newOnboardingPublishRig(t)
	clean := func(st *testing.T, actionID string) {
		st.Helper()
		if entries, err := os.ReadDir(r.profiles); err == nil {
			for _, e := range entries {
				_ = os.Remove(filepath.Join(r.profiles, e.Name()))
			}
		}
		if actionID != "" {
			credSQL(st, r.pol.Store, fmt.Sprintf("DELETE FROM onboarding_effects WHERE action_id = '%s'; DELETE FROM onboarding_actions WHERE id = '%s'", actionID, actionID))
		}
		r.heartbeat.Owner = r.replaceOwner(st, fmt.Sprintf("clean-%s", actionID))
		r.owner = r.heartbeat.Owner
	}

	t.Run("requires_runner_kernel_lock", func(t *testing.T) {
		confirmed := r.requestAndConfirm(t, 700, r.repo, "nolock")
		defer clean(t, confirmed.ID)
		if did, err := r.env.recoverOnboardingProfile(r.ctx, confirmed.ID, nil); err == nil || did {
			t.Fatalf("nil lock admitted: did=%t err=%v", did, err)
		}
	})

	// Cut at claim (before ReserveOnboarding): abandoned claim is released without file effects,
	// both when unexpired (cancelled) and when expired (expired).
	for _, expired := range []bool{false, true} {
		name := "cut_at_claim_unexpired"
		idx := 701
		if expired {
			name = "cut_at_claim_expired"
			idx = 702
		}
		t.Run(name, func(t *testing.T) {
			proj := fmt.Sprintf("rc%d", idx)
			confirmed := r.requestAndConfirm(t, idx, r.repo, proj)
			defer clean(t, confirmed.ID)
			savedClock := r.clock.Load()
			defer r.clock.Store(savedClock + 5)

			env := r.env
			env.onboardingBeforeGate = func(g onboardingPublishGate) error {
				if g == gateBeforeReserve {
					return errCut
				}
				return nil
			}
			if err := env.publishOnboardingProfile(r.ctx, confirmed.ID, r.owner); !errors.Is(err, errCut) {
				t.Fatalf("expected cut at reserve, got %v", err)
			}
			if got := r.readAction(t, confirmed.ID); got.State != "claimed" {
				t.Fatalf("state after claim cut = %s, want claimed", got.State)
			}
			if _, n := r.readEffect(t, confirmed.ID); n != 0 {
				t.Fatalf("effects after claim cut = %d, want 0", n)
			}

			// Reopen with successor runner owner twice; count all file mutations (must be zero).
			r.replaceOwner(t, fmt.Sprintf("succ-%d", idx))
			if expired {
				r.clock.Store(confirmed.ExpiresAt)
			}
			var fileMutations atomic.Int32
			recEnv := r.env
			recEnv.onboardingOps = &onboardingFileOps{
				openat:   func(int, string, int, uint32) (int, error) { fileMutations.Add(1); return -1, errCut },
				write:    func(*os.File, []byte) (int, error) { fileMutations.Add(1); return 0, errCut },
				linkat:   func(int, string, int, string, int) error { fileMutations.Add(1); return errCut },
				unlinkat: func(int, string, int) error { fileMutations.Add(1); return errCut },
			}
			did1, err1 := recEnv.recoverOnboardingProfile(r.ctx, confirmed.ID, r.lock)
			if err1 != nil || !did1 || fileMutations.Load() != 0 {
				t.Fatalf("first reopen: did=%t err=%v mutations=%d", did1, err1, fileMutations.Load())
			}
			wantState := "cancelled"
			if expired {
				wantState = "expired"
			}
			after1 := r.readAction(t, confirmed.ID)
			if after1.State != wantState || after1.Owner.Valid {
				t.Fatalf("after first reopen: state=%s owner=%+v, want %s", after1.State, after1.Owner, wantState)
			}
			did2, err2 := recEnv.recoverOnboardingProfile(r.ctx, confirmed.ID, r.lock)
			after2 := r.readAction(t, confirmed.ID)
			if err2 != nil || did2 || after2.Generation != after1.Generation || fileMutations.Load() != 0 {
				t.Fatalf("second reopen: did=%t err=%v gen=%d->%d", did2, err2, after1.Generation, after2.Generation)
			}
		})
	}

	// Cut at reserve (before StageOnboarding) and cut at stage (after StageOnboarding, before Linkat):
	// recovery must inspect only, never retry staging/link, and retain uncertain (never infer failed).
	for _, cutGate := range []onboardingPublishGate{gateBeforeCreate, gateBeforeLink} {
		idx := 710
		label := "cut_at_reserve"
		if cutGate == gateBeforeLink {
			idx = 711
			label = "cut_at_stage_before_link"
		}
		t.Run(label, func(t *testing.T) {
			proj := fmt.Sprintf("rs%d", idx)
			confirmed := r.requestAndConfirm(t, idx, r.repo, proj)
			defer clean(t, confirmed.ID)

			env := r.env
			env.onboardingBeforeGate = func(g onboardingPublishGate) error {
				if g == cutGate {
					return errCut
				}
				return nil
			}
			if err := env.publishOnboardingProfile(r.ctx, confirmed.ID, r.owner); !errors.Is(err, errCut) {
				t.Fatalf("expected cut at %s, got %v", cutGate, err)
			}
			r.replaceOwner(t, fmt.Sprintf("succ-%d", idx))
			var mutations atomic.Int32
			recEnv := r.env
			recEnv.onboardingOps = &onboardingFileOps{
				openat:   func(int, string, int, uint32) (int, error) { mutations.Add(1); return -1, errCut },
				write:    func(*os.File, []byte) (int, error) { mutations.Add(1); return 0, errCut },
				linkat:   func(int, string, int, string, int) error { mutations.Add(1); return errCut },
				unlinkat: func(int, string, int) error { mutations.Add(1); return errCut },
			}
			did1, err1 := recEnv.recoverOnboardingProfile(r.ctx, confirmed.ID, r.lock)
			after1 := r.readAction(t, confirmed.ID)
			if err1 != nil || did1 || after1.State != "uncertain" || mutations.Load() != 0 {
				t.Fatalf("reopen 1: did=%t err=%v state=%s mutations=%d", did1, err1, after1.State, mutations.Load())
			}
			did2, err2 := recEnv.recoverOnboardingProfile(r.ctx, confirmed.ID, r.lock)
			after2 := r.readAction(t, confirmed.ID)
			if err2 != nil || did2 || after2.State != "uncertain" || after2.Generation != after1.Generation || mutations.Load() != 0 {
				t.Fatalf("reopen 2: did=%t err=%v state=%s gen=%d->%d mutations=%d", did2, err2, after2.State, after1.Generation, after2.Generation, mutations.Load())
			}
			if _, err := os.Lstat(filepath.Join(r.profiles, proj+".proposed.json")); !errors.Is(err, os.ErrNotExist) {
				t.Fatalf("recovery created target file on retry: %v", err)
			}
		})
	}

	// Kill hash-only adoption (D3.1): matching SHA-256 bytes at target with a different inode must remain uncertain.
	t.Run("hash_only_adoption_refused", func(t *testing.T) {
		confirmed := r.requestAndConfirm(t, 720, r.repo, "hashonly")
		defer clean(t, confirmed.ID)
		env := r.env
		env.onboardingBeforeGate = func(g onboardingPublishGate) error {
			if g == gateBeforeLink {
				return errCut
			}
			return nil
		}
		if err := env.publishOnboardingProfile(r.ctx, confirmed.ID, r.owner); !errors.Is(err, errCut) {
			t.Fatalf("expected cut before link, got %v", err)
		}
		eff, _ := r.readEffect(t, confirmed.ID)
		targetPath := filepath.Join(r.profiles, "hashonly.proposed.json")
		if err := os.WriteFile(targetPath, confirmed.Artifact.V, 0600); err != nil {
			t.Fatal(err)
		}
		var st unix.Stat_t
		if err := unix.Lstat(targetPath, &st); err != nil || st.Ino == eff.StagingIno {
			t.Fatalf("expected distinct foreign inode, got %d vs %d (%v)", st.Ino, eff.StagingIno, err)
		}
		r.replaceOwner(t, "succ-hashonly")
		for pass := range 2 {
			did, err := r.env.recoverOnboardingProfile(r.ctx, confirmed.ID, r.lock)
			got := r.readAction(t, confirmed.ID)
			gotEff, _ := r.readEffect(t, confirmed.ID)
			if err != nil || did || got.State != "uncertain" || gotEff.Phase != "reserved" || gotEff.HasInstalledIno {
				t.Fatalf("pass %d adopted hash-only file: did=%t err=%v state=%s eff=%+v", pass, did, err, got.State, gotEff)
			}
		}
	})

	// Cut at link/sync/receipt: after Linkat succeeds, durability fsync failure keeps uncertain,
	// then durable reopen reconciles once to succeeded (including past expiry), and second reopen is a no-op.
	for _, cutGate := range []onboardingPublishGate{gateBeforeSyncLink, gateBeforeObserve} {
		idx := 730
		label := "cut_after_link_before_sync"
		if cutGate == gateBeforeObserve {
			idx = 731
			label = "cut_at_receipt_past_expiry"
		}
		t.Run(label, func(t *testing.T) {
			proj := fmt.Sprintf("ok%d", idx)
			confirmed := r.requestAndConfirm(t, idx, r.repo, proj)
			defer clean(t, confirmed.ID)
			savedClock := r.clock.Load()
			defer r.clock.Store(savedClock + 5)

			env := r.env
			env.onboardingBeforeGate = func(g onboardingPublishGate) error {
				if g == cutGate {
					return errCut
				}
				return nil
			}
			if err := env.publishOnboardingProfile(r.ctx, confirmed.ID, r.owner); !errors.Is(err, errCut) {
				t.Fatalf("expected cut at %s, got %v", cutGate, err)
			}

			r.replaceOwner(t, fmt.Sprintf("succ-%d", idx))
			if cutGate == gateBeforeSyncLink {
				// First simulate a durability fsync failure during recovery: must retain uncertain without ObserveOnboarding.
				failSyncEnv := r.env
				failSyncEnv.onboardingOps = &onboardingFileOps{
					fsyncDir: func(int) error { return errors.New("recovery dir sync failed") },
				}
				if did, err := failSyncEnv.recoverOnboardingProfile(r.ctx, confirmed.ID, r.lock); err != nil || did {
					t.Fatalf("failed durability sync observed: did=%t err=%v", did, err)
				}
				if got := r.readAction(t, confirmed.ID); got.State != "uncertain" {
					t.Fatalf("state after sync failure = %s, want uncertain", got.State)
				}
			} else {
				// Advance past expiry before reconciling an already-linked receipt.
				r.clock.Store(confirmed.ExpiresAt + 50)
			}

			var mutations atomic.Int32
			var syncs atomic.Int32
			recEnv := r.env
			recEnv.onboardingOps = &onboardingFileOps{
				openat:    func(int, string, int, uint32) (int, error) { mutations.Add(1); return -1, errCut },
				write:     func(*os.File, []byte) (int, error) { mutations.Add(1); return 0, errCut },
				linkat:    func(int, string, int, string, int) error { mutations.Add(1); return errCut },
				unlinkat:  func(int, string, int) error { mutations.Add(1); return errCut },
				fsyncFile: func(fd int) error { syncs.Add(1); return unix.Fsync(fd) },
				fsyncDir:  func(fd int) error { syncs.Add(1); return unix.Fsync(fd) },
			}
			did1, err1 := recEnv.recoverOnboardingProfile(r.ctx, confirmed.ID, r.lock)
			after1 := r.readAction(t, confirmed.ID)
			eff1, effN := r.readEffect(t, confirmed.ID)
			if err1 != nil || !did1 || after1.State != "succeeded" || effN != 1 || eff1.Phase != "observed" ||
				!eff1.HasInstalledIno || eff1.InstalledIno != eff1.StagingIno || mutations.Load() != 0 || syncs.Load() != 2 {
				t.Fatalf("reopen 1 failed: did=%t err=%v state=%s eff=%+v mut=%d syncs=%d", did1, err1, after1.State, eff1, mutations.Load(), syncs.Load())
			}
			data, err := os.ReadFile(filepath.Join(r.profiles, proj+".proposed.json"))
			if err != nil || !bytes.Equal(data, confirmed.Artifact.V) {
				t.Fatalf("installed bytes mismatch: %v", err)
			}

			// Second reopen must be an exact no-op.
			did2, err2 := recEnv.recoverOnboardingProfile(r.ctx, confirmed.ID, r.lock)
			after2 := r.readAction(t, confirmed.ID)
			if err2 != nil || did2 || after2.Generation != after1.Generation || mutations.Load() != 0 {
				t.Fatalf("reopen 2 mutated: did=%t err=%v gen=%d->%d", did2, err2, after1.Generation, after2.Generation)
			}
		})
	}
}
