package authority

import (
	"bytes"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"path/filepath"
	"slices"
	"testing"

	"github.com/sunholo-data/ailang-world/host/approval"
	"github.com/sunholo-data/ailang-world/host/broker"
	"github.com/sunholo-data/ailang-world/host/store"
)

func TestPackageScopeIssuanceDisabled(t *testing.T) {
	const now, ttl = 1000, 60
	const episode = "ep-package-scope"
	const startSchema = "world/episode-start/v1"
	grant := broker.Capability{Effect: "Workspace.Write", Scope: "package:packages/san", Budget: 20, ExpiresAt: now + 10}
	grants := []broker.Capability{grant}
	read := broker.Capability{Effect: "Workspace.Read", Scope: "worktree", Budget: 5, ExpiresAt: now + ttl}
	reviewGrant := approval.Grant{Effect: grant.Effect, Scope: grant.Scope, Budget: grant.Budget}
	t.Run("recorded", func(t *testing.T) {
		st := newTestStore(t)
		var out bytes.Buffer
		start := store.EpisodeStart{Schema: startSchema, Episode: episode}
		token, id, row, err := MintStarted(boundedTestContext(t), st, episode, ProfileBinding{}, grants, ttl, now, &out, &start)
		if !errors.Is(err, errReservedGrantScope) || token != "" || id != "" || row != (store.SessionRow{}) || out.Len() != 0 {
			t.Fatalf("recorded mint must refuse the reserved scope without issuing a credential, got error %v", err)
		}
		assertNoPackageSession(t, st, episode)
	})
	t.Run("allowance", func(t *testing.T) {
		ctx, dir := boundedTestContext(t), t.TempDir()
		credPath := filepath.Join(dir, "credentials.db")
		st, err := store.OpenCredentials(credPath)
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { _ = st.Close() })
		allowance := approval.StandingAllowance{
			Schema: approval.AllowanceSchema, PresetName: "fixture", PresetSHA256: hex64,
			Repos: []string{dir}, Grants: []approval.Grant{reviewGrant},
			TTLSeconds: ttl, MaxPerDay: 1, ValidDays: 1, ExcludeMissionLoop: true,
			WorldDB: filepath.Join(dir, "world.db"), CredentialsDB: credPath, WorkspaceRoot: dir,
		}
		payload, err := approval.CanonicalAllowance(allowance)
		if err != nil {
			t.Fatal(err)
		}
		const allowanceID = "sa-0123456789abcdef"
		err = st.GrantAllowance(ctx, store.StandingAllowanceRow{
			AllowanceID: allowanceID, PresetName: allowance.PresetName, PresetSHA256: allowance.PresetSHA256,
			Payload: payload, Digest: fmt.Sprintf("%x", sha256.Sum256(payload)), Challenge: hex64,
			MaxPerDay: 1, TTLS: ttl, ApprovedAt: now - 1, ExpiresAt: now + ttl, ApprovedBy: "tty",
		})
		if err != nil {
			t.Fatal(err)
		}
		req := AllowanceMintRequest{
			PresetName: allowance.PresetName, PresetSHA256: allowance.PresetSHA256, Repo: dir,
			Start: store.EpisodeStart{Schema: startSchema, Episode: episode, Repo: dir, Branch: "world/" + episode, Agent: "agy"},
		}
		var out bytes.Buffer
		token, id, row, draw, alID, err := MintFromAllowance(ctx, st, episode, ProfileBinding{}, grants, ttl, now, &out, req)
		if !errors.Is(err, errReservedGrantScope) || token != "" || id != "" || row != (store.SessionRow{}) || draw != 0 || alID != "" || out.Len() != 0 {
			t.Fatalf("allowance mint must refuse the reserved scope without issuing a credential, got error %v", err)
		}
		assertNoPackageSession(t, st, episode)
		if got, err := st.CountAllowanceDraws(ctx, allowanceID, approval.AllowanceDayKey(now)); err != nil || got != 0 {
			t.Fatalf("allowance draws = %d, %v; want 0", got, err)
		}
	})
	t.Run("operator", func(t *testing.T) {
		r := operatorMintRig(t, false, func(a *approval.OperatorAction, in *store.OperatorMintInput) {
			in.Grants = []approval.Grant{reviewGrant}
			var err error
			a.Resolution, err = in.Resolution()
			if err != nil {
				t.Fatal(err)
			}
		})
		before := r.snapshot(t)
		token, err := MintOperatorStart(r.ctx, r.Credentials, r.ro, r.in, r.action, r.row, mintAt(1014))
		if token != "" {
			t.Fatal("operator mint issued a token for the reserved scope")
		}
		r.unchanged(t, before, err, errReservedGrantScope)
	})
	t.Run("resolver", func(t *testing.T) {
		st := newTestStore(t)
		persisted := []broker.Capability{read, grant}
		wire, err := json.Marshal(persisted)
		if err != nil {
			t.Fatal(err)
		}
		if decoded, err := unmarshalGrants(string(wire)); err != nil || !slices.Equal(decoded, persisted) {
			t.Fatalf("unmarshalGrants = %+v, %v; want %+v", decoded, err, persisted)
		}
		if err := st.MintSession(boundedTestContext(t), store.SessionRow{
			CredentialID: hashHexToken(hex64), EpisodeID: episode, GrantsJSON: string(wire), ExpiresAt: now + ttl, CreatedAt: now,
		}); err != nil {
			t.Fatal(err)
		}
		for _, tc := range []struct {
			name string
			at   int64
		}{{"expired-grant", grant.ExpiresAt + 1}, {"live-grant", now}} {
			t.Run(tc.name, func(t *testing.T) {
				got := resolveNow(t, New(st), "Bearer "+hex64, tc.at)
				if got.Success != nil || got.Denied == nil || *got.Denied != DenialUnknown {
					t.Fatalf("resolver must deny the persisted reserved grant at %d, got %+v", tc.at, got)
				}
			})
		}
	})
	t.Run("ordinary", func(t *testing.T) {
		st := newTestStore(t)
		ordinary := []broker.Capability{read}
		token := mintTestToken(t, st, episode, ordinary, ttl, now)
		got := resolveNow(t, New(st), "Bearer "+token, now)
		if got.Success == nil {
			t.Fatalf("ordinary grant did not round-trip: %+v", got)
		}
		if !slices.Equal(got.Success.Caps, ordinary) {
			t.Fatalf("ordinary grants = %+v; want %+v", got.Success.Caps, ordinary)
		}
	})
}

func assertNoPackageSession(t *testing.T, st *store.Credentials, episode string) {
	t.Helper()
	ctx := boundedTestContext(t)
	if rows, err := st.ListSessions(ctx, episode, 1); err != nil || len(rows) != 0 {
		t.Fatalf("session count = %d, %v; want 0", len(rows), err)
	}
	if start, err := st.EpisodeStart(ctx, episode); err != nil || start != nil {
		t.Fatalf("episode start = %v, %v; want none", start, err)
	}
}
