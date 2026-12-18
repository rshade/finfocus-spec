"""Composable protobuf builders. Unknown fields fail at construction time."""

from __future__ import annotations

from collections.abc import Iterable
from typing import TYPE_CHECKING, Any, Generic, TypeVar

from google.protobuf.message import Message

from finfocus.v1 import costsource_pb2 as cost
from finfocus.v1 import focus_pb2 as focus

from .validation import validate

if TYPE_CHECKING:
    from typing_extensions import Self

T = TypeVar("T", bound=Message)


class Builder(Generic[T]):
    def __init__(self, message_type: type[T], **fields: Any) -> None:
        self._type = message_type
        self._fields = fields

    def set(self, **fields: Any) -> Self:
        self._fields.update(fields)
        return self

    def build(self, *, checked: bool = True, **validation_options: Any) -> T:
        result = self._type(**self._fields)
        if checked:
            validate(result, **validation_options)
        return result


class FocusRecordBuilder(Builder[focus.FocusCostRecord]):
    def __init__(self, **fields: Any) -> None:
        super().__init__(focus.FocusCostRecord, **fields)


def impact_metric(kind: cost.MetricKind, value: float, **fields: Any) -> cost.ImpactMetric:
    units = {
        cost.METRIC_KIND_CARBON_FOOTPRINT: "gCO2e",
        cost.METRIC_KIND_ENERGY_CONSUMPTION: "kWh",
        cost.METRIC_KIND_WATER_USAGE: "L",
    }
    fields.setdefault("unit", units.get(kind, ""))
    return cost.ImpactMetric(kind=kind, value=value, **fields)


def recommendation(**fields: Any) -> cost.Recommendation:
    return Builder(cost.Recommendation, **fields).build()


def request(method: str, **fields: Any) -> Message:
    from google.protobuf.message_factory import GetMessageClass

    from .services import METHODS

    return GetMessageClass(METHODS[method].input_type)(**fields)


def response(method: str, **fields: Any) -> Message:
    from google.protobuf.message_factory import GetMessageClass

    from .services import METHODS

    return GetMessageClass(METHODS[method].output_type)(**fields)


def parse_limits(
    formats: Iterable[str], input_modes: Iterable[str], max_input_bytes: int
) -> dict[str, str]:
    """Metadata for GetPluginInfoResponse on a parser."""
    return {
        "parse_formats": ",".join(formats),
        "parse_input_modes": ",".join(input_modes),
        "parse_max_input_bytes": str(max_input_bytes),
    }


def scorer_limits(max_batch_size: int, signals: Iterable[int]) -> dict[str, str]:
    """Metadata for GetPluginInfoResponse on a scorer."""
    from finfocus.v1.scoring_pb2 import ScoreSignal

    names = [ScoreSignal.Name(s).removeprefix("SCORE_SIGNAL_").lower() for s in signals]
    return {
        "scorer_max_batch_size": str(max_batch_size),
        "scorer_supported_signals": ",".join(names),
    }
