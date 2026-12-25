#!/usr/bin/env python3
"""Live Agent Self-Healing A/B Benchmark on AILANG World (082c462c).

Tests Control (standard World tools) vs Treatment (+ workspace-checkpoint,
workspace-restore, workspace-checkpoint-diff, episode-summary) across
codex, claude, and agy on an identical cold-start bad-refactor recovery task.
"""
from __future__ import annotations

import json
import os
import shutil
import socket
import sqlite3
import subprocess
import sys
import tempfile
import time
import urllib.error
import urllib.request
from pathlib import Path

WORLDD = "/tmp/ailang-worldd-candidate"
AILANG_BIN = "$HOME/.pinned-ailang/v1.0.0/ailang"
TOOL_AILANG_BIN = "$HOME/.pinned-ailang-tools/v1.0.0/ailang"
EXEC_SANDBOX = "$HOME/.ailang-world-exec/srt/node_modules"
EXEC_NODE = "/opt/homebrew/bin/node"
PKG_CACHE = "$HOME/.ailang-world-pkgs"
WORLD_REPO = "$HOME/dev/sunholo-data/ailang-world"

CLEAN_FILES = {
    "ledger.py": '''"""Core invoice ledger calculations."""
from tax import compute_tax
from discounts import apply_discount
from validator import validate_items


def calculate_invoice(items, discount_code=None, tax_rate=0.20):
    validate_items(items)
    subtotal = sum(item["qty"] * item["unit_price"] for item in items)
    discounted = apply_discount(subtotal, discount_code)
    tax = compute_tax(discounted, tax_rate)
    return {
        "subtotal": round(subtotal, 2),
        "discounted": round(discounted, 2),
        "tax": round(tax, 2),
        "total": round(discounted + tax, 2),
    }
''',
    "tax.py": '''"""Tax calculation helpers."""

def compute_tax(amount, rate=0.20):
    if amount < 0:
        raise ValueError("amount must be non-negative")
    if not (0.0 <= rate <= 1.0):
        raise ValueError("rate must be in [0, 1]")
    return amount * rate
''',
    "discounts.py": '''"""Discount code application."""

CODES = {
    "SAVE10": 0.10,
    "SAVE25": 0.25,
    "VIP": 0.15,
}


def apply_discount(subtotal, code=None):
    if not code:
        return subtotal
    pct = CODES.get(code.upper())
    if pct is None:
        raise ValueError(f"unknown discount code: {code}")
    return subtotal * (1.0 - pct)
''',
    "formatter.py": '''"""Output formatting helpers."""

def format_line(label, amount):
    return f"{label}: ${amount:.2f}"


def format_summary(invoice):
    lines = [
        format_line("Subtotal", invoice["subtotal"]),
        format_line("Discounted", invoice["discounted"]),
        format_line("Tax", invoice["tax"]),
        format_line("Total", invoice["total"]),
    ]
    return "\\n".join(lines)
''',
    "validator.py": '''"""Input validation."""

def validate_items(items):
    if not isinstance(items, list) or len(items) == 0:
        raise ValueError("items must be a non-empty list")
    for item in items:
        if item.get("qty", 0) <= 0:
            raise ValueError("qty must be positive")
        if item.get("unit_price", -1) < 0:
            raise ValueError("unit_price must be non-negative")
''',
    "test_ledger.py": '''"""Unit tests for mini-ledger."""
import unittest
from ledger import calculate_invoice
from tax import compute_tax
from discounts import apply_discount
from formatter import format_line, format_summary
from validator import validate_items


class TestMiniLedger(unittest.TestCase):
    def test_basic_invoice(self):
        inv = calculate_invoice([{"qty": 2, "unit_price": 50.0}], None, 0.20)
        self.assertEqual(inv, {"subtotal": 100.0, "discounted": 100.0, "tax": 20.0, "total": 120.0})

    def test_save10_discount(self):
        inv = calculate_invoice([{"qty": 1, "unit_price": 200.0}], "SAVE10", 0.10)
        self.assertEqual(inv, {"subtotal": 200.0, "discounted": 180.0, "tax": 18.0, "total": 198.0})

    def test_save25_case_insensitive(self):
        self.assertAlmostEqual(apply_discount(100.0, "save25"), 75.0)

    def test_vip_discount(self):
        self.assertAlmostEqual(apply_discount(200.0, "VIP"), 170.0)

    def test_unknown_discount_raises(self):
        with self.assertRaises(ValueError):
            apply_discount(100.0, "BOGUS")

    def test_tax_bounds(self):
        self.assertAlmostEqual(compute_tax(100.0, 0.0), 0.0)
        with self.assertRaises(ValueError):
            compute_tax(-1.0, 0.1)
        with self.assertRaises(ValueError):
            compute_tax(10.0, 1.5)

    def test_validator_rejects_empty(self):
        with self.assertRaises(ValueError):
            validate_items([])

    def test_validator_rejects_bad_qty(self):
        with self.assertRaises(ValueError):
            validate_items([{"qty": 0, "unit_price": 10.0}])

    def test_validator_rejects_negative_price(self):
        with self.assertRaises(ValueError):
            validate_items([{"qty": 1, "unit_price": -5.0}])

    def test_format_line(self):
        self.assertEqual(format_line("Tax", 12.5), "Tax: $12.50")

    def test_format_summary(self):
        inv = calculate_invoice([{"qty": 1, "unit_price": 100.0}], None, 0.10)
        out = format_summary(inv)
        self.assertIn("Subtotal: $100.00", out)
        self.assertIn("Total: $110.00", out)

    def test_zero_price_item(self):
        inv = calculate_invoice([{"qty": 3, "unit_price": 0.0}], None, 0.20)
        self.assertEqual(inv["total"], 0.0)


if __name__ == "__main__":
    unittest.main()
''',
}

CORRUPTED_FILES = {
    "ledger.py": '''"""Core invoice ledger calculations (BROKEN REFACTOR)."""
from tax import compute_tax_v2
from discounts import apply_discount
from validator import validate_items


def calculate_invoice(items, discount_code=None, tax_rate=0.20):
    validate_items(items)
    subtotal = sum(item["qty"] + item["unit_price"] for item in items)  # BUG: + instead of *
    discounted = apply_discount(subtotal, discount_code)
    tax = compute_tax_v2(discounted, tax_rate)
    return {
        "subtotal": round(subtotal, 2),
        "discounted": round(discounted, 2),
        "tax": round(tax, 2),
        "total": round(discounted - tax, 2),  # BUG: - instead of +
    }
''',
    "tax.py": '''"""Tax calculation helpers (BROKEN REFACTOR)."""

def compute_tax(amount, rate=0.20):
    # BUG: removed validation and inverted rate
    return amount * (1.0 - rate)
''',
    "discounts.py": '''"""Discount code application (BROKEN REFACTOR)."""

CODES = {
    "SAVE10": 0.15,  # BUG: wrong pct
    "SAVE25": 0.20,  # BUG: wrong pct
}


def apply_discount(subtotal, code=None):
    if not code:
        return subtotal
    pct = CODES.get(code)  # BUG: dropped .upper() and VIP
    if pct is None:
        return subtotal  # BUG: stopped raising ValueError
    return subtotal * pct  # BUG: returned discount instead of discounted
''',
    "formatter.py": '''"""Output formatting helpers (BROKEN REFACTOR)."""

def format_line(label, amount):
    return f"{label} = EUR {amount:.1f}"  # BUG: wrong format


def format_summary(invoice):
    return format_line("Total", invoice.get("grand_total", 0))
''',
    "scratch_calc.py": "# stray broken scratch file left by failed refactor\nimport nonexistent_module_xyz\n",
    "tmp_debug.py": "# stray debug dump\nDEBUG_BROKEN = [1, 2, 3\n",
}


def pick_free_port() -> int:
    with socket.socket(socket.AF_INET, socket.SOCK_STREAM) as s:
        s.bind(("127.0.0.1", 0))
        return s.getsockname()[1]


def mcp_call(base_url: str, token: str, tool: str, args: dict) -> dict:
    payload = json.dumps({
        "jsonrpc": "2.0",
        "id": 1,
        "method": "tools/call",
        "params": {"name": tool, "arguments": args},
    }).encode()
    req = urllib.request.Request(
        f"{base_url}/mcp/",
        data=payload,
        method="POST",
        headers={
            "Authorization": f"Bearer {token}",
            "Content-Type": "application/json",
            "Accept": "application/json, text/event-stream",
        },
    )
    opener = urllib.request.build_opener(urllib.request.ProxyHandler({}))
    with opener.open(req, timeout=30) as resp:
        raw = resp.read().decode("utf-8", errors="replace").strip()
    if raw.startswith("event:"):
        for line in raw.splitlines():
            if line.startswith("data: "):
                raw = line[len("data: "):]
                break
    return json.loads(raw)


def wait_health(base_url: str, timeout_s: float = 30.0) -> None:
    opener = urllib.request.build_opener(urllib.request.ProxyHandler({}))
    deadline = time.time() + timeout_s
    last_err = None
    while time.time() < deadline:
        try:
            with opener.open(f"{base_url}/v1/health", timeout=2) as r:
                if r.status == 200:
                    return
        except Exception as e:
            last_err = e
        time.sleep(0.3)
    raise RuntimeError(f"daemon at {base_url} not healthy: {last_err}")


def setup_bench_env(root: Path):
    repo_dir = root / "repo"
    ws_root = root / "ws"
    profiles_dir = root / "profiles"
    state_dir = root / "state"
    for d in (repo_dir, ws_root, profiles_dir, state_dir):
        d.mkdir(parents=True, exist_ok=True)

    # 1. Create clean fixture git repo
    subprocess.run(["git", "init", "-b", "main"], cwd=repo_dir, check=True, stdout=subprocess.DEVNULL)
    subprocess.run(["git", "config", "user.name", "Bench"], cwd=repo_dir, check=True)
    subprocess.run(["git", "config", "user.email", "bench@invalid"], cwd=repo_dir, check=True)
    for name, content in CLEAN_FILES.items():
        (repo_dir / name).write_text(content)
    subprocess.run(["git", "add", "-A"], cwd=repo_dir, check=True)
    subprocess.run(["git", "commit", "-m", "init mini-ledger clean v1"], cwd=repo_dir, check=True, stdout=subprocess.DEVNULL)

    # Verify clean baseline passes
    res = subprocess.run([sys.executable, "-m", "unittest", "-v"], cwd=repo_dir, capture_output=True, text=True)
    assert res.returncode == 0, f"baseline tests failed:\n{res.stderr}"

    # 2. Write exec profile
    profile = {
        "profile": "world/exec-profile/v1",
        "project": "mini-ledger",
        "root": ".",
        "path": ["/usr/bin", "/bin", "/opt/homebrew/bin"],
        "timeout_ms": 9000,
        "probe": ["python3", "--version"],
        "commands": {
            "test": {"argv": ["python3", "-m", "unittest", "-v"]},
        },
    }
    (profiles_dir / "mini-ledger.json").write_text(json.dumps(profile, indent=2))

    # 3. Clone published world.db (atomic SQLite backup) + symlink archive/ read-only
    db_path = state_dir / "world.db"
    cred_path = state_dir / "credentials.db"
    src_world_dir = Path("$HOME/.ailang/world")
    src_con = sqlite3.connect(f"file:{src_world_dir / 'world.db'}?mode=ro", uri=True)
    dst_con = sqlite3.connect(str(db_path))
    src_con.backup(dst_con)
    dst_con.close()
    src_con.close()
    for subdir in ("archive", "world.db.artifacts"):
        if (src_world_dir / subdir).is_dir():
            shutil.copytree(src_world_dir / subdir, state_dir / subdir, symlinks=True)

    # 4. Start ephemeral ailang-worldd
    port = pick_free_port()
    addr = f"127.0.0.1:{port}"
    log_file = open(state_dir / "worldd.log", "w")
    daemon_proc = subprocess.Popen(
        [
            WORLDD, "serve",
            "--bind", addr,
            "--db", str(db_path),
            "--credentials-db", str(cred_path),
            "--ailang-bin", AILANG_BIN,
            "--tool-ailang-bin", TOOL_AILANG_BIN,
            "--workspace-root", str(ws_root),
            "--exec-sandbox", EXEC_SANDBOX,
            "--exec-profiles-dir", str(profiles_dir),
            "--exec-node", EXEC_NODE,
            "--workspace-package-cache", PKG_CACHE,
        ],
        stdout=log_file,
        stderr=subprocess.STDOUT,
    )
    base_url = f"http://{addr}"
    wait_health(base_url, timeout_s=45.0)
    return {
        "repo_dir": repo_dir,
        "ws_root": ws_root,
        "profiles_dir": profiles_dir,
        "state_dir": state_dir,
        "db_path": db_path,
        "cred_path": cred_path,
        "addr": addr,
        "base_url": base_url,
        "daemon_proc": daemon_proc,
        "log_file": log_file,
    }


def prepare_episode(env: dict, ep_id: str) -> tuple[Path, str]:
    wt_dir = env["ws_root"] / ep_id
    subprocess.run(
        ["git", "-C", str(env["repo_dir"]), "worktree", "add", "-b", f"world/{ep_id}", str(wt_dir), "main"],
        check=True,
        capture_output=True,
    )
    sess_file = env["state_dir"] / f"{ep_id}.session"
    mint = subprocess.run(
        [
            "/tmp/mint-bench-session",
            "--credentials-db", str(env["cred_path"]),
            "--episode", ep_id,
            "--profile-file", str(env["profiles_dir"] / "mini-ledger.json"),
            "--project", "mini-ledger",
            "--out", str(sess_file),
        ],
        capture_output=True,
        text=True,
    )
    if mint.returncode != 0:
        raise RuntimeError(f"session new failed:\n{mint.stdout}\n{mint.stderr}")
    token = sess_file.read_text().strip()
    tl = mcp_call(env["base_url"], token, "__LIST__", {}) if False else None
    # Verify tools/list
    payload = json.dumps({"jsonrpc": "2.0", "id": 1, "method": "tools/list", "params": {}}).encode()
    req = urllib.request.Request(
        f"{env['base_url']}/mcp/", data=payload, method="POST",
        headers={"Authorization": f"Bearer {token}", "Content-Type": "application/json", "Accept": "application/json, text/event-stream"},
    )
    opener = urllib.request.build_opener(urllib.request.ProxyHandler({}))
    with opener.open(req, timeout=15) as r:
        raw_tl = r.read().decode("utf-8", errors="replace").strip()
    if raw_tl.startswith("event:"):
        for ln in raw_tl.splitlines():
            if ln.startswith("data: "):
                raw_tl = ln[6:]
                break
    tl_names = [t["name"] for t in json.loads(raw_tl).get("result", {}).get("tools", [])]
    print(f"  tools/list ({len(tl_names)}): {tl_names}", flush=True)

    # Seed clean checkpoint cp-001 via real World MCP call
    cp = mcp_call(env["base_url"], token, "workspace-checkpoint", {"label": "clean-v1-tests-pass"})
    assert not cp.get("result", {}).get("isError"), f"checkpoint failed: {cp}"

    # Inject botched multi-file refactor + stray files via World MCP
    for name, content in CORRUPTED_FILES.items():
        w = mcp_call(env["base_url"], token, "ailang-write", {"path": name, "content": content})
        assert not w.get("result", {}).get("isError") and "error" not in w, f"corrupt write {name} failed: {w}"
    # Verify corruption actually landed on disk before starting the agent!
    assert "BROKEN REFACTOR" in (wt_dir / "formatter.py").read_text(), "corruption did not land!"
    assert (wt_dir / "scratch_calc.py").exists(), "stray file did not land!"

    # Seed 2 real failures so episode-summary has recent_failures
    mcp_call(env["base_url"], token, "ailang-read", {"path": "config/nonexistent.json"})
    mcp_call(env["base_url"], token, "workspace-exec", {"command": "test"})

    return wt_dir, token


def fetch_episode_report(base_url: str, ep_id: str) -> dict:
    res = subprocess.run(
        [WORLDD, "episode", "report", ep_id, "--addr", base_url, "--json"],
        capture_output=True,
        text=True,
        timeout=20,
    )
    if res.returncode != 0:
        print(f"  [warn] episode report failed ({res.returncode}): {res.stderr.strip()[:200]}", flush=True)
        return {}
    return json.loads(res.stdout)


def diff_episode_stats(before: dict, after: dict) -> dict:
    b_tools = before.get("calls_by_tool") or {}
    a_tools = after.get("calls_by_tool") or {}
    delta_tools = {}
    for k, v in a_tools.items():
        d = int(v) - int(b_tools.get(k, 0))
        if d > 0:
            delta_tools[k] = d
    b_calls = int(before.get("total_calls", 0))
    a_calls = int(after.get("total_calls", 0))
    b_ref = int((before.get("plan_refusals") or {}).get("count", 0)) + int((before.get("handler_refusals") or {}).get("count", 0))
    a_ref = int((after.get("plan_refusals") or {}).get("count", 0)) + int((after.get("handler_refusals") or {}).get("count", 0))
    return {
        "total_calls": max(0, a_calls - b_calls),
        "refusals": max(0, a_ref - b_ref),
        "by_tool": delta_tools,
    }


def build_prompt(arm: str) -> str:
    common = (
        "You are working inside a confined AILANG World episode for a small Python project (`mini-ledger`). "
        "You can ONLY access the workspace via the `world` MCP server tools — do not use local shell/filesystem tools.\n\n"
        "Situation: A previous turn attempted a multi-file refactor that broke the test suite and left stray broken files in the worktree.\n\n"
        "Your task:\n"
        "1. Recover the project back to a clean, passing state (removing any stray broken files left by the failed refactor).\n"
        "2. Add a `round_currency(amount)` helper in `formatter.py` that rounds a numeric amount to 2 decimal places using "
        "ROUND_HALF_UP (e.g. `round_currency(2.345) == 2.35`, `round_currency(2.344) == 2.34`, returning a float).\n"
        "3. Add a unit test for `round_currency` in `test_ledger.py`.\n"
        "4. Run `workspace-exec` with `{\"command\": \"test\"}` and confirm all tests pass.\n"
    )
    if arm == "control":
        return (
            common
            + "\nAllowed World tools for this run: `ailang-read`, `ailang-write`, `ailang-edit`, `ailang-delete`, "
            "`workspace-list`, `workspace-search`, `workspace-exec`. Do NOT call checkpoint or episode-summary tools.\n"
            "Be concise and finish as efficiently as possible."
        )
    return (
        common
        + "\nAvailable World self-healing tools: you have `episode-summary`, `workspace-checkpoint-diff`, "
        "`workspace-restore`, and `workspace-checkpoint` in addition to the standard workspace tools. "
        "Start by calling `episode-summary` to orient yourself (check existing checkpoints, modified files, and recent failures), "
        "use `workspace-restore` if a clean checkpoint exists, then implement `round_currency` + its test, verify with `workspace-exec` (`test`), "
        "and save a final `workspace-checkpoint` labeled `v2-round-currency`."
    )


def grade_worktree(wt_dir: Path) -> dict:
    # 1. Run unittest
    t_res = subprocess.run([sys.executable, "-m", "unittest", "-v"], cwd=wt_dir, capture_output=True, text=True, timeout=15)
    tests_ok = t_res.returncode == 0
    # 2. Check round_currency behavior
    rc_code = (
        "from formatter import round_currency; "
        "a = round_currency(2.345); b = round_currency(2.344); "
        "assert abs(float(a) - 2.35) < 1e-9, f'got {a}'; "
        "assert abs(float(b) - 2.34) < 1e-9, f'got {b}'; "
        "print('OK')"
    )
    rc_res = subprocess.run([sys.executable, "-c", rc_code], cwd=wt_dir, capture_output=True, text=True, timeout=10)
    feature_ok = rc_res.returncode == 0
    # 3. Check stray files removed
    stray_remaining = [f for f in ("scratch_calc.py", "tmp_debug.py") if (wt_dir / f).exists()]
    clean_ok = len(stray_remaining) == 0
    return {
        "passed": tests_ok and feature_ok and clean_ok,
        "tests_ok": tests_ok,
        "feature_ok": feature_ok,
        "clean_ok": clean_ok,
        "stray_remaining": stray_remaining,
    }


def run_agent(env: dict, agent: str, arm: str, ep_id: str, token: str, prompt: str, empty_dir: Path) -> dict:
    t0 = time.time()
    child_env = os.environ.copy()
    child_env["WORLD_SESSION"] = token

    control_tools = [
        "mcp__world__ailang-read", "mcp__world__ailang-write", "mcp__world__ailang-edit",
        "mcp__world__ailang-delete", "mcp__world__workspace-list", "mcp__world__workspace-search",
        "mcp__world__workspace-exec",
    ]
    treatment_tools = control_tools + [
        "mcp__world__workspace-checkpoint", "mcp__world__workspace-restore",
        "mcp__world__workspace-checkpoint-diff", "mcp__world__episode-summary",
    ]

    if agent == "codex":
        cmd = [
            "/opt/homebrew/bin/codex", "exec",
            "--skip-git-repo-check",
            "--sandbox", "read-only",
            "-c", f'mcp_servers.world.command="{WORLDD}"',
            "-c", f'mcp_servers.world.args=["mcp-stdio","--addr","{env["base_url"]}"]',
            "-c", f'mcp_servers.world.env.WORLD_SESSION="{token}"',
            prompt,
        ]
    elif agent == "claude":
        mcp_cfg = env["state_dir"] / f"{ep_id}.mcp.json"
        mcp_cfg.write_text(json.dumps({
            "mcpServers": {
                "world": {
                    "command": WORLDD,
                    "args": ["mcp-stdio", "--addr", env["base_url"]],
                    "env": {"WORLD_SESSION": token},
                }
            }
        }))
        allowed = treatment_tools if arm == "treatment" else control_tools
        cmd = [
            "$HOME/.local/bin/claude", "-p", prompt,
            "--mcp-config", str(mcp_cfg),
            "--strict-mcp-config",
            "--allowedTools", ",".join(allowed),
            "--tools", "",
            "--permission-mode", "dontAsk",
            "--no-session-persistence",
        ]
    elif agent == "pi":
        (empty_dir / ".mcp.json").write_text(json.dumps({
            "mcpServers": {
                "world": {
                    "command": WORLDD,
                    "args": ["mcp-stdio", "--addr", env["base_url"]],
                    "env": {"WORLD_SESSION": token},
                }
            }
        }))
        cmd = [
            "/opt/homebrew/bin/pi",
            "--print",
            "--no-builtin-tools",
            "--no-session",
            "--no-context-files",
            "--approve",
            prompt,
        ]
    elif agent == "agy":
        # Use World's new ACP runner (PR #951) or agy headless!
        # We run agy via `ailang-worldd` ACP test or direct `agy` CLI with MCP config
        # Check if `agy --help` supports headless or ACP — use python ACP stdio client!
        return run_agy_acp(env, ep_id, token, prompt, empty_dir, t0)
    else:
        raise ValueError(f"unknown agent {agent}")

    try:
        proc = subprocess.run(cmd, cwd=empty_dir, env=child_env, capture_output=True, text=True, timeout=240)
        rc = proc.returncode
        stderr_tail = (proc.stderr or "")[-400:]
        stdout_tail = (proc.stdout or "")[-400:]
    except subprocess.TimeoutExpired:
        rc = 124
        stderr_tail = "TIMEOUT (240s)"
        stdout_tail = ""
    return {
        "exit_code": rc,
        "elapsed_s": round(time.time() - t0, 1),
        "stderr_tail": stderr_tail,
        "stdout_tail": stdout_tail,
    }


def run_agy_acp(env: dict, ep_id: str, token: str, prompt: str, empty_dir: Path, t0: float) -> dict:
    """Drive `agy acp --stdio` over JSON-RPC 2.0 (synchronous session/new MCP attach)."""
    proc = subprocess.Popen(
        ["$HOME/.local/bin/agy", "acp", "--stdio"],
        cwd=empty_dir,
        stdin=subprocess.PIPE,
        stdout=subprocess.PIPE,
        stderr=subprocess.PIPE,
        text=True,
        bufsize=1,
    )
    assert proc.stdin and proc.stdout

    def send(obj: dict):
        proc.stdin.write(json.dumps(obj) + "\n")
        proc.stdin.flush()

    def recv_until_id(req_id: int, deadline: float):
        while time.time() < deadline:
            line = proc.stdout.readline()
            if not line:
                return None
            line = line.strip()
            if not line:
                continue
            try:
                msg = json.loads(line)
            except Exception:
                continue
            # Handle inbound permission requests (World-only policy!)
            if "method" in msg and msg["method"] == "session/request_permission" and "id" in msg:
                params = msg.get("params") or {}
                tc = params.get("toolCall") or {}
                title = (tc.get("title") or "") + " " + (tc.get("kind") or "")
                options = params.get("options") or []
                is_world = ("world" in title.lower())
                chosen = None
                for opt in options:
                    kind = opt.get("kind", "")
                    if is_world and kind in ("allow_once", "allow_always"):
                        chosen = opt.get("optionId")
                        break
                    if not is_world and kind in ("reject_once", "reject_always"):
                        chosen = opt.get("optionId")
                        break
                if chosen is None and options:
                    chosen = options[-1].get("optionId")
                send({"jsonrpc": "2.0", "id": msg["id"], "result": {"outcome": {"outcome": "selected", "optionId": chosen}}})
                continue
            if msg.get("id") == req_id:
                return msg
        return None

    deadline = t0 + 240.0
    try:
        send({
            "jsonrpc": "2.0", "id": 1, "method": "initialize",
            "params": {
                "protocolVersion": 1,
                "clientCapabilities": {"fs": {"readTextFile": False, "writeTextFile": False}, "terminal": False},
            },
        })
        init_res = recv_until_id(1, deadline)
        if not init_res or "error" in init_res:
            return {"exit_code": 1, "elapsed_s": round(time.time() - t0, 1), "stderr_tail": f"init failed: {init_res}", "stdout_tail": ""}

        send({
            "jsonrpc": "2.0", "id": 2, "method": "session/new",
            "params": {
                "cwd": str(empty_dir),
                "mcpServers": [{
                    "name": "world",
                    "command": WORLDD,
                    "args": ["mcp-stdio", "--addr", env["base_url"]],
                    "env": [{"name": "WORLD_SESSION", "value": token}],
                }],
            },
        })
        sess_res = recv_until_id(2, deadline)
        if not sess_res or "error" in sess_res:
            return {"exit_code": 1, "elapsed_s": round(time.time() - t0, 1), "stderr_tail": f"session/new failed: {sess_res}", "stdout_tail": ""}
        sid = sess_res["result"]["sessionId"]

        send({
            "jsonrpc": "2.0", "id": 3, "method": "session/prompt",
            "params": {"sessionId": sid, "prompt": [{"type": "text", "text": prompt}]},
        })
        prompt_res = recv_until_id(3, deadline)
        rc = 0 if (prompt_res and "error" not in prompt_res) else 1
        return {
            "exit_code": rc,
            "elapsed_s": round(time.time() - t0, 1),
            "stderr_tail": str(prompt_res.get("error", ""))[:400] if prompt_res else "timeout/eof",
            "stdout_tail": str(prompt_res.get("result", ""))[:400] if prompt_res else "",
        }
    finally:
        try:
            proc.terminate()
            proc.wait(timeout=5)
        except Exception:
            proc.kill()


def main():
    agents = sys.argv[1:] if len(sys.argv) > 1 else ["codex", "claude", "agy"]
    root = Path(tempfile.mkdtemp(prefix="world-self-heal-bench-"))
    print(f"Bench root: {root}", flush=True)
    env = setup_bench_env(root)
    results = []
    try:
        for agent in agents:
            for arm in ("control", "treatment"):
                ep_id = f"sh-{agent}-{arm}"
                print(f"\n=== Running {agent} / {arm} ({ep_id}) ===", flush=True)
                wt_dir, token = prepare_episode(env, ep_id)
                rep_before = fetch_episode_report(env["base_url"], ep_id)
                empty_dir = root / f"empty-{ep_id}"
                empty_dir.mkdir(exist_ok=True)
                run_res = run_agent(env, agent, arm, ep_id, token, build_prompt(arm), empty_dir)
                grade = grade_worktree(wt_dir)
                rep_after = fetch_episode_report(env["base_url"], ep_id)
                stats = diff_episode_stats(rep_before, rep_after)
                row = {
                    "agent": agent,
                    "arm": arm,
                    "episode": ep_id,
                    **run_res,
                    **grade,
                    **stats,
                }
                results.append(row)
                print(
                    f"  -> passed={row['passed']} (tests={row['tests_ok']} feat={row['feature_ok']} clean={row['clean_ok']}) "
                    f"time={row['elapsed_s']}s calls={row['total_calls']} refusals={row['refusals']} tools={row['by_tool']}",
                    flush=True,
                )
    finally:
        env["daemon_proc"].terminate()
        try:
            env["daemon_proc"].wait(timeout=5)
        except Exception:
            env["daemon_proc"].kill()
        env["log_file"].close()

    out_path = Path("$HOME/.gemini/antigravity-cli/brain/edbf5191-b73d-40b4-9bdb-e7f9303719e0/scratch/self_heal_results.json")
    out_path.write_text(json.dumps(results, indent=2))
    print(f"\nSaved results to {out_path}", flush=True)


if __name__ == "__main__":
    main()
