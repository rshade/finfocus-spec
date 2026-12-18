import json
import logging
import os
import select
import signal
import socket
import subprocess
import sys
from pathlib import Path

import grpc
import pytest

from finfocus.plugin import Plugin, metadata, plugin_info
from finfocus.plugin.observability import configure_logging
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


@pytest.fixture
def sdk_logger(monkeypatch):
    for name in list(os.environ):
        if name.endswith(("_LOG_LEVEL", "_LOG_FILE", "_LOG_FORMAT")):
            monkeypatch.delenv(name)
    log = logging.getLogger("finfocus")
    saved = (log.handlers[:], log.level, log.propagate)
    yield log
    for handler in log.handlers:
        if handler not in saved[0]:
            handler.close()
    log.handlers[:], log.level, log.propagate = saved


def _free_port():
    with socket.socket() as sock:
        sock.bind(("127.0.0.1", 0))
        return sock.getsockname()[1]


@pytest.mark.skipif(sys.platform == "win32", reason="select() needs a socket on Windows")
@pytest.mark.parametrize(
    ("args", "env_port"),
    [(["serve", "--port"], None), (["--port"], None), (["--port"], "1")],
    ids=["serve", "bare", "overrides-env"],
)
def test_cli_port(args, env_port):
    port = _free_port()
    env = {**os.environ, "FINFOCUS_PLUGIN_PORT": env_port or ""}
    proc = subprocess.Popen(
        [sys.executable, str(ROOT / "examples/plugin.py"), *args, str(port)],
        stdout=subprocess.PIPE,
        stderr=subprocess.DEVNULL,
        text=True,
        env=env,
    )
    try:
        assert select.select([proc.stdout], [], [], 10)[0], "no port announcement"
        assert proc.stdout.readline() == f"PORT={port}\n"
    finally:
        proc.send_signal(signal.SIGTERM)
        proc.wait(timeout=10)


def test_configure_logging_twice(sdk_logger, monkeypatch, tmp_path):
    user = logging.FileHandler(tmp_path / "user.log")
    sdk_logger.addHandler(user)
    first, second = tmp_path / "first.log", tmp_path / "second.log"
    monkeypatch.setenv("FINFOCUS_LOG_FILE", str(first))
    configure_logging()
    replaced = sdk_logger.handlers[-1]
    monkeypatch.setenv("FINFOCUS_LOG_FILE", str(second))
    configure_logging()
    assert replaced.stream is None
    sdk_logger.warning("once")
    assert first.read_text() == ""
    assert len(second.read_text().splitlines()) == 1
    assert len((tmp_path / "user.log").read_text().splitlines()) == 1
    assert [h.baseFilename for h in sdk_logger.handlers] == [
        str(tmp_path / "user.log"),
        str(second),
    ]


def test_rpc_log_has_trace_and_no_credentials(sdk_logger, monkeypatch, tmp_path):
    path = tmp_path / "plugin.log"
    monkeypatch.setenv("FINFOCUS_LOG_LEVEL", "debug")
    monkeypatch.setenv("FINFOCUS_LOG_FORMAT", "json")
    monkeypatch.setenv("FINFOCUS_LOG_FILE", str(path))
    configure_logging()
    trace = "b" * 32
    with loopback(Plugin(plugin_info("test", "1.0.0"))) as client:
        sent = metadata.call_metadata({"Token": "sentinel-secret"}, trace)
        client.Name(pb.NameRequest(), timeout=2, metadata=sent)
    text = path.read_text()
    records = [json.loads(line) for line in text.splitlines()]
    assert {
        "level": "DEBUG",
        "message": "RPC finfocus.v1.CostSourceService.Name OK",
        "trace_id": trace,
    }.items() <= records[-1].items()
    assert "sentinel-secret" not in text


def test_metrics_record_failures():
    from finfocus.plugin.observability import Metrics

    class Failing(Plugin):
        def Supports(self, request, context):
            context.abort(grpc.StatusCode.INVALID_ARGUMENT, "bad resource")

        def EstimateCost(self, request, context):
            raise RuntimeError("sentinel-secret")

    metrics = Metrics()
    with loopback(Failing(plugin_info("test", "1.0.0"), metrics=metrics)) as client:
        with pytest.raises(grpc.RpcError) as aborted:
            client.Supports(pb.SupportsRequest(), timeout=2)
        with pytest.raises(grpc.RpcError) as crashed:
            client.EstimateCost(pb.EstimateCostRequest(), timeout=2)
    assert aborted.value.code() == grpc.StatusCode.INVALID_ARGUMENT
    assert crashed.value.code() == grpc.StatusCode.INTERNAL
    assert "sentinel-secret" not in crashed.value.details()
    for method, code in (("Supports", "INVALID_ARGUMENT"), ("EstimateCost", "INTERNAL")):
        name = f"finfocus.v1.CostSourceService.{method}"
        sample = metrics.registry.get_sample_value
        assert sample("finfocus_plugin_requests_total", {"method": name, "code": code}) == 1
        assert sample("finfocus_plugin_duration_seconds_count", {"method": name}) == 1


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
