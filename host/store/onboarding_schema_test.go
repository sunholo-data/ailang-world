package store

import (
	"bytes"
	"path/filepath"
	"slices"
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
	exec("D2 expiry", "expires_at = created_at + 600", draft, "c", "op3", profile, "s", "1", "3", "a.json", 1601)
	exec("D3 proof", "OR assertion IS NULL", `UPDATE onboarding_actions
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
	exec("D11 envelope", "length(envelope) BETWEEN", freeze, make([]byte, 131073), []byte{1})
	exec("D5 oversize", "length(artifact) BETWEEN", freeze, envelope, make([]byte, 65537))
	exec("D6 text", "typeof(artifact) = 'blob'", freeze, envelope, "text")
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
	exec("D14 phase", "(phase = 'observed') = (observed_at IS NOT NULL)", `UPDATE onboarding_effects SET phase='observed' WHERE action_id='b'`)
	exec("D14 observed", "", `UPDATE onboarding_effects SET phase='observed',observed_at=1200 WHERE action_id='b'`)

	// Clone the valid draft with a fresh identity and target for each probe.
	insert := func(row, want, overrides string) {
		columns := strings.Fields("id operation_id kind store dest_dev dest_ino basename input input_digest created_at expires_at generation state envelope digest challenge artifact assertion approved_by confirmed_at owner owner_generation terminal_at")
		values := append([]string(nil), columns...)
		for _, assignment := range strings.Fields("id='probe' operation_id='probe' store='probe' " + overrides) {
			column, value, _ := strings.Cut(assignment, "=")
			values[slices.Index(columns, column)] = value
		}
		exec(row, want, "INSERT INTO onboarding_actions ("+strings.Join(columns, ",")+") SELECT "+strings.Join(values, ",")+" FROM onboarding_actions WHERE id='c'")
	}
	for _, column := range []string{"dest_dev", "dest_ino"} {
		for _, value := range []string{"''", "'01'", "'1a'", "'1'||char(0)", "'18446744073709551616'", "'100000000000000000000'"} {
			insert(column+" "+value, "("+column, column+"="+value)
		}
	}
	insert("fractional creation", "typeof(created_at) = 'integer'", "created_at=1e-14 expires_at=600") // The sum rounds to 600.
	insert("zero creation", "typeof(created_at) = 'integer'", "created_at=0 expires_at=600")
	insert("overflowing expiry", "typeof(expires_at) = 'integer'", "created_at=9223372036854775807 expires_at=9223372036854775807+600")
	// Mention each column in isolation to exercise its UPDATE OF guard.
	for _, column := range strings.Fields("id operation_id kind store dest_dev dest_ino basename input_digest created_at expires_at") {
		exec("immutable "+column, "immutable onboarding draft", "UPDATE onboarding_actions SET "+column+"="+column+" WHERE id='b'")
	}
	for _, column := range strings.Fields("envelope digest challenge") {
		exec("frozen "+column, "frozen onboarding review", "UPDATE onboarding_actions SET "+column+"="+column+" WHERE id='b'")
	}
	const review = "envelope=x'01' digest=zeroblob(32) challenge=zeroblob(32) artifact=x'01'"
	const proof = "assertion=x'01' approved_by='key' confirmed_at=1001"
	const owner = "owner='worker' owner_generation=1"
	insert("draft review", "state <> 'draft' OR envelope IS NULL", review)
	insert("requested proof", "state NOT IN ('draft','requested') OR assertion IS NULL", "state='requested' "+review+" "+proof)
	insert("requested without review", "OR envelope IS NOT NULL", "state='requested'")
	insert("owner generation alone", "CHECK constraint failed: (owner IS NULL)", "owner_generation=1")
	insert("claimed without owner", "CHECK constraint failed: (owner IS NOT NULL)", "state='claimed' "+review+" "+proof)
	for _, group := range []struct{ fields, check string }{{review, "(envelope IS NULL)"}, {proof, "(assertion IS NULL)"}} {
		fields := strings.Fields(group.fields)
		for i := 1; i < len(fields); i++ {
			insert("missing "+fields[i], "CHECK constraint failed: "+group.check, "state='cancelled' terminal_at=1001 "+strings.Join(fields[:i], " "))
		}
	}
	for _, row := range []struct{ state, extra string }{
		{"confirmed", ""}, {"claimed", owner}, {"running", owner}, {"succeeded", "terminal_at=1001"}, {"uncertain", owner},
	} {
		fields := "state='" + row.state + "' " + row.extra + " "
		insert(row.state+" without review", "OR envelope IS NOT NULL", fields+proof)
		insert(row.state+" without proof", "OR assertion IS NOT NULL", fields+review)
	}
	for _, state := range []string{"failed", "expired", "cancelled"} {
		insert(state+" without terminal time", "CHECK constraint failed: (terminal_at IS NOT NULL)", "state='"+state+"'")
	}
	insert("succeeded without terminal time", "CHECK constraint failed: (terminal_at IS NOT NULL)", "state='succeeded' "+review+" "+proof)
	const effectProbe = "INSERT INTO onboarding_effects(identity,action_id,phase,reserved_at,path,digest) VALUES "
	for _, witness := range []struct{ row, marker, values string }{
		{"input-typeof", "typeof(input) = 'blob'", "input='text'"},
		{"input-max", "length(input) BETWEEN", "input=zeroblob(131073)"},
		{"input-min", "length(input) BETWEEN", "input=x''"},
		{"idigest", "length(input_digest) = 32", "input_digest=x'01'"},
		{"gen", "generation > 0", "generation=0"},
		{"state-add", "state IN ('draft','requested','confirmed','claimed','running',", "state='waiting'"},
		{"opid-notnull", "NOT NULL constraint failed: onboarding_actions.operation_id", "operation_id=NULL"},
		{"env-typeof", "typeof(envelope) = 'blob'", "envelope='text'"},
		{"env-max2", "length(envelope) BETWEEN", "envelope=x''"},
		{"digest-len", "length(digest) = 32", "digest=x'01'"},
		{"chal-len", "length(challenge) = 32", "challenge=x'01'"},
		{"art-min", "length(artifact) BETWEEN", "artifact=x''"},
		{"eff-id-len", "length(identity) = 32", "(x'01','b','reserved',1100,'a.json',zeroblob(32))"},
		{"eff-phase", "phase IN ('reserved','observed')", "(CAST(x'01'||zeroblob(31) AS BLOB),'b','x',1100,'a.json',zeroblob(32))"},
		{"eff-dig", "length(digest) = 32", "(CAST(x'01'||zeroblob(31) AS BLOB),'b','reserved',1100,'a.json',x'01')"},
		{"eff-pk", "UNIQUE constraint failed: onboarding_effects.identity", "(zeroblob(32),'b','reserved',1100,'a.json',zeroblob(32))"},
	} {
		if strings.HasPrefix(witness.row, "eff-") {
			exec(witness.row, witness.marker, effectProbe+witness.values)
		} else {
			insert(witness.row, witness.marker, "state='requested' "+review+" "+witness.values)
		}
	}
	insert("zero target", "", "dest_dev='0' dest_ino='0'")
}
