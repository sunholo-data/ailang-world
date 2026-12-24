package main

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"os"
	"slices"
	"strings"

	"github.com/sunholo-data/ailang-world/host/approval"
	"github.com/sunholo-data/ailang-world/host/authority"
	"github.com/sunholo-data/ailang-world/host/store"
	"golang.org/x/sys/unix"
)

func runnerHeartbeatAdmitsOnboarding(hb store.OperatorHeartbeat, owner store.OperatorOwner, a approval.OnboardingAction, now int64) bool {
	if hb.Readiness == a.Kind {
		return hb.Owner == owner && hb.Available(a.Service.Build, a.Kind, now)
	}
	var top map[string]json.RawMessage
	var cap store.OperatorOnboardingCapability
	if len(hb.Catalogue) == 0 || len(hb.Catalogue) > 16*approval.MaxOperatorActionBytes || json.Unmarshal(hb.Catalogue, &top) != nil {
		return false
	}
	raw, ok := top[store.OperatorOnboardingCatalogueKey]
	if !ok || approval.DecodeOperatorObject(raw, &cap, "kind", "policy") != nil {
		return false
	}
	return hb.Owner == owner && hb.Available(a.Service.Build, "start", now) &&
		a.Kind == approval.OnboardingProfilePropose && cap.Kind == approval.OnboardingProfilePropose && cap.Policy == a.Policy
}

func recheckOnboardingPostLinkFacts(row store.OnboardingActionRow, action approval.OnboardingAction, pol onboardingValidatedPolicy) error {
	project, wantActive, err := onboardingTargetNames(row.Basename)
	if err != nil || action.Profile == nil || action.Profile.Project != project ||
		pol.Health.Status != "ok" || pol.Health.Build.ExecutableSHA256 != pol.Service.Build {
		return refuseOnboardingDraft("invalid post-link project or health")
	}
	for _, ep := range pol.Health.ExecProfiles {
		if strings.EqualFold(ep.Project, project) || strings.EqualFold(ep.File, wantActive) || strings.EqualFold(ep.File, row.Basename) {
			return refuseOnboardingDraft("project %s loaded during publish", project)
		}
	}
	for _, ex := range pol.Health.ExecProfilesExcluded {
		if strings.EqualFold(ex.Project, project) || strings.EqualFold(ex.File, wantActive) || strings.EqualFold(ex.File, row.Basename) {
			return refuseOnboardingDraft("project %s excluded during publish", project)
		}
	}
	destDir, destID, err := openOnboardingDirExact(pol.ProfilesDir)
	if err != nil || destID != pol.ProfilesID {
		if err == nil {
			_ = destDir.Close()
		}
		return refuseOnboardingDraft("profiles directory identity drifted")
	}
	defer destDir.Close()
	entries, err := readOnboardingDirEntries(destDir)
	var ast unix.Stat_t
	if err != nil || slices.ContainsFunc(entries, func(e string) bool { return strings.EqualFold(e, wantActive) }) ||
		!errors.Is(unix.Fstatat(int(destDir.Fd()), wantActive, &ast, unix.AT_SYMLINK_NOFOLLOW), os.ErrNotExist) {
		return refuseOnboardingDraft("active profile collision during publish")
	}
	walk, err := walkOnboardingCheckout(pol.Roots, action.Checkout, action.CheckoutChain)
	if err != nil {
		return refuseOnboardingDraft("%v", err)
	}
	defer walk.Close()
	gomod1, gomodID1, err1 := readOnboardingRegularAt(walk.CheckoutDir(), "go.mod", int64(previewReadCap))
	draft, dErr := collectOnboardingGoProposal(walk, project, pol.Go)
	gomod2, gomodID2, err2 := readOnboardingRegularAt(walk.CheckoutDir(), "go.mod", int64(previewReadCap))
	if err1 != nil || dErr != nil || err2 != nil || gomodID1 != gomodID2 || !bytes.Equal(gomod1, gomod2) ||
		!bytes.Equal(draft.Bytes, row.Artifact.V) || !strings.Contains(action.Review, serviceHash(gomod1)) {
		return refuseOnboardingDraft("checkout or marker drifted after link")
	}
	return nil
}

func (e serviceEnv) publishOnboardingProposal(ctx context.Context, row store.OnboardingActionRow, owner store.OperatorOwner,
	lock *os.File, ops *onboardingFileOps, hook func(string) error) error {
	if lock == nil || len(row.Digest.V) != 32 {
		return store.ErrOperatorInput
	}
	cas := store.OperatorCAS{ID: row.ID, Generation: row.Generation, Digest: [32]byte(row.Digest.V)}
	pol, err := e.readInstalledOnboardingPolicy(true)
	if err != nil {
		return err
	}
	if row.Kind != approval.OnboardingProfilePropose || row.Store != pol.Store {
		return store.ErrOperatorInput
	}
	if row.State == "confirmed" {
		if hook != nil {
			if herr := hook("claim"); herr != nil {
				return herr
			}
		}
		if err := runnerWrite(pol.Store, func(wr *store.Credentials) error {
			return wr.ClaimOnboarding(ctx, cas, owner, e.terminal.now())
		}); err != nil {
			return err
		}
		cas.Generation++
	}
	recheck := func(boundary, wantState string, postLink bool) (*approval.SignedOnboardingAction, store.OnboardingActionRow, onboardingValidatedPolicy, int, error) {
		if hook != nil {
			if herr := hook(boundary); herr != nil {
				return nil, store.OnboardingActionRow{}, onboardingValidatedPolicy{}, 0, herr
			}
		}
		snap, err := e.installedOnboardingService()
		if err != nil {
			return nil, store.OnboardingActionRow{}, onboardingValidatedPolicy{}, 0, err
		}
		curPol, err := e.readInstalledOnboardingPolicy(true)
		if err != nil {
			return nil, store.OnboardingActionRow{}, onboardingValidatedPolicy{}, 0, err
		}
		ro, err := store.OpenCredentialsReadOnly(runnerDB(curPol.Store))
		if err != nil {
			return nil, store.OnboardingActionRow{}, onboardingValidatedPolicy{}, 0, err
		}
		defer ro.Close()
		now := e.terminal.now()
		cur, err := ro.ReadOnboardingAction(ctx, cas.ID, now)
		if err != nil {
			return nil, cur, curPol, snap.UID, err
		}
		hb, hbErr := ro.OperatorHeartbeat(ctx)
		if cur.State == "expired" || now >= cur.ExpiresAt {
			return nil, cur, curPol, snap.UID, store.ErrOperatorExpired
		}
		if cur.State != wantState || cur.Generation != cas.Generation || cur.Store != curPol.Store || cur.Kind != approval.OnboardingProfilePropose {
			return nil, cur, curPol, snap.UID, store.ErrOperatorConflict
		}
		if !cur.Owner.Valid || cur.Owner.String != owner.Nonce || !cur.OwnerGeneration.Valid || cur.OwnerGeneration.Int64 != owner.Generation || hbErr != nil {
			return nil, cur, curPol, snap.UID, store.ErrOperatorRunner
		}
		if !cur.Envelope.Valid || !cur.Artifact.Valid || !cur.Assertion.Valid || len(cur.Assertion.V) == 0 ||
			!cur.ApprovedBy.Valid || cur.ApprovedBy.String == "" || !cur.ConfirmedAt.Valid ||
			len(cur.Digest.V) != 32 || len(cur.Challenge.V) != 32 || cur.CreatedAt <= 0 ||
			cur.ExpiresAt-cur.CreatedAt > 600 || cur.ConfirmedAt.Int64 < cur.CreatedAt || now < cur.ConfirmedAt.Int64 ||
			sha256.Sum256(cur.Envelope.V) != cas.Digest || !bytes.Equal(cur.Digest.V, cas.Digest[:]) {
			return nil, cur, curPol, snap.UID, store.ErrOperatorInput
		}
		action, err := approval.DecodeOnboardingAction(cur.Envelope.V)
		if err != nil || action.ID != cur.ID || action.Kind != approval.OnboardingProfilePropose ||
			action.Store != curPol.Store || action.Service != curPol.Service || action.Policy != curPol.Digest ||
			action.Destination != curPol.ProfilesDir || action.DestinationID != curPol.ProfilesID || action.Target != cur.Basename ||
			len(cur.Artifact.V) == 0 || len(cur.Artifact.V) > previewReadCap || !bytes.HasSuffix(cur.Artifact.V, []byte("\n")) ||
			serviceHash(cur.Artifact.V) != action.Artifact {
			return nil, cur, curPol, snap.UID, store.ErrOperatorConflict
		}
		if !runnerHeartbeatAdmitsOnboarding(hb, owner, action, now) {
			return nil, cur, curPol, snap.UID, store.ErrOperatorRunner
		}
		proof, err := authority.RecheckOnboardingAction(ctx, ro, action, [32]byte(cur.Challenge.V), cur.ExpiresAt, now, cur.Assertion.V, cur.ApprovedBy.String)
		if err != nil {
			return nil, cur, curPol, snap.UID, err
		}
		if bErr := proof.Binds(action, [32]byte(cur.Challenge.V), cur.ExpiresAt); bErr != nil {
			return nil, cur, curPol, snap.UID, bErr
		}
		credID, signCount, ok := proof.PasskeyUse()
		if !ok || signCount == 0 || len(credID) == 0 {
			return nil, cur, curPol, snap.UID, approval.ErrNotVerified
		}
		if _, pk, pkOK, pkErr := ro.PasskeyByCredentialID(ctx, credID); pkErr != nil || !pkOK || pk.SignCount <= 0 || pk.SignCount < int64(signCount) {
			return nil, cur, curPol, snap.UID, approval.ErrNotVerified
		}
		if postLink {
			err = recheckOnboardingPostLinkFacts(cur, action, curPol)
		} else {
			err = recheckOnboardingProfileDraft(cur, curPol)
		}
		if err != nil {
			return nil, cur, curPol, snap.UID, err
		}
		return proof, cur, curPol, snap.UID, nil
	}

	proof, cur, curPol, uid, err := recheck("reserve", "claimed", false)
	if err != nil {
		now := e.terminal.now()
		if errors.Is(err, store.ErrOperatorExpired) || now >= row.ExpiresAt {
			_ = runnerWrite(pol.Store, func(wr *store.Credentials) error {
				return wr.ExpireClaimedOnboarding(ctx, cas.ID, cas.Generation, now)
			})
		} else if !errors.Is(err, store.ErrOperatorRunner) && !errors.Is(err, store.ErrOperatorConflict) {
			_ = runnerWrite(pol.Store, func(wr *store.Credentials) error {
				return wr.FailOnboarding(ctx, cas.ID, cas.Generation, owner, now)
			})
		}
		return err
	}
	if err := runnerWrite(curPol.Store, func(wr *store.Credentials) error {
		return wr.ReserveOnboarding(ctx, cas, owner, proof, e.terminal.now())
	}); err != nil {
		return err
	}
	cas.Generation++
	markUncertain := func() {
		_ = runnerWrite(pol.Store, func(wr *store.Credentials) error {
			return wr.UncertainOnboarding(ctx, cas, owner)
		})
	}
	destDir, destID, err := openOnboardingDirExact(curPol.ProfilesDir)
	if err != nil || destID != curPol.ProfilesID {
		if err == nil {
			_ = destDir.Close()
		}
		markUncertain()
		return errors.New("profiles directory open failed after reservation")
	}
	defer destDir.Close()
	fops := defaultOnboardingFileOps()
	if ops != nil {
		fops = *ops
	}
	pinStage := func(ino uint64) error {
		return runnerWrite(curPol.Store, func(wr *store.Credentials) error {
			return wr.StageOnboarding(ctx, cas, owner, ino, e.terminal.now())
		})
	}
	gate := func(boundary string) error {
		postLink := boundary == "dir-sync-1" || boundary == "stage-unlink" || boundary == "dir-sync-2"
		_, _, _, _, gerr := recheck(boundary, "running", postLink)
		return gerr
	}
	installedID, readback, err := stageAndPublishOnboardingFile(destDir, curPol.ProfilesID, uid, cas.ID, cur.Basename, cur.Artifact.V, fops, pinStage, gate)
	if err != nil {
		markUncertain()
		return err
	}
	if hook != nil {
		if herr := hook("receipt"); herr != nil {
			markUncertain()
			return herr
		}
	}
	if err := runnerWrite(curPol.Store, func(wr *store.Credentials) error {
		return wr.ObserveOnboarding(ctx, cas, owner, installedID, readback, e.terminal.now())
	}); err != nil {
		markUncertain()
		return err
	}
	return nil
}
