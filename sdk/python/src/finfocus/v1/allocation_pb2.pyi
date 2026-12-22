import datetime

from google.protobuf import timestamp_pb2 as _timestamp_pb2
from finfocus.v1 import costsource_pb2 as _costsource_pb2
from finfocus.v1 import usage_pb2 as _usage_pb2
from finfocus.v1 import options_pb2 as _options_pb2
from google.protobuf.internal import containers as _containers
from google.protobuf import descriptor as _descriptor
from google.protobuf import message as _message
from collections.abc import Iterable as _Iterable, Mapping as _Mapping
from typing import ClassVar as _ClassVar, Optional as _Optional, Union as _Union

DESCRIPTOR: _descriptor.FileDescriptor

class PricedResource(_message.Message):
    __slots__ = ("resource", "cost", "currency", "priced", "note")
    RESOURCE_FIELD_NUMBER: _ClassVar[int]
    COST_FIELD_NUMBER: _ClassVar[int]
    CURRENCY_FIELD_NUMBER: _ClassVar[int]
    PRICED_FIELD_NUMBER: _ClassVar[int]
    NOTE_FIELD_NUMBER: _ClassVar[int]
    resource: _costsource_pb2.ResourceDescriptor
    cost: float
    currency: str
    priced: bool
    note: str
    def __init__(self, resource: _Optional[_Union[_costsource_pb2.ResourceDescriptor, _Mapping]] = ..., cost: _Optional[float] = ..., currency: _Optional[str] = ..., priced: _Optional[bool] = ..., note: _Optional[str] = ...) -> None: ...

class AllocateRequest(_message.Message):
    __slots__ = ("usage", "priced", "policy_json", "mode", "start", "end", "selector")
    class SelectorEntry(_message.Message):
        __slots__ = ("key", "value")
        KEY_FIELD_NUMBER: _ClassVar[int]
        VALUE_FIELD_NUMBER: _ClassVar[int]
        key: str
        value: str
        def __init__(self, key: _Optional[str] = ..., value: _Optional[str] = ...) -> None: ...
    USAGE_FIELD_NUMBER: _ClassVar[int]
    PRICED_FIELD_NUMBER: _ClassVar[int]
    POLICY_JSON_FIELD_NUMBER: _ClassVar[int]
    MODE_FIELD_NUMBER: _ClassVar[int]
    START_FIELD_NUMBER: _ClassVar[int]
    END_FIELD_NUMBER: _ClassVar[int]
    SELECTOR_FIELD_NUMBER: _ClassVar[int]
    usage: _containers.RepeatedCompositeFieldContainer[_usage_pb2.UsageRow]
    priced: _containers.RepeatedCompositeFieldContainer[PricedResource]
    policy_json: bytes
    mode: _usage_pb2.StatsMode
    start: _timestamp_pb2.Timestamp
    end: _timestamp_pb2.Timestamp
    selector: _containers.ScalarMap[str, str]
    def __init__(self, usage: _Optional[_Iterable[_Union[_usage_pb2.UsageRow, _Mapping]]] = ..., priced: _Optional[_Iterable[_Union[PricedResource, _Mapping]]] = ..., policy_json: _Optional[bytes] = ..., mode: _Optional[_Union[_usage_pb2.StatsMode, str]] = ..., start: _Optional[_Union[datetime.datetime, _timestamp_pb2.Timestamp, _Mapping]] = ..., end: _Optional[_Union[datetime.datetime, _timestamp_pb2.Timestamp, _Mapping]] = ..., selector: _Optional[_Mapping[str, str]] = ...) -> None: ...

class AllocateResponse(_message.Message):
    __slots__ = ("rows", "effective_policy_json", "policy_digest", "warnings", "start", "end")
    ROWS_FIELD_NUMBER: _ClassVar[int]
    EFFECTIVE_POLICY_JSON_FIELD_NUMBER: _ClassVar[int]
    POLICY_DIGEST_FIELD_NUMBER: _ClassVar[int]
    WARNINGS_FIELD_NUMBER: _ClassVar[int]
    START_FIELD_NUMBER: _ClassVar[int]
    END_FIELD_NUMBER: _ClassVar[int]
    rows: _containers.RepeatedCompositeFieldContainer[AllocationRow]
    effective_policy_json: bytes
    policy_digest: str
    warnings: _containers.RepeatedScalarFieldContainer[str]
    start: _timestamp_pb2.Timestamp
    end: _timestamp_pb2.Timestamp
    def __init__(self, rows: _Optional[_Iterable[_Union[AllocationRow, _Mapping]]] = ..., effective_policy_json: _Optional[bytes] = ..., policy_digest: _Optional[str] = ..., warnings: _Optional[_Iterable[str]] = ..., start: _Optional[_Union[datetime.datetime, _timestamp_pb2.Timestamp, _Mapping]] = ..., end: _Optional[_Union[datetime.datetime, _timestamp_pb2.Timestamp, _Mapping]] = ...) -> None: ...

class AllocationRow(_message.Message):
    __slots__ = ("subject", "cpu_cost", "mem_cost", "total_cost", "currency", "note", "allocated_method_id", "allocated_method_details", "allocated_resource_id", "lineage", "cost_components")
    class SubjectEntry(_message.Message):
        __slots__ = ("key", "value")
        KEY_FIELD_NUMBER: _ClassVar[int]
        VALUE_FIELD_NUMBER: _ClassVar[int]
        key: str
        value: str
        def __init__(self, key: _Optional[str] = ..., value: _Optional[str] = ...) -> None: ...
    class CostComponentsEntry(_message.Message):
        __slots__ = ("key", "value")
        KEY_FIELD_NUMBER: _ClassVar[int]
        VALUE_FIELD_NUMBER: _ClassVar[int]
        key: str
        value: float
        def __init__(self, key: _Optional[str] = ..., value: _Optional[float] = ...) -> None: ...
    SUBJECT_FIELD_NUMBER: _ClassVar[int]
    CPU_COST_FIELD_NUMBER: _ClassVar[int]
    MEM_COST_FIELD_NUMBER: _ClassVar[int]
    TOTAL_COST_FIELD_NUMBER: _ClassVar[int]
    CURRENCY_FIELD_NUMBER: _ClassVar[int]
    NOTE_FIELD_NUMBER: _ClassVar[int]
    ALLOCATED_METHOD_ID_FIELD_NUMBER: _ClassVar[int]
    ALLOCATED_METHOD_DETAILS_FIELD_NUMBER: _ClassVar[int]
    ALLOCATED_RESOURCE_ID_FIELD_NUMBER: _ClassVar[int]
    LINEAGE_FIELD_NUMBER: _ClassVar[int]
    COST_COMPONENTS_FIELD_NUMBER: _ClassVar[int]
    subject: _containers.ScalarMap[str, str]
    cpu_cost: float
    mem_cost: float
    total_cost: float
    currency: str
    note: str
    allocated_method_id: str
    allocated_method_details: str
    allocated_resource_id: str
    lineage: _costsource_pb2.LineageNode
    cost_components: _containers.ScalarMap[str, float]
    def __init__(self, subject: _Optional[_Mapping[str, str]] = ..., cpu_cost: _Optional[float] = ..., mem_cost: _Optional[float] = ..., total_cost: _Optional[float] = ..., currency: _Optional[str] = ..., note: _Optional[str] = ..., allocated_method_id: _Optional[str] = ..., allocated_method_details: _Optional[str] = ..., allocated_resource_id: _Optional[str] = ..., lineage: _Optional[_Union[_costsource_pb2.LineageNode, _Mapping]] = ..., cost_components: _Optional[_Mapping[str, float]] = ...) -> None: ...
