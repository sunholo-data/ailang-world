package connector

import (
	"context"
	"encoding/json"
	"errors"
	"slices"
	"strings"
	"testing"
)

func TestGHTriageConfigValidation(t *testing.T) {
	t.Run("valid pin_args config", func(t *testing.T) {
		cfg, err := ParseConfig([]byte(`{
			"schema": "world/connector/v1",
			"name": "github-triage",
			"transport": "gh-triage",
			"timeout_ms": 15000,
			"tools": {
				"label_issue": {
					"mode": "write",
					"description": "Add or remove priority:* and triage:* labels on an issue.",
					"pin_args": {"repo": "${episode.repo_owner}/${episode.repo_name}"}
				}
			}
		}`))
		if err != nil {
			t.Fatalf("ParseConfig valid pin_args: %v", err)
		}
		if cfg.Transport != TransportGHTriage {
			t.Fatalf("got transport %q, want %q", cfg.Transport, TransportGHTriage)
		}
	})

	t.Run("valid repo and allowed_repos config", func(t *testing.T) {
		cfg, err := ParseConfig([]byte(`{
			"schema": "world/connector/v1",
			"name": "github-triage",
			"transport": "gh-triage",
			"repo": "sunholo-data/ailang",
			"allowed_repos": ["sunholo-data/ailang", "sunholo-data/ailang-world"],
			"tools": {
				"label_issue": {
					"mode": "write"
				}
			}
		}`))
		if err != nil {
			t.Fatalf("ParseConfig valid repo/allowed_repos: %v", err)
		}
		if cfg.Repo != "sunholo-data/ailang" || len(cfg.AllowedRepos) != 2 {
			t.Fatalf("unexpected repo config: repo=%q allowed=%v", cfg.Repo, cfg.AllowedRepos)
		}
	})

	t.Run("rejects unknown tools", func(t *testing.T) {
		for _, tool := range []string{"close_issue", "merge_pr", "list_issues", "edit_issue"} {
			_, err := ParseConfig([]byte(`{
				"schema": "world/connector/v1",
				"name": "github-triage",
				"transport": "gh-triage",
				"tools": {
					"` + tool + `": {"mode": "write"}
				}
			}`))
			if err == nil || !strings.Contains(err.Error(), "only supports tool") {
				t.Fatalf("tool %q: expected unsupported tool refusal, got %v", tool, err)
			}
		}
	})

	t.Run("rejects non-write modes", func(t *testing.T) {
		for _, mode := range []string{ModeRead, ModeDraft} {
			_, err := ParseConfig([]byte(`{
				"schema": "world/connector/v1",
				"name": "github-triage",
				"transport": "gh-triage",
				"tools": {
					"label_issue": {"mode": "` + mode + `"}
				}
			}`))
			if err == nil || !strings.Contains(err.Error(), `must have mode "write"`) {
				t.Fatalf("mode %q: expected write-mode refusal, got %v", mode, err)
			}
		}
	})

	t.Run("rejects invalid repo or allowed_repos", func(t *testing.T) {
		cases := []struct {
			name string
			json string
		}{
			{
				name: "bad repo format",
				json: `{"schema":"world/connector/v1","name":"github-triage","transport":"gh-triage","repo":"not-a-repo","tools":{"label_issue":{"mode":"write"}}}`,
			},
			{
				name: "flag-like repo",
				json: `{"schema":"world/connector/v1","name":"github-triage","transport":"gh-triage","repo":"--flag/repo","tools":{"label_issue":{"mode":"write"}}}`,
			},
			{
				name: "repo not in allowed_repos",
				json: `{"schema":"world/connector/v1","name":"github-triage","transport":"gh-triage","repo":"sunholo-data/other","allowed_repos":["sunholo-data/ailang"],"tools":{"label_issue":{"mode":"write"}}}`,
			},
			{
				name: "repo on non-gh-triage transport",
				json: `{"schema":"world/connector/v1","name":"github-read","transport":"gh-read","repo":"sunholo-data/ailang","tools":{"list_issues":{"mode":"read"}}}`,
			},
		}
		for _, tc := range cases {
			if _, err := ParseConfig([]byte(tc.json)); err == nil {
				t.Errorf("%s: expected error, got nil", tc.name)
			}
		}
	})
}

func TestGHTriageHappyPathAndExactGHArgv(t *testing.T) {
	cfg, err := ParseConfig([]byte(`{
		"schema": "world/connector/v1",
		"name": "github-triage",
		"transport": "gh-triage",
		"tools": {
			"label_issue": {
				"mode": "write",
				"pin_args": {"repo": "${episode.repo_owner}/${episode.repo_name}"}
			}
		}
	}`))
	if err != nil {
		t.Fatal(err)
	}

	gw, err := NewGateway([]*Config{cfg}, []Grant{
		{Scope: "connector:github-triage:write", Budget: 3},
	})
	if err != nil {
		t.Fatal(err)
	}

	projected := gw.ProjectedTools()
	if len(projected) != 1 || projected[0].FullName != "connector:github-triage:label_issue" || projected[0].Mode != ModeWrite {
		t.Fatalf("unexpected projected tools: %+v", projected)
	}

	var gotArgs []string
	gw.SetGHRunner(func(_ context.Context, args []string) (string, error) {
		gotArgs = append([]string(nil), args...)
		return "https://github.com/sunholo-data/ailang/issues/42", nil
	})

	epCtx := EpisodeContext{EpisodeID: "ep-triage", RepoOwner: "sunholo-data", RepoName: "ailang"}
	rec, err := gw.Call(context.Background(), epCtx, "github-triage", "label_issue", map[string]any{
		"number":        42,
		"add_labels":    []any{"priority:P1"},
		"remove_labels": []any{"triage:needs-design"},
	})
	if err != nil {
		t.Fatalf("Call label_issue: %v", err)
	}

	wantArgs := []string{
		"issue", "edit", "42",
		"--repo", "sunholo-data/ailang",
		"--add-label", "priority:P1",
		"--remove-label", "triage:needs-design",
	}
	if !slices.Equal(gotArgs, wantArgs) {
		t.Fatalf("gh argv = %q, want %q", gotArgs, wantArgs)
	}
	if rec.Truth != TruthClaimed {
		t.Fatalf("got Truth=%q, want %q", rec.Truth, TruthClaimed)
	}

	var resp ghTriageLabelResult
	if err := json.Unmarshal([]byte(rec.Response), &resp); err != nil {
		t.Fatalf("unmarshal response %q: %v", rec.Response, err)
	}
	if !resp.OK || resp.Repo != "sunholo-data/ailang" || resp.Number != 42 ||
		!slices.Equal(resp.Added, []string{"priority:P1"}) ||
		!slices.Equal(resp.Removed, []string{"triage:needs-design"}) {
		t.Fatalf("unexpected structured response: %+v", resp)
	}

	// Add-only call should serialize removed as empty JSON array [], not null.
	gotArgs = nil
	rec2, err := gw.Call(context.Background(), epCtx, "github-triage", "label_issue", map[string]any{
		"number":     float64(7),
		"add_labels": []string{"priority:P0", "triage:ready"},
	})
	if err != nil {
		t.Fatalf("Call add-only: %v", err)
	}
	wantArgs2 := []string{
		"issue", "edit", "7",
		"--repo", "sunholo-data/ailang",
		"--add-label", "priority:P0",
		"--add-label", "triage:ready",
	}
	if !slices.Equal(gotArgs, wantArgs2) {
		t.Fatalf("add-only gh argv = %q, want %q", gotArgs, wantArgs2)
	}
	if !strings.Contains(rec2.Response, `"removed":[]`) {
		t.Fatalf("expected empty removed array in %s", rec2.Response)
	}
}

func TestGHTriageScopeEnforcement(t *testing.T) {
	cfg, err := ParseConfig([]byte(`{
		"schema": "world/connector/v1",
		"name": "github-triage",
		"transport": "gh-triage",
		"repo": "sunholo-data/ailang",
		"tools": {
			"label_issue": {"mode": "write"}
		}
	}`))
	if err != nil {
		t.Fatal(err)
	}

	epCtx := EpisodeContext{EpisodeID: "ep-scope", RepoOwner: "sunholo-data", RepoName: "ailang"}
	validArgs := map[string]any{"number": 10, "add_labels": []string{"priority:P2"}}

	t.Run("github-read:read does NOT grant github-triage:write", func(t *testing.T) {
		gw, err := NewGateway([]*Config{cfg}, []Grant{
			{Scope: "connector:github-read:read", Budget: 10},
		})
		if err != nil {
			t.Fatal(err)
		}
		called := false
		gw.SetGHRunner(func(context.Context, []string) (string, error) {
			called = true
			return "", nil
		})
		if got := gw.ProjectedTools(); len(got) != 0 {
			t.Fatalf("expected 0 projected tools under github-read:read, got %+v", got)
		}
		if _, err := gw.Call(context.Background(), epCtx, "github-triage", "label_issue", validArgs); err == nil {
			t.Fatal("expected scope refusal under github-read:read")
		}
		if called {
			t.Fatal("GHRunner must not be called when ungranted")
		}
	})

	t.Run("github-triage:read does NOT grant write tool", func(t *testing.T) {
		gw, err := NewGateway([]*Config{cfg}, []Grant{
			{Scope: "connector:github-triage:read", Budget: 10},
		})
		if err != nil {
			t.Fatal(err)
		}
		called := false
		gw.SetGHRunner(func(context.Context, []string) (string, error) {
			called = true
			return "", nil
		})
		if got := gw.ProjectedTools(); len(got) != 0 {
			t.Fatalf("expected 0 projected tools under github-triage:read, got %+v", got)
		}
		if _, err := gw.Call(context.Background(), epCtx, "github-triage", "label_issue", validArgs); err == nil {
			t.Fatal("expected scope refusal under github-triage:read")
		}
		if called {
			t.Fatal("GHRunner must not be called when only read scope is granted")
		}
	})

	t.Run("github-triage:write grants and debits budget", func(t *testing.T) {
		gw, err := NewGateway([]*Config{cfg}, []Grant{
			{Scope: "connector:github-triage:write", Budget: 1},
		})
		if err != nil {
			t.Fatal(err)
		}
		gw.SetGHRunner(func(context.Context, []string) (string, error) {
			return "", nil
		})
		if _, err := gw.Call(context.Background(), epCtx, "github-triage", "label_issue", validArgs); err != nil {
			t.Fatalf("first call failed: %v", err)
		}
		if _, err := gw.Call(context.Background(), epCtx, "github-triage", "label_issue", validArgs); !errors.Is(err, ErrBudgetExhausted) {
			t.Fatalf("second call: want ErrBudgetExhausted, got %v", err)
		}
	})
}

func TestGHTriageFailClosedRefusals(t *testing.T) {
	cfg, err := ParseConfig([]byte(`{
		"schema": "world/connector/v1",
		"name": "github-triage",
		"transport": "gh-triage",
		"repo": "sunholo-data/ailang",
		"allowed_repos": ["sunholo-data/ailang"],
		"tools": {
			"label_issue": {"mode": "write"}
		}
	}`))
	if err != nil {
		t.Fatal(err)
	}

	gw, err := NewGateway([]*Config{cfg}, []Grant{
		{Scope: "connector:github-triage:write", Budget: 100},
	})
	if err != nil {
		t.Fatal(err)
	}

	called := false
	gw.SetGHRunner(func(_ context.Context, args []string) (string, error) {
		called = true
		return "", nil
	})
	epCtx := EpisodeContext{EpisodeID: "ep-refuse", RepoOwner: "sunholo-data", RepoName: "ailang"}

	t.Run("disallowed labels refused without calling gh", func(t *testing.T) {
		badLabels := []string{
			"approved",
			"automerge",
			"--body=hack",
			"bug",
			"priority:P4",
			"priority:p1",
			"triage:",
			"triage:-leading-dash",
			"triage:Uppercase",
			"triage:has space",
			"triage:a_b",
			"triage:" + strings.Repeat("a", 32), // 32 chars > max 31
			"priority:P1\n--close",
			"",
			"-priority:P1",
		}
		for _, bad := range badLabels {
			called = false
			if _, err := gw.Call(context.Background(), epCtx, "github-triage", "label_issue", map[string]any{
				"number":     12,
				"add_labels": []string{bad},
			}); err == nil {
				t.Errorf("add_labels %q: expected refusal, got nil", bad)
			}
			if called {
				t.Fatalf("add_labels %q: GHRunner was called on refused label!", bad)
			}

			called = false
			if _, err := gw.Call(context.Background(), epCtx, "github-triage", "label_issue", map[string]any{
				"number":        12,
				"remove_labels": []string{bad},
			}); err == nil {
				t.Errorf("remove_labels %q: expected refusal, got nil", bad)
			}
			if called {
				t.Fatalf("remove_labels %q: GHRunner was called on refused label!", bad)
			}
		}
	})

	t.Run("invalid issue numbers refused without calling gh", func(t *testing.T) {
		cases := []map[string]any{
			{"add_labels": []string{"priority:P1"}},
			{"number": 0, "add_labels": []string{"priority:P1"}},
			{"number": -1, "add_labels": []string{"priority:P1"}},
			{"number": 1.5, "add_labels": []string{"priority:P1"}},
			{"number": "42", "add_labels": []string{"priority:P1"}},
		}
		for i, args := range cases {
			called = false
			if _, err := gw.Call(context.Background(), epCtx, "github-triage", "label_issue", args); err == nil {
				t.Errorf("case %d (%v): expected refusal, got nil", i, args)
			}
			if called {
				t.Fatalf("case %d: GHRunner was called on invalid issue number!", i)
			}
		}
	})

	t.Run("repo outside allowed_repos refused without calling gh", func(t *testing.T) {
		for _, badRepo := range []string{"sunholo-data/other-repo", "evil/repo", "--repo=evil/repo", "invalid"} {
			called = false
			if _, err := gw.Call(context.Background(), epCtx, "github-triage", "label_issue", map[string]any{
				"number":     12,
				"repo":       badRepo,
				"add_labels": []string{"priority:P3"},
			}); err == nil {
				t.Errorf("repo %q: expected refusal, got nil", badRepo)
			}
			if called {
				t.Fatalf("repo %q: GHRunner was called on disallowed repo!", badRepo)
			}
		}
	})

	t.Run("empty add_labels and remove_labels refused without calling gh", func(t *testing.T) {
		cases := []map[string]any{
			{"number": 12},
			{"number": 12, "add_labels": []string{}, "remove_labels": []string{}},
		}
		for i, args := range cases {
			called = false
			if _, err := gw.Call(context.Background(), epCtx, "github-triage", "label_issue", args); err == nil {
				t.Errorf("empty labels case %d: expected refusal, got nil", i)
			}
			if called {
				t.Fatalf("empty labels case %d: GHRunner was called!", i)
			}
		}
	})

	t.Run("more than 4 labels refused without calling gh", func(t *testing.T) {
		called = false
		if _, err := gw.Call(context.Background(), epCtx, "github-triage", "label_issue", map[string]any{
			"number":     12,
			"add_labels": []string{"priority:P0", "priority:P1", "priority:P2", "priority:P3", "triage:ready"},
		}); err == nil {
			t.Fatal("expected max-4 labels refusal, got nil")
		}
		if called {
			t.Fatal("GHRunner was called when exceeding max labels!")
		}
	})

	t.Run("unexpected argument keys refused without calling gh", func(t *testing.T) {
		called = false
		if _, err := gw.Call(context.Background(), epCtx, "github-triage", "label_issue", map[string]any{
			"number":     12,
			"add_labels": []string{"priority:P1"},
			"body":       "attempted overwrite",
		}); err == nil {
			t.Fatal("expected unsupported argument refusal, got nil")
		}
		if called {
			t.Fatal("GHRunner was called on unsupported argument!")
		}
	})
}

func TestGHTriagePinArgsOwnerAndRepo(t *testing.T) {
	cfg, err := ParseConfig([]byte(`{
		"schema": "world/connector/v1",
		"name": "github-triage",
		"transport": "gh-triage",
		"tools": {
			"label_issue": {
				"mode": "write",
				"pin_args": {"owner": "${episode.repo_owner}", "repo": "${episode.repo_name}"}
			}
		}
	}`))
	if err != nil {
		t.Fatal(err)
	}
	gw, err := NewGateway([]*Config{cfg}, []Grant{
		{Scope: "connector:github-triage:write", Budget: 5},
	})
	if err != nil {
		t.Fatal(err)
	}
	var gotArgs []string
	gw.SetGHRunner(func(_ context.Context, args []string) (string, error) {
		gotArgs = append([]string(nil), args...)
		return "", nil
	})
	epCtx := EpisodeContext{EpisodeID: "ep-pin", RepoOwner: "sunholo-data", RepoName: "ailang"}
	if _, err := gw.Call(context.Background(), epCtx, "github-triage", "label_issue", map[string]any{
		"number":     99,
		"add_labels": []string{"triage:stale"},
	}); err != nil {
		t.Fatalf("Call with owner+repo pin_args: %v", err)
	}
	wantArgs := []string{"issue", "edit", "99", "--repo", "sunholo-data/ailang", "--add-label", "triage:stale"}
	if !slices.Equal(gotArgs, wantArgs) {
		t.Fatalf("gh argv = %q, want %q", gotArgs, wantArgs)
	}

	// Conflicting repo arg must be refused by pin_args.
	if _, err := gw.Call(context.Background(), epCtx, "github-triage", "label_issue", map[string]any{
		"number":     99,
		"repo":       "other-repo",
		"add_labels": []string{"triage:stale"},
	}); err == nil {
		t.Fatal("expected pin mismatch refusal on conflicting repo")
	}
}
