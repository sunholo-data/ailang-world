package daemon

import (
	"bytes"
	"crypto/sha256"
	"errors"
	"html/template"
	"net/http"

	"github.com/sunholo-data/ailang-world/host/agentrun"
	"github.com/sunholo-data/ailang-world/host/approval"
	"github.com/sunholo-data/ailang-world/host/store"
	"github.com/sunholo-data/ailang-world/host/surfacepage"
	"github.com/sunholo-data/ailang-world/host/verbs"
)

type operatorCheckStatus struct {
	Name   string `json:"name"`
	Result string `json:"result"`
}

type operatorStatus struct {
	Checks      []operatorCheckStatus `json:"checks,omitempty"`
	LocalCommit string                `json:"localCommit,omitempty"`

	V            int    `json:"v"`
	ID           string `json:"id"`
	Episode      string `json:"episode"`
	Kind         string `json:"kind"`
	State        string `json:"state"`
	Href         string `json:"href,omitempty"`
	StatusHref   string `json:"statusHref,omitempty"`
	ReportHref   string `json:"reportHref,omitempty"`
	ConfirmHref  string `json:"confirmHref,omitempty"`
	PRHref       string `json:"prHref,omitempty"`
	Reason       string `json:"reason,omitempty"`
	Now          int64  `json:"now"`
	CreatedAt    int64  `json:"createdAt"`
	ExpiresAt    int64  `json:"expiresAt"`
	TerminalAt   int64  `json:"terminalAt,omitempty"`
	RunnerSeenAt int64  `json:"runnerSeenAt,omitempty"`
}

func operatorStatusFor(row store.OperatorActionRow, now int64) operatorStatus {
	out := operatorStatus{V: 1, ID: row.ID, Episode: row.Episode, Kind: row.Kind, State: row.State, Now: now,
		CreatedAt: row.CreatedAt, ExpiresAt: row.ExpiresAt, TerminalAt: row.TerminalAt}
	switch row.State {
	case "requested", "confirmed", "claimed", "running", "awaiting-pr-confirmation", "succeeded", "failed", "expired", "cancelled", "uncertain":
	default:
		out.State, out.Reason = "unavailable", "unknown stored action state"
		return out
	}
	if !verbs.ValidOperatorActionID(row.ID) || !verbs.EpisodeIDPattern.MatchString(row.Episode) ||
		(row.Kind != "start" && row.Kind != "finish") {
		out.State, out.Reason = "unavailable", "invalid stored action identity"
		return out
	}
	out.Href = operatorPath + "/" + row.ID
	out.StatusHref = out.Href + "/status.json"
	if row.State == "succeeded" || row.State == "failed" || row.State == "uncertain" {
		out.ReportHref = "/v1/episodes/" + row.Episode + "/report"
	}

	return out
}

var operatorCard = template.Must(template.New("operator action").Parse(`<!doctype html>
<html lang="en"><head><meta charset="utf-8"><meta name="viewport" content="width=device-width, initial-scale=1">
<title>Operator action</title><style>{{.Style}}</style>
<script defer src="/surface/operator-card.js"></script></head><body>
<h1 id="operator-title" tabindex="-1">Operator action {{.Status.ID}}</h1>
<p id="operator-state" data-state="{{.Status.State}}">{{.Status.State}}</p>
<p id="operator-progress" role="status">Status at {{.Status.Now}}{{if .Status.Reason}} · {{.Status.Reason}}{{end}}</p>
{{if .Review}}<h2>Review</h2><pre>{{.Review}}</pre>{{end}}{{if .Task}}<h2>Task</h2><pre id="operator-task">{{.Task}}</pre>{{end}}
<section id="operator-controls" hidden aria-label="Confirm this action">
<button id="operator-key" type="button" hidden>Confirm with passkey</button>
<details><summary>Confirm with SSH signature</summary>
<p>Review the action and sign the exact message with an enrolled SSH key in the ceremony's namespace.</p>
{{if .Ceremony}}<pre id="operator-ceremony">{{.Ceremony}}</pre>{{end}}
<label for="operator-signature">Armored signature</label><textarea id="operator-signature" rows="4"></textarea>
<button id="operator-sign" type="button">Submit signature</button></details></section>
<p id="operator-answer" role="status" tabindex="-1"></p>
<button id="operator-refresh" type="button">Refresh status</button>
{{if .Status.StatusHref}}<p><a href="{{.Status.StatusHref}}">Action status (JSON)</a></p>{{end}}
<p><a id="operator-confirm" {{if .Status.ConfirmHref}}href="{{.Status.ConfirmHref}}"{{else}}hidden{{end}}>Confirm the pull request with your key</a></p>
<p><a id="operator-report" {{if .Status.ReportHref}}href="{{.Status.ReportHref}}"{{else}}hidden{{end}}>Episode report</a></p>
{{if .Status.PRHref}}<p><a id="operator-pr" href="{{.Status.PRHref}}">Open pull request</a></p>{{end}}
<p><a id="operator-back" href="/surface">Back to World</a></p>
</body></html>`))

func (d *Daemon) handleOperatorRead(w http.ResponseWriter, r *http.Request, id string, statusJSON bool) {
	ctx, cancel := d.readCtx(r)
	defer cancel()
	ro, err := store.OpenCredentialsReadOnly(d.credentialsPath)
	if err != nil {
		d.operatorError(w, err)
		return
	}
	defer ro.Close()
	now := d.approveNow()
	row, err := ro.OperatorAction(ctx, id, now)
	if err != nil {
		d.operatorError(w, err)
		return
	}
	status := operatorStatusFor(row, now)
	h, heartbeatErr := ro.OperatorHeartbeat(ctx)
	status.RunnerSeenAt = h.SeenAt
	if (heartbeatErr != nil || !h.Available(CurrentBuild().ExecutableSHA256, row.Kind, now)) && status.Reason == "" {
		status.Reason = "runner disconnected; showing durable action status"
	}
	if status.Href != "" && row.Kind == "start" && (row.State == "running" || row.State == "succeeded" || row.State == "uncertain" || row.State == "failed") {
		launch, err := ro.ReadOperatorLaunch(ctx, id)
		if err == nil {
			if launch.NoSpawn {
				status.State = "spawn-refused"
			} else {
				status.State = launch.ProcessStatus(agentrun.ProcessIdentity)
			}
			if status.ReportHref == "" {
				status.ReportHref = "/v1/episodes/" + row.Episode + "/report"
			}
			if status.State == "uncertain" {
				status.Reason = "launch fenced; inspect ailang-worldd service runner launch-status " + id
			}
		} else if !errors.Is(err, store.ErrOperatorMissing) {
			d.operatorError(w, err)
			return
		}
	}
	if row.Kind == "start" && status.Href != "" {
		if a, err := approval.DecodeOperatorAction(row.Action); err == nil && !a.Options.Headless {
			for _, fact := range a.Resolution {
				if fact.Name == "launch_destination" {
					line := "herdr pane " + fact.Value
					if status.Reason != "" {
						line += " · " + status.Reason
					}
					status.Reason = line
					break
				}
			}
		}
	}
	// S10d (judge-454 N1): an expired linked card keeps its commit and its status line.
	if status.Href != "" && row.Kind == "finish" && (row.Owner != "" || row.State == "expired" || row.State == "succeeded" || row.State == "failed") {
		cas := store.OperatorCAS{ID: row.ID, Digest: [32]byte(row.Digest), Generation: row.Generation}
		j, err := ro.ReadOperatorFinishJournal(ctx, cas)
		if err != nil {
			d.operatorError(w, err)
			return
		}
		expired := row.State == "expired"
		var expiresAt int64
		if row.State == "awaiting-pr-confirmation" {
			card, err := ro.OperatorFinishCard(ctx, cas)
			if err == nil {
				expiresAt = card.ExpiresAt
				expired = j.Push == "" && now >= expiresAt
			}
			// S10d: the confirm link, only to this action's own fresh, issued and still pending card.
			if err == nil && j.Push == "" && now < card.ExpiresAt && store.VerbRequestIDPattern.MatchString(card.Request) {
				v3, found, err := ro.VerbRequest(ctx, card.Request)
				if err == nil && found && v3.Outcome == "" && bytes.Equal(v3.Request, card.Bytes) {
					status.ConfirmHref = "/surface/confirm/" + card.Request
				}
			}
		}
		for _, check := range j.Checks {
			status.Checks = append(status.Checks, operatorCheckStatus{Name: check.Name, Result: check.Result})
		}
		switch {
		case j.Commit.State == store.OperatorLocalCommitDone:
			status.LocalCommit = j.Commit.SHA
			status.Reason = "Local commit " + j.Commit.SHA + " retained; PR confirmation has not been issued"
			if row.State == "awaiting-pr-confirmation" {
				status.Reason = "Local commit " + j.Commit.SHA + " retained; PR confirmation " + row.V3ID + " issued at /surface/confirm/" + row.V3ID + "; the runner reads it back after a key confirms it"
			}
			if (row.State == "awaiting-pr-confirmation" || row.State == "failed") && j.Push != "" {
				line := j.PushStatus(row.V3ID, false, row.State == "failed")
				status.Reason = "L" + line[1:]
			}
			if (row.State == "awaiting-pr-confirmation" || row.State == "succeeded") && j.PushPhase == "observed" {
				status.PRHref = j.PR.Href(githubOriginSlug(j.Pushed.Remote))
				line := j.RemoteStatus(row.V3ID, status.PRHref, now, expiresAt, row.State == "succeeded")
				status.Reason = "L" + line[1:]
			}
			if expired {
				line := j.PushStatus(row.V3ID, true, false)
				status.Reason = "L" + line[1:]
			}
			if ro.OperatorFinishRetryReady(ctx, h, row, CurrentBuild().ExecutableSHA256, now) {
				status.Reason += ". " + store.OperatorFinishRetryRemedy
			}
		case j.OpenCheck || j.CommitPhase == "reserved":
			status.Reason = "Finish outcome uncertain; inspect durable receipts"
		case j.Commit.State == "commit-failed":
			status.Reason = "Local commit failed; check receipts retained"
		case len(j.Checks) > 0:
			status.Reason = "Sandboxed check results recorded; see Action status (JSON)"
		}
	}
	if row.Kind == "finish" && status.Reason == "runner disconnected; showing durable action status" &&
		h.Available(CurrentBuild().ExecutableSHA256, "start", now) && !h.Available(CurrentBuild().ExecutableSHA256, "finish", now) {
		status.Reason = errOperatorFinishAuth.Error()
	}
	if statusJSON {
		writeApprovalJSON(w, http.StatusOK, status)
		return
	}
	card := struct {
		Status                 operatorStatus
		Review, Task, Ceremony string
		Style                  template.CSS
	}{Status: status, Style: template.CSS(surfacepage.OperatorStyle)}
	if len(row.Action) != 0 && status.Href != "" {
		a, err := approval.DecodeOperatorAction(row.Action)
		digest := sha256.Sum256(row.Action)
		if err != nil || a.ID != id || a.Episode != row.Episode || a.Kind != row.Kind || !bytes.Equal(digest[:], row.Digest) {
			d.operatorError(w, store.ErrOperatorConflict)
			return
		}
		card.Review, card.Task = a.Review, a.Task
		if row.State == "requested" && len(row.Challenge) == 32 && row.CreatedAt <= now {
			card.Ceremony, err = operatorCeremony(ctx, ro, row, status.Href+"/confirm")
			if err != nil {
				d.operatorError(w, err)
				return
			}
		}
	}
	setSurfaceHeaders(w)
	_ = operatorCard.Execute(w, card)
}

func operatorScript(w http.ResponseWriter, _ *http.Request, _ []string) {
	writeSurfaceAsset(w, "text/javascript; charset=utf-8", surfacepage.OperatorScript)
}
