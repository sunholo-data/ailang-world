package main

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/sunholo-data/ailang-world/host/cloudrunner"
	"github.com/sunholo-data/ailang-world/host/worktree"
)

func initLocalOriginRepoForRemoteTest(t *testing.T) (originDir, baseSHA string) {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	root := t.TempDir()
	originDir = filepath.Join(root, "origin.git")
	seedDir := filepath.Join(root, "seed")
	if _, err := worktree.Output(ctx, "git", []string{"init", "--bare", "-b", "dev", originDir}); err != nil {
		t.Fatalf("git init --bare: %v", err)
	}
	if _, err := worktree.Output(ctx, "git", []string{"clone", originDir, seedDir}); err != nil {
		t.Fatalf("git clone seed: %v", err)
	}
	runGit := func(args ...string) string {
		full := append([]string{"-C", seedDir, "-c", "user.name=Seed", "-c", "user.email=seed@invalid"}, args...)
		out, err := worktree.Output(ctx, "git", full)
		if err != nil {
			t.Fatalf("git %v: %v", args, err)
		}
		return strings.TrimSpace(out)
	}
	runGit("checkout", "-B", "dev")
	if err := os.WriteFile(filepath.Join(seedDir, "README.md"), []byte("# Demo\ninitial line\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	runGit("add", "README.md")
	runGit("commit", "-m", "initial")
	runGit("push", "-u", "origin", "dev")
	baseSHA = runGit("rev-parse", "HEAD")
	return originDir, baseSHA
}

func TestEpisodeRunRemoteEndToEndOffline(t *testing.T) {
	originDir, baseSHA := initLocalOriginRepoForRemoteTest(t)
	hmacKey := []byte("0123456789abcdef0123456789abcdef")
	t.Setenv(defaultCloudHMACKeyEnv, string(hmacKey))

	epID := "sched-20261229t120500z-a1b2c3d4"
	targetBranch := "world/" + epID
	req := cloudrunner.EpisodeRequest{
		Schema:       cloudrunner.RequestSchema,
		EpisodeID:    epID,
		ScheduleID:   "ailang-backlog",
		PresetName:   "ailang-cloud",
		PresetSHA256: strings.Repeat("a", 64),
		RepoURL:      originDir,
		BaseBranch:   "dev",
		BaseSHA:      baseSHA,
		TargetBranch: targetBranch,
		Agent:        "codex",
		Model:        "gpt-5.4",
		TaskMD:       "Update README.md with a greeting.",
		DeadlineUnix: time.Now().Add(10 * time.Minute).Unix(),
		ResultURI:    "gs://sunholo-world-episodes/episodes/" + epID + "/result.json",
	}
	if _, err := cloudrunner.SignRequest(&req, hmacKey); err != nil {
		t.Fatalf("SignRequest: %v", err)
	}

	reqFile := filepath.Join(t.TempDir(), "request.json")
	rawReq, _ := json.MarshalIndent(req, "", "  ")
	if err := os.WriteFile(reqFile, rawReq, 0o600); err != nil {
		t.Fatal(err)
	}
	outDir := filepath.Join(t.TempDir(), "out")

	var gotAgentReq RemoteAgentRequest
	deps := defaultRemoteRunnerDeps()
	deps.agentExec = RemoteAgentExecFunc(func(_ context.Context, r RemoteAgentRequest) (RemoteAgentOutcome, error) {
		gotAgentReq = r
		// Simulate an agent editing a file without committing (read-only git confinement).
		if err := os.WriteFile(filepath.Join(r.WorkDir, "README.md"), []byte("# Demo\ninitial line\nadded by remote agent\n"), 0o644); err != nil {
			return RemoteAgentOutcome{ExitCode: 1}, err
		}
		if err := os.WriteFile(filepath.Join(r.WorkDir, "newfile.txt"), []byte("hello world\n"), 0o644); err != nil {
			return RemoteAgentOutcome{ExitCode: 1}, err
		}
		return RemoteAgentOutcome{ExitCode: 0, SummaryMD: "Updated README.md and added newfile.txt"}, nil
	})

	var stdout, stderr bytes.Buffer
	code := runEpisodeRunRemoteWithDeps(
		[]string{"--request", reqFile, "--out-dir", outDir},
		&stdout, &stderr, deps,
	)
	if code != exitOK {
		t.Fatalf("run-remote exit %d, want 0 (stdout=%q stderr=%q)", code, stdout.String(), stderr.String())
	}
	if gotAgentReq.Agent != "codex" || gotAgentReq.Model != "gpt-5.4" || gotAgentReq.TaskMD != req.TaskMD {
		t.Fatalf("unexpected agent request: %+v", gotAgentReq)
	}

	// Verify signed result.json.
	resBytes, err := os.ReadFile(filepath.Join(outDir, "result.json"))
	if err != nil {
		t.Fatalf("read result.json: %v", err)
	}
	var res cloudrunner.EpisodeResult
	if err := json.Unmarshal(resBytes, &res); err != nil {
		t.Fatalf("unmarshal result.json: %v", err)
	}
	if err := cloudrunner.VerifyResult(&res, hmacKey); err != nil {
		t.Fatalf("VerifyResult failed: %v", err)
	}
	if res.Schema != cloudrunner.ResultSchema || res.EpisodeID != epID || res.Outcome != "ok" || res.ExitCode != 0 {
		t.Fatalf("unexpected EpisodeResult header: %+v", res)
	}
	if res.BaseSHA != baseSHA || res.HeadSHA == "" || res.HeadSHA == baseSHA {
		t.Fatalf("unexpected SHAs: base=%s head=%s", res.BaseSHA, res.HeadSHA)
	}
	if res.DiffLines != 2 || len(res.ChangedFiles) != 2 {
		t.Fatalf("unexpected diff stats: files=%v lines=%d", res.ChangedFiles, res.DiffLines)
	}

	// Verify diff.bundle can be unbundled into a fresh clone of origin.
	bundleBytes, err := os.ReadFile(filepath.Join(outDir, "diff.bundle"))
	if err != nil {
		t.Fatalf("read diff.bundle: %v", err)
	}
	verifyClone := filepath.Join(t.TempDir(), "verify-clone")
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	if _, err := worktree.Output(ctx, "git", []string{"clone", "--branch", "dev", originDir, verifyClone}); err != nil {
		t.Fatalf("git clone verify: %v", err)
	}
	unbundled, err := cloudrunner.VerifyAndUnbundle(ctx, verifyClone, bundleBytes, res.BundleSHA256, baseSHA, targetBranch)
	if err != nil {
		t.Fatalf("VerifyAndUnbundle: %v", err)
	}
	if unbundled.HeadSHA != res.HeadSHA || unbundled.DiffLines != 2 {
		t.Fatalf("unbundled mismatch: %+v vs %+v", unbundled, res)
	}

	// Confirm run-remote NEVER pushed anything to origin!
	originRefs, err := worktree.Output(ctx, "git", []string{"--git-dir", originDir, "for-each-ref", "--format=%(refname)"})
	if err != nil {
		t.Fatalf("git for-each-ref origin: %v", err)
	}
	if strings.Contains(originRefs, targetBranch) {
		t.Fatalf("run-remote unexpectedly pushed %s to origin! refs=%q", targetBranch, originRefs)
	}
}

func TestEpisodeRunRemoteFailureUploadsSignedResultAndScrubsSecrets(t *testing.T) {
	originDir, baseSHA := initLocalOriginRepoForRemoteTest(t)
	hmacKey := []byte("super-secret-hmac-key-do-not-leak!!")
	t.Setenv(defaultCloudHMACKeyEnv, string(hmacKey))

	epID := "sched-20261229t121000z-deadbeef"
	req := cloudrunner.EpisodeRequest{
		Schema:       cloudrunner.RequestSchema,
		EpisodeID:    epID,
		ScheduleID:   "ailang-backlog",
		PresetName:   "ailang-cloud",
		PresetSHA256: strings.Repeat("b", 64),
		RepoURL:      originDir,
		BaseBranch:   "dev",
		BaseSHA:      baseSHA,
		TargetBranch: "world/" + epID,
		Agent:        "claude",
		TaskMD:       "Do something that fails.",
		DeadlineUnix: time.Now().Add(10 * time.Minute).Unix(),
		ResultURI:    "gs://sunholo-world-episodes/episodes/" + epID + "/result.json",
	}
	if _, err := cloudrunner.SignRequest(&req, hmacKey); err != nil {
		t.Fatal(err)
	}
	reqFile := filepath.Join(t.TempDir(), "request.json")
	rawReq, _ := json.Marshal(req)
	if err := os.WriteFile(reqFile, rawReq, 0o600); err != nil {
		t.Fatal(err)
	}
	outDir := filepath.Join(t.TempDir(), "out")

	deps := defaultRemoteRunnerDeps()
	deps.agentExec = RemoteAgentExecFunc(func(context.Context, RemoteAgentRequest) (RemoteAgentOutcome, error) {
		return RemoteAgentOutcome{
			ExitCode:    2,
			FailureLine: "auth error with Bearer eyJhbGciOiJIUzI1NiJ9.secret and key " + string(hmacKey),
		}, errors.New("exit status 2")
	})

	var stdout, stderr bytes.Buffer
	code := runEpisodeRunRemoteWithDeps([]string{"--request", reqFile, "--out-dir", outDir}, &stdout, &stderr, deps)
	if code != exitFatal {
		t.Fatalf("expected exitFatal on agent failure, got %d", code)
	}

	resBytes, err := os.ReadFile(filepath.Join(outDir, "result.json"))
	if err != nil {
		t.Fatalf("expected signed result.json even on failure: %v", err)
	}
	var res cloudrunner.EpisodeResult
	if err := json.Unmarshal(resBytes, &res); err != nil {
		t.Fatal(err)
	}
	if err := cloudrunner.VerifyResult(&res, hmacKey); err != nil {
		t.Fatalf("VerifyResult on failed episode: %v", err)
	}
	if res.Outcome != "failed" || res.ExitCode != 2 {
		t.Fatalf("unexpected failed result: %+v", res)
	}
	if strings.Contains(res.FailureLine, string(hmacKey)) || strings.Contains(res.FailureLine, "eyJhbGciOiJIUzI1NiJ9") {
		t.Fatalf("FailureLine leaked secret: %q", res.FailureLine)
	}
	if !strings.Contains(res.FailureLine, "[REDACTED]") {
		t.Fatalf("expected [REDACTED] in FailureLine, got %q", res.FailureLine)
	}
}

func TestEpisodeRunRemoteFailsClosedOnMissingOrBadHMAC(t *testing.T) {
	req := cloudrunner.EpisodeRequest{
		Schema:            cloudrunner.RequestSchema,
		EpisodeID:         "sched-20261229t121500z-11223344",
		RepoURL:           "/nonexistent",
		TargetBranch:      "world/sched-20261229t121500z-11223344",
		Agent:             "codex",
		TaskMD:            "test",
		RequestHMACSHA256: strings.Repeat("0", 64),
	}
	reqFile := filepath.Join(t.TempDir(), "request.json")
	rawReq, _ := json.Marshal(req)
	if err := os.WriteFile(reqFile, rawReq, 0o600); err != nil {
		t.Fatal(err)
	}

	// Missing HMAC key env var fails closed.
	t.Setenv(defaultCloudHMACKeyEnv, "")
	var stdout, stderr bytes.Buffer
	if code := runEpisodeRunRemoteWithDeps([]string{"--request", reqFile}, &stdout, &stderr, defaultRemoteRunnerDeps()); code != exitFatal {
		t.Fatalf("expected exitFatal when HMAC key missing, got %d", code)
	}

	// Invalid HMAC signature fails closed.
	t.Setenv(defaultCloudHMACKeyEnv, "real-key-1234567890")
	stdout.Reset()
	stderr.Reset()
	if code := runEpisodeRunRemoteWithDeps([]string{"--request", reqFile}, &stdout, &stderr, defaultRemoteRunnerDeps()); code != exitFatal {
		t.Fatalf("expected exitFatal on bad HMAC signature, got %d (stderr=%q)", code, stderr.String())
	}
}

func TestEpisodeRunRemoteHelp(t *testing.T) {
	var stdout, stderr bytes.Buffer
	code := run([]string{"episode", "run-remote", "--help"}, &stdout, &stderr)
	if code != exitOK {
		t.Fatalf("episode run-remote --help exit %d (stderr=%q)", code, stderr.String())
	}
	if !strings.Contains(stdout.String(), "ailang-worldd episode run-remote") || !strings.Contains(stdout.String(), "--request") {
		t.Fatalf("unexpected help output: %q", stdout.String())
	}
}

func TestEpisodeRunRemoteGCSRoundTrip(t *testing.T) {
	originDir, baseSHA := initLocalOriginRepoForRemoteTest(t)
	hmacKey := []byte("gcs-roundtrip-hmac-key-32-bytes!")
	t.Setenv(defaultCloudHMACKeyEnv, string(hmacKey))

	epID := "sched-20261229t122000z-feedface"
	bucket := "sunholo-world-episodes"
	reqObjPath, _ := cloudrunner.RequestObjectPath(epID)
	resObjPath, _ := cloudrunner.ResultObjectPath(epID)
	reqURI, _ := cloudrunner.GCSURI(bucket, reqObjPath)
	resURI, _ := cloudrunner.GCSURI(bucket, resObjPath)

	req := cloudrunner.EpisodeRequest{
		Schema:       cloudrunner.RequestSchema,
		EpisodeID:    epID,
		ScheduleID:   "ailang-backlog",
		PresetName:   "ailang-cloud",
		PresetSHA256: strings.Repeat("c", 64),
		RepoURL:      originDir,
		BaseBranch:   "dev",
		BaseSHA:      baseSHA,
		TargetBranch: "world/" + epID,
		Agent:        "agy",
		TaskMD:       "Create gcs.txt",
		DeadlineUnix: time.Now().Add(10 * time.Minute).Unix(),
		ResultURI:    resURI,
	}
	if _, err := cloudrunner.SignRequest(&req, hmacKey); err != nil {
		t.Fatal(err)
	}
	rawReq, _ := json.Marshal(req)

	gcsObjects := map[string][]byte{
		reqObjPath: rawReq,
	}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "Bearer fake-gcs-tok" {
			http.Error(w, "unauthorized", http.StatusUnauthorized)
			return
		}
		switch {
		case r.Method == http.MethodGet && strings.HasPrefix(r.URL.Path, "/storage/v1/b/"+bucket+"/o/"):
			obj := strings.TrimPrefix(r.URL.Path, "/storage/v1/b/"+bucket+"/o/")
			data, ok := gcsObjects[obj]
			if !ok {
				http.Error(w, "not found", http.StatusNotFound)
				return
			}
			_, _ = w.Write(data)
		case r.Method == http.MethodPost && r.URL.Path == "/upload/storage/v1/b/"+bucket+"/o":
			obj := r.URL.Query().Get("name")
			data, _ := io.ReadAll(r.Body)
			gcsObjects[obj] = data
			_, _ = w.Write([]byte(`{"name":"` + obj + `"}`))
		default:
			http.Error(w, "unexpected route", http.StatusNotFound)
		}
	}))
	defer srv.Close()

	deps := defaultRemoteRunnerDeps()
	deps.httpClient = srv.Client()
	deps.gcsBase = srv.URL
	deps.tokenSource = cloudrunner.TokenFunc(func(context.Context) (string, error) { return "fake-gcs-tok", nil })
	deps.agentExec = RemoteAgentExecFunc(func(_ context.Context, r RemoteAgentRequest) (RemoteAgentOutcome, error) {
		if err := os.WriteFile(filepath.Join(r.WorkDir, "gcs.txt"), []byte("uploaded via gcs\n"), 0o644); err != nil {
			return RemoteAgentOutcome{ExitCode: 1}, err
		}
		return RemoteAgentOutcome{ExitCode: 0, SummaryMD: "Added gcs.txt"}, nil
	})

	var stdout, stderr bytes.Buffer
	code := runEpisodeRunRemoteWithDeps([]string{"--request", reqURI}, &stdout, &stderr, deps)
	if code != exitOK {
		t.Fatalf("GCS run-remote exit %d (stdout=%q stderr=%q)", code, stdout.String(), stderr.String())
	}

	rawRes, ok := gcsObjects[resObjPath]
	if !ok {
		t.Fatalf("expected result.json uploaded at %s", resObjPath)
	}
	var res cloudrunner.EpisodeResult
	if err := json.Unmarshal(rawRes, &res); err != nil {
		t.Fatal(err)
	}
	if err := cloudrunner.VerifyResult(&res, hmacKey); err != nil {
		t.Fatalf("VerifyResult: %v", err)
	}
	wantBundleObj := "world-episodes/" + epID + "/diff.bundle"
	wantBundleURI := "gs://" + bucket + "/" + wantBundleObj
	if res.BundleURI != wantBundleURI {
		t.Fatalf("BundleURI = %q, want %q", res.BundleURI, wantBundleURI)
	}
	if len(gcsObjects[wantBundleObj]) == 0 {
		t.Fatalf("expected diff.bundle uploaded at %s", wantBundleObj)
	}
}

func TestScrubRemoteAgentEnvStripsHMACAndPushCreds(t *testing.T) {
	in := []string{
		"PATH=/usr/bin",
		"HOME=/home/agent",
		"CODEX_HOME=/tmp/codex",
		"WORLD_CLOUD_HMAC_KEY=super-secret-hmac",
		"CUSTOM_HMAC_KEY=custom-secret",
		"AILANG_REGISTRY_API_KEY=reg-secret",
		"AILANG_REGISTRY_URL=https://registry.example",
		"AILANG_CHILD_GIT_APP_KEY=pem-secret",
		"GITHUB_TOKEN=ghp_secret",
		"GH_TOKEN=ghp_secret2",
		"OPENAI_API_KEY=sk-secret",
		"OPENROUTER_API_KEY=or-secret",
	}
	got := scrubRemoteAgentEnv(in, "CUSTOM_HMAC_KEY")
	joined := "\n" + strings.Join(got, "\n") + "\n"
	for _, keep := range []string{"PATH=/usr/bin", "HOME=/home/agent", "CODEX_HOME=/tmp/codex"} {
		if !strings.Contains(joined, "\n"+keep+"\n") {
			t.Errorf("expected %q to be kept, got %v", keep, got)
		}
	}
	for _, drop := range []string{
		"WORLD_CLOUD_HMAC_KEY=",
		"CUSTOM_HMAC_KEY=",
		"AILANG_REGISTRY_API_KEY=",
		"AILANG_REGISTRY_URL=",
		"AILANG_CHILD_GIT_APP_KEY=",
		"GITHUB_TOKEN=",
		"GH_TOKEN=",
		"OPENAI_API_KEY=",
		"OPENROUTER_API_KEY=",
	} {
		if strings.Contains(joined, "\n"+drop) {
			t.Errorf("expected %q to be stripped, got %v", drop, got)
		}
	}
}

func TestBuildRemoteAgentArgvContainerFlags(t *testing.T) {
	codexArgs, err := buildRemoteAgentArgv("codex", "gpt-5.4", "", "fix bug")
	if err != nil {
		t.Fatalf("codex: %v", err)
	}
	wantCodex := "codex exec --dangerously-bypass-approvals-and-sandbox --skip-git-repo-check --ephemeral -m gpt-5.4 fix bug"
	if strings.Join(codexArgs, " ") != wantCodex {
		t.Fatalf("codex argv = %q, want %q", strings.Join(codexArgs, " "), wantCodex)
	}
	agyArgs, err := buildRemoteAgentArgv("agy", "", "", "fix bug")
	if err != nil {
		t.Fatalf("agy: %v", err)
	}
	wantAgy := "agy -p fix bug --dangerously-skip-permissions --print-timeout 0s"
	if strings.Join(agyArgs, " ") != wantAgy {
		t.Fatalf("agy argv = %q, want %q", strings.Join(agyArgs, " "), wantAgy)
	}
	claudeArgs, err := buildRemoteAgentArgv("claude", "", "", "fix bug")
	if err != nil {
		t.Fatalf("claude: %v", err)
	}
	wantClaude := "claude -p fix bug --permission-mode bypassPermissions --no-session-persistence"
	if strings.Join(claudeArgs, " ") != wantClaude {
		t.Fatalf("claude argv = %q, want %q", strings.Join(claudeArgs, " "), wantClaude)
	}
}

func TestExtractRemoteFailureLineSkipsWarnings(t *testing.T) {
	cases := []struct {
		name string
		in   string
		want string
	}{
		{
			name: "skips_leading_codex_warning_for_actual_error",
			in:   "warning: Untrusted project-local configuration ignored\nError: invalid_api_key: check OPENAI_API_KEY\n",
			want: "Error: invalid_api_key: check OPENAI_API_KEY",
		},
		{
			name: "prefers_last_non_warning_line",
			in:   "Warning: deprecated flag\nstarting run\nwarning: another benign notice\nFATAL: sandbox initialization failed\n",
			want: "FATAL: sandbox initialization failed",
		},
		{
			name: "falls_back_to_first_warning_when_all_warnings",
			in:   "\n  warning: first warning line\nWARNING: second warning line\n",
			want: "warning: first warning line",
		},
		{
			name: "empty_input",
			in:   "   \n\t\n",
			want: "",
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := extractRemoteFailureLine(tc.in); got != tc.want {
				t.Fatalf("extractRemoteFailureLine() = %q, want %q", got, tc.want)
			}
		})
	}
}

func TestSanitizeRemoteStderrTailBoundsAndRedactsSecrets(t *testing.T) {
	hmacKey := []byte("super-secret-hmac-key-9999")
	prefix := strings.Repeat("a", 5000) + "\n"
	tail := "auth failed with Bearer eyJhbGciOiJIUzI1NiJ9.secret and key " + string(hmacKey) + " and sk-proj-1234567890abcdef\n"
	got := sanitizeRemoteStderrTail(prefix+tail, hmacKey, maxRemoteStderrLogBytes)
	if len(got) > maxRemoteStderrLogBytes {
		t.Fatalf("tail length %d exceeds max %d", len(got), maxRemoteStderrLogBytes)
	}
	for _, secret := range []string{string(hmacKey), "eyJhbGciOiJIUzI1NiJ9", "sk-proj-1234567890abcdef"} {
		if strings.Contains(got, secret) {
			t.Fatalf("sanitized stderr tail leaked %q: %q", secret, got)
		}
	}
	if !strings.Contains(got, "[REDACTED]") || !strings.Contains(got, "auth failed with") {
		t.Fatalf("expected redacted error text in tail, got %q", got)
	}
}

func TestCLIRemoteAgentExecPrintsSanitizedStderrTailAndSkipsWarnings(t *testing.T) {
	hmacKey := "hmac-secret-test-value-123456"
	t.Setenv(defaultCloudHMACKeyEnv, hmacKey)

	fakeBinDir := t.TempDir()
	fakeCodex := filepath.Join(fakeBinDir, "codex")
	script := `#!/bin/sh
echo "warning: Untrusted project-local configuration ignored" >&2
echo "debug: Bearer eyJhbGciOiJIUzI1NiJ9.leakme and ` + hmacKey + `" >&2
echo "Error: model quota exceeded for gpt-5.4" >&2
exit 1
`
	if err := os.WriteFile(fakeCodex, []byte(script), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", fakeBinDir+string(os.PathListSeparator)+os.Getenv("PATH"))

	var stderrBuf bytes.Buffer
	execImpl := cliRemoteAgentExec{stderr: &stderrBuf}
	outcome, _ := execImpl.Run(context.Background(), RemoteAgentRequest{
		Agent:      "codex",
		Model:      "gpt-5.4",
		WorkDir:    t.TempDir(),
		TaskMD:     "do something",
		Deadline:   time.Now().Add(time.Minute),
		HMACKeyEnv: defaultCloudHMACKeyEnv,
	})
	if outcome.ExitCode != 1 {
		t.Fatalf("ExitCode = %d, want 1", outcome.ExitCode)
	}
	if outcome.FailureLine != "Error: model quota exceeded for gpt-5.4" {
		t.Fatalf("FailureLine = %q, want actual error line skipping warning", outcome.FailureLine)
	}
	logged := stderrBuf.String()
	if !strings.Contains(logged, "Error: model quota exceeded for gpt-5.4") {
		t.Fatalf("expected stderr tail logged to stderr, got %q", logged)
	}
	if strings.Contains(logged, hmacKey) || strings.Contains(logged, "eyJhbGciOiJIUzI1NiJ9") {
		t.Fatalf("logged stderr tail leaked secret: %q", logged)
	}
	if !strings.Contains(logged, "[REDACTED]") {
		t.Fatalf("expected [REDACTED] in logged stderr tail, got %q", logged)
	}
}

func TestBuildRemoteAgentArgvOmaAndMotoko(t *testing.T) {
	omaArgs, err := buildRemoteAgentArgv("oma", "claude-haiku-5-5", "", "fix test")
	if err != nil {
		t.Fatalf("buildRemoteAgentArgv(oma): %v", err)
	}
	wantOma := []string{"oma", "-m", "claude-haiku-5-5", "--", "fix test"}
	if len(omaArgs) != len(wantOma) {
		t.Fatalf("oma remote argv = %q, want %q", omaArgs, wantOma)
	}
	for i := range wantOma {
		if omaArgs[i] != wantOma[i] {
			t.Fatalf("oma remote argv = %q, want %q", omaArgs, wantOma)
		}
	}

	omaNoModel, err := buildRemoteAgentArgv("oma", "", "", "fix test")
	if err != nil {
		t.Fatalf("buildRemoteAgentArgv(oma no model): %v", err)
	}
	if len(omaNoModel) != 3 || omaNoModel[0] != "oma" || omaNoModel[1] != "--" || omaNoModel[2] != "fix test" {
		t.Fatalf("oma no-model remote argv = %q", omaNoModel)
	}

	motokoArgs, err := buildRemoteAgentArgv("motoko", "openrouter/anthropic/claude-haiku-4.5", "", "fix test")
	if err != nil {
		t.Fatalf("buildRemoteAgentArgv(motoko): %v", err)
	}
	if len(motokoArgs) != 3 || motokoArgs[0] != "motoko" || motokoArgs[1] != "--headless" || motokoArgs[2] != "fix test" {
		t.Fatalf("motoko remote argv = %q", motokoArgs)
	}
}

func TestBuildRemoteCloneArgs(t *testing.T) {
	// Remote HTTPS repo with empty BaseSHA uses --single-branch --depth 1.
	args := buildRemoteCloneArgs(&cloudrunner.EpisodeRequest{
		RepoURL:    "https://github.com/MarkEdmondson1234/TwilightGame.git",
		BaseBranch: "main",
	}, "/tmp/repo")
	want := []string{"clone", "--single-branch", "--depth", "1", "--branch", "main", "--", "https://github.com/MarkEdmondson1234/TwilightGame.git", "/tmp/repo"}
	if strings.Join(args, "\x00") != strings.Join(want, "\x00") {
		t.Fatalf("remote tip clone args = %q, want %q", args, want)
	}

	// Explicit BaseSHA omits --depth 1 so historical commits behind tip remain resolvable.
	pinnedArgs := buildRemoteCloneArgs(&cloudrunner.EpisodeRequest{
		RepoURL:    "https://github.com/sunholo-data/ailang.git",
		BaseBranch: "dev",
		BaseSHA:    "0123456789abcdef0123456789abcdef01234567",
	}, "/tmp/repo")
	for _, a := range pinnedArgs {
		if a == "--depth" {
			t.Fatalf("pinned BaseSHA clone unexpectedly used --depth: %q", pinnedArgs)
		}
	}

	// Local filesystem path omits --depth 1.
	localArgs := buildRemoteCloneArgs(&cloudrunner.EpisodeRequest{
		RepoURL:    "/tmp/origin.git",
		BaseBranch: "main",
	}, "/tmp/repo")
	for _, a := range localArgs {
		if a == "--depth" {
			t.Fatalf("local path clone unexpectedly used --depth: %q", localArgs)
		}
	}
}

func TestShallowCloneBundleRoundTrip(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	root := t.TempDir()
	originDir := filepath.Join(root, "origin.git")
	localDir := filepath.Join(root, "local")
	shallowDir := filepath.Join(root, "shallow")

	runGit := func(dir string, args ...string) string {
		full := append([]string{"-C", dir, "-c", "user.name=Test", "-c", "user.email=test@invalid"}, args...)
		out, err := worktree.Output(ctx, "git", full)
		if err != nil {
			t.Fatalf("git %v: %v", args, err)
		}
		return strings.TrimSpace(out)
	}
	if _, err := worktree.Output(ctx, "git", []string{"init", "--bare", "-b", "main", originDir}); err != nil {
		t.Fatal(err)
	}
	if _, err := worktree.Output(ctx, "git", []string{"clone", originDir, localDir}); err != nil {
		t.Fatal(err)
	}
	runGit(localDir, "checkout", "-B", "main")
	if err := os.WriteFile(filepath.Join(localDir, "a.txt"), []byte("v1\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	runGit(localDir, "add", "-A")
	runGit(localDir, "commit", "-m", "c1")
	if err := os.WriteFile(filepath.Join(localDir, "a.txt"), []byte("v2\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	runGit(localDir, "add", "-A")
	runGit(localDir, "commit", "-m", "c2")
	runGit(localDir, "push", "-u", "origin", "main")

	// Shallow file:// clone mimics --depth 1 --single-branch from remote HTTPS.
	if _, err := worktree.Output(worktree.WithNetworkTimeout(ctx, worktree.MaxNetworkTimeout), "git", []string{
		"clone", "--single-branch", "--depth", "1", "--branch", "main", "--", "file://" + originDir, shallowDir,
	}); err != nil {
		t.Fatalf("shallow clone: %v", err)
	}
	baseSHA := runGit(shallowDir, "rev-parse", "HEAD")
	runGit(shallowDir, "checkout", "-B", "world/ep-shallow-1", baseSHA)
	if err := os.WriteFile(filepath.Join(shallowDir, "a.txt"), []byte("v3 from shallow cloud\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	runGit(shallowDir, "add", "-A")
	runGit(shallowDir, "commit", "-m", "cloud change")

	bundlePath := filepath.Join(root, "diff.bundle")
	info, err := cloudrunner.CreateBundle(ctx, shallowDir, baseSHA, "world/ep-shallow-1", bundlePath)
	if err != nil {
		t.Fatalf("CreateBundle from shallow clone: %v", err)
	}
	raw, err := os.ReadFile(bundlePath)
	if err != nil {
		t.Fatal(err)
	}
	unbundled, err := cloudrunner.VerifyAndUnbundle(ctx, localDir, raw, info.BundleSHA256, baseSHA, "world/ep-shallow-1")
	if err != nil {
		t.Fatalf("VerifyAndUnbundle into full local repo: %v", err)
	}
	if unbundled.HeadSHA != info.HeadSHA || len(unbundled.ChangedFiles) != 1 || unbundled.ChangedFiles[0] != "a.txt" {
		t.Fatalf("unexpected unbundled result: %+v", unbundled)
	}
}

func TestBuildRemoteAgentArgvAndEnvWithWorld(t *testing.T) {
	baseReq := RemoteAgentRequest{
		Model:             "gpt-5.4",
		WorkDir:           "/tmp/ws/ep1",
		TaskMD:            "Fix the bug.",
		WorldMCPAddr:      "127.0.0.1:41234",
		WorldSessionToken: "0123456789abcdef0123456789abcdef0123456789abcdef0123456789abcdef",
		WorldContext:      "Use workspace-checkpoint before edits.",
		HMACKeyEnv:        defaultCloudHMACKeyEnv,
	}

	// Codex: keeps --dangerously-bypass-approvals-and-sandbox (Phase 1 native bash)
	// AND attaches mcp_servers.world.* flags.
	codexReq := baseReq
	codexReq.Agent = "codex"
	codexArgv, err := buildRemoteAgentArgvWithWorld(codexReq, "")
	if err != nil {
		t.Fatalf("codex argv: %v", err)
	}
	joinedCodex := strings.Join(codexArgv, " ")
	for _, want := range []string{
		"--dangerously-bypass-approvals-and-sandbox",
		"mcp_servers.world.url=http://127.0.0.1:41234/mcp/",
		"mcp_servers.world.bearer_token_env_var=WORLD_SESSION",
		"mcp_servers.world.required=true",
		"mcp_servers.world.default_tools_approval_mode=approve",
		"developer_instructions=",
	} {
		if !strings.Contains(joinedCodex, want) {
			t.Fatalf("codex argv missing %q: %v", want, codexArgv)
		}
	}
	if strings.Contains(joinedCodex, "shell_tool") {
		t.Fatalf("Phase 1 codex argv should keep native shell enabled, got: %v", codexArgv)
	}

	// Claude: keeps bypassPermissions + adds --mcp-config and --append-system-prompt.
	claudeReq := baseReq
	claudeReq.Agent = "claude"
	claudeReq.Model = "claude-sonnet-4-6"
	claudeArgv, err := buildRemoteAgentArgvWithWorld(claudeReq, "/tmp/claude-world.mcp.json")
	if err != nil {
		t.Fatalf("claude argv: %v", err)
	}
	joinedClaude := strings.Join(claudeArgv, " ")
	for _, want := range []string{"--permission-mode bypassPermissions", "--mcp-config /tmp/claude-world.mcp.json", "--append-system-prompt"} {
		if !strings.Contains(joinedClaude, want) {
			t.Fatalf("claude argv missing %q: %v", want, claudeArgv)
		}
	}

	// Oma: adds --mcp <file> and model.
	omaReq := baseReq
	omaReq.Agent = "oma"
	omaReq.Model = "claude-haiku-5-5"
	omaArgv, err := buildRemoteAgentArgvWithWorld(omaReq, "/tmp/oma-world-mcp.json")
	if err != nil {
		t.Fatalf("oma argv: %v", err)
	}
	joinedOma := strings.Join(omaArgv, " ")
	if !strings.Contains(joinedOma, "--mcp /tmp/oma-world-mcp.json") || !strings.Contains(joinedOma, "-m claude-haiku-5-5") {
		t.Fatalf("unexpected oma argv: %v", omaArgv)
	}

	// Agy: keeps --dangerously-skip-permissions; env gets WORLD_SESSION + WORLD_AGY_MCP_READY.
	agyReq := baseReq
	agyReq.Agent = "agy"
	env := buildRemoteAgentEnv([]string{
		"PATH=/usr/bin",
		defaultCloudHMACKeyEnv + "=supersecret",
		"GITHUB_TOKEN=ghp_1234567890abcdef",
	}, agyReq, "/tmp/agy.ready")
	envMap := map[string]string{}
	for _, kv := range env {
		k, v, ok := strings.Cut(kv, "=")
		if ok {
			envMap[k] = v
		}
	}
	if envMap["WORLD_SESSION"] != baseReq.WorldSessionToken {
		t.Fatalf("WORLD_SESSION missing or wrong")
	}
	if envMap["WORLD_ADDR"] != "http://127.0.0.1:41234" || envMap["WORLD_MCP_URL"] != "http://127.0.0.1:41234/mcp/" {
		t.Fatalf("WORLD_ADDR/WORLD_MCP_URL wrong: %+v", envMap)
	}
	if envMap["WORLD_AGY_MCP_READY"] != "/tmp/agy.ready" {
		t.Fatalf("WORLD_AGY_MCP_READY wrong: %q", envMap["WORLD_AGY_MCP_READY"])
	}
	if _, leaked := envMap[defaultCloudHMACKeyEnv]; leaked {
		t.Fatal("HMAC key leaked into agent env")
	}
	if _, leaked := envMap["GITHUB_TOKEN"]; leaked {
		t.Fatal("GITHUB_TOKEN leaked into agent env")
	}
}

func TestRemoteSidecarGrantsIncludeCheckpointsAndHistory(t *testing.T) {
	grants := remoteSidecarGrants([]cloudrunner.RequestGrant{{Set: "se-tools", Budget: 800}}, true)
	seen := map[string]int64{}
	for _, g := range grants {
		seen[g.Effect+"@"+g.Scope] = g.Budget
	}
	for _, want := range []string{
		"Workspace.Read@worktree",
		"Workspace.Write@worktree",
		"Workspace.Delete@worktree",
		"Workspace.Read@episode",
		"Workspace.Read@history",
		"Ailang.Check@worktree",
		"Ailang.Run@worktree",
		"Ailang.Discover@worktree",
		"Ailang.CLI@worktree",
		"Workspace.Exec@worktree",
	} {
		if seen[want] < 800 {
			t.Fatalf("missing or under-budgeted grant %s (got %d, want >= 800)", want, seen[want])
		}
	}
}

func TestStageAgyCloudPluginAndCleanup(t *testing.T) {
	repoDir := t.TempDir()
	cleanup, err := stageAgyCloudPlugin(repoDir, "127.0.0.1:41235", "world ctx")
	if err != nil {
		t.Fatalf("stageAgyCloudPlugin: %v", err)
	}
	pluginDir := filepath.Join(repoDir, ".agents", "plugins", "ailang-world")
	for _, rel := range []string{"plugin.json", "mcp_config.json", "hooks.json", "ready.sh", "rules/AGENTS.md"} {
		if _, err := os.Stat(filepath.Join(pluginDir, rel)); err != nil {
			t.Fatalf("expected staged plugin file %s: %v", rel, err)
		}
	}
	// Ensure no blocking PreToolUse gate was staged (Phase 1 keeps native shell usable).
	hooksBytes, err := os.ReadFile(filepath.Join(pluginDir, "hooks.json"))
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(hooksBytes), "PreToolUse") {
		t.Fatalf("Phase 1 Cloud Run agy plugin must not block native tools with PreToolUse: %s", hooksBytes)
	}
	cleanup()
	if _, err := os.Stat(filepath.Join(repoDir, ".agents")); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("cleanup left .agents behind: err=%v", err)
	}
}

func TestEpisodeRunRemoteWithWorldSidecarReportAndOutbox(t *testing.T) {
	originDir, baseSHA := initLocalOriginRepoForRemoteTest(t)
	hmacKey := []byte("0123456789abcdef0123456789abcdef")
	t.Setenv(defaultCloudHMACKeyEnv, string(hmacKey))

	epID := "sched-20261230t180000z-cafebabe"
	targetBranch := "world/" + epID
	req := cloudrunner.EpisodeRequest{
		Schema:        cloudrunner.RequestSchema,
		EpisodeID:     epID,
		ScheduleID:    "ailang-backlog",
		PresetName:    "ailang-cloud",
		PresetSHA256:  strings.Repeat("d", 64),
		RepoURL:       originDir,
		BaseBranch:    "dev",
		BaseSHA:       baseSHA,
		TargetBranch:  targetBranch,
		Agent:         "codex",
		Model:         "gpt-5.4",
		TaskMD:        "Update README.md and send a follow-up to daneel.",
		OutboxInboxes: []string{"user", "daneel", "aipla"},
		DeadlineUnix:  time.Now().Add(10 * time.Minute).Unix(),
		ResultURI:     "gs://sunholo-world-episodes/episodes/" + epID + "/result.json",
	}
	if _, err := cloudrunner.SignRequest(&req, hmacKey); err != nil {
		t.Fatalf("SignRequest: %v", err)
	}
	reqFile := filepath.Join(t.TempDir(), "request.json")
	rawReq, _ := json.MarshalIndent(req, "", "  ")
	if err := os.WriteFile(reqFile, rawReq, 0o600); err != nil {
		t.Fatal(err)
	}
	outDir := filepath.Join(t.TempDir(), "out")

	// Mock loopback daemon serving GET /v1/episodes/<ep>/report.
	reportCalled := false
	sidecarClosed := false
	loopbackSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodGet && r.URL.Path == "/v1/episodes/"+epID+"/report" {
			reportCalled = true
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(`{
				"schema": "world/episode-report/v1",
				"episode": "` + epID + `",
				"total_calls": 9,
				"calls_by_tool": {
					"workspace-checkpoint": 2,
					"workspace-checkpoint-diff": 1,
					"ailang-read": 3,
					"ailang-check": 2,
					"ailang-verify": 1
				},
				"plan_refusals": {"count": 1},
				"handler_refusals": {"count": 0},
				"first_at": "2026-12-30T18:00:05Z",
				"last_at": "2026-12-30T18:02:10Z"
			}`))
			return
		}
		http.NotFound(w, r)
	}))
	defer loopbackSrv.Close()

	fakeToken := strings.Repeat("a", 64)
	var gotAgentReq RemoteAgentRequest
	var wasLinkedWorktree bool
	deps := defaultRemoteRunnerDeps()
	deps.sidecar = RemoteWorldSidecarFunc(func(_ context.Context, cfg RemoteSidecarConfig) (*RemoteWorldSession, error) {
		wasLinkedWorktree = worktree.IsLinked(cfg.RepoDir)
		return &RemoteWorldSession{
			EpisodeID:    cfg.EpisodeID,
			Addr:         strings.TrimPrefix(loopbackSrv.URL, "http://"),
			BaseURL:      loopbackSrv.URL,
			SessionToken: fakeToken,
			ProfileName:  "cloud-container",
			Commands:     []string{"git-status", "go-test"},
			Close: func() error {
				sidecarClosed = true
				return nil
			},
		}, nil
	})
	deps.agentExec = RemoteAgentExecFunc(func(_ context.Context, r RemoteAgentRequest) (RemoteAgentOutcome, error) {
		gotAgentReq = r
		// Edit a repo file AND write .world-outbox.jsonl (which must be extracted & stripped).
		if err := os.WriteFile(filepath.Join(r.WorkDir, "README.md"), []byte("# Demo\ninitial line\ncloud mcp edit\n"), 0o644); err != nil {
			return RemoteAgentOutcome{ExitCode: 1}, err
		}
		outboxContent := strings.Join([]string{
			`{"inbox":"daneel","title":"Follow-up","body":"Please schedule next benchmark (token ` + fakeToken + `)"}`,
			`not-valid-json`,
			`{"inbox":"aipla","title":"Auth update","body":"Realm ready for testing"}`,
		}, "\n") + "\n"
		if err := os.WriteFile(filepath.Join(r.WorkDir, remoteOutboxFilename), []byte(outboxContent), 0o600); err != nil {
			return RemoteAgentOutcome{ExitCode: 1}, err
		}
		return RemoteAgentOutcome{ExitCode: 0, SummaryMD: "Done with token " + fakeToken}, nil
	})

	var stdout, stderr bytes.Buffer
	code := runEpisodeRunRemoteWithDeps(
		[]string{"--request", reqFile, "--out-dir", outDir, "--world-mcp"},
		&stdout, &stderr, deps,
	)
	if code != exitOK {
		t.Fatalf("run-remote --world-mcp exit %d (stdout=%q stderr=%q)", code, stdout.String(), stderr.String())
	}
	if !wasLinkedWorktree {
		t.Fatal("expected sidecar repoDir to be a linked git worktree")
	}
	if !reportCalled || !sidecarClosed {
		t.Fatalf("expected reportCalled=%v and sidecarClosed=%v to both be true", reportCalled, sidecarClosed)
	}
	if gotAgentReq.WorldMCPAddr == "" || gotAgentReq.WorldSessionToken != fakeToken {
		t.Fatalf("agent did not receive World MCP session details: %+v", gotAgentReq)
	}
	for _, wantHint := range []string{"workspace-checkpoint", "workspace-restore", "workspace-checkpoint-diff", "world-status", "world-history", ".world-outbox.jsonl"} {
		if !strings.Contains(gotAgentReq.TaskMD, wantHint) {
			t.Fatalf("agent TaskMD missing %q awareness hint:\n%s", wantHint, gotAgentReq.TaskMD)
		}
	}

	resBytes, err := os.ReadFile(filepath.Join(outDir, "result.json"))
	if err != nil {
		t.Fatalf("read result.json: %v", err)
	}
	var res cloudrunner.EpisodeResult
	if err := json.Unmarshal(resBytes, &res); err != nil {
		t.Fatalf("unmarshal result.json: %v", err)
	}
	if err := cloudrunner.VerifyResult(&res, hmacKey); err != nil {
		t.Fatalf("VerifyResult failed: %v", err)
	}
	if strings.Contains(res.SummaryMD, fakeToken) {
		t.Fatalf("session token leaked into SummaryMD: %q", res.SummaryMD)
	}
	if res.WorldReport == nil || res.WorldReport.TotalCalls != 9 || res.WorldReport.CheckCalls != 2 || res.WorldReport.VerifyCalls != 1 || res.WorldReport.PlanRefusals != 1 {
		t.Fatalf("unexpected world_report in result.json: %+v", res.WorldReport)
	}
	if len(res.OutboxMessages) != 2 {
		t.Fatalf("outbox_messages len = %d, want 2: %+v", len(res.OutboxMessages), res.OutboxMessages)
	}
	if res.OutboxMessages[0].Inbox != "daneel" || strings.Contains(res.OutboxMessages[0].Body, fakeToken) || !strings.Contains(res.OutboxMessages[0].Body, "[REDACTED]") {
		t.Fatalf("unexpected first outbox message: %+v", res.OutboxMessages[0])
	}
	if res.OutboxMessages[1].Inbox != "aipla" || res.OutboxMessages[1].Title != "Auth update" {
		t.Fatalf("unexpected second outbox message: %+v", res.OutboxMessages[1])
	}

	// Verify .world-outbox.jsonl was STRIPPED and is NOT in ChangedFiles or diff.bundle!
	for _, f := range res.ChangedFiles {
		if strings.Contains(f, remoteOutboxFilename) {
			t.Fatalf(".world-outbox.jsonl leaked into ChangedFiles: %v", res.ChangedFiles)
		}
	}
	if len(res.ChangedFiles) != 1 || res.ChangedFiles[0] != "README.md" {
		t.Fatalf("ChangedFiles = %v, want [README.md]", res.ChangedFiles)
	}

	// Verify --no-world-mcp suppresses sidecar even when CLOUD_RUN_JOB is set.
	t.Setenv("CLOUD_RUN_JOB", "ailang-agent-executor-codex-go")
	sidecarInvoked := false
	deps.sidecar = RemoteWorldSidecarFunc(func(context.Context, RemoteSidecarConfig) (*RemoteWorldSession, error) {
		sidecarInvoked = true
		return nil, errors.New("must not be called")
	})
	deps.agentExec = RemoteAgentExecFunc(func(_ context.Context, r RemoteAgentRequest) (RemoteAgentOutcome, error) {
		if r.WorldMCPAddr != "" {
			return RemoteAgentOutcome{ExitCode: 1}, errors.New("expected empty WorldMCPAddr with --no-world-mcp")
		}
		return RemoteAgentOutcome{ExitCode: 0, SummaryMD: "native only"}, nil
	})
	outDir2 := filepath.Join(t.TempDir(), "out2")
	stdout.Reset()
	stderr.Reset()
	if code := runEpisodeRunRemoteWithDeps([]string{"--request", reqFile, "--out-dir", outDir2, "--no-world-mcp"}, &stdout, &stderr, deps); code != exitOK {
		t.Fatalf("--no-world-mcp failed: exit %d stderr=%q", code, stderr.String())
	}
	if sidecarInvoked {
		t.Fatal("sidecar was invoked despite --no-world-mcp")
	}
}

func TestBootstrapRemoteSidecarStoreMultiLineVersion(t *testing.T) {
	// 1. Always-run unit check: multi-line `ailang --version` output must be normalized
	// by daemon.BootstrapEpoch so EpochsForInterpreter resolves epoch 1.
	dir := t.TempDir()
	fakeAilang := filepath.Join(dir, "ailang")
	script := "#!/bin/sh\ncat <<'EOF'\nAILANG v1.10.0\nCommit: b543a07\nFull:   b543a07daf30dbc2bda38051d20f548ab19cd024\nBuilt:  2026-12-30_00:00:00\n\nThe AI-First Programming Language\nEOF\n"
	if err := os.WriteFile(fakeAilang, []byte(script), 0o755); err != nil {
		t.Fatalf("write fake ailang: %v", err)
	}
	dbPath := filepath.Join(dir, "world.db")
	credPath := filepath.Join(dir, "credentials.db")
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	err := bootstrapRemoteSidecarStore(ctx, dbPath, credPath, fakeAilang)
	if err != nil && strings.Contains(err.Error(), "nominated by no epoch") {
		t.Fatalf("BootstrapEpoch failed to normalize multi-line version: %v", err)
	}

	// 2. If a real ailang binary is available on PATH (e.g. local Studio / CI real-binary gate),
	// verify full end-to-end bootstrapRemoteSidecarStore compiles and publishes all embedded se-tools.
	realAilang, lookErr := exec.LookPath("ailang")
	if lookErr != nil {
		return
	}
	dir2 := t.TempDir()
	ctx2, cancel2 := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel2()
	if err := bootstrapRemoteSidecarStore(ctx2, filepath.Join(dir2, "world.db"), filepath.Join(dir2, "credentials.db"), realAilang); err != nil {
		t.Fatalf("bootstrapRemoteSidecarStore with real ailang (%s) failed: %v", realAilang, err)
	}
}
