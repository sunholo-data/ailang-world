package surfacepage

import (
	"bytes"
	"context"
	"os/exec"
	"path/filepath"
	"testing"
	"time"
)

func TestAppEvolutionAssetsEmbedded(t *testing.T) {
	for _, token := range []string{
		`.apev-backdrop`,
		`.apev-drawer`,
		`.apev-tabs`,
		`.apev-textarea`,
		`.os-icon-action`,
	} {
		if !bytes.Contains(AppShell, []byte(token)) {
			t.Fatalf("AppShell missing App Evolution CSS rule %q", token)
		}
	}
	for _, token := range []string{
		`WorldAppEvolution`,
		`/surface/app-evolution.json`,
		`/surface/app-evolution`,
		`captureActiveAppContext`,
		`data-apps-evolve`,
	} {
		if !bytes.Contains(AppScript, []byte(token)) {
			t.Fatalf("AppScript missing App Evolution symbol %q", token)
		}
	}
}

func TestAppEvolutionSecurityAndHelpersNode(t *testing.T) {
	node, err := exec.LookPath("node")
	if err != nil {
		t.Skip("node unavailable locally")
	}
	scriptPath, err := filepath.Abs(filepath.Join("app", "app-evolution.js"))
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	harness := `
const assert = require('node:assert/strict');
const fs = require('node:fs');

const src = fs.readFileSync(process.argv[1], 'utf8');
assert.equal(/\.innerHTML\s*=|\.outerHTML\s*=|insertAdjacentHTML/.test(src), false, 'app-evolution.js must be DOM-only');
assert.equal(/\bon[a-z]+\s*=/i.test(src), false, 'app-evolution.js must not use inline handlers');

const fetchCalls = src.match(/win\.fetch\([\s\S]*?\}\)/g) || [];
assert.ok(fetchCalls.length >= 2, 'expected GET and POST fetches');
for (const call of fetchCalls) {
  assert.ok(/credentials\s*:\s*'omit'/.test(call), 'fetch missing credentials: omit');
  assert.ok(/cache\s*:\s*'no-store'/.test(call), 'fetch missing cache: no-store');
}

require(process.argv[1]);
const api = globalThis.WorldAppEvolution;
assert.ok(api);
assert.equal(api.formatEvoDate('2026-12-26T09:18:45+01:00'), '2026-12-26 09:18');

const cap = api.captureActiveAppContext('files', {
  WorldFilesWorkbench: {
    _instance: {
      state: {
        filename: 'deck.pptx',
        formatMode: 1,
        exportExt: '.pptx',
        viewMode: 'split',
        chainTrail: ['files', 'docparse'],
        lastSavedRef: 'app-run:files/run-1-abcdef/deck.pptx',
      },
    },
  },
});
assert.deepEqual(cap.runRefs, ['app-run:files/run-1-abcdef/deck.pptx']);
assert.ok(cap.contextJSON.includes('deck.pptx'));
`
	out, err := exec.CommandContext(ctx, node, "-e", harness, scriptPath).CombinedOutput()
	if err != nil {
		t.Fatalf("node app-evolution test failed: %v\n%s", err, out)
	}
}
