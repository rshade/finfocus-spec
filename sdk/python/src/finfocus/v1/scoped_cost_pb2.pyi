import datetime

from google.protobuf import timestamp_pb2 as _timestamp_pb2
from finfocus.v1 import options_pb2 as _options_pb2
from finfocus.v1 import costsource_pb2 as _costsource_pb2
from google.protobuf.internal import containers as _containers
from google.protobuf import descriptor as _descriptor
from google.protobuf import message as _message
from collections.abc import Iterable as _Iterable, Mapping as _Mapping
from typing import ClassVar as _ClassVar, Optional as _Optional, Union as _Union

DESCRIPTOR: _descriptor.FileDescriptor

class CostScope(_message.Message):
    __slots__ = ("provider", "billing_account_id", "sub_account_id", "service_name", "region_id", "workspace_id", "organization_id")
    PROVIDER_FIELD_NUMBER: _ClassVar[int]
    BILLING_ACCOUNT_ID_FIELD_NUMBER: _ClassVar[int]
    SUB_ACCOUNT_ID_FIELD_NUMBER: _ClassVar[int]
    SERVICE_NAME_FIELD_NUMBER: _ClassVar[int]
    REGION_ID_FIELD_NUMBER: _ClassVar[int]
    WORKSPACE_ID_FIELD_NUMBER: _ClassVar[int]
    ORGANIZATION_ID_FIELD_NUMBER: _ClassVar[int]
    provider: str
    billing_account_id: str
    sub_account_id: str
    service_name: str
    region_id: str
    workspace_id: str
    organization_id: str
    def __init__(self, provider: _Optional[str] = ..., billing_account_id: _Optional[str] = ..., sub_account_id: _Optional[str] = ..., service_name: _Optional[str] = ..., region_id: _Optional[str] = ..., workspace_id: _Optional[str] = ..., organization_id: _Optional[str] = ...) -> None: ...

class GetScopedCostRequest(_message.Message):
    __slots__ = ("scope", "start", "end")
    SCOPE_FIELD_NUMBER: _ClassVar[int]
    START_FIELD_NUMBER: _ClassVar[int]
    END_FIELD_NUMBER: _ClassVar[int]
    scope: CostScope
    start: _timestamp_pb2.Timestamp
    end: _timestamp_pb2.Timestamp
    def __init__(self, scope: _Optional[_Union[CostScope, _Mapping]] = ..., start: _Optional[_Union[datetime.datetime, _timestamp_pb2.Timestamp, _Mapping]] = ..., end: _Optional[_Union[datetime.datetime, _timestamp_pb2.Timestamp, _Mapping]] = ...) -> None: ...

class ScopedCostRow(_message.Message):
    __slots__ = ("scope", "billed_cost", "billing_currency", "provenance")
    SCOPE_FIELD_NUMBER: _ClassVar[int]
    BILLED_COST_FIELD_NUMBER: _ClassVar[int]
    BILLING_CURRENCY_FIELD_NUMBER: _ClassVar[int]
    PROVENANCE_FIELD_NUMBER: _ClassVar[int]
    scope: CostScope
    billed_cost: float
    billing_currency: str
    provenance: _costsource_pb2.CostProvenance
    def __init__(self, scope: _Optional[_Union[CostScope, _Mapping]] = ..., billed_cost: _Optional[float] = ..., billing_currency: _Optional[str] = ..., provenance: _Optional[_Union[_costsource_pb2.CostProvenance, str]] = ...) -> None: ...

class ScopedCostForecast(_message.Message):
    __slots__ = ("start", "point", "lower", "upper", "currency", "method")
    START_FIELD_NUMBER: _ClassVar[int]
    POINT_FIELD_NUMBER: _ClassVar[int]
    LOWER_FIELD_NUMBER: _ClassVar[int]
    UPPER_FIELD_NUMBER: _ClassVar[int]
    CURRENCY_FIELD_NUMBER: _ClassVar[int]
    METHOD_FIELD_NUMBER: _ClassVar[int]
    start: _timestamp_pb2.Timestamp
    point: float
    lower: float
    upper: float
    currency: str
    method: str
    def __init__(self, start: _Optional[_Union[datetime.datetime, _timestamp_pb2.Timestamp, _Mapping]] = ..., point: _Optional[float] = ..., lower: _Optional[float] = ..., upper: _Optional[float] = ..., currency: _Optional[str] = ..., method: _Optional[str] = ...) -> None: ...

class GetScopedCostResponse(_message.Message):
    __slots__ = ("scope", "start", "end", "rows", "forecast")
    SCOPE_FIELD_NUMBER: _ClassVar[int]
    START_FIELD_NUMBER: _ClassVar[int]
    END_FIELD_NUMBER: _ClassVar[int]
    ROWS_FIELD_NUMBER: _ClassVar[int]
    FORECAST_FIELD_NUMBER: _ClassVar[int]
    scope: CostScope
    start: _timestamp_pb2.Timestamp
    end: _timestamp_pb2.Timestamp
    rows: _containers.RepeatedCompositeFieldContainer[ScopedCostRow]
    forecast: ScopedCostForecast
    def __init__(self, scope: _Optional[_Union[CostScope, _Mapping]] = ..., start: _Optional[_Union[datetime.datetime, _timestamp_pb2.Timestamp, _Mapping]] = ..., end: _Optional[_Union[datetime.datetime, _timestamp_pb2.Timestamp, _Mapping]] = ..., rows: _Optional[_Iterable[_Union[ScopedCostRow, _Mapping]]] = ..., forecast: _Optional[_Union[ScopedCostForecast, _Mapping]] = ...) -> None: ...
