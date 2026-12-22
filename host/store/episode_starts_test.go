package store

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"path/filepath"
	"reflect"
	"testing"
)

// Version 2 already has bound credentials. Only serve upgrades it, preserving
// every byte while adding independent attended start history.
func TestEpisodeStartsUpgradeV2AndAtomicMint(t *testing.T) {
	path := filepath.Join(t.TempDir(), CredentialsFileName)
	db := rawDB(t, path)
	if _, err := db.Exec(canonicalCredentialsDDL); err != nil {
		t.Fatal(err)
	}
	setPositiveFixtureVersion(t, db, 2)
	want := SessionRow{CredentialID: "live", EpisodeID: "old", GrantsJSON: "[]", ExpiresAt: 9999999999, CreatedAt: 1, Project: "p", ProfileDigest: "sha256:old"}
	if _, err := db.Exec("INSERT INTO session_credentials VALUES (?, ?, ?, ?, ?, ?, ?)", want.CredentialID, want.EpisodeID, want.GrantsJSON, want.ExpiresAt, want.CreatedAt, want.Project, want.ProfileDigest); err != nil {
		t.Fatal(err)
	}
	_ = db.Close()
	c, err := OpenCredentials(path)
	if err != nil {
		t.Fatal(err)
	}
	if c.Version() != 2 {
		t.Fatal("CLI upgraded older store")
	}
	start := &EpisodeStart{Schema: "world/episode-start/v1", Episode: "new"}
	row := SessionRow{CredentialID: "new", EpisodeID: "new", GrantsJSON: "[]", ExpiresAt: 20, CreatedAt: 10}
	var refused *UnboundCredentialsStoreError
	if err := c.MintSessionWithStart(boundedTestContext(t), row, start); !errors.As(err, &refused) {
		t.Fatalf("old store accepted start: %v", err)
	}
	_ = c.Close()
	if upgraded, err := UpgradeCredentials(path); err != nil || !upgraded {
		t.Fatalf("upgrade %v %v", upgraded, err)
	}
	if upgraded, err := UpgradeCredentials(path); err != nil || upgraded {
		t.Fatalf("repeat upgrade %v %v", upgraded, err)
	}
	c, err = OpenCredentials(path)
	if err != nil {
		t.Fatal(err)
	}
	defer c.Close()
	got, ok, err := c.ResolveSession(boundedTestContext(t), want.CredentialID)
	if err != nil || !ok || !reflect.DeepEqual(want, got) {
		t.Fatalf("%+v %v %v", got, ok, err)
	}
	if err := c.MintSessionWithStart(boundedTestContext(t), row, start); err != nil {
		t.Fatal(err)
	}
	// A duplicate episode must roll back the credential insert as well.
	duplicate := row
	duplicate.CredentialID = "must-not-land"
	if err := c.MintSessionWithStart(boundedTestContext(t), duplicate, start); err == nil {
		t.Fatal("overwrote start")
	}
	if _, ok, err := c.ResolveSession(boundedTestContext(t), duplicate.CredentialID); err != nil || ok {
		t.Fatalf("credential escaped rollback: %v %v", ok, err)
	}
	ro, err := OpenCredentialsReadOnly(path)
	if err != nil {
		t.Fatal(err)
	}
	defer ro.Close()
	record, err := ro.EpisodeStart(boundedTestContext(t), "new")
	if err != nil || !reflect.DeepEqual(record, start) {
		t.Fatalf("%+v %v", record, err)
	}
	if err := c.RevokeSession(boundedTestContext(t), row.CredentialID); err != nil {
		t.Fatal(err)
	}
	if record, err := ro.EpisodeStart(boundedTestContext(t), "new"); err != nil || record == nil {
		t.Fatalf("revoke lost start: %v", err)
	}
}

func TestAppendEpisodeLaunchPreservesMintJSON(t *testing.T) {
	path := filepath.Join(t.TempDir(), CredentialsFileName)
	c, err := OpenCredentials(path)
	if err != nil {
		t.Fatal(err)
	}
	defer c.Close()
	ctx := boundedTestContext(t)
	// Unknown fields, nulls, large numbers and exact nested values survive.
	original := `{"schema":"world/episode-start/v1","episode":"ep","future":{"n":9007199254740993,"null":null},"overrides":[],"task":null,"preset":{"bytes":"exact\\nbytes"},"launches":[{"exit":7,"future_launch":true}]}`
	if _, err := c.db.ExecContext(ctx, "INSERT INTO episode_starts VALUES (?, ?)", "ep", original); err != nil {
		t.Fatal(err)
	}
	entry := EpisodeLaunch{Mode: "headless", Exit: 0, FinishReason: "exit", TranscriptState: "kept"}
	if err := c.AppendEpisodeLaunch(ctx, "ep", entry); err != nil {
		t.Fatal(err)
	}
	var raw string
	if err := c.db.QueryRowContext(ctx, "SELECT start_json FROM episode_starts WHERE episode = ?", "ep").Scan(&raw); err != nil {
		t.Fatal(err)
	}
	var before, after map[string]json.RawMessage
	_ = json.Unmarshal([]byte(original), &before)
	_ = json.Unmarshal([]byte(raw), &after)
	var oldLaunches, launches []json.RawMessage
	_ = json.Unmarshal(before["launches"], &oldLaunches)
	_ = json.Unmarshal(after["launches"], &launches)
	if len(launches) != 2 || string(launches[0]) != string(oldLaunches[0]) {
		t.Fatal("changed earlier launch", raw)
	}
	delete(before, "launches")
	delete(after, "launches")
	if !reflect.DeepEqual(before, after) {
		t.Fatalf("mint JSON changed: %s", raw)
	}
	if err := c.AppendEpisodeLaunch(ctx, "absent", entry); !errors.Is(err, sql.ErrNoRows) {
		t.Fatalf("missing row: %v", err)
	}
	ro, err := OpenCredentialsReadOnly(path)
	if err != nil {
		t.Fatal(err)
	}
	defer ro.Close()
	if err := ro.AppendEpisodeLaunch(ctx, "ep", entry); err == nil {
		t.Fatal("read-only handle appended launch")
	}
}

func TestBeginKeepsUnknownFields(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	path := filepath.Join(t.TempDir(), CredentialsFileName)
	c, err := OpenCredentials(path)
	if err != nil {
		t.Fatal(err)
	}
	defer c.Close()
	ctx := boundedTestContext(t)
	for _, counts := range [][3]int{{0, 0, 1}, {0, 2, 3}, {1, 0, 2}, {1, 1, 2}, {2, 1, 3}, {1, 3, 4}} {
		ep := fmt.Sprint(counts)
		row := map[string]json.RawMessage{"future": json.RawMessage(`{"n":9007199254740993,"null":null}`)}
		var launches []json.RawMessage
		for i := 0; i < counts[1]; i++ {
			launches = append(launches, json.RawMessage(`{"exit":7,"foreign":true}`))
		}
		row["launches"], _ = json.Marshal(launches)
		if counts[0] != 0 {
			row["launches_started"], _ = json.Marshal(counts[0])
		}
		original, _ := json.Marshal(row)
		if _, err := c.db.ExecContext(ctx, "INSERT INTO episode_starts VALUES (?, ?)", ep, string(original)); err != nil {
			t.Fatal(err)
		}
		if err := c.BeginEpisodeLaunch(ctx, ep); err != nil {
			t.Fatal(err)
		}
		read := func() map[string]json.RawMessage {
			var raw string
			if err := c.db.QueryRowContext(ctx, "SELECT start_json FROM episode_starts WHERE episode = ?", ep).Scan(&raw); err != nil {
				t.Fatal(err)
			}
			var got map[string]json.RawMessage
			if err := json.Unmarshal([]byte(raw), &got); err != nil {
				t.Fatal(err)
			}
			return got
		}
		row["launches_started"], _ = json.Marshal(counts[2])
		if got := read(); !reflect.DeepEqual(got, row) {
			t.Fatalf("%v: count or foreign fields changed: %s", counts, got)
		}
		if err := c.AppendEpisodeLaunch(ctx, ep, EpisodeLaunch{}); err != nil {
			t.Fatal(err)
		}
		entry, _ := json.Marshal(EpisodeLaunch{})
		row["launches"], _ = json.Marshal(append(launches, entry))
		if got := read(); !reflect.DeepEqual(got, row) {
			t.Fatalf("append changed count or history: %s", got)
		}
	}
	if err := c.BeginEpisodeLaunch(ctx, "absent"); !errors.Is(err, sql.ErrNoRows) {
		t.Fatalf("missing row: %v", err)
	}
	if err := c.BeginEpisodeLaunch(context.Background(), "absent"); err == nil {
		t.Fatal("accepted missing deadline")
	}
	ro, err := OpenCredentialsReadOnly(path)
	if err != nil {
		t.Fatal(err)
	}
	defer ro.Close()
	if err := ro.BeginEpisodeLaunch(ctx, "absent"); err == nil || err.Error() != "store: begin launch requires the credentials writer lock" {
		t.Fatalf("read-only: %v", err)
	}
}
