package store

import (
	"bytes"
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/binary"
	"errors"
	"fmt"
	"path/filepath"
	"reflect"
	"strconv"
	"strings"
	"testing"

	"github.com/sunholo-data/ailang-world/host/approval"
)

type onboardingFixture struct {
	request     OnboardingRequest
	file        []byte
	envelope    []byte
	challenge   [32]byte
	inputDigest [32]byte
}

func onboardingDraftFixture(t *testing.T, c *Credentials, kind string, n int) onboardingFixture {
	t.Helper()
	key := fmt.Sprintf("%032x", n)
	tag := func(s string) string { return fmt.Sprintf("sha256:%x", sha256.Sum256([]byte(s))) }
	f := onboardingFixture{
		request: OnboardingRequest{ID: "oa-" + key, OperationID: key, Kind: kind, Store: c.lock.dbPath,
			DestinationID: approval.OnboardingFileID{Dev: 1 << 63, Ino: 1<<63 + 1},
			Input:         []byte("{\"name\":\"demo\"}\n")},
		file:      []byte("{\"name\":\"demo\",\"rendered\":true}\n"),
		challenge: sha256.Sum256([]byte("challenge-" + key)),
	}
	a := approval.OnboardingAction{
		Schema: approval.OnboardingActionSchema, ID: f.request.ID, Kind: kind, Store: f.request.Store,
		Service: approval.OnboardingService{Domain: "gui/501", Label: "dev.ailang.world", Address: "127.0.0.1:7644",
			Record: tag("record"), Plist: tag("plist"), Build: tag("build")},
		Policy: tag("policy"), Checkout: "/repo/demo",
		CheckoutChain: []approval.OnboardingFileID{{Dev: 1, Ino: 2}, {Dev: 1, Ino: 3}},
		DestinationID: f.request.DestinationID, Artifact: fmt.Sprintf("sha256:%x", sha256.Sum256(f.file)),
	}
	switch kind {
	case approval.OnboardingProfilePropose:
		f.request.Target = "demo.proposed.json"
		a.Destination, a.Review = "/config/profiles", "Save profile proposal demo"
		a.Profile = &approval.OnboardingProfileIntent{Project: "demo", Root: ".", Toolchains: []string{tag("toolchain")}}
	case approval.OnboardingPresetCreate:
		f.request.Target = "demo.json"
		a.Destination, a.Review = "/config/presets", "Create preset demo"
		a.Preset = &approval.OnboardingPresetIntent{Checkout: a.Checkout, Name: "demo", Base: "main", BaseOID: strings.Repeat("f", 40),
			Remote: "origin", RemoteURL: tag("remote"), Agent: "codex", Mode: "headless", SeTools: true, Profile: "active",
			ProfileSHA: tag("profile"), HealthStartedAt: 900, HealthBuild: a.Service.Build}
	default:
		t.Fatalf("A6 fixture %s before admission: unsupported kind", kind)
	}
	a.Target = f.request.Target
	var err error
	f.envelope, err = approval.CanonicalOnboardingAction(a)
	if err != nil {
		t.Fatalf("A6 fixture %s before admission: canonical envelope: %v", kind, err)
	}
	if decoded, err := approval.DecodeOnboardingAction(f.envelope); err != nil || !reflect.DeepEqual(decoded, a) {
		t.Fatalf("A6 fixture %s before admission: envelope round trip differs: %v", kind, err)
	}
	frame := binary.BigEndian.AppendUint32(nil, uint32(len(kind)))
	frame = binary.BigEndian.AppendUint32(append(frame, kind...), uint32(len(f.request.Target)))
	frame = binary.BigEndian.AppendUint32(append(frame, f.request.Target...), uint32(len(f.request.Input)))
	f.inputDigest = sha256.Sum256(append(frame, f.request.Input...))
	return f
}

func TestOnboardingFreeze(t *testing.T) {
	fixture := func(t *testing.T, label, kind string) (*Credentials, onboardingFixture, approval.OnboardingAction) {
		t.Helper()
		c := openTestCredentials(t)
		f := onboardingDraftFixture(t, c, kind, 1)
		a, err := approval.DecodeOnboardingAction(f.envelope)
		if err != nil {
			t.Fatalf("%s setup: decode fixture: %v", label, err)
		}
		return c, f, a
	}
	admit := func(t *testing.T, label string, c *Credentials, r OnboardingRequest) OnboardingActionRow {
		t.Helper()
		ctx := testCtx(t)
		if _, err := c.RequestOnboardingDraft(ctx, r, 1000); err != nil {
			t.Fatalf("%s setup: admit draft: %v", label, err)
		}
		row, err := c.ReadOnboardingAction(ctx, r.ID, 1001)
		if err != nil || row.ID != r.ID || row.State != "draft" || row.CreatedAt != 1000 || row.Generation != 1 || row.ExpiresAt != 1600 {
			t.Fatalf("%s setup: read draft with generation 1 and expiry 1600: %+v, %v", label, row, err)
		}
		return row
	}
	encode := func(t *testing.T, label string, a approval.OnboardingAction, valid bool) []byte {
		t.Helper()
		raw, err := approval.CanonicalOnboardingAction(a)
		if err != nil {
			t.Fatalf("%s setup: canonical encode: %v", label, err)
		}
		if valid {
			if decoded, err := approval.DecodeOnboardingAction(raw); err != nil || !reflect.DeepEqual(decoded, a) {
				t.Fatalf("%s setup: strict round trip differs: %v", label, err)
			}
		}
		return raw
	}
	freeze := func(ctx context.Context, c *Credentials, f onboardingFixture, generation, now int64) (OnboardingActionRow, error) {
		return c.FreezeOnboardingDraft(ctx, f.request.ID, generation, f.inputDigest, f.envelope, f.file, f.challenge, now)
	}
	checkCause := func(t *testing.T, label string, err, want error, class string) {
		t.Helper()
		var refusal *approval.OnboardingRefusalError
		if !errors.Is(err, want) || class != "" && (!errors.As(err, &refusal) || refusal.Class != class) {
			t.Fatalf("%s: want %v (refusal class %q), got %v", label, want, class, err)
		}
	}
	t.Run("F2", func(t *testing.T) {
		for _, tc := range []struct {
			name string
			size int
			want error
		}{
			{"max", 65536, nil}, {"over", 65537, errFreezeSize}, {"empty", 0, errFreezeSize},
			{"lf", 1, errFreezeLF}, {"tag", 0, errFreezeTag},
		} {
			t.Run(tc.name, func(t *testing.T) {
				label := "F2/" + tc.name
				c, f, want := fixture(t, label, approval.OnboardingProfilePropose)
				row := admit(t, label, c, f.request)
				if tc.name == "tag" {
					f.file[0] ^= 1
				} else {
					f.file = bytes.Repeat([]byte{'x'}, tc.size)
					if tc.size > 1 {
						f.file[tc.size-1] = '\n'
					}
					want.Artifact = fmt.Sprintf("sha256:%x", sha256.Sum256(f.file))
					f.envelope = encode(t, label, want, true)
				}
				_, publicErr := freeze(testCtx(t), c, f, row.Generation, 1001)
				checkCause(t, label+" method", publicErr, tc.want, "")
				if tc.want == errFreezeSize {
					checkCause(t, label+" setup close database", c.db.Close(), nil, "")
					_, closedErr := freeze(testCtx(t), c, f, row.Generation, 1001)
					checkCause(t, label+" closed database", closedErr, errFreezeSize, "")
				}
				got, err := decodeOnboardingFreeze(f.envelope, f.file)
				if tc.want == nil {
					if err != nil || !reflect.DeepEqual(got, want) {
						t.Fatalf("%s: want decoded action preserved at size limit, got %+v, %v", label, got, err)
					}
					if err := matchOnboardingFreeze(got, row, false); err != nil {
						t.Fatalf("%s: want current draft match, got %v", label, err)
					}
					return
				}
				if !errors.Is(err, ErrOperatorInput) || !reflect.DeepEqual(got, approval.OnboardingAction{}) {
					t.Fatalf("%s: want zero action and %v wrapping input, got %+v, %v", label, tc.want, got, err)
				}
				for _, cause := range []error{errFreezeSize, errFreezeLF, errFreezeTag} {
					if errors.Is(err, cause) != (cause == tc.want) {
						t.Fatalf("%s: want only %v as file cause, got %v", label, tc.want, err)
					}
				}
			})
		}
	})
	t.Run("F3", func(t *testing.T) {
		for _, name := range []string{"profile-propose", "preset-create", "trailing", "order", "shape", "id", "kind",
			"store", "device", "inode", "target", "stale", "identity-stale"} {
			t.Run(name, func(t *testing.T) {
				label, kind := "F3/"+name, approval.OnboardingProfilePropose
				if name == "preset-create" {
					kind = approval.OnboardingPresetCreate
				}
				c, f, want := fixture(t, label, kind)
				mismatch := name
				switch name {
				case "id", "identity-stale":
					want.ID, mismatch = "oa-"+strings.Repeat("2", 32), "id"
				case "store":
					want.Store += ".other"
				case "kind":
					f.request.Kind = approval.OnboardingPresetCreate
				case "device":
					f.request.DestinationID.Dev++
				case "inode":
					f.request.DestinationID.Ino++
				case "target":
					f.request.Target = "other.proposed.json"
				case "shape":
					want.Review = ""
				}
				row := admit(t, label, c, f.request)
				for _, component := range []struct{ name, envelope, draft string }{
					{"id", want.ID, row.ID}, {"kind", want.Kind, row.Kind}, {"store", want.Store, row.Store},
					{"device", strconv.FormatUint(want.DestinationID.Dev, 10), row.DestDev},
					{"inode", strconv.FormatUint(want.DestinationID.Ino, 10), row.DestIno},
					{"target", want.Target, row.Basename},
				} {
					if (component.envelope != component.draft) != (component.name == mismatch) {
						t.Fatalf("%s setup: unexpected identity comparison for %s: %q vs %q", label, component.name, component.envelope, component.draft)
					}
				}
				switch name {
				case "id", "identity-stale", "store", "shape":
					f.envelope = encode(t, label, want, name != "shape")
				case "trailing", "order":
					f.envelope = append(f.envelope, ' ')
				}
				if name == "order" {
					f.file = nil
				}
				generation := row.Generation
				if name == "stale" || name == "identity-stale" {
					generation = 0
				}
				_, publicErr := c.FreezeOnboardingDraft(testCtx(t), f.request.ID, generation, [32]byte(row.InputDigest), f.envelope, f.file, f.challenge, 1001)
				got, err := decodeOnboardingFreeze(f.envelope, f.file)
				var refusal *approval.OnboardingRefusalError
				switch name {
				case "order":
					checkCause(t, label+" decoder", err, approval.ErrOnboardingDecode, "")
					checkCause(t, label+" method", publicErr, approval.ErrOnboardingDecode, "")
					if errors.Is(err, errFreezeSize) || errors.Is(publicErr, errFreezeSize) {
						t.Fatalf("%s: want decode without size refusal, got decoder %v, method %v", label, err, publicErr)
					}
					return
				case "trailing", "shape":
					checkCause(t, label+" method", publicErr, ErrOperatorInput, "")
					if name == "trailing" {
						checkCause(t, label+" method", publicErr, approval.ErrOnboardingDecode, "")
					} else {
						checkCause(t, label+" method", publicErr, ErrOperatorInput, "review")
					}
					if !errors.Is(err, ErrOperatorInput) || !reflect.DeepEqual(got, approval.OnboardingAction{}) ||
						errors.Is(err, approval.ErrOnboardingDecode) != (name == "trailing") {
						t.Fatalf("%s: want zero action and input with strict decode only for trailing, got %+v, %v", label, got, err)
					}
					if name == "shape" && (!errors.As(err, &refusal) || refusal.Class != "review") {
						t.Fatalf("%s: want typed review refusal, got %v", label, err)
					}
					return
				}
				if err != nil || !reflect.DeepEqual(got, want) {
					t.Fatalf("%s: want decoded action preserved, got %+v, %v", label, got, err)
				}
				err = matchOnboardingFreeze(got, row, name == "stale" || name == "identity-stale")
				switch name {
				case "profile-propose", "preset-create":
					checkCause(t, label+" method", publicErr, nil, "")
					if err != nil {
						t.Fatalf("%s: want current draft match, got %v", label, err)
					}
				default:
					class, cause, other := "identity", ErrOperatorInput, ErrOperatorConflict
					if name == "stale" {
						class, cause, other = "conflict", ErrOperatorConflict, ErrOperatorInput
					}
					checkCause(t, label+" method", publicErr, cause, class)
					if errors.Is(publicErr, other) {
						t.Fatalf("%s method: want only %v, got %v", label, cause, publicErr)
					}
					if !errors.Is(err, cause) || errors.Is(err, other) || !errors.As(err, &refusal) || refusal.Class != class {
						t.Fatalf("%s: want typed %s refusal wrapping %v, got %v", label, class, cause, err)
					}
				}
			})
		}
	})
	open := func(t *testing.T, label, path string, opener func(string) (*Credentials, error)) *Credentials {
		t.Helper()
		c, err := opener(path)
		checkCause(t, label+" setup open credentials", err, nil, "")
		t.Cleanup(func() { _ = c.Close() })
		return c
	}
	t.Run("F1", func(t *testing.T) {
		for _, kind := range []string{approval.OnboardingProfilePropose, approval.OnboardingPresetCreate} {
			t.Run(kind, func(t *testing.T) {
				label := "F1/" + kind
				c, f, a := fixture(t, label, kind)
				ctx, want := testCtx(t), admit(t, label, c, f.request)
				digest := sha256.Sum256(f.envelope)
				if signed, err := approval.OnboardingSignatureDigest(a); err != nil || signed != digest {
					t.Fatalf("%s setup: want signature digest equal to independent SHA-256, got %x, %v", label, signed, err)
				}
				want.State, want.Generation = "requested", 2
				want.Envelope = sql.Null[[]byte]{V: bytes.Clone(f.envelope), Valid: true}
				want.Artifact = sql.Null[[]byte]{V: bytes.Clone(f.file), Valid: true}
				want.Digest = sql.Null[[]byte]{V: digest[:], Valid: true}
				want.Challenge = sql.Null[[]byte]{V: bytes.Clone(f.challenge[:]), Valid: true}
				check := func(stage string, got OnboardingActionRow, err error) {
					t.Helper()
					if err != nil || !reflect.DeepEqual(got, want) {
						t.Fatalf("%s %s: want exact frozen row and review bytes, got state=%s generation=%d artifact=%q terminal=%v err=%v",
							label, stage, got.State, got.Generation, got.Artifact.V, got.TerminalAt, err)
					}
				}
				got, err := freeze(ctx, c, f, 1, 1599)
				check("returned", got, err)
				f.envelope[0], f.file[0] = 0, 0
				f.challenge[0] ^= 1
				check("after caller mutation", got, nil)
				reader := open(t, label, c.lock.dbPath, OpenCredentialsReadOnly)
				read, err := reader.ReadOnboardingAction(ctx, want.ID, 1599)
				check("reopened at 1599", read, err)
				for _, row := range []OnboardingActionRow{got, read} {
					check("before row mutation", row, nil)
					for _, b := range [][]byte{row.Input, row.InputDigest, row.Envelope.V, row.Digest.V, row.Challenge.V, row.Artifact.V} {
						b[0] ^= 1
					}
				}
				again, err := reader.ReadOnboardingAction(ctx, want.ID, 1599)
				check("after read mutation", again, err)
				want.State, want.TerminalAt = "expired", sql.NullInt64{Int64: 1600, Valid: true}
				expired, err := reader.ReadOnboardingAction(ctx, want.ID, 1600)
				check("projected expiry with retained review at 1600", expired, err)
			})
		}
	})
	t.Run("F4", func(t *testing.T) {
		for name, tc := range map[string]struct {
			now  int64
			want error
		}{
			"generation": {1599, ErrOperatorConflict}, "digest": {1599, ErrOperatorConflict},
			"second": {1599, ErrOperatorConflict}, "cancelled": {1599, ErrOperatorConflict},
			"expiry": {1600, ErrOperatorExpired}, "swept": {1600, ErrOperatorExpired},
			"early": {999, ErrOperatorInput}, "last": {1599, nil}, "key": {1599, ErrOperatorMissing},
		} {
			t.Run(name, func(t *testing.T) {
				label := "F4/" + name
				c, f, _ := fixture(t, label, approval.OnboardingProfilePropose)
				ctx, draft := testCtx(t), admit(t, label, c, f.request)
				generation, now, want := draft.Generation, tc.now, tc.want
				switch name {
				case "generation":
					generation = 0
				case "digest":
					f.inputDigest[0] ^= 1
				case "second":
					first, err := freeze(ctx, c, f, generation, 1001)
					checkCause(t, label+" setup first freeze", err, nil, "")
					generation = first.Generation
				case "cancelled":
					_, err := c.db.ExecContext(ctx, `UPDATE onboarding_actions SET state = 'cancelled', terminal_at = 1001 WHERE id = ?`, draft.ID)
					checkCause(t, label+" setup cancel draft", err, nil, "")
				case "swept":
					if swept, err := c.RequestOnboardingDraft(ctx, f.request, now); err != nil || swept.State != "expired" {
						t.Fatalf("%s setup: want sweep committed, got %s, %v", label, swept.State, err)
					}
				case "key":
					f.request.ID = "oa-" + strings.Repeat("2", 32)
				}
				const lookup = `SELECT ` + onboardingColumns + ` FROM onboarding_actions WHERE id = ?`
				before, err := scanOnboardingAction(c.db.QueryRowContext(ctx, lookup, draft.ID))
				checkCause(t, label+" setup read raw row", err, nil, "")
				tx, err := c.db.BeginTx(ctx, nil)
				checkCause(t, label+" setup begin direct CAS", err, nil, "")
				err = freezeOnboardingCAS(ctx, tx, f.request.ID, generation, f.inputDigest, f.envelope, sha256.Sum256(f.envelope), f.challenge, f.file, now)
				checkCause(t, label+" setup roll back direct CAS", tx.Rollback(), nil, "")
				var casWant error
				if want != nil {
					casWant = ErrOperatorConflict
				}
				checkCause(t, label+" direct CAS", err, casWant, "")
				_, err = freeze(ctx, c, f, generation, now)
				class := ""
				if want == ErrOperatorConflict {
					class = "conflict"
				}
				checkCause(t, label+" method", err, want, class)
				after, err := scanOnboardingAction(c.db.QueryRowContext(ctx, lookup, draft.ID))
				if want != nil && (err != nil || !reflect.DeepEqual(after, before)) {
					t.Fatalf("%s: want raw row unchanged on refusal %v, got read error %v", label, want, err)
				}
			})
		}
	})
	t.Run("F5", func(t *testing.T) {
		const lookup = `SELECT ` + onboardingColumns + ` FROM onboarding_actions WHERE id = ?`
		t.Run("race", func(t *testing.T) {
			const label = "F5/race"
			c, first, _ := fixture(t, label, approval.OnboardingProfilePropose)
			draft := admit(t, label, c, first.request)
			second := first
			second.challenge[0] ^= 1
			firstCtx, secondCtx := testCtx(t), testCtx(t)
			var firstRow, secondRow OnboardingActionRow
			var firstErr, secondErr error
			raceTwo("race", func() {
				firstRow, firstErr = freeze(firstCtx, c, first, draft.Generation, 1001)
			}, func() {
				secondRow, secondErr = freeze(secondCtx, c, second, draft.Generation, 1001)
			})
			if (firstErr == nil) == (secondErr == nil) {
				t.Fatalf("%s: want one success and one conflict, got first %v, second %v", label, firstErr, secondErr)
			}
			winner, loser, winnerRow, loserErr := first, second, firstRow, secondErr
			if firstErr != nil {
				winner, loser, winnerRow, loserErr = second, first, secondRow, firstErr
			}
			// The single connection serializes both transactions, so the loser sees a stale row before the CAS.
			checkCause(t, label+" loser", loserErr, ErrOperatorConflict, "conflict")

			ctx := testCtx(t)
			var count int
			err := c.db.QueryRowContext(ctx, `SELECT count(*) FROM onboarding_actions`).Scan(&count)
			if err != nil || count != 1 {
				t.Fatalf("%s: want one durable row, got %d, %v", label, count, err)
			}
			raw, err := scanOnboardingAction(c.db.QueryRowContext(ctx, lookup, draft.ID))
			checkCause(t, label+" raw read", err, nil, "")
			if raw.State != "requested" || raw.Generation != 2 || !raw.Challenge.Valid ||
				!bytes.Equal(raw.Challenge.V, winner.challenge[:]) || bytes.Equal(raw.Challenge.V, loser.challenge[:]) {
				t.Fatalf("%s: want requested generation 2 with winner challenge %x, got %s generation %d challenge %x (valid %t)",
					label, winner.challenge, raw.State, raw.Generation, raw.Challenge.V, raw.Challenge.Valid)
			}
			read, err := c.ReadOnboardingAction(ctx, draft.ID, 1001)
			if err != nil || !reflect.DeepEqual(read, raw) || !reflect.DeepEqual(winnerRow, raw) {
				t.Fatalf("%s: want raw, public and winner rows equal, got raw=%+v public=%+v winner=%+v err=%v",
					label, raw, read, winnerRow, err)
			}
		})
		t.Run("ignore", func(t *testing.T) {
			const label = "F5/ignore"
			c, f, _ := fixture(t, label, approval.OnboardingProfilePropose)
			ctx, draft := testCtx(t), admit(t, label, c, f.request)
			before, err := scanOnboardingAction(c.db.QueryRowContext(ctx, lookup, draft.ID))
			checkCause(t, label+" setup read raw draft", err, nil, "")
			_, err = c.db.ExecContext(ctx, `CREATE TRIGGER test_f5_ignore_onboarding_update
				BEFORE UPDATE ON onboarding_actions BEGIN SELECT RAISE(IGNORE); END`)
			checkCause(t, label+" setup install ignore trigger", err, nil, "")

			_, err = freeze(ctx, c, f, draft.Generation, 1001)
			checkCause(t, label+" ignored update", err, ErrOperatorConflict, "")
			after, err := scanOnboardingAction(c.db.QueryRowContext(ctx, lookup, draft.ID))
			if err != nil || !reflect.DeepEqual(after, before) {
				t.Fatalf("%s: want raw draft unchanged after ignored update, got %+v, %v", label, after, err)
			}

			_, err = c.db.ExecContext(ctx, `DROP TRIGGER test_f5_ignore_onboarding_update`)
			checkCause(t, label+" setup drop ignore trigger", err, nil, "")
			got, err := freeze(ctx, c, f, draft.Generation, 1001)
			if err != nil || got.State != "requested" || got.Generation != 2 {
				t.Fatalf("%s setup: want valid freeze without trigger, got %s generation %d, %v", label, got.State, got.Generation, err)
			}
		})
	})
	t.Run("R1", func(t *testing.T) {
		for _, name := range []string{"no-deadline", "v13", "missing", "read-only", "foreign"} {
			t.Run(name, func(t *testing.T) {
				label := "R1/" + name
				c, f, a := fixture(t, label, approval.OnboardingProfilePropose)
				ctx := testCtx(t)
				if name == "missing" {
					_, err := freeze(ctx, c, f, 1, 1001)
					checkCause(t, label, err, ErrOperatorMissing, "")
				}
				row := admit(t, label, c, f.request)
				want := ErrOperatorInput
				switch name {
				case "no-deadline":
					ctx, want = t.Context(), ErrNoDeadline
				case "missing":
					return
				case "read-only":
					c = open(t, label, c.lock.dbPath, OpenCredentialsReadOnly)
				case "foreign":
					a.ID, a.Store = "oa-"+strings.Repeat("2", 32), a.Store+".other"
					_, err := c.db.ExecContext(ctx, `INSERT INTO onboarding_actions (id, operation_id, kind, store, dest_dev, dest_ino, basename, input, input_digest, created_at, expires_at, state, generation)
						SELECT ?, ?, kind, ?, dest_dev, dest_ino, basename, input, input_digest, created_at, expires_at, state, generation FROM onboarding_actions WHERE id = ?`,
						a.ID, strings.Repeat("2", 32), a.Store, row.ID)
					checkCause(t, label+" setup insert foreign draft", err, nil, "")
					f.request.ID, f.envelope = a.ID, encode(t, label, a, true)
				case "v13":
					path := filepath.Join(t.TempDir(), CredentialsFileName)
					raw := rawDB(t, path)
					_, err := raw.Exec(credentialsSchemaSQL + operatorSchemaSQL + allowanceSchemaSQL + packageReservationsSQL + narrowChildrenSQL + "\nPRAGMA user_version = 13;")
					checkCause(t, label+" setup create v13 schema", err, nil, "")
					checkCause(t, label+" setup close raw DB", raw.Close(), nil, "")
					old := open(t, label, path, OpenCredentials)
					_, err = freeze(ctx, old, f, row.Generation, 1001)
					var older *OlderCredentialsStoreError
					if !errors.As(err, &older) || older.Version != 13 || older.Need != 14 {
						t.Fatalf("%s: want older store error for version 13, need 14, got %v", label, err)
					}
					return
				}
				_, err := freeze(ctx, c, f, row.Generation, 1001)
				checkCause(t, label, err, want, "")
			})
		}
	})
}
