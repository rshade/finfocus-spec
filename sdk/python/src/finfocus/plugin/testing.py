"""Configurable RPC doubles and real loopback transport for tests."""

from __future__ import annotations

import subprocess
from collections.abc import Iterator, Sequence
from contextlib import contextmanager
from typing import Any
from unittest.mock import Mock

import grpc
from google.protobuf.message_factory import GetMessageClass

from finfocus.v1 import costsource_pb2 as pb

from . import Plugin, plugin_info
from .server import running
from .services import METHODS, STUBS

# The bridge stops a launched plugin with SIGTERM, then SIGKILL after Go's 5 s
# DefaultBinaryShutdownTimeout. Wait past that before forcing the bridge down.
_STOP_GRACE = 10


class MockPlugin(Plugin):
    """Configure e.g. plugin.Supports.return_value or plugin.Supports.side_effect."""

    def __init__(self, info: pb.GetPluginInfoResponse | None = None) -> None:
        super().__init__(info or plugin_info("mock", "1.0.0"))
        for method in METHODS.values():
            default = (
                getattr(self, method.name) if method.name in ("Name", "GetPluginInfo") else None
            )
            setattr(self, method.name, Mock(name=method.name, wraps=default))
        self.reset()

    def reset(self) -> None:
        """Clear recorded calls, responses, and errors."""
        for method in METHODS.values():
            mock = getattr(self, method.name)
            mock.reset_mock(return_value=True, side_effect=True)
            if method.name not in ("Name", "GetPluginInfo"):
                mock.return_value = GetMessageClass(method.output_type)()

    def fail(self, method: str, code: grpc.StatusCode, details: str) -> None:
        if method not in METHODS:
            raise ValueError(method)
        getattr(self, method).side_effect = lambda request, context: context.abort(code, details)


@contextmanager
def loopback(plugin: Plugin, service: str = "CostSourceService") -> Iterator[Any]:
    """Yield a generated client and close the channel and server on exit."""
    with running(plugin, grace=0) as port, grpc.insecure_channel(f"127.0.0.1:{port}") as channel:
        yield STUBS[service](channel)


def conformance(
    *,
    address: str | None = None,
    command: Sequence[str] | None = None,
    level: str = "basic",
    timeout: float = 120,
    sample_resource: pb.ResourceDescriptor | None = None,
) -> dict[str, Any]:
    """Run the Go suite against an isolated test plugin. Standard probes can change state.

    sample_resource is the ResourceDescriptor the suite sends in place of Go's default one.
    On timeout or KeyboardInterrupt, a launched plugin is stopped before the exception
    propagates.
    """
    import json

    from ._rules import _BINARY, _encode

    if bool(address) == bool(command) or isinstance(command, str):
        raise ValueError("provide one address or an executable argument list")
    if sample_resource is not None and not isinstance(sample_resource, pb.ResourceDescriptor):
        raise TypeError("sample_resource must be a ResourceDescriptor")
    # Use a dedicated process. A plugin in this interpreter can call the rules
    # worker while conformance is waiting for its RPCs.
    payload = json.dumps(
        {
            "Op": "certify",
            "Format": level,
            "Data": (address or "").encode(),
            "Tokens": list(command or []),
            "Request": b"" if sample_resource is None else sample_resource.SerializeToString(),
        },
        default=_encode,
    )
    with subprocess.Popen(
        [_BINARY],
        text=True,
        stdin=subprocess.PIPE,
        stdout=subprocess.PIPE,
        stderr=subprocess.PIPE,
    ) as bridge:
        try:
            stdout, stderr = bridge.communicate(payload, timeout=timeout)
        except BaseException:
            _stop_bridge(bridge)
            raise
    if bridge.returncode:
        raise subprocess.CalledProcessError(bridge.returncode, bridge.args, stdout, stderr)
    report = json.loads(stdout)
    if report["Error"]:
        raise RuntimeError(report["Error"])
    return report["Value"]


def _stop_bridge(bridge):
    """Let the bridge stop the plugin's process group, then force it down."""
    bridge.terminate()
    try:
        bridge.communicate(timeout=_STOP_GRACE)
    except subprocess.TimeoutExpired:
        bridge.kill()
        bridge.communicate()
