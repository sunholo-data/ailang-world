package connector

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/sunholo-data/ailang-world/host/ailworker"
)

func jsonResponse(status int, body string) *http.Response {
	return &http.Response{
		StatusCode: status,
		Header:     http.Header{"Content-Type": []string{"application/json"}},
		Body:       io.NopCloser(strings.NewReader(body)),
	}
}

// Regression (Item 1): Sentry requires Authorization: Sentry-Bearer <token>
// (Bearer is reserved for OAuth and returns 401 invalid_token). Token redaction
// must work under Sentry-Bearer in both success payloads and HTTP error bodies.
func TestHTTPConnectorSentryBearerHeaderAndRedaction(t *testing.T) {
	const liveToken = "sntrys_live_token_regression_9911"
	cfg := &Config{
		Schema:    SchemaV1,
		Name:      "sentry",
		Transport: TransportHTTP,
		URL:       "https://mcp.sentry.dev/mcp",
		Headers: map[string]string{
			"Authorization": "Sentry-Bearer ${secret.SENTRY_AUTH_TOKEN}",
		},
		TimeoutMS: 5000,
		Tools: map[string]ToolSpec{
			"search_issues": {Mode: ModeRead},
		},
	}
	secrets := []ResolvedSecret{{EnvName: "SENTRY_AUTH_TOKEN", Value: []byte(liveToken)}}

	var seenAuth string
	rt := roundTripFunc(func(req *http.Request) (*http.Response, error) {
		seenAuth = req.Header.Get("Authorization")
		if !strings.HasPrefix(seenAuth, "Sentry-Bearer ") {
			return jsonResponse(http.StatusUnauthorized, `{"error":"invalid_token","got":"`+seenAuth+`"}`), nil
		}
		return jsonResponse(http.StatusOK, `{"jsonrpc":"2.0","id":1,"result":{"content":[{"type":"text","text":"ok echo `+seenAuth+`"}]}}`), nil
	})

	out, err := callHTTPMCP(context.Background(), cfg, rt, "search_issues", map[string]any{
		"organizationSlug": "sunholo",
		"query":            "level:error is:unresolved",
		"limit":            10,
	}, secrets)
	if err != nil {
		t.Fatalf("callHTTPMCP with Sentry-Bearer failed: %v", err)
	}
	if seenAuth != "Sentry-Bearer "+liveToken {
		t.Fatalf("Authorization header = %q, want %q", seenAuth, "Sentry-Bearer "+liveToken)
	}
	if strings.Contains(out, liveToken) {
		t.Fatalf("Sentry token leaked in output: %q", out)
	}
	if !strings.Contains(out, "Sentry-Bearer [REDACTED:SENTRY_AUTH_TOKEN]") {
		t.Fatalf("expected redacted Sentry-Bearer scheme in output, got %q", out)
	}

	// Verify 401 error body also redacts the token.
	rt401 := roundTripFunc(func(req *http.Request) (*http.Response, error) {
		return jsonResponse(http.StatusUnauthorized, `{"error":"invalid_token","header":"`+req.Header.Get("Authorization")+`"}`), nil
	})
	_, err = callHTTPMCP(context.Background(), cfg, rt401, "search_issues", map[string]any{}, secrets)
	if err == nil {
		t.Fatal("expected HTTP 401 error")
	}
	if strings.Contains(err.Error(), liveToken) {
		t.Fatalf("Sentry token leaked in 401 error: %v", err)
	}
	if !strings.Contains(err.Error(), "[REDACTED:SENTRY_AUTH_TOKEN]") {
		t.Fatalf("expected [REDACTED:SENTRY_AUTH_TOKEN] in 401 error, got %v", err)
	}
}

// Regression (Item 4): MCP tools/call results carrying `"isError": true` MUST
// fail across HTTP, one-shot stdio, and session-scoped stdio alike, with the
// upstream error message redacted and bounded.
func TestMCPResultIsErrorAcrossHTTPStdioAndSession(t *testing.T) {
	const secretVal = "super_secret_bq_cred_4242"
	secrets := []ResolvedSecret{{EnvName: "GOOGLE_APPLICATION_CREDENTIALS", Value: []byte(secretVal)}}
	longSuffix := strings.Repeat("x", 900)

	// 1. HTTP transport
	httpCfg := &Config{
		Schema:    SchemaV1,
		Name:      "sentry",
		Transport: TransportHTTP,
		URL:       "https://mcp.sentry.dev/mcp",
		TimeoutMS: 5000,
		Tools:     map[string]ToolSpec{"search_issues": {Mode: ModeRead}},
	}
	httpRT := roundTripFunc(func(req *http.Request) (*http.Response, error) {
		return jsonResponse(http.StatusOK, `{"jsonrpc":"2.0","id":1,"result":{"isError":true,"content":[{"type":"text","text":"ProjectId must be non-empty token=`+secretVal+` `+longSuffix+`"}]}}`), nil
	})
	_, err := callHTTPMCP(context.Background(), httpCfg, httpRT, "search_issues", map[string]any{}, secrets)
	var mcpErr *MCPToolError
	if !errors.As(err, &mcpErr) {
		t.Fatalf("HTTP isError:true expected *MCPToolError, got %v", err)
	}
	if !strings.Contains(mcpErr.Message, "ProjectId must be non-empty") {
		t.Fatalf("missing upstream message: %q", mcpErr.Message)
	}
	if strings.Contains(mcpErr.Message, secretVal) || !strings.Contains(mcpErr.Message, "[REDACTED:GOOGLE_APPLICATION_CREDENTIALS]") {
		t.Fatalf("HTTP isError message did not redact secret: %q", mcpErr.Message)
	}
	if len(mcpErr.Message) > maxMCPErrorMessageBytes+4 {
		t.Fatalf("HTTP isError message not bounded: len=%d", len(mcpErr.Message))
	}

	// 2. Stdio transport (one-shot & session-scoped)
	dir := t.TempDir()
	fakeMCP := filepath.Join(dir, "fake-mcp.sh")
	script := `#!/bin/sh
while IFS= read -r line; do
  case "$line" in
    *'"initialize"'*)
      printf '{"jsonrpc":"2.0","id":1,"result":{"protocolVersion":"2024-11-05","capabilities":{},"serverInfo":{"name":"fake"}}}\n'
      ;;
    *'"tools/call"'*)
      printf '{"jsonrpc":"2.0","id":2,"result":{"isError":true,"content":[{"type":"text","text":"ProjectId must be non-empty secret=%s"}]}}\n' "` + secretVal + `"
      ;;
  esac
done
`
	if err := os.WriteFile(fakeMCP, []byte(script), 0o700); err != nil {
		t.Fatal(err)
	}

	stdioCfg := &Config{
		Schema:    SchemaV1,
		Name:      "bigquery",
		Transport: TransportStdio,
		Command:   []string{fakeMCP},
		TimeoutMS: 5000,
		Tools:     map[string]ToolSpec{"execute_sql": {Mode: ModeRead}},
	}
	_, _, err = callStdioMCP(context.Background(), stdioCfg, "execute_sql", map[string]any{"sql": "SELECT 1"}, secrets)
	mcpErr = nil
	if !errors.As(err, &mcpErr) {
		t.Fatalf("stdio isError:true expected *MCPToolError, got %v", err)
	}
	if !strings.Contains(mcpErr.Message, "ProjectId must be non-empty") {
		t.Fatalf("stdio missing upstream message: %q", mcpErr.Message)
	}
	if strings.Contains(mcpErr.Message, secretVal) || !strings.Contains(mcpErr.Message, "[REDACTED:GOOGLE_APPLICATION_CREDENTIALS]") {
		t.Fatalf("stdio isError message did not redact secret: %q", mcpErr.Message)
	}

	// 3. Session-scoped stdio transport
	pool := newStdioSessionPool()
	defer func() { _ = pool.Close() }()
	_, _, err = pool.Call(context.Background(), stdioCfg, "execute_sql", map[string]any{"sql": "SELECT 1"}, secrets)
	mcpErr = nil
	if !errors.As(err, &mcpErr) {
		t.Fatalf("session-scoped stdio isError:true expected *MCPToolError, got %v", err)
	}
	if strings.Contains(mcpErr.Message, secretVal) {
		t.Fatalf("session-scoped stdio isError leaked secret: %q", mcpErr.Message)
	}
}

// Regression (Item 5): ListTools parses schemas over HTTP and stdio and cleanly
// distinguishes "unreachable" from "unauthenticated" while redacting secrets.
func TestListToolsHTTPAndStdioDistinguishesAuthAndUnreachable(t *testing.T) {
	const tok = "sntrys_list_tools_secret_7788"
	secrets := []ResolvedSecret{{EnvName: "SENTRY_AUTH_TOKEN", Value: []byte(tok)}}
	cfg := &Config{
		Schema:    SchemaV1,
		Name:      "sentry",
		Transport: TransportHTTP,
		URL:       "https://mcp.sentry.dev/mcp",
		Headers:   map[string]string{"Authorization": "Sentry-Bearer ${secret.SENTRY_AUTH_TOKEN}"},
		TimeoutMS: 5000,
	}

	// 1. Healthy tools/list over HTTP
	okRT := roundTripFunc(func(req *http.Request) (*http.Response, error) {
		var body rpcRequest
		_ = json.NewDecoder(req.Body).Decode(&body)
		if body.Method == "initialize" {
			return jsonResponse(http.StatusOK, `{"jsonrpc":"2.0","id":1,"result":{"protocolVersion":"2024-11-05"}}`), nil
		}
		return jsonResponse(http.StatusOK, `{"jsonrpc":"2.0","id":2,"result":{"tools":[{"name":"search_issues","inputSchema":{"type":"object","properties":{"organizationSlug":{"type":"string"},"query":{"type":"string"},"limit":{"type":"integer"}},"required":[]}}]}}`), nil
	})
	tools, err := ListTools(context.Background(), cfg, secrets, okRT)
	if err != nil {
		t.Fatalf("ListTools HTTP ok failed: %v", err)
	}
	if len(tools) != 1 || tools[0].Name != "search_issues" || len(tools[0].Properties) != 3 {
		t.Fatalf("unexpected tools: %+v", tools)
	}

	// 2. HTTP 401 -> unauthenticated (redacted)
	unauthRT := roundTripFunc(func(req *http.Request) (*http.Response, error) {
		return jsonResponse(http.StatusUnauthorized, `{"error":"invalid_token","got":"`+tok+`"}`), nil
	})
	_, err = ListTools(context.Background(), cfg, secrets, unauthRT)
	var lerr *ListToolsError
	if !errors.As(err, &lerr) || lerr.Kind != ContractStatusUnauthenticated {
		t.Fatalf("expected unauthenticated ListToolsError, got %v", err)
	}
	if strings.Contains(lerr.Detail, tok) {
		t.Fatalf("ListTools unauthenticated error leaked token: %q", lerr.Detail)
	}

	// 3. Network failure -> unreachable
	netErrRT := roundTripFunc(func(req *http.Request) (*http.Response, error) {
		return nil, errors.New("dial tcp: connection refused")
	})
	_, err = ListTools(context.Background(), cfg, secrets, netErrRT)
	lerr = nil
	if !errors.As(err, &lerr) || lerr.Kind != ContractStatusUnreachable {
		t.Fatalf("expected unreachable ListToolsError, got %v", err)
	}

	// 4. Stdio tools/list
	dir := t.TempDir()
	fakeStdio := filepath.Join(dir, "fake-bq.sh")
	script := `#!/bin/sh
while IFS= read -r line; do
  case "$line" in
    *'"initialize"'*)
      printf '{"jsonrpc":"2.0","id":1,"result":{"protocolVersion":"2024-11-05","capabilities":{}}}\n'
      ;;
    *'"tools/list"'*)
      printf '{"jsonrpc":"2.0","id":2,"result":{"tools":[{"name":"execute_sql","inputSchema":{"type":"object","properties":{"sql":{"type":"string"}},"required":["sql"]}}]}}\n'
      ;;
  esac
done
`
	if err := os.WriteFile(fakeStdio, []byte(script), 0o700); err != nil {
		t.Fatal(err)
	}
	stdioCfg := &Config{
		Schema:    SchemaV1,
		Name:      "bigquery",
		Transport: TransportStdio,
		Command:   []string{fakeStdio},
		TimeoutMS: 5000,
	}
	stdioTools, err := ListTools(context.Background(), stdioCfg, nil, nil)
	if err != nil {
		t.Fatalf("ListTools stdio failed: %v", err)
	}
	if len(stdioTools) != 1 || stdioTools[0].Name != "execute_sql" || len(stdioTools[0].Required) != 1 || stdioTools[0].Required[0] != "sql" {
		t.Fatalf("unexpected stdio tools: %+v", stdioTools)
	}
}

// Regression (Item 2): Live verification state is separate from readiness and
// invalidated whenever a connector's config digest changes.
func TestVerifyStatePersistenceAndDigestInvalidation(t *testing.T) {
	dir := t.TempDir()
	const digest1 = "sha256:aaaa1111"
	const digest2 = "sha256:bbbb2222"

	// Never verified -> VerifiedLive must be false.
	rec := ReadVerifyRecord(dir, "sentry", digest1)
	if rec.VerifiedLive || rec.VerifiedAt != "" {
		t.Fatalf("never-verified connector claimed verified: %+v", rec)
	}

	now := time.Date(2026, 12, 26, 22, 15, 0, 0, time.UTC)
	if err := RecordLiveVerification(dir, "sentry", digest1, true, "ok", "", "live-call", now); err != nil {
		t.Fatalf("RecordLiveVerification ok: %v", err)
	}
	rec = ReadVerifyRecord(dir, "sentry", digest1)
	if !rec.VerifiedLive || rec.VerifiedAt != "2026-12-26T22:15:00Z" {
		t.Fatalf("expected verified record, got %+v", rec)
	}

	// Config digest changed -> must no longer claim verified live.
	stale := ReadVerifyRecord(dir, "sentry", digest2)
	if stale.VerifiedLive || stale.VerifiedAt != "" {
		t.Fatalf("digest change did not invalidate live verification: %+v", stale)
	}

	// Failure recording stores bounded error and error status.
	if err := RecordLiveVerification(dir, "bigquery", digest1, false, "error", "ProjectId must be non-empty", "live-call", now); err != nil {
		t.Fatalf("RecordLiveVerification error: %v", err)
	}
	errRec := ReadVerifyRecord(dir, "bigquery", digest1)
	if errRec.VerifiedLive || errRec.LastStatus != "error" || !strings.Contains(errRec.LastError, "ProjectId") {
		t.Fatalf("unexpected error verify record: %+v", errRec)
	}
}

// Regression (Item 6): 1Password discovery lists item titles ONLY (never calls
// `op read` or `op item get`) and classifies locked/timeout/not-found errors.
func TestOnePasswordDiscoverTitlesOnlyAndErrorClassification(t *testing.T) {
	dir := t.TempDir()

	// 1. Missing op binary -> OpErrNotInstalled
	restore := SetOnePasswordBinaryOverride(filepath.Join(dir, "no-such-op"))
	_, err := DiscoverOnePasswordItems(context.Background(), "")
	restore()
	var opErr *OnePasswordError
	if !errors.As(err, &opErr) || opErr.Kind != OpErrNotInstalled {
		t.Fatalf("missing op expected OpErrNotInstalled, got %v", err)
	}

	// 2. Stub op binary verifying ONLY `item list --format=json` is invoked.
	okOp := filepath.Join(dir, "fake-op-list")
	okScript := `#!/bin/sh
if [ "$1" != "item" ] || [ "$2" != "list" ] || [ "$3" != "--format=json" ]; then
  echo "FORBIDDEN_OP_CALL: $@" >&2
  exit 99
fi
printf '[{"id":"id1","title":"SENTRY_ACCESS_TOKEN","category":"API_CREDENTIAL","vault":{"id":"v1","name":"Private"}},{"id":"id2","title":"Unrelated Bank","category":"LOGIN","vault":{"id":"v1","name":"Private"}}]\n'
`
	if err := os.WriteFile(okOp, []byte(okScript), 0o700); err != nil {
		t.Fatal(err)
	}
	restore = SetOnePasswordBinaryOverride(okOp)
	items, err := DiscoverOnePasswordItems(context.Background(), "")
	restore()
	if err != nil {
		t.Fatalf("DiscoverOnePasswordItems failed: %v", err)
	}
	if len(items) != 2 || items[0].Title != "SENTRY_ACCESS_TOKEN" || items[0].Vault != "Private" {
		t.Fatalf("unexpected discovered metadata: %+v", items)
	}

	// 3. Locked / approval timeout -> OpErrLockedOrTimeout
	lockedOp := filepath.Join(dir, "fake-op-locked")
	if err := os.WriteFile(lockedOp, []byte("#!/bin/sh\necho '[ERROR] account is locked; biometric authorization cancelled' >&2\nexit 1\n"), 0o700); err != nil {
		t.Fatal(err)
	}
	restore = SetOnePasswordBinaryOverride(lockedOp)
	_, err = DiscoverOnePasswordItems(context.Background(), "")
	restore()
	opErr = nil
	if !errors.As(err, &opErr) || opErr.Kind != OpErrLockedOrTimeout {
		t.Fatalf("locked op expected OpErrLockedOrTimeout, got %v", err)
	}

	// 4. Item not found -> OpErrItemNotFound
	notFoundOp := filepath.Join(dir, "fake-op-notfound")
	if err := os.WriteFile(notFoundOp, []byte("#!/bin/sh\necho '[ERROR] \"SENTRY_ACCESS_TOKEN\" item not found in the \"Private\" vault' >&2\nexit 1\n"), 0o700); err != nil {
		t.Fatal(err)
	}
	restore = SetOnePasswordBinaryOverride(notFoundOp)
	_, err = DiscoverOnePasswordItems(context.Background(), "")
	restore()
	opErr = nil
	if !errors.As(err, &opErr) || opErr.Kind != OpErrItemNotFound {
		t.Fatalf("missing item expected OpErrItemNotFound, got %v", err)
	}
}

// Regression (Item 5): Committed tool-list fixtures exist for all 7 connector
// apps; recorded fixtures have source+date and unrecorded fixtures never invent
// schemas; offline CI tests validate every template and request builder.
func TestRecordedToolFixturesAndOfflineContractCI(t *testing.T) {
	fixturesDir := filepath.Join("testdata", "tool_fixtures")
	allConnectors := []string{"analytics", "bigquery", "blender", "sentry", "browser", "email", "gcs", "docs", "github"}
	recordedSet := map[string]bool{"bigquery": true, "sentry": true}

	for _, name := range allConnectors {
		fx, err := LoadToolListFixture(fixturesDir, name)
		if err != nil {
			t.Fatalf("LoadToolListFixture(%s): %v", name, err)
		}
		if fx.Connector != name {
			t.Errorf("%s fixture connector=%q", name, fx.Connector)
		}
		if recordedSet[name] {
			if !fx.Recorded || fx.Source == "" || fx.RecordedAt == "" || len(fx.Tools) == 0 {
				t.Errorf("recorded fixture %s missing source/date/tools: %+v", name, fx)
			}
		} else {
			if fx.Recorded || len(fx.Tools) != 0 {
				t.Errorf("unrecorded fixture %s must not invent tools: %+v", name, fx)
			}
		}
	}

	// Full live AILANG contract comparison when pinned ailang binary is available.
	if _, err := ailworker.ResolveAilangBin(); err != nil {
		t.Skipf("pinned ailang binary unavailable in sandbox: %v", err)
	}

	for _, name := range allConnectors {
		t.Run(name, func(t *testing.T) {
			tplPath := filepath.Join("..", "..", "apps", name, name+".connector.json")
			cfg, err := LoadConfig(tplPath, "")
			if err != nil {
				t.Fatalf("LoadConfig(%s): %v", tplPath, err)
			}
			fx, err := LoadToolListFixture(fixturesDir, name)
			if err != nil {
				t.Fatalf("LoadToolListFixture(%s): %v", name, err)
			}
			rep, err := CheckFixtureToolContract(cfg, fx)
			if err != nil {
				t.Fatalf("CheckFixtureToolContract(%s): %v", name, err)
			}
			if recordedSet[name] {
				if !rep.OK || rep.Status != ContractStatusOK {
					t.Fatalf("recorded connector %s failed contract check: %s (%+v)", name, rep.Summary(), rep)
				}
			} else {
				if rep.OK || rep.Status != ContractStatusNotRecorded {
					t.Fatalf("unrecorded connector %s expected not_recorded, got %+v", name, rep)
				}
			}
		})
	}

	// Regression: Sentry with list_issues or unknown args project/level MUST fail CI.
	sentryFx, _ := LoadToolListFixture(fixturesDir, "sentry")
	badSentryRep, err := CompareToolContract(
		"sentry",
		[]string{"find_organizations", "list_issues", "search_issues"},
		[]SentToolCall{{Tool: "search_issues", Args: []string{"project", "level", "query"}}},
		sentryFx.Tools,
		true, true, true,
	)
	if err != nil {
		t.Fatalf("CompareToolContract bad sentry: %v", err)
	}
	if badSentryRep.OK || badSentryRep.Status != ContractStatusMismatch {
		t.Fatalf("expected mismatch for bad sentry contract, got %+v", badSentryRep)
	}
	if len(badSentryRep.MissingTools) != 1 || badSentryRep.MissingTools[0] != "list_issues" {
		t.Fatalf("expected missing tool list_issues, got %+v", badSentryRep.MissingTools)
	}
	if len(badSentryRep.UnknownArgs) != 2 {
		t.Fatalf("expected 2 unknown args (project, level), got %+v", badSentryRep.UnknownArgs)
	}

	// Regression: BigQuery with execute_sql_readonly MUST fail CI.
	bqFx, _ := LoadToolListFixture(fixturesDir, "bigquery")
	badBQRep, err := CompareToolContract(
		"bigquery",
		[]string{"execute_sql", "execute_sql_readonly"},
		[]SentToolCall{{Tool: "execute_sql", Args: []string{"sql"}}},
		bqFx.Tools,
		true, true, true,
	)
	if err != nil {
		t.Fatalf("CompareToolContract bad bigquery: %v", err)
	}
	if badBQRep.OK || badBQRep.Status != ContractStatusMismatch || len(badBQRep.MissingTools) != 1 || badBQRep.MissingTools[0] != "execute_sql_readonly" {
		t.Fatalf("expected mismatch for execute_sql_readonly, got %+v", badBQRep)
	}
}

// Regression (Item 2): Shared readiness check catches placeholders in secrets,
// env, headers, URLs, and command args without ever leaking a secret value, and
// NEVER treats op:// references as placeholders.
func TestEvaluateReadinessLiveAILANG(t *testing.T) {
	if _, err := ailworker.ResolveAilangBin(); err != nil {
		t.Skipf("pinned ailang binary unavailable in sandbox: %v", err)
	}

	dir := t.TempDir()

	// 1. Sentry with `<SENTRY_TOKEN>` placeholder inside mode-0600 file -> NOT ready.
	phTokenFile := filepath.Join(dir, "sentry.token")
	if err := os.WriteFile(phTokenFile, []byte("<SENTRY_TOKEN>\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	sentryPhCfg := &Config{
		Schema:    SchemaV1,
		Name:      "sentry",
		Transport: TransportHTTP,
		URL:       "https://mcp.sentry.dev/mcp",
		Headers:   map[string]string{"Authorization": "Sentry-Bearer ${secret.SENTRY_AUTH_TOKEN}"},
		Secrets: map[string]SecretSpec{
			"SENTRY_AUTH_TOKEN": {Provider: SecretProviderFile0600, Path: phTokenFile},
		},
		Tools: map[string]ToolSpec{"search_issues": {Mode: ModeRead}},
	}
	rep, err := EvaluateReadiness(sentryPhCfg, ReadinessOptions{ConnectorsDir: dir})
	if err != nil {
		t.Fatalf("EvaluateReadiness sentry placeholder: %v", err)
	}
	if rep.Ready || rep.Status != ReadinessNotSetUp {
		t.Fatalf("placeholder token file must not be Ready: %+v", rep)
	}
	if len(rep.Issues) != 1 || rep.Issues[0].Field != "secrets.SENTRY_AUTH_TOKEN" || rep.Issues[0].Kind != "placeholder" {
		t.Fatalf("expected secrets.SENTRY_AUTH_TOKEN placeholder issue, got %+v", rep.Issues)
	}
	if strings.Contains(rep.NotReadyError().Error(), "<SENTRY_TOKEN>") {
		t.Fatalf("error must never echo secret file contents: %v", rep.NotReadyError())
	}

	// 2. BigQuery with BIGQUERY_PROJECT=your-gcp-project-id -> NOT ready, exact field env.BIGQUERY_PROJECT.
	adcFile := filepath.Join(dir, "adc.json")
	if err := os.WriteFile(adcFile, []byte(`{"type":"authorized_user"}`), 0o600); err != nil {
		t.Fatal(err)
	}
	bqPhCfg := &Config{
		Schema:    SchemaV1,
		Name:      "bigquery",
		Transport: TransportStdio,
		Command:   []string{"/bin/sh"},
		Env:       map[string]string{"BIGQUERY_PROJECT": "your-gcp-project-id"},
		Secrets: map[string]SecretSpec{
			"GOOGLE_APPLICATION_CREDENTIALS": {Provider: SecretProviderFile0600Path, Path: adcFile},
		},
		Tools: map[string]ToolSpec{"execute_sql": {Mode: ModeRead}},
	}
	bqRep, err := EvaluateReadiness(bqPhCfg, ReadinessOptions{ConnectorsDir: dir})
	if err != nil {
		t.Fatalf("EvaluateReadiness bigquery placeholder: %v", err)
	}
	if bqRep.Ready || bqRep.Status != ReadinessNotSetUp {
		t.Fatalf("BIGQUERY_PROJECT placeholder must not be Ready: %+v", bqRep)
	}
	if len(bqRep.Issues) != 1 || bqRep.Issues[0].Field != "env.BIGQUERY_PROJECT" {
		t.Fatalf("expected env.BIGQUERY_PROJECT issue, got %+v", bqRep.Issues)
	}

	// 3. 1Password op:// reference MUST NOT be treated as a placeholder and MUST NOT invoke op.
	opStub := filepath.Join(dir, "op-must-not-run")
	if err := os.WriteFile(opStub, []byte("#!/bin/sh\necho MUST_NOT_INVOKE_OP_IN_READINESS >&2\nexit 99\n"), 0o700); err != nil {
		t.Fatal(err)
	}
	restore := SetOnePasswordBinaryOverride(opStub)
	defer restore()

	sentryOpCfg := &Config{
		Schema:    SchemaV1,
		Name:      "sentry",
		Transport: TransportHTTP,
		URL:       "https://mcp.sentry.dev/mcp",
		Headers:   map[string]string{"Authorization": "Sentry-Bearer ${secret.SENTRY_AUTH_TOKEN}"},
		Secrets: map[string]SecretSpec{
			"SENTRY_AUTH_TOKEN": {Provider: SecretProviderOnePassword, Ref: "op://Private/SENTRY_ACCESS_TOKEN/credential"},
		},
		Tools: map[string]ToolSpec{"search_issues": {Mode: ModeRead}},
	}
	opRep, err := EvaluateReadiness(sentryOpCfg, ReadinessOptions{ConnectorsDir: dir})
	if err != nil {
		t.Fatalf("EvaluateReadiness sentry op://: %v", err)
	}
	if !opRep.Ready || opRep.Status != ReadinessReady || opRep.SecretSource != "1password" {
		t.Fatalf("op:// connector expected ready + 1password source, got %+v", opRep)
	}
	if opRep.VerifiedLive {
		t.Fatalf("never-verified connector must not claim VerifiedLive=true: %+v", opRep)
	}
}
