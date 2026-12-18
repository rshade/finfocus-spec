"""Configurable RPC doubles and real loopback transport for tests."""

from contextlib import contextmanager
from unittest.mock import Mock

import grpc
from google.protobuf.message_factory import GetMessageClass

from finfocus.v1 import costsource_pb2 as pb

from . import Plugin, plugin_info
from .server import running
from .services import METHODS, STUBS


class MockPlugin(Plugin):
    """Configure e.g. plugin.Supports.return_value or plugin.Supports.side_effect."""

    def __init__(self, info=None):
        super().__init__(info or plugin_info("mock", "1.0.0"))
        for method in METHODS.values():
            default = (
                getattr(self, method.name) if method.name in ("Name", "GetPluginInfo") else None
            )
            setattr(self, method.name, Mock(name=method.name, wraps=default))
        self.reset()

    def reset(self):
        """Clear recorded calls, responses, and errors."""
        for method in METHODS.values():
            mock = getattr(self, method.name)
            mock.reset_mock(return_value=True, side_effect=True)
            if method.name not in ("Name", "GetPluginInfo"):
                mock.return_value = GetMessageClass(method.output_type)()

    def fail(self, method: str, code: grpc.StatusCode, details: str):
        if method not in METHODS:
            raise ValueError(method)
        getattr(self, method).side_effect = lambda request, context: context.abort(code, details)


@contextmanager
def loopback(plugin: Plugin, service="CostSourceService"):
    """Yield a generated client and close the channel and server on exit."""
    with running(plugin, grace=0) as port, grpc.insecure_channel(f"127.0.0.1:{port}") as channel:
        yield STUBS[service](channel)


def conformance(*, address=None, command=None, level="basic", timeout=120, sample_resource=None):
    """Run the Go suite against an isolated test plugin. Standard probes can change state.

    sample_resource is the ResourceDescriptor the suite sends in place of Go's default one.
    """
    import json
    import subprocess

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
    result = subprocess.run(
        [_BINARY], text=True, input=payload, capture_output=True, timeout=timeout, check=True
    )
    report = json.loads(result.stdout)
    if report["Error"]:
        raise RuntimeError(report["Error"])
    return report["Value"]
