package daemon

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"strings"

	"github.com/sunholo-data/ailang-world/host/authority"
	"github.com/sunholo-data/ailang-world/host/broker"
	"github.com/sunholo-data/ailang-world/host/store"
)

// MatchesObserved also recognizes a matching historical terminal write
// whose used head landed and whose episode head did not.
func (a EpisodeFinish) MatchesObserved(b EpisodeFinish) bool {
	return a.Episode == b.Episode && a.Branch == b.Branch && a.Base == b.Base && a.Commit == b.Commit &&
		a.Remote == b.Remote && a.PR == b.PR && a.Approval == b.Approval && a.Scope == b.Scope && a.Outcome == b.Outcome
}

func (d *Daemon) verifyObservedFinish(ctx context.Context, in FinishRequest, now int64) (store.OperatorFinishDispatch, error) {
	var empty store.OperatorFinishDispatch
	bad := errors.New("dispatch receipt does not prove this finish")
	ro, err := store.OpenCredentialsReadOnly(d.credentialsPath)
	if err != nil {
		return empty, err
	}
	defer ro.Close()
	row, err := ro.OperatorAction(ctx, in.Action, now)
	if err != nil || row.Episode != in.Record.Episode {
		return empty, bad
	}
	actual, key, card, verb, err := ro.ReadOperatorFinishDispatch(ctx, row, now)
	if err != nil {
		return empty, bad
	}
	step, err := ro.OperatorStep(ctx, key)
	sum := sha256.Sum256(step.Receipt)
	var receipt store.OperatorFinishRecordReceipt
	if err != nil || step.Owner != row.Owner || step.Phase != "observed" || step.Version != 2 ||
		in.Evidence != hex.EncodeToString(sum[:]) || json.Unmarshal(step.Receipt, &receipt) != nil {
		return empty, bad
	}
	actual.Previous = receipt.Dispatch.Previous
	if receipt.Dispatch != actual || receipt.Ref != "" {
		return empty, bad
	}
	scope, err := broker.ParseFinishApprovalScope(actual.Scope)
	start, startErr := ro.EpisodeStart(ctx, row.Episode)
	pr := actual.PR
	record := in.Record
	if err != nil || startErr != nil || start == nil || start.Remote.URL != scope.Remote ||
		start.Branch != scope.Head || start.Base.Branch != scope.Base || start.Base.SHA != record.Base ||
		actual.Push.Remote != scope.Remote || actual.Push.Ref != "refs/heads/"+scope.Head || actual.Push.SHA != scope.SHA ||
		!strings.EqualFold(scope.Repository, githubOriginSlug(scope.Remote)) ||
		actual.StartedAt >= scope.ExpiresAt || pr.Draft != scope.Draft ||
		pr.Href(scope.Repository) == "" || actual.Decision != record.Approval || record.Scope != actual.Scope ||
		record.ReportSHA256 != scope.BodySHA256 || record.Outcome != "done" ||
		record.PR != (FinishPR{URL: pr.URL, Number: pr.Number, Draft: pr.Draft}) {
		return empty, bad
	}
	challenge, err := hex.DecodeString(card.Challenge)
	if err != nil || len(challenge) != 32 {
		return empty, bad
	}
	signed, err := authority.RecheckVerb(ctx, ro, authority.VerbJudgeInput{Digest: sha256.Sum256(card.Bytes),
		Challenge: [32]byte(challenge), ExpiresAt: card.ExpiresAt, Now: now}, verb.Artifact)
	if err != nil || signed.ApprovedBy() != actual.Approver {
		return empty, bad
	}
	return actual, nil
}
