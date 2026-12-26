package surfacepage

import (
	"bytes"
	"context"
	"os/exec"
	"path/filepath"
	"testing"
	"time"
)

func TestFilesWorkbenchAssetsEmbedded(t *testing.T) {
	for _, token := range []string{
		`.fsw-shell`,
		`.fsw-toolbar`,
		`.fsw-sidebar`,
		`.fsw-panes`,
		`.fsw-prose`,
		`.fsw-footer`,
		`.fsw-chain-pill`,
		`#apps-space.is-fullscreen > #files-workbench.fsw-shell`,
	} {
		if !bytes.Contains(AppShell, []byte(token)) {
			t.Fatalf("AppShell missing Document Studio CSS rule %q", token)
		}
	}

	for _, token := range []string{
		`WorldFilesWorkbench`,
		`/surface/apps/files/open`,
		`/surface/apps/files/run`,
		`/surface/repo-files.json`,
		`renderMarkdownToDOM`,
		`extractHeadings`,
		`buildChainTrailLabel`,
		`formatAppRunRefJS`,
		`initFilesWorkbench`,
		`Open in Studio →`,
	} {
		if !bytes.Contains(AppScript, []byte(token)) {
			t.Fatalf("AppScript missing Document Studio symbol %q", token)
		}
	}
}

func TestFilesWorkbenchSecurityAndHelpersNode(t *testing.T) {
	node, err := exec.LookPath("node")
	if err != nil {
		t.Skip("node unavailable locally")
	}
	scriptPath, err := filepath.Abs(filepath.Join("app", "files-workbench.js"))
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	harness := `
const assert = require('node:assert/strict');
const fs = require('node:fs');

const src = fs.readFileSync(process.argv[1], 'utf8');

// 1. Static security & anti-loop checks: zero innerHTML/outerHTML/insertAdjacentHTML, inline handlers, or insertBefore fighting docparse/agentq MutationObservers.
assert.equal(/\.innerHTML\s*=|\.outerHTML\s*=|insertAdjacentHTML/.test(src), false, 'files-workbench.js must be 100% DOM-only');
assert.equal(/\bon[a-z]+\s*=/i.test(src), false, 'files-workbench.js must not use inline event handlers');
assert.equal(/insertBefore\(/.test(src), false, 'files-workbench.js must not reorder siblings inside #apps-space (prevents MutationObserver ping-pong with docparse/agentq)');

// 2. Tailscale Cookie Rule: every fetch() call must pass credentials: 'omit' and cache: 'no-store'.
const fetchCalls = src.match(/win\.fetch\([\s\S]*?\}\)/g) || [];
assert.ok(fetchCalls.length >= 4, 'expected at least 4 fetch calls, got ' + fetchCalls.length);
for (const call of fetchCalls) {
  assert.ok(/credentials\s*:\s*'omit'/.test(call), 'fetch missing credentials: omit: ' + call);
  assert.ok(/cache\s*:\s*'no-store'/.test(call), 'fetch missing cache: no-store: ' + call);
}

// 3. Load exported helpers.
require(process.argv[1]);
const api = globalThis.WorldFilesWorkbench;
assert.ok(api, 'WorldFilesWorkbench must be registered');

// Word stats
const stats = api.formatWordStats('# Hello\n\nOne two three four.\n');
assert.equal(stats.words, 6);
assert.equal(stats.lines, 4);
assert.equal(stats.readMins, 1);

// Headings extraction (skips fenced code blocks)
const fence = String.fromCharCode(96, 96, 96);
const headings = api.extractHeadings('# Top\n' + fence + 'md\n# Not a heading\n' + fence + '\n## Section\n### Detail\n');
assert.deepEqual(headings.map(h => [h.level, h.text]), [[1, 'Top'], [2, 'Section'], [3, 'Detail']]);

// Default export selection
assert.equal(api.defaultExportForFilename('proposal.docx'), '.docx');
assert.equal(api.defaultExportForFilename('deck.pptx'), '.pptx');
assert.equal(api.defaultExportForFilename('report.pdf'), '.md');
assert.equal(api.defaultExportForFilename('notes.md'), '.md');

// App-run ref and chain labels
assert.equal(api.formatAppRunRefJS('files', 'run-1-abcdef', 'notes.md'), 'app-run:files/run-1-abcdef/notes.md');
assert.equal(api.buildChainTrailLabel(['docparse', 'files', 'docparse']), 'docparse → files → docparse');
assert.equal(api.buildChainTrailLabel([]), 'files');

// Recent runs deduplication & artifact selection (no .json sidecars or owned child runs)
const filtered = api.filterRecentRunsForSidebar([
  { id: 'run-3-cccccc', app: 'docparse', action: 'parse', parent_run_ref: 'app-run:files/run-1-aaaaaa/deck.pptx', outputs: [{ name: 'deck.pptx.json' }, { name: 'deck.pptx.md' }] },
  { id: 'run-2-bbbbbb', app: 'docparse', action: 'convert', outputs: [{ name: 'deck.pptx' }] },
  { id: 'run-1-aaaaaa', app: 'files', action: 'export', chained_run_id: 'run-2-bbbbbb', outputs: [{ name: 'deck.pptx' }, { name: 'deck.md' }] },
]);
assert.deepEqual(filtered.map(r => r.id), ['run-1-aaaaaa']);
const picked = api.pickRunArtifacts(filtered[0]);
assert.equal(picked.primary.name, 'deck.pptx');
assert.equal(picked.editable.name, 'deck.md');
const pickedDocparse = api.pickRunArtifacts({ app: 'docparse', outputs: [{ name: 'a.json' }, { name: 'a.md' }] });
assert.equal(pickedDocparse.primary.name, 'a.md');
assert.equal(pickedDocparse.editable.name, 'a.md');

// Safe URL checks
assert.equal(api.safeExternalHref('https://example.com/a'), 'https://example.com/a');
assert.equal(api.safeExternalHref('javascript:alert(1)'), '');
assert.equal(api.safeBlobHref('/surface/app-runs/blob?app=files&run=run-1-abcdef&file=a.docx'), '/surface/app-runs/blob?app=files&run=run-1-abcdef&file=a.docx&download=1');
assert.equal(api.safeBlobHref('javascript:alert(1)'), '');

// 4. DOM-only Markdown renderer verification + XSS resistance
class FakeNode {
  constructor(tag) {
    this.tagName = String(tag || 'div').toUpperCase();
    this.className = '';
    this.textContent = '';
    this.attrs = {};
    this.children = [];
  }
  set innerHTML(_v) { throw new Error('innerHTML must never be written'); }
  setAttribute(k, v) { this.attrs[k] = String(v); }
  appendChild(c) { this.children.push(c); return c; }
  replaceChildren(...nodes) { this.children = [...nodes]; }
  findAll(pred, acc = []) {
    if (pred(this)) acc.push(this);
    for (const c of this.children) if (c instanceof FakeNode) c.findAll(pred, acc);
    return acc;
  }
}
const fakeDoc = {
  createElement: (tag) => new FakeNode(tag),
  createTextNode: (text) => ({ nodeType: 3, textContent: String(text) }),
};

const container = new FakeNode('div');
const md = [
  '# Report Title',
  '',
  'Hello **world** with ' + String.fromCharCode(96) + 'code' + String.fromCharCode(96) + ' and [safe](https://example.com) and [xss](javascript:alert(1)).',
  '',
  '| Metric | Value |',
  '| --- | --- |',
  '| Score | 99 |',
  '',
  '- Item 1',
  '- <script>alert(1)</script>',
  '',
  '> Quoted line',
].join('\n');

api.renderMarkdownToDOM(container, md, fakeDoc);
assert.equal(container.findAll(n => n.tagName === 'H1').length, 1);
assert.equal(container.findAll(n => n.tagName === 'STRONG').length, 1);
assert.equal(container.findAll(n => n.tagName === 'CODE').length, 1);
assert.equal(container.findAll(n => n.tagName === 'TABLE').length, 1);
assert.equal(container.findAll(n => n.tagName === 'BLOCKQUOTE').length, 1);
assert.equal(container.findAll(n => n.tagName === 'LI').length, 2);
const links = container.findAll(n => n.tagName === 'A');
assert.equal(links.length, 1, 'javascript: link must not render as <a>');
assert.equal(links[0].attrs.href, 'https://example.com');
assert.equal(container.findAll(n => n.tagName === 'SCRIPT').length, 0, 'raw HTML script must stay plain text');
`
	out, err := exec.CommandContext(ctx, node, "-e", harness, scriptPath).CombinedOutput()
	if err != nil {
		t.Fatalf("node files-workbench test failed: %v\n%s", err, out)
	}
}
