import os
import subprocess
import sys
import tempfile
import unittest
from pathlib import Path


class ResultsTest(unittest.TestCase):
    def setUp(self):
        self.root = Path(self.enterContext(tempfile.TemporaryDirectory()))
        self.env = {k: v for k, v in os.environ.items() if not k.startswith("GIT_")}
        self.env["AGE_IDENTITY"] = "-"
        self.folder = self.root / "runs/trial"
        self.folder.mkdir(parents=True)
        self.archive = self.root / "runs/trial.tar.age"

    def results(self, *args, key=b"", check=True):
        return subprocess.run([sys.executable, Path(__file__).with_name("results.py").resolve(), *args],
                              cwd=self.root, env=self.env, input=key, capture_output=True, check=check)

    def test_authenticate_before_restore(self):
        key = subprocess.check_output(["age-keygen"], stderr=subprocess.PIPE)
        recipient = subprocess.check_output(["age-keygen", "-y"], input=key)
        (self.root / "recipients.txt").write_bytes(recipient)
        report = self.folder / "claims.json"
        data = b"private" * 10000
        report.write_bytes(data)
        self.results("encrypt", "runs/trial")
        self.folder.rename(self.root / "original")
        encrypted = self.archive.read_bytes()
        self.archive.write_bytes(encrypted[:-1])
        self.assertNotEqual(self.results("decrypt", "runs/trial", key=key, check=False).returncode, 0)
        self.assertFalse(self.folder.exists())
        self.archive.write_bytes(encrypted)
        self.results("verify", "runs/trial", key=key)
        self.assertFalse(self.folder.exists())
        self.results("decrypt", "runs/trial", key=key)
        self.assertEqual(report.read_bytes(), data)

    def test_staged_plaintext_is_rejected_without_logging_it(self):
        subprocess.run(["git", "init", "-q"], cwd=self.root, env=self.env, check=True)
        self.archive.write_bytes(b"private review text in a misnamed file")
        subprocess.run(["git", "add", "-f", self.archive], cwd=self.root, env=self.env, check=True)
        self.archive.unlink()
        result = self.results("check", check=False)
        self.assertNotEqual(result.returncode, 0)
        self.assertIn(b"trial.tar.age", result.stderr)
        self.assertNotIn(b"private review", result.stdout + result.stderr)
