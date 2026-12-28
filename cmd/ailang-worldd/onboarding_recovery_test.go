package main

import (
	"bytes"
	"errors"
	"os"
	"path/filepath"
	"testing"

	"github.com/sunholo-data/ailang-world/host/store"
	"golang.org/x/sys/unix"
)

type onboardingCrashCut string

func simulateCrashAtBoundary(t *testing.T, r *onboardingPublishRig, row store.OnboardingActionRow, cutGate string) {
	t.Helper()
	ctx := activationTestContext(t)
	defer func() {
		rec := recover()
		if rec == nil {
			t.Fatalf("expected crash cut at %s", cutGate)
		}
		if got, ok := rec.(onboardingCrashCut); !ok || string(got) != cutGate {
			panic(rec)
		}
	}()
	_ = r.fx.env.publishOnboardingProposal(ctx, row, r.hb.Owner, r.lock, nil, func(b string) error {
		if b == cutGate {
			panic(onboardingCrashCut(cutGate))
		}
		return nil
	})
}

func noDispatchRecoveryOps(t *testing.T) onboardingFileOps {
	t.Helper()
	ops := defaultOnboardingFileOps()
	ops.openat = func(dfd int, p string, flags int, mode uint32) (int, error) {
		if flags&(unix.O_CREAT|unix.O_WRONLY|unix.O_RDWR) != 0 {
			t.Fatalf("recovery attempted write/create openat on %q (flags=%#x)", p, flags)
		}
		return unix.Openat(dfd, p, flags, mode)
	}
	ops.write = func(*os.File, []byte) (int, error) {
		t.Fatal("recovery attempted file write")
		return 0, errors.New("forbidden")
	}
	ops.fchmod = func(int, uint32) error {
		t.Fatal("recovery attempted fchmod")
		return errors.New("forbidden")
	}
	ops.linkat = func(int, string, int, string, int) error {
		t.Fatal("recovery attempted linkat redispatch")
		return errors.New("forbidden")
	}
	return ops
}

func newSuccessorHeartbeat(t *testing.T, r *onboardingPublishRig, nonce string) store.OperatorHeartbeat {
	t.Helper()
	ctx := activationTestContext(t)
	next := r.hb
	next.Owner = store.OperatorOwner{Nonce: nonce}
	next.SeenAt = r.clock.Load()
	if err := runnerWrite(r.pol.Store, func(wr *store.Credentials) error {
		gen, err := wr.PutOperatorHeartbeat(ctx, next)
		if err == nil {
			next.Owner.Generation = gen
		}
		return err
	}); err != nil {
		t.Fatal(err)
	}
	r.hb = next
	return next
}

func TestOnboardingRecovery(t *testing.T) {
	ctx := activationTestContext(t)

	cuts := []struct {
		name, cutGate, wantState string
		advancePastExpiry        bool
		wantObserved             bool
	}{
		{"claim", "reserve", "cancelled", false, false},
		{"claim-expired", "reserve", "expired", true, false},
		{"reserve", "stage-open", "uncertain", false, false},
		{"stage", "link", "uncertain", false, false},
		{"link", "dir-sync-1", "succeeded", true, true},
		{"sync", "dir-sync-2", "succeeded", false, true},
		{"receipt", "receipt", "succeeded", false, true},
	}

	for _, tc := range cuts {
		t.Run("cut-"+tc.name, func(t *testing.T) {
			r := newOnboardingPublishRig(t)
			proj := "recproj"
			row := r.prepareConfirmed(t, proj)
			simulateCrashAtBoundary(t, r, row, tc.cutGate)

			if tc.advancePastExpiry {
				r.clock.Store(row.ExpiresAt + 5)
			} else {
				r.clock.Add(1)
			}
			succ1 := newSuccessorHeartbeat(t, r, "successor-1")
			guardOps := noDispatchRecoveryOps(t)
			if tc.wantState == "uncertain" {
				guardOps.unlinkat = func(int, string, int) error {
					t.Fatal("uncertain recovery must inspect only without unlinking evidence")
					return errors.New("forbidden")
				}
			}

			// Reopen #1: successor runner recovers from durable state alone.
			did1, err1 := r.fx.env.recoverOnboardingAction(ctx, row.ID, succ1.Owner, r.lock, &guardOps)
			if err1 != nil || !did1 {
				t.Fatalf("reopen 1 (%s): did=%t err=%v", tc.name, did1, err1)
			}
			after1 := r.readRow(t, row.ID)
			if after1.State != tc.wantState {
				t.Fatalf("reopen 1 (%s): state=%s, want %s", tc.name, after1.State, tc.wantState)
			}

			// Reopen #2: second successor runner re-inspects; outcome is idempotent and stable.
			r.clock.Add(1)
			succ2 := newSuccessorHeartbeat(t, r, "successor-2")
			did2, err2 := r.fx.env.recoverOnboardingAction(ctx, row.ID, succ2.Owner, r.lock, &guardOps)
			if err2 != nil || did2 {
				t.Fatalf("reopen 2 (%s): did=%t err=%v", tc.name, did2, err2)
			}
			after2 := r.readRow(t, row.ID)
			eff, hasEff := r.readEffect(t, row.ID)
			if after2.State != tc.wantState {
				t.Fatalf("reopen 2 (%s): state=%s, want %s", tc.name, after2.State, tc.wantState)
			}
			targetPath := filepath.Join(r.fx.profiles, proj+".proposed.json")
			if tc.wantObserved {
				data, rErr := os.ReadFile(targetPath)
				var st unix.Stat_t
				if rErr != nil || unix.Lstat(targetPath, &st) != nil || !hasEff || eff.Phase != "observed" ||
					eff.InstalledIno != eff.StagingIno || st.Ino != eff.StagingIno || st.Nlink != 1 ||
					!bytes.Equal(data, row.Artifact.V) {
					t.Fatalf("%s observed mismatch: eff=%+v st.Ino=%d nlink=%d err=%v", tc.name, eff, st.Ino, st.Nlink, rErr)
				}
				entries, _ := os.ReadDir(r.fx.profiles)
				if len(entries) != 1 || entries[0].Name() != proj+".proposed.json" {
					t.Fatalf("%s leftover stage entry: %v", tc.name, entries)
				}
			} else if tc.cutGate == "reserve" {
				if hasEff {
					t.Fatalf("%s unexpectedly reserved effect: %+v", tc.name, eff)
				}
				if entries, _ := os.ReadDir(r.fx.profiles); len(entries) != 0 {
					t.Fatalf("%s pre-reserve cut touched profiles dir: %v", tc.name, entries)
				}
				// Target lock must be released so a fresh proposal for the same project is admitted.
				fresh := r.prepareConfirmed(t, proj)
				if fresh.State != "confirmed" {
					t.Fatalf("released claim kept target locked: %s", fresh.State)
				}
			} else {
				if !hasEff || eff.Phase != "reserved" || eff.HasInstalledIno {
					t.Fatalf("%s uncertain effect mutated: %+v (has=%t)", tc.name, eff, hasEff)
				}
			}
		})
	}

	// Kill hash-only adoption (D3.1): identical bytes & mode at a different inode must NEVER be adopted as succeeded.
	t.Run("refuse-hash-only-adoption", func(t *testing.T) {
		r := newOnboardingPublishRig(t)
		row := r.prepareConfirmed(t, "hashonly")
		simulateCrashAtBoundary(t, r, row, "link") // staging_ino recorded, target not linked
		// Plant an unattributed file with the EXACT frozen bytes and 0600 mode, but a fresh inode != staging_ino.
		planted := filepath.Join(r.fx.profiles, "hashonly.proposed.json")
		if err := os.WriteFile(planted, row.Artifact.V, 0600); err != nil {
			t.Fatal(err)
		}
		r.clock.Add(1)
		succ := newSuccessorHeartbeat(t, r, "hash-check-runner")
		guardOps := noDispatchRecoveryOps(t)
		if _, err := r.fx.env.recoverOnboardingAction(ctx, row.ID, succ.Owner, r.lock, &guardOps); err != nil {
			t.Fatalf("hash-only recovery err: %v", err)
		}
		if got := r.readRow(t, row.ID); got.State != "uncertain" {
			t.Fatalf("hash-only file adopted: state=%s, want uncertain", got.State)
		}
		if eff, ok := r.readEffect(t, row.ID); !ok || eff.Phase != "reserved" || eff.HasInstalledIno {
			t.Fatalf("hash-only effect adopted: %+v", eff)
		}
	})

	// Durability failure during recovery must retain uncertain rather than calling ObserveOnboarding.
	t.Run("refuse-unsynced-observation", func(t *testing.T) {
		r := newOnboardingPublishRig(t)
		row := r.prepareConfirmed(t, "unsynced")
		simulateCrashAtBoundary(t, r, row, "receipt")
		r.clock.Add(1)
		succ := newSuccessorHeartbeat(t, r, "unsynced-runner")
		failSyncOps := noDispatchRecoveryOps(t)
		failSyncOps.fsync = func(int) error { return errors.New("disk cache flush failed") }
		if _, err := r.fx.env.recoverOnboardingAction(ctx, row.ID, succ.Owner, r.lock, &failSyncOps); err != nil {
			t.Fatalf("unsynced recovery returned unexpected error: %v", err)
		}
		if got := r.readRow(t, row.ID); got.State != "uncertain" {
			t.Fatalf("unsynced file observed as %s, want uncertain", got.State)
		}
	})

	// Nil runner lock refuses immediately; drifted destination inode retains uncertain without observing.
	t.Run("nil-lock-and-destination-drift", func(t *testing.T) {
		r := newOnboardingPublishRig(t)
		row := r.prepareConfirmed(t, "destdrift")
		if _, err := r.fx.env.recoverOnboardingAction(ctx, row.ID, r.hb.Owner, nil, nil); !errors.Is(err, store.ErrOperatorInput) {
			t.Fatalf("nil lock = %v, want ErrOperatorInput", err)
		}
		simulateCrashAtBoundary(t, r, row, "receipt")
		origDir := r.fx.profiles
		movedDir := origDir + ".old"
		if err := os.Rename(origDir, movedDir); err != nil {
			t.Fatal(err)
		}
		if err := os.Mkdir(origDir, 0700); err != nil {
			t.Fatal(err)
		}
		_ = os.WriteFile(filepath.Join(origDir, "destdrift.proposed.json"), row.Artifact.V, 0600)
		// Policy validation fails when ProfilesID drifts; verify recovery never observes a replaced directory.
		r.clock.Add(1)
		succ := newSuccessorHeartbeat(t, r, "dest-drift-runner")
		guardOps := noDispatchRecoveryOps(t)
		_, _ = r.fx.env.recoverOnboardingAction(ctx, row.ID, succ.Owner, r.lock, &guardOps)
		if got := r.readRow(t, row.ID); got.State == "succeeded" {
			t.Fatal("replaced destination directory observed as succeeded")
		}
	})
}
