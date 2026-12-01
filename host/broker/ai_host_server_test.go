package broker

import (
	"bufio"
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"net"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

// sendAIHostNDJSON speaks the exact upstream NDJSON v1 client wire protocol
// (`internal/effects/ai_host.go`) over a Unix domain socket and returns both
// the decoded HostAIResponse and the raw response line bytes.
func sendAIHostNDJSON(t *testing.T, sockPath string, req HostAIRequest) (HostAIResponse, []byte) {
	t.Helper()
	rawReq, err := json.Marshal(req)
	if err != nil {
		t.Fatalf("marshal HostAIRequest: %v", err)
	}
	return sendAIHostRawLine(t, sockPath, append(rawReq, '\n'))
}

func dialAIHostRawLine(sockPath string, rawLine []byte) (HostAIResponse, []byte, error) {
	conn, err := net.DialTimeout("unix", sockPath, 5*time.Second)
	if err != nil {
		return HostAIResponse{}, nil, err
	}
	defer func() { _ = conn.Close() }()

	if err := conn.SetDeadline(time.Now().Add(5 * time.Second)); err != nil {
		return HostAIResponse{}, nil, err
	}
	if _, err := conn.Write(rawLine); err != nil {
		return HostAIResponse{}, nil, err
	}

	line, err := bufio.NewReader(conn).ReadBytes('\n')
	if err != nil {
		return HostAIResponse{}, nil, err
	}
	trimmed := bytes.TrimSpace(line)
	var resp HostAIResponse
	if err := json.Unmarshal(trimmed, &resp); err != nil {
		return HostAIResponse{}, trimmed, err
	}
	return resp, trimmed, nil
}

func sendAIHostRawLine(t *testing.T, sockPath string, rawLine []byte) (HostAIResponse, []byte) {
	t.Helper()
	resp, trimmed, err := dialAIHostRawLine(sockPath, rawLine)
	if err != nil {
		t.Fatalf("ai-host round-trip on %s: %v", sockPath, err)
	}
	return resp, trimmed
}

func TestAIHostServer_SocketPermissionsAndCleanClose(t *testing.T) {
	inFlightEntered := make(chan struct{})
	releaseInFlight := make(chan struct{})

	srv, err := NewAIHostServer(AIHostServerConfig{
		AllowedModels: []string{"gemini-2.5-flash"},
		Budget:        2,
		Backend: AIHostBackendFunc(func(_ context.Context, req HostAIRequest) (HostAIResponse, error) {
			close(inFlightEntered)
			<-releaseInFlight
			return HostAIResponse{OK: true, Output: "drained:" + req.Prompt}, nil
		}),
	})
	if err != nil {
		t.Fatalf("NewAIHostServer: %v", err)
	}

	sockPath := srv.SocketPath()
	sockDir := filepath.Dir(sockPath)

	dirInfo, err := os.Stat(sockDir)
	if err != nil {
		t.Fatalf("stat socket dir: %v", err)
	}
	if perm := dirInfo.Mode().Perm(); perm != 0o700 {
		t.Fatalf("socket dir perm = %04o, want 0700", perm)
	}

	sockInfo, err := os.Stat(sockPath)
	if err != nil {
		t.Fatalf("stat socket: %v", err)
	}
	if perm := sockInfo.Mode().Perm(); perm != 0o600 {
		t.Fatalf("socket perm = %04o, want 0600", perm)
	}

	// Start an in-flight call and verify Close() drains it cleanly before returning.
	type callOutcome struct {
		resp HostAIResponse
		err  error
	}
	done := make(chan callOutcome, 1)
	go func() {
		rawReq, err := json.Marshal(HostAIRequest{
			Version: AIHostProtocolVersion,
			Op:      "call",
			Model:   "gemini-2.5-flash",
			Prompt:  "slow-call",
		})
		if err != nil {
			done <- callOutcome{err: err}
			return
		}
		resp, _, err := dialAIHostRawLine(sockPath, append(rawReq, '\n'))
		done <- callOutcome{resp: resp, err: err}
	}()

	select {
	case <-inFlightEntered:
	case out := <-done:
		_ = srv.Close()
		t.Fatalf("in-flight client returned before entering backend: resp=%+v err=%v", out.resp, out.err)
	case <-time.After(5 * time.Second):
		_ = srv.Close()
		t.Fatalf("timed out waiting for in-flight call to enter backend")
	}

	closeDone := make(chan error, 1)
	go func() {
		closeDone <- srv.Close()
	}()

	select {
	case err := <-closeDone:
		t.Fatalf("Close returned early while connection was still in-flight (err=%v)", err)
	case <-time.After(40 * time.Millisecond):
	}

	close(releaseInFlight)

	out := <-done
	if out.err != nil {
		t.Fatalf("in-flight call error: %v", out.err)
	}
	if !out.resp.OK || out.resp.Output != "drained:slow-call" {
		t.Fatalf("in-flight response = %+v, want drained:slow-call", out.resp)
	}
	if err := <-closeDone; err != nil {
		t.Fatalf("Close: %v", err)
	}
	// Idempotent second Close.
	if err := srv.Close(); err != nil {
		t.Fatalf("second Close: %v", err)
	}
	if _, err := os.Stat(sockPath); !os.IsNotExist(err) {
		t.Fatalf("socket file still exists after Close: %v", err)
	}
	if _, err := os.Stat(sockDir); !os.IsNotExist(err) {
		t.Fatalf("owned temp socket dir still exists after Close: %v", err)
	}
}

func TestAIHostServer_RoundTripCallCallJsonCallMedia(t *testing.T) {
	rawPNG := []byte{0x89, 'P', 'N', 'G', '\r', '\n', 0x1a, '\n', 0xde, 0xad, 0xbe, 0xef, 0x42, 0x99}
	rawPNGSum := sha256.Sum256(rawPNG)
	wantPNGSHA := hex.EncodeToString(rawPNGSum[:])
	rawPNGB64 := base64.StdEncoding.EncodeToString(rawPNG)
	pdfURI := "gs://sunholo-docs/sample-invoice.pdf"
	pdfSum := sha256.Sum256([]byte(pdfURI))
	wantPDFSHA := hex.EncodeToString(pdfSum[:])

	var mu sync.Mutex
	var seen []HostAIRequest
	var hooked []AIHostCallRecord

	srv, err := NewAIHostServer(AIHostServerConfig{
		AllowedModels: []string{"gemini-2.5-flash"},
		Budget:        5,
		OnRecord: func(rec AIHostCallRecord) {
			mu.Lock()
			hooked = append(hooked, rec)
			mu.Unlock()
		},
		Backend: AIHostBackendFunc(func(_ context.Context, req HostAIRequest) (HostAIResponse, error) {
			mu.Lock()
			seen = append(seen, req)
			mu.Unlock()

			switch req.Op {
			case "call":
				return HostAIResponse{
					OK:           true,
					Output:       "hello:" + req.Prompt,
					FinishReason: "stop",
					TokensIn:     14,
					TokensOut:    6,
					CostUSD:      "0.00012",
				}, nil
			case "call_json":
				return HostAIResponse{
					OK:        true,
					Output:    `{"summary":"ok","schema_len":17}`,
					TokensIn:  22,
					TokensOut: 9,
					CostUSD:   "0.00020",
				}, nil
			case "call_media":
				return HostAIResponse{
					OK:        true,
					Output:    "Invoice total: $42.00",
					TokensIn:  310,
					TokensOut: 18,
					CostUSD:   "0.00145",
				}, nil
			default:
				return HostAIResponse{OK: false, ErrorCode: AIHostErrProtocolError, Error: "unexpected op"}, nil
			}
		}),
	})
	if err != nil {
		t.Fatalf("NewAIHostServer: %v", err)
	}
	defer func() { _ = srv.Close() }()

	// 1. call
	resp1, raw1 := sendAIHostNDJSON(t, srv.SocketPath(), HostAIRequest{
		Version: AIHostProtocolVersion,
		Op:      "call",
		Model:   "gemini-2.5-flash",
		Prompt:  "Say hello in one word.",
	})
	if !resp1.OK || resp1.Output != "hello:Say hello in one word." || resp1.TotalTokens != 20 || resp1.Model != "gemini-2.5-flash" {
		t.Fatalf("call resp = %+v", resp1)
	}

	// 2. call_json
	resp2, _ := sendAIHostNDJSON(t, srv.SocketPath(), HostAIRequest{
		Version: AIHostProtocolVersion,
		Op:      "call_json",
		Model:   "gemini-2.5-flash",
		Prompt:  "Extract fields.",
		Schema:  `{"type":"object"}`,
	})
	if !resp2.OK || resp2.Output != `{"summary":"ok","schema_len":17}` {
		t.Fatalf("call_json resp = %+v", resp2)
	}

	// 3. call_media with inline PNG bytes + external URI
	resp3, raw3 := sendAIHostNDJSON(t, srv.SocketPath(), HostAIRequest{
		Version: AIHostProtocolVersion,
		Op:      "call_media",
		Model:   "gemini-2.5-flash",
		Prompt:  "Parse this invoice.",
		Options: `{"model":"gemini-2.5-flash"}`,
		Media: []HostAIMediaPart{
			{
				Kind:       "image",
				Source:     "data:image/png;base64," + rawPNGB64,
				Mime:       "image/png",
				SHA256:     wantPNGSHA,
				BytesB64:   rawPNGB64,
				Resolution: "high",
			},
			{
				Kind:   "file",
				Source: pdfURI,
				Mime:   "application/pdf",
				SHA256: wantPDFSHA,
			},
		},
	})
	if !resp3.OK || resp3.Output != "Invoice total: $42.00" || resp3.TokensIn != 310 || resp3.TokensOut != 18 || resp3.TotalTokens != 328 {
		t.Fatalf("call_media resp = %+v", resp3)
	}

	if srv.CallsUsed() != 3 || srv.BudgetRemaining() != 2 {
		t.Fatalf("budget accounting: used=%d remaining=%d, want 3/2", srv.CallsUsed(), srv.BudgetRemaining())
	}

	records := srv.Records()
	if len(records) != 3 {
		t.Fatalf("len(Records) = %d, want 3", len(records))
	}
	if len(hooked) != 3 {
		t.Fatalf("len(OnRecord) = %d, want 3", len(hooked))
	}

	// Verify call record fields & digests.
	if records[0].Op != "call" || records[0].Model != "gemini-2.5-flash" || !records[0].OK {
		t.Fatalf("records[0] = %+v", records[0])
	}
	if records[0].PromptSHA256 != aiHostSHA256Hex([]byte("Say hello in one word.")) {
		t.Errorf("records[0].PromptSHA256 = %s, want %s", records[0].PromptSHA256, aiHostSHA256Hex([]byte("Say hello in one word.")))
	}
	if records[0].ResponseDigest != aiHostSHA256Hex(raw1) {
		t.Errorf("records[0].ResponseDigest = %s, want %s", records[0].ResponseDigest, aiHostSHA256Hex(raw1))
	}
	if records[0].TokensIn != 14 || records[0].TokensOut != 6 || records[0].CostUSD != "0.00012" {
		t.Errorf("records[0] tokens/cost = %+v", records[0])
	}

	// Verify call_media record carries ONLY (sha256, mime) digests and NEVER raw bytes.
	mediaRec := records[2]
	if mediaRec.Op != "call_media" || !mediaRec.OK || mediaRec.ResponseDigest != aiHostSHA256Hex(raw3) {
		t.Fatalf("media record = %+v", mediaRec)
	}
	if len(mediaRec.MediaDigests) != 2 {
		t.Fatalf("len(MediaDigests) = %d, want 2", len(mediaRec.MediaDigests))
	}
	if mediaRec.MediaDigests[0] != (AIHostMediaDigest{SHA256: wantPNGSHA, Mime: "image/png"}) {
		t.Errorf("MediaDigests[0] = %+v, want sha256=%s mime=image/png", mediaRec.MediaDigests[0], wantPNGSHA)
	}
	if mediaRec.MediaDigests[1] != (AIHostMediaDigest{SHA256: wantPDFSHA, Mime: "application/pdf"}) {
		t.Errorf("MediaDigests[1] = %+v, want sha256=%s mime=application/pdf", mediaRec.MediaDigests[1], wantPDFSHA)
	}

	recJSON, err := json.Marshal(mediaRec)
	if err != nil {
		t.Fatalf("marshal mediaRec: %v", err)
	}
	if strings.Contains(string(recJSON), rawPNGB64) {
		t.Fatalf("call_media record leaked raw base64 bytes: %s", string(recJSON))
	}
	if strings.Contains(string(recJSON), "data:image/png;base64") {
		t.Fatalf("call_media record leaked data URI: %s", string(recJSON))
	}
	if bytes.Contains(recJSON, rawPNG) {
		t.Fatalf("call_media record leaked raw PNG bytes")
	}

	// Verify backend saw sanitized schema & media bytes.
	if len(seen) != 3 || seen[1].Schema != `{"type":"object"}` || seen[2].Media[0].BytesB64 != rawPNGB64 {
		t.Fatalf("backend seen requests mismatch: %+v", seen)
	}
}

func TestAIHostServer_ModelAllowlistRefusal(t *testing.T) {
	var backendCalls atomic.Int32
	srv, err := NewAIHostServer(AIHostServerConfig{
		AllowedModels: []string{"gemini-2.5-flash"},
		Budget:        3,
		Backend: AIHostBackendFunc(func(_ context.Context, req HostAIRequest) (HostAIResponse, error) {
			backendCalls.Add(1)
			return HostAIResponse{OK: true, Output: "ok"}, nil
		}),
	})
	if err != nil {
		t.Fatalf("NewAIHostServer: %v", err)
	}
	defer func() { _ = srv.Close() }()

	// Refused model: not in allowlist.
	resp, _ := sendAIHostNDJSON(t, srv.SocketPath(), HostAIRequest{
		Version: AIHostProtocolVersion,
		Op:      "call",
		Model:   "gpt-5-unauthorized",
		Prompt:  "hello",
	})
	if resp.OK {
		t.Fatalf("expected refusal, got OK response: %+v", resp)
	}
	if resp.ErrorCode != AIHostErrModelNotAllowed {
		t.Fatalf("ErrorCode = %q, want %q", resp.ErrorCode, AIHostErrModelNotAllowed)
	}
	if resp.Retryable == nil || *resp.Retryable {
		t.Fatalf("Retryable = %v, want false", resp.Retryable)
	}
	if backendCalls.Load() != 0 {
		t.Fatalf("backend invoked %d times on refused model, want 0", backendCalls.Load())
	}
	if srv.BudgetRemaining() != 3 || srv.CallsUsed() != 0 {
		t.Fatalf("budget debited on refused model: remaining=%d used=%d, want 3/0", srv.BudgetRemaining(), srv.CallsUsed())
	}

	// Empty model with no DefaultModel is also refused with 0 backend calls and 0 budget debited.
	resp2, _ := sendAIHostNDJSON(t, srv.SocketPath(), HostAIRequest{
		Version: AIHostProtocolVersion,
		Op:      "call",
		Prompt:  "hello without model",
	})
	if resp2.OK || resp2.ErrorCode != AIHostErrModelNotAllowed || resp2.Retryable == nil || *resp2.Retryable {
		t.Fatalf("empty model response = %+v, want non-retryable model_not_allowed", resp2)
	}
	if backendCalls.Load() != 0 || srv.BudgetRemaining() != 3 {
		t.Fatalf("empty model invoked backend=%d or debited budget=%d", backendCalls.Load(), srv.BudgetRemaining())
	}

	// Allowed model still succeeds and uses the intact budget.
	resp3, _ := sendAIHostNDJSON(t, srv.SocketPath(), HostAIRequest{
		Version: AIHostProtocolVersion,
		Op:      "call",
		Model:   "gemini-2.5-flash",
		Prompt:  "allowed call",
	})
	if !resp3.OK || backendCalls.Load() != 1 || srv.BudgetRemaining() != 2 {
		t.Fatalf("allowed call failed: resp=%+v calls=%d rem=%d", resp3, backendCalls.Load(), srv.BudgetRemaining())
	}

	// Verify refused calls were recorded with ok=false, error_code=model_not_allowed.
	recs := srv.Records()
	if len(recs) != 3 || recs[0].OK || recs[0].ErrorCode != AIHostErrModelNotAllowed || !recs[2].OK {
		t.Fatalf("unexpected records after allowlist refusals: %+v", recs)
	}
}

func TestAIHostServer_BudgetCapEnforcement(t *testing.T) {
	if _, err := NewAIHostServer(AIHostServerConfig{
		AllowedModels: []string{"gemini-2.5-flash"},
		Budget:        -1,
		Backend: AIHostBackendFunc(func(_ context.Context, _ HostAIRequest) (HostAIResponse, error) {
			return HostAIResponse{OK: true}, nil
		}),
	}); err == nil {
		t.Fatalf("expected error for negative budget, got nil")
	}

	var backendCalls atomic.Int32
	srv, err := NewAIHostServer(AIHostServerConfig{
		AllowedModels: []string{"gemini-2.5-flash"},
		DefaultModel:  "gemini-2.5-flash",
		Budget:        2,
		Backend: AIHostBackendFunc(func(_ context.Context, req HostAIRequest) (HostAIResponse, error) {
			n := backendCalls.Add(1)
			return HostAIResponse{OK: true, Output: req.Prompt, TokensOut: int(n)}, nil
		}),
	})
	if err != nil {
		t.Fatalf("NewAIHostServer: %v", err)
	}
	defer func() { _ = srv.Close() }()

	// Calls 1 & 2 succeed (using DefaultModel on call 2).
	r1, _ := sendAIHostNDJSON(t, srv.SocketPath(), HostAIRequest{
		Version: AIHostProtocolVersion,
		Op:      "call",
		Model:   "gemini-2.5-flash",
		Prompt:  "first",
	})
	if !r1.OK || r1.Output != "first" {
		t.Fatalf("call 1 = %+v", r1)
	}

	r2, _ := sendAIHostNDJSON(t, srv.SocketPath(), HostAIRequest{
		Version: AIHostProtocolVersion,
		Op:      "call",
		Prompt:  "second",
	})
	if !r2.OK || r2.Output != "second" || r2.Model != "gemini-2.5-flash" {
		t.Fatalf("call 2 = %+v", r2)
	}

	if backendCalls.Load() != 2 || srv.BudgetRemaining() != 0 || srv.CallsUsed() != 2 {
		t.Fatalf("after 2 calls: backend=%d remaining=%d used=%d", backendCalls.Load(), srv.BudgetRemaining(), srv.CallsUsed())
	}

	// Call 3 hits budget_exhausted BEFORE invoking backend.
	r3, _ := sendAIHostNDJSON(t, srv.SocketPath(), HostAIRequest{
		Version: AIHostProtocolVersion,
		Op:      "call",
		Model:   "gemini-2.5-flash",
		Prompt:  "third",
	})
	if r3.OK {
		t.Fatalf("call 3 unexpectedly succeeded: %+v", r3)
	}
	if r3.ErrorCode != AIHostErrBudgetExhausted {
		t.Fatalf("call 3 ErrorCode = %q, want %q", r3.ErrorCode, AIHostErrBudgetExhausted)
	}
	if r3.Retryable == nil || *r3.Retryable {
		t.Fatalf("call 3 Retryable = %v, want false", r3.Retryable)
	}
	if backendCalls.Load() != 2 {
		t.Fatalf("backend invoked on exhausted budget: got %d, want 2", backendCalls.Load())
	}
	if srv.BudgetRemaining() != 0 || srv.CallsUsed() != 2 {
		t.Fatalf("budget drifted after exhaustion: remaining=%d used=%d", srv.BudgetRemaining(), srv.CallsUsed())
	}

	// Zero-budget server fails closed immediately on call 1.
	var zeroCalls atomic.Int32
	zeroSrv, err := NewAIHostServer(AIHostServerConfig{
		AllowedModels: []string{"gemini-2.5-flash"},
		Budget:        0,
		Backend: AIHostBackendFunc(func(_ context.Context, _ HostAIRequest) (HostAIResponse, error) {
			zeroCalls.Add(1)
			return HostAIResponse{OK: true}, nil
		}),
	})
	if err != nil {
		t.Fatalf("NewAIHostServer(budget=0): %v", err)
	}
	defer func() { _ = zeroSrv.Close() }()

	rz, _ := sendAIHostNDJSON(t, zeroSrv.SocketPath(), HostAIRequest{
		Version: AIHostProtocolVersion,
		Op:      "call",
		Model:   "gemini-2.5-flash",
		Prompt:  "blocked",
	})
	if rz.OK || rz.ErrorCode != AIHostErrBudgetExhausted || zeroCalls.Load() != 0 {
		t.Fatalf("zero-budget resp=%+v calls=%d", rz, zeroCalls.Load())
	}
}

func TestAIHostServer_ProtocolErrorsDoNotInvokeBackendOrDebitBudget(t *testing.T) {
	var backendCalls atomic.Int32
	srv, err := NewAIHostServer(AIHostServerConfig{
		AllowedModels:   []string{"gemini-2.5-flash"},
		Budget:          5,
		MaxRequestBytes: 256,
		Backend: AIHostBackendFunc(func(_ context.Context, _ HostAIRequest) (HostAIResponse, error) {
			backendCalls.Add(1)
			return HostAIResponse{OK: true}, nil
		}),
	})
	if err != nil {
		t.Fatalf("NewAIHostServer: %v", err)
	}
	defer func() { _ = srv.Close() }()

	// 1. Malformed JSON.
	r1, _ := sendAIHostRawLine(t, srv.SocketPath(), []byte("{not-json\n"))
	if r1.OK || r1.ErrorCode != AIHostErrProtocolError || r1.Retryable == nil || *r1.Retryable {
		t.Fatalf("malformed JSON resp = %+v", r1)
	}

	// 2. Unsupported version.
	r2, _ := sendAIHostNDJSON(t, srv.SocketPath(), HostAIRequest{
		Version: 99,
		Op:      "call",
		Model:   "gemini-2.5-flash",
		Prompt:  "hi",
	})
	if r2.OK || r2.ErrorCode != AIHostErrProtocolError {
		t.Fatalf("bad version resp = %+v", r2)
	}

	// 3. Unknown op.
	r3, _ := sendAIHostNDJSON(t, srv.SocketPath(), HostAIRequest{
		Version: AIHostProtocolVersion,
		Op:      "rm_rf",
		Model:   "gemini-2.5-flash",
	})
	if r3.OK || r3.ErrorCode != AIHostErrProtocolError {
		t.Fatalf("bad op resp = %+v", r3)
	}

	// 4. Mismatched media SHA-256 vs bytes_b64.
	r4, _ := sendAIHostNDJSON(t, srv.SocketPath(), HostAIRequest{
		Version: AIHostProtocolVersion,
		Op:      "call_media",
		Model:   "gemini-2.5-flash",
		Prompt:  "check",
		Media: []HostAIMediaPart{{
			Mime:     "image/png",
			SHA256:   strings.Repeat("0", 64),
			BytesB64: base64.StdEncoding.EncodeToString([]byte("real-bytes")),
		}},
	})
	if r4.OK || r4.ErrorCode != AIHostErrProtocolError {
		t.Fatalf("mismatched media sha256 resp = %+v", r4)
	}

	// 5. Oversized request line.
	r5, _ := sendAIHostRawLine(t, srv.SocketPath(), append(bytes.Repeat([]byte("a"), 300), '\n'))
	if r5.OK || r5.ErrorCode != AIHostErrProtocolError {
		t.Fatalf("oversized request resp = %+v", r5)
	}

	if backendCalls.Load() != 0 || srv.BudgetRemaining() != 5 {
		t.Fatalf("protocol errors invoked backend=%d or debited budget=%d", backendCalls.Load(), srv.BudgetRemaining())
	}
}

func TestAIHostServer_RecordAndDeterministicReplay(t *testing.T) {
	imgBytes := []byte("fake-png-bytes-for-docparse-page-1")
	imgB64 := base64.StdEncoding.EncodeToString(imgBytes)
	imgSHA := aiHostSHA256Hex(imgBytes)

	var liveCalls atomic.Int32
	liveSrv, err := NewAIHostServer(AIHostServerConfig{
		AllowedModels: []string{"gemini-2.5-flash"},
		Budget:        10,
		Backend: AIHostBackendFunc(func(_ context.Context, req HostAIRequest) (HostAIResponse, error) {
			liveCalls.Add(1)
			switch req.Op {
			case "call":
				return HostAIResponse{
					OK:           true,
					Output:       "live-text:" + req.Prompt,
					FinishReason: "stop",
					Model:        req.Model,
					TokensIn:     10,
					TokensOut:    5,
					CostUSD:      "0.00008",
				}, nil
			case "call_json":
				return HostAIResponse{
					OK:        true,
					Output:    `{"pages":3}`,
					Model:     req.Model,
					TokensIn:  15,
					TokensOut: 7,
				}, nil
			case "call_media":
				return HostAIResponse{
					OK:        true,
					Output:    "Parsed image sha=" + req.Media[0].SHA256[:8],
					Model:     req.Model,
					TokensIn:  200,
					TokensOut: 25,
					CostUSD:   "0.00095",
				}, nil
			default:
				return HostAIResponse{OK: false, ErrorCode: AIHostErrBackendError, Error: "unsupported"}, nil
			}
		}),
	})
	if err != nil {
		t.Fatalf("NewAIHostServer (live): %v", err)
	}

	textReq := HostAIRequest{
		Version: AIHostProtocolVersion,
		Op:      "call",
		Model:   "gemini-2.5-flash",
		Prompt:  "Summarize paragraph 1.",
	}
	jsonReq := HostAIRequest{
		Version: AIHostProtocolVersion,
		Op:      "call_json",
		Model:   "gemini-2.5-flash",
		Prompt:  "Count pages.",
		Schema:  `{"type":"object","properties":{"pages":{"type":"integer"}}}`,
	}
	mediaReq := HostAIRequest{
		Version: AIHostProtocolVersion,
		Op:      "call_media",
		Model:   "gemini-2.5-flash",
		Prompt:  "Describe figure 1.",
		Media: []HostAIMediaPart{{
			Kind:     "image",
			Source:   "data:image/png;base64," + imgB64,
			Mime:     "image/png",
			SHA256:   imgSHA,
			BytesB64: imgB64,
		}},
	}

	liveTextResp, liveTextRaw := sendAIHostNDJSON(t, liveSrv.SocketPath(), textReq)
	liveJSONResp, liveJSONRaw := sendAIHostNDJSON(t, liveSrv.SocketPath(), jsonReq)
	liveMediaResp, liveMediaRaw := sendAIHostNDJSON(t, liveSrv.SocketPath(), mediaReq)
	// Also record a refused call to verify replay fixture loader skips policy refusals cleanly.
	_, _ = sendAIHostNDJSON(t, liveSrv.SocketPath(), HostAIRequest{
		Version: AIHostProtocolVersion,
		Op:      "call",
		Model:   "disallowed-model",
		Prompt:  "should not enter replay table",
	})

	if !liveTextResp.OK || !liveJSONResp.OK || !liveMediaResp.OK {
		t.Fatalf("live calls failed: text=%+v json=%+v media=%+v", liveTextResp, liveJSONResp, liveMediaResp)
	}
	if liveCalls.Load() != 3 {
		t.Fatalf("liveCalls = %d, want 3", liveCalls.Load())
	}

	recorded := liveSrv.Records()
	if err := liveSrv.Close(); err != nil {
		t.Fatalf("close liveSrv: %v", err)
	}

	// Build deterministic offline replay backend directly from recorded call records.
	replayBackend, err := NewReplayAIHostBackend(recorded)
	if err != nil {
		t.Fatalf("NewReplayAIHostBackend: %v", err)
	}
	replaySrv, err := NewAIHostServer(AIHostServerConfig{
		AllowedModels: []string{"gemini-2.5-flash"},
		Budget:        10,
		Backend:       replayBackend,
	})
	if err != nil {
		t.Fatalf("NewAIHostServer (replay): %v", err)
	}
	defer func() { _ = replaySrv.Close() }()

	// Replay text, json, and media calls — byte-identical responses with ZERO live backend calls.
	repTextResp, repTextRaw := sendAIHostNDJSON(t, replaySrv.SocketPath(), textReq)
	if !bytes.Equal(repTextRaw, liveTextRaw) {
		t.Fatalf("replay call bytes mismatch:\ngot:  %s\nwant: %s", repTextRaw, liveTextRaw)
	}
	if repTextResp.Output != liveTextResp.Output {
		t.Fatalf("replay text output mismatch: %+v", repTextResp)
	}

	repJSONResp, repJSONRaw := sendAIHostNDJSON(t, replaySrv.SocketPath(), jsonReq)
	if !bytes.Equal(repJSONRaw, liveJSONRaw) || repJSONResp.Output != liveJSONResp.Output {
		t.Fatalf("replay call_json mismatch:\ngot:  %s\nwant: %s", repJSONRaw, liveJSONRaw)
	}

	repMediaResp, repMediaRaw := sendAIHostNDJSON(t, replaySrv.SocketPath(), mediaReq)
	if !bytes.Equal(repMediaRaw, liveMediaRaw) || repMediaResp.Output != liveMediaResp.Output {
		t.Fatalf("replay call_media mismatch:\ngot:  %s\nwant: %s", repMediaRaw, liveMediaRaw)
	}

	// Digest-only media replay (without resending raw bytes_b64) also hits the exact same fixture!
	digestOnlyMediaReq := HostAIRequest{
		Version: AIHostProtocolVersion,
		Op:      "call_media",
		Model:   "gemini-2.5-flash",
		Prompt:  "Describe figure 1.",
		Media: []HostAIMediaPart{{
			Mime:   "image/png",
			SHA256: imgSHA,
		}},
	}
	_, repDigestOnlyRaw := sendAIHostNDJSON(t, replaySrv.SocketPath(), digestOnlyMediaReq)
	if !bytes.Equal(repDigestOnlyRaw, liveMediaRaw) {
		t.Fatalf("digest-only replay call_media mismatch:\ngot:  %s\nwant: %s", repDigestOnlyRaw, liveMediaRaw)
	}

	// Fail loud on unrecorded prompt.
	missPrompt, _ := sendAIHostNDJSON(t, replaySrv.SocketPath(), HostAIRequest{
		Version: AIHostProtocolVersion,
		Op:      "call",
		Model:   "gemini-2.5-flash",
		Prompt:  "Unrecorded prompt!",
	})
	if missPrompt.OK || missPrompt.ErrorCode != AIHostErrReplayFixtureMiss || missPrompt.Retryable == nil || *missPrompt.Retryable {
		t.Fatalf("unrecorded prompt resp = %+v, want non-retryable replay_fixture_miss", missPrompt)
	}

	// Fail loud on altered media digest (1 byte changed).
	alteredBytes := []byte("fake-png-bytes-for-docparse-page-2")
	alteredB64 := base64.StdEncoding.EncodeToString(alteredBytes)
	missMedia, _ := sendAIHostNDJSON(t, replaySrv.SocketPath(), HostAIRequest{
		Version: AIHostProtocolVersion,
		Op:      "call_media",
		Model:   "gemini-2.5-flash",
		Prompt:  "Describe figure 1.",
		Media: []HostAIMediaPart{{
			Kind:     "image",
			Mime:     "image/png",
			SHA256:   aiHostSHA256Hex(alteredBytes),
			BytesB64: alteredB64,
		}},
	})
	if missMedia.OK || missMedia.ErrorCode != AIHostErrReplayFixtureMiss || missMedia.Retryable == nil || *missMedia.Retryable {
		t.Fatalf("altered media digest resp = %+v, want non-retryable replay_fixture_miss", missMedia)
	}

	// Fail loud on altered media MIME type even with the same bytes.
	missMime, _ := sendAIHostNDJSON(t, replaySrv.SocketPath(), HostAIRequest{
		Version: AIHostProtocolVersion,
		Op:      "call_media",
		Model:   "gemini-2.5-flash",
		Prompt:  "Describe figure 1.",
		Media: []HostAIMediaPart{{
			Mime:     "image/jpeg",
			SHA256:   imgSHA,
			BytesB64: imgB64,
		}},
	})
	if missMime.OK || missMime.ErrorCode != AIHostErrReplayFixtureMiss {
		t.Fatalf("altered media mime resp = %+v, want replay_fixture_miss", missMime)
	}

	// Fail loud on altered JSON schema.
	missSchema, _ := sendAIHostNDJSON(t, replaySrv.SocketPath(), HostAIRequest{
		Version: AIHostProtocolVersion,
		Op:      "call_json",
		Model:   "gemini-2.5-flash",
		Prompt:  "Count pages.",
		Schema:  `{"type":"array"}`,
	})
	if missSchema.OK || missSchema.ErrorCode != AIHostErrReplayFixtureMiss {
		t.Fatalf("altered schema resp = %+v, want replay_fixture_miss", missSchema)
	}

	// Confirm zero live backend calls occurred during the entire replay phase.
	if liveCalls.Load() != 3 {
		t.Fatalf("live backend was called during replay: got %d, want 3", liveCalls.Load())
	}

	// Integrity check: tampered ResponsePayload rejected by NewReplayAIHostBackend.
	tampered := make([]AIHostCallRecord, len(recorded))
	copy(tampered, recorded)
	tampered[0].ResponsePayload = json.RawMessage(`{"ok":true,"output":"tampered"}`)
	if _, err := NewReplayAIHostBackend(tampered); err == nil {
		t.Fatalf("expected error for tampered response_payload digest mismatch, got nil")
	}
}

func TestAIHostServer_ConcurrentConnectionsUnderRace(t *testing.T) {
	const (
		totalClients = 24
		budgetCap    = 10
	)
	var backendCalls atomic.Int32
	srv, err := NewAIHostServer(AIHostServerConfig{
		AllowedModels: []string{"gemini-2.5-flash"},
		Budget:        budgetCap,
		Backend: AIHostBackendFunc(func(_ context.Context, req HostAIRequest) (HostAIResponse, error) {
			backendCalls.Add(1)
			time.Sleep(5 * time.Millisecond)
			return HostAIResponse{
				OK:        true,
				Output:    "ok:" + req.Prompt,
				TokensIn:  5,
				TokensOut: 2,
			}, nil
		}),
	})
	if err != nil {
		t.Fatalf("NewAIHostServer: %v", err)
	}
	defer func() { _ = srv.Close() }()

	var (
		wg          sync.WaitGroup
		okCount     atomic.Int32
		budgetCount atomic.Int32
	)
	wg.Add(totalClients)
	for i := range totalClients {
		go func(idx int) {
			defer wg.Done()
			rawReq, err := json.Marshal(HostAIRequest{
				Version: AIHostProtocolVersion,
				Op:      "call",
				Model:   "gemini-2.5-flash",
				Prompt:  "worker-" + string(rune('a'+(idx%26))),
			})
			if err != nil {
				t.Errorf("worker %d marshal: %v", idx, err)
				return
			}
			resp, _, err := dialAIHostRawLine(srv.SocketPath(), append(rawReq, '\n'))
			if err != nil {
				t.Errorf("worker %d dial: %v", idx, err)
				return
			}
			switch {
			case resp.OK:
				okCount.Add(1)
			case resp.ErrorCode == AIHostErrBudgetExhausted && resp.Retryable != nil && !*resp.Retryable:
				budgetCount.Add(1)
			default:
				t.Errorf("worker %d unexpected response: %+v", idx, resp)
			}
		}(i)
	}
	wg.Wait()

	if okCount.Load() != budgetCap {
		t.Fatalf("okCount = %d, want %d", okCount.Load(), budgetCap)
	}
	if budgetCount.Load() != totalClients-budgetCap {
		t.Fatalf("budgetCount = %d, want %d", budgetCount.Load(), totalClients-budgetCap)
	}
	if backendCalls.Load() != budgetCap {
		t.Fatalf("backendCalls = %d, want %d", backendCalls.Load(), budgetCap)
	}
	if srv.BudgetRemaining() != 0 || srv.CallsUsed() != budgetCap {
		t.Fatalf("remaining=%d used=%d, want 0/%d", srv.BudgetRemaining(), srv.CallsUsed(), budgetCap)
	}

	recs := srv.Records()
	if len(recs) != totalClients {
		t.Fatalf("len(Records) = %d, want %d", len(recs), totalClients)
	}
	for i, r := range recs {
		if r.Seq != i+1 {
			t.Fatalf("Records[%d].Seq = %d, want %d", i, r.Seq, i+1)
		}
	}

	// Also verify concurrent replay safety under -race.
	replayBackend, err := NewReplayAIHostBackend(recs)
	if err != nil {
		t.Fatalf("NewReplayAIHostBackend: %v", err)
	}
	replaySrv, err := NewAIHostServer(AIHostServerConfig{
		AllowedModels: []string{"gemini-2.5-flash"},
		Budget:        len(recs),
		Backend:       replayBackend,
	})
	if err != nil {
		t.Fatalf("NewAIHostServer (concurrent replay): %v", err)
	}
	defer func() { _ = replaySrv.Close() }()

	// Replay every successful prompt concurrently.
	var okPrompts []string
	for _, r := range recs {
		if r.OK {
			var decoded HostAIResponse
			_ = json.Unmarshal(r.ResponsePayload, &decoded)
			okPrompts = append(okPrompts, strings.TrimPrefix(decoded.Output, "ok:"))
		}
	}
	wg.Add(len(okPrompts))
	for _, p := range okPrompts {
		go func(prompt string) {
			defer wg.Done()
			rawReq, err := json.Marshal(HostAIRequest{
				Version: AIHostProtocolVersion,
				Op:      "call",
				Model:   "gemini-2.5-flash",
				Prompt:  prompt,
			})
			if err != nil {
				t.Errorf("concurrent replay(%q) marshal: %v", prompt, err)
				return
			}
			resp, _, err := dialAIHostRawLine(replaySrv.SocketPath(), append(rawReq, '\n'))
			if err != nil {
				t.Errorf("concurrent replay(%q) dial: %v", prompt, err)
				return
			}
			if !resp.OK || resp.Output != "ok:"+prompt {
				t.Errorf("concurrent replay(%q) = %+v", prompt, resp)
			}
		}(p)
	}
	wg.Wait()
}
