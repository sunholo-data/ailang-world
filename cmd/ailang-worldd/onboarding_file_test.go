package main

import (
	"bytes"
	"errors"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/sunholo-data/ailang-world/host/approval"
	"golang.org/x/sys/unix"
)

func init() {
	onboardingProposalSubtests = append(onboardingProposalSubtests, struct {
		name string
		fn   func(*testing.T)
	}{"files", testOnboardingProposalFiles})
}

func testOnboardingProposalFiles(t *testing.T) {
	t.Run("exact_syscalls_and_non_loader_stage", func(t *testing.T) {
		pf := newOnboardingPublishFixture(t)
		row := pf.prepareConfirmed(t, "fileproj")
		base := defaultOnboardingFileOps(onboardingFileOps{})
		var stageNames []string
		var chmodModes []uint32
		var written bytes.Buffer
		var fsyncs, links, unlinks int
		hooks := &onboardingPublishHooks{
			fileOps: onboardingFileOps{
				openat: func(d int, p string, fl int, m uint32) (int, error) {
					stageNames = append(stageNames, p)
					return base.openat(d, p, fl, m)
				},
				fchmod: func(fd int, m uint32) error {
					chmodModes = append(chmodModes, m)
					return base.fchmod(fd, m)
				},
				write: func(fd int, p []byte) (int, error) {
					written.Write(p)
					return base.write(fd, p)
				},
				fsync: func(fd int) error {
					fsyncs++
					return base.fsync(fd)
				},
				linkat: func(od int, op string, nd int, np string, fl int) error {
					links++
					if np != "fileproj.proposed.json" || strings.HasSuffix(op, ".json") {
						t.Errorf("bad linkat %q -> %q", op, np)
					}
					return base.linkat(od, op, nd, np, fl)
				},
				unlinkat: func(d int, p string, fl int) error {
					unlinks++
					return base.unlinkat(d, p, fl)
				},
			},
		}
		if err := pf.env.publishOnboardingProfile(pf.ctx, row, pf.owner, hooks); err != nil {
			t.Fatal(err)
		}
		if len(stageNames) != 1 || !strings.HasPrefix(stageNames[0], onboardingStagePrefix) || !strings.HasSuffix(stageNames[0], onboardingStageSuffix) || strings.HasSuffix(stageNames[0], ".json") {
			t.Fatalf("stageNames=%v", stageNames)
		}
		if len(chmodModes) != 1 || chmodModes[0] != 0600 {
			t.Fatalf("chmodModes=%v", chmodModes)
		}
		if !bytes.Equal(written.Bytes(), row.Artifact.V) {
			t.Fatal("written bytes differed from frozen artifact")
		}
		if fsyncs != 3 || links != 1 || unlinks != 1 {
			t.Fatalf("counts fsync=%d link=%d unlink=%d, want 3/1/1", fsyncs, links, unlinks)
		}
	})

	t.Run("no_replace_existing_target", func(t *testing.T) {
		pf := newOnboardingPublishFixture(t)
		row := pf.prepareConfirmed(t, "noreplace")
		targetPath := filepath.Join(pf.profiles, "noreplace.proposed.json")
		preexisting := []byte("{\"existing\":true}\n")
		var preStat unix.Stat_t
		hooks := &onboardingPublishHooks{
			beforeGate: func(g string) error {
				if g == "link" {
					if err := os.WriteFile(targetPath, preexisting, 0600); err != nil {
						return err
					}
					return unix.Lstat(targetPath, &preStat)
				}
				return nil
			},
		}
		if err := pf.env.publishOnboardingProfile(pf.ctx, row, pf.owner, hooks); err == nil {
			t.Fatal("publish replaced existing target")
		}
		if got := pf.readRow(t, row.ID); got.State != "uncertain" {
			t.Fatalf("state=%q want uncertain", got.State)
		}
		after, err := os.ReadFile(targetPath)
		var afterStat unix.Stat_t
		if err != nil || !bytes.Equal(after, preexisting) || unix.Lstat(targetPath, &afterStat) != nil || onboardingStatID(afterStat) != onboardingStatID(preStat) {
			t.Fatalf("preexisting target was modified: %q (%v)", after, err)
		}
	})

	t.Run("no_active_collision_at_link", func(t *testing.T) {
		pf := newOnboardingPublishFixture(t)
		row := pf.prepareConfirmed(t, "activehit")
		activePath := filepath.Join(pf.profiles, "activehit.json")
		hooks := &onboardingPublishHooks{
			beforeGate: func(g string) error {
				if g == "link" {
					return os.WriteFile(activePath, []byte("{}\n"), 0600)
				}
				return nil
			},
		}
		if err := pf.env.publishOnboardingProfile(pf.ctx, row, pf.owner, hooks); err == nil {
			t.Fatal("publish succeeded despite active profile")
		}
		if got := pf.readRow(t, row.ID); got.State != "uncertain" {
			t.Fatalf("state=%q want uncertain", got.State)
		}
		if _, err := os.Lstat(filepath.Join(pf.profiles, "activehit.proposed.json")); !errors.Is(err, os.ErrNotExist) {
			t.Fatalf("proposed target created despite active collision: %v", err)
		}
	})

	t.Run("active_target_name_refused", func(t *testing.T) {
		pf := newOnboardingPublishFixture(t)
		badAction := approval.OnboardingAction{
			Kind:          approval.OnboardingProfilePropose,
			Destination:   pf.pol.ProfilesDir,
			DestinationID: pf.pol.ProfilesID,
			Target:        "bad.json",
			Profile:       &approval.OnboardingProfileIntent{Project: "bad", Root: "."},
		}
		if _, _, err := openOnboardingDestDir(pf.pol, badAction); err == nil {
			t.Fatal("openOnboardingDestDir accepted active .json target")
		}
	})

	for _, tc := range []struct {
		name string
		wrap func(base onboardingFileOps) onboardingFileOps
	}{
		{"wrong_mode_0644", func(base onboardingFileOps) onboardingFileOps {
			base.fchmod = func(fd int, _ uint32) error { return unix.Fchmod(fd, 0644) }
			return base
		}},
		{"partial_write", func(base onboardingFileOps) onboardingFileOps {
			base.write = func(fd int, p []byte) (int, error) {
				if len(p) > 4 {
					_, _ = unix.Write(fd, p[:4])
				}
				return 0, io.ErrShortWrite
			}
			return base
		}},
		{"fsync_stage_fail", func(base onboardingFileOps) onboardingFileOps {
			var n int
			base.fsync = func(fd int) error {
				n++
				if n == 1 {
					return errors.New("stage fsync failed")
				}
				return unix.Fsync(fd)
			}
			return base
		}},
		{"fsync_dir_link_fail", func(base onboardingFileOps) onboardingFileOps {
			var n int
			base.fsync = func(fd int) error {
				n++
				if n == 2 {
					return errors.New("dir link fsync failed")
				}
				return unix.Fsync(fd)
			}
			return base
		}},
		{"unlink_stage_fail", func(base onboardingFileOps) onboardingFileOps {
			base.unlinkat = func(int, string, int) error { return errors.New("unlink failed") }
			return base
		}},
		{"fsync_dir_clean_fail", func(base onboardingFileOps) onboardingFileOps {
			var n int
			base.fsync = func(fd int) error {
				n++
				if n == 3 {
					return errors.New("dir clean fsync failed")
				}
				return unix.Fsync(fd)
			}
			return base
		}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			pf := newOnboardingPublishFixture(t)
			row := pf.prepareConfirmed(t, "failfile")
			hooks := &onboardingPublishHooks{fileOps: tc.wrap(defaultOnboardingFileOps(onboardingFileOps{}))}
			if err := pf.env.publishOnboardingProfile(pf.ctx, row, pf.owner, hooks); err == nil {
				t.Fatalf("%s reported success", tc.name)
			}
			if got := pf.readRow(t, row.ID); got.State != "uncertain" {
				t.Fatalf("%s state=%q, want uncertain", tc.name, got.State)
			}
		})
	}
}
