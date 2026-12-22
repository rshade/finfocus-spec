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
	"google.golang.org/protobuf/types/known/timestamppb"

	pbc "github.com/rshade/finfocus-spec/sdk/go/proto/finfocus/v1"
	plugintesting "github.com/rshade/finfocus-spec/sdk/go/testing"
)

func scopedQuery() *pbc.GetScopedCostRequest {
	return &pbc.GetScopedCostRequest{
		Scope: &pbc.CostScope{Provider: "custom", WorkspaceId: "demo"},
		Start: &timestamppb.Timestamp{},
		End:   &timestamppb.Timestamp{Seconds: 10},
	}
}
func TestScopedCostSource(t *testing.T) {
	req := scopedQuery()
	mock := &plugintesting.MockScopedCostSource{
		Rows: []*pbc.ScopedCostRow{
			{
				Scope:           req.GetScope(),
				BillingCurrency: "USD",
				BilledCost:      2,
				Provenance:      pbc.CostProvenance_COST_PROVENANCE_BILLED,
			},
		},
	}
	plugintesting.RunScopedCostSourceConformance(t, mock)
	resp, err := mock.GetScopedCost(t.Context(), req)
	require.NoError(t, err)
	require.Len(t, resp.GetRows(), 1)
	resp.Forecast = &pbc.ScopedCostForecast{
		Start:    req.GetStart(),
		Currency: "USD",
		Method:   "source",
		Point:    2,
		Lower:    proto.Float64(1),
		Upper:    proto.Float64(3),
	}
	require.NoError(t, plugintesting.ValidateGetScopedCostResponse(req, resp))
	for _, mutate := range []func(*pbc.GetScopedCostResponse){
		func(r *pbc.GetScopedCostResponse) { r.Scope.Provider = "other" },
		func(r *pbc.GetScopedCostResponse) { r.End = nil },
		func(r *pbc.GetScopedCostResponse) { r.Rows[0].Scope.WorkspaceId = "other" },
		func(r *pbc.GetScopedCostResponse) { r.Rows[0].BilledCost = math.NaN() },
		func(r *pbc.GetScopedCostResponse) { r.Forecast.Point = 4 },
		func(r *pbc.GetScopedCostResponse) { r.Forecast.Lower = proto.Float64(-1) },
		func(r *pbc.GetScopedCostResponse) { r.Forecast.Start = req.GetEnd() },
		func(r *pbc.GetScopedCostResponse) { r.Forecast.Currency = "bad" },
	} {
		bad := proto.CloneOf(resp)
		mutate(bad)
		require.Error(t, plugintesting.ValidateGetScopedCostResponse(req, bad))
	}
}
func BenchmarkScopedCost(b *testing.B) {
	req := scopedQuery()
	resp := &pbc.GetScopedCostResponse{
		Scope: req.GetScope(),
		Start: req.GetStart(),
		End:   req.GetEnd(),
		Rows: []*pbc.ScopedCostRow{
			{Scope: req.GetScope(), BillingCurrency: "USD", Provenance: pbc.CostProvenance_COST_PROVENANCE_BILLED},
		},
	}
	b.ReportAllocs()
	for b.Loop() {
		if err := plugintesting.ValidateGetScopedCostResponse(req, resp); err != nil {
			b.Fatal(err)
		}
	}
}
