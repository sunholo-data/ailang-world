package daemon

import (
	"context"
	"encoding/json"
	"fmt"
	"net/url"
	"regexp"
	"strings"

	"github.com/sunholo-data/ailang-world/host/worldappail"
)

const defaultDocsMCPSource = "https://gemini-api-docs-mcp.dev"

type docsNormalizedItem struct {
	Title    string `json:"title,omitempty"`
	ChunkID  string `json:"chunk_id,omitempty"`
	URL      string `json:"url,omitempty"`
	Source   string `json:"source,omitempty"`
	Language string `json:"language,omitempty"`
	Scope    string `json:"scope,omitempty"`
	Snippet  string `json:"snippet,omitempty"`
	Content  string `json:"content,omitempty"`
}

type docsNormalizedPayload struct {
	Tool            string
	Query           string
	Language        string
	Source          string
	Truth           string
	Schema          string
	ConnectorSHA256 string
	RequestSHA256   string
	ResponseSHA256  string
	Title           string
	Hits            []docsNormalizedItem
	Doc             *docsNormalizedItem
	Content         string
	Truncated       bool
	Malformed       bool
}

var (
	docsProvFieldRe     = regexp.MustCompile(`"([a-z0-9_]+)"\s*:\s*"([^"\\]*(?:\\.[^"\\]*)*)"`)
	docsHeadingLineRe   = regexp.MustCompile(`^#{1,4}\s+(.+?)\s*#*$`)
	docsNumberedLineRe  = regexp.MustCompile(`^(?:\d+[.)]|\[#?\d+\])\s+(.+)$`)
	docsMetaLineRe      = regexp.MustCompile(`(?i)^(?:[-*•]\s*)?(chunk[-_ ]?id|id|url|source[-_ ]?url|doc[-_ ]?url|link|source|sdk|language|lang|scope|api|title)\s*:\s*(.+)$`)
	docsInlineURLRe     = regexp.MustCompile(`https?://[^\s<>)"'` + "`" + `\]]+`)
	docsMarkdownLinkRe  = regexp.MustCompile(`\[([^\]]+)\]\(([^)\s]+)\)`)
	docsInlineChunkIDRe = regexp.MustCompile("(?i)(?:chunk_id|chunk)\\s*[:=]\\s*`?([A-Za-z0-9._/#-]+)`?")
)

// safeDocsHTTPURL validates an external documentation link URL, permitting only
// http:// and https:// URLs with a non-empty host and no whitespace, control
// characters, quotes, angle brackets, or Markdown link delimiters.
func safeDocsHTTPURL(raw string) string {
	u := strings.TrimSpace(raw)
	if u == "" || len(u) > 2048 {
		return ""
	}
	for _, r := range u {
		if r <= 0x20 || r == 0x7f {
			return ""
		}
		switch r {
		case '<', '>', '"', '\'', '`', '(', ')', '[', ']', '\\':
			return ""
		}
	}
	parsed, err := url.Parse(u)
	if err != nil {
		return ""
	}
	scheme := strings.ToLower(parsed.Scheme)
	if (scheme != "https" && scheme != "http") || strings.TrimSpace(parsed.Host) == "" {
		return ""
	}
	return u
}

func docsCleanInline(s string) string {
	s = strings.ReplaceAll(s, "\r", " ")
	s = strings.ReplaceAll(s, "\n", " ")
	s = strings.ReplaceAll(s, "\t", " ")
	return strings.TrimSpace(s)
}

func docsEscapeCodeSpan(s string) string {
	return strings.ReplaceAll(docsCleanInline(s), "`", "'")
}

func docsEscapeTableCell(s string) string {
	return strings.ReplaceAll(docsEscapeCodeSpan(s), "|", "\\|")
}

func docsEscapeLinkLabel(s string) string {
	s = docsCleanInline(s)
	s = strings.ReplaceAll(s, "[", "(")
	s = strings.ReplaceAll(s, "]", ")")
	return s
}

func docsPickString(m map[string]any, keys ...string) string {
	for _, k := range keys {
		if v, ok := m[k]; ok && v != nil {
			switch tv := v.(type) {
			case string:
				if s := strings.TrimSpace(tv); s != "" {
					return s
				}
			}
		}
	}
	return ""
}

func docsPickRawString(m map[string]any, keys ...string) string {
	for _, k := range keys {
		if v, ok := m[k]; ok && v != nil {
			if s, ok := v.(string); ok && strings.TrimSpace(s) != "" {
				return s
			}
		}
	}
	return ""
}

func docsNormalizeObjectItem(m map[string]any) (docsNormalizedItem, bool) {
	if len(m) == 0 {
		return docsNormalizedItem{}, false
	}
	item := docsNormalizedItem{
		Title:    docsCleanInline(docsPickString(m, "title", "heading", "page_title", "section", "name")),
		ChunkID:  docsCleanInline(docsPickString(m, "chunk_id", "chunkId", "id", "doc_id", "path")),
		URL:      safeDocsHTTPURL(docsPickString(m, "url", "source_url", "sourceUrl", "doc_url", "docUrl", "link", "href")),
		Source:   docsCleanInline(docsPickString(m, "source", "sdk", "api", "product")),
		Language: docsCleanInline(docsPickString(m, "language", "lang")),
		Scope:    docsCleanInline(docsPickString(m, "scope", "category")),
		Snippet:  strings.TrimSpace(docsPickRawString(m, "snippet", "excerpt", "summary", "preview")),
		Content:  strings.TrimSpace(docsPickRawString(m, "content", "markdown", "body", "text")),
	}
	if item.Title == "" && item.ChunkID == "" && item.URL == "" && item.Snippet == "" && item.Content == "" {
		return docsNormalizedItem{}, false
	}
	return item, true
}

func docsParseTextItems(text string, tool string) ([]docsNormalizedItem, *docsNormalizedItem) {
	clean := strings.TrimSpace(strings.ReplaceAll(strings.ReplaceAll(text, "\r\n", "\n"), "\r", "\n"))
	if clean == "" {
		return nil, nil
	}
	if tool == "gemini_get_doc" {
		lines := strings.Split(clean, "\n")
		doc := &docsNormalizedItem{}
		bodyStart := 0
		for i, ln := range lines {
			t := strings.TrimSpace(ln)
			if t == "" {
				if bodyStart > 0 {
					bodyStart = i + 1
					break
				}
				continue
			}
			if m := docsMetaLineRe.FindStringSubmatch(t); len(m) == 3 {
				k := strings.ToLower(strings.ReplaceAll(strings.ReplaceAll(m[1], "-", "_"), " ", "_"))
				v := strings.Trim(strings.TrimSpace(m[2]), "`")
				switch k {
				case "chunk_id", "id":
					if doc.ChunkID == "" {
						doc.ChunkID = docsCleanInline(v)
					}
				case "url", "source_url", "doc_url", "link":
					if doc.URL == "" {
						doc.URL = safeDocsHTTPURL(v)
					}
				case "source", "sdk", "api":
					if doc.Source == "" {
						doc.Source = docsCleanInline(v)
					}
				case "language", "lang":
					if doc.Language == "" {
						doc.Language = docsCleanInline(v)
					}
				case "scope":
					if doc.Scope == "" {
						doc.Scope = docsCleanInline(v)
					}
				case "title":
					if doc.Title == "" {
						doc.Title = docsCleanInline(v)
					}
				}
				bodyStart = i + 1
				continue
			}
			if doc.Title == "" {
				if hm := docsHeadingLineRe.FindStringSubmatch(t); len(hm) == 2 {
					doc.Title = docsCleanInline(hm[1])
				}
			}
			break
		}
		if bodyStart > 0 && bodyStart < len(lines) {
			doc.Content = strings.TrimSpace(strings.Join(lines[bodyStart:], "\n"))
		} else {
			doc.Content = clean
		}
		return nil, doc
	}

	// Search results text: split on markdown headings or numbered items outside code fences.
	lines := strings.Split(clean, "\n")
	var sections [][]string
	var cur []string
	inFence := false
	for _, ln := range lines {
		t := strings.TrimSpace(ln)
		if strings.HasPrefix(t, "```") {
			inFence = !inFence
			cur = append(cur, ln)
			continue
		}
		if !inFence && (docsHeadingLineRe.MatchString(t) || docsNumberedLineRe.MatchString(t)) {
			if len(cur) > 0 {
				sections = append(sections, cur)
			}
			cur = []string{ln}
			continue
		}
		cur = append(cur, ln)
	}
	if len(cur) > 0 {
		sections = append(sections, cur)
	}

	var items []docsNormalizedItem
	for _, sec := range sections {
		if len(items) >= 20 {
			break
		}
		item := docsNormalizedItem{}
		var bodyLines []string
		fence := false
		for i, ln := range sec {
			t := strings.TrimSpace(ln)
			if strings.HasPrefix(t, "```") {
				fence = !fence
				bodyLines = append(bodyLines, ln)
				continue
			}
			if fence {
				bodyLines = append(bodyLines, ln)
				continue
			}
			if i == 0 {
				if hm := docsHeadingLineRe.FindStringSubmatch(t); len(hm) == 2 {
					heading := hm[1]
					if lm := docsMarkdownLinkRe.FindStringSubmatch(heading); len(lm) == 3 {
						item.Title = docsCleanInline(lm[1])
						item.URL = safeDocsHTTPURL(lm[2])
					} else {
						item.Title = docsCleanInline(heading)
					}
					continue
				}
				if nm := docsNumberedLineRe.FindStringSubmatch(t); len(nm) == 2 {
					heading := nm[1]
					if lm := docsMarkdownLinkRe.FindStringSubmatch(heading); len(lm) == 3 {
						item.Title = docsCleanInline(lm[1])
						item.URL = safeDocsHTTPURL(lm[2])
					} else {
						item.Title = docsCleanInline(heading)
					}
					continue
				}
			}
			if mm := docsMetaLineRe.FindStringSubmatch(t); len(mm) == 3 {
				k := strings.ToLower(strings.ReplaceAll(strings.ReplaceAll(mm[1], "-", "_"), " ", "_"))
				v := strings.Trim(strings.TrimSpace(mm[2]), "`")
				switch k {
				case "chunk_id", "id":
					if item.ChunkID == "" {
						item.ChunkID = docsCleanInline(v)
					}
				case "url", "source_url", "doc_url", "link":
					if item.URL == "" {
						item.URL = safeDocsHTTPURL(v)
					}
				case "source", "sdk", "api":
					if item.Source == "" {
						item.Source = docsCleanInline(v)
					}
				case "language", "lang":
					if item.Language == "" {
						item.Language = docsCleanInline(v)
					}
				case "scope":
					if item.Scope == "" {
						item.Scope = docsCleanInline(v)
					}
				case "title":
					if item.Title == "" {
						item.Title = docsCleanInline(v)
					}
				}
				continue
			}
			if item.ChunkID == "" {
				if cm := docsInlineChunkIDRe.FindStringSubmatch(t); len(cm) == 2 {
					item.ChunkID = docsCleanInline(cm[1])
				}
			}
			if item.URL == "" {
				if um := docsInlineURLRe.FindString(t); um != "" {
					item.URL = safeDocsHTTPURL(um)
				}
			}
			bodyLines = append(bodyLines, ln)
		}
		item.Snippet = strings.TrimSpace(strings.Join(bodyLines, "\n"))
		if item.Title != "" && (item.ChunkID != "" || item.URL != "" || item.Snippet != "") {
			items = append(items, item)
		}
	}
	if len(items) > 0 {
		return items, nil
	}
	return nil, nil
}

func normalizeDocsConnectorPayload(raw []byte, fallbackTool string, reqArgs map[string]any) docsNormalizedPayload {
	out := docsNormalizedPayload{
		Tool:   strings.TrimSpace(fallbackTool),
		Source: defaultDocsMCPSource,
		Truth:  "CLAIMED",
		Schema: SurfaceConnectorOutputSchema,
	}
	if reqArgs != nil {
		if q, ok := reqArgs["query"].(string); ok && strings.TrimSpace(q) != "" {
			out.Query = docsCleanInline(q)
		}
		if cid, ok := reqArgs["chunk_id"].(string); ok && strings.TrimSpace(cid) != "" && out.Query == "" {
			out.Query = docsCleanInline(cid)
		}
		if lang, ok := reqArgs["language"].(string); ok && strings.TrimSpace(lang) != "" {
			out.Language = docsCleanInline(lang)
		}
	}

	trimmed := strings.TrimSpace(string(raw))
	if trimmed == "" {
		return out
	}

	var top any
	if err := json.Unmarshal([]byte(trimmed), &top); err != nil {
		// Malformed or truncated JSON (e.g. truncated preview_json).
		if strings.HasPrefix(trimmed, "{") || strings.HasPrefix(trimmed, "[") {
			out.Malformed = true
			if strings.Contains(trimmed, SurfaceConnectorOutputSchema) {
				out.Truncated = true
				for _, m := range docsProvFieldRe.FindAllStringSubmatch(trimmed, 32) {
					switch m[1] {
					case "schema":
						out.Schema = m[2]
					case "tool":
						if out.Tool == "" {
							out.Tool = m[2]
						}
					case "truth":
						out.Truth = m[2]
					case "connector_sha256":
						out.ConnectorSHA256 = m[2]
					case "request_sha256":
						out.RequestSHA256 = m[2]
					case "response_sha256":
						out.ResponseSHA256 = m[2]
					}
				}
			}
			// Keep a bounded safe text excerpt if not pure envelope JSON.
			if !strings.Contains(trimmed, SurfaceConnectorOutputSchema) {
				out.Content = trimmed
			}
		} else {
			items, doc := docsParseTextItems(trimmed, out.Tool)
			out.Hits = items
			out.Doc = doc
			if len(items) == 0 && doc == nil {
				out.Content = trimmed
			}
		}
		if out.Tool == "" {
			out.Tool = "gemini_search_docs"
		}
		return out
	}

	var payload any = top
	var textFallback string

	// Unwrap world/connector-output/v1 envelope when present.
	if m, ok := top.(map[string]any); ok && docsPickString(m, "schema") == SurfaceConnectorOutputSchema {
		out.Schema = SurfaceConnectorOutputSchema
		if t := docsPickString(m, "tool"); t != "" {
			out.Tool = t
		}
		if tr := docsPickString(m, "truth"); tr != "" {
			out.Truth = tr
		}
		out.ConnectorSHA256 = docsPickString(m, "connector_sha256")
		out.RequestSHA256 = docsPickString(m, "request_sha256")
		out.ResponseSHA256 = docsPickString(m, "response_sha256")
		if res, exists := m["result"]; exists && res != nil {
			payload = res
		} else if rt := docsPickRawString(m, "result_text"); rt != "" {
			var parsed any
			if json.Unmarshal([]byte(strings.TrimSpace(rt)), &parsed) == nil {
				payload = parsed
			} else {
				textFallback = rt
				payload = nil
			}
		} else {
			payload = nil
		}
	}

	if out.Tool == "" {
		out.Tool = "gemini_search_docs"
	}

	// Unwrap standard MCP tools/call result (structuredContent or content: [{type:"text", text:"..."}]).
	if m, ok := payload.(map[string]any); ok {
		if sc, ok := m["structuredContent"].(map[string]any); ok {
			payload = sc
		} else if contentArr, ok := m["content"].([]any); ok {
			var parts []string
			for _, elem := range contentArr {
				cm, ok := elem.(map[string]any)
				if !ok {
					continue
				}
				if docsPickString(cm, "type") == "text" {
					if txt, ok := cm["text"].(string); ok && strings.TrimSpace(txt) != "" {
						parts = append(parts, txt)
					}
				}
			}
			if len(parts) > 0 {
				joined := strings.TrimSpace(strings.Join(parts, "\n\n"))
				var inner any
				if (strings.HasPrefix(joined, "{") || strings.HasPrefix(joined, "[")) && json.Unmarshal([]byte(joined), &inner) == nil {
					payload = inner
					textFallback = ""
				} else if strings.HasPrefix(joined, "{") || strings.HasPrefix(joined, "[") {
					out.Malformed = true
					textFallback = joined
					payload = nil
				} else {
					textFallback = joined
					payload = nil
				}
			} else {
				payload = nil
			}
		}
	}

	// Extract structured docs from JSON payload.
	switch p := payload.(type) {
	case []any:
		for _, elem := range p {
			if len(out.Hits) >= 20 {
				break
			}
			if em, ok := elem.(map[string]any); ok {
				if item, ok := docsNormalizeObjectItem(em); ok {
					out.Hits = append(out.Hits, item)
				}
			}
		}
	case map[string]any:
		if out.Query == "" {
			out.Query = docsCleanInline(docsPickString(p, "query", "chunk_id", "chunkId"))
		}
		if out.Language == "" {
			out.Language = docsCleanInline(docsPickString(p, "language", "lang"))
		}
		if t := docsCleanInline(docsPickString(p, "title", "heading")); t != "" {
			out.Title = t
		}

		// Check single-doc wrapper (doc / document / chunk).
		for _, k := range []string{"doc", "document", "chunk"} {
			if sub, ok := p[k].(map[string]any); ok {
				if item, ok := docsNormalizeObjectItem(sub); ok {
					out.Doc = &item
					break
				}
			}
		}

		// Check list container (results / hits / chunks / items / documents / docs / matches / adjacent_chunks / related).
		for _, k := range []string{"results", "hits", "chunks", "items", "documents", "docs", "matches", "adjacent_chunks", "related"} {
			if arr, ok := p[k].([]any); ok {
				for _, elem := range arr {
					if len(out.Hits) >= 20 {
						break
					}
					if em, ok := elem.(map[string]any); ok {
						if item, ok := docsNormalizeObjectItem(em); ok {
							out.Hits = append(out.Hits, item)
						}
					}
				}
				break
			}
		}

		// Direct single-doc object (e.g. gemini_get_doc returns {chunk_id, title, content, url, ...}).
		if out.Doc == nil && len(out.Hits) == 0 {
			if item, ok := docsNormalizeObjectItem(p); ok {
				if out.Tool == "gemini_get_doc" || item.Content != "" {
					out.Doc = &item
				} else {
					out.Hits = append(out.Hits, item)
				}
			}
		}
	}

	if len(out.Hits) == 0 && out.Doc == nil && textFallback != "" {
		items, doc := docsParseTextItems(textFallback, out.Tool)
		out.Hits = items
		out.Doc = doc
		if len(items) == 0 && doc == nil {
			out.Content = textFallback
		}
	}

	return out
}

func (n docsNormalizedPayload) toAILParams() map[string]any {
	params := map[string]any{
		"tool":             n.Tool,
		"query":            n.Query,
		"language":         n.Language,
		"source":           n.Source,
		"truth":            n.Truth,
		"schema":           n.Schema,
		"connector_sha256": n.ConnectorSHA256,
		"request_sha256":   n.RequestSHA256,
		"response_sha256":  n.ResponseSHA256,
		"truncated":        n.Truncated,
		"malformed":        n.Malformed,
	}
	if n.Title != "" {
		params["title"] = n.Title
	}
	if n.Content != "" {
		params["content"] = n.Content
	}
	if n.Doc != nil {
		params["doc"] = map[string]any{
			"title":    n.Doc.Title,
			"chunk_id": n.Doc.ChunkID,
			"url":      n.Doc.URL,
			"source":   n.Doc.Source,
			"language": n.Doc.Language,
			"scope":    n.Doc.Scope,
			"snippet":  n.Doc.Snippet,
			"content":  n.Doc.Content,
		}
	}
	hits := make([]map[string]any, 0, len(n.Hits))
	for _, h := range n.Hits {
		hits = append(hits, map[string]any{
			"title":    h.Title,
			"chunk_id": h.ChunkID,
			"url":      h.URL,
			"source":   h.Source,
			"language": h.Language,
			"scope":    h.Scope,
			"snippet":  h.Snippet,
			"content":  h.Content,
		})
	}
	params["hits"] = hits
	return params
}

// formatDocsMarkdownFallback mirrors apps/docs/app.ail's formatDocsMarkdown
// deterministically when no pinned AILANG binary is configured in a test harness.
func formatDocsMarkdownFallback(n docsNormalizedPayload) string {
	tool := docsCleanInline(n.Tool)
	if tool == "" {
		tool = "gemini_search_docs"
	}
	isGetDoc := tool == "gemini_get_doc"
	heading := docsCleanInline(n.Title)
	if heading == "" && isGetDoc && n.Doc != nil && n.Doc.Title != "" {
		heading = docsCleanInline(n.Doc.Title)
	}
	if heading == "" && isGetDoc && n.Query != "" {
		heading = "Gemini Doc: " + n.Query
	}
	if heading == "" && n.Query != "" {
		heading = "Gemini Docs: " + n.Query
	}
	if heading == "" {
		heading = "Gemini & Dev Docs"
	}

	var parts []string
	parts = append(parts, "# "+heading)

	queryLabel := "Query"
	resultLabel := fmt.Sprintf("%d", len(n.Hits))
	if isGetDoc {
		queryLabel = "Chunk ID"
		resultLabel = "Document"
	}
	metaRows := []string{
		"| Field | Value |",
		"| --- | --- |",
		fmt.Sprintf("| Tool | `%s` |", docsEscapeTableCell(tool)),
	}
	if n.Query != "" {
		metaRows = append(metaRows, fmt.Sprintf("| %s | `%s` |", queryLabel, docsEscapeTableCell(n.Query)))
	}
	if n.Language != "" {
		metaRows = append(metaRows, fmt.Sprintf("| Language | `%s` |", docsEscapeTableCell(n.Language)))
	}
	if n.Source != "" {
		metaRows = append(metaRows, fmt.Sprintf("| Source | `%s` |", docsEscapeTableCell(n.Source)))
	}
	metaRows = append(metaRows, fmt.Sprintf("| Results | `%s` |", docsEscapeTableCell(resultLabel)))
	if n.Truth != "" {
		metaRows = append(metaRows, fmt.Sprintf("| Truth | `%s` |", docsEscapeTableCell(n.Truth)))
	}
	parts = append(parts, strings.Join(metaRows, "\n"))

	if n.Truncated && n.Malformed {
		parts = append(parts, "> **Note:** The source payload was truncated and malformed; showing recovered content below.")
	} else if n.Truncated {
		parts = append(parts, "> **Note:** The source payload was truncated at the preview limit; showing recovered content below.")
	} else if n.Malformed {
		parts = append(parts, "> **Note:** The source payload was not valid structured JSON; showing recovered content below.")
	}

	formatItemMeta := func(it docsNormalizedItem, fallbackCID, fallbackLang string) string {
		var lines []string
		cid := it.ChunkID
		if cid == "" {
			cid = fallbackCID
		}
		lang := it.Language
		if lang == "" {
			lang = fallbackLang
		}
		if cid != "" {
			lines = append(lines, fmt.Sprintf("- **Chunk ID:** `%s`", docsEscapeCodeSpan(cid)))
		}
		if it.Source != "" {
			lines = append(lines, fmt.Sprintf("- **Source:** `%s`", docsEscapeCodeSpan(it.Source)))
		}
		if lang != "" {
			lines = append(lines, fmt.Sprintf("- **Language:** `%s`", docsEscapeCodeSpan(lang)))
		}
		if it.Scope != "" {
			lines = append(lines, fmt.Sprintf("- **Scope:** `%s`", docsEscapeCodeSpan(it.Scope)))
		}
		if safeURL := safeDocsHTTPURL(it.URL); safeURL != "" {
			lines = append(lines, fmt.Sprintf("- **Source URL:** [%s](%s)", docsEscapeLinkLabel(safeURL), safeURL))
		}
		return strings.Join(lines, "\n")
	}

	formatHitSection := func(it docsNormalizedItem, idx int) string {
		title := it.Title
		if title == "" {
			title = it.ChunkID
		}
		if title == "" {
			title = fmt.Sprintf("Result %d", idx)
		}
		meta := formatItemMeta(it, "", "")
		body := it.Content
		if body == "" {
			body = it.Snippet
		}
		if body == "" {
			body = "_No excerpt available._"
		}
		if meta != "" {
			return fmt.Sprintf("## %d. %s\n\n%s\n\n%s", idx, docsCleanInline(title), meta, body)
		}
		return fmt.Sprintf("## %d. %s\n\n%s", idx, docsCleanInline(title), body)
	}

	if n.Doc != nil {
		meta := formatItemMeta(*n.Doc, n.Query, n.Language)
		body := n.Doc.Content
		if body == "" {
			body = n.Doc.Snippet
		}
		if body == "" {
			body = n.Content
		}
		if body == "" {
			body = "_No document body returned._"
		}
		var docBlock string
		if meta != "" {
			docBlock = meta + "\n\n" + body
		} else {
			docBlock = body
		}
		if len(n.Hits) > 0 {
			var rel []string
			for i, h := range n.Hits {
				rel = append(rel, formatHitSection(h, i+1))
			}
			docBlock += "\n\n## Related Chunks\n\n" + strings.Join(rel, "\n\n---\n\n")
		}
		parts = append(parts, docBlock)
	} else if len(n.Hits) > 0 {
		var secs []string
		for i, h := range n.Hits {
			secs = append(secs, formatHitSection(h, i+1))
		}
		parts = append(parts, strings.Join(secs, "\n\n---\n\n"))
	} else if n.Content != "" {
		parts = append(parts, n.Content)
	} else {
		parts = append(parts, "_No matching documentation chunks were returned for this query._")
	}

	parts = append(parts, "---")

	var cites []string
	addCite := func(it docsNormalizedItem, idx int) {
		safeURL := safeDocsHTTPURL(it.URL)
		if it.ChunkID == "" && safeURL == "" && it.Source == "" {
			return
		}
		title := it.Title
		if title == "" {
			title = it.ChunkID
		}
		if title == "" {
			title = fmt.Sprintf("Result %d", idx)
		}
		line := fmt.Sprintf("%d. **%s**", idx, docsEscapeLinkLabel(title))
		if it.Source != "" {
			line += fmt.Sprintf(" (%s)", docsEscapeLinkLabel(it.Source))
		}
		if it.ChunkID != "" {
			line += fmt.Sprintf(" — `%s`", docsEscapeCodeSpan(it.ChunkID))
		}
		if safeURL != "" {
			line += fmt.Sprintf(" — [%s](%s)", docsEscapeLinkLabel(safeURL), safeURL)
		}
		cites = append(cites, line)
	}
	nextIdx := 1
	if n.Doc != nil {
		addCite(*n.Doc, nextIdx)
		nextIdx++
	}
	for _, h := range n.Hits {
		addCite(h, nextIdx)
		nextIdx++
	}
	if len(cites) > 0 {
		parts = append(parts, "## Citations\n\n"+strings.Join(cites, "\n"))
	} else {
		parts = append(parts, "## Citations\n\n_No citations recorded._")
	}

	var prov []string
	if n.Schema != "" {
		prov = append(prov, fmt.Sprintf("- **Schema:** `%s`", docsEscapeCodeSpan(n.Schema)))
	}
	if n.Truth != "" {
		prov = append(prov, fmt.Sprintf("- **Truth:** `%s`", docsEscapeCodeSpan(n.Truth)))
	}
	if n.ConnectorSHA256 != "" {
		prov = append(prov, fmt.Sprintf("- **Connector SHA-256:** `%s`", docsEscapeCodeSpan(n.ConnectorSHA256)))
	}
	if n.RequestSHA256 != "" {
		prov = append(prov, fmt.Sprintf("- **Request SHA-256:** `%s`", docsEscapeCodeSpan(n.RequestSHA256)))
	}
	if n.ResponseSHA256 != "" {
		prov = append(prov, fmt.Sprintf("- **Response SHA-256:** `%s`", docsEscapeCodeSpan(n.ResponseSHA256)))
	}
	if len(prov) > 0 {
		parts = append(parts, "---\n\n## Provenance\n\n"+strings.Join(prov, "\n"))
	}

	return strings.Join(parts, "\n\n") + "\n"
}

// formatDocsConnectorMarkdown unwraps a docs connector payload (including
// world/connector-output/v1 envelopes) and formats a structured Markdown
// document suitable for Document Studio, executing apps/docs/app.ail first
// when a pinned AILANG binary is available.
func (d *Daemon) formatDocsConnectorMarkdown(ctx context.Context, raw []byte, fallbackTool string, reqArgs map[string]any) string {
	norm := normalizeDocsConnectorPayload(raw, fallbackTool, reqArgs)
	if d != nil {
		if bin := d.resolveAssistantAilangBin(); bin != "" {
			if resp, err := worldappail.Run(ctx, bin, d.appsDir, worldappail.Request{
				App:    "docs",
				Action: "format_results",
				Params: norm.toAILParams(),
			}); err == nil && resp.OK && strings.TrimSpace(resp.SummaryMarkdown) != "" {
				return strings.TrimRight(resp.SummaryMarkdown, "\n") + "\n"
			}
		}
	}
	return formatDocsMarkdownFallback(norm)
}
