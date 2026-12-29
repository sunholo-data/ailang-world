package daemon

// Row 269 Phase 2a S2d (design_docs/planned/w-ui-profile-propose-and-presets.md §2.2, §2.3, §2.5, §6):
// the onboarding action route family's strict draft decoder. A body names one closed kind, the
// browser's retry key and that kind's closed input; nothing here reads a path or the store.

import (
	"bytes"
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"html/template"
	"net/http"
	"path"
	"strconv"
	"strings"
	"time"

	"github.com/sunholo-data/ailang-world/host/approval"
	"github.com/sunholo-data/ailang-world/host/authority"
	"github.com/sunholo-data/ailang-world/host/store"
	"github.com/sunholo-data/ailang-world/host/surfacepage"
	"github.com/sunholo-data/ailang-world/host/verbs"
)

const onboardingPath = "/surface/onboarding-actions"

var (
	errOnboardingKind  = errors.New("onboarding kind is profile-propose or preset-create")
	errOnboardingInput = errors.New("onboarding input")
)

type onboardingDraftBody struct {
	Kind        string          `json:"kind"`
	OperationID string          `json:"operationId"`
	Input       json.RawMessage `json:"input"`
}

// onboardingProfileInput is profile-propose's closed input (design §2.3).
type onboardingProfileInput struct {
	Checkout string `json:"checkout"`
	Project  string `json:"project"`
}

// onboardingPresetInput is preset-create's closed input (design §2.5).
type onboardingPresetInput struct {
	Checkout string `json:"checkout"`
	Name     string `json:"name"`
	Base     string `json:"base"`
	Remote   string `json:"remote"`
	Agent    string `json:"agent"`
	Model    string `json:"model"`
	Mode     string `json:"mode"`
	SeTools  bool   `json:"se_tools"`
	Profile  string `json:"profile"`
}

// onboardingDraft is a decoded draft: the kind, the retry key, the basename it targets and the
// input re-encoded in declared field order, which the store digests and keeps.
type onboardingDraft struct {
	Kind, OperationID, Target string
	Input                     []byte
}

func badOnboardingInput(field string) error { return fmt.Errorf("%w: %s", errOnboardingInput, field) }

func decodeOnboardingDraft(raw []byte) (onboardingDraft, error) {
	var body onboardingDraftBody
	if err := approval.DecodeOperatorObject(raw, &body, "kind", "operationId", "input"); err != nil {
		return onboardingDraft{}, err
	}
	if !store.ValidOperatorOperationID(body.OperationID) {
		return onboardingDraft{}, badOnboardingInput("operationId")
	}
	var in any
	var checkout, target string
	switch body.Kind {
	case approval.OnboardingProfilePropose:
		var p onboardingProfileInput
		if err := approval.DecodeOperatorObject(body.Input, &p, "checkout", "project"); err != nil {
			return onboardingDraft{}, err
		}
		if !verbs.EpisodeIDPattern.MatchString(p.Project) {
			return onboardingDraft{}, badOnboardingInput("project")
		}
		in, checkout, target = p, p.Checkout, p.Project+".proposed.json"
	case approval.OnboardingPresetCreate:
		var p onboardingPresetInput
		if err := approval.DecodeOperatorObject(body.Input, &p, "checkout", "name", "base", "remote", "agent", "model", "mode", "se_tools", "profile"); err != nil {
			return onboardingDraft{}, err
		}
		switch {
		case p.Name == "se-tools" || len(p.Name) > verbs.MaxPresetName || !verbs.EpisodeIDPattern.MatchString(p.Name):
			return onboardingDraft{}, badOnboardingInput("name")
		case p.Base == "":
			return onboardingDraft{}, badOnboardingInput("base")
		case p.Remote == "":
			return onboardingDraft{}, badOnboardingInput("remote")
		case p.Agent != "codex" && p.Agent != "agy" && p.Agent != "claude" && p.Agent != "oma" && p.Agent != "motoko":
			return onboardingDraft{}, badOnboardingInput("agent")
		case p.Mode != "headless" && p.Mode != "interactive":
			return onboardingDraft{}, badOnboardingInput("mode")
		case p.Profile != "" && (!p.SeTools || !verbs.EpisodeIDPattern.MatchString(p.Profile)):
			return onboardingDraft{}, badOnboardingInput("profile")
		}
		in, checkout, target = p, p.Checkout, p.Name+".json"
	default:
		return onboardingDraft{}, errOnboardingKind
	}
	if !path.IsAbs(checkout) || path.Clean(checkout) != checkout {
		return onboardingDraft{}, badOnboardingInput("checkout")
	}
	input, err := json.Marshal(in)
	if err == nil && bytes.Contains(input, []byte(`\u0000`)) {
		err = badOnboardingInput("NUL")
	}
	if err != nil {
		return onboardingDraft{}, err
	}
	return onboardingDraft{Kind: body.Kind, OperationID: body.OperationID, Target: target, Input: input}, nil
}

type onboardingStatus struct {
	V          int    `json:"v"`
	ID         string `json:"id"`
	Kind       string `json:"kind"`
	Target     string `json:"target"`
	State      string `json:"state"`
	Href       string `json:"href,omitempty"`
	StatusHref string `json:"statusHref,omitempty"`
	Reason     string `json:"reason,omitempty"`
	Now        int64  `json:"now"`
	CreatedAt  int64  `json:"createdAt"`
	ExpiresAt  int64  `json:"expiresAt"`
	TerminalAt int64  `json:"terminalAt,omitempty"`
}

func onboardingStatusFor(row store.OnboardingActionRow, now int64) onboardingStatus {
	out := onboardingStatus{V: 1, ID: row.ID, Kind: row.Kind, Target: row.Basename, State: row.State, Now: now,
		CreatedAt: row.CreatedAt, ExpiresAt: row.ExpiresAt, TerminalAt: row.TerminalAt.Int64}
	switch row.State {
	case "draft", "requested", "confirmed", "claimed", "running", "succeeded", "failed", "expired", "cancelled", "uncertain":
	default:
		out.State, out.Reason = "unavailable", "unknown stored action state"
		return out
	}
	if !verbs.ValidOperatorActionID(row.ID) || (row.Kind != approval.OnboardingProfilePropose && row.Kind != approval.OnboardingPresetCreate) {
		out.State, out.Reason = "unavailable", "invalid stored action identity"
		return out
	}
	out.Href = onboardingPath + "/" + row.ID
	out.StatusHref = out.Href + "/status.json"
	return out
}

func (d *Daemon) onboardingError(w http.ResponseWriter, err error) {
	switch {
	case isOlderStore(err):
		writeApprovalRefusal(w, http.StatusServiceUnavailable, "Unavailable", "the credentials store predates onboarding actions")
	case store.IsWriterAlreadyActive(err):
		w.Header().Set("Retry-After", "1")
		writeApprovalRefusal(w, http.StatusServiceUnavailable, "Busy", "credentials writer busy; retry")
	case errors.Is(err, store.ErrOperatorMissing):
		writeApprovalRefusal(w, http.StatusNotFound, "NotFound", "no onboarding action")
	case errors.Is(err, store.ErrOperatorCapacity):
		writeApprovalRefusal(w, http.StatusConflict, "QueueFull", "sixteen actions are already pending")
	case errors.Is(err, store.ErrOperatorConflict):
		writeApprovalRefusal(w, http.StatusConflict, "Conflict", "onboarding action changed or conflicts with existing work")
	case errors.Is(err, store.ErrOperatorInput):
		writeApprovalRefusal(w, http.StatusBadRequest, "BadRequest", "invalid onboarding draft")
	default:
		writeApprovalRefusal(w, http.StatusServiceUnavailable, "Disconnected", "onboarding actions could not be read or written; retry")
	}
}

// onboardingDestinations maps an enabled onboarding kind to its trusted destination directory's identity.
type onboardingDestinations map[string]approval.OnboardingFileID

// Handle the whole onboarding route family before ServeMux path cleaning, as operatorRoutes does.
func (d *Daemon) onboardingRoutes(next http.Handler) http.Handler {
	family := func(p string) bool { return p == onboardingPath || strings.HasPrefix(p, onboardingPath+"/") }
	onboarding := d.approvalRoute(d.handleOnboardingRoutes)
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if family(r.URL.Path) || family(path.Clean(r.URL.Path)) {
			onboarding(w, r)
			return
		}
		next.ServeHTTP(w, r)
	})
}

func (d *Daemon) handleOnboardingRoutes(w http.ResponseWriter, r *http.Request, origins []string) {
	if r.URL.Path != r.URL.EscapedPath() || path.Clean(r.URL.Path) != r.URL.Path || r.URL.RawQuery != "" {
		writeApprovalRefusal(w, http.StatusBadRequest, "BadRequest", "use the exact onboarding action path")
		return
	}
	if r.URL.Path == onboardingPath {
		if r.Method == http.MethodPost {
			d.handleOnboardingRequest(w, r, origins)
			return
		}
	} else {
		id, suffix, hasSuffix := strings.Cut(strings.TrimPrefix(r.URL.Path, onboardingPath+"/"), "/")
		switch {
		case !verbs.ValidOperatorActionID(id):
			writeApprovalRefusal(w, http.StatusBadRequest, "BadRequest", "an onboarding action id is oa- and 32 lowercase hex digits")
			return
		case hasSuffix && suffix == "confirm":
			if r.Method == http.MethodPost {
				d.handleOnboardingConfirm(w, r, id, origins)
			} else {
				writeApprovalRefusal(w, http.StatusMethodNotAllowed, "MethodNotAllowed", "use POST to confirm an onboarding action")
			}
			return
		case hasSuffix && suffix != "status.json":
			writeApprovalRefusal(w, http.StatusNotFound, "NotFound", "no onboarding action route")
			return
		case r.Method == http.MethodGet:
			d.handleOnboardingRead(w, r, id, hasSuffix)
			return
		}
	}
	writeApprovalRefusal(w, http.StatusMethodNotAllowed, "MethodNotAllowed", "use GET for a card or status, or POST to request a draft")
}

func (d *Daemon) handleOnboardingRequest(w http.ResponseWriter, r *http.Request, origins []string) {
	raw, ok := readOperatorPOST(w, r, origins, 64<<10)
	if !ok {
		return
	}
	draft, err := decodeOnboardingDraft(raw)
	if err != nil {
		writeApprovalRefusal(w, http.StatusBadRequest, "BadRequest", "send kind, operationId and the kind's closed input")
		return
	}
	dir, enabled := d.onboardingDirs[draft.Kind]
	if !enabled {
		writeApprovalRefusal(w, http.StatusServiceUnavailable, "OnboardingDisabled", "onboarding actions are not enabled on this service")
		return
	}
	d.humanMu.Lock()
	defer d.humanMu.Unlock()
	ctx, cancel := d.readCtx(r)
	defer cancel()
	served, err := store.CanonicalPath(d.credentialsPath)
	if err != nil {
		d.onboardingError(w, err)
		return
	}
	wr, err := d.openConfirmationWriter()
	if err != nil {
		d.onboardingError(w, err)
		return
	}
	defer wr.Close()
	var id [16]byte
	if _, err := rand.Read(id[:]); err != nil {
		d.onboardingError(w, err)
		return
	}
	row, err := wr.RequestOnboardingDraft(ctx, store.OnboardingRequest{ID: "oa-" + hex.EncodeToString(id[:]), OperationID: draft.OperationID,
		Kind: draft.Kind, Store: served, DestinationID: dir, Target: draft.Target, Input: draft.Input}, d.approveNow())
	if err != nil {
		d.onboardingError(w, err)
		return
	}
	writeApprovalJSON(w, http.StatusOK, onboardingStatusFor(row, d.approveNow()))
}

func (d *Daemon) handleOnboardingConfirm(w http.ResponseWriter, r *http.Request, id string, origins []string) {
	raw, ok := readOperatorPOST(w, r, origins, surfacepage.MaxApproveBodyBytes)
	if !ok {
		return
	}
	body, err := decodeOnboardingConfirm(raw)
	if err != nil {
		writeApprovalRefusal(w, http.StatusBadRequest, "BadRequest", "send a v1 digest and passkey assertion")
		return
	}
	const disabled = "onboarding actions are not enabled on this service"
	if len(d.onboardingDirs) == 0 {
		writeApprovalRefusal(w, http.StatusServiceUnavailable, "OnboardingDisabled", disabled)
		return
	}
	d.humanMu.Lock()
	defer d.humanMu.Unlock()
	ctx, cancel := context.WithTimeout(r.Context(), d.commitBudget)
	defer cancel()
	ro, err := store.OpenCredentialsReadOnly(d.credentialsPath)
	if err != nil {
		d.onboardingError(w, err)
		return
	}
	defer ro.Close()
	now := d.approveNow()
	row, err := ro.ReadOnboardingAction(ctx, id, now)
	if err != nil {
		d.onboardingError(w, err)
		return
	}
	dir, enabled := d.onboardingDirs[row.Kind]
	if !enabled {
		writeApprovalRefusal(w, http.StatusServiceUnavailable, "OnboardingDisabled", disabled)
		return
	}
	if strconv.FormatUint(dir.Dev, 10) != row.DestDev || strconv.FormatUint(dir.Ino, 10) != row.DestIno {
		d.onboardingError(w, store.ErrOperatorConflict)
		return
	}
	if !row.Assertion.Valid {
		switch {
		case row.State == "expired":
			operatorConfirmExpired(w)
			return
		case row.State != "requested":
			d.onboardingError(w, store.ErrOperatorConflict)
			return
		case now < row.CreatedAt || now >= row.ExpiresAt ||
			row.ExpiresAt-row.CreatedAt > int64(approval.OnboardingActionLifetime/time.Second):
			operatorConfirmExpired(w)
			return
		}
	}
	a, err := approval.DecodeOnboardingAction(row.Envelope.V)
	digest := sha256.Sum256(row.Envelope.V)
	served, pathErr := store.CanonicalPath(d.credentialsPath)
	if pathErr != nil {
		d.onboardingError(w, pathErr)
		return
	}
	if err != nil || len(row.Digest.V) != 32 || len(row.Challenge.V) != 32 ||
		a.ID != id || a.Kind != row.Kind || a.Target != row.Basename || a.Store != served || row.Store != served ||
		strconv.FormatUint(a.DestinationID.Dev, 10) != row.DestDev || strconv.FormatUint(a.DestinationID.Ino, 10) != row.DestIno ||
		a.Artifact != fmt.Sprintf("sha256:%x", sha256.Sum256(row.Artifact.V)) ||
		!bytes.Equal(row.Digest.V, digest[:]) || body.Digest != hex.EncodeToString(digest[:]) {
		d.onboardingError(w, store.ErrOperatorConflict)
		return
	}
	if !row.Assertion.Valid {
		_, err := authority.JudgeOnboardingAction(ctx, ro, row, body.WebAuthn, now)
		var judge *authority.JudgeError
		switch {
		case errors.As(err, &judge) && judge.Step == authority.JudgeStepStore:
			d.onboardingError(w, err)
			return
		case err != nil:
			writeApprovalRefusal(w, http.StatusUnprocessableEntity, "NotApproved", "the enrolled key did not confirm this exact action")
			return
		}
	}
	wr, err := d.openConfirmationWriter()
	if err != nil {
		d.onboardingError(w, err)
		return
	}
	defer wr.Close()
	now = d.approveNow()
	row, err = wr.ConfirmOnboarding(ctx, store.OperatorCAS{ID: id, Generation: row.Generation, Digest: digest}, body.WebAuthn, now)
	var refusal *approval.OnboardingRefusalError
	var admission *approval.NotAdmittedError
	var binding *approval.BindingError
	switch {
	case errors.Is(err, store.ErrOperatorExpired), errors.Is(err, approval.ErrOperatorLifetime), errors.As(err, &admission) && (admission.Verdict == approval.RefuseExpired || admission.Verdict == approval.RefuseClockBehind):
		operatorConfirmExpired(w)
	case errors.Is(err, store.ErrOperatorConflict), errors.Is(err, store.ErrOperatorInput), errors.As(err, &binding):
		d.onboardingError(w, store.ErrOperatorConflict)
	case isApproverRace(err), isCounterRefusal(err), errors.As(err, &refusal), errors.Is(err, approval.ErrNotVerified):
		writeApprovalRefusal(w, http.StatusUnprocessableEntity, "NotApproved", "the enrolled key did not confirm this exact action")
	case err != nil:
		d.onboardingError(w, err)
	default:
		writeApprovalJSON(w, http.StatusOK, onboardingStatusFor(row, now))
	}
}

var onboardingCard = template.Must(template.New("onboarding action").Parse(`<!doctype html>
<html lang="en"><head><meta charset="utf-8"><meta name="viewport" content="width=device-width, initial-scale=1">
<title>Onboarding action</title><style>{{.Style}}</style></head><body>
<h1 id="onboarding-title">{{.Status.Kind}} {{.Status.Target}}</h1>
<p id="onboarding-state" data-state="{{.Status.State}}">{{.Status.State}}{{if .Status.Reason}} · {{.Status.Reason}}{{end}}</p>
<p>Checkout <code id="onboarding-checkout">{{.Checkout}}</code></p>
{{if .Review}}<h2>Review</h2><pre id="onboarding-review">{{.Review}}</pre>{{end}}
{{if .Artifact}}<h2>File</h2><pre id="onboarding-file">{{.Artifact}}</pre>{{end}}
{{if .Status.StatusHref}}<p><a href="{{.Status.StatusHref}}">Action status (JSON)</a></p>{{end}}
<p><a href="/surface/repos">Back to Repos</a></p>
</body></html>`))

// handleOnboardingRead projects the durable action as a card or status without changing the store.
func (d *Daemon) handleOnboardingRead(w http.ResponseWriter, r *http.Request, id string, statusJSON bool) {
	ctx, cancel := d.readCtx(r)
	defer cancel()
	ro, err := store.OpenCredentialsReadOnly(d.credentialsPath)
	if err != nil {
		d.onboardingError(w, err)
		return
	}
	defer ro.Close()
	now := d.approveNow()
	row, err := ro.ReadOnboardingAction(ctx, id, now)
	if err != nil {
		d.onboardingError(w, err)
		return
	}
	status := onboardingStatusFor(row, now)
	if statusJSON {
		writeApprovalJSON(w, http.StatusOK, status)
		return
	}
	card, err := onboardingCardFor(row, status)
	if err != nil {
		d.onboardingError(w, err)
		return
	}
	setSurfaceHeaders(w)
	_ = onboardingCard.Execute(w, card)
}

type onboardingCardData struct {
	Status                     onboardingStatus
	Checkout, Review, Artifact string
	Style                      template.CSS
}

func onboardingCardFor(row store.OnboardingActionRow, status onboardingStatus) (onboardingCardData, error) {
	card := onboardingCardData{Status: status, Artifact: string(row.Artifact.V), Style: template.CSS(surfacepage.OperatorStyle)}
	var in struct{ Checkout string }
	if json.Unmarshal(row.Input, &in) == nil {
		card.Checkout = in.Checkout
	}
	if row.Envelope.Valid {
		a, err := approval.DecodeOnboardingAction(row.Envelope.V)
		if err != nil || a.ID != row.ID {
			return onboardingCardData{}, store.ErrOperatorConflict
		}
		card.Review = a.Review
	}
	return card, nil
}

// decodeOnboardingConfirm admits only the passkey body grammar, preserving the assertion bytes.
func decodeOnboardingConfirm(raw []byte) (surfacepage.ApproveBody, error) {
	var fields map[string]json.RawMessage
	if err := approval.DecodeOperatorObject(raw, &fields, "v", "digest", "webauthn"); err != nil {
		return surfacepage.ApproveBody{}, err
	}
	body, err := surfacepage.ParseApproveBody(raw)
	if err != nil {
		return surfacepage.ApproveBody{}, err
	}
	if len(body.WebAuthn) == 0 || body.WebAuthn[0] != '{' || len(body.WebAuthn) > approval.MaxPasskeyResponseBytes {
		return surfacepage.ApproveBody{}, surfacepage.ErrApproveBody
	}
	return body, nil
}
