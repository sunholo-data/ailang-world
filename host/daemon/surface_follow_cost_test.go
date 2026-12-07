package daemon

import (
	"encoding/json"
	"math"
	"net/url"
	"strings"
	"testing"

	"github.com/sunholo-data/ailang-world/host/hashref"
	"github.com/sunholo-data/ailang-world/host/store"
	"github.com/sunholo-data/ailang-world/host/surfacepage"
)

func putTaskOutcomeCost(t *testing.T, d *Daemon, episode, task string, cost *OutcomeCost) hashref.HashRef {
	t.Helper()
	rec := map[string]any{
		"schema":    taskOutcomeV1,
		"episodeId": episode,
		"task":      task,
		"outcome":   map[string]any{"class": "PASS"},
	}
	if cost != nil {
		rec["cost"] = cost
	}
	payload, err := json.Marshal(rec)
	if err != nil {
		t.Fatal(err)
	}
	ctx := boundedTestContext(t)
	obj := store.Object{
		Hash:          hashref.SumSHA256(payload),
		InterfaceHash: hashref.SumSHA256([]byte(taskOutcomeV1)),
		SemanticID:    taskOutcomeV1,
		Provenance:    "harness:floor",
		Payload:       payload,
	}
	if err := d.store.PutObject(ctx, obj); err != nil {
		t.Fatal(err)
	}
	return obj.Hash
}

func TestSurfaceFollowEpisodeCostTelemetryPresentAndAbsent(t *testing.T) {
	cfg, _ := followFixture(t, 1)
	d := newFollowDaemon(t, cfg)
	repo := d.follow.config.Repos[0].Repo
	now := followClock{}.Now()

	w, err := store.OpenCredentials(d.credentialsPath)
	if err != nil {
		t.Fatal(err)
	}
	ctx := boundedTestContext(t)
	mint := func(id, ep string, expires int64) {
		t.Helper()
		row := store.SessionRow{
			CredentialID: id,
			EpisodeID:    ep,
			GrantsJSON:   "[]",
			CreatedAt:    now.Unix() - 120,
			ExpiresAt:    expires,
		}
		if err := w.MintSessionWithStart(ctx, row, overlayStart(ep, repo, now)); err != nil {
			t.Fatal(err)
		}
	}
	// ep-cost has two task-outcome records with valid cost telemetry; ep-nocost has none.
	mint("cred-ep-cost", "ep-cost", now.Unix()-10)
	mint("cred-ep-nocost", "ep-nocost", now.Unix()-10)
	_ = w.Close()

	g1, g2 := 0.02, 0.01
	putTaskOutcomeCost(t, d, "ep-cost", "unit", &OutcomeCost{
		TokensIn:       10000,
		TokensCached:   4000,
		TokensOut:      2400,
		ModelCalls:     7,
		ListPriceUSD:   0.30,
		BilledUSD:      0.28,
		GradingCostUSD: &g1,
		BillingSource:  "metered",
	})
	putTaskOutcomeCost(t, d, "ep-cost", "vet", &OutcomeCost{
		TokensIn:       1200,
		TokensCached:   300,
		TokensOut:      500,
		ModelCalls:     5,
		ListPriceUSD:   0.15,
		BilledUSD:      0.14,
		GradingCostUSD: &g2,
		BillingSource:  "metered",
	})
	// Outcome without cost for ep-nocost must not fabricate a cost object.
	putTaskOutcomeCost(t, d, "ep-nocost", "unit", nil)

	startFollowTest(t, d, &followGit{})
	waitFollow(t, func() bool {
		s := d.follow.publisher.Snapshot()
		return len(s.Envelope.Repos) == 1 && s.Envelope.Open != nil
	})

	// 1. Check /surface/model.json (episode summary).
	modelResp := followRequest(d, "/surface/model.json")
	if modelResp.Code != 200 {
		t.Fatalf("/surface/model.json: %d %s", modelResp.Code, modelResp.Body)
	}
	var model surfacepage.FollowModel
	if err := json.Unmarshal(modelResp.Body.Bytes(), &model); err != nil {
		t.Fatalf("decode model: %v", err)
	}
	states := map[string]surfacepage.ModelState{}
	for _, l := range model.Lanes {
		for _, s := range l.States {
			if s.Episode != "" {
				states[s.Episode] = s
			}
		}
	}
	withCost, ok := states["ep-cost"]
	if !ok || withCost.Cost == nil {
		t.Fatalf("ep-cost missing cost telemetry in model.json: %+v", withCost)
	}
	if withCost.Cost.Tokens != 18400 || withCost.Cost.TokensIn != 11200 || withCost.Cost.TokensCached != 4300 || withCost.Cost.TokensOut != 2900 {
		t.Fatalf("unexpected tokens: %+v", withCost.Cost)
	}
	if withCost.Cost.ModelCalls != 12 || withCost.Cost.BillingSource != "metered" {
		t.Fatalf("unexpected calls/source: %+v", withCost.Cost)
	}
	if math.Abs(withCost.Cost.BilledUSD-0.42) > 1e-9 || math.Abs(withCost.Cost.ListPriceUSD-0.45) > 1e-9 || math.Abs(withCost.Cost.GradingUSD-0.03) > 1e-9 {
		t.Fatalf("unexpected usd totals: %+v", withCost.Cost)
	}

	noCost, ok := states["ep-nocost"]
	if !ok {
		t.Fatal("ep-nocost missing from model.json")
	}
	if noCost.Cost != nil {
		t.Fatalf("ep-nocost should omit cost, got %+v", noCost.Cost)
	}

	// Verify raw JSON omits "cost" on ep-nocost via omitempty.
	rawNoCost, err := json.Marshal(noCost)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(rawNoCost), `"cost"`) {
		t.Fatalf("expected cost omitted from ep-nocost JSON, got %s", rawNoCost)
	}

	// 2. Check /surface/stack.json (episode detail) for both present and absent cases.
	stackURL := func(ep string) string {
		return "/surface/stack.json?brane=" + url.QueryEscape("repo0:brane:shared") + "&at=" + url.QueryEscape("repo0:episode:"+ep)
	}
	respCost := followRequest(d, stackURL("ep-cost"))
	if respCost.Code != 200 {
		t.Fatalf("stack ep-cost: %d %s", respCost.Code, respCost.Body)
	}
	var stCost surfacepage.FollowStack
	if err := json.Unmarshal(respCost.Body.Bytes(), &stCost); err != nil {
		t.Fatal(err)
	}
	if stCost.Front.Cost == nil || stCost.Front.Cost.Tokens != 18400 || stCost.Front.Cost.ModelCalls != 12 {
		t.Fatalf("stack ep-cost missing cost: %+v", stCost.Front.Cost)
	}
	if stCost.Front.Run == nil || stCost.Front.Run.Preset != "attended" {
		t.Fatalf("stack ep-cost expected preset=attended on run, got %+v", stCost.Front.Run)
	}

	respNoCost := followRequest(d, stackURL("ep-nocost"))
	if respNoCost.Code != 200 {
		t.Fatalf("stack ep-nocost: %d %s", respNoCost.Code, respNoCost.Body)
	}
	var rawStack struct {
		Front map[string]any `json:"front"`
	}
	if err := json.Unmarshal(respNoCost.Body.Bytes(), &rawStack); err != nil {
		t.Fatal(err)
	}
	if _, hasCost := rawStack.Front["cost"]; hasCost {
		t.Fatalf("stack ep-nocost must omit cost key when absent, got %v", rawStack.Front["cost"])
	}
}
