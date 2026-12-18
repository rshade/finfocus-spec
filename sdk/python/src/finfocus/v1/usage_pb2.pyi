import datetime

from google.protobuf import timestamp_pb2 as _timestamp_pb2
from finfocus.v1 import costsource_pb2 as _costsource_pb2
from finfocus.v1 import options_pb2 as _options_pb2
from google.protobuf.internal import containers as _containers
from google.protobuf.internal import enum_type_wrapper as _enum_type_wrapper
from google.protobuf import descriptor as _descriptor
from google.protobuf import message as _message
from collections.abc import Iterable as _Iterable, Mapping as _Mapping
from typing import ClassVar as _ClassVar, Optional as _Optional, Union as _Union

DESCRIPTOR: _descriptor.FileDescriptor

class StatsMode(int, metaclass=_enum_type_wrapper.EnumTypeWrapper):
    __slots__ = ()
    STATS_MODE_UNSPECIFIED: _ClassVar[StatsMode]
    STATS_MODE_RUN_RATE: _ClassVar[StatsMode]
    STATS_MODE_HISTORICAL: _ClassVar[StatsMode]
STATS_MODE_UNSPECIFIED: StatsMode
STATS_MODE_RUN_RATE: StatsMode
STATS_MODE_HISTORICAL: StatsMode

class GetStatsRequest(_message.Message):
    __slots__ = ("scope", "start", "end", "selector", "metrics")
    class SelectorEntry(_message.Message):
        __slots__ = ("key", "value")
        KEY_FIELD_NUMBER: _ClassVar[int]
        VALUE_FIELD_NUMBER: _ClassVar[int]
        key: str
        value: str
        def __init__(self, key: _Optional[str] = ..., value: _Optional[str] = ...) -> None: ...
    SCOPE_FIELD_NUMBER: _ClassVar[int]
    START_FIELD_NUMBER: _ClassVar[int]
    END_FIELD_NUMBER: _ClassVar[int]
    SELECTOR_FIELD_NUMBER: _ClassVar[int]
    METRICS_FIELD_NUMBER: _ClassVar[int]
    scope: str
    start: _timestamp_pb2.Timestamp
    end: _timestamp_pb2.Timestamp
    selector: _containers.ScalarMap[str, str]
    metrics: _containers.RepeatedScalarFieldContainer[str]
    def __init__(self, scope: _Optional[str] = ..., start: _Optional[_Union[datetime.datetime, _timestamp_pb2.Timestamp, _Mapping]] = ..., end: _Optional[_Union[datetime.datetime, _timestamp_pb2.Timestamp, _Mapping]] = ..., selector: _Optional[_Mapping[str, str]] = ..., metrics: _Optional[_Iterable[str]] = ...) -> None: ...

class GetStatsResponse(_message.Message):
    __slots__ = ("rows", "priceable", "mode", "warnings")
    ROWS_FIELD_NUMBER: _ClassVar[int]
    PRICEABLE_FIELD_NUMBER: _ClassVar[int]
    MODE_FIELD_NUMBER: _ClassVar[int]
    WARNINGS_FIELD_NUMBER: _ClassVar[int]
    rows: _containers.RepeatedCompositeFieldContainer[UsageRow]
    priceable: _containers.RepeatedCompositeFieldContainer[_costsource_pb2.ResourceDescriptor]
    mode: StatsMode
    warnings: _containers.RepeatedScalarFieldContainer[str]
    def __init__(self, rows: _Optional[_Iterable[_Union[UsageRow, _Mapping]]] = ..., priceable: _Optional[_Iterable[_Union[_costsource_pb2.ResourceDescriptor, _Mapping]]] = ..., mode: _Optional[_Union[StatsMode, str]] = ..., warnings: _Optional[_Iterable[str]] = ...) -> None: ...

class UsageRow(_message.Message):
    __slots__ = ("subject", "metric", "amount", "unit")
    class SubjectEntry(_message.Message):
        __slots__ = ("key", "value")
        KEY_FIELD_NUMBER: _ClassVar[int]
        VALUE_FIELD_NUMBER: _ClassVar[int]
        key: str
        value: str
        def __init__(self, key: _Optional[str] = ..., value: _Optional[str] = ...) -> None: ...
    SUBJECT_FIELD_NUMBER: _ClassVar[int]
    METRIC_FIELD_NUMBER: _ClassVar[int]
    AMOUNT_FIELD_NUMBER: _ClassVar[int]
    UNIT_FIELD_NUMBER: _ClassVar[int]
    subject: _containers.ScalarMap[str, str]
    metric: str
    amount: float
    unit: str
    def __init__(self, subject: _Optional[_Mapping[str, str]] = ..., metric: _Optional[str] = ..., amount: _Optional[float] = ..., unit: _Optional[str] = ...) -> None: ...
