package surfacepage

import (
	"bytes"
	"context"
	"os/exec"
	"path/filepath"
	"testing"
	"time"
)

func TestAssistantWorkbenchAssetsEmbedded(t *testing.T) {
	for _, token := range []string{
		`.asw-panel`,
		`.asw-health-strip`,
		`.asw-health-pill`,
		`.asw-chips`,
		`.asw-thread`,
		`.asw-action-card`,
		`.asw-composer`,
		`.asw-engine-toggle`,
	} {
		if !bytes.Contains(AppShell, []byte(token)) {
			t.Fatalf("AppShell missing assistant workbench style %q", token)
		}
	}

	for _, token := range []string{
		`WorldAssistantWorkbench`,
		`/surface/apps/assistant/run`,
		`/surface/schedules`,
		`/surface/episode-launch`,
		`buildAssistantPayload`,
		`parseMarkdownBlocks`,
		`parseInlineMarkdown`,
		`summarizeHealthFromEndpoints`,
		`initAssistantWorkbench`,
	} {
		if !bytes.Contains(AppScript, []byte(token)) {
			t.Fatalf("AppScript missing assistant workbench symbol %q", token)
		}
	}
}

func TestAssistantWorkbenchHelpersAndFetchSecurityNode(t *testing.T) {
	node, err := exec.LookPath("node")
	if err != nil {
		t.Skip("node unavailable locally")
	}
	scriptPath, err := filepath.Abs(filepath.Join("app", "assistant-workbench.js"))
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	harness := `
const assert = require('node:assert/strict');
const fs = require('node:fs');

const src = fs.readFileSync(process.argv[1], 'utf8');

// Static check 1: ZERO innerHTML usage anywhere in assistant-workbench.js.
assert.equal(/\binnerHTML\b/.test(src), false, 'assistant-workbench.js must never use innerHTML');

// Static check 2: every win.fetch(...) call must pass credentials: 'omit' and cache: 'no-store'.
const fetchMatches = [...src.matchAll(/win\.fetch\s*\(([\s\S]*?)\)\s*[,;)]/g)];
assert.ok(fetchMatches.length >= 4, 'expected at least 4 win.fetch calls, got ' + fetchMatches.length);
for (const m of fetchMatches) {
  const callText = m[1];
  assert.ok(/credentials\s*:\s*'omit'/.test(callText), 'fetch missing credentials: omit: ' + callText);
  assert.ok(/cache\s*:\s*'no-store'/.test(callText), 'fetch missing cache: no-store: ' + callText);
}

require(process.argv[1]);
const api = globalThis.WorldAssistantWorkbench;
assert.ok(api, 'WorldAssistantWorkbench must be registered on globalThis');

// Quick prompts check
assert.equal(api.QUICK_PROMPTS.length, 4);

// Payload builder validation
assert.ok(api.buildAssistantPayload('', 'auto', []).error, 'empty prompt rejected');
assert.ok(api.buildAssistantPayload('hi', 'invalid', []).error, 'invalid engine rejected');
const built = api.buildAssistantPayload('  status?  ', 'instant', [
  { role: 'user', content: 'prev' },
  { role: 'assistant', content: 'reply' },
  { role: 'system', content: 'ignored' },
]);
assert.deepEqual(built.payload, {
  prompt: 'status?',
  engine: 'instant',
  history: [
    { role: 'user', content: 'prev' },
    { role: 'assistant', content: 'reply' },
  ],
});

// Safe URL & hash validation
assert.equal(api.safeActionHref('/surface/repos'), '/surface/repos');
assert.equal(api.safeActionHref('https://evil.example'), '');
assert.equal(api.safeActionHref('//evil.example'), '');
assert.equal(api.safeHashTarget('#docparse'), '#docparse');
assert.equal(api.safeHashTarget('#agentq'), '#agentq');
assert.equal(api.safeHashTarget('javascript:alert(1)'), '');

// Markdown parser checks
const blocks = api.parseMarkdownBlocks('### Title\n\n- **Paused**: \x60world-ui-polish\x60\n- Second item\n\nPlain paragraph.');
assert.equal(blocks.length, 3);
assert.equal(blocks[0].type, 'heading');
assert.equal(blocks[1].type, 'list');
assert.equal(blocks[1].items.length, 2);
assert.equal(blocks[2].type, 'paragraph');

const inline = api.parseInlineMarkdown('**Bold** and \x60code\x60 text');
assert.deepEqual(inline, [
  { type: 'strong', value: 'Bold' },
  { type: 'text', value: ' and ' },
  { type: 'code', value: 'code' },
  { type: 'text', value: ' text' },
]);

// Health summary aggregation
const health = api.summarizeHealthFromEndpoints(
  { schedules: [{ paused: true, active_episode: '' }, { paused: false, active_episode: 'ep-1' }] },
  { allowances: [{ stale: true }, { stale: false }] },
  { items: [{ status: 'open' }, { status: 'resolved' }] }
);
assert.deepEqual(health, {
  active_episodes: 1,
  paused_schedules: 1,
  stale_allowances: 1,
  open_ui_notes: 1,
});
`
	out, err := exec.CommandContext(ctx, node, "-e", harness, scriptPath).CombinedOutput()
	if err != nil {
		t.Fatalf("node assistant-workbench helper test failed: %v\n%s", err, out)
	}
}
