#!/usr/bin/env python3
# SPDX-FileCopyrightText: 2026 Sebastien Rousseau
# SPDX-License-Identifier: MIT OR Apache-2.0
"""Tests for cover-gate.py, run by `make check`."""
import importlib.util
import io
import os
import tempfile
import unittest
from contextlib import redirect_stdout
from pathlib import Path

spec = importlib.util.spec_from_file_location("cover_gate", Path(__file__).with_name("cover-gate.py"))
cg = importlib.util.module_from_spec(spec)
spec.loader.exec_module(cg)

M = "github.com/sebastienrousseau/draft"


def profile(*blocks: str) -> str:
    return "mode: set\n" + "\n".join(blocks) + "\n"


class Uncovered(unittest.TestCase):
    def test_code_that_all_ran_is_covered(self):
        self.assertEqual(cg.uncovered(profile(f"{M}/a/a.go:1.1,2.2 3 1", f"{M}/a/a.go:3.1,4.2 2 1")), ([], 5, 5))

    def test_one_unrun_statement_in_thousands_fails(self):
        # 1 in 2,000 rounds to 100.0% in `go tool cover`; the gate must still see it.
        got = cg.uncovered(profile(f"{M}/a/a.go:1.1,2.2 1999 1", f"{M}/pdf/formats.go:84.2,84.33 1 0"))
        self.assertEqual(got, ([f"{M}/pdf/formats.go:84.2,84.33"], 1999, 2000))

    def test_demos_and_c2patest_are_excluded(self):
        got = cg.uncovered(profile(f"{M}/a/a.go:1.1,2.2 1 1", f"{M}/examples/x/main.go:1.1,2.2 5 0", f"{M}/internal/c2pa/c2patest/t.go:1.1,2.2 5 0"))
        self.assertEqual(got, ([], 1, 1))

    def test_a_block_without_statements_has_nothing_to_run(self):
        self.assertEqual(cg.uncovered(profile(f"{M}/a/a.go:1.1,2.2 1 1", f"{M}/pipeline/events.go:114.17,114.17 0 0")), ([], 1, 1))

    def test_a_block_any_line_runs_counts_as_run(self):
        for order in ((" 2 0", " 2 4"), (" 2 4", " 2 0")):
            with self.subTest(order=order):
                self.assertEqual(cg.uncovered(profile(*(f"{M}/a/a.go:1.1,2.2" + o for o in order))), ([], 2, 2))


class Main(unittest.TestCase):
    def run_main(self, text: str) -> tuple[int, str]:
        with tempfile.NamedTemporaryFile("w", suffix=".out", delete=False) as f:
            f.write(text)
        self.addCleanup(os.unlink, f.name)
        out = io.StringIO()
        with redirect_stdout(out):
            code = cg.main(["cover-gate.py", f.name])
        return code, out.getvalue()

    def test_passes_when_everything_runs(self):
        code, out = self.run_main(profile(f"{M}/a/a.go:1.1,2.2 3 1"))
        self.assertEqual((code, out), (0, "coverage (excluding examples): 3 of 3 statements\n"))

    def test_fails_and_names_the_block(self):
        code, out = self.run_main(profile(f"{M}/a/a.go:1.1,2.2 3 1", f"{M}/a/a.go:5.1,6.2 1 0"))
        self.assertEqual(code, 1)
        self.assertIn(f"not run by any test: {M}/a/a.go:5.1,6.2", out)

    def test_an_empty_profile_fails(self):
        self.assertEqual(self.run_main("mode: set\n")[0], 1)

    def test_a_missing_argument_is_a_usage_error(self):
        self.assertEqual(cg.main(["cover-gate.py"]), 2)


if __name__ == "__main__":
    unittest.main()
