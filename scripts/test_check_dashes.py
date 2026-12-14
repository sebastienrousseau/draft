#!/usr/bin/env python3
# SPDX-FileCopyrightText: 2026 Sebastien Rousseau
# SPDX-License-Identifier: MIT OR Apache-2.0
"""Tests for check-dashes.py, run by `make docs-lint`."""
import importlib.util
import tempfile
import unittest
from pathlib import Path

spec = importlib.util.spec_from_file_location("check_dashes", Path(__file__).with_name("check-dashes.py"))
cd = importlib.util.module_from_spec(spec)
spec.loader.exec_module(cd)

DASH = "—"


class Findings(unittest.TestCase):
    def test_an_em_dash_is_found_with_its_line(self):
        self.assertEqual(cd.findings("a.md", "ok\nnot ok " + DASH + " here\n"), ["a.md:2: em dash (U+2014)"])

    def test_clean_text_passes(self):
        self.assertEqual(cd.findings("a.md", "a hyphen - and an en dash – are fine\n"), [])

    def test_code_blocks_count_too(self):
        self.assertEqual(len(cd.findings("a.md", "```\n# x " + DASH + " y\n```\n")), 1)


class Unreleased(unittest.TestCase):
    CHANGELOG = (
        "# Changelog\n\n## [Unreleased]\n\n- new " + DASH + " entry\n\n"
        "## [0.0.58] - 2026-12-08\n\n- released " + DASH + " entry\n"
    )

    def test_only_the_unreleased_section_is_checked(self):
        # Released sections stay as they were released.
        self.assertEqual(cd.unreleased_findings("CHANGELOG.md", self.CHANGELOG), ["CHANGELOG.md:5: em dash (U+2014)"])

    def test_no_unreleased_section_is_clean(self):
        self.assertEqual(cd.unreleased_findings("CHANGELOG.md", "# Changelog\n\n## [0.0.1]\n\n- x " + DASH + "\n"), [])


class Run(unittest.TestCase):
    def tree(self, files):
        root = Path(tempfile.mkdtemp())
        for name, text in files.items():
            path = root / name
            path.parent.mkdir(parents=True, exist_ok=True)
            path.write_text(text, encoding="utf-8")
        return root

    def test_a_dash_in_scope_fails_and_its_fix_passes(self):
        root = self.tree({"README.md": "x " + DASH + " y\n", "AGENTS.md": "", "CHANGELOG.md": "", "docs/a/b.md": "ok\n"})
        self.assertEqual(cd.run(root), ["README.md:1: em dash (U+2014)"])
        (root / "README.md").write_text("x: y\n", encoding="utf-8")
        self.assertEqual(cd.run(root), [])

    def test_docs_are_checked_recursively(self):
        root = self.tree({"README.md": "", "AGENTS.md": "", "CHANGELOG.md": "", "docs/adr/0001.md": DASH + "\n"})
        self.assertEqual(cd.run(root), ["docs/adr/0001.md:1: em dash (U+2014)"])

    def test_files_out_of_scope_are_not_checked(self):
        root = self.tree({"README.md": "", "AGENTS.md": "", "CHANGELOG.md": "", "SECURITY.md": DASH + "\n"})
        self.assertEqual(cd.run(root), [])


if __name__ == "__main__":
    unittest.main()
