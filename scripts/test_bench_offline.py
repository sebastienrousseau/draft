#!/usr/bin/env python3
# SPDX-FileCopyrightText: 2026 Sebastien Rousseau
# SPDX-License-Identifier: MIT OR Apache-2.0
"""Tests for bench-offline.py's parsing and table, which need no model."""
import importlib.util
import unittest
from pathlib import Path

spec = importlib.util.spec_from_file_location("bench", Path(__file__).with_name("bench-offline.py"))
bench = importlib.util.module_from_spec(spec)
spec.loader.exec_module(bench)


class Parsing(unittest.TestCase):
    def test_claims_line_marks_the_end_of_extraction(self):
        self.assertIsNone(bench.claims_counts("  reading 12 sections\n"))
        self.assertEqual(bench.claims_counts("  ✓ verified 131 claim(s), dropped 51\n"), (131, 51))

    def test_footprint_reads_the_named_figure(self):
        text = "  phys_footprint: 5859 MB\n  phys_footprint_peak: 6012 MB\n"
        self.assertEqual(bench.footprint_mb(text), 5859)
        self.assertEqual(bench.footprint_mb(text, "phys_footprint_peak"), 6012)
        self.assertEqual(bench.footprint_mb("no such process"), 0)

    def test_free_and_swap(self):
        self.assertEqual(bench.free_percent("System-wide memory free percentage: 6%"), 6)
        self.assertIsNone(bench.free_percent(""))
        self.assertEqual(bench.swap_used_mb("vm.swapusage: total = 3072.00M  used = 2894.25M  free = 177.75M"), 2894)
        self.assertIsNone(bench.swap_used_mb(""))

    def test_missing_models_only_for_ollama_cells(self):
        pulled = {"qwen3.5:4b"}
        self.assertEqual(bench.missing_models(bench.CELLS["baseline"], pulled), [])
        self.assertEqual(bench.missing_models(bench.CELLS["gemma4b"], pulled), ["gemma3:4b"])
        self.assertEqual(bench.missing_models(bench.CELLS["online"], set()), [])
        self.assertEqual(bench.missing_models({"DRAFT_ENGINE": "ollama", "DRAFT_MODEL": "m"}, {"m:latest"}), [])

    def test_every_offline_cell_runs_on_ollama(self):
        for name in bench.OFFLINE_CELLS:
            self.assertEqual(bench.CELLS[name]["DRAFT_ENGINE"], "ollama", name)
        self.assertNotIn("online", bench.OFFLINE_CELLS)


class Table(unittest.TestCase):
    def test_a_row_per_cell_with_papers_side_by_side(self):
        rows = [
            {"cell": "baseline", "paper": "a", "secs": 2740, "verified": 72, "dropped": 22,
             "peak_mb": 5859, "min_free_pct": 6, "max_swap_mb": 2894},
            {"cell": "baseline", "paper": "b", "secs": 2393, "verified": 218, "dropped": 45,
             "peak_mb": 5964, "min_free_pct": 7, "max_swap_mb": 2902},
            {"cell": "gemma4b", "paper": "a", "secs": None, "verified": None, "dropped": None,
             "peak_mb": 5606, "min_free_pct": 10, "max_swap_mb": 5563},
            {"cell": "online", "paper": "b", "secs": 106, "verified": 342, "dropped": 79,
             "peak_mb": None, "min_free_pct": None, "max_swap_mb": None},
        ]
        lines = bench.table(rows).splitlines()
        self.assertEqual(lines[2], "| baseline | 2,740; 2,393 | 72, 22; 218, 45 | 5,859; 5,964 | 6% | 2,902 |")
        self.assertEqual(lines[3], "| gemma4b | failed; not run | none; not run | 5,606; not run | 10% | 5,563 |")
        self.assertEqual(lines[4], "| online | not run; 106 | not run; 342, 79 | not run; n/a | n/a | n/a |")
        self.assertIn("Papers, in order: a, b.", bench.table(rows))


class Arguments(unittest.TestCase):
    def test_unknown_cell_and_no_paper_are_refused(self):
        with self.assertRaises(SystemExit):
            bench.main(["--cells", "nope", "a.pdf"])
        with self.assertRaises(SystemExit):
            bench.main([])


if __name__ == "__main__":
    unittest.main()
