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

func runPageHarness(t *testing.T, scriptName string, script, page []byte, harness, section string) {
	t.Helper()
	node := os.Getenv("WORLD_EXEC_NODE")
	if node == "" {
		var err error
		node, err = exec.LookPath("node")
		if err != nil {
			t.Skip("node unavailable locally")
		}
	}
	dir := t.TempDir()
	for name, data := range map[string][]byte{
		scriptName:   script,
		"index.html": page,
		"harness.js": []byte(harness),
	} {
		if err := os.WriteFile(filepath.Join(dir, name), data, 0o600); err != nil {
			t.Fatal(err)
		}
	}
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, node, filepath.Join(dir, "harness.js"), section)
	cmd.Dir = dir
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("node harness %s: %v\n%s", section, err, out)
	}
	if !strings.Contains(string(out), "HARNESS "+section+" PASS") {
		t.Fatalf("harness pass line missing: %s", out)
	}
}

func TestApprovePageScript(t *testing.T) {
	runPageHarness(t, "approve.js", ApproveScript, ApprovePage, approveDecideHarness, "approve")
}

func TestDecidePageScript(t *testing.T) {
	runPageHarness(t, "decide.js", DecideScript, DecidePage, approveDecideHarness, "decide")
}

const approveDecideHarness = `
const assert = require('node:assert/strict');
const fs = require('node:fs');
const vm = require('node:vm');
const nodeCrypto = require('node:crypto');

const HTML = fs.readFileSync('index.html', 'utf8');
const shaHex = (b) => nodeCrypto.createHash('sha256').update(b).digest('hex');

class El {
  constructor(doc, tag, id, hidden) {
    Object.assign(this, {
      doc, tagName: tag.toUpperCase(), id: id || '', hidden: !!hidden,
      disabled: false, open: false, value: '', href: '', download: '',
      className: '', dir: '', title: '', dataset: {}, attrs: {}, kids: [],
      _text: '', parentNode: null, on: {}
    });
  }
  get textContent() {
    if (this.kids.length === 0) return this._text;
    return this._text + this.kids.map((k) => (typeof k === 'string' ? k : k.textContent)).join('');
  }
  set textContent(v) {
    this._text = String(v);
    this.kids = [];
  }
  set innerHTML(_) { throw new Error('innerHTML is forbidden'); }
  append(...nodes) {
    for (const n of nodes) {
      if (typeof n === 'string') {
        this.kids.push(n);
      } else {
        n.parentNode = this;
        this.kids.push(n);
        if (n.id) this.doc.byId.set(n.id, n);
      }
    }
  }
  toggleAttribute(name, force) {
    if (force) this.attrs[name] = '';
    else delete this.attrs[name];
  }
  hasAttribute(name) { return Object.prototype.hasOwnProperty.call(this.attrs, name); }
  addEventListener(ev, fn) { (this.on[ev] = this.on[ev] || []).push(fn); }
  click() { for (const fn of (this.on.click || [])) fn(); }
  get previousElementSibling() {
    if (!this.parentNode) return null;
    const elems = this.parentNode.kids.filter((k) => typeof k !== 'string');
    const i = elems.indexOf(this);
    return i > 0 ? elems[i - 1] : null;
  }
  findAll(pred, out = []) {
    if (pred(this)) out.push(this);
    for (const k of this.kids) if (typeof k !== 'string') k.findAll(pred, out);
    return out;
  }
}

function makeDoc(html) {
  const byId = new Map();
  const doc = {
    byId,
    body: null,
    getElementById: (id) => byId.get(id) || null,
    createElement: (tag) => new El(doc, tag, '', false),
    querySelectorAll: (sel) => {
      if (sel === '[id^="f-"]') {
        const res = [];
        for (const [id, el] of byId.entries()) if (id.startsWith('f-')) res.push(el);
        return res;
      }
      return [];
    }
  };
  doc.body = new El(doc, 'body', '', false);
  const tagRe = /<([a-z0-9]+)\b([^>]*)>/gi;
  let m;
  while ((m = tagRe.exec(html)) !== null) {
    const tag = m[1], attrs = m[2];
    const idm = /\bid="([^"]+)"/.exec(attrs);
    if (!idm) continue;
    const hidden = /\bhidden\b/.test(attrs);
    const e = new El(doc, tag, idm[1], hidden);
    byId.set(e.id, e);
  }
  return doc;
}

// flush returns once the page is idle: no fetch, credential or WebCrypto call is
// pending for several event-loop turns. A fixed sleep alone loses to a slow host.
let pending = 0;
const track = (fn) => (...args) => {
  pending++;
  return Promise.resolve().then(() => fn(...args)).finally(() => { pending--; });
};
const trackedSubtle = new Proxy(nodeCrypto.webcrypto.subtle, {
  get: (target, name) => (typeof target[name] === 'function' ? track(target[name].bind(target)) : target[name])
});
const flush = async () => {
  await new Promise((r) => setTimeout(r, 30));
  for (let idle = 0; idle < 5; idle = pending === 0 ? idle + 1 : 0) {
    await new Promise((r) => setTimeout(r, 1));
  }
};

function runScript(src, { pathname, origin = 'http://127.0.0.1:7644', fetchImpl, credImpl }) {
  const doc = makeDoc(HTML);
  const ctx = {
    document: doc,
    location: { pathname, origin, hostname: '127.0.0.1' },
    fetch: track(fetchImpl),
    crypto: { subtle: trackedSubtle },
    navigator: { credentials: { get: track(credImpl || (async () => { throw new Error('unexpected cred'); })) } },
    URL: { createObjectURL: () => 'blob:http://127.0.0.1:7644/test' },
    Blob, Uint8Array, DataView, BigInt, TextEncoder, TextDecoder, AbortController,
    performance: { now: () => 1000 },
    btoa: (s) => Buffer.from(s, 'binary').toString('base64'),
    atob: (s) => Buffer.from(s, 'base64').toString('binary'),
    setTimeout, clearTimeout,
    addEventListener: () => {}
  };
  vm.runInNewContext(src, ctx, { filename: 'page.js' });
  return doc;
}

async function testApprove() {
  const src = fs.readFileSync('approve.js', 'utf8');
  const id = 'mr-0123456789abcdef';
  const reqObj = {
    schema: 'world/mint-request/v1',
    episode: 'world-agy-2612071416',
    agent: 'agy <script>x</script>',
    model: 'gemini-4',
    task: '/tmp/task-calm-ui.md',
    grants: [
      { effect: 'Workspace.Read', scope: 'workspace', budget: 5000 },
      { effect: 'Workspace.Write', scope: 'host/surfacepage', budget: 500 },
      { effect: 'Workspace.Delete', scope: 'workspace', budget: 20 },
      { effect: 'Workspace.Exec', scope: 'profile', budget: 600 },
      { effect: 'Ailang.RunNet', scope: '<img onerror=1>', budget: 100 }
    ],
    ttl_s: 43200,
    worktree: '/Users/test/.ailang/world-ws/world-agy-2612071416',
    reuse: false,
    degraded: false,
    repo: '/Users/test/dev/ailang-world',
    branch: 'dev',
    git: '/usr/bin/git',
    workspace_root: '/Users/test/.ailang/world-ws',
    profile: { project: 'ailang-world', digest: 'sha256:abc' },
    profiles_dir: '/Users/test/.ailang/profiles',
    world_db: '/Users/test/.ailang/world.db',
    credentials_db: '/Users/test/.ailang/creds.db',
    session_file: '/Users/test/.ailang/session',
    mcp_config: '/Users/test/.ailang/mcp.json',
    daemon: {
      addr: '127.0.0.1:7644',
      vcs_revision: 'c3ca53d',
      vcs_modified: false,
      executable_sha256: 'a'.repeat(64),
      go_version: 'go1.26.4'
    }
  };
  const reqBytes = Buffer.from(JSON.stringify(reqObj), 'utf8');
  const card = {
    id,
    digest: shaHex(reqBytes),
    request: reqBytes.toString('base64url'),
    challenge: '11'.repeat(32),
    expires: 1800000000,
    consumed: false,
    approvedBy: '',
    passkeys: [{ origin: 'http://127.0.0.1:7644', rp: '127.0.0.1', allow: ['AQID'] }]
  };

  let posted = null, seenChallenge = null;
  const doc = runScript(src, {
    pathname: '/surface/approve/' + id,
    fetchImpl: async (url, init) => {
      if (url === '/surface/requests/' + id) {
        return { status: 200, text: async () => JSON.stringify(card) };
      }
      if (url === '/surface/approve/' + id && init && init.method === 'POST') {
        posted = JSON.parse(init.body);
        return { status: 200, text: async () => JSON.stringify({ approvedBy: 'passkey:mark', next: 'minting' }) };
      }
      throw new Error('unexpected fetch ' + url);
    },
    credImpl: async (opts) => {
      seenChallenge = Buffer.from(opts.publicKey.challenge);
      return {
        id: 'AQID', rawId: new Uint8Array([1, 2, 3]), type: 'public-key',
        response: {
          clientDataJSON: new Uint8Array([4]), authenticatorData: new Uint8Array([5]),
          signature: new Uint8Array([6]), userHandle: null
        }
      };
    }
  });
  await flush();

  assert.equal(doc.body.dataset.state, 'ready');
  assert.equal(doc.getElementById('hero-title').textContent, 'agy <script>x</script> wants access to ailang-world');
  assert.equal(doc.getElementById('mode-badge').textContent, 'Git worktree');
  assert.equal(doc.getElementById('reuse-badge').textContent, 'New worktree');
  assert.equal(doc.getElementById('profile-badge').textContent, 'Profile: ailang-world');
  assert.equal(doc.getElementById('grants-count').textContent, '5 grants');
  const pills = doc.getElementById('grants-pills').kids;
  assert.equal(pills.length, 5);
  assert.equal(pills[0].dataset.tier, 'read');
  assert.equal(pills[1].dataset.tier, 'write');
  assert.equal(pills[2].dataset.tier, 'elevated');
  assert.equal(pills[3].dataset.tier, 'elevated');
  assert.equal(pills[4].dataset.tier, 'elevated');
  assert.equal(doc.getElementById('f-ttl_s').previousElementSibling.textContent, 'Session lifetime (s) (12.0 h)');
  assert.equal(doc.getElementById('go').hidden, false);
  assert.equal(doc.getElementById('dismiss').hidden, false);
  assert.equal(doc.getElementById('ssh').hidden, false);
  assert.equal(doc.getElementById('ssh').open, false);

  // Trigger passkey approve
  doc.getElementById('go').click();
  await flush();
  assert.equal(doc.body.dataset.state, 'recorded');
  assert.equal(posted.v, 1);
  assert.equal(posted.digest, card.digest);
  assert.ok(seenChallenge && seenChallenge.length === 32);

  // No-passkey origin opens SSH details automatically
  const noPkCard = Object.assign({}, card, { passkeys: [] });
  const doc2 = runScript(src, {
    pathname: '/surface/approve/' + id,
    fetchImpl: async () => ({ status: 200, text: async () => JSON.stringify(noPkCard) })
  });
  await flush();
  assert.equal(doc2.body.dataset.state, 'ready');
  assert.equal(doc2.getElementById('go').hidden, true);
  assert.equal(doc2.getElementById('origin-note').hidden, false);
  assert.equal(doc2.getElementById('ssh').open, true);

  console.log('HARNESS approve PASS');
}

async function testDecide() {
  const src = fs.readFileSync('decide.js', 'utf8');
  const reqObj = {
    effect: 'Human.Approve',
    scope: '## Class C Break\n\n- Delete **stale** \x60cache/\x60 files\n- Safe text: <script>alert(1)</script>\n\n\x60\x60\x60\nrm -rf cache\n\x60\x60\x60',
    cost: 1,
    requester: 'agent-1',
    now: 1799999000
  };
  const reqBytes = Buffer.from(JSON.stringify(reqObj), 'utf8');
  const reqRef = 'sha256:' + shaHex(reqBytes);
  const pktObj = {
    packetHash: 'sha256:' + '22'.repeat(32),
    proposalHash: 'sha256:' + '33'.repeat(32),
    requestRef: reqRef,
    createdAt: 1799999001,
    deadlineAt: 1800001000,
    escalationsRemaining: 2,
    policy: 'sha256:' + '44'.repeat(32)
  };
  const pktBytes = Buffer.from(JSON.stringify(pktObj), 'utf8');
  const pktRef = 'sha256:' + shaHex(pktBytes);
  const subj = {
    v: 1,
    request: reqRef,
    requestBytes: reqBytes.toString('base64url'),
    packet: pktRef,
    packetBytes: pktBytes.toString('base64url'),
    entry: 42,
    proposal: pktObj.proposalHash,
    now: 1799999100,
    window: { min: 1799999101, max: 1799999700 },
    refusal: '',
    reserved: '',
    decidedBy: '',
    decision: '',
    passkeys: [{ origin: 'http://127.0.0.1:7644', rp: '127.0.0.1', allow: ['AQID'] }],
    ssh: { namespace: 'world-decision@sunholo' }
  };

  let posted = null, decided = false;
  const doc = runScript(src, {
    pathname: '/surface/decide/' + reqRef,
    fetchImpl: async (url, init) => {
      if (url === '/surface/decisions/' + reqRef) {
        const cur = decided ? Object.assign({}, subj, { decision: 'deny', decidedBy: 'passkey:mark' }) : subj;
        return { status: 200, text: async () => JSON.stringify(cur) };
      }
      if (url === '/surface/decide/' + reqRef && init && init.method === 'POST') {
        posted = JSON.parse(init.body);
        decided = true;
        return { status: 200, text: async () => JSON.stringify({ v: 1, decided: 'deny', request: reqRef, decision: 'sha256:dec', decidedBy: 'passkey:mark' }) };
      }
      throw new Error('unexpected fetch ' + url);
    },
    credImpl: async () => ({
      id: 'AQID', rawId: new Uint8Array([1, 2, 3]), type: 'public-key',
      response: {
        clientDataJSON: new Uint8Array([4]), authenticatorData: new Uint8Array([5]),
        signature: new Uint8Array([6]), userHandle: null
      }
    })
  });
  await flush();

  assert.equal(doc.body.dataset.state, 'ready');
  assert.equal(doc.getElementById('hero-title').textContent, 'Approve Human.Approve?');
  assert.equal(doc.getElementById('effect-badge').textContent, 'Human.Approve');
  assert.equal(doc.getElementById('cost-badge').textContent, 'Cost 1');
  assert.equal(doc.getElementById('escalations-badge').textContent, '2 escalations left');
  assert.equal(doc.getElementById('workbench-link').hidden, false);

  // Verify DOM-only Markdown rendering in #scope-rendered
  const scopeBox = doc.getElementById('scope-rendered');
  assert.equal(scopeBox.findAll((e) => e.tagName === 'H4').length, 1);
  assert.equal(scopeBox.findAll((e) => e.tagName === 'UL').length, 1);
  assert.equal(scopeBox.findAll((e) => e.tagName === 'LI').length, 2);
  assert.equal(scopeBox.findAll((e) => e.tagName === 'STRONG').length, 1);
  assert.equal(scopeBox.findAll((e) => e.tagName === 'PRE').length, 1);
  assert.ok(scopeBox.textContent.includes('<script>alert(1)</script>'));

  // Exact 13 f-* elements (12 canonical + f-entry)
  assert.equal(doc.querySelectorAll('[id^="f-"]').length, 13);
  assert.equal(doc.getElementById('go').hidden, false);
  assert.equal(doc.getElementById('deny').hidden, false);
  assert.equal(doc.getElementById('ssh').open, false);

  // Deny with passkey
  doc.getElementById('deny').click();
  await flush();
  assert.equal(posted.verb, 'deny');
  assert.equal(doc.body.dataset.state, 'decided');
  assert.equal(doc.getElementById('go').hidden, true);
  assert.equal(doc.getElementById('deny').hidden, true);
  assert.equal(doc.getElementById('controls').hidden, true);

  // No-passkey origin opens SSH details
  const noPkSubj = Object.assign({}, subj, { passkeys: [] });
  const doc2 = runScript(src, {
    pathname: '/surface/decide/' + reqRef,
    fetchImpl: async () => ({ status: 200, text: async () => JSON.stringify(noPkSubj) })
  });
  await flush();
  assert.equal(doc2.body.dataset.state, 'ready');
  assert.equal(doc2.getElementById('go').hidden, true);
  assert.equal(doc2.getElementById('deny').hidden, true);
  assert.equal(doc2.getElementById('ssh').open, true);

  console.log('HARNESS decide PASS');
}

(async () => {
  const section = process.argv[2];
  if (section === 'approve') await testApprove();
  else if (section === 'decide') await testDecide();
  else throw new Error('unknown section ' + section);
})().catch((e) => { console.error(e); process.exit(1); });
`
