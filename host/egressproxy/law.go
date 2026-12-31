package egressproxy

import (
	"strings"
	"unicode/utf8"
)

// Pure mirrors of the Z3-verified laws in design_docs/sketches/egressproxy.ail.
// Every function in this file is bound 1:1 by TestEgressProxyLawDrift and
// design_docs/semantic-laws.json (coding-standards S3, D-WORLD-127).

// EgressEffectAllowed mirrors sketches/egressproxy.egressEffectAllowed (D-PROXY-3 = A).
func EgressEffectAllowed(effect string) bool {
	return effect == "Net.Proxy"
}

// EgressHandleNameOk mirrors sketches/egressproxy.egressHandleNameOk (D-PROXY-1 = A).
func EgressHandleNameOk(name string) bool {
	n := utf8.RuneCountInString(name)
	return n >= 1 && n <= 64 &&
		!strings.HasPrefix(name, "-") &&
		!strings.HasPrefix(name, ".") &&
		!strings.HasSuffix(name, ".") &&
		!strings.Contains(name, " ") &&
		!strings.Contains(name, "/") &&
		!strings.Contains(name, ":") &&
		!strings.Contains(name, "*") &&
		!strings.Contains(name, "..")
}

// EgressHostOk mirrors sketches/egressproxy.egressHostOk.
func EgressHostOk(host string) bool {
	n := utf8.RuneCountInString(host)
	return n >= 1 && n <= 253 &&
		!strings.HasPrefix(host, ".") &&
		!strings.HasSuffix(host, ".") &&
		!strings.Contains(host, "..") &&
		!strings.Contains(host, "*") &&
		!strings.Contains(host, " ") &&
		!strings.Contains(host, "/") &&
		!strings.Contains(host, "?") &&
		!strings.Contains(host, "#") &&
		!strings.Contains(host, "@") &&
		!strings.Contains(host, ":") &&
		host != "localhost" &&
		!strings.HasSuffix(host, ".localhost") &&
		host != "127.0.0.1" &&
		host != "0.0.0.0" &&
		host != "169.254.169.254" &&
		host != "metadata.google.internal"
}

// EgressMethodAllowed mirrors sketches/egressproxy.egressMethodAllowed (D-PROXY-2 = A).
func EgressMethodAllowed(method string) bool {
	switch method {
	case "GET", "HEAD", "POST", "PUT", "PATCH", "DELETE", "OPTIONS":
		return true
	default:
		return false
	}
}

// EgressPathSafe mirrors sketches/egressproxy.egressPathSafe.
func EgressPathSafe(path string) bool {
	n := utf8.RuneCountInString(path)
	return n >= 1 && n <= 2048 &&
		strings.HasPrefix(path, "/") &&
		!strings.Contains(path, "/../") &&
		!strings.HasSuffix(path, "/..") &&
		!strings.Contains(path, "/./") &&
		!strings.HasSuffix(path, "/.") &&
		!strings.Contains(path, "\\") &&
		!strings.Contains(path, " ")
}

// EgressPathMatchesPrefix mirrors sketches/egressproxy.egressPathMatchesPrefix.
func EgressPathMatchesPrefix(path, prefix string) bool {
	if !EgressPathSafe(path) || !EgressPathSafe(prefix) {
		return false
	}
	if prefix == "/" {
		return true
	}
	if strings.HasSuffix(prefix, "/") {
		return strings.HasPrefix(path, prefix)
	}
	return path == prefix || (strings.HasPrefix(path, prefix) && len(path) > len(prefix) && path[len(prefix)] == '/')
}

// EgressHeaderNameSafe mirrors sketches/egressproxy.egressHeaderNameSafe.
func EgressHeaderNameSafe(name string) bool {
	n := utf8.RuneCountInString(name)
	return n >= 1 && n <= 64 &&
		!strings.Contains(name, " ") &&
		!strings.Contains(name, ":") &&
		name != "Host" &&
		name != "Connection" &&
		name != "Transfer-Encoding" &&
		name != "Content-Length" &&
		name != "Proxy-Authorization" &&
		name != "X-World-Secret" &&
		name != "X-World-Proxy-Token"
}

// EgressStatusIsRedirect mirrors sketches/egressproxy.egressStatusIsRedirect (D-PROXY-4 = A).
func EgressStatusIsRedirect(statusCode int) bool {
	return statusCode >= 300 && statusCode <= 399
}

// EgressBudgetNext mirrors sketches/egressproxy.egressBudgetNext.
func EgressBudgetNext(remaining int) int {
	return remaining - 1
}

// EgressRequestRefusal mirrors sketches/egressproxy.egressRequestRefusal.
func EgressRequestRefusal(
	sessionOk bool,
	methodAllowed bool,
	hostValid bool,
	pathSafe bool,
	hostAllowed bool,
	pathAllowed bool,
	handlePresent bool,
	handleGranted bool,
	handleBoundToHost bool,
	budgetRemaining int,
	ipPublic bool,
) string {
	switch {
	case !sessionOk:
		return "unauthorized_session"
	case !methodAllowed:
		return "method_denied"
	case !hostValid:
		return "invalid_host"
	case !pathSafe:
		return "invalid_path"
	case !hostAllowed:
		return "host_denied"
	case !pathAllowed:
		return "path_denied"
	case !handlePresent:
		return "handle_missing"
	case !handleGranted:
		return "handle_denied"
	case !handleBoundToHost:
		return "handle_host_mismatch"
	case budgetRemaining <= 0:
		return "budget_exhausted"
	case !ipPublic:
		return "ssrf_blocked"
	default:
		return "allow"
	}
}

// EgressProviderKindOk mirrors sketches/egressproxy.egressProviderKindOk (Row 294 M2).
func EgressProviderKindOk(kind string) bool {
	return kind == "file0600" || kind == "op"
}

// EgressOpRefOk mirrors sketches/egressproxy.egressOpRefOk (Row 294 M2).
func EgressOpRefOk(ref string) bool {
	n := utf8.RuneCountInString(ref)
	if n < 10 || n > 256 || !strings.HasPrefix(ref, "op://") {
		return false
	}
	rest := ref[len("op://"):]
	return !strings.HasSuffix(ref, "/") &&
		!strings.Contains(rest, "//") &&
		!strings.Contains(ref, "/../") &&
		!strings.HasSuffix(ref, "/..") &&
		!strings.Contains(ref, "/./") &&
		!strings.HasSuffix(ref, "/.") &&
		!strings.Contains(ref, `\`) &&
		!strings.Contains(ref, "\n") &&
		!strings.Contains(ref, "\r") &&
		!strings.Contains(ref, "\t") &&
		!strings.Contains(ref, "--")
}

// EgressOpAccountOk mirrors sketches/egressproxy.egressOpAccountOk (Row 294 M2).
func EgressOpAccountOk(account string) bool {
	return utf8.RuneCountInString(account) <= 128 &&
		!strings.HasPrefix(account, "-") &&
		!strings.Contains(account, " ") &&
		!strings.Contains(account, "\t") &&
		!strings.Contains(account, "\n") &&
		!strings.Contains(account, "\r")
}

// EgressBindingBudgetOk mirrors sketches/egressproxy.egressBindingBudgetOk (Row 294 M2).
func EgressBindingBudgetOk(budget int) bool {
	return budget >= 1 && budget <= 100000
}

// EgressBindingCountOk mirrors sketches/egressproxy.egressBindingCountOk (Row 294 M2).
func EgressBindingCountOk(n int) bool {
	return n >= 0 && n <= 16
}

// EgressBindingRefusal mirrors sketches/egressproxy.egressBindingRefusal (Row 294 M2).
func EgressBindingRefusal(
	effectOk bool,
	handleOk bool,
	hostsOk bool,
	methodsOk bool,
	pathsOk bool,
	headerNameOk bool,
	templateOk bool,
	budgetOk bool,
	providerBound bool,
	providerRefValid bool,
) string {
	switch {
	case !effectOk:
		return "effect_denied"
	case !handleOk:
		return "invalid_handle"
	case !hostsOk:
		return "invalid_hosts"
	case !methodsOk:
		return "invalid_methods"
	case !pathsOk:
		return "invalid_paths"
	case !headerNameOk:
		return "invalid_header_name"
	case !templateOk:
		return "invalid_header_template"
	case !budgetOk:
		return "invalid_budget"
	case !providerBound:
		return "handle_unbound"
	case !providerRefValid:
		return "invalid_provider_ref"
	default:
		return "allow"
	}
}

// EgressReplayModeOk mirrors sketches/egressproxy.egressReplayModeOk (Row 294 M3).
func EgressReplayModeOk(mode string) bool {
	return mode == "live" || mode == "replay"
}

// EgressReplayRecordEligible mirrors sketches/egressproxy.egressReplayRecordEligible (Row 294 M3).
func EgressReplayRecordEligible(
	schemaOk bool,
	effectOk bool,
	refusalEmpty bool,
	requestDigestOk bool,
	responseDigestOk bool,
	statusOk bool,
) bool {
	return schemaOk && effectOk && refusalEmpty && requestDigestOk && responseDigestOk && statusOk
}

// EgressReplayLookupRefusal mirrors sketches/egressproxy.egressReplayLookupRefusal (Row 294 M3).
func EgressReplayLookupRefusal(hasBucket bool, responseCount, nextIndex int) string {
	switch {
	case !hasBucket || responseCount <= 0:
		return "replay_fixture_miss"
	case responseCount == 1:
		return "allow"
	case nextIndex < 0 || nextIndex >= responseCount:
		return "replay_fixture_exhausted"
	default:
		return "allow"
	}
}

// EgressAuditRedactionBadge mirrors sketches/egressproxy.egressAuditRedactionBadge (Row 294 M3).
func EgressAuditRedactionBadge(redactionCount int) string {
	if redactionCount > 0 {
		return "redacted"
	}
	return "clean"
}

// EgressAuditSummaryRefusal mirrors sketches/egressproxy.egressAuditSummaryRefusal (Row 294 M3).
func EgressAuditSummaryRefusal(
	schemaOk bool,
	effectOk bool,
	handleOk bool,
	hostOk bool,
	methodOk bool,
	pathOk bool,
	statusOk bool,
	budgetOk bool,
	redactionOk bool,
) string {
	switch {
	case !schemaOk:
		return "invalid_schema"
	case !effectOk:
		return "effect_denied"
	case !handleOk:
		return "invalid_handle"
	case !hostOk:
		return "invalid_host"
	case !methodOk:
		return "method_denied"
	case !pathOk:
		return "invalid_path"
	case !statusOk:
		return "invalid_status"
	case !budgetOk:
		return "invalid_budget"
	case !redactionOk:
		return "invalid_redaction_count"
	default:
		return "allow"
	}
}
