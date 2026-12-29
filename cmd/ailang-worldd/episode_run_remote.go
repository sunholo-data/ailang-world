package main

// `ailang-worldd episode run-remote` executes a signed Cloud Run episode
// request inside an ephemeral container with zero world.db access and zero git
// push credentials (w-cloud-run-executors M2, D1=A):
//
//  1. Load and HMAC-verify request.json (from gs:// or local file).
//  2. Clone req.RepoURL read-only (disabling origin push URL), pin base_sha,
//     and check out req.TargetBranch.
//  3. Run the requested headless agent CLI (codex, agy, claude, pi) with a
//     wall deadline derived from req.DeadlineUnix.
//  4. Auto-commit any uncommitted workspace edits locally (read-only remote
//     confinement), create a verified git bundle (`diff.bundle`), upload it to
//     GCS (or --out-dir), and upload a signed result.json so the World control
//     plane can verify guardrails and deliver.

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/sunholo-data/ailang-world/host/agentrun"
	"github.com/sunholo-data/ailang-world/host/childenv"
	"github.com/sunholo-data/ailang-world/host/cloudrunner"
	"github.com/sunholo-data/ailang-world/host/verbs"
	"github.com/sunholo-data/ailang-world/host/worktree"
)

const (
	defaultCloudHMACKeyEnv      = "WORLD_CLOUD_HMAC_KEY"
	defaultRemoteEpisodeTimeout = time.Hour
	maxRemoteFailureLineLen     = 240
	maxRemoteSummaryBytes       = 16 << 10
	maxRemoteAgentOutputBytes   = 64 << 10
	maxRemoteStderrLogBytes     = 4 << 10
)

const episodeRunRemoteHelp = `usage: ailang-worldd episode run-remote --request <gs://... | /path/to/request.json> [--work-dir <dir>] [--hmac-key-env WORLD_CLOUD_HMAC_KEY] [--out-dir <dir>]

In-container executor for Cloud Run Job episodes (w-cloud-run-executors M2).
Verifies the HMAC-signed EpisodeRequest, clones the repository read-only (never
pushes), runs the requested headless agent, packages commits into a verified
git bundle (diff.bundle), and uploads a signed result.json.

  --request <uri|path>   GCS URI (gs://...) or local path to signed request.json
                         (defaults to $WORLD_EPISODE_URI if omitted)
  --work-dir <dir>       scratch working directory (default temporary directory)
  --hmac-key-env <name>  environment variable holding the HMAC-SHA256 signing key
                         (default WORLD_CLOUD_HMAC_KEY; fails closed if unset)
  --out-dir <dir>        write diff.bundle and result.json locally instead of
                         uploading to GCS (for local and offline test runs)
`

var (
	envNameRe   = regexp.MustCompile(`^[A-Za-z_][A-Za-z0-9_]*$`)
	secretRedRe = regexp.MustCompile(`(?i)(bearer\s+[A-Za-z0-9._~+/=-]{8,}|sk-[A-Za-z0-9_-]{12,}|gh[pousr]_[A-Za-z0-9_]{12,}|AIza[0-9A-Za-z_-]{16,}|xox[baprs]-[0-9A-Za-z-]{10,}|AKIA[0-9A-Z]{16}|-----BEGIN [A-Z ]*PRIVATE KEY-----[\s\S]*?-----END [A-Z ]*PRIVATE KEY-----)`)
)

// RemoteAgentRequest describes a headless agent invocation inside run-remote.
type RemoteAgentRequest struct {
	Agent      string
	Model      string
	WorkDir    string
	TaskFile   string
	TaskMD     string
	Deadline   time.Time
	HMACKeyEnv string
}

// RemoteAgentOutcome captures the exit code and bounded output from a remote agent.
type RemoteAgentOutcome struct {
	ExitCode    int
	SummaryMD   string
	FailureLine string
}

// RemoteAgentExec abstracts invoking the headless coding agent inside the container.
type RemoteAgentExec interface {
	Run(ctx context.Context, req RemoteAgentRequest) (RemoteAgentOutcome, error)
}

// RemoteAgentExecFunc adapts a function into a RemoteAgentExec.
type RemoteAgentExecFunc func(ctx context.Context, req RemoteAgentRequest) (RemoteAgentOutcome, error)

// Run invokes f(ctx, req).
func (f RemoteAgentExecFunc) Run(ctx context.Context, req RemoteAgentRequest) (RemoteAgentOutcome, error) {
	return f(ctx, req)
}

type remoteRunnerDeps struct {
	agentExec   RemoteAgentExec
	httpClient  *http.Client
	tokenSource cloudrunner.TokenSource
	gcsBase     string
	now         func() time.Time
}

func defaultRemoteRunnerDeps() remoteRunnerDeps {
	return remoteRunnerDeps{
		agentExec:   cliRemoteAgentExec{},
		httpClient:  &http.Client{Timeout: 60 * time.Second},
		tokenSource: cloudrunner.NewDefaultTokenSource(),
		gcsBase:     cloudrunner.DefaultGCSBase,
		now:         time.Now,
	}
}

type cliRemoteAgentExec struct {
	stderr io.Writer
}

func (e cliRemoteAgentExec) Run(ctx context.Context, req RemoteAgentRequest) (RemoteAgentOutcome, error) {
	argv, err := buildRemoteAgentArgv(req.Agent, req.Model, req.TaskFile, req.TaskMD)
	if err != nil {
		return RemoteAgentOutcome{ExitCode: 1, FailureLine: err.Error()}, err
	}
	binPath, err := exec.LookPath(argv[0])
	if err != nil {
		return RemoteAgentOutcome{ExitCode: 127, FailureLine: fmt.Sprintf("agent CLI %q not found on PATH", argv[0])}, err
	}
	argv[0] = binPath

	timeout := time.Until(req.Deadline)
	if req.Deadline.IsZero() {
		timeout = defaultRemoteEpisodeTimeout
	}
	if timeout <= 0 {
		return RemoteAgentOutcome{ExitCode: 124, FailureLine: "episode deadline already expired"}, context.DeadlineExceeded
	}

	logDir, err := os.MkdirTemp("", "world-remote-agent-log-*")
	if err != nil {
		return RemoteAgentOutcome{ExitCode: 1, FailureLine: err.Error()}, err
	}
	defer func() { _ = os.RemoveAll(logDir) }()

	outFile, err := os.OpenFile(filepath.Join(logDir, "stdout.log"), os.O_CREATE|os.O_RDWR|os.O_TRUNC, 0o600)
	if err != nil {
		return RemoteAgentOutcome{ExitCode: 1, FailureLine: err.Error()}, err
	}
	defer func() { _ = outFile.Close() }()
	errFile, err := os.OpenFile(filepath.Join(logDir, "stderr.log"), os.O_CREATE|os.O_RDWR|os.O_TRUNC, 0o600)
	if err != nil {
		return RemoteAgentOutcome{ExitCode: 1, FailureLine: err.Error()}, err
	}
	defer func() { _ = errFile.Close() }()

	env := applyAgentLaunchEnv(scrubRemoteAgentEnv(os.Environ(), req.HMACKeyEnv), req.Agent, req.WorkDir, req.Model)
	res, runErr := agentrun.Run(ctx, argv, req.WorkDir, env, outFile, errFile, timeout)
	stdoutText := readFileTailBounded(outFile.Name(), maxRemoteAgentOutputBytes)
	stderrText := readFileTailBounded(errFile.Name(), maxRemoteAgentOutputBytes)

	if runErr != nil || res.ExitCode != 0 {
		code := res.ExitCode
		if code == 0 {
			code = 1
		}
		var hmacKey []byte
		keyEnv := strings.TrimSpace(req.HMACKeyEnv)
		if keyEnv == "" {
			keyEnv = defaultCloudHMACKeyEnv
		}
		if envVal := strings.TrimSpace(os.Getenv(keyEnv)); envVal != "" {
			hmacKey = []byte(envVal)
		}
		if tail := sanitizeRemoteStderrTail(stderrText, hmacKey, maxRemoteStderrLogBytes); tail != "" {
			errOut := e.stderr
			if errOut == nil {
				errOut = os.Stderr
			}
			fmt.Fprintf(errOut, "ailang-worldd episode run-remote: agent %s exited %d; stderr tail:\n%s\n", req.Agent, code, tail)
		}
		failMsg := extractNonWarningLine(stderrText)
		if failMsg == "" {
			failMsg = extractNonWarningLine(stdoutText)
		}
		if failMsg == "" {
			failMsg = firstNonEmptyLine(stderrText)
		}
		if failMsg == "" {
			failMsg = firstNonEmptyLine(stdoutText)
		}
		if failMsg == "" && runErr != nil {
			failMsg = runErr.Error()
		}
		if failMsg == "" {
			failMsg = fmt.Sprintf("agent %s exited %d (%s)", req.Agent, code, res.Reason)
		}
		return RemoteAgentOutcome{
			ExitCode:    code,
			SummaryMD:   clipRemoteSummary(stdoutText),
			FailureLine: failMsg,
		}, runErr
	}

	return RemoteAgentOutcome{
		ExitCode:  0,
		SummaryMD: clipRemoteSummary(stdoutText),
	}, nil
}

func scrubRemoteAgentEnv(environ []string, hmacKeyEnv string) []string {
	blocked := map[string]bool{
		defaultCloudHMACKeyEnv:     true,
		"GITHUB_TOKEN":             true,
		"GH_TOKEN":                 true,
		"AILANG_CHILD_GIT_APP_KEY": true,
		"AILANG_REGISTRY_URL":      true,
		"OPENAI_API_KEY":           true,
		"OPENROUTER_API_KEY":       true,
	}
	if k := strings.TrimSpace(hmacKeyEnv); k != "" {
		blocked[k] = true
	}
	scrubbed := childenv.Scrubbed(environ)
	kept := make([]string, 0, len(scrubbed))
	for _, kv := range scrubbed {
		key, _, ok := strings.Cut(kv, "=")
		if ok && blocked[key] {
			continue
		}
		kept = append(kept, kv)
	}
	return kept
}

func buildRemoteAgentArgv(agent, model, taskFile, taskMD string) ([]string, error) {
	prompt := strings.TrimSpace(taskMD)
	if taskFile != "" && prompt == "" {
		prompt = "Follow the instructions in " + taskFile
	}
	switch strings.ToLower(strings.TrimSpace(agent)) {
	case "codex":
		// Inside the ephemeral Cloud Run container (zero push/publish/HMAC creds),
		// the container itself is the external sandbox; bypass nested Landlock/bwrap
		// and approval prompts so codex exec can edit files and run tests.
		argv := []string{"codex", "exec", "--dangerously-bypass-approvals-and-sandbox", "--skip-git-repo-check", "--ephemeral"}
		if m := strings.TrimSpace(model); m != "" {
			argv = append(argv, "-m", m)
		}
		return append(argv, prompt), nil
	case "claude":
		argv := []string{"claude", "-p", prompt, "--permission-mode", "bypassPermissions", "--no-session-persistence"}
		if m := strings.TrimSpace(model); m != "" {
			argv = append(argv, "--model", m)
		}
		return argv, nil
	case "agy":
		argv := []string{"agy", "-p", prompt, "--dangerously-skip-permissions", "--print-timeout", "0s"}
		if m := strings.TrimSpace(model); m != "" {
			argv = append(argv, "--model", m)
		}
		return argv, nil
	case "oma":
		argv := []string{"oma"}
		if m := strings.TrimSpace(model); m != "" {
			argv = append(argv, "-m", m)
		}
		return append(argv, "--", prompt), nil
	case "motoko":
		return []string{"motoko", "--headless", prompt}, nil
	case "pi":
		argv := []string{"pi", "-p", prompt}
		if m := strings.TrimSpace(model); m != "" {
			argv = append(argv, "--model", m)
		}
		return argv, nil
	default:
		return nil, fmt.Errorf("unsupported remote agent %q (want codex, agy, claude, oma, motoko, or pi)", agent)
	}
}

func runEpisodeRunRemote(args []string, stdout, stderr io.Writer) int {
	return runEpisodeRunRemoteWithDeps(args, stdout, stderr, defaultRemoteRunnerDeps())
}

func runEpisodeRunRemoteWithDeps(args []string, stdout, stderr io.Writer, deps remoteRunnerDeps) int {
	fs := flag.NewFlagSet("ailang-worldd episode run-remote", flag.ContinueOnError)
	fs.SetOutput(stderr)
	fs.Usage = func() {}

	requestPath := fs.String("request", "", "gs:// URI or local file path to signed request.json (default $WORLD_EPISODE_URI)")
	workDirFlag := fs.String("work-dir", "", "working directory for repository clone and scratch files")
	hmacKeyEnv := fs.String("hmac-key-env", defaultCloudHMACKeyEnv, "environment variable name holding HMAC-SHA256 signing key")
	outDirFlag := fs.String("out-dir", "", "local directory to write diff.bundle and result.json instead of uploading to GCS")

	positional, err := verbs.ParseInterleaved(fs, args)
	if err != nil {
		if errors.Is(err, flag.ErrHelp) {
			fmt.Fprint(stdout, episodeRunRemoteHelp)
			return exitOK
		}
		fmt.Fprint(stderr, episodeRunRemoteHelp)
		return exitUsage
	}
	fail := func(code int, format string, a ...any) int {
		fmt.Fprintf(stderr, "ailang-worldd episode run-remote: "+format+"\n", a...)
		return code
	}
	if len(positional) != 0 {
		fmt.Fprint(stderr, episodeRunRemoteHelp)
		return exitUsage
	}

	reqSource := strings.TrimSpace(*requestPath)
	if reqSource == "" {
		reqSource = strings.TrimSpace(os.Getenv("WORLD_EPISODE_URI"))
	}
	if reqSource == "" {
		return fail(exitUsage, "--request is required (or set WORLD_EPISODE_URI)")
	}

	keyEnvName := strings.TrimSpace(*hmacKeyEnv)
	if !envNameRe.MatchString(keyEnvName) {
		return fail(exitUsage, "invalid --hmac-key-env %q", keyEnvName)
	}
	hmacKey := []byte(strings.TrimSpace(os.Getenv(keyEnvName)))
	if len(hmacKey) == 0 {
		return fail(exitFatal, "HMAC signing key env %s is unset or empty (failing closed)", keyEnvName)
	}

	if deps.now == nil {
		deps.now = time.Now
	}
	if deps.httpClient == nil {
		deps.httpClient = &http.Client{Timeout: 60 * time.Second}
	}
	if deps.tokenSource == nil {
		deps.tokenSource = cloudrunner.NewDefaultTokenSource()
	}
	if strings.TrimSpace(deps.gcsBase) == "" {
		deps.gcsBase = cloudrunner.DefaultGCSBase
	}
	if deps.agentExec == nil {
		deps.agentExec = cliRemoteAgentExec{}
	}

	// Whole-command budget via cli.go's single budgetContext helper.
	ctx, cancel := budgetContext(4 * time.Hour)
	defer cancel()

	// 1. Load and HMAC-verify EpisodeRequest.
	req, err := loadAndVerifyEpisodeRequest(ctx, reqSource, hmacKey, deps)
	if err != nil {
		return fail(exitFatal, "%v", err)
	}

	// Prepare working directory (clean up auto-created temp dir on exit).
	workDir := strings.TrimSpace(*workDirFlag)
	autoWorkDir := false
	if workDir == "" {
		workDir, err = os.MkdirTemp("", "world-remote-"+sanitizeTempSlug(req.EpisodeID)+"-*")
		if err != nil {
			return fail(exitFatal, "create work dir: %v", err)
		}
		autoWorkDir = true
	} else {
		workDir, err = filepath.Abs(workDir)
		if err != nil {
			return fail(exitUsage, "resolve --work-dir: %v", err)
		}
		if err := os.MkdirAll(workDir, 0o700); err != nil {
			return fail(exitFatal, "create --work-dir: %v", err)
		}
	}
	if autoWorkDir {
		defer func() { _ = os.RemoveAll(workDir) }()
	}

	outDir := strings.TrimSpace(*outDirFlag)
	if outDir != "" {
		outDir, err = filepath.Abs(outDir)
		if err != nil {
			return fail(exitUsage, "resolve --out-dir: %v", err)
		}
		if err := os.MkdirAll(outDir, 0o700); err != nil {
			return fail(exitFatal, "create --out-dir: %v", err)
		}
	}

	startedAt := deps.now().UTC()
	execName := strings.TrimSpace(os.Getenv("CLOUD_RUN_EXECUTION"))
	result := cloudrunner.EpisodeResult{
		Schema:        cloudrunner.ResultSchema,
		EpisodeID:     req.EpisodeID,
		ExecutionName: execName,
		StartedAt:     startedAt.Format(time.RFC3339),
	}

	publishResult := func(res *cloudrunner.EpisodeResult) (string, error) {
		res.FinishedAt = deps.now().UTC().Format(time.RFC3339)
		if res.FailureLine != "" {
			res.FailureLine = sanitizeRemoteFailureLine(res.FailureLine, hmacKey)
		}
		if _, err := cloudrunner.SignResult(res, hmacKey); err != nil {
			return "", fmt.Errorf("sign result.json: %w", err)
		}
		raw, err := json.MarshalIndent(res, "", "  ")
		if err != nil {
			return "", fmt.Errorf("marshal result.json: %w", err)
		}
		raw = append(raw, '\n')
		if outDir != "" {
			dest := filepath.Join(outDir, "result.json")
			if err := writeFileAtomic0600(dest, raw); err != nil {
				return "", fmt.Errorf("write %s: %w", dest, err)
			}
			return dest, nil
		}
		bucket, objPath, err := cloudrunner.ParseGCSURI(req.ResultURI)
		if err != nil {
			return "", fmt.Errorf("invalid request result_uri %q: %w", req.ResultURI, err)
		}
		tok, err := deps.tokenSource.Token(ctx)
		if err != nil {
			return "", fmt.Errorf("acquire GCP token for result upload: %w", err)
		}
		uri, err := cloudrunner.UploadGCSBytes(ctx, deps.httpClient, tok, deps.gcsBase, bucket, objPath, "application/json", raw)
		if err != nil {
			return "", fmt.Errorf("upload result.json: %w", err)
		}
		return uri, nil
	}

	recordFailureAndPublish := func(exitCode int, msg string) int {
		if exitCode == 0 {
			exitCode = 1
		}
		result.ExitCode = exitCode
		result.Outcome = "failed"
		result.FailureLine = sanitizeRemoteFailureLine(msg, hmacKey)
		dest, pubErr := publishResult(&result)
		if pubErr != nil {
			return fail(exitFatal, "%s (additionally failed to upload result.json: %v)", result.FailureLine, pubErr)
		}
		fmt.Fprintf(stdout, "episode %s failed (exit %d); signed result written to %s\n", req.EpisodeID, exitCode, dest)
		return exitFatal
	}

	// 2. Validate request git parameters & clone repo read-only.
	if err := validateRemoteRequestFields(req); err != nil {
		return recordFailureAndPublish(1, err.Error())
	}

	repoDir := filepath.Join(workDir, "repo")
	baseSHA, err := cloneAndPinRemoteRepo(ctx, req, repoDir)
	if err != nil {
		return recordFailureAndPublish(1, err.Error())
	}
	result.BaseSHA = baseSHA

	// 3. Write task.md outside the git checkout so it never dirties the repo.
	taskFile := filepath.Join(workDir, "task.md")
	if err := writeFileAtomic0600(taskFile, []byte(req.TaskMD)); err != nil {
		return recordFailureAndPublish(1, fmt.Sprintf("write task file: %v", err))
	}

	// 4. Compute agent deadline from req.DeadlineUnix and invoke agent.
	var deadline time.Time
	if req.DeadlineUnix > 0 {
		deadline = time.Unix(req.DeadlineUnix, 0).UTC()
		if !deadline.After(deps.now().UTC()) {
			return recordFailureAndPublish(124, "request deadline already expired before agent launch")
		}
	} else {
		deadline = deps.now().UTC().Add(defaultRemoteEpisodeTimeout)
	}
	agentCtx, agentCancel := context.WithDeadline(ctx, deadline)
	outcome, agentErr := deps.agentExec.Run(agentCtx, RemoteAgentRequest{
		Agent:      req.Agent,
		Model:      req.Model,
		WorkDir:    repoDir,
		TaskFile:   taskFile,
		TaskMD:     req.TaskMD,
		Deadline:   deadline,
		HMACKeyEnv: keyEnvName,
	})
	agentCancel()

	if agentErr != nil || outcome.ExitCode != 0 {
		msg := strings.TrimSpace(outcome.FailureLine)
		if msg == "" && agentErr != nil {
			msg = agentErr.Error()
		}
		if msg == "" {
			msg = fmt.Sprintf("agent %s failed with exit code %d", req.Agent, outcome.ExitCode)
		}
		result.SummaryMD = clipRemoteSummary(outcome.SummaryMD)
		return recordFailureAndPublish(outcome.ExitCode, msg)
	}

	// 5. Stage & commit any uncommitted changes locally (never pushing!).
	if err := commitDirtyRemoteRepo(ctx, repoDir, req); err != nil {
		return recordFailureAndPublish(1, err.Error())
	}

	// 6. Create verified git bundle & upload (or write to --out-dir).
	bundleWorkPath := filepath.Join(workDir, "diff.bundle")
	bundleInfo, err := cloudrunner.CreateBundle(ctx, repoDir, baseSHA, req.TargetBranch, bundleWorkPath)
	if err != nil {
		return recordFailureAndPublish(1, fmt.Sprintf("create git bundle: %v", err))
	}
	result.BaseSHA = bundleInfo.BaseSHA
	result.HeadSHA = bundleInfo.HeadSHA

	if !bundleInfo.Empty {
		bundleBytes, err := os.ReadFile(bundleInfo.BundlePath)
		if err != nil {
			return recordFailureAndPublish(1, fmt.Sprintf("read created bundle: %v", err))
		}
		var bundleURI string
		if outDir != "" {
			destBundle := filepath.Join(outDir, "diff.bundle")
			if err := writeFileAtomic0600(destBundle, bundleBytes); err != nil {
				return recordFailureAndPublish(1, fmt.Sprintf("write %s: %v", destBundle, err))
			}
			bundleURI = destBundle
		} else {
			bucket, _, err := cloudrunner.ParseGCSURI(req.ResultURI)
			if err != nil {
				return recordFailureAndPublish(1, fmt.Sprintf("parse result_uri bucket for bundle upload: %v", err))
			}
			tok, err := deps.tokenSource.Token(ctx)
			if err != nil {
				return recordFailureAndPublish(1, fmt.Sprintf("acquire GCP token for bundle upload: %v", err))
			}
			bundleObjPath := "world-episodes/" + req.EpisodeID + "/diff.bundle"
			bundleURI, err = cloudrunner.UploadGCSBytes(ctx, deps.httpClient, tok, deps.gcsBase, bucket, bundleObjPath, "application/octet-stream", bundleBytes)
			if err != nil {
				return recordFailureAndPublish(1, fmt.Sprintf("upload diff.bundle: %v", err))
			}
		}
		result.BundleURI = bundleURI
		result.BundleSHA256 = bundleInfo.BundleSHA256
		result.ChangedFiles = bundleInfo.ChangedFiles
		result.DiffLines = bundleInfo.DiffLines
	}

	result.ExitCode = 0
	result.Outcome = "ok"
	result.SummaryMD = clipRemoteSummary(outcome.SummaryMD)

	dest, err := publishResult(&result)
	if err != nil {
		return fail(exitFatal, "%v", err)
	}
	fmt.Fprintf(stdout, "episode %s completed; signed result written to %s\n", req.EpisodeID, dest)
	return exitOK
}

func loadAndVerifyEpisodeRequest(ctx context.Context, reqSource string, hmacKey []byte, deps remoteRunnerDeps) (*cloudrunner.EpisodeRequest, error) {
	var raw []byte
	if strings.HasPrefix(reqSource, "gs://") {
		tok, err := deps.tokenSource.Token(ctx)
		if err != nil {
			return nil, fmt.Errorf("acquire GCP token for request download: %w", err)
		}
		raw, err = cloudrunner.FetchGCSBytes(ctx, deps.httpClient, tok, deps.gcsBase, reqSource, cloudrunner.MaxResultBytes)
		if err != nil {
			return nil, fmt.Errorf("fetch request %s: %w", reqSource, err)
		}
	} else {
		f, err := os.Open(reqSource)
		if err != nil {
			return nil, fmt.Errorf("open request %s: %w", reqSource, err)
		}
		data, err := io.ReadAll(io.LimitReader(f, cloudrunner.MaxResultBytes+1))
		_ = f.Close()
		if err != nil {
			return nil, fmt.Errorf("read request %s: %w", reqSource, err)
		}
		if len(data) > cloudrunner.MaxResultBytes {
			return nil, fmt.Errorf("request %s exceeds %d bytes", reqSource, cloudrunner.MaxResultBytes)
		}
		raw = data
	}

	dec := json.NewDecoder(bytes.NewReader(raw))
	dec.DisallowUnknownFields()
	var req cloudrunner.EpisodeRequest
	if err := dec.Decode(&req); err != nil {
		return nil, fmt.Errorf("decode request.json: %w", err)
	}
	var trailing any
	if err := dec.Decode(&trailing); !errors.Is(err, io.EOF) {
		return nil, errors.New("unexpected trailing data in request.json")
	}
	if req.Schema != cloudrunner.RequestSchema {
		return nil, fmt.Errorf("unexpected request schema %q (want %q)", req.Schema, cloudrunner.RequestSchema)
	}
	if err := cloudrunner.VerifyRequest(&req, hmacKey); err != nil {
		return nil, fmt.Errorf("request HMAC verification failed: %w", err)
	}
	return &req, nil
}

func validateRemoteRequestFields(req *cloudrunner.EpisodeRequest) error {
	if _, err := cloudrunner.RequestObjectPath(req.EpisodeID); err != nil {
		return err
	}
	repoURL := strings.TrimSpace(req.RepoURL)
	if repoURL == "" || strings.HasPrefix(repoURL, "-") || !utf8.ValidString(repoURL) || strings.ContainsAny(repoURL, "\x00\r\n") {
		return fmt.Errorf("invalid repo_url %q", req.RepoURL)
	}
	if req.BaseBranch != "" {
		if strings.HasPrefix(req.BaseBranch, "-") || strings.ContainsAny(req.BaseBranch, " \t\r\n\x00") || strings.Contains(req.BaseBranch, "..") {
			return fmt.Errorf("invalid base_branch %q", req.BaseBranch)
		}
	}
	if req.BaseSHA != "" {
		if strings.HasPrefix(req.BaseSHA, "-") || strings.ContainsAny(req.BaseSHA, " \t\r\n\x00") || strings.Contains(req.BaseSHA, "..") {
			return fmt.Errorf("invalid base_sha %q", req.BaseSHA)
		}
	}
	if err := cloudrunner.ValidateTargetBranch(req.TargetBranch, false); err != nil {
		return err
	}
	return nil
}

func isRemoteNetworkRepoURL(repoURL string) bool {
	u := strings.ToLower(strings.TrimSpace(repoURL))
	return strings.HasPrefix(u, "https://") ||
		strings.HasPrefix(u, "http://") ||
		strings.HasPrefix(u, "ssh://") ||
		strings.HasPrefix(u, "git@")
}

func buildRemoteCloneArgs(req *cloudrunner.EpisodeRequest, repoDir string) []string {
	cloneArgs := []string{"clone", "--single-branch"}
	// Shallow tip clone speeds up asset-heavy remote repos (e.g. games with large
	// art history) while preserving baseSHA..HEAD for git bundle creation. When a
	// specific historical BaseSHA is requested, keep full history on the branch so
	// rev-parse can still resolve commits behind the current branch tip.
	if strings.TrimSpace(req.BaseSHA) == "" && isRemoteNetworkRepoURL(req.RepoURL) {
		cloneArgs = append(cloneArgs, "--depth", "1")
	}
	if b := strings.TrimSpace(req.BaseBranch); b != "" {
		cloneArgs = append(cloneArgs, "--branch", b)
	}
	return append(cloneArgs, "--", strings.TrimSpace(req.RepoURL), repoDir)
}

func cloneAndPinRemoteRepo(ctx context.Context, req *cloudrunner.EpisodeRequest, repoDir string) (string, error) {
	cloneCtx := worktree.WithNetworkTimeout(ctx, worktree.MaxNetworkTimeout)
	cloneArgs := buildRemoteCloneArgs(req, repoDir)
	if _, err := worktree.Output(cloneCtx, "git", cloneArgs); err != nil {
		return "", fmt.Errorf("git clone %s: %w", req.RepoURL, err)
	}

	// Defense-in-depth: disable pushing to origin inside the container checkout.
	_, _ = worktree.Output(ctx, "git", []string{"-C", repoDir, "remote", "set-url", "--push", "origin", "no_push"})

	var baseSHA string
	if reqBase := strings.TrimSpace(req.BaseSHA); reqBase != "" {
		out, err := worktree.Output(ctx, "git", []string{"-C", repoDir, "-c", "core.fsmonitor=false", "rev-parse", "--verify", reqBase + "^{commit}"})
		if err != nil {
			return "", fmt.Errorf("verify base_sha %q: %w", reqBase, err)
		}
		baseSHA = strings.TrimSpace(out)
	} else {
		out, err := worktree.Output(ctx, "git", []string{"-C", repoDir, "-c", "core.fsmonitor=false", "rev-parse", "--verify", "HEAD^{commit}"})
		if err != nil {
			return "", fmt.Errorf("resolve cloned HEAD: %w", err)
		}
		baseSHA = strings.TrimSpace(out)
	}

	if _, err := worktree.Output(ctx, "git", []string{"-C", repoDir, "-c", "core.fsmonitor=false", "checkout", "-B", req.TargetBranch, baseSHA}); err != nil {
		return "", fmt.Errorf("checkout target branch %s at %s: %w", req.TargetBranch, baseSHA, err)
	}
	return baseSHA, nil
}

func commitDirtyRemoteRepo(ctx context.Context, repoDir string, req *cloudrunner.EpisodeRequest) error {
	statusOut, err := worktree.Output(ctx, "git", []string{"-C", repoDir, "-c", "core.fsmonitor=false", "status", "--porcelain"})
	if err != nil {
		return fmt.Errorf("git status: %w", err)
	}
	if strings.TrimSpace(statusOut) == "" {
		return nil
	}
	if _, err := worktree.Output(ctx, "git", []string{"-C", repoDir, "-c", "core.fsmonitor=false", "add", "-A"}); err != nil {
		return fmt.Errorf("git add: %w", err)
	}
	sched := strings.TrimSpace(req.ScheduleID)
	if sched == "" {
		sched = "remote"
	}
	commitMsg := fmt.Sprintf(
		"mission(%s): episode %s\n\nWorld-Provenance: schedule=%s episode=%s preset=%s\n",
		sched, req.EpisodeID, sched, req.EpisodeID, req.PresetName,
	)
	if _, err := worktree.Output(ctx, "git", []string{
		"-C", repoDir,
		"-c", "core.fsmonitor=false",
		"-c", "core.hooksPath=/dev/null",
		"-c", "user.name=AILANG World Cloud Executor",
		"-c", "user.email=ailang-world@invalid",
		"commit", "-m", commitMsg,
	}); err != nil {
		return fmt.Errorf("git commit: %w", err)
	}
	return nil
}

func redactRemoteSecrets(raw string, hmacKey []byte) string {
	s := raw
	if len(hmacKey) >= 6 {
		s = strings.ReplaceAll(s, string(hmacKey), "[REDACTED]")
	}
	return secretRedRe.ReplaceAllString(s, "[REDACTED]")
}

func sanitizeRemoteStderrTail(raw string, hmacKey []byte, maxBytes int) string {
	s := strings.TrimSpace(raw)
	if s == "" || maxBytes <= 0 {
		return ""
	}
	s = redactRemoteSecrets(s, hmacKey)
	if len(s) > maxBytes {
		s = s[len(s)-maxBytes:]
		// Avoid starting on a UTF-8 continuation byte.
		for len(s) > 0 && !utf8.RuneStart(s[0]) {
			s = s[1:]
		}
	}
	return strings.TrimSpace(s)
}

func isBenignWarningLine(trimmed string) bool {
	return strings.HasPrefix(strings.ToLower(trimmed), "warning:")
}

// extractNonWarningLine returns the last non-empty line in s that is not a
// benign "warning:" line, or "" when none exists.
func extractNonWarningLine(s string) string {
	lines := strings.Split(s, "\n")
	for i := len(lines) - 1; i >= 0; i-- {
		trimmed := strings.TrimSpace(lines[i])
		if trimmed == "" || isBenignWarningLine(trimmed) {
			continue
		}
		return trimmed
	}
	return ""
}

// extractRemoteFailureLine selects the most informative error line from agent
// output, skipping benign leading "warning:" lines in favor of the last
// non-empty non-warning line, and falling back to firstNonEmptyLine when all
// lines are warnings.
func extractRemoteFailureLine(s string) string {
	if line := extractNonWarningLine(s); line != "" {
		return line
	}
	return firstNonEmptyLine(s)
}

func sanitizeRemoteFailureLine(raw string, hmacKey []byte) string {
	s := redactRemoteSecrets(strings.TrimSpace(raw), hmacKey)
	s = extractRemoteFailureLine(s)
	if len(s) > maxRemoteFailureLineLen {
		s = s[:maxRemoteFailureLineLen]
	}
	return s
}

func clipRemoteSummary(s string) string {
	s = strings.TrimSpace(s)
	if len(s) > maxRemoteSummaryBytes {
		s = s[:maxRemoteSummaryBytes]
	}
	return s
}

func firstNonEmptyLine(s string) string {
	for _, line := range strings.Split(s, "\n") {
		if trimmed := strings.TrimSpace(line); trimmed != "" {
			return trimmed
		}
	}
	return ""
}

func readFileTailBounded(path string, maxBytes int64) string {
	f, err := os.Open(path)
	if err != nil {
		return ""
	}
	defer func() { _ = f.Close() }()
	info, err := f.Stat()
	if err != nil {
		return ""
	}
	if info.Size() > maxBytes {
		_, _ = f.Seek(info.Size()-maxBytes, io.SeekStart)
	}
	b, _ := io.ReadAll(io.LimitReader(f, maxBytes))
	return string(b)
}

func sanitizeTempSlug(s string) string {
	var b strings.Builder
	for _, r := range s {
		if (r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z') || (r >= '0' && r <= '9') || r == '-' || r == '_' {
			b.WriteRune(r)
		}
		if b.Len() >= 24 {
			break
		}
	}
	if b.Len() == 0 {
		return "ep"
	}
	return b.String()
}

func writeFileAtomic0600(path string, data []byte) error {
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return err
	}
	tmp, err := os.CreateTemp(dir, ".tmp-*")
	if err != nil {
		return err
	}
	tmpPath := tmp.Name()
	if err := tmp.Chmod(0o600); err != nil {
		_ = tmp.Close()
		_ = os.Remove(tmpPath)
		return err
	}
	if _, err := tmp.Write(data); err != nil {
		_ = tmp.Close()
		_ = os.Remove(tmpPath)
		return err
	}
	if err := tmp.Close(); err != nil {
		_ = os.Remove(tmpPath)
		return err
	}
	if err := os.Rename(tmpPath, path); err != nil {
		_ = os.Remove(tmpPath)
		return err
	}
	return nil
}
