#!/usr/bin/env python3
# SPDX-FileCopyrightText: 2026 Sebastien Rousseau
# SPDX-License-Identifier: MIT OR Apache-2.0
"""Fail on an em dash (U+2014) in the prose the house style governs.

The checked set is README.md, AGENTS.md, every Markdown file under docs/,
and the [Unreleased] section of CHANGELOG.md. Released changelog sections
stay as they were released: rewriting them would change what a reader of an
old release was told. A comma, colon, parentheses or a spaced hyphen says
the same thing.

Run with `make docs-lint`, which is the same command CI runs.
"""
import re
import sys
from pathlib import Path

DASH = "—"
FILES = ("README.md", "AGENTS.md")
RELEASE = re.compile(r"^## \[")


def findings(name: str, text: str, first_line: int = 1) -> list[str]:
    """Each line of text holding an em dash, as name:line."""
    return [
        f"{name}:{n}: em dash (U+2014)"
        for n, line in enumerate(text.splitlines(), first_line)
        if DASH in line
    ]


def unreleased_findings(name: str, text: str) -> list[str]:
    """Findings in the changelog's [Unreleased] section only."""
    lines = text.splitlines()
    start = next((i for i, l in enumerate(lines) if l.startswith("## [Unreleased]")), None)
    if start is None:
        return []
    end = next((i for i in range(start + 1, len(lines)) if RELEASE.match(lines[i])), len(lines))
    return findings(name, "\n".join(lines[start:end]), start + 1)


def run(root: Path) -> list[str]:
    found: list[str] = []
    for name in FILES:
        found += findings(name, (root / name).read_text(encoding="utf-8"))
    for path in sorted((root / "docs").rglob("*.md")):
        found += findings(path.relative_to(root).as_posix(), path.read_text(encoding="utf-8"))
    found += unreleased_findings("CHANGELOG.md", (root / "CHANGELOG.md").read_text(encoding="utf-8"))
    return found


def main() -> int:
    found = run(Path(__file__).resolve().parent.parent)
    for f in found:
        print(f)
    if found:
        print(f"{len(found)} line(s) with an em dash; use a comma, colon, parentheses or a spaced hyphen")
        return 1
    print("no em dashes in README.md, AGENTS.md, docs/ or the [Unreleased] changelog")
    return 0


if __name__ == "__main__":
    sys.exit(main())
