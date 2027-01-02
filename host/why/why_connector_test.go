package why

import (
	"bytes"
	"encoding/json"
	"strings"
	"testing"

	"github.com/sunholo-data/ailang-world/host/connector"
)

func TestParseConnectorAuditAndFormatting(t *testing.T) {
	rec := connector.ProvenanceRecord{
		Schema:          connector.CallProvenanceSchema,
		Effect:          connector.EffectMcpCall,
		EpisodeID:       "ep-conn-why-1",
		Connector:       "github-read",
		ConnectorDigest: "sha256:" + strings.Repeat("a", 64),
		Tool:            "list_issues",
		Mode:            connector.ModeRead,
		RequestSHA256:   "sha256:" + strings.Repeat("1", 64),
		ResponseSHA256:  "sha256:" + strings.Repeat("2", 64),
		Response:        `{"secret_body_marker":"must-never-leak"}`,
		Truth:           connector.TruthClaimed,
		DurationMS:      14,
		Status:          "ok",
		Replayed:        true,
	}
	raw, err := json.Marshal(rec)
	if err != nil {
		t.Fatal(err)
	}

	audit := parseConnectorAudit(raw)
	if audit == nil {
		t.Fatal("parseConnectorAudit returned nil for valid record")
	}
	if audit.Connector != "github-read" || audit.Tool != "list_issues" || audit.Mode != "read" ||
		audit.Truth != "CLAIMED" || audit.Status != "ok" || audit.StatusBadge != "replayed" ||
		audit.DurationMS != 14 || !audit.Replayed {
		t.Fatalf("unexpected ConnectorAudit: %+v", audit)
	}

	// Ensure response body never leaks into serialized ConnectorAudit JSON or text line.
	outJSON, err := json.Marshal(audit)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(outJSON), "secret_body_marker") {
		t.Fatalf("ConnectorAudit JSON leaked response body: %s", outJSON)
	}

	line := connectorLine(audit)
	for _, want := range []string{"connector:", "github-read:list_issues (read)", "CLAIMED", "status ok", "14ms", "replayed"} {
		if !strings.Contains(line, want) {
			t.Fatalf("connectorLine = %q, want substring %q", line, want)
		}
	}

	// Text formatting via printChain includes the connector line.
	ch := Chain{
		Entry:     7,
		MatchedBy: "entry",
		Links: []Link{
			{Name: "effect", OK: true, Ref: "sha256:" + strings.Repeat("f", 64), Detail: "Mcp.Call", Connector: audit},
		},
	}
	var buf bytes.Buffer
	printChain(&buf, ch)
	if !strings.Contains(buf.String(), "connector: github-read:list_issues (read) · CLAIMED") {
		t.Fatalf("printChain missing connector line:\n%s", buf.String())
	}

	// Non-CLAIMED truth label must be rejected by the Z3-verified audit law.
	bad := rec
	bad.Truth = "VERIFIED"
	badRaw, _ := json.Marshal(bad)
	if got := parseConnectorAudit(badRaw); got != nil {
		t.Fatalf("expected nil for non-CLAIMED truth label, got %+v", got)
	}

	// Forbidden effect must be rejected.
	badEff := rec
	badEff.Effect = "Secret.Read"
	badEffRaw, _ := json.Marshal(badEff)
	if got := parseConnectorAudit(badEffRaw); got != nil {
		t.Fatalf("expected nil for non-Mcp.Call effect, got %+v", got)
	}
}
