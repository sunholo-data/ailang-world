package schedule

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/sunholo-data/ailang-world/host/sketchtest"
)

func TestScheduleBlockSketchDrift(t *testing.T) {
	rows := sketchtest.Load(t, "../../design_docs/sketches/scheduleblock.ail", "sketches/scheduleblock")
	for name, want := range map[string]int{"scheduleOverdue": 5, "blockChanged": 5, "agentLaunchAdmitted": 10} {
		if len(rows[name]) != want {
			t.Fatalf("%s: want %d rows, got %d", name, want, len(rows[name]))
		}
	}
	if n := sketchtest.Replay(t, rows, map[string]sketchtest.Mirror{
		"scheduleOverdue": func(tb testing.TB, a []any) any {
			return ScheduleOverdue(sketchtest.Int(tb, a, 0), sketchtest.Int(tb, a, 1))
		},
		"blockChanged": func(tb testing.TB, a []any) any {
			return BlockChanged(sketchtest.Str(tb, a, 0), sketchtest.Str(tb, a, 1), sketchtest.Str(tb, a, 2), sketchtest.Str(tb, a, 3))
		},
		"agentLaunchAdmitted": func(tb testing.TB, a []any) any {
			return AgentLaunchAdmitted(sketchtest.Str(tb, a, 0), sketchtest.Str(tb, a, 1))
		},
	}, 20); n != 20 {
		t.Fatalf("want 20 rows, got %d", n)
	}
}

func TestSetBlockedCooldownDetailIsStable(t *testing.T) {
	st, err := Open(filepath.Join(t.TempDir(), "schedules.json"))
	requireStoreOK(t, err)
	now := time.Unix(100, 0)
	_, err = st.Upsert(testSpec("s"), now)
	requireStoreOK(t, err)
	var previous os.FileInfo
	for i, want := range []BlockState{{"cooldown", "200", 100}, {"cooldown", "200", 100}, {"cooldown", "300", 102}, {}, {}} {
		before, err := os.Open(st.Path())
		requireStoreOK(t, err)
		previous, err = before.Stat()
		requireStoreOK(t, err)
		changed, err := st.SetBlocked("s", want.Kind, want.Detail, now.Add(time.Duration(i)*time.Second))
		requireStoreOK(t, err)
		info, err := os.Stat(st.Path())
		requireStoreOK(t, err)
		requireStoreOK(t, before.Close())
		rec, _ := st.Get("s")
		wantChanged := i == 0 || i == 2 || i == 3
		if changed != wantChanged || os.SameFile(previous, info) == wantChanged || rec.Blocked != want || rec.UpdatedAtUnix != 100 {
			t.Fatalf("step %d: changed=%v block=%+v updated=%d", i, changed, rec.Blocked, rec.UpdatedAtUnix)
		}
	}
	requireStoreOK(t, st.RecordFinish("s", "", false, 0, "failure", now))
	for i := 0; i < 2; i++ {
		at := now.Add(time.Duration(i) * time.Second)
		due, ref := st.EvaluateDue("s", "", false, at)
		if due || ref.Kind != "cooldown" || ref.Detail != "1900" {
			t.Fatalf("cooldown refusal: due=%v ref=%+v", due, ref)
		}
		changed, err := st.SetBlocked("s", ref.Kind, ref.Detail, at)
		requireStoreOK(t, err)
		if changed != (i == 0) {
			t.Fatalf("cooldown tick %d: changed=%v", i, changed)
		}
	}

}
