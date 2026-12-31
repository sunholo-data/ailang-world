package daemon

import (
	"context"
	"fmt"
	"os"
	"strings"

	"github.com/sunholo-data/ailang-world/host/githubapp"
	"github.com/sunholo-data/ailang-world/host/worktree"
)

type githubTokenContextKey struct{}

func withGitHubToken(ctx context.Context, token string) context.Context {
	if strings.TrimSpace(token) == "" {
		return ctx
	}
	return context.WithValue(ctx, githubTokenContextKey{}, token)
}

func githubTokenFromContext(ctx context.Context) string {
	if ctx == nil {
		return ""
	}
	tok, _ := ctx.Value(githubTokenContextKey{}).(string)
	return tok
}

func (d *Daemon) githubAppClient() *githubapp.Client {
	if d == nil {
		return nil
	}
	return d.githubApp
}

// withRepoGitHubAuth resolves the repository's GitHub remote and, when a
// GitHub App config is present on disk and installed on that repository,
// returns a child context carrying a single-repository installation token.
//
// When no GitHub App config exists, this is a zero-cost no-op (no subprocesses).
func (d *Daemon) withRepoGitHubAuth(ctx context.Context, repoDir, remote string, write bool) (context.Context, error) {
	client := d.githubAppClient()
	if client == nil || !client.Configured() || strings.TrimSpace(repoDir) == "" {
		return ctx, nil
	}
	remote = strings.TrimSpace(remote)
	if remote == "" {
		remote = "origin"
	}
	if strings.HasPrefix(remote, "-") {
		return ctx, fmt.Errorf("invalid git remote %q", remote)
	}
	remoteURL, err := worktree.Output(ctx, "git", []string{"-C", repoDir, "remote", "get-url", remote})
	if err != nil {
		return ctx, nil
	}
	owner, repo, ok := githubapp.ParseGitHubRemote(remoteURL)
	if !ok {
		return ctx, nil
	}
	tok, minted, err := client.TokenForRepo(ctx, owner, repo, write)
	if err != nil {
		return ctx, err
	}
	if !minted || tok == "" {
		return ctx, nil
	}
	return withGitHubToken(ctx, tok), nil
}

// gitOutputWithAuth runs git through the bounded worktree seam, injecting a
// per-repo GitHub App installation token via GIT_CONFIG_* environment variables
// when present on ctx. When ctx carries no token, it delegates identically to
// worktree.Output.
func gitOutputWithAuth(ctx context.Context, args []string) (string, error) {
	if tok := githubTokenFromContext(ctx); tok != "" {
		env := githubapp.GitEnvWithToken(worktree.Env(os.Environ()), tok)
		return worktree.RunIsolated(ctx, "git", args, env, nil)
	}
	return worktree.Output(ctx, "git", args)
}

func ghEnvWithAuth(ctx context.Context, baseEnv []string) []string {
	if tok := githubTokenFromContext(ctx); tok != "" {
		return githubapp.GHEnvWithToken(baseEnv, tok)
	}
	return baseEnv
}
