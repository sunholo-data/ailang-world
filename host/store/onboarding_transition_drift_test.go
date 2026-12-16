package store

import (
	"crypto/sha256"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"slices"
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
