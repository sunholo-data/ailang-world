package main

import (
	"bytes"
	"context"
	"crypto/rand"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/sunholo-data/ailang-world/host/connector"
	"github.com/sunholo-data/ailang-world/host/daemon"
	"github.com/sunholo-data/ailang-world/host/hashref"
	"github.com/sunholo-data/ailang-world/host/store"
)

const testInboxesJSON = `[{"name":"mission-world","effect":"TRIAGE","detail":"World mission inbox"},{"name":"design-doc-creator","effect":"DISPATCHES","detail":"Creates a task on sunholo-data/ailang"},{"name":"claude-code","effect":"NOTHING","detail":"Local developer inbox"}]`

type draftFixture struct {
	dir, dbPath, credsPath, binPath string
	daemon                          *daemon.Daemon
	server                          *httptest.Server
}

func newDraftFixturePaths(t *testing.T) (dir, dbPath, credsPath, binPath string) {
	t.Helper()
	dir = t.TempDir()
	dbPath = filepath.Join(dir, "world.db")
	credsPath = filepath.Join(dir, "credentials.db")
	binPath = filepath.Join(dir, "fake-ailang")
	if err := os.WriteFile(binPath, []byte("#!/bin/sh\nexit 0\n"), 0o700); err != nil {
		t.Fatal(err)
	}
	cst, err := store.OpenCredentials(credsPath)
	if err != nil {
		t.Fatalf("OpenCredentials: %v", err)
	}
	_ = cst.Close()
	return dir, dbPath, credsPath, binPath
}

func seedDraftInDB(t *testing.T, dbPath string, draft daemon.MessageDraft) (hashref.HashRef, string) {
	t.Helper()
	st, err := store.Open(dbPath)
	if err != nil {
		t.Fatalf("store.Open: %v", err)
	}
	defer func() { _ = st.Close() }()
	ctx := boundedTestContext(t)
	if draft.Schema == "" {
		draft.Schema = daemon.MessageDraftV1
	}
	if draft.TitleSHA256 == "" {
		draft.TitleSHA256 = hashref.SumSHA256([]byte(draft.Title)).String()
	}
	if draft.BodySHA256 == "" {
		draft.BodySHA256 = hashref.SumSHA256([]byte(draft.Body)).String()
	}
	raw, _ := json.Marshal(draft)
	draftObj := store.Object{
		Hash: hashref.SumSHA256(raw), InterfaceHash: hashref.SumSHA256([]byte(daemon.MessageDraftV1)),
		SemanticID: daemon.MessageDraftV1, Provenance: "test", Payload: raw,
	}
	if err := st.PutObject(ctx, draftObj); err != nil {
		t.Fatalf("PutObject draft: %v", err)
	}
	prevRef, hasPrev, err := st.GetRegistryHead(ctx, daemon.MessageDraftsHeadV1)
	if err != nil {
		t.Fatalf("GetRegistryHead drafts: %v", err)
	}
	prevStr := ""
	if hasPrev {
		prevStr = prevRef.String()
	}
	idxRaw, _ := json.Marshal(daemon.MessageDraftIndexEntry{
		Schema: daemon.MessageDraftsIndexV1, DraftRef: draftObj.Hash.String(),
		Episode: draft.Episode, CreatedAt: draft.CreatedAt, Previous: prevStr,
	})
	idxObj := store.Object{
		Hash: hashref.SumSHA256(idxRaw), InterfaceHash: hashref.SumSHA256([]byte(daemon.MessageDraftsIndexV1)),
		SemanticID: daemon.MessageDraftsIndexV1, Provenance: "test", Payload: idxRaw,
	}
	if err := st.PutObject(ctx, idxObj); err != nil {
		t.Fatalf("PutObject index: %v", err)
	}
	if err := st.CompareAndSetRegistryHead(ctx, daemon.MessageDraftsHeadV1, prevRef, idxObj.Hash); err != nil {
		t.Fatalf("CAS drafts index: %v", err)
	}
	return draftObj.Hash, draftObj.Hash.Digest()
}

func seedSimpleDraft(t *testing.T, dbPath, ep, inbox string) (hashref.HashRef, string) {
	t.Helper()
	now := time.Now().Unix()
	return seedDraftInDB(t, dbPath, daemon.MessageDraft{
		Episode: ep, Connector: "ailang-messages", Inbox: inbox, From: "world:" + ep,
		Title: "Status", Body: "Hello", CreatedAt: now - 10, ExpiresAt: now + 3600,
	})
}

func seedClaimHeadInDB(t *testing.T, dbPath, draftHex, semanticID string, payloadObj any) hashref.HashRef {
	t.Helper()
	st, err := store.Open(dbPath)
	if err != nil {
		t.Fatalf("store.Open: %v", err)
	}
	defer func() { _ = st.Close() }()
	ctx := boundedTestContext(t)
	raw, _ := json.Marshal(payloadObj)
	obj := store.Object{
		Hash: hashref.SumSHA256(raw), InterfaceHash: hashref.SumSHA256([]byte(semanticID)),
		SemanticID: semanticID, Provenance: "test", Payload: raw,
	}
	if err := st.PutObject(ctx, obj); err != nil {
		t.Fatal(err)
	}
	prev, _, err := st.GetRegistryHead(ctx, daemon.MessageDraftClaimHead(draftHex))
	if err != nil {
		t.Fatal(err)
	}
	if err := st.CompareAndSetRegistryHead(ctx, daemon.MessageDraftClaimHead(draftHex), prev, obj.Hash); err != nil {
		t.Fatal(err)
	}
	return obj.Hash
}

func readClaimSnap(t *testing.T, dbPath, draftHex string) draftSnapshot {
	t.Helper()
	snap, err := readDraftSnapshotReadOnly(dbPath, hashref.HashRef{}, draftHex, false)
	if err != nil {
		t.Fatalf("readDraftSnapshotReadOnly: %v", err)
	}
	return snap
}

func startDraftDaemon(t *testing.T, dir, dbPath, credsPath, binPath string) *draftFixture {
	t.Helper()
	d, err := daemon.New(boundedTestContext(t), daemon.Config{
		DBPath: dbPath, CredentialsPath: credsPath, BindHost: daemon.DefaultBindHost, ErrorLog: io.Discard,
	})
	if err != nil {
		t.Fatalf("daemon.New: %v", err)
	}
	srv := httptest.NewServer(d.Handler())
	t.Cleanup(func() { srv.Close(); _ = d.Close() })
	return &draftFixture{dir: dir, dbPath: dbPath, credsPath: credsPath, binPath: binPath, daemon: d, server: srv}
}

func draftTestEnv(ttyReply string, nowFn func() int64) sessionEnv {
	if nowFn == nil {
		nowFn = func() int64 { return time.Now().Unix() }
	}
	return sessionEnv{
		openTerminal: func() (io.ReadWriteCloser, error) {
			if ttyReply == "<no-tty>" {
				return nil, os.ErrNotExist
			}
			return &fakeTerm{r: strings.NewReader(ttyReply)}, nil
		},
		now:    nowFn,
		random: func(b []byte) error { _, err := rand.Read(b); return err },
		after:  time.After,
	}
}

func stubInboxesAndSendRunner(sendFn messagesDraftRunner) messagesDraftRunner {
	return func(ctx context.Context, bin, cwd string, timeout time.Duration, argv []string) ([]byte, []byte, int, error) {
		if len(argv) >= 2 && argv[0] == "messages" && argv[1] == "inboxes" {
			return []byte(testInboxesJSON), nil, 0, nil
		}
		return sendFn(ctx, bin, cwd, timeout, argv)
	}
}

func sendDraftArgs(ref hashref.HashRef, dbPath, credsPath, binPath string) []string {
	return []string{"send-draft", ref.String(), "--db", dbPath, "--credentials-db", credsPath, "--ailang-bin", binPath}
}

// TestSendDraftRequiresTypedYes proves S4b / M19.
func TestSendDraftRequiresTypedYes(t *testing.T) {
	dir, dbPath, credsPath, binPath := newDraftFixturePaths(t)
	draftRef, draftHex := seedSimpleDraft(t, dbPath, "ep-tty", "mission-world")
	f := startDraftDaemon(t, dir, dbPath, credsPath, binPath)

	for _, tc := range []struct{ name, reply string }{
		{"no-tty", "<no-tty>"}, {"empty-enter", "\n"}, {"typed-n", "n\n"}, {"typed-nope", "nope\n"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			sendCalls := 0
			deps := messagesDraftDeps{
				env: draftTestEnv(tc.reply, nil), sendTimeout: messageDraftSendTimeout, newClient: newClient,
				runner: stubInboxesAndSendRunner(func(_ context.Context, _, _ string, _ time.Duration, _ []string) ([]byte, []byte, int, error) {
					sendCalls++
					return []byte("sent"), nil, 0, nil
				}),
			}
			var out, errBuf bytes.Buffer
			if code := runMessages(f.server.URL, sendDraftArgs(draftRef, dbPath, credsPath, binPath), &out, &errBuf, deps); code == exitOK {
				t.Fatalf("%s: exited 0, want refusal", tc.name)
			}
			if sendCalls != 0 || readClaimSnap(t, dbPath, draftHex).hasClaim {
				t.Fatalf("%s: runner=%d or claim written on refusal", tc.name, sendCalls)
			}
		})
	}
}

// TestSendDraftFixedArgv proves S4b / M20.
func TestSendDraftFixedArgv(t *testing.T) {
	dir, dbPath, credsPath, binPath := newDraftFixturePaths(t)
	now := time.Now().Unix()
	draftRef, _ := seedDraftInDB(t, dbPath, daemon.MessageDraft{
		Episode: "ep-argv", Connector: "ailang-messages", Inbox: "mission-world", From: "world:ep-argv",
		Title: "--github", Body: "--type=bug --inputs-file=/etc/passwd", Correlation: "thread-42",
		CreatedAt: now - 10, ExpiresAt: now + 3600,
	})
	f := startDraftDaemon(t, dir, dbPath, credsPath, binPath)

	var gotBin, gotCwd string
	var gotEntries []os.DirEntry
	var gotArgv []string
	var gotTimeout time.Duration
	deps := messagesDraftDeps{
		env: draftTestEnv("y\n", nil), sendTimeout: messageDraftSendTimeout, newClient: newClient,
		runner: stubInboxesAndSendRunner(func(_ context.Context, bin, cwd string, timeout time.Duration, argv []string) ([]byte, []byte, int, error) {
			gotBin, gotCwd, gotTimeout, gotArgv = bin, cwd, timeout, append([]string(nil), argv...)
			gotEntries, _ = os.ReadDir(cwd)
			return []byte(`{"id":"msg-1"}`), nil, 0, nil
		}),
	}
	var out, errBuf bytes.Buffer
	if code := runMessages(f.server.URL, sendDraftArgs(draftRef, dbPath, credsPath, binPath), &out, &errBuf, deps); code != exitOK {
		t.Fatalf("exit %d: %s", code, errBuf.String())
	}
	wantArgv := []string{
		"messages", "send", "--no-envelope", "--from=world:ep-argv", "--title=--github",
		"--correlation=thread-42", "--payload=--type=bug --inputs-file=/etc/passwd", "mission-world",
	}
	if !reflect.DeepEqual(gotArgv, wantArgv) || gotBin != binPath || !filepath.IsAbs(gotCwd) || len(gotEntries) != 0 || gotTimeout != messageDraftSendTimeout {
		t.Fatalf("got argv=%#v bin=%q cwd=%q(%d) timeout=%s", gotArgv, gotBin, gotCwd, len(gotEntries), gotTimeout)
	}
	if !strings.Contains(out.String(), "SENT "+draftRef.String()) {
		t.Fatalf("stdout = %q, want SENT", out.String())
	}
}

// TestSendDraftRefusesDispatchInboxByDefault proves S4b / M21 / D-WORLD-147 B.
func TestSendDraftRefusesDispatchInboxByDefault(t *testing.T) {
	dir, dbPath, credsPath, binPath := newDraftFixturePaths(t)
	draftRef, draftHex := seedSimpleDraft(t, dbPath, "ep-dispatch", "design-doc-creator")
	f := startDraftDaemon(t, dir, dbPath, credsPath, binPath)

	sendCalls := 0
	deps := messagesDraftDeps{
		env: draftTestEnv("y\n", nil), sendTimeout: messageDraftSendTimeout, newClient: newClient,
		runner: stubInboxesAndSendRunner(func(_ context.Context, _, _ string, _ time.Duration, _ []string) ([]byte, []byte, int, error) {
			sendCalls++
			return []byte("sent"), nil, 0, nil
		}),
	}
	var out, errBuf bytes.Buffer
	code := runMessages(f.server.URL, sendDraftArgs(draftRef, dbPath, credsPath, binPath), &out, &errBuf, deps)
	if code == exitOK || !strings.Contains(errBuf.String(), "DISPATCHES") || sendCalls != 0 || readClaimSnap(t, dbPath, draftHex).hasClaim {
		t.Fatalf("DISPATCHES: code=%d calls=%d stderr=%s", code, sendCalls, errBuf.String())
	}
}

// TestSendDraftNoClaimNoRun proves S4b / M24.
func TestSendDraftNoClaimNoRun(t *testing.T) {
	_, dbPath, credsPath, binPath := newDraftFixturePaths(t)
	draftRef, _ := seedSimpleDraft(t, dbPath, "ep-noclaim", "mission-world")

	for _, tc := range []struct {
		name string
		fn   http.HandlerFunc
	}{
		{"claim-500", func(w http.ResponseWriter, _ *http.Request) {
			w.WriteHeader(http.StatusInternalServerError)
			_, _ = w.Write([]byte(`{"error":{"class":"Internal","message":"db busy"}}`))
		}},
		{"claim-409", func(w http.ResponseWriter, _ *http.Request) {
			w.WriteHeader(http.StatusConflict)
			_, _ = w.Write([]byte(`{"error":{"class":"DraftAlreadyClaimed","message":"already claimed"}}`))
		}},
		{"claim-wrong-nonce", func(w http.ResponseWriter, _ *http.Request) {
			w.WriteHeader(http.StatusCreated)
			_ = json.NewEncoder(w).Encode(daemon.MessageDraftClaimResponse{
				Ref:   "sha256:" + strings.Repeat("9", 64),
				Claim: daemon.MessageDraftClaim{Schema: daemon.MessageDraftClaimV1, DraftRef: draftRef.String(), State: "claimed", Nonce: strings.Repeat("0", 64)},
			})
		}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if r.URL.Path == "/v1/health" {
					_ = json.NewEncoder(w).Encode(daemon.HealthResponse{DBPath: dbPath, CredentialsDB: credsPath})
					return
				}
				tc.fn(w, r)
			}))
			defer srv.Close()
			sendCalls := 0
			deps := messagesDraftDeps{
				env: draftTestEnv("y\n", nil), sendTimeout: messageDraftSendTimeout, newClient: newClient,
				runner: stubInboxesAndSendRunner(func(_ context.Context, _, _ string, _ time.Duration, _ []string) ([]byte, []byte, int, error) {
					sendCalls++
					return []byte("sent"), nil, 0, nil
				}),
			}
			var out, errBuf bytes.Buffer
			if code := runMessages(srv.URL, sendDraftArgs(draftRef, dbPath, credsPath, binPath), &out, &errBuf, deps); code == exitOK || sendCalls != 0 {
				t.Fatalf("%s: code=%d calls=%d", tc.name, code, sendCalls)
			}
		})
	}
}

// TestSendDraftSuccessOnlyAfterSentRecorded proves §2.6 step 7.
func TestSendDraftSuccessOnlyAfterSentRecorded(t *testing.T) {
	dir, dbPath, credsPath, binPath := newDraftFixturePaths(t)
	draftRef, _ := seedSimpleDraft(t, dbPath, "ep-outfail", "mission-world")
	f := startDraftDaemon(t, dir, dbPath, credsPath, binPath)

	proxy := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if strings.HasSuffix(r.URL.Path, "/outcome") {
			w.WriteHeader(http.StatusInternalServerError)
			_, _ = w.Write([]byte(`{"error":{"class":"Internal","message":"outcome lost"}}`))
			return
		}
		f.daemon.Handler().ServeHTTP(w, r)
	}))
	defer proxy.Close()

	deps := messagesDraftDeps{
		env: draftTestEnv("y\n", nil), sendTimeout: messageDraftSendTimeout, newClient: newClient,
		runner: stubInboxesAndSendRunner(func(_ context.Context, _, _ string, _ time.Duration, _ []string) ([]byte, []byte, int, error) {
			return []byte(`{"ok":true}`), nil, 0, nil
		}),
	}
	var out, errBuf bytes.Buffer
	code := runMessages(proxy.URL, sendDraftArgs(draftRef, dbPath, credsPath, binPath), &out, &errBuf, deps)
	if code != exitUncertain || strings.Contains(out.String(), "SENT") || !strings.Contains(errBuf.String(), "UNCERTAIN "+draftRef.String()) {
		t.Fatalf("code=%d stdout=%q stderr=%q", code, out.String(), errBuf.String())
	}
}

// TestSendDraftRunnerFailureRecordsUncertain proves §2.6 step 7 / M26.
func TestSendDraftRunnerFailureRecordsUncertain(t *testing.T) {
	dir, dbPath, credsPath, binPath := newDraftFixturePaths(t)
	draftRef, draftHex := seedSimpleDraft(t, dbPath, "ep-runfail", "mission-world")
	f := startDraftDaemon(t, dir, dbPath, credsPath, binPath)

	calls := 0
	deps := messagesDraftDeps{
		env: draftTestEnv("y\n", nil), sendTimeout: messageDraftSendTimeout, newClient: newClient,
		runner: stubInboxesAndSendRunner(func(_ context.Context, _, _ string, _ time.Duration, _ []string) ([]byte, []byte, int, error) {
			calls++
			return nil, []byte("connection reset"), 1, errors.New("exit status 1")
		}),
	}
	var out, errBuf bytes.Buffer
	if code := runMessages(f.server.URL, sendDraftArgs(draftRef, dbPath, credsPath, binPath), &out, &errBuf, deps); code != exitUncertain || calls != 1 {
		t.Fatalf("first run: code=%d calls=%d stderr=%s", code, calls, errBuf.String())
	}
	if snap := readClaimSnap(t, dbPath, draftHex); !snap.hasClaim || snap.claimCode != connector.ClaimStateUncertain {
		t.Fatalf("head = %+v, want uncertain", snap)
	}
	out.Reset()
	errBuf.Reset()
	if code := runMessages(f.server.URL, sendDraftArgs(draftRef, dbPath, credsPath, binPath), &out, &errBuf, deps); code == exitOK || calls != 1 {
		t.Fatalf("retry on uncertain: code=%d calls=%d", code, calls)
	}
}

// TestSendDraftRunnerTimeoutBelowClaimDeadline proves r2 / M33.
func TestSendDraftRunnerTimeoutBelowClaimDeadline(t *testing.T) {
	claimDeadline := time.Duration(daemon.MessageDraftClaimDeadlineSeconds) * time.Second
	if messageDraftSendTimeout != 60*time.Second || messageDraftSendTimeout >= claimDeadline {
		t.Fatalf("messageDraftSendTimeout = %s, want 60s < %s", messageDraftSendTimeout, claimDeadline)
	}
	dir, dbPath, credsPath, binPath := newDraftFixturePaths(t)
	draftRef, draftHex := seedSimpleDraft(t, dbPath, "ep-timeout", "mission-world")
	f := startDraftDaemon(t, dir, dbPath, credsPath, binPath)

	// Refusal control: sendTimeout >= claimDeadline fails closed.
	var out0, err0 bytes.Buffer
	if code := runMessages(f.server.URL, sendDraftArgs(draftRef, dbPath, credsPath, binPath), &out0, &err0, messagesDraftDeps{
		env: draftTestEnv("y\n", nil), sendTimeout: claimDeadline, newClient: newClient,
		runner: stubInboxesAndSendRunner(func(_ context.Context, _, _ string, _ time.Duration, _ []string) ([]byte, []byte, int, error) {
			return nil, nil, 0, nil
		}),
	}); code == exitOK {
		t.Fatal("sendTimeout == claimDeadline accepted")
	}

	// Real hanging child killed via defaultMessagesDraftRunner (toolprobe.OutputEnvBoundedTimeout).
	hangBin := filepath.Join(dir, "hang-ailang")
	script := "#!/bin/sh\nif [ \"$2\" = \"inboxes\" ]; then printf '%s' '" + testInboxesJSON + "'; exit 0; fi\nsleep 30\n"
	if err := os.WriteFile(hangBin, []byte(script), 0o700); err != nil {
		t.Fatal(err)
	}
	var out, errBuf bytes.Buffer
	start := time.Now()
	code := runMessages(f.server.URL, sendDraftArgs(draftRef, dbPath, credsPath, hangBin), &out, &errBuf, messagesDraftDeps{
		env: draftTestEnv("y\n", nil), sendTimeout: 150 * time.Millisecond, newClient: newClient, runner: defaultMessagesDraftRunner,
	})
	if code != exitUncertain || time.Since(start) > 10*time.Second {
		t.Fatalf("hanging runner: code=%d elapsed=%s stderr=%s", code, time.Since(start), errBuf.String())
	}
	snap := readClaimSnap(t, dbPath, draftHex)
	if !snap.hasClaim || snap.claimCode != connector.ClaimStateUncertain || snap.outcome == nil || !strings.Contains(snap.outcome.Reason, "timed out") {
		t.Fatalf("timeout outcome = %+v, want uncertain timed out", snap)
	}
}

// TestReconcileDraftOnlyFromUncertain proves §2.6 reconciliation rules.
func TestReconcileDraftOnlyFromUncertain(t *testing.T) {
	dir, dbPath, credsPath, binPath := newDraftFixturePaths(t)
	now := time.Now().Unix()

	refUnsent, _ := seedSimpleDraft(t, dbPath, "ep-r1", "mission-world")
	refActive, hexActive := seedSimpleDraft(t, dbPath, "ep-r2", "mission-world")
	refExpiredClaim, hexExpiredClaim := seedSimpleDraft(t, dbPath, "ep-r3", "mission-world")
	refUncertain, hexUncertain := seedSimpleDraft(t, dbPath, "ep-r4", "mission-world")
	refSent, hexSent := seedSimpleDraft(t, dbPath, "ep-r5", "mission-world")

	seedClaimHeadInDB(t, dbPath, hexActive, daemon.MessageDraftClaimV1, daemon.MessageDraftClaim{
		Schema: daemon.MessageDraftClaimV1, DraftRef: refActive.String(), State: "claimed",
		Operator: "operator:terminal", Nonce: strings.Repeat("a", 64), ClaimedAt: now, Deadline: now + 120,
	})
	seedClaimHeadInDB(t, dbPath, hexExpiredClaim, daemon.MessageDraftClaimV1, daemon.MessageDraftClaim{
		Schema: daemon.MessageDraftClaimV1, DraftRef: refExpiredClaim.String(), State: "claimed",
		Operator: "operator:terminal", Nonce: strings.Repeat("b", 64), ClaimedAt: now - 200, Deadline: now - 80,
	})
	uClaim := seedClaimHeadInDB(t, dbPath, hexUncertain, daemon.MessageDraftClaimV1, daemon.MessageDraftClaim{
		Schema: daemon.MessageDraftClaimV1, DraftRef: refUncertain.String(), State: "claimed",
		Operator: "operator:terminal", Nonce: strings.Repeat("c", 64), ClaimedAt: now - 20, Deadline: now + 100,
	})
	seedClaimHeadInDB(t, dbPath, hexUncertain, daemon.MessageDraftOutcomeV1, daemon.MessageDraftOutcome{
		Schema: daemon.MessageDraftOutcomeV1, DraftRef: refUncertain.String(), Previous: uClaim.String(),
		State: "uncertain", RC: 1, Reason: "boom", Operator: "operator:terminal", At: now - 10,
	})
	sClaim := seedClaimHeadInDB(t, dbPath, hexSent, daemon.MessageDraftClaimV1, daemon.MessageDraftClaim{
		Schema: daemon.MessageDraftClaimV1, DraftRef: refSent.String(), State: "claimed",
		Operator: "operator:terminal", Nonce: strings.Repeat("d", 64), ClaimedAt: now - 20, Deadline: now + 100,
	})
	seedClaimHeadInDB(t, dbPath, hexSent, daemon.MessageDraftOutcomeV1, daemon.MessageDraftOutcome{
		Schema: daemon.MessageDraftOutcomeV1, DraftRef: refSent.String(), Previous: sClaim.String(),
		State: "sent", RC: 0, Operator: "operator:terminal", At: now - 10,
	})

	f := startDraftDaemon(t, dir, dbPath, credsPath, binPath)
	runnerCalls := 0
	deps := messagesDraftDeps{
		env: draftTestEnv("y\n", nil), sendTimeout: messageDraftSendTimeout, newClient: newClient,
		runner: func(_ context.Context, _, _ string, _ time.Duration, _ []string) ([]byte, []byte, int, error) {
			runnerCalls++
			return nil, nil, 0, nil
		},
	}

	for _, ref := range []hashref.HashRef{refUnsent, refActive, refSent} {
		var out, errBuf bytes.Buffer
		if code := runMessages(f.server.URL, []string{"reconcile-draft", ref.String(), "--not-sent", "--note", "checked", "--db", dbPath, "--credentials-db", credsPath}, &out, &errBuf, deps); code == exitOK {
			t.Fatalf("reconcile succeeded on forbidden ref %s", ref)
		}
	}
	var out, errBuf bytes.Buffer
	if code := runMessages(f.server.URL, []string{"reconcile-draft", refUncertain.String(), "--not-sent", "--note", "verified absent", "--db", dbPath, "--credentials-db", credsPath}, &out, &errBuf, deps); code != exitOK || !strings.Contains(out.String(), "RECONCILED "+refUncertain.String()+" verdict=not-sent") {
		t.Fatalf("reconcile uncertain: code=%d out=%q err=%q", code, out.String(), errBuf.String())
	}
	out.Reset()
	errBuf.Reset()
	if code := runMessages(f.server.URL, []string{"reconcile-draft", refUncertain.String(), "--sent", "--note", "again", "--db", dbPath, "--credentials-db", credsPath}, &out, &errBuf, deps); code == exitOK {
		t.Fatal("reconcile on reconciled draft succeeded")
	}
	out.Reset()
	errBuf.Reset()
	if code := runMessages(f.server.URL, []string{"reconcile-draft", refExpiredClaim.String(), "--sent", "--note", "saw in inbox", "--db", dbPath, "--credentials-db", credsPath}, &out, &errBuf, deps); code != exitOK || !strings.Contains(out.String(), "RECONCILED "+refExpiredClaim.String()+" verdict=sent") {
		t.Fatalf("reconcile expired claim: code=%d out=%q err=%q", code, out.String(), errBuf.String())
	}
	if runnerCalls != 0 {
		t.Fatalf("reconcile-draft called runner %d times, want 0", runnerCalls)
	}
}

// TestHelperSendDraft is the cross-process helper entry point (§6).
func TestHelperSendDraft(t *testing.T) {
	if os.Getenv("WORLD_HELPER_SEND_DRAFT") != "1" {
		return
	}
	counterFile := os.Getenv("WORLD_HELPER_COUNTER")
	deps := messagesDraftDeps{
		env: draftTestEnv("y\n", nil), sendTimeout: messageDraftSendTimeout, newClient: newClient,
		runner: stubInboxesAndSendRunner(func(_ context.Context, _, _ string, _ time.Duration, _ []string) ([]byte, []byte, int, error) {
			f, err := os.OpenFile(counterFile, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o600)
			if err != nil {
				return nil, nil, 1, err
			}
			_, _ = fmt.Fprintf(f, "sent pid=%d\n", os.Getpid())
			_ = f.Close()
			return []byte(`{"id":"msg-sent"}`), nil, 0, nil
		}),
	}
	if os.Getenv("WORLD_HELPER_CRASH_AFTER_RUNNER") == "1" {
		deps.afterRunner = func() { os.Exit(137) }
	}
	code := runMessages(os.Getenv("WORLD_HELPER_ADDR"),
		[]string{"send-draft", os.Getenv("WORLD_HELPER_REF"), "--db", os.Getenv("WORLD_HELPER_DB"), "--credentials-db", os.Getenv("WORLD_HELPER_CREDS"), "--ailang-bin", os.Getenv("WORLD_HELPER_BIN")},
		os.Stdout, os.Stderr, deps)
	os.Exit(code)
}

func runHelperSendDraftProcess(t *testing.T, addr, dbPath, credsPath, binPath, draftRef, counterFile string, crashAfter bool) (int, string) {
	t.Helper()
	cmd := exec.Command(os.Args[0], "-test.run=^TestHelperSendDraft$")
	cmd.Env = append(os.Environ(),
		"WORLD_HELPER_SEND_DRAFT=1", "WORLD_HELPER_ADDR="+addr, "WORLD_HELPER_DB="+dbPath,
		"WORLD_HELPER_CREDS="+credsPath, "WORLD_HELPER_BIN="+binPath,
		"WORLD_HELPER_REF="+draftRef, "WORLD_HELPER_COUNTER="+counterFile,
	)
	if crashAfter {
		cmd.Env = append(cmd.Env, "WORLD_HELPER_CRASH_AFTER_RUNNER=1")
	}
	out, err := cmd.CombinedOutput()
	if err == nil {
		return 0, string(out)
	}
	var ee *exec.ExitError
	if errors.As(err, &ee) {
		return ee.ExitCode(), string(out)
	}
	t.Fatalf("exec helper: %v\n%s", err, string(out))
	return -1, string(out)
}

func countLinesFile(t *testing.T, path string) int {
	t.Helper()
	raw, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		return 0
	}
	if err != nil {
		t.Fatal(err)
	}
	if s := strings.TrimSpace(string(raw)); s != "" {
		return len(strings.Split(s, "\n"))
	}
	return 0
}

// TestSendDraftConcurrentProcessesRunOnce proves §6 / M22 across two OS processes.
func TestSendDraftConcurrentProcessesRunOnce(t *testing.T) {
	dir, dbPath, credsPath, binPath := newDraftFixturePaths(t)
	draftRef, _ := seedSimpleDraft(t, dbPath, "ep-xproc-race", "mission-world")
	f := startDraftDaemon(t, dir, dbPath, credsPath, binPath)
	counterFile := filepath.Join(dir, "counter.log")

	type res struct {
		code int
		out  string
	}
	results := make([]res, 2)
	start := make(chan struct{})
	var wg sync.WaitGroup
	for i := 0; i < 2; i++ {
		wg.Add(1)
		go func(idx int) {
			defer wg.Done()
			<-start
			c, o := runHelperSendDraftProcess(t, f.server.URL, dbPath, credsPath, binPath, draftRef.String(), counterFile, false)
			results[idx] = res{c, o}
		}(i)
	}
	close(start)
	wg.Wait()

	okCount, alreadyClaimed := 0, 0
	for _, r := range results {
		if r.code == 0 {
			okCount++
		} else if strings.Contains(r.out, "DraftAlreadyClaimed") {
			alreadyClaimed++
		}
	}
	if count := countLinesFile(t, counterFile); count != 1 || okCount != 1 || alreadyClaimed != 1 {
		t.Fatalf("counter=%d ok=%d alreadyClaimed=%d\nr0=(%d) %s\nr1=(%d) %s", count, okCount, alreadyClaimed, results[0].code, results[0].out, results[1].code, results[1].out)
	}
}

// TestSendDraftCrashAfterRunnerSuccessLeavesUncertain proves §6 / M26.
func TestSendDraftCrashAfterRunnerSuccessLeavesUncertain(t *testing.T) {
	dir, dbPath, credsPath, binPath := newDraftFixturePaths(t)
	draftRef, draftHex := seedSimpleDraft(t, dbPath, "ep-xproc-crash", "mission-world")
	f := startDraftDaemon(t, dir, dbPath, credsPath, binPath)
	counterFile := filepath.Join(dir, "counter.log")

	code, out := runHelperSendDraftProcess(t, f.server.URL, dbPath, credsPath, binPath, draftRef.String(), counterFile, true)
	if code != 137 || countLinesFile(t, counterFile) != 1 {
		t.Fatalf("crash helper: code=%d counter=%d\n%s", code, countLinesFile(t, counterFile), out)
	}
	if snap := readClaimSnap(t, dbPath, draftHex); !snap.hasClaim || snap.claimCode != connector.ClaimStateClaimed {
		t.Fatalf("head after crash = %+v, want claimed", snap)
	}

	var listOut, listErr bytes.Buffer
	listDeps := messagesDraftDeps{
		env: draftTestEnv("n\n", func() int64 { return time.Now().Unix() + daemon.MessageDraftClaimDeadlineSeconds + 10 }), newClient: newClient,
	}
	if lCode := runMessages(f.server.URL, []string{"drafts", "--db", dbPath, "--episode", "ep-xproc-crash", "--json"}, &listOut, &listErr, listDeps); lCode != exitOK {
		t.Fatalf("drafts exit %d: %s", lCode, listErr.String())
	}
	var listed messageDraftListOutput
	if err := json.Unmarshal(listOut.Bytes(), &listed); err != nil || len(listed.Drafts) != 1 || listed.Drafts[0].State != "uncertain" {
		t.Fatalf("listed drafts past deadline = %+v (err=%v), want 1 uncertain", listed.Drafts, err)
	}

	code2, out2 := runHelperSendDraftProcess(t, f.server.URL, dbPath, credsPath, binPath, draftRef.String(), counterFile, false)
	if code2 == 0 || !strings.Contains(out2, "DraftAlreadyClaimed") || countLinesFile(t, counterFile) != 1 {
		t.Fatalf("retry after crash: code=%d counter=%d out=%s", code2, countLinesFile(t, counterFile), out2)
	}
}

// TestSendDraftRestartKeepsClaim proves §6 / M27 across daemon restart.
func TestSendDraftRestartKeepsClaim(t *testing.T) {
	dir, dbPath, credsPath, binPath := newDraftFixturePaths(t)
	draftRef, _ := seedSimpleDraft(t, dbPath, "ep-xproc-restart", "mission-world")
	counterFile := filepath.Join(dir, "counter.log")

	d1, err := daemon.New(boundedTestContext(t), daemon.Config{
		DBPath: dbPath, CredentialsPath: credsPath, BindHost: daemon.DefaultBindHost, ErrorLog: io.Discard,
	})
	if err != nil {
		t.Fatalf("daemon #1 New: %v", err)
	}
	srv1 := httptest.NewServer(d1.Handler())
	code1, out1 := runHelperSendDraftProcess(t, srv1.URL, dbPath, credsPath, binPath, draftRef.String(), counterFile, true)
	srv1.Close()
	if err := d1.Close(); err != nil {
		t.Fatalf("daemon #1 Close: %v", err)
	}
	if code1 != 137 || countLinesFile(t, counterFile) != 1 {
		t.Fatalf("before restart: code=%d counter=%d\n%s", code1, countLinesFile(t, counterFile), out1)
	}

	f2 := startDraftDaemon(t, dir, dbPath, credsPath, binPath)
	code2, out2 := runHelperSendDraftProcess(t, f2.server.URL, dbPath, credsPath, binPath, draftRef.String(), counterFile, false)
	if code2 == 0 || !strings.Contains(out2, "DraftAlreadyClaimed") || countLinesFile(t, counterFile) != 1 {
		t.Fatalf("after restart: code=%d counter=%d out=%s", code2, countLinesFile(t, counterFile), out2)
	}
}
