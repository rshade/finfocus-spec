// Message construction helper, re-exported so callers need no direct @bufbuild/protobuf import
export { create } from "@bufbuild/protobuf";

// Generated proto types and services
// In Connect-ES v2, services are generated directly in *_pb.ts files
export * from "./generated/finfocus/v1/enums_pb.js";
export * from "./generated/finfocus/v1/carbon_pb.js";
export * from "./generated/finfocus/v1/budget_pb.js";
export * from "./generated/finfocus/v1/costsource_pb.js";
export * from "./generated/finfocus/v1/focus_pb.js";
export * from "./generated/finfocus/v1/registry_pb.js";
export * from "./generated/finfocus/v1/usage_pb.js";
export * from "./generated/finfocus/v1/allocation_pb.js";
export * from "./generated/finfocus/v1/supplemental_pb.js";
export * from "./generated/finfocus/v1/support_lifecycle_pb.js";
export * from "./generated/finfocus/v1/license_entitlement_pb.js";
export * from "./generated/finfocus/v1/vulnerability_pb.js";
export * from "./generated/finfocus/v1/policy_source_pb.js";
export * from "./generated/finfocus/v1/ownership_pb.js";
export * from "./generated/finfocus/v1/unit_metric_pb.js";
export * from "./generated/finfocus/v1/scoped_cost_pb.js";
export * from "./generated/finfocus/v1/cost_event_pb.js";
export * from "./generated/finfocus/v1/scoring_pb.js";
export * from "./generated/finfocus/v1/parse_pb.js";

// Error handling - our custom ValidationError takes precedence
export { ValidationError } from "./errors/validation-error.js";

// Client implementations
export { CostSourceClient, CostSourceClientConfig } from "./clients/cost-source.js";
export { RegistryClient, ObservabilityClient, ClientConfig } from "./clients/auxiliary.js";
export { UsageSourceClient } from "./clients/usage-source.js";
export { AllocatorClient } from "./clients/allocator.js";
export { SupplementalDatasetClient } from "./clients/supplemental-dataset.js";
export { SupportLifecycleSourceClient } from "./clients/support-lifecycle-source.js";
export { LicenseEntitlementSourceClient } from "./clients/license-entitlement-source.js";
export { VulnerabilitySourceClient } from "./clients/vulnerability-source.js";
export { PolicySourceClient } from "./clients/policy-source.js";
export { OwnershipSourceClient } from "./clients/ownership-source.js";
export { UnitMetricSourceClient } from "./clients/unit-metric-source.js";
export { ScopedCostSourceClient } from "./clients/scoped-cost-source.js";
export { CostEventSourceClient, compareCostEvents } from "./clients/cost-event-source.js";
export {
  RecommendationScorerClient,
  parseScorerLimits,
  isBatchTooLarge,
  SCORER_MAX_BATCH_SIZE_KEY,
  SCORER_SUPPORTED_SIGNALS_KEY,
  BATCH_TOO_LARGE_REASON,
  SCORER_ERROR_DOMAIN,
  LIFECYCLE_SOURCE_ERROR_DOMAIN,
  VULNERABILITY_SOURCE_ERROR_DOMAIN,
  POLICY_SOURCE_ERROR_DOMAIN,
} from "./clients/recommendation-scorer.js";
export type { ScorerLimits } from "./clients/recommendation-scorer.js";

export {
  CostParseClient,
  parseParseLimits,
  PARSE_FORMATS_KEY,
  PARSE_INPUT_MODES_KEY,
  PARSE_MAX_INPUT_BYTES_KEY,
  PARSE_ERROR_DOMAIN,
  UNSUPPORTED_FORMAT_REASON,
  UNSUPPORTED_INPUT_MODE_REASON,
} from "./clients/cost-parse.js";
export type { ParseLimits } from "./clients/cost-parse.js";
export {
  PLAN_FORMAT_TERRAFORM_PLAN,
  PLAN_FORMAT_OPENTOFU_PLAN,
  PLAN_FORMAT_CLOUDFORMATION_CHANGESET,
  MAX_PLAN_ADDRESS_BYTES,
  MAX_CLOUDFORMATION_LOGICAL_ID_BYTES,
  isCanonicalPlanFormat,
  sourceFormatForPlan,
  mapTerraformPlanActions,
  mapCloudFormationChange,
  mapPlanChange,
  validPlanSourceId,
  validatePlanResources,
} from "./utils/plan-format.js";
export type { PlanResourceRef } from "./utils/plan-format.js";

// Builder patterns
export { ResourceDescriptorBuilder } from "./builders/resource-descriptor.js";
export { RecommendationFilterBuilder } from "./builders/recommendation-filter.js";
export { FocusRecordBuilder } from "./builders/focus-record.js";
export {
  ContractCommitmentBuilder,
  formatContractApplied,
  type ContractAppliedElement,
} from "./builders/contract-commitment.js";
export { BillingPeriodBuilder, InvoiceDetailBuilder } from "./builders/invoice-datasets.js";
export { SupportLifecycleBuilder } from "./builders/support-lifecycle.js";
export { AnomalyActionBuilder } from "./builders/anomaly-action.js";

// Utilities
export { actualCostIterator, recommendationsIterator } from "./utils/pagination.js";
export { finfocusJsonRegistry } from "./utils/json-registry.js";
export {
  POLICY_EVALUATION_TYPE_URL,
  packPolicyEvaluation,
  packedPolicyEvaluationError,
  scorerCacheHintSeconds,
  unpackPolicyEvaluation,
} from "./utils/policy-context.js";
export { advertisesResource, advertisesResourceType, matchResourceTypePattern } from "./utils/supported-resources.js";
export { actualCostProvenance, isValidCostProvenance, impactMetricProvenance, isImpactOnly } from "./utils/cost-provenance.js";
export {
  keepableBilledDays,
  shouldReplaceActualCost,
  validateBilledCoverage,
  validateBilledCoveragePages,
} from "./utils/billed-coverage.js";
export type { BilledDay } from "./utils/billed-coverage.js";
export { validateCompleteSplitCharges, validateSplitCharges } from "./utils/split-charge.js";
export {
  nextSupportTransition,
  mergeSupportLifecycle,
  supportPhaseAt,
  supportPhaseMismatch,
  timeToEndOfLife,
} from "./utils/support-lifecycle.js";
export type { SupportPhaseMismatchResult, SupportTransition } from "./utils/support-lifecycle.js";
export {
  DEFAULT_MAX_BATCH_SIZE,
  MAX_BATCH_SIZE,
  DEFAULT_MAX_SOURCE_TYPES,
  MAX_SOURCE_TYPES,
  isBatchSupported,
} from "./utils/batch.js";
export {
  getAllUsageProfiles,
  isValidUsageProfile,
  parseUsageProfile,
  usageProfileString,
  normalizeUsageProfile,
  defaultMonthlyHours,
} from "./utils/usage-profile.js";
export {
  SUBJECT_CLUSTER,
  SUBJECT_NAMESPACE,
  SUBJECT_CONTROLLER_KIND,
  SUBJECT_CONTROLLER,
  SUBJECT_POD,
  SUBJECT_NODE,
  SUBJECT_KIND,
  SUBJECT_LABEL_PREFIX,
  KIND_WORKLOAD,
  KIND_NODE,
  KIND_IDLE,
  KIND_CLUSTER,
  METRIC_GPU_REQUEST,
  METRIC_GPU_USAGE,
  METRIC_GPU_ALLOCATABLE,
  METRIC_TOKENS_INPUT,
  METRIC_TOKENS_OUTPUT,
  METRIC_TOKENS_CACHED,
  UNIT_GPU,
  UNIT_GPU_HOURS,
  UNIT_TOKENS,
  METRIC_CPU_REQUEST,
  METRIC_MEM_REQUEST,
  METRIC_CPU_ALLOCATABLE,
  METRIC_MEM_ALLOCATABLE,
  METRIC_CPU_USAGE,
  METRIC_MEM_USAGE,
  UNIT_CORE,
  UNIT_GIB,
  UNIT_CORE_HOURS,
  UNIT_GIB_HOURS,
} from "./utils/usage-subjects.js";
export * from "./utils/inference.js";

export { newUnitCost, newSciMetric, validateUnitEconomics } from "./builders/unit-economics.js";
