package main

import (
	"bytes"
	"errors"
	"fmt"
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
	r := newOnboardingPublishRig(t)
	origGomod, err := os.ReadFile(filepath.Join(r.repo, "go.mod"))
	if err != nil {
		t.Fatal(err)
	}
	cleanProfiles := func(st *testing.T, actionID string) {
		st.Helper()
		_ = os.WriteFile(filepath.Join(r.repo, "go.mod"), origGomod, 0600)
		if entries, err := os.ReadDir(r.profiles); err == nil {
			for _, e := range entries {
				_ = os.Remove(filepath.Join(r.profiles, e.Name()))
			}
		}
		if actionID != "" {
			credSQL(st, r.pol.Store, fmt.Sprintf("DELETE FROM onboarding_effects WHERE action_id = '%s'; DELETE FROM onboarding_actions WHERE id = '%s'", actionID, actionID))
		}
		r.beat(st)
	}

	t.Run("ordered_syscalls_and_frozen_bytes", func(t *testing.T) {
		confirmed := r.requestAndConfirm(t, 501, r.repo, "fileok")
		defer cleanProfiles(t, confirmed.ID)

		var trace []string
		var stageNames []string
		env := r.env
		env.onboardingOps = &onboardingFileOps{
			openat: func(dirfd int, path string, flags int, mode uint32) (int, error) {
				stageNames = append(stageNames, path)
				trace = append(trace, "openat")
				return unix.Openat(dirfd, path, flags, mode)
			},
			fchmod: func(fd int, mode uint32) error {
				trace = append(trace, fmt.Sprintf("fchmod:%04o", mode))
				return unix.Fchmod(fd, mode)
			},
			write: func(f *os.File, b []byte) (int, error) {
				trace = append(trace, "write")
				return f.Write(b)
			},
			fsyncFile: func(fd int) error {
				trace = append(trace, "fsyncFile")
				return unix.Fsync(fd)
			},
			linkat: func(olddirfd int, oldpath string, newdirfd int, newpath string, flags int) error {
				if flags != 0 || olddirfd != newdirfd || newpath != "fileok.proposed.json" {
					t.Errorf("bad linkat args: old=%d/%s new=%d/%s flags=%d", olddirfd, oldpath, newdirfd, newpath, flags)
				}
				trace = append(trace, "linkat")
				return unix.Linkat(olddirfd, oldpath, newdirfd, newpath, flags)
			},
			fsyncDir: func(fd int) error {
				trace = append(trace, "fsyncDir")
				return unix.Fsync(fd)
			},
			unlinkat: func(dirfd int, path string, flags int) error {
				trace = append(trace, "unlinkat")
				return unix.Unlinkat(dirfd, path, flags)
			},
		}
		env.onboardingBeforeGate = func(g onboardingPublishGate) error {
			if g == gateBeforeLink {
				eff, n := r.readEffect(t, confirmed.ID)
				if n != 1 || !eff.HasStagingIno || eff.StagingIno == 0 {
					t.Fatalf("staging inode not durably persisted before Linkat: n=%d eff=%+v", n, eff)
				}
				trace = append(trace, "pinned")
			}
			return nil
		}

		if err := env.publishOnboardingProfile(r.ctx, confirmed.ID, r.owner); err != nil {
			t.Fatalf("ordered publish failed: %v", err)
		}
		wantTrace := "openat,fchmod:0600,write,fsyncFile,pinned,linkat,fsyncDir,unlinkat,fsyncDir"
		if got := strings.Join(trace, ","); got != wantTrace {
			t.Fatalf("syscall order = %q, want %q", got, wantTrace)
		}
		if len(stageNames) != 1 || !strings.HasPrefix(stageNames[0], ".onboarding-stage-") || !strings.HasSuffix(stageNames[0], ".tmp") || strings.Contains(stageNames[0], ".json") {
			t.Fatalf("bad stage name grammar: %v", stageNames)
		}
		row := r.readAction(t, confirmed.ID)
		if row.State != "succeeded" {
			t.Fatalf("row state = %s, want succeeded", row.State)
		}
	})

	t.Run("rejects_active_target_and_tampered_frozen_bytes", func(t *testing.T) {
		confirmed := r.requestAndConfirm(t, 502, r.repo, "frozenchk")
		defer cleanProfiles(t, confirmed.ID)
		frozen, err := approval.DecodeOnboardingAction(confirmed.Envelope.V)
		if err != nil {
			t.Fatal(err)
		}
		noopGate := func(onboardingPublishGate, *approval.OnboardingFileID) error { return nil }
		noopPin := func(approval.OnboardingFileID) error { return nil }

		if _, _, err := stageAndLinkOnboardingFile(r.profiles, r.pol.ProfilesID, confirmed.ID, "frozenchk", "frozenchk.json", confirmed.Artifact.V, frozen.Artifact, r.env.fileOps(), noopGate, noopPin); err == nil {
			t.Fatal("active .json target was accepted")
		}
		trimmed := bytes.TrimSuffix(confirmed.Artifact.V, []byte("\n"))
		if _, _, err := stageAndLinkOnboardingFile(r.profiles, r.pol.ProfilesID, confirmed.ID, "frozenchk", "frozenchk.proposed.json", trimmed, serviceHash(trimmed), r.env.fileOps(), noopGate, noopPin); err == nil {
			t.Fatal("non-LF frozen bytes were accepted")
		}
		entries, _ := os.ReadDir(r.profiles)
		if len(entries) != 0 {
			t.Fatalf("refused targets left files: %v", entries)
		}
	})

	cases := []struct {
		name  string
		setup func(t *testing.T, targetPath string) (*onboardingFileOps, func())
	}{
		{
			name: "partial_write",
			setup: func(t *testing.T, _ string) (*onboardingFileOps, func()) {
				return &onboardingFileOps{
					write: func(f *os.File, b []byte) (int, error) { return f.Write(b[:len(b)-1]) },
				}, nil
			},
		},
		{
			name: "chmod_mode_drift_0644",
			setup: func(t *testing.T, _ string) (*onboardingFileOps, func()) {
				return &onboardingFileOps{
					fchmod: func(fd int, _ uint32) error { return unix.Fchmod(fd, 0644) },
				}, nil
			},
		},
		{
			name: "stage_fsync_failure",
			setup: func(t *testing.T, _ string) (*onboardingFileOps, func()) {
				return &onboardingFileOps{
					fsyncFile: func(int) error { return errors.New("stage fsync failed") },
				}, nil
			},
		},
		{
			name: "no_replace_linkat_race_preserves_existing",
			setup: func(t *testing.T, targetPath string) (*onboardingFileOps, func()) {
				var preIno uint64
				return &onboardingFileOps{
						linkat: func(olddirfd int, oldpath string, newdirfd int, newpath string, flags int) error {
							if err := os.WriteFile(targetPath, []byte("preexisting\n"), 0600); err != nil {
								t.Fatal(err)
							}
							var st unix.Stat_t
							if err := unix.Lstat(targetPath, &st); err != nil {
								t.Fatal(err)
							}
							preIno = st.Ino
							return unix.Linkat(olddirfd, oldpath, newdirfd, newpath, flags)
						},
					}, func() {
						got, err := os.ReadFile(targetPath)
						var st unix.Stat_t
						_ = unix.Lstat(targetPath, &st)
						if err != nil || string(got) != "preexisting\n" || st.Ino != preIno {
							t.Fatalf("Linkat replaced existing target: ino=%d->%d bytes=%q err=%v", preIno, st.Ino, got, err)
						}
					}
			},
		},
		{
			name: "stage_tampered_before_link",
			setup: func(t *testing.T, _ string) (*onboardingFileOps, func()) {
				var stageName string
				return &onboardingFileOps{
					openat: func(dirfd int, path string, flags int, mode uint32) (int, error) {
						stageName = path
						return unix.Openat(dirfd, path, flags, mode)
					},
					fsyncFile: func(fd int) error {
						if err := unix.Fsync(fd); err != nil {
							return err
						}
						return os.WriteFile(filepath.Join(r.profiles, stageName), []byte("tampered\n"), 0600)
					},
				}, nil
			},
		},
		{
			name: "post_link_dir_fsync_failure",
			setup: func(t *testing.T, _ string) (*onboardingFileOps, func()) {
				return &onboardingFileOps{
					fsyncDir: func(int) error { return errors.New("post-link dir fsync failed") },
				}, nil
			},
		},
		{
			name: "cleanup_unlink_failure",
			setup: func(t *testing.T, _ string) (*onboardingFileOps, func()) {
				return &onboardingFileOps{
					unlinkat: func(int, string, int) error { return errors.New("stage unlink failed") },
				}, nil
			},
		},
		{
			name: "post_cleanup_second_dir_fsync_failure",
			setup: func(t *testing.T, _ string) (*onboardingFileOps, func()) {
				calls := 0
				return &onboardingFileOps{
					fsyncDir: func(fd int) error {
						calls++
						if calls == 2 {
							return errors.New("post-cleanup dir fsync failed")
						}
						return unix.Fsync(fd)
					},
				}, nil
			},
		},
		{
			name: "post_cleanup_mode_tampered_to_0644",
			setup: func(t *testing.T, targetPath string) (*onboardingFileOps, func()) {
				calls := 0
				return &onboardingFileOps{
					fsyncDir: func(fd int) error {
						calls++
						if err := unix.Fsync(fd); err != nil {
							return err
						}
						if calls == 2 {
							return os.Chmod(targetPath, 0644)
						}
						return nil
					},
				}, nil
			},
		},
	}

	for i, tc := range cases {
		idx := 520 + i
		t.Run(tc.name, func(t *testing.T) {
			proj := fmt.Sprintf("ff%d", idx)
			confirmed := r.requestAndConfirm(t, idx, r.repo, proj)
			defer cleanProfiles(t, confirmed.ID)
			targetPath := filepath.Join(r.profiles, proj+".proposed.json")
			ops, postCheck := tc.setup(t, targetPath)
			env := r.env
			env.onboardingOps = ops
			if err := env.publishOnboardingProfile(r.ctx, confirmed.ID, r.owner); err == nil {
				t.Fatalf("%s reported success", tc.name)
			}
			row := r.readAction(t, confirmed.ID)
			eff, effN := r.readEffect(t, confirmed.ID)
			if row.State != "uncertain" || effN != 1 || eff.Phase != "reserved" || eff.HasInstalledIno {
				t.Fatalf("%s bad post-failure state: row=%s eff=%+v (%d)", tc.name, row.State, eff, effN)
			}
			if postCheck != nil {
				postCheck()
			}
		})
	}
}
