package store

import (
	"crypto/sha256"
	"flag"
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"maps"
	"os"
	"path/filepath"
	"reflect"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/sunholo-data/ailang-world/host/sketchtest"
)

func TestOnboardingTransitionLaw(t *testing.T) {
	const law = "onboardingTransitionAllowed"
	path := filepath.Join("..", "..", "design_docs", "sketches", "onboarding.ail")
	rows := sketchtest.Pick(t, sketchtest.Load(t, path, "sketches/onboarding"), law)[law]
	type pair struct{ from, to string }
	seen := map[pair]int{}
	sketchStates := map[string]bool{}
	for _, row := range rows {
		if len(row.Args) != 2 {
			t.Fatalf("sketch line %d: want two state arguments", row.Line)
		}
		p := pair{sketchtest.Str(t, row.Args, 0), sketchtest.Str(t, row.Args, 1)}
		if line, duplicate := seen[p]; duplicate {
			t.Fatalf("duplicate pair %s -> %s at sketch lines %d and %d", p.from, p.to, line, row.Line)
		}
		seen[p], sketchStates[p.from], sketchStates[p.to] = row.Line, true, true
	}
	checkDomain := func(column string) map[string]bool {
		pattern := column + `\s+TEXT NOT NULL CHECK \(` + column + ` IN \(([^)]*)\)\)`
		match := regexp.MustCompile(pattern).FindStringSubmatch(onboardingSchemaSQL)
		if match == nil {
			t.Fatalf("embedded onboarding DDL has no %s CHECK domain", column)
		}
		return sqlList(match[1])
	}
	states, kinds := checkDomain("state"), checkDomain("kind")
	if len(states) != 10 || !sameSet(states, sketchStates) {
		t.Fatalf("state domain mismatch: SQL %v, sketch %v", keys(states), keys(sketchStates))
	}
	if !sameSet(kinds, map[string]bool{"profile-propose": true, "preset-create": true}) {
		t.Fatalf("kind domain mismatch: SQL %v, want [preset-create profile-propose]", keys(kinds))
	}
	for from := range states {
		for to := range states {
			if _, ok := seen[pair{from, to}]; !ok {
				t.Fatalf("missing pair %s -> %s", from, to)
			}
		}
	}
	src, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	signature := "export func " + law + "("
	_, after, found := strings.Cut(string(src), "\n"+signature)
	contract, _, hasTests := strings.Cut(after, "\ntests [")
	const golden = "1bf5bf5399eda0c3515f69556b09a237bd4041a1814dd47d0b877eb821815e21"
	if sum := fmt.Sprintf("%x", sha256.Sum256([]byte(signature+contract))); !found || !hasTests || sum != golden {
		t.Fatalf("%s signature/contract SHA-256 = %s, want %s", law, sum, golden)
	}

	executions := 0
	for _, kind := range keys(kinds) {
		for _, row := range rows {
			from, to := sketchtest.Str(t, row.Args, 0), sketchtest.Str(t, row.Args, 1)
			want, ok := row.Want.(bool)
			if !ok {
				t.Fatalf("sketch line %d: expected transition result must be bool", row.Line)
			}
			t.Run(kind+"/"+from+"->"+to, func(t *testing.T) {
				must := func(err error) {
					t.Helper()
					if err != nil {
						t.Fatal(err)
					}
				}
				db := rawDB(t, filepath.Join(t.TempDir(), "onboarding.db"))
				db.SetMaxOpenConns(1)
				_, err := db.Exec("PRAGMA foreign_keys=ON; " + onboardingSchemaSQL)
				must(err)
				tx, err := db.Begin()
				must(err)
				t.Cleanup(func() { must(tx.Rollback()) })
				review, source := onboardingTransitionFixture(from, false)
				_, err = tx.Exec(`INSERT INTO onboarding_actions
					(id,operation_id,kind,store,dest_dev,dest_ino,basename,input,input_digest,created_at,expires_at,generation,
					 state,assertion,approved_by,confirmed_at,owner,owner_generation,terminal_at,envelope,digest,challenge,artifact)
					VALUES ('action','operation',?,'store','1','2','a.json',x'01',zeroblob(32),1000,1600,1,?,?,?,?,?,?,?,?,?,?,?)`,
					append(append([]any{kind}, source...), review...)...)
				must(err)
				targetReview, target := onboardingTransitionFixture(to, source[1] != nil)
				update := `UPDATE onboarding_actions SET state=?,assertion=?,approved_by=?,confirmed_at=?,owner=?,owner_generation=?,terminal_at=?`
				if review[3] == nil {
					update += ",envelope=?,digest=?,challenge=?,artifact=?"
					target = append(target, targetReview...)
				}
				result, err := tx.Exec(update+" WHERE id='action'", target...)
				executions++
				if !want {
					const abort = "constraint failed: onboarding: illegal state transition (1811)"
					if err == nil || err.Error() != abort {
						t.Fatalf("%s %s -> %s: wanted transition abort, got %v", kind, from, to, err)
					}
					return
				}
				if err := operatorChangedOne(result, err); err != nil {
					t.Fatalf("%s %s -> %s: wanted success, got %v", kind, from, to, err)
				}
				var got string
				if err := tx.QueryRow("SELECT state FROM onboarding_actions WHERE id='action'").Scan(&got); err != nil || got != to {
					t.Fatalf("stored state = %q, want %q: %v", got, to, err)
				}
			})
		}
	}
	t.Run("sites", func(t *testing.T) {
		allowed := map[[2]string]bool{}
		for _, row := range rows {
			allowed[[2]string{sketchtest.Str(t, row.Args, 0), sketchtest.Str(t, row.Args, 1)}] = row.Want.(bool)
		}
		checkOnboardingWriters(t, allowed)
	})
	t.Run("abort", func(t *testing.T) {
		checkOnboardingStatementAbort(t)
	})
	// Only the exact anchored witness filters exclude every sketch pair.
	switch flag.Lookup("test.run").Value.String() {
	case "^TestOnboardingTransitionLaw$/^sites$", "^TestOnboardingTransitionLaw$/^abort$", "^TestOnboardingTransitionLaw$/^(sites|abort)$":
		return
	}
	if executions != 200 {
		t.Fatalf("executed %d transition pairs, want 200", executions)
	}
	t.Logf("%d transition pairs executed against the embedded trigger", executions)
}

// Supply valid review, proof, owner and terminal facts independently of the transition law.
func onboardingTransitionFixture(state string, keepProof bool) (review, fields []any) {
	review = make([]any, 4)
	proved := slices.Contains([]string{"confirmed", "claimed", "running", "uncertain", "succeeded"}, state)
	if state == "requested" || proved {
		review = []any{[]byte{1}, make([]byte, 32), make([]byte, 32), []byte{1}}
	}
	fields = []any{state, nil, nil, nil, nil, nil, nil}
	if proved || (keepProof && state != "draft" && state != "requested") {
		fields[1], fields[2], fields[3] = []byte{1}, "key", 1001
	}
	if slices.Contains([]string{"claimed", "running", "uncertain"}, state) {
		fields[4], fields[5] = "worker", 1
	}
	if slices.Contains([]string{"succeeded", "failed", "expired", "cancelled"}, state) {
		fields[6] = 1600
	}
	return review, fields
}

func checkOnboardingWriters(t *testing.T, allowed map[[2]string]bool) {
	normalize := func(sql string) string { return strings.Join(strings.Fields(sql), " ") }
	type writer struct {
		file, sql, destination string
		line                   int
		sources                []string
	}
	expected := []writer{
		{"onboarding_actions.go", normalize(`INSERT INTO onboarding_actions
			(id, operation_id, kind, store, dest_dev, dest_ino, basename, input, input_digest, created_at, expires_at, state, generation)
			VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, 'draft', 1) RETURNING
			id, operation_id, kind, store, dest_dev, dest_ino, basename, input, input_digest,
			created_at, expires_at, generation, state, envelope, digest, challenge, artifact, assertion,
			approved_by, confirmed_at, owner, owner_generation, terminal_at`), "draft", 170, nil},
		{"onboarding_actions.go", normalize(`UPDATE onboarding_actions SET state = 'expired', terminal_at = expires_at
			WHERE id = ? AND state IN ('draft','requested','confirmed') AND expires_at <= ?`), "expired", 88, []string{"confirmed", "draft", "requested"}},
		{"onboarding_freeze.go", normalize(`UPDATE onboarding_actions
			SET state = 'requested', envelope = ?, digest = ?, challenge = ?, artifact = ?, generation = generation + 1
			WHERE id = ? AND state = 'draft' AND generation = ? AND input_digest = ? AND expires_at > ? AND created_at <= ?`), "requested", 111, []string{"draft"}},
		{"onboarding_confirm.go", normalize(`UPDATE onboarding_actions SET state = 'confirmed', assertion = ?, approved_by = ?, confirmed_at = ?
			WHERE id = ? AND state = 'requested' AND generation = ? AND digest = ? AND created_at <= ? AND expires_at > ?`), "confirmed", 9, []string{"requested"}},
		{"onboarding_claim.go", normalize(`UPDATE onboarding_actions SET state = 'claimed', owner = ?, owner_generation = ?, generation = generation + 1
			WHERE id = ? AND state = 'confirmed' AND generation = ? AND digest = ? AND confirmed_at <= ? AND expires_at > ?`), "claimed", 12, []string{"confirmed"}},
		{"onboarding_cancel.go", normalize(`UPDATE onboarding_actions SET state = 'cancelled', terminal_at = ?, generation = generation + 1
			WHERE id = ? AND state IN ('draft','requested','confirmed') AND generation = ? AND created_at <= ? AND expires_at > ?`), "cancelled", 9, []string{"confirmed", "draft", "requested"}},
		{"onboarding_reserve.go", normalize(`UPDATE onboarding_actions SET state = 'running', generation = generation + 1
			WHERE id = ? AND state = 'claimed' AND generation = ? AND digest = ? AND owner = ? AND owner_generation = ?
			AND confirmed_at <= ? AND expires_at > ?`), "running", 69, []string{"claimed"}},
		{"onboarding_stage.go", normalize(`UPDATE onboarding_actions SET state = 'uncertain', generation = generation + 1
			WHERE id = ? AND state = 'running' AND generation = ? AND digest = ? AND owner = ? AND owner_generation = ?`), "uncertain", 93, []string{"running"}},
		{"onboarding_observe.go", normalize(`UPDATE onboarding_actions SET state = 'succeeded', owner = NULL, owner_generation = NULL,
			terminal_at = ?, generation = generation + 1
			WHERE id = ? AND state IN ('running','uncertain') AND generation = ? AND digest = ? AND owner = ? AND owner_generation = ?`), "succeeded", 45, []string{"running", "uncertain"}},
		{"onboarding_failed.go", normalize(`UPDATE onboarding_actions SET state = 'failed', owner = NULL, owner_generation = NULL,
			terminal_at = ?, generation = generation + 1
			WHERE id = ? AND kind = ? AND state IN ('draft','claimed') AND generation = ? AND created_at <= ? AND expires_at > ?`), "failed", 40, []string{"claimed", "draft"}},
		{"onboarding_expire.go", normalize(`UPDATE onboarding_actions SET state = 'expired', owner = NULL, owner_generation = NULL,
			terminal_at = expires_at, generation = generation + 1
			WHERE id = ? AND state = 'claimed' AND generation = ? AND expires_at <= ?`), "expired", 27, []string{"claimed"}},
		{"onboarding_claimed_cancel.go", normalize(`UPDATE onboarding_actions SET state = 'cancelled', owner = NULL, owner_generation = NULL,
			terminal_at = ?, generation = generation + 1
			WHERE id = ? AND state = 'claimed' AND generation = ? AND created_at <= ? AND expires_at > ?`), "cancelled", 29, []string{"claimed"}},
	}
	effects := map[string]string{
		"onboarding_reserve.go": normalize(`INSERT INTO onboarding_effects
			(identity, action_id, phase, reserved_at, path, digest) VALUES (?, ?, 'reserved', ?, ?, ?)`),
		"onboarding_stage.go": normalize(`UPDATE onboarding_effects SET staging_ino = ?
			WHERE action_id = ? AND identity = ? AND phase = 'reserved' AND staging_ino IS NULL`),
		"onboarding_observe.go": normalize(`UPDATE onboarding_effects SET phase = 'observed', installed_ino = ?, observed_at = ?
			WHERE identity = ? AND action_id = ? AND phase = 'reserved'`),
	}
	effectCounts := map[string]int{}
	db := rawDB(t, filepath.Join(t.TempDir(), "keys.db"))
	if _, err := db.Exec(onboardingSchemaSQL); err != nil {
		t.Fatal(err)
	}
	var pk string
	if err := db.QueryRow(`SELECT group_concat(name) FROM pragma_table_info('onboarding_actions') WHERE pk > 0`).Scan(&pk); err != nil || pk != "id" {
		t.Fatalf("embedded onboarding_actions primary key = %q, want id alone: %v", pk, err)
	}
	dml := regexp.MustCompile(`\b(?:insert(?: or \w+)? into|upsert(?: into)?|update(?: or \w+)?|replace(?: into)?|delete from) (?:\w+\.)?["` + "`" + `\[]?onboarding_actions\b`)
	effectDML := regexp.MustCompile(strings.ReplaceAll(dml.String(), "onboarding_actions", "onboarding_effects"))
	insert := regexp.MustCompile(`^INSERT INTO onboarding_actions \(([^)]+)\) VALUES \(([^)]+)\) RETURNING `)
	setState := regexp.MustCompile(`^UPDATE onboarding_actions SET state = '([^']+)'`)
	// Restrict WHERE to AND-connected comparisons and a state IN list, excluding OR.
	conjunct := regexp.MustCompile(`^(?:\w+ (?:=|<=|>=|<|>) (?:\?|'[a-z]+')|state IN \('[a-z]+'(?:,'[a-z]+')*\))$`)
	counts := make([]int, len(expected))
	check := func(pos token.Position, sql string) {
		sql = normalize(sql)
		if effectDML.MatchString(strings.ToLower(sql)) {
			if sql != effects[pos.Filename] {
				t.Errorf("%s: unexpected onboarding effect writer: %s", pos, sql)
			}
			effectCounts[pos.Filename]++
			return
		}
		if !dml.MatchString(strings.ToLower(sql)) {
			return
		}
		var destination string
		var sources []string
		switch {
		case insert.MatchString(sql):
			m := insert.FindStringSubmatch(sql)
			columns, values := strings.Split(m[1], ", "), strings.Split(m[2], ", ")
			if i := slices.Index(columns, "state"); i >= 0 && len(columns) == len(values) {
				destination = strings.Trim(values[i], "'")
			}
		case setState.MatchString(sql):
			destination = setState.FindStringSubmatch(sql)[1]
			_, where, _ := strings.Cut(sql, " WHERE ")
			terms := strings.Split(where, " AND ")
			keyed := slices.Contains(terms, "id = ?")
			for _, term := range terms {
				keyed = keyed && conjunct.MatchString(term)
				if strings.HasPrefix(term, "state = '") {
					sources = []string{strings.TrimSuffix(strings.TrimPrefix(term, "state = '"), "'")}
				}
				if list, ok := strings.CutPrefix(term, "state IN ("); ok {
					sources = keys(sqlList(strings.TrimSuffix(list, ")")))
				}
			}
			if !keyed {
				t.Errorf("%s: UPDATE lacks a top-level single-key WHERE id = ? conjunct: %s", pos, sql)
			}
		default:
			t.Errorf("%s: unfamiliar onboarding DML: %s", pos, sql)
			return
		}
		for _, from := range sources {
			if !allowed[[2]string{from, destination}] {
				t.Errorf("%s: edge %s -> %s is not true in the sketch", pos, from, destination)
			}
		}
		for i, want := range expected {
			if pos.Filename == want.file && strings.HasPrefix(sql, "INSERT") == strings.HasPrefix(want.sql, "INSERT") {
				if destination != want.destination || !slices.Equal(sources, want.sources) {
					t.Errorf("%s: edges %v -> %s, want %v -> %s", pos, sources, destination, want.sources, want.destination)
				}
				if sql == want.sql {
					counts[i]++
					if counts[i] > 1 {
						t.Errorf("%s: extra onboarding writer: %s", pos, sql)
					}
					return
				}
			}
		}
		t.Errorf("%s: unexpected onboarding writer (edges %v -> %s): %s", pos, sources, destination, sql)
	}
	fset := token.NewFileSet()
	files, err := filepath.Glob("*.go")
	if err != nil {
		t.Fatal(err)
	}
	var production []*ast.File
	packageNames := map[string]*ast.Object{}
	for _, file := range files {
		if strings.HasSuffix(file, "_test.go") {
			continue
		}
		parsed, err := parser.ParseFile(fset, file, nil, 0)
		if err != nil {
			t.Fatal(err)
		}
		production = append(production, parsed)
		maps.Copy(packageNames, parsed.Scope.Objects)
	}
	// Join literal fragments and simple constant references; mark unknown identifiers.
	var literal func(ast.Expr, int) (string, bool)
	literal = func(expr ast.Expr, depth int) (string, bool) {
		if depth > 64 {
			return "", false
		}
		switch e := expr.(type) {
		case *ast.BasicLit:
			value, err := strconv.Unquote(e.Value)
			return value, e.Kind == token.STRING && err == nil
		case *ast.BinaryExpr:
			if e.Op == token.ADD {
				left, lok := literal(e.X, depth+1)
				right, rok := literal(e.Y, depth+1)
				return left + right, lok && rok
			}
		case *ast.ParenExpr:
			return literal(e.X, depth+1)
		case *ast.Ident:
			obj := e.Obj
			if obj == nil {
				obj = packageNames[e.Name]
			}
			if obj != nil && obj.Kind == ast.Con {
				if spec, ok := obj.Decl.(*ast.ValueSpec); ok && len(spec.Names) == len(spec.Values) {
					if i := slices.IndexFunc(spec.Names, func(name *ast.Ident) bool { return name.Name == e.Name }); i >= 0 {
						return literal(spec.Values[i], depth+1)
					}
				}
			}
			return "<dynamic>", true
		}
		return "", false
	}
	for _, file := range production {
		ast.Inspect(file, func(node ast.Node) bool {
			switch node.(type) {
			case *ast.BasicLit, *ast.BinaryExpr:
				if sql, ok := literal(node.(ast.Expr), 0); ok {
					check(fset.Position(node.Pos()), sql)
					return false
				}
			}
			return true
		})
	}
	for file := range effects {
		if effectCounts[file] != 1 {
			t.Errorf("%s: expected exactly one effect writer, found %d", file, effectCounts[file])
		}
	}
	for i, want := range expected {
		if counts[i] != 1 {
			t.Errorf("%s:%d: expected exactly one writer, found %d: %s", want.file, want.line, counts[i], want.sql)
		}
	}
}

// A failed statement must erase even a legal prefix while leaving the transaction open.
func checkOnboardingStatementAbort(t *testing.T) {
	for _, legal := range []string{"a", "b"} {
		must := func(err error) {
			t.Helper()
			if err != nil {
				t.Fatalf("legal=%s: %v", legal, err)
			}
		}
		db := rawDB(t, filepath.Join(t.TempDir(), "onboarding.db"))
		_, err := db.Exec("PRAGMA foreign_keys=ON; " + onboardingSchemaSQL)
		must(err)
		tx, err := db.Begin()
		must(err)
		defer tx.Rollback()
		for _, id := range []string{"a", "b"} {
			_, err := tx.Exec(`INSERT INTO onboarding_actions
				(id,operation_id,kind,store,dest_dev,dest_ino,basename,input,input_digest,created_at,expires_at,generation,state)
				VALUES (?,?,'profile-propose','store','1','2',?,x'01',zeroblob(32),1000,1600,1,'draft')`, id, id, id+".json")
			must(err)
		}
		snapshot := func(id string) []any {
			cursor, err := tx.Query("SELECT state, terminal_at, * FROM onboarding_actions WHERE id = ?", id)
			must(err)
			defer cursor.Close()
			columns, err := cursor.Columns()
			must(err)
			values, pointers := make([]any, len(columns)), make([]any, len(columns))
			for i := range values {
				pointers[i] = &values[i]
			}
			if !cursor.Next() {
				t.Fatalf("legal=%s: missing row %s: %v", legal, id, cursor.Err())
			}
			must(cursor.Scan(pointers...))
			if cursor.Next() {
				t.Fatalf("legal=%s: duplicate row %s", legal, id)
			}
			must(cursor.Err())
			return values
		}
		before := map[string][]any{"a": snapshot("a"), "b": snapshot("b")}
		for id, row := range before {
			if row[0] != "draft" || row[1] != nil {
				t.Fatalf("legal=%s: initial row %s state=%v terminal_at=%v", legal, id, row[0], row[1])
			}
		}
		_, err = tx.Exec(`UPDATE onboarding_actions SET
			state = CASE id WHEN ? THEN 'expired' ELSE 'draft' END,
			terminal_at = CASE id WHEN ? THEN expires_at ELSE NULL END WHERE id IN ('a','b')`, legal, legal)
		const abort = "constraint failed: onboarding: illegal state transition (1811)"
		if err == nil || err.Error() != abort {
			t.Errorf("legal=%s: wanted transition abort for draft self-loop, got %v", legal, err)
		}
		for _, id := range []string{"a", "b"} {
			after := snapshot(id)
			if !reflect.DeepEqual(before[id], after) {
				t.Errorf("legal=%s: row %s changed inside tx: state=%v terminal_at=%v, want draft/NULL and full unchanged row", legal, id, after[0], after[1])
			} else {
				t.Logf("legal=%s: row %s unchanged inside tx (draft/NULL)", legal, id)
			}
		}
		must(tx.Rollback())
	}
}
