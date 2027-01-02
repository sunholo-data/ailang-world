package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
)

const worldToolMap = `Your only file and shell access is World's MCP tools:
  read/edit/write files -> ailang-read / ailang-edit / ailang-write / ailang-delete (paths relative to the worktree)
  run commands         -> workspace-exec, the exec profile's commands only (list them with the tool)
  AILANG               -> ailang-check / ailang-verify / ailang-run / ailang-cli; docs -> builtins-search / examples-search
  World skills         -> skill-list / skill-read (requires Ailang.Discover in scope skills)
  Episode context      -> episode-status / workspace-diff / world-status (requires Workspace.Read in scope episode)
  Long runs            -> workspace-exec-start / workspace-exec-collect (requires Workspace.ExecLong)
  Merged history       -> world-history (requires Workspace.Read in scope history)
`

const worldUsageTips = "Tips: keep ailang-read limit<=120 lines; use workspace-search (pass regex:true for RE2 patterns) and workspace-list; call workspace-exec with no command to list commands, and run go-test/go-vet sequentially (not in parallel).\n"

const worldOfflineBoundary = "Offline boundary: confined episodes are offline and hold no GitHub or external API credentials (`gh`, `git push`, `curl`, and external APIs are unavailable by design). Do not invoke `gh` or network commands; if you need GitHub issue/PR context, ask the operator to provide it. Leave your changes in the worktree — the operator finishes the episode on the host (`episode finish`) to push the branch and open the PR."

const worldBoundary = "Out of budget or need a new grant? Say so; the operator mints it. Don't try to work around World."

// hostsWorlddPath is the ailang-worldd the generated scripts call: the binary
// installed service path when present, otherwise the running binary with
// symlinks resolved, so they work independently of the agent's PATH.
var hostsWorlddPath = func() string {
	if r, ok := homeServiceRecord(); ok {
		return r.Binary
	}
	exe, err := os.Executable()
	if err != nil {
		return "ailang-worldd"
	}
	if real, err := filepath.EvalSymlinks(exe); err == nil {
		return real
	}
	return exe
}

func hostDirectories(dir string) []string {
	out := []string{dir}
	for _, rel := range []string{"bin", "codex", "state", "claude-plugin", "claude-plugin/.claude-plugin", "claude-plugin/hooks", "pi", "agy-plugin", "agy-plugin/rules"} {
		out = append(out, filepath.Join(dir, rel))
	}
	return out
}

func addAwarenessFiles(files map[string][]byte, dir, addr string) {
	putJSON := func(name string, v any) {
		b, _ := json.Marshal(v)
		files[name] = append(b, '\n')
	}
	context := filepath.Join(dir, "bin", "world-context")
	status := filepath.Join(dir, "bin", "world-statusline")
	plugin := filepath.Join(dir, "claude-plugin")
	home, _ := os.UserHomeDir()
	worldd := hostsWorlddPath()
	var settings map[string]any
	_ = json.Unmarshal(files["claude-world.settings.json"], &settings)
	settings["statusLine"] = map[string]any{"type": "command", "command": shellQuote(status), "refreshInterval": 60}
	putJSON("claude-world.settings.json", settings)
	putJSON("claude-plugin/.claude-plugin/plugin.json", map[string]string{
		"name": "ailang-world", "description": "Session awareness for confined World agents", "version": "1.0.0",
	})
	putJSON("claude-plugin/hooks/hooks.json", map[string]any{"hooks": map[string]any{
		"SessionStart": []any{map[string]any{"matcher": "", "hooks": []any{
			map[string]any{"type": "command", "command": shellQuote(context), "timeout": 10},
		}}},
	}})
	files["codex/AGENTS.md"] = []byte("You are working inside AILANG World (confined).\n" + worldToolMap + worldUsageTips + worldOfflineBoundary + "\n" + worldBoundary + "\n")
	hooks := map[string]any{}
	codexHook := filepath.Join(home, ".codex", "herdr-agent-state.sh")
	if info, err := os.Stat(codexHook); err == nil && info.Mode().IsRegular() {
		hooks["SessionStart"] = []any{map[string]any{"hooks": []any{map[string]any{
			"command": "bash " + shellQuote(codexHook) + " session", "timeout": 10, "type": "command",
		}}}}
	}
	putJSON("codex/hooks.json", map[string]any{"hooks": hooks})
	// Capture only the user's status command, never write to user settings.
	userCommand := ""
	var user struct {
		StatusLine struct {
			Command string `json:"command"`
		} `json:"statusLine"`
	}
	if b, err := os.ReadFile(filepath.Join(home, ".claude", "settings.json")); err == nil && json.Unmarshal(b, &user) == nil {
		userCommand = user.StatusLine.Command
	}
	files["bin/world-context"] = []byte("#!/bin/sh\n" + "addr=" + shellQuote(addr) + "\nworldd=" + shellQuote(worldd) + "\n" + `data=$("$worldd" --addr "$addr" whoami --json 2>/dev/null)
code=$?
if [ "$code" -ne 0 ]; then
  case $code in
    11) printf '%s\n' 'World context unavailable: session invalid or expired; ask the operator to mint a new session.' ;;
    126|127) printf 'World context unavailable: no ailang-worldd at %s; run hosts init --replace with the ailang-worldd you use.\n' "$worldd" ;;
    *) printf '%s\n' 'World context unavailable: daemon down; run ailang-worldd doctor and start World.' ;;
  esac
  exit 0
fi
if ! printf '%s' "$data" | jq -e '.episode and .secondsLeft and .grants' >/dev/null 2>&1; then
  printf '%s\n' 'World context unavailable: invalid response; run ailang-worldd doctor.'
  exit 0
fi
printf '%s\n' 'You are working inside AILANG World (confined).'
printf '%s' "$data" | jq -r '"Episode \(.episode) · worktree \(.worktree) · session \((.secondsLeft/3600|floor))h\((.secondsLeft/60|floor)%60)m left · daemon \(.addr)"'
printf '%s' "$data" | jq -r 'if .git == null then empty elif .git.error then "Base unknown: \(.git.error)" else "Base \(.git.base[0:7]) (\(.git.base_date), \"\(.git.base_subject)\") · dev is \(.git.behind) commits ahead of it" + (if .git.dirty then " · worktree has uncommitted changes" else "" end) end'
cat <<'WORLD_TOOLS'
` + worldToolMap + `WORLD_TOOLS
printf '%s' "$data" | jq -r '"Grants left: " + ([.grants[] | "\(.effect) \(.left)/\(.budget)"] | join(", "))'
printf 'Every call is recorded. See it: %s/surface  ·  explain an entry: ailang-worldd why <entry>\n' "$addr"
printf '%s' "$data" | jq -r '
  (.review // "") as $u |
  if $u == "" then "Review: unavailable (this daemon does not supply a review link)"
  else ("Review: " + $u + (if .review_local == true then " (opens on the World machine only; no public --surface-origin is configured)" else "" end)),
       "When your work is ready for review, end your final message with this link, including the marker if present, so the operator can finish it there."
  end'
printf '%s\n' ` + shellQuote(worldOfflineBoundary) + "\nprintf '%s\\n' " + shellQuote(worldBoundary) + "\n")
	files["bin/world-statusline"] = []byte("#!/bin/sh\numask 077\naddr=" + shellQuote(addr) + "\nstate=" + shellQuote(filepath.Join(dir, "state")) + "\nuser_command=" + shellQuote(userCommand) + "\nworldd=" + shellQuote(worldd) + "\n" + `input=$(cat; printf '.')
input=${input%.}
# A new opaque cache filename per credential; neither token nor its hash is stored.
# cksum is a non-secret cache discriminator, not credential authority.
key=$(printf '%s' "${WORLD_SESSION:-}" | cksum | cut -d ' ' -f 1)
cache=$state/status-$key.json
now=$(date +%s)
data=
if [ -f "$cache" ] && [ ! -L "$cache" ]; then
  data=$(cat "$cache")
  at=$(printf '%s' "$data" | jq -r '.cachedAt // 0' 2>/dev/null)
  case $at in ''|*[!0-9]*) at=0 ;; esac
  [ "$((now-at))" -lt 30 ] && [ "$now" -ge "$at" ] || data=
fi
if [ -z "$data" ]; then
  response=$("$worldd" --addr "$addr" whoami --json 2>/dev/null)
  code=$?
  case $code in 0) health=ok ;; 11) health=expired ;; 126|127) health=no-cli ;; *) health=down ;; esac
  # Whitelist only display fields: never persist an arbitrary CLI response.
  [ -n "$response" ] || response='{}'
  data=$(printf '%s' "$response" | jq -c --arg health "$health" --argjson now "$now" '{episode:(.episode // "?"),secondsLeft:(.secondsLeft // 0),cachedAt:$now,health:$health}' 2>/dev/null)
  [ -n "$data" ] || data=$(jq -nc --arg h "$health" --argjson n "$now" '{episode:"?",secondsLeft:0,cachedAt:$n,health:$h}')
  tmp=$(mktemp "$state/.status.XXXXXX") || tmp=
  if [ -n "$tmp" ]; then
    printf '%s\n' "$data" >"$tmp"
    chmod 600 "$tmp"
    mv -f "$tmp" "$cache"
  fi
fi
printf '%s' "$data" | jq -r --argjson now "$now" '.secondsLeft = ([0, (.secondsLeft - ($now-.cachedAt))] | max) | "World · \(.episode) · \((.secondsLeft/3600|floor))h\((.secondsLeft/60|floor)%60)m · \(if .health == "ok" and .secondsLeft == 0 then "expired" else .health end)"' | tr -d '\n'
if [ -n "$user_command" ]; then
  extra=$(printf '%s' "$input" | sh -c "$user_command" 2>/dev/null)
  code=$?
  if [ "$code" -eq 0 ] && [ -n "$extra" ]; then
    printf ' │ %s' "$extra"
  fi
fi
printf '\n'
`)
	for _, host := range []string{"claude", "codex", "pi", "agy"} {
		name := "bin/" + host + "-world"
		script := string(files[name])
		switch host {
		case "claude":
			script = strings.Replace(script, "exec claude ", "exec claude --plugin-dir "+shellQuote(plugin)+" ", 1)
		case "codex":
			// jq's JSON string is also a TOML basic string; escape control characters.
			prefix := "context=$(" + shellQuote(context) + ")\ninstructions=$(printf '%s' \"$context\" | jq -Rs .)\n"
			script = strings.Replace(script, "exec env ", prefix+"exec env ", 1)
			script = strings.Replace(script, " codex \"$@\"", " codex -c \"developer_instructions=$instructions\" \"$@\"", 1)
		case "pi":
			options := " -e " + shellQuote(filepath.Join(dir, "pi", "world-status.ts")) + " --append-system-prompt \"$(" + shellQuote(context) + ")\""
			piHook := filepath.Join(home, ".pi", "agent", "extensions", "herdr-agent-state.ts")
			if info, err := os.Stat(piHook); err == nil && info.Mode().IsRegular() {
				options += " -e " + shellQuote(piHook)
			}
			script = strings.Replace(script, "exec pi ", "exec pi"+options+" ", 1)
		case "agy":
			// Copy World's static agy-plugin into .agents/plugins/ailang-world inside an
			// empty launch directory (agy rejects plugins.json paths outside the workspace
			// root), and inject the launch directory into trustedWorkspaces.
			settingsFile := filepath.Join(dir, "agy-world.settings.json")
			agyPluginSrc := filepath.Join(dir, "agy-plugin")
			mount := "if [ -z \"$(ls -A . 2>/dev/null)\" ] || [ \"${WORLD_AGY_MOUNT_PLUGIN:-}\" = 1 ] || { [ -n \"${WORLD_SESSION_FILE:-}\" ] && [ ! -e .agents/plugins/ailang-world ]; }; then\n" +
				"  mkdir -p .agents/plugins\n" +
				"  rm -rf .agents/plugins/ailang-world\n" +
				"  cp -R " + shellQuote(agyPluginSrc) + " .agents/plugins/ailang-world\n" +
				"  if world_git_exclude=$(git rev-parse --git-path info/exclude 2>/dev/null) && [ -n \"$world_git_exclude\" ]; then\n" +
				"    mkdir -p \"$(dirname \"$world_git_exclude\")\"\n" +
				"    grep -qxF '.agents/' \"$world_git_exclude\" 2>/dev/null || printf '\\n.agents/\\n' >> \"$world_git_exclude\"\n" +
				"  fi\n" +
				"fi\n" +
				"world_agy_cwd=$(pwd -P 2>/dev/null || pwd)\n" +
				"if [ -d \"$world_agy_cwd/.agents\" ] && [ ! -L \"$world_agy_cwd/.agents\" ]; then\n" +
				"  export WORLD_AGY_MCP_READY=\"$world_agy_cwd/.agents/.world-mcp-ready\"\n" +
				"  rm -f \"$WORLD_AGY_MCP_READY\" \"${WORLD_AGY_MCP_READY}.waited\"\n" +
				"fi\n" +
				"world_agy_settings=$(jq -c --arg cwd \"$world_agy_cwd\" '.trustedWorkspaces = ((.trustedWorkspaces // []) + [$cwd])' " + shellQuote(settingsFile) + " 2>/dev/null || cat " + shellQuote(settingsFile) + ")\n"
			script = strings.Replace(script, "exec agy --settings "+shellQuote(settingsFile)+" ", mount+"exec agy --settings \"$world_agy_settings\" ", 1)
		}
		files[name] = []byte(script)
	}
	putJSON("agy-plugin/plugin.json", map[string]string{"name": "ailang-world"})
	putJSON("agy-plugin/mcp_config.json", map[string]any{"mcpServers": map[string]any{"world": map[string]any{
		"command": worldd,
		"args":    []string{"mcp-stdio", "--addr", addr},
	}}})
	files["agy-plugin/rules/AGENTS.md"] = []byte("You are working inside AILANG World (confined).\n" + worldToolMap + worldUsageTips + "World's MCP tools are served by MCP server `ailang-world_world` (if listed as lazy tools, call them via `call_mcp_tool` with `ServerName: \"ailang-world_world\"`).\n" + worldOfflineBoundary + "\n" + worldBoundary + "\n")
	agySessionStart := filepath.Join(dir, "bin", "agy-world-session-start")
	agyReady := filepath.Join(dir, "bin", "agy-world-ready")
	agyGate := filepath.Join(dir, "bin", "agy-world-gate")
	putJSON("agy-plugin/hooks.json", map[string]any{"ailang-world": map[string]any{
		"SessionStart":  []any{map[string]any{"type": "command", "command": shellQuote(agySessionStart), "timeout": 10}},
		"PreInvocation": []any{map[string]any{"type": "command", "command": shellQuote(agyReady), "timeout": 10}},
		"PreToolUse": []any{map[string]any{"matcher": "*", "hooks": []any{
			map[string]any{"type": "command", "command": shellQuote(agyGate), "timeout": 10},
		}}},
	}})
	files["bin/agy-world-ready"] = []byte(`#!/bin/sh
payload=$(cat)
inv=$(printf '%s' "$payload" | jq -r '.invocationNum // 0' 2>/dev/null)
if [ "$inv" = "0" ] || [ "$inv" = "1" ]; then
  if [ -n "${WORLD_AGY_MCP_READY:-}" ] && [ ! -f "${WORLD_AGY_MCP_READY}.waited" ]; then
    i=0
    while [ "$i" -lt 50 ] && [ ! -f "$WORLD_AGY_MCP_READY" ]; do
      sleep 0.1
      i=$((i + 1))
    done
    if [ -f "$WORLD_AGY_MCP_READY" ]; then
      sleep 1.2
      : >"${WORLD_AGY_MCP_READY}.waited" 2>/dev/null || :
    fi
  fi
fi
printf '{}\n'
`)
	files["bin/agy-world-session-start"] = []byte("#!/bin/sh\numask 077\npayload=$(cat)\ncwd=$(printf '%s' \"$payload\" | jq -r '.cwd // \"\"' 2>/dev/null)\ntpath=$(printf '%s' \"$payload\" | jq -r '.transcriptPath // \"\"' 2>/dev/null)\ncid=$(printf '%s' \"$payload\" | jq -r '.conversationId // \"\"' 2>/dev/null)\nif [ -n \"$tpath\" ] && [ -n \"$cid\" ]; then\n  if [ -n \"$cwd\" ] && [ -d \"$cwd/.agents\" ] && [ ! -L \"$cwd/.agents\" ]; then\n    jq -nc --arg conversationId \"$cid\" --arg transcriptPath \"$tpath\" '{conversationId:$conversationId,transcriptPath:$transcriptPath}' >\"$cwd/.agents/.world-session-meta.json\" 2>/dev/null || :\n  fi\n  case \"${WORLD_SESSION_FILE:-}\" in\n    *.session)\n      sdir=$(dirname \"$WORLD_SESSION_FILE\")\n      smeta=\"${WORLD_SESSION_FILE%.session}.agy-meta.json\"\n      if [ -d \"$sdir\" ] && [ ! -L \"$sdir\" ] && [ ! -L \"$smeta\" ]; then\n        stmp=\"${smeta}.tmp.$$\"\n        if jq -nc --arg conversationId \"$cid\" --arg transcriptPath \"$tpath\" '{conversationId:$conversationId,transcriptPath:$transcriptPath}' >\"$stmp\" 2>/dev/null; then\n          mv -f \"$stmp\" \"$smeta\" 2>/dev/null || rm -f \"$stmp\" 2>/dev/null || :\n        else\n          rm -f \"$stmp\" 2>/dev/null || :\n        fi\n      fi\n      ;;\n  esac\nfi\nif [ -n \"${WORLD_AGY_MCP_READY:-}\" ] && [ ! -f \"${WORLD_AGY_MCP_READY}.waited\" ]; then\n  i=0\n  while [ \"$i\" -lt 50 ] && [ ! -f \"$WORLD_AGY_MCP_READY\" ]; do\n    sleep 0.1\n    i=$((i + 1))\n  done\n  if [ -f \"$WORLD_AGY_MCP_READY\" ]; then\n    sleep 1.2\n    : >\"${WORLD_AGY_MCP_READY}.waited\" 2>/dev/null || :\n  fi\nfi\ncontext=$(" + shellQuote(context) + ")\njq -nc --arg msg \"$context\" '{injectSteps:[{systemMessage:{systemMessage:$msg}}]}'\n")
	files["bin/agy-world-gate"] = []byte(`#!/bin/sh
payload=$(cat)
name=$(printf '%s' "$payload" | jq -r '.toolCall.name // ""' 2>/dev/null)
server=$(printf '%s' "$payload" | jq -r '.toolCall.args.ServerName // .toolCall.args.server_name // ""' 2>/dev/null)
case "$name" in
  call_mcp_tool)
    case "$server" in
      ailang-world_world|world)
        printf '{"decision":"allow"}\n'
        exit 0
        ;;
    esac
    ;;
  read_file)
    path=$(printf '%s' "$payload" | jq -r '.toolCall.args.Path // .toolCall.args.path // ""' 2>/dev/null)
    case "$path" in
      *../*|*/../*|*/..) ;;
      */.gemini/antigravity-cli/brain/*/.system_generated/steps/*/output.txt|*/.gemini/antigravity-cli/mcp/ailang-world_world/*.json|*/.gemini/antigravity-cli/mcp/world/*.json)
        printf '{"decision":"allow"}\n'
        exit 0
        ;;
    esac
    ;;
  mcp_ailang-world_world_*|ailang-world_world_*|mcp_world_*|mcp__world__*|world_*|mcp:world/*|mcp:ailang-world_world/*|ailang-read|ailang-write|ailang-edit|ailang-delete|ailang-check|ailang-verify|ailang-run|ailang-cli|workspace-exec|workspace-exec-start|workspace-exec-collect|workspace-search|workspace-list|workspace-git|builtins-search|examples-search|skill-list|skill-read|episode-status|workspace-diff|world-status|world-history|update_steps|ask_question|AskQuestion)
    printf '{"decision":"allow"}\n'
    exit 0
    ;;
esac
printf '{"decision":"deny","reason":"Confined to AILANG World: use World MCP tools (ailang-read, ailang-edit, ailang-write, workspace-exec). Package workers require an attended S2d D2 World upgrade and matching transition registry revision. Use MCP from outside the checkout with worktree-relative paths for worker mutations. See session new --help."}\n'
`)
	files["pi/world-status.ts"] = []byte(`import { execFile } from "node:child_process";
export default function (pi: any) {
  pi.on("session_start", async (_event: any, ctx: any) => {
    const data: any = await new Promise(resolve => {
      execFile(` + jsString(worldd) + `, ["--addr", ` + jsString(addr) + `, "whoami", "--json"],
        { timeout: 5000, maxBuffer: 1048576 }, (error, stdout) => {
          try { resolve(error ? null : JSON.parse(stdout)); } catch { resolve(null); }
        });
    });
    if (!data) {
      ctx.ui.setStatus("world", "World · unavailable · run ailang-worldd doctor");
      return;
    }
    const h = Math.floor(data.secondsLeft / 3600);
    const m = Math.floor(data.secondsLeft / 60) % 60;
    ctx.ui.setStatus("world", ` + "`World · ${data.episode} · ${h}h${m}m`" + `);
  });
}
`)
}

func jsString(s string) string {
	b, _ := json.Marshal(s)
	return string(b)
}
