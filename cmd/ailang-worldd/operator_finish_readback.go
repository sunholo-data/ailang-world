package main

// Row 243 V4 S10c (design §4.3 F1 step 4, §3.3 finish body and PR prompt and Git push, §5.4
// TestOperatorFinishCardRefusal, TestOperatorFinishRejectReuse, TestOperatorFinishOwnBytes and
// TestOperatorFinishPreDispatchFence): the runner reads back a key's confirmation of its linked
// card with its own frozen bytes, re-runs F6 and records the one durable outcome, the push
// reservation. Nothing is pushed here; the push, label, PR, record, detach and revoke are S11.

import (
	"context"
	"encoding/hex"
	"errors"
	"fmt"
	"path/filepath"
	"strings"
	"syscall"
	"time"

	"github.com/sunholo-data/ailang-world/host/approval"
	"github.com/sunholo-data/ailang-world/host/store"
)

var errOperatorFinishApproval = errors.New("the PR confirmation does not verify; the local commit is retained")

var errOperatorFinishPreDispatch = errors.New("finish inputs changed after the PR confirmation (F6); the local commit is retained, request fresh review")

// readBackFinishCard verifies the consumed V3 row of an awaiting action against the frozen card
// alone (digest, challenge, expiry, request id and the enrolled key, never the served row's
// values), reads the world decision back over the card's own scope, then, under the episode lock,
// runs F6 and reserves the push in one store transaction. It never consults a reusable typed or
// another action's approval (finishReusableApproval). The frozen scope's +900 s is not a
// deadline here; the card's own expiry is (S10b plan §8 item 0). Like issuance, the action may
// be a previous runner process's: the write proves this runner's heartbeat is the live one and
// keeps the action's recorded owner.
func (e serviceEnv) readBackFinishCard(ctx context.Context, c runnerConfig, h store.OperatorHeartbeat, src operatorStartSource,
	ro *store.Credentials, row store.OperatorActionRow, m store.OperatorFinishReview, cas store.OperatorCAS, card store.OperatorFinishCard) error {
	r, err := approval.DecodeVerb(card.Bytes)
	if err != nil {
		return errOperatorFinishUncertain
	}
	v3, err := verifiedFinishCard(ctx, c, src, row, card, r)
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
	defer lock.Close() // OpenOperatorEpisodeLock verified it; no descriptor is lent to F6's reads.
	if err := finishPreDispatchFence(ctx, c, src, ro, row, m, card, r); err != nil {
		return err
	}
	err = runnerWrite(c.Credentials, func(db *store.Credentials) error {
		write, cancel := e.operatorContext(time.Second)
		defer cancel()
		if err := liveRunner(write, db, h); err != nil {
			return err
		}
		return db.ReserveOperatorFinishPush(write, cas, row.Owner, card, v3.ApprovedBy, v3.DecisionRef, src.clock())
	})
	if err != nil {
		return errors.Join(errOperatorFinishApproval, err)
	}
	return nil
}

// verifiedFinishCard verifies only the exact frozen card's consumed approval.
func verifiedFinishCard(ctx context.Context, c runnerConfig, src operatorStartSource, row store.OperatorActionRow,
	card store.OperatorFinishCard, r approval.VerbRequest) (store.VerbRequestRow, error) {
	var v3 store.VerbRequestRow
	digest, digestErr := hex.DecodeString(card.Digest)
	challenge, challengeErr := hex.DecodeString(card.Challenge)
	if digestErr != nil || challengeErr != nil || len(digest) != 32 || len(challenge) != 32 {
		return v3, errOperatorFinishUncertain
	}
	own := verbOwn{id: card.Request, ep: row.Episode, digest: [32]byte(digest), challenge: [32]byte(challenge), expires: card.ExpiresAt}
	v3, refusal, err := pollVerbRequest(runnerDB(c.Credentials), own, src.clock())
	switch {
	case err != nil:
		return v3, errors.Join(errOperatorFinishApproval, err)
	case refusal != "":
		return v3, fmt.Errorf("%w: %s", errOperatorFinishApproval, refusal)
	case v3.Outcome != store.VerbOutcomeApproved:
		return v3, fmt.Errorf("%w: request %s is not approved", errOperatorFinishApproval, card.Request)
	}
	if refusal := readBackFinishDecision(worldReader{ctx: ctx, c: finishClient(c.Address)}, v3.DecisionRef, v3.ApprovedBy, r.Scope); refusal != "" {
		return v3, fmt.Errorf("%w: %s", errOperatorFinishApproval, refusal)
	}
	return v3, nil
}

// finishPreDispatchFence is F6, immediately before the push reservation and under the episode
// lock: the episode's worktree of the start's repository (one branch per worktree, so it is the
// approved one), its remote is the approved one, HEAD is on the approved branch at the
// approved commit, whose subject is the card's title, and the body recomputed from the journal,
// start and live report is the card's body. Any change keeps the commit and asks for fresh review.
func finishPreDispatchFence(ctx context.Context, c runnerConfig, src operatorStartSource, ro *store.Credentials,
	row store.OperatorActionRow, m store.OperatorFinishReview, card store.OperatorFinishCard, r approval.VerbRequest) error {
	_, start, body, err := finishCardBody(ctx, c, ro, row, m)
	if err != nil {
		return errors.Join(errOperatorFinishPreDispatch, err)
	}
	auth, err := planOperatorFinishAuth(c, m.Remote.URL)
	if err != nil {
		return errors.Join(errOperatorFinishPreDispatch, err)
	}
	g, err := openOperatorFinishGit(auth, filepath.Join(src.workspace, m.Episode), start.Repo, nil)
	if err != nil {
		return errOperatorFinishPreDispatch
	}
	if _, err := g.config(ctx, start); err != nil {
		return errOperatorFinishPreDispatch
	}
	branch, err := g.git(ctx, nil, nil, "symbolic-ref", "HEAD")
	if err != nil || strings.TrimSpace(branch) != "refs/heads/"+start.Branch {
		return errOperatorFinishPreDispatch
	}
	head, err := g.git(ctx, nil, nil, "rev-parse", "--verify", "HEAD")
	if err != nil || strings.TrimSpace(head) != card.SHA {
		return errOperatorFinishPreDispatch
	}
	subject, err := g.git(ctx, nil, nil, "log", "-1", "--format=%s", "HEAD")
	if err != nil || strings.TrimSpace(subject) != r.Title {
		return errOperatorFinishPreDispatch
	}
	if m.Successor != nil {
		snapshot, _, err := g.snapshot(ctx, start)
		if err != nil || len(snapshot.Paths) != 0 || snapshot.Config != m.Commit.Snapshot.Config {
			return errOperatorFinishPreDispatch
		}
	}
	if body != r.Body {
		return errOperatorFinishPreDispatch
	}
	return nil
}
