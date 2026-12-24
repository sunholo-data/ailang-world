package main

import (
	"bytes"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"golang.org/x/sys/unix"
)

func init() {
	onboardingProposalSubtests = append(onboardingProposalSubtests, struct {
		name string
		fn   func(*testing.T)
	}{"files", testOnboardingProposalFiles})
}

func testOnboardingProposalFiles(t *testing.T) {
	ctx := activationTestContext(t)
	// 1. Instrumented clean run: verify private non-loader stage name, 0600 mode, fsync order, pin-before-link, Linkat, dual dir sync.
	rig := newOnboardingPublishRig(t)
	row := rig.prepareConfirmed(t, "fileok")
	base := defaultOnboardingFileOps()
	var events []string
	var stageSeen string
	ops := base
	ops.openat = func(dfd int, p string, flags int, mode uint32) (int, error) {
		if strings.HasPrefix(p, onboardingStagePrefix) {
			stageSeen = p
			events = append(events, "stage-open")
		}
		return base.openat(dfd, p, flags, mode)
	}
	ops.fchmod = func(fd int, mode uint32) error {
		events = append(events, "fchmod")
		return base.fchmod(fd, mode)
	}
	ops.write = func(f *os.File, b []byte) (int, error) {
		events = append(events, "write")
		return base.write(f, b)
	}
	ops.fsync = func(fd int) error {
		var st unix.Stat_t
		if unix.Fstat(fd, &st) == nil && st.Mode&unix.S_IFMT == unix.S_IFDIR {
			events = append(events, "dir-fsync")
		} else {
			events = append(events, "file-fsync")
		}
		return base.fsync(fd)
	}
	ops.linkat = func(od int, op string, nd int, np string, fl int) error {
		eff, ok := rig.readEffect(t, row.ID)
		if !ok || !eff.HasStagingIno || eff.StagingIno == 0 {
			t.Fatalf("staging_ino must be persisted before Linkat: %+v (%t)", eff, ok)
		}
		events = append(events, "linkat")
		return base.linkat(od, op, nd, np, fl)
	}
	ops.unlinkat = func(dfd int, p string, fl int) error {
		events = append(events, "unlinkat")
		return base.unlinkat(dfd, p, fl)
	}
	if err := rig.fx.env.publishOnboardingProposal(ctx, row, rig.hb.Owner, rig.lock, &ops, nil); err != nil {
		t.Fatalf("instrumented publish: %v", err)
	}
	if !strings.HasPrefix(stageSeen, onboardingStagePrefix) || strings.HasSuffix(stageSeen, ".json") {
		t.Fatalf("stage name %q could match a JSON loader", stageSeen)
	}
	wantSeq := "stage-open,fchmod,write,file-fsync,linkat,dir-fsync,unlinkat,dir-fsync"
	if gotSeq := strings.Join(events, ","); gotSeq != wantSeq {
		t.Fatalf("syscall order = %s, want %s", gotSeq, wantSeq)
	}
	var st unix.Stat_t
	targetPath := filepath.Join(rig.fx.profiles, "fileok.proposed.json")
	eff, _ := rig.readEffect(t, row.ID)
	if err := unix.Lstat(targetPath, &st); err != nil || st.Mode&(unix.S_IFMT|0777) != (unix.S_IFREG|0600) ||
		st.Ino != eff.StagingIno || st.Nlink != 1 {
		t.Fatalf("final file stat mismatch: mode=%o ino=%d want=%d nlink=%d err=%v", st.Mode, st.Ino, eff.StagingIno, st.Nlink, err)
	}
	entries, _ := os.ReadDir(rig.fx.profiles)
	if len(entries) != 1 || entries[0].Name() != "fileok.proposed.json" {
		t.Fatalf("unexpected profiles dir entries: %v", entries)
	}

	// 2. Partial write, chmod failure, stage fsync failure, dir-sync-1 failure, unlink failure, dir-sync-2 failure -> never delivered.
	ioFailures := []struct {
		name  string
		patch func(*onboardingFileOps)
	}{
		{"partial-write", func(o *onboardingFileOps) {
			o.write = func(f *os.File, b []byte) (int, error) { return base.write(f, b[:len(b)-1]) }
		}},
		{"chmod-wrong-mode", func(o *onboardingFileOps) {
			o.fchmod = func(fd int, _ uint32) error { return base.fchmod(fd, 0644) }
		}},
		{"stage-fsync-fail", func(o *onboardingFileOps) {
			o.fsync = func(fd int) error {
				var s unix.Stat_t
				if unix.Fstat(fd, &s) == nil && s.Mode&unix.S_IFMT == unix.S_IFREG {
					return errors.New("stage fsync boom")
				}
				return base.fsync(fd)
			}
		}},
		{"dir-sync-1-fail", func(o *onboardingFileOps) {
			dirSyncs := 0
			o.fsync = func(fd int) error {
				var s unix.Stat_t
				if unix.Fstat(fd, &s) == nil && s.Mode&unix.S_IFMT == unix.S_IFDIR {
					dirSyncs++
					if dirSyncs == 1 {
						return errors.New("dir sync 1 boom")
					}
				}
				return base.fsync(fd)
			}
		}},
		{"unlink-fail", func(o *onboardingFileOps) {
			o.unlinkat = func(int, string, int) error { return errors.New("unlink boom") }
		}},
		{"dir-sync-2-fail", func(o *onboardingFileOps) {
			dirSyncs := 0
			o.fsync = func(fd int) error {
				var s unix.Stat_t
				if unix.Fstat(fd, &s) == nil && s.Mode&unix.S_IFMT == unix.S_IFDIR {
					dirSyncs++
					if dirSyncs == 2 {
						return errors.New("dir sync 2 boom")
					}
				}
				return base.fsync(fd)
			}
		}},
	}
	for i, tc := range ioFailures {
		t.Run(tc.name, func(t *testing.T) {
			r := newOnboardingPublishRig(t)
			pRow := r.prepareConfirmed(t, "failio")
			fops := base
			tc.patch(&fops)
			if err := r.fx.env.publishOnboardingProposal(ctx, pRow, r.hb.Owner, r.lock, &fops, nil); err == nil {
				t.Fatalf("%d %s unexpectedly succeeded", i, tc.name)
			}
			if got := r.readRow(t, pRow.ID); got.State != "uncertain" {
				t.Fatalf("%s: state=%s, want uncertain", tc.name, got.State)
			}
		})
	}

	// 3. Stage bytes tampered before Linkat and existing target (no replacement!) must both refuse and preserve existing target.
	t.Run("tamper-and-no-replace", func(t *testing.T) {
		r1 := newOnboardingPublishRig(t)
		row1 := r1.prepareConfirmed(t, "tampered")
		fops1 := base
		var capturedStage string
		fops1.openat = func(dfd int, p string, fl int, m uint32) (int, error) {
			if strings.HasPrefix(p, onboardingStagePrefix) {
				capturedStage = filepath.Join(r1.fx.profiles, p)
			}
			return base.openat(dfd, p, fl, m)
		}
		err := r1.fx.env.publishOnboardingProposal(ctx, row1, r1.hb.Owner, r1.lock, &fops1, func(b string) error {
			if b == "link" {
				_ = os.WriteFile(capturedStage, []byte("{\"corrupt\":true}\n"), 0600)
			}
			return nil
		})
		if err == nil || r1.readRow(t, row1.ID).State != "uncertain" {
			t.Fatalf("tampered stage accepted: err=%v state=%s", err, r1.readRow(t, row1.ID).State)
		}

		// Race: pre-existing target planted right inside linkat wrapper (after gate("link")) proves Linkat never overwrites!
		r2 := newOnboardingPublishRig(t)
		row2 := r2.prepareConfirmed(t, "existing")
		existingPath := filepath.Join(r2.fx.profiles, "existing.proposed.json")
		sentinel := []byte("{\"preexisting\":true}\n")
		fops2 := base
		fops2.linkat = func(od int, op string, nd int, np string, fl int) error {
			_ = os.WriteFile(existingPath, sentinel, 0600)
			return base.linkat(od, op, nd, np, fl)
		}
		if err := r2.fx.env.publishOnboardingProposal(ctx, row2, r2.hb.Owner, r2.lock, &fops2, nil); err == nil {
			t.Fatal("Linkat replaced an existing target")
		}
		afterBytes, _ := os.ReadFile(existingPath)
		if !bytes.Equal(afterBytes, sentinel) || r2.readRow(t, row2.ID).State != "uncertain" {
			t.Fatalf("existing target overwritten or wrong state: %q state=%s", afterBytes, r2.readRow(t, row2.ID).State)
		}
	})
}
