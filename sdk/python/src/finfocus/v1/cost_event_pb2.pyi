import datetime

from google.protobuf import timestamp_pb2 as _timestamp_pb2
from finfocus.v1 import options_pb2 as _options_pb2
from google.protobuf.internal import containers as _containers
from google.protobuf.internal import enum_type_wrapper as _enum_type_wrapper
from google.protobuf import descriptor as _descriptor
from google.protobuf import message as _message
from collections.abc import Iterable as _Iterable, Mapping as _Mapping
from typing import ClassVar as _ClassVar, Optional as _Optional, Union as _Union

DESCRIPTOR: _descriptor.FileDescriptor

class CostEventType(int, metaclass=_enum_type_wrapper.EnumTypeWrapper):
    __slots__ = ()
    COST_EVENT_TYPE_UNSPECIFIED: _ClassVar[CostEventType]
    COST_EVENT_TYPE_BUDGET_THRESHOLD: _ClassVar[CostEventType]
    COST_EVENT_TYPE_SPEND_SPIKE: _ClassVar[CostEventType]
    COST_EVENT_TYPE_ANOMALY_DETECTED: _ClassVar[CostEventType]
    COST_EVENT_TYPE_ANOMALY_RESOLVED: _ClassVar[CostEventType]
    COST_EVENT_TYPE_COMMITMENT_EXPIRY: _ClassVar[CostEventType]
    COST_EVENT_TYPE_OTHER: _ClassVar[CostEventType]

class CostEventSeverity(int, metaclass=_enum_type_wrapper.EnumTypeWrapper):
    __slots__ = ()
    COST_EVENT_SEVERITY_UNSPECIFIED: _ClassVar[CostEventSeverity]
    COST_EVENT_SEVERITY_INFO: _ClassVar[CostEventSeverity]
    COST_EVENT_SEVERITY_WARNING: _ClassVar[CostEventSeverity]
    COST_EVENT_SEVERITY_CRITICAL: _ClassVar[CostEventSeverity]
COST_EVENT_TYPE_UNSPECIFIED: CostEventType
COST_EVENT_TYPE_BUDGET_THRESHOLD: CostEventType
COST_EVENT_TYPE_SPEND_SPIKE: CostEventType
COST_EVENT_TYPE_ANOMALY_DETECTED: CostEventType
COST_EVENT_TYPE_ANOMALY_RESOLVED: CostEventType
COST_EVENT_TYPE_COMMITMENT_EXPIRY: CostEventType
COST_EVENT_TYPE_OTHER: CostEventType
COST_EVENT_SEVERITY_UNSPECIFIED: CostEventSeverity
COST_EVENT_SEVERITY_INFO: CostEventSeverity
COST_EVENT_SEVERITY_WARNING: CostEventSeverity
COST_EVENT_SEVERITY_CRITICAL: CostEventSeverity

class CostEvent(_message.Message):
    __slots__ = ("id", "type", "severity", "occurred_at", "observed_at", "title", "description", "source", "provider", "account_id", "resource_id", "service", "region", "amount", "threshold_amount", "currency", "usage_amount", "usage_unit", "url", "metadata")
    class MetadataEntry(_message.Message):
        __slots__ = ("key", "value")
        KEY_FIELD_NUMBER: _ClassVar[int]
        VALUE_FIELD_NUMBER: _ClassVar[int]
        key: str
        value: str
        def __init__(self, key: _Optional[str] = ..., value: _Optional[str] = ...) -> None: ...
    ID_FIELD_NUMBER: _ClassVar[int]
    TYPE_FIELD_NUMBER: _ClassVar[int]
    SEVERITY_FIELD_NUMBER: _ClassVar[int]
    OCCURRED_AT_FIELD_NUMBER: _ClassVar[int]
    OBSERVED_AT_FIELD_NUMBER: _ClassVar[int]
    TITLE_FIELD_NUMBER: _ClassVar[int]
    DESCRIPTION_FIELD_NUMBER: _ClassVar[int]
    SOURCE_FIELD_NUMBER: _ClassVar[int]
    PROVIDER_FIELD_NUMBER: _ClassVar[int]
    ACCOUNT_ID_FIELD_NUMBER: _ClassVar[int]
    RESOURCE_ID_FIELD_NUMBER: _ClassVar[int]
    SERVICE_FIELD_NUMBER: _ClassVar[int]
    REGION_FIELD_NUMBER: _ClassVar[int]
    AMOUNT_FIELD_NUMBER: _ClassVar[int]
    THRESHOLD_AMOUNT_FIELD_NUMBER: _ClassVar[int]
    CURRENCY_FIELD_NUMBER: _ClassVar[int]
    USAGE_AMOUNT_FIELD_NUMBER: _ClassVar[int]
    USAGE_UNIT_FIELD_NUMBER: _ClassVar[int]
    URL_FIELD_NUMBER: _ClassVar[int]
    METADATA_FIELD_NUMBER: _ClassVar[int]
    id: str
    type: CostEventType
    severity: CostEventSeverity
    occurred_at: _timestamp_pb2.Timestamp
    observed_at: _timestamp_pb2.Timestamp
    title: str
    description: str
    source: str
    provider: str
    account_id: str
    resource_id: str
    service: str
    region: str
    amount: float
    threshold_amount: float
    currency: str
    usage_amount: float
    usage_unit: str
    url: str
    metadata: _containers.ScalarMap[str, str]
    def __init__(self, id: _Optional[str] = ..., type: _Optional[_Union[CostEventType, str]] = ..., severity: _Optional[_Union[CostEventSeverity, str]] = ..., occurred_at: _Optional[_Union[datetime.datetime, _timestamp_pb2.Timestamp, _Mapping]] = ..., observed_at: _Optional[_Union[datetime.datetime, _timestamp_pb2.Timestamp, _Mapping]] = ..., title: _Optional[str] = ..., description: _Optional[str] = ..., source: _Optional[str] = ..., provider: _Optional[str] = ..., account_id: _Optional[str] = ..., resource_id: _Optional[str] = ..., service: _Optional[str] = ..., region: _Optional[str] = ..., amount: _Optional[float] = ..., threshold_amount: _Optional[float] = ..., currency: _Optional[str] = ..., usage_amount: _Optional[float] = ..., usage_unit: _Optional[str] = ..., url: _Optional[str] = ..., metadata: _Optional[_Mapping[str, str]] = ...) -> None: ...

class ListCostEventsRequest(_message.Message):
    __slots__ = ("cursor", "since", "until", "page_size", "types", "min_severity", "provider", "account_id")
    CURSOR_FIELD_NUMBER: _ClassVar[int]
    SINCE_FIELD_NUMBER: _ClassVar[int]
    UNTIL_FIELD_NUMBER: _ClassVar[int]
    PAGE_SIZE_FIELD_NUMBER: _ClassVar[int]
    TYPES_FIELD_NUMBER: _ClassVar[int]
    MIN_SEVERITY_FIELD_NUMBER: _ClassVar[int]
    PROVIDER_FIELD_NUMBER: _ClassVar[int]
    ACCOUNT_ID_FIELD_NUMBER: _ClassVar[int]
    cursor: str
    since: _timestamp_pb2.Timestamp
    until: _timestamp_pb2.Timestamp
    page_size: int
    types: _containers.RepeatedScalarFieldContainer[CostEventType]
    min_severity: CostEventSeverity
    provider: str
    account_id: str
    def __init__(self, cursor: _Optional[str] = ..., since: _Optional[_Union[datetime.datetime, _timestamp_pb2.Timestamp, _Mapping]] = ..., until: _Optional[_Union[datetime.datetime, _timestamp_pb2.Timestamp, _Mapping]] = ..., page_size: _Optional[int] = ..., types: _Optional[_Iterable[_Union[CostEventType, str]]] = ..., min_severity: _Optional[_Union[CostEventSeverity, str]] = ..., provider: _Optional[str] = ..., account_id: _Optional[str] = ...) -> None: ...

class ListCostEventsResponse(_message.Message):
    __slots__ = ("events", "next_cursor")
    EVENTS_FIELD_NUMBER: _ClassVar[int]
    NEXT_CURSOR_FIELD_NUMBER: _ClassVar[int]
    events: _containers.RepeatedCompositeFieldContainer[CostEvent]
    next_cursor: str
    def __init__(self, events: _Optional[_Iterable[_Union[CostEvent, _Mapping]]] = ..., next_cursor: _Optional[str] = ...) -> None: ...
