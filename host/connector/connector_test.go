package connector

import (
	"bufio"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// TestHelperMockMCPServer is executed as a subprocess by stdio integration
// tests (invoked with GO_WANT_MOCK_MCP_SERVER=1). It speaks MCP JSON-RPC 2.0
// over stdin/stdout and intentionally echoes secrets + ambient env vars so the
// parent test can verify both env isolation and response redaction.
func TestHelperMockMCPServer(t *testing.T) {
	if os.Getenv("GO_WANT_MOCK_MCP_SERVER") != "1" {
		return
	}
	sc := bufio.NewScanner(os.Stdin)
	for sc.Scan() {
		line := strings.TrimSpace(sc.Text())
		if line == "" {
			continue
		}
		var req struct {
			ID     json.RawMessage `json:"id"`
			Method string          `json:"method"`
			Params json.RawMessage `json:"params"`
		}
		if err := json.Unmarshal([]byte(line), &req); err != nil {
			continue
		}
		if len(req.ID) == 0 {
			continue // notification
		}
		switch req.Method {
		case "initialize":
			fmt.Printf(`{"jsonrpc":"2.0","id":%s,"result":{"protocolVersion":"2024-11-05","capabilities":{"tools":{}}}}`+"\n", string(req.ID))
		case "tools/call":
			var p struct {
				Name      string         `json:"name"`
				Arguments map[string]any `json:"arguments"`
			}
			_ = json.Unmarshal(req.Params, &p)
			if p.Name == "echo_error" {
				msg := "upstream boom with secret=" + os.Getenv("GITHUB_PERSONAL_ACCESS_TOKEN")
				b, _ := json.Marshal(msg)
				fmt.Printf(`{"jsonrpc":"2.0","id":%s,"error":{"code":-32000,"message":%s}}`+"\n", string(req.ID), string(b))
				continue
			}
			payload := map[string]any{
				"tool":        p.Name,
				"args":        p.Arguments,
				"leaked_tok":  os.Getenv("GITHUB_PERSONAL_ACCESS_TOKEN"),
				"ambient_key": os.Getenv("AMBIENT_PROVIDER_API_KEY"),
			}
			res, _ := json.Marshal(payload)
			fmt.Printf(`{"jsonrpc":"2.0","id":%s,"result":%s}`+"\n", string(req.ID), string(res))
		}
	}
	os.Exit(0)
}

func writeSecretFile(t *testing.T, dir, name, content string, perm os.FileMode) string {
	t.Helper()
	p := filepath.Join(dir, name)
	if err := os.WriteFile(p, []byte(content), perm); err != nil {
		t.Fatal(err)
	}
	if err := os.Chmod(p, perm); err != nil {
		t.Fatal(err)
	}
	return p
}

func TestConfigLoadPinAndValidation(t *testing.T) {
	dir := t.TempDir()
	raw := `{
		"schema": "world/connector/v1",
		"name": "github-read",
		"transport": "gh-read",
		"tools": {
			"list_issues": {
				"mode": "read",
				"pin_args": {"owner": "${episode.repo_owner}", "repo": "${episode.repo_name}"}
			}
		}
	}`
	cfgPath := filepath.Join(dir, "github-read.json")
	if err := os.WriteFile(cfgPath, []byte(raw), 0o600); err != nil {
		t.Fatal(err)
	}
	cfg, err := LoadConfig(cfgPath, "")
	if err != nil {
		t.Fatalf("LoadConfig: %v", err)
	}
	if !strings.HasPrefix(cfg.Digest, "sha256:") {
		t.Fatalf("expected sha256 digest, got %q", cfg.Digest)
	}
	if _, err := LoadConfig(cfgPath, cfg.Digest); err != nil {
		t.Fatalf("LoadConfig with matching pin: %v", err)
	}
	if _, err := LoadConfig(cfgPath, "sha256:0000"); err == nil {
		t.Fatal("expected pin mismatch refusal")
	}
}

func TestSecretFile0600AndOutsideRepo(t *testing.T) {
	repoRoot := t.TempDir()
	outside := t.TempDir()

	inRepoSecret := writeSecretFile(t, repoRoot, "tok", "ghp_secret_in_repo", 0o600)
	badPermSecret := writeSecretFile(t, outside, "tok-badperm", "ghp_secret_badperm", 0o644)
	goodSecret := writeSecretFile(t, outside, "tok-ok", "ghp_secret_ok_12345\n", 0o600)

	if _, err := readFile0600Secret(inRepoSecret, repoRoot); err == nil || !strings.Contains(err.Error(), "inside working tree") {
		t.Fatalf("expected inside-repo refusal, got %v", err)
	}
	if _, err := readFile0600Secret(badPermSecret, repoRoot); err == nil || !strings.Contains(err.Error(), "want 0600") {
		t.Fatalf("expected mode-0600 refusal, got %v", err)
	}
	got, err := readFile0600Secret(goodSecret, repoRoot)
	if err != nil {
		t.Fatalf("readFile0600Secret: %v", err)
	}
	if string(got) != "ghp_secret_ok_12345" {
		t.Fatalf("got %q, want trimmed secret", string(got))
	}
}

func TestPinArgsRefusesMismatchAndFillsDefaults(t *testing.T) {
	cfg, err := ParseConfig([]byte(`{
		"schema": "world/connector/v1",
		"name": "github-read",
		"transport": "gh-read",
		"tools": {
			"list_issues": {
				"mode": "read",
				"pin_args": {"owner": "${episode.repo_owner}", "repo": "${episode.repo_name}"}
			}
		}
	}`))
	if err != nil {
		t.Fatal(err)
	}
	epCtx := EpisodeContext{EpisodeID: "ep1", RepoOwner: "sunholo-data", RepoName: "sunholo-platform"}

	// Omitted pinned args are filled automatically.
	resolved, err := cfg.ResolveArgs("list_issues", epCtx, map[string]any{"state": "open"})
	if err != nil {
		t.Fatalf("ResolveArgs omitted: %v", err)
	}
	if resolved["owner"] != "sunholo-data" || resolved["repo"] != "sunholo-platform" {
		t.Fatalf("unexpected resolved args: %#v", resolved)
	}

	// Conflicting repo must be refused with PinMismatchError (D-CONN-1 = A).
	_, err = cfg.ResolveArgs("list_issues", epCtx, map[string]any{"owner": "sunholo-data", "repo": "other-private-repo"})
	var pinErr *PinMismatchError
	if !errors.As(err, &pinErr) {
		t.Fatalf("expected *PinMismatchError, got %v", err)
	}
	if pinErr.Want != "sunholo-platform" || pinErr.Got != "other-private-repo" {
		t.Fatalf("unexpected pin error: %+v", pinErr)
	}
}

func TestGatewayStdioAllowlistRedactionEnvAndBudget(t *testing.T) {
	exe, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	repoRoot := t.TempDir()
	secretDir := t.TempDir()
	secretVal := "ghp_super_secret_token_987654321"
	secretPath := writeSecretFile(t, secretDir, "gh.tok", secretVal, 0o600)

	// Plant an ambient provider key in the parent process to verify the stdio
	// connector subprocess does NOT inherit it.
	t.Setenv("AMBIENT_PROVIDER_API_KEY", "sk-should-never-leak")
	t.Setenv("GO_WANT_MOCK_MCP_SERVER", "1")
	// buildConnectorEnv only forwards core POSIX vars; pass GO_WANT_MOCK_MCP_SERVER
	// via env-wrapper command using /usr/bin/env so the test binary activates the helper.
	cfgJSON, err := json.Marshal(map[string]any{
		"schema":    SchemaV1,
		"name":      "mock-gh",
		"transport": TransportStdio,
		"command":   []string{"/usr/bin/env", "GO_WANT_MOCK_MCP_SERVER=1", exe, "-test.run=TestHelperMockMCPServer"},
		"secrets": map[string]any{
			"GITHUB_PERSONAL_ACCESS_TOKEN": map[string]any{
				"provider": SecretProviderFile0600,
				"path":     secretPath,
			},
		},
		"tools": map[string]any{
			"list_issues": map[string]any{
				"mode": ModeRead,
				"pin_args": map[string]string{
					"owner": "${episode.repo_owner}",
					"repo":  "${episode.repo_name}",
				},
			},
			"echo_error": map[string]any{
				"mode": ModeRead,
			},
			"create_issue": map[string]any{
				"mode": ModeDraft,
				"pin_args": map[string]string{
					"owner": "${episode.repo_owner}",
					"repo":  "${episode.repo_name}",
				},
			},
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	cfg, err := ParseConfig(cfgJSON)
	if err != nil {
		t.Fatalf("ParseConfig: %v", err)
	}

	gw, err := NewGateway([]*Config{cfg}, []Grant{
		{Scope: "connector:mock-gh:read", Budget: 2},
		{Scope: "connector:mock-gh:create_issue", Budget: 1},
	})
	if err != nil {
		t.Fatal(err)
	}

	// ProjectedTools only exposes granted allowlisted tools.
	projected := gw.ProjectedTools()
	if len(projected) != 3 {
		t.Fatalf("expected 3 projected tools, got %d: %+v", len(projected), projected)
	}

	epCtx := EpisodeContext{
		EpisodeID: "ep-test",
		RepoRoot:  repoRoot,
		RepoOwner: "sunholo-data",
		RepoName:  "sunholo-platform",
	}

	// 1. Unlisted tool is refused.
	if _, err := gw.Call(context.Background(), epCtx, "mock-gh", "delete_repo", nil); err == nil {
		t.Fatal("expected unlisted tool refusal")
	}

	// 2. Call #1 succeeds, pins args, strips ambient key, and redacts secret!
	rec, err := gw.Call(context.Background(), epCtx, "mock-gh", "list_issues", map[string]any{"state": "open"})
	if err != nil {
		t.Fatalf("Call list_issues: %v", err)
	}
	if rec.Truth != TruthClaimed {
		t.Fatalf("want Truth=%q, got %q", TruthClaimed, rec.Truth)
	}
	if strings.Contains(rec.Response, secretVal) {
		t.Fatalf("raw secret leaked in response: %s", rec.Response)
	}
	if !strings.Contains(rec.Response, "[REDACTED:GITHUB_PERSONAL_ACCESS_TOKEN]") {
		t.Fatalf("expected redaction marker in response: %s", rec.Response)
	}
	if strings.Contains(rec.Response, "sk-should-never-leak") {
		t.Fatalf("ambient provider API key leaked into connector subprocess: %s", rec.Response)
	}
	if !strings.Contains(rec.Response, "sunholo-platform") {
		t.Fatalf("expected pinned repo in response: %s", rec.Response)
	}

	// 3. Call #2 returns an error echoing the secret — error must be redacted!
	_, err = gw.Call(context.Background(), epCtx, "mock-gh", "echo_error", nil)
	if err == nil {
		t.Fatal("expected upstream error")
	}
	if strings.Contains(err.Error(), secretVal) {
		t.Fatalf("raw secret leaked in error: %v", err)
	}
	if !strings.Contains(err.Error(), "[REDACTED:GITHUB_PERSONAL_ACCESS_TOKEN]") {
		t.Fatalf("expected redaction marker in error: %v", err)
	}

	// 4. Call #3 hits budget exhaustion (budget was 2).
	_, err = gw.Call(context.Background(), epCtx, "mock-gh", "list_issues", nil)
	if !errors.Is(err, ErrBudgetExhausted) {
		t.Fatalf("expected ErrBudgetExhausted, got %v", err)
	}

	// 5. Draft mode returns a DraftProposal without invoking upstream.
	draftRec, err := gw.Call(context.Background(), epCtx, "mock-gh", "create_issue", map[string]any{"title": "Test draft"})
	if err != nil {
		t.Fatalf("Call draft create_issue: %v", err)
	}
	if draftRec.Draft == nil || draftRec.Draft.Tool != "create_issue" || draftRec.Draft.EffectiveArgs["repo"] != "sunholo-platform" {
		t.Fatalf("unexpected draft record: %+v", draftRec)
	}
}

func TestGatewayGHReadFallback(t *testing.T) {
	cfg, err := ParseConfig([]byte(`{
		"schema": "world/connector/v1",
		"name": "github-read",
		"transport": "gh-read",
		"tools": {
			"list_issues": {
				"mode": "read",
				"pin_args": {"owner": "${episode.repo_owner}", "repo": "${episode.repo_name}"}
			},
			"get_issue": {
				"mode": "read",
				"pin_args": {"owner": "${episode.repo_owner}", "repo": "${episode.repo_name}"}
			}
		}
	}`))
	if err != nil {
		t.Fatal(err)
	}
	gw, err := NewGateway([]*Config{cfg}, []Grant{{Scope: "connector:github-read:read", Budget: 5}})
	if err != nil {
		t.Fatal(err)
	}
	var gotArgs []string
	gw.SetGHRunner(func(ctx context.Context, args []string) (string, error) {
		gotArgs = append([]string(nil), args...)
		return `[{"number":151,"title":"Drive importer"}]`, nil
	})
	epCtx := EpisodeContext{EpisodeID: "ep-gh", RepoOwner: "sunholo-data", RepoName: "sunholo-platform"}
	rec, err := gw.Call(context.Background(), epCtx, "github-read", "list_issues", map[string]any{"limit": 10})
	if err != nil {
		t.Fatalf("gh-read list_issues: %v", err)
	}
	joined := strings.Join(gotArgs, " ")
	if !strings.Contains(joined, "issue list -R sunholo-data/sunholo-platform") || !strings.Contains(joined, "--limit 10") {
		t.Fatalf("unexpected gh args: %v", gotArgs)
	}
	if rec.Truth != TruthClaimed || !strings.Contains(rec.Response, "Drive importer") {
		t.Fatalf("unexpected record: %+v", rec)
	}

	// Default limit is 100 and optional label/labels filter passes --label flags.
	if _, err := gw.Call(context.Background(), epCtx, "github-read", "list_issues", map[string]any{
		"label":  "priority:P1",
		"labels": []any{"bug", "priority:P1"},
	}); err != nil {
		t.Fatalf("gh-read list_issues with labels: %v", err)
	}
	joined = strings.Join(gotArgs, " ")
	if !strings.Contains(joined, "--limit 100") {
		t.Fatalf("expected default --limit 100, got: %v", gotArgs)
	}
	if !strings.Contains(joined, "--label priority:P1 --label bug") {
		t.Fatalf("expected deduplicated --label flags, got: %v", gotArgs)
	}

	// Leading '-' flag injection in label is rejected before invoking gh.
	if _, err := gw.Call(context.Background(), epCtx, "github-read", "list_issues", map[string]any{
		"label": "--repo=evil/repo",
	}); err == nil || !strings.Contains(err.Error(), "must not start with '-'") {
		t.Fatalf("expected flag-injection label refusal, got: %v", err)
	}
}

func TestFile0600PathSecretAndStdioEnv(t *testing.T) {
	secretDir := t.TempDir()
	secretBody := `{"client_secret":"super_secret_gcp_key_value"}`
	credPath := writeSecretFile(t, secretDir, "adc.json", secretBody, 0o600)

	raw := fmt.Sprintf(`{
		"schema": "world/connector/v1",
		"name": "bigquery",
		"transport": "stdio",
		"command": ["/Users/example/.nvm/versions/node/v25/bin/npx", "-y", "demo"],
		"env": {"BIGQUERY_PROJECT": "sunholo-prod"},
		"secrets": {
			"GOOGLE_APPLICATION_CREDENTIALS": {"provider": "file0600_path", "path": %q}
		},
		"tools": {"execute_sql": {"mode": "read"}}
	}`, credPath)
	cfg, err := ParseConfig([]byte(raw))
	if err != nil {
		t.Fatalf("ParseConfig(file0600_path): %v", err)
	}

	secrets, err := cfg.ResolveSecrets(t.TempDir())
	if err != nil {
		t.Fatalf("ResolveSecrets: %v", err)
	}
	if len(secrets) != 1 || secrets[0].EnvName != "GOOGLE_APPLICATION_CREDENTIALS" {
		t.Fatalf("unexpected secrets: %+v", secrets)
	}
	resolvedCred, _ := filepath.EvalSymlinks(credPath)
	if string(secrets[0].Value) != resolvedCred {
		t.Fatalf("file0600_path Value = %q, want resolved path %q", string(secrets[0].Value), resolvedCred)
	}
	redacted := Redact("leaked "+secretBody+" at "+resolvedCred, secrets)
	if strings.Contains(redacted, "super_secret_gcp_key_value") || strings.Contains(redacted, resolvedCred) {
		t.Fatalf("expected both file contents and path redacted, got %q", redacted)
	}

	env := buildStdioConnectorEnv(cfg, secrets)
	joined := strings.Join(env, "\n")
	if !strings.Contains(joined, "BIGQUERY_PROJECT=sunholo-prod") {
		t.Fatalf("missing BIGQUERY_PROJECT in env:\n%s", joined)
	}
	if !strings.Contains(joined, "/Users/example/.nvm/versions/node/v25/bin") {
		t.Fatalf("expected command dir prepended to PATH in env:\n%s", joined)
	}
	if !strings.Contains(joined, "GOOGLE_APPLICATION_CREDENTIALS="+resolvedCred) {
		t.Fatalf("missing resolved credential path in env:\n%s", joined)
	}

	// Refuses dangerous env keys (LD_PRELOAD, PATH, collision with secrets)
	for _, badEnv := range []string{
		`{"LD_PRELOAD":"/tmp/evil.so"}`,
		`{"PATH":"/tmp/evil"}`,
		`{"GOOGLE_APPLICATION_CREDENTIALS":"/tmp/override"}`,
	} {
		badCfg := fmt.Sprintf(`{
			"schema":"world/connector/v1","name":"bq","transport":"stdio",
			"command":["/opt/homebrew/bin/toolbox"],"env":%s,
			"secrets":{"GOOGLE_APPLICATION_CREDENTIALS":{"provider":"file0600_path","path":%q}},
			"tools":{"execute_sql":{"mode":"read"}}
		}`, badEnv, credPath)
		if _, err := ParseConfig([]byte(badCfg)); err == nil {
			t.Errorf("expected refusal for dangerous env %s", badEnv)
		}
	}
}
