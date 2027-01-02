#!/usr/bin/env python3
# SPDX-FileCopyrightText: 2026 Sebastien Rousseau
# SPDX-License-Identifier: MIT OR Apache-2.0
"""Validate and package Draft's shared skills without installing agent tools."""
import argparse
import hashlib
import json
import re
import subprocess
from pathlib import Path

LAYOUTS = {"agy": "skills", "claude": "skills", "codex": ".agents/skills", "cursor": ".cursor/skills", "gemini": ".gemini/skills"}
JOBS = ("draft-article", "draft-check", "draft-factcheck", "draft-review")
FIELDS = {"name", "description", "license", "compatibility", "metadata"}


def read_source(root, relative):
    """Read bounded regular sources, refusing symlinks at every component."""
    path = root
    for part in Path(relative).parts:
        path = path / part
        if path.is_symlink():
            raise ValueError(f"symlinked package source: {relative}")
    if not path.is_file() or path.stat().st_size > 64 * 1024:
        raise ValueError(f"missing, nonregular or oversized package source: {relative}")
    return path.read_bytes()


def header_value(value, plain=False):
    """Our authored YAML subset uses JSON strings or plain kebab-case names."""
    if plain and re.fullmatch(r"[a-z][a-z0-9]*(?:-[a-z0-9]+)*", value):
        return value
    try:
        decoded = json.loads(value)
    except (ValueError, TypeError) as error:
        raise ValueError("frontmatter needs a plain name or JSON-quoted string") from error
    if not isinstance(decoded, str) or any(ord(c) < 32 for c in decoded):
        raise ValueError("frontmatter values must be single-line strings")
    return decoded


def header_entry(line, in_metadata, fields, metadata):
    """Reject ambiguous or agent-specific fields before storing a value."""
    key, separator, value = line.strip().partition(":")
    if not separator or not re.fullmatch(r"[a-z][a-z0-9-]*", key):
        raise ValueError("invalid frontmatter field")
    nested = line.startswith("  ")
    target = metadata if nested else fields
    if key in target or (nested and not in_metadata):
        raise ValueError("duplicate or misplaced frontmatter field")
    if not nested and key not in FIELDS:
        raise ValueError(f"agent-specific or unknown shared field: {key}")
    store_header_field(key, value, nested, target, fields, metadata)
    return in_metadata if nested else key == "metadata"


def store_header_field(key, value, nested, target, fields, metadata):
    if key == "metadata" and not nested:
        if value.strip():
            raise ValueError("metadata must be a flat string map")
        fields[key] = metadata
    else:
        target[key] = header_value(value.strip(), plain=key == "name" and not nested)


def skill_header(text):
    """Check the small shared subset; never evaluate YAML tags or aliases."""
    lines = text.splitlines()
    if not lines or lines[0] != "---" or "---" not in lines[1:]:
        raise ValueError("skill must open with delimited frontmatter")
    end = lines.index("---", 1)
    fields, metadata = {}, {}
    in_metadata = False
    for line in lines[1:end]:
        in_metadata = header_entry(line, in_metadata, fields, metadata)
    return fields, "\n".join(lines[end + 1:])


def validate_skill(name, raw):
    """Keep shared content portable and retain draft maturity until measured."""
    text = raw.decode("utf-8")
    fields, body = skill_header(text)
    if fields.get("name") != name or len(name) > 64:
        raise ValueError(f"skill name differs from its directory: {name}")
    description = fields.get("description", "")
    if not description.strip() or len(description) > 1024:
        raise ValueError(f"missing or oversized skill description: {name}")
    if fields.get("metadata", {}).get("maturity") != "draft":
        raise ValueError("new skills require draft maturity until measured uplift")
    validate_skill_body(name, body)


def validate_skill_body(name, body):
    """Bound activation cost and reject agent-specific command expansion."""
    if len(body.splitlines()) > 500 or len(body.encode()) > 20_000 or not body.strip():
        raise ValueError(f"missing or oversized skill body: {name}")
    if "CLAUDE_SKILL_DIR" in body or "```!" in body or "!`" in body:
        raise ValueError(f"agent-specific command expansion in shared skill: {name}")


def source_identity(root):
    """Describe the actual tree, including unreleased and modified sources."""
    def git(*args):
        result = subprocess.run(["git", "-C", str(root), *args], capture_output=True, text=True, check=False)
        return result.stdout.strip() if result.returncode == 0 else ""
    if git("rev-parse", "--show-toplevel") != str(root):
        return None, None
    return git("rev-parse", "HEAD") or None, bool(git("status", "--porcelain", "--untracked-files=normal"))


def package_version(root, commit, dirty):
    """Derive release identity from the citation, adding honest development data."""
    citation = read_source(root, "CITATION.cff").decode("utf-8")
    versions = re.findall(r"^version: ([0-9]+\.[0-9]+\.[0-9]+)$", citation, re.M)
    if len(versions) != 1:
        raise ValueError("citation must contain one release version")
    version = versions[0]
    if commit is not None:
        tagged = subprocess.run(["git", "-C", str(root), "rev-parse", "--verify", f"refs/tags/v{version}^{{commit}}"], capture_output=True, text=True, check=False)
        if tagged.returncode == 0 and tagged.stdout.strip() == commit and not dirty:
            return version
    return version + "-dev." + ("g" + commit[:12] if commit else "unversioned") + (".dirty" if dirty else "")


def plugin_manifest(root, version):
    """Only the reviewed MCP declaration enters a generated Claude plugin."""
    manifest = json.loads(read_source(root, "plugin/manifest.json"))
    keys = {"name", "description", "author", "homepage", "repository", "license", "mcpServers"}
    server = {"draft": {"command": "draft", "args": ["serve", "--root", "."]}}
    if set(manifest) != keys or manifest["name"] != "draft" or manifest["mcpServers"] != server:
        raise ValueError("unexpected plugin fields, hooks or MCP command")
    return json_bytes(dict(manifest, version=version))


def json_bytes(value):
    return (json.dumps(value, indent=2, sort_keys=True) + "\n").encode("utf-8")


def package_files(root, agent):
    """Validate every source before creating any output directory."""
    if agent not in LAYOUTS:
        raise ValueError(f"unknown agent: {agent}")
    directory = root / "skills"
    if directory.is_symlink() or not directory.is_dir() or {p.name for p in directory.iterdir() if p.name != ".DS_Store"} != set(JOBS):
        raise ValueError("the shared skill set must contain exactly the four documented jobs")
    files = {}
    for name in JOBS:
        raw = read_source(root, f"skills/{name}/SKILL.md")
        validate_skill(name, raw)
        files[f"{LAYOUTS[agent]}/{name}/SKILL.md"] = raw
    for name in ("LICENSE-MIT", "LICENSE-APACHE"):
        files[name] = read_source(root, name)
    commit, dirty = source_identity(root)
    version = package_version(root, commit, dirty)
    manifest = plugin_manifest(root, version)
    files["README.md"] = read_source(root, "plugin/README.md")
    files.update(agent_configuration(root, agent, manifest))
    inventory = {"schema": 1, "agent": agent, "version": version, "maturity": "draft", "source_commit": commit, "source_dirty": dirty,
                 "sha256": {name: hashlib.sha256(raw).hexdigest() for name, raw in sorted(files.items())}}
    files["draft-agent-package.json"] = json_bytes(inventory)
    return files



def agent_configuration(root, agent, manifest):
    """Translate the source manifest to the host's native loader layout."""
    license_text = read_source(root, "plugin/manifest.json.license")
    if agent == "claude":
        return {".claude-plugin/plugin.json": manifest,
                ".claude-plugin/plugin.json.license": license_text}
    if agent == "agy":
        native = json.loads(manifest)
        servers = native.pop("mcpServers")
        return {".antigravity-plugin/plugin.json": json_bytes(native),
                ".antigravity-plugin/plugin.json.license": license_text,
                "mcp_config.json": json_bytes({"mcpServers": servers}),
                "mcp_config.json.license": license_text}
    return {}


def package(root, destination, agent):
    """Build a new agent directory without changing existing configuration."""
    root, destination = Path(root).resolve(), Path(destination)
    files = package_files(root, agent)
    destination.mkdir(parents=True, exist_ok=False, mode=0o700)
    for relative, raw in files.items():
        path = destination / relative
        path.parent.mkdir(parents=True, exist_ok=True)
        with path.open("xb") as output:
            output.write(raw)
    return destination


def main(argv=None):
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--root", type=Path, default=Path(__file__).resolve().parents[1])
    parser.add_argument("--agent", choices=LAYOUTS, required=True)
    mode = parser.add_mutually_exclusive_group(required=True)
    mode.add_argument("--out", type=Path)
    mode.add_argument("--check", action="store_true")
    args = parser.parse_args(argv)
    try:
        if args.check:
            files = package_files(args.root.resolve(), args.agent)
            print(f"{args.agent}: four draft skills validated; {len(files)} package files")
        else:
            print(package(args.root, args.out, args.agent))
    except (OSError, ValueError) as error:
        parser.exit(1, f"agent package: {error}\n")


if __name__ == "__main__":
    main()
