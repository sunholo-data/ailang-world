package connector

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"maps"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"time"
	"unicode"

	"github.com/sunholo-data/ailang-world/host/toolprobe"
)

var (
	MessagesWriteRefused       = errors.New("ailang-messages write refused")
	MessagesContentReadRefused = errors.New("ailang-messages content read refused")
	MessagesArgumentsRefused   = errors.New("ailang-messages arguments refused")
	MessagesScopeRefused       = errors.New("ailang-messages scope refused")
	MessagesDraftSizeRefused   = errors.New("ailang-messages draft size refused")
	MessagesStoreUnavailable   = errors.New("ailang-messages store unavailable")
	MessagesBinaryUnavailable  = errors.New("ailang-messages archived tool unavailable")
	MessagesOutputTooLarge     = errors.New("ailang-messages output too large")
)

func messagesCallRefusal(tool, mode string) error {
	if !ModeAdmitted(tool, mode) {
		return fmt.Errorf("tool %q in mode %q: %w", tool, mode, MessagesWriteRefused)
	}
	switch tool {
	case "list_messages", "read_message":
		return fmt.Errorf("tool %q in mode %q: %w", tool, mode, MessagesContentReadRefused)
	}
	return nil
}

func validateMessagesDraftFields(args map[string]any) error {
	for _, key := range slices.Sorted(maps.Keys(args)) {
		value := args[key]
		if !DraftArgAllowed(key) {
			return fmt.Errorf("argument %q is forbidden: %w", key, MessagesArgumentsRefused)
		}
		if _, ok := value.(string); !ok {
			return fmt.Errorf("argument %q must be a string: %w", key, MessagesArgumentsRefused)
		}
	}

	return nil
}

func validateMessagesDraftInbox(inbox string) error {
	if strings.TrimSpace(inbox) == "" {
		return fmt.Errorf("missing required argument %q: %w", "inbox", MessagesArgumentsRefused)
	}
	// The pre-S1b1 send arm trimmed before its dash check; refusing padding keeps " -x" out.
	if strings.TrimSpace(inbox) != inbox {
		return fmt.Errorf("argument %q must not have leading or trailing whitespace: %w", "inbox", MessagesArgumentsRefused)
	}
	if err := validateSafeToken("inbox", inbox); err != nil {
		return fmt.Errorf("%w: %w", err, MessagesArgumentsRefused)
	}
	if !InboxNameOk(inbox) {
		return fmt.Errorf("invalid argument %q: %w", "inbox", MessagesArgumentsRefused)
	}
	return nil
}

func validateMessagesDraftArgs(args map[string]any) error {
	if err := validateMessagesDraftFields(args); err != nil {
		return err
	}
	message, provided := args["message"].(string)
	if message == "" {
		if provided {
			// A supplied empty message also violates the minimum body size.
			return fmt.Errorf("missing required argument %q: %w: %w", "message", MessagesArgumentsRefused, MessagesDraftSizeRefused)
		}
		return fmt.Errorf("missing required argument %q: %w", "message", MessagesArgumentsRefused)
	}
	if strings.TrimSpace(message) == "" {
		return fmt.Errorf("missing required argument %q: %w", "message", MessagesArgumentsRefused)
	}
	title, _ := args["title"].(string)
	if containsControlChar(title) {
		return fmt.Errorf("argument %q contains control characters: %w", "title", MessagesArgumentsRefused)
	}
	return nil
}

func validateMessagesDraftSize(args map[string]any) error {
	message, _ := args["message"].(string)
	title, _ := args["title"].(string)
	if !DraftSizeOk(len(message), len(title)) {
		return fmt.Errorf("arguments %q and %q are outside draft byte limits: %w", "message", "title", MessagesDraftSizeRefused)
	}
	correlation, _ := args["correlation"].(string)
	if !CorrelationOk(correlation) {
		return fmt.Errorf("invalid argument %q: %w", "correlation", MessagesDraftSizeRefused)
	}

	return nil
}

// MessagesRunner abstracts running `ailang messages ...` so tests can exercise
// the built-in ailang-messages connector without invoking a live subprocess.
type MessagesRunner func(ctx context.Context, bin string, args []string) (string, error)

const maxMessagesStdout = 4 << 20

type messagesCLIError struct {
	cause     error
	stderr    []byte
	hasStdout bool
}

func (e *messagesCLIError) Error() string { return MessagesStoreUnavailable.Error() }

type messagesProbe func(context.Context, string, string, []string, int, int, ...string) ([]byte, []byte, error)

func defaultMessagesRunner(ctx context.Context, bin string, args []string) (string, error) {
	return runMessagesProbe(ctx, bin, args, toolprobe.OutputEnvBounded)
}

func runMessagesProbe(ctx context.Context, bin string, args []string, probe messagesProbe) (string, error) {
	out, stderr, err := probe(ctx, bin, "", buildConnectorEnv(nil), maxMessagesStdout, 4<<10, args...)
	if errors.Is(err, toolprobe.ErrOutputTooLarge) {
		return "", MessagesOutputTooLarge
	}
	if err != nil {
		return "", &messagesCLIError{cause: err, stderr: stderr, hasStdout: len(out) != 0}
	}
	return string(out), nil
}

// The direct list/read arms are internal seams. ParseConfig and Gateway.Call enforce authority.
func callAilangMessages(ctx context.Context, cfg *Config, runner MessagesRunner, bin, toolName string, args map[string]any, secrets []ResolvedSecret) (string, error) {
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
		if errors.Is(err, MessagesWriteRefused) {
			return "", fmt.Errorf("connector %s: %w", cfg.Name, err)
		}
		return "", fmt.Errorf("connector %s/%s: %w", cfg.Name, toolName, err)
	}

	if !filepath.IsAbs(bin) {
		log.Print("ailang-messages: archived tool binary unavailable")
		return "", MessagesBinaryUnavailable
	}
	out, err := runner(callCtx, bin, cliArgs)
	if errors.Is(err, MessagesOutputTooLarge) {
		return "", MessagesOutputTooLarge
	}
	if err != nil {
		if id, ok := args["id"].(string); toolName == "read_message" && ok && readMessageMiss(id, out, err) {
			return "", MessageNotInGrantedInbox
		}
		return "", MessagesStoreUnavailable
	}
	if len(out) > maxMessagesStdout {
		return "", MessagesOutputTooLarge
	}
	if toolName == "list_inboxes" && !json.Valid([]byte(out)) {
		return "", MessagesStoreUnavailable
	}
	switch toolName {
	case "read_message":
		inbox, _ := args["inbox"].(string)
		return readMessageOutput(out, inbox, secrets)
	case "list_messages":
		inbox, _ := args["inbox"].(string)
		return listMessagesOutput(out, inbox, intArg(args, "limit", 20, 1, 100), secrets)
	}
	return Redact(strings.TrimSpace(out), secrets), nil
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

	default:
		return nil, fmt.Errorf("tool %q: %w", toolName, MessagesWriteRefused)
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
