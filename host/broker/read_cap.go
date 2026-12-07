package broker

import (
	"encoding/json"
	"fmt"
	"strings"
	"unicode/utf8"
)

const defaultReadMaxChars = 40000

type readSliceOptions struct {
	hasOffsetLine bool
	offsetLine    int
	hasLimitLines bool
	limitLines    int
	allowTruncate bool
}

// truncateRunes returns the prefix of s containing at most maxRunes UTF-8 runes.
func truncateRunes(s string, maxRunes int) string {
	if maxRunes <= 0 {
		return ""
	}
	count := 0
	for i := range s {
		if count == maxRunes {
			return s[:i]
		}
		count++
	}
	return s
}

// applyReadSliceAndCap applies optional broker-side line slicing (offset_line /
// limit_lines) and optional truncation (allow_truncate) before/at max_chars.
// When none of offset_line, limit_lines, or allow_truncate are active, it
// delegates directly to capReadResponse for 100% backwards-compatible output.
func applyReadSliceAndCap(resp, request map[string]json.RawMessage, cap int, opts readSliceOptions) map[string]json.RawMessage {
	if !opts.hasOffsetLine && !opts.hasLimitLines && !opts.allowTruncate {
		return capReadResponse(resp, request, cap)
	}
	var content string
	_ = json.Unmarshal(resp["content"], &content)
	fullChars := utf8.RuneCountInString(content)

	var lines []string
	if content != "" {
		lines = strings.SplitAfter(content, "\n")
		if len(lines) > 0 && lines[len(lines)-1] == "" {
			lines = lines[:len(lines)-1]
		}
	}
	totalLines := len(lines)

	startLine := 1
	if opts.hasOffsetLine {
		startLine = opts.offsetLine
	}

	var sliced string
	var endLine int
	if opts.hasOffsetLine || opts.hasLimitLines {
		if startLine <= totalLines {
			startIdx := startLine - 1
			endIdx := totalLines
			if opts.hasLimitLines && opts.limitLines > 0 && startIdx+opts.limitLines < endIdx {
				endIdx = startIdx + opts.limitLines
			}
			sliced = strings.Join(lines[startIdx:endIdx], "")
			endLine = startLine + (endIdx - startIdx) - 1
		} else {
			sliced = ""
			endLine = 0
		}
	} else {
		sliced = content
		if totalLines > 0 {
			endLine = totalLines
		}
	}

	truncated := false
	if utf8.RuneCountInString(sliced) > cap {
		if opts.allowTruncate {
			sliced = truncateRunes(sliced, cap)
			truncated = true
		} else {
			slicedResp := make(map[string]json.RawMessage, len(resp))
			for k, v := range resp {
				slicedResp[k] = v
			}
			slicedResp["content"], _ = json.Marshal(sliced)
			slicedReq := make(map[string]json.RawMessage, len(request)+1)
			for k, v := range request {
				slicedReq[k] = v
			}
			slicedReq["offset"], _ = json.Marshal(startLine)
			return capReadResponse(slicedResp, slicedReq, cap)
		}
	}

	resp["content"], _ = json.Marshal(sliced)
	resp["start_line"], _ = json.Marshal(startLine)
	resp["end_line"], _ = json.Marshal(endLine)
	resp["total_lines"], _ = json.Marshal(totalLines)
	resp["total_chars"], _ = json.Marshal(fullChars)
	resp["truncated"], _ = json.Marshal(truncated)
	return resp
}

// capReadResponse withholds content only after the read has happened. Returning
// a normal response preserves its one charged, committed Workspace.Read effect.
func capReadResponse(resp, request map[string]json.RawMessage, cap int) map[string]json.RawMessage {
	var content, path string
	_ = json.Unmarshal(resp["content"], &content)
	if utf8.RuneCountInString(content) <= cap {
		return resp
	}
	_ = json.Unmarshal(request["path"], &path)
	offset := 1
	_ = json.Unmarshal(request["offset"], &offset)
	if offset < 1 {
		offset = 1
	}
	// Retain newline characters in the measurement, without inventing an
	// additional line for a trailing newline. Plan only the returned range.
	lines := strings.SplitAfter(content, "\n")
	if lines[len(lines)-1] == "" {
		lines = lines[:len(lines)-1]
	}
	var next []string
	for i := 0; i < len(lines); {
		if utf8.RuneCountInString(lines[i]) > cap {
			next = append(next, fmt.Sprintf("line %d cannot be read whole yet; workspace-search will return a window of it (M2)", offset+i))
			i++
			continue
		}
		start, count := i, 0
		for i < len(lines) {
			n := utf8.RuneCountInString(lines[i])
			if count+n > cap {
				break
			}
			count += n
			i++
		}
		next = append(next, fmt.Sprintf("ailang-read {path: %q, offset: %d, limit: %d}", path, offset+start, i-start))
	}
	msg := fmt.Sprintf("refused: %s is %d characters over %d lines; the cap is %d\n  why: one read may not exceed max_chars (default 40,000) so the result fits the agent's context\n  next: %s", path, utf8.RuneCountInString(content), len(lines), cap, strings.Join(next, ", then "))
	refused, _ := json.Marshal(msg)
	return map[string]json.RawMessage{"ok": json.RawMessage("false"), "refused": refused}
}
