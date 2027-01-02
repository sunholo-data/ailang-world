#!/usr/bin/env bash
# ailang-code verify gate (see charter Repo Profile; design_docs/planned/w-m1-ailang-hardening.md §D5).
#
# NON-VACUOUS required-check-manifest gate over every .ail module in the repo. Runs on the pinned
# released `ailang` (v0.30.0). Two facts make exit codes insufficient, so this gate PARSES JSON:
#   - a Z3 encoding error exits 0 SILENTLY (verify.errors>0 but rc 0, V10);
#   - a dropped contract vanishes from verify.results[] with rc 0 (V20);
#   - a deleted test pair still clears an aggregate floor (V21).
# So the gate asserts a HARDCODED manifest of proven-contract and passing-test IDENTITIES (not
# aggregate counts), with exact totals as SECONDARY checks only.
#
# Gate policy is HARDCODED and deliberately NOT env-overridable: there are no MIN_* or timeout
# knobs. AILANG_BIN (the binary PATH, not gate strength) is the ONLY configurable knob. CI installs
# and checksum-verifies its own released binary and exports AILANG_BIN.
#
# Module paths must match file paths relative to the SOURCE ROOT (MOD010). A source root is the
# directory a module's namespace prefix is relative to, so we cd into that base before checking and
# pass the module path relative to it:
#   - design_docs/sketches/foo.ail declares `module sketches/foo` -> base=design_docs, rel=sketches/foo.ail
#   - world/foo.ail              declares `module world/foo`      -> base=.          , rel=world/foo.ail
# ROOTS pairs each swept tree with the base cwd its module names are relative to, as "base|tree".
#
# python3 is REQUIRED (JSON parse; no jq dependency). Its absence fails the script LOUDLY rather
# than passing vacuously. It is present on macOS dev machines and ubuntu-latest CI runners.
#
# NOTE (test-name collisions, V22): `ailang test --format json world/` merges modules into one JSON
# with BARE test names. Two test-bearing modules exist now (world/logepoch + world/contracts) with
# distinct function names ⇒ no collision. A future colliding name would force Leg 2 to per-module
# runs (documented escape hatch).
# ── FLOOR-RAISE COUPLING INVENTORY — charter row 43 ──────────────────────────
# Raising the verified-identity floor (a new identity in REQUIRED_VERIFIED below)
# touches SIX files. No single gate enumerates the set — each site only reds
# individually, in discovery order. Edit all six in the SAME commit:
#   1. world/<module>.ail                              the new contract (the law)
#   2. packages/world-core/world/<module>.ail          regenerate: ./scripts/build_world_package.sh
#                                                      (step 3/9 byte-identity; never hand-edit)
#   3. scripts/verify_ail.sh                           BOTH constants: REQUIRED_VERIFIED and
#                                                      EXACT_TOTAL_VERIFIED
#   4. scripts/world_package_ready_packet.golden.json  contentHash, tarballSHA256, tarballBytes;
#                                                      step 9/9 reds printing a diff against the
#                                                      committed golden; replace the golden with
#                                                      the diff's new line and re-run
#   5. docs/SELF_MOD_PUBLISH.md                        digest-table rows for contentHash and
#                                                      tarballSHA256 (host/runbook binds doc↔golden)
#   6. host/verifygate/module_manifest_gate_test.go    the pristine-control marker string —
#                                                      hand-maintained BY DESIGN; deriving it from
#                                                      EXACT_TOTAL_VERIFIED would make the control
#                                                      vacuous (row 43's evaluator refutation)
# interfaceHash (v1, manifest coverage only; the exported-interface digest is
# interfaceHashV2) does not move for .ail byte changes or packaged-module changes that leave
# the hashed manifest fields unchanged. It MUST move when a hashed manifest field changes,
# including name, edition, the optional AILANG bound, exports, or effects. Do not "fix" the
# third digest on a Tier-1 raise. A raise that changes the hashed manifest fields (or the
# packaged-module census) touches additional sites beyond these six; that inventory is
# deferred to a future item pending a first-party rehearsal.
# Recipe + rationale: design_docs/coding-standards.md §S8.
# Enforced by: host/verifygate/floor_raise_inventory_test.go.
# ── END FLOOR-RAISE COUPLING INVENTORY ───────────────────────────────────────
set -uo pipefail
cd "$(dirname "$0")/.."

AILANG_BIN="${AILANG_BIN:-ailang}"

# ── Released-binary assertion and announcement for legs 1-2 ──────────────────
_ail_release_verdict() { # $1=version token; prints one stable verdict code
  local tok="$1"
  if [ -z "$tok" ]; then
    printf '%s\n' NO_VERSION_TOKEN
  elif [[ "$tok" =~ (-dirty$|-[0-9]+-g[0-9a-f]+) ]]; then
    printf '%s\n' DEV_BUILD
  elif ! [[ "$tok" =~ ^v[0-9]+\.[0-9]+\.[0-9]+(-[A-Za-z0-9.]+)?$ ]]; then
    printf '%s\n' NOT_A_RELEASE
  else
    printf '%s\n' OK
  fi
}

_refuse() { # $1=stable code; $2=detail
  echo "✗ AILANG_BIN refused [$1]: $2" >&2
  exit 1
}

# Known-positive control: if these disagree, no observation made by this instrument is trustworthy.
while IFS='|' read -r _control_token _control_expected; do
  _control_actual="$(_ail_release_verdict "$_control_token")"
  if [ "$_control_actual" != "$_control_expected" ]; then
    echo "verify_ail.sh: FATAL: release-verdict instrument broken: token '${_control_token:-<empty>}' expected $_control_expected, got $_control_actual" >&2
    exit 1
  fi
done <<'CONTROL'
v0.30.0|OK
v0.30.0-205-g54d6bd191-dirty|DEV_BUILD
|NO_VERSION_TOKEN
CONTROL

if ! _ail_resolved="$(command -v -- "$AILANG_BIN" 2>/dev/null)"; then
  _refuse UNRESOLVABLE "'$AILANG_BIN' is not an executable command"
fi
# stdout ONLY — never `2>&1`. The binary emits operational warnings on stderr (measured
# 2026-08-17: `Observatory: 269MB (warn threshold: 200MB)` once `~/.ailang/state` crossed the
# threshold), and merging them puts a log line FIRST, so `head -1` reads the log timestamp as
# the version token and this gate refuses NOT_A_RELEASE on a perfectly good pinned release.
# An empty stdout still refuses loudly below (NO_VERSION_OUTPUT), so nothing is weakened.
_ail_version_line="$("$AILANG_BIN" --version 2>/dev/null | head -1)"
if [ -z "$_ail_version_line" ]; then
  _refuse NO_VERSION_OUTPUT "--version produced no first line"
fi
_ail_version_tok="$(printf '%s\n' "$_ail_version_line" | awk '{print $2}')"
if [ -z "$_ail_version_tok" ]; then
  _refuse NO_VERSION_TOKEN "first --version line has no version token: $_ail_version_line"
fi
_ail_verdict="$(_ail_release_verdict "$_ail_version_tok")"
if [ "$_ail_verdict" = DEV_BUILD ]; then
  _refuse DEV_BUILD "version token '$_ail_version_tok' identifies a development build"
fi
if [ "$_ail_verdict" = NOT_A_RELEASE ]; then
  _refuse NOT_A_RELEASE "version token '$_ail_version_tok' is not an upstream release"
fi

echo "── legs 1-2 AILANG_BIN=$_ail_resolved ($_ail_version_line)"
# Expected-release notice (charter 9/CF-A-2). MEMBERSHIP, not equality against one line.
#
# The warning this replaces compared against the v0.30.0 pin and so fired on EVERY CI run once the
# `9/OD-10` ACCEPT ruling made legs 1-2 track releases — and a warning that always fires is not a
# signal. An equality test against a single recorded observation just MOVES that defect: legs 1-2
# legitimately resolve TWO different releases depending on lane, because CI's job 1 exports no
# AILANG_BIN (ci.yml:87 exports only WORLD_PKG_AILANG_BIN) and takes `releases/latest` off PATH,
# while a local operator exports the documented v0.30.0 pin. Under equality the local lane then
# printed `moved from 'v0.33.0' to 'v0.30.0'` on every run — always-firing again, and false: the
# operator's deliberate pin is not an upstream move.
#
# So the file lists the releases legs 1-2 are EXPECTED to resolve, and the notice fires only on a
# token outside that set. Quiet in both real lanes today; fires once when upstream's `latest` moves,
# which is exactly the 2026-08-04 v0.30.0 -> v0.33.0 event that created charter item 9 and ran
# unnoticed for two iterations. Non-fatal by construction — it can never red CI.
_ail_expected_releases="$(grep -vE '^[[:space:]]*(#|$)' scripts/testdata/ailang_release_observed.txt)"
[ -n "$_ail_expected_releases" ] || {
  echo "verify_ail.sh: FATAL: scripts/testdata/ailang_release_observed.txt lists no releases — an empty set would silence this notice forever rather than firing it." >&2
  exit 1
}
_ail_expected_list="$(printf '%s' "$_ail_expected_releases" | tr '\n' ' ')"
case " $_ail_expected_list " in
  *" $_ail_version_tok "*) ;;
  *)
    echo "ℹ UNRECOGNISED RELEASE: legs 1-2 resolved '$_ail_version_tok', which is not among the"
    echo "  releases this repo expects (${_ail_expected_list% }). The primary"
    echo "  .ail gate has switched compiler — review it, then update scripts/testdata/ailang_release_observed.txt."
    ;;
esac

command -v python3 >/dev/null 2>&1 || {
  echo "✗ python3 not found — the gate parses JSON with python3 and cannot run without it" >&2
  exit 1
}

# ── Hardcoded gate policy (NOT env-overridable) ───────────────────────────────
# The manifest is keyed by (repo-relative module file, bare function name): ai-check emits BARE
# names in verify.results[].function (V17). Sketches are excluded from the world/ total, so a
# contracted sketch can neither mask a required identity nor perturb the total. Sketches carry EMPTY
# required sets except design_docs/sketches/effectplan.ail, design_docs/sketches/execargs.ail,
# design_docs/sketches/decisionpacket.ail, design_docs/sketches/appmanifest.ail,
# design_docs/sketches/appregistry.ail, design_docs/sketches/operatoraction.ail,
# design_docs/sketches/approvallaw.ail, design_docs/sketches/policylaw.ail,
# design_docs/sketches/messagesauthority.ail and design_docs/sketches/onboarding.ail, whose law
# proofs are gated by name.
# The packages/se-tools transitions (row 134 M5) are likewise outside world/: their contracts are
# gated by name per module, and they never count toward the world/ total (the S8 floor).
GATE_LEG_TIMEOUT_S=120   # wall-clock cap per ai-check module leg (Standing Rule 6, V26)
GATE_TEST_TIMEOUT_S=180  # wall-clock cap for the directory-mode test leg (V26)
export GATE_LEG_TIMEOUT_S GATE_TEST_TIMEOUT_S

# "base|tree": cd into `base`, then find/check .ail files under `tree` (relative to base).
ROOTS=(
  "design_docs|."
  ".|world"
  "packages/se-tools|se_tools"
  "host|assistantail"
  "host|connector"
  "apps|files"
  "apps|analytics"
  "apps|bigquery"
  "apps|blender"
  "apps|sentry"
  "apps|browser"
  "apps|email"
  "apps|gcs"
  "apps|docs"
  "apps|github"
)

# Exact Leg-1 module manifest (identity allowlist, NOT a count). An intentional module
# add/remove is a ONE-LINE edit here, in the SAME commit. Repo-relative paths, matching
# the sweep's $mod key.
LEG1_MODULES=(
  apps/analytics/app.ail
  apps/bigquery/app.ail
  apps/blender/app.ail
  apps/browser/app.ail
  apps/docs/app.ail
  apps/email/app.ail
  apps/files/app.ail
  apps/gcs/app.ail
  apps/github/app.ail
  apps/sentry/app.ail
  design_docs/sketches/appevolution.ail
  design_docs/sketches/appmanifest.ail
  design_docs/sketches/appregistry.ail
  design_docs/sketches/approvalevidence.ail
  design_docs/sketches/approvallaw.ail
  design_docs/sketches/browserconfinement.ail
  design_docs/sketches/connectorreplay.ail
  design_docs/sketches/decisionpacket.ail
  design_docs/sketches/effectbroker.ail
  design_docs/sketches/effectplan.ail
  design_docs/sketches/egressproxy.ail
  design_docs/sketches/execargs.ail
  design_docs/sketches/filesstudio.ail
  design_docs/sketches/logepoch.ail
  design_docs/sketches/messagesauthority.ail
  design_docs/sketches/narrow.ail
  design_docs/sketches/onboarding.ail
  design_docs/sketches/operatoraction.ail
  design_docs/sketches/policylaw.ail
  design_docs/sketches/scheduleblock.ail
  design_docs/sketches/scheduleoutcome.ail
  design_docs/sketches/storejournal.ail
  design_docs/sketches/transitions.ail
  design_docs/sketches/worlddapi.ail
  design_docs/sketches/worldkernel.ail
  design_docs/sketches/worldtypes.ail
  host/assistantail/policy.ail
  host/connector/contract.ail
  host/connector/readiness.ail
  host/connector/secretpolicy.ail
  packages/se-tools/se_tools/builtins_search.ail
  packages/se-tools/se_tools/check.ail
  packages/se-tools/se_tools/cli.ail
  packages/se-tools/se_tools/delete.ail
  packages/se-tools/se_tools/edit.ail
  packages/se-tools/se_tools/episode_status.ail
  packages/se-tools/se_tools/examples_search.ail
  packages/se-tools/se_tools/exec.ail
  packages/se-tools/se_tools/exec_start.ail
  packages/se-tools/se_tools/exec_collect.ail
  packages/se-tools/se_tools/list.ail
  packages/se-tools/se_tools/package_scope.ail
  packages/se-tools/se_tools/read.ail
  packages/se-tools/se_tools/run.ail
  packages/se-tools/se_tools/search.ail
  packages/se-tools/se_tools/skill_list.ail
  packages/se-tools/se_tools/skill_read.ail
  packages/se-tools/se_tools/status.ail
  packages/se-tools/se_tools/verify.ail
  packages/se-tools/se_tools/workspace_diff.ail
  packages/se-tools/se_tools/world_history.ail
  packages/se-tools/se_tools/write.ail
  world/contracts.ail
  world/logepoch.ail
  world/transitions.ail
  world/types.ail
)

# ── Leg 0 — bounded execution (hardcoded deadlines, non-env-overridable, V26) ──
# ai-check -timeout bounds only individual Z3 queries and `ailang test` has no timeout at all (V26),
# so a solver/runner/parse hang would block CI indefinitely. Every binary invocation in BOTH legs
# runs through this wrapper: start the child in its own process group and, on expiry, SIGKILL the
# WHOLE group, print a named TIMEOUT to STDERR, and exit 124. A 124 is the ONE fatal, non-advisory
# exit code (distinct from the Z3-error-exits-0 and counterexample-exits-1 classes the JSON parse
# handles). python3's start_new_session gives us the process group.
# Both callers parse $out as JSON, so stderr MUST NOT be merged into it — it is captured to
# "$out.err" instead and surfaced by the failure branches. Measured 2026-08-17: the binary
# prints operational warnings on stderr (`Observatory: 269MB (warn threshold: 200MB)` once
# `~/.ailang/state` crossed the threshold); merged, that line lands FIRST and every leg died
# on `could not parse ai-check JSON (Extra data: line 1 column 5)` — a green tree reading as a
# repo-wide KILL, with the binary, the modules and the contracts all fine.
run_bounded() {  # $1=timeout_s  $2=out_file  $3..=cmd ;  exit 124 + named msg on expiry
  local t="$1" out="$2"; shift 2
  python3 - "$t" "$out" "$@" <<'PY'
import os, signal, subprocess, sys
t = int(sys.argv[1]); out = sys.argv[2]; cmd = sys.argv[3:]
with open(out, "wb") as f, open(out + ".err", "wb") as e:
    p = subprocess.Popen(cmd, stdout=f, stderr=e, start_new_session=True)
    try:
        sys.exit(p.wait(timeout=t))
    except subprocess.TimeoutExpired:
        os.killpg(os.getpgid(p.pid), signal.SIGKILL)
        sys.stderr.write("✗ TIMEOUT after %ds: %s\n" % (t, " ".join(cmd))); sys.exit(124)
PY
}

# NUL-aware diagnostic formatter. Reads a NUL-delimited set file and prints ONE
# shell-quoted token per line, so `diff -u` stays line-oriented and a pathological path
# (newline, |, space, glob char) is RENDERED safely rather than PARSED.
_nul_quoted_lines() { # $1=NUL-delimited file
  local _p
  while IFS= read -r -d '' _p; do printf '%q\n' "$_p"; done < "$1"
}

# Absolute temp paths: Leg 1 runs run_bounded inside `( cd "$base" ... )`, so the out-file path
# must not be relative to the changed cwd.
tmp_json="$(mktemp -t verify_ail_json.XXXXXX)"
tmp_test_json="$(mktemp -t verify_ail_test.XXXXXX)"
tmp_mods_actual="$(mktemp -t verify_ail_mods_a.XXXXXX)"
tmp_mods_expected="$(mktemp -t verify_ail_mods_e.XXXXXX)"
trap 'rm -f "$tmp_json" "$tmp_test_json" "$tmp_mods_actual" "$tmp_mods_expected"' EXIT

# ── Leg 1 — ai-check required-check manifest ──────────────────────────────────
# For each swept module: run bounded, capture JSON, parse. Exit codes ADVISORY (JSON is
# authoritative) EXCEPT a 124 TIMEOUT which is FATAL. The python parser routes its failure message
# to STDERR (so it survives the $() stdout capture) and prints only the module's verified count to
# STDOUT on success.
echo "── Leg 1: ai-check required-check manifest"
total_verified=0
checked=0

# ── Leg 1a — enumerate ONCE into parallel indexed arrays (NUL end to end; no delimiter
# is ever embedded in a record, so no path can be mis-parsed by the gate that must reject it).
bases=(); rels=(); mods=()
for entry in "${ROOTS[@]}"; do
  base="${entry%%|*}"
  tree="${entry#*|}"
  if [ "$tree" = "." ]; then searchdir="$base"; else searchdir="$base/$tree"; fi
  [ -d "$searchdir" ] || continue
  while IFS= read -r -d '' f; do
    bases+=("$base")
    rels+=("${f#"$base"/}")      # module path relative to its base (what ai-check wants)
    mods+=("${f#./}")            # repo-relative path (manifest key), normalized (gemini catch)
    # -iname, NOT -name: `-name '*.ail'` is case-SENSITIVE, so `world/SNEAKY.AIL` was invisible to
    # the enumeration and therefore to the compare — the gate printed its own "module set equals the
    # LEG1_MODULES allowlist (11 modules)" success line with an unenumerated module sitting in world/.
    # A recogniser's coverage is a property of its INPUT GRAMMAR, not of its branch count. Case
    # variants are 0 today (`find … -iname '*.ail' ! -name '*.ail'` → 0), so this does not move the
    # set; it closes the spelling. A variant now enters `mods`, mismatches the allowlist, and is
    # refused BEFORE any ai-check runs.
  done < <(find "$searchdir" -iname '*.ail' -print0 | sort -z)
done

# ── Leg 1b — MEMBERSHIP COMPARE, before any ai-check runs.
# Guards come BEFORE the printf writes and read ${#arr[@]}: under `set -u` (line 30) with
# bash 3.2 (the rig's /usr/bin/env bash), "${arr[@]}" on an EMPTY array is an unbound-variable
# ABORT, so a write-then-guard order would kill the script before its own null-case message
# could ever print. ${#arr[@]} is set -u-safe on an empty array.
if [ "${#mods[@]}" -eq 0 ]; then
  echo "✗ swept .ail enumeration was empty — the membership compare would pass vacuously; failing loudly" >&2
  exit 1
fi
if [ "${#LEG1_MODULES[@]}" -eq 0 ]; then
  echo "✗ LEG1_MODULES allowlist is empty — the membership compare would pass vacuously; failing loudly" >&2
  exit 1
fi
printf '%s\0' "${mods[@]}"         | LC_ALL=C sort -z > "$tmp_mods_actual"
printf '%s\0' "${LEG1_MODULES[@]}" | LC_ALL=C sort -z > "$tmp_mods_expected"
if ! cmp -s "$tmp_mods_expected" "$tmp_mods_actual"; then
  echo "✗ swept .ail module set differs from the LEG1_MODULES allowlist — an intentional" >&2
  echo "  module add/remove must edit LEG1_MODULES in scripts/verify_ail.sh in the SAME commit" >&2
  diff -u --label "expected: LEG1_MODULES in scripts/verify_ail.sh" \
          --label "actual:   .ail files swept under ROOTS" \
          <(_nul_quoted_lines "$tmp_mods_expected") <(_nul_quoted_lines "$tmp_mods_actual") >&2
  exit 1
fi
echo "   ✓ swept .ail module set equals the LEG1_MODULES allowlist (${#mods[@]} modules)"

# ── Leg 1c — consume the SAME arrays by index. cwd / run_bounded / absolute-temp semantics
# are untouched; "what is compared" and "what is checked" are the same array objects.
for i in "${!mods[@]}"; do
  base="${bases[$i]}"
  rel="${rels[$i]}"
  mod="${mods[$i]}"
  checked=$((checked + 1))
  echo "   ai-check $mod"
  ( cd "$base" && run_bounded "$GATE_LEG_TIMEOUT_S" "$tmp_json" "$AILANG_BIN" ai-check -timeout 5s "$rel" )
  rc=$?
  if [ "$rc" -eq 124 ]; then
    echo "✗ ai-check TIMEOUT on $mod (>${GATE_LEG_TIMEOUT_S}s)" >&2
    [ -s "$tmp_json.err" ] && { echo "   stderr tail:" >&2; tail -5 "$tmp_json.err" >&2; }
    exit 1
  fi
  # other exit codes advisory (V10/V20) — the JSON parse below is authoritative
  mod_verified=$(python3 - "$mod" "$tmp_json" <<'PY'
import json, sys
mod = sys.argv[1]
# Hardcoded manifest — keyed by (repo-relative module file, bare function name), V17.
# Before adding an identity here: read the FLOOR-RAISE COUPLING INVENTORY at the head of this file.
SE_CORE = {"noDotDotSegment", "pathOk", "argKeyAllowed", "inputKeyAllowed"}
REQUIRED_VERIFIED = {
    "design_docs/sketches/onboarding.ail": {"previewSizeOk", "goPreviewRefusal", "onboardingActionRefusal", "onboardingTransitionAllowed", "onboardingQueueDecision", "onboardingExpired", "longGrantMissing", "toolPathFinding", "onboardingInstallRefusal", "onboardingReceiptMatches", "onboardingPathRefusal", "onboardingRunnerAdmits"},
    "design_docs/sketches/messagesauthority.ail": {
        "toolClass", "modeAdmitted", "draftArgAllowed", "draftSizeOk", "correlationOk",
        "inboxNameOk", "inboxGranted", "messageInInbox", "readArgAllowed", "listLimit", "messagesStoreOk", "storeSettingOk", "messagesRefusal"},
    "packages/se-tools/se_tools/package_scope.ail": {
        "packageSourceContains", "packageReservationOverlap", "packageSourceAllowed",
        "packageEffectSelectable", "packageStateAllowed", "packageWorkerGrantAllowed"},
    "packages/se-tools/se_tools/world_history.ail": {"exactlyOne", "digitOrEnd", "rowOk", "prOk", "pathOk", "sameRepo", "resultCount", "before", "argKeyAllowed", "opAllowed", "episodeOk", "completeFileList", "sourceRefusal", "matchStatus"},
    "world/transitions.ail": {"applyRevision", "plan", "verify"},
    "world/contracts.ail":   {"commitBoundaryHolds", "isValidNextWorld",
                              "proposalMatchesWorld", "verificationMatchesProposal", "commitAllowed"},
    "world/logepoch.ail":    {"sameRef", "servesEntry"},
    "world/types.ail":       {"gradeOf", "timeoutOutcome", "timeoutFiredLegally",
                             "validEscalation", "validDefer", "wellFormedSchedule"},
    # The effect-plan law (queue row 134 M1): Go parsePlan mirrors these, bound by
    # host/coordinator/effectplan_drift_test.go. A sketch, so excluded from the world/
    # total below: this set gates the sketch's own proofs without moving the S8 floor.
    "design_docs/sketches/effectplan.ail": {
        "effectCountOk", "idLengthOk", "idByteOk", "idsDistinct", "requirementMatches",
        "payloadSizeOk", "reservedOutputKey", "finishKeyAllowed", "resultPresenceOk",
        "finishNeedsEffect", "effectLawfulAgainst", "planShapeLawful"},
    # The credential egress proxy law (queue row 294 M1–M3, D-PROXY-1..4 = A): Go mirrors in
    # host/egressproxy/law.go, bound by host/egressproxy/law_drift_test.go. A sketch, so
    # excluded from the world/ total: gated by name without moving the S8 floor.
    "design_docs/sketches/egressproxy.ail": {
        "egressEffectAllowed", "egressHandleNameOk", "egressHostOk", "egressMethodAllowed",
        "egressPathSafe", "egressPathMatchesPrefix", "egressHeaderNameSafe",
        "egressStatusIsRedirect", "egressBudgetNext", "egressRequestRefusal",
        "egressProviderKindOk", "egressOpRefOk", "egressOpAccountOk",
        "egressBindingBudgetOk", "egressBindingCountOk", "egressBindingRefusal",
        "egressReplayModeOk", "egressReplayRecordEligible", "egressReplayLookupRefusal",
        "egressAuditRedactionBadge", "egressAuditSummaryRefusal"},
    # The MCP connector deterministic replay & audit law (queue row 277 M3): Go mirrors in
    # host/connector/replay_law.go, bound by host/connector/replay_law_drift_test.go. A sketch,
    # so excluded from the world/ total: gated by name without moving the S8 floor.
    "design_docs/sketches/connectorreplay.ail": {
        "connectorEffectAllowed", "connectorModeAllowed", "connectorTruthLabelOk",
        "connectorReplayModeOk", "connectorReplayRecordEligible", "connectorReplayLookupRefusal",
        "connectorAuditSummaryRefusal", "connectorStatusBadge"},
    # The confined Browser MCP isolation & artifact capture law (queue row 323 M3): Go mirrors in
    # host/connector/browser_law.go, bound by host/connector/browser_law_drift_test.go. A sketch,
    # so excluded from the world/ total: gated by name without moving the S8 floor.
    "design_docs/sketches/browserconfinement.ail": {
        "browserToolModeAllowed", "browserFlagForbidden", "browserCaptureExtKind",
        "browserCaptureArtifactRefusal", "browserArgPathRefusal", "browserProfileIsolationOk"},
    # The Workspace.Exec argument-matching law (queue row 140 M1): Go MatchExecArgs mirrors
    # these, bound by host/broker/execargs_drift_test.go. A sketch, so excluded from the
    # world/ total: gated by name without moving the S8 floor.
    "design_docs/sketches/execargs.ail": {
        "noDotDotSegment", "pathOk", "flagNameOf", "flagValueOf", "flagRuleMatches",
        "consumesNext", "digitByteOk", "intValueOk", "regexValueOk", "flagValueOk",
        "pkgpatternOk", "testfileOk", "positionalOk", "dashDashOk", "argCountOk"},
    # The decision-packet law (queue row 172 M1): Go mirrors in host/coordinator/decisionpacket.go,
    # bound by host/coordinator/decisionpacket_drift_test.go. A sketch, so excluded from the world/
    # total: gated by name without moving the S8 floor.
    # The World app manifest law (queue row 274 M1): Go mirrors in host/appmanifest/manifest.go,
    # bound by host/appmanifest/drift_test.go. A sketch, so excluded from the world/ total: gated
    # by name without moving the S8 floor.
    "design_docs/sketches/appmanifest.ail": {
        "schemaOk", "nameLenOk", "nameByteOk", "nameReserved", "titleLenOk", "summaryLenOk",
        "agentOk", "modeOk", "deadlineOk", "ttlOk", "effectAllowed", "scopeOk", "budgetOk",
        "grantNarrows", "grantCountOk", "listCountOk", "checkNameLenOk", "checkTimeoutOk",
        "outputKindOk", "noDotDotSegment", "outputGlobOk", "viewOk", "viewCountOk"},
    # The World app registry's revision law (queue row 274 M1b): Go mirrors in
    # host/appregistry/laws.go, bound by host/appregistry/drift_test.go (parses the sketch).
    "design_docs/sketches/appregistry.ail": {
        "revisionParentOk", "nextRevisionOk", "nextVersion", "versionOk", "publishChanges",
        "retireOk", "appCountOk", "transitionCountOk", "manifestPinned", "listingState", "launchable"},
    # The operator-action lifecycle law (queue row 275 S3): host/store's SQL transitions and
    # schema CHECKs are bound to it by host/store/operatoraction_drift_test.go (parses the sketch).
    "design_docs/sketches/operatoraction.ail": {
        "isKind", "isState", "isInitial", "isTerminal", "isOwned", "isApproved", "isExpirable",
        "expiresLazily", "allowed", "refusal",
        "runnerAvailable", "launchProcessStatus", "startReviewFound", "finishReviewFound"},
    # The approval evidence manifest, anti-TOCTOU, follow-up & notification laws (queue row 295 M2+M3):
    # Go mirrors in host/approval/evidence_law.go, bound by host/approval/evidence_law_drift_test.go.
    "design_docs/sketches/approvalevidence.ail": {
        "evidenceKindOk", "evidenceDigestShapeOk", "evidenceItemRefusal",
        "evidenceFreshness", "evidenceApprovalGate",
        "changeRequestRefusal", "changeRequestDispatchMode", "reviewNotificationTarget"},
    # The approval laws (queue row 275 S4): Go mirrors in host/broker (decision_law.go,
    # finish_confirm.go, registry_publish.go, approve.go) and host/approval (admit.go, allowance.go,
    # operator_action.go, request.go, verb.go), bound by
    # host/broker/approvallaw_drift_test.go and host/approval/approvallaw_drift_test.go.
    "design_docs/sketches/approvallaw.ail": {
        "decisionWindowMax", "subjectStep", "decisionStep", "finishConfirmRefusal",
        "publishOutcome", "admitVerdict", "mintMismatch", "allowanceDrawRefusal",
        "operatorActionRefusal", "mintRequestRefusal", "verbRequestRefusal", "publishScopeRefusal",
        "revokeRefusal", "enrolRefusal", "publishReconcilable"},
    # Preset, launch, session and journal policy (queue row 275 S5): Go mirrors in
    # cmd/ailang-worldd (preset.go, episode_finish.go, episode_launch.go) and host/store
    # (journal.go), bound by cmd/ailang-worldd/policylaw_drift_test.go and
    # host/store/policylaw_drift_test.go. graderName, sessionGrantsText, outcomeRule and
    # effectInvocationShape carry no contract (string and list builders) and are gated by Leg 2h.
    "design_docs/sketches/scheduleblock.ail": {"scheduleOverdue", "blockChanged", "agentLaunchAdmitted"},
    "design_docs/sketches/scheduleoutcome.ail": {
        "episodeOutcome", "deliveryAutoMergeAllowed", "episodeStartCount", "episodeEndsEarly",
        "allowedPathsDigestChanged", "downgradedPRRecheckAllowed", "downgradedPRPromotionAction",
        "localLaunchBurstAdmitted", "catchupOrderBefore", "launchFailureTripsBreaker"},
    "design_docs/sketches/appevolution.ail": {
        "evolutionBuiltinApp", "evolutionStatusOk", "evolutionTransitionOk",
        "evolutionNoteSizeOk", "evolutionContextSizeOk", "evolutionCommitLimit",
        "evolutionIdLenOk"},
    "host/assistantail/policy.ail": {
        "actionKindAllowed", "cliCommandAllowed", "finishOutcomeFailed",
        "classifyEpisodeStatus", "episodeIsRunning", "episodeMatchesDuplicate",
        "duplicateLaunchAllowed", "episodeOverlapsTarget",
        "uiNotesScheduleShouldRun", "uiNoteClaimActive",
        "uiNoteSelectableForEpisode", "uiNoteShouldResolveOnPR",
        "actionTaskBoundsOk",
        "actionLabelBoundsOk", "actionProposalCap", "safeSurfaceUrl",
        "safeHashTarget", "a2uiToneAllowed", "a2uiCheckStatusAllowed",
        "a2uiCardCap", "quotaTier", "agentProviderBucket", "agentModelProviderBucket", "providerQuotaAllows", "providerQuotaAllowsForBucket",
        "normalizeRunnerKind", "cloudConcurrencyAllows", "cloudResultBoundsVerdict",
        "cloudEpisodeOverlayState", "cloudEpisodeRetained", "clearOrphanAllowed",
        "outboxInboxLenOk", "outboxInboxByteOk", "outboxAllowlistCountOk",
        "outboxTargetAdmitted", "outboxBatchAdmitted",
        "normalizeRoutingMode", "headroomCandidateBeats", "estimateCloudRunCostMicroUSD",
        "reviewBriefSignalTag", "reviewBriefSignalTier", "scheduleDeliveryNeedsNotice"},
    "host/connector/contract.ail": {
        "classifyLiveContractStatus", "contractPassed"},
    "host/connector/readiness.ail": {
        "isPlaceholderLower", "secretSourceKind", "classifyReadinessStatus",
        "classifyOpErrorLower", "onePasswordTitleMatchScoreLower",
        "subdomainWildcardOk"},
    "host/connector/secretpolicy.ail": {
        "secretProviderAllowed", "onePasswordRefSafetyOk", "onePasswordAccountOk",
        "connectorEnvKeyBlocked", "secretEnvNameOk"},
    "apps/files/app.ail": {
        "filesExportExtAllowed", "filesExportChainsDocparse",
        "filesContentBytesOk", "filesChainDepthOk", "filesActionAllowed"},
    "apps/analytics/app.ail": {
        "gaActionAllowed", "gaToolAllowed", "gaPropertyIdOk",
        "gaIdentifierOk", "gaDateSpecOk", "gaRowLimitClamp",
        "gaMetricCountOk", "gaDimensionCountOk"},
    "apps/bigquery/app.ail": {
        "bqActionAllowed", "bqToolAllowed", "bqSqlReadOnlyOk",
        "bqRowLimitClamp", "bqBytesCapOk", "bqIdentifierOk"},
    "apps/blender/app.ail": {
        "blenderActionAllowed", "blenderToolAllowed", "blenderObjectNameOk",
        "blenderOutputNameOk", "blenderEngineAllowed", "blenderViewportSizeClamp",
        "blenderRenderDimClamp", "blenderSamplesClamp"},
    "apps/sentry/app.ail": {
        "sentryActionAllowed", "sentryToolAllowed", "sentrySlugOk",
        "sentryIssueLimitClamp", "sentryQueryLenOk", "sentryLevelAllowed"},
    "apps/browser/app.ail": {
        "browserActionAllowed", "browserToolAllowed", "browserUrlSchemeOk",
        "browserViewportWClamp", "browserViewportHClamp"},
    "apps/email/app.ail": {
        "emailActionAllowed", "emailToolAllowed", "emailQuerySafe",
        "emailTopClamp"},
    "apps/gcs/app.ail": {
        "gcsActionAllowed", "gcsToolAllowed", "gcsBucketOk",
        "gcsObjectPathOk", "gcsPageSizeClamp"},
    "apps/docs/app.ail": {
        "docsActionAllowed", "docsToolAllowed", "docsQueryOk",
        "docsLanguageAllowed", "docsLimitClamp", "docsTextHitOk", "docsLoneObjectIsDoc"},
    "apps/github/app.ail": {
        "ghActionAllowed", "ghToolAllowed", "ghSlugOk",
        "ghStateAllowed", "ghLimitClamp"},
    "design_docs/sketches/filesstudio.ail": {
        "formatMode", "exportTargetOk", "exportNeedsDocparse", "defaultExportExt",
        "contentSizeOk", "runRefShapeOk", "chainDepthOk", "filesActionOk",
        "appRunScopeValid", "appRunScopeAllowsApp", "appRunListLimitOk",
        "appRunReadMaxCharsOk", "appRunReadModeAllowed"},
    "design_docs/sketches/policylaw.ail": {
        "graderCheckRefusal", "graderCwd", "graderTimeout", "graderClass", "presetPinFits",
        "presetPinUsesLong", "upgradeAdmitRefusal", "finishCheckRefusal", "launchModeOf",
        "launchWallSeconds", "outcomeClass", "outcomeCategory", "entriesFrom", "entriesTo",
        "intentRefusal", "effectIntentRefusal"},
    "design_docs/sketches/decisionpacket.ail": {
        "policyCode", "scheduleWellFormed", "mintable", "mintedScheduleWellFormed",
        "producerFieldsOk", "sameRef", "packetRefusal", "samePair", "lifecycleOk"},
    # Session narrow attenuation & budget conservation law (w-ple M3): mirrored in
    # host/approval/narrow.go, bound by host/approval/narrow_test.go.
    "design_docs/sketches/narrow.ail": {
        "narrowExpiryAllowed", "narrowProfileMatches", "narrowScopeAttenuated",
        "narrowPackageDirsDisjoint", "narrowBudgetConserved",
        "narrowParentRemainingAfterDebit", "narrowReclaimUnused",
        "narrowParentAfterReclaim"},
    # The software-engineering transitions (queue row 134 M5): each self-contained module
    # carries the contracted path predicate, its own L-ARGS key law and the convention-v2
    # input-key law. Outside world/, so excluded from the total below: gated by name
    # without moving the S8 floor.
    # Row 190: ailang-read's range-value law.
    "packages/se-tools/se_tools/read.ail":            SE_CORE | {"lineArgOk", "limitLinesOk", "maxCharsOk"},
    "packages/se-tools/se_tools/write.ail":           SE_CORE,
    # Row 191a: ailang-delete, the Workspace.Delete tool.
    "packages/se-tools/se_tools/delete.ail":          SE_CORE,
    "packages/se-tools/se_tools/edit.ail":            SE_CORE,
    "packages/se-tools/se_tools/check.ail":           SE_CORE,
    "packages/se-tools/se_tools/verify.ail":          SE_CORE | {"timeoutSOk"},
    "packages/se-tools/se_tools/status.ail":          SE_CORE | {"recentLimitOk", "declaredOutputsCountOk"},
    "packages/se-tools/se_tools/run.ail":             SE_CORE | {"capAllowed", "runEffect", "stdinBytesOk",
                                                                 "argvCountOk", "argBytesOk"},
    "packages/se-tools/se_tools/examples_search.ail": SE_CORE,
    # Row 140: workspace-exec's command-id law and args bounds.
    "packages/se-tools/se_tools/exec.ail":            SE_CORE | {"commandIdByteOk", "commandIdOk", "argOk",
                                                                 "argsOk"},
    "packages/se-tools/se_tools/exec_start.ail": SE_CORE | {"commandIdByteOk", "commandIdOk", "argOk", "argsOk"},
    "packages/se-tools/se_tools/exec_collect.ail": SE_CORE | {"runIdByteOk", "runIdLengthOk", "waitMsOk"},
    "packages/se-tools/se_tools/builtins_search.ail": SE_CORE | {"entryMatches", "isEffectTag", "untag",
                                                                 "isHeader", "isTruncated"},
    "packages/se-tools/se_tools/cli.ail":             SE_CORE | {"cliOpAllowed", "writeFlag"},
    # Row 228: native workspace discovery tools.
    "packages/se-tools/se_tools/list.ail":            SE_CORE | {"depthOk", "maxEntriesOk"},
    "packages/se-tools/se_tools/search.ail":          SE_CORE | {"maxResultsOk", "patternLenOk"},
    "packages/se-tools/se_tools/workspace_diff.ail": {"noDotDotSegment", "pathOk", "argKeyAllowed", "baseShaShapeOk", "changeCountOk", "maxCharsOk", "inputKeyAllowed"},
    "packages/se-tools/se_tools/episode_status.ail": {"budgetLeft", "grantLive", "secondsLeft", "argKeyAllowed", "inputKeyAllowed"},
    "packages/se-tools/se_tools/skill_list.ail":      SE_CORE | {"nameOk", "frontmatterOk", "grantsClaimFree", "descriptionBytesOk", "contentBytesOk", "catalogCountOk"},
    "packages/se-tools/se_tools/skill_read.ail":      SE_CORE | {"nameOk", "frontmatterOk", "grantsClaimFree", "descriptionBytesOk", "contentBytesOk", "maxCharsOk"},
}
try:
    with open(sys.argv[2]) as fh:
        d = json.load(fh)
except Exception as e:
    sys.stderr.write("✗ %s: could not parse ai-check JSON (%s)\n" % (mod, e)); sys.exit(1)

check = d.get("check", {})
verify = d.get("verify", {})
if check.get("passed") is not True:
    sys.stderr.write("✗ %s: check.passed != true\n" % mod); sys.exit(1)
if verify.get("errors", 0) > 0:
    sys.stderr.write("✗ %s: verify.errors == %s (Z3 encoding error, silent under exit codes V10)\n"
                     % (mod, verify.get("errors"))); sys.exit(1)
if verify.get("counterexample", 0) > 0:
    sys.stderr.write("✗ %s: verify.counterexample == %s\n" % (mod, verify.get("counterexample"))); sys.exit(1)

# Required identities (world/ modules, the effectplan sketch and the se-tools modules; other
# sketches carry empty sets).
required = REQUIRED_VERIFIED.get(mod, set())
by_fn = {r.get("function"): r.get("status") for r in verify.get("results", [])}
for fn in sorted(required):
    st = by_fn.get(fn)
    if st is None:
        sys.stderr.write("✗ %s: required identity (%s, %s) MISSING from verify.results[] "
                         "(vanished silently, V20)\n" % (mod, mod.split('/')[-1].replace('.ail',''), fn)); sys.exit(1)
    if st != "verified":
        sys.stderr.write("✗ %s: required identity (%s) status is '%s', expected 'verified'\n"
                         % (mod, fn, st)); sys.exit(1)

# Print the count of VERIFIED results (used for the world/-scoped secondary total).
print(sum(1 for r in verify.get("results", []) if r.get("status") == "verified"))
PY
  ) || exit 1
  case "$mod" in
    world/*) total_verified=$((total_verified + mod_verified));;
  esac
done

if [ "$checked" -eq 0 ]; then
  echo "✗ no .ail modules found — the gate would be vacuous; failing loudly" >&2
  exit 1
fi

EXACT_TOTAL_VERIFIED=16
if [ "$total_verified" -ne "$EXACT_TOTAL_VERIFIED" ]; then
  echo "✗ expected exactly $EXACT_TOTAL_VERIFIED proven world/ contracts, got $total_verified" >&2
  exit 1
fi
echo "   ✓ $total_verified/$EXACT_TOTAL_VERIFIED required world/ identities verified across $checked module(s)"

# ── Leg 2c — the execargs sketch's named inline tests (queue row 140 M1) ──────
# host/broker/execargs_drift_test.go checks the sketch's EXPECTED values against the Go mirror;
# this leg runs the sketch's own AILANG bodies against them, so the tests-only list-level law
# (matchArgs, flagClassOf, intValueParses, enumHas) is executed by the pinned binary too. Its exact
# name set is asserted as in Leg 2b. Run from design_docs/, the sketch sweep's base.
# It runs straight after Leg 1, before Legs 2/2b: the legs are independent and a passing gate runs
# them all, but host/verifygate's load-bearing arm for this leg (a changed sketch expectation) then
# stops here instead of paying for Legs 2 and 2b first (row 140 M1 CI budget, 2026-10-06).
echo "── Leg 2c: execargs sketch named inline tests"
( cd design_docs && run_bounded "$GATE_TEST_TIMEOUT_S" "$tmp_test_json" "$AILANG_BIN" test --format json sketches/execargs.ail )
rc=$?
if [ "$rc" -eq 124 ]; then
  echo "✗ ailang test TIMEOUT on sketches/execargs.ail (>${GATE_TEST_TIMEOUT_S}s)" >&2
  [ -s "$tmp_test_json.err" ] && { echo "   stderr tail:" >&2; tail -5 "$tmp_test_json.err" >&2; }
  exit 1
fi
# other exit codes advisory — the JSON parse below is authoritative
python3 - "$tmp_test_json" <<'PY' || exit 1
import json, sys
EXECARGS_TESTS = {  # function -> number of named inline tests
    "noDotDotSegment": 6, "pathOk": 7, "flagNameOf": 4, "flagValueOf": 4, "flagRuleMatches": 5,
    "consumesNext": 4, "digitByteOk": 6, "intValueOk": 4, "regexValueOk": 6, "flagValueOk": 10,
    "pkgpatternOk": 11, "testfileOk": 6, "positionalOk": 7, "dashDashOk": 3, "argCountOk": 4,
    "intValueParses": 9, "enumHas": 6, "flagClassOf": 5, "matchArgs": 31,
}
required = {"%s_test_%d" % (f, i) for f, n in EXECARGS_TESTS.items() for i in range(1, n + 1)}
raw = open(sys.argv[1], "rb").read().decode("utf-8", "replace")
i = raw.find("{")
if i < 0:
    sys.stderr.write("✗ execargs sketch test leg: no JSON object in output\n"); sys.exit(1)
try:
    d = json.loads(raw[i:])
except Exception as e:
    sys.stderr.write("✗ execargs sketch test leg: could not parse test JSON (%s)\n" % e); sys.exit(1)
tests = d.get("tests", [])
by_name = {t.get("name"): t.get("status") for t in tests}
bad = ["%s=%s" % (n, "MISSING" if by_name.get(n) is None else by_name.get(n))
       for n in sorted(required) if by_name.get(n) != "pass"]
if bad:
    sys.stderr.write("✗ execargs sketch test leg: required named tests missing/failing: %s\n" % ", ".join(bad)); sys.exit(1)
if d.get("failed_tests", 0):
    sys.stderr.write("✗ execargs sketch test leg: failed_tests == %s\n" % d.get("failed_tests")); sys.exit(1)
if len(tests) != len(required):
    sys.stderr.write("✗ execargs sketch test leg: expected exactly %d named tests[], got %d\n"
                     % (len(required), len(tests))); sys.exit(1)
print("   ✓ all %d execargs sketch named tests pass" % len(required))
PY

# ── Leg 2d — the app manifest sketch's named inline tests (queue row 274 M1) ─────────────
# host/appmanifest/drift_test.go checks the sketch's EXPECTED values against the Go mirror; this
# leg runs the sketch's own AILANG bodies against the same rows with the pinned binary, so a law
# whose body and ensures moved together (still verified, still mirrored) but now disagrees with
# its rows is caught. Exact name set, as in Leg 2c. Run from design_docs/, the sketch base.
echo "── Leg 2d: app manifest sketch named inline tests"
( cd design_docs && run_bounded "$GATE_TEST_TIMEOUT_S" "$tmp_test_json" "$AILANG_BIN" test --format json sketches/appmanifest.ail )
rc=$?
if [ "$rc" -eq 124 ]; then
  echo "✗ ailang test TIMEOUT on sketches/appmanifest.ail (>${GATE_TEST_TIMEOUT_S}s)" >&2
  [ -s "$tmp_test_json.err" ] && { echo "   stderr tail:" >&2; tail -5 "$tmp_test_json.err" >&2; }
  exit 1
fi
# other exit codes advisory — the JSON parse below is authoritative
python3 - "$tmp_test_json" <<'PY' || exit 1
import json, sys
APPMANIFEST_TESTS = {  # function -> number of named inline tests
    "schemaOk": 4, "nameLenOk": 4, "nameByteOk": 9, "nameReserved": 3, "titleLenOk": 4,
    "summaryLenOk": 4, "agentOk": 7, "modeOk": 4, "deadlineOk": 4, "ttlOk": 4,
    "effectAllowed": 16, "scopeOk": 4, "budgetOk": 5, "grantNarrows": 4, "grantCountOk": 4,
    "listCountOk": 4, "checkNameLenOk": 4, "checkTimeoutOk": 5, "outputKindOk": 3,
    "noDotDotSegment": 6, "outputGlobOk": 8, "viewOk": 10, "viewCountOk": 4,
}
required = {"%s_test_%d" % (f, i) for f, n in APPMANIFEST_TESTS.items() for i in range(1, n + 1)}
raw = open(sys.argv[1], "rb").read().decode("utf-8", "replace")
i = raw.find("{")
if i < 0:
    sys.stderr.write("✗ app manifest sketch test leg: no JSON object in output\n"); sys.exit(1)
try:
    d = json.loads(raw[i:])
except Exception as e:
    sys.stderr.write("✗ app manifest sketch test leg: could not parse test JSON (%s)\n" % e); sys.exit(1)
tests = d.get("tests", [])
by_name = {t.get("name"): t.get("status") for t in tests}
bad = ["%s=%s" % (n, "MISSING" if by_name.get(n) is None else by_name.get(n))
       for n in sorted(required) if by_name.get(n) != "pass"]
if bad:
    sys.stderr.write("✗ app manifest sketch test leg: required named tests missing/failing: %s\n" % ", ".join(bad)); sys.exit(1)
if d.get("failed_tests", 0):
    sys.stderr.write("✗ app manifest sketch test leg: failed_tests == %s\n" % d.get("failed_tests")); sys.exit(1)
if len(tests) != len(required):
    sys.stderr.write("✗ app manifest sketch test leg: expected exactly %d named tests[], got %d\n"
                     % (len(required), len(tests))); sys.exit(1)
print("   ✓ all %d app manifest sketch named tests pass" % len(required))
PY

# ── Leg 2e — the app registry sketch's named inline tests (queue row 274 M1b) ─────────────
# host/appregistry/drift_test.go checks the sketch's EXPECTED values against the Go mirror; this
# leg runs the sketch's own AILANG bodies against the same rows with the pinned binary, so a law
# whose body and ensures moved together (still verified, still mirrored) but now disagrees with
# its rows is caught. Exact name set, as in Leg 2c. Run from design_docs/, the sketch base.
echo "── Leg 2e: app registry sketch named inline tests"
( cd design_docs && run_bounded "$GATE_TEST_TIMEOUT_S" "$tmp_test_json" "$AILANG_BIN" test --format json sketches/appregistry.ail )
rc=$?
if [ "$rc" -eq 124 ]; then
  echo "✗ ailang test TIMEOUT on sketches/appregistry.ail (>${GATE_TEST_TIMEOUT_S}s)" >&2
  [ -s "$tmp_test_json.err" ] && { echo "   stderr tail:" >&2; tail -5 "$tmp_test_json.err" >&2; }
  exit 1
fi
# other exit codes advisory — the JSON parse below is authoritative
python3 - "$tmp_test_json" <<'PY' || exit 1
import json, sys
APPREGISTRY_TESTS = {  # function -> number of named inline tests
    "revisionParentOk": 6, "nextRevisionOk": 5, "nextVersion": 3, "versionOk": 4,
    "publishChanges": 2, "retireOk": 2, "appCountOk": 4, "transitionCountOk": 4,
    "manifestPinned": 3, "listingState": 5, "launchable": 4,
}
required = {"%s_test_%d" % (f, i) for f, n in APPREGISTRY_TESTS.items() for i in range(1, n + 1)}
raw = open(sys.argv[1], "rb").read().decode("utf-8", "replace")
i = raw.find("{")
if i < 0:
    sys.stderr.write("✗ app registry sketch test leg: no JSON object in output\n"); sys.exit(1)
try:
    d = json.loads(raw[i:])
except Exception as e:
    sys.stderr.write("✗ app registry sketch test leg: could not parse test JSON (%s)\n" % e); sys.exit(1)
tests = d.get("tests", [])
by_name = {t.get("name"): t.get("status") for t in tests}
bad = ["%s=%s" % (n, "MISSING" if by_name.get(n) is None else by_name.get(n))
       for n in sorted(required) if by_name.get(n) != "pass"]
if bad:
    sys.stderr.write("✗ app registry sketch test leg: required named tests missing/failing: %s\n" % ", ".join(bad)); sys.exit(1)
if d.get("failed_tests", 0):
    sys.stderr.write("✗ app registry sketch test leg: failed_tests == %s\n" % d.get("failed_tests")); sys.exit(1)
if len(tests) != len(required):
    sys.stderr.write("✗ app registry sketch test leg: expected exactly %d named tests[], got %d\n"
                     % (len(required), len(tests))); sys.exit(1)
print("   ✓ all %d app registry sketch named tests pass" % len(required))
PY

# ── Leg 2f — the operator-action lifecycle sketch's named inline tests (queue row 275 S3) ──
# host/store/operatoraction_drift_test.go checks the store's SQL against the sketch's TRUE rows;
# this leg runs the sketch's own AILANG bodies against every row with the pinned binary, so a law
# body that disagrees with its rows (including countAllowed, which makes the rows exhaustive) is
# caught. Exact name set, as in Leg 2c. Run from design_docs/, the sketch base.
echo "── Leg 2f: operator action sketch named inline tests"
( cd design_docs && run_bounded "$GATE_TEST_TIMEOUT_S" "$tmp_test_json" "$AILANG_BIN" test --format json sketches/operatoraction.ail )
rc=$?
if [ "$rc" -eq 124 ]; then
  echo "✗ ailang test TIMEOUT on sketches/operatoraction.ail (>${GATE_TEST_TIMEOUT_S}s)" >&2
  [ -s "$tmp_test_json.err" ] && { echo "   stderr tail:" >&2; tail -5 "$tmp_test_json.err" >&2; }
  exit 1
fi
# other exit codes advisory — the JSON parse below is authoritative
python3 - "$tmp_test_json" <<'PY' || exit 1
import json, sys
OPERATORACTION_TESTS = {  # function -> number of named inline tests
    "isKind": 4, "isState": 12, "isInitial": 3, "isTerminal": 10, "isOwned": 10,
    "isApproved": 10, "isExpirable": 7, "expiresLazily": 6, "allowed": 35, "refusal": 11,
    "countAllowed": 3,
    # row 275 follow-up B: the operator derivations
    "runnerAvailable": 11, "launchProcessStatus": 7, "startReviewFound": 6, "finishReviewFound": 7,
    "finishPushLine": 10, "finishRemoteLine": 9, "finishPRNumber": 12, "mintResolution": 3, "startActionShape": 2,
    "finishActionShape": 2,
}
required = {"%s_test_%d" % (f, i) for f, n in OPERATORACTION_TESTS.items() for i in range(1, n + 1)}
raw = open(sys.argv[1], "rb").read().decode("utf-8", "replace")
i = raw.find("{")
if i < 0:
    sys.stderr.write("✗ operator action sketch test leg: no JSON object in output\n"); sys.exit(1)
try:
    d = json.loads(raw[i:])
except Exception as e:
    sys.stderr.write("✗ operator action sketch test leg: could not parse test JSON (%s)\n" % e); sys.exit(1)
tests = d.get("tests", [])
by_name = {t.get("name"): t.get("status") for t in tests}
bad = ["%s=%s" % (n, "MISSING" if by_name.get(n) is None else by_name.get(n))
       for n in sorted(required) if by_name.get(n) != "pass"]
if bad:
    sys.stderr.write("✗ operator action sketch test leg: required named tests missing/failing: %s\n" % ", ".join(bad)); sys.exit(1)
if d.get("failed_tests", 0):
    sys.stderr.write("✗ operator action sketch test leg: failed_tests == %s\n" % d.get("failed_tests")); sys.exit(1)
if len(tests) != len(required):
    sys.stderr.write("✗ operator action sketch test leg: expected exactly %d named tests[], got %d\n"
                     % (len(required), len(tests))); sys.exit(1)
print("   ✓ all %d operator action sketch named tests pass" % len(required))
PY

# ── Leg 2g — the approval-law sketch's named inline tests (queue row 275 S4) ──
# The drift tests in host/broker and host/approval replay these rows through the Go; this leg runs
# the sketch's own AILANG bodies against every row with the pinned binary, so a law body that
# disagrees with its rows is caught. Exact name set, as in Leg 2c. Run from design_docs/.
echo "── Leg 2g: approval law sketch named inline tests"
( cd design_docs && run_bounded "$GATE_TEST_TIMEOUT_S" "$tmp_test_json" "$AILANG_BIN" test --format json sketches/approvallaw.ail )
rc=$?
if [ "$rc" -eq 124 ]; then
  echo "✗ ailang test TIMEOUT on sketches/approvallaw.ail (>${GATE_TEST_TIMEOUT_S}s)" >&2
  [ -s "$tmp_test_json.err" ] && { echo "   stderr tail:" >&2; tail -5 "$tmp_test_json.err" >&2; }
  exit 1
fi
# other exit codes advisory — the JSON parse below is authoritative
python3 - "$tmp_test_json" <<'PY' || exit 1
import json, sys
APPROVALLAW_TESTS = {  # function -> number of named inline tests
    "decisionWindowMax": 4, "subjectStep": 12, "decisionStep": 10, "finishConfirmRefusal": 8,
    "publishOutcome": 6, "admitVerdict": 6, "mintMismatch": 13, "allowanceDrawRefusal": 20,
    "operatorActionRefusal": 21, "mintRequestRefusal": 20, "verbRequestRefusal": 14,
    "publishScopeRefusal": 10,
    # row 275 follow-up A: the trust laws
    "revokeRefusal": 6, "enrolRefusal": 12, "approverNameOk": 13, "originHostOk": 10,
    "ceremonyOrigin": 21, "publishReconcilable": 4, "pendingPublishes": 5, "operationIdOk": 7,
}
required = {"%s_test_%d" % (f, i) for f, n in APPROVALLAW_TESTS.items() for i in range(1, n + 1)}
raw = open(sys.argv[1], "rb").read().decode("utf-8", "replace")
i = raw.find("{")
if i < 0:
    sys.stderr.write("✗ approval law sketch test leg: no JSON object in output\n"); sys.exit(1)
try:
    d = json.loads(raw[i:])
except Exception as e:
    sys.stderr.write("✗ approval law sketch test leg: could not parse test JSON (%s)\n" % e); sys.exit(1)
tests = d.get("tests", [])
by_name = {t.get("name"): t.get("status") for t in tests}
bad = ["%s=%s" % (n, "MISSING" if by_name.get(n) is None else by_name.get(n))
       for n in sorted(required) if by_name.get(n) != "pass"]
if bad:
    sys.stderr.write("✗ approval law sketch test leg: required named tests missing/failing: %s\n" % ", ".join(bad)); sys.exit(1)
if d.get("failed_tests", 0):
    sys.stderr.write("✗ approval law sketch test leg: failed_tests == %s\n" % d.get("failed_tests")); sys.exit(1)
if len(tests) != len(required):
    sys.stderr.write("✗ approval law sketch test leg: expected exactly %d named tests[], got %d\n"
                     % (len(required), len(tests))); sys.exit(1)
print("   ✓ all %d approval law sketch named tests pass" % len(required))
PY

# ── Leg 2h — the policy-law sketch's named inline tests (queue row 275 S5) ──
# The drift tests in cmd/ailang-worldd and host/store replay these rows through the Go; this leg
# runs the sketch's own AILANG bodies against every row with the pinned binary. Exact name set,
# as in Leg 2c. Run from design_docs/.
echo "── Leg 2h: policy law sketch named inline tests"
( cd design_docs && run_bounded "$GATE_TEST_TIMEOUT_S" "$tmp_test_json" "$AILANG_BIN" test --format json sketches/policylaw.ail )
rc=$?
if [ "$rc" -eq 124 ]; then
  echo "✗ ailang test TIMEOUT on sketches/policylaw.ail (>${GATE_TEST_TIMEOUT_S}s)" >&2
  [ -s "$tmp_test_json.err" ] && { echo "   stderr tail:" >&2; tail -5 "$tmp_test_json.err" >&2; }
  exit 1
fi
# other exit codes advisory — the JSON parse below is authoritative
python3 - "$tmp_test_json" <<'PY' || exit 1
import json, sys
POLICYLAW_TESTS = {  # function -> number of named inline tests
    "graderCheckRefusal": 9, "graderName": 5, "graderCwd": 3, "graderTimeout": 3, "graderClass": 2,
    "presetPinFits": 12, "presetPinUsesLong": 7, "upgradeAdmitRefusal": 7, "finishCheckRefusal": 12, "launchModeOf": 6, "launchWallSeconds": 5,
    "sessionGrantsText": 7, "outcomeClass": 2, "outcomeCategory": 2, "entriesFrom": 3,
    "entriesTo": 4, "outcomeRule": 3, "intentRefusal": 10, "effectIntentRefusal": 8,
    "effectInvocationShape": 12,
}
required = {"%s_test_%d" % (f, i) for f, n in POLICYLAW_TESTS.items() for i in range(1, n + 1)}
raw = open(sys.argv[1], "rb").read().decode("utf-8", "replace")
i = raw.find("{")
if i < 0:
    sys.stderr.write("✗ policy law sketch test leg: no JSON object in output\n"); sys.exit(1)
try:
    d = json.loads(raw[i:])
except Exception as e:
    sys.stderr.write("✗ policy law sketch test leg: could not parse test JSON (%s)\n" % e); sys.exit(1)
tests = d.get("tests", [])
by_name = {t.get("name"): t.get("status") for t in tests}
bad = ["%s=%s" % (n, "MISSING" if by_name.get(n) is None else by_name.get(n))
       for n in sorted(required) if by_name.get(n) != "pass"]
if bad:
    sys.stderr.write("✗ policy law sketch test leg: required named tests missing/failing: %s\n" % ", ".join(bad)); sys.exit(1)
if d.get("failed_tests", 0):
    sys.stderr.write("✗ policy law sketch test leg: failed_tests == %s\n" % d.get("failed_tests")); sys.exit(1)
if len(tests) != len(required):
    sys.stderr.write("✗ policy law sketch test leg: expected exactly %d named tests[], got %d\n"
                     % (len(required), len(tests))); sys.exit(1)
print("   ✓ all %d policy law sketch named tests pass" % len(required))
PY

# ── Leg 2i — the messages authority sketch's named inline tests ──────────────
echo "── Leg 2i: messages authority sketch named inline tests"
( cd design_docs && run_bounded "$GATE_TEST_TIMEOUT_S" "$tmp_test_json" "$AILANG_BIN" test --format json sketches/messagesauthority.ail )
if [ "$?" -eq 124 ]; then
  echo "✗ ailang test TIMEOUT on sketches/messagesauthority.ail (>${GATE_TEST_TIMEOUT_S}s)" >&2
  [ -s "$tmp_test_json.err" ] && { echo "   stderr tail:" >&2; tail -5 "$tmp_test_json.err" >&2; }
  exit 1
fi
python3 - "$tmp_test_json" <<'PY' || exit 1
import json, sys

rows = {"toolClass": 7, "modeAdmitted": 6, "draftArgAllowed": 9,
        "draftSizeOk": 5, "correlationOk": 8, "senderStamp": 2,
        "inboxNameOk": 13, "inboxGranted": 7, "messageInInbox": 7,
        "readArgAllowed": 6, "listLimit": 5, "messagesStoreOk": 25,
        "storeSettingOk": 6, "messagesRefusal": 15}
required = {f"{law}_test_{i}" for law, count in rows.items() for i in range(1, count + 1)}
raw = open(sys.argv[1], encoding="utf-8").read()
try:
    result = json.loads(raw[raw.index("{"):])
except ValueError as e:
    sys.exit(f"✗ messages authority sketch test leg: could not parse test JSON ({e})")
tests = result.get("tests", [])
passed = {test["name"] for test in tests if test["status"] == "pass"}
unexpected = {test["name"] for test in tests} - required
if passed != required or unexpected or len(tests) != len(required) or result.get("failed_tests") != 0:
    sys.exit(f"✗ messages authority sketch test leg: {len(tests)}/{len(required)} named tests, "
             f"missing/failing {sorted(required - passed)}, unexpected {sorted(unexpected)}, "
             f"failed_tests={result.get('failed_tests')}")
print(f"   ✓ all {len(required)} messages authority sketch named tests pass")
PY

# ── Leg 2j — the onboarding sketch's named inline tests (row 269 Phase 2a S1, S2a, S2b) ─
echo "── Leg 2j: onboarding sketch named inline tests"
( cd design_docs && run_bounded "$GATE_TEST_TIMEOUT_S" "$tmp_test_json" "$AILANG_BIN" test --format json sketches/onboarding.ail )
if [ "$?" -eq 124 ]; then
  echo "✗ ailang test TIMEOUT on sketches/onboarding.ail (>${GATE_TEST_TIMEOUT_S}s)" >&2
  [ -s "$tmp_test_json.err" ] && { echo "   stderr tail:" >&2; tail -5 "$tmp_test_json.err" >&2; }
  exit 1
fi
python3 - "$tmp_test_json" <<'PY' || exit 1
import json, sys

rows = {"previewSizeOk": 5, "goPreviewRefusal": 20, "onboardingActionRefusal": 41, "onboardingTransitionAllowed": 100, "onboardingQueueDecision": 8, "onboardingExpired": 12, "longGrantMissing": 4, "toolPathFinding": 9, "onboardingInstallRefusal": 7, "onboardingReceiptMatches": 6, "onboardingPathRefusal": 14, "onboardingRunnerAdmits": 12}
required = {f"{law}_test_{i}" for law, count in rows.items() for i in range(1, count + 1)}
raw = open(sys.argv[1], encoding="utf-8").read()
try:
    result = json.loads(raw[raw.index("{"):])
except ValueError as e:
    sys.exit(f"✗ onboarding sketch test leg: could not parse test JSON ({e})")
tests = result.get("tests", [])
passed = {test["name"] for test in tests if test["status"] == "pass"}
unexpected = {test["name"] for test in tests} - required
if passed != required or unexpected or len(tests) != len(required) or result.get("failed_tests") != 0:
    sys.exit(f"✗ onboarding sketch test leg: {len(tests)}/{len(required)} named tests, "
             f"missing/failing {sorted(required - passed)}, unexpected {sorted(unexpected)}, "
             f"failed_tests={result.get('failed_tests')}")
print(f"   ✓ all {len(required)} onboarding sketch named tests pass")
PY

# ── Leg 2k — the schedule block sketch's named inline tests ─
echo "── Leg 2k: scheduleblock sketch named inline tests"
( cd design_docs && run_bounded "$GATE_TEST_TIMEOUT_S" "$tmp_test_json" "$AILANG_BIN" test --format json sketches/scheduleblock.ail )
if [ "$?" -eq 124 ]; then
  echo "✗ ailang test TIMEOUT on sketches/scheduleblock.ail (>${GATE_TEST_TIMEOUT_S}s)" >&2
  [ -s "$tmp_test_json.err" ] && { echo "   stderr tail:" >&2; tail -5 "$tmp_test_json.err" >&2; }
  exit 1
fi
python3 - "$tmp_test_json" <<'PY' || exit 1
import json, sys

rows = {"scheduleOverdue": 5, "blockChanged": 5, "agentLaunchAdmitted": 12}
required = {f"{law}_test_{i}" for law, count in rows.items() for i in range(1, count + 1)}
raw = open(sys.argv[1], encoding="utf-8").read()
try:
    result = json.loads(raw[raw.index("{"):])
except ValueError as e:
    sys.exit(f"✗ scheduleblock sketch test leg: could not parse test JSON ({e})")
tests = result.get("tests", [])
passed = {test["name"] for test in tests if test["status"] == "pass"}
unexpected = {test["name"] for test in tests} - required
if passed != required or unexpected or len(tests) != len(required) or result.get("failed_tests") != 0:
    sys.exit(f"✗ scheduleblock sketch test leg: {len(tests)}/{len(required)} named tests, "
             f"missing/failing {sorted(required - passed)}, unexpected {sorted(unexpected)}, "
             f"failed_tests={result.get('failed_tests')}")
print(f"   ✓ all {len(required)} scheduleblock sketch named tests pass")
PY

# ── Leg 2l — the schedule outcome sketch's named inline tests ─
echo "── Leg 2l: scheduleoutcome sketch named inline tests"
( cd design_docs && run_bounded "$GATE_TEST_TIMEOUT_S" "$tmp_test_json" "$AILANG_BIN" test --format json sketches/scheduleoutcome.ail )
if [ "$?" -eq 124 ]; then
  echo "✗ ailang test TIMEOUT on sketches/scheduleoutcome.ail (>${GATE_TEST_TIMEOUT_S}s)" >&2
  [ -s "$tmp_test_json.err" ] && { echo "   stderr tail:" >&2; tail -5 "$tmp_test_json.err" >&2; }
  exit 1
fi
python3 - "$tmp_test_json" <<'PY' || exit 1
import json, sys

rows = {
    "episodeOutcome": 6,
    "deliveryAutoMergeAllowed": 5,
    "episodeStartCount": 6,
    "episodeEndsEarly": 8,
    "allowedPathsDigestChanged": 5,
    "downgradedPRRecheckAllowed": 8,
    "downgradedPRPromotionAction": 8,
    "localLaunchBurstAdmitted": 6,
    "catchupOrderBefore": 8,
    "launchFailureTripsBreaker": 8,
}
required = {f"{law}_test_{i}" for law, count in rows.items() for i in range(1, count + 1)}
raw = open(sys.argv[1], encoding="utf-8").read()
try:
    result = json.loads(raw[raw.index("{"):])
except ValueError as e:
    sys.exit(f"✗ scheduleoutcome sketch test leg: could not parse test JSON ({e})")
tests = result.get("tests", [])
passed = {test["name"] for test in tests if test["status"] == "pass"}
unexpected = {test["name"] for test in tests} - required
if passed != required or unexpected or len(tests) != len(required) or result.get("failed_tests") != 0:
    sys.exit(f"✗ scheduleoutcome sketch test leg: {len(tests)}/{len(required)} named tests, "
             f"missing/failing {sorted(required - passed)}, unexpected {sorted(unexpected)}, "
             f"failed_tests={result.get('failed_tests')}")
print(f"   ✓ all {len(required)} scheduleoutcome sketch named tests pass")
PY

# ── Leg 2m — the files studio sketch's named inline tests ─
echo "── Leg 2m: filesstudio sketch named inline tests"
( cd design_docs && run_bounded "$GATE_TEST_TIMEOUT_S" "$tmp_test_json" "$AILANG_BIN" test --format json sketches/filesstudio.ail )
if [ "$?" -eq 124 ]; then
  echo "✗ ailang test TIMEOUT on sketches/filesstudio.ail (>${GATE_TEST_TIMEOUT_S}s)" >&2
  [ -s "$tmp_test_json.err" ] && { echo "   stderr tail:" >&2; tail -5 "$tmp_test_json.err" >&2; }
  exit 1
fi
python3 - "$tmp_test_json" <<'PY' || exit 1
import json, sys

rows = {"formatMode": 42, "exportTargetOk": 16, "exportNeedsDocparse": 15,
        "defaultExportExt": 13, "contentSizeOk": 5, "runRefShapeOk": 8,
        "chainDepthOk": 5, "filesActionOk": 8,
        "appRunScopeValid": 12, "appRunScopeAllowsApp": 8,
        "appRunListLimitOk": 6, "appRunReadMaxCharsOk": 6,
        "appRunReadModeAllowed": 6}
required = {f"{law}_test_{i}" for law, count in rows.items() for i in range(1, count + 1)}
raw = open(sys.argv[1], encoding="utf-8").read()
try:
    result = json.loads(raw[raw.index("{"):])
except ValueError as e:
    sys.exit(f"✗ filesstudio sketch test leg: could not parse test JSON ({e})")
tests = result.get("tests", [])
passed = {test["name"] for test in tests if test["status"] == "pass"}
unexpected = {test["name"] for test in tests} - required
if passed != required or unexpected or len(tests) != len(required) or result.get("failed_tests") != 0:
    sys.exit(f"✗ filesstudio sketch test leg: {len(tests)}/{len(required)} named tests, "
             f"missing/failing {sorted(required - passed)}, unexpected {sorted(unexpected)}, "
             f"failed_tests={result.get('failed_tests')}")
print(f"   ✓ all {len(required)} filesstudio sketch named tests pass")
PY

# ── Leg 2n — the app evolution sketch's named inline tests ─
echo "── Leg 2n: appevolution sketch named inline tests"
( cd design_docs && run_bounded "$GATE_TEST_TIMEOUT_S" "$tmp_test_json" "$AILANG_BIN" test --format json sketches/appevolution.ail )
if [ "$?" -eq 124 ]; then
  echo "✗ ailang test TIMEOUT on sketches/appevolution.ail (>${GATE_TEST_TIMEOUT_S}s)" >&2
  [ -s "$tmp_test_json.err" ] && { echo "   stderr tail:" >&2; tail -5 "$tmp_test_json.err" >&2; }
  exit 1
fi
python3 - "$tmp_test_json" <<'PY' || exit 1
import json, sys

rows = {"evolutionBuiltinApp": 7, "evolutionStatusOk": 7, "evolutionTransitionOk": 11,
        "evolutionNoteSizeOk": 5, "evolutionContextSizeOk": 5, "evolutionCommitLimit": 6,
        "evolutionIdLenOk": 4}
required = {f"{law}_test_{i}" for law, count in rows.items() for i in range(1, count + 1)}
raw = open(sys.argv[1], encoding="utf-8").read()
try:
    result = json.loads(raw[raw.index("{"):])
except ValueError as e:
    sys.exit(f"✗ appevolution sketch test leg: could not parse test JSON ({e})")
tests = result.get("tests", [])
passed = {test["name"] for test in tests if test["status"] == "pass"}
unexpected = {test["name"] for test in tests} - required
if passed != required or unexpected or len(tests) != len(required) or result.get("failed_tests") != 0:
    sys.exit(f"✗ appevolution sketch test leg: {len(tests)}/{len(required)} named tests, "
             f"missing/failing {sorted(required - passed)}, unexpected {sorted(unexpected)}, "
             f"failed_tests={result.get('failed_tests')}")
print(f"   ✓ all {len(required)} appevolution sketch named tests pass")
PY

# ── Leg 2o — the live-executed assistant action policy's named inline tests ─
echo "── Leg 2o: assistantail/policy named inline tests"
( cd host && run_bounded "$GATE_TEST_TIMEOUT_S" "$tmp_test_json" "$AILANG_BIN" test --format json assistantail/policy.ail )
if [ "$?" -eq 124 ]; then
  echo "✗ ailang test TIMEOUT on assistantail/policy.ail (>${GATE_TEST_TIMEOUT_S}s)" >&2
  [ -s "$tmp_test_json.err" ] && { echo "   stderr tail:" >&2; tail -5 "$tmp_test_json.err" >&2; }
  exit 1
fi
python3 - "$tmp_test_json" <<'PY' || exit 1
import json, sys

rows = {"actionKindAllowed": 9, "cliCommandAllowed": 12, "finishOutcomeFailed": 8,
        "classifyEpisodeStatus": 13, "episodeIsRunning": 6, "episodeMatchesDuplicate": 8,
        "duplicateLaunchAllowed": 4, "episodeOverlapsTarget": 9,
        "uiNotesScheduleShouldRun": 6, "uiNoteClaimActive": 7,
        "uiNoteSelectableForEpisode": 5, "uiNoteShouldResolveOnPR": 7,
        "actionTaskBoundsOk": 5,
        "actionLabelBoundsOk": 5, "actionProposalCap": 5, "safeSurfaceUrl": 7,
        "safeHashTarget": 6, "a2uiToneAllowed": 6, "a2uiCheckStatusAllowed": 6,
        "a2uiCardCap": 5, "quotaTier": 11,
        "agentProviderBucket": 9, "agentModelProviderBucket": 21, "providerQuotaAllows": 8, "providerQuotaAllowsForBucket": 10,
        "normalizeRunnerKind": 5, "cloudConcurrencyAllows": 9,
        "cloudResultBoundsVerdict": 9, "cloudEpisodeOverlayState": 8,
        "cloudEpisodeRetained": 7, "clearOrphanAllowed": 10,
        "outboxInboxLenOk": 5, "outboxInboxByteOk": 10, "outboxAllowlistCountOk": 5,
        "outboxTargetAdmitted": 9, "outboxBatchAdmitted": 8,
        "outboxInboxAllowed": 7, "classifySummarySignal": 15,
        "normalizeRoutingMode": 6, "headroomCandidateBeats": 16,
        "estimateCloudRunCostMicroUSD": 10,
        "reviewBriefSignalTag": 12, "reviewBriefSignalTier": 12,
        "scheduleDeliveryNeedsNotice": 8}
required = {f"{law}_test_{i}" for law, count in rows.items() for i in range(1, count + 1)}
raw = open(sys.argv[1], encoding="utf-8").read()
try:
    result = json.loads(raw[raw.index("{"):])
except ValueError as e:
    sys.exit(f"✗ assistantail/policy test leg: could not parse test JSON ({e})")
tests = result.get("tests", [])
passed = {test["name"] for test in tests if test["status"] == "pass"}
unexpected = {test["name"] for test in tests} - required
if passed != required or unexpected or len(tests) != len(required) or result.get("failed_tests") != 0:
    sys.exit(f"✗ assistantail/policy test leg: {len(tests)}/{len(required)} named tests, "
             f"missing/failing {sorted(required - passed)}, unexpected {sorted(unexpected)}, "
             f"failed_tests={result.get('failed_tests')}")
print(f"   ✓ all {len(required)} assistantail/policy named tests pass")
PY

# ── Leg 2p — the live-executed Document Studio app's named inline tests ─
echo "── Leg 2p: apps/files/app named inline tests"
( cd apps && run_bounded "$GATE_TEST_TIMEOUT_S" "$tmp_test_json" "$AILANG_BIN" test --format json files/app.ail )
if [ "$?" -eq 124 ]; then
  echo "✗ ailang test TIMEOUT on files/app.ail (>${GATE_TEST_TIMEOUT_S}s)" >&2
  [ -s "$tmp_test_json.err" ] && { echo "   stderr tail:" >&2; tail -5 "$tmp_test_json.err" >&2; }
  exit 1
fi
python3 - "$tmp_test_json" <<'PY' || exit 1
import json, sys

rows = {"filesExportExtAllowed": 12, "filesExportChainsDocparse": 10,
        "filesContentBytesOk": 5, "filesChainDepthOk": 5, "filesActionAllowed": 6}
required = {f"{law}_test_{i}" for law, count in rows.items() for i in range(1, count + 1)}
raw = open(sys.argv[1], encoding="utf-8").read()
try:
    result = json.loads(raw[raw.index("{"):])
except ValueError as e:
    sys.exit(f"✗ apps/files/app test leg: could not parse test JSON ({e})")
tests = result.get("tests", [])
passed = {test["name"] for test in tests if test["status"] == "pass"}
unexpected = {test["name"] for test in tests} - required
if passed != required or unexpected or len(tests) != len(required) or result.get("failed_tests") != 0:
    sys.exit(f"✗ apps/files/app test leg: {len(tests)}/{len(required)} named tests, "
             f"missing/failing {sorted(required - passed)}, unexpected {sorted(unexpected)}, "
             f"failed_tests={result.get('failed_tests')}")
print(f"   ✓ all {len(required)} apps/files/app named tests pass")
PY

# ── Leg 2q0 — Google Analytics (GA4) World App named inline tests ─
echo "── Leg 2q0: apps/analytics/app named inline tests"
( cd apps && run_bounded "$GATE_TEST_TIMEOUT_S" "$tmp_test_json" "$AILANG_BIN" test --format json analytics/app.ail )
if [ "$?" -eq 124 ]; then
  echo "✗ ailang test TIMEOUT on analytics/app.ail (>${GATE_TEST_TIMEOUT_S}s)" >&2
  [ -s "$tmp_test_json.err" ] && { echo "   stderr tail:" >&2; tail -5 "$tmp_test_json.err" >&2; }
  exit 1
fi
python3 - "$tmp_test_json" <<'PY' || exit 1
import json, sys

rows = {"gaActionAllowed": 6, "gaToolAllowed": 10, "gaPropertyIdOk": 12,
        "gaIdentifierOk": 12, "gaDateSpecOk": 10, "gaRowLimitClamp": 7,
        "gaMetricCountOk": 6, "gaDimensionCountOk": 6}
required = {f"{law}_test_{i}" for law, count in rows.items() for i in range(1, count + 1)}
raw = open(sys.argv[1], encoding="utf-8").read()
try:
    result = json.loads(raw[raw.index("{"):])
except ValueError as e:
    sys.exit(f"✗ apps/analytics/app test leg: could not parse test JSON ({e})")
tests = result.get("tests", [])
passed = {test["name"] for test in tests if test["status"] == "pass"}
unexpected = {test["name"] for test in tests} - required
if passed != required or unexpected or len(tests) != len(required) or result.get("failed_tests") != 0:
    sys.exit(f"✗ apps/analytics/app test leg: {len(tests)}/{len(required)} named tests, "
             f"missing/failing {sorted(required - passed)}, unexpected {sorted(unexpected)}, "
             f"failed_tests={result.get('failed_tests')}")
print(f"   ✓ all {len(required)} apps/analytics/app named tests pass")
PY

# ── Leg 2q — BigQuery World App named inline tests ─
echo "── Leg 2q: apps/bigquery/app named inline tests"
( cd apps && run_bounded "$GATE_TEST_TIMEOUT_S" "$tmp_test_json" "$AILANG_BIN" test --format json bigquery/app.ail )
if [ "$?" -eq 124 ]; then
  echo "✗ ailang test TIMEOUT on bigquery/app.ail (>${GATE_TEST_TIMEOUT_S}s)" >&2
  [ -s "$tmp_test_json.err" ] && { echo "   stderr tail:" >&2; tail -5 "$tmp_test_json.err" >&2; }
  exit 1
fi
python3 - "$tmp_test_json" <<'PY' || exit 1
import json, sys

rows = {"bqActionAllowed": 6, "bqBytesCapOk": 7, "bqIdentifierOk": 15,
        "bqRowLimitClamp": 7, "bqSqlReadOnlyOk": 16, "bqToolAllowed": 9}
required = {f"{law}_test_{i}" for law, count in rows.items() for i in range(1, count + 1)}
raw = open(sys.argv[1], encoding="utf-8").read()
try:
    result = json.loads(raw[raw.index("{"):])
except ValueError as e:
    sys.exit(f"✗ apps/bigquery/app test leg: could not parse test JSON ({e})")
tests = result.get("tests", [])
passed = {test["name"] for test in tests if test["status"] == "pass"}
unexpected = {test["name"] for test in tests} - required
if passed != required or unexpected or len(tests) != len(required) or result.get("failed_tests") != 0:
    sys.exit(f"✗ apps/bigquery/app test leg: {len(tests)}/{len(required)} named tests, "
             f"missing/failing {sorted(required - passed)}, unexpected {sorted(unexpected)}, "
             f"failed_tests={result.get('failed_tests')}")
print(f"   ✓ all {len(required)} apps/bigquery/app named tests pass")
PY

# ── Leg 2q1 — Blender Studio World App named inline tests ─
echo "── Leg 2q1: apps/blender/app named inline tests"
( cd apps && run_bounded "$GATE_TEST_TIMEOUT_S" "$tmp_test_json" "$AILANG_BIN" test --format json blender/app.ail )
if [ "$?" -eq 124 ]; then
  echo "✗ ailang test TIMEOUT on blender/app.ail (>${GATE_TEST_TIMEOUT_S}s)" >&2
  [ -s "$tmp_test_json.err" ] && { echo "   stderr tail:" >&2; tail -5 "$tmp_test_json.err" >&2; }
  exit 1
fi
python3 - "$tmp_test_json" <<'PY' || exit 1
import json, sys

rows = {"blenderActionAllowed": 6, "blenderToolAllowed": 10, "blenderObjectNameOk": 12,
        "blenderOutputNameOk": 12, "blenderEngineAllowed": 6, "blenderViewportSizeClamp": 7,
        "blenderRenderDimClamp": 7, "blenderSamplesClamp": 7}
required = {f"{law}_test_{i}" for law, count in rows.items() for i in range(1, count + 1)}
raw = open(sys.argv[1], encoding="utf-8").read()
try:
    result = json.loads(raw[raw.index("{"):])
except ValueError as e:
    sys.exit(f"✗ apps/blender/app test leg: could not parse test JSON ({e})")
tests = result.get("tests", [])
passed = {test["name"] for test in tests if test["status"] == "pass"}
unexpected = {test["name"] for test in tests} - required
if passed != required or unexpected or len(tests) != len(required) or result.get("failed_tests") != 0:
    sys.exit(f"✗ apps/blender/app test leg: {len(tests)}/{len(required)} named tests, "
             f"missing/failing {sorted(required - passed)}, unexpected {sorted(unexpected)}, "
             f"failed_tests={result.get('failed_tests')}")
print(f"   ✓ all {len(required)} apps/blender/app named tests pass")
PY

# ── Leg 2r — Sentry World App named inline tests ─
echo "── Leg 2r: apps/sentry/app named inline tests"
( cd apps && run_bounded "$GATE_TEST_TIMEOUT_S" "$tmp_test_json" "$AILANG_BIN" test --format json sentry/app.ail )
if [ "$?" -eq 124 ]; then
  echo "✗ ailang test TIMEOUT on sentry/app.ail (>${GATE_TEST_TIMEOUT_S}s)" >&2
  [ -s "$tmp_test_json.err" ] && { echo "   stderr tail:" >&2; tail -5 "$tmp_test_json.err" >&2; }
  exit 1
fi
python3 - "$tmp_test_json" <<'PY' || exit 1
import json, sys

rows = {"sentryActionAllowed": 7, "sentryIssueLimitClamp": 6, "sentryLevelAllowed": 9,
        "sentryQueryLenOk": 5, "sentrySlugOk": 14, "sentryToolAllowed": 9}
required = {f"{law}_test_{i}" for law, count in rows.items() for i in range(1, count + 1)}
raw = open(sys.argv[1], encoding="utf-8").read()
try:
    result = json.loads(raw[raw.index("{"):])
except ValueError as e:
    sys.exit(f"✗ apps/sentry/app test leg: could not parse test JSON ({e})")
tests = result.get("tests", [])
passed = {test["name"] for test in tests if test["status"] == "pass"}
unexpected = {test["name"] for test in tests} - required
if passed != required or unexpected or len(tests) != len(required) or result.get("failed_tests") != 0:
    sys.exit(f"✗ apps/sentry/app test leg: {len(tests)}/{len(required)} named tests, "
             f"missing/failing {sorted(required - passed)}, unexpected {sorted(unexpected)}, "
             f"failed_tests={result.get('failed_tests')}")
print(f"   ✓ all {len(required)} apps/sentry/app named tests pass")
PY

# ── Leg 2s — Confined Browser World App named inline tests ─
echo "── Leg 2s: apps/browser/app named inline tests"
( cd apps && run_bounded "$GATE_TEST_TIMEOUT_S" "$tmp_test_json" "$AILANG_BIN" test --format json browser/app.ail )
if [ "$?" -eq 124 ]; then
  echo "✗ ailang test TIMEOUT on browser/app.ail (>${GATE_TEST_TIMEOUT_S}s)" >&2
  [ -s "$tmp_test_json.err" ] && { echo "   stderr tail:" >&2; tail -5 "$tmp_test_json.err" >&2; }
  exit 1
fi
python3 - "$tmp_test_json" <<'PY' || exit 1
import json, sys

rows = {"browserActionAllowed": 6, "browserToolAllowed": 7, "browserUrlSchemeOk": 17,
        "browserViewportWClamp": 7, "browserViewportHClamp": 7}
required = {f"{law}_test_{i}" for law, count in rows.items() for i in range(1, count + 1)}
raw = open(sys.argv[1], encoding="utf-8").read()
try:
    result = json.loads(raw[raw.index("{"):])
except ValueError as e:
    sys.exit(f"✗ apps/browser/app test leg: could not parse test JSON ({e})")
tests = result.get("tests", [])
passed = {test["name"] for test in tests if test["status"] == "pass"}
unexpected = {test["name"] for test in tests} - required
if passed != required or unexpected or len(tests) != len(required) or result.get("failed_tests") != 0:
    sys.exit(f"✗ apps/browser/app test leg: {len(tests)}/{len(required)} named tests, "
             f"missing/failing {sorted(required - passed)}, unexpected {sorted(unexpected)}, "
             f"failed_tests={result.get('failed_tests')}")
print(f"   ✓ all {len(required)} apps/browser/app named tests pass")
PY

# ── Leg 2t — Email Archive World App named inline tests ─
echo "── Leg 2t: apps/email/app named inline tests"
( cd apps && run_bounded "$GATE_TEST_TIMEOUT_S" "$tmp_test_json" "$AILANG_BIN" test --format json email/app.ail )
if [ "$?" -eq 124 ]; then
  echo "✗ ailang test TIMEOUT on email/app.ail (>${GATE_TEST_TIMEOUT_S}s)" >&2
  [ -s "$tmp_test_json.err" ] && { echo "   stderr tail:" >&2; tail -5 "$tmp_test_json.err" >&2; }
  exit 1
fi
python3 - "$tmp_test_json" <<'PY' || exit 1
import json, sys

rows = {"emailActionAllowed": 6, "emailToolAllowed": 13, "emailQuerySafe": 6, "emailTopClamp": 6}
required = {f"{law}_test_{i}" for law, count in rows.items() for i in range(1, count + 1)}
raw = open(sys.argv[1], encoding="utf-8").read()
try:
    result = json.loads(raw[raw.index("{"):])
except ValueError as e:
    sys.exit(f"✗ apps/email/app test leg: could not parse test JSON ({e})")
tests = result.get("tests", [])
passed = {test["name"] for test in tests if test["status"] == "pass"}
unexpected = {test["name"] for test in tests} - required
if passed != required or unexpected or len(tests) != len(required) or result.get("failed_tests") != 0:
    sys.exit(f"✗ apps/email/app test leg: {len(tests)}/{len(required)} named tests, "
             f"missing/failing {sorted(required - passed)}, unexpected {sorted(unexpected)}, "
             f"failed_tests={result.get('failed_tests')}")
print(f"   ✓ all {len(required)} apps/email/app named tests pass")
PY

# ── Leg 2u — Cloud Storage World App named inline tests ─
echo "── Leg 2u: apps/gcs/app named inline tests"
( cd apps && run_bounded "$GATE_TEST_TIMEOUT_S" "$tmp_test_json" "$AILANG_BIN" test --format json gcs/app.ail )
if [ "$?" -eq 124 ]; then
  echo "✗ ailang test TIMEOUT on gcs/app.ail (>${GATE_TEST_TIMEOUT_S}s)" >&2
  [ -s "$tmp_test_json.err" ] && { echo "   stderr tail:" >&2; tail -5 "$tmp_test_json.err" >&2; }
  exit 1
fi
python3 - "$tmp_test_json" <<'PY' || exit 1
import json, sys

rows = {"gcsActionAllowed": 6, "gcsToolAllowed": 10, "gcsBucketOk": 9,
        "gcsObjectPathOk": 8, "gcsPageSizeClamp": 6}
required = {f"{law}_test_{i}" for law, count in rows.items() for i in range(1, count + 1)}
raw = open(sys.argv[1], encoding="utf-8").read()
try:
    result = json.loads(raw[raw.index("{"):])
except ValueError as e:
    sys.exit(f"✗ apps/gcs/app test leg: could not parse test JSON ({e})")
tests = result.get("tests", [])
passed = {test["name"] for test in tests if test["status"] == "pass"}
unexpected = {test["name"] for test in tests} - required
if passed != required or unexpected or len(tests) != len(required) or result.get("failed_tests") != 0:
    sys.exit(f"✗ apps/gcs/app test leg: {len(tests)}/{len(required)} named tests, "
             f"missing/failing {sorted(required - passed)}, unexpected {sorted(unexpected)}, "
             f"failed_tests={result.get('failed_tests')}")
print(f"   ✓ all {len(required)} apps/gcs/app named tests pass")
PY

# ── Leg 2v — Gemini & Dev Docs World App named inline tests ─
echo "── Leg 2v: apps/docs/app named inline tests"
( cd apps && run_bounded "$GATE_TEST_TIMEOUT_S" "$tmp_test_json" "$AILANG_BIN" test --format json docs/app.ail )
if [ "$?" -eq 124 ]; then
  echo "✗ ailang test TIMEOUT on docs/app.ail (>${GATE_TEST_TIMEOUT_S}s)" >&2
  [ -s "$tmp_test_json.err" ] && { echo "   stderr tail:" >&2; tail -5 "$tmp_test_json.err" >&2; }
  exit 1
fi
python3 - "$tmp_test_json" <<'PY' || exit 1
import json, sys

rows = {"docsActionAllowed": 6, "docsToolAllowed": 4, "docsQueryOk": 5,
        "docsLanguageAllowed": 8, "docsLimitClamp": 6, "docsTextHitOk": 4, "docsLoneObjectIsDoc": 3}
required = {f"{law}_test_{i}" for law, count in rows.items() for i in range(1, count + 1)}
raw = open(sys.argv[1], encoding="utf-8").read()
try:
    result = json.loads(raw[raw.index("{"):])
except ValueError as e:
    sys.exit(f"✗ apps/docs/app test leg: could not parse test JSON ({e})")
tests = result.get("tests", [])
passed = {test["name"] for test in tests if test["status"] == "pass"}
unexpected = {test["name"] for test in tests} - required
if passed != required or unexpected or len(tests) != len(required) or result.get("failed_tests") != 0:
    sys.exit(f"✗ apps/docs/app test leg: {len(tests)}/{len(required)} named tests, "
             f"missing/failing {sorted(required - passed)}, unexpected {sorted(unexpected)}, "
             f"failed_tests={result.get('failed_tests')}")
print(f"   ✓ all {len(required)} apps/docs/app named tests pass")
PY

# ── Leg 2w — GitHub Triage World App named inline tests ─
echo "── Leg 2w: apps/github/app named inline tests"
( cd apps && run_bounded "$GATE_TEST_TIMEOUT_S" "$tmp_test_json" "$AILANG_BIN" test --format json github/app.ail )
if [ "$?" -eq 124 ]; then
  echo "✗ ailang test TIMEOUT on github/app.ail (>${GATE_TEST_TIMEOUT_S}s)" >&2
  [ -s "$tmp_test_json.err" ] && { echo "   stderr tail:" >&2; tail -5 "$tmp_test_json.err" >&2; }
  exit 1
fi
python3 - "$tmp_test_json" <<'PY' || exit 1
import json, sys

rows = {"ghActionAllowed": 7, "ghToolAllowed": 10, "ghSlugOk": 9,
        "ghStateAllowed": 5, "ghLimitClamp": 6}
required = {f"{law}_test_{i}" for law, count in rows.items() for i in range(1, count + 1)}
raw = open(sys.argv[1], encoding="utf-8").read()
try:
    result = json.loads(raw[raw.index("{"):])
except ValueError as e:
    sys.exit(f"✗ apps/github/app test leg: could not parse test JSON ({e})")
tests = result.get("tests", [])
passed = {test["name"] for test in tests if test["status"] == "pass"}
unexpected = {test["name"] for test in tests} - required
if passed != required or unexpected or len(tests) != len(required) or result.get("failed_tests") != 0:
    sys.exit(f"✗ apps/github/app test leg: {len(tests)}/{len(required)} named tests, "
             f"missing/failing {sorted(required - passed)}, unexpected {sorted(unexpected)}, "
             f"failed_tests={result.get('failed_tests')}")
print(f"   ✓ all {len(required)} apps/github/app named tests pass")
PY

# ── Leg 2x — Connector Secret & Env Policy named inline tests ─
echo "── Leg 2x: host/connector/secretpolicy named inline tests"
( cd host && run_bounded "$GATE_TEST_TIMEOUT_S" "$tmp_test_json" "$AILANG_BIN" test --format json connector/secretpolicy.ail )
if [ "$?" -eq 124 ]; then
  echo "✗ ailang test TIMEOUT on connector/secretpolicy.ail (>${GATE_TEST_TIMEOUT_S}s)" >&2
  [ -s "$tmp_test_json.err" ] && { echo "   stderr tail:" >&2; tail -5 "$tmp_test_json.err" >&2; }
  exit 1
fi
python3 - "$tmp_test_json" <<'PY' || exit 1
import json, sys

rows = {"secretProviderAllowed": 6, "onePasswordRefSafetyOk": 11, "onePasswordAccountOk": 7,
        "connectorEnvKeyBlocked": 13, "secretEnvNameOk": 7}
required = {f"{law}_test_{i}" for law, count in rows.items() for i in range(1, count + 1)}
raw = open(sys.argv[1], encoding="utf-8").read()
try:
    result = json.loads(raw[raw.index("{"):])
except ValueError as e:
    sys.exit(f"✗ host/connector/secretpolicy test leg: could not parse test JSON ({e})")
tests = result.get("tests", [])
passed = {test["name"] for test in tests if test["status"] == "pass"}
unexpected = {test["name"] for test in tests} - required
if passed != required or unexpected or len(tests) != len(required) or result.get("failed_tests") != 0:
    sys.exit(f"✗ host/connector/secretpolicy test leg: {len(tests)}/{len(required)} named tests, "
             f"missing/failing {sorted(required - passed)}, unexpected {sorted(unexpected)}, "
             f"failed_tests={result.get('failed_tests')}")
print(f"   ✓ all {len(required)} host/connector/secretpolicy named tests pass")
PY

# ── Leg 2y — Connector Readiness & 1Password Policy named inline tests ─
echo "── Leg 2y: host/connector/readiness named inline tests"
( cd host && run_bounded "$GATE_TEST_TIMEOUT_S" "$tmp_test_json" "$AILANG_BIN" test --format json connector/readiness.ail )
if [ "$?" -eq 124 ]; then
  echo "✗ ailang test TIMEOUT on connector/readiness.ail (>${GATE_TEST_TIMEOUT_S}s)" >&2
  [ -s "$tmp_test_json.err" ] && { echo "   stderr tail:" >&2; tail -5 "$tmp_test_json.err" >&2; }
  exit 1
fi
python3 - "$tmp_test_json" <<'PY' || exit 1
import json, sys

rows = {"isPlaceholderLower": 16, "secretSourceKind": 5, "classifyReadinessStatus": 4,
        "classifyOpErrorLower": 9, "onePasswordTitleMatchScoreLower": 9,
        "subdomainWildcardOk": 6}
required = {f"{law}_test_{i}" for law, count in rows.items() for i in range(1, count + 1)}
raw = open(sys.argv[1], encoding="utf-8").read()
try:
    result = json.loads(raw[raw.index("{"):])
except ValueError as e:
    sys.exit(f"✗ host/connector/readiness test leg: could not parse test JSON ({e})")
tests = result.get("tests", [])
passed = {test["name"] for test in tests if test["status"] == "pass"}
unexpected = {test["name"] for test in tests} - required
if passed != required or unexpected or len(tests) != len(required) or result.get("failed_tests") != 0:
    sys.exit(f"✗ host/connector/readiness test leg: {len(tests)}/{len(required)} named tests, "
             f"missing/failing {sorted(required - passed)}, unexpected {sorted(unexpected)}, "
             f"failed_tests={result.get('failed_tests')}")
print(f"   ✓ all {len(required)} host/connector/readiness named tests pass")
PY

# ── Leg 2z — Connector Tool Contract Policy named inline tests ─
echo "── Leg 2z: host/connector/contract named inline tests"
( cd host && run_bounded "$GATE_TEST_TIMEOUT_S" "$tmp_test_json" "$AILANG_BIN" test --format json connector/contract.ail )
if [ "$?" -eq 124 ]; then
  echo "✗ ailang test TIMEOUT on connector/contract.ail (>${GATE_TEST_TIMEOUT_S}s)" >&2
  [ -s "$tmp_test_json.err" ] && { echo "   stderr tail:" >&2; tail -5 "$tmp_test_json.err" >&2; }
  exit 1
fi
python3 - "$tmp_test_json" <<'PY' || exit 1
import json, sys

rows = {"classifyLiveContractStatus": 5, "contractPassed": 6}
required = {f"{law}_test_{i}" for law, count in rows.items() for i in range(1, count + 1)}
raw = open(sys.argv[1], encoding="utf-8").read()
try:
    result = json.loads(raw[raw.index("{"):])
except ValueError as e:
    sys.exit(f"✗ host/connector/contract test leg: could not parse test JSON ({e})")
tests = result.get("tests", [])
passed = {test["name"] for test in tests if test["status"] == "pass"}
unexpected = {test["name"] for test in tests} - required
if passed != required or unexpected or len(tests) != len(required) or result.get("failed_tests") != 0:
    sys.exit(f"✗ host/connector/contract test leg: {len(tests)}/{len(required)} named tests, "
             f"missing/failing {sorted(required - passed)}, unexpected {sorted(unexpected)}, "
             f"failed_tests={result.get('failed_tests')}")
print(f"   ✓ all {len(required)} host/connector/contract named tests pass")
PY

# ── Leg 2aa — Credential Egress Proxy sketch named inline tests (queue row 294 M1) ─
echo "── Leg 2aa: egressproxy sketch named inline tests"
( cd design_docs && run_bounded "$GATE_TEST_TIMEOUT_S" "$tmp_test_json" "$AILANG_BIN" test --format json sketches/egressproxy.ail )
if [ "$?" -eq 124 ]; then
  echo "✗ ailang test TIMEOUT on sketches/egressproxy.ail (>${GATE_TEST_TIMEOUT_S}s)" >&2
  [ -s "$tmp_test_json.err" ] && { echo "   stderr tail:" >&2; tail -5 "$tmp_test_json.err" >&2; }
  exit 1
fi
python3 - "$tmp_test_json" <<'PY' || exit 1
import json, sys

rows = {
    "egressEffectAllowed": 5, "egressHandleNameOk": 12, "egressHostOk": 18,
    "egressMethodAllowed": 11, "egressPathSafe": 11, "egressPathMatchesPrefix": 9,
    "egressHeaderNameSafe": 13, "egressStatusIsRedirect": 9, "egressBudgetNext": 3,
    "egressRequestRefusal": 15,
    "egressProviderKindOk": 6, "egressOpRefOk": 14, "egressOpAccountOk": 8,
    "egressBindingBudgetOk": 5, "egressBindingCountOk": 4, "egressBindingRefusal": 14,
    "egressReplayModeOk": 6, "egressReplayRecordEligible": 7, "egressReplayLookupRefusal": 10,
    "egressAuditRedactionBadge": 4, "egressAuditSummaryRefusal": 11,
}
required = {f"{law}_test_{i}" for law, count in rows.items() for i in range(1, count + 1)}
raw = open(sys.argv[1], encoding="utf-8").read()
try:
    result = json.loads(raw[raw.index("{"):])
except ValueError as e:
    sys.exit(f"✗ egressproxy sketch test leg: could not parse test JSON ({e})")
tests = result.get("tests", [])
passed = {test["name"] for test in tests if test["status"] == "pass"}
unexpected = {test["name"] for test in tests} - required
if passed != required or unexpected or len(tests) != len(required) or result.get("failed_tests") != 0:
    sys.exit(f"✗ egressproxy sketch test leg: {len(tests)}/{len(required)} named tests, "
             f"missing/failing {sorted(required - passed)}, unexpected {sorted(unexpected)}, "
             f"failed_tests={result.get('failed_tests')}")
print(f"   ✓ all {len(required)} egressproxy sketch named tests pass")
PY

# ── Leg 2ab — Approval Evidence sketch named inline tests (queue row 295 M2) ────
echo "── Leg 2ab: approvalevidence sketch named inline tests"
( cd design_docs && run_bounded "$GATE_TEST_TIMEOUT_S" "$tmp_test_json" "$AILANG_BIN" test --format json sketches/approvalevidence.ail )
if [ "$?" -eq 124 ]; then
  echo "✗ ailang test TIMEOUT on sketches/approvalevidence.ail (>${GATE_TEST_TIMEOUT_S}s)" >&2
  [ -s "$tmp_test_json.err" ] && { echo "   stderr tail:" >&2; tail -5 "$tmp_test_json.err" >&2; }
  exit 1
fi
python3 - "$tmp_test_json" <<'PY' || exit 1
import json, sys

rows = {
    "evidenceKindOk": 9,
    "evidenceDigestShapeOk": 9,
    "evidenceItemRefusal": 7,
    "evidenceFreshness": 7,
    "evidenceApprovalGate": 9,
    "changeRequestRefusal": 7,
    "changeRequestDispatchMode": 8,
    "reviewNotificationTarget": 9,
}
required = {f"{law}_test_{i}" for law, count in rows.items() for i in range(1, count + 1)}
raw = open(sys.argv[1], encoding="utf-8").read()
try:
    result = json.loads(raw[raw.index("{"):])
except ValueError as e:
    sys.exit(f"✗ approvalevidence sketch test leg: could not parse test JSON ({e})")
tests = result.get("tests", [])
passed = {test["name"] for test in tests if test["status"] == "pass"}
unexpected = {test["name"] for test in tests} - required
if passed != required or unexpected or len(tests) != len(required) or result.get("failed_tests") != 0:
    sys.exit(f"✗ approvalevidence sketch test leg: {len(tests)}/{len(required)} named tests, "
             f"missing/failing {sorted(required - passed)}, unexpected {sorted(unexpected)}, "
             f"failed_tests={result.get('failed_tests')}")
print(f"   ✓ all {len(required)} approvalevidence sketch named tests pass")
PY

# ── Leg 2ac — Connector Replay & Audit sketch named inline tests (queue row 277 M3) ──
echo "── Leg 2ac: connectorreplay sketch named inline tests"
( cd design_docs && run_bounded "$GATE_TEST_TIMEOUT_S" "$tmp_test_json" "$AILANG_BIN" test --format json sketches/connectorreplay.ail )
if [ "$?" -eq 124 ]; then
  echo "✗ ailang test TIMEOUT on sketches/connectorreplay.ail (>${GATE_TEST_TIMEOUT_S}s)" >&2
  [ -s "$tmp_test_json.err" ] && { echo "   stderr tail:" >&2; tail -5 "$tmp_test_json.err" >&2; }
  exit 1
fi
python3 - "$tmp_test_json" <<'PY' || exit 1
import json, sys

rows = {
    "connectorEffectAllowed": 5,
    "connectorModeAllowed": 6,
    "connectorTruthLabelOk": 6,
    "connectorReplayModeOk": 5,
    "connectorReplayRecordEligible": 10,
    "connectorReplayLookupRefusal": 10,
    "connectorAuditSummaryRefusal": 11,
    "connectorStatusBadge": 6,
}
required = {f"{law}_test_{i}" for law, count in rows.items() for i in range(1, count + 1)}
raw = open(sys.argv[1], encoding="utf-8").read()
try:
    result = json.loads(raw[raw.index("{"):])
except ValueError as e:
    sys.exit(f"✗ connectorreplay sketch test leg: could not parse test JSON ({e})")
tests = result.get("tests", [])
passed = {test["name"] for test in tests if test["status"] == "pass"}
unexpected = {test["name"] for test in tests} - required
if passed != required or unexpected or len(tests) != len(required) or result.get("failed_tests") != 0:
    sys.exit(f"✗ connectorreplay sketch test leg: {len(tests)}/{len(required)} named tests, "
             f"missing/failing {sorted(required - passed)}, unexpected {sorted(unexpected)}, "
             f"failed_tests={result.get('failed_tests')}")
print(f"   ✓ all {len(required)} connectorreplay sketch named tests pass")
PY

# ── Leg 2ad — Browser Confinement & Artifact Capture sketch named inline tests (queue row 323 M3) ──
echo "── Leg 2ad: browserconfinement sketch named inline tests"
( cd design_docs && run_bounded "$GATE_TEST_TIMEOUT_S" "$tmp_test_json" "$AILANG_BIN" test --format json sketches/browserconfinement.ail )
if [ "$?" -eq 124 ]; then
  echo "✗ ailang test TIMEOUT on sketches/browserconfinement.ail (>${GATE_TEST_TIMEOUT_S}s)" >&2
  [ -s "$tmp_test_json.err" ] && { echo "   stderr tail:" >&2; tail -5 "$tmp_test_json.err" >&2; }
  exit 1
fi
python3 - "$tmp_test_json" <<'PY' || exit 1
import json, sys

rows = {
    "browserToolModeAllowed": 17,
    "browserFlagForbidden": 10,
    "browserCaptureExtKind": 23,
    "browserCaptureArtifactRefusal": 13,
    "browserArgPathRefusal": 9,
    "browserProfileIsolationOk": 6,
}
required = {f"{law}_test_{i}" for law, count in rows.items() for i in range(1, count + 1)}
raw = open(sys.argv[1], encoding="utf-8").read()
try:
    result = json.loads(raw[raw.index("{"):])
except ValueError as e:
    sys.exit(f"✗ browserconfinement sketch test leg: could not parse test JSON ({e})")
tests = result.get("tests", [])
passed = {test["name"] for test in tests if test["status"] == "pass"}
unexpected = {test["name"] for test in tests} - required
if passed != required or unexpected or len(tests) != len(required) or result.get("failed_tests") != 0:
    sys.exit(f"✗ browserconfinement sketch test leg: {len(tests)}/{len(required)} named tests, "
             f"missing/failing {sorted(required - passed)}, unexpected {sorted(unexpected)}, "
             f"failed_tests={result.get('failed_tests')}")
print(f"   ✓ all {len(required)} browserconfinement sketch named tests pass")
PY

# ── Leg 2 — named inline tests (directory mode, V18/V22) ──────────────────────
# One bounded `test --format json world/` run. Names are preserved and merged across modules (V22).
# Exit codes advisory EXCEPT 124. Strip the human banner before the first '{' (V19). Assert every
# REQUIRED_TESTS name is present with status pass and failed_tests==0; len(tests[])==14 is secondary
# (NOT passed_tests — it also counts contract-derived PROPERTIES and is flaky, correction D-B).
# Property-test skips are tolerated (record-param generators absent, V14).
echo "── Leg 2: named inline tests"
run_bounded "$GATE_TEST_TIMEOUT_S" "$tmp_test_json" "$AILANG_BIN" test --format json world/
rc=$?
if [ "$rc" -eq 124 ]; then
  echo "✗ ailang test TIMEOUT (>${GATE_TEST_TIMEOUT_S}s)" >&2
  [ -s "$tmp_test_json.err" ] && { echo "   stderr tail:" >&2; tail -5 "$tmp_test_json.err" >&2; }
  exit 1
fi
# other exit codes advisory — the JSON parse below is authoritative
# The banner at the end of this script used to RESTATE this total as a literal, and PE.A's
# 39 -> 40 move left it announcing 39 while enforcing 40 — a gate misreporting its own
# result. It is a shell variable now, so the enforcing check and the reported total are
# ONE number and the banner cannot go stale independently of the pin again.
EXACT_TOTAL_TESTS=42
python3 - "$tmp_test_json" "$EXACT_TOTAL_TESTS" <<'PY' || exit 1
import json, sys
REQUIRED_TESTS = {  # logepoch (8) + contracts (6) + types (24) + transitions (2, row 275 S2: plan.go binds them)
    "renderRef_test_1", "renderRef_test_2", "sameRef_test_1", "sameRef_test_2",
    "cacheKey_test_1", "cacheKey_test_2", "servesEntry_test_1", "servesEntry_test_2",
    "proposalMatchesWorld_test_1", "proposalMatchesWorld_test_2",
    "verificationMatchesProposal_test_1", "verificationMatchesProposal_test_2",
    "commitAllowed_test_1", "commitAllowed_test_2",
    "gradeCode_test_1", "gradeCode_test_2", "gradeCode_test_3",
    "gradeCode_test_4", "gradeCode_test_5", "gradeCode_test_6",
    "gradeCode_test_7",
    "outcomeCode_test_1", "outcomeCode_test_2", "outcomeCode_test_3",
    "outcomeCode_test_4", "outcomeCode_test_5", "outcomeCode_test_6",
    "deferCode_test_1", "deferCode_test_2", "deferCode_test_3",
    "scheduleCode_test_1", "scheduleCode_test_2", "scheduleCode_test_3",
    "firedCode_test_1", "firedCode_test_2", "firedCode_test_3",
    "escalationCode_test_1", "escalationCode_test_2", "escalationCode_test_3",
    "escalationCode_test_4",
    "applyRevision_test_1", "applyRevision_test_2",
}
EXACT_TOTAL_TESTS = int(sys.argv[2])   # supplied by the shell so the banner cannot drift
raw = open(sys.argv[1], "rb").read().decode("utf-8", "replace")
i = raw.find("{")                       # strip stdout banner before the first '{' (V19)
if i < 0:
    sys.stderr.write("✗ test leg: no JSON object in output (crashed or empty run)\n"); sys.exit(1)
try:
    d = json.loads(raw[i:])
except Exception as e:
    sys.stderr.write("✗ test leg: could not parse test JSON (%s)\n" % e); sys.exit(1)

tests = d.get("tests", [])
by_name = {t.get("name"): t.get("status") for t in tests}
missing_or_failing = []
for name in sorted(REQUIRED_TESTS):
    st = by_name.get(name)
    if st != "pass":
        missing_or_failing.append("%s=%s" % (name, "MISSING" if st is None else st))
if missing_or_failing:
    sys.stderr.write("✗ test leg: required named tests missing/failing: %s\n"
                     % ", ".join(missing_or_failing)); sys.exit(1)

failed = d.get("failed_tests", 0)
if failed and failed > 0:
    sys.stderr.write("✗ test leg: failed_tests == %s\n" % failed); sys.exit(1)

n = len(tests)
if n != EXACT_TOTAL_TESTS:
    sys.stderr.write("✗ test leg: expected exactly %d named tests[], got %d (secondary check)\n"
                     % (EXACT_TOTAL_TESTS, n)); sys.exit(1)

print("   ✓ all %d required named tests pass (failed_tests=0)" % EXACT_TOTAL_TESTS)
PY

# ── Leg 2b — se-tools named inline tests (queue row 134 M5), one bounded run PER MODULE ──
# The 10 modules repeat their shared core (self-contained sources: publication refuses a local
# import), so their BARE test names collide by design (pathOk_test_1 in every module, V22) —
# directory mode would merge them. Each module therefore runs alone, from its source root, and
# its exact name set is asserted: every `f_test_1..n` for the hardcoded per-function counts,
# status pass, failed_tests==0, and len(tests[]) equal to the sum (no extra, none missing).
# `main_test_*` pins each tool's exact plan / refusal / finish bytes.
echo "── Leg 2b: se-tools named inline tests (per module)"
SE_TEST_MODULES=(builtins_search check cli delete edit episode_status examples_search exec exec_start exec_collect list package_scope read run search skill_list skill_read status verify workspace_diff world_history write)
se_tests_total=0
for se_mod in "${SE_TEST_MODULES[@]}"; do
  ( cd packages/se-tools && run_bounded "$GATE_TEST_TIMEOUT_S" "$tmp_test_json" "$AILANG_BIN" test --format json "se_tools/$se_mod.ail" )
  rc=$?
  if [ "$rc" -eq 124 ]; then
    echo "✗ ailang test TIMEOUT on se_tools/$se_mod.ail (>${GATE_TEST_TIMEOUT_S}s)" >&2
    [ -s "$tmp_test_json.err" ] && { echo "   stderr tail:" >&2; tail -5 "$tmp_test_json.err" >&2; }
    exit 1
  fi
  # other exit codes advisory — the JSON parse below is authoritative
  se_n=$(python3 - "$tmp_test_json" "$se_mod" <<'PY'
import json, sys
SE_CORE_TESTS = {"noDotDotSegment": 7, "pathOk": 8, "inputKeyAllowed": 5}
SE_TESTS = {  # per module: function -> number of named inline tests
    "builtins_search": dict(SE_CORE_TESTS, argKeyAllowed=4, entryMatches=7, isEffectTag=6, untag=5,
                            isHeader=5, isTruncated=2, main=18),
    "check":           dict(SE_CORE_TESTS, argKeyAllowed=3, main=11),
    "cli":             dict(SE_CORE_TESTS, argKeyAllowed=6, cliOpAllowed=9, writeFlag=5, main=18),
    "delete":          dict(SE_CORE_TESTS, argKeyAllowed=5, main=12),
    "edit":            dict(SE_CORE_TESTS, argKeyAllowed=5, main=8),
    "examples_search": dict(SE_CORE_TESTS, argKeyAllowed=3, main=6),
    "exec":            dict(SE_CORE_TESTS, argKeyAllowed=6, commandIdByteOk=13, commandIdOk=8, argOk=5,
                            argsOk=4, main=23),
    "exec_start": dict(SE_CORE_TESTS, argKeyAllowed=6, commandIdByteOk=13, commandIdOk=8, argOk=5, argsOk=4, main=23),
    "exec_collect": dict(SE_CORE_TESTS, argKeyAllowed=6, runIdByteOk=7, runIdLengthOk=4, waitMsOk=4, main=17),
    "list":            dict(SE_CORE_TESTS, argKeyAllowed=8, depthOk=5, maxEntriesOk=5, main=9),
    "package_scope":   dict(packageSourceContains=6, packageReservationOverlap=4, packageSourceAllowed=5,
                            packageEffectSelectable=6, packageStateAllowed=7, packageWorkerGrantAllowed=14),
    "read":            dict(SE_CORE_TESTS, argKeyAllowed=12, lineArgOk=5, limitLinesOk=4, maxCharsOk=5, main=22),
    "run":             dict(SE_CORE_TESTS, argKeyAllowed=10, capAllowed=8, runEffect=3, stdinBytesOk=3,
                            argvCountOk=3, argBytesOk=3, main=34),
    "search":          dict(SE_CORE_TESTS, argKeyAllowed=10, maxResultsOk=5, patternLenOk=4, main=8),
    "skill_list":      dict(SE_CORE_TESTS, argKeyAllowed=2, nameOk=9, frontmatterOk=5, grantsClaimFree=4,
                            descriptionBytesOk=4, contentBytesOk=4, catalogCountOk=4, main=4),
    "skill_read":      dict(SE_CORE_TESTS, argKeyAllowed=3, nameOk=9, frontmatterOk=5, grantsClaimFree=4,
                            descriptionBytesOk=4, contentBytesOk=4, maxCharsOk=5, main=8),
    "status":          dict(SE_CORE_TESTS, argKeyAllowed=5, recentLimitOk=5, declaredOutputsCountOk=5, main=13),
    "verify":          dict(SE_CORE_TESTS, argKeyAllowed=7, timeoutSOk=5, main=10),
    "episode_status": dict(budgetLeft=4, grantLive=4, secondsLeft=3, argKeyAllowed=2, inputKeyAllowed=5, main=6),
    "workspace_diff": dict(noDotDotSegment=7, pathOk=8, argKeyAllowed=4, baseShaShapeOk=4, changeCountOk=4, maxCharsOk=4, inputKeyAllowed=5, main=11),
    "world_history": dict(exactlyOne=3, digitOrEnd=4, rowOk=11, prOk=5, pathOk=9, sameRepo=3, resultCount=5, before=5, argKeyAllowed=8, opAllowed=3, episodeOk=3, completeFileList=3, sourceRefusal=8, matchStatus=5, main=53),
    "write":           dict(SE_CORE_TESTS, argKeyAllowed=4, main=8),
}
mod = sys.argv[2]
if mod not in SE_TESTS:
    sys.stderr.write("✗ se-tools test leg: no expected test set for %s\n" % mod); sys.exit(1)
required = {"%s_test_%d" % (f, i) for f, n in SE_TESTS[mod].items() for i in range(1, n + 1)}
raw = open(sys.argv[1], "rb").read().decode("utf-8", "replace")
i = raw.find("{")
if i < 0:
    sys.stderr.write("✗ se-tools test leg: se_tools/%s.ail produced no JSON object\n" % mod); sys.exit(1)
try:
    d = json.loads(raw[i:])
except Exception as e:
    sys.stderr.write("✗ se-tools test leg: se_tools/%s.ail: could not parse test JSON (%s)\n" % (mod, e)); sys.exit(1)
tests = d.get("tests", [])
by_name = {t.get("name"): t.get("status") for t in tests}
bad = ["%s=%s" % (n, "MISSING" if by_name.get(n) is None else by_name.get(n))
       for n in sorted(required) if by_name.get(n) != "pass"]
if bad:
    sys.stderr.write("✗ se-tools test leg: se_tools/%s.ail required named tests missing/failing: %s\n"
                     % (mod, ", ".join(bad))); sys.exit(1)
if d.get("failed_tests", 0):
    sys.stderr.write("✗ se-tools test leg: se_tools/%s.ail failed_tests == %s\n" % (mod, d.get("failed_tests"))); sys.exit(1)
if len(tests) != len(required):
    sys.stderr.write("✗ se-tools test leg: se_tools/%s.ail expected exactly %d named tests[], got %d\n"
                     % (mod, len(required), len(tests))); sys.exit(1)
print(len(required))
PY
  ) || exit 1
  se_tests_total=$((se_tests_total + se_n))
done
EXACT_SE_TESTS=1201
if [ "$se_tests_total" -ne "$EXACT_SE_TESTS" ]; then
  echo "✗ se-tools test leg: expected exactly $EXACT_SE_TESTS named tests across ${#SE_TEST_MODULES[@]} modules, got $se_tests_total" >&2
  exit 1
fi
echo "   ✓ all $se_tests_total se-tools named tests pass across ${#SE_TEST_MODULES[@]} modules"

echo "── Leg 3: world package nine-step gate"
./scripts/verify_world_package.sh || exit $?

echo "✓ verify gate PASSED: $EXACT_TOTAL_VERIFIED required identities verified, $EXACT_TOTAL_TESTS named tests pass, $EXACT_SE_TESTS se-tools named tests pass"
