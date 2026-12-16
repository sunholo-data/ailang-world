package store

import (
	"bytes"
	"crypto/sha256"
	"database/sql"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

func TestOnboardingMigration14(t *testing.T) {
	prior := credentialsSchemaSQL + operatorSchemaSQL + allowanceSchemaSQL + packageReservationsSQL + narrowChildrenSQL
	const schema = "SELECT type, name, tbl_name, sql FROM sqlite_schema"
	const order = " ORDER BY type, name"
	run := func(row string, db *sql.DB, stmt string) {
		t.Helper()
		if _, err := db.Exec(stmt); err != nil {
			t.Fatalf("%s exec: %v", row, err)
		}
	}
	stamp := func(row string, db *sql.DB, want int) {
		t.Helper()
		var got int
		if err := db.QueryRow("PRAGMA user_version").Scan(&got); err != nil || got != want {
			t.Fatalf("%s user_version = %d, want %d: %v", row, got, want, err)
		}
	}
	missingPath := filepath.Join(t.TempDir(), CredentialsFileName)
	run("M6", rawDB(t, missingPath), prior+onboardingSchemaSQL+"PRAGMA user_version = 14; DROP TABLE onboarding_effects")
	changed, err := UpgradeCredentials(missingPath)
	if e, ok := errors.AsType[*CredentialsSchemaError](err); changed || !ok || !strings.Contains(e.Detail, "is not a credentials store") {
		t.Fatalf("M6 incomplete v14 upgrade: changed=%v err=%v", changed, err)
	}
	wantTables := strings.Fields("allowance_draws approvers episode_starts key_decisions mint_requests narrow_children onboarding_actions onboarding_effects operator_action_steps operator_actions operator_runner_state package_reservations session_credentials standing_allowances surface_approvals verb_requests webauthn_credentials")
	var freshSchema []string
	t.Run("M1", func(t *testing.T) {
		path := filepath.Join(t.TempDir(), CredentialsFileName)
		fresh, err := OpenCredentials(path)
		if err != nil {
			t.Fatalf("M1 fresh open: %v", err)
		}
		t.Cleanup(func() { _ = fresh.Close() })
		freshSchema = migration14Dump(t, "M1", fresh.db, schema+order)
		if err := fresh.Close(); err != nil {
			t.Fatalf("M1 close fresh: %v", err)
		}
		expected := rawDB(t, filepath.Join(t.TempDir(), CredentialsFileName))
		run("M1", expected, prior+onboardingSchemaSQL)
		if !slices.Equal(freshSchema, migration14Dump(t, "M1", expected, schema+order)) {
			t.Fatal("M1 fresh sqlite_schema differs from the embedded DDL")
		}
		ro, err := OpenCredentialsReadOnly(path)
		if err != nil {
			t.Fatalf("M1 read-only reopen: %v", err)
		}
		defer ro.Close()
		if names, err := applicationTables(ro.db.Query); err != nil || !slices.Equal(names, wantTables) || ro.Version() != 14 {
			t.Fatalf("M1 read-only version/tables: %d %v %v", ro.Version(), names, err)
		}
	})
	path := filepath.Join(t.TempDir(), CredentialsFileName)
	raw := rawDB(t, path)
	run("M2", raw, prior+"PRAGMA user_version = 13")
	old, err := OpenCredentials(path)
	if err != nil {
		t.Fatalf("M2 open v13: %v", err)
	}
	stamp("M2", old.db, 13)
	t.Cleanup(func() { _ = old.Close() })
	if err := old.MintSession(testCtx(t), oneBoundRow()); err != nil {
		t.Fatalf("M3 normal v13 mint: %v", err)
	}
	if err := old.Close(); err != nil {
		t.Fatalf("M2 close v13: %v", err)
	}
	oldQueries := []string{schema + " WHERE tbl_name NOT IN ('onboarding_actions','onboarding_effects')" + order}
	for _, name := range credentialsTables(13) {
		oldQueries = append(oldQueries, "SELECT * FROM "+name+"")
	}
	type observation struct {
		hash  [32]byte
		lines int
	}
	observe := func(row, query string) observation {
		lines := migration14Dump(t, row, raw, query)
		slices.Sort(lines)
		return observation{sha256.Sum256([]byte(strings.Join(lines, "\n"))), len(lines)}
	}
	before := make([]observation, len(oldQueries))
	for i, query := range oldQueries {
		before[i] = observe("M3", query)
	}
	if changed, err := UpgradeCredentials(path); err != nil || !changed {
		t.Fatalf("M2 upgrade: changed=%v err=%v", changed, err)
	}
	stamp("M2", raw, 14)
	if !slices.Equal(freshSchema, migration14Dump(t, "M2", raw, schema+order)) {
		t.Fatal("M2 upgraded sqlite_schema differs from fresh")
	}
	if changed, err := UpgradeCredentials(path); err != nil || changed {
		t.Fatalf("M2 repeat upgrade: changed=%v err=%v", changed, err)
	}
	for i, query := range oldQueries {
		if got := observe("M3", query); got != before[i] {
			t.Fatalf("M3 changed dump for %s: got %x/%d lines, want %x/%d", query, got.hash, got.lines, before[i].hash, before[i].lines)
		}
	}
	collisionPath := filepath.Join(t.TempDir(), CredentialsFileName)
	collision := rawDB(t, collisionPath)
	run("M4", collision, prior+"PRAGMA user_version = 13; CREATE INDEX onboarding_pending ON session_credentials(episode_id)")
	oldSchema := migration14Dump(t, "M4", collision, schema+order)
	if changed, err := UpgradeCredentials(collisionPath); changed || err == nil || !strings.Contains(err.Error(), "index onboarding_pending already exists") {
		t.Fatalf("M4 colliding upgrade: changed=%v err=%v", changed, err)
	}
	stamp("M4", collision, 13)
	if !slices.Equal(oldSchema, migration14Dump(t, "M4", collision, schema+order)) {
		t.Fatal("M4 failed upgrade changed sqlite_schema")
	}
	file := func() observation {
		data, err := os.ReadFile(path)
		if err != nil {
			t.Fatalf("M5 read fixture: %v", err)
		}
		return observation{sha256.Sum256(data), bytes.Count(data, []byte{'\n'})}
	}
	run("M5", raw, "PRAGMA user_version = 15")
	original := file()
	_, err = OpenCredentialsReadOnly(path)
	if e, ok := errors.AsType[*CredentialsSchemaError](err); !ok || e.Detail != "user_version 15 is newer than this binary's 14; use a compatible binary" || file() != original {
		t.Fatalf("M5 future schema refusal or file observation differs: %v", err)
	}
}

func migration14Dump(t *testing.T, row string, db *sql.DB, query string) []string {
	t.Helper()
	rows, err := db.Query(query)
	if err != nil {
		t.Fatalf("%s query %s: %v", row, query, err)
	}
	defer rows.Close()
	columns, err := rows.Columns()
	if err != nil {
		t.Fatalf("%s columns: %v", row, err)
	}
	values, args := make([]any, len(columns)), make([]any, len(columns))
	for i := range args {
		args[i] = &values[i]
	}
	var lines []string
	for rows.Next() {
		if err := rows.Scan(args...); err != nil {
			t.Fatalf("%s scan %s: %v", row, query, err)
		}
		lines = append(lines, fmt.Sprintf("%#v", values))
	}
	if err := rows.Err(); err != nil {
		t.Fatalf("%s dump %s: %v", row, query, err)
	}
	return lines
}
