import asyncio
import io
import json
import re
import struct
import time
from unittest import mock as umock

import grpc
import pytest

from finfocus.plugin import AsyncClient, Client, metadata
from finfocus.plugin.builders import request, response
from finfocus.plugin.client import _UNPAGED_BY_DEFAULT, _WRITES, PaginationError
from finfocus.plugin.server import running
from finfocus.plugin.services import METHODS, PAGES, SERVICES
from finfocus.plugin.testing import MockPlugin
from finfocus.v1 import costsource_pb2 as pb


def test_complete_services():
    assert len(METHODS) == sum(len(s.methods) for s in SERVICES.values()) == 38
    assert len(SERVICES) == 13
    assert set(PAGES) == {
        m.name for m in METHODS.values() if "page_size" in m.input_type.fields_by_name
    }
    mock = MockPlugin()

    async def exercise(target):
        async with AsyncClient(target) as client:
            for method, desc in METHODS.items():
                rpc = getattr(client, re.sub("(?<!^)(?=[A-Z])", "_", method).lower())
                result = await rpc(request(method))
                assert result.DESCRIPTOR == desc.output_type
            for name in PAGES:
                assert [item async for item in client.iterate(name, request(name))] == []

    with running(mock) as port:
        target = f"127.0.0.1:{port}"
        with Client(target) as client:
            for method, desc in METHODS.items():
                rpc = getattr(client, re.sub("(?<!^)(?=[A-Z])", "_", method).lower())
                assert rpc(request(method)).DESCRIPTOR == desc.output_type
        asyncio.run(exercise(target))
    for method in METHODS:
        assert getattr(mock, method).call_count >= 2


def test_pages_and_retry():
    mock = MockPlugin()
    calls = []

    def fetch(r, c):
        calls.append(r.cursor)
        if len(calls) == 1:
            c.abort(grpc.StatusCode.UNAVAILABLE, "retry")
        assert r.page_size == 50
        return response("ListCostEvents", events=[{}], next_cursor="next" if not r.cursor else "")

    mock.ListCostEvents.side_effect = fetch
    req = request("ListCostEvents")
    with running(mock) as port, Client(f"127.0.0.1:{port}", attempts=2) as client:
        assert len(list(client.iterate("ListCostEvents", req))) == 2
        assert calls == ["", "", "next"]
        assert not req.cursor and not req.page_size
        mock.GetRecommendations.return_value = pb.GetRecommendationsResponse(next_page_token="loop")
        with pytest.raises(PaginationError, match="repeated"):
            list(client.iterate("GetRecommendations", pb.GetRecommendationsRequest()))
        mock.GetActualCost.side_effect = lambda r, c: pb.GetActualCostResponse(
            next_page_token=r.page_token + "x"
        )
        with pytest.raises(PaginationError, match="ten empty"):
            list(client.iterate("GetActualCost", pb.GetActualCostRequest()))


@pytest.mark.parametrize("protocol", ["connect", "grpc-web"])
def test_web(protocol):
    from threading import Thread
    from wsgiref.simple_server import make_server

    from finfocus.plugin.web import RESTGateway, WebClient, WebError

    plugin = MockPlugin()
    with running(plugin) as port, Client(f"127.0.0.1:{port}") as grpc_client:
        gateway = RESTGateway(grpc_client, forward_call_headers=True)
        with make_server("127.0.0.1", 0, gateway) as server:
            thread = Thread(target=server.serve_forever)
            thread.start()
            try:
                with WebClient(
                    f"http://127.0.0.1:{server.server_port}", protocol=protocol, trace_id="b" * 32
                ) as client:
                    for method, desc in METHODS.items():
                        assert client.call(method).DESCRIPTOR == desc.output_type
                    assert metadata.trace_id(plugin.Name.call_args.args[1]) == "b" * 32
                    plugin.fail("Name", grpc.StatusCode.INVALID_ARGUMENT, "bad name")
                    with pytest.raises(WebError) as err:
                        client.name()
                    assert err.value.code() == grpc.StatusCode.INVALID_ARGUMENT
            finally:
                server.shutdown()
                thread.join()


def _serve_http(status, headers, body):
    from http.server import BaseHTTPRequestHandler, HTTPServer
    from threading import Thread

    class Handler(BaseHTTPRequestHandler):
        def do_POST(self):
            self.rfile.read(int(self.headers["Content-Length"] or 0))
            self.send_response(status)
            for key, value in headers.items():
                self.send_header(key, value)
            if "Content-Length" not in headers:
                self.send_header("Content-Length", str(len(body)))
            self.end_headers()
            self.wfile.write(body)

        def log_message(self, *args):
            pass

    server = HTTPServer(("127.0.0.1", 0), Handler)
    Thread(target=server.serve_forever, daemon=True).start()
    return server


@pytest.mark.parametrize(
    ("status", "protocol", "headers", "body", "code", "details"),
    [
        (
            200,
            "grpc-web",
            {"grpc-status": "5", "grpc-message": "no%20plugin"},
            b"",
            "NOT_FOUND",
            "no plugin",
        ),
        (
            500,
            "connect",
            {"Content-Type": "application/json"},
            b"[]",
            "UNKNOWN",
            "Internal Server Error",
        ),
        (400, "connect", {}, b'{"code": 3, "message": 7}', "UNKNOWN", "Bad Request"),
        (500, "connect", {}, b'{"code": "ok", "message": "failed"}', "UNKNOWN", "failed"),
        (200, "connect", {}, b"not json", "INTERNAL", "malformed response"),
        (200, "grpc-web", {}, b"\x00\x00", "INTERNAL", "malformed response"),
        (200, "connect", {}, b"[]", "INTERNAL", "malformed response"),
        (200, "connect", {"Content-Length": "100"}, b"{}", "INTERNAL", "incomplete response"),
        (499, "connect", {}, b'{"code": "canceled", "message": "stop"}', "CANCELLED", "stop"),
    ],
)
def test_web_error_responses(status, protocol, headers, body, code, details):
    from finfocus.plugin.web import WebClient, WebError

    server = _serve_http(status, headers, body)
    try:
        with pytest.raises(WebError) as err:
            WebClient(f"http://127.0.0.1:{server.server_port}", protocol=protocol).supports()
        assert (err.value.code().name, err.value.details()) == (code, details)
    finally:
        server.shutdown()


def test_web_rejects_credentials_http_would_rename():
    from finfocus.plugin.web import WebClient

    with pytest.raises(ValueError, match="underscores"):
        WebClient("http://127.0.0.1:9", credentials={"api_key": "demo"}).supports()


@pytest.mark.parametrize("method", sorted(_WRITES))
def test_retries_skip_writes(method):
    mock = MockPlugin()
    calls = []

    def unavailable(request, context):
        calls.append(method)
        context.abort(grpc.StatusCode.UNAVAILABLE, "retry")

    getattr(mock, method).side_effect = unavailable
    with (
        running(mock) as port,
        Client(f"127.0.0.1:{port}", attempts=2) as client,
        pytest.raises(grpc.RpcError) as err,
    ):
        client.call(method, timeout=5)
    assert err.value.code() == grpc.StatusCode.UNAVAILABLE
    assert calls == [method]


@pytest.mark.parametrize("forward", [False, True])
def test_gateway_forwards_call_headers_only_when_enabled(forward):
    from threading import Thread
    from wsgiref.simple_server import WSGIRequestHandler, make_server

    from finfocus.plugin.web import RESTGateway, WebClient

    class Quiet(WSGIRequestHandler):
        def log_message(self, *args):
            pass

    seen = {}

    def supports(request, context):
        seen.update(
            credentials=dict(metadata.credentials(context)), trace=metadata.trace_id(context)
        )
        return pb.SupportsResponse()

    mock = MockPlugin()
    mock.Supports.side_effect = supports
    trace = "b" * 32
    with running(mock) as port, Client(f"127.0.0.1:{port}") as grpc_client:
        gateway = RESTGateway(grpc_client, forward_call_headers=forward)
        with make_server("127.0.0.1", 0, gateway, handler_class=Quiet) as server:
            thread = Thread(target=server.serve_forever)
            thread.start()
            try:
                url = f"http://127.0.0.1:{server.server_port}"
                WebClient(url, credentials={"token": "demo"}, trace_id=trace).supports()
            finally:
                server.shutdown()
                thread.join()
    expected = (
        {"credentials": {"token": "demo"}, "trace": trace}
        if forward
        else {
            "credentials": {},
            "trace": None,
        }
    )
    assert seen == expected


def test_gateway_rejects_non_object_json():
    from finfocus.plugin.web import RESTGateway

    status, _, body = RESTGateway(None).dispatch("/finfocus.v1.CostSourceService/Supports", b"[]")
    assert (status, json.loads(body)["code"]) == (400, "invalid_argument")


# Every RPC is retried on UNAVAILABLE unless it is a write; a new RPC fails this until classified.
_RETRIED = {
    "Allocate", "BatchCost", "CheckPluginHealth", "DiscoverPlugins", "DryRun", "EstimateCost",
    "EvaluatePolicies", "GetActualCost", "GetBillingPeriods", "GetBudgets", "GetCarbonEmissions",
    "GetContractCommitments", "GetInvoiceDetails", "GetLicenseEntitlements", "GetMetrics",
    "GetPluginInfo", "GetPluginManifest", "GetPricingSpec", "GetProjectedCost", "GetRecommendations",
    "GetRecommendationHistory", "GetServiceLevelIndicators", "GetStats", "GetSupportLifecycles",
    "GetVulnerabilities", "HealthCheck", "ListCostEvents", "ListInstalledPlugins", "Name", "Parse",
    "ResolveResourceTypes",
    "ScoreRecommendations", "Supports", "ValidatePlugin",
}  # fmt: skip


def test_hand_kept_method_sets():
    assert _WRITES == {"DismissRecommendation", "InstallPlugin", "UpdatePlugin", "RemovePlugin"}
    assert not _WRITES & _RETRIED and _WRITES | _RETRIED == set(METHODS)
    assert _UNPAGED_BY_DEFAULT == {"GetActualCost", "GetRecommendations", "GetCarbonEmissions"}
    assert PAGES["ListCostEvents"] == ("cursor", "events")
    assert PAGES["GetActualCost"] == ("page_token", "results")


@pytest.mark.parametrize("method", sorted(PAGES))
def test_iterate_page_size_default(method):
    mock = MockPlugin()
    sizes = []

    def page(request, context):
        sizes.append(request.page_size)
        return response(method)

    getattr(mock, method).side_effect = page
    with running(mock) as port, Client(f"127.0.0.1:{port}") as client:
        assert list(client.iterate(method, request(method))) == []
    assert sizes == [0 if method in _UNPAGED_BY_DEFAULT else 50]


def _descriptor_method(response_fields):
    from types import SimpleNamespace

    from google.protobuf import descriptor_pb2, descriptor_pool

    from finfocus.plugin.services import _page

    file = descriptor_pb2.FileDescriptorProto(name="paging_probe.proto", package="probe")
    file.message_type.add(name="Item")
    request_message = file.message_type.add(name="Request")
    request_message.field.add(name="page_token", number=1, type=9, label=1)
    reply = file.message_type.add(name="Reply")
    for number, (name, kind) in enumerate(response_fields, start=1):
        if kind == "map":
            entry = reply.nested_type.add(name="CountsEntry")
            entry.options.map_entry = True
            entry.field.add(name="key", number=1, type=9, label=1)
            entry.field.add(name="value", number=2, type=5, label=1)
            reply.field.add(
                name=name, number=number, type=11, label=3, type_name=".probe.Reply.CountsEntry"
            )
        elif kind == "items":
            reply.field.add(name=name, number=number, type=11, label=3, type_name=".probe.Item")
        else:
            reply.field.add(name=name, number=number, type=9, label=1)
    pool = descriptor_pool.DescriptorPool()
    pool.Add(file)
    method = SimpleNamespace(
        full_name="probe.Service.List",
        input_type=pool.FindMessageTypeByName("probe.Request"),
        output_type=pool.FindMessageTypeByName("probe.Reply"),
    )
    return _page(method)


def test_page_derivation_rejects_ambiguous_responses():
    token, items, counts = ("next_page_token", "token"), ("items", "items"), ("counts", "map")
    assert _descriptor_method([token, items, counts]) == ("page_token", "items")
    for fields in ([token], [token, items, ("more", "items")], [items]):
        with pytest.raises(TypeError, match="no unambiguous page"):
            _descriptor_method(fields)


def test_web_rejects_excess_frames_quickly():
    from finfocus.plugin.web import WebClient, WebError

    body = struct.pack(">BI", 0, 0) * 400_000 + struct.pack(">BI", 128, 0)
    server = _serve_http(200, {}, body)
    try:
        start = time.monotonic()
        with pytest.raises(WebError) as err:
            WebClient(f"http://127.0.0.1:{server.server_port}", protocol="grpc-web").supports()
        assert time.monotonic() - start < 1
        assert (err.value.code(), err.value.details()) == (
            grpc.StatusCode.INTERNAL,
            "invalid unary response",
        )
    finally:
        server.shutdown()


class _Recorder:
    def __init__(self, error=None):
        self.error = error
        self.requests = []

    def call(self, method, req, **options):
        if self.error:
            raise self.error
        self.requests.append(req)
        return pb.SupportsResponse()


def _wsgi(gateway, body, **env):
    seen = {}
    environ = {
        "REQUEST_METHOD": "POST",
        "PATH_INFO": "/finfocus.v1.CostSourceService/Supports",
        "CONTENT_TYPE": "application/json",
        "wsgi.input": io.BytesIO(body),
        **env,
    }
    payload = b"".join(gateway(environ, lambda status, headers: seen.update(status=status)))
    return seen["status"], payload


def test_gateway_maps_cancellation_to_connect():
    from finfocus.plugin.web import RESTGateway, WebError

    gateway = RESTGateway(_Recorder(WebError(grpc.StatusCode.CANCELLED, "stop")))
    status, payload = _wsgi(gateway, b"{}", CONTENT_LENGTH="2")
    assert status.startswith("499 ")
    assert json.loads(payload) == {"code": "canceled", "message": "stop"}


def test_gateway_reads_terminated_input_without_length(monkeypatch):
    from finfocus.plugin import web

    body = b'{"resource": {"provider": "custom"}}'
    client = _Recorder()
    gateway = web.RESTGateway(client)
    status, _ = _wsgi(gateway, body, **{"wsgi.input_terminated": True})
    assert status.startswith("200 ")
    assert client.requests[0].resource.provider == "custom"
    assert _wsgi(gateway, body)[0].startswith("411 ")
    monkeypatch.setattr(web, "_LIMIT", len(body) - 1)
    assert _wsgi(gateway, body, **{"wsgi.input_terminated": True})[0].startswith("413 ")
    assert len(client.requests) == 1


@pytest.mark.parametrize("tls", [None, "credentials"])
def test_client_channel_ownership_and_tls(monkeypatch, tls):
    secure = umock.MagicMock()
    monkeypatch.setattr(grpc, "secure_channel", secure)
    with running(MockPlugin()) as port:
        target = f"127.0.0.1:{port}"
        if tls:
            with Client(target, tls=tls):
                pass
            assert secure.call_args.args == (target, tls)
            secure.return_value.close.assert_called_once_with()
            return
        channel = grpc.insecure_channel(target)
        with Client(channel) as client:
            client.supports()
        Client(channel).supports()
        channel.close()
        with Client(target) as client:
            client.supports()
        assert not secure.called
        with pytest.raises(ValueError, match="closed"):
            client.supports()


@pytest.mark.parametrize("tls", [None, "credentials"])
def test_async_client_channel_ownership_and_tls(monkeypatch, tls):
    secure = umock.MagicMock()
    secure.return_value.close = umock.AsyncMock()
    monkeypatch.setattr(grpc.aio, "secure_channel", secure)

    async def exercise(target):
        if tls:
            async with AsyncClient(target, tls=tls):
                pass
            assert secure.call_args.args == (target, tls)
            secure.return_value.close.assert_awaited_once_with()
            return
        channel = grpc.aio.insecure_channel(target)
        async with AsyncClient(channel) as client:
            await client.supports()
        await AsyncClient(channel).supports()
        await channel.close()
        async with AsyncClient(target) as client:
            await client.supports()
        assert not secure.called
        with pytest.raises(grpc.aio.UsageError):
            await client.supports()

    with running(MockPlugin()) as port:
        asyncio.run(exercise(f"127.0.0.1:{port}"))


def test_async_iterate_walks_pages():
    mock = MockPlugin()
    cursors = []

    def fetch(r, c):
        cursors.append(r.cursor)
        if not r.cursor:
            return response("ListCostEvents", events=[{"id": "a"}, {"id": "b"}], next_cursor="p2")
        return response("ListCostEvents", events=[{"id": "c"}])

    mock.ListCostEvents.side_effect = fetch
    req = request("ListCostEvents")
    original = req.SerializeToString(deterministic=True)

    async def walk(target):
        async with AsyncClient(target) as client:
            return [event.id async for event in client.iterate("ListCostEvents", req)]

    with running(mock) as port:
        assert asyncio.run(walk(f"127.0.0.1:{port}")) == ["a", "b", "c"]
    assert cursors == ["", "p2"]
    assert req.SerializeToString(deterministic=True) == original
