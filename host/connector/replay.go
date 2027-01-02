package connector

import (
	"bufio"
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"strings"
	"sync"
)

const (
	// CallProvenanceSchema is the canonical provenance record schema for
	// Mcp.Call connector invocations (Row 277 §§2.4, 3 M3).
	CallProvenanceSchema = "world/connector-call/v1"

	// EffectMcpCall is the capability effect authorizing connector calls.
	EffectMcpCall = "Mcp.Call"

	// DefaultMaxReplayFileBytes bounds JSONL provenance/replay file reads.
	DefaultMaxReplayFileBytes = int64(32 << 20)
)

var (
	// ErrReplayFixtureMiss is returned when offline replay has no recorded
	// response for a (connector, connector_sha256, tool, request_sha256) key.
	ErrReplayFixtureMiss = errors.New("replay_fixture_miss")
	// ErrReplayFixtureExhausted is returned when a multi-response replay bucket
	// has no remaining recorded responses.
	ErrReplayFixtureExhausted = errors.New("replay_fixture_exhausted")
)

// ProvenanceRecord is the durable, post-redaction provenance record written
// for one Mcp.Call invocation (w-world-connectors.md §2.4). It can be stored
// as JSONL in `<worldDir>/sessions/<episode>.connectors.jsonl` or as a
// content-addressed world.db object and replayed offline with zero upstream
// connectivity or credential access.
type ProvenanceRecord struct {
	Schema          string         `json:"schema"`
	Effect          string         `json:"effect"`
	EpisodeID       string         `json:"episode_id,omitempty"`
	Connector       string         `json:"connector"`
	ConnectorDigest string         `json:"connector_sha256,omitempty"`
	Tool            string         `json:"tool"`
	Mode            string         `json:"mode"`
	EffectiveArgs   map[string]any `json:"args_effective,omitempty"`
	RequestSHA256   string         `json:"request_sha256"`
	ResponseSHA256  string         `json:"response_sha256,omitempty"`
	Response        string         `json:"response,omitempty"`
	Truth           string         `json:"truth"`
	DurationMS      int64          `json:"duration_ms"`
	Status          string         `json:"status"`
	Refusal         string         `json:"refusal,omitempty"`
	Replayed        bool           `json:"replayed,omitempty"`
	TimestampUnix   int64          `json:"timestamp_unix,omitempty"`
	Draft           *DraftProposal `json:"draft,omitempty"`
}

// ReplayEntry is one verified, post-redaction recorded connector response
// served deterministically in offline replay mode (Row 277 M3).
type ReplayEntry struct {
	Response       string
	ResponseSHA256 string
	Truth          string
}

type replayBucket struct {
	entries []ReplayEntry
	next    int
}

// ReplayStore serves recorded post-redaction connector responses by canonical
// (connector, connector_sha256, tool, request_sha256) key with zero upstream
// process spawns, zero network dials, and zero credential loads. Any unrecorded
// or exhausted key fails loudly via ConnectorReplayLookupRefusal.
type ReplayStore struct {
	mu      sync.Mutex
	buckets map[string]*replayBucket
}

// ReplayKey returns the canonical lookup key binding connector identity,
// pinned connector config digest, tool name, and canonical request SHA-256.
func ReplayKey(connName, connDigest, toolName, requestSHA256 string) string {
	return strings.TrimSpace(connName) + "\x00" +
		strings.ToLower(strings.TrimSpace(connDigest)) + "\x00" +
		strings.TrimSpace(toolName) + "\x00" +
		strings.ToLower(strings.TrimSpace(requestSHA256))
}

func isSHA256Digest(s string) bool {
	s = strings.TrimSpace(s)
	if !strings.HasPrefix(s, "sha256:") {
		return false
	}
	hexPart := strings.TrimPrefix(s, "sha256:")
	if len(hexPart) != 64 {
		return false
	}
	_, err := hex.DecodeString(hexPart)
	return err == nil
}

func sha256TextDigest(s string) string {
	sum := sha256.Sum256([]byte(s))
	return "sha256:" + hex.EncodeToString(sum[:])
}

func safeIdentifier(s string) bool {
	s = strings.TrimSpace(s)
	return len(s) >= 1 && len(s) <= 128 && !containsControlChar(s)
}

// BuildProvenanceRecord constructs a world/connector-call/v1 ProvenanceRecord
// from a completed CallRecord.
func BuildProvenanceRecord(episodeID string, rec *CallRecord, timestampUnix int64) ProvenanceRecord {
	if rec == nil {
		return ProvenanceRecord{}
	}
	status := "ok"
	if rec.Draft != nil || rec.Mode == ModeDraft {
		status = "draft"
	}
	truth := rec.Truth
	if truth == "" {
		truth = TruthClaimed
	}
	respDigest := rec.ResponseSHA256
	if respDigest == "" {
		respDigest = sha256TextDigest(rec.Response)
	}
	return ProvenanceRecord{
		Schema:          CallProvenanceSchema,
		Effect:          EffectMcpCall,
		EpisodeID:       strings.TrimSpace(episodeID),
		Connector:       rec.Connector,
		ConnectorDigest: rec.ConnectorDigest,
		Tool:            rec.Tool,
		Mode:            rec.Mode,
		EffectiveArgs:   rec.EffectiveArgs,
		RequestSHA256:   rec.RequestSHA256,
		ResponseSHA256:  respDigest,
		Response:        rec.Response,
		Truth:           truth,
		DurationMS:      rec.DurationMS,
		Status:          status,
		Replayed:        rec.Replayed,
		TimestampUnix:   timestampUnix,
		Draft:           rec.Draft,
	}
}

// BuildRefusedProvenanceRecord constructs a world/connector-call/v1 audit
// record for a refused or failed connector call without exposing raw secrets.
func BuildRefusedProvenanceRecord(
	episodeID, connName, connDigest, toolName, mode, reqSHA256, refusal string,
	durationMS, timestampUnix int64,
) ProvenanceRecord {
	if !ConnectorModeAllowed(mode) {
		mode = ModeRead
	}
	if !isSHA256Digest(reqSHA256) {
		reqSHA256 = sha256TextDigest("{}")
	}
	if durationMS < 0 {
		durationMS = 0
	}
	return ProvenanceRecord{
		Schema:          CallProvenanceSchema,
		Effect:          EffectMcpCall,
		EpisodeID:       strings.TrimSpace(episodeID),
		Connector:       strings.TrimSpace(connName),
		ConnectorDigest: strings.TrimSpace(connDigest),
		Tool:            strings.TrimSpace(toolName),
		Mode:            mode,
		RequestSHA256:   reqSHA256,
		Truth:           TruthClaimed,
		DurationMS:      durationMS,
		Status:          "refused",
		Refusal:         strings.TrimSpace(refusal),
		TimestampUnix:   timestampUnix,
	}
}

// ValidateAuditRecord checks a ProvenanceRecord against the Z3-verified
// ConnectorAuditSummaryRefusal law before projecting onto /surface or `why`.
func ValidateAuditRecord(rec ProvenanceRecord) string {
	schemaOk := rec.Schema == CallProvenanceSchema
	effectOk := ConnectorEffectAllowed(rec.Effect)
	truthOk := ConnectorTruthLabelOk(rec.Truth)
	connectorOk := safeIdentifier(rec.Connector)
	toolOk := safeIdentifier(rec.Tool)
	modeOk := ConnectorModeAllowed(rec.Mode)
	reqDigestOk := isSHA256Digest(rec.RequestSHA256)
	respDigestOk := rec.Refusal != "" || isSHA256Digest(rec.ResponseSHA256)
	durationOk := rec.DurationMS >= 0
	return ConnectorAuditSummaryRefusal(
		schemaOk,
		effectOk,
		truthOk,
		connectorOk,
		toolOk,
		modeOk,
		reqDigestOk,
		respDigestOk,
		durationOk,
	)
}

// StatusBadge returns the Z3-verified UI/audit status badge for a record.
func StatusBadge(rec ProvenanceRecord) string {
	refused := rec.Refusal != "" || rec.Status == "refused" || rec.Status == "error"
	isDraft := rec.Draft != nil || rec.Mode == ModeDraft || rec.Status == "draft"
	return ConnectorStatusBadge(rec.Replayed, isDraft, refused)
}

// NewReplayStore validates recorded ProvenanceRecords and builds an offline
// ReplayStore. Refusal/error records without a response digest are skipped
// cleanly (matching host/egressproxy.NewReplayStore); corrupted schemas,
// forbidden effects, non-CLAIMED truth labels, missing digests, or
// response_sha256 mismatches fail loudly.
func NewReplayStore(records []ProvenanceRecord) (*ReplayStore, error) {
	buckets := make(map[string]*replayBucket, len(records))
	for i, rec := range records {
		if rec.Refusal != "" {
			continue
		}
		if (rec.Status == "refused" || rec.Status == "error") && rec.ResponseSHA256 == "" {
			continue
		}
		schemaOk := rec.Schema == CallProvenanceSchema
		effectOk := ConnectorEffectAllowed(rec.Effect)
		truthOk := ConnectorTruthLabelOk(rec.Truth)
		connectorOk := safeIdentifier(rec.Connector)
		toolOk := safeIdentifier(rec.Tool)
		modeOk := ConnectorModeAllowed(rec.Mode)
		reqDigest := strings.TrimSpace(rec.RequestSHA256)
		reqDigestOk := isSHA256Digest(reqDigest)
		respDigest := strings.TrimSpace(rec.ResponseSHA256)
		actualRespDigest := sha256TextDigest(rec.Response)
		respDigestOk := isSHA256Digest(respDigest) && strings.EqualFold(respDigest, actualRespDigest)

		if !ConnectorReplayRecordEligible(
			schemaOk, effectOk, truthOk, connectorOk, toolOk, modeOk,
			reqDigestOk, respDigestOk, true,
		) {
			switch {
			case !schemaOk:
				return nil, fmt.Errorf("connector: replay record[%d] invalid schema %q (want %q)", i, rec.Schema, CallProvenanceSchema)
			case !effectOk:
				return nil, fmt.Errorf("connector: replay record[%d] refused effect %q (want %q)", i, rec.Effect, EffectMcpCall)
			case !truthOk:
				return nil, fmt.Errorf("connector: replay record[%d] invalid truth %q (want %q)", i, rec.Truth, TruthClaimed)
			case !connectorOk:
				return nil, fmt.Errorf("connector: replay record[%d] invalid connector %q", i, rec.Connector)
			case !toolOk:
				return nil, fmt.Errorf("connector: replay record[%d] invalid tool %q", i, rec.Tool)
			case !modeOk:
				return nil, fmt.Errorf("connector: replay record[%d] invalid mode %q", i, rec.Mode)
			case !reqDigestOk:
				return nil, fmt.Errorf("connector: replay record[%d] invalid request_sha256 %q", i, rec.RequestSHA256)
			default:
				return nil, fmt.Errorf("connector: replay record[%d] response_sha256 mismatch (got %s, want %s)", i, actualRespDigest, rec.ResponseSHA256)
			}
		}

		key := ReplayKey(rec.Connector, rec.ConnectorDigest, rec.Tool, reqDigest)
		b, ok := buckets[key]
		if !ok {
			b = &replayBucket{}
			buckets[key] = b
		}
		b.entries = append(b.entries, ReplayEntry{
			Response:       rec.Response,
			ResponseSHA256: actualRespDigest,
			Truth:          TruthClaimed,
		})
	}
	return &ReplayStore{buckets: buckets}, nil
}

// Lookup returns the next recorded ReplayEntry for the canonical key or fails
// closed with ErrReplayFixtureMiss / ErrReplayFixtureExhausted.
func (rs *ReplayStore) Lookup(connName, connDigest, toolName, requestSHA256 string) (ReplayEntry, string, error) {
	if rs == nil {
		return ReplayEntry{}, "replay_fixture_miss", fmt.Errorf("%w: replay store is nil", ErrReplayFixtureMiss)
	}
	key := ReplayKey(connName, connDigest, toolName, requestSHA256)
	rs.mu.Lock()
	defer rs.mu.Unlock()

	b, ok := rs.buckets[key]
	count := 0
	next := 0
	if ok && b != nil {
		count = len(b.entries)
		next = b.next
	}
	verdict := ConnectorReplayLookupRefusal(ok, count, next)
	if verdict != "allow" {
		if verdict == "replay_fixture_exhausted" {
			return ReplayEntry{}, verdict, fmt.Errorf("%w: %s/%s request %s exhausted (%d recorded)", ErrReplayFixtureExhausted, connName, toolName, requestSHA256, count)
		}
		return ReplayEntry{}, verdict, fmt.Errorf("%w: no recorded response for %s/%s request %s", ErrReplayFixtureMiss, connName, toolName, requestSHA256)
	}
	var entry ReplayEntry
	if count == 1 {
		entry = b.entries[0]
	} else {
		entry = b.entries[b.next]
		b.next++
	}
	return entry, "allow", nil
}

// EncodeProvenanceJSONL encodes a single ProvenanceRecord as a single JSON line
// terminated by '\n'.
func EncodeProvenanceJSONL(rec ProvenanceRecord) ([]byte, error) {
	raw, err := json.Marshal(rec)
	if err != nil {
		return nil, fmt.Errorf("connector: encode provenance record: %w", err)
	}
	return append(raw, '\n'), nil
}

// DecodeProvenanceJSONL parses newline-delimited world/connector-call/v1 JSONL.
func DecodeProvenanceJSONL(data []byte) ([]ProvenanceRecord, error) {
	if int64(len(data)) > DefaultMaxReplayFileBytes {
		return nil, fmt.Errorf("connector: provenance JSONL exceeds %d byte limit", DefaultMaxReplayFileBytes)
	}
	sc := bufio.NewScanner(bytes.NewReader(data))
	buf := make([]byte, 0, 64*1024)
	sc.Buffer(buf, int(DefaultMaxReplayFileBytes))
	var out []ProvenanceRecord
	lineNo := 0
	for sc.Scan() {
		lineNo++
		line := bytes.TrimSpace(sc.Bytes())
		if len(line) == 0 {
			continue
		}
		var rec ProvenanceRecord
		if err := json.Unmarshal(line, &rec); err != nil {
			return nil, fmt.Errorf("connector: provenance JSONL line %d: %w", lineNo, err)
		}
		out = append(out, rec)
	}
	if err := sc.Err(); err != nil {
		return nil, fmt.Errorf("connector: scan provenance JSONL: %w", err)
	}
	return out, nil
}

// LoadReplayStoreFile reads a bounded JSONL provenance file and validates all
// records into an offline ReplayStore.
func LoadReplayStoreFile(path string) (*ReplayStore, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, fmt.Errorf("connector: open replay file: %w", err)
	}
	defer func() { _ = f.Close() }()
	data, err := io.ReadAll(io.LimitReader(f, DefaultMaxReplayFileBytes+1))
	if err != nil {
		return nil, fmt.Errorf("connector: read replay file: %w", err)
	}
	if int64(len(data)) > DefaultMaxReplayFileBytes {
		return nil, fmt.Errorf("connector: replay file exceeds %d byte limit", DefaultMaxReplayFileBytes)
	}
	records, err := DecodeProvenanceJSONL(data)
	if err != nil {
		return nil, err
	}
	return NewReplayStore(records)
}
