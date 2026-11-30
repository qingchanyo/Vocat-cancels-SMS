"""Exercise bundle installation preparation without modifying the host."""
import hashlib
import os
from pathlib import Path
import re
import subprocess
import tempfile
import unittest

SCRIPTS = Path(__file__).resolve().parent
SOURCE = (SCRIPTS / "install.sh").read_text()


def function(name):
    return re.search(rf"^{name}\(\) \{{.*?^\}}", SOURCE, re.M | re.S).group(0)


class BundleInstallerTests(unittest.TestCase):
    def setUp(self):
        self.temp = tempfile.TemporaryDirectory()
        self.addCleanup(self.temp.cleanup)
        self.root = Path(self.temp.name)
        self.bundle = self.root / "bundle with spaces"
        self.bundle.mkdir()
        (self.bundle / "VERSION").write_text("v0.4.3-plus86-e911.1\n")
        for arch in ["amd64", "386", "arm64", "armv7"]:
            (self.bundle / f"vocat-linux-{arch}").write_text("#!/bin/sh\n[ \"$1\" = version ]\n")
        self.checksums()

    def checksums(self):
        paths = sorted(p for p in self.bundle.iterdir() if p.name != "SHA256SUMS")
        (self.bundle / "SHA256SUMS").write_text("".join(
            f"{hashlib.sha256(p.read_bytes()).hexdigest()}  {p.name}\n" for p in paths
        ))

    def run_shell(self, body, machine="aarch64", bits="64", target=""):
        prelude = '''set -euo pipefail
msg() { printf '%s\\n' "$2"; }
die() { printf '%s\\n' "$2" >&2; exit 1; }
curl() { echo 'UNEXPECTED_NETWORK' >&2; exit 90; }
uname() { printf '%s\\n' "$TEST_MACHINE"; }
getconf() { printf '%s\\n' "$TEST_BITS"; }
REPO=qingchanyo/Vocat-cancels-SMS
CURL_DL_OPTS=(-fsSL)
'''
        env = dict(os.environ, VOCAT_LOCAL_DIR=str(self.bundle), TEST_MACHINE=machine,
                   TEST_BITS=bits, TARGET_VERSION=target, ENV_DIR=str(self.root / "etc"),
                   ENV_FILE=str(self.root / "etc" / "env"))
        functions = "\n".join(function(n) for n in ["resolve_target_version", "detect_arch", "download_and_verify", "setup_env"])
        result = subprocess.run(["bash", "-c", prelude + functions + "\n" + body],
                                env=env, capture_output=True, text=True)
        self.assertNotIn("UNEXPECTED_NETWORK", result.stderr)
        return result

    def test_architectures_and_local_verification(self):
        for machine, bits, expected in [
            ("aarch64", "64", "arm64"), ("arm64", "64", "arm64"),
            ("aarch64", "32", "armv7"), ("armv7l", "32", "armv7"),
            ("x86_64", "64", "amd64"), ("x86_64", "32", "386"), ("i686", "32", "386"),
        ]:
            with self.subTest(machine=machine, bits=bits):
                result = self.run_shell("resolve_target_version; detect_arch; download_and_verify", machine, bits)
                self.assertEqual(result.returncode, 0, result.stderr)
                self.assertIn(f"bundled vocat-linux-{expected}", result.stdout)

    def test_tampered_binary_rejected(self):
        (self.bundle / "vocat-linux-arm64").write_text("tampered")
        result = self.run_shell("resolve_target_version; detect_arch; download_and_verify")
        self.assertNotEqual(result.returncode, 0)
        self.assertIn("SHA-256 verification failed", result.stderr)

    def test_non_executable_binary_rejected(self):
        (self.bundle / "vocat-linux-arm64").write_text("#!/bin/sh\nexit 1\n")
        self.checksums()
        result = self.run_shell("resolve_target_version; detect_arch; download_and_verify")
        self.assertNotEqual(result.returncode, 0)
        self.assertIn("cannot run on this host", result.stderr)

    def test_missing_asset_and_mismatched_version_rejected(self):
        result = self.run_shell("resolve_target_version", target="9.9.9")
        self.assertNotEqual(result.returncode, 0)
        (self.bundle / "vocat-linux-arm64").unlink()
        result = self.run_shell("resolve_target_version; detect_arch; download_and_verify")
        self.assertNotEqual(result.returncode, 0)

    def test_update_preserves_existing_environment_and_selects_private_repo(self):
        envdir = self.root / "etc"
        envdir.mkdir()
        (envdir / "env").write_text("VOCAT_ADDRESS=0.0.0.0:7576\nVOCAT_REPO=MengMengCode/VoCat\n")
        result = self.run_shell("setup_env")
        self.assertEqual(result.returncode, 0, result.stderr)
        self.assertEqual((envdir / "env").read_text(),
                         "VOCAT_ADDRESS=0.0.0.0:7576\nVOCAT_REPO=qingchanyo/Vocat-cancels-SMS\n")

    def test_wrapper_verifies_before_invoking_installer(self):
        (self.bundle / "install.sh").write_text((SCRIPTS / "install-bundle.sh").read_text())
        (self.bundle / "installer.sh").write_text('#!/bin/bash\nprintf "%s\\n%s\\n" "$VOCAT_LOCAL_DIR" "$VOCAT_REPO"\n')
        self.checksums()
        result = subprocess.run(["bash", str(self.bundle / "install.sh")], capture_output=True, text=True)
        self.assertEqual(result.returncode, 0, result.stderr)
        self.assertIn(str(self.bundle), result.stdout)
        self.assertIn("qingchanyo/Vocat-cancels-SMS", result.stdout)
        (self.bundle / "installer.sh").write_text("echo MUST_NOT_EXECUTE\n")
        result = subprocess.run(["bash", str(self.bundle / "install.sh")], capture_output=True, text=True)
        self.assertNotEqual(result.returncode, 0)
        self.assertNotIn("MUST_NOT_EXECUTE", result.stdout)


if __name__ == "__main__":
    unittest.main()
