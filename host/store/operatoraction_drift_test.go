package store

import (
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"testing"

	"github.com/sunholo-data/ailang-world/host/sketchtest"
)

// TestOperatorActionLifecycleLaw binds host/store's operator-action SQL to the lifecycle law
// in design_docs/sketches/operatoraction.ail (row 275 S3, coding-standards S3, D-WORLD-127).
// The states and transitions used to exist only as SQL literals across operator_*.go. This
// test reads the sketch's rows and the store's Go source, and requires:
//   - every (kind, from, to) an `UPDATE operator_actions SET state ...` site can perform is a
//     TRUE row of the law's `allowed`, and every TRUE row has a code site;
//   - the TRUE rows per kind number exactly `countAllowed`, so the rows enumerate the law;
//   - the law's state, kind, owner, approval and terminal sets equal operator_schema.sql's CHECKs;
//   - each of the law's named `refusal` rows is a transition no site performs;
//   - inserts start in the law's initial state, the expiry sweep guards on `isExpirable`, and
//     OperatorAction's lazy expiry is the law's `expiresLazily` (replayed).
func TestOperatorActionLifecycleLaw(t *testing.T) {
	all := sketchtest.Load(t, filepath.Join("..", "..", "design_docs", "sketches", "operatoraction.ail"), "sketches/operatoraction")
	sketchtest.Replay(t, sketchtest.Pick(t, all, "expiresLazily"), map[string]sketchtest.Mirror{
		"expiresLazily": func(tb testing.TB, a []any) any {
			return operatorExpiresLazily(sketchtest.Str(tb, a, 0), sketchtest.Int(tb, a, 1), sketchtest.Int(tb, a, 2))
		},
	}, 6)

	// The law's sets, read from its own rows.
	set := func(law string) map[string]bool {
		out := map[string]bool{}
		for _, r := range sketchtest.Pick(t, all, law)[law] {
			if r.Want == true {
				out[sketchtest.Str(t, r.Args, 0)] = true
			}
		}
		return out
	}

	// The schema's CHECKs are the store's other statement of the same sets.
	schema, err := os.ReadFile("operator_schema.sql")
	if err != nil {
		t.Fatal(err)
	}
	for _, c := range []struct{ law, re string }{
		{"isKind", `kind\s+TEXT NOT NULL CHECK \(kind IN \(([^)]*)\)\)`},
		{"isState", `state\s+TEXT NOT NULL CHECK \(state IN \(([^)]*)\)\)`},
		{"isOwned", `CHECK \(\(owner IS NOT NULL\) = \(state IN \(([^)]*)\)\)\)`},
		{"isTerminal", `CHECK \(\(terminal_at IS NOT NULL\) = \(state IN \(([^)]*)\)\)\)`},
		{"isApproved", `CHECK \(state NOT IN \(([^)]*)\)\s*OR approved_by IS NOT NULL\)`},
	} {
		m := regexp.MustCompile(`(?s)` + c.re).FindSubmatch(schema)
		if m == nil {
			t.Fatalf("operator_schema.sql: no CHECK for %s (%s)", c.law, c.re)
		}
		if got, want := sqlList(string(m[1])), set(c.law); !sameSet(got, want) {
			t.Errorf("%s: operator_schema.sql has %v, operatoraction.ail's TRUE rows are %v", c.law, keys(got), keys(want))
		}
	}
	if !strings.Contains(string(schema), "CHECK (state <> 'requested' OR (approved_by IS NULL AND owner IS NULL))") {
		t.Error("operator_schema.sql lost the CHECK that a requested action is neither approved nor owned")
	}

	// The transition law: its TRUE rows, and the count that makes them exhaustive.
	type triple struct{ kind, from, to string }
	allowed := map[triple]bool{}
	perKind := map[string]int{}
	for _, r := range sketchtest.Pick(t, all, "allowed")["allowed"] {
		if r.Want == true {
			tr := triple{sketchtest.Str(t, r.Args, 0), sketchtest.Str(t, r.Args, 1), sketchtest.Str(t, r.Args, 2)}
			if allowed[tr] {
				t.Errorf("operatoraction.ail:%d repeats %v", r.Line, tr)
			}
			allowed[tr] = true
			perKind[tr.kind]++
		}
	}
	for _, r := range sketchtest.Pick(t, all, "countAllowed")["countAllowed"] {
		k := sketchtest.Str(t, r.Args, 0)
		if want, ok := r.Want.(int64); !ok || int64(perKind[k]) != want {
			t.Errorf("operatoraction.ail: countAllowed(%q) = %v but the sketch has %d TRUE rows of allowed for it; the rows must enumerate the law", k, r.Want, perKind[k])
		}
	}

	sites, inserts := operatorStateSites(t)
	if len(sites) < 12 {
		t.Fatalf("found %d operator-action state transitions in host/store; the extractor has gone blind", len(sites))
	}
	performed := map[triple][]string{}
	for _, s := range sites {
		for _, k := range s.kinds {
			for _, p := range s.pairs {
				if p[0] == p[1] {
					continue // CASE ... ELSE state: no transition
				}
				tr := triple{k, p[0], p[1]}
				performed[tr] = append(performed[tr], s.fn)
				if !allowed[tr] {
					t.Errorf("%s (%s) can move a %s action %s -> %s, which operatoraction.ail's allowed forbids", s.fn, s.file, k, p[0], p[1])
				}
			}
		}
	}
	for tr := range allowed {
		if len(performed[tr]) == 0 {
			t.Errorf("operatoraction.ail allows %s %s -> %s, but no host/store site performs it", tr.kind, tr.from, tr.to)
		}
	}
	// The law's named refusals: each refused transition is one no site performs, and the
	// "" rows are ones some site does.
	for _, r := range sketchtest.Pick(t, all, "refusal")["refusal"] {
		tr := triple{sketchtest.Str(t, r.Args, 0), sketchtest.Str(t, r.Args, 1), sketchtest.Str(t, r.Args, 2)}
		switch reason, _ := r.Want.(string); {
		case reason == "" && len(performed[tr]) == 0:
			t.Errorf("operatoraction.ail:%d: refusal allows %v, but no host/store site performs it", r.Line, tr)
		case reason != "" && len(performed[tr]) > 0:
			t.Errorf("operatoraction.ail:%d: the law refuses %v (%s), but %v perform it", r.Line, tr, reason, performed[tr])
		}
	}

	// A new action starts in the law's initial state.
	initial := set("isInitial")
	if len(initial) != 1 || len(inserts) == 0 {
		t.Fatalf("isInitial TRUE rows %v, INSERT sites %v", keys(initial), inserts)
	}
	for _, s := range inserts {
		if !initial[s] {
			t.Errorf("an INSERT INTO operator_actions starts in %q, not the law's initial state %v", s, keys(initial))
		}
	}

	// The clock sweep expires exactly the law's expirable states.
	var swept bool
	for _, s := range sites {
		if s.fn != "expireOperatorActions" {
			continue
		}
		swept = true
		from := map[string]bool{}
		for _, p := range s.pairs {
			from[p[0]] = true
			if p[1] != "expired" {
				t.Errorf("expireOperatorActions moves to %q, not expired", p[1])
			}
		}
		if !sameSet(from, set("isExpirable")) || !strings.Contains(s.where, "expires_at <= ?") {
			t.Errorf("expireOperatorActions sweeps %v where %q; the law expires %v once expires_at <= now", keys(from), s.where, keys(set("isExpirable")))
		}
	}
	if !swept {
		t.Error("no expireOperatorActions sweep found")
	}
}

// operatorSite is one `UPDATE operator_actions` that sets state, as read from host/store's source.
type operatorSite struct {
	fn, file, where string
	kinds           []string
	pairs           [][2]string
}

// operatorSiteNotes covers the sites whose SQL alone does not say what they do: the target is a
// bound parameter, the from-guard or the kind check lives in Go. Each claim is checked against
// the named functions' source text, so a note cannot drift from the code it describes.
var operatorSiteNotes = map[string]struct {
	tos      []string    // the values a `state=?` parameter can take
	pairs    [][2]string // explicit transitions, when the UPDATE has no state guard
	kinds    []string    // when the kind check is in Go
	evidence [][2]string // {function, text it must contain}
}{
	"RecordOperatorLaunch": {tos: []string{"succeeded", "failed"}, kinds: []string{"start"}, evidence: [][2]string{
		{"RecordOperatorLaunch", `terminal = "succeeded"`}, {"RecordOperatorLaunch", `terminal = "failed"`},
		{"RecordOperatorLaunch", "readOperatorLaunch("}, {"readOperatorLaunch", `row.Kind != "start"`}}},
	"DisposeOperatorStartGap": {
		pairs: [][2]string{{"claimed", "failed"}, {"claimed", "confirmed"}, {"running", "failed"}, {"uncertain", "failed"}},
		kinds: []string{"start"}, evidence: [][2]string{
			{"DisposeOperatorStartGap", "readOperatorStartRecovery("},
			{"DisposeOperatorStartGap", `state, terminalAt := "failed"`},
			{"DisposeOperatorStartGap", `state, terminalAt = "confirmed"`},
			{"DisposeOperatorStartGap", "current.Window != OperatorStartUntouched"},
			{"readOperatorStartRecovery", `row.Kind != "start"`},
			{"readOperatorStartRecovery", `row.State == "claimed" &&`},
			{"readOperatorStartRecovery", `row.State != "running" && row.State != "uncertain"`}}},
	"MarkOperatorMintUncertain": {kinds: []string{"start"}, evidence: [][2]string{
		{"MarkOperatorMintUncertain", "readOperatorStartRecovery("}, {"readOperatorStartRecovery", `row.Kind != "start"`}}},
	"AbortOperatorMint": {kinds: []string{"start"}, evidence: [][2]string{
		{"AbortOperatorMint", "readOperatorMint("}, {"readOperatorMint", `row.Kind != "start"`}}},
	"ReserveOperatorWorktree": {kinds: []string{"start"}, evidence: [][2]string{
		{"ReserveOperatorWorktree", `row.Kind != "start"`}}},
	"LinkOperatorFinishCard": {
		pairs: [][2]string{{"claimed", "awaiting-pr-confirmation"}, {"running", "awaiting-pr-confirmation"}},
		kinds: []string{"finish"}, evidence: [][2]string{
			{"LinkOperatorFinishCard", "kind='finish' AND state IN ('claimed','running') AND v3_id IS NULL"}}},
}

var (
	sqlSpaceRE    = regexp.MustCompile(`\s+`)
	setStateRE    = regexp.MustCompile(`(?:^|[\s,])state\s*=\s*(CASE\b.*?\bEND|'[a-z-]+'|\?)`)
	caseValueRE   = regexp.MustCompile(`\b(?:THEN|ELSE)\s+'([a-z-]+)'`)
	whereStateRE  = regexp.MustCompile(`(?:^|[^.\w])state\s*=\s*'([a-z-]+)'`)
	whereInRE     = regexp.MustCompile(`(?:^|[^.\w])state\s+IN\s*\(([^)]*)\)`)
	whereNotInRE  = regexp.MustCompile(`(?:^|[^.\w])state\s+(?:NOT\s+IN|<>|!=)`)
	whereKindRE   = regexp.MustCompile(`(?:^|[^.\w])kind\s*=\s*'([a-z]+)'`)
	insertStateRE = regexp.MustCompile(`'([a-z-]+)'`)
)

// operatorStateSites parses every non-test Go file in host/store and returns the state-setting
// UPDATE sites on operator_actions, plus the state each INSERT starts an action in.
func operatorStateSites(t *testing.T) ([]operatorSite, []string) {
	t.Helper()
	fset := token.NewFileSet()
	files, err := filepath.Glob("*.go")
	if err != nil {
		t.Fatal(err)
	}
	bodies := map[string]string{}
	type lit struct{ fn, file, text string }
	var lits []lit
	for _, f := range files {
		if strings.HasSuffix(f, "_test.go") {
			continue
		}
		src, err := os.ReadFile(f)
		if err != nil {
			t.Fatal(err)
		}
		file, err := parser.ParseFile(fset, f, src, 0)
		if err != nil {
			t.Fatal(err)
		}
		for _, d := range file.Decls {
			fd, ok := d.(*ast.FuncDecl)
			if !ok || fd.Body == nil {
				continue
			}
			name := fd.Name.Name
			bodies[name] += string(src[fset.Position(fd.Pos()).Offset:fset.Position(fd.End()).Offset])
			ast.Inspect(fd.Body, func(n ast.Node) bool {
				if b, ok := n.(*ast.BasicLit); ok && b.Kind == token.STRING {
					if s, err := strconv.Unquote(b.Value); err == nil && strings.Contains(s, "operator_actions") {
						lits = append(lits, lit{name, f, sqlSpaceRE.ReplaceAllString(s, " ")})
					}
				}
				return true
			})
		}
	}

	var sites []operatorSite
	var inserts []string
	noted := map[string]bool{}
	for _, l := range lits {
		if i := strings.Index(l.text, "INSERT INTO operator_actions "); i >= 0 {
			v := strings.Index(l.text, "VALUES")
			if v < 0 {
				t.Fatalf("%s: INSERT INTO operator_actions without VALUES: %s", l.fn, l.text)
			}
			for _, m := range insertStateRE.FindAllStringSubmatch(l.text[v:], -1) {
				inserts = append(inserts, m[1])
			}
			continue
		}
		u := strings.Index(l.text, "UPDATE operator_actions")
		if u < 0 {
			continue
		}
		stmt := l.text[u:]
		setAt, whereAt := strings.Index(stmt, " SET "), strings.Index(stmt, " WHERE ")
		if setAt < 0 || whereAt < setAt {
			t.Fatalf("%s: unparseable UPDATE: %s", l.fn, stmt)
		}
		m := setStateRE.FindStringSubmatch(stmt[setAt+5 : whereAt])
		if m == nil {
			continue // updates other columns only
		}
		where := stripSubqueries(stmt[whereAt+7:])
		if whereNotInRE.MatchString(where) {
			t.Fatalf("%s: a negative state guard is not modelled; extend the extractor: %s", l.fn, where)
		}
		note, hasNote := operatorSiteNotes[l.fn]
		noted[l.fn] = noted[l.fn] || hasNote
		for _, e := range note.evidence {
			if !strings.Contains(bodies[e[0]], e[1]) {
				t.Errorf("operatorSiteNotes[%s]: %s no longer contains %q; re-read the site and update the note", l.fn, e[0], e[1])
			}
		}

		var tos []string
		switch v := m[1]; {
		case v == "?":
			if !hasNote || (len(note.tos) == 0 && len(note.pairs) == 0) {
				t.Errorf("%s sets state from a parameter; add its values to operatorSiteNotes", l.fn)
			}
			tos = note.tos
		case strings.HasPrefix(v, "CASE"):
			for _, c := range caseValueRE.FindAllStringSubmatch(v, -1) {
				tos = append(tos, c[1])
			}
		default:
			tos = []string{strings.Trim(v, "'")}
		}
		var froms []string
		for _, c := range whereStateRE.FindAllStringSubmatch(where, -1) {
			froms = append(froms, c[1])
		}
		for _, c := range whereInRE.FindAllStringSubmatch(where, -1) {
			froms = append(froms, keys(sqlList(c[1]))...)
		}

		s := operatorSite{fn: l.fn, file: l.file, where: where}
		switch {
		case len(note.pairs) > 0:
			s.pairs = note.pairs
		case len(froms) == 0:
			t.Errorf("%s sets state with no state guard; note its transitions in operatorSiteNotes: %s", l.fn, stmt)
		default:
			for _, f := range froms {
				for _, to := range tos {
					s.pairs = append(s.pairs, [2]string{f, to})
				}
			}
		}
		for _, c := range whereKindRE.FindAllStringSubmatch(where, -1) {
			s.kinds = append(s.kinds, c[1])
		}
		if len(s.kinds) == 0 {
			s.kinds = note.kinds
		}
		if len(s.kinds) == 0 {
			s.kinds = []string{"start", "finish"} // no kind check anywhere: it applies to both
		}
		sites = append(sites, s)
	}
	for fn := range operatorSiteNotes {
		if !noted[fn] {
			t.Errorf("operatorSiteNotes[%s] names no state-setting UPDATE; remove or fix it", fn)
		}
	}
	return sites, inserts
}

// stripSubqueries drops every parenthesised `(SELECT ...)`, so guards inside EXISTS clauses
// are not read as the UPDATE's own.
func stripSubqueries(s string) string {
	for {
		i := strings.Index(s, "(SELECT ")
		if i < 0 {
			return s
		}
		depth, j := 0, i
		for ; j < len(s); j++ {
			if s[j] == '(' {
				depth++
			} else if s[j] == ')' {
				depth--
				if depth == 0 {
					break
				}
			}
		}
		if j >= len(s) {
			return s[:i]
		}
		s = s[:i] + s[j+1:]
	}
}

func sqlList(s string) map[string]bool {
	out := map[string]bool{}
	for _, part := range strings.Split(s, ",") {
		if v := strings.Trim(strings.TrimSpace(part), "'"); v != "" {
			out[v] = true
		}
	}
	return out
}

func sameSet(a, b map[string]bool) bool {
	if len(a) != len(b) {
		return false
	}
	for k := range a {
		if !b[k] {
			return false
		}
	}
	return true
}

func keys(m map[string]bool) []string {
	out := make([]string, 0, len(m))
	for k := range m {
		out = append(out, k)
	}
	sort.Strings(out)
	return out
}
