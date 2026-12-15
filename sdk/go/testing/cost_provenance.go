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

	pbc "github.com/rshade/finfocus-spec/sdk/go/proto/finfocus/v1"
)

// ErrInvalidCostProvenance reports a CostProvenance value outside the defined set.
// A plugin that produces one has a defect; a host that reads one should treat it as
// COST_PROVENANCE_UNSPECIFIED (see pluginsdk.ActualCostProvenance).
var ErrInvalidCostProvenance = errors.New("invalid cost provenance")

// IsValidCostProvenance reports whether p is COST_PROVENANCE_UNSPECIFIED,
// COST_PROVENANCE_BILLED, or COST_PROVENANCE_ESTIMATED.
func IsValidCostProvenance(p pbc.CostProvenance) bool {
	switch p {
	case pbc.CostProvenance_COST_PROVENANCE_UNSPECIFIED,
		pbc.CostProvenance_COST_PROVENANCE_BILLED,
		pbc.CostProvenance_COST_PROVENANCE_ESTIMATED:
		return true
	default:
		return false
	}
}

// ValidateCostProvenance returns nil for a defined CostProvenance value, otherwise an
// error wrapping ErrInvalidCostProvenance that names the number.
func ValidateCostProvenance(p pbc.CostProvenance) error {
	if IsValidCostProvenance(p) {
		return nil
	}
	return fmt.Errorf("%w %d", ErrInvalidCostProvenance, int32(p))
}

// ErrInvalidImpactOnly reports an inconsistent impact-only marker or absent observation.
var ErrInvalidImpactOnly = errors.New("invalid impact-only result")

// ValidateActualCostImpact checks the marker and each observation's provenance.
func ValidateActualCostImpact(result *pbc.ActualCostResult) error {
	metrics := result.GetImpactMetrics()
	if result.GetCostNotReported() && (result.GetCost() != 0 || len(metrics) == 0) {
		return fmt.Errorf("%w: cost_not_reported requires zero cost and impact_metrics", ErrInvalidImpactOnly)
	}
	for i, metric := range metrics {
		if metric == nil {
			return fmt.Errorf("%w: impact_metrics[%d] is nil", ErrInvalidImpactOnly, i)
		}
		if err := ValidateCostProvenance(metric.GetProvenance()); err != nil {
			return fmt.Errorf("impact_metrics[%d].provenance: %w", i, err)
		}
	}
	return nil
}
