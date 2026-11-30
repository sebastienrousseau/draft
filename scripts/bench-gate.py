#!/usr/bin/env python3
# SPDX-FileCopyrightText: 2026 Sebastien Rousseau
# SPDX-License-Identifier: MIT OR Apache-2.0
"""Fail a pull request whose benchmarks are slower, by package.

Reads `benchstat -format csv base.txt head.txt` and fails when any package's
geomean of time, bytes or allocations per operation is more than THRESHOLD
worse than the base. One benchmark that is slower on a busy runner does
not fail the build; a package that is slower across its benchmarks does.
v0.0.53 shipped faithfulness checks seven times slower, which this catches,
because the job was not required and its per-benchmark rule was noisy.

  benchstat -format csv base.txt head.txt | python3 scripts/bench-gate.py
"""
import sys

THRESHOLD = 20.0  # percent
METRICS = ("sec/op", "B/op", "allocs/op")


def regressions(csv_text: str, threshold: float = THRESHOLD) -> list[str]:
    """The package geomeans worse than threshold percent, as messages."""
    out, pkg, metric = [], "", ""
    for line in csv_text.splitlines():
        if line.startswith("pkg: "):
            pkg = line[5:].strip()
            continue
        cells = line.split(",")
        if len(cells) > 1 and cells[0] == "" and cells[1] in METRICS:
            metric = cells[1]
            continue
        if cells[0] == "geomean" and len(cells) > 5:
            delta = cells[5].strip()
            if delta.startswith("+") and delta.endswith("%") and float(delta[1:-1]) > threshold:
                out.append(f"{pkg}: geomean {metric} is {delta} worse than the base (limit +{threshold:g}%)")
    return out


def main() -> int:
    found = regressions(sys.stdin.read())
    for f in found:
        print("performance regression:", f)
    if not found:
        print(f"no package is more than {THRESHOLD:g}% slower, larger or more allocating than the base")
    return 1 if found else 0


if __name__ == "__main__":
    sys.exit(main())
