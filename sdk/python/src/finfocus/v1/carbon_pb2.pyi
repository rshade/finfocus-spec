import datetime

from google.protobuf import timestamp_pb2 as _timestamp_pb2
from google.protobuf.internal import containers as _containers
from google.protobuf.internal import enum_type_wrapper as _enum_type_wrapper
from google.protobuf import descriptor as _descriptor
from google.protobuf import message as _message
from collections.abc import Iterable as _Iterable, Mapping as _Mapping
from typing import ClassVar as _ClassVar, Optional as _Optional, Union as _Union

DESCRIPTOR: _descriptor.FileDescriptor

class CarbonAccountingMethod(int, metaclass=_enum_type_wrapper.EnumTypeWrapper):
    __slots__ = ()
    CARBON_ACCOUNTING_METHOD_UNSPECIFIED: _ClassVar[CarbonAccountingMethod]
    CARBON_ACCOUNTING_METHOD_MARKET_BASED: _ClassVar[CarbonAccountingMethod]
    CARBON_ACCOUNTING_METHOD_LOCATION_BASED: _ClassVar[CarbonAccountingMethod]

class CarbonEmissionsScope(int, metaclass=_enum_type_wrapper.EnumTypeWrapper):
    __slots__ = ()
    CARBON_EMISSIONS_SCOPE_UNSPECIFIED: _ClassVar[CarbonEmissionsScope]
    CARBON_EMISSIONS_SCOPE_TOTAL: _ClassVar[CarbonEmissionsScope]
    CARBON_EMISSIONS_SCOPE_SCOPE_1: _ClassVar[CarbonEmissionsScope]
    CARBON_EMISSIONS_SCOPE_SCOPE_2: _ClassVar[CarbonEmissionsScope]
    CARBON_EMISSIONS_SCOPE_SCOPE_3: _ClassVar[CarbonEmissionsScope]
CARBON_ACCOUNTING_METHOD_UNSPECIFIED: CarbonAccountingMethod
CARBON_ACCOUNTING_METHOD_MARKET_BASED: CarbonAccountingMethod
CARBON_ACCOUNTING_METHOD_LOCATION_BASED: CarbonAccountingMethod
CARBON_EMISSIONS_SCOPE_UNSPECIFIED: CarbonEmissionsScope
CARBON_EMISSIONS_SCOPE_TOTAL: CarbonEmissionsScope
CARBON_EMISSIONS_SCOPE_SCOPE_1: CarbonEmissionsScope
CARBON_EMISSIONS_SCOPE_SCOPE_2: CarbonEmissionsScope
CARBON_EMISSIONS_SCOPE_SCOPE_3: CarbonEmissionsScope

class GetCarbonEmissionsRequest(_message.Message):
    __slots__ = ("start", "end", "account_ids", "regions", "services", "method", "scope", "page_size", "page_token")
    START_FIELD_NUMBER: _ClassVar[int]
    END_FIELD_NUMBER: _ClassVar[int]
    ACCOUNT_IDS_FIELD_NUMBER: _ClassVar[int]
    REGIONS_FIELD_NUMBER: _ClassVar[int]
    SERVICES_FIELD_NUMBER: _ClassVar[int]
    METHOD_FIELD_NUMBER: _ClassVar[int]
    SCOPE_FIELD_NUMBER: _ClassVar[int]
    PAGE_SIZE_FIELD_NUMBER: _ClassVar[int]
    PAGE_TOKEN_FIELD_NUMBER: _ClassVar[int]
    start: _timestamp_pb2.Timestamp
    end: _timestamp_pb2.Timestamp
    account_ids: _containers.RepeatedScalarFieldContainer[str]
    regions: _containers.RepeatedScalarFieldContainer[str]
    services: _containers.RepeatedScalarFieldContainer[str]
    method: CarbonAccountingMethod
    scope: CarbonEmissionsScope
    page_size: int
    page_token: str
    def __init__(self, start: _Optional[_Union[datetime.datetime, _timestamp_pb2.Timestamp, _Mapping]] = ..., end: _Optional[_Union[datetime.datetime, _timestamp_pb2.Timestamp, _Mapping]] = ..., account_ids: _Optional[_Iterable[str]] = ..., regions: _Optional[_Iterable[str]] = ..., services: _Optional[_Iterable[str]] = ..., method: _Optional[_Union[CarbonAccountingMethod, str]] = ..., scope: _Optional[_Union[CarbonEmissionsScope, str]] = ..., page_size: _Optional[int] = ..., page_token: _Optional[str] = ...) -> None: ...

class CarbonEmissionRecord(_message.Message):
    __slots__ = ("id", "provider", "source", "account_id", "region", "service", "start", "end", "method", "scope", "model_version", "value", "unit", "retrieved_at")
    ID_FIELD_NUMBER: _ClassVar[int]
    PROVIDER_FIELD_NUMBER: _ClassVar[int]
    SOURCE_FIELD_NUMBER: _ClassVar[int]
    ACCOUNT_ID_FIELD_NUMBER: _ClassVar[int]
    REGION_FIELD_NUMBER: _ClassVar[int]
    SERVICE_FIELD_NUMBER: _ClassVar[int]
    START_FIELD_NUMBER: _ClassVar[int]
    END_FIELD_NUMBER: _ClassVar[int]
    METHOD_FIELD_NUMBER: _ClassVar[int]
    SCOPE_FIELD_NUMBER: _ClassVar[int]
    MODEL_VERSION_FIELD_NUMBER: _ClassVar[int]
    VALUE_FIELD_NUMBER: _ClassVar[int]
    UNIT_FIELD_NUMBER: _ClassVar[int]
    RETRIEVED_AT_FIELD_NUMBER: _ClassVar[int]
    id: str
    provider: str
    source: str
    account_id: str
    region: str
    service: str
    start: _timestamp_pb2.Timestamp
    end: _timestamp_pb2.Timestamp
    method: CarbonAccountingMethod
    scope: CarbonEmissionsScope
    model_version: str
    value: float
    unit: str
    retrieved_at: _timestamp_pb2.Timestamp
    def __init__(self, id: _Optional[str] = ..., provider: _Optional[str] = ..., source: _Optional[str] = ..., account_id: _Optional[str] = ..., region: _Optional[str] = ..., service: _Optional[str] = ..., start: _Optional[_Union[datetime.datetime, _timestamp_pb2.Timestamp, _Mapping]] = ..., end: _Optional[_Union[datetime.datetime, _timestamp_pb2.Timestamp, _Mapping]] = ..., method: _Optional[_Union[CarbonAccountingMethod, str]] = ..., scope: _Optional[_Union[CarbonEmissionsScope, str]] = ..., model_version: _Optional[str] = ..., value: _Optional[float] = ..., unit: _Optional[str] = ..., retrieved_at: _Optional[_Union[datetime.datetime, _timestamp_pb2.Timestamp, _Mapping]] = ...) -> None: ...

class GetCarbonEmissionsResponse(_message.Message):
    __slots__ = ("records", "next_page_token")
    RECORDS_FIELD_NUMBER: _ClassVar[int]
    NEXT_PAGE_TOKEN_FIELD_NUMBER: _ClassVar[int]
    records: _containers.RepeatedCompositeFieldContainer[CarbonEmissionRecord]
    next_page_token: str
    def __init__(self, records: _Optional[_Iterable[_Union[CarbonEmissionRecord, _Mapping]]] = ..., next_page_token: _Optional[str] = ...) -> None: ...
