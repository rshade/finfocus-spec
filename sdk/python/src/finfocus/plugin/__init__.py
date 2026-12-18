"""Build protobuf messages and serve a FinFocus cost source."""

from __future__ import annotations

from collections.abc import Iterable
from importlib.metadata import version
from typing import Any

from finfocus.v1 import costsource_pb2 as pb

from .cli import run
from .client import AsyncClient, Client
from .server import Plugin, serve

__all__ = [
    "AsyncClient",
    "Client",
    "Plugin",
    "actual_cost",
    "estimate_cost",
    "plugin_info",
    "projected_cost",
    "resource",
    "run",
    "serve",
]


def resource(provider: str, resource_type: str, **fields: Any) -> pb.ResourceDescriptor:
    return pb.ResourceDescriptor(provider=provider, resource_type=resource_type, **fields)


def plugin_info(name: str, plugin_version: str, **fields: Any) -> pb.GetPluginInfoResponse:
    fields.setdefault("spec_version", "v" + version("finfocus-plugin-sdk"))
    return pb.GetPluginInfoResponse(name=name, version=plugin_version, **fields)


def projected_cost(
    monthly: float, currency: str = "USD", **fields: Any
) -> pb.GetProjectedCostResponse:
    return pb.GetProjectedCostResponse(cost_per_month=monthly, currency=currency, **fields)


def estimate_cost(monthly: float, currency: str = "USD", **fields: Any) -> pb.EstimateCostResponse:
    return pb.EstimateCostResponse(cost_monthly=monthly, currency=currency, **fields)


def actual_cost(results: Iterable[pb.ActualCostResult], **fields: Any) -> pb.GetActualCostResponse:
    return pb.GetActualCostResponse(results=results, **fields)
