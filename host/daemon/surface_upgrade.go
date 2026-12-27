package daemon

import (
	"bytes"
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"mime"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/sunholo-data/ailang-world/host/agentrun"
	"github.com/sunholo-data/ailang-world/host/authority"
	"github.com/sunholo-data/ailang-world/host/store"
	"github.com/sunholo-data/ailang-world/host/toolprobe"
	"github.com/sunholo-data/ailang-world/host/worktree"
)

const (
	// SurfaceUpgradeStatusSchema names GET /surface/upgrade-status.json.
	SurfaceUpgradeStatusSchema = "world/surface-upgrade-status/v1"
	// UpgradeApprovalPayloadSchema names the Passkey-signed upgrade payload.
	UpgradeApprovalPayloadSchema = "world/service-upgrade-approval/v1"
	// UpgradeApprovalReceiptSchema names the single-use 0600 receipt passed to `service upgrade --confirm-approval`.
	UpgradeApprovalReceiptSchema = "world/service-upgrade-receipt/v1"

	preparedUpgradeTTLSeconds = 300 // 5 minutes to tap Touch ID after building
	maxSurfaceUpgradeBody     = 64 * 1024
)

// UpgradeApprovalPayload is the canonical JSON signed by an enrolled Passkey to
// authorize swapping the running World daemon binary from FromSHA256 to ToSHA256.
type UpgradeApprovalPayload struct {
	Schema     string `json:"schema"`
	FromSHA256 string `json:"from_sha256"`
	ToSHA256   string `json:"to_sha256"`
	RepoCommit string `json:"repo_commit"`
	Pause      bool   `json:"pause"`
	CreatedAt  int64  `json:"created_at"`
	ExpiresAt  int64  `json:"expires_at"`
}

// UpgradeApprovalReceipt is written atomically at mode 0600 after Passkey
// verification and re-verified independently by `ailang-worldd service upgrade`.
// Payload is stored as raw bytes (base64 in JSON) so pretty-printing never alters
// the signed payload bytes or its SHA-256 digest.
type UpgradeApprovalReceipt struct {
	Schema    string          `json:"schema"`
	Payload   []byte          `json:"payload"`
	Digest    string          `json:"digest"`
	Challenge string          `json:"challenge"`
	CreatedAt int64           `json:"created_at"`
	ExpiresAt int64           `json:"expires_at"`
	WebAuthn  json.RawMessage `json:"webauthn"`
}

type preparedUpgrade struct {
	Payload       []byte
	DigestHex     string
	ChallengeHex  string
	FromSHA256    string
	ToSHA256      string
	RepoCommit    string
	CommitsAhead  int
	Pause         bool
	CandidatePath string
	CreatedAt     int64
	ExpiresAt     int64
}

type surfaceUpgradeCoordinator struct {
	mu       sync.Mutex
	busy     bool
	state    string
	lastErr  string
	prepared map[string]preparedUpgrade
}

func (c *surfaceUpgradeCoordinator) put(now int64, p preparedUpgrade) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.prepared == nil {
		c.prepared = map[string]preparedUpgrade{}
	}
	for k, v := range c.prepared {
		if v.ExpiresAt <= now {
			_ = os.Remove(v.CandidatePath)
			delete(c.prepared, k)
		}
	}
	c.prepared[p.ChallengeHex] = p
}

func (c *surfaceUpgradeCoordinator) take(now int64, challengeHex string) (preparedUpgrade, bool) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.prepared == nil {
		return preparedUpgrade{}, false
	}
	p, ok := c.prepared[challengeHex]
	if !ok {
		return preparedUpgrade{}, false
	}
	delete(c.prepared, challengeHex)
	if p.ExpiresAt <= now {
		_ = os.Remove(p.CandidatePath)
		return preparedUpgrade{}, false
	}
	return p, true
}

var (
	upgradeStateMu    sync.Mutex
	upgradeStatesByDB = map[string]*surfaceUpgradeCoordinator{}
)

func (d *Daemon) upgradeCoordinator() *surfaceUpgradeCoordinator {
	key := d.cfg.DBPath
	if key == "" {
		key = d.credentialsPath
	}
	upgradeStateMu.Lock()
	defer upgradeStateMu.Unlock()
	c, ok := upgradeStatesByDB[key]
	if !ok {
		c = &surfaceUpgradeCoordinator{state: "idle"}
		upgradeStatesByDB[key] = c
	}
	return c
}

// upgradeAdmitRefusal mirrors design_docs/sketches/policylaw.ail upgradeAdmitRefusal.
func upgradeAdmitRefusal(repoReady, hasNewerCommit bool, activeEpisodes int, pauseRequested, passkeyReady, busy bool) string {
	switch {
	case busy:
		return "busy"
	case !repoReady:
		return "no-repo"
	case !hasNewerCommit:
		return "up-to-date"
	case activeEpisodes > 0 && !pauseRequested:
		return "active-episodes"
	case !passkeyReady:
		return "no-passkey"
	default:
		return ""
	}
}

type surfaceUpgradeStatus struct {
	Schema          string                         `json:"schema"`
	RunningSHA256   string                         `json:"running_sha256"`
	RunningCommit   string                         `json:"running_commit"`
	RunningModified bool                           `json:"running_modified"`
	RepoReady       bool                           `json:"repo_ready"`
	RepoCommit      string                         `json:"repo_commit,omitempty"`
	RepoBranch      string                         `json:"repo_branch,omitempty"`
	CommitsAhead    int                            `json:"commits_ahead"`
	LatestSubject   string                         `json:"latest_subject,omitempty"`
	UpdateAvailable bool                           `json:"update_available"`
	ActiveEpisodes  int                            `json:"active_episodes"`
	PasskeyReady    bool                           `json:"passkey_ready"`
	Passkeys        []surfaceAllowancePasskeyGroup `json:"passkeys"`
	State           string                         `json:"state"`
	Error           string                         `json:"error,omitempty"`
}

func (d *Daemon) findWorldRepoDir() string {
	for _, p := range d.readSurfacePresets() {
		if p.Error != "" || strings.TrimSpace(p.Repo) == "" {
			continue
		}
		marker := filepath.Join(p.Repo, "cmd", "ailang-worldd", "service_upgrade.go")
		if st, err := os.Stat(marker); err == nil && st.Mode().IsRegular() {
			return p.Repo
		}
	}
	return ""
}

func (d *Daemon) readWorldUpgradeStatus(ctx context.Context) (surfaceUpgradeStatus, string) {
	build := CurrentBuild()
	active := d.activity.snapshot(d.approveNow())
	coord := d.upgradeCoordinator()
	coord.mu.Lock()
	stName, stErr := coord.state, coord.lastErr
	coord.mu.Unlock()
	if stName == "" {
		stName = "idle"
	}
	out := surfaceUpgradeStatus{
		Schema:          SurfaceUpgradeStatusSchema,
		RunningSHA256:   build.ExecutableSHA256,
		RunningCommit:   build.VCSRevision,
		RunningModified: build.VCSModified,
		ActiveEpisodes:  len(active.Sessions),
		Passkeys:        []surfaceAllowancePasskeyGroup{},
		State:           stName,
		Error:           stErr,
	}

	repo := d.findWorldRepoDir()
	if repo != "" {
		out.RepoReady = true
		gitBin, err := exec.LookPath("git")
		if err == nil {
			qCtx, cancel := context.WithTimeout(ctx, 2*time.Second)
			defer cancel()
			if head, err := worktree.Output(qCtx, gitBin, []string{"-C", repo, "rev-parse", "HEAD"}); err == nil {
				out.RepoCommit = strings.TrimSpace(head)
			}
			if branch, err := worktree.Output(qCtx, gitBin, []string{"-C", repo, "rev-parse", "--abbrev-ref", "HEAD"}); err == nil {
				out.RepoBranch = strings.TrimSpace(branch)
			}
			if subj, err := worktree.Output(qCtx, gitBin, []string{"-C", repo, "log", "-1", "--format=%s"}); err == nil {
				out.LatestSubject = strings.TrimSpace(subj)
			}
			if out.RepoCommit != "" && build.VCSRevision != "" {
				if cntOut, err := worktree.Output(qCtx, gitBin, []string{"-C", repo, "rev-list", "--count", build.VCSRevision + "..HEAD"}); err == nil {
					if n, err := strconv.Atoi(strings.TrimSpace(cntOut)); err == nil {
						out.CommitsAhead = n
					}
				}
			}
			if out.RepoCommit != "" && (out.RepoCommit != build.VCSRevision || build.VCSModified) {
				out.UpdateAvailable = true
			}
		}
	}

	if d.credentialsPath != "" {
		if ro, err := store.OpenCredentialsReadOnly(d.credentialsPath); err == nil {
			defer func() { _ = ro.Close() }()
			if activeKeys, err := ro.ActivePasskeys(ctx); err == nil {
				byOrigin := map[string]int{}
				for _, e := range activeKeys {
					if e.Passkey.Origin == "" || len(e.Passkey.CredentialID) == 0 {
						continue
					}
					idx, ok := byOrigin[e.Passkey.Origin]
					if !ok {
						idx = len(out.Passkeys)
						byOrigin[e.Passkey.Origin] = idx
						out.Passkeys = append(out.Passkeys, surfaceAllowancePasskeyGroup{
							Origin: e.Passkey.Origin,
							RP:     e.Passkey.RPID,
							Allow:  []string{},
						})
					}
					out.Passkeys[idx].Allow = append(out.Passkeys[idx].Allow, base64.RawURLEncoding.EncodeToString(e.Passkey.CredentialID))
				}
				out.PasskeyReady = len(out.Passkeys) > 0
			}
		}
	}
	return out, repo
}

// handleSurfaceUpgradeStatus serves GET /surface/upgrade-status.json (read-only).
func (d *Daemon) handleSurfaceUpgradeStatus(w http.ResponseWriter, r *http.Request, _ []string) {
	if r.URL.RawQuery != "" {
		writeApprovalRefusal(w, http.StatusBadRequest, "BadRequest", unknownSurfaceKeyMessage)
		return
	}
	ctx, cancel := d.readCtx(r)
	defer cancel()
	status, _ := d.readWorldUpgradeStatus(ctx)
	writeApprovalJSON(w, http.StatusOK, status)
}

type surfaceUpgradePostBody struct {
	V         int             `json:"v"`
	Action    string          `json:"action"`
	Pause     bool            `json:"pause,omitempty"`
	Challenge string          `json:"challenge,omitempty"`
	WebAuthn  json.RawMessage `json:"webauthn,omitempty"`
}

// upgradeBuildTimeout is a ceiling; the request's own deadline may be shorter.
const upgradeBuildTimeout = 10 * time.Minute

func (d *Daemon) resolveUpgradeGoBinary() string {
	// Prefer the verified `go` binary from the daemon's exec tool probe or common macOS locations.
	if d.workspace.exec != nil && d.workspace.exec.tools != nil {
		if g := strings.TrimSpace(d.workspace.exec.tools["go"]); g != "" {
			if st, err := os.Stat(g); err == nil && !st.IsDir() {
				return g
			}
		}
	}
	for _, cand := range []string{"/opt/homebrew/bin/go", "/usr/local/go/bin/go"} {
		if st, err := os.Stat(cand); err == nil && !st.IsDir() {
			return cand
		}
	}
	if lp, err := exec.LookPath("go"); err == nil {
		return lp
	}
	return ""
}

func probeCandidateVersion(ctx context.Context, binary string) (toolRel, interpRel, execSHA string, err error) {
	home, _ := os.UserHomeDir()
	out, err := toolprobe.OutputEnv(ctx, binary, "", []string{"PATH=/usr/bin:/bin:/usr/sbin:/sbin", "HOME=" + home}, "version", "--json")
	if err != nil {
		return "", "", "", fmt.Errorf("candidate version probe failed: %w", err)
	}
	var v struct {
		Platform           string        `json:"platform"`
		ToolRelease        string        `json:"tool_release"`
		InterpreterRelease string        `json:"interpreter_release"`
		Build              BuildIdentity `json:"build"`
	}
	if err := json.Unmarshal(out, &v); err != nil {
		return "", "", "", fmt.Errorf("decode candidate version: %w", err)
	}
	if v.Platform != runtime.GOOS+"/"+runtime.GOARCH || v.Build.ExecutableSHA256 == "" || v.ToolRelease == "" || v.InterpreterRelease == "" {
		return "", "", "", errors.New("candidate binary failed version identity check")
	}
	return v.ToolRelease, v.InterpreterRelease, v.Build.ExecutableSHA256, nil
}

// handleSurfaceUpgradePost serves POST /surface/upgrade behind approvalRoute:
//   - action="prepare": builds a verified candidate binary from the World repo and
//     returns a single-use Passkey challenge binding from_sha256 -> to_sha256.
//   - action="confirm": verifies the WebAuthn Touch ID assertion, writes a mode-0600
//     signed receipt, and spawns detached `ailang-worldd service upgrade --confirm-approval`.
func (d *Daemon) handleSurfaceUpgradePost(w http.ResponseWriter, r *http.Request, origins []string) {
	setSurfaceInputHeaders(w)
	if r.URL.RawQuery != "" {
		writeApprovalRefusal(w, http.StatusBadRequest, "BadRequest", unknownSurfaceKeyMessage)
		return
	}
	if len(r.Header.Values("Authorization")) != 0 || len(r.Header.Values("Cookie")) != 0 {
		writeApprovalRefusal(w, http.StatusForbidden, "Forbidden", "upgrade requires a passkey confirmation without session or cookie headers")
		return
	}
	origin := r.Header.Values("Origin")
	if len(origin) != 1 || !allowedApprovalOrigin(r.Header.Get("Origin"), origins) {
		writeApprovalRefusal(w, http.StatusForbidden, "CrossOrigin", crossOriginReason(r.Header.Get("Origin")))
		return
	}
	fetch := r.Header.Values("Sec-Fetch-Site")
	if len(fetch) > 1 || !sameOriginFetch(r.Header.Get("Sec-Fetch-Site")) {
		writeApprovalRefusal(w, http.StatusForbidden, "CrossOrigin", "Sec-Fetch-Site must be same-origin when sent")
		return
	}
	media := r.Header.Values("Content-Type")
	if len(media) != 1 {
		writeApprovalRefusal(w, http.StatusUnsupportedMediaType, "UnsupportedMediaType", "use application/json")
		return
	}
	mediaType, _, err := mime.ParseMediaType(media[0])
	if err != nil || mediaType != "application/json" {
		writeApprovalRefusal(w, http.StatusUnsupportedMediaType, "UnsupportedMediaType", "use application/json")
		return
	}

	raw, err := io.ReadAll(http.MaxBytesReader(w, r.Body, maxSurfaceUpgradeBody))
	if err != nil {
		writeApprovalRefusal(w, http.StatusRequestEntityTooLarge, "TooLarge", "request body exceeds limit")
		return
	}
	dec := json.NewDecoder(bytes.NewReader(raw))
	dec.DisallowUnknownFields()
	var body surfaceUpgradePostBody
	if err := dec.Decode(&body); err != nil {
		writeApprovalRefusal(w, http.StatusBadRequest, "BadRequest", "invalid JSON: "+err.Error())
		return
	}
	if err := dec.Decode(&struct{}{}); err != io.EOF {
		writeApprovalRefusal(w, http.StatusBadRequest, "BadRequest", "unexpected trailing JSON")
		return
	}

	switch body.Action {
	case "prepare":
		d.handleSurfaceUpgradePrepare(w, r, body)
	case "confirm":
		d.handleSurfaceUpgradeConfirm(w, r, body)
	default:
		writeApprovalRefusal(w, http.StatusBadRequest, "BadRequest", `action must be "prepare" or "confirm"`)
	}
}

func (d *Daemon) handleSurfaceUpgradePrepare(w http.ResponseWriter, r *http.Request, body surfaceUpgradePostBody) {
	ctx, cancel := context.WithTimeout(r.Context(), 120*time.Second)
	defer cancel()
	coord := d.upgradeCoordinator()
	coord.mu.Lock()
	alreadyBusy := coord.busy
	coord.mu.Unlock()

	status, repo := d.readWorldUpgradeStatus(ctx)
	refusal := upgradeAdmitRefusal(status.RepoReady, status.UpdateAvailable, status.ActiveEpisodes, body.Pause, status.PasskeyReady, alreadyBusy)
	if refusal != "" {
		msg := map[string]string{
			"busy":            "an upgrade build or swap is already in progress",
			"no-repo":         "no local ailang-world repository preset is configured",
			"up-to-date":      "World is already running the latest commit",
			"active-episodes": fmt.Sprintf("%d episode(s) are working; wait or check Pause active episodes", status.ActiveEpisodes),
			"no-passkey":      "enroll a Passkey first before upgrading World from the UI",
		}[refusal]
		writeApprovalRefusal(w, http.StatusConflict, "UpgradeRefused", msg)
		return
	}

	goBin := d.resolveUpgradeGoBinary()
	if goBin == "" {
		writeApprovalRefusal(w, http.StatusServiceUnavailable, "ToolchainUnavailable", "no go toolchain binary found to build candidate")
		return
	}
	fromSHA := status.RunningSHA256
	if fromSHA == "" {
		writeApprovalRefusal(w, http.StatusServiceUnavailable, "BuildUnavailable", "running binary SHA-256 is unavailable")
		return
	}

	coord.mu.Lock()
	if coord.busy {
		coord.mu.Unlock()
		writeApprovalRefusal(w, http.StatusConflict, "UpgradeRefused", "an upgrade build is already in progress")
		return
	}
	coord.busy = true
	coord.state = "building"
	coord.lastErr = ""
	coord.mu.Unlock()
	defer func() {
		coord.mu.Lock()
		coord.busy = false
		if coord.state == "building" {
			coord.state = "idle"
		}
		coord.mu.Unlock()
	}()

	home, _ := os.UserHomeDir()
	stageDir := filepath.Join(filepath.Dir(d.cfg.DBPath), "upgrades")
	if d.cfg.DBPath == "" && home != "" {
		stageDir = filepath.Join(home, ".ailang", "world", "upgrades")
	}
	if err := os.MkdirAll(stageDir, 0o700); err != nil {
		writeApprovalRefusal(w, http.StatusInternalServerError, "Internal", "cannot create upgrade staging directory")
		return
	}
	var suffix [6]byte
	_, _ = rand.Read(suffix[:])
	candidate := filepath.Join(stageDir, "ailang-worldd-"+hex.EncodeToString(suffix[:]))

	// toolprobe removes registry credentials from the build's environment.
	buildEnv := append(os.Environ(), "PATH="+filepath.Dir(goBin)+":/usr/bin:/bin")
	if stdout, stderr, err := toolprobe.OutputEnvBoundedTimeout(ctx, upgradeBuildTimeout, goBin, repo, buildEnv, 1<<20, 1<<20,
		"build", "-o", candidate, "./cmd/ailang-worldd"); err != nil {
		_ = os.Remove(candidate)
		tail := strings.TrimSpace(string(stdout) + string(stderr))
		if tail == "" {
			tail = err.Error()
		}
		if len(tail) > 400 {
			tail = tail[len(tail)-400:]
		}
		coord.mu.Lock()
		coord.state = "failed"
		coord.lastErr = tail
		coord.mu.Unlock()
		writeApprovalRefusal(w, http.StatusBadGateway, "BuildFailed", "go build failed: "+tail)
		return
	}
	if err := os.Chmod(candidate, 0o755); err != nil {
		_ = os.Remove(candidate)
		writeApprovalRefusal(w, http.StatusInternalServerError, "Internal", "cannot mark candidate executable")
		return
	}

	toolRel, interpRel, toSHA, err := probeCandidateVersion(ctx, candidate)
	if err != nil {
		_ = os.Remove(candidate)
		writeApprovalRefusal(w, http.StatusBadGateway, "InvalidCandidate", err.Error())
		return
	}
	// Verify the candidate binary matches the installed binary's pinned AILANG releases.
	if installedBin, err := os.Executable(); err == nil {
		if curTool, curInterp, _, pErr := probeCandidateVersion(ctx, installedBin); pErr == nil {
			if toolRel != curTool || interpRel != curInterp {
				_ = os.Remove(candidate)
				writeApprovalRefusal(w, http.StatusConflict, "ReleaseMismatch",
					fmt.Sprintf("candidate pins AILANG %s/%s (running %s/%s); run setup at a terminal", toolRel, interpRel, curTool, curInterp))
				return
			}
		}
	}
	if toSHA == fromSHA {
		_ = os.Remove(candidate)
		writeApprovalRefusal(w, http.StatusConflict, "UpToDate", "built binary is identical to the running daemon")
		return
	}

	now := d.approveNow()
	expiresAt := now + preparedUpgradeTTLSeconds
	payloadObj := UpgradeApprovalPayload{
		Schema:     UpgradeApprovalPayloadSchema,
		FromSHA256: fromSHA,
		ToSHA256:   toSHA,
		RepoCommit: status.RepoCommit,
		Pause:      body.Pause,
		CreatedAt:  now,
		ExpiresAt:  expiresAt,
	}
	payloadBytes, err := json.Marshal(payloadObj)
	if err != nil {
		_ = os.Remove(candidate)
		writeApprovalRefusal(w, http.StatusInternalServerError, "Internal", "failed to marshal approval payload")
		return
	}
	digest := sha256.Sum256(payloadBytes)
	var chal [32]byte
	if _, err := rand.Read(chal[:]); err != nil {
		_ = os.Remove(candidate)
		writeApprovalRefusal(w, http.StatusInternalServerError, "Internal", "failed to generate challenge")
		return
	}
	prep := preparedUpgrade{
		Payload:       payloadBytes,
		DigestHex:     hex.EncodeToString(digest[:]),
		ChallengeHex:  hex.EncodeToString(chal[:]),
		FromSHA256:    fromSHA,
		ToSHA256:      toSHA,
		RepoCommit:    status.RepoCommit,
		CommitsAhead:  status.CommitsAhead,
		Pause:         body.Pause,
		CandidatePath: candidate,
		CreatedAt:     now,
		ExpiresAt:     expiresAt,
	}
	coord.put(now, prep)
	coord.mu.Lock()
	coord.state = "awaiting_passkey"
	coord.mu.Unlock()

	writeApprovalJSON(w, http.StatusOK, map[string]any{
		"v":             1,
		"from_sha256":   prep.FromSHA256,
		"to_sha256":     prep.ToSHA256,
		"repo_commit":   prep.RepoCommit,
		"commits_ahead": prep.CommitsAhead,
		"pause":         prep.Pause,
		"digest":        prep.DigestHex,
		"challenge":     prep.ChallengeHex,
		"expires_at":    prep.ExpiresAt,
		"passkeys":      status.Passkeys,
	})
}

func (d *Daemon) handleSurfaceUpgradeConfirm(w http.ResponseWriter, r *http.Request, body surfaceUpgradePostBody) {
	if len(body.Challenge) != 64 || len(body.WebAuthn) == 0 {
		writeApprovalRefusal(w, http.StatusBadRequest, "BadRequest", "confirm requires a 64-hex challenge and webauthn assertion")
		return
	}
	now := d.approveNow()
	coord := d.upgradeCoordinator()
	prep, ok := coord.take(now, body.Challenge)
	if !ok {
		writeApprovalRefusal(w, http.StatusConflict, "Conflict", "prepared upgrade challenge expired or unknown; rebuild and try again")
		return
	}
	ctx, cancel := d.readCtx(r)
	defer cancel()
	ro, err := store.OpenCredentialsReadOnly(d.credentialsPath)
	if err != nil {
		d.approvalInternal(w, r, err)
		return
	}
	defer func() { _ = ro.Close() }()

	syntheticRow := store.MintRequestRow{
		RequestID: "mr-0000000000000000",
		Request:   prep.Payload,
		Digest:    prep.DigestHex,
		Challenge: prep.ChallengeHex,
		EpisodeID: "service-upgrade",
		CreatedAt: prep.CreatedAt,
		ExpiresAt: prep.ExpiresAt,
	}
	signed, err := authority.JudgeAssertion(ctx, ro, syntheticRow, []byte(body.WebAuthn), now)
	if err != nil {
		_ = os.Remove(prep.CandidatePath)
		writeApprovalRefusal(w, http.StatusUnprocessableEntity, "NotApproved", "passkey assertion rejected: "+err.Error())
		return
	}

	stageDir := filepath.Dir(prep.CandidatePath)
	receiptPath := filepath.Join(stageDir, "receipt-"+prep.ChallengeHex[:12]+".json")
	receipt := UpgradeApprovalReceipt{
		Schema:    UpgradeApprovalReceiptSchema,
		Payload:   prep.Payload,
		Digest:    prep.DigestHex,
		Challenge: prep.ChallengeHex,
		CreatedAt: prep.CreatedAt,
		ExpiresAt: prep.ExpiresAt,
		WebAuthn:  body.WebAuthn,
	}
	receiptBytes, err := json.Marshal(receipt)
	if err != nil {
		writeApprovalRefusal(w, http.StatusInternalServerError, "Internal", "failed to encode upgrade receipt")
		return
	}
	if err := os.WriteFile(receiptPath, receiptBytes, 0o600); err != nil {
		writeApprovalRefusal(w, http.StatusInternalServerError, "Internal", "failed to write upgrade receipt")
		return
	}

	home, _ := os.UserHomeDir()
	installedBin := filepath.Join(home, ".ailang-world", "bin", "ailang-worldd")
	if _, err := os.Stat(installedBin); err != nil {
		if exe, exeErr := os.Executable(); exeErr == nil {
			installedBin = exe
		}
	}
	args := []string{"service", "upgrade", "--binary", prep.CandidatePath, "--confirm-approval", receiptPath}
	if prep.Pause {
		args = append(args, "--pause")
	}

	logPath := filepath.Join(stageDir, "upgrade-"+prep.ChallengeHex[:12]+".log")
	logFile, err := os.OpenFile(logPath, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0o600)
	if err != nil {
		_ = os.Remove(receiptPath)
		writeApprovalRefusal(w, http.StatusInternalServerError, "Internal", "failed to open upgrade log")
		return
	}
	cleanEnv := make([]string, 0, len(os.Environ()))
	for _, kv := range os.Environ() {
		if strings.HasPrefix(kv, "AILANG_REGISTRY_API_KEY=") {
			continue
		}
		cleanEnv = append(cleanEnv, kv)
	}
	cmd, err := agentrun.StartDetached(installedBin, args, logFile, cleanEnv...)
	_ = logFile.Close()
	if err != nil {
		_ = os.Remove(receiptPath)
		writeApprovalRefusal(w, http.StatusInternalServerError, "UpgradeSpawnFailed", "failed to launch upgrade helper: "+err.Error())
		return
	}
	go func() {
		waitErr := cmd.Wait()
		if waitErr != nil {
			detail := waitErr.Error()
			if rawLog, rErr := os.ReadFile(logPath); rErr == nil {
				if trimmed := strings.TrimSpace(string(rawLog)); trimmed != "" {
					if len(trimmed) > 300 {
						trimmed = trimmed[len(trimmed)-300:]
					}
					detail = trimmed
				}
			}
			coord.mu.Lock()
			coord.state = "failed"
			coord.lastErr = detail
			coord.mu.Unlock()
		}
	}()

	coord.mu.Lock()
	coord.state = "upgrading"
	coord.mu.Unlock()

	writeApprovalJSON(w, http.StatusOK, map[string]any{
		"v":           1,
		"status":      "upgrading",
		"from_sha256": prep.FromSHA256,
		"to_sha256":   prep.ToSHA256,
		"approved_by": signed.ApprovedBy(),
	})
}
