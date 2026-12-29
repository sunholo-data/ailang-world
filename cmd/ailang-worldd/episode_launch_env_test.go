package main

import (
	"path/filepath"
	"strings"
	"testing"

	"github.com/sunholo-data/ailang-world/host/childenv"
)

func TestLaunchChildEnvAllowlist(t *testing.T) {
	const (
		token     = "tok_session_secret_0123456789abcdef"
		oauthTok  = "sk-ant-oat01-claude-subscription-only"
		launchDir = "/tmp/launch/ep"
	)
	parent := []string{
		"PATH=/usr/local/bin:/usr/bin:/bin",
		"HOME=/tmp/home",
		"TMPDIR=/tmp/t",
		"LANG=en_US.UTF-8",
		"TERM=xterm-256color",
		"CLAUDE_CODE_OAUTH_TOKEN=" + oauthTok,
		"CLAUDE_CONFIG_DIR=/tmp/claude-cfg",
		"CODEX_HOME=/tmp/codex-home",
		"OPENAI_API_KEY=sk-openai-secret",
		"ANTHROPIC_API_KEY=sk-ant-api-secret",
		"GOOGLE_API_KEY=google-secret",
		"GEMINI_API_KEY=gemini-secret",
		"OPENROUTER_API_KEY=sk-or-secret",
		"AILANG_REGISTRY_API_KEY=reg-secret",
		"GH_TOKEN=ghp-secret",
		"GITHUB_TOKEN=ghp-secret2",
		"GIT_PAT=pat-secret",
		"WORLD_SESSION=stale-parent-session",
		"WORLD_AGY_MCP_READY=/tmp/stale-ready",
	}

	forbidden := []string{
		"OPENAI_API_KEY",
		"ANTHROPIC_API_KEY",
		"GOOGLE_API_KEY",
		"GEMINI_API_KEY",
		"OPENROUTER_API_KEY",
		"AILANG_REGISTRY_API_KEY",
		"GH_TOKEN",
		"GITHUB_TOKEN",
		"GIT_PAT",
	}

	for _, tc := range []struct {
		agent        string
		mode         string
		wantSession  bool
		wantOAuth    bool
		wantAgyReady bool
	}{
		{agent: "claude", mode: "headless", wantSession: false, wantOAuth: true},
		{agent: "claude", mode: "interactive", wantSession: true, wantOAuth: true},
		{agent: "codex", mode: "headless", wantSession: true, wantOAuth: false},
		{agent: "codex", mode: "interactive", wantSession: true, wantOAuth: false},
		{agent: "agy", mode: "headless", wantSession: true, wantOAuth: false, wantAgyReady: true},
		{agent: "agy", mode: "interactive", wantSession: true, wantOAuth: false},
		{agent: "oma", mode: "headless", wantSession: true, wantOAuth: false},
		{agent: "oma", mode: "interactive", wantSession: true, wantOAuth: false},
		{agent: "motoko", mode: "headless", wantSession: true, wantOAuth: false},
		{agent: "motoko", mode: "interactive", wantSession: true, wantOAuth: false},
	} {
		t.Run(tc.agent+"-"+tc.mode, func(t *testing.T) {
			env := launchChildEnv(parent, tc.agent, tc.mode, token, launchDir)
			for _, key := range forbidden {
				if val, ok := childenv.Lookup(env, key); ok {
					t.Errorf("%s=%q leaked into %s (%s)", key, val, tc.agent, tc.mode)
				}
			}
			for _, key := range []string{"PATH", "HOME", "TMPDIR", "LANG"} {
				want, _ := childenv.Lookup(parent, key)
				if got, ok := childenv.Lookup(env, key); !ok || got != want {
					t.Errorf("core var %s = (%q, %v), want (%q, true)", key, got, ok, want)
				}
			}
			gotOAuth, hasOAuth := childenv.Lookup(env, "CLAUDE_CODE_OAUTH_TOKEN")
			if tc.wantOAuth {
				if !hasOAuth || gotOAuth != oauthTok {
					t.Errorf("CLAUDE_CODE_OAUTH_TOKEN = (%q, %v), want (%q, true)", gotOAuth, hasOAuth, oauthTok)
				}
			} else if hasOAuth {
				t.Errorf("CLAUDE_CODE_OAUTH_TOKEN=%q leaked to %s", gotOAuth, tc.agent)
			}
			gotSession, hasSession := childenv.Lookup(env, "WORLD_SESSION")
			if tc.wantSession {
				if !hasSession || gotSession != token {
					t.Errorf("WORLD_SESSION = (%q, %v), want (%q, true)", gotSession, hasSession, token)
				}
			} else if hasSession {
				t.Errorf("WORLD_SESSION=%q unexpectedly set for %s (%s)", gotSession, tc.agent, tc.mode)
			}
			gotReady, hasReady := childenv.Lookup(env, "WORLD_AGY_MCP_READY")
			wantReady := filepath.Join(launchDir, ".agents", ".world-mcp-ready")
			if tc.wantAgyReady {
				if !hasReady || gotReady != wantReady {
					t.Errorf("WORLD_AGY_MCP_READY = (%q, %v), want (%q, true)", gotReady, hasReady, wantReady)
				}
			} else if hasReady {
				t.Errorf("WORLD_AGY_MCP_READY=%q unexpectedly set for %s (%s)", gotReady, tc.agent, tc.mode)
			}
		})
	}

	// Defense in depth: an allowlisted var whose value contains the session token
	// must never carry the token into headless claude.
	tainted := []string{"HOME=/tmp/home", "TERM=prefix-" + token + "-suffix"}
	got := launchChildEnv(tainted, "claude", "headless", token, launchDir)
	if _, ok := childenv.Lookup(got, "TERM"); ok {
		t.Fatalf("allowlisted var containing token survived: %v", got)
	}

	// Verify episode-pinned harness env overrides (WORKDIR/MODEL for motoko, OMA_MODEL for oma).
	motokoEnv := applyAgentLaunchEnv([]string{"PATH=/usr/bin", "WORKDIR=/stale", "MODEL=stale-model"}, "motoko", "/worktrees/ep-1", "openrouter/anthropic/claude-haiku-4.5")
	if v, ok := childenv.Lookup(motokoEnv, "WORKDIR"); !ok || v != "/worktrees/ep-1" {
		t.Fatalf("motoko WORKDIR = (%q, %v), want /worktrees/ep-1", v, ok)
	}
	if v, ok := childenv.Lookup(motokoEnv, "MODEL"); !ok || v != "openrouter/anthropic/claude-haiku-4.5" {
		t.Fatalf("motoko MODEL = (%q, %v), want openrouter/anthropic/claude-haiku-4.5", v, ok)
	}
	omaEnv := applyAgentLaunchEnv([]string{"PATH=/usr/bin", "OMA_MODEL=stale"}, "oma", "/worktrees/ep-1", "claude-haiku-5-5")
	if v, ok := childenv.Lookup(omaEnv, "OMA_MODEL"); !ok || v != "claude-haiku-5-5" {
		t.Fatalf("oma OMA_MODEL = (%q, %v), want claude-haiku-5-5", v, ok)
	}
}

func TestLaunchEpisodeEnvAllowlistEndToEnd(t *testing.T) {
	plantedSecrets := map[string]string{
		"OPENAI_API_KEY":          "sk-openai-planted",
		"ANTHROPIC_API_KEY":       "sk-ant-planted",
		"GEMINI_API_KEY":          "gemini-planted",
		"OPENROUTER_API_KEY":      "sk-or-planted",
		"AILANG_REGISTRY_API_KEY": "reg-planted",
		"GH_TOKEN":                "ghp-planted",
	}
	const claudeOAuth = "sk-ant-oat01-planted-oauth"

	for _, agent := range []string{"claude", "codex", "agy"} {
		t.Run(agent, func(t *testing.T) {
			f := newLaunchFixture(t, agent)
			for k, v := range plantedSecrets {
				t.Setenv(k, v)
			}
			t.Setenv("CLAUDE_CODE_OAUTH_TOKEN", claudeOAuth)
			t.Setenv("TMPDIR", filepath.Join(f.root, "tmp"))
			t.Setenv("LANG", "en_US.UTF-8")

			if code, out, errOut := f.run(); code != 0 {
				t.Fatalf("launch %s failed (%d): %s %s", agent, code, out, errOut)
			}
			rawEnv := f.contents(filepath.Join(f.facts, "env"))
			childLines := strings.Split(strings.TrimRight(rawEnv, "\n"), "\n")

			for k, v := range plantedSecrets {
				if got, ok := childenv.Lookup(childLines, k); ok {
					t.Errorf("%s child saw %s=%q", agent, k, got)
				}
				if strings.Contains(rawEnv, v) {
					t.Errorf("%s child env contained planted value for %s", agent, k)
				}
			}

			gotOAuth, hasOAuth := childenv.Lookup(childLines, "CLAUDE_CODE_OAUTH_TOKEN")
			if agent == "claude" {
				if !hasOAuth || gotOAuth != claudeOAuth {
					t.Errorf("claude child CLAUDE_CODE_OAUTH_TOKEN = (%q, %v), want (%q, true)", gotOAuth, hasOAuth, claudeOAuth)
				}
			} else if hasOAuth {
				t.Errorf("%s child unexpectedly saw CLAUDE_CODE_OAUTH_TOKEN=%q", agent, gotOAuth)
			}

			for _, core := range []string{"PATH", "HOME", "TMPDIR", "LANG"} {
				if val, ok := childenv.Lookup(childLines, core); !ok || val == "" {
					t.Errorf("%s child missing core var %s (got %q, %v)", agent, core, val, ok)
				}
			}

			gotSession, hasSession := childenv.Lookup(childLines, "WORLD_SESSION")
			if agent == "claude" {
				if hasSession {
					t.Errorf("headless claude child unexpectedly saw WORLD_SESSION=%q", gotSession)
				}
			} else if !hasSession || gotSession != f.token {
				t.Errorf("%s child WORLD_SESSION = (%q, %v), want (%q, true)", agent, gotSession, hasSession, f.token)
			}
		})
	}
}
