package projection

import (
	"bytes"
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"github.com/sunholo-data/ailang-world/host/authority"
	"github.com/sunholo-data/ailang-world/host/coordinator"
	"github.com/sunholo-data/ailang/serveapi/protocol"
	"github.com/sunholo-data/ailang/serveapi/protocol/hostcall"
	"github.com/sunholo-data/ailang/serveapi/protocol/mcphttp"
	"net/http"
	"strings"
	"time"
	"unicode/utf8"
)

func newMCPHandler(h *Handler, cfg Config) (http.Handler, error) {
	runner, err := hostcall.New(cfg.CallbackTimeout, cfg.MaxCallbacks)
	if err != nil {
		return nil, err
	}
	adapter := mcpAdapter{h}
	inner, err := mcphttp.NewHandler(mcphttp.Config{Agent: cfg.Agent, Resolver: adapter, Tools: adapter, Invoker: adapter, Runner: runner})
	if err != nil {
		return nil, err
	}
	return wrapMCPIsError(inner), nil
}

// MCP supplies the single aggregate request deadline; the released handler owns
// request parsing, batch iteration, all wire bytes and the response envelope.
func (h *Handler) MCP(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), h.invokeWait)
	defer cancel()
	h.mcp.ServeHTTP(w, r.WithContext(ctx))
}

type mcpAdapter struct{ h *Handler }

func (a mcpAdapter) ResolveSession(ctx context.Context, r *http.Request) (protocol.Session, error) {
	ctx, cancel := context.WithTimeout(ctx, a.h.credentialWait)
	defer cancel()
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	out, err := a.h.resolver.ResolveContext(ctx, r.Header.Get("Authorization"), time.Now().Unix())
	if err != nil {
		return nil, err
	}
	if out.Denied != nil {
		message := msgUnknown
		switch *out.Denied {
		case authority.DenialAbsent:
			message = msgAbsent
		case authority.DenialMalformed:
			message = msgMalformed
		case authority.DenialExpired:
			message = msgExpired
		}
		return nil, &protocol.AuthorizationError{Status: http.StatusUnauthorized, Err: errors.New(message)}
	}
	if out.Success == nil {
		return nil, errors.New("projection: missing session binding")
	}
	return out.Success, nil
}
func (a mcpAdapter) Tools(ctx context.Context, session protocol.Session) ([]protocol.ToolDescriptor, error) {
	binding, ok := session.(*authority.SessionBinding)
	if !ok || binding == nil {
		return nil, errors.New("projection: invalid session binding")
	}
	ctx, cancel := context.WithTimeout(ctx, a.h.maxWait)
	defer cancel()
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	_, ds, err := a.h.allowedDescriptors(ctx, binding)
	if err != nil {
		a.h.logRefusal("mcp", "tools/list", "-", err)
		return nil, err
	}
	tools, err := mcpDescriptors(ds)
	if err != nil {
		a.h.logRefusal("mcp", "tools/list", "-", err)
		return nil, err
	}
	if a.h.workspaceImages != nil && a.h.workspaceImages.CanReadImage(binding) {
		tools = append(tools, workspaceReadImageDescriptor())
	}
	if a.h.workspaceCheckpoints != nil {
		if a.h.workspaceCheckpoints.CanWriteCheckpoints(binding) {
			tools = append(tools, workspaceCheckpointDescriptor(), workspaceRestoreDescriptor())
		}
		if a.h.workspaceCheckpoints.CanReadCheckpoints(binding) {
			tools = append(tools, workspaceCheckpointDiffDescriptor(), episodeSummaryDescriptor())
		}
	}
	if a.h.workspaceGit != nil && a.h.workspaceGit.CanReadGit(binding) {
		tools = append(tools, workspaceGitDescriptor())
	}
	if a.h.appRuns != nil && a.h.appRuns.CanReadAppRuns(binding) {
		tools = append(tools, appRunListDescriptor(), appRunReadDescriptor())
	}
	if a.h.connectors != nil {
		ctools, cerr := connectorToolDescriptors(a.h.connectors.Tools(ctx, binding))
		if cerr != nil {
			a.h.logRefusal("mcp", "tools/list", "-", cerr)
			return nil, cerr
		}
		tools = append(tools, ctools...)
	}
	return tools, nil
}
func (a mcpAdapter) Invoke(ctx context.Context, session protocol.Session, inv protocol.Invocation) (protocol.InvocationResult, error) {
	binding, ok := session.(*authority.SessionBinding)
	if !ok || binding == nil {
		return protocol.InvocationResult{}, errors.New("projection: invalid session binding")
	}
	ctx, cancel := context.WithTimeout(ctx, a.h.invokeWait)
	defer cancel()
	if err := ctx.Err(); err != nil {
		return protocol.InvocationResult{}, err
	}
	if inv.Name == workspaceReadImageTool {
		return a.invokeWorkspaceReadImage(ctx, binding, inv.Arguments)
	}
	if isWorkspaceCheckpointTool(inv.Name) {
		return a.invokeWorkspaceCheckpointTool(ctx, binding, inv.Name, inv.Arguments)
	}
	if inv.Name == workspaceGitTool {
		return a.invokeWorkspaceGitTool(ctx, binding, inv.Arguments)
	}
	if isAppRunTool(inv.Name) {
		return a.invokeAppRunTool(ctx, binding, inv.Name, inv.Arguments)
	}
	if a.h.connectors != nil {
		if connName, toolName, ok := parseConnectorMCPName(inv.Name); ok {
			return a.invokeConnector(ctx, binding, connName, toolName, inv.Arguments)
		}
	}
	id, err := decodeMCPName(inv.Name)
	if err != nil {
		return protocol.InvocationResult{}, err
	}
	var input map[string]any
	var wireInput json.RawMessage
	if id == worldHistoryTool {
		wireInput = historyWireInput(inv.Arguments)
		if wireInput == nil {
			return protocol.InvocationResult{}, errors.New("HistoryArgumentsRefusal")
		}
	} else if err := json.Unmarshal(inv.Arguments, &input); err != nil || input == nil {
		return protocol.InvocationResult{}, errors.New("projection: arguments must be a JSON object")
	}
	admissionCtx, stop := context.WithTimeout(ctx, a.h.maxWait)
	request, ds, err := a.h.allowedDescriptors(admissionCtx, binding)
	stop()
	if err != nil {
		a.h.logRefusal("mcp", "tools/call", "-", err)
		return protocol.InvocationResult{}, err
	}
	allowed := false
	for _, d := range ds {
		if d.ID == id {
			allowed = true
			break
		}
	}
	if !allowed {
		return protocol.InvocationResult{}, errors.New("projection: transition is not authorized")
	}
	if err := ctx.Err(); err != nil {
		return protocol.InvocationResult{}, err
	}
	if a.h.coord == nil {
		return protocol.InvocationResult{}, errors.New("projection: invocation coordinator is unavailable")
	}
	task, err := a.h.mintTask()
	if err != nil {
		return protocol.InvocationResult{}, err
	}
	result, err := a.h.coord.Dispatch(ctx, coordinator.Call{Surface: coordinator.SurfaceMCP, Request: request, EpisodeID: binding.EpisodeID, Grants: binding.Caps, SkillID: id, TaskID: task, Input: input, WireInput: wireInput})
	if err != nil {
		a.h.logRefusal("mcp", "tools/call", coordinator.InvocationID(coordinator.SurfaceMCP, binding.EpisodeID, task), err)
		return protocol.InvocationResult{}, err
	}
	a.h.logEffectFailures("mcp", result)
	recordMCPBudget(ctx, result.BudgetRemaining)
	return protocol.InvocationResult{Value: result.OutputBytes}, nil
}

const worldHistoryTool = "world-history"

// The capsule distinguishes integer tokens from floats and duplicate members
// from one selector. Keep the original argument bytes through dispatch.
func historyWireInput(raw json.RawMessage) json.RawMessage {
	wire := bytes.TrimSpace(raw)
	if len(wire) == 0 || wire[0] != '{' || !utf8.Valid(wire) || !json.Valid(wire) {
		return nil
	}
	return wire
}

func mintMCPTask() (string, error) {
	var bytes [32]byte
	if _, err := rand.Read(bytes[:]); err != nil {
		return "", err
	}
	return hex.EncodeToString(bytes[:]), nil
}

const workspaceGitTool = "workspace-git"

// WorkspaceGitProvider exposes the native MCP read-only `workspace-git` tool
// (`status`, `diff`, `log`) for sessions holding a live Workspace.Read
// (worktree) grant (Row 317).
type WorkspaceGitProvider interface {
	CanReadGit(binding *authority.SessionBinding) bool
	RunWorkspaceGit(ctx context.Context, binding *authority.SessionBinding, args map[string]any) (payload []byte, budgetRemaining map[string]int64, err error)
}

var workspaceGitInputSchema = json.RawMessage(`{
	"type": "object",
	"properties": {
		"op": {
			"type": "string",
			"enum": ["status", "diff", "log"],
			"description": "Read-only git operation: 'status' (branch, HEAD, staged/unstaged/untracked files), 'diff' (--stat and bounded unified patch), or 'log' (recent commits)."
		},
		"path": {
			"type": "string",
			"description": "Optional worktree-relative literal path filter (no '..', leading '/', '-', or ':')."
		},
		"base": {
			"type": "string",
			"description": "For op='diff': optional revision or range to diff against (default 'HEAD')."
		},
		"stat_only": {
			"type": "boolean",
			"description": "For op='diff': if true, return only the --stat summary without full hunks."
		},
		"rev": {
			"type": "string",
			"description": "For op='log': optional revision or commit range (e.g. 'HEAD', 'HEAD~5..HEAD', default 'HEAD')."
		},
		"limit": {
			"type": "integer",
			"description": "For op='log': maximum number of commits to return (1..100, default 20)."
		},
		"stat": {
			"type": "boolean",
			"description": "For op='log': if true, include per-commit --stat summaries."
		},
		"max_chars": {
			"type": "integer",
			"description": "For op='diff' or 'log': maximum output characters (256..200000, default 32768)."
		}
	},
	"required": ["op"],
	"additionalProperties": false
}`)

func workspaceGitDescriptor() protocol.ToolDescriptor {
	return protocol.ToolDescriptor{
		Name:        workspaceGitTool,
		Description: "Run strictly read-only git inspection ('status', 'diff', or 'log') on the episode worktree through the World broker without weakening sandbox isolation.",
		InputSchema: workspaceGitInputSchema,
	}
}

func (a mcpAdapter) invokeWorkspaceGitTool(ctx context.Context, binding *authority.SessionBinding, rawArgs json.RawMessage) (protocol.InvocationResult, error) {
	if a.h.workspaceGit == nil || !a.h.workspaceGit.CanReadGit(binding) {
		return protocol.InvocationResult{}, errors.New("projection: transition is not authorized")
	}
	var input map[string]any
	trimmed := strings.TrimSpace(string(rawArgs))
	if trimmed == "" || trimmed == "null" {
		input = map[string]any{}
	} else if err := json.Unmarshal(rawArgs, &input); err != nil || input == nil {
		return protocol.InvocationResult{}, errors.New("projection: arguments must be a JSON object")
	}
	payload, remaining, err := a.h.workspaceGit.RunWorkspaceGit(ctx, binding, input)
	if err != nil {
		a.h.logRefusal("mcp", "tools/call", workspaceGitTool, err)
		return protocol.InvocationResult{}, err
	}
	if len(remaining) > 0 {
		recordMCPBudget(ctx, remaining)
	}
	return protocol.InvocationResult{Value: payload}, nil
}
