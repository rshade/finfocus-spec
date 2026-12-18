"""Pricing, registry, lifecycle, recommendation, and JSON-LD helpers."""

import base64
import json

from finfocus.v1 import costsource_pb2 as cost

from ._rules import invoke


def currency(code: str):
    return invoke("currency", Data=code.encode())


def currencies():
    return invoke("currencies")


def billing_modes():
    return invoke("billing_modes")


def providers():
    return invoke("providers")


def apply_growth(base, growth_type, rate, periods):
    return invoke("growth", Base=base, Growth=growth_type, Rate=rate, Periods=periods)


def validate_manifest(manifest):
    invoke("manifest", Data=json.dumps(manifest).encode())


def validate_plugin_name(name):
    invoke("plugin_name", Data=name.encode())


def jsonld(record, *, raw_personal=False, raw_requester=False):
    data = invoke("jsonld", record, RawPersonal=raw_personal, RawRequester=raw_requester)
    return json.loads(base64.b64decode(data))


def ndjson(records, **options):
    for record in records:
        yield json.dumps(jsonld(record, **options), separators=(",", ":")) + "\n"


def recommendation_summary(recommendations, projection_period):
    msg = cost.GetRecommendationsResponse(recommendations=recommendations)
    data = invoke("summary", msg, Request=projection_period.encode())
    return cost.RecommendationSummary.FromString(base64.b64decode(data or ""))


def merge_support_lifecycle(plugin, source):
    """Merge source dates into the plugin lifecycle; return (merged, skipped) like Go."""
    result = invoke("merge", plugin, Request=source.SerializeToString())
    merged = type(plugin).FromString(base64.b64decode(result["Lifecycle"] or ""))
    return merged, result["Skipped"]


def paginate(request, records):
    """Return one page from filtered, stably ordered records, with Go-compatible tokens."""
    from .builders import response
    from .client import _PAGES
    from .services import METHODS

    method = next((m for m in METHODS.values() if m.input_type == request.DESCRIPTOR), None)
    if method is None or method.name not in (
        "ListCostEvents",
        "GetLicenseEntitlements",
        "GetInvoiceDetails",
        "GetContractCommitments",
        "GetBillingPeriods",
    ):
        raise ValueError("no Go paginator for this request type")
    message = response(method.name, **{_PAGES[method.name]: records})
    scope = (
        request.SerializeToString()
        if method.name in ("ListCostEvents", "GetLicenseEntitlements")
        else request.page_token.encode()
    )
    data = invoke("page", message, Limit=request.page_size, Request=scope)
    return type(message).FromString(base64.b64decode(data or ""))


def map_plan_change(plan_format, tokens):
    return invoke("plan_change", Format=plan_format, Tokens=list(tokens))


def monthly_hours(profile):
    return invoke("monthly_hours", Profile=profile)


def advertises_resource(info, provider, resource_type, *, region="", billing_mode=""):
    return invoke(
        "advertises",
        info,
        Metadata={
            "provider": provider,
            "resource_type": resource_type,
            "region": region,
            "billing_mode": billing_mode,
        },
    )


def pack_policy(evaluation):
    from google.protobuf.any_pb2 import Any

    from finfocus.v1.policy_source_pb2 import PolicyEvaluation

    if not isinstance(evaluation, PolicyEvaluation):
        raise TypeError("expected PolicyEvaluation")
    packed = Any()
    packed.Pack(evaluation)
    return packed


def unpack_policy(packed):
    from finfocus.v1.policy_source_pb2 import PolicyEvaluation

    result = PolicyEvaluation()
    if packed.type_url != "type.googleapis.com/" + result.DESCRIPTOR.full_name:
        raise ValueError("invalid policy type")
    packed.Unpack(result)
    return result
