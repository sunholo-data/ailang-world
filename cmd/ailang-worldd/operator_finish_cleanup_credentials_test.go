package main

import (
	"encoding/json"
	"fmt"
	"io"
	"path/filepath"
	"slices"
	"testing"
	"time"

	"github.com/sunholo-data/ailang-world/host/authority"
	"github.com/sunholo-data/ailang-world/host/broker"
	"github.com/sunholo-data/ailang-world/host/store"
)

func TestOperatorFinishCleanupCredentialFreeze(t *testing.T) {
	f := newCleanupFenceFixture(t)
	now := f.src.clock()
	episode := f.row.Episode
	rows, err := f.db.ListEpisodeSessions(f.ctx, episode)
	if err != nil || len(rows) != 1 {
		t.Fatalf("need the initial credential: %+v %v", rows, err)
	}
	want := []string{rows[0].CredentialID}
	const foreignEpisode = "foreign-cleanup"
	foreign := finishSHA([]byte(foreignEpisode))
	// The store exposes single-session transactions, with no batch mint API.
	// Reuse one writer and persist all 501 mappings through the migrated store.
	if err := runnerWrite(f.c.Credentials, func(db *store.Credentials) error {
		for i := range store.MaxListSessions {
			id := finishSHA([]byte(fmt.Sprintf("fixture credential %d", i)))
			row := store.SessionRow{CredentialID: id, EpisodeID: episode, GrantsJSON: "[]", CreatedAt: now + 1, ExpiresAt: now + 300}
			if err := db.MintSession(f.ctx, row); err != nil {
				return err
			}
			want = append(want, id)
		}
		return db.MintSession(f.ctx, store.SessionRow{
			CredentialID: foreign, EpisodeID: foreignEpisode, GrantsJSON: "[]", CreatedAt: now, ExpiresAt: now + 300,
		})
	}); err != nil {
		t.Fatal(err)
	}
	capped, err := f.db.ListSessions(f.ctx, episode, store.MaxListSessions)
	if err != nil || len(capped) != store.MaxListSessions {
		t.Fatalf("bounded list positive control: %d %v", len(capped), err)
	}
	f.advance(t) // reserve exact targets through the runner
	var frozen store.OperatorFinishCleanup
	err = json.Unmarshal(f.step(t, "targets").Receipt, &frozen)
	slices.Sort(want[1:])
	if err != nil || !slices.Equal(frozen.Credentials, want) {
		t.Fatalf("froze %d credentials, want all %d in exact order: %v", len(frozen.Credentials), len(want), err)
	}
	var later string
	resumedAt := now + 301
	if err := runnerWrite(f.c.Credentials, func(db *store.Credentials) error {
		// Use the ID the store resolves as current, and the real resume transaction.
		_, later, _, err = authority.MintResumed(f.ctx, db, episode, authority.ProfileBinding{},
			[]broker.Capability{{Effect: "Workspace.Read", Scope: f.wt, ExpiresAt: resumedAt + 300, Budget: 1}},
			300, resumedAt, io.Discard, store.EpisodeResume{
				ResumedFrom: store.CurrentEpisodeCredential(&f.start, rows), TTLS: 300,
				PresetFileSHA256: f.start.Preset.SHA256, ResumedAt: time.Unix(resumedAt, 0).UTC().Format(time.RFC3339),
			})
		return err
	}); err != nil {
		t.Fatal(err)
	}
	f.src.clock = func() int64 { return resumedAt }
	for range 5 { // dispatch/observe detach, dispatch/observe revoke, complete
		f.advance(t)
	}
	action, err := f.db.OperatorAction(f.ctx, f.row.ID, resumedAt)
	if err != nil || action.State != "succeeded" || action.TerminalAt != resumedAt || action.Owner != "" {
		t.Fatalf("exhaustive cleanup did not complete: %+v %v", action, err)
	}
	// Check every frozen ID directly, independently of either list function.
	for _, id := range want {
		if _, found, err := f.db.ResolveSession(f.ctx, id); found || err != nil {
			t.Fatalf("finished with frozen credential still present: %s %v %v", id, found, err)
		}
	}
	for id, ep := range map[string]string{later: episode, foreign: foreignEpisode} {
		row, found, err := f.db.ResolveSession(f.ctx, id)
		if err != nil || !found || row.EpisodeID != ep {
			t.Fatalf("cleanup crossed its frozen set: %+v %v %v", row, found, err)
		}
	}
	if f.git("-C", f.wt, "rev-parse", "--verify", "HEAD") != f.sha ||
		string(readStartFixtureFile(t, filepath.Join(f.admin, "HEAD"))) != f.sha+"\n" {
		t.Fatal("cleanup did not retain the exact detached commit")
	}
}
