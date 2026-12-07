package store

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strconv"

	"github.com/sunholo-data/ailang-world/host/verbs"
)

const packageReservationsVersion = 12

// PackageReservation holds the canonical grant scope and its verified directory identities.
type PackageReservation struct {
	Scope                string
	ParentDev, ParentIno uint64
	RootDev, RootIno     uint64
}

// ErrPackageReservationConflict reports a changed parent or root identity for a reserved scope.
var ErrPackageReservationConflict = errors.New("store: package reservation identity changed")

func (c *Credentials) checkPackageReservations(episode string) error {
	if !verbs.EpisodeIDPattern.MatchString(episode) {
		return fmt.Errorf("store: invalid package reservation episode %q", episode)
	}
	if c.version < packageReservationsVersion {
		return &OlderCredentialsStoreError{Path: c.display, Version: c.version, Need: packageReservationsVersion, Feature: "package reservations"}
	}
	return nil
}

func reservePackage(ctx context.Context, tx *sql.Tx, episode string, r PackageReservation) error {
	// Decimal TEXT preserves the full uint64 range, including values above SQLite's signed INTEGER range.
	// An exact match returns a row through a no-op update. A conflict skips the update.
	var matched int
	err := tx.QueryRowContext(ctx, `INSERT INTO package_reservations (episode_id, scope, parent_dev, parent_ino, root_dev, root_ino)
		VALUES (?, ?, ?, ?, ?, ?) ON CONFLICT (episode_id, scope) DO UPDATE SET scope = excluded.scope
		WHERE (parent_dev, parent_ino, root_dev, root_ino) = (excluded.parent_dev, excluded.parent_ino, excluded.root_dev, excluded.root_ino)
		RETURNING 1`, episode, r.Scope, strconv.FormatUint(r.ParentDev, 10), strconv.FormatUint(r.ParentIno, 10),
		strconv.FormatUint(r.RootDev, 10), strconv.FormatUint(r.RootIno, 10)).Scan(&matched)
	if errors.Is(err, sql.ErrNoRows) {
		return fmt.Errorf("%w for %q in episode %q", ErrPackageReservationConflict, r.Scope, episode)
	}
	return err
}

// ListPackageReservations reads one episode's reservations in scope order.
func (c *Credentials) ListPackageReservations(ctx context.Context, episode string) ([]PackageReservation, error) {
	if err := requireDeadline(ctx); err != nil {
		return nil, err
	}
	if err := c.checkPackageReservations(episode); err != nil {
		return nil, err
	}
	rows, err := c.db.QueryContext(ctx, `SELECT scope, parent_dev, parent_ino, root_dev, root_ino FROM package_reservations WHERE episode_id = ? ORDER BY scope`, episode)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var reservations []PackageReservation
	for rows.Next() {
		var r PackageReservation
		if err := rows.Scan(&r.Scope, &r.ParentDev, &r.ParentIno, &r.RootDev, &r.RootIno); err != nil {
			return nil, err
		}
		reservations = append(reservations, r)
	}
	return reservations, rows.Err()
}
