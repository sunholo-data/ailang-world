package daemon

import (
	"bufio"
	"context"
	"fmt"
	"io"
	"io/fs"
	"net/http"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"

	"github.com/sunholo-data/ailang-world/host/connector"
)

// W3-3 (design_docs/planned/w-world-os-assistant.md §3 Bridge 3a): unified
// read-only Component & App Directory served at GET /surface/directory.json.
// Aggregates installed World Apps, configured MCP Connectors (with zero
// secrets, env values, secret paths, or command arguments exposed), and
// reusable AILANG packages from the local workspace package cache.
const (
	SurfaceDirectorySchema = "world/surface-directory/v1"

	maxDirectoryPackages  = 100
	maxDirectoryWalkFiles = 5000
	maxTomlManifestBytes  = 64 * 1024
)

type surfaceDirectoryResponse struct {
	Schema     string                      `json:"schema"`
	Apps       []surfaceDirectoryApp       `json:"apps"`
	Connectors []surfaceDirectoryConnector `json:"connectors"`
	Packages   []surfaceDirectoryPackage   `json:"packages"`
	Truncated  *surfaceDirectoryTruncated  `json:"truncated,omitempty"`
}

type surfaceDirectoryTruncated struct {
	Packages bool `json:"packages,omitempty"`
}

type surfaceDirectoryApp struct {
	Name           string   `json:"name"`
	Title          string   `json:"title,omitempty"`
	Description    string   `json:"description,omitempty"`
	Version        int64    `json:"version,omitempty"`
	State          string   `json:"state,omitempty"`
	Launchable     bool     `json:"launchable"`
	Valid          bool     `json:"valid"`
	Agent          string   `json:"agent,omitempty"`
	Mode           string   `json:"mode,omitempty"`
	InputsSummary  string   `json:"inputs_summary,omitempty"`
	Outputs        []string `json:"outputs,omitempty"`
	OutputsSummary string   `json:"outputs_summary,omitempty"`
	Views          []string `json:"views,omitempty"`
}

type surfaceDirectoryConnector struct {
	Name           string   `json:"name"`
	Transport      string   `json:"transport"`
	CommandSummary string   `json:"command_summary,omitempty"`
	ToolCount      int      `json:"tool_count"`
	Tools          []string `json:"tools"`
}

type surfaceDirectoryPackage struct {
	Name        string `json:"name"`
	Version     string `json:"version,omitempty"`
	Description string `json:"description,omitempty"`
}

// handleSurfaceDirectory serves GET /surface/directory.json behind approvalRoute.
func (d *Daemon) handleSurfaceDirectory(w http.ResponseWriter, r *http.Request, _ []string) {
	if r.URL.RawQuery != "" {
		writeApprovalRefusal(w, http.StatusBadRequest, "BadRequest", unknownSurfaceKeyMessage)
		return
	}
	timeout := d.readDeadline
	if timeout <= 0 {
		timeout = readDeadline
	}
	ctx, cancel := context.WithTimeout(r.Context(), timeout)
	defer cancel()

	resp := d.readSurfaceDirectory(ctx)
	writeApprovalJSON(w, http.StatusOK, resp)
}

// readSurfaceDirectory collects the three read-only catalogs fail-softly:
// missing or unconfigured sources yield empty slices rather than errors.
func (d *Daemon) readSurfaceDirectory(ctx context.Context) surfaceDirectoryResponse {
	apps := d.readDirectoryApps(ctx)
	connectors := d.readDirectoryConnectors()
	packages, pkgTruncated := d.readDirectoryPackages()

	resp := surfaceDirectoryResponse{
		Schema:     SurfaceDirectorySchema,
		Apps:       apps,
		Connectors: connectors,
		Packages:   packages,
	}
	if pkgTruncated {
		resp.Truncated = &surfaceDirectoryTruncated{Packages: true}
	}
	return resp
}

func (d *Daemon) readDirectoryApps(ctx context.Context) []surfaceDirectoryApp {
	rows, err := d.readSurfaceApps(ctx)
	if err != nil || len(rows) == 0 {
		return []surfaceDirectoryApp{}
	}
	out := make([]surfaceDirectoryApp, 0, len(rows))
	for _, r := range rows {
		entry := surfaceDirectoryApp{
			Name:           r.Name,
			Title:          r.Title,
			Description:    r.Summary,
			Version:        r.Version,
			State:          r.State,
			Launchable:     r.Launchable,
			Valid:          r.Valid,
			Agent:          r.Agent,
			Mode:           r.Mode,
			InputsSummary:  summarizeAppInputs(r),
			Outputs:        append([]string(nil), r.Outputs...),
			OutputsSummary: strings.Join(r.Outputs, ", "),
			Views:          append([]string(nil), r.Views...),
		}
		out = append(out, entry)
	}
	sort.Slice(out, func(i, j int) bool {
		return out[i].Name < out[j].Name
	})
	return out
}

func summarizeAppInputs(r surfaceAppEntry) string {
	var parts []string
	if r.RepoKind != "" {
		parts = append(parts, r.RepoKind)
	}
	if len(r.Grants) > 0 {
		parts = append(parts, fmt.Sprintf("%d grant(s)", len(r.Grants)))
	}
	return strings.Join(parts, " · ")
}

func (d *Daemon) readDirectoryConnectors() []surfaceDirectoryConnector {
	if d.connectors == nil || len(d.connectors.configs) == 0 {
		return []surfaceDirectoryConnector{}
	}
	out := make([]surfaceDirectoryConnector, 0, len(d.connectors.configs))
	for _, cfg := range d.connectors.configs {
		if cfg == nil {
			continue
		}
		tools := make([]string, 0, len(cfg.Tools))
		for toolName := range cfg.Tools {
			tools = append(tools, toolName)
		}
		sort.Strings(tools)
		out = append(out, surfaceDirectoryConnector{
			Name:           cfg.Name,
			Transport:      cfg.Transport,
			CommandSummary: safeConnectorCommandSummary(cfg),
			ToolCount:      len(tools),
			Tools:          tools,
		})
	}
	sort.Slice(out, func(i, j int) bool {
		return out[i].Name < out[j].Name
	})
	return out
}

// safeConnectorCommandSummary returns only a non-sensitive command summary:
// for stdio connectors, strictly the binary basename (never directory paths,
// arguments, flags, tokens, or env/secret references).
func safeConnectorCommandSummary(cfg *connector.Config) string {
	switch cfg.Transport {
	case connector.TransportStdio:
		if len(cfg.Command) > 0 && cfg.Command[0] != "" {
			return filepath.Base(cfg.Command[0])
		}
		return "stdio"
	case connector.TransportGHRead:
		return "gh-read"
	case connector.TransportAilangMessages:
		return "ailang messages"
	case connector.TransportWorldInspect:
		return "world-inspect"
	case connector.TransportDocparse:
		return "docparse"
	case connector.TransportChrome:
		return "chrome"
	default:
		return cfg.Transport
	}
}

func (d *Daemon) readDirectoryPackages() ([]surfaceDirectoryPackage, bool) {
	cacheDir := d.cfg.WorkspacePackageCache
	if cacheDir == "" && d.workspace != nil {
		cacheDir = d.workspace.packageCache
	}
	if cacheDir == "" {
		return []surfaceDirectoryPackage{}, false
	}
	info, err := os.Stat(cacheDir)
	if err != nil || !info.IsDir() {
		return []surfaceDirectoryPackage{}, false
	}

	pkgs := make([]surfaceDirectoryPackage, 0)
	truncated := false
	visited := 0

	_ = filepath.WalkDir(cacheDir, func(path string, entry fs.DirEntry, walkErr error) error {
		if walkErr != nil {
			return nil
		}
		visited++
		if visited > maxDirectoryWalkFiles {
			truncated = true
			return filepath.SkipAll
		}
		if entry.Type()&os.ModeSymlink != 0 {
			if entry.IsDir() {
				return filepath.SkipDir
			}
			return nil
		}
		if entry.IsDir() || entry.Name() != "ailang.toml" {
			return nil
		}
		if len(pkgs) >= maxDirectoryPackages {
			truncated = true
			return filepath.SkipAll
		}
		pkg, ok := readAilangTomlPackage(cacheDir, path)
		if !ok {
			return nil
		}
		pkgs = append(pkgs, pkg)
		return nil
	})

	sort.Slice(pkgs, func(i, j int) bool {
		if pkgs[i].Name != pkgs[j].Name {
			return pkgs[i].Name < pkgs[j].Name
		}
		return pkgs[i].Version < pkgs[j].Version
	})
	return pkgs, truncated
}

func readAilangTomlPackage(cacheDir, tomlPath string) (surfaceDirectoryPackage, bool) {
	f, err := os.Open(tomlPath)
	if err != nil {
		return surfaceDirectoryPackage{}, false
	}
	defer f.Close()

	var pkg surfaceDirectoryPackage
	inPackage := false
	sc := bufio.NewScanner(io.LimitReader(f, maxTomlManifestBytes))
	for sc.Scan() {
		line := strings.TrimSpace(sc.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		if strings.HasPrefix(line, "[") {
			section := strings.TrimSpace(stripTomlComment(line))
			inPackage = section == "[package]"
			continue
		}
		if !inPackage {
			continue
		}
		k, v, ok := parseTomlKeyString(line)
		if !ok {
			continue
		}
		switch k {
		case "name":
			pkg.Name = v
		case "version":
			pkg.Version = v
		case "description":
			pkg.Description = v
		}
	}

	if pkg.Name == "" || pkg.Version == "" {
		if rel, err := filepath.Rel(cacheDir, tomlPath); err == nil {
			segs := strings.Split(filepath.ToSlash(rel), "/")
			if len(segs) == 4 && segs[3] == "ailang.toml" {
				if pkg.Name == "" {
					pkg.Name = segs[0] + "/" + segs[1]
				}
				if pkg.Version == "" {
					pkg.Version = segs[2]
				}
			}
		}
	}
	if pkg.Name == "" {
		return surfaceDirectoryPackage{}, false
	}
	return pkg, true
}

func stripTomlComment(s string) string {
	inDouble := false
	inSingle := false
	escaped := false
	for i := 0; i < len(s); i++ {
		c := s[i]
		if escaped {
			escaped = false
			continue
		}
		if c == '\\' && inDouble {
			escaped = true
			continue
		}
		if c == '"' && !inSingle {
			inDouble = !inDouble
		} else if c == '\'' && !inDouble {
			inSingle = !inSingle
		} else if c == '#' && !inDouble && !inSingle {
			return s[:i]
		}
	}
	return s
}

func parseTomlKeyString(line string) (string, string, bool) {
	eq := strings.IndexByte(line, '=')
	if eq <= 0 {
		return "", "", false
	}
	key := strings.TrimSpace(line[:eq])
	rawVal := strings.TrimSpace(stripTomlComment(line[eq+1:]))
	if len(rawVal) < 2 {
		return "", "", false
	}
	if rawVal[0] == '"' && rawVal[len(rawVal)-1] == '"' {
		val, err := strconv.Unquote(rawVal)
		if err != nil {
			return "", "", false
		}
		return key, strings.TrimSpace(val), true
	}
	if rawVal[0] == '\'' && rawVal[len(rawVal)-1] == '\'' {
		return key, strings.TrimSpace(rawVal[1 : len(rawVal)-1]), true
	}
	return "", "", false
}
