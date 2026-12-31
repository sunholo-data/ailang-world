package why

import (
	"encoding/json"
	"fmt"
	"strings"

	"github.com/sunholo-data/ailang-world/host/egressproxy"
)

// EgressAudit is the safe, post-redaction provenance summary attached to a
// `why` Link for a Net.Proxy egress call (Row 294 M3). It carries the target
// host, method/path, opaque secret handle name (never secret bytes), budget
// debit/remaining, redaction count/badge, and replay status.
type EgressAudit struct {
	Handle          string `json:"handle"`
	Host            string `json:"host"`
	Method          string `json:"method"`
	Path            string `json:"path"`
	StatusCode      int    `json:"status_code"`
	BudgetBefore    *int64 `json:"budget_before,omitempty"`
	BudgetAfter     *int64 `json:"budget_after,omitempty"`
	BudgetRemaining int    `json:"budget_remaining"`
	RedactionCount  int    `json:"redaction_count"`
	RedactionBadge  string `json:"redaction_badge"`
	Replayed        bool   `json:"replayed,omitempty"`
	Refusal         string `json:"refusal,omitempty"`
	RequestDigest   string `json:"request_digest,omitempty"`
	ResponseDigest  string `json:"response_digest,omitempty"`
}

// parseEgressAudit decodes a world/egress-proxy-record/v1 payload (either
// top-level or nested under an "egress" key) and validates it against the
// Z3-verified egress audit law. Never reads or retains response bodies or
// credential material.
func parseEgressAudit(payload []byte, budgetBefore, budgetAfter *int64) *EgressAudit {
	if len(payload) == 0 {
		return nil
	}
	var rec egressproxy.EffectRecord
	if err := json.Unmarshal(payload, &rec); err != nil {
		return nil
	}
	if rec.Schema == "" {
		var wrap struct {
			Egress *egressproxy.EffectRecord `json:"egress"`
		}
		if err := json.Unmarshal(payload, &wrap); err != nil || wrap.Egress == nil {
			return nil
		}
		rec = *wrap.Egress
	}
	if egressproxy.ValidateAuditRecord(rec) != "allow" {
		return nil
	}
	audit := &EgressAudit{
		Handle:          rec.Handle,
		Host:            rec.Host,
		Method:          rec.Method,
		Path:            rec.Path,
		StatusCode:      rec.StatusCode,
		BudgetRemaining: rec.BudgetRemaining,
		RedactionCount:  rec.RedactionCount,
		RedactionBadge:  egressproxy.AuditRedactionBadge(rec),
		Replayed:        rec.Replayed,
		Refusal:         rec.Refusal,
		RequestDigest:   rec.RequestDigest,
		ResponseDigest:  rec.ResponseDigest,
	}
	if budgetBefore != nil {
		v := *budgetBefore
		audit.BudgetBefore = &v
	}
	if budgetAfter != nil {
		v := *budgetAfter
		audit.BudgetAfter = &v
	}
	return audit
}

// egressLine formats an EgressAudit for `ailang-worldd why` text output.
func egressLine(e *EgressAudit) string {
	var parts []string
	parts = append(parts, fmt.Sprintf("%s %s%s", e.Method, e.Host, e.Path))
	parts = append(parts, fmt.Sprintf("handle %s%s", egressproxy.SecretHandlePrefix, e.Handle))
	parts = append(parts, fmt.Sprintf("status %d", e.StatusCode))
	if e.BudgetBefore != nil && e.BudgetAfter != nil {
		parts = append(parts, fmt.Sprintf("budget %d→%d (%d left)", *e.BudgetBefore, *e.BudgetAfter, e.BudgetRemaining))
	} else {
		parts = append(parts, fmt.Sprintf("budget %d left", e.BudgetRemaining))
	}
	if e.RedactionCount > 0 {
		parts = append(parts, fmt.Sprintf("redacted %d", e.RedactionCount))
	} else {
		parts = append(parts, "clean (0 redacted)")
	}
	if e.Replayed {
		parts = append(parts, "replayed")
	}
	if e.Refusal != "" {
		parts = append(parts, "refused "+e.Refusal)
	}
	return "egress: " + strings.Join(parts, " · ")
}
