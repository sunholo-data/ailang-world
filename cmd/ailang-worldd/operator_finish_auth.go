package main

import (
	"context"
	"encoding/json"
	"fmt"
	"net"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"syscall"
	"time"

	"github.com/sunholo-data/ailang-world/host/worktree"
)

const operatorFinishRemedy = "repair PATH, GitHub login or Git credential helper in attended service-runner setup and re-run readiness"

var operatorFinishSHA = regexp.MustCompile(`^[0-9a-f]{40}$`)

type operatorGitHubAuth int

func (e operatorGitHubAuth) Error() string {
	return fmt.Sprintf("finish blocked: github-auth (readiness step %d); %s", int(e), operatorFinishRemedy)
}

type operatorFinishAuth struct {
	GH, Git, Repo, Remote, Home, Socket, Path, Helper string
}

// Require the first executable on the approved PATH to match its pin.
func operatorFinishTool(c runnerConfig, dirs []string, name string) string {
	for _, dir := range dirs {
		path := filepath.Join(dir, name)
		st, err := os.Stat(path)
		if err != nil || !st.Mode().IsRegular() || st.Mode().Perm()&0111 == 0 {
			continue
		}
		real, err := filepath.EvalSymlinks(path)
		if err == nil && runnerPath(c.Home, real, c.UID, false, 0) == nil &&
			c.Executables[real] != "" && serviceFileHash(real) == c.Executables[real] {
			return real
		}
		return ""
	}
	return ""
}

func planOperatorFinishAuth(c runnerConfig, remote string) (operatorFinishAuth, error) {
	repo, err := finishRepository(remote)
	if err != nil {
		return operatorFinishAuth{}, operatorGitHubAuth(6)
	}
	dirs := append(append([]string(nil), c.ToolDirs...), filepath.SplitList(runnerSystemPath)...)
	gh, git := operatorFinishTool(c, dirs, "gh"), operatorFinishTool(c, dirs, "git")
	if gh == "" || git == "" {
		return operatorFinishAuth{}, operatorGitHubAuth(2)
	}
	socket, helper := c.FinishSSHSocket, ""
	if strings.HasPrefix(remote, "https://") {
		socket = ""
		helper = "!" + shellQuote(gh) + " auth git-credential"
		if c.FinishHTTPSHelper == "osxkeychain" {
			path := operatorFinishTool(c, dirs, "git-credential-osxkeychain")
			if path == "" {
				return operatorFinishAuth{}, operatorGitHubAuth(6)
			}
			helper = "!" + shellQuote(path)
		}
	}
	if socket != "" {
		st, err := os.Lstat(socket)
		if err != nil || st.Mode()&os.ModeSocket == 0 || int(st.Sys().(*syscall.Stat_t).Uid) != c.UID {
			return operatorFinishAuth{}, operatorGitHubAuth(6)
		}
	}
	return operatorFinishAuth{gh, git, repo, remote, c.Home, socket, strings.Join(dirs, ":"), helper}, nil
}

// prepare is the runner's readiness probe. It also returns the label
// observation the V3 scope needs (CreateLabel: !hasLabel), read from the same
// pinned label lookup: an exact "ailang-world" name in gh's JSON list.
func (a operatorFinishAuth) prepare(ctx context.Context) (bool, error) {
	dispatch := a.dispatch()
	gh := func(args ...string) (string, bool) {
		out, err := dispatch.ghRun(ctx, a.Home, args...)
		return out, err == nil
	}
	if _, ok := gh("auth", "status", "--hostname", "github.com"); !ok {
		return false, operatorGitHubAuth(3)
	}
	listed, ok := gh("label", "list", "-R", a.Repo, "--search", "ailang-world", "--json", "name")
	var labels []struct {
		Name string `json:"name"`
	}
	if !ok || json.Unmarshal([]byte(listed), &labels) != nil || labels == nil {
		return false, operatorGitHubAuth(4)
	}
	hasLabel := false
	for _, label := range labels {
		hasLabel = hasLabel || label.Name == "ailang-world"
	}
	permission, ok := gh("repo", "view", a.Repo, "--json", "viewerPermission", "--jq", ".viewerPermission")
	if !ok || (permission != "WRITE" && permission != "MAINTAIN" && permission != "ADMIN") {
		return false, operatorGitHubAuth(5)
	}

	config, env, err := a.remoteBoundary(ctx)
	if err != nil {
		return false, err
	}
	args := append([]string{"--git-dir=/dev/null"}, config...)
	out, err := worktree.RunIsolated(ctx, a.Git, append(args, "ls-remote", "--symref", "--", a.Remote, "HEAD"), env, nil)
	fields := strings.Fields(out)
	if err != nil || len(fields) != 5 || fields[0] != "ref:" || !strings.HasPrefix(fields[1], "refs/heads/") ||
		fields[2] != "HEAD" || !operatorFinishSHA.MatchString(fields[3]) || fields[4] != "HEAD" {
		return false, operatorGitHubAuth(6)
	}
	return hasLabel, nil
}

// remoteBoundary is the runner's noninteractive Git credential boundary (design §11 E2): the
// leading -c options and the scrubbed environment of every remote Git call, readiness's
// ls-remote and (S11) the finish push and its exact remote-ref reads.
func (a operatorFinishAuth) remoteBoundary(ctx context.Context) ([]string, []string, error) {
	env := []string{"HOME=" + a.Home, "PATH=" + a.Path, "GH_PROMPT_DISABLED=1", "GIT_TERMINAL_PROMPT=0",
		"GIT_CONFIG_NOSYSTEM=1", "GIT_CONFIG_GLOBAL=/dev/null"}
	args := []string{"-c", "credential.interactive=never", "-c", "credential.helper="}
	if strings.HasPrefix(a.Remote, "https://") {
		return append(args, "-c", "credential.helper="+a.Helper), env, nil
	}
	if a.Socket != "" {
		conn, err := (&net.Dialer{Timeout: time.Second}).DialContext(ctx, "unix", a.Socket)
		if err != nil {
			return nil, nil, operatorGitHubAuth(6)
		}
		conn.Close()
		env = append(env, "SSH_AUTH_SOCK="+a.Socket)
	}
	return append(args, "-c", "core.sshCommand=/usr/bin/ssh -F /dev/null -o BatchMode=yes -o StrictHostKeyChecking=yes"), env, nil
}

func (a operatorFinishAuth) dispatch() *productionFinishDispatch {
	return &productionFinishDispatch{gh: a.GH, timeout: 10 * time.Second,
		env: []string{"HOME=" + a.Home, "PATH=" + a.Path, "GH_PROMPT_DISABLED=1", "GIT_TERMINAL_PROMPT=0"}}
}

func prepareOperatorFinish(ctx context.Context, c runnerConfig, remote string) (bool, error) {
	a, err := planOperatorFinishAuth(c, remote)
	if err != nil {
		return false, err
	}
	return a.prepare(ctx)
}
