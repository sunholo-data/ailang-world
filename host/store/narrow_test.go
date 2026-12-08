package store

import (
	"encoding/json"
	"errors"
	"path/filepath"
	"testing"

	"github.com/sunholo-data/ailang-world/host/approval"
)

func TestNarrowSessionDebitAndReclaim(t *testing.T) {
	ctx, c := boundedTestContext(t), openTestCredentials(t)
	const now = int64(1000)
	const parentExp = int64(2000)

	parentGrants := []approval.FactGrant{
		{Effect: "Workspace.Write", Scope: "worktree", ExpiresAt: parentExp, Budget: 100},
		{Effect: "Workspace.Read", Scope: "worktree", ExpiresAt: parentExp, Budget: 200},
	}
	parentJSON, err := json.Marshal(parentGrants)
	if err != nil {
		t.Fatal(err)
	}
	parent := SessionRow{
		CredentialID:  "parent-hash",
		EpisodeID:     "ep-narrow",
		GrantsJSON:    string(parentJSON),
		ExpiresAt:     parentExp,
		CreatedAt:     now - 10,
		Project:       "ple",
		ProfileDigest: "sha256:abc",
	}
	if err := c.MintSession(ctx, parent); err != nil {
		t.Fatal(err)
	}

	// Parent already spent 10 writes. Remaining write budget = 90.
	spend := map[EffectKey]int64{
		{Effect: "Workspace.Write", Scope: "worktree"}: 10,
	}

	// Narrow child 1 for package:work/packages/p1 with 30 writes and 50 reads.
	res1, err := c.NarrowSession(ctx, NarrowSessionParams{
		ParentCredentialID: parent.CredentialID,
		ChildCredentialID:  "child-1-hash",
		ChildExpiresAt:     1800,
		Now:                now,
		RequestedGrants: []approval.NarrowGrantSpec{
			{Effect: "Workspace.Write", Scope: "package:work/packages/p1", Budget: 30},
			{Effect: "Workspace.Read", Scope: "worktree", Budget: 50},
		},
		EpisodeSpend: spend,
	})
	if err != nil {
		t.Fatalf("NarrowSession child 1: %v", err)
	}
	if res1.PackageDir != "work/packages/p1" {
		t.Fatalf("PackageDir = %q, want work/packages/p1", res1.PackageDir)
	}
	if res1.ChildRow.Project != "ple" || res1.ChildRow.ProfileDigest != "sha256:abc" {
		t.Fatalf("child profile = (%q, %q), want (ple, sha256:abc)", res1.ChildRow.Project, res1.ChildRow.ProfileDigest)
	}

	// Parent write budget should now be 70 (remaining 60); read budget 150.
	pRow, ok, err := c.ResolveSession(ctx, parent.CredentialID)
	if err != nil || !ok {
		t.Fatalf("resolve parent: ok=%t err=%v", ok, err)
	}
	var gotParentGrants []approval.FactGrant
	if err := json.Unmarshal([]byte(pRow.GrantsJSON), &gotParentGrants); err != nil {
		t.Fatal(err)
	}
	if gotParentGrants[0].Budget != 70 || gotParentGrants[1].Budget != 150 {
		t.Fatalf("parent grants after debit = %+v, want write=70 read=150", gotParentGrants)
	}

	// Overlapping descendant package:work/packages/p1/sub must be refused.
	_, err = c.NarrowSession(ctx, NarrowSessionParams{
		ParentCredentialID: parent.CredentialID,
		ChildCredentialID:  "child-overlap-hash",
		ChildExpiresAt:     1800,
		Now:                now,
		RequestedGrants: []approval.NarrowGrantSpec{
			{Effect: "Workspace.Write", Scope: "package:work/packages/p1/sub", Budget: 5},
		},
		EpisodeSpend: spend,
	})
	if !errors.Is(err, approval.ErrNarrowPackageOverlap) {
		t.Fatalf("overlap err = %v, want ErrNarrowPackageOverlap", err)
	}

	// Requesting more than parent's remaining write budget (60) must be refused.
	_, err = c.NarrowSession(ctx, NarrowSessionParams{
		ParentCredentialID: parent.CredentialID,
		ChildCredentialID:  "child-overbudget-hash",
		ChildExpiresAt:     1800,
		Now:                now,
		RequestedGrants: []approval.NarrowGrantSpec{
			{Effect: "Workspace.Write", Scope: "package:work/packages/p2", Budget: 61},
		},
		EpisodeSpend: spend,
	})
	if !errors.Is(err, approval.ErrNarrowInsufficientBudget) {
		t.Fatalf("overbudget err = %v, want ErrNarrowInsufficientBudget", err)
	}

	// Disjoint sibling package:work/packages/p2 succeeds with 40 writes.
	if _, err := c.NarrowSession(ctx, NarrowSessionParams{
		ParentCredentialID: parent.CredentialID,
		ChildCredentialID:  "child-2-hash",
		ChildExpiresAt:     1800,
		Now:                now,
		RequestedGrants: []approval.NarrowGrantSpec{
			{Effect: "Workspace.Write", Scope: "package:work/packages/p2", Budget: 40},
		},
		EpisodeSpend: spend,
	}); err != nil {
		t.Fatalf("NarrowSession child 2: %v", err)
	}

	active, err := c.ListActiveNarrowChildren(ctx, parent.EpisodeID, now)
	if err != nil || len(active) != 2 {
		t.Fatalf("active children = %d, err=%v; want 2", len(active), err)
	}

	// Simulate child 1 spending 12 of its 30 writes and 0 reads, then revoke with reclaim.
	spendAfter := map[EffectKey]int64{
		{Effect: "Workspace.Write", Scope: "worktree"}:                 10,
		{Effect: "Workspace.Write", Scope: "package:work/packages/p1"}: 12,
	}
	rev, err := c.RevokeNarrowChild(ctx, RevokeNarrowChildParams{
		ParentCredentialID: parent.CredentialID,
		ChildCredentialID:  "child-1-hash",
		Now:                now + 50,
		Reclaim:            true,
		EpisodeSpend:       spendAfter,
	})
	if err != nil {
		t.Fatalf("RevokeNarrowChild: %v", err)
	}
	if len(rev.Reclaimed) != 2 || rev.Reclaimed[0].Reclaimed != 18 || rev.Reclaimed[1].Reclaimed != 50 {
		t.Fatalf("reclaimed = %+v, want write=18 read=50", rev.Reclaimed)
	}

	// Child 1 is gone from session_credentials.
	if _, found, err := c.ResolveSession(ctx, "child-1-hash"); err != nil || found {
		t.Fatalf("revoked child still present: found=%t err=%v", found, err)
	}

	// Parent write budget was 30 (100 - 30 - 40), plus 18 reclaimed = 48.
	// Total check: parentSpent(10) + child1Spent(12) + child2Carved(40) + parentRem(48-10=38) = 100!
	pRow, _, err = c.ResolveSession(ctx, parent.CredentialID)
	if err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal([]byte(pRow.GrantsJSON), &gotParentGrants); err != nil {
		t.Fatal(err)
	}
	if gotParentGrants[0].Budget != 48 || gotParentGrants[1].Budget != 200 {
		t.Fatalf("parent grants after reclaim = %+v, want write=48 read=200", gotParentGrants)
	}

	// Double-revoke must fail with ErrNarrowChildAlreadyRevoked and never double-reclaim.
	_, err = c.RevokeNarrowChild(ctx, RevokeNarrowChildParams{
		ParentCredentialID: parent.CredentialID,
		ChildCredentialID:  "child-1-hash",
		Now:                now + 60,
		Reclaim:            true,
		EpisodeSpend:       spendAfter,
	})
	if !errors.Is(err, ErrNarrowChildAlreadyRevoked) {
		t.Fatalf("second revoke err = %v, want ErrNarrowChildAlreadyRevoked", err)
	}

	// Wrong parent cannot revoke child 2.
	_, err = c.RevokeNarrowChild(ctx, RevokeNarrowChildParams{
		ParentCredentialID: "other-parent",
		ChildCredentialID:  "child-2-hash",
		Now:                now + 60,
		Reclaim:            true,
		EpisodeSpend:       spendAfter,
	})
	if !errors.Is(err, ErrNarrowChildNotFound) {
		t.Fatalf("wrong parent revoke err = %v, want ErrNarrowChildNotFound", err)
	}
}

func TestNarrowChildrenUpgradeFromV12(t *testing.T) {
	ctx := boundedTestContext(t)
	path := filepath.Join(t.TempDir(), CredentialsFileName)
	raw := rawDB(t, path)
	_, err := raw.Exec(credentialsSchemaSQL + operatorSchemaSQL + allowanceSchemaSQL + packageReservationsSQL + `PRAGMA user_version = 12;
		INSERT INTO session_credentials VALUES ('legacy','ep','[]',20,10,NULL,NULL);`)
	if err != nil {
		t.Fatal(err)
	}
	_ = raw.Close()

	// Opening v12 without upgrade refuses narrow with OlderCredentialsStoreError.
	c, err := OpenCredentials(path)
	if err != nil {
		t.Fatal(err)
	}
	var older *OlderCredentialsStoreError
	_, err = c.NarrowSession(ctx, NarrowSessionParams{
		ParentCredentialID: "legacy",
		ChildCredentialID:  "child",
		ChildExpiresAt:     15,
		Now:                11,
	})
	if !errors.As(err, &older) || older.Version != 12 || older.Need != 13 {
		t.Fatalf("v12 NarrowSession err = %v, want OlderCredentialsStoreError(12->13)", err)
	}
	_ = c.Close()

	// UpgradeCredentials upgrades v12 -> v13 preserving legacy row.
	upgraded, err := UpgradeCredentials(path)
	if err != nil || !upgraded {
		t.Fatalf("UpgradeCredentials = (%t, %v), want (true, nil)", upgraded, err)
	}
	ro, err := OpenCredentialsReadOnlyContext(ctx, path)
	if err != nil {
		t.Fatal(err)
	}
	defer ro.Close()
	if ro.Version() != credentialsSchemaVersion {
		t.Fatalf("version = %d, want %d", ro.Version(), credentialsSchemaVersion)
	}
	if _, ok, err := ro.ResolveSession(ctx, "legacy"); err != nil || !ok {
		t.Fatalf("legacy row lost after upgrade: ok=%t err=%v", ok, err)
	}
}
