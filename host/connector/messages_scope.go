package connector

import (
	"fmt"
	"strings"
)

func namedMessagesPrefix(cfg *Config, tool, mode string) string {
	if cfg.Transport != TransportAilangMessages {
		return ""
	}
	var kind string
	switch {
	case tool == "send_message" && mode == ModeDraft:
		kind = "inbox-draft"
	case (tool == "list_messages" || tool == "read_message") && mode == ModeRead:
		kind = "inbox-read"
	default:
		return ""
	}
	return "connector:" + cfg.Name + ":" + kind + ":"
}

func (g *Gateway) toolProjectedLocked(name, tool, mode string) bool {
	// Content reads keep legacy projection until their call preflight is lifted.
	if prefix := namedMessagesPrefix(g.connectors[name], tool, mode); mode == ModeDraft && prefix != "" {
		for scope := range g.budgets {
			if inbox, ok := strings.CutPrefix(scope, prefix); ok && validateMessagesDraftInbox(inbox) == nil {
				return true
			}
		}
		return false
	}
	return g.matchingScopeLocked(name, tool, mode) != ""
}

// scopeForCall checks the exact budget key. The caller must hold g.mu.
func (g *Gateway) scopeForCall(cfg *Config, tool, mode string, effectiveArgs map[string]any) (string, bool) {
	prefix := namedMessagesPrefix(cfg, tool, mode)
	inbox, _ := effectiveArgs["inbox"].(string)
	scope := prefix + inbox
	_, granted := g.budgets[scope]
	return scope, prefix != "" && granted && InboxGranted(scope[len(prefix):], inbox) && !containsControlChar(inbox)
}

func (g *Gateway) authorizeMessagesCall(cfg *Config, tool, mode string, args map[string]any) error {
	var argsErr, inboxErr, sizeErr error
	if mode == ModeDraft {
		inbox, _ := args["inbox"].(string)
		argsErr = validateMessagesDraftArgs(args)
		inboxErr = validateMessagesDraftInbox(inbox)
		sizeErr = validateMessagesDraftSize(args)
	} else {
		argsErr = validateMessagesReadKeys(args)
		if argsErr == nil && tool == "read_message" {
			_, argsErr = messagesReadID(args)
		}
		_, inboxErr = messagesReadInbox(args)
	}

	g.mu.Lock()
	defer g.mu.Unlock()
	scope, granted := g.scopeForCall(cfg, tool, mode, args)
	switch MessagesRefusal(true, argsErr == nil, inboxErr == nil, granted, g.budgets[scope], sizeErr == nil) {
	case 0:
		g.budgets[scope]--
		return nil
	case 2:
		return argsErr
	case 3:
		return inboxErr
	case 4:
		return fmt.Errorf("not granted by session Mcp.Call scopes: %w", MessagesScopeRefused)
	case 5:
		return fmt.Errorf("%w (%s)", ErrBudgetExhausted, scope)
	case 6:
		return sizeErr
	default:
		return MessagesWriteRefused
	}
}
