package egressproxy

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/textproto"
	"os"
	"reflect"
	"sort"
	"strings"
	"sync"
	"time"
)

const (
	// DefaultMaxReplayFileBytes bounds JSONL replay/audit file reads.
	DefaultMaxReplayFileBytes = int64(32 << 20)
)

// ReplayEntry is one verified, post-redaction recorded HTTP response served
// deterministically in offline replay mode (Row 294 M3).
type ReplayEntry struct {
	StatusCode     int
	Headers        map[string][]string
	Body           []byte
	ResponseDigest string
	RedactionCount int
}

type replayBucket struct {
	entries []ReplayEntry
	next    int
}

// ReplayStore serves recorded post-redaction egress responses by canonical
// request digest with zero network and zero credential loads. Any unrecorded
// or exhausted digest fails loudly via EgressReplayLookupRefusal.
type ReplayStore struct {
	mu      sync.Mutex
	buckets map[string]*replayBucket
}

// NewReplayStore validates recorded EffectRecords and builds an offline
// ReplayStore. Policy/protocol refusals and transport-error records without a
// response are skipped cleanly (matching Row 286's ReplayAIHostBackend);
// corrupted schemas, forbidden effects, missing digests, or response-digest
// mismatches fail loudly.
func NewReplayStore(records []EffectRecord) (*ReplayStore, error) {
	buckets := make(map[string]*replayBucket, len(records))
	for i, rec := range records {
		if rec.Refusal != "" {
			continue
		}
		if rec.Error != "" && rec.ResponseDigest == "" {
			continue
		}
		schemaOk := rec.Schema == RecordSchema
		effectOk := EgressEffectAllowed(rec.Effect)
		reqDigest := strings.TrimSpace(rec.RequestDigest)
		reqDigestOk := isSHA256Digest(reqDigest)
		statusOk := rec.StatusCode >= 100 && rec.StatusCode <= 599
		respDigest := strings.TrimSpace(rec.ResponseDigest)
		actualRespDigest := sha256Digest(rec.ResponseBody)
		respDigestOk := isSHA256Digest(respDigest) && strings.EqualFold(respDigest, actualRespDigest)

		if !EgressReplayRecordEligible(schemaOk, effectOk, true, reqDigestOk, respDigestOk, statusOk) {
			switch {
			case !schemaOk:
				return nil, fmt.Errorf("egressproxy: replay record[%d] invalid schema %q (want %q)", i, rec.Schema, RecordSchema)
			case !effectOk:
				return nil, fmt.Errorf("egressproxy: replay record[%d] refused effect %q (want %q)", i, rec.Effect, EffectNetProxy)
			case !reqDigestOk:
				return nil, fmt.Errorf("egressproxy: replay record[%d] invalid request_digest %q", i, rec.RequestDigest)
			case !statusOk:
				return nil, fmt.Errorf("egressproxy: replay record[%d] invalid status_code %d", i, rec.StatusCode)
			default:
				return nil, fmt.Errorf("egressproxy: replay record[%d] response_digest mismatch (got %s, want %s)", i, actualRespDigest, rec.ResponseDigest)
			}
		}

		entry := ReplayEntry{
			StatusCode:     rec.StatusCode,
			Headers:        cloneHeaders(rec.ResponseHeaders),
			Body:           append([]byte(nil), rec.ResponseBody...),
			ResponseDigest: actualRespDigest,
			RedactionCount: rec.RedactionCount,
		}
		b := buckets[reqDigest]
		if b == nil {
			b = &replayBucket{}
			buckets[reqDigest] = b
		}
		// Match Row 286's idempotency: deduplicate an identical single response
		// for the same digest so a repeated deterministic call stays order-independent.
		if len(b.entries) == 1 && replayEntriesEqual(b.entries[0], entry) {
			continue
		}
		b.entries = append(b.entries, entry)
	}
	return &ReplayStore{buckets: buckets}, nil
}

// Len returns the number of distinct canonical request digests loaded.
func (s *ReplayStore) Len() int {
	if s == nil {
		return 0
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	return len(s.buckets)
}

// Lookup fetches the recorded ReplayEntry for requestDigest using the
// Z3-verified law EgressReplayLookupRefusal. Returns ("", "replay_fixture_miss")
// or ("", "replay_fixture_exhausted") on divergence.
func (s *ReplayStore) Lookup(requestDigest string) (ReplayEntry, string) {
	if s == nil {
		return ReplayEntry{}, EgressReplayLookupRefusal(false, 0, 0)
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	b, ok := s.buckets[requestDigest]
	count := 0
	next := 0
	if ok && b != nil {
		count = len(b.entries)
		next = b.next
	}
	refusal := EgressReplayLookupRefusal(ok, count, next)
	if refusal != "allow" {
		return ReplayEntry{}, refusal
	}
	if len(b.entries) == 1 {
		return cloneReplayEntry(b.entries[0]), "allow"
	}
	entry := b.entries[b.next]
	b.next++
	return cloneReplayEntry(entry), "allow"
}

func (p *Proxy) serveReplay(
	ctx context.Context,
	w http.ResponseWriter,
	start time.Time,
	handle, targetHost, method, targetPath, reqDigest string,
	budgetRemaining int,
) {
	entry, refusal := p.replay.Lookup(reqDigest)
	if refusal != "allow" {
		msg := fmt.Sprintf("offline replay failed (%s) for %s %s%s digest=%s", refusal, method, targetHost, targetPath, reqDigest)
		rec := p.newRecord(start, handle, targetHost, method, targetPath, http.StatusBadGateway, budgetRemaining)
		rec.Refusal = refusal
		rec.RequestDigest = reqDigest
		rec.Replayed = true
		rec.Error = msg
		p.emitRecord(ctx, rec)
		writeJSONError(w, http.StatusBadGateway, refusal, msg)
		return
	}

	outHeaders := w.Header()
	keys := make([]string, 0, len(entry.Headers))
	for k := range entry.Headers {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	for _, k := range keys {
		ck := textproto.CanonicalMIMEHeaderKey(k)
		if isHopByHopHeader(ck) || ck == "Content-Length" {
			continue
		}
		for _, v := range entry.Headers[k] {
			outHeaders.Add(ck, v)
		}
	}

	rec := p.newRecord(start, handle, targetHost, method, targetPath, entry.StatusCode, budgetRemaining)
	rec.RequestDigest = reqDigest
	rec.ResponseDigest = entry.ResponseDigest
	if len(entry.Headers) > 0 {
		rec.ResponseHeaders = cloneHeaders(entry.Headers)
	}
	rec.ResponseBody = append([]byte(nil), entry.Body...)
	rec.RedactionCount = entry.RedactionCount
	rec.Replayed = true
	p.emitRecord(ctx, rec)

	w.WriteHeader(entry.StatusCode)
	_, _ = w.Write(entry.Body)
}

// ValidateAuditRecord validates a recorded EffectRecord for display on
// /surface or `ailang-worldd why` via the Z3-verified law EgressAuditSummaryRefusal.
func ValidateAuditRecord(rec EffectRecord) string {
	schemaOk := rec.Schema == RecordSchema
	effectOk := EgressEffectAllowed(rec.Effect)
	handleOk := EgressHandleNameOk(rec.Handle) && !hasControlChar(rec.Handle)
	hostOk := EgressHostOk(rec.Host) && !hasControlChar(rec.Host)
	methodOk := EgressMethodAllowed(rec.Method)
	pathOk := EgressPathSafe(rec.Path) && !hasControlChar(rec.Path)
	statusOk := rec.StatusCode >= 100 && rec.StatusCode <= 599
	budgetOk := rec.BudgetRemaining >= 0
	redactionOk := rec.RedactionCount >= 0
	return EgressAuditSummaryRefusal(
		schemaOk, effectOk, handleOk, hostOk, methodOk, pathOk, statusOk, budgetOk, redactionOk,
	)
}

// AuditRedactionBadge returns "redacted" if any secret bytes were scrubbed from
// rec, or "clean" otherwise, via the Z3-verified law EgressAuditRedactionBadge.
func AuditRedactionBadge(rec EffectRecord) string {
	return EgressAuditRedactionBadge(rec.RedactionCount)
}

// JSONLRecorder appends each EffectRecord as one JSON line to an io.Writer.
type JSONLRecorder struct {
	mu sync.Mutex
	w  io.Writer
}

// NewJSONLRecorder constructs a thread-safe JSONLRecorder over w.
func NewJSONLRecorder(w io.Writer) *JSONLRecorder {
	return &JSONLRecorder{w: w}
}

// RecordEgress marshals rec as one JSON line and writes it to the underlying writer.
func (r *JSONLRecorder) RecordEgress(_ context.Context, rec EffectRecord) error {
	if r == nil || r.w == nil {
		return errors.New("egressproxy: nil JSONL recorder writer")
	}
	b, err := json.Marshal(rec)
	if err != nil {
		return err
	}
	b = append(b, '\n')
	r.mu.Lock()
	defer r.mu.Unlock()
	_, err = r.w.Write(b)
	return err
}

// EncodeRecordsJSONL encodes records as newline-delimited JSON.
func EncodeRecordsJSONL(records []EffectRecord) ([]byte, error) {
	var buf bytes.Buffer
	for i, rec := range records {
		b, err := json.Marshal(rec)
		if err != nil {
			return nil, fmt.Errorf("egressproxy: encode record[%d]: %w", i, err)
		}
		buf.Write(b)
		buf.WriteByte('\n')
	}
	return buf.Bytes(), nil
}

// DecodeRecordsJSONL parses newline-delimited EffectRecords.
func DecodeRecordsJSONL(data []byte) ([]EffectRecord, error) {
	var out []EffectRecord
	sc := bufio.NewScanner(bytes.NewReader(data))
	// Allow lines up to DefaultMaxResponseBytes*2 (base64 + headers).
	maxLine := int(DefaultMaxResponseBytes*2) + 64<<10
	sc.Buffer(make([]byte, 0, 64<<10), maxLine)
	lineNo := 0
	for sc.Scan() {
		lineNo++
		line := bytes.TrimSpace(sc.Bytes())
		if len(line) == 0 {
			continue
		}
		var rec EffectRecord
		if err := json.Unmarshal(line, &rec); err != nil {
			return nil, fmt.Errorf("egressproxy: decode JSONL line %d: %w", lineNo, err)
		}
		out = append(out, rec)
	}
	if err := sc.Err(); err != nil {
		return nil, fmt.Errorf("egressproxy: scan JSONL: %w", err)
	}
	return out, nil
}

// LoadRecordsJSONL reads and decodes a regular (non-symlink) JSONL file of
// EffectRecords up to maxBytes (defaults to DefaultMaxReplayFileBytes).
func LoadRecordsJSONL(path string, maxBytes int64) ([]EffectRecord, error) {
	if maxBytes <= 0 {
		maxBytes = DefaultMaxReplayFileBytes
	}
	info, err := os.Lstat(path)
	if err != nil {
		return nil, fmt.Errorf("egressproxy: stat replay file %q: %w", path, err)
	}
	if info.Mode()&os.ModeSymlink != 0 || !info.Mode().IsRegular() {
		return nil, fmt.Errorf("egressproxy: replay file %q must be a regular file", path)
	}
	f, err := os.Open(path)
	if err != nil {
		return nil, fmt.Errorf("egressproxy: open replay file %q: %w", path, err)
	}
	defer f.Close()
	data, err := readBounded(f, maxBytes)
	if err != nil {
		return nil, fmt.Errorf("egressproxy: read replay file %q: %w", path, err)
	}
	return DecodeRecordsJSONL(data)
}

func isSHA256Digest(s string) bool {
	if len(s) != len("sha256:")+64 || !strings.HasPrefix(s, "sha256:") {
		return false
	}
	for i := len("sha256:"); i < len(s); i++ {
		c := s[i]
		if !((c >= '0' && c <= '9') || (c >= 'a' && c <= 'f')) {
			return false
		}
	}
	return true
}

func cloneHeaders(in map[string][]string) map[string][]string {
	if len(in) == 0 {
		return nil
	}
	out := make(map[string][]string, len(in))
	for k, vals := range in {
		cp := make([]string, len(vals))
		copy(cp, vals)
		out[k] = cp
	}
	return out
}

func cloneReplayEntry(in ReplayEntry) ReplayEntry {
	return ReplayEntry{
		StatusCode:     in.StatusCode,
		Headers:        cloneHeaders(in.Headers),
		Body:           append([]byte(nil), in.Body...),
		ResponseDigest: in.ResponseDigest,
		RedactionCount: in.RedactionCount,
	}
}

func replayEntriesEqual(a, b ReplayEntry) bool {
	return a.StatusCode == b.StatusCode &&
		a.ResponseDigest == b.ResponseDigest &&
		a.RedactionCount == b.RedactionCount &&
		bytes.Equal(a.Body, b.Body) &&
		reflect.DeepEqual(a.Headers, b.Headers)
}
