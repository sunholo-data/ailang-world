package main

// Row 243 V4 S10b (design §4.3 F1 step 3, §3.3 finish body and PR prompt, S10 plan §1.5): the
// runner's V3 issuance. One canonical finish argv, the V3 CLI's, so a surface finish and the same
// typed command freeze byte-identical cards; the journal's check receipts as the terminal body's
// check rows; then the frozen card, linked before its V3 row is put, and re-put only from those
// frozen bytes after a restart.

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"strings"
	"syscall"
	"time"

	"github.com/sunholo-data/ailang-world/host/approval"
	"github.com/sunholo-data/ailang-world/host/broker"
	"github.com/sunholo-data/ailang-world/host/store"
)

var errOperatorFinishCard = errors.New("PR confirmation was not issued; the local commit is retained")

var errOperatorFinishJournalBody = errors.New("finish journal does not match its pinned checks; the PR body cannot be rendered")

// operatorFinishVerbArgv is canonicalFinishArgv's line for an admitted surface finish: the
// flags in fs.Visit's lexical order (--confirm-on-surface, --preset, --ready), never
// approval.OperatorArgv's review order.
func operatorFinishVerbArgv(episode string, o approval.OperatorOptions) []string {
	argv := []string{"ailang-worldd", "episode", "finish", episode}
	if o.ConfirmOnSurface {
		argv = append(argv, "--confirm-on-surface")
	}
	argv = append(argv, "--preset", o.Preset)
	if o.Ready {
		argv = append(argv, "--ready")
	}
	return argv
}

// operatorFinishBodyChecks maps the runner journal's check receipts onto the terminal body's
// rows. The journal must hold one receipt per pinned check, in order and by name. A runner never
// runs an unsandboxed check, so such a pin is refused here as well.
func operatorFinishBodyChecks(journal []store.OperatorFinishCheck, pinned []store.StartCheck) ([]finishCheckResult, error) {
	if len(journal) != len(pinned) {
		return nil, errOperatorFinishJournalBody
	}
	out := make([]finishCheckResult, 0, len(journal))
	for i, receipt := range journal {
		if receipt.Name != pinned[i].Name || pinned[i].Unsandboxed || receipt.Result != "passed" && receipt.Result != "failed" {
			return nil, errOperatorFinishJournalBody
		}
		out = append(out, finishCheckResult{Name: receipt.Name, Passed: receipt.Result == "passed", Entry: receipt.Entry, Ref: receipt.Ref})
	}
	return out, nil
}

// issueFinishCard is consumeFinish's turn when no finish needs local work: a committed action gets
// its frozen V3 card, or an awaiting card gets the V3 row a restart lost. It returns
// store.ErrOperatorMissing when neither exists, as NextOperatorFinish does. The action may belong
// to a previous runner process: every write first proves this runner's heartbeat is the live one
// (one kernel runner lock, operator_runner.go), and the effect keeps the action's recorded owner,
// as consumeFinish's observation and start recovery do, so a live runner's action is never taken.
func (e serviceEnv) issueFinishCard(ctx context.Context, c runnerConfig, h store.OperatorHeartbeat, src operatorStartSource,
	ro *store.Credentials) error {
	row, err := ro.NextOperatorFinishCard(ctx, src.clock())
	if err != nil {
		return err
	}
	a, m, _, err := finishManifestForRow(c, row)
	if err != nil {
		return err
	}
	cas := operatorPreparationCAS(row)
	if row.State == "awaiting-pr-confirmation" {
		card, err := ro.OperatorFinishCard(ctx, cas)
		if err != nil {
			return err
		}
		// Expiry before dispatch keeps the commit and card evidence. The store
		// compares the action and reservation again in the update.
		if src.clock() >= card.ExpiresAt {
			return expireFinishCard(e, c, h, cas, row.Owner, card, src.clock())
		}
		// The selector chose it for a lost row (re-put) or an approved one (read-back); a row it
		// cannot read is the read-back's refusal, never a re-put.
		if _, found, err := ro.VerbRequest(ctx, card.Request); err != nil || found {
			return e.readBackFinishCard(ctx, c, h, src, ro, row, m, cas, card)
		}
		return putFinishCard(e, c, h, cas, row.Episode, src.clock())
	}
	auth, err := planOperatorFinishAuth(c, m.Remote.URL)
	if err != nil {
		return err
	}
	lock, err := store.OpenOperatorEpisodeLock(c.Credentials, row.Episode)
	if errors.Is(err, syscall.EWOULDBLOCK) {
		return operatorFinishBusy(row.ID)
	}
	if err != nil {
		return err
	}
	defer lock.Close() // OpenOperatorEpisodeLock verified it; no descriptor is lent here.
	// The commit is durable, so the signed deadline proves what was approved (as an observation
	// does); the card is a new key's authority and carries its own expiry.
	if _, err := verifyOperatorFinishPrep(ctx, ro, a, min(src.clock(), row.ExpiresAt-1), cas, row.Owner); err != nil {
		return err
	}
	if m.Successor != nil {
		if err := e.verifyRetainedFinish(ctx, c, src, ro, row, m); err != nil {
			return err
		}
	}
	hasLabel, err := auth.prepare(ctx)
	if err != nil {
		return err
	}
	card, err := e.freezeFinishCard(ctx, c, ro, row, a, m, auth.Repo, hasLabel, src.clock())
	if err != nil {
		return err
	}
	err = runnerWrite(c.Credentials, func(db *store.Credentials) error {
		write, cancel := e.operatorContext(time.Second)
		defer cancel()
		if err := liveRunner(write, db, h); err != nil {
			return err
		}
		return db.LinkOperatorFinishCard(write, cas, row.Owner, card, src.clock())
	})
	if err != nil {
		return errors.Join(errOperatorFinishCard, err)
	}
	cas.Generation++ // LinkOperatorFinishCard's CAS: the awaiting action's generation
	return putFinishCard(e, c, h, cas, row.Episode, src.clock())
}

// liveRunner refuses unless this runner's heartbeat is the live one in the store it writes.
func liveRunner(ctx context.Context, db *store.Credentials, h store.OperatorHeartbeat) error {
	live, err := db.OperatorHeartbeat(ctx)
	if err != nil || live.Owner != h.Owner {
		return store.ErrOperatorRunner
	}
	return nil
}

// finishCardBody is the PR body of the actual commit (§1.5 premise 4) from the journal, the
// episode start and the live report: freezeFinishCard freezes it, and F6 recomputes it.
func finishCardBody(ctx context.Context, c runnerConfig, ro *store.Credentials, row store.OperatorActionRow,
	m store.OperatorFinishReview) (store.OperatorFinishJournal, *store.EpisodeStart, string, error) {
	// The selector and LinkOperatorFinishCard both require the observed local-commit-done SHA.
	j, err := ro.ReadOperatorFinishJournal(ctx, operatorPreparationCAS(row))
	if err != nil {
		return j, nil, "", errOperatorFinishUncertain
	}
	start, err := ro.EpisodeStart(ctx, m.Episode)
	if err != nil || start == nil || start.Remote != m.Remote || start.Base != m.Base {
		return j, nil, "", errOperatorFinishUncertain
	}
	checks, err := operatorFinishBodyChecks(j.Checks, m.Checks)
	if err != nil {
		return j, nil, "", err
	}
	_, rep, err := fetchReport(ctx, finishClient(c.Address), m.Episode)
	if err != nil || rep.Episode != m.Episode {
		return j, nil, "", errOperatorFinishEligibility
	}
	body, err := renderReportMarkdown(rep, c.World, reportAdditions{Checks: checks, Commit: j.Commit.SHA,
		Unattributed: m.Unattributed, Protected: m.Protected, Finish: true})
	return j, start, body, err
}

// freezeFinishCard builds the canonical V3 request from the actual commit and body (§1.5
// premises 1, 2 and 4) and draws its id and challenge. Nothing is written.
func (e serviceEnv) freezeFinishCard(ctx context.Context, c runnerConfig, ro *store.Credentials, row store.OperatorActionRow,
	a approval.OperatorAction, m store.OperatorFinishReview, repo string, hasLabel bool, now int64) (store.OperatorFinishCard, error) {
	var card store.OperatorFinishCard
	j, start, body, err := finishCardBody(ctx, c, ro, row, m)
	if errors.Is(err, errOperatorFinishUncertain) || errors.Is(err, errOperatorFinishJournalBody) {
		return card, err
	}
	if err != nil {
		return card, errors.Join(errOperatorFinishCard, err)
	}
	// The reviewed message is the title, then the frozen paragraph and trailer (frozen()).
	title, _, _ := strings.Cut(m.Commit.Message, "\n\n")
	scope := broker.FinishApprovalScope{Repository: repo, Remote: m.Remote.URL, Head: start.Branch, SHA: j.Commit.SHA,
		Base: start.Base.Branch, TitleSHA256: finishSHA([]byte(title)), BodySHA256: finishSHA([]byte(body)),
		Draft: !a.Options.Ready, CreateLabel: !hasLabel, ExpiresAt: now + 900}
	scopeText := broker.FormatFinishApprovalScope(scope)
	_, canon, err := finishVerbRequest(surfaceFinish{ep: m.Episode, sha: j.Commit.SHA, argv: operatorFinishVerbArgv(m.Episode, a.Options),
		scope: scope, scopeText: scopeText, title: title, body: body, committer: m.Commit.Committer, protected: m.Protected})
	if err != nil {
		return card, errors.Join(errOperatorFinishCard, err)
	}
	var id [8]byte
	var challenge [32]byte
	if e.terminal.random == nil || e.terminal.random(id[:]) != nil || e.terminal.random(challenge[:]) != nil {
		return card, fmt.Errorf("%w: no randomness for the request id and challenge", errOperatorFinishCard)
	}
	digest := sha256.Sum256(canon)
	return store.OperatorFinishCard{Request: "vr-" + hex.EncodeToString(id[:]), SHA: j.Commit.SHA, Bytes: canon,
		Digest: hex.EncodeToString(digest[:]), Challenge: hex.EncodeToString(challenge[:]), CreatedAt: now,
		ExpiresAt: now + int64(approval.VerbRequestLifetime/time.Second)}, nil
}

// putFinishCard is the runner's one V3 put: the row is the frozen card's own bytes, id,
// challenge and expiry, both on issuance and when a restart finds the row absent. It puts the
// link receipt it reads back in the same writer (S10c, judge-453 m3-link-err): only a card the
// action at cas awaits is ever put, so a link that did not land can never become a standalone
// card. The store refuses it while the action no longer awaits the card or another live request
// is pending.
func putFinishCard(e serviceEnv, c runnerConfig, h store.OperatorHeartbeat, cas store.OperatorCAS, episode string, now int64) error {
	err := runnerWrite(c.Credentials, func(db *store.Credentials) error {
		write, cancel := e.operatorContext(time.Second)
		defer cancel()
		card, err := db.OperatorFinishCard(write, cas)
		if err != nil {
			return err
		}
		if err := liveRunner(write, db, h); err != nil {
			return err
		}
		return db.PutVerbRequest(write, card.Row(episode), now)
	})
	if err != nil {
		return errors.Join(errOperatorFinishCard, err)
	}
	return nil
}

// expireFinishCard is the runner's one expiry transition of an awaiting card (design §3.3, judge-454
// N1). Like every runner write it first proves this runner's heartbeat is the live one, and the
// store keeps everything but the action's state, owner and generation.
func expireFinishCard(e serviceEnv, c runnerConfig, h store.OperatorHeartbeat, cas store.OperatorCAS, owner string,
	card store.OperatorFinishCard, now int64) error {
	return runnerWrite(c.Credentials, func(db *store.Credentials) error {
		write, cancel := e.operatorContext(time.Second)
		defer cancel()
		if err := liveRunner(write, db, h); err != nil {
			return err
		}
		return db.ExpireOperatorFinishCard(write, cas, owner, card, now)
	})
}
