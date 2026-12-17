package store

import (
	"database/sql"
	"errors"
	"fmt"
	"path/filepath"
	"strings"
	"testing"
)

func TestOnboardingCapacity(t *testing.T) {
	const siblingID = "oa-ffffffffffffffffffffffffffffffff"
	seedSibling := func(t *testing.T, c *Credentials, state string) {
		t.Helper()
		review, fields := onboardingTransitionFixture(state, false)
		args := []any{siblingID, "ffffffffffffffffffffffffffffffff", "profile-propose", c.lock.dbPath}
		operatorExec(t, c, `INSERT INTO onboarding_actions
			(id,operation_id,kind,store,dest_dev,dest_ino,basename,input,input_digest,created_at,expires_at,generation,
			 state,assertion,approved_by,confirmed_at,owner,owner_generation,terminal_at,envelope,digest,challenge,artifact)
			VALUES (?,?,?,?,'1','2','a.json',x'01',zeroblob(32),1000,1600,1,?,?,?,?,?,?,?,?,?,?,?)`,
			append(append(args, fields...), review...)...)
	}
	request := func(t *testing.T, c *Credentials, n int, created int64) OperatorRequest {
		t.Helper()
		r := operatorRequest(t, c, n, fmt.Sprintf("ep-%d", n), "start")
		r.CreatedAt, r.ExpiresAt = created, created+600
		return r
	}
	t.Run("operator", func(t *testing.T) {
		t.Run("C1", func(t *testing.T) {
			for _, state := range []string{"draft", "requested", "confirmed"} {
				t.Run(state, func(t *testing.T) {
					c := openTestCredentials(t)
					ctx := testCtx(t)
					seedSibling(t, c, state)
					for i := 1; i <= 14; i++ {
						putOperator(t, c, request(t, c, i, 1000), 1599)
					}
					last := request(t, c, 15, 1000)
					if row, err := c.RequestOperatorAction(ctx, last, 1599); err != nil || row.ID != last.Action.ID {
						t.Fatalf("C1 %s at 1599 slot 16: id=%q err=%v", state, row.ID, err)
					}
					extra := request(t, c, 16, 1000)
					if _, err := c.RequestOperatorAction(ctx, extra, 1599); !errors.Is(err, ErrOperatorCapacity) {
						t.Fatalf("C1 %s at 1599 slot 17: want capacity, got %v", state, err)
					}
					operatorCounts(t, c, 15, 15)
					if row, err := c.RequestOperatorAction(ctx, last, 1599); err != nil || row.ID != last.Action.ID {
						t.Fatalf("C1 %s at 1599 operation replay at capacity: id=%q err=%v", state, row.ID, err)
					}
					alias := last
					alias.Action.ID, alias.OperationID = extra.Action.ID, extra.OperationID
					if row, err := c.RequestOperatorAction(ctx, alias, 1599); err != nil || row.ID != last.Action.ID {
						t.Fatalf("C1 %s at 1599 review replay at capacity: id=%q err=%v", state, row.ID, err)
					}
					operatorCounts(t, c, 15, 16)
				})
			}
		})
		t.Run("C2", func(t *testing.T) {
			c := openTestCredentials(t)
			ctx := testCtx(t)
			seedSibling(t, c, "draft")
			for i := 1; i <= 15; i++ {
				putOperator(t, c, request(t, c, i, 1100), 1599)
			}
			next := request(t, c, 16, 1599)
			if _, err := c.RequestOperatorAction(ctx, next, 1599); !errors.Is(err, ErrOperatorCapacity) {
				t.Fatalf("C2 draft at 1599 before expiry: want capacity, got %v", err)
			}
			operatorCounts(t, c, 15, 15)
			if row, err := c.RequestOperatorAction(ctx, next, 1600); err != nil || row.ID != next.Action.ID {
				t.Fatalf("C2 draft at 1600 exact expiry: id=%q err=%v", row.ID, err)
			}
			operatorCounts(t, c, 16, 16)
			var state string
			var terminal sql.NullInt64
			var expiry int64
			err := c.db.QueryRowContext(ctx, `SELECT state, terminal_at, expires_at FROM onboarding_actions WHERE id = ?`, siblingID).
				Scan(&state, &terminal, &expiry)
			if err != nil || state != "draft" || terminal.Valid || expiry != 1600 {
				t.Fatalf("C2 draft at 1600 after admission: state=%q terminal=%v expiry=%d err=%v", state, terminal, expiry, err)
			}
		})
		t.Run("C3", func(t *testing.T) {
			c := openTestCredentials(t)
			ctx := testCtx(t)
			seedSibling(t, c, "expired")
			next := request(t, c, 1, 1600)
			distinctID := next.Action.ID
			next.Action.ID = siblingID
			if _, err := c.RequestOperatorAction(ctx, next, 1600); !errors.Is(err, ErrOperatorConflict) {
				t.Fatalf("C3 expired sibling at 1600 below capacity: want ID conflict, got %v", err)
			}
			operatorCounts(t, c, 0, 0)
			next.Action.ID = distinctID
			if row, err := c.RequestOperatorAction(ctx, next, 1600); err != nil || row.ID != distinctID {
				t.Fatalf("C3 expired sibling at 1600 with distinct ID: id=%q err=%v", row.ID, err)
			}
			operatorCounts(t, c, 1, 1)
		})
		t.Run("C4", func(t *testing.T) {
			for _, version := range []int{10, 13} {
				t.Run(fmt.Sprintf("v%d", version), func(t *testing.T) {
					path := filepath.Join(t.TempDir(), CredentialsFileName)
					raw := rawDB(t, path)
					schema := credentialsSchemaSQL + operatorSchemaSQL
					if version == 13 {
						schema += allowanceSchemaSQL + packageReservationsSQL + narrowChildrenSQL
					}
					if _, err := raw.Exec(schema); err != nil {
						t.Fatalf("C4 v%d without sibling tables setup: %v", version, err)
					}
					setPositiveFixtureVersion(t, raw, version)
					if err := raw.Close(); err != nil {
						t.Fatal(err)
					}
					c, err := OpenCredentials(path)
					if err != nil {
						t.Fatalf("C4 v%d without sibling tables open: %v", version, err)
					}
					t.Cleanup(func() { _ = c.Close() })
					if c.Version() != version {
						t.Fatalf("C4 v%d before admission: version=%d", version, c.Version())
					}
					next := request(t, c, 1, 1000)
					if row, err := c.RequestOperatorAction(testCtx(t), next, 1000); err != nil || row.ID != next.Action.ID {
						t.Fatalf("C4 v%d without sibling tables at 1000: id=%q err=%v", version, row.ID, err)
					}
					if got := getOperator(t, c, next.Action.ID, 1000); got.State != "requested" || c.Version() != version {
						t.Fatalf("C4 v%d after admission at 1000: state=%q version=%d", version, got.State, c.Version())
					}
					var stamp int
					if err := c.db.QueryRowContext(testCtx(t), "PRAGMA user_version").Scan(&stamp); err != nil || stamp != version {
						t.Fatalf("C4 v%d after admission at 1000: user_version=%d err=%v", version, stamp, err)
					}
					operatorCounts(t, c, 1, 1)
				})
			}
			t.Run("v14", func(t *testing.T) {
				c := openTestCredentials(t)
				ctx := testCtx(t)
				var siblings int
				err := c.db.QueryRowContext(ctx, `SELECT count(*) FROM onboarding_actions`).Scan(&siblings)
				if err != nil || c.Version() != 14 || siblings != 0 {
					t.Fatalf("C4 v14 before dropping sibling tables: version=%d rows=%d err=%v", c.Version(), siblings, err)
				}
				operatorCounts(t, c, 0, 0)
				operatorExec(t, c, "DROP TABLE onboarding_effects")
				operatorExec(t, c, "DROP TABLE onboarding_actions")
				_, err = c.RequestOperatorAction(ctx, request(t, c, 1, 1000), 1000)
				if err == nil || !strings.Contains(err.Error(), "no such table: onboarding_actions") {
					t.Fatalf("C4 open v14 with missing sibling table at 1000: want no such table: onboarding_actions, got %v", err)
				}
				operatorCounts(t, c, 0, 0)
			})
		})
	})
}
