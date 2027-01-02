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

// Draft states and mirrors of messagesauthority.ail (row 273 S4a).
const (
	DraftAbsent = iota
	DraftClaimed
	DraftSent
	DraftUncertain
	DraftReconciled
)

func ClaimStep(from, to int) bool {
	return from == DraftAbsent && to == DraftClaimed ||
		from == DraftClaimed && (to == DraftSent || to == DraftUncertain) ||
		from == DraftUncertain && to == DraftReconciled
}

func ClaimProofOK(to int, supplied, matchesNonce, elapsed bool) bool {
	if supplied {
		return (to == DraftSent || to == DraftUncertain) && matchesNonce
	}
	return to == DraftReconciled || to == DraftUncertain && elapsed
}

func DraftLive(now, expiresAt int64) bool { return now < expiresAt }

func OutcomeEvidenceOK(to int, rcZero, digestOK, hasReason bool) bool {
	if to == DraftSent {
		return rcZero && digestOK
	}
	return (to == DraftUncertain || to == DraftReconciled) && hasReason
}
