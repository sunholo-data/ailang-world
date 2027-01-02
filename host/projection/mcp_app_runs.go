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
	appRunListTool = "app-run-list"
	appRunReadTool = "app-run-read"
)

// AppRunProvider exposes the native MCP `app-run-list` and `app-run-read` tools
// for sessions holding a live Workspace.Read grant on `app-runs` or
// `app-runs:<app>` (Row 323 M4).
type AppRunProvider interface {
	CanReadAppRuns(binding *authority.SessionBinding) bool
	ListAppRuns(ctx context.Context, binding *authority.SessionBinding, args map[string]any) (payload []byte, budgetRemaining map[string]int64, err error)
	ReadAppRun(ctx context.Context, binding *authority.SessionBinding, args map[string]any) (payload []byte, budgetRemaining map[string]int64, err error)
}

var appRunListInputSchema = json.RawMessage(`{
	"type": "object",
	"properties": {
		"app": {
			"type": "string",
			"description": "Optional app name filter (lowercase alphanumeric, hyphen, underscore; 1..64 chars)."
		},
		"limit": {
			"type": "integer",
			"description": "Optional maximum number of recent runs to return (1..100, default 20)."
		}
	},
	"additionalProperties": false
}`)

var appRunReadInputSchema = json.RawMessage(`{
	"type": "object",
	"properties": {
		"ref": {
			"type": "string",
			"description": "Composable artifact reference in the form app-run:<app>/<run-id>/<file>."
		},
		"expected_sha256": {
			"type": "string",
			"description": "Optional 64-hex SHA-256 digest pin; call refuses if the artifact bytes do not match."
		},
		"mode": {
			"type": "string",
			"enum": ["text", "metadata", "image"],
			"description": "Read mode: 'text' (default, bounded UTF-8 text content), 'metadata' (verified run/artifact metadata and SHA-256 without body), or 'image' (native MCP image content block for .png/.jpg/.jpeg/.gif/.webp)."
		},
		"max_chars": {
			"type": "integer",
			"description": "Optional maximum characters to return in 'text' mode (256..131072, default 32768)."
		}
	},
	"required": ["ref"],
	"additionalProperties": false
}`)

func appRunListDescriptor() protocol.ToolDescriptor {
	return protocol.ToolDescriptor{
		Name:        appRunListTool,
		Description: "List recent world/app-run/v1 runs authorized by this session's app-runs grant, including composable app-run:<app>/<run-id>/<file> artifact refs, SHA-256 digests, and chain provenance.",
		InputSchema: appRunListInputSchema,
	}
}

func appRunReadDescriptor() protocol.ToolDescriptor {
	return protocol.ToolDescriptor{
		Name:        appRunReadTool,
		Description: "Read and SHA-256-verify a world/app-run/v1 output artifact by app-run:<app>/<run-id>/<file> reference in text, metadata, or image mode.",
		InputSchema: appRunReadInputSchema,
	}
}

func isAppRunTool(name string) bool {
	return name == appRunListTool || name == appRunReadTool
}

func (a mcpAdapter) invokeAppRunTool(ctx context.Context, binding *authority.SessionBinding, name string, rawArgs json.RawMessage) (protocol.InvocationResult, error) {
	if a.h.appRuns == nil || !a.h.appRuns.CanReadAppRuns(binding) {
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
	case appRunListTool:
		payload, remaining, err = a.h.appRuns.ListAppRuns(ctx, binding, input)
	case appRunReadTool:
		payload, remaining, err = a.h.appRuns.ReadAppRun(ctx, binding, input)
	default:
		return protocol.InvocationResult{}, errors.New("projection: transition is not authorized")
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
