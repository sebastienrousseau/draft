#!/usr/bin/env python3
# SPDX-FileCopyrightText: 2026 Sebastien Rousseau
# SPDX-License-Identifier: MIT OR Apache-2.0
"""Fail when any statement outside the demos is never run by a test.

Reads a `go test -coverprofile` file and lists every block with statements
and no hits. The gate used to compare `go tool cover`'s total, which is
rounded to one decimal: up to one statement in two thousand could go unrun
and still read 100.0%. internal/pdf sat at 99.9% on CI that way, unseen.

  go test -coverprofile=coverage.out ./... && python3 scripts/cover-gate.py coverage.out
"""
import re
import sys

# The demos are programs to read, and c2patest is a helper for other tests.
EXCLUDED = re.compile(r"/examples/|/c2patest")
BLOCK = re.compile(r"^(\S+:\d+\.\d+,\d+\.\d+) (\d+) (\d+)$")


def uncovered(profile: str) -> tuple[list[str], int, int]:
    """The unrun blocks in source order, and the statements run and in all.

    A block can appear more than once when packages share it, so it counts
    as run if any line says so.
    """
    stmts: dict[str, int] = {}
    hits: dict[str, int] = {}
    for line in profile.splitlines():
        m = BLOCK.match(line)
        if not m or EXCLUDED.search(m[1]):
            continue
        block, n, count = m[1], int(m[2]), int(m[3])
        stmts[block] = n
        hits[block] = max(hits.get(block, 0), count)
    unrun = [b for b in stmts if stmts[b] > 0 and hits[b] == 0]
    total = sum(stmts.values())
    return unrun, total - sum(stmts[b] for b in unrun), total


def main(argv: list[str]) -> int:
    if len(argv) != 2:
        print("usage: cover-gate.py coverage.out", file=sys.stderr)
        return 2
    with open(argv[1], encoding="utf-8") as f:
        unrun, run, total = uncovered(f.read())
    if total == 0:
        print("coverage: the profile holds no statements", file=sys.stderr)
        return 1
    print(f"coverage (excluding examples): {run} of {total} statements")
    for block in unrun:
        print("not run by any test:", block)
    return 1 if unrun else 0


if __name__ == "__main__":
    sys.exit(main(sys.argv))
