package connector

import (
	"encoding/json"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"testing"

	"github.com/sunholo-data/ailang-world/host/sketchtest"
)

func TestMessagesLawDrift(t *testing.T) {
	laws := sketchtest.Load(t, filepath.Join("..", "..", "design_docs", "sketches", "messagesauthority.ail"), "sketches/messagesauthority")
	const wantRows = 154
	count := sketchtest.Replay(t, laws, map[string]sketchtest.Mirror{
		"outcomeEvidenceOk": func(t testing.TB, a []any) any {
			return OutcomeEvidenceOK(int(sketchtest.Int(t, a, 0)), sketchtest.Bool(t, a, 1), sketchtest.Bool(t, a, 2), sketchtest.Bool(t, a, 3))
		},
		"claimStep": func(t testing.TB, a []any) any {
			return ClaimStep(int(sketchtest.Int(t, a, 0)), int(sketchtest.Int(t, a, 1)))
		},
		"claimProofOk": func(t testing.TB, a []any) any {
			return ClaimProofOK(int(sketchtest.Int(t, a, 0)), sketchtest.Bool(t, a, 1), sketchtest.Bool(t, a, 2), sketchtest.Bool(t, a, 3))
		},
		"draftLive": func(t testing.TB, a []any) any {
			return DraftLive(sketchtest.Int(t, a, 0), sketchtest.Int(t, a, 1))
		},
		"toolClass": func(t testing.TB, a []any) any { return int64(ToolClass(sketchtest.Str(t, a, 0))) },
		"modeAdmitted": func(t testing.TB, a []any) any {
			return ModeAdmitted(sketchtest.Str(t, a, 0), sketchtest.Str(t, a, 1))
		},
		"draftArgAllowed": func(t testing.TB, a []any) any { return DraftArgAllowed(sketchtest.Str(t, a, 0)) },
		"draftSizeOk": func(t testing.TB, a []any) any {
			return DraftSizeOk(int(sketchtest.Int(t, a, 0)), int(sketchtest.Int(t, a, 1)))
		},
		"correlationOk": func(t testing.TB, a []any) any { return CorrelationOk(sketchtest.Str(t, a, 0)) },
		"senderStamp":   func(t testing.TB, a []any) any { return SenderStamp(sketchtest.Str(t, a, 0)) },
		"inboxNameOk":   func(t testing.TB, a []any) any { return InboxNameOk(sketchtest.Str(t, a, 0)) },
		"inboxGranted": func(t testing.TB, a []any) any {
			return InboxGranted(sketchtest.Str(t, a, 0), sketchtest.Str(t, a, 1))
		},
		"messageInInbox": func(t testing.TB, a []any) any {
			return MessageInInbox(sketchtest.Str(t, a, 0), sketchtest.Str(t, a, 1))
		},
		"readArgAllowed": func(t testing.TB, a []any) any { return ReadArgAllowed(sketchtest.Str(t, a, 0)) },
		"listLimit":      func(t testing.TB, a []any) any { return int64(ListLimit(int(sketchtest.Int(t, a, 0)))) },
		"messagesStoreOk": func(t testing.TB, a []any) any {
			return MessagesStoreOk(sketchtest.Str(t, a, 0), sketchtest.Str(t, a, 1))
		},
		"storeSettingOk": func(t testing.TB, a []any) any {
			return StoreSettingOk(sketchtest.Str(t, a, 0), sketchtest.Bool(t, a, 1))
		},
		"messagesRefusal": func(t testing.TB, a []any) any {
			return int64(MessagesRefusal(sketchtest.Bool(t, a, 0), sketchtest.Bool(t, a, 1),
				sketchtest.Bool(t, a, 2), sketchtest.Bool(t, a, 3), sketchtest.Bool(t, a, 4), int(sketchtest.Int(t, a, 5)), sketchtest.Bool(t, a, 6)))
		},
	}, wantRows)
	if count != wantRows {
		t.Fatalf("parsed %d sketch rows, want exactly %d", count, wantRows)
	}
	t.Logf("replayed %d sketch rows over %d laws", count, len(laws))
}

func TestMessagesLawExportsMatchBinding(t *testing.T) {
	const source = "design_docs/sketches/messagesauthority.ail"
	sketch, err := os.ReadFile(filepath.Join("..", "..", source))
	if err != nil {
		t.Fatal(err)
	}
	// Replay only inventories functions with inline rows. Read declarations independently.
	declaration := regexp.MustCompile(`(?m)^[ \t]*export\s+(?:pure\s+)?func\s+([\p{L}_][\p{L}\p{Nd}_]*)\s*(?:\[[^\]]*\]\s*)?\(`)
	var exports []string
	for _, match := range declaration.FindAllStringSubmatch(string(sketch), -1) {
		exports = append(exports, match[1])
	}
	const wantExports = 18
	if len(exports) != wantExports {
		t.Errorf("%s declares %d exported functions, want %d: %v", source, len(exports), wantExports, exports)
	}
	slices.Sort(exports)
	for i := 1; i < len(exports); i++ {
		if exports[i] == exports[i-1] {
			t.Errorf("%s declares %q more than once", source, exports[i])
		}
	}

	inventory, err := os.ReadFile(filepath.Join("..", "..", "design_docs", "semantic-laws.json"))
	if err != nil {
		t.Fatal(err)
	}
	var manifest struct {
		Bindings []struct {
			Source string          `json:"source"`
			Laws   json.RawMessage `json:"laws"`
		} `json:"bindings"`
	}
	if err := json.Unmarshal(inventory, &manifest); err != nil {
		t.Fatalf("read law inventory: %v", err)
	}
	var laws []string
	bindings := 0
	for _, binding := range manifest.Bindings {
		if binding.Source != source {
			continue
		}
		bindings++
		if err := json.Unmarshal(binding.Laws, &laws); err != nil {
			t.Fatalf("decode explicit laws for %s: %v", source, err)
		}
	}
	if bindings != 1 {
		t.Fatalf("found %d law bindings for %s, want exactly one", bindings, source)
	}
	slices.Sort(laws)
	if !slices.Equal(exports, laws) {
		t.Errorf("%s exports %v, binding lists %v", source, exports, laws)
	}
}
