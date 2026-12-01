package store

import (
	"testing"
)

func TestOperatorFinishPushStatus(t *testing.T) {
	const prefix = "local commit oid retained; PR confirmation req verified; "
	for _, tt := range []struct {
		name, phase, want string
		version           int64
	}{
		{"admitted", "reserved", prefix + "the push is admitted until the card expires", 1},
		{"dispatched", "reserved", prefix + "push dispatched; outcome unproven, checking the remote without another push", 2},
		{"observed-phase", "observed", prefix + "the push is admitted until the card expires", 2},
	} {
		t.Run(tt.name, func(t *testing.T) {
			j := OperatorFinishJournal{Commit: OperatorFinishLocalCommit{SHA: "oid"}, PushPhase: tt.phase, PushKey: OperatorStepKey{Version: tt.version}}
			if got := j.PushStatus("req", false, false); got != tt.want {
				t.Fatalf("push status = %q, want %q", got, tt.want)
			}
		})
	}
}
