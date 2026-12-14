// Copyright 2026 The FinFocus Authors
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//     http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.

package testing

import (
	"errors"
	"fmt"
	"math"

	pbc "github.com/rshade/finfocus-spec/sdk/go/proto/finfocus/v1"
)

const (
	currentImpactMetricsField   = "current_impact_metrics"
	projectedImpactMetricsField = "projected_impact_metrics"

	// impactMetricsRecommendationSavings is the monthly saving carried by NewImpactMetricsRecommendation.
	impactMetricsRecommendationSavings = 18
	impactMetricsProjectionPeriod      = "monthly"
)

var (
	// ErrRecommendationImpactMetricNil reports a null entry in a recommendation impact metric list.
	ErrRecommendationImpactMetricNil = errors.New("recommendation impact metric must not be null")
	// ErrRecommendationImpactMetricInvalidKind reports a kind that is UNSPECIFIED or has no canonical unit.
	ErrRecommendationImpactMetricInvalidKind = errors.New(
		"recommendation impact metric kind must be CARBON_FOOTPRINT, ENERGY_CONSUMPTION, or WATER_USAGE")
	// ErrRecommendationImpactMetricInvalidValue reports a value that is negative, NaN, or infinite.
	ErrRecommendationImpactMetricInvalidValue = errors.New(
		"recommendation impact metric value must be finite and non-negative")
	// ErrRecommendationImpactMetricInvalidUnit reports a unit other than the canonical unit of the kind.
	ErrRecommendationImpactMetricInvalidUnit = errors.New(
		"recommendation impact metric unit must be the canonical unit of its kind")
	// ErrRecommendationImpactMetricDuplicateKind reports a kind that appears more than once in one list.
	ErrRecommendationImpactMetricDuplicateKind = errors.New(
		"recommendation impact metric kind must appear at most once per list")
)

// CanonicalImpactMetricUnit returns the unit that RecommendationImpact metric lists require for kind:
// "gCO2e" for CARBON_FOOTPRINT, "kWh" for ENERGY_CONSUMPTION, and "L" for WATER_USAGE. It returns ""
// for UNSPECIFIED and for any kind without a canonical unit, which the impact metric rule rejects.
func CanonicalImpactMetricUnit(kind pbc.MetricKind) string {
	switch kind {
	case pbc.MetricKind_METRIC_KIND_CARBON_FOOTPRINT:
		return "gCO2e"
	case pbc.MetricKind_METRIC_KIND_ENERGY_CONSUMPTION:
		return "kWh"
	case pbc.MetricKind_METRIC_KIND_WATER_USAGE:
		return "L"
	case pbc.MetricKind_METRIC_KIND_UNSPECIFIED:
		return ""
	default:
		return ""
	}
}

// NewImpactMetric returns an ImpactMetric of kind with value and the kind's canonical unit.
func NewImpactMetric(kind pbc.MetricKind, value float64) *pbc.ImpactMetric {
	return &pbc.ImpactMetric{Kind: kind, Value: value, Unit: CanonicalImpactMetricUnit(kind)}
}

// NewImpactMetricsRecommendation returns a MODIFY recommendation whose impact carries current and
// projected as its metric lists. The lists are used as given, not copied; the recommendation is valid
// when they are.
func NewImpactMetricsRecommendation(id string, current, projected []*pbc.ImpactMetric) *pbc.Recommendation {
	return &pbc.Recommendation{
		Id:         id,
		Category:   pbc.RecommendationCategory_RECOMMENDATION_CATEGORY_COST,
		ActionType: pbc.RecommendationActionType_RECOMMENDATION_ACTION_TYPE_MODIFY,
		Resource: &pbc.ResourceRecommendationInfo{
			Id:       placeholderResourceID,
			Provider: mockParseProvider,
		},
		Impact: &pbc.RecommendationImpact{
			EstimatedSavings:       impactMetricsRecommendationSavings,
			Currency:               defaultAllocationCurrency,
			ProjectionPeriod:       impactMetricsProjectionPeriod,
			CurrentImpactMetrics:   current,
			ProjectedImpactMetrics: projected,
		},
		Priority: pbc.RecommendationPriority_RECOMMENDATION_PRIORITY_MEDIUM,
	}
}

// ValidateRecommendationImpactMetrics validates the current and projected metric lists of a
// RecommendationImpact. Each entry must be present, have a kind with a canonical unit, a finite
// non-negative value (0 is valid), and exactly the canonical unit of its kind; a kind may appear at
// most once per list. Either list may be empty, and the lists are never compared with each other or
// with the money fields. The current list is checked first, then the projected list, entries in order.
// Errors wrap one of the ErrRecommendationImpactMetric sentinels and start with the list name and
// index, for example "projected_impact_metrics[1]: ". The valid path does not allocate.
func ValidateRecommendationImpactMetrics(current, projected []*pbc.ImpactMetric) error {
	if err := validateImpactMetricList(currentImpactMetricsField, current); err != nil {
		return err
	}
	return validateImpactMetricList(projectedImpactMetricsField, projected)
}

func validateImpactMetricList(list string, metrics []*pbc.ImpactMetric) error {
	var seen uint8
	for i, m := range metrics {
		if m == nil {
			return fmt.Errorf("%s[%d]: %w", list, i, ErrRecommendationImpactMetricNil)
		}
		kind := m.GetKind()
		unit := CanonicalImpactMetricUnit(kind)
		if unit == "" {
			return fmt.Errorf("%s[%d]: %w: got kind %s", list, i, ErrRecommendationImpactMetricInvalidKind, kind)
		}
		if value := m.GetValue(); math.IsNaN(value) || math.IsInf(value, 0) || value < 0 {
			return fmt.Errorf("%s[%d]: %w: got %v", list, i, ErrRecommendationImpactMetricInvalidValue, value)
		}
		if m.GetUnit() != unit {
			return fmt.Errorf("%s[%d]: %w: got %q for %s, want %q",
				list, i, ErrRecommendationImpactMetricInvalidUnit, m.GetUnit(), kind, unit)
		}
		bit := uint8(1) << kind
		if seen&bit != 0 {
			return fmt.Errorf("%s[%d]: %w: got %s again",
				list, i, ErrRecommendationImpactMetricDuplicateKind, kind)
		}
		seen |= bit
	}
	return nil
}
