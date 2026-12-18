"""Composable protobuf builders. Unknown fields fail at construction time."""

from typing import Generic, TypeVar

from google.protobuf.message import Message

from finfocus.v1 import costsource_pb2 as cost

from .validation import validate

T = TypeVar("T", bound=Message)


class Builder(Generic[T]):
    def __init__(self, message_type: type[T], **fields):
        self._type = message_type
        self._fields = fields

    def set(self, **fields):
        self._fields.update(fields)
        return self

    def build(self, *, checked=True, **validation_options) -> T:
        result = self._type(**self._fields)
        if checked:
            validate(result, **validation_options)
        return result


def impact_metric(kind: cost.MetricKind, value: float, **fields) -> cost.ImpactMetric:
    units = {
        cost.METRIC_KIND_CARBON_FOOTPRINT: "gCO2e",
        cost.METRIC_KIND_ENERGY_CONSUMPTION: "kWh",
        cost.METRIC_KIND_WATER_USAGE: "L",
    }
    fields.setdefault("unit", units.get(kind, ""))
    return cost.ImpactMetric(kind=kind, value=value, **fields)


def request(method, **fields):
    from google.protobuf.message_factory import GetMessageClass

    from .services import METHODS

    return GetMessageClass(METHODS[method].input_type)(**fields)


def response(method, **fields):
    from google.protobuf.message_factory import GetMessageClass

    from .services import METHODS

    return GetMessageClass(METHODS[method].output_type)(**fields)
