package approval

import (
	"encoding/json"
	"errors"
	"strings"
	"testing"
)

func TestApprovalGrantScopeDecode(t *testing.T) {
	t.Run("malformed-package", func(t *testing.T) {
		const createdAt, expiresAt = 1000, 1060
		r := MintRequest{
			Episode: "ep", TTLSeconds: expiresAt - createdAt,
			Grants: []Grant{{Effect: "Workspace.Write", Scope: "package:packages//san", Budget: 20}},
		}
		f := MintFacts{
			EpisodeID: r.Episode, GrantsJSON: grantsJSON(t, expiresAt, r.Grants...),
			CreatedAt: createdAt, ExpiresAt: expiresAt,
			RequestCreatedAt: createdAt, ConsumedAt: createdAt,
		}
		err := MintMatches(r, f)
		var mismatch *MintMismatchError
		if !errors.As(err, &mismatch) || mismatch.Column != "grants_json" || mismatch.Got != "undecodable" {
			t.Fatalf("MintMatches did not refuse the matching malformed package fact at decode: %v", err)
		}
	})

	t.Run("wrong-effect", func(t *testing.T) {
		r := fixtureRequest()
		r.Grants = []Grant{{Effect: "Workspace.Read", Scope: "package:packages/san", Budget: 20}}
		wire, err := Canonical(r)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := Decode(wire); !errors.Is(err, ErrDecode) ||
			!strings.Contains(err.Error(), "package grant scope requires Workspace.Write or Workspace.Delete") {
			t.Fatalf("Decode did not refuse a package scope for Workspace.Read: %v", err)
		}
	})

	t.Run("unknown-key", func(t *testing.T) {
		var request MintRequest
		input := `{"grants":[{"effect":"Workspace.Write","scope":"worktree","budget":20,"extra":1}]}`
		if err := json.Unmarshal([]byte(input), &request); err == nil ||
			!strings.Contains(err.Error(), `unknown field "extra"`) {
			t.Fatalf("nested Grant did not refuse unknown field: %v", err)
		}
		var facts []FactGrant
		input = `[{"Effect":"Workspace.Write","Scope":"worktree","ExpiresAt":30,"Budget":20,"Extra":1}]`
		if err := json.Unmarshal([]byte(input), &facts); err == nil ||
			!strings.Contains(err.Error(), `unknown field "Extra"`) {
			t.Fatalf("nested FactGrant did not refuse unknown field: %v", err)
		}
	})

	t.Run("ordinary-scope", func(t *testing.T) {
		for _, row := range []struct {
			wire  string
			grant any
		}{
			{`{"effect":"Workspace.Read","scope":" /Tmp/B/ x ","budget":9007199254740993}`, new(Grant)},
			{`{"Effect":"Workspace.Read","Scope":" /Tmp/B/ x ","ExpiresAt":9007199254740995,"Budget":9007199254740993}`, new(FactGrant)},
		} {
			if err := json.Unmarshal([]byte(row.wire), row.grant); err != nil {
				t.Fatalf("legacy %T decode: %v", row.grant, err)
			}
			got, err := json.Marshal(row.grant)
			if err != nil || string(got) != row.wire {
				t.Fatalf("legacy %T round trip = %s, %v; want %s", row.grant, got, err, row.wire)
			}
		}
	})
}
