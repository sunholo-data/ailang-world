package projection

import (
	"bytes"
	"encoding/json"
	"net/http"
	"strings"

	"github.com/sunholo-data/ailang-world/host/coordinator"
)

const mcpSSEMessagePrefix = "event: message\ndata: "

// attachMCPBudgetRemaining adds the calling session's post-call remaining
// grant budgets under "budget_remaining" to a JSON-object MCP tool reply
// without mutating committed store bytes or overwriting an existing key.
func attachMCPBudgetRemaining(output []byte, budget map[string]int64) json.RawMessage {
	if len(budget) == 0 || len(output) == 0 {
		return output
	}
	var obj map[string]json.RawMessage
	if err := json.Unmarshal(output, &obj); err != nil || obj == nil {
		return output
	}
	if _, exists := obj["budget_remaining"]; exists {
		return output
	}
	encoded, err := json.Marshal(budget)
	if err != nil {
		return output
	}
	obj["budget_remaining"] = encoded
	out, err := json.Marshal(obj)
	if err != nil {
		return output
	}
	return out
}

// wrapMCPIsError wraps the upstream mcphttp handler so refused or failed MCP
// tools/call results carry `"isError": true` per the MCP specification while
// preserving the structured refusal JSON in `content` and `structuredContent`.
// Non-refused responses (and non-tools/call traffic such as ping, initialize,
// tools/list, and JSON-RPC errors) are written through byte-for-byte unchanged.
func wrapMCPIsError(inner http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		rec := &mcpResponseRecorder{header: make(http.Header)}
		inner.ServeHTTP(rec, r)
		status := rec.status
		if status == 0 {
			status = http.StatusOK
		}
		out := rec.body.Bytes()
		changed := false
		if status == http.StatusOK {
			out, changed = rewriteMCPEnvelope(out)
		}
		dst := w.Header()
		for k, vv := range rec.header {
			dst[k] = append([]string(nil), vv...)
		}
		if changed {
			dst.Del("Content-Length")
		}
		w.WriteHeader(status)
		_, _ = w.Write(out)
	})
}

type mcpResponseRecorder struct {
	header http.Header
	status int
	body   bytes.Buffer
}

func (r *mcpResponseRecorder) Header() http.Header {
	return r.header
}

func (r *mcpResponseRecorder) WriteHeader(code int) {
	if r.status == 0 {
		r.status = code
	}
}

func (r *mcpResponseRecorder) Write(p []byte) (int, error) {
	if r.status == 0 {
		r.status = http.StatusOK
	}
	return r.body.Write(p)
}

func (r *mcpResponseRecorder) Flush() {}

func rewriteMCPEnvelope(raw []byte) ([]byte, bool) {
	if !bytes.Contains(raw, []byte(`"structuredContent"`)) {
		return raw, false
	}
	isSSE := false
	payload := raw
	if bytes.HasPrefix(raw, []byte(mcpSSEMessagePrefix)) {
		isSSE = true
		payload = raw[len(mcpSSEMessagePrefix):]
	}
	rewritten, changed := markMCPRefusalErrors(bytes.TrimSpace(payload))
	if !changed {
		return raw, false
	}
	if isSSE {
		out := make([]byte, 0, len(mcpSSEMessagePrefix)+len(rewritten)+2)
		out = append(out, mcpSSEMessagePrefix...)
		out = append(out, rewritten...)
		out = append(out, '\n', '\n')
		return out, true
	}
	return append(rewritten, '\n'), true
}

func markMCPRefusalErrors(payload []byte) ([]byte, bool) {
	if len(payload) == 0 {
		return payload, false
	}
	switch payload[0] {
	case '{':
		return markSingleMCPResponse(payload)
	case '[':
		var items []json.RawMessage
		if err := json.Unmarshal(payload, &items); err != nil {
			return payload, false
		}
		changed := false
		for i, item := range items {
			if updated, ok := markSingleMCPResponse(item); ok {
				items[i] = updated
				changed = true
			}
		}
		if !changed {
			return payload, false
		}
		out, err := json.Marshal(items)
		if err != nil {
			return payload, false
		}
		return out, true
	default:
		return payload, false
	}
}

func markSingleMCPResponse(raw []byte) ([]byte, bool) {
	var env map[string]json.RawMessage
	if err := json.Unmarshal(raw, &env); err != nil || env == nil {
		return raw, false
	}
	resRaw, ok := env["result"]
	if !ok || len(resRaw) == 0 {
		return raw, false
	}
	var res map[string]json.RawMessage
	if err := json.Unmarshal(resRaw, &res); err != nil || res == nil {
		return raw, false
	}
	scRaw, ok := res["structuredContent"]
	if !ok || len(scRaw) == 0 {
		return raw, false
	}
	if !isMCPToolRefusal(scRaw) {
		return raw, false
	}
	res["isError"] = json.RawMessage("true")
	updatedRes, err := json.Marshal(res)
	if err != nil {
		return raw, false
	}
	env["result"] = updatedRes
	updatedEnv, err := json.Marshal(env)
	if err != nil {
		return raw, false
	}
	return updatedEnv, true
}

// isMCPToolRefusal reports whether a tools/call structuredContent payload
// represents a refusal or effect failure (plan refusal, handler ok:false
// refusal, or denied/failed effect in the world block).
func isMCPToolRefusal(raw []byte) bool {
	var body struct {
		OK      *bool  `json:"ok"`
		Refused string `json:"refused"`
		World   *struct {
			Effects []struct {
				Status string `json:"status"`
			} `json:"effects"`
		} `json:"world"`
	}
	if json.Unmarshal(raw, &body) != nil {
		return false
	}
	if body.OK != nil && !*body.OK {
		return true
	}
	if strings.TrimSpace(body.Refused) != "" {
		return true
	}
	if body.World != nil {
		for _, e := range body.World.Effects {
			if e.Status == coordinator.StatusDenied || e.Status == coordinator.StatusFailed {
				return true
			}
		}
	}
	return false
}
