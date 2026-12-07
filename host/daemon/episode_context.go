package daemon

import (
	"context"
	"encoding/json"
	"errors"
	"os"
	"time"

	"github.com/sunholo-data/ailang-world/host/broker"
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
