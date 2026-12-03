package main

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"syscall"
	"testing"

	"github.com/sunholo-data/ailang-world/host/approval"
	"github.com/sunholo-data/ailang-world/host/approval/approvaltest"
	"github.com/sunholo-data/ailang-world/host/store"
)

func TestOperatorHerdrDispatchTicket(t *testing.T) {
	t.Run("symlink", func(t *testing.T) {
		home := t.TempDir()
		e := serviceEnv{paths: servicePaths{Record: filepath.Join(home, "service.json")}}
		job := operatorLaunchJob{config: runnerConfig{Home: home, UID: os.Getuid(), Herdr: &operatorHerdrConfig{}},
			row: store.OperatorActionRow{ID: herdrAction}, secret: [32]byte{1}}
		path := e.herdrTicket(herdrAction)
		if err := os.Mkdir(filepath.Dir(path), 0700); err != nil {
			t.Fatal(err)
		}
		target := filepath.Join(home, "existing")
		original := []byte("keep this file")
		seedStartFixtureFile(t, target, original)
		if err := os.Symlink(target, path); err != nil {
			t.Fatal(err)
		}
		call := func(_ context.Context, args ...string) ([]byte, error) {
			t.Fatalf("existing ticket path reached the adapter: %q", args)
			return nil, nil
		}
		if err := e.dispatchOperatorHerdr(activationTestContext(t), job, call); !errors.Is(err, os.ErrExist) {
			t.Fatalf("dispatch over a symlink = %v, want an existing-path refusal", err)
		}
		if got, err := os.Readlink(path); err != nil || got != target {
			t.Fatalf("ticket symlink changed: %q, %v", got, err)
		}
		if got := readStartFixtureFile(t, target); !bytes.Equal(got, original) {
			t.Fatalf("ticket symlink target changed: %q", got)
		}
	})
}

// Reserve through the store so the ticket must match a genuine launch grant.
// The prepared files and mint are shared by both modes. Re-sign the action
// with the interactive facts before reserving, without needing a live pane.
func reserveHerdrGuardLaunch(t *testing.T, interactive bool) (*operatorLaunchRig, operatorLaunchJob, *approval.OperatorMintProof) {
	t.Helper()
	f := newOperatorLaunchRig(t, fakeLaunchMarker)
	id := f.action.ID
	row, err := f.db.OperatorAction(f.ctx, id, f.now)
	if err != nil {
		t.Fatal(err)
	}
	if interactive {
		f.c.Herdr = &operatorHerdrConfig{Session: "w472e4", Workspace: "w1", Pane: "w1:p1", Terminal: "term_661a55834f43d1"}
		config, err := json.Marshal(f.c)
		if err != nil {
			t.Fatal(err)
		}
		p := f.env.runnerPaths()
		if err := f.env.atomic(p.Record, config, 0600); err != nil {
			t.Fatal(err)
		}
		if err := f.env.atomic(p.Plist, []byte(runnerPlist(p, f.c, config)), 0600); err != nil {
			t.Fatal(err)
		}
		a := &f.action
		a.Options.Headless = false
		a.Argv = approval.OperatorArgv(a.Kind, a.Episode, a.Options)
		a.Resolution = append(a.Resolution,
			approval.OperatorResolved{Name: "launch_destination", Value: f.c.Herdr.destination()},
			approval.OperatorResolved{Name: "launch_herdr_config", Value: serviceHash(config)})
		slices.SortFunc(a.Resolution, func(l, r approval.OperatorResolved) int { return strings.Compare(l.Name, r.Name) })
		wire, err := approval.CanonicalOperatorAction(*a)
		if err != nil {
			t.Fatal(err)
		}
		digest, err := approval.OperatorSignatureDigest(*a)
		if err != nil {
			t.Fatal(err)
		}
		msg, err := approval.OperatorActionMessage(digest, [32]byte(row.Challenge), row.ExpiresAt)
		if err != nil {
			t.Fatal(err)
		}
		artifact := approvaltest.NewSigner(51).Sign(approval.OperatorActionNamespace, msg)
		f.exec(t, "UPDATE operator_actions SET action=?, digest=?, artifact=? WHERE id=?", wire, digest[:], artifact, id)
	}
	proof, err := recheckFileApproval(f.ctx, f.c.Credentials, f.action, f.now)
	if err != nil {
		t.Fatal(err)
	}
	ready, err := f.db.ReadOperatorStartRecovery(f.ctx, id)
	if err != nil || ready.Window != store.OperatorStartPrepared {
		t.Fatalf("prepared launch: %+v, %v", ready, err)
	}
	job := operatorLaunchJob{config: f.c, row: row, secret: [32]byte{31, 5}}
	if err := runnerWrite(f.c.Credentials, func(db *store.Credentials) error {
		return db.ReserveOperatorLaunch(f.ctx, ready, job.secret, proof, func() int64 { return f.now })
	}); err != nil {
		t.Fatal(err)
	}
	return f, job, proof
}

func TestOperatorHerdrWorkerTicket(t *testing.T) {
	f, job, _ := reserveHerdrGuardLaunch(t, true)
	e, id := f.env, job.row.ID
	path := e.herdrTicket(id)
	worker := func(pane string) error {
		return e.executeHerdrWorker(f.ctx, id, io.Discard, f.c.Executables[e.paths.Binary], pane, nil)
	}
	// The service record is first consulted after the ticket gates. Its
	// absence gives the valid-ticket control a distinct error before launch.
	if err := os.Remove(e.paths.Record); err != nil {
		t.Fatal(err)
	}
	seedStartFixtureFile(t, path, job.secret[:])
	defer func() { _ = os.Remove(path) }()
	if err := os.Chmod(path, 0600); err != nil {
		t.Fatal(err)
	}
	pane := f.c.Herdr.Pane
	var missing *os.PathError
	if err := worker(pane); !errors.Is(err, os.ErrNotExist) || !errors.As(err, &missing) || missing.Path != e.paths.Record {
		t.Fatalf("exact ticket and pane did not reach service record read: %v", err)
	}
	t.Run("pane-id", func(t *testing.T) {
		if err := worker("w1:p2"); !errors.Is(err, store.ErrOperatorConflict) {
			t.Fatalf("worker with a different pane ID = %v, want conflict", err)
		}
	})
	target := filepath.Join(filepath.Dir(path), "ticket-target")
	if err := os.Rename(path, target); err != nil {
		t.Fatal(err)
	}
	t.Run("symlink", func(t *testing.T) {
		if err := os.Symlink(target, path); err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { _ = os.Remove(path) })
		if err := worker(pane); !errors.Is(err, syscall.ELOOP) {
			t.Fatalf("worker ticket symlink = %v, want no-follow open refusal", err)
		}
	})
	for _, row := range []struct {
		name string
		make func() error
	}{
		{"hard-link", func() error { return os.Link(target, path) }},
		{"public-mode", func() error {
			if err := os.WriteFile(path, job.secret[:], 0600); err != nil {
				return err
			}
			return os.Chmod(path, 0644)
		}},
		{"fifo", func() error { return syscall.Mkfifo(path, 0600) }},
	} {
		t.Run(row.name, func(t *testing.T) {
			if err := row.make(); err != nil {
				t.Fatal(err)
			}
			t.Cleanup(func() { _ = os.Remove(path) })
			if err := worker(pane); !errors.Is(err, store.ErrOperatorConflict) {
				t.Fatalf("worker ticket %s = %v, want conflict", row.name, err)
			}
		})
	}
}

func TestOperatorHerdrAdoptionTuple(t *testing.T) {
	f, job, proof := reserveHerdrGuardLaunch(t, true)
	id := job.row.ID
	exact := store.OperatorLaunchReceipt{Run: id, Executable: operatorFileFact(f.action, "launch_binary_sha256"),
		PID: 42, Birth: "first process birth", Status: "launched"}
	if err := runnerWrite(f.creds, func(db *store.Credentials) error {
		if err := db.AuthorizeOperatorSpawn(f.ctx, id, job.secret, proof, func() int64 { return f.now }); err != nil {
			return err
		}
		launch, err := db.ReadOperatorLaunch(f.ctx, id)
		if err != nil {
			return err
		}
		return db.RecordOperatorLaunch(f.ctx, launch, exact, nil, f.now)
	}); err != nil {
		t.Fatal(err)
	}
	snapshot := bytes.ReplaceAll(herdrCapture(t, "metadata.json"), []byte("abc123"), []byte(id))
	call := func(_ context.Context, args ...string) ([]byte, error) {
		if !slices.Equal(args, []string{"api", "snapshot"}) {
			t.Fatalf("observation sent unexpected adapter argv: %q", args)
		}
		return snapshot, nil
	}
	if err := observeOperatorHerdr(f.ctx, job, call); err != nil {
		t.Fatalf("exact hand-off must be adopted: %v", err)
	}
	t.Run("lost-reply-exact-receipt", func(t *testing.T) {
		var runs int
		lose := func(ctx context.Context, args ...string) ([]byte, error) {
			if len(args) == 4 && args[0] == "pane" && args[1] == "run" {
				runs++
				return nil, io.EOF
			}
			return call(ctx, args...)
		}
		if err := f.env.runHerdrPane(f.ctx, job, lose); err != nil || runs != 1 {
			t.Fatalf("lost reply with an exact receipt: error=%v runs=%d", err, runs)
		}
	})
	t.Run("launch-read-conflict", func(t *testing.T) {
		// Keep both receipts exact but give the observed launch a version that
		// ReadOperatorLaunch rejects after decoding the receipt.
		t.Cleanup(func() {
			f.exec(t, "UPDATE operator_action_steps SET version=3 WHERE action_id=? AND kind='launch'", id)
		})
		f.exec(t, "UPDATE operator_action_steps SET version=2 WHERE action_id=? AND kind='launch'", id)
		launch, err := f.db.ReadOperatorLaunch(f.ctx, id)
		if !errors.Is(err, store.ErrOperatorConflict) || launch.Phase != "observed" ||
			launch.Key.Version != 2 || launch.Receipt != exact || launch.NoSpawn {
			t.Fatalf("want an observed launch with exact receipt and a read conflict: %+v, %v", launch, err)
		}
		if err := observeOperatorHerdr(f.ctx, job, call); !errors.Is(err, errOperatorHerdrUncertain) {
			t.Fatalf("observed launch with read conflict must remain uncertain: %v", err)
		}
	})
	for _, row := range []struct {
		name string
		edit func(*store.OperatorLaunchReceipt, *int)
	}{
		{"birth", func(r *store.OperatorLaunchReceipt, _ *int) { r.Birth = "another process birth" }},
		{"pid", func(r *store.OperatorLaunchReceipt, _ *int) { r.PID++ }},
		{"run", func(r *store.OperatorLaunchReceipt, _ *int) { r.Run = "oa-fedcba9876543210fedcba9876543210" }},
		{"version", func(_ *store.OperatorLaunchReceipt, v *int) { *v = 3 }},
	} {
		t.Run(row.name, func(t *testing.T) {
			receipt, version := exact, 2
			row.edit(&receipt, &version)
			wire, err := json.Marshal(receipt)
			if err != nil {
				t.Fatal(err)
			}
			f.exec(t, `UPDATE operator_action_steps SET receipt=?, version=?
				WHERE action_id=? AND kind='herdr-handoff' AND identity=?`, wire, version, id, job.config.Herdr.destination())
			if err := observeOperatorHerdr(f.ctx, job, call); !errors.Is(err, errOperatorHerdrUncertain) {
				t.Fatalf("adoption with a different %s = %v, want uncertainty", row.name, err)
			}
		})
	}
}

func TestOperatorHerdrTTYBinding(t *testing.T) {
	t.Run("headless-with-tty", func(t *testing.T) {
		f, job, _ := reserveHerdrGuardLaunch(t, false)
		e := f.env
		files, a, err := f.db.ReadOperatorSpawnInput(f.ctx, job.row.ID)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := e.launchInputs(f.ctx, f.c, f.src.workspace, job.row, files, a, f.db); err != nil {
			t.Fatalf("signed headless inputs must be valid: %v", err)
		}
		// The binding check uses only nilness. No terminal I/O is needed.
		tty, err := os.Open(e.paths.Binary)
		if err != nil {
			t.Fatal(err)
		}
		defer tty.Close()
		job.tty = tty
		if err := e.executeOperatorLaunch(f.ctx, job, io.Discard); !errors.Is(err, store.ErrOperatorConflict) {
			t.Fatalf("headless action with a TTY descriptor = %v, want conflict", err)
		}
	})
}

func TestOperatorHerdrPaneRun(t *testing.T) {
	t.Run("replaced-executable", func(t *testing.T) {
		binary := filepath.Join(t.TempDir(), "ailang-worldd")
		seedStartFixtureFile(t, binary, []byte("reviewed executable"))
		e := serviceEnv{paths: servicePaths{Binary: binary}}
		job := operatorLaunchJob{
			config: runnerConfig{Executables: map[string]string{binary: serviceFileHash(binary)}, Herdr: &operatorHerdrConfig{Pane: "w1:p1"}},
			row:    store.OperatorActionRow{ID: herdrAction},
		}
		seedStartFixtureFile(t, binary, []byte("changed executable"))
		call := func(_ context.Context, args ...string) ([]byte, error) {
			t.Fatalf("replaced executable reached adapter: %q", args)
			return nil, nil
		}
		if err := e.runHerdrPane(activationTestContext(t), job, call); !errors.Is(err, errOperatorHerdrUncertain) {
			t.Fatalf("run with a replaced executable = %v, want uncertainty", err)
		}
	})
}

// A real FIFO has no ticket payload. Supply size independently so the kind
// row exercises IsRegular with the other four stat checks satisfied.
type operatorHerdrTicketFIFOInfo struct{ os.FileInfo }

func (operatorHerdrTicketFIFOInfo) Size() int64 { return 32 }

func TestOperatorHerdrTicketStat(t *testing.T) {
	for _, row := range []struct {
		name      string
		mode      os.FileMode
		size      int
		uidOffset int
		links     uint64
		want      bool
	}{
		{"exact", 0600, 32, 0, 1, true},
		{"foreign-uid", 0600, 32, 1, 1, false},
		{"size-31", 0600, 31, 0, 1, false},
		{"size-33", 0600, 33, 0, 1, false},
		{"mode-0644", 0644, 32, 0, 1, false},
		{"mode-0400", 0400, 32, 0, 1, false},
		{"fifo", os.ModeNamedPipe | 0600, 32, 0, 1, false},
		{"hard-link", 0600, 32, 0, 2, false},
	} {
		t.Run(row.name, func(t *testing.T) {
			path := filepath.Join(t.TempDir(), "ticket")
			fifo := row.mode.Type() == os.ModeNamedPipe
			if fifo {
				if err := syscall.Mkfifo(path, 0600); err != nil {
					t.Fatal(err)
				}
			} else if err := os.WriteFile(path, make([]byte, row.size), 0600); err != nil {
				t.Fatal(err)
			}
			if err := os.Chmod(path, row.mode.Perm()); err != nil {
				t.Fatal(err)
			}
			if row.links == 2 {
				if err := os.Link(path, path+".link"); err != nil {
					t.Fatal(err)
				}
			}
			info, err := os.Stat(path)
			if err != nil {
				t.Fatal(err)
			}
			if fifo {
				info = operatorHerdrTicketFIFOInfo{info}
			}
			raw := info.Sys().(*syscall.Stat_t)
			if info.Mode() != row.mode || info.Size() != int64(row.size) ||
				int(raw.Uid) != os.Getuid() || uint64(raw.Nlink) != row.links {
				t.Fatalf("unexpected ticket fixture: mode=%v size=%d uid=%d links=%d",
					info.Mode(), info.Size(), raw.Uid, raw.Nlink)
			}
			if got := validOperatorHerdrTicketStat(info, os.Getuid()+row.uidOffset); got != row.want {
				t.Fatalf("ticket stat predicate accepted=%v, want %v", got, row.want)
			}
		})
	}
}

func TestOperatorHerdrLaunchClassification(t *testing.T) {
	for _, row := range []struct {
		name   string
		launch store.OperatorLaunchSnapshot
		err    error
	}{
		{"reserved-no-spawn", store.OperatorLaunchSnapshot{Phase: "reserved", NoSpawn: true}, nil},
		{"unknown-phase", store.OperatorLaunchSnapshot{Phase: "lost"}, nil},
		{"read-error", store.OperatorLaunchSnapshot{Phase: "observed"}, io.EOF},
	} {
		t.Run(row.name, func(t *testing.T) {
			if got := classifyOperatorHerdrLaunch(row.launch, row.err); got != errOperatorHerdrUncertain {
				t.Fatalf("launch classification = %v, want the uncertain sentinel", got)
			}
		})
	}
}

func TestOperatorHerdrObservationWording(t *testing.T) {
	f, job, _ := reserveHerdrGuardLaunch(t, true)
	snapshot := bytes.ReplaceAll(herdrCapture(t, "metadata.json"), []byte("abc123"), []byte(job.row.ID))
	for _, row := range []struct {
		name   string
		runErr error
		want   string
	}{
		{"accepted", nil, "herdr hand-off pending confirmation; inspect service runner launch-status"},
		{"transport-error", io.EOF, "blocked or uncertain; inspect service runner launch-status"},
	} {
		t.Run(row.name, func(t *testing.T) {
			var calls []string
			call := func(_ context.Context, args ...string) ([]byte, error) {
				switch {
				case slices.Equal(args[:min(len(args), 2)], []string{"pane", "run"}):
					calls = append(calls, "run")
					return nil, row.runErr
				case slices.Equal(args, []string{"api", "snapshot"}):
					calls = append(calls, "snapshot")
					return snapshot, nil
				default:
					t.Fatalf("unexpected hand-off argv: %q", args)
					return nil, nil
				}
			}
			err := f.env.runHerdrPane(f.ctx, job, call)
			if !slices.Equal(calls, []string{"run", "snapshot"}) {
				t.Fatalf("hand-off calls = %v, want one run then one snapshot", calls)
			}
			if err == nil || operatorLaunchFailure(err) != row.want {
				t.Fatalf("hand-off log = %q (%v), want %q", operatorLaunchFailure(err), err, row.want)
			}
		})
	}
}
