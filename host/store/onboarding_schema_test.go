package store

import (
	"bytes"
	"path/filepath"
	"strings"
	"testing"
)

func TestOnboardingSchema(t *testing.T) {
	db := rawDB(t, filepath.Join(t.TempDir(), "onboarding.db"))
	db.SetMaxOpenConns(1)
	if _, err := db.Exec("PRAGMA foreign_keys=ON"); err != nil {
		t.Fatalf("D8 enable foreign keys: %v", err)
	}
	var foreignKeys int
	if err := db.QueryRow("PRAGMA foreign_keys").Scan(&foreignKeys); err != nil || foreignKeys != 1 {
		t.Fatalf("D8 foreign_keys = %d, want 1: %v", foreignKeys, err)
	}
	if _, err := db.Exec(onboardingSchemaSQL); err != nil {
		t.Fatalf("install fixture schema: %v", err)
	}

	exec := func(row, want, stmt string, args ...any) {
		t.Helper()
		result, err := db.Exec(stmt, args...)
		if want != "" {
			if err == nil || !strings.Contains(err.Error(), want) {
				t.Fatalf("%s: got %v, want %s", row, err, want)
			}
			return
		}
		if err != nil {
			t.Fatalf("%s: %v", row, err)
		}
		if n, err := result.RowsAffected(); err != nil || n != 1 {
			t.Fatalf("%s: changed %d, want 1: %v", row, n, err)
		}
	}
	const draft = `INSERT INTO onboarding_actions
		(id,operation_id,kind,store,dest_dev,dest_ino,basename,input,input_digest,created_at,expires_at,generation,state)
		VALUES (?,?,?,?,?,?,?,x'01',zeroblob(32),1000,?,1,'draft')`
	const profile, preset = "profile-propose", "preset-create"
	const highID = "18446744073709551615"
	const targetConflict = "UNIQUE constraint failed: onboarding_actions."
	exec("D1 profile / D2 exact expiry", "", draft, "a", "op1", profile, "s", "1", "1", "a.json", 1600)
	exec("D13c inode / D1 preset / D4 another destination", "", draft, "b", "op2", preset, "s", "1", highID, "a.json", 1600)
	exec("D1 activation", "CHECK constraint failed", draft, "c", "op3", "profile-activate", "s", "1", "3", "a.json", 1600)
	exec("D2 expiry", "CHECK constraint failed", draft, "c", "op3", profile, "s", "1", "3", "a.json", 1601)
	exec("D3 proof", "CHECK constraint failed", `UPDATE onboarding_actions
		SET assertion=x'01',approved_by='key',confirmed_at=1001 WHERE id='a'`)
	exec("D4 active", targetConflict, draft, "c", "op3", preset, "s", "1", "1", "a.json", 1600)
	exec("D4 terminal", "", `UPDATE onboarding_actions SET state='cancelled', terminal_at=1001 WHERE id='a'`)
	exec("D4 reuse", "", draft, "c", "op3", preset, "s", "1", "1", "a.json", 1600)
	exec("D9 operation", "UNIQUE constraint failed: onboarding_actions.operation_id", draft, "d", "op1", profile, "s", "1", "4", "a.json", 1600)
	exec("D10 retry bytes", "immutable onboarding draft", `UPDATE onboarding_actions SET input=x'02' WHERE id='b'`)
	exec("D13a store", "", draft, "store", "store", profile, "other", "1", "1", "a.json", 1600)
	exec("D13b device", "", draft, "device", "device", profile, "s", highID, "1", "a.json", 1600)
	exec("D13d basename", "", draft, "basename", "basename", profile, "s", "1", "1", "b.json", 1600)

	const freeze = `UPDATE onboarding_actions SET state='requested', envelope=?,
		digest=zeroblob(32), challenge=zeroblob(32), artifact=? WHERE id='b'`
	envelope := []byte{1}
	exec("D11 envelope", "CHECK constraint failed", freeze, make([]byte, 131073), []byte{1})
	exec("D5 oversize", "CHECK constraint failed", freeze, envelope, make([]byte, 65537))
	exec("D6 text", "CHECK constraint failed", freeze, envelope, "text")
	file := append(bytes.Repeat([]byte{'a'}, 65535), '\n')
	exec("D5 exact", "", freeze, envelope, file)
	exec("D7 rewrite", "frozen onboarding review", `UPDATE onboarding_actions SET artifact=x'02' WHERE id='b'`)
	var got []byte
	if err := db.QueryRow("SELECT artifact FROM onboarding_actions WHERE id='b'").Scan(&got); err != nil || !bytes.Equal(got, file) {
		t.Fatalf("D7 reread: %d bytes, %v", len(got), err)
	}
	exec("D12 confirm", "", `UPDATE onboarding_actions SET state='confirmed', assertion=x'01',approved_by='key',confirmed_at=1001 WHERE id='b'`)
	exec("D12 claim", "", `UPDATE onboarding_actions SET state='claimed',owner='worker',owner_generation=1 WHERE id='b'`)
	exec("D12 running", "", `UPDATE onboarding_actions SET state='running' WHERE id='b'`)
	const reserve = `INSERT INTO onboarding_effects(identity,action_id,phase,reserved_at,path,digest)
		VALUES (zeroblob(32),?,'reserved',1100,'a.json',zeroblob(32))`
	exec("D8 orphan", "FOREIGN KEY constraint failed", reserve, "orphan")
	exec("D8 reserve", "", reserve, "b")
	exec("D12 uncertain", "", `UPDATE onboarding_actions SET state='uncertain' WHERE id='b'`)
	exec("D12 held", targetConflict, draft, "d", "op4", preset, "s", "1", highID, "a.json", 1600)
	exec("D14 phase", "CHECK constraint failed", `UPDATE onboarding_effects SET phase='observed' WHERE action_id='b'`)
	exec("D14 observed", "", `UPDATE onboarding_effects SET phase='observed',observed_at=1200 WHERE action_id='b'`)
}
