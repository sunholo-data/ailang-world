package why

import (
	"strings"
	"testing"

	"github.com/sunholo-data/ailang-world/host/broker"
)

func TestWhyMarksExecLongResult(t *testing.T) {
	delta, protected, visible := effectResultDetails(broker.EffectWorkspaceExecLong, []byte(`{
		"status":"finished","result":{"worktree_delta":{"basis":"git","total":1,"changes":[{"op":"created","path":"run.txt"}]},
		"protected":{"intact_before":true,"intact_after":true}}
	}`))
	if !visible || delta == nil || !strings.Contains(worktreeLine(delta), "run.txt") || len(protected) == 0 {
		t.Fatalf("terminal collect: delta=%+v, protected=%s, exec result=%t", delta, protected, visible)
	}
	for _, data := range []string{`{"status":"running"}`, `{"status":"abandoned","result":null}`, `{"ok":false,"refused":"no"}`} {
		if delta, protected, visible := effectResultDetails(broker.EffectWorkspaceExecLong, []byte(data)); visible || delta != nil || protected != nil {
			t.Fatalf("non-result collect %s was rendered as an exec result", data)
		}
	}
}
