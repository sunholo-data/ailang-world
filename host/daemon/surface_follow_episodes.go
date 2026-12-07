package daemon

import (
	"context"
	"encoding/json"
	"path/filepath"
	"sort"
	"time"

	"github.com/sunholo-data/ailang-world/host/hashref"
	"github.com/sunholo-data/ailang-world/host/store"
	"github.com/sunholo-data/ailang-world/host/surface"
	"github.com/sunholo-data/ailang-world/host/surfacefollow"
)

// finishReader is the world-store subset the trusted finish read needs.
type finishReader interface {
	GetRegistryHead(context.Context, string) (hashref.HashRef, bool, error)
	GetObject(context.Context, hashref.HashRef) (store.Object, bool, error)
}

// outcomeCostScanner is the optional world-store index read used to aggregate
// world/task-outcome/v1 cost telemetry across open episodes in a single scan.
type outcomeCostScanner interface {
	ObjectsBySemanticID(context.Context, string, string, int) ([]store.Object, error)
}

// episodeCostSummary projects an aggregated OutcomeCost into the Surface
// EpisodeCost summary. Returns nil when absent.
func episodeCostSummary(c *OutcomeCost) *surface.EpisodeCost {
	if c == nil {
		return nil
	}
	var gradingUSD float64
	if c.GradingCostUSD != nil {
		gradingUSD = *c.GradingCostUSD
	}
	return &surface.EpisodeCost{
		Tokens:        c.TokensIn + c.TokensOut + c.TokensCached,
		TokensIn:      c.TokensIn,
		TokensOut:     c.TokensOut,
		TokensCached:  c.TokensCached,
		ModelCalls:    c.ModelCalls,
		ListPriceUSD:  c.ListPriceUSD,
		BilledUSD:     c.BilledUSD,
		GradingUSD:    gradingUSD,
		BillingSource: c.BillingSource,
	}
}

// finishProvenance is the only provenance handleEpisodeFinish writes: the
// operator route, after its proof and approval checks (D-WORLD-100 R6).
const finishProvenance = "operator:episode-finish"

// followEpisodes is the row 220 M3 episode source: read-only pages of the
// credentials store and point reads of row 218's finish records. Calls never
// overlap (the follower serializes them), so its caches need no lock.
type followEpisodes struct {
	credentialsPath string
	finishes        finishReader
	canonical       func(string) string
	canonCache      map[string]string
	finishCache     map[hashref.HashRef]*surfacefollow.FinishFact
}

func newFollowEpisodes(credentialsPath string, finishes finishReader) *followEpisodes {
	return &followEpisodes{credentialsPath: credentialsPath, finishes: finishes, canonical: canonicalRepo,
		canonCache: map[string]string{}, finishCache: map[hashref.HashRef]*surfacefollow.FinishFact{}}
}

// canonicalRepo resolves a recorded start repo the way LoadConfig resolves
// configured repos, so a symlinked spelling maps to the same repo.
func canonicalRepo(p string) string {
	if c, err := filepath.EvalSymlinks(p); err == nil {
		return c
	}
	return filepath.Clean(p)
}

func lastScheduledExpiry(s store.EpisodeStartSummary) int64 {
	var last int64
	if t, err := time.Parse(time.RFC3339, s.StartedAt); err == nil {
		last = t.Unix() + s.TTLS
	}
	for _, r := range s.Resumes {
		if r.Failed {
			continue
		}
		if t, err := time.Parse(time.RFC3339, r.ResumedAt); err == nil && t.Unix()+r.TTLS > last {
			last = t.Unix() + r.TTLS
		}
	}
	return last
}

func (e *followEpisodes) ReadEpisodes(ctx context.Context, now time.Time, repos []surfacefollow.Repo) (surfacefollow.EpisodeFacts, error) {
	facts := surfacefollow.EpisodeFacts{
		ReadAt:   now,
		Finishes: map[string]surfacefollow.FinishFact{},
		Blocked:  map[string]surface.BlockedReason{},
	}
	ro, err := store.OpenCredentialsReadOnly(e.credentialsPath)
	if err != nil {
		return facts, err
	}
	defer func() { _ = ro.Close() }()
	readCredentialsBlocked(ctx, ro, now.Unix(), facts.Blocked)

	var cursor store.SessionCursor
	for {
		page, next, err := ro.ListSessionsAfter(ctx, cursor, store.MaxOverlayPage)
		if err != nil {
			return facts, err
		}
		for _, r := range page {
			facts.Sessions = append(facts.Sessions, surfacefollow.SessionFact{Episode: r.EpisodeID, CreatedAt: r.CreatedAt, ExpiresAt: r.ExpiresAt})
		}
		cursor = next
		if len(page) < store.MaxOverlayPage {
			break
		}
		if len(facts.Sessions) >= surfacefollow.MaxOverlaySessions {
			facts.Incomplete = append(facts.Incomplete, surfacefollow.ReasonSessionBound)
			break
		}
	}

	byPath := map[string]string{}
	for _, r := range repos {
		byPath[r.Repo] = r.ID
	}
	seenStarts := map[string]bool{}
	after := ""
	for {
		page, err := ro.ListEpisodeStartSummaries(ctx, after, store.MaxOverlayPage)
		if err != nil {
			return facts, err
		}
		for _, s := range page {
			canon, ok := e.canonCache[s.Repo]
			if !ok {
				if len(e.canonCache) >= 4096 {
					e.canonCache = map[string]string{}
				}
				canon = e.canonical(s.Repo)
				e.canonCache[s.Repo] = canon
			}
			var lastRun *surface.LaunchResult
			if !s.RunEndedAt.IsZero() {
				lastRun = &surface.LaunchResult{EndedAt: s.RunEndedAt.Format(time.RFC3339), Failed: s.RunFailed}
			}
			seenStarts[s.Episode] = true
			facts.Starts = append(facts.Starts, surfacefollow.StartFact{AppName: s.AppName, AppVersion: s.AppVersion, Episode: s.Episode, RepoID: byPath[canon],
				StartedAt: s.StartedAt, BaseSHA: s.BaseSHA, Branch: s.Branch, Agent: s.Agent, Model: s.Model,
				TaskTitle: s.TaskTitle, LastExpiry: lastScheduledExpiry(s), LastRun: lastRun})
			after = s.Episode
		}
		if len(page) < store.MaxOverlayPage {
			break
		}
		if len(facts.Starts) >= surfacefollow.MaxOverlayStarts {
			facts.Incomplete = append(facts.Incomplete, surfacefollow.ReasonStartBound)
			break
		}
	}
	if len(facts.Starts) < surfacefollow.MaxOverlayStarts {
		afterMR := ""
		for {
			page, err := ro.ListConsumedMintRequestStartSummaries(ctx, afterMR, store.MaxOverlayPage)
			if err != nil {
				return facts, err
			}
			for _, s := range page {
				afterMR = s.Episode
				if seenStarts[s.Episode] {
					continue
				}
				canon, ok := e.canonCache[s.Repo]
				if !ok {
					if len(e.canonCache) >= 4096 {
						e.canonCache = map[string]string{}
					}
					canon = e.canonical(s.Repo)
					e.canonCache[s.Repo] = canon
				}
				seenStarts[s.Episode] = true
				facts.Starts = append(facts.Starts, surfacefollow.StartFact{Episode: s.Episode, RepoID: byPath[canon],
					StartedAt: s.StartedAt, Branch: s.Branch, Agent: s.Agent, Model: s.Model, LastExpiry: lastScheduledExpiry(s)})
				if len(facts.Starts) >= surfacefollow.MaxOverlayStarts {
					facts.Incomplete = append(facts.Incomplete, surfacefollow.ReasonStartBound)
					break
				}
			}
			if len(page) < store.MaxOverlayPage || len(facts.Starts) >= surfacefollow.MaxOverlayStarts {
				break
			}
		}
	}

	// Finish lookups: live sessions first, newest next.
	live := map[string]bool{}
	for _, s := range facts.Sessions {
		if now.Unix() < s.ExpiresAt {
			live[s.Episode] = true
		}
	}
	lookups := append([]surfacefollow.StartFact(nil), facts.Starts...)
	sort.SliceStable(lookups, func(i, j int) bool {
		if live[lookups[i].Episode] != live[lookups[j].Episode] {
			return live[lookups[i].Episode]
		}
		return lookups[i].StartedAt > lookups[j].StartedAt
	})
	if len(lookups) > surfacefollow.MaxFinishLookups {
		lookups = lookups[:surfacefollow.MaxFinishLookups]
		facts.Incomplete = append(facts.Incomplete, surfacefollow.ReasonFinishBound)
	}
	for _, s := range lookups {
		f, err := e.trustedFinish(ctx, s.Episode)
		if err != nil {
			return facts, err
		}
		if f != nil {
			facts.Finishes[s.Episode] = *f
		}
	}
	facts.Costs = e.readEpisodeCosts(ctx, seenStarts)
	return facts, nil
}

// readEpisodeCosts aggregates optional cost telemetry from world/task-outcome/v1
// objects belonging to any episode in wanted, in a single bounded store scan.
func (e *followEpisodes) readEpisodeCosts(ctx context.Context, wanted map[string]bool) map[string]*surface.EpisodeCost {
	if len(wanted) == 0 || e.finishes == nil {
		return nil
	}
	scanner, ok := e.finishes.(outcomeCostScanner)
	if !ok {
		return nil
	}
	seen := make(map[hashref.HashRef]struct{})
	agg := make(map[string]*OutcomeCost)
	after := ""
	scanned := 0
	for scanned < reportOutcomeScanMax {
		if ctx != nil && ctx.Err() != nil {
			break
		}
		pageSize := store.MaxSemanticIDPage
		if rem := reportOutcomeScanMax - scanned; rem < pageSize {
			pageSize = rem
		}
		page, err := scanner.ObjectsBySemanticID(ctx, taskOutcomeV1, after, pageSize)
		if err != nil || len(page) == 0 {
			break
		}
		for _, obj := range page {
			after = obj.Hash.String()
			scanned++
			if _, dup := seen[obj.Hash]; dup {
				continue
			}
			seen[obj.Hash] = struct{}{}
			if len(obj.Payload) == 0 {
				var found bool
				obj, found, err = e.finishes.GetObject(ctx, obj.Hash)
				if err != nil || !found {
					continue
				}
			}
			if obj.SemanticID != taskOutcomeV1 {
				continue
			}
			var o struct {
				EpisodeID string       `json:"episodeId"`
				Cost      *OutcomeCost `json:"cost"`
			}
			if json.Unmarshal(obj.Payload, &o) != nil || o.Cost == nil || !wanted[o.EpisodeID] {
				continue
			}
			if o.Cost.Validate() != nil {
				continue
			}
			cur, exists := agg[o.EpisodeID]
			if !exists {
				cp := *o.Cost
				agg[o.EpisodeID] = &cp
				continue
			}
			cur.TokensIn += o.Cost.TokensIn
			cur.TokensOut += o.Cost.TokensOut
			cur.TokensCached += o.Cost.TokensCached
			cur.ModelCalls += o.Cost.ModelCalls
			cur.ListPriceUSD += o.Cost.ListPriceUSD
			cur.BilledUSD += o.Cost.BilledUSD
			if o.Cost.GradingCostUSD != nil {
				if cur.GradingCostUSD == nil {
					v := *o.Cost.GradingCostUSD
					cur.GradingCostUSD = &v
				} else {
					*cur.GradingCostUSD += *o.Cost.GradingCostUSD
				}
			}
			if o.Cost.BillingSource != "" {
				if cur.BillingSource == "" {
					cur.BillingSource = o.Cost.BillingSource
				} else if cur.BillingSource != o.Cost.BillingSource {
					cur.BillingSource = "unknown"
				}
			}
		}
		if len(page) < pageSize {
			break
		}
	}
	if len(agg) == 0 {
		return nil
	}
	out := make(map[string]*surface.EpisodeCost, len(agg))
	for ep, c := range agg {
		out[ep] = episodeCostSummary(c)
	}
	return out
}

// trustedFinish returns the episode's current finish record only when the
// operator route wrote it. Any other object under the head is not a finish.
func (e *followEpisodes) trustedFinish(ctx context.Context, episode string) (*surfacefollow.FinishFact, error) {
	if e.finishes == nil {
		return nil, nil
	}
	ref, ok, err := e.finishes.GetRegistryHead(ctx, finishHead(episode))
	if err != nil || !ok {
		return nil, err
	}
	if f, ok := e.finishCache[ref]; ok {
		return f, nil
	}
	obj, ok, err := e.finishes.GetObject(ctx, ref)
	if err != nil {
		return nil, err
	}
	var fact *surfacefollow.FinishFact
	var record EpisodeFinish
	if ok && obj.SemanticID == EpisodeFinishV1 && obj.Provenance == finishProvenance &&
		json.Unmarshal(obj.Payload, &record) == nil && record.Episode == episode {
		switch record.Outcome {
		case "done", "push-failed", "pr-failed", "ambiguous":
			fact = &surfacefollow.FinishFact{Outcome: record.Outcome, Branch: record.Branch, Commit: record.Commit, PR: record.PR.Number}
		}
	}
	if !ok {
		return nil, nil
	}
	if len(e.finishCache) >= 4096 {
		e.finishCache = map[hashref.HashRef]*surfacefollow.FinishFact{}
	}
	// Objects are content-addressed, so a ref's verdict never changes.
	e.finishCache[ref] = fact
	return fact, nil
}

// readCredentialsBlocked populates dst with per-episode operator waits from the
// credentials store (pending mint approvals, pending finish confirmations, and
// pending operator actions). Older schemas lacking a table are skipped cleanly.
func readCredentialsBlocked(ctx context.Context, ro *store.Credentials, now int64, dst map[string]surface.BlockedReason) {
	if ro == nil || dst == nil {
		return
	}
	if pending, err := ro.PendingMintRequests(ctx, now, store.MaxPendingMintRequests); err == nil {
		for _, row := range pending {
			if row.EpisodeID == "" {
				continue
			}
			rec, _, err := ro.SurfaceApproval(ctx, row.RequestID)
			if err == nil && rec.Approver != "" {
				continue // already approved on surface; waiting on minter
			}
			dst[row.EpisodeID] = surface.MergeBlockedReason(dst[row.EpisodeID], surface.BlockedReasonApproval)
		}
	}
	if verbs, err := ro.PendingVerbRequests(ctx, now, store.MaxPendingVerbRequests); err == nil {
		for _, row := range verbs {
			if row.EpisodeID != "" {
				dst[row.EpisodeID] = surface.MergeBlockedReason(dst[row.EpisodeID], surface.BlockedReasonConfirmation)
			}
		}
	}
	if actions, err := ro.PendingOperatorActions(ctx, now); err == nil {
		for _, row := range actions {
			if row.Episode == "" {
				continue
			}
			reason := surface.BlockedReasonApproval
			if row.Kind == "finish" {
				reason = surface.BlockedReasonConfirmation
			}
			dst[row.Episode] = surface.MergeBlockedReason(dst[row.Episode], reason)
		}
	}
}
