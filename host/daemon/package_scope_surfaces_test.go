package daemon

import (
	"encoding/json"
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
	"github.com/sunholo-data/ailang-world/host/store"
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
