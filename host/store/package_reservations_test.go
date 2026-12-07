package store

import (
	"context"
	"errors"
	"math"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

func requirePackageOK(t *testing.T, err error) {
	t.Helper()
	if err != nil {
		t.Fatal(err)
	}
}

func checkPackageSession(t *testing.T, ctx context.Context, c *Credentials, row SessionRow) {
	t.Helper()
	if got, ok, err := c.ResolveSession(ctx, row.CredentialID); err != nil || !ok || got != row {
		t.Fatalf("credential = %+v, found %t, err %v; want %+v", got, ok, err, row)
	}
}

func checkReservations(t *testing.T, ctx context.Context, c *Credentials, episode string, want ...PackageReservation) {
	t.Helper()
	if got, err := c.ListPackageReservations(ctx, episode); err != nil || !slices.Equal(got, want) {
		t.Fatalf("reservations for %q = %+v, err %v; want %+v", episode, got, err, want)
	}
}

func TestPackageScopeReservationAtomic(t *testing.T) {
	for _, name := range []string{"commit", "late-insert-fails", "identity-conflict", "revoke-reissue"} {
		t.Run(name, func(t *testing.T) {
			ctx, c := boundedTestContext(t), openTestCredentials(t)
			row := SessionRow{CredentialID: "worker", EpisodeID: "ep", GrantsJSON: "opaque [ ]", ExpiresAt: 20, CreatedAt: 10}
			r := PackageReservation{Scope: "package:packages/san", ParentDev: math.MaxUint64, ParentIno: 1 << 63, RootDev: math.MaxUint64 - 1, RootIno: 1<<63 + 1}
			if name == "late-insert-fails" {
				requirePackageOK(t, c.MintSession(ctx, row))
				operatorExec(t, c, `CREATE TRIGGER require_reservation BEFORE INSERT ON session_credentials
					WHEN NOT EXISTS (SELECT 1 FROM package_reservations WHERE episode_id = NEW.episode_id)
					BEGIN SELECT RAISE(ABORT, 'reservation must precede credential insert'); END`)
				if err := c.MintSessionWithPackageReservation(ctx, row, r); err == nil || !strings.Contains(err.Error(), "UNIQUE constraint failed: session_credentials.credential_id") {
					t.Fatalf("late credential insert = %v, want duplicate credential error", err)
				}
				ro, err := OpenCredentialsReadOnlyContext(ctx, c.display)
				requirePackageOK(t, err)
				defer ro.Close()
				checkReservations(t, ctx, ro, row.EpisodeID)
				return
			}
			requirePackageOK(t, c.MintSessionWithPackageReservation(ctx, row, r))
			switch name {
			case "identity-conflict":
				row.CredentialID = "other"
				for _, changed := range []PackageReservation{
					{r.Scope, 1, r.ParentIno, r.RootDev, r.RootIno}, {r.Scope, r.ParentDev, 1, r.RootDev, r.RootIno},
					{r.Scope, r.ParentDev, r.ParentIno, 1, r.RootIno}, {r.Scope, r.ParentDev, r.ParentIno, r.RootDev, 1},
				} {
					mintErr := c.MintSessionWithPackageReservation(ctx, row, changed)
					if _, ok, err := c.ResolveSession(ctx, row.CredentialID); !errors.Is(mintErr, ErrPackageReservationConflict) || ok || err != nil {
						t.Fatalf("mint %+v: %v, credential visible %t, lookup %v; want identity conflict and no row", changed, mintErr, ok, err)
					}
				}
			case "revoke-reissue":
				requirePackageOK(t, c.RevokeSession(ctx, row.CredentialID))
				checkReservations(t, ctx, c, row.EpisodeID, r)
				row.CredentialID = "replacement"
				requirePackageOK(t, c.MintSessionWithPackageReservation(ctx, row, r))
			}
			if name != "identity-conflict" {
				checkPackageSession(t, ctx, c, row)
			}
			checkReservations(t, ctx, c, row.EpisodeID, r)
		})
	}
}

func TestPackageReservationUpgrade(t *testing.T) {
	t.Run("v11-to-v12", func(t *testing.T) {
		ctx, fresh := boundedTestContext(t), openTestCredentials(t)
		path := filepath.Join(t.TempDir(), CredentialsFileName)
		raw := rawDB(t, path)
		_, err := raw.Exec(credentialsSchemaSQL + operatorSchemaSQL + allowanceSchemaSQL + `PRAGMA user_version = 11;
			INSERT INTO session_credentials VALUES ('legacy','ep','[ ]',20,10,NULL,NULL);`)
		requirePackageOK(t, err)
		legacy := SessionRow{CredentialID: "legacy", EpisodeID: "ep", GrantsJSON: "[ ]", ExpiresAt: 20, CreatedAt: 10}
		c, err := OpenCredentials(path)
		requirePackageOK(t, err)
		defer c.Close()
		ro, err := OpenCredentialsReadOnlyContext(ctx, path)
		requirePackageOK(t, err)
		defer ro.Close()
		checkPackageSession(t, ctx, ro, legacy)
		worker, r := legacy, PackageReservation{"package:packages/san", 1, 2, 3, 4}
		worker.CredentialID = "worker"
		var older *OlderCredentialsStoreError
		if err := c.MintSessionWithPackageReservation(ctx, worker, r); !errors.As(err, &older) || older.Version != 11 || older.Need != 12 {
			t.Fatalf("v11 package mint = %v, want schema-12 refusal", err)
		}
		requirePackageOK(t, c.MintSession(ctx, worker))
		requirePackageOK(t, c.Close())
		for _, wantChange := range []bool{true, false} {
			if changed, err := UpgradeCredentials(path); err != nil || changed != wantChange {
				t.Fatalf("upgrade = %t, %v; want changed %t", changed, err, wantChange)
			}
			if got, want := tableDDL(t, raw)["package_reservations"], tableDDL(t, fresh.db)["package_reservations"]; got == "" || got != want {
				t.Fatalf("reservation DDL after upgrade = %q, want %q", got, want)
			}
		}
		upgraded, err := OpenCredentials(path)
		requirePackageOK(t, err)
		defer upgraded.Close()
		checkPackageSession(t, ctx, upgraded, legacy)
		worker.CredentialID = "scoped-worker"
		for _, c := range []*Credentials{fresh, upgraded} {
			requirePackageOK(t, c.MintSessionWithPackageReservation(ctx, worker, r))
			checkReservations(t, ctx, c, worker.EpisodeID, r)
		}
	})
}
