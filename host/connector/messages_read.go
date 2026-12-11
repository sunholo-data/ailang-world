package connector

import (
	"encoding/json"
	"errors"
)

// MessageNotInGrantedInbox is the read refusal for a row outside the effective inbox.
var MessageNotInGrantedInbox = errors.New("message not in granted inbox")

type messageOutputRow map[string]json.RawMessage

type messageOutput struct {
	ID      string `json:"id"`
	ToInbox string `json:"to_inbox"`
}

func (row messageOutputRow) inbox() string {
	var inbox string
	if json.Unmarshal(row["to_inbox"], &inbox) != nil {
		return ""
	}
	return inbox
}

func (row messageOutputRow) project(inbox string, secrets []ResolvedSecret) (messageOutput, bool) {
	var id string
	if raw, present := row["id"]; present {
		var value *string
		if json.Unmarshal(raw, &value) != nil || value == nil {
			return messageOutput{}, false
		}
		id = *value
	}
	return messageOutput{ID: Redact(id, secrets), ToInbox: Redact(inbox, secrets)}, true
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
	out, ok := row.project(toInbox, secrets)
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
		msg, ok := row.project(toInbox, secrets)
		if !ok {
			out.Dropped++
			continue
		}
		out.Messages = append(out.Messages, msg)
	}
	data, err := json.Marshal(out)
	return string(data), err
}
