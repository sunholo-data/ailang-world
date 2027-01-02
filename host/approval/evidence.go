package approval

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"sort"
	"strings"
)

// Row 295 M2 (design_docs/planned/w-evidence-backed-approvals.md §4):
// Typed world/approval-evidence/v1 manifest, canonical SHA-256 evidence_digest
// calculation, and anti-TOCTOU freshness helpers backed by the Z3-verified laws
// in design_docs/sketches/approvalevidence.ail.

// ApprovalEvidenceSchema is the canonical schema identifier for approval evidence manifests.
const ApprovalEvidenceSchema = "world/approval-evidence/v1"

// ApprovalEvidenceItem is one verified evidence entry inside a
// world/approval-evidence/v1 manifest.
type ApprovalEvidenceItem struct {
	Kind         string `json:"kind"`
	ID           string `json:"id"`
	Title        string `json:"title"`
	Path         string `json:"path,omitempty"`
	Mime         string `json:"mime,omitempty"`
	Source       string `json:"source,omitempty"`
	Status       string `json:"status,omitempty"`
	EffectRecord string `json:"effect_record,omitempty"`
	Files        int    `json:"files,omitempty"`
	Digest       string `json:"digest"`
	Verified     bool   `json:"verified"`
}

// ApprovalEvidenceManifest is the canonical world/approval-evidence/v1 envelope
// served by GET /surface/approval-evidence.json?episode=<id> and bound by
// EvidenceDigest into approval confirmations and finish receipts.
type ApprovalEvidenceManifest struct {
	Schema         string                 `json:"schema"`
	Episode        string                 `json:"episode"`
	HeadSHA        string                 `json:"head_sha"`
	Evidence       []ApprovalEvidenceItem `json:"evidence"`
	EvidenceDigest string                 `json:"evidence_digest"`
}

type canonicalEvidenceEnvelope struct {
	Schema   string                 `json:"schema"`
	Episode  string                 `json:"episode"`
	HeadSHA  string                 `json:"head_sha"`
	Evidence []ApprovalEvidenceItem `json:"evidence"`
}

// ErrApprovalEvidence marks an invalid or tampered approval evidence manifest.
var ErrApprovalEvidence = errors.New("approval: invalid approval evidence")

// EvidenceDigestOk checks both the Z3-verified shape floor (EvidenceDigestShapeOk)
// and that the 64 characters following "sha256:" are lowercase hexadecimal digits.
func EvidenceDigestOk(digest string) bool {
	if !EvidenceDigestShapeOk(digest) {
		return false
	}
	hexPart := digest[len("sha256:"):]
	for i := 0; i < len(hexPart); i++ {
		c := hexPart[i]
		if !((c >= '0' && c <= '9') || (c >= 'a' && c <= 'f')) {
			return false
		}
	}
	return true
}

// ShortEvidenceDigest formats a sha256:<64hex> digest for compact UI badges
// (e.g. "sha256:0123456789ab"), returning "" for invalid digests.
func ShortEvidenceDigest(digest string) string {
	if !EvidenceDigestOk(digest) {
		return ""
	}
	return digest[:len("sha256:")+12]
}

func sortEvidenceItems(items []ApprovalEvidenceItem) []ApprovalEvidenceItem {
	out := make([]ApprovalEvidenceItem, len(items))
	copy(out, items)
	sort.Slice(out, func(i, j int) bool {
		a, b := out[i], out[j]
		if a.Kind != b.Kind {
			return a.Kind < b.Kind
		}
		if a.ID != b.ID {
			return a.ID < b.ID
		}
		if a.Path != b.Path {
			return a.Path < b.Path
		}
		if a.Title != b.Title {
			return a.Title < b.Title
		}
		if a.Digest != b.Digest {
			return a.Digest < b.Digest
		}
		return a.Source < b.Source
	})
	return out
}

func validateEvidenceItem(item ApprovalEvidenceItem) error {
	refusal := EvidenceItemRefusal(
		EvidenceKindOk(item.Kind),
		strings.TrimSpace(item.ID) != "",
		strings.TrimSpace(item.Title) != "",
		EvidenceDigestOk(item.Digest),
		item.Verified,
	)
	if refusal != "allow" {
		return fmt.Errorf("%w: item %q refused (%s)", ErrApprovalEvidence, item.ID, refusal)
	}
	if item.EffectRecord != "" && !EvidenceDigestOk(item.EffectRecord) {
		return fmt.Errorf("%w: item %q has invalid effect_record digest", ErrApprovalEvidence, item.ID)
	}
	return nil
}

// CanonicalEvidenceBytes encodes the canonical, deterministically-ordered JSON
// payload over which evidence_digest is computed (without evidence_digest itself).
func CanonicalEvidenceBytes(episode, headSHA string, items []ApprovalEvidenceItem) ([]byte, error) {
	sorted := sortEvidenceItems(items)
	var buf bytes.Buffer
	enc := json.NewEncoder(&buf)
	enc.SetEscapeHTML(false)
	env := canonicalEvidenceEnvelope{
		Schema:   ApprovalEvidenceSchema,
		Episode:  episode,
		HeadSHA:  headSHA,
		Evidence: sorted,
	}
	if err := enc.Encode(env); err != nil {
		return nil, err
	}
	return bytes.TrimSuffix(buf.Bytes(), []byte("\n")), nil
}

// BuildApprovalEvidenceManifest validates every item against the AILANG
// EvidenceItemRefusal law, sorts items deterministically, and seals the
// manifest with evidence_digest = sha256(canonical_json).
func BuildApprovalEvidenceManifest(episode, headSHA string, items []ApprovalEvidenceItem) (ApprovalEvidenceManifest, error) {
	episode = strings.TrimSpace(episode)
	if episode == "" {
		return ApprovalEvidenceManifest{}, fmt.Errorf("%w: episode is required", ErrApprovalEvidence)
	}
	headSHA = strings.TrimSpace(headSHA)
	sorted := sortEvidenceItems(items)
	for _, item := range sorted {
		if err := validateEvidenceItem(item); err != nil {
			return ApprovalEvidenceManifest{}, err
		}
	}
	raw, err := CanonicalEvidenceBytes(episode, headSHA, sorted)
	if err != nil {
		return ApprovalEvidenceManifest{}, err
	}
	sum := sha256.Sum256(raw)
	return ApprovalEvidenceManifest{
		Schema:         ApprovalEvidenceSchema,
		Episode:        episode,
		HeadSHA:        headSHA,
		Evidence:       sorted,
		EvidenceDigest: "sha256:" + hex.EncodeToString(sum[:]),
	}, nil
}

// ValidateEvidenceManifest verifies schema, episode, every evidence item, and
// recomputes evidence_digest to detect any tampering.
func ValidateEvidenceManifest(m ApprovalEvidenceManifest) error {
	if m.Schema != ApprovalEvidenceSchema {
		return fmt.Errorf("%w: schema is %q, want %q", ErrApprovalEvidence, m.Schema, ApprovalEvidenceSchema)
	}
	rebuilt, err := BuildApprovalEvidenceManifest(m.Episode, m.HeadSHA, m.Evidence)
	if err != nil {
		return err
	}
	if !EvidenceDigestOk(m.EvidenceDigest) || m.EvidenceDigest != rebuilt.EvidenceDigest {
		return fmt.Errorf("%w: evidence_digest mismatch (got %q, want %q)", ErrApprovalEvidence, m.EvidenceDigest, rebuilt.EvidenceDigest)
	}
	return nil
}

// CheckEvidenceFreshness evaluates the AILANG EvidenceFreshness law over raw
// pinned and current (head_sha, evidence_digest) strings.
func CheckEvidenceFreshness(pinnedHead, pinnedDigest, currentHead, currentDigest string) string {
	return EvidenceFreshness(
		EvidenceDigestOk(pinnedDigest),
		EvidenceDigestOk(currentDigest),
		strings.TrimSpace(pinnedHead) == strings.TrimSpace(currentHead),
		pinnedDigest == currentDigest,
	)
}
