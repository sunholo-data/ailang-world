package surfacepage

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestMCPWorkbenchBrowserCapturedArtifactsDOM(t *testing.T) {
	node := os.Getenv("WORLD_EXEC_NODE")
	if node == "" {
		var err error
		node, err = exec.LookPath("node")
		if err != nil {
			t.Skip("node unavailable locally")
		}
	}
	scriptPath, err := filepath.Abs(filepath.Join("app", "mcp-workbench.js"))
	if err != nil {
		t.Fatal(err)
	}

	// Verify DOM-only rendering of captured browser download/screenshot links
	// and strict rejection of unsafe non-/surface/app-runs/blob URLs.
	jsHarness := `
const fs = require('fs');
const vm = require('vm');
const assert = require('assert');

class El {
  constructor(tag) {
    this.tagName = String(tag).toUpperCase();
    this.className = '';
    this.textContent = '';
    this.title = '';
    this.hidden = false;
    this.type = '';
    this.id = '';
    this.attrs = {};
    this.children = [];
    this.listeners = {};
  }
  setAttribute(k, v) { this.attrs[k] = String(v); }
  getAttribute(k) { return this.attrs[k]; }
  appendChild(c) { this.children.push(c); return c; }
  replaceChildren(...cs) { this.children = cs; }
  addEventListener(ev, fn) { (this.listeners[ev] ||= []).push(fn); }
  querySelectorAll(pred) {
    const out = [];
    const walk = (n) => {
      for (const c of n.children || []) {
        if (pred(c)) out.push(c);
        walk(c);
      }
    };
    walk(this);
    return out;
  }
}

const doc = {
  createElement: (t) => new El(t),
  getElementById: () => null,
  readyState: 'complete',
  addEventListener: () => {},
};
const sandbox = { window: {}, document: doc, URL, URLSearchParams, console };
sandbox.window = sandbox;
vm.runInNewContext(fs.readFileSync(process.argv[1], 'utf8'), sandbox);

const api = sandbox.WorldMCPWorkbench;
assert(api && typeof api.renderBrowserCaptureToDOM === 'function', 'missing renderBrowserCaptureToDOM');

const container = new El('div');
api.renderBrowserCaptureToDOM(container, {
  title: 'World Surface',
  url: 'http://127.0.0.1:7644/surface',
  images: [],
  roots: [],
  stats: { nodes: 0, links: 0, headings: 0 },
  rawText: 'Page URL: http://127.0.0.1:7644/surface',
}, doc, {
  capturedOutputs: [
    {
      name: 'invoice.pdf',
      bytes: 2048,
      sha256: 'abcdef1234567890abcdef1234567890abcdef1234567890abcdef1234567890',
      download_url: '/surface/app-runs/blob?app=browser&run=run-1-abcdef&file=invoice.pdf&download=1',
    },
    {
      name: 'xss.html',
      bytes: 64,
      sha256: '1111111111111111111111111111111111111111111111111111111111111111',
      download_url: 'javascript:alert(1)',
    },
    {
      name: 'external.pdf',
      bytes: 64,
      sha256: '2222222222222222222222222222222222222222222222222222222222222222',
      download_url: 'https://evil.example/payload.pdf',
    },
  ],
});

const links = container.querySelectorAll((el) => el.tagName === 'A' && el.getAttribute('data-browser-artifact'));
assert.strictEqual(links.length, 1, 'expected exactly 1 safe artifact link, got ' + links.length);
assert.strictEqual(links[0].getAttribute('data-browser-artifact'), 'invoice.pdf');
assert.strictEqual(links[0].getAttribute('download'), 'invoice.pdf');
assert(links[0].getAttribute('href').startsWith('/surface/app-runs/blob?'), 'unexpected href: ' + links[0].getAttribute('href'));
assert(links[0].textContent.includes('invoice.pdf'), 'expected invoice.pdf label');
assert(links[0].title.includes('sha256:abcdef123456'), 'expected sha256 prefix in title');
console.log('OK');
`
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, node, "-e", jsHarness, scriptPath)
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("node harness failed: %v\n%s", err, string(out))
	}
	if !strings.Contains(string(out), "OK") {
		t.Fatalf("unexpected node output: %s", string(out))
	}
}
