package store

import (
	"errors"
	"path/filepath"
	"strings"
	"testing"

	"github.com/sunholo-data/ailang-world/host/hashref"
	"github.com/sunholo-data/ailang-world/host/sketchtest"
)

// Row 275 S5 (coding-standards S3, D-WORLD-127): the journal's intent rules are bound to
// design_docs/sketches/policylaw.ail by replaying the sketch's own rows through validateIntent,
// validateEffectIntent and effectInvocationShape. The sketch's other laws are replayed in
// cmd/ailang-worldd/policylaw_drift_test.go.

func refIf(set bool) hashref.HashRef {
	if set {
		return hashref.SumSHA256([]byte("policylaw"))
	}
	return hashref.HashRef{}
}

func intentRefusalCode(tb testing.TB, id string, err error) string {
	tb.Helper()
	if err == nil {
		return ""
	}
	var mismatch *InvocationMismatchError
	var bad *InvalidRefError
	switch {
	case errors.As(err, &mismatch):
		switch {
		case mismatch.Field == "InvocationID" && mismatch.Want == "non-empty":
			return "empty"
		case mismatch.Field == "InvocationID" && mismatch.Want == "non-effect namespace":
			return "effect-namespace"
		case mismatch.Field == "InvocationID" && mismatch.Want == id:
			return "mismatch"
		}
	case errors.As(err, &bad):
		return "ref:" + bad.Field
	}
	tb.Fatalf("unmapped intent refusal: %v", err)
	return ""
}

func effectIntentRefusalCode(tb testing.TB, episodeID string, err error) string {
	tb.Helper()
	if err == nil {
		return ""
	}
	var mismatch *InvocationMismatchError
	var bad *InvalidRefError
	switch {
	case errors.As(err, &mismatch):
		switch {
		case mismatch.Field == "EpisodeID" && mismatch.Want == "non-empty":
			return "episode-empty"
		case mismatch.Field == "InvocationID":
			return "invocation-preset"
		case mismatch.Field == "EpisodeID" && mismatch.Want == episodeID:
			return "episode-mismatch"
		case mismatch.Field == "Ordinal":
			return "ordinal-preset"
		case mismatch.Field == "Effect":
			return "effect-empty"
		case mismatch.Field == "Scope":
			return "scope-empty"
		}
	case errors.As(err, &bad):
		return "ref:" + bad.Field
	}
	tb.Fatalf("unmapped effect intent refusal: %v", err)
	return ""
}

func TestJournalIntentPolicyLaws(t *testing.T) {
	all := sketchtest.Load(t, filepath.Join("..", "..", "design_docs", "sketches", "policylaw.ail"), "sketches/policylaw")
	laws := sketchtest.Pick(t, all, "intentRefusal", "effectIntentRefusal", "effectInvocationShape")
	n := sketchtest.Replay(t, laws, map[string]sketchtest.Mirror{
		"intentRefusal": func(tb testing.TB, a []any) any {
			id := sketchtest.Str(tb, a, 0)
			if sketchtest.Bool(tb, a, 2) != strings.HasPrefix(id, "effect:") {
				tb.Fatalf("row's isEffectId disagrees with its id %q", id)
			}
			v := JournalIntent{
				InvocationID: sketchtest.Str(tb, a, 1),
				WorldRef:     refIf(sketchtest.Bool(tb, a, 3)), EntryHash: refIf(sketchtest.Bool(tb, a, 4)),
				PrevEntryHash: refIf(sketchtest.Bool(tb, a, 5)), TransitionFn: refIf(sketchtest.Bool(tb, a, 6)),
				TransitionRef: refIf(sketchtest.Bool(tb, a, 7)), Interpreter: refIf(sketchtest.Bool(tb, a, 8)),
			}
			return intentRefusalCode(tb, id, validateIntent(id, v))
		},
		"effectIntentRefusal": func(tb testing.TB, a []any) any {
			episode := sketchtest.Str(tb, a, 0)
			v := EffectIntent{
				InvocationID: sketchtest.Str(tb, a, 1), EpisodeID: sketchtest.Str(tb, a, 2), Ordinal: sketchtest.Int(tb, a, 3),
				Effect: sketchtest.Str(tb, a, 4), Scope: sketchtest.Str(tb, a, 5), RequestRef: refIf(sketchtest.Bool(tb, a, 6)),
			}
			return effectIntentRefusalCode(tb, episode, validateEffectIntent(episode, v))
		},
		"effectInvocationShape": func(tb testing.TB, a []any) any {
			return effectInvocationShape(sketchtest.Str(tb, a, 0))
		},
	}, 30)
	t.Logf("evaluated %d journal intent rows", n)
}

// TestObservedHeadIsOptionalAndNeverInvalid pins why the sketch's intent law has no ObservedHead
// step: validateIntent skips a zero ObservedHead, and a non-zero hashref.HashRef can only come
// from a constructor that already validated it, so validateRef never refuses one.
func TestObservedHeadIsOptionalAndNeverInvalid(t *testing.T) {
	v := JournalIntent{InvocationID: "inv-1", WorldRef: refIf(true), EntryHash: refIf(true),
		PrevEntryHash: refIf(true), TransitionFn: refIf(true), TransitionRef: refIf(true), Interpreter: refIf(true)}
	for _, head := range []hashref.HashRef{{}, refIf(true)} {
		v.ObservedHead = head
		if err := validateIntent("inv-1", v); err != nil {
			t.Fatalf("ObservedHead %q refused: %v", head.String(), err)
		}
	}
}
