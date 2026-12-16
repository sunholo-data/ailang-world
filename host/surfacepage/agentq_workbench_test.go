package surfacepage

import (
	"bytes"
	"context"
	"os/exec"
	"path/filepath"
	"testing"
	"time"
)

func TestAgentQWorkbenchAssetsEmbedded(t *testing.T) {
	for _, token := range []string{
		`.aqw-panel`,
		`.aqw-mode-pills`,
		`.aqw-mode-pill`,
		`.aqw-filters`,
		`.aqw-table-wrap`,
		`.aqw-output-pill`,
		`.aqw-download-link`,
		`.aqw-history-item`,
	} {
		if !bytes.Contains(AppShell, []byte(token)) {
			t.Fatalf("AppShell missing agentq workbench style %q", token)
		}
	}

	for _, token := range []string{
		`WorldAgentQWorkbench`,
		`/surface/apps/agentq/run`,
		`/surface/app-runs.json?app=agentq&limit=20`,
		`buildAgentQPayload`,
		`visibleFiltersForMode`,
		`parseTableRows`,
		`orderColumns`,
		`pickDefaultTab`,
		`initAgentQWorkbench`,
	} {
		if !bytes.Contains(AppScript, []byte(token)) {
			t.Fatalf("AppScript missing agentq workbench symbol %q", token)
		}
	}
}

func TestAgentQWorkbenchHelpersAndFetchSecurityNode(t *testing.T) {
	node, err := exec.LookPath("node")
	if err != nil {
		t.Skip("node unavailable locally")
	}
	scriptPath, err := filepath.Abs(filepath.Join("app", "agentq-workbench.js"))
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	harness := `
const assert = require('node:assert/strict');
const fs = require('node:fs');

const src = fs.readFileSync(process.argv[1], 'utf8');
// Static check: every win.fetch(...) call in agentq-workbench.js must pass credentials: 'omit' and cache: 'no-store'.
const fetchMatches = [...src.matchAll(/win\.fetch\s*\(([\s\S]*?)\)\s*;/g)];
assert.ok(fetchMatches.length >= 2, 'expected at least 2 win.fetch calls');
for (const m of fetchMatches) {
  const callText = m[1];
  assert.ok(/credentials\s*:\s*'omit'/.test(callText), 'fetch missing credentials: omit: ' + callText);
  assert.ok(/cache\s*:\s*'no-store'/.test(callText), 'fetch missing cache: no-store: ' + callText);
}

require(process.argv[1]);
const api = globalThis.WorldAgentQWorkbench;
assert.ok(api, 'WorldAgentQWorkbench must be registered on globalThis');

// Query modes check
assert.deepEqual(api.QUERY_MODES.map(m => m.id), ['weekly', 'projects', 'models', 'sessions', 'grep']);

// Formatting helpers
assert.equal(api.formatBytes(0), '0 B');
assert.equal(api.formatBytes(2048), '2.0 KB');
assert.equal(api.shortSha('sha256:abcdef1234567890'), 'abcdef12');
assert.equal(api.formatDuration(420), '420 ms');
assert.equal(api.formatDuration(1500), '1.5 s');
assert.equal(api.formatRunTime('2026-12-16T10:54:47Z'), '2026-12-16 10:54Z');
assert.equal(api.formatCellValue(1787145), '1,787,145');
assert.equal(api.formatCellValue(null), '');
assert.equal(
  api.ensureDownloadURL('/surface/app-runs/blob?app=agentq&run=run-1-abcdef&file=results.csv'),
  '/surface/app-runs/blob?app=agentq&run=run-1-abcdef&file=results.csv&download=1'
);

// Table parsing and column ordering
const rows = api.parseTableRows('[{"sessions":27,"week":"2026-09-14","extra_col":"x","total":1787145}]');
assert.equal(rows.length, 1);
assert.deepEqual(api.orderColumns(rows), ['week', 'total', 'sessions', 'extra_col']);
assert.equal(api.pickDefaultTab({ preview_json: '[{"week":"2026-09-14"}]', preview_markdown: '| week |' }), 'table');
assert.equal(api.pickDefaultTab({ preview_json: '', preview_markdown: '| week |' }), 'markdown');

// Visible filters per mode
assert.equal(api.visibleFiltersForMode('weekly').limit, false);
assert.equal(api.visibleFiltersForMode('projects').className, true);
assert.equal(api.visibleFiltersForMode('sessions').repoRequired, true);
assert.equal(api.visibleFiltersForMode('grep').text, true);

// Payload builder validation
assert.ok(api.buildAgentQPayload({ query: 'sql' }).error, 'arbitrary sql rejected');
assert.ok(api.buildAgentQPayload({ query: 'sessions', repo: '' }).error, 'sessions requires repo');
assert.ok(api.buildAgentQPayload({ query: 'sessions', repo: '--flag' }).error, 'repo flag rejected');
assert.ok(api.buildAgentQPayload({ query: 'grep', text: '' }).error, 'grep requires text');
assert.ok(api.buildAgentQPayload({ query: 'grep', text: '-bad' }).error, 'text flag rejected');
assert.ok(api.buildAgentQPayload({ query: 'weekly', since: 'bad-date' }).error, 'bad date rejected');
assert.ok(api.buildAgentQPayload({ query: 'models', limit: 999 }).error, 'limit > 500 rejected');

const weeklyBuilt = api.buildAgentQPayload({ query: 'weekly', since: '2026-09-14', limit: 50 });
assert.deepEqual(weeklyBuilt.payload, { query: 'weekly', since: '2026-09-14' });

const projectsBuilt = api.buildAgentQPayload({ query: 'projects', classFilter: 'interactive', limit: 25 });
assert.deepEqual(projectsBuilt.payload, { query: 'projects', class: 'interactive', limit: 25 });

const grepBuilt = api.buildAgentQPayload({ query: 'grep', text: 'docparse', repo: 'ailang-world', limit: 15 });
assert.deepEqual(grepBuilt.payload, { query: 'grep', text: 'docparse', repo: 'ailang-world', limit: 15 });
`
	out, err := exec.CommandContext(ctx, node, "-e", harness, scriptPath).CombinedOutput()
	if err != nil {
		t.Fatalf("node agentq-workbench helper test failed: %v\n%s", err, out)
	}
}
