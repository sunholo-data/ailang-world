import subprocess
import sys
import tempfile

prefix = "github.com/sunholo-data/ailang-world/"
daemon, cli, broker, gate = "host/daemon", "cmd/ailang-worldd", "host/broker", "host/verifygate"
def check(name, data, expected):
    with tempfile.NamedTemporaryFile() as f:
        f.write(data.replace("@", prefix).encode())
        f.flush()
        out = subprocess.check_output([sys.executable, "scripts/race_cost.py", f.name, "1500"], text=True)
    if out.splitlines() != expected:
        raise SystemExit(f"{name}: {out!r} != {expected!r}")
    print("ok", name)

base = (f"ok  \t@{daemon}\t1050.000s\nFAIL\t@{cli}\t1050.001s\n"
        f"panic: test timed out after 25m0s\nFAIL\t@{broker}\t1500.113s\n"
        f"?\t@other\t[no test files]\nok\t@{gate}x\t2.000s\n")
expected = [
    f"race-cost {daemon} ok 1050.000s 70.0% of 1500s",
    f"::warning::race-cost {daemon} above 750s (row 323e)",
    f"race-cost {cli} FAIL 1050.001s 70.0% of 1500s",
    f"::warning::race-cost {cli} above 70%",
    f"::warning::race-cost {cli} above 750s (row 323e)",
    f"race-cost {broker} FAIL 1500.113s 100.0% of 1500s",
    f"::warning::race-cost {broker} above 70%",
    f"::warning::race-cost {broker} above 750s (row 323e)",
]
for name, status, suffix in [
        ("cached", "ok", "(cached)"), ("absent", "missing", ""),
        ("empty", "?", "[no test files]"), ("build", "FAIL", "[build failed]"),
        ("noRun", "ok", "0.001s [no tests to run]")]:
    row = f"{status}\t@{gate}\t{suffix}\n" if suffix else ""
    check(name, base + row, expected + [f"::warning::race-cost {gate} {status} unavailable"])
check("limits", base + f"ok\t@{gate}\t750.000s\nok\t@other\t1051.000s\n",
      expected + [f"race-cost {gate} ok 750.000s 50.0% of 1500s",
                  "race-cost other ok 1051.000s 70.1% of 1500s",
                  "::warning::race-cost other above 70%"])
