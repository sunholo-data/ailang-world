package why

import (
	"bytes"
	"encoding/json"

	"github.com/sunholo-data/ailang-world/host/broker"
)

// EffectRequestV1 has a length-prefixed textual header followed by the
// canonical JSON payload. Workspace.ExecLong and its worktree scope contain
// no opening brace, and the remaining fields in the header are integers.
func execLongCollectID(raw []byte) string {
	var request struct {
		Op string `json:"op"`
		ID string `json:"run_id"`
	}
	if at := bytes.IndexByte(raw, '{'); at >= 0 &&
		json.Unmarshal(raw[at:], &request) == nil && request.Op == "collect" {
		return request.ID
	}
	return ""
}

// Look backwards from the collect so later invocations cannot supply its
// start. Each candidate must resolve to the checked, successful start result
// in the same episode. The scan shares the walk's budget.
func (r Reader) execLongStart(before int64, episode, runID string, scan int) (Entry, bool) {
	var start Entry
	_, err := r.ScanEntries(0, before-1, true, scan, func(e Entry, rec *Record) (bool, error) {
		if rec == nil || rec.EpisodeID != episode || rec.SkillID != "workspace-exec-start" ||
			Sum(rec.payload) != e.TransitionRef || len(rec.Effects) != 1 {
			return false, nil
		}
		obj, ok, _ := r.CheckedObject(rec.Effects[0], broker.EffectRecordV1)
		effect, decodeErr := broker.DecodeRecord(obj.Payload)
		if !ok || decodeErr != nil || !broker.RecordConsistent(effect) || !effect.Allowed || effect.Failed ||
			effect.Effect != broker.EffectWorkspaceExecLong || effect.Scope != broker.WorkspaceScope || effect.Cost != 1 {
			return false, nil
		}
		obj, ok, _ = r.CheckedObject(effect.ResultRef.String(), broker.EffectResultV1)
		var output broker.ExecLongStartResponse
		if !ok || json.Unmarshal(obj.Payload, &output) != nil || output.RunID != runID || output.Status != broker.ExecLongStatusRunning {
			return false, nil
		}
		start = e
		return true, nil
	})
	return start, err == nil && start.EntryHash != ""
}
