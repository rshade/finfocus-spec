"""The generated service descriptors drive serving, clients and test doubles."""

from importlib import import_module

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

OPTIONAL = {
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
