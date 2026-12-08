package store

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"

	"github.com/sunholo-data/ailang-world/host/approval"
)

const narrowChildrenVersion = 13

// Typed errors for session narrow and child revocation operations.
var (
	ErrNarrowParentNotFound      = errors.New("store: parent credential not found")
	ErrNarrowChildNotFound       = errors.New("store: child credential not found for parent")
	ErrNarrowChildAlreadyRevoked = errors.New("store: child credential already revoked")
)

// NarrowSessionParams supplies the inputs for an atomic debit-at-narrow transaction.
type NarrowSessionParams struct {
	ParentCredentialID string
	ChildCredentialID  string
	ChildExpiresAt     int64
	Now                int64
	RequestedGrants    []approval.NarrowGrantSpec
	EpisodeSpend       map[EffectKey]int64
	Reservation        *PackageReservation
}

// NarrowSessionResult reports the committed child session and debited grants.
type NarrowSessionResult struct {
	EpisodeID          string
	ParentCredentialID string
	ChildCredentialID  string
	PackageDir         string
	ChildRow           SessionRow
	CarvedGrants       []approval.NarrowCarvedGrant
	ParentGrantsAfter  []approval.FactGrant
}

// RevokeNarrowChildParams supplies the inputs for an atomic child revocation
// and optional unused-budget reclaim back to the parent credential.
type RevokeNarrowChildParams struct {
	ParentCredentialID string
	ChildCredentialID  string
	Now                int64
	Reclaim            bool
	EpisodeSpend       map[EffectKey]int64
}

// NarrowReclaimedGrant records one grant's budget reconciliation on revoke-child.
type NarrowReclaimedGrant struct {
	Effect      string `json:"effect"`
	ParentScope string `json:"parentScope"`
	ChildScope  string `json:"childScope"`
	Carved      int64  `json:"carved"`
	Spent       int64  `json:"spent"`
	Reclaimed   int64  `json:"reclaimed"`
}

// RevokeNarrowChildResult reports the revoked child and any reclaimed budgets.
type RevokeNarrowChildResult struct {
	EpisodeID          string
	ParentCredentialID string
	ChildCredentialID  string
	PackageDir         string
	Reclaimed          []NarrowReclaimedGrant
}

// NarrowChildRow is one row of the narrow_children lineage table.
type NarrowChildRow struct {
	ChildCredentialID  string
	ParentCredentialID string
	EpisodeID          string
	PackageDir         string
	CarvedGrants       []approval.NarrowCarvedGrant
	CreatedAt          int64
	RevokedAt          *int64
}

func (c *Credentials) checkNarrowVersion() error {
	if c.version < narrowChildrenVersion {
		return &OlderCredentialsStoreError{
			Path: c.display, Version: c.version, Need: narrowChildrenVersion, Feature: "session narrow",
		}
	}
	return nil
}

// NarrowSession atomically verifies parent liveness, attenuation rules, sibling
// package disjointness, and budget conservation; debits the parent's grants;
// inserts the child session row and narrow_children lineage record; and
// optionally records a package_reservations row — all in one SQLite transaction.
func (c *Credentials) NarrowSession(ctx context.Context, p NarrowSessionParams) (NarrowSessionResult, error) {
	if err := requireDeadline(ctx); err != nil {
		return NarrowSessionResult{}, err
	}
	if err := c.checkNarrowVersion(); err != nil {
		return NarrowSessionResult{}, err
	}
	if p.ParentCredentialID == "" || p.ChildCredentialID == "" {
		return NarrowSessionResult{}, fmt.Errorf("store: narrow session: empty parent or child credential_id")
	}
	if p.ParentCredentialID == p.ChildCredentialID {
		return NarrowSessionResult{}, fmt.Errorf("store: narrow session: child credential_id equals parent")
	}

	tx, err := c.db.BeginTx(ctx, nil)
	if err != nil {
		return NarrowSessionResult{}, fmt.Errorf("store: narrow session: begin: %w", err)
	}
	defer func() { _ = tx.Rollback() }()

	parent, ok, err := resolveSessionTx(ctx, tx, c.version, p.ParentCredentialID)
	if err != nil {
		return NarrowSessionResult{}, err
	}
	if !ok {
		return NarrowSessionResult{}, ErrNarrowParentNotFound
	}

	var parentFactGrants []approval.FactGrant
	if err := json.Unmarshal([]byte(parent.GrantsJSON), &parentFactGrants); err != nil {
		return NarrowSessionResult{}, fmt.Errorf("store: narrow session: decode parent grants: %w", err)
	}

	parentLawGrants := make([]approval.NarrowParentGrant, 0, len(parentFactGrants))
	for _, g := range parentFactGrants {
		var rem int64
		if g.ExpiresAt >= p.Now {
			spent := p.EpisodeSpend[EffectKey{Effect: g.Effect, Scope: g.Scope}]
			rem = max(int64(0), g.Budget-spent)
		}
		parentLawGrants = append(parentLawGrants, approval.NarrowParentGrant{
			Effect:    g.Effect,
			Scope:     g.Scope,
			Budget:    g.Budget,
			Remaining: rem,
		})
	}

	activeSiblings, err := activeSiblingPackageDirsTx(ctx, tx, parent.EpisodeID, p.Now)
	if err != nil {
		return NarrowSessionResult{}, err
	}

	packageDir, carved, err := approval.ValidateNarrowRequest(
		p.Now, parent.ExpiresAt, p.ChildExpiresAt,
		parent.Project, parent.ProfileDigest, parent.Project, parent.ProfileDigest,
		parentLawGrants, p.RequestedGrants, activeSiblings,
	)
	if err != nil {
		return NarrowSessionResult{}, err
	}

	// Debit parent grants atomically and record baseline spend for each carved grant.
	childFactGrants := make([]approval.FactGrant, 0, len(carved))
	for i := range carved {
		cg := &carved[i]
		cg.BaselineSpend = p.EpisodeSpend[EffectKey{Effect: cg.Effect, Scope: cg.ChildScope}]
		debited := false
		for j := range parentFactGrants {
			pg := &parentFactGrants[j]
			if pg.Effect == cg.Effect && pg.Scope == cg.ParentScope && pg.ExpiresAt >= p.Now {
				if pg.Budget < cg.Budget {
					return NarrowSessionResult{}, fmt.Errorf("%w: parent grant %s@%s budget %d < %d",
						approval.ErrNarrowInsufficientBudget, pg.Effect, pg.Scope, pg.Budget, cg.Budget)
				}
				pg.Budget = approval.NarrowParentRemainingAfterDebit(pg.Budget, cg.Budget)
				debited = true
				break
			}
		}
		if !debited {
			return NarrowSessionResult{}, fmt.Errorf("%w: parent grant %s@%s not live",
				approval.ErrNarrowScopeRefused, cg.Effect, cg.ParentScope)
		}
		childFactGrants = append(childFactGrants, approval.FactGrant{
			Effect:    cg.Effect,
			Scope:     cg.ChildScope,
			ExpiresAt: p.ChildExpiresAt,
			Budget:    cg.Budget,
		})
	}

	updatedParentJSON, err := json.Marshal(parentFactGrants)
	if err != nil {
		return NarrowSessionResult{}, fmt.Errorf("store: narrow session: encode parent grants: %w", err)
	}
	childGrantsJSON, err := json.Marshal(childFactGrants)
	if err != nil {
		return NarrowSessionResult{}, fmt.Errorf("store: narrow session: encode child grants: %w", err)
	}
	carvedJSON, err := json.Marshal(carved)
	if err != nil {
		return NarrowSessionResult{}, fmt.Errorf("store: narrow session: encode carved grants: %w", err)
	}

	if _, err := tx.ExecContext(ctx,
		`UPDATE session_credentials SET grants_json = ? WHERE credential_id = ?`,
		string(updatedParentJSON), parent.CredentialID,
	); err != nil {
		return NarrowSessionResult{}, fmt.Errorf("store: narrow session: update parent: %w", err)
	}

	if p.Reservation != nil {
		if err := reservePackage(ctx, tx, parent.EpisodeID, *p.Reservation); err != nil {
			return NarrowSessionResult{}, err
		}
	}

	childRow := SessionRow{
		CredentialID:  p.ChildCredentialID,
		EpisodeID:     parent.EpisodeID,
		GrantsJSON:    string(childGrantsJSON),
		ExpiresAt:     p.ChildExpiresAt,
		CreatedAt:     p.Now,
		Project:       parent.Project,
		ProfileDigest: parent.ProfileDigest,
	}
	if err := insertSessionRow(ctx, tx, childRow); err != nil {
		return NarrowSessionResult{}, err
	}

	if _, err := tx.ExecContext(ctx,
		`INSERT INTO narrow_children (child_credential_id, parent_credential_id, episode_id, package_dir, carved_grants_json, created_at, revoked_at)
		 VALUES (?, ?, ?, ?, ?, ?, NULL)`,
		p.ChildCredentialID, parent.CredentialID, parent.EpisodeID, packageDir, string(carvedJSON), p.Now,
	); err != nil {
		return NarrowSessionResult{}, fmt.Errorf("store: narrow session: insert lineage: %w", err)
	}

	if err := tx.Commit(); err != nil {
		return NarrowSessionResult{}, fmt.Errorf("store: narrow session: commit: %w", err)
	}

	return NarrowSessionResult{
		EpisodeID:          parent.EpisodeID,
		ParentCredentialID: parent.CredentialID,
		ChildCredentialID:  p.ChildCredentialID,
		PackageDir:         packageDir,
		ChildRow:           childRow,
		CarvedGrants:       carved,
		ParentGrantsAfter:  parentFactGrants,
	}, nil
}

// RevokeNarrowChild atomically revokes a child credential belonging to parent,
// marks its narrow_children row revoked (preventing double-reclaim), and
// optionally credits unused carved budget back to the parent credential.
func (c *Credentials) RevokeNarrowChild(ctx context.Context, p RevokeNarrowChildParams) (RevokeNarrowChildResult, error) {
	if err := requireDeadline(ctx); err != nil {
		return RevokeNarrowChildResult{}, err
	}
	if err := c.checkNarrowVersion(); err != nil {
		return RevokeNarrowChildResult{}, err
	}
	if p.ParentCredentialID == "" || p.ChildCredentialID == "" {
		return RevokeNarrowChildResult{}, ErrNarrowChildNotFound
	}

	tx, err := c.db.BeginTx(ctx, nil)
	if err != nil {
		return RevokeNarrowChildResult{}, fmt.Errorf("store: revoke narrow child: begin: %w", err)
	}
	defer func() { _ = tx.Rollback() }()

	var parentID, episodeID, packageDir, carvedJSON string
	var revokedAt sql.NullInt64
	err = tx.QueryRowContext(ctx,
		`SELECT parent_credential_id, episode_id, package_dir, carved_grants_json, revoked_at
		 FROM narrow_children WHERE child_credential_id = ?`,
		p.ChildCredentialID,
	).Scan(&parentID, &episodeID, &packageDir, &carvedJSON, &revokedAt)
	switch {
	case errors.Is(err, sql.ErrNoRows):
		return RevokeNarrowChildResult{}, ErrNarrowChildNotFound
	case err != nil:
		return RevokeNarrowChildResult{}, fmt.Errorf("store: revoke narrow child: lookup: %w", err)
	}
	if parentID != p.ParentCredentialID {
		return RevokeNarrowChildResult{}, ErrNarrowChildNotFound
	}
	if revokedAt.Valid {
		return RevokeNarrowChildResult{}, ErrNarrowChildAlreadyRevoked
	}

	if _, err := tx.ExecContext(ctx,
		`DELETE FROM session_credentials WHERE credential_id = ?`,
		p.ChildCredentialID,
	); err != nil {
		return RevokeNarrowChildResult{}, fmt.Errorf("store: revoke narrow child: delete child: %w", err)
	}

	if _, err := tx.ExecContext(ctx,
		`UPDATE narrow_children SET revoked_at = ? WHERE child_credential_id = ? AND revoked_at IS NULL`,
		p.Now, p.ChildCredentialID,
	); err != nil {
		return RevokeNarrowChildResult{}, fmt.Errorf("store: revoke narrow child: stamp revoked: %w", err)
	}

	var reclaimed []NarrowReclaimedGrant
	if p.Reclaim {
		var carved []approval.NarrowCarvedGrant
		if err := json.Unmarshal([]byte(carvedJSON), &carved); err != nil {
			return RevokeNarrowChildResult{}, fmt.Errorf("store: revoke narrow child: decode carved: %w", err)
		}
		parent, ok, err := resolveSessionTx(ctx, tx, c.version, p.ParentCredentialID)
		if err != nil {
			return RevokeNarrowChildResult{}, err
		}
		if ok {
			var parentGrants []approval.FactGrant
			if err := json.Unmarshal([]byte(parent.GrantsJSON), &parentGrants); err != nil {
				return RevokeNarrowChildResult{}, fmt.Errorf("store: revoke narrow child: decode parent grants: %w", err)
			}
			for _, cg := range carved {
				spentNow := p.EpisodeSpend[EffectKey{Effect: cg.Effect, Scope: cg.ChildScope}]
				childSpent := max(int64(0), spentNow-cg.BaselineSpend)
				unused := approval.NarrowReclaimUnused(cg.Budget, childSpent)
				actualReclaim := int64(0)
				for j := range parentGrants {
					pg := &parentGrants[j]
					if pg.Effect == cg.Effect && pg.Scope == cg.ParentScope {
						maxBudget := pg.Budget + cg.Budget
						next := approval.NarrowParentAfterReclaim(pg.Budget, unused, maxBudget)
						actualReclaim = next - pg.Budget
						pg.Budget = next
						break
					}
				}
				reclaimed = append(reclaimed, NarrowReclaimedGrant{
					Effect:      cg.Effect,
					ParentScope: cg.ParentScope,
					ChildScope:  cg.ChildScope,
					Carved:      cg.Budget,
					Spent:       childSpent,
					Reclaimed:   actualReclaim,
				})
			}
			updatedParentJSON, err := json.Marshal(parentGrants)
			if err != nil {
				return RevokeNarrowChildResult{}, fmt.Errorf("store: revoke narrow child: encode parent grants: %w", err)
			}
			if _, err := tx.ExecContext(ctx,
				`UPDATE session_credentials SET grants_json = ? WHERE credential_id = ?`,
				string(updatedParentJSON), parent.CredentialID,
			); err != nil {
				return RevokeNarrowChildResult{}, fmt.Errorf("store: revoke narrow child: credit parent: %w", err)
			}
		}
	}

	if err := tx.Commit(); err != nil {
		return RevokeNarrowChildResult{}, fmt.Errorf("store: revoke narrow child: commit: %w", err)
	}

	return RevokeNarrowChildResult{
		EpisodeID:          episodeID,
		ParentCredentialID: p.ParentCredentialID,
		ChildCredentialID:  p.ChildCredentialID,
		PackageDir:         packageDir,
		Reclaimed:          reclaimed,
	}, nil
}

// ListActiveNarrowChildren returns active (unrevoked, unexpired) narrowed child
// rows for episodeID.
func (c *Credentials) ListActiveNarrowChildren(ctx context.Context, episodeID string, now int64) ([]NarrowChildRow, error) {
	if err := requireDeadline(ctx); err != nil {
		return nil, err
	}
	if err := c.checkNarrowVersion(); err != nil {
		return nil, err
	}
	rows, err := c.db.QueryContext(ctx,
		`SELECT nc.child_credential_id, nc.parent_credential_id, nc.episode_id, nc.package_dir, nc.carved_grants_json, nc.created_at
		 FROM narrow_children nc
		 JOIN session_credentials sc ON sc.credential_id = nc.child_credential_id
		 WHERE nc.episode_id = ? AND nc.revoked_at IS NULL AND sc.expires_at >= ?
		 ORDER BY nc.created_at, nc.child_credential_id`,
		episodeID, now,
	)
	if err != nil {
		return nil, fmt.Errorf("store: list active narrow children: %w", err)
	}
	defer func() { _ = rows.Close() }()
	var out []NarrowChildRow
	for rows.Next() {
		var r NarrowChildRow
		var carvedJSON string
		if err := rows.Scan(&r.ChildCredentialID, &r.ParentCredentialID, &r.EpisodeID, &r.PackageDir, &carvedJSON, &r.CreatedAt); err != nil {
			return nil, err
		}
		if err := json.Unmarshal([]byte(carvedJSON), &r.CarvedGrants); err != nil {
			return nil, err
		}
		out = append(out, r)
	}
	return out, rows.Err()
}

func resolveSessionTx(ctx context.Context, tx *sql.Tx, version int, credentialID string) (SessionRow, bool, error) {
	var row SessionRow
	var project, digest sql.NullString
	err := tx.QueryRowContext(ctx,
		sessionColumns(version)+` FROM session_credentials WHERE credential_id = ?;`,
		credentialID,
	).Scan(&row.CredentialID, &row.EpisodeID, &row.GrantsJSON, &row.ExpiresAt, &row.CreatedAt, &project, &digest)
	switch {
	case errors.Is(err, sql.ErrNoRows):
		return SessionRow{}, false, nil
	case err != nil:
		return SessionRow{}, false, fmt.Errorf("store: resolve session: %w", err)
	}
	row.Project, row.ProfileDigest = project.String, digest.String
	return row, true, nil
}

func activeSiblingPackageDirsTx(ctx context.Context, tx *sql.Tx, episodeID string, now int64) ([]string, error) {
	rows, err := tx.QueryContext(ctx,
		`SELECT nc.package_dir
		 FROM narrow_children nc
		 JOIN session_credentials sc ON sc.credential_id = nc.child_credential_id
		 WHERE nc.episode_id = ? AND nc.revoked_at IS NULL AND sc.expires_at >= ? AND nc.package_dir <> ''`,
		episodeID, now,
	)
	if err != nil {
		return nil, fmt.Errorf("store: active sibling package dirs: %w", err)
	}
	defer func() { _ = rows.Close() }()
	var dirs []string
	for rows.Next() {
		var dir string
		if err := rows.Scan(&dir); err != nil {
			return nil, err
		}
		dirs = append(dirs, dir)
	}
	return dirs, rows.Err()
}
