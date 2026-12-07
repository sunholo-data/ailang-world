package authority

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"strings"
	"time"

	"github.com/sunholo-data/ailang-world/host/broker"
	"github.com/sunholo-data/ailang-world/host/store"
)

type approvedPackageMint struct {
	episode, worktree, moduleRoot string
	review                        broker.PackageReservationReview
}

type packageMintStore interface {
	ListPackageReservations(context.Context, string) ([]store.PackageReservation, error)
	MintSessionWithPackageReservation(context.Context, store.SessionRow, store.PackageReservation) error
	ResolveSession(context.Context, string) (store.SessionRow, bool, error)
	RevokeSession(context.Context, string) error
}

type lockPackageMint func(episode string) (packageMintStore, func(), error)

// MintStagedPackageWorker is the staged adapter, unreachable from production
// commands. The caller must hold the terminal episode lock through delivery.
func MintStagedPackageWorker(ctx context.Context, episode, worktree, moduleRoot string, review broker.PackageReservationReview,
	binding ProfileBinding, grants []broker.Capability, ttl, now int64, deliver func(string) error,
	openWriter func() (*store.Credentials, error)) (store.SessionRow, error) {
	_, _, row, err := mintPackageWorker(ctx, approvedPackageMint{episode, worktree, moduleRoot, review},
		binding, grants, ttl, now, deliver, func(string) (packageMintStore, func(), error) {
			st, err := openWriter()
			return st, func() { _ = st.Close() }, err
		})
	return row, err
}

// mintPackageWorker takes the credentials writer while the caller holds the
// terminal episode lock through revalidation, commit, and delivery.
func mintPackageWorker(ctx context.Context, approved approvedPackageMint, binding ProfileBinding,
	grants []broker.Capability, ttl, now int64, deliver func(string) error, lock lockPackageMint) (string, string, store.SessionRow, error) {
	raw, id, row, err := newMintSession(approved.episode, binding, grants, ttl, now, func() error {
		return broker.ValidatePackageWorkerGrantSet(grants)
	})
	if err != nil {
		return "", "", store.SessionRow{}, err
	}
	index := slices.IndexFunc(grants, func(g broker.Capability) bool { return strings.HasPrefix(g.Scope, "package:") })
	if index < 0 {
		return "", "", store.SessionRow{}, errors.New("authority: worker mint needs a package scope")
	}
	scope := grants[index].Scope
	st, release, err := lock(approved.episode)
	if err != nil {
		return "", "", store.SessionRow{}, err
	}
	defer release()

	if review, err := broker.ReviewPackageReservation(approved.worktree, scope, approved.moduleRoot); err != nil || review != approved.review {
		return "", "", store.SessionRow{}, errors.Join(errors.New("authority: approved package review changed"), err)
	}
	census, err := st.ListPackageReservations(ctx, approved.episode)
	if err != nil {
		return "", "", store.SessionRow{}, err
	}
	dir := strings.TrimPrefix(scope, "package:")
	for _, reserved := range census {
		if broker.PackageReservationOverlap(dir, strings.TrimPrefix(reserved.Scope, "package:")) {
			return "", "", store.SessionRow{}, fmt.Errorf("authority: package scope %q overlaps reservation %q", scope, reserved.Scope)
		}
	}
	reservation, cleanup, err := approved.review.Create()
	if err != nil {
		return "", "", store.SessionRow{}, err
	}
	if err := st.MintSessionWithPackageReservation(ctx, row, reservation); err != nil {
		// The store does not classify commit errors. Only unchanged durable
		// state under the writer lock proves that cleanup is safe.
		readCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 3*time.Second)
		defer cancel()
		_, found, lookupErr := st.ResolveSession(readCtx, row.CredentialID)
		after, censusErr := st.ListPackageReservations(readCtx, approved.episode)
		if cleanup != nil && !found && lookupErr == nil && censusErr == nil && slices.Equal(census, after) {
			err = errors.Join(err, cleanup())
		}
		return "", "", store.SessionRow{}, errors.Join(err, lookupErr, censusErr)
	}
	if err := deliver(raw); err != nil {
		revokeCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 3*time.Second)
		defer cancel()
		return "", "", store.SessionRow{}, errors.Join(err, st.RevokeSession(revokeCtx, row.CredentialID))
	}
	return raw, id, row, nil
}
