package main

import (
	"database/sql"
	"encoding/json"
	"errors"
	"io"
	"os"
	"path/filepath"
	"slices"
	"testing"
	"time"

	"github.com/sunholo-data/ailang-world/host/authority"
	"github.com/sunholo-data/ailang-world/host/broker"
	"github.com/sunholo-data/ailang-world/host/store"
)

// Continue the real route after loss of the successful record response. Each
// turn opens its own handles; the replay rows prepare persisted crash windows.
func (p finishRechecks) finishCleanupRows(t *testing.T, initial store.OperatorActionRow, turn func() error,
	snapshot func() [7]string, log func(string) string) {
	t.Helper()
	f := p.f
	ctx := activationTestContext(t)
	row, err := f.db.OperatorAction(ctx, initial.ID, f.now)
	if err != nil {
		t.Fatal(err)
	}
	cas := operatorPreparationCAS(row)
	j, err := f.db.ReadOperatorFinishJournal(ctx, cas)
	if err != nil || j.RecordRef == "" {
		t.Fatalf("cleanup fixture lacks the observed record: %+v %v", j, err)
	}
	repo, wt := f.f.r.f, f.path()
	git := func(args ...string) string { return presetGit(t, repo, append([]string{"-C", wt}, args...)...) }
	admin := git("rev-parse", "--absolute-git-dir")
	head := func() string { return git("rev-parse", "--verify", "HEAD") }
	step := func(name string) store.OperatorStepReceipt {
		t.Helper()
		got, err := f.db.OperatorStep(ctx, store.OperatorStepKey{Action: cas, Kind: "cleanup", Identity: row.ID + ":" + name})
		if err != nil {
			t.Fatal(err)
		}
		return got
	}
	phase := func(name, want string, version int64) {
		t.Helper()
		got := step(name)
		if got.Owner != row.Owner || got.Phase != want || got.Version != version {
			t.Fatalf("%s step = %+v, want %s v%d", name, got, want, version)
		}
	}
	grants := func() []broker.Capability {
		return []broker.Capability{{Effect: "Workspace.Read", Scope: f.path(), ExpiresAt: f.now + 300, Budget: 1}}
	}
	mint := func(episode string) string {
		t.Helper()
		var id string
		if err := runnerWrite(f.creds, func(db *store.Credentials) error {
			var err error
			_, id, _, err = authority.Mint(ctx, db, episode, grants(), 300, f.now, io.Discard)
			return err
		}); err != nil {
			t.Fatal(err)
		}
		return id
	}
	present := func(id string, want bool) {
		t.Helper()
		got, found, err := f.db.ResolveSession(ctx, id)
		if err != nil || found != want || found && got.CredentialID != id {
			t.Fatalf("frozen credential found=%v, want %v: %v", found, want, err)
		}
	}
	refuse := func(t *testing.T, want error, attempt func() error, extra ...string) {
		t.Helper()
		files := append([]string{f.c.World, f.creds, filepath.Join(wt, ".git"), filepath.Join(admin, "HEAD"),
			filepath.Join(admin, "index"), filepath.Join(admin, "gitdir")}, extra...)
		before, afterPosts, reads := snapshot(), *p.recordPosts, log("reads")
		hash := finishRecordFixtureFiles(t, files...)
		if err := attempt(); !errors.Is(err, want) || snapshot() != before || *p.recordPosts != afterPosts ||
			log("reads") != reads || finishRecordFixtureFiles(t, files...) != hash {
			t.Fatalf("cleanup refusal changed state: %v, want %v", err, want)
		}
	}
	do := func(t *testing.T) {
		t.Helper()
		if err := turn(); err != nil {
			t.Fatal(err)
		}
	}
	active := func(t *testing.T) {
		t.Helper()
		got, err := f.db.OperatorAction(ctx, row.ID, f.now)
		if err != nil || got.State != "awaiting-pr-confirmation" || got.TerminalAt != 0 || got.Owner != row.Owner {
			t.Fatalf("cleanup made the action terminal before both effects were observed: %+v %v", got, err)
		}
	}
	t.Run("record-head-unproven", func(t *testing.T) {
		world, err := sql.Open("sqlite", runnerDB(f.c.World))
		if err != nil {
			t.Fatal(err)
		}
		defer world.Close()
		name := "world/episode-finish/" + row.Episode
		if _, err := world.ExecContext(ctx, "DELETE FROM epoch_registry_heads WHERE registry_name=?", name); err != nil {
			t.Fatal(err)
		}
		defer func() {
			if _, err := world.ExecContext(ctx, "INSERT INTO epoch_registry_heads(registry_name,object_ref) VALUES(?,?)", name, j.RecordRef); err != nil {
				t.Fatal(err)
			}
		}()
		refuse(t, store.ErrOperatorConflict, turn)
	})
	t.Run("different-worktree", func(t *testing.T) {
		src := f.src
		src.workspace = t.TempDir()
		other := filepath.Join(src.workspace, row.Episode)
		presetGit(t, repo, "worktree", "add", "-q", "--detach", other, j.Commit.SHA)
		otherAdmin := presetGit(t, repo, "-C", other, "rev-parse", "--absolute-git-dir")
		refuse(t, errOperatorFinishFence, func() error { return f.env.cleanupFinish(ctx, f.c, f.h, src) },
			filepath.Join(other, ".git"), filepath.Join(otherAdmin, "HEAD"), filepath.Join(otherAdmin, "index"))
	})
	first := mint(row.Episode)
	second := mint(row.Episode)
	foreign := mint(row.Episode + "-foreign")
	world := finishRecordFixtureFiles(t, f.c.World)
	posts, reads, writes, remote := *p.recordPosts, log("reads"), log("writes"), snapshot()[3]
	do(t)
	active(t)
	phase("detach", "reserved", 1)
	phase("revoke", "reserved", 1)
	frozen := step("targets")
	var targets store.OperatorFinishCleanup
	if err := json.Unmarshal(frozen.Receipt, &targets); err != nil || targets.SHA != j.Commit.SHA ||
		targets.Admin != admin || targets.Ref != j.Pushed.Ref || targets.Record != j.RecordRef ||
		!slices.Contains(targets.Credentials, first) || !slices.Contains(targets.Credentials, second) ||
		slices.Contains(targets.Credentials, foreign) {
		t.Fatalf("cleanup did not freeze both exact targets: %+v %v", targets, err)
	}
	var later string
	savedNow := f.now
	defer func() { f.now = savedNow }()
	// A real resume requires all prior credentials to be expired, and it
	// appends its own ID to the real start record in the mint transaction.
	if err := runnerWrite(f.creds, func(db *store.Credentials) error {
		rows, err := db.ListEpisodeSessions(ctx, row.Episode)
		if err != nil {
			return err
		}
		for _, session := range rows {
			f.now = max(f.now, session.ExpiresAt+1)
		}
		previous := store.CurrentEpisodeCredential(p.start, rows)
		_, later, _, err = authority.MintResumed(ctx, db, row.Episode, authority.ProfileBinding{},
			grants(), 300, f.now, io.Discard, store.EpisodeResume{ResumedFrom: previous,
				ResumedAt: time.Unix(f.now, 0).UTC().Format(time.RFC3339), TTLS: 300, PresetFileSHA256: p.start.Preset.SHA256})
		return err
	}); err != nil {
		t.Fatal(err)
	}
	t.Run("retry-other-target", func(t *testing.T) {
		bad := targets
		bad.Admin += "-other"
		const q = "UPDATE operator_action_steps SET receipt=? WHERE action_id=? AND identity=?"
		p.exec(t, q, recordFixtureJSON(t, bad), row.ID, row.ID+":targets")
		defer p.exec(t, q, frozen.Receipt, row.ID, row.ID+":targets")
		refuse(t, store.ErrOperatorConflict, turn)
	})
	do(t)
	phase("detach", "reserved", 2)
	active(t)
	t.Run("stale-cleanup-owner", func(t *testing.T) {
		p.exec(t, "UPDATE operator_runner_state SET owner=?", f.h.Owner.Nonce+"-next")
		defer p.exec(t, "UPDATE operator_runner_state SET owner=?", f.h.Owner.Nonce)
		refuse(t, store.ErrOperatorRunner, turn)
	})
	t.Run("moved-head", func(t *testing.T) {
		git("update-ref", targets.Ref, p.start.Base.SHA, targets.SHA)
		defer git("update-ref", targets.Ref, targets.SHA, p.start.Base.SHA)
		refuse(t, errOperatorFinishFence, turn)
	})
	t.Run("different-ref-same-sha", func(t *testing.T) {
		const other = "refs/heads/cleanup-fixture-other"
		git("update-ref", other, targets.SHA)
		defer git("update-ref", "-d", other)
		git("symbolic-ref", "HEAD", other)
		defer git("symbolic-ref", "HEAD", targets.Ref)
		refuse(t, errOperatorFinishFence, turn)
	})
	t.Run("detach-unproven", func(t *testing.T) {
		marker := filepath.Join(f.home, "ignore-detach")
		seedStartFixtureFile(t, marker, nil)
		defer func() {
			if err := os.Remove(marker); err != nil {
				t.Fatal(err)
			}
		}()
		refuse(t, errOperatorFinishFence, turn)
	})
	finishFixtureRow(t, "detach-effect-on-replay", func(t *testing.T) {
		do(t)
		phase("detach", "observed", 3)
		if head() != targets.SHA || string(readStartFixtureFile(t, filepath.Join(admin, "HEAD"))) != targets.SHA+"\n" ||
			git("rev-parse", targets.Ref) != targets.SHA {
			t.Fatal("cleanup failed to observe exact detached HEAD and preserve its branch")
		}
		active(t)
	})
	t.Run("detach-observation-replay", func(t *testing.T) {
		// Crash after the effect but before its receipt. Pin the same reserved v2 row.
		p.exec(t, "UPDATE operator_action_steps SET phase='reserved',version=2,receipt=NULL WHERE kind='cleanup' AND identity=?", row.ID+":detach")
		trace := serviceFileHash(p.effectTrace)
		do(t)
		phase("detach", "observed", 3)
		if serviceFileHash(p.effectTrace) != trace {
			t.Fatal("attested detached HEAD was written twice")
		}
	})
	do(t)
	phase("revoke", "reserved", 2)
	active(t)
	t.Run("revoke-unproven", func(t *testing.T) {
		p.exec(t, "CREATE TRIGGER fixture_keep_credential BEFORE DELETE ON session_credentials BEGIN SELECT RAISE(IGNORE); END")
		defer p.exec(t, "DROP TRIGGER fixture_keep_credential")
		refuse(t, store.ErrOperatorConflict, turn)
	})
	t.Run("revoke-foreign-id", func(t *testing.T) {
		changed := targets
		changed.Credentials = append(slices.Clone(targets.Credentials), foreign)
		const q = "UPDATE operator_action_steps SET receipt=? WHERE action_id=? AND identity IN (?,?)"
		p.exec(t, q, recordFixtureJSON(t, changed), row.ID, row.ID+":targets", row.ID+":detach")
		defer p.exec(t, q, frozen.Receipt, row.ID, row.ID+":targets", row.ID+":detach")
		refuse(t, store.ErrOperatorConflict, turn)
	})
	finishFixtureRow(t, "revoke-partial-replay", func(t *testing.T) {
		if err := runnerWrite(f.creds, func(db *store.Credentials) error { return authority.Revoke(ctx, db, first) }); err != nil {
			t.Fatal(err)
		}
		present(first, false)
		present(second, true)
		do(t)
		phase("revoke", "observed", 3)
		for _, id := range targets.Credentials {
			present(id, false)
		}
		present(later, true)
		present(foreign, true)
		active(t)
	})
	finishFixtureRow(t, "terminal-after-receipts", func(t *testing.T) {
		do(t)
		got, err := f.db.OperatorAction(ctx, row.ID, f.now)
		if err != nil || got.State != "succeeded" || got.Owner != "" || got.TerminalAt != f.now {
			t.Fatalf("fully observed cleanup was not terminal: %+v %v", got, err)
		}
		if finishRecordFixtureFiles(t, f.c.World) != world || *p.recordPosts != posts || log("reads") != reads ||
			log("writes") != writes || snapshot()[3] != remote {
			t.Fatal("cleanup repeated a World record or mutated a remote ref or PR")
		}
		refuse(t, store.ErrOperatorMissing, turn)
	})
}
