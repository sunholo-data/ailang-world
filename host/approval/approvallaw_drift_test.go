package approval

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"path/filepath"
	"slices"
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

// Row 275 S4b: the three validators, bound to the sketch's validation laws. Each row sets its
// facts on an otherwise valid value; the validator's refusal is read back as the law's code.

func operatorActionRow(tb testing.TB, a []any) OperatorAction {
	kind := sketchtest.Str(tb, a, 3)
	opts := OperatorOptions{Preset: "default", Headless: sketchtest.Bool(tb, a, 8)}
	if sketchtest.Bool(tb, a, 7) {
		opts.ConfirmOnSurface = true
	}
	n := int(sketchtest.Int(tb, a, 11))
	res := make([]OperatorResolved, n)
	for i := range res {
		res[i] = OperatorResolved{Name: fmt.Sprintf("fact_%02d", i), Value: "v"}
	}
	if !sketchtest.Bool(tb, a, 12) && n > 1 {
		res[0], res[1] = res[1], res[0]
	}
	o := OperatorAction{
		Schema: OperatorActionSchema, ID: "oa-" + strings.Repeat("0", 32), Kind: kind, Episode: "demo",
		Store: "/w/cred.db", Options: opts, Resolution: res,
		Task: strings.Repeat("t", int(sketchtest.Int(tb, a, 10))), Review: "review",
	}
	o.Argv = OperatorArgv(kind, o.Episode, opts)
	if !sketchtest.Bool(tb, a, 0) {
		o.Schema = "world/operator-action/v0"
	}
	if !sketchtest.Bool(tb, a, 1) {
		o.Review += "\x00"
	}
	if !sketchtest.Bool(tb, a, 2) {
		o.ID = "oa-short"
	}
	if !sketchtest.Bool(tb, a, 4) {
		o.Episode = "Demo"
	}
	if !sketchtest.Bool(tb, a, 5) {
		o.Store = "relative/cred.db"
	}
	if !sketchtest.Bool(tb, a, 6) {
		o.Options.Preset = "se-tools"
	}
	if !sketchtest.Bool(tb, a, 9) {
		o.Argv = append(slices.Clone(o.Argv), "--extra")
	}
	if !sketchtest.Bool(tb, a, 13) {
		o.Review = strings.TrimPrefix(o.Review, "review")
	}
	if sketchtest.Bool(tb, a, 14) && len(o.Resolution) > 0 {
		o.Resolution[len(o.Resolution)-1].Value = strings.Repeat("r", MaxOperatorActionBytes)
	}
	return o
}

// operatorActionCode names Validate's refusal by its step (O1-O13).
func operatorActionCode(tb testing.TB, err error) string {
	switch {
	case err == nil:
		return ""
	case errors.Is(err, ErrSchema):
		return "O1"
	case errors.Is(err, ErrString):
		return "O2"
	case errors.Is(err, ErrEpisode):
		return "O5"
	case errors.Is(err, ErrPath):
		return "O6"
	case errors.Is(err, ErrOperatorTask):
		return "O10"
	case errors.Is(err, ErrOperatorTooLarge):
		return "O13"
	}
	msg := strings.TrimPrefix(err.Error(), ErrOperatorAction.Error()+": ")
	for _, c := range []struct{ prefix, code string }{
		{"id ", "O3"}, {"kind is ", "O4"}, {"options.preset ", "O7"}, {"options: ", "O8"},
		{"argv is ", "O9"}, {"resolution", "O11"}, {"review is empty", "O12"},
	} {
		if errors.Is(err, ErrOperatorAction) && strings.HasPrefix(msg, c.prefix) {
			return c.code
		}
	}
	tb.Fatalf("OperatorAction.Validate returned an unnamed refusal: %v", err)
	return ""
}

func mintRequestRow(tb testing.TB, a []any) MintRequest {
	r := MintRequest{
		Schema: RequestSchema, Episode: "demo", WorldDB: "/w/world.db", WorkspaceRoot: "/w/ws",
		Worktree: "/w/ws/demo", Repo: "/repos/a", Branch: "main", ProfilesDir: "/w/profiles",
		CredentialsDB: "/w/cred.db", SessionFile: "/w/ws/demo/.session",
		Reuse: sketchtest.Bool(tb, a, 6), TTLSeconds: sketchtest.Int(tb, a, 10),
		Agent: sketchtest.Str(tb, a, 12),
	}
	if sketchtest.Bool(tb, a, 5) {
		r.Git = "/usr/bin/git"
	}
	for i := int64(0); i < sketchtest.Int(tb, a, 7); i++ {
		r.Grants = append(r.Grants, Grant{Effect: "Workspace.Read", Scope: "repo", Budget: sketchtest.Int(tb, a, 9)})
	}
	if !sketchtest.Bool(tb, a, 8) && len(r.Grants) > 0 {
		r.Grants[0].Scope = ""
	}
	if sketchtest.Bool(tb, a, 11) {
		r.Profile = ProfileRef{Project: "proj"}
	}
	if sketchtest.Bool(tb, a, 13) {
		r.MCPConfig = "/w/mcp.json"
	}
	if !sketchtest.Bool(tb, a, 0) {
		r.Schema = "world/mint-request/v0"
	}
	if !sketchtest.Bool(tb, a, 1) {
		r.Branch = "main\x00"
	}
	if !sketchtest.Bool(tb, a, 2) {
		r.Episode = "Demo"
	}
	if !sketchtest.Bool(tb, a, 3) {
		r.WorldDB = "world.db"
	}
	if !sketchtest.Bool(tb, a, 4) {
		r.Repo = "/repos/../a"
	}
	return r
}

// mintRequestCodes names MintRequest.Validate's refusals by the sketch's codes.
var mintRequestCodes = []struct {
	err  error
	code string
}{
	{ErrSchema, "schema"}, {ErrString, "string"}, {ErrEpisode, "episode"}, {ErrPath, "path"},
	{ErrGitReuse, "git-reuse"}, {ErrNoGrants, "no-grants"}, {ErrGrantEmpty, "grant-empty"},
	{ErrNegative, "negative"}, {ErrHalfProfile, "half-profile"}, {ErrAgent, "agent"},
	{ErrMCPConfig, "mcp-config"},
}

func verbRequestRow(tb testing.TB, a []any) VerbRequest {
	r := VerbRequest{
		Schema: VerbRequestSchema, Verb: sketchtest.Str(tb, a, 2), Episode: "demo",
		Argv:   []string{"ailang-worldd", "episode", "finish", "demo"},
		Prompt: "prompt", Scope: "github-pr:o/r#x", Title: "Title",
		Body: strings.Repeat("b", int(sketchtest.Int(tb, a, 10))),
	}
	for len(r.Argv) < int(sketchtest.Int(tb, a, 5)) {
		r.Argv = append(r.Argv, "--ready")
	}
	if !sketchtest.Bool(tb, a, 0) {
		r.Schema = "world/verb-request/v0"
	}
	if !sketchtest.Bool(tb, a, 1) {
		r.Committer = "op\xff" // V2 refuses invalid UTF-8 only; a NUL passes it
	}
	if !sketchtest.Bool(tb, a, 3) {
		r.Episode = "Demo"
	}
	if !sketchtest.Bool(tb, a, 4) {
		r.Argv[2] = "start"
	}
	if sketchtest.Bool(tb, a, 6) {
		r.Argv[len(r.Argv)-1] += "\t"
	}
	if !sketchtest.Bool(tb, a, 7) {
		r.Prompt = ""
	}
	if !sketchtest.Bool(tb, a, 8) {
		r.Scope = ""
	}
	if !sketchtest.Bool(tb, a, 9) {
		r.Title = ""
	}
	if sketchtest.Bool(tb, a, 11) {
		r.Protected = []string{strings.Repeat("p", MaxVerbRequestBytes)}
	}
	return r
}

// verbRequestCode names VerbRequest.Validate's refusal by its step (V1-V10).
func verbRequestCode(tb testing.TB, err error) string {
	switch {
	case err == nil:
		return ""
	case errors.Is(err, ErrSchema):
		return "V1"
	case errors.Is(err, ErrString):
		return "V2"
	case errors.Is(err, ErrEpisode):
		return "V4"
	}
	msg := strings.TrimPrefix(err.Error(), ErrVerbRequest.Error()+": ")
	for _, c := range []struct{ prefix, code string }{
		{"verb is ", "V3"}, {"argv does not start ", "V5"}, {"argv has ", "V6"}, {"argv[", "V7"},
		{"prompt is empty", "V8"}, {"scope is empty", "V8"}, {"title is empty", "V8"},
		{"body is ", "V9"}, {"the request is ", "V10"},
	} {
		if errors.Is(err, ErrVerbRequest) && strings.HasPrefix(msg, c.prefix) {
			return c.code
		}
	}
	tb.Fatalf("VerbRequest.Validate returned an unnamed refusal: %v", err)
	return ""
}

func TestApprovalValidationSketchRows(t *testing.T) {
	laws := approvalLawSketch(t, "operatorActionRefusal", "mintRequestRefusal", "verbRequestRefusal")
	sketchtest.Replay(t, laws, map[string]sketchtest.Mirror{
		"operatorActionRefusal": func(tb testing.TB, a []any) any {
			return operatorActionCode(tb, operatorActionRow(tb, a).Validate())
		},
		"mintRequestRefusal": func(tb testing.TB, a []any) any {
			err := mintRequestRow(tb, a).Validate()
			if err == nil {
				return ""
			}
			for _, c := range mintRequestCodes {
				if errors.Is(err, c.err) {
					return c.code
				}
			}
			tb.Fatalf("MintRequest.Validate returned an unnamed refusal: %v", err)
			return nil
		},
		"verbRequestRefusal": func(tb testing.TB, a []any) any {
			return verbRequestCode(tb, verbRequestRow(tb, a).Validate())
		},
	}, 53)
}
