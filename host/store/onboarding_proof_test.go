package store

import (
	"bytes"
	"crypto/sha256"
	"database/sql"
	"errors"
	"reflect"
	"testing"

	"github.com/sunholo-data/ailang-world/host/approval"
	"github.com/sunholo-data/ailang-world/host/approval/approvaltest"
)

func onboardingProofRig(t *testing.T, kind string) (*Credentials, OnboardingActionRow, *approvaltest.Passkey, []byte) {
	t.Helper()
	c, ctx := openTestCredentials(t), testCtx(t)
	f := onboardingDraftFixture(t, c, kind, 1)
	if _, err := c.RequestOnboardingDraft(ctx, f.request, 1000); err != nil {
		t.Fatal(err)
	}
	row, err := c.FreezeOnboardingDraft(ctx, f.request.ID, 1, f.inputDigest, f.envelope, f.file, f.challenge, 1001)
	if err != nil {
		t.Fatal(err)
	}
	digest := sha256.Sum256(f.envelope)
	if row.State != "requested" || row.Generation != 2 || row.ExpiresAt != 1600 ||
		!row.Challenge.Valid || !bytes.Equal(row.Challenge.V, f.challenge[:]) ||
		!row.Digest.Valid || !bytes.Equal(row.Digest.V, digest[:]) ||
		!row.Envelope.Valid || !bytes.Equal(row.Envelope.V, f.envelope) {
		t.Fatalf("frozen fixture differs: %+v", row)
	}
	key := approvaltest.NewPasskey(approval.AlgEdDSA, 61)
	for _, entry := range []struct {
		name string
		key  *approvaltest.Passkey
	}{{"mark-mac", key}, {"decoy", approvaltest.NewPasskey(approval.AlgEdDSA, 62)}} {
		a := ApproverRow{Name: entry.name, Format: approval.FormatWebAuthn, PublicKey: entry.key.Key().Canonical(), EnrolledAt: 900}
		p := PasskeyRow{Name: entry.name, CredentialID: entry.key.CredentialID(), RPID: "localhost", Origin: "http://localhost:7644",
			Alg: approval.AlgEdDSA, AAGUID: make([]byte, 16), SignCount: 1}
		if err := c.EnrolPasskey(ctx, a, p); err != nil {
			t.Fatal(err)
		}
	}
	h, err := approval.OnboardingActionMessageHash(digest, [32]byte(row.Challenge.V), row.ExpiresAt)
	if err != nil {
		t.Fatal(err)
	}
	return c, row, key, key.Assert("http://localhost:7644", "localhost", h, 2)
}

func TestOnboardingEnrollment(t *testing.T) {
	for _, child := range []string{"profile-propose", "preset-create", "max", "over", "parse", "unknown", "query", "key"} {
		t.Run(child, func(t *testing.T) {
			kind := approval.OnboardingProfilePropose
			if child == "preset-create" {
				kind = approval.OnboardingPresetCreate
			}
			c, row, key, raw := onboardingProofRig(t, kind)
			ctx := testCtx(t)
			dump := func() [][]string {
				t.Helper()
				var out [][]string
				for _, query := range []string{
					"SELECT * FROM onboarding_actions ORDER BY id",
					"SELECT * FROM approvers ORDER BY name",
					"SELECT * FROM webauthn_credentials ORDER BY name",
					"SELECT * FROM onboarding_effects ORDER BY identity",
				} {
					out = append(out, migration14Dump(t, child, c.db, query))
				}
				if len(out[3]) != 0 {
					t.Fatalf("unexpected effects: %v", out[3])
				}
				return out
			}
			before := dump()
			conn, err := c.db.Conn(ctx)
			if err != nil {
				t.Fatal(err)
			}
			tx, err := conn.BeginTx(ctx, nil)
			if err != nil {
				conn.Close()
				t.Fatal(err)
			}
			defer func() {
				if err := tx.Rollback(); err != nil && !errors.Is(err, sql.ErrTxDone) {
					t.Error(err)
				}
				if err := conn.Close(); err != nil {
					t.Fatal(err)
				}
				if after := dump(); !reflect.DeepEqual(before, after) {
					t.Fatalf("raw state changed after rollback: before %v, after %v", before, after)
				}
			}()
			queryRow := tx.QueryRowContext
			changes := func() int64 {
				t.Helper()
				var n int64
				if err := queryRow(ctx, "SELECT total_changes()").Scan(&n); err != nil {
					t.Fatal(err)
				}
				return n
			}
			want := approval.Approver{Name: "mark-mac", Format: approval.FormatWebAuthn, EnrolledAt: 900,
				Passkey: &approval.Passkey{RPID: "localhost", Origin: "http://localhost:7644", CredentialID: key.CredentialID(),
					Key: key.Key(), SignCount: 1}}
			lookup := func(raw []byte, expected approval.Approver, wantErr error) {
				t.Helper()
				n := changes()
				got, err := onboardingApprover(ctx, tx, raw)
				if after := changes(); after != n {
					t.Fatalf("lookup wrote on connection: total_changes %d -> %d", n, after)
				}
				if !errors.Is(err, wantErr) || !reflect.DeepEqual(got, expected) {
					t.Fatalf("lookup = %+v (%+v), err %v; want %+v (%+v), err %v", got, got.Passkey, err, expected, expected.Passkey, wantErr)
				}
			}
			zero := approval.Approver{}
			switch child {
			case "profile-propose", "preset-create":
				lookup(raw, want, nil)
				if _, err := tx.ExecContext(ctx, "UPDATE approvers SET last_used_at=950, revoked_at=960 WHERE name='mark-mac'"); err != nil {
					t.Fatal(err)
				}
				want.LastUsedAt, want.RevokedAt = 950, 960
				lookup(raw, want, nil)
			case "max":
				lookup(append(raw, bytes.Repeat([]byte(" "), approval.MaxPasskeyResponseBytes-len(raw))...), want, nil)
			case "over":
				lookup(append(raw, bytes.Repeat([]byte(" "), approval.MaxPasskeyResponseBytes+1-len(raw))...), zero, ErrOperatorInput)
				lookup(bytes.Repeat([]byte("!"), approval.MaxPasskeyResponseBytes+1), zero, ErrOperatorInput)
			case "parse":
				for _, invalid := range [][]byte{nil, []byte("y"), approvaltest.NewSigner(61).Sign("world-onboarding-action/v1", row.Envelope.V)} {
					lookup(invalid, zero, approval.ErrPasskeyResponse)
				}
			case "unknown":
				h, err := approval.OnboardingActionMessageHash([32]byte(row.Digest.V), [32]byte(row.Challenge.V), row.ExpiresAt)
				if err != nil {
					t.Fatal(err)
				}
				unknown := approvaltest.NewPasskey(approval.AlgEdDSA, 63)
				lookup(unknown.Assert("http://localhost:7644", "localhost", h, 2), zero, ErrApproverUnknown)
			case "query":
				if err := tx.Rollback(); err != nil {
					t.Fatal(err)
				}
				queryRow = conn.QueryRowContext
				lookup(raw, zero, sql.ErrTxDone)
			case "key":
				if _, err := tx.ExecContext(ctx, "UPDATE approvers SET public_key=x'00' WHERE name='mark-mac'"); err != nil {
					t.Fatal(err)
				}
				lookup(raw, zero, approval.ErrCOSEKey)
			}
		})
	}
}

func TestOnboardingConsumption(t *testing.T) {
	for _, child := range []string{"decode", "enrollment", "digest", "time", "proof", "challenge", "rp", "origin", "uv", "backup", "revoked", "future", "equal", "file", "identity", "binds", "transaction", "assertion", "credential", "unsigned", "zero", "use", "counter", "advance"} {
		t.Run(child, func(t *testing.T) {
			c, row, key, raw := onboardingProofRig(t, approval.OnboardingProfilePropose)
			ctx := testCtx(t)
			dump := func() [][]string {
				return [][]string{
					migration14Dump(t, child, c.db, "SELECT * FROM onboarding_actions ORDER BY id"),
					migration14Dump(t, child, c.db, "SELECT * FROM approvers ORDER BY name"),
					migration14Dump(t, child, c.db, "SELECT * FROM webauthn_credentials ORDER BY name"),
					migration14Dump(t, child, c.db, "SELECT * FROM onboarding_effects ORDER BY identity"),
				}
			}
			before := dump()
			if len(before[3]) != 0 {
				t.Fatal("unexpected effects", before[3])
			}
			tx, err := c.db.BeginTx(ctx, nil)
			if err != nil {
				t.Fatal(err)
			}
			defer func() {
				if err := tx.Rollback(); err != nil {
					t.Fatal(err)
				}
				if after := dump(); !reflect.DeepEqual(before, after) {
					t.Fatalf("rollback state: got %v, want %v", after, before)
				}
			}()
			changes := func() int64 {
				t.Helper()
				var n int64
				if err := tx.QueryRowContext(ctx, "SELECT total_changes()").Scan(&n); err != nil {
					t.Fatal(err)
				}
				return n
			}
			exec := func(query string) {
				t.Helper()
				if _, err := tx.ExecContext(ctx, query); err != nil {
					t.Fatal(err)
				}
			}
			check := func(err, want error, class string, verdict approval.Verdict) {
				t.Helper()
				var refusal *approval.OnboardingRefusalError
				var admission *approval.NotAdmittedError
				if ((class == "" || want != nil) && !errors.Is(err, want)) || (class != "" && (!errors.As(err, &refusal) || refusal.Class != class)) ||
					(verdict != 0 && (!errors.As(err, &admission) || admission.Verdict != verdict)) {
					t.Fatalf("refusal = %v; want %v class %q verdict %v", err, want, class, verdict)
				}
			}
			verify := func(now int64) (onboardingVerification, error) {
				t.Helper()
				n := changes()
				proof, err := verifyOnboarding(ctx, tx, row, raw, now)
				if after := changes(); after != n {
					t.Fatalf("verify wrote: total_changes %d -> %d", n, after)
				}
				return proof, err
			}
			h, err := approval.OnboardingActionMessageHash([32]byte(row.Digest.V), [32]byte(row.Challenge.V), row.ExpiresAt)
			if err != nil {
				t.Fatal(err)
			}
			var want error
			var class string
			var verdict approval.Verdict
			switch child {
			case "decode":
				row.Envelope.V, want = append(row.Envelope.V, ' '), approval.ErrOnboardingDecode
			case "enrollment":
				raw, want = approvaltest.NewPasskey(approval.AlgEdDSA, 63).Assert("http://localhost:7644", "localhost", h, 2), ErrApproverUnknown
			case "digest":
				row.Digest.V[0] ^= 1
				class, verdict = "admission", approval.RefuseDigestMismatch
			case "time":
				_, err := verify(999)
				check(err, nil, "admission", approval.RefuseClockBehind)
				_, err = verify(1600)
				check(err, nil, "admission", approval.RefuseExpired)
				return
			case "proof":
				row.Artifact.V = []byte("altered\n")
				raw, want, class = key.Assert("http://localhost:7644", "localhost", h, 2, approvaltest.Edit{BadSignature: true}), approval.ErrBadSignature, "assertion"
			case "challenge":
				h[0] ^= 1
				raw, want, class = key.Assert("http://localhost:7644", "localhost", h, 2), approval.ErrChallenge, "assertion"
			case "rp":
				raw, want, class = key.Assert("http://localhost:7644", "other", h, 2), approval.ErrRPIDHash, "assertion"
			case "origin":
				raw, want, class = key.Assert("http://localhost:7645", "localhost", h, 2), approval.ErrOriginMismatch, "assertion"
			case "uv":
				raw, want, class = key.Assert("http://localhost:7644", "localhost", h, 2, approvaltest.Edit{Clear: 4}), approval.ErrUserVerification, "assertion"
			case "backup":
				raw, want, class = key.Assert("http://localhost:7644", "localhost", h, 2, approvaltest.Edit{Set: 8}), approval.ErrBackupEligibility, "assertion"
			case "revoked":
				exec("UPDATE approvers SET revoked_at=1005 WHERE name='mark-mac'")
				want, class = approval.ErrApproverRevoked, "approver"
			case "future":
				exec("UPDATE approvers SET enrolled_at=1011 WHERE name='mark-mac'")
				want, class = approval.ErrApproverClockBehind, "approver"
			case "equal":
				exec("UPDATE webauthn_credentials SET sign_count=2 WHERE name='mark-mac'")
				want, class = approval.ErrSignCountRegression, "counter"
			case "zero":
				exec("UPDATE webauthn_credentials SET sign_count=0 WHERE name='mark-mac'")
				raw = key.Assert("http://localhost:7644", "localhost", h, 0)
			}
			proof, err := verify(1010)
			if want != nil || class != "" {
				check(err, want, class, verdict)
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			want, class = approval.ErrNotVerified, ""
			var writes int64
			switch child {
			case "file":
				row.Artifact.V, want = []byte("altered\n"), errFreezeTag
			case "identity":
				row.Basename, want, class = "other.json", ErrOperatorInput, "identity"
			case "binds":
				row.Challenge.V[0] ^= 1
			case "transaction":
				if err := tx.Rollback(); err != nil {
					t.Fatal(err)
				}
				tx, err = c.db.BeginTx(ctx, nil)
				if err != nil {
					t.Fatal(err)
				}
			case "assertion":
				raw = append(raw, ' ')
			case "credential":
				proof.ap.Passkey.CredentialID = approvaltest.NewPasskey(approval.AlgEdDSA, 62).CredentialID()
			case "unsigned":
				proof.signed = &approval.SignedOnboardingAction{}
			case "zero":
				want = ErrSignCountRegression
			case "use":
				exec("UPDATE approvers SET revoked_at=1005 WHERE name='mark-mac'")
				want = ErrApproverRevoked
			case "counter":
				exec("UPDATE webauthn_credentials SET sign_count=2 WHERE name='mark-mac'")
				want, writes = ErrSignCountRegression, 1 // last use precedes the failed counter update
			case "advance":
				want, writes = nil, 2
			}
			n := changes()
			by, err := consumeOnboarding(ctx, tx, proof, row, raw, 1010)
			if child == "binds" {
				var binding *approval.BindingError
				if !errors.As(err, &binding) || binding.Field != "challenge" {
					t.Fatalf("binds = %v; want challenge binding error", err)
				}
			} else {
				check(err, want, class, 0)
			}
			if child == "advance" && by != "webauthn:mark-mac" {
				t.Fatalf("approved by %q", by)
			}
			if after := changes(); after != n+writes {
				t.Fatalf("consume total_changes %d -> %d; want delta %d", n, after, writes)
			}
			if child == "advance" || child == "counter" {
				var count int64
				var used sql.NullInt64
				if err := tx.QueryRowContext(ctx, "SELECT sign_count, last_used_at FROM webauthn_credentials JOIN approvers USING(name) WHERE name='mark-mac'").Scan(&count, &used); err != nil {
					t.Fatal(err)
				}
				if count != 2 || used != (sql.NullInt64{Int64: 1010, Valid: true}) {
					t.Fatalf("in-tx count/use = %d/%v; want 2/1010", count, used)
				}
			}
		})
	}
}
