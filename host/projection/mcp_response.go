package projection

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"strings"
	"sync"

	"github.com/sunholo-data/ailang-world/host/coordinator"
)

const mcpSSEMessagePrefix = "event: message\ndata: "

type mcpBudgetContextKey struct{}

type mcpBudgetRecorder struct {
	mu      sync.Mutex
	budgets []map[string]int64
}

func recordMCPBudget(ctx context.Context, budget map[string]int64) {
	rec, ok := ctx.Value(mcpBudgetContextKey{}).(*mcpBudgetRecorder)
	if !ok || rec == nil {
		return
	}
	rec.mu.Lock()
	rec.budgets = append(rec.budgets, budget)
	rec.mu.Unlock()
}

func (r *mcpBudgetRecorder) next() map[string]int64 {
	if r == nil {
		return nil
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	if len(r.budgets) == 0 {
		return nil
	}
	b := r.budgets[0]
	r.budgets = r.budgets[1:]
	return b
}

// wrapMCPIsError wraps the upstream mcphttp handler so:
//   - refused or failed MCP tools/call results carry `"isError": true` per the MCP spec;
//   - post-call remaining grant budgets are attached under `result._meta.budget_remaining`
//     (leaving `content` and `structuredContent` byte-identical to committed store output).
// Non-tools/call traffic (ping, initialize, tools/list, JSON-RPC errors) passes through unchanged.
func wrapMCPIsError(inner http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		budgets := &mcpBudgetRecorder{}
		rec := &mcpResponseRecorder{header: make(http.Header)}
		inner.ServeHTTP(rec, r.WithContext(context.WithValue(r.Context(), mcpBudgetContextKey{}, budgets)))
		status := rec.status
		if status == 0 {
			status = http.StatusOK
		}
		out := rec.body.Bytes()
		changed := false
		if status == http.StatusOK {
			out, changed = rewriteMCPEnvelope(out, budgets)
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

func rewriteMCPEnvelope(raw []byte, budgets *mcpBudgetRecorder) ([]byte, bool) {
	if !bytes.Contains(raw, []byte(`"structuredContent"`)) {
		return raw, false
	}
	isSSE := false
	payload := raw
	if bytes.HasPrefix(raw, []byte(mcpSSEMessagePrefix)) {
		isSSE = true
		payload = raw[len(mcpSSEMessagePrefix):]
	}
	rewritten, changed := markMCPRefusalErrors(bytes.TrimSpace(payload), budgets)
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

func markMCPRefusalErrors(payload []byte, budgets *mcpBudgetRecorder) ([]byte, bool) {
	if len(payload) == 0 {
		return payload, false
	}
	switch payload[0] {
	case '{':
		return markSingleMCPResponse(payload, budgets)
	case '[':
		var items []json.RawMessage
		if err := json.Unmarshal(payload, &items); err != nil {
			return payload, false
		}
		changed := false
		for i, item := range items {
			if updated, ok := markSingleMCPResponse(item, budgets); ok {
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

func markSingleMCPResponse(raw []byte, budgets *mcpBudgetRecorder) ([]byte, bool) {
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
	changed := false
	if imgContent, cleanedSC, ok := extractMCPImageContent(scRaw); ok {
		res["structuredContent"] = cleanedSC
		scRaw = cleanedSC
		contentBlocks := []map[string]any{
			{
				"type":     "image",
				"data":     imgContent.Data,
				"mimeType": imgContent.MimeType,
			},
			{
				"type": "text",
				"text": string(cleanedSC),
			},
		}
		if encodedContent, err := json.Marshal(contentBlocks); err == nil {
			res["content"] = encodedContent
		}
		changed = true
	}
	if isMCPToolRefusal(scRaw) {
		res["isError"] = json.RawMessage("true")
		changed = true
	}
	if budget := budgets.next(); len(budget) > 0 {
		var meta map[string]json.RawMessage
		if existing, ok := res["_meta"]; ok && len(existing) > 0 {
			_ = json.Unmarshal(existing, &meta)
		}
		if meta == nil {
			meta = map[string]json.RawMessage{}
		}
		if encoded, err := json.Marshal(budget); err == nil {
			meta["budget_remaining"] = encoded
			if metaRaw, err := json.Marshal(meta); err == nil {
				res["_meta"] = metaRaw
				changed = true
			}
		}
	}
	if !changed {
		return raw, false
	}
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

const mcpImageContentField = "world_image_content"

type mcpImageContentPayload struct {
	Data     string `json:"data"`
	MimeType string `json:"mimeType"`
}

// extractMCPImageContent detects the internal `world_image_content` envelope
// marker emitted by native image-reading tools, extracts the image payload, and
// returns a cleaned structuredContent JSON object with the marker removed.
func extractMCPImageContent(scRaw []byte) (mcpImageContentPayload, json.RawMessage, bool) {
	if !bytes.Contains(scRaw, []byte(`"`+mcpImageContentField+`"`)) {
		return mcpImageContentPayload{}, nil, false
	}
	var fields map[string]json.RawMessage
	if err := json.Unmarshal(scRaw, &fields); err != nil || fields == nil {
		return mcpImageContentPayload{}, nil, false
	}
	imgRaw, ok := fields[mcpImageContentField]
	if !ok || len(imgRaw) == 0 {
		return mcpImageContentPayload{}, nil, false
	}
	var img mcpImageContentPayload
	if err := json.Unmarshal(imgRaw, &img); err != nil || img.Data == "" || img.MimeType == "" {
		return mcpImageContentPayload{}, nil, false
	}
	delete(fields, mcpImageContentField)
	cleaned, err := json.Marshal(fields)
	if err != nil {
		return mcpImageContentPayload{}, nil, false
	}
	return img, cleaned, true
}
