"""Pricing, registry, lifecycle, recommendation, and JSON-LD helpers."""

from __future__ import annotations

import base64
import json
from collections.abc import Iterable, Iterator, Mapping
from typing import TYPE_CHECKING, Any

from google.protobuf.message import Message

from finfocus.v1 import costsource_pb2 as cost

if TYPE_CHECKING:
    from google.protobuf import any_pb2

    from finfocus.v1.policy_source_pb2 import PolicyEvaluation

from ._rules import invoke


def currency(code: str) -> dict[str, Any]:
    return invoke("currency", Data=code.encode())


def currencies() -> list[dict[str, Any]]:
    return invoke("currencies")


def billing_modes() -> list[str]:
    return invoke("billing_modes")


def providers() -> list[str]:
    return invoke("providers")


def apply_growth(base: float, growth_type: int, rate: float | None, periods: int) -> float:
    return invoke("growth", Base=base, Growth=growth_type, Rate=rate, Periods=periods)


def validate_manifest(manifest: Mapping[str, Any]) -> None:
    invoke("manifest", Data=json.dumps(dict(manifest)).encode())


def validate_plugin_name(name: str) -> None:
    invoke("plugin_name", Data=name.encode())


def jsonld(
    record: Message, *, raw_personal: bool = False, raw_requester: bool = False
) -> dict[str, Any]:
    data = invoke("jsonld", record, RawPersonal=raw_personal, RawRequester=raw_requester)
    result: dict[str, Any] = json.loads(base64.b64decode(data))
    return result


def ndjson(records: Iterable[Message], **options: bool) -> Iterator[str]:
    for record in records:
        yield json.dumps(jsonld(record, **options), separators=(",", ":")) + "\n"


def recommendation_summary(
    recommendations: Iterable[cost.Recommendation], projection_period: str
) -> cost.RecommendationSummary:
    msg = cost.GetRecommendationsResponse(recommendations=recommendations)
    data = invoke("summary", msg, Request=projection_period.encode())
    return cost.RecommendationSummary.FromString(base64.b64decode(data or ""))


def merge_support_lifecycle(
    plugin: cost.SupportLifecycle, source: cost.SupportLifecycle
) -> tuple[cost.SupportLifecycle, bool]:
    """Merge source dates into the plugin lifecycle; return (merged, skipped) like Go."""
    result = invoke("merge", plugin, Request=source.SerializeToString())
    merged = type(plugin).FromString(base64.b64decode(result["Lifecycle"] or ""))
    return merged, result["Skipped"]


def paginate(request: Message, records: Iterable[Message]) -> Message:
    """Return one page from filtered, stably ordered records, with Go-compatible tokens."""
    from .builders import response
    from .services import METHODS, PAGES

    method = next((m for m in METHODS.values() if m.input_type == request.DESCRIPTOR), None)
    if method is None or method.name not in (
        "ListCostEvents",
        "GetLicenseEntitlements",
        "GetInvoiceDetails",
        "GetSkuPrices",
        "GetContractCommitments",
        "GetBillingPeriods",
    ):
        raise ValueError("no Go paginator for this request type")
    paged: Any = request
    message = response(method.name, **{PAGES[method.name].items: records})
    scope = (
        request.SerializeToString()
        if method.name in ("ListCostEvents", "GetLicenseEntitlements", "GetSkuPrices")
        else paged.page_token.encode()
    )
    data = invoke("page", message, Limit=paged.page_size, Request=scope)
    return type(message).FromString(base64.b64decode(data or ""))


def map_plan_change(plan_format: str, tokens: Iterable[str]) -> int:
    return invoke("plan_change", Format=plan_format, Tokens=list(tokens))


def monthly_hours(profile: int) -> float:
    return invoke("monthly_hours", Profile=profile)


def advertises_resource(
    info: cost.GetPluginInfoResponse,
    provider: str,
    resource_type: str,
    *,
    region: str = "",
    billing_mode: str = "",
) -> bool:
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


def pack_policy(evaluation: PolicyEvaluation) -> any_pb2.Any:
    from google.protobuf.any_pb2 import Any

    from finfocus.v1.policy_source_pb2 import PolicyEvaluation

    if not isinstance(evaluation, PolicyEvaluation):
        raise TypeError("expected PolicyEvaluation")
    packed = Any()
    packed.Pack(evaluation)
    return packed


def unpack_policy(packed: any_pb2.Any) -> PolicyEvaluation:
    from finfocus.v1.policy_source_pb2 import PolicyEvaluation

    result = PolicyEvaluation()
    if packed.type_url != "type.googleapis.com/" + result.DESCRIPTOR.full_name:
        raise ValueError("invalid policy type")
    packed.Unpack(result)
    return result
