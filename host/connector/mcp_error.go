package connector

import (
	"encoding/json"
	"fmt"
	"strings"
	"unicode/utf8"
)

const maxMCPErrorMessageBytes = 512

// MCPToolError reports an upstream MCP `tools/call` result whose `isError`
// field was true. Message is always redacted against all resolved secrets and
// bounded to maxMCPErrorMessageBytes.
type MCPToolError struct {
	Connector string
	Tool      string
	Message   string
}

func (e *MCPToolError) Error() string {
	return fmt.Sprintf("connector %s/%s: %s", e.Connector, e.Tool, e.Message)
}

type mcpResultErrorEnvelope struct {
	IsError bool `json:"isError"`
	Content []struct {
		Type string `json:"type"`
		Text string `json:"text"`
	} `json:"content"`
	Error   string `json:"error"`
	Message string `json:"message"`
}

// checkMCPToolResultError inspects a JSON-RPC `tools/call` result payload for
// MCP `isError: true`. When set, it extracts the upstream message, redacts all
// secrets, bounds the length, and returns *MCPToolError so callers never record
// failed MCP tool invocations as "ok".
func checkMCPToolResultError(connName, toolName string, rawResult []byte, secrets []ResolvedSecret) error {
	var env mcpResultErrorEnvelope
	if err := json.Unmarshal(rawResult, &env); err != nil || !env.IsError {
		return nil
	}
	var parts []string
	for _, block := range env.Content {
		if t := strings.TrimSpace(block.Text); t != "" {
			parts = append(parts, t)
		}
	}
	msg := strings.Join(parts, "; ")
	if msg == "" {
		msg = strings.TrimSpace(env.Error)
	}
	if msg == "" {
		msg = strings.TrimSpace(env.Message)
	}
	if msg == "" {
		msg = "upstream MCP tool returned isError: true"
	}
	msg = Redact(msg, secrets)
	msg = strings.Join(strings.Fields(msg), " ")
	msg = boundUTF8Error(msg, maxMCPErrorMessageBytes)
	return &MCPToolError{
		Connector: connName,
		Tool:      toolName,
		Message:   msg,
	}
}

func boundUTF8Error(s string, maxBytes int) string {
	if maxBytes <= 0 || len(s) <= maxBytes {
		return s
	}
	cut := maxBytes
	for cut > 0 && !utf8.RuneStart(s[cut]) {
		cut--
	}
	return strings.TrimSpace(s[:cut]) + "…"
}
