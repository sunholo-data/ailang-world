package main

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"io"
	"time"

	"github.com/sunholo-data/ailang-world/host/approval"
	"github.com/sunholo-data/ailang-world/host/authority"
	"github.com/sunholo-data/ailang-world/host/store"
)

var errOnboardingSimulatedCrash = errors.New("simulated onboarding crash")

type onboardingPublishHooks struct {
	beforeGate func(gate string) error
	afterStep  func(step string) error
	fileOps    onboardingFileOps
	rng        io.Reader
}

func (h *onboardingPublishHooks) runBeforeGate(gate string) error {
	if h != nil && h.beforeGate != nil {
		return h.beforeGate(gate)
	}
	return nil
}

func (h *onboardingPublishHooks) runAfterStep(step string) error {
	if h != nil && h.afterStep != nil {
		return h.afterStep(step)
	}
	return nil
}

func (h *onboardingPublishHooks) ops() onboardingFileOps {
	if h == nil {
		return defaultOnboardingFileOps(onboardingFileOps{})
	}
	return defaultOnboardingFileOps(h.fileOps)
}

func (h *onboardingPublishHooks) reader() io.Reader {
	if h == nil {
		return nil
	}
	return h.rng
}

type onboardingGateSnapshot struct {
	Pol    onboardingValidatedPolicy
	UID    int
	Row    store.OnboardingActionRow
	Action approval.OnboardingAction
	Proof  *approval.SignedOnboardingAction
}

func onboardingHeartbeatReady(hb store.OperatorHeartbeat, owner store.OperatorOwner, build, policyDigest string, now int64) bool {
	if hb.Owner != owner {
		return false
	}
	if hb.Readiness == approval.OnboardingProfilePropose {
		return hb.Available(build, approval.OnboardingProfilePropose, now)
	}
	if !hb.Available(build, "start", now) {
		return false
	}
	var top map[string]json.RawMessage
	if len(hb.Catalogue) == 0 || len(hb.Catalogue) > 16*approval.MaxOperatorActionBytes || json.Unmarshal(hb.Catalogue, &top) != nil {
		return false
	}
	raw, ok := top[store.OperatorOnboardingCatalogueKey]
	if !ok {
		return false
	}
	var cap store.OperatorOnboardingCapability
	if approval.DecodeOperatorObject(raw, &cap, "kind", "policy") != nil {
		return false
	}
	return cap.Kind == approval.OnboardingProfilePropose && cap.Policy == policyDigest
}

func (e serviceEnv) recheckOnboardingGate(
	ctx context.Context,
	id string,
	wantState string,
	wantGen int64,
	wantOwner store.OperatorOwner,
	wantDigest [32]byte,
	wantArtifact []byte,
	rewalk bool,
) (onboardingGateSnapshot, error) {
	var out onboardingGateSnapshot
	snap, err := e.installedOnboardingService()
	if err != nil {
		return out, err
	}
	pol, err := e.readInstalledOnboardingPolicy(true)
	if err != nil {
		return out, err
	}
	if pol.Service != snap.Service || pol.Store != snap.Credentials || pol.ProfilesDir != snap.ProfilesDir {
		return out, errors.New("onboarding service snapshot drifted from policy")
	}
	ro, err := store.OpenCredentialsReadOnly(runnerDB(pol.Store))
	if err != nil {
		return out, err
	}
	defer ro.Close()
	now := e.terminal.now()
	row, err := ro.ReadOnboardingAction(ctx, id, now)
	if err != nil {
		return out, err
	}
	if row.State == "expired" || now >= row.ExpiresAt {
		return out, store.ErrOperatorExpired
	}
	if row.State != wantState || row.Generation != wantGen {
		return out, store.ErrOperatorConflict
	}
	if wantOwner != (store.OperatorOwner{}) {
		if !row.Owner.Valid || !row.OwnerGeneration.Valid ||
			row.Owner.String != wantOwner.Nonce || row.OwnerGeneration.Int64 != wantOwner.Generation {
			return out, store.ErrOperatorRunner
		}
		hb, hbErr := ro.OperatorHeartbeat(ctx)
		if hbErr != nil || !onboardingHeartbeatReady(hb, wantOwner, pol.Service.Build, pol.Digest, now) {
			return out, store.ErrOperatorRunner
		}
	}
	if row.Kind != approval.OnboardingProfilePropose || row.Store != pol.Store ||
		row.CreatedAt <= 0 || row.ExpiresAt-row.CreatedAt > int64(approval.OnboardingActionLifetime/time.Second) ||
		!row.ConfirmedAt.Valid || row.ConfirmedAt.Int64 > now ||
		!row.Envelope.Valid || !row.Artifact.Valid || len(row.Digest.V) != 32 ||
		!bytes.Equal(row.Digest.V, wantDigest[:]) || sha256.Sum256(row.Envelope.V) != wantDigest ||
		!bytes.Equal(row.Artifact.V, wantArtifact) || len(row.Challenge.V) != 32 ||
		!row.Assertion.Valid || len(row.Assertion.V) == 0 || !row.ApprovedBy.Valid || row.ApprovedBy.String == "" {
		return out, store.ErrOperatorConflict
	}
	action, err := approval.DecodeOnboardingAction(row.Envelope.V)
	if err != nil {
		return out, err
	}
	if action.Kind != approval.OnboardingProfilePropose || action.Profile == nil ||
		action.Store != pol.Store || action.Service != pol.Service || action.Policy != pol.Digest ||
		action.Destination != pol.ProfilesDir || action.DestinationID != pol.ProfilesID ||
		action.Target != row.Basename || action.Target != action.Profile.Project+".proposed.json" ||
		action.Artifact != serviceHash(row.Artifact.V) {
		return out, store.ErrOperatorConflict
	}
	proof, err := authority.RecheckOnboardingAction(ctx, ro, action, [32]byte(row.Challenge.V), row.ExpiresAt, now, row.Assertion.V, row.ApprovedBy.String)
	if err != nil {
		return out, err
	}
	_, counter, ok := proof.PasskeyUse()
	if !ok || counter == 0 || proof.Binds(action, [32]byte(row.Challenge.V), row.ExpiresAt) != nil || proof.ApprovedBy() != row.ApprovedBy.String {
		return out, approval.ErrNotVerified
	}
	if rewalk {
		if err := recheckOnboardingProfileDraft(row, pol); err != nil {
			return out, err
		}
	}
	return onboardingGateSnapshot{Pol: pol, UID: snap.UID, Row: row, Action: action, Proof: proof}, nil
}

func (e serviceEnv) publishOnboardingProfile(
	ctx context.Context,
	row store.OnboardingActionRow,
	owner store.OperatorOwner,
	hooks *onboardingPublishHooks,
) error {
	if row.State != "confirmed" || !row.Digest.Valid || len(row.Digest.V) != 32 || !row.Artifact.Valid || len(row.Artifact.V) == 0 {
		return store.ErrOperatorConflict
	}
	wantDigest := [32]byte(row.Digest.V)
	wantArtifact := bytes.Clone(row.Artifact.V)

	if err := hooks.runBeforeGate("claim"); err != nil {
		return err
	}
	preClaim, err := e.recheckOnboardingGate(ctx, row.ID, "confirmed", row.Generation, store.OperatorOwner{}, wantDigest, wantArtifact, true)
	if err != nil {
		return err
	}
	confirmedCAS := store.OperatorCAS{ID: row.ID, Generation: row.Generation, Digest: wantDigest}
	if err := runnerWrite(preClaim.Pol.Store, func(wr *store.Credentials) error {
		return wr.ClaimOnboarding(ctx, confirmedCAS, owner, e.terminal.now())
	}); err != nil {
		return err
	}
	if err := hooks.runAfterStep("claim"); err != nil {
		return err
	}

	claimedGen := row.Generation + 1
	claimedCAS := store.OperatorCAS{ID: row.ID, Generation: claimedGen, Digest: wantDigest}
	if err := hooks.runBeforeGate("reserve"); err != nil {
		return err
	}
	preReserve, err := e.recheckOnboardingGate(ctx, row.ID, "claimed", claimedGen, owner, wantDigest, wantArtifact, true)
	if err != nil {
		e.settlePreReserveRefusal(ctx, preClaim.Pol.Store, row.ID, claimedGen, owner, err)
		return err
	}
	if err := runnerWrite(preReserve.Pol.Store, func(wr *store.Credentials) error {
		return wr.ReserveOnboarding(ctx, claimedCAS, owner, preReserve.Proof, e.terminal.now())
	}); err != nil {
		e.settlePreReserveRefusal(ctx, preReserve.Pol.Store, row.ID, claimedGen, owner, err)
		return err
	}
	if err := hooks.runAfterStep("reserve"); err != nil {
		return err
	}

	runningGen := claimedGen + 1
	runningCAS := store.OperatorCAS{ID: row.ID, Generation: runningGen, Digest: wantDigest}
	markUncertain := func(cause error) error {
		if errors.Is(cause, errOnboardingSimulatedCrash) {
			return cause
		}
		_ = runnerWrite(preReserve.Pol.Store, func(wr *store.Credentials) error {
			return wr.UncertainOnboarding(ctx, runningCAS, owner)
		})
		return cause
	}

	destDir, destID, err := openOnboardingDestDir(preReserve.Pol, preReserve.Action)
	if err != nil {
		return markUncertain(err)
	}
	defer destDir.Close()

	guard := func(gate string, rewalk bool) error {
		if err := hooks.runBeforeGate(gate); err != nil {
			return err
		}
		_, err := e.recheckOnboardingGate(ctx, row.ID, "running", runningGen, owner, wantDigest, wantArtifact, rewalk)
		return err
	}
	pinStage := func(ino uint64) error {
		return runnerWrite(preReserve.Pol.Store, func(wr *store.Credentials) error {
			return wr.StageOnboarding(ctx, runningCAS, owner, ino, e.terminal.now())
		})
	}
	installedID, verifiedBytes, err := stageAndPublishOnboardingFile(
		destDir, destID, preReserve.UID, preReserve.Action, wantArtifact,
		hooks.ops(), hooks.reader(), guard, pinStage, hooks.runAfterStep,
	)
	if err != nil {
		return markUncertain(err)
	}
	if err := runnerWrite(preReserve.Pol.Store, func(wr *store.Credentials) error {
		return wr.ObserveOnboarding(ctx, runningCAS, owner, installedID, verifiedBytes, e.terminal.now())
	}); err != nil {
		return markUncertain(err)
	}
	return hooks.runAfterStep("observe")
}

func (e serviceEnv) settlePreReserveRefusal(ctx context.Context, storePath, id string, claimedGen int64, owner store.OperatorOwner, cause error) {
	if errors.Is(cause, errOnboardingSimulatedCrash) || errors.Is(cause, store.ErrOperatorRunner) {
		return
	}
	if errors.Is(cause, store.ErrOperatorExpired) {
		_ = runnerWrite(storePath, func(wr *store.Credentials) error {
			return wr.ExpireClaimedOnboarding(ctx, id, claimedGen, e.terminal.now())
		})
		return
	}
	_ = runnerWrite(storePath, func(wr *store.Credentials) error {
		return wr.FailOnboarding(ctx, id, claimedGen, owner, e.terminal.now())
	})
}
