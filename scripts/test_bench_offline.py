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

    def test_extraction_cost_line(self):
        self.assertEqual(bench.extraction_cost("x\n  · extraction: 22 call(s), 61,000 input token(s), 9000 output token(s)\n"),
                         (22, 61000, 9000))
        self.assertEqual(bench.extraction_cost("· extraction: 3 call(s), tokens not reported"), (3, None, None))
        self.assertEqual(bench.extraction_cost("nothing yet"), (None, None, None))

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

    def test_local_server_cells_are_opt_in_and_point_at_their_server(self):
        for name, (url, pattern) in bench.LOCAL_SERVERS.items():
            self.assertNotIn(name, bench.OFFLINE_CELLS)
            self.assertEqual(bench.CELLS[name], {"DRAFT_ENGINE": "api:local", "DRAFT_LOCAL_URL": url})
            self.assertTrue(pattern)
        self.assertEqual(bench.LOCAL_SERVERS["omlx"][0], "http://127.0.0.1:8000/v1")

    def test_a_local_cell_takes_the_servers_model_or_is_skipped(self):
        env, why = bench.local_cell("omlx", None, lambda url: None)
        self.assertIsNone(env)
        self.assertIn("no server answering at http://127.0.0.1:8000/v1", why)
        env, why = bench.local_cell("llamacpp", "http://127.0.0.1:9000/v1", lambda url: "qwen3.5-4b-q4")
        self.assertEqual(env, {"DRAFT_ENGINE": "api:local", "DRAFT_LOCAL_URL": "http://127.0.0.1:9000/v1",
                               "DRAFT_LOCAL_MODEL": "qwen3.5-4b-q4"})
        self.assertEqual(why, "")

    def test_first_model_reads_v1_models(self):
        self.assertEqual(bench.first_model('{"data":[{"id":"a"},{"id":"b"}]}'), "a")
        self.assertIsNone(bench.first_model('{"data":[]}'))
        self.assertIsNone(bench.first_model("not json"))

    def test_budget_cells_run_their_model_under_a_third(self):
        for name, model in bench.BUDGET_MODELS.items():
            self.assertNotIn(name, bench.OFFLINE_CELLS)
            self.assertEqual(bench.CELLS[name], {"DRAFT_ENGINE": "ollama", "DRAFT_MODEL": model,
                                                 "DRAFT_MEMORY_BUDGET": "1/3", "DRAFT_NUM_CTX": "4096"})
        self.assertEqual(bench.missing_models(bench.CELLS["llama3b"], {"llama3.2:3b"}), [])
        rows = [{"cell": "qwen08", "paper": "a", "secs": None, "verified": None, "dropped": None, "guard_stopped": True}]
        self.assertIn("| qwen08 | stopped by the guard |", bench.table(rows))

    def test_a_cells_memory_is_its_servers(self):
        self.assertEqual(bench.process_pattern("baseline"), bench.OLLAMA_RUNNERS)
        self.assertEqual(bench.process_pattern("online"), bench.OLLAMA_RUNNERS)
        self.assertEqual(bench.rss_mb("  787728\n"), 769)
        self.assertEqual(bench.rss_mb(""), 0)
        self.assertEqual(bench.process_pattern("llamacpp"), "llama-server")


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
            {"cell": "omlx", "paper": "a", "secs": 1000, "verified": 80, "dropped": 20, "calls": 22,
             "in_tokens": 61000, "out_tokens": 9000, "peak_mb": 4100, "min_free_pct": 20, "max_swap_mb": 0},
        ]
        lines = bench.table(rows).splitlines()
        self.assertEqual(lines[2], "| baseline | 2,740; 2,393 | 72, 22; 218, 45 | n/a; n/a | n/a; n/a | n/a; n/a | 5,859; 5,964 | 6% | 2,902 |")
        self.assertEqual(lines[3], "| gemma4b | failed; not run | none; not run | n/a; not run | n/a; not run | n/a; not run | 5,606; not run | 10% | 5,563 |")
        self.assertEqual(lines[4], "| online | not run; 106 | not run; 342, 79 | not run; n/a | not run; n/a | not run; n/a | not run; n/a | n/a | n/a |")
        self.assertEqual(lines[5], "| omlx | 1,000; not run | 80, 20; not run | 22; not run | 61,000, 9,000; not run | 9.0; not run | 4,100; not run | 20% | 0 |")
        self.assertIn("Papers, in order: a, b.", bench.table(rows))


class Arguments(unittest.TestCase):
    def test_unknown_cell_and_no_paper_are_refused(self):
        with self.assertRaises(SystemExit):
            bench.main(["--cells", "nope", "a.pdf"])
        with self.assertRaises(SystemExit):
            bench.main([])


if __name__ == "__main__":
    unittest.main()
