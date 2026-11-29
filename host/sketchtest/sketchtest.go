// Package sketchtest reads the inline `tests [...]` rows of an AILANG sketch so a Go drift
// test can replay each row through the Go mirror of the same law (coding-standards S3,
// D-WORLD-127: a law's drift test PARSES its .ail source, it does not restate rows).
//
// It parses the literal subset scalar and record laws use: ints, strings (with \" and \\
// escapes), booleans, tuples, records ({ field: value, ... }) and constructors (Name or
// Name(args)); constructors are argument values only, and a record may also be a law's
// expected value (row 275 S2: world/transitions.ail applyRevision returns a World).
// Sketches whose rows hold lists keep their own richer parser
// (host/broker/execargs_drift_test.go). It is a test helper: callers pass their
// testing.TB, and every parse failure is fatal.
package sketchtest

import (
	"fmt"
	"os"
	"reflect"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"testing"
)

// Row is one (input, expected) pair: the input's arguments and the expected value.
type Row struct {
	Line int
	Args []any
	Want any
}

// Mirror evaluates one row's arguments through a law's Go mirror.
type Mirror func(tb testing.TB, args []any) any

var exportFuncRE = regexp.MustCompile(`(?m)^export func ([A-Za-z0-9_]+)\(`)

// Load reads the sketch at path, checks its module header, and parses every exported
// law's inline tests.
func Load(tb testing.TB, path, module string) map[string][]Row {
	tb.Helper()
	src, err := os.ReadFile(path)
	if err != nil {
		tb.Fatalf("read sketch %s: %v", path, err)
	}
	if !strings.HasPrefix(string(src), "module "+module+"\n") {
		tb.Fatalf("sketch %s does not start with module %s", path, module)
	}
	return Parse(tb, string(src))
}

// Parse returns each exported function's rows, keyed by the function's name.
func Parse(tb testing.TB, src string) map[string][]Row {
	tb.Helper()
	out := map[string][]Row{}
	heads := exportFuncRE.FindAllStringSubmatchIndex(src, -1)
	for i, h := range heads {
		name := src[h[2]:h[3]]
		end := len(src)
		if i+1 < len(heads) {
			end = heads[i+1][0]
		}
		at := strings.Index(src[h[0]:end], "\ntests [")
		if at < 0 {
			continue
		}
		p := &parser{src: src, pos: h[0] + at + len("\ntests "), tb: tb}
		list, ok := p.value().([]any)
		if !ok {
			tb.Fatalf("%s: tests is not a list", name)
		}
		for j, item := range list {
			pair, ok := item.(tuple)
			if !ok || len(pair) != 2 {
				tb.Fatalf("%s row %d is not an (input, expected) pair", name, j)
			}
			args := []any{pair[0]}
			if tup, ok := pair[0].(tuple); ok {
				args = []any(tup)
			}
			out[name] = append(out[name], Row{Line: p.rowLines[j], Args: args, Want: pair[1]})
		}
	}
	return out
}

// Pick returns the named laws only, for a sketch whose laws have Go mirrors in more than
// one package: each package replays the laws it applies, and every name must be one the
// sketch carries rows for (a renamed or deleted law reds the caller).
func Pick(tb testing.TB, laws map[string][]Row, names ...string) map[string][]Row {
	tb.Helper()
	out := make(map[string][]Row, len(names))
	for _, n := range names {
		rows, ok := laws[n]
		if !ok {
			tb.Fatalf("sketch carries no rows for law %s", n)
		}
		out[n] = rows
	}
	return out
}

// Replay requires the sketch's laws-with-tests and the mirrors to be the same set, runs
// every row through its mirror, requires each law to have at least two distinct expected
// values (so a constant mirror cannot pass), and requires at least minRows rows in all
// (an instrument-health floor against a parser that silently finds nothing). It returns
// the number of rows evaluated.
func Replay(tb testing.TB, laws map[string][]Row, mirrors map[string]Mirror, minRows int) int {
	tb.Helper()
	var sketchNames, goNames []string
	for n := range laws {
		sketchNames = append(sketchNames, n)
	}
	for n := range mirrors {
		goNames = append(goNames, n)
	}
	sort.Strings(sketchNames)
	sort.Strings(goNames)
	if !reflect.DeepEqual(sketchNames, goNames) {
		tb.Fatalf("sketch laws with tests = %v\nGo mirrors            = %v\nevery sketch law needs a Go mirror and vice versa", sketchNames, goNames)
	}
	total := 0
	for _, name := range sketchNames {
		distinct := map[any]bool{}
		for _, row := range laws[name] {
			total++
			key, ok := wantKey(row.Want)
			if !ok {
				tb.Fatalf("sketch line %d %s: expected value %T is neither a scalar nor a record", row.Line, name, row.Want)
			}
			if got := mirrors[name](tb, row.Args); !reflect.DeepEqual(got, row.Want) {
				tb.Errorf("sketch line %d %s%v: Go mirror = %#v, sketch expects %#v", row.Line, name, row.Args, got, row.Want)
			}
			distinct[key] = true
		}
		if len(distinct) < 2 {
			tb.Errorf("sketch law %s has %d distinct expected value(s); it needs at least 2", name, len(distinct))
		}
	}
	if total < minRows {
		tb.Fatalf("parsed %d sketch rows; expected at least %d", total, minRows)
	}
	return total
}

// wantKey is an expected value's identity for the distinct-values floor: the value itself
// for a scalar, and its canonical text for a record (fmt prints map keys sorted, and a
// record's fields are scalars or records). Anything else is refused.
func wantKey(v any) (any, bool) {
	switch w := v.(type) {
	case nil:
		return nil, false
	case map[string]any:
		for _, f := range w {
			if _, ok := wantKey(f); !ok {
				return nil, false
			}
		}
		return fmt.Sprintf("%v", w), true
	default:
		return v, reflect.TypeOf(v).Comparable()
	}
}

// Int, Str and Bool read argument i of a row with its expected type.
func Int(tb testing.TB, a []any, i int) int64 {
	tb.Helper()
	v, ok := at(tb, a, i).(int64)
	if !ok {
		tb.Fatalf("arg %d is %T, want int", i, a[i])
	}
	return v
}

func Str(tb testing.TB, a []any, i int) string {
	tb.Helper()
	v, ok := at(tb, a, i).(string)
	if !ok {
		tb.Fatalf("arg %d is %T, want string", i, a[i])
	}
	return v
}

func Bool(tb testing.TB, a []any, i int) bool {
	tb.Helper()
	v, ok := at(tb, a, i).(bool)
	if !ok {
		tb.Fatalf("arg %d is %T, want bool", i, a[i])
	}
	return v
}

// Rec reads argument i as a record, keyed by field name.
func Rec(tb testing.TB, a []any, i int) map[string]any {
	tb.Helper()
	v, ok := at(tb, a, i).(map[string]any)
	if !ok {
		tb.Fatalf("arg %d is %T, want a record", i, a[i])
	}
	return v
}

// Field reads one field of a record with its expected type (int64, string or bool),
// failing if the field is absent or of another type.
func Field[T int64 | string | bool](tb testing.TB, rec map[string]any, name string) T {
	tb.Helper()
	v, ok := rec[name].(T)
	if !ok {
		var zero T
		tb.Fatalf("record field %s is %T, want %T", name, rec[name], zero)
	}
	return v
}

func at(tb testing.TB, a []any, i int) any {
	tb.Helper()
	if i >= len(a) {
		tb.Fatalf("sketch row has %d args, mirror reads arg %d", len(a), i)
	}
	return a[i]
}

type tuple []any

// Ctor is a constructor literal in a row, such as NotFound("x") or a bare Empty.
type Ctor struct {
	Name string
	Args []any
}

// Con reads argument i as a constructor literal.
func Con(tb testing.TB, a []any, i int) Ctor {
	tb.Helper()
	v, ok := at(tb, a, i).(Ctor)
	if !ok {
		tb.Fatalf("arg %d is %T, want a constructor", i, a[i])
	}
	return v
}

type parser struct {
	src      string
	pos      int
	depth    int
	rowLines []int
	tb       testing.TB
}

func (p *parser) fail(format string, args ...any) {
	p.tb.Helper()
	p.tb.Fatalf("sketch parse at line %d: "+format, append([]any{strings.Count(p.src[:p.pos], "\n") + 1}, args...)...)
}

func (p *parser) skip() {
	for p.pos < len(p.src) {
		switch {
		case strings.HasPrefix(p.src[p.pos:], "--"):
			for p.pos < len(p.src) && p.src[p.pos] != '\n' {
				p.pos++
			}
		case strings.ContainsRune(" \t\r\n", rune(p.src[p.pos])):
			p.pos++
		default:
			return
		}
	}
}

func (p *parser) seq(closer byte, item func()) {
	p.skip()
	if p.src[p.pos] == closer {
		p.pos++
		return
	}
	for {
		item()
		p.skip()
		switch p.src[p.pos] {
		case ',':
			p.pos++
		case closer:
			p.pos++
			return
		default:
			p.fail("want ',' or %q", closer)
		}
	}
}

func (p *parser) value() any {
	p.skip()
	if p.pos >= len(p.src) {
		p.fail("unexpected end")
	}
	switch c := p.src[p.pos]; {
	case c == '[':
		p.pos++
		outer := p.depth == 0
		p.depth++
		list := []any{}
		p.seq(']', func() {
			if outer {
				p.skip()
				p.rowLines = append(p.rowLines, strings.Count(p.src[:p.pos], "\n")+1)
			}
			list = append(list, p.value())
		})
		p.depth--
		return list
	case c == '(':
		p.pos++
		p.depth++
		tup := tuple{}
		p.seq(')', func() { tup = append(tup, p.value()) })
		p.depth--
		if len(tup) == 1 {
			return tup[0]
		}
		return tup
	case c == '{':
		p.pos++
		p.depth++
		rec := map[string]any{}
		p.seq('}', func() {
			p.skip()
			start := p.pos
			for p.pos < len(p.src) && (p.src[p.pos] == '_' || (p.src[p.pos] >= 'a' && p.src[p.pos] <= 'z') ||
				(p.src[p.pos] >= 'A' && p.src[p.pos] <= 'Z') || (p.pos > start && p.src[p.pos] >= '0' && p.src[p.pos] <= '9')) {
				p.pos++
			}
			name := p.src[start:p.pos]
			if name == "" {
				p.fail("want a record field name")
			}
			p.skip()
			if p.pos >= len(p.src) || p.src[p.pos] != ':' {
				p.fail("want ':' after record field %s", name)
			}
			p.pos++
			if _, dup := rec[name]; dup {
				p.fail("record field %s repeated", name)
			}
			rec[name] = p.value()
		})
		p.depth--
		return rec
	case c == '"':
		p.pos++
		var b strings.Builder
		for {
			if p.pos >= len(p.src) || p.src[p.pos] == '\n' {
				p.fail("unterminated string")
			}
			ch := p.src[p.pos]
			if ch == '"' {
				p.pos++
				return b.String()
			}
			if ch == '\\' {
				if p.pos+1 >= len(p.src) || (p.src[p.pos+1] != '\\' && p.src[p.pos+1] != '"') {
					p.fail("escape outside the parsed subset")
				}
				b.WriteByte(p.src[p.pos+1])
				p.pos += 2
				continue
			}
			b.WriteByte(ch)
			p.pos++
		}
	case c == '-' || (c >= '0' && c <= '9'):
		start := p.pos
		p.pos++
		for p.pos < len(p.src) && p.src[p.pos] >= '0' && p.src[p.pos] <= '9' {
			p.pos++
		}
		n, err := strconv.ParseInt(p.src[start:p.pos], 10, 64)
		if err != nil {
			p.fail("bad int %q", p.src[start:p.pos])
		}
		return n
	case c >= 'A' && c <= 'Z':
		start := p.pos
		for p.pos < len(p.src) && (p.src[p.pos] == '_' || (p.src[p.pos] >= 'a' && p.src[p.pos] <= 'z') ||
			(p.src[p.pos] >= 'A' && p.src[p.pos] <= 'Z') || (p.src[p.pos] >= '0' && p.src[p.pos] <= '9')) {
			p.pos++
		}
		con := Ctor{Name: p.src[start:p.pos]}
		if p.pos < len(p.src) && p.src[p.pos] == '(' {
			p.pos++
			p.depth++
			p.seq(')', func() { con.Args = append(con.Args, p.value()) })
			p.depth--
		}
		return con
	case strings.HasPrefix(p.src[p.pos:], "true"):
		p.pos += 4
		return true
	case strings.HasPrefix(p.src[p.pos:], "false"):
		p.pos += 5
		return false
	}
	p.fail("unsupported literal starting %q", p.src[p.pos])
	return nil
}
