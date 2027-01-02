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

// ChangeRequestRefusal returns the deterministic refusal code for a #review/<id>
// "Request changes" submission, or "allow" when every predicate holds.
func ChangeRequestRefusal(episodeOk, messageOk, refCountOk, refsOk, digestOk bool) string {
	if !episodeOk {
		return "invalid_episode"
	}
	if !messageOk {
		return "empty_message"
	}
	if !refCountOk {
		return "too_many_refs"
	}
	if !refsOk {
		return "invalid_ref"
	}
	if !digestOk {
		return "invalid_digest"
	}
	return "allow"
}

// ChangeRequestDispatchMode selects how a validated "Request changes" follow-up
// turn executes across live vs paused episodes and standing-allowance state.
func ChangeRequestDispatchMode(sessionLive, resumeRequested, hasPreset, hasAllowance bool) string {
	if sessionLive {
		return "note_open_episode"
	}
	if !resumeRequested {
		return "note_only"
	}
	if !hasPreset {
		return "refuse_no_preset"
	}
	if !hasAllowance {
		return "refuse_no_allowance"
	}
	return "note_and_resume"
}

// ReviewNotificationTarget routes a Needs-you notification to /surface#review/<id>
// when preferReview is enabled for episode-bound items, or preserves legacy targets.
func ReviewNotificationTarget(isConfirm, isMint, isDecision, hasEpisode, preferReview bool) string {
	if isConfirm {
		if hasEpisode && preferReview {
			return "review_hash"
		}
		return "none"
	}
	if isMint {
		if hasEpisode && preferReview {
			return "review_hash"
		}
		return "approve_card"
	}
	if isDecision {
		if hasEpisode && preferReview {
			return "review_hash"
		}
		return "decide_card"
	}
	return "none"
}
