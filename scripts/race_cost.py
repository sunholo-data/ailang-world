import os
import re
import sys
from decimal import Decimal

path, limit = sys.argv[1:]
heavy = ("host/daemon", "cmd/ailang-worldd", "host/broker", "host/verifygate")
prefix = "github.com/sunholo-data/ailang-world/"
rows = {}
if path:
    try:
        with open(path, "rb") as stream:
            data = stream.read(os.fstat(stream.fileno()).st_size)
    except OSError:
        data = b""
    for line in data.decode(errors="replace").splitlines():
        fields = line.split()
        if len(fields) < 3 or fields[0] not in ("ok", "FAIL", "?"):
            continue
        status, pkg, duration = fields[:3]
        if pkg.startswith(prefix):
            rows[pkg[len(prefix):]] = (status, duration, len(fields))

for pkg in (*heavy, *sorted(rows.keys() - set(heavy))):
    status, sec, count = rows.get(pkg, ("missing", "", 0))
    if count != 3 or status == "?" or not re.fullmatch(r"[0-9]+(?:\.[0-9]+)?s", sec):
        if pkg in heavy:
            print(f"::warning::race-cost {pkg} {status} unavailable")
        continue
    seconds, bound = Decimal(sec[:-1]), Decimal(limit)
    high = seconds * 10 > bound * 7
    if pkg in heavy or high:
        print(f"race-cost {pkg} {status} {sec} {seconds*100/bound:.1f}% of {limit}s")
    if high:
        print(f"::warning::race-cost {pkg} above 70%")
    if pkg in heavy and seconds > 750:
        print(f"::warning::race-cost {pkg} above 750s (row 323e)")
