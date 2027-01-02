package daemon

import (
	"bytes"
	"context"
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
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"time"

	"github.com/sunholo-data/ailang-world/host/connector"
	"github.com/sunholo-data/ailang-world/host/worldappail"
)

const (
	// SurfaceAppConnectorsSchema is the response schema for GET /surface/apps/connectors.json.
	SurfaceAppConnectorsSchema = "world/surface-app-connectors/v1"
	// SurfaceAppConnectorCallSchema is the response schema for POST /surface/apps/connectors/call.
	SurfaceAppConnectorCallSchema = "world/surface-app-connector-call/v1"
	// SurfaceConnectorOutputSchema is the schema stored inside output.json for connector app runs.
	SurfaceConnectorOutputSchema = "world/connector-output/v1"

	secretStatusReady         = "ready"
	secretStatusMissingSecret = "missing_secret"
	secretStatusInvalidPerms  = "invalid_perms"

	maxSurfaceConnectorCallBytes = 64 * 1024 // 64 KiB
	surfaceConnectorCallTimeout  = 60 * time.Second
)

var safeConnectorToolRe = regexp.MustCompile(`^[a-zA-Z0-9][a-zA-Z0-9._-]{0,63}$`)

// surfaceConnectorCallFn is a package-level test seam that replaces the live
// connector.Gateway.Call execution in handleSurfaceAppConnectorCall without
// modifying Daemon struct fields in daemon.go. Tests must reset it to nil via
// t.Cleanup.
var surfaceConnectorCallFn func(ctx context.Context, cfg *connector.Config, toolName string, args map[string]any) (*connector.CallRecord, error)

// surfaceAppConnectorTool describes one allowlisted tool on a connector.
type surfaceAppConnectorTool struct {
	Name        string `json:"name"`
	Mode        string `json:"mode"`
	Description string `json:"description,omitempty"`
}

// surfaceAppConnectorEntry describes one installed connector or built-in template
// returned by GET /surface/apps/connectors.json. Never includes secret contents,
// secret paths, headers, or command arguments.
type surfaceAppConnectorEntry struct {
	Name            string                          `json:"name"`
	Installed       bool                            `json:"installed"`
	Ready           bool                            `json:"ready"`
	ReadinessStatus string                          `json:"readiness_status,omitempty"`
	Transport       string                          `json:"transport,omitempty"`
	Tools           []surfaceAppConnectorTool       `json:"tools"`
	AllowedDomains  []string                        `json:"allowed_domains,omitempty"`
	SecretStatus    string                          `json:"secret_status,omitempty"`
	SecretSource    string                          `json:"secret_source,omitempty"`
	SecretSources   []connector.SecretSourceSummary `json:"secret_sources,omitempty"`
	Issues          []connector.ReadinessIssue      `json:"issues,omitempty"`
	VerifiedLive    bool                            `json:"verified_live"`
	VerifiedAt      string                          `json:"verified_at,omitempty"`
	LastStatus      string                          `json:"last_status,omitempty"`
	LastError       string                          `json:"last_error,omitempty"`
	LastErrorAt     string                          `json:"last_error_at,omitempty"`
	Digest          string                          `json:"digest,omitempty"`
	Error           string                          `json:"error,omitempty"`
	SetupHint       string                          `json:"setup_hint,omitempty"`
}

type surfaceAppConnectorsResponse struct {
	Schema     string                     `json:"schema"`
	Connectors []surfaceAppConnectorEntry `json:"connectors"`
}

type surfaceAppConnectorCallRequest struct {
	Connector string         `json:"connector"`
	Tool      string         `json:"tool"`
	Args      map[string]any `json:"args,omitempty"`
}

type surfaceAppConnectorCallReply struct {
	Schema          string            `json:"schema"`
	Connector       string            `json:"connector"`
	Tool            string            `json:"tool"`
	Mode            string            `json:"mode"`
	Truth           string            `json:"truth"`
	RunRef          string            `json:"run_ref,omitempty"`
	Run             AppRunRecord      `json:"run"`
	Response        string            `json:"response,omitempty"`
	A2UICards       []json.RawMessage `json:"a2ui_cards,omitempty"`
	SummaryMarkdown string            `json:"summary_markdown,omitempty"`
	AILSource       string            `json:"ail_source,omitempty"`
	AILSourceSHA256 string            `json:"ail_source_sha256,omitempty"`
	BlockedHost     string            `json:"blocked_host,omitempty"`
	AllowedDomains  []string          `json:"allowed_domains,omitempty"`
	Error           string            `json:"error,omitempty"`
}

type surfaceConnectorOutputEnvelope struct {
	Schema          string            `json:"schema"`
	Connector       string            `json:"connector"`
	ConnectorSHA256 string            `json:"connector_sha256,omitempty"`
	Tool            string            `json:"tool"`
	Mode            string            `json:"mode"`
	Truth           string            `json:"truth"`
	RequestSHA256   string            `json:"request_sha256,omitempty"`
	ResponseSHA256  string            `json:"response_sha256,omitempty"`
	DurationMS      int64             `json:"duration_ms"`
	Result          json.RawMessage   `json:"result,omitempty"`
	ResultText      string            `json:"result_text,omitempty"`
	A2UICards       []json.RawMessage `json:"a2ui_cards,omitempty"`
	SummaryMarkdown string            `json:"summary_markdown,omitempty"`
	AILSource       string            `json:"ail_source,omitempty"`
	AILSourceSHA256 string            `json:"ail_source_sha256,omitempty"`
}

type builtinConnectorTemplate struct {
	Name           string
	Transport      string
	SecretStatus   string
	SetupHint      string
	AllowedDomains []string
	Tools          []surfaceAppConnectorTool
}

var builtinSurfaceConnectorTemplates = []builtinConnectorTemplate{
	{
		Name:         "analytics",
		Transport:    connector.TransportStdio,
		SecretStatus: secretStatusMissingSecret,
		SetupHint:    "brew install uv\nailang-worldd connector setup analytics\n# Resolves analytics-mcp (or uvx analytics-mcp) and verifies mode-0600 ADC with analytics.readonly scope.\n# Verify live: ailang-worldd doctor --online",
		Tools: []surfaceAppConnectorTool{
			{Name: "get_account_summaries", Mode: connector.ModeRead, Description: "List accessible Google Analytics accounts and GA4 property IDs"},
			{Name: "get_custom_dimensions_and_metrics", Mode: connector.ModeRead, Description: "List custom dimensions and metrics defined on a GA4 property"},
			{Name: "get_property_details", Mode: connector.ModeRead, Description: "Inspect configuration metadata for one GA4 property"},
			{Name: "run_realtime_report", Mode: connector.ModeRead, Description: "Run a read-only GA4 realtime report over recent activity"},
			{Name: "run_report", Mode: connector.ModeRead, Description: "Run a read-only GA4 Data API report (official analytics-mcp)"},
		},
	},
	{
		Name:         "bigquery",
		Transport:    connector.TransportStdio,
		SecretStatus: secretStatusMissingSecret,
		SetupHint:    "brew install mcp-toolbox\nailang-worldd connector setup bigquery\n# Detects your gcloud default project (queries are billed to it) and verifies mode-0600 ADC.\n# Verify live: ailang-worldd doctor --online",
		Tools: []surfaceAppConnectorTool{
			{Name: "execute_sql", Mode: connector.ModeRead, Description: "Run read-only BigQuery SQL query (Google MCP Toolbox)"},
			{Name: "get_dataset_info", Mode: connector.ModeRead, Description: "Inspect BigQuery dataset metadata"},
			{Name: "get_table_info", Mode: connector.ModeRead, Description: "Inspect BigQuery table schema"},
			{Name: "list_dataset_ids", Mode: connector.ModeRead, Description: "List accessible BigQuery dataset IDs"},
			{Name: "list_table_ids", Mode: connector.ModeRead, Description: "List table IDs in a BigQuery dataset"},
		},
	},
	{
		Name:         "blender",
		Transport:    connector.TransportStdio,
		SecretStatus: secretStatusReady,
		SetupHint:    "brew install uv\nailang-worldd connector setup blender\n# Connects over local loopback (127.0.0.1:9876) to BlenderMCP with zero Python exec and zero secrets.\n# Verify live: ailang-worldd doctor --online",
		Tools: []surfaceAppConnectorTool{
			{Name: "export_glb", Mode: connector.ModeRead, Description: "Export active scene or named object to a confined glTF binary (.glb) in world/app-run/v1"},
			{Name: "get_object_info", Mode: connector.ModeRead, Description: "Inspect one named Blender object's transform, mesh stats, and materials"},
			{Name: "get_scene_info", Mode: connector.ModeRead, Description: "Inspect active Blender scene hierarchy, cameras, lights, and render settings"},
			{Name: "get_viewport_screenshot", Mode: connector.ModeRead, Description: "Capture a bounded Blender viewport screenshot (.png) into world/app-run/v1"},
			{Name: "render_scene", Mode: connector.ModeRead, Description: "Render the active Blender scene to a confined .png/.jpg/.webp artifact in world/app-run/v1"},
		},
	},
	{
		Name:           "browser",
		Transport:      connector.TransportStdio,
		SecretStatus:   secretStatusReady,
		AllowedDomains: []string{"localhost", "127.0.0.1"},
		SetupHint:      "ailang-worldd connector setup browser\n# Resolves npx and configures domain-allowlisted Playwright MCP.\n# Verify live: ailang-worldd doctor --online",
		Tools: []surfaceAppConnectorTool{
			{Name: "browser_console_messages", Mode: connector.ModeRead, Description: "Read browser console messages"},
			{Name: "browser_navigate", Mode: connector.ModeRead, Description: "Navigate confined browser to an allowlisted URL"},
			{Name: "browser_snapshot", Mode: connector.ModeRead, Description: "Capture accessibility snapshot of the page"},
			{Name: "browser_take_screenshot", Mode: connector.ModeRead, Description: "Capture screenshot of the current viewport"},
		},
	},
	{
		Name:         "docs",
		Transport:    connector.TransportHTTP,
		SecretStatus: secretStatusReady,
		SetupHint:    "ailang-worldd connector setup docs\n# No credentials required.\n# Verify live: ailang-worldd doctor --online",
		Tools: []surfaceAppConnectorTool{
			{Name: "gemini_get_doc", Mode: connector.ModeRead, Description: "Retrieve full content of a documentation chunk by chunk_id"},
			{Name: "gemini_search_docs", Mode: connector.ModeRead, Description: "Search official Google Gemini API & SDK documentation"},
		},
	},
	{
		Name:         "email",
		Transport:    connector.TransportStdio,
		SecretStatus: secretStatusReady,
		SetupHint:    "ailang-worldd connector setup email\n# Resolves your local eparse_mcp_serve.sh path.\n# Verify live: ailang-worldd doctor --online",
		Tools: []surfaceAppConnectorTool{
			{Name: "email_attachments", Mode: connector.ModeRead, Description: "List attachments and extracted text metadata for a message"},
			{Name: "email_github", Mode: connector.ModeRead, Description: "Triage GitHub notification mail into needs-you, CI, and chatter"},
			{Name: "email_new", Mode: connector.ModeRead, Description: "List recent incoming mail over a time window"},
			{Name: "email_query", Mode: connector.ModeRead, Description: "Filter emails by structured headers (from:, subject:, after:)"},
			{Name: "email_search", Mode: connector.ModeRead, Description: "Hybrid semantic + keyword search over indexed email bodies"},
			{Name: "email_search_attachments", Mode: connector.ModeRead, Description: "Search inside parsed PDF, DOCX, and spreadsheet email attachments"},
			{Name: "email_show", Mode: connector.ModeRead, Description: "Read one message by message_id or search term"},
			{Name: "email_stats", Mode: connector.ModeRead, Description: "Check local email archive counts and per-mailbox sync freshness"},
			{Name: "email_thread", Mode: connector.ModeRead, Description: "Display a complete conversation thread in chronological order"},
			{Name: "email_triage_summary", Mode: connector.ModeRead, Description: "Summarize distribution across email triage categories"},
		},
	},
	{
		Name:         "gcs",
		Transport:    connector.TransportStdio,
		SecretStatus: secretStatusMissingSecret,
		SetupHint:    "ailang-worldd connector setup gcs\n# Resolves node + mcp_proxy_bundle.cjs and verifies mode-0600 ADC.\n# Verify live: ailang-worldd doctor --online",
		Tools: []surfaceAppConnectorTool{
			{Name: "get_bucket_metadata", Mode: connector.ModeRead, Description: "Inspect metadata for one Cloud Storage bucket"},
			{Name: "get_object_metadata", Mode: connector.ModeRead, Description: "Inspect metadata, size, and content type for one object"},
			{Name: "list_buckets", Mode: connector.ModeRead, Description: "List Cloud Storage buckets in a GCP project"},
			{Name: "list_objects", Mode: connector.ModeRead, Description: "List objects inside a Cloud Storage bucket by prefix"},
			{Name: "read_object", Mode: connector.ModeRead, Description: "Read a bounded object (up to 8 MiB) from Cloud Storage"},
		},
	},
	{
		Name:         "github",
		Transport:    connector.TransportHTTP,
		SecretStatus: secretStatusMissingSecret,
		SetupHint:    "ailang-worldd connector setup github\n# Recommended: 1Password (op://) first when op CLI is installed, or mode-0600 file fallback (no shell history).\n# Verify live: ailang-worldd doctor --online",
		Tools: []surfaceAppConnectorTool{
			{Name: "get_issue", Mode: connector.ModeRead, Description: "Fetch full details and comments for one GitHub issue"},
			{Name: "get_pull_request", Mode: connector.ModeRead, Description: "Inspect metadata and status for one GitHub pull request"},
			{Name: "list_issues", Mode: connector.ModeRead, Description: "List issues in a GitHub repository"},
			{Name: "list_pull_requests", Mode: connector.ModeRead, Description: "List pull requests in a GitHub repository"},
			{Name: "search_code", Mode: connector.ModeRead, Description: "Search code across accessible GitHub repositories"},
			{Name: "search_issues", Mode: connector.ModeRead, Description: "Search GitHub issues and pull requests"},
		},
	},
	{
		Name:         "sentry",
		Transport:    connector.TransportHTTP,
		SecretStatus: secretStatusMissingSecret,
		SetupHint:    "ailang-worldd connector setup sentry\n# Recommended: 1Password (op://) first when op CLI is installed, or mode-0600 file fallback (uses Authorization: Sentry-Bearer).\n# Verify live: ailang-worldd doctor --online",
		Tools: []surfaceAppConnectorTool{
			{Name: "find_organizations", Mode: connector.ModeRead, Description: "List accessible Sentry organizations"},
			{Name: "find_projects", Mode: connector.ModeRead, Description: "List accessible Sentry projects"},
			{Name: "get_issue_details", Mode: connector.ModeRead, Description: "Fetch details and stack trace for a Sentry issue"},
			{Name: "search_issues", Mode: connector.ModeRead, Description: "Search Sentry issues across an organization or project"},
			{Name: "whoami", Mode: connector.ModeRead, Description: "Verify authentication and identify the Sentry token owner"},
		},
	},
}

func builtinSetupHintFor(name string) string {
	for _, tpl := range builtinSurfaceConnectorTemplates {
		if tpl.Name == name {
			return tpl.SetupHint
		}
	}
	return ""
}

func sentryToolNeedsOrg(toolName string) bool {
	switch toolName {
	case "search_issues", "find_projects", "get_issue_details":
		return true
	default:
		return false
	}
}

func stringArg(args map[string]any, key string) string {
	if args == nil {
		return ""
	}
	v, ok := args[key]
	if !ok || v == nil {
		return ""
	}
	s, ok := v.(string)
	if !ok {
		return ""
	}
	return s
}

var sentryMarkdownSlugRe = regexp.MustCompile("(?i)(?:\\*\\*)?(?:organization\\s+)?slug(?:\\*\\*)?\\s*[:=]\\s*`?([a-zA-Z0-9][a-zA-Z0-9_-]{0,63})`?")

// extractSentryOrgSlugs extracts deduplicated Sentry organization slugs from a
// `find_organizations` MCP tool response (JSON arrays/objects inside
// structuredContent or content[].text, or markdown text lines naming `Slug:`).
func extractSentryOrgSlugs(rawResp string) []string {
	seen := map[string]bool{}
	var out []string
	add := func(s string) {
		s = strings.TrimSpace(s)
		if s == "" || seen[s] {
			return
		}
		seen[s] = true
		out = append(out, s)
	}
	var walk func(v any)
	walk = func(v any) {
		switch x := v.(type) {
		case []any:
			for _, item := range x {
				walk(item)
			}
		case map[string]any:
			if slug, ok := x["slug"].(string); ok {
				add(slug)
			}
			if slug, ok := x["organizationSlug"].(string); ok {
				add(slug)
			}
			for _, key := range []string{"structuredContent", "organizations", "items", "data", "results"} {
				if sub, ok := x[key]; ok {
					walk(sub)
				}
			}
			if content, ok := x["content"].([]any); ok {
				for _, block := range content {
					bm, ok := block.(map[string]any)
					if !ok {
						continue
					}
					if txt, ok := bm["text"].(string); ok && strings.TrimSpace(txt) != "" {
						var inner any
						if json.Unmarshal([]byte(strings.TrimSpace(txt)), &inner) == nil {
							walk(inner)
						} else {
							for _, m := range sentryMarkdownSlugRe.FindAllStringSubmatch(txt, -1) {
								if len(m) >= 2 {
									add(m[1])
								}
							}
						}
					}
				}
			}
		}
	}
	var top any
	if json.Unmarshal([]byte(strings.TrimSpace(rawResp)), &top) == nil {
		walk(top)
	}
	if len(out) == 0 {
		for _, m := range sentryMarkdownSlugRe.FindAllStringSubmatch(rawResp, -1) {
			if len(m) >= 2 {
				add(m[1])
			}
		}
	}
	return out
}

func sortedConnectorTools(cfg *connector.Config) []surfaceAppConnectorTool {
	if cfg == nil || len(cfg.Tools) == 0 {
		return []surfaceAppConnectorTool{}
	}
	names := make([]string, 0, len(cfg.Tools))
	for k := range cfg.Tools {
		names = append(names, k)
	}
	sort.Strings(names)
	out := make([]surfaceAppConnectorTool, 0, len(names))
	for _, k := range names {
		spec := cfg.Tools[k]
		out = append(out, surfaceAppConnectorTool{
			Name:        k,
			Mode:        spec.Mode,
			Description: spec.Description,
		})
	}
	return out
}

func connectorFilenameStem(filename string) string {
	stem := strings.TrimSuffix(filename, ".json")
	stem = strings.TrimSuffix(stem, ".connector")
	return strings.TrimSpace(stem)
}

func listConnectorJSONFiles(dir string) ([]string, error) {
	dir = strings.TrimSpace(dir)
	if dir == "" {
		return nil, nil
	}
	entries, err := os.ReadDir(dir)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return nil, nil
		}
		return nil, err
	}
	var names []string
	for _, ent := range entries {
		if ent.IsDir() {
			continue
		}
		name := ent.Name()
		if strings.HasPrefix(name, ".") || !strings.HasSuffix(name, ".json") || strings.HasSuffix(name, ".proposed.json") {
			continue
		}
		names = append(names, name)
	}
	sort.Strings(names)
	return names, nil
}

// handleSurfaceAppConnectors serves GET /surface/apps/connectors.json behind approvalRoute.
// It scans d.cfg.ConnectorsDir safely, reports per-connector metadata and file0600
// secret status without ever reading or returning secret contents, and includes
// known built-in templates (bigquery, sentry, browser) when not yet installed.
func (d *Daemon) handleSurfaceAppConnectors(w http.ResponseWriter, r *http.Request, _ []string) {
	setSurfaceInputHeaders(w)
	if r.URL.RawQuery != "" {
		writeApprovalRefusal(w, http.StatusBadRequest, "BadRequest", unknownSurfaceKeyMessage)
		return
	}
	if len(r.Header.Values("Authorization")) != 0 || len(r.Header.Values("Cookie")) != 0 {
		writeApprovalRefusal(w, http.StatusForbidden, "Forbidden", "connectors endpoint does not accept cookies or authorization headers")
		return
	}

	if d.connectors != nil {
		d.connectors.reloadIfChanged()
	}

	dir := strings.TrimSpace(d.cfg.ConnectorsDir)
	files, err := listConnectorJSONFiles(dir)
	if err != nil {
		d.approvalInternal(w, r, err)
		return
	}

	byName := make(map[string]surfaceAppConnectorEntry)
	for _, name := range files {
		full := filepath.Join(dir, name)
		cfg, loadErr := connector.LoadConfig(full, "")
		if loadErr != nil {
			stem := connectorFilenameStem(name)
			if stem == "" {
				stem = name
			}
			if _, exists := byName[stem]; !exists {
				byName[stem] = surfaceAppConnectorEntry{
					Name:      stem,
					Installed: true,
					Tools:     []surfaceAppConnectorTool{},
					Error:     "invalid connector config: " + sanitizeConnectorLoadError(loadErr, full),
					SetupHint: builtinSetupHintFor(stem),
				}
			}
			continue
		}
		rep, repErr := connector.EvaluateReadiness(cfg, connector.ReadinessOptions{ConnectorsDir: dir})
		if repErr != nil {
			byName[cfg.Name] = surfaceAppConnectorEntry{
				Name:            cfg.Name,
				Installed:       true,
				Ready:           false,
				ReadinessStatus: connector.ReadinessConfigError,
				Transport:       cfg.Transport,
				Tools:           sortedConnectorTools(cfg),
				Digest:          cfg.Digest,
				Error:           "readiness check error: " + sanitizeConnectorLoadError(repErr, full),
				SetupHint:       builtinSetupHintFor(cfg.Name),
			}
			continue
		}
		hint := ""
		if !rep.Ready {
			hint = builtinSetupHintFor(cfg.Name)
		}
		var allowedDomains []string
		if len(cfg.AllowedDomains) > 0 {
			allowedDomains = append([]string(nil), cfg.AllowedDomains...)
		}
		byName[cfg.Name] = surfaceAppConnectorEntry{
			Name:            cfg.Name,
			Installed:       true,
			Ready:           rep.Ready,
			ReadinessStatus: rep.Status,
			Transport:       cfg.Transport,
			Tools:           sortedConnectorTools(cfg),
			AllowedDomains:  allowedDomains,
			SecretStatus:    rep.SecretStatus,
			SecretSource:    rep.SecretSource,
			SecretSources:   rep.SecretSources,
			Issues:          rep.Issues,
			VerifiedLive:    rep.VerifiedLive,
			VerifiedAt:      rep.VerifiedAt,
			LastStatus:      rep.LastStatus,
			LastError:       rep.LastError,
			LastErrorAt:     rep.LastErrorAt,
			Digest:          cfg.Digest,
			SetupHint:       hint,
		}
	}

	for _, tpl := range builtinSurfaceConnectorTemplates {
		if _, exists := byName[tpl.Name]; exists {
			continue
		}
		toolsCopy := make([]surfaceAppConnectorTool, len(tpl.Tools))
		copy(toolsCopy, tpl.Tools)
		var domainsCopy []string
		if len(tpl.AllowedDomains) > 0 {
			domainsCopy = append([]string(nil), tpl.AllowedDomains...)
		}
		byName[tpl.Name] = surfaceAppConnectorEntry{
			Name:            tpl.Name,
			Installed:       false,
			Ready:           false,
			ReadinessStatus: connector.ReadinessNotInstalled,
			Transport:       tpl.Transport,
			Tools:           toolsCopy,
			AllowedDomains:  domainsCopy,
			SecretStatus:    tpl.SecretStatus,
			SecretSource:    "none",
			SetupHint:       tpl.SetupHint,
		}
	}

	out := make([]surfaceAppConnectorEntry, 0, len(byName))
	for _, ent := range byName {
		out = append(out, ent)
	}
	sort.Slice(out, func(i, j int) bool {
		return out[i].Name < out[j].Name
	})

	writeApprovalJSON(w, http.StatusOK, surfaceAppConnectorsResponse{
		Schema:     SurfaceAppConnectorsSchema,
		Connectors: out,
	})
}

func sanitizeConnectorLoadError(err error, fullPath string) string {
	msg := strings.TrimSpace(err.Error())
	if fullPath != "" {
		msg = strings.ReplaceAll(msg, fullPath, filepath.Base(fullPath))
	}
	if len(msg) > 240 {
		msg = msg[:240] + "…"
	}
	return msg
}

func (d *Daemon) findInstalledSurfaceConnector(name string) (string, *connector.Config, bool, error) {
	dir := strings.TrimSpace(d.cfg.ConnectorsDir)
	if dir == "" {
		return "", nil, false, nil
	}
	files, err := listConnectorJSONFiles(dir)
	if err != nil {
		return "", nil, false, err
	}
	// Check canonical filenames in the same sorted order as listConnectorJSONFiles
	// (<name>.connector.json before <name>.json) so listing, execution, and
	// allow-domain updates always target the exact same file.
	preferred := []string{name + ".connector.json", name + ".json"}
	for _, cand := range preferred {
		full := filepath.Join(dir, cand)
		if info, statErr := os.Lstat(full); statErr == nil && info.Mode().IsRegular() {
			cfg, loadErr := connector.LoadConfig(full, "")
			if loadErr != nil {
				return full, nil, true, loadErr
			}
			if cfg.Name == name {
				return full, cfg, true, nil
			}
		}
	}
	// Fallback: scan remaining *.json files for a config whose Name matches.
	for _, fn := range files {
		full := filepath.Join(dir, fn)
		cfg, loadErr := connector.LoadConfig(full, "")
		if loadErr != nil {
			continue
		}
		if cfg.Name == name {
			return full, cfg, true, nil
		}
	}
	return "", nil, false, nil
}

func (d *Daemon) loadInstalledSurfaceConnector(name string) (*connector.Config, bool, error) {
	_, cfg, found, err := d.findInstalledSurfaceConnector(name)
	return cfg, found, err
}

// handleSurfaceAppConnectorCall serves POST /surface/apps/connectors/call behind approvalRoute.
// It enforces strict Origin/Sec-Fetch-Site/JSON/no-Cookie/no-Auth checks, refuses any
// non-read tool (mode != "read") with 403 Forbidden, executes a single-call gateway
// invocation, redacts secrets, and records an immutable world/app-run/v1 audit run
// under runsRoot/<connector>/<runID>/.
func (d *Daemon) handleSurfaceAppConnectorCall(w http.ResponseWriter, r *http.Request, origins []string) {
	setSurfaceInputHeaders(w)
	if r.URL.RawQuery != "" {
		writeApprovalRefusal(w, http.StatusBadRequest, "BadRequest", unknownSurfaceKeyMessage)
		return
	}
	origin, fetch, media := r.Header.Values("Origin"), r.Header.Values("Sec-Fetch-Site"), r.Header.Values("Content-Type")
	switch {
	case len(r.Header.Values("Authorization")) != 0 || len(r.Header.Values("Cookie")) != 0:
		writeApprovalRefusal(w, http.StatusForbidden, "Forbidden", "connector call does not accept cookies or authorization headers")
		return
	case len(origin) != 1 || !allowedApprovalOrigin(r.Header.Get("Origin"), origins):
		writeApprovalRefusal(w, http.StatusForbidden, "CrossOrigin", crossOriginReason(r.Header.Get("Origin")))
		return
	case len(fetch) > 1 || !sameOriginFetch(r.Header.Get("Sec-Fetch-Site")):
		writeApprovalRefusal(w, http.StatusForbidden, "CrossOrigin", "Sec-Fetch-Site must be same-origin when sent")
		return
	}
	if len(media) != 1 {
		writeApprovalRefusal(w, http.StatusUnsupportedMediaType, "UnsupportedMediaType", "use application/json")
		return
	}
	mediaType, _, err := mime.ParseMediaType(media[0])
	if err != nil || mediaType != "application/json" {
		writeApprovalRefusal(w, http.StatusUnsupportedMediaType, "UnsupportedMediaType", "use application/json")
		return
	}
	extendSurfaceAppWriteDeadline(w)

	r.Body = http.MaxBytesReader(w, r.Body, maxSurfaceConnectorCallBytes)
	bodyBytes, err := io.ReadAll(r.Body)
	if err != nil {
		var tooLarge *http.MaxBytesError
		if errors.As(err, &tooLarge) {
			writeApprovalRefusal(w, http.StatusRequestEntityTooLarge, "TooLarge", "request body exceeds 64 KiB limit")
			return
		}
		writeApprovalRefusal(w, http.StatusBadRequest, "BadRequest", "failed to read request body")
		return
	}

	dec := json.NewDecoder(bytes.NewReader(bodyBytes))
	dec.DisallowUnknownFields()
	var req surfaceAppConnectorCallRequest
	if err := dec.Decode(&req); err != nil {
		writeApprovalRefusal(w, http.StatusBadRequest, "BadRequest", "invalid JSON request: "+err.Error())
		return
	}
	if err := dec.Decode(&struct{}{}); err != io.EOF {
		writeApprovalRefusal(w, http.StatusBadRequest, "BadRequest", "unexpected trailing JSON data")
		return
	}

	connName := strings.ToLower(strings.TrimSpace(req.Connector))
	if !appRunNameRe.MatchString(connName) {
		writeApprovalRefusal(w, http.StatusBadRequest, "BadRequest", "invalid connector name")
		return
	}
	toolName := strings.TrimSpace(req.Tool)
	if !safeConnectorToolRe.MatchString(toolName) {
		writeApprovalRefusal(w, http.StatusBadRequest, "BadRequest", "invalid tool name")
		return
	}

	if d.connectors != nil {
		d.connectors.reloadIfChanged()
	}

	cfg, found, err := d.loadInstalledSurfaceConnector(connName)
	if err != nil {
		writeApprovalRefusal(w, http.StatusBadGateway, "ConnectorConfigInvalid", sanitizeConnectorLoadError(err, ""))
		return
	}
	if !found || cfg == nil {
		writeApprovalRefusal(w, http.StatusNotFound, "NotFound", fmt.Sprintf("connector %q is not installed", connName))
		return
	}

	spec, allowlisted := cfg.Tools[toolName]
	if !allowlisted {
		writeApprovalRefusal(w, http.StatusForbidden, "Forbidden", fmt.Sprintf("tool %q is not allowlisted on connector %q", toolName, connName))
		return
	}
	if spec.Mode != connector.ModeRead {
		writeApprovalRefusal(w, http.StatusForbidden, "ReadOnlyEnforced", fmt.Sprintf("surface connector bridge only permits read-only tools (mode=%q); refused tool %q with mode=%q", connector.ModeRead, toolName, spec.Mode))
		return
	}

	readiness, repErr := connector.EvaluateReadiness(cfg, connector.ReadinessOptions{ConnectorsDir: d.cfg.ConnectorsDir})
	if repErr != nil {
		writeApprovalRefusal(w, http.StatusPreconditionFailed, "NotSetUp", fmt.Sprintf("connector %q readiness check failed: %s", connName, sanitizeConnectorLoadError(repErr, "")))
		return
	}
	if !readiness.Ready {
		writeApprovalRefusal(w, http.StatusPreconditionFailed, "NotSetUp", readiness.NotReadyError().Error())
		return
	}

	runsRoot := d.appRunsRoot()
	if runsRoot == "" {
		d.approvalInternal(w, r, errors.New("app-runs store path is not configured"))
		return
	}

	nowUnix := d.approveNow()
	runID, err := newAppRunID(nowUnix)
	if err != nil {
		d.approvalInternal(w, r, err)
		return
	}
	createdAt := time.Unix(nowUnix, 0).UTC().Format(time.RFC3339)

	// Resolve file0600 secrets in memory for defense-in-depth redaction of
	// outputs/errors. Skip upfront resolution for 1Password (`op`) secrets when
	// executing via the real Gateway (which already resolves and redacts them
	// inside the call) so interactive Touch ID only prompts once per call.
	hasOnePassword := false
	for _, spec := range cfg.Secrets {
		if spec.Provider == connector.SecretProviderOnePassword {
			hasOnePassword = true
			break
		}
	}
	var resolvedSecrets []connector.ResolvedSecret
	if !hasOnePassword || surfaceConnectorCallFn != nil {
		resolvedSecrets, _ = cfg.ResolveSecrets("")
	}
	zeroSecrets := func() {
		for i := range resolvedSecrets {
			for j := range resolvedSecrets[i].Value {
				resolvedSecrets[i].Value[j] = 0
			}
			for j := range resolvedSecrets[i].RedactExtra {
				resolvedSecrets[i].RedactExtra[j] = 0
			}
		}
	}
	defer zeroSecrets()

	timeout := surfaceConnectorCallTimeout
	if cfg.TimeoutMS > 0 {
		cfgTimeout := time.Duration(cfg.TimeoutMS) * time.Millisecond
		if cfgTimeout < timeout {
			timeout = cfgTimeout
		}
	}
	callCtx, cancel := context.WithTimeout(r.Context(), timeout)
	defer cancel()

	args := req.Args
	if args == nil {
		args = map[string]any{}
	}

	started := time.Now()
	var callRec *connector.CallRecord
	var callErr error
	if fn := surfaceConnectorCallFn; fn != nil {
		callRec, callErr = fn(callCtx, cfg, toolName, args)
	} else {
		// Session-scoped browser connectors (e.g. @playwright/mcp) inspect the
		// current page, so when the caller supplies a "url" argument for a
		// follow-up inspection tool (browser_snapshot / browser_take_screenshot /
		// browser_console_messages) and browser_navigate is allowlisted read-only,
		// run browser_navigate first on the same warm session before inspecting.
		// When browser_snapshot also requests include_screenshot=true and
		// browser_take_screenshot is allowlisted read-only, capture both snapshot
		// and screenshot on the exact same warm session and return a unified
		// MCP content payload.
		navURL := ""
		if cfg.SessionScoped && toolName != "browser_navigate" {
			if navSpec, ok := cfg.Tools["browser_navigate"]; ok && navSpec.Mode == connector.ModeRead {
				if rawURL, ok := args["url"].(string); ok && strings.TrimSpace(rawURL) != "" {
					navURL = strings.TrimSpace(rawURL)
				}
			}
		}
		wantScreenshot := false
		if cfg.SessionScoped && toolName == "browser_snapshot" {
			if rawInc, ok := args["include_screenshot"].(bool); ok && rawInc {
				if shotSpec, ok := cfg.Tools["browser_take_screenshot"]; ok && shotSpec.Mode == connector.ModeRead {
					wantScreenshot = true
				}
			}
		}
		budget := 1
		if navURL != "" {
			budget++
		}
		if wantScreenshot {
			budget++
		}
		needsSentryOrg := cfg.Name == "sentry" && sentryToolNeedsOrg(toolName) && strings.TrimSpace(stringArg(args, "organizationSlug")) == ""
		if needsSentryOrg {
			budget++
		}
		var gw *connector.Gateway
		gw, callErr = connector.NewGateway([]*connector.Config{cfg}, []connector.Grant{
			{Scope: fmt.Sprintf("connector:%s:read", cfg.Name), Budget: budget},
		})
		if callErr == nil {
			if closer, ok := any(gw).(interface{ Close() error }); ok {
				defer func() { _ = closer.Close() }()
			}
			epCtx := connector.EpisodeContext{EpisodeID: "surface-ui"}
			if navURL != "" {
				_, callErr = gw.Call(callCtx, epCtx, cfg.Name, "browser_navigate", map[string]any{"url": navURL})
			}
			callArgs := make(map[string]any, len(args))
			for k, v := range args {
				if (navURL != "" && k == "url") || (wantScreenshot && k == "include_screenshot") {
					continue
				}
				callArgs[k] = v
			}
			if callErr == nil && needsSentryOrg {
				if orgSpec, ok := cfg.Tools["find_organizations"]; ok && orgSpec.Mode == connector.ModeRead {
					orgRec, orgErr := gw.Call(callCtx, epCtx, cfg.Name, "find_organizations", map[string]any{})
					if orgErr != nil {
						callErr = fmt.Errorf("resolve Sentry organization via find_organizations: %w", orgErr)
					} else if orgRec != nil {
						slugs := extractSentryOrgSlugs(orgRec.Response)
						switch len(slugs) {
						case 1:
							callArgs["organizationSlug"] = slugs[0]
						case 0:
							callErr = errors.New("Sentry organizationSlug is required: find_organizations returned no organizations; enter an organization slug or check token org:read scope")
						default:
							callErr = fmt.Errorf("Sentry organizationSlug is required because your token can access multiple organizations (%s); enter one in Organization slug", strings.Join(slugs, ", "))
						}
					}
				} else {
					callErr = errors.New("Sentry organizationSlug is required (enter an organization slug or allowlist read-only find_organizations)")
				}
			}
			if callErr == nil {
				callRec, callErr = gw.Call(callCtx, epCtx, cfg.Name, toolName, callArgs)
			}
			if callErr == nil && wantScreenshot && callRec != nil {
				shotRec, shotErr := gw.Call(callCtx, epCtx, cfg.Name, "browser_take_screenshot", map[string]any{})
				shotResp := ""
				if shotRec != nil {
					shotResp = shotRec.Response
					callRec.DurationMS += shotRec.DurationMS
					if len(shotRec.CapturedArtifacts) > 0 {
						callRec.CapturedArtifacts = append(callRec.CapturedArtifacts, shotRec.CapturedArtifacts...)
					}
				}
				merged := mergeBrowserSnapshotAndScreenshot(navURL, callRec.Response, shotResp, shotErr)
				if merged != "" {
					callRec.Response = merged
					sum := sha256.Sum256([]byte(merged))
					callRec.ResponseSHA256 = "sha256:" + hex.EncodeToString(sum[:])
				}
			}
		}
	}
	durationMS := time.Since(started).Milliseconds()

	// Build redacted input artifact metadata.
	reqBytes, _ := json.Marshal(args)
	redactedReq := []byte(connector.Redact(string(reqBytes), resolvedSecrets))
	reqSum := sha256.Sum256(redactedReq)
	inputs := []AppRunArtifact{{
		Name:     "request.json",
		Bytes:    int64(len(redactedReq)),
		SHA256:   hex.EncodeToString(reqSum[:]),
		MimeType: detectArtifactMimeType("request.json"),
	}}

	runDir := filepath.Join(runsRoot, cfg.Name, runID)
	outputsDir := filepath.Join(runDir, "outputs")
	if err := os.MkdirAll(outputsDir, 0o700); err != nil {
		d.approvalInternal(w, r, err)
		return
	}

	rec := AppRunRecord{
		Schema:     AppRunSchema,
		ID:         runID,
		App:        cfg.Name,
		Action:     toolName,
		Status:     "ok",
		CreatedAt:  createdAt,
		DurationMS: durationMS,
		Inputs:     inputs,
		Outputs:    []AppRunArtifact{},
	}

	var redactedResp string
	var runRef string
	var a2uiCards []json.RawMessage
	var summaryMD, ailSource, ailSourceSHA string
	truth := connector.TruthClaimed

	var blockedHost string
	var allowedDomains []string
	if len(cfg.AllowedDomains) > 0 {
		allowedDomains = append([]string(nil), cfg.AllowedDomains...)
	}

	if callErr != nil {
		var dbe *connector.DomainBlockedError
		if errors.As(callErr, &dbe) {
			blockedHost = dbe.Host
			if len(dbe.AllowedDomains) > 0 {
				allowedDomains = append([]string(nil), dbe.AllowedDomains...)
			}
		}
		msg := strings.TrimSpace(connector.Redact(callErr.Error(), resolvedSecrets))
		if len(msg) > maxAppRunErrorBytes {
			msg = msg[:maxAppRunErrorBytes] + "…"
		}
		rec.Status = "error"
		rec.Error = msg
	} else {
		if callRec != nil {
			redactedResp = connector.Redact(callRec.Response, resolvedSecrets)
			if callRec.Truth != "" {
				truth = callRec.Truth
			}
			if callRec.DurationMS > 0 {
				rec.DurationMS = callRec.DurationMS
			}
		}

		env := surfaceConnectorOutputEnvelope{
			Schema:          SurfaceConnectorOutputSchema,
			Connector:       cfg.Name,
			ConnectorSHA256: cfg.Digest,
			Tool:            toolName,
			Mode:            connector.ModeRead,
			Truth:           truth,
			DurationMS:      rec.DurationMS,
		}
		if callRec != nil {
			env.RequestSHA256 = callRec.RequestSHA256
			env.ResponseSHA256 = callRec.ResponseSHA256
		}
		trimmedResp := strings.TrimSpace(redactedResp)
		if trimmedResp != "" && json.Valid([]byte(trimmedResp)) {
			env.Result = json.RawMessage(trimmedResp)
		} else {
			env.ResultText = redactedResp
		}

		if fmtResp, ok := d.formatConnectorOutputWithAIL(r.Context(), cfg.Name, toolName, env.Result, env.ResultText); ok {
			a2uiCards = fmtResp.A2UICards
			summaryMD = fmtResp.SummaryMarkdown
			ailSource = fmtResp.Source
			ailSourceSHA = fmtResp.SourceSHA256
			env.A2UICards = a2uiCards
			env.SummaryMarkdown = summaryMD
			env.AILSource = ailSource
			env.AILSourceSHA256 = ailSourceSHA
		}

		outBytes, err := json.MarshalIndent(env, "", "  ")
		if err != nil {
			d.approvalInternal(w, r, err)
			return
		}
		outBytes = append(outBytes, '\n')
		// Final defense-in-depth redaction pass on serialized JSON bytes.
		outBytes = []byte(connector.Redact(string(outBytes), resolvedSecrets))

		outPath := filepath.Join(outputsDir, "output.json")
		if err := os.WriteFile(outPath, outBytes, 0o600); err != nil {
			d.approvalInternal(w, r, err)
			return
		}
		outSum := sha256.Sum256(outBytes)
		rec.Outputs = append(rec.Outputs, AppRunArtifact{
			Name:        "output.json",
			Bytes:       int64(len(outBytes)),
			SHA256:      hex.EncodeToString(outSum[:]),
			MimeType:    detectArtifactMimeType("output.json"),
			DownloadURL: appRunBlobURL(cfg.Name, runID, "output.json", true),
		})
		previewBytes := outBytes
		if cfg.Name == "browser" || cfg.Name == "blender" {
			previewBytes = withoutMCPImageData(outBytes)
		}
		rec.PreviewJSON = boundedUTF8Preview(previewBytes, maxAppRunPreviewBytes)
		runRef = formatAppRunRef(cfg.Name, runID, "output.json")

		if cfg.Name == "blender" {
			prefName, _ := args["output_name"].(string)
			captured := connector.ExtractBlenderArtifacts(redactedResp, prefName)
			if len(captured) > 0 {
				savedOutputs, _ := persistCreativeArtifactFiles(cfg.Name, runID, outputsDir, captured, map[string]bool{"output.json": true})
				rec.Outputs = append(rec.Outputs, savedOutputs...)
			}
		} else if cfg.Name == "browser" || (callRec != nil && len(callRec.CapturedArtifacts) > 0) {
			var captured []connector.CapturedArtifact
			if callRec != nil && len(callRec.CapturedArtifacts) > 0 {
				captured = append(captured, callRec.CapturedArtifacts...)
			}
			if cfg.Name == "browser" {
				captured = append(captured, connector.ExtractAllMCPImageArtifacts(redactedResp)...)
			}
			savedOutputs, _ := persistCapturedArtifactFiles(cfg.Name, runID, outputsDir, captured, map[string]bool{"output.json": true})
			rec.Outputs = append(rec.Outputs, savedOutputs...)
		}

		// For the Gemini & Dev Docs app, also emit a structured Markdown artifact
		// formatted via apps/docs/app.ail so Document Studio receives readable
		// headings, metadata, sections, and citations instead of the raw envelope.
		if cfg.Name == "docs" {
			mdText, mdErr := d.formatDocsConnectorMarkdown(r.Context(), outBytes, toolName, args)
			mdBytes := []byte(connector.Redact(mdText, resolvedSecrets))
			if mdErr == nil {
				mdErr = os.WriteFile(filepath.Join(outputsDir, "output.md"), mdBytes, 0o600)
			}
			if mdErr != nil {
				// The lookup worked; only the readable copy is missing. Say so on the card.
				rec.PreviewMarkdown = connector.Redact(fmt.Sprintf(
					"**Could not build the readable document.** The raw response is in `output.json`.\n\n`%s`\n",
					strings.ReplaceAll(mdErr.Error(), "`", "'")), resolvedSecrets)
			} else {
				mdSum := sha256.Sum256(mdBytes)
				rec.Outputs = append(rec.Outputs, AppRunArtifact{
					Name:        "output.md",
					Bytes:       int64(len(mdBytes)),
					SHA256:      hex.EncodeToString(mdSum[:]),
					MimeType:    detectArtifactMimeType("output.md"),
					DownloadURL: appRunBlobURL(cfg.Name, runID, "output.md", true),
				})
				rec.PreviewMarkdown = boundedUTF8Preview(mdBytes, maxAppRunPreviewBytes)
			}
		}
	}

	d.appRunsMu.Lock()
	writeErr := writeAppRunRecordAtomic(runDir, rec)
	d.appRunsMu.Unlock()
	if writeErr != nil {
		d.approvalInternal(w, r, writeErr)
		return
	}

	// Persist non-secret live verification / failure status for this config digest.
	if d.cfg.ConnectorsDir != "" {
		_ = connector.RecordLiveVerification(
			d.cfg.ConnectorsDir,
			cfg.Name,
			cfg.Digest,
			rec.Status == "ok",
			rec.Status,
			rec.Error,
			"live-call",
			time.Unix(nowUnix, 0).UTC(),
		)
	}

	reply := surfaceAppConnectorCallReply{
		Schema:          SurfaceAppConnectorCallSchema,
		Connector:       cfg.Name,
		Tool:            toolName,
		Mode:            connector.ModeRead,
		Truth:           truth,
		RunRef:          runRef,
		Run:             rec,
		Response:        redactedResp,
		A2UICards:       a2uiCards,
		SummaryMarkdown: summaryMD,
		AILSource:       ailSource,
		AILSourceSHA256: ailSourceSHA,
		BlockedHost:     blockedHost,
		AllowedDomains:  allowedDomains,
		Error:           rec.Error,
	}
	writeApprovalJSON(w, http.StatusOK, reply)
}

// mergeBrowserSnapshotAndScreenshot combines the MCP results of browser_snapshot
// and browser_take_screenshot captured in one warm Playwright session into a
// single MCP-compatible JSON payload containing both image and text content blocks.
func mergeBrowserSnapshotAndScreenshot(navURL, snapResp, shotResp string, shotErr error) string {
	var snapObj any
	if trimmed := strings.TrimSpace(snapResp); trimmed != "" {
		if err := json.Unmarshal([]byte(trimmed), &snapObj); err != nil {
			snapObj = trimmed
		}
	}
	var shotObj any
	if trimmed := strings.TrimSpace(shotResp); trimmed != "" {
		if err := json.Unmarshal([]byte(trimmed), &shotObj); err != nil {
			shotObj = trimmed
		}
	}

	var content []any
	if snapMap, ok := snapObj.(map[string]any); ok {
		if blocks, ok := snapMap["content"].([]any); ok {
			content = append(content, blocks...)
		} else if trimmed := strings.TrimSpace(snapResp); trimmed != "" {
			content = append(content, map[string]any{"type": "text", "text": trimmed})
		}
	} else if trimmed := strings.TrimSpace(snapResp); trimmed != "" {
		content = append(content, map[string]any{"type": "text", "text": trimmed})
	}
	if shotMap, ok := shotObj.(map[string]any); ok {
		if blocks, ok := shotMap["content"].([]any); ok {
			for _, b := range blocks {
				if bm, ok := b.(map[string]any); ok && bm["type"] == "image" {
					content = append(content, bm)
				}
			}
		}
	}

	out := map[string]any{
		"bundle":  "snapshot_and_screenshot",
		"content": content,
	}
	if navURL != "" {
		out["url"] = navURL
	}
	if shotErr != nil {
		out["screenshot_error"] = strings.TrimSpace(shotErr.Error())
	}
	b, err := json.Marshal(out)
	if err != nil {
		return snapResp
	}
	return string(b)
}

// withoutMCPImageData drops image blocks (both top-level MCP payloads and
// envelopes wrapping an MCP payload under "result"), so a bounded preview keeps
// the page text instead of being filled by one screenshot. The image is saved
// as its own output.
func withoutMCPImageData(raw []byte) []byte {
	var doc map[string]any
	if json.Unmarshal(raw, &doc) != nil {
		return raw
	}
	target := doc
	blocks, ok := target["content"].([]any)
	if !ok {
		resMap, resOK := doc["result"].(map[string]any)
		if !resOK {
			return raw
		}
		blocks, ok = resMap["content"].([]any)
		if !ok {
			return raw
		}
		target = resMap
	}
	kept := []any{}
	for _, b := range blocks {
		if bm, ok := b.(map[string]any); ok {
			if bm["type"] == "image" {
				continue
			}
			if bm["type"] == "resource" {
				if res, ok := bm["resource"].(map[string]any); ok {
					if _, hasBlob := res["blob"]; hasBlob {
						cloned := map[string]any{}
						for k, v := range res {
							if k != "blob" {
								cloned[k] = v
							}
						}
						bmCopy := map[string]any{}
						for k, v := range bm {
							bmCopy[k] = v
						}
						bmCopy["resource"] = cloned
						kept = append(kept, bmCopy)
						continue
					}
				}
			}
		}
		kept = append(kept, b)
	}
	target["content"] = kept
	delete(target, "glb_base64")
	out, err := json.Marshal(doc)
	// Shorten the text rather than the JSON, so a long page's preview still parses.
	for err == nil && len(out) > maxAppRunPreviewBytes {
		shortened := false
		for _, b := range kept {
			if bm, ok := b.(map[string]any); ok {
				if text, ok := bm["text"].(string); ok && len(text) > 256 {
					bm["text"] = strings.ToValidUTF8(text[:len(text)*3/4], "")
					shortened = true
				}
			}
		}
		if !shortened {
			break
		}
		out, err = json.Marshal(doc)
	}
	if err != nil {
		return raw
	}
	return out
}

func extractFirstMCPImageBytes(raw string) ([]byte, string, bool) {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" || trimmed[0] != '{' {
		return nil, "", false
	}
	var parsed map[string]any
	if err := json.Unmarshal([]byte(trimmed), &parsed); err != nil {
		return nil, "", false
	}
	blocks, ok := parsed["content"].([]any)
	if !ok {
		return nil, "", false
	}
	for _, b := range blocks {
		bm, ok := b.(map[string]any)
		if !ok || bm["type"] != "image" {
			continue
		}
		mimeStr, _ := bm["mimeType"].(string)
		if mimeStr == "" {
			mimeStr, _ = bm["mime_type"].(string)
		}
		var ext string
		switch strings.ToLower(strings.TrimSpace(mimeStr)) {
		case "image/png":
			ext = ".png"
		case "image/jpeg":
			ext = ".jpg"
		case "image/webp":
			ext = ".webp"
		default:
			continue
		}
		dataStr, _ := bm["data"].(string)
		clean := strings.Map(func(r rune) rune {
			if r == ' ' || r == '\n' || r == '\r' || r == '\t' {
				return -1
			}
			return r
		}, dataStr)
		if clean == "" || len(clean) > 8*1024*1024 {
			continue
		}
		decoded, err := base64.StdEncoding.DecodeString(clean)
		if err != nil || len(decoded) == 0 {
			continue
		}
		return decoded, ext, true
	}
	return nil, "", false
}

// extractConnectorItems unwraps common MCP result shapes (content[0].text JSON,
// structuredContent, arrays, or keyed lists) into a bounded item slice for
// live AILANG `format_results` rendering.
func extractConnectorItems(raw json.RawMessage, fallbackText string) []any {
	var parsed any
	if len(raw) > 0 && json.Unmarshal(raw, &parsed) == nil {
		if m, ok := parsed.(map[string]any); ok {
			if sc, ok := m["structuredContent"]; ok && sc != nil {
				parsed = sc
			} else if content, ok := m["content"].([]any); ok && len(content) > 0 {
				var texts []string
				for _, block := range content {
					bm, ok := block.(map[string]any)
					if !ok || bm["type"] != "text" {
						continue
					}
					if t, ok := bm["text"].(string); ok && strings.TrimSpace(t) != "" {
						texts = append(texts, strings.TrimSpace(t))
					}
				}
				if len(texts) > 0 {
					var inner any
					if json.Unmarshal([]byte(texts[0]), &inner) == nil {
						parsed = inner
					} else if len(texts) > 1 {
						items := make([]any, 0, len(texts))
						for _, t := range texts {
							var one any
							if json.Unmarshal([]byte(t), &one) == nil {
								items = append(items, one)
							}
						}
						if len(items) > 0 {
							parsed = items
						}
					}
				}
			}
		}
	} else if trimmed := strings.TrimSpace(fallbackText); trimmed != "" {
		_ = json.Unmarshal([]byte(trimmed), &parsed)
	}
	switch v := parsed.(type) {
	case []any:
		if len(v) > 30 {
			return v[:30]
		}
		return v
	case map[string]any:
		for _, key := range []string{"items", "issues", "pull_requests", "results", "messages", "rows", "buckets", "objects"} {
			if arr, ok := v[key].([]any); ok && len(arr) > 0 {
				if len(arr) > 30 {
					return arr[:30]
				}
				return arr
			}
		}
		return []any{v}
	}
	return nil
}

// extractConnectorText unwraps MCP content[0].text (including JSON-quoted string
// payloads such as eparse's "\"Top 5...\\n...\"") into clean UTF-8 text.
func extractConnectorText(raw json.RawMessage, fallbackText string) string {
	var parsed any
	if len(raw) > 0 && json.Unmarshal(raw, &parsed) == nil {
		if m, ok := parsed.(map[string]any); ok {
			if content, ok := m["content"].([]any); ok && len(content) > 0 {
				var parts []string
				for _, block := range content {
					bm, ok := block.(map[string]any)
					if !ok || bm["type"] != "text" {
						continue
					}
					t, ok := bm["text"].(string)
					if !ok {
						continue
					}
					trimmed := strings.TrimSpace(t)
					if len(trimmed) >= 2 && trimmed[0] == '"' && trimmed[len(trimmed)-1] == '"' {
						var unquoted string
						if json.Unmarshal([]byte(trimmed), &unquoted) == nil {
							trimmed = strings.TrimSpace(unquoted)
						}
					}
					if trimmed != "" {
						parts = append(parts, trimmed)
					}
				}
				if len(parts) > 0 {
					return strings.Join(parts, "\n\n")
				}
			}
		}
	}
	trimmed := strings.TrimSpace(fallbackText)
	if len(trimmed) >= 2 && trimmed[0] == '"' && trimmed[len(trimmed)-1] == '"' {
		var unquoted string
		if json.Unmarshal([]byte(trimmed), &unquoted) == nil {
			return strings.TrimSpace(unquoted)
		}
	}
	return trimmed
}

// formatConnectorOutputWithAIL runs the app's live AILANG `format_results`
// entrypoint (resolved from disk first for zero-restart hot-reload) to turn
// raw MCP connector payloads into A2UI cards and summary markdown.
func (d *Daemon) formatConnectorOutputWithAIL(ctx context.Context, appSlug, toolName string, raw json.RawMessage, fallbackText string) (worldappail.Response, bool) {
	bin := d.resolveAssistantAilangBin()
	if bin == "" {
		return worldappail.Response{}, false
	}
	items := extractConnectorItems(raw, fallbackText)
	rawText := ""
	if len(items) == 0 {
		rawText = extractConnectorText(raw, fallbackText)
		if rawText == "" {
			return worldappail.Response{}, false
		}
		if len(rawText) > 24*1024 {
			rawText = rawText[:24*1024]
		}
	}
	params := map[string]any{
		"title": appSlug + " · " + toolName,
		"tool":  toolName,
	}
	if len(items) > 0 {
		params["items"] = items
	}
	if rawText != "" {
		params["raw_text"] = rawText
	}
	fmtCtx, cancel := context.WithTimeout(ctx, 4*time.Second)
	defer cancel()
	resp, err := worldappail.RunInDirs(fmtCtx, bin, d.appAILSearchDirs(), worldappail.Request{
		App:    appSlug,
		Action: "format_results",
		Params: params,
	})
	if err != nil || !resp.OK || len(resp.A2UICards) == 0 {
		return worldappail.Response{}, false
	}
	if n, ok := resp.Plan["items_shown"].(float64); ok && n == 0 && len(items) == 0 {
		return worldappail.Response{}, false
	}
	return resp, true
}
