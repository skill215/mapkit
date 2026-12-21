# SPDX-AI-Disclosure: ai-generated
# SPDX-AI-Model: GPT-6
# SPDX-AI-Provider: OpenAI
# SPDX-AI-Scope: Candidate isolation and archive tests in disposable Git repositories.
# SPDX-AI-Date: 2026-12-21

"""Exercise the release and preview modes without publishing a module."""

from pathlib import Path
import subprocess
import tempfile
import unittest
from unittest.mock import patch
import zipfile

import check_candidate as candidate


class CandidateTest(unittest.TestCase):
    def setUp(self):
        directory = tempfile.TemporaryDirectory()
        self.addCleanup(directory.cleanup)
        self.root = Path(directory.name).resolve()
        self.proxy = self.root / "proxy"
        self.repo = self.root / "repo"
        self.repo.mkdir()
        self.git("init", "-q")
        self.git("config", "core.hooksPath", "/dev/null")
        self.git("config", "status.showUntrackedFiles", "no")
        for name in candidate.REQUIRED:
            path = self.repo / name
            path.parent.mkdir(parents=True, exist_ok=True)
            path.write_bytes((candidate.ROOT / name).read_bytes())
        self.commit()
        self.enterContext(patch.object(candidate, "ROOT", self.repo))

    def git(self, *args):
        return subprocess.check_output(["git", *args], cwd=self.repo)

    def commit(self):
        self.git("add", "-f", ".")
        self.git("-c", "user.name=Fixture", "-c", "user.email=fixture@example.invalid",
                 "commit", "-qm", "Synthetic candidate", "--no-gpg-sign")

    def test_hidden_untracked_file_requires_preview(self):
        extra = "unintended-preview.md"
        (self.repo / extra).write_bytes((self.repo / "README.md").read_bytes())
        self.assertEqual(self.git("status", "--porcelain"), b"")
        with self.assertRaisesRegex(SystemExit, "clean checkout"):
            candidate.inventory(False)
        self.assertIn(extra, candidate.inventory(True))

    def test_external_test_binary_is_compile_only_and_exclusive(self):
        target = self.root / "guest.test"

        def compile_tests(*args):
            self.assertEqual(args, ("test", "-mod=readonly", "-race", "-tags", "mapkit_sctp",
                                    "-c", "-o", str(self.root / "consumer.test"), "."))
            Path(args[-2]).write_bytes(b"test executable")

        candidate.export_loopback(compile_tests, self.root, target)
        self.assertEqual(target.read_bytes(), b"test executable")
        self.assertEqual(target.stat().st_mode & 0o777, 0o700)
        target.write_bytes(b"existing file")
        with self.assertRaises(FileExistsError):
            candidate.export_loopback(compile_tests, self.root, target)
        self.assertEqual(target.read_bytes(), b"existing file")

    def test_tracked_changes(self):
        (self.repo / "README.md").write_text("changed")
        for staged in (False, True):
            with self.subTest(staged=staged):
                if staged:
                    self.git("add", "README.md")
                with self.assertRaisesRegex(SystemExit, "clean checkout"):
                    candidate.inventory(False)

    def test_commit_bytes_survive_checkout_changes(self):
        revision = self.git("rev-parse", "HEAD").decode().strip()
        snapshot = candidate.inventory(False)
        # Simulate changes in the gap between validation and packaging.
        for name in ("README.md", "go.mod", "go.sum"):
            (self.repo / name).write_text("changed")
        self.commit()
        candidate.package(self.proxy, snapshot)
        base = self.proxy / candidate.MODULE / "@v"
        expected = {name: self.git("show", f"{revision}:{name}") for name in candidate.REQUIRED}
        self.assertEqual(snapshot, expected)
        self.assertEqual((base / f"{candidate.VERSION}.mod").read_bytes(), expected["go.mod"])
        with zipfile.ZipFile(base / f"{candidate.VERSION}.zip") as archive:
            prefix = f"{candidate.MODULE}@{candidate.VERSION}/"
            self.assertCountEqual(archive.namelist(), [prefix + name for name in expected])
            for name, data in expected.items():
                self.assertEqual(archive.read(prefix + name), data)

    def test_index_flag_cannot_substitute_local_file(self):
        self.git("update-index", "--assume-unchanged", "README.md")
        (self.repo / "README.md").write_text("local change")
        self.assertEqual(candidate.inventory(False)["README.md"], self.git("show", "HEAD:README.md"))

    def test_symlink_rejected(self):
        (self.repo / "link.md").symlink_to("README.md")
        self.commit()
        for preview in (True, False):
            with self.subTest(preview=preview):
                with self.assertRaisesRegex(SystemExit, "regular source"):
                    candidate.inventory(preview)

    def test_required_example_missing(self):
        self.git("rm", "-q", "examples/srism/main.go")
        self.commit()
        with self.assertRaisesRegex(SystemExit, "examples/srism/main.go"):
            candidate.inventory(False)

    def test_committed_replacement_rejected(self):
        with (self.repo / "go.mod").open("a") as mod:
            mod.write("\nreplace example.org/dep => ../other\n")
        self.commit()
        with self.assertRaisesRegex(SystemExit, "replacement directive"):
            candidate.inventory(False)

    def test_download_must_match_snapshot(self):
        source = self.root / "download"
        source.mkdir()
        file = source / "go.mod"
        snapshot = {"go.mod": b"expected"}
        with self.assertRaisesRegex(SystemExit, "file set differs"):
            candidate.verify_download(source, snapshot)
        file.write_bytes(b"wrong")
        with self.assertRaisesRegex(SystemExit, "contents differ"):
            candidate.verify_download(source, snapshot)
        file.write_bytes(snapshot["go.mod"])
        candidate.verify_download(source, snapshot)
        (source / "other").touch()
        with self.assertRaisesRegex(SystemExit, "file set differs"):
            candidate.verify_download(source, snapshot)

    def test_released_clients_and_api_are_commit_bound(self):
        baseline = candidate.clean_revision()
        with patch.dict(candidate.BASELINES, dict.fromkeys(candidate.BASELINES, baseline)):
            sample = "examples/srism/main.go"
            with (self.repo / sample).open("ab") as source:
                source.write(b"\n// Synthetic candidate edit.\n")
            self.commit()
            snapshot = candidate.inventory(False)
            for version in candidate.BASELINES:
                with self.subTest(version=version):
                    previous = candidate.previous_release(snapshot, version)
                    self.assertEqual(previous[sample], self.git("show", f"{baseline}:{sample}"))
                    self.assertNotEqual(previous[sample], snapshot[sample])
                    snapshot[f"docs/api-{version}.md"] = b"regenerated"
                    with self.assertRaisesRegex(SystemExit, "differs from the release"):
                        candidate.previous_release(snapshot, version)

    def test_clients_exclude_library_code(self):
        demo = self.root / "client"
        public = {
            "runtime_test.go": b"package mapkit_test\n",
            "codec/wire_test.go": b"// header\npackage codec_test\n",
            "codec/testdata/sample.hex": b"00",
            "examples/hello/main.go": b"package main\n",
        }
        private = {
            "go.mod": b"module wrong",
            "codec/wire.go": b"package codec\n",
            "codec/wire_internal_test.go": b"package codec\n",
            "internal/dialogue/table_test.go": b"package dialogue_test\n",
        }
        candidate.write_clients(demo, public | private)
        actual = {p.relative_to(demo).as_posix(): p.read_bytes() for p in demo.rglob("*") if p.is_file()}
        self.assertEqual(actual, public)
        with self.assertRaisesRegex(SystemExit, "Missing external"):
            candidate.write_clients(self.root / "empty", private)

    def test_digest_includes_names_and_bytes(self):
        digest = candidate.inventory_digest
        self.assertEqual(digest({"a": b"a", "b": b"b"}), digest({"b": b"b", "a": b"a"}))
        self.assertNotEqual(digest({"a": b"a"}), digest({"b": b"a"}))
        self.assertNotEqual(digest({"a": b"a"}), digest({"a": b"b"}))

    def test_publication_targets_the_reviewed_release(self):
        version = candidate.RELEASE
        self.assertNotIn(candidate.CANDIDATE, candidate.BASELINES)
        if candidate.CANDIDATE != version:
            self.assertIn(version, candidate.BASELINES)
        workflow = (self.repo / ".github/workflows/ci.yml").read_text()
        self.assertEqual(workflow.count(f"github.ref == 'refs/tags/{version}'"), 2)
        self.assertIn(f"for ref in main {version}; do", workflow)
        self.assertIn(f"gh release create {version} ", workflow)
        self.assertIn(f'--title "mapkit {version}"', workflow)
        self.assertIn(f"/blob/{version}/docs/api-{version}.md", workflow)
        self.assertIn("python3 scripts/check_candidate.py --release", workflow)
        self.assertLess(workflow.index("go list -mod=readonly -m -json all"),
                        workflow.index("python3 scripts/check_candidate.py"))
        self.assertIn("github.event.created && !github.event.deleted", workflow)
        self.assertIn("needs.test.outputs.release_commit", workflow)
        self.assertIn("--verify-tag", workflow)
        self.assertIn(f"diff -u docs/api-{candidate.CANDIDATE}.md ", workflow)
        if candidate.CANDIDATE != version:
            self.assertNotIn(f"refs/tags/{candidate.CANDIDATE}", workflow)
            self.assertNotIn(f"gh release create {candidate.CANDIDATE} ", workflow)
        for name in ("README.md", "CHANGELOG.md", ".github/workflows/ci.yml"):
            with self.subTest(name=name):
                self.assertIn(f"go get {candidate.MODULE}@{version}", (self.repo / name).read_text())

    def test_release_tag_must_match_clean_head(self):
        self.git("-c", "user.name=Fixture", "-c", "user.email=fixture@example.invalid",
                 "tag", "--no-sign", "-a", candidate.RELEASE, "-m", "Synthetic release")
        self.git("update-ref", "refs/remotes/origin/main", "HEAD")
        self.assertEqual(candidate.release_version(candidate.clean_revision()), candidate.RELEASE)
        (self.repo / "README.md").write_text("different revision")
        self.commit()
        with self.assertRaisesRegex(SystemExit, "does not identify"):
            candidate.release_version(candidate.clean_revision())
        self.git("update-ref", "refs/remotes/origin/main", "HEAD")
        self.git("checkout", "--quiet", "--detach", candidate.RELEASE)
        with self.assertRaisesRegex(SystemExit, "origin/main"):
            candidate.release_version(candidate.clean_revision())


if __name__ == "__main__":
    unittest.main()
