package broker

import (
	"context"
	"encoding/json"
	"strings"
	"testing"
)

type countingExecLong struct {
	starts, collects int
	lastStart        ExecLongStartRequest
	episode, id      string
	wait             int
	cancel           bool
	failure          error
}

func (m *countingExecLong) Start(_ context.Context, req ExecLongStartRequest) (*ExecLongStartResponse, error) {
	m.starts++
	m.lastStart = req
	return &ExecLongStartResponse{RunID: "start-result"}, m.failure
}
func (m *countingExecLong) Collect(_ context.Context, episode, id string, wait int, cancel bool) (*ExecLongCollectResponse, error) {
	m.collects++
	m.episode, m.id, m.wait, m.cancel = episode, id, wait, cancel
	return &ExecLongCollectResponse{RunID: "collect-result"}, m.failure
}

func expectExecLongRefusal(t *testing.T, data []byte, err error, why string, m *countingExecLong, starts, collects int) {
	t.Helper()
	var response struct {
		OK      *bool
		Refused string
	}
	if err != nil || json.Unmarshal(data, &response) != nil || response.OK == nil || *response.OK ||
		!strings.Contains(response.Refused, why) || m.starts != starts || m.collects != collects {
		t.Fatalf("refusal %q, err=%v, starts=%d, collects=%d, want %q and (%d, %d)",
			data, err, m.starts, m.collects, why, starts, collects)
	}
}

func TestExecLongHandlerDispatch(t *testing.T) {
	for _, test := range []struct {
		name, payload, want string
		cost                int64
		starts, collects    int
	}{
		{"start", `{"op":"start","command":"compile","args":["x"]}`, "start-result", 1, 1, 0},
		{"collect", `{"op":"collect","run_id":"owned","wait_ms":8000,"cancel":true}`, "collect-result", 0, 0, 1},
		{"free-start", `{"op":"start","command":"compile"}`, "start requires effect cost 1", 0, 0, 0},
		{"paid-collect", `{"op":"collect","run_id":"owned"}`, "collect requires effect cost 0", 1, 0, 0},
	} {
		t.Run(test.name, func(t *testing.T) {
			m := &countingExecLong{}
			h := &ExecLongHandler{manager: m, exec: &ExecHandler{episode: "ep"}}
			data, err := h.Execute(t.Context(), EffectRequest{Effect: EffectWorkspaceExecLong, Scope: WorkspaceScope, Cost: test.cost}, []byte(test.payload))
			if test.starts+test.collects == 0 {
				expectExecLongRefusal(t, data, err, test.want, m, 0, 0)
				return
			}
			if err != nil || !strings.Contains(string(data), test.want) || m.starts != test.starts || m.collects != test.collects {
				t.Fatalf("dispatch = %s, %v, starts=%d collects=%d", data, err, m.starts, m.collects)
			}
			if m.starts != 0 && (m.lastStart.Episode != "ep" || m.lastStart.Command != "compile" ||
				len(m.lastStart.Args) != 1 || m.lastStart.Args[0] != "x") {
				t.Fatalf("start forwarded %+v", m.lastStart)
			}
			if m.collects != 0 && (m.episode != "ep" || m.id != "owned" || m.wait != 8000 || !m.cancel) {
				t.Fatalf("collect forwarded %+v", m)
			}
		})
	}
}
