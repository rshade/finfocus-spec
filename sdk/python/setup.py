"""Build a Python-version-independent wheel with a local Go rules executable."""

import os
import subprocess
import sys
from pathlib import Path

from setuptools import setup
from setuptools.command.bdist_wheel import bdist_wheel
from setuptools.command.build_py import build_py

# The oldest macOS that the Go version in go.mod supports. test_wheel.py compares it with the
# executable, so a Go upgrade that raises it fails there.
MACOS_MINIMUM = "13_0"
MACOS_MACHINES = {"amd64": "x86_64", "arm64": "arm64"}


class PlatformWheel(bdist_wheel):
    def finalize_options(self):
        super().finalize_options()
        self.root_is_pure = False

    def get_tag(self):
        platform = super().get_tag()[2]
        # The helper is statically linked with CGO disabled and has no libc dependencies.
        if platform in ("linux_x86_64", "linux_aarch64"):
            platform = platform.replace("linux_", "manylinux_2_17_")
        elif sys.platform == "darwin":
            # A universal2 Python still gets a helper for one architecture, the one Go targets.
            goarch = subprocess.check_output(["go", "env", "GOARCH"], text=True).strip()
            platform = f"macosx_{MACOS_MINIMUM}_{MACOS_MACHINES[goarch]}"
        return "py3", "none", platform


class BuildSDK(build_py):
    def run(self):
        super().run()
        name = "rules.exe" if os.name == "nt" else "rules"
        target = Path(self.build_lib, "finfocus", "plugin", name)
        target.parent.mkdir(parents=True, exist_ok=True)
        subprocess.run(
            ["go", "build", "-trimpath", "-ldflags=-s -w", "-o", str(target), "./bridge"],
            env={**os.environ, "CGO_ENABLED": "0"},
            check=True,
        )


setup(cmdclass={"build_py": BuildSDK, "bdist_wheel": PlatformWheel})
