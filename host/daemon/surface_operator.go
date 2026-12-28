package daemon

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"io"
	"net/http"
	"path"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/sunholo-data/ailang-world/host/approval"
	"github.com/sunholo-data/ailang-world/host/episodeguard"
	"github.com/sunholo-data/ailang-world/host/store"
	"github.com/sunholo-data/ailang-world/host/verbs"
)

const operatorPath = "/surface/operator-actions"
const operatorUnavailable = "runner or reviewed preset unavailable; inspect ailang-worldd service runner status or start at a terminal"

var operatorPolicy = verbs.OperatorPolicy{Start: "A", Finish: "A"}

var errOperatorFinishChanges = errors.New("protected or unattributed changes need terminal finish")

var errOperatorFinishAuth = errors.New("finish blocked: github-auth; repair PATH, GitHub login or Git credential helper in attended service-runner setup and re-run readiness")

var errOperatorFinishUnsandboxed = errors.New("finish blocked: preset has unsandboxed check(s) that require terminal confirmation; pin them to a sandboxed profile command with long_timeout_ms to enable browser finish")

func supportedOperatorAction(in *verbs.OperatorIntent) bool {
	return in != nil && (in.Kind == "start" || in.Kind == "finish")
}

func (d *Daemon) operatorActionForIntent(ctx context.Context, db *store.Credentials, in *verbs.OperatorIntent, task string, now int64) (store.OperatorHeartbeat, approval.OperatorAction, error) {
	if in.Kind == "start" {
		h, entry, err := d.operatorReview(ctx, db, in.Preset, now)
		if err != nil {
			return h, approval.OperatorAction{}, err
		}
		if !in.Headless {
			herdr := h.HerdrReview()
			if herdr.Block != "" {
				return h, approval.OperatorAction{}, operatorHerdrBlock(herdr.Block)
			}
			a, err := entry.HerdrAction(in.Episode, task, h.CatalogueGeneration, herdr)
			return h, a, err
		}
		a, err := entry.Action(in.Episode, task, h.CatalogueGeneration)
		return h, a, err
	}
	h, err := db.OperatorHeartbeat(ctx)
	build := CurrentBuild().ExecutableSHA256
	if err != nil || build == "" || !h.Available(build, "start", now) || h.CatalogueGeneration <= 0 {
		return h, approval.OperatorAction{}, store.ErrOperatorRunner
	}
	if !h.Available(build, "finish", now) {
		return h, approval.OperatorAction{}, errOperatorFinishAuth
	}
	entry, err := h.FinishReview(in.Episode, in.Preset)
	served, pathErr := store.CanonicalPath(d.credentialsPath)
	if err != nil || pathErr != nil || entry.Store != served {
		if err != nil {
			if start, sErr := db.EpisodeStart(ctx, in.Episode); sErr == nil && start != nil && start.Preset.Name == in.Preset {
				for _, check := range start.Checks {
					if check.Unsandboxed {
						return h, approval.OperatorAction{}, errOperatorFinishUnsandboxed
					}
				}
			}
		}
		return h, approval.OperatorAction{}, store.ErrOperatorRunner
	}
	if len(entry.Protected) != 0 || len(entry.Unattributed) != 0 {
		return h, approval.OperatorAction{}, errOperatorFinishChanges
	}
	a, err := entry.Action(h.CatalogueGeneration, in.Ready)
	return h, a, err
}

type operatorHerdrBlock string

func (b operatorHerdrBlock) Error() string {
	return "herdr blocked: " + string(b) + "; use a terminal or add --headless"
}

// The speculative parse finds the interactive form for blocker reporting.
// Only the live catalogue permits a review or insertion for that form.
func operatorVerbCandidate(argv []string) verbs.OperatorAnswer {
	p := operatorPolicy
	p.HandoffProven = true
	return verbs.AdmitOperator(argv, p)
}

func (d *Daemon) operatorVerb(r *http.Request, argv []string, out *verbAnswer) bool {
	a := operatorVerbCandidate(argv)
	switch a.Class {
	case verbs.OperatorNever:
		return out.Class == string(verbs.Never) // Lookup already supplied the refusal.
	case verbs.OperatorReview:
		if !supportedOperatorAction(a.Intent) {
			return false
		}
		ctx, cancel := d.readCtx(r)
		defer cancel()
		ro, err := store.OpenCredentialsReadOnly(d.credentialsPath)
		if err == nil {
			defer ro.Close()
			h, action, err := d.operatorActionForIntent(ctx, ro, a.Intent, "", d.approveNow())
			var herdr operatorHerdrBlock
			switch {
			case err == nil:
				out.Outcome, out.Reason, out.Argv, out.Text = "review", "", action.Argv, action.Review
				out.CatalogueGeneration = h.CatalogueGeneration
				return true
			case errors.Is(err, errOperatorFinishAuth), errors.Is(err, errOperatorFinishChanges), errors.Is(err, errOperatorFinishUnsandboxed), errors.As(err, &herdr):
				out.Outcome, out.Reason, out.CLI = "terminal", err.Error(), a.CLI
				return true
			}
		}
		if a.Intent.Kind == "finish" {
			return false // The existing route supplies its terminal fallback.
		}
		out.Outcome, out.Reason, out.CLI = "terminal", operatorUnavailable, a.CLI
		return true
	}
	return false
}

func (d *Daemon) operatorReview(ctx context.Context, db *store.Credentials, preset string, now int64) (store.OperatorHeartbeat, store.OperatorStartReview, error) {
	h, err := db.OperatorHeartbeat(ctx)
	if err != nil {
		return h, store.OperatorStartReview{}, err
	}
	build := CurrentBuild().ExecutableSHA256
	if build == "" || !h.Available(build, "start", now) || h.CatalogueGeneration <= 0 {
		return h, store.OperatorStartReview{}, store.ErrOperatorRunner
	}
	entry, err := h.StartReview(preset)
	served, pathErr := store.CanonicalPath(d.credentialsPath)
	if err == nil && (pathErr != nil || entry.Store != served) {
		err = store.ErrOperatorRunner
	}
	return h, entry, err
}

// Handle the whole route family before ServeMux path cleaning. Malformed
// action paths receive a refusal and cannot become redirect destinations.
func (d *Daemon) operatorRoutes(next http.Handler) http.Handler {
	family := func(p string) bool { return p == operatorPath || strings.HasPrefix(p, operatorPath+"/") }
	operator := d.approvalRoute(d.handleOperatorRoutes)
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if family(r.URL.Path) || family(path.Clean(r.URL.Path)) {
			operator(w, r)
			return
		}
		next.ServeHTTP(w, r)
	})
}

func (d *Daemon) handleOperatorRoutes(w http.ResponseWriter, r *http.Request, origins []string) {
	if r.URL.Path != r.URL.EscapedPath() || path.Clean(r.URL.Path) != r.URL.Path || r.URL.RawQuery != "" {
		writeApprovalRefusal(w, http.StatusBadRequest, "BadRequest", "use the exact operator action path")
		return
	}
	if r.URL.Path == operatorPath {
		if r.Method == http.MethodPost {
			d.handleOperatorRequest(w, r, origins)
			return
		}
	} else {
		id, suffix, hasSuffix := strings.Cut(strings.TrimPrefix(r.URL.Path, operatorPath+"/"), "/")
		if !verbs.ValidOperatorActionID(id) {
			writeApprovalRefusal(w, http.StatusBadRequest, "BadRequest", "an operator action id is oa- and 32 lowercase hex digits")
			return
		}
		switch {
		case !hasSuffix || suffix == "status.json":
			if r.Method == http.MethodGet {
				d.handleOperatorRead(w, r, id, hasSuffix)
				return
			}
		case suffix == "confirm":
			if r.Method == http.MethodPost {
				d.handleOperatorConfirm(w, r, id, origins)
				return
			}
		default:
			writeApprovalRefusal(w, http.StatusNotFound, "NotFound", "no operator action route")
			return
		}
	}
	writeApprovalRefusal(w, http.StatusMethodNotAllowed, "MethodNotAllowed", "use GET for a card/status or POST to request an action")
}

// readOperatorPOST is reached after the Host and method checks, before any body read.
func readOperatorPOST(w http.ResponseWriter, r *http.Request, origins []string, cap int64) ([]byte, bool) {
	origin, fetch, media := r.Header.Values("Origin"), r.Header.Values("Sec-Fetch-Site"), r.Header.Values("Content-Type")
	switch {
	case len(r.Header.Values("Authorization")) != 0 || len(r.Header.Values("Cookie")) != 0:
		writeApprovalRefusal(w, http.StatusForbidden, "Forbidden", "use the operator card without a session or cookie")
	case len(origin) != 1 || !allowedApprovalOrigin(r.Header.Get("Origin"), origins):
		writeApprovalRefusal(w, http.StatusForbidden, "CrossOrigin", "use an exact approval origin")
	case len(fetch) > 1 || !sameOriginFetch(r.Header.Get("Sec-Fetch-Site")):
		writeApprovalRefusal(w, http.StatusForbidden, "CrossOrigin", "Sec-Fetch-Site must be same-origin when sent")
	case len(media) != 1 || !jsonMediaType(r.Header.Get("Content-Type")):
		writeApprovalRefusal(w, http.StatusUnsupportedMediaType, "UnsupportedMediaType", "use application/json")
	default:
		raw, err := io.ReadAll(http.MaxBytesReader(w, r.Body, cap))
		var tooLarge *http.MaxBytesError
		switch {
		case errors.As(err, &tooLarge):
			writeApprovalRefusal(w, http.StatusRequestEntityTooLarge, "TooLarge", "the operator action body exceeds its byte limit")
		case err != nil:
			writeApprovalRefusal(w, http.StatusBadRequest, "BadRequest", "the operator action body could not be read")
		default:
			return raw, true
		}
	}
	return nil, false
}

type operatorRequestBody struct {
	Argv                []string `json:"argv"`
	OperationID         string   `json:"operationId"`
	CatalogueGeneration int64    `json:"catalogueGeneration"`
	Task                string   `json:"task"`
}

func (d *Daemon) handleOperatorRequest(w http.ResponseWriter, r *http.Request, origins []string) {
	raw, ok := readOperatorPOST(w, r, origins, 64<<10)
	if !ok {
		return
	}
	var body operatorRequestBody
	if approval.DecodeOperatorObject(raw, &body, "argv", "operationId", "catalogueGeneration", "task") != nil ||
		len(body.Task) > approval.MaxOperatorTaskBytes || strings.ContainsRune(body.Task, 0) {
		writeApprovalRefusal(w, http.StatusBadRequest, "BadRequest", "send argv, operationId, catalogueGeneration and a task of 1–8192 UTF-8 bytes")
		return
	}
	a := operatorVerbCandidate(body.Argv)
	if a.Class != verbs.OperatorReview || !supportedOperatorAction(a.Intent) || (a.Intent.Kind == "start") != (body.Task != "") {
		writeApprovalRefusal(w, http.StatusBadRequest, "BadRequest", "review a supported start with a task or a finish without a task")
		return
	}
	if body.CatalogueGeneration <= 0 || !store.ValidOperatorOperationID(body.OperationID) {
		writeApprovalRefusal(w, http.StatusBadRequest, "BadRequest", "use a positive catalogue generation and 32 lowercase hex operationId")
		return
	}

	d.humanMu.Lock()
	defer d.humanMu.Unlock()
	ctx, cancel := d.readCtx(r)
	defer cancel()
	ro, err := store.OpenCredentialsReadOnly(d.credentialsPath)
	if err != nil {
		d.operatorError(w, err)
		return
	}
	defer ro.Close()
	now := d.approveNow()
	if row, err := ro.OperatorActionForOperation(ctx, body.OperationID, now); !errors.Is(err, store.ErrOperatorMissing) {
		if err != nil {
			d.operatorError(w, err)
			return
		}
		frozen, err := approval.DecodeOperatorAction(row.Action)
		argv, fact := a.Intent.Argv, "mint_catalogue"
		if a.Intent.Kind == "finish" {
			argv = approval.OperatorArgv("finish", a.Intent.Episode, approval.OperatorOptions{Preset: a.Intent.Preset, ConfirmOnSurface: true, Ready: a.Intent.Ready})
			fact = "finish_catalogue"
		}
		if err != nil || !slices.Equal(frozen.Argv, argv) || frozen.Task != body.Task ||
			!slices.Contains(frozen.Resolution, approval.OperatorResolved{Name: fact, Value: strconv.FormatInt(body.CatalogueGeneration, 10)}) {
			d.operatorError(w, store.ErrOperatorConflict)
			return
		}
		writeApprovalJSON(w, http.StatusOK, operatorStatusFor(row, now))
		return
	}
	if a.Intent.Kind == "start" {
		if dupCheckErr := d.checkEpisodeDuplicateOnly(ctx, a.Intent.Preset, body.Task, now); dupCheckErr != nil {
			var dupErr *episodeguard.DuplicateError
			if errors.As(dupCheckErr, &dupErr) {
				writeDuplicateEpisodeRefusal(w, dupErr)
				return
			}
			d.operatorError(w, dupCheckErr)
			return
		}
	}
	wr, err := d.openConfirmationWriter()
	if err != nil {
		d.operatorError(w, err)
		return
	}
	defer wr.Close()
	now = d.approveNow()
	h, action, err := d.operatorActionForIntent(ctx, wr, a.Intent, body.Task, now)
	if err == nil && h.CatalogueGeneration != body.CatalogueGeneration {
		err = store.ErrOperatorRunner
	}
	if err != nil {
		d.operatorError(w, err)
		return
	}
	var id [16]byte
	var challenge [32]byte
	if _, err := rand.Read(id[:]); err != nil {
		d.operatorError(w, err)
		return
	}
	if _, err := rand.Read(challenge[:]); err != nil {
		d.operatorError(w, err)
		return
	}
	action.ID = "oa-" + hex.EncodeToString(id[:])
	row, err := wr.RequestOperatorAction(ctx, store.OperatorRequest{Action: action, OperationID: body.OperationID, Challenge: challenge,
		CreatedAt: now, ExpiresAt: now + int64(approval.OperatorActionLifetime/time.Second)}, now)
	if err != nil {
		d.operatorError(w, err)
		return
	}
	writeApprovalJSON(w, http.StatusOK, operatorStatusFor(row, now))
}

func (d *Daemon) operatorError(w http.ResponseWriter, err error) {
	var herdr operatorHerdrBlock
	switch {
	case errors.As(err, &herdr):
		writeApprovalRefusal(w, http.StatusServiceUnavailable, "RunnerUnavailable", herdr.Error())
	case errors.Is(err, errOperatorFinishAuth), errors.Is(err, errOperatorFinishChanges), errors.Is(err, errOperatorFinishUnsandboxed):
		writeApprovalRefusal(w, http.StatusConflict, "RunnerUnavailable", err.Error())
	case isOlderStore(err), errors.Is(err, store.ErrOperatorRunner):
		writeApprovalRefusal(w, http.StatusServiceUnavailable, "RunnerUnavailable", operatorUnavailable+"; review again")
	case store.IsWriterAlreadyActive(err):
		w.Header().Set("Retry-After", "1")
		writeApprovalRefusal(w, http.StatusServiceUnavailable, "Busy", "credentials writer busy; retry")
	case errors.Is(err, store.ErrOperatorMissing):
		writeApprovalRefusal(w, http.StatusNotFound, "NotFound", "no operator action")
	case errors.Is(err, store.ErrOperatorCapacity):
		writeApprovalRefusal(w, http.StatusConflict, "QueueFull", "sixteen actions are already pending")
	case errors.Is(err, store.ErrOperatorConflict):
		writeApprovalRefusal(w, http.StatusConflict, "Conflict", "operator action changed or conflicts with existing work")
	case errors.Is(err, store.ErrOperatorInput), errors.Is(err, approval.ErrOperatorTooLarge):
		writeApprovalRefusal(w, http.StatusBadRequest, "BadRequest", "invalid reviewed action")
	default:
		writeApprovalRefusal(w, http.StatusServiceUnavailable, "Disconnected", "operator actions could not be read or written; retry")
	}
}
