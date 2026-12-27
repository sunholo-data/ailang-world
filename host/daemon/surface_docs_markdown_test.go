package daemon

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/sunholo-data/ailang-world/host/connector"
)

// requireDocsAILANG skips when the pinned interpreter is absent (CI sets it).
func requireDocsAILANG(t *testing.T) string {
	t.Helper()
	bin := os.Getenv("AILANG_BIN")
	if bin == "" {
		t.Skip("AILANG_BIN is required: apps/docs/app.ail holds the docs formatting rules")
	}
	return bin
}

// TestDocsAppFormatsStoredOutput drives apps/docs/app.ail through the daemon's
// one call. The app owns every rule checked here.
func TestDocsAppFormatsStoredOutput(t *testing.T) {
	d := &Daemon{cfg: Config{AilangBin: requireDocsAILANG(t)}}
	envelope := func(text string) string {
		raw, err := json.Marshal(map[string]any{
			"schema": SurfaceConnectorOutputSchema, "tool": "gemini_search_docs", "truth": "CLAIMED",
			"request_sha256": "sha256:req999", "response_sha256": "sha256:resp888",
			"result": map[string]any{"content": []map[string]any{{"type": "text", "text": text}}},
		})
		if err != nil {
			t.Fatal(err)
		}
		return string(raw)
	}
	for _, tc := range []struct {
		name, raw, tool string
		args            map[string]any
		want, not       []string
	}{
		{
			name: "empty results", raw: envelope(`{"query":"unknown","results":[]}`),
			want: []string{"# Gemini Docs: unknown", "No matching documentation chunks"}, not: []string{"**Note:**"},
		},
		{
			name: "cut-off envelope keeps its provenance", args: map[string]any{"query": "streaming"},
			raw:  strings.TrimSuffix(envelope(`x`), `"text":"x","type":"text"}]},"schema":"world/connector-output/v1","tool":"gemini_search_docs","truth":"CLAIMED"}`) + `"schema":"world/connector-output/v1"`,
			want: []string{"# Gemini Docs: streaming", "truncated and malformed", "sha256:req999", "sha256:resp888"},
		},
		{
			name: "broken inner JSON", raw: envelope(`{broken json`),
			want: []string{"not valid structured JSON", "{broken json"},
		},
		{
			name: "Markdown text with one unsafe link",
			raw:  envelope("## [Streaming](https://ai.google.dev/s)\nChunk ID: g/s.md#o\nUse `x`.\n\n## [Bad](javascript:alert(1))\nChunk ID: g/bad.md\nstripped"),
			want: []string{"| Results | `2` |", "## 1. Streaming", "](https://ai.google.dev/s)", "g/s.md#o", "## 2. "}, not: []string{"](javascript:"},
		},
		{
			name: "headings inside a code fence stay in the body",
			raw:  envelope("## A\n```md\n## not a heading\n```\nend\n## B\nb"),
			want: []string{"| Results | `2` |", "## 1. A", "## 2. B"},
		},
		{
			name: "fetched document", tool: "gemini_get_doc", args: map[string]any{"chunk_id": "g/r.md"},
			raw:  "Title: Retries\nChunk-ID: `g/r.md`\nsource url: https://ai.google.dev/r\n\n# Retries\n\nBody",
			want: []string{"# Retries", "| Chunk ID | `g/r.md` |", "](https://ai.google.dev/r)", "Body"},
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			md, err := d.formatDocsConnectorMarkdown(boundedTestContext(t), []byte(tc.raw), tc.tool, tc.args)
			if err != nil {
				t.Fatal(err)
			}
			for _, w := range tc.want {
				if !strings.Contains(md, w) {
					t.Errorf("missing %q in:\n%s", w, md)
				}
			}
			for _, n := range tc.not {
				if strings.Contains(md, n) {
					t.Errorf("unexpected %q in:\n%s", n, md)
				}
			}
		})
	}
	for raw, linked := range map[string]bool{
		"https://ai.google.dev/a#b": true, "http://example.org/docs": true,
		"JAVASCRIPT:alert1": false, "data:text/html,x": false, "file:///etc/passwd": false,
		"//evil.example/path": false, "https:///nohost": false, "https://a.dev/bad(paren)": false,
		"https://a.dev/bad<tag>": false, "https://a.dev/ctrl\x01": false,
	} {
		body, err := json.Marshal([]map[string]any{{"title": "T", "url": raw}})
		if err != nil {
			t.Fatal(err)
		}
		md, err := d.formatDocsConnectorMarkdown(boundedTestContext(t), body, "gemini_search_docs", nil)
		if err != nil {
			t.Fatal(err)
		}
		if got := strings.Contains(md, "**Source URL:**"); got != linked {
			t.Errorf("url %q linked=%v, want %v", raw, got, linked)
		}
	}
}

// A failing app must be reported, never papered over by other formatting.
func TestDocsAppFailureIsReported(t *testing.T) {
	bin := requireDocsAILANG(t)
	dir := t.TempDir()
	if err := os.MkdirAll(filepath.Join(dir, "docs"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "docs", "app.ail"), []byte("module docs/app\n\nexport func runApp(raw: string) -> string ! {} { \"{\\\"ok\\\":false,\\\"error\\\":\\\"boom\\\"}\" }\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	d := &Daemon{cfg: Config{AilangBin: bin}, appsDir: dir}
	if md, err := d.formatDocsConnectorMarkdown(boundedTestContext(t), []byte("{}"), "gemini_search_docs", nil); err == nil || md != "" || !strings.Contains(err.Error(), "boom") {
		t.Fatalf("got md=%q err=%v, want the app's own error", md, err)
	}
}

func TestSurfaceDocsConnectorEmitsMarkdownAndOpensInStudio(t *testing.T) {
	bin := requireDocsAILANG(t)
	connDir := t.TempDir()
	writeTestConnectorJSON(t, connDir, "docs.connector.json", map[string]any{
		"schema":    connector.SchemaV1,
		"name":      "docs",
		"transport": connector.TransportHTTP,
		"url":       "https://gemini-api-docs-mcp.dev",
		"tools": map[string]any{
			"gemini_search_docs": map[string]any{
				"mode":        connector.ModeRead,
				"description": "Search Gemini API docs",
			},
			"gemini_get_doc": map[string]any{
				"mode":        connector.ModeRead,
				"description": "Retrieve Gemini doc chunk",
			},
		},
	})

	searchPayload := map[string]any{
		"query": "generateContent streaming",
		"results": []map[string]any{
			{
				"title":    "Streaming responses",
				"chunk_id": "guides/text-generation.md#streaming",
				"url":      "https://ai.google.dev/gemini-api/docs/text-generation#streaming",
				"source":   "python-sdk",
				"language": "python",
				"snippet":  "Call `generate_content_stream`.\n\n```python\nfor chunk in stream:\n    print(chunk.text)\n```",
			},
			{
				"title":    "Malicious URL test",
				"chunk_id": "guides/bad.md#link",
				"url":      "javascript:alert(1)",
				"source":   "gemini-api-guides",
				"snippet":  "Safe text only.",
			},
		},
	}
	innerJSON, _ := json.Marshal(searchPayload)
	mcpResp, _ := json.Marshal(map[string]any{
		"content": []map[string]any{{"type": "text", "text": string(innerJSON)}},
	})

	surfaceConnectorCallFn = func(_ context.Context, cfg *connector.Config, toolName string, args map[string]any) (*connector.CallRecord, error) {
		return &connector.CallRecord{
			Connector:       cfg.Name,
			ConnectorDigest: cfg.Digest,
			Tool:            toolName,
			Mode:            connector.ModeRead,
			EffectiveArgs:   args,
			RequestSHA256:   "sha256:reqdocs1111",
			ResponseSHA256:  "sha256:respdocs2222",
			Response:        string(mcpResp),
			Truth:           connector.TruthClaimed,
			DurationMS:      64,
		}, nil
	}
	t.Cleanup(func() { surfaceConnectorCallFn = nil })

	d, h := newSurfaceConnectorTestDaemon(t, connDir)
	d.cfg.AilangBin = bin

	callBody := `{"connector":"docs","tool":"gemini_search_docs","args":{"query":"generateContent streaming","language":"python","limit":8}}`
	req := httptest.NewRequest(http.MethodPost, "http://localhost:7644/surface/apps/connectors/call", strings.NewReader(callBody))
	req.Host = "localhost:7644"
	req.Header.Set("Origin", "http://localhost:7644")
	req.Header.Set("Sec-Fetch-Site", "same-origin")
	req.Header.Set("Content-Type", "application/json")

	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("docs call status=%d, want 200: %s", rec.Code, rec.Body.String())
	}

	var reply surfaceAppConnectorCallReply
	if err := json.Unmarshal(rec.Body.Bytes(), &reply); err != nil {
		t.Fatalf("unmarshal reply: %v", err)
	}
	if len(reply.Run.Outputs) != 2 {
		t.Fatalf("expected 2 outputs (output.json + output.md), got %d: %+v", len(reply.Run.Outputs), reply.Run.Outputs)
	}
	if reply.Run.Outputs[0].Name != "output.json" || reply.Run.Outputs[1].Name != "output.md" {
		t.Fatalf("unexpected output artifact names: %+v", reply.Run.Outputs)
	}
	if reply.Run.PreviewMarkdown == "" {
		t.Fatalf("expected non-empty PreviewMarkdown for docs run")
	}

	// Verify persisted output.md matches recorded SHA-256 and contains structured Markdown.
	mdPath := filepath.Join(d.appRunsRoot(), "docs", reply.Run.ID, "outputs", "output.md")
	mdRaw, err := os.ReadFile(mdPath)
	if err != nil {
		t.Fatalf("read output.md: %v", err)
	}
	sum := sha256.Sum256(mdRaw)
	if reply.Run.Outputs[1].SHA256 != hex.EncodeToString(sum[:]) {
		t.Fatalf("output.md sha mismatch: got %q, want %q", reply.Run.Outputs[1].SHA256, hex.EncodeToString(sum[:]))
	}
	mdStr := string(mdRaw)
	for _, want := range []string{
		"# Gemini Docs: generateContent streaming",
		"| Tool | `gemini_search_docs` |",
		"| Query | `generateContent streaming` |",
		"| Language | `python` |",
		"## 1. Streaming responses",
		"guides/text-generation.md#streaming",
		"https://ai.google.dev/gemini-api/docs/text-generation#streaming",
		"## Citations",
		"## Provenance",
		"sha256:respdocs2222",
	} {
		if !strings.Contains(mdStr, want) {
			t.Fatalf("output.md missing %q:\n%s", want, mdStr)
		}
	}
	if strings.Contains(mdStr, "javascript:alert(1)") {
		t.Fatalf("output.md leaked unsafe javascript: URL:\n%s", mdStr)
	}

	// 1. Open output.md in Document Studio via POST /surface/apps/files/open (action: open-run).
	mdRef := formatAppRunRef("docs", reply.Run.ID, "output.md")
	openMDReqBody, _ := json.Marshal(surfaceFilesOpenRequest{
		Action:      "open-run",
		InputRunRef: mdRef,
	})
	openMDReq := httptest.NewRequest(http.MethodPost, "http://localhost:7644/surface/apps/files/open", bytes.NewReader(openMDReqBody))
	openMDReq.Host = "localhost:7644"
	openMDReq.Header.Set("Origin", "http://localhost:7644")
	openMDReq.Header.Set("Sec-Fetch-Site", "same-origin")
	openMDReq.Header.Set("Content-Type", "application/json")

	openMDRec := httptest.NewRecorder()
	d.handleSurfaceFilesOpen(openMDRec, openMDReq, []string{"http://localhost:7644"})
	if openMDRec.Code != http.StatusOK {
		t.Fatalf("files/open output.md status=%d: %s", openMDRec.Code, openMDRec.Body.String())
	}
	var openMDResp surfaceFilesOpenResponse
	if err := json.Unmarshal(openMDRec.Body.Bytes(), &openMDResp); err != nil {
		t.Fatalf("unmarshal openMDResp: %v", err)
	}
	if openMDResp.Ext != ".md" || openMDResp.Filename != "output.md" || !strings.Contains(openMDResp.Content, "## 1. Streaming responses") {
		t.Fatalf("unexpected Studio response for output.md: %+v", openMDResp)
	}

	// 2. Opening legacy output.json ref directly in Studio ALSO hands over structured Markdown (not raw envelope).
	jsonRef := formatAppRunRef("docs", reply.Run.ID, "output.json")
	openJSONReqBody, _ := json.Marshal(surfaceFilesOpenRequest{
		Action:      "open-run",
		InputRunRef: jsonRef,
	})
	openJSONReq := httptest.NewRequest(http.MethodPost, "http://localhost:7644/surface/apps/files/open", bytes.NewReader(openJSONReqBody))
	openJSONReq.Host = "localhost:7644"
	openJSONReq.Header.Set("Origin", "http://localhost:7644")
	openJSONReq.Header.Set("Sec-Fetch-Site", "same-origin")
	openJSONReq.Header.Set("Content-Type", "application/json")

	openJSONRec := httptest.NewRecorder()
	d.handleSurfaceFilesOpen(openJSONRec, openJSONReq, []string{"http://localhost:7644"})
	if openJSONRec.Code != http.StatusOK {
		t.Fatalf("files/open output.json status=%d: %s", openJSONRec.Code, openJSONRec.Body.String())
	}
	var openJSONResp surfaceFilesOpenResponse
	if err := json.Unmarshal(openJSONRec.Body.Bytes(), &openJSONResp); err != nil {
		t.Fatalf("unmarshal openJSONResp: %v", err)
	}
	if openJSONResp.Ext != ".md" || openJSONResp.DefaultExportExt != ".md" {
		t.Fatalf("expected .md Studio response for docs output.json, got ext=%q default=%q", openJSONResp.Ext, openJSONResp.DefaultExportExt)
	}
	if openJSONResp.ParentRunRef != jsonRef {
		t.Fatalf("expected ParentRunRef=%q, got %q", jsonRef, openJSONResp.ParentRunRef)
	}
	if !strings.Contains(openJSONResp.Content, "## 1. Streaming responses") ||
		!strings.Contains(openJSONResp.Content, "## Citations") ||
		strings.HasPrefix(strings.TrimSpace(openJSONResp.Content), "{") {
		t.Fatalf("expected structured Markdown for legacy docs output.json, got:\n%s", openJSONResp.Content)
	}
}
