package main

import (
	"errors"
	"io"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/sunholo-data/ailang-world/host/store"
)

// Exercise only the exact-row revoke loop with a generous test budget. The
// terminal CLI's subprocess and real-time budget are outside this store seam.
func TestFinishRevokeSessionIDs(t *testing.T) {
	ctx := activationTestContext(t)
	creds := filepath.Join(t.TempDir(), "credentials.db")
	if _, err := store.UpgradeCredentials(creds); err != nil {
		t.Fatal(err)
	}
	db, err := store.OpenCredentials(creds)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	const episode = "cleanup-revoke-fault"
	id := finishSHA([]byte(episode))
	if err := db.MintSession(ctx, store.SessionRow{EpisodeID: episode, CredentialID: id, GrantsJSON: "[]", CreatedAt: 1, ExpiresAt: 2}); err != nil {
		t.Fatal(err)
	}
	snapshot := func(t *testing.T) [32]byte { return finishRecordFixtureFiles(t, creds) }
	t.Run("absent-id-never-written", func(t *testing.T) {
		ro, err := store.OpenCredentialsReadOnly(creds)
		if err != nil {
			t.Fatal(err)
		}
		defer ro.Close()
		before := snapshot(t)
		if err := revokeSessionIDs(ctx, ro, episode, []string{"absent"}, io.Discard, true); err != nil || snapshot(t) != before {
			t.Fatalf("replay attempted to revoke an absent ID: %v", err)
		}
	})
	t.Run("readback-error", func(t *testing.T) {
		// Keep the row in place while the real DELETE returns success. The
		// second ResolveSession then sees the injected missing budget, so this
		// pins the read error independently of a still-present boolean.
		const trigger = "CREATE TRIGGER fixture_no_delete BEFORE DELETE ON session_credentials BEGIN SELECT RAISE(IGNORE); END"
		credSQL(t, creds, trigger)
		defer credSQL(t, creds, "DROP TRIGGER fixture_no_delete")
		readback := &cleanupReadContext{Context: ctx, method: "ResolveSession", nth: 2, hit: func() {}}
		before := snapshot(t)
		err := revokeSessionIDs(revokeFaultContext{cleanupReadContext: readback}, db, episode, []string{id}, io.Discard, true)
		if !errors.Is(err, store.ErrOperatorConflict) || !strings.Contains(err.Error(), store.ErrNoDeadline.Error()) ||
			readback.nth != 0 || snapshot(t) != before {
			t.Fatalf("revocation read-back error was lost or changed evidence: %v", err)
		}
	})
}

type revokeFaultContext struct{ *cleanupReadContext }

func (c revokeFaultContext) Deadline() (time.Time, bool) {
	deadline, ok := c.cleanupReadContext.Deadline()
	return deadline, ok && c.nth != 0
}
