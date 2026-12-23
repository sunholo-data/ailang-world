package daemon

import (
	"context"
	"fmt"
	"io"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strings"
	"sync"

	"github.com/sunholo-data/ailang-world/host/authority"
	"github.com/sunholo-data/ailang-world/host/connector"
	"github.com/sunholo-data/ailang-world/host/worktree"
)

// EffectMcpCall is the Row 277 grant effect name authorizing connector calls.
const EffectMcpCall = "Mcp.Call"

// daemonConnectors loads pinned world/connector/v1 configs from ConnectorsDir
// at daemon startup and implements projection.ConnectorProvider per session.
type daemonConnectors struct {
	configs    []*connector.Config
	workspace  *workspaceTools
	appRunsDir string
	errLog     io.Writer

	mu           sync.Mutex
	gateways     map[string]*connector.Gateway
	epCtxs       map[string]connector.EpisodeContext
	ghRunner     connector.GHRunner     // test override
	chromeRunner connector.ChromeRunner // test override
	chromeHTTP   connector.ChromeHTTP   // test override
}

func newDaemonConnectors(dir string, ws *workspaceTools, errLog io.Writer) *daemonConnectors {
	dc := &daemonConnectors{
		workspace: ws,
		errLog:    errLog,
		gateways:  map[string]*connector.Gateway{},
		epCtxs:    map[string]connector.EpisodeContext{},
	}
	if dir == "" {
		return dc
	}
	entries, err := os.ReadDir(dir)
	if err != nil {
		if !os.IsNotExist(err) && errLog != nil {
			fmt.Fprintf(errLog, "ailang-worldd: connectors dir %q unreadable: %v\n", dir, err)
		}
		return dc
	}
	var names []string
	for _, e := range entries {
		if e.IsDir() || !strings.HasSuffix(e.Name(), ".json") || strings.HasSuffix(e.Name(), ".proposed.json") {
			continue
		}
		names = append(names, e.Name())
	}
	sort.Strings(names)
	seen := map[string]bool{}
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
		dc.configs = append(dc.configs, cfg)
	}
	return dc
}

func (dc *daemonConnectors) setGHRunner(r connector.GHRunner) {
	dc.mu.Lock()
	defer dc.mu.Unlock()
	dc.ghRunner = r
	for _, gw := range dc.gateways {
		gw.SetGHRunner(r)
	}
}

func (dc *daemonConnectors) setChromeRunner(r connector.ChromeRunner) {
	dc.mu.Lock()
	defer dc.mu.Unlock()
	dc.chromeRunner = r
	for _, gw := range dc.gateways {
		gw.SetChromeRunner(r)
	}
}

func (dc *daemonConnectors) setChromeHTTP(h connector.ChromeHTTP) {
	dc.mu.Lock()
	defer dc.mu.Unlock()
	dc.chromeHTTP = h
	for _, gw := range dc.gateways {
		gw.SetChromeHTTP(h)
	}
}

func (dc *daemonConnectors) gatewayFor(binding *authority.SessionBinding) *connector.Gateway {
	if dc == nil || binding == nil || len(dc.configs) == 0 {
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
	if dc.chromeRunner != nil {
		gw.SetChromeRunner(dc.chromeRunner)
	}
	if dc.chromeHTTP != nil {
		gw.SetChromeHTTP(dc.chromeHTTP)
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
		if cached.AppRunsDir == "" && dc.appRunsDir != "" {
			cached.AppRunsDir = dc.appRunsDir
		}
		dc.mu.Unlock()
		return cached
	}
	dc.mu.Unlock()

	ep := connector.EpisodeContext{
		EpisodeID:  episodeID,
		AppRunsDir: dc.appRunsDir,
	}
	if dc.workspace != nil {
		if root, ok := dc.workspace.episodeRoot(episodeID); ok {
			ep.RepoRoot = root
			ep.Worktree = root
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
	gw := dc.gatewayFor(binding)
	if gw == nil {
		return nil, fmt.Errorf("connector %s/%s: not authorized for this session", connName, toolName)
	}
	if dc.isChromeConnector(connName) && hasNonEmptyOutPath(args) && !bindingHasWorkspaceWrite(binding) {
		return nil, fmt.Errorf("connector %s/%s: argument \"out_path\" requires a Workspace.Write grant (omit out_path to capture into world/app-run/v1 only)", connName, toolName)
	}
	epCtx := dc.episodeContext(ctx, binding.EpisodeID)
	if pkgDir := narrowBindingPackageDir(binding); pkgDir != "" {
		epCtx.PackageDir = pkgDir
	}
	return gw.Call(ctx, epCtx, connName, toolName, args)
}

func (dc *daemonConnectors) isChromeConnector(connName string) bool {
	if dc == nil {
		return false
	}
	for _, cfg := range dc.configs {
		if cfg != nil && cfg.Name == connName {
			return cfg.Transport == connector.TransportChrome
		}
	}
	return false
}

func hasNonEmptyOutPath(args map[string]any) bool {
	if args == nil {
		return false
	}
	raw, ok := args["out_path"]
	if !ok || raw == nil {
		return false
	}
	s, ok := raw.(string)
	return !ok || strings.TrimSpace(s) != ""
}

func bindingHasWorkspaceWrite(binding *authority.SessionBinding) bool {
	if binding == nil {
		return false
	}
	for _, cap := range binding.Caps {
		if cap.Effect == "Workspace.Write" && cap.Budget > 0 {
			return true
		}
	}
	return false
}

// narrowBindingPackageDir returns the worktree-relative package directory when
// a session's Workspace.Write capabilities are narrowed strictly to one
// `package:<dir>` scope (Row 291) with no unrestricted `worktree` write grant.
func narrowBindingPackageDir(binding *authority.SessionBinding) string {
	if binding == nil {
		return ""
	}
	var pkgDir string
	for _, cap := range binding.Caps {
		if cap.Effect != "Workspace.Write" || cap.Budget <= 0 {
			continue
		}
		if cap.Scope == "worktree" {
			return ""
		}
		if dir, ok := strings.CutPrefix(cap.Scope, "package:"); ok && dir != "" {
			if pkgDir != "" && pkgDir != dir {
				return ""
			}
			pkgDir = dir
		}
	}
	return pkgDir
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
