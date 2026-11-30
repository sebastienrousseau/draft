#!/usr/bin/env python3
# SPDX-FileCopyrightText: 2026 Sebastien Rousseau
# SPDX-License-Identifier: MIT OR Apache-2.0
"""Tests for bench-gate.py, run by `make check`."""
import importlib.util
import unittest
from pathlib import Path

spec = importlib.util.spec_from_file_location("bench_gate", Path(__file__).with_name("bench-gate.py"))
bg = importlib.util.module_from_spec(spec)
spec.loader.exec_module(bg)

CSV = """goos: linux
pkg: github.com/sebastienrousseau/draft/validate
,base.txt,,head.txt,,,
,sec/op,CI,sec/op,CI,vs base,P
Faithfulness-4,0.00024,1%,0.00178,2%,+643.00%,p=0.002 n=8
Errors-4,0.0001,1%,0.0001,1%,~,p=0.9 n=8
geomean,0.00015,,0.00042,,+172.50%,

,base.txt,,head.txt,,,
,allocs/op,CI,allocs/op,CI,vs base,P
Faithfulness-4,25,0%,5287,0%,+21048.00%,p=0.002 n=8
geomean,25,,5287,,+19.90%,

pkg: github.com/sebastienrousseau/draft/claims
,base.txt,,head.txt,,,
,sec/op,CI,sec/op,CI,vs base,P
Parse-4,0.00001,9%,0.000017,15%,+86.54%,p=0.002 n=6
Other-4,0.00001,9%,0.000008,15%,-30.00%,p=0.002 n=6
geomean,0.00001,,0.0000105,,+5.00%,
"""


class GateTest(unittest.TestCase):
    def test_a_slower_package_fails_and_a_noisy_benchmark_does_not(self):
        found = bg.regressions(CSV)
        self.assertEqual(found, ["github.com/sebastienrousseau/draft/validate: geomean sec/op is +172.50% worse than the base (limit +20%)"])

    def test_the_threshold_is_exclusive_and_improvements_pass(self):
        self.assertEqual(bg.regressions(CSV, threshold=172.5), [])
        self.assertEqual(len(bg.regressions(CSV, threshold=19)), 2)
        self.assertEqual(bg.regressions("pkg: x\n,a,,b,,,\n,sec/op,CI,sec/op,CI,vs base,P\ngeomean,1,,0.5,,-50.00%,\n"), [])
        self.assertEqual(bg.regressions("geomean,1\n"), [])


if __name__ == "__main__":
    unittest.main()
