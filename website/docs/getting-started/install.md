---
title: Install
sidebar_position: 1
description: Build ailang-worldd and world-publish from source with Go, and install the two pinned AILANG binaries World runs.
---

# Install

The current release is the `v1.0.0-rc.1` GitHub pre-release (the 1.0 release candidate). It
ships no prebuilt World binaries: you build it from source, at that tag or on `dev`, and
`ailang-worldd onboard` (on `dev`) prepares the rest.

## Quick start

From a checkout, with the [requirements](#requirements) installed:

```bash
mkdir -p ~/.ailang-world/bin
go build -o ~/.ailang-world/bin/ ./cmd/ailang-worldd ./cmd/world-publish
~/.ailang-world/bin/ailang-worldd onboard
```

`onboard` does everything that needs no decision from you: it installs both pinned AILANG
binaries, verified; creates the store directory and the workspace root; and writes the
`claude-world`, `codex-world` and `pi-world` launchers. Then it looks at the machine, read-only,
and prints the steps that are left, in order, with your paths filled in:

1. `world-publish transitions` publishes the World tools to your store.
2. `world-publish genesis` commits the first world.
3. `ailang-worldd service install` installs and starts the background service (macOS; on Linux
   it prints the `serve` command instead).
4. `ailang-worldd service runner init` and `install` add the operator runner (macOS). It needs a
   launch preset and the GitHub CLI.
5. `ailang-worldd approver enroll` enrols a passkey, so you can approve requests in the browser.
6. Open `http://localhost:7644/surface#setup` to pick your default start screen (`Apps` is
   recommended) and add your repos.

Steps 1 to 5 ask you to confirm at a terminal; an agent cannot run them. Run `onboard` again at
any time: finished steps are left out. `--dry-run` writes nothing, and `--json` prints the same
report for a script.

## Requirements

- **Go 1.26.6** (the version in `go.mod` and CI). The build fetches the Go module
  `github.com/sunholo-data/ailang` at `v0.47.2`, which provides the MCP and A2A wire
  handlers.
- **git**, **curl**, **python3** (the runbooks use it to build commit JSON and parse SSE).
- macOS or Linux. The tool-confinement facts were measured on macOS (APFS); CI runs on Linux.

## Build the two programs

```bash
git clone https://github.com/sunholo-data/ailang-world
cd ailang-world
go build -o /tmp/ailang-worldd ./cmd/ailang-worldd
go build -o /tmp/world-publish ./cmd/world-publish
```

| Binary | What it is |
|---|---|
| `ailang-worldd` | The daemon (`serve`), its bounded client verbs (including `outcome record`), `onboard`, `setup` and `doctor`, and `session new`/`list`/`revoke`/`mint` |
| `world-publish` | The attended operator entrypoint: transition-registry publish, the genesis world (`world-publish genesis`), epoch nomination and the `world/core` package publish |

`world-publish` is a separate program on purpose: nothing CI or the daemon runs is one flag
away from an irreversible write.

## The two pinned AILANG binaries

World runs AILANG in two different jobs, each with its own pin. Since 2026-12-25 both pins name
the same release, installed at two paths. Both are checked by version at startup.

| Name in the docs | Release | Used for | Passed as |
|---|---|---|---|
| `PIN` | **AILANG v1.6.3** (commit `4c31782`) | The interpreter that runs every transition (plan and finish phases), type-checks transition sources at publish time, and builds/verifies `world/core` | `serve --ailang-bin`, `world-publish transitions --ailang-bin` |
| `TOOL` | **AILANG v1.6.3** (commit `4c31782`) | The binary the coding tools run inside the episode worktree (`policy-tool` and `run --policy`) | `serve --tool-ailang-bin` |

**Why two pins.**

- `PIN` is the **replay pin**. Its content hash is written into every log entry and every
  registry descriptor, so it only moves deliberately. v1.6.3 is also the compiler the
  `world/core` golden ready-packet names, and CI verifies the `.ail` sources against it.
- `TOOL` is a separately archived, hash-verified binary pinned for its **confinement
  behaviour** (sandbox, `.git` protection, `--chdir`, `--args-json`, and the four `run` outcome
  shapes). The daemon refuses any other release for `--tool-ailang-bin`: a different binary
  could change the measured facts, and World never widens to an unmeasured one (residual
  R-SE-8).

The pinned release, with its per-platform tarball and binary digests, is a row of the release
manifest `pins/ailang-releases.json`, which is compiled into the CLIs. Superseded releases stay
there as `retired` rows, for history and replay; do not install them for new work.

### With `setup`

`onboard` runs this for you. On its own, `ailang-worldd setup` installs both pins at the paths the runbooks use, verified byte for byte:
the release's `.sha256`, the computed tarball hash and the compiled-in digest must all agree, and
the extracted `ailang` must hash to the compiled-in binary digest. A file that already hashes to
the pin is left alone. setup never runs a downloaded byte. It then creates the store directory
and the workspace root, and prints the attended steps that follow.

```bash
go run ./cmd/ailang-worldd setup
go run ./cmd/ailang-worldd doctor
```

`doctor` checks the machine without changing anything: both pins, the TTY fences, the port, the
store and the workspace root. Platforms: darwin/arm64 and linux/amd64. `setup --from-dir <dir>`
installs offline from downloaded assets, verified the same way; exit 3 means a digest mismatch,
with nothing installed. `ailang-worldd setup --help` lists every flag.

### By hand

Release assets are named `<os>.<arch>.ailang.tar.gz`. Check the download against the
`tarball_sha256` in `pins/ailang-releases.json`, the digest World itself was built with. For
example, on Apple silicon (Linux uses `linux.x64` and its own digest):

```bash
mkdir -p ~/.pinned-ailang ~/.pinned-ailang-tools/v1.6.3
cd "$(mktemp -d)"

curl -fsSLO https://github.com/sunholo-data/ailang/releases/download/v1.6.3/darwin.arm64.ailang.tar.gz
echo "7245d169328b767550e5d95fc423d144363ac2e5c2007f8dbd8fc458061a303e  darwin.arm64.ailang.tar.gz" | shasum -a 256 -c - &&
  tar -xzf darwin.arm64.ailang.tar.gz -C ~/.pinned-ailang ailang &&
  cp ~/.pinned-ailang/ailang ~/.pinned-ailang-tools/v1.6.3/ailang

export PIN=$HOME/.pinned-ailang/ailang
export TOOL=$HOME/.pinned-ailang-tools/v1.6.3/ailang
$PIN --version && $TOOL --version
```

The first line of each `--version` must read `AILANG v1.6.3`.

:::warning Keep the pins out of `/tmp`
macOS clears `/tmp` on reboot. Older runbooks used `/tmp/ailang-v0300/ailang` (v0.30.0, the
pin before 2026-09-21); that path and version are retired. Use the durable paths above.
:::

:::tip Never use a development build
Run World against released, tagged binaries only — never a `-dirty` build and never whatever
`ailang` happens to be on `PATH`.
:::

## Optional: an examples corpus

The `examples-search` tool needs an AILANG examples corpus that the operator names. The tool
binary may embed a corpus (v0.52.1 did), but World does not fall back to it. `$TOOL examples download` fills `~/.ailang/examples`, which `serve` uses by default
when it exists. See [Coding tools](coding-tools.md).

## Before you run anything

Unset the registry credential in the shell that runs `ailang-worldd`:

```bash
unset AILANG_REGISTRY_API_KEY
```

With it set, every `ailang-worldd` command, client verbs included, refuses to start (exit 2);
only `--help` still answers.
The registry is immutable, so an ambient key would hand unrecallable publish authority to every
process World starts. Keep the key in a mode-`0600` file outside the working tree instead.

Next: [Your first world](first-world.md).
