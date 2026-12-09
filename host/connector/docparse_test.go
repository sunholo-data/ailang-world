package connector

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func writeFakeDocparseScript(t *testing.T, dir string) string {
	t.Helper()
	script := `#!/bin/sh
set -eu
if [ "${1:-}" = "convert" ]; then
  in_file="$2"
  out_file="$3"
  printf 'converted:%s\n' "$(cat "$in_file")" > "$out_file"
  printf '{"converted":true,"input":"%s","output":"%s","cwd":"%s"}\n' "$in_file" "$out_file" "$(pwd)"
  exit 0
fi
if [ "${1:-}" = "fail.txt" ]; then
  echo "parse failure on fail.txt" >&2
  exit 2
fi
path="$1"
fmt=""
if [ "${2:-}" = "--format" ]; then
  fmt="${3:-}"
fi
content="$(cat "$path")"
printf '{"parsed":true,"path":"%s","format":"%s","content":"%s","ambient":"%s"}\n' "$path" "$fmt" "$content" "${AMBIENT_DOCPARSE_SECRET:-}"
`
	binPath := filepath.Join(dir, "docparse")
	if err := os.WriteFile(binPath, []byte(script), 0o755); err != nil {
		t.Fatal(err)
	}
	return binPath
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

	manifestPath := filepath.Join("..", "..", "apps", "docparse", "docparse.connector.json")
	cfg, err := LoadConfig(manifestPath, "")
	if err != nil {
		t.Fatal(err)
	}

	// Read-only gateway first: convert must be refused without explicit write grant.
	readOnlyGW, err := NewGateway([]*Config{cfg}, []Grant{
		{Scope: "connector:docparse:read", Budget: 20},
	})
	if err != nil {
		t.Fatal(err)
	}
	epCtx := EpisodeContext{EpisodeID: "ep-doc", Worktree: worktree}

	if _, err := readOnlyGW.Call(context.Background(), epCtx, "docparse", "convert", map[string]any{
		"input":  "docs/report.txt",
		"output": "out/report.md",
	}); err == nil || !strings.Contains(err.Error(), "not granted") {
		t.Fatalf("expected convert to require explicit write grant, got %v", err)
	}

	// Full gateway with both read and explicit convert write grant.
	gw, err := NewGateway([]*Config{cfg}, []Grant{
		{Scope: "connector:docparse:read", Budget: 30},
		{Scope: "connector:docparse:convert", Budget: 10},
	})
	if err != nil {
		t.Fatal(err)
	}

	// 1. formats returns deterministic offline list.
	rec, err := gw.Call(context.Background(), epCtx, "docparse", "formats", nil)
	if err != nil {
		t.Fatalf("formats: %v", err)
	}
	if rec.Truth != TruthClaimed || !strings.Contains(rec.Response, `"offline-deterministic"`) || !strings.Contains(rec.Response, `"docx"`) {
		t.Fatalf("unexpected formats response: %+v", rec)
	}

	// 2. parse valid worktree-relative file succeeds & strips ambient env.
	rec, err = gw.Call(context.Background(), epCtx, "docparse", "parse", map[string]any{
		"path":   "docs/report.txt",
		"format": "json",
	})
	if err != nil {
		t.Fatalf("parse valid file: %v", err)
	}
	var parsed struct {
		Parsed  bool   `json:"parsed"`
		Path    string `json:"path"`
		Format  string `json:"format"`
		Content string `json:"content"`
		Ambient string `json:"ambient"`
	}
	if err := json.Unmarshal([]byte(rec.Response), &parsed); err != nil {
		t.Fatalf("unmarshal parse response: %v (%s)", err, rec.Response)
	}
	if !parsed.Parsed || parsed.Path != "docs/report.txt" || parsed.Format != "json" || parsed.Content != "hello-world" {
		t.Fatalf("unexpected parse result: %+v", parsed)
	}
	if parsed.Ambient != "" {
		t.Fatalf("ambient secret leaked into docparse subprocess: %q", parsed.Ambient)
	}

	// 3. convert valid worktree-relative input -> output succeeds.
	rec, err = gw.Call(context.Background(), epCtx, "docparse", "convert", map[string]any{
		"input":  "docs/report.txt",
		"output": "out/converted.md",
	})
	if err != nil {
		t.Fatalf("convert valid files: %v", err)
	}
	if !strings.Contains(rec.Response, `"converted":true`) {
		t.Fatalf("unexpected convert response: %s", rec.Response)
	}
	convertedBytes, err := os.ReadFile(filepath.Join(worktree, "out", "converted.md"))
	if err != nil {
		t.Fatalf("expected converted file in worktree: %v", err)
	}
	if strings.TrimSpace(string(convertedBytes)) != "converted:hello-world" {
		t.Fatalf("unexpected converted content: %q", string(convertedBytes))
	}

	// 4. Unknown tool is refused by allowlist.
	if _, err := gw.Call(context.Background(), epCtx, "docparse", "exec_shell", nil); err == nil || !strings.Contains(err.Error(), "not allowlisted") {
		t.Fatalf("expected unknown tool refusal, got %v", err)
	}

	// 5. Security refusals: path traversal, absolute path, symlink escapes, flag injection.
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

	// 6. Subprocess non-zero exit propagates bounded stderr cleanly.
	_, err = gw.Call(context.Background(), epCtx, "docparse", "parse", map[string]any{"path": "fail.txt"})
	if err == nil || !strings.Contains(err.Error(), "parse failure on fail.txt") {
		t.Fatalf("expected stderr detail on failure, got %v", err)
	}
}
