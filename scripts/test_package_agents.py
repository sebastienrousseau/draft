#!/usr/bin/env python3
# SPDX-FileCopyrightText: 2026 Sebastien Rousseau
# SPDX-License-Identifier: MIT OR Apache-2.0
"""Contracts for agent packages, including untrusted paths and stale bytes."""
import hashlib
import importlib.util
import io
import json
import runpy
import shutil
import tempfile
import unittest
from contextlib import redirect_stderr, redirect_stdout
from pathlib import Path
from types import SimpleNamespace
from unittest.mock import patch

spec = importlib.util.spec_from_file_location("package_agents", Path(__file__).with_name("package-agents.py"))
pa = importlib.util.module_from_spec(spec)
spec.loader.exec_module(pa)
ROOT = Path(__file__).resolve().parents[1]


class Packages(unittest.TestCase):
    def setUp(self):
        temporary = tempfile.TemporaryDirectory()
        self.addCleanup(temporary.cleanup)
        self.root = Path(temporary.name) / "source"
        self.root.mkdir()
        for name in ("skills", "plugin"):
            shutil.copytree(ROOT / name, self.root / name)
        for name in ("LICENSE-MIT", "LICENSE-APACHE"):
            shutil.copyfile(ROOT / name, self.root / name)
        (self.root / "CITATION.cff").write_text("version: 0.0.1\n")
        self.out = Path(temporary.name) / "package"

    def test_four_layouts_copy_the_same_source_bytes(self):
        for agent, prefix in {"claude": "skills", "codex": ".agents/skills", "cursor": ".cursor/skills", "gemini": ".gemini/skills"}.items():
            with self.subTest(agent=agent):
                target = self.out / agent
                pa.package(self.root, target, agent)
                installed = sorted((target / prefix).glob("*/SKILL.md"))
                self.assertEqual(len(installed), 4)
                for path in installed:
                    self.assertEqual(path.read_bytes(), (self.root / "skills" / path.parent.name / "SKILL.md").read_bytes())

    def test_agy_native_layout_preserves_skills_and_confined_mcp(self):
        pa.package(self.root, self.out, "agy")
        manifest = json.loads((self.out / ".antigravity-plugin/plugin.json").read_text())
        servers = json.loads((self.out / "mcp_config.json").read_text())["mcpServers"]
        self.assertEqual(manifest["name"], "draft")
        self.assertNotIn("mcpServers", manifest)
        self.assertEqual(servers, {"draft": {"command": "draft", "args": ["serve", "--root", "."]}})
        self.assertEqual(len(list((self.out / "skills").glob("*/SKILL.md"))), 4)
        inventory = json.loads((self.out / "draft-agent-package.json").read_text())
        for name in ("mcp_config.json", ".antigravity-plugin/plugin.json"):
            self.assertEqual(inventory["sha256"][name], hashlib.sha256((self.out / name).read_bytes()).hexdigest())

    def test_claude_manifest_uses_project_version_and_confined_mcp(self):
        pa.package(self.root, self.out, "claude")
        manifest = json.loads((self.out / ".claude-plugin/plugin.json").read_text())
        self.assertEqual(manifest["name"], "draft")
        self.assertEqual(manifest["version"], "0.0.1-dev.unversioned")
        self.assertEqual(manifest["mcpServers"]["draft"], {"command": "draft", "args": ["serve", "--root", "."]})
        self.assertNotIn("hooks", manifest)
        self.assertFalse((self.out / ".mcp.json").exists())

    def test_package_inventory_verifies_actual_copied_bytes(self):
        pa.package(self.root, self.out, "codex")
        inventory = json.loads((self.out / "draft-agent-package.json").read_text())
        self.assertEqual(inventory["agent"], "codex")
        self.assertEqual(inventory["maturity"], "draft")
        self.assertIsNone(inventory["source_commit"])
        files = {str(p.relative_to(self.out)): p for p in self.out.rglob("*") if p.is_file() and p.name != "draft-agent-package.json"}
        self.assertEqual(set(files), set(inventory["sha256"]))
        for name, path in files.items():
            self.assertEqual(hashlib.sha256(path.read_bytes()).hexdigest(), inventory["sha256"][name])

    def test_existing_directory_and_configuration_are_preserved(self):
        self.out.mkdir()
        config = self.out / "config.toml"
        config.write_text("user-owned settings")
        with self.assertRaises(FileExistsError):
            pa.package(self.root, self.out, "codex")
        self.assertEqual(config.read_text(), "user-owned settings")
        self.assertEqual(list(self.out.iterdir()), [config])

    def test_symlinked_source_cannot_copy_files_outside_the_package(self):
        skill = self.root / "skills/draft-check/SKILL.md"
        skill.unlink()
        skill.symlink_to(ROOT / "README.md")
        with self.assertRaises(ValueError):
            pa.package(self.root, self.out, "claude")
        self.assertFalse(self.out.exists())

    def test_invalid_or_agent_specific_frontmatter_refuses_before_writing(self):
        original = (self.root / "skills/draft-check/SKILL.md").read_text()
        changes = [
            ("name: draft-check", "name: ../escape"),
            ("name: draft-check", "name: other-skill"),
            ("name: draft-check", "name: draft-check\nname: duplicate"),
            ("metadata:", "allowed-tools: Bash\nmetadata:"),
            ("metadata:", "model: other-model\nmetadata:"),
            ('maturity: "draft"', 'maturity: "hardened"'),
            ("description: ", "description: !shell "),
            ("description: ", 'description: "' + "x" * 1025 + '"\nunknown: '),
            ("---\n\n#", "---\n" + "extra\n" * 501 + "#"),
        ]
        for before, after in changes:
            with self.subTest(change=after[:45]):
                (self.root / "skills/draft-check/SKILL.md").write_text(original.replace(before, after, 1))
                with self.assertRaises(ValueError):
                    pa.package(self.root, self.out, "claude")
                self.assertFalse(self.out.exists())

    def test_missing_skill_unknown_agent_and_injected_plugin_are_rejected(self):
        with self.assertRaises(ValueError):
            pa.package(self.root, self.out, "../escape")
        shutil.rmtree(self.root / "skills/draft-review")
        with self.assertRaises(ValueError):
            pa.package(self.root, self.out, "claude")
        shutil.copytree(ROOT / "skills/draft-review", self.root / "skills/draft-review")
        p = self.root / "plugin/manifest.json"
        manifest = json.loads(p.read_text())
        manifest["hooks"] = {"SessionStart": [{"command": "run-untrusted-source"}]}
        p.write_text(json.dumps(manifest))
        with self.assertRaises(ValueError):
            pa.package(self.root, self.out, "claude")
        self.assertFalse(self.out.exists())

    def test_malformed_header_empty_description_and_expansions_are_rejected(self):
        path = self.root / "skills/draft-review/SKILL.md"
        original = path.read_text()
        description = next(line for line in original.splitlines() if line.startswith("description:"))
        invalid = [original.removeprefix("---\n"), original.replace(description, 'description: ""'),
                   original.replace(description, 'description: "' + 'x' * 1025 + '"'),
                   original.replace(description, 'description: 17'), original.replace(description, 'description: true'),
                   original.replace(description, 'description: "line\\nline"'),
                   original.replace("metadata:", 'metadata: "not a map"'), original.replace("metadata:", "bad field"),
                   original.replace("metadata:\n", ""), original.replace('maturity: "draft"', 'maturity: [draft]'),
                   original + "\n```!shell\nrun\n```\n", original + "\nCLAUDE_SKILL_DIR\n", original + "\n!`run`\n"]
        for content in invalid:
            with self.subTest(header=content[:60]):
                path.write_text(content)
                with self.assertRaises(ValueError):
                    pa.package(self.root, self.out, "codex")
                self.assertFalse(self.out.exists())

    def test_missing_license_and_oversized_source_refuse_before_writing(self):
        license_path = self.root / "LICENSE-MIT"
        license_path.unlink()
        with self.assertRaises(ValueError):
            pa.package(self.root, self.out, "claude")
        license_path.write_bytes(b"x" * (64 * 1024 + 1))
        with self.assertRaises(ValueError):
            pa.package(self.root, self.out, "claude")
        self.assertFalse(self.out.exists())

    def test_invalid_release_identity_is_not_labelled_as_a_release(self):
        citation = self.root / "CITATION.cff"
        original = citation.read_text()
        citation.write_text(original.replace("version: 0.0.1", "version: latest"))
        with self.assertRaises(ValueError):
            pa.package(self.root, self.out, "claude")
        self.assertFalse(self.out.exists())

    def test_source_identity_and_release_version_require_exact_clean_tag(self):
        revision = "a" * 40
        root = self.root.resolve()
        responses = [SimpleNamespace(returncode=0, stdout=value) for value in (str(root), revision, " M skills/draft-check/SKILL.md")]
        with patch.object(pa.subprocess, "run", side_effect=responses):
            self.assertEqual(pa.source_identity(root), (revision, True))
        tagged = SimpleNamespace(returncode=0, stdout=revision + "\n")
        with patch.object(pa.subprocess, "run", return_value=tagged):
            self.assertEqual(pa.package_version(root, revision, False), "0.0.1")
            self.assertEqual(pa.package_version(root, revision, True), "0.0.1-dev.gaaaaaaaaaaaa.dirty")
        with patch.object(pa.subprocess, "run", return_value=SimpleNamespace(returncode=0, stdout="b" * 40)):
            self.assertEqual(pa.package_version(root, revision, False), "0.0.1-dev.gaaaaaaaaaaaa")

    def test_cli_check_package_and_error_exit(self):
        output, errors = io.StringIO(), io.StringIO()
        with redirect_stdout(output), redirect_stderr(errors):
            pa.main(["--root", str(self.root), "--agent", "claude", "--check"])
            self.assertIn("four draft skills validated", output.getvalue())
            pa.main(["--root", str(self.root), "--agent", "codex", "--out", str(self.out)])
            with self.assertRaises(SystemExit) as caught:
                pa.main(["--root", str(self.root), "--agent", "codex", "--out", str(self.out)])
        self.assertEqual(caught.exception.code, 1)
        self.assertIn("agent package:", errors.getvalue())
        self.assertTrue((self.out / ".agents/skills/draft-check/SKILL.md").is_file())

    def test_finder_ds_store_in_skills_is_ignored_and_not_packaged(self):
        (self.root / "skills/.DS_Store").write_bytes(b"finder")
        pa.package(self.root, self.out, "claude")
        self.assertFalse((self.out / "skills/.DS_Store").exists())

    def test_script_entrypoint_validates_without_creating_output(self):
        output = io.StringIO()
        argv = [str(ROOT / "scripts/package-agents.py"), "--root", str(self.root), "--agent", "claude", "--check"]
        with patch("sys.argv", argv), redirect_stdout(output):
            runpy.run_path(argv[0], run_name="__main__")
        self.assertIn("four draft skills validated", output.getvalue())
        self.assertFalse(self.out.exists())


if __name__ == "__main__":
    unittest.main()
