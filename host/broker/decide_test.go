package broker

import (
	"path/filepath"
	"reflect"
	"testing"

	"github.com/sunholo-data/ailang-world/host/hashref"
	"github.com/sunholo-data/ailang-world/host/sketchtest"
)

// TestSketchRows binds decide.go and record.go to design_docs/sketches/effectbroker.ail:
// it READS the sketch and replays every inline tests row of every law through the Go
// mirror of the same name (coding-standards S3, D-WORLD-127). Before row 275 S1 the rows
// were restated here by hand, so editing a sketch row turned nothing red.
func TestSketchRows(t *testing.T) {
	laws := sketchtest.Load(t, filepath.Join("..", "..", "design_docs", "sketches", "effectbroker.ail"), "sketches/effectbroker")
	n := sketchtest.Replay(t, laws, effectBrokerMirrors, 31)
	t.Logf("evaluated %d sketch rows over %d laws", n, len(laws))
}

// effectBrokerMirrors maps each effectbroker.ail law to its Go mirror. decideLabel is the
// sketch's text projection of decide, so its mirror is Decide's Label.
var effectBrokerMirrors = map[string]sketchtest.Mirror{
	"effectNameMatches": func(tb testing.TB, a []any) any {
		return effectNameMatches(sketchCapability(tb, a, 0), sketchtest.Str(tb, a, 1))
	},
	"scopeMatches": func(tb testing.TB, a []any) any {
		return scopeMatches(sketchCapability(tb, a, 0), sketchtest.Str(tb, a, 1))
	},
	"capabilityLive": func(tb testing.TB, a []any) any {
		return capabilityLive(sketchCapability(tb, a, 0), sketchtest.Int(tb, a, 1))
	},
	"withinEffectBudget": func(tb testing.TB, a []any) any {
		return withinEffectBudget(sketchtest.Int(tb, a, 0), sketchtest.Int(tb, a, 1))
	},
	"debit": func(tb testing.TB, a []any) any { return debit(sketchtest.Int(tb, a, 0), sketchtest.Int(tb, a, 1)) },
	"effectAllowed": func(tb testing.TB, a []any) any {
		return effectAllowed(sketchCapability(tb, a, 0), sketchRequest(tb, a, 1))
	},
	"decideLabel": func(tb testing.TB, a []any) any {
		return Decide(sketchCapability(tb, a, 0), sketchRequest(tb, a, 1)).Label
	},
	"recordConsistent": func(tb testing.TB, a []any) any { return RecordConsistent(sketchRecord(tb, a, 0)) },
}

func sketchCapability(tb testing.TB, a []any, i int) Capability {
	tb.Helper()
	c := sketchtest.Rec(tb, a, i)
	return Capability{
		Effect: sketchtest.Field[string](tb, c, "effect"), Scope: sketchtest.Field[string](tb, c, "scope"),
		ExpiresAt: sketchtest.Field[int64](tb, c, "expiresAt"), Budget: sketchtest.Field[int64](tb, c, "budget"),
	}
}

func sketchRequest(tb testing.TB, a []any, i int) EffectRequest {
	tb.Helper()
	r := sketchtest.Rec(tb, a, i)
	return EffectRequest{
		Effect: sketchtest.Field[string](tb, r, "effect"), Scope: sketchtest.Field[string](tb, r, "scope"),
		Cost: sketchtest.Field[int64](tb, r, "cost"), Now: sketchtest.Field[int64](tb, r, "now"),
	}
}

// sketchRecord maps the sketch's EffectRecord onto the Go record. The sketch's HashRef
// {algo, digest} becomes a real ref over the digest text when the digest is non-empty and
// the zero ref when it is empty: the law reads only whether a ref is present.
func sketchRecord(tb testing.TB, a []any, i int) EffectRecord {
	tb.Helper()
	r := sketchtest.Rec(tb, a, i)
	ref := func(name string) hashref.HashRef {
		rec, ok := r[name].(map[string]any)
		if !ok {
			tb.Fatalf("record field %s is %T, want a HashRef record", name, r[name])
		}
		if d := sketchtest.Field[string](tb, rec, "digest"); d != "" {
			return hashref.SumSHA256([]byte(d))
		}
		return hashref.HashRef{}
	}
	return EffectRecord{
		Effect: sketchtest.Field[string](tb, r, "effect"), Scope: sketchtest.Field[string](tb, r, "scope"),
		Cost: sketchtest.Field[int64](tb, r, "cost"), BudgetBefore: sketchtest.Field[int64](tb, r, "budgetBefore"),
		BudgetAfter: sketchtest.Field[int64](tb, r, "budgetAfter"), Allowed: sketchtest.Field[bool](tb, r, "allowed"),
		Failed: sketchtest.Field[bool](tb, r, "failed"), Denial: sketchtest.Field[string](tb, r, "denial"),
		RequestRef: ref("requestRef"), ResultRef: ref("resultRef"),
	}
}

func TestCanonicalLabelSet(t *testing.T) {
	got := []string{
		allowedLabel(0),
		LabelDeniedEffectName,
		LabelDeniedScope,
		LabelDeniedExpired,
		LabelDeniedBudget,
	}
	want := []string{"allowed:0", "denied:effect-name", "denied:scope", "denied:expired", "denied:budget"}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("canonical label set = %#v, want %#v", got, want)
	}
}
