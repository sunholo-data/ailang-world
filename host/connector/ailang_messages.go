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

	var cliArgs []string
	switch toolName {
	case "list_messages":
		limit := intArg(args, "limit", 20, 1, 100)
		cliArgs = []string{"messages", "list"}
		if inbox := stringArg(args, "inbox"); inbox != "" {
			if err := validateSafeToken("inbox", inbox); err != nil {
				return "", fmt.Errorf("connector %s/%s: %w", cfg.Name, toolName, err)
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
			return "", fmt.Errorf("connector %s/%s: missing required argument %q", cfg.Name, toolName, "id")
		}
		if err := validateSafeToken("id", id); err != nil {
			return "", fmt.Errorf("connector %s/%s: %w", cfg.Name, toolName, err)
		}
		cliArgs = []string{"messages", "read", id, "--json"}

	case "list_inboxes":
		cliArgs = []string{"messages", "inboxes", "--json"}

	case "ack_message":
		id := stringArg(args, "id")
		if id == "" {
			return "", fmt.Errorf("connector %s/%s: missing required argument %q", cfg.Name, toolName, "id")
		}
		if err := validateSafeToken("id", id); err != nil {
			return "", fmt.Errorf("connector %s/%s: %w", cfg.Name, toolName, err)
		}
		cliArgs = []string{"messages", "ack", id}

	case "send_message":
		inbox := stringArg(args, "inbox")
		if inbox == "" {
			return "", fmt.Errorf("connector %s/%s: missing required argument %q", cfg.Name, toolName, "inbox")
		}
		if err := validateSafeToken("inbox", inbox); err != nil {
			return "", fmt.Errorf("connector %s/%s: %w", cfg.Name, toolName, err)
		}
		msg := stringArg(args, "message")
		if msg == "" {
			return "", fmt.Errorf("connector %s/%s: missing required argument %q", cfg.Name, toolName, "message")
		}
		cliArgs = []string{"messages", "send", inbox, msg}
		if title := stringArg(args, "title"); title != "" {
			if containsControlChar(title) {
				return "", fmt.Errorf("connector %s/%s: argument %q contains control characters", cfg.Name, toolName, "title")
			}
			cliArgs = append(cliArgs, "--title", title)
		}
		if from := stringArg(args, "from"); from != "" {
			if err := validateSafeToken("from", from); err != nil {
				return "", fmt.Errorf("connector %s/%s: %w", cfg.Name, toolName, err)
			}
			cliArgs = append(cliArgs, "--from", from)
		}

	default:
		return "", fmt.Errorf("connector %s: unsupported ailang-messages tool %q", cfg.Name, toolName)
	}

	out, err := runner(callCtx, cliArgs)
	if err != nil {
		return "", fmt.Errorf("connector %s/%s: %s", cfg.Name, toolName, Redact(err.Error(), secrets))
	}
	return Redact(out, secrets), nil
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
