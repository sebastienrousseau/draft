#!/usr/bin/env python3
# SPDX-FileCopyrightText: 2026 Sebastien Rousseau
# SPDX-License-Identifier: MIT OR Apache-2.0
"""Mutation selection and timeout handling, run by make check."""
import importlib.util
import json
import tempfile
import unittest
from pathlib import Path
from unittest.mock import patch

spec = importlib.util.spec_from_file_location("mutation_pr", Path(__file__).with_name("mutation-pr.py"))
mp = importlib.util.module_from_spec(spec)
spec.loader.exec_module(mp)


class SelectionTest(unittest.TestCase):
    def test_changed_gate_code_tests_and_fixtures_are_selected(self):
        allowed = ["./claims", "./engine", "./refs", "./refs/resolve", "./internal/pdf"]
        paths = ["engine/class.go", "engine/session_test.go", "claims/testdata/corpus/a.json", "refs/resolve/fetch.go", "internal/pdf/reader_observation.go"]
        self.assertEqual(mp.select_packages(paths, allowed), ["./claims", "./engine", "./refs/resolve", "./internal/pdf"])
        self.assertEqual(mp.select_packages(["README.md", "cmd/draft/main.go"], allowed), [])
        self.assertEqual(mp.select_packages(["engine/README.md"], allowed), [])

    def test_dependency_changes_select_every_gate_package(self):
        allowed = ["./claims", "./engine"]
        for name in ("go.mod", "go.sum"):
            self.assertEqual(mp.select_packages([name], allowed), allowed)

    def test_test_only_changes_retest_the_whole_owning_package(self):
        self.assertIsNone(mp.campaign_base("./claims", ["claims/claims_test.go"], "base"))
        self.assertIsNone(mp.campaign_base("./claims", ["claims/testdata/a.json"], "base"))
        self.assertIsNone(mp.campaign_base("./claims", ["go.mod"], "base"))
        self.assertEqual(mp.campaign_base("./claims", ["claims/claims.go", "claims/claims_test.go"], "base"), "base")

    def test_changed_line_packages_are_never_campaigned_whole(self):
        # engine, pipeline, internal/pdf and cmd/draft are outside the
        # nightly full campaign: gremlins cannot map mutants in their
        # constants and case expressions to coverage, so a whole-package
        # run fails on NOT COVERED whatever the tests do.
        full = ["./claims"]
        for paths in (["go.mod"], ["engine/acp_test.go"], ["engine/testdata/a.json"], ["engine/acp.go"]):
            self.assertEqual(mp.campaign_base("./engine", paths, "base", full), "base", paths)
        self.assertIsNone(mp.campaign_base("./claims", ["go.mod"], "base", full))

    def test_a_changed_line_package_runs_only_when_its_code_changed(self):
        # gremlins v0.6.0 given --diff and no change in a package tests
        # every mutant in it, so the skip must happen before gremlins runs.
        self.assertFalse(mp.production_changed("./engine", ["go.mod"]))
        self.assertFalse(mp.production_changed("./engine", ["engine/acp_test.go", "engine/testdata/a.json"]))
        self.assertFalse(mp.production_changed("./engine", ["engine/sub/x.go"]))
        self.assertTrue(mp.production_changed("./engine", ["engine/acp.go"]))


class PartsTest(unittest.TestCase):
    lines = {"cmd/draft/queue.go": 482, "cmd/draft/walk.go": 151, "cmd/draft/main.go": 41, "cmd/draft/a+b.go": 41, "cmd/draft/review.go": 0}

    selected = ["./claims", "./engine", "./refs", "./cmd/draft"]
    changed = {"./claims": {}, "./engine": {"engine/acp.go": 300, "engine/run.go": 166}, "./refs": {"refs/split.go": 711}, "./cmd/draft": lines}

    def test_every_package_and_file_is_tested_by_exactly_one_part(self):
        for parts in (2, 3, 5, 9):
            packages, files = [], []
            for index in range(1, parts + 1):
                mine, elsewhere = mp.share_of((index, parts), self.selected, self.changed)
                packages += [name for name in mine if name != "./cmd/draft"]
                if "./cmd/draft" in mine:
                    files += [name for name in self.lines if Path(name).name not in elsewhere]
                else:
                    self.assertEqual(len(elsewhere), len(self.lines), "a part without the package leaves every file out")
            self.assertEqual(sorted(packages), sorted(self.selected[:3]), parts)
            self.assertEqual(sorted(files), sorted(self.lines), parts)

    def test_the_dearest_work_does_not_share_its_part(self):
        mine, elsewhere = mp.share_of((1, 3), self.selected, self.changed)
        self.assertEqual((mine, elsewhere), (["./cmd/draft"], ["a+b.go", "main.go", "review.go", "walk.go"]))
        self.assertEqual(mp.owners(3, {"./refs": 711}, {"cmd/draft/queue.go": 482, "cmd/draft/walk.go": 151}),
                         {"cmd/draft/queue.go": 1, "./refs": 2, "cmd/draft/walk.go": 3})

    def test_a_shared_package_without_counted_files_is_tested_once(self):
        tested = [index for index in (1, 2, 3) if "./cmd/draft" in mp.share_of((index, 3), ["./cmd/draft"], {"./cmd/draft": {}})[0]]
        self.assertEqual(tested, [1])
        self.assertEqual(mp.share_of((1, 2), ["./claims"], {"./claims": {}}), (["./claims"], []))

    def test_a_part_must_be_one_of_two_or_more(self):
        self.assertEqual(mp.part_of("2/5"), (2, 5))
        for bad in ("0/5", "6/5", "1/1", "2", "a/b", "2/5 "):
            with self.assertRaises(mp.argparse.ArgumentTypeError, msg=bad):
                mp.part_of(bad)

    def test_a_left_out_file_is_named_exactly(self):
        command = mp.mutation_command("./cmd/draft", Path("/p"), Path("/r"), 3, "base", ["a+b.go"])
        self.assertEqual(command[command.index("--exclude-files") + 1], "^a\\+b\\.go$")
        self.assertNotIn("--exclude-files", mp.mutation_command("./cmd/draft", Path("/p"), Path("/r"), 3, "base"))

    def test_only_production_lines_are_counted(self):
        with patch.object(mp.subprocess, "check_output", return_value="9\t1\tcmd/draft/queue.go\x007\t0\tcmd/draft/queue_test.go\x00"):
            self.assertEqual(mp.changed_lines("base", "./cmd/draft"), {"cmd/draft/queue.go": 9})

    def test_the_command_line_runs_only_its_part(self):
        ran = []

        def run(package, *_args, **kwargs):
            ran.append((package, kwargs["exclude"]))
            return 0

        def output(command, **_kwargs):
            if "--numstat" in command:
                return "9\t0\tcmd/draft/queue.go\x005\t0\tcmd/draft/walk.go\x00"
            return "./claims\n./cmd/draft"

        changed = ["claims/claims.go", "cmd/draft/queue.go", "cmd/draft/walk.go"]
        for part, want in (("1/3", [("./cmd/draft", ["walk.go"])]), ("2/3", [("./cmd/draft", ["queue.go"])]), ("3/3", [("./claims", ())])):
            ran.clear()
            with tempfile.TemporaryDirectory() as folder, \
                    patch.object(mp.subprocess, "check_output", side_effect=output), \
                    patch.object(mp, "changed_paths", return_value=changed), \
                    patch.object(mp, "run_package", side_effect=run), \
                    patch("sys.argv", ["mutation-pr.py", "--base", "b", "--part", part, "--out", folder]), \
                    patch("builtins.print"):
                self.assertEqual(mp.main(), 0)
            self.assertEqual(ran, want)


class WorkersTest(unittest.TestCase):
    def test_a_laptop_gets_fewer_workers_than_ci(self):
        self.assertEqual(mp.mutation_workers({}), 2)
        self.assertEqual(mp.mutation_workers({"CI": "false"}), 2)
        self.assertEqual(mp.mutation_workers({"CI": "true"}), 4)

    def test_an_explicit_count_wins_everywhere(self):
        self.assertEqual(mp.mutation_workers({"MUTATION_WORKERS": "1"}), 1)
        self.assertEqual(mp.mutation_workers({"CI": "true", "MUTATION_WORKERS": "3"}), 3)
        self.assertEqual(mp.mutation_workers({"MUTATION_WORKERS": ""}), 2)

    def test_an_unusable_count_is_refused(self):
        # gremlins reads 0 as one worker per CPU, the load this limits.
        for value in ("0", "-1", "many", "1.5"):
            with self.subTest(value=value), self.assertRaisesRegex(SystemExit, "MUTATION_WORKERS"):
                mp.mutation_workers({"MUTATION_WORKERS": value})

    def test_the_count_reaches_gremlins(self):
        with patch.dict(mp.os.environ, {"MUTATION_WORKERS": "1"}):
            command = mp.mutation_command("./claims", Path("claims"), Path("r.json"), 3, None)
        self.assertEqual(command[command.index("--workers") + 1], "1")


class ReportTest(unittest.TestCase):
    def report(self, status):
        return {"files": [{"file_name": "x.go", "mutations": [{"status": status, "line": 4, "column": 2}]}]}

    def test_timeout_is_not_a_kill_and_unknown_status_fails_closed(self):
        for status in ("TIMED OUT", "LIVED", "NOT COVERED", "NEW STATUS"):
            self.assertTrue(mp.report_problems(self.report(status)), status)
        for status in ("KILLED",):
            self.assertEqual(mp.report_problems(self.report(status)), [])
        self.assertTrue(mp.report_problems({"files": []}))

    def test_non_compiling_mutants_cannot_make_an_empty_campaign_pass(self):
        self.assertTrue(mp.report_problems(self.report("NOT VIABLE")))
        report = self.report("KILLED")
        report["files"][0]["mutations"].append({"status": "NOT VIABLE", "line": 5})
        self.assertEqual(mp.report_problems(report), [])

    def test_unchanged_mutants_are_skipped_but_an_empty_campaign_cannot_pass(self):
        report = self.report("KILLED")
        report["files"][0]["mutations"].append({"status": "SKIPPED", "line": 5, "column": 1})
        self.assertEqual(mp.report_problems(report), [])
        self.assertTrue(mp.report_problems(self.report("SKIPPED")))

    def test_go_test_receives_no_broken_cpu_argument(self):
        with tempfile.TemporaryDirectory() as directory:
            def run(command, **kwargs):
                self.assertNotIn("--test-cpu", command)
                self.assertEqual(kwargs["env"]["GOMAXPROCS"], "1")
                environment = kwargs["env"]
                git_config = {environment[f"GIT_CONFIG_KEY_{i}"]: environment[f"GIT_CONFIG_VALUE_{i}"]
                              for i in range(int(environment["GIT_CONFIG_COUNT"]))}
                self.assertEqual(git_config.get("diff.context"), "0")
                self.assertEqual(git_config.get("diff.interHunkContext"), "0")
                Path(command[command.index("--output") + 1]).write_text(json.dumps(self.report("KILLED")))
                return type("Result", (), {"returncode": 0})()
            with patch.object(mp.subprocess, "run", side_effect=run):
                self.assertEqual(mp.run_package("./claims", Path(directory) / "result.json"), 0)

    def test_cli_campaign_runs_integration_tests_for_package_main(self):
        with tempfile.TemporaryDirectory() as directory:
            def run(command, **_kwargs):
                self.assertIn("--integration", command)
                Path(command[command.index("--output") + 1]).write_text(json.dumps(self.report("KILLED")))
                return type("Result", (), {"returncode": 0})()
            with patch.object(mp.subprocess, "run", side_effect=run):
                self.assertEqual(mp.run_package("./cmd/draft", Path(directory) / "cli.json", "base"), 0)

    def test_git_keeps_nearby_edits_in_separate_hunks(self):
        real_run = mp.subprocess.run
        with tempfile.TemporaryDirectory() as directory:
            before, after = Path(directory) / "before.go", Path(directory) / "after.go"
            before.write_text("one\nsame\nthree\n")
            after.write_text("ONE\nsame\nTHREE\n")

            def run(command, **kwargs):
                result = real_run(["git", "diff", "--no-index", "--no-color", "--no-ext-diff", str(before), str(after)],
                                  cwd=directory, env=kwargs["env"], capture_output=True, text=True, check=False)
                self.assertEqual(result.returncode, 1)
                self.assertEqual(sum(line.startswith("@@") for line in result.stdout.splitlines()), 2)
                Path(command[command.index("--output") + 1]).write_text(json.dumps(self.report("KILLED")))
                return type("Result", (), {"returncode": 0})()

            with patch.object(mp.subprocess, "run", side_effect=run):
                self.assertEqual(mp.run_package("./claims", Path(directory) / "report.json", "base"), 0)

    def test_a_changed_line_package_without_changed_mutants_is_skipped(self):
        calls = []

        def run(command, **_kwargs):
            calls.append(command)
            Path(command[command.index("--output") + 1]).write_text(json.dumps({"files": []}))
            return type("Result", (), {"returncode": 0})()

        with tempfile.TemporaryDirectory() as directory, patch.object(mp.subprocess, "run", side_effect=run):
            self.assertEqual(mp.run_package("./engine", Path(directory) / "e.json", "base", whole=False), 0)
        self.assertEqual(len(calls), 1)
        self.assertIn("--diff", calls[0])


    def test_every_package_runs_before_a_failure_is_reported(self):
        packages, ran = ["./claims", "./refs", "./check"], []

        def run(package, *_args, **_kwargs):
            ran.append(package)
            return int(package == "./claims")

        with tempfile.TemporaryDirectory() as folder, \
                patch.object(mp.subprocess, "check_output", return_value="\n".join(packages)), \
                patch.object(mp, "run_package", side_effect=run), \
                patch("sys.argv", ["mutation-pr.py", "--full", "--out", folder]), \
                patch("builtins.print") as said:
            self.assertEqual(mp.main(), 1)
        self.assertEqual(ran, packages)
        self.assertIn("failed in ./claims", said.call_args.args[0])

    def test_timeout_retries_are_bounded_and_cannot_pass(self):
        with tempfile.TemporaryDirectory() as directory:
            report = Path(directory) / "result.json"
            calls = []

            def run(command, **_kwargs):
                calls.append(command)
                Path(command[command.index("--output") + 1]).write_text(json.dumps(self.report("TIMED OUT")))
                return type("Result", (), {"returncode": 0})()

            with patch.object(mp.subprocess, "run", side_effect=run):
                self.assertNotEqual(mp.run_package("./claims", report), 0)
            self.assertEqual([c[c.index("--timeout-coefficient") + 1] for c in calls], ["3", "10", "30"])

    def test_a_second_timeout_needs_an_observed_kill_at_the_longer_limit(self):
        with tempfile.TemporaryDirectory() as directory:
            calls = []

            def run(command, **_kwargs):
                status = "TIMED OUT" if len(calls) < 2 else "KILLED"
                calls.append(command)
                Path(command[command.index("--output") + 1]).write_text(json.dumps(self.report(status)))
                return type("Result", (), {"returncode": 0})()

            with patch.object(mp.subprocess, "run", side_effect=run):
                self.assertEqual(mp.run_package("./claims", Path(directory) / "result.json"), 0)
            self.assertEqual(len(calls), 3)

    def test_the_final_attempt_still_rejects_every_unresolved_status(self):
        for final in ("TIMED OUT", "LIVED", "NOT COVERED", "NEW STATUS"):
            with self.subTest(final=final), tempfile.TemporaryDirectory() as directory:
                calls = []

                def run(command, **_kwargs):
                    status = "TIMED OUT" if len(calls) < 2 else final
                    calls.append(command)
                    Path(command[command.index("--output") + 1]).write_text(json.dumps(self.report(status)))
                    return type("Result", (), {"returncode": 0})()

                with patch.object(mp.subprocess, "run", side_effect=run):
                    self.assertNotEqual(mp.run_package("./claims", Path(directory) / "result.json"), 0)
                self.assertEqual(len(calls), 3)

    def test_a_retry_must_actually_kill_the_mutant(self):
        with tempfile.TemporaryDirectory() as directory:
            calls = []

            def run(command, **_kwargs):
                status = "TIMED OUT" if not calls else "KILLED"
                calls.append(command)
                Path(command[command.index("--output") + 1]).write_text(json.dumps(self.report(status)))
                return type("Result", (), {"returncode": 0})()

            with patch.object(mp.subprocess, "run", side_effect=run):
                self.assertEqual(mp.run_package("./claims", Path(directory) / "result.json"), 0)
            self.assertEqual(len(calls), 2)


    def test_empty_diff_retests_the_full_package_and_checks_its_result(self):
        for full_status, expected in (("KILLED", 0), ("LIVED", 1), ("SKIPPED", 1)):
            with self.subTest(full_status=full_status), tempfile.TemporaryDirectory() as directory:
                calls = []
                report = Path(directory) / "result.json"

                def run(command, *, calls=calls, full_status=full_status, report=report, **_kwargs):
                    calls.append(command)
                    status = "SKIPPED" if "--diff" in command else full_status
                    report.write_text(json.dumps(self.report(status)))
                    return type("Result", (), {"returncode": 0})()

                with patch.object(mp.subprocess, "run", side_effect=run):
                    self.assertEqual(mp.run_package("./internal/datamark", report, "base"), expected)
                self.assertEqual(len(calls), 2)
                self.assertIn("--diff", calls[0])
                self.assertNotIn("--diff", calls[1])


if __name__ == "__main__":
    unittest.main()
