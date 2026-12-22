from google.protobuf.internal import enum_type_wrapper as _enum_type_wrapper
from google.protobuf import descriptor as _descriptor
from typing import ClassVar as _ClassVar

DESCRIPTOR: _descriptor.FileDescriptor

class FocusServiceCategory(int, metaclass=_enum_type_wrapper.EnumTypeWrapper):
    __slots__ = ()
    FOCUS_SERVICE_CATEGORY_UNSPECIFIED: _ClassVar[FocusServiceCategory]
    FOCUS_SERVICE_CATEGORY_COMPUTE: _ClassVar[FocusServiceCategory]
    FOCUS_SERVICE_CATEGORY_STORAGE: _ClassVar[FocusServiceCategory]
    FOCUS_SERVICE_CATEGORY_NETWORK: _ClassVar[FocusServiceCategory]
    FOCUS_SERVICE_CATEGORY_DATABASE: _ClassVar[FocusServiceCategory]
    FOCUS_SERVICE_CATEGORY_ANALYTICS: _ClassVar[FocusServiceCategory]
    FOCUS_SERVICE_CATEGORY_MACHINE_LEARNING: _ClassVar[FocusServiceCategory]
    FOCUS_SERVICE_CATEGORY_MANAGEMENT: _ClassVar[FocusServiceCategory]
    FOCUS_SERVICE_CATEGORY_SECURITY: _ClassVar[FocusServiceCategory]
    FOCUS_SERVICE_CATEGORY_DEVELOPER_TOOLS: _ClassVar[FocusServiceCategory]
    FOCUS_SERVICE_CATEGORY_OTHER: _ClassVar[FocusServiceCategory]

class FocusChargeCategory(int, metaclass=_enum_type_wrapper.EnumTypeWrapper):
    __slots__ = ()
    FOCUS_CHARGE_CATEGORY_UNSPECIFIED: _ClassVar[FocusChargeCategory]
    FOCUS_CHARGE_CATEGORY_USAGE: _ClassVar[FocusChargeCategory]
    FOCUS_CHARGE_CATEGORY_PURCHASE: _ClassVar[FocusChargeCategory]
    FOCUS_CHARGE_CATEGORY_CREDIT: _ClassVar[FocusChargeCategory]
    FOCUS_CHARGE_CATEGORY_TAX: _ClassVar[FocusChargeCategory]
    FOCUS_CHARGE_CATEGORY_REFUND: _ClassVar[FocusChargeCategory]
    FOCUS_CHARGE_CATEGORY_ADJUSTMENT: _ClassVar[FocusChargeCategory]

class FocusPricingCategory(int, metaclass=_enum_type_wrapper.EnumTypeWrapper):
    __slots__ = ()
    FOCUS_PRICING_CATEGORY_UNSPECIFIED: _ClassVar[FocusPricingCategory]
    FOCUS_PRICING_CATEGORY_STANDARD: _ClassVar[FocusPricingCategory]
    FOCUS_PRICING_CATEGORY_COMMITTED: _ClassVar[FocusPricingCategory]
    FOCUS_PRICING_CATEGORY_DYNAMIC: _ClassVar[FocusPricingCategory]
    FOCUS_PRICING_CATEGORY_OTHER: _ClassVar[FocusPricingCategory]

class FocusChargeClass(int, metaclass=_enum_type_wrapper.EnumTypeWrapper):
    __slots__ = ()
    FOCUS_CHARGE_CLASS_UNSPECIFIED: _ClassVar[FocusChargeClass]
    FOCUS_CHARGE_CLASS_REGULAR: _ClassVar[FocusChargeClass]
    FOCUS_CHARGE_CLASS_CORRECTION: _ClassVar[FocusChargeClass]

class FocusChargeFrequency(int, metaclass=_enum_type_wrapper.EnumTypeWrapper):
    __slots__ = ()
    FOCUS_CHARGE_FREQUENCY_UNSPECIFIED: _ClassVar[FocusChargeFrequency]
    FOCUS_CHARGE_FREQUENCY_ONE_TIME: _ClassVar[FocusChargeFrequency]
    FOCUS_CHARGE_FREQUENCY_RECURRING: _ClassVar[FocusChargeFrequency]
    FOCUS_CHARGE_FREQUENCY_USAGE_BASED: _ClassVar[FocusChargeFrequency]

class FocusCommitmentDiscountCategory(int, metaclass=_enum_type_wrapper.EnumTypeWrapper):
    __slots__ = ()
    FOCUS_COMMITMENT_DISCOUNT_CATEGORY_UNSPECIFIED: _ClassVar[FocusCommitmentDiscountCategory]
    FOCUS_COMMITMENT_DISCOUNT_CATEGORY_SPEND: _ClassVar[FocusCommitmentDiscountCategory]
    FOCUS_COMMITMENT_DISCOUNT_CATEGORY_USAGE: _ClassVar[FocusCommitmentDiscountCategory]

class FocusCommitmentDiscountStatus(int, metaclass=_enum_type_wrapper.EnumTypeWrapper):
    __slots__ = ()
    FOCUS_COMMITMENT_DISCOUNT_STATUS_UNSPECIFIED: _ClassVar[FocusCommitmentDiscountStatus]
    FOCUS_COMMITMENT_DISCOUNT_STATUS_USED: _ClassVar[FocusCommitmentDiscountStatus]
    FOCUS_COMMITMENT_DISCOUNT_STATUS_UNUSED: _ClassVar[FocusCommitmentDiscountStatus]

class FocusCapacityReservationStatus(int, metaclass=_enum_type_wrapper.EnumTypeWrapper):
    __slots__ = ()
    FOCUS_CAPACITY_RESERVATION_STATUS_UNSPECIFIED: _ClassVar[FocusCapacityReservationStatus]
    FOCUS_CAPACITY_RESERVATION_STATUS_USED: _ClassVar[FocusCapacityReservationStatus]
    FOCUS_CAPACITY_RESERVATION_STATUS_UNUSED: _ClassVar[FocusCapacityReservationStatus]

class FieldSupportStatus(int, metaclass=_enum_type_wrapper.EnumTypeWrapper):
    __slots__ = ()
    FIELD_SUPPORT_STATUS_UNSPECIFIED: _ClassVar[FieldSupportStatus]
    FIELD_SUPPORT_STATUS_SUPPORTED: _ClassVar[FieldSupportStatus]
    FIELD_SUPPORT_STATUS_UNSUPPORTED: _ClassVar[FieldSupportStatus]
    FIELD_SUPPORT_STATUS_CONDITIONAL: _ClassVar[FieldSupportStatus]
    FIELD_SUPPORT_STATUS_DYNAMIC: _ClassVar[FieldSupportStatus]

class GrowthType(int, metaclass=_enum_type_wrapper.EnumTypeWrapper):
    __slots__ = ()
    GROWTH_TYPE_UNSPECIFIED: _ClassVar[GrowthType]
    GROWTH_TYPE_NONE: _ClassVar[GrowthType]
    GROWTH_TYPE_LINEAR: _ClassVar[GrowthType]
    GROWTH_TYPE_EXPONENTIAL: _ClassVar[GrowthType]

class RecommendationReason(int, metaclass=_enum_type_wrapper.EnumTypeWrapper):
    __slots__ = ()
    RECOMMENDATION_REASON_UNSPECIFIED: _ClassVar[RecommendationReason]
    RECOMMENDATION_REASON_OVER_PROVISIONED: _ClassVar[RecommendationReason]
    RECOMMENDATION_REASON_UNDER_PROVISIONED: _ClassVar[RecommendationReason]
    RECOMMENDATION_REASON_IDLE: _ClassVar[RecommendationReason]
    RECOMMENDATION_REASON_REDUNDANT: _ClassVar[RecommendationReason]
    RECOMMENDATION_REASON_OBSOLETE_GENERATION: _ClassVar[RecommendationReason]

class PluginCapability(int, metaclass=_enum_type_wrapper.EnumTypeWrapper):
    __slots__ = ()
    PLUGIN_CAPABILITY_UNSPECIFIED: _ClassVar[PluginCapability]
    PLUGIN_CAPABILITY_PROJECTED_COSTS: _ClassVar[PluginCapability]
    PLUGIN_CAPABILITY_ACTUAL_COSTS: _ClassVar[PluginCapability]
    PLUGIN_CAPABILITY_CARBON: _ClassVar[PluginCapability]
    PLUGIN_CAPABILITY_RECOMMENDATIONS: _ClassVar[PluginCapability]
    PLUGIN_CAPABILITY_DRY_RUN: _ClassVar[PluginCapability]
    PLUGIN_CAPABILITY_BUDGETS: _ClassVar[PluginCapability]
    PLUGIN_CAPABILITY_ENERGY: _ClassVar[PluginCapability]
    PLUGIN_CAPABILITY_WATER: _ClassVar[PluginCapability]
    PLUGIN_CAPABILITY_PRICING_SPEC: _ClassVar[PluginCapability]
    PLUGIN_CAPABILITY_ESTIMATE_COST: _ClassVar[PluginCapability]
    PLUGIN_CAPABILITY_DISMISS_RECOMMENDATIONS: _ClassVar[PluginCapability]
    PLUGIN_CAPABILITY_BATCH_COST: _ClassVar[PluginCapability]
    PLUGIN_CAPABILITY_RESOLVE_RESOURCE_TYPES: _ClassVar[PluginCapability]
    PLUGIN_CAPABILITY_USAGE_STATS: _ClassVar[PluginCapability]
    PLUGIN_CAPABILITY_ALLOCATION: _ClassVar[PluginCapability]
    PLUGIN_CAPABILITY_CONTRACT_COMMITMENTS: _ClassVar[PluginCapability]
    PLUGIN_CAPABILITY_INVOICE_DATA: _ClassVar[PluginCapability]
    PLUGIN_CAPABILITY_RECOMMENDATION_SCORING: _ClassVar[PluginCapability]
    PLUGIN_CAPABILITY_COST_PARSE: _ClassVar[PluginCapability]
    PLUGIN_CAPABILITY_HISTORICAL_CARBON: _ClassVar[PluginCapability]
    PLUGIN_CAPABILITY_LIFECYCLE_SOURCE: _ClassVar[PluginCapability]
    PLUGIN_CAPABILITY_LICENSE_ENTITLEMENTS: _ClassVar[PluginCapability]
    PLUGIN_CAPABILITY_VULNERABILITY_SOURCE: _ClassVar[PluginCapability]
    PLUGIN_CAPABILITY_POLICY_SOURCE: _ClassVar[PluginCapability]
    PLUGIN_CAPABILITY_RECOMMENDATION_HISTORY: _ClassVar[PluginCapability]
    PLUGIN_CAPABILITY_COST_EVENT_SOURCE: _ClassVar[PluginCapability]
    PLUGIN_CAPABILITY_OWNERSHIP_SOURCE: _ClassVar[PluginCapability]
    PLUGIN_CAPABILITY_SKU_PRICES: _ClassVar[PluginCapability]
    PLUGIN_CAPABILITY_UNIT_METRIC_SOURCE: _ClassVar[PluginCapability]
    PLUGIN_CAPABILITY_SCOPED_COST_SOURCE: _ClassVar[PluginCapability]

class SupportPhase(int, metaclass=_enum_type_wrapper.EnumTypeWrapper):
    __slots__ = ()
    SUPPORT_PHASE_UNSPECIFIED: _ClassVar[SupportPhase]
    SUPPORT_PHASE_STANDARD: _ClassVar[SupportPhase]
    SUPPORT_PHASE_EXTENDED: _ClassVar[SupportPhase]
    SUPPORT_PHASE_END_OF_LIFE: _ClassVar[SupportPhase]

class LicenseModel(int, metaclass=_enum_type_wrapper.EnumTypeWrapper):
    __slots__ = ()
    LICENSE_MODEL_UNSPECIFIED: _ClassVar[LicenseModel]
    LICENSE_MODEL_INCLUDED: _ClassVar[LicenseModel]
    LICENSE_MODEL_BRING_YOUR_OWN: _ClassVar[LicenseModel]
    LICENSE_MODEL_NONE: _ClassVar[LicenseModel]

class LicenseMetric(int, metaclass=_enum_type_wrapper.EnumTypeWrapper):
    __slots__ = ()
    LICENSE_METRIC_UNSPECIFIED: _ClassVar[LicenseMetric]
    LICENSE_METRIC_CORE: _ClassVar[LicenseMetric]
    LICENSE_METRIC_PROCESSOR: _ClassVar[LicenseMetric]
    LICENSE_METRIC_USER: _ClassVar[LicenseMetric]
    LICENSE_METRIC_DEVICE: _ClassVar[LicenseMetric]
    LICENSE_METRIC_OTHER: _ClassVar[LicenseMetric]

class UsageProfile(int, metaclass=_enum_type_wrapper.EnumTypeWrapper):
    __slots__ = ()
    USAGE_PROFILE_UNSPECIFIED: _ClassVar[UsageProfile]
    USAGE_PROFILE_PROD: _ClassVar[UsageProfile]
    USAGE_PROFILE_DEV: _ClassVar[UsageProfile]
    USAGE_PROFILE_BURST: _ClassVar[UsageProfile]

class SourceFormat(int, metaclass=_enum_type_wrapper.EnumTypeWrapper):
    __slots__ = ()
    SOURCE_FORMAT_UNSPECIFIED: _ClassVar[SourceFormat]
    SOURCE_FORMAT_TERRAFORM: _ClassVar[SourceFormat]
    SOURCE_FORMAT_CLOUDFORMATION: _ClassVar[SourceFormat]

class LineageNodeType(int, metaclass=_enum_type_wrapper.EnumTypeWrapper):
    __slots__ = ()
    LINEAGE_NODE_TYPE_UNSPECIFIED: _ClassVar[LineageNodeType]
    LINEAGE_NODE_TYPE_ORGANIZATION: _ClassVar[LineageNodeType]
    LINEAGE_NODE_TYPE_ORGANIZATIONAL_UNIT: _ClassVar[LineageNodeType]
    LINEAGE_NODE_TYPE_BILLING_ACCOUNT: _ClassVar[LineageNodeType]
    LINEAGE_NODE_TYPE_SUB_ACCOUNT: _ClassVar[LineageNodeType]
    LINEAGE_NODE_TYPE_RESOURCE_GROUP: _ClassVar[LineageNodeType]
    LINEAGE_NODE_TYPE_RESOURCE: _ClassVar[LineageNodeType]
    LINEAGE_NODE_TYPE_CUSTOM: _ClassVar[LineageNodeType]

class CostQueryType(int, metaclass=_enum_type_wrapper.EnumTypeWrapper):
    __slots__ = ()
    COST_QUERY_TYPE_UNSPECIFIED: _ClassVar[CostQueryType]
    COST_QUERY_TYPE_ESTIMATE: _ClassVar[CostQueryType]
    COST_QUERY_TYPE_ACTUAL: _ClassVar[CostQueryType]
    COST_QUERY_TYPE_PROJECTED: _ClassVar[CostQueryType]
FOCUS_SERVICE_CATEGORY_UNSPECIFIED: FocusServiceCategory
FOCUS_SERVICE_CATEGORY_COMPUTE: FocusServiceCategory
FOCUS_SERVICE_CATEGORY_STORAGE: FocusServiceCategory
FOCUS_SERVICE_CATEGORY_NETWORK: FocusServiceCategory
FOCUS_SERVICE_CATEGORY_DATABASE: FocusServiceCategory
FOCUS_SERVICE_CATEGORY_ANALYTICS: FocusServiceCategory
FOCUS_SERVICE_CATEGORY_MACHINE_LEARNING: FocusServiceCategory
FOCUS_SERVICE_CATEGORY_MANAGEMENT: FocusServiceCategory
FOCUS_SERVICE_CATEGORY_SECURITY: FocusServiceCategory
FOCUS_SERVICE_CATEGORY_DEVELOPER_TOOLS: FocusServiceCategory
FOCUS_SERVICE_CATEGORY_OTHER: FocusServiceCategory
FOCUS_CHARGE_CATEGORY_UNSPECIFIED: FocusChargeCategory
FOCUS_CHARGE_CATEGORY_USAGE: FocusChargeCategory
FOCUS_CHARGE_CATEGORY_PURCHASE: FocusChargeCategory
FOCUS_CHARGE_CATEGORY_CREDIT: FocusChargeCategory
FOCUS_CHARGE_CATEGORY_TAX: FocusChargeCategory
FOCUS_CHARGE_CATEGORY_REFUND: FocusChargeCategory
FOCUS_CHARGE_CATEGORY_ADJUSTMENT: FocusChargeCategory
FOCUS_PRICING_CATEGORY_UNSPECIFIED: FocusPricingCategory
FOCUS_PRICING_CATEGORY_STANDARD: FocusPricingCategory
FOCUS_PRICING_CATEGORY_COMMITTED: FocusPricingCategory
FOCUS_PRICING_CATEGORY_DYNAMIC: FocusPricingCategory
FOCUS_PRICING_CATEGORY_OTHER: FocusPricingCategory
FOCUS_CHARGE_CLASS_UNSPECIFIED: FocusChargeClass
FOCUS_CHARGE_CLASS_REGULAR: FocusChargeClass
FOCUS_CHARGE_CLASS_CORRECTION: FocusChargeClass
FOCUS_CHARGE_FREQUENCY_UNSPECIFIED: FocusChargeFrequency
FOCUS_CHARGE_FREQUENCY_ONE_TIME: FocusChargeFrequency
FOCUS_CHARGE_FREQUENCY_RECURRING: FocusChargeFrequency
FOCUS_CHARGE_FREQUENCY_USAGE_BASED: FocusChargeFrequency
FOCUS_COMMITMENT_DISCOUNT_CATEGORY_UNSPECIFIED: FocusCommitmentDiscountCategory
FOCUS_COMMITMENT_DISCOUNT_CATEGORY_SPEND: FocusCommitmentDiscountCategory
FOCUS_COMMITMENT_DISCOUNT_CATEGORY_USAGE: FocusCommitmentDiscountCategory
FOCUS_COMMITMENT_DISCOUNT_STATUS_UNSPECIFIED: FocusCommitmentDiscountStatus
FOCUS_COMMITMENT_DISCOUNT_STATUS_USED: FocusCommitmentDiscountStatus
FOCUS_COMMITMENT_DISCOUNT_STATUS_UNUSED: FocusCommitmentDiscountStatus
FOCUS_CAPACITY_RESERVATION_STATUS_UNSPECIFIED: FocusCapacityReservationStatus
FOCUS_CAPACITY_RESERVATION_STATUS_USED: FocusCapacityReservationStatus
FOCUS_CAPACITY_RESERVATION_STATUS_UNUSED: FocusCapacityReservationStatus
FIELD_SUPPORT_STATUS_UNSPECIFIED: FieldSupportStatus
FIELD_SUPPORT_STATUS_SUPPORTED: FieldSupportStatus
FIELD_SUPPORT_STATUS_UNSUPPORTED: FieldSupportStatus
FIELD_SUPPORT_STATUS_CONDITIONAL: FieldSupportStatus
FIELD_SUPPORT_STATUS_DYNAMIC: FieldSupportStatus
GROWTH_TYPE_UNSPECIFIED: GrowthType
GROWTH_TYPE_NONE: GrowthType
GROWTH_TYPE_LINEAR: GrowthType
GROWTH_TYPE_EXPONENTIAL: GrowthType
RECOMMENDATION_REASON_UNSPECIFIED: RecommendationReason
RECOMMENDATION_REASON_OVER_PROVISIONED: RecommendationReason
RECOMMENDATION_REASON_UNDER_PROVISIONED: RecommendationReason
RECOMMENDATION_REASON_IDLE: RecommendationReason
RECOMMENDATION_REASON_REDUNDANT: RecommendationReason
RECOMMENDATION_REASON_OBSOLETE_GENERATION: RecommendationReason
PLUGIN_CAPABILITY_UNSPECIFIED: PluginCapability
PLUGIN_CAPABILITY_PROJECTED_COSTS: PluginCapability
PLUGIN_CAPABILITY_ACTUAL_COSTS: PluginCapability
PLUGIN_CAPABILITY_CARBON: PluginCapability
PLUGIN_CAPABILITY_RECOMMENDATIONS: PluginCapability
PLUGIN_CAPABILITY_DRY_RUN: PluginCapability
PLUGIN_CAPABILITY_BUDGETS: PluginCapability
PLUGIN_CAPABILITY_ENERGY: PluginCapability
PLUGIN_CAPABILITY_WATER: PluginCapability
PLUGIN_CAPABILITY_PRICING_SPEC: PluginCapability
PLUGIN_CAPABILITY_ESTIMATE_COST: PluginCapability
PLUGIN_CAPABILITY_DISMISS_RECOMMENDATIONS: PluginCapability
PLUGIN_CAPABILITY_BATCH_COST: PluginCapability
PLUGIN_CAPABILITY_RESOLVE_RESOURCE_TYPES: PluginCapability
PLUGIN_CAPABILITY_USAGE_STATS: PluginCapability
PLUGIN_CAPABILITY_ALLOCATION: PluginCapability
PLUGIN_CAPABILITY_CONTRACT_COMMITMENTS: PluginCapability
PLUGIN_CAPABILITY_INVOICE_DATA: PluginCapability
PLUGIN_CAPABILITY_RECOMMENDATION_SCORING: PluginCapability
PLUGIN_CAPABILITY_COST_PARSE: PluginCapability
PLUGIN_CAPABILITY_HISTORICAL_CARBON: PluginCapability
PLUGIN_CAPABILITY_LIFECYCLE_SOURCE: PluginCapability
PLUGIN_CAPABILITY_LICENSE_ENTITLEMENTS: PluginCapability
PLUGIN_CAPABILITY_VULNERABILITY_SOURCE: PluginCapability
PLUGIN_CAPABILITY_POLICY_SOURCE: PluginCapability
PLUGIN_CAPABILITY_RECOMMENDATION_HISTORY: PluginCapability
PLUGIN_CAPABILITY_COST_EVENT_SOURCE: PluginCapability
PLUGIN_CAPABILITY_OWNERSHIP_SOURCE: PluginCapability
PLUGIN_CAPABILITY_SKU_PRICES: PluginCapability
PLUGIN_CAPABILITY_UNIT_METRIC_SOURCE: PluginCapability
PLUGIN_CAPABILITY_SCOPED_COST_SOURCE: PluginCapability
SUPPORT_PHASE_UNSPECIFIED: SupportPhase
SUPPORT_PHASE_STANDARD: SupportPhase
SUPPORT_PHASE_EXTENDED: SupportPhase
SUPPORT_PHASE_END_OF_LIFE: SupportPhase
LICENSE_MODEL_UNSPECIFIED: LicenseModel
LICENSE_MODEL_INCLUDED: LicenseModel
LICENSE_MODEL_BRING_YOUR_OWN: LicenseModel
LICENSE_MODEL_NONE: LicenseModel
LICENSE_METRIC_UNSPECIFIED: LicenseMetric
LICENSE_METRIC_CORE: LicenseMetric
LICENSE_METRIC_PROCESSOR: LicenseMetric
LICENSE_METRIC_USER: LicenseMetric
LICENSE_METRIC_DEVICE: LicenseMetric
LICENSE_METRIC_OTHER: LicenseMetric
USAGE_PROFILE_UNSPECIFIED: UsageProfile
USAGE_PROFILE_PROD: UsageProfile
USAGE_PROFILE_DEV: UsageProfile
USAGE_PROFILE_BURST: UsageProfile
SOURCE_FORMAT_UNSPECIFIED: SourceFormat
SOURCE_FORMAT_TERRAFORM: SourceFormat
SOURCE_FORMAT_CLOUDFORMATION: SourceFormat
LINEAGE_NODE_TYPE_UNSPECIFIED: LineageNodeType
LINEAGE_NODE_TYPE_ORGANIZATION: LineageNodeType
LINEAGE_NODE_TYPE_ORGANIZATIONAL_UNIT: LineageNodeType
LINEAGE_NODE_TYPE_BILLING_ACCOUNT: LineageNodeType
LINEAGE_NODE_TYPE_SUB_ACCOUNT: LineageNodeType
LINEAGE_NODE_TYPE_RESOURCE_GROUP: LineageNodeType
LINEAGE_NODE_TYPE_RESOURCE: LineageNodeType
LINEAGE_NODE_TYPE_CUSTOM: LineageNodeType
COST_QUERY_TYPE_UNSPECIFIED: CostQueryType
COST_QUERY_TYPE_ESTIMATE: CostQueryType
COST_QUERY_TYPE_ACTUAL: CostQueryType
COST_QUERY_TYPE_PROJECTED: CostQueryType
