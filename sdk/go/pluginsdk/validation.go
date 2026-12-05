// Package pluginsdk provides a development SDK for FinFocus plugins.
//
// # Request Validation
//
// This package provides lightweight request validation for plugin implementations.
// For comprehensive contract testing with detailed error reporting, see sdk/go/testing/contract.go.
//
// Key differences:
//   - pluginsdk: Simple errors, minimal dependencies, optimized for plugin defense-in-depth
//   - testing/contract: Rich error context, comprehensive rules, designed for test suites
//
// # Usage
//
// Validate requests at plugin entry points:
//
//	func (s *MyPlugin) GetProjectedCost(ctx context.Context, req *pb.GetProjectedCostRequest) (*pb.GetProjectedCostResponse, error) {
//	    if err := pluginsdk.ValidateProjectedCostRequest(req); err != nil {
//	        return nil, status.Error(codes.InvalidArgument, err.Error())
//	    }
//	    // Process valid request...
//	}
//
// # Performance
//
// Validation is optimized for performance:
//   - Zero allocations on the happy path (valid request returns nil)
//   - Error paths allocate only for the error message
//   - Target: <100ns execution time for valid requests
package pluginsdk

import (
	"errors"
	"fmt"
	"math"
	"unicode/utf8"

	pbc "github.com/rshade/finfocus-spec/sdk/go/proto/finfocus/v1"
	plugintesting "github.com/rshade/finfocus-spec/sdk/go/testing"
)

// Validation error messages for GetProjectedCostRequest.
var (
	ErrProjectedCostRequestNil        = errors.New("request is required")
	ErrProjectedCostResourceNil       = errors.New("resource is required")
	ErrProjectedCostProviderEmpty     = errors.New("resource.provider is required")
	ErrProjectedCostResourceTypeEmpty = errors.New("resource.resource_type is required")
	ErrProjectedCostSkuEmpty          = errors.New("resource.sku is required (use mapping helpers)")
	ErrProjectedCostRegionEmpty       = errors.New("resource.region is required (use mapping helpers)")
	ErrUtilizationOutOfRange          = errors.New("utilization_percentage must be between 0.0 and 1.0")
	ErrMetricKindInvalid              = errors.New("invalid metric kind")
)

// Validation error messages for SupportsResponse.
var (
	ErrSupportsResponseNil = errors.New("response is required")
)

// Validation error messages for GetActualCostRequest.
var (
	ErrActualCostRequestNil       = errors.New("request is required")
	ErrActualCostResourceIDEmpty  = errors.New("resource_id is required")
	ErrActualCostStartTimeNil     = errors.New("start_time is required")
	ErrActualCostEndTimeNil       = errors.New("end_time is required")
	ErrActualCostTimeRangeInvalid = errors.New(
		"end_time must be strictly after start_time (equal timestamps not allowed)",
	)
)

// Validation error messages for EstimateCostResponse and GetProjectedCostResponse.
var (
	ErrEstimateCostResponseNil      = errors.New("response is required")
	ErrGetProjectedCostResponseNil  = errors.New("response is required")
	ErrSpotRiskScoreOutOfRange      = errors.New("spot_interruption_risk_score must be between 0.0 and 1.0")
	ErrSpotRiskScoreNaN             = errors.New("spot_interruption_risk_score cannot be NaN or Inf")
	ErrSpotRiskScoreInvalidCategory = errors.New(
		"spot_interruption_risk_score should only be non-zero when pricing_category is DYNAMIC",
	)
	ErrOnDemandEquivalentInvalidValue    = plugintesting.ErrOnDemandEquivalentInvalidValue
	ErrOnDemandEquivalentInvalidCategory = plugintesting.ErrOnDemandEquivalentInvalidCategory
	ErrPredictionIntervalLowerMissing    = errors.New(
		"GetProjectedCostResponse: prediction_interval_upper is set but prediction_interval_lower is missing",
	)
	ErrPredictionIntervalUpperMissing = errors.New(
		"GetProjectedCostResponse: prediction_interval_lower is set but prediction_interval_upper is missing",
	)
)

// Validation error messages for metadata map constraints.
var (
	ErrMetadataTooManyEntries   = errors.New("metadata has too many entries")
	ErrMetadataEmptyKey         = errors.New("metadata contains empty key")
	ErrMetadataKeyTooLong       = errors.New("metadata key exceeds max length")
	ErrMetadataKeyInvalidChar   = errors.New("metadata key contains character outside allowed range (0x21-0x7E)")
	ErrMetadataValueTooLong     = errors.New("metadata value exceeds max length")
	ErrMetadataValueNotUTF8     = errors.New("metadata value is not valid UTF-8")
	ErrMetadataValueControlChar = errors.New("metadata value contains control character")
)

// Validation error messages for cost_breakdown constraints.
var (
	// ErrCostBreakdownTooManyEntries is returned when cost_breakdown exceeds 32 entries.
	ErrCostBreakdownTooManyEntries = errors.New("cost_breakdown has too many entries")
	// ErrCostBreakdownInvalidKey is returned when a component name is not 1-64 bytes
	// of lowercase snake_case ([a-z][a-z0-9_]*).
	ErrCostBreakdownInvalidKey = errors.New("cost_breakdown key is invalid")
	// ErrCostBreakdownInvalidValue is returned when a component value is NaN, infinite, or negative.
	ErrCostBreakdownInvalidValue = errors.New("cost_breakdown value is invalid")
	// ErrCostBreakdownSumMismatch is returned when the components do not sum to
	// cost_per_month within max(0.01, 0.001 * cost_per_month).
	ErrCostBreakdownSumMismatch = errors.New("cost_breakdown does not sum to cost_per_month")
	// ErrCostBreakdownWithDryRun is returned when cost_breakdown is set alongside dry_run_result.
	ErrCostBreakdownWithDryRun = errors.New("cost_breakdown must be empty for dry-run responses")

	// ErrPriceOptionNil is returned when a price_options entry is nil.
	ErrPriceOptionNil = errors.New("price_options entry is nil")
	// ErrPriceOptionInvalidValue is returned when a price option's unit_price,
	// monthly_cost, or upfront_cost is NaN, infinite, or negative, or its
	// savings_fraction is NaN or infinite.
	ErrPriceOptionInvalidValue = errors.New("price_options value is invalid")
	// ErrPriceOptionsWithDryRun is returned when price_options is set alongside dry_run_result.
	ErrPriceOptionsWithDryRun = errors.New("price_options must be empty for dry-run responses")
)

// Region price errors are shared with the conformance suite, so plugin self-validation and
// conformance report the same sentinels.
var (
	// ErrInvalidRegionPrice is returned when a region_prices row breaks a RegionPrice rule.
	ErrInvalidRegionPrice = plugintesting.ErrInvalidRegionPrice
	// ErrRegionPricesWithDryRun is returned when region_prices is set alongside dry_run_result.
	ErrRegionPricesWithDryRun = plugintesting.ErrRegionPricesWithDryRun
)

var (
	// ErrRecommendationSpotInvalidValue is returned when Recommendation.spot_interruption_risk_score is
	// NaN, infinite, negative, or above 1.0.
	ErrRecommendationSpotInvalidValue = plugintesting.ErrRecommendationSpotInvalidValue
	// ErrRecommendationSpotInvalidCategory is returned when Recommendation.spot_interruption_risk_score is
	// non-zero and pricing_category is not DYNAMIC.
	ErrRecommendationSpotInvalidCategory = plugintesting.ErrRecommendationSpotInvalidCategory
)

// spotRiskEpsilon is used for float comparison to handle floating-point representation errors.
// This small value (1e-9) is chosen to be well below the precision typically meaningful
// for risk scores while being large enough to catch representation errors.
const spotRiskEpsilon = 1e-9

// Metadata validation limits.
const (
	// maxMetadataEntries limits map size to bound serialization cost and memory.
	// 32 entries covers known use cases (defaults_applied, estimate_quality, etc.)
	// while preventing unbounded growth from misconfigured plugins.
	maxMetadataEntries = 32
	// maxMetadataKeyLen matches common key-value store limits (e.g., HTTP header names).
	// 64 bytes accommodates namespaced keys like "provider.subsystem.metric_name".
	maxMetadataKeyLen = 64
	// maxMetadataValueLen caps individual values to prevent oversized responses.
	// 1024 bytes allows structured values (comma-separated lists, short JSON)
	// while keeping total response size bounded (32 * 1024 = 32 KiB worst case).
	maxMetadataValueLen = 1024
)

// Cost breakdown validation limits.
const (
	// maxCostBreakdownEntries matches the metadata entry limit.
	maxCostBreakdownEntries = maxMetadataEntries
	// maxCostBreakdownKeyLen matches the metadata key length limit.
	maxCostBreakdownKeyLen = maxMetadataKeyLen
	// costBreakdownAbsTolerance absorbs per-component rounding to cents on small totals.
	costBreakdownAbsTolerance = 0.01
	// costBreakdownRelTolerance (0.1%) absorbs float and upstream rounding on large totals.
	costBreakdownRelTolerance = 0.001
)

// ValidateProjectedCostRequest validates a GetProjectedCostRequest for required fields.
// This function is designed for use in both:
//   - Core: Pre-flight validation before sending requests to plugins
//   - Plugins: Defense-in-depth validation upon receiving requests
//
// Validation order (fail-fast, structural before field values):
//  1. Request nil check
//  2. Resource nil check
//  3. Provider empty check
//  4. ResourceType empty check
//  5. SKU empty check (with mapping helper guidance)
//  6. Region empty check (with mapping helper guidance)
//  7. Global utilization range check (if non-zero)
//  8. Resource-level utilization range check (if provided)
//
// Performance: Zero allocations on the happy path (valid request returns nil).
// Error paths allocate for the error message.
//
// Returns nil if the request is valid, or an error describing the first validation failure.
func ValidateProjectedCostRequest(req *pbc.GetProjectedCostRequest) error {
	if req == nil {
		return ErrProjectedCostRequestNil
	}

	resource := req.GetResource()
	if resource == nil {
		return ErrProjectedCostResourceNil
	}

	if len(resource.GetProvider()) == 0 {
		return ErrProjectedCostProviderEmpty
	}

	if len(resource.GetResourceType()) == 0 {
		return ErrProjectedCostResourceTypeEmpty
	}

	if len(resource.GetSku()) == 0 {
		return ErrProjectedCostSkuEmpty
	}

	if len(resource.GetRegion()) == 0 {
		return ErrProjectedCostRegionEmpty
	}

	// Validate utilization values using centralized helper
	// Global utilization: non-zero values must be valid (protobuf3 default is 0.0)
	if u := req.GetUtilizationPercentage(); u != 0 && !IsUtilizationValid(u) {
		return ErrUtilizationOutOfRange
	}

	// Resource-level utilization: if explicitly set, must be valid
	if resource.UtilizationPercentage != nil && !IsUtilizationValid(resource.GetUtilizationPercentage()) {
		return ErrUtilizationOutOfRange
	}

	return nil
}

// ValidateProjectedCostRequestLenient validates a GetProjectedCostRequest for sparse property scenarios.
// This function is designed for cost diff operations where the request may contain incomplete
// property sets from Pulumi's OldState.Inputs.
//
// Unlike ValidateProjectedCostRequest, this lenient validator:
//   - Does NOT require resource.sku to be non-empty
//   - Does NOT require resource.region to be non-empty
//   - Still validates structural requirements (non-nil request/resource, provider, resource_type)
//
// Use this validator when:
//   - Processing GetProjectedCostRequest for cost diff baseline (old state properties)
//   - The caller may provide sparse property maps from historical resource state
//   - Your plugin can handle or signal missing SKU/region appropriately
//
// After lenient validation passes, plugins MUST:
//   - Check extraction results from mapping helpers (they return "" for missing properties)
//   - Signal missing critical properties via billing_detail rather than returning misleading costs
//   - Document any applied defaults in billing_detail
//
// Validation order (fail-fast):
//  1. Request nil check
//  2. Resource nil check
//  3. Provider empty check
//  4. ResourceType empty check
//  5. Global utilization range check (if non-zero)
//  6. Resource-level utilization range check (if provided)
//
// Performance: Zero allocations on the happy path (valid request returns nil).
// Error paths allocate for the error message.
//
// Example usage:
//
//	func (p *MyPlugin) GetProjectedCost(ctx context.Context, req *pbc.GetProjectedCostRequest) (*pbc.GetProjectedCostResponse, error) {
//	    // Use lenient validation for potential old-state scenarios
//	    if err := pluginsdk.ValidateProjectedCostRequestLenient(req); err != nil {
//	        return nil, status.Error(codes.InvalidArgument, err.Error())
//	    }
//
//	    // Check extraction results - may be empty for sparse properties
//	    sku := mapping.ExtractAWSSKU(req.Resource.Tags)
//	    if sku == "" {
//	        // Signal sparse properties rather than guessing
//	        return &pbc.GetProjectedCostResponse{
//	            CostPerMonth:  0,
//	            Currency:      "USD",
//	            BillingDetail: "SPARSE_PROPERTIES:instanceType|Cannot estimate without SKU",
//	        }, nil
//	    }
//	    // Process with available properties...
//	}
//
// Returns nil if the request is valid, or an error describing the first validation failure.
func ValidateProjectedCostRequestLenient(req *pbc.GetProjectedCostRequest) error {
	if req == nil {
		return ErrProjectedCostRequestNil
	}

	resource := req.GetResource()
	if resource == nil {
		return ErrProjectedCostResourceNil
	}

	if len(resource.GetProvider()) == 0 {
		return ErrProjectedCostProviderEmpty
	}

	if len(resource.GetResourceType()) == 0 {
		return ErrProjectedCostResourceTypeEmpty
	}

	// SKU and region validation intentionally omitted for lenient mode

	// Validate utilization values using centralized helper
	// Global utilization: non-zero values must be valid (protobuf3 default is 0.0)
	if u := req.GetUtilizationPercentage(); u != 0 && !IsUtilizationValid(u) {
		return ErrUtilizationOutOfRange
	}

	// Resource-level utilization: if explicitly set, must be valid
	if resource.UtilizationPercentage != nil && !IsUtilizationValid(resource.GetUtilizationPercentage()) {
		return ErrUtilizationOutOfRange
	}

	return nil
}

// ValidateSupportsResponse validates a SupportsResponse for correctness.
//
// Validation order:
//  1. Response nil check
//  2. Supported metrics validity check
//
// Returns nil if the response is valid, or an error describing the failure.
func ValidateSupportsResponse(res *pbc.SupportsResponse) error {
	if res == nil {
		return ErrSupportsResponseNil
	}

	for _, kind := range res.GetSupportedMetrics() {
		if !IsValidMetricKind(kind) {
			return ErrMetricKindInvalid
		}
	}

	return nil
}

// validMetricKinds contains all valid sustainability metric kinds for zero-allocation validation.
// This follows the pattern established in sdk/go/registry for optimized enum validation.
//
//nolint:gochecknoglobals // Intentional optimization for zero-allocation validation
var validMetricKinds = []pbc.MetricKind{
	pbc.MetricKind_METRIC_KIND_CARBON_FOOTPRINT,
	pbc.MetricKind_METRIC_KIND_ENERGY_CONSUMPTION,
	pbc.MetricKind_METRIC_KIND_WATER_USAGE,
}

// ValidMetricKinds returns all valid sustainability metric kinds.
// The returned slice is shared and must not be modified.
func ValidMetricKinds() []pbc.MetricKind {
	return validMetricKinds
}

// IsValidMetricKind returns true if the MetricKind is a recognized sustainability metric.
// METRIC_KIND_UNSPECIFIED is not in the valid list and returns false.
//
// Performance: Zero allocations, ~5-12 ns/op for small enum sets.
func IsValidMetricKind(kind pbc.MetricKind) bool {
	for _, valid := range validMetricKinds {
		if kind == valid {
			return true
		}
	}
	return false
}

// ValidateActualCostRequest validates a GetActualCostRequest for required fields.
// This function is designed for use in both:
//   - Core: Pre-flight validation before sending requests to plugins
//   - Plugins: Defense-in-depth validation upon receiving requests
//
// Validation order (fail-fast):
//  1. Request nil check
//  2. ResourceId empty check
//  3. StartTime nil check
//  4. EndTime nil check
//  5. TimeRange validation (EndTime must be after StartTime)
//  6. Resource descriptor, only when set: ValidateResourceDescriptor (lengths, tag
//     limits, MaxAttributesBytes). Its gRPC InvalidArgument error is returned as is.
//
// Performance: Zero allocations on the happy path (valid request returns nil),
// including a descriptor without attributes. Attributes add the one proto.Size
// allocation. Error paths allocate for the error message.
//
// Returns nil if the request is valid, or an error describing the first validation failure.
func ValidateActualCostRequest(req *pbc.GetActualCostRequest) error {
	if req == nil {
		return ErrActualCostRequestNil
	}

	if len(req.GetResourceId()) == 0 {
		return ErrActualCostResourceIDEmpty
	}

	startTime := req.GetStart()
	if startTime == nil {
		return ErrActualCostStartTimeNil
	}

	endTime := req.GetEnd()
	if endTime == nil {
		return ErrActualCostEndTimeNil
	}

	// Compare timestamps: end must be strictly after start
	// Using AsTime() for accurate comparison including nanoseconds
	if !endTime.AsTime().After(startTime.AsTime()) {
		return ErrActualCostTimeRangeInvalid
	}

	if resource := req.GetResource(); resource != nil {
		return ValidateResourceDescriptor(resource)
	}

	return nil
}

// validateSpotRiskScore validates the spot_interruption_risk_score field.
// Returns nil if score is effectively 0.0 (proto3 default) or a valid non-zero value.
//
// Validation checks (fail-fast):
//  1. NaN/Inf check (always performed for safety)
//  2. Fast path: skip further validation if score is effectively zero
//  3. Range check [0.0, 1.0] with epsilon tolerance
//  4. Semantic check: score > 0 requires DYNAMIC pricing category
//
// Float Comparison: Uses epsilon tolerance (1e-9) to handle floating-point representation
// errors that may occur from arithmetic operations.
//
// Performance: Zero allocations on the happy path.
func validateSpotRiskScore(score float64, category pbc.FocusPricingCategory) error {
	// Check for invalid float values first (NaN/Inf are more severe)
	// This check must come before epsilon comparison since NaN comparisons behave unexpectedly
	if math.IsNaN(score) || math.IsInf(score, 0) {
		return fmt.Errorf("%w: got %v", ErrSpotRiskScoreNaN, score)
	}

	// Fast path: proto3 default (or effectively zero) is valid
	// Uses epsilon tolerance to handle floating-point representation errors
	if math.Abs(score) < spotRiskEpsilon {
		return nil
	}

	// Check range: epsilon tolerance only on lower bound (handles float errors near 0)
	// Upper bound is strict 1.0 - probability cannot exceed 100%
	if score < -spotRiskEpsilon || score > 1.0 {
		return fmt.Errorf("%w: got %f", ErrSpotRiskScoreOutOfRange, score)
	}

	// Semantic validation: enforce category/risk consistency
	if category != pbc.FocusPricingCategory_FOCUS_PRICING_CATEGORY_DYNAMIC {
		return fmt.Errorf("%w: got score=%f with category=%s",
			ErrSpotRiskScoreInvalidCategory, score, category.String())
	}

	return nil
}

// validateOnDemandEquivalent accepts absence and delegates the shared rule to
// conformance. A present zero is distinct from absence and must be checked.
func validateOnDemandEquivalent(value *float64, category pbc.FocusPricingCategory) error {
	return plugintesting.ValidateOnDemandEquivalent(value, category)
}

// validateConfidenceLevel validates the confidence_level field if set.
// Returns nil if confidence is nil (not set) or a valid value in range (0.0, 1.0].
func validateConfidenceLevel(confidence *float64) error {
	if confidence == nil {
		return nil
	}

	val := *confidence
	if math.IsNaN(val) || math.IsInf(val, 0) {
		return fmt.Errorf("GetProjectedCostResponse: confidence_level is NaN/Inf: %v", val)
	}
	if val <= 0 || val > 1.0 {
		return fmt.Errorf(
			"GetProjectedCostResponse: confidence_level must be in range (0.0, 1.0], got %f",
			val,
		)
	}
	return nil
}

// validatePredictionInterval validates the prediction interval bounds for consistency.
// This helper reduces cognitive complexity of ValidateGetProjectedCostResponse.
//
// Returns nil if:
//   - Both bounds are unset (valid)
//   - Both bounds are set and satisfy all constraints
//
// Validation checks:
//  1. Both bounds must be present or both absent
//  2. Bounds must be finite (not NaN/Inf)
//  3. Lower bound must be non-negative
//  4. lower <= costPerMonth <= upper
//  5. lower <= upper
func validatePredictionInterval(
	lower, upper *float64,
	costPerMonth float64,
) error {
	lowerSet := lower != nil
	upperSet := upper != nil

	// Check that both bounds are either present or absent
	if lowerSet != upperSet {
		if lowerSet {
			return ErrPredictionIntervalUpperMissing
		}
		return ErrPredictionIntervalLowerMissing
	}

	// If neither bound is set, validation passes
	if !lowerSet {
		return nil
	}

	// Both bounds are set - validate them
	lowerVal := *lower
	upperVal := *upper

	// Validate bounds are finite (type safety before any value checks)
	if math.IsNaN(lowerVal) || math.IsInf(lowerVal, 0) {
		return fmt.Errorf("GetProjectedCostResponse: prediction_interval_lower is NaN/Inf: %v", lowerVal)
	}
	if math.IsNaN(upperVal) || math.IsInf(upperVal, 0) {
		return fmt.Errorf("GetProjectedCostResponse: prediction_interval_upper is NaN/Inf: %v", upperVal)
	}

	// Validate structural validity FIRST (lower <= upper)
	// Structural checks before value constraints ensures consistent error messages
	// regardless of which value constraint would also fail
	if lowerVal > upperVal {
		return fmt.Errorf(
			"GetProjectedCostResponse: prediction_interval_lower (%f) > prediction_interval_upper (%f)",
			lowerVal,
			upperVal,
		)
	}

	// Validate lower bound is non-negative (value constraint after structural)
	if lowerVal < 0 {
		return fmt.Errorf("GetProjectedCostResponse: prediction_interval_lower cannot be negative: %f", lowerVal)
	}

	// Zero-width interval (lower == upper) requires cost_per_month to equal the bounds
	// A zero-width interval [x, x] implies zero uncertainty, meaning the point estimate
	// must exactly match the bounds. This provides clearer error messages for edge cases
	// like [42, 42] with cost=50 instead of a generic "upper < cost" message.
	// This check comes after lower <= upper since zero-width requires lower == upper.
	if lowerVal == upperVal && lowerVal != costPerMonth {
		return fmt.Errorf(
			"GetProjectedCostResponse: zero-width prediction interval [%f, %f] "+
				"requires cost_per_month to equal bounds, got %f",
			lowerVal, upperVal, costPerMonth,
		)
	}

	// Validate cost is within the interval bounds
	if lowerVal > costPerMonth {
		return fmt.Errorf("GetProjectedCostResponse: prediction_interval_lower (%f) > cost_per_month (%f)",
			lowerVal, costPerMonth)
	}
	if upperVal < costPerMonth {
		return fmt.Errorf("GetProjectedCostResponse: prediction_interval_upper (%f) < cost_per_month (%f)",
			upperVal, costPerMonth)
	}

	return nil
}

// ValidateEstimateCostResponse validates an EstimateCostResponse for correctness.
// This function is designed for use in plugins before returning responses.
//
// Validation order (fail-fast):
//  1. Response nil check
//  2. Spot risk score validation (structural + semantic)
//  3. On-demand equivalent validation (if present): finite, non-negative, DYNAMIC only
//  4. price_options validation (if set): no nil entries, finite non-negative
//     prices, finite savings_fraction. Never compared to cost_monthly.
//  5. region_prices rows (if set): region present, finite non-negative prices, ISO 4217 currency.
//     The rows are advisory and never summed into cost_monthly.
//
// Semantic rule enforced: spot_interruption_risk_score must only be non-zero
// when pricing_category is FOCUS_PRICING_CATEGORY_DYNAMIC.
//
// Performance: Zero allocations on the happy path (valid response returns nil).
// Error paths allocate for the error message.
//
// Returns nil if the response is valid, or an error describing the first validation failure.
func ValidateEstimateCostResponse(resp *pbc.EstimateCostResponse) error {
	if resp == nil {
		return ErrEstimateCostResponseNil
	}

	// Return sentinel errors directly (they already contain context)
	if err := validateSpotRiskScore(resp.GetSpotInterruptionRiskScore(), resp.GetPricingCategory()); err != nil {
		return err
	}
	if err := validateOnDemandEquivalent(resp.OnDemandEquivalentMonthlyCost, resp.GetPricingCategory()); err != nil {
		return err
	}

	if len(resp.GetPriceOptions()) > 0 {
		if err := validateEstimatePriceOptions(resp); err != nil {
			return err
		}
	}

	if len(resp.GetRegionPrices()) > 0 {
		if err := validateEstimateRegionPrices(resp); err != nil {
			return err
		}
	}

	//nolint:protogetter // Direct reads keep the no-record path to a few compares (research R7 of spec 609).
	if resp.GetSupportLifecycle() != nil ||
		resp.LicenseModel != pbc.LicenseModel_LICENSE_MODEL_UNSPECIFIED ||
		resp.LicenseIncludedMonthlyCost != nil ||
		resp.BringYourOwnMonthlyCost != nil ||
		len(resp.LicensePublisher)|len(resp.LicenseProduct)|len(resp.LicenseEdition) != 0 {
		return validateEstimateITAM(resp)
	}

	return nil
}

// ValidateGetProjectedCostResponse validates a GetProjectedCostResponse for correctness.
// This function is designed for use in plugins before returning responses.
//
// Validation order (fail-fast):
//  1. Response nil check
//  2. CostPerMonth non-negative check
//  3. Prediction interval consistency (if set)
//  4. Confidence level range validation (if set)
//  5. Spot risk score validation (structural + semantic)
//  6. On-demand equivalent validation (if present): finite, non-negative, DYNAMIC only
//  7. ExpiresAt timestamp validity (if set)
//  8. Metadata map validation (if set): entry count, key length/encoding, value length/UTF-8
//  9. cost_breakdown validation (if set): entry count, key format, finite
//     non-negative values, sum matches cost_per_month within tolerance, empty for dry-run responses
//  10. price_options validation (if set): empty for dry-run responses, no nil entries,
//     finite non-negative prices, finite savings_fraction. Never compared to cost_per_month.
//  11. region_prices rows (if set): empty for dry-run responses, region present, finite
//     non-negative prices, ISO 4217 currency. The rows are advisory and never summed.
//
// Semantic rules enforced:
//   - spot_interruption_risk_score must only be non-zero when pricing_category is FOCUS_PRICING_CATEGORY_DYNAMIC
//   - prediction_interval_lower must be <= cost_per_month
//   - prediction_interval_upper must be >= cost_per_month
//   - prediction_interval_lower must be <= prediction_interval_upper
//   - confidence_level must be in range (0.0, 1.0] if set
//
// Performance: Zero allocations on the happy path (valid response returns nil).
// Error paths allocate for the error message.
//
// Returns nil if the response is valid, or an error describing the first validation failure.
//
//nolint:gocognit // One guard per optional record keeps the no-record path inline (research R7 of spec 609).
func ValidateGetProjectedCostResponse(resp *pbc.GetProjectedCostResponse) error {
	if resp == nil {
		return ErrGetProjectedCostResponseNil
	}

	// Validate cost_per_month is finite and non-negative
	costPerMonth := resp.GetCostPerMonth()
	if math.IsNaN(costPerMonth) || math.IsInf(costPerMonth, 0) {
		return fmt.Errorf("GetProjectedCostResponse: cost_per_month is NaN/Inf: %v", costPerMonth)
	}
	if costPerMonth < 0 {
		return fmt.Errorf("GetProjectedCostResponse: cost_per_month cannot be negative: %f", costPerMonth)
	}

	// Validate prediction interval using extracted helper (reduces cognitive complexity)
	if err := validatePredictionInterval(
		resp.PredictionIntervalLower,
		resp.PredictionIntervalUpper,
		costPerMonth,
	); err != nil {
		return err
	}

	// Validate confidence level if set
	if err := validateConfidenceLevel(resp.ConfidenceLevel); err != nil {
		return err
	}

	// Return sentinel errors directly (they already contain context)
	if err := validateSpotRiskScore(resp.GetSpotInterruptionRiskScore(), resp.GetPricingCategory()); err != nil {
		return err
	}
	if err := validateOnDemandEquivalent(resp.OnDemandEquivalentMonthlyCost, resp.GetPricingCategory()); err != nil {
		return err
	}

	// Validate expires_at timestamp if set
	if ts := resp.GetExpiresAt(); ts != nil {
		if err := ts.CheckValid(); err != nil {
			return fmt.Errorf("GetProjectedCostResponse: expires_at is invalid: %w", err)
		}
	}

	// Validate metadata map constraints
	if err := validateMetadataMap(resp.GetMetadata()); err != nil {
		return fmt.Errorf("GetProjectedCostResponse: %w", err)
	}

	// Guarding here keeps the common no-breakdown path free of a non-inlined call.
	if breakdown := resp.GetCostBreakdown(); len(breakdown) > 0 {
		if err := validateCostBreakdown(breakdown, costPerMonth, resp.GetDryRunResult() != nil); err != nil {
			return fmt.Errorf("GetProjectedCostResponse: %w", err)
		}
	}

	if len(resp.GetPriceOptions()) > 0 {
		if err := validateProjectedPriceOptions(resp); err != nil {
			return err
		}
	}

	if len(resp.GetRegionPrices()) > 0 {
		if err := validateProjectedRegionPrices(resp); err != nil {
			return err
		}
	}

	//nolint:protogetter // Direct reads keep the no-record path to a few compares (research R7 of spec 609).
	if resp.GetSupportLifecycle() != nil ||
		resp.LicenseModel != pbc.LicenseModel_LICENSE_MODEL_UNSPECIFIED ||
		resp.LicenseIncludedMonthlyCost != nil ||
		resp.BringYourOwnMonthlyCost != nil ||
		len(resp.LicensePublisher)|len(resp.LicenseProduct)|len(resp.LicenseEdition) != 0 {
		return validateProjectedITAM(resp)
	}

	return nil
}

// CheckSpotRiskConsistency checks semantic consistency between pricing_category and spot_interruption_risk_score.
// This is a warning-level validation that plugins can use for self-validation.
//
// Returns a slice of warning messages. Empty slice means no issues.
//
// Semantic rules checked:
//  1. spot_interruption_risk_score > 0 requires pricing_category = DYNAMIC
//  2. pricing_category = DYNAMIC with score = 0 may indicate missing risk data
//
// The second check is advisory - zero risk score with DYNAMIC pricing is valid
// (e.g., for dynamic pricing with no interruption risk), but plugins should
// confirm this is intentional rather than a data gap.
func CheckSpotRiskConsistency(category pbc.FocusPricingCategory, score float64) []string {
	var warnings []string

	// Check: non-zero risk score requires DYNAMIC pricing
	if score > spotRiskEpsilon && category != pbc.FocusPricingCategory_FOCUS_PRICING_CATEGORY_DYNAMIC {
		warnings = append(warnings,
			fmt.Sprintf("spot_interruption_risk_score > 0.0 (%.4f) but pricing_category is %s, not DYNAMIC",
				score, category.String()))
	}

	// Check: DYNAMIC pricing with zero risk score may indicate missing data
	// This is advisory - zero risk is valid but unusual for spot/dynamic resources
	if category == pbc.FocusPricingCategory_FOCUS_PRICING_CATEGORY_DYNAMIC &&
		math.Abs(score) < spotRiskEpsilon {
		warnings = append(warnings,
			"pricing_category is DYNAMIC but spot_interruption_risk_score is 0.0 "+
				"(risk data may be unavailable or resource has unusually low interruption risk)")
	}

	return warnings
}

// CheckOnDemandEquivalentConsistency returns advisory warnings about presence
// of the on-demand equivalent. Missing data for DYNAMIC pricing remains valid.
func CheckOnDemandEquivalentConsistency(category pbc.FocusPricingCategory, onDemandMonthlyCost *float64) []string {
	if onDemandMonthlyCost != nil && category != pbc.FocusPricingCategory_FOCUS_PRICING_CATEGORY_DYNAMIC {
		return []string{fmt.Sprintf(
			"on_demand_equivalent_monthly_cost is present with pricing_category %s, not DYNAMIC",
			category.String(),
		)}
	}
	if onDemandMonthlyCost == nil && category == pbc.FocusPricingCategory_FOCUS_PRICING_CATEGORY_DYNAMIC {
		return []string{
			"pricing_category is DYNAMIC but on-demand equivalent unavailable; host cannot show spot savings",
		}
	}
	return nil
}

// validateMetadataMap validates a metadata map for size and content constraints.
//
// Key constraints: printable ASCII only (0x21-0x7E), no spaces. Since only ASCII
// is accepted, len(k) equals the character count. Multi-byte UTF-8 sequences are
// rejected because their individual bytes fall outside the allowed ASCII range.
//
// Value constraints: valid UTF-8, max 1024 bytes. Values must not contain C0
// control characters (0x00-0x1F) or DEL (0x7F). Spaces and multi-byte UTF-8
// are permitted in values.
//
// Limits: max 32 entries, keys 1-64 bytes, values max 1024 bytes.
//
// If multiple keys are invalid, the reported key is non-deterministic due to
// Go map iteration order.
func validateMetadataMap(m map[string]string) error {
	if len(m) == 0 {
		return nil
	}

	if len(m) > maxMetadataEntries {
		return fmt.Errorf("%w: got %d, max %d", ErrMetadataTooManyEntries, len(m), maxMetadataEntries)
	}

	for k, v := range m {
		if err := validateMetadataEntry(k, v); err != nil {
			return err
		}
	}

	return nil
}

// validateMetadataEntry validates a single metadata key-value pair.
func validateMetadataEntry(k, v string) error {
	if len(k) == 0 {
		return ErrMetadataEmptyKey
	}
	if len(k) > maxMetadataKeyLen {
		return fmt.Errorf("%w: key %q is %d bytes, max %d", ErrMetadataKeyTooLong, k, len(k), maxMetadataKeyLen)
	}
	// Keys must be printable ASCII (0x21-0x7E): no space, no control chars, no DEL.
	// Byte-level iteration is correct here since only single-byte ASCII is allowed.
	for i := range len(k) {
		if k[i] <= 0x20 || k[i] > 0x7E {
			return fmt.Errorf("%w: key %q byte %d (0x%02X)", ErrMetadataKeyInvalidChar, k, i, k[i])
		}
	}
	if len(v) > maxMetadataValueLen {
		return fmt.Errorf(
			"%w: key %q value is %d bytes, max %d",
			ErrMetadataValueTooLong, k, len(v), maxMetadataValueLen,
		)
	}
	if !utf8.ValidString(v) {
		return fmt.Errorf("%w: key %q", ErrMetadataValueNotUTF8, k)
	}
	for i := range len(v) {
		if v[i] <= 0x1F || v[i] == 0x7F {
			return fmt.Errorf("%w: key %q byte %d (0x%02X)", ErrMetadataValueControlChar, k, i, v[i])
		}
	}
	return nil
}

// validateCostBreakdown validates cost_breakdown against costPerMonth, which the
// caller has already checked is finite and non-negative. Entries are checked
// before the sum, so a NaN component reports ErrCostBreakdownInvalidValue rather
// than a sum mismatch. If multiple entries are invalid, the reported entry is
// non-deterministic due to Go map iteration order.
func validateCostBreakdown(breakdown map[string]float64, costPerMonth float64, isDryRun bool) error {
	if len(breakdown) == 0 {
		return nil
	}
	if isDryRun {
		return ErrCostBreakdownWithDryRun
	}
	if len(breakdown) > maxCostBreakdownEntries {
		return fmt.Errorf("%w: got %d, max %d",
			ErrCostBreakdownTooManyEntries, len(breakdown), maxCostBreakdownEntries)
	}

	var sum float64
	for k, v := range breakdown {
		if err := validateCostBreakdownEntry(k, v); err != nil {
			return err
		}
		sum += v
	}

	tol := max(costBreakdownAbsTolerance, costBreakdownRelTolerance*costPerMonth)
	if math.Abs(sum-costPerMonth) > tol {
		return fmt.Errorf("%w: sum %g, cost_per_month %g, tolerance %g",
			ErrCostBreakdownSumMismatch, sum, costPerMonth, tol)
	}
	return nil
}

// validateProjectedRegionPrices and validateEstimateRegionPrices hold the region_prices
// rules out of line for the same reason as the price_options helpers below.
func validateProjectedRegionPrices(resp *pbc.GetProjectedCostResponse) error {
	if resp.GetDryRunResult() != nil {
		return ErrRegionPricesWithDryRun
	}
	if err := plugintesting.ValidateRegionPrices(resp.GetRegionPrices()); err != nil {
		return fmt.Errorf("GetProjectedCostResponse: %w", err)
	}
	return nil
}

func validateEstimateRegionPrices(resp *pbc.EstimateCostResponse) error {
	if err := plugintesting.ValidateRegionPrices(resp.GetRegionPrices()); err != nil {
		return fmt.Errorf("EstimateCostResponse: %w", err)
	}
	return nil
}

// validateProjectedITAM and validateEstimateITAM hold the fmt.Errorf wraps for the support
// lifecycle and license fields. They run only behind the call-site guard, so the common path
// keeps the validators small.
func validateProjectedITAM(resp *pbc.GetProjectedCostResponse) error {
	if err := plugintesting.ValidateProjectedLicense(resp); err != nil {
		return fmt.Errorf("GetProjectedCostResponse: %w", err)
	}
	if resp.GetSupportLifecycle() == nil {
		return nil
	}
	if err := plugintesting.ValidateSupportLifecycleForResponse(
		resp.GetSupportLifecycle(), resp.GetDryRunResult() != nil,
	); err != nil {
		return fmt.Errorf("GetProjectedCostResponse: %w", err)
	}
	return nil
}

func validateEstimateITAM(resp *pbc.EstimateCostResponse) error {
	if err := plugintesting.ValidateEstimateLicense(resp); err != nil {
		return fmt.Errorf("EstimateCostResponse: %w", err)
	}
	if resp.GetSupportLifecycle() == nil {
		return nil
	}
	if err := plugintesting.ValidateSupportLifecycleForResponse(resp.GetSupportLifecycle(), false); err != nil {
		return fmt.Errorf("EstimateCostResponse: %w", err)
	}
	return nil
}

// validateProjectedPriceOptions and validateEstimatePriceOptions hold the
// fmt.Errorf wrap for price_options. Wrapping inline in the public validators
// grows their stack frames and slowed the no-options path by about 30%.
func validateProjectedPriceOptions(resp *pbc.GetProjectedCostResponse) error {
	if err := validatePriceOptions(resp.GetPriceOptions(), resp.GetDryRunResult() != nil); err != nil {
		return fmt.Errorf("GetProjectedCostResponse: %w", err)
	}
	return nil
}

func validateEstimatePriceOptions(resp *pbc.EstimateCostResponse) error {
	if err := validatePriceOptions(resp.GetPriceOptions(), false); err != nil {
		return fmt.Errorf("EstimateCostResponse: %w", err)
	}
	return nil
}

// validatePriceOptions validates price_options entries in index order and
// returns the first failure. The list is advisory, so it is never compared to
// the parent's selected price or to cost_breakdown.
func validatePriceOptions(options []*pbc.PriceOption, isDryRun bool) error {
	if isDryRun {
		return ErrPriceOptionsWithDryRun
	}
	for i, o := range options {
		if o == nil {
			return fmt.Errorf("%w: price_options[%d]", ErrPriceOptionNil, i)
		}
		if err := checkPriceOptionAmount(i, "unit_price", o.GetUnitPrice()); err != nil {
			return err
		}
		if err := checkPriceOptionAmount(i, "monthly_cost", o.GetMonthlyCost()); err != nil {
			return err
		}
		if err := checkPriceOptionAmount(i, "upfront_cost", o.GetUpfrontCost()); err != nil {
			return err
		}
		if v := o.GetSavingsFraction(); math.IsNaN(v) || math.IsInf(v, 0) {
			return fmt.Errorf("%w: price_options[%d].savings_fraction %v must be finite",
				ErrPriceOptionInvalidValue, i, v)
		}
	}
	return nil
}

// checkPriceOptionAmount rejects a NaN, infinite, or negative price option amount.
func checkPriceOptionAmount(i int, field string, v float64) error {
	if math.IsNaN(v) || math.IsInf(v, 0) || v < 0 {
		return fmt.Errorf("%w: price_options[%d].%s %v must be finite and non-negative",
			ErrPriceOptionInvalidValue, i, field, v)
	}
	return nil
}

// validateCostBreakdownEntry validates one component name and its monthly cost.
func validateCostBreakdownEntry(k string, v float64) error {
	if err := validateCostBreakdownKey(k); err != nil {
		return err
	}
	if math.IsNaN(v) || math.IsInf(v, 0) || v < 0 {
		return fmt.Errorf("%w: key %q value %v must be finite and non-negative",
			ErrCostBreakdownInvalidValue, k, v)
	}
	return nil
}

// validateCostBreakdownKey checks that k is 1-64 bytes of lowercase snake_case:
// a first byte in a-z, then bytes in a-z, 0-9, or '_'.
func validateCostBreakdownKey(k string) error {
	if len(k) == 0 || len(k) > maxCostBreakdownKeyLen {
		return fmt.Errorf("%w: key %q is %d bytes, want 1-%d",
			ErrCostBreakdownInvalidKey, k, len(k), maxCostBreakdownKeyLen)
	}
	if k[0] < 'a' || k[0] > 'z' {
		return fmt.Errorf("%w: key %q byte 0 must be a-z", ErrCostBreakdownInvalidKey, k)
	}
	for i := 1; i < len(k); i++ {
		c := k[i]
		if (c < 'a' || c > 'z') && (c < '0' || c > '9') && c != '_' {
			return fmt.Errorf("%w: key %q byte %d (0x%02X) must be a-z, 0-9, or _",
				ErrCostBreakdownInvalidKey, k, i, c)
		}
	}
	return nil
}
