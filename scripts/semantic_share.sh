#!/usr/bin/env bash
# semantic_share.sh — World's AILANG/Go split and law coverage (coding-standards S3,
# D-WORLD-127; row 275 / design_docs/planned/w-ailang-semantic-share.md).
#
# Reads the law inventory (design_docs/semantic-laws.json), validates it against the tree,
# and prints one JSON object: the line split (the S3 ledger's repro, over git-tracked files)
# and law coverage: laws whose .ail source a Go drift test READS, laws Go applies that no test
# reads, and groups of law-shaped Go with no .ail source yet.
#
# Validation (any failure exits 1, each problem on stderr):
#   - every binding's source and test file exist, the test file defines the named test,
#     names the source file, and names every law it binds as a quoted mirror key;
#   - "laws": "*" expands to every exported law of the source with inline tests rows;
#   - every exported law WITH rows in a "mirrored" source is bound or listed as unbound
#     (so a sketch cannot grow a law Go applies without the inventory saying so);
#   - no law is both bound and unbound;
#   - every unbound and go_only entry names a Go file (and function, when given) that exists;
#   - every .ail under design_docs/sketches/ and world/ has exactly one sources entry;
#   - the ratchet block has a scope, and every exemption names an existing Go file and a why.
#     The ratchet itself (a new exported pure function in a policy file needs a bound drift
#     test or an exemption; a stale exemption fails) is host/lawratchet, which reads go/ast.
#
# Usage: bash scripts/semantic_share.sh [--inventory PATH] [--check]
#   --check   validate only; print nothing on success.
# Run from the repository root. python3 is required; its absence fails loudly.
set -uo pipefail

inventory="design_docs/semantic-laws.json"
check=0
while [ $# -gt 0 ]; do
  case "$1" in
    --inventory) [ $# -ge 2 ] || { echo "semantic_share: --inventory needs a path" >&2; exit 2; }
                 inventory="$2"; shift 2 ;;
    --check) check=1; shift ;;
    *) echo "semantic_share: unknown argument: $1" >&2; exit 2 ;;
  esac
done
command -v python3 >/dev/null 2>&1 || { echo "semantic_share: python3 is required" >&2; exit 2; }
[ -f "$inventory" ] || { echo "semantic_share: no inventory at $inventory" >&2; exit 2; }
git rev-parse --is-inside-work-tree >/dev/null 2>&1 || { echo "semantic_share: run inside the repository" >&2; exit 2; }

files="$(git ls-files)" || { echo "semantic_share: git ls-files failed" >&2; exit 2; }
printf '%s\n' "$files" | python3 -c '
import json, os, re, sys

inventory_path, check = sys.argv[1], sys.argv[2] == "1"
tracked = [l for l in sys.stdin.read().splitlines() if l]
problems = []
def problem(msg): problems.append(msg)

try:
    inv = json.load(open(inventory_path))
except Exception as e:
    print("semantic_share: unreadable inventory %s: %s" % (inventory_path, e), file=sys.stderr)
    sys.exit(2)
if inv.get("schema") != "world/semantic-laws/v1":
    problem("inventory schema is %r, want world/semantic-laws/v1" % inv.get("schema"))

HEAD = re.compile(r"^export func ([A-Za-z0-9_]+)\(", re.M)
def laws_of(path):
    """exported law name -> has inline tests rows."""
    src = open(path).read()
    heads = list(HEAD.finditer(src))
    out = {}
    for i, h in enumerate(heads):
        seg = src[h.start(): heads[i + 1].start() if i + 1 < len(heads) else len(src)]
        m = re.search(r"\ntests \[\s*(\S)", seg)
        out[h.group(1)] = bool(m and m.group(1) != "]")
    return out

def read(path):
    try:
        return open(path).read()
    except OSError:
        return None

def func_defined(src, name):
    return re.search(r"(?m)^func (\([^)]*\) )?%s[\[(]" % re.escape(name), src) is not None

law_cache = {}
def laws(path):
    if path not in law_cache:
        law_cache[path] = laws_of(path) if os.path.isfile(path) else None
    return law_cache[path]

bound = {}
for b in inv.get("bindings", []):
    src, test, fn = b.get("source"), b.get("test"), b.get("func")
    known = laws(src)
    if known is None:
        problem("binding source %s does not exist" % src); continue
    body = read(test)
    if body is None:
        problem("binding test file %s does not exist" % test); continue
    if not fn or not re.search(r"(?m)^func %s\(t \*testing\.T\)" % re.escape(fn), body):
        problem("%s does not define test %s" % (test, fn))
    if os.path.basename(src) not in body:
        problem("%s does not name its source %s" % (test, os.path.basename(src)))
    names = b.get("laws")
    if names == "*":
        names = sorted(n for n, rows in known.items() if rows)
        if not names:
            problem("%s has no laws with tests rows for \"*\"" % src)
    elif not isinstance(names, list) or not names:
        problem("binding %s/%s: laws must be \"*\" or a non-empty list" % (src, fn)); continue
    for n in names:
        if n not in known:
            problem("binding %s names law %s, which %s does not export" % (test, n, src)); continue
        if not b.get("how") and ("\"%s\"" % n) not in body:
            problem("%s binds %s.%s but names no \"%s\" mirror" % (test, os.path.basename(src), n, n))
        bound.setdefault((src, n), []).append("%s:%s" % (test, fn))

unbound = set()
for u in inv.get("unbound", []):
    src, n = u.get("source"), u.get("law")
    known = laws(src)
    if known is None or n not in known:
        problem("unbound law %s in %s does not exist" % (n, src))
    if (src, n) in bound:
        problem("law %s in %s is both bound and unbound" % (n, src))
    body = read(u.get("go", ""))
    if body is None:
        problem("unbound law %s: Go file %s does not exist" % (n, u.get("go")))
    elif u.get("func") and not func_defined(body, u["func"]):
        problem("unbound law %s: %s defines no func %s" % (n, u["go"], u["func"]))
    if not u.get("why") or not u.get("sprint"):
        problem("unbound law %s needs why and sprint" % n)
    unbound.add((src, n))

go_only = inv.get("go_only", [])
seen_ids = set()
for g in go_only:
    gid = g.get("id")
    if not gid or gid in seen_ids:
        problem("go_only id %r is missing or repeated" % gid)
    seen_ids.add(gid)
    body = read(g.get("go", ""))
    if body is None:
        problem("go_only %s: Go file %s does not exist" % (gid, g.get("go")))
    elif g.get("func") and not func_defined(body, g["func"]):
        problem("go_only %s: %s defines no func %s" % (gid, g["go"], g["func"]))
    if not g.get("what") or not g.get("sprint"):
        problem("go_only %s needs what and sprint" % gid)

ratchet = inv.get("ratchet")
if not isinstance(ratchet, dict) or not isinstance(ratchet.get("scope"), list) or not ratchet["scope"]:
    problem("inventory needs a ratchet block with a non-empty scope (host/lawratchet scans it)")
else:
    for e in ratchet.get("exempt", []):
        k = "%s:%s" % (e.get("go"), e.get("func"))
        if not e.get("go") or not e.get("func") or not str(e.get("why", "")).strip():
            problem("ratchet exemption %s needs go, func and why" % k)
        elif read(e["go"]) is None:
            problem("ratchet exemption %s: Go file %s does not exist" % (k, e["go"]))

roles = {"mirrored", "history", "kernel", "proof-only"}
listed = {}
for s in inv.get("sources", []):
    p = s.get("path")
    if p in listed:
        problem("source %s listed twice" % p)
    listed[p] = s.get("role")
    if s.get("role") not in roles:
        problem("source %s has role %r" % (p, s.get("role")))
    if not os.path.isfile(p):
        problem("source %s does not exist" % p)
ail = sorted(f for f in tracked if f.endswith(".ail") and (f.startswith("design_docs/sketches/") or re.match(r"^world/[^/]+\.ail$", f)))
for f in ail:
    if f not in listed:
        problem("%s has no sources entry" % f)
for p, role in listed.items():
    if role != "mirrored" or laws(p) is None:
        continue
    for n, rows in sorted(laws(p).items()):
        if rows and (p, n) not in bound and (p, n) not in unbound:
            problem("%s law %s has tests rows but is neither bound nor unbound" % (p, n))

if problems:
    for m in problems:
        print("semantic_share: " + m, file=sys.stderr)
    sys.exit(1)
if check:
    sys.exit(0)

def lines(paths):
    n = 0
    for p in paths:
        try:
            with open(p, "rb") as fh:
                n += fh.read().count(b"\n")
        except OSError:
            pass
    return n
go = [f for f in tracked if f.endswith(".go")]
host_cmd = [f for f in go if f.startswith(("host/", "cmd/"))]
split = {
    "ail_core_world": lines(f for f in tracked if re.match(r"^world/[^/]+\.ail$", f)),
    "ail_checked_docs": lines(f for f in tracked if f.startswith("design_docs/") and f.endswith(".ail")),
    "ail_packages_unique": lines(f for f in tracked if f.startswith("packages/") and f.endswith(".ail")
                                 and not f.startswith("packages/world-core/world/")),
    "go_host_nontest": lines(f for f in host_cmd if not f.endswith("_test.go")),
    "go_host_tests": lines(f for f in host_cmd if f.endswith("_test.go")),
    "go_all_nontest": lines(f for f in go if not f.endswith("_test.go")),
}
like = split["ail_core_world"] + split["ail_checked_docs"]
every = like + split["ail_packages_unique"]
split["share_like_for_like_pct"] = round(100.0 * like / (like + split["go_host_nontest"]), 1)
split["share_all_unique_pct"] = round(100.0 * every / (every + split["go_all_nontest"]), 1)
# No single coverage percentage: a bound law is one predicate, while a go_only entry is a
# group of rules (D1-D10 is one entry), so a ratio of the two would overstate coverage.
# The direction that matters is go_only_groups and unbound_laws falling to zero.
print(json.dumps({
    "schema": "world/semantic-share/v1",
    "inventory": inventory_path,
    "lines": split,
    "laws": {"bound_laws": len(bound), "unbound_laws": len(unbound), "go_only_groups": len(go_only),
             "go_only_by_sprint": {s: sum(1 for g in go_only if g.get("sprint") == s)
                                   for s in sorted({g.get("sprint") for g in go_only})}},
}, indent=2, sort_keys=True))
' "$inventory" "$check"
