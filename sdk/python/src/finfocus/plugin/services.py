"""The generated service descriptors drive serving, clients and test doubles."""

from importlib import import_module
from typing import NamedTuple

from finfocus.v1 import enums_pb2 as enums

_MODULES = (
    "allocation",
    "cost_event",
    "costsource",
    "license_entitlement",
    "parse",
    "policy_source",
    "registry",
    "scoring",
    "supplemental",
    "support_lifecycle",
    "usage",
    "vulnerability",
)
SERVICES = {}
STUBS = {}
for module in _MODULES:
    messages = import_module(f"finfocus.v1.{module}_pb2")
    bindings = import_module(f"finfocus.v1.{module}_pb2_grpc")
    for name, service in messages.DESCRIPTOR.services_by_name.items():
        SERVICES[name] = service
        STUBS[name] = getattr(bindings, name + "Stub")

METHODS = {method.name: method for service in SERVICES.values() for method in service.methods}


class Page(NamedTuple):
    token: str
    """Request field carrying the continuation token; the response carries next_<token>."""
    items: str
    """The one repeated message field of the response that holds a page."""


def _page(method):
    token = next(
        (t for t in ("page_token", "cursor") if t in method.input_type.fields_by_name), None
    )
    if token is None:
        return None
    items = [
        field.name
        for field in method.output_type.fields
        if field.is_repeated
        and field.message_type is not None
        and not field.message_type.GetOptions().map_entry
    ]
    if "next_" + token not in method.output_type.fields_by_name or len(items) != 1:
        raise TypeError(f"{method.full_name} takes {token} but has no unambiguous page")
    return Page(token, items[0])


PAGES = {name: page for name, method in METHODS.items() if (page := _page(method))}

# The capability each RPC advertises when a plugin serves it. Name, Supports, GetPluginInfo and the
# registry and observability RPCs advertise none; test_capability_table_covers_every_rpc fails
# until a new RPC is given a capability or listed there.
CAPABILITIES = {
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
    "GetStats": enums.PLUGIN_CAPABILITY_USAGE_STATS,
    "Allocate": enums.PLUGIN_CAPABILITY_ALLOCATION,
    "GetContractCommitments": enums.PLUGIN_CAPABILITY_CONTRACT_COMMITMENTS,
    "GetInvoiceDetails": enums.PLUGIN_CAPABILITY_INVOICE_DATA,
    "GetBillingPeriods": enums.PLUGIN_CAPABILITY_INVOICE_DATA,
    "ScoreRecommendations": enums.PLUGIN_CAPABILITY_RECOMMENDATION_SCORING,
    "Parse": enums.PLUGIN_CAPABILITY_COST_PARSE,
    "GetSupportLifecycles": enums.PLUGIN_CAPABILITY_LIFECYCLE_SOURCE,
    "GetLicenseEntitlements": enums.PLUGIN_CAPABILITY_LICENSE_ENTITLEMENTS,
    "GetVulnerabilities": enums.PLUGIN_CAPABILITY_VULNERABILITY_SOURCE,
    "EvaluatePolicies": enums.PLUGIN_CAPABILITY_POLICY_SOURCE,
    "ListCostEvents": enums.PLUGIN_CAPABILITY_COST_EVENT_SOURCE,
}
