package daemon

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	"github.com/sunholo-data/ailang-world/host/approval"
	"github.com/sunholo-data/ailang-world/host/assistantail"
	"github.com/sunholo-data/ailang-world/host/cloudrunner"
	"github.com/sunholo-data/ailang-world/host/connector"
	"github.com/sunholo-data/ailang-world/host/schedule"
	"github.com/sunholo-data/ailang-world/host/toolprobe"
)

const (
	outboxSendTimeout           = 10 * time.Second
	outboxMaxBodyLen            = 2000
	outboxMaxTitleLen           = 160
	outboxMaxStructuredMessages = 16
	outboxMaxDedupEntries       = 4096
	outboxMaxStdoutBytes        = 64 << 10
	outboxMaxStderrBytes        = 8 << 10
)

var (
	outboxInboxRe      = regexp.MustCompile(`^[a-z0-9][a-z0-9._-]{0,63}$`)
	outboxPEMRe        = regexp.MustCompile(`(?s)-----BEGIN [A-Z0-9 ]*PRIVATE KEY-----.*?-----END [A-Z0-9 ]*PRIVATE KEY-----`)
	outboxGitHubTokRe  = regexp.MustCompile(`\b(?:ghp|gho|ghu|ghs|ghr)_[A-Za-z0-9_]{10,}\b|\bgithub_pat_[A-Za-z0-9_]{10,}\b`)
	outboxOpenAIKeyRe  = regexp.MustCompile(`\bsk-(?:ant-|proj-)?[A-Za-z0-9_-]{12,}\b`)
	outboxGoogleKeyRe  = regexp.MustCompile(`\bAIza[0-9A-Za-z_-]{20,}\b|\bya29\.[0-9A-Za-z._-]{20,}\b`)
	outboxAWSKeyRe     = regexp.MustCompile(`\bAKIA[0-9A-Z]{16}\b`)
	outboxSlackOpsRe   = regexp.MustCompile(`\bxox[baprs]-[0-9A-Za-z-]{10,}\b|\bops_[A-Za-z0-9_-]{20,}\b`)
	outboxBearerRe     = regexp.MustCompile(`(?i)\b(Bearer\s+)[A-Za-z0-9._~+/=-]{12,}`)
	outboxAssignSecret = regexp.MustCompile(`(?i)\b([A-Z0-9_]*(?:API_KEY|SECRET|TOKEN|PASSWORD|PASSWD|PRIVATE_KEY|HMAC_KEY|AUTH_JSON)[A-Z0-9_]*)\s*([:=])\s*["']?([^\s"',;}{]{6,})["']?`)
)

type settlementOutboxInput struct {
	EpisodeID          string
	SummaryMD          string
	DeliveryNote       string
	PRURL              string
	OriginInbox        string
	StructuredMessages []cloudrunner.OutboxMessageWire
}

type outboxMessage struct {
	Inbox      string
	Title      string
	Body       string
	From       string
	ScheduleID string
	EpisodeID  string
}

type outboxSendFunc func(ctx context.Context, msg outboxMessage) error

func isValidOutboxInbox(inbox string) bool {
	return assistantail.OutboxInboxIdentOk(inbox) && outboxInboxRe.MatchString(inbox)
}

// validateOutboxTarget enforces the Z3-verified AILANG outbox admission law:
// target must be non-empty, trimmed, a valid inbox identifier, present in the
// bounded non-empty allowlist (1..16 entries).
func validateOutboxTarget(inbox string, allowlist []string) bool {
	trimmed := strings.TrimSpace(inbox)
	inAllowlist := assistantail.OutboxInboxAllowed(inbox, allowlist)
	return assistantail.OutboxTargetAdmitted(
		trimmed != "",
		trimmed == inbox,
		assistantail.OutboxInboxIdentOk(inbox),
		inAllowlist,
		len(allowlist),
	)
}

// outboxOriginInbox extracts an explicit repo/origin inbox name when a schedule's
// event_source references an ailang-messages inbox (e.g. "ailang-messages:ohmyailang"
// or "messages:ohmyailang" or "inbox:ohmyailang").
func outboxOriginInbox(spec approval.ScheduleSpec) string {
	src := strings.TrimSpace(spec.EventSource)
	for _, prefix := range []string{"ailang-messages:", "messages:", "inbox:"} {
		if strings.HasPrefix(src, prefix) {
			cand := strings.TrimSpace(strings.TrimPrefix(src, prefix))
			if isValidOutboxInbox(cand) {
				return cand
			}
		}
	}
	return ""
}

func stripSummaryBullet(line string) string {
	t := strings.TrimSpace(line)
	if strings.HasPrefix(t, "- ") || strings.HasPrefix(t, "* ") {
		return strings.TrimSpace(t[2:])
	}
	return t
}

func parseBracketTagInbox(line, prefix string) (inbox, rest string, ok bool) {
	s := stripSummaryBullet(line)
	if !strings.HasPrefix(s, prefix) {
		return "", "", false
	}
	after := s[len(prefix):]
	closeIdx := strings.IndexByte(after, ']')
	if closeIdx <= 0 {
		return "", "", false
	}
	inbox = strings.TrimSpace(after[:closeIdx])
	if !isValidOutboxInbox(inbox) {
		return "", "", false
	}
	rest = strings.TrimSpace(after[closeIdx+1:])
	return inbox, rest, true
}

func redactOutboxText(text string, extraSecrets ...[]byte) string {
	out := strings.ToValidUTF8(text, "")
	for _, sec := range extraSecrets {
		if len(sec) >= 6 {
			out = strings.ReplaceAll(out, string(sec), "[REDACTED]")
		}
	}
	out = outboxPEMRe.ReplaceAllString(out, "[REDACTED_PRIVATE_KEY]")
	out = outboxGitHubTokRe.ReplaceAllString(out, "[REDACTED]")
	out = outboxOpenAIKeyRe.ReplaceAllString(out, "[REDACTED]")
	out = outboxGoogleKeyRe.ReplaceAllString(out, "[REDACTED]")
	out = outboxAWSKeyRe.ReplaceAllString(out, "[REDACTED]")
	out = outboxSlackOpsRe.ReplaceAllString(out, "[REDACTED]")
	out = outboxBearerRe.ReplaceAllString(out, "${1}[REDACTED]")
	out = outboxAssignSecret.ReplaceAllString(out, "${1}${2}[REDACTED]")
	var b strings.Builder
	b.Grow(len(out))
	for _, r := range out {
		if r == 0 || (r < 0x20 && r != '\n' && r != '\t') || r == 0x7f {
			continue
		}
		b.WriteRune(r)
	}
	return strings.TrimSpace(b.String())
}

func sanitizeOutboxTitle(title string) string {
	var b strings.Builder
	b.Grow(len(title))
	for _, r := range strings.ToValidUTF8(title, "") {
		if unicode.IsControl(r) {
			b.WriteByte(' ')
			continue
		}
		b.WriteRune(r)
	}
	clean := strings.Join(strings.Fields(b.String()), " ")
	return truncateUTF8Runes(clean, outboxMaxTitleLen, "")
}

func truncateUTF8Runes(s string, maxRunes int, suffix string) string {
	if maxRunes <= 0 || utf8.RuneCountInString(s) <= maxRunes {
		return s
	}
	suffixRunes := utf8.RuneCountInString(suffix)
	keep := maxRunes - suffixRunes
	if keep <= 0 {
		keep = maxRunes
		suffix = ""
	}
	count := 0
	for idx := range s {
		if count == keep {
			return strings.TrimRight(s[:idx], " \t\n") + suffix
		}
		count++
	}
	return s
}

func boundOutboxBody(body string) string {
	return truncateUTF8Runes(body, outboxMaxBodyLen, "\n...(truncated)")
}

type outboxBucket struct {
	inbox string
	kinds []string
	lines []string
}

func (b *outboxBucket) addKind(kind string) {
	for _, existing := range b.kinds {
		if existing == kind {
			return
		}
	}
	b.kinds = append(b.kinds, kind)
}

func (b *outboxBucket) addLine(line string) {
	line = strings.TrimSpace(line)
	if line == "" {
		return
	}
	for _, existing := range b.lines {
		if existing == line {
			return
		}
	}
	b.lines = append(b.lines, line)
}

// extractOutboxMessages extracts policy-governed outbound messages from an
// episode's summary, delivery note, and structured .world-outbox.jsonl messages,
// enforcing spec.OutboxInboxes allowlisting via Z3-verified AILANG laws, secret
// redaction, and length/count bounds.
func extractOutboxMessages(spec approval.ScheduleSpec, input settlementOutboxInput, extraSecrets ...[]byte) []outboxMessage {
	if !assistantail.OutboxAllowlistCountOk(len(spec.OutboxInboxes)) {
		return nil
	}

	feedbackInbox := strings.TrimSpace(spec.FeedbackInbox)
	if feedbackInbox == "" && validateOutboxTarget("user", spec.OutboxInboxes) {
		feedbackInbox = "user"
	}

	// Collect unique non-empty lines from SummaryMD and DeliveryNote in order.
	var rawLines []string
	seenLines := map[string]struct{}{}
	addSource := func(src string) {
		if strings.TrimSpace(src) == "" {
			return
		}
		for _, line := range strings.Split(strings.ReplaceAll(src, "\r\n", "\n"), "\n") {
			trimmed := strings.TrimSpace(line)
			if trimmed == "" {
				continue
			}
			if _, dup := seenLines[trimmed]; dup {
				continue
			}
			seenLines[trimmed] = struct{}{}
			rawLines = append(rawLines, trimmed)
		}
	}
	addSource(input.SummaryMD)
	addSource(input.DeliveryNote)

	bucketOrder := []string{}
	buckets := map[string]*outboxBucket{}
	getBucket := func(inbox string) *outboxBucket {
		if b, ok := buckets[inbox]; ok {
			return b
		}
		b := &outboxBucket{inbox: inbox}
		buckets[inbox] = b
		bucketOrder = append(bucketOrder, inbox)
		return b
	}

	var notifyInboxes []string
	notifySeen := map[string]struct{}{}
	addNotify := func(inbox string) {
		inbox = strings.TrimSpace(inbox)
		if !isValidOutboxInbox(inbox) {
			return
		}
		if _, dup := notifySeen[inbox]; dup {
			return
		}
		notifySeen[inbox] = struct{}{}
		notifyInboxes = append(notifyInboxes, inbox)
	}

	var fixedLines []string
	processSignalLine := func(line string) {
		clean := stripSummaryBullet(line)
		sig := assistantail.ClassifySummarySignal(clean)
		switch sig {
		case "decision", "needs_design", "roadmap_gap", "question":
			if validateOutboxTarget(feedbackInbox, spec.OutboxInboxes) {
				b := getBucket(feedbackInbox)
				b.addKind("escalation")
				b.addLine(clean)
			}
		case "handoff":
			inbox, rest, ok := parseBracketTagInbox(clean, "[HANDOFF:")
			if ok && validateOutboxTarget(inbox, spec.OutboxInboxes) {
				b := getBucket(inbox)
				b.addKind("handoff")
				if rest != "" {
					b.addLine(rest)
				} else {
					b.addLine(clean)
				}
			}
		case "fixed":
			fixedLines = append(fixedLines, clean)
		}
	}

	for _, line := range rawLines {
		if inbox, rest, ok := parseBracketTagInbox(line, "[NOTIFY:"); ok {
			addNotify(inbox)
			if rest != "" {
				processSignalLine(rest)
			}
			continue
		}
		processSignalLine(line)
	}

	if len(fixedLines) > 0 {
		addNotify(input.OriginInbox)
		prURL := strings.TrimSpace(input.PRURL)
		for _, inbox := range notifyInboxes {
			if !validateOutboxTarget(inbox, spec.OutboxInboxes) {
				continue
			}
			b := getBucket(inbox)
			b.addKind("completion")
			prMentioned := false
			for _, fl := range fixedLines {
				b.addLine(fl)
				if prURL != "" && strings.Contains(fl, prURL) {
					prMentioned = true
				}
			}
			if prURL != "" && !prMentioned {
				b.addLine("PR: " + prURL)
			}
		}
	}

	from := "ailang-world:" + spec.ID
	ep := strings.TrimSpace(input.EpisodeID)
	msgs := make([]outboxMessage, 0, len(bucketOrder)+len(input.StructuredMessages))
	for _, inbox := range bucketOrder {
		b := buckets[inbox]
		if len(b.lines) == 0 {
			continue
		}
		rawBody := strings.Join(b.lines, "\n")
		redactedBody := redactOutboxText(rawBody, extraSecrets...)
		boundedBody := boundOutboxBody(redactedBody)
		if boundedBody == "" {
			continue
		}
		kindLabel := strings.Join(b.kinds, "+")
		if kindLabel == "" {
			kindLabel = "update"
		}
		rawTitle := fmt.Sprintf("[%s] %s", spec.ID, kindLabel)
		if ep != "" {
			rawTitle = fmt.Sprintf("[%s] %s (%s)", spec.ID, kindLabel, ep)
		}
		title := sanitizeOutboxTitle(redactOutboxText(rawTitle, extraSecrets...))
		msgs = append(msgs, outboxMessage{
			Inbox:      inbox,
			Title:      title,
			Body:       boundedBody,
			From:       from,
			ScheduleID: spec.ID,
			EpisodeID:  ep,
		})
	}

	// Process structured .world-outbox.jsonl messages (e.g. from Cloud Run
	// result.json.outbox_messages), gated by the Z3-verified allowlist and
	// batch bounds.
	emittedStructured := 0
	for _, sm := range input.StructuredMessages {
		if emittedStructured >= outboxMaxStructuredMessages {
			break
		}
		if !validateOutboxTarget(sm.Inbox, spec.OutboxInboxes) {
			continue
		}
		boundedBody := boundOutboxBody(redactOutboxText(sm.Body, extraSecrets...))
		rawTitle := strings.TrimSpace(sm.Title)
		if rawTitle == "" {
			if ep != "" {
				rawTitle = fmt.Sprintf("[%s] message (%s)", spec.ID, ep)
			} else {
				rawTitle = fmt.Sprintf("[%s] message", spec.ID)
			}
		}
		title := sanitizeOutboxTitle(redactOutboxText(rawTitle, extraSecrets...))
		if !assistantail.OutboxBatchAdmitted(
			emittedStructured,
			outboxMaxStructuredMessages,
			utf8.RuneCountInString(boundedBody),
			utf8.RuneCountInString(title),
		) {
			continue
		}
		msgs = append(msgs, outboxMessage{
			Inbox:      sm.Inbox,
			Title:      title,
			Body:       boundedBody,
			From:       from,
			ScheduleID: spec.ID,
			EpisodeID:  ep,
		})
		emittedStructured++
	}

	if len(msgs) == 0 {
		return nil
	}
	return msgs
}

func outboxDedupKey(msg outboxMessage) string {
	sum := sha256.Sum256([]byte(msg.Title + "\x00" + msg.Body))
	return msg.EpisodeID + "\x00" + msg.Inbox + "\x00" + hex.EncodeToString(sum[:8])
}

func (d *Daemon) outboxAlreadySent(msg outboxMessage) bool {
	if msg.EpisodeID == "" || msg.Inbox == "" {
		return false
	}
	d.outboxMu.Lock()
	defer d.outboxMu.Unlock()
	_, ok := d.outboxSent[outboxDedupKey(msg)]
	return ok
}

func (d *Daemon) markOutboxSent(msg outboxMessage) {
	if msg.EpisodeID == "" || msg.Inbox == "" {
		return
	}
	key := outboxDedupKey(msg)
	d.outboxMu.Lock()
	defer d.outboxMu.Unlock()
	if d.outboxSent == nil {
		d.outboxSent = make(map[string]struct{})
	}
	if _, exists := d.outboxSent[key]; exists {
		return
	}
	if len(d.outboxSentOrd) >= outboxMaxDedupEntries {
		evict := d.outboxSentOrd[0]
		d.outboxSentOrd = d.outboxSentOrd[1:]
		delete(d.outboxSent, evict)
	}
	d.outboxSent[key] = struct{}{}
	d.outboxSentOrd = append(d.outboxSentOrd, key)
}

func (d *Daemon) resolveOutboxMessagesConfig() (bin string, msgStore *connector.MessagesStore) {
	if d.connectors != nil {
		if cfg := d.connectors.ailangMessagesConfig(); cfg != nil {
			if isExecutableFile(cfg.MessagesBinary) {
				bin = strings.TrimSpace(cfg.MessagesBinary)
			}
			msgStore = cfg.MessagesStore
		}
	}
	if bin == "" && strings.TrimSpace(d.cfg.ConnectorsDir) != "" {
		cfgPath := filepath.Join(filepath.Clean(d.cfg.ConnectorsDir), "ailang-messages.json")
		if cfg, err := connector.LoadConfig(cfgPath, ""); err == nil && cfg != nil && cfg.Transport == connector.TransportAilangMessages {
			if isExecutableFile(cfg.MessagesBinary) {
				bin = strings.TrimSpace(cfg.MessagesBinary)
			}
			if msgStore == nil {
				msgStore = cfg.MessagesStore
			}
		}
	}
	if bin == "" {
		bin = d.resolveAilangOpsBin()
	}
	return bin, msgStore
}

func buildOutboxEnv(msgStore *connector.MessagesStore) []string {
	base := enrichedOpsEnv(os.Environ())
	if msgStore == nil || strings.TrimSpace(msgStore.Backend) == "" {
		return base
	}
	out := make([]string, 0, len(base)+2)
	for _, kv := range base {
		if strings.HasPrefix(kv, "AILANG_STORAGE_MESSAGING=") || strings.HasPrefix(kv, "AILANG_MESSAGES_PROJECT=") {
			continue
		}
		out = append(out, kv)
	}
	out = append(out, "AILANG_STORAGE_MESSAGING="+strings.TrimSpace(msgStore.Backend))
	if proj := strings.TrimSpace(msgStore.Project); proj != "" {
		out = append(out, "AILANG_MESSAGES_PROJECT="+proj)
	}
	return out
}

func (d *Daemon) defaultOutboxSend(ctx context.Context, msg outboxMessage) error {
	if !isValidOutboxInbox(msg.Inbox) {
		return fmt.Errorf("invalid target inbox %q", msg.Inbox)
	}
	bin, msgStore := d.resolveOutboxMessagesConfig()
	if bin == "" {
		return errors.New("ailang-messages binary not configured")
	}
	env := buildOutboxEnv(msgStore)
	_, stderr, err := toolprobe.OutputEnvBoundedTimeout(
		ctx,
		outboxSendTimeout,
		bin,
		"",
		env,
		outboxMaxStdoutBytes,
		outboxMaxStderrBytes,
		"messages", "send", msg.Inbox, msg.Body, "--title", msg.Title, "--from", msg.From,
	)
	if err != nil {
		detail := strings.TrimSpace(string(stderr))
		if detail != "" {
			return fmt.Errorf("messages send %s: %w (%s)", msg.Inbox, err, detail)
		}
		return fmt.Errorf("messages send %s: %w", msg.Inbox, err)
	}
	return nil
}

// emitSettlementOutbox extracts and sends bounded, allowlist-governed outbound
// ailang-messages for a finished scheduled episode. Errors are logged to d.errLog
// and never fail episode settlement.
func (d *Daemon) emitSettlementOutbox(ctx context.Context, rec schedule.ScheduleRecord, input settlementOutboxInput) {
	if d == nil || len(rec.Spec.OutboxInboxes) == 0 {
		return
	}
	msgs := extractOutboxMessages(rec.Spec, input, d.peekCloudHMACKey())
	if len(msgs) == 0 {
		return
	}
	sender := d.outboxSender
	if sender == nil {
		sender = d.defaultOutboxSend
	}
	for _, msg := range msgs {
		if d.outboxAlreadySent(msg) {
			continue
		}
		if err := sender(ctx, msg); err != nil {
			if d.errLog != nil {
				fmt.Fprintf(d.errLog, "ailang-worldd: settlement outbox %s -> %s (%s) failed: %v\n",
					rec.Spec.ID, msg.Inbox, msg.EpisodeID, err)
			}
			continue
		}
		d.markOutboxSent(msg)
	}
}
