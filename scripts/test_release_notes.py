#!/usr/bin/env python3
# SPDX-FileCopyrightText: 2026 Sebastien Rousseau
# SPDX-License-Identifier: MIT OR Apache-2.0
"""Tests for release-notes.py, run by `make check`. No network: the pure
functions take what gh would have returned."""
import importlib.util
import unittest
from pathlib import Path

spec = importlib.util.spec_from_file_location("release_notes", Path(__file__).with_name("release-notes.py"))
rn = importlib.util.module_from_spec(spec)
spec.loader.exec_module(rn)

DIGEST = "a" * 64
ASSETS = [{"name": "draft_0.0.56_linux_amd64.tar.gz", "digest": "sha256:" + DIGEST},
          {"name": "checksums.txt", "digest": "sha256:" + "b" * 64}]
PRS = [{"title": "feat: draft v0.0.56", "author": "sebastienrousseau", "url": "https://github.com/sebastienrousseau/draft/pull/161"}]
HIGHLIGHTS = "* **draft check**: verifies any manuscript.\n\n* **Release notes**: every release carries them.\n"


class ComposeTest(unittest.TestCase):
    def test_compose_writes_every_section_in_order(self):
        notes = rn.compose("v0.0.56", "v0.0.55", HIGHLIGHTS, PRS, ASSETS)
        self.assertEqual(rn.problems("v0.0.56", "v0.0.55", "draft 0.0.56", notes, PRS, ASSETS), [])
        self.assertIn("* feat: draft v0.0.56 by @sebastienrousseau in https://github.com/sebastienrousseau/draft/pull/161", notes)
        self.assertLess(notes.index("checksums.txt"), notes.index("draft_0.0.56_linux"))
        self.assertTrue(notes.rstrip().endswith("compare/v0.0.55...v0.0.56"))

    def test_an_asset_without_a_digest_is_an_error(self):
        with self.assertRaises(ValueError):
            rn.checksum_lines([{"name": "x", "digest": None}])
        found = rn.problems("v0.0.56", "v0.0.55", "draft 0.0.56", "", [], [{"name": "x"}])
        self.assertIn("asset x has no SHA-256 digest", found)


class CheckTest(unittest.TestCase):
    def notes(self):
        return rn.compose("v0.0.56", "v0.0.55", HIGHLIGHTS, PRS, ASSETS)

    def test_an_empty_body_fails(self):
        found = rn.problems("v0.0.56", "v0.0.55", "draft 0.0.56", "\n", PRS, ASSETS)
        self.assertIn("missing heading '## Highlights ⭐️'", found)
        self.assertTrue(any(f.startswith("What's Changed lacks") for f in found))
        self.assertTrue(any(f.startswith("Checksums lack") for f in found))
        self.assertTrue(any("Full Changelog" in f for f in found))

    def test_the_title_must_name_the_project_without_a_v(self):
        for name in ("v0.0.56", "draft v0.0.56", "0.0.56"):
            self.assertIn(f"title is {name!r}, want 'draft 0.0.56'", rn.problems("v0.0.56", "v0.0.55", name, self.notes(), PRS, ASSETS))

    def test_an_em_dash_fails(self):
        body = self.notes().replace("verifies any", "verifies — any")
        self.assertIn("the title or notes contain an em dash", rn.problems("v0.0.56", "v0.0.55", "draft 0.0.56", body, PRS, ASSETS))

    def test_headings_out_of_order_fail(self):
        body = self.notes().replace(rn.HIGHLIGHTS, "## Later").replace(rn.CHECKSUMS, rn.HIGHLIGHTS + "\n\n" + rn.CHECKSUMS)
        self.assertIn("the headings are out of order", rn.section_problems(body))
        self.assertIn("the checksums lack the line 'SHA-256 of every asset attached to this release:'",
                      rn.section_problems(body.replace(rn.CHECKSUMS_INTRO, "")))

    def test_highlights_are_two_to_four_bullets(self):
        one = rn.compose("v0.0.56", "v0.0.55", "* **Only**: one.", PRS, ASSETS)
        self.assertIn("1 highlights, want 2 to 4", rn.bullet_problems(one))
        five = rn.compose("v0.0.56", "v0.0.55", "\n".join(f"* **H{i}**: x." for i in range(5)), PRS, ASSETS)
        self.assertIn("5 highlights, want 2 to 4", rn.bullet_problems(five))
        loose = rn.compose("v0.0.56", "v0.0.55", "* **A**: x.\n- not a bullet", PRS, ASSETS)
        self.assertTrue(any(f.startswith("a highlight is not") for f in rn.bullet_problems(loose)))
        self.assertEqual(rn.bullet_problems("no sections"), [])

    def test_a_missing_pr_checksum_or_link_fails(self):
        body = self.notes()
        self.assertTrue(rn.problems("v0.0.56", "v0.0.55", "draft 0.0.56", body.replace("pull/161", "pull/9"), PRS, ASSETS))
        self.assertTrue(rn.problems("v0.0.56", "v0.0.55", "draft 0.0.56", body.replace(DIGEST, "c" * 64), PRS, ASSETS))
        self.assertTrue(rn.problems("v0.0.56", "v0.0.54", "draft 0.0.56", body, PRS, ASSETS))


class HelpersTest(unittest.TestCase):
    def test_merged_prs_are_read_oldest_first(self):
        merges = ["Merge pull request #160 from x/feat", "Merge branch 'main' into feat", "Merge pull request #158 from x/y"]
        self.assertEqual(rn.merged_prs(merges), [158, 160])

    # A squash-merged pull request is one commit whose subject ends in
    # (#N), not a merge commit; v0.0.58's notes left out #169 and #172
    # for that reason. These are the first-
    # parent subjects of v0.0.57..v0.0.58, newest first, as git gives them.
    def test_squash_merged_prs_are_listed(self):
        subjects = [
            "chore: rotate the signing cert and prepare v0.0.58 (#172)",
            "feat: recheck derivations, cite pages, add olmOCR reader (#169)",
            "Merge pull request #168 from sebastienrousseau/feat/v0.0.58",
            "Merge pull request #167 from sebastienrousseau/feat/v0.0.58",
        ]
        self.assertEqual(rn.merged_prs(subjects), [167, 168, 169, 172])

    def test_a_pr_number_inside_a_subject_is_not_a_merge(self):
        subjects = ["docs: explain why #12 was reverted", "fix: x (#40) again", "feat: y (#41)", "feat: y (#41)"]
        self.assertEqual(rn.merged_prs(subjects), [41])

    def test_titles_and_versions(self):
        self.assertEqual(rn.title_of("v0.0.56"), "draft 0.0.56")
        self.assertEqual(rn.version_of("0.0.56"), "0.0.56")


if __name__ == "__main__":
    unittest.main()
