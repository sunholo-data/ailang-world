package approval

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"strings"
	"testing"
)

// TestAdmissionRefusalWords pins the one rendering of Admit's verdicts (row 275 S1b, D5): every
// verdict, in the mint words and the verb words, byte for byte.
func TestAdmissionRefusalWords(t *testing.T) {
	body := []byte("stored request bytes")
	digest := sha256.Sum256(body)
	const created, expires = 1800000000, 1800000600 // 2027-01-15T08:00:00Z, +10 min
	in := func(now int64, consumed bool, column string) AdmitInput {
		return AdmitInput{Now: now, CreatedAt: created, ExpiresAt: expires, Consumed: consumed,
			StoredDigest: DigestColumn(column), BytesDigest: digest}
	}
	good := hex.EncodeToString(digest[:])
	mint := RefusalWords{RequestID: "mr-1", Used: MintUsed(created+5, "ssh:mark", "c1"), UsedFix: MintFix, Fix: MintFix}
	verb := RefusalWords{RequestID: "vr-1", Used: "was already confirmed by ssh:mark", Fix: VerbFix}
	for name, tc := range map[string]struct {
		in   AdmitInput
		w    RefusalWords
		want string
	}{
		"mint admitted":       {in(created, false, good), mint, ""},
		"mint consumed":       {in(created+9, true, good), mint, "request mr-1 was already used at 2027-01-15T08:00:05Z by ssh:mark (credential c1); fix: make a new request with episode start --request"},
		"mint clock":          {in(created-1, false, good), mint, "the clock is behind request mr-1's creation time (2027-01-15T08:00:00Z); refusing"},
		"mint expired":        {in(expires, false, good), mint, "request mr-1 expired at 2027-01-15T08:10:00Z; fix: make a new request with episode start --request"},
		"mint digest":         {in(created, false, strings.Repeat("0", 64)), mint, "request mr-1's stored bytes do not match its digest; refusing; fix: make a new request with episode start --request"},
		"mint digest not hex": {in(created, false, "zz"), mint, "request mr-1's stored bytes do not match its digest; refusing; fix: make a new request with episode start --request"},
		"mint digest short":   {in(created, false, good[:62]), mint, "request mr-1's stored bytes do not match its digest; refusing; fix: make a new request with episode start --request"},
		// Admit's order: a consumed request with a malformed digest is refused as consumed.
		"mint consumed bad digest": {in(created, true, "zz"), mint, "request mr-1 was already used at 2027-01-15T08:00:05Z by ssh:mark (credential c1); fix: make a new request with episode start --request"},
		"verb admitted":            {in(created, false, good), verb, ""},
		"verb consumed":            {in(created, true, good), verb, "request vr-1 was already confirmed by ssh:mark"},
		"verb clock":               {in(created-1, false, good), verb, "the clock is behind request vr-1's creation time (2027-01-15T08:00:00Z); refusing"},
		"verb expired":             {in(expires+1, false, good), verb, "request vr-1 expired at 2027-01-15T08:10:00Z; fix: run episode finish again for a new request"},
		"verb digest":              {in(created, false, "zz"), verb, "request vr-1's stored bytes do not match its digest; refusing; fix: run episode finish again for a new request"},
	} {
		if got := AdmissionRefusal(tc.in, tc.w); got != tc.want {
			t.Errorf("%s:\n got %q\nwant %q", name, got, tc.want)
		}
	}
	// A verdict outside Admit's range (the zero Verdict included) is refused by name, never
	// admitted or passed off as another refusal.
	for _, v := range []Verdict{0, RefuseDigestMismatch + 1} {
		if got, want := VerdictRefusal(v, in(created, false, good), mint), "request mr-1: unexpected admission verdict "+v.String(); got != want {
			t.Errorf("VerdictRefusal(%d) = %q, want %q", int(v), got, want)
		}
	}
	if got, want := NotCanonicalRefusal("mr-1", errors.New("trailing bytes")),
		"request mr-1 is not a canonical mint request (trailing bytes); fix: make a new request with episode start --request"; got != want {
		t.Errorf("NotCanonicalRefusal = %q, want %q", got, want)
	}
}
