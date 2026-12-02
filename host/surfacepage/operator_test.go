package surfacepage

import (
	"context"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
	"time"

	"github.com/sunholo-data/ailang-world/host/approval"
	"github.com/sunholo-data/ailang-world/host/approval/approvaltest"
)

func runOperatorScript(t *testing.T, asset []byte, harness string) {
	t.Helper()
	node := os.Getenv("WORLD_EXEC_NODE")
	if node == "" {
		var err error
		node, err = exec.LookPath("node")
		if err != nil {
			t.Skip("node is required to execute the served script")
		}
	}
	path := filepath.Join(t.TempDir(), "asset.js")
	if err := os.WriteFile(path, asset, 0600); err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, node, "-e", harness, path)
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("%v\n%s", err, out)
	}
}

func TestOperatorCardStatusDisconnected(t *testing.T) {
	const origin, rp = "http://localhost:7644", "localhost"
	digest := sha256.Sum256([]byte("operator-card fixture"))
	challenge := [32]byte{9}
	message, err := approval.OperatorActionMessage(digest, challenge, 1600)
	if err != nil {
		t.Fatal(err)
	}
	hash := sha256.Sum256(message)
	key := approvaltest.NewPasskey(approval.AlgES256, 93)
	fixture, err := json.Marshal(map[string]any{
		"digest": hex.EncodeToString(digest[:]), "message": hex.EncodeToString(message), "hash": hex.EncodeToString(hash[:]),
		"credential": base64.RawURLEncoding.EncodeToString(key.CredentialID()),
		"assertion":  json.RawMessage(key.Assert(origin, rp, hash, 2)),
	})
	if err != nil {
		t.Fatal(err)
	}
	runOperatorScript(t, OperatorScript, "const fixture = "+string(fixture)+";\n"+`
const fs = require('node:fs'), vm = require('node:vm'), assert = require('node:assert/strict');
const path = '/surface/operator-actions/oa-' + 'a'.repeat(32), origin = 'http://localhost:7644';
const nodes = {}, events = {}, sent = [];
const node = id => nodes[id] ??= { textContent: '', dataset: {state: 'requested'},
  focus() { events.focus = id; }, addEventListener(k, f) { events[id] = f; }, removeAttribute() { delete this.href; } };
const status = {v:1, id:path.split('/').pop(), episode:'e-1', kind:'start', href:path, statusHref:path+'/status.json',
  state:'requested', now:1001, createdAt:1000, expiresAt:1600};
const c = {post:path+'/confirm', digest:fixture.digest, messageHex:fixture.message, passkeys:[{origin:'http://localhost:7645',rp:'localhost',allow:['Ag']},
  {origin,rp:'not-localhost',allow:['Aw']},{origin,rp:'localhost',allow:[fixture.credential]}]};
node('operator-ceremony').textContent = JSON.stringify(c);
const get = { ...status, now:1002 };
let response = get, code = 200, poll, asked;
const context = {document:{getElementById:node}, location:{pathname:path,origin,hostname:'localhost'}, atob, AbortSignal,
  crypto:require('node:crypto').webcrypto, navigator:{credentials:{get: async options => {
    asked = options;
    return {toJSON: () => fixture.assertion};
  }}}, setTimeout: f => (poll = f, 1), clearTimeout: () => {},
  fetch: async (url, options) => { sent.push([url, options]); if (!response) throw Error('offline');
    return {status:code,json:async()=>response}; }};
vm.runInNewContext(fs.readFileSync(process.argv[1], 'utf8'), context);
(async () => {
  assert.equal(events.focus,'operator-title');
  assert.equal(sent.filter(([,o])=>o.method==='POST').length,0);
  await new Promise(setImmediate);
  assert.match(node('operator-progress').textContent, /Status at 1002/);
  assert.equal(node('operator-controls').hidden,false);
  assert.equal(node('operator-key').hidden,false);
  assert.equal(sent[0][0],path+'/status.json');
  assert.equal(sent[0][1].redirect,'error');
  assert.equal(sent[0][1].credentials,'omit');
  assert.equal(sent[0][1].cache,'no-store');
  assert(sent[0][1].signal instanceof AbortSignal);
  response = null; await poll();
  assert.match(node('operator-progress').textContent,/Disconnected.*1002/);
  assert.equal(node('operator-state').textContent,'requested');
  response = { ...get, state:'invented' }; await poll();
  assert.match(node('operator-progress').textContent,/Disconnected/);
  response = { error:'BadRequest', reason:'send a v1 digest and one key artifact' }; code = 400;
  node('operator-signature').value = 'y';
  await events['operator-sign']();
  const [u, p] = sent.find(([,o])=>o.method==='POST');
  assert.equal(u,path+'/confirm');
  assert.deepEqual(JSON.parse(p.body),{v:1,digest:c.digest,sshsig:'y'});
  assert.equal(events.focus,'operator-answer');
  assert.match(node('operator-answer').textContent,/Not confirmed \(HTTP 400\): BadRequest/);
  for (const [refused, statusCode] of [['NotApproved',422],['Expired',409]]) {
    response = {error:refused,reason:'fixture refusal'}; code = statusCode;
    await events['operator-sign']();
    assert(node('operator-answer').textContent.includes(refused));
  }
  response = {...get,state:'expired'}; code = 200; await poll();
  assert.equal(node('operator-controls').hidden,true);
  response = get; await poll();
  code = 200;
  for (const edit of [{result:'fake'},{approvedBy:[]},{approvedBy:''},{state:'invented'}]) {
    response = {...get, result:'confirmed', approvedBy:'webauthn:fixture', ...edit};
    await events['operator-sign']();
    assert.match(node('operator-answer').textContent,/Not confirmed/);
  }
  response = {...get, state:'confirmed', result:'confirmed', approvedBy:'webauthn:fixture'};
  await events['operator-key']();
  assert.equal(asked.publicKey.userVerification,'required');
  assert.equal(asked.publicKey.rpId,'localhost');
  assert.equal(Buffer.from(asked.publicKey.allowCredentials[0].id).toString('base64url'),fixture.credential);
  assert.equal(Buffer.from(asked.publicKey.challenge).toString('hex'),fixture.hash);
  assert.deepEqual(JSON.parse(sent.filter(([,o])=>o.method==='POST').at(-1)[1].body),{v:1,digest:c.digest,webauthn:fixture.assertion});
  assert.match(node('operator-answer').textContent,/Confirmed by webauthn:fixture/);
  assert.equal(node('operator-controls').hidden,true);
  response = {...get,state:'launched',reportHref:'/v1/episodes/e-1/report'}; await poll();
  assert.equal(node('operator-report').href,response.reportHref);
  assert.equal(node('operator-state').textContent,'launched');
  response = {...response,reportHref:{toString:()=>'/v1/episodes/e-1/report'}}; await poll();
  assert.equal(node('operator-report').href,undefined);
  assert.equal(node('operator-report').hidden,true);
  // S10d: the confirm link to the linked V3 card is shown only for an exact same-origin path.
  const confirm = '/surface/confirm/vr-0123456789abcdef';
  response = {...get,kind:'finish',state:'awaiting-pr-confirmation',confirmHref:confirm}; await poll();
  assert.equal(node('operator-confirm').href,confirm);
  assert.equal(node('operator-confirm').hidden,false);
  for (const bad of [undefined, confirm+'x', {toString:()=>confirm}]) {
    response = {...get,kind:'finish',state:'awaiting-pr-confirmation',confirmHref:bad}; await poll();
    assert.equal(node('operator-confirm').href,undefined,String(bad));
    assert.equal(node('operator-confirm').hidden,true,String(bad));
    response = {...get,kind:'finish',state:'awaiting-pr-confirmation',confirmHref:confirm}; await poll();
    assert.equal(node('operator-confirm').href,confirm);
  }
})().catch(e=>{ console.error(e); process.exitCode=1; });
`)
}

func TestOperatorCardLinkAllowlist(t *testing.T) {
	runOperatorScript(t, OperatorScript, `
const assert = require('node:assert/strict'), {pathID,statusFor,ceremonyFor,passkeyProof} = require(process.argv[1]);
const id = 'oa-'+'a'.repeat(32), p = '/surface/operator-actions/'+id;
const s = {v:1,id,episode:'e-1',kind:'start',state:'launched',now:1,createdAt:1,expiresAt:601,href:p,statusHref:p+'/status.json'};
const h = '/v1/episodes/e-1/report';
assert.equal(pathID(p),id);
assert.equal(statusFor({...s,reportHref:h}, p).reportHref,h);
for (const bad of [p+'x','x'+p,p+'\n', 'x\n'+p, p+'\nx',p.toUpperCase(),p+'A',p.slice(0,-1),p+'a',p+'?x',p+'#x',p+'/status.json',
  '//localhost'+p,'https://user@localhost:7644'+p,{toString:()=>p}]) assert.equal(pathID(bad),undefined,JSON.stringify(bad));
for (const bad of [h+'x','x'+h,h+'\n',h.toUpperCase(),h+'?q',h+'#f','//localhost'+h,'https://localhost:2'+h,
  'http://user@localhost'+h,'/surface/confirm/vr-0123456789abcdef','https://github.com/sunholo-data/ailang-world/pull/604','/v1/episodes/other/report',{toString:()=>h}]) assert.equal(statusFor({...s,reportHref:bad},p).reportHref,'');
// S10d: the confirm link is exactly /surface/confirm/vr-<16 hex>, a string, same-origin.
const v = '/surface/confirm/vr-0123456789abcdef';
assert.equal(statusFor({...s,confirmHref:v},p).confirmHref,v);
assert.equal(statusFor(s,p).confirmHref,'');
for (const bad of [v+'x','x'+v,v+'\n','x\n'+v,v+'\nx',v.toUpperCase(),'/surface/confirm/vr-0123456789ABCDEF',v.slice(0,-1),v+'0',
  '/surface/confirm/vr-0123456789abcdeg','/surface/confirm/xr-0123456789abcdef','/surface/confirm/0123456789abcdef','/surface/confirm/vr-',
  v+'?x',v+'#x',v+'/','/'+v,'//localhost'+v,'https://localhost:7644'+v,'http://user@localhost'+v,'/surface/confirm/../confirm/vr-0123456789abcdef',
  '/surface/confirmations/vr-0123456789abcdef',p+'/confirm',h,{toString:()=>v},[v],1,null])
  assert.equal(statusFor({...s,confirmHref:bad},p).confirmHref,'',JSON.stringify(bad));
for (const episode of ['A', '_a', '-a', 'a_b', '', 'a'.repeat(65), 'a\n','!a','!\na']) assert.equal(statusFor({...s,episode},p),null);
for (const [k,v] of Object.entries({v:'1',episode:['e-1'],id:id+'x',href:p+'#',statusHref:{href:p},state:'ok',now:'1',expiresAt:null,createdAt:[],runnerSeenAt:'1',terminalAt:'2',reason:1,kind:'unknown'}))
  assert.equal(statusFor({...s,[k]:v},p),null,k);
const c = {post:p+'/confirm',digest:'b'.repeat(64),messageHex:'abcd'};
assert.equal(ceremonyFor(c,p),c);
assert.equal(ceremonyFor(null,p),null);
assert.equal(statusFor(null,p),null);
(async()=>{
 const origin='http://localhost:7644', rp='localhost';
 const get=()=>assert.fail('credential requested without enrolled fixture');
 for (const passkeys of [null,{},[],[{origin,rp:'other',allow:['AQ']}],
   [{origin:'http://localhost:1',rp,allow:['AQ']}],[{origin,rp,allow:[]}],[{origin,rp,allow:{}}]]) {
  await assert.rejects(passkeyProof({...c,passkeys},origin,rp,require('node:crypto').webcrypto,{get}),/No passkey/);
 }
})().catch(e=>{console.error(e);process.exitCode=1;});
for (const [k,v] of [['post',c.post+'#'],['post',{toString:()=>c.post}],['digest','A'.repeat(64)],['digest',1],['digest',[c.digest]],['messageHex','a'],['messageHex',12],['messageHex',[c.messageHex]]])
  assert.equal(ceremonyFor({...c,[k]:v},p),null,k);
`)
}

func TestOperatorReviewDetachedLiveness(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	t.Run("detached-and-superseded", func(t *testing.T) {
		runOperatorScript(t, AppScript, `
const assert = require('node:assert/strict');
const {showOperatorReview} = require(process.argv[1]);
const panel = {argv:['ailang-worldd','episode','finish','ep','--preset','p','--confirm-on-surface'],
  catalogueGeneration:1, body:'fixture review'};
async function press(connected, current) {
  let click, writes=0, posts=0, navigation=0;
  const node = () => ({value:'', append(){}, focus(){}, setAttribute(){}, addEventListener(event, fn) {
    assert.equal(event, 'click'); click=fn;
  }});
  const body = {textContent:'fixture body', replaceWith(){}};
  const el = {isConnected:true, querySelector(){return body;}};
  let active=true;
  showOperatorReview(panel, () => active, {
    doc:{createElement:node}, show:()=>el, storage:{
      getItem:()=>null, setItem(){ writes++; }, removeItem(){ writes++; }
    },
    fetch: async () => { posts++; throw Error('fixture loses reply'); },
    assign: () => { navigation++; }, random: bytes => bytes, timeout: () => undefined,
  });
  assert.equal(typeof click,'function','the production click handler was installed');
  el.isConnected=connected;
  active=current;
  await click();
  return {writes,posts,navigation};
}
(async () => {
  assert.deepEqual(await press(true,true),{writes:1,posts:1,navigation:0},'live control must submit once');
  assert.deepEqual(await press(false,false),{writes:0,posts:0,navigation:0},'detached superseded panel sent a request');
})().catch(err=>{ process.exitCode=1; console.error(err); });
`)
	})
	t.Run("closed-current-after-post", func(t *testing.T) {
		runOperatorScript(t, AppScript, `
const assert = require('node:assert/strict');
const {showOperatorReview} = require(process.argv[1]);
const panel = {argv:['ailang-worldd','episode','finish','ep','--preset','p','--confirm-on-surface'],
  catalogueGeneration:1, body:'fixture review'};
const id = 'oa-' + 'a'.repeat(32), href = '/surface/operator-actions/' + id;
const status = {v:1, id, href, statusHref:href+'/status.json', episode:'ep', kind:'finish',
  state:'requested', now:1001, createdAt:1001, expiresAt:1601};
async function submit(close) {
  let click, reply, posts=0, draft=null;
  const destinations = [];
  const node = () => ({value:'', append(){}, focus(){}, setAttribute(){}, addEventListener(event, fn) {
    assert.equal(event, 'click'); click=fn;
  }});
  const body = {textContent:'fixture body', replaceWith(){}};
  const el = {isConnected:true, querySelector(){return body;}};
  // Closing a panel disconnects it without changing the bar turn.
  showOperatorReview(panel, () => true, {
    doc:{createElement:node}, show:()=>el, storage:{
      getItem:()=>draft, setItem(_, value){ draft=value; }, removeItem(){ draft=null; }
    },
    fetch: () => { posts++; return new Promise(resolve => { reply=resolve; }); },
    assign: path => { destinations.push(path); }, random: bytes => bytes, timeout: () => undefined,
  });
  const pending = click();
  assert.equal(posts,1);
  const originalDraft = draft;
  assert.equal(typeof originalDraft,'string');
  if (close) el.isConnected=false;
  reply({status:200,json:async () => status});
  await pending;
  return {destinations,posts,draftCleared:draft===null,draftRetained:draft===originalDraft};
}
(async () => {
  assert.deepEqual(await submit(false),{destinations:[href],posts:1,draftCleared:true,draftRetained:false},
    'the live exact reply must navigate and clear its reconnect draft');
  assert.deepEqual(await submit(true),{destinations:[],posts:1,draftCleared:false,draftRetained:true},
    'closed current panel consumed the late reply');
})().catch(err=>{ process.exitCode=1; console.error(err); });
`)
	})
	// S11m (judge-470 j-live-connected-only): a panel still in the document whose bar turn has
	// moved on is not live.
	t.Run("connected-and-superseded", func(t *testing.T) {
		runOperatorScript(t, AppScript, `
const assert = require('node:assert/strict');
const {showOperatorReview} = require(process.argv[1]);
const panel = {argv:['ailang-worldd','episode','finish','ep','--preset','p','--confirm-on-surface'],
  catalogueGeneration:1, body:'fixture review'};
async function press(current) {
  let click, writes=0, posts=0, navigation=0, focuses=0;
  const node = () => ({value:'', append(){}, focus(){ focuses++; }, setAttribute(){}, addEventListener(event, fn) {
    assert.equal(event, 'click'); click=fn;
  }});
  const body = {textContent:'fixture body', replaceWith(){}};
  const el = {isConnected:true, querySelector(){return body;}};
  let active=true;
  showOperatorReview(panel, () => active, {
    doc:{createElement:node}, show:()=>el, storage:{
      getItem:()=>null, setItem(){ writes++; }, removeItem(){ writes++; }
    },
    fetch: async () => { posts++; throw Error('fixture loses reply'); },
    assign: () => { navigation++; }, random: bytes => bytes, timeout: () => undefined,
  });
  assert.equal(typeof click,'function','the production click handler was installed');
  focuses=0;
  active=current;
  await click();
  return {connected:el.isConnected,writes,posts,navigation,focuses};
}
(async () => {
  assert.deepEqual(await press(true),{connected:true,writes:1,posts:1,navigation:0,focuses:1},'live control must submit once');
  assert.deepEqual(await press(false),{connected:true,writes:0,posts:0,navigation:0,focuses:0},
    'connected superseded panel sent a request');
})().catch(err=>{ process.exitCode=1; console.error(err); });
`)
	})
	// S11m (judge-470 j-lateReply-guard-off, j-focus-guard-off): the submit's own current check
	// covers a reply but not a lost one, so a reply lost after the panel closed reaches only the
	// click handler's guards. Neither may write the status line nor move focus.
	t.Run("closed-before-lost-reply", func(t *testing.T) {
		runOperatorScript(t, AppScript, `
const assert = require('node:assert/strict');
const {showOperatorReview} = require(process.argv[1]);
const panel = {argv:['ailang-worldd','episode','finish','ep','--preset','p','--confirm-on-surface'],
  catalogueGeneration:1, body:'fixture review'};
async function lose(close) {
  let click, fail, posts=0, navigation=0, draft=null;
  const nodes = [], focused = [];
  const node = () => {
    const n = {value:'', textContent:'', append(){}, setAttribute(){}, focus(){ focused.push(n.id); },
      addEventListener(event, fn) { assert.equal(event, 'click'); click=fn; }};
    nodes.push(n);
    return n;
  };
  const body = {textContent:'fixture body', replaceWith(){}};
  const el = {isConnected:true, querySelector(){return body;}};
  showOperatorReview(panel, () => true, {
    doc:{createElement:node}, show:()=>el, storage:{
      getItem:()=>draft, setItem(_, value){ draft=value; }, removeItem(){ draft=null; }
    },
    fetch: () => { posts++; return new Promise((_, reject) => { fail=reject; }); },
    assign: () => { navigation++; }, random: bytes => bytes, timeout: () => undefined,
  });
  const info = nodes.find(n => n.id === 'operator-request-info');
  assert.ok(info && typeof click === 'function', 'the production status line and click handler exist');
  focused.length = 0;
  const pending = click();
  assert.equal(posts,1);
  const saved = draft;
  assert.equal(typeof saved,'string');
  if (close) el.isConnected=false;
  fail(Error('fixture loses reply'));
  await pending;
  return {posts,navigation,info:info.textContent,focused:focused.slice(),draftRetained:draft===saved};
}
(async () => {
  assert.deepEqual(await lose(false),{posts:1,navigation:0,
    info:'Request outcome unavailable. Use Reconnect to read or retry this request.',
    focused:['operator-request'],draftRetained:true},'the live panel must report the lost reply and focus Reconnect');
  assert.deepEqual(await lose(true),{posts:1,navigation:0,info:'',focused:[],draftRetained:true},
    'closed panel consumed the lost reply or took focus');
})().catch(err=>{ process.exitCode=1; console.error(err); });
`)
	})
}
