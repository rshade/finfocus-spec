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
	"strings"

	pbc "github.com/rshade/finfocus-spec/sdk/go/proto/finfocus/v1"
)

// ValidateUnitEconomics checks only the optional measures on a scoped row.
// ValidateScopedCostRow also validates the parent currency and provenance.
func ValidateUnitEconomics(row *pbc.ScopedCostRow) error {
	if row == nil {
		return ErrInvalidScopedCostRow
	}
	for i, cost := range row.GetUnitCosts() {
		if !validFunctionalMeasure(cost.GetValue(), cost.GetFunctionalUnit(), cost.GetDescription()) {
			return newInvalidArgument(
				ErrInvalidScopedCostRow,
				"unit_costs[%d] needs a finite nonnegative value, functional unit and description",
				i,
			)
		}
		if cost.GetCurrency() == "" || cost.GetCurrency() != row.GetBillingCurrency() {
			return newInvalidArgument(ErrInvalidScopedCostRow, "unit_costs[%d].currency must match billing_currency", i)
		}
	}
	for i, metric := range row.GetSciMetrics() {
		if !validFunctionalMeasure(metric.GetValue(), metric.GetFunctionalUnit(), metric.GetDescription()) {
			return newInvalidArgument(
				ErrInvalidScopedCostRow,
				"sci_metrics[%d] needs a finite nonnegative value, functional unit and description",
				i,
			)
		}
		if metric.GetImpactUnit() != CanonicalImpactMetricUnit(pbc.MetricKind_METRIC_KIND_CARBON_FOOTPRINT) {
			return newInvalidArgument(ErrInvalidScopedCostRow, "sci_metrics[%d].impact_unit must be gCO2e", i)
		}
	}
	return nil
}

func validFunctionalMeasure(value float64, unit, description string) bool {
	return validScopedAmount(value) && strings.TrimSpace(unit) != "" && strings.TrimSpace(description) != ""
}
