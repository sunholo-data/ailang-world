package store

import (
	"errors"
	"path/filepath"
	"testing"

	"github.com/sunholo-data/ailang-world/host/sketchtest"
)

// TestStoreJournalSketchLaws binds the store's mirrors to
// design_docs/sketches/storejournal.ail by replaying the sketch's own rows (row 275 S1,
// coding-standards S3, D-WORLD-127). Before, the store applied these laws inline and no
// test read the sketch. The broker replays the sketch's other three laws
// (host/broker/sketch_laws_test.go).
func TestStoreJournalSketchLaws(t *testing.T) {
	all := sketchtest.Load(t, filepath.Join("..", "..", "design_docs", "sketches", "storejournal.ail"), "sketches/storejournal")
	laws := sketchtest.Pick(t, all, "writableRefText", "isIndeterminate", "journalSeqNext",
		"outcomeMatchesIntent", "intentBindsCommit", "receiptState")
	n := sketchtest.Replay(t, laws, map[string]sketchtest.Mirror{
		"writableRefText": func(tb testing.TB, a []any) any { return writableRefText(sketchtest.Str(tb, a, 0)) },
		"isIndeterminate": func(tb testing.TB, a []any) any {
			return isIndeterminate(sketchtest.Bool(tb, a, 0), sketchtest.Bool(tb, a, 1))
		},
		"journalSeqNext": func(tb testing.TB, a []any) any {
			return journalSeqNext(sketchtest.Int(tb, a, 0), sketchtest.Int(tb, a, 1))
		},
		"outcomeMatchesIntent": func(tb testing.TB, a []any) any {
			return outcomeMatchesIntent(sketchtest.Str(tb, a, 0), sketchtest.Str(tb, a, 1))
		},
		// The sketch interleaves the pairs: intentId, commitId, iWorldRef, cWorldRef, ...
		"intentBindsCommit": func(tb testing.TB, a []any) any {
			var intent, commit [8]string
			for i := range intent {
				intent[i], commit[i] = sketchtest.Str(tb, a, 2*i), sketchtest.Str(tb, a, 2*i+1)
			}
			return unboundCommitField(intent, commit) < 0
		},
		"receiptState": func(tb testing.TB, a []any) any {
			return string(receiptState(sketchtest.Bool(tb, a, 0), sketchtest.Bool(tb, a, 1)))
		},
	}, 25)
	t.Logf("evaluated %d storejournal rows", n)
}

// TestCommitBindingFieldOrder pins the error each single-field mismatch names, so the
// index-based unboundCommitField cannot shift a field's name.
func TestCommitBindingFieldOrder(t *testing.T) {
	base := [8]string{"inv", "w", "e", "h", "p", "fn", "t", "i"}
	if got := unboundCommitField(base, base); got != -1 {
		t.Fatalf("identical fields: %d, want -1", got)
	}
	for i, name := range commitBindingFields {
		drift := base
		drift[i] += "B"
		if got := unboundCommitField(base, drift); got != i || commitBindingFields[got] != name {
			t.Errorf("drift in %s: unbound index %d, want %d", name, got, i)
		}
	}
}

// TestEmptyRefRefusalKeepsItsParseError: the LAW 1 floor refuses "" before
// hashref.Parse, with the same error the parse gives.
func TestEmptyRefRefusalKeepsItsParseError(t *testing.T) {
	err := validateRefText("Commit", "WorldRef", "")
	var invalid *InvalidRefError
	if !errors.As(err, &invalid) || invalid.Err == nil || invalid.Field != "WorldRef" {
		t.Fatalf("validateRefText(\"\") = %#v, want an InvalidRefError carrying the parse error", err)
	}
}
