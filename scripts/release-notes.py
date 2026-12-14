#!/usr/bin/env python3
# SPDX-FileCopyrightText: 2026 Sebastien Rousseau
# SPDX-License-Identifier: MIT OR Apache-2.0
"""Compose a release's notes, and check a published release against them.

Every release must carry the same notes, in this order:

  ## Highlights ⭐️        2 to 4 bullets, written by hand
  ## What's Changed        each pull request merged since the last tag
  ## Checksums             the SHA-256 of every asset attached to the release
  **Full Changelog**: <compare link>

and be titled "draft <version>", without the "v". Only the highlights are
written by hand, in .github/release-highlights/<tag>.md; the rest is read
from git, the pull requests and the release's own assets, so it cannot be
out of date. 0.0.51 to 0.0.55 shipped with one-character notes because
nothing checked; `check` is that check.

  release-notes.py compose v0.0.56 > notes.md
  release-notes.py check v0.0.56

Both read GitHub with the gh CLI. The pure functions below take what gh
returned, so they are tested without the network.
"""
import json
import re
import subprocess
import sys
from pathlib import Path

PROJECT = "draft"
REPO = "sebastienrousseau/draft"
HIGHLIGHTS_DIR = Path(".github/release-highlights")
HIGHLIGHTS = "## Highlights ⭐️"
CHANGES = "## What's Changed"
CHECKSUMS = "## Checksums"
CHECKSUMS_INTRO = "SHA-256 of every asset attached to this release:"
BULLET = re.compile(r"^\* \*\*[^*]+\*\*: \S")
# A pull request reaches main as a merge commit or as one squashed commit
# whose subject ends in (#N), as GitHub writes it.
PR_REF = re.compile(r"^Merge pull request #(\d+) |\(#(\d+)\)$")
EM_DASH = "—"


def version_of(tag: str) -> str:
    return tag[1:] if tag.startswith("v") else tag


def title_of(tag: str) -> str:
    return f"{PROJECT} {version_of(tag)}"


def highlight_lines(text: str) -> list[str]:
    """The bullets of a highlights file: its non-blank lines."""
    return [line.rstrip() for line in text.splitlines() if line.strip()]


def change_lines(prs: list[dict]) -> list[str]:
    """One line per pull request, as GitHub's own notes write them."""
    return [f"* {p['title']} by @{p['author']} in {p['url']}" for p in prs]


def checksum_lines(assets: list[dict]) -> list[str]:
    """`<sha256>  <name>` for every asset, sorted by name. An asset GitHub
    has no digest for is an error: a checksum cannot be left out."""
    out = []
    for a in sorted(assets, key=lambda a: a["name"]):
        digest = (a.get("digest") or "").removeprefix("sha256:")
        if not re.fullmatch(r"[0-9a-f]{64}", digest):
            raise ValueError(f"asset {a['name']} has no SHA-256 digest")
        out.append(f"{digest}  {a['name']}")
    return out


def compose(tag: str, prev: str, highlights: str, prs: list[dict], assets: list[dict]) -> str:
    """The release notes for tag."""
    parts = [HIGHLIGHTS, "", *highlight_lines(highlights), "", CHANGES, *change_lines(prs), "",
             CHECKSUMS, "", CHECKSUMS_INTRO, "", "```text", *checksum_lines(assets), "```", "",
             f"**Full Changelog**: https://github.com/{REPO}/compare/{prev}...{tag}", ""]
    return "\n".join(parts)


def problems(tag: str, prev: str, name: str, body: str, prs: list[dict], assets: list[dict]) -> list[str]:
    """What is wrong with a published release, or nothing."""
    found = []
    if name != title_of(tag):
        found.append(f"title is {name!r}, want {title_of(tag)!r}")
    if EM_DASH in name or EM_DASH in body:
        found.append("the title or notes contain an em dash")
    found += section_problems(body)
    found += bullet_problems(body)
    for line in change_lines(prs):
        if line not in body:
            found.append(f"What's Changed lacks: {line}")
    try:
        for line in checksum_lines(assets):
            if line not in body:
                found.append(f"Checksums lack: {line}")
    except ValueError as err:
        found.append(str(err))
    link = f"**Full Changelog**: https://github.com/{REPO}/compare/{prev}...{tag}"
    if link not in body:
        found.append(f"the notes lack {link}")
    return found


def section_problems(body: str) -> list[str]:
    """The headings must all be there, in order."""
    at = [body.find(h) for h in (HIGHLIGHTS, CHANGES, CHECKSUMS)]
    found = [f"missing heading {h!r}" for h, i in zip((HIGHLIGHTS, CHANGES, CHECKSUMS), at) if i < 0]
    if not found and not at[0] < at[1] < at[2]:
        found.append("the headings are out of order")
    if CHECKSUMS_INTRO not in body:
        found.append(f"the checksums lack the line {CHECKSUMS_INTRO!r}")
    return found


def bullet_problems(body: str) -> list[str]:
    """The highlights must be 2 to 4 bullets of `* **Headline**: text`."""
    start = body.find(HIGHLIGHTS)
    end = body.find(CHANGES)
    if start < 0 or end < start:
        return []
    lines = highlight_lines(body[start + len(HIGHLIGHTS):end])
    bad = [line for line in lines if not BULLET.match(line)]
    found = [f"a highlight is not `* **Headline**: text`: {line[:60]!r}" for line in bad]
    if not 2 <= len(lines) <= 4:
        found.append(f"{len(lines)} highlights, want 2 to 4")
    return found


def merged_prs(subjects: list[str]) -> list[int]:
    """The pull requests named by first-parent commit subjects, given newest
    first as git lists them, returned oldest first and each once."""
    nums = []
    for subject in reversed(subjects):
        m = PR_REF.search(subject)
        if m and (n := int(m.group(1) or m.group(2))) not in nums:
            nums.append(n)
    return nums


# What follows reads git and GitHub.

def run(*args: str) -> str:
    return subprocess.run(args, capture_output=True, text=True, check=True).stdout


def previous_tag(tag: str) -> str:
    ordered = run("git", "tag", "--sort=v:refname", "--list", "v*").split()
    if tag not in ordered or ordered.index(tag) == 0:
        raise SystemExit(f"no tag before {tag}")
    return ordered[ordered.index(tag) - 1]


def gather(tag: str) -> tuple[str, list[dict], list[dict]]:
    prev = previous_tag(tag)
    # First parent only: the commits main itself gained, one per pull
    # request, not the commits inside a merged branch.
    subjects = run("git", "log", "--first-parent", "--format=%s", f"{prev}..{tag}").splitlines()
    prs = []
    for n in merged_prs(subjects):
        pr = json.loads(run("gh", "pr", "view", str(n), "-R", REPO, "--json", "title,author,url"))
        prs.append({"title": pr["title"], "author": pr["author"]["login"], "url": pr["url"]})
    release = json.loads(run("gh", "api", f"repos/{REPO}/releases/tags/{tag}"))
    return prev, prs, release["assets"]


def main(argv: list[str]) -> int:
    if len(argv) != 3 or argv[1] not in ("compose", "check"):
        print(__doc__.strip().splitlines()[0], file=sys.stderr)
        print("usage: release-notes.py compose|check <tag>", file=sys.stderr)
        return 2
    command, tag = argv[1], argv[2]
    prev, prs, assets = gather(tag)
    if command == "compose":
        path = HIGHLIGHTS_DIR / f"{tag}.md"
        if not path.exists():
            print(f"{path} is missing: write the 2 to 4 highlights for {tag} by hand", file=sys.stderr)
            return 1
        notes = compose(tag, prev, path.read_text(encoding="utf-8"), prs, assets)
        found = problems(tag, prev, title_of(tag), notes, prs, assets)
        if found:
            print("\n".join(found), file=sys.stderr)
            return 1
        sys.stdout.write(notes)
        return 0
    release = json.loads(run("gh", "release", "view", tag, "-R", REPO, "--json", "name,body"))
    found = problems(tag, prev, release["name"], release["body"], prs, assets)
    for p in found:
        print(f"{tag}: {p}", file=sys.stderr)
    if not found:
        print(f"{tag}: title and notes are as they should be")
    return 1 if found else 0


if __name__ == "__main__":
    sys.exit(main(sys.argv))
