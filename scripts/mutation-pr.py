#!/usr/bin/env python3
# SPDX-FileCopyrightText: 2026 Sebastien Rousseau
# SPDX-License-Identifier: MIT OR Apache-2.0
"""Run changed gate packages at 100% mutation efficacy, rejecting timeouts."""
import argparse
import json
import os
import re
import subprocess
import tempfile
from pathlib import Path

GREMLINS = "github.com/go-gremlins/gremlins/cmd/gremlins@v0.6.0"
TIMEOUT_COEFFICIENTS = (3, 10, 30)
CI_WORKERS = 4
LOCAL_WORKERS = 2
# Each of its mutants runs the whole module's tests, so its changed files are
# shared between CI jobs one by one; every other package goes to one job whole.
SHARED_PACKAGE = "./cmd/draft"
# What a changed line of it costs, next to one of another package: 1.6 and 0.5
# seconds in the jobs of 2026-12-30.
SHARED_COST = 3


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


def production_changed(package, paths):
    """Whether a non-test Go file directly in package changed."""
    production = [path for path in paths if path.endswith(".go") and not path.endswith("_test.go")]
    return any(str(Path(path).parent) == package[2:] for path in production)


def campaign_base(package, paths, base, full=None):
    """Test-only and module changes must retest existing production mutants.

    Only in the packages the nightly campaign holds whole (full). The rest
    are mutation-tested on changed lines alone: gremlins cannot map their
    constants and case expressions to coverage, so a whole-package run
    reports NOT COVERED mutants no test can reach.
    """
    if full is not None and package not in full:
        return base
    if {"go.mod", "go.sum"}.intersection(paths):
        return None
    return base if production_changed(package, paths) else None


def part_of(value):
    """Read "2/5" as the second of five parts."""
    match = re.fullmatch(r"([1-9]\d*)/([1-9]\d*)", value)
    if not match or not 2 <= int(match[2]) or int(match[1]) > int(match[2]):
        raise argparse.ArgumentTypeError(f"want a part such as 1/5, of two or more, not {value!r}")
    return int(match[1]), int(match[2])


def owners(parts, packages, files):
    """The part that tests each package, and each of the shared package's files.

    packages and files give the changed lines of each. The dearest goes first,
    always to the part with the least to do so far.
    """
    cost = dict(packages) | {path: SHARED_COST * lines for path, lines in files.items()}
    load = {number: 0 for number in range(1, parts + 1)}
    owner = {}
    for name in sorted(cost, key=lambda item: (-cost[item], item)):
        owner[name] = min(load, key=lambda number: (load[number], number))
        load[owner[name]] += cost[name] + 1
    return owner


def share_of(part, selected, lines):
    """The packages of a part, and the shared package's files it leaves out.

    lines gives each package's changed lines by file. Only what another part was
    given is left out, so a file nobody was given is tested by every part that
    tests the shared package, and one part always does.
    """
    index, parts = part
    files = lines.get(SHARED_PACKAGE, {})
    whole = {package: sum(lines[package].values()) for package in selected if package != SHARED_PACKAGE}
    owner = owners(parts, whole, files)
    packages = [package for package in whole if owner[package] == index]
    elsewhere = sorted(Path(path).name for path in files if owner[path] != index)
    if SHARED_PACKAGE in selected and (index in {owner[path] for path in files} or not files and index == 1):
        packages.append(SHARED_PACKAGE)
    return packages, elsewhere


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


def mutation_workers(environment):
    """Four workers on CI, two elsewhere, or what MUTATION_WORKERS says.

    Each worker compiles and tests its own copy of the module, which four
    at once make too much for a laptop with 8 GB of memory.
    """
    value = environment.get("MUTATION_WORKERS", "")
    if not value:
        return CI_WORKERS if environment.get("CI") == "true" else LOCAL_WORKERS
    # gremlins reads 0 as one worker per CPU, so it is refused too.
    if not value.isdecimal() or int(value) < 1:
        raise SystemExit(f"MUTATION_WORKERS must be a whole number of at least 1, not {value!r}")
    return int(value)


def mutation_command(package, package_dir, report, coefficient, base, exclude=()):
    """Select the owning tests even for a command declared as package main."""
    command = ["go", "run", GREMLINS, "unleash", str(package_dir),
               "--workers", str(mutation_workers(os.environ)),
               "--threshold-efficacy", "100", "--threshold-mcover", "100",
               "--timeout-coefficient", str(coefficient), "--output", str(report)]
    # v0.6.0 infers a test import path by matching the package name to
    # an ancestor directory. package main in cmd/draft never matches,
    # so it otherwise tests the module root, which has no CLI tests.
    # Integration mode keeps the changed CLI mutants but runs the
    # complete suite, including their actual owning package.
    if package == "./cmd/draft":
        command.append("--integration")
    for name in exclude:
        command.extend(["--exclude-files", f"^{re.escape(name)}$"])
    if base is not None:
        command.extend(["--diff", base])
    return command


def retry_mutation_timeout(coefficient, problems):
    return coefficient in TIMEOUT_COEFFICIENTS[:-1] and any("TIMED OUT" in problem for problem in problems)


def run_package(package, report, base=None, whole=True, exclude=()):
    """Rerun with bounded longer limits; a timeout is never accepted as a kill."""
    environment = os.environ.copy()
    # Gremlins v0.6.0 builds the single argument "-cpu 1", which Go
    # passes to the test binary as an unknown flag. That startup failure
    # is falsely reported as a kill. Set the runtime limit without it.
    environment["GOMAXPROCS"] = "1"
    # Integration runs every package; allow two packages to make progress
    # independently while each test runtime retains the single-CPU cap.
    environment["GOFLAGS"] = (environment.get("GOFLAGS", "") + " -count=1 -p=2").strip()
    # Gremlins reports package-relative filenames. Its git diff must use
    # those same paths or it silently skips every changed mutant.
    # Its diff parser treats each hunk as one contiguous addition range.
    # Context can merge separate edits and silently omit the later ones.
    git_config = {"diff.relative": "true", "diff.context": "0", "diff.interHunkContext": "0"}
    count = int(environment.get("GIT_CONFIG_COUNT", "0"))
    for offset, (key, value) in enumerate(git_config.items()):
        environment[f"GIT_CONFIG_KEY_{count + offset}"] = key
        environment[f"GIT_CONFIG_VALUE_{count + offset}"] = value
    environment["GIT_CONFIG_COUNT"] = str(count + len(git_config))
    report = report.resolve()
    package_dir = Path(package).resolve()
    for coefficient in TIMEOUT_COEFFICIENTS:
        report.unlink(missing_ok=True)
        command = mutation_command(package, package_dir, report, coefficient, base, exclude)
        result = subprocess.run(command, env=environment, cwd=package_dir, check=False)
        if not report.exists():
            print(f"{package}: mutation tool produced no report")
            return 1
        data = json.loads(report.read_text(encoding="utf-8"))
        problems = report_problems(data)
        if base is not None and problems == ["no mutants were tested"]:
            if not whole:
                print(f"{package}: no changed-line mutants")
                return 0
            print(f"{package}: no changed-line mutants; testing the full package")
            return run_package(package, report)
        for problem in problems:
            print(f"{package}: {problem}")
        if retry_mutation_timeout(coefficient, problems):
            following = TIMEOUT_COEFFICIENTS[TIMEOUT_COEFFICIENTS.index(coefficient) + 1]
            print(f"{package}: rerunning timed-out mutants with timeout coefficient {following}")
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


def changed_lines(base, package):
    """Lines added to each non-test Go file directly in package since base."""
    output = subprocess.check_output(
        ["git", "diff", "--numstat", "--no-renames", "-z", base + "...HEAD", "--", package], text=True)
    rows = [row.split("\t") for row in output.split("\0") if row]
    return {path: int(added) for added, _, path in rows if production_changed(package, [path])}


def self_test(out):
    """Prove that losing an assertion yields survivors, then restore it."""
    out.mkdir(parents=True, exist_ok=True)
    with tempfile.TemporaryDirectory(prefix="draft-mutation-probe-") as directory:
        root = Path(directory)
        (root / "go.mod").write_text("module example.com/draft-mutation-probe\n\ngo 1.26\n")
        (root / "probe.go").write_text("package probe\nfunc Positive(n int) bool { return n > 0 }\n")
        test = root / "probe_test.go"
        weak = 'package probe\nimport "testing"\nvar sink bool\nfunc TestPositive(t *testing.T) { for _, n := range []int{-1, 0, 1} { sink = Positive(n) } }\n'
        strong = 'package probe\nimport "testing"\nfunc TestPositive(t *testing.T) { for _, n := range []int{-1, 0, 1} { if Positive(n) != (n == 1) { t.Fatalf("wrong verdict for %d", n) } } }\n'
        test.write_text(weak)
        weak_report = out / "self-test-weak.json"
        failed = run_package(str(root), weak_report)
        if not weak_report.exists():
            return 1
        data = json.loads(weak_report.read_text())
        statuses = [m["status"] for f in data["files"] for m in f["mutations"]]
        if not failed or "LIVED" not in statuses or any(status not in ("LIVED", "KILLED", "NOT VIABLE") for status in statuses):
            print("mutation self-test: a missing assertion did not produce real survivors")
            return 1
        test.write_text(strong)
        if run_package(str(root), out / "self-test-strong.json"):
            return 1
    print("mutation self-test: missing assertion rejected; restored assertion kills every mutant")
    return 0


def main():
    """Run every selected package, or say why no gate package changed."""
    parser = argparse.ArgumentParser(description=__doc__)
    mode = parser.add_mutually_exclusive_group(required=True)
    mode.add_argument("--base")
    mode.add_argument("--full", action="store_true")
    mode.add_argument("--self-test", action="store_true")
    parser.add_argument("--out", type=Path, default=Path(".gen/mutation-pr"))
    parser.add_argument("--part", type=part_of, help="with --base, run part I of N, as 2/5")
    args = parser.parse_args()
    if args.part and not args.base:
        parser.error("--part needs --base")
    if args.self_test:
        return self_test(args.out.resolve())
    target = "mutation-full-packages" if args.full else "mutation-packages"
    allowed = subprocess.check_output(["make", "--no-print-directory", target], text=True).split()
    paths = [] if args.full else changed_paths(args.base)
    selected = allowed if args.full else select_packages(paths, allowed)
    elsewhere = []
    if args.part:
        lines = {package: changed_lines(args.base, package) for package in selected}
        selected, elsewhere = share_of(args.part, selected, lines)
    if not selected:
        print("mutation: no gate code, tests, fixtures or module requirements changed")
        return 0
    full = allowed if args.full else subprocess.check_output(
        ["make", "--no-print-directory", "mutation-full-packages"], text=True).split()
    args.out.mkdir(parents=True, exist_ok=True)
    # A package that fails must not hide the next one: each hidden failure
    # costs another push to find.
    failed = []
    for package in selected:
        report = args.out / (package[2:].replace("/", "-") + ".json")
        # gremlins v0.6.0 tests every mutant of a package the diff does
        # not touch, so a changed-line package with no changed code is
        # skipped here rather than handed an empty diff.
        if package not in full and not production_changed(package, paths):
            print(f"{package}: no changed production code")
            continue
        base = campaign_base(package, paths, args.base, full)
        exclude = ()
        if args.part and package == SHARED_PACKAGE:
            exclude = elsewhere
            print(f"{package}: part {args.part[0]} of {args.part[1]}, leaving out {', '.join(exclude) or 'nothing'}")
        if run_package(package, report, base, whole=package in full, exclude=exclude):
            failed.append(package)
    if failed:
        print(f"mutation: failed in {', '.join(failed)}")
        return 1
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
