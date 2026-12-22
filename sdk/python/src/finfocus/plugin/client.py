"""Sync and asyncio clients for every FinFocus RPC on one channel."""

from __future__ import annotations

import json
from collections.abc import AsyncIterator, Awaitable, Iterator, Mapping
from contextlib import AbstractAsyncContextManager, AbstractContextManager
from typing import Any, Generic, Protocol, TypeVar, overload

import grpc
from google.protobuf.message import Message
from google.protobuf.message_factory import GetMessageClass

from finfocus.v1 import (
    allocation_pb2,
    budget_pb2,
    carbon_pb2,
    cost_event_pb2,
    costsource_pb2,
    license_entitlement_pb2,
    ownership_pb2,
    parse_pb2,
    policy_source_pb2,
    registry_pb2,
    scoring_pb2,
    supplemental_pb2,
    support_lifecycle_pb2,
    unit_metric_pb2,
    scoped_cost_pb2,
    usage_pb2,
    vulnerability_pb2,
)

from .metadata import call_metadata, merged_metadata
from .services import METHODS, PAGES, STUBS, WRITES

# Paged before page_size existed: an unset page_size still returns every result.
_UNPAGED_BY_DEFAULT = frozenset({"GetActualCost", "GetRecommendations", "GetCarbonEmissions"})


class PaginationError(RuntimeError):
    """The server failed to advance its continuation token."""


def _pages(method, request):
    if method not in PAGES:
        raise ValueError(f"{method} is not paginated")
    token, field = PAGES[method]
    current = GetMessageClass(METHODS[method].input_type)()
    current.CopyFrom(request)
    if not current.page_size and method not in _UNPAGED_BY_DEFAULT:
        current.page_size = 50
    template = current
    seen = {getattr(current, token)}
    empty = 0
    while True:
        response = yield current
        items = getattr(response, field)
        next_token = getattr(response, "next_" + token)
        if not next_token:
            return
        if next_token in seen:
            raise PaginationError("repeated continuation token")
        seen.add(next_token)
        empty = 0 if items else empty + 1
        if empty >= 10:
            raise PaginationError("ten empty pages with continuation tokens")
        current = type(template)()
        current.CopyFrom(template)
        setattr(current, token, next_token)


def _options(attempts):
    if not 1 <= attempts <= 5:
        raise ValueError("attempts must be between 1 and 5")
    if attempts == 1:
        return ()
    methods = [
        {"service": m.containing_service.full_name, "method": m.name}
        for m in METHODS.values()
        if m.name not in WRITES
    ]
    retry = {
        "maxAttempts": attempts,
        "initialBackoff": "0.1s",
        "maxBackoff": "2s",
        "backoffMultiplier": 2,
        "retryableStatusCodes": ["UNAVAILABLE"],
    }
    return (
        (
            "grpc.service_config",
            json.dumps({"methodConfig": [{"name": methods, "retryPolicy": retry}]}),
        ),
    )


_I = TypeVar("_I")
_O = TypeVar("_O")
_Channel = TypeVar("_Channel", grpc.Channel, grpc.aio.Channel)


_Input_contra = TypeVar("_Input_contra", contravariant=True)
_Output_co = TypeVar("_Output_co", covariant=True)


class _Invocation(Protocol[_Input_contra, _Output_co]):
    def __call__(
        self,
        request: _Input_contra | None = None,
        *,
        timeout: float | None = None,
        credentials: Mapping[str, str] | None = None,
        trace_id: str | None = None,
    ) -> _Output_co: ...


class _rpc(Generic[_I, _O]):
    """Bind a typed method to the same call path for blocking and aio channels."""

    def __init__(self, name: str, request: type[_I], response: type[_O]):
        self.name = name
        self.request = request
        self.response = response

    @overload
    def __get__(self, instance: AsyncClient, owner: type) -> _Invocation[_I, Awaitable[_O]]: ...
    @overload
    def __get__(self, instance: Client, owner: type) -> _Invocation[_I, _O]: ...
    def __get__(self, instance, owner):
        if instance is None:
            return self

        def invoke(request=None, **kwargs):
            return instance.call(self.name, request, **kwargs)

        return invoke


class _Client(Generic[_Channel]):
    allocate = _rpc("Allocate", allocation_pb2.AllocateRequest, allocation_pb2.AllocateResponse)
    list_cost_events = _rpc(
        "ListCostEvents",
        cost_event_pb2.ListCostEventsRequest,
        cost_event_pb2.ListCostEventsResponse,
    )
    get_carbon_emissions = _rpc(
        "GetCarbonEmissions",
        carbon_pb2.GetCarbonEmissionsRequest,
        carbon_pb2.GetCarbonEmissionsResponse,
    )
    name = _rpc("Name", costsource_pb2.NameRequest, costsource_pb2.NameResponse)
    supports = _rpc("Supports", costsource_pb2.SupportsRequest, costsource_pb2.SupportsResponse)
    get_actual_cost = _rpc(
        "GetActualCost", costsource_pb2.GetActualCostRequest, costsource_pb2.GetActualCostResponse
    )
    get_projected_cost = _rpc(
        "GetProjectedCost",
        costsource_pb2.GetProjectedCostRequest,
        costsource_pb2.GetProjectedCostResponse,
    )
    get_pricing_spec = _rpc(
        "GetPricingSpec",
        costsource_pb2.GetPricingSpecRequest,
        costsource_pb2.GetPricingSpecResponse,
    )
    estimate_cost = _rpc(
        "EstimateCost", costsource_pb2.EstimateCostRequest, costsource_pb2.EstimateCostResponse
    )
    get_recommendations = _rpc(
        "GetRecommendations",
        costsource_pb2.GetRecommendationsRequest,
        costsource_pb2.GetRecommendationsResponse,
    )
    dismiss_recommendation = _rpc(
        "DismissRecommendation",
        costsource_pb2.DismissRecommendationRequest,
        costsource_pb2.DismissRecommendationResponse,
    )
    get_recommendation_history = _rpc(
        "GetRecommendationHistory",
        costsource_pb2.GetRecommendationHistoryRequest,
        costsource_pb2.GetRecommendationHistoryResponse,
    )
    get_budgets = _rpc("GetBudgets", budget_pb2.GetBudgetsRequest, budget_pb2.GetBudgetsResponse)
    get_plugin_info = _rpc(
        "GetPluginInfo", costsource_pb2.GetPluginInfoRequest, costsource_pb2.GetPluginInfoResponse
    )
    dry_run = _rpc("DryRun", costsource_pb2.DryRunRequest, costsource_pb2.DryRunResponse)
    batch_cost = _rpc(
        "BatchCost", costsource_pb2.BatchCostRequest, costsource_pb2.BatchCostResponse
    )
    resolve_resource_types = _rpc(
        "ResolveResourceTypes",
        costsource_pb2.ResolveResourceTypesRequest,
        costsource_pb2.ResolveResourceTypesResponse,
    )
    health_check = _rpc(
        "HealthCheck", costsource_pb2.HealthCheckRequest, costsource_pb2.HealthCheckResponse
    )
    get_metrics = _rpc(
        "GetMetrics", costsource_pb2.GetMetricsRequest, costsource_pb2.GetMetricsResponse
    )
    get_service_level_indicators = _rpc(
        "GetServiceLevelIndicators",
        costsource_pb2.GetServiceLevelIndicatorsRequest,
        costsource_pb2.GetServiceLevelIndicatorsResponse,
    )
    get_license_entitlements = _rpc(
        "GetLicenseEntitlements",
        license_entitlement_pb2.GetLicenseEntitlementsRequest,
        license_entitlement_pb2.GetLicenseEntitlementsResponse,
    )
    parse = _rpc("Parse", parse_pb2.ParseRequest, parse_pb2.ParseResponse)
    resolve_ownership = _rpc(
        "ResolveOwnership",
        ownership_pb2.ResolveOwnershipRequest,
        ownership_pb2.ResolveOwnershipResponse,
    )
    get_unit_metrics = _rpc(
        "GetUnitMetrics",
        unit_metric_pb2.GetUnitMetricsRequest,
        unit_metric_pb2.GetUnitMetricsResponse,
    )
    get_scoped_cost = _rpc(
        "GetScopedCost",
        scoped_cost_pb2.GetScopedCostRequest,
        scoped_cost_pb2.GetScopedCostResponse,
    )
    evaluate_policies = _rpc(
        "EvaluatePolicies",
        policy_source_pb2.EvaluatePoliciesRequest,
        policy_source_pb2.EvaluatePoliciesResponse,
    )
    discover_plugins = _rpc(
        "DiscoverPlugins", registry_pb2.DiscoverPluginsRequest, registry_pb2.DiscoverPluginsResponse
    )
    get_plugin_manifest = _rpc(
        "GetPluginManifest",
        registry_pb2.GetPluginManifestRequest,
        registry_pb2.GetPluginManifestResponse,
    )
    validate_plugin = _rpc(
        "ValidatePlugin", registry_pb2.ValidatePluginRequest, registry_pb2.ValidatePluginResponse
    )
    install_plugin = _rpc(
        "InstallPlugin", registry_pb2.InstallPluginRequest, registry_pb2.InstallPluginResponse
    )
    update_plugin = _rpc(
        "UpdatePlugin", registry_pb2.UpdatePluginRequest, registry_pb2.UpdatePluginResponse
    )
    remove_plugin = _rpc(
        "RemovePlugin", registry_pb2.RemovePluginRequest, registry_pb2.RemovePluginResponse
    )
    list_installed_plugins = _rpc(
        "ListInstalledPlugins",
        registry_pb2.ListInstalledPluginsRequest,
        registry_pb2.ListInstalledPluginsResponse,
    )
    check_plugin_health = _rpc(
        "CheckPluginHealth",
        registry_pb2.CheckPluginHealthRequest,
        registry_pb2.CheckPluginHealthResponse,
    )
    score_recommendations = _rpc(
        "ScoreRecommendations",
        scoring_pb2.ScoreRecommendationsRequest,
        scoring_pb2.ScoreRecommendationsResponse,
    )
    get_contract_commitments = _rpc(
        "GetContractCommitments",
        supplemental_pb2.GetContractCommitmentsRequest,
        supplemental_pb2.GetContractCommitmentsResponse,
    )
    get_billing_periods = _rpc(
        "GetBillingPeriods",
        supplemental_pb2.GetBillingPeriodsRequest,
        supplemental_pb2.GetBillingPeriodsResponse,
    )
    get_sku_prices = _rpc(
        "GetSkuPrices",
        supplemental_pb2.GetSkuPricesRequest,
        supplemental_pb2.GetSkuPricesResponse,
    )
    get_invoice_details = _rpc(
        "GetInvoiceDetails",
        supplemental_pb2.GetInvoiceDetailsRequest,
        supplemental_pb2.GetInvoiceDetailsResponse,
    )
    get_support_lifecycles = _rpc(
        "GetSupportLifecycles",
        support_lifecycle_pb2.GetSupportLifecyclesRequest,
        support_lifecycle_pb2.GetSupportLifecyclesResponse,
    )
    get_stats = _rpc("GetStats", usage_pb2.GetStatsRequest, usage_pb2.GetStatsResponse)
    get_vulnerabilities = _rpc(
        "GetVulnerabilities",
        vulnerability_pb2.GetVulnerabilitiesRequest,
        vulnerability_pb2.GetVulnerabilitiesResponse,
    )

    def __init__(
        self,
        target: str | _Channel,
        *,
        timeout: float = 30,
        credentials: Mapping[str, str] | None = None,
        trace_id: str | None = None,
        tls: grpc.ChannelCredentials | None = None,
        attempts: int = 1,
    ) -> None:
        api = grpc.aio if isinstance(self, AsyncClient) else grpc
        self._own = isinstance(target, str)
        self.timeout = timeout
        self._metadata = call_metadata(credentials, trace_id)
        self.channel: Any = target
        if self._own:
            options = _options(attempts)
            self.channel = (
                api.secure_channel(target, tls, options=options)
                if tls is not None
                else api.insecure_channel(target, options=options)
            )
        elif tls is not None or attempts != 1:
            raise ValueError("configure TLS and retry options on the supplied channel")
        self.services = {name: stub(self.channel) for name, stub in STUBS.items()}

    def call(
        self,
        method: str,
        request: Message | None = None,
        *,
        timeout: float | None = None,
        credentials: Mapping[str, str] | None = None,
        trace_id: str | None = None,
    ) -> Any:
        desc = METHODS[method]
        cls = GetMessageClass(desc.input_type)
        if request is None:
            request = cls()
        if not isinstance(request, cls):
            raise TypeError(f"{method} expects {cls.__name__}")
        metadata = merged_metadata(self._metadata, credentials, trace_id)
        rpc = getattr(self.services[desc.containing_service.name], method)
        return rpc(
            request,
            timeout=self.timeout if timeout is None else timeout,
            metadata=metadata,
        )


class Client(_Client[grpc.Channel], AbstractContextManager["Client"]):
    def close(self) -> None:
        if self._own:
            self.channel.close()

    def __exit__(self, *args: object) -> None:
        self.close()

    def iterate(self, method: str, request: Message, **options: Any) -> Iterator[Any]:
        pages = _pages(method, request)
        page = next(pages)
        while True:
            response = self.call(method, page, **options)
            yield from getattr(response, PAGES[method].items)
            try:
                page = pages.send(response)
            except StopIteration:
                return


class AsyncClient(_Client[grpc.aio.Channel], AbstractAsyncContextManager["AsyncClient"]):
    async def close(self) -> None:
        if self._own:
            await self.channel.close()

    async def __aexit__(self, *args: object) -> None:
        await self.close()

    async def iterate(self, method: str, request: Message, **options: Any) -> AsyncIterator[Any]:
        pages = _pages(method, request)
        page = next(pages)
        while True:
            response = await self.call(method, page, **options)
            for item in getattr(response, PAGES[method].items):
                yield item
            try:
                page = pages.send(response)
            except StopIteration:
                return
