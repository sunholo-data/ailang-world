package main

// Row 273 Phase 3 S4b (w-agent-messages-read-and-draft.md §§2.6, 6, 9, 10):
// Attended operator CLI verbs: `messages drafts`, `messages send-draft`, `messages reconcile-draft`.

import (
	"bytes"
	"context"
	"encoding/hex"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/sunholo-data/ailang-world/host/connector"
	"github.com/sunholo-data/ailang-world/host/daemon"
	"github.com/sunholo-data/ailang-world/host/hashref"
	"github.com/sunholo-data/ailang-world/host/store"
	"github.com/sunholo-data/ailang-world/host/toolprobe"
	"github.com/sunholo-data/ailang-world/host/verbs"
)

const (
	// messageDraftSendTimeout bounds `ailang messages send` strictly below the 120 s claim deadline (r2, M33).
	messageDraftSendTimeout = 60 * time.Second
	messageDraftInboxesWait = 30 * time.Second
	messageDraftHTTPBudget  = 15 * time.Second
	messageDraftReadBudget  = 10 * time.Second
	exitUncertain           = 3
	maxMessageDraftsWalk    = 500
	messageDraftsStdoutCap  = 1 << 20
	messageDraftsStderrCap  = 64 << 10
)

const messagesHelp = `usage: ailang-worldd [--addr <url>] messages <drafts|send-draft|reconcile-draft> [flags]

Subcommands:
  drafts [--db <path>] [--episode <ep>] [--json]
      List persisted agent message drafts (read-only) with live claim status.
  send-draft <ref> [--db <path>] [--credentials-db <path>] [--ailang-bin <path>]
      ATTENDED: review a draft, confirm with typed y, claim single-use send authority
      via the daemon, run pinned ailang with fixed argv and empty cwd (<60 s), record outcome.
      DISPATCHES inboxes are refused by default (D-WORLD-147).
  reconcile-draft <ref> --sent|--not-sent --note <text> [--db <path>] [--credentials-db <path>]
      ATTENDED: reconcile an uncertain draft (or expired claim past 120 s). Never runs send.
`

type messagesDraftRunner func(ctx context.Context, bin, cwd string, timeout time.Duration, argv []string) (stdout, stderr []byte, rc int, err error)

type messagesDraftDeps struct {
	env         sessionEnv
	runner      messagesDraftRunner
	sendTimeout time.Duration
	newClient   func(addr string) *client
	afterRunner func() // test-only hook between runner exit and outcome POST
}

func defaultMessagesDraftDeps() messagesDraftDeps {
	return messagesDraftDeps{
		env:         realSessionEnv(),
		runner:      defaultMessagesDraftRunner,
		sendTimeout: messageDraftSendTimeout,
		newClient:   newClient,
	}
}

func defaultMessagesDraftRunner(ctx context.Context, bin, cwd string, timeout time.Duration, argv []string) ([]byte, []byte, int, error) {
	if !filepath.IsAbs(bin) {
		return nil, nil, -1, fmt.Errorf("ailang binary %q must be an absolute path", bin)
	}
	if cwd == "" || !filepath.IsAbs(cwd) {
		return nil, nil, -1, fmt.Errorf("send cwd %q must be an absolute path", cwd)
	}
	runCtx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()
	out, errOut, err := toolprobe.OutputEnvBoundedTimeout(runCtx, timeout, bin, cwd, os.Environ(), messageDraftsStdoutCap, messageDraftsStderrCap, argv...)
	if err == nil {
		return out, errOut, 0, nil
	}
	if errors.Is(runCtx.Err(), context.DeadlineExceeded) {
		return out, errOut, -1, fmt.Errorf("%w: %v", context.DeadlineExceeded, err)
	}
	rc := -1
	var exitCoder interface{ ExitCode() int }
	if errors.As(err, &exitCoder) {
		rc = exitCoder.ExitCode()
	}
	return out, errOut, rc, err
}

func defaultPinnedMessagesBin() string {
	if envBin := strings.TrimSpace(os.Getenv("WORLD_TOOL_AILANG_BIN")); envBin != "" && filepath.IsAbs(envBin) {
		return envBin
	}
	return filepath.Join(defaultWorldPaths().toolsDir, toolRelease(), "ailang")
}

func runMessages(addr string, args []string, stdout, stderr io.Writer, deps messagesDraftDeps) int {
	if len(args) == 0 || args[0] == "--help" || args[0] == "-help" || args[0] == "-h" || args[0] == "help" {
		fmt.Fprint(stdout, messagesHelp)
		return exitOK
	}
	switch args[0] {
	case "drafts":
		return runMessagesDrafts(addr, args[1:], stdout, stderr, deps)
	case "send-draft":
		return runMessagesSendDraft(addr, args[1:], stdout, stderr, deps)
	case "reconcile-draft":
		return runMessagesReconcileDraft(addr, args[1:], stdout, stderr, deps)
	default:
		fmt.Fprintf(stderr, "ailang-worldd messages: unknown subcommand %q (want drafts, send-draft, or reconcile-draft)\n", args[0])
		return exitUsage
	}
}

func normalizeDraftRef(raw string) (hashref.HashRef, string, error) {
	s := strings.TrimSpace(raw)
	if !strings.HasPrefix(s, "sha256:") {
		s = "sha256:" + s
	}
	ref, err := hashref.Parse(s)
	if err != nil {
		return hashref.HashRef{}, "", fmt.Errorf("invalid draft ref %q: expected sha256:<64-hex>", raw)
	}
	return ref, ref.Digest(), nil
}

// buildSendDraftArgv builds the fixed flags-first argv for `ailang messages send` (§2.6 step 6, M20).
func buildSendDraftArgv(draft daemon.MessageDraft) []string {
	argv := []string{"messages", "send", "--no-envelope", "--from=" + draft.From, "--title=" + draft.Title}
	if draft.Correlation != "" {
		argv = append(argv, "--correlation="+draft.Correlation)
	}
	return append(argv, "--payload="+draft.Body, draft.Inbox)
}

type messageDraftListItem struct {
	DraftRef    string `json:"draft_ref"`
	Episode     string `json:"episode"`
	Inbox       string `json:"inbox"`
	From        string `json:"from"`
	Title       string `json:"title"`
	State       string `json:"state"`
	CreatedAt   int64  `json:"created_at"`
	ExpiresAt   int64  `json:"expires_at"`
	Deadline    int64  `json:"deadline,omitempty"`
	BodySHA256  string `json:"body_sha256"`
	TitleSHA256 string `json:"title_sha256"`
	Verdict     string `json:"verdict,omitempty"`
	Reason      string `json:"reason,omitempty"`
}

type messageDraftListOutput struct {
	Drafts    []messageDraftListItem `json:"drafts"`
	Truncated bool                   `json:"truncated"`
}

func resolveDraftsStorePaths(addr, dbFlag, credsFlag string, needDaemon bool, newCli func(string) *client) (string, string, error) {
	dbPath, credsPath := strings.TrimSpace(dbFlag), strings.TrimSpace(credsFlag)
	if !needDaemon {
		if dbPath == "" {
			dbPath = defaultWorldPaths().db
		}
		return dbPath, credsPath, nil
	}
	ctx, cancel := budgetContext(messageDraftReadBudget)
	defer cancel()
	status, _, body, err := newCli(addr).doRequest(ctx, http.MethodGet, "/v1/health", nil, nil)
	if err != nil {
		return "", "", fmt.Errorf("contact serving daemon at %s: %w", addr, err)
	}
	if status != http.StatusOK {
		return "", "", fmt.Errorf("GET /v1/health returned HTTP %d: %s", status, strings.TrimSpace(string(body)))
	}
	var h daemon.HealthResponse
	if err := json.Unmarshal(body, &h); err != nil {
		return "", "", fmt.Errorf("decode /v1/health: %w", err)
	}
	if dbPath == "" {
		dbPath = h.DBPath
	} else if same, _ := store.SameDatabase(h.DBPath, dbPath); !same {
		return "", "", fmt.Errorf("daemon serves store %s, not %s", h.DBPath, dbPath)
	}
	if credsPath == "" {
		if h.CredentialsDB != "" {
			credsPath = h.CredentialsDB
		} else if dbPath != "" {
			if credsPath, err = credentialsFor(dbPath, ""); err != nil {
				return "", "", err
			}
		}
	} else if h.CredentialsDB != "" {
		if same, _ := store.SameDatabase(h.CredentialsDB, credsPath); !same {
			return "", "", fmt.Errorf("daemon serves credentials store %s, not %s", h.CredentialsDB, credsPath)
		}
	}
	return dbPath, credsPath, nil
}

type draftSnapshot struct {
	draft      *daemon.MessageDraft
	hasClaim   bool
	claimCode  int
	claimState string
	claim      *daemon.MessageDraftClaim
	outcome    *daemon.MessageDraftOutcome
}

func readDraftSnapshotReadOnly(dbPath string, draftRef hashref.HashRef, draftHex string, needDraft bool) (draftSnapshot, error) {
	st, err := store.OpenReadOnly(dbPath)
	if err != nil {
		return draftSnapshot{}, fmt.Errorf("open store %q read-only: %w", dbPath, err)
	}
	defer func() { _ = st.Close() }()
	ctx, cancel := budgetContext(messageDraftReadBudget)
	defer cancel()

	var snap draftSnapshot
	if needDraft {
		obj, found, err := st.GetObject(ctx, draftRef)
		if err != nil {
			return snap, fmt.Errorf("read draft %s: %w", draftRef, err)
		}
		if !found || obj.SemanticID != daemon.MessageDraftV1 {
			return snap, os.ErrNotExist
		}
		var d daemon.MessageDraft
		if err := json.Unmarshal(obj.Payload, &d); err != nil {
			return snap, fmt.Errorf("decode draft %s: %w", draftRef, err)
		}
		snap.draft = &d
	}
	headRef, exists, err := st.GetRegistryHead(ctx, daemon.MessageDraftClaimHead(draftHex))
	if err != nil {
		return snap, fmt.Errorf("read claim head: %w", err)
	}
	if exists {
		snap.hasClaim = true
		cObj, ok, err := st.GetObject(ctx, headRef)
		if err != nil || !ok {
			return snap, fmt.Errorf("read claim head object %s: ok=%v err=%v", headRef, ok, err)
		}
		code, name, c, o, err := daemon.MessageDraftClaimStateFromObject(cObj)
		if err != nil {
			return snap, err
		}
		snap.claimCode, snap.claimState, snap.claim, snap.outcome = code, name, c, o
	}
	return snap, nil
}

func displayDraftState(ctx context.Context, st *store.Store, draftHex string, draft daemon.MessageDraft, now int64) (string, int64, string, string, error) {
	headRef, exists, err := st.GetRegistryHead(ctx, daemon.MessageDraftClaimHead(draftHex))
	if err != nil {
		return "", 0, "", "", err
	}
	if !exists {
		if draft.ExpiresAt <= now {
			return "expired", 0, "", "", nil
		}
		return "unsent", 0, "", "", nil
	}
	obj, ok, err := st.GetObject(ctx, headRef)
	if err != nil || !ok {
		return "uncertain", 0, "", "claim head object missing", err
	}
	code, name, claim, outcome, err := daemon.MessageDraftClaimStateFromObject(obj)
	if err != nil {
		return "uncertain", 0, "", err.Error(), nil
	}
	if code == connector.ClaimStateClaimed && claim != nil {
		if now >= claim.Deadline {
			return "uncertain", claim.Deadline, "", "claim deadline elapsed", nil
		}
		return "sending", claim.Deadline, "", "", nil
	}
	if outcome != nil {
		return name, 0, outcome.Verdict, outcome.Reason, nil
	}
	return name, 0, "", "", nil
}

func runMessagesDrafts(addr string, args []string, stdout, stderr io.Writer, deps messagesDraftDeps) int {
	fs := flag.NewFlagSet("ailang-worldd messages drafts", flag.ContinueOnError)
	fs.SetOutput(stderr)
	fs.Usage = func() {}
	dbFlag := fs.String("db", "", "world store database path")
	episodeFilter := fs.String("episode", "", "filter drafts by episode id")
	asJSON := fs.Bool("json", false, "emit JSON output")
	pos, err := verbs.ParseInterleaved(fs, args)
	if errors.Is(err, flag.ErrHelp) {
		fmt.Fprint(stdout, messagesHelp)
		return exitOK
	}
	if err != nil || len(pos) > 0 {
		if err == nil {
			fmt.Fprintf(stderr, "ailang-worldd messages drafts: unexpected argument %q\n", pos[0])
		}
		return exitUsage
	}

	dbPath, _, err := resolveDraftsStorePaths(addr, *dbFlag, "", false, deps.newClient)
	if err != nil {
		fmt.Fprintf(stderr, "ailang-worldd messages drafts: %v\n", err)
		return exitUsage
	}
	st, err := store.OpenReadOnly(dbPath)
	if err != nil {
		fmt.Fprintf(stderr, "ailang-worldd messages drafts: open %q read-only: %v\n", dbPath, err)
		return exitFatal
	}
	defer func() { _ = st.Close() }()

	ctx, cancel := budgetContext(messageDraftReadBudget)
	defer cancel()
	now := deps.env.now()
	cutoff := now - daemon.MessageDraftTTLSeconds
	out := messageDraftListOutput{Drafts: []messageDraftListItem{}}

	curRef, ok, err := st.GetRegistryHead(ctx, daemon.MessageDraftsHeadV1)
	if err != nil {
		fmt.Fprintf(stderr, "ailang-worldd messages drafts: read index head: %v\n", err)
		return exitFatal
	}
	seen := map[string]bool{}
	for walked := 0; ok && !curRef.IsZero(); walked++ {
		if seen[curRef.String()] {
			break
		}
		if walked >= maxMessageDraftsWalk {
			out.Truncated = true
			break
		}
		seen[curRef.String()] = true
		idxObj, found, err := st.GetObject(ctx, curRef)
		if err != nil || !found || idxObj.SemanticID != daemon.MessageDraftsIndexV1 {
			break
		}
		var entry daemon.MessageDraftIndexEntry
		if json.Unmarshal(idxObj.Payload, &entry) != nil || (entry.CreatedAt > 0 && entry.CreatedAt < cutoff) {
			break
		}
		if *episodeFilter == "" || entry.Episode == *episodeFilter {
			if dRef, dHex, err := normalizeDraftRef(entry.DraftRef); err == nil {
				if dObj, dFound, dErr := st.GetObject(ctx, dRef); dErr == nil && dFound && dObj.SemanticID == daemon.MessageDraftV1 {
					var draft daemon.MessageDraft
					if json.Unmarshal(dObj.Payload, &draft) == nil {
						if state, dl, verdict, reason, sErr := displayDraftState(ctx, st, dHex, draft, now); sErr == nil {
							out.Drafts = append(out.Drafts, messageDraftListItem{
								DraftRef: dRef.String(), Episode: draft.Episode, Inbox: draft.Inbox, From: draft.From,
								Title: draft.Title, State: state, CreatedAt: draft.CreatedAt, ExpiresAt: draft.ExpiresAt,
								Deadline: dl, BodySHA256: draft.BodySHA256, TitleSHA256: draft.TitleSHA256,
								Verdict: verdict, Reason: reason,
							})
						}
					}
				}
			}
		}
		if entry.Previous == "" {
			break
		}
		if curRef, err = hashref.Parse(entry.Previous); err != nil {
			break
		}
	}

	if *asJSON {
		enc := json.NewEncoder(stdout)
		enc.SetIndent("", "  ")
		_ = enc.Encode(out)
		return exitOK
	}
	if len(out.Drafts) == 0 {
		fmt.Fprintln(stdout, "no message drafts")
		return exitOK
	}
	for _, d := range out.Drafts {
		fmt.Fprintf(stdout, "%-10s %s  ep=%s  inbox=%s  title=%q\n", d.State, d.DraftRef, d.Episode, d.Inbox, d.Title)
	}
	if out.Truncated {
		fmt.Fprintf(stdout, "(truncated at %d entries)\n", maxMessageDraftsWalk)
	}
	return exitOK
}

type inboxInfo struct {
	Name   string `json:"name"`
	Effect string `json:"effect"`
	Class  string `json:"class"`
	Detail string `json:"detail"`
}

func (i inboxInfo) effectiveClass() string {
	if s := strings.TrimSpace(i.Effect); s != "" {
		return strings.ToUpper(s)
	}
	if s := strings.TrimSpace(i.Class); s != "" {
		return strings.ToUpper(s)
	}
	return "UNKNOWN"
}

func lookupInboxClass(ctx context.Context, runner messagesDraftRunner, bin, targetInbox string) (inboxInfo, error) {
	emptyDir, err := os.MkdirTemp("", "world-inboxes-*")
	if err != nil {
		return inboxInfo{}, fmt.Errorf("create temp dir: %w", err)
	}
	defer func() { _ = os.RemoveAll(emptyDir) }()

	out, _, rc, err := runner(ctx, bin, emptyDir, messageDraftInboxesWait, []string{"messages", "inboxes", "--json"})
	if err != nil || rc != 0 {
		return inboxInfo{}, fmt.Errorf("messages inboxes --json failed (rc=%d): %v", rc, err)
	}
	var list []inboxInfo
	trimmed := bytes.TrimSpace(out)
	if len(trimmed) > 0 && trimmed[0] == '[' {
		if err := json.Unmarshal(trimmed, &list); err != nil {
			return inboxInfo{}, err
		}
	} else {
		var wrapper struct {
			Inboxes []inboxInfo `json:"inboxes"`
		}
		if err := json.Unmarshal(trimmed, &wrapper); err != nil {
			return inboxInfo{}, err
		}
		list = wrapper.Inboxes
	}
	for _, item := range list {
		if item.Name == targetInbox {
			return item, nil
		}
	}
	return inboxInfo{Name: targetInbox, Effect: "UNKNOWN"}, nil
}

func randomHexBytes(rng func([]byte) error, nBytes int) (string, error) {
	if rng == nil {
		return "", fmt.Errorf("random source is not configured")
	}
	buf := make([]byte, nBytes)
	if err := rng(buf); err != nil {
		return "", err
	}
	return hex.EncodeToString(buf), nil
}

func postDraftOperatorJSON(c *client, credsPath, draftHex, phase, path string, body any, env sessionEnv) (int, []byte, error) {
	proofID, err := randomHexBytes(env.random, 8)
	if err != nil {
		return 0, nil, fmt.Errorf("generate proof id: %w", err)
	}
	proof, err := writeBoundOperatorProof(credsPath, daemon.MessageDraftProofKey(draftHex, proofID), phase, "", env.now())
	if err != nil {
		return 0, nil, fmt.Errorf("write operator proof: %w", err)
	}
	raw, err := json.Marshal(body)
	if err != nil {
		return 0, nil, err
	}
	ctx, cancel := budgetContext(messageDraftHTTPBudget)
	defer cancel()
	status, _, respBody, err := c.doRequest(ctx, http.MethodPost, path, bytes.NewReader(raw), map[string]string{
		"X-World-Operator-Proof":    proof,
		"X-World-Operator-Proof-ID": proofID,
		"Content-Type":              "application/json",
	})
	return status, respBody, err
}

func runMessagesSendDraft(addr string, args []string, stdout, stderr io.Writer, deps messagesDraftDeps) int {
	fs := flag.NewFlagSet("ailang-worldd messages send-draft", flag.ContinueOnError)
	fs.SetOutput(stderr)
	fs.Usage = func() {}
	dbFlag := fs.String("db", "", "world store database path")
	credsFlag := fs.String("credentials-db", "", "credentials database path")
	ailangBinFlag := fs.String("ailang-bin", "", "pinned absolute ailang binary path")
	pos, err := verbs.ParseInterleaved(fs, args)
	if errors.Is(err, flag.ErrHelp) {
		fmt.Fprint(stdout, messagesHelp)
		return exitOK
	}
	if err != nil || len(pos) != 1 {
		if err == nil {
			fmt.Fprintln(stderr, "ailang-worldd messages send-draft: expected exactly one <ref> argument")
		}
		return exitUsage
	}
	draftRefObj, draftHex, err := normalizeDraftRef(pos[0])
	if err != nil {
		fmt.Fprintf(stderr, "ailang-worldd messages send-draft: %v\n", err)
		return exitUsage
	}
	draftRef := draftRefObj.String()

	sendTimeout := deps.sendTimeout
	if sendTimeout <= 0 {
		sendTimeout = messageDraftSendTimeout
	}
	claimDeadlineDur := time.Duration(daemon.MessageDraftClaimDeadlineSeconds) * time.Second
	if sendTimeout >= claimDeadlineDur {
		fmt.Fprintf(stderr, "ailang-worldd messages send-draft: send timeout %s must be strictly below claim deadline %s\n", sendTimeout, claimDeadlineDur)
		return exitFatal
	}
	bin := strings.TrimSpace(*ailangBinFlag)
	if bin == "" {
		bin = defaultPinnedMessagesBin()
	}
	if !filepath.IsAbs(bin) {
		fmt.Fprintf(stderr, "ailang-worldd messages send-draft: --ailang-bin %q must be an absolute path\n", bin)
		return exitUsage
	}
	dbPath, credsPath, err := resolveDraftsStorePaths(addr, *dbFlag, *credsFlag, true, deps.newClient)
	if err != nil {
		fmt.Fprintf(stderr, "ailang-worldd messages send-draft: %v\n", err)
		return exitFatal
	}

	// Step 1: Early read-only check on the draft and any existing claim head (§2.6 step 1, M27).
	snap, err := readDraftSnapshotReadOnly(dbPath, draftRefObj, draftHex, true)
	if errors.Is(err, os.ErrNotExist) {
		fmt.Fprintf(stderr, "ailang-worldd messages send-draft: draft %s not found\n", draftRef)
		return exitUsage
	}
	if err != nil {
		fmt.Fprintf(stderr, "ailang-worldd messages send-draft: %v\n", err)
		return exitFatal
	}
	draft := *snap.draft
	if draft.ExpiresAt <= deps.env.now() {
		fmt.Fprintf(stderr, "ailang-worldd messages send-draft: DraftExpired: draft %s expired\n", draftRef)
		return exitUsage
	}
	if snap.hasClaim {
		fmt.Fprintf(stderr, "ailang-worldd messages send-draft: DraftAlreadyClaimed: draft %s already has state %q\n", draftRef, snap.claimState)
		return exitUsage
	}

	// Step 2–3: Live inbox class check & DISPATCHES refusal under D-WORLD-147 default B (§10, M21).
	discCtx, discCancel := budgetContext(messageDraftInboxesWait + 2*time.Second)
	info, discErr := lookupInboxClass(discCtx, deps.runner, bin, draft.Inbox)
	discCancel()
	if discErr != nil {
		fmt.Fprintf(stderr, "ailang-worldd messages send-draft: live inbox check failed: %v\n", discErr)
		return exitFatal
	}
	if info.effectiveClass() == "DISPATCHES" {
		fmt.Fprintf(stderr, "ailang-worldd messages send-draft: refusing send to DISPATCHES inbox %q (detail: %s): D-WORLD-147 default refuses dispatching inboxes in send-draft\n", draft.Inbox, info.Detail)
		return exitUsage
	}

	// Step 4: Full review prompt + typed 'y' on controlling terminal (§2.6 step 4, M19).
	prompt := fmt.Sprintf("Send persisted message draft %s\n  episode      %s\n  from         %s\n  inbox        %s (class: %s %s)\n  title        %s\n  correlation  %s\n  body_sha256  %s\n  body:\n%s\nProceed? [y/N] ",
		draftRef, draft.Episode, draft.From, draft.Inbox, info.effectiveClass(), info.Detail, draft.Title, draft.Correlation, draft.BodySHA256, draft.Body)
	if code := confirmApproverAct(deps.env, stderr, "ailang-worldd messages send-draft: ", prompt, "draft was not claimed or sent"); code != exitOK {
		return code
	}

	// Step 5: Claim single-use send authority via zero-expected CAS (§2.6 step 5, M22/M24).
	nonce, err := randomHexBytes(deps.env.random, 32)
	if err != nil {
		fmt.Fprintf(stderr, "ailang-worldd messages send-draft: generate nonce: %v\n", err)
		return exitFatal
	}
	cli := deps.newClient(addr)
	claimStatus, claimBody, claimErr := postDraftOperatorJSON(cli, credsPath, draftHex, daemon.MessageDraftClaimPhase,
		"/v1/message-drafts/"+draftHex+"/claim",
		daemon.MessageDraftClaimRequest{Nonce: nonce, Operator: "operator:terminal"}, deps.env)
	if claimErr != nil {
		fmt.Fprintf(stderr, "ailang-worldd messages send-draft: claim request failed (runner not invoked): %v\n", claimErr)
		return exitFatal
	}
	if claimStatus != http.StatusCreated {
		fmt.Fprintf(stderr, "ailang-worldd messages send-draft: claim refused HTTP %d: %s\n", claimStatus, strings.TrimSpace(string(claimBody)))
		return exitUsage
	}
	var claimResp daemon.MessageDraftClaimResponse
	if json.Unmarshal(claimBody, &claimResp) != nil || claimResp.Claim.Nonce != nonce || claimResp.Claim.DraftRef != draftRef {
		fmt.Fprintln(stderr, "ailang-worldd messages send-draft: claim response did not echo caller nonce/draft (runner not invoked)")
		return exitFatal
	}

	// Step 6: Fixed argv in an empty temp cwd under explicit timeout < 120 s (§2.6 step 6, M20/M33).
	emptyDir, err := os.MkdirTemp("", "world-send-draft-*")
	if err != nil {
		return recordSendDraftOutcome(cli, credsPath, draftRef, draftHex, nonce, "uncertain", -1, "", "failed to create empty cwd", stdout, stderr, deps)
	}
	defer func() { _ = os.RemoveAll(emptyDir) }()

	runCtx, runCancel := budgetContext(sendTimeout + 2*time.Second)
	runOut, _, rc, runErr := deps.runner(runCtx, bin, emptyDir, sendTimeout, buildSendDraftArgv(draft))
	runCancel()
	if deps.afterRunner != nil {
		deps.afterRunner()
	}

	// Step 7: Record durable outcome (§2.6 step 7, M26).
	if runErr == nil && rc == 0 {
		return recordSendDraftOutcome(cli, credsPath, draftRef, draftHex, nonce, "sent", 0, hashref.SumSHA256(runOut).String(), "", stdout, stderr, deps)
	}
	reason := fmt.Sprintf("runner exited rc=%d", rc)
	if errors.Is(runErr, context.DeadlineExceeded) {
		reason = fmt.Sprintf("runner timed out after %s", sendTimeout)
	} else if errors.Is(runErr, toolprobe.ErrOutputTooLarge) {
		reason = "runner stdout exceeded cap"
	} else if runErr != nil && rc < 0 {
		reason = "runner execution failed"
	}
	return recordSendDraftOutcome(cli, credsPath, draftRef, draftHex, nonce, "uncertain", rc, "", reason, stdout, stderr, deps)
}

func recordSendDraftOutcome(cli *client, credsPath, draftRef, draftHex, nonce, state string, rc int, stdoutDigest, reason string, stdout, stderr io.Writer, deps messagesDraftDeps) int {
	outStatus, outBody, outErr := postDraftOperatorJSON(cli, credsPath, draftHex, daemon.MessageDraftOutcomePhase,
		"/v1/message-drafts/"+draftHex+"/outcome",
		daemon.MessageDraftOutcomeRequest{
			State: state, Nonce: nonce, RC: rc, StdoutSHA256: stdoutDigest, Reason: reason, Operator: "operator:terminal",
		}, deps.env)
	if outErr != nil || outStatus != http.StatusOK {
		fmt.Fprintf(stderr, "UNCERTAIN %s (outcome recording failed: status=%d err=%v)\n", draftRef, outStatus, outErr)
		return exitUncertain
	}
	var outResp daemon.MessageDraftOutcomeResponse
	if json.Unmarshal(outBody, &outResp) != nil {
		fmt.Fprintf(stderr, "UNCERTAIN %s (outcome response unreadable)\n", draftRef)
		return exitUncertain
	}
	if state == "sent" {
		fmt.Fprintf(stdout, "SENT %s outcome=%s stdout=%s\n", draftRef, outResp.Ref, stdoutDigest)
		return exitOK
	}
	fmt.Fprintf(stderr, "UNCERTAIN %s outcome=%s reason=%s\n", draftRef, outResp.Ref, reason)
	return exitUncertain
}

func runMessagesReconcileDraft(addr string, args []string, stdout, stderr io.Writer, deps messagesDraftDeps) int {
	fs := flag.NewFlagSet("ailang-worldd messages reconcile-draft", flag.ContinueOnError)
	fs.SetOutput(stderr)
	fs.Usage = func() {}
	dbFlag := fs.String("db", "", "world store database path")
	credsFlag := fs.String("credentials-db", "", "credentials database path")
	sentFlag := fs.Bool("sent", false, "operator verified the message was sent")
	notSentFlag := fs.Bool("not-sent", false, "operator verified the message was not sent")
	noteFlag := fs.String("note", "", "required operator reconciliation note")
	pos, err := verbs.ParseInterleaved(fs, args)
	if errors.Is(err, flag.ErrHelp) {
		fmt.Fprint(stdout, messagesHelp)
		return exitOK
	}
	if err != nil || len(pos) != 1 || *sentFlag == *notSentFlag || strings.TrimSpace(*noteFlag) == "" {
		if err == nil {
			fmt.Fprintln(stderr, "ailang-worldd messages reconcile-draft: require <ref>, exactly one of --sent|--not-sent, and --note")
		}
		return exitUsage
	}
	verdict := "not-sent"
	if *sentFlag {
		verdict = "sent"
	}
	note := strings.TrimSpace(*noteFlag)
	draftRefObj, draftHex, err := normalizeDraftRef(pos[0])
	if err != nil {
		fmt.Fprintf(stderr, "ailang-worldd messages reconcile-draft: %v\n", err)
		return exitUsage
	}
	draftRef := draftRefObj.String()
	dbPath, credsPath, err := resolveDraftsStorePaths(addr, *dbFlag, *credsFlag, true, deps.newClient)
	if err != nil {
		fmt.Fprintf(stderr, "ailang-worldd messages reconcile-draft: %v\n", err)
		return exitFatal
	}
	snap, err := readDraftSnapshotReadOnly(dbPath, draftRefObj, draftHex, false)
	if err != nil {
		fmt.Fprintf(stderr, "ailang-worldd messages reconcile-draft: %v\n", err)
		return exitFatal
	}
	if !snap.hasClaim {
		fmt.Fprintf(stderr, "ailang-worldd messages reconcile-draft: draft %s has no claim to reconcile\n", draftRef)
		return exitUsage
	}
	needsUncertainStep := false
	switch snap.claimCode {
	case connector.ClaimStateUncertain:
	case connector.ClaimStateClaimed:
		if snap.claim == nil || deps.env.now() < snap.claim.Deadline {
			fmt.Fprintf(stderr, "ailang-worldd messages reconcile-draft: claim for %s is still active until deadline\n", draftRef)
			return exitUsage
		}
		needsUncertainStep = true
	default:
		fmt.Fprintf(stderr, "ailang-worldd messages reconcile-draft: cannot reconcile draft %s from state %q\n", draftRef, snap.claimState)
		return exitUsage
	}

	prompt := fmt.Sprintf("Reconcile message draft %s\n  current state  %s\n  verdict        %s\n  note           %s\nProceed? [y/N] ",
		draftRef, snap.claimState, verdict, note)
	if code := confirmApproverAct(deps.env, stderr, "ailang-worldd messages reconcile-draft: ", prompt, "draft was not reconciled"); code != exitOK {
		return code
	}

	cli := deps.newClient(addr)
	if needsUncertainStep {
		st, body, err := postDraftOperatorJSON(cli, credsPath, draftHex, daemon.MessageDraftOutcomePhase,
			"/v1/message-drafts/"+draftHex+"/outcome",
			daemon.MessageDraftOutcomeRequest{State: "uncertain", Reason: "claim deadline elapsed before reconciliation", Operator: "operator:terminal"}, deps.env)
		if err != nil || st != http.StatusOK {
			fmt.Fprintf(stderr, "ailang-worldd messages reconcile-draft: claimed->uncertain failed: HTTP %d %s (%v)\n", st, strings.TrimSpace(string(body)), err)
			return exitFatal
		}
	}
	st, body, err := postDraftOperatorJSON(cli, credsPath, draftHex, daemon.MessageDraftOutcomePhase,
		"/v1/message-drafts/"+draftHex+"/outcome",
		daemon.MessageDraftOutcomeRequest{State: "reconciled", Verdict: verdict, Reason: note, Operator: "operator:terminal"}, deps.env)
	if err != nil || st != http.StatusOK {
		fmt.Fprintf(stderr, "ailang-worldd messages reconcile-draft: record reconciled failed: HTTP %d %s (%v)\n", st, strings.TrimSpace(string(body)), err)
		return exitFatal
	}
	var outResp daemon.MessageDraftOutcomeResponse
	_ = json.Unmarshal(body, &outResp)
	fmt.Fprintf(stdout, "RECONCILED %s verdict=%s outcome=%s\n", draftRef, verdict, outResp.Ref)
	return exitOK
}
