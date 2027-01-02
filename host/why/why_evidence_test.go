package why

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"strings"
	"testing"
)

func TestParseFinishEvidenceDigest(t *testing.T) {
	sum := sha256.Sum256([]byte("manifest"))
	valid := "sha256:" + hex.EncodeToString(sum[:])

	raw, _ := json.Marshal(map[string]any{
		"episode":         "ep-1",
		"outcome":         "done",
		"evidence_digest": valid,
	})
	if got := parseFinishEvidenceDigest(raw); got != valid {
		t.Fatalf("parseFinishEvidenceDigest(valid) = %q, want %q", got, valid)
	}

	for _, bad := range []string{
		`{}`,
		`{"evidence_digest":"sha256:short"}`,
		`{"evidence_digest":"md5:` + hex.EncodeToString(sum[:]) + `"}`,
		`not json`,
	} {
		if got := parseFinishEvidenceDigest([]byte(bad)); got != "" {
			t.Fatalf("parseFinishEvidenceDigest(%s) = %q, want empty", bad, got)
		}
	}
}

func TestWriteTextIncludesEvidenceDigest(t *testing.T) {
	sum := sha256.Sum256([]byte("manifest"))
	valid := "sha256:" + hex.EncodeToString(sum[:])

	ch := Chain{
		Entry:     1,
		MatchedBy: "entry",
		Links: []Link{
			{
				Name:           "object",
				OK:             true,
				Ref:            "sha256:1111",
				Detail:         episodeFinishSchema + ", 128 bytes",
				EvidenceDigest: valid,
			},
		},
	}
	var buf bytes.Buffer
	printChain(&buf, ch)
	if !strings.Contains(buf.String(), "evidence digest: "+valid+"\n") {
		t.Fatalf("printChain missing evidence digest line:\n%s", buf.String())
	}
}
