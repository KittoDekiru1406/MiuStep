"""Exercise the release allowlist against a disposable project."""
import os
from pathlib import Path
import shutil
import subprocess
import sys
import tempfile
import unittest
from zipfile import ZipFile


class SourceExport(unittest.TestCase):
    def setUp(self):
        folder = tempfile.TemporaryDirectory()
        self.addCleanup(folder.cleanup)
        self.root = Path(folder.name)
        packaging = self.root / "packaging"
        packaging.mkdir()
        self.script = packaging / "source.py"
        shutil.copyfile(Path(__file__).resolve().parents[1] / "packaging/source.py", self.script)
        self.manifest = packaging / "source-files.txt"
        self.manifest.write_text("README.md\n", encoding="utf-8")
        self.readme = self.root / "README.md"
        self.readme.write_text("Stage under dist/root/usr/bin", encoding="utf-8")
        self.archive = self.root / "dist/MiuStep-source.zip"

    def export(self, ok=True):
        home = str(Path(os.path.abspath(os.sep)) / "root")
        proc = subprocess.run([sys.executable, str(self.script)], capture_output=True,
                              env=dict(os.environ, HOME=home, USERPROFILE=home))
        self.assertEqual(proc.returncode == 0, ok, proc.stderr)

    def test_relative_path_and_private_absolute_path(self):
        self.export()
        before = self.archive.read_bytes()
        home = Path(os.path.abspath(os.sep)) / "root"
        self.readme.write_text(f"File at {home / 'settings.json'}", encoding="utf-8")
        self.export(ok=False)
        self.assertEqual(self.archive.read_bytes(), before)

    def test_unlisted_file_and_invalid_paths(self):
        (self.root / "local.go").write_text("package local", encoding="utf-8")
        self.export()
        with ZipFile(self.archive) as archive:
            self.assertEqual(archive.namelist(), ["MiuStep/README.md"])
        for path in ["../outside", ".git/config", "README.md\nREADME.md"]:
            self.manifest.write_text(path + "\n", encoding="utf-8")
            self.export(ok=False)

    @unittest.skipIf(os.name == "nt", "Creating symbolic links may require elevation")
    def test_symlink(self):
        self.manifest.write_text("link.md\n", encoding="utf-8")
        (self.root / "link.md").symlink_to(self.readme)
        self.export(ok=False)


if __name__ == "__main__":
    unittest.main()
