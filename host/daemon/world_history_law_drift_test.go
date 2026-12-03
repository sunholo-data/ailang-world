package daemon

import (
	"encoding/json"
	"os"
	"reflect"
	"regexp"
	"strings"
	"testing"
)

func TestWorldHistoryLawDrift(t *testing.T) {
	src, err := os.ReadFile("../../packages/se-tools/se_tools/world_history.ail")
	if err != nil {
		t.Fatal(err)
	}
	laws := map[string]struct {
		count int
		fn    any
	}{
		"exactlyOne": {3, historyExactlyOne}, "digitOrEnd": {4, historyDigitOrEnd},
		"rowOk": {11, historyRowOK}, "prOk": {5, historyPROK}, "pathOk": {9, historyPathOK},
		"sameRepo": {3, historySameRepo}, "resultCount": {5, historyCap}, "before": {5, historyBefore},
		"argKeyAllowed": {8, historyArgKeyOK}, "opAllowed": {3, historyOpOK},
		"episodeOk": {3, historyEpisodeOK}, "completeFileList": {3, historyCompleteList},
		"sourceRefusal": {8, historySourceRefusal}, "matchStatus": {5, historyMatchStatus},
	}
	sections := regexp.MustCompile(`(?m)^export func `).Split(string(src), -1)
	tuple := regexp.MustCompile(`"(?:[^"\\]|\\.)*"|[()]`)
	inline := regexp.MustCompile(`(?ms)^tests (\[.*?\])\s*\{`)
	seen := map[string]bool{}
	for _, section := range sections[1:] {
		name, _, _ := strings.Cut(section, "(")
		if name == "main" {
			continue // the pinned interpreter checks the exact main plan vectors
		}
		law, ok := laws[name]
		if !ok || seen[name] {
			t.Fatalf("unexpected or repeated history law %q", name)
		}
		seen[name] = true
		block := inline.FindStringSubmatch(section)
		if len(block) != 2 || !strings.Contains(section, "\nensures {") {
			t.Fatalf("%s: missing contract or inline vectors", name)
		}
		raw := tuple.ReplaceAllStringFunc(block[1], func(token string) string {
			switch token {
			case "(":
				return "["
			case ")":
				return "]"
			default:
				return token
			}
		})
		var vectors [][]json.RawMessage
		if err := json.Unmarshal([]byte(raw), &vectors); err != nil || len(vectors) != law.count {
			t.Fatalf("%s: found %d source vectors, want %d: %v", name, len(vectors), law.count, err)
		}
		for i, v := range vectors {
			fn := reflect.ValueOf(law.fn)
			if len(v) != 2 {
				t.Fatalf("%s vector %d: need input and expectation", name, i+1)
			}
			args := []json.RawMessage{v[0]}
			if fn.Type().NumIn() != 1 {
				if err := json.Unmarshal(v[0], &args); err != nil || len(args) != fn.Type().NumIn() {
					t.Fatalf("%s vector %d: bad tuple %s", name, i+1, v[0])
				}
			}
			var in []reflect.Value
			for i, raw := range args {
				slot := reflect.New(fn.Type().In(i))
				if err := json.Unmarshal(raw, slot.Interface()); err != nil {
					t.Fatalf("%s: argument %d: %v", name, i, err)
				}
				in = append(in, slot.Elem())
			}
			expected := reflect.New(fn.Type().Out(0))
			if err := json.Unmarshal(v[1], expected.Interface()); err != nil {
				t.Fatal(err)
			}
			if got := fn.Call(in)[0].Interface(); !reflect.DeepEqual(got, expected.Elem().Interface()) {
				t.Errorf("%s vector %d Go twin disagrees: got %v want %s", name, i+1, got, v[1])
			}
		}
	}
	if len(seen) != len(laws) {
		t.Fatalf("history law identity count: parsed %d, want %d", len(seen), len(laws))
	}
}
