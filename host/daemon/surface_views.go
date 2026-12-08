package daemon

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"sort"
	"time"

	"github.com/sunholo-data/ailang-world/host/hashref"
	"github.com/sunholo-data/ailang-world/host/store"
	"github.com/sunholo-data/ailang-world/host/surface"
)

// Row 151 (D-WORLD-143 = A): Agent-Generated A2UI v1.0 Views backend storage & API.
//
// Confined episodes commit validated flat-list A2UI v1.0 views via:
//   POST /surface/episode-views.json?episode=<ep> (frozen /v1/ table stays untouched)
//
// The /surface frontend fetches the latest verified revision per purpose via:
//   GET /surface/episode-views.json?episode=<ep> (or ?brane=<brane>&at=<at>)
//
// Persistence follows the exact same store.PutObject + CompareAndSetRegistryHead
// pattern as surface_episode_live.go (episode notes), so views survive daemon
// restarts with zero SQLite schema or migration changes.

const (
	EpisodeViewRevisionV1   = "world/a2ui-view-revision/v1"
	EpisodeViewsIndexV1     = "world/episode-views-index/v1"
	episodeViewCommitSchema = "world/episode-view-commit/v1"
	episodeViewProvenance   = "daemon:episode-view"
	surfaceViewsCSP         = "default-src 'none'; frame-ancestors 'none'"
)

type episodeViewsIndex struct {
	Schema    string            `json:"schema"`
	Episode   string            `json:"episode"`
	Purposes  map[string]string `json:"purposes"`
	Previous  string            `json:"previous,omitempty"`
	UpdatedAt string            `json:"updatedAt"`
}

type episodeViewCommitResponse struct {
	Schema   string                   `json:"schema"`
	Episode  string                   `json:"episode"`
	Purpose  string                   `json:"purpose"`
	Revision int                      `json:"revision"`
	Ref      string                   `json:"ref"`
	View     surface.A2UIViewRevision `json:"view"`
}

func episodeViewsIndexHead(episode string) string {
	return "world/episode-views/" + episode
}

func episodeViewPurposeHead(episode, purpose string) string {
	return "world/episode-view/" + episode + "/" + purpose
}

var (
	errCorruptEpisodeView          = errors.New("stored episode view failed fail-closed validation")
	errEpisodeViewStoreUnavailable = errors.New("world store is unavailable")
	errEpisodeViewLimitExceeded    = errors.New("episode view limit exceeded")
	errInvalidEpisodeView          = errors.New("invalid episode view")
)

// persistEpisodeView persists a validated A2UI view for (episode, view.Purpose)
// as the next immutable revision in d.store, updating both the purpose head and
// the episode views index head under d.humanMu.
func (d *Daemon) persistEpisodeView(ctx context.Context, episode string, view surface.A2UIView, actor string) (surface.A2UIViewRevision, hashref.HashRef, error) {
	if d.store == nil {
		return surface.A2UIViewRevision{}, hashref.HashRef{}, errEpisodeViewStoreUnavailable
	}
	if !surface.EpisodeGrammar.MatchString(episode) {
		return surface.A2UIViewRevision{}, hashref.HashRef{}, fmt.Errorf("%w: invalid episode id %q", errInvalidEpisodeView, episode)
	}

	d.humanMu.Lock()
	defer d.humanMu.Unlock()

	budget := d.commitBudget
	if budget <= 0 {
		budget = commitBudget
	}
	pctx, cancel := context.WithTimeout(ctx, budget)
	defer cancel()

	// Load existing index (if any).
	indexHeadName := episodeViewsIndexHead(episode)
	prevIndexRef, hasIndex, err := d.store.GetRegistryHead(pctx, indexHeadName)
	if err != nil {
		return surface.A2UIViewRevision{}, hashref.HashRef{}, err
	}
	purposes := map[string]string{}
	if hasIndex {
		existingIdx, err := d.readEpisodeViewsIndexObject(pctx, episode, prevIndexRef)
		if err != nil {
			return surface.A2UIViewRevision{}, hashref.HashRef{}, err
		}
		for k, v := range existingIdx.Purposes {
			purposes[k] = v
		}
	}

	// Enforce maximum distinct purposes per episode (8).
	if _, exists := purposes[view.Purpose]; !exists && len(purposes) >= surface.MaxA2UIViewsPerEpisode {
		return surface.A2UIViewRevision{}, hashref.HashRef{}, fmt.Errorf("%w: episode %s already has %d named views (cap %d)",
			errEpisodeViewLimitExceeded, episode, len(purposes), surface.MaxA2UIViewsPerEpisode)
	}

	// Load previous revision for (episode, purpose), if any.
	purposeHeadName := episodeViewPurposeHead(episode, view.Purpose)
	prevPurposeRef, hasPurpose, err := d.store.GetRegistryHead(pctx, purposeHeadName)
	if err != nil {
		return surface.A2UIViewRevision{}, hashref.HashRef{}, err
	}
	var prevRev *surface.A2UIViewRevision
	if hasPurpose {
		loaded, err := d.readEpisodeViewRevisionObject(pctx, episode, view.Purpose, prevPurposeRef)
		if err != nil {
			return surface.A2UIViewRevision{}, hashref.HashRef{}, err
		}
		prevRev = &loaded
	}

	now := time.Unix(d.approveNow(), 0).UTC()
	rev, err := surface.NextA2UIViewRevision(episode, view, prevRev, now, actor)
	if err != nil {
		return surface.A2UIViewRevision{}, hashref.HashRef{}, fmt.Errorf("%w: %v", errInvalidEpisodeView, err)
	}
	revPayload, err := json.Marshal(rev)
	if err != nil {
		return surface.A2UIViewRevision{}, hashref.HashRef{}, err
	}
	revObj := store.Object{
		Hash:          hashref.SumSHA256(revPayload),
		InterfaceHash: hashref.SumSHA256([]byte(EpisodeViewRevisionV1)),
		SemanticID:    EpisodeViewRevisionV1,
		Provenance:    episodeViewProvenance,
		Payload:       revPayload,
	}
	if err := d.store.PutObject(pctx, revObj); err != nil {
		return surface.A2UIViewRevision{}, hashref.HashRef{}, err
	}
	if err := d.store.CompareAndSetRegistryHead(pctx, purposeHeadName, prevPurposeRef, revObj.Hash); err != nil {
		return surface.A2UIViewRevision{}, hashref.HashRef{}, err
	}

	purposes[view.Purpose] = revObj.Hash.String()
	nextIndex := episodeViewsIndex{
		Schema:    EpisodeViewsIndexV1,
		Episode:   episode,
		Purposes:  purposes,
		Previous:  prevIndexRef.String(),
		UpdatedAt: now.Format(time.RFC3339),
	}
	indexPayload, err := json.Marshal(nextIndex)
	if err != nil {
		return surface.A2UIViewRevision{}, hashref.HashRef{}, err
	}
	indexObj := store.Object{
		Hash:          hashref.SumSHA256(indexPayload),
		InterfaceHash: hashref.SumSHA256([]byte(EpisodeViewsIndexV1)),
		SemanticID:    EpisodeViewsIndexV1,
		Provenance:    episodeViewProvenance,
		Payload:       indexPayload,
	}
	if err := d.store.PutObject(pctx, indexObj); err != nil {
		return surface.A2UIViewRevision{}, hashref.HashRef{}, err
	}
	if err := d.store.CompareAndSetRegistryHead(pctx, indexHeadName, prevIndexRef, indexObj.Hash); err != nil {
		return surface.A2UIViewRevision{}, hashref.HashRef{}, err
	}
	return rev, revObj.Hash, nil
}

// handleEpisodeViewsCommit serves POST /surface/episode-views.json?episode=<ep>.
// It authenticates the episode's session credential (self-resolving so
// isProtected stays POST /v1/commit only and the frozen /v1/ route table stays
// untouched), validates the flat-list A2UI v1.0 view against World's closed
// 15-component catalog, and persists an immutable monotonic revision in the
// world store. If ?episode= is omitted, the authenticated session's own episode
// is used.
func (d *Daemon) handleEpisodeViewsCommit(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("X-Content-Type-Options", "nosniff")

	episode := r.URL.Query().Get("episode")
	if episode != "" && !surface.EpisodeGrammar.MatchString(episode) {
		writeAPIError(w, "BadRequest", "expected a valid episode id", http.StatusBadRequest)
		return
	}

	// Authenticate via the daemon's session resolver (bounded by credentialBudget).
	lctx, lcancel := context.WithTimeout(r.Context(), d.credentialBudget)
	out, err := d.resolver.ResolveContext(lctx, r.Header.Get("Authorization"), d.approveNow())
	timeout := err != nil && timedOut(lctx, err)
	lcancel()
	if err != nil {
		if timeout {
			writeAPIError(w, "Timeout", fmt.Sprintf("credential lookup deadline (%s) exceeded", d.credentialBudget), http.StatusServiceUnavailable)
			return
		}
		d.writeInternalError(w, r, err)
		return
	}
	if out.Denied != nil {
		writeSessionDenial(w, *out.Denied)
		return
	}
	if episode == "" {
		episode = out.Success.EpisodeID
		if !surface.EpisodeGrammar.MatchString(episode) {
			writeAPIError(w, "BadRequest", "expected a valid episode id", http.StatusBadRequest)
			return
		}
	} else if out.Success.EpisodeID != episode {
		writeAPIError(w, "Forbidden", "session credential is bound to a different episode", http.StatusForbidden)
		return
	}

	// Read and bound body before JSON decoding (64 KiB cap).
	raw, err := io.ReadAll(io.LimitReader(r.Body, surface.MaxA2UIViewBytes+1))
	if err != nil {
		writeAPIError(w, "BadRequest", "could not read request body", http.StatusBadRequest)
		return
	}
	if len(raw) > surface.MaxA2UIViewBytes {
		writeAPIError(w, "PayloadTooLarge", fmt.Sprintf("view body exceeds %d bytes", surface.MaxA2UIViewBytes), http.StatusRequestEntityTooLarge)
		return
	}

	view, err := surface.ValidateA2UIView(raw)
	if err != nil {
		writeAPIError(w, "InvalidView", err.Error(), http.StatusBadRequest)
		return
	}
	rev, revHash, err := d.persistEpisodeView(r.Context(), episode, view, "agent")
	if err != nil {
		switch {
		case errors.Is(err, errEpisodeViewStoreUnavailable):
			writeAPIError(w, "Unavailable", "world store is unavailable", http.StatusServiceUnavailable)
		case errors.Is(err, errEpisodeViewLimitExceeded):
			writeAPIError(w, "ViewLimitExceeded", err.Error(), http.StatusBadRequest)
		case errors.Is(err, errInvalidEpisodeView):
			writeAPIError(w, "InvalidView", err.Error(), http.StatusBadRequest)
		case store.IsRegistryCASConflict(err):
			writeAPIError(w, "Conflict", "the episode view head changed while recording; try again", http.StatusConflict)
		default:
			d.writeInternalError(w, r, err)
		}
		return
	}

	writeJSON(w, http.StatusCreated, episodeViewCommitResponse{
		Schema:   episodeViewCommitSchema,
		Episode:  episode,
		Purpose:  rev.Purpose,
		Revision: rev.Revision,
		Ref:      revHash.String(),
		View:     rev,
	})
}

// handleSurfaceEpisodeViews serves GET /surface/episode-views.json?episode=<ep>
// (and ?brane=<brane>&at=<at>) behind approvalRoute.
func (d *Daemon) handleSurfaceEpisodeViews(w http.ResponseWriter, r *http.Request, _ []string) {
	w.Header().Set("Content-Security-Policy", surfaceViewsCSP)
	w.Header().Set("Referrer-Policy", "no-referrer")

	refuse := func(status int, reason string) {
		d.writeSurfaceJSON(w, r, status, surface.A2UISurfaceViewsSchema, surfaceReason{
			Schema:  surface.A2UISurfaceViewsSchema,
			Refused: status >= http.StatusInternalServerError,
			Reason:  reason,
		})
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

	ctx, cancel := d.readCtx(r)
	defer cancel()

	start, sourceState, _, status, reason := d.resolveSurfaceLiveEpisode(ctx, q)
	if status != http.StatusOK {
		refuse(status, reason)
		return
	}

	views, err := d.readEpisodeViews(ctx, start.Episode)
	if err != nil {
		if errors.Is(err, errCorruptEpisodeView) {
			refuse(http.StatusServiceUnavailable, "episode views failed validation")
			return
		}
		if timedOut(ctx, err) {
			refuse(http.StatusServiceUnavailable, "episode views read timed out")
			return
		}
		d.writeInternalErrorLog(r, err)
		refuse(http.StatusServiceUnavailable, "episode views could not be read")
		return
	}

	now := time.Unix(d.approveNow(), 0).UTC()
	d.writeSurfaceJSON(w, r, http.StatusOK, surface.A2UISurfaceViewsSchema, surface.SurfaceEpisodeViews{
		Schema:      surface.A2UISurfaceViewsSchema,
		Episode:     start.Episode,
		SourceState: sourceState,
		ViewCount:   len(views),
		Views:       views,
		UpdatedAt:   now.Format(time.RFC3339),
	})
}

func (d *Daemon) readEpisodeViewsIndexObject(ctx context.Context, episode string, ref hashref.HashRef) (episodeViewsIndex, error) {
	obj, found, err := d.store.GetObject(ctx, ref)
	if err != nil {
		return episodeViewsIndex{}, err
	}
	if !found || obj.SemanticID != EpisodeViewsIndexV1 || obj.Provenance != episodeViewProvenance {
		return episodeViewsIndex{}, fmt.Errorf("%w: unexpected index object metadata", errCorruptEpisodeView)
	}
	var idx episodeViewsIndex
	if err := json.Unmarshal(obj.Payload, &idx); err != nil {
		return episodeViewsIndex{}, fmt.Errorf("%w: malformed index json", errCorruptEpisodeView)
	}
	if idx.Schema != EpisodeViewsIndexV1 || idx.Episode != episode {
		return episodeViewsIndex{}, fmt.Errorf("%w: index episode/schema mismatch", errCorruptEpisodeView)
	}
	if len(idx.Purposes) > surface.MaxA2UIViewsPerEpisode {
		return episodeViewsIndex{}, fmt.Errorf("%w: index exceeds max purposes", errCorruptEpisodeView)
	}
	return idx, nil
}

func (d *Daemon) readEpisodeViewRevisionObject(ctx context.Context, episode, purpose string, ref hashref.HashRef) (surface.A2UIViewRevision, error) {
	obj, found, err := d.store.GetObject(ctx, ref)
	if err != nil {
		return surface.A2UIViewRevision{}, err
	}
	if !found || obj.SemanticID != EpisodeViewRevisionV1 || obj.Provenance != episodeViewProvenance {
		return surface.A2UIViewRevision{}, fmt.Errorf("%w: unexpected revision object metadata", errCorruptEpisodeView)
	}
	var rev surface.A2UIViewRevision
	if err := json.Unmarshal(obj.Payload, &rev); err != nil {
		return surface.A2UIViewRevision{}, fmt.Errorf("%w: malformed revision json", errCorruptEpisodeView)
	}
	if rev.Episode != episode || rev.Purpose != purpose {
		return surface.A2UIViewRevision{}, fmt.Errorf("%w: revision episode/purpose mismatch", errCorruptEpisodeView)
	}
	if err := surface.ValidateA2UIViewRevision(rev); err != nil {
		return surface.A2UIViewRevision{}, fmt.Errorf("%w: %v", errCorruptEpisodeView, err)
	}
	return rev, nil
}

func (d *Daemon) readEpisodeViews(ctx context.Context, episode string) ([]surface.A2UIViewRevision, error) {
	if d.store == nil {
		return []surface.A2UIViewRevision{}, nil
	}
	indexRef, ok, err := d.store.GetRegistryHead(ctx, episodeViewsIndexHead(episode))
	if err != nil {
		return nil, err
	}
	if !ok {
		return []surface.A2UIViewRevision{}, nil
	}
	idx, err := d.readEpisodeViewsIndexObject(ctx, episode, indexRef)
	if err != nil {
		return nil, err
	}
	purposes := make([]string, 0, len(idx.Purposes))
	for p := range idx.Purposes {
		purposes = append(purposes, p)
	}
	sort.Strings(purposes)

	views := make([]surface.A2UIViewRevision, 0, len(purposes))
	for _, purpose := range purposes {
		refStr := idx.Purposes[purpose]
		ref, err := hashref.Parse(refStr)
		if err != nil {
			return nil, fmt.Errorf("%w: invalid revision ref for %s", errCorruptEpisodeView, purpose)
		}
		rev, err := d.readEpisodeViewRevisionObject(ctx, episode, purpose, ref)
		if err != nil {
			return nil, err
		}
		views = append(views, rev)
	}
	return views, nil
}
