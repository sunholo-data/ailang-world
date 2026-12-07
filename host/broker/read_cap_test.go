package broker

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"testing"
	"unicode/utf8"
)

func TestReadCharacterCap(t *testing.T) {
	h, tool, _ := newFakeToolHandler(t, "readcap")
	setResponse := func(content string) []byte {
		t.Helper()
		raw, _ := json.Marshal(map[string]any{"ok": true, "content": content, "total_lines": 9999})
		if err := os.WriteFile(filepath.Join(tool.dir, "response"), raw, 0600); err != nil {
			t.Fatal(err)
		}
		return raw
	}
	read := func(payload string) map[string]json.RawMessage {
		t.Helper()
		raw, err := h.Execute(boundedTestContext(t), EffectRequest{Effect: EffectWorkspaceRead, Scope: WorkspaceScope}, []byte(payload))
		if err != nil {
			t.Fatal(err)
		}
		var got map[string]json.RawMessage
		if err := json.Unmarshal(raw, &got); err != nil {
			t.Fatal(err)
		}
		return got
	}
	// AC3: 102,000 characters, including non-ASCII characters whose byte count
	// is larger. Parse every advertised call and actually read that slice.
	line := strings.Repeat("é", 1019) + "\n"
	content := strings.Repeat(line, 100)
	setResponse(content)
	got := read(`{"op":"read","path":"fixture.txt"}`)
	var refused string
	_ = json.Unmarshal(got["refused"], &refused)
	if string(got["ok"]) != "false" || !strings.Contains(refused, "102000 characters over 100 lines; the cap is 40000\n  why:") {
		t.Fatal(refused)
	}
	t.Log(refused)
	re := regexp.MustCompile(`offset: ([0-9]+), limit: ([0-9]+)`)
	chunks := re.FindAllStringSubmatch(refused, -1)
	if len(chunks) != 3 {
		t.Fatalf("chunks: %s", refused)
	}
	covered := 0
	for _, c := range chunks {
		offset, _ := strconv.Atoi(c[1])
		limit, _ := strconv.Atoi(c[2])
		if offset != covered+1 || limit < 1 {
			t.Fatalf("gap/overlap: %s", refused)
		}
		piece := strings.Repeat(line, limit)
		if utf8.RuneCountInString(piece) > 40000 || (covered+limit < 100 && utf8.RuneCountInString(piece+line) <= 40000) {
			t.Fatal("non-maximal or oversized chunk")
		}
		setResponse(piece)
		if result := read(fmt.Sprintf(`{"op":"read","path":"fixture.txt","offset":%d,"limit":%d}`, offset, limit)); string(result["ok"]) != "true" {
			t.Fatalf("chunk refused: %s", result)
		}
		covered += limit
	}
	if covered != 100 {
		t.Fatal(covered)
	}
	setResponse("small\n" + strings.Repeat("x", 50000) + "\n")
	got = read(`{"op":"read","path":"huge","offset":41}`)
	_ = json.Unmarshal(got["refused"], &refused)
	if !strings.Contains(refused, "line 42 cannot be read whole yet") {
		t.Fatal(refused)
	}
	for _, tc := range []struct {
		size int
		ok   string
	}{{6000, "false"}, {4000, "true"}} {
		setResponse(strings.Repeat("x", tc.size))
		got = read(`{"op":"read","path":"explicit","max_chars":5000}`)
		if string(got["ok"]) != tc.ok {
			t.Fatal(got)
		}
		input, err := os.ReadFile(filepath.Join(tool.dir, "stdin"))
		if err != nil || strings.Contains(string(input), "max_chars") {
			t.Fatalf("forwarded cap: %s %v", input, err)
		}
	}
	before := tool.dispatches(t)
	if _, err := h.Execute(boundedTestContext(t), EffectRequest{Effect: EffectWorkspaceRead, Scope: WorkspaceScope}, []byte(`{"op":"read","path":"a","MAX_CHARS":5}`)); err == nil || tool.dispatches(t) != before {
		t.Fatal("alias admitted")
	}
	// AC5: all pre-existing fields and values, including their raw JSON, stay.
	original := setResponse(strings.Repeat("hello\n", 10))
	got = read(`{"op":"read","path":"small"}`)
	var want map[string]json.RawMessage
	_ = json.Unmarshal(original, &want)
	for k, v := range want {
		if string(got[k]) != string(v) {
			t.Fatalf("%s changed: %s != %s", k, got[k], v)
		}
	}
	// The refusal is a successful handler outcome, with one committed read.
	setResponse(content)
	recording := &publishRecordingStore{base: openTestStore(t)}
	session := newSession(recording, "cap-test", []Capability{{
		Effect: EffectWorkspaceRead, Scope: WorkspaceScope, ExpiresAt: 100, Budget: 1,
	}}, Registry{EffectWorkspaceRead: h}, Live, nil)
	result, ref, err := session.Invoke(boundedTestContext(t), EffectRequest{
		Effect: EffectWorkspaceRead, Scope: WorkspaceScope, Cost: 1, Now: 1,
	}, []byte(`{"op":"read","path":"fixture.txt"}`))
	if err != nil || ref.IsZero() || !strings.Contains(string(result), "refused:") {
		t.Fatalf("%s %s %v", result, ref, err)
	}
	receipt := effectReceipt(t, recording, 0)
	if receipt.EffectOutcome == nil || receipt.EffectOutcome.Status != "succeeded" {
		t.Fatalf("refusal not recorded: %+v", receipt)
	}
	if _, _, err := session.Invoke(boundedTestContext(t), EffectRequest{
		Effect: EffectWorkspaceRead, Scope: WorkspaceScope, Cost: 1, Now: 1,
	}, []byte(`{"op":"read","path":"fixture.txt"}`)); err == nil {
		t.Fatal("read did not spend its budget")
	}
}

func TestWorkspaceReadRangedAndTruncate(t *testing.T) {
	h, tool, _ := newFakeToolHandler(t, "readcap")
	setResponse := func(content string) {
		t.Helper()
		raw, _ := json.Marshal(map[string]any{"ok": true, "content": content})
		if err := os.WriteFile(filepath.Join(tool.dir, "response"), raw, 0600); err != nil {
			t.Fatal(err)
		}
	}
	read := func(payload string) map[string]json.RawMessage {
		t.Helper()
		raw, err := h.Execute(boundedTestContext(t), EffectRequest{Effect: EffectWorkspaceRead, Scope: WorkspaceScope}, []byte(payload))
		if err != nil {
			t.Fatalf("payload %s: %v", payload, err)
		}
		var got map[string]json.RawMessage
		if err := json.Unmarshal(raw, &got); err != nil {
			t.Fatal(err)
		}
		return got
	}

	// Build a 100-line file > 40,000 runes (each line is 1000 runes including \n).
	var b strings.Builder
	for i := 1; i <= 100; i++ {
		prefix := fmt.Sprintf("L%03d:", i)
		b.WriteString(prefix)
		b.WriteString(strings.Repeat("é", 1000-len(prefix)-1))
		b.WriteByte('\n')
	}
	bigContent := b.String()
	setResponse(bigContent)

	// Without slicing or allow_truncate, still refuses identically to before.
	got := read(`{"op":"read","path":"big.txt"}`)
	if string(got["ok"]) != "false" {
		t.Fatalf("expected refusal for unsliced big file, got %v", got)
	}

	// Slicing BEFORE max_chars succeeds and returns exact metadata.
	got = read(`{"op":"read","path":"big.txt","offset_line":2,"limit_lines":3}`)
	if string(got["ok"]) != "true" {
		t.Fatalf("ranged read failed: %v", got)
	}
	var content string
	_ = json.Unmarshal(got["content"], &content)
	if !strings.HasPrefix(content, "L002:") || !strings.Contains(content, "L003:") || !strings.Contains(content, "L004:") || strings.Contains(content, "L005:") {
		t.Fatalf("unexpected sliced content prefix/range")
	}
	if string(got["start_line"]) != "2" || string(got["end_line"]) != "4" ||
		string(got["total_lines"]) != "100" || string(got["total_chars"]) != "100000" ||
		string(got["truncated"]) != "false" {
		t.Fatalf("unexpected slice metadata: start=%s end=%s total_lines=%s total_chars=%s truncated=%s",
			got["start_line"], got["end_line"], got["total_lines"], got["total_chars"], got["truncated"])
	}
	// Verify offset_line / limit_lines / allow_truncate are stripped before policy-tool.
	stdinBytes, err := os.ReadFile(filepath.Join(tool.dir, "stdin"))
	if err != nil {
		t.Fatal(err)
	}
	for _, k := range []string{"offset_line", "limit_lines", "allow_truncate"} {
		if strings.Contains(string(stdinBytes), k) {
			t.Fatalf("forwarded %q to policy-tool: %s", k, stdinBytes)
		}
	}

	// limit_lines: 0 means all remaining lines from offset_line to EOF.
	got = read(`{"op":"read","path":"big.txt","offset_line":99,"limit_lines":0}`)
	if string(got["ok"]) != "true" || string(got["start_line"]) != "99" || string(got["end_line"]) != "100" || string(got["truncated"]) != "false" {
		t.Fatalf("limit_lines=0 failed: %v", got)
	}

	// offset_line past EOF returns empty content cleanly.
	got = read(`{"op":"read","path":"big.txt","offset_line":200}`)
	_ = json.Unmarshal(got["content"], &content)
	if string(got["ok"]) != "true" || content != "" || string(got["start_line"]) != "200" || string(got["end_line"]) != "0" || string(got["total_lines"]) != "100" {
		t.Fatalf("past-EOF read failed: %v", got)
	}

	// Sliced range still exceeding max_chars without allow_truncate refuses.
	got = read(`{"op":"read","path":"big.txt","offset_line":1,"limit_lines":10,"max_chars":5000}`)
	if string(got["ok"]) != "false" {
		t.Fatalf("expected refusal when slice exceeds max_chars without allow_truncate, got %v", got)
	}

	// allow_truncate: true truncates cleanly at UTF-8 rune boundary instead of refusing.
	got = read(`{"op":"read","path":"big.txt","max_chars":1500,"allow_truncate":true}`)
	if string(got["ok"]) != "true" || string(got["truncated"]) != "true" ||
		string(got["total_lines"]) != "100" || string(got["total_chars"]) != "100000" {
		t.Fatalf("allow_truncate failed: ok=%s truncated=%s total_lines=%s total_chars=%s",
			got["ok"], got["truncated"], got["total_lines"], got["total_chars"])
	}
	_ = json.Unmarshal(got["content"], &content)
	if !utf8.ValidString(content) || utf8.RuneCountInString(content) != 1500 {
		t.Fatalf("truncated content invalid UTF-8 or wrong rune count: valid=%v runes=%d", utf8.ValidString(content), utf8.RuneCountInString(content))
	}

	// Invalid negative / bad types / case-folded aliases are rejected cleanly before dispatch.
	before := tool.dispatches(t)
	for _, bad := range []string{
		`{"op":"read","path":"a","offset_line":0}`,
		`{"op":"read","path":"a","offset_line":-1}`,
		`{"op":"read","path":"a","offset_line":1.5}`,
		`{"op":"read","path":"a","limit_lines":-1}`,
		`{"op":"read","path":"a","limit_lines":"5"}`,
		`{"op":"read","path":"a","allow_truncate":"yes"}`,
		`{"op":"read","path":"a","OFFSET_LINE":2}`,
		`{"op":"read","path":"a","LIMIT_LINES":5}`,
		`{"op":"read","path":"a","ALLOW_TRUNCATE":true}`,
	} {
		if _, err := h.Execute(boundedTestContext(t), EffectRequest{Effect: EffectWorkspaceRead, Scope: WorkspaceScope}, []byte(bad)); err == nil {
			t.Fatalf("expected error for invalid payload %s", bad)
		}
	}
	if tool.dispatches(t) != before {
		t.Fatalf("invalid payloads dispatched to policy-tool: before=%d after=%d", before, tool.dispatches(t))
	}
}
