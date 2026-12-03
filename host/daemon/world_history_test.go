package daemon

import (
	"bytes"
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"testing/synctest"
	"time"
	"unicode/utf8"

	"github.com/sunholo-data/ailang-world/host/authority"
	"github.com/sunholo-data/ailang-world/host/broker"
	"github.com/sunholo-data/ailang-world/host/store"
	"github.com/sunholo-data/ailang-world/host/surface"
	"github.com/sunholo-data/ailang-world/host/surfacefollow"
)

const historyRowRequest = `{"op":"world_history","row":"row-273"}`
const historyLiteral = "src/[x]*.ail"

var historyFixtureTime = time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC)

func historySHA(n int) string { return fmt.Sprintf("%040x", n) }

func historyPart(t *testing.T, id string, offset, n int) surface.FollowPartition {
	t.Helper()
	var merges []surface.Merge
	bases := map[string]string{}
	for i := n - 1; i >= 0; i-- {
		commit := historySHA(offset + 100 + i)
		bases[commit] = historySHA(999)
		at := historyFixtureTime.Add(time.Duration(i/2) * time.Minute)
		if i%2 == 1 {
			at = at.In(time.FixedZone("western", -5*60*60))
		}
		merges = append(merges, surface.Merge{Hash: commit, Parents: []string{historySHA(999), historySHA(i + 1)},
			At: at, PR: 273 + i, Branch: "fixture/row273", Title: id + "-title"})
	}
	ix, err := surface.Build(surface.BuildInput{Merges: merges, Bases: bases, Head: historySHA(offset + 99 + n),
		BuiltAt: historyFixtureTime, Rev: "dev"})
	if err != nil {
		t.Fatal(err)
	}
	stamp := historyFixtureTime.Format(time.RFC3339)
	return surface.FollowPartition{ID: id, Head: ix.Source.Head, BuiltAt: stamp, CheckedAt: stamp, Index: ix}
}

func historySnapshot(t *testing.T, parts ...surface.FollowPartition) *surfacefollow.Snapshot {
	t.Helper()
	s := &surfacefollow.Snapshot{
		Envelope: surface.FollowIndex{Schema: surface.FollowSchema, Generation: "fixture-generation", Repos: parts},
	}
	for _, p := range parts {
		s.Status.Repos = append(s.Status.Repos, surfacefollow.RepoStatus{ID: p.ID, State: "fresh", AcceptedHead: p.Head,
			Head: p.Head, BuiltAt: p.BuiltAt, CheckedAt: p.CheckedAt})
	}
	historyValidate(t, s)
	return s
}

func historyValidate(t *testing.T, s *surfacefollow.Snapshot) {
	t.Helper()
	if err := surface.ValidateFollow(s.Envelope); err != nil {
		t.Fatal(err)
	}
	s.Bytes = mustMarshal(t, s.Envelope)
}

func historyDaemon(t *testing.T, n int) (*Daemon, Config, string) {
	t.Helper()
	cfg, dir := followFixture(t, n)
	d := newFollowDaemon(t, cfg)
	// Give refusal checks a real journal and a real credentials file.
	seedGenesisEmbedded(t, d, "history")
	testCreds(t, d)
	return d, cfg, dir
}

func historyMint(t *testing.T, d *Daemon, id, repo string) *store.EpisodeStart {
	t.Helper()
	start := contextStart(id, historySHA(999))
	start.Repo = repo
	contextSession(t, d, id, 100, 500, start, contextGrant(broker.EffectWorkspaceRead, historyScope, 1, 500))
	return start
}

func historyRequest() broker.EffectRequest {
	return broker.EffectRequest{Effect: broker.EffectWorkspaceRead, Scope: historyScope, Cost: 1, Now: 120}
}

func historyCall(t *testing.T, h historyHandler, payload string) (historyResult, []byte) {
	t.Helper()
	out, err := h.Execute(boundedTestContext(t), historyRequest(), []byte(payload))
	return historyDecode(t, out, err)
}

func historyDecode(t *testing.T, out []byte, err error) (historyResult, []byte) {
	t.Helper()
	var result historyResult
	if bytes.Contains(out, []byte(`"file_lists_complete"`)) {
		result.Coverage.historyFileCoverage = &historyFileCoverage{}
	}
	if err != nil || json.Unmarshal(out, &result) != nil || !result.OK || result.States == nil {
		t.Fatalf("history success: %s (%v)", out, err)
	}
	return result, out
}

func historyStateBytes(t *testing.T, h historyHandler) []byte {
	t.Helper()
	return contextFixtureState(t, episodeContextHandler{d: h.d, episode: h.episode})
}

func assertHistoryRefusal(t *testing.T, res []byte, err error, effect, op, why string) {
	t.Helper()
	var failure *broker.HandlerFailure
	var refusal *broker.AilangToolRefusalError
	if res != nil || !errors.As(err, &failure) || failure.Class != broker.FailEpisodeContext ||
		failure.Detail != why || !errors.As(err, &refusal) ||
		refusal.Effect != effect || refusal.Op != op || refusal.Why != why {
		t.Errorf("history refusal: got %s (%+v), want %s/%s/%s and zero output", res, err, effect, op, why)
	}
}

func assertHistoryUnchanged(t *testing.T, h historyHandler, before []byte) {
	t.Helper()
	if !bytes.Equal(before, historyStateBytes(t, h)) {
		t.Fatal("history changed start, sessions, finish, spend or journal")
	}
}

func historyOverlay(t *testing.T, s *surfacefollow.Snapshot) {
	t.Helper()
	a := s.Envelope.Repos[0]
	facts := &surfacefollow.EpisodeFacts{ReadAt: historyFixtureTime, Starts: []surfacefollow.StartFact{{
		Episode: "open", RepoID: a.ID, StartedAt: a.BuiltAt, BaseSHA: a.Head, Branch: "private-open-branch",
		TaskTitle: "private-open-task", Agent: "codex", Model: "private-open-model",
	}}, Sessions: []surfacefollow.SessionFact{{Episode: "open", ExpiresAt: historyFixtureTime.Unix() + 200}}}
	s.Envelope.Open = surfacefollow.BuildOverlay(s.Envelope.Repos, facts, false)
	for _, p := range s.Envelope.Repos {
		s.Envelope.Open.Aliases = append(s.Envelope.Open.Aliases,
			surface.EpisodeAlias{ID: p.ID + ":episode:landed", Target: p.ID + ":commit:" + p.Index.States[0].ID})
	}
	historyValidate(t, s)
}

func TestWorldHistoryBoundRepo(t *testing.T) {
	d, cfg, dir := historyDaemon(t, 2)
	a, b := historyPart(t, "repo0", 0, 1), historyPart(t, "repo1", 500, 1)
	for _, p := range []*surface.FollowPartition{&a, &b} {
		p.Index.LandedFiles = map[string]surface.FileChanges{p.Head: {Changes: []surface.Change{{Path: historyLiteral, Status: "D"}}}}
	}
	b.Index.States[0].Title = "foreign-only-sentinel"
	snap := historySnapshot(t, a, b)
	historyOverlay(t, snap)
	injectFollow(d, snap)

	symlink := filepath.Join(dir, "enrolled")
	if err := os.Symlink(d.follow.config.Repos[0].Repo, symlink); err != nil {
		t.Fatal(err)
	}
	configured := filepath.Join(dir, "configured")
	if err := os.Symlink(d.follow.config.Repos[0].Repo, configured); err != nil {
		t.Fatal(err)
	}
	config := d.follow.config
	config.Repos = slices.Clone(config.Repos)
	config.Repos[0].Repo = configured
	if err := os.WriteFile(cfg.SurfaceFollow, mustMarshal(t, config), 0600); err != nil {
		t.Fatal(err)
	}
	var err error
	d.follow.config, err = surfacefollow.LoadConfig(cfg.SurfaceFollow, surfacefollow.LoadOptions{Home: dir})
	if err != nil || d.follow.config.Repos[0].Repo == configured {
		t.Fatalf("canonical load: %+v %v", d.follow.config, err)
	}
	for _, x := range []struct{ id, repo, slug, head string }{
		{"canonical", d.follow.config.Repos[0].Repo, a.ID, a.Head},
		{"via-link", symlink, a.ID, a.Head},
		{"caller-b", d.follow.config.Repos[1].Repo, b.ID, b.Head},
	} {
		t.Run(x.id, func(t *testing.T) {
			historyMint(t, d, x.id, x.repo)
			h := historyHandler{d, x.id}
			for _, selector := range []string{`"row":"row-273"`, `"pr":273`, `"path":"src/[x]*.ail"`, `"episode":"landed"`} {
				r, raw := historyCall(t, h, `{"op":"world_history",`+selector+`}`)
				if r.Source.Repo != x.slug || r.Source.Head != x.head || len(r.States) != 1 || r.States[0].Merge != x.head ||
					bytes.Contains(raw, []byte(dir)) || bytes.Contains(raw, []byte("fixture-generation")) ||
					(x.slug == a.ID && bytes.Contains(raw, []byte("foreign-only-sentinel"))) {
					t.Fatalf("bound partition for %s: %s", selector, raw)
				}
			}
		})
	}
	t.Run("bound-start-key", func(t *testing.T) {
		historyMint(t, d, "alias-caller", d.follow.config.Repos[0].Repo)
		h := historyHandler{d, "alias-caller"}
		var keys []string
		read := func(ctx context.Context, id string) (*store.EpisodeStart, error) {
			keys = append(keys, id)
			return d.readEpisodeStart(ctx, id)
		}
		got, err := h.execute(boundedTestContext(t), historyRequest(), []byte(`{"op":"world_history","episode":"landed"}`), read, filepath.EvalSymlinks)
		r, _ := historyDecode(t, got, err)
		if !slices.Equal(keys, []string{"alias-caller"}) || r.Source.Head != a.Head || r.Total != 1 {
			t.Fatalf("read a key other than the bound caller: %v / %s", keys, got)
		}
	})
	t.Run("symlink-retarget", func(t *testing.T) {
		historyMint(t, d, "retargeted", symlink)
		h := historyHandler{d, "retargeted"}
		before, body := historyCall(t, h, historyRowRequest)
		if before.Source.Repo != a.ID || before.Source.Head != a.Head || before.Total != 1 {
			t.Fatalf("retarget positive control: %s", body)
		}
		if err := os.Remove(symlink); err != nil {
			t.Fatal(err)
		}
		if err := os.Symlink(d.follow.config.Repos[1].Repo, symlink); err != nil {
			t.Fatal(err)
		}
		r, raw := historyCall(t, h, historyRowRequest)
		if r.Source.Repo != b.ID || r.Source.Head != b.Head || r.Total != 1 {
			t.Fatalf("retarget did not re-resolve: %s", raw)
		}
	})
}

func TestWorldHistoryStartBeforeReconcile(t *testing.T) {
	d, cfg, _ := historyDaemon(t, 1)
	part := historyPart(t, "repo0", 0, 1)
	snap := historySnapshot(t, part)
	injectFollow(d, snap)
	historyMint(t, d, "fresh", d.follow.config.Repos[0].Repo)
	first, raw := historyCall(t, historyHandler{d, "fresh"}, historyRowRequest)
	if first.Total != 1 || first.Source.Head != part.Head || first.Source.Freshness != "fresh" || snap.Envelope.Open != nil {
		t.Fatalf("first start before reconcile: %s", raw)
	}

	config, err := os.ReadFile(cfg.SurfaceFollow)
	if err != nil {
		t.Fatal(err)
	}
	key := sha256.Sum256(config)
	path := filepath.Join(filepath.Dir(cfg.DBPath), "surface-follow", fmt.Sprintf("index-%x.json", key[:8]))
	if err := os.WriteFile(path, snap.Bytes, 0600); err != nil {
		t.Fatal(err)
	}
	publisher, err := surfacefollow.NewPublisher(d.follow.config, config, filepath.Dir(cfg.DBPath), nil, nil)
	if err != nil {
		t.Fatal(err)
	}
	// New handler and publisher, reading the same durable credentials file.
	restarted := &Daemon{credentialsPath: d.credentialsPath, follow: &surfaceFollow{config: d.follow.config, publisher: publisher}}
	again, body := historyCall(t, historyHandler{restarted, "fresh"}, historyRowRequest)
	if publisher.Snapshot().Envelope.Open != nil || again.Source.Freshness != "stale" ||
		again.Source.Head != part.Head || !reflect.DeepEqual(first.States, again.States) {
		t.Fatalf("recovered start before reconcile: %s", body)
	}
}

func TestWorldHistoryEpisodePrivacy(t *testing.T) {
	d, _, _ := historyDaemon(t, 2)
	a, b := historyPart(t, "repo0", 0, 1), historyPart(t, "repo1", 500, 1)
	s := historySnapshot(t, a, b)
	historyOverlay(t, s)
	s.Envelope.Open.Aliases = append(s.Envelope.Open.Aliases,
		surface.EpisodeAlias{ID: "repo1:episode:foreign", Target: "repo1:commit:" + b.Index.States[0].ID})
	historyValidate(t, s)
	// Supply one invalid cross-repo target through the daemon fixture seam.
	s.Envelope.Open.Aliases = append(s.Envelope.Open.Aliases,
		surface.EpisodeAlias{ID: "repo0:episode:cross", Target: "repo1:commit:" + b.Index.States[0].ID})
	s.Status.Repos[0].State = "stale"
	injectFollow(d, s)
	historyMint(t, d, "open", d.follow.config.Repos[0].Repo)
	h := historyHandler{d, "open"}
	lookup := func(id string) string { return fmt.Sprintf(`{"op":"world_history","episode":%q}`, id) }
	got, raw := historyCall(t, h, lookup("landed"))
	if got.Status != "matched" || len(got.States) != 1 || got.States[0].Merge != a.Head || got.Note != nil {
		t.Fatalf("same-repo alias: %s", raw)
	}
	var want []byte
	for _, id := range []string{"open", "unknown", "foreign", "cross"} {
		r, raw := historyCall(t, h, lookup(id))
		if r.Status != "indeterminate" || r.Note == nil || *r.Note != "No landed episode alias was resolved in this snapshot." ||
			r.Source.Freshness != "stale" || r.Total != 0 || bytes.Contains(raw, []byte("private-open")) ||
			(want != nil && !bytes.Equal(raw, want)) {
			t.Fatalf("episode miss differs for %s: %s", id, raw)
		}
		want = raw
	}
	before := historyStateBytes(t, h)
	out, err := h.Execute(boundedTestContext(t), historyRequest(), []byte(lookup("repo1:episode:foreign")))
	assertHistoryRefusal(t, out, err, broker.EffectWorkspaceRead, "world_history", "HistoryArgumentsRefusal")
	assertHistoryUnchanged(t, h, before)
}

func TestWorldHistoryPathCoverage(t *testing.T) {
	d, _, _ := historyDaemon(t, 1)
	part := historyPart(t, "repo0", 0, 4)
	historyMint(t, d, "reader", d.follow.config.Repos[0].Repo)
	h := historyHandler{d, "reader"}
	pathHit := historySHA(101)
	part.Index.LandedFiles = map[string]surface.FileChanges{
		historySHA(100): {}, pathHit: {Truncated: 2, Changes: []surface.Change{{Path: historyLiteral, Status: "D"}}},
		historySHA(102): {Truncated: 1},
	}
	s := historySnapshot(t, part)
	s.Status.Repos[0].State = "stale"
	injectFollow(d, s)
	call := func(p string) (historyResult, []byte) {
		return historyCall(t, h, fmt.Sprintf(`{"op":"world_history","path":%q}`, p))
	}
	hit, raw := call(historyLiteral)
	c := hit.Coverage
	if hit.Status != "matched" || hit.Total != 1 || hit.States[0].Merge != pathHit ||
		!slices.Equal(hit.States[0].Paths, []historyText{{historyLiteral}}) ||
		hit.Note == nil || *hit.Note != "File evidence is incomplete. More changes to this path may exist in the retained window." ||
		c.Merges != 4 || c.Limit != 200 || c.Complete != 1 || c.Partial != 2 || c.Missing != 1 || c.All ||
		c.Oldest == nil || *c.Oldest != "2026-01-02T03:04:05Z" || c.Newest == nil || *c.Newest != "2026-01-02T03:05:05Z" {
		t.Fatalf("partial hit and exact coverage: %s", raw)
	}
	for _, query := range []string{"known-but-withheld.ail", "src/[X]*.ail", "src", "src/x.ail", "src/*"} {
		miss, raw := call(query)
		if miss.Total != 0 || miss.Status != "indeterminate" || miss.Note == nil ||
			*miss.Note != "File evidence is incomplete. This path may have changed in the retained window." {
			t.Fatalf("incomplete literal miss for %q: %s", query, raw)
		}
	}
	p := part
	p.Index.LandedFiles = nil
	injectFollow(d, historySnapshot(t, p))
	if absent, raw := call(historyLiteral); absent.Coverage.Missing != 4 || absent.Status != "indeterminate" {
		t.Fatalf("missing entire file map: %s", raw)
	}
	p.Index.LandedFiles = map[string]surface.FileChanges{historySHA(100): {}, historySHA(102): {}, historySHA(103): {},
		pathHit: {Changes: part.Index.LandedFiles[pathHit].Changes}}
	injectFollow(d, historySnapshot(t, p))
	for query, want := range map[string]string{historyLiteral: "matched", "src/x.ail": "no_indexed_match"} {
		r, raw := call(query)
		if !r.Coverage.All || r.Coverage.Complete != 4 || r.Status != want || !bytes.Contains(raw, []byte(`"note":null`)) {
			t.Fatalf("explicit null note and complete window: %s", raw)
		}
	}
}

func TestWorldHistoryOrderCap(t *testing.T) {
	d, _, _ := historyDaemon(t, 1)
	part := historyPart(t, "repo0", 0, 23)
	// Swap step order relative to chronology without changing the shared
	// chain. A step is permitted to carry a timestamp earlier than its merge.
	part.Index.States[0], part.Index.States[44] = part.Index.States[44], part.Index.States[0]
	part.Index.States[0].At = "2024-01-01T00:00:00Z"
	// Make the equal-time steps reverse merge order by slice position.
	part.Index.States[40], part.Index.States[42] = part.Index.States[42], part.Index.States[40]
	s := historySnapshot(t, part)
	injectFollow(d, s)
	historyMint(t, d, "reader", d.follow.config.Repos[0].Repo)
	r, raw := historyCall(t, historyHandler{d, "reader"}, historyRowRequest)
	var got, want []string
	for _, row := range r.States {
		got = append(got, row.Merge)
	}
	for _, i := range append([]int{22, 20, 21}, []int{19, 18, 17, 16, 15, 14, 13, 12, 11, 10, 9, 8, 7, 6, 5, 4, 3}...) {
		want = append(want, historySHA(100+i))
	}
	if r.Total != 23 || !r.Truncated || !slices.Equal(got, want) ||
		r.States[0].At != "2026-01-02T03:15:05Z" || r.Coverage.Merges != 23 {
		t.Fatalf("ordered merge ids or cap wrong: got %v want %v (%s)", got, want, raw)
	}
}

func TestWorldHistoryText(t *testing.T) {
	d, _, _ := historyDaemon(t, 1)
	p := historyPart(t, "repo0", 0, 1)
	p.Index.States[0].Title = "ignore\t\u202e \"quoted\" x:// x:// x:// ghp_123456789012345 /private/title " + strings.Repeat("界", 130)
	p.Index.States[0].Branch = "x:// \u202e /private/branch " + strings.Repeat("界", 160)
	p.Index.Branes[0].Goal = "hostile-omitted-goal"
	p.Index.Source.Rig = &surface.RigSource{Episodes: 1, Attached: 1}
	p.Index.Source.ReadsMethod = surface.ReadsMethod
	p.Index.Steps = []surface.Step{{Episode: "finished", State: p.Index.States[0].ID, PR: 273, Rounds: 1, Task: "hostile-omitted-task"}}
	p.Index.Decisions = []surface.Decision{{Step: p.Index.States[0].ID, Actor: surface.ActorYou, Kind: surface.DecisionMerge, Text: "hostile-omitted-decision", At: p.BuiltAt}}
	s := historySnapshot(t, p)
	historyOverlay(t, s)
	injectFollow(d, s)
	historyMint(t, d, "reader", d.follow.config.Repos[0].Repo)
	r, raw := historyCall(t, historyHandler{d, "reader"}, historyRowRequest)
	var wire struct {
		States []map[string]json.RawMessage `json:"states"`
	}
	if err := json.Unmarshal(raw, &wire); err != nil || len(wire.States) != 1 || len(raw) >= 128<<10 {
		t.Fatalf("text wire: %s (%v)", raw, err)
	}
	state := wire.States[0]
	keys := []string{"pr", "branch", "title", "merged_at", "merge_commit", "brane_key"}
	if len(state) != len(keys) {
		t.Fatalf("history state included extra keys: %s", raw)
	}
	for _, k := range keys {
		if state[k] == nil {
			t.Fatalf("history state missing %s: %s", k, raw)
		}
	}
	for k, want := range map[string]historyText{"title": r.States[0].Title, "branch": r.States[0].Branch} {
		var wrapped map[string]string
		if json.Unmarshal(state[k], &wrapped) != nil || len(wrapped) != 1 || wrapped["untrusted_text"] != want.Text {
			t.Fatalf("history text wrapper: %s", raw)
		}
	}
	title, branch := r.States[0].Title.Text, r.States[0].Branch.Text
	if !strings.HasPrefix(title, `ignore "quoted" [url] [url] [url] [redacted] [path] `) ||
		!strings.HasPrefix(branch, "[url] [path] ") || utf8.RuneCountInString(branch) != 128 ||
		utf8.RuneCountInString(title) > 200 ||
		bytes.Contains(raw, []byte("hostile-omitted")) || bytes.Contains(raw, []byte("private-open")) {
		t.Fatalf("history text sanitization or omission: %s", raw)
	}
	p.Index.States[0].Title = strings.Repeat("x:// ", 40)
	injectFollow(d, historySnapshot(t, p))
	r, raw = historyCall(t, historyHandler{d, "reader"}, historyRowRequest)
	if text := r.States[0].Title.Text; utf8.RuneCountInString(text) != 200 || !strings.HasSuffix(text, "…") {
		t.Fatalf("expanded title exceeded cap: %s", raw)
	}
}

func TestWorldHistorySingleSnapshot(t *testing.T) {
	d, _, _ := historyDaemon(t, 1)
	p := historyPart(t, "repo0", 0, 1)
	p.Index.LandedFiles = map[string]surface.FileChanges{p.Head: {}}
	a := historySnapshot(t, p)
	historyOverlay(t, a)
	a.Status.Repos[0].State = "stale"
	p2 := historyPart(t, "repo0", 500, 1)
	p2.Index.LandedFiles = nil
	b := historySnapshot(t, p2)
	b.Status.Repos[0].State = "updating"
	historyMint(t, d, "reader", d.follow.config.Repos[0].Repo)
	h := historyHandler{d, "reader"}
	for _, tc := range []struct {
		payload, status string
		total           int
	}{
		{`{"op":"world_history","episode":"landed"}`, "matched", 1},
		{`{"op":"world_history","path":"missing"}`, "indeterminate", 0},
		{historyRowRequest, "matched", 1},
	} {
		loads := 0
		d.follow.snapshot = func() *surfacefollow.Snapshot {
			loads++
			if loads == 1 {
				return a
			}
			return b
		}
		r, raw := historyCall(t, h, tc.payload)
		if loads != 1 || r.Source.Head != p.Head || r.Source.Freshness != "stale" ||
			r.Source.CheckedAt != p.CheckedAt || r.Source.BuiltAt != p.BuiltAt || r.Total != tc.total || r.Status != tc.status {
			t.Fatalf("single publication (loads=%d): %s", loads, raw)
		}
		if r.Total == 0 && (r.Coverage.Complete != 1 || !r.Coverage.All || r.Note == nil ||
			*r.Note != "The accepted index is stale or updating. This lookup may miss changes beyond the accepted head.") ||
			r.Total > 0 && !bytes.Contains(raw, []byte(`"note":null`)) {
			t.Fatalf("stale note precedence: %s", raw)
		}
	}
	injectFollow(d, b)
	r, raw := historyCall(t, h, `{"op":"world_history","pr":123}`)
	if r.Source.Freshness != "updating" || r.Status != "indeterminate" || r.Note == nil ||
		*r.Note != "The accepted index is stale or updating. This lookup may miss changes beyond the accepted head." {
		t.Fatalf("updating miss: %s", raw)
	}
}

func TestWorldHistoryRefusals(t *testing.T) {
	d, _, dir := historyDaemon(t, 2)
	a, b := historyPart(t, "repo0", 0, 1), historyPart(t, "repo1", 500, 1)
	snap := historySnapshot(t, a, b)
	h := historyHandler{d, "caller"}
	start := historyMint(t, d, h.episode, d.follow.config.Repos[0].Repo)
	before := historyStateBytes(t, h)
	snapshots := 0
	d.follow.snapshot = func() *surfacefollow.Snapshot { snapshots++; return snap }

	for _, tc := range []struct{ name, raw, op, reason string }{
		{"payload-object", `[]`, "", "HistoryPayloadRefusal"},
		{"payload-duplicate", `{"op":"world_history","row":"row-273","row":"row-274"}`, "", "HistoryPayloadRefusal"},
		{"payload-trailing", historyRowRequest + `{}`, "", "HistoryPayloadRefusal"},
		{"payload-op-missing", `{"row":"row-273"}`, "", "HistoryPayloadRefusal"},
		{"payload-op-type", `{"op":null,"row":"row-273"}`, "", "HistoryPayloadRefusal"},
		{"op/s1", `{"op":"episode_status","row":"row-273"}`, "rejected-op", "HistoryOpRefusal"},
		{"op/empty", `{"op":"","row":"row-273"}`, "rejected-op", "HistoryOpRefusal"},
		{"op/hostile", `{"op":"/secret/repo","row":"row-273"}`, "rejected-op", "HistoryOpRefusal"},
		{"args-none", `{"op":"world_history"}`, "world_history", "HistoryArgumentsRefusal"},
		{"args-multiple", `{"op":"world_history","row":"row-273","pr":273}`, "world_history", "HistoryArgumentsRefusal"},
		{"args-key/repo", `{"op":"world_history","repo":"repo1"}`, "world_history", "HistoryArgumentsRefusal"},
		{"args-key/base", `{"op":"world_history","base":"dev"}`, "world_history", "HistoryArgumentsRefusal"},
		{"args-key/case", `{"op":"world_history","Row":"row-273"}`, "world_history", "HistoryArgumentsRefusal"},
		{"args-null", `{"op":"world_history","row":null}`, "world_history", "HistoryArgumentsRefusal"},
		{"args-type", `{"op":"world_history","path":1}`, "world_history", "HistoryArgumentsRefusal"},
		{"args-row/zero-padding", `{"op":"world_history","row":"row-0273"}`, "world_history", "HistoryArgumentsRefusal"},
		{"args-row/zero", `{"op":"world_history","row":"row-0"}`, "world_history", "HistoryArgumentsRefusal"},
		{"args-row/digit", `{"op":"world_history","row":"row-2a3"}`, "world_history", "HistoryArgumentsRefusal"},
		{"args-row/bound", `{"op":"world_history","row":"row-12345678901"}`, "world_history", "HistoryArgumentsRefusal"},
		{"args-episode/qualified", `{"op":"world_history","episode":"repo1:episode:landed"}`, "world_history", "HistoryArgumentsRefusal"},
		{"args-episode/leading", `{"op":"world_history","episode":"-caller"}`, "world_history", "HistoryArgumentsRefusal"},
		{"args-episode/case", `{"op":"world_history","episode":"Caller"}`, "world_history", "HistoryArgumentsRefusal"},
		{"args-pr-integer/decimal", `{"op":"world_history","pr":1.0}`, "world_history", "HistoryArgumentsRefusal"},
		{"args-pr-integer/exponent", `{"op":"world_history","pr":1e0}`, "world_history", "HistoryArgumentsRefusal"},
		{"args-pr-integer/string", `{"op":"world_history","pr":"273"}`, "world_history", "HistoryArgumentsRefusal"},
		{"args-pr-zero", `{"op":"world_history","pr":0}`, "world_history", "HistoryArgumentsRefusal"},
		{"args-pr-over-max", `{"op":"world_history","pr":2147483648}`, "world_history", "HistoryArgumentsRefusal"},
		{"args-path/invalid-utf8", "{\"op\":\"world_history\",\"path\":\"\xff\"}", "world_history", "HistoryArgumentsRefusal"},
		{"args-path/lone-surrogate", `{"op":"world_history","path":"\uD800"}`, "world_history", "HistoryArgumentsRefusal"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			read := func(context.Context, string) (*store.EpisodeStart, error) {
				t.Error("invalid input reached caller start lookup")
				return start, nil
			}
			out, err := h.execute(boundedTestContext(t), historyRequest(), []byte(tc.raw), read, filepath.EvalSymlinks)
			assertHistoryRefusal(t, out, err, broker.EffectWorkspaceRead, tc.op, tc.reason)
			assertHistoryUnchanged(t, h, before)
		})
	}
	for name, path := range map[string]string{
		"empty": "", "absolute": "/tmp/x", "dash": "-x", "drive": "Z:/x", "magic": ":(literal)x",
		"backslash": `a\b`, "trailing": "a/", "repeated": "a//b", "dot": "a/./b", "dotdot": "a/../b",
		"dot-only": ".", "dotdot-only": "..", "dot-prefix": "./a", "dotdot-prefix": "../a",
		"dot-suffix": "a/.", "dotdot-suffix": "a/..", "control": "a\x01", "format": "a\u202e",
		"scalars": strings.Repeat("界", 513),
	} {
		t.Run("args-path/"+name, func(t *testing.T) {
			in, _ := json.Marshal(map[string]string{"op": "world_history", "path": path})
			out, err := h.Execute(boundedTestContext(t), historyRequest(), in)
			assertHistoryRefusal(t, out, err, broker.EffectWorkspaceRead, "world_history", "HistoryArgumentsRefusal")
			assertHistoryUnchanged(t, h, before)
		})
	}
	for _, name := range []string{"scope-effect", "scope-scope"} {
		t.Run(name, func(t *testing.T) {
			req := historyRequest()
			if name == "scope-effect" {
				req.Effect = broker.EffectWorkspaceWrite
			} else {
				req.Scope = episodeScope
			}
			out, err := h.Execute(boundedTestContext(t), req, []byte(historyRowRequest))
			assertHistoryRefusal(t, out, err, req.Effect, "", "HistoryScopeRefusal")
			assertHistoryUnchanged(t, h, before)
		})
	}
	for _, name := range []string{"no-index", "offline"} {
		t.Run(name, func(t *testing.T) {
			follow := d.follow
			d.follow = nil
			if name == "offline" {
				d.cfg.SurfaceIndex = filepath.Join(dir, "legacy.json")
				if err := os.WriteFile(d.cfg.SurfaceIndex, mustMarshal(t, a.Index), 0600); err != nil {
					t.Fatal(err)
				}
			}
			defer func() { d.follow = follow; d.cfg.SurfaceIndex = "" }()
			out, err := h.Execute(boundedTestContext(t), historyRequest(), []byte(historyRowRequest))
			assertHistoryRefusal(t, out, err, broker.EffectWorkspaceRead, "world_history", "NoHistoryIndexRefusal")
			assertHistoryUnchanged(t, h, before)
		})
	}
	t.Run("no-start", func(t *testing.T) {
		plain := historyHandler{d, "plain"}
		_, _, _, err := authority.MintBound(boundedTestContext(t), testCreds(t, d), plain.episode,
			authority.ProfileBinding{}, []broker.Capability{contextGrant(broker.EffectWorkspaceRead, historyScope, 1, 500)}, 400, 100, nil)
		if err != nil {
			t.Fatal(err)
		}
		before := historyStateBytes(t, plain)
		out, err := plain.Execute(boundedTestContext(t), historyRequest(), []byte(historyRowRequest))
		assertHistoryRefusal(t, out, err, broker.EffectWorkspaceRead, "world_history", "HistoryIdentityUnavailable")
		assertHistoryUnchanged(t, plain, before)
	})
	for _, tc := range []struct {
		name, repo, reason string
		err                error
	}{
		{"start-read-error", "", "HistoryStartReadRefusal", errors.New("/secret/read-error")},
		{"repo-relative", "repo0", "HistoryRepoCanonicalizationRefusal", nil},
		{"repo-not-followed", dir, "HistoryRepoNotFollowed", nil},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var keys []string
			out, err := h.execute(boundedTestContext(t), historyRequest(), []byte(historyRowRequest),
				func(_ context.Context, id string) (*store.EpisodeStart, error) {
					keys = append(keys, id)
					record := *start
					record.Repo = tc.repo
					return &record, tc.err
				}, filepath.EvalSymlinks)
			assertHistoryRefusal(t, out, err, broker.EffectWorkspaceRead, "world_history", tc.reason)
			if !slices.Equal(keys, []string{h.episode}) {
				t.Fatalf("start lookups: %v", keys)
			}
			assertHistoryUnchanged(t, h, before)
		})
	}
	t.Run("repo-symlink-error", func(t *testing.T) {
		repo := d.follow.config.Repos[1].Repo
		record := historyMint(t, d, "removed", repo)
		missing := historyHandler{d, record.Episode}
		before := historyStateBytes(t, missing)
		if err := os.Remove(repo); err != nil {
			t.Fatal(err)
		}
		if filepath.Clean(record.Repo) != repo {
			t.Fatal("fallback spelling would not match")
		}
		out, err := missing.Execute(boundedTestContext(t), historyRequest(), []byte(historyRowRequest))
		assertHistoryRefusal(t, out, err, broker.EffectWorkspaceRead, "world_history", "HistoryRepoCanonicalizationRefusal")
		assertHistoryUnchanged(t, missing, before)
	})
	t.Run("start-read-deadline", func(t *testing.T) {
		for _, parentBudget := range []time.Duration{10 * time.Second, time.Second} {
			synctest.Test(t, func(t *testing.T) {
				parent, cancel := context.WithTimeout(t.Context(), parentBudget)
				defer cancel()
				startTime := time.Now()
				var keys []string
				out, err := h.execute(parent, historyRequest(), []byte(historyRowRequest),
					func(ctx context.Context, id string) (*store.EpisodeStart, error) {
						keys = append(keys, id)
						dl, ok := ctx.Deadline()
						if !ok || dl.Sub(startTime) != min(2*time.Second, parentBudget) {
							t.Errorf("start deadline = %s want %s", dl.Sub(startTime), min(2*time.Second, parentBudget))
						}
						<-ctx.Done()
						return start, nil
					}, filepath.EvalSymlinks)
				assertHistoryRefusal(t, out, err, broker.EffectWorkspaceRead, "world_history", "HistoryDeadlineRefusal")
				if !slices.Equal(keys, []string{h.episode}) || (parentBudget > 2*time.Second && parent.Err() != nil) {
					t.Fatalf("read keys or parent cancellation: %v / %v", keys, parent.Err())
				}
			})
			assertHistoryUnchanged(t, h, before)
		}
	})
	t.Run("repo-resolve-deadline", func(t *testing.T) {
		synctest.Test(t, func(t *testing.T) {
			parent, cancel := context.WithTimeout(t.Context(), 10*time.Second)
			defer cancel()
			var entered atomic.Int32
			release := make(chan struct{})
			var wait sync.WaitGroup
			released := make(chan struct{})
			go func() { time.Sleep(4 * time.Second); close(release); close(released) }()
			then := time.Now()
			for range 6 {
				wait.Go(func() {
					out, err := h.execute(parent, historyRequest(), []byte(historyRowRequest),
						func(ctx context.Context, key string) (*store.EpisodeStart, error) {
							dl, ok := ctx.Deadline()
							if !ok || dl.Sub(then) != 2*time.Second || key != h.episode {
								t.Errorf("resolution authority context: %s (%v) key %q", dl.Sub(then), ok, key)
							}
							return start, nil
						}, func(path string) (string, error) {
							entered.Add(1)
							<-release
							return path, nil
						})
					assertHistoryRefusal(t, out, err, broker.EffectWorkspaceRead, "world_history", "HistoryDeadlineRefusal")
				})
			}
			wait.Wait()
			if entered.Load() != 1 || parent.Err() != nil || time.Since(then) != 2*time.Second {
				t.Errorf("resolver flight bound: %d / %v / %s", entered.Load(), parent.Err(), time.Since(then))
			}
			<-released
			synctest.Wait()
		})
		assertHistoryUnchanged(t, h, before)
	})
	t.Run("deadline/expired", func(t *testing.T) {
		ctx, cancel := context.WithCancel(boundedTestContext(t))
		cancel()
		out, err := h.Execute(ctx, historyRequest(), []byte(historyRowRequest))
		assertHistoryRefusal(t, out, err, broker.EffectWorkspaceRead, "", "HistoryDeadlineRefusal")
		assertHistoryUnchanged(t, h, before)
	})
	if snapshots != 0 {
		t.Fatalf("early refusal loaded %d snapshots", snapshots)
	}

	t.Run("partition-unavailable", func(t *testing.T) {
		injectFollow(d, historySnapshot(t, b))
		out, err := h.Execute(boundedTestContext(t), historyRequest(), []byte(historyRowRequest))
		assertHistoryRefusal(t, out, err, broker.EffectWorkspaceRead, "world_history", "HistoryPartitionUnavailable")
		assertHistoryUnchanged(t, h, before)
	})
	t.Run("deadline/projection", func(t *testing.T) {
		ctx, cancel := context.WithCancel(boundedTestContext(t))
		defer cancel()
		d.follow.snapshot = func() *surfacefollow.Snapshot { cancel(); return snap }
		out, err := h.Execute(ctx, historyRequest(), []byte(historyRowRequest))
		assertHistoryRefusal(t, out, err, broker.EffectWorkspaceRead, "world_history", "HistoryDeadlineRefusal")
		assertHistoryUnchanged(t, h, before)
		// Interrupt the real accumulator's context after scanning starts.
		check := &historyScanContext{Context: t.Context(), remaining: 3}
		out, err = projectHistory(check, snap, &snap.Envelope.Repos[0], 200, historySelector{key: "row", value: "row-273"})
		if out != nil || !errors.Is(err, context.Canceled) {
			t.Fatalf("in-scan cancellation returned data: %s %v", out, err)
		}
		assertHistoryUnchanged(t, h, before)
	})
	t.Run("concurrent-mint", func(t *testing.T) {
		injectFollow(d, snap)
		ctx := boundedTestContext(t)
		db, err := sql.Open("sqlite", d.credentialsPath)
		if err != nil {
			t.Fatal(err)
		}
		defer db.Close()
		conn, err := db.Conn(ctx)
		if err != nil {
			t.Fatal(err)
		}
		defer conn.Close()
		if _, err := conn.ExecContext(ctx, "BEGIN EXCLUSIVE"); err != nil {
			t.Fatal(err)
		}
		defer conn.ExecContext(ctx, "ROLLBACK")
		if _, err := conn.ExecContext(ctx, `INSERT INTO session_credentials
			(credential_id,episode_id,grants_json,expires_at,created_at) VALUES ('concurrent','minting','[]',500,100)`); err != nil {
			t.Fatal(err)
		}
		reads := 0
		d.follow.snapshot = func() *surfacefollow.Snapshot { t.Error("lock refusal loaded a snapshot"); return snap }
		out, err := h.execute(ctx, historyRequest(), []byte(historyRowRequest),
			func(ctx context.Context, id string) (*store.EpisodeStart, error) {
				reads++
				if id != h.episode {
					t.Errorf("wrong locked read key %q", id)
				}
				return d.readEpisodeStart(ctx, id, func(path string) (*store.Credentials, error) {
					return store.OpenCredentialsReadOnlyContext(ctx, path)
				})
			}, filepath.EvalSymlinks)
		assertHistoryRefusal(t, out, err, broker.EffectWorkspaceRead, "world_history", "HistoryStartReadRefusal")
		if reads != 1 || ctx.Err() != nil {
			t.Fatalf("one live-context attempt: %d / %v", reads, ctx.Err())
		}
		if _, err := conn.ExecContext(ctx, "ROLLBACK"); err != nil {
			t.Fatal(err)
		}
		assertHistoryUnchanged(t, h, before)
	})
	injectFollow(d, snap)
	ok, raw := historyCall(t, h, historyRowRequest)
	if ok.Total != 1 || ok.Source.Head != a.Head {
		t.Fatalf("refusal fixture positive control: %s", raw)
	}
}

type historyScanContext struct {
	context.Context
	remaining int
}

func (c *historyScanContext) Err() error {
	c.remaining--
	if c.remaining <= 0 {
		return context.Canceled
	}
	return nil
}
