"""CostSource defaults for plugins implementing individual cost methods."""

from __future__ import annotations

from collections.abc import Mapping
from datetime import datetime, timedelta, timezone
from typing import TYPE_CHECKING

import grpc

from finfocus.v1 import costsource_pb2 as pb
from finfocus.v1 import enums_pb2 as enums
from finfocus.v1 import focus_pb2

from .validation import ValidationError, validate

if TYPE_CHECKING:
    from .server import Plugin


class TypeRegistry:
    def __init__(self, ttl: timedelta | None = None) -> None:
        self._by_format: dict[int, dict[str, pb.ResourceTypeMapping]] = {}
        self.ttl = ttl

    def register(
        self,
        source_format: int,
        source_type: str,
        pulumi_token: str,
        *,
        supported: bool = True,
        property_mappings: Mapping[str, str] | None = None,
    ) -> None:
        self._by_format.setdefault(source_format, {})[source_type] = pb.ResourceTypeMapping(
            pulumi_token=pulumi_token, supported=supported, property_mappings=property_mappings
        )

    def resolve(self, request: pb.ResolveResourceTypesRequest) -> pb.ResolveResourceTypesResponse:
        if request.source_format == enums.SOURCE_FORMAT_UNSPECIFIED:
            return pb.ResolveResourceTypesResponse()
        entries = self._by_format.get(request.source_format, {})
        result = pb.ResolveResourceTypesResponse(
            mappings={key: entries[key] for key in request.source_types if key in entries}
        )
        if self.ttl and entries and request.source_types:
            result.expires_at.FromDatetime(datetime.now(timezone.utc) + self.ttl)
        return result


class _RowFailure(Exception):
    def __init__(self, code, details):
        self.error = pb.ResourceError(code=code.value[0], message=details)


class _RowContext:
    """An aborted row must not abort sibling rows."""

    def __init__(self, context):
        self.context = context
        self._code = grpc.StatusCode.OK
        self._details = ""

    def __getattr__(self, key):
        return getattr(self.context, key)

    def abort(self, code, details):
        raise _RowFailure(code, details)

    def abort_with_status(self, status):
        raise _RowFailure(status.code, status.details)

    def code(self):
        return self._code

    def details(self):
        return self._details

    def set_code(self, code):
        self._code = code

    def set_details(self, details):
        self._details = details


def _cost(plugin, request, resource, context):
    if request.dry_run:
        if type(plugin).DryRun is plugin.default_dry_run:
            status = enums.FIELD_SUPPORT_STATUS_UNSUPPORTED
            mappings = [
                pb.FieldMapping(field_name=f.name, support_status=status)
                for f in focus_pb2.FocusCostRecord.DESCRIPTOR.fields
            ]
            return pb.CostData(
                dry_run_result=pb.DryRunResponse(configuration_valid=True, field_mappings=mappings)
            )
        return pb.CostData(
            dry_run_result=plugin.DryRun(pb.DryRunRequest(resource=resource), context)
        )
    if request.query_type == enums.COST_QUERY_TYPE_PROJECTED:
        return pb.CostData(
            projected_cost=plugin.GetProjectedCost(
                pb.GetProjectedCostRequest(resource=resource), context
            )
        )
    if request.query_type == enums.COST_QUERY_TYPE_ACTUAL:
        req = pb.GetActualCostRequest(
            resource_id=resource.id or resource.arn or resource.resource_type or "unknown-resource",
            start=request.start,
            end=request.end,
            tags=resource.tags,
            arn=resource.arn,
            resource=resource,
        )
        actual = plugin.GetActualCost(req, context)
        if actual is None:
            return pb.CostData()
        return pb.CostData(
            actual_cost=pb.ActualCostData(
                results=actual.results,
                fallback_hint=actual.fallback_hint,
                next_page_token=actual.next_page_token,
                total_count=actual.total_count,
                billed_coverage=actual.billed_coverage
                if actual.HasField("billed_coverage")
                else None,
            )
        )
    return pb.CostData(
        estimate=plugin.EstimateCost(
            pb.EstimateCostRequest(resource_type=resource.resource_type), context
        )
    )


def batch(
    plugin: Plugin, request: pb.BatchCostRequest, context: grpc.ServicerContext
) -> pb.BatchCostResponse:
    try:
        validate(request, limit=plugin.max_batch_size)
    except ValidationError as error:
        context.abort(grpc.StatusCode.INVALID_ARGUMENT, str(error))
    response = pb.BatchCostResponse(max_batch_size=plugin.max_batch_size)
    for resource in request.resources:
        row = response.results.add(resource=resource)
        if not context.is_active():
            # The caller is gone: like Go, stop calling handlers for the rows left.
            row.error.code = grpc.StatusCode.CANCELLED.value[0]
            row.error.message = "request canceled"
            continue
        scoped = _RowContext(context)
        try:
            data = _cost(plugin, request, resource, scoped)
            if scoped.code() != grpc.StatusCode.OK:
                raise _RowFailure(scoped.code(), scoped.details())
            if data.WhichOneof("data") is None:
                raise _RowFailure(grpc.StatusCode.INTERNAL, "missing cost data")
            row.cost_data.CopyFrom(data)
        except _RowFailure as error:
            row.error.CopyFrom(error.error)
        except NotImplementedError:
            row.error.CopyFrom(
                pb.ResourceError(
                    code=grpc.StatusCode.UNIMPLEMENTED.value[0], message="unsupported operation"
                )
            )
        except Exception:  # noqa: BLE001 - contain per-resource failures and redact details
            row.error.CopyFrom(
                pb.ResourceError(
                    code=grpc.StatusCode.INTERNAL.value[0], message="cost handler failed"
                )
            )
    return response
