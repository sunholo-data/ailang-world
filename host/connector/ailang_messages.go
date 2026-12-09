package connector

import (
	"context"
	"fmt"
	"os/exec"
	"strconv"
	"strings"
	"time"
	"unicode"

	"github.com/sunholo-data/ailang-world/host/toolprobe"
)

// MessagesRunner abstracts running `ailang messages ...` so tests can exercise
// the built-in ailang-messages connector without invoking a live subprocess.
type MessagesRunner func(ctx context.Context, args []string) (string, error)

func defaultMessagesRunner(ctx context.Context, args []string) (string, error) {
	ailangPath, err := exec.LookPath("ailang")
	if err != nil {
		return "", fmt.Errorf("ailang binary not found on PATH: %w", err)
	}
	out, err := toolprobe.OutputEnv(ctx, ailangPath, "", buildConnectorEnv(nil), args...)
	if err != nil {
		return "", fmt.Errorf("ailang %s: %w", strings.Join(args[:min(2, len(args))], " "), err)
	}
	return strings.TrimSpace(string(out)), nil
}

// callAilangMessages implements the built-in ailang-messages MCP connector
// backed by `ailang messages` via toolprobe.OutputEnv.
func callAilangMessages(ctx context.Context, cfg *Config, runner MessagesRunner, toolName string, args map[string]any, secrets []ResolvedSecret) (string, error) {
	if runner == nil {
		runner = defaultMessagesRunner
	}

	timeout := defaultCallTimeout
	if cfg.TimeoutMS > 0 {
		timeout = time.Duration(cfg.TimeoutMS) * time.Millisecond
	}
	callCtx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()

	cliArgs, err := messagesArgv(toolName, args)
	if err != nil {
		if _, unsupported := err.(unsupportedMessagesTool); unsupported {
			return "", fmt.Errorf("connector %s: %w", cfg.Name, err)
		}
		return "", fmt.Errorf("connector %s/%s: %w", cfg.Name, toolName, err)
	}

	out, err := runner(callCtx, cliArgs)
	if err != nil {
		return "", fmt.Errorf("connector %s/%s: %s", cfg.Name, toolName, Redact(err.Error(), secrets))
	}
	return Redact(out, secrets), nil
}

type unsupportedMessagesTool string

func (tool unsupportedMessagesTool) Error() string {
	return fmt.Sprintf("unsupported ailang-messages tool %q", string(tool))
}

func messagesArgv(toolName string, args map[string]any) ([]string, error) {
	var cliArgs []string
	switch toolName {
	case "list_messages":
		limit := intArg(args, "limit", 20, 1, 100)
		cliArgs = []string{"messages", "list"}
		if inbox := stringArg(args, "inbox"); inbox != "" {
			if err := validateSafeToken("inbox", inbox); err != nil {
				return nil, err
			}
			cliArgs = append(cliArgs, "--inbox", inbox)
		}
		if boolArg(args, "unread") {
			cliArgs = append(cliArgs, "--unread")
		}
		cliArgs = append(cliArgs, "--limit", strconv.Itoa(limit), "--json")

	case "read_message":
		id := stringArg(args, "id")
		if id == "" {
			return nil, fmt.Errorf("missing required argument %q", "id")
		}
		if err := validateSafeToken("id", id); err != nil {
			return nil, err
		}
		cliArgs = readMessageArgv(id)

	case "list_inboxes":
		cliArgs = []string{"messages", "inboxes", "--json"}

	case "ack_message":
		id := stringArg(args, "id")
		if id == "" {
			return nil, fmt.Errorf("missing required argument %q", "id")
		}
		if err := validateSafeToken("id", id); err != nil {
			return nil, err
		}
		cliArgs = []string{"messages", "ack", id}

	case "send_message":
		inbox := stringArg(args, "inbox")
		if inbox == "" {
			return nil, fmt.Errorf("missing required argument %q", "inbox")
		}
		if err := validateSafeToken("inbox", inbox); err != nil {
			return nil, err
		}
		msg := stringArg(args, "message")
		if msg == "" {
			return nil, fmt.Errorf("missing required argument %q", "message")
		}
		cliArgs = []string{"messages", "send", inbox, msg}
		if title := stringArg(args, "title"); title != "" {
			if containsControlChar(title) {
				return nil, fmt.Errorf("argument %q contains control characters", "title")
			}
			cliArgs = append(cliArgs, "--title", title)
		}
		if from := stringArg(args, "from"); from != "" {
			if err := validateSafeToken("from", from); err != nil {
				return nil, err
			}
			cliArgs = append(cliArgs, "--from", from)
		}

	default:
		return nil, unsupportedMessagesTool(toolName)
	}
	return cliArgs, nil
}

func readMessageArgv(id string) []string {
	// Go flag parsing stops at the first positional argument.
	return []string{"messages", "read", "--peek", "--json", id}
}

func stringArg(args map[string]any, key string) string {
	raw, ok := args[key]
	if !ok || raw == nil {
		return ""
	}
	s := strings.TrimSpace(fmt.Sprint(raw))
	if s == "<nil>" {
		return ""
	}
	return s
}

func boolArg(args map[string]any, key string) bool {
	raw, ok := args[key]
	if !ok || raw == nil {
		return false
	}
	switch v := raw.(type) {
	case bool:
		return v
	case string:
		b, err := strconv.ParseBool(strings.TrimSpace(v))
		return err == nil && b
	default:
		return false
	}
}

func validateSafeToken(argName, value string) error {
	if strings.HasPrefix(value, "-") {
		return fmt.Errorf("argument %q must not start with '-'", argName)
	}
	if containsControlChar(value) {
		return fmt.Errorf("argument %q contains control characters", argName)
	}
	return nil
}

func containsControlChar(s string) bool {
	for _, r := range s {
		if unicode.IsControl(r) {
			return true
		}
	}
	return false
}
