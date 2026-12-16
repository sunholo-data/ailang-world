package surfacepage

import (
	"bytes"
	"context"
	"os/exec"
	"path/filepath"
	"testing"
	"time"
)

func TestDocparseWorkbenchAssetsEmbedded(t *testing.T) {
	for _, token := range []string{
		`.dpw-panel`,
		`.dpw-dropzone`,
		`.dpw-mode-toggle`,
		`.dpw-output-pill`,
		`.dpw-download-link`,
		`.dpw-preview-pre`,
		`.dpw-history-item`,
	} {
		if !bytes.Contains(AppShell, []byte(token)) {
			t.Fatalf("AppShell missing docparse workbench style %q", token)
		}
	}

	for _, token := range []string{
		`WorldDocparseWorkbench`,
		`/surface/apps/docparse/run`,
		`/surface/app-runs.json?app=docparse&limit=20`,
		`buildDocparseFormData`,
		`pickDefaultPreviewTab`,
		`ensureDownloadURL`,
		`initDocparseWorkbench`,
	} {
		if !bytes.Contains(AppScript, []byte(token)) {
			t.Fatalf("AppScript missing docparse workbench symbol %q", token)
		}
	}
}

func TestDocparseWorkbenchHelpersNode(t *testing.T) {
	node, err := exec.LookPath("node")
	if err != nil {
		t.Skip("node unavailable locally")
	}
	scriptPath, err := filepath.Abs(filepath.Join("app", "docparse-workbench.js"))
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	harness := `
const assert = require('node:assert/strict');
require(process.argv[1]);
const api = globalThis.WorldDocparseWorkbench;
assert.ok(api, 'WorldDocparseWorkbench must be registered on globalThis');

// Pure formatting helpers
assert.equal(api.formatBytes(0), '0 B');
assert.equal(api.formatBytes(512), '512 B');
assert.equal(api.formatBytes(2048), '2.0 KB');
assert.equal(api.formatBytes(2 * 1024 * 1024), '2.00 MB');

assert.equal(api.shortSha('sha256:abcdef1234567890'), 'abcdef12');
assert.equal(api.shortSha('1234567890abcdef'), '12345678');

assert.equal(api.formatDuration(420), '420 ms');
assert.equal(api.formatDuration(1500), '1.5 s');

assert.equal(api.formatRunTime('2026-12-16T10:54:47Z'), '2026-12-16 10:54Z');

assert.equal(
  api.ensureDownloadURL('/surface/app-runs/blob?app=docparse&run=run-1-abcdef&file=out.md'),
  '/surface/app-runs/blob?app=docparse&run=run-1-abcdef&file=out.md&download=1'
);
assert.equal(
  api.ensureDownloadURL('/surface/app-runs/blob?app=docparse&run=run-1-abcdef&file=out.md&download=1'),
  '/surface/app-runs/blob?app=docparse&run=run-1-abcdef&file=out.md&download=1'
);

assert.equal(api.pickDefaultPreviewTab({ preview_markdown: '# hi', preview_json: '{}' }), 'markdown');
assert.equal(api.pickDefaultPreviewTab({ preview_markdown: '', preview_json: '{}' }), 'json');

// FormData builder validation
class FakeFormData {
  constructor() { this.entries = []; }
  append(k, v) { this.entries.push([k, v]); }
}

const missingFile = api.buildDocparseFormData({ file: null, action: 'parse' }, FakeFormData);
assert.ok(missingFile.error, 'missing file returns error');

const badExt = api.buildDocparseFormData({ file: { name: 'a.md' }, action: 'convert', targetExt: '.exe' }, FakeFormData);
assert.ok(badExt.error, 'unsupported targetExt returns error');

const parseRes = api.buildDocparseFormData({ file: { name: 'a.pdf' }, action: 'parse' }, FakeFormData);
assert.ok(parseRes.formData, 'parse formData built');
assert.deepEqual(parseRes.formData.entries.map(e => e[0]), ['file', 'action']);

const convRes = api.buildDocparseFormData({
  file: { name: 'a.md' },
  action: 'convert',
  targetExt: '.docx',
  referenceDoc: { name: 'ref.docx' },
}, FakeFormData);
assert.ok(convRes.formData, 'convert formData built');
assert.deepEqual(convRes.formData.entries.map(e => e[0]), ['file', 'action', 'target_ext', 'reference_doc']);

// Verify all required convert formats exist
const exts = api.CONVERT_FORMATS.map(f => f.ext);
for (const req of ['.docx', '.md', '.html', '.pptx', '.xlsx', '.odt', '.dxf', '.ifc']) {
  assert.ok(exts.includes(req), 'missing format ' + req);
}
`
	out, err := exec.CommandContext(ctx, node, "-e", harness, scriptPath).CombinedOutput()
	if err != nil {
		t.Fatalf("node docparse-workbench helper test failed: %v\n%s", err, out)
	}
}
