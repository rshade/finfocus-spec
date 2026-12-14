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

package pluginsdk

import (
	pbc "github.com/rshade/finfocus-spec/sdk/go/proto/finfocus/v1"
	plugintesting "github.com/rshade/finfocus-spec/sdk/go/testing"
)

// The RecommendationImpact metric list rule lives in sdk/go/testing so that the conformance suite and
// this package report the same sentinels; errors.Is matches either name.
var (
	// ErrRecommendationImpactMetricNil is returned when a current_impact_metrics or
	// projected_impact_metrics entry is null.
	ErrRecommendationImpactMetricNil = plugintesting.ErrRecommendationImpactMetricNil
	// ErrRecommendationImpactMetricInvalidKind is returned when an entry's kind is UNSPECIFIED or has no
	// canonical unit.
	ErrRecommendationImpactMetricInvalidKind = plugintesting.ErrRecommendationImpactMetricInvalidKind
	// ErrRecommendationImpactMetricInvalidValue is returned when an entry's value is negative, NaN, or
	// infinite.
	ErrRecommendationImpactMetricInvalidValue = plugintesting.ErrRecommendationImpactMetricInvalidValue
	// ErrRecommendationImpactMetricInvalidUnit is returned when an entry's unit is not the canonical unit
	// of its kind.
	ErrRecommendationImpactMetricInvalidUnit = plugintesting.ErrRecommendationImpactMetricInvalidUnit
	// ErrRecommendationImpactMetricDuplicateKind is returned when a kind appears more than once in one list.
	ErrRecommendationImpactMetricDuplicateKind = plugintesting.ErrRecommendationImpactMetricDuplicateKind
)

// CanonicalImpactMetricUnit returns the unit that RecommendationImpact metric lists require for kind:
// "gCO2e" for CARBON_FOOTPRINT, "kWh" for ENERGY_CONSUMPTION, and "L" for WATER_USAGE. It returns ""
// for UNSPECIFIED and for any kind without a canonical unit.
func CanonicalImpactMetricUnit(kind pbc.MetricKind) string {
	return plugintesting.CanonicalImpactMetricUnit(kind)
}

// NewImpactMetric returns an ImpactMetric of kind with value and the kind's canonical unit, ready for
// RecommendationImpact.current_impact_metrics or projected_impact_metrics.
func NewImpactMetric(kind pbc.MetricKind, value float64) *pbc.ImpactMetric {
	return plugintesting.NewImpactMetric(kind, value)
}
