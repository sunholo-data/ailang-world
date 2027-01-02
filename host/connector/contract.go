package connector

import (
	"context"
	_ "embed"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"

	"github.com/sunholo-data/ailang-world/host/ailworker"
)

//go:embed contract.ail
var contractAILSource []byte

var (
	contractWorkerOnce sync.Once
	contractWorker     *ailworker.Worker
)

func getContractWorker() *ailworker.Worker {
	contractWorkerOnce.Do(func() {
		contractWorker = ailworker.New("connector/contract.ail", contractAILSource)
	})
	return contractWorker
}

// SentToolCall describes one tool invocation and the exact argument keys World
// sends for that tool.
type SentToolCall struct {
	Tool string   `json:"tool"`
	Args []string `json:"args"`
}

// ToolArgIssue records one unknown or missing-required argument on a tool.
type ToolArgIssue struct {
	Tool string `json:"tool"`
	Arg  string `json:"arg"`
}

// ToolContractReport is the pure AILANG comparison verdict between World's
// declared tools / sent argument keys and an upstream MCP server's `tools/list`.
type ToolContractReport struct {
	Connector           string         `json:"connector"`
	OK                  bool           `json:"ok"`
	Status              string         `json:"status"` // ok | mismatch | unreachable | unauthenticated | not_recorded
	MissingTools        []string       `json:"missing_tools"`
	UnknownArgs         []ToolArgIssue `json:"unknown_args"`
	MissingRequiredArgs []ToolArgIssue `json:"missing_required_args"`
	MismatchCount       int            `json:"mismatch_count,omitempty"`
	Error               string         `json:"error,omitempty"`
	FixtureSource       string         `json:"fixture_source,omitempty"`
	RecordedAt          string         `json:"recorded_at,omitempty"`
}

// Summary formats a concise human-readable description of contract mismatches
// or probe failures.
func (r ToolContractReport) Summary() string {
	switch r.Status {
	case ContractStatusOK:
		return "all declared tools and sent argument names match upstream tools/list"
	case ContractStatusNotRecorded:
		if r.Error != "" {
			return "tool-list fixture not yet recorded (" + r.Error + ")"
		}
		return "tool-list fixture not yet recorded"
	case ContractStatusUnreachable:
		return "server unreachable: " + r.Error
	case ContractStatusUnauthenticated:
		return "not authenticated: " + r.Error
	default:
		var parts []string
		if len(r.MissingTools) > 0 {
			parts = append(parts, "missing tools: "+strings.Join(r.MissingTools, ", "))
		}
		if len(r.UnknownArgs) > 0 {
			u := make([]string, 0, len(r.UnknownArgs))
			for _, x := range r.UnknownArgs {
				u = append(u, x.Tool+"."+x.Arg)
			}
			parts = append(parts, "unknown args: "+strings.Join(u, ", "))
		}
		if len(r.MissingRequiredArgs) > 0 {
			m := make([]string, 0, len(r.MissingRequiredArgs))
			for _, x := range r.MissingRequiredArgs {
				m = append(m, x.Tool+"."+x.Arg)
			}
			parts = append(parts, "missing required args: "+strings.Join(m, ", "))
		}
		if len(parts) == 0 && r.Error != "" {
			return r.Error
		}
		return "contract mismatch: " + strings.Join(parts, "; ")
	}
}

// ToolListFixture is a committed recorded `tools/list` snapshot for offline CI
// verification. Unrecorded connectors MUST set Recorded: false and never invent
// tool schemas.
type ToolListFixture struct {
	Schema     string         `json:"schema"`
	Connector  string         `json:"connector"`
	Recorded   bool           `json:"recorded"`
	Source     string         `json:"source,omitempty"`
	RecordedAt string         `json:"recorded_at,omitempty"`
	Notes      string         `json:"notes,omitempty"`
	Tools      []UpstreamTool `json:"tools"`
}

// WorldSentToolCalls returns the canonical tool names and argument keys World's
// workbench request builder and AILANG apps send for each supported connector.
func WorldSentToolCalls(connectorName string) []SentToolCall {
	switch strings.ToLower(strings.TrimSpace(connectorName)) {
	case "analytics":
		return []SentToolCall{
			{Tool: "get_account_summaries", Args: []string{}},
			{Tool: "get_property_details", Args: []string{"property_id"}},
			{Tool: "get_custom_dimensions_and_metrics", Args: []string{"property_id"}},
			{Tool: "run_report", Args: []string{"property_id", "date_ranges", "dimensions", "metrics", "limit"}},
			{Tool: "run_realtime_report", Args: []string{"property_id", "dimensions", "metrics", "limit"}},
		}
	case "bigquery":
		return []SentToolCall{
			{Tool: "execute_sql", Args: []string{"sql"}},
		}
	case "blender":
		return []SentToolCall{
			{Tool: "get_scene_info", Args: []string{}},
			{Tool: "get_object_info", Args: []string{"object_name"}},
			{Tool: "get_viewport_screenshot", Args: []string{"max_size"}},
			{Tool: "render_scene", Args: []string{"engine", "width", "height", "samples", "output_name"}},
			{Tool: "export_glb", Args: []string{"object_name", "output_name"}},
		}
	case "sentry":
		return []SentToolCall{
			{Tool: "whoami", Args: []string{}},
			{Tool: "find_organizations", Args: []string{}},
			{Tool: "find_projects", Args: []string{"organizationSlug"}},
			{Tool: "search_issues", Args: []string{"organizationSlug", "projectSlugOrId", "query", "limit"}},
			{Tool: "get_issue_details", Args: []string{"organizationSlug", "issueId"}},
		}
	case "browser":
		return []SentToolCall{
			{Tool: "browser_navigate", Args: []string{"url"}},
			{Tool: "browser_snapshot", Args: []string{}},
			{Tool: "browser_take_screenshot", Args: []string{}},
			{Tool: "browser_console_messages", Args: []string{}},
		}
	case "email":
		return []SentToolCall{
			{Tool: "email_search", Args: []string{"query", "top"}},
			{Tool: "email_query", Args: []string{"expr"}},
			{Tool: "email_search_attachments", Args: []string{"query", "top"}},
			{Tool: "email_new", Args: []string{"since", "filter", "limit"}},
			{Tool: "email_github", Args: []string{"since"}},
			{Tool: "email_show", Args: []string{"term", "full"}},
			{Tool: "email_stats", Args: []string{}},
			{Tool: "email_triage_summary", Args: []string{}},
		}
	case "gcs":
		return []SentToolCall{
			{Tool: "list_buckets", Args: []string{"projectId", "pageSize"}},
			{Tool: "list_objects", Args: []string{"bucketName", "pageSize", "prefix"}},
			{Tool: "read_object", Args: []string{"bucketName", "objectName"}},
			{Tool: "get_object_metadata", Args: []string{"bucketName", "objectName"}},
		}
	case "docs":
		return []SentToolCall{
			{Tool: "gemini_search_docs", Args: []string{"query", "limit", "language"}},
			{Tool: "gemini_get_doc", Args: []string{"chunk_id"}},
		}
	case "github":
		return []SentToolCall{
			{Tool: "list_issues", Args: []string{"owner", "repo", "state", "perPage"}},
			{Tool: "list_pull_requests", Args: []string{"owner", "repo", "state", "perPage"}},
			{Tool: "search_issues", Args: []string{"q", "perPage"}},
			{Tool: "search_code", Args: []string{"q", "perPage"}},
		}
	default:
		return nil
	}
}

// CompareToolContract evaluates tool and argument contract compatibility live
// through the Z3-verified AILANG module `host/connector/contract.ail`.
func CompareToolContract(
	connectorName string,
	declaredTools []string,
	sentCalls []SentToolCall,
	upstream []UpstreamTool,
	recorded, reachable, authenticated bool,
) (ToolContractReport, error) {
	if declaredTools == nil {
		declaredTools = []string{}
	}
	if sentCalls == nil {
		sentCalls = []SentToolCall{}
	}
	if upstream == nil {
		upstream = []UpstreamTool{}
	}
	payload, err := json.Marshal(map[string]any{
		"connector":      connectorName,
		"recorded":       recorded,
		"reachable":      reachable,
		"authenticated":  authenticated,
		"declared_tools": declaredTools,
		"sent_calls":     sentCalls,
		"upstream_tools": upstream,
	})
	if err != nil {
		return ToolContractReport{}, err
	}
	var rep ToolContractReport
	if err := callPolicyJSON(getContractWorker(), "compareToolContract", map[string]any{"raw": string(payload)}, &rep); err != nil {
		return ToolContractReport{}, err
	}
	if rep.MissingTools == nil {
		rep.MissingTools = []string{}
	}
	if rep.UnknownArgs == nil {
		rep.UnknownArgs = []ToolArgIssue{}
	}
	if rep.MissingRequiredArgs == nil {
		rep.MissingRequiredArgs = []ToolArgIssue{}
	}
	return rep, nil
}

// LoadToolListFixture reads a committed recorded tool-list fixture from dir.
func LoadToolListFixture(dir, connectorName string) (ToolListFixture, error) {
	raw, err := os.ReadFile(filepath.Join(dir, connectorName+".json"))
	if err != nil {
		return ToolListFixture{}, err
	}
	var fx ToolListFixture
	if err := json.Unmarshal(raw, &fx); err != nil {
		return ToolListFixture{}, fmt.Errorf("parse fixture %s.json: %w", connectorName, err)
	}
	return fx, nil
}

// CheckFixtureToolContract compares a connector Config and World's sent tool
// calls against a committed ToolListFixture. When fx.Recorded is false, it
// reports Status == ContractStatusNotRecorded (never inventing a schema).
func CheckFixtureToolContract(cfg *Config, fx ToolListFixture) (ToolContractReport, error) {
	declared := sortedToolNames(cfg)
	sent := WorldSentToolCalls(cfg.Name)
	rep, err := CompareToolContract(cfg.Name, declared, sent, fx.Tools, fx.Recorded, true, true)
	if err != nil {
		return ToolContractReport{}, err
	}
	rep.FixtureSource = fx.Source
	rep.RecordedAt = fx.RecordedAt
	if !fx.Recorded {
		rep.Error = fx.Notes
	}
	return rep, nil
}

// CheckLiveToolContract runs a read-only live `tools/list` probe against cfg
// and compares the upstream schema with cfg.Tools and WorldSentToolCalls(cfg.Name).
// Distinguishes unreachable, unauthenticated, and mismatch cleanly.
func CheckLiveToolContract(ctx context.Context, cfg *Config, opts ReadinessOptions, rt http.RoundTripper) (ToolContractReport, error) {
	if cfg == nil {
		return ToolContractReport{}, errors.New("nil connector config")
	}
	declared := sortedToolNames(cfg)
	sent := WorldSentToolCalls(cfg.Name)

	secrets, err := cfg.ResolveSecrets(opts.RepoRoot)
	if err != nil {
		var opErr *OnePasswordError
		if errors.As(err, &opErr) {
			rep, cerr := CompareToolContract(cfg.Name, declared, sent, nil, true, true, false)
			if cerr != nil {
				return ToolContractReport{}, cerr
			}
			rep.Error = opErr.Error()
			return rep, nil
		}
		rep, cerr := CompareToolContract(cfg.Name, declared, sent, nil, true, true, false)
		if cerr != nil {
			return ToolContractReport{}, cerr
		}
		rep.Error = err.Error()
		return rep, nil
	}
	defer func() {
		for i := range secrets {
			for j := range secrets[i].Value {
				secrets[i].Value[j] = 0
			}
			for j := range secrets[i].RedactExtra {
				secrets[i].RedactExtra[j] = 0
			}
		}
	}()

	upstream, err := ListTools(ctx, cfg, secrets, rt)
	if err != nil {
		var lerr *ListToolsError
		if errors.As(err, &lerr) {
			reachable := lerr.Kind != ContractStatusUnreachable
			authenticated := lerr.Kind != ContractStatusUnauthenticated
			rep, cerr := CompareToolContract(cfg.Name, declared, sent, nil, true, reachable, authenticated)
			if cerr != nil {
				return ToolContractReport{}, cerr
			}
			rep.Error = lerr.Detail
			return rep, nil
		}
		rep, cerr := CompareToolContract(cfg.Name, declared, sent, nil, true, false, true)
		if cerr != nil {
			return ToolContractReport{}, cerr
		}
		rep.Error = Redact(err.Error(), secrets)
		return rep, nil
	}

	return CompareToolContract(cfg.Name, declared, sent, upstream, true, true, true)
}

func sortedToolNames(cfg *Config) []string {
	if cfg == nil || len(cfg.Tools) == 0 {
		return []string{}
	}
	out := make([]string, 0, len(cfg.Tools))
	for name := range cfg.Tools {
		out = append(out, name)
	}
	sort.Strings(out)
	return out
}
