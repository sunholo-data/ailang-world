package daemon

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"path/filepath"
	"sort"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	"github.com/sunholo-data/ailang-world/host/broker"
	"github.com/sunholo-data/ailang-world/host/hashref"
	"github.com/sunholo-data/ailang-world/host/store"
	"github.com/sunholo-data/ailang-world/host/surface"
)

const (
	episodeLiveSchema       = "world/surface-episode-live/v1"
	episodeLiveNoteSchema   = "world/surface-episode-live-note/v1"
	EpisodeNoteV1           = "world/episode-note/v1"
	episodeNoteProvenance   = "surface:operator-note"
	maxEpisodeNoteBodyBytes = 8 << 10
	maxEpisodeNoteBytes     = 4000
	maxLiveFeedEntries      = 200
	maxLiveFeedNotes        = 100
	maxLiveEffectReceipts   = 256
	liveWorkingWindow       = 2 * time.Minute
)

type surfaceEpisodeLive struct {
	Schema       string          `json:"schema"`
	Episode      string          `json:"episode"`
	SourceState  string          `json:"sourceState,omitempty"`
	Agent        string          `json:"agent,omitempty"`
	Model        string          `json:"model,omitempty"`
	AgentState   string          `json:"agentState"` // "working", "waiting-approval", "idle", "finished", "expired"
	Live         bool            `json:"live"`
	StartedAt    string          `json:"startedAt,omitempty"`
	CallCount    int             `json:"callCount"`
	NoteCount    int             `json:"noteCount"`
	PendingCount int             `json:"pendingCount"`
	Truncated    bool            `json:"truncated,omitempty"`
	Entries      []liveFeedEntry `json:"entries"`
	UpdatedAt    string          `json:"updatedAt"`
}

type liveFeedEntry struct {
	ID      string `json:"id"`
	Kind    string `json:"kind"`  // "start", "resume", "tool", "effect", "approval-pending", "decision", "note", "finish"
	Actor   string `json:"actor"` // "agent", "human", "world"
	At      string `json:"at"`
	Entry   int64  `json:"entry,omitempty"`
	Title   string `json:"title"`
	Summary string `json:"summary,omitempty"`
	Tool    string `json:"tool,omitempty"`
	Target  string `json:"target,omitempty"`
	Status  string `json:"status,omitempty"`
	Reason  string `json:"reason,omitempty"`
	Detail  string `json:"detail,omitempty"`
	Surface string `json:"surface,omitempty"`
	Ref     string `json:"ref,omitempty"`
}

type episodeNote struct {
	Episode        string              `json:"episode"`
	Message        string              `json:"message"`
	CreatedAt      string              `json:"createdAt"`
	Actor          string              `json:"actor"`
	Previous       string              `json:"previous,omitempty"`
	Kind           string              `json:"kind,omitempty"`
	EvidenceDigest string              `json:"evidenceDigest,omitempty"`
	EvidenceRefs   []reviewEvidenceRef `json:"evidenceRefs,omitempty"`
}

type episodeLiveNoteRequest struct {
	Episode string `json:"episode"`
	Message string `json:"message"`
}

type episodeLiveNoteResponse struct {
	Schema  string        `json:"schema"`
	Episode string        `json:"episode"`
	NoteRef string        `json:"noteRef"`
	Entry   liveFeedEntry `json:"entry"`
}

func episodeNotesHead(episode string) string { return "world/episode-notes/" + episode }

func sanitizeLiveNoteText(raw string) string {
	scrubbed := scrubConversationText(raw)
	scrubbed = strings.ReplaceAll(scrubbed, "\r\n", "\n")
	scrubbed = strings.ReplaceAll(scrubbed, "\r", "\n")
	var b strings.Builder
	b.Grow(len(scrubbed))
	for _, r := range scrubbed {
		switch {
		case r == '\n':
			b.WriteByte('\n')
		case r == '\t':
			b.WriteByte(' ')
		case unicode.IsControl(r) || !utf8.ValidRune(r):
			continue
		default:
			b.WriteRune(r)
		}
	}
	return strings.TrimSpace(b.String())
}

// resolveSurfaceLiveEpisode resolves an episode from either ?episode=<ep> or
// ?brane=<brane>&at=<at>. In follow mode, episodes outside configured repos are refused.
func (d *Daemon) resolveSurfaceLiveEpisode(ctx context.Context, q url.Values) (*store.EpisodeStart, string, time.Time, int, string) {
	if len(q) == 1 && len(q["episode"]) == 1 {
		ep := q.Get("episode")
		if !surface.EpisodeGrammar.MatchString(ep) {
			return nil, "", time.Time{}, http.StatusBadRequest, "expected a valid episode id"
		}
		start, err := d.readEpisodeStart(ctx, ep)
		if err != nil {
			if ctx.Err() != nil {
				return nil, "", time.Time{}, http.StatusServiceUnavailable, "episode live feed could not be read"
			}
			return nil, "", time.Time{}, http.StatusNotFound, "no verified episode for this id"
		}
		if start == nil || start.Episode != ep {
			return nil, "", time.Time{}, http.StatusNotFound, "no verified episode for this id"
		}
		if d.follow != nil {
			if !d.followOwnsRepo(start.Repo) {
				return nil, "", time.Time{}, http.StatusNotFound, "no verified episode for this id"
			}
		}
		return start, "", time.Time{}, http.StatusOK, ""
	}
	if len(q) == 2 && len(q["brane"]) == 1 && len(q["at"]) == 1 {
		if d.follow == nil {
			return nil, "", time.Time{}, http.StatusNotFound, "no verified episode for this state"
		}
		env := d.followSnapshot().Envelope
		selection, through, err := selectSurfaceEpisode(env, q.Get("brane"), q.Get("at"), time.Now())
		if errors.Is(err, errSurfaceEpisodeAddress) {
			return nil, "", time.Time{}, http.StatusBadRequest, errSurfaceEpisodeAddress.Error()
		}
		if err != nil {
			return nil, "", time.Time{}, http.StatusNotFound, "no verified episode for this state"
		}
		start := d.readFollowEpisodeStart(ctx, env, selection)
		if start == nil && ctx.Err() != nil {
			return nil, "", time.Time{}, http.StatusServiceUnavailable, "episode live feed could not be read"
		}
		if start == nil {
			return nil, "", time.Time{}, http.StatusNotFound, "no verified episode for this state"
		}
		return start, selection.Front.ID, through, http.StatusOK, ""
	}
	return nil, "", time.Time{}, http.StatusBadRequest, "expected episode or brane and state"
}

func (d *Daemon) followOwnsRepo(repo string) bool {
	if d.follow == nil || !filepath.IsAbs(repo) {
		return false
	}
	canon := canonicalRepo(repo)
	for _, r := range d.follow.config.Repos {
		if r.Repo == canon {
			return true
		}
	}
	return false
}

// handleSurfaceEpisodeLive serves GET /surface/episode-live.json (row 206).
// Every entry is derived from World's own committed store and credentials records:
// never terminal scraping, never raw secrets or session tokens.
func (d *Daemon) handleSurfaceEpisodeLive(w http.ResponseWriter, r *http.Request, _ []string) {
	refuse := func(status int, reason string) {
		d.writeSurfaceJSON(w, r, status, episodeLiveSchema, surfaceReason{Schema: episodeLiveSchema, Reason: reason})
	}
	if len(r.URL.RawQuery) > 2048 {
		refuse(http.StatusBadRequest, "expected episode or brane and state")
		return
	}
	q, err := url.ParseQuery(r.URL.RawQuery)
	if err != nil {
		refuse(http.StatusBadRequest, "expected episode or brane and state")
		return
	}
	if d.follow != nil {
		if d.follow.liveReads.Add(1) > 4 {
			d.follow.liveReads.Add(-1)
			refuse(http.StatusServiceUnavailable, "episode live feed is busy")
			return
		}
		defer d.follow.liveReads.Add(-1)
	}
	ctx, cancel := d.readCtx(r)
	defer cancel()
	start, sourceState, through, status, reason := d.resolveSurfaceLiveEpisode(ctx, q)
	if status != http.StatusOK {
		refuse(status, reason)
		return
	}
	now := time.Unix(d.approveNow(), 0).UTC()
	out := d.buildSurfaceEpisodeLive(ctx, start, sourceState, through, now)
	d.writeSurfaceJSON(w, r, http.StatusOK, episodeLiveSchema, out)
}

func (d *Daemon) buildSurfaceEpisodeLive(ctx context.Context, start *store.EpisodeStart, sourceState string, through, now time.Time) surfaceEpisodeLive {
	episode := start.Episode
	out := surfaceEpisodeLive{
		Schema:      episodeLiveSchema,
		Episode:     episode,
		SourceState: sourceState,
		Agent:       surface.SanitizeOpenText(start.Agent, 64),
		Model:       surface.SanitizeOpenText(start.Model, 96),
		AgentState:  "expired",
		StartedAt:   start.StartedAt,
		Entries:     []liveFeedEntry{},
		UpdatedAt:   now.Format(time.RFC3339),
	}

	var entries []liveFeedEntry
	var lastActivity time.Time
	recordActivity := func(ts string) {
		if t, err := time.Parse(time.RFC3339, ts); err == nil && t.After(lastActivity) {
			lastActivity = t
		}
	}

	// 1. Episode lifecycle (start + session renewals).
	if start.StartedAt != "" {
		summaryParts := []string{}
		if out.Agent != "" {
			if out.Model != "" {
				summaryParts = append(summaryParts, out.Agent+" · "+out.Model)
			} else {
				summaryParts = append(summaryParts, out.Agent)
			}
		}
		if start.Task != nil && strings.TrimSpace(start.Task.Title) != "" {
			summaryParts = append(summaryParts, scrubConversationText(surface.SanitizeOpenText(start.Task.Title, 140)))
		}
		detailParts := []string{}
		if start.Branch != "" {
			detailParts = append(detailParts, "Branch: "+surface.SanitizeOpenText(start.Branch, 120))
		}
		if start.Base.SHA != "" {
			sha := start.Base.SHA
			if len(sha) > 12 {
				sha = sha[:12]
			}
			detailParts = append(detailParts, "Base: "+surface.SanitizeOpenText(sha, 16))
		}
		entries = append(entries, liveFeedEntry{
			ID:      "start:" + episode,
			Kind:    "start",
			Actor:   "human",
			At:      start.StartedAt,
			Title:   "Started episode",
			Summary: strings.Join(summaryParts, " — "),
			Status:  "ok",
			Detail:  strings.Join(detailParts, " · "),
		})
	}
	for i, res := range start.Resumes {
		if res.Failed || res.ResumedAt == "" {
			continue
		}
		if !through.IsZero() {
			if t, err := time.Parse(time.RFC3339, res.ResumedAt); err == nil && t.After(through) {
				continue
			}
		}
		entries = append(entries, liveFeedEntry{
			ID:     fmt.Sprintf("resume:%d", i+1),
			Kind:   "resume",
			Actor:  "human",
			At:     res.ResumedAt,
			Title:  "Renewed session",
			Status: "ok",
		})
	}

	// 2. Active session status and pending mint requests from credentials store.
	sessionLive := false
	pendingCount := 0
	if d.credentialsPath != "" {
		if ro, err := store.OpenCredentialsReadOnly(d.credentialsPath); err == nil {
			defer func() { _ = ro.Close() }()
			if sessions, err := ro.ListSessions(ctx, episode, nodePermissionSessionLimit); err == nil {
				for _, s := range sessions {
					if now.Unix() < s.ExpiresAt {
						sessionLive = true
						break
					}
				}
			}
			if pendingMints, err := ro.PendingMintRequests(ctx, now.Unix(), store.MaxPendingMintRequests); err == nil {
				for _, row := range pendingMints {
					if row.EpisodeID != episode {
						continue
					}
					pendingCount++
					at := time.Unix(row.CreatedAt, 0).UTC().Format(time.RFC3339)
					entries = append(entries, liveFeedEntry{
						ID:      "mint:" + row.RequestID,
						Kind:    "approval-pending",
						Actor:   "world",
						At:      at,
						Title:   "Waiting for mint approval",
						Summary: "Mint request " + row.RequestID,
						Status:  "pending",
						Ref:     "/surface/approve/" + row.RequestID,
						Detail:  fmt.Sprintf("Request %s · expires %s", row.RequestID, time.Unix(row.ExpiresAt, 0).UTC().Format(time.RFC3339)),
					})
				}
			}
		}
	}

	// 3. Committed World tool invocations from journal.
	world := readTrajectoryWorld(ctx, d.intents, d.reads, episode, through)
	out.CallCount = world.Total
	if world.Truncated {
		out.Truncated = true
	}
	for _, call := range world.Calls {
		title := call.Tool
		if call.Target != "" {
			title = call.Tool + " " + call.Target
		}
		detailParts := []string{fmt.Sprintf("Entry #%d", call.Entry)}
		if call.Surface != "" {
			detailParts = append(detailParts, "via "+call.Surface)
		}
		if call.Status != "" {
			detailParts = append(detailParts, "status "+call.Status)
		}
		if call.Target != "" {
			detailParts = append(detailParts, "target "+call.Target)
		}
		if call.Reason != "" {
			detailParts = append(detailParts, "reason "+call.Reason)
		}
		actor := "agent"
		if call.Status == "denied" || call.Status == "refused" {
			actor = "world"
		}
		entries = append(entries, liveFeedEntry{
			ID:      fmt.Sprintf("call:%d", call.Entry),
			Kind:    "tool",
			Actor:   actor,
			At:      call.At,
			Entry:   call.Entry,
			Title:   title,
			Tool:    call.Tool,
			Target:  call.Target,
			Status:  call.Status,
			Reason:  call.Reason,
			Surface: call.Surface,
			Detail:  strings.Join(detailParts, " · "),
		})
		recordActivity(call.At)
	}

	// 4. Effect receipts: surface in-flight, denied, and failed effects explicitly.
	inFlightEffects := 0
	if d.store != nil {
		if receipts, err := d.store.EpisodeEffectReceipts(ctx, episode, maxLiveEffectReceipts); err == nil {
			for i, rec := range receipts {
				if rec.EffectIntent == nil {
					continue
				}
				atTime := time.Unix(rec.EffectIntent.LogicalTime, 0).UTC()
				if !through.IsZero() && atTime.After(through) {
					continue
				}
				at := atTime.Format(time.RFC3339)
				eff := surface.SanitizeOpenText(rec.EffectIntent.Effect, 96)
				scope := surfaceGrantScope(rec.EffectIntent.Scope)
				if rec.EffectOutcome == nil {
					inFlightEffects++
					entries = append(entries, liveFeedEntry{
						ID:     fmt.Sprintf("effect-pending:%d", i),
						Kind:   "effect",
						Actor:  "agent",
						At:     at,
						Title:  "Running " + eff,
						Status: "pending",
						Detail: fmt.Sprintf("Effect %s · scope %s · cost %d", eff, scope, rec.EffectIntent.Cost),
					})
					recordActivity(at)
					continue
				}
				status := rec.EffectOutcome.Status
				var effReason string
				if obj, ok, err := d.store.GetObject(ctx, rec.EffectOutcome.RecordRef); err == nil && ok && obj.SemanticID == broker.EffectRecordV1 {
					if effRec, err := broker.DecodeRecord(obj.Payload); err == nil {
						if !effRec.Allowed {
							status = "denied"
							effReason = sanitizeCallReason(effRec.Denial)
						} else if effRec.Failed {
							effReason = sanitizeCallReason(effRec.Failure)
						}
					}
				}
				switch status {
				case "denied", "failed":
					label := "Blocked " + eff
					if status == "failed" {
						label = "Failed " + eff
					}
					detail := fmt.Sprintf("Effect %s · scope %s · cost %d · status %s", eff, scope, rec.EffectIntent.Cost, status)
					if effReason != "" {
						detail += " · reason " + effReason
					}
					entries = append(entries, liveFeedEntry{
						ID:     fmt.Sprintf("effect-%s:%d", status, i),
						Kind:   "effect",
						Actor:  "world",
						At:     at,
						Title:  label,
						Status: status,
						Reason: effReason,
						Detail: detail,
					})
					recordActivity(at)
				}
			}
		}

		// 5. Pending approval decisions for this episode.
		if page, err := broker.RecentApprovals(ctx, d.store, 40); err == nil {
			for _, sm := range page.Summaries {
				if sm.Status != "pending" {
					continue
				}
				if !approvalMatchesEpisode(sm, episode, start.Branch) {
					continue
				}
				pendingCount++
				eff := surface.SanitizeOpenText(sm.Effect, 96)
				scope := surfaceGrantScope(sm.Scope)
				entries = append(entries, liveFeedEntry{
					ID:      "approval:" + sm.RequestRef,
					Kind:    "approval-pending",
					Actor:   "world",
					At:      now.Format(time.RFC3339),
					Title:   "Waiting for approval: " + eff,
					Summary: "Scope " + scope,
					Status:  "pending",
					Ref:     "/surface/decide/" + sm.RequestRef,
					Detail:  fmt.Sprintf("Request %s · effect %s · scope %s", sm.RequestRef, eff, scope),
				})
			}
		}

		// 6. Recorded human guidance notes (world/episode-note/v1 chain).
		notes, notesTrunc := d.readEpisodeNotes(ctx, episode, through)
		out.NoteCount = len(notes)
		if notesTrunc {
			out.Truncated = true
		}
		entries = append(entries, notes...)

		// 7. Trusted finish record and finish approval decision.
		finish := d.readTrustedEpisodeFinish(ctx, episode)
		if finish != nil {
			if approvalRef, err := hashref.Parse(finish.Approval); err == nil {
				if obj, ok, err := d.store.GetObject(ctx, approvalRef); err == nil && ok && obj.SemanticID == broker.ApprovalDecisionV1 {
					var dec struct {
						Decision string
						Now      int64
					}
					if json.Unmarshal(obj.Payload, &dec) == nil && dec.Decision == "approve" && dec.Now > 0 {
						decAt := time.Unix(dec.Now, 0).UTC().Format(time.RFC3339)
						entries = append(entries, liveFeedEntry{
							ID:     "decision:" + approvalRef.Digest()[:16],
							Kind:   "decision",
							Actor:  "human",
							At:     decAt,
							Title:  "Approved episode finish",
							Status: "approved",
							Ref:    approvalRef.String(),
						})
					}
				}
			}
			finSummary := []string{}
			if finish.PR.Number > 0 {
				finSummary = append(finSummary, fmt.Sprintf("PR #%d", finish.PR.Number))
			}
			if finish.Commit != "" {
				sha := finish.Commit
				if len(sha) > 8 {
					sha = sha[:8]
				}
				finSummary = append(finSummary, "commit "+sha)
			}
			entries = append(entries, liveFeedEntry{
				ID:      "finish:" + episode,
				Kind:    "finish",
				Actor:   "world",
				At:      finish.FinishedAt,
				Title:   "Episode finished (" + surface.SanitizeOpenText(finish.Outcome, 32) + ")",
				Summary: strings.Join(finSummary, " · "),
				Status:  surface.SanitizeOpenText(finish.Outcome, 32),
			})
			if finish.Outcome == "done" {
				sessionLive = false
				out.AgentState = "finished"
			}
		}
	}

	sort.SliceStable(entries, func(i, j int) bool {
		if entries[i].At != entries[j].At {
			return entries[i].At < entries[j].At
		}
		ri, rj := liveKindRank(entries[i].Kind), liveKindRank(entries[j].Kind)
		if ri != rj {
			return ri < rj
		}
		if entries[i].Entry != entries[j].Entry {
			return entries[i].Entry < entries[j].Entry
		}
		return entries[i].ID < entries[j].ID
	})

	if len(entries) > maxLiveFeedEntries {
		entries = entries[len(entries)-maxLiveFeedEntries:]
		out.Truncated = true
	}
	out.Entries = entries
	out.PendingCount = pendingCount

	if out.AgentState != "finished" {
		switch {
		case pendingCount > 0:
			out.AgentState = "waiting-approval"
			out.Live = sessionLive
		case sessionLive:
			out.Live = true
			if inFlightEffects > 0 || (!lastActivity.IsZero() && !now.Before(lastActivity) && now.Sub(lastActivity) <= liveWorkingWindow) {
				out.AgentState = "working"
			} else {
				out.AgentState = "idle"
			}
		default:
			out.AgentState = "expired"
			out.Live = false
		}
	}
	return out
}

func liveKindRank(kind string) int {
	switch kind {
	case "start":
		return 1
	case "resume":
		return 2
	case "note":
		return 3
	case "tool":
		return 4
	case "effect":
		return 5
	case "approval-pending":
		return 6
	case "decision":
		return 7
	case "finish":
		return 8
	default:
		return 9
	}
}

func approvalMatchesEpisode(sm broker.ApprovalSummary, episode, branch string) bool {
	if sm.Requester == episode || strings.HasSuffix(sm.Requester, ":"+episode) {
		return true
	}
	if branch != "" {
		if scope, err := broker.ParseFinishApprovalScope(sm.Scope); err == nil && scope.Head == branch {
			return true
		}
	}
	return false
}

func (d *Daemon) readTrustedEpisodeFinish(ctx context.Context, episode string) *EpisodeFinish {
	if d.store == nil {
		return nil
	}
	ref, ok, err := d.store.GetRegistryHead(ctx, finishHead(episode))
	if err != nil || !ok {
		return nil
	}
	obj, ok, err := d.store.GetObject(ctx, ref)
	if err != nil || !ok || obj.SemanticID != EpisodeFinishV1 || obj.Provenance != finishProvenance {
		return nil
	}
	var record EpisodeFinish
	if json.Unmarshal(obj.Payload, &record) != nil || record.Episode != episode {
		return nil
	}
	return &record
}

func (d *Daemon) readEpisodeNotes(ctx context.Context, episode string, through time.Time) ([]liveFeedEntry, bool) {
	if d.store == nil {
		return nil, false
	}
	head, ok, err := d.store.GetRegistryHead(ctx, episodeNotesHead(episode))
	if err != nil || !ok {
		return nil, false
	}
	var rev []liveFeedEntry
	seen := map[hashref.HashRef]bool{}
	cur := head
	truncated := false
	for !cur.IsZero() {
		if seen[cur] {
			break
		}
		seen[cur] = true
		if len(rev) >= maxLiveFeedNotes {
			truncated = true
			break
		}
		obj, found, err := d.store.GetObject(ctx, cur)
		if err != nil || !found || obj.SemanticID != EpisodeNoteV1 || obj.Provenance != episodeNoteProvenance {
			break
		}
		var note episodeNote
		if json.Unmarshal(obj.Payload, &note) != nil || note.Episode != episode {
			break
		}
		include := true
		if !through.IsZero() {
			if t, err := time.Parse(time.RFC3339, note.CreatedAt); err == nil && t.After(through) {
				include = false
			}
		}
		if include {
			title := "Guidance"
			detail := "Recorded human note (" + EpisodeNoteV1 + ") · " + obj.Hash.String()
			if note.Kind == "change_request" {
				title = "Requested changes"
				detail = formatChangeRequestNoteDetail(obj.Hash.String(), note.EvidenceDigest, len(note.EvidenceRefs))
			}
			rev = append(rev, liveFeedEntry{
				ID:      "note:" + obj.Hash.Digest()[:16],
				Kind:    "note",
				Actor:   "human",
				At:      note.CreatedAt,
				Title:   title,
				Summary: sanitizeLiveNoteText(note.Message),
				Status:  "recorded",
				Ref:     obj.Hash.String(),
				Detail:  detail,
			})
		}
		if note.Previous == "" {
			break
		}
		prev, err := hashref.Parse(note.Previous)
		if err != nil {
			break
		}
		cur = prev
	}
	for i, j := 0, len(rev)-1; i < j; i, j = i+1, j-1 {
		rev[i], rev[j] = rev[j], rev[i]
	}
	return rev, truncated
}

// handleSurfaceEpisodeLiveNote serves POST /surface/episode-live.json (row 206).
// It records an immutable informational human guidance note (world/episode-note/v1)
// in the episode's note chain. It NEVER approves grants, mints sessions, decides
// Human.Approve packets, or executes any broker effect.
func (d *Daemon) handleSurfaceEpisodeLiveNote(w http.ResponseWriter, r *http.Request, origins []string) {
	raw, ok := readOperatorPOST(w, r, origins, maxEpisodeNoteBodyBytes)
	if !ok {
		return
	}
	var body episodeLiveNoteRequest
	dec := json.NewDecoder(bytes.NewReader(raw))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&body); err != nil {
		writeApprovalRefusal(w, http.StatusBadRequest, "BadRequest", "send JSON with episode and message")
		return
	}
	var extra any
	if err := dec.Decode(&extra); err != io.EOF {
		writeApprovalRefusal(w, http.StatusBadRequest, "BadRequest", "send a single JSON object")
		return
	}
	if !surface.EpisodeGrammar.MatchString(body.Episode) {
		writeApprovalRefusal(w, http.StatusBadRequest, "BadRequest", "expected a valid episode id")
		return
	}
	if !utf8.ValidString(body.Message) || strings.ContainsRune(body.Message, 0) {
		writeApprovalRefusal(w, http.StatusBadRequest, "BadRequest", "message must be valid UTF-8 text")
		return
	}
	msg := sanitizeLiveNoteText(body.Message)
	if msg == "" {
		writeApprovalRefusal(w, http.StatusBadRequest, "BadRequest", "message cannot be empty")
		return
	}
	if len(msg) > maxEpisodeNoteBytes {
		writeApprovalRefusal(w, http.StatusBadRequest, "BadRequest", fmt.Sprintf("message exceeds %d bytes", maxEpisodeNoteBytes))
		return
	}
	if d.store == nil {
		writeApprovalRefusal(w, http.StatusServiceUnavailable, "Unavailable", "world store is unavailable")
		return
	}

	d.humanMu.Lock()
	defer d.humanMu.Unlock()

	ctx, cancel := context.WithTimeout(r.Context(), d.commitBudget)
	defer cancel()

	start, err := d.readEpisodeStart(ctx, body.Episode)
	if err != nil {
		d.approvalInternal(w, r, err)
		return
	}
	if start == nil || start.Episode != body.Episode || (d.follow != nil && !d.followOwnsRepo(start.Repo)) {
		writeApprovalRefusal(w, http.StatusNotFound, "NotFound", "no verified episode "+body.Episode)
		return
	}

	headName := episodeNotesHead(body.Episode)
	prev, _, err := d.store.GetRegistryHead(ctx, headName)
	if err != nil {
		d.approvalInternal(w, r, err)
		return
	}
	now := time.Unix(d.approveNow(), 0).UTC()
	note := episodeNote{
		Episode:   body.Episode,
		Message:   msg,
		CreatedAt: now.Format(time.RFC3339),
		Actor:     "human",
		Previous:  prev.String(),
	}
	payload, err := json.Marshal(note)
	if err != nil {
		d.approvalInternal(w, r, err)
		return
	}
	obj := store.Object{
		Hash:          hashref.SumSHA256(payload),
		InterfaceHash: hashref.SumSHA256([]byte(EpisodeNoteV1)),
		SemanticID:    EpisodeNoteV1,
		Provenance:    episodeNoteProvenance,
		Payload:       payload,
	}
	if err := d.store.PutObject(ctx, obj); err != nil {
		d.approvalInternal(w, r, err)
		return
	}
	if err := d.store.CompareAndSetRegistryHead(ctx, headName, prev, obj.Hash); err != nil {
		if store.IsRegistryCASConflict(err) {
			writeApprovalRefusal(w, http.StatusConflict, "Conflict", "the episode note head changed while recording; try again")
			return
		}
		d.approvalInternal(w, r, err)
		return
	}
	entry := liveFeedEntry{
		ID:      "note:" + obj.Hash.Digest()[:16],
		Kind:    "note",
		Actor:   "human",
		At:      note.CreatedAt,
		Title:   "Guidance",
		Summary: msg,
		Status:  "recorded",
		Ref:     obj.Hash.String(),
		Detail:  "Recorded human note (" + EpisodeNoteV1 + ") · " + obj.Hash.String(),
	}
	writeApprovalJSON(w, http.StatusCreated, episodeLiveNoteResponse{
		Schema:  episodeLiveNoteSchema,
		Episode: body.Episode,
		NoteRef: obj.Hash.String(),
		Entry:   entry,
	})
}
