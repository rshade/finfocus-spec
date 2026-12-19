"""Standalone checks for CostSource messages. Paths use protobuf field names."""

from __future__ import annotations

import math
import re
from collections import namedtuple
from collections.abc import Callable, Mapping
from typing import Any, TypeVar, overload

import grpc
from google.protobuf.message import Message

from finfocus.v1 import costsource_pb2 as pb
from finfocus.v1 import enums_pb2 as enums
from finfocus.v1 import focus_pb2

_F = TypeVar("_F", bound=Callable[..., Any])


class ValidationError(ValueError):
    """code and status hold the gRPC status a Go rule refused with, or 0 and b""."""

    def __init__(self, field: str, reason: str, *, code: int = 0, status: bytes = b"") -> None:
        self.field = field
        self.reason = reason
        self.code = code
        self.status = status
        super().__init__(f"{field}: {reason}")


def _require(ok, field, reason="required"):
    if not ok:
        raise ValidationError(field, reason)


def _amount(value, field):
    _require(math.isfinite(value) and value >= 0, field, "expected finite nonnegative amount")


def _timestamp(value, field):
    _require(
        -62135596800 <= value.seconds <= 253402300799 and 0 <= value.nanos < 10**9,
        field,
        "invalid timestamp",
    )
    return value.seconds, value.nanos


def validate_actual_request(req: pb.GetActualCostRequest) -> None:
    _require(req is not None, "request")
    _require(req.resource_id, "resource_id")
    for name in ("start", "end"):
        _require(req.HasField(name), name)
    _require(req.end.ToNanoseconds() > req.start.ToNanoseconds(), "end", "must follow start")
    r = req.resource
    limits = {
        "provider": 32,
        "resource_type": 256,
        "id": 1024,
        "arn": 2048,
        "sku": 128,
        "region": 64,
    }
    for name, limit in limits.items():
        _require(len(getattr(r, name).encode()) <= limit, "resource." + name, "too long")
    _require(len(r.tags) <= 256, "resource.tags", "too many tags")
    for k, v in r.tags.items():
        _require(len(k.encode()) <= 128 and len(v.encode()) <= 2048, "resource.tags", "too long")
    _require(r.attributes.ByteSize() <= 65536, "resource.attributes", "too large")


def _projected_request(req, required):
    _require(req is not None, "request")
    _require(req.HasField("resource"), "resource")
    for name in required:
        _require(getattr(req.resource, name), "resource." + name)
    for prefix, item in (("", req), ("resource.", req.resource)):
        _require(
            0 <= item.utilization_percentage <= 1,
            prefix + "utilization_percentage",
            "outside [0,1]",
        )


def validate_projected_request(req: pb.GetProjectedCostRequest) -> None:
    """Require provider, resource type, SKU and region, like Go's ValidateProjectedCostRequest."""
    _projected_request(req, ("provider", "resource_type", "sku", "region"))


def validate_projected_request_lenient(req: pb.GetProjectedCostRequest) -> None:
    """Accept a resource without a SKU or region, like Go's ValidateProjectedCostRequestLenient.

    Use it for resources that have neither, and for sparse old-state properties. The
    plugin must then report a missing input it needs, never a misleading cost.
    """
    _projected_request(req, ("provider", "resource_type"))


def validate_actual_response(resp: pb.GetActualCostResponse) -> None:
    _require(resp is not None, "response")
    for i, row in enumerate(resp.results):
        path = f"results[{i}]."
        if row.cost_not_reported:
            _require(
                row.cost == 0 and row.impact_metrics,
                path + "cost_not_reported",
                "requires zero cost and metrics",
            )
        for j, metric in enumerate(row.impact_metrics):
            _require(
                metric.provenance in pb.CostProvenance.values(),
                path + f"impact_metrics[{j}].provenance",
                "unknown",
            )
        _require(not row.cost < 0, path + "cost", "negative cost")
        _require(row.source, path + "source")
        _require(row.provenance in pb.CostProvenance.values(), path + "provenance", "unknown")
        if row.HasField("expires_at"):
            _timestamp(row.expires_at, path + "expires_at")


def _breakdown(parts, total):
    _require(len(parts) <= 32, "cost_breakdown", "too many entries")
    for key, amount in parts.items():
        _require(re.fullmatch("[a-z][a-z0-9_]{0,63}", key), "cost_breakdown", "invalid key")
        _amount(amount, f"cost_breakdown[{key}]")
    if parts:
        _require(
            math.isfinite(total) and abs(sum(parts.values()) - total) <= max(0.01, 0.001 * total),
            "cost_breakdown",
            "sum differs from monthly cost",
        )


def _prices(resp, total, dry=False):
    dynamic = resp.pricing_category == enums.FOCUS_PRICING_CATEGORY_DYNAMIC
    risk = resp.spot_interruption_risk_score
    _require(
        abs(risk) < 1e-9 or (dynamic and -1e-9 <= risk <= 1),
        "spot_interruption_risk_score",
        "invalid risk or category",
    )
    if resp.HasField("on_demand_equivalent_monthly_cost"):
        _amount(resp.on_demand_equivalent_monthly_cost, "on_demand_equivalent_monthly_cost")
        _require(dynamic, "on_demand_equivalent_monthly_cost", "requires dynamic pricing")
    if dry:
        for name in ("cost_breakdown", "price_options", "region_prices"):
            _require(not getattr(resp, name), name, "unexpected on dry run")
    _breakdown(resp.cost_breakdown, total)
    for i, opt in enumerate(resp.price_options):
        for field in ("unit_price", "monthly_cost", "upfront_cost"):
            _amount(getattr(opt, field), f"price_options[{i}].{field}")
        _require(
            math.isfinite(opt.savings_fraction),
            f"price_options[{i}].savings_fraction",
            "not finite",
        )
    for i, row in enumerate(resp.region_prices):
        path = f"region_prices[{i}]."
        _require(row.region, path + "region")
        _amount(row.unit_price, path + "unit_price")
        _amount(row.monthly_cost, path + "monthly_cost")
        _require(row.currency in _CURRENCIES, path + "currency", "unknown ISO currency")
    _license(resp, dry)


def validate_estimate_response(resp: pb.EstimateCostResponse) -> None:
    _require(resp is not None, "response")
    _prices(resp, resp.cost_monthly)


def validate_projected_response(resp: pb.GetProjectedCostResponse) -> None:
    _require(resp is not None, "response")
    _amount(resp.cost_per_month, "cost_per_month")
    lower, upper = "prediction_interval_lower", "prediction_interval_upper"
    if resp.HasField(lower) or resp.HasField(upper):
        _require(resp.HasField(lower), lower)
        _require(resp.HasField(upper), upper)
        _amount(resp.prediction_interval_lower, lower)
        _amount(resp.prediction_interval_upper, upper)
        _require(resp.prediction_interval_lower <= resp.cost_per_month, lower, "above cost")
        _require(resp.prediction_interval_upper >= resp.cost_per_month, upper, "below cost")
    if resp.HasField("confidence_level"):
        _require(0 < resp.confidence_level <= 1, "confidence_level", "outside (0,1]")
    if resp.HasField("expires_at"):
        _timestamp(resp.expires_at, "expires_at")
    _require(len(resp.metadata) <= 32, "metadata", "too many entries")
    for key, value in resp.metadata.items():
        _require(re.fullmatch("[!-~]{1,64}", key), "metadata", "invalid key")
        _require(
            len(value.encode()) <= 1024 and not re.search(r"[\x00-\x1f\x7f]", value),
            "metadata",
            "invalid value",
        )
    _prices(resp, resp.cost_per_month, resp.HasField("dry_run_result"))


def _license(resp, dry):
    for field, value in resp.ListFields():
        name = field.name
        if name.startswith("license_") or name in (
            "bring_your_own_monthly_cost",
            "support_lifecycle",
        ):
            _require(not dry, name, "unexpected on dry run")
            if name.endswith("_monthly_cost"):
                _amount(value, name)
            elif name == "license_model":
                _require(value in field.enum_type.values_by_number, name, "unknown model")
            elif name == "support_lifecycle":
                _lifecycle(value)
            else:
                _require(len(value.encode()) <= 128, name, "too long")


# ISO codes accepted by sdk/go/currency.
_CURRENCIES = frozenset(
    """
AED AFN ALL AMD ANG AOA ARS AUD AWG AZN BAM BBD BDT BGN BHD BIF BMD BND BOB BOV BRL BSD
BTN BWP BYN BZD CAD CDF CHE CHF CHW CLF CLP CNY COP COU CRC CUC CUP CVE CZK DJF DKK DOP
DZD EGP ERN ETB EUR FJD FKP GBP GEL GHS GIP GMD GNF GTQ GYD HKD HNL HRK HTG HUF IDR ILS
INR IQD IRR ISK JMD JOD JPY KES KGS KHR KMF KPW KRW KWD KYD KZT LAK LBP LKR LRD LSL LYD
MAD MDL MGA MKD MMK MNT MOP MRU MUR MVR MWK MXN MXV MYR MZN NAD NGN NIO NOK NPR NZD OMR
PAB PEN PGK PHP PKR PLN PYG QAR RON RSD RUB RWF SAR SBD SCR SDG SEK SGD SHP SLE SOS SRD
SSP STN SVC SYP SZL THB TJS TMT TND TOP TRY TTD TWD TZS UAH UGX USD USN UYI UYU UYW UZS
VED VES VND VUV WST XAF XAG XAU XBA XBB XBC XBD XCD XDR XOF XPD XPF XPT XSU XTS XUA XXX
YER ZAR ZMW ZWL
""".split()  # noqa: SIM905
)


def _lifecycle(record):
    path = "support_lifecycle"
    _require(record.product or record.current_phase or record.phases, path, "empty record")
    _require(re.fullmatch("[a-z0-9._-]{0,128}", record.product), path + ".product", "invalid slug")
    _require(len(record.version.encode()) <= 128, path + ".version", "too long")
    phases = record.DESCRIPTOR.fields_by_name["current_phase"].enum_type.values_by_number
    _require(record.current_phase in phases, path + ".current_phase", "unknown phase")
    if record.HasField("as_of"):
        _timestamp(record.as_of, path + ".as_of")
    _require(len(record.phases) <= 16, path + ".phases", "too many phases")
    last_start = last_end = None
    for i, window in enumerate(record.phases):
        prefix = f"{path}.phases[{i}]."
        _require(window.phase and window.phase in phases, prefix + "phase", "unknown phase")
        if window.HasField("monthly_cost"):
            _amount(window.monthly_cost, prefix + "monthly_cost")
        if window.HasField("start"):
            start = _timestamp(window.start, prefix + "start")
            _require(
                (last_start is None or start > last_start)
                and (last_end is None or start >= last_end),
                prefix + "start",
                "overlapping or unordered phase",
            )
            last_start = start
        if window.HasField("end"):
            end = _timestamp(window.end, prefix + "end")
            _require(
                (last_start is None or end > last_start) and (last_end is None or end > last_end),
                prefix + "end",
                "overlapping or unordered phase",
            )
            last_end = end


def validate(
    message: Message,
    *,
    request: Message | None = None,
    limit: int = 0,
    metadata: Mapping[str, str] | None = None,
    lenient: bool = False,
) -> None:
    """Use the Go validator for a protobuf record, request or response.

    Supply the original request for paired response checks. Unknown record types
    fail explicitly instead of silently passing. lenient=True accepts a
    GetProjectedCostRequest without a SKU or region; other types have no lenient rule.
    """
    from ._rules import invoke
    from .services import METHODS

    params = {"Limit": limit, "Metadata": dict(metadata or {}), "Lenient": lenient}
    if request is not None:
        method = next((m for m in METHODS.values() if m.output_type == message.DESCRIPTOR), None)
        if method is None or method.input_type != request.DESCRIPTOR:
            raise TypeError("request does not match this response")
        params["Request"] = request.SerializeToString()
    try:
        invoke("validate", message, **params)
    except ValueError as error:
        raise ValidationError(
            message.DESCRIPTOR.name,
            str(error),
            code=getattr(error, "code", 0),
            status=getattr(error, "status", b""),
        ) from error


def focus_errors(record: focus_pb2.FocusCostRecord) -> list[str]:
    """Collect all FOCUS violations in one pass."""
    from ._rules import invoke

    errors: list[str] = invoke("focus_errors", record)
    return errors


@overload
def checked(fn: _F, *, metadata: Mapping[str, str] | None = None) -> _F: ...
@overload
def checked(
    fn: None = None, *, metadata: Mapping[str, str] | None = None
) -> Callable[[_F], _F]: ...
def checked(
    fn: Callable[..., Any] | None = None, *, metadata: Mapping[str, str] | None = None
) -> Any:
    """Validate an RPC with Go request and response rules before crossing the wire.

    Parse requests are checked against the parser limits in metadata. Without it, the
    decorated object's own GetPluginInfo metadata is used, as Go's server does.
    """
    from functools import partial, wraps

    if fn is None:
        return partial(checked, metadata=metadata)

    def advertised(self, request, context):
        if metadata is not None or request.DESCRIPTOR.full_name != "finfocus.v1.ParseRequest":
            return metadata
        info = getattr(self, "GetPluginInfo", None)
        return info(pb.GetPluginInfoRequest(), context).metadata if callable(info) else None

    @wraps(fn)
    def handler(self, request, context):
        try:
            validate(request, metadata=advertised(self, request, context))
        except ValidationError as error:
            _refuse(context, error)
        response = fn(self, request, context)
        try:
            validate(response, request=request)
        except ValidationError:
            context.abort(grpc.StatusCode.INTERNAL, "invalid plugin response")
        return response

    return handler


class _Status(namedtuple("_Status", "code details trailing_metadata"), grpc.Status):
    pass


_CODES = {code.value[0]: code for code in grpc.StatusCode}


def _refuse(context, error: ValidationError):
    """Abort with the Go rule's status and details, as a Go plugin would, else INVALID_ARGUMENT."""
    code = _CODES.get(error.code, grpc.StatusCode.UNKNOWN)
    if not error.status or code in (grpc.StatusCode.OK, grpc.StatusCode.UNKNOWN):
        context.abort(grpc.StatusCode.INVALID_ARGUMENT, str(error))
    trailer = (("grpc-status-details-bin", error.status),)
    context.abort_with_status(_Status(code, error.reason, trailer))
