// Package acp implements a pure-stdlib Agent Client Protocol (ACP) JSON-RPC 2.0
// stdio client for driving coding agent harnesses under AILANG World confinement.
package acp

import (
	"encoding/json"
	"fmt"
)

// ProtocolVersion is the ACP protocol version advertised in initialize.
const ProtocolVersion = 1

// JSON-RPC 2.0 version and standard error codes.
const (
	JSONRPCVersion     = "2.0"
	ErrCodeParse       = -32700
	ErrCodeInvalidReq  = -32600
	ErrCodeMethodFound = -32601
	ErrCodeInvalidArgs = -32602
	ErrCodeInternal    = -32603
)

// ACP JSON-RPC method names.
const (
	MethodInitialize               = "initialize"
	MethodSessionNew               = "session/new"
	MethodSessionPrompt            = "session/prompt"
	MethodSessionCancel            = "session/cancel"
	MethodSessionUpdate            = "session/update"
	MethodSessionRequestPermission = "session/request_permission"
)

// ACP session/update event kinds.
const (
	UpdateAgentMessageChunk = "agent_message_chunk"
	UpdateUserMessageChunk  = "user_message_chunk"
	UpdateToolCall          = "tool_call"
	UpdateToolCallUpdate    = "tool_call_update"
	UpdatePlan              = "plan"
)

// Permission option kinds and outcomes defined by ACP.
const (
	PermissionAllowOnce    = "allow_once"
	PermissionAllowAlways  = "allow_always"
	PermissionRejectOnce   = "reject_once"
	PermissionRejectAlways = "reject_always"

	OutcomeSelected  = "selected"
	OutcomeCancelled = "cancelled"
)

// TranscriptEventType is the canonical JSONL record type written to
// <sessions>/<ep>.transcript.jsonl for every ACP session/update notification.
const TranscriptEventType = "acp.session_update"

// RPCError is a JSON-RPC 2.0 error object.
type RPCError struct {
	Code    int             `json:"code"`
	Message string          `json:"message"`
	Data    json.RawMessage `json:"data,omitempty"`
}

func (e *RPCError) Error() string {
	if e == nil {
		return "<nil>"
	}
	return fmt.Sprintf("acp rpc error %d: %s", e.Code, e.Message)
}

// rpcMessage is the raw JSON-RPC 2.0 envelope used on the stdio wire.
type rpcMessage struct {
	JSONRPC string          `json:"jsonrpc"`
	ID      json.RawMessage `json:"id,omitempty"`
	Method  string          `json:"method,omitempty"`
	Params  json.RawMessage `json:"params,omitempty"`
	Result  json.RawMessage `json:"result,omitempty"`
	Error   *RPCError       `json:"error,omitempty"`
}

// Implementation identifies an ACP client or agent implementation.
type Implementation struct {
	Name    string `json:"name"`
	Version string `json:"version"`
}

// FileSystemCapability declares whether the client exposes host filesystem
// operations to the agent. World always advertises false for both fields.
type FileSystemCapability struct {
	ReadTextFile  bool `json:"readTextFile"`
	WriteTextFile bool `json:"writeTextFile"`
}

// ClientCapabilities declares client-side capabilities in initialize.
// World always advertises fs=false and terminal=false so all workspace access
// goes through World MCP tools.
type ClientCapabilities struct {
	FS       FileSystemCapability `json:"fs"`
	Terminal bool                 `json:"terminal"`
}

// InitializeParams is the request payload for the ACP initialize method.
type InitializeParams struct {
	ProtocolVersion    int                `json:"protocolVersion"`
	ClientCapabilities ClientCapabilities `json:"clientCapabilities"`
	ClientInfo         *Implementation    `json:"clientInfo,omitempty"`
}

// InitializeResult is the response payload for the ACP initialize method.
type InitializeResult struct {
	ProtocolVersion   int             `json:"protocolVersion"`
	AgentCapabilities json.RawMessage `json:"agentCapabilities,omitempty"`
	AgentInfo         *Implementation `json:"agentInfo,omitempty"`
	AuthMethods       json.RawMessage `json:"authMethods,omitempty"`
}

// EnvVariable is a single environment variable passed to an MCP server.
type EnvVariable struct {
	Name  string `json:"name"`
	Value string `json:"value"`
}

// MCPServerConfig describes a stdio MCP server attached synchronously during
// session/new.
type MCPServerConfig struct {
	Name    string        `json:"name"`
	Command string        `json:"command"`
	Args    []string      `json:"args"`
	Env     []EnvVariable `json:"env"`
}

// SessionNewParams is the request payload for session/new.
type SessionNewParams struct {
	Cwd        string            `json:"cwd"`
	MCPServers []MCPServerConfig `json:"mcpServers"`
}

// SessionNewResult is the response payload for session/new.
type SessionNewResult struct {
	SessionID string `json:"sessionId"`
}

// ContentBlock represents a single content item in a prompt or message chunk.
type ContentBlock struct {
	Type string `json:"type"`
	Text string `json:"text,omitempty"`
}

// SessionPromptParams is the request payload for session/prompt.
type SessionPromptParams struct {
	SessionID string         `json:"sessionId"`
	Prompt    []ContentBlock `json:"prompt"`
}

// SessionPromptResult is the response payload for session/prompt.
type SessionPromptResult struct {
	StopReason string `json:"stopReason"`
}

// SessionCancelParams is the notification payload for session/cancel.
type SessionCancelParams struct {
	SessionID string `json:"sessionId"`
}

// SessionUpdate carries a single streaming update emitted by the agent via
// session/update notifications.
type SessionUpdate struct {
	SessionUpdate string          `json:"sessionUpdate"`
	Content       *ContentBlock   `json:"content,omitempty"`
	ToolCallID    string          `json:"toolCallId,omitempty"`
	Title         string          `json:"title,omitempty"`
	Kind          string          `json:"kind,omitempty"`
	Status        string          `json:"status,omitempty"`
	RawInput      json.RawMessage `json:"rawInput,omitempty"`
	RawOutput     json.RawMessage `json:"rawOutput,omitempty"`
	Entries       json.RawMessage `json:"entries,omitempty"`
}

// SessionUpdateParams is the notification payload for session/update.
type SessionUpdateParams struct {
	SessionID string        `json:"sessionId"`
	Update    SessionUpdate `json:"update"`
}

// PermissionOption is one selectable decision offered by the agent in
// session/request_permission.
type PermissionOption struct {
	OptionID string `json:"optionId"`
	Name     string `json:"name"`
	Kind     string `json:"kind"`
}

// PermissionToolCall identifies the tool call awaiting permission.
type PermissionToolCall struct {
	ToolCallID string          `json:"toolCallId"`
	Name       string          `json:"name,omitempty"`
	Title      string          `json:"title,omitempty"`
	Kind       string          `json:"kind,omitempty"`
	Status     string          `json:"status,omitempty"`
	Args       json.RawMessage `json:"args,omitempty"`
	RawInput   json.RawMessage `json:"rawInput,omitempty"`
}

// RequestPermissionParams is the request payload sent by the agent for
// session/request_permission.
type RequestPermissionParams struct {
	SessionID string             `json:"sessionId"`
	ToolCall  PermissionToolCall `json:"toolCall"`
	Options   []PermissionOption `json:"options"`
}

// PermissionOutcome is the chosen outcome in RequestPermissionResult.
type PermissionOutcome struct {
	Outcome  string `json:"outcome"`
	OptionID string `json:"optionId,omitempty"`
}

// RequestPermissionResult is the client's response to session/request_permission.
type RequestPermissionResult struct {
	Outcome PermissionOutcome `json:"outcome"`
}

// TranscriptEvent is the canonical JSONL envelope written to
// <sessions>/<ep>.transcript.jsonl for each ACP session/update notification.
type TranscriptEvent struct {
	Type      string        `json:"type"`
	Timestamp string        `json:"timestamp"`
	SessionID string        `json:"sessionId"`
	Update    SessionUpdate `json:"update"`
}
