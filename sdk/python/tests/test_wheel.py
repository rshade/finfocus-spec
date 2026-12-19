"""The installed wheel's platform tag must describe the Go executable inside it."""

import struct
import sys
from importlib.metadata import distribution

import pytest

from finfocus.plugin import _rules

ELF_MACHINES = {62: "x86_64", 183: "aarch64"}
MACH_O_CPUS = {0x01000007: "x86_64", 0x0100000C: "arm64"}
LC_VERSION_MIN_MACOSX = 0x24
LC_BUILD_VERSION = 0x32


def _binary_platform(data):
    if data[:5] == b"\x7fELF\x02":
        return "linux", ELF_MACHINES[struct.unpack_from("<H", data, 18)[0]]
    if data[:4] != b"\xcf\xfa\xed\xfe":
        raise ValueError(f"not a single-architecture ELF or Mach-O executable: {data[:4]!r}")
    cpu, commands = struct.unpack_from("<I8xI", data, 4)
    offset = 32
    for _ in range(commands):
        command, size = struct.unpack_from("<II", data, offset)
        if command in (LC_BUILD_VERSION, LC_VERSION_MIN_MACOSX):
            # The build version command holds the platform number before the minimum OS.
            at = offset + (12 if command == LC_BUILD_VERSION else 8)
            minimum = struct.unpack_from("<I", data, at)[0]
            return f"macosx_{minimum >> 16}_{minimum >> 8 & 0xFF}", MACH_O_CPUS[cpu]
        offset += size
    raise ValueError("the Mach-O executable names no minimum macOS version")


@pytest.mark.skipif(sys.platform == "win32", reason="no Windows wheel is published")
def test_platform_tag_matches_the_rules_executable():
    wheel = distribution("finfocus-plugin-sdk").read_text("WHEEL")
    tags = [line.removeprefix("Tag: ") for line in wheel.splitlines() if line.startswith("Tag: ")]
    system, machine = _binary_platform(_rules._BINARY.read_bytes())
    assert len(tags) == 1
    assert tags[0].startswith(f"py3-none-{'manylinux' if system == 'linux' else system}_")
    assert tags[0].endswith(f"_{machine}")
