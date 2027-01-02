package why

import (
	"encoding/json"
	"fmt"
	"strings"

	"github.com/sunholo-data/ailang-world/host/connector"
)

// ConnectorAudit is the safe, post-redaction provenance summary attached to a
// `why` Link for an Mcp.Call connector invocation (Row 277 M3). It carries
// connector identity, tool, mode, the CLAIMED truth label, status/replay
// badges, duration, and canonical request/response digests (never raw response
// bodies or credential material).
type ConnectorAudit struct {
	Connector       string `json:"connector"`
	ConnectorDigest string `json:"connector_sha256,omitempty"`
	Tool            string `json:"tool"`
	Mode            string `json:"mode"`
	Truth           string `json:"truth"`
	Status          string `json:"status"`
	StatusBadge     string `json:"status_badge"`
	DurationMS      int64  `json:"duration_ms"`
	Replayed        bool   `json:"replayed,omitempty"`
	Refusal         string `json:"refusal,omitempty"`
	RequestDigest   string `json:"request_sha256,omitempty"`
	ResponseDigest  string `json:"response_sha256,omitempty"`
}

// parseConnectorAudit decodes a world/connector-call/v1 payload (either
// top-level or nested under a "connector" key) and validates it against the
// Z3-verified connector audit law. Never retains response bodies or secrets.
func parseConnectorAudit(payload []byte) *ConnectorAudit {
	if len(payload) == 0 {
		return nil
	}
	var rec connector.ProvenanceRecord
	if err := json.Unmarshal(payload, &rec); err != nil {
		return nil
	}
	if rec.Schema == "" {
		var wrap struct {
			Connector *connector.ProvenanceRecord `json:"connector"`
		}
		if err := json.Unmarshal(payload, &wrap); err != nil || wrap.Connector == nil {
			return nil
		}
		rec = *wrap.Connector
	}
	if connector.ValidateAuditRecord(rec) != "allow" {
		return nil
	}
	status := rec.Status
	if status == "" {
		if rec.Refusal != "" {
			status = "refused"
		} else if rec.Mode == connector.ModeDraft || rec.Draft != nil {
			status = "draft"
		} else {
			status = "ok"
		}
	}
	return &ConnectorAudit{
		Connector:       rec.Connector,
		ConnectorDigest: rec.ConnectorDigest,
		Tool:            rec.Tool,
		Mode:            rec.Mode,
		Truth:           rec.Truth,
		Status:          status,
		StatusBadge:     connector.StatusBadge(rec),
		DurationMS:      rec.DurationMS,
		Replayed:        rec.Replayed,
		Refusal:         rec.Refusal,
		RequestDigest:   rec.RequestSHA256,
		ResponseDigest:  rec.ResponseSHA256,
	}
}

// connectorLine formats a ConnectorAudit for `ailang-worldd why` text output.
func connectorLine(c *ConnectorAudit) string {
	var parts []string
	parts = append(parts, fmt.Sprintf("%s:%s (%s)", c.Connector, c.Tool, c.Mode))
	parts = append(parts, c.Truth)
	parts = append(parts, fmt.Sprintf("status %s", c.Status))
	parts = append(parts, fmt.Sprintf("%dms", c.DurationMS))
	if c.Replayed {
		parts = append(parts, "replayed")
	}
	if c.Refusal != "" {
		parts = append(parts, "refused "+c.Refusal)
	}
	return "connector: " + strings.Join(parts, " · ")
}
