package broker

import (
	"context"
	"encoding/json"
	"errors"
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

func TestExecLongHandlerRefusesUnknownKeysAndOps(t *testing.T) {
	for _, test := range []struct {
		payload, why string
		cost         int64
	}{
		{`{"op":"start","command":"quick","cwd":"/"}`, "unknown payload key", 1},
		{`{"op":"poll"}`, "op must be start or collect", 0},
		{`{}`, "op must be start or collect", 0},
		{`{"op":"collect","run_id":"x","op":"start"}`, "duplicate payload key", 0},
		{`{"op":"collect","run_id":"x"} {}`, "trailing data", 0},
		{`{"op":"collect","run_id":"x","wait_ms":8001}`, "wait_ms must be an integer", 0},
		{`{"op":"collect","run_id":"x","wait_ms":null}`, "wait_ms must be an integer", 0},
		{`{"op":"collect","run_id":"x","cancel":null}`, "cancel must be a boolean", 0},
		{`{"op":"collect","run_id":"x","command":"quick"}`, "unknown payload key", 0},
	} {
		m := &countingExecLong{}
		h := &ExecLongHandler{manager: m, exec: &ExecHandler{episode: "ep"}}
		data, err := h.Execute(t.Context(), EffectRequest{Effect: EffectWorkspaceExecLong, Scope: WorkspaceScope, Cost: test.cost}, []byte(test.payload))
		expectExecLongRefusal(t, data, err, test.why, m, 0, 0)
	}
}

func TestExecLongHandlerMisroutedEffect(t *testing.T) {
	m := &countingExecLong{}
	h := &ExecLongHandler{manager: m, exec: &ExecHandler{episode: "ep"}}
	for _, req := range []EffectRequest{
		{Effect: EffectWorkspaceExec, Scope: WorkspaceScope, Cost: 1},
		{Effect: EffectWorkspaceExecLong, Scope: "episode", Cost: 1},
	} {
		data, err := h.Execute(t.Context(), req, []byte(`{"op":"start","command":"quick"}`))
		var failure *HandlerFailure
		if data != nil || !errors.As(err, &failure) || failure.Class != FailExecMisrouted || m.starts+m.collects != 0 {
			t.Fatalf("misrouted result=%s, err=%v, calls=%+v", data, err, m)
		}
	}
}

func TestExecLongHandlerRefusalWire(t *testing.T) {
	req := EffectRequest{Effect: EffectWorkspaceExecLong, Scope: WorkspaceScope}
	m := &countingExecLong{failure: &ExecLongRefusalError{Code: ExecLongRefusalOwnership, Why: "belongs to another episode"}}
	h := &ExecLongHandler{manager: m, exec: &ExecHandler{episode: "ep"}}
	data, err := h.Execute(t.Context(), req, []byte(`{"op":"collect","run_id":"foreign"}`))
	expectExecLongRefusal(t, data, err, "belongs to another episode", m, 0, 1)
	data, err = (ExecLongUnconfiguredHandler{}).Execute(t.Context(), req, nil)
	expectExecLongRefusal(t, data, err, NoExecProfileRefusal, m, 0, 1)
}
