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

package testing_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	pbc "github.com/rshade/finfocus-spec/sdk/go/proto/finfocus/v1"
	plugintesting "github.com/rshade/finfocus-spec/sdk/go/testing"
)

func TestValidateCostProvenance(t *testing.T) {
	tests := []struct {
		name    string
		value   pbc.CostProvenance
		wantErr string
	}{
		{name: "unspecified", value: pbc.CostProvenance_COST_PROVENANCE_UNSPECIFIED},
		{name: "billed", value: pbc.CostProvenance_COST_PROVENANCE_BILLED},
		{name: "estimated", value: pbc.CostProvenance_COST_PROVENANCE_ESTIMATED},
		{name: "negative", value: -1, wantErr: "invalid cost provenance -1"},
		{name: "next value", value: 3, wantErr: "invalid cost provenance 3"},
		{name: "seven", value: 7, wantErr: "invalid cost provenance 7"},
		{name: "large", value: 1000, wantErr: "invalid cost provenance 1000"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			err := plugintesting.ValidateCostProvenance(tc.value)
			assert.Equal(t, tc.wantErr == "", plugintesting.IsValidCostProvenance(tc.value))
			if tc.wantErr == "" {
				require.NoError(t, err)
				return
			}
			require.ErrorIs(t, err, plugintesting.ErrInvalidCostProvenance)
			assert.EqualError(t, err, tc.wantErr)
		})
	}
}

func TestCostProvenanceRuleAllocs(t *testing.T) {
	for _, p := range []pbc.CostProvenance{
		pbc.CostProvenance_COST_PROVENANCE_UNSPECIFIED,
		pbc.CostProvenance_COST_PROVENANCE_BILLED,
		pbc.CostProvenance_COST_PROVENANCE_ESTIMATED,
	} {
		allocs := testing.AllocsPerRun(100, func() {
			_ = plugintesting.IsValidCostProvenance(p)
			if err := plugintesting.ValidateCostProvenance(p); err != nil {
				t.Fatal(err)
			}
		})
		assert.Zero(t, allocs, "provenance %s", p)
	}
}

func BenchmarkValidateCostProvenance(b *testing.B) {
	values := []pbc.CostProvenance{
		pbc.CostProvenance_COST_PROVENANCE_UNSPECIFIED,
		pbc.CostProvenance_COST_PROVENANCE_BILLED,
		pbc.CostProvenance_COST_PROVENANCE_ESTIMATED,
	}
	b.ReportAllocs()
	for i := range b.N {
		if err := plugintesting.ValidateCostProvenance(values[i%len(values)]); err != nil {
			b.Fatal(err)
		}
	}
}

func harnessProvenanceResponse(values ...pbc.CostProvenance) *pbc.GetActualCostResponse {
	start, _ := plugintesting.CreateTimeRange(plugintesting.HoursPerDay)
	results := make([]*pbc.ActualCostResult, len(values))
	for i, p := range values {
		results[i] = &pbc.ActualCostResult{Timestamp: start, Cost: 1, Source: "custom", Provenance: p}
	}
	return &pbc.GetActualCostResponse{Results: results}
}

func TestHarnessValidateActualCostResponseProvenance(t *testing.T) {
	billed := pbc.CostProvenance_COST_PROVENANCE_BILLED
	estimated := pbc.CostProvenance_COST_PROVENANCE_ESTIMATED

	require.NoError(t, plugintesting.ValidateActualCostResponse(harnessProvenanceResponse(0, 0)))
	require.NoError(t, plugintesting.ValidateActualCostResponse(harnessProvenanceResponse(billed)))
	require.NoError(t, plugintesting.ValidateActualCostResponse(harnessProvenanceResponse(estimated)))
	require.NoError(t, plugintesting.ValidateActualCostResponse(harnessProvenanceResponse(billed, estimated, 0)))

	err := plugintesting.ValidateActualCostResponse(harnessProvenanceResponse(billed, 7, estimated))
	require.ErrorIs(t, err, plugintesting.ErrInvalidCostProvenance)
	require.EqualError(t, err, "result[1]: provenance: invalid cost provenance 7")

	err = plugintesting.ValidateActualCostResponse(harnessProvenanceResponse(-1))
	require.ErrorIs(t, err, plugintesting.ErrInvalidCostProvenance)
	assert.EqualError(t, err, "result[0]: provenance: invalid cost provenance -1")
}

func TestHarnessValidateActualCostResponseAllocs(t *testing.T) {
	for name, resp := range map[string]*pbc.GetActualCostResponse{
		"unmarked": harnessProvenanceResponse(0, 0, 0),
		"marked": harnessProvenanceResponse(
			pbc.CostProvenance_COST_PROVENANCE_BILLED,
			pbc.CostProvenance_COST_PROVENANCE_ESTIMATED,
			0,
		),
	} {
		allocs := testing.AllocsPerRun(100, func() {
			if err := plugintesting.ValidateActualCostResponse(resp); err != nil {
				t.Fatal(err)
			}
		})
		assert.Zero(t, allocs, name)
	}
}
