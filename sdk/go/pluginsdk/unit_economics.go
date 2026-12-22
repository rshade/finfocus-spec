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

// NewUnitCost carries a source-reported cost per functional unit without conversion.
func NewUnitCost(value float64, currency, unit, description string) *pbc.UnitCost {
	return &pbc.UnitCost{Value: value, Currency: currency, FunctionalUnit: unit, Description: description}
}

// NewSciMetric carries an upstream SCI value in grams of CO2e per functional unit.
func NewSciMetric(value float64, unit, description string) *pbc.SciMetric {
	return &pbc.SciMetric{
		Value:          value,
		ImpactUnit:     CanonicalImpactMetricUnit(pbc.MetricKind_METRIC_KIND_CARBON_FOOTPRINT),
		FunctionalUnit: unit,
		Description:    description,
	}
}

// ValidateUnitEconomics checks the optional measures against their scoped row.
func ValidateUnitEconomics(row *pbc.ScopedCostRow) error {
	return plugintesting.ValidateUnitEconomics(row)
}
