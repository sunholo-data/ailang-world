package daemon

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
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
)

const contextNow int64 = 120

func contextRequest() broker.EffectRequest {
	return broker.EffectRequest{Effect: broker.EffectWorkspaceRead, Scope: episodeScope, Cost: 1, Now: contextNow}
}

func contextGrant(effect, scope string, budget, expiry int64) broker.Capability {
	return broker.Capability{Effect: effect, Scope: scope, Budget: budget, ExpiresAt: expiry}
}

func contextSession(t *testing.T, d *Daemon, episode string, now, expiry int64, start *store.EpisodeStart, grants ...broker.Capability) (token, credential string) {
	t.Helper()
	ctx, creds := boundedTestContext(t), testCreds(t, d)
	var err error
	if start == nil {
		token, credential, _, err = authority.Mint(ctx, creds, episode, grants, expiry-now, now, nil)
	} else {
		token, credential, _, err = authority.MintStarted(ctx, creds, episode, authority.ProfileBinding{}, grants, expiry-now, now, nil, start)
	}
	if err != nil {
		t.Fatal(err)
	}
	return token, credential
}

func contextStart(episode, base string) *store.EpisodeStart {
	return &store.EpisodeStart{
		Schema: "world/episode-start/v1", Episode: episode, StartedAt: "2026-01-02T03:04:05Z",
		Branch: "world/" + episode, Agent: "codex", Model: "fixture", TTLS: 200,
		Base:   store.StartBase{Branch: "fixture-base", SHA: base},
		Checks: []store.StartCheck{{Name: "lint", Argv: []string{"secret-argv"}, Cwd: "/secret-cwd"}},
		Repo:   "/secret-repository", Remote: store.StartRemote{URL: "https://tok@fixture.invalid"},
		Task: &store.StartTask{Path: "/secret-task"}, Allowance: &store.StartAllowance{AllowanceID: "secret-allowance"},
	}
}

func contextStatus(t *testing.T, h episodeContextHandler) (episodeStatusResult, []byte) {
	t.Helper()
	out, err := h.Execute(boundedTestContext(t), contextRequest(), []byte(`{"op":"episode_status"}`))
	var status episodeStatusResult
	if err != nil || json.Unmarshal(out, &status) != nil || !status.OK {
		t.Fatalf("status: %s (%v)", out, err)
	}
	return status, out
}

func contextFixtureState(t *testing.T, h episodeContextHandler) []byte {
	t.Helper()
	ctx := boundedTestContext(t)
	start, err := h.d.readEpisodeStart(ctx, h.episode)
	if err != nil {
		t.Fatal(err)
	}
	finish, err := h.d.readEpisodeFinish(ctx, h.episode)
	if err != nil {
		t.Fatal(err)
	}
	rows, err := testCreds(t, h.d).ListEpisodeSessions(ctx, h.episode)
	if err != nil {
		t.Fatal(err)
	}
	spend, err := h.d.store.EffectSpend(ctx, h.episode)
	if err != nil {
		t.Fatal(err)
	}
	var spends []string
	for k, n := range spend {
		spends = append(spends, fmt.Sprintf("%s/%s=%d", k.Effect, k.Scope, n))
	}
	slices.Sort(spends)
	rig := seRig{t: t, d: h.d}
	var git []string
	if h.root != "" {
		git = []string{contextGit(t, h.root, "rev-parse", "HEAD"), contextGit(t, h.root, "ls-files", "-s"), contextGit(t, h.root, "status", "--porcelain")}
	}
	return mustMarshal(t, []any{start, finish, rows, spends, rig.entryCount(), git})
}

func contextRefuses(t *testing.T, ctx context.Context, h episodeContextHandler, op, payload, class string) {
	t.Helper()
	before := contextFixtureState(t, h)
	out, err := h.Execute(ctx, contextRequest(), []byte(payload))
	var refusal *broker.AilangToolRefusalError
	if out != nil || !errors.As(err, &refusal) || refusal.Effect != broker.EffectWorkspaceRead ||
		refusal.Op != op || refusal.Why != class {
		t.Fatalf("refusal: out=%s err=%v, want %s/%s and nil", out, err, op, class)
	}
	if after := contextFixtureState(t, h); !bytes.Equal(before, after) {
		t.Fatalf("refusal changed fixture state: %s -> %s", before, after)
	}
}

func TestEpisodeStatusReportsOnlyItsOwnEpisode(t *testing.T) {
	d := newReportSeed(t).d
	a := contextStart("ep-a", strings.Repeat("a", 40))
	b := contextStart("ep-b", strings.Repeat("b", 40))
	for _, start := range []*store.EpisodeStart{a, b} {
		for i, now := range []int64{100, 110} {
			var record *store.EpisodeStart
			if i == 0 {
				record = start
			}
			contextSession(t, d, start.Episode, now, 200, record, contextGrant("read-"+start.Episode, "test", 5, 200))
		}
		finish := EpisodeFinish{Episode: start.Episode, Outcome: "done", Commit: "finish-" + start.Episode,
			Remote: start.Remote.URL, PR: FinishPR{Number: 23}, FinishedAt: "2026-01-02T03:07:08Z"}
		obj := reportObject(EpisodeFinishV1, mustMarshal(t, finish))
		ctx := boundedTestContext(t)
		if err := d.store.PutObject(ctx, obj); err != nil {
			t.Fatal(err)
		}
		if err := d.store.SetRegistryHead(ctx, finishHead(start.Episode), obj.Hash); err != nil {
			t.Fatal(err)
		}
	}
	got, out := contextStatus(t, episodeContextHandler{d: d, episode: a.Episode})
	if strings.Contains(string(out), b.Episode) || strings.Contains(string(out), b.Base.SHA) ||
		!strings.Contains(string(out), a.Base.SHA) || got.Finish == nil || got.Finish.Commit != "finish-ep-a" ||
		got.Finish.PR.Number != 23 || len(got.Sessions) != 2 {
		t.Fatalf("own episode isolation: %s", out)
	}
	for i, row := range got.Sessions {
		if row.CreatedAt != int64(100+10*i) || row.ExpiresAt != 200 || row.SecondsLeft != 80 ||
			len(row.Grants) != 1 || row.Grants[0].Effect != "read-ep-a" {
			t.Fatalf("own episode sessions/order: %s", out)
		}
	}
}

func TestEpisodeStatusRefusesAnyArgument(t *testing.T) {
	h := episodeContextHandler{d: newReportSeed(t).d, episode: "ep-a"}
	for _, arg := range []string{"episode", "base", "path", "OP", ""} {
		payload := fmt.Sprintf(`{"op":"episode_status",%q:"ep-b"}`, arg)
		contextRefuses(t, boundedTestContext(t), h, "episode_status", payload, episodeArgsRefused)
	}
}

func TestEpisodeStatusBudgetMatchesSeedGrants(t *testing.T) {
	d := newReportSeed(t).d
	h := episodeContextHandler{d: d, episode: "ep-a"}
	contextSession(t, d, h.episode, 100, 200, nil,
		contextGrant("fixture", "spent", 10, 200), contextGrant("fixture", "overdrawn", 1, 200),
		contextGrant("fixture", "fresh", 7, 200), contextGrant("fixture", "at-expiry", 9, contextNow))
	contextSession(t, d, h.episode, 100, contextNow, nil, contextGrant("expired-session", "read", 1, contextNow))
	ctx := boundedTestContext(t)
	for _, scope := range []string{"spent", "overdrawn"} {
		_, _, err := d.store.AppendNextEffectIntent(ctx, h.episode, store.EffectIntent{EpisodeID: h.episode,
			Effect: "fixture", Scope: scope, Cost: 4, RequestRef: hashref.SumSHA256([]byte(scope)), LogicalTime: 110})
		if err != nil {
			t.Fatal(err)
		}
	}
	status, out := contextStatus(t, h)
	want := []episodeStatusGrant{{"fixture", "spent", 10, 4, 6}, {"fixture", "overdrawn", 1, 4, 0}, {"fixture", "fresh", 7, 0, 7}}
	if status.Start != nil || status.Note == "" || len(status.Sessions) != 1 || status.Sessions[0].SecondsLeft != 80 ||
		!reflect.DeepEqual(status.Sessions[0].Grants, want) {
		t.Fatalf("budget or expiry drift: %s", out)
	}
}

func TestEpisodeStatusOmitsHostPathsAndCredentials(t *testing.T) {
	d := newReportSeed(t).d
	start := contextStart("ep-a", strings.Repeat("a", 40))
	token, cred := contextSession(t, d, start.Episode, 100, 200, start, contextGrant("read", "safe", 1, 200))
	h := episodeContextHandler{d: d, episode: start.Episode}
	out, err := h.Execute(boundedTestContext(t), contextRequest(), []byte(`{"op":"episode_status"}`))
	if err != nil {
		t.Fatalf("read fixture status: %v", err)
	}
	for _, forbidden := range []string{start.Repo, start.Remote.URL, start.Task.Path, start.Allowance.AllowanceID,
		start.Checks[0].Cwd, start.Checks[0].Argv[0], token, cred, "credential_id"} {
		if bytes.Contains(out, []byte(forbidden)) {
			t.Fatalf("status leaked host field %q", forbidden)
		}
	}
	if !bytes.Contains(out, []byte(`"ok":true`)) || !bytes.Contains(out, []byte(`"checks":["lint"]`)) {
		t.Fatalf("status omitted check name: %s", out)
	}
}

func TestEpisodeStatusListsPackageGrants(t *testing.T) {
	const scope = "package:packages/san"
	const effect = broker.EffectWorkspaceWrite
	for _, name := range []string{"stored valid worker and lead", "malformed-reserved-row"} {
		t.Run(name, func(t *testing.T) {
			d := newReportSeed(t).d
			start := contextStart("ep-package", strings.Repeat("a", 40))
			h := episodeContextHandler{d: d, episode: start.Episode, root: start.Repo}
			token, leadID := contextSession(t, d, h.episode, 100, 200, start, contextGrant(effect, "worktree", 9, 200))
			ctx, creds := boundedTestContext(t), testCreds(t, d)
			insert := func(id, grants string, createdAt int64) {
				t.Helper()
				if err := creds.MintSession(ctx, store.SessionRow{CredentialID: id, EpisodeID: h.episode,
					GrantsJSON: grants, CreatedAt: createdAt, ExpiresAt: 200}); err != nil {
					t.Fatal(err)
				}
			}
			insert("worker-credential-hash", string(mustMarshal(t, []broker.Capability{contextGrant(effect, scope, 5, 200)})), 110)
			want := []episodeStatusSession{{CreatedAt: 100, ExpiresAt: 200, SecondsLeft: 80,
				Grants: []episodeStatusGrant{{effect, "worktree", 9, 0, 9}}}}
			if name == "malformed-reserved-row" {
				insert("malformed-credential-hash", `[{"Effect":"Workspace.Read","Scope":"/private/malformed-grant-path","ExpiresAt":200,"Budget":1},
					{"Effect":"Workspace.Read","Scope":"package:packages/san","ExpiresAt":200,"Budget":1}]`, 105)
				want = append(want, episodeStatusSession{CreatedAt: 105, ExpiresAt: 200, SecondsLeft: 80,
					Grants: []episodeStatusGrant{}, Reason: "MalformedSessionGrants"})
			}
			want = append(want, episodeStatusSession{CreatedAt: 110, ExpiresAt: 200, SecondsLeft: 80,
				Grants: []episodeStatusGrant{{effect, scope, 5, 1, 4}}})
			if _, _, err := d.store.AppendNextEffectIntent(ctx, h.episode, store.EffectIntent{EpisodeID: h.episode,
				Effect: effect, Scope: scope, Cost: 1, RequestRef: hashref.SumSHA256([]byte(scope)), LogicalTime: 111}); err != nil {
				t.Fatal(err)
			}
			got, out := contextStatus(t, h)
			if !reflect.DeepEqual(got.Sessions, want) {
				t.Fatalf("status sessions or scoped spend differ: %s", out)
			}
			for _, secret := range []string{token, leadID, "worker-credential-hash", "malformed-credential-hash",
				"credential_id", d.credentialsPath, start.Repo, start.Task.Path, start.Checks[0].Cwd, "/private/malformed-grant-path"} {
				if bytes.Contains(out, []byte(secret)) {
					t.Fatalf("status leaked host field %q", secret)
				}
			}
		})
	}
}

func TestEpisodeStatusStoreTimeoutIsTypedRefusal(t *testing.T) {
	h := episodeContextHandler{d: newReportSeed(t).d, episode: "ep-a"}
	ctx, cancel := context.WithDeadline(t.Context(), time.Unix(1, 0))
	defer cancel()
	contextRefuses(t, ctx, h, "episode_status", `{"op":"episode_status"}`, episodeContextUnavailable)
}

func contextGit(t *testing.T, root string, args ...string) string {
	t.Helper()
	cmd := exec.CommandContext(boundedTestContext(t), "git", args...)
	cmd.Dir = root
	cmd.Env = []string{"PATH=/usr/bin:/bin", "HOME=" + root, "GIT_CONFIG_NOSYSTEM=1", "GIT_CONFIG_GLOBAL=/dev/null", "GIT_OPTIONAL_LOCKS=0"}
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("fixture git %v: %v: %s", args, err, out)
	}
	return strings.TrimSpace(string(out))
}

func contextRepo(t *testing.T, root string) string {
	t.Helper()
	contextGit(t, root, "init", "-q")
	writeFile(t, filepath.Join(root, "data.txt"), "recorded base\n")
	contextGit(t, root, "add", "data.txt")
	contextGit(t, root, "-c", "user.name=Fixture", "-c", "user.email=fixture@invalid", "commit", "-qm", "base")
	return contextGit(t, root, "rev-parse", "HEAD")
}

func contextDiffFixture(t *testing.T, record bool) (episodeContextHandler, string) {
	t.Helper()
	h := episodeContextHandler{d: newReportSeed(t).d, episode: "ep-a", root: t.TempDir()}
	base := contextRepo(t, h.root)
	if record {
		start := contextStart(h.episode, base)
		contextSession(t, h.d, h.episode, 100, 200, start, contextGrant(broker.EffectWorkspaceRead, episodeScope, 10, 200))
	}
	return h, base
}

func TestWorkspaceDiffRefusesWithoutStartRecord(t *testing.T) {
	h, _ := contextDiffFixture(t, false)
	contextRefuses(t, boundedTestContext(t), h, "workspace_diff", `{"op":"workspace_diff"}`, noEpisodeBaseRefusal)
}

func TestWorkspaceDiffUsesRecordedBaseNotInput(t *testing.T) {
	h, base := contextDiffFixture(t, true)
	writeFile(t, filepath.Join(h.root, "data.txt"), "after base\n")
	contextGit(t, h.root, "add", "data.txt")
	contextGit(t, h.root, "-c", "user.name=Fixture", "-c", "user.email=fixture@invalid", "commit", "-qm", "after")
	out, err := h.Execute(boundedTestContext(t), contextRequest(), []byte(`{"op":"workspace_diff","path":"data.txt"}`))
	var patch broker.WorktreeDiffResult
	if err != nil || json.Unmarshal(out, &patch) != nil || patch.Basis != base ||
		patch.Patch == nil || !strings.Contains(*patch.Patch, "-recorded base\n+after base\n") {
		t.Fatalf("recorded base patch: %s (%v)", out, err)
	}
	contextRefuses(t, boundedTestContext(t), h, "workspace_diff", `{"op":"workspace_diff","base":"HEAD"}`, episodeArgsRefused)
}

func TestWorkspaceDiffUntrackedPathIsExplicit(t *testing.T) {
	h, _ := contextDiffFixture(t, true)
	writeFile(t, filepath.Join(h.root, "new.txt"), "never staged\n")
	out, err := h.Execute(boundedTestContext(t), contextRequest(), []byte(`{"op":"workspace_diff"}`))
	var list broker.WorktreeDiffResult
	if err != nil || json.Unmarshal(out, &list) != nil || list.WorktreeDiffList == nil ||
		!reflect.DeepEqual(list.Changes, []broker.WorktreeDiffChange{{Path: "new.txt", Status: "A", Untracked: true}}) {
		t.Fatalf("untracked list: %s (%v)", out, err)
	}
	payload := fmt.Sprintf(`{"op":"workspace_diff","path":%q}`, list.Changes[0].Path)
	contextRefuses(t, boundedTestContext(t), h, "workspace_diff", payload, broker.ErrWorktreeDiffUntracked.Error())
}

func TestWorkspaceDiffMissingPathRefuses(t *testing.T) {
	h, _ := contextDiffFixture(t, true)
	contextRefuses(t, boundedTestContext(t), h, "workspace_diff", `{"op":"workspace_diff","path":"absent"}`, broker.ErrWorktreeDiffMissing.Error())
	out, err := h.Execute(boundedTestContext(t), contextRequest(), []byte(`{"op":"workspace_diff","path":"data.txt"}`))
	var patch broker.WorktreeDiffResult
	if err != nil || json.Unmarshal(out, &patch) != nil || patch.Patch == nil || *patch.Patch != "" {
		t.Fatalf("unchanged tracked path: %s (%v)", out, err)
	}
}

func TestEpisodeContextRefusesUnknownOp(t *testing.T) {
	h := episodeContextHandler{d: newReportSeed(t).d, episode: "ep-a"}
	contextRefuses(t, boundedTestContext(t), h, "read", `{"op":"read","path":"data.txt"}`, "not in this effect's op allowlist")
}

type contextRouteProbe struct {
	name  string
	calls int
}

func (p *contextRouteProbe) Execute(_ context.Context, _ broker.EffectRequest, _ []byte) ([]byte, error) {
	p.calls++
	return []byte(p.name), nil
}

func TestWorkspaceReadRouterDispatchesByScope(t *testing.T) {
	worktree, episode := &contextRouteProbe{name: "worktree"}, &contextRouteProbe{name: "episode"}
	history := &contextRouteProbe{name: "history"}
	r := workspaceReadRouter{worktree: worktree, episode: episode, history: history}
	ctx := boundedTestContext(t)
	for _, scope := range []string{broker.WorkspaceScope, episodeScope, historyScope} {
		out, err := r.Execute(ctx, broker.EffectRequest{Effect: broker.EffectWorkspaceRead, Scope: scope}, []byte(`{}`))
		if err != nil || string(out) != scope {
			t.Fatalf("scope %s routed to %s (%v)", scope, out, err)
		}
	}
	out, err := r.Execute(ctx, broker.EffectRequest{Effect: broker.EffectWorkspaceRead, Scope: "other"}, []byte(`{}`))
	var refusal *broker.AilangToolRefusalError
	if out != nil || !errors.As(err, &refusal) || refusal.Why != "scope is outside the Workspace.Read router" ||
		worktree.calls != 1 || episode.calls != 1 || history.calls != 1 {
		t.Fatalf("unknown scope: out=%s err=%v calls %d %d %d", out, err, worktree.calls, episode.calls, history.calls)
	}
}

// Serve MCP through the production handler without opening a listening socket.
func contextMCP(t *testing.T, d *Daemon, token, body string) mcpWire {
	t.Helper()
	req := httptest.NewRequest(http.MethodPost, "/mcp/", strings.NewReader(body))
	req.Header.Set("Authorization", "Bearer "+token)
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/json, text/event-stream")
	w := httptest.NewRecorder()
	d.Handler().ServeHTTP(w, req)
	raw := strings.TrimSpace(strings.TrimPrefix(w.Body.String(), "event: message\ndata: "))
	var wire mcpWire
	if w.Code != http.StatusOK || json.Unmarshal([]byte(raw), &wire) != nil {
		t.Fatalf("MCP reply: %d %s", w.Code, raw)
	}
	return wire
}

const contextList = `{"jsonrpc":"2.0","id":1,"method":"tools/list","params":{}}`
const contextFarFuture int64 = 100000000000 // Fixture grants cannot reach a wall-time expiry.

func contextMCPNames(t *testing.T, d *Daemon, token string) []string {
	t.Helper()
	wire := contextMCP(t, d, token, contextList)
	if wire.Error != nil {
		t.Fatalf("tools/list: %+v", wire.Error)
	}
	var names []string
	for _, tool := range wire.Result.Tools {
		names = append(names, tool.Name)
	}
	slices.Sort(names)
	return names
}

func contextMCPFixture(t *testing.T) (*Daemon, string, string) {
	t.Helper()
	interp, tool := seToolBins(t)
	f := newWSFixture(t)
	root := filepath.Join(f.root, "ep1")
	base := contextRepo(t, root)
	d := mustWSDaemon(t, Config{DBPath: f.db, AilangBin: interp, WorkspaceRoot: f.root, ToolAilangBin: tool})
	seGenesis(t, d)
	publishSeTools(t, d, f.db)
	return d, root, base
}

func TestEpisodeContextToolsAbsentUnderWorktreeReadOnly(t *testing.T) {
	d, root, _ := contextMCPFixture(t)
	token, _ := contextSession(t, d, "ep1", 100, contextFarFuture, nil, contextGrant(broker.EffectWorkspaceRead, broker.WorkspaceScope, 8, contextFarFuture))
	if want := []string{"ailang-read", "episode-summary", "workspace-checkpoint-diff", "workspace-git", "workspace-list", "workspace-read-image", "workspace-search"}; !slices.Equal(contextMCPNames(t, d, token), want) {
		t.Fatalf("worktree-only tools/list: %v, want %v", contextMCPNames(t, d, token), want)
	}
	h := episodeContextHandler{d: d, episode: "ep1", root: root}
	before := contextFixtureState(t, h)
	for _, name := range []string{"episode-status", "workspace-diff", "world-status"} {
		wire := contextMCP(t, d, token, fmt.Sprintf(`{"jsonrpc":"2.0","id":2,"method":"tools/call","params":{"name":%q,"arguments":{}}}`, name))
		if wire.Error == nil || wire.Error.Code != -32602 || wire.Error.Message != fmt.Sprintf("unknown tool %q", name) {
			t.Fatalf("worktree-only direct %s did not get authorization refusal: %+v / %+v", name, wire.Error, wire.Result)
		}
	}
	if after := contextFixtureState(t, h); !bytes.Equal(before, after) {
		t.Fatalf("scope refusal changed state: %s -> %s", before, after)
	}
}

func TestEpisodeContextRefusalReachesMCP(t *testing.T) {
	d, root, base := contextMCPFixture(t)
	start := contextStart("ep1", base)
	writeFile(t, filepath.Join(root, "new.txt"), "never staged\n")
	token, _ := contextSession(t, d, "ep1", 100, contextFarFuture, start,
		contextGrant(broker.EffectWorkspaceRead, episodeScope, 10, contextFarFuture))
	before := contextGit(t, root, "status", "--porcelain")
	wire := contextMCP(t, d, token, `{"jsonrpc":"2.0","id":9,"method":"tools/call","params":{"name":"workspace-diff","arguments":{"path":"new.txt"}}}`)
	out := wire.Result.StructuredContent
	world := out["world"].(map[string]any)
	effects := world["effects"].([]any)
	if wire.Error != nil || len(effects) != 1 || out["patch"] != nil || out["ok"] != nil {
		t.Fatalf("refusal exposed wrong MCP shape: %+v", wire)
	}
	effect := effects[0].(map[string]any)
	want := "episode-context-refusal: UntrackedPatchUnavailable"
	if effect["status"] != "failed" || effect["reason"] != want {
		t.Fatalf("refusal did not reach MCP: %+v", effect)
	}
	ctx := boundedTestContext(t)
	actual, err := d.readEpisodeStart(ctx, "ep1")
	obj, ok, recordErr := d.store.GetObject(ctx, hashref.MustParse(effect["record"].(string)))
	rec, decodeErr := broker.DecodeRecord(obj.Payload)
	if err != nil || !reflect.DeepEqual(actual, start) || before != contextGit(t, root, "status", "--porcelain") ||
		recordErr != nil || !ok || decodeErr != nil || !rec.Failed || rec.Cost != 1 || rec.Scope != episodeScope || rec.Failure != want {
		t.Fatalf("refusal mutated episode state or lost its failure receipt: %+v (%v %v %v)", rec, err, recordErr, decodeErr)
	}
}

func TestEpisodeContextToolsEndToEnd(t *testing.T) {
	d, root, base := contextMCPFixture(t)
	writeFile(t, filepath.Join(root, "data.txt"), "updated data\n")
	token, _ := contextSession(t, d, "ep1", 100, contextFarFuture, contextStart("ep1", base),
		contextGrant(broker.EffectWorkspaceRead, episodeScope, 10, contextFarFuture))
	if got := contextMCPNames(t, d, token); !slices.Equal(got, []string{"episode-status", "workspace-diff", "world-status"}) {
		t.Fatalf("episode-only tools/list: %v", got)
	}
	guide, err := os.ReadFile("../../docs/QUICKSTART.md")
	if err != nil {
		t.Fatal(err)
	}
	_, section, found := strings.Cut(string(guide), "#### Opt-in episode context")
	if !found {
		t.Fatal("episode context quickstart section missing")
	}
	section, _, _ = strings.Cut(section, "#### Opt-in operator skills")
	payloads := regexp.MustCompile(`--data '([^']+)'`).FindAllStringSubmatch(section, -1)
	if len(payloads) != 2 {
		t.Fatalf("episode quickstart payloads = %d, want two", len(payloads))
	}
	for i, payload := range payloads {
		wire := contextMCP(t, d, token, payload[1])
		out := wire.Result.StructuredContent
		if wire.Error != nil || wire.Result.IsError || out["ok"] != true {
			t.Fatalf("episode tool %d: %+v %+v", i, wire.Error, wire.Result)
		}
		if i == 0 && (!bytes.Contains(mustMarshal(t, out["start"]), []byte(base)) || len(out["sessions"].([]any)) != 1) {
			t.Fatalf("status fixture: %v", out)
		}
		if i == 1 && (out["basis"] != base || !strings.Contains(fmt.Sprint(out["patch"]), "+updated data\n")) {
			t.Fatalf("diff fixture: %v", out)
		}
		world := worldOf(t, out)
		if len(world.Effects) != 1 || world.Effects[0].Status != "ok" || world.Effects[0].Record == nil {
			t.Fatalf("effect provenance: %+v", world)
		}
		obj, ok, err := d.store.GetObject(boundedTestContext(t), hashref.MustParse(*world.Effects[0].Record))
		if err != nil || !ok || obj.SemanticID != broker.EffectRecordV1 {
			t.Fatalf("effect record: %v %v", ok, err)
		}
		rec, err := broker.DecodeRecord(obj.Payload)
		if err != nil || !rec.Allowed || rec.Failed || rec.Effect != broker.EffectWorkspaceRead || rec.Scope != episodeScope ||
			rec.Cost != 1 || rec.BudgetBefore != int64(10-i) || rec.BudgetAfter != int64(9-i) {
			t.Fatalf("effect charge: %+v %v", rec, err)
		}
		if i == 0 {
			sessions := out["sessions"].([]any)
			grants := sessions[0].(map[string]any)["grants"].([]any)
			grant := grants[0].(map[string]any)
			if grant["left"] != float64(rec.BudgetAfter) || grant["spent"] != float64(1) {
				t.Fatalf("reported budget differs from durable spend: %v versus %+v", grant, rec)
			}
		}
	}
	spend, err := d.store.EffectSpend(boundedTestContext(t), "ep1")
	if err != nil || !reflect.DeepEqual(spend, map[store.EffectKey]int64{{Effect: broker.EffectWorkspaceRead, Scope: episodeScope}: 2}) {
		t.Fatalf("episode spend: %v %v", spend, err)
	}
}

func TestWorldStatusEndToEndMCP(t *testing.T) {
	d, root, base := contextMCPFixture(t)
	writeFile(t, filepath.Join(root, "data.txt"), "updated data\n")
	writeFile(t, filepath.Join(root, "deliverable.json"), `{"answer":42}`)
	token, _ := contextSession(t, d, "ep1", 100, contextFarFuture, contextStart("ep1", base),
		contextGrant(broker.EffectWorkspaceRead, episodeScope, 10, contextFarFuture))

	// First trigger a plan refusal so recent_anomalies sees a policy refusal.
	bad := contextMCP(t, d, token, `{"jsonrpc":"2.0","id":1,"method":"tools/call","params":{"name":"world-status","arguments":{"episode":"other"}}}`)
	if bad.Error != nil || bad.Result.StructuredContent["ok"] != false {
		t.Fatalf("unknown arg should return ok:false refusal: %+v", bad)
	}

	// Now call world-status with declared_outputs and recent_limit.
	wire := contextMCP(t, d, token, `{"jsonrpc":"2.0","id":2,"method":"tools/call","params":{"name":"world-status","arguments":{"declared_outputs":["deliverable.json","missing.csv"],"recent_limit":5}}}`)
	if wire.Error != nil || wire.Result.IsError {
		t.Fatalf("world-status MCP call failed: %+v %+v", wire.Error, wire.Result)
	}
	out := wire.Result.StructuredContent
	if out["ok"] != true || out["episode"] != "ep1" {
		t.Fatalf("world-status header mismatch: %+v", out)
	}
	budgets, _ := out["budgets"].([]any)
	if len(budgets) != 1 {
		t.Fatalf("budgets = %v, want 1 entry", budgets)
	}
	dirty, _ := out["dirty_files"].([]any)
	if len(dirty) != 2 {
		t.Fatalf("dirty_files = %v, want 2 entries (data.txt, deliverable.json)", dirty)
	}
	outputs, _ := out["declared_outputs"].([]any)
	if len(outputs) != 2 {
		t.Fatalf("declared_outputs = %v, want 2 entries", outputs)
	}
	anomalies, _ := out["recent_anomalies"].(map[string]any)
	if anomalies["window"] != float64(5) || anomalies["policy_refusals"] != float64(1) {
		t.Fatalf("recent_anomalies = %v, want window=5 and policy_refusals=1", anomalies)
	}
}
