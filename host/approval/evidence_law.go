package approval

import "strings"

// Row 295 M2 (design_docs/planned/w-evidence-backed-approvals.md §4 & §6 M2):
// Go mirrors of the Z3-verified laws in design_docs/sketches/approvalevidence.ail.
// Bound by host/approval/evidence_law_drift_test.go (TestApprovalEvidenceLawDrift).

// EvidenceKindOk reports whether kind is one of the five canonical
// world/approval-evidence/v1 item kinds.
func EvidenceKindOk(kind string) bool {
	return kind == "a2ui" ||
		kind == "image" ||
		kind == "artifact" ||
		kind == "check" ||
		kind == "diff"
}

// EvidenceDigestShapeOk checks the pure shape floor of a sha256:<64hex> digest.
func EvidenceDigestShapeOk(digest string) bool {
	return strings.HasPrefix(digest, "sha256:") &&
		len(digest) == 71 &&
		!strings.Contains(digest, " ") &&
		!strings.Contains(digest, "/")
}

// EvidenceItemRefusal returns the deterministic refusal code for one
// world/approval-evidence/v1 item, or "allow" if every predicate holds.
func EvidenceItemRefusal(kindOk, idOk, titleOk, digestOk, verified bool) string {
	if !kindOk {
		return "invalid_kind"
	}
	if !idOk {
		return "missing_id"
	}
	if !titleOk {
		return "missing_title"
	}
	if !digestOk {
		return "invalid_digest"
	}
	if !verified {
		return "unverified"
	}
	return "allow"
}

// EvidenceFreshness evaluates the anti-TOCTOU freshness law between a
// reviewer's pinned (head_sha, evidence_digest) and the live manifest.
func EvidenceFreshness(pinnedDigestOk, currentDigestOk, headsMatch, digestsMatch bool) string {
	if !pinnedDigestOk {
		return "missing_pin"
	}
	if !currentDigestOk {
		return "unavailable"
	}
	if !headsMatch {
		return "head_changed"
	}
	if !digestsMatch {
		return "evidence_changed"
	}
	return "fresh"
}

// EvidenceApprovalGate decides whether an approval submission may proceed
// given its pin freshness and optional confirmation-bound evidence_digest.
func EvidenceApprovalGate(hasPin, isFresh, hasBoundDigest, boundDigestMatches bool) string {
	if hasPin && !isFresh {
		return "stale_evidence"
	}
	if hasBoundDigest && !boundDigestMatches {
		return "digest_mismatch"
	}
	return "allow"
}
