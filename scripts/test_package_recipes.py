# SPDX-FileCopyrightText: 2026 Sebastien Rousseau
# SPDX-License-Identifier: MIT OR Apache-2.0
"""Distribution recipe inputs must be exact and safe to place in build files."""
import base64
import gzip
import hashlib
import importlib.util
import io
import runpy
import shutil
import subprocess
import sys
import tarfile
import tempfile
import unittest
from pathlib import Path
from unittest.mock import patch

SPEC = importlib.util.spec_from_file_location("package_recipes", Path(__file__).with_name("package-recipes.py"))
package = importlib.util.module_from_spec(SPEC)
SPEC.loader.exec_module(package)
ROOT = Path(__file__).resolve().parents[1]
PLATFORMS = ("darwin_amd64", "darwin_arm64", "linux_amd64", "linux_arm64")


def archive(files, prefix="", special=None):
    buffer = io.BytesIO()
    with tarfile.open(fileobj=buffer, mode="w") as output:
        for name, raw in files.items():
            member = tarfile.TarInfo(prefix + name)
            member.size = len(raw)
            output.addfile(member, io.BytesIO(raw))
        if special:
            output.addfile(special)
    return buffer.getvalue()


class Recipes(unittest.TestCase):
    def setUp(self):
        self.manifest = "".join(f"{str(i) * 64}  draft_0.0.1_{platform}.tar.gz\n" for i, platform in enumerate(PLATFORMS, 1))
        self.source = {"commit": "a" * 40, "sha256": "b" * 64, "directory": "owner-draft-aaaaaaa", "go": "1.26.0"}

    def test_release_archives_have_exact_unique_digests(self):
        result = package.checksum_entries(self.manifest, "0.0.1")
        self.assertEqual(result["darwin_arm64"], "2" * 64)
        self.assertEqual(set(result), set(PLATFORMS))

    def test_missing_duplicate_and_untrusted_digest_are_rejected(self):
        for manifest in ["", self.manifest + self.manifest.splitlines()[0] + "\n", self.manifest.replace("1" * 64, "SKIP"), self.manifest.replace("0.0.1", "0.0.2")]:
            with self.subTest(manifest=manifest[:70]), self.assertRaises(ValueError):
                package.checksum_entries(manifest, "0.0.1")

    def test_generated_native_recipes_have_no_placeholder_or_skipped_hash(self):
        files = package.recipes(ROOT, "0.0.1", self.manifest, self.source)
        self.assertEqual(set(files), {"brew/draft.rb", "aur/PKGBUILD", "nix/flake.nix", "distribution.json"})
        brew = files["brew/draft.rb"].decode()
        aur = files["aur/PKGBUILD"].decode()
        self.assertIn('version "0.0.1"', brew)
        self.assertIn('sha256 "2' + "2" * 63 + '"', brew)
        self.assertIn("go>=1.26.0", aur)
        self.assertIn("b" * 64, aur)
        self.assertIn("a" * 40, aur)
        for raw in files.values():
            for bad in [b"SKIP", b"REPLACE_ME", b"@@"]:
                self.assertNotIn(bad, raw)

    def test_nix_archives_bind_each_native_platform_to_its_signed_digest(self):
        files = package.recipes(ROOT, "0.0.1", self.manifest, self.source)
        nix = files["nix/flake.nix"].decode()
        for platform, release in [("x86_64-darwin", "darwin_amd64"), ("aarch64-darwin", "darwin_arm64"), ("x86_64-linux", "linux_amd64"), ("aarch64-linux", "linux_arm64")]:
            block = nix.split('"' + platform + '" = {', 1)[1].split("};", 1)[0]
            self.assertIn(f"draft_0.0.1_{release}.tar.gz", block)
            encoded = block.split('hash = "sha256-', 1)[1].split('"', 1)[0]
            self.assertEqual(base64.b64decode(encoded).hex(), package.checksum_entries(self.manifest, "0.0.1")[release])
        self.assertRegex(nix, r"github:NixOS/nixpkgs/[0-9a-f]{40}")
        self.assertIn("dontStrip = true;", nix)
        self.assertIn("dontFixup = true;", nix)
        self.assertNotIn("vendorHash", nix)
        self.assertNotIn("flake-utils", nix)

    def test_nix_binary_input_comes_from_the_source_flake_pin(self):
        with tempfile.TemporaryDirectory() as temporary:
            root = Path(temporary)
            for name in package.TEMPLATES.values():
                target = root / name
                target.parent.mkdir(parents=True, exist_ok=True)
                shutil.copyfile(ROOT / name, target)
            source = root / "pkg/nix/flake.nix"
            pinned = 'nixpkgs.url = "github:NixOS/nixpkgs/' + "a" * 40 + '";'
            source.write_text(pinned)
            nix = package.recipes(root, "0.0.1", self.manifest, self.source)["nix/flake.nix"].decode()
            self.assertIn("github:NixOS/nixpkgs/" + "a" * 40, nix)
            for invalid in ["", pinned.replace("a" * 40, "nixos-unstable"), pinned + "\n" + pinned]:
                source.write_text(invalid)
                with self.subTest(invalid=invalid), self.assertRaisesRegex(ValueError, "nixpkgs pin"):
                    package.recipes(root, "0.0.1", self.manifest, self.source)

    def test_source_metadata_cannot_inject_a_recipe_command(self):
        for field in self.source:
            source = dict(self.source)
            source[field] = '$(touch unexpected)'
            with self.subTest(field=field), self.assertRaises(ValueError):
                package.recipes(ROOT, "0.0.1", self.manifest, source)

    def test_only_the_signed_source_tree_can_supply_source_metadata(self):
        files = {"CITATION.cff": b"version: 0.0.1\n", "go.mod": b"module example\n\ngo 1.26.0\n"}
        trusted = archive(files)
        supplied = archive(files, "owner-draft-aaaaaaa/")
        metadata = package.source_archive(supplied, trusted, "0.0.1", "a" * 40)
        self.assertEqual(metadata, dict(self.source, sha256=hashlib.sha256(supplied).hexdigest()))
        for changed in [dict(files, extra=b"injected"), dict(files, **{"go.mod": b"changed"})]:
            with self.assertRaises(ValueError):
                package.source_archive(archive(changed, "owner-draft-aaaaaaa/"), trusted, "0.0.1", "a" * 40)

    def test_archive_links_paths_and_duplicate_members_are_refused(self):
        for name, kind in [("safe/link", tarfile.SYMTYPE), ("../outside", tarfile.REGTYPE), ("/absolute", tarfile.REGTYPE), ("safe/file", tarfile.REGTYPE)]:
            member = tarfile.TarInfo(name)
            member.type = kind
            with self.subTest(name=name, kind=kind), self.assertRaises(ValueError):
                package.archive_files(archive({"safe/file": b"ok"}, special=member), "safe")

    def test_existing_output_and_parent_traversal_preserve_files(self):
        files = package.recipes(ROOT, "0.0.1", self.manifest, self.source)
        with tempfile.TemporaryDirectory() as temporary:
            destination = Path(temporary) / "recipes"
            package.write_files(destination, files)
            original = (destination / "aur/PKGBUILD").read_bytes()
            with self.assertRaises(FileExistsError):
                package.write_files(destination, files)
            self.assertEqual((destination / "aur/PKGBUILD").read_bytes(), original)
            with self.assertRaises(ValueError):
                package.write_files(Path(temporary) / "unsafe", {"../outside": b"bad"})
            self.assertFalse((Path(temporary) / "outside").exists())

    def test_incomplete_recipe_sets_cannot_create_partial_output(self):
        files = package.recipes(ROOT, "0.0.1", self.manifest, self.source)
        with tempfile.TemporaryDirectory() as temporary:
            for i, missing in enumerate(files):
                destination = Path(temporary) / str(i)
                incomplete = {name: raw for name, raw in files.items() if name != missing}
                with self.subTest(missing=missing), self.assertRaises(ValueError):
                    package.write_files(destination, incomplete)
                self.assertFalse(destination.exists())

    def test_cli_verifies_inputs_before_generating_a_complete_package(self):
        files = {"CITATION.cff": b"version: 0.0.1\n", "go.mod": b"module example\n\ngo 1.26.0\n"}
        with tempfile.TemporaryDirectory() as temporary:
            folder = Path(temporary)
            (folder / "checksums.txt").write_text(self.manifest)
            source = folder / "source.tar.gz"
            source.write_bytes(archive(files, "owner-draft-aaaaaaa/"))
            output = folder / "recipes"
            args = ["--version", "0.0.1", "--release-dir", str(folder), "--source", str(source), "--out", str(output)]
            with patch.object(package, "authenticate_release", return_value=("a" * 40, archive(files), self.manifest)):
                self.assertEqual(package.main(args), 0)
            self.assertTrue((output / "distribution.json").is_file())
            blocked = folder / "blocked"
            args[-1] = str(blocked)
            failure = subprocess.CalledProcessError(1, ["cosign", "verify-blob"])
            with patch.object(package, "authenticate_release", side_effect=failure):
                self.assertEqual(package.main(args), 1)
            self.assertFalse(blocked.exists())
            source.write_bytes(gzip.compress(archive(files, "safe/"))[:-8])
            with patch.object(package, "authenticate_release", return_value=("a" * 40, archive(files), self.manifest)):
                self.assertEqual(package.main(args), 1)
            self.assertFalse(blocked.exists())

    def test_authenticator_binds_the_exact_tag_and_immutable_manifest_snapshot(self):
        with tempfile.TemporaryDirectory() as temporary:
            folder = Path(temporary)
            manifest = ""
            for platform in PLATFORMS:
                name = f"draft_0.0.1_{platform}.tar.gz"
                raw = platform.encode()
                (folder / name).write_bytes(raw)
                manifest += hashlib.sha256(raw).hexdigest() + "  " + name + "\n"
            (folder / "checksums.txt").write_text(manifest)
            (folder / "checksums.txt.sigstore.json").write_text("bundle")
            def verifier(command, **kwargs):
                self.assertTrue(kwargs["check"])
                if command[0] == "cosign":
                    self.assertIn("https://github.com/sebastienrousseau/draft/.github/workflows/release.yml@refs/tags/v0.0.1", command)
                    self.assertIn("https://token.actions.githubusercontent.com", command)
                    self.assertEqual(Path(command[-1]).read_text(), manifest)
                    (folder / "checksums.txt").write_text("tampered")
                elif command[0] == "git":
                    self.assertEqual(kwargs["cwd"], ROOT)
                    self.assertEqual(command, ["git", "verify-tag", "c" * 40])
                else:
                    self.assertEqual(command[:3], ["gh", "attestation", "verify"])
                    self.assertEqual(command[command.index("--source-digest") + 1], "a" * 40)
                    self.assertEqual(command[command.index("--source-ref") + 1], "refs/tags/v0.0.1")
                    self.assertEqual(Path(command[3]).read_bytes(), Path(command[3]).name.removeprefix("draft_0.0.1_").removesuffix(".tar.gz").encode())
                return subprocess.CompletedProcess(command, 0)
            with patch.object(package.subprocess, "run", side_effect=verifier), patch.object(package.subprocess, "check_output", side_effect=["c" * 40, "a" * 40, b"trusted tree"]):
                self.assertEqual(package.authenticate_release(ROOT, folder, "0.0.1"), ("a" * 40, b"trusted tree", manifest))
            with patch.object(package.subprocess, "run"), patch.object(package.subprocess, "check_output", return_value="not-a-commit"), self.assertRaises(ValueError):
                package.authenticate_release(ROOT, folder, "0.0.1")
            with patch.object(package.subprocess, "run"), patch.object(package.subprocess, "check_output", side_effect=["c" * 40, "not-a-commit"]), self.assertRaises(ValueError):
                package.authenticate_release(ROOT, folder, "0.0.1")

    def test_an_authentic_archive_from_another_source_commit_is_rejected(self):
        with tempfile.TemporaryDirectory() as temporary:
            folder = Path(temporary)
            manifest = ""
            for platform in PLATFORMS:
                name = f"draft_0.0.1_{platform}.tar.gz"
                raw = platform.encode()
                (folder / name).write_bytes(raw)
                manifest += hashlib.sha256(raw).hexdigest() + "  " + name + "\n"
            (folder / "checksums.txt").write_text(manifest)
            (folder / "checksums.txt.sigstore.json").write_text("bundle")
            def verify(command, **kwargs):
                if command[0] == "gh":
                    requested = command[command.index("--source-digest") + 1] if "--source-digest" in command else None
                    if requested != "b" * 40:
                        raise subprocess.CalledProcessError(1, command)
                return subprocess.CompletedProcess(command, 0)
            with patch.object(package.subprocess, "run", side_effect=verify), patch.object(package.subprocess, "check_output", side_effect=["c" * 40, "a" * 40, b"tree"]), self.assertRaises(subprocess.CalledProcessError):
                package.authenticate_release(ROOT, folder, "0.0.1")

    def test_a_tag_ref_change_cannot_replace_the_verified_source(self):
        with tempfile.TemporaryDirectory() as temporary:
            folder = Path(temporary)
            manifest = ""
            for platform in PLATFORMS:
                name = f"draft_0.0.1_{platform}.tar.gz"
                raw = platform.encode()
                (folder / name).write_bytes(raw)
                manifest += hashlib.sha256(raw).hexdigest() + "  " + name + "\n"
            (folder / "checksums.txt").write_text(manifest)
            (folder / "checksums.txt.sigstore.json").write_text("bundle")
            original, replacement = "1" * 40, "2" * 40
            targets = {original: "a" * 40, replacement: "b" * 40}
            references = {"v0.0.1": original}
            verified = []
            def resolve(command, **kwargs):
                name = command[-1]
                if command[1] == "archive":
                    return name.encode()
                name = name.removeprefix("refs/tags/")
                if name.endswith("^{tag}"):
                    return references[name[:-6]]
                target = name.split("^", 1)[0]
                return targets[references.get(target, target)]
            def verify(command, **kwargs):
                if command[0] == "git":
                    verified.append(references.get(command[-1], command[-1]))
                    references["v0.0.1"] = replacement
                return subprocess.CompletedProcess(command, 0)
            with patch.object(package.subprocess, "run", side_effect=verify), patch.object(package.subprocess, "check_output", side_effect=resolve):
                commit, trusted, _ = package.authenticate_release(ROOT, folder, "0.0.1")
            self.assertEqual(verified, [original])
            self.assertEqual(commit, targets[original])
            self.assertEqual(trusted, targets[original].encode())

    def test_resource_budgets_reject_archive_bombs_without_large_allocations(self):
        data = archive({"file": b"ok", "other": b"more"})
        for name, limit in [("MAX_ARCHIVE_BYTES", 1), ("MAX_MEMBER_BYTES", 1), ("MAX_TREE_BYTES", 1), ("MAX_MEMBERS", 1)]:
            with self.subTest(name=name), patch.object(package, name, limit), self.assertRaises(ValueError):
                package.archive_files(data, "")
        with self.assertRaises(ValueError):
            package.archive_files(archive({"other/file": b"x"}), "expected")
        with self.assertRaises(ValueError):
            package.archive_files(archive({"root": b"x"}), "root")

    def test_directory_entries_cannot_bypass_the_member_budget(self):
        directory = tarfile.TarInfo("extra/")
        directory.type = tarfile.DIRTYPE
        data = archive({"regular": b"ok"}, special=directory)
        with patch.object(package, "MAX_MEMBERS", 1), self.assertRaises(ValueError):
            package.archive_files(data, "")

    def test_expanded_tar_is_bounded_before_metadata_parsing(self):
        data = archive({"regular": b"ok"})
        for supplied in [data, gzip.compress(data)]:
            with self.subTest(compressed=supplied != data), patch.object(package, "MAX_TAR_BYTES", 1024, create=True), patch.object(package.tarfile, "open", side_effect=AssertionError("metadata parsed before its byte limit")), self.assertRaises(ValueError):
                package.archive_files(supplied, "")
        self.assertEqual(package.archive_files(gzip.compress(data), ""), package.archive_files(data, ""))

    def test_gzip_read_itself_is_bounded(self):
        class BudgetReader(io.BytesIO):
            def read(self, size=-1):
                if size < 0 or size > 1025:
                    raise AssertionError("requested unbounded decompression")
                return super().read(size)
        data = archive({"regular": b"ok"})
        supplied = gzip.compress(data)
        with patch.object(package, "MAX_TAR_BYTES", 1024), patch.object(package.gzip, "GzipFile", return_value=BudgetReader(data)), self.assertRaises(ValueError):
            package.tar_data(supplied)

    def test_input_growth_cannot_turn_a_bounded_read_into_an_unlimited_read(self):
        class GrowingReader(io.BytesIO):
            def read(self, size=-1):
                if size < 0 or size > 3:
                    raise AssertionError("reader requested unbounded input")
                return super().read(size)
        with tempfile.TemporaryDirectory() as temporary:
            path = Path(temporary) / "input"
            path.write_bytes(b"ok")
            with patch.object(Path, "open", return_value=GrowingReader(b"grew")), self.assertRaises(ValueError):
                package.bounded_bytes(path, 2)

    def test_compressed_source_digest_and_empty_root_validation(self):
        files = {"CITATION.cff": b"version: 0.0.1\n", "go.mod": b"module example\n\ngo 1.26\n"}
        supplied = gzip.compress(archive(files, "safe/"))
        metadata = package.source_archive(supplied, archive(files), "0.0.1", "a" * 40)
        self.assertEqual(metadata["sha256"], hashlib.sha256(supplied).hexdigest())
        directory = tarfile.TarInfo(".")
        directory.type = tarfile.DIRTYPE
        with self.assertRaises(ValueError):
            package.source_archive(archive({}, special=directory), archive({}), "0.0.1", "a" * 40)

    def test_declared_versions_and_templates_are_checked_before_writing(self):
        for version in ["latest", "0.0.1; command"]:
            with self.assertRaises(ValueError):
                package.recipes(ROOT, version, self.manifest, self.source)
        with self.assertRaises(ValueError):
            package.checksum_entries("x" * (256 * 1024 + 1), "0.0.1")
        with self.assertRaises(ValueError):
            package.checksum_entries("malformed", "0.0.1")
        with self.assertRaises(ValueError):
            package.source_fields({})
        with tempfile.TemporaryDirectory() as temporary:
            path = Path(temporary) / "template"
            for content in ["@@UNKNOWN@@", "@@broken"]:
                path.write_text(content)
                with self.assertRaises(ValueError):
                    package.render(path, {})
            with self.assertRaises(ValueError):
                package.render(Path(temporary) / "absent", {})
            with self.assertRaises(ValueError):
                package.bounded_file(path, 0)

    def test_source_metadata_comes_from_matching_release_manifests(self):
        good = {"CITATION.cff": b"version: 0.0.1\n", "go.mod": b"module example\n\ngo 1.26\n"}
        data = archive(good, "safe/")
        self.assertEqual(package.source_archive(data, archive(good), "0.0.1", "a" * 40)["go"], "1.26.0")
        for changed in [dict(good, **{"CITATION.cff": b"version: 0.0.2\n"}), dict(good, **{"go.mod": b"module example\n"}), {"CITATION.cff": good["CITATION.cff"]}, {"go.mod": good["go.mod"]}]:
            with self.assertRaises(ValueError):
                package.source_archive(archive(changed, "safe/"), archive(changed), "0.0.1", "a" * 40)
        with self.assertRaises(ValueError):
            package.source_archive(archive({}), archive({}), "0.0.1", "a" * 40)
        directory = tarfile.TarInfo("safe/")
        directory.type = tarfile.DIRTYPE
        self.assertEqual(package.archive_files(archive({}, special=directory), "safe"), {})

    def test_script_entrypoint_explains_required_authenticated_inputs(self):
        with patch.object(sys, "argv", [str(SPEC.origin), "--help"]), self.assertRaises(SystemExit) as result:
            runpy.run_path(SPEC.origin, run_name="__main__")
        self.assertEqual(result.exception.code, 0)


if __name__ == "__main__":
    unittest.main()
