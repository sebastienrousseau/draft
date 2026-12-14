#!/usr/bin/env python3
# SPDX-FileCopyrightText: 2026 Sebastien Rousseau
# SPDX-License-Identifier: MIT OR Apache-2.0
"""Run changed gate packages at 100% mutation efficacy, rejecting timeouts."""
import argparse
import json
import os
from pathlib import Path
import subprocess

GREMLINS = "github.com/go-gremlins/gremlins/cmd/gremlins@v0.6.0"


def select_packages(paths, allowed):
    """Select changed gate code, its tests and fixtures, or all on module drift."""
    if {"go.mod", "go.sum"}.intersection(paths):
        return list(allowed)
    selected = set()
    for path in paths:
        if not (path.endswith(".go") or "/testdata/" in path):
            continue
        owners = [package for package in allowed if path.startswith(package[2:] + "/")]
        if owners:
            selected.add(max(owners, key=len))
    return [package for package in allowed if package in selected]


def campaign_base(package, paths, base):
    """Test-only and module changes must retest existing production mutants."""
    if {"go.mod", "go.sum"}.intersection(paths):
        return None
    production = [path for path in paths if path.endswith(".go") and not path.endswith("_test.go")]
    return base if any(str(Path(path).parent) == package[2:] for path in production) else None


def report_problems(report):
    """Only an actual kill or a non-compiling mutant is a resolved mutant."""
    problems = []
    total = 0
    for file in report["files"]:
        for mutation in file["mutations"]:
            if mutation["status"] in ("SKIPPED", "NOT VIABLE"):
                continue
            total += 1
            if mutation["status"] not in ("KILLED", "NOT VIABLE"):
                problems.append(f"{file['file_name']}:{mutation['line']}: {mutation['status']}")
    return problems if total else ["no mutants were tested"]


def run_package(package, report, base=None):
    """Rerun a timed-out campaign once with a longer limit; never accept it."""
    environment = os.environ.copy()
    # Gremlins v0.6.0 builds the single argument "-cpu 1", which Go
    # passes to the test binary as an unknown flag. That startup failure
    # is falsely reported as a kill. Set the runtime limit without it.
    environment["GOMAXPROCS"] = "1"
    environment["GOFLAGS"] = (environment.get("GOFLAGS", "") + " -count=1").strip()
    # Gremlins reports package-relative filenames. Its git diff must use
    # those same paths or it silently skips every changed mutant.
    count = int(environment.get("GIT_CONFIG_COUNT", "0"))
    environment["GIT_CONFIG_COUNT"] = str(count + 1)
    environment[f"GIT_CONFIG_KEY_{count}"] = "diff.relative"
    environment[f"GIT_CONFIG_VALUE_{count}"] = "true"
    report = report.resolve()
    package_dir = Path(package).resolve()
    for coefficient in (1, 10):
        report.unlink(missing_ok=True)
        command = ["go", "run", GREMLINS, "unleash", str(package_dir),
                   "--workers", "4",
                   "--threshold-efficacy", "100", "--threshold-mcover", "100",
                   "--timeout-coefficient", str(coefficient), "--output", str(report)]
        if base is not None:
            command.extend(["--diff", base])
        result = subprocess.run(command, env=environment, cwd=package_dir, check=False)
        if not report.exists():
            print(f"{package}: mutation tool produced no report")
            return 1
        data = json.loads(report.read_text(encoding="utf-8"))
        problems = report_problems(data)
        for problem in problems:
            print(f"{package}: {problem}")
        if coefficient == 1 and any("TIMED OUT" in problem for problem in problems):
            print(f"{package}: rerunning timed-out mutants with timeout coefficient 10")
            continue
        return 1 if result.returncode or problems else 0
    return 1


def changed_paths(base):
    """Read the complete PR range, including deletions and renamed gate files."""
    revision = subprocess.check_output(
        ["git", "rev-parse", "--verify", "--end-of-options", base + "^{commit}"], text=True
    ).strip()
    output = subprocess.check_output(
        ["git", "diff", "--name-only", "--no-renames", "-z", revision + "...HEAD"]
    )
    return [path for path in output.decode().split("\0") if path]


def main():
    """Run every selected package, or say why no gate package changed."""
    parser = argparse.ArgumentParser(description=__doc__)
    mode = parser.add_mutually_exclusive_group(required=True)
    mode.add_argument("--base")
    mode.add_argument("--full", action="store_true")
    parser.add_argument("--out", type=Path, default=Path(".gen/mutation-pr"))
    args = parser.parse_args()
    target = "mutation-full-packages" if args.full else "mutation-packages"
    allowed = subprocess.check_output(["make", "--no-print-directory", target], text=True).split()
    paths = [] if args.full else changed_paths(args.base)
    selected = allowed if args.full else select_packages(paths, allowed)
    if not selected:
        print("mutation: no gate code, tests, fixtures or module requirements changed")
        return 0
    args.out.mkdir(parents=True, exist_ok=True)
    for package in selected:
        report = args.out / (package[2:].replace("/", "-") + ".json")
        if run_package(package, report, campaign_base(package, paths, args.base)):
            return 1
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
