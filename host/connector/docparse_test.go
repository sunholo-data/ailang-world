package connector

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
)

func writeFakeDocparseScript(t *testing.T, dir string) string {
	t.Helper()
	script := `#!/bin/sh
set -eu
if [ "${1:-}" = "convert" ]; then
  echo "error: docparse has no 'convert' subcommand; use --convert" >&2
  exit 2
fi
if [ "${1:-}" = "fail.txt" ]; then
  echo "parse failure on fail.txt" >&2
  exit 2
fi
in_file="$1"
shift
out_file=""
out_dir=""
ref=""
fmt=""
while [ "$#" -gt 0 ]; do
  case "$1" in
    --convert)
      out_file="$2"
      shift 2
      ;;
    --output-dir)
      out_dir="$2"
      shift 2
      ;;
    --reference-doc)
      ref="$2"
      shift 2
      ;;
    --format)
      fmt="$2"
      shift 2
      ;;
    *)
      shift
      ;;
  esac
done
if [ -n "$out_file" ]; then
  if [ -n "$ref" ]; then
    printf 'converted:%s:ref=%s:fmt=%s\n' "$(cat "$in_file")" "$(cat "$ref")" "$fmt" > "$out_file"
  else
    printf 'converted:%s\n' "$(cat "$in_file")" > "$out_file"
  fi
  printf '{"converted":true,"input":"%s","output":"%s","cwd":"%s"}\n' "$in_file" "$out_file" "$(pwd)"
  exit 0
fi
if [ -z "$out_dir" ] || [ ! -d "$out_dir" ]; then
  echo "error: missing --output-dir" >&2
  exit 2
fi
content="$(cat "$in_file")"
printf '{"parsed":true,"path":"%s","format":"%s","content":"%s","ambient":"%s"}\n' "$in_file" "$fmt" "$content" "${AMBIENT_DOCPARSE_SECRET:-}"
`
	binPath := filepath.Join(dir, "docparse")
	if err := os.WriteFile(binPath, []byte(script), 0o755); err != nil {
		t.Fatal(err)
	}
	return binPath
}

func sha256Hex(b []byte) string {
	sum := sha256.Sum256(b)
	return "sha256:" + hex.EncodeToString(sum[:])
}

func loadDocparseTestGateway(t *testing.T, readBudget, convertBudget int) *Gateway {
	t.Helper()
	manifestPath := filepath.Join("..", "..", "apps", "docparse", "docparse.connector.json")
	cfg, err := LoadConfig(manifestPath, "")
	if err != nil {
		t.Fatal(err)
	}
	grants := []Grant{{Scope: "connector:docparse:read", Budget: readBudget}}
	if convertBudget > 0 {
		grants = append(grants, Grant{Scope: "connector:docparse:convert", Budget: convertBudget})
	}
	gw, err := NewGateway([]*Config{cfg}, grants)
	if err != nil {
		t.Fatal(err)
	}
	return gw
}

func TestDocparseParseConfigAndManifest(t *testing.T) {
	// parse and formats must be read; convert must be write or draft.
	badConfigs := []struct {
		name string
		raw  string
		sub  string
	}{
		{
			name: "parse as write",
			raw:  `{"schema":"world/connector/v1","name":"docparse","transport":"docparse","tools":{"parse":{"mode":"write"}}}`,
			sub:  `must have mode "read"`,
		},
		{
			name: "formats as write",
			raw:  `{"schema":"world/connector/v1","name":"docparse","transport":"docparse","tools":{"formats":{"mode":"write"}}}`,
			sub:  `must have mode "read"`,
		},
		{
			name: "convert as read",
			raw:  `{"schema":"world/connector/v1","name":"docparse","transport":"docparse","tools":{"convert":{"mode":"read"}}}`,
			sub:  `must have mode "write" or "draft"`,
		},
	}
	for _, tc := range badConfigs {
		t.Run(tc.name, func(t *testing.T) {
			_, err := ParseConfig([]byte(tc.raw))
			if err == nil || !strings.Contains(err.Error(), tc.sub) {
				t.Fatalf("got err=%v, want substring %q", err, tc.sub)
			}
		})
	}

	manifestPath := filepath.Join("..", "..", "apps", "docparse", "docparse.connector.json")
	cfg, err := LoadConfig(manifestPath, "")
	if err != nil {
		t.Fatalf("LoadConfig(%s): %v", manifestPath, err)
	}
	if cfg.Name != "docparse" || cfg.Transport != TransportDocparse {
		t.Fatalf("unexpected manifest header: name=%q transport=%q", cfg.Name, cfg.Transport)
	}
	if cfg.Tools["parse"].Mode != ModeRead || cfg.Tools["formats"].Mode != ModeRead || cfg.Tools["convert"].Mode != ModeWrite {
		t.Fatalf("unexpected tool modes: %+v", cfg.Tools)
	}
}

func TestDocparseFormatsIncludesEngineeringCADTelemetry(t *testing.T) {
	gw := loadDocparseTestGateway(t, 5, 0)
	rec, err := gw.Call(context.Background(), EpisodeContext{EpisodeID: "ep-fmt"}, "docparse", "formats", nil)
	if err != nil {
		t.Fatalf("formats: %v", err)
	}
	if rec.Truth != TruthClaimed {
		t.Fatalf("expected TruthClaimed, got %q", rec.Truth)
	}
	var payload struct {
		Formats []string `json:"formats"`
		Mode    string   `json:"mode"`
	}
	if err := json.Unmarshal([]byte(rec.Response), &payload); err != nil {
		t.Fatalf("unmarshal formats: %v (%s)", err, rec.Response)
	}
	if payload.Mode != "offline-deterministic" {
		t.Fatalf("unexpected mode %q", payload.Mode)
	}
	want := []string{
		"pdf", "docx", "pptx", "xlsx", "xls", "csv", "tsv",
		"dxf", "idf", "ifc", "json", "step", "stp", "fcstd", "ply", "sec", "xml", "ies",
		"eml", "mbox", "ics",
		"html", "htm", "xhtml", "md", "txt", "rtf", "odt", "odp", "ods", "epub",
	}
	have := make(map[string]bool, len(payload.Formats))
	for _, f := range payload.Formats {
		have[f] = true
	}
	for _, w := range want {
		if !have[w] {
			t.Errorf("missing expected format %q in %v", w, payload.Formats)
		}
	}
}

func TestDocparseEndToEndConfinementAndTools(t *testing.T) {
	binDir := t.TempDir()
	writeFakeDocparseScript(t, binDir)
	t.Setenv("PATH", binDir+string(os.PathListSeparator)+os.Getenv("PATH"))
	t.Setenv("AMBIENT_DOCPARSE_SECRET", "sk-must-not-leak-to-docparse")

	worktree := t.TempDir()
	outside := t.TempDir()

	// Create valid files inside worktree.
	docsDir := filepath.Join(worktree, "docs")
	if err := os.MkdirAll(docsDir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(docsDir, "report.txt"), []byte("hello-world"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(worktree, "fail.txt"), []byte("boom"), 0o600); err != nil {
		t.Fatal(err)
	}

	// Create outside file + escaping symlinks inside worktree.
	outsideFile := filepath.Join(outside, "secret.txt")
	if err := os.WriteFile(outsideFile, []byte("top-secret-outside"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(outsideFile, filepath.Join(worktree, "escape-link.txt")); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(outside, filepath.Join(worktree, "escape-dir")); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(filepath.Join(docsDir, "report.txt"), filepath.Join(worktree, "existing-out-link.txt")); err != nil {
		t.Fatal(err)
	}

	// Read-only gateway first: convert must be refused without explicit write grant.
	readOnlyGW := loadDocparseTestGateway(t, 20, 0)
	epCtx := EpisodeContext{EpisodeID: "ep-doc", Worktree: worktree}

	if _, err := readOnlyGW.Call(context.Background(), epCtx, "docparse", "convert", map[string]any{
		"input":  "docs/report.txt",
		"output": "out/report.md",
	}); err == nil || !strings.Contains(err.Error(), "not granted") {
		t.Fatalf("expected convert to require explicit write grant, got %v", err)
	}

	// Full gateway with both read and explicit convert write grant.
	gw := loadDocparseTestGateway(t, 30, 15)

	// 1. parse valid worktree-relative file succeeds, returns structured JSON & strips ambient env.
	rec, err := gw.Call(context.Background(), epCtx, "docparse", "parse", map[string]any{
		"path":   "docs/report.txt",
		"format": "json",
	})
	if err != nil {
		t.Fatalf("parse valid file: %v", err)
	}
	var parseRes docparseParseResult
	if err := json.Unmarshal([]byte(rec.Response), &parseRes); err != nil {
		t.Fatalf("unmarshal parse response: %v (%s)", err, rec.Response)
	}
	if parseRes.Path != "docs/report.txt" || parseRes.SourceSHA256 != sha256Hex([]byte("hello-world")) {
		t.Fatalf("unexpected parse header: %+v", parseRes)
	}
	if !reflect.DeepEqual(parseRes.Flags, []string{"--format", "json"}) {
		t.Fatalf("unexpected parse flags: %v", parseRes.Flags)
	}
	if parseRes.TotalLines != 1 || parseRes.StartLine != 1 || parseRes.EndLine != 1 || parseRes.Truncated || parseRes.Cached {
		t.Fatalf("unexpected parse metadata: %+v", parseRes)
	}
	var inner struct {
		Parsed  bool   `json:"parsed"`
		Path    string `json:"path"`
		Format  string `json:"format"`
		Content string `json:"content"`
		Ambient string `json:"ambient"`
	}
	if err := json.Unmarshal([]byte(parseRes.Content), &inner); err != nil {
		t.Fatalf("unmarshal inner parse output: %v (%s)", err, parseRes.Content)
	}
	if !inner.Parsed || inner.Path != "docs/report.txt" || inner.Format != "json" || inner.Content != "hello-world" {
		t.Fatalf("unexpected inner parse result: %+v", inner)
	}
	if inner.Ambient != "" {
		t.Fatalf("ambient secret leaked into docparse subprocess: %q", inner.Ambient)
	}

	// 2. convert valid worktree-relative input -> nested output succeeds and returns structured JSON.
	rec, err = gw.Call(context.Background(), epCtx, "docparse", "convert", map[string]any{
		"input":  "docs/report.txt",
		"output": "out/nested/deep/converted.md",
	})
	if err != nil {
		t.Fatalf("convert valid files: %v", err)
	}
	var convRes docparseConvertResult
	if err := json.Unmarshal([]byte(rec.Response), &convRes); err != nil {
		t.Fatalf("unmarshal convert response: %v (%s)", err, rec.Response)
	}
	convertedBytes, err := os.ReadFile(filepath.Join(worktree, "out", "nested", "deep", "converted.md"))
	if err != nil {
		t.Fatalf("expected converted file in worktree: %v", err)
	}
	if strings.TrimSpace(string(convertedBytes)) != "converted:hello-world" {
		t.Fatalf("unexpected converted content: %q", string(convertedBytes))
	}
	if convRes.Input != "docs/report.txt" || convRes.Output != "out/nested/deep/converted.md" {
		t.Fatalf("unexpected convert paths: %+v", convRes)
	}
	if convRes.SourceSHA256 != sha256Hex([]byte("hello-world")) || convRes.OutputSHA256 != sha256Hex(convertedBytes) || convRes.Size != int64(len(convertedBytes)) {
		t.Fatalf("unexpected convert hashes/size: %+v", convRes)
	}

	// 3. Unknown tool is refused by allowlist.
	if _, err := gw.Call(context.Background(), epCtx, "docparse", "exec_shell", nil); err == nil || !strings.Contains(err.Error(), "not allowlisted") {
		t.Fatalf("expected unknown tool refusal, got %v", err)
	}

	// 4. Security refusals: path traversal, absolute path, symlink escapes, flag injection.
	refusals := []struct {
		name string
		tool string
		args map[string]any
		sub  string
	}{
		{"parse traversal", "parse", map[string]any{"path": "../etc/passwd"}, `".."`},
		{"parse nested traversal", "parse", map[string]any{"path": "docs/../../etc/passwd"}, `".."`},
		{"parse absolute", "parse", map[string]any{"path": "/etc/passwd"}, "relative path"},
		{"parse symlink escape", "parse", map[string]any{"path": "escape-link.txt"}, "escapes episode worktree"},
		{"parse flag injection", "parse", map[string]any{"path": "--ai"}, "must not start with '-'"},
		{"parse bad format flag", "parse", map[string]any{"path": "docs/report.txt", "format": "--ai"}, "must not start with '-'"},
		{"parse directory", "parse", map[string]any{"path": "docs"}, "regular file"},
		{"convert input traversal", "convert", map[string]any{"input": "../etc/passwd", "output": "out/a.md"}, `".."`},
		{"convert output traversal", "convert", map[string]any{"input": "docs/report.txt", "output": "../escape.md"}, `".."`},
		{"convert output absolute", "convert", map[string]any{"input": "docs/report.txt", "output": "/tmp/escape.md"}, "relative path"},
		{"convert output symlink dir escape", "convert", map[string]any{"input": "docs/report.txt", "output": "escape-dir/out.md"}, "escapes episode worktree"},
		{"convert output through symlink", "convert", map[string]any{"input": "docs/report.txt", "output": "existing-out-link.txt"}, "symlink"},
	}
	for _, tc := range refusals {
		t.Run(tc.name, func(t *testing.T) {
			_, err := gw.Call(context.Background(), epCtx, "docparse", tc.tool, tc.args)
			if err == nil || !strings.Contains(err.Error(), tc.sub) {
				t.Fatalf("got err=%v, want substring %q", err, tc.sub)
			}
		})
	}

	// 5. Subprocess non-zero exit propagates bounded stderr cleanly.
	_, err = gw.Call(context.Background(), epCtx, "docparse", "parse", map[string]any{"path": "fail.txt"})
	if err == nil || !strings.Contains(err.Error(), "parse failure on fail.txt") {
		t.Fatalf("expected stderr detail on failure, got %v", err)
	}
}

func TestDocparseParseFlagsSlicingAndCaching(t *testing.T) {
	worktree := t.TempDir()
	specPath := filepath.Join(worktree, "spec.pdf")
	if err := os.WriteFile(specPath, []byte("spec-v1"), 0o600); err != nil {
		t.Fatal(err)
	}

	gw := loadDocparseTestGateway(t, 100, 0)
	var calls atomic.Int32
	var lastArgs []string
	var mu sync.Mutex
	gw.SetDocparseRunner(func(ctx context.Context, workdir string, args []string) (string, error) {
		calls.Add(1)
		mu.Lock()
		lastArgs = append([]string(nil), args...)
		mu.Unlock()
		return "line1\nline2\nline3\nline4\nline5\n", nil
	})

	epCtx := EpisodeContext{EpisodeID: "ep-slice", Worktree: worktree}

	// 1. Valid flags + first slice (lines 1..2) -> cache miss.
	rec, err := gw.Call(context.Background(), epCtx, "docparse", "parse", map[string]any{
		"path":               "spec.pdf",
		"format":             "markdown",
		"max_table_rows":     250,
		"deep":               true,
		"no_attachment_data": true,
		"pdf_backend":        "pdftotext",
		"offset_lines":       1,
		"limit_lines":        2,
	})
	if err != nil {
		t.Fatalf("parse slice 1: %v", err)
	}
	var r1 docparseParseResult
	if err := json.Unmarshal([]byte(rec.Response), &r1); err != nil {
		t.Fatal(err)
	}
	if len(lastArgs) < 3 || lastArgs[0] != "spec.pdf" || lastArgs[1] != "--output-dir" || lastArgs[2] == "" {
		t.Fatalf("expected <path> --output-dir <tempDir> prefix, got %v", lastArgs)
	}
	wantFlags := []string{"--format", "markdown", "--max-table-rows", "250", "--deep", "--no-attachment-data", "--pdf-backend", "pdftotext"}
	if !reflect.DeepEqual(lastArgs[3:], wantFlags) {
		t.Fatalf("CLI flag args = %v, want %v", lastArgs[3:], wantFlags)
	}
	if !reflect.DeepEqual(r1.Flags, wantFlags) {
		t.Fatalf("result Flags = %v, want %v (must not leak --output-dir)", r1.Flags, wantFlags)
	}
	if r1.Cached || r1.TotalLines != 5 || r1.StartLine != 1 || r1.EndLine != 2 || !r1.Truncated || r1.Content != "line1\nline2" {
		t.Fatalf("unexpected slice 1 result: %+v", r1)
	}
	if calls.Load() != 1 {
		t.Fatalf("expected 1 runner invocation, got %d", calls.Load())
	}

	// 2. Second slice (lines 3..5) with same flags & file -> cache HIT, runner NOT invoked!
	rec, err = gw.Call(context.Background(), epCtx, "docparse", "parse", map[string]any{
		"path":               "spec.pdf",
		"format":             "markdown",
		"max_table_rows":     250,
		"deep":               true,
		"no_attachment_data": true,
		"pdf_backend":        "pdftotext",
		"offset_lines":       3,
		"limit_lines":        3,
	})
	if err != nil {
		t.Fatalf("parse slice 2: %v", err)
	}
	var r2 docparseParseResult
	if err := json.Unmarshal([]byte(rec.Response), &r2); err != nil {
		t.Fatal(err)
	}
	if !r2.Cached || r2.TotalLines != 5 || r2.StartLine != 3 || r2.EndLine != 5 || r2.Truncated || r2.Content != "line3\nline4\nline5" {
		t.Fatalf("unexpected slice 2 result: %+v", r2)
	}
	if calls.Load() != 1 {
		t.Fatalf("expected cache hit with still 1 runner invocation, got %d", calls.Load())
	}

	// 3. Offset beyond EOF returns empty content without error and still hits cache.
	rec, err = gw.Call(context.Background(), epCtx, "docparse", "parse", map[string]any{
		"path":               "spec.pdf",
		"format":             "markdown",
		"max_table_rows":     250,
		"deep":               true,
		"no_attachment_data": true,
		"pdf_backend":        "pdftotext",
		"offset_lines":       50,
		"limit_lines":        10,
	})
	if err != nil {
		t.Fatalf("parse past EOF: %v", err)
	}
	var rEOF docparseParseResult
	if err := json.Unmarshal([]byte(rec.Response), &rEOF); err != nil {
		t.Fatal(err)
	}
	if !rEOF.Cached || rEOF.TotalLines != 5 || rEOF.StartLine != 0 || rEOF.EndLine != 0 || rEOF.Content != "" || rEOF.Truncated {
		t.Fatalf("unexpected past-EOF result: %+v", rEOF)
	}

	// 4. Changing flags causes cache miss.
	rec, err = gw.Call(context.Background(), epCtx, "docparse", "parse", map[string]any{
		"path":        "spec.pdf",
		"pdf_backend": "auto-local",
	})
	if err != nil {
		t.Fatalf("parse auto-local: %v", err)
	}
	var r3 docparseParseResult
	if err := json.Unmarshal([]byte(rec.Response), &r3); err != nil {
		t.Fatal(err)
	}
	if r3.Cached || calls.Load() != 2 {
		t.Fatalf("expected cache miss on different flags, got cached=%v calls=%d", r3.Cached, calls.Load())
	}

	// 5. Modifying source file content invalidates cache (content-addressed by sha256).
	if err := os.WriteFile(specPath, []byte("spec-v2-modified"), 0o600); err != nil {
		t.Fatal(err)
	}
	rec, err = gw.Call(context.Background(), epCtx, "docparse", "parse", map[string]any{
		"path":        "spec.pdf",
		"pdf_backend": "auto-local",
	})
	if err != nil {
		t.Fatalf("parse modified file: %v", err)
	}
	var r4 docparseParseResult
	if err := json.Unmarshal([]byte(rec.Response), &r4); err != nil {
		t.Fatal(err)
	}
	if r4.Cached || calls.Load() != 3 || r4.SourceSHA256 != sha256Hex([]byte("spec-v2-modified")) {
		t.Fatalf("expected cache miss on modified file, got %+v calls=%d", r4, calls.Load())
	}

	// 6. Flag validation refusals (especially paid/network pdf_backend).
	badCases := []struct {
		name string
		args map[string]any
		sub  string
	}{
		{"pdf_backend ai", map[string]any{"path": "spec.pdf", "pdf_backend": "ai"}, "auto-local"},
		{"pdf_backend gemini", map[string]any{"path": "spec.pdf", "pdf_backend": "gemini"}, "auto-local"},
		{"max_table_rows zero", map[string]any{"path": "spec.pdf", "max_table_rows": 0}, "between 1 and 10000"},
		{"max_table_rows too large", map[string]any{"path": "spec.pdf", "max_table_rows": 10001}, "between 1 and 10000"},
		{"max_table_rows float", map[string]any{"path": "spec.pdf", "max_table_rows": 12.5}, "integer"},
		{"deep bad bool", map[string]any{"path": "spec.pdf", "deep": "definitely"}, "boolean"},
		{"offset_lines zero", map[string]any{"path": "spec.pdf", "offset_lines": 0}, "between 1"},
		{"limit_lines zero", map[string]any{"path": "spec.pdf", "limit_lines": 0}, "between 1 and 2000"},
		{"limit_lines too large", map[string]any{"path": "spec.pdf", "limit_lines": 2001}, "between 1 and 2000"},
	}
	for _, tc := range badCases {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := gw.Call(context.Background(), epCtx, "docparse", "parse", tc.args); err == nil || !strings.Contains(err.Error(), tc.sub) {
				t.Fatalf("got err=%v, want substring %q", err, tc.sub)
			}
		})
	}
}

func TestDocparseCacheLRUEvictionAndConcurrency(t *testing.T) {
	c := newDocparseCache(3)
	k1 := docparseCacheKey{sourceSHA256: "s1"}
	k2 := docparseCacheKey{sourceSHA256: "s2"}
	k3 := docparseCacheKey{sourceSHA256: "s3"}
	k4 := docparseCacheKey{sourceSHA256: "s4"}

	c.Put(k1, "v1")
	c.Put(k2, "v2")
	c.Put(k3, "v3")
	// Touch k1 so k2 becomes least-recently-used.
	if v, ok := c.Get(k1); !ok || v != "v1" {
		t.Fatalf("expected k1 hit, got %q %v", v, ok)
	}
	c.Put(k4, "v4")
	if _, ok := c.Get(k2); ok {
		t.Fatalf("expected k2 to be evicted")
	}
	if _, ok := c.Get(k1); !ok {
		t.Fatalf("expected k1 to remain")
	}

	// Concurrent stress test under -race.
	var wg sync.WaitGroup
	for g := 0; g < 8; g++ {
		wg.Add(1)
		go func(id int) {
			defer wg.Done()
			for i := 0; i < 50; i++ {
				k := docparseCacheKey{sourceSHA256: fmt.Sprintf("s-%d-%d", id, i%5)}
				c.Put(k, "val")
				c.Get(k)
			}
		}(g)
	}
	wg.Wait()
}

func TestDocparseConvertReferenceDocProtectedPathsAndPackageDir(t *testing.T) {
	binDir := t.TempDir()
	writeFakeDocparseScript(t, binDir)
	t.Setenv("PATH", binDir+string(os.PathListSeparator)+os.Getenv("PATH"))

	worktree := t.TempDir()
	outside := t.TempDir()

	if err := os.MkdirAll(filepath.Join(worktree, "docs"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Join(worktree, "templates"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Join(worktree, "packages", "alpha"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Join(worktree, "packages", "beta"), 0o755); err != nil {
		t.Fatal(err)
	}

	if err := os.WriteFile(filepath.Join(worktree, "docs", "draft.md"), []byte("spec-body"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(worktree, "templates", "house.docx"), []byte("docx-style-bytes"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(worktree, "templates", "not-docx.txt"), []byte("nope"), 0o600); err != nil {
		t.Fatal(err)
	}
	outsideDocx := filepath.Join(outside, "escape.docx")
	if err := os.WriteFile(outsideDocx, []byte("outside-style"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(outsideDocx, filepath.Join(worktree, "templates", "escape-ref.docx")); err != nil {
		t.Fatal(err)
	}
	// Symlink inside packages/alpha pointing to packages/beta (within worktree, outside package_dir).
	if err := os.Symlink(filepath.Join(worktree, "packages", "beta"), filepath.Join(worktree, "packages", "alpha", "to-beta")); err != nil {
		t.Fatal(err)
	}

	gw := loadDocparseTestGateway(t, 10, 40)
	epCtx := EpisodeContext{EpisodeID: "ep-conv", Worktree: worktree}

	// 1. Convert with --reference-doc succeeds and reports reference_doc + reference_sha256.
	rec, err := gw.Call(context.Background(), epCtx, "docparse", "convert", map[string]any{
		"input":         "docs/draft.md",
		"output":        "deliverables/q4/report.docx",
		"format":        "docx",
		"reference_doc": "templates/house.docx",
	})
	if err != nil {
		t.Fatalf("convert with reference_doc: %v", err)
	}
	var convRes docparseConvertResult
	if err := json.Unmarshal([]byte(rec.Response), &convRes); err != nil {
		t.Fatalf("unmarshal convert result: %v (%s)", err, rec.Response)
	}
	if convRes.ReferenceDoc != "templates/house.docx" || convRes.ReferenceSHA256 != sha256Hex([]byte("docx-style-bytes")) {
		t.Fatalf("unexpected reference metadata: %+v", convRes)
	}
	if !reflect.DeepEqual(convRes.Flags, []string{"--format", "docx", "--reference-doc", "templates/house.docx"}) {
		t.Fatalf("unexpected convert flags: %v", convRes.Flags)
	}
	outBytes, err := os.ReadFile(filepath.Join(worktree, "deliverables", "q4", "report.docx"))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(outBytes), "ref=docx-style-bytes") {
		t.Fatalf("reference_doc content not passed to docparse: %q", string(outBytes))
	}

	// 2. reference_doc refusals: non-.docx, traversal, symlink escape.
	refBad := []struct {
		name string
		ref  string
		sub  string
	}{
		{"non-docx", "templates/not-docx.txt", ".docx"},
		{"traversal", "../escape.docx", `".."`},
		{"symlink escape", "templates/escape-ref.docx", "escapes episode worktree"},
	}
	for _, tc := range refBad {
		t.Run("ref_"+tc.name, func(t *testing.T) {
			if _, err := gw.Call(context.Background(), epCtx, "docparse", "convert", map[string]any{
				"input":         "docs/draft.md",
				"output":        "out/bad-ref.docx",
				"reference_doc": tc.ref,
			}); err == nil || !strings.Contains(err.Error(), tc.sub) {
				t.Fatalf("got err=%v, want substring %q", err, tc.sub)
			}
		})
	}

	// 3. Protected output prefixes are refused and do NOT create directories.
	protectedOutputs := []string{
		".git",
		".git/config",
		".git/hooks/pre-commit",
		".harness",
		".harness/state.json",
		"selfcheck",
		"selfcheck/report.md",
		".agents",
		".agents/skills/evil.md",
	}
	for _, outPath := range protectedOutputs {
		t.Run("protected_"+outPath, func(t *testing.T) {
			_, err := gw.Call(context.Background(), epCtx, "docparse", "convert", map[string]any{
				"input":  "docs/draft.md",
				"output": outPath,
			})
			if err == nil || !strings.Contains(err.Error(), "protected path") {
				t.Fatalf("output=%q: got err=%v, want protected path refusal", outPath, err)
			}
		})
	}
	if _, err := os.Stat(filepath.Join(worktree, ".harness")); !os.IsNotExist(err) {
		t.Fatalf("refused protected path created .harness directory")
	}

	// 4. EpisodeContext.PackageDir scope guard (Row 291 / M3 package:<dir> narrowed workers).
	pkgCtx := EpisodeContext{
		EpisodeID:  "ep-pkg",
		Worktree:   worktree,
		PackageDir: "packages/alpha",
	}
	// Allowed: strictly inside packages/alpha.
	if _, err := gw.Call(context.Background(), pkgCtx, "docparse", "convert", map[string]any{
		"input":  "docs/draft.md",
		"output": "packages/alpha/docs/out.md",
	}); err != nil {
		t.Fatalf("expected output inside package_dir to succeed: %v", err)
	}
	// Refused: outside packages/alpha, sibling prefix, or symlink escaping package_dir.
	pkgRefusals := []struct {
		name   string
		output string
		sub    string
	}{
		{"root file", "out.md", "package_dir"},
		{"other package", "packages/beta/out.md", "package_dir"},
		{"prefix collision", "packages/alpha-extra/out.md", "package_dir"},
		{"symlink escape to beta", "packages/alpha/to-beta/out.md", "escapes package_dir"},
	}
	for _, tc := range pkgRefusals {
		t.Run("pkg_"+tc.name, func(t *testing.T) {
			_, err := gw.Call(context.Background(), pkgCtx, "docparse", "convert", map[string]any{
				"input":  "docs/draft.md",
				"output": tc.output,
			})
			if err == nil || !strings.Contains(err.Error(), tc.sub) {
				t.Fatalf("got err=%v, want substring %q", err, tc.sub)
			}
		})
	}
	if _, err := os.Stat(filepath.Join(worktree, "packages", "alpha-extra")); !os.IsNotExist(err) {
		t.Fatalf("refused package_dir output created packages/alpha-extra directory")
	}
}

type mockDocparseBridge struct {
	mu      sync.Mutex
	files   map[string][]byte
	reads   []string
	writes  []string
	readErr error
}

func (m *mockDocparseBridge) ReadFile(ctx context.Context, relPath string) ([]byte, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.reads = append(m.reads, relPath)
	if m.readErr != nil {
		return nil, m.readErr
	}
	data, ok := m.files[relPath]
	if !ok {
		return nil, fmt.Errorf("remote file not found: %s: %w", relPath, os.ErrNotExist)
	}
	return append([]byte(nil), data...), nil
}

func (m *mockDocparseBridge) WriteFile(ctx context.Context, relPath string, data []byte) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.writes = append(m.writes, relPath)
	if m.files == nil {
		m.files = make(map[string][]byte)
	}
	m.files[relPath] = append([]byte(nil), data...)
	return nil
}

func TestDocparseBridgeSplitContainerStaging(t *testing.T) {
	binDir := t.TempDir()
	writeFakeDocparseScript(t, binDir)
	t.Setenv("PATH", binDir+string(os.PathListSeparator)+os.Getenv("PATH"))

	bridge := &mockDocparseBridge{
		files: map[string][]byte{
			"remote/spec.dxf":        []byte("dxf-cad-payload"),
			"remote/style/corp.docx": []byte("corp-template"),
		},
	}

	gw := loadDocparseTestGateway(t, 20, 20)
	gw.SetDocparseBridge(bridge)

	// Case A: Pure split-container (no local Worktree path at all).
	remoteOnlyCtx := EpisodeContext{EpisodeID: "ep-m2-remote"}

	rec, err := gw.Call(context.Background(), remoteOnlyCtx, "docparse", "parse", map[string]any{
		"path": "remote/spec.dxf",
	})
	if err != nil {
		t.Fatalf("bridge parse (no local worktree): %v", err)
	}
	var parseRes docparseParseResult
	if err := json.Unmarshal([]byte(rec.Response), &parseRes); err != nil {
		t.Fatal(err)
	}
	if parseRes.Path != "remote/spec.dxf" || parseRes.SourceSHA256 != sha256Hex([]byte("dxf-cad-payload")) {
		t.Fatalf("unexpected bridge parse result: %+v", parseRes)
	}
	if !strings.Contains(parseRes.Content, "dxf-cad-payload") {
		t.Fatalf("expected staged content in parse output: %s", parseRes.Content)
	}

	// Case B: Bridge convert reads remote input + remote reference_doc and pushes output back via WriteFile.
	rec, err = gw.Call(context.Background(), remoteOnlyCtx, "docparse", "convert", map[string]any{
		"input":         "remote/spec.dxf",
		"output":        "remote/out/spec.docx",
		"format":        "docx",
		"reference_doc": "remote/style/corp.docx",
	})
	if err != nil {
		t.Fatalf("bridge convert: %v", err)
	}
	var convRes docparseConvertResult
	if err := json.Unmarshal([]byte(rec.Response), &convRes); err != nil {
		t.Fatal(err)
	}
	pushed, ok := bridge.files["remote/out/spec.docx"]
	if !ok {
		t.Fatalf("expected bridge.WriteFile to receive remote/out/spec.docx, writes=%v", bridge.writes)
	}
	if !strings.Contains(string(pushed), "converted:dxf-cad-payload:ref=corp-template:fmt=docx") {
		t.Fatalf("unexpected pushed bytes: %q", string(pushed))
	}
	if convRes.OutputSHA256 != sha256Hex(pushed) || convRes.Size != int64(len(pushed)) {
		t.Fatalf("convert result hash/size mismatch: %+v", convRes)
	}

	// Case C: Local worktree present, file absent locally -> falls back to bridge;
	// BUT local escaping symlink MUST NOT fall back to bridge!
	localWorktree := t.TempDir()
	outside := t.TempDir()
	outsideSecret := filepath.Join(outside, "secret.txt")
	if err := os.WriteFile(outsideSecret, []byte("secret"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(outsideSecret, filepath.Join(localWorktree, "escape.txt")); err != nil {
		t.Fatal(err)
	}
	bridge.files["escape.txt"] = []byte("should-never-be-read")

	hybridCtx := EpisodeContext{EpisodeID: "ep-m2-hybrid", Worktree: localWorktree}
	if _, err := gw.Call(context.Background(), hybridCtx, "docparse", "parse", map[string]any{
		"path": "escape.txt",
	}); err == nil || !strings.Contains(err.Error(), "escapes episode worktree") {
		t.Fatalf("expected symlink escape refusal without bridge fallback, got %v", err)
	}
	for _, r := range bridge.reads {
		if r == "escape.txt" {
			t.Fatalf("bridge.ReadFile was called for an escaping local symlink")
		}
	}

	// Missing file on local worktree DOES fall back to bridge.
	if _, err := gw.Call(context.Background(), hybridCtx, "docparse", "parse", map[string]any{
		"path": "remote/spec.dxf",
	}); err != nil {
		t.Fatalf("expected missing local file to fall back to bridge: %v", err)
	}

	// Bridge read error propagates cleanly.
	bridge.readErr = errors.New("bridge transport disconnected")
	if _, err := gw.Call(context.Background(), hybridCtx, "docparse", "parse", map[string]any{
		"path": "remote/other.pdf",
	}); err == nil || !strings.Contains(err.Error(), "bridge transport disconnected") {
		t.Fatalf("expected bridge read error propagation, got %v", err)
	}
}

func TestDocparseRealCLIContractOutputDirAndConvertFlag(t *testing.T) {
	binDir := t.TempDir()
	argvLog := filepath.Join(t.TempDir(), "argv.log")

	// Realistic docparse CLI contract script:
	// - Fails if argv[1] == "convert" (real docparse has no convert subcommand).
	// - Fails on parse if --output-dir is missing or not a directory.
	// - On parse, prints a CLI summary banner to stdout and writes <base>.md and
	//   <base>.json into --output-dir without touching cwd (localRoot).
	// - On convert, accepts <input> --convert <output> [--reference-doc <ref>].
	script := fmt.Sprintf(`#!/bin/sh
set -eu
printf '%%s\n' "$*" >> %q
if [ "${1:-}" = "convert" ]; then
  echo "error: unknown file 'convert' (use --convert <output>)" >&2
  exit 1
fi
in_file="$1"
shift
out_dir=""
convert_out=""
ref_doc=""
while [ "$#" -gt 0 ]; do
  case "$1" in
    --output-dir)
      out_dir="$2"
      shift 2
      ;;
    --convert)
      convert_out="$2"
      shift 2
      ;;
    --reference-doc)
      ref_doc="$2"
      shift 2
      ;;
    --format|--max-table-rows|--pdf-backend)
      shift 2
      ;;
    *)
      shift
      ;;
  esac
done

if [ -n "$convert_out" ]; then
  if [ -n "$ref_doc" ]; then
    printf 'CONVERTED[%%s|ref=%%s]\n' "$(cat "$in_file")" "$(cat "$ref_doc")" > "$convert_out"
  else
    printf 'CONVERTED[%%s]\n' "$(cat "$in_file")" > "$convert_out"
  fi
  echo "DocParse CLI v0.66 - converted $in_file -> $convert_out"
  exit 0
fi

if [ -z "$out_dir" ] || [ ! -d "$out_dir" ]; then
  echo "error: --output-dir is required" >&2
  exit 1
fi

base="$(basename "$in_file" | sed 's/\.[^.]*$//')"
body="$(cat "$in_file")"
printf '# Parsed Markdown\n\n%%s\n' "$body" > "$out_dir/$base.md"
printf '{"kind":"parsed-json","body":"%%s"}\n' "$body" > "$out_dir/$base.json"
echo "DocParse CLI v0.66 BANNER - DO NOT RETURN THIS AS CONTENT"
echo "Wrote $out_dir/$base.md and $out_dir/$base.json"
`, argvLog)

	binPath := filepath.Join(binDir, "docparse")
	if err := os.WriteFile(binPath, []byte(script), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", binDir+string(os.PathListSeparator)+os.Getenv("PATH"))

	worktree := t.TempDir()
	docsDir := filepath.Join(worktree, "docs")
	tplDir := filepath.Join(worktree, "templates")
	if err := os.MkdirAll(docsDir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(tplDir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(docsDir, "brief.pdf"), []byte("quarterly-brief-body"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(tplDir, "style.docx"), []byte("corp-style"), 0o600); err != nil {
		t.Fatal(err)
	}

	listTree := func(root string) []string {
		t.Helper()
		var entries []string
		err := filepath.WalkDir(root, func(p string, d os.DirEntry, err error) error {
			if err != nil {
				return err
			}
			rel, relErr := filepath.Rel(root, p)
			if relErr != nil {
				return relErr
			}
			if rel != "." {
				entries = append(entries, filepath.ToSlash(rel))
			}
			return nil
		})
		if err != nil {
			t.Fatal(err)
		}
		return entries
	}

	beforeParse := listTree(worktree)
	gw := loadDocparseTestGateway(t, 20, 10)
	epCtx := EpisodeContext{EpisodeID: "ep-real-cli", Worktree: worktree}

	// 1. Default parse returns clean .md content (NOT the CLI banner stdout) and leaves worktree untouched.
	rec, err := gw.Call(context.Background(), epCtx, "docparse", "parse", map[string]any{
		"path": "docs/brief.pdf",
	})
	if err != nil {
		t.Fatalf("parse default: %v", err)
	}
	var mdRes docparseParseResult
	if err := json.Unmarshal([]byte(rec.Response), &mdRes); err != nil {
		t.Fatalf("unmarshal md parse result: %v", err)
	}
	if strings.Contains(mdRes.Content, "BANNER") {
		t.Fatalf("parse returned CLI banner stdout instead of .md output file: %q", mdRes.Content)
	}
	if mdRes.Content != "# Parsed Markdown\n\nquarterly-brief-body" {
		t.Fatalf("unexpected .md content: %q", mdRes.Content)
	}

	// 2. format: "json" returns clean .json content (NOT .md and NOT banner stdout).
	rec, err = gw.Call(context.Background(), epCtx, "docparse", "parse", map[string]any{
		"path":   "docs/brief.pdf",
		"format": "json",
	})
	if err != nil {
		t.Fatalf("parse json: %v", err)
	}
	var jsonRes docparseParseResult
	if err := json.Unmarshal([]byte(rec.Response), &jsonRes); err != nil {
		t.Fatalf("unmarshal json parse result: %v", err)
	}
	if strings.Contains(jsonRes.Content, "BANNER") {
		t.Fatalf("parse format=json returned CLI banner stdout: %q", jsonRes.Content)
	}
	if jsonRes.Content != `{"kind":"parsed-json","body":"quarterly-brief-body"}` {
		t.Fatalf("unexpected .json content: %q", jsonRes.Content)
	}

	// 3. Episode worktree must be 100% clean after parse calls (zero side-effect files).
	afterParse := listTree(worktree)
	if !reflect.DeepEqual(beforeParse, afterParse) {
		t.Fatalf("parse dirtied episode worktree: before=%v after=%v", beforeParse, afterParse)
	}

	// 4. convert invokes <input> --convert <output> [--reference-doc <ref>] cleanly.
	rec, err = gw.Call(context.Background(), epCtx, "docparse", "convert", map[string]any{
		"input":         "docs/brief.pdf",
		"output":        "out/brief.docx",
		"reference_doc": "templates/style.docx",
	})
	if err != nil {
		t.Fatalf("convert with --convert and --reference-doc: %v", err)
	}
	var convRes docparseConvertResult
	if err := json.Unmarshal([]byte(rec.Response), &convRes); err != nil {
		t.Fatalf("unmarshal convert result: %v", err)
	}
	converted, err := os.ReadFile(filepath.Join(worktree, "out", "brief.docx"))
	if err != nil {
		t.Fatalf("read converted output: %v", err)
	}
	if strings.TrimSpace(string(converted)) != "CONVERTED[quarterly-brief-body|ref=corp-style]" {
		t.Fatalf("unexpected converted file content: %q", string(converted))
	}

	logged, err := os.ReadFile(argvLog)
	if err != nil {
		t.Fatal(err)
	}
	lines := strings.Split(strings.TrimSpace(string(logged)), "\n")
	if len(lines) != 3 {
		t.Fatalf("expected 3 docparse invocations, got %d: %v", len(lines), lines)
	}
	if !strings.HasPrefix(lines[2], "docs/brief.pdf --convert out/brief.docx --reference-doc ") {
		t.Fatalf("unexpected convert argv: %q", lines[2])
	}
}

func TestDocparseConvertCADAndBIMTargets(t *testing.T) {
	worktree := t.TempDir()
	cadDir := filepath.Join(worktree, "specs", "cad")
	bimDir := filepath.Join(worktree, "specs", "bim")
	pkgDir := filepath.Join(worktree, "packages", "eng")
	for _, d := range []string{cadDir, bimDir, pkgDir} {
		if err := os.MkdirAll(d, 0o755); err != nil {
			t.Fatal(err)
		}
	}

	cadSpec := []byte(`{"schema":"docparse-cad/v1","units":"mm","entities":[{"type":"LINE","start":[0,0],"end":[100,0]}]}`)
	bimSpec := []byte(`{"schema":"docparse-bim/v1","project":"TowerA","elements":[{"type":"IfcWall","name":"W1"}]}`)
	if err := os.WriteFile(filepath.Join(cadDir, "bracket.cad.json"), cadSpec, 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(bimDir, "tower.bim.json"), bimSpec, 0o600); err != nil {
		t.Fatal(err)
	}

	gw := loadDocparseTestGateway(t, 10, 20)
	var recordedArgs [][]string
	var mu sync.Mutex
	gw.SetDocparseRunner(func(ctx context.Context, workdir string, args []string) (string, error) {
		mu.Lock()
		recordedArgs = append(recordedArgs, append([]string(nil), args...))
		mu.Unlock()
		if len(args) < 3 || args[1] != "--convert" {
			return "", fmt.Errorf("unexpected convert argv: %v", args)
		}
		inBytes, err := os.ReadFile(filepath.Join(workdir, filepath.FromSlash(args[0])))
		if err != nil {
			return "", err
		}
		outPayload := fmt.Sprintf("TARGET:%s|SRC:%s\n", filepath.Ext(args[2]), string(inBytes))
		if err := os.WriteFile(filepath.Join(workdir, filepath.FromSlash(args[2])), []byte(outPayload), 0o600); err != nil {
			return "", err
		}
		return "ok", nil
	})

	epCtx := EpisodeContext{EpisodeID: "ep-cad-bim", Worktree: worktree}

	cases := []struct {
		name     string
		input    string
		output   string
		srcBytes []byte
		wantExt  string
	}{
		{
			name:     "cad_json_to_dxf",
			input:    "specs/cad/bracket.cad.json",
			output:   "out/cad/bracket.dxf",
			srcBytes: cadSpec,
			wantExt:  ".dxf",
		},
		{
			name:     "bim_json_to_ifc",
			input:    "specs/bim/tower.bim.json",
			output:   "out/bim/tower.ifc",
			srcBytes: bimSpec,
			wantExt:  ".ifc",
		},
	}

	for i, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			rec, err := gw.Call(context.Background(), epCtx, "docparse", "convert", map[string]any{
				"input":  tc.input,
				"output": tc.output,
			})
			if err != nil {
				t.Fatalf("convert %s -> %s: %v", tc.input, tc.output, err)
			}
			var res docparseConvertResult
			if err := json.Unmarshal([]byte(rec.Response), &res); err != nil {
				t.Fatalf("unmarshal result: %v (%s)", err, rec.Response)
			}
			outBytes, err := os.ReadFile(filepath.Join(worktree, filepath.FromSlash(tc.output)))
			if err != nil {
				t.Fatalf("read written output %s: %v", tc.output, err)
			}
			wantOut := fmt.Sprintf("TARGET:%s|SRC:%s\n", tc.wantExt, string(tc.srcBytes))
			if string(outBytes) != wantOut {
				t.Fatalf("output content = %q, want %q", string(outBytes), wantOut)
			}
			if res.Input != tc.input || res.Output != tc.output {
				t.Fatalf("unexpected paths: %+v", res)
			}
			if res.SourceSHA256 != sha256Hex(tc.srcBytes) {
				t.Fatalf("source_sha256 = %q, want %q", res.SourceSHA256, sha256Hex(tc.srcBytes))
			}
			if res.OutputSHA256 != sha256Hex(outBytes) || res.Size != int64(len(outBytes)) {
				t.Fatalf("output hash/size mismatch: %+v", res)
			}
			mu.Lock()
			gotArgv := recordedArgs[i]
			mu.Unlock()
			wantArgv := []string{tc.input, "--convert", tc.output}
			if !reflect.DeepEqual(gotArgv, wantArgv) {
				t.Fatalf("CLI argv = %v, want %v", gotArgv, wantArgv)
			}
		})
	}

	// Verify protected-path and package_dir guards still hold for .dxf/.ifc outputs.
	if _, err := gw.Call(context.Background(), epCtx, "docparse", "convert", map[string]any{
		"input":  "specs/cad/bracket.cad.json",
		"output": ".git/bracket.dxf",
	}); err == nil || !strings.Contains(err.Error(), "protected path") {
		t.Fatalf("expected protected path refusal for .dxf, got %v", err)
	}
	pkgCtx := EpisodeContext{EpisodeID: "ep-cad-pkg", Worktree: worktree, PackageDir: "packages/eng"}
	if _, err := gw.Call(context.Background(), pkgCtx, "docparse", "convert", map[string]any{
		"input":  "specs/bim/tower.bim.json",
		"output": "out/bim/tower.ifc",
	}); err == nil || !strings.Contains(err.Error(), "package_dir") {
		t.Fatalf("expected package_dir refusal for .ifc outside scope, got %v", err)
	}
	if _, err := gw.Call(context.Background(), pkgCtx, "docparse", "convert", map[string]any{
		"input":  "specs/bim/tower.bim.json",
		"output": "packages/eng/tower.ifc",
	}); err != nil {
		t.Fatalf("expected .ifc inside package_dir to succeed: %v", err)
	}
}

func TestDocparseConvertReferenceDocSupportedAndRejectedExtensions(t *testing.T) {
	binDir := t.TempDir()
	writeFakeDocparseScript(t, binDir)
	t.Setenv("PATH", binDir+string(os.PathListSeparator)+os.Getenv("PATH"))

	worktree := t.TempDir()
	outside := t.TempDir()

	if err := os.MkdirAll(filepath.Join(worktree, "docs"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Join(worktree, "templates"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(worktree, "docs", "source.md"), []byte("deck-content"), 0o600); err != nil {
		t.Fatal(err)
	}

	validTemplates := []struct {
		name    string
		refPath string
		outPath string
		content []byte
	}{
		{"docx", "templates/brand.docx", "out/report.docx", []byte("docx-template-bytes")},
		{"pptx", "templates/brand.pptx", "out/deck.pptx", []byte("pptx-template-bytes")},
		{"odt", "templates/brand.odt", "out/memo.odt", []byte("odt-template-bytes")},
		{"upper_pptx", "templates/UPPER.PPTX", "out/upper.pptx", []byte("upper-pptx-bytes")},
	}
	for _, tc := range validTemplates {
		if err := os.WriteFile(filepath.Join(worktree, filepath.FromSlash(tc.refPath)), tc.content, 0o600); err != nil {
			t.Fatal(err)
		}
	}

	// Unsupported extensions inside worktree.
	for _, bad := range []string{"templates/bad.exe", "templates/bad.txt", "templates/bad.json"} {
		if err := os.WriteFile(filepath.Join(worktree, filepath.FromSlash(bad)), []byte("bad"), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	// Symlink escapes for newly allowed .pptx and .odt extensions.
	for _, ext := range []string{".pptx", ".odt"} {
		outsideRef := filepath.Join(outside, "escape"+ext)
		if err := os.WriteFile(outsideRef, []byte("outside-ref"), 0o600); err != nil {
			t.Fatal(err)
		}
		if err := os.Symlink(outsideRef, filepath.Join(worktree, "templates", "escape"+ext)); err != nil {
			t.Fatal(err)
		}
	}

	gw := loadDocparseTestGateway(t, 10, 30)
	epCtx := EpisodeContext{EpisodeID: "ep-ref-exts", Worktree: worktree}

	for _, tc := range validTemplates {
		t.Run("accept_"+tc.name, func(t *testing.T) {
			rec, err := gw.Call(context.Background(), epCtx, "docparse", "convert", map[string]any{
				"input":         "docs/source.md",
				"output":        tc.outPath,
				"reference_doc": tc.refPath,
			})
			if err != nil {
				t.Fatalf("convert with reference_doc %q: %v", tc.refPath, err)
			}
			var res docparseConvertResult
			if err := json.Unmarshal([]byte(rec.Response), &res); err != nil {
				t.Fatalf("unmarshal result: %v (%s)", err, rec.Response)
			}
			if res.ReferenceDoc != tc.refPath || res.ReferenceSHA256 != sha256Hex(tc.content) {
				t.Fatalf("unexpected reference metadata: %+v", res)
			}
			if !reflect.DeepEqual(res.Flags, []string{"--reference-doc", tc.refPath}) {
				t.Fatalf("unexpected flags: %v", res.Flags)
			}
			outBytes, err := os.ReadFile(filepath.Join(worktree, filepath.FromSlash(tc.outPath)))
			if err != nil {
				t.Fatal(err)
			}
			if !strings.Contains(string(outBytes), "ref="+string(tc.content)) {
				t.Fatalf("reference_doc content not passed through: %q", string(outBytes))
			}
		})
	}

	rejected := []struct {
		name string
		ref  string
		sub  string
	}{
		{"exe", "templates/bad.exe", ".docx, .pptx, or .odt"},
		{"txt", "templates/bad.txt", ".docx, .pptx, or .odt"},
		{"json", "templates/bad.json", ".docx, .pptx, or .odt"},
		{"traversal_pptx", "../escape.pptx", `".."`},
		{"traversal_odt", "../escape.odt", `".."`},
		{"symlink_pptx", "templates/escape.pptx", "escapes episode worktree"},
		{"symlink_odt", "templates/escape.odt", "escapes episode worktree"},
	}
	for _, tc := range rejected {
		t.Run("reject_"+tc.name, func(t *testing.T) {
			_, err := gw.Call(context.Background(), epCtx, "docparse", "convert", map[string]any{
				"input":         "docs/source.md",
				"output":        "out/rejected.docx",
				"reference_doc": tc.ref,
			})
			if err == nil || !strings.Contains(err.Error(), tc.sub) {
				t.Fatalf("got err=%v, want substring %q", err, tc.sub)
			}
		})
	}
}
