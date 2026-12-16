#!/usr/bin/env python3
# SPDX-FileCopyrightText: 2026 Sebastien Rousseau
# SPDX-License-Identifier: MIT OR Apache-2.0
"""Generate distribution recipes from authenticated release material."""
import argparse
import hashlib
import importlib.util
import io
import json
import re
import subprocess
import sys
import tarfile
import tempfile
from pathlib import Path, PurePosixPath

ROOT = Path(__file__).resolve().parents[1]
ACTION_SPEC = importlib.util.spec_from_file_location("recipe_action", Path(__file__).with_name("action.py"))
action = importlib.util.module_from_spec(ACTION_SPEC)
ACTION_SPEC.loader.exec_module(action)

PLATFORMS = ("darwin_amd64", "darwin_arm64", "linux_amd64", "linux_arm64")
MAX_ARCHIVE_BYTES = 64 << 20
MAX_MEMBER_BYTES = 16 << 20
MAX_TREE_BYTES = 128 << 20
MAX_MEMBERS = 4096


def version_string(version):
    if not re.fullmatch(r"[0-9]+\.[0-9]+\.[0-9]+", version):
        raise ValueError("recipe version must be an exact release version")
    return version


def checksum_entries(text, version):
    version_string(version)
    if len(text) > 256 * 1024:
        raise ValueError("release checksum manifest is oversized")
    entries = {}
    for line in text.splitlines():
        fields = line.split()
        if len(fields) != 2:
            raise ValueError("checksum entries need exactly a digest and filename")
        digest, name = fields
        if not re.fullmatch(r"[0-9a-f]{64}", digest) or name in entries:
            raise ValueError("invalid or duplicate release digest")
        entries[name] = digest
    result = {}
    for platform in PLATFORMS:
        name = f"draft_{version}_{platform}.tar.gz"
        if name not in entries:
            raise ValueError("release lacks a required Unix archive")
        result[platform] = entries[name]
    return result


def source_fields(source):
    patterns = {"commit": r"[0-9a-f]{40}", "sha256": r"[0-9a-f]{64}",
                "directory": r"[A-Za-z0-9][A-Za-z0-9_.-]*", "go": r"[0-9]+\.[0-9]+\.[0-9]+"}
    if set(source) != set(patterns):
        raise ValueError("source metadata needs exactly the reviewed fields")
    for name, pattern in patterns.items():
        if not isinstance(source[name], str) or not re.fullmatch(pattern, source[name]):
            raise ValueError("unsafe source metadata: " + name)
    return {"COMMIT": source["commit"], "SOURCE_SHA": source["sha256"],
            "SOURCE_DIR": source["directory"], "GO": source["go"]}


def render(path, values):
    if path.is_symlink() or not path.is_file() or path.stat().st_size > 64 * 1024:
        raise ValueError("template must be a bounded regular file")
    text = path.read_text()
    for name in re.findall(r"@@([A-Z_0-9]+)@@", text):
        if name not in values:
            raise ValueError("unrecognised template field: " + name)
        text = text.replace("@@" + name + "@@", values[name])
    if "@@" in text:
        raise ValueError("unresolved template field")
    return text.encode()


def recipes(root, version, manifest, source):
    values = {"VERSION": version_string(version), **source_fields(source)}
    values.update({name.upper(): value for name, value in checksum_entries(manifest, version).items()})
    files = {"brew/draft.rb": render(root / "pkg/brew/draft.rb.in", values),
             "aur/PKGBUILD": render(root / "pkg/aur/PKGBUILD.in", values)}
    inventory = {"schema": 1, "version": version, "source": source,
                 "sha256": {name: hashlib.sha256(raw).hexdigest() for name, raw in files.items()}}
    files["distribution.json"] = (json.dumps(inventory, indent=2, sort_keys=True) + "\n").encode()
    return files


def member_path(member, prefix):
    path = PurePosixPath(member.name)
    parts = path.parts
    if path.is_absolute() or ".." in parts or not parts:
        raise ValueError("unsafe source archive path")
    if prefix and parts[0] != prefix:
        raise ValueError("source archive has multiple roots")
    return "/".join(parts[1:] if prefix else parts)


def archive_files(data, prefix):
    if len(data) > MAX_ARCHIVE_BYTES:
        raise ValueError("source archive is oversized")
    files, total = {}, 0
    with tarfile.open(fileobj=io.BytesIO(data), mode="r:*") as source:
        for member in source:
            name = member_path(member, prefix)
            if member.isdir():
                continue
            if not member.isfile() or not 0 <= member.size <= MAX_MEMBER_BYTES:
                raise ValueError("source archive has a link, special file or oversized member")
            if not name or name in files:
                raise ValueError("source archive repeats a member")
            total += member.size
            if total > MAX_TREE_BYTES or len(files) >= MAX_MEMBERS:
                raise ValueError("source archive exceeds its extraction budget")
            raw = source.extractfile(member).read()
            files[name] = (hashlib.sha256(raw).hexdigest(), bool(member.mode & 0o111))
    return files


def source_archive(data, trusted, version, commit):
    with tarfile.open(fileobj=io.BytesIO(data), mode="r:*") as source:
        first = next(iter(source), None)
        if first is None:
            raise ValueError("source archive is empty")
        directory = PurePosixPath(first.name).parts[0]
    if archive_files(data, directory) != archive_files(trusted, ""):
        raise ValueError("source archive differs from the signed tag's complete file tree")
    with tarfile.open(fileobj=io.BytesIO(trusted), mode="r:*") as source:
        citation = source.extractfile("CITATION.cff").read().decode()
        module = source.extractfile("go.mod").read().decode()
    if re.findall(r"^version: ([0-9.]+)$", citation, re.M) != [version_string(version)]:
        raise ValueError("source citation does not match the release")
    floor = re.findall(r"^go ([0-9]+\.[0-9]+(?:\.[0-9]+)?)$", module, re.M)
    if len(floor) != 1:
        raise ValueError("source must declare one minimum Go version")
    minimum = floor[0] + (".0" if floor[0].count(".") == 1 else "")
    return {"commit": commit, "sha256": hashlib.sha256(data).hexdigest(),
            "directory": directory, "go": minimum}


def write_files(destination, files):
    if set(files) != {"brew/draft.rb", "aur/PKGBUILD", "distribution.json"}:
        raise ValueError("unexpected generated recipe file")
    destination.mkdir(mode=0o700, parents=True, exist_ok=False)
    for name, raw in files.items():
        path = destination / name
        path.parent.mkdir(parents=True, exist_ok=True)
        with path.open("xb") as output:
            output.write(raw)


def bounded_file(path, limit):
    if path.is_symlink() or not path.is_file() or path.stat().st_size > limit:
        raise ValueError("release input must be a bounded regular file: " + str(path))
    return path


def authenticate_release(root, directory, version):
    tag = "v" + version_string(version)
    subprocess.run(["git", "verify-tag", tag], cwd=root, check=True)
    commit = subprocess.check_output(["git", "rev-parse", tag + "^{}"], cwd=root, text=True).strip()
    if not re.fullmatch(r"[0-9a-f]{40}", commit):
        raise ValueError("signed tag has no exact commit target")
    manifest = bounded_file(directory / "checksums.txt", 256 * 1024).read_bytes()
    bundle = bounded_file(directory / "checksums.txt.sigstore.json", 1 << 20).read_bytes()
    checksum_entries(manifest.decode(), version)
    # Verify and parse the same private snapshot even if the supplied files
    # change while the external verifier is running.
    with tempfile.TemporaryDirectory(prefix="draft-recipe-proof-") as temporary:
        proof = Path(temporary)
        (proof / "checksums.txt").write_bytes(manifest)
        (proof / "bundle.json").write_bytes(bundle)
        identity = f"https://github.com/{action.REPOSITORY}/.github/workflows/release.yml@refs/tags/{tag}"
        subprocess.run(["cosign", "verify-blob", "--bundle", str(proof / "bundle.json"),
                        "--certificate-identity", identity, "--certificate-oidc-issuer",
                        "https://token.actions.githubusercontent.com", str(proof / "checksums.txt")], check=True)
        for platform in PLATFORMS:
            artifact = bounded_file(directory / f"draft_{version}_{platform}.tar.gz", 128 << 20)
            action.verify_checksum(artifact, proof / "checksums.txt")
    trusted = subprocess.check_output(["git", "archive", "--format=tar", commit], cwd=root)
    return commit, trusted, manifest.decode()


def main(argv):
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--version", required=True)
    parser.add_argument("--release-dir", type=Path, required=True)
    parser.add_argument("--source", type=Path, required=True)
    parser.add_argument("--out", type=Path, required=True)
    args = parser.parse_args(argv)
    try:
        supplied = bounded_file(args.source, 64 << 20).read_bytes()
        commit, trusted, manifest = authenticate_release(ROOT, args.release_dir, args.version)
        source = source_archive(supplied, trusted, args.version, commit)
        write_files(args.out, recipes(ROOT, args.version, manifest, source))
    except (OSError, ValueError, tarfile.TarError, subprocess.CalledProcessError) as error:
        print(str(error), file=sys.stderr)
        return 1
    print("Generated authenticated distribution recipes in " + str(args.out))
    return 0


if __name__ == "__main__":
    sys.exit(main(sys.argv[1:]))
