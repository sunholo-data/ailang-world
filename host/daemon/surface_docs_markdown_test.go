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

func TestSafeDocsHTTPURL(t *testing.T) {
	cases := []struct {
		raw  string
		want string
	}{
		{"https://ai.google.dev/gemini-api/docs/text-generation#streaming", "https://ai.google.dev/gemini-api/docs/text-generation#streaming"},
		{"http://example.org/docs", "http://example.org/docs"},
		{"javascript:alert(1)", ""},
		{"JAVASCRIPT:alert(1)", ""},
		{"data:text/html,<script>alert(1)</script>", ""},
		{"vbscript:msgbox(1)", ""},
		{"file:///etc/passwd", ""},
		{"//evil.example/path", ""},
		{"https://ai.google.dev/bad(paren)", ""},
		{"https://ai.google.dev/bad\nnewline", ""},
		{"https://ai.google.dev/bad<tag>", ""},
		{"", ""},
	}
	for _, tc := range cases {
		if got := safeDocsHTTPURL(tc.raw); got != tc.want {
			t.Errorf("safeDocsHTTPURL(%q) = %q, want %q", tc.raw, got, tc.want)
		}
	}
}

func TestNormalizeAndFormatDocsPayloadsEdgeCases(t *testing.T) {
	t.Run("empty results", func(t *testing.T) {
		raw := []byte(`{"schema":"world/connector-output/v1","connector":"docs","tool":"gemini_search_docs","truth":"CLAIMED","result":{"content":[{"type":"text","text":"{\"query\":\"unknown\",\"results\":[]}"}]}}`)
		n := normalizeDocsConnectorPayload(raw, "gemini_search_docs", map[string]any{"query": "unknown"})
		if len(n.Hits) != 0 || n.Doc != nil || n.Malformed || n.Truncated {
			t.Fatalf("unexpected empty normalized payload: %+v", n)
		}
		md := formatDocsMarkdownFallback(n)
		if !strings.Contains(md, "# Gemini Docs: unknown") || !strings.Contains(md, "No matching documentation chunks") {
			t.Fatalf("unexpected empty markdown:\n%s", md)
		}
	})

	t.Run("truncated connector envelope recovers provenance", func(t *testing.T) {
		raw := []byte(`{"schema":"world/connector-output/v1","connector":"docs","connector_sha256":"sha256:c0ffee","tool":"gemini_search_docs","mode":"read","truth":"CLAIMED","request_sha256":"sha256:req999","response_sha256":"sha256:resp888","result":{"content":[{"type":"text","text":"{\"results\":[{\"title\":\"Cut off`)
		n := normalizeDocsConnectorPayload(raw, "gemini_search_docs", map[string]any{"query": "streaming"})
		if !n.Truncated || !n.Malformed {
			t.Fatalf("expected truncated & malformed flags, got: %+v", n)
		}
		if n.RequestSHA256 != "sha256:req999" || n.ResponseSHA256 != "sha256:resp888" {
			t.Fatalf("expected recovered digests, got: %+v", n)
		}
		md := formatDocsMarkdownFallback(n)
		if !strings.Contains(md, "truncated") || !strings.Contains(md, "sha256:resp888") {
			t.Fatalf("unexpected truncated markdown:\n%s", md)
		}
	})

	t.Run("malformed inner MCP JSON text handled gracefully", func(t *testing.T) {
		raw := []byte(`{"schema":"world/connector-output/v1","connector":"docs","tool":"gemini_search_docs","truth":"CLAIMED","result":{"content":[{"type":"text","text":"{broken json"}]}}`)
		n := normalizeDocsConnectorPayload(raw, "gemini_search_docs", nil)
		if !n.Malformed {
			t.Fatalf("expected malformed=true, got: %+v", n)
		}
		md := formatDocsMarkdownFallback(n)
		if !strings.Contains(md, "not valid structured JSON") {
			t.Fatalf("expected malformed note in markdown:\n%s", md)
		}
	})

	t.Run("markdown text results parsed with safe links only", func(t *testing.T) {
		txt := "## [Streaming Responses](https://ai.google.dev/gemini-api/docs/streaming)\nChunk ID: guides/streaming.md#overview\nSource: python-sdk\nUse `generate_content_stream`.\n\n## [Bad Link](javascript:alert(1))\nChunk ID: guides/bad.md#xss\nUntrusted link should be stripped."
		env := map[string]any{
			"schema":          SurfaceConnectorOutputSchema,
			"connector":       "docs",
			"tool":            "gemini_search_docs",
			"truth":           "CLAIMED",
			"response_sha256": "sha256:abcd1234",
			"result": map[string]any{
				"content": []map[string]any{{"type": "text", "text": txt}},
			},
		}
		raw, _ := json.Marshal(env)
		n := normalizeDocsConnectorPayload(raw, "gemini_search_docs", map[string]any{"query": "streaming"})
		if len(n.Hits) != 2 {
			t.Fatalf("expected 2 parsed hits, got %d: %+v", len(n.Hits), n.Hits)
		}
		if n.Hits[0].URL != "https://ai.google.dev/gemini-api/docs/streaming" || n.Hits[0].ChunkID != "guides/streaming.md#overview" {
			t.Fatalf("unexpected hit 0: %+v", n.Hits[0])
		}
		if n.Hits[1].URL != "" {
			t.Fatalf("unsafe javascript URL must be stripped, got %q", n.Hits[1].URL)
		}
		md := formatDocsMarkdownFallback(n)
		if strings.Contains(md, "javascript:alert(1)") {
			t.Fatalf("unsafe URL leaked into Studio markdown:\n%s", md)
		}
	})
}

func TestSurfaceDocsConnectorEmitsMarkdownAndOpensInStudio(t *testing.T) {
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
