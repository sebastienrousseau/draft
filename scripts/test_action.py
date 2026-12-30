# SPDX-FileCopyrightText: 2026 Sebastien Rousseau
# SPDX-License-Identifier: MIT OR Apache-2.0
"""Security and execution contracts for the composite Action."""

import importlib.util
import io
import json
import subprocess
import tarfile
import tempfile
import unittest
from pathlib import Path
from unittest.mock import patch

SOURCE = Path(__file__).with_name("action.py")
if SOURCE.exists():
    spec = importlib.util.spec_from_file_location("draft_action", SOURCE)
    action = importlib.util.module_from_spec(spec)
    spec.loader.exec_module(action)


class ActionTests(unittest.TestCase):
    def setUp(self):
        self.assertTrue(SOURCE.is_file(), "The signed-release SARIF Action helper is absent")
        self.temp = tempfile.TemporaryDirectory()
        self.addCleanup(self.temp.cleanup)
        self.root = Path(self.temp.name)

    def test_a_release_tag_begins_with_v(self):
        self.assertEqual(action.release_tag("0.0.59"), "v0.0.59")
        self.assertEqual(action.release_tag("v0.0.59"), "v0.0.59")
        with patch.object(action, "capture", return_value="v0.0.59\n"):
            self.assertEqual(action.release_tag(""), "v0.0.59")
        for bad in ["latest", "../0.0.59", "v0.0.59\nextra", "v0.0.59;echo bad"]:
            with self.subTest(bad=bad), self.assertRaises(ValueError):
                action.release_tag(bad)

    def test_an_unknown_platform_is_refused(self):
        for system, machine, expected in [
            ("Linux", "x86_64", "linux_amd64"),
            ("Darwin", "arm64", "darwin_arm64"),
            ("Linux", "aarch64", "linux_arm64"),
            ("Darwin", "AMD64", "darwin_amd64"),
        ]:
            self.assertEqual(
                action.archive_name("v0.0.59", system, machine), f"draft_0.0.59_{expected}.tar.gz"
            )
        for system, machine in [("Plan9", "AMD64"), ("Linux", "sparc")]:
            with self.assertRaises(ValueError):
                action.archive_name("v0.0.59", system, machine)

    def test_checksum_bound_to_exact_filename(self):
        import hashlib

        archive = self.root / "draft.tar.gz"
        archive.write_bytes(b"archive")
        digest = hashlib.sha256(b"archive").hexdigest()
        manifest = self.root / "checksums.txt"
        manifest.write_text(f"{digest}  draft.tar.gz\n")
        action.verify_checksum(archive, manifest)
        for text in [
            f"{digest}  other.tar.gz\n",
            f"{digest}  draft.tar.gz\n" * 2,
            f"{'0' * 64}  draft.tar.gz\n",
        ]:
            manifest.write_text(text)
            with self.assertRaises(ValueError):
                action.verify_checksum(archive, manifest)

    def archive(self, kind="file", duplicate=False, size=6):
        path = self.root / "archive.tar.gz"
        with tarfile.open(path, "w:gz") as out:
            for _ in range(2 if duplicate else 1):
                item = tarfile.TarInfo("draft")
                item.size = size
                if kind == "link":
                    item.type = tarfile.SYMTYPE
                    item.linkname = "/etc/passwd"
                    item.size = 0
                out.addfile(item, io.BytesIO(b"binary" if size == 6 else b""))
        return path

    def test_extract_only_regular_bounded_binary(self):
        dest = self.root / "bin"
        dest.mkdir()
        binary = action.extract_binary(self.archive(), dest)
        self.assertEqual(binary.read_bytes(), b"binary")
        self.assertEqual(binary.stat().st_mode & 0o777, 0o755)
        for kind, duplicate, size in [("link", False, 0), ("file", True, 6), ("file", False, 0)]:
            with self.assertRaises(ValueError):
                action.extract_binary(self.archive(kind, duplicate, size), dest)
        with tarfile.open(self.root / "empty.tar.gz", "w:gz"):
            pass
        with self.assertRaises(ValueError):
            action.extract_binary(self.root / "empty.tar.gz", dest)

    def test_paths_cannot_escape_or_follow_links(self):
        (self.root / "paper.md").write_text("text")
        self.assertEqual(action.local_file(self.root, "paper.md"), "paper.md")
        outside = self.root.parent / "outside-draft-action.md"
        (self.root / "alias.md").symlink_to(outside)
        for name in [
            "../outside-draft-action.md",
            "/etc/passwd",
            "alias.md",
            "missing.md",
            ".",
            "paper.md\nother.md",
        ]:
            with self.subTest(name=name), self.assertRaises(ValueError):
                action.local_file(self.root, name)

    def test_changed_files_are_nul_separated_and_filtered(self):
        for name in ["space paper.md", "paper.tex", "paper.pdf", "ignored.txt"]:
            (self.root / name).write_text("test")
        env = {"INPUT_BASE": "a" * 40, "INPUT_HEAD": "b" * 40, "INPUT_FILES": ""}
        with patch.object(
            action, "capture", return_value="space paper.md\0paper.tex\0paper.pdf\0ignored.txt\0"
        ) as run:
            self.assertEqual(
                action.manuscripts(self.root, env), ["space paper.md", "paper.tex", "paper.pdf"]
            )
            self.assertIn("--diff-filter=ACMR", run.call_args.args[0])
        for base in ["", "--all", "a" * 39]:
            with self.assertRaises(ValueError):
                action.manuscripts(self.root, dict(env, INPUT_BASE=base))
        with self.assertRaises(ValueError):
            action.manuscripts(self.root, dict(env, INPUT_HEAD="--all"))
        self.assertEqual(
            action.manuscripts(self.root, dict(env, INPUT_FILES="paper.tex\nspace paper.md")),
            ["paper.tex", "space paper.md"],
        )

    def test_check_preserves_exit_and_normalises_sarif(self):
        report = {
            "version": "2.1.0",
            "runs": [
                {
                    "tool": {"driver": {"name": "draft check"}},
                    "results": [
                        {
                            "locations": [
                                {
                                    "physicalLocation": {
                                        "artifactLocation": {"uri": "space paper.md"}
                                    }
                                }
                            ]
                        }
                    ],
                }
            ],
        }
        (self.root / "space paper.md").write_text("paper")
        output = self.root / "result.sarif"
        github = self.root / "outputs"
        env = {
            "INPUT_FILES": "space paper.md",
            "INPUT_FAIL_ON": "fabricated",
            "INPUT_SUPPORT": "false",
            "INPUT_OFFLINE": "true",
            "INPUT_BIB": "",
            "INPUT_SOURCES": "",
            "DRAFT_MODEL": "unwanted",
            "GITHUB_OUTPUT": str(github),
        }

        def run(cmd, **kwargs):
            kwargs["stdout"].write(json.dumps(report))
            self.assertIn("--no-support", cmd)
            self.assertIn("--offline", cmd)
            self.assertEqual(kwargs["env"]["DRAFT_NO_CONFIG"], "1")
            self.assertNotIn("DRAFT_MODEL", kwargs["env"])
            return subprocess.CompletedProcess(cmd, 1)

        with patch.object(action.subprocess, "run", side_effect=run):
            action.check_files("draft", self.root, output, env)
        self.assertIn("exit-code=1", github.read_text())
        self.assertIn("space%20paper.md", output.read_text())
        self.assertIn("sarif=", github.read_text())

    def test_install_verifies_before_extract(self):
        events = []
        env = {"INPUT_VERSION": "v0.0.59", "GITHUB_OUTPUT": str(self.root / "outputs")}
        archive = self.root / "download" / "draft_0.0.59_linux_amd64.tar.gz"

        def download(cmd, **_kwargs):
            events.append(cmd)
            if cmd[:3] == ["gh", "release", "download"]:
                archive.write_bytes(b"archive")

        with (
            patch.object(action, "archive_name", return_value=archive.name),
            patch.object(action.subprocess, "run", side_effect=download),
            patch.object(action, "verify_checksum") as checksum,
            patch.object(action, "extract_binary", return_value=self.root / "draft") as extract,
        ):
            action.install(self.root / "download", env)
        self.assertTrue(checksum.called)
        self.assertTrue(extract.called)
        self.assertEqual(events[1][:2], ["cosign", "verify-blob"])
        self.assertIn(
            "https://github.com/sebastienrousseau/draft/.github/workflows/release.yml@refs/tags/v0.0.59",
            events[1],
        )
        self.assertIn("--source-ref", events[2])
        self.assertIn("refs/tags/v0.0.59", events[2])
        self.assertIn("binary=", (self.root / "outputs").read_text())

    def test_capture_and_invalid_options(self):
        self.assertEqual(action.capture(["python3", "-c", 'print("captured")']), "captured\n")
        for key, value in [
            ("INPUT_SUPPORT", "yes"),
            ("INPUT_OFFLINE", "yes"),
            ("INPUT_FAIL_ON", "ignore"),
        ]:
            with self.assertRaises(ValueError):
                action.check_command("draft", self.root, {key: value}, ["paper.md"])
        for value in ["bad\nkey=1", "bad\rkey=1"]:
            with self.assertRaises(ValueError):
                action.outputs({"GITHUB_OUTPUT": str(self.root / "outputs")}, bad=value)
        for report in [{}, {"version": "1", "runs": [{}]}, {"version": "2.1.0", "runs": []}]:
            with self.assertRaises(ValueError):
                action.normalise_report(report)

    def test_check_bib_support_and_empty_diff(self):
        (self.root / "refs.bib").write_text("@article{key}")
        cmd = action.check_command(
            "draft", self.root, {"INPUT_BIB": "refs.bib", "INPUT_SUPPORT": "true"}, ["paper.md"]
        )
        self.assertIn("--bib", cmd)
        self.assertNotIn("--no-support", cmd)
        env = {"INPUT_FILES": "ignored.txt", "GITHUB_OUTPUT": str(self.root / "outputs")}
        with patch.object(action.subprocess, "run") as run:
            action.check_files("draft", self.root, self.root / "report", env)
        run.assert_not_called()
        self.assertIn("checked-files=0", (self.root / "outputs").read_text())

    def test_check_errors_cannot_be_clean(self):
        (self.root / "paper.md").write_text("paper")
        env = {
            "INPUT_FILES": "paper.md",
            "INPUT_MODEL": "installed-model",
            "GITHUB_OUTPUT": str(self.root / "outputs"),
        }

        def failure(cmd, **kwargs):
            self.assertEqual(kwargs["env"]["DRAFT_MODEL"], "installed-model")
            return subprocess.CompletedProcess(cmd, 2)

        with (
            patch.object(action.subprocess, "run", side_effect=failure),
            self.assertRaises(ValueError),
        ):
            action.check_files("draft", self.root, self.root / "result", env)
        self.assertFalse((self.root / "outputs").exists())

    def test_bad_signature_prevents_checksum_and_execution(self):
        env = {"INPUT_VERSION": "v0.0.59", "GITHUB_OUTPUT": str(self.root / "outputs")}

        def signature_failure(cmd, **_kwargs):
            if cmd[0] == "cosign":
                raise subprocess.CalledProcessError(1, cmd)

        with (
            patch.object(action.subprocess, "run", side_effect=signature_failure),
            patch.object(action, "extract_binary") as extract,
            self.assertRaises(subprocess.CalledProcessError),
        ):
            action.install(self.root / "download", env)
        extract.assert_not_called()
        self.assertFalse((self.root / "outputs").exists())

    def test_dispatch_and_cli_entrypoint(self):
        with patch.object(action, "install") as install:
            action.main(["install", str(self.root)], {})
            install.assert_called_once_with(self.root, {})
        env = {"GITHUB_WORKSPACE": str(self.root)}
        with patch.object(action, "check_files") as check:
            action.main(["check", "binary", str(self.root / "report")], env)
            check.assert_called_once_with("binary", self.root, self.root / "report", env)
        with self.assertRaises(ValueError):
            action.main(["unknown"], {})
        import runpy

        with patch("sys.argv", [str(SOURCE), "unknown"]), self.assertRaises(ValueError):
            runpy.run_path(str(SOURCE), run_name="__main__")

    def test_windows_zip_binary_is_bounded_and_not_a_link(self):
        import zipfile

        self.assertEqual(
            action.archive_name("v0.0.59", "Windows", "AMD64"), "draft_0.0.59_windows_amd64.zip"
        )
        for filename, content, attrs, valid in [
            ("draft.exe", b"binary", 0, True),
            ("other", b"binary", 0, False),
            ("draft.exe", b"", 0, False),
            ("draft.exe", b"target", 0o120777 << 16, False),
        ]:
            archive = self.root / "windows.zip"
            with zipfile.ZipFile(archive, "w") as out:
                member = zipfile.ZipInfo(filename)
                member.external_attr = attrs
                out.writestr(member, content)
            dest = self.root / (str(attrs) + str(valid) + filename)
            dest.mkdir(exist_ok=True)
            if valid:
                self.assertEqual(action.extract_binary(archive, dest).read_bytes(), b"binary")
            else:
                with self.assertRaises(ValueError):
                    action.extract_binary(archive, dest)

    def test_native_package_selects_current_architecture(self):
        env = {"INPUT_VERSION": "v0.0.59", "GITHUB_OUTPUT": str(self.root / "outputs")}
        for archive, expected in [
            ("draft_0.0.59_linux_arm64.tar.gz", "draft_0.0.59_linux_arm64.deb"),
            ("draft_0.0.59_darwin_arm64.tar.gz", "draft_0.0.59_universal.pkg"),
        ]:
            with (
                patch.object(action, "archive_name", return_value=archive),
                patch.object(
                    action, "verified_download", return_value=self.root / expected
                ) as download,
            ):
                action.native_package(self.root / "download", env)
                self.assertEqual(download.call_args.args[2], expected)
        with (
            patch.object(action, "archive_name", return_value="draft_windows.zip"),
            self.assertRaises(ValueError),
        ):
            action.native_package(self.root, env)
        with patch.object(action, "native_package") as native:
            action.main(["native", str(self.root)], env)
            native.assert_called_once_with(self.root, env)

    def test_legacy_native_package_signature_without_false_provenance_claim(self):
        with patch.object(action.subprocess, "run") as run, patch.object(action, "verify_checksum"):
            result = action.verified_download(
                self.root / "download",
                "v0.0.59",
                "draft_0.0.59_linux_amd64.deb",
                require_provenance=False,
            )
        self.assertEqual(result.name, "draft_0.0.59_linux_amd64.deb")
        self.assertEqual(run.call_count, 2)
        self.assertEqual(run.call_args_list[1].args[0][:2], ["cosign", "verify-blob"])


if __name__ == "__main__":
    unittest.main()
