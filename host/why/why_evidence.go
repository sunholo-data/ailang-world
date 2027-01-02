package why

import (
	"encoding/json"

	"github.com/sunholo-data/ailang-world/host/approval"
)

const episodeFinishSchema = "world/episode-finish/v1"

// parseFinishEvidenceDigest extracts and validates an optional evidence_digest
// recorded on a world/episode-finish/v1 payload (Row 295 M2).
func parseFinishEvidenceDigest(payload []byte) string {
	if len(payload) == 0 {
		return ""
	}
	var rec struct {
		EvidenceDigest string `json:"evidence_digest"`
	}
	if err := json.Unmarshal(payload, &rec); err != nil {
		return ""
	}
	if !approval.EvidenceDigestOk(rec.EvidenceDigest) {
		return ""
	}
	return rec.EvidenceDigest
}
