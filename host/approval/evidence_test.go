package approval_test

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"strings"
	"testing"

	"github.com/sunholo-data/ailang-world/host/approval"
)

func sha256Of(s string) string {
	sum := sha256.Sum256([]byte(s))
	return "sha256:" + hex.EncodeToString(sum[:])
}

func TestApprovalEvidenceBuildValidateAndDeterminism(t *testing.T) {
	itemA2UI := approval.ApprovalEvidenceItem{
		Kind:     "a2ui",
		ID:       "ev-view-1",
		Title:    "Review Brief",
		Source:   "/surface/episode-views.json?episode=w1",
		Digest:   sha256Of("view-payload"),
		Verified: true,
	}
	itemImg := approval.ApprovalEvidenceItem{
		Kind:     "image",
		ID:       "ev-img-1",
		Title:    "screenshot.png",
		Path:     "out/screenshot.png",
		Mime:     "image/png",
		Source:   "/surface/blob?path=out/screenshot.png",
		Digest:   sha256Of("png-bytes"),
		Verified: true,
	}
	itemChk := approval.ApprovalEvidenceItem{
		Kind:         "check",
		ID:           "ev-chk-1",
		Title:        "go test ./host/approval/...",
		Status:       "pass",
		EffectRecord: sha256Of("effect-record"),
		Digest:       sha256Of("check-summary"),
		Verified:     true,
	}
	itemDiff := approval.ApprovalEvidenceItem{
		Kind:     "diff",
		ID:       "ev-diff-1",
		Title:    "Worktree diff (2 files)",
		Files:    2,
		Digest:   sha256Of("diff-summary"),
		Verified: true,
	}

	m1, err := approval.BuildApprovalEvidenceManifest("w1", "9cc2263abcdef", []approval.ApprovalEvidenceItem{itemDiff, itemImg, itemChk, itemA2UI})
	if err != nil {
		t.Fatalf("BuildApprovalEvidenceManifest(order 1): %v", err)
	}
	m2, err := approval.BuildApprovalEvidenceManifest("w1", "9cc2263abcdef", []approval.ApprovalEvidenceItem{itemA2UI, itemChk, itemDiff, itemImg})
	if err != nil {
		t.Fatalf("BuildApprovalEvidenceManifest(order 2): %v", err)
	}

	if m1.Schema != approval.ApprovalEvidenceSchema {
		t.Fatalf("schema = %q, want %q", m1.Schema, approval.ApprovalEvidenceSchema)
	}
	if !approval.EvidenceDigestOk(m1.EvidenceDigest) {
		t.Fatalf("invalid evidence_digest %q", m1.EvidenceDigest)
	}
	if m1.EvidenceDigest != m2.EvidenceDigest {
		t.Fatalf("non-deterministic digest across item permutations: %s vs %s", m1.EvidenceDigest, m2.EvidenceDigest)
	}
	if got := approval.ShortEvidenceDigest(m1.EvidenceDigest); !strings.HasPrefix(got, "sha256:") || len(got) != 19 {
		t.Fatalf("ShortEvidenceDigest = %q, want 19-char prefix", got)
	}
	if err := approval.ValidateEvidenceManifest(m1); err != nil {
		t.Fatalf("ValidateEvidenceManifest(valid): %v", err)
	}

	// Changing head_sha or any item must change evidence_digest and fail tampering checks.
	mChangedHead, err := approval.BuildApprovalEvidenceManifest("w1", "deadbeef1234", m1.Evidence)
	if err != nil {
		t.Fatalf("BuildApprovalEvidenceManifest(new head): %v", err)
	}
	if mChangedHead.EvidenceDigest == m1.EvidenceDigest {
		t.Fatal("head_sha change did not alter evidence_digest")
	}

	tampered := m1
	tampered.HeadSHA = "deadbeef1234"
	if err := approval.ValidateEvidenceManifest(tampered); !errors.Is(err, approval.ErrApprovalEvidence) {
		t.Fatalf("ValidateEvidenceManifest(tampered head) = %v, want ErrApprovalEvidence", err)
	}
}

func TestApprovalEvidenceItemRefusals(t *testing.T) {
	valid := approval.ApprovalEvidenceItem{
		Kind:     "artifact",
		ID:       "ev-art-1",
		Title:    "report.md",
		Digest:   sha256Of("report"),
		Verified: true,
	}
	for _, tc := range []struct {
		name string
		edit func(*approval.ApprovalEvidenceItem)
		want string
	}{
		{"invalid kind", func(it *approval.ApprovalEvidenceItem) { it.Kind = "narrative" }, "invalid_kind"},
		{"missing id", func(it *approval.ApprovalEvidenceItem) { it.ID = " " }, "missing_id"},
		{"missing title", func(it *approval.ApprovalEvidenceItem) { it.Title = "" }, "missing_title"},
		{"uppercase hex digest", func(it *approval.ApprovalEvidenceItem) { it.Digest = "sha256:" + strings.Repeat("A", 64) }, "invalid_digest"},
		{"short digest", func(it *approval.ApprovalEvidenceItem) { it.Digest = "sha256:1234" }, "invalid_digest"},
		{"unverified item", func(it *approval.ApprovalEvidenceItem) { it.Verified = false }, "unverified"},
		{"bad effect record", func(it *approval.ApprovalEvidenceItem) { it.EffectRecord = "sha256:bad" }, "effect_record"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			it := valid
			tc.edit(&it)
			_, err := approval.BuildApprovalEvidenceManifest("w1", "abc123", []approval.ApprovalEvidenceItem{it})
			if !errors.Is(err, approval.ErrApprovalEvidence) || !strings.Contains(err.Error(), tc.want) {
				t.Fatalf("got err=%v, want ErrApprovalEvidence containing %q", err, tc.want)
			}
		})
	}
}

func TestCheckEvidenceFreshness(t *testing.T) {
	d1 := sha256Of("manifest-1")
	d2 := sha256Of("manifest-2")
	cases := []struct {
		name        string
		pHead, pDig string
		cHead, cDig string
		want        string
	}{
		{"fresh", "abc123", d1, "abc123", d1, "fresh"},
		{"fresh empty heads", "", d1, "", d1, "fresh"},
		{"missing pin", "abc123", "", "abc123", d1, "missing_pin"},
		{"unavailable current", "abc123", d1, "abc123", "", "unavailable"},
		{"head changed", "abc123", d1, "def456", d1, "head_changed"},
		{"evidence changed", "abc123", d1, "abc123", d2, "evidence_changed"},
	}
	for _, tc := range cases {
		if got := approval.CheckEvidenceFreshness(tc.pHead, tc.pDig, tc.cHead, tc.cDig); got != tc.want {
			t.Errorf("%s: got %q, want %q", tc.name, got, tc.want)
		}
	}
}

func TestVerbRequestEvidenceDigestBinding(t *testing.T) {
	// Legacy VerbRequest without EvidenceDigest keeps exact canonical bytes (already verified by TestVerbRequestRoundTrip).
	base := vrRequest()
	baseBytes, err := approval.CanonicalVerb(base)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(baseBytes), "evidence_digest") {
		t.Fatalf("empty EvidenceDigest must be omitted from canonical bytes: %s", baseBytes)
	}

	// With EvidenceDigest, canonical bytes bind it and change the signed digest.
	bound := vrRequest()
	bound.EvidenceDigest = sha256Of("sealed-evidence")
	if err := bound.Validate(); err != nil {
		t.Fatalf("valid bound VerbRequest refused: %v", err)
	}
	boundBytes, err := approval.CanonicalVerb(bound)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(boundBytes), `"evidence_digest":"`+bound.EvidenceDigest+`"`) {
		t.Fatalf("CanonicalVerb missing evidence_digest: %s", boundBytes)
	}
	if sha256.Sum256(baseBytes) == sha256.Sum256(boundBytes) {
		t.Fatal("binding evidence_digest did not change VerbRequest digest")
	}
	decoded, err := approval.DecodeVerb(boundBytes)
	if err != nil {
		t.Fatalf("DecodeVerb(bound): %v", err)
	}
	if decoded.EvidenceDigest != bound.EvidenceDigest {
		t.Fatalf("decoded EvidenceDigest = %q, want %q", decoded.EvidenceDigest, bound.EvidenceDigest)
	}

	// Malformed EvidenceDigest is refused by Validate().
	bad := vrRequest()
	bad.EvidenceDigest = "sha256:not-hex"
	if err := bad.Validate(); !errors.Is(err, approval.ErrVerbRequest) || !strings.Contains(err.Error(), "evidence_digest") {
		t.Fatalf("malformed EvidenceDigest err = %v, want ErrVerbRequest naming evidence_digest", err)
	}
}
