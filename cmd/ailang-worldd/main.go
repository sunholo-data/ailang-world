// Command ailang-worldd is the AILANG World local daemon and its CLI client
// (w-worldd-m2, Decision 5).
//
// One binary, subcommand style. `serve` takes SOLE writer authority over a world
// store and exposes the loopback-only worldd-native REST surface; every other
// verb is a thin REST client that dials that daemon. There is exactly one code
// path to the store, so CLI use continuously exercises the REST surface.
//
//	ailang-worldd serve --db <path> [--bind 127.0.0.1:7644] [--ailang-bin <path>]
//	                    [--workspace-root <dir> --tool-ailang-bin <path>]
//	                    [--examples-dir <dir>] [--skills-dir <dir>] [--surface-index <file>] [--surface-follow <file>]
//	                    [--surface-origin https://<host>.ts.net ...]
//	                    [--workspace-module-root REL] [--workspace-episode-module-root EP=REL ...]
//	                    [--workspace-package-cache <dir>]
//	                    [--run-allow-caps Env,Net,Declassify]
//	                    [--run-net-allow 127.0.0.1:PORT ...] [--run-net-allow-http]
//	                    [--exec-profile <file> ... --exec-sandbox <dir>] [--exec-profiles-dir <dir>]
//	                    [--exec-episode-project EP=PROJECT ...] [--exec-node <path>]
//	                    [--exec-max-output-bytes N] [--exec-long-max-ms N] [--exec-long-max-concurrent N]
//	                    [--proof-key-file <file> --proof-required-identity NAME ...]
//	ailang-worldd [--addr http://127.0.0.1:7644] health
//	ailang-worldd [--addr http://127.0.0.1:7644] head
//	ailang-worldd [--addr http://127.0.0.1:7644] world get <ref>
//	ailang-worldd [--addr http://127.0.0.1:7644] object get <ref> [--payload]
//	ailang-worldd [--addr http://127.0.0.1:7644] object find <semanticId> [--after <ref>] [--limit N]
//	ailang-worldd [--addr http://127.0.0.1:7644] log get <index>
//	ailang-worldd [--addr http://127.0.0.1:7644] log range --from N [--limit M]
//	ailang-worldd [--addr http://127.0.0.1:7644] registry get <name>
//	ailang-worldd [--addr http://127.0.0.1:7644] commit --file <commit.json> [--session <file|token>]
//	ailang-worldd [--addr http://127.0.0.1:7644] log tail [--from N] [--follow] [--interval 1s] [--raw]
//	ailang-worldd [--addr http://127.0.0.1:7644] tools list [--session <file|token>] [--json]
//	ailang-worldd [--addr http://127.0.0.1:7644] call <tool> [--arg k=v]... [--arg-json k=<json>]... | --json <obj>|@file|- [--json-out] [--strict]
//	ailang-worldd [--addr http://127.0.0.1:7644] why <index|head|sha256:...|a2a:...|mcp:...|rest:...|-> | --result <file> [--scan N] [--json]
//	ailang-worldd [--addr http://127.0.0.1:7644] provenance [--since <entry>] [--episode <ep>]
//	ailang-worldd onboard [--dry-run] [--json] [--db <path>] [--workspace-root <dir>] ...
//	ailang-worldd setup [--interpreter-dir <dir>] [--tools-dir <dir>] [--db <path>] [--workspace-root <dir>] [--from-dir <dir>] [--replace]
//	ailang-worldd [--addr http://127.0.0.1:7644] doctor [--db <path>] [--workspace-root <dir>] [--online] ...
//	ailang-worldd episode start <episode> --repo <dir> [--profile <project>] ...
//	ailang-worldd episode launch <episode> --preset <name> [--presets-dir D] [--headless]
//	ailang-worldd [--addr http://127.0.0.1:7644] episode report <episode> [--json] [--follow]
//	ailang-worldd profile init --repo <dir> --project <name> [--out <file>] [--profiles-dir <dir>]
//	ailang-worldd surface-index --repo <dir> --charter <file> --out <file> [--rev dev] [--limit 200]
//	                    [--rig <dir> --addr <url> [--project ailang-world]]
//	ailang-worldd surface-index --validate <file>
//	ailang-worldd session new|list|revoke|mint ...
//	ailang-worldd help [<verb>]
//
// `--addr` is ONE GLOBAL CLIENT FLAG available to every client verb; it is not a
// `serve` flag, and passing it to `serve` is a usage error rather than a silently
// ignored argument.
//
// Exit codes: 0 success, 1 usage or client error, 2 fatal startup/runtime,
// 3 integrity refusal (a broken provenance link in why; call --strict on a
// committed ok:false; a setup digest mismatch).
package main

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"net"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/sunholo-data/ailang-world/host/appmanifest"
	"github.com/sunholo-data/ailang-world/host/approval"
	"github.com/sunholo-data/ailang-world/host/broker"
	"github.com/sunholo-data/ailang-world/host/daemon"
)

// Exit codes (Decision 5).
const (
	exitOK    = 0
	exitUsage = 1
	exitFatal = 2
)

var usage = `ailang-worldd — AILANG World local daemon (loopback only)

Usage:
  ailang-worldd [--addr <url>] whoami [--json] [--session <file>]
  ailang-worldd hosts init [--out-dir <dir>] [--addr <url>] [--replace]
  ailang-worldd version [--json]
  ailang-worldd service install|status|upgrade|stop|start|uninstall [flags; upgrade: --binary FILE --pause]
  ailang-worldd service runner install|start|stop|status|cancel|reconcile-mint|reconcile-worktree|reconcile-files|uninstall
  ailang-worldd serve --db <path> [--credentials-db <path>] [--bind host:port] [--ailang-bin <path>]
                      [--workbench-still]
                      [--workspace-root <dir> --tool-ailang-bin <path>]
                      [--examples-dir <dir>] [--skills-dir <dir>] [--apps-dir <dir>] [--surface-index <file>] [--surface-follow <file>]
                      [--surface-origin https://<host>.ts.net ...]
                      [--workspace-module-root REL] [--workspace-episode-module-root EP=REL ...]
                      [--workspace-package-cache <dir>]
                      [--run-allow-caps Env,Net,Declassify]
                      [--run-net-allow 127.0.0.1:PORT ...] [--run-net-allow-http]
                      [--exec-profile <file> ... --exec-sandbox <dir>] [--exec-profiles-dir <dir>]
                      [--exec-episode-project EP=PROJECT ...] [--exec-node <path>]
                      [--exec-max-output-bytes N] [--exec-long-max-ms N] [--exec-long-max-concurrent N]
                      [--ephemeral-container]
                      [--proof-key-file <file> --proof-required-identity NAME ...]
  ailang-worldd [--addr <url>] health
  ailang-worldd [--addr <url>] head
  ailang-worldd [--addr <url>] world get <ref>
  ailang-worldd [--addr <url>] object get <ref> [--payload]
  ailang-worldd [--addr <url>] object find <semanticId> [--after <ref>] [--limit N]
  ailang-worldd [--addr <url>] log get <index>
  ailang-worldd [--addr <url>] log range --from N [--limit M]
  ailang-worldd [--addr <url>] registry get <name>
  ailang-worldd [--addr <url>] log tail [--from N] [--follow] [--interval 1s] [--raw]
  ailang-worldd [--addr <url>] commit --file <commit.json> [--session <file|token>]
  ailang-worldd [--addr <url>] outcome record --file <outcome.json|-> [--session <file|token>]
  ailang-worldd [--addr <url>] tools list [--session <file|token>] [--json]
  ailang-worldd [--addr <url>] mcp-stdio [--session <file|token>]
  ailang-worldd [--addr <url>] call <tool> [--session <file|token>]
                    [--arg k=v]... [--arg-json k=<json>]... | --json <obj>|@file|-
                    [--json-out] [--strict]
  ailang-worldd [--addr <url>] why <index|head|sha256:<ref>|a2a:<id>|mcp:<id>|rest:<id>|->
                    [--result <file>] [--scan N] [--json]
  ailang-worldd [--addr <url>] provenance [--since <entry>] [--episode <ep>] [--scan N]
  ailang-worldd onboard [--dry-run] [--json] [--db <path>] [--workspace-root <dir>]
                    [--interpreter-dir <dir>] [--tools-dir <dir>] [--from-dir <dir>] [--replace]
  ailang-worldd setup [--interpreter-dir <dir>] [--tools-dir <dir>] [--db <path>]
                    [--workspace-root <dir>] [--from-dir <dir>] [--replace]
  ailang-worldd init-seed --out <dir> [--manifest <file>] [--ailang-bin <path>] [--replace]
  ailang-worldd [--addr <url>] doctor [--db <path>] [--workspace-root <dir>]
                    [--interpreter-dir <dir>] [--tools-dir <dir>]
                    [--examples-dir <dir>] [--skills-dir <dir>] [--surface-index <file>] [--surface-follow <file>] [--online]
  ailang-worldd episode start <episode> --repo <dir> [--branch <name>] [--profile <project>]
                    [--task <file>] [--agent claude|codex] [--model <m>] [--ttl N]
                    [--preset se-tools] [--grant EFFECT=SCOPE:BUDGET]... [--budget 50]
                    [--db <path>] [--credentials-db <path>] [--workspace-root <dir>]
                    [--sessions-dir <dir>] [--exec-profiles-dir <dir>] [--addr 127.0.0.1:7644 (or service.json's address)] [--request]
  ailang-worldd approve <request-id> [--db <path>] [--credentials-db <path>]
  ailang-worldd approve <request-id> --signature <file> [--db <path>] [--credentials-db <path>]
  ailang-worldd approve <request-id> --sign-with <key> [--db <path>] [--credentials-db <path>]
  ailang-worldd approve <request-id> --write-message <file> [--db <path>] [--credentials-db <path>]
  ailang-worldd approve <request-id> --webauthn-link [--db <path>] [--credentials-db <path>]
  ailang-worldd approve <request-id> --webauthn-assertion <file> [--db <path>] [--credentials-db <path>]
  ailang-worldd approve <request-id> --await [--await-for <duration>] [--db <path>] [--credentials-db <path>]
  ailang-worldd approve --list [--decided] [--db <path>] [--credentials-db <path>]
  ailang-worldd approve <request-ref> [--deny] [--daemon <host:port>] [--db <path>] [--credentials-db <path>]
  ailang-worldd approver enroll --name <name> --format ssh --pubkey <file> [--db <path>] [--credentials-db <path>]
  ailang-worldd approver enroll --name <name> --format webauthn --origin <origin> --registration <file> [--db <path>] [--credentials-db <path>]
  ailang-worldd approver list [--db <path>] [--credentials-db <path>]
  ailang-worldd approver revoke <name> [--db <path>] [--credentials-db <path>]
  ailang-worldd allowance grant --preset <name> [--max-per-day 10] [--valid-days 30] [--credentials-db <path>]
  ailang-worldd allowance list [--all] [--json] [--credentials-db <path>]
  ailang-worldd allowance revoke <allowance-id|preset> [--reason <text>] [--credentials-db <path>]
  ailang-worldd schedule <list|add|pause|resume|remove|run-now> [--schedules-file <path>] [--json]
  ailang-worldd [--addr <url>] episode report <episode> [--json | --markdown] [--follow] [--interval 2s] [--addr <url>]
  ailang-worldd episode finish <episode> --preset <name> [--presets-dir D] [--title TEXT]
                        [--allow-failing CHECK]... [--include-unattributed] [--dry-run]
  ailang-worldd preset list|show|check|init [name] [--presets-dir <dir>]
  ailang-worldd app list|show|check [name|file.json] [--apps-dir <dir>] [--json]
  ailang-worldd [--addr <url>] messages drafts [--db <path>] [--episode <ep>] [--json]
  ailang-worldd [--addr <url>] messages send-draft <ref> [--db <path>] [--credentials-db <path>] [--ailang-bin <path>]
  ailang-worldd [--addr <url>] messages reconcile-draft <ref> --sent|--not-sent --note <text> [--db <path>] [--credentials-db <path>]
  ailang-worldd episode launch <episode> --preset <name> [--presets-dir <dir>] [--headless]
  ailang-worldd episode start [episode] --preset <name> [--presets-dir <dir>] [--task <file>] [--launch] [--headless] [--from-allowance]
  ailang-worldd run <preset> [<task-text>...] [--task <file>] [--episode <id>] [--interactive] [--prompt]
  ailang-worldd profile init --repo <dir> --project <name> [--out <file>] [--profiles-dir <dir>]
  ailang-worldd surface-index --repo <dir> --charter <file> --out <file> [--rev dev] [--limit 200]
                    [--rig <dir> --addr <url> [--project ailang-world]]
  ailang-worldd surface-index --validate <file>
  ailang-worldd session new <episode> [--db <path>] [--credentials-db <path>] [--workspace-root <dir>]
                    [--repo <dir>] [--preset se-tools] [--grant EFFECT=SCOPE:BUDGET]...
                    [--budget 50] [--ttl 3600] [--out <file>] [--branch <name>]
                    [--allow-non-git] [--profile <project>] [--exec-profiles-dir <dir>]
  ailang-worldd session list [--db <path>] [--credentials-db <path>] [--workspace-root <dir>] [--episode <ep>] [--json]
  ailang-worldd session revoke --db <path> [--credentials-db <path>] <credential_id-hash> | --episode <ep>
  ailang-worldd session mint --db <path> [--credentials-db <path>] --episode <ep> --grant EFFECT=SCOPE:BUDGET...
                    [--ttl 3600] [--out <file>]
  ailang-worldd [--addr <url>] demo seed --db PATH --session FILE --ailang-bin PIN
                    --proof-key-file KEY --manifest FILE [--addr URL]
  ailang-worldd help [<verb>]

  '<verb> --help' and 'help <verb>' print a verb's help (exit 0).

Session credential (tools, call, commit, outcome): --session <file> (a file holding
the 64-hex token, mode 0600) or the token itself (warns: visible on argv),
else $WORLD_SESSION. The token is never printed.

Global client flag:
  --addr <url>   base URL of the daemon (default ` + daemon.DefaultAddr + `);
                 a bare host:port means http://host:port.
                 Applies to client verbs only; it is NOT a 'serve' flag.

serve flags:
  --db <path>          world store database (required)
  --credentials-db <path>
                       session credentials store (default credentials.db
                       beside --db). serve reads it read-only per request and
                       never holds its lock, so session new/mint/revoke work
                       while it runs; a schema-4 --db has its credentials
                       moved there once at startup. It must not lie under
                       --workspace-root
  --bind host:port     loopback listen address (default ` + daemon.DefaultBind + `);
                       a non-loopback host is refused — there is no override
  --ailang-bin <path>  interpreter to archive and pin at startup (optional)
  --workbench-still    suppress only the workbench live.js script for static
                       captures of recorded history; reload to refresh (default off)
  --workspace-root <dir>
                       episode worktrees live at <dir>/<episode> (made by the
                       operator with git worktree add before session mint); it
                       must not contain the store, its archive, its rendered
                       policies or its tool cache — startup refuses otherwise
  --tool-ailang-bin <path>
                       AILANG binary the workspace tools run (must be
                       ` + daemon.ToolBinaryRelease + `); archived and hash-verified like
                       --ailang-bin. The Workspace.*/Ailang.* tools are served
                       only when both this and --workspace-root are set.
                       Workspace.Exec (workspace-exec) is bound with them; it
                       refuses every call "no exec profile configured" unless
                       --exec-profile or --exec-profiles-dir is in effect
  --examples-dir <dir> AILANG examples corpus examples-search reads (passed
                       to the tool as AILANG_EXAMPLES; World never falls back
                       to a corpus in the binary). Default: ~/.ailang/examples
                       when it exists, else examples-search refuses "no
                       examples corpus configured". Must be outside
                       --workspace-root
  --skills-dir <dir>   Opt-in operator knowledge skills for skill-list and
                       skill-read. Must be outside --workspace-root. The
                       tools require an Ailang.Discover grant in scope skills.
  --workspace-module-root REL
                       the AILANG sandbox and module root of every episode is
                       <workspace-root>/<episode>/REL, so bare imports among a
                       project's modules resolve (default . = the worktree).
                       REL is clean and relative, with no .. segment, and
                       must already exist as a real directory or that
                       episode's tools are refused; it is independent of an
                       exec profile's root. Needs --workspace-root
  --workspace-episode-module-root EP=REL
                       episode EP's module root, overriding the default
                       (repeatable)
  --workspace-package-cache <dir>
                       a read-only snapshot of registry packages
                       (<ns>/<name>/<ver>/ailang.toml; QUICKSTART section 11),
                       linked as every episode's package cache so pkg/ imports
                       resolve. It must lie outside --workspace-root and the
                       state dir and hold no symlink and nothing writable
                       (chmod -R a-w); serve refuses to start as uid 0 with
                       it. Restart serve after rebuilding it
  --run-allow-caps Env,Net,Declassify
                       extra capabilities an ailang-run may request beyond
                       IO and FS (default none). An Env run is the effect
                       Ailang.RunEnv, a Net run Ailang.RunNet; each needs
                       its own session grant
  --run-net-allow 127.0.0.1:PORT
                       a loopback IP:PORT a Net run may reach (repeatable;
                       required with Net). Every other host, port and
                       redirect hop is refused; a bare host, a name, or a
                       non-loopback address is refused at startup
  --run-net-allow-http allow plain http to the --run-net-allow pairs
  --exec-profile <file>
                       an operator exec profile (world/exec-profile/v1 JSON;
                       repeatable, one per project): the commands
                       workspace-exec may run, sandboxed by srt. Needs the
                       workspace tools and --exec-sandbox. Read once at
                       startup; it, srt, node and every cache seed must lie
                       outside --workspace-root and the state dir. Each
                       profile must pass the startup probe (seven arms,
                       arm1-write-inside … arm7-toolchain) or serve refuses
  --exec-profiles-dir <dir>
                       a directory of exec profiles, one <project>.json each
                       (default ~/.ailang-world-exec/profiles when
                       --exec-sandbox is given without --exec-profile).
                       Every <project>.json is loaded and probed at startup;
                       *.proposed.json is skipped until renamed. Unlike
                       --exec-profile, a profile here that fails to load or
                       probe is LEFT OUT — named on stderr and in /v1/health —
                       and every other profile still serves; an episode bound
                       to it refuses with the reason. An episode minted with
                       episode start / session new --profile PROJECT runs
                       under that profile from its first call, no restart
  --exec-episode-project EP=PROJECT
                       run episode EP's workspace-exec under the profile
                       whose project is PROJECT (repeatable; optional with
                       one profile, which every episode then uses). Only for
                       sessions minted without --profile: a credential's own
                       binding comes first
  --exec-sandbox <dir> the node_modules holding @anthropic-ai/sandbox-runtime
                       ` + broker.ExecSandboxRelease + ` (its dist/cli.js must hash to the pin);
                       World archives the whole tree and re-verifies it
                       before every call. Required with --exec-profile and
                       --exec-profiles-dir
  --exec-node <path>   the node (>= 20.11) that runs srt and the probe
                       client (default: node on PATH, resolved once)
  --exec-max-output-bytes N
                       kill a workspace-exec command whose stdout or stderr
                       passes N bytes (default 67108864, 64 MiB)
  --exec-long-max-ms N       Ceiling for long exec profile timeouts in ms (default 1800000).
  --exec-long-max-concurrent N
                            Process-wide long exec pool size (default 2).
  --ephemeral-container
                       Linux-only single-episode container mode (refused on
                       host checkouts before opening any DB)
  --taskbridge-ws <url>
                       PLE taskbridge endpoint (ws://127.0.0.1:PORT[/path] or
                       unix:///tmp/...); only admitted with --ephemeral-container
  --taskbridge-mcp-ports <p1,p2,...>
                       comma-separated localhost ports in the remote task
                       container reachable via Task.HTTP over --taskbridge-ws
                       (repeatable; only admitted with --ephemeral-container)
  --surface-index <file>
                       generated index served at GET /surface/index.json;
                       optional, may be built later, must be outside
                       --workspace-root (including symlink targets)
  --surface-follow <file>
                       follow config; mutually exclusive with --surface-index;
                       must be outside --workspace-root; restart to apply changes
                       /surface/index.json also carries "open": live and recently
                       ended episodes from this daemon's sessions and starts,
                       reconciled every 15 s; its status is never a silent zero.
                       /surface shows every repo on one timeline, grouped in
                       config order, with ids qualified by repo id
                       (world:commit:<sha>, world:brane:row-220,
                       world:episode:<ep>); the page re-reads
                       /surface/model.json every 15 s while visible and each
                       repo's line says when its local branch was last checked
  --surface-origin <origin>
                       an origin the approval routes also answer at, beside
                       loopback and the enrolled passkeys' origins: exactly
                       https://<host>.ts.net[:port] or http(s)://localhost[:port]
                       (repeatable; serve refuses any other). An operator who
                       approves with SSH through tailscale serve needs it
  --proof-key-file <file>
                       a file holding exactly 32 bytes: the MAC key the
                       workbench grade validator authenticates stored proof
                       envelopes under. Needs --ailang-bin and at least one
                       --proof-required-identity; read once at startup and
                       never logged. Unset, every object page reads "no
                       canonical host projection" and reads no evidence
  --proof-required-identity NAME
                       an identity every validated proof must verify
                       (repeatable; needs --proof-key-file)

Exit codes: 0 ok, 1 usage or client error, 2 fatal startup,
            3 integrity refusal (why: a broken link; call --strict: ok:false;
              setup: a digest mismatch, nothing installed).
            outcome record: 1 refused before sending, 2 commit refused,
              3 commit outcome uncertain (reconcile, never resend blindly).
`

// cliStdin is what `call --json -`, `why -` and `outcome record --file -` read.
var cliStdin io.Reader = os.Stdin

func main() { os.Exit(run(os.Args[1:], os.Stdout, os.Stderr)) }

// run is main's testable body: it takes its arguments and streams explicitly so
// nothing about the CLI depends on process globals.
func run(args []string, stdout, stderr io.Writer) int {
	// STARTUP REFUSAL (w-self-mod-vertical Decision 4 / AC10). The public
	// AILANG registry is immutable, so an ambient AILANG_REGISTRY_API_KEY
	// hands unrecallable publish authority to every process this binary ever
	// forks — and to every agent and shell command that inherits from them.
	// The refusal is here, ahead of flag parsing, so it applies to `serve` and
	// to every client verb alike: there is no subcommand that is exempt.
	//
	// The message names the VARIABLE, never the value.
	//
	// The one exemption is a help request (keyguard.go): its text is resolved
	// from the argv alone and no verb runs, so there is no process to inherit
	// the key. Everything else refuses, and the refusal ends with the exact
	// `env -u` command to run instead.
	if err := broker.AssertNoAmbientRegistryCredential(os.Environ()); err != nil {
		if text, ok := helpOnly(args); ok {
			fmt.Fprint(stdout, text)
			return exitOK
		}
		fmt.Fprintf(stderr, "ailang-worldd: %v\n%s\n%s\n", err, registryKeyRationale, registryKeyFix(args))
		return exitFatal
	}

	globals := flag.NewFlagSet("ailang-worldd", flag.ContinueOnError)
	globals.SetOutput(stderr)
	globals.Usage = func() { fmt.Fprint(stderr, usage) }
	addr := globals.String("addr", defaultServiceAddr(),
		"base URL of the daemon for client verbs (global client flag)")
	if err := globals.Parse(args); err != nil {
		return exitUsage
	}
	// Friction #16: a bare host:port (what serve --bind prints and episode
	// start --addr takes) is accepted by every client verb.
	*addr = clientBaseURL(*addr)

	// Was --addr given explicitly? `serve` must reject it rather than accept a
	// flag that has no meaning for it — that is what makes "--addr is a client
	// flag, not a serve flag" structurally true instead of documentation.
	addrGiven := false
	globals.Visit(func(f *flag.Flag) {
		if f.Name == "addr" {
			addrGiven = true
		}
	})

	rest := globals.Args()
	if len(rest) == 0 {
		fmt.Fprint(stderr, usage)
		return exitUsage
	}
	// `help <verb...>` is `<verb...> --help` (row 138 AC5.7).
	if rest[0] == "help" && len(rest) > 1 {
		rest = append(append([]string(nil), rest[1:]...), "--help")
	}
	// Verbs with no help of their own print their usage lines (exit 0).
	if text, ok := genericVerbHelp(rest); ok {
		fmt.Fprint(stdout, text)
		return exitOK
	}

	if rest[0] == "operator-runner" {
		if addrGiven {
			return exitUsage
		}
		return runOperatorRunner(rest[1:], stderr, realServiceEnv())
	}
	if rest[0] == "operator-herdr-worker" {
		if addrGiven {
			return exitUsage
		}
		return realServiceEnv().runOperatorHerdrWorker(rest[1:], stderr, daemon.CurrentBuild().ExecutableSHA256, os.Getenv("HERDR_PANE_ID"))
	}
	if rest[0] == "operator-launch-worker" {
		if addrGiven {
			return exitUsage
		}
		return realServiceEnv().runOperatorLaunchWorker(rest[1:], stderr, operatorWorkerInput{daemon.CurrentBuild().ExecutableSHA256, os.Stdin, os.NewFile})
	}
	switch verb := rest[0]; verb {
	case "version":
		return runVersion(rest[1:], stdout, stderr)
	case "service":
		return runService(rest[1:], stdout, stderr)
	case "serve":
		if addrGiven {
			fmt.Fprintln(stderr, "ailang-worldd: --addr is a client flag and is not valid for 'serve'; "+
				"use --bind to choose the listen address")
			return exitUsage
		}
		return runServe(rest[1:], stdout, stderr)

	case "demo":
		return runDemo(*addr, rest[1:], stdout, stderr)

	case "health":
		return runClientGet(*addr, "/v1/health", rest[1:], stdout, stderr)

	case "head":
		return runClientGet(*addr, "/v1/head", rest[1:], stdout, stderr)

	case "world":
		return runWorld(*addr, rest[1:], stdout, stderr)

	case "object":
		return runObject(*addr, rest[1:], stdout, stderr)

	case "log":
		return runLog(*addr, rest[1:], stdout, stderr)

	case "registry":
		return runRegistry(*addr, rest[1:], stdout, stderr)

	case "commit":
		return runCommit(*addr, rest[1:], stdout, stderr)

	// Row 182: an operator harness records one graded task's outcome.
	case "outcome":
		return runOutcome(*addr, rest[1:], cliStdin, stdout, stderr)

	// Row 138 M1/M2 and D-WORLD-60: the MCP client, the provenance walk,
	// the log tail and the PR trailer.
	case "tools":
		return runTools(*addr, rest[1:], stdout, stderr)

	case "mcp-stdio":
		return runMCPStdio(*addr, rest[1:], cliStdin, stdout, stderr)

	case "call":
		return runCall(*addr, rest[1:], cliStdin, stdout, stderr)

	case "why":
		return runWhy(*addr, rest[1:], cliStdin, stdout, stderr)

	case "provenance":
		return runProvenance(*addr, rest[1:], stdout, stderr)

	case "whoami":
		return runWhoami(*addr, rest[1:], stdout, stderr)

	case "hosts":
		return runHosts(rest[1:], stdout, stderr)

	case "doctor":
		return runDoctor(*addr, rest[1:], stdout, stderr)

	case "setup":
		if addrGiven {
			fmt.Fprintln(stderr, "ailang-worldd: --addr is a client flag and is not valid for 'setup'")
			return exitUsage
		}
		return runSetup(rest[1:], stdout, stderr)

	case "onboard":
		if addrGiven {
			fmt.Fprintln(stderr, "ailang-worldd: --addr is a client flag and is not valid for 'onboard'")
			return exitUsage
		}
		return runOnboard(rest[1:], stdout, stderr, realOnboardEnv())

	case "init-seed":
		if addrGiven {
			fmt.Fprintln(stderr, "ailang-worldd: --addr is a client flag and is not valid for 'init-seed'")
			return exitUsage
		}
		return runInitSeed(rest[1:], stdout, stderr)

	case "session":
		// (w-session-authority D1/D4) session mint|revoke speak directly to the
		// store DB path via --db, never to a daemon HTTP endpoint, so --addr is
		// not a session flag — reject it exactly as serve rejects --addr.
		if addrGiven {
			fmt.Fprintln(stderr, "ailang-worldd: --addr is a client flag and is not valid for 'session'; "+
				"session mint/revoke act on the credentials store beside --db directly, not on a running daemon")
			return exitUsage
		}
		return runSession(rest[1:], stdout, stderr)

	case "approve":
		// Row 201: the daemon's address is part of the mint request, so --addr is refused, as for session.
		if addrGiven {
			fmt.Fprintln(stderr, "ailang-worldd: --addr is a client flag and is not valid for 'approve'; "+
				"the daemon's address is part of the mint request")
			return exitUsage
		}
		return runApprove(rest[1:], stdout, stderr, realSessionEnv())

	case "approver":
		// Row 201 A1b: approvers live in the credentials store beside --db, so --addr is refused, as for session.
		if addrGiven {
			fmt.Fprintln(stderr, "ailang-worldd: --addr is a client flag and is not valid for 'approver'; "+
				"approvers live in the credentials store beside --db, not on a running daemon")
			return exitUsage
		}
		return runApprover(rest[1:], stdout, stderr, realSessionEnv())

	case "allowance":
		// Row 224 (D-WORLD-96): standing session allowances live in the credentials store beside --db.
		if addrGiven {
			fmt.Fprintln(stderr, "ailang-worldd: --addr is a client flag and is not valid for 'allowance'; "+
				"standing allowances live in the credentials store beside --db, not on a running daemon")
			return exitUsage
		}
		return runAllowance(rest[1:], stdout, stderr, realSessionEnv())

	case "schedule":
		if addrGiven {
			if len(rest) > 1 && rest[1] == "run-now" {
				subArgs := append([]string{"run-now", "--addr", *addr}, rest[2:]...)
				return runSchedule(subArgs, stdout, stderr, realSessionEnv())
			}
			fmt.Fprintln(stderr, "ailang-worldd: --addr is a client flag and is not valid for 'schedule'; "+
				"schedules live in schedules.json beside --db, not on a running daemon")
			return exitUsage
		}
		return runSchedule(rest[1:], stdout, stderr, realSessionEnv())

	// Row 189 M3: one attended act starts an episode on a serving daemon.
	// Row 198: `episode report` is a client verb like why, so it takes the
	// global --addr; `episode start` keeps its own --addr only.
	case "episode":
		if addrGiven && !(len(rest) > 1 && rest[1] == "report") {
			fmt.Fprintln(stderr, "ailang-worldd: the global --addr is not valid for 'episode start'; "+
				"pass episode start --addr host:port (the daemon whose health it checks)")
			return exitUsage
		}
		return runEpisode(*addr, rest[1:], stdout, stderr)

	case "run":
		// Row 225: one-command preset runner drawing from a standing allowance.
		if addrGiven {
			fmt.Fprintln(stderr, "ailang-worldd: the global --addr is not valid for 'run'; "+
				"the daemon address comes from the preset")
			return exitUsage
		}
		return runWrapper(rest[1:], stdout, stderr, realSessionEnv())

	case "preset":
		return runPreset(rest[1:], stdout, stderr)

	case "app": // row 274 M1: app.go
		return runApp(rest[1:], stdout, stderr)

	case "connector":
		if addrGiven {
			fmt.Fprintln(stderr, "ailang-worldd: the global --addr is not valid for 'connector'")
			return exitUsage
		}
		return runConnector(rest[1:], stdout, stderr)

	case "messages": // row 273 Phase 3 S4b: messages_drafts.go
		return runMessages(*addr, rest[1:], stdout, stderr, defaultMessagesDraftDeps())

	case "profile": // row 189 M4: profile_init.go
		return runProfile(rest[1:], stdout, stderr)

	case "surface-index": // row 188 M0a: surface_index.go
		if addrGiven {
			fmt.Fprintln(stderr, "ailang-worldd: the global --addr is not valid for 'surface-index'; "+
				"pass surface-index --rig <dir> --addr <url> (the loopback daemon serving the episode reports)")
			return exitUsage
		}
		return runSurfaceIndex(rest[1:], stdout, stderr)

	case "help":
		fmt.Fprint(stdout, usage)
		return exitOK

	default:
		fmt.Fprintf(stderr, "ailang-worldd: unknown command %q\n\n", verb)
		fmt.Fprint(stderr, usage)
		return exitUsage
	}
}

// runServe parses the serve flags and drives the daemon lifecycle until
// SIGINT/SIGTERM. The resolved listen address is announced on stdout by
// daemon.Run once the socket is bound.
func runServe(args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("ailang-worldd serve", flag.ContinueOnError)
	fs.SetOutput(stderr)
	fs.Usage = func() { fmt.Fprint(stderr, usage) }
	dbPath := fs.String("db", "", "world store database (required)")
	credsDB := fs.String("credentials-db", "", "session credentials store, read per request, never locked (default: credentials.db beside --db)")
	bind := fs.String("bind", daemon.DefaultBind, "loopback listen address host:port")
	ailangBin := fs.String("ailang-bin", "", "interpreter to archive and pin at startup")
	workbenchStill := fs.Bool("workbench-still", false, "suppress only the workbench live.js script for static captures (default off)")
	workspaceRoot := fs.String("workspace-root", "", "directory holding one worktree per episode")
	toolAilangBin := fs.String("tool-ailang-bin", "", "AILANG binary the workspace tools run")
	skillsDir := fs.String("skills-dir", "", "operator knowledge skills corpus (opt-in)")
	examplesDir := fs.String("examples-dir", "", "AILANG examples corpus for examples-search (default ~/.ailang/examples when it exists)")
	appsDir := fs.String("apps-dir", appmanifest.DefaultDir(), "local app catalog directory for GET /surface/apps.json (default ~/.ailang-world/apps)")
	connectorsDir := fs.String("connectors-dir", defaultConnectorsDir(), "host-side MCP connector configs directory (default ~/.ailang-world/connectors)")
	surfaceIndex := fs.String("surface-index", "", "generated surface index outside --workspace-root (optional; may be built later)")
	surfaceFollow := fs.String("surface-follow", "", "follow config outside --workspace-root; mutually exclusive with --surface-index")
	var surfacePresets []string
	fs.Func("surface-preset", "preset file to expose for read-only episode drafting (repeatable)", func(path string) error {
		surfacePresets = append(surfacePresets, path)
		return nil
	})
	var surfaceOrigins []string
	fs.Func("surface-origin", "an origin the approval routes also answer at, https://<host>.ts.net[:port] (repeatable)", func(v string) error {
		if _, err := approval.ParseCeremonyOrigin(v); err != nil {
			return err
		}
		surfaceOrigins = append(surfaceOrigins, v)
		return nil
	})
	var moduleRoot string
	var episodeModuleRoots []string
	fs.Func("workspace-module-root", "REL under each episode worktree that is the AILANG sandbox and module root (default .)", func(v string) error {
		if v == "" {
			return fmt.Errorf("is empty (use . for the worktree root)")
		}
		moduleRoot = v
		return nil
	})
	fs.Func("workspace-episode-module-root", "EP=REL: one episode's module root, overriding the default (repeatable)", func(v string) error {
		episodeModuleRoots = append(episodeModuleRoots, v)
		return nil
	})
	packageCache := fs.String("workspace-package-cache", "", "read-only snapshot of registry packages linked as every episode's package cache")
	var runAllowCaps, runNetAllow []string
	fs.Func("run-allow-caps", "extra capabilities an ailang-run may request (Env,Net,Declassify)", func(v string) error {
		for _, name := range strings.Split(v, ",") {
			if name = strings.TrimSpace(name); name == "" {
				return fmt.Errorf("empty capability name in %q", v)
			}
			runAllowCaps = append(runAllowCaps, strings.TrimSpace(name))
		}
		return nil
	})
	fs.Func("run-net-allow", "a loopback IP:PORT a Net run may reach (repeatable)", func(v string) error {
		runNetAllow = append(runNetAllow, v)
		return nil
	})
	runNetAllowHTTP := fs.Bool("run-net-allow-http", false, "allow plain http to the --run-net-allow pairs")
	var execProfiles, execEpisodeProjects []string
	fs.Func("exec-profile", "an operator exec profile (repeatable, one per project)", func(v string) error {
		execProfiles = append(execProfiles, v)
		return nil
	})
	fs.Func("exec-episode-project", "EP=PROJECT: the profile an episode's workspace-exec runs under (repeatable)", func(v string) error {
		execEpisodeProjects = append(execEpisodeProjects, v)
		return nil
	})
	execProfilesDir := fs.String("exec-profiles-dir", "", "a directory of <project>.json exec profiles (default ~/.ailang-world-exec/profiles with --exec-sandbox and no --exec-profile)")
	execSandbox := fs.String("exec-sandbox", "", "node_modules holding the pinned @anthropic-ai/sandbox-runtime (or 'outer-container' under --ephemeral-container)")
	execNode := fs.String("exec-node", "", "the node that runs srt (default: node on PATH)")
	ephemeralContainer := fs.Bool("ephemeral-container", false, "Linux-only single-episode container mode (refused on host checkouts)")
	taskBridgeWS := fs.String("taskbridge-ws", "", "PLE taskbridge endpoint (ws://127.0.0.1:PORT[/path] or unix:///tmp/...); requires --ephemeral-container")
	var taskBridgeMCPPorts []int
	fs.Func("taskbridge-mcp-ports", "comma-separated localhost ports allowed for Task.HTTP over --taskbridge-ws (repeatable; requires --ephemeral-container)", func(v string) error {
		for _, part := range strings.Split(v, ",") {
			part = strings.TrimSpace(part)
			if part == "" {
				return fmt.Errorf("empty port in %q", v)
			}
			p, err := strconv.Atoi(part)
			if err != nil || p < 1 || p > 65535 {
				return fmt.Errorf("invalid port %q (must be 1..65535)", part)
			}
			taskBridgeMCPPorts = append(taskBridgeMCPPorts, p)
		}
		return nil
	})
	var execMaxOutput int64
	fs.Func("exec-max-output-bytes", "per-stream output kill for workspace-exec (default 67108864)", func(v string) error {
		n, err := strconv.ParseInt(v, 10, 64)
		if err != nil || n < 1 {
			return fmt.Errorf("%q is not a positive byte count", v)
		}
		execMaxOutput = n
		return nil
	})
	var execLongMaxMS, execLongMaxConcurrent int
	for _, cap := range []struct {
		flag, help string
		target     *int
	}{
		{"exec-long-max-ms", "ceiling in milliseconds for long exec profile timeouts (default 1800000)", &execLongMaxMS},
		{"exec-long-max-concurrent", "process-wide long exec pool size (default 2)", &execLongMaxConcurrent},
	} {
		fs.Func(cap.flag, cap.help, func(v string) error {
			n, err := strconv.Atoi(v)
			if err != nil || n < 1 {
				return fmt.Errorf("%q is not a positive integer", v)
			}
			*cap.target = n
			return nil
		})
	}
	proofKeyFile := fs.String("proof-key-file", "", "a file holding exactly 32 bytes: the workbench grade validator's MAC key")
	githubAppConfig := fs.String("github-app-config", "", "optional world/github-app/v1 JSON config for per-repo GitHub App delivery tokens (default: github-app.json beside --db)")
	var proofIdentities []string
	fs.Func("proof-required-identity", "an identity every validated proof must verify (repeatable; needs --proof-key-file)", func(v string) error {
		if v == "" {
			return fmt.Errorf("is empty")
		}
		proofIdentities = append(proofIdentities, v)
		return nil
	})
	if err := fs.Parse(args); err != nil {
		return exitUsage
	}
	if extra := fs.Args(); len(extra) > 0 {
		fmt.Fprintf(stderr, "ailang-worldd serve: unexpected argument %q\n", extra[0])
		return exitUsage
	}
	if *surfaceIndex != "" && *surfaceFollow != "" {
		fmt.Fprintln(stderr, "surface follow refused: --surface-follow and --surface-index are mutually exclusive; next: ailang-worldd serve --help")
		return exitUsage
	}
	if *dbPath == "" {
		fmt.Fprintln(stderr, "ailang-worldd serve: --db is required")
		return exitUsage
	}

	host, portText, err := net.SplitHostPort(*bind)
	if err != nil {
		fmt.Fprintf(stderr, "ailang-worldd serve: --bind %q is not host:port: %v\n", *bind, err)
		return exitUsage
	}
	port, err := strconv.Atoi(portText)
	if err != nil || port < 0 || port > 65535 {
		fmt.Fprintf(stderr, "ailang-worldd serve: --bind %q has an invalid port %q\n", *bind, portText)
		return exitUsage
	}

	// SIGINT/SIGTERM cancel the context, which starts the D7 bounded drain.
	ctx, stop := serveSignalContext()
	defer stop()

	cfg := daemon.Config{DBPath: *dbPath, CredentialsPath: *credsDB, BindHost: host, BindPort: port, AilangBin: *ailangBin,
		WorkbenchStill: *workbenchStill,
		WorkspaceRoot:  *workspaceRoot, ToolAilangBin: *toolAilangBin, SurfaceIndex: *surfaceIndex, SurfaceFollow: *surfaceFollow,
		SurfaceOrigins: surfaceOrigins,
		ExamplesDir:    resolveExamplesDefault(*examplesDir, os.UserHomeDir),
		SkillsDir:      *skillsDir,
		RunAllowCaps:   runAllowCaps, RunNetAllow: runNetAllow, RunNetAllowHTTP: *runNetAllowHTTP,
		ExecProfiles: execProfiles, ExecProfilesDir: resolveProfilesDirDefault(*execProfilesDir, execProfiles, *execSandbox),
		PresetsDir:          defaultPresetsDir(),
		AppsDir:             *appsDir,
		ConnectorsDir:       *connectorsDir,
		ExecEpisodeProjects: execEpisodeProjects, ExecSandbox: *execSandbox,
		ExecNode: *execNode, ExecMaxOutputBytes: execMaxOutput,
		ExecLongMaxMS: execLongMaxMS, ExecLongMaxConcurrent: execLongMaxConcurrent,
		EphemeralContainer:  *ephemeralContainer,
		TaskBridgeWS:        *taskBridgeWS,
		TaskBridgeMCPPorts:  taskBridgeMCPPorts,
		WorkspaceModuleRoot: moduleRoot, WorkspaceEpisodeModuleRoots: episodeModuleRoots, WorkspacePackageCache: *packageCache,
		ProofKeyFile: *proofKeyFile, ProofRequiredIdentities: proofIdentities,
		GitHubAppConfigPath: *githubAppConfig}
	if len(surfacePresets) > 0 {
		cfg.SurfaceDraftCatalog, err = surfaceDraftCatalog(ctx, surfacePresets, cfg.ExecProfilesDir, cfg.WorkspaceRoot)
		if err != nil {
			fmt.Fprintln(stderr, "ailang-worldd serve: --surface-preset:", err)
			return exitUsage
		}
	}
	return serveResult(runDaemon(ctx, cfg, stdout), stderr)
}

// resolveProfilesDirDefault is --exec-profiles-dir's default (row 189 M2):
// an explicit flag wins; with --exec-profile flags there is none (their
// all-or-nothing configuration is unchanged); otherwise, when exec is being
// configured (--exec-sandbox) and ~/.ailang-world-exec/profiles is a
// directory, that directory. A serve without --exec-sandbox never picks it
// up, so exec stays off unless the operator turns it on.
func resolveProfilesDirDefault(flagValue string, profiles []string, sandbox string) string {
	if flagValue != "" || len(profiles) > 0 || sandbox == "" || sandbox == broker.ExecSandboxOuterContainer {
		return flagValue
	}
	dir := defaultExecProfilesDir()
	if info, err := os.Stat(dir); err == nil && info.IsDir() {
		return dir
	}
	return ""
}

// runDaemon is daemon.Run; a test replaces it to see the Config serve built.
var runDaemon = daemon.Run

// resolveExamplesDefault is --examples-dir's default, resolved once at
// startup: an explicit flag wins; otherwise the operator's own
// ~/.ailang/examples (what `ailang examples download` populates) when it is a
// directory; otherwise "" (no corpus, examples-search refuses). The tool's
// HOME is the per-episode cache, so the binary's own ~/.ailang fallback can
// never see the operator's corpus (V65).
func resolveExamplesDefault(flagValue string, home func() (string, error)) string {
	if flagValue != "" {
		return flagValue
	}
	h, err := home()
	if err != nil || h == "" {
		return ""
	}
	dir := filepath.Join(h, ".ailang", "examples")
	if info, err := os.Stat(dir); err == nil && info.IsDir() {
		return dir
	}
	return ""
}

func serveResult(err error, stderr io.Writer) int {
	if err == nil {
		return exitOK
	}
	fmt.Fprintf(stderr, "ailang-worldd: %v\n", err)
	var startup *daemon.StartupError
	if errors.As(err, &startup) && startup.Settled != nil {
		<-startup.Settled
	}
	return exitFatal
}

// ownHelpVerbs handle --help themselves (each prints its own help, exit 0).
var ownHelpVerbs = map[string]bool{
	"version": true, "service": true,
	"tools": true, "call": true, "why": true, "provenance": true,
	"setup": true, "onboard": true, "init-seed": true, "doctor": true, "session": true, "approve": true, "approver": true, "allowance": true, "schedule": true, "episode": true, "run": true,
	"profile": true, "surface-index": true, "hosts": true, "whoami": true, "connector": true,
}

// genericVerbHelp answers `<verb> ... --help` for the verbs that have no help
// text of their own, from the usage block itself, so the two cannot drift.
func genericVerbHelp(rest []string) (string, bool) {
	verb := rest[0]
	if verb == "demo" {
		for _, a := range rest[1:] {
			if a == "--help" || a == "-h" || a == "-help" {
				return demoHelp, true
			}
		}
		return "", false
	}
	if ownHelpVerbs[verb] || (verb == "log" && len(rest) > 1 && rest[1] == "tail") {
		return "", false
	}
	wants := false
	for _, a := range rest[1:] {
		if a == "--help" || a == "-help" || a == "-h" {
			wants = true
		}
	}
	if !wants {
		return "", false
	}
	lines := usageLinesFor(verb)
	if len(lines) == 0 {
		return "", false
	}
	text := "usage:\n" + strings.Join(lines, "\n") + "\n"
	if verb == "serve" {
		if i := strings.Index(usage, "serve flags:"); i >= 0 {
			flags := usage[i:]
			if j := strings.Index(flags, "\nExit codes:"); j >= 0 {
				flags = flags[:j+1]
			}
			text += "\n" + flags
		}
	} else {
		text += "\n--addr <url> is the daemon's base URL (default " + daemon.DefaultAddr + ").\n"
	}
	return text, true
}

// usageLinesFor returns the usage lines (with continuation lines) of verb.
func usageLinesFor(verb string) []string {
	var out []string
	in := false
	for _, l := range strings.Split(usage, "\n") {
		if strings.HasPrefix(l, "  ailang-worldd ") {
			cmd := strings.TrimPrefix(strings.TrimPrefix(l, "  ailang-worldd "), "[--addr <url>] ")
			in = cmd == verb || strings.HasPrefix(cmd, verb+" ")
			if in {
				out = append(out, l)
			}
			continue
		}
		if in && strings.HasPrefix(l, "                    ") {
			out = append(out, l)
			continue
		}
		in = false
	}
	return out
}
