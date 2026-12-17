package store

import (
	"bytes"
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/binary"
	"errors"
	"fmt"
	"math"
	"path/filepath"
	"reflect"
	"strconv"
	"strings"
	"testing"

	"github.com/sunholo-data/ailang-world/host/approval"
	"github.com/sunholo-data/ailang-world/host/sketchtest"
)

func TestOnboardingQueue(t *testing.T) {
	seed := func(t *testing.T, c *Credentials, n int, state string, expires int64) string {
		t.Helper()
		key := fmt.Sprintf("%032x", n)
		review, fields := onboardingTransitionFixture(state, false)
		args := []any{"oa-" + key, key, "profile-propose", c.lock.dbPath, key + ".json", expires - 600, expires}
		operatorExec(t, c, `INSERT INTO onboarding_actions
			(id,operation_id,kind,store,dest_dev,dest_ino,basename,input,input_digest,created_at,expires_at,generation,
			 state,assertion,approved_by,confirmed_at,owner,owner_generation,terminal_at,envelope,digest,challenge,artifact)
			VALUES (?,?,?,?,'18446744073709551615','9223372036854775808',?,x'01',zeroblob(32),?,?,1,?,?,?,?,?,?,?,?,?,?,?)`,
			append(append(args, fields...), review...)...)
		return "oa-" + key
	}
	t.Run("read", func(t *testing.T) {
		c, ctx := openTestCredentials(t), testCtx(t)
		id := seed(t, c, 1, "draft", 1600)
		if _, err := c.ReadOnboardingAction(t.Context(), id, 1599); !errors.Is(err, ErrNoDeadline) {
			t.Fatalf("R1 draft at 1599 without deadline: want ErrNoDeadline, got %v", err)
		}
		path := filepath.Join(t.TempDir(), CredentialsFileName)
		raw := rawDB(t, path)
		if _, err := raw.Exec(credentialsSchemaSQL + operatorSchemaSQL + allowanceSchemaSQL + packageReservationsSQL + narrowChildrenSQL); err != nil {
			t.Fatalf("R1 v13 fixture DDL: %v", err)
		}
		setPositiveFixtureVersion(t, raw, 13)
		old, err := OpenCredentialsReadOnly(path)
		if err != nil {
			t.Fatalf("R1 v13 fixture open: %v", err)
		}
		defer old.Close()
		var older *OlderCredentialsStoreError
		if _, err := old.ReadOnboardingAction(ctx, id, 1599); !errors.As(err, &older) || older.Version != 13 || older.Need != 14 {
			t.Fatalf("R1 v13 draft at 1599: want OlderCredentialsStoreError Need 14, got %v", err)
		}
		if _, err := c.ReadOnboardingAction(ctx, "oa-ffffffffffffffffffffffffffffffff", 1599); !errors.Is(err, ErrOperatorMissing) {
			t.Fatalf("R1 missing ID at 1599: want ErrOperatorMissing, got %v", err)
		}
		ro, err := OpenCredentialsReadOnly(c.lock.dbPath)
		if err != nil {
			t.Fatalf("R2 draft at 1599 read-only second handle: %v", err)
		}
		defer ro.Close()
		before, err := ro.ReadOnboardingAction(ctx, id, 1599)
		if err != nil || before.State != "draft" || before.TerminalAt.Valid || before.Envelope.Valid ||
			before.DestDev != "18446744073709551615" || before.DestIno != "9223372036854775808" {
			t.Fatalf("R2 draft at 1599: state=%q terminal=%v envelope=%v dev=%q ino=%q err=%v",
				before.State, before.TerminalAt, before.Envelope, before.DestDev, before.DestIno, err)
		}
		at, err := ro.ReadOnboardingAction(ctx, id, 1600)
		if err != nil || at.State != "expired" || at.TerminalAt != (sql.NullInt64{Int64: 1600, Valid: true}) {
			t.Fatalf("R2 draft at 1600: want expired terminal=1600, got state=%q terminal=%v err=%v", at.State, at.TerminalAt, err)
		}
		var state string
		var terminal sql.NullInt64
		var expires int64
		err = c.db.QueryRowContext(ctx, `SELECT state, terminal_at, expires_at FROM onboarding_actions WHERE id = ?`, id).
			Scan(&state, &terminal, &expires)
		if err != nil || state != "draft" || terminal.Valid || expires != 1600 {
			t.Fatalf("R2 raw draft after read at 1600: state=%q terminal=%v expires=%d err=%v", state, terminal, expires, err)
		}
	})
	t.Run("expiry", func(t *testing.T) {
		const transition = "onboardingTransitionAllowed"
		path := filepath.Join("..", "..", "design_docs", "sketches", "onboarding.ail")
		laws := sketchtest.Pick(t, sketchtest.Load(t, path, "sketches/onboarding"), transition)
		toExpired := map[string]bool{}
		for _, row := range laws[transition] {
			if sketchtest.Str(t, row.Args, 1) == "expired" {
				toExpired[sketchtest.Str(t, row.Args, 0)] = sketchtest.Bool(t, []any{row.Want}, 0)
			}
		}
		for _, now := range []int64{1599, 1600, 1601} {
			t.Run(fmt.Sprint(now), func(t *testing.T) {
				c, ctx := openTestCredentials(t), testCtx(t)
				readRaw := func(id string) OnboardingActionRow {
					row, err := scanOnboardingAction(c.db.QueryRowContext(ctx, `SELECT `+onboardingColumns+` FROM onboarding_actions WHERE id = ?`, id))
					if err != nil {
						t.Fatalf("R3 retained row %s at %d: %v", id, now, err)
					}
					return row
				}
				var before []OnboardingActionRow
				for _, expires := range []int64{1600, 1602} {
					for _, state := range strings.Fields("draft requested confirmed claimed running succeeded failed expired cancelled uncertain") {
						id := seed(t, c, len(before)+1, state, expires)
						row := readRaw(id)
						if row.ID != id || row.State != state || row.ExpiresAt != expires {
							t.Fatalf("R3 seed %s/%s expires=%d at %d: got %+v", id, state, expires, now, row)
						}
						before = append(before, row)
					}
				}
				sweep := func(want int) {
					tx, err := c.db.BeginTx(ctx, nil)
					if err != nil {
						t.Fatalf("R3 pending at %d begin: %v", now, err)
					}
					defer tx.Rollback()
					if got, err := sweepOnboardingActions(ctx, tx, now); err != nil || got != want {
						t.Fatalf("R3 draft/requested/confirmed at %d: sweep count=%d want=%d err=%v", now, got, want, err)
					}
					if err := tx.Commit(); err != nil {
						t.Fatalf("R3 pending at %d commit: %v", now, err)
					}
				}
				sweep(map[int64]int{1599: 0, 1600: 3, 1601: 3}[now])
				sweep(0)
				for _, old := range before {
					got, want := readRaw(old.ID), old
					if onboardingExpired(old.State, old.ExpiresAt, now) {
						if !toExpired[old.State] {
							t.Fatalf("R3 %s -> expired at %d absent or false in transition law L", old.State, now)
						}
						want.State = "expired"
						want.TerminalAt = sql.NullInt64{Int64: old.ExpiresAt, Valid: true}
						if got.TerminalAt != want.TerminalAt {
							t.Fatalf("R4 %s expires=%d at %d: terminal_at=%v want=%v", old.State, old.ExpiresAt, now, got.TerminalAt, want.TerminalAt)
						}
					}
					if !reflect.DeepEqual(got, want) {
						t.Errorf("R3 %s/%s expires=%d at %d: got %+v want %+v", old.ID, old.State, old.ExpiresAt, now, got, want)
					}
				}
				var count int
				if err := c.db.QueryRowContext(ctx, `SELECT count(*) FROM onboarding_actions`).Scan(&count); err != nil || count != len(before) {
					t.Fatalf("R3 all states at %d: retained %d want %d err=%v", now, count, len(before), err)
				}
				plan, err := c.db.QueryContext(ctx, "EXPLAIN QUERY PLAN "+onboardingDueIDs, now)
				if err != nil {
					t.Fatalf("E4c pending at %d: explain due-ID SELECT: %v", now, err)
				}
				defer plan.Close()
				var details []string
				for plan.Next() {
					var ignored any
					var detail string
					if err := plan.Scan(&ignored, &ignored, &ignored, &detail); err != nil {
						t.Fatalf("E4c pending at %d: scan plan: %v", now, err)
					}
					details = append(details, detail)
				}
				if err := plan.Err(); err != nil || !strings.Contains(strings.Join(details, "\n"), "onboarding_pending") {
					t.Fatalf("E4c pending at %d: no detail naming onboarding_pending in %v (err=%v)", now, details, err)
				}
			})
		}
	})
	const now int64 = 1000
	request := func(c *Credentials) OnboardingRequest {
		return OnboardingRequest{ID: "oa-00000000000000000000000000000001", OperationID: "00000000000000000000000000000001",
			Kind: approval.OnboardingProfilePropose, Store: c.lock.dbPath, Target: "demo.proposed.json",
			DestinationID: approval.OnboardingFileID{Dev: math.MaxUint64, Ino: 1 << 63}, Input: []byte("{\"x\":1}\n")}
	}
	count := func(t *testing.T, c *Credentials, boundary string, want int) {
		t.Helper()
		var got int
		if err := c.db.QueryRowContext(testCtx(t), `SELECT count(*) FROM onboarding_actions`).Scan(&got); err != nil || got != want {
			t.Fatalf("%s: raw onboarding rows=%d want=%d err=%v", boundary, got, want, err)
		}
	}
	t.Run("admit", func(t *testing.T) {
		t.Run("no-deadline", func(t *testing.T) {
			c := openTestCredentials(t)
			if _, err := c.RequestOnboardingDraft(t.Context(), request(c), now); !errors.Is(err, ErrNoDeadline) {
				t.Errorf("R1w no deadline at 1000: want ErrNoDeadline, got %v", err)
			}
			count(t, c, "R1w no deadline at 1000", 0)
		})
		t.Run("v13", func(t *testing.T) {
			path := filepath.Join(t.TempDir(), CredentialsFileName)
			raw := rawDB(t, path)
			if _, err := raw.Exec(credentialsSchemaSQL + operatorSchemaSQL + allowanceSchemaSQL + packageReservationsSQL + narrowChildrenSQL); err != nil {
				t.Fatalf("R1w v13 fixture DDL: %v", err)
			}
			setPositiveFixtureVersion(t, raw, 13)
			c, err := OpenCredentials(path)
			if err != nil {
				t.Fatalf("R1w v13 fixture open: %v", err)
			}
			defer c.Close()
			var older *OlderCredentialsStoreError
			if _, err := c.RequestOnboardingDraft(testCtx(t), request(c), now); !errors.As(err, &older) || older.Version != 13 || older.Need != 14 {
				t.Errorf("R1w v13 at 1000: want OlderCredentialsStoreError Need 14, got %v", err)
			}
			var tables int
			if err := raw.QueryRow(`SELECT count(*) FROM sqlite_schema WHERE name = 'onboarding_actions'`).Scan(&tables); err != nil || tables != 0 {
				t.Fatalf("R1w v13 at 1000: onboarding table must remain absent, count=%d err=%v", tables, err)
			}
		})
		for _, tc := range []struct{ row, kind string }{{"A1", approval.OnboardingProfilePropose}, {"A1", approval.OnboardingPresetCreate}, {"A2", approval.OnboardingProfilePropose}} {
			t.Run(tc.row+"/"+tc.kind, func(t *testing.T) {
				c, ctx := openTestCredentials(t), testCtx(t)
				r := request(c)
				r.Kind = tc.kind
				if tc.row == "A2" {
					r.Input = bytes.Repeat([]byte{0, 0xff}, 65536)
				}
				if _, err := c.RequestOnboardingDraft(ctx, r, now); err != nil {
					t.Fatalf("%s %s draft at 1000 input=%d: admission failed: %v", tc.row, r.Kind, len(r.Input), err)
				}
				ro, err := OpenCredentialsReadOnly(r.Store)
				if err != nil {
					t.Fatalf("%s %s reopen draft: %v", tc.row, r.Kind, err)
				}
				defer ro.Close()
				got, err := ro.ReadOnboardingAction(ctx, r.ID, now)
				frame := binary.BigEndian.AppendUint32(nil, uint32(len(r.Kind)))
				frame = binary.BigEndian.AppendUint32(append(frame, r.Kind...), uint32(len(r.Target)))
				frame = binary.BigEndian.AppendUint32(append(frame, r.Target...), uint32(len(r.Input)))
				sum := sha256.Sum256(append(frame, r.Input...))
				want := OnboardingActionRow{ID: r.ID, OperationID: r.OperationID, Kind: r.Kind, Store: r.Store, Basename: r.Target,
					DestDev: "18446744073709551615", DestIno: "9223372036854775808", State: "draft", Generation: 1,
					CreatedAt: now, ExpiresAt: now + 600, Input: r.Input, InputDigest: sum[:]}
				if err != nil || !reflect.DeepEqual(got, want) {
					t.Fatalf("%s %s read-back at 1000: draft identity, state, timestamps, NULL fields, input or framed digest differs (generation=%d input length=%d want=%d digest length=%d err=%v)",
						tc.row, r.Kind, got.Generation, len(got.Input), len(r.Input), len(got.InputDigest), err)
				}
				var effects int
				if err := ro.db.QueryRowContext(ctx, `SELECT count(*) FROM onboarding_effects`).Scan(&effects); err != nil || effects != 0 {
					t.Fatalf("%s %s read-back at 1000: want zero effects, got %d err=%v", tc.row, r.Kind, effects, err)
				}
				count(t, c, tc.row+" "+r.Kind+" draft at 1000", 1)
			})
		}
		t.Run("A2/max-clock", func(t *testing.T) {
			const now = math.MaxInt64 - 600
			c := openTestCredentials(t)
			r := request(c)
			if row, err := c.RequestOnboardingDraft(testCtx(t), r, now); err != nil || row.ID != r.ID || row.State != "draft" || row.ExpiresAt != math.MaxInt64 {
				t.Fatalf("E9a max-clock onboarding at %d: want draft %q expiring at %d, got id=%q state=%q expiry=%d err=%v",
					now, r.ID, int64(math.MaxInt64), row.ID, row.State, row.ExpiresAt, err)
			}
		})
		for _, tc := range []struct {
			name string
			time int64
			edit func(*OnboardingRequest)
		}{
			{"A1/bad-operation", now, func(r *OnboardingRequest) { r.OperationID = "bad" }},
			{"A1/bad-action", now, func(r *OnboardingRequest) { r.ID = "bad" }},
			{"A1/activation", now, func(r *OnboardingRequest) { r.Kind = "profile-activate" }},
			{"A1/zero-inode", now, func(r *OnboardingRequest) { r.DestinationID.Ino = 0 }},
			{"A1/traversal", now, func(r *OnboardingRequest) { r.Target = "../x.json" }},
			{"A1/separator", now, func(r *OnboardingRequest) { r.Target = "a/b.json" }},
			{"A1/NUL", now, func(r *OnboardingRequest) { r.Target = "a\x00.json" }},
			{"A2/foreign-store", now, func(r *OnboardingRequest) { r.Store += ".foreign" }},
			{"A2/zero-clock", 0, func(*OnboardingRequest) {}},
			{"A2/overflow-clock", math.MaxInt64 - 599, func(*OnboardingRequest) {}},
			{"A2/empty-input", now, func(r *OnboardingRequest) { r.Input = nil }},
			{"A2/oversize-input", now, func(r *OnboardingRequest) { r.Input = make([]byte, 131073) }},
		} {
			t.Run(tc.name, func(t *testing.T) {
				c := openTestCredentials(t)
				r := request(c)
				tc.edit(&r)
				if _, err := c.RequestOnboardingDraft(testCtx(t), r, tc.time); !errors.Is(err, ErrOperatorInput) {
					t.Errorf("%s at %d: want ErrOperatorInput before SQL, got %v", tc.name, tc.time, err)
				}
				count(t, c, tc.name+" after refusal", 0)
			})
		}
	})
	t.Run("retry", func(t *testing.T) {
		for i, tc := range []struct {
			name, state string
			at          int64
			edit        func(*OnboardingRequest)
		}{
			{"lost-response", "draft", 1001, nil},
			{"capacity", "draft", 1599, nil},
			{"expiry", "expired", 1600, nil},
			{"changed-input-byte", "", 1600, func(r *OnboardingRequest) { r.Input[0] ^= 1 }},
			{"changed-kind", "", 1600, func(r *OnboardingRequest) { r.Kind = approval.OnboardingPresetCreate }},
			{"changed-basename", "", 1600, func(r *OnboardingRequest) { r.Target = "other.proposed.json" }},
		} {
			t.Run(tc.name, func(t *testing.T) {
				c, ctx := openTestCredentials(t), testCtx(t)
				r := request(c)
				if _, err := c.RequestOnboardingDraft(ctx, r, now); err != nil {
					t.Fatalf("A3 %s initial admission at 1000: %v", tc.name, err)
				}
				r.ID, r.DestinationID.Ino = fmt.Sprintf("oa-%032x", i+2), 3
				if tc.name == "capacity" {
					for n := 10; n < 25; n++ {
						putOperator(t, c, operatorRequest(t, c, n, fmt.Sprintf("ep-%d", n), "start"), now)
					}
					fresh := r
					fresh.OperationID = "00000000000000000000000000000002"
					if _, err := c.RequestOnboardingDraft(ctx, fresh, tc.at); !errors.Is(err, ErrOperatorCapacity) {
						t.Fatalf("A3 fresh operation at %d: want ErrOperatorCapacity, got %v", tc.at, err)
					}
				}
				if tc.edit != nil {
					tc.edit(&r)
				}
				got, err := c.RequestOnboardingDraft(ctx, r, tc.at)
				if tc.edit != nil {
					if !errors.Is(err, ErrOperatorConflict) {
						t.Errorf("A3 %s at %d: want ErrOperatorConflict, got %v", tc.name, tc.at, err)
					}
				} else if err != nil || got.ID != request(c).ID || got.CreatedAt != now || got.ExpiresAt != now+600 || got.State != tc.state || got.DestIno != "9223372036854775808" {
					t.Errorf("A3 %s at %d: want original ID, timestamps, inode and %s, got ID=%q created=%d expires=%d inode=%q state=%q err=%v",
						tc.name, tc.at, tc.state, got.ID, got.CreatedAt, got.ExpiresAt, got.DestIno, got.State, err)
				}
				count(t, c, "A3 "+tc.name, 1)
			})
		}
	})
	type draftResult struct {
		row OnboardingActionRow
		err error
	}
	runPair := func(t *testing.T, c *Credentials, mode string, first, second OnboardingRequest) [2]draftResult {
		ctxs := [2]context.Context{testCtx(t), testCtx(t)}
		var got [2]draftResult
		run := func(i int, r OnboardingRequest) {
			row, err := c.RequestOnboardingDraft(ctxs[i], r, now)
			got[i] = draftResult{row, err}
		}
		raceTwo(mode, func() { run(0, first) }, func() { run(1, second) })
		return got
	}
	modes := []string{"sequential", "race"}
	t.Run("contention", func(t *testing.T) {
		const kind = approval.OnboardingProfilePropose
		newPair := func(c *Credentials) (OnboardingRequest, OnboardingRequest) {
			a, b := request(c), request(c)
			b.OperationID, b.ID, b.Input = fmt.Sprintf("%032x", 2), fmt.Sprintf("oa-%032x", 2), []byte("{\"x\":2}\n")
			return a, b
		}
		admit := func(t *testing.T, c *Credentials, r OnboardingRequest, at int64, boundary string) OnboardingActionRow {
			t.Helper()
			got, err := c.RequestOnboardingDraft(testCtx(t), r, at)
			if err != nil || got.ID != r.ID || got.State != "draft" || got.CreatedAt != at {
				t.Fatalf("%s: want new draft %s created at %d, got id=%q state=%q created=%d err=%v",
					boundary, r.ID, at, got.ID, got.State, got.CreatedAt, err)
			}
			return got
		}
		for _, mode := range modes {
			t.Run(mode, func(t *testing.T) {
				c := openTestCredentials(t)
				a, b := newPair(c)
				got := runPair(t, c, mode, a, b)
				if mode == "race" && got[1].err == nil {
					got[0], got[1], a, b = got[1], got[0], b, a
				}
				boundary := fmt.Sprintf("A4 %s %s same target at %d", kind, mode, now)
				if got[0].err != nil || got[0].row.ID != a.ID {
					t.Fatalf("%s: want winning ID %s, got %q err=%v", boundary, a.ID, got[0].row.ID, got[0].err)
				}
				if !errors.Is(got[1].err, ErrOperatorConflict) {
					t.Fatalf("%s: want loser ErrOperatorConflict, got %v", boundary, got[1].err)
				}
				count(t, c, boundary, 1)
			})
		}
		t.Run("expiry", func(t *testing.T) {
			c := openTestCredentials(t)
			a, b := newPair(c)
			first := admit(t, c, a, now, "A4 "+kind+" original at 1000")
			at := now + 600
			admit(t, c, b, at, "A4 "+kind+" target reuse at exact expiry 1600")
			a.ID = fmt.Sprintf("oa-%032x", 3)
			got, err := c.RequestOnboardingDraft(testCtx(t), a, at)
			if err != nil || got.ID != first.ID || got.CreatedAt != first.CreatedAt || got.State != "expired" {
				t.Fatalf("A4 %s original link after target reuse at 1600: want %s created at %d expired, got %q created at %d %q err=%v",
					kind, first.ID, first.CreatedAt, got.ID, got.CreatedAt, got.State, err)
			}
			count(t, c, "A4 "+kind+" after target reuse and retry at 1600", 2)
		})
		t.Run("ids", func(t *testing.T) {
			c, ctx := openTestCredentials(t), testCtx(t)
			a, b := newPair(c)
			admit(t, c, a, now, "A4 "+kind+" ID fixture at 1000")
			terminal := putOperator(t, c, operatorRequest(t, c, 3, "terminal", "start"), now)
			operatorExec(t, c, `UPDATE operator_actions SET state = 'cancelled', terminal_at = ? WHERE id = ?`, now, terminal.ID)
			var state string
			var terminalAt int64
			err := c.db.QueryRowContext(ctx, `SELECT state, terminal_at FROM operator_actions WHERE id = ?`, terminal.ID).Scan(&state, &terminalAt)
			if err != nil || state != "cancelled" || terminalAt != now {
				t.Fatalf("A4 %s terminal V4 fixture at 1000: state=%q terminal_at=%d err=%v", kind, state, terminalAt, err)
			}
			live := putOperator(t, c, operatorRequest(t, c, 4, "live", "start"), now)
			if live.State != "requested" {
				t.Fatalf("A4 %s live V4 fixture at 1000: want requested, got %q", kind, live.State)
			}
			b.Target = "other.proposed.json"
			for _, occupied := range []struct{ space, id string }{{"onboarding", a.ID}, {"terminal V4", terminal.ID}, {"live V4", live.ID}} {
				b.ID = occupied.id
				boundary := fmt.Sprintf("A4 %s %s ID at %d below capacity, distinct target", kind, occupied.space, now)
				if _, err := c.RequestOnboardingDraft(ctx, b, now); !errors.Is(err, ErrOperatorConflict) {
					t.Errorf("%s: want ErrOperatorConflict, got %v", boundary, err)
				}
				count(t, c, boundary, 1)
				operatorCounts(t, c, 2, 2)
			}
		})
		for _, column := range []string{"device", "basename"} {
			t.Run(column, func(t *testing.T) {
				c := openTestCredentials(t)
				a, b := newPair(c)
				b.Input = a.Input
				if column == "device" {
					b.DestinationID.Dev--
				} else {
					b.Target = "other.proposed.json"
				}
				boundary := fmt.Sprintf("E9b %s only %s differs at %d", kind, column, now)
				admit(t, c, a, now, boundary+" setup")
				admit(t, c, b, now, boundary)
				count(t, c, boundary, 2)
			})
		}
	})
	t.Run("taps", func(t *testing.T) {
		for _, kind := range []string{approval.OnboardingProfilePropose, approval.OnboardingPresetCreate} {
			for _, mode := range modes {
				t.Run(kind+"/"+mode, func(t *testing.T) {
					c := openTestCredentials(t)
					a, b := onboardingDraftFixture(t, c, kind, 1), onboardingDraftFixture(t, c, kind, 2)
					b.request.OperationID = a.request.OperationID
					boundary := fmt.Sprintf("A6 %s %s identical taps at %d", kind, mode, now)
					got := runPair(t, c, mode, a.request, b.request)
					id := got[0].row.ID
					if got[0].err != nil || got[1].err != nil || got[1].row.ID != id || id != a.request.ID && id != b.request.ID {
						t.Fatalf("%s: want both taps to return the same candidate ID, got %q/%q err=%v/%v",
							boundary, id, got[1].row.ID, got[0].err, got[1].err)
					}
					count(t, c, boundary, 1)
					if id == b.request.ID {
						a = b
					}
					envelope, err := approval.DecodeOnboardingAction(a.envelope)
					if err != nil {
						t.Fatalf("%s: decode winning envelope: %v", boundary, err)
					}
					ro, err := OpenCredentialsReadOnly(a.request.Store)
					if err != nil {
						t.Fatalf("%s: reopen: %v", boundary, err)
					}
					defer ro.Close()
					row, err := ro.ReadOnboardingAction(testCtx(t), id, now)
					if err != nil || row.ID != envelope.ID || row.Kind != envelope.Kind || row.Store != envelope.Store ||
						row.DestDev != strconv.FormatUint(envelope.DestinationID.Dev, 10) ||
						row.DestIno != strconv.FormatUint(envelope.DestinationID.Ino, 10) || row.Basename != envelope.Target {
						t.Fatalf("%s: stored draft differs from decoded envelope: id=%q kind=%q store=%q dev=%q ino=%q basename=%q want basename=%q err=%v",
							boundary, row.ID, row.Kind, row.Store, row.DestDev, row.DestIno, row.Basename, envelope.Target, err)
					}
					if row.State != "draft" || !bytes.Equal(row.InputDigest, a.inputDigest[:]) ||
						row.Envelope.Valid || row.Digest.Valid || row.Challenge.Valid || row.Artifact.Valid || row.Assertion.Valid {
						t.Fatalf("%s: want inert draft with framed input digest and NULL review, got state=%q digest=%x want=%x review valid=%t/%t/%t/%t/%t",
							boundary, row.State, row.InputDigest, a.inputDigest, row.Envelope.Valid, row.Digest.Valid,
							row.Challenge.Valid, row.Artifact.Valid, row.Assertion.Valid)
					}
				})
			}
		}
	})
}
