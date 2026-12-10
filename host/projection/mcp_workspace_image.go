package projection

import (
	"context"
	"encoding/json"
	"errors"
	"strings"

	"github.com/sunholo-data/ailang/serveapi/protocol"

	"github.com/sunholo-data/ailang-world/host/authority"
)

const workspaceReadImageTool = "workspace-read-image"

// WorkspaceImageProvider exposes the native MCP `workspace-read-image` tool
// for sessions holding a live Workspace.Read (worktree) grant.
type WorkspaceImageProvider interface {
	CanReadImage(binding *authority.SessionBinding) bool
	ReadImage(ctx context.Context, binding *authority.SessionBinding, args map[string]any) (payload []byte, budgetRemaining map[string]int64, err error)
}

var workspaceReadImageInputSchema = json.RawMessage(`{
	"type": "object",
	"properties": {
		"path": {
			"type": "string",
			"description": "Relative path to an image file in the episode worktree (.png, .jpg, .jpeg, .gif, .webp)"
		},
		"max_dim": {
			"type": "integer",
			"description": "Optional maximum width or height in pixels (clamped to [64, 8192]; 0 = original size). Downscales proportionally and never upscales."
		},
		"crop": {
			"type": "object",
			"description": "Optional pixel-coordinate crop rectangle applied before max_dim downscaling.",
			"properties": {
				"x": {"type": "integer"},
				"y": {"type": "integer"},
				"w": {"type": "integer"},
				"h": {"type": "integer"}
			},
			"required": ["x", "y", "w", "h"],
			"additionalProperties": false
		}
	},
	"required": ["path"],
	"additionalProperties": false
}`)

func workspaceReadImageDescriptor() protocol.ToolDescriptor {
	return protocol.ToolDescriptor{
		Name:        workspaceReadImageTool,
		Description: "Read an image file (.png, .jpg, .jpeg, .gif, .webp) from the episode worktree as a native MCP image content block, with optional pixel crop and proportional max_dim downscaling.",
		InputSchema: workspaceReadImageInputSchema,
	}
}

func (a mcpAdapter) invokeWorkspaceReadImage(ctx context.Context, binding *authority.SessionBinding, rawArgs json.RawMessage) (protocol.InvocationResult, error) {
	if a.h.workspaceImages == nil || !a.h.workspaceImages.CanReadImage(binding) {
		return protocol.InvocationResult{}, errors.New("projection: transition is not authorized")
	}
	var input map[string]any
	trimmed := strings.TrimSpace(string(rawArgs))
	if trimmed == "" || trimmed == "null" {
		input = map[string]any{}
	} else if err := json.Unmarshal(rawArgs, &input); err != nil || input == nil {
		return protocol.InvocationResult{}, errors.New("projection: arguments must be a JSON object")
	}
	payload, remaining, err := a.h.workspaceImages.ReadImage(ctx, binding, input)
	if err != nil {
		a.h.logRefusal("mcp", "tools/call", workspaceReadImageTool, err)
		return protocol.InvocationResult{}, err
	}
	if len(remaining) > 0 {
		recordMCPBudget(ctx, remaining)
	}
	return protocol.InvocationResult{Value: payload}, nil
}
