import json
import subprocess
import sys
from pathlib import Path

import pytest

from finfocus.plugin import Plugin, metadata, plugin_info
from finfocus.plugin.testing import loopback
from finfocus.v1 import costsource_pb2 as pb

ROOT = Path(__file__).resolve().parents[1]


def test_cli(tmp_path):
    cmd = [sys.executable, str(ROOT / "examples/plugin.py")]

    def call(*args):
        return subprocess.run(
            [*cmd, *args], capture_output=True, text=True, check=True, timeout=10
        ).stdout

    assert call("--version").strip() == "1.0.0"
    assert json.loads(call("info", "--format", "json"))["data"]["name"] == "python-example"
    call("validate-config")
    path = tmp_path / "manifest.json"
    call(
        "manifest",
        "--author",
        "Example",
        "--description",
        "Example Python plugin",
        "--installation-method",
        "binary",
        "--output",
        str(path),
    )
    assert json.loads(path.read_text())["metadata"]["name"] == "python-example"


def test_metrics():
    from urllib.request import urlopen

    from finfocus.plugin.observability import Metrics

    metrics = Metrics()
    plugin = Plugin(plugin_info("test", "1.0.0"), metrics=metrics)
    with metrics.listen() as http, loopback(plugin) as client:
        client.Name(pb.NameRequest(), timeout=2)
        with urlopen(f"http://127.0.0.1:{http}/metrics", timeout=2) as reply:
            assert b"finfocus.v1.CostSourceService.Name" in reply.read()


@pytest.mark.parametrize(
    "invalid",
    [
        {"1": "a"},
        {"key": "a\n"},
        {"key": ""},
        {"Key": "a", "key": "b"},
        {"key": "x" * 4097},
        {"token-bin": "a"},
    ],
)
def test_invalid_metadata(invalid):
    with pytest.raises(ValueError):
        metadata.call_metadata(invalid)


def test_combined_credential_limit():
    defaults = metadata.call_metadata({f"key{i}": "demo" for i in range(16)})
    with pytest.raises(ValueError):
        metadata.merged_metadata(defaults, {"extra": "demo"}, None)


def test_server_reads_call_metadata():
    seen = {}

    class Probe(Plugin):
        def Supports(self, request, context):
            seen.update(credentials=metadata.credentials(context), trace=metadata.trace_id(context))
            return pb.SupportsResponse()

    with loopback(Probe(plugin_info("probe", "1.0.0"))) as client:
        sent = metadata.call_metadata({"Token": "demo"}, "a" * 32)
        client.Supports(pb.SupportsRequest(), timeout=2, metadata=sent)
    assert seen == {"credentials": {"token": "demo"}, "trace": "a" * 32}
