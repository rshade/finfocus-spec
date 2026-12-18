"""Synchronous loopback gRPC server for cost plugins."""

from __future__ import annotations

import os
import signal
import threading
from collections.abc import Callable, Iterable, Iterator, Mapping
from concurrent.futures import ThreadPoolExecutor
from contextlib import contextmanager
from typing import Any, cast

import grpc
from google.protobuf.message_factory import GetMessageClass
from grpc_health.v1 import health, health_pb2, health_pb2_grpc

from finfocus.v1 import costsource_pb2 as pb
from finfocus.v1 import costsource_pb2_grpc as rpc
from finfocus.v1 import enums_pb2 as enums

from ._wire import deserializer
from .fallback import TypeRegistry, batch
from .observability import Metrics, instrument
from .services import CAPABILITIES, METHODS, SERVICES
from .validation import ValidationError, validate

SERVICE = pb.DESCRIPTOR.services_by_name["CostSourceService"]
# Go never infers these either: both need the plugin to say it has the data.
_NEVER_INFERRED = frozenset({"GetCarbonEmissions", "GetRecommendationHistory"})
# A capability backed by several RPCs is inferred only when every one is served.
_REQUIRED = {
    enums.PLUGIN_CAPABILITY_INVOICE_DATA: ("GetBillingPeriods", "GetInvoiceDetails"),
}


class Plugin(rpc.CostSourceServiceServicer):
    """Override generated RPC methods. An explicit capabilities list replaces inference."""

    def __init__(
        self,
        info: pb.GetPluginInfoResponse,
        *,
        capabilities: Iterable[int] | None = None,
        services: Mapping[str, object] | None = None,
        registry: TypeRegistry | None = None,
        max_batch_size: int = 100,
        metrics: Metrics | None = None,
    ) -> None:
        if not 1 <= max_batch_size <= 1000:
            raise ValueError("max_batch_size must be between 1 and 1000")
        self.max_batch_size = max_batch_size
        self.registry = registry
        self.metrics = metrics
        self._services = dict(services or {})
        for name, provider in self._services.items():
            if name not in SERVICES or name == SERVICE.name:
                raise ValueError(f"invalid optional service {name}")
            if not any(callable(getattr(provider, m.name, None)) for m in SERVICES[name].methods):
                raise TypeError(f"no handlers for {name}")
        self._info = pb.GetPluginInfoResponse()
        self._info.CopyFrom(info)
        if capabilities is None:
            capabilities = info.capabilities or [
                cap
                for method, cap in CAPABILITIES.items()
                if method not in _NEVER_INFERRED
                and all(self._serves(m) for m in _REQUIRED.get(cap, (method,)))
            ]
        unique = dict.fromkeys(cast("Iterable[enums.PluginCapability]", capabilities))
        self._info.capabilities[:] = list(unique)

    def _serves(self, name):
        if METHODS[name].containing_service.full_name != SERVICE.full_name:
            return callable(self.handler(name))
        if name == "ResolveResourceTypes" and self.registry is not None:
            return True
        return getattr(type(self), name) is not getattr(Plugin, name)

    def handler(self, name: str) -> Callable[..., Any] | None:
        service = METHODS[name].containing_service.name
        return getattr(self._services.get(service, self), name, None)

    def register(self, server: grpc.Server) -> list[str]:
        names = []
        for service in SERVICES.values():
            handlers = {}
            for method in service.methods:
                fn = self.handler(method.name)
                if callable(fn):
                    handlers[method.name] = grpc.unary_unary_rpc_method_handler(
                        instrument(fn, method.full_name, self.metrics),
                        request_deserializer=deserializer(method.input_type),
                        response_serializer=GetMessageClass(method.output_type).SerializeToString,
                    )
            if handlers:
                server.add_generic_rpc_handlers(
                    (grpc.method_handlers_generic_handler(service.full_name, handlers),)
                )
                names.append(service.full_name)
        return names

    default_dry_run = staticmethod(rpc.CostSourceServiceServicer.DryRun)

    def BatchCost(
        self, request: pb.BatchCostRequest, context: grpc.ServicerContext
    ) -> pb.BatchCostResponse:
        return batch(self, request, context)

    def ResolveResourceTypes(
        self, request: pb.ResolveResourceTypesRequest, context: grpc.ServicerContext
    ) -> pb.ResolveResourceTypesResponse:
        try:
            validate(request)
        except ValidationError as err:
            context.abort(grpc.StatusCode.INVALID_ARGUMENT, str(err))
        return (self.registry or TypeRegistry()).resolve(request)

    def Name(self, request: pb.NameRequest, context: grpc.ServicerContext) -> pb.NameResponse:
        return pb.NameResponse(name=self._info.name)

    def GetPluginInfo(
        self, request: pb.GetPluginInfoRequest, context: grpc.ServicerContext
    ) -> pb.GetPluginInfoResponse:
        snapshot = pb.GetPluginInfoResponse()
        snapshot.CopyFrom(self._info)
        return snapshot


@contextmanager
def running(plugin: Plugin, port: int = 0, grace: float = 5) -> Iterator[int]:
    if not 0 <= port <= 65535:
        raise ValueError("invalid TCP port")
    with ThreadPoolExecutor(max_workers=10) as pool:
        server = grpc.server(pool, options=(("grpc.so_reuseport", 0),))
        names = plugin.register(server)
        status = health.HealthServicer()
        health_pb2_grpc.add_HealthServicer_to_server(status, server)
        bound = server.add_insecure_port(f"127.0.0.1:{port}")
        for name in ("", *names):
            status.set(name, health_pb2.HealthCheckResponse.SERVING)
        server.start()
        try:
            yield bound
        finally:
            status.enter_graceful_shutdown()
            server.stop(grace).wait()


def serve(plugin: Plugin, port: int | None = None, grace: float = 5) -> None:
    """Run on the main thread until SIGINT or SIGTERM. Reserve stdout for the host."""
    if port is None:
        port = int(os.getenv("FINFOCUS_PLUGIN_PORT") or os.getenv("PULUMICOST_PLUGIN_PORT") or 0)
    done = threading.Event()
    previous = {}
    try:
        for sig in (signal.SIGINT, signal.SIGTERM):
            previous[sig] = signal.signal(sig, lambda *_: done.set())
        with running(plugin, port, grace) as bound:
            print(f"PORT={bound}", flush=True)
            done.wait()
    finally:
        for sig, handler in previous.items():
            signal.signal(sig, handler)
