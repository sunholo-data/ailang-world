package daemon

import (
	"context"
	"encoding/json"
	"errors"
	"os"
	"sort"
	"strings"
	"time"

	"github.com/sunholo-data/ailang-world/host/broker"
	"github.com/sunholo-data/ailang-world/host/coordinator"
	"github.com/sunholo-data/ailang-world/host/hashref"
	"github.com/sunholo-data/ailang-world/host/store"
)

const (
	episodeScope              = "episode"
	episodeContextUnavailable = "EpisodeContextUnavailable"
	episodeArgsRefused        = "EpisodeContextArgumentsRefused"
	noEpisodeBaseRefusal      = "NoEpisodeBaseRefusal"
	episodeStoreBudget        = 10 * time.Second
	episodeDiffBudget         = 30 * time.Second
)

type workspaceReadRouter struct {
	worktree broker.Handler
	episode  broker.Handler
	history  broker.Handler
}

func (r workspaceReadRouter) Execute(ctx context.Context, req broker.EffectRequest, payload []byte) ([]byte, error) {
	switch req.Scope {
	case broker.WorkspaceScope:
		return r.worktree.Execute(ctx, req, payload)
	case episodeScope:
		return r.episode.Execute(ctx, req, payload)
	case historyScope:
		return r.history.Execute(ctx, req, payload)
	default:
		return nil, &broker.AilangToolRefusalError{Effect: req.Effect, Why: "scope is outside the Workspace.Read router"}
	}
}

type episodeContextHandler struct {
	d       *Daemon
	episode string
	root    string
}

func (h episodeContextHandler) Execute(ctx context.Context, req broker.EffectRequest, payload []byte) ([]byte, error) {
	refusal := &broker.AilangToolRefusalError{Effect: req.Effect}
	if req.Effect != broker.EffectWorkspaceRead || req.Scope != episodeScope {
		refusal.Why = "effect or scope outside episode context"
		return episodeContextRefused(refusal)
	}
	fields, err := broker.DecodeToolPayloadObject(payload)
	if err != nil || json.Unmarshal(fields["op"], &refusal.Op) != nil {
		refusal.Why = "op is required on a JSON object and must be a string"
		return episodeContextRefused(refusal)
	}
	delete(fields, "op")
	switch refusal.Op {
	case "episode_status":
		for key := range fields {
			if !episodeStatusArgumentOK(key) {
				refusal.Why = episodeArgsRefused
				return episodeContextRefused(refusal)
			}
		}
		result, err := h.status(ctx, req.Now)
		if err != nil {
			refusal.Why = episodeContextUnavailable
			return episodeContextRefused(refusal)
		}
		return json.Marshal(result)
	case "workspace_diff":
		return h.diff(ctx, fields, refusal)
	case "world_status":
		return h.worldStatus(ctx, req.Now, fields, refusal)
	default:
		refusal.Why = "not in this effect's op allowlist"
		return episodeContextRefused(refusal)
	}
}

func episodeContextRefused(refusal *broker.AilangToolRefusalError) ([]byte, error) {
	return nil, &broker.HandlerFailure{Class: broker.FailEpisodeContext, Detail: refusal.Why, Err: refusal}
}

func episodeStatusArgumentOK(string) bool           { return false }
func workspaceDiffArgumentOK(key string) bool       { return key == "path" || key == "max_chars" }
func episodeBudgetLeft(budget, spent int64) int64   { return max(budget-spent, 0) }
func episodeGrantLive(now, expiresAt int64) bool    { return now >= 0 && now < expiresAt }
func episodeSecondsLeft(now, expiresAt int64) int64 { return max(expiresAt-now, 0) }

type episodeStatusStart struct {
	StartedAt string          `json:"started_at"`
	Branch    string          `json:"branch"`
	Base      store.StartBase `json:"base"`
	Agent     string          `json:"agent"`
	Model     string          `json:"model"`
	TTL       int64           `json:"ttl_s"`
	Checks    []string        `json:"checks"`
}

type episodeStatusGrant struct {
	Effect string `json:"effect"`
	Scope  string `json:"scope"`
	Budget int64  `json:"budget"`
	Spent  int64  `json:"spent"`
	Left   int64  `json:"left"`
}

type episodeStatusSessionReason string

const malformedSessionGrants episodeStatusSessionReason = "MalformedSessionGrants"

type episodeStatusSession struct {
	CreatedAt   int64                      `json:"created_at"`
	ExpiresAt   int64                      `json:"expires_at"`
	SecondsLeft int64                      `json:"seconds_left"`
	Grants      []episodeStatusGrant       `json:"grants"`
	Reason      episodeStatusSessionReason `json:"reason,omitempty"`
}

type episodeStatusFinish struct {
	Outcome    string   `json:"outcome"`
	Commit     string   `json:"commit"`
	PR         FinishPR `json:"pr"`
	FinishedAt string   `json:"finished_at"`
}

type episodeStatusResult struct {
	OK       bool                   `json:"ok"`
	Start    *episodeStatusStart    `json:"start"`
	Note     string                 `json:"note,omitempty"`
	Sessions []episodeStatusSession `json:"sessions"`
	Finish   *episodeStatusFinish   `json:"finish,omitempty"`
}

func episodeStartSummary(start *store.EpisodeStart) *episodeStatusStart {
	checks := make([]string, 0, len(start.Checks))
	for _, check := range start.Checks {
		checks = append(checks, check.Name)
	}
	return &episodeStatusStart{StartedAt: start.StartedAt, Branch: start.Branch, Base: start.Base,
		Agent: start.Agent, Model: start.Model, TTL: start.TTLS, Checks: checks}
}

func (h episodeContextHandler) status(ctx context.Context, now int64) (episodeStatusResult, error) {
	ctx, cancel := context.WithTimeout(ctx, episodeStoreBudget)
	defer cancel()
	out := episodeStatusResult{OK: true, Sessions: []episodeStatusSession{}}
	if err := ctx.Err(); err != nil {
		return episodeStatusResult{}, err
	}
	start, err := h.d.readEpisodeStart(ctx, h.episode)
	if err != nil {
		return episodeStatusResult{}, err
	}
	if start != nil {
		out.Start = episodeStartSummary(start)
	} else {
		out.Note = "No episode start record is available."
	}
	finish, err := h.d.readEpisodeFinish(ctx, h.episode)
	if err != nil {
		return episodeStatusResult{}, err
	}
	if finish != nil {
		out.Finish = &episodeStatusFinish{Outcome: finish.Outcome, Commit: finish.Commit, PR: finish.PR, FinishedAt: finish.FinishedAt}
	}
	spend, err := h.d.store.EffectSpend(ctx, h.episode)
	if err != nil {
		return episodeStatusResult{}, err
	}
	if h.d.credentialsPath == "" {
		return out, nil
	}
	credentials, err := store.OpenCredentialsReadOnly(h.d.credentialsPath)
	if errors.Is(err, os.ErrNotExist) {
		return out, nil
	}
	if err != nil {
		return episodeStatusResult{}, err
	}
	defer func() { _ = credentials.Close() }()
	sessions, err := credentials.ListEpisodeSessions(ctx, h.episode)
	if err != nil {
		return episodeStatusResult{}, err
	}
	for _, row := range sessions {
		if !episodeGrantLive(now, row.ExpiresAt) {
			continue
		}
		session := episodeStatusSession{CreatedAt: row.CreatedAt, ExpiresAt: row.ExpiresAt,
			SecondsLeft: episodeSecondsLeft(now, row.ExpiresAt), Grants: []episodeStatusGrant{}}
		var grants []broker.Capability
		if err := json.Unmarshal([]byte(row.GrantsJSON), &grants); err != nil {
			session.Reason = malformedSessionGrants
			grants = nil
		}
		for _, grant := range grants {
			if episodeGrantLive(now, grant.ExpiresAt) {
				spent := spend[store.EffectKey{Effect: grant.Effect, Scope: grant.Scope}]
				session.Grants = append(session.Grants, episodeStatusGrant{
					Effect: grant.Effect, Scope: grant.Scope, Budget: grant.Budget,
					Spent: spent, Left: episodeBudgetLeft(grant.Budget, spent),
				})
			}
		}
		out.Sessions = append(out.Sessions, session)
	}
	return out, nil
}

func (h episodeContextHandler) diff(ctx context.Context, fields map[string]json.RawMessage, refusal *broker.AilangToolRefusalError) ([]byte, error) {
	caps := broker.WorktreeDiffCaps{MaxChars: broker.WorktreeDiffDefaultMaxChars}
	var path *string
	for key, raw := range fields {
		if !workspaceDiffArgumentOK(key) {
			refusal.Why = episodeArgsRefused
			return episodeContextRefused(refusal)
		}
		if key == "path" {
			if json.Unmarshal(raw, &path) != nil || path == nil {
				refusal.Why = episodeArgsRefused
				return episodeContextRefused(refusal)
			}
		} else {
			var limit *int
			if json.Unmarshal(raw, &limit) != nil || limit == nil {
				refusal.Why = episodeArgsRefused
				return episodeContextRefused(refusal)
			}
			caps.MaxChars = *limit
		}
	}

	ctx, cancel := context.WithTimeout(ctx, episodeDiffBudget)
	defer cancel()
	start, err := h.d.readEpisodeStart(ctx, h.episode)
	if err != nil {
		refusal.Why = episodeContextUnavailable
		return episodeContextRefused(refusal)
	}
	if start == nil {
		refusal.Why = noEpisodeBaseRefusal
		return episodeContextRefused(refusal)
	}
	result, err := broker.WorktreeDiff(ctx, h.root, start.Base.SHA, path, caps)
	if err != nil {
		refusal.Why = err.Error()
		return episodeContextRefused(refusal)
	}
	return json.Marshal(struct {
		OK bool `json:"ok"`
		broker.WorktreeDiffResult
	}{true, result})
}

func (h episodeContextHandler) worldStatus(ctx context.Context, now int64, fields map[string]json.RawMessage, refusal *broker.AilangToolRefusalError) ([]byte, error) {
	recentLimit := broker.WorldStatusDefaultRecentLimit
	var declaredOutputs []string
	for key, raw := range fields {
		if !broker.WorldStatusArgumentOK(key) {
			refusal.Why = episodeArgsRefused
			return episodeContextRefused(refusal)
		}
		if key == "declared_outputs" {
			var list *[]string
			if json.Unmarshal(raw, &list) != nil || list == nil {
				refusal.Why = episodeArgsRefused
				return episodeContextRefused(refusal)
			}
			if !broker.WorldStatusDeclaredOutputsCountOK(len(*list)) {
				refusal.Why = episodeArgsRefused
				return episodeContextRefused(refusal)
			}
			for _, p := range *list {
				if !broker.WorldStatusPathOK(p) {
					refusal.Why = broker.ErrWorldStatusBadPath.Error()
					return episodeContextRefused(refusal)
				}
			}
			declaredOutputs = *list
		} else {
			var limit *int
			if json.Unmarshal(raw, &limit) != nil || limit == nil || !broker.WorldStatusRecentLimitOK(*limit) {
				refusal.Why = episodeArgsRefused
				return episodeContextRefused(refusal)
			}
			recentLimit = *limit
		}
	}

	storeCtx, cancel := context.WithTimeout(ctx, episodeStoreBudget)
	defer cancel()
	if err := storeCtx.Err(); err != nil {
		refusal.Why = episodeContextUnavailable
		return episodeContextRefused(refusal)
	}
	budgets, err := h.worldStatusBudgets(storeCtx, now)
	if err != nil {
		refusal.Why = episodeContextUnavailable
		return episodeContextRefused(refusal)
	}
	anomalies, err := h.worldStatusAnomalies(storeCtx, recentLimit)
	if err != nil {
		refusal.Why = episodeContextUnavailable
		return episodeContextRefused(refusal)
	}

	diffCtx, diffCancel := context.WithTimeout(ctx, episodeDiffBudget)
	defer diffCancel()
	_, raw, err := broker.BuildWorldStatus(diffCtx, broker.WorldStatusRequest{
		Episode:         h.episode,
		Root:            h.root,
		Budgets:         budgets,
		DeclaredOutputs: declaredOutputs,
		RecentLimit:     recentLimit,
		Anomalies:       anomalies,
	})
	if err != nil {
		refusal.Why = err.Error()
		return episodeContextRefused(refusal)
	}
	return raw, nil
}

func (h episodeContextHandler) worldStatusBudgets(ctx context.Context, now int64) ([]broker.WorldStatusBudget, error) {
	spend, err := h.d.store.EffectSpend(ctx, h.episode)
	if err != nil {
		return nil, err
	}
	if h.d.credentialsPath == "" {
		return []broker.WorldStatusBudget{}, nil
	}
	credentials, err := store.OpenCredentialsReadOnly(h.d.credentialsPath)
	if errors.Is(err, os.ErrNotExist) {
		return []broker.WorldStatusBudget{}, nil
	}
	if err != nil {
		return nil, err
	}
	defer func() { _ = credentials.Close() }()
	sessions, err := credentials.ListEpisodeSessions(ctx, h.episode)
	if err != nil {
		return nil, err
	}
	byKey := map[store.EffectKey]broker.WorldStatusBudget{}
	for _, row := range sessions {
		if !episodeGrantLive(now, row.ExpiresAt) {
			continue
		}
		var grants []broker.Capability
		if err := json.Unmarshal([]byte(row.GrantsJSON), &grants); err != nil {
			continue
		}
		for _, grant := range grants {
			if !episodeGrantLive(now, grant.ExpiresAt) {
				continue
			}
			k := store.EffectKey{Effect: grant.Effect, Scope: grant.Scope}
			spent := spend[k]
			byKey[k] = broker.WorldStatusBudget{
				Effect: grant.Effect,
				Scope:  grant.Scope,
				Budget: grant.Budget,
				Spent:  spent,
				Left:   episodeBudgetLeft(grant.Budget, spent),
			}
		}
	}
	out := make([]broker.WorldStatusBudget, 0, len(byKey))
	for _, b := range byKey {
		out = append(out, b)
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].Effect != out[j].Effect {
			return out[i].Effect < out[j].Effect
		}
		return out[i].Scope < out[j].Scope
	})
	return out, nil
}

func (h episodeContextHandler) worldStatusAnomalies(ctx context.Context, recentLimit int) (broker.WorldStatusAnomalies, error) {
	out := broker.WorldStatusAnomalies{Window: recentLimit}
	if h.d.intents == nil || h.d.reads == nil {
		return out, nil
	}
	type entryRec struct {
		rev        int64
		semanticID string
		rec        reportRecord
	}
	var entries []entryRec
	for _, surface := range reportSurfaces {
		prefix := string(surface) + ":" + h.episode + ":"
		after := int64(0)
		for {
			page, err := h.d.intents.InvocationIntents(ctx, prefix, after, reportIntentPage)
			if err != nil {
				return broker.WorldStatusAnomalies{}, err
			}
			for _, it := range page {
				after = it.Seq
				if it.Outcome == nil {
					continue
				}
				recObj, ok, err := h.d.reads.GetObject(ctx, it.Intent.TransitionRef)
				if err != nil {
					return broker.WorldStatusAnomalies{}, err
				}
				if !ok || (recObj.SemanticID != coordinator.RecordV1 && recObj.SemanticID != coordinator.RecordV2) {
					continue
				}
				var rec reportRecord
				if json.Unmarshal(recObj.Payload, &rec) != nil || rec.EpisodeID != h.episode {
					continue
				}
				w, ok, err := h.d.reads.GetWorld(ctx, it.Outcome.ResultRef)
				if err != nil {
					return broker.WorldStatusAnomalies{}, err
				}
				if !ok {
					continue
				}
				entries = append(entries, entryRec{rev: w.Revision, semanticID: recObj.SemanticID, rec: rec})
			}
			if len(page) < reportIntentPage {
				break
			}
		}
	}
	sort.Slice(entries, func(i, j int) bool { return entries[i].rev > entries[j].rev })
	if len(entries) > recentLimit {
		entries = entries[:recentLimit]
	}
	out.Scanned = len(entries)
	for _, e := range entries {
		if e.semanticID != coordinator.RecordV2 {
			continue
		}
		var timedOut, nonZero, refused bool
		if len(e.rec.Effects) == 0 {
			if e.rec.Plan != "" {
				if ref, err := hashref.Parse(e.rec.Plan); err == nil {
					if obj, ok, err := h.d.reads.GetObject(ctx, ref); err == nil && ok {
						var plan struct {
							Result struct {
								OK      *bool  `json:"ok"`
								Refused string `json:"refused"`
							} `json:"result"`
						}
						if json.Unmarshal(obj.Payload, &plan) == nil && (plan.Result.Refused != "" || (plan.Result.OK != nil && !*plan.Result.OK)) {
							refused = true
						}
					}
				}
			}
		}
		for _, text := range e.rec.Effects {
			ref, err := hashref.Parse(text)
			if err != nil {
				continue
			}
			obj, ok, err := h.d.reads.GetObject(ctx, ref)
			if err != nil || !ok || obj.SemanticID != broker.EffectRecordV1 {
				continue
			}
			d, err := broker.DecodeRecord(obj.Payload)
			if err != nil {
				continue
			}
			if !d.Allowed {
				refused = true
			}
			if d.Failed {
				low := strings.ToLower(d.Failure)
				if strings.Contains(low, "timed out") || strings.Contains(low, "timeout") {
					timedOut = true
				}
				if strings.HasPrefix(d.Failure, broker.FailEpisodeContext+":") || strings.HasPrefix(d.Failure, broker.FailPackageScopeDenied+":") {
					refused = true
				}
			}
			if d.Allowed && !d.Failed && !d.ResultRef.IsZero() {
				resObj, ok, err := h.d.reads.GetObject(ctx, d.ResultRef)
				if err == nil && ok {
					var res struct {
						OK       *bool  `json:"ok"`
						Refused  string `json:"refused"`
						ExitCode *int   `json:"exit_code"`
						TimedOut bool   `json:"timed_out"`
					}
					if json.Unmarshal(resObj.Payload, &res) == nil {
						if res.TimedOut {
							timedOut = true
						}
						if res.ExitCode != nil && *res.ExitCode != 0 {
							nonZero = true
						}
						if res.Refused != "" || (res.OK != nil && !*res.OK && res.ExitCode == nil && !res.TimedOut) {
							refused = true
						}
					}
				}
			}
		}
		if timedOut {
			out.Timeouts++
		}
		if nonZero {
			out.NonZeroExits++
		}
		if refused {
			out.PolicyRefusals++
		}
	}
	return out, nil
}
