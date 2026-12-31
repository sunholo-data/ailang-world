package daemon

import (
	"crypto/rand"
	"crypto/rsa"
	"crypto/x509"
	"encoding/base64"
	"encoding/json"
	"encoding/pem"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/sunholo-data/ailang-world/host/githubapp"
	"github.com/sunholo-data/ailang-world/host/worktree"
)

type ghAppRoundTripFunc func(*http.Request) (*http.Response, error)

func (f ghAppRoundTripFunc) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

func TestDaemonGitHubAppAuthMintsAndInjectsIntoGitAndGH(t *testing.T) {
	ctx := boundedTestContext(t)
	dir := t.TempDir()

	// Create a local git repo pointing origin at a cross-owner GitHub remote.
	repoDir := filepath.Join(dir, "TwilightGame")
	scheduleTestOK(t, os.MkdirAll(repoDir, 0o755))
	_, err := worktree.Output(ctx, "git", []string{"init", repoDir})
	scheduleTestOK(t, err)
	_, err = worktree.Output(ctx, "git", []string{"-C", repoDir, "remote", "add", "origin", "https://github.com/MarkEdmondson1234/TwilightGame.git"})
	scheduleTestOK(t, err)

	// Generate an RSA key and write a valid 0600 github-app.json config.
	key, err := rsa.GenerateKey(rand.Reader, 2048)
	scheduleTestOK(t, err)
	pemBytes := pem.EncodeToMemory(&pem.Block{
		Type:  "RSA PRIVATE KEY",
		Bytes: x509.MarshalPKCS1PrivateKey(key),
	})
	keyPath := filepath.Join(dir, "github-app.pem")
	scheduleTestOK(t, os.WriteFile(keyPath, pemBytes, 0o600))
	cfgPath := filepath.Join(dir, "github-app.json")
	cfgBytes, err := json.Marshal(githubapp.Config{
		Schema:         githubapp.Schema,
		AppID:          "999001",
		PrivateKeyPath: keyPath,
		APIBaseURL:     "https://api.github.test",
	})
	scheduleTestOK(t, err)
	scheduleTestOK(t, os.WriteFile(cfgPath, cfgBytes, 0o600))

	client := githubapp.NewClient(cfgPath)
	client.SetHTTPClient(&http.Client{
		Transport: ghAppRoundTripFunc(func(r *http.Request) (*http.Response, error) {
			switch {
			case r.Method == http.MethodGet && r.URL.Path == "/repos/MarkEdmondson1234/TwilightGame/installation":
				return &http.Response{
					StatusCode: http.StatusOK,
					Header:     http.Header{"Content-Type": []string{"application/json"}},
					Body:       io.NopCloser(strings.NewReader(`{"id":555123}`)),
				}, nil
			case r.Method == http.MethodPost && r.URL.Path == "/app/installations/555123/access_tokens":
				exp := time.Now().UTC().Add(time.Hour).Format(time.RFC3339)
				return &http.Response{
					StatusCode: http.StatusCreated,
					Header:     http.Header{"Content-Type": []string{"application/json"}},
					Body:       io.NopCloser(strings.NewReader(`{"token":"ghs_twilight_scoped_tok","expires_at":"` + exp + `"}`)),
				}, nil
			default:
				return &http.Response{
					StatusCode: http.StatusNotFound,
					Header:     http.Header{"Content-Type": []string{"application/json"}},
					Body:       io.NopCloser(strings.NewReader(`{"message":"not found"}`)),
				}, nil
			}
		}),
	})

	d := &Daemon{githubApp: client}
	authCtx, err := d.withRepoGitHubAuth(ctx, repoDir, "origin", true)
	scheduleTestOK(t, err)
	if got := githubTokenFromContext(authCtx); got != "ghs_twilight_scoped_tok" {
		t.Fatalf("githubTokenFromContext = %q, want ghs_twilight_scoped_tok", got)
	}

	// Verify runGH receives GH_TOKEN=<minted> and never the ambient PAT.
	binDir := t.TempDir()
	fakeGH := "#!/bin/sh\necho \"GH_TOKEN=$GH_TOKEN\"\necho \"GITHUB_TOKEN=$GITHUB_TOKEN\"\n"
	scheduleTestOK(t, os.WriteFile(filepath.Join(binDir, "gh"), []byte(fakeGH), 0o755))
	t.Setenv("PATH", binDir)
	t.Setenv("GH_TOKEN", "ambient_pat_should_be_scrubbed")
	t.Setenv("GITHUB_TOKEN", "ambient_pat2_should_be_scrubbed")

	out, err := runGH(authCtx, repoDir, "pr", "list")
	scheduleTestOK(t, err)
	outStr := string(out)
	if !strings.Contains(outStr, "GH_TOKEN=ghs_twilight_scoped_tok") {
		t.Fatalf("runGH output missing minted GH_TOKEN:\n%s", outStr)
	}
	if strings.Contains(outStr, "ambient_pat") {
		t.Fatalf("runGH leaked ambient PAT:\n%s", outStr)
	}

	// Verify gitOutputWithAuth injects the token via GIT_CONFIG_* env, never argv.
	// Use a real git config lookup inside the child process to prove git sees
	// the injected http.extraHeader and empty credential.helper.
	realPath := os.Getenv("PATH")
	t.Setenv("PATH", "/usr/bin:/bin:/opt/homebrew/bin:/usr/local/bin:"+realPath)
	gotHeader, err := gitOutputWithAuth(authCtx, []string{"-C", repoDir, "config", "--get", "http.https://github.com/.extraHeader"})
	scheduleTestOK(t, err)
	wantHeader := "AUTHORIZATION: basic " + base64.StdEncoding.EncodeToString([]byte("x-access-token:ghs_twilight_scoped_tok"))
	if strings.TrimSpace(gotHeader) != wantHeader {
		t.Fatalf("git http.extraHeader = %q, want %q", strings.TrimSpace(gotHeader), wantHeader)
	}

	// Verify unconfigured daemon is a zero-cost no-op.
	unconfigured := &Daemon{githubApp: githubapp.NewClient(filepath.Join(dir, "missing.json"))}
	noopCtx, err := unconfigured.withRepoGitHubAuth(ctx, repoDir, "origin", true)
	scheduleTestOK(t, err)
	if got := githubTokenFromContext(noopCtx); got != "" {
		t.Fatalf("expected empty token when unconfigured, got %q", got)
	}
}
