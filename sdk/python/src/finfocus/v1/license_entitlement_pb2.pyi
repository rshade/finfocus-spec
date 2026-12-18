import datetime

from google.protobuf import timestamp_pb2 as _timestamp_pb2
from finfocus.v1 import enums_pb2 as _enums_pb2
from finfocus.v1 import options_pb2 as _options_pb2
from google.protobuf.internal import containers as _containers
from google.protobuf import descriptor as _descriptor
from google.protobuf import message as _message
from collections.abc import Iterable as _Iterable, Mapping as _Mapping
from typing import ClassVar as _ClassVar, Optional as _Optional, Union as _Union

DESCRIPTOR: _descriptor.FileDescriptor

class LicenseEntitlement(_message.Message):
    __slots__ = ("publisher", "product", "edition", "metric", "owned", "consumed", "available", "agreement_id")
    PUBLISHER_FIELD_NUMBER: _ClassVar[int]
    PRODUCT_FIELD_NUMBER: _ClassVar[int]
    EDITION_FIELD_NUMBER: _ClassVar[int]
    METRIC_FIELD_NUMBER: _ClassVar[int]
    OWNED_FIELD_NUMBER: _ClassVar[int]
    CONSUMED_FIELD_NUMBER: _ClassVar[int]
    AVAILABLE_FIELD_NUMBER: _ClassVar[int]
    AGREEMENT_ID_FIELD_NUMBER: _ClassVar[int]
    publisher: str
    product: str
    edition: str
    metric: _enums_pb2.LicenseMetric
    owned: float
    consumed: float
    available: float
    agreement_id: str
    def __init__(self, publisher: _Optional[str] = ..., product: _Optional[str] = ..., edition: _Optional[str] = ..., metric: _Optional[_Union[_enums_pb2.LicenseMetric, str]] = ..., owned: _Optional[float] = ..., consumed: _Optional[float] = ..., available: _Optional[float] = ..., agreement_id: _Optional[str] = ...) -> None: ...

class GetLicenseEntitlementsRequest(_message.Message):
    __slots__ = ("publisher", "product", "edition", "as_of", "page_size", "page_token")
    PUBLISHER_FIELD_NUMBER: _ClassVar[int]
    PRODUCT_FIELD_NUMBER: _ClassVar[int]
    EDITION_FIELD_NUMBER: _ClassVar[int]
    AS_OF_FIELD_NUMBER: _ClassVar[int]
    PAGE_SIZE_FIELD_NUMBER: _ClassVar[int]
    PAGE_TOKEN_FIELD_NUMBER: _ClassVar[int]
    publisher: str
    product: str
    edition: str
    as_of: _timestamp_pb2.Timestamp
    page_size: int
    page_token: str
    def __init__(self, publisher: _Optional[str] = ..., product: _Optional[str] = ..., edition: _Optional[str] = ..., as_of: _Optional[_Union[datetime.datetime, _timestamp_pb2.Timestamp, _Mapping]] = ..., page_size: _Optional[int] = ..., page_token: _Optional[str] = ...) -> None: ...

class GetLicenseEntitlementsResponse(_message.Message):
    __slots__ = ("entitlements", "next_page_token", "total_count")
    ENTITLEMENTS_FIELD_NUMBER: _ClassVar[int]
    NEXT_PAGE_TOKEN_FIELD_NUMBER: _ClassVar[int]
    TOTAL_COUNT_FIELD_NUMBER: _ClassVar[int]
    entitlements: _containers.RepeatedCompositeFieldContainer[LicenseEntitlement]
    next_page_token: str
    total_count: int
    def __init__(self, entitlements: _Optional[_Iterable[_Union[LicenseEntitlement, _Mapping]]] = ..., next_page_token: _Optional[str] = ..., total_count: _Optional[int] = ...) -> None: ...
