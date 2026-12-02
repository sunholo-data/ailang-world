# V4 S13 sprint plan — Address-bar verbs, queue row 243

Iteration 474, planner codex:gpt-6.2-sol. Base `0026a22dd560efd8e074fc49906156623678d537` is the detached `origin/dev` worktree. S12 landed in PR #795 at merge `365d5a63`. D-WORLD-119 = A resolves the interactive route.

## 0. Scope

Carry the iteration-473 round-2 judge findings (PASS 83) through the V4 design §4.4 and E4. M1 pins the published and absent catalogue cases, missing destination and ticket UID. M2 measures the single observation, clarifies its runner log, and proves the real hand-off with a private herdr 0.9.3 session and synthetic agent. M2 also isolates macOS Chrome's test writes and measures cleanup. The incremental patches total 714 changed lines of the 1,400-line cap.

The evidence comes from the pristine base, the S12 plan and tools, iteration 473’s judge and mutant ledger, and iteration 472’s E4 CLI measurements.

| Source | Evidence used |
|---|---|
| `design_docs/planned/w-world-address-bar-verbs-v4.md` §4.4 and E4 | Bind the signed action to a preconfigured pane and send the fixed worker command once. A matching pane, terminal, run token and durable receipt establish adoption. |
| `~/.ailang/state/world-iter473/evaluator-r2.md` and `judge2/mutants.ledger` | K1, K3/K3b and J25b survived. Installed path validation reaches the wrong UID first in J08. K2 kills unconditional publication. |
| `~/.ailang/state/world-iter472/e4-readings.md` | With private HOME and explicit session, 0.9.3 protocol 22 accepted `pane run` with zero stdout. Tokens disappear and terminal identity changes on restart. The bare `workspace create` incident establishes the need for a deny-by-default CLI guard. |
| `~/.ailang/state/world-iter472/plan-scratch/out-M3-chrome.3i385t/host-daemon` | Three paired controller measurements. The relocated HOME and mock-keychain stage passed the three daemon Chrome tests on all three readings. Workbench JS-on/off each passed, with drill times 2.68 s, 2.69 s and 2.68 s. Each JS-off row observed a page GET and no POST during its 1 s window. |
| `~/.ailang/state/world-iter474/base` | Controller's pristine `0026a22d` whole-package baseline with a plain physical temporary directory and the interpreter pin. Store rc 0 (14.397 s), daemon rc 0 (282.116 s), cmd rc 0 (280.360 s). This invocation left the optional se-tools role unset. |

## 1. M1 — Catalogue, admission and ticket ownership

- Supply a heartbeat with a published `sol` entry and an absent `_herdr` key. The store returns exactly the executable blocker and empty destination/binding. The surface row publishes the same missing-key shape and sends a real HTTP GET to the bar and POST to the operator route. GET must yield a terminal outcome with the executable blocker, CLI hint and unchanged durable evidence. POST must return 503 `RunnerUnavailable` with the blocker and the same writes-nothing evidence. The existing ready branch remains the positive review control in the same fixture.
- Use the existing runner tick and real persisted heartbeat for a published preset. Inspect the literal `_herdr` key in the actual JSON and decode the fixture's executable blocker. Run the existing catalogue siblings, which still require byte-exact `{}` when the preset cannot publish.
- Reuse the store’s signed pin fixture for a non-headless action with an otherwise valid configuration digest and empty destination. Re-sign the action and use its exact CAS. Assert `ErrOperatorConflict` and unchanged durable rows when attempting worktree reservation.
- Move the opened ticket’s stat predicate into `validOperatorHerdrTicketStat`. The same fd supplies stat data and 32 secret bytes. Short-circuit order, file kind, 0600 mode, size, owner, link count and conflict error all retain their original semantics. Test a real regular file of the right size, mode and link count first against the actual non-root UID and then against a different UID. Existing worker rows still cover the actual open, symlink, hard-link, mode and pane checks.

The 110-line M1 patch changes production in `cmd/ailang-worldd/operator_herdr.go`.

## 2. M2 — Single observation and live hand-off

### Observation and runner log

The fake adapter delivers rc 0 with empty stdout and only a durable reservation. The anchored `accepted` row records one outbound pane call and one subsequent snapshot. It requires the user-visible log “herdr hand-off pending confirmation”. The same case with the old reserved-row classifier fails the wording assertion. The transport-error row sees the same good snapshot and reservation after an error and requires the existing uncertain diagnostic. The adopted-receipt row measures a lost transport reply with a matching receipt and requires successful adoption.

On a confirmed pane call and a validated reserved launch with its receipt still pending, propagate the new classification to `operatorLaunchFailure` and its existing runner log. Failed snapshot, file/DB errors, concrete conflict, contradictory receipt and a failed transport without a conclusive receipt remain uncertain. A late matching receipt may be observed through the existing durable status path. Preserve the single `pane run`, the single post-call observation, the reservation fence and all read-only receipt checks. The extra adoption call in the real test runs after the fixture observes the receipt and is a separate assertion in test code.

### Real herdr 0.9.3

`TestOperatorHerdrLiveHandoff` is skipped with `WORLD_S13_HERDR` unset or its executable absent. The controller points that gate at `~/.local/bin/herdr`. The live gate and the HERDR-ADOPT runner each set `WORLD_S13_ROOT` to a fresh, physical 0700 `/private/tmp/w474h.*` root and remove it after the subprocess. The test creates a fresh 0700 `h` directory as HOME, giving a fixed path length across runs. Session `s13` is scoped to that HOME.

- **H1.** The controller's r2 stage exited 1 after the six-second socket deadline. The server reported that the local socket name exceeded `sun_path`. The r1 live stage passed. The r2 HERDR-ADOPT mutant hit a snapshot failure with the same server diagnostic before its adoption assertion.
- **H2.** The named private server creates both `herdr.sock` and `herdr-client.sock` under `<home>/.config/herdr/sessions/s13/`. The r2 guard checked only the API path.
- **H3.** Under the iteration state directory, 8-, 9- and 10-digit Go temp suffixes put the client path at 103, 104 and 105 bytes. macOS allows 103 bytes plus NUL.

1. Refuse a non-physical or symlinked root and the account's herdr configuration tree. Before creating the private HOME or starting the server, check both socket paths against 103 bytes and name the longer path in the setup error. The test copies the real binary into that HOME. Its pinned executable is a small guard that verifies the exact HOME, the private path and session, safe argument forms, and socket type before **each** real herdr invocation, including the worker’s snapshots. It removes inherited environment and supplies just private HOME and a system PATH. Startup requires an absent socket. Client verbs require that private socket to exist. Every command uses `--session s13` and an explicit, argument-checked operation. The only server-only form is the named-session startup measured in E4. Stop uses the same guard and private socket. The real default socket and operator sessions are outside the command’s reachable configuration.
2. Start the server with the measured `env -i HOME=<private> PATH=/usr/bin:/bin <herdr> --session s13 server` recipe. Wait on the socket artifact with a deadline. Verify an empty protocol-22/version-0.9.3 API snapshot. Create one workspace with both cwd and label, read its real identities from a snapshot, then seed `run=ready`. Metadata arguments follow the measured pane-ID-first order. All fixture controls and server logs are private.
3. Reuse the S12 signed-start fixture with the real production launcher, prepared worktree, mint, credentials store, config and kernel locks. Install the test executable at the fixture's real World binary path and pin its bytes before signing. The test binary’s internal worker bridge recognizes the same worker verb and opaque action ID. It calls `runOperatorHerdrWorker` with a real controlling terminal, process birth, checked ticket, actual agent-run wrapper and stores. The synthetic account HOME, clock and paired health/session replies come from fixtures. The health reply and token checks exercise the production request path within the worker while keeping the daemon and agent synthetic. The worker bridge is compiled only into the tests.
4. Production preflight, reservation, 32-byte ticket, metadata write, pre-dispatch snapshot, `pane run`, first observation and receipt recording run normally. The fake Codex holds its TTY open until a private release artifact so the controller can measure the one-shot observation, capture the agent PID and adopt the observed receipt. Require run ID, digest, positive PID and birth, expected receipt version, marker in pane read-back, one consumed ticket, one audit line for pane dispatch and one marker for confined agent execution. The marker is absent from the sent command and cannot self-match its terminal echo. Release the agent, wait for the stopped receipt with the same PID and birth, and require the same single workspace, pane, terminal and run token in the final snapshot. Fixture waits have finite deadlines. Stop the private server and reap the owned launcher before removing the private HOME.

Require one real herdr run with the unmodified milestone, and one with the exact receipt-adoption mutant. The mutant uses the same short-root setup and must fail on the adoption assertion after a single dispatch and a real observed receipt. Guard mutants exercise only the fake executable. The fake agent records one PID and checks its TTY, private Codex home, exact session presence and absence of `HERDR_*` environment.

### Chrome measurement

The controller's round-1 macOS readings used the installed Google Chrome and synthetic homes.

- **C1.** `$S/chrome-M2.nnxqzecm/chrome-1-base.chrome.json` recorded 2 browser PIDs, 21 owned helpers, zero survivors and 0 HOME matches. The Go package passed, then `outside.sh chrome` exited 2 with “Chrome HOME process census incomplete”.
- **C2.** `/bin/ps -Eww` exposed HOME for the controller shell. For Chrome it returned argv only. Remove the process-environment census.
- **C3.** S13's pristine driver wrote `Library/Application Support/Google/Chrome/Crashpad/settings.dat` into the synthetic outer home. With HOME held at the private home, the controller switched `CFFIXED_USER_HOME` between outer and private homes. Crashpad's `settings.dat` and RLZ's `flockfile` and `RlzStore.plist` followed that setting in both arms. Each arm left the other home empty, and neither profile received Crashpad files. An inherited override leaks to the outer home. Without the override, Chrome can fall back to the real login home.

The Chrome changes are test-only. `host/daemon/workbench_live_chrome_test.go` filters inherited `CFFIXED_USER_HOME` in `startWorkbenchChrome` and sets it to the same private directory as HOME. The existing fake child checks both values and the mock-keychain flag. `cmd/ailang-worldd/testdata/passkey_cdp.mjs` overrides both values after spreading the inherited environment. `passkey_page_driver_confine_darwin_test.go` now seeds both outer variables in its live control. Checked callers include `surface_live_chrome_test.go` and `surface_follow_chrome_test.go`, which share the daemon driver, and cmd's `startPasskeyBrowserFrom` and `TestPasskeyPageRecordsTheFixtures`, which delegate to the CDP script. Cmd has no existing fake-driver row. `TestMarketingChromeSixShots`, `scripts/capture_marketing.sh` and `scripts/marketing_capture.py` inherit HOME.

Run three alternating pristine/stage workbench pairs with fresh synthetic outer HOME and `CFFIXED_USER_HOME` in each arm. After the Go package verdict and a three-second drain, require at least two tagged browser PIDs, no surviving browser or helper by PID and birth, and both JS-on/off request controls. Record every file under the outer `Library/Application Support/Google/` in `*.chrome.json`. Paths outside that subtree, including Go telemetry, are outside this census. The unfixed base must produce a nonempty file list as the must-die control. The stage must produce an empty list. Then require the staged cmd passkey inherited-home row to pass. Revised live verdicts are **PENDING-OUTSIDE**.

The 604-line M2 patch changes `cmd/ailang-worldd/operator_herdr.go` and `cmd/ailang-worldd/operator_launch.go` in production. The clock, service fixture, peer transport, server instrumentation and Chrome changes belong to tests.

## 3. Named acceptance rows

Every new row uses a compiled exact selector and checks its own failure marker. The variant runner compiles the baseline, the unchanged stage and the mutation independently. It verifies the named stage control passed, then runs the mutated binary with only that row and its Go test parent setup. A killed row must fail with its intended assertion marker. Build errors, wrong rows, missing tests, and permission failures cannot count as kills.

| Milestone | Named row | Mutant | Assertion |
|---|---|---|---|
| M1 | `TestOperatorHerdrReviewAbsent` | K1-store | Exact blocker, destination and binding fields. |
| M1 | `TestOperatorHerdrSurface/absent-key` | K1-surface | Terminal GET and refused POST on live handler transport with unchanged evidence. PENDING-OUTSIDE. |
| M1 | `TestOperatorLaunchWorker/catalogue/published-herdr` | K3, K3b | Literal key and decoded review on a genuine published preset. K3 and K3b repeat the judge’s identical edit as separately named trials. |
| M1 | `TestOperatorLaunchWorker/catalogue/Agent` (existing) | K2 | Unpublished catalogue stays `{}` even under a live heartbeat. Whole `TestOperatorLaunchWorker` includes the RemoteCredentials sibling. |
| M1 | `TestOperatorHerdrAdmission/missing-destination` | J25b | Exact reservation conflict and untouched durable evidence. |
| M1 | `TestOperatorHerdrTicketStat` | J08 | Real stat accepted at matching UID, rejected at different UID. |
| M2 | `TestOperatorHerdrObservationWording/accepted` | OBS-LEGACY, OBS-LOG, OBS-DOUBLE-READ | Pending log and one run followed by one snapshot. |
| M2 | `TestOperatorHerdrObservationWording/transport-error` | OBS-TRANSPORT | The same incomplete reservation and broken transport result in the uncertain log. |
| M2 | `TestOperatorHerdrAdoptionTuple/lost-reply-exact-receipt` | OBS-LOSE-EXACT | Lost transport keeps an exact receipt adoptable. |
| M2 | `TestOperatorHerdrLiveGuard/wrong-home` | HERDR-HOME-GUARD | Wrong caller home refuses even for the fake executable. |
| M2 | `TestOperatorHerdrLiveGuard/wrong-session` | HERDR-SESSION-GUARD | Wrong session refuses. |
| M2 | `TestOperatorHerdrLiveGuard/bare-verb` | HERDR-BARE-GUARD | Bare argv hits the early invalid-scope refusal. |
| M2 | `TestOperatorHerdrLiveSocketLength` | HERDR-CLIENT-LEN | Accept a 103-byte client path and refuse a 104-byte client path with its full path in the diagnostic. Runs in the sandbox. |
| M2 | `TestOperatorHerdrLiveHandoff` | HERDR-ADOPT | Exact real receipt adopts after one dispatch and launch. PENDING-OUTSIDE. |
| M2 | `TestWorkbenchChromeUsesMockKeychain` (existing fake) | CHROME-HOME, CHROME-CFFIXED, CHROME-KEYCHAIN | The child sees private HOME, equal `CFFIXED_USER_HOME`, and mock keychain. |
| M2 | `TestWorkbenchLiveChromeDrill/js-on` and `/js-off` | Unfixed base | Request controls pass in both arms. The outer Google file census catches writes at base and is empty at stage. Both arms reap the tagged processes. PENDING-OUTSIDE. |
| M2 | `TestPasskeyBrowserConfinement/inherited-home-untouched` | Inherited outer HOME and `CFFIXED_USER_HOME` fixture | Real cmd Chrome runs with page storage enabled while the supplied outer home stays empty. PENDING-OUTSIDE. |

Judge equivalences J03, J07 and K4 stay as recorded in iteration 473. They are outside the named must-die set. J03 had identical `EEXIST` for current and dangling symlinks with exclusive create. J07’s measured FIFO had size zero with bytes buffered and the empty directory had link count two. K4 substitutes `len(items) > 0` for `len(items) != 0` on a Go map.

## 4. Acceptance and controller sequencing

`S=$HOME/.ailang/state/world-iter474/plan-scratch` denotes the planner’s tools and base/stage exports. `st-base` is a read-only Git archive of the exact base SHA. `st-M1` and `st-M2` are cumulative source exports. §7 rehearses both using a second independent archive. All gates write private logs, `.rc` and machine-readable fail sets. Each subprocess has a bounded deadline derived from `date +%s`. Guards for socket readiness, browser observation, receipt and fixture exit also have explicit deadlines. A sandbox denial is **UNINFORMATIVE UNDER SANDBOX**. Socket, HTTP listener, real herdr and Chrome acceptance runs are **PENDING-OUTSIDE**.

### Fast and paired baseline

Execute `python3 "$S/gates.py" fast M1 "$S/st-M1"` and the same invocation for `M2` and `st-M2`. Each runs the exact same commands on the pristine base first, then on the milestone. Fast runs the no-listener herdr and launch-worker families, root budget, whole store plain and race, lawratchet, repo Go build and repo AIL verification. Every requested added fast row must have a positive JSON pass event. The individual mutation selectors also run once against pristine with the exact same selector. A row absent in the pristine test source records ROW-ABSENT. Positive existing cases such as K2 and the Chrome fake-child controls record PASS on pristine. M2's fast gate also requires the exact fake Chrome row to pass at base and stage. The outside-only mutant cases compile in the sandbox and execute only when their original controls run outside.

Pin `AILANG_BIN` and `WORLD_PKG_AILANG_BIN` to `$HOME/.pinned-ailang/v0.64.1/ailang`. Give each leg separate, private `AILANG_STATE_DIR`, `AILANG_CACHE_DIR` and physical `TMPDIR`. The Go build cache also lives under the iteration directory. This avoids the shared observatory database and the symlinked sticky TMPDIR artifact affecting `TestEpisodeFinishCredentialsMismatch`. Real-tool package legs use the existing S12 `WORLD_TOOL_AILANG_BIN` pin at `$HOME/.pinned-ailang-tools/v0.64.1/ailang` for the separate tool role. Repo-wide `go test ./...` uses the CI-style optional-tool-unset profile, with both test trees on identical settings.

### PENDING-OUTSIDE commands

Run these commands on the planner stage trees **before** the executor. The aggregate command is `/bin/bash "$S/outside.sh" all`, in the order listed. The controller should run the short, decision-changing live controls first. Run the longer package legs serially under comparable host load.

| Purpose | Exact command |
|---|---|
| Private Herdr, base selector audit and real stage run | `/bin/bash "$S/outside.sh" herdr` |
| Chrome base leak control, stage outer-home confinement, both request modes, cleanup and cmd passkey | `/bin/bash "$S/outside.sh" chrome` |
| K1 live surface exact control and mutant | `/bin/bash "$S/outside.sh" mutants M1` |
| Real adoption mutant and live control | `/bin/bash "$S/outside.sh" mutants M2` |
| M1 HTTP surface, Unix-socket/TTY window, whole plain/race and guards | `/bin/bash "$S/outside.sh" whole M1` |
| M2 cumulative HTTP, socket/TTY, whole plain/race, guards and repository suite | `/bin/bash "$S/outside.sh" whole M2` |

The whole-package legs run `go test -count=1 -json` on cmd and daemon packages in plain and race modes with no stem selector or skips. Store plain/race runs in the fast gate. The cmd checks require a nonempty production-stem and reference inventory present in the full Go JSON run events and a passing `TestEpisodeFinishCredentialsMismatch` with the physical TMPDIR. Both stages also run whole `host/verifygate` and the exact broker subprocess credential-scrub row. The cumulative stage runs `go test -count=1 -json -p=2 ./...` as the repo gate. CI retains its normal caller configuration and tests.

The outside script computes pristine and stage failing test identities, including subtests, under identical invocations. Require no new failures. The optional se-tools role can reproduce the historical 11 cmd row-271 reds and the three S12 daemon row-271 census/grant reds. Those names are permitted only when present in the paired pristine run. No other base red is preapproved and a timer, skipped live row, build error, panic without a named failure, or socket denial never counts as acceptance. A base-red control measures the repository or environment for that leg and needs diagnosis before using it as an S13 gate.

## 5. Fixtures and tracked inventory

The only new repository file is `cmd/ailang-worldd/operator_herdr_live_test.go`. The controller includes it in M2. `git check-ignore -v --no-index` shows `*.out` at `.gitignore:17`. S12’s reused `cmd/ailang-worldd/testdata/herdr-e4/missing.out` is already tracked at the pinned base and appears in both exports. **New force-add paths are none.** The private fake executable, server logs, pane launch ledger, peer JSON and agent markers are runtime artifacts under the private fixture HOME. After commit, read the index with `git ls-files --error-unmatch cmd/ailang-worldd/operator_herdr_live_test.go cmd/ailang-worldd/testdata/herdr-e4/missing.out`.

## 5.1 Planner measurements

- Fresh archive, base and stage fast results, per-command rc and test JSON are under `$S/fastrun` and the run roots it records. The baseline interpreter check reported 16 required identities, 42 named core tests and 594 named se-tools tests with rc 0. Round-2 and round-3 mutation and apply logs are under `$S/revision-2` and `$S/revision-3`.
- Six M1 and twelve M2 sandbox-runnable variants compiled and were **KILLED**. `$S/mutants.disposition.ledger` records all exact selectors and base readings. K1-surface and HERDR-ADOPT compiled with rc 0 and remain **PENDING-OUTSIDE**. No sandbox-run mutant survived.
- The accepted single-read observation's legacy mutant actually produced `blocked or uncertain; inspect service runner launch-status` for rc 0 plus the matching reservation. The unchanged-stage control asserted `herdr hand-off pending confirmation; inspect service runner launch-status` and one run plus one snapshot. The lost transport and exact-receipt controls also passed. Revised live herdr verdicts remain **PENDING-OUTSIDE**.
- The controller's H1 stage and mutant logs are `$S/herdr-M2.kp3tkjs7/herdr-stage.log` and `$S/mutants-M2-outside.i2w2f3f4/HERDR-ADOPT-mutant.log`. H2 and H3 identify the client socket and the variable-length HOME. Round 3's 103-byte control passed and HERDR-CLIENT-LEN failed on the named 104-byte refusal. The short-root audit measured 67-byte API and 74-byte client paths and confirmed 0700 mode and cleanup. A fake-executable preflight refused both a long path and a symlinked root before creating HOME.
- The controller's C1–C3 readings are in §2. The revised fake Chrome control kills CHROME-CFFIXED on the child value assertion and still kills CHROME-HOME and CHROME-KEYCHAIN. A stubbed Node spawn rejected the pristine cmd environment (rc 17) and accepted both private home values and the mock-keychain flag at stage (rc 0). Revised live file and process readings are **PENDING-OUTSIDE**.
- With the live gate unset, the compiled Go row explicitly skipped (`$S/fastrun/m2b.log`).
- The tool audit compared the fenced scripts, patches and inventories byte-for-byte, checked syntax under macOS Bash and Python, rejected a wrong-stage commit probe and an unknown outside mode, and made both zero-test Go output and a zero-check gate fail. Its sandbox-denial control returned **UNINFORMATIVE UNDER SANDBOX**.


## 6. Tooling

The blocks below are the runnable sources. The controller can use their materialized copies in `$S`. To recover a tool from this plan, use the same anchored fence extraction as §7. Scripts use Python and grep, with no dependency on ripgrep.

````python gates.py
#!/usr/bin/env python3
"""S13 paired acceptance. All outputs are private to the iteration directory."""
import argparse
from contextlib import contextmanager
import json
import os
from pathlib import Path
import re
import shutil
import signal
import subprocess
import tempfile
import time

HOME = Path.home()
STATE = HOME / ".ailang/state/world-iter474"
S = STATE / "plan-scratch"
BASE = Path(os.environ.get("S13_BASE_TREE", str(S / "st-base")))
MODULE = "github.com/sunholo-data/ailang-world/"
CMD = "cmd/ailang-worldd"
DAEMON = "host/daemon"
STORE = "host/store"
HERDR = HOME / ".local/bin/herdr"
CHROME = Path("/Applications/Google Chrome.app/Contents/MacOS/Google Chrome")
CHROME_SELECTOR = "^TestWorkbenchLiveChromeDrill$"
ROW271 = {
    "TestCLIAgainstSeToolsDaemon", "TestCLINoGenesisIsNoWorldHead",
    "TestDemoSeedApprovalPacket", "TestDemoSeedEndToEnd",
    "TestDemoSeedManifestReferences", "TestDemoSeedProofStage",
    "TestDemoSeedReadTestCheck", "TestDemoSeedRejectsToolReportRefusals",
    "TestDemoSeedRosterKindMismatchRefuses", "TestDemoSeedWhyNamedLinks",
    "TestMarketingStillRoutes",
}
NEW = {
    "M1": {"TestOperatorHerdrReviewAbsent", "TestOperatorHerdrAdmission/missing-destination",
           "TestOperatorHerdrTicketStat", "TestOperatorLaunchWorker/catalogue/published-herdr"},
    "M2": {"TestOperatorHerdrObservationWording/accepted",
           "TestOperatorHerdrObservationWording/transport-error",
           "TestOperatorHerdrLiveGuard/wrong-home", "TestOperatorHerdrLiveGuard/wrong-session",
           "TestOperatorHerdrLiveGuard/bare-verb", "TestOperatorHerdrAdoptionTuple/lost-reply-exact-receipt",
           "TestOperatorHerdrLiveSocketLength"},
}
DAEMON_ROW271 = {"TestSeToolsA2AEndToEnd", "TestSeToolsDescriptorLiveExactEight",
                 "TestSeToolsMCPVisibilityFollowsGrants"}
SANDBOX_SIGNATURE = re.compile(
    r'(?:bind|listen|connect|openpty|grantpt)[^\n]{0,150}(?:operation not permitted|permission denied)',
    re.I,
)


def epoch():
    return int(subprocess.check_output(["/bin/date", "+%s"], text=True, timeout=5))


def make_out(prefix):
    return Path(tempfile.mkdtemp(prefix=prefix + ".", dir=S))


@contextmanager
def isolated(kind):
    with tempfile.TemporaryDirectory(prefix="g.", dir=STATE) as tmp:
        root = Path(tmp)
        for name in ("s", "c", "t", "home"):
            (root / name).mkdir(mode=0o700)
        ail = str(HOME / ".pinned-ailang/v0.64.1/ailang")
        cache = STATE / "go-cache"
        cache.mkdir(mode=0o700, exist_ok=True)
        env = {
            "PATH": "/opt/homebrew/bin:/usr/bin:/bin:/usr/sbin:/sbin",
            "HOME": str(HOME), "GOPATH": str(HOME / "go"),
            "GOCACHE": str(cache), "GOMODCACHE": str(HOME / "go/pkg/mod"),
            "GOPROXY": "off", "GIT_OPTIONAL_LOCKS": "0",
            "AILANG_BIN": ail, "WORLD_PKG_AILANG_BIN": ail,
            "WORLD_TOOL_AILANG_BIN": str(HOME / ".pinned-ailang-tools/v0.64.1/ailang"),
            "WORLD_EXEC_NODE": "/opt/homebrew/bin/node",
            "WORLD_REQUIRE_SSH_KEYGEN": "1",
            "AILANG_STATE_DIR": str(root / "s"), "AILANG_CACHE_DIR": str(root / "c"),
            "TMPDIR": str(root / "t"), "TERM": "dumb",
        }
        if kind == "ci":
            del env["WORLD_TOOL_AILANG_BIN"]
        if kind == "herdr":
            with tempfile.TemporaryDirectory(prefix="w474h.", dir="/private/tmp") as herdr_dir:
                env.update(WORLD_S13_HERDR=str(HERDR), WORLD_S13_ROOT=str(Path(herdr_dir).resolve(strict=True)))
                yield env, root
            return
        if kind == "chrome":
            env.update(WORLD_CHROME=str(CHROME), HOME=str(root / "home"), CFFIXED_USER_HOME=str(root / "home"))
        yield env, root


def bounded(argv, tree, env, log, seconds, sample=None):
    deadline = epoch() + seconds
    begin = time.monotonic()
    with log.open("wb") as stream:
        child = subprocess.Popen(argv, cwd=tree, env=env, stdout=stream, stderr=subprocess.STDOUT,
                                 start_new_session=True)
        try:
            if sample:
                sample(child.pid, deadline, log)
            rc = child.wait(timeout=max(0.01, deadline - epoch()))
        except subprocess.TimeoutExpired:
            stream.write(b"\nBOUND EXCEEDED\n")
            rc = 124
        finally:
            if child.returncode is None:
                try:
                    os.killpg(child.pid, signal.SIGKILL)
                except ProcessLookupError:
                    pass
                child.wait(timeout=5)
    log.with_suffix(".rc").write_text(f"{rc}\n")
    print(f"{log.stem} rc={rc} time={time.monotonic()-begin:.2f}s {log}", flush=True)
    return rc


def events(log, rc, require_tests=True):
    raw = log.read_text(errors="replace")
    if SANDBOX_SIGNATURE.search(raw) and rc != 0:
        raise RuntimeError(f"UNINFORMATIVE UNDER SANDBOX {log}")
    if rc not in (0, 1) or "panic: test timed out" in raw or "BOUND EXCEEDED" in raw:
        raise RuntimeError(f"invalid Go result rc={rc} {log}")
    passed, failed, skipped, ran, packages = set(), set(), set(), set(), {}
    for line in raw.splitlines():
        try:
            row = json.loads(line)
        except ValueError:
            continue
        action, pkg = row.get("Action"), row.get("Package", "")
        test = row.get("Test")
        if action in ("build-fail",) or row.get("FailedBuild"):
            raise RuntimeError(f"Go test build error {log}")
        if test:
            name = (pkg.removeprefix(MODULE), test)
            buckets = {"pass": passed, "fail": failed, "skip": skipped, "run": ran}
            if action in buckets:
                buckets[action].add(name)
        elif action in ("pass", "fail", "skip") and pkg:
            packages[pkg] = action
    if not packages or (require_tests and not passed and not failed):
        raise RuntimeError(f"vacuous or incomplete Go result {log}")
    unexplained = [p for p, action in packages.items() if action == "fail" and
                   not any(pkg == p.removeprefix(MODULE) for pkg, _ in failed)]
    if unexplained or (rc == 0) != (not failed):
        raise RuntimeError(f"unattributed Go failure {unexplained} {log}")
    log.with_suffix(".fails").write_text("".join(f"{p} {t}\n" for p, t in sorted(failed)))
    return passed, failed, skipped, ran, packages


def run_go(tree, out, label, args, minutes=5, kind="plain", require_tests=True, sample=None):
    log = out / (label + ".log")
    with isolated(kind) as (env, root):
        monitor = None if sample is None else lambda pid, deadline, log: sample(root, env, pid, deadline, log)
        rc = bounded(["go", "test", "-count=1", "-json", f"-timeout={minutes}m", *args],
                     tree, env, log, minutes * 60 + 90, monitor)
    return events(log, rc, require_tests)


def compare(tree, out, name, args, minutes=5, *, allowed=frozenset(), kind="plain"):
    base = run_go(BASE, out, name + "-base", args, minutes, kind=kind)
    stage = run_go(tree, out, name + "-stage", args, minutes, kind=kind)
    if base[4].keys() != stage[4].keys():
        raise RuntimeError(f"package census changed in {name}")
    new_failures = stage[1] - base[1]
    disappeared = base[1] - stage[1]
    print(f"{name} BASE_RED={len(base[1])} STAGE_RED={len(stage[1])} "
          f"NEW_RED={len(new_failures)} CLEARED={len(disappeared)}")
    if new_failures:
        raise RuntimeError(f"{name} new failures {sorted(new_failures)}")
    unexpected = {(p, t) for p, t in base[1] if (p, t.split("/")[0]) not in allowed}
    if unexpected:
        raise RuntimeError(f"{name} unreviewed baseline failures {sorted(unexpected)}")
    return base, stage


def paired_command(tree, out, name, argv, seconds, marker=None):
    for label, src in (("base", BASE), ("stage", tree)):
        log = out / f"{name}-{label}.log"
        with isolated("plain") as (env, _):
            rc = bounded(argv, src, env, log, seconds)
        if rc or (marker and marker not in log.read_text()):
            raise RuntimeError(f"{name}-{label} was red or missing its positive marker {log}")


def assert_pass_count(label, checks):
    if not checks:
        raise RuntimeError(f"{label} gate had zero checks")
    print(f"{label} PASS count={len(checks)} " + " ".join(checks), flush=True)


def fast(tree, out, stage):
    checks = []
    live_rows = "LiveGuard|LiveSocketLength" if stage == "M2" else "LiveGuard"
    cmd_pattern = ("^(TestOperatorHerdr(Unavailable|HandoffAdapter|DispatchTicket|WorkerTicket|AdoptionTuple|"
                   f"TTYBinding|PaneRun|TerminalFence|TicketStat|ObservationWording|{live_rows})|"
                   "TestOperatorLaunchWorker|TestSessionRootBudgets)$")
    _, cmd = compare(tree, out, "fast-cmd", ["-run", cmd_pattern, "./" + CMD + "/"])
    checks.append("fast-cmd")
    _, store = compare(tree, out, "store-whole-plain", ["./" + STORE + "/"], 5)
    checks.append("store-whole-plain")
    compare(tree, out, "store-whole-race", ["-race", "./" + STORE + "/"], 8)
    checks.append("store-whole-race")
    required = NEW["M1"] | (NEW["M2"] if stage == "M2" else set())
    missing = required - {t for _, t in cmd[0] | store[0]}
    if missing:
        raise RuntimeError(f"missing named positive rows {sorted(missing)}")
    checks.extend(sorted(required))
    if stage == "M2":
        fake_chrome = "TestWorkbenchChromeUsesMockKeychain"
        base, staged = compare(tree, out, "chrome-fake",
                               ["-run", f"^{fake_chrome}$", "./" + DAEMON + "/"])
        if any((DAEMON, fake_chrome) not in rows[0] for rows in (base, staged)):
            raise RuntimeError("Chrome fake child did not pass its exact row")
        checks.append(fake_chrome)
    compare(tree, out, "lawratchet", ["./host/lawratchet/"])
    checks.append("lawratchet")
    paired_command(tree, out, "build", ["go", "build", "./..."], 900)
    checks.append("build")
    paired_command(tree, out, "verify-ail", ["/bin/bash", "scripts/verify_ail.sh"], 600,
                   "verify gate PASSED:")
    checks.append("verify-ail")
    assert_pass_count(f"FAST {stage}", checks)


def stem_names(tree, stage):
    root = tree / CMD
    stems = ("operator_herdr",) if stage == "M1" else ("operator_herdr", "operator_launch")
    symbols = ["validOperatorHerdrTicketStat", "observeOperatorHerdr", "runHerdrPane",
               "runOperatorHerdrWorker", "dispatchOperatorHerdr", "executeHerdrWorker"]
    if stage == "M2":
        symbols += ["operatorLaunchFailure", "launchPreparedOperatorStart", "executeOperatorLaunch",
                    "operatorLaunchStatus", "superviseOperatorLaunch"]
    symbol = re.compile(r"\b(?:" + "|".join(symbols) + r")\b")
    tests = set()
    for path in root.glob("*_test.go"):
        raw = path.read_text()
        if path.name.startswith(stems) or symbol.search(raw) or path.name == "operator_worker_test.go":
            tests.update(re.findall(r"^func (Test\w+)\(t \*testing\.T\)", raw, re.MULTILINE))
    if not tests:
        raise RuntimeError(f"{stage} stem inventory was empty")
    return tests


def outside(tree, out, stage):
    checks = []
    _, surface = compare(tree, out, "surface", ["-run", "^TestOperatorHerdrSurface$", "./" + DAEMON + "/"])
    if (DAEMON, "TestOperatorHerdrSurface/absent-key") not in surface[0]:
        raise RuntimeError("operator surface absent-key row did not pass")
    checks.append("surface")
    _, window = compare(tree, out, "window", ["-run", "^TestOperatorHerdrWindow$", "./" + CMD + "/"])
    if (CMD, "TestOperatorHerdrWindow/lost-reply-exact-receipt") not in window[0]:
        raise RuntimeError("herdr window did not exercise the receipt path")
    checks.append("window")
    for package, prefix in ((CMD, "cmd"), (DAEMON, "daemon")):
        for mode, flags in (("plain", []), ("race", ["-race"])):
            name = f"{prefix}-whole-{mode}"
            known = ROW271 if package == CMD else DAEMON_ROW271
            base_rows, stage_rows = compare(tree, out, name, [*flags, "./" + package + "/"], 25,
                                             allowed={(package, row) for row in known})
            if package == CMD:
                for source, rows in ((BASE, base_rows), (tree, stage_rows)):
                    expected = {(CMD, t) for t in stem_names(source, stage)}
                    missing = expected - rows[3]
                    if missing or (CMD, "TestEpisodeFinishCredentialsMismatch") not in rows[0]:
                        raise RuntimeError(f"{name} missing stem rows {sorted(missing)} or plain-TMPDIR control")
                    print(f"{name} STEMS {source.name} count={len(expected)}")
            checks.append(name)
    for name, args in (
        ("verifygate", ["./host/verifygate/"]),
        ("broker-subprocess", ["-run", "^TestEverySubprocessSiteIsDrivenAndScrubsTheRegistryCredential$", "./host/broker/"]),
    ):
        compare(tree, out, name, args, 20)
        checks.append(name)
    if stage == "M2":
        compare(tree, out, "whole-repo", ["-p=2", "./..."], 35, kind="ci")
        checks.append("whole-repo")
    assert_pass_count(f"OUTSIDE {stage}", checks)


def herdr(tree, out):
    if not HERDR.is_file() or not os.access(HERDR, os.X_OK):
        raise RuntimeError("PENDING-OUTSIDE live herdr binary absent")
    args = ["-run", "^TestOperatorHerdrLiveHandoff$", "./" + CMD + "/"]
    base = run_go(BASE, out, "herdr-base", args, kind="herdr", require_tests=False)
    if base[3] or base[1]:
        raise RuntimeError("unexpected live row on the pristine base")
    print("herdr-base ROW ABSENT")
    log = out / "herdr-stage.log"
    # go test -count=1 prevents a cache hit on the live instrument.
    stage = run_go(tree, out, "herdr-stage", args, kind="herdr")
    if (CMD, "TestOperatorHerdrLiveHandoff") not in stage[0] or stage[1] or "one pane run, one confined launch, adopted" not in log.read_text():
        raise RuntimeError("live instrument skipped or missing the exact launch/receipt evidence")
    assert_pass_count("HERDR", ["private-socket-single-dispatch-adoption"])


def process_table():
    out = subprocess.check_output(["/bin/ps", "-axww", "-o", "pid=", "-o", "ppid=", "-o", "lstart=", "-o", "command="],
                                  text=True, timeout=5)
    rows = {}
    for line in out.splitlines():
        fields = line.split(None, 7)
        if len(fields) == 8 and fields[0].isdigit() and fields[1].isdigit():
            rows[int(fields[0])] = (int(fields[1]), " ".join(fields[2:7]), fields[7])
    if not rows:
        raise RuntimeError("empty process instrument")
    return rows


def outer_home_google_files(home):
    google = home / "Library/Application Support/Google"

    def raise_error(error):
        raise error

    try:
        return sorted(str((Path(parent) / name).relative_to(home))
                      for parent, _, names in os.walk(google, onerror=raise_error)
                      for name in names)
    except FileNotFoundError as err:
        if err.filename == str(google):
            return []
        raise


def chrome_probe(root, env, _child, deadline, log):
    tagged, helpers = {}, {}
    profile_arg = "--user-data-dir=" + env["TMPDIR"] + "/"
    sync_until, table = None, {}
    while epoch() < deadline:
        table = process_table()
        for pid, (parent, birth, cmd) in table.items():
            if cmd.startswith(str(CHROME) + " ") and profile_arg in cmd:
                tagged[pid] = birth
            elif parent in tagged or parent in helpers or (
                profile_arg in cmd and "Google Chrome Helper" in cmd
            ):
                helpers[pid] = birth
        # The Go JSON package verdict is the completion artifact.
        data = log.read_text(errors="replace")
        completed = False
        for line in data.splitlines():
            try:
                entry = json.loads(line)
            except ValueError:
                continue
            if (entry.get("Package") == MODULE + DAEMON and "Test" not in entry and
                    entry.get("Action") in ("pass", "fail")):
                completed = True
                break
        if completed and sync_until is None:
            sync_until = time.monotonic() + 3
        if sync_until is not None and time.monotonic() >= sync_until:
            break
        time.sleep(0.10)
    else:
        raise RuntimeError(f"Chrome observation deadline before post-verdict census: {log}")
    remaining = {pid for pid, birth in (tagged | helpers).items()
                 if pid in table and table[pid][1] == birth}
    report = {
        "browser_pids": len(tagged), "owned_helper_pids": len(helpers),
        "remaining_pids": sorted(remaining),
        "outer_home_files": outer_home_google_files(root / "home"),
    }
    log.with_suffix(".chrome.json").write_text(json.dumps(report, indent=2) + "\n")
    print(f"{log.stem} Chrome process and outer-home observation {report}", flush=True)


def chrome(tree, out):
    if not CHROME.is_file() or not os.access(CHROME, os.X_OK):
        raise RuntimeError("PENDING-OUTSIDE real Chrome executable absent")
    checks = []
    args = ["-run", CHROME_SELECTOR, "./" + DAEMON + "/"]
    for i in range(1, 4):
        order = (("base", BASE), ("stage", tree))
        for label, src in order if i % 2 else tuple(reversed(order)):
            name = f"chrome-{i}-{label}"
            rows = run_go(src, out, name, args, kind="chrome", sample=chrome_probe)
            required = {(DAEMON, "TestWorkbenchLiveChromeDrill/" + suffix) for suffix in ("js-on", "js-off")}
            if rows[1] or not required <= rows[0]:
                raise RuntimeError(f"{name} live GET/POST control failed")
            report = json.loads((out / (name + ".chrome.json")).read_text())
            if report["browser_pids"] < 2:
                raise RuntimeError(f"{name} saw fewer than two fixture browsers")
            if report["remaining_pids"]:
                raise RuntimeError(f"{name} leaked owned Chrome processes: {report['remaining_pids']}")
            files = report["outer_home_files"]
            if label == "base":
                if not files:
                    raise RuntimeError(f"{name} missing must-die control: no Chrome files in outer HOME")
                print(f"{name} BASE_LEAK_DETECTED {files}", flush=True)
            elif files:
                raise RuntimeError(f"{name} wrote Chrome files into outer HOME: {files}")
            else:
                print(f"{name} STAGE_OUTER_HOME_CLEAN", flush=True)
            checks.append(name)

    cmd_row = "TestPasskeyBrowserConfinement/inherited-home-untouched"
    selector = "/".join(f"^{part}$" for part in cmd_row.split("/"))
    rows = run_go(tree, out, "chrome-cmd-stage", ["-run", selector, "./" + CMD + "/"], kind="chrome")
    if rows[1] or (CMD, cmd_row) not in rows[0]:
        raise RuntimeError("cmd passkey Chrome's inherited-home control did not pass")
    checks.append("cmd-passkey-inherited-home")
    assert_pass_count("CHROME", checks)


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("mode", choices=("fast", "outside", "herdr", "chrome", "commit"))
    parser.add_argument("stage", choices=("M1", "M2"))
    parser.add_argument("tree", type=Path)
    args = parser.parse_args()
    tree = args.tree.resolve()
    out = make_out(f"{args.mode}-{args.stage}")
    print(f"LOG_ROOT {out}", flush=True)
    if not (tree / "go.mod").is_file() or not (BASE / "go.mod").is_file():
        raise RuntimeError("missing stage or pristine base tree")
    if args.mode == "commit":
        from snapshot import compare as source_delta
        changed, deleted = source_delta(S / ("st-" + args.stage), tree)
        if changed or deleted:
            raise RuntimeError(f"commit tree differs from preflight stage: {changed} {deleted}")
        fast(tree, out, args.stage)
        outside(tree, out, args.stage)
        if args.stage == "M2":
            herdr(tree, out)
            chrome(tree, out)
        assert_pass_count(f"COMMIT {args.stage}", ["fast", "outside"] + (["herdr", "chrome"] if args.stage == "M2" else []))
    elif args.mode == "fast":
        fast(tree, out, args.stage)
    elif args.mode == "outside":
        outside(tree, out, args.stage)
    elif args.mode == "herdr":
        herdr(tree, out)
    else:
        chrome(tree, out)


if __name__ == "__main__":
    try:
        main()
    except (OSError, RuntimeError, subprocess.SubprocessError) as err:
        print(err, flush=True)
        raise SystemExit(2)
````

````python snapshot.py
#!/usr/bin/env python3
"""Cumulative snapshot and an exact inventory of product changes."""
import argparse
from hashlib import sha256
import os
from pathlib import Path
import shutil

PLAN_FILES = {
    "design_docs/planned/w-world-address-bar-verbs-v4s13-sprint-plan.md",
    "design_docs/planned/sprint_w-world-address-bar-verbs-v4s13.json",
}
SCRATCH = {".git", ".ailang", ".codex", "__pycache__"}


def inventory(root):
    paths = {}
    for parent, directories, filenames in os.walk(root):
        top = Path(parent)
        for name in sorted(directories + filenames):
            if name in SCRATCH:
                if name in directories:
                    directories.remove(name)
                continue
            path = top / name
            rel = str(path.relative_to(root))
            if rel in PLAN_FILES:
                continue
            if path.is_symlink():
                paths[rel] = ("link", os.readlink(path))
                if name in directories:
                    directories.remove(name)
            elif path.is_file():
                paths[rel] = (path.stat().st_mode & 0o777, sha256(path.read_bytes()).hexdigest())
    if not paths:
        raise RuntimeError(f"empty tree inventory {root}")
    return paths


def compare(base, tree):
    before, after = inventory(base), inventory(tree)
    added = set(after) - set(before)
    deleted = set(before) - set(after)
    modified = {p for p in set(before) & set(after) if before[p] != after[p]}
    return [(("A" if p in added else "M"), p) for p in sorted(added | modified)], sorted(deleted)


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("base", type=Path)
    parser.add_argument("tree", type=Path)
    parser.add_argument("snapshot", type=Path)
    parser.add_argument("expected", type=Path)
    args = parser.parse_args()
    delta, deleted = compare(args.base, args.tree)
    expected = args.expected.read_text().splitlines()
    actual = sorted([path for _, path in delta] + deleted)
    if not expected or actual != expected:
        raise SystemExit(f"snapshot inventory mismatch: expected {expected}, got {actual}")
    dest = args.snapshot
    dest.mkdir(parents=True, exist_ok=False)
    (dest / "STATUS").write_text("".join(f"{mode} {path}\n" for mode, path in delta))
    (dest / "DELETED").write_text("".join(path + "\n" for path in deleted))
    hashes = []
    for _, path in delta:
        source, copy = args.tree / path, dest / path
        if not source.is_file() or source.is_symlink():
            raise SystemExit(f"S13 patch contract expects a regular file: {path}")
        copy.parent.mkdir(parents=True, exist_ok=True)
        shutil.copy2(source, copy)
        digest = sha256(source.read_bytes()).hexdigest()
        if sha256(copy.read_bytes()).hexdigest() != digest:
            raise SystemExit(f"snapshot byte mismatch {path}")
        hashes.append(f"{digest}  {path}\n")
    if not hashes:
        raise SystemExit("empty snapshot manifest")
    (dest / "MANIFEST.sha256").write_text("".join(hashes))
    print(f"SNAPSHOT_OK {dest.name} files={len(delta)} deleted={len(deleted)}")


if __name__ == "__main__":
    main()
````

````python named-mutants.py
#!/usr/bin/env python3
"""Compile one isolated mutant, run one anchored row, and restore source bytes."""
import argparse
import json
from pathlib import Path
import shutil
import sys
import tempfile

sys.dont_write_bytecode = True
from gates import BASE, CMD, S, STATE, MODULE, bounded, events, isolated, make_out

HERE = Path(__file__).resolve().parent


def edit_source(tree, edits):
    for name, old, new in edits:
        p = tree / name
        raw = p.read_text()
        if raw.count(old) != 1:
            raise RuntimeError(f"{name} patch anchor count {raw.count(old)}")
        p.write_text(raw.replace(old, new))


def run_row(tree, case, exe, out, *, variant):
    pkg = case["pkg"]
    log = out / (case["id"] + "-" + variant + ".log")
    kind = "herdr" if case["id"] == "HERDR-ADOPT" else "plain"
    with isolated(kind) as (env, _):
        rc = bounded(["go", "tool", "test2json", "-t", "-p", MODULE + pkg, str(exe), "-test.v=test2json",
                      "-test.count=1", "-test.timeout=4m", "-test.run=" + case["selector"]],
                     tree / pkg, env, log, 300)
    parsed = events(log, rc, require_tests=variant != "base")
    selected = (pkg, case["name"])
    wrong = {row for row in parsed[3] if row[0] != pkg or not (
        row[1] == case["name"] or case["name"].startswith(row[1] + "/")
        or row[1].startswith(case["name"] + "/")
    )}
    if wrong:
        raise RuntimeError(f"{case['id']} ran unrelated rows {sorted(wrong)}")
    return rc, log, parsed, selected


def compile_pkg(tree, case, exe, out, variant):
    with isolated("plain") as (env, _):
        rc = bounded(["go", "test", "-c", "-o", str(exe), "./" + case["pkg"] + "/"], tree, env,
                     out / (case["id"] + "-" + variant + "-compile.log"), 300)
    if rc or not exe.is_file():
        raise RuntimeError(f"{case['id']} {variant} did not compile")


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("tree", type=Path)
    parser.add_argument("stage", choices=("M1", "M2"))
    parser.add_argument("mode", choices=("fast", "outside", "compile-outside"))
    parser.add_argument("ids", nargs="*")
    args = parser.parse_args()
    modes = {"outside", "compile-outside"}
    scope = "outside" if args.mode in modes else "fast"
    cases = [c for c in json.loads((HERE / "named-mutants.json").read_text())
             if c["stage"] == args.stage and c["mode"] == scope]
    if args.ids:
        if set(args.ids) - {c["id"] for c in cases}:
            raise RuntimeError("unknown mutant id or it belongs to another stage/mode")
        cases = [c for c in cases if c["id"] in args.ids]
    if not cases:
        raise RuntimeError("vacuous mutation gate: no selected cases")
    markers = json.loads((HERE / "mutation-markers.json").read_text())
    out = make_out(f"mutants-{args.stage}-{args.mode}")
    print(f"LOG_ROOT {out}", flush=True)
    records, failures = [], 0
    with tempfile.TemporaryDirectory(prefix="mut.", dir=STATE) as scratch:
        root = Path(scratch)
        study = root / "tree"
        shutil.copytree(args.tree, study, symlinks=True,
                        ignore=shutil.ignore_patterns(".git", ".ailang", ".codex"))
        exe = root / "killer.test"
        base_exe = root / "base.test"
        for case in cases:
            mid = case["id"]
            original = {name: (study / name).read_bytes() for name, _, _ in case["edits"]}
            if args.mode != "compile-outside":
                compile_pkg(BASE, case, base_exe, out, "base")
                base_rc, _, base, target = run_row(BASE, case, base_exe, out, variant="base")
                if base_rc != 0:
                    raise RuntimeError(f"{mid} exact pristine baseline was red")
                base_read = "PASS" if target in base[0] else "ROW-ABSENT"
                compile_pkg(study, case, exe, out, "control")
                rc, _, control, target = run_row(study, case, exe, out, variant="control")
                if rc or target not in control[0]:
                    raise RuntimeError(f"{mid} control did not positively pass its exact row")
            else:
                base_read = "PENDING-OUTSIDE"
            try:
                edit_source(study, case["edits"])
                compile_pkg(study, case, exe, out, "mutant")
                if args.mode == "compile-outside":
                    result = "PENDING-OUTSIDE COMPILED"
                else:
                    rc, log, report, target = run_row(study, case, exe, out, variant="mutant")
                    if not rc and target in report[0]:
                        result = "SURVIVED"
                        failures += 1
                    elif rc == 1 and target in report[1] and markers[mid] in log.read_text():
                        result = "KILLED"
                    else:
                        raise RuntimeError(f"{mid} named assertion did not fail as expected {log}")
            finally:
                for name, data in original.items():
                    (study / name).write_bytes(data)
            record = f"{mid} {result} base={base_read} {case['pkg']} {case['selector']}"
            records.append(record)
            print(record, flush=True)
            (out / "mutants.ledger").write_text("\n".join(records) + "\n")
    print(f"NAMED_MUTANTS count={len(records)} survivors={failures}")
    return int(bool(failures))


if __name__ == "__main__":
    try:
        raise SystemExit(main())
    except (OSError, RuntimeError) as err:
        print(err, flush=True)
        raise SystemExit(2)
````

````bash named-mutants.sh
#!/bin/bash
set -euo pipefail
D=$(cd "$(dirname "$0")" && pwd -P)
exec python3 "$D/named-mutants.py" "$@"
````

````json named-mutants.json
[
  {
    "stage": "M1",
    "id": "K1-store",
    "pkg": "host/store",
    "name": "TestOperatorHerdrReviewAbsent",
    "selector": "^TestOperatorHerdrReviewAbsent$",
    "mode": "fast",
    "expect": "KILLED",
    "reason": "Judge K1. The absent catalogue key looks ready.",
    "edits": [
      [
        "host/store/operator_review.go",
        "\treturn OperatorHerdrReview{Block: \"executable\"}\n}",
        "\treturn OperatorHerdrReview{}\n}"
      ]
    ],
    "disposition": "PENDING"
  },
  {
    "stage": "M1",
    "id": "K1-surface",
    "pkg": "host/daemon",
    "name": "TestOperatorHerdrSurface/absent-key",
    "selector": "^TestOperatorHerdrSurface$/^absent-key$",
    "mode": "outside",
    "expect": "KILLED",
    "reason": "Judge K1. The absent catalogue key looks ready.",
    "edits": [
      [
        "host/store/operator_review.go",
        "\treturn OperatorHerdrReview{Block: \"executable\"}\n}",
        "\treturn OperatorHerdrReview{}\n}"
      ]
    ],
    "disposition": "PENDING"
  },
  {
    "stage": "M1",
    "id": "K3",
    "pkg": "cmd/ailang-worldd",
    "name": "TestOperatorLaunchWorker/catalogue/published-herdr",
    "selector": "^TestOperatorLaunchWorker$/^catalogue$/^published-herdr$",
    "mode": "fast",
    "expect": "KILLED",
    "reason": "Both judge IDs are the same never-publish edit.",
    "edits": [
      [
        "cmd/ailang-worldd/operator_catalogue.go",
        "if len(items) != 0 {",
        "if false {"
      ]
    ],
    "disposition": "PENDING"
  },
  {
    "stage": "M1",
    "id": "K3b",
    "pkg": "cmd/ailang-worldd",
    "name": "TestOperatorLaunchWorker/catalogue/published-herdr",
    "selector": "^TestOperatorLaunchWorker$/^catalogue$/^published-herdr$",
    "mode": "fast",
    "expect": "KILLED",
    "reason": "Both judge IDs are the same never-publish edit.",
    "edits": [
      [
        "cmd/ailang-worldd/operator_catalogue.go",
        "if len(items) != 0 {",
        "if false {"
      ]
    ],
    "disposition": "PENDING"
  },
  {
    "stage": "M1",
    "id": "K2",
    "pkg": "cmd/ailang-worldd",
    "name": "TestOperatorLaunchWorker/catalogue/Agent",
    "selector": "^TestOperatorLaunchWorker$/^catalogue$/^Agent$",
    "mode": "fast",
    "expect": "KILLED",
    "reason": "Existing unpublished control. Unconditionally add _herdr.",
    "edits": [
      [
        "cmd/ailang-worldd/operator_catalogue.go",
        "if len(items) != 0 {",
        "if true {"
      ]
    ],
    "disposition": "PENDING"
  },
  {
    "stage": "M1",
    "id": "J25b",
    "pkg": "host/store",
    "name": "TestOperatorHerdrAdmission/missing-destination",
    "selector": "^TestOperatorHerdrAdmission$/^missing-destination$",
    "mode": "fast",
    "expect": "KILLED",
    "reason": "Judge J25b. Accept an interactive start with only the configuration digest.",
    "edits": [
      [
        "host/store/operator_review.go",
        "mintFact(a, \"launch_destination\") != \"\" && ",
        ""
      ]
    ],
    "disposition": "PENDING"
  },
  {
    "stage": "M1",
    "id": "J08",
    "pkg": "cmd/ailang-worldd",
    "name": "TestOperatorHerdrTicketStat",
    "selector": "^TestOperatorHerdrTicketStat$",
    "mode": "fast",
    "expect": "KILLED",
    "reason": "Judge J08 translated into the equivalent positive predicate. Drop only the uid check.",
    "edits": [
      [
        "cmd/ailang-worldd/operator_herdr.go",
        "int(st.Sys().(*syscall.Stat_t).Uid) == uid && ",
        ""
      ]
    ],
    "disposition": "PENDING"
  },
  {
    "stage": "M2",
    "id": "OBS-LEGACY",
    "pkg": "cmd/ailang-worldd",
    "name": "TestOperatorHerdrObservationWording/accepted",
    "selector": "^TestOperatorHerdrObservationWording$/^accepted$",
    "mode": "fast",
    "expect": "KILLED",
    "reason": "Report the old uncertain class on an accepted call with a reservation pending.",
    "edits": [
      [
        "cmd/ailang-worldd/operator_herdr.go",
        "if launch.Phase == \"reserved\" {\n\t\treturn errOperatorHerdrPending",
        "if launch.Phase == \"reserved\" {\n\t\treturn errOperatorHerdrUncertain"
      ]
    ],
    "disposition": "PENDING"
  },
  {
    "stage": "M2",
    "id": "OBS-LOG",
    "pkg": "cmd/ailang-worldd",
    "name": "TestOperatorHerdrObservationWording/accepted",
    "selector": "^TestOperatorHerdrObservationWording$/^accepted$",
    "mode": "fast",
    "expect": "KILLED",
    "reason": "Return pending internally but keep the old runner log line.",
    "edits": [
      [
        "cmd/ailang-worldd/operator_launch.go",
        "return errOperatorHerdrPending.Error()",
        "return \"blocked or uncertain; inspect service runner launch-status\""
      ]
    ],
    "disposition": "PENDING"
  },
  {
    "stage": "M2",
    "id": "OBS-TRANSPORT",
    "pkg": "cmd/ailang-worldd",
    "name": "TestOperatorHerdrObservationWording/transport-error",
    "selector": "^TestOperatorHerdrObservationWording$/^transport-error$",
    "mode": "fast",
    "expect": "KILLED",
    "reason": "Treat a failed pane transport as an acknowledged request.",
    "edits": [
      [
        "cmd/ailang-worldd/operator_herdr.go",
        "if runErr != nil && errors.Is(observed, errOperatorHerdrPending) {",
        "if runErr != nil && false {"
      ]
    ],
    "disposition": "PENDING"
  },
  {
    "stage": "M2",
    "id": "OBS-DOUBLE-READ",
    "pkg": "cmd/ailang-worldd",
    "name": "TestOperatorHerdrObservationWording/accepted",
    "selector": "^TestOperatorHerdrObservationWording$/^accepted$",
    "mode": "fast",
    "expect": "KILLED",
    "reason": "Add a second read-only observation. This mutant still dispatches once.",
    "edits": [
      [
        "cmd/ailang-worldd/operator_herdr.go",
        "observed := observeOperatorHerdr(ctx, job, call)",
        "observed := observeOperatorHerdr(ctx, job, call)\n\t_ = observeOperatorHerdr(ctx, job, call)"
      ]
    ],
    "disposition": "PENDING"
  },
  {
    "stage": "M2",
    "id": "OBS-LOSE-EXACT",
    "pkg": "cmd/ailang-worldd",
    "name": "TestOperatorHerdrAdoptionTuple/lost-reply-exact-receipt",
    "selector": "^TestOperatorHerdrAdoptionTuple$/^lost-reply-exact-receipt$",
    "mode": "fast",
    "expect": "KILLED",
    "reason": "Downgrade an exact observed receipt if pane run returned an error.",
    "edits": [
      [
        "cmd/ailang-worldd/operator_herdr.go",
        "if runErr != nil && errors.Is(observed, errOperatorHerdrPending) {",
        "if runErr != nil {"
      ]
    ],
    "disposition": "PENDING"
  },
  {
    "stage": "M2",
    "id": "HERDR-ADOPT",
    "pkg": "cmd/ailang-worldd",
    "name": "TestOperatorHerdrLiveHandoff",
    "selector": "^TestOperatorHerdrLiveHandoff$",
    "mode": "outside",
    "expect": "KILLED",
    "reason": "Refuse adoption even after verifying the exact live tuple.",
    "edits": [
      [
        "cmd/ailang-worldd/operator_herdr.go",
        "\treturn nil\n}\n\nfunc (e serviceEnv) runOperatorHerdrWorker",
        "\treturn errOperatorHerdrUncertain\n}\n\nfunc (e serviceEnv) runOperatorHerdrWorker"
      ]
    ],
    "disposition": "PENDING"
  },
  {
    "stage": "M2",
    "id": "HERDR-CLIENT-LEN",
    "pkg": "cmd/ailang-worldd",
    "name": "TestOperatorHerdrLiveSocketLength",
    "selector": "^TestOperatorHerdrLiveSocketLength$",
    "mode": "fast",
    "expect": "KILLED",
    "reason": "Check the API socket length alone and overlook the longer client socket.",
    "edits": [
      [
        "cmd/ailang-worldd/operator_herdr_live_test.go",
        "client := filepath.Join(filepath.Dir(api), \"herdr-client.sock\")\n\tfor _, socket := range []string{client, api} {",
        "for _, socket := range []string{api} {"
      ]
    ],
    "disposition": "PENDING"
  },
  {
    "stage": "M2",
    "id": "HERDR-HOME-GUARD",
    "pkg": "cmd/ailang-worldd",
    "name": "TestOperatorHerdrLiveGuard/wrong-home",
    "selector": "^TestOperatorHerdrLiveGuard$/^wrong-home$",
    "mode": "fast",
    "expect": "KILLED",
    "reason": "Only used with a fake executable. Accept the wrong caller HOME.",
    "edits": [
      [
        "cmd/ailang-worldd/operator_herdr_live_test.go",
        "[ \"${HOME:-}\" = \"$private\" ] && [ -d \"$private\" ]",
        "[ -d \"$private\" ]"
      ]
    ],
    "disposition": "PENDING"
  },
  {
    "stage": "M2",
    "id": "HERDR-SESSION-GUARD",
    "pkg": "cmd/ailang-worldd",
    "name": "TestOperatorHerdrLiveGuard/wrong-session",
    "selector": "^TestOperatorHerdrLiveGuard$/^wrong-session$",
    "mode": "fast",
    "expect": "KILLED",
    "reason": "Only used with a fake executable. Omit the private session equality check.",
    "edits": [
      [
        "cmd/ailang-worldd/operator_herdr_live_test.go",
        "[ \"$1\" = --session ] && [ \"$2\" = s13 ] || exit 91",
        "[ \"$1\" = --session ] || exit 91"
      ]
    ],
    "disposition": "PENDING"
  },
  {
    "stage": "M2",
    "id": "HERDR-BARE-GUARD",
    "pkg": "cmd/ailang-worldd",
    "name": "TestOperatorHerdrLiveGuard/bare-verb",
    "selector": "^TestOperatorHerdrLiveGuard$/^bare-verb$",
    "mode": "fast",
    "expect": "KILLED",
    "reason": "Only used with a fake executable. Demonstrates the shell's early invalid-scope fence and exact exit class.",
    "edits": [
      [
        "cmd/ailang-worldd/operator_herdr_live_test.go",
        "[ \"$#\" -ge 3 ] && [ \"$1\" = --session ] && [ \"$2\" = s13 ] || exit 91",
        "if [ \"$#\" -ge 3 ]; then [ \"$1\" = --session ] && [ \"$2\" = s13 ] || exit 91; fi"
      ]
    ],
    "disposition": "PENDING"
  },
  {
    "stage": "M2",
    "id": "CHROME-HOME",
    "pkg": "host/daemon",
    "name": "TestWorkbenchChromeUsesMockKeychain",
    "selector": "^TestWorkbenchChromeUsesMockKeychain$",
    "mode": "fast",
    "expect": "KILLED",
    "reason": "Restore inherited HOME for the fake Chrome child.",
    "edits": [
      [
        "host/daemon/workbench_live_chrome_test.go",
        "\"HOME=\"+home,",
        "\"HOME=\"+os.Getenv(\"HOME\"),"
      ]
    ],
    "disposition": "PENDING"
  },
  {
    "stage": "M2",
    "id": "CHROME-CFFIXED",
    "pkg": "host/daemon",
    "name": "TestWorkbenchChromeUsesMockKeychain",
    "selector": "^TestWorkbenchChromeUsesMockKeychain$",
    "mode": "fast",
    "expect": "KILLED",
    "reason": "Drop the CFFIXED_USER_HOME override so the fake Chrome child inherits it.",
    "edits": [
      [
        "host/daemon/workbench_live_chrome_test.go",
        "key != \"CFFIXED_USER_HOME\" && ",
        ""
      ],
      [
        "host/daemon/workbench_live_chrome_test.go",
        "\t\t\"CFFIXED_USER_HOME=\"+home,\n",
        ""
      ]
    ],
    "disposition": "PENDING"
  },
  {
    "stage": "M2",
    "id": "CHROME-KEYCHAIN",
    "pkg": "host/daemon",
    "name": "TestWorkbenchChromeUsesMockKeychain",
    "selector": "^TestWorkbenchChromeUsesMockKeychain$",
    "mode": "fast",
    "expect": "KILLED",
    "reason": "Remove the mock-keychain switch from the fake Chrome child.",
    "edits": [
      [
        "host/daemon/workbench_live_chrome_test.go",
        "\"--use-mock-keychain\", ",
        ""
      ]
    ],
    "disposition": "PENDING"
  }
]
````

````json mutation-markers.json
{
  "K1-store": "absent _herdr must report only",
  "K1-surface": "preflight refusal:",
  "K3": "published preset must carry the runner's _herdr review",
  "K3b": "published preset must carry the runner's _herdr review",
  "K2": "refused preset readback:",
  "J25b": "refusal =",
  "J08": "foreign ticket uid passed",
  "OBS-LEGACY": "hand-off log =",
  "OBS-LOG": "hand-off log =",
  "OBS-TRANSPORT": "hand-off log =",
  "OBS-DOUBLE-READ": "want one run then one snapshot",
  "OBS-LOSE-EXACT": "lost reply with an exact receipt:",
  "HERDR-ADOPT": "adoption of the exact real receipt:",
  "HERDR-CLIENT-LEN": "104-byte client socket must be refused:",
  "HERDR-HOME-GUARD": "unsafe scope reached the fixture executable:",
  "HERDR-SESSION-GUARD": "unsafe scope reached the fixture executable:",
  "HERDR-BARE-GUARD": "unsafe scope reached the fixture executable:",
  "CHROME-HOME": "Chrome child HOME and argv:",
  "CHROME-CFFIXED": "Chrome child CFFIXED_USER_HOME =",
  "CHROME-KEYCHAIN": "Chrome child HOME and argv:"
}
````

````bash outside.sh
#!/bin/bash
# Controller: exact pre-executor acceptance legs against private stage exports.
set -euo pipefail
D=$(cd "$(dirname "$0")" && pwd -P)
case "${1:-}" in
  all)
    /bin/bash "$D/outside.sh" herdr
    /bin/bash "$D/outside.sh" chrome
    /bin/bash "$D/outside.sh" mutants M1
    /bin/bash "$D/outside.sh" mutants M2
    /bin/bash "$D/outside.sh" whole M1
    /bin/bash "$D/outside.sh" whole M2
    ;;
  herdr) exec python3 "$D/gates.py" herdr M2 "$D/st-M2";;
  chrome) exec python3 "$D/gates.py" chrome M2 "$D/st-M2";;
  whole)
    case "${2:-}" in M1|M2) m=$2;; *) exit 2;; esac
    exec python3 "$D/gates.py" outside "$m" "$D/st-$m"
    ;;
  mutants)
    case "${2:-}" in M1|M2) m=$2;; *) exit 2;; esac
    exec /bin/bash "$D/named-mutants.sh" "$D/st-$m" "$m" outside
    ;;
  *) echo "usage: outside.sh all | herdr | chrome | whole M1|M2 | mutants M1|M2" >&2; exit 2;;
esac
````

````bash commit-M1
#!/bin/bash
set -euo pipefail
D=$(cd "$(dirname "$0")" && pwd -P)
test "$#" -eq 1
exec python3 "$D/gates.py" commit "M1" "$1"
````

````bash commit-M2
#!/bin/bash
set -euo pipefail
D=$(cd "$(dirname "$0")" && pwd -P)
test "$#" -eq 1
# The herdr leg uses a fresh short physical root for each private session.
# The cumulative gate includes the fake-child assertion and real Chrome file controls.
exec python3 "$D/gates.py" commit "M2" "$1"
````

## 7. Executor and snapshot contract

Start at the pinned detached base with only the two untracked S13 plan files. The executor runs the extracted block verbatim from the worktree root. It uses `/usr/bin/patch -p1 -E` and refuses incomplete, fuzzy or offset application. It runs the paired fast gate and a positive PASS count after each milestone, then saves cumulative changed files, `STATUS`, `DELETED` and verified `MANIFEST.sha256`. Real execution snapshots go to `$HOME/.ailang/state/world-iter474/snap/M1` and `snap/M2`. The plan files are outside both snapshot manifests. The controller owns Git writes and the actual commits.

````bash extract-apply
PLAN=design_docs/planned/w-world-address-bar-verbs-v4s13-sprint-plan.md
awk -v marker='````bash apply' '$0==marker{f=1;next} f && $0=="````"{exit} f{print}' "$PLAN" | /bin/bash
````

````bash apply
#!/bin/bash
set -euo pipefail
export GIT_OPTIONAL_LOCKS=0
WT=$(git rev-parse --show-toplevel)
B=0026a22dd560efd8e074fc49906156623678d537
STATE="$HOME/.ailang/state/world-iter474"
S="$STATE/plan-scratch"
REL=design_docs/planned/w-world-address-bar-verbs-v4s13-sprint-plan.md
JSON=design_docs/planned/sprint_w-world-address-bar-verbs-v4s13.json
PLAN="$WT/$REL"
trap 'r=$?; printf "FINAL_APPLY_RC %s\n" "$r"' EXIT
test "$(git -C "$WT" rev-parse HEAD)" = "$B"
if git -C "$WT" symbolic-ref -q HEAD >/dev/null; then
  echo "expected detached base"; exit 2
fi
STATUS=$(git -C "$WT" status --porcelain --untracked-files=all)
while IFS= read -r line; do
  case "$line" in ''|"?? $REL"|"?? $JSON") ;; *) echo "unexpected worktree change: $line"; exit 2;; esac
done <<< "$STATUS"
test -s "$PLAN"
mkdir -p "$S"
R=$(mktemp -d "$STATE/apply.XXXXXX")
BASE="$R/base"
TOOLS="$R/tools"
mkdir "$BASE" "$TOOLS"
git -C "$WT" archive "$B" | /usr/bin/tar -xf - -C "$BASE"
case "${PLAN_APPLY_MODE:-executor}" in
  rehearsal)
    T="$R/export"; SNAPROOT="$R/snap"; mkdir "$T"
    git -C "$WT" archive "$B" | /usr/bin/tar -xf - -C "$T"
    ;;
  executor)
    T="$WT"; SNAPROOT="$STATE/snap"
    ;;
  *) exit 2;;
esac
export S13_BASE_TREE="$BASE" PYTHONDONTWRITEBYTECODE=1
printf 'APPLY_START_HEAD %s\nAPPLY_LOG_ROOT %s\nAPPLY_TREE %s\n' "$B" "$R" "$T"
extract() {
  awk -v marker="$1" '
    $0==marker{++seen; on=1; next}
    on && $0=="````"{on=0; ++closed; next}
    on{print}
    END{if(seen!=1 || closed!=1 || on) exit 2}
  ' "$PLAN" > "$2"
  test -s "$2"
}
F='````'
extract "${F}python gates.py" "$TOOLS/gates.py"
extract "${F}python snapshot.py" "$TOOLS/snapshot.py"
for m in M1 M2; do
  extract "${F}text changed-$m" "$R/changed-$m"
  extract "${F}diff $m" "$R/$m.patch"
  (cd "$T" && umask 022 && /usr/bin/patch -p1 -E < "$R/$m.patch") | tee "$R/patch-$m.log"
  if grep -Eiq 'offset|fuzz|FAILED|reject|malformed' "$R/patch-$m.log"; then exit 2; fi
  echo "APPLY_OK $m rc=0"
  python3 "$TOOLS/gates.py" fast "$m" "$T" | tee "$R/accept-$m.log"
  grep -Eq "^FAST $m PASS count=[1-9][0-9]* " "$R/accept-$m.log"
  python3 "$TOOLS/snapshot.py" "$BASE" "$T" "$SNAPROOT/$m" "$R/changed-$m"
  (cd "$SNAPROOT/$m" && /usr/bin/shasum -a 256 -c MANIFEST.sha256)
  if [ "${PLAN_APPLY_MODE:-executor}" = rehearsal ]; then
    diff -r "$T" "$S/st-$m" > "$R/roundtrip-$m.diff"
    echo "ROUND_TRIP_OK $m diff-r=0"
  fi
done
````

The controller runs `/bin/bash "$S/commit-M1.sh" <M1-tree>` and `/bin/bash "$S/commit-M2.sh" <M2-tree>` against the proposed stage bytes when gating the actual commits. Each gate compares the proposed tree against its matching planner stage and refuses empty results. It reports `COMMIT M1 PASS count=2` or `COMMIT M2 PASS count=4` after the paired fast and outside legs. M2 adds the real herdr and Chrome legs. Its Chrome gate repeats the outer-home base leak and stage confinement controls. Commit gates repeat the exact full-package readings and the result is valid only for the corresponding cumulative milestone snapshot. Verify the snapshot manifest before commit.

Round 3 ran the extracted apply with `PLAN_APPLY_MODE=rehearsal` on a fresh archive. The pristine archive matched `st-base` with `diff -r` rc 0. Both snapshot manifests verified. M1's manifest, test verdicts and 10 checks matched round 2. M2 adds the passing 103/104-byte socket-length row. The revised live hand-off and HERDR-ADOPT remain **PENDING-OUTSIDE**. The rehearsal log is `$S/revision-3/apply-final.log`.

````text executor-rehearsal
APPLY_START_HEAD 0026a22dd560efd8e074fc49906156623678d537
APPLY_LOG_ROOT /Users/voightkampff/.ailang/state/world-iter474/apply.KBlAt8
APPLY_OK M1 rc=0
FAST M1 PASS count=10
SNAPSHOT_OK M1 files=5 deleted=0
ROUND_TRIP_OK M1 diff-r=0
APPLY_OK M2 rc=0
FAST M2 PASS count=18
SNAPSHOT_OK M2 files=16 deleted=0
ROUND_TRIP_OK M2 diff-r=0
FINAL_APPLY_RC 0
````


## 8. Later sprint

No cut. C1 found zero Chrome survivors. M2 carries the measured home isolation fix and retains the survivor gate for the revised outside run.

## Appendix P. Compiled incremental patches

Apply M1 and M2 in order. Changed-file inventories are cumulative relative to the pristine base.

````text changed-M1
cmd/ailang-worldd/operator_catalogue_test.go
cmd/ailang-worldd/operator_herdr.go
cmd/ailang-worldd/operator_herdr_guards_test.go
host/daemon/surface_operator_herdr_test.go
host/store/operator_herdr_test.go
````

````diff M1
diff --git a/cmd/ailang-worldd/operator_catalogue_test.go b/cmd/ailang-worldd/operator_catalogue_test.go
--- a/cmd/ailang-worldd/operator_catalogue_test.go
+++ b/cmd/ailang-worldd/operator_catalogue_test.go
@@ -1,6 +1,7 @@
 package main
 
 import (
+	"encoding/json"
 	"errors"
 	"maps"
 	"os"
@@ -27,6 +28,17 @@
 	if err != nil {
 		t.Fatalf("missing signed start inputs: %v; catalogue %q", err, seen.Catalogue)
 	}
+	t.Run("published-herdr", func(t *testing.T) {
+		var items map[string]json.RawMessage
+		var review store.OperatorHerdrReview
+		if err := json.Unmarshal(seen.Catalogue, &items); err != nil {
+			t.Fatal(err)
+		}
+		raw, exists := items["_herdr"]
+		if !exists || json.Unmarshal(raw, &review) != nil || review != (store.OperatorHerdrReview{Block: "executable"}) {
+			t.Fatalf("published preset must carry the runner's _herdr review: %q", raw)
+		}
+	})
 	a, err := preview.Action(r.action.Episode, r.action.Task, seen.CatalogueGeneration)
 	if err != nil {
 		t.Fatal(err)
diff --git a/cmd/ailang-worldd/operator_herdr.go b/cmd/ailang-worldd/operator_herdr.go
--- a/cmd/ailang-worldd/operator_herdr.go
+++ b/cmd/ailang-worldd/operator_herdr.go
@@ -281,8 +281,7 @@
 	}
 	defer f.Close()
 	st, err := f.Stat()
-	if err != nil || !st.Mode().IsRegular() || st.Mode().Perm() != 0600 || st.Size() != 32 ||
-		int(st.Sys().(*syscall.Stat_t).Uid) != c.UID || st.Sys().(*syscall.Stat_t).Nlink != 1 {
+	if err != nil || !validOperatorHerdrTicketStat(st, c.UID) {
 		return store.ErrOperatorConflict
 	}
 	job := operatorLaunchJob{config: c, row: row, locks: [3]*os.File{nil, ep, life}, tty: tty}
@@ -295,3 +294,8 @@
 	}
 	return e.executeOperatorLaunch(proc, job, out)
 }
+
+func validOperatorHerdrTicketStat(st os.FileInfo, uid int) bool {
+	return st.Mode().IsRegular() && st.Mode().Perm() == 0600 && st.Size() == 32 &&
+		int(st.Sys().(*syscall.Stat_t).Uid) == uid && st.Sys().(*syscall.Stat_t).Nlink == 1
+}
diff --git a/cmd/ailang-worldd/operator_herdr_guards_test.go b/cmd/ailang-worldd/operator_herdr_guards_test.go
--- a/cmd/ailang-worldd/operator_herdr_guards_test.go
+++ b/cmd/ailang-worldd/operator_herdr_guards_test.go
@@ -273,3 +273,21 @@
 		}
 	})
 }
+
+func TestOperatorHerdrTicketStat(t *testing.T) {
+	path := filepath.Join(t.TempDir(), "ticket")
+	if err := os.WriteFile(path, make([]byte, 32), 0600); err != nil {
+		t.Fatal(err)
+	}
+	info, err := os.Stat(path)
+	if err != nil {
+		t.Fatal(err)
+	}
+	uid := int(info.Sys().(*syscall.Stat_t).Uid)
+	if uid != os.Getuid() || !validOperatorHerdrTicketStat(info, uid) {
+		t.Fatal("exact private ticket did not pass the stat predicate")
+	}
+	if validOperatorHerdrTicketStat(info, uid+1) {
+		t.Fatal("foreign ticket uid passed the stat predicate")
+	}
+}
diff --git a/host/daemon/surface_operator_herdr_test.go b/host/daemon/surface_operator_herdr_test.go
--- a/host/daemon/surface_operator_herdr_test.go
+++ b/host/daemon/surface_operator_herdr_test.go
@@ -45,12 +45,21 @@
 		}
 		return a
 	}
-	for _, block := range []string{"executable", "socket", "version", "workspace or pane metadata", "confinement"} {
-		t.Run(block, func(t *testing.T) {
-			set(store.OperatorHerdrReview{Block: block})
+	for _, row := range []struct{ name, block string }{
+		{"executable", "executable"}, {"socket", "socket"}, {"version", "version"},
+		{"workspace or pane metadata", "workspace or pane metadata"}, {"confinement", "confinement"},
+		{"absent-key", "executable"},
+	} {
+		t.Run(row.name, func(t *testing.T) {
+			if row.name == "absent-key" {
+				f.h.Catalogue = opJSON(map[string]any{"sol": entry})
+				f.publish()
+			} else {
+				set(store.OperatorHerdrReview{Block: row.block})
+			}
 			before := f.evidence()
 			a := bar()
-			want := "herdr blocked: " + block + "; use a terminal or add --headless"
+			want := "herdr blocked: " + row.block + "; use a terminal or add --headless"
 			if a.Outcome != "terminal" || a.Reason != want || a.CLI == "" || f.evidence() != before {
 				t.Fatalf("preflight refusal: %+v", a)
 			}
diff --git a/host/store/operator_herdr_test.go b/host/store/operator_herdr_test.go
--- a/host/store/operator_herdr_test.go
+++ b/host/store/operator_herdr_test.go
@@ -8,27 +8,42 @@
 	"github.com/sunholo-data/ailang-world/host/approval"
 )
 
+func TestOperatorHerdrReviewAbsent(t *testing.T) {
+	h := OperatorHeartbeat{Catalogue: []byte(`{"sol":{}}`)}
+	if got := h.HerdrReview(); got != (OperatorHerdrReview{Block: "executable"}) {
+		t.Fatalf("absent _herdr must report only the executable blocker: %+v", got)
+	}
+}
+
 func TestOperatorHerdrAdmission(t *testing.T) {
-	t.Run("missing-config-digest", func(t *testing.T) {
-		facts := []approval.OperatorResolved{{Name: "launch_destination", Value: "w472e4/w1/w1:p1/term_661a55834f43d1"}}
-		f := newOperatorPinFixtureWithFacts(t, false, facts, startRecoveryTestContext(t))
-		row := getOperator(t, f.c, f.in.Attempt.CAS.ID, pinNow)
-		a, err := approval.DecodeOperatorAction(row.Action)
-		if err != nil {
-			t.Fatal(err)
-		}
-		a.Options.Headless = false
-		a.Argv = approval.OperatorArgv(a.Kind, a.Episode, a.Options)
-		proof := signOperatorPinAction(t, f.c, row, a)
-		at := f.in.Attempt
-		at.CAS.Digest, err = approval.OperatorSignatureDigest(a)
-		if err != nil {
-			t.Fatal(err)
-		}
-		before := f.snapshot(t)
-		_, err = f.c.ReserveOperatorWorktree(f.ctx, at, "fixture-worktree", proof, func() int64 { return pinNow })
-		f.assertRefused(t, before, err, ErrOperatorConflict)
-	})
+	for _, row := range []struct {
+		name string
+		fact approval.OperatorResolved
+	}{
+		{"missing-config-digest", approval.OperatorResolved{Name: "launch_destination", Value: "w472e4/w1/w1:p1/term_661a55834f43d1"}},
+		{"missing-destination", approval.OperatorResolved{Name: "launch_herdr_config", Value: "sha256:" + hex64("fixture runner configuration")}},
+	} {
+		t.Run(row.name, func(t *testing.T) {
+			facts := []approval.OperatorResolved{row.fact}
+			f := newOperatorPinFixtureWithFacts(t, false, facts, startRecoveryTestContext(t))
+			row := getOperator(t, f.c, f.in.Attempt.CAS.ID, pinNow)
+			a, err := approval.DecodeOperatorAction(row.Action)
+			if err != nil {
+				t.Fatal(err)
+			}
+			a.Options.Headless = false
+			a.Argv = approval.OperatorArgv(a.Kind, a.Episode, a.Options)
+			proof := signOperatorPinAction(t, f.c, row, a)
+			at := f.in.Attempt
+			at.CAS.Digest, err = approval.OperatorSignatureDigest(a)
+			if err != nil {
+				t.Fatal(err)
+			}
+			before := f.snapshot(t)
+			_, err = f.c.ReserveOperatorWorktree(f.ctx, at, "fixture-worktree", proof, func() int64 { return pinNow })
+			f.assertRefused(t, before, err, ErrOperatorConflict)
+		})
+	}
 }
 
 func TestOperatorHerdrHandoff(t *testing.T) {
````

````text changed-M2
cmd/ailang-worldd/main_test.go
cmd/ailang-worldd/operator_activation_test.go
cmd/ailang-worldd/operator_catalogue_test.go
cmd/ailang-worldd/operator_herdr.go
cmd/ailang-worldd/operator_herdr_guards_test.go
cmd/ailang-worldd/operator_herdr_live_test.go
cmd/ailang-worldd/operator_herdr_window_test.go
cmd/ailang-worldd/operator_launch.go
cmd/ailang-worldd/operator_service_test.go
cmd/ailang-worldd/operator_worktree_test.go
cmd/ailang-worldd/passkey_page_driver_confine_darwin_test.go
cmd/ailang-worldd/service_test.go
cmd/ailang-worldd/testdata/passkey_cdp.mjs
host/daemon/surface_operator_herdr_test.go
host/daemon/workbench_live_chrome_test.go
host/store/operator_herdr_test.go
````

````diff M2
diff --git a/cmd/ailang-worldd/main_test.go b/cmd/ailang-worldd/main_test.go
--- a/cmd/ailang-worldd/main_test.go
+++ b/cmd/ailang-worldd/main_test.go
@@ -35,6 +35,9 @@
 	// session of every call/tools/commit test below.
 	if err := os.Unsetenv(sessionEnvVar); err != nil {
 		panic(err)
+	}
+	if len(os.Args) == 3 && os.Args[1] == "operator-herdr-worker" {
+		os.Exit(runLiveHerdrTestWorker(os.Args[2]))
 	}
 	os.Exit(m.Run())
 }
diff --git a/cmd/ailang-worldd/operator_activation_test.go b/cmd/ailang-worldd/operator_activation_test.go
--- a/cmd/ailang-worldd/operator_activation_test.go
+++ b/cmd/ailang-worldd/operator_activation_test.go
@@ -49,6 +49,11 @@
 func operatorActivationFixtureWithRemote(t *testing.T, script, task, remote string) (*worktreeStartRig, runnerConfig, store.OperatorHeartbeat, *os.File) {
 	t.Helper()
 	r := newWorktreeStartRigWithRemote(t, false, activationTestContext(t), script, task, remote)
+	return activateOperatorFixture(t, r)
+}
+
+func activateOperatorFixture(t *testing.T, r *worktreeStartRig) (*worktreeStartRig, runnerConfig, store.OperatorHeartbeat, *os.File) {
+	t.Helper()
 	r.env.operatorBudget = activationTestBudget
 	c := r.config
 	agent := operatorFileFact(r.action, "launch_binary")
diff --git a/cmd/ailang-worldd/operator_herdr.go b/cmd/ailang-worldd/operator_herdr.go
--- a/cmd/ailang-worldd/operator_herdr.go
+++ b/cmd/ailang-worldd/operator_herdr.go
@@ -179,6 +179,7 @@
 }
 
 var errOperatorHerdrUncertain = errors.New("herdr hand-off uncertain; inspect the reserved pane and launch receipt")
+var errOperatorHerdrPending = errors.New("herdr hand-off pending confirmation; inspect service runner launch-status")
 
 func (e serviceEnv) runHerdrPane(ctx context.Context, job operatorLaunchJob, call operatorHerdrCommand) error {
 	id := job.row.ID
@@ -186,8 +187,12 @@
 	if serviceFileHash(e.paths.Binary) != job.config.Executables[e.paths.Binary] {
 		return errOperatorHerdrUncertain
 	}
-	_, _ = call(ctx, "pane", "run", job.config.Herdr.Pane, shellQuote(e.paths.Binary)+" operator-herdr-worker "+id)
-	return observeOperatorHerdr(ctx, job, call)
+	_, runErr := call(ctx, "pane", "run", job.config.Herdr.Pane, shellQuote(e.paths.Binary)+" operator-herdr-worker "+id)
+	observed := observeOperatorHerdr(ctx, job, call)
+	if runErr != nil && errors.Is(observed, errOperatorHerdrPending) {
+		return errOperatorHerdrUncertain
+	}
+	return observed
 }
 
 func observeOperatorHerdr(ctx context.Context, job operatorLaunchJob, call operatorHerdrCommand) error {
@@ -201,7 +206,13 @@
 	}
 	defer ro.Close()
 	launch, err := ro.ReadOperatorLaunch(ctx, id)
-	if err != nil || launch.Phase != "observed" || launch.NoSpawn {
+	if err != nil || launch.NoSpawn {
+		return errOperatorHerdrUncertain
+	}
+	if launch.Phase == "reserved" {
+		return errOperatorHerdrPending
+	}
+	if launch.Phase != "observed" {
 		return errOperatorHerdrUncertain
 	}
 	step, err := ro.OperatorStep(ctx, store.OperatorStepKey{Action: launch.Key.Action, Kind: "herdr-handoff", Identity: h.destination()})
diff --git a/cmd/ailang-worldd/operator_herdr_guards_test.go b/cmd/ailang-worldd/operator_herdr_guards_test.go
--- a/cmd/ailang-worldd/operator_herdr_guards_test.go
+++ b/cmd/ailang-worldd/operator_herdr_guards_test.go
@@ -205,6 +205,19 @@
 	if err := observeOperatorHerdr(f.ctx, job, call); err != nil {
 		t.Fatalf("exact hand-off must be adopted: %v", err)
 	}
+	t.Run("lost-reply-exact-receipt", func(t *testing.T) {
+		var runs int
+		lose := func(ctx context.Context, args ...string) ([]byte, error) {
+			if len(args) == 4 && args[0] == "pane" && args[1] == "run" {
+				runs++
+				return nil, io.EOF
+			}
+			return call(ctx, args...)
+		}
+		if err := f.env.runHerdrPane(f.ctx, job, lose); err != nil || runs != 1 {
+			t.Fatalf("lost reply with an exact receipt: error=%v runs=%d", err, runs)
+		}
+	})
 	for _, row := range []struct {
 		name string
 		edit func(*store.OperatorLaunchReceipt, *int)
@@ -291,3 +304,40 @@
 		t.Fatal("foreign ticket uid passed the stat predicate")
 	}
 }
+
+func TestOperatorHerdrObservationWording(t *testing.T) {
+	f, job, _ := reserveHerdrGuardLaunch(t, true)
+	snapshot := bytes.ReplaceAll(herdrCapture(t, "metadata.json"), []byte("abc123"), []byte(job.row.ID))
+	for _, row := range []struct {
+		name   string
+		runErr error
+		want   string
+	}{
+		{"accepted", nil, "herdr hand-off pending confirmation; inspect service runner launch-status"},
+		{"transport-error", io.EOF, "blocked or uncertain; inspect service runner launch-status"},
+	} {
+		t.Run(row.name, func(t *testing.T) {
+			var calls []string
+			call := func(_ context.Context, args ...string) ([]byte, error) {
+				switch {
+				case slices.Equal(args[:min(len(args), 2)], []string{"pane", "run"}):
+					calls = append(calls, "run")
+					return nil, row.runErr
+				case slices.Equal(args, []string{"api", "snapshot"}):
+					calls = append(calls, "snapshot")
+					return snapshot, nil
+				default:
+					t.Fatalf("unexpected hand-off argv: %q", args)
+					return nil, nil
+				}
+			}
+			err := f.env.runHerdrPane(f.ctx, job, call)
+			if !slices.Equal(calls, []string{"run", "snapshot"}) {
+				t.Fatalf("hand-off calls = %v, want one run then one snapshot", calls)
+			}
+			if err == nil || operatorLaunchFailure(err) != row.want {
+				t.Fatalf("hand-off log = %q (%v), want %q", operatorLaunchFailure(err), err, row.want)
+			}
+		})
+	}
+}
diff --git a/cmd/ailang-worldd/operator_herdr_live_test.go b/cmd/ailang-worldd/operator_herdr_live_test.go
new file mode 100644
--- /dev/null
+++ b/cmd/ailang-worldd/operator_herdr_live_test.go
@@ -0,0 +1,417 @@
+package main
+
+import (
+	"bytes"
+	"context"
+	"encoding/json"
+	"errors"
+	"fmt"
+	"io"
+	"net/http"
+	"os"
+	"os/exec"
+	"path/filepath"
+	"strconv"
+	"strings"
+	"testing"
+	"time"
+
+	"github.com/sunholo-data/ailang-world/host/daemon"
+)
+
+const liveHerdrSession = "s13"
+
+func liveHerdrSocket(home string) string {
+	return filepath.Join(home, ".config", "herdr", "sessions", liveHerdrSession, "herdr.sock")
+}
+
+func validateLiveHerdrSocketLengths(home string) error {
+	const limit = 103 // Darwin sun_path has 104 bytes including the NUL.
+	api := liveHerdrSocket(home)
+	client := filepath.Join(filepath.Dir(api), "herdr-client.sock")
+	for _, socket := range []string{client, api} {
+		if len(socket) > limit {
+			return fmt.Errorf("private herdr sockaddr_un is too long: %q (%d bytes, max %d)", socket, len(socket), limit)
+		}
+	}
+	return nil
+}
+
+type liveHerdrSnapshot struct {
+	Result struct {
+		Type     string
+		Snapshot struct {
+			Version    string
+			Protocol   int
+			Workspaces []struct {
+				ID string `json:"workspace_id"`
+			}
+			Panes []struct {
+				Workspace string `json:"workspace_id"`
+				Pane      string `json:"pane_id"`
+				Terminal  string `json:"terminal_id"`
+				Tokens    map[string]string
+			}
+		}
+	}
+}
+
+// Use a fixed private, physical HOME and an empty inherited environment for
+// server and client. The executable pinned in the runner config is this guard,
+// so worker-side snapshots get the same path checks as fixture CLI calls.
+func liveHerdrGuard(t *testing.T, home, source string) string {
+	t.Helper()
+	socket := liveHerdrSocket(home)
+	dir := filepath.Dir(socket)
+	rel, err := filepath.Rel(home, socket)
+	if err != nil || rel != ".config/herdr/sessions/s13/herdr.sock" {
+		t.Fatalf("private herdr socket path escapes HOME: %q", socket)
+	}
+	for _, sub := range []string{".config", ".config/herdr", ".config/herdr/sessions", ".config/herdr/sessions/s13", "ws"} {
+		if err := os.Mkdir(filepath.Join(home, sub), 0700); err != nil {
+			t.Fatal(err)
+		}
+	}
+	physical, err := filepath.EvalSymlinks(dir)
+	if err != nil || physical != dir {
+		t.Fatalf("private socket directory is not physical: %q (%v)", physical, err)
+	}
+	real, path := filepath.Join(home, "herdr-real"), filepath.Join(home, "herdr-guard")
+	if err := os.WriteFile(real, readStartFixtureFile(t, source), 0700); err != nil {
+		t.Fatal(err)
+	}
+	body := "#!/bin/sh\nset -eu\nprivate=" + shellQuote(home) + "\nsocket=" + shellQuote(socket) + `
+[ "${HOME:-}" = "$private" ] && [ -d "$private" ] && [ ! -L "$private" ] || exit 91
+case "$socket" in "$private"/.config/herdr/sessions/s13/herdr.sock) ;; *) exit 91;; esac
+for dir in .config .config/herdr .config/herdr/sessions .config/herdr/sessions/s13; do
+  [ -d "$private/$dir" ] && [ ! -L "$private/$dir" ] || exit 91
+done
+[ ! -L "$socket" ] && [ -f "$private/herdr-real" ] && [ ! -L "$private/herdr-real" ] || exit 91
+[ "$#" -ge 3 ] && [ "$1" = --session ] && [ "$2" = s13 ] || exit 91
+case "$3/${4:-}/$#" in
+  server//3) [ ! -e "$socket" ];;
+  server/stop/4|api/snapshot/4|workspace/create/8|pane/report-metadata/9|pane/run/6|pane/read/9)
+    [ -S "$socket" ];;
+  *) exit 92;;
+esac
+if [ "$3/${4:-}" = pane/run ]; then
+  printf '%s\n' dispatch >>"$private/pane.calls"
+fi
+exec /usr/bin/env -i HOME="$private" PATH=/usr/bin:/bin "$private/herdr-real" "$@"
+`
+	if err := os.WriteFile(path, []byte(body), 0700); err != nil {
+		t.Fatal(err)
+	}
+	return path
+}
+
+func startLiveHerdr(t *testing.T, home, binary string) (operatorHerdrCommand, func() liveHerdrSnapshot) {
+	t.Helper()
+	ctx, cancel := context.WithTimeout(context.Background(), 90*time.Second)
+	command := func(ctx context.Context, args ...string) *exec.Cmd {
+		cmd := exec.CommandContext(ctx, binary, append([]string{"--session", liveHerdrSession}, args...)...)
+		cmd.Dir, cmd.Env = home, []string{"HOME=" + home, "PATH=/usr/bin:/bin"}
+		return cmd
+	}
+	server := command(ctx, "server")
+	log, err := os.Create(filepath.Join(home, "server.stdout"))
+	if err != nil {
+		cancel()
+		t.Fatal(err)
+	}
+	server.Stdout, server.Stderr = log, log
+	if err := server.Start(); err != nil {
+		cancel()
+		log.Close()
+		t.Fatal(err)
+	}
+	done := make(chan error, 1)
+	go func() { done <- server.Wait() }()
+	call := func(ctx context.Context, args ...string) ([]byte, error) {
+		short, cancel := context.WithTimeout(ctx, 3*time.Second)
+		defer cancel()
+		return command(short, args...).Output()
+	}
+	t.Cleanup(func() {
+		if st, err := os.Lstat(liveHerdrSocket(home)); err == nil && st.Mode().Type() == os.ModeSocket {
+			stop, stopCancel := context.WithTimeout(context.Background(), 3*time.Second)
+			_, err := call(stop, "server", "stop")
+			stopCancel()
+			if err != nil {
+				t.Errorf("stop private herdr: %v", err)
+			}
+		}
+		cancel()
+		select {
+		case <-done:
+		case <-time.After(4 * time.Second):
+			t.Error("private herdr launcher did not exit")
+		}
+		_ = log.Close()
+		if t.Failed() {
+			raw, _ := os.ReadFile(log.Name())
+			t.Logf("private server stdout: %s", raw)
+		}
+	})
+	waitLiveHerdrArtifact(t, 6*time.Second, "private socket", func() bool {
+		st, err := os.Lstat(liveHerdrSocket(home))
+		return err == nil && st.Mode().Type() == os.ModeSocket
+	})
+	snapshot := func() liveHerdrSnapshot {
+		t.Helper()
+		raw, err := call(ctx, "api", "snapshot")
+		var s liveHerdrSnapshot
+		if err != nil || json.Unmarshal(raw, &s) != nil || s.Result.Type != "session_snapshot" ||
+			s.Result.Snapshot.Version != "0.9.3" || s.Result.Snapshot.Protocol != 22 {
+			t.Fatalf("private snapshot must be herdr 0.9.3 protocol 22: %s (%v)", raw, err)
+		}
+		return s
+	}
+	return call, snapshot
+}
+
+func waitLiveHerdrArtifact(t *testing.T, duration time.Duration, name string, ready func() bool) {
+	t.Helper()
+	deadline := time.Now().Add(duration)
+	for time.Now().Before(deadline) {
+		if ready() {
+			return
+		}
+		time.Sleep(25 * time.Millisecond)
+	}
+	t.Fatalf("deadline waiting for %s", name)
+}
+
+type liveHerdrPeer struct {
+	Health daemon.HealthResponse
+	Self   daemon.SessionSelf
+	Now    int64
+}
+
+// TestMain takes this path only for the test executable copied into the live
+// fixture. The real worker still opens the TTY and performs every store,
+// ticket and confinement check. Stub the account database's login HOME and
+// the fixture daemon's two replies, as in the in-process window rig.
+func runLiveHerdrTestWorker(id string) int {
+	home := os.Getenv("HOME")
+	pane := os.Getenv("HERDR_PANE_ID")
+	e := realServiceEnv()
+	executable, err := os.Executable()
+	if err != nil || !filepath.IsAbs(home) || executable != e.paths.Binary ||
+		os.Getenv("HERDR_SOCKET_PATH") != liveHerdrSocket(home) || pane == "" {
+		return exitUsage
+	}
+	path := filepath.Join(home, "fixture-peer.json")
+	st, err := os.Lstat(path)
+	if err != nil || !st.Mode().IsRegular() || runnerPath(home, path, os.Getuid(), false, 0600) != nil {
+		return exitUsage
+	}
+	raw, err := os.ReadFile(path)
+	var peer liveHerdrPeer
+	if err != nil || json.Unmarshal(raw, &peer) != nil {
+		return exitUsage
+	}
+	e.runnerLogin = func() (int, string, error) { return os.Getuid(), home, nil }
+	e.terminal.now = func() int64 { return peer.Now }
+	e.client.Transport = serviceTransport(func(req *http.Request) (*http.Response, error) {
+		var body []byte
+		switch req.URL.Path {
+		case "/v1/health":
+			body, _ = json.Marshal(peer.Health)
+		case "/v1/session/self":
+			token, err := os.ReadFile(filepath.Join(home, "sessions", peer.Self.Episode+".session"))
+			if err != nil || len(token) != 64 || req.Header.Get("Authorization") != "Bearer "+string(token) {
+				return nil, errors.New("fixture worker lost its exact session binding")
+			}
+			body, _ = json.Marshal(peer.Self)
+		default:
+			return nil, errors.New("unexpected fixture worker request")
+		}
+		return &http.Response{StatusCode: http.StatusOK, Body: io.NopCloser(bytes.NewReader(body))}, nil
+	})
+	return e.runOperatorHerdrWorker([]string{id}, os.Stderr, daemon.CurrentBuild().ExecutableSHA256, pane)
+}
+
+func TestOperatorHerdrLiveHandoff(t *testing.T) {
+	binary := os.Getenv("WORLD_S13_HERDR")
+	if binary == "" {
+		t.Skip("WORLD_S13_HERDR is unset")
+	}
+	st, err := os.Stat(binary)
+	if errors.Is(err, os.ErrNotExist) {
+		t.Skip("herdr executable is absent")
+	}
+	if err != nil || !filepath.IsAbs(binary) || !st.Mode().IsRegular() || st.Mode().Perm()&0100 == 0 {
+		t.Fatalf("WORLD_S13_HERDR must name an absolute executable: %v", err)
+	}
+	parent := os.Getenv("WORLD_S13_ROOT")
+	physical, err := filepath.EvalSymlinks(parent)
+	_, loginHome, loginErr := actualRunnerLogin()
+	loginConfig := filepath.Join(loginHome, ".config", "herdr")
+	if err != nil || loginErr != nil || parent == loginConfig || within(loginConfig, parent) ||
+		!filepath.IsAbs(parent) || physical != parent {
+		t.Fatalf("WORLD_S13_ROOT must be a physical absolute scratch directory: %v", err)
+	}
+	// The harness provides a fresh private parent for each invocation.
+	home := filepath.Join(parent, "h")
+	if err := validateLiveHerdrSocketLengths(home); err != nil {
+		t.Fatal(err)
+	}
+	if err := os.Mkdir(home, 0700); err != nil {
+		t.Fatal(err)
+	}
+	t.Cleanup(func() { _ = os.RemoveAll(home) })
+	exe, err := os.Executable()
+	if err != nil {
+		t.Fatal(err)
+	}
+	service := newServiceFixtureAt(t, home, readStartFixtureFile(t, exe))
+	agent := herdrWindowAgent + `
+printf '%s\n' s13-confined-agent
+printf '%s\n' "$$" >>"$HOME/agent.pid"
+deadline=$(( $(/bin/date +%s) + 20 ))
+while [ ! -f "$HOME/agent.release" ]; do
+  [ "$(/bin/date +%s)" -lt "$deadline" ] || exit 93
+  /bin/sleep .025
+done
+`
+	rig := newWorktreeStartRigWithService(t, operatorServiceFrom(t, service), false,
+		activationTestContext(t), agent, operatorStartTask, "")
+	r, c, h, runner := activateOperatorFixture(t, rig)
+	guard := liveHerdrGuard(t, home, binary)
+	cli, snapshot := startLiveHerdr(t, home, guard)
+	initial := snapshot().Result.Snapshot
+	if len(initial.Workspaces) != 0 || len(initial.Panes) != 0 {
+		t.Fatal("fresh private session must be empty")
+	}
+	call := func(args ...string) []byte {
+		t.Helper()
+		out, err := cli(activationTestContext(t), args...)
+		if err != nil {
+			var exit *exec.ExitError
+			if errors.As(err, &exit) {
+				t.Fatalf("private herdr %q: %v (%s)", args, err, exit.Stderr)
+			}
+			t.Fatalf("private herdr %q: %v", args, err)
+		}
+		return out
+	}
+	call("workspace", "create", "--cwd", filepath.Join(home, "ws"), "--label", "world-s13")
+	layout := snapshot().Result.Snapshot
+	if len(layout.Panes) != 1 || len(layout.Workspaces) != 1 {
+		t.Fatalf("fixture workspace and pane counts: %d / %d", len(layout.Workspaces), len(layout.Panes))
+	}
+	p := layout.Panes[0]
+	if p.Workspace != layout.Workspaces[0].ID {
+		t.Fatal("fixture pane belongs to a different workspace")
+	}
+	for _, id := range []string{p.Workspace, p.Pane, p.Terminal} {
+		if !herdrPart.MatchString(id) {
+			t.Fatalf("invalid fixture identity %q", id)
+		}
+	}
+	call("pane", "report-metadata", p.Pane, "--source", "ailang-world", "--token", "run=ready")
+	c.Herdr = &operatorHerdrConfig{Binary: guard, Digest: serviceFileHash(guard), Session: liveHerdrSession,
+		Workspace: p.Workspace, Pane: p.Pane, Terminal: p.Terminal}
+	f, job := prepareHerdrFixture(t, r, c, h, runner)
+	wire, err := json.Marshal(liveHerdrPeer{Health: r.health, Self: f.self, Now: f.now})
+	if err != nil {
+		t.Fatal(err)
+	}
+	seedStartFixtureFile(t, filepath.Join(home, "fixture-peer.json"), wire)
+	first := launchHerdrFixture(t, f, job)
+	t.Logf("first observation: %v", first)
+	waitLiveHerdrArtifact(t, 12*time.Second, "launched receipt and agent PID", func() bool {
+		s, err := f.db.ReadOperatorLaunch(f.ctx, job.row.ID)
+		pids, _ := os.ReadFile(filepath.Join(home, "agent.pid"))
+		return err == nil && s.Receipt.Status == "launched" && len(pids) > 0
+	})
+	launched := f.receipt(t)
+	if got := string(readStartFixtureFile(t, filepath.Join(home, "agent.pid"))); got != strconv.Itoa(launched.Receipt.PID)+"\n" ||
+		launched.Receipt.Run != job.row.ID || launched.Receipt.Executable != serviceFileHash(filepath.Join(f.bin, "codex")) ||
+		launched.Receipt.PID <= 0 || launched.Receipt.Birth == "" || launched.Key.Version != 3 {
+		t.Fatalf("launch receipt does not identify the one fixture agent: %+v", launched.Receipt)
+	}
+	if err := observeOperatorHerdr(f.ctx, job, c.Herdr.command(c)); err != nil {
+		t.Fatalf("read-only adoption of the exact real receipt: %v", err)
+	}
+	if first != nil && !errors.Is(first, errOperatorHerdrPending) {
+		t.Fatalf("first observation after real pane run: %v", first)
+	}
+	if _, err := os.Lstat(f.env.herdrTicket(job.row.ID)); !errors.Is(err, os.ErrNotExist) {
+		t.Fatalf("one-use ticket was not consumed: %v", err)
+	}
+	out := call("pane", "read", p.Pane, "--source", "recent-unwrapped", "--lines", "40")
+	if !bytes.Contains(out, []byte("s13-confined-agent")) {
+		t.Fatalf("fixture marker missing from pane read-back: %s", out)
+	}
+	seedStartFixtureFile(t, filepath.Join(home, "agent.release"), nil)
+	waitLiveHerdrArtifact(t, 12*time.Second, "terminal launch receipt", func() bool {
+		s, err := f.db.ReadOperatorLaunch(f.ctx, job.row.ID)
+		return err == nil && s.Receipt.Status == "stopped"
+	})
+	stopped := f.receipt(t)
+	if stopped.Receipt.PID != launched.Receipt.PID || stopped.Receipt.Birth != launched.Receipt.Birth ||
+		string(readStartFixtureFile(t, filepath.Join(home, "agent-ran"))) != "tty-confined\n" ||
+		string(readStartFixtureFile(t, filepath.Join(home, "pane.calls"))) != "dispatch\n" {
+		t.Fatalf("one dispatch and one confined launch required: %+v", stopped.Receipt)
+	}
+	final := snapshot().Result.Snapshot
+	if len(final.Workspaces) != 1 || len(final.Panes) != 1 || final.Workspaces[0].ID != p.Workspace ||
+		final.Panes[0].Pane != p.Pane || final.Panes[0].Terminal != p.Terminal ||
+		final.Panes[0].Tokens["run"] != job.row.ID {
+		t.Fatal("final private layout or run token changed")
+	}
+	t.Logf("one pane run, one confined launch, adopted %s pid=%d and observed terminal receipt", job.row.ID, stopped.Receipt.PID)
+}
+
+func TestOperatorHerdrLiveSocketLength(t *testing.T) {
+	const clientSuffix = "/.config/herdr/sessions/s13/herdr-client.sock"
+	home := "/" + strings.Repeat("x", 103-1-len(clientSuffix))
+	if err := validateLiveHerdrSocketLengths(home); err != nil {
+		t.Fatalf("103-byte client socket must fit: %v", err)
+	}
+
+	home += "x"
+	want := fmt.Sprintf("private herdr sockaddr_un is too long: %q (104 bytes, max 103)", home+clientSuffix)
+	if err := validateLiveHerdrSocketLengths(home); err == nil || err.Error() != want {
+		t.Fatalf("104-byte client socket must be refused: got %v, want %q", err, want)
+	}
+}
+
+func TestOperatorHerdrLiveGuard(t *testing.T) {
+	home, err := filepath.EvalSymlinks(t.TempDir())
+	if err != nil {
+		t.Fatal(err)
+	}
+	fake := filepath.Join(home, "fake")
+	if err := os.WriteFile(fake, []byte("#!/bin/sh\nprintf '%s\\n' private-server\n"), 0700); err != nil {
+		t.Fatal(err)
+	}
+	guard := liveHerdrGuard(t, home, fake)
+	run := func(dir string, args ...string) ([]byte, error) {
+		cmd := exec.CommandContext(activationTestContext(t), guard, args...)
+		cmd.Env = []string{"HOME=" + dir, "PATH=/usr/bin:/bin", "HERDR_SOCKET_PATH=/must-not-cross"}
+		return cmd.Output()
+	}
+	out, err := run(home, "--session", liveHerdrSession, "server")
+	if err != nil || string(out) != "private-server\n" {
+		t.Fatalf("private server control: %q %v", out, err)
+	}
+	for _, row := range []struct {
+		name, home string
+		args       []string
+	}{
+		{"wrong-home", filepath.Dir(home), []string{"--session", liveHerdrSession, "server"}},
+		{"wrong-session", home, []string{"--session", "outside", "server"}},
+		{"bare-verb", home, []string{"workspace", "create"}},
+	} {
+		t.Run(row.name, func(t *testing.T) {
+			out, err := run(row.home, row.args...)
+			var status *exec.ExitError
+			if !errors.As(err, &status) || status.ExitCode() != 91 || len(out) != 0 {
+				t.Fatalf("unsafe scope reached the fixture executable: %q %v", out, err)
+			}
+		})
+	}
+}
diff --git a/cmd/ailang-worldd/operator_herdr_window_test.go b/cmd/ailang-worldd/operator_herdr_window_test.go
--- a/cmd/ailang-worldd/operator_herdr_window_test.go
+++ b/cmd/ailang-worldd/operator_herdr_window_test.go
@@ -42,9 +42,7 @@
 	t.Cleanup(func() { _ = sock.Close() })
 }
 
-func prepareHerdrWindow(t *testing.T) (*operatorLaunchRig, operatorLaunchJob) {
-	t.Helper()
-	agent := `#!/bin/sh
+const herdrWindowAgent = `#!/bin/sh
 set -eu
 [ -t 0 ] && [ -t 1 ] && [ -t 2 ]
 [ "$CODEX_HOME" = "$HOME/.ailang-world/hosts/codex" ]
@@ -52,15 +50,32 @@
 if /usr/bin/env | /usr/bin/grep '^HERDR_' >/dev/null; then exit 91; fi
 printf '%s\n' tty-confined >>"$HOME/agent-ran"
 `
-	r, c, h, runner := operatorActivationFixtureWithAgent(t, agent)
+
+func prepareHerdrWindow(t *testing.T) (*operatorLaunchRig, operatorLaunchJob) {
+	t.Helper()
+	r, c, h, runner := operatorActivationFixtureWithAgent(t, herdrWindowAgent)
+	c.Herdr = fakeOperatorHerdr(t, c.Home)
+	herdrSocketMarker(t, c)
+	f, job := prepareHerdrFixture(t, r, c, h, runner)
+	seedStartFixtureFile(t, filepath.Join(c.Home, "run-mode"), []byte("lost"))
+	seedStartFixtureFile(t, filepath.Join(c.Home, "herdr-store"), []byte(c.Credentials))
+	if err := launchHerdrFixture(t, f, job); !errors.Is(err, errOperatorHerdrUncertain) {
+		t.Fatalf("lost response with no receipt: %v", err)
+	}
+	if got := string(readStartFixtureFile(t, filepath.Join(c.Home, "run-observed"))); got != "lost\n" {
+		t.Fatalf("fake did not enter the lost reply arm: %q", got)
+	}
+	return f, job
+}
+
+func prepareHerdrFixture(t *testing.T, r *worktreeStartRig, c runnerConfig, h store.OperatorHeartbeat, runner *os.File) (*operatorLaunchRig, operatorLaunchJob) {
+	t.Helper()
 	ctx := activationTestContext(t)
 	f := &operatorLaunchRig{worktreeStartRig: r, c: c, h: h, runner: runner, ctx: ctx, now: r.src.clock()}
 	r.src.clock = func() int64 { return f.now }
 	r.env.terminal.now = r.src.clock
 	t.Setenv("HOME", c.Home)
-	f.c.Herdr = fakeOperatorHerdr(t, c.Home)
 	f.c.ToolDirs = append([]string{r.bin}, c.ToolDirs...)
-	herdrSocketMarker(t, f.c)
 	if rc := runHosts([]string{"init", "--addr", "http://" + c.Address}, io.Discard, io.Discard); rc != exitOK {
 		t.Fatalf("fixture hosts init: %d", rc)
 	}
@@ -134,29 +149,25 @@
 		data, _ := json.Marshal(f.self)
 		return &http.Response{StatusCode: 200, Body: io.NopCloser(bytes.NewReader(data))}, nil
 	})
-	seedStartFixtureFile(t, filepath.Join(c.Home, "run-mode"), []byte("lost"))
-	seedStartFixtureFile(t, filepath.Join(c.Home, "herdr-store"), []byte(c.Credentials))
 	row, err := f.db.OperatorAction(ctx, r.action.ID, f.now)
 	if err != nil {
 		t.Fatal(err)
 	}
-	job := operatorLaunchJob{config: f.c, row: row}
-	pending, err := f.db.ReadOperatorStartRecovery(ctx, row.ID)
-	if err != nil {
-		t.Fatal(err)
-	}
-	ep, err := store.OpenOperatorEpisodeLock(c.Credentials, row.Episode)
-	if err != nil {
-		t.Fatal(err)
-	}
-	t.Cleanup(func() { _ = ep.Close() })
-	if err := r.env.launchPreparedOperatorStart(ctx, f.c, h, r.src, nil, runner, io.Discard, f.db, row, pending, ep); !errors.Is(err, errOperatorHerdrUncertain) {
-		t.Fatalf("lost response with no receipt: %v", err)
-	}
-	if got := string(readStartFixtureFile(t, filepath.Join(c.Home, "run-observed"))); got != "lost\n" {
-		t.Fatalf("fake did not enter the lost reply arm: %q", got)
-	}
-	return f, job
+	return f, operatorLaunchJob{config: f.c, row: row}
+}
+
+func launchHerdrFixture(t *testing.T, f *operatorLaunchRig, job operatorLaunchJob) error {
+	t.Helper()
+	pending, err := f.db.ReadOperatorStartRecovery(f.ctx, job.row.ID)
+	if err != nil {
+		t.Fatal(err)
+	}
+	ep, err := store.OpenOperatorEpisodeLock(f.c.Credentials, job.row.Episode)
+	if err != nil {
+		t.Fatal(err)
+	}
+	defer ep.Close()
+	return f.env.launchPreparedOperatorStart(f.ctx, f.c, f.h, f.src, nil, f.runner, io.Discard, f.db, job.row, pending, ep)
 }
 
 func TestOperatorHerdrWindow(t *testing.T) {
diff --git a/cmd/ailang-worldd/operator_launch.go b/cmd/ailang-worldd/operator_launch.go
--- a/cmd/ailang-worldd/operator_launch.go
+++ b/cmd/ailang-worldd/operator_launch.go
@@ -343,6 +343,9 @@
 }
 
 func operatorLaunchFailure(err error) string {
+	if errors.Is(err, errOperatorHerdrPending) {
+		return errOperatorHerdrPending.Error()
+	}
 	var verdict *approval.NotAdmittedError
 	if errors.Is(err, store.ErrOperatorExpired) || errors.As(err, &verdict) && verdict.Verdict == approval.RefuseExpired {
 		return "expired"
diff --git a/cmd/ailang-worldd/operator_service_test.go b/cmd/ailang-worldd/operator_service_test.go
--- a/cmd/ailang-worldd/operator_service_test.go
+++ b/cmd/ailang-worldd/operator_service_test.go
@@ -31,7 +31,11 @@
 
 func operatorService(t *testing.T) *operatorServiceFixture {
 	t.Helper()
-	f := newServiceFixture(t)
+	return operatorServiceFrom(t, newServiceFixture(t))
+}
+
+func operatorServiceFrom(t *testing.T, f *serviceFixture) *operatorServiceFixture {
+	t.Helper()
 	closeWorld, err := storeForServiceTest(f.db)
 	if err != nil {
 		t.Fatal(err)
diff --git a/cmd/ailang-worldd/operator_worktree_test.go b/cmd/ailang-worldd/operator_worktree_test.go
--- a/cmd/ailang-worldd/operator_worktree_test.go
+++ b/cmd/ailang-worldd/operator_worktree_test.go
@@ -51,7 +51,11 @@
 
 func newWorktreeStartRigWithRemote(t *testing.T, claude bool, ctx context.Context, body, task, remote string, ttl ...int64) *worktreeStartRig {
 	t.Helper()
-	s := operatorService(t)
+	return newWorktreeStartRigWithService(t, operatorService(t), claude, ctx, body, task, remote, ttl...)
+}
+
+func newWorktreeStartRigWithService(t *testing.T, s *operatorServiceFixture, claude bool, ctx context.Context, body, task, remote string, ttl ...int64) *worktreeStartRig {
+	t.Helper()
 	s.mustInstall(t)
 	s.writes = nil
 	s.env.terminal.now = func() int64 { return 1012 }
diff --git a/cmd/ailang-worldd/passkey_page_driver_confine_darwin_test.go b/cmd/ailang-worldd/passkey_page_driver_confine_darwin_test.go
--- a/cmd/ailang-worldd/passkey_page_driver_confine_darwin_test.go
+++ b/cmd/ailang-worldd/passkey_page_driver_confine_darwin_test.go
@@ -49,7 +49,8 @@
 	t.Cleanup(page.Close)
 	t.Run("inherited-home-untouched", func(t *testing.T) {
 		inherited := t.TempDir()
-		t.Setenv("HOME", inherited) // before the driver starts: the HOME Chrome would inherit
+		t.Setenv("HOME", inherited)
+		t.Setenv("CFFIXED_USER_HOME", inherited)
 		drove := false
 		t.Run("session", func(t *testing.T) {
 			b := startPasskeyBrowser(t)
diff --git a/cmd/ailang-worldd/service_test.go b/cmd/ailang-worldd/service_test.go
--- a/cmd/ailang-worldd/service_test.go
+++ b/cmd/ailang-worldd/service_test.go
@@ -95,6 +95,11 @@
 	if err != nil {
 		t.Fatal(err)
 	}
+	return newServiceFixtureAt(t, home, []byte("binary fixture"))
+}
+
+func newServiceFixtureAt(t *testing.T, home string, candidate []byte) *serviceFixture {
+	t.Helper()
 	f := &serviceFixture{home: home, serving: true}
 	f.env = serviceEnv{paths: homeServicePaths(f.home), controller: nil, terminal: sessionEnv{
 		openTerminal: func() (io.ReadWriteCloser, error) { return &fakeTerm{r: strings.NewReader("y\n")}, nil }, now: func() int64 { return 123 }},
@@ -139,7 +144,9 @@
 		}
 	}
 	f.source = filepath.Join(f.home, "candidate")
-	os.WriteFile(f.source, []byte("binary fixture"), 0700)
+	if err := os.WriteFile(f.source, candidate, 0700); err != nil {
+		t.Fatal(err)
+	}
 	f.args = []string{"install", "--binary", f.source, "--db", f.db, "--workspace-root", root, "--interpreter-dir", interp, "--tools-dir", tools}
 	return f
 }
diff --git a/cmd/ailang-worldd/testdata/passkey_cdp.mjs b/cmd/ailang-worldd/testdata/passkey_cdp.mjs
--- a/cmd/ailang-worldd/testdata/passkey_cdp.mjs
+++ b/cmd/ailang-worldd/testdata/passkey_cdp.mjs
@@ -17,7 +17,7 @@
 fs.mkdirSync(home);
 const chrome = spawn(process.env.WORLD_CHROME, ['--headless=new', '--remote-debugging-port=0', '--user-data-dir=' + profile,
   '--use-mock-keychain', '--no-first-run', '--no-default-browser-check', '--disable-background-networking', 'about:blank'],
-  { stdio: 'ignore', detached: true, env: { ...process.env, HOME: home } });
+  { stdio: 'ignore', detached: true, env: { ...process.env, HOME: home, CFFIXED_USER_HOME: home } });
 const sleep = (ms) => new Promise((r) => setTimeout(r, ms));
 const until = async (ok, ms, what) => {
   for (const end = Date.now() + ms; Date.now() < end; await sleep(25)) if (await ok()) return;
diff --git a/host/daemon/workbench_live_chrome_test.go b/host/daemon/workbench_live_chrome_test.go
--- a/host/daemon/workbench_live_chrome_test.go
+++ b/host/daemon/workbench_live_chrome_test.go
@@ -73,11 +73,20 @@
 	cmd := exec.CommandContext(ctx, chrome, args...)
 	for _, e := range os.Environ() {
 		key := strings.SplitN(e, "=", 2)[0]
-		if key != "HOME" && key != "XDG_CACHE_HOME" && key != "TMPDIR" && key != "TMP" && key != "TEMP" {
+		if key != "HOME" && key != "CFFIXED_USER_HOME" && key != "XDG_CACHE_HOME" && key != "TMPDIR" && key != "TMP" && key != "TEMP" {
 			cmd.Env = append(cmd.Env, e)
 		}
 	}
-	cmd.Env = append(cmd.Env, "HOME="+filepath.Join(root, "home"), "XDG_CACHE_HOME="+filepath.Join(root, "cache"), "TMPDIR="+filepath.Join(root, "tmp"), "TMP="+filepath.Join(root, "tmp"), "TEMP="+filepath.Join(root, "tmp"))
+	// Chrome uses CFFIXED_USER_HOME for ~/Library writes on macOS.
+	home := filepath.Join(root, "home")
+	cmd.Env = append(cmd.Env,
+		"HOME="+home,
+		"CFFIXED_USER_HOME="+home,
+		"XDG_CACHE_HOME="+filepath.Join(root, "cache"),
+		"TMPDIR="+filepath.Join(root, "tmp"),
+		"TMP="+filepath.Join(root, "tmp"),
+		"TEMP="+filepath.Join(root, "tmp"),
+	)
 	logPath := filepath.Join(root, "chrome.log")
 	log, err := os.Create(logPath)
 	if err != nil {
@@ -107,17 +116,22 @@
 func TestWorkbenchChromeUsesMockKeychain(t *testing.T) {
 	root := t.TempDir()
 	t.Setenv("HOME", root)
+	t.Setenv("CFFIXED_USER_HOME", filepath.Join(root, "inherited-home"))
 	path := filepath.Join(root, "fake-chrome")
-	data := "#!/bin/sh\nprintf '%s\n' \"$HOME\" \"$@\" >\"${0%/*}/seen\"\n"
+	data := "#!/bin/sh\nprintf '%s\n' \"$HOME\" \"$CFFIXED_USER_HOME\" \"$@\" >\"${0%/*}/seen\"\n"
 	if err := os.WriteFile(path, []byte(data), 0700); err != nil {
 		t.Fatal(err)
 	}
 	<-startWorkbenchChrome(t, path, "about:blank", false)
 	raw, err := os.ReadFile(filepath.Join(root, "seen"))
-	home, flags, _ := strings.Cut(string(raw), "\n")
+	home, rest, _ := strings.Cut(string(raw), "\n")
+	fixedHome, flags, _ := strings.Cut(rest, "\n")
 	if err != nil || home == root || filepath.Base(home) != "home" ||
 		!strings.Contains("\n"+flags, "\n--use-mock-keychain\n") {
 		t.Fatalf("Chrome child HOME and argv: %q %v", raw, err)
+	}
+	if fixedHome != home {
+		t.Fatalf("Chrome child CFFIXED_USER_HOME = %q, want private HOME %q", fixedHome, home)
 	}
 }
 
````
