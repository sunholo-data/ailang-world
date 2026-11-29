package approval

import (
	"encoding/hex"
	"fmt"
	"time"
)

// Row 275 S1b (design_docs/planned/w-ailang-semantic-share.md D5): the one rendering of Admit's
// verdicts. The approve CLI (mint requests), the surface's approve model (mint requests) and the
// daemon's key confirmation (verb requests) used to render them three ways, with different
// digest handling; each now names its request's words and calls AdmissionRefusal.

// MintFix is the fix for a refused mint request: it is never re-admitted, so a new one is made.
const MintFix = "make a new request with episode start --request"

// VerbFix is the fix for a refused verb (finish) request.
const VerbFix = "run episode finish again for a new request"

// RefusalWords is what a refusal names about one stored request.
type RefusalWords struct {
	RequestID string
	// Used is what consumed the request, completing "request <id> …" (for example "was already
	// used at <t> by <who> (credential <c>)").
	Used string
	// UsedFix is the fix appended to the consumed refusal; "" when none applies (a confirmed verb
	// request needs nothing more).
	UsedFix string
	// Fix is appended to the expired and digest refusals.
	Fix string
}

// DigestColumn is a stored digest column as Admit reads it: 64 hex characters decoded, else the
// zero array, which no bytes hash to. A malformed digest is therefore refused as a digest
// mismatch, in Admit's order (a consumed or expired request is refused for that first).
func DigestColumn(column string) [32]byte {
	b, err := hex.DecodeString(column)
	if err != nil || len(b) != 32 {
		return [32]byte{}
	}
	return [32]byte(b)
}

// AdmissionRefusal is Admit(in) in the operator's words: "" when admitted.
func AdmissionRefusal(in AdmitInput, w RefusalWords) string {
	return VerdictRefusal(Admit(in), in, w)
}

// VerdictRefusal renders verdict v of a request with in's times; "" for Admitted. A verdict
// outside Admit's range is refused by name, never admitted.
func VerdictRefusal(v Verdict, in AdmitInput, w RefusalWords) string {
	switch v {
	case Admitted:
		return ""
	case RefuseConsumed:
		return "request " + w.RequestID + " " + w.Used + fixClause(w.UsedFix)
	case RefuseClockBehind:
		return fmt.Sprintf("the clock is behind request %s's creation time (%s); refusing", w.RequestID, rfc3339(in.CreatedAt))
	case RefuseExpired:
		return fmt.Sprintf("request %s expired at %s%s", w.RequestID, rfc3339(in.ExpiresAt), fixClause(w.Fix))
	case RefuseDigestMismatch:
		return "request " + w.RequestID + "'s stored bytes do not match its digest; refusing" + fixClause(w.Fix)
	}
	return fmt.Sprintf("request %s: unexpected admission verdict %s", w.RequestID, v)
}

// MintUsed is a consumed mint request's Used clause.
func MintUsed(consumedAt int64, approvedBy, credentialID string) string {
	return fmt.Sprintf("was already used at %s by %s (credential %s)", rfc3339(consumedAt), approvedBy, credentialID)
}

// NotCanonicalRefusal is the refusal of a stored mint request whose bytes do not decode.
func NotCanonicalRefusal(requestID string, err error) string {
	return fmt.Sprintf("request %s is not a canonical mint request (%v)%s", requestID, err, fixClause(MintFix))
}

func fixClause(fix string) string {
	if fix == "" {
		return ""
	}
	return "; fix: " + fix
}

func rfc3339(t int64) string { return time.Unix(t, 0).UTC().Format(time.RFC3339) }
