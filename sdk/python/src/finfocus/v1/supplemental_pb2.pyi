import datetime

from google.protobuf import timestamp_pb2 as _timestamp_pb2
from finfocus.v1 import focus_pb2 as _focus_pb2
from finfocus.v1 import options_pb2 as _options_pb2
from google.protobuf.internal import containers as _containers
from google.protobuf import descriptor as _descriptor
from google.protobuf import message as _message
from collections.abc import Iterable as _Iterable, Mapping as _Mapping
from typing import ClassVar as _ClassVar, Optional as _Optional, Union as _Union

DESCRIPTOR: _descriptor.FileDescriptor

class GetContractCommitmentsRequest(_message.Message):
    __slots__ = ("start", "end", "page_size", "page_token")
    START_FIELD_NUMBER: _ClassVar[int]
    END_FIELD_NUMBER: _ClassVar[int]
    PAGE_SIZE_FIELD_NUMBER: _ClassVar[int]
    PAGE_TOKEN_FIELD_NUMBER: _ClassVar[int]
    start: _timestamp_pb2.Timestamp
    end: _timestamp_pb2.Timestamp
    page_size: int
    page_token: str
    def __init__(self, start: _Optional[_Union[datetime.datetime, _timestamp_pb2.Timestamp, _Mapping]] = ..., end: _Optional[_Union[datetime.datetime, _timestamp_pb2.Timestamp, _Mapping]] = ..., page_size: _Optional[int] = ..., page_token: _Optional[str] = ...) -> None: ...

class GetContractCommitmentsResponse(_message.Message):
    __slots__ = ("commitments", "next_page_token", "total_count")
    COMMITMENTS_FIELD_NUMBER: _ClassVar[int]
    NEXT_PAGE_TOKEN_FIELD_NUMBER: _ClassVar[int]
    TOTAL_COUNT_FIELD_NUMBER: _ClassVar[int]
    commitments: _containers.RepeatedCompositeFieldContainer[_focus_pb2.ContractCommitment]
    next_page_token: str
    total_count: int
    def __init__(self, commitments: _Optional[_Iterable[_Union[_focus_pb2.ContractCommitment, _Mapping]]] = ..., next_page_token: _Optional[str] = ..., total_count: _Optional[int] = ...) -> None: ...

class GetBillingPeriodsRequest(_message.Message):
    __slots__ = ("start", "end", "page_size", "page_token")
    START_FIELD_NUMBER: _ClassVar[int]
    END_FIELD_NUMBER: _ClassVar[int]
    PAGE_SIZE_FIELD_NUMBER: _ClassVar[int]
    PAGE_TOKEN_FIELD_NUMBER: _ClassVar[int]
    start: _timestamp_pb2.Timestamp
    end: _timestamp_pb2.Timestamp
    page_size: int
    page_token: str
    def __init__(self, start: _Optional[_Union[datetime.datetime, _timestamp_pb2.Timestamp, _Mapping]] = ..., end: _Optional[_Union[datetime.datetime, _timestamp_pb2.Timestamp, _Mapping]] = ..., page_size: _Optional[int] = ..., page_token: _Optional[str] = ...) -> None: ...

class GetBillingPeriodsResponse(_message.Message):
    __slots__ = ("billing_periods", "next_page_token", "total_count")
    BILLING_PERIODS_FIELD_NUMBER: _ClassVar[int]
    NEXT_PAGE_TOKEN_FIELD_NUMBER: _ClassVar[int]
    TOTAL_COUNT_FIELD_NUMBER: _ClassVar[int]
    billing_periods: _containers.RepeatedCompositeFieldContainer[_focus_pb2.BillingPeriod]
    next_page_token: str
    total_count: int
    def __init__(self, billing_periods: _Optional[_Iterable[_Union[_focus_pb2.BillingPeriod, _Mapping]]] = ..., next_page_token: _Optional[str] = ..., total_count: _Optional[int] = ...) -> None: ...

class GetInvoiceDetailsRequest(_message.Message):
    __slots__ = ("start", "end", "page_size", "page_token")
    START_FIELD_NUMBER: _ClassVar[int]
    END_FIELD_NUMBER: _ClassVar[int]
    PAGE_SIZE_FIELD_NUMBER: _ClassVar[int]
    PAGE_TOKEN_FIELD_NUMBER: _ClassVar[int]
    start: _timestamp_pb2.Timestamp
    end: _timestamp_pb2.Timestamp
    page_size: int
    page_token: str
    def __init__(self, start: _Optional[_Union[datetime.datetime, _timestamp_pb2.Timestamp, _Mapping]] = ..., end: _Optional[_Union[datetime.datetime, _timestamp_pb2.Timestamp, _Mapping]] = ..., page_size: _Optional[int] = ..., page_token: _Optional[str] = ...) -> None: ...

class GetInvoiceDetailsResponse(_message.Message):
    __slots__ = ("invoice_details", "next_page_token", "total_count")
    INVOICE_DETAILS_FIELD_NUMBER: _ClassVar[int]
    NEXT_PAGE_TOKEN_FIELD_NUMBER: _ClassVar[int]
    TOTAL_COUNT_FIELD_NUMBER: _ClassVar[int]
    invoice_details: _containers.RepeatedCompositeFieldContainer[_focus_pb2.InvoiceDetail]
    next_page_token: str
    total_count: int
    def __init__(self, invoice_details: _Optional[_Iterable[_Union[_focus_pb2.InvoiceDetail, _Mapping]]] = ..., next_page_token: _Optional[str] = ..., total_count: _Optional[int] = ...) -> None: ...

class GetSkuPricesRequest(_message.Message):
    __slots__ = ("start", "end", "page_size", "page_token", "partition")
    START_FIELD_NUMBER: _ClassVar[int]
    END_FIELD_NUMBER: _ClassVar[int]
    PAGE_SIZE_FIELD_NUMBER: _ClassVar[int]
    PAGE_TOKEN_FIELD_NUMBER: _ClassVar[int]
    PARTITION_FIELD_NUMBER: _ClassVar[int]
    start: _timestamp_pb2.Timestamp
    end: _timestamp_pb2.Timestamp
    page_size: int
    page_token: str
    partition: str
    def __init__(self, start: _Optional[_Union[datetime.datetime, _timestamp_pb2.Timestamp, _Mapping]] = ..., end: _Optional[_Union[datetime.datetime, _timestamp_pb2.Timestamp, _Mapping]] = ..., page_size: _Optional[int] = ..., page_token: _Optional[str] = ..., partition: _Optional[str] = ...) -> None: ...

class SkuPrice(_message.Message):
    __slots__ = ("service_provider_name", "sku_id", "sku_price_id", "unit_price", "unit_price_type", "pricing_currency", "pricing_unit", "sku_price_effective_start", "sku_price_effective_end", "sku_price_description", "contract_id", "sku_price_eligibility", "sku_price_details", "partition", "pricing_service_name", "pricing_region_id")
    SERVICE_PROVIDER_NAME_FIELD_NUMBER: _ClassVar[int]
    SKU_ID_FIELD_NUMBER: _ClassVar[int]
    SKU_PRICE_ID_FIELD_NUMBER: _ClassVar[int]
    UNIT_PRICE_FIELD_NUMBER: _ClassVar[int]
    UNIT_PRICE_TYPE_FIELD_NUMBER: _ClassVar[int]
    PRICING_CURRENCY_FIELD_NUMBER: _ClassVar[int]
    PRICING_UNIT_FIELD_NUMBER: _ClassVar[int]
    SKU_PRICE_EFFECTIVE_START_FIELD_NUMBER: _ClassVar[int]
    SKU_PRICE_EFFECTIVE_END_FIELD_NUMBER: _ClassVar[int]
    SKU_PRICE_DESCRIPTION_FIELD_NUMBER: _ClassVar[int]
    CONTRACT_ID_FIELD_NUMBER: _ClassVar[int]
    SKU_PRICE_ELIGIBILITY_FIELD_NUMBER: _ClassVar[int]
    SKU_PRICE_DETAILS_FIELD_NUMBER: _ClassVar[int]
    PARTITION_FIELD_NUMBER: _ClassVar[int]
    PRICING_SERVICE_NAME_FIELD_NUMBER: _ClassVar[int]
    PRICING_REGION_ID_FIELD_NUMBER: _ClassVar[int]
    service_provider_name: str
    sku_id: str
    sku_price_id: str
    unit_price: str
    unit_price_type: str
    pricing_currency: str
    pricing_unit: str
    sku_price_effective_start: _timestamp_pb2.Timestamp
    sku_price_effective_end: _timestamp_pb2.Timestamp
    sku_price_description: str
    contract_id: str
    sku_price_eligibility: str
    sku_price_details: str
    partition: str
    pricing_service_name: str
    pricing_region_id: str
    def __init__(self, service_provider_name: _Optional[str] = ..., sku_id: _Optional[str] = ..., sku_price_id: _Optional[str] = ..., unit_price: _Optional[str] = ..., unit_price_type: _Optional[str] = ..., pricing_currency: _Optional[str] = ..., pricing_unit: _Optional[str] = ..., sku_price_effective_start: _Optional[_Union[datetime.datetime, _timestamp_pb2.Timestamp, _Mapping]] = ..., sku_price_effective_end: _Optional[_Union[datetime.datetime, _timestamp_pb2.Timestamp, _Mapping]] = ..., sku_price_description: _Optional[str] = ..., contract_id: _Optional[str] = ..., sku_price_eligibility: _Optional[str] = ..., sku_price_details: _Optional[str] = ..., partition: _Optional[str] = ..., pricing_service_name: _Optional[str] = ..., pricing_region_id: _Optional[str] = ...) -> None: ...

class GetSkuPricesResponse(_message.Message):
    __slots__ = ("sku_prices", "next_page_token", "total_count")
    SKU_PRICES_FIELD_NUMBER: _ClassVar[int]
    NEXT_PAGE_TOKEN_FIELD_NUMBER: _ClassVar[int]
    TOTAL_COUNT_FIELD_NUMBER: _ClassVar[int]
    sku_prices: _containers.RepeatedCompositeFieldContainer[SkuPrice]
    next_page_token: str
    total_count: int
    def __init__(self, sku_prices: _Optional[_Iterable[_Union[SkuPrice, _Mapping]]] = ..., next_page_token: _Optional[str] = ..., total_count: _Optional[int] = ...) -> None: ...
