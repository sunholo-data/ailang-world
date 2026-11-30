package broker

import (
	"errors"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/sunholo-data/ailang-world/host/sketchtest"
)

// Row 275 S4 (coding-standards S3, D-WORLD-127): the broker's approval decisions are bound to
// design_docs/sketches/approvallaw.ail by replaying the sketch's own rows through the Go. Each
// mirror turns a row's abstract facts into the real inputs (a DecisionFacts, a finish scope and
// prompt, a publisher's output and error) and reads the real verdict back. The sketch's other
// laws are mirrored in host/approval.

func approvalLawRows(t *testing.T, names ...string) map[string][]sketchtest.Row {
	return sketchtest.Pick(t, sketchtest.Load(t, sketchPath("approvallaw.ail"), "sketches/approvallaw"), names...)
}

// decisionFacts builds the DecisionFacts a subjectStep/decisionStep row describes. reserved
// picks a publish-shaped scope (D5) or an ordinary one.
func decisionFacts(tb testing.TB, a []any) DecisionFacts {
	scope := "Human.Approve:demo"
	if sketchtest.Bool(tb, a, 7) {
		scope = "registry:https://registry.example.com/v/n@1.0.0"
	}
	return DecisionFacts{
		Ref:       "sha256:" + strings.Repeat("a", 64),
		RefOK:     sketchtest.Bool(tb, a, 0),
		RequestOK: sketchtest.Bool(tb, a, 1),
		OnChain:   sketchtest.Bool(tb, a, 2),
		Discovery: Discovery{
			Complete:    sketchtest.Bool(tb, a, 3),
			Undecodable: int(sketchtest.Int(tb, a, 4)),
			Carrying:    int(sketchtest.Int(tb, a, 5)),
		},
		PacketCode:     int(sketchtest.Int(tb, a, 6)),
		PacketSentence: "the packet is refused",
		Scope:          scope,
		Decided:        sketchtest.Bool(tb, a, 8),
		DecidedVerb:    "approve",
		DecidedBy:      "operator",
		Now:            sketchtest.Int(tb, a, 9),
		Deadline:       sketchtest.Int(tb, a, 10),
		Packet:         [32]byte{1},
		Request:        [32]byte{2},
		PostedPacket:   [32]byte{1},
		PostedRequest:  [32]byte{2},
	}
}

func lawStep(r LawRefusal) string {
	if r.Step == "" {
		return ""
	}
	return r.Step + ":" + strconv.Itoa(r.Status)
}

// finishConfirmCodes names FinishConfirmRefusal's sentences by their step (F1-F5).
var finishConfirmCodes = map[string]string{
	"": "",
	"the request's scope is not a finish approval":                                "F1",
	"the request outlives its approval scope, or the scope is over an hour ahead": "F2",
	"the title is not the one the scope approves":                                 "F3",
	"the body is not the one the scope approves":                                  "F4",
	"the prompt is not the terminal's rendering of what is approved":              "F5",
}

func TestApprovalLawBrokerSketchRows(t *testing.T) {
	laws := approvalLawRows(t, "decisionWindowMax", "subjectStep", "decisionStep", "finishConfirmRefusal", "publishOutcome")
	sketchtest.Replay(t, laws, map[string]sketchtest.Mirror{
		"decisionWindowMax": func(tb testing.TB, a []any) any {
			return DecisionWindowMax(sketchtest.Int(tb, a, 0), sketchtest.Int(tb, a, 1))
		},
		"subjectStep": func(tb testing.TB, a []any) any {
			return lawStep(SubjectRefusal(decisionFacts(tb, a)))
		},
		"decisionStep": func(tb testing.TB, a []any) any {
			f := decisionFacts(tb, a)
			if !sketchtest.Bool(tb, a, 11) {
				f.PostedPacket = [32]byte{9}
			}
			f.Verb = sketchtest.Str(tb, a, 12)
			f.Expiry = sketchtest.Int(tb, a, 13)
			return lawStep(DecisionRefusal(f))
		},
		"finishConfirmRefusal": func(tb testing.TB, a []any) any {
			scope := FinishApprovalScope{
				Repository: "sunholo-data/ailang-world", Remote: "origin", Head: "feat/x",
				SHA: strings.Repeat("c", 40), Base: "dev",
				TitleSHA256: sha256Hex([]byte("Title")), BodySHA256: sha256Hex([]byte("Body")),
				ExpiresAt: sketchtest.Int(tb, a, 2),
			}
			f := FinishConfirmFacts{
				Scope: FormatFinishApprovalScope(scope), Title: "Title", Body: "Body", Committer: "op",
				RequestExpires: sketchtest.Int(tb, a, 1), Now: sketchtest.Int(tb, a, 3),
			}
			if !sketchtest.Bool(tb, a, 0) {
				f.Scope = "github-issue:not-a-finish-scope"
			}
			if !sketchtest.Bool(tb, a, 4) {
				f.Title = "Another title"
			}
			if !sketchtest.Bool(tb, a, 5) {
				f.Body = "Another body"
			}
			f.Prompt = FinishPromptText(scope, f.Title, f.Body, f.Protected, f.Committer)
			if !sketchtest.Bool(tb, a, 6) {
				f.Prompt = "not the terminal's prompt"
			}
			sentence := FinishConfirmRefusal(f)
			code, ok := finishConfirmCodes[sentence]
			if !ok {
				tb.Fatalf("FinishConfirmRefusal returned an unnamed sentence %q", sentence)
			}
			return code
		},
		"publishOutcome": func(tb testing.TB, a []any) any {
			id := PublishIdentity{Vendor: "sunholo", Name: "demo", Version: "1.0.0"}
			var out strings.Builder
			var runErr error
			if sketchtest.Bool(tb, a, 3) {
				runErr = errors.New("exit status 1")
			}
			if sketchtest.Bool(tb, a, 0) {
				runErr = &HandlerTimeoutError{Timeout: time.Minute}
			}
			if sketchtest.Bool(tb, a, 1) {
				out.WriteString("upload failed: connection reset\n")
			}
			if sketchtest.Bool(tb, a, 2) {
				out.WriteString("publish blocked: version exists\n")
			}
			if sketchtest.Bool(tb, a, 4) {
				out.WriteString("Published sunholo/demo@1.0.0\n")
			}
			return classifyPublisherResult(out.String(), runErr, id)
		},
	}, 40)
}

// TestPublishOutcomeEveryPreDispatchMarker: the sketch's preDispatchMarker fact stands for any
// one of the five markers the publisher prints before its POST; each one alone is a definite
// failure before dispatch, exactly as the law's row with only that fact set.
func TestPublishOutcomeEveryPreDispatchMarker(t *testing.T) {
	id := PublishIdentity{Vendor: "sunholo", Name: "demo", Version: "1.0.0"}
	for _, marker := range []string{
		"publish blocked: ", "asset validation failed: ", "no ailang.toml found",
		"failed to create package tarball", "smoke runner failed",
	} {
		if got := classifyPublisherResult(marker+"x\nPublished sunholo/demo@1.0.0\n", nil, id); got != PublishStatusFailedBeforeDispatch {
			t.Errorf("marker %q: %s, want %s", marker, got, PublishStatusFailedBeforeDispatch)
		}
	}
}

// TestDecisionLawReservedScopes: the sketch's reserved fact stands for ReservedApprovalScope;
// each owner's canonical and near-miss shapes are reserved, an ordinary scope is not.
func TestDecisionLawReservedScopes(t *testing.T) {
	finish := FormatFinishApprovalScope(FinishApprovalScope{
		Repository: "o/r", Remote: "origin", Head: "h", SHA: strings.Repeat("c", 40), Base: "dev",
		TitleSHA256: sha256Hex([]byte("t")), BodySHA256: sha256Hex([]byte("b")), ExpiresAt: 10,
	})
	for _, c := range []struct {
		scope, owner string
	}{
		{"registry:https://registry.example.com/v/n@1.0.0", "publish"},
		{"x?effect=" + EffectRegistryPublish, "publish"},
		{finish, "finish"},
		{"github-pr:o/r#near-miss", "finish"},
		{"Human.Approve:demo", ""},
	} {
		owner, reserved := ReservedApprovalScope(c.scope)
		if owner != c.owner || reserved != (c.owner != "") {
			t.Errorf("ReservedApprovalScope(%q) = %q, %v; want %q", c.scope, owner, reserved, c.owner)
		}
	}
}

// publishScopeRow builds the raw scope a publishScopeRefusal row describes, starting from a
// canonical scope. The term-level defects all go into the same term (the tarball term), because
// the parser stops at the first defective term and, within a term, checks the assignment, then
// the key, then the value; the law's facts describe that first defective term.
func publishScopeRow(tb testing.TB, a []any) string {
	head := "registry:https://registry.example.com/sunholo/demo@1.0.0"
	if !sketchtest.Bool(tb, a, 6) {
		head = ""
	}
	terms := []string{
		"effect=" + EffectRegistryPublish, "manifest=sha256:m", "tarball=t", "content=c",
		"interface=i", "expires=10",
	}
	if !sketchtest.Bool(tb, a, 4) {
		terms[2] = "tarball="
	}
	if !sketchtest.Bool(tb, a, 3) {
		terms[2] = strings.Replace(terms[2], "tarball", "content", 1)
	}
	if !sketchtest.Bool(tb, a, 2) {
		terms[2] += "=x"
	}
	if !sketchtest.Bool(tb, a, 5) {
		terms[5] = "expires=ten"
	}
	switch n := int(sketchtest.Int(tb, a, 1)); {
	case n < len(terms):
		terms = terms[:n]
	default:
		for len(terms) < n {
			terms = append(terms, "extra=x")
		}
	}
	scope := head + strings.Join(terms, "&")
	switch marks := sketchtest.Int(tb, a, 0); marks {
	case 0:
	case 1:
		scope = head + "#" + strings.Join(terms, "&")
	default:
		scope = head + "#" + strings.Join(terms, "&") + strings.Repeat("#", int(marks-1))
	}
	return scope
}

// publishScopeCodes names ParsePublishApprovalScope's refusals by the sketch's codes.
var publishScopeCodes = []struct{ fragment, code string }{
	{"carries no", "no-mark"}, {"more than one", "two-marks"}, {"terms, want exactly", "term-count"},
	{"is not exactly one", "assignment"}, {"the term order is frozen", "term-order"},
	{"is empty", "empty-value"}, {"is not a decimal logical time", "expiry"},
	{"has an empty publish grammar", "empty-head"},
}

func TestPublishScopeSketchRows(t *testing.T) {
	laws := approvalLawRows(t, "publishScopeRefusal")
	sketchtest.Replay(t, laws, map[string]sketchtest.Mirror{
		"publishScopeRefusal": func(tb testing.TB, a []any) any {
			raw := publishScopeRow(tb, a)
			scope, err := ParsePublishApprovalScope(raw)
			if err == nil {
				if got := FormatPublishApprovalScope(scope); got != raw {
					tb.Fatalf("round trip: %q formats as %q", raw, got)
				}
				return ""
			}
			if !errors.Is(err, ErrPublishApprovalMalformed) {
				tb.Fatalf("ParsePublishApprovalScope(%q): %v is not ErrPublishApprovalMalformed", raw, err)
			}
			for _, c := range publishScopeCodes {
				if strings.Contains(err.Error(), c.fragment) {
					return c.code
				}
			}
			tb.Fatalf("ParsePublishApprovalScope(%q) returned an unnamed refusal: %v", raw, err)
			return nil
		},
	}, 10)
}
