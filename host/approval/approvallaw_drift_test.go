package approval

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"path/filepath"
	"strings"
	"testing"

	"github.com/sunholo-data/ailang-world/host/sketchtest"
)

// Row 275 S4 (coding-standards S3, D-WORLD-127): admission, the mint-row binding and the
// standing-allowance draw are bound to design_docs/sketches/approvallaw.ail by replaying the
// sketch's own rows through Admit, MintMatches and AdmitAllowanceDraw. The sketch's broker laws
// are mirrored in host/broker/approvallaw_drift_test.go.

func approvalLawSketch(t *testing.T, names ...string) map[string][]sketchtest.Row {
	path := filepath.Join("..", "..", "design_docs", "sketches", "approvallaw.ail")
	return sketchtest.Pick(t, sketchtest.Load(t, path, "sketches/approvallaw"), names...)
}

// mintMismatchRow builds the request and minted row a mintMismatch row describes.
func mintMismatchRow(tb testing.TB, a []any) (MintRequest, MintFacts) {
	r := MintRequest{
		Episode:    "demo",
		Grants:     []Grant{{Effect: "Workspace.Read", Scope: "repo", Budget: 3}},
		TTLSeconds: sketchtest.Int(tb, a, 8),
		Profile:    ProfileRef{Project: "proj", Digest: "sha256:p"},
	}
	expiresAt := sketchtest.Int(tb, a, 6)
	grant := FactGrant{Effect: "Workspace.Read", Scope: "repo", ExpiresAt: expiresAt, Budget: 3}
	if !sketchtest.Bool(tb, a, 4) {
		grant.Budget = 4
	}
	if !sketchtest.Bool(tb, a, 5) {
		grant.ExpiresAt = expiresAt + 1
	}
	grants, err := json.Marshal([]FactGrant{grant})
	if err != nil {
		tb.Fatal(err)
	}
	if !sketchtest.Bool(tb, a, 3) {
		grants, _ = json.Marshal([]FactGrant{grant, grant})
	}
	if !sketchtest.Bool(tb, a, 2) {
		grants = []byte("not json")
	}
	f := MintFacts{
		CredentialID: "tok-hash", TokenHash: "tok-hash", EpisodeID: "demo", GrantsJSON: string(grants),
		ExpiresAt: expiresAt, CreatedAt: sketchtest.Int(tb, a, 7),
		RequestCreatedAt: sketchtest.Int(tb, a, 9), ConsumedAt: sketchtest.Int(tb, a, 10),
		Project: "proj", ProfileDigest: "sha256:p",
	}
	if !sketchtest.Bool(tb, a, 0) {
		f.CredentialID = "other"
	}
	if !sketchtest.Bool(tb, a, 1) {
		f.EpisodeID = "other"
	}
	if !sketchtest.Bool(tb, a, 11) {
		f.Project = "other"
	}
	if !sketchtest.Bool(tb, a, 12) {
		f.ProfileDigest = "other"
	}
	return r, f
}

// rawAllowance encodes a exactly as CanonicalAllowance does, but without validating it first,
// so an allowance that fails its own bounds still has bytes for the draw to decode.
func rawAllowance(tb testing.TB, a StandingAllowance) []byte {
	var buf bytes.Buffer
	enc := json.NewEncoder(&buf)
	enc.SetEscapeHTML(false)
	if err := enc.Encode(a); err != nil {
		tb.Fatal(err)
	}
	return bytes.TrimSuffix(buf.Bytes(), []byte("\n"))
}

// allowanceDrawCodes names AdmitAllowanceDraw's refusals by the sketch's codes, in law order.
var allowanceDrawCodes = []struct {
	err  error
	code string
}{
	{ErrAllowanceMissionLoopExcluded, "mission-loop"},
	{ErrAllowanceDigestMismatch, "digest"},
	{ErrAllowanceRevoked, "revoked"},
	{ErrAllowanceApproverRevoked, "approver-revoked"},
	{ErrAllowanceClockBehind, "clock-behind"},
	{ErrAllowanceExpired, "expired"},
	{ErrAllowanceBoundExceeded, "validity"},
	{ErrAllowancePresetMismatch, "preset"},
	{ErrAllowanceProfileMismatch, "profile"},
	{ErrAllowanceRepoNotAllowed, "repo"},
	{ErrAllowanceGrantsMismatch, "grants"},
	{ErrAllowanceTTLExceeded, "ttl"},
	{ErrNegative, "negative-draws"},
	{ErrAllowanceDailyCapReached, "daily-cap"},
}

func allowanceDrawRow(tb testing.TB, a []any) AllowanceDrawInput {
	grants := []Grant{{Effect: "Workspace.Read", Scope: "repo", Budget: 3}}
	al := StandingAllowance{
		Schema: AllowanceSchema, PresetName: "demo", PresetSHA256: strings.Repeat("e", 64),
		Profile: ProfileRef{Project: "proj", Digest: "sha256:p"}, Repos: []string{"/repos/a"},
		Grants: grants, TTLSeconds: sketchtest.Int(tb, a, 14), MaxPerDay: int(sketchtest.Int(tb, a, 16)),
		ValidDays: int(sketchtest.Int(tb, a, 8)), WorldDB: "/w/world.db", CredentialsDB: "/w/cred.db",
		WorkspaceRoot: "/w/ws", ExcludeMissionLoop: sketchtest.Bool(tb, a, 0),
	}
	raw := rawAllowance(tb, al)
	sum := sha256.Sum256(raw)
	in := AllowanceDrawInput{
		RawPayload: raw, StoredDigestHex: hex.EncodeToString(sum[:]),
		Now: sketchtest.Int(tb, a, 5), ApprovedAt: sketchtest.Int(tb, a, 6), ExpiresAt: sketchtest.Int(tb, a, 7),
		ApproverRevoked: sketchtest.Bool(tb, a, 4),
		PresetName:      al.PresetName, PresetSHA256: al.PresetSHA256, Profile: al.Profile,
		Repo: "/repos/a", Grants: grants, TTLSeconds: sketchtest.Int(tb, a, 13),
		DrawsToday: int(sketchtest.Int(tb, a, 15)),
	}
	if !sketchtest.Bool(tb, a, 1) {
		in.StoredDigestHex = strings.Repeat("0", 64)
	}
	if sketchtest.Bool(tb, a, 2) {
		in.Caller = CallerMissionLoop
	}
	if sketchtest.Bool(tb, a, 3) {
		at := int64(1)
		in.RevokedAt = &at
	}
	if !sketchtest.Bool(tb, a, 9) {
		in.PresetSHA256 = strings.Repeat("f", 64)
	}
	if !sketchtest.Bool(tb, a, 10) {
		in.Profile = ProfileRef{}
	}
	if !sketchtest.Bool(tb, a, 11) {
		in.Repo = "/repos/b"
	}
	if !sketchtest.Bool(tb, a, 12) {
		in.Grants = []Grant{{Effect: "Workspace.Write", Scope: "repo", Budget: 3}}
	}
	return in
}

func TestApprovalLawSketchRows(t *testing.T) {
	laws := approvalLawSketch(t, "admitVerdict", "mintMismatch", "allowanceDrawRefusal")
	sketchtest.Replay(t, laws, map[string]sketchtest.Mirror{
		"admitVerdict": func(tb testing.TB, a []any) any {
			in := AdmitInput{
				Consumed: sketchtest.Bool(tb, a, 0), Now: sketchtest.Int(tb, a, 1),
				CreatedAt: sketchtest.Int(tb, a, 2), ExpiresAt: sketchtest.Int(tb, a, 3),
				StoredDigest: [32]byte{1}, BytesDigest: [32]byte{1},
			}
			if !sketchtest.Bool(tb, a, 4) {
				in.BytesDigest = [32]byte{2}
			}
			return Admit(in).String()
		},
		"mintMismatch": func(tb testing.TB, a []any) any {
			err := MintMatches(mintMismatchRow(tb, a))
			if err == nil {
				return ""
			}
			var mm *MintMismatchError
			if !errors.As(err, &mm) {
				tb.Fatalf("MintMatches returned %T %v, want *MintMismatchError", err, err)
			}
			return mm.Column
		},
		"allowanceDrawRefusal": func(tb testing.TB, a []any) any {
			err := AdmitAllowanceDraw(allowanceDrawRow(tb, a))
			if err == nil {
				return ""
			}
			for _, c := range allowanceDrawCodes {
				if errors.Is(err, c.err) {
					return c.code
				}
			}
			tb.Fatalf("AdmitAllowanceDraw returned an unnamed refusal: %v", err)
			return nil
		},
	}, 39)
}
