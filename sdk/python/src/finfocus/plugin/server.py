"""Synchronous loopback gRPC server for cost plugins."""

import os
import signal
import threading
from concurrent.futures import ThreadPoolExecutor
from contextlib import contextmanager

import grpc
from google.protobuf.message_factory import GetMessageClass
from grpc_health.v1 import health, health_pb2, health_pb2_grpc

from finfocus.v1 import costsource_pb2 as pb
from finfocus.v1 import costsource_pb2_grpc as rpc
from finfocus.v1 import enums_pb2 as enums

from ._wire import deserializer
from .fallback import TypeRegistry, batch
from .observability import instrument
from .services import METHODS, OPTIONAL, SERVICES
from .validation import ValidationError, validate

SERVICE = pb.DESCRIPTOR.services_by_name["CostSourceService"]
_CAPABILITIES = {
    "GetProjectedCost": enums.PLUGIN_CAPABILITY_PROJECTED_COSTS,
    "GetActualCost": enums.PLUGIN_CAPABILITY_ACTUAL_COSTS,
    "GetPricingSpec": enums.PLUGIN_CAPABILITY_PRICING_SPEC,
    "EstimateCost": enums.PLUGIN_CAPABILITY_ESTIMATE_COST,
    "GetRecommendations": enums.PLUGIN_CAPABILITY_RECOMMENDATIONS,
    "GetRecommendationHistory": enums.PLUGIN_CAPABILITY_RECOMMENDATION_HISTORY,
    "DismissRecommendation": enums.PLUGIN_CAPABILITY_DISMISS_RECOMMENDATIONS,
    "GetBudgets": enums.PLUGIN_CAPABILITY_BUDGETS,
    "DryRun": enums.PLUGIN_CAPABILITY_DRY_RUN,
    "BatchCost": enums.PLUGIN_CAPABILITY_BATCH_COST,
    "ResolveResourceTypes": enums.PLUGIN_CAPABILITY_RESOLVE_RESOURCE_TYPES,
    "GetCarbonEmissions": enums.PLUGIN_CAPABILITY_HISTORICAL_CARBON,
}


class Plugin(rpc.CostSourceServiceServicer):
    """Override generated RPC methods. An explicit capabilities list replaces inference."""

    def __init__(
        self,
        info: pb.GetPluginInfoResponse,
        *,
        capabilities=None,
        services=None,
        registry=None,
        max_batch_size=100,
        metrics=None,
    ):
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
                for method, cap in _CAPABILITIES.items()
                if method not in ("GetCarbonEmissions", "GetRecommendationHistory")
                and (
                    getattr(type(self), method) is not getattr(Plugin, method)
                    or method == "ResolveResourceTypes"
                    and registry is not None
                )
            ] + [
                cap
                for method, cap in OPTIONAL.items()
                if callable(self.handler(method))
                and (
                    cap != enums.PLUGIN_CAPABILITY_INVOICE_DATA
                    or all(
                        callable(self.handler(m))
                        for m in ("GetBillingPeriods", "GetInvoiceDetails")
                    )
                )
            ]
        self._info.capabilities[:] = list(dict.fromkeys(capabilities))

    def handler(self, name):
        service = METHODS[name].containing_service.name
        return getattr(self._services.get(service, self), name, None)

    def register(self, server):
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

    def BatchCost(self, request, context):
        return batch(self, request, context)

    def ResolveResourceTypes(self, request, context):
        try:
            validate(request)
        except ValidationError as err:
            context.abort(grpc.StatusCode.INVALID_ARGUMENT, str(err))
        return (self.registry or TypeRegistry()).resolve(request)

    def Name(self, request, context):
        return pb.NameResponse(name=self._info.name)

    def GetPluginInfo(self, request, context):
        snapshot = pb.GetPluginInfoResponse()
        snapshot.CopyFrom(self._info)
        return snapshot


@contextmanager
def running(plugin: Plugin, port: int = 0, grace: float = 5):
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


def serve(plugin: Plugin, port: int | None = None, grace: float = 5):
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
