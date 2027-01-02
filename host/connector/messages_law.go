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

func InboxNameOk(s string) bool {
	length := utf8.RuneCountInString(s)
	return length >= 1 && length <= 128 && !strings.HasPrefix(s, "-") && !strings.ContainsAny(s, "*, ")
}

func InboxGranted(granted, requested string) bool {
	return InboxNameOk(requested) && granted == requested
}

func MessageInInbox(toInbox, granted string) bool {
	return InboxNameOk(granted) && toInbox == granted
}

func ReadArgAllowed(k string) bool {
	return k == "inbox" || k == "id" || k == "unread" || k == "limit"
}

func ListLimit(n int) int {
	if n < 1 {
		return 20
	}
	return min(n, 50)
}

func MessagesStoreOk(backend, project string) bool {
	if backend == "local" {
		return project == ""
	}
	if backend != "gcp" || len(project) < 6 || len(project) > 30 || project[0] < 'a' || project[0] > 'z' {
		return false
	}
	return strings.Trim(project, "abcdefghijklmnopqrstuvwxyz0123456789-") == "" && !strings.HasSuffix(project, "-")
}

func StoreSettingOk(tool string, configured bool) bool {
	return configured || ToolClass(tool) != messagesRead
}

// MessagesRefusal returns the code of the first failing fact, or zero to allow.
func MessagesRefusal(classOK, argsOK, inboxOK, granted, storeOK bool, budgetLeft int, sizeOK bool) int {
	switch {
	case !classOK:
		return 1
	case !argsOK:
		return 2
	case !inboxOK:
		return 3
	case !granted:
		return 4
	case !storeOK:
		return 5
	case budgetLeft <= 0:
		return 6
	case !sizeOK:
		return 7
	default:
		return 0
	}
}

// Send-claim lifecycle states mirrored from design_docs/sketches/messagesauthority.ail (S4a).
const (
	ClaimStateAbsent     = 0
	ClaimStateClaimed    = 1
	ClaimStateSent       = 2
	ClaimStateUncertain  = 3
	ClaimStateReconciled = 4
)

// ClaimStep mirrors claimStep in design_docs/sketches/messagesauthority.ail.
func ClaimStep(from, to int) bool {
	return (from == ClaimStateAbsent && to == ClaimStateClaimed) ||
		(from == ClaimStateClaimed && (to == ClaimStateSent || to == ClaimStateUncertain)) ||
		(from == ClaimStateUncertain && to == ClaimStateReconciled)
}

// ClaimOutcomeAllowed mirrors claimOutcomeAllowed in design_docs/sketches/messagesauthority.ail.
func ClaimOutcomeAllowed(from, to int, nonceMatches, pastDeadline bool) bool {
	if !ClaimStep(from, to) {
		return false
	}
	switch {
	case from == ClaimStateClaimed && to == ClaimStateSent:
		return nonceMatches
	case from == ClaimStateClaimed && to == ClaimStateUncertain:
		return nonceMatches || pastDeadline
	case from == ClaimStateUncertain && to == ClaimStateReconciled:
		return true
	default:
		return false
	}
}
