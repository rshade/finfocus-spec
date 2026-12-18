import datetime

from google.protobuf import timestamp_pb2 as _timestamp_pb2
from finfocus.v1 import enums_pb2 as _enums_pb2
from google.protobuf.internal import containers as _containers
from google.protobuf.internal import enum_type_wrapper as _enum_type_wrapper
from google.protobuf import descriptor as _descriptor
from google.protobuf import message as _message
from collections.abc import Mapping as _Mapping
from typing import ClassVar as _ClassVar, Optional as _Optional, Union as _Union

DESCRIPTOR: _descriptor.FileDescriptor

class FocusContractCommitmentCategory(int, metaclass=_enum_type_wrapper.EnumTypeWrapper):
    __slots__ = ()
    FOCUS_CONTRACT_COMMITMENT_CATEGORY_UNSPECIFIED: _ClassVar[FocusContractCommitmentCategory]
    FOCUS_CONTRACT_COMMITMENT_CATEGORY_SPEND: _ClassVar[FocusContractCommitmentCategory]
    FOCUS_CONTRACT_COMMITMENT_CATEGORY_USAGE: _ClassVar[FocusContractCommitmentCategory]

class FocusContractCommitmentBenefitCategory(int, metaclass=_enum_type_wrapper.EnumTypeWrapper):
    __slots__ = ()
    FOCUS_CONTRACT_COMMITMENT_BENEFIT_CATEGORY_UNSPECIFIED: _ClassVar[FocusContractCommitmentBenefitCategory]
    FOCUS_CONTRACT_COMMITMENT_BENEFIT_CATEGORY_DISCOUNT: _ClassVar[FocusContractCommitmentBenefitCategory]
    FOCUS_CONTRACT_COMMITMENT_BENEFIT_CATEGORY_ENTITLEMENT: _ClassVar[FocusContractCommitmentBenefitCategory]
    FOCUS_CONTRACT_COMMITMENT_BENEFIT_CATEGORY_AVAILABILITY: _ClassVar[FocusContractCommitmentBenefitCategory]
    FOCUS_CONTRACT_COMMITMENT_BENEFIT_CATEGORY_OTHER: _ClassVar[FocusContractCommitmentBenefitCategory]

class FocusContractCommitmentFulfillmentInterval(int, metaclass=_enum_type_wrapper.EnumTypeWrapper):
    __slots__ = ()
    FOCUS_CONTRACT_COMMITMENT_FULFILLMENT_INTERVAL_UNSPECIFIED: _ClassVar[FocusContractCommitmentFulfillmentInterval]
    FOCUS_CONTRACT_COMMITMENT_FULFILLMENT_INTERVAL_HOURLY: _ClassVar[FocusContractCommitmentFulfillmentInterval]
    FOCUS_CONTRACT_COMMITMENT_FULFILLMENT_INTERVAL_DAILY: _ClassVar[FocusContractCommitmentFulfillmentInterval]
    FOCUS_CONTRACT_COMMITMENT_FULFILLMENT_INTERVAL_WEEKLY: _ClassVar[FocusContractCommitmentFulfillmentInterval]
    FOCUS_CONTRACT_COMMITMENT_FULFILLMENT_INTERVAL_MONTHLY: _ClassVar[FocusContractCommitmentFulfillmentInterval]
    FOCUS_CONTRACT_COMMITMENT_FULFILLMENT_INTERVAL_QUARTERLY: _ClassVar[FocusContractCommitmentFulfillmentInterval]
    FOCUS_CONTRACT_COMMITMENT_FULFILLMENT_INTERVAL_SEMI_ANNUAL: _ClassVar[FocusContractCommitmentFulfillmentInterval]
    FOCUS_CONTRACT_COMMITMENT_FULFILLMENT_INTERVAL_ANNUAL: _ClassVar[FocusContractCommitmentFulfillmentInterval]
    FOCUS_CONTRACT_COMMITMENT_FULFILLMENT_INTERVAL_FULL_PERIOD: _ClassVar[FocusContractCommitmentFulfillmentInterval]
    FOCUS_CONTRACT_COMMITMENT_FULFILLMENT_INTERVAL_TRANSACTIONAL: _ClassVar[FocusContractCommitmentFulfillmentInterval]
    FOCUS_CONTRACT_COMMITMENT_FULFILLMENT_INTERVAL_CUSTOM: _ClassVar[FocusContractCommitmentFulfillmentInterval]

class FocusContractCommitmentLifecycleStatus(int, metaclass=_enum_type_wrapper.EnumTypeWrapper):
    __slots__ = ()
    FOCUS_CONTRACT_COMMITMENT_LIFECYCLE_STATUS_UNSPECIFIED: _ClassVar[FocusContractCommitmentLifecycleStatus]
    FOCUS_CONTRACT_COMMITMENT_LIFECYCLE_STATUS_PROPOSED: _ClassVar[FocusContractCommitmentLifecycleStatus]
    FOCUS_CONTRACT_COMMITMENT_LIFECYCLE_STATUS_PENDING: _ClassVar[FocusContractCommitmentLifecycleStatus]
    FOCUS_CONTRACT_COMMITMENT_LIFECYCLE_STATUS_ACTIVE: _ClassVar[FocusContractCommitmentLifecycleStatus]
    FOCUS_CONTRACT_COMMITMENT_LIFECYCLE_STATUS_EXHAUSTED: _ClassVar[FocusContractCommitmentLifecycleStatus]
    FOCUS_CONTRACT_COMMITMENT_LIFECYCLE_STATUS_EXPIRED: _ClassVar[FocusContractCommitmentLifecycleStatus]
    FOCUS_CONTRACT_COMMITMENT_LIFECYCLE_STATUS_CANCELED: _ClassVar[FocusContractCommitmentLifecycleStatus]
    FOCUS_CONTRACT_COMMITMENT_LIFECYCLE_STATUS_SUPERSEDED: _ClassVar[FocusContractCommitmentLifecycleStatus]

class FocusContractCommitmentModel(int, metaclass=_enum_type_wrapper.EnumTypeWrapper):
    __slots__ = ()
    FOCUS_CONTRACT_COMMITMENT_MODEL_UNSPECIFIED: _ClassVar[FocusContractCommitmentModel]
    FOCUS_CONTRACT_COMMITMENT_MODEL_CONTINUOUS: _ClassVar[FocusContractCommitmentModel]
    FOCUS_CONTRACT_COMMITMENT_MODEL_DISCONTINUOUS: _ClassVar[FocusContractCommitmentModel]

class FocusContractCommitmentOfferCategory(int, metaclass=_enum_type_wrapper.EnumTypeWrapper):
    __slots__ = ()
    FOCUS_CONTRACT_COMMITMENT_OFFER_CATEGORY_UNSPECIFIED: _ClassVar[FocusContractCommitmentOfferCategory]
    FOCUS_CONTRACT_COMMITMENT_OFFER_CATEGORY_PUBLIC: _ClassVar[FocusContractCommitmentOfferCategory]
    FOCUS_CONTRACT_COMMITMENT_OFFER_CATEGORY_NEGOTIATED: _ClassVar[FocusContractCommitmentOfferCategory]

class FocusContractCommitmentPaymentInterval(int, metaclass=_enum_type_wrapper.EnumTypeWrapper):
    __slots__ = ()
    FOCUS_CONTRACT_COMMITMENT_PAYMENT_INTERVAL_UNSPECIFIED: _ClassVar[FocusContractCommitmentPaymentInterval]
    FOCUS_CONTRACT_COMMITMENT_PAYMENT_INTERVAL_ONE_TIME: _ClassVar[FocusContractCommitmentPaymentInterval]
    FOCUS_CONTRACT_COMMITMENT_PAYMENT_INTERVAL_MONTHLY: _ClassVar[FocusContractCommitmentPaymentInterval]
    FOCUS_CONTRACT_COMMITMENT_PAYMENT_INTERVAL_QUARTERLY: _ClassVar[FocusContractCommitmentPaymentInterval]
    FOCUS_CONTRACT_COMMITMENT_PAYMENT_INTERVAL_SEMI_ANNUAL: _ClassVar[FocusContractCommitmentPaymentInterval]
    FOCUS_CONTRACT_COMMITMENT_PAYMENT_INTERVAL_ANNUAL: _ClassVar[FocusContractCommitmentPaymentInterval]
    FOCUS_CONTRACT_COMMITMENT_PAYMENT_INTERVAL_CUSTOM: _ClassVar[FocusContractCommitmentPaymentInterval]

class FocusContractCommitmentPaymentModel(int, metaclass=_enum_type_wrapper.EnumTypeWrapper):
    __slots__ = ()
    FOCUS_CONTRACT_COMMITMENT_PAYMENT_MODEL_UNSPECIFIED: _ClassVar[FocusContractCommitmentPaymentModel]
    FOCUS_CONTRACT_COMMITMENT_PAYMENT_MODEL_NO_UPFRONT: _ClassVar[FocusContractCommitmentPaymentModel]
    FOCUS_CONTRACT_COMMITMENT_PAYMENT_MODEL_PARTIAL_UPFRONT: _ClassVar[FocusContractCommitmentPaymentModel]
    FOCUS_CONTRACT_COMMITMENT_PAYMENT_MODEL_ALL_UPFRONT: _ClassVar[FocusContractCommitmentPaymentModel]

class FocusBillingPeriodStatus(int, metaclass=_enum_type_wrapper.EnumTypeWrapper):
    __slots__ = ()
    FOCUS_BILLING_PERIOD_STATUS_UNSPECIFIED: _ClassVar[FocusBillingPeriodStatus]
    FOCUS_BILLING_PERIOD_STATUS_OPEN: _ClassVar[FocusBillingPeriodStatus]
    FOCUS_BILLING_PERIOD_STATUS_CLOSED: _ClassVar[FocusBillingPeriodStatus]

class FocusInvoiceIssueStatus(int, metaclass=_enum_type_wrapper.EnumTypeWrapper):
    __slots__ = ()
    FOCUS_INVOICE_ISSUE_STATUS_UNSPECIFIED: _ClassVar[FocusInvoiceIssueStatus]
    FOCUS_INVOICE_ISSUE_STATUS_OPEN: _ClassVar[FocusInvoiceIssueStatus]
    FOCUS_INVOICE_ISSUE_STATUS_ISSUED: _ClassVar[FocusInvoiceIssueStatus]
    FOCUS_INVOICE_ISSUE_STATUS_VOIDED: _ClassVar[FocusInvoiceIssueStatus]
FOCUS_CONTRACT_COMMITMENT_CATEGORY_UNSPECIFIED: FocusContractCommitmentCategory
FOCUS_CONTRACT_COMMITMENT_CATEGORY_SPEND: FocusContractCommitmentCategory
FOCUS_CONTRACT_COMMITMENT_CATEGORY_USAGE: FocusContractCommitmentCategory
FOCUS_CONTRACT_COMMITMENT_BENEFIT_CATEGORY_UNSPECIFIED: FocusContractCommitmentBenefitCategory
FOCUS_CONTRACT_COMMITMENT_BENEFIT_CATEGORY_DISCOUNT: FocusContractCommitmentBenefitCategory
FOCUS_CONTRACT_COMMITMENT_BENEFIT_CATEGORY_ENTITLEMENT: FocusContractCommitmentBenefitCategory
FOCUS_CONTRACT_COMMITMENT_BENEFIT_CATEGORY_AVAILABILITY: FocusContractCommitmentBenefitCategory
FOCUS_CONTRACT_COMMITMENT_BENEFIT_CATEGORY_OTHER: FocusContractCommitmentBenefitCategory
FOCUS_CONTRACT_COMMITMENT_FULFILLMENT_INTERVAL_UNSPECIFIED: FocusContractCommitmentFulfillmentInterval
FOCUS_CONTRACT_COMMITMENT_FULFILLMENT_INTERVAL_HOURLY: FocusContractCommitmentFulfillmentInterval
FOCUS_CONTRACT_COMMITMENT_FULFILLMENT_INTERVAL_DAILY: FocusContractCommitmentFulfillmentInterval
FOCUS_CONTRACT_COMMITMENT_FULFILLMENT_INTERVAL_WEEKLY: FocusContractCommitmentFulfillmentInterval
FOCUS_CONTRACT_COMMITMENT_FULFILLMENT_INTERVAL_MONTHLY: FocusContractCommitmentFulfillmentInterval
FOCUS_CONTRACT_COMMITMENT_FULFILLMENT_INTERVAL_QUARTERLY: FocusContractCommitmentFulfillmentInterval
FOCUS_CONTRACT_COMMITMENT_FULFILLMENT_INTERVAL_SEMI_ANNUAL: FocusContractCommitmentFulfillmentInterval
FOCUS_CONTRACT_COMMITMENT_FULFILLMENT_INTERVAL_ANNUAL: FocusContractCommitmentFulfillmentInterval
FOCUS_CONTRACT_COMMITMENT_FULFILLMENT_INTERVAL_FULL_PERIOD: FocusContractCommitmentFulfillmentInterval
FOCUS_CONTRACT_COMMITMENT_FULFILLMENT_INTERVAL_TRANSACTIONAL: FocusContractCommitmentFulfillmentInterval
FOCUS_CONTRACT_COMMITMENT_FULFILLMENT_INTERVAL_CUSTOM: FocusContractCommitmentFulfillmentInterval
FOCUS_CONTRACT_COMMITMENT_LIFECYCLE_STATUS_UNSPECIFIED: FocusContractCommitmentLifecycleStatus
FOCUS_CONTRACT_COMMITMENT_LIFECYCLE_STATUS_PROPOSED: FocusContractCommitmentLifecycleStatus
FOCUS_CONTRACT_COMMITMENT_LIFECYCLE_STATUS_PENDING: FocusContractCommitmentLifecycleStatus
FOCUS_CONTRACT_COMMITMENT_LIFECYCLE_STATUS_ACTIVE: FocusContractCommitmentLifecycleStatus
FOCUS_CONTRACT_COMMITMENT_LIFECYCLE_STATUS_EXHAUSTED: FocusContractCommitmentLifecycleStatus
FOCUS_CONTRACT_COMMITMENT_LIFECYCLE_STATUS_EXPIRED: FocusContractCommitmentLifecycleStatus
FOCUS_CONTRACT_COMMITMENT_LIFECYCLE_STATUS_CANCELED: FocusContractCommitmentLifecycleStatus
FOCUS_CONTRACT_COMMITMENT_LIFECYCLE_STATUS_SUPERSEDED: FocusContractCommitmentLifecycleStatus
FOCUS_CONTRACT_COMMITMENT_MODEL_UNSPECIFIED: FocusContractCommitmentModel
FOCUS_CONTRACT_COMMITMENT_MODEL_CONTINUOUS: FocusContractCommitmentModel
FOCUS_CONTRACT_COMMITMENT_MODEL_DISCONTINUOUS: FocusContractCommitmentModel
FOCUS_CONTRACT_COMMITMENT_OFFER_CATEGORY_UNSPECIFIED: FocusContractCommitmentOfferCategory
FOCUS_CONTRACT_COMMITMENT_OFFER_CATEGORY_PUBLIC: FocusContractCommitmentOfferCategory
FOCUS_CONTRACT_COMMITMENT_OFFER_CATEGORY_NEGOTIATED: FocusContractCommitmentOfferCategory
FOCUS_CONTRACT_COMMITMENT_PAYMENT_INTERVAL_UNSPECIFIED: FocusContractCommitmentPaymentInterval
FOCUS_CONTRACT_COMMITMENT_PAYMENT_INTERVAL_ONE_TIME: FocusContractCommitmentPaymentInterval
FOCUS_CONTRACT_COMMITMENT_PAYMENT_INTERVAL_MONTHLY: FocusContractCommitmentPaymentInterval
FOCUS_CONTRACT_COMMITMENT_PAYMENT_INTERVAL_QUARTERLY: FocusContractCommitmentPaymentInterval
FOCUS_CONTRACT_COMMITMENT_PAYMENT_INTERVAL_SEMI_ANNUAL: FocusContractCommitmentPaymentInterval
FOCUS_CONTRACT_COMMITMENT_PAYMENT_INTERVAL_ANNUAL: FocusContractCommitmentPaymentInterval
FOCUS_CONTRACT_COMMITMENT_PAYMENT_INTERVAL_CUSTOM: FocusContractCommitmentPaymentInterval
FOCUS_CONTRACT_COMMITMENT_PAYMENT_MODEL_UNSPECIFIED: FocusContractCommitmentPaymentModel
FOCUS_CONTRACT_COMMITMENT_PAYMENT_MODEL_NO_UPFRONT: FocusContractCommitmentPaymentModel
FOCUS_CONTRACT_COMMITMENT_PAYMENT_MODEL_PARTIAL_UPFRONT: FocusContractCommitmentPaymentModel
FOCUS_CONTRACT_COMMITMENT_PAYMENT_MODEL_ALL_UPFRONT: FocusContractCommitmentPaymentModel
FOCUS_BILLING_PERIOD_STATUS_UNSPECIFIED: FocusBillingPeriodStatus
FOCUS_BILLING_PERIOD_STATUS_OPEN: FocusBillingPeriodStatus
FOCUS_BILLING_PERIOD_STATUS_CLOSED: FocusBillingPeriodStatus
FOCUS_INVOICE_ISSUE_STATUS_UNSPECIFIED: FocusInvoiceIssueStatus
FOCUS_INVOICE_ISSUE_STATUS_OPEN: FocusInvoiceIssueStatus
FOCUS_INVOICE_ISSUE_STATUS_ISSUED: FocusInvoiceIssueStatus
FOCUS_INVOICE_ISSUE_STATUS_VOIDED: FocusInvoiceIssueStatus

class FocusCostRecord(_message.Message):
    __slots__ = ("provider_name", "billing_account_id", "billing_account_name", "sub_account_id", "sub_account_name", "billing_account_type", "sub_account_type", "billing_period_start", "billing_period_end", "billing_currency", "charge_period_start", "charge_period_end", "charge_category", "charge_class", "charge_description", "charge_frequency", "pricing_category", "pricing_quantity", "pricing_unit", "list_unit_price", "pricing_currency", "pricing_currency_contracted_unit_price", "pricing_currency_effective_cost", "pricing_currency_list_unit_price", "service_category", "service_name", "service_subcategory", "publisher", "resource_id", "resource_name", "resource_type", "sku_id", "sku_price_id", "sku_meter", "sku_price_details", "region_id", "region_name", "availability_zone", "billed_cost", "list_cost", "effective_cost", "contracted_cost", "contracted_unit_price", "consumed_quantity", "consumed_unit", "commitment_discount_category", "commitment_discount_id", "commitment_discount_name", "commitment_discount_quantity", "commitment_discount_status", "commitment_discount_type", "commitment_discount_unit", "capacity_reservation_id", "capacity_reservation_status", "invoice_id", "invoice_issuer", "tags", "extended_columns", "service_provider_name", "host_provider_name", "allocated_method_id", "allocated_method_details", "allocated_resource_id", "allocated_resource_name", "allocated_tags", "contract_applied", "invoice_detail_id", "commitment_program_eligibility_details", "allocated_service_name", "principal_id", "credential_id", "requester_details")
    class TagsEntry(_message.Message):
        __slots__ = ("key", "value")
        KEY_FIELD_NUMBER: _ClassVar[int]
        VALUE_FIELD_NUMBER: _ClassVar[int]
        key: str
        value: str
        def __init__(self, key: _Optional[str] = ..., value: _Optional[str] = ...) -> None: ...
    class ExtendedColumnsEntry(_message.Message):
        __slots__ = ("key", "value")
        KEY_FIELD_NUMBER: _ClassVar[int]
        VALUE_FIELD_NUMBER: _ClassVar[int]
        key: str
        value: str
        def __init__(self, key: _Optional[str] = ..., value: _Optional[str] = ...) -> None: ...
    class AllocatedTagsEntry(_message.Message):
        __slots__ = ("key", "value")
        KEY_FIELD_NUMBER: _ClassVar[int]
        VALUE_FIELD_NUMBER: _ClassVar[int]
        key: str
        value: str
        def __init__(self, key: _Optional[str] = ..., value: _Optional[str] = ...) -> None: ...
    PROVIDER_NAME_FIELD_NUMBER: _ClassVar[int]
    BILLING_ACCOUNT_ID_FIELD_NUMBER: _ClassVar[int]
    BILLING_ACCOUNT_NAME_FIELD_NUMBER: _ClassVar[int]
    SUB_ACCOUNT_ID_FIELD_NUMBER: _ClassVar[int]
    SUB_ACCOUNT_NAME_FIELD_NUMBER: _ClassVar[int]
    BILLING_ACCOUNT_TYPE_FIELD_NUMBER: _ClassVar[int]
    SUB_ACCOUNT_TYPE_FIELD_NUMBER: _ClassVar[int]
    BILLING_PERIOD_START_FIELD_NUMBER: _ClassVar[int]
    BILLING_PERIOD_END_FIELD_NUMBER: _ClassVar[int]
    BILLING_CURRENCY_FIELD_NUMBER: _ClassVar[int]
    CHARGE_PERIOD_START_FIELD_NUMBER: _ClassVar[int]
    CHARGE_PERIOD_END_FIELD_NUMBER: _ClassVar[int]
    CHARGE_CATEGORY_FIELD_NUMBER: _ClassVar[int]
    CHARGE_CLASS_FIELD_NUMBER: _ClassVar[int]
    CHARGE_DESCRIPTION_FIELD_NUMBER: _ClassVar[int]
    CHARGE_FREQUENCY_FIELD_NUMBER: _ClassVar[int]
    PRICING_CATEGORY_FIELD_NUMBER: _ClassVar[int]
    PRICING_QUANTITY_FIELD_NUMBER: _ClassVar[int]
    PRICING_UNIT_FIELD_NUMBER: _ClassVar[int]
    LIST_UNIT_PRICE_FIELD_NUMBER: _ClassVar[int]
    PRICING_CURRENCY_FIELD_NUMBER: _ClassVar[int]
    PRICING_CURRENCY_CONTRACTED_UNIT_PRICE_FIELD_NUMBER: _ClassVar[int]
    PRICING_CURRENCY_EFFECTIVE_COST_FIELD_NUMBER: _ClassVar[int]
    PRICING_CURRENCY_LIST_UNIT_PRICE_FIELD_NUMBER: _ClassVar[int]
    SERVICE_CATEGORY_FIELD_NUMBER: _ClassVar[int]
    SERVICE_NAME_FIELD_NUMBER: _ClassVar[int]
    SERVICE_SUBCATEGORY_FIELD_NUMBER: _ClassVar[int]
    PUBLISHER_FIELD_NUMBER: _ClassVar[int]
    RESOURCE_ID_FIELD_NUMBER: _ClassVar[int]
    RESOURCE_NAME_FIELD_NUMBER: _ClassVar[int]
    RESOURCE_TYPE_FIELD_NUMBER: _ClassVar[int]
    SKU_ID_FIELD_NUMBER: _ClassVar[int]
    SKU_PRICE_ID_FIELD_NUMBER: _ClassVar[int]
    SKU_METER_FIELD_NUMBER: _ClassVar[int]
    SKU_PRICE_DETAILS_FIELD_NUMBER: _ClassVar[int]
    REGION_ID_FIELD_NUMBER: _ClassVar[int]
    REGION_NAME_FIELD_NUMBER: _ClassVar[int]
    AVAILABILITY_ZONE_FIELD_NUMBER: _ClassVar[int]
    BILLED_COST_FIELD_NUMBER: _ClassVar[int]
    LIST_COST_FIELD_NUMBER: _ClassVar[int]
    EFFECTIVE_COST_FIELD_NUMBER: _ClassVar[int]
    CONTRACTED_COST_FIELD_NUMBER: _ClassVar[int]
    CONTRACTED_UNIT_PRICE_FIELD_NUMBER: _ClassVar[int]
    CONSUMED_QUANTITY_FIELD_NUMBER: _ClassVar[int]
    CONSUMED_UNIT_FIELD_NUMBER: _ClassVar[int]
    COMMITMENT_DISCOUNT_CATEGORY_FIELD_NUMBER: _ClassVar[int]
    COMMITMENT_DISCOUNT_ID_FIELD_NUMBER: _ClassVar[int]
    COMMITMENT_DISCOUNT_NAME_FIELD_NUMBER: _ClassVar[int]
    COMMITMENT_DISCOUNT_QUANTITY_FIELD_NUMBER: _ClassVar[int]
    COMMITMENT_DISCOUNT_STATUS_FIELD_NUMBER: _ClassVar[int]
    COMMITMENT_DISCOUNT_TYPE_FIELD_NUMBER: _ClassVar[int]
    COMMITMENT_DISCOUNT_UNIT_FIELD_NUMBER: _ClassVar[int]
    CAPACITY_RESERVATION_ID_FIELD_NUMBER: _ClassVar[int]
    CAPACITY_RESERVATION_STATUS_FIELD_NUMBER: _ClassVar[int]
    INVOICE_ID_FIELD_NUMBER: _ClassVar[int]
    INVOICE_ISSUER_FIELD_NUMBER: _ClassVar[int]
    TAGS_FIELD_NUMBER: _ClassVar[int]
    EXTENDED_COLUMNS_FIELD_NUMBER: _ClassVar[int]
    SERVICE_PROVIDER_NAME_FIELD_NUMBER: _ClassVar[int]
    HOST_PROVIDER_NAME_FIELD_NUMBER: _ClassVar[int]
    ALLOCATED_METHOD_ID_FIELD_NUMBER: _ClassVar[int]
    ALLOCATED_METHOD_DETAILS_FIELD_NUMBER: _ClassVar[int]
    ALLOCATED_RESOURCE_ID_FIELD_NUMBER: _ClassVar[int]
    ALLOCATED_RESOURCE_NAME_FIELD_NUMBER: _ClassVar[int]
    ALLOCATED_TAGS_FIELD_NUMBER: _ClassVar[int]
    CONTRACT_APPLIED_FIELD_NUMBER: _ClassVar[int]
    INVOICE_DETAIL_ID_FIELD_NUMBER: _ClassVar[int]
    COMMITMENT_PROGRAM_ELIGIBILITY_DETAILS_FIELD_NUMBER: _ClassVar[int]
    ALLOCATED_SERVICE_NAME_FIELD_NUMBER: _ClassVar[int]
    PRINCIPAL_ID_FIELD_NUMBER: _ClassVar[int]
    CREDENTIAL_ID_FIELD_NUMBER: _ClassVar[int]
    REQUESTER_DETAILS_FIELD_NUMBER: _ClassVar[int]
    provider_name: str
    billing_account_id: str
    billing_account_name: str
    sub_account_id: str
    sub_account_name: str
    billing_account_type: str
    sub_account_type: str
    billing_period_start: _timestamp_pb2.Timestamp
    billing_period_end: _timestamp_pb2.Timestamp
    billing_currency: str
    charge_period_start: _timestamp_pb2.Timestamp
    charge_period_end: _timestamp_pb2.Timestamp
    charge_category: _enums_pb2.FocusChargeCategory
    charge_class: _enums_pb2.FocusChargeClass
    charge_description: str
    charge_frequency: _enums_pb2.FocusChargeFrequency
    pricing_category: _enums_pb2.FocusPricingCategory
    pricing_quantity: float
    pricing_unit: str
    list_unit_price: float
    pricing_currency: str
    pricing_currency_contracted_unit_price: float
    pricing_currency_effective_cost: float
    pricing_currency_list_unit_price: float
    service_category: _enums_pb2.FocusServiceCategory
    service_name: str
    service_subcategory: str
    publisher: str
    resource_id: str
    resource_name: str
    resource_type: str
    sku_id: str
    sku_price_id: str
    sku_meter: str
    sku_price_details: str
    region_id: str
    region_name: str
    availability_zone: str
    billed_cost: float
    list_cost: float
    effective_cost: float
    contracted_cost: float
    contracted_unit_price: float
    consumed_quantity: float
    consumed_unit: str
    commitment_discount_category: _enums_pb2.FocusCommitmentDiscountCategory
    commitment_discount_id: str
    commitment_discount_name: str
    commitment_discount_quantity: float
    commitment_discount_status: _enums_pb2.FocusCommitmentDiscountStatus
    commitment_discount_type: str
    commitment_discount_unit: str
    capacity_reservation_id: str
    capacity_reservation_status: _enums_pb2.FocusCapacityReservationStatus
    invoice_id: str
    invoice_issuer: str
    tags: _containers.ScalarMap[str, str]
    extended_columns: _containers.ScalarMap[str, str]
    service_provider_name: str
    host_provider_name: str
    allocated_method_id: str
    allocated_method_details: str
    allocated_resource_id: str
    allocated_resource_name: str
    allocated_tags: _containers.ScalarMap[str, str]
    contract_applied: str
    invoice_detail_id: str
    commitment_program_eligibility_details: str
    allocated_service_name: str
    principal_id: str
    credential_id: str
    requester_details: str
    def __init__(self, provider_name: _Optional[str] = ..., billing_account_id: _Optional[str] = ..., billing_account_name: _Optional[str] = ..., sub_account_id: _Optional[str] = ..., sub_account_name: _Optional[str] = ..., billing_account_type: _Optional[str] = ..., sub_account_type: _Optional[str] = ..., billing_period_start: _Optional[_Union[datetime.datetime, _timestamp_pb2.Timestamp, _Mapping]] = ..., billing_period_end: _Optional[_Union[datetime.datetime, _timestamp_pb2.Timestamp, _Mapping]] = ..., billing_currency: _Optional[str] = ..., charge_period_start: _Optional[_Union[datetime.datetime, _timestamp_pb2.Timestamp, _Mapping]] = ..., charge_period_end: _Optional[_Union[datetime.datetime, _timestamp_pb2.Timestamp, _Mapping]] = ..., charge_category: _Optional[_Union[_enums_pb2.FocusChargeCategory, str]] = ..., charge_class: _Optional[_Union[_enums_pb2.FocusChargeClass, str]] = ..., charge_description: _Optional[str] = ..., charge_frequency: _Optional[_Union[_enums_pb2.FocusChargeFrequency, str]] = ..., pricing_category: _Optional[_Union[_enums_pb2.FocusPricingCategory, str]] = ..., pricing_quantity: _Optional[float] = ..., pricing_unit: _Optional[str] = ..., list_unit_price: _Optional[float] = ..., pricing_currency: _Optional[str] = ..., pricing_currency_contracted_unit_price: _Optional[float] = ..., pricing_currency_effective_cost: _Optional[float] = ..., pricing_currency_list_unit_price: _Optional[float] = ..., service_category: _Optional[_Union[_enums_pb2.FocusServiceCategory, str]] = ..., service_name: _Optional[str] = ..., service_subcategory: _Optional[str] = ..., publisher: _Optional[str] = ..., resource_id: _Optional[str] = ..., resource_name: _Optional[str] = ..., resource_type: _Optional[str] = ..., sku_id: _Optional[str] = ..., sku_price_id: _Optional[str] = ..., sku_meter: _Optional[str] = ..., sku_price_details: _Optional[str] = ..., region_id: _Optional[str] = ..., region_name: _Optional[str] = ..., availability_zone: _Optional[str] = ..., billed_cost: _Optional[float] = ..., list_cost: _Optional[float] = ..., effective_cost: _Optional[float] = ..., contracted_cost: _Optional[float] = ..., contracted_unit_price: _Optional[float] = ..., consumed_quantity: _Optional[float] = ..., consumed_unit: _Optional[str] = ..., commitment_discount_category: _Optional[_Union[_enums_pb2.FocusCommitmentDiscountCategory, str]] = ..., commitment_discount_id: _Optional[str] = ..., commitment_discount_name: _Optional[str] = ..., commitment_discount_quantity: _Optional[float] = ..., commitment_discount_status: _Optional[_Union[_enums_pb2.FocusCommitmentDiscountStatus, str]] = ..., commitment_discount_type: _Optional[str] = ..., commitment_discount_unit: _Optional[str] = ..., capacity_reservation_id: _Optional[str] = ..., capacity_reservation_status: _Optional[_Union[_enums_pb2.FocusCapacityReservationStatus, str]] = ..., invoice_id: _Optional[str] = ..., invoice_issuer: _Optional[str] = ..., tags: _Optional[_Mapping[str, str]] = ..., extended_columns: _Optional[_Mapping[str, str]] = ..., service_provider_name: _Optional[str] = ..., host_provider_name: _Optional[str] = ..., allocated_method_id: _Optional[str] = ..., allocated_method_details: _Optional[str] = ..., allocated_resource_id: _Optional[str] = ..., allocated_resource_name: _Optional[str] = ..., allocated_tags: _Optional[_Mapping[str, str]] = ..., contract_applied: _Optional[str] = ..., invoice_detail_id: _Optional[str] = ..., commitment_program_eligibility_details: _Optional[str] = ..., allocated_service_name: _Optional[str] = ..., principal_id: _Optional[str] = ..., credential_id: _Optional[str] = ..., requester_details: _Optional[str] = ...) -> None: ...

class ContractCommitment(_message.Message):
    __slots__ = ("contract_commitment_id", "contract_id", "contract_commitment_category", "contract_commitment_type", "contract_commitment_period_start", "contract_commitment_period_end", "contract_period_start", "contract_period_end", "contract_commitment_cost", "contract_commitment_quantity", "contract_commitment_unit", "billing_currency", "contract_commitment_applicability", "contract_commitment_benefit_category", "contract_commitment_created", "contract_commitment_discount_percentage", "contract_commitment_duration_type", "contract_commitment_fulfillment_interval", "contract_commitment_last_updated", "contract_commitment_lifecycle_status", "contract_commitment_model", "contract_commitment_offer_category", "contract_commitment_payment_interval", "contract_commitment_payment_model", "contract_commitment_payment_upfront_percentage", "invoice_issuer_name", "pricing_currency", "pricing_currency_contract_commitment_cost", "service_provider_name", "contract_commitment_description")
    CONTRACT_COMMITMENT_ID_FIELD_NUMBER: _ClassVar[int]
    CONTRACT_ID_FIELD_NUMBER: _ClassVar[int]
    CONTRACT_COMMITMENT_CATEGORY_FIELD_NUMBER: _ClassVar[int]
    CONTRACT_COMMITMENT_TYPE_FIELD_NUMBER: _ClassVar[int]
    CONTRACT_COMMITMENT_PERIOD_START_FIELD_NUMBER: _ClassVar[int]
    CONTRACT_COMMITMENT_PERIOD_END_FIELD_NUMBER: _ClassVar[int]
    CONTRACT_PERIOD_START_FIELD_NUMBER: _ClassVar[int]
    CONTRACT_PERIOD_END_FIELD_NUMBER: _ClassVar[int]
    CONTRACT_COMMITMENT_COST_FIELD_NUMBER: _ClassVar[int]
    CONTRACT_COMMITMENT_QUANTITY_FIELD_NUMBER: _ClassVar[int]
    CONTRACT_COMMITMENT_UNIT_FIELD_NUMBER: _ClassVar[int]
    BILLING_CURRENCY_FIELD_NUMBER: _ClassVar[int]
    CONTRACT_COMMITMENT_APPLICABILITY_FIELD_NUMBER: _ClassVar[int]
    CONTRACT_COMMITMENT_BENEFIT_CATEGORY_FIELD_NUMBER: _ClassVar[int]
    CONTRACT_COMMITMENT_CREATED_FIELD_NUMBER: _ClassVar[int]
    CONTRACT_COMMITMENT_DISCOUNT_PERCENTAGE_FIELD_NUMBER: _ClassVar[int]
    CONTRACT_COMMITMENT_DURATION_TYPE_FIELD_NUMBER: _ClassVar[int]
    CONTRACT_COMMITMENT_FULFILLMENT_INTERVAL_FIELD_NUMBER: _ClassVar[int]
    CONTRACT_COMMITMENT_LAST_UPDATED_FIELD_NUMBER: _ClassVar[int]
    CONTRACT_COMMITMENT_LIFECYCLE_STATUS_FIELD_NUMBER: _ClassVar[int]
    CONTRACT_COMMITMENT_MODEL_FIELD_NUMBER: _ClassVar[int]
    CONTRACT_COMMITMENT_OFFER_CATEGORY_FIELD_NUMBER: _ClassVar[int]
    CONTRACT_COMMITMENT_PAYMENT_INTERVAL_FIELD_NUMBER: _ClassVar[int]
    CONTRACT_COMMITMENT_PAYMENT_MODEL_FIELD_NUMBER: _ClassVar[int]
    CONTRACT_COMMITMENT_PAYMENT_UPFRONT_PERCENTAGE_FIELD_NUMBER: _ClassVar[int]
    INVOICE_ISSUER_NAME_FIELD_NUMBER: _ClassVar[int]
    PRICING_CURRENCY_FIELD_NUMBER: _ClassVar[int]
    PRICING_CURRENCY_CONTRACT_COMMITMENT_COST_FIELD_NUMBER: _ClassVar[int]
    SERVICE_PROVIDER_NAME_FIELD_NUMBER: _ClassVar[int]
    CONTRACT_COMMITMENT_DESCRIPTION_FIELD_NUMBER: _ClassVar[int]
    contract_commitment_id: str
    contract_id: str
    contract_commitment_category: FocusContractCommitmentCategory
    contract_commitment_type: str
    contract_commitment_period_start: _timestamp_pb2.Timestamp
    contract_commitment_period_end: _timestamp_pb2.Timestamp
    contract_period_start: _timestamp_pb2.Timestamp
    contract_period_end: _timestamp_pb2.Timestamp
    contract_commitment_cost: float
    contract_commitment_quantity: float
    contract_commitment_unit: str
    billing_currency: str
    contract_commitment_applicability: str
    contract_commitment_benefit_category: FocusContractCommitmentBenefitCategory
    contract_commitment_created: _timestamp_pb2.Timestamp
    contract_commitment_discount_percentage: float
    contract_commitment_duration_type: str
    contract_commitment_fulfillment_interval: FocusContractCommitmentFulfillmentInterval
    contract_commitment_last_updated: _timestamp_pb2.Timestamp
    contract_commitment_lifecycle_status: FocusContractCommitmentLifecycleStatus
    contract_commitment_model: FocusContractCommitmentModel
    contract_commitment_offer_category: FocusContractCommitmentOfferCategory
    contract_commitment_payment_interval: FocusContractCommitmentPaymentInterval
    contract_commitment_payment_model: FocusContractCommitmentPaymentModel
    contract_commitment_payment_upfront_percentage: float
    invoice_issuer_name: str
    pricing_currency: str
    pricing_currency_contract_commitment_cost: float
    service_provider_name: str
    contract_commitment_description: str
    def __init__(self, contract_commitment_id: _Optional[str] = ..., contract_id: _Optional[str] = ..., contract_commitment_category: _Optional[_Union[FocusContractCommitmentCategory, str]] = ..., contract_commitment_type: _Optional[str] = ..., contract_commitment_period_start: _Optional[_Union[datetime.datetime, _timestamp_pb2.Timestamp, _Mapping]] = ..., contract_commitment_period_end: _Optional[_Union[datetime.datetime, _timestamp_pb2.Timestamp, _Mapping]] = ..., contract_period_start: _Optional[_Union[datetime.datetime, _timestamp_pb2.Timestamp, _Mapping]] = ..., contract_period_end: _Optional[_Union[datetime.datetime, _timestamp_pb2.Timestamp, _Mapping]] = ..., contract_commitment_cost: _Optional[float] = ..., contract_commitment_quantity: _Optional[float] = ..., contract_commitment_unit: _Optional[str] = ..., billing_currency: _Optional[str] = ..., contract_commitment_applicability: _Optional[str] = ..., contract_commitment_benefit_category: _Optional[_Union[FocusContractCommitmentBenefitCategory, str]] = ..., contract_commitment_created: _Optional[_Union[datetime.datetime, _timestamp_pb2.Timestamp, _Mapping]] = ..., contract_commitment_discount_percentage: _Optional[float] = ..., contract_commitment_duration_type: _Optional[str] = ..., contract_commitment_fulfillment_interval: _Optional[_Union[FocusContractCommitmentFulfillmentInterval, str]] = ..., contract_commitment_last_updated: _Optional[_Union[datetime.datetime, _timestamp_pb2.Timestamp, _Mapping]] = ..., contract_commitment_lifecycle_status: _Optional[_Union[FocusContractCommitmentLifecycleStatus, str]] = ..., contract_commitment_model: _Optional[_Union[FocusContractCommitmentModel, str]] = ..., contract_commitment_offer_category: _Optional[_Union[FocusContractCommitmentOfferCategory, str]] = ..., contract_commitment_payment_interval: _Optional[_Union[FocusContractCommitmentPaymentInterval, str]] = ..., contract_commitment_payment_model: _Optional[_Union[FocusContractCommitmentPaymentModel, str]] = ..., contract_commitment_payment_upfront_percentage: _Optional[float] = ..., invoice_issuer_name: _Optional[str] = ..., pricing_currency: _Optional[str] = ..., pricing_currency_contract_commitment_cost: _Optional[float] = ..., service_provider_name: _Optional[str] = ..., contract_commitment_description: _Optional[str] = ...) -> None: ...

class BillingPeriod(_message.Message):
    __slots__ = ("billing_period_start", "billing_period_end", "billing_period_status", "invoice_issuer_name", "billing_period_created", "billing_period_last_updated")
    BILLING_PERIOD_START_FIELD_NUMBER: _ClassVar[int]
    BILLING_PERIOD_END_FIELD_NUMBER: _ClassVar[int]
    BILLING_PERIOD_STATUS_FIELD_NUMBER: _ClassVar[int]
    INVOICE_ISSUER_NAME_FIELD_NUMBER: _ClassVar[int]
    BILLING_PERIOD_CREATED_FIELD_NUMBER: _ClassVar[int]
    BILLING_PERIOD_LAST_UPDATED_FIELD_NUMBER: _ClassVar[int]
    billing_period_start: _timestamp_pb2.Timestamp
    billing_period_end: _timestamp_pb2.Timestamp
    billing_period_status: FocusBillingPeriodStatus
    invoice_issuer_name: str
    billing_period_created: _timestamp_pb2.Timestamp
    billing_period_last_updated: _timestamp_pb2.Timestamp
    def __init__(self, billing_period_start: _Optional[_Union[datetime.datetime, _timestamp_pb2.Timestamp, _Mapping]] = ..., billing_period_end: _Optional[_Union[datetime.datetime, _timestamp_pb2.Timestamp, _Mapping]] = ..., billing_period_status: _Optional[_Union[FocusBillingPeriodStatus, str]] = ..., invoice_issuer_name: _Optional[str] = ..., billing_period_created: _Optional[_Union[datetime.datetime, _timestamp_pb2.Timestamp, _Mapping]] = ..., billing_period_last_updated: _Optional[_Union[datetime.datetime, _timestamp_pb2.Timestamp, _Mapping]] = ...) -> None: ...

class InvoiceDetail(_message.Message):
    __slots__ = ("invoice_detail_id", "invoice_id", "invoice_issuer_name", "billing_account_id", "billing_period_start", "billing_period_end", "billed_cost", "billing_currency", "charge_category", "invoice_issue_status", "invoice_issue_date", "invoice_detail_created", "invoice_detail_last_updated", "invoice_detail_description", "invoice_detail_grain", "payment_currency", "payment_currency_billed_cost", "payment_currency_invoice_detail_id", "payment_due_date", "payment_terms", "purchase_order_number", "reference_invoice_id", "extended_columns")
    class InvoiceDetailGrainEntry(_message.Message):
        __slots__ = ("key", "value")
        KEY_FIELD_NUMBER: _ClassVar[int]
        VALUE_FIELD_NUMBER: _ClassVar[int]
        key: str
        value: str
        def __init__(self, key: _Optional[str] = ..., value: _Optional[str] = ...) -> None: ...
    class ExtendedColumnsEntry(_message.Message):
        __slots__ = ("key", "value")
        KEY_FIELD_NUMBER: _ClassVar[int]
        VALUE_FIELD_NUMBER: _ClassVar[int]
        key: str
        value: str
        def __init__(self, key: _Optional[str] = ..., value: _Optional[str] = ...) -> None: ...
    INVOICE_DETAIL_ID_FIELD_NUMBER: _ClassVar[int]
    INVOICE_ID_FIELD_NUMBER: _ClassVar[int]
    INVOICE_ISSUER_NAME_FIELD_NUMBER: _ClassVar[int]
    BILLING_ACCOUNT_ID_FIELD_NUMBER: _ClassVar[int]
    BILLING_PERIOD_START_FIELD_NUMBER: _ClassVar[int]
    BILLING_PERIOD_END_FIELD_NUMBER: _ClassVar[int]
    BILLED_COST_FIELD_NUMBER: _ClassVar[int]
    BILLING_CURRENCY_FIELD_NUMBER: _ClassVar[int]
    CHARGE_CATEGORY_FIELD_NUMBER: _ClassVar[int]
    INVOICE_ISSUE_STATUS_FIELD_NUMBER: _ClassVar[int]
    INVOICE_ISSUE_DATE_FIELD_NUMBER: _ClassVar[int]
    INVOICE_DETAIL_CREATED_FIELD_NUMBER: _ClassVar[int]
    INVOICE_DETAIL_LAST_UPDATED_FIELD_NUMBER: _ClassVar[int]
    INVOICE_DETAIL_DESCRIPTION_FIELD_NUMBER: _ClassVar[int]
    INVOICE_DETAIL_GRAIN_FIELD_NUMBER: _ClassVar[int]
    PAYMENT_CURRENCY_FIELD_NUMBER: _ClassVar[int]
    PAYMENT_CURRENCY_BILLED_COST_FIELD_NUMBER: _ClassVar[int]
    PAYMENT_CURRENCY_INVOICE_DETAIL_ID_FIELD_NUMBER: _ClassVar[int]
    PAYMENT_DUE_DATE_FIELD_NUMBER: _ClassVar[int]
    PAYMENT_TERMS_FIELD_NUMBER: _ClassVar[int]
    PURCHASE_ORDER_NUMBER_FIELD_NUMBER: _ClassVar[int]
    REFERENCE_INVOICE_ID_FIELD_NUMBER: _ClassVar[int]
    EXTENDED_COLUMNS_FIELD_NUMBER: _ClassVar[int]
    invoice_detail_id: str
    invoice_id: str
    invoice_issuer_name: str
    billing_account_id: str
    billing_period_start: _timestamp_pb2.Timestamp
    billing_period_end: _timestamp_pb2.Timestamp
    billed_cost: float
    billing_currency: str
    charge_category: _enums_pb2.FocusChargeCategory
    invoice_issue_status: FocusInvoiceIssueStatus
    invoice_issue_date: _timestamp_pb2.Timestamp
    invoice_detail_created: _timestamp_pb2.Timestamp
    invoice_detail_last_updated: _timestamp_pb2.Timestamp
    invoice_detail_description: str
    invoice_detail_grain: _containers.ScalarMap[str, str]
    payment_currency: str
    payment_currency_billed_cost: float
    payment_currency_invoice_detail_id: str
    payment_due_date: _timestamp_pb2.Timestamp
    payment_terms: str
    purchase_order_number: str
    reference_invoice_id: str
    extended_columns: _containers.ScalarMap[str, str]
    def __init__(self, invoice_detail_id: _Optional[str] = ..., invoice_id: _Optional[str] = ..., invoice_issuer_name: _Optional[str] = ..., billing_account_id: _Optional[str] = ..., billing_period_start: _Optional[_Union[datetime.datetime, _timestamp_pb2.Timestamp, _Mapping]] = ..., billing_period_end: _Optional[_Union[datetime.datetime, _timestamp_pb2.Timestamp, _Mapping]] = ..., billed_cost: _Optional[float] = ..., billing_currency: _Optional[str] = ..., charge_category: _Optional[_Union[_enums_pb2.FocusChargeCategory, str]] = ..., invoice_issue_status: _Optional[_Union[FocusInvoiceIssueStatus, str]] = ..., invoice_issue_date: _Optional[_Union[datetime.datetime, _timestamp_pb2.Timestamp, _Mapping]] = ..., invoice_detail_created: _Optional[_Union[datetime.datetime, _timestamp_pb2.Timestamp, _Mapping]] = ..., invoice_detail_last_updated: _Optional[_Union[datetime.datetime, _timestamp_pb2.Timestamp, _Mapping]] = ..., invoice_detail_description: _Optional[str] = ..., invoice_detail_grain: _Optional[_Mapping[str, str]] = ..., payment_currency: _Optional[str] = ..., payment_currency_billed_cost: _Optional[float] = ..., payment_currency_invoice_detail_id: _Optional[str] = ..., payment_due_date: _Optional[_Union[datetime.datetime, _timestamp_pb2.Timestamp, _Mapping]] = ..., payment_terms: _Optional[str] = ..., purchase_order_number: _Optional[str] = ..., reference_invoice_id: _Optional[str] = ..., extended_columns: _Optional[_Mapping[str, str]] = ...) -> None: ...
