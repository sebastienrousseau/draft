# SPDX-FileCopyrightText: 2026 Sebastien Rousseau
# SPDX-License-Identifier: MIT OR Apache-2.0
"""Install an authenticated release and run the composite SARIF Action."""

import hashlib
import json
import os
import platform
import re
import shutil
import stat
import subprocess
import sys
import tarfile
import zipfile
from pathlib import Path
from urllib.parse import quote

REPOSITORY = "sebastienrousseau/draft"
SUFFIXES = {".md", ".tex", ".pdf"}


def capture(command, **kwargs):
    return subprocess.check_output(command, text=True, **kwargs)


def release_tag(value):
    tag = (
        value
        or capture(
            ["gh", "release", "view", "--repo", REPOSITORY, "--json", "tagName", "--jq", ".tagName"]
        ).strip()
    )
    tag = tag if tag.startswith("v") else "v" + tag
    if not re.fullmatch(r"v\d+\.\d+\.\d+", tag):
        raise ValueError("version must name an exact vMAJOR.MINOR.PATCH release")
    return tag


def archive_name(tag, system=None, machine=None):
    system = system or platform.system()
    machine = (machine or platform.machine()).lower()
    systems = {"Linux": "linux", "Darwin": "darwin", "Windows": "windows"}
    machines = {"x86_64": "amd64", "amd64": "amd64", "aarch64": "arm64", "arm64": "arm64"}
    if system not in systems or machine not in machines:
        raise ValueError("the Action supports Linux, macOS and Windows on amd64 or arm64")
    suffix = "zip" if system == "Windows" else "tar.gz"
    return f"draft_{tag[1:]}_{systems[system]}_{machines[machine]}.{suffix}"


def verify_checksum(archive, manifest):
    entries = [line.split() for line in manifest.read_text().splitlines()]
    matches = [row[0] for row in entries if len(row) == 2 and row[1] == archive.name]
    with archive.open("rb") as source:
        actual = hashlib.file_digest(source, "sha256").hexdigest()
    if len(matches) != 1 or matches[0] != actual:
        raise ValueError("archive must match exactly one entry in signed checksums")


def extract_binary(archive, destination):
    if archive.suffix == ".zip":
        return extract_zip(archive, destination)
    with tarfile.open(archive, "r:gz") as source:
        members = [item for item in source.getmembers() if item.name == "draft"]
        if len(members) != 1:
            raise ValueError("archive must contain exactly one draft binary")
        member = members[0]
        if not member.isfile() or not 0 < member.size <= 128 << 20:
            raise ValueError("draft must be a bounded regular file")
        path = destination / "draft"
        with source.extractfile(member) as reader, path.open("xb") as writer:
            shutil.copyfileobj(reader, writer)
    path.chmod(0o755)
    return path


def extract_zip(archive, destination):
    with zipfile.ZipFile(archive) as source:
        members = [item for item in source.infolist() if item.filename == "draft.exe"]
        if len(members) != 1:
            raise ValueError("archive must contain exactly one draft.exe binary")
        member = members[0]
        if stat.S_ISLNK(member.external_attr >> 16) or not 0 < member.file_size <= 128 << 20:
            raise ValueError("draft.exe must be a bounded regular file")
        path = destination / "draft.exe"
        with source.open(member) as reader, path.open("xb") as writer:
            shutil.copyfileobj(reader, writer)
    path.chmod(0o755)
    return path


def outputs(env, **values):
    with Path(env["GITHUB_OUTPUT"]).open("a") as output:
        for key, value in values.items():
            if "\n" in str(value) or "\r" in str(value):
                raise ValueError("Action output cannot contain a line break")
            output.write(f"{key}={value}\n")


def verified_download(destination, tag, name, require_provenance=True):
    destination.mkdir(mode=0o700)
    command = ["gh", "release", "download", tag, "--repo", REPOSITORY, "--dir", str(destination)]
    for pattern in [name, "checksums.txt", "checksums.txt.sigstore.json"]:
        command.extend(["--pattern", pattern])
    subprocess.run(command, check=True)
    identity = f"https://github.com/{REPOSITORY}/.github/workflows/release.yml@refs/tags/{tag}"
    subprocess.run(
        [
            "cosign",
            "verify-blob",
            "--bundle",
            str(destination / "checksums.txt.sigstore.json"),
            "--certificate-identity",
            identity,
            "--certificate-oidc-issuer",
            "https://token.actions.githubusercontent.com",
            str(destination / "checksums.txt"),
        ],
        check=True,
    )
    archive = destination / name
    verify_checksum(archive, destination / "checksums.txt")
    if require_provenance:
        subprocess.run(
            [
                "gh",
                "attestation",
                "verify",
                str(archive),
                "--repo",
                REPOSITORY,
                "--cert-identity",
                identity,
                "--source-ref",
                f"refs/tags/{tag}",
            ],
            check=True,
        )
    return archive


def install(destination, env):
    tag = release_tag(env.get("INPUT_VERSION", ""))
    archive = verified_download(destination, tag, archive_name(tag))
    binary = extract_binary(archive, destination)
    outputs(env, binary=binary, version=tag)


def native_package(destination, env):
    tag = release_tag(env.get("INPUT_VERSION", ""))
    archive = archive_name(tag)
    if "_darwin_" in archive:
        name = f"draft_{tag[1:]}_universal.pkg"
    elif "_linux_" in archive:
        name = archive.removesuffix("tar.gz") + "deb"
    else:
        raise ValueError("native packages are available on Linux and macOS")
    asset = verified_download(destination, tag, name, require_provenance=name.endswith(".pkg"))
    outputs(env, artifact=asset, version=tag)


def local_file(root, name):
    path = Path(name)
    if path.is_absolute() or ".." in path.parts or "\n" in name or "\r" in name:
        raise ValueError("inputs must be files inside the checked-out workspace")
    current = root
    for part in path.parts:
        current /= part
        if current.is_symlink():
            raise ValueError("symlink inputs are refused")
    if not current.is_file() or not current.resolve().is_relative_to(root.resolve()):
        raise ValueError("input must be a regular workspace file")
    return path.as_posix()


def manuscripts(root, env):
    explicit = env.get("INPUT_FILES", "")
    if explicit:
        names = explicit.splitlines()
    else:
        base, head = env.get("INPUT_BASE", ""), env.get("INPUT_HEAD", "")
        if not all(re.fullmatch(r"[a-fA-F0-9]{40}", ref) for ref in [base, head]):
            raise ValueError("base and head must be fetched 40-character commit SHAs")
        names = capture(
            ["git", "diff", "--name-only", "-z", "--diff-filter=ACMR", base, head, "--"], cwd=root
        ).split("\0")
    return list(
        dict.fromkeys(
            local_file(root, name) for name in names if Path(name).suffix.lower() in SUFFIXES
        )
    )


def boolean(env, key):
    value = env.get(key, "false")
    if value not in {"true", "false"}:
        raise ValueError(f"{key} must be true or false")
    return value == "true"


def check_command(binary, root, env, files):
    level = env.get("INPUT_FAIL_ON", "fabricated")
    if level not in {"fabricated", "unsupported", "any"}:
        raise ValueError("fail-on must be fabricated, unsupported or any")
    command = [str(binary), "check", "--sarif", "--fail-on", level]
    if not boolean(env, "INPUT_SUPPORT"):
        command.append("--no-support")
    if boolean(env, "INPUT_OFFLINE"):
        command.append("--offline")
    bib = env.get("INPUT_BIB", "")
    if bib:
        command.extend(["--bib", local_file(root, bib)])
    return command + ["--", *files]


def normalise_report(report):
    if report.get("version") != "2.1.0" or not report.get("runs"):
        raise ValueError("draft did not produce a SARIF 2.1.0 run")
    first = report["runs"][0]
    results = [result for run in report["runs"] for result in run["results"]]
    for result in results:
        for location in result.get("locations", []):
            artifact = location["physicalLocation"]["artifactLocation"]
            artifact["uri"] = quote(artifact["uri"], safe="/")
    first["results"] = results
    report["runs"] = [first]
    return report


def check_files(binary, root, report_path, env):
    files = manuscripts(root, env)
    command = check_command(binary, root, env, files)
    if not files:
        outputs(env, **{"exit-code": 0, "checked-files": 0})
        return
    child_env = {k: v for k, v in os.environ.items() if not k.startswith("DRAFT_")}
    child_env.update(
        DRAFT_NO_CONFIG="1",
        DRAFT_SHOW_LOGO="0",
        DRAFT_CACHE_DIR=str(report_path.with_suffix(".cache")),
    )
    if env.get("INPUT_MODEL"):
        child_env["DRAFT_MODEL"] = env["INPUT_MODEL"]
    with report_path.open("w") as output:
        result = subprocess.run(command, cwd=root, env=child_env, stdout=output, check=False)
    if result.returncode not in {0, 1, 3}:
        raise ValueError("draft check failed before producing a usable report")
    report = normalise_report(json.loads(report_path.read_text()))
    report_path.write_text(json.dumps(report) + "\n")
    outputs(
        env, **{"exit-code": result.returncode, "checked-files": len(files), "sarif": report_path}
    )


def main(argv, env):
    if argv[0] == "install":
        install(Path(argv[1]), env)
    elif argv[0] == "native":
        native_package(Path(argv[1]), env)
    elif argv[0] == "check":
        check_files(argv[1], Path(env["GITHUB_WORKSPACE"]), Path(argv[2]), env)
    else:
        raise ValueError("expected install, native or check")


if __name__ == "__main__":
    main(sys.argv[1:], os.environ)
