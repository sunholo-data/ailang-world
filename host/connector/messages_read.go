package connector

import (
	"bytes"
	"encoding/json"
	"errors"
	"regexp"
	"strings"
)

// MessageNotInGrantedInbox is the read refusal for a row outside the effective inbox.
var MessageNotInGrantedInbox = errors.New("message not in granted inbox")

// MessageTooLarge is the read refusal for an authorized payload over the byte limit.
var MessageTooLarge = errors.New("message payload too large")

const maxMessagePayload = 64 << 10

var messagesAdvisoryPrefix = regexp.MustCompile(`^[0-9]{4}/[0-9]{2}/[0-9]{2} [0-9]{2}:[0-9]{2}:[0-9]{2} `)

func readMessageMiss(id, stdout string, err error) bool {
	var cli *messagesCLIError
	var exit interface{ ExitCode() int }
	if stdout != "" || !errors.As(err, &cli) || cli == nil || cli.hasStdout || cli.stderr == nil ||
		!errors.As(cli.cause, &exit) || exit.ExitCode() != 1 {
		return false
	}
	diagnostic, terminated := strings.CutSuffix(string(cli.stderr), "\n")
	if !terminated || strings.ContainsRune(diagnostic, '\r') || strings.TrimRight(diagnostic, " \t") != diagnostic {
		return false
	}
	lines := strings.Split(diagnostic, "\n")
	last := len(lines) - 1
	for _, line := range lines[:last] {
		if !messagesAdvisoryPrefix.MatchString(line) || strings.TrimRight(line, " \t") != line {
			return false
		}
	}
	line := lines[last]
	if len(id) < 36 {
		return line == "Error: no message found with prefix '"+id+"'" ||
			line == "Error: ambiguous prefix '"+id+"' matches multiple messages, use a longer prefix"
	}
	return line == "Error: message not found" ||
		line == "Error: inbox message not found: "+id
}

type messageOutputRow map[string]json.RawMessage

// UnmarshalJSON receives one syntax-checked value. Decode top-level keys before
// map insertion so even escaped duplicates are detected. A nil RawMessage
// marks a repeated key as present but undecodable. This preserves inbox
// checks before projection and leaves unprojected fields irrelevant.
func (row *messageOutputRow) UnmarshalJSON(data []byte) error {
	dec := json.NewDecoder(bytes.NewReader(data))
	if tok, err := dec.Token(); err != nil || tok != json.Delim('{') {
		return MessagesStoreUnavailable
	}
	fields := make(messageOutputRow)
	for dec.More() {
		tok, err := dec.Token()
		key, ok := tok.(string)
		if err != nil || !ok {
			return MessagesStoreUnavailable
		}
		var value json.RawMessage
		if err := dec.Decode(&value); err != nil {
			return err
		}
		if _, seen := fields[key]; seen {
			value = nil
		}
		fields[key] = value
	}
	*row = fields
	return nil
}

type untrustedMessageText struct {
	Text string `json:"untrusted_text"`
}

type messageOutput struct {
	ID               string                `json:"id"`
	ToInbox          string                `json:"to_inbox"`
	FromAgentClaimed string                `json:"from_agent_claimed"`
	Status           string                `json:"status"`
	CreatedAt        string                `json:"created_at"`
	CorrelationID    string                `json:"correlation_id"`
	MessageType      string                `json:"message_type"`
	Category         string                `json:"category"`
	PayloadBytes     int                   `json:"payload_bytes"`
	Title            untrustedMessageText  `json:"title"`
	Payload          *untrustedMessageText `json:"payload,omitempty"`
}

func (row messageOutputRow) inbox() string {
	var inbox string
	if json.Unmarshal(row["to_inbox"], &inbox) != nil {
		return ""
	}
	return inbox
}

func (row messageOutputRow) project(inbox string, includePayload bool, secrets []ResolvedSecret) (messageOutput, bool) {
	var out messageOutput
	var payload untrustedMessageText
	fields := [...]struct {
		key string
		dst *string
	}{
		{"id", &out.ID},
		{"from_agent", &out.FromAgentClaimed},
		{"status", &out.Status},
		{"created_at", &out.CreatedAt},
		{"correlation_id", &out.CorrelationID},
		{"message_type", &out.MessageType},
		{"category", &out.Category},
		{"title", &out.Title.Text},
		{"payload", &payload.Text},
	}
	for _, field := range fields {
		if raw, present := row[field.key]; present {
			var value *string
			if json.Unmarshal(raw, &value) != nil || value == nil {
				return messageOutput{}, false
			}
			*field.dst = *value
		}
	}
	out.PayloadBytes = len(payload.Text)
	out.ToInbox = Redact(inbox, secrets)
	for _, field := range fields {
		if includePayload || field.key != "payload" {
			*field.dst = Redact(*field.dst, secrets)
		}
	}
	if includePayload {
		out.Payload = &payload
	}
	return out, true
}

func readMessageOutput(raw, inbox string, secrets []ResolvedSecret) (string, error) {
	var row messageOutputRow
	if err := json.Unmarshal([]byte(raw), &row); err != nil || row == nil {
		return "", MessagesStoreUnavailable
	}
	toInbox := row.inbox()
	if !MessageInInbox(toInbox, inbox) {
		return "", MessageNotInGrantedInbox
	}
	out, ok := row.project(toInbox, true, secrets)
	if !ok {
		return "", MessagesStoreUnavailable
	}
	if out.PayloadBytes > maxMessagePayload {
		return "", MessageTooLarge
	}
	data, err := json.Marshal(out)
	return string(data), err
}

func listMessagesOutput(raw, inbox string, limit int, secrets []ResolvedSecret) (string, error) {
	var rows []json.RawMessage
	if err := json.Unmarshal([]byte(raw), &rows); err != nil {
		return "", MessagesStoreUnavailable
	}
	limit = ListLimit(limit)
	out := struct {
		Messages []messageOutput `json:"messages"`
		Dropped  int             `json:"dropped"`
	}{Messages: make([]messageOutput, 0, min(len(rows), limit))}
	for _, rawRow := range rows {
		var row messageOutputRow
		if json.Unmarshal(rawRow, &row) != nil {
			out.Dropped++
			continue
		}
		toInbox := row.inbox()
		if !MessageInInbox(toInbox, inbox) {
			out.Dropped++
			continue
		}
		if len(out.Messages) >= limit {
			continue
		}
		msg, ok := row.project(toInbox, false, secrets)
		if !ok {
			out.Dropped++
			continue
		}
		out.Messages = append(out.Messages, msg)
	}
	data, err := json.Marshal(out)
	return string(data), err
}
