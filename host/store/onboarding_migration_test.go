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

	"github.com/sunholo-data/ailang-world/host/approval"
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
	ctx, session := testCtx(t), oneBoundRow()
	session.GrantsJSON = strings.Replace(session.GrantsJSON, "Workspace.Exec", "Workspace.Write", 1)
	const allowanceID = "sa-0123456789abcdef"
	payload := []byte(`{"schema":"world/standing-allowance/v1","preset_name":"sol"}`)
	requirePackageOK(t, old.GrantAllowance(ctx, StandingAllowanceRow{
		AllowanceID: allowanceID, PresetName: "sol", PresetSHA256: hex64("sol"), Payload: payload,
		Digest: hex64(string(payload)), Challenge: hex64("challenge"), MaxPerDay: 1, TTLS: 1900,
		ApprovedAt: 1000, ExpiresAt: 4000, ApprovedBy: "tty",
	}))
	start := EpisodeStart{Schema: "world/episode-start/v1", Episode: session.EpisodeID, TTLS: 1900}
	_, err = old.MintSessionFromAllowance(ctx, session, start, AllowanceDrawRow{
		DrawID: "ad-0123456789abcdef", AllowanceID: allowanceID, DayKey: "1970-01-01", EpisodeID: session.EpisodeID,
		CredentialID: session.CredentialID, Repo: t.TempDir(), DrawnAt: session.CreatedAt, TTLS: 1900,
	}, 1)
	requirePackageOK(t, err)
	const scope = "package:work/packages/sample"
	child := hex64("child")
	_, err = old.NarrowSession(ctx, NarrowSessionParams{
		ParentCredentialID: session.CredentialID, ChildCredentialID: child, ChildExpiresAt: 2000, Now: 1200,
		RequestedGrants: []approval.NarrowGrantSpec{{Effect: "Workspace.Write", Scope: scope, Budget: 1}},
		Reservation:     &PackageReservation{Scope: scope, ParentDev: 1, ParentIno: 2, RootDev: 1, RootIno: 3},
	})
	requirePackageOK(t, err)
	_, err = old.RevokeNarrowChild(ctx, RevokeNarrowChildParams{
		ParentCredentialID: session.CredentialID, ChildCredentialID: child, Now: 1300,
	})
	requirePackageOK(t, err)
	putOperator(t, old, operatorRequest(t, old, 1, session.EpisodeID, "start"), 1000)
	approver, passkey := testPasskey("migration", 1)
	requirePackageOK(t, old.EnrolPasskey(ctx, approver, passkey))
	run("M3", old.db, `
		INSERT INTO operator_runner_state VALUES (1, 7, 'runner', 1, 'test', 1000, 'start', 1, NULL);
		INSERT INTO mint_requests (request_id, request, digest, challenge, episode_id, created_at, expires_at)
			VALUES ('mr-0123456789abcdef', x'7b7d', printf('%064x',1), printf('%064x',2), 'w900', 1000, 1600);
		INSERT INTO surface_approvals VALUES ('mr-0123456789abcdef', 'webauthn', 'webauthn:migration', x'01', printf('%064x',1), 1100);
		INSERT INTO key_decisions VALUES ('sha256:'||printf('%064x',3), 'sha256:'||printf('%064x',4),
			'approve', 'webauthn', 'webauthn:migration', x'02', 1600, 1100, NULL);
		INSERT INTO verb_requests (request_id, request, digest, challenge, episode_id, created_at, expires_at)
			VALUES ('vr-0123456789abcdef', x'7b7d', printf('%064x',5), printf('%064x',6), 'w900', 1000, 1600);`)
	if err := old.Close(); err != nil {
		t.Fatalf("M2 close v13: %v", err)
	}
	oldSchemaQuery := schema + " WHERE tbl_name NOT IN ('onboarding_actions','onboarding_effects')" + order
	oldTables := credentialsTables(13)
	oldQueries := []string{oldSchemaQuery}
	for _, name := range oldTables {
		oldQueries = append(oldQueries, "SELECT * FROM "+name)
	}
	type observation struct {
		hash  [32]byte
		lines int
	}
	observe := func(db *sql.DB, query string) observation {
		lines := migration14Dump(t, "M3", db, query)
		slices.Sort(lines)
		return observation{sha256.Sum256([]byte(strings.Join(lines, "\n"))), len(lines)}
	}
	before := make([]observation, len(oldQueries))
	for i, query := range oldQueries {
		before[i] = observe(raw, query)
		if i > 0 {
			if before[i].lines == 0 {
				t.Fatalf("M3 empty dump for %s", oldTables[i-1])
			}
			if before[i].lines != 1 {
				t.Fatalf("M3 dump for %s has %d rows, want 1", oldTables[i-1], before[i].lines)
			}
		}
	}
	compare := func(db *sql.DB) {
		for i, query := range oldQueries {
			if got := observe(db, query); got != before[i] {
				t.Fatalf("M3 changed dump for %s: got %x/%d lines, want %x/%d", query, got.hash, got.lines, before[i].hash, before[i].lines)
			}
		}
	}
	upgradePath := filepath.Join(t.TempDir(), CredentialsFileName)
	_, err = raw.Exec("VACUUM INTO ?", upgradePath)
	requirePackageOK(t, err)
	// Run the migration SQL on the raw fixture so FK rejection cannot mask a lost parent row.
	// M2 below exercises the public upgrade with FK enforcement on the same populated data.
	if err := upgradeCredentials(path, raw, 13); err != nil {
		t.Fatalf("M3 upgrade: %v", err)
	}
	compare(raw)
	upgraded := rawDB(t, upgradePath)
	if changed, err := UpgradeCredentials(upgradePath); err != nil || !changed {
		t.Fatalf("M2 upgrade: changed=%v err=%v", changed, err)
	}
	stamp("M2", upgraded, 14)
	if !slices.Equal(freshSchema, migration14Dump(t, "M2", upgraded, schema+order)) {
		t.Fatal("M2 upgraded sqlite_schema differs from fresh")
	}
	if changed, err := UpgradeCredentials(upgradePath); err != nil || changed {
		t.Fatalf("M2 repeat upgrade: changed=%v err=%v", changed, err)
	}
	compare(upgraded)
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
