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

// ErrInvalidCostProvenance reports an ActualCostResult.provenance value outside the
// defined set. It is the same value as plugintesting.ErrInvalidCostProvenance.
var ErrInvalidCostProvenance = plugintesting.ErrInvalidCostProvenance

// unknownProvenanceWarner logs each unknown provenance value once, so a host that
// reads every result of every resource produces one warning per value.
//
//nolint:gochecknoglobals // Process-wide dedup state for the unknown-provenance warning.
var unknownProvenanceWarner = unknownValueWarner{
	field:      "provenance",
	unknownMsg: "Unknown actual cost provenance, treating as UNSPECIFIED",
	limitMsg:   "Too many unknown actual cost provenance values, no longer logging new values",
}

// IsValidCostProvenance reports whether p is COST_PROVENANCE_UNSPECIFIED,
// COST_PROVENANCE_BILLED, or COST_PROVENANCE_ESTIMATED.
func IsValidCostProvenance(p pbc.CostProvenance) bool {
	return plugintesting.IsValidCostProvenance(p)
}

// WithActualCostResultProvenance returns an ActualCostResultOption that says who
// produced the result's cost: COST_PROVENANCE_BILLED for a number read from the
// provider's billing data, COST_PROVENANCE_ESTIMATED for one the plugin computed.
// It does not validate; ValidateActualCostResponse rejects an undefined value.
//
// Usage:
//
//	pluginsdk.ApplyActualCostResultOptions(result,
//	    pluginsdk.WithActualCostResultProvenance(pbc.CostProvenance_COST_PROVENANCE_ESTIMATED),
//	)
func WithActualCostResultProvenance(p pbc.CostProvenance) ActualCostResultOption {
	return func(result *pbc.ActualCostResult) {
		result.Provenance = p
	}
}

// ActualCostProvenance returns a result's provenance for a host ranking results for
// one resource from several plugins. A nil result and a value this SDK does not
// define return COST_PROVENANCE_UNSPECIFIED, so an unknown value ranks in the middle.
// Each distinct undefined value is logged as a warning the first time it is seen;
// after 64 distinct values, further new values are not logged.
//
// Hosts rank BILLED, then UNSPECIFIED, then ESTIMATED, and break ties within a rank
// by plugin priority:
//
//	rank := map[pbc.CostProvenance]int{
//	    pbc.CostProvenance_COST_PROVENANCE_BILLED:      0,
//	    pbc.CostProvenance_COST_PROVENANCE_UNSPECIFIED: 1,
//	    pbc.CostProvenance_COST_PROVENANCE_ESTIMATED:   2,
//	}[pluginsdk.ActualCostProvenance(result)]
func ActualCostProvenance(result *pbc.ActualCostResult) pbc.CostProvenance {
	p := result.GetProvenance()
	if IsValidCostProvenance(p) {
		return p
	}
	unknownProvenanceWarner.warn(int32(p))
	return pbc.CostProvenance_COST_PROVENANCE_UNSPECIFIED
}

// ErrInvalidImpactOnly reports an inconsistent marker or absent observation.
var ErrInvalidImpactOnly = plugintesting.ErrInvalidImpactOnly

// ValidateActualCostImpact delegates marker and metric provenance checks to the shared rule.
func ValidateActualCostImpact(result *pbc.ActualCostResult) error {
	return plugintesting.ValidateActualCostImpact(result)
}

// ImpactMetricProvenance treats missing and unknown origins as unspecified.
func ImpactMetricProvenance(metric *pbc.ImpactMetric) pbc.CostProvenance {
	if p := metric.GetProvenance(); IsValidCostProvenance(p) {
		return p
	}
	return pbc.CostProvenance_COST_PROVENANCE_UNSPECIFIED
}
