package coordinator

import (
	"path/filepath"
	"testing"

	"github.com/sunholo-data/ailang-world/host/hashref"
	"github.com/sunholo-data/ailang-world/host/sketchtest"
	"github.com/sunholo-data/ailang-world/host/store"
	"github.com/sunholo-data/ailang-world/host/transitionreg"
)

// TestPlanCommitFollowsApplyRevision binds planCommit to the kernel law it
// transcribes (row 275 S2, D4): world/transitions.ail applyRevision. It READS
// the law's inline rows and replays each through planCommit, so a changed
// revision step, a state root taken from anywhere but the transition's output,
// or a log head that is not the entry this plan appends, reds here, and so
// does a changed row in the kernel.
//
// applyRevision takes the next log head as an argument; planCommit computes it
// (the appended entry's hash). The mirror therefore checks that planCommit's
// next log head IS the entry it appends, and then reports the row's argument
// in that place; any other log head is reported as itself and fails the row.
func TestPlanCommitFollowsApplyRevision(t *testing.T) {
	laws := sketchtest.Load(t, filepath.Join("..", "..", "world", "transitions.ail"), "world/transitions")
	n := sketchtest.Replay(t, sketchtest.Pick(t, laws, "applyRevision"), map[string]sketchtest.Mirror{
		"applyRevision": func(tb testing.TB, a []any) any {
			w := sketchtest.Rec(tb, a, 0)
			out := sketchRef(tb, sketchtest.Rec(tb, a, 1))
			before := store.World{
				Revision:  sketchtest.Field[int64](tb, w, "revision"),
				StateRoot: sketchRef(tb, w["stateRoot"].(map[string]any)),
				LogHead:   sketchRef(tb, w["logHead"].(map[string]any)),
			}
			before.Ref = worldRef(before)
			d := transitionreg.Descriptor{ID: "law", TransitionFn: hashref.SumSHA256([]byte("fn")),
				Interpreter: hashref.SumSHA256([]byte("interp")), SemanticsEpoch: 1}
			rec := store.Object{Hash: hashref.SumSHA256([]byte("record"))}
			p := planCommit(before, "law-test", "inv-1", d, nil, rec, store.Object{Hash: out}, 7)
			next := p.Commit.NextWorld
			logHead := refRecord(next.LogHead)
			if next.LogHead == p.Commit.Entry.EntryHash {
				logHead = sketchtest.Rec(tb, a, 2)
			}
			return map[string]any{"revision": next.Revision, "stateRoot": refRecord(next.StateRoot), "logHead": logHead}
		},
	}, 2)
	t.Logf("replayed %d applyRevision rows through planCommit", n)
}

func sketchRef(tb testing.TB, r map[string]any) hashref.HashRef {
	tb.Helper()
	h, err := hashref.New(sketchtest.Field[string](tb, r, "algo"), sketchtest.Field[string](tb, r, "digest"))
	if err != nil {
		tb.Fatalf("sketch HashRef %v: %v", r, err)
	}
	return h
}

func refRecord(h hashref.HashRef) map[string]any {
	return map[string]any{"algo": h.Algo(), "digest": h.Digest()}
}
