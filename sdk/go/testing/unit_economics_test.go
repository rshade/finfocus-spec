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
	"math"
	"testing"

	"github.com/stretchr/testify/require"
	"google.golang.org/protobuf/proto"

	pbc "github.com/rshade/finfocus-spec/sdk/go/proto/finfocus/v1"
	plugintesting "github.com/rshade/finfocus-spec/sdk/go/testing"
)

func economicRow() *pbc.ScopedCostRow {
	return &pbc.ScopedCostRow{
		Scope:           scopedQuery().GetScope(),
		BillingCurrency: "USD",
		Provenance:      pbc.CostProvenance_COST_PROVENANCE_BILLED,
		UnitCosts: []*pbc.UnitCost{
			{Value: 0.0123, Currency: "USD", FunctionalUnit: "request", Description: "completed request"},
		},
		SciMetrics: []*pbc.SciMetric{
			{Value: 0, ImpactUnit: "gCO2e", FunctionalUnit: "request", Description: "completed request"},
		},
	}
}

func TestScopedUnitEconomics(t *testing.T) {
	row := economicRow()
	mock := &plugintesting.MockScopedCostSource{Rows: []*pbc.ScopedCostRow{row}}
	query := scopedQuery()
	resp, err := mock.GetScopedCost(t.Context(), query)
	require.NoError(t, err)
	require.NoError(t, plugintesting.ValidateGetScopedCostResponse(query, resp))
	require.Len(t, resp.GetRows(), 1)
	require.True(t, proto.Equal(row, resp.GetRows()[0]))
	require.NotSame(t, row.GetUnitCosts()[0], resp.GetRows()[0].GetUnitCosts()[0])
	for name, mutate := range map[string]func(*pbc.ScopedCostRow){
		"currency":    func(r *pbc.ScopedCostRow) { r.UnitCosts[0].Currency = "EUR" },
		"impact":      func(r *pbc.ScopedCostRow) { r.SciMetrics[0].ImpactUnit = "kgCO2e" },
		"blank":       func(r *pbc.ScopedCostRow) { r.SciMetrics[0].FunctionalUnit = " " },
		"description": func(r *pbc.ScopedCostRow) { r.UnitCosts[0].Description = " " },
		"negative":    func(r *pbc.ScopedCostRow) { r.UnitCosts[0].Value = -1 },
		"infinite":    func(r *pbc.ScopedCostRow) { r.SciMetrics[0].Value = math.Inf(1) },
		"nan":         func(r *pbc.ScopedCostRow) { r.UnitCosts[0].Value = math.NaN() },
		"nil":         func(r *pbc.ScopedCostRow) { r.SciMetrics = append(r.GetSciMetrics(), nil) },
	} {
		t.Run(name, func(t *testing.T) {
			bad := proto.CloneOf(resp)
			mutate(bad.GetRows()[0])
			require.Error(t, plugintesting.ValidateGetScopedCostResponse(query, bad))
		})
	}
}

func BenchmarkScopedUnitEconomics(b *testing.B) {
	row := economicRow()
	b.ReportAllocs()
	for b.Loop() {
		if err := plugintesting.ValidateScopedCostRow(row); err != nil {
			b.Fatal(err)
		}
	}
}

func TestUnitEconomicsAcrossScopedConformance(t *testing.T) {
	row := economicRow()
	row.Scope = &pbc.CostScope{Provider: "custom", ServiceName: "compute"}
	source := &plugintesting.MockScopedCostSource{Rows: []*pbc.ScopedCostRow{row}}
	plugintesting.RunScopedCostSourceConformance(t, source)
}
