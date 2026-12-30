import datetime

from finfocus.v1 import carbon_pb2 as _carbon_pb2
from google.protobuf import any_pb2 as _any_pb2
from google.protobuf import duration_pb2 as _duration_pb2
from google.protobuf import timestamp_pb2 as _timestamp_pb2
from google.protobuf import struct_pb2 as _struct_pb2
from finfocus.v1 import focus_pb2 as _focus_pb2
from finfocus.v1 import budget_pb2 as _budget_pb2
from finfocus.v1 import enums_pb2 as _enums_pb2
from finfocus.v1 import registry_pb2 as _registry_pb2
from finfocus.v1 import options_pb2 as _options_pb2
from google.protobuf.internal import containers as _containers
from google.protobuf.internal import enum_type_wrapper as _enum_type_wrapper
from google.protobuf import descriptor as _descriptor
from google.protobuf import message as _message
from collections.abc import Iterable as _Iterable, Mapping as _Mapping
from typing import ClassVar as _ClassVar, Optional as _Optional, Union as _Union

DESCRIPTOR: _descriptor.FileDescriptor

class MetricKind(int, metaclass=_enum_type_wrapper.EnumTypeWrapper):
    __slots__ = ()
    METRIC_KIND_UNSPECIFIED: _ClassVar[MetricKind]
    METRIC_KIND_CARBON_FOOTPRINT: _ClassVar[MetricKind]
    METRIC_KIND_ENERGY_CONSUMPTION: _ClassVar[MetricKind]
    METRIC_KIND_WATER_USAGE: _ClassVar[MetricKind]

class FallbackHint(int, metaclass=_enum_type_wrapper.EnumTypeWrapper):
    __slots__ = ()
    FALLBACK_HINT_UNSPECIFIED: _ClassVar[FallbackHint]
    FALLBACK_HINT_NONE: _ClassVar[FallbackHint]
    FALLBACK_HINT_RECOMMENDED: _ClassVar[FallbackHint]
    FALLBACK_HINT_REQUIRED: _ClassVar[FallbackHint]

class CostProvenance(int, metaclass=_enum_type_wrapper.EnumTypeWrapper):
    __slots__ = ()
    COST_PROVENANCE_UNSPECIFIED: _ClassVar[CostProvenance]
    COST_PROVENANCE_BILLED: _ClassVar[CostProvenance]
    COST_PROVENANCE_ESTIMATED: _ClassVar[CostProvenance]

class ErrorCategory(int, metaclass=_enum_type_wrapper.EnumTypeWrapper):
    __slots__ = ()
    ERROR_CATEGORY_UNSPECIFIED: _ClassVar[ErrorCategory]
    ERROR_CATEGORY_TRANSIENT: _ClassVar[ErrorCategory]
    ERROR_CATEGORY_PERMANENT: _ClassVar[ErrorCategory]
    ERROR_CATEGORY_CONFIGURATION: _ClassVar[ErrorCategory]

class ErrorCode(int, metaclass=_enum_type_wrapper.EnumTypeWrapper):
    __slots__ = ()
    ERROR_CODE_UNSPECIFIED: _ClassVar[ErrorCode]
    ERROR_CODE_NETWORK_TIMEOUT: _ClassVar[ErrorCode]
    ERROR_CODE_SERVICE_UNAVAILABLE: _ClassVar[ErrorCode]
    ERROR_CODE_RATE_LIMITED: _ClassVar[ErrorCode]
    ERROR_CODE_TEMPORARY_FAILURE: _ClassVar[ErrorCode]
    ERROR_CODE_CIRCUIT_OPEN: _ClassVar[ErrorCode]
    ERROR_CODE_INVALID_RESOURCE: _ClassVar[ErrorCode]
    ERROR_CODE_RESOURCE_NOT_FOUND: _ClassVar[ErrorCode]
    ERROR_CODE_INVALID_TIME_RANGE: _ClassVar[ErrorCode]
    ERROR_CODE_UNSUPPORTED_REGION: _ClassVar[ErrorCode]
    ERROR_CODE_PERMISSION_DENIED: _ClassVar[ErrorCode]
    ERROR_CODE_DATA_CORRUPTION: _ClassVar[ErrorCode]
    ERROR_CODE_INVALID_CREDENTIALS: _ClassVar[ErrorCode]
    ERROR_CODE_MISSING_API_KEY: _ClassVar[ErrorCode]
    ERROR_CODE_INVALID_ENDPOINT: _ClassVar[ErrorCode]
    ERROR_CODE_INVALID_PROVIDER: _ClassVar[ErrorCode]
    ERROR_CODE_PLUGIN_NOT_CONFIGURED: _ClassVar[ErrorCode]

class MetricType(int, metaclass=_enum_type_wrapper.EnumTypeWrapper):
    __slots__ = ()
    METRIC_TYPE_UNSPECIFIED: _ClassVar[MetricType]
    METRIC_TYPE_COUNTER: _ClassVar[MetricType]
    METRIC_TYPE_GAUGE: _ClassVar[MetricType]
    METRIC_TYPE_HISTOGRAM: _ClassVar[MetricType]
    METRIC_TYPE_SUMMARY: _ClassVar[MetricType]

class SLIStatus(int, metaclass=_enum_type_wrapper.EnumTypeWrapper):
    __slots__ = ()
    SLI_STATUS_UNSPECIFIED: _ClassVar[SLIStatus]
    SLI_STATUS_MEETING_TARGET: _ClassVar[SLIStatus]
    SLI_STATUS_WARNING: _ClassVar[SLIStatus]
    SLI_STATUS_CRITICAL: _ClassVar[SLIStatus]

class RecommendationCategory(int, metaclass=_enum_type_wrapper.EnumTypeWrapper):
    __slots__ = ()
    RECOMMENDATION_CATEGORY_UNSPECIFIED: _ClassVar[RecommendationCategory]
    RECOMMENDATION_CATEGORY_COST: _ClassVar[RecommendationCategory]
    RECOMMENDATION_CATEGORY_PERFORMANCE: _ClassVar[RecommendationCategory]
    RECOMMENDATION_CATEGORY_SECURITY: _ClassVar[RecommendationCategory]
    RECOMMENDATION_CATEGORY_RELIABILITY: _ClassVar[RecommendationCategory]
    RECOMMENDATION_CATEGORY_ANOMALY: _ClassVar[RecommendationCategory]
    RECOMMENDATION_CATEGORY_SUSTAINABILITY: _ClassVar[RecommendationCategory]

class RecommendationActionType(int, metaclass=_enum_type_wrapper.EnumTypeWrapper):
    __slots__ = ()
    RECOMMENDATION_ACTION_TYPE_UNSPECIFIED: _ClassVar[RecommendationActionType]
    RECOMMENDATION_ACTION_TYPE_RIGHTSIZE: _ClassVar[RecommendationActionType]
    RECOMMENDATION_ACTION_TYPE_TERMINATE: _ClassVar[RecommendationActionType]
    RECOMMENDATION_ACTION_TYPE_PURCHASE_COMMITMENT: _ClassVar[RecommendationActionType]
    RECOMMENDATION_ACTION_TYPE_ADJUST_REQUESTS: _ClassVar[RecommendationActionType]
    RECOMMENDATION_ACTION_TYPE_MODIFY: _ClassVar[RecommendationActionType]
    RECOMMENDATION_ACTION_TYPE_DELETE_UNUSED: _ClassVar[RecommendationActionType]
    RECOMMENDATION_ACTION_TYPE_MIGRATE: _ClassVar[RecommendationActionType]
    RECOMMENDATION_ACTION_TYPE_CONSOLIDATE: _ClassVar[RecommendationActionType]
    RECOMMENDATION_ACTION_TYPE_SCHEDULE: _ClassVar[RecommendationActionType]
    RECOMMENDATION_ACTION_TYPE_REFACTOR: _ClassVar[RecommendationActionType]
    RECOMMENDATION_ACTION_TYPE_OTHER: _ClassVar[RecommendationActionType]
    RECOMMENDATION_ACTION_TYPE_INVESTIGATE: _ClassVar[RecommendationActionType]

class RecommendationPriority(int, metaclass=_enum_type_wrapper.EnumTypeWrapper):
    __slots__ = ()
    RECOMMENDATION_PRIORITY_UNSPECIFIED: _ClassVar[RecommendationPriority]
    RECOMMENDATION_PRIORITY_LOW: _ClassVar[RecommendationPriority]
    RECOMMENDATION_PRIORITY_MEDIUM: _ClassVar[RecommendationPriority]
    RECOMMENDATION_PRIORITY_HIGH: _ClassVar[RecommendationPriority]
    RECOMMENDATION_PRIORITY_CRITICAL: _ClassVar[RecommendationPriority]

class RecommendationSortBy(int, metaclass=_enum_type_wrapper.EnumTypeWrapper):
    __slots__ = ()
    RECOMMENDATION_SORT_BY_UNSPECIFIED: _ClassVar[RecommendationSortBy]
    RECOMMENDATION_SORT_BY_ESTIMATED_SAVINGS: _ClassVar[RecommendationSortBy]
    RECOMMENDATION_SORT_BY_PRIORITY: _ClassVar[RecommendationSortBy]
    RECOMMENDATION_SORT_BY_CREATED_AT: _ClassVar[RecommendationSortBy]
    RECOMMENDATION_SORT_BY_CONFIDENCE: _ClassVar[RecommendationSortBy]

class SortOrder(int, metaclass=_enum_type_wrapper.EnumTypeWrapper):
    __slots__ = ()
    SORT_ORDER_UNSPECIFIED: _ClassVar[SortOrder]
    SORT_ORDER_ASC: _ClassVar[SortOrder]
    SORT_ORDER_DESC: _ClassVar[SortOrder]

class DismissalReason(int, metaclass=_enum_type_wrapper.EnumTypeWrapper):
    __slots__ = ()
    DISMISSAL_REASON_UNSPECIFIED: _ClassVar[DismissalReason]
    DISMISSAL_REASON_NOT_APPLICABLE: _ClassVar[DismissalReason]
    DISMISSAL_REASON_ALREADY_IMPLEMENTED: _ClassVar[DismissalReason]
    DISMISSAL_REASON_BUSINESS_CONSTRAINT: _ClassVar[DismissalReason]
    DISMISSAL_REASON_TECHNICAL_CONSTRAINT: _ClassVar[DismissalReason]
    DISMISSAL_REASON_DEFERRED: _ClassVar[DismissalReason]
    DISMISSAL_REASON_INACCURATE: _ClassVar[DismissalReason]
    DISMISSAL_REASON_OTHER: _ClassVar[DismissalReason]

class PluginSettingType(int, metaclass=_enum_type_wrapper.EnumTypeWrapper):
    __slots__ = ()
    PLUGIN_SETTING_TYPE_UNSPECIFIED: _ClassVar[PluginSettingType]
    PLUGIN_SETTING_TYPE_STRING: _ClassVar[PluginSettingType]
    PLUGIN_SETTING_TYPE_INT: _ClassVar[PluginSettingType]
    PLUGIN_SETTING_TYPE_BOOL: _ClassVar[PluginSettingType]
    PLUGIN_SETTING_TYPE_ENUM: _ClassVar[PluginSettingType]
    PLUGIN_SETTING_TYPE_URL: _ClassVar[PluginSettingType]
    PLUGIN_SETTING_TYPE_DURATION: _ClassVar[PluginSettingType]
METRIC_KIND_UNSPECIFIED: MetricKind
METRIC_KIND_CARBON_FOOTPRINT: MetricKind
METRIC_KIND_ENERGY_CONSUMPTION: MetricKind
METRIC_KIND_WATER_USAGE: MetricKind
FALLBACK_HINT_UNSPECIFIED: FallbackHint
FALLBACK_HINT_NONE: FallbackHint
FALLBACK_HINT_RECOMMENDED: FallbackHint
FALLBACK_HINT_REQUIRED: FallbackHint
COST_PROVENANCE_UNSPECIFIED: CostProvenance
COST_PROVENANCE_BILLED: CostProvenance
COST_PROVENANCE_ESTIMATED: CostProvenance
ERROR_CATEGORY_UNSPECIFIED: ErrorCategory
ERROR_CATEGORY_TRANSIENT: ErrorCategory
ERROR_CATEGORY_PERMANENT: ErrorCategory
ERROR_CATEGORY_CONFIGURATION: ErrorCategory
ERROR_CODE_UNSPECIFIED: ErrorCode
ERROR_CODE_NETWORK_TIMEOUT: ErrorCode
ERROR_CODE_SERVICE_UNAVAILABLE: ErrorCode
ERROR_CODE_RATE_LIMITED: ErrorCode
ERROR_CODE_TEMPORARY_FAILURE: ErrorCode
ERROR_CODE_CIRCUIT_OPEN: ErrorCode
ERROR_CODE_INVALID_RESOURCE: ErrorCode
ERROR_CODE_RESOURCE_NOT_FOUND: ErrorCode
ERROR_CODE_INVALID_TIME_RANGE: ErrorCode
ERROR_CODE_UNSUPPORTED_REGION: ErrorCode
ERROR_CODE_PERMISSION_DENIED: ErrorCode
ERROR_CODE_DATA_CORRUPTION: ErrorCode
ERROR_CODE_INVALID_CREDENTIALS: ErrorCode
ERROR_CODE_MISSING_API_KEY: ErrorCode
ERROR_CODE_INVALID_ENDPOINT: ErrorCode
ERROR_CODE_INVALID_PROVIDER: ErrorCode
ERROR_CODE_PLUGIN_NOT_CONFIGURED: ErrorCode
METRIC_TYPE_UNSPECIFIED: MetricType
METRIC_TYPE_COUNTER: MetricType
METRIC_TYPE_GAUGE: MetricType
METRIC_TYPE_HISTOGRAM: MetricType
METRIC_TYPE_SUMMARY: MetricType
SLI_STATUS_UNSPECIFIED: SLIStatus
SLI_STATUS_MEETING_TARGET: SLIStatus
SLI_STATUS_WARNING: SLIStatus
SLI_STATUS_CRITICAL: SLIStatus
RECOMMENDATION_CATEGORY_UNSPECIFIED: RecommendationCategory
RECOMMENDATION_CATEGORY_COST: RecommendationCategory
RECOMMENDATION_CATEGORY_PERFORMANCE: RecommendationCategory
RECOMMENDATION_CATEGORY_SECURITY: RecommendationCategory
RECOMMENDATION_CATEGORY_RELIABILITY: RecommendationCategory
RECOMMENDATION_CATEGORY_ANOMALY: RecommendationCategory
RECOMMENDATION_CATEGORY_SUSTAINABILITY: RecommendationCategory
RECOMMENDATION_ACTION_TYPE_UNSPECIFIED: RecommendationActionType
RECOMMENDATION_ACTION_TYPE_RIGHTSIZE: RecommendationActionType
RECOMMENDATION_ACTION_TYPE_TERMINATE: RecommendationActionType
RECOMMENDATION_ACTION_TYPE_PURCHASE_COMMITMENT: RecommendationActionType
RECOMMENDATION_ACTION_TYPE_ADJUST_REQUESTS: RecommendationActionType
RECOMMENDATION_ACTION_TYPE_MODIFY: RecommendationActionType
RECOMMENDATION_ACTION_TYPE_DELETE_UNUSED: RecommendationActionType
RECOMMENDATION_ACTION_TYPE_MIGRATE: RecommendationActionType
RECOMMENDATION_ACTION_TYPE_CONSOLIDATE: RecommendationActionType
RECOMMENDATION_ACTION_TYPE_SCHEDULE: RecommendationActionType
RECOMMENDATION_ACTION_TYPE_REFACTOR: RecommendationActionType
RECOMMENDATION_ACTION_TYPE_OTHER: RecommendationActionType
RECOMMENDATION_ACTION_TYPE_INVESTIGATE: RecommendationActionType
RECOMMENDATION_PRIORITY_UNSPECIFIED: RecommendationPriority
RECOMMENDATION_PRIORITY_LOW: RecommendationPriority
RECOMMENDATION_PRIORITY_MEDIUM: RecommendationPriority
RECOMMENDATION_PRIORITY_HIGH: RecommendationPriority
RECOMMENDATION_PRIORITY_CRITICAL: RecommendationPriority
RECOMMENDATION_SORT_BY_UNSPECIFIED: RecommendationSortBy
RECOMMENDATION_SORT_BY_ESTIMATED_SAVINGS: RecommendationSortBy
RECOMMENDATION_SORT_BY_PRIORITY: RecommendationSortBy
RECOMMENDATION_SORT_BY_CREATED_AT: RecommendationSortBy
RECOMMENDATION_SORT_BY_CONFIDENCE: RecommendationSortBy
SORT_ORDER_UNSPECIFIED: SortOrder
SORT_ORDER_ASC: SortOrder
SORT_ORDER_DESC: SortOrder
DISMISSAL_REASON_UNSPECIFIED: DismissalReason
DISMISSAL_REASON_NOT_APPLICABLE: DismissalReason
DISMISSAL_REASON_ALREADY_IMPLEMENTED: DismissalReason
DISMISSAL_REASON_BUSINESS_CONSTRAINT: DismissalReason
DISMISSAL_REASON_TECHNICAL_CONSTRAINT: DismissalReason
DISMISSAL_REASON_DEFERRED: DismissalReason
DISMISSAL_REASON_INACCURATE: DismissalReason
DISMISSAL_REASON_OTHER: DismissalReason
PLUGIN_SETTING_TYPE_UNSPECIFIED: PluginSettingType
PLUGIN_SETTING_TYPE_STRING: PluginSettingType
PLUGIN_SETTING_TYPE_INT: PluginSettingType
PLUGIN_SETTING_TYPE_BOOL: PluginSettingType
PLUGIN_SETTING_TYPE_ENUM: PluginSettingType
PLUGIN_SETTING_TYPE_URL: PluginSettingType
PLUGIN_SETTING_TYPE_DURATION: PluginSettingType

class NameRequest(_message.Message):
    __slots__ = ()
    def __init__(self) -> None: ...

class NameResponse(_message.Message):
    __slots__ = ("name",)
    NAME_FIELD_NUMBER: _ClassVar[int]
    name: str
    def __init__(self, name: _Optional[str] = ...) -> None: ...

class ImpactMetric(_message.Message):
    __slots__ = ("kind", "value", "unit", "provenance")
    KIND_FIELD_NUMBER: _ClassVar[int]
    VALUE_FIELD_NUMBER: _ClassVar[int]
    UNIT_FIELD_NUMBER: _ClassVar[int]
    PROVENANCE_FIELD_NUMBER: _ClassVar[int]
    kind: MetricKind
    value: float
    unit: str
    provenance: CostProvenance
    def __init__(self, kind: _Optional[_Union[MetricKind, str]] = ..., value: _Optional[float] = ..., unit: _Optional[str] = ..., provenance: _Optional[_Union[CostProvenance, str]] = ...) -> None: ...

class SupportsRequest(_message.Message):
    __slots__ = ("resource", "capability")
    RESOURCE_FIELD_NUMBER: _ClassVar[int]
    CAPABILITY_FIELD_NUMBER: _ClassVar[int]
    resource: ResourceDescriptor
    capability: _enums_pb2.PluginCapability
    def __init__(self, resource: _Optional[_Union[ResourceDescriptor, _Mapping]] = ..., capability: _Optional[_Union[_enums_pb2.PluginCapability, str]] = ...) -> None: ...

class SupportsResponse(_message.Message):
    __slots__ = ("supported", "reason", "capabilities", "supported_metrics", "capabilities_enum")
    class CapabilitiesEntry(_message.Message):
        __slots__ = ("key", "value")
        KEY_FIELD_NUMBER: _ClassVar[int]
        VALUE_FIELD_NUMBER: _ClassVar[int]
        key: str
        value: bool
        def __init__(self, key: _Optional[str] = ..., value: _Optional[bool] = ...) -> None: ...
    SUPPORTED_FIELD_NUMBER: _ClassVar[int]
    REASON_FIELD_NUMBER: _ClassVar[int]
    CAPABILITIES_FIELD_NUMBER: _ClassVar[int]
    SUPPORTED_METRICS_FIELD_NUMBER: _ClassVar[int]
    CAPABILITIES_ENUM_FIELD_NUMBER: _ClassVar[int]
    supported: bool
    reason: str
    capabilities: _containers.ScalarMap[str, bool]
    supported_metrics: _containers.RepeatedScalarFieldContainer[MetricKind]
    capabilities_enum: _containers.RepeatedScalarFieldContainer[_enums_pb2.PluginCapability]
    def __init__(self, supported: _Optional[bool] = ..., reason: _Optional[str] = ..., capabilities: _Optional[_Mapping[str, bool]] = ..., supported_metrics: _Optional[_Iterable[_Union[MetricKind, str]]] = ..., capabilities_enum: _Optional[_Iterable[_Union[_enums_pb2.PluginCapability, str]]] = ...) -> None: ...

class GetActualCostRequest(_message.Message):
    __slots__ = ("resource_id", "start", "end", "tags", "arn", "dry_run", "page_size", "page_token", "billing_account_id", "resource")
    class TagsEntry(_message.Message):
        __slots__ = ("key", "value")
        KEY_FIELD_NUMBER: _ClassVar[int]
        VALUE_FIELD_NUMBER: _ClassVar[int]
        key: str
        value: str
        def __init__(self, key: _Optional[str] = ..., value: _Optional[str] = ...) -> None: ...
    RESOURCE_ID_FIELD_NUMBER: _ClassVar[int]
    START_FIELD_NUMBER: _ClassVar[int]
    END_FIELD_NUMBER: _ClassVar[int]
    TAGS_FIELD_NUMBER: _ClassVar[int]
    ARN_FIELD_NUMBER: _ClassVar[int]
    DRY_RUN_FIELD_NUMBER: _ClassVar[int]
    PAGE_SIZE_FIELD_NUMBER: _ClassVar[int]
    PAGE_TOKEN_FIELD_NUMBER: _ClassVar[int]
    BILLING_ACCOUNT_ID_FIELD_NUMBER: _ClassVar[int]
    RESOURCE_FIELD_NUMBER: _ClassVar[int]
    resource_id: str
    start: _timestamp_pb2.Timestamp
    end: _timestamp_pb2.Timestamp
    tags: _containers.ScalarMap[str, str]
    arn: str
    dry_run: bool
    page_size: int
    page_token: str
    billing_account_id: str
    resource: ResourceDescriptor
    def __init__(self, resource_id: _Optional[str] = ..., start: _Optional[_Union[datetime.datetime, _timestamp_pb2.Timestamp, _Mapping]] = ..., end: _Optional[_Union[datetime.datetime, _timestamp_pb2.Timestamp, _Mapping]] = ..., tags: _Optional[_Mapping[str, str]] = ..., arn: _Optional[str] = ..., dry_run: _Optional[bool] = ..., page_size: _Optional[int] = ..., page_token: _Optional[str] = ..., billing_account_id: _Optional[str] = ..., resource: _Optional[_Union[ResourceDescriptor, _Mapping]] = ...) -> None: ...

class GetActualCostResponse(_message.Message):
    __slots__ = ("results", "fallback_hint", "dry_run_result", "next_page_token", "total_count", "billed_coverage")
    RESULTS_FIELD_NUMBER: _ClassVar[int]
    FALLBACK_HINT_FIELD_NUMBER: _ClassVar[int]
    DRY_RUN_RESULT_FIELD_NUMBER: _ClassVar[int]
    NEXT_PAGE_TOKEN_FIELD_NUMBER: _ClassVar[int]
    TOTAL_COUNT_FIELD_NUMBER: _ClassVar[int]
    BILLED_COVERAGE_FIELD_NUMBER: _ClassVar[int]
    results: _containers.RepeatedCompositeFieldContainer[ActualCostResult]
    fallback_hint: FallbackHint
    dry_run_result: DryRunResponse
    next_page_token: str
    total_count: int
    billed_coverage: BilledCoverage
    def __init__(self, results: _Optional[_Iterable[_Union[ActualCostResult, _Mapping]]] = ..., fallback_hint: _Optional[_Union[FallbackHint, str]] = ..., dry_run_result: _Optional[_Union[DryRunResponse, _Mapping]] = ..., next_page_token: _Optional[str] = ..., total_count: _Optional[int] = ..., billed_coverage: _Optional[_Union[BilledCoverage, _Mapping]] = ...) -> None: ...

class BilledCoverage(_message.Message):
    __slots__ = ("start", "end", "settled_before", "source_retention")
    START_FIELD_NUMBER: _ClassVar[int]
    END_FIELD_NUMBER: _ClassVar[int]
    SETTLED_BEFORE_FIELD_NUMBER: _ClassVar[int]
    SOURCE_RETENTION_FIELD_NUMBER: _ClassVar[int]
    start: _timestamp_pb2.Timestamp
    end: _timestamp_pb2.Timestamp
    settled_before: _timestamp_pb2.Timestamp
    source_retention: _duration_pb2.Duration
    def __init__(self, start: _Optional[_Union[datetime.datetime, _timestamp_pb2.Timestamp, _Mapping]] = ..., end: _Optional[_Union[datetime.datetime, _timestamp_pb2.Timestamp, _Mapping]] = ..., settled_before: _Optional[_Union[datetime.datetime, _timestamp_pb2.Timestamp, _Mapping]] = ..., source_retention: _Optional[_Union[datetime.timedelta, _duration_pb2.Duration, _Mapping]] = ...) -> None: ...

class GetProjectedCostRequest(_message.Message):
    __slots__ = ("resource", "utilization_percentage", "growth_type", "growth_rate", "dry_run", "usage_profile")
    RESOURCE_FIELD_NUMBER: _ClassVar[int]
    UTILIZATION_PERCENTAGE_FIELD_NUMBER: _ClassVar[int]
    GROWTH_TYPE_FIELD_NUMBER: _ClassVar[int]
    GROWTH_RATE_FIELD_NUMBER: _ClassVar[int]
    DRY_RUN_FIELD_NUMBER: _ClassVar[int]
    USAGE_PROFILE_FIELD_NUMBER: _ClassVar[int]
    resource: ResourceDescriptor
    utilization_percentage: float
    growth_type: _enums_pb2.GrowthType
    growth_rate: float
    dry_run: bool
    usage_profile: _enums_pb2.UsageProfile
    def __init__(self, resource: _Optional[_Union[ResourceDescriptor, _Mapping]] = ..., utilization_percentage: _Optional[float] = ..., growth_type: _Optional[_Union[_enums_pb2.GrowthType, str]] = ..., growth_rate: _Optional[float] = ..., dry_run: _Optional[bool] = ..., usage_profile: _Optional[_Union[_enums_pb2.UsageProfile, str]] = ...) -> None: ...

class GetProjectedCostResponse(_message.Message):
    __slots__ = ("unit_price", "currency", "cost_per_month", "billing_detail", "impact_metrics", "growth_type", "dry_run_result", "pricing_category", "spot_interruption_risk_score", "prediction_interval_lower", "prediction_interval_upper", "confidence_level", "expires_at", "metadata", "cost_breakdown", "price_options", "region_prices", "on_demand_equivalent_monthly_cost", "support_lifecycle", "license_model", "license_included_monthly_cost", "bring_your_own_monthly_cost", "license_product", "license_edition", "license_publisher")
    class MetadataEntry(_message.Message):
        __slots__ = ("key", "value")
        KEY_FIELD_NUMBER: _ClassVar[int]
        VALUE_FIELD_NUMBER: _ClassVar[int]
        key: str
        value: str
        def __init__(self, key: _Optional[str] = ..., value: _Optional[str] = ...) -> None: ...
    class CostBreakdownEntry(_message.Message):
        __slots__ = ("key", "value")
        KEY_FIELD_NUMBER: _ClassVar[int]
        VALUE_FIELD_NUMBER: _ClassVar[int]
        key: str
        value: float
        def __init__(self, key: _Optional[str] = ..., value: _Optional[float] = ...) -> None: ...
    UNIT_PRICE_FIELD_NUMBER: _ClassVar[int]
    CURRENCY_FIELD_NUMBER: _ClassVar[int]
    COST_PER_MONTH_FIELD_NUMBER: _ClassVar[int]
    BILLING_DETAIL_FIELD_NUMBER: _ClassVar[int]
    IMPACT_METRICS_FIELD_NUMBER: _ClassVar[int]
    GROWTH_TYPE_FIELD_NUMBER: _ClassVar[int]
    DRY_RUN_RESULT_FIELD_NUMBER: _ClassVar[int]
    PRICING_CATEGORY_FIELD_NUMBER: _ClassVar[int]
    SPOT_INTERRUPTION_RISK_SCORE_FIELD_NUMBER: _ClassVar[int]
    PREDICTION_INTERVAL_LOWER_FIELD_NUMBER: _ClassVar[int]
    PREDICTION_INTERVAL_UPPER_FIELD_NUMBER: _ClassVar[int]
    CONFIDENCE_LEVEL_FIELD_NUMBER: _ClassVar[int]
    EXPIRES_AT_FIELD_NUMBER: _ClassVar[int]
    METADATA_FIELD_NUMBER: _ClassVar[int]
    COST_BREAKDOWN_FIELD_NUMBER: _ClassVar[int]
    PRICE_OPTIONS_FIELD_NUMBER: _ClassVar[int]
    REGION_PRICES_FIELD_NUMBER: _ClassVar[int]
    ON_DEMAND_EQUIVALENT_MONTHLY_COST_FIELD_NUMBER: _ClassVar[int]
    SUPPORT_LIFECYCLE_FIELD_NUMBER: _ClassVar[int]
    LICENSE_MODEL_FIELD_NUMBER: _ClassVar[int]
    LICENSE_INCLUDED_MONTHLY_COST_FIELD_NUMBER: _ClassVar[int]
    BRING_YOUR_OWN_MONTHLY_COST_FIELD_NUMBER: _ClassVar[int]
    LICENSE_PRODUCT_FIELD_NUMBER: _ClassVar[int]
    LICENSE_EDITION_FIELD_NUMBER: _ClassVar[int]
    LICENSE_PUBLISHER_FIELD_NUMBER: _ClassVar[int]
    unit_price: float
    currency: str
    cost_per_month: float
    billing_detail: str
    impact_metrics: _containers.RepeatedCompositeFieldContainer[ImpactMetric]
    growth_type: _enums_pb2.GrowthType
    dry_run_result: DryRunResponse
    pricing_category: _enums_pb2.FocusPricingCategory
    spot_interruption_risk_score: float
    prediction_interval_lower: float
    prediction_interval_upper: float
    confidence_level: float
    expires_at: _timestamp_pb2.Timestamp
    metadata: _containers.ScalarMap[str, str]
    cost_breakdown: _containers.ScalarMap[str, float]
    price_options: _containers.RepeatedCompositeFieldContainer[PriceOption]
    region_prices: _containers.RepeatedCompositeFieldContainer[RegionPrice]
    on_demand_equivalent_monthly_cost: float
    support_lifecycle: SupportLifecycle
    license_model: _enums_pb2.LicenseModel
    license_included_monthly_cost: float
    bring_your_own_monthly_cost: float
    license_product: str
    license_edition: str
    license_publisher: str
    def __init__(self, unit_price: _Optional[float] = ..., currency: _Optional[str] = ..., cost_per_month: _Optional[float] = ..., billing_detail: _Optional[str] = ..., impact_metrics: _Optional[_Iterable[_Union[ImpactMetric, _Mapping]]] = ..., growth_type: _Optional[_Union[_enums_pb2.GrowthType, str]] = ..., dry_run_result: _Optional[_Union[DryRunResponse, _Mapping]] = ..., pricing_category: _Optional[_Union[_enums_pb2.FocusPricingCategory, str]] = ..., spot_interruption_risk_score: _Optional[float] = ..., prediction_interval_lower: _Optional[float] = ..., prediction_interval_upper: _Optional[float] = ..., confidence_level: _Optional[float] = ..., expires_at: _Optional[_Union[datetime.datetime, _timestamp_pb2.Timestamp, _Mapping]] = ..., metadata: _Optional[_Mapping[str, str]] = ..., cost_breakdown: _Optional[_Mapping[str, float]] = ..., price_options: _Optional[_Iterable[_Union[PriceOption, _Mapping]]] = ..., region_prices: _Optional[_Iterable[_Union[RegionPrice, _Mapping]]] = ..., on_demand_equivalent_monthly_cost: _Optional[float] = ..., support_lifecycle: _Optional[_Union[SupportLifecycle, _Mapping]] = ..., license_model: _Optional[_Union[_enums_pb2.LicenseModel, str]] = ..., license_included_monthly_cost: _Optional[float] = ..., bring_your_own_monthly_cost: _Optional[float] = ..., license_product: _Optional[str] = ..., license_edition: _Optional[str] = ..., license_publisher: _Optional[str] = ...) -> None: ...

class PriceOption(_message.Message):
    __slots__ = ("category", "model", "term", "unit_price", "monthly_cost", "upfront_cost", "savings_fraction")
    CATEGORY_FIELD_NUMBER: _ClassVar[int]
    MODEL_FIELD_NUMBER: _ClassVar[int]
    TERM_FIELD_NUMBER: _ClassVar[int]
    UNIT_PRICE_FIELD_NUMBER: _ClassVar[int]
    MONTHLY_COST_FIELD_NUMBER: _ClassVar[int]
    UPFRONT_COST_FIELD_NUMBER: _ClassVar[int]
    SAVINGS_FRACTION_FIELD_NUMBER: _ClassVar[int]
    category: _enums_pb2.FocusPricingCategory
    model: str
    term: str
    unit_price: float
    monthly_cost: float
    upfront_cost: float
    savings_fraction: float
    def __init__(self, category: _Optional[_Union[_enums_pb2.FocusPricingCategory, str]] = ..., model: _Optional[str] = ..., term: _Optional[str] = ..., unit_price: _Optional[float] = ..., monthly_cost: _Optional[float] = ..., upfront_cost: _Optional[float] = ..., savings_fraction: _Optional[float] = ...) -> None: ...

class RegionPrice(_message.Message):
    __slots__ = ("region", "unit_price", "monthly_cost", "currency")
    REGION_FIELD_NUMBER: _ClassVar[int]
    UNIT_PRICE_FIELD_NUMBER: _ClassVar[int]
    MONTHLY_COST_FIELD_NUMBER: _ClassVar[int]
    CURRENCY_FIELD_NUMBER: _ClassVar[int]
    region: str
    unit_price: float
    monthly_cost: float
    currency: str
    def __init__(self, region: _Optional[str] = ..., unit_price: _Optional[float] = ..., monthly_cost: _Optional[float] = ..., currency: _Optional[str] = ...) -> None: ...

class GetPricingSpecRequest(_message.Message):
    __slots__ = ("resource",)
    RESOURCE_FIELD_NUMBER: _ClassVar[int]
    resource: ResourceDescriptor
    def __init__(self, resource: _Optional[_Union[ResourceDescriptor, _Mapping]] = ...) -> None: ...

class GetPricingSpecResponse(_message.Message):
    __slots__ = ("spec",)
    SPEC_FIELD_NUMBER: _ClassVar[int]
    spec: PricingSpec
    def __init__(self, spec: _Optional[_Union[PricingSpec, _Mapping]] = ...) -> None: ...

class LineageNode(_message.Message):
    __slots__ = ("type", "id", "name", "parent", "metadata")
    class MetadataEntry(_message.Message):
        __slots__ = ("key", "value")
        KEY_FIELD_NUMBER: _ClassVar[int]
        VALUE_FIELD_NUMBER: _ClassVar[int]
        key: str
        value: str
        def __init__(self, key: _Optional[str] = ..., value: _Optional[str] = ...) -> None: ...
    TYPE_FIELD_NUMBER: _ClassVar[int]
    ID_FIELD_NUMBER: _ClassVar[int]
    NAME_FIELD_NUMBER: _ClassVar[int]
    PARENT_FIELD_NUMBER: _ClassVar[int]
    METADATA_FIELD_NUMBER: _ClassVar[int]
    type: _enums_pb2.LineageNodeType
    id: str
    name: str
    parent: LineageNode
    metadata: _containers.ScalarMap[str, str]
    def __init__(self, type: _Optional[_Union[_enums_pb2.LineageNodeType, str]] = ..., id: _Optional[str] = ..., name: _Optional[str] = ..., parent: _Optional[_Union[LineageNode, _Mapping]] = ..., metadata: _Optional[_Mapping[str, str]] = ...) -> None: ...

class ResourceDescriptor(_message.Message):
    __slots__ = ("provider", "resource_type", "sku", "region", "tags", "utilization_percentage", "id", "arn", "growth_type", "growth_rate", "lineage", "attributes")
    class TagsEntry(_message.Message):
        __slots__ = ("key", "value")
        KEY_FIELD_NUMBER: _ClassVar[int]
        VALUE_FIELD_NUMBER: _ClassVar[int]
        key: str
        value: str
        def __init__(self, key: _Optional[str] = ..., value: _Optional[str] = ...) -> None: ...
    PROVIDER_FIELD_NUMBER: _ClassVar[int]
    RESOURCE_TYPE_FIELD_NUMBER: _ClassVar[int]
    SKU_FIELD_NUMBER: _ClassVar[int]
    REGION_FIELD_NUMBER: _ClassVar[int]
    TAGS_FIELD_NUMBER: _ClassVar[int]
    UTILIZATION_PERCENTAGE_FIELD_NUMBER: _ClassVar[int]
    ID_FIELD_NUMBER: _ClassVar[int]
    ARN_FIELD_NUMBER: _ClassVar[int]
    GROWTH_TYPE_FIELD_NUMBER: _ClassVar[int]
    GROWTH_RATE_FIELD_NUMBER: _ClassVar[int]
    LINEAGE_FIELD_NUMBER: _ClassVar[int]
    ATTRIBUTES_FIELD_NUMBER: _ClassVar[int]
    provider: str
    resource_type: str
    sku: str
    region: str
    tags: _containers.ScalarMap[str, str]
    utilization_percentage: float
    id: str
    arn: str
    growth_type: _enums_pb2.GrowthType
    growth_rate: float
    lineage: LineageNode
    attributes: _struct_pb2.Struct
    def __init__(self, provider: _Optional[str] = ..., resource_type: _Optional[str] = ..., sku: _Optional[str] = ..., region: _Optional[str] = ..., tags: _Optional[_Mapping[str, str]] = ..., utilization_percentage: _Optional[float] = ..., id: _Optional[str] = ..., arn: _Optional[str] = ..., growth_type: _Optional[_Union[_enums_pb2.GrowthType, str]] = ..., growth_rate: _Optional[float] = ..., lineage: _Optional[_Union[LineageNode, _Mapping]] = ..., attributes: _Optional[_Union[_struct_pb2.Struct, _Mapping]] = ...) -> None: ...

class ActualCostResult(_message.Message):
    __slots__ = ("timestamp", "cost", "usage_amount", "usage_unit", "source", "focus_record", "impact_metrics", "expires_at", "lineage", "provenance", "cost_not_reported", "split_charge")
    TIMESTAMP_FIELD_NUMBER: _ClassVar[int]
    COST_FIELD_NUMBER: _ClassVar[int]
    USAGE_AMOUNT_FIELD_NUMBER: _ClassVar[int]
    USAGE_UNIT_FIELD_NUMBER: _ClassVar[int]
    SOURCE_FIELD_NUMBER: _ClassVar[int]
    FOCUS_RECORD_FIELD_NUMBER: _ClassVar[int]
    IMPACT_METRICS_FIELD_NUMBER: _ClassVar[int]
    EXPIRES_AT_FIELD_NUMBER: _ClassVar[int]
    LINEAGE_FIELD_NUMBER: _ClassVar[int]
    PROVENANCE_FIELD_NUMBER: _ClassVar[int]
    COST_NOT_REPORTED_FIELD_NUMBER: _ClassVar[int]
    SPLIT_CHARGE_FIELD_NUMBER: _ClassVar[int]
    timestamp: _timestamp_pb2.Timestamp
    cost: float
    usage_amount: float
    usage_unit: str
    source: str
    focus_record: _focus_pb2.FocusCostRecord
    impact_metrics: _containers.RepeatedCompositeFieldContainer[ImpactMetric]
    expires_at: _timestamp_pb2.Timestamp
    lineage: LineageNode
    provenance: CostProvenance
    cost_not_reported: bool
    split_charge: SplitCharge
    def __init__(self, timestamp: _Optional[_Union[datetime.datetime, _timestamp_pb2.Timestamp, _Mapping]] = ..., cost: _Optional[float] = ..., usage_amount: _Optional[float] = ..., usage_unit: _Optional[str] = ..., source: _Optional[str] = ..., focus_record: _Optional[_Union[_focus_pb2.FocusCostRecord, _Mapping]] = ..., impact_metrics: _Optional[_Iterable[_Union[ImpactMetric, _Mapping]]] = ..., expires_at: _Optional[_Union[datetime.datetime, _timestamp_pb2.Timestamp, _Mapping]] = ..., lineage: _Optional[_Union[LineageNode, _Mapping]] = ..., provenance: _Optional[_Union[CostProvenance, str]] = ..., cost_not_reported: _Optional[bool] = ..., split_charge: _Optional[_Union[SplitCharge, _Mapping]] = ...) -> None: ...

class SplitCharge(_message.Message):
    __slots__ = ("charge_id", "charge_cost", "charge_start", "charge_end", "method")
    CHARGE_ID_FIELD_NUMBER: _ClassVar[int]
    CHARGE_COST_FIELD_NUMBER: _ClassVar[int]
    CHARGE_START_FIELD_NUMBER: _ClassVar[int]
    CHARGE_END_FIELD_NUMBER: _ClassVar[int]
    METHOD_FIELD_NUMBER: _ClassVar[int]
    charge_id: str
    charge_cost: float
    charge_start: _timestamp_pb2.Timestamp
    charge_end: _timestamp_pb2.Timestamp
    method: str
    def __init__(self, charge_id: _Optional[str] = ..., charge_cost: _Optional[float] = ..., charge_start: _Optional[_Union[datetime.datetime, _timestamp_pb2.Timestamp, _Mapping]] = ..., charge_end: _Optional[_Union[datetime.datetime, _timestamp_pb2.Timestamp, _Mapping]] = ..., method: _Optional[str] = ...) -> None: ...

class UsageMetricHint(_message.Message):
    __slots__ = ("metric", "unit")
    METRIC_FIELD_NUMBER: _ClassVar[int]
    UNIT_FIELD_NUMBER: _ClassVar[int]
    metric: str
    unit: str
    def __init__(self, metric: _Optional[str] = ..., unit: _Optional[str] = ...) -> None: ...

class PricingSpec(_message.Message):
    __slots__ = ("provider", "resource_type", "sku", "region", "billing_mode", "rate_per_unit", "currency", "description", "metric_hints", "plugin_metadata", "source", "unit", "assumptions", "pricing_tiers")
    class PluginMetadataEntry(_message.Message):
        __slots__ = ("key", "value")
        KEY_FIELD_NUMBER: _ClassVar[int]
        VALUE_FIELD_NUMBER: _ClassVar[int]
        key: str
        value: str
        def __init__(self, key: _Optional[str] = ..., value: _Optional[str] = ...) -> None: ...
    PROVIDER_FIELD_NUMBER: _ClassVar[int]
    RESOURCE_TYPE_FIELD_NUMBER: _ClassVar[int]
    SKU_FIELD_NUMBER: _ClassVar[int]
    REGION_FIELD_NUMBER: _ClassVar[int]
    BILLING_MODE_FIELD_NUMBER: _ClassVar[int]
    RATE_PER_UNIT_FIELD_NUMBER: _ClassVar[int]
    CURRENCY_FIELD_NUMBER: _ClassVar[int]
    DESCRIPTION_FIELD_NUMBER: _ClassVar[int]
    METRIC_HINTS_FIELD_NUMBER: _ClassVar[int]
    PLUGIN_METADATA_FIELD_NUMBER: _ClassVar[int]
    SOURCE_FIELD_NUMBER: _ClassVar[int]
    UNIT_FIELD_NUMBER: _ClassVar[int]
    ASSUMPTIONS_FIELD_NUMBER: _ClassVar[int]
    PRICING_TIERS_FIELD_NUMBER: _ClassVar[int]
    provider: str
    resource_type: str
    sku: str
    region: str
    billing_mode: str
    rate_per_unit: float
    currency: str
    description: str
    metric_hints: _containers.RepeatedCompositeFieldContainer[UsageMetricHint]
    plugin_metadata: _containers.ScalarMap[str, str]
    source: str
    unit: str
    assumptions: _containers.RepeatedScalarFieldContainer[str]
    pricing_tiers: _containers.RepeatedCompositeFieldContainer[PricingTier]
    def __init__(self, provider: _Optional[str] = ..., resource_type: _Optional[str] = ..., sku: _Optional[str] = ..., region: _Optional[str] = ..., billing_mode: _Optional[str] = ..., rate_per_unit: _Optional[float] = ..., currency: _Optional[str] = ..., description: _Optional[str] = ..., metric_hints: _Optional[_Iterable[_Union[UsageMetricHint, _Mapping]]] = ..., plugin_metadata: _Optional[_Mapping[str, str]] = ..., source: _Optional[str] = ..., unit: _Optional[str] = ..., assumptions: _Optional[_Iterable[str]] = ..., pricing_tiers: _Optional[_Iterable[_Union[PricingTier, _Mapping]]] = ...) -> None: ...

class PricingTier(_message.Message):
    __slots__ = ("min_quantity", "max_quantity", "rate_per_unit", "description")
    MIN_QUANTITY_FIELD_NUMBER: _ClassVar[int]
    MAX_QUANTITY_FIELD_NUMBER: _ClassVar[int]
    RATE_PER_UNIT_FIELD_NUMBER: _ClassVar[int]
    DESCRIPTION_FIELD_NUMBER: _ClassVar[int]
    min_quantity: float
    max_quantity: float
    rate_per_unit: float
    description: str
    def __init__(self, min_quantity: _Optional[float] = ..., max_quantity: _Optional[float] = ..., rate_per_unit: _Optional[float] = ..., description: _Optional[str] = ...) -> None: ...

class ErrorDetail(_message.Message):
    __slots__ = ("code", "category", "message", "details", "retry_after_seconds", "timestamp")
    class DetailsEntry(_message.Message):
        __slots__ = ("key", "value")
        KEY_FIELD_NUMBER: _ClassVar[int]
        VALUE_FIELD_NUMBER: _ClassVar[int]
        key: str
        value: str
        def __init__(self, key: _Optional[str] = ..., value: _Optional[str] = ...) -> None: ...
    CODE_FIELD_NUMBER: _ClassVar[int]
    CATEGORY_FIELD_NUMBER: _ClassVar[int]
    MESSAGE_FIELD_NUMBER: _ClassVar[int]
    DETAILS_FIELD_NUMBER: _ClassVar[int]
    RETRY_AFTER_SECONDS_FIELD_NUMBER: _ClassVar[int]
    TIMESTAMP_FIELD_NUMBER: _ClassVar[int]
    code: ErrorCode
    category: ErrorCategory
    message: str
    details: _containers.ScalarMap[str, str]
    retry_after_seconds: int
    timestamp: _timestamp_pb2.Timestamp
    def __init__(self, code: _Optional[_Union[ErrorCode, str]] = ..., category: _Optional[_Union[ErrorCategory, str]] = ..., message: _Optional[str] = ..., details: _Optional[_Mapping[str, str]] = ..., retry_after_seconds: _Optional[int] = ..., timestamp: _Optional[_Union[datetime.datetime, _timestamp_pb2.Timestamp, _Mapping]] = ...) -> None: ...

class HealthCheckRequest(_message.Message):
    __slots__ = ("service_name",)
    SERVICE_NAME_FIELD_NUMBER: _ClassVar[int]
    service_name: str
    def __init__(self, service_name: _Optional[str] = ...) -> None: ...

class HealthCheckResponse(_message.Message):
    __slots__ = ("status", "message", "last_check_time")
    class Status(int, metaclass=_enum_type_wrapper.EnumTypeWrapper):
        __slots__ = ()
        STATUS_UNSPECIFIED: _ClassVar[HealthCheckResponse.Status]
        STATUS_SERVING: _ClassVar[HealthCheckResponse.Status]
        STATUS_NOT_SERVING: _ClassVar[HealthCheckResponse.Status]
        STATUS_SERVICE_UNKNOWN: _ClassVar[HealthCheckResponse.Status]
    STATUS_UNSPECIFIED: HealthCheckResponse.Status
    STATUS_SERVING: HealthCheckResponse.Status
    STATUS_NOT_SERVING: HealthCheckResponse.Status
    STATUS_SERVICE_UNKNOWN: HealthCheckResponse.Status
    STATUS_FIELD_NUMBER: _ClassVar[int]
    MESSAGE_FIELD_NUMBER: _ClassVar[int]
    LAST_CHECK_TIME_FIELD_NUMBER: _ClassVar[int]
    status: HealthCheckResponse.Status
    message: str
    last_check_time: _timestamp_pb2.Timestamp
    def __init__(self, status: _Optional[_Union[HealthCheckResponse.Status, str]] = ..., message: _Optional[str] = ..., last_check_time: _Optional[_Union[datetime.datetime, _timestamp_pb2.Timestamp, _Mapping]] = ...) -> None: ...

class GetMetricsRequest(_message.Message):
    __slots__ = ("metric_names", "format")
    METRIC_NAMES_FIELD_NUMBER: _ClassVar[int]
    FORMAT_FIELD_NUMBER: _ClassVar[int]
    metric_names: _containers.RepeatedScalarFieldContainer[str]
    format: str
    def __init__(self, metric_names: _Optional[_Iterable[str]] = ..., format: _Optional[str] = ...) -> None: ...

class GetMetricsResponse(_message.Message):
    __slots__ = ("metrics", "timestamp", "format")
    METRICS_FIELD_NUMBER: _ClassVar[int]
    TIMESTAMP_FIELD_NUMBER: _ClassVar[int]
    FORMAT_FIELD_NUMBER: _ClassVar[int]
    metrics: _containers.RepeatedCompositeFieldContainer[Metric]
    timestamp: _timestamp_pb2.Timestamp
    format: str
    def __init__(self, metrics: _Optional[_Iterable[_Union[Metric, _Mapping]]] = ..., timestamp: _Optional[_Union[datetime.datetime, _timestamp_pb2.Timestamp, _Mapping]] = ..., format: _Optional[str] = ...) -> None: ...

class Metric(_message.Message):
    __slots__ = ("name", "help", "type", "samples")
    NAME_FIELD_NUMBER: _ClassVar[int]
    HELP_FIELD_NUMBER: _ClassVar[int]
    TYPE_FIELD_NUMBER: _ClassVar[int]
    SAMPLES_FIELD_NUMBER: _ClassVar[int]
    name: str
    help: str
    type: MetricType
    samples: _containers.RepeatedCompositeFieldContainer[MetricSample]
    def __init__(self, name: _Optional[str] = ..., help: _Optional[str] = ..., type: _Optional[_Union[MetricType, str]] = ..., samples: _Optional[_Iterable[_Union[MetricSample, _Mapping]]] = ...) -> None: ...

class MetricSample(_message.Message):
    __slots__ = ("labels", "value", "timestamp")
    class LabelsEntry(_message.Message):
        __slots__ = ("key", "value")
        KEY_FIELD_NUMBER: _ClassVar[int]
        VALUE_FIELD_NUMBER: _ClassVar[int]
        key: str
        value: str
        def __init__(self, key: _Optional[str] = ..., value: _Optional[str] = ...) -> None: ...
    LABELS_FIELD_NUMBER: _ClassVar[int]
    VALUE_FIELD_NUMBER: _ClassVar[int]
    TIMESTAMP_FIELD_NUMBER: _ClassVar[int]
    labels: _containers.ScalarMap[str, str]
    value: float
    timestamp: _timestamp_pb2.Timestamp
    def __init__(self, labels: _Optional[_Mapping[str, str]] = ..., value: _Optional[float] = ..., timestamp: _Optional[_Union[datetime.datetime, _timestamp_pb2.Timestamp, _Mapping]] = ...) -> None: ...

class GetServiceLevelIndicatorsRequest(_message.Message):
    __slots__ = ("time_range", "sli_names")
    TIME_RANGE_FIELD_NUMBER: _ClassVar[int]
    SLI_NAMES_FIELD_NUMBER: _ClassVar[int]
    time_range: TimeRange
    sli_names: _containers.RepeatedScalarFieldContainer[str]
    def __init__(self, time_range: _Optional[_Union[TimeRange, _Mapping]] = ..., sli_names: _Optional[_Iterable[str]] = ...) -> None: ...

class GetServiceLevelIndicatorsResponse(_message.Message):
    __slots__ = ("slis", "measurement_time")
    SLIS_FIELD_NUMBER: _ClassVar[int]
    MEASUREMENT_TIME_FIELD_NUMBER: _ClassVar[int]
    slis: _containers.RepeatedCompositeFieldContainer[ServiceLevelIndicator]
    measurement_time: _timestamp_pb2.Timestamp
    def __init__(self, slis: _Optional[_Iterable[_Union[ServiceLevelIndicator, _Mapping]]] = ..., measurement_time: _Optional[_Union[datetime.datetime, _timestamp_pb2.Timestamp, _Mapping]] = ...) -> None: ...

class ServiceLevelIndicator(_message.Message):
    __slots__ = ("name", "description", "value", "unit", "target_value", "status")
    NAME_FIELD_NUMBER: _ClassVar[int]
    DESCRIPTION_FIELD_NUMBER: _ClassVar[int]
    VALUE_FIELD_NUMBER: _ClassVar[int]
    UNIT_FIELD_NUMBER: _ClassVar[int]
    TARGET_VALUE_FIELD_NUMBER: _ClassVar[int]
    STATUS_FIELD_NUMBER: _ClassVar[int]
    name: str
    description: str
    value: float
    unit: str
    target_value: float
    status: SLIStatus
    def __init__(self, name: _Optional[str] = ..., description: _Optional[str] = ..., value: _Optional[float] = ..., unit: _Optional[str] = ..., target_value: _Optional[float] = ..., status: _Optional[_Union[SLIStatus, str]] = ...) -> None: ...

class TimeRange(_message.Message):
    __slots__ = ("start", "end")
    START_FIELD_NUMBER: _ClassVar[int]
    END_FIELD_NUMBER: _ClassVar[int]
    start: _timestamp_pb2.Timestamp
    end: _timestamp_pb2.Timestamp
    def __init__(self, start: _Optional[_Union[datetime.datetime, _timestamp_pb2.Timestamp, _Mapping]] = ..., end: _Optional[_Union[datetime.datetime, _timestamp_pb2.Timestamp, _Mapping]] = ...) -> None: ...

class TelemetryMetadata(_message.Message):
    __slots__ = ("trace_id", "span_id", "request_id", "processing_time_ms", "data_source", "cache_hit", "quality_score")
    TRACE_ID_FIELD_NUMBER: _ClassVar[int]
    SPAN_ID_FIELD_NUMBER: _ClassVar[int]
    REQUEST_ID_FIELD_NUMBER: _ClassVar[int]
    PROCESSING_TIME_MS_FIELD_NUMBER: _ClassVar[int]
    DATA_SOURCE_FIELD_NUMBER: _ClassVar[int]
    CACHE_HIT_FIELD_NUMBER: _ClassVar[int]
    QUALITY_SCORE_FIELD_NUMBER: _ClassVar[int]
    trace_id: str
    span_id: str
    request_id: str
    processing_time_ms: int
    data_source: str
    cache_hit: bool
    quality_score: float
    def __init__(self, trace_id: _Optional[str] = ..., span_id: _Optional[str] = ..., request_id: _Optional[str] = ..., processing_time_ms: _Optional[int] = ..., data_source: _Optional[str] = ..., cache_hit: _Optional[bool] = ..., quality_score: _Optional[float] = ...) -> None: ...

class LogEntry(_message.Message):
    __slots__ = ("timestamp", "level", "message", "component", "trace_id", "span_id", "fields", "error_details")
    class FieldsEntry(_message.Message):
        __slots__ = ("key", "value")
        KEY_FIELD_NUMBER: _ClassVar[int]
        VALUE_FIELD_NUMBER: _ClassVar[int]
        key: str
        value: str
        def __init__(self, key: _Optional[str] = ..., value: _Optional[str] = ...) -> None: ...
    TIMESTAMP_FIELD_NUMBER: _ClassVar[int]
    LEVEL_FIELD_NUMBER: _ClassVar[int]
    MESSAGE_FIELD_NUMBER: _ClassVar[int]
    COMPONENT_FIELD_NUMBER: _ClassVar[int]
    TRACE_ID_FIELD_NUMBER: _ClassVar[int]
    SPAN_ID_FIELD_NUMBER: _ClassVar[int]
    FIELDS_FIELD_NUMBER: _ClassVar[int]
    ERROR_DETAILS_FIELD_NUMBER: _ClassVar[int]
    timestamp: _timestamp_pb2.Timestamp
    level: str
    message: str
    component: str
    trace_id: str
    span_id: str
    fields: _containers.ScalarMap[str, str]
    error_details: ErrorDetails
    def __init__(self, timestamp: _Optional[_Union[datetime.datetime, _timestamp_pb2.Timestamp, _Mapping]] = ..., level: _Optional[str] = ..., message: _Optional[str] = ..., component: _Optional[str] = ..., trace_id: _Optional[str] = ..., span_id: _Optional[str] = ..., fields: _Optional[_Mapping[str, str]] = ..., error_details: _Optional[_Union[ErrorDetails, _Mapping]] = ...) -> None: ...

class ErrorDetails(_message.Message):
    __slots__ = ("error_code", "error_category", "stack_trace", "retry_after_seconds", "correlation_id")
    ERROR_CODE_FIELD_NUMBER: _ClassVar[int]
    ERROR_CATEGORY_FIELD_NUMBER: _ClassVar[int]
    STACK_TRACE_FIELD_NUMBER: _ClassVar[int]
    RETRY_AFTER_SECONDS_FIELD_NUMBER: _ClassVar[int]
    CORRELATION_ID_FIELD_NUMBER: _ClassVar[int]
    error_code: str
    error_category: str
    stack_trace: str
    retry_after_seconds: int
    correlation_id: str
    def __init__(self, error_code: _Optional[str] = ..., error_category: _Optional[str] = ..., stack_trace: _Optional[str] = ..., retry_after_seconds: _Optional[int] = ..., correlation_id: _Optional[str] = ...) -> None: ...

class EstimateCostRequest(_message.Message):
    __slots__ = ("resource_type", "attributes")
    RESOURCE_TYPE_FIELD_NUMBER: _ClassVar[int]
    ATTRIBUTES_FIELD_NUMBER: _ClassVar[int]
    resource_type: str
    attributes: _struct_pb2.Struct
    def __init__(self, resource_type: _Optional[str] = ..., attributes: _Optional[_Union[_struct_pb2.Struct, _Mapping]] = ...) -> None: ...

class EstimateCostResponse(_message.Message):
    __slots__ = ("currency", "cost_monthly", "pricing_category", "spot_interruption_risk_score", "expires_at", "price_options", "region_prices", "on_demand_equivalent_monthly_cost", "support_lifecycle", "license_model", "license_included_monthly_cost", "bring_your_own_monthly_cost", "license_product", "license_edition", "license_publisher", "cost_breakdown")
    class CostBreakdownEntry(_message.Message):
        __slots__ = ("key", "value")
        KEY_FIELD_NUMBER: _ClassVar[int]
        VALUE_FIELD_NUMBER: _ClassVar[int]
        key: str
        value: float
        def __init__(self, key: _Optional[str] = ..., value: _Optional[float] = ...) -> None: ...
    CURRENCY_FIELD_NUMBER: _ClassVar[int]
    COST_MONTHLY_FIELD_NUMBER: _ClassVar[int]
    PRICING_CATEGORY_FIELD_NUMBER: _ClassVar[int]
    SPOT_INTERRUPTION_RISK_SCORE_FIELD_NUMBER: _ClassVar[int]
    EXPIRES_AT_FIELD_NUMBER: _ClassVar[int]
    PRICE_OPTIONS_FIELD_NUMBER: _ClassVar[int]
    REGION_PRICES_FIELD_NUMBER: _ClassVar[int]
    ON_DEMAND_EQUIVALENT_MONTHLY_COST_FIELD_NUMBER: _ClassVar[int]
    SUPPORT_LIFECYCLE_FIELD_NUMBER: _ClassVar[int]
    LICENSE_MODEL_FIELD_NUMBER: _ClassVar[int]
    LICENSE_INCLUDED_MONTHLY_COST_FIELD_NUMBER: _ClassVar[int]
    BRING_YOUR_OWN_MONTHLY_COST_FIELD_NUMBER: _ClassVar[int]
    LICENSE_PRODUCT_FIELD_NUMBER: _ClassVar[int]
    LICENSE_EDITION_FIELD_NUMBER: _ClassVar[int]
    LICENSE_PUBLISHER_FIELD_NUMBER: _ClassVar[int]
    COST_BREAKDOWN_FIELD_NUMBER: _ClassVar[int]
    currency: str
    cost_monthly: float
    pricing_category: _enums_pb2.FocusPricingCategory
    spot_interruption_risk_score: float
    expires_at: _timestamp_pb2.Timestamp
    price_options: _containers.RepeatedCompositeFieldContainer[PriceOption]
    region_prices: _containers.RepeatedCompositeFieldContainer[RegionPrice]
    on_demand_equivalent_monthly_cost: float
    support_lifecycle: SupportLifecycle
    license_model: _enums_pb2.LicenseModel
    license_included_monthly_cost: float
    bring_your_own_monthly_cost: float
    license_product: str
    license_edition: str
    license_publisher: str
    cost_breakdown: _containers.ScalarMap[str, float]
    def __init__(self, currency: _Optional[str] = ..., cost_monthly: _Optional[float] = ..., pricing_category: _Optional[_Union[_enums_pb2.FocusPricingCategory, str]] = ..., spot_interruption_risk_score: _Optional[float] = ..., expires_at: _Optional[_Union[datetime.datetime, _timestamp_pb2.Timestamp, _Mapping]] = ..., price_options: _Optional[_Iterable[_Union[PriceOption, _Mapping]]] = ..., region_prices: _Optional[_Iterable[_Union[RegionPrice, _Mapping]]] = ..., on_demand_equivalent_monthly_cost: _Optional[float] = ..., support_lifecycle: _Optional[_Union[SupportLifecycle, _Mapping]] = ..., license_model: _Optional[_Union[_enums_pb2.LicenseModel, str]] = ..., license_included_monthly_cost: _Optional[float] = ..., bring_your_own_monthly_cost: _Optional[float] = ..., license_product: _Optional[str] = ..., license_edition: _Optional[str] = ..., license_publisher: _Optional[str] = ..., cost_breakdown: _Optional[_Mapping[str, float]] = ...) -> None: ...

class GetRecommendationsRequest(_message.Message):
    __slots__ = ("filter", "projection_period", "page_size", "page_token", "excluded_recommendation_ids", "target_resources", "usage_profile", "include_dismissed")
    FILTER_FIELD_NUMBER: _ClassVar[int]
    PROJECTION_PERIOD_FIELD_NUMBER: _ClassVar[int]
    PAGE_SIZE_FIELD_NUMBER: _ClassVar[int]
    PAGE_TOKEN_FIELD_NUMBER: _ClassVar[int]
    EXCLUDED_RECOMMENDATION_IDS_FIELD_NUMBER: _ClassVar[int]
    TARGET_RESOURCES_FIELD_NUMBER: _ClassVar[int]
    USAGE_PROFILE_FIELD_NUMBER: _ClassVar[int]
    INCLUDE_DISMISSED_FIELD_NUMBER: _ClassVar[int]
    filter: RecommendationFilter
    projection_period: str
    page_size: int
    page_token: str
    excluded_recommendation_ids: _containers.RepeatedScalarFieldContainer[str]
    target_resources: _containers.RepeatedCompositeFieldContainer[ResourceDescriptor]
    usage_profile: _enums_pb2.UsageProfile
    include_dismissed: bool
    def __init__(self, filter: _Optional[_Union[RecommendationFilter, _Mapping]] = ..., projection_period: _Optional[str] = ..., page_size: _Optional[int] = ..., page_token: _Optional[str] = ..., excluded_recommendation_ids: _Optional[_Iterable[str]] = ..., target_resources: _Optional[_Iterable[_Union[ResourceDescriptor, _Mapping]]] = ..., usage_profile: _Optional[_Union[_enums_pb2.UsageProfile, str]] = ..., include_dismissed: _Optional[bool] = ...) -> None: ...

class GetRecommendationsResponse(_message.Message):
    __slots__ = ("recommendations", "summary", "next_page_token")
    RECOMMENDATIONS_FIELD_NUMBER: _ClassVar[int]
    SUMMARY_FIELD_NUMBER: _ClassVar[int]
    NEXT_PAGE_TOKEN_FIELD_NUMBER: _ClassVar[int]
    recommendations: _containers.RepeatedCompositeFieldContainer[Recommendation]
    summary: RecommendationSummary
    next_page_token: str
    def __init__(self, recommendations: _Optional[_Iterable[_Union[Recommendation, _Mapping]]] = ..., summary: _Optional[_Union[RecommendationSummary, _Mapping]] = ..., next_page_token: _Optional[str] = ...) -> None: ...

class RecommendationFilter(_message.Message):
    __slots__ = ("provider", "region", "resource_type", "category", "action_type", "sku", "tags", "priority", "min_estimated_savings", "source", "account_id", "sort_by", "sort_order", "min_confidence_score", "max_age_days", "resource_id")
    class TagsEntry(_message.Message):
        __slots__ = ("key", "value")
        KEY_FIELD_NUMBER: _ClassVar[int]
        VALUE_FIELD_NUMBER: _ClassVar[int]
        key: str
        value: str
        def __init__(self, key: _Optional[str] = ..., value: _Optional[str] = ...) -> None: ...
    PROVIDER_FIELD_NUMBER: _ClassVar[int]
    REGION_FIELD_NUMBER: _ClassVar[int]
    RESOURCE_TYPE_FIELD_NUMBER: _ClassVar[int]
    CATEGORY_FIELD_NUMBER: _ClassVar[int]
    ACTION_TYPE_FIELD_NUMBER: _ClassVar[int]
    SKU_FIELD_NUMBER: _ClassVar[int]
    TAGS_FIELD_NUMBER: _ClassVar[int]
    PRIORITY_FIELD_NUMBER: _ClassVar[int]
    MIN_ESTIMATED_SAVINGS_FIELD_NUMBER: _ClassVar[int]
    SOURCE_FIELD_NUMBER: _ClassVar[int]
    ACCOUNT_ID_FIELD_NUMBER: _ClassVar[int]
    SORT_BY_FIELD_NUMBER: _ClassVar[int]
    SORT_ORDER_FIELD_NUMBER: _ClassVar[int]
    MIN_CONFIDENCE_SCORE_FIELD_NUMBER: _ClassVar[int]
    MAX_AGE_DAYS_FIELD_NUMBER: _ClassVar[int]
    RESOURCE_ID_FIELD_NUMBER: _ClassVar[int]
    provider: str
    region: str
    resource_type: str
    category: RecommendationCategory
    action_type: RecommendationActionType
    sku: str
    tags: _containers.ScalarMap[str, str]
    priority: RecommendationPriority
    min_estimated_savings: float
    source: str
    account_id: str
    sort_by: RecommendationSortBy
    sort_order: SortOrder
    min_confidence_score: float
    max_age_days: int
    resource_id: str
    def __init__(self, provider: _Optional[str] = ..., region: _Optional[str] = ..., resource_type: _Optional[str] = ..., category: _Optional[_Union[RecommendationCategory, str]] = ..., action_type: _Optional[_Union[RecommendationActionType, str]] = ..., sku: _Optional[str] = ..., tags: _Optional[_Mapping[str, str]] = ..., priority: _Optional[_Union[RecommendationPriority, str]] = ..., min_estimated_savings: _Optional[float] = ..., source: _Optional[str] = ..., account_id: _Optional[str] = ..., sort_by: _Optional[_Union[RecommendationSortBy, str]] = ..., sort_order: _Optional[_Union[SortOrder, str]] = ..., min_confidence_score: _Optional[float] = ..., max_age_days: _Optional[int] = ..., resource_id: _Optional[str] = ...) -> None: ...

class Recommendation(_message.Message):
    __slots__ = ("id", "category", "action_type", "resource", "rightsize", "terminate", "commitment", "kubernetes", "modify", "anomaly", "impact", "priority", "confidence_score", "description", "reasoning", "source", "created_at", "metadata", "primary_reason", "secondary_reasons", "pricing_category", "spot_interruption_risk_score", "target_license_model")
    class MetadataEntry(_message.Message):
        __slots__ = ("key", "value")
        KEY_FIELD_NUMBER: _ClassVar[int]
        VALUE_FIELD_NUMBER: _ClassVar[int]
        key: str
        value: str
        def __init__(self, key: _Optional[str] = ..., value: _Optional[str] = ...) -> None: ...
    ID_FIELD_NUMBER: _ClassVar[int]
    CATEGORY_FIELD_NUMBER: _ClassVar[int]
    ACTION_TYPE_FIELD_NUMBER: _ClassVar[int]
    RESOURCE_FIELD_NUMBER: _ClassVar[int]
    RIGHTSIZE_FIELD_NUMBER: _ClassVar[int]
    TERMINATE_FIELD_NUMBER: _ClassVar[int]
    COMMITMENT_FIELD_NUMBER: _ClassVar[int]
    KUBERNETES_FIELD_NUMBER: _ClassVar[int]
    MODIFY_FIELD_NUMBER: _ClassVar[int]
    ANOMALY_FIELD_NUMBER: _ClassVar[int]
    IMPACT_FIELD_NUMBER: _ClassVar[int]
    PRIORITY_FIELD_NUMBER: _ClassVar[int]
    CONFIDENCE_SCORE_FIELD_NUMBER: _ClassVar[int]
    DESCRIPTION_FIELD_NUMBER: _ClassVar[int]
    REASONING_FIELD_NUMBER: _ClassVar[int]
    SOURCE_FIELD_NUMBER: _ClassVar[int]
    CREATED_AT_FIELD_NUMBER: _ClassVar[int]
    METADATA_FIELD_NUMBER: _ClassVar[int]
    PRIMARY_REASON_FIELD_NUMBER: _ClassVar[int]
    SECONDARY_REASONS_FIELD_NUMBER: _ClassVar[int]
    PRICING_CATEGORY_FIELD_NUMBER: _ClassVar[int]
    SPOT_INTERRUPTION_RISK_SCORE_FIELD_NUMBER: _ClassVar[int]
    TARGET_LICENSE_MODEL_FIELD_NUMBER: _ClassVar[int]
    id: str
    category: RecommendationCategory
    action_type: RecommendationActionType
    resource: ResourceRecommendationInfo
    rightsize: RightsizeAction
    terminate: TerminateAction
    commitment: CommitmentAction
    kubernetes: KubernetesAction
    modify: ModifyAction
    anomaly: AnomalyAction
    impact: RecommendationImpact
    priority: RecommendationPriority
    confidence_score: float
    description: str
    reasoning: _containers.RepeatedScalarFieldContainer[str]
    source: str
    created_at: _timestamp_pb2.Timestamp
    metadata: _containers.ScalarMap[str, str]
    primary_reason: _enums_pb2.RecommendationReason
    secondary_reasons: _containers.RepeatedScalarFieldContainer[_enums_pb2.RecommendationReason]
    pricing_category: _enums_pb2.FocusPricingCategory
    spot_interruption_risk_score: float
    target_license_model: _enums_pb2.LicenseModel
    def __init__(self, id: _Optional[str] = ..., category: _Optional[_Union[RecommendationCategory, str]] = ..., action_type: _Optional[_Union[RecommendationActionType, str]] = ..., resource: _Optional[_Union[ResourceRecommendationInfo, _Mapping]] = ..., rightsize: _Optional[_Union[RightsizeAction, _Mapping]] = ..., terminate: _Optional[_Union[TerminateAction, _Mapping]] = ..., commitment: _Optional[_Union[CommitmentAction, _Mapping]] = ..., kubernetes: _Optional[_Union[KubernetesAction, _Mapping]] = ..., modify: _Optional[_Union[ModifyAction, _Mapping]] = ..., anomaly: _Optional[_Union[AnomalyAction, _Mapping]] = ..., impact: _Optional[_Union[RecommendationImpact, _Mapping]] = ..., priority: _Optional[_Union[RecommendationPriority, str]] = ..., confidence_score: _Optional[float] = ..., description: _Optional[str] = ..., reasoning: _Optional[_Iterable[str]] = ..., source: _Optional[str] = ..., created_at: _Optional[_Union[datetime.datetime, _timestamp_pb2.Timestamp, _Mapping]] = ..., metadata: _Optional[_Mapping[str, str]] = ..., primary_reason: _Optional[_Union[_enums_pb2.RecommendationReason, str]] = ..., secondary_reasons: _Optional[_Iterable[_Union[_enums_pb2.RecommendationReason, str]]] = ..., pricing_category: _Optional[_Union[_enums_pb2.FocusPricingCategory, str]] = ..., spot_interruption_risk_score: _Optional[float] = ..., target_license_model: _Optional[_Union[_enums_pb2.LicenseModel, str]] = ...) -> None: ...

class SupportPhaseWindow(_message.Message):
    __slots__ = ("phase", "start", "end", "monthly_cost")
    PHASE_FIELD_NUMBER: _ClassVar[int]
    START_FIELD_NUMBER: _ClassVar[int]
    END_FIELD_NUMBER: _ClassVar[int]
    MONTHLY_COST_FIELD_NUMBER: _ClassVar[int]
    phase: _enums_pb2.SupportPhase
    start: _timestamp_pb2.Timestamp
    end: _timestamp_pb2.Timestamp
    monthly_cost: float
    def __init__(self, phase: _Optional[_Union[_enums_pb2.SupportPhase, str]] = ..., start: _Optional[_Union[datetime.datetime, _timestamp_pb2.Timestamp, _Mapping]] = ..., end: _Optional[_Union[datetime.datetime, _timestamp_pb2.Timestamp, _Mapping]] = ..., monthly_cost: _Optional[float] = ...) -> None: ...

class SupportLifecycle(_message.Message):
    __slots__ = ("product", "version", "current_phase", "phases", "as_of")
    PRODUCT_FIELD_NUMBER: _ClassVar[int]
    VERSION_FIELD_NUMBER: _ClassVar[int]
    CURRENT_PHASE_FIELD_NUMBER: _ClassVar[int]
    PHASES_FIELD_NUMBER: _ClassVar[int]
    AS_OF_FIELD_NUMBER: _ClassVar[int]
    product: str
    version: str
    current_phase: _enums_pb2.SupportPhase
    phases: _containers.RepeatedCompositeFieldContainer[SupportPhaseWindow]
    as_of: _timestamp_pb2.Timestamp
    def __init__(self, product: _Optional[str] = ..., version: _Optional[str] = ..., current_phase: _Optional[_Union[_enums_pb2.SupportPhase, str]] = ..., phases: _Optional[_Iterable[_Union[SupportPhaseWindow, _Mapping]]] = ..., as_of: _Optional[_Union[datetime.datetime, _timestamp_pb2.Timestamp, _Mapping]] = ...) -> None: ...

class VulnerabilitySummary(_message.Message):
    __slots__ = ("critical", "high", "medium", "low", "as_of")
    CRITICAL_FIELD_NUMBER: _ClassVar[int]
    HIGH_FIELD_NUMBER: _ClassVar[int]
    MEDIUM_FIELD_NUMBER: _ClassVar[int]
    LOW_FIELD_NUMBER: _ClassVar[int]
    AS_OF_FIELD_NUMBER: _ClassVar[int]
    critical: int
    high: int
    medium: int
    low: int
    as_of: _timestamp_pb2.Timestamp
    def __init__(self, critical: _Optional[int] = ..., high: _Optional[int] = ..., medium: _Optional[int] = ..., low: _Optional[int] = ..., as_of: _Optional[_Union[datetime.datetime, _timestamp_pb2.Timestamp, _Mapping]] = ...) -> None: ...

class ProductLookup(_message.Message):
    __slots__ = ("resource", "product", "version")
    RESOURCE_FIELD_NUMBER: _ClassVar[int]
    PRODUCT_FIELD_NUMBER: _ClassVar[int]
    VERSION_FIELD_NUMBER: _ClassVar[int]
    resource: ResourceDescriptor
    product: str
    version: str
    def __init__(self, resource: _Optional[_Union[ResourceDescriptor, _Mapping]] = ..., product: _Optional[str] = ..., version: _Optional[str] = ...) -> None: ...

class ResourceRecommendationInfo(_message.Message):
    __slots__ = ("id", "name", "provider", "resource_type", "region", "sku", "tags", "utilization", "support_lifecycle", "vulnerabilities", "policy_evaluation")
    class TagsEntry(_message.Message):
        __slots__ = ("key", "value")
        KEY_FIELD_NUMBER: _ClassVar[int]
        VALUE_FIELD_NUMBER: _ClassVar[int]
        key: str
        value: str
        def __init__(self, key: _Optional[str] = ..., value: _Optional[str] = ...) -> None: ...
    ID_FIELD_NUMBER: _ClassVar[int]
    NAME_FIELD_NUMBER: _ClassVar[int]
    PROVIDER_FIELD_NUMBER: _ClassVar[int]
    RESOURCE_TYPE_FIELD_NUMBER: _ClassVar[int]
    REGION_FIELD_NUMBER: _ClassVar[int]
    SKU_FIELD_NUMBER: _ClassVar[int]
    TAGS_FIELD_NUMBER: _ClassVar[int]
    UTILIZATION_FIELD_NUMBER: _ClassVar[int]
    SUPPORT_LIFECYCLE_FIELD_NUMBER: _ClassVar[int]
    VULNERABILITIES_FIELD_NUMBER: _ClassVar[int]
    POLICY_EVALUATION_FIELD_NUMBER: _ClassVar[int]
    id: str
    name: str
    provider: str
    resource_type: str
    region: str
    sku: str
    tags: _containers.ScalarMap[str, str]
    utilization: ResourceUtilization
    support_lifecycle: SupportLifecycle
    vulnerabilities: VulnerabilitySummary
    policy_evaluation: _any_pb2.Any
    def __init__(self, id: _Optional[str] = ..., name: _Optional[str] = ..., provider: _Optional[str] = ..., resource_type: _Optional[str] = ..., region: _Optional[str] = ..., sku: _Optional[str] = ..., tags: _Optional[_Mapping[str, str]] = ..., utilization: _Optional[_Union[ResourceUtilization, _Mapping]] = ..., support_lifecycle: _Optional[_Union[SupportLifecycle, _Mapping]] = ..., vulnerabilities: _Optional[_Union[VulnerabilitySummary, _Mapping]] = ..., policy_evaluation: _Optional[_Union[_any_pb2.Any, _Mapping]] = ...) -> None: ...

class ResourceUtilization(_message.Message):
    __slots__ = ("cpu_percent", "memory_percent", "storage_percent", "network_in_mbps", "network_out_mbps", "custom_metrics")
    class CustomMetricsEntry(_message.Message):
        __slots__ = ("key", "value")
        KEY_FIELD_NUMBER: _ClassVar[int]
        VALUE_FIELD_NUMBER: _ClassVar[int]
        key: str
        value: float
        def __init__(self, key: _Optional[str] = ..., value: _Optional[float] = ...) -> None: ...
    CPU_PERCENT_FIELD_NUMBER: _ClassVar[int]
    MEMORY_PERCENT_FIELD_NUMBER: _ClassVar[int]
    STORAGE_PERCENT_FIELD_NUMBER: _ClassVar[int]
    NETWORK_IN_MBPS_FIELD_NUMBER: _ClassVar[int]
    NETWORK_OUT_MBPS_FIELD_NUMBER: _ClassVar[int]
    CUSTOM_METRICS_FIELD_NUMBER: _ClassVar[int]
    cpu_percent: float
    memory_percent: float
    storage_percent: float
    network_in_mbps: float
    network_out_mbps: float
    custom_metrics: _containers.ScalarMap[str, float]
    def __init__(self, cpu_percent: _Optional[float] = ..., memory_percent: _Optional[float] = ..., storage_percent: _Optional[float] = ..., network_in_mbps: _Optional[float] = ..., network_out_mbps: _Optional[float] = ..., custom_metrics: _Optional[_Mapping[str, float]] = ...) -> None: ...

class RightsizeAction(_message.Message):
    __slots__ = ("current_sku", "recommended_sku", "current_instance_type", "recommended_instance_type", "projected_utilization")
    CURRENT_SKU_FIELD_NUMBER: _ClassVar[int]
    RECOMMENDED_SKU_FIELD_NUMBER: _ClassVar[int]
    CURRENT_INSTANCE_TYPE_FIELD_NUMBER: _ClassVar[int]
    RECOMMENDED_INSTANCE_TYPE_FIELD_NUMBER: _ClassVar[int]
    PROJECTED_UTILIZATION_FIELD_NUMBER: _ClassVar[int]
    current_sku: str
    recommended_sku: str
    current_instance_type: str
    recommended_instance_type: str
    projected_utilization: ResourceUtilization
    def __init__(self, current_sku: _Optional[str] = ..., recommended_sku: _Optional[str] = ..., current_instance_type: _Optional[str] = ..., recommended_instance_type: _Optional[str] = ..., projected_utilization: _Optional[_Union[ResourceUtilization, _Mapping]] = ...) -> None: ...

class TerminateAction(_message.Message):
    __slots__ = ("termination_reason", "idle_days")
    TERMINATION_REASON_FIELD_NUMBER: _ClassVar[int]
    IDLE_DAYS_FIELD_NUMBER: _ClassVar[int]
    termination_reason: str
    idle_days: int
    def __init__(self, termination_reason: _Optional[str] = ..., idle_days: _Optional[int] = ...) -> None: ...

class CommitmentAction(_message.Message):
    __slots__ = ("commitment_type", "term", "payment_option", "recommended_quantity", "scope")
    COMMITMENT_TYPE_FIELD_NUMBER: _ClassVar[int]
    TERM_FIELD_NUMBER: _ClassVar[int]
    PAYMENT_OPTION_FIELD_NUMBER: _ClassVar[int]
    RECOMMENDED_QUANTITY_FIELD_NUMBER: _ClassVar[int]
    SCOPE_FIELD_NUMBER: _ClassVar[int]
    commitment_type: str
    term: str
    payment_option: str
    recommended_quantity: float
    scope: str
    def __init__(self, commitment_type: _Optional[str] = ..., term: _Optional[str] = ..., payment_option: _Optional[str] = ..., recommended_quantity: _Optional[float] = ..., scope: _Optional[str] = ...) -> None: ...

class KubernetesAction(_message.Message):
    __slots__ = ("cluster_id", "namespace", "controller_kind", "controller_name", "container_name", "current_requests", "recommended_requests", "current_limits", "recommended_limits", "algorithm")
    CLUSTER_ID_FIELD_NUMBER: _ClassVar[int]
    NAMESPACE_FIELD_NUMBER: _ClassVar[int]
    CONTROLLER_KIND_FIELD_NUMBER: _ClassVar[int]
    CONTROLLER_NAME_FIELD_NUMBER: _ClassVar[int]
    CONTAINER_NAME_FIELD_NUMBER: _ClassVar[int]
    CURRENT_REQUESTS_FIELD_NUMBER: _ClassVar[int]
    RECOMMENDED_REQUESTS_FIELD_NUMBER: _ClassVar[int]
    CURRENT_LIMITS_FIELD_NUMBER: _ClassVar[int]
    RECOMMENDED_LIMITS_FIELD_NUMBER: _ClassVar[int]
    ALGORITHM_FIELD_NUMBER: _ClassVar[int]
    cluster_id: str
    namespace: str
    controller_kind: str
    controller_name: str
    container_name: str
    current_requests: KubernetesResources
    recommended_requests: KubernetesResources
    current_limits: KubernetesResources
    recommended_limits: KubernetesResources
    algorithm: str
    def __init__(self, cluster_id: _Optional[str] = ..., namespace: _Optional[str] = ..., controller_kind: _Optional[str] = ..., controller_name: _Optional[str] = ..., container_name: _Optional[str] = ..., current_requests: _Optional[_Union[KubernetesResources, _Mapping]] = ..., recommended_requests: _Optional[_Union[KubernetesResources, _Mapping]] = ..., current_limits: _Optional[_Union[KubernetesResources, _Mapping]] = ..., recommended_limits: _Optional[_Union[KubernetesResources, _Mapping]] = ..., algorithm: _Optional[str] = ...) -> None: ...

class KubernetesResources(_message.Message):
    __slots__ = ("cpu", "memory")
    CPU_FIELD_NUMBER: _ClassVar[int]
    MEMORY_FIELD_NUMBER: _ClassVar[int]
    cpu: str
    memory: str
    def __init__(self, cpu: _Optional[str] = ..., memory: _Optional[str] = ...) -> None: ...

class ModifyAction(_message.Message):
    __slots__ = ("modification_type", "current_config", "recommended_config")
    class CurrentConfigEntry(_message.Message):
        __slots__ = ("key", "value")
        KEY_FIELD_NUMBER: _ClassVar[int]
        VALUE_FIELD_NUMBER: _ClassVar[int]
        key: str
        value: str
        def __init__(self, key: _Optional[str] = ..., value: _Optional[str] = ...) -> None: ...
    class RecommendedConfigEntry(_message.Message):
        __slots__ = ("key", "value")
        KEY_FIELD_NUMBER: _ClassVar[int]
        VALUE_FIELD_NUMBER: _ClassVar[int]
        key: str
        value: str
        def __init__(self, key: _Optional[str] = ..., value: _Optional[str] = ...) -> None: ...
    MODIFICATION_TYPE_FIELD_NUMBER: _ClassVar[int]
    CURRENT_CONFIG_FIELD_NUMBER: _ClassVar[int]
    RECOMMENDED_CONFIG_FIELD_NUMBER: _ClassVar[int]
    modification_type: str
    current_config: _containers.ScalarMap[str, str]
    recommended_config: _containers.ScalarMap[str, str]
    def __init__(self, modification_type: _Optional[str] = ..., current_config: _Optional[_Mapping[str, str]] = ..., recommended_config: _Optional[_Mapping[str, str]] = ...) -> None: ...

class AnomalyAction(_message.Message):
    __slots__ = ("window_start", "window_end", "detected_at", "expected_cost", "observed_cost", "deviation", "deviation_unit", "detection_method", "anomaly_type", "metric", "dimensions")
    class DimensionsEntry(_message.Message):
        __slots__ = ("key", "value")
        KEY_FIELD_NUMBER: _ClassVar[int]
        VALUE_FIELD_NUMBER: _ClassVar[int]
        key: str
        value: str
        def __init__(self, key: _Optional[str] = ..., value: _Optional[str] = ...) -> None: ...
    WINDOW_START_FIELD_NUMBER: _ClassVar[int]
    WINDOW_END_FIELD_NUMBER: _ClassVar[int]
    DETECTED_AT_FIELD_NUMBER: _ClassVar[int]
    EXPECTED_COST_FIELD_NUMBER: _ClassVar[int]
    OBSERVED_COST_FIELD_NUMBER: _ClassVar[int]
    DEVIATION_FIELD_NUMBER: _ClassVar[int]
    DEVIATION_UNIT_FIELD_NUMBER: _ClassVar[int]
    DETECTION_METHOD_FIELD_NUMBER: _ClassVar[int]
    ANOMALY_TYPE_FIELD_NUMBER: _ClassVar[int]
    METRIC_FIELD_NUMBER: _ClassVar[int]
    DIMENSIONS_FIELD_NUMBER: _ClassVar[int]
    window_start: _timestamp_pb2.Timestamp
    window_end: _timestamp_pb2.Timestamp
    detected_at: _timestamp_pb2.Timestamp
    expected_cost: float
    observed_cost: float
    deviation: float
    deviation_unit: str
    detection_method: str
    anomaly_type: str
    metric: str
    dimensions: _containers.ScalarMap[str, str]
    def __init__(self, window_start: _Optional[_Union[datetime.datetime, _timestamp_pb2.Timestamp, _Mapping]] = ..., window_end: _Optional[_Union[datetime.datetime, _timestamp_pb2.Timestamp, _Mapping]] = ..., detected_at: _Optional[_Union[datetime.datetime, _timestamp_pb2.Timestamp, _Mapping]] = ..., expected_cost: _Optional[float] = ..., observed_cost: _Optional[float] = ..., deviation: _Optional[float] = ..., deviation_unit: _Optional[str] = ..., detection_method: _Optional[str] = ..., anomaly_type: _Optional[str] = ..., metric: _Optional[str] = ..., dimensions: _Optional[_Mapping[str, str]] = ...) -> None: ...

class RecommendationImpact(_message.Message):
    __slots__ = ("estimated_savings", "currency", "projection_period", "current_cost", "projected_cost", "savings_percentage", "implementation_cost", "migration_effort_hours", "current_impact_metrics", "projected_impact_metrics")
    ESTIMATED_SAVINGS_FIELD_NUMBER: _ClassVar[int]
    CURRENCY_FIELD_NUMBER: _ClassVar[int]
    PROJECTION_PERIOD_FIELD_NUMBER: _ClassVar[int]
    CURRENT_COST_FIELD_NUMBER: _ClassVar[int]
    PROJECTED_COST_FIELD_NUMBER: _ClassVar[int]
    SAVINGS_PERCENTAGE_FIELD_NUMBER: _ClassVar[int]
    IMPLEMENTATION_COST_FIELD_NUMBER: _ClassVar[int]
    MIGRATION_EFFORT_HOURS_FIELD_NUMBER: _ClassVar[int]
    CURRENT_IMPACT_METRICS_FIELD_NUMBER: _ClassVar[int]
    PROJECTED_IMPACT_METRICS_FIELD_NUMBER: _ClassVar[int]
    estimated_savings: float
    currency: str
    projection_period: str
    current_cost: float
    projected_cost: float
    savings_percentage: float
    implementation_cost: float
    migration_effort_hours: float
    current_impact_metrics: _containers.RepeatedCompositeFieldContainer[ImpactMetric]
    projected_impact_metrics: _containers.RepeatedCompositeFieldContainer[ImpactMetric]
    def __init__(self, estimated_savings: _Optional[float] = ..., currency: _Optional[str] = ..., projection_period: _Optional[str] = ..., current_cost: _Optional[float] = ..., projected_cost: _Optional[float] = ..., savings_percentage: _Optional[float] = ..., implementation_cost: _Optional[float] = ..., migration_effort_hours: _Optional[float] = ..., current_impact_metrics: _Optional[_Iterable[_Union[ImpactMetric, _Mapping]]] = ..., projected_impact_metrics: _Optional[_Iterable[_Union[ImpactMetric, _Mapping]]] = ...) -> None: ...

class RecommendationSummary(_message.Message):
    __slots__ = ("total_recommendations", "total_estimated_savings", "currency", "projection_period", "count_by_category", "savings_by_category", "count_by_action_type", "savings_by_action_type", "total_anomaly_overspend")
    class CountByCategoryEntry(_message.Message):
        __slots__ = ("key", "value")
        KEY_FIELD_NUMBER: _ClassVar[int]
        VALUE_FIELD_NUMBER: _ClassVar[int]
        key: str
        value: int
        def __init__(self, key: _Optional[str] = ..., value: _Optional[int] = ...) -> None: ...
    class SavingsByCategoryEntry(_message.Message):
        __slots__ = ("key", "value")
        KEY_FIELD_NUMBER: _ClassVar[int]
        VALUE_FIELD_NUMBER: _ClassVar[int]
        key: str
        value: float
        def __init__(self, key: _Optional[str] = ..., value: _Optional[float] = ...) -> None: ...
    class CountByActionTypeEntry(_message.Message):
        __slots__ = ("key", "value")
        KEY_FIELD_NUMBER: _ClassVar[int]
        VALUE_FIELD_NUMBER: _ClassVar[int]
        key: str
        value: int
        def __init__(self, key: _Optional[str] = ..., value: _Optional[int] = ...) -> None: ...
    class SavingsByActionTypeEntry(_message.Message):
        __slots__ = ("key", "value")
        KEY_FIELD_NUMBER: _ClassVar[int]
        VALUE_FIELD_NUMBER: _ClassVar[int]
        key: str
        value: float
        def __init__(self, key: _Optional[str] = ..., value: _Optional[float] = ...) -> None: ...
    TOTAL_RECOMMENDATIONS_FIELD_NUMBER: _ClassVar[int]
    TOTAL_ESTIMATED_SAVINGS_FIELD_NUMBER: _ClassVar[int]
    CURRENCY_FIELD_NUMBER: _ClassVar[int]
    PROJECTION_PERIOD_FIELD_NUMBER: _ClassVar[int]
    COUNT_BY_CATEGORY_FIELD_NUMBER: _ClassVar[int]
    SAVINGS_BY_CATEGORY_FIELD_NUMBER: _ClassVar[int]
    COUNT_BY_ACTION_TYPE_FIELD_NUMBER: _ClassVar[int]
    SAVINGS_BY_ACTION_TYPE_FIELD_NUMBER: _ClassVar[int]
    TOTAL_ANOMALY_OVERSPEND_FIELD_NUMBER: _ClassVar[int]
    total_recommendations: int
    total_estimated_savings: float
    currency: str
    projection_period: str
    count_by_category: _containers.ScalarMap[str, int]
    savings_by_category: _containers.ScalarMap[str, float]
    count_by_action_type: _containers.ScalarMap[str, int]
    savings_by_action_type: _containers.ScalarMap[str, float]
    total_anomaly_overspend: float
    def __init__(self, total_recommendations: _Optional[int] = ..., total_estimated_savings: _Optional[float] = ..., currency: _Optional[str] = ..., projection_period: _Optional[str] = ..., count_by_category: _Optional[_Mapping[str, int]] = ..., savings_by_category: _Optional[_Mapping[str, float]] = ..., count_by_action_type: _Optional[_Mapping[str, int]] = ..., savings_by_action_type: _Optional[_Mapping[str, float]] = ..., total_anomaly_overspend: _Optional[float] = ...) -> None: ...

class DismissRecommendationRequest(_message.Message):
    __slots__ = ("recommendation_id", "reason", "custom_reason", "expires_at", "dismissed_by")
    RECOMMENDATION_ID_FIELD_NUMBER: _ClassVar[int]
    REASON_FIELD_NUMBER: _ClassVar[int]
    CUSTOM_REASON_FIELD_NUMBER: _ClassVar[int]
    EXPIRES_AT_FIELD_NUMBER: _ClassVar[int]
    DISMISSED_BY_FIELD_NUMBER: _ClassVar[int]
    recommendation_id: str
    reason: DismissalReason
    custom_reason: str
    expires_at: _timestamp_pb2.Timestamp
    dismissed_by: str
    def __init__(self, recommendation_id: _Optional[str] = ..., reason: _Optional[_Union[DismissalReason, str]] = ..., custom_reason: _Optional[str] = ..., expires_at: _Optional[_Union[datetime.datetime, _timestamp_pb2.Timestamp, _Mapping]] = ..., dismissed_by: _Optional[str] = ...) -> None: ...

class DismissRecommendationResponse(_message.Message):
    __slots__ = ("success", "message", "dismissed_at", "expires_at", "recommendation_id")
    SUCCESS_FIELD_NUMBER: _ClassVar[int]
    MESSAGE_FIELD_NUMBER: _ClassVar[int]
    DISMISSED_AT_FIELD_NUMBER: _ClassVar[int]
    EXPIRES_AT_FIELD_NUMBER: _ClassVar[int]
    RECOMMENDATION_ID_FIELD_NUMBER: _ClassVar[int]
    success: bool
    message: str
    dismissed_at: _timestamp_pb2.Timestamp
    expires_at: _timestamp_pb2.Timestamp
    recommendation_id: str
    def __init__(self, success: _Optional[bool] = ..., message: _Optional[str] = ..., dismissed_at: _Optional[_Union[datetime.datetime, _timestamp_pb2.Timestamp, _Mapping]] = ..., expires_at: _Optional[_Union[datetime.datetime, _timestamp_pb2.Timestamp, _Mapping]] = ..., recommendation_id: _Optional[str] = ...) -> None: ...

class GetRecommendationHistoryRequest(_message.Message):
    __slots__ = ("recommendation_id",)
    RECOMMENDATION_ID_FIELD_NUMBER: _ClassVar[int]
    recommendation_id: str
    def __init__(self, recommendation_id: _Optional[str] = ...) -> None: ...

class GetRecommendationHistoryResponse(_message.Message):
    __slots__ = ("events",)
    EVENTS_FIELD_NUMBER: _ClassVar[int]
    events: _containers.RepeatedCompositeFieldContainer[LifecycleEvent]
    def __init__(self, events: _Optional[_Iterable[_Union[LifecycleEvent, _Mapping]]] = ...) -> None: ...

class LifecycleEvent(_message.Message):
    __slots__ = ("action", "reason", "custom_reason", "timestamp", "expires_at", "actor")
    ACTION_FIELD_NUMBER: _ClassVar[int]
    REASON_FIELD_NUMBER: _ClassVar[int]
    CUSTOM_REASON_FIELD_NUMBER: _ClassVar[int]
    TIMESTAMP_FIELD_NUMBER: _ClassVar[int]
    EXPIRES_AT_FIELD_NUMBER: _ClassVar[int]
    ACTOR_FIELD_NUMBER: _ClassVar[int]
    action: str
    reason: str
    custom_reason: str
    timestamp: _timestamp_pb2.Timestamp
    expires_at: _timestamp_pb2.Timestamp
    actor: str
    def __init__(self, action: _Optional[str] = ..., reason: _Optional[str] = ..., custom_reason: _Optional[str] = ..., timestamp: _Optional[_Union[datetime.datetime, _timestamp_pb2.Timestamp, _Mapping]] = ..., expires_at: _Optional[_Union[datetime.datetime, _timestamp_pb2.Timestamp, _Mapping]] = ..., actor: _Optional[str] = ...) -> None: ...

class GetPluginInfoRequest(_message.Message):
    __slots__ = ()
    def __init__(self) -> None: ...

class PluginSetting(_message.Message):
    __slots__ = ("key", "type", "required", "secret", "default_value", "description", "env", "enum_values")
    KEY_FIELD_NUMBER: _ClassVar[int]
    TYPE_FIELD_NUMBER: _ClassVar[int]
    REQUIRED_FIELD_NUMBER: _ClassVar[int]
    SECRET_FIELD_NUMBER: _ClassVar[int]
    DEFAULT_VALUE_FIELD_NUMBER: _ClassVar[int]
    DESCRIPTION_FIELD_NUMBER: _ClassVar[int]
    ENV_FIELD_NUMBER: _ClassVar[int]
    ENUM_VALUES_FIELD_NUMBER: _ClassVar[int]
    key: str
    type: PluginSettingType
    required: bool
    secret: bool
    default_value: str
    description: str
    env: str
    enum_values: _containers.RepeatedScalarFieldContainer[str]
    def __init__(self, key: _Optional[str] = ..., type: _Optional[_Union[PluginSettingType, str]] = ..., required: _Optional[bool] = ..., secret: _Optional[bool] = ..., default_value: _Optional[str] = ..., description: _Optional[str] = ..., env: _Optional[str] = ..., enum_values: _Optional[_Iterable[str]] = ...) -> None: ...

class GetPluginInfoResponse(_message.Message):
    __slots__ = ("name", "version", "spec_version", "providers", "metadata", "capabilities", "settings", "supported_resources", "supported_lifecycle", "supported_vulnerabilities")
    class MetadataEntry(_message.Message):
        __slots__ = ("key", "value")
        KEY_FIELD_NUMBER: _ClassVar[int]
        VALUE_FIELD_NUMBER: _ClassVar[int]
        key: str
        value: str
        def __init__(self, key: _Optional[str] = ..., value: _Optional[str] = ...) -> None: ...
    class SupportedResourcesEntry(_message.Message):
        __slots__ = ("key", "value")
        KEY_FIELD_NUMBER: _ClassVar[int]
        VALUE_FIELD_NUMBER: _ClassVar[int]
        key: str
        value: _registry_pb2.ProviderResources
        def __init__(self, key: _Optional[str] = ..., value: _Optional[_Union[_registry_pb2.ProviderResources, _Mapping]] = ...) -> None: ...
    class SupportedLifecycleEntry(_message.Message):
        __slots__ = ("key", "value")
        KEY_FIELD_NUMBER: _ClassVar[int]
        VALUE_FIELD_NUMBER: _ClassVar[int]
        key: str
        value: _registry_pb2.ProviderResources
        def __init__(self, key: _Optional[str] = ..., value: _Optional[_Union[_registry_pb2.ProviderResources, _Mapping]] = ...) -> None: ...
    class SupportedVulnerabilitiesEntry(_message.Message):
        __slots__ = ("key", "value")
        KEY_FIELD_NUMBER: _ClassVar[int]
        VALUE_FIELD_NUMBER: _ClassVar[int]
        key: str
        value: _registry_pb2.ProviderResources
        def __init__(self, key: _Optional[str] = ..., value: _Optional[_Union[_registry_pb2.ProviderResources, _Mapping]] = ...) -> None: ...
    NAME_FIELD_NUMBER: _ClassVar[int]
    VERSION_FIELD_NUMBER: _ClassVar[int]
    SPEC_VERSION_FIELD_NUMBER: _ClassVar[int]
    PROVIDERS_FIELD_NUMBER: _ClassVar[int]
    METADATA_FIELD_NUMBER: _ClassVar[int]
    CAPABILITIES_FIELD_NUMBER: _ClassVar[int]
    SETTINGS_FIELD_NUMBER: _ClassVar[int]
    SUPPORTED_RESOURCES_FIELD_NUMBER: _ClassVar[int]
    SUPPORTED_LIFECYCLE_FIELD_NUMBER: _ClassVar[int]
    SUPPORTED_VULNERABILITIES_FIELD_NUMBER: _ClassVar[int]
    name: str
    version: str
    spec_version: str
    providers: _containers.RepeatedScalarFieldContainer[str]
    metadata: _containers.ScalarMap[str, str]
    capabilities: _containers.RepeatedScalarFieldContainer[_enums_pb2.PluginCapability]
    settings: _containers.RepeatedCompositeFieldContainer[PluginSetting]
    supported_resources: _containers.MessageMap[str, _registry_pb2.ProviderResources]
    supported_lifecycle: _containers.MessageMap[str, _registry_pb2.ProviderResources]
    supported_vulnerabilities: _containers.MessageMap[str, _registry_pb2.ProviderResources]
    def __init__(self, name: _Optional[str] = ..., version: _Optional[str] = ..., spec_version: _Optional[str] = ..., providers: _Optional[_Iterable[str]] = ..., metadata: _Optional[_Mapping[str, str]] = ..., capabilities: _Optional[_Iterable[_Union[_enums_pb2.PluginCapability, str]]] = ..., settings: _Optional[_Iterable[_Union[PluginSetting, _Mapping]]] = ..., supported_resources: _Optional[_Mapping[str, _registry_pb2.ProviderResources]] = ..., supported_lifecycle: _Optional[_Mapping[str, _registry_pb2.ProviderResources]] = ..., supported_vulnerabilities: _Optional[_Mapping[str, _registry_pb2.ProviderResources]] = ...) -> None: ...

class FieldMapping(_message.Message):
    __slots__ = ("field_name", "support_status", "condition_description", "expected_type")
    FIELD_NAME_FIELD_NUMBER: _ClassVar[int]
    SUPPORT_STATUS_FIELD_NUMBER: _ClassVar[int]
    CONDITION_DESCRIPTION_FIELD_NUMBER: _ClassVar[int]
    EXPECTED_TYPE_FIELD_NUMBER: _ClassVar[int]
    field_name: str
    support_status: _enums_pb2.FieldSupportStatus
    condition_description: str
    expected_type: str
    def __init__(self, field_name: _Optional[str] = ..., support_status: _Optional[_Union[_enums_pb2.FieldSupportStatus, str]] = ..., condition_description: _Optional[str] = ..., expected_type: _Optional[str] = ...) -> None: ...

class DryRunRequest(_message.Message):
    __slots__ = ("resource", "simulation_parameters")
    class SimulationParametersEntry(_message.Message):
        __slots__ = ("key", "value")
        KEY_FIELD_NUMBER: _ClassVar[int]
        VALUE_FIELD_NUMBER: _ClassVar[int]
        key: str
        value: str
        def __init__(self, key: _Optional[str] = ..., value: _Optional[str] = ...) -> None: ...
    RESOURCE_FIELD_NUMBER: _ClassVar[int]
    SIMULATION_PARAMETERS_FIELD_NUMBER: _ClassVar[int]
    resource: ResourceDescriptor
    simulation_parameters: _containers.ScalarMap[str, str]
    def __init__(self, resource: _Optional[_Union[ResourceDescriptor, _Mapping]] = ..., simulation_parameters: _Optional[_Mapping[str, str]] = ...) -> None: ...

class DryRunResponse(_message.Message):
    __slots__ = ("field_mappings", "configuration_valid", "configuration_errors", "resource_type_supported")
    FIELD_MAPPINGS_FIELD_NUMBER: _ClassVar[int]
    CONFIGURATION_VALID_FIELD_NUMBER: _ClassVar[int]
    CONFIGURATION_ERRORS_FIELD_NUMBER: _ClassVar[int]
    RESOURCE_TYPE_SUPPORTED_FIELD_NUMBER: _ClassVar[int]
    field_mappings: _containers.RepeatedCompositeFieldContainer[FieldMapping]
    configuration_valid: bool
    configuration_errors: _containers.RepeatedScalarFieldContainer[str]
    resource_type_supported: bool
    def __init__(self, field_mappings: _Optional[_Iterable[_Union[FieldMapping, _Mapping]]] = ..., configuration_valid: _Optional[bool] = ..., configuration_errors: _Optional[_Iterable[str]] = ..., resource_type_supported: _Optional[bool] = ...) -> None: ...

class BatchCostRequest(_message.Message):
    __slots__ = ("resources", "query_type", "start", "end", "dry_run")
    RESOURCES_FIELD_NUMBER: _ClassVar[int]
    QUERY_TYPE_FIELD_NUMBER: _ClassVar[int]
    START_FIELD_NUMBER: _ClassVar[int]
    END_FIELD_NUMBER: _ClassVar[int]
    DRY_RUN_FIELD_NUMBER: _ClassVar[int]
    resources: _containers.RepeatedCompositeFieldContainer[ResourceDescriptor]
    query_type: _enums_pb2.CostQueryType
    start: _timestamp_pb2.Timestamp
    end: _timestamp_pb2.Timestamp
    dry_run: bool
    def __init__(self, resources: _Optional[_Iterable[_Union[ResourceDescriptor, _Mapping]]] = ..., query_type: _Optional[_Union[_enums_pb2.CostQueryType, str]] = ..., start: _Optional[_Union[datetime.datetime, _timestamp_pb2.Timestamp, _Mapping]] = ..., end: _Optional[_Union[datetime.datetime, _timestamp_pb2.Timestamp, _Mapping]] = ..., dry_run: _Optional[bool] = ...) -> None: ...

class BatchCostResponse(_message.Message):
    __slots__ = ("results", "max_batch_size")
    RESULTS_FIELD_NUMBER: _ClassVar[int]
    MAX_BATCH_SIZE_FIELD_NUMBER: _ClassVar[int]
    results: _containers.RepeatedCompositeFieldContainer[ResourceCostResult]
    max_batch_size: int
    def __init__(self, results: _Optional[_Iterable[_Union[ResourceCostResult, _Mapping]]] = ..., max_batch_size: _Optional[int] = ...) -> None: ...

class ResourceCostResult(_message.Message):
    __slots__ = ("resource", "cost_data", "error")
    RESOURCE_FIELD_NUMBER: _ClassVar[int]
    COST_DATA_FIELD_NUMBER: _ClassVar[int]
    ERROR_FIELD_NUMBER: _ClassVar[int]
    resource: ResourceDescriptor
    cost_data: CostData
    error: ResourceError
    def __init__(self, resource: _Optional[_Union[ResourceDescriptor, _Mapping]] = ..., cost_data: _Optional[_Union[CostData, _Mapping]] = ..., error: _Optional[_Union[ResourceError, _Mapping]] = ...) -> None: ...

class CostData(_message.Message):
    __slots__ = ("actual_cost", "projected_cost", "estimate", "dry_run_result")
    ACTUAL_COST_FIELD_NUMBER: _ClassVar[int]
    PROJECTED_COST_FIELD_NUMBER: _ClassVar[int]
    ESTIMATE_FIELD_NUMBER: _ClassVar[int]
    DRY_RUN_RESULT_FIELD_NUMBER: _ClassVar[int]
    actual_cost: ActualCostData
    projected_cost: GetProjectedCostResponse
    estimate: EstimateCostResponse
    dry_run_result: DryRunResponse
    def __init__(self, actual_cost: _Optional[_Union[ActualCostData, _Mapping]] = ..., projected_cost: _Optional[_Union[GetProjectedCostResponse, _Mapping]] = ..., estimate: _Optional[_Union[EstimateCostResponse, _Mapping]] = ..., dry_run_result: _Optional[_Union[DryRunResponse, _Mapping]] = ...) -> None: ...

class ActualCostData(_message.Message):
    __slots__ = ("results", "fallback_hint", "next_page_token", "total_count", "billed_coverage")
    RESULTS_FIELD_NUMBER: _ClassVar[int]
    FALLBACK_HINT_FIELD_NUMBER: _ClassVar[int]
    NEXT_PAGE_TOKEN_FIELD_NUMBER: _ClassVar[int]
    TOTAL_COUNT_FIELD_NUMBER: _ClassVar[int]
    BILLED_COVERAGE_FIELD_NUMBER: _ClassVar[int]
    results: _containers.RepeatedCompositeFieldContainer[ActualCostResult]
    fallback_hint: FallbackHint
    next_page_token: str
    total_count: int
    billed_coverage: BilledCoverage
    def __init__(self, results: _Optional[_Iterable[_Union[ActualCostResult, _Mapping]]] = ..., fallback_hint: _Optional[_Union[FallbackHint, str]] = ..., next_page_token: _Optional[str] = ..., total_count: _Optional[int] = ..., billed_coverage: _Optional[_Union[BilledCoverage, _Mapping]] = ...) -> None: ...

class ResourceError(_message.Message):
    __slots__ = ("code", "message", "resource_type_unsupported")
    CODE_FIELD_NUMBER: _ClassVar[int]
    MESSAGE_FIELD_NUMBER: _ClassVar[int]
    RESOURCE_TYPE_UNSUPPORTED_FIELD_NUMBER: _ClassVar[int]
    code: int
    message: str
    resource_type_unsupported: bool
    def __init__(self, code: _Optional[int] = ..., message: _Optional[str] = ..., resource_type_unsupported: _Optional[bool] = ...) -> None: ...

class ResolveResourceTypesRequest(_message.Message):
    __slots__ = ("source_format", "source_types")
    SOURCE_FORMAT_FIELD_NUMBER: _ClassVar[int]
    SOURCE_TYPES_FIELD_NUMBER: _ClassVar[int]
    source_format: _enums_pb2.SourceFormat
    source_types: _containers.RepeatedScalarFieldContainer[str]
    def __init__(self, source_format: _Optional[_Union[_enums_pb2.SourceFormat, str]] = ..., source_types: _Optional[_Iterable[str]] = ...) -> None: ...

class ResolveResourceTypesResponse(_message.Message):
    __slots__ = ("mappings", "expires_at")
    class MappingsEntry(_message.Message):
        __slots__ = ("key", "value")
        KEY_FIELD_NUMBER: _ClassVar[int]
        VALUE_FIELD_NUMBER: _ClassVar[int]
        key: str
        value: ResourceTypeMapping
        def __init__(self, key: _Optional[str] = ..., value: _Optional[_Union[ResourceTypeMapping, _Mapping]] = ...) -> None: ...
    MAPPINGS_FIELD_NUMBER: _ClassVar[int]
    EXPIRES_AT_FIELD_NUMBER: _ClassVar[int]
    mappings: _containers.MessageMap[str, ResourceTypeMapping]
    expires_at: _timestamp_pb2.Timestamp
    def __init__(self, mappings: _Optional[_Mapping[str, ResourceTypeMapping]] = ..., expires_at: _Optional[_Union[datetime.datetime, _timestamp_pb2.Timestamp, _Mapping]] = ...) -> None: ...

class ResourceTypeMapping(_message.Message):
    __slots__ = ("pulumi_token", "supported", "property_mappings")
    class PropertyMappingsEntry(_message.Message):
        __slots__ = ("key", "value")
        KEY_FIELD_NUMBER: _ClassVar[int]
        VALUE_FIELD_NUMBER: _ClassVar[int]
        key: str
        value: str
        def __init__(self, key: _Optional[str] = ..., value: _Optional[str] = ...) -> None: ...
    PULUMI_TOKEN_FIELD_NUMBER: _ClassVar[int]
    SUPPORTED_FIELD_NUMBER: _ClassVar[int]
    PROPERTY_MAPPINGS_FIELD_NUMBER: _ClassVar[int]
    pulumi_token: str
    supported: bool
    property_mappings: _containers.ScalarMap[str, str]
    def __init__(self, pulumi_token: _Optional[str] = ..., supported: _Optional[bool] = ..., property_mappings: _Optional[_Mapping[str, str]] = ...) -> None: ...
