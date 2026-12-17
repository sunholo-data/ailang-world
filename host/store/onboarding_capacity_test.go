package store

import (
	"database/sql"
	"errors"
	"fmt"
	"path/filepath"
	"strings"
	"testing"

	"github.com/sunholo-data/ailang-world/host/approval"
)

func raceTwo(mode string, first, second func()) {
	if mode == "sequential" {
		first()
		second()
		return
	}
	start, ready, done := make(chan struct{}), make(chan struct{}), make(chan struct{})
	for _, run := range []func(){first, second} {
		go func() {
			ready <- struct{}{}
			<-start
			run()
			done <- struct{}{}
		}()
	}
	<-ready
	<-ready
	close(start)
	<-done
	<-done
}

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
	const now = int64(1600)
	seedV4 := func(t *testing.T, c *Credentials, n int, confirmed bool) {
		t.Helper()
		for i := 1; i <= n; i++ {
			row := putOperator(t, c, request(t, c, i, 1100), 1100)
			if i == 1 && confirmed {
				operatorExec(t, c, `UPDATE operator_actions SET state = 'confirmed', approved_by = 'ssh:fixture', artifact = action WHERE id = ?`, row.ID)
			}
		}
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
		t.Run("C5", func(t *testing.T) {
			for _, state := range []string{"requested", "cancelled"} {
				t.Run(state, func(t *testing.T) {
					c, ctx := openTestCredentials(t), testCtx(t)
					row := putOperator(t, c, request(t, c, 1, now), now)
					var terminal int64
					if state == "cancelled" {
						terminal = now
						operatorExec(t, c, `UPDATE operator_actions SET state = 'cancelled', terminal_at = ? WHERE id = ?`, terminal, row.ID)
					}
					got := getOperator(t, c, row.ID, now)
					if got.State != state || got.TerminalAt != terminal {
						t.Fatalf("C5 %s V4 at %d: existing state=%q terminal=%d", state, now, got.State, got.TerminalAt)
					}
					next := request(t, c, 2, now)
					next.Action.ID = row.ID
					next.Action.Review = "distinct review"
					if _, err := c.RequestOperatorAction(ctx, next, now); !errors.Is(err, ErrOperatorConflict) {
						t.Fatalf("C5 %s V4 at %d: want ErrOperatorConflict, got %v", state, now, err)
					}
					var actions, steps int
					err := c.db.QueryRowContext(ctx, `SELECT (SELECT count(*) FROM operator_actions), (SELECT count(*) FROM operator_action_steps)`).Scan(&actions, &steps)
					if err != nil || actions != 1 || steps != 1 {
						t.Fatalf("C5 %s V4 at %d: want unchanged actions/steps 1/1, got %d/%d err=%v", state, now, actions, steps, err)
					}
				})
			}
		})
		t.Run("C6", func(t *testing.T) {
			c, ctx := openTestCredentials(t), testCtx(t)
			seedV4(t, c, 15, true)
			last := request(t, c, 16, now)
			if row, err := c.RequestOperatorAction(ctx, last, now); err != nil || row.ID != last.Action.ID {
				t.Fatalf("C6 slot 16 V4 at %d: id=%q err=%v", now, row.ID, err)
			}
			if _, err := c.RequestOperatorAction(ctx, request(t, c, 17, now), now); !errors.Is(err, ErrOperatorCapacity) {
				t.Fatalf("C6 slot 17 V4 at %d: want ErrOperatorCapacity, got %v", now, err)
			}
		})
	})
	t.Run("onboarding", func(t *testing.T) {
		draft := func(c *Credentials, n int) OnboardingRequest {
			key := fmt.Sprintf("%032x", n)
			return OnboardingRequest{ID: "oa-" + key, OperationID: key, Kind: approval.OnboardingProfilePropose,
				Store: c.lock.dbPath, DestinationID: approval.OnboardingFileID{Dev: 1, Ino: 2}, Target: key + ".json", Input: []byte{1}}
		}
		admitDraft := func(t *testing.T, c *Credentials, n int, clock int64) {
			t.Helper()
			r := draft(c, n)
			if row, err := c.RequestOnboardingDraft(testCtx(t), r, clock); err != nil || row.ID != r.ID {
				t.Fatalf("A5 %s onboarding at %d: want admitted %q, got id=%q err=%v", t.Name(), clock, r.ID, row.ID, err)
			}
		}
		t.Run("onboarding-full", func(t *testing.T) {
			c, ctx := openTestCredentials(t), testCtx(t)
			seedV4(t, c, 15, true)
			seedSibling(t, c, "draft")
			if _, err := c.RequestOnboardingDraft(ctx, draft(c, 101), now-1); !errors.Is(err, ErrOperatorCapacity) {
				t.Fatalf("A5 onboarding-full onboarding at %d: want ErrOperatorCapacity, got %v", now-1, err)
			}
			var v4, siblings int
			err := c.db.QueryRowContext(ctx, `SELECT (SELECT count(*) FROM operator_actions), (SELECT count(*) FROM onboarding_actions)`).Scan(&v4, &siblings)
			if err != nil || v4 != 15 || siblings != 1 {
				t.Fatalf("A5 onboarding-full onboarding at %d: want unchanged V4/onboarding counts 15/1, got %d/%d err=%v", now-1, v4, siblings, err)
			}
		})
		for _, mode := range []string{"v4-first", "onboarding-first", "race"} {
			t.Run(mode, func(t *testing.T) {
				const clock = now - 1
				c := openTestCredentials(t)
				seedV4(t, c, 14, false)
				seedSibling(t, c, "draft")
				op, ob := request(t, c, 15, clock), draft(c, 101)
				opCtx, obCtx := testCtx(t), testCtx(t)
				var opRow OperatorActionRow
				var obRow OnboardingActionRow
				var opErr, obErr error
				v4 := func() { opRow, opErr = c.RequestOperatorAction(opCtx, op, clock) }
				onboarding := func() { obRow, obErr = c.RequestOnboardingDraft(obCtx, ob, clock) }
				switch mode {
				case "v4-first":
					raceTwo("sequential", v4, onboarding)
				case "onboarding-first":
					raceTwo("sequential", onboarding, v4)
				case "race":
					raceTwo("race", v4, onboarding)
				}
				if mode == "onboarding-first" && !errors.Is(opErr, ErrOperatorCapacity) {
					t.Fatalf("A5 %s V4 at %d: want ErrOperatorCapacity, got %v", mode, clock, opErr)
				}
				if mode == "v4-first" && !errors.Is(obErr, ErrOperatorCapacity) {
					t.Fatalf("A5 %s onboarding at %d: want ErrOperatorCapacity, got %v", mode, clock, obErr)
				}
				if opErr == nil && opRow.ID != op.Action.ID || opErr != nil && !errors.Is(opErr, ErrOperatorCapacity) {
					t.Fatalf("A5 %s V4 at %d: want its admission or ErrOperatorCapacity, got id=%q err=%v", mode, clock, opRow.ID, opErr)
				}
				if obErr == nil && obRow.ID != ob.ID || obErr != nil && !errors.Is(obErr, ErrOperatorCapacity) {
					t.Fatalf("A5 %s onboarding at %d: want its admission or ErrOperatorCapacity, got id=%q err=%v", mode, clock, obRow.ID, obErr)
				}
				if (opErr == nil) == (obErr == nil) {
					t.Fatalf("A5 %s V4 and onboarding at %d: want one admission and one ErrOperatorCapacity, got V4=%v onboarding=%v", mode, clock, opErr, obErr)
				}
				var pending int
				err := c.db.QueryRowContext(opCtx, `SELECT
					(SELECT count(*) FROM operator_actions WHERE state IN ('requested','confirmed') AND expires_at > ?) +
					(SELECT count(*) FROM onboarding_actions WHERE state IN ('draft','requested','confirmed') AND expires_at > ?)`,
					clock, clock).Scan(&pending)
				if err != nil || pending != 16 {
					t.Fatalf("A5 %s V4 and onboarding at %d: want 16 pending, got %d err=%v", mode, clock, pending, err)
				}
			})
		}
		t.Run("v4-full", func(t *testing.T) {
			c := openTestCredentials(t)
			for i := 101; i <= 115; i++ {
				admitDraft(t, c, i, now)
			}
			putOperator(t, c, request(t, c, 1, now), now)
			if _, err := c.RequestOperatorAction(testCtx(t), request(t, c, 2, now), now); !errors.Is(err, ErrOperatorCapacity) {
				t.Fatalf("A5 v4-full V4 at %d: want ErrOperatorCapacity, got %v", now, err)
			}
		})
		t.Run("v4-expiry", func(t *testing.T) {
			c, ctx := openTestCredentials(t), testCtx(t)
			due := putOperator(t, c, request(t, c, 16, now-600), now-600)
			seedV4(t, c, 15, false)
			if _, err := c.RequestOnboardingDraft(ctx, draft(c, 101), now-1); !errors.Is(err, ErrOperatorCapacity) {
				t.Fatalf("A5 v4-expiry onboarding at %d: want ErrOperatorCapacity, got %v", now-1, err)
			}
			admitDraft(t, c, 101, now)
			var state string
			var terminal sql.NullInt64
			var expiry int64
			err := c.db.QueryRowContext(ctx, `SELECT state, terminal_at, expires_at FROM operator_actions WHERE id = ?`, due.ID).
				Scan(&state, &terminal, &expiry)
			if err != nil || state != "requested" || terminal.Valid || expiry != now {
				t.Fatalf("A5 v4-expiry onboarding at %d: want unswept due V4, got state=%q terminal=%v expiry=%d err=%v", now, state, terminal, expiry, err)
			}
		})
		t.Run("onboarding-claimed", func(t *testing.T) {
			c := openTestCredentials(t)
			seedV4(t, c, 14, false)
			admitDraft(t, c, 101, now-1)
			seedSibling(t, c, "claimed")
			admitDraft(t, c, 102, now-1)
		})
		t.Run("v4-claimed", func(t *testing.T) {
			c := openTestCredentials(t)
			seedV4(t, c, 14, false)
			seedSibling(t, c, "draft")
			row := putOperator(t, c, request(t, c, 15, 1100), 1100)
			operatorExec(t, c, `UPDATE operator_actions SET state = 'claimed', owner = 'runner', approved_by = 'ssh:fixture', artifact = action WHERE id = ?`, row.ID)
			admitDraft(t, c, 101, now-1)
		})
	})
}
