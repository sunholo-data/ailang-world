package projection

import (
	"context"
	"encoding/json"
	"errors"
	"strings"

	"github.com/sunholo-data/ailang/serveapi/protocol"

	"github.com/sunholo-data/ailang-world/host/authority"
)

const (
	workspaceCheckpointTool     = "workspace-checkpoint"
	workspaceRestoreTool        = "workspace-restore"
	workspaceCheckpointDiffTool = "workspace-checkpoint-diff"
	episodeSummaryTool          = "episode-summary"
)

// WorkspaceCheckpointProvider exposes the native MCP worktree checkpoint,
// restore, diff, and compact episode-summary tools for sessions holding live
// Workspace.Write / Workspace.Read (worktree) grants.
type WorkspaceCheckpointProvider interface {
	CanWriteCheckpoints(binding *authority.SessionBinding) bool
	CanReadCheckpoints(binding *authority.SessionBinding) bool
	CreateCheckpoint(ctx context.Context, binding *authority.SessionBinding, args map[string]any) (payload []byte, budgetRemaining map[string]int64, err error)
	RestoreCheckpoint(ctx context.Context, binding *authority.SessionBinding, args map[string]any) (payload []byte, budgetRemaining map[string]int64, err error)
	DiffCheckpoint(ctx context.Context, binding *authority.SessionBinding, args map[string]any) (payload []byte, budgetRemaining map[string]int64, err error)
	EpisodeSummary(ctx context.Context, binding *authority.SessionBinding, args map[string]any) (payload []byte, budgetRemaining map[string]int64, err error)
}

var workspaceCheckpointInputSchema = json.RawMessage(`{
	"type": "object",
	"properties": {
		"label": {
			"type": "string",
			"description": "Optional short label for this checkpoint (max 80 chars)."
		}
	},
	"additionalProperties": false
}`)

var workspaceRestoreInputSchema = json.RawMessage(`{
	"type": "object",
	"properties": {
		"checkpoint_id": {
			"type": "string",
			"description": "Checkpoint ID returned by workspace-checkpoint (format: cp-001-<hex>)."
		}
	},
	"required": ["checkpoint_id"],
	"additionalProperties": false
}`)

var workspaceCheckpointDiffInputSchema = json.RawMessage(`{
	"type": "object",
	"properties": {
		"since_checkpoint_id": {
			"type": "string",
			"description": "Optional checkpoint ID to diff from; defaults to episode HEAD if omitted."
		},
		"path": {
			"type": "string",
			"description": "Optional relative path filter within the episode worktree."
		},
		"max_chars": {
			"type": "integer",
			"description": "Optional max diff characters to return (default 8000, max 16000)."
		}
	},
	"additionalProperties": false
}`)

var episodeSummaryInputSchema = json.RawMessage(`{
	"type": "object",
	"properties": {
		"since_checkpoint_id": {
			"type": "string",
			"description": "Optional checkpoint ID for modified_files baseline; defaults to episode HEAD."
		},
		"recent_failures_limit": {
			"type": "integer",
			"description": "Optional max recent refused/failed tool calls to include (default 5, max 10)."
		}
	},
	"additionalProperties": false
}`)

func workspaceCheckpointDescriptor() protocol.ToolDescriptor {
	return protocol.ToolDescriptor{
		Name:        workspaceCheckpointTool,
		Description: "Snapshot the episode worktree (tracked and untracked non-ignored files) into an episode-local checkpoint ref without disturbing git index or host branches.",
		InputSchema: workspaceCheckpointInputSchema,
	}
}

func workspaceRestoreDescriptor() protocol.ToolDescriptor {
	return protocol.ToolDescriptor{
		Name:        workspaceRestoreTool,
		Description: "Restore the episode worktree to a previously created episode-local checkpoint, removing post-checkpoint untracked files while preserving ignored and protected paths.",
		InputSchema: workspaceRestoreInputSchema,
	}
}

func workspaceCheckpointDiffDescriptor() protocol.ToolDescriptor {
	return protocol.ToolDescriptor{
		Name:        workspaceCheckpointDiffTool,
		Description: "Show compact --stat and bounded diff between a checkpoint (or episode HEAD) and the current episode worktree, including untracked non-ignored files.",
		InputSchema: workspaceCheckpointDiffInputSchema,
	}
}

func episodeSummaryDescriptor() protocol.ToolDescriptor {
	return protocol.ToolDescriptor{
		Name:        episodeSummaryTool,
		Description: "Return a compact self-observability summary of remaining grant budgets, episode checkpoints, modified files, and recent refused/failed tool calls.",
		InputSchema: episodeSummaryInputSchema,
	}
}

func isWorkspaceCheckpointTool(name string) bool {
	switch name {
	case workspaceCheckpointTool, workspaceRestoreTool, workspaceCheckpointDiffTool, episodeSummaryTool:
		return true
	default:
		return false
	}
}

func (a mcpAdapter) invokeWorkspaceCheckpointTool(ctx context.Context, binding *authority.SessionBinding, name string, rawArgs json.RawMessage) (protocol.InvocationResult, error) {
	if a.h.workspaceCheckpoints == nil {
		return protocol.InvocationResult{}, errors.New("projection: transition is not authorized")
	}
	var allowed bool
	switch name {
	case workspaceCheckpointTool, workspaceRestoreTool:
		allowed = a.h.workspaceCheckpoints.CanWriteCheckpoints(binding)
	case workspaceCheckpointDiffTool, episodeSummaryTool:
		allowed = a.h.workspaceCheckpoints.CanReadCheckpoints(binding)
	}
	if !allowed {
		return protocol.InvocationResult{}, errors.New("projection: transition is not authorized")
	}

	var input map[string]any
	trimmed := strings.TrimSpace(string(rawArgs))
	if trimmed == "" || trimmed == "null" {
		input = map[string]any{}
	} else if err := json.Unmarshal(rawArgs, &input); err != nil || input == nil {
		return protocol.InvocationResult{}, errors.New("projection: arguments must be a JSON object")
	}

	var (
		payload   []byte
		remaining map[string]int64
		err       error
	)
	switch name {
	case workspaceCheckpointTool:
		payload, remaining, err = a.h.workspaceCheckpoints.CreateCheckpoint(ctx, binding, input)
	case workspaceRestoreTool:
		payload, remaining, err = a.h.workspaceCheckpoints.RestoreCheckpoint(ctx, binding, input)
	case workspaceCheckpointDiffTool:
		payload, remaining, err = a.h.workspaceCheckpoints.DiffCheckpoint(ctx, binding, input)
	case episodeSummaryTool:
		payload, remaining, err = a.h.workspaceCheckpoints.EpisodeSummary(ctx, binding, input)
	}
	if err != nil {
		a.h.logRefusal("mcp", "tools/call", name, err)
		return protocol.InvocationResult{}, err
	}
	if len(remaining) > 0 {
		recordMCPBudget(ctx, remaining)
	}
	return protocol.InvocationResult{Value: payload}, nil
}
