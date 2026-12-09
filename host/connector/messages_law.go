package connector

import (
	"strings"
	"unicode/utf8"
)

// These laws mirror design_docs/sketches/messagesauthority.ail.
const (
	messagesRead = iota
	messagesDraft
	messagesRefuse
)

func ToolClass(tool string) int {
	switch tool {
	case "list_inboxes", "list_messages", "read_message":
		return messagesRead
	case "send_message":
		return messagesDraft
	default:
		return messagesRefuse
	}
}

func ModeAdmitted(tool, mode string) bool {
	class := ToolClass(tool)
	return (class == messagesRead && mode == ModeRead) || (class == messagesDraft && mode == ModeDraft)
}

func DraftArgAllowed(key string) bool {
	return key == "inbox" || key == "message" || key == "title" || key == "correlation"
}

func DraftSizeOk(bodyBytes, titleBytes int) bool {
	return bodyBytes >= 1 && bodyBytes <= 16384 && titleBytes >= 0 && titleBytes <= 200
}

func CorrelationOk(c string) bool {
	return utf8.RuneCountInString(c) <= 128 && !strings.HasPrefix(c, "-") && !strings.ContainsAny(c, " ,")
}

func SenderStamp(episode string) string {
	return "world:" + episode
}
