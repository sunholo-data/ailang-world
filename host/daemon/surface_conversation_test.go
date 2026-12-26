package daemon

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/sunholo-data/ailang-world/host/hashref"
	"github.com/sunholo-data/ailang-world/host/store"
)

func TestSurfaceConversationVerifiedAndLiveAgy(t *testing.T) {
	cfg, _ := followFixture(t, 1)
	// Place DB inside a temp <home>/.ailang/world/world.db layout so live agy path jailing can be tested cleanly.
	fakeHome, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	worldDir := filepath.Join(fakeHome, ".ailang", "world")
	if err := os.MkdirAll(worldDir, 0o700); err != nil {
		t.Fatal(err)
	}
	cfg.DBPath = filepath.Join(worldDir, "world.db")
	cfg.SurfaceOrigins = []string{"http://localhost:7644"}

	d := newFollowDaemon(t, cfg)
	injectFollow(d, followSnapshotFor(t, "conversation", []string{"repo0"}, nil))

	// 1. Live agy session (no closed launches yet; reads <launch>/.agents/.world-session-meta.json -> brain transcript.jsonl).
	liveEp := "wa1"
	startLive := overlayStart(liveEp, d.follow.config.Repos[0].Repo, time.Now())
	startLive.Agent = "agy"
	mintSurfaceTaskStart(t, d, startLive)

	brainLogDir := filepath.Join(fakeHome, ".gemini", "antigravity-cli", "brain", "conv-live", ".system_generated", "logs")
	if err := os.MkdirAll(brainLogDir, 0o700); err != nil {
		t.Fatal(err)
	}
	transcriptFile := filepath.Join(brainLogDir, "transcript.jsonl")
	liveRaw := `{"step_index":0,"type":"USER_INPUT","created_at":"2026-11-26T16:00:00Z","content":"<USER_REQUEST>\nshow me the live transcript\n</USER_REQUEST>\n<ADDITIONAL_METADATA>ignored</ADDITIONAL_METADATA>"}
{"step_index":1,"type":"PLANNER_RESPONSE","created_at":"2026-11-26T16:00:02Z","content":"","tool_calls":[{"name":"call_mcp_tool","arguments":{"ToolName":"ailang-read"}}]}
{"step_index":2,"type":"PLANNER_RESPONSE","created_at":"2026-11-26T16:00:05Z","content":"Here is the live stream! Token ghp_1234567890abcdefghijklmno is scrubbed."}
`
	if err := os.WriteFile(transcriptFile, []byte(liveRaw), 0o600); err != nil {
		t.Fatal(err)
	}
	launchDir := filepath.Join(worldDir, "launch", liveEp, ".agents")
	if err := os.MkdirAll(launchDir, 0o700); err != nil {
		t.Fatal(err)
	}
	metaJSON, _ := json.Marshal(map[string]string{
		"conversationId": "conv-live",
		"transcriptPath": transcriptFile,
	})
	if err := os.WriteFile(filepath.Join(launchDir, ".world-session-meta.json"), metaJSON, 0o600); err != nil {
		t.Fatal(err)
	}

	mux := d.Handler()
	q := url.Values{"brane": {"repo0:brane:shared"}, "at": {"repo0:episode:" + liveEp}}
	req := httptest.NewRequest(http.MethodGet, "http://localhost:7644/surface/conversation.json?"+q.Encode(), nil)
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("live conversation status = %d: %s", rec.Code, rec.Body.String())
	}
	var out surfaceConversation
	if err := json.Unmarshal(rec.Body.Bytes(), &out); err != nil {
		t.Fatal(err)
	}
	if out.Status != "live" || out.Total != 2 || len(out.Messages) != 2 {
		t.Fatalf("unexpected live conversation: %+v", out)
	}
	if out.Messages[0].Role != "user" || out.Messages[0].Text != "show me the live transcript" {
		t.Fatalf("unexpected user turn: %+v", out.Messages[0])
	}
	if out.Messages[1].Role != "assistant" || !strings.Contains(out.Messages[1].Text, "[redacted]") || strings.Contains(out.Messages[1].Text, "ghp_") || len(out.Messages[1].Tools) != 1 || out.Messages[1].Tools[0] != "ailang-read" {
		t.Fatalf("unexpected assistant turn: %+v", out.Messages[1])
	}

	// Foreign Host header is refused by approvalRoute (421).
	badReq := httptest.NewRequest(http.MethodGet, "http://evil.example/surface/conversation.json?"+q.Encode(), nil)
	badRec := httptest.NewRecorder()
	mux.ServeHTTP(badRec, badReq)
	if badRec.Code != http.StatusMisdirectedRequest {
		t.Fatalf("foreign Host status = %d, want 421", badRec.Code)
	}

	// 2. Sealed verified session transcript on a separate daemon fixture.
	cfg2, _ := followFixture(t, 1)
	cfg2.SurfaceOrigins = []string{"http://localhost:7644"}
	d2 := newFollowDaemon(t, cfg2)
	injectFollow(d2, followSnapshotFor(t, "conversation-sealed", []string{"repo0"}, nil))
	sealedEp := "wa1"
	claudeRaw := `{"type":"user","timestamp":"2026-11-26T15:00:00Z","message":{"role":"user","content":"Fix the header layout"}}
{"type":"assistant","timestamp":"2026-11-26T15:00:04Z","message":{"role":"assistant","content":[{"type":"tool_use","name":"mcp__world__ailang-edit"},{"type":"text","text":"Updated app.css header tokens."}]}}
`
	digest := hashref.SumSHA256([]byte(claudeRaw))
	startSealed := overlayStart(sealedEp, d2.follow.config.Repos[0].Repo, time.Now())
	startSealed.Agent = "claude"
	startSealed.Launches = []store.EpisodeLaunch{{
		Mode:             "interactive",
		TranscriptState:  "kept",
		TranscriptSHA256: digest.String(),
	}}
	mintSurfaceTaskStart(t, d2, startSealed)
	sessionsDir := filepath.Join(filepath.Dir(d2.cfg.DBPath), "sessions")
	if err := os.MkdirAll(sessionsDir, 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(sessionsDir, sealedEp+".transcript.jsonl"), []byte(claudeRaw), 0o600); err != nil {
		t.Fatal(err)
	}

	q2 := url.Values{"brane": {"repo0:brane:shared"}, "at": {"repo0:episode:" + sealedEp}}
	req2 := httptest.NewRequest(http.MethodGet, "http://localhost:7644/surface/conversation.json?"+q2.Encode(), nil)
	rec2 := httptest.NewRecorder()
	d2.Handler().ServeHTTP(rec2, req2)
	if rec2.Code != http.StatusOK {
		t.Fatalf("sealed conversation status = %d: %s", rec2.Code, rec2.Body.String())
	}
	var sealedOut surfaceConversation
	if err := json.Unmarshal(rec2.Body.Bytes(), &sealedOut); err != nil {
		t.Fatal(err)
	}
	if sealedOut.Status != "verified" || sealedOut.SHA256 != digest.Digest() || len(sealedOut.Messages) != 2 {
		t.Fatalf("unexpected sealed conversation: %+v", sealedOut)
	}
	if sealedOut.Messages[1].Tools[0] != "ailang-edit" || sealedOut.Messages[1].Text != "Updated app.css header tokens." {
		t.Fatalf("unexpected claude assistant turn: %+v", sealedOut.Messages[1])
	}
}

func TestSurfaceConversationLiveAgyIgnoresParentChatBleed(t *testing.T) {
	cfg, _ := followFixture(t, 1)
	fakeHome, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	worldDir := filepath.Join(fakeHome, ".ailang", "world")
	if err := os.MkdirAll(worldDir, 0o700); err != nil {
		t.Fatal(err)
	}
	cfg.DBPath = filepath.Join(worldDir, "world.db")
	cfg.SurfaceOrigins = []string{"http://localhost:7644"}

	d := newFollowDaemon(t, cfg)
	injectFollow(d, followSnapshotFor(t, "conversation-parent-bleed", []string{"repo0"}, nil))

	childEp := "ep-child"
	startChild := overlayStart(childEp, d.follow.config.Repos[0].Repo, time.Now())
	startChild.Agent = "agy"
	startChild.Task = &store.StartTask{Title: "Fix live agy transcript matching"}
	mintSurfaceTaskStart(t, d, startChild)

	brainRoot := filepath.Join(fakeHome, ".gemini", "antigravity-cli", "brain")

	// Older child conversation whose step 0 USER_INPUT starts the ep-child task.
	childLogDir := filepath.Join(brainRoot, "conv-child", ".system_generated", "logs")
	if err := os.MkdirAll(childLogDir, 0o700); err != nil {
		t.Fatal(err)
	}
	childTx := filepath.Join(childLogDir, "transcript.jsonl")
	childRaw := `{"step_index":0,"type":"USER_INPUT","created_at":"2026-11-26T16:00:00Z","content":"<USER_REQUEST>\nFix live agy transcript matching for ep-child\n</USER_REQUEST>"}
{"step_index":1,"type":"PLANNER_RESPONSE","created_at":"2026-11-26T16:00:05Z","content":"Child episode reply for ep-child."}
`
	if err := os.WriteFile(childTx, []byte(childRaw), 0o600); err != nil {
		t.Fatal(err)
	}
	older := time.Now().Add(-2 * time.Minute)
	if err := os.Chtimes(childTx, older, older); err != nil {
		t.Fatal(err)
	}

	// Newer parent conversation that launched ep-child and mentions /launch/ep-child in a GENERIC tool output.
	parentLogDir := filepath.Join(brainRoot, "conv-parent", ".system_generated", "logs")
	if err := os.MkdirAll(parentLogDir, 0o700); err != nil {
		t.Fatal(err)
	}
	parentTx := filepath.Join(parentLogDir, "transcript.jsonl")
	parentRaw := `{"step_index":0,"type":"USER_INPUT","created_at":"2026-11-26T15:55:00Z","content":"<USER_REQUEST>\nLaunch a child episode to fix the UX bugs\n</USER_REQUEST>"}
{"step_index":1,"type":"GENERIC","created_at":"2026-11-26T16:00:01Z","content":"Started episode ep-child at /Users/test/.ailang/world/launch/ep-child"}
{"step_index":2,"type":"PLANNER_RESPONSE","created_at":"2026-11-26T16:00:06Z","content":"Parent chat launched ep-child and is waiting."}
`
	if err := os.WriteFile(parentTx, []byte(parentRaw), 0o600); err != nil {
		t.Fatal(err)
	}
	newer := time.Now()
	if err := os.Chtimes(parentTx, newer, newer); err != nil {
		t.Fatal(err)
	}

	// Verify readEpisodeConversation returns the child's conversation, NEVER the parent's.
	got := d.readEpisodeConversation(t.Context(), startChild, childEp, time.Time{})
	if got.Status != "live" || len(got.Messages) != 2 {
		t.Fatalf("unexpected conversation: %+v", got)
	}
	if !strings.Contains(got.Messages[0].Text, "Fix live agy transcript matching") {
		t.Fatalf("expected child user turn, got: %+v", got.Messages[0])
	}
	if got.Messages[1].Text != "Child episode reply for ep-child." {
		t.Fatalf("expected child assistant turn, got parent bleed or wrong text: %+v", got.Messages[1])
	}

	// Remove child transcript: parent must still NEVER match.
	if err := os.Remove(childTx); err != nil {
		t.Fatal(err)
	}
	gotMissing := d.readEpisodeConversation(t.Context(), startChild, childEp, time.Time{})
	if len(gotMissing.Messages) != 0 {
		t.Fatalf("parent conversation bled into ep-child when child transcript absent: %+v", gotMissing)
	}
}

func TestParseTranscriptTurnsAgyStreamJSON(t *testing.T) {
	raw := `{"event":"init","conversation_id":"conv-1"}
{"event":"step_update","step_update":{"step_index":0,"state":"DONE","step_type":"user_input"}}
{"event":"step_update","step_update":{"step_index":1,"state":"ACTIVE","step_type":"tool","tool_name":"call_mcp_tool","tool_info":{"name":"call_mcp_tool","parameters":{"ToolName":"ailang-read"}}}}
{"event":"step_update","step_update":{"step_index":1,"state":"DONE","step_type":"tool","tool_name":"call_mcp_tool","tool_info":{"name":"call_mcp_tool","parameters":{"ToolName":"ailang-read"}}}}
{"event":"step_update","step_update":{"step_index":2,"state":"DONE","step_type":"tool","tool_name":"call_mcp_tool","tool_info":{"name":"call_mcp_tool","parameters":{"ToolName":"ailang-edit"}}}}
{"event":"step_update","step_update":{"step_index":3,"state":"ACTIVE","step_type":"agent_response","text_delta":"Implemented "}}
{"event":"step_update","step_update":{"step_index":3,"state":"ACTIVE","step_type":"agent_response","text_delta":"consistent navigation."}}
{"event":"step_update","step_update":{"step_index":3,"state":"DONE","step_type":"agent_response"}}
{"event":"result","result":{"status":"SUCCESS","response":"Implemented consistent navigation."}}
`
	turns := parseTranscriptTurns(t.Context(), []byte(raw), "ep-agy", time.Time{})
	if len(turns) != 1 {
		t.Fatalf("expected 1 merged assistant turn, got %d: %+v", len(turns), turns)
	}
	if turns[0].Role != "assistant" || turns[0].Text != "Implemented consistent navigation." {
		t.Fatalf("unexpected turn: %+v", turns[0])
	}
	if len(turns[0].Tools) != 2 || turns[0].Tools[0] != "ailang-read" || turns[0].Tools[1] != "ailang-edit" {
		t.Fatalf("expected [ailang-read ailang-edit], got %v", turns[0].Tools)
	}
}

func TestParseTranscriptTurnsCodexExecJSON(t *testing.T) {
	raw := `{"type":"thread.started","thread_id":"thr-1"}
{"type":"turn.started"}
{"type":"item.completed","item":{"id":"item_0","type":"user_message","text":"Inspect surface_conversation.go"}}
{"type":"item.completed","item":{"id":"item_1","type":"mcp_tool_call","server":"world","tool":"ailang-read","arguments":{"path":"host/daemon/surface_conversation.go"},"result":{"content":[{"type":"text","text":"package daemon"}]},"status":"completed"}}
{"type":"item.completed","item":{"id":"item_2","type":"mcp_tool_call","server":"custom","tool":"search","arguments":{},"status":"completed"}}
{"type":"item.completed","item":{"id":"item_3","type":"command_execution","command":"go test ./host/daemon","status":"completed"}}
{"type":"item.completed","item":{"id":"item_4","type":"agent_message","text":"Parsed codex exec stream. Token sk-1234567890abcdefghijklmnop is scrubbed."}}
{"type":"turn.completed","usage":{"input_tokens":100,"output_tokens":40}}
`
	turns := parseTranscriptTurns(t.Context(), []byte(raw), "ep-codex", time.Time{})
	if len(turns) != 2 {
		t.Fatalf("expected 2 turns (user + merged assistant), got %d: %+v", len(turns), turns)
	}
	if turns[0].Role != "user" || turns[0].Text != "Inspect surface_conversation.go" {
		t.Fatalf("unexpected user turn: %+v", turns[0])
	}
	if turns[1].Role != "assistant" || !strings.Contains(turns[1].Text, "Parsed codex exec stream.") ||
		!strings.Contains(turns[1].Text, "[redacted]") || strings.Contains(turns[1].Text, "sk-") {
		t.Fatalf("unexpected assistant turn: %+v", turns[1])
	}
	wantTools := []string{
		"ailang-read host/daemon/surface_conversation.go",
		"custom:search",
		"exec go test ./host/daemon",
	}
	if len(turns[1].Tools) != len(wantTools) {
		t.Fatalf("tools = %v, want %v", turns[1].Tools, wantTools)
	}
	for i, want := range wantTools {
		if turns[1].Tools[i] != want {
			t.Fatalf("tool[%d] = %q, want %q", i, turns[1].Tools[i], want)
		}
	}
}

func TestReadLiveHostTranscriptAgySessionMetaAndHerdr(t *testing.T) {
	fakeHome, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	worldDir := filepath.Join(fakeHome, ".ailang", "world")
	sessionsDir := filepath.Join(worldDir, "sessions")
	if err := os.MkdirAll(sessionsDir, 0o700); err != nil {
		t.Fatal(err)
	}

	writeBrainTx := func(convID, reply string) string {
		t.Helper()
		dir := filepath.Join(fakeHome, ".gemini", "antigravity-cli", "brain", convID, ".system_generated", "logs")
		if err := os.MkdirAll(dir, 0o700); err != nil {
			t.Fatal(err)
		}
		p := filepath.Join(dir, "transcript.jsonl")
		body := `{"step_index":0,"type":"USER_INPUT","content":"<USER_REQUEST>hello</USER_REQUEST>"}` + "\n" +
			`{"step_index":1,"type":"PLANNER_RESPONSE","content":"` + reply + `"}` + "\n"
		if err := os.WriteFile(p, []byte(body), 0o600); err != nil {
			t.Fatal(err)
		}
		return p
	}

	// 1. Primary path: <worldDir>/sessions/<ep>.agy-meta.json takes precedence.
	ep1 := "h2612090100"
	tx1 := writeBrainTx("conv-session-meta", "from sessions agy-meta")
	meta1, _ := json.Marshal(map[string]string{"conversationId": "conv-session-meta", "transcriptPath": tx1})
	if err := os.WriteFile(filepath.Join(sessionsDir, ep1+".agy-meta.json"), meta1, 0o600); err != nil {
		t.Fatal(err)
	}
	got1 := readLiveHostTranscript(worldDir, &store.EpisodeStart{Episode: ep1, Agent: "agy"})
	if !strings.Contains(string(got1), "from sessions agy-meta") {
		t.Fatalf("expected transcript from sessions/<ep>.agy-meta.json, got: %q", string(got1))
	}

	// 2. Retroactive Herdr path: ~/.config/herdr/plugins/state/ailang-world/empty/<ep>/.agents/.world-session-meta.json.
	ep2 := "h2612081229"
	tx2 := writeBrainTx("conv-herdr-empty", "from herdr empty meta")
	herdrAgentsDir := filepath.Join(fakeHome, ".config", "herdr", "plugins", "state", "ailang-world", "empty", ep2, ".agents")
	if err := os.MkdirAll(herdrAgentsDir, 0o700); err != nil {
		t.Fatal(err)
	}
	meta2, _ := json.Marshal(map[string]string{"conversationId": "conv-herdr-empty", "transcriptPath": tx2})
	if err := os.WriteFile(filepath.Join(herdrAgentsDir, ".world-session-meta.json"), meta2, 0o600); err != nil {
		t.Fatal(err)
	}
	got2 := readLiveHostTranscript(worldDir, &store.EpisodeStart{Episode: ep2, Agent: "agy"})
	if !strings.Contains(string(got2), "from herdr empty meta") {
		t.Fatalf("expected transcript from herdr empty meta, got: %q", string(got2))
	}
}

// writeInflightStdout creates the file a headless launch streams into, last written age ago.
func writeInflightStdout(t *testing.T, worldDir, name, data string, age time.Duration) {
	t.Helper()
	dir := filepath.Join(worldDir, "sessions")
	if err := os.MkdirAll(dir, 0o700); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(dir, name)
	if err := os.WriteFile(path, []byte(data), 0o600); err != nil {
		t.Fatal(err)
	}
	at := time.Now().Add(-age)
	if err := os.Chtimes(path, at, at); err != nil {
		t.Fatal(err)
	}
}

func TestSurfaceConversationLiveHeadlessStdout(t *testing.T) {
	cfg, _ := followFixture(t, 1)
	d := newFollowDaemon(t, cfg)
	worldDir := filepath.Dir(cfg.DBPath)
	const wld, ghp = "wld_abcdefghijklmnop1234", "ghp_abcdefghijklmnopqrst1234"
	live := `{"type":"item.completed","item":{"type":"agent_message","text":"Reading the header.\n` + wld + `"}}
{"type":"item.completed","item":{"type":"mcp_tool_call","server":"world","tool":"ailang-read","arguments":{"path":"` + ghp + `"}}}
{"type":"item.completed","item":{"type":"command_execution","command":"echo ` + ghp + ` ` + ghp + `"}}
{"type":"item.completed","item":{"type":"agent_message","text":"half a li`
	writeInflightStdout(t, worldDir, ".e1.stdout-1", `{"type":"item.completed","item":{"type":"agent_message","text":"an older launch"}}`+"\n", time.Hour)
	writeInflightStdout(t, worldDir, ".e1.stdout-2", live, time.Minute)
	writeInflightStdout(t, worldDir, ".e1-b.stdout-1", `{"type":"item.completed","item":{"type":"agent_message","text":"another episode"}}`+"\n", 0)

	start := &store.EpisodeStart{Episode: "e1", Agent: "codex", LaunchesStarted: 1}
	out := d.readEpisodeConversation(boundedTestContext(t), start, "repo0:episode:e1", time.Time{})
	body := string(mustMarshal(t, out))
	if out.Status != "live" || len(out.Messages) == 0 || !strings.HasPrefix(out.Messages[0].Text, "Reading the header.") {
		t.Fatalf("live headless transcript not shown: %s", body)
	}
	for _, bad := range []string{"wld_", "ghp_", "an older launch", "another episode", "half a li"} {
		if strings.Contains(body, bad) {
			t.Errorf("conversation holds %q: %s", bad, body)
		}
	}
	if !strings.Contains(body, "[redacted]") {
		t.Errorf("no redaction marker: %s", body)
	}
}

func TestReadInflightStdoutRefusals(t *testing.T) {
	const line = `{"type":"assistant","message":{"content":"private"}}` + "\n"
	t.Run("symlink", func(t *testing.T) {
		worldDir := t.TempDir()
		target := filepath.Join(t.TempDir(), "elsewhere.jsonl")
		if err := os.WriteFile(target, []byte(line), 0o600); err != nil {
			t.Fatal(err)
		}
		if err := os.Mkdir(filepath.Join(worldDir, "sessions"), 0o700); err != nil {
			t.Fatal(err)
		}
		if err := os.Symlink(target, filepath.Join(worldDir, "sessions", ".e1.stdout-1")); err != nil {
			t.Fatal(err)
		}
		if got := readInflightStdout(worldDir, "e1"); got != nil {
			t.Fatalf("followed a symlink: %q", got)
		}
	})
	t.Run("symlinked sessions directory", func(t *testing.T) {
		worldDir, other := t.TempDir(), t.TempDir()
		writeInflightStdout(t, other, ".e1.stdout-1", line, 0)
		if err := os.Symlink(filepath.Join(other, "sessions"), filepath.Join(worldDir, "sessions")); err != nil {
			t.Fatal(err)
		}
		if got := readInflightStdout(worldDir, "e1"); got != nil {
			t.Fatalf("followed a symlinked directory: %q", got)
		}
	})
	t.Run("oversized", func(t *testing.T) {
		worldDir := t.TempDir()
		writeInflightStdout(t, worldDir, ".e1.stdout-1", line, 0)
		if err := os.Truncate(filepath.Join(worldDir, "sessions", ".e1.stdout-1"), maxConversationBytes+1); err != nil {
			t.Fatal(err)
		}
		if got := readInflightStdout(worldDir, "e1"); got != nil {
			t.Fatalf("read %d bytes past the bound", len(got))
		}
	})
	t.Run("newer launch has written nothing", func(t *testing.T) {
		worldDir := t.TempDir()
		writeInflightStdout(t, worldDir, ".e1.stdout-1", line, time.Hour)
		writeInflightStdout(t, worldDir, ".e1.stdout-2", "", 0)
		if got := readInflightStdout(worldDir, "e1"); got != nil {
			t.Fatalf("offered an older launch: %q", got)
		}
	})
	t.Run("episode name", func(t *testing.T) {
		if got := readInflightStdout(t.TempDir(), "../e1"); got != nil {
			t.Fatalf("read %q", got)
		}
	})
}

func TestParseTranscriptTurnsACPSessionUpdates(t *testing.T) {
	t.Run("coalesce user and agent chunks with deduplicated tool calls and scrubbing", func(t *testing.T) {
		raw := strings.Join([]string{
			`{"type":"acp.session_update","timestamp":"2026-12-10T10:00:00Z","session_id":"sess-1","update":{"sessionUpdate":"user_message_chunk","content":{"type":"text","text":"Inspect "}}}`,
			`{"type":"acp.session_update","timestamp":"2026-12-10T10:00:01Z","session_id":"sess-1","update":{"sessionUpdate":"user_message_chunk","content":{"type":"text","text":"surface_conversation.go with token ghp_1234567890abcdefghijklmno"}}}`,
			`{"type":"acp.session_update","timestamp":"2026-12-10T10:00:02Z","session_id":"sess-1","update":{"sessionUpdate":"agent_message_chunk","content":{"type":"text","text":"Let me "}}}`,
			`{"type":"acp.session_update","timestamp":"2026-12-10T10:00:03Z","session_id":"sess-1","update":{"sessionUpdate":"agent_message_chunk","content":{"type":"text","text":"read the file first."}}}`,
			`{"type":"acp.session_update","timestamp":"2026-12-10T10:00:04Z","session_id":"sess-1","update":{"sessionUpdate":"tool_call","toolCallId":"tc-1","title":"ailang-read","kind":"read","status":"in_progress"}}`,
			`{"type":"acp.session_update","timestamp":"2026-12-10T10:00:05Z","session_id":"sess-1","update":{"sessionUpdate":"tool_call_update","toolCallId":"tc-1","title":"ailang-read","status":"completed"}}`,
			`{"type":"acp.session_update","timestamp":"2026-12-10T10:00:06Z","session_id":"sess-1","update":{"sessionUpdate":"tool_call","toolCallId":"tc-2","title":"ailang-edit","kind":"edit","status":"in_progress"}}`,
			`{"type":"acp.session_update","timestamp":"2026-12-10T10:00:07Z","session_id":"sess-1","update":{"sessionUpdate":"tool_call_update","toolCallId":"tc-2","title":"ailang-edit","status":"completed"}}`,
			`{"type":"acp.session_update","timestamp":"2026-12-10T10:00:08Z","session_id":"sess-1","update":{"sessionUpdate":"agent_message_chunk","content":{"type":"text","text":"Parsed ACP stream. "}}}`,
			`{"type":"acp.session_update","timestamp":"2026-12-10T10:00:09Z","session_id":"sess-1","update":{"sessionUpdate":"agent_message_chunk","content":{"type":"text","text":"Secret sk-1234567890abcdefghijklmnop and wld_1234567890abcdefghij scrubbed."}}}`,
		}, "\n") + "\n"

		turns := parseTranscriptTurns(t.Context(), []byte(raw), "ep-acp", time.Time{})
		if len(turns) != 3 {
			t.Fatalf("expected 3 turns (user + pre-tool assistant + post-tool assistant), got %d: %+v", len(turns), turns)
		}
		if turns[0].Role != "user" || turns[0].Text != "Inspect surface_conversation.go with token [redacted]" || turns[0].At != "2026-12-10T10:00:01Z" {
			t.Fatalf("unexpected user turn: %+v", turns[0])
		}
		if strings.Contains(turns[0].Text, "ghp_") {
			t.Fatalf("user turn leaked token: %+v", turns[0])
		}
		if turns[1].Role != "assistant" || turns[1].Text != "Let me read the file first." || len(turns[1].Tools) != 0 || turns[1].At != "2026-12-10T10:00:03Z" {
			t.Fatalf("unexpected first assistant turn: %+v", turns[1])
		}
		if turns[2].Role != "assistant" || turns[2].Text != "Parsed ACP stream. Secret [redacted] and [redacted] scrubbed." || turns[2].At != "2026-12-10T10:00:09Z" {
			t.Fatalf("unexpected second assistant turn: %+v", turns[2])
		}
		if strings.Contains(turns[2].Text, "sk-") || strings.Contains(turns[2].Text, "wld_") {
			t.Fatalf("assistant turn leaked secret: %+v", turns[2])
		}
		if len(turns[2].Tools) != 2 || turns[2].Tools[0] != "ailang-read" || turns[2].Tools[1] != "ailang-edit" {
			t.Fatalf("expected deduplicated tools [ailang-read ailang-edit], got %v", turns[2].Tools)
		}
	})

	t.Run("through timestamp filtering", func(t *testing.T) {
		raw := strings.Join([]string{
			`{"type":"acp.session_update","timestamp":"2026-12-10T10:00:00Z","session_id":"sess-2","update":{"sessionUpdate":"user_message_chunk","content":{"type":"text","text":"First prompt"}}}`,
			`{"type":"acp.session_update","timestamp":"2026-12-10T10:00:05Z","session_id":"sess-2","update":{"sessionUpdate":"agent_message_chunk","content":{"type":"text","text":"Visible "}}}`,
			`{"type":"acp.session_update","timestamp":"2026-12-10T10:00:10Z","session_id":"sess-2","update":{"sessionUpdate":"agent_message_chunk","content":{"type":"text","text":"part."}}}`,
			`{"type":"acp.session_update","timestamp":"2026-12-10T10:00:15Z","session_id":"sess-2","update":{"sessionUpdate":"agent_message_chunk","content":{"type":"text","text":" Hidden tail."}}}`,
			`{"type":"acp.session_update","timestamp":"2026-12-10T10:00:20Z","session_id":"sess-2","update":{"sessionUpdate":"tool_call","toolCallId":"tc-late","title":"ailang-write","kind":"edit","status":"in_progress"}}`,
			`{"type":"acp.session_update","timestamp":"2026-12-10T10:00:25Z","session_id":"sess-2","update":{"sessionUpdate":"user_message_chunk","content":{"type":"text","text":"Future prompt"}}}`,
		}, "\n") + "\n"

		through := time.Date(2026, 12, 10, 10, 0, 10, 0, time.UTC)
		turns := parseTranscriptTurns(t.Context(), []byte(raw), "ep-acp-through", through)
		if len(turns) != 2 {
			t.Fatalf("expected 2 turns at or before through, got %d: %+v", len(turns), turns)
		}
		if turns[0].Role != "user" || turns[0].Text != "First prompt" {
			t.Fatalf("unexpected user turn: %+v", turns[0])
		}
		if turns[1].Role != "assistant" || turns[1].Text != "Visible part." || len(turns[1].Tools) != 0 {
			t.Fatalf("unexpected assistant turn: %+v", turns[1])
		}
	})

	t.Run("truncates oversized coalesced agent message", func(t *testing.T) {
		chunk := strings.Repeat("a", 5000)
		raw := `{"type":"acp.session_update","timestamp":"2026-12-10T10:00:00Z","session_id":"sess-3","update":{"sessionUpdate":"agent_message_chunk","content":{"type":"text","text":"` + chunk + `"}}}` + "\n" +
			`{"type":"acp.session_update","timestamp":"2026-12-10T10:00:01Z","session_id":"sess-3","update":{"sessionUpdate":"agent_message_chunk","content":{"type":"text","text":"` + chunk + `"}}}` + "\n"
		turns := parseTranscriptTurns(t.Context(), []byte(raw), "ep-acp-trunc", time.Time{})
		if len(turns) != 1 || turns[0].Role != "assistant" {
			t.Fatalf("expected 1 assistant turn, got %+v", turns)
		}
		if !strings.HasSuffix(turns[0].Text, "\n…") {
			t.Fatalf("expected truncated suffix, got len=%d", len(turns[0].Text))
		}
	})
}
