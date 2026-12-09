package daemon

import (
	"bytes"
	"encoding/json"
	"net/http"
	"os"
	"path/filepath"
	"reflect"
	"regexp"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/sunholo-data/ailang-world/host/authority"
	"github.com/sunholo-data/ailang-world/host/broker"
	"github.com/sunholo-data/ailang-world/host/hashref"
	"github.com/sunholo-data/ailang-world/host/store"
	"github.com/sunholo-data/ailang-world/host/transitionreg"
	"github.com/sunholo-data/ailang/serveapi/protocol"
)

func packageQuickstartBodies(t *testing.T) []string {
	t.Helper()
	doc, err := os.ReadFile("../../docs/QUICKSTART.md")
	if err != nil {
		t.Fatal(err)
	}
	_, section, found := strings.Cut(string(doc), "## 23. Use an attended package worker\n")
	section, _, _ = strings.Cut(section, "\n## ")
	matches := regexp.MustCompile(`-d '([^']+)'`).FindAllStringSubmatch(section, -1)
	if !found || len(matches) != 3 {
		t.Fatalf("Quickstart worker curl bodies = %d, want 3", len(matches))
	}
	return []string{matches[0][1], matches[1][1], matches[2][1]}
}

func TestPackageScopeActivationFixtures(t *testing.T) {
	const episode, scope, path = "ep-package", "package:packages/san", "packages/san/src/example.ail"
	bodies := packageQuickstartBodies(t)
	for i, want := range []struct {
		name string
		args map[string]string
	}{
		{"ailang-write", map[string]string{"path": path, "content": "-- original\n"}},
		{"ailang-edit", map[string]string{"path": path, "old_text": "original", "new_text": "revised"}},
		{"ailang-delete", map[string]string{"path": path}},
	} {
		var call struct {
			JSONRPC, Method string
			ID              int
			Params          struct {
				Name      string
				Arguments map[string]string
			}
		}
		if err := json.Unmarshal([]byte(bodies[i]), &call); err != nil || call.JSONRPC != "2.0" || call.ID != i+1 ||
			call.Method != "tools/call" || call.Params.Name != want.name || !reflect.DeepEqual(call.Params.Arguments, want.args) {
			t.Fatalf("worker payload frame %s: %s (%v)", want.name, bodies[i], err)
		}
	}
	r, worker := newPackageScopeRig(t, episode, scope)
	if _, err := os.Lstat(filepath.Join(r.f.root, episode, filepath.Dir(path))); !os.IsNotExist(err) {
		t.Fatalf("first file ancestor must be absent: %v", err)
	}
	lead := r.mint(episode, broker.EffectWorkspaceRead)
	wire, _ := r.call(lead, "ailang-read", map[string]any{"path": "data.txt"})
	if lead == worker || wire.Error != nil || wire.Result.StructuredContent["content"] != "recorded base\n" {
		t.Fatalf("ordinary MCP read with a distinct lead credential: %+v", wire)
	}
}

func newPackageScopeRig(t *testing.T, episode, scope string) (*seRig, string) {
	t.Helper()
	r := newSeRigWith(t, func(f wsFixture, _ *Config) {
		repo := canonicalTemp(t)
		contextRepo(t, repo)
		wt := filepath.Join(f.root, episode)
		contextGit(t, repo, "worktree", "add", "--detach", wt, "HEAD")
		mkdirs(t, filepath.Join(wt, "packages"))
	})
	token, _ := r.mintScopeWorker(episode, scope, 1)
	return r, token
}

func (r *seRig) mintScopeWorker(episode, scope string, wantReservations int) (string, []broker.Capability) {
	t := r.t
	t.Helper()
	wt := filepath.Join(r.f.root, episode)
	ctx, now := boundedTestContext(t), time.Now().Unix()
	review, err := broker.ReviewPackageReservation(wt, scope, wt)
	if err != nil {
		t.Fatal(err)
	}
	grants := []broker.Capability{
		{Effect: "Workspace.Read", Scope: "worktree", Budget: 50, ExpiresAt: now + 60},
		{Effect: "Workspace.Write", Scope: scope, Budget: 20, ExpiresAt: now + 60},
		{Effect: "Workspace.Delete", Scope: scope, Budget: 5, ExpiresAt: now + 60},
	}
	before := r.entryCount()
	var token string
	row, err := authority.MintStagedPackageWorker(ctx, episode, wt, wt, review, authority.ProfileBinding{}, grants, 60, now,
		func(raw string) error { token = raw; return nil }, func() (*store.Credentials, error) { return store.OpenCredentials(r.d.credentialsPath) })
	if err != nil || len(token) != 64 || row.EpisodeID != episode || row.ExpiresAt != now+60 || r.entryCount() != before {
		t.Fatalf("staged worker mint or world head: %v", err)
	}
	rows, err := authority.ReadOnlyAt(r.d.credentialsPath).ListPackageReservations(ctx, episode)
	if err != nil || len(rows) != wantReservations || !slices.ContainsFunc(rows, func(row store.PackageReservation) bool {
		return row.Scope == scope && row.RootIno != 0
	}) {
		t.Fatalf("staged reservation: %+v (%v)", rows, err)
	}
	return token, grants
}

func TestPackageScopeWorkerScenarioHelpers(t *testing.T) {
	const episode, scope, path = "ep-package", "package:packages/game", "packages/game/src/example.ail"
	r, san := newPackageScopeRig(t, episode, "package:packages/san")
	game, grants := r.mintScopeWorker(episode, scope, 2)
	wt, before := filepath.Join(r.f.root, episode), r.entryCount()
	if _, err := os.Lstat(filepath.Join(wt, path)); !os.IsNotExist(err) || san == game {
		t.Fatalf("worker twins or prior target: %v", err)
	}
	handler := r.d.packageRegistry(episode, grants)[broker.EffectWorkspaceWrite]
	if handler == nil {
		t.Fatal("staged worker Write handler missing")
	}
	req := broker.EffectRequest{Effect: broker.EffectWorkspaceWrite, Scope: scope, Cost: 1}
	body := mustMarshal(t, map[string]string{"op": "write", "path": path, "content": "worker\n"})
	out, err := handler.Execute(boundedTestContext(t), req, body)
	var reply struct{ OK bool }
	if err != nil || json.Unmarshal(out, &reply) != nil || !reply.OK ||
		string(protectedRead(t, filepath.Join(wt, path))) != "worker\n" || r.entryCount() != before {
		t.Fatalf("staged write %s = %s (%v), world entries %d→%d", path, out, err, before, r.entryCount())
	}
}

func seMCPCallBody(t *testing.T, name string, args map[string]any) string {
	t.Helper()
	return string(mustMarshal(t, map[string]any{"jsonrpc": "2.0", "id": 2, "method": "tools/call",
		"params": map[string]any{"name": name, "arguments": args}}))
}

func (r *seRig) scopeLiveMCP(token, body string) mcpWire {
	r.t.Helper()
	println("S2D_LIVE_BEGIN")
	wire := r.mcp(token, body)
	println("S2D_LIVE_END")
	return wire
}

type scopeA2AWire struct {
	Result struct {
		ID        string
		Status    struct{ State string }
		Artifacts []struct {
			Parts []protocol.A2AContent
		}
		Metadata map[string]any
	}
	Error *struct {
		Code    int
		Message string
	}
}

func (r *seRig) scopeA2A(token, body string) scopeA2AWire {
	r.t.Helper()
	code, raw := r.post("/a2a/", token, body)
	var wire scopeA2AWire
	if code != http.StatusOK || json.Unmarshal(raw, &wire) != nil {
		r.t.Fatalf("A2A tasks/send = %d %s", code, raw)
	}
	return wire
}

type scopeInvocation struct {
	InvocationID, SkillID, Output, RegistryRef string
}

func (r *seRig) scopeRecord(index int64) scopeInvocation {
	r.t.Helper()
	ctx := boundedTestContext(r.t)
	entry, ok, err := r.d.store.GetLogEntry(ctx, index)
	if err != nil || !ok {
		r.t.Fatalf("scope log entry %d: found=%t err=%v", index, ok, err)
	}
	obj, ok, err := r.d.store.GetObject(ctx, entry.TransitionRef)
	var rec scopeInvocation
	if err != nil || !ok || json.Unmarshal(obj.Payload, &rec) != nil || rec.InvocationID == "" || rec.Output == "" {
		r.t.Fatalf("scope invocation at %d: %s (%v)", index, obj.Payload, err)
	}
	return rec
}

func (r *seRig) replayScopeInvocations(ids ...string) [][]byte {
	r.t.Helper()
	ctx := boundedTestContext(r.t)
	outputs := make([][]byte, 0, len(ids))
	println("S2D_REPLAY_BEGIN")
	for _, id := range ids {
		out, err := r.d.coord.Replay(ctx, id, func(grants []broker.Capability, refs []hashref.HashRef) transitionreg.Binder {
			return broker.OpenReplayBinder(r.d.store, grants, refs)
		})
		if err != nil {
			r.t.Fatalf("replay %s: %v", id, err)
		}
		outputs = append(outputs, out)
	}
	println("S2D_REPLAY_END")
	return outputs
}

func (r *seRig) scopeWorkerGrants(episode, token string) []broker.Capability {
	r.t.Helper()
	reader := authority.ReadOnlyAt(r.d.credentialsPath)
	row, found, err := reader.ResolveSession(boundedTestContext(r.t), hashref.SumSHA256([]byte(token)).Digest())
	var grants []broker.Capability
	if err != nil || !found || row.EpisodeID != episode || json.Unmarshal([]byte(row.GrantsJSON), &grants) != nil {
		r.t.Fatalf("staged worker credential: found=%t err=%v", found, err)
	}
	return grants
}

func TestPackageScopeWorkerRouteHelpers(t *testing.T) {
	const episode, scope, task = "ep-package", "package:packages/san", "scope-write"
	const path, content = "packages/san/src/example.ail", "scope witness\n"
	r, worker := newPackageScopeRig(t, episode, scope)
	lead := r.mint(episode, broker.EffectWorkspaceWrite)
	ctx := boundedTestContext(t)
	worldHead := func() hashref.HashRef {
		t.Helper()
		ref, ok, err := r.d.store.SelectedHead(ctx)
		if err != nil || !ok || ref.IsZero() {
			t.Fatalf("world head: %s found=%t err=%v", ref, ok, err)
		}
		return ref
	}
	args := map[string]any{"path": path, "content": content}
	mcp := seMCPCallBody(t, "ailang-write", args)
	a2a := a2aSendBody(task, "ailang-write", args)
	const wantMCP = `{"id":2,"jsonrpc":"2.0","method":"tools/call","params":{"arguments":{"content":"scope witness\n","path":"packages/san/src/example.ail"},"name":"ailang-write"}}`
	const wantA2A = `{"id":9,"jsonrpc":"2.0","method":"tasks/send","params":{"id":"scope-write","message":{"parts":[{"data":{"content":"scope witness\n","path":"packages/san/src/example.ail"},"type":"data"}],"role":"user"},"metadata":{"skill_id":"ailang-write"}}}`
	if mcp != wantMCP || a2a != wantA2A {
		t.Fatalf("worker requests: MCP %s A2A %s", mcp, a2a)
	}

	head, first := worldHead(), r.entryCount()
	target := filepath.Join(r.f.root, episode, path)
	_, beforeTarget := os.Lstat(target)
	code, raw := r.post("/mcp/", worker, mcp)
	if code != http.StatusUnauthorized || string(raw) != "unknown session credential\n" {
		t.Fatalf("worker MCP refusal = %d %s", code, raw)
	}
	denied := r.scopeA2A(worker, a2a)
	if denied.Error == nil || denied.Error.Code != -32001 || denied.Error.Message != "unknown session credential" ||
		denied.Result.ID != "" || worldHead() != head || r.entryCount() != first {
		t.Fatalf("worker A2A refusal or world state = %+v", denied)
	}
	if _, after := os.Lstat(target); !os.IsNotExist(beforeTarget) || !os.IsNotExist(after) {
		t.Fatalf("worker refusal target state %v -> %v, want absent both times", beforeTarget, after)
	}

	handler := r.d.packageRegistry(episode, r.scopeWorkerGrants(episode, worker))[broker.EffectWorkspaceWrite]
	if handler == nil {
		t.Fatal("staged worker write handler missing")
	}
	req := broker.EffectRequest{Effect: broker.EffectWorkspaceWrite, Scope: scope, Cost: 1}
	out, err := handler.Execute(ctx, req, []byte(`{"op":"write","path":"packages/san/src/example.ail","content":"scope witness\n"}`))
	var staged struct{ OK bool }
	if err != nil || json.Unmarshal(out, &staged) != nil || !staged.OK ||
		mustReadFile(t, target) != content || worldHead() != head || r.entryCount() != first {
		t.Fatalf("staged worker write or world state: %s (%v)", out, err)
	}

	wire := r.scopeLiveMCP(lead, mcp)
	if wire.Error != nil || wire.Result.IsError || wire.Result.StructuredContent["ok"] != true {
		t.Fatalf("lead MCP twin = %+v", wire)
	}
	r.assertEffectRecord("lead MCP twin", wire.Result.StructuredContent, broker.EffectWorkspaceWrite)
	twin := r.scopeA2A(lead, a2a)
	res := twin.Result
	if twin.Error != nil || res.ID != task || res.Status.State != "completed" ||
		len(res.Artifacts) != 1 || len(res.Artifacts[0].Parts) != 1 ||
		res.Artifacts[0].Parts[0].Type != "data" || res.Artifacts[0].Parts[0].Data["ok"] != true {
		t.Fatalf("lead A2A twin = %+v", twin)
	}
	r.assertEffectRecord("lead A2A twin", res.Artifacts[0].Parts[0].Data, broker.EffectWorkspaceWrite)
	head = worldHead()
	if r.entryCount() != first+2 || mustReadFile(t, target) != content {
		t.Fatal("lead twins must commit two writes with the exact target bytes")
	}
	mcpRec, a2aRec := r.scopeRecord(first), r.scopeRecord(first+1)
	if !strings.HasPrefix(mcpRec.InvocationID, "mcp:"+episode+":") ||
		a2aRec.InvocationID != "a2a:"+episode+":"+task || res.Metadata["invocation_id"] != a2aRec.InvocationID {
		t.Fatalf("lead invocation identities: MCP %+v A2A %+v", mcpRec, a2aRec)
	}
	replayed := r.replayScopeInvocations(mcpRec.InvocationID, a2aRec.InvocationID)
	for i, rec := range []scopeInvocation{mcpRec, a2aRec} {
		ref := hashref.MustParse(rec.Output)
		archived, ok, err := r.d.store.GetObject(ctx, ref)
		if err != nil || !ok || rec.SkillID != "ailang-write" || rec.RegistryRef != "" ||
			hashref.SumSHA256(replayed[i]) != ref || !bytes.Equal(replayed[i], archived.Payload) {
			t.Fatalf("lead archive/replay for %s: record=%+v found=%t err=%v", rec.InvocationID, rec, ok, err)
		}
	}
	if worldHead() != head || r.entryCount() != first+2 {
		t.Fatal("replay changed the head or journal")
	}
}

func TestPackageScopeSiblingReadEvidence(t *testing.T) {
	const episode, scope, hidden = "ep-package", "package:packages/san", "packages/game/notes.secret"
	r, worker := newPackageScopeRig(t, episode, scope)
	mkdirs(t, filepath.Join(r.f.root, episode, "packages/game"))
	r.d.workspace.exec = &workspaceExec{profile: &broker.ExecProfile{DenyRead: []string{"*.secret"}}}
	handler := r.d.packageRegistry(episode, r.scopeWorkerGrants(episode, worker))[broker.EffectWorkspaceRead]
	if handler == nil {
		t.Fatal("staged worker read handler missing")
	}
	for _, tc := range []struct {
		path, content, wantContent, refusal string
	}{
		{"packages/game/shared.txt", "sibling dependency\n", "sibling dependency\n", ""},
		{hidden, "hidden sibling\n", "", "refused: path is hidden by exec profile deny_read\n  why: path \"" + hidden +
			"\" matches the episode exec profile's deny_read rules\n  next: work only with non-hidden workspace paths"},
	} {
		file := filepath.Join(r.f.root, episode, tc.path)
		writeFile(t, file, tc.content)
		before := protectedRead(t, file)
		req := broker.EffectRequest{Effect: broker.EffectWorkspaceRead, Scope: broker.WorkspaceScope, Cost: 1}
		out, err := handler.Execute(boundedTestContext(t), req, mustMarshal(t, map[string]string{"op": "read", "path": tc.path}))
		var reply struct {
			OK               *bool
			Content, Refused string
		}
		after := protectedRead(t, file)
		if err != nil || json.Unmarshal(out, &reply) != nil || reply.OK == nil || *reply.OK != (tc.refusal == "") ||
			reply.Content != tc.wantContent || reply.Refused != tc.refusal || hashref.SumSHA256(before) != hashref.SumSHA256(after) ||
			bytes.Count(before, []byte("\n")) != bytes.Count(after, []byte("\n")) {
			t.Fatalf("worker sibling read %s = %s (%v), target %q -> %q", tc.path, out, err, before, after)
		}
	}
}
