package why

import (
	"context"
	"encoding/json"
	"fmt"
	"github.com/sunholo-data/ailang-world/host/coordinator"
	"github.com/sunholo-data/ailang-world/host/hashref"
	"net/url"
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

func TestWhyExecLongStartJoinsByRunIDAndEpisode(t *testing.T) {
	const id = "0123456789abcdef0123456789abcdef"
	if got := execLongCollectID([]byte(`18:Workspace.ExecLong8:worktree0:120:{"op":"collect","run_id":"` + id + `","wait_ms":8000}`)); got != id {
		t.Fatalf("collect request join key: %q, want %q", got, id)
	}
	for _, request := range []string{`{"op":"start","run_id":"` + id + `"}`, `{}`, "not JSON"} {
		if got := execLongCollectID([]byte(request)); got != "" {
			t.Fatalf("non-collect request joined: %q", request)
		}
	}
	objects := map[string]Object{}
	object := func(semantic string, payload []byte) string {
		hash := Sum(payload)
		objects[hash] = Object{Hash: hash, SemanticID: semantic, Payload: payload}
		return hash
	}
	makeStart := func(index int64, episode, runID, status string) Entry {
		result, _ := json.Marshal(broker.ExecLongStartResponse{RunID: runID, Status: status})
		resultRef := object(broker.EffectResultV1, result)
		fx := broker.EffectRecord{Effect: broker.EffectWorkspaceExecLong, Scope: broker.WorkspaceScope,
			Cost: 1, BudgetBefore: 1, BudgetAfter: 0, Allowed: true, RequestRef: hashref.SumSHA256([]byte("fixture")), ResultRef: hashref.MustParse(resultRef)}
		record, _ := json.Marshal(Record{InvocationID: fmt.Sprintf("test-%d", index), EpisodeID: episode,
			SkillID: "workspace-exec-start", Effects: []string{object(broker.EffectRecordV1, broker.EncodeRecord(fx))}})
		return Entry{Header: Header{EntryIndex: index}, EntryHash: fmt.Sprintf("entry-%d", index),
			TransitionRef: object(coordinator.RecordV2, record)}
	}
	entries := []Entry{
		makeStart(0, "ours", id, "running"),
		makeStart(1, "ours", strings.Repeat("f", 32), "running"),
		makeStart(2, "other", id, "running"),
		makeStart(3, "ours", id, "finished"),
	}
	r := Reader{Ctx: t.Context(), Get: func(_ context.Context, path string) (int, []byte, error) {
		if strings.HasPrefix(path, "/v1/log?") {
			out, err := json.Marshal(map[string]any{"items": entries})
			return statusOK, out, err
		}
		ref, _ := url.PathUnescape(strings.TrimSuffix(strings.TrimPrefix(path, "/v1/objects/"), "?payload=true"))
		if obj, ok := objects[ref]; ok {
			out, err := json.Marshal(obj)
			return statusOK, out, err
		}
		return statusNotFound, nil, nil
	}}
	if got, ok := r.execLongStart(4, "ours", id, 4); !ok || got.EntryHash != entries[0].EntryHash {
		t.Fatalf("start join: got %+v %t, want %s", got, ok, entries[0].EntryHash)
	}
	if got, ok := r.execLongStart(4, "ours", id, 3); ok || got.EntryHash != "" {
		t.Fatalf("start join exceeded scan budget: %+v", got)
	}
}
