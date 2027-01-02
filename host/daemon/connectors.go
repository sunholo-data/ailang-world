package daemon

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/sunholo-data/ailang-world/host/authority"
	"github.com/sunholo-data/ailang-world/host/connector"
	"github.com/sunholo-data/ailang-world/host/surface"
	"github.com/sunholo-data/ailang-world/host/worktree"
)

// EffectMcpCall is the Row 277 grant effect name authorizing connector calls.
const EffectMcpCall = "Mcp.Call"

// daemonConnectors loads world/connector/v1 configs from ConnectorsDir and
// implements projection.ConnectorProvider per session. Changes on disk (such
// as updated allowed_domains) are picked up automatically with zero restart.
type daemonConnectors struct {
	dir          string
	sessionsDir  string
	appRunsDir   string
	appRunsMu    *sync.Mutex
	workspace    *workspaceTools
	store        messagesLedgerStore
	commitBudget time.Duration
	now          func() int64
	errLog       io.Writer

	reloadMu sync.Mutex
	auditMu  sync.Mutex

	mu           sync.Mutex
	configs      []*connector.Config
	dirSig       string
	gateways     map[string]*connector.Gateway
	epCtxs       map[string]connector.EpisodeContext
	replayStores map[string]*connector.ReplayStore
	ghRunner     connector.GHRunner // test override
}

func connectorDirSignature(dir string) string {
	dir = strings.TrimSpace(dir)
	if dir == "" {
		return ""
	}
	entries, err := os.ReadDir(dir)
	if err != nil {
		return ""
	}
	var names []string
	for _, e := range entries {
		if e.IsDir() || strings.HasPrefix(e.Name(), ".") || !strings.HasSuffix(e.Name(), ".json") || strings.HasSuffix(e.Name(), ".proposed.json") {
			continue
		}
		names = append(names, e.Name())
	}
	sort.Strings(names)
	var b strings.Builder
	for _, name := range names {
		info, err := os.Stat(filepath.Join(dir, name))
		if err != nil {
			continue
		}
		fmt.Fprintf(&b, "%s:%d:%d;", name, info.Size(), info.ModTime().UnixNano())
	}
	return b.String()
}

func loadConnectorConfigs(dir string, errLog io.Writer) []*connector.Config {
	dir = strings.TrimSpace(dir)
	if dir == "" {
		return nil
	}
	entries, err := os.ReadDir(dir)
	if err != nil {
		if !os.IsNotExist(err) && errLog != nil {
			fmt.Fprintf(errLog, "ailang-worldd: connectors dir %q unreadable: %v\n", dir, err)
		}
		return nil
	}
	var names []string
	for _, e := range entries {
		if e.IsDir() || strings.HasPrefix(e.Name(), ".") || !strings.HasSuffix(e.Name(), ".json") || strings.HasSuffix(e.Name(), ".proposed.json") {
			continue
		}
		names = append(names, e.Name())
	}
	sort.Strings(names)
	seen := map[string]bool{}
	var configs []*connector.Config
	for _, name := range names {
		full := filepath.Join(dir, name)
		cfg, err := connector.LoadConfig(full, "")
		if err != nil {
			if errLog != nil {
				fmt.Fprintf(errLog, "ailang-worldd: skipping connector %q: %v\n", full, err)
			}
			continue
		}
		if seen[cfg.Name] {
			if errLog != nil {
				fmt.Fprintf(errLog, "ailang-worldd: skipping duplicate connector %q (%s)\n", cfg.Name, full)
			}
			continue
		}
		seen[cfg.Name] = true
		configs = append(configs, cfg)
	}
	return configs
}

func newDaemonConnectors(dir string, ws *workspaceTools, errLog io.Writer) *daemonConnectors {
	dc := &daemonConnectors{
		dir:          strings.TrimSpace(dir),
		workspace:    ws,
		errLog:       errLog,
		gateways:     map[string]*connector.Gateway{},
		epCtxs:       map[string]connector.EpisodeContext{},
		replayStores: map[string]*connector.ReplayStore{},
	}
	if dc.dir == "" {
		return dc
	}
	dc.dirSig = connectorDirSignature(dc.dir)
	dc.configs = loadConnectorConfigs(dc.dir, errLog)
	return dc
}

// Reload forces a zero-restart reload of connector configs from ConnectorsDir
// and propagates the updated configs to all active session gateways.
func (dc *daemonConnectors) Reload() bool {
	if dc == nil || dc.dir == "" {
		return false
	}
	return dc.reload(true)
}

// reloadIfChanged re-reads ConnectorsDir only when file metadata has changed,
// propagating updated configs to all live session gateways without restart.
func (dc *daemonConnectors) reloadIfChanged() bool {
	if dc == nil || dc.dir == "" {
		return false
	}
	return dc.reload(false)
}

func (dc *daemonConnectors) reload(force bool) bool {
	// One reload at a time, so an older read of the directory never replaces a newer one.
	dc.reloadMu.Lock()
	defer dc.reloadMu.Unlock()
	sig := connectorDirSignature(dc.dir)
	dc.mu.Lock()
	if !force && sig == dc.dirSig {
		dc.mu.Unlock()
		return false
	}
	dc.mu.Unlock()

	configs := loadConnectorConfigs(dc.dir, dc.errLog)
	dc.mu.Lock()
	dc.dirSig = sig
	dc.configs = configs
	gws := make([]*connector.Gateway, 0, len(dc.gateways))
	for _, gw := range dc.gateways {
		gws = append(gws, gw)
	}
	dc.mu.Unlock()

	for _, gw := range gws {
		gw.UpdateConfigs(configs)
	}
	return true
}

func (dc *daemonConnectors) setDBPath(dbPath string) {
	if dc == nil {
		return
	}
	if p := strings.TrimSpace(dbPath); p != "" {
		dir := filepath.Dir(filepath.Clean(p))
		dc.sessionsDir = filepath.Join(dir, "sessions")
		dc.appRunsDir = filepath.Join(dir, "app-runs")
	}
}

func (dc *daemonConnectors) setGHRunner(r connector.GHRunner) {
	dc.mu.Lock()
	defer dc.mu.Unlock()
	dc.ghRunner = r
	for _, gw := range dc.gateways {
		gw.SetGHRunner(r)
	}
}

// setReplayStore switches one episode's connector gateway into deterministic
// offline replay mode (Row 277 M3). Pass nil to clear.
func (dc *daemonConnectors) setReplayStore(episodeID string, rs *connector.ReplayStore) {
	dc.mu.Lock()
	defer dc.mu.Unlock()
	if dc.replayStores == nil {
		dc.replayStores = map[string]*connector.ReplayStore{}
	}
	if rs == nil {
		delete(dc.replayStores, episodeID)
	} else {
		dc.replayStores[episodeID] = rs
	}
	prefix := episodeID + "@"
	for key, gw := range dc.gateways {
		if strings.HasPrefix(key, prefix) {
			gw.SetReplayStore(rs)
		}
	}
}

func (dc *daemonConnectors) ailangMessagesConfig() *connector.Config {
	if dc == nil {
		return nil
	}
	dc.reloadIfChanged()
	dc.mu.Lock()
	defer dc.mu.Unlock()
	for _, cfg := range dc.configs {
		if cfg != nil && cfg.Transport == connector.TransportAilangMessages {
			cp := *cfg
			if cfg.MessagesStore != nil {
				st := *cfg.MessagesStore
				cp.MessagesStore = &st
			}
			return &cp
		}
	}
	return nil
}

func (dc *daemonConnectors) gatewayFor(binding *authority.SessionBinding) *connector.Gateway {
	if dc == nil || binding == nil {
		return nil
	}
	dc.reloadIfChanged()
	dc.mu.Lock()
	hasConfigs := len(dc.configs) > 0
	dc.mu.Unlock()
	if !hasConfigs {
		return nil
	}
	var grants []connector.Grant
	for _, cap := range binding.Caps {
		if cap.Effect == EffectMcpCall && cap.Budget > 0 {
			grants = append(grants, connector.Grant{Scope: cap.Scope, Budget: int(cap.Budget)})
		}
	}
	if len(grants) == 0 {
		return nil
	}
	key := fmt.Sprintf("%s@%d@%d", binding.EpisodeID, binding.CreatedAt, binding.ExpiresAt)
	dc.mu.Lock()
	defer dc.mu.Unlock()
	if gw, ok := dc.gateways[key]; ok {
		return gw
	}
	gw, err := connector.NewGateway(dc.configs, grants)
	if err != nil {
		if dc.errLog != nil {
			fmt.Fprintf(dc.errLog, "ailang-worldd: connector gateway for %q: %v\n", binding.EpisodeID, err)
		}
		return nil
	}
	if dc.ghRunner != nil {
		gw.SetGHRunner(dc.ghRunner)
	}
	if rs := dc.replayStores[binding.EpisodeID]; rs != nil {
		gw.SetReplayStore(rs)
	}
	if dc.workspace != nil && dc.workspace.bin != "" {
		if bin, err := filepath.Abs(dc.workspace.bin); err == nil {
			gw.SetMessagesBinary(bin)
		}
	}
	dc.gateways[key] = gw
	return gw
}

func (dc *daemonConnectors) episodeContext(ctx context.Context, episodeID string) connector.EpisodeContext {
	dc.mu.Lock()
	if cached, ok := dc.epCtxs[episodeID]; ok {
		dc.mu.Unlock()
		return cached
	}
	dc.mu.Unlock()

	ep := connector.EpisodeContext{EpisodeID: episodeID}
	if dc.workspace != nil {
		if root, ok := dc.workspace.episodeRoot(episodeID); ok {
			ep.RepoRoot = root
			if gitBin, err := exec.LookPath("git"); err == nil {
				if out, err := worktree.Output(ctx, gitBin, []string{"-C", root, "remote", "get-url", "origin"}); err == nil {
					ep.RepoOwner, ep.RepoName = parseGitRemoteOwnerRepo(strings.TrimSpace(out))
				}
			}
		}
	}
	if ep.RepoRoot != "" {
		dc.mu.Lock()
		dc.epCtxs[episodeID] = ep
		dc.mu.Unlock()
	}
	return ep
}

func (dc *daemonConnectors) Tools(_ context.Context, binding *authority.SessionBinding) []connector.ProjectedTool {
	gw := dc.gatewayFor(binding)
	if gw == nil {
		return nil
	}
	return gw.ProjectedTools()
}

func (dc *daemonConnectors) Call(ctx context.Context, binding *authority.SessionBinding, connName, toolName string, args map[string]any) (*connector.CallRecord, error) {
	start := time.Now()
	gw := dc.gatewayFor(binding)
	if gw == nil {
		err := fmt.Errorf("connector %s/%s: not authorized for this session", connName, toolName)
		dc.recordConnectorAudit(binding, connName, toolName, nil, err, time.Since(start).Milliseconds())
		return nil, err
	}
	epCtx := dc.episodeContext(ctx, binding.EpisodeID)
	var (
		rec *connector.CallRecord
		err error
	)
	if preview, isMessages := gw.PreviewMessagesCall(epCtx, connName, toolName, args); isMessages {
		rec, err = dc.callMessagesWithProvenance(ctx, gw, binding, epCtx, preview, connName, toolName, args)
	} else {
		rec, err = gw.Call(ctx, epCtx, connName, toolName, args)
	}
	if err == nil && rec != nil {
		dc.persistCapturedBrowserArtifacts(binding, connName, toolName, args, rec)
	}
	dc.recordConnectorAudit(binding, connName, toolName, rec, err, time.Since(start).Milliseconds())
	return rec, err
}

// persistCapturedBrowserArtifacts writes screenshots, downloads, and traces
// captured by a confined browser MCP call into the immutable world/app-run/v1
// store (<appRunsDir>/<connector>/<run-id>/) and attaches content-addressed
// app-run:<app>/<run-id>/<file> references to rec (Row 323 M3).
func (dc *daemonConnectors) persistCapturedBrowserArtifacts(
	binding *authority.SessionBinding,
	connName, toolName string,
	args map[string]any,
	rec *connector.CallRecord,
) {
	if dc == nil || rec == nil || rec.Replayed || dc.appRunsDir == "" || !appRunNameRe.MatchString(connName) {
		if rec != nil {
			rec.CapturedArtifacts = nil
		}
		return
	}
	artifacts := rec.CapturedArtifacts
	if len(artifacts) == 0 && (connName == "browser" || strings.HasPrefix(toolName, "browser_")) {
		artifacts = connector.ExtractAllMCPImageArtifacts(rec.Response)
	} else if len(artifacts) == 0 && connName == "blender" {
		prefName, _ := args["output_name"].(string)
		artifacts = connector.ExtractBlenderArtifacts(rec.Response, prefName)
	}
	defer func() { rec.CapturedArtifacts = nil }()
	if len(artifacts) == 0 {
		return
	}

	nowUnix := dc.clockNow()
	runID, err := newAppRunID(nowUnix)
	if err != nil {
		if dc.errLog != nil {
			fmt.Fprintf(dc.errLog, "ailang-worldd: browser app-run id: %v\n", err)
		}
		return
	}
	runDir := filepath.Join(dc.appRunsDir, connName, runID)
	outputsDir := filepath.Join(runDir, "outputs")
	if err := os.MkdirAll(outputsDir, 0o700); err != nil {
		if dc.errLog != nil {
			fmt.Fprintf(dc.errLog, "ailang-worldd: browser app-run mkdir %q: %v\n", outputsDir, err)
		}
		return
	}

	reqBytes, _ := json.Marshal(args)
	reqSum := sha256.Sum256(reqBytes)
	inputs := []AppRunArtifact{{
		Name:     "request.json",
		Bytes:    int64(len(reqBytes)),
		SHA256:   hex.EncodeToString(reqSum[:]),
		MimeType: detectArtifactMimeType("request.json"),
	}}

	env := surfaceConnectorOutputEnvelope{
		Schema:          SurfaceConnectorOutputSchema,
		Connector:       connName,
		ConnectorSHA256: rec.ConnectorDigest,
		Tool:            toolName,
		Mode:            rec.Mode,
		Truth:           rec.Truth,
		RequestSHA256:   rec.RequestSHA256,
		ResponseSHA256:  rec.ResponseSHA256,
		DurationMS:      rec.DurationMS,
	}
	trimmedResp := strings.TrimSpace(rec.Response)
	if trimmedResp != "" && json.Valid([]byte(trimmedResp)) {
		env.Result = json.RawMessage(trimmedResp)
	} else {
		env.ResultText = rec.Response
	}
	outBytes, err := json.MarshalIndent(env, "", "  ")
	if err != nil {
		return
	}
	outBytes = append(outBytes, '\n')
	if err := os.WriteFile(filepath.Join(outputsDir, "output.json"), outBytes, 0o600); err != nil {
		if dc.errLog != nil {
			fmt.Fprintf(dc.errLog, "ailang-worldd: browser app-run output.json: %v\n", err)
		}
		return
	}
	outSum := sha256.Sum256(outBytes)
	outputs := []AppRunArtifact{{
		Name:        "output.json",
		Bytes:       int64(len(outBytes)),
		SHA256:      hex.EncodeToString(outSum[:]),
		MimeType:    detectArtifactMimeType("output.json"),
		DownloadURL: appRunBlobURL(connName, runID, "output.json", true),
	}}

	var savedOutputs []AppRunArtifact
	var savedRefs []connector.ArtifactRef
	if connName == "blender" {
		savedOutputs, savedRefs = persistCreativeArtifactFiles(connName, runID, outputsDir, artifacts, map[string]bool{"output.json": true})
	} else {
		savedOutputs, savedRefs = persistCapturedArtifactFiles(connName, runID, outputsDir, artifacts, map[string]bool{"output.json": true})
	}
	if len(savedRefs) == 0 {
		return
	}
	outputs = append(outputs, savedOutputs...)

	epID := ""
	if binding != nil {
		epID = binding.EpisodeID
	}
	appRec := AppRunRecord{
		Schema:      AppRunSchema,
		ID:          runID,
		App:         connName,
		Action:      toolName,
		Status:      "ok",
		CreatedAt:   time.Unix(nowUnix, 0).UTC().Format(time.RFC3339),
		DurationMS:  rec.DurationMS,
		Inputs:      inputs,
		Outputs:     outputs,
		PreviewJSON: boundedUTF8Preview(withoutMCPImageData(outBytes), maxAppRunPreviewBytes),
		EpisodeID:   epID,
	}

	if dc.appRunsMu != nil {
		dc.appRunsMu.Lock()
	}
	writeErr := writeAppRunRecordAtomic(runDir, appRec)
	if dc.appRunsMu != nil {
		dc.appRunsMu.Unlock()
	}
	if writeErr != nil {
		if dc.errLog != nil {
			fmt.Fprintf(dc.errLog, "ailang-worldd: browser app-run run.json: %v\n", writeErr)
		}
		return
	}

	rec.AppRunID = runID
	rec.AppRunRef = savedRefs[0].Ref
	rec.Artifacts = savedRefs
}

// persistCapturedArtifactFiles writes validated browser CapturedArtifacts into
// outputsDir with mode 0600, avoiding filename collisions with reservedNames,
// and returns both AppRunArtifact entries (for run.json) and ArtifactRef entries
// (for CallRecord).
func persistCapturedArtifactFiles(
	appName, runID, outputsDir string,
	artifacts []connector.CapturedArtifact,
	reservedNames map[string]bool,
) ([]AppRunArtifact, []connector.ArtifactRef) {
	usedNames := make(map[string]bool, len(reservedNames)+len(artifacts))
	for k, v := range reservedNames {
		usedNames[k] = v
	}
	seenSHA := map[string]bool{}
	var outArtifacts []AppRunArtifact
	var outRefs []connector.ArtifactRef

	for _, art := range artifacts {
		if len(art.Data) == 0 || len(art.Data) > connector.MaxBrowserCaptureBytes {
			continue
		}
		sum := sha256.Sum256(art.Data)
		shaHex := hex.EncodeToString(sum[:])
		if seenSHA[shaHex] {
			continue
		}
		safeName, ok := sanitizeAppInputFilename(art.Name)
		if !ok {
			continue
		}
		ext := strings.ToLower(filepath.Ext(safeName))
		kind := connector.BrowserCaptureExtKind(ext)
		if kind == "refused" {
			continue
		}
		if connector.BrowserCaptureArtifactRefusal(
			true, true, true, true,
			len(art.Data), connector.MaxBrowserCaptureBytes,
			len(outArtifacts), connector.MaxBrowserCaptureArtifacts,
		) != "allow" {
			break
		}
		finalName := safeName
		if usedNames[finalName] {
			stem := strings.TrimSuffix(safeName, filepath.Ext(safeName))
			origExt := filepath.Ext(safeName)
			for i := 2; i <= connector.MaxBrowserCaptureArtifacts+2; i++ {
				cand := fmt.Sprintf("%s-%d%s", stem, i, origExt)
				if !usedNames[cand] {
					finalName = cand
					break
				}
			}
		}
		if usedNames[finalName] {
			continue
		}
		if err := os.WriteFile(filepath.Join(outputsDir, finalName), art.Data, 0o600); err != nil {
			continue
		}
		usedNames[finalName] = true
		seenSHA[shaHex] = true
		mimeType := art.MimeType
		if mimeType == "" {
			mimeType = detectArtifactMimeType(finalName)
		}
		dlURL := appRunBlobURL(appName, runID, finalName, true)
		outArtifacts = append(outArtifacts, AppRunArtifact{
			Name:        finalName,
			Bytes:       int64(len(art.Data)),
			SHA256:      shaHex,
			MimeType:    mimeType,
			DownloadURL: dlURL,
		})
		outRefs = append(outRefs, connector.ArtifactRef{
			Name:        finalName,
			Kind:        kind,
			Ref:         formatAppRunRef(appName, runID, finalName),
			SHA256:      shaHex,
			Bytes:       int64(len(art.Data)),
			MimeType:    mimeType,
			DownloadURL: dlURL,
		})
	}
	return outArtifacts, outRefs
}

// persistCreativeArtifactFiles writes validated on-prem creative artifacts
// (.png/.jpg/.webp renders and .glb 3D deliverables) into outputsDir with mode 0600,
// avoiding collisions with reservedNames, and returning world/app-run/v1 records.
func persistCreativeArtifactFiles(
	appName, runID, outputsDir string,
	artifacts []connector.CapturedArtifact,
	reservedNames map[string]bool,
) ([]AppRunArtifact, []connector.ArtifactRef) {
	usedNames := make(map[string]bool, len(reservedNames)+len(artifacts))
	for k, v := range reservedNames {
		usedNames[k] = v
	}
	seenSHA := map[string]bool{}
	var outArtifacts []AppRunArtifact
	var outRefs []connector.ArtifactRef

	for _, art := range artifacts {
		if len(outArtifacts) >= connector.MaxBlenderCaptureArtifacts {
			break
		}
		if len(art.Data) == 0 || len(art.Data) > connector.MaxBlenderArtifactBytes {
			continue
		}
		sum := sha256.Sum256(art.Data)
		shaHex := hex.EncodeToString(sum[:])
		if seenSHA[shaHex] {
			continue
		}
		safeName, ok := sanitizeAppInputFilename(art.Name)
		if !ok {
			continue
		}
		ext := strings.ToLower(filepath.Ext(safeName))
		var kind string
		switch ext {
		case ".png", ".jpg", ".webp":
			kind = "render"
		case ".glb":
			kind = "model"
		default:
			continue
		}
		finalName := safeName
		if usedNames[finalName] {
			stem := strings.TrimSuffix(safeName, filepath.Ext(safeName))
			origExt := filepath.Ext(safeName)
			for i := 2; i <= connector.MaxBlenderCaptureArtifacts+2; i++ {
				cand := fmt.Sprintf("%s-%d%s", stem, i, origExt)
				if !usedNames[cand] {
					finalName = cand
					break
				}
			}
		}
		if usedNames[finalName] {
			continue
		}
		if err := os.WriteFile(filepath.Join(outputsDir, finalName), art.Data, 0o600); err != nil {
			continue
		}
		usedNames[finalName] = true
		seenSHA[shaHex] = true
		mimeType := art.MimeType
		if mimeType == "" {
			mimeType = detectArtifactMimeType(finalName)
		}
		dlURL := appRunBlobURL(appName, runID, finalName, true)
		outArtifacts = append(outArtifacts, AppRunArtifact{
			Name:        finalName,
			Bytes:       int64(len(art.Data)),
			SHA256:      shaHex,
			MimeType:    mimeType,
			DownloadURL: dlURL,
		})
		outRefs = append(outRefs, connector.ArtifactRef{
			Name:        finalName,
			Kind:        kind,
			Ref:         formatAppRunRef(appName, runID, finalName),
			SHA256:      shaHex,
			Bytes:       int64(len(art.Data)),
			MimeType:    mimeType,
			DownloadURL: dlURL,
		})
	}
	return outArtifacts, outRefs
}

func (dc *daemonConnectors) lookupConnectorMeta(connName, toolName string) (digest, mode string) {
	dc.mu.Lock()
	defer dc.mu.Unlock()
	for _, cfg := range dc.configs {
		if cfg != nil && cfg.Name == connName {
			digest = cfg.Digest
			if spec, ok := cfg.Tools[toolName]; ok {
				mode = spec.Mode
			}
			return digest, mode
		}
	}
	return "", ""
}

// recordConnectorAudit appends one validated world/connector-call/v1 JSONL
// provenance record to `<sessionsDir>/<episode>.connectors.jsonl` (Row 277 M3).
// The log holds post-redaction responses for offline replay and Surface/why
// audit cards; failure to append is logged and never blocks the call itself.
func (dc *daemonConnectors) recordConnectorAudit(
	binding *authority.SessionBinding,
	connName, toolName string,
	rec *connector.CallRecord,
	callErr error,
	durMS int64,
) {
	if dc == nil || binding == nil || dc.sessionsDir == "" || !surface.EpisodeGrammar.MatchString(binding.EpisodeID) {
		return
	}
	nowUnix := dc.clockNow()
	var prov connector.ProvenanceRecord
	if rec != nil {
		prov = connector.BuildProvenanceRecord(binding.EpisodeID, rec, nowUnix)
	} else if callErr != nil {
		digest, mode := dc.lookupConnectorMeta(connName, toolName)
		refusal := sanitizeCallReason(callErr.Error())
		if refusal == "" {
			refusal = "connector_call_refused"
		}
		prov = connector.BuildRefusedProvenanceRecord(binding.EpisodeID, connName, digest, toolName, mode, "", refusal, durMS, nowUnix)
	} else {
		return
	}
	if connector.ValidateAuditRecord(prov) != "allow" {
		return
	}
	line, err := connector.EncodeProvenanceJSONL(prov)
	if err != nil {
		return
	}
	dc.auditMu.Lock()
	defer dc.auditMu.Unlock()
	if err := os.MkdirAll(dc.sessionsDir, 0o700); err != nil {
		if dc.errLog != nil {
			fmt.Fprintf(dc.errLog, "ailang-worldd: connector audit mkdir %q: %v\n", dc.sessionsDir, err)
		}
		return
	}
	auditPath := filepath.Join(dc.sessionsDir, binding.EpisodeID+".connectors.jsonl")
	f, err := os.OpenFile(auditPath, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o600)
	if err != nil {
		if dc.errLog != nil {
			fmt.Fprintf(dc.errLog, "ailang-worldd: connector audit open %q: %v\n", auditPath, err)
		}
		return
	}
	_, werr := f.Write(line)
	cerr := f.Close()
	if (werr != nil || cerr != nil) && dc.errLog != nil {
		fmt.Fprintf(dc.errLog, "ailang-worldd: connector audit write %q: %v %v\n", auditPath, werr, cerr)
	}
}

// parseGitRemoteOwnerRepo extracts (owner, repo) from common HTTPS or SCP-style
// SSH git remote URLs across GitHub, GitLab, Gitea/Forgejo, Bitbucket, etc.
func parseGitRemoteOwnerRepo(raw string) (owner, repo string) {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return "", ""
	}
	var pathPart string
	if strings.Contains(raw, "://") {
		u, err := url.Parse(raw)
		if err != nil {
			return "", ""
		}
		pathPart = strings.TrimPrefix(u.Path, "/")
	} else if idx := strings.Index(raw, ":"); idx > 0 && !strings.Contains(raw[:idx], "/") {
		// SCP-style git@host:owner/repo.git
		pathPart = strings.TrimPrefix(raw[idx+1:], "/")
	} else {
		return "", ""
	}
	pathPart = strings.TrimSuffix(pathPart, "/")
	pathPart = strings.TrimSuffix(pathPart, ".git")
	parts := strings.Split(pathPart, "/")
	if len(parts) < 2 {
		return "", ""
	}
	repo = parts[len(parts)-1]
	owner = strings.Join(parts[:len(parts)-1], "/")
	if owner == "" || repo == "" {
		return "", ""
	}
	return owner, repo
}
