package main

import (
	"encoding/json"
	"fmt"
	"strings"
	"testing"

	"github.com/sunholo-data/ailang-world/host/broker"
)

func TestPackageScopeGrammar(t *testing.T) {
	const write = "Workspace.Write"
	const canonical = "package:packages/san"
	component := strings.Repeat("a", 64)
	directory := "package:" + strings.Repeat(component+"/", 3) + strings.Repeat("b", 61)

	for _, tc := range []struct {
		name, effect, scope string
		valid               bool
	}{
		{"write", write, canonical, true},
		{"delete", "Workspace.Delete", canonical, true},
		{"component-punctuation", write, "package:0/a-b_c", true},
		{"history", "World.Read", "history", true},
		{"skills", "Workspace.Read", "skills", true},
		{"episode", "Workspace.Read", "episode", true},
		{"worktree", write, "worktree", true},
		{"literal-delimiters", "fs.read", "registry:origin=local", true},
		// Non-reserved scopes keep their exact bytes: case, slashes and spaces.
		{"legacy-literal-bytes", "Fs.Read", " /Tmp/B/ x ", true},
		{"component-64", write, "package:" + component, true},
		{"directory-256", write, directory, true},
		{"component-65", write, "package:" + component + "a", false},
		{"directory-257", write, directory + "b", false},
		{"prefix-case", write, "Package:packages/san", false},
		{"prefix-leading-space", write, " package:packages/san", false},
		{"prefix-trailing-space", write, "package :packages/san", false},
		{"dot-parent", write, "package:packages/x/../san", false},
		{"dot", write, "package:packages/./san", false},
		{"uppercase", write, "package:Packages/san", false},
		{"unicode", write, "package:packages/sán", false},
		{"leading-hyphen", write, "package:packages/-san", false},
		{"leading-underscore", write, "package:packages/_san", false},
		{"backslash", write, `package:packages\san`, false},
		{"absolute", write, "package:/packages/san", false},
		{"volume", write, "package:c:/packages/san", false},
		{"empty-component", write, "package:packages//san", false},
		{"empty-directory", write, "package:", false},
		{"trailing-slash", write, "package:packages/san/", false},
		{"whitespace", write, "package:packages/san ", false},
		{"wrong-effect", "Workspace.Read", canonical, false},
		{"selector", write, "worktree-file", false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			want := broker.Capability{Effect: tc.effect, Scope: tc.scope, Budget: 20}
			t.Run("CLI", func(t *testing.T) {
				spec := tc.effect + "=" + tc.scope + ":20"
				got, err := parseGrant(spec)
				assertGrantDecode(t, got, err, want, tc.valid)
			})
			t.Run("JSON", func(t *testing.T) {
				want := want
				want.ExpiresAt = 30
				wire := fmt.Sprintf(`{"Effect":%q,"Scope":%q,"ExpiresAt":30,"Budget":20}`, tc.effect, tc.scope)
				var got broker.Capability
				err := json.Unmarshal([]byte(wire), &got)
				assertGrantDecode(t, got, err, want, tc.valid)
				if tc.valid {
					encoded, err := json.Marshal(got)
					if err != nil || string(encoded) != wire {
						t.Fatalf("re-encode = %s, %v; want %s", encoded, err, wire)
					}
				}
			})
		})
	}
	t.Run("issuance", func(t *testing.T) {
		specs := []string{write + "=worktree:20", write + "=" + canonical + ":20"}
		if grants, err := parseGrants(specs); err == nil || !strings.Contains(err.Error(), "reserved scope cannot be issued") || grants != nil {
			t.Fatalf("parseGrants returned %v, %v; want reserved scope refusal and no grants", grants, err)
		}
	})
}

func assertGrantDecode(t *testing.T, got broker.Capability, err error, want broker.Capability, valid bool) {
	t.Helper()
	if !valid {
		if err == nil {
			t.Fatalf("decode accepted scope %q for %s; want refusal", want.Scope, want.Effect)
		}
		return
	}
	if err != nil || got != want {
		t.Fatalf("decode = %+v, %v; want exact grant %+v", got, err, want)
	}
}
