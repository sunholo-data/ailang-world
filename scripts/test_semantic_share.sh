#!/usr/bin/env bash
# test_semantic_share.sh — arms for scripts/semantic_share.sh (row 275 S1, ratchet arms A9-A12).
#
# The pristine control runs the instrument on the live inventory and must pass. Every other
# arm copies the live inventory, makes ONE named edit with python3, and asserts the check
# refuses it with the expected message — so each validation rule is load-bearing on its own.
# Every invocation goes through an explicit `bash "$SCRIPT_UT"`, never the login shell.
set -uo pipefail
cd "$(dirname "$0")/.." || exit 1
SCRIPT_UT=scripts/semantic_share.sh
LIVE=design_docs/semantic-laws.json
pass=0; fail=0
ok()   { echo "ok $*";     pass=$((pass+1)); }
notok(){ echo "not ok $*"; fail=$((fail+1)); }

# Scratch lives in the worktree (NOT /tmp — row 71's rule), cleaned up on exit.
SCRATCH="$(mktemp -d "$(pwd)/.ss_scratch.XXXXXX")"
trap 'rm -rf "$SCRATCH"' EXIT

# mutate <name> <python statement over inv> — writes $SCRATCH/<name>.json
mutate() {
  python3 - "$LIVE" "$SCRATCH/$1.json" "$2" <<'PY'
import json, sys
inv = json.load(open(sys.argv[1]))
exec(sys.argv[3])
json.dump(inv, open(sys.argv[2], "w"), indent=1)
PY
}

# refuses <arm> <expected stderr fragment>
refuses() {
  local out rc
  out="$(bash "$SCRIPT_UT" --check --inventory "$SCRATCH/$1.json" 2>&1)"; rc=$?
  if [ "$rc" -eq 1 ] && printf '%s' "$out" | grep -qF -- "$2"; then
    ok "$1 refused ($2)"
  else
    notok "$1: rc=$rc, want 1 with '$2'; got: $out"
  fi
}

# A0 — pristine control: the live inventory validates and the report is the v1 shape.
if bash "$SCRIPT_UT" --check; then ok "A0 live inventory validates"; else notok "A0 live inventory refused"; fi
report="$(bash "$SCRIPT_UT")"
if printf '%s' "$report" | python3 -c 'import json,sys; d=json.load(sys.stdin); assert d["schema"]=="world/semantic-share/v1"; assert d["laws"]["bound_laws"]>0; assert d["lines"]["go_host_nontest"]>0' 2>/dev/null; then
  ok "A0 report shape"
else
  notok "A0 report shape: $report"
fi

# A1 — a binding names a test function the file does not define.
mutate a1 'inv["bindings"][0]["func"] = "TestNoSuchDrift"'
refuses a1 "does not define test TestNoSuchDrift"

# A2 — a binding names a law its test has no mirror for.
mutate a2 '[b for b in inv["bindings"] if b["func"] == "TestStoreJournalSketchLaws"][0]["laws"].append("retryAllowed")'
refuses a2 'names no "retryAllowed" mirror'

# A3 — a mirrored sketch law with rows is dropped from every binding (completeness).
mutate a3 '[b for b in inv["bindings"] if b["func"] == "TestStoreJournalBrokerLaws"][0]["laws"].remove("effectDispatchLawful")'
refuses a3 "effectDispatchLawful has tests rows but is neither bound nor unbound"

# A4 — a law listed both bound and unbound.
mutate a4 'inv["unbound"].append({"source": "design_docs/sketches/worlddapi.ail", "law": "clampLimit", "go": "host/daemon/handlers.go", "why": "x", "sprint": "S1b"})'
refuses a4 "is both bound and unbound"

# A5 — a go_only entry names a function its file does not define (a stale inventory). The
# inventory's go_only is empty since row 275 S5, so the arm adds the entry it breaks.
mutate a5 'inv["go_only"].append({"id": "stale", "go": "cmd/ailang-worldd/preset.go", "func": "NoSuchRefusal", "what": "x", "sprint": "S6"})'
refuses a5 "defines no func NoSuchRefusal"

# A6 — a sketch with no sources entry.
mutate a6 'inv["sources"] = [s for s in inv["sources"] if s["path"] != "design_docs/sketches/execargs.ail"]'
refuses a6 "execargs.ail has no sources entry"

# A7 — a binding names a law the source does not export.
mutate a7 '[b for b in inv["bindings"] if b["func"] == "TestLoopbackLawSketchRows"][0]["laws"] = ["isLoopback"]'
refuses a7 "names law isLoopback, which"

# A8 — a go_only entry without its sprint (added here; see A5).
mutate a8 'inv["go_only"].append({"id": "nosprint", "go": "cmd/ailang-worldd/preset.go", "func": "validateGraderChecks", "what": "x"})'
refuses a8 "needs what and sprint"

# Row 275 ratchet arms. A9-A10 prove a bound law cannot lose its .ail source or its drift test
# silently; A11-A12 prove the ratchet block's shape is checked (the AST ratchet itself is
# host/lawratchet's tests).

# A9 — a bound law removed from its sketch: a scratch approvallaw.ail without admitVerdict.
mkdir -p "$SCRATCH/a9"
sed 's/^export func admitVerdict(/export func admitVerdictGone(/' design_docs/sketches/approvallaw.ail > "$SCRATCH/a9/approvallaw.ail"
mutate a9 "[b for b in inv['bindings'] if b['func'] == 'TestApprovalLawSketchRows'][0]['source'] = '$SCRATCH/a9/approvallaw.ail'"
refuses a9 "names law admitVerdict, which"

# A10 — a bound law's drift test file removed.
mutate a10 "[b for b in inv['bindings'] if b['func'] == 'TestOperatorActionLifecycleLaw'][0]['test'] = 'host/store/no_such_drift_test.go'"
refuses a10 "binding test file host/store/no_such_drift_test.go does not exist"

# A11 — the ratchet block removed: the scan would cover nothing.
mutate a11 'del inv["ratchet"]'
refuses a11 "needs a ratchet block with a non-empty scope"

# A12 — an exemption without a reason.
mutate a12 'inv["ratchet"]["exempt"][0]["why"] = ""'
refuses a12 "needs go, func and why"

echo "# semantic_share arms: $pass passed, $fail failed"
[ "$fail" -eq 0 ]
