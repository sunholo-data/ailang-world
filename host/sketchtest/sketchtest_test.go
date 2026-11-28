package sketchtest

import "testing"

func TestParseReadsScalarRows(t *testing.T) {
	src := `module x/y

-- a comment
export func f(a: int, b: bool) -> bool ! {}
ensures { result == b }
tests [
  ((1, true), true),   -- trailing comment
  ((-2, false), false)
]
{ b }

export func g(s: string) -> string ! {}
tests [("a\"b", "c\\d"), ("", "x")]
{ s }

export func noTests(n: int) -> int ! {} { n }
`
	laws := Parse(t, src)
	if len(laws) != 2 || len(laws["f"]) != 2 || len(laws["g"]) != 2 {
		t.Fatalf("laws = %+v", laws)
	}
	r := laws["f"][1]
	if r.Line != 8 || r.Args[0] != int64(-2) || r.Args[1] != false || r.Want != false {
		t.Fatalf("f row 2 = %+v", r)
	}
	if g := laws["g"][0]; g.Args[0] != `a"b` || g.Want != `c\d` {
		t.Fatalf("g row 1 = %+v", g)
	}
	n := Replay(t, laws, map[string]Mirror{
		"f": func(tb testing.TB, a []any) any { return Bool(tb, a, 1) },
		"g": func(tb testing.TB, a []any) any {
			if Str(tb, a, 0) == "" {
				return "x"
			}
			return `c\d`
		},
	}, 4)
	if n != 4 {
		t.Fatalf("replayed %d rows, want 4", n)
	}
}

func TestParseReadsRecordArguments(t *testing.T) {
	src := `module x/r

export func live(c: Cap, now: int) -> bool ! {}
tests [
  (({ effect: "FS.Read", ref: { algo: "sha256", digest: "aa" }, expiresAt: 10 }, 9), true),
  (({ effect: "e", ref: { algo: "sha256", digest: "" }, expiresAt: 10 },
    10), false)
]
{ now < c.expiresAt }
`
	laws := Parse(t, src)
	rows := laws["live"]
	if len(rows) != 2 || rows[1].Line != 6 {
		t.Fatalf("rows = %+v", rows)
	}
	c := Rec(t, rows[0].Args, 0)
	if Field[string](t, c, "effect") != "FS.Read" || Field[int64](t, c, "expiresAt") != 10 {
		t.Fatalf("record = %+v", c)
	}
	if ref, ok := c["ref"].(map[string]any); !ok || ref["digest"] != "aa" {
		t.Fatalf("nested record = %+v", c["ref"])
	}
	n := Replay(t, laws, map[string]Mirror{
		"live": func(tb testing.TB, a []any) any {
			return Int(tb, a, 1) < Field[int64](tb, Rec(tb, a, 0), "expiresAt")
		},
	}, 2)
	if n != 2 {
		t.Fatalf("replayed %d rows, want 2", n)
	}
}

func TestPickSelectsNamedLaws(t *testing.T) {
	laws := map[string][]Row{"a": {{Want: true}}, "b": {{Want: false}}}
	got := Pick(t, laws, "b")
	if len(got) != 1 || len(got["b"]) != 1 {
		t.Fatalf("Pick = %+v", got)
	}
}

func TestParseReadsConstructorArguments(t *testing.T) {
	src := `module x/c

export func status(e: ApiError) -> int ! {}
tests [
  ((NotFound("no such object")), 404),
  ((CommitUncertain(1)), 503),
  ((Empty), 204)
]
{ 0 }
`
	rows := Parse(t, src)["status"]
	if len(rows) != 3 {
		t.Fatalf("rows = %+v", rows)
	}
	if c := Con(t, rows[0].Args, 0); c.Name != "NotFound" || len(c.Args) != 1 || c.Args[0] != "no such object" {
		t.Fatalf("row 1 = %+v", c)
	}
	if c := Con(t, rows[2].Args, 0); c.Name != "Empty" || c.Args != nil || rows[2].Want != int64(204) {
		t.Fatalf("row 3 = %+v", rows[2])
	}
}
