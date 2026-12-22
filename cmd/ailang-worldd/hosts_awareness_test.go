package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/sunholo-data/ailang-world/host/toolprobe"
)

func TestWorldContextAndStatusline(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	if err := os.MkdirAll(filepath.Join(home, ".claude"), 0700); err != nil {
		t.Fatal(err)
	}
	// The command proves that the original stdin is forwarded.
	settings := `{"statusLine":{"command":"cat"}}`
	if err := os.WriteFile(filepath.Join(home, ".claude", "settings.json"), []byte(settings), 0600); err != nil {
		t.Fatal(err)
	}
	dir, bin := hostsLauncherFixture(t)
	// hostsLauncherFixture supplies a different HOME; generate again with our settings.
	t.Setenv("HOME", home)
	// The scripts call the ailang-worldd that ran hosts init; here, the fake below.
	prev := hostsWorlddPath
	hostsWorlddPath = func() string { return filepath.Join(bin, "ailang-worldd") }
	t.Cleanup(func() { hostsWorlddPath = prev })
	if code, out := hostsInitTest(t, dir, "--replace"); code != 0 {
		t.Fatalf("%d: %s", code, out)
	}
	fake := "#!/bin/sh\n[ \"$FAKE_CODE\" = 0 ] || exit \"$FAKE_CODE\"\nprintf '%s\\n' " + shellQuote(`{"episode":"w223d","worktree":"/work/w223d","secondsLeft":3661,"git":{"base":"abcdef0123456789","base_date":"2026-10-28T09:00:00Z","base_subject":"base fixture","behind":3,"ahead":0,"dirty":false},"addr":"http://127.0.0.1:47330","review":"http://localhost:7123/surface#review/w223d","review_local":true,"grants":[{"effect":"Workspace.Read","left":9,"budget":10}]}`) + "\n"
	if err := os.WriteFile(filepath.Join(bin, "ailang-worldd"), []byte(fake), 0700); err != nil {
		t.Fatal(err)
	}
	invoke := func(name, code string) string {
		t.Helper()
		ctx, cancel := budgetContext(5 * time.Second)
		defer cancel()
		input := filepath.Join(t.TempDir(), "stdin")
		if err := os.WriteFile(input, []byte("quota-input"), 0600); err != nil {
			t.Fatal(err)
		}
		// toolprobe's output API has no stdin; a small fixture wrapper supplies it.
		wrapper := filepath.Join(t.TempDir(), "run")
		if err := os.WriteFile(wrapper, []byte("#!/bin/sh\nexec "+shellQuote(filepath.Join(dir, "bin", name))+" <"+shellQuote(input)+"\n"), 0700); err != nil {
			t.Fatal(err)
		}
		out, err := toolprobe.OutputEnv(ctx, wrapper, "", []string{
			"PATH=" + bin + ":" + os.Getenv("PATH"), "WORLD_SESSION=never-cache-this-token", "FAKE_CODE=" + code,
		})
		if err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		return string(out)
	}
	context := invoke("world-context", "0")
	for _, want := range []string{"inside AILANG World (confined)", "Base abcdef0 (2026-10-28T09:00:00Z, \"base fixture\") · dev is 3 commits ahead of it", "Episode w223d · worktree /work/w223d · session 1h1m", worldToolMap, "Grants left: Workspace.Read 9/10", worldOfflineBoundary, worldBoundary} {
		if !strings.Contains(context, want) {
			t.Fatalf("missing %q: %s", want, context)
		}
	}
	for _, tc := range []struct {
		git  string
		want string
	}{
		{`{"error":"local git metadata timed out (2s budget)"}`, "Base unknown: local git metadata timed out (2s budget)"},
		{`{"base":"abcdef0123456789","base_date":"date","base_subject":"subject","behind":3,"dirty":true}`, "dev is 3 commits ahead of it · worktree has uncommitted changes"},
		{"null", ""},
	} {
		body := `{"episode":"w223d","worktree":"/work/w223d","secondsLeft":3661,"addr":"http://127.0.0.1:47330","grants":[],"git":` + tc.git + `}`
		script := "#!/bin/sh\nprintf '%s\n' " + shellQuote(body) + "\n"
		if err := os.WriteFile(filepath.Join(bin, "ailang-worldd"), []byte(script), 0700); err != nil {
			t.Fatal(err)
		}
		got := invoke("world-context", "0")
		if (tc.want == "" && strings.Contains(got, "Base ")) || (tc.want != "" && !strings.Contains(got, tc.want)) || strings.Contains(got, "never-cache-this-token") {
			t.Fatal(got)
		}
	}
	const prefix = `You are working inside AILANG World (confined).
Episode w223d · worktree /work/w223d · session 1h1m left · daemon http://127.0.0.1:47330
Your only file and shell access is World's MCP tools:
  read/edit/write files -> ailang-read / ailang-edit / ailang-write / ailang-delete (paths relative to the worktree)
  run commands         -> workspace-exec, the exec profile's commands only (list them with the tool)
  AILANG               -> ailang-check / ailang-verify / ailang-run / ailang-cli; docs -> builtins-search / examples-search
  World skills         -> skill-list / skill-read (requires Ailang.Discover in scope skills)
  Episode context      -> episode-status / workspace-diff / world-status (requires Workspace.Read in scope episode)
  Long runs            -> workspace-exec-start / workspace-exec-collect (requires Workspace.ExecLong)
  Merged history       -> world-history (requires Workspace.Read in scope history)
Grants left:` + " \n" + `Every call is recorded. See it: http://127.0.0.1:7644/surface  ·  explain an entry: ailang-worldd why <entry>
`
	const suffix = "Offline boundary: confined episodes are offline and hold no GitHub or external API credentials (`gh`, `git push`, `curl`, and external APIs are unavailable by design). Do not invoke `gh` or network commands; if you need GitHub issue/PR context, ask the operator to provide it. Leave your changes in the worktree — the operator finishes the episode on the host (`episode finish`) to push the branch and open the PR.\nOut of budget or need a new grant? Say so; the operator mints it. Don't try to work around World.\n"
	const public = `,"review":"https://one.ts.net/surface#review/a%20b%2Bc"`
	const publicInsert = `Review: https://one.ts.net/surface#review/a%20b%2Bc
When your work is ready for review, end your final message with this link, including the marker if present, so the operator can finish it there.
`
	const localInsert = `Review: http://localhost:7123/surface#review/w223d (opens on the World machine only; no public --surface-origin is configured)
When your work is ready for review, end your final message with this link, including the marker if present, so the operator can finish it there.
`
	const unavailable = "Review: unavailable (this daemon does not supply a review link)\n"
	for _, tc := range []struct{ name, fields, insert string }{
		{"public", public, publicInsert}, {"public false", public + `,"review_local":false`, publicInsert},
		{"local", `,"review":"http://localhost:7123/surface#review/w223d","review_local":true`, localInsert},
		{"missing", "", unavailable}, {"null", `,"review":null`, unavailable}, {"empty", `,"review":"","review_local":true`, unavailable},
	} {
		body := `{"episode":"w223d","worktree":"/work/w223d","secondsLeft":3661,"addr":"http://127.0.0.1:47330","grants":[],"git":null` + tc.fields + "}"
		if err := os.WriteFile(filepath.Join(bin, "ailang-worldd"), []byte("#!/bin/sh\nprintf '%s\n' "+shellQuote(body)+"\n"), 0700); err != nil {
			t.Fatal(err)
		}
		if got := invoke("world-context", "0"); got != prefix+tc.insert+suffix {
			t.Errorf("%s context bytes differ: %q", tc.name, got)
		}
	}
	if err := os.WriteFile(filepath.Join(bin, "ailang-worldd"), []byte("#!/bin/sh\necho '{}'\n"), 0700); err != nil {
		t.Fatal(err)
	}
	if got := invoke("world-context", "0"); got != "World context unavailable: invalid response; run ailang-worldd doctor.\n" {
		t.Fatal("invalid context differs")
	}

	if err := os.WriteFile(filepath.Join(bin, "ailang-worldd"), []byte(fake), 0700); err != nil {
		t.Fatal(err)
	}
	failure := invoke("world-context", "11")
	if strings.Count(failure, "\n") != 1 || !strings.Contains(failure, "operator") {
		t.Fatal(failure)
	}
	for _, tc := range []struct{ code, want string }{
		{"10", "World context unavailable: daemon down; run ailang-worldd doctor and start World.\n"},
		{"11", "World context unavailable: session invalid or expired; ask the operator to mint a new session.\n"},
		{"126", fmt.Sprintf("World context unavailable: no ailang-worldd at %s; run hosts init --replace with the ailang-worldd you use.\n", filepath.Join(bin, "ailang-worldd"))},
		{"127", fmt.Sprintf("World context unavailable: no ailang-worldd at %s; run hosts init --replace with the ailang-worldd you use.\n", filepath.Join(bin, "ailang-worldd"))},
	} {
		if got := invoke("world-context", tc.code); got != tc.want {
			t.Fatalf("failure %s differs", tc.code)
		}
	}
	status := invoke("world-statusline", "0")
	if status != "World · w223d · 1h1m · ok │ quota-input\n" {
		t.Fatal(status)
	}
	// A cached success is reused even when the daemon subsequently fails.
	if got := invoke("world-statusline", "10"); got != status {
		t.Fatalf("cache: %s", got)
	}
	entries, err := os.ReadDir(filepath.Join(dir, "state"))
	if err != nil || len(entries) != 1 {
		t.Fatalf("cache entries: %v %v", entries, err)
	}
	for _, entry := range entries {
		p := filepath.Join(dir, "state", entry.Name())
		b, _ := os.ReadFile(p)
		info, _ := os.Stat(p)
		var fields map[string]any
		if json.Unmarshal(b, &fields) != nil || len(fields) != 4 {
			t.Fatal("cache must have four keys")
		}
		for _, key := range []string{"episode", "secondsLeft", "cachedAt", "health"} {
			if _, ok := fields[key]; !ok {
				t.Fatal("cache missing display key", key)
			}
		}
		if bytes.Contains(b, []byte("never-cache-this-token")) || bytes.Contains(b, []byte("#review/")) || info.Mode().Perm() != 0600 {
			t.Fatal("unsafe cache")
		}
	}
	for _, command := range []string{"", "exit 1"} {
		settings := "{\"statusLine\":{\"command\":" + jsString(command) + "}}"
		if err := os.WriteFile(filepath.Join(home, ".claude", "settings.json"), []byte(settings), 0600); err != nil {
			t.Fatal(err)
		}
		if code, out := hostsInitTest(t, dir, "--replace"); code != 0 {
			t.Fatalf("%d: %s", code, out)
		}
		if got := invoke("world-statusline", "0"); strings.Contains(got, "│") || !strings.Contains(got, "World · w223d") {
			t.Fatal(got)
		}
	}
}

// TestHostsAwarenessCallsTheInitBinary pins the 27 Oct live failure: the
// scripts called a bare ailang-worldd, which was not on the agent's PATH, and
// world-context said "daemon down". They call the binary that ran hosts init,
// and a missing one is named as missing.
func TestHostsAwarenessCallsTheInitBinary(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	writeTestPiAdapter(t, defaultPiMCPAdapter())
	missing := filepath.Join(t.TempDir(), "gone", "ailang-worldd")
	prev := hostsWorlddPath
	hostsWorlddPath = func() string { return missing }
	t.Cleanup(func() { hostsWorlddPath = prev })
	dir := filepath.Join(t.TempDir(), "hosts")
	if code, out := hostsInitTest(t, dir); code != 0 {
		t.Fatalf("%d: %s", code, out)
	}
	for _, name := range []string{"bin/world-context", "bin/world-statusline", "pi/world-status.ts"} {
		b, err := os.ReadFile(filepath.Join(dir, name))
		if err != nil {
			t.Fatal(err)
		}
		if !strings.Contains(string(b), missing) || strings.Contains(string(b), "$(ailang-worldd ") || strings.Contains(string(b), `execFile("ailang-worldd"`) {
			t.Fatalf("%s does not call the init binary %s:\n%s", name, missing, b)
		}
	}
	ctx, cancel := budgetContext(5 * time.Second)
	defer cancel()
	out, err := toolprobe.OutputEnv(ctx, filepath.Join(dir, "bin", "world-context"), "", []string{"PATH=" + os.Getenv("PATH"), "WORLD_SESSION=x"})
	if err != nil {
		t.Fatal(err)
	}
	if want := "no ailang-worldd at " + missing; !strings.Contains(string(out), want) || strings.Contains(string(out), "daemon down") {
		t.Fatalf("want %q, got %s", want, out)
	}
}

func TestHostsAwarenessOfflineBoundary(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	writeTestPiAdapter(t, defaultPiMCPAdapter())
	dir := filepath.Join(t.TempDir(), "hosts")
	if code, out := hostsInitTest(t, dir); code != 0 {
		t.Fatalf("%d: %s", code, out)
	}
	wantPhrases := []string{
		worldOfflineBoundary,
		"offline",
		"gh",
		"git push",
		"curl",
		"worktree",
		"PR",
	}
	for _, rel := range []string{"codex/AGENTS.md", "agy-plugin/rules/AGENTS.md"} {
		b, err := os.ReadFile(filepath.Join(dir, rel))
		if err != nil {
			t.Fatalf("read %s: %v", rel, err)
		}
		text := string(b)
		for _, want := range wantPhrases {
			if !strings.Contains(text, want) {
				t.Errorf("%s missing %q:\n%s", rel, want, text)
			}
		}
	}
	// Claude, pi, codex, and agy all receive dynamic session awareness from bin/world-context.
	ctxScript, err := os.ReadFile(filepath.Join(dir, "bin", "world-context"))
	if err != nil {
		t.Fatalf("read bin/world-context: %v", err)
	}
	if !strings.Contains(string(ctxScript), shellQuote(worldOfflineBoundary)) {
		t.Errorf("bin/world-context missing offline boundary:\n%s", ctxScript)
	}
	worldContextPath := filepath.Join(dir, "bin", "world-context")
	for _, rel := range []string{
		"claude-plugin/hooks/hooks.json",
		"bin/pi-world",
		"bin/codex-world",
		"bin/agy-world-session-start",
	} {
		b, err := os.ReadFile(filepath.Join(dir, rel))
		if err != nil {
			t.Fatalf("read %s: %v", rel, err)
		}
		if !strings.Contains(string(b), worldContextPath) {
			t.Errorf("%s does not wire %s:\n%s", rel, worldContextPath, b)
		}
	}
}
