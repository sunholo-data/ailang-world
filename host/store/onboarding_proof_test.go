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
