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

func TestOnboardingRecovery(t *testing.T) {
	reopenTwice := func(t *testing.T, pf *onboardingPublishFixture, id string, ops onboardingFileOps) (store.OnboardingActionRow, store.OnboardingActionRow) {
		t.Helper()
		snap, err := pf.env.installedOnboardingService()
		if err != nil {
			t.Fatal(err)
		}
		pf.beat(t, "runner-restarted")
		r1Row := pf.readRow(t, id)
		if _, err := pf.env.recoverOnboardingProfile(pf.ctx, pf.pol, snap.UID, r1Row, pf.lock, ops); err != nil {
			t.Fatalf("reopen 1 error: %v", err)
		}
		after1 := pf.readRow(t, id)
		if _, err := pf.env.recoverOnboardingProfile(pf.ctx, pf.pol, snap.UID, after1, pf.lock, ops); err != nil {
			t.Fatalf("reopen 2 error: %v", err)
		}
		after2 := pf.readRow(t, id)
		return after1, after2
	}

	t.Run("cut_at_claim_unexpired", func(t *testing.T) {
		pf := newOnboardingPublishFixture(t)
		row := pf.prepareConfirmed(t, "cutclaim")
		err := pf.env.publishOnboardingProfile(pf.ctx, row, pf.owner, &onboardingPublishHooks{
			afterStep: func(s string) error {
				if s == "claim" {
					return errOnboardingSimulatedCrash
				}
				return nil
			},
		})
		if !errors.Is(err, errOnboardingSimulatedCrash) {
			t.Fatalf("err=%v", err)
		}
		a1, a2 := reopenTwice(t, pf, row.ID, onboardingFileOps{})
		if a1.State != "failed" || a2.State != "failed" || a1.Owner.Valid || a2.Owner.Valid {
			t.Fatalf("after claim recovery: %q / %q", a1.State, a2.State)
		}
		if entries, _ := os.ReadDir(pf.profiles); len(entries) != 0 {
			t.Fatalf("claim recovery created files: %v", entries)
		}
	})

	t.Run("cut_at_claim_expired", func(t *testing.T) {
		pf := newOnboardingPublishFixture(t)
		row := pf.prepareConfirmed(t, "cutclaimexp")
		_ = pf.env.publishOnboardingProfile(pf.ctx, row, pf.owner, &onboardingPublishHooks{
			afterStep: func(s string) error {
				if s == "claim" {
					return errOnboardingSimulatedCrash
				}
				return nil
			},
		})
		pf.clock.Store(row.ExpiresAt)
		a1, a2 := reopenTwice(t, pf, row.ID, onboardingFileOps{})
		if a1.State != "expired" || a2.State != "expired" || a1.Owner.Valid {
			t.Fatalf("after expired claim recovery: %q / %q", a1.State, a2.State)
		}
	})

	t.Run("cut_at_reserve_no_retry_no_inferred_failure", func(t *testing.T) {
		pf := newOnboardingPublishFixture(t)
		row := pf.prepareConfirmed(t, "cutres")
		_ = pf.env.publishOnboardingProfile(pf.ctx, row, pf.owner, &onboardingPublishHooks{
			afterStep: func(s string) error {
				if s == "reserve" {
					return errOnboardingSimulatedCrash
				}
				return nil
			},
		})
		pf.clock.Store(row.ExpiresAt + 10)
		var creates, links int
		ops := onboardingFileOps{
			openat: func(d int, p string, fl int, m uint32) (int, error) {
				if fl&unix.O_CREAT != 0 {
					creates++
				}
				return unix.Openat(d, p, fl, m)
			},
			linkat: func(od int, op string, nd int, np string, fl int) error {
				links++
				return unix.Linkat(od, op, nd, np, fl)
			},
		}
		a1, a2 := reopenTwice(t, pf, row.ID, ops)
		if a1.State != "uncertain" || a2.State != "uncertain" || creates != 0 || links != 0 {
			t.Fatalf("reserve recovery: a1=%q a2=%q creates=%d links=%d", a1.State, a2.State, creates, links)
		}
	})

	t.Run("cut_at_stage_no_retry_no_inferred_failure", func(t *testing.T) {
		pf := newOnboardingPublishFixture(t)
		row := pf.prepareConfirmed(t, "cutstage")
		_ = pf.env.publishOnboardingProfile(pf.ctx, row, pf.owner, &onboardingPublishHooks{
			afterStep: func(s string) error {
				if s == "stage_pin" {
					return errOnboardingSimulatedCrash
				}
				return nil
			},
		})
		var links int
		ops := onboardingFileOps{
			linkat: func(od int, op string, nd int, np string, fl int) error {
				links++
				return unix.Linkat(od, op, nd, np, fl)
			},
		}
		a1, a2 := reopenTwice(t, pf, row.ID, ops)
		if a1.State != "uncertain" || a2.State != "uncertain" || links != 0 {
			t.Fatalf("stage recovery: a1=%q a2=%q links=%d", a1.State, a2.State, links)
		}
		if _, err := os.Lstat(filepath.Join(pf.profiles, "cutstage.proposed.json")); !errors.Is(err, os.ErrNotExist) {
			t.Fatalf("stage recovery published target: %v", err)
		}
	})

	t.Run("hash_only_adoption_refused", func(t *testing.T) {
		pf := newOnboardingPublishFixture(t)
		row := pf.prepareConfirmed(t, "hashonly")
		_ = pf.env.publishOnboardingProfile(pf.ctx, row, pf.owner, &onboardingPublishHooks{
			afterStep: func(s string) error {
				if s == "stage_pin" {
					return errOnboardingSimulatedCrash
				}
				return nil
			},
		})
		// Drop a foreign file with identical bytes and 0600 mode, but a different inode.
		if err := os.WriteFile(filepath.Join(pf.profiles, "hashonly.proposed.json"), row.Artifact.V, 0600); err != nil {
			t.Fatal(err)
		}
		a1, a2 := reopenTwice(t, pf, row.ID, onboardingFileOps{})
		if a1.State != "uncertain" || a2.State != "uncertain" {
			t.Fatalf("hash-only file was adopted: a1=%q a2=%q", a1.State, a2.State)
		}
	})

	for _, tc := range []struct {
		cut     string
		project string
	}{
		{"link", "cutlink"},
		{"fsync_dir_clean", "cutsync"},
		{"observe", "cutobs"},
	} {
		t.Run("cut_at_"+tc.cut, func(t *testing.T) {
			pf := newOnboardingPublishFixture(t)
			row := pf.prepareConfirmed(t, tc.project)
			if err := pf.env.publishOnboardingProfile(pf.ctx, row, pf.owner, &onboardingPublishHooks{
				afterStep: func(s string) error {
					if s == tc.cut {
						return errOnboardingSimulatedCrash
					}
					return nil
				},
			}); !errors.Is(err, errOnboardingSimulatedCrash) {
				t.Fatalf("cut=%s publish err=%v", tc.cut, err)
			}
			pf.clock.Store(row.ExpiresAt + 50) // observation works even after expiry
			a1, a2 := reopenTwice(t, pf, row.ID, onboardingFileOps{})
			if a1.State != "succeeded" || a2.State != "succeeded" || a1.Owner.Valid {
				t.Fatalf("cut=%s recovery: a1=%q a2=%q", tc.cut, a1.State, a2.State)
			}
			eff, err := pf.readEffect(t, row.ID)
			if err != nil || eff.Phase != "observed" || !eff.InstalledIno.Valid || eff.InstalledIno != eff.StagingIno {
				t.Fatalf("cut=%s effect: %+v (%v)", tc.cut, eff, err)
			}
			wantName := tc.project + ".proposed.json"
			raw, err := os.ReadFile(filepath.Join(pf.profiles, wantName))
			if err != nil || !bytes.Equal(raw, row.Artifact.V) {
				t.Fatalf("cut=%s target mismatch: %v", tc.cut, err)
			}
			entries, _ := os.ReadDir(pf.profiles)
			if len(entries) != 1 || entries[0].Name() != wantName {
				t.Fatalf("cut=%s leftover files: %v", tc.cut, entries)
			}
		})
	}

	t.Run("fsync_failure_retains_uncertain", func(t *testing.T) {
		pf := newOnboardingPublishFixture(t)
		row := pf.prepareConfirmed(t, "syncfail")
		_ = pf.env.publishOnboardingProfile(pf.ctx, row, pf.owner, &onboardingPublishHooks{
			afterStep: func(s string) error {
				if s == "link" {
					return errOnboardingSimulatedCrash
				}
				return nil
			},
		})
		a1, a2 := reopenTwice(t, pf, row.ID, onboardingFileOps{
			fsync: func(int) error { return errors.New("io error") },
		})
		if a1.State != "uncertain" || a2.State != "uncertain" {
			t.Fatalf("fsync failure during recovery: a1=%q a2=%q", a1.State, a2.State)
		}
	})

	t.Run("requires_runner_lock_and_reads_effect_errors", func(t *testing.T) {
		pf := newOnboardingPublishFixture(t)
		row := pf.prepareConfirmed(t, "lockcheck")
		snap, _ := pf.env.installedOnboardingService()
		if _, err := pf.env.recoverOnboardingProfile(pf.ctx, pf.pol, snap.UID, row, nil, onboardingFileOps{}); err == nil {
			t.Fatal("recoverOnboardingProfile succeeded without runner lock")
		}
		if _, err := pf.readEffect(t, ""); !errors.Is(err, store.ErrOperatorInput) {
			t.Fatalf("empty action id ReadOnboardingEffect = %v, want ErrOperatorInput", err)
		}
		if _, err := pf.readEffect(t, row.ID); !errors.Is(err, store.ErrOperatorMissing) {
			t.Fatalf("unreserved ReadOnboardingEffect = %v, want ErrOperatorMissing", err)
		}
	})
}
