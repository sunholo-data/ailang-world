// Package lawratchet is row 275's ratchet (coding-standards S3, D-WORLD-127): it stops World's
// law coverage sliding back into Go.
//
// scripts/semantic_share.sh --check holds every law already in the inventory
// (design_docs/semantic-laws.json) to its .ail source and its drift test. This package holds the
// other direction: a NEW exported pure function in a policy file is a candidate law, and it must
// either be exercised by a bound drift test or carry a written exemption in the inventory's
// "ratchet.exempt" list. Policy files are the inventory's "ratchet.scope" globs.
//
// "Pure" is mechanical, read from the AST, and deliberately generous (a false positive costs
// one exemption line with a reason; a false negative lets a law slip):
//   - an exported top-level function, or an exported method with a VALUE receiver (a pointer
//     receiver is treated as state);
//   - it returns at least one value;
//   - no parameter's type mentions context, sql, io, os, net, http, exec, sync or testing, or a
//     Store/Broker/Server/DB/Tx/Conn/Client type;
//   - its body references none of the effectful packages os, io, ioutil, net, http, exec, sql,
//     log, syscall, rand, runtime, signal, and calls neither time.Now, time.Sleep, time.After
//     nor time.Since.
//
// A candidate is covered when a binding's drift test names it: its name for a function, its
// method name and receiver type for a method. Exemptions are keyed "file:Func" or
// "file:Type.Method" and must each carry a non-empty why; a stale exemption (naming nothing in
// scope) is itself a problem, so the list cannot rot.
package lawratchet

import (
	"encoding/json"
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"sort"
	"strings"
)

// Inventory is the slice of design_docs/semantic-laws.json the ratchet reads.
type Inventory struct {
	Bindings []struct {
		Test string          `json:"test"`
		Go   string          `json:"go,omitempty"`
		Laws json.RawMessage `json:"laws"`
	} `json:"bindings"`
	Ratchet struct {
		Scope  []string    `json:"scope"`
		Exempt []Exemption `json:"exempt"`
	} `json:"ratchet"`
}

// Exemption is one written reason an exported pure function is not a law.
type Exemption struct {
	Go   string `json:"go"`
	Func string `json:"func"`
	Why  string `json:"why"`
}

// Candidate is an exported pure function found in a policy file.
type Candidate struct {
	File string // repo-relative path
	Recv string // receiver type name, "" for a function
	Name string
}

// Key is the exemption key: "file:Func" or "file:Type.Method".
func (c Candidate) Key() string {
	if c.Recv != "" {
		return c.File + ":" + c.Recv + "." + c.Name
	}
	return c.File + ":" + c.Name
}

// LoadInventory reads the inventory at root/path.
func LoadInventory(root, path string) (Inventory, error) {
	var inv Inventory
	b, err := os.ReadFile(filepath.Join(root, path))
	if err != nil {
		return inv, err
	}
	if err := json.Unmarshal(b, &inv); err != nil {
		return inv, fmt.Errorf("%s: %w", path, err)
	}
	return inv, nil
}

// ScopeFiles expands the scope globs under root to sorted repo-relative non-test .go files.
func ScopeFiles(root string, scope []string) ([]string, error) {
	seen := map[string]bool{}
	var out []string
	for _, g := range scope {
		matches, err := filepath.Glob(filepath.Join(root, g))
		if err != nil {
			return nil, fmt.Errorf("scope glob %q: %w", g, err)
		}
		if len(matches) == 0 {
			return nil, fmt.Errorf("scope glob %q matches no file", g)
		}
		for _, m := range matches {
			rel, err := filepath.Rel(root, m)
			if err != nil {
				return nil, err
			}
			rel = filepath.ToSlash(rel)
			if !strings.HasSuffix(rel, ".go") || strings.HasSuffix(rel, "_test.go") || seen[rel] {
				continue
			}
			seen[rel] = true
			out = append(out, rel)
		}
	}
	sort.Strings(out)
	return out, nil
}

var effectfulPkgs = map[string]bool{
	"os": true, "io": true, "ioutil": true, "net": true, "http": true, "exec": true, "sql": true,
	"log": true, "syscall": true, "rand": true, "runtime": true, "signal": true,
}
var effectfulTime = map[string]bool{"Now": true, "Sleep": true, "After": true, "Since": true}
var stateParam = regexp.MustCompile(`\b(context|sql|io|os|net|http|exec|sync|testing)\.|(Store|Broker|Server|DB|Tx|Conn|Client)\b`)

// Candidates parses one file's source and returns its exported pure functions.
func Candidates(file string, src []byte) ([]Candidate, error) {
	fset := token.NewFileSet()
	f, err := parser.ParseFile(fset, file, src, parser.SkipObjectResolution)
	if err != nil {
		return nil, err
	}
	typeText := func(e ast.Expr) string {
		return string(src[fset.Position(e.Pos()).Offset:fset.Position(e.End()).Offset])
	}
	var out []Candidate
	for _, d := range f.Decls {
		fd, ok := d.(*ast.FuncDecl)
		if !ok || fd.Body == nil || !fd.Name.IsExported() {
			continue
		}
		if fd.Type.Results == nil || len(fd.Type.Results.List) == 0 {
			continue
		}
		recv := ""
		if fd.Recv != nil && len(fd.Recv.List) == 1 {
			t := fd.Recv.List[0].Type
			if ix, ok := t.(*ast.IndexExpr); ok { // generic receiver T[P]
				t = ix.X
			}
			id, ok := t.(*ast.Ident)
			if !ok { // pointer receiver: state
				continue
			}
			if !id.IsExported() {
				continue // a method on an unexported type is not reachable as an API
			}
			recv = id.Name
		}
		impure := false
		for _, p := range fd.Type.Params.List {
			if stateParam.MatchString(typeText(p.Type)) {
				impure = true
				break
			}
		}
		if !impure {
			ast.Inspect(fd.Body, func(n ast.Node) bool {
				sel, ok := n.(*ast.SelectorExpr)
				if !ok {
					return !impure
				}
				if x, ok := sel.X.(*ast.Ident); ok {
					if effectfulPkgs[x.Name] || (x.Name == "time" && effectfulTime[sel.Sel.Name]) {
						impure = true
					}
				}
				return !impure
			})
		}
		if !impure {
			out = append(out, Candidate{File: file, Recv: recv, Name: fd.Name.Name})
		}
	}
	return out, nil
}

// Check returns every ratchet problem for the tree at root: an uncovered, unexempted candidate,
// an exemption without a reason, and a stale exemption. extra maps repo-relative paths to
// source that is scanned as if it were in scope (the arms use it to add a file).
func Check(root string, inv Inventory, extra map[string][]byte) ([]string, error) {
	files, err := ScopeFiles(root, inv.Ratchet.Scope)
	if err != nil {
		return nil, err
	}
	var tests strings.Builder
	explicitLaws := map[string][]string{} // A Go file can require explicit AILANG identities.
	for _, b := range inv.Bindings {
		body, err := os.ReadFile(filepath.Join(root, b.Test))
		if err != nil {
			return nil, fmt.Errorf("binding test %s: %w", b.Test, err)
		}
		tests.Write(body)
		tests.WriteByte('\n')
		if b.Go != "" {
			var laws []string
			if err := json.Unmarshal(b.Laws, &laws); err != nil {
				return nil, fmt.Errorf("binding %s explicit laws: %w", b.Test, err)
			}
			explicitLaws[b.Go] = append(explicitLaws[b.Go], laws...)
		}
	}
	testText := tests.String()
	named := func(word string) bool {
		return regexp.MustCompile(`\b` + regexp.QuoteMeta(word) + `\b`).MatchString(testText)
	}

	exempt := map[string]Exemption{}
	var problems []string
	for _, e := range inv.Ratchet.Exempt {
		k := e.Go + ":" + e.Func
		if _, dup := exempt[k]; dup {
			problems = append(problems, "exemption "+k+" is listed twice")
		}
		if strings.TrimSpace(e.Why) == "" {
			problems = append(problems, "exemption "+k+" has no why")
		}
		exempt[k] = e
	}

	sources := map[string][]byte{}
	for _, f := range files {
		b, err := os.ReadFile(filepath.Join(root, f))
		if err != nil {
			return nil, err
		}
		sources[f] = b
	}
	for f, b := range extra {
		sources[f] = b
	}
	names := make([]string, 0, len(sources))
	for f := range sources {
		names = append(names, f)
	}
	sort.Strings(names)

	used := map[string]bool{}
	for _, f := range names {
		cands, err := Candidates(f, sources[f])
		if err != nil {
			return nil, err
		}
		for _, c := range cands {
			k := c.Key()
			if _, ok := exempt[k]; ok {
				used[k] = true
				continue
			}
			covered := named(c.Name)
			if c.Recv != "" {
				covered = covered && named(c.Recv)
			}
			if laws, ok := explicitLaws[c.File]; ok {
				covered = covered && slices.ContainsFunc(laws, func(law string) bool {
					return strings.EqualFold(law, c.Name)
				})
			}
			if !covered {
				problems = append(problems, fmt.Sprintf("%s is an exported pure function in a policy file with no drift test and no exemption: bind it to an .ail law, or add {\"go\": %q, \"func\": %q, \"why\": ...} to ratchet.exempt in design_docs/semantic-laws.json",
					k, c.File, strings.TrimPrefix(k, c.File+":")))
			}
		}
	}
	for k := range exempt {
		if !used[k] {
			problems = append(problems, "exemption "+k+" names no exported pure function in scope (stale: remove it)")
		}
	}
	sort.Strings(problems)
	return problems, nil
}
