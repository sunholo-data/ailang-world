package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"syscall"
	"time"

	"github.com/sunholo-data/ailang-world/host/acp"
	"github.com/sunholo-data/ailang-world/host/agentrun"
	"github.com/sunholo-data/ailang-world/host/verbs"
)

type acpLaunchOptions struct {
	enabled bool
	cmd     string
}

func (o acpLaunchOptions) active(p launchPreset) bool {
	return o.enabled || strings.TrimSpace(o.cmd) != "" || (p.Launch != nil && p.Launch.Protocol == "acp")
}

// resolveACPCommand resolves the executable path and argv for an ACP harness.
// When explicitCmd is non-empty, it is split with verbs.Split and its first
// token is resolved via PATH/Abs/EvalSymlinks. Otherwise the default ACP
// command for agent is used:
//   - agy    -> <agy> acp --stdio
//   - claude -> <claude> acp
//   - codex  -> <codex> acp
//   - oma    -> <oma> --acp --mcp-only
func resolveACPCommand(agent, explicitCmd string) (string, []string, error) {
	return resolveACPCommandWithModel(agent, explicitCmd, "")
}

// resolveACPCommandWithModel resolves the ACP harness command and appends
// agent-specific model flags when explicitCmd is empty and model is set.
func resolveACPCommandWithModel(agent, explicitCmd, model string) (string, []string, error) {
	if trimmed := strings.TrimSpace(explicitCmd); trimmed != "" {
		parts, err := verbs.Split(trimmed)
		if err != nil {
			return "", nil, presetRefusal(fmt.Sprintf("invalid --acp-cmd %q: %v", explicitCmd, err), "ACP command must be valid shell-quoted argv", "pass a valid executable and arguments to --acp-cmd")
		}
		if len(parts) == 0 {
			return "", nil, presetRefusal("empty --acp-cmd", "ACP command requires an executable", "pass a command to --acp-cmd or omit it to use the agent default")
		}
		path, err := exec.LookPath(parts[0])
		if err == nil {
			path, err = filepath.Abs(path)
		}
		if err == nil {
			path, err = filepath.EvalSymlinks(path)
		}
		if err != nil {
			return "", nil, presetRefusal(fmt.Sprintf("ACP command %q is missing or not executable (F10)", parts[0]), "ACP launch requires an executable harness binary", "install "+parts[0]+" or pass an explicit path to --acp-cmd")
		}
		return path, parts[1:], nil
	}

	if agent == "motoko" {
		return "", nil, presetRefusal("motoko does not yet support ACP launch", "motoko currently runs in headless mode (motoko --headless) without a native --acp server", "drop --acp (and launch.protocol: \"acp\") to run motoko headless, or pass --acp-cmd")
	}

	bin, err := launchBinary(agent)
	if err != nil {
		return "", nil, err
	}
	switch agent {
	case "agy":
		return bin, []string{"acp", "--stdio"}, nil
	case "claude":
		return bin, []string{"acp"}, nil
	case "codex":
		return bin, []string{"acp"}, nil
	case "oma":
		args := []string{"--acp", "--mcp-only"}
		if m := strings.TrimSpace(model); m != "" {
			args = append(args, "-m", m)
		}
		return bin, args, nil
	default:
		return "", nil, presetRefusal("unknown agent "+agent, "ACP launch supports claude, codex, agy and oma", "choose claude, codex, agy or oma, or pass --acp-cmd")
	}
}

// worldMCPServerConfig builds the stdio MCP server descriptor passed
// synchronously to ACP session/new so World tools are attached before turn 1.
func worldMCPServerConfig(selfBinary, addr, token string) acp.MCPServerConfig {
	base := addr
	if !strings.HasPrefix(base, "http://") && !strings.HasPrefix(base, "https://") {
		base = "http://" + base
	}
	return acp.MCPServerConfig{
		Name:    worldMCPServer,
		Command: selfBinary,
		Args:    []string{"mcp-stdio", "--addr", base},
		Env: []acp.EnvVariable{
			{Name: "WORLD_SESSION", Value: token},
		},
	}
}

type acpRunConfig struct {
	Agent            string
	Cwd              string
	MCPServers       []acp.MCPServerConfig
	Prompt           string
	TranscriptWriter io.Writer
	Now              func() time.Time
}

type acpRunResult struct {
	SessionID  string
	StopReason string
	Canceled   bool
}

type syncWriter struct {
	mu sync.Mutex
	w  io.Writer
}

func (s *syncWriter) Write(p []byte) (int, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.w.Write(p)
}

func writeACPUserTurn(w io.Writer, nowFn func() time.Time, sessionID, text string) error {
	if w == nil || text == "" {
		return nil
	}
	if nowFn == nil {
		nowFn = time.Now
	}
	evt := acp.TranscriptEvent{
		Type:      acp.TranscriptEventType,
		Timestamp: nowFn().UTC().Format(time.RFC3339Nano),
		SessionID: sessionID,
		Update: acp.SessionUpdate{
			SessionUpdate: acp.UpdateUserMessageChunk,
			Content: &acp.ContentBlock{
				Type: "text",
				Text: text,
			},
		},
	}
	b, err := json.Marshal(evt)
	if err != nil {
		return err
	}
	_, err = w.Write(append(b, '\n'))
	return err
}

// runACPClient executes the strict ACP episode lifecycle over an already
// connected Client:
//  1. initialize (fs=false, terminal=false)
//  2. session/new (cwd + World mcpServers synchronously)
//  3. write canonical user_message_chunk transcript record
//  4. session/prompt (sending session/cancel on ctx cancellation)
func runACPClient(ctx context.Context, client *acp.Client, cfg acpRunConfig) (acpRunResult, error) {
	if _, err := client.Initialize(ctx); err != nil {
		return acpRunResult{}, fmt.Errorf("acp initialize: %w", err)
	}
	sess, err := client.NewSession(ctx, cfg.Cwd, cfg.MCPServers)
	if err != nil {
		return acpRunResult{}, fmt.Errorf("acp session/new: %w", err)
	}
	if err := writeACPUserTurn(cfg.TranscriptWriter, cfg.Now, sess.SessionID, cfg.Prompt); err != nil {
		return acpRunResult{SessionID: sess.SessionID}, fmt.Errorf("acp write user turn: %w", err)
	}
	promptRes, promptErr := client.Prompt(ctx, sess.SessionID, cfg.Prompt)
	if promptErr != nil {
		if ctx.Err() != nil {
			cancelCtx, cancel := budgetContext(2 * time.Second)
			defer cancel()
			_ = client.Cancel(cancelCtx, sess.SessionID)
			return acpRunResult{SessionID: sess.SessionID, Canceled: true}, promptErr
		}
		return acpRunResult{SessionID: sess.SessionID}, fmt.Errorf("acp session/prompt: %w", promptErr)
	}
	return acpRunResult{
		SessionID:  sess.SessionID,
		StopReason: promptRes.StopReason,
	}, nil
}

// runACPEpisode launches an ACP harness via acp.StartStdio (which routes
// through host/agentrun.StartWorkerStdio with a scrubbed environment and
// dedicated process group), drives the full ACP lifecycle, streams canonical
// acp.session_update JSONL events to cfg.TranscriptWriter, and reaps the
// subprocess cleanly on exit or cancellation.
func runACPEpisode(ctx context.Context, bin string, args []string, cfg acpRunConfig, stderr io.Writer) (acpRunResult, agentrun.Result, error) {
	var tw io.Writer
	if cfg.TranscriptWriter != nil {
		tw = &syncWriter{w: cfg.TranscriptWriter}
	}
	var omit []string
	if cfg.Agent != "claude" {
		omit = []string{"CLAUDE_CODE_OAUTH_TOKEN"}
	}
	client, cmd, err := acp.StartStdio(bin, args, stderr, acp.Options{
		OmitEnv:          omit,
		TranscriptWriter: tw,
		PermissionPolicy: acp.WorldOnlyPermissionPolicy,
		Now:              cfg.Now,
	})
	if err != nil {
		return acpRunResult{}, agentrun.Result{ExitCode: -1, Reason: "exit"}, err
	}

	runCfg := cfg
	runCfg.TranscriptWriter = tw
	acpRes, runErr := runACPClient(ctx, client, runCfg)
	closeErr := client.Close()

	waitDone := make(chan error, 1)
	go func() { waitDone <- cmd.Wait() }()

	var waitErr error
	grace := time.NewTimer(5 * time.Second)
	defer grace.Stop()
	select {
	case waitErr = <-waitDone:
	case <-grace.C:
		if cmd.Process != nil {
			_ = syscall.Kill(-cmd.Process.Pid, syscall.SIGKILL)
		}
		waitErr = <-waitDone
	}
	if cmd.Process != nil {
		_ = syscall.Kill(-cmd.Process.Pid, syscall.SIGKILL)
	}

	res := agentrun.Result{ExitCode: 0, Reason: "exit"}
	if cmd.ProcessState != nil {
		res.ExitCode = cmd.ProcessState.ExitCode()
	}
	if acpRes.Canceled {
		if errors.Is(ctx.Err(), context.DeadlineExceeded) {
			res.Reason = "timeout"
		} else {
			res.Reason = "signal"
		}
		return acpRes, res, closeErr
	}
	// An ACP harness can exit 0 after a failed or unfinished turn. Such a run must
	// not be stored as a clean exit: the scheduler would deliver it as ok work.
	if runErr != nil {
		res.Reason = "error"
		return acpRes, res, errors.Join(runErr, closeErr)
	}
	if acpRes.StopReason != "end_turn" {
		res.Reason = "incomplete"
		return acpRes, res, errors.Join(fmt.Errorf("acp turn did not complete: stop reason %q", acpRes.StopReason), closeErr)
	}
	var exitErr *exec.ExitError
	if waitErr != nil && !errors.As(waitErr, &exitErr) {
		res.Reason = "error"
		return acpRes, res, errors.Join(closeErr, waitErr)
	}
	return acpRes, res, closeErr
}
