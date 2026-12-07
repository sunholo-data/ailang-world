package approval

import (
	"encoding/json"
	"errors"
	"strings"
	"testing"
)

func TestIsReservedGrantScopeSpelling(t *testing.T) {
	check := func(t *testing.T, scopes []string, reserved, valid bool) {
		t.Helper()
		for _, scope := range scopes {
			if got := IsReservedGrantScope(scope); got != reserved {
				t.Errorf("IsReservedGrantScope(%q) = %t, want %t", scope, got, reserved)
			}
			r := fixtureRequest()
			r.Grants = []Grant{{Effect: "Workspace.Write", Scope: scope, Budget: 20}}
			wire, err := Canonical(r)
			if err != nil {
				t.Fatal(err)
			}
			decoded, err := Decode(wire)
			if valid {
				if err != nil || len(decoded.Grants) != 1 || decoded.Grants[0].Scope != scope {
					t.Errorf("Decode(%q) = %+v, %v, want the original scope", scope, decoded.Grants, err)
				}
			} else if !errors.Is(err, ErrDecode) {
				t.Errorf("Decode(%q) = %v, want ErrDecode", scope, err)
			}
		}
	}
	t.Run("simplefold", func(t *testing.T) {
		check(t, []string{"pacKage:packages/san", "pacKage:packages/san"}, true, false)
	})
	t.Run("non-ascii-space", func(t *testing.T) {
		check(t, []string{"\tpackage\t:packages/san", "\u00a0package\u00a0:packages/san"}, true, false)
	})
	check(t, []string{"package:packages/san"}, true, true)
	check(t, []string{"worktree-file"}, true, false)
	check(t, []string{"worktree", "worktree-file ", "package", "packages:san"}, false, true)
}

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
