package main

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"net/http"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"github.com/sunholo-data/ailang-world/host/archive"
	"github.com/sunholo-data/ailang-world/host/authority"
	"github.com/sunholo-data/ailang-world/host/broker"
	"github.com/sunholo-data/ailang-world/host/cloudrunner"
	"github.com/sunholo-data/ailang-world/host/daemon"
	"github.com/sunholo-data/ailang-world/host/hashref"
	"github.com/sunholo-data/ailang-world/host/store"
)

const (
	defaultContainerSeedDir        = "/opt/harness/world-seed"
	remoteOutboxFilename           = ".world-outbox.jsonl"
	maxRemoteOutboxFileBytes       = 64 << 10
	maxRemoteOutboxMessages        = 16
	defaultRemoteWorldGrantBudget  = int64(500)
	remoteWorldReportFetchTimeout  = 10 * time.Second
	remoteWorldSidecarStartTimeout = 60 * time.Second
)

// RemoteSidecarConfig configures the in-container loopback ailang-worldd
// sidecar for a single Cloud Run episode (ailang-world#1278).
type RemoteSidecarConfig struct {
	EpisodeID       string
	WorkDir         string
	WorkspaceRoot   string
	RepoDir         string
	TargetBranch    string
	TTLSeconds      int64
	Grants          []cloudrunner.RequestGrant
	ExecProfileJSON json.RawMessage
	SeedDir         string
	AilangBin       string
	Stderr          io.Writer
}

// RemoteWorldSession holds the live loopback daemon address, minted session
// token, and clean shutdown hook for an in-container Cloud Run episode.
type RemoteWorldSession struct {
	EpisodeID    string
	Addr         string // host:port (e.g. 127.0.0.1:41235)
	BaseURL      string // http://127.0.0.1:41235
	SessionToken string // 64-hex ephemeral session token; never logged
	ProfileName  string
	Commands     []string
	Close        func() error
}

// RemoteWorldSidecar boots an ephemeral loopback World daemon and mints one
// single-episode session bound to the cloned worktree.
type RemoteWorldSidecar interface {
	Start(ctx context.Context, cfg RemoteSidecarConfig) (*RemoteWorldSession, error)
}

// RemoteWorldSidecarFunc adapts a function to RemoteWorldSidecar.
type RemoteWorldSidecarFunc func(ctx context.Context, cfg RemoteSidecarConfig) (*RemoteWorldSession, error)

// Start invokes f(ctx, cfg).
func (f RemoteWorldSidecarFunc) Start(ctx context.Context, cfg RemoteSidecarConfig) (*RemoteWorldSession, error) {
	return f(ctx, cfg)
}

// remoteSidecarEpisodeID converts an arbitrary cloudrunner episode ID into a
// valid workspace episode identifier matching ^[a-z0-9][a-z0-9-]{0,63}$.
func remoteSidecarEpisodeID(episodeID string) string {
	s := strings.ToLower(strings.TrimSpace(episodeID))
	var b strings.Builder
	for _, r := range s {
		switch {
		case (r >= 'a' && r <= 'z') || (r >= '0' && r <= '9') || r == '-':
			b.WriteRune(r)
		default:
			b.WriteByte('-')
		}
	}
	out := strings.Trim(b.String(), "-")
	if out == "" {
		return "ep-remote"
	}
	if len(out) > 64 {
		out = strings.TrimRight(out[:64], "-")
	}
	if out == "" {
		return "ep-remote"
	}
	return out
}

// remoteSidecarGrants builds the full ephemeral Cloud Run session grant set:
// worktree read/write/delete (unlocking workspace-checkpoint, workspace-restore,
// workspace-checkpoint-diff, ailang-read/write/edit/delete, workspace-search/list),
// episode/history read (unlocking world-status, episode-status, episode-summary,
// workspace-diff, world-history), AILANG check/verify/run/discover/cli, and
// workspace-exec / workspace-exec-long when an exec profile is loaded.
func remoteSidecarGrants(reqGrants []cloudrunner.RequestGrant, hasExecProfile bool) []broker.Capability {
	type grantKey struct {
		effect string
		scope  string
	}
	ordered := []grantKey{
		{broker.EffectWorkspaceRead, "worktree"},
		{broker.EffectWorkspaceWrite, "worktree"},
		{broker.EffectWorkspaceDelete, "worktree"},
		{broker.EffectWorkspaceRead, "episode"},
		{broker.EffectWorkspaceRead, "history"},
		{broker.EffectAilangCheck, "worktree"},
		{broker.EffectAilangRun, "worktree"},
		{broker.EffectAilangRunEnv, "worktree"},
		{broker.EffectAilangRunNet, "worktree"},
		{broker.EffectAilangDiscover, "worktree"},
		{broker.EffectAilangDiscover, "skills"},
		{broker.EffectAilangCLI, "worktree"},
	}
	if hasExecProfile {
		ordered = append(ordered,
			grantKey{broker.EffectWorkspaceExec, "worktree"},
			grantKey{broker.EffectWorkspaceExecLong, "worktree"},
		)
	}
	budgets := make(map[grantKey]int64, len(ordered)+len(reqGrants))
	for _, k := range ordered {
		budgets[k] = defaultRemoteWorldGrantBudget
	}
	for _, g := range reqGrants {
		if g.Set == "se-tools" {
			if g.Budget > defaultRemoteWorldGrantBudget {
				for _, k := range ordered {
					if budgets[k] < g.Budget {
						budgets[k] = g.Budget
					}
				}
			}
			continue
		}
		eff := strings.TrimSpace(g.Effect)
		scope := strings.TrimSpace(g.Scope)
		if eff == "" || scope == "" {
			continue
		}
		if (eff == broker.EffectWorkspaceExec || eff == broker.EffectWorkspaceExecLong) && !hasExecProfile {
			continue
		}
		k := grantKey{eff, scope}
		if _, exists := budgets[k]; !exists {
			ordered = append(ordered, k)
		}
		b := g.Budget
		if b <= 0 {
			b = defaultRemoteWorldGrantBudget
		}
		if b > budgets[k] {
			budgets[k] = b
		}
	}
	out := make([]broker.Capability, 0, len(ordered))
	for _, k := range ordered {
		out = append(out, broker.Capability{
			Effect: k.effect,
			Scope:  k.scope,
			Budget: budgets[k],
		})
	}
	return out
}

type ephemeralWorldSidecar struct{}

func (ephemeralWorldSidecar) Start(ctx context.Context, cfg RemoteSidecarConfig) (*RemoteWorldSession, error) {
	ep := remoteSidecarEpisodeID(cfg.EpisodeID)
	stateDir := filepath.Join(cfg.WorkDir, "state")
	if err := os.MkdirAll(stateDir, 0o700); err != nil {
		return nil, fmt.Errorf("create sidecar state dir: %w", err)
	}
	dbPath := filepath.Join(stateDir, "world.db")
	credPath := filepath.Join(stateDir, "credentials.db")

	ailangBin := resolveRemoteAilangBin(cfg.AilangBin)
	seedDir := resolveRemoteSeedDir(cfg.SeedDir)

	seedCtx, seedCancel := context.WithTimeout(ctx, remoteWorldSidecarStartTimeout)
	defer seedCancel()
	if seedDir != "" {
		if err := copyWorldSeedDir(seedDir, stateDir); err != nil {
			return nil, fmt.Errorf("copy world seed %s: %w", seedDir, err)
		}
	} else {
		if err := bootstrapRemoteSidecarStore(seedCtx, dbPath, credPath, ailangBin); err != nil {
			return nil, fmt.Errorf("bootstrap sidecar store: %w", err)
		}
	}

	profilesDir, prof, err := prepareRemoteExecProfile(cfg.WorkDir, cfg.ExecProfileJSON)
	if err != nil && cfg.Stderr != nil {
		fmt.Fprintf(cfg.Stderr, "ailang-worldd episode run-remote: exec profile skipped (%v); continuing without workspace-exec\n", err)
	}

	dCfg := daemon.Config{
		DBPath:             dbPath,
		CredentialsPath:    credPath,
		BindHost:           "127.0.0.1",
		BindPort:           0,
		WorkspaceRoot:      cfg.WorkspaceRoot,
		AilangBin:          ailangBin,
		ToolAilangBin:      ailangBin,
		EphemeralContainer: true,
		ErrorLog:           cfg.Stderr,
	}
	if prof != nil && profilesDir != "" {
		dCfg.ExecSandbox = broker.ExecSandboxOuterContainer
		dCfg.ExecProfilesDir = profilesDir
	}

	// Start the loopback daemon through daemon.Run (the single reviewed
	// production entry point enforcing two-phase startup budgets and D7 drain).
	pr, pw := io.Pipe()
	runCtx, runCancel := context.WithCancel(context.Background())
	runDone := make(chan error, 1)
	go func() {
		defer func() { _ = pw.Close() }()
		runDone <- daemon.Run(runCtx, dCfg, pw)
	}()

	type announceRes struct {
		url string
		err error
	}
	announced := make(chan announceRes, 1)
	go func() {
		sc := bufio.NewScanner(pr)
		for sc.Scan() {
			line := sc.Text()
			if strings.HasPrefix(line, daemon.ListenAnnouncePrefix) {
				u := strings.TrimSpace(strings.TrimPrefix(line, daemon.ListenAnnouncePrefix))
				announced <- announceRes{url: u}
				// Drain any subsequent startup diagnostics so pw never blocks.
				_, _ = io.Copy(io.Discard, pr)
				return
			}
		}
		if err := sc.Err(); err != nil {
			announced <- announceRes{err: err}
			return
		}
		announced <- announceRes{err: io.EOF}
	}()

	var baseURL string
	startTimer := time.NewTimer(remoteWorldSidecarStartTimeout)
	defer startTimer.Stop()
	select {
	case res := <-announced:
		if res.err != nil || res.url == "" {
			runCancel()
			_ = pr.Close()
			if runErr := <-runDone; runErr != nil {
				return nil, fmt.Errorf("start ephemeral world daemon: %w", runErr)
			}
			return nil, fmt.Errorf("ephemeral world daemon exited without announcing address: %v", res.err)
		}
		baseURL = strings.TrimRight(res.url, "/")
	case runErr := <-runDone:
		runCancel()
		_ = pr.Close()
		if runErr != nil {
			return nil, fmt.Errorf("start ephemeral world daemon: %w", runErr)
		}
		return nil, errors.New("ephemeral world daemon exited before announcing address")
	case <-startTimer.C:
		runCancel()
		_ = pr.Close()
		<-runDone
		return nil, fmt.Errorf("ephemeral world daemon timed out after %s", remoteWorldSidecarStartTimeout)
	case <-ctx.Done():
		runCancel()
		_ = pr.Close()
		<-runDone
		return nil, ctx.Err()
	}

	closeSidecar := func() error {
		runCancel()
		_ = pr.Close()
		runErr := <-runDone
		if errors.Is(runErr, http.ErrServerClosed) {
			runErr = nil
		}
		return runErr
	}

	ttl := cfg.TTLSeconds
	if ttl < 300 {
		ttl = 300
	}
	if ttl > 14400 {
		ttl = 14400
	}

	grants := remoteSidecarGrants(cfg.Grants, prof != nil)
	now := time.Now().Unix()
	for i := range grants {
		grants[i].ExpiresAt = now + ttl
	}
	var binding authority.ProfileBinding
	var profName string
	var cmdIDs []string
	if prof != nil {
		binding = authority.ProfileBinding{Project: prof.Project, Digest: prof.Digest}
		profName = prof.Project
		cmdIDs = make([]string, 0, len(prof.Commands))
		for id := range prof.Commands {
			cmdIDs = append(cmdIDs, id)
		}
		sort.Strings(cmdIDs)
	}

	mintCtx, mintCancel := context.WithTimeout(ctx, 5*time.Second)
	defer mintCancel()
	cs, err := openCredentialsForSession(mintCtx, dbPath, credPath)
	if err != nil {
		_ = closeSidecar()
		return nil, fmt.Errorf("open sidecar credentials store: %w", err)
	}
	rawToken, _, _, mintErr := authority.MintBound(mintCtx, cs, ep, binding, grants, ttl, now, nil)
	_ = cs.Close()
	if mintErr != nil {
		_ = closeSidecar()
		return nil, fmt.Errorf("mint ephemeral container session: %w", mintErr)
	}

	addr := strings.TrimPrefix(baseURL, "http://")
	return &RemoteWorldSession{
		EpisodeID:    ep,
		Addr:         addr,
		BaseURL:      baseURL,
		SessionToken: rawToken,
		ProfileName:  profName,
		Commands:     cmdIDs,
		Close:        closeSidecar,
	}, nil
}

func resolveRemoteAilangBin(explicit string) string {
	candidates := []string{
		strings.TrimSpace(explicit),
		strings.TrimSpace(os.Getenv("AILANG_BIN")),
		"/usr/local/bin/ailang",
	}
	for _, c := range candidates {
		if c == "" {
			continue
		}
		if info, err := os.Stat(c); err == nil && info.Mode().IsRegular() && info.Mode().Perm()&0o111 != 0 {
			return c
		}
	}
	if p, err := exec.LookPath("ailang"); err == nil {
		return p
	}
	return ""
}

func resolveRemoteSeedDir(explicit string) string {
	candidates := []string{strings.TrimSpace(explicit), defaultContainerSeedDir}
	for _, dir := range candidates {
		if dir == "" {
			continue
		}
		if _, err := os.Stat(filepath.Join(dir, "world.db")); err != nil {
			continue
		}
		if _, err := os.Stat(filepath.Join(dir, "credentials.db")); err != nil {
			continue
		}
		return dir
	}
	return ""
}

func copyWorldSeedDir(srcDir, dstDir string) error {
	for _, name := range []string{"world.db", "credentials.db"} {
		data, err := os.ReadFile(filepath.Join(srcDir, name))
		if err != nil {
			return err
		}
		if err := os.WriteFile(filepath.Join(dstDir, name), data, 0o600); err != nil {
			return err
		}
	}
	srcArchive := filepath.Join(srcDir, "archive")
	if info, err := os.Stat(srcArchive); err == nil && info.IsDir() {
		dstArchive := filepath.Join(dstDir, "archive")
		if err := copyDirRecursive(srcArchive, dstArchive); err != nil {
			return err
		}
	}
	return nil
}

func copyDirRecursive(src, dst string) error {
	return filepath.WalkDir(src, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		rel, err := filepath.Rel(src, path)
		if err != nil {
			return err
		}
		target := filepath.Join(dst, rel)
		if d.IsDir() {
			return os.MkdirAll(target, 0o700)
		}
		info, err := d.Info()
		if err != nil {
			return err
		}
		if !info.Mode().IsRegular() {
			return nil
		}
		data, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		mode := info.Mode().Perm()
		if mode&0o111 != 0 {
			mode = 0o700
		} else {
			mode = 0o600
		}
		return os.WriteFile(target, data, mode)
	})
}

func bootstrapRemoteSidecarStore(ctx context.Context, dbPath, credPath, ailangBin string) error {
	db, err := store.Open(dbPath)
	if err != nil {
		return err
	}
	defer func() { _ = db.Close() }()

	cs, err := openCredentialsForSession(ctx, dbPath, credPath)
	if err != nil {
		return err
	}
	if err := cs.Close(); err != nil {
		return err
	}
	if ailangBin == "" {
		return nil
	}
	arch := archive.New(dbPath)
	interpRef, err := arch.Archive(ailangBin)
	if err != nil {
		return fmt.Errorf("archive ailang %s: %w", ailangBin, err)
	}
	m, err := arch.ReadManifest(interpRef)
	if err != nil {
		return fmt.Errorf("read interpreter manifest: %w", err)
	}
	if err := daemon.BootstrapEpoch(ctx, db, m.Version); err != nil {
		return fmt.Errorf("bootstrap epoch: %w", err)
	}
	if _, _, err := publishEmbeddedSeTools(ctx, db, arch, interpRef); err != nil {
		return fmt.Errorf("publish embedded se-tools: %w", err)
	}
	return nil
}

func prepareRemoteExecProfile(workDir string, bundled json.RawMessage) (string, *broker.ExecProfile, error) {
	profilesDir := filepath.Join(workDir, "profiles")
	if err := os.MkdirAll(profilesDir, 0o700); err != nil {
		return "", nil, err
	}
	if len(bytes.TrimSpace(bundled)) > 0 {
		if p, err := broker.ParseExecProfile(bundled); err == nil {
			dest := filepath.Join(profilesDir, p.Project+broker.ExecProfileSuffix)
			if err := os.WriteFile(dest, bundled, 0o600); err == nil {
				return profilesDir, p, nil
			}
		}
	}
	raw, p, err := buildDefaultCloudExecProfile()
	if err != nil {
		return "", nil, err
	}
	dest := filepath.Join(profilesDir, p.Project+broker.ExecProfileSuffix)
	if err := os.WriteFile(dest, raw, 0o600); err != nil {
		return "", nil, err
	}
	return profilesDir, p, nil
}

func buildDefaultCloudExecProfile() ([]byte, *broker.ExecProfile, error) {
	seenDirs := map[string]bool{}
	var pathDirs []string
	addDir := func(d string) {
		d = filepath.Clean(d)
		if d == "" || !filepath.IsAbs(d) || strings.Contains(d, ":") || seenDirs[d] {
			return
		}
		if info, err := os.Stat(d); err == nil && info.IsDir() {
			seenDirs[d] = true
			pathDirs = append(pathDirs, d)
		}
	}
	for _, d := range strings.Split(os.Getenv("PATH"), ":") {
		addDir(d)
	}
	for _, d := range []string{"/usr/local/go/bin", "/usr/local/bin", "/usr/bin", "/bin"} {
		addDir(d)
	}
	hasBin := func(name string) bool {
		for _, d := range pathDirs {
			p := filepath.Join(d, name)
			if info, err := os.Stat(p); err == nil && info.Mode().IsRegular() && info.Mode().Perm()&0o111 != 0 {
				return true
			}
		}
		return false
	}

	commands := map[string]any{}
	if hasBin("git") {
		commands["git-status"] = map[string]any{"argv": []string{"git", "status"}}
		commands["git-diff"] = map[string]any{
			"argv":       []string{"git", "diff"},
			"positional": "relpath",
			"flags":      map[string]any{"--stat": "bool"},
			"max_args":   8,
		}
	}
	if hasBin("go") {
		commands["go-test"] = map[string]any{
			"argv":            []string{"go", "test"},
			"positional":      "pkgpattern",
			"flags":           map[string]any{"-v": "bool", "-race": "bool", "-run": "ident", "-count": "int"},
			"max_args":        8,
			"long_timeout_ms": 600000,
		}
		commands["go-build"] = map[string]any{
			"argv":            []string{"go", "build"},
			"positional":      "pkgpattern",
			"max_args":        8,
			"long_timeout_ms": 300000,
		}
		commands["go-vet"] = map[string]any{
			"argv":            []string{"go", "vet"},
			"positional":      "pkgpattern",
			"max_args":        8,
			"long_timeout_ms": 300000,
		}
	}
	if hasBin("npm") {
		commands["npm-test"] = map[string]any{
			"argv":            []string{"npm", "test"},
			"long_timeout_ms": 600000,
		}
	}
	if hasBin("pytest") {
		commands["pytest"] = map[string]any{
			"argv":            []string{"pytest"},
			"positional":      "relpath",
			"max_args":        8,
			"long_timeout_ms": 600000,
		}
	}
	if hasBin("make") {
		commands["make-test"] = map[string]any{
			"argv":            []string{"make", "test"},
			"long_timeout_ms": 600000,
		}
	}
	if hasBin("ailang") {
		commands["ailang-version"] = map[string]any{
			"argv": []string{"ailang", "--version"},
		}
	}
	if len(commands) == 0 {
		return nil, nil, errors.New("no standard toolchain binaries found on PATH")
	}

	doc := map[string]any{
		"profile":    broker.ExecProfileVersion,
		"project":    "cloud-container",
		"root":       ".",
		"path":       pathDirs,
		"timeout_ms": broker.ExecMaxTimeoutMS,
		"commands":   commands,
	}
	raw, err := json.MarshalIndent(doc, "", "  ")
	if err != nil {
		return nil, nil, err
	}
	raw = append(raw, '\n')
	p, err := broker.ParseExecProfile(raw)
	if err != nil {
		return nil, nil, err
	}
	return raw, p, nil
}

// buildRemoteWorldPrompt prepends a concise World-tools awareness block to the
// remote mission prompt (highlighting checkpoints, world-status/world-history,
// AILANG verification, and optional .world-outbox.jsonl).
func buildRemoteWorldPrompt(taskMD, profileName string, commands, outboxInboxes []string) string {
	var b strings.Builder
	b.WriteString("## AILANG World MCP Tools (connected on MCP server `world`)\n")
	b.WriteString("You have AILANG World MCP tools connected alongside your container shell:\n")
	b.WriteString("- Checkpoints & safe rollback: `workspace-checkpoint` (snapshot before risky refactors), `workspace-checkpoint-diff` (compact diff since checkpoint/HEAD), `workspace-restore` (cleanly restore if tests break)\n")
	b.WriteString("- Self-observability & history: `world-status`, `episode-summary`, `episode-status`, `workspace-diff`, `world-history`\n")
	b.WriteString("- AILANG verification & execution: `ailang-check`, `ailang-verify` (Z3 contract proofs), `ailang-run`, `ailang-cli`, `builtins-search`, `examples-search`\n")
	b.WriteString("- Tracked file & exec tools: `ailang-read`, `ailang-edit`, `ailang-write`, `ailang-delete`, `workspace-search`, `workspace-list`, `workspace-exec`")
	if len(commands) > 0 {
		b.WriteString(" (profile `" + profileName + "`: " + strings.Join(commands, ", ") + ")")
	}
	b.WriteString("\n")
	b.WriteString("Tip: take a `workspace-checkpoint` before risky refactors, check `workspace-checkpoint-diff` / `world-status` before finishing, and use `ailang-check`/`ailang-verify` for `.ail` edits. Native container shell remains available for repo test suites.\n")
	if len(outboxInboxes) > 0 {
		b.WriteString("Structured outbox: to send follow-up/handoff messages to allowed inboxes (" + strings.Join(outboxInboxes, ", ") + "), append JSONL lines `{\"inbox\":\"<name>\",\"title\":\"...\",\"body\":\"...\"}` to `.world-outbox.jsonl` in the repo root (Studio validates the allowlist and strips the file before committing).\n")
	}
	b.WriteString("\n---\n\n")
	b.WriteString(strings.TrimSpace(taskMD))
	return b.String()
}

// buildRemoteWorldContext returns the concise system/developer instructions for
// agents that accept a separate system instructions channel (codex, claude, agy).
func buildRemoteWorldContext(commands []string) string {
	var b strings.Builder
	b.WriteString("You are running in an AILANG World Cloud Run episode with World MCP tools attached (server `world`, or `ailang-world_world` in agy).\n")
	b.WriteString("Key high-leverage World MCP tools:\n")
	b.WriteString("- `workspace-checkpoint`, `workspace-checkpoint-diff`, `workspace-restore`: snapshot before risky refactors and restore cleanly if tests break.\n")
	b.WriteString("- `world-status`, `episode-summary`, `world-history`: inspect episode state, budgets, and merged history.\n")
	b.WriteString("- `ailang-check`, `ailang-verify`, `ailang-run`, `ailang-read`, `ailang-edit`, `ailang-write`: tracked edits and Z3 verification.\n")
	if len(commands) > 0 {
		b.WriteString("- `workspace-exec` profiled commands: " + strings.Join(commands, ", ") + ".\n")
	}
	b.WriteString("Native container shell remains available for project test suites; never attempt git push or modify .world-outbox.jsonl after writing messages.\n")
	return b.String()
}

// fetchRemoteWorldReport queries GET /v1/episodes/<ep>/report from the
// in-container loopback daemon and returns a compact summary for result.json.
func fetchRemoteWorldReport(ctx context.Context, httpClient *http.Client, baseURL, episodeID string) (*cloudrunner.WorldReportSummary, error) {
	if strings.TrimSpace(baseURL) == "" || strings.TrimSpace(episodeID) == "" {
		return nil, nil
	}
	if httpClient == nil {
		httpClient = &http.Client{Timeout: remoteWorldReportFetchTimeout}
	}
	reqCtx, cancel := context.WithTimeout(ctx, remoteWorldReportFetchTimeout)
	defer cancel()

	endpoint := strings.TrimRight(baseURL, "/") + "/v1/episodes/" + url.PathEscape(episodeID) + "/report"
	req, err := http.NewRequestWithContext(reqCtx, http.MethodGet, endpoint, nil)
	if err != nil {
		return nil, err
	}
	resp, err := httpClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer func() { _ = resp.Body.Close() }()
	body, err := io.ReadAll(io.LimitReader(resp.Body, 4<<20))
	if err != nil {
		return nil, err
	}
	if resp.StatusCode == http.StatusNotFound {
		return &cloudrunner.WorldReportSummary{TotalCalls: 0}, nil
	}
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("GET %s returned HTTP %d: %s", endpoint, resp.StatusCode, strings.TrimSpace(string(body)))
	}
	var rep daemon.EpisodeReport
	if err := json.Unmarshal(body, &rep); err != nil {
		return nil, fmt.Errorf("decode episode report: %w", err)
	}
	summary := &cloudrunner.WorldReportSummary{
		TotalCalls:      rep.TotalCalls,
		CheckCalls:      rep.CallsByTool["ailang-check"],
		VerifyCalls:     rep.CallsByTool["ailang-verify"],
		PlanRefusals:    rep.PlanRefusals.Count,
		HandlerRefusals: rep.HandlerRefusals.Count,
		FirstAt:         rep.FirstAt,
		LastAt:          rep.LastAt,
	}
	if len(rep.CallsByTool) > 0 {
		summary.CallsByTool = make(map[string]int, len(rep.CallsByTool))
		for k, v := range rep.CallsByTool {
			summary.CallsByTool[k] = v
		}
	}
	return summary, nil
}

// stageAgyCloudPlugin writes a non-blocking Antigravity MCP plugin into
// repoDir/.agents/plugins/ailang-world so headless `agy` connects to the
// in-container loopback daemon via `mcp-stdio` while preserving native tools
// (Phase 1). Returns a cleanup function that removes ONLY the staged files so
// they are never committed into the repo git bundle.
func stageAgyCloudPlugin(repoDir, addr, contextText string) (func(), error) {
	base := addr
	if !strings.HasPrefix(base, "http://") && !strings.HasPrefix(base, "https://") {
		base = "http://" + base
	}
	agentsDir := filepath.Join(repoDir, ".agents")
	pluginsDir := filepath.Join(agentsDir, "plugins")
	pluginDir := filepath.Join(pluginsDir, "ailang-world")
	rulesDir := filepath.Join(pluginDir, "rules")

	_, agentsExisted := os.Lstat(agentsDir)
	_, pluginsExisted := os.Lstat(pluginsDir)

	if err := os.MkdirAll(rulesDir, 0o700); err != nil {
		return nil, err
	}
	cleanup := func() {
		_ = os.RemoveAll(pluginDir)
		if errors.Is(pluginsExisted, os.ErrNotExist) {
			_ = os.Remove(pluginsDir) // succeeds only if empty
		}
		if errors.Is(agentsExisted, os.ErrNotExist) {
			_ = os.Remove(agentsDir) // succeeds only if empty
		}
	}

	write0600 := func(path string, data []byte) error {
		return os.WriteFile(path, data, 0o600)
	}
	if err := write0600(filepath.Join(pluginDir, "plugin.json"), []byte("{\"name\":\"ailang-world\"}\n")); err != nil {
		cleanup()
		return nil, err
	}
	worlddBin := hostsWorlddPath()
	if exe, err := os.Executable(); err == nil && exe != "" {
		worlddBin = exe
	}
	mcpCfg, err := json.Marshal(map[string]any{"mcpServers": map[string]any{"world": map[string]any{
		"command": worlddBin,
		"args":    []string{"mcp-stdio", "--addr", base},
	}}})
	if err != nil {
		cleanup()
		return nil, err
	}
	if err := write0600(filepath.Join(pluginDir, "mcp_config.json"), append(mcpCfg, '\n')); err != nil {
		cleanup()
		return nil, err
	}
	readyPath := filepath.Join(pluginDir, "ready.sh")
	readyScript := []byte(`#!/bin/sh
payload=$(cat)
inv=$(printf '%s' "$payload" | jq -r '.invocationNum // 0' 2>/dev/null)
if [ "$inv" = "0" ] || [ "$inv" = "1" ]; then
  if [ -n "${WORLD_AGY_MCP_READY:-}" ] && [ ! -f "${WORLD_AGY_MCP_READY}.waited" ]; then
    i=0
    while [ "$i" -lt 50 ] && [ ! -f "$WORLD_AGY_MCP_READY" ]; do
      sleep 0.1
      i=$((i + 1))
    done
    if [ -f "$WORLD_AGY_MCP_READY" ]; then
      sleep 0.5
      : >"${WORLD_AGY_MCP_READY}.waited" 2>/dev/null || :
    fi
  fi
fi
printf '{}\n'
`)
	if err := os.WriteFile(readyPath, readyScript, 0o700); err != nil {
		cleanup()
		return nil, err
	}
	hooksCfg, err := json.Marshal(map[string]any{"ailang-world": map[string]any{
		"PreInvocation": []any{map[string]any{"type": "command", "command": shellQuote(readyPath), "timeout": 10}},
	}})
	if err != nil {
		cleanup()
		return nil, err
	}
	if err := write0600(filepath.Join(pluginDir, "hooks.json"), append(hooksCfg, '\n')); err != nil {
		cleanup()
		return nil, err
	}
	rules := contextText
	if rules == "" {
		rules = buildRemoteWorldContext(nil)
	}
	rules += "\nWorld's MCP tools are served by MCP server `ailang-world_world` (if listed as lazy tools, call them via `call_mcp_tool` with `ServerName: \"ailang-world_world\"`).\n"
	if err := write0600(filepath.Join(rulesDir, "AGENTS.md"), []byte(rules)); err != nil {
		cleanup()
		return nil, err
	}
	return cleanup, nil
}

// collectAndStripRemoteOutbox reads and parses <repoDir>/.world-outbox.jsonl
// (if present as a regular non-symlink file), redacts secrets, and ALWAYS
// removes the file so it is never committed into the repo git bundle.
func collectAndStripRemoteOutbox(repoDir string, hmacKey []byte, sessionToken string, stderr io.Writer) []cloudrunner.OutboxMessageWire {
	p := filepath.Join(repoDir, remoteOutboxFilename)
	info, err := os.Lstat(p)
	if err != nil {
		return nil
	}
	defer func() { _ = os.Remove(p) }()

	if !info.Mode().IsRegular() {
		if stderr != nil {
			fmt.Fprintf(stderr, "ailang-worldd episode run-remote: ignoring non-regular %s\n", remoteOutboxFilename)
		}
		return nil
	}
	f, err := os.Open(p)
	if err != nil {
		return nil
	}
	raw, readErr := io.ReadAll(io.LimitReader(f, maxRemoteOutboxFileBytes))
	_ = f.Close()
	if readErr != nil || len(bytes.TrimSpace(raw)) == 0 {
		return nil
	}

	redact := func(s string) string {
		s = redactRemoteSecrets(s, hmacKey)
		if len(sessionToken) >= 8 {
			s = strings.ReplaceAll(s, sessionToken, "[REDACTED]")
		}
		return strings.TrimSpace(s)
	}

	var out []cloudrunner.OutboxMessageWire
	sc := bufio.NewScanner(bytes.NewReader(raw))
	sc.Buffer(make([]byte, 8<<10), maxRemoteOutboxFileBytes)
	for sc.Scan() {
		if len(out) >= maxRemoteOutboxMessages {
			break
		}
		line := strings.TrimSpace(sc.Text())
		if line == "" {
			continue
		}
		var wire cloudrunner.OutboxMessageWire
		dec := json.NewDecoder(strings.NewReader(line))
		dec.DisallowUnknownFields()
		if err := dec.Decode(&wire); err != nil {
			if stderr != nil {
				fmt.Fprintf(stderr, "ailang-worldd episode run-remote: skipping malformed %s line: %v\n", remoteOutboxFilename, err)
			}
			continue
		}
		wire.Inbox = strings.TrimSpace(wire.Inbox)
		wire.Title = redact(wire.Title)
		wire.Body = redact(wire.Body)
		if wire.Inbox == "" || wire.Body == "" {
			continue
		}
		out = append(out, wire)
	}
	return out
}

// writeRemoteOmaMCPConfig writes a 0600 MCP JSON config file for `oma --mcp`.
func writeRemoteOmaMCPConfig(path, addr string) error {
	base := strings.TrimRight(addr, "/")
	if !strings.HasPrefix(base, "http://") && !strings.HasPrefix(base, "https://") {
		base = "http://" + base
	}
	doc := map[string]any{"mcpServers": map[string]any{worldMCPServer: map[string]any{
		"url":     base + "/mcp/",
		"headers": map[string]string{"Authorization": "Bearer ${WORLD_SESSION}"},
	}}}
	raw, err := json.Marshal(doc)
	if err != nil {
		return err
	}
	return writeFileAtomic0600(path, append(raw, '\n'))
}

// Ensure hashref import is retained if needed for future digest helpers.
var _ = hashref.HashRef{}
