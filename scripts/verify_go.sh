#!/usr/bin/env bash
# Go host build + test gate (see design_docs/planned/w-world-library-m1.md M6).
#
# The durable LOCAL mirror of CI's go-verify job: `go build ./...` then
# `go test ./... -count=1` from the repo root, resolved relative to this script
# so it runs from any cwd (like verify_ail.sh).
#
# ANTI-FALSE-GREEN GUARD (Standing Rule / V27 / B1): the host/replay tests
# `t.Skip()` silently when neither binary env var is set (pinnedBinary), so a bare
# `go test` would report `ok` with the load-bearing replay assertions never
# running — the exact silent-skip class the mission forbids. This gate FAILS
# LOUDLY if AILANG_BIN is unset OR the binary it names does not report v0.64.1 (every
# role moved there on 2026-11-29, row 275 S2) —
# ONE pin, tracking current AILANG — turning a would-be false-green into a red local
# gate that mirrors CI (where the go-verify job exports it before invoking this script).
# Locally, the operator exports AILANG_BIN=$HOME/.pinned-ailang/ailang (moved off /tmp
# 2026-09-03: macOS wipes /private/tmp on boot, and it took the pin with it — see the
# charter Repo Profile). The replay goldens were re-verified byte-exact on v0.41.0
# (2026-09-22), so the old separate v0.30.0 replay pin is gone: world exercises the
# language it ships against, not an eleven-release-old snapshot of it.
set -euo pipefail
cd "$(dirname "$0")/.."

check_evidence_manifest() {
  python3 - "$1" "$2" <<'PY'
import collections, json, sys

REQUIRED_EVIDENCE_TESTS = {
    "TestAttackerChosenValidatorCannotMintForHostAuthority",
    "TestConstructorNamesActuallyUsedUnorderedTimeouts",
    "TestConstructorPinsBusyTimeoutBelowObjectReadTimeout",
    "TestConstructorRefusesEmptyCompilerVersion",
    "TestConstructorRefusesEmptyRequiredIdentities",
    "TestConstructorRefusesNilReader",
    "TestConstructorRefusesNonPositiveObjectReadTimeout",
    "TestConstructorRefusesUnknownBusyTimeout",
    "TestConstructorRefusesUnsetCompilerIdentity",
    "TestDecodeProposalCapsBeforeParse",
    "TestEnvelopeCanonicalRoundTripAndMACDeferral",
    "TestEnvelopeCarriesTheReportItAlreadyDecoded",
    "TestEnvelopeStrictRefusals",
    "TestFailedProofReportIsRefused",
    "TestFixturesRevalidateAgainstFreshBinaryOutput",
    "TestIncompleteProofReportIsRefused",
    "TestInvalidProofRefIsRefused",
    "TestMalformedProofReportIsRefused",
    "TestMismatchedProofSubjectIsRefused",
    "TestMismatchedProofToolIsRefused",
    "TestMissingProofReportIsRefused",
    "TestNestingDepthBombWithinByteCapIsRefused",
    "TestOtherwisePerfectReportWithWrongMACIsUnauthenticated",
    "TestOtherwisePerfectReportWithoutMACIsUnauthenticated",
    "TestOversizeProofReportIsRefused",
    "TestPayloadHashMismatchIsRefused",
    "TestProducerAdmissionRefusesBacklog",
    "TestProducerCallerCancelIsAnError",
    "TestProducerConstructorPinsBusyTimeoutBelowBothTimeouts",
    "TestProducerConstructorRefusesEmptyCompilerVersion",
    "TestProducerConstructorRefusesEmptyExecPath",
    "TestProducerConstructorRefusesNilReader",
    "TestProducerConstructorRefusesNilWriter",
    "TestProducerConstructorRefusesNonPositiveExecTimeout",
    "TestProducerConstructorRefusesNonPositiveMaxOutputBytes",
    "TestProducerConstructorRefusesNonPositiveObjectReadTimeout",
    "TestProducerConstructorRefusesNonPositiveObjectWriteTimeout",
    "TestProducerConstructorRefusesUnsetCompilerIdentity",
    "TestProducerEndToEndMintsEnvelopeValidatorAccepts",
    "TestProducerExecTimeoutKillsTheWholeProcessGroup",
    "TestProducerInterpretationMatchesEveryFixtureShape",
    "TestProducerMintsValidatorReadableEnvelope",
    "TestProducerRefusesEnvelopeBeyondValidatorReadCap",
    "TestProducerRefusesMissingExecutable",
    "TestProducerRefusesStderrOverflowIndependently",
    "TestProducerRefusesStdoutOverflowIndependently",
    "TestProducerRefutesTamperedExecutableBytes",
    "TestProducerRefutesWrongCompilerVersion",
    "TestProducerRequiresCallerNamedIdentities",
    "TestProducerSurfacesUncertainWriteOutcome",
    "TestProofReportCanonicalRoundTrip",
    "TestProofReportCaps",
    "TestProofReportStrictRefusals",
    "TestProposalStrictRefusals",
    "TestPublicAuthoritySurfaceIsFrozen",
    "TestReaderWaitBoundsCannotBeLostThroughWrapper",
    "TestRealStoreBlockedEnvelopeWriteReturnsWithinObjectWriteTimeout",
    "TestRealStoreBlockedObjectReadReturnsWithinObjectReadTimeout",
    "TestRealStoreBlockedSourceReadReturnsWithinObjectReadTimeout",
    "TestTruncatedTailReportIsRefusedNotPanicked",
    "TestValidatorMintIdentitiesAreDistinct",
    "TestWrongInterfaceIsRefused",
    "TestWrongSemanticIDIsRefused",
    "TestZeroValueForgeryCannotResolve",
}
EXACT_EVIDENCE_TESTS = int(sys.argv[2])

if not REQUIRED_EVIDENCE_TESTS:
    sys.stderr.write("verify_go.sh: FATAL INSTRUMENT FAILURE: REQUIRED_EVIDENCE_TESTS is empty\n")
    sys.exit(1)
events = []
try:
    with open(sys.argv[1], encoding="utf-8") as stream:
        for line in stream:
            if line.strip():
                events.append(json.loads(line))
except Exception as exc:
    sys.stderr.write("verify_go.sh: FATAL INSTRUMENT FAILURE: cannot parse evidence test JSON: %s\n" % exc)
    sys.exit(1)

package_passes = [e for e in events
                  if e.get("Action") == "pass" and not e.get("Test")
                  and e.get("Package", "").endswith("/host/evidence")]
if not package_passes:
    sys.stderr.write("verify_go.sh: FATAL INSTRUMENT FAILURE: zero passing host/evidence packages discovered\n")
    sys.exit(1)

terminal_passes = [e["Test"] for e in events
                   if e.get("Action") == "pass" and e.get("Test") and "/" not in e["Test"]]
if not terminal_passes:
    sys.stderr.write("verify_go.sh: FATAL INSTRUMENT FAILURE: observed terminal named-test pass set is empty\n")
    sys.exit(1)

counts = collections.Counter(terminal_passes)
duplicates = sorted(name for name, count in counts.items() if count != 1)
observed = set(counts)
missing = sorted(REQUIRED_EVIDENCE_TESTS - observed)
extra = sorted(observed - REQUIRED_EVIDENCE_TESTS)
skipped = sorted({e["Test"] for e in events if e.get("Action") == "skip" and e.get("Test")
                  and "/" not in e["Test"] and e["Test"] in REQUIRED_EVIDENCE_TESTS})
failed = sorted({e["Test"] for e in events if e.get("Action") == "fail" and e.get("Test")
                 and "/" not in e["Test"] and e["Test"] in REQUIRED_EVIDENCE_TESTS})
if missing or extra or skipped or failed or duplicates or len(observed) != EXACT_EVIDENCE_TESTS:
    sys.stderr.write("evidence test set differs from REQUIRED_EVIDENCE_TESTS\n")
    sys.stderr.write("  missing=%s\n  skipped=%s\n  failed=%s\n  duplicate=%s\n  extra=%s\n" %
                     (missing, skipped, failed, duplicates, extra))
    sys.stderr.write("  observed_unique=%d exact_required=%d\n" %
                     (len(observed), EXACT_EVIDENCE_TESTS))
    sys.exit(1)

print("   ✓ all %d required top-level evidence tests passed exactly once" % EXACT_EVIDENCE_TESTS)
PY
}

check_mission_config() {
  validator="scripts/mission_decisions.sh"
  charter="design_docs/world-mission.md"
  if [ ! -r "$validator" ]; then
    echo "verify_go.sh: FATAL: mission validator is missing or unreadable: $validator" >&2
    return 1
  fi
  if [ ! -r "$charter" ]; then
    echo "verify_go.sh: FATAL: World charter is missing or unreadable: $charter" >&2
    return 1
  fi
  /bin/bash -n "$validator"
  /bin/bash "$validator" --check --file "$charter"
  echo "   World decision-ledger validated; centralized runtime currency is NOT certified here."
}

# Row 267 r3: design_docs/planned/w-daemon-race-package-timeout-headroom.md §12.
# P is at least 1.25 x the 1044s worst package need. A is the latest heavy start
# on a 2-slot runner: (1044s + 1037s + 1509s of earlier packages) / 2 + 103s.
# Allow Go's 60s backup kill before L.
VERIFY_GO_RACE_PKG_TIMEOUT_S=1500
VERIFY_GO_RACE_START_ALLOWANCE_S=1900
VERIFY_GO_RACE_TIMEOUT_S="${VERIFY_GO_RACE_TIMEOUT_S:-3500}"

VERIFY_GO_RACE_SCOPE_TIMEOUT_S=90
readonly -a race_gcflags=(-gcflags=modernc.org/sqlite/lib=-race=false -gcflags=modernc.org/libc=-race=false)

check_race_bounds() {
  local min
  case "$VERIFY_GO_RACE_TIMEOUT_S" in
    ''|*[!0-9]*) echo "verify_go.sh: FATAL: VERIFY_GO_RACE_TIMEOUT_S must be a positive integer" >&2; return 2 ;;
  esac
  if ! [ "$VERIFY_GO_RACE_TIMEOUT_S" -le "$((70*60 - VERIFY_GO_RACE_SCOPE_TIMEOUT_S - 600 - 10))" ]; then
    echo "verify_go.sh: FATAL: leg + scope + 600s + 10s exceeds 4200s" >&2
    return 2
  fi
  min=$((VERIFY_GO_RACE_PKG_TIMEOUT_S + 60 + VERIFY_GO_RACE_START_ALLOWANCE_S))
  if [ "$VERIFY_GO_RACE_TIMEOUT_S" -lt "$min" ]; then
    echo "verify_go.sh: FATAL: leg bound ${VERIFY_GO_RACE_TIMEOUT_S}s must be at least per-package ${VERIFY_GO_RACE_PKG_TIMEOUT_S}s + 60s backup kill + start allowance ${VERIFY_GO_RACE_START_ALLOWANCE_S}s (${min}s)" >&2
    return 2
  fi
}

race_log=
run_race_leg() {
  python3 - "$race_log" "$@" <<'PYTHON'
import os, signal, subprocess, sys, time
from contextlib import suppress

path, bound = sys.argv[1], int(sys.argv[2])
sink = None
if path:
    try:
        reader = open(path, "rb")
        sink = open(path, "wb")
    except OSError:
        print("::warning::race-cost capture unavailable", flush=True)
        path = ""
def copy_new():
    try:
        end = os.fstat(reader.fileno()).st_size
        while reader.tell() < end:
            data = reader.read(min(65536, end - reader.tell()))
            if not data:
                break
            sys.stdout.buffer.write(data)
        sys.stdout.buffer.flush()
    except OSError:
        with suppress(ProcessLookupError):
            os.killpg(p.pid, signal.SIGKILL)
        raise

p = subprocess.Popen(sys.argv[3:], start_new_session=True, stdout=sink, stderr=sink)
deadline = time.monotonic() + bound
try:
    if not path:
        sys.exit(p.wait(timeout=bound))
    while True:
        left = deadline - time.monotonic()
        if left <= 0:
            raise subprocess.TimeoutExpired(p.args, bound)
        try:
            rc = p.wait(timeout=min(0.1, left))
            break
        except subprocess.TimeoutExpired:
            copy_new()
    copy_new()
    sys.exit(rc)
except subprocess.TimeoutExpired:
    try:
        try:
            # Diagnostics have at most two seconds of grace before SIGKILL.
            listing = subprocess.run(
                ["ps", "-ww", "-eo", "pgid=,etime=,args="],
                capture_output=True, text=True, errors="replace", check=True, timeout=2,
            )
            for line in listing.stdout.splitlines():
                fields = line.split(None, 2)
                if len(fields) == 3 and fields[0] == str(p.pid):
                    print(f"verify_go.sh: still running at the leg bound (elapsed {fields[1]}): {fields[2]}", file=sys.stderr)
        finally:
            with suppress(ProcessLookupError):
                os.killpg(p.pid, signal.SIGKILL)
    except (OSError, subprocess.SubprocessError) as exc:
        print(f"verify_go.sh: could not list race leg processes: {exc}", file=sys.stderr)
    print(f"verify_go.sh: FATAL: -race leg timed out after {bound}s", file=sys.stderr)
    if path:
        with suppress(subprocess.TimeoutExpired):
            p.wait(timeout=2)
        copy_new()
    sys.exit(124)
PYTHON
}
run_race_leg_with_cost() {
  local race_log rc=0 cores
  cores=$(nproc 2>/dev/null || getconf _NPROCESSORS_ONLN 2>/dev/null || echo unavailable)
  echo "race-cost nproc $cores"
  race_log=$(mktemp "${TMPDIR:-/tmp}/race-cost.XXXXXX") || {
    race_log=
    echo "::warning::race-cost capture unavailable"
  }
  run_race_leg "$@" || rc=$?
  python3 scripts/race_cost.py "$race_log" "$VERIFY_GO_RACE_PKG_TIMEOUT_S" || echo "::warning::race-cost parser failed"
  if [ -n "$race_log" ]; then rm -f "$race_log" || :; fi
  return "$rc"
}

if [ "${1:-}" = "--race-cost-wrapper-check" ]; then
  shift
  run_race_leg_with_cost "$@"
  exit $?
fi

if [ "${1:-}" = "--evidence-manifest-check" ]; then
  if [ "$#" -ne 3 ]; then
    echo "usage: $0 --evidence-manifest-check JSON EXACT" >&2
    exit 2
  fi
  check_evidence_manifest "$2" "$3"
  exit $?
fi

if [ "${1:-}" = "--mission-config-check" ]; then
  if [ "$#" -ne 1 ]; then
    echo "usage: $0 --mission-config-check" >&2
    exit 2
  fi
  check_mission_config
  exit $?
fi

if [ "${1:-}" = "--race-bounds-check" ]; then
  check_race_bounds || exit $?
  echo "race bounds: per-package ${VERIFY_GO_RACE_PKG_TIMEOUT_S}s, start allowance ${VERIFY_GO_RACE_START_ALLOWANCE_S}s, leg ${VERIFY_GO_RACE_TIMEOUT_S}s, scope ${VERIFY_GO_RACE_SCOPE_TIMEOUT_S}s"
  exit 0
fi

if [ "${1:-}" = "--race-leg-wrapper-check" ]; then
  shift
  run_race_leg "$@"
  exit $?
fi

check_race_scope() {
  local scope_dir rc=0 f
  scope_dir=$(mktemp -d "${TMPDIR:-/tmp}/race-scope.XXXXXX") || return 1
  run_race_leg "$VERIFY_GO_RACE_SCOPE_TIMEOUT_S" /bin/bash -c '
    set -euo pipefail
    d=$1
    shift
    rc=0
    go list -deps -race modernc.org/sqlite >"$d/list.out" 2>"$d/list.err" || rc=$?
    echo "$rc" >"$d/list.rc"
    [ "$rc" = 0 ] || exit "$rc"
    for dep in modernc.org/sqlite/lib modernc.org/libc; do
      grep -Fx "$dep" "$d/list.out" || { echo "missing dependency: $dep" >&2; exit 1; }
    done
    for test in TestWorldRaceControlLocal TestWorldRaceControlBlob; do
      out="$d/$test.out"
      rc=0
      GORACE="halt_on_error=1 exitcode=66" go test ./host/store -race -count=1 -tags world_race_control -timeout 30s "$@" -run "^${test}$" >"$out" 2>&1 || rc=$?
      echo "$rc" >"$d/$test.rc"
      [ "$rc" != 124 ] || exit 124
      [ "$rc" = 1 ] && [ "$(grep -Fxc "WARNING: DATA RACE" "$out")" = 1 ] &&
        grep -Fq "/host/store.$test" "$out" || { echo "invalid race report: $test" >&2; exit 1; }
      if grep -Eq "^panic:|^--- FAIL:|\[build failed\]|\[no tests to run\]" "$out"; then exit 1; fi
      if [ "$test" = TestWorldRaceControlBlob ]; then
        grep -Fq "modernc.org/sqlite.(*conn).bindBlob" "$out" || exit 1
      fi
    done
  ' scope "$scope_dir" "${race_gcflags[@]}" || rc=$?
  for f in list.err TestWorldRaceControlLocal.out TestWorldRaceControlBlob.out; do
    if [ -f "$scope_dir/$f" ]; then cat "$scope_dir/$f" || { [ "$rc" != 0 ] || rc=1; }; fi
  done
  rm -rf "$scope_dir" || { [ "$rc" != 0 ] || rc=1; }
  if [ "$rc" = 124 ]; then echo "verify_go.sh: FATAL: race scope timed out" >&2; fi
  return "$rc"
}
if [ "${1:-}" = "--race-scope-check" ]; then
  [ "$#" = 1 ] || exit 2
  check_race_scope || exit $?
  exit 0
fi

if [ "$#" -gt 0 ]; then
  echo "verify_go.sh: unrecognized first argument: $1" >&2
  exit 2
fi

if [ -z "${AILANG_BIN:-}" ]; then
  echo "✗ AILANG_BIN is unset — host/replay and host/verifygate tests would t.Skip() silently and this gate would be false-green." >&2
  echo "  Export the pinned released v1.0.0 binary, e.g. AILANG_BIN=$HOME/.pinned-ailang/v1.0.0/ailang" >&2
  exit 1
fi

# STDOUT ONLY (iter-89's class, 4th site, bitten 2026-08-18): a >200MB
# ~/.ailang/state makes every ailang call emit `Observatory: NNNMB` on STDERR
# with a timestamp prefix; capturing 2>&1 here made head-1/awk-2 parse that
# timestamp as the version token and reject the correctly-pinned binary.
# An instrument that captures more than it parses can be voided by a process
# it has nothing to do with — never merge streams into parsed output.
ver="$("$AILANG_BIN" --version 2>/dev/null)" || {
  echo "✗ AILANG_BIN=$AILANG_BIN could not be executed for a version check" >&2
  exit 1
}
# EXACT TOKEN, NEVER A SUBSTRING (iter-66). This assertion used `grep -q 'v0.41.0'`, which the
# string `v0.41.0-205-g54d6bd191-dirty` SATISFIES — so the anti-false-green guard admitted exactly
# the dirty dev build CLAUDE.md forbids, measured against the real script before the fix. The
# released binary reports the bare token in both arms that matter: `AILANG v0.41.0` locally
# (/Users/voightkampff/.pinned-ailang/ailang) and `AILANG v0.41.0` on the linux runner, so
# tightening this cannot red CI. The world-package / verifygate pin moved v0.30.0→v0.41.0 on
# 2026-09-21 (7a262c3, "with the world package").
ver_tok="$(printf '%s\n' "$ver" | head -1 | awk '{print $2}')"
if [ "$ver_tok" != 'v1.0.0' ]; then
  echo "✗ AILANG_BIN=$AILANG_BIN does not report exactly v1.0.0 (got: ${ver_tok:-<none>}) — the world-package / verifygate pin moved to v1.0.0 on 2026-12-14." >&2
  echo "  A -dirty or -N-g<sha> suffix is a REJECTION, not a match: dev builds are forbidden by CLAUDE.md." >&2
  exit 1
fi
echo "── AILANG_BIN=$AILANG_BIN ($ver)"

# Row 181 (attended 2026-10-16): CI runs -race as its own parallel job.
# VERIFY_GO_LEGS: all (default, local) | plain (everything except the -race leg) | race (the
# shared preconditions, the race-detector control and the -race leg only).
VERIFY_GO_LEGS="${VERIFY_GO_LEGS:-all}"
case "$VERIFY_GO_LEGS" in
  all|plain|race) ;;
  *) echo "verify_go.sh: FATAL: VERIFY_GO_LEGS must be all, plain or race (got: $VERIFY_GO_LEGS)" >&2; exit 2 ;;
esac
check_race_bounds || exit $?
echo "── legs: $VERIFY_GO_LEGS (race bounds: per-package ${VERIFY_GO_RACE_PKG_TIMEOUT_S}s, leg ${VERIFY_GO_RACE_TIMEOUT_S}s)"

echo "── tracked-binary hygiene gate"
# SM.A once committed a 15.7 MB Mach-O that every reviewer and both CI jobs passed, because
# nothing looked. The gate (scripts/tracked_binary_gate.sh, whole-blob NUL detector — git's
# own classifier was measured steerable) rejects every committed binary blob EXCEPT the one
# allowance declared here: release PNGs under website/static/img/v1/, each a well-formed PNG
# (CRCs, image-only chunks, nothing after IEND) within the caps below. Fleet-owned (ticket
# ci:world:tracked-binary-rejects-release-png, D-WORLD-DRIVER-1); widen it only by a reviewed
# edit to this line, never a wildcard. Its adversarial arms run first so a broken detector reds.
# D-WORLD-90 (attended 2026-10-22) adds ONE narrower allowance: the World app's OFL fonts under
# host/surfacepage/fonts/, each pinned by exact sha256 (google/fonts at pinned commits; see
# design_docs/mockups/surface-app-v3/fetch-fonts.sh). A new or changed font needs a reviewed edit here.
bash scripts/test_tracked_binary_gate.sh
bash scripts/tracked_binary_gate.sh --allow-png 'website/static/img/v1/' \
  --png-file-cap 1048576 --png-dir-cap 8388608 \
  --allow-font 'host/surfacepage/fonts/' --font-file-cap 1048576 --font-dir-cap 2097152 \
  --font-pin 'Montserrat-Variable.ttf=0f7b311b2f3279e4eef9b2f968bcdbab6e28f4daeb1f049f4f278a902bcd82f7' \
  --font-pin 'IBMPlexMono-Regular.ttf=6a3412f058c7d8dfd9170c41e85ade48e5156ecb89356110ca57a0a27734af46' \
  --font-pin 'IBMPlexMono-Medium.ttf=a9b4c49bb299e05b5f6c481e7fb5e78943d2793249a0c8874ab574a2d1ea6755'

echo "── World mission-input gate (decision ledger)"
check_mission_config

# This deny-list is the measured set: go1.26.0-go1.26.5 on darwin/arm64.
# Future go1.26.6 or go1.27.x versions are not covered here; the canary in this
# gate is the version-agnostic detector for any version that miscompiles the shape.
ACTIVE_GO=$(go env GOVERSION)      # observe; never assign
case "$ACTIVE_GO" in
  go1.26.0|go1.26.1|go1.26.2|go1.26.3|go1.26.4|go1.26.5)
    echo "verify_go.sh: FATAL: active toolchain $ACTIVE_GO miscompiles host/store/scan.go's" >&2
    echo "  array-literal shape (see design_docs/verification/w-race-gate-blindspot/). Pin a" >&2
    echo "  known-good toolchain, e.g. GOTOOLCHAIN=go1.25.6." >&2
    exit 1 ;;
esac

# --- P1 (queue row 48 / D-WORLD-28): the SELECTED toolchain must be at-or-above the
# root module floor. Below it, the nested race-control module's own floor can exceed
# the toolchain that runs it and the known-positive control at :229 goes silently
# unarmed. The floor is READ from ./go.mod, never hardcoded.
go_version_ge() {   # rc 0 = $1 >= $2 ; rc 1 = $1 < $2 ; rc 2 = a token is not a release version
  awk -v a="$1" -v b="$2" 'BEGIN{
    if (a !~ /^go1\.[0-9]+(\.[0-9]+)?$/ || b !~ /^go1\.[0-9]+(\.[0-9]+)?$/) exit 2
    sub(/^go/,"",a); sub(/^go/,"",b)
    na=split(a,A,"."); nb=split(b,B,".")
    n=(na>nb?na:nb)
    for(i=1;i<=n;i++){x=(i<=na?A[i]+0:0); y=(i<=nb?B[i]+0:0)
      if(x>y) exit 0; if(x<y) exit 1}
    exit 0}'
}
root_go_lines=$(awk '/^go /{n++} END{print n+0}' go.mod)
if [ "$root_go_lines" -ne 1 ]; then
  echo "verify_go.sh: FATAL: root go.mod has $root_go_lines column-0 'go ' lines, want exactly 1;" >&2
  echo "  the root module floor cannot be read, so the race-detector control cannot be bounded." >&2
  exit 1
fi
ROOT_FLOOR="go$(awk '/^go /{print $2; exit}' go.mod)"
# Row 61: the comparator's verdict is consumed by `if` DIRECTLY. There is no intermediate
# variable and no `$?` read on the success path, so a dataflow break between the comparison and
# the branch cannot open the gate. The predecessor laundered the verdict through a reassignable
# `floor_rc`, and ONE inserted line (`floor_rc=0`) reopened ALL THREE refusal branches at once --
# below-floor AND malformed-token -- while the gate went on printing an arithmetically false
# success line. Note what does NOT fix it: dropping the variable and reading `case "$?"` is
# fail-OPEN even unmutated, because the intervening `set -e` is itself a successful command that
# resets `$?` (measured). `$?` is still read below, but only to ATTRIBUTE the refusal: every arm
# of that `case` exits, so a broken attribution is still a refusal.
if go_version_ge "$ACTIVE_GO" "$ROOT_FLOOR"; then
  :
else
  case $? in
    1) echo "verify_go.sh: FATAL: active toolchain $ACTIVE_GO is BELOW the root module floor $ROOT_FLOOR;" >&2
       echo "  the race-detector known-positive control would be disarmed. Pin GOTOOLCHAIN to $ROOT_FLOOR or above." >&2
       exit 1 ;;
    *) echo "verify_go.sh: FATAL: cannot order toolchain tokens (ACTIVE_GO=$ACTIVE_GO ROOT_FLOOR=$ROOT_FLOOR);" >&2
       echo "  at least one is not a well-formed goX.Y[.Z] release version." >&2
       exit 1 ;;
  esac
fi
echo "   ✓ toolchain floor gate: $ACTIVE_GO >= root module floor $ROOT_FLOOR"

echo "── race-detector known-positive control"
go version
set +e
race_control_output="$(cd design_docs/verification/w-race-gate-blindspot/racecontrol && GOTOOLCHAIN="$ACTIVE_GO" go run -race . 2>&1)"
set -e
printf '%s\n' "$race_control_output"
if ! grep -q 'WARNING: DATA RACE' <<<"$race_control_output"; then
  echo "verify_go.sh: FATAL: the race detector is not armed; every 0-races result in this gate is void" >&2
  exit 1
fi

echo "── go build ./..."
go version
go build ./...

if [ "$VERIFY_GO_LEGS" != race ]; then
echo "── focused host/evidence named-manifest gate (64 exact top-level tests)"
evidence_json="$(mktemp "${TMPDIR:-/tmp}/verify-go-evidence.XXXXXX")"
trap 'rm -f "$evidence_json"' EXIT
set +e
go test -json ./host/evidence -count=1 >"$evidence_json"
evidence_test_rc=$?
set -e
check_evidence_manifest "$evidence_json" 64
if [ "$evidence_test_rc" -ne 0 ]; then
  echo "verify_go.sh: FATAL: host/evidence go test exited rc=$evidence_test_rc" >&2
  exit "$evidence_test_rc"
fi
rm -f "$evidence_json"
trap - EXIT

echo "── go test ./... -count=1"
go version
go test ./... -count=1
fi

# Row 267 r3: measured race attempts set the three bounds in
# design_docs/planned/w-daemon-race-package-timeout-headroom.md §12.
if [ "$VERIFY_GO_LEGS" != plain ]; then
bash scripts/test_race_leg_bounds.sh
echo "── go test ./... -count=1 -race -timeout ${VERIFY_GO_RACE_PKG_TIMEOUT_S}s (leg bound ${VERIFY_GO_RACE_TIMEOUT_S}s)"
go version
run_race_leg_with_cost "$VERIFY_GO_RACE_TIMEOUT_S" go test ./... -count=1 -race -timeout "${VERIFY_GO_RACE_PKG_TIMEOUT_S}s" "${race_gcflags[@]}"
check_race_scope
fi

echo "✓ go gate PASSED ($VERIFY_GO_LEGS): build clean; legs run pass with pinned AILANG_BIN ($ver)"
