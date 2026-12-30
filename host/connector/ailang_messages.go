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
	MessagesWriteRefused      = errors.New("ailang-messages write refused")
	MessagesArgumentsRefused  = errors.New("ailang-messages arguments refused")
	MessagesScopeRefused      = errors.New("ailang-messages scope refused")
	MessagesDraftSizeRefused  = errors.New("ailang-messages draft size refused")
	MessagesStoreUnavailable  = errors.New("ailang-messages store unavailable")
	MessagesBinaryUnavailable = errors.New("ailang-messages archived tool unavailable")
	MessagesOutputTooLarge    = errors.New("ailang-messages output too large")
	MessagesStoreUnset        = errors.New(`ailang-messages store not named: the operator must set "messages_store" in the connector config`)
	MessagesLedgerUnavailable = errors.New("ailang-messages ledger unavailable")
)

func messagesCallRefusal(tool, mode string) error {
	if !ModeAdmitted(tool, mode) {
		return fmt.Errorf("tool %q in mode %q: %w", tool, mode, MessagesWriteRefused)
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

func (s *MessagesStore) named() bool { return s != nil && MessagesStoreOk(s.Backend, s.Project) }

// env is the whole store selection the child receives. The daemon's own AILANG_* variables never
// reach it. AILANG_STORAGE stays unset because it would move the other stores too.
func (s *MessagesStore) env() []string {
	env := []string{"AILANG_STORAGE_MESSAGING=" + s.Backend}
	if s.Project != "" {
		env = append(env, "AILANG_MESSAGES_PROJECT="+s.Project)
	}
	return env
}

func defaultMessagesRunner(store *MessagesStore) MessagesRunner {
	return func(ctx context.Context, bin string, args []string) (string, error) {
		return runMessagesProbe(ctx, bin, store, args, toolprobe.OutputEnvBounded)
	}
}

func runMessagesProbe(ctx context.Context, bin string, store *MessagesStore, args []string, probe messagesProbe) (string, error) {
	out, stderr, err := probe(ctx, bin, "", append(buildConnectorEnv(nil), store.env()...), maxMessagesStdout, 4<<10, args...)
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
		if !cfg.MessagesStore.named() {
			return "", MessagesStoreUnset
		}
		runner = defaultMessagesRunner(cfg.MessagesStore)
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

	effectiveBin := bin
	if cfg.MessagesBinary != "" {
		effectiveBin = cfg.MessagesBinary
	}
	if !filepath.IsAbs(effectiveBin) {
		log.Print("ailang-messages: archived tool binary unavailable")
		return "", MessagesBinaryUnavailable
	}
	out, err := runner(callCtx, effectiveBin, cliArgs)
	// Process exit can race cancellation. Discard both late output and
	// diagnostics before interpreting either as a store result.
	if callCtx.Err() != nil {
		return "", MessagesStoreUnavailable
	}
	if errors.Is(err, MessagesOutputTooLarge) {
		return "", MessagesOutputTooLarge
	}
	if err != nil {
		if toolName == "read_message" && readMessageMiss(cliArgs[len(cliArgs)-1], out, err) {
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
		return listMessagesOutput(out, inbox, messagesListLimit(args), secrets)
	}
	return Redact(strings.TrimSpace(out), secrets), nil
}

func messagesArgv(toolName string, args map[string]any) ([]string, error) {
	switch toolName {
	case "list_messages", "read_message", "list_inboxes":
		if err := validateMessagesReadKeys(args); err != nil {
			return nil, err
		}
	default:
		return nil, fmt.Errorf("tool %q: %w", toolName, MessagesWriteRefused)
	}
	if toolName == "list_inboxes" {
		return []string{"messages", "inboxes", "--json"}, nil
	}
	inbox, err := messagesReadInbox(args)
	if err != nil {
		return nil, err
	}
	if toolName == "list_messages" {
		cliArgs := []string{"messages", "list", "--inbox", inbox}
		if boolArg(args, "unread") {
			cliArgs = append(cliArgs, "--unread")
		}
		return append(cliArgs, "--limit", strconv.Itoa(messagesListLimit(args)), "--json"), nil
	}
	id, err := messagesReadID(args)
	if err != nil {
		return nil, err
	}
	return readMessageArgv(id), nil
}

func validateMessagesReadKeys(args map[string]any) error {
	for _, key := range slices.Sorted(maps.Keys(args)) {
		if !ReadArgAllowed(key) {
			return fmt.Errorf("argument %q is forbidden: %w", key, MessagesArgumentsRefused)
		}
	}
	return nil
}

func messagesReadInbox(args map[string]any) (string, error) {
	inbox, err := messagesRequiredString(args, "inbox")
	if err != nil {
		return "", err
	}
	if err := validateSafeToken("inbox", inbox); err != nil {
		return "", fmt.Errorf("%w: %w", err, MessagesArgumentsRefused)
	}
	if !InboxNameOk(inbox) {
		return "", fmt.Errorf("invalid argument %q: %w", "inbox", MessagesArgumentsRefused)
	}
	return inbox, nil
}

func messagesReadID(args map[string]any) (string, error) {
	id, err := messagesRequiredString(args, "id")
	if err != nil {
		return "", err
	}
	// Refuse ID padding to preserve valid-as-sent semantics and give argv and the miss classifier the same ID.
	if strings.IndexFunc(id, unicode.IsSpace) >= 0 {
		return "", fmt.Errorf("argument %q must not contain whitespace: %w", "id", MessagesArgumentsRefused)
	}
	if err := validateSafeToken("id", id); err != nil {
		return "", fmt.Errorf("%w: %w", err, MessagesArgumentsRefused)
	}
	return id, nil
}

func messagesRequiredString(args map[string]any, key string) (string, error) {
	raw := args[key]
	value, ok := raw.(string)
	if raw == nil || (ok && value == "") {
		return "", fmt.Errorf("missing required argument %q: %w", key, MessagesArgumentsRefused)
	}
	if !ok {
		return "", fmt.Errorf("argument %q must be a string: %w", key, MessagesArgumentsRefused)
	}
	return value, nil
}

func messagesListLimit(args map[string]any) int {
	switch v := args["limit"].(type) {
	case int:
		return ListLimit(v)
	case int64:
		if v >= 1 {
			return int(min(v, 50))
		}
	case float64:
		if v >= 1 {
			return ListLimit(int(min(v, 50)))
		}
	case string:
		if n, err := strconv.Atoi(strings.TrimSpace(v)); err == nil {
			return ListLimit(n)
		}
	}
	return 20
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
