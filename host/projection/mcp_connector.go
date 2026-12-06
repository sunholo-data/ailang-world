package projection

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"

	"github.com/sunholo-data/ailang/serveapi/protocol"

	"github.com/sunholo-data/ailang-world/host/authority"
	"github.com/sunholo-data/ailang-world/host/connector"
)

const connectorMCPPrefix = "connector__"

// ConnectorProvider resolves an episode session's projected MCP connector tools
// and dispatches Mcp.Call invocations through host/connector.Gateway (Row 277 M1b).
type ConnectorProvider interface {
	Tools(ctx context.Context, binding *authority.SessionBinding) []connector.ProjectedTool
	Call(ctx context.Context, binding *authority.SessionBinding, connName, toolName string, args map[string]any) (*connector.CallRecord, error)
}

// EncodeConnectorMCPName encodes a connector tool as an MCP-safe tool name
// ("connector__<connector>__<tool>") that never collides with EncodeMCPName
// (which escapes '_' to '_u').
func EncodeConnectorMCPName(connName, toolName string) (string, error) {
	name := connectorMCPPrefix + connName + "__" + toolName
	if len(name) > 64 {
		return "", fmt.Errorf("projection: connector MCP name exceeds 64 bytes: %q", name)
	}
	return name, nil
}

// parseConnectorMCPName splits "connector__<connector>__<tool>" into its parts.
func parseConnectorMCPName(name string) (connName, toolName string, ok bool) {
	if !strings.HasPrefix(name, connectorMCPPrefix) {
		return "", "", false
	}
	rest := strings.TrimPrefix(name, connectorMCPPrefix)
	connName, toolName, found := strings.Cut(rest, "__")
	if !found || connName == "" || toolName == "" {
		return "", "", false
	}
	return connName, toolName, true
}

func connectorToolDescriptors(pts []connector.ProjectedTool) ([]protocol.ToolDescriptor, error) {
	if len(pts) == 0 {
		return nil, nil
	}
	out := make([]protocol.ToolDescriptor, 0, len(pts))
	for _, pt := range pts {
		mcpName, err := EncodeConnectorMCPName(pt.Connector, pt.Tool)
		if err != nil {
			return nil, err
		}
		desc := pt.Description
		if desc == "" {
			desc = fmt.Sprintf("World connector %s tool %s (mode: %s, output truth: %s)", pt.Connector, pt.Tool, pt.Mode, connector.TruthClaimed)
		}
		out = append(out, protocol.ToolDescriptor{
			Name:        mcpName,
			Description: desc,
			InputSchema: json.RawMessage(`{"type":"object"}`),
		})
	}
	return out, nil
}

func (a mcpAdapter) invokeConnector(ctx context.Context, binding *authority.SessionBinding, connName, toolName string, rawArgs json.RawMessage) (protocol.InvocationResult, error) {
	var input map[string]any
	trimmed := strings.TrimSpace(string(rawArgs))
	if trimmed == "" || trimmed == "null" {
		input = map[string]any{}
	} else if err := json.Unmarshal(rawArgs, &input); err != nil || input == nil {
		return protocol.InvocationResult{}, errors.New("projection: arguments must be a JSON object")
	}
	rec, err := a.h.connectors.Call(ctx, binding, connName, toolName, input)
	if err != nil {
		a.h.logRefusal("mcp", "tools/call", connName+"/"+toolName, err)
		return protocol.InvocationResult{}, err
	}
	payload, err := json.Marshal(rec)
	if err != nil {
		return protocol.InvocationResult{}, err
	}
	return protocol.InvocationResult{Value: payload}, nil
}
