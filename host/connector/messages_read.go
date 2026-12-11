package connector

import (
	"encoding/json"
	"errors"
)

// MessageNotInGrantedInbox is the read refusal for a row outside the effective inbox.
var MessageNotInGrantedInbox = errors.New("message not in granted inbox")

type messageOutputRow map[string]json.RawMessage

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
