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

//nolint:testpackage // Uses the unexported batch test plugin.
package pluginsdk

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"google.golang.org/protobuf/proto"

	pbc "github.com/rshade/finfocus-spec/sdk/go/proto/finfocus/v1"
	plugintesting "github.com/rshade/finfocus-spec/sdk/go/testing"
)

const splitExampleDays = 10

// tenDayFee marks a share of a $100 fee for the first ten days of March.
func tenDayFee() *pbc.SplitCharge {
	return &pbc.SplitCharge{
		ChargeId: "support-1", ChargeCost: 100, Method: "even-by-day",
		ChargeStart: billedCoverageDay(1), ChargeEnd: billedCoverageDay(splitExampleDays + 1),
	}
}

// splitExample answers ten settled days of $12 usage, each with one share of the fee.
func splitExample(shares [splitExampleDays]float64) *pbc.GetActualCostResponse {
	var results []*pbc.ActualCostResult
	for i, amount := range shares {
		usage := &pbc.ActualCostResult{
			Timestamp: billedCoverageDay(i + 1), Cost: 12, Source: "custom",
			Provenance: pbc.CostProvenance_COST_PROVENANCE_BILLED,
		}
		share := &pbc.ActualCostResult{
			Timestamp: billedCoverageDay(i + 1), Cost: amount, Source: "custom",
			Provenance: pbc.CostProvenance_COST_PROVENANCE_BILLED,
		}
		WithActualCostResultSplitCharge(tenDayFee())(share)
		results = append(results, usage, share)
	}
	return NewActualCostResponse(WithResults(results), WithBilledCoverage(&pbc.BilledCoverage{
		Start: billedCoverageDay(1), End: billedCoverageDay(splitExampleDays + 1),
		SettledBefore: billedCoverageDay(splitExampleDays + 1),
	}))
}

func totalCost(results []*pbc.ActualCostResult) float64 {
	total := 0.0
	for _, result := range results {
		total += result.GetCost()
	}
	return total
}

func evenSplit() *pbc.GetActualCostResponse {
	return splitExample([splitExampleDays]float64{10, 10, 10, 10, 10, 10, 10, 10, 10, 10})
}

func TestSplitChargeExample(t *testing.T) {
	uneven := splitExample([splitExampleDays]float64{55, 5, 5, 5, 5, 5, 5, 5, 5, 5})
	for name, resp := range map[string]*pbc.GetActualCostResponse{"even": evenSplit(), "uneven": uneven} {
		t.Run(name, func(t *testing.T) {
			require.NoError(t, ValidateActualCostResponse(resp))
			require.NoError(t, ValidateCompleteSplitCharges(resp.GetResults()))
			assert.InDelta(t, 220, totalCost(resp.GetResults()), 1e-9)

			days, err := KeepableBilledDays([]*pbc.GetActualCostResponse{resp})
			require.NoError(t, err)
			require.Len(t, days, splitExampleDays)
			for i, day := range days {
				require.Len(t, day.Results, 2)
				assert.Nil(t, day.Results[0].GetSplitCharge())
				assert.True(t, proto.Equal(tenDayFee(), day.Results[1].GetSplitCharge()), "day %d", i+1)
				if name == "even" {
					assert.InDelta(t, 22, totalCost(day.Results), 1e-9)
				}
			}
		})
	}
}

func TestSplitChargeSurvivesPagination(t *testing.T) {
	want := evenSplit()
	var got []*pbc.ActualCostResult
	for _, page := range pagedBilledAnswer(t, want, 3) {
		got = append(got, page.GetResults()...)
	}
	assert.True(t, proto.Equal(&pbc.GetActualCostResponse{Results: want.GetResults()},
		&pbc.GetActualCostResponse{Results: got}))
}

func TestBatchCostFallbackCarriesSplitCharge(t *testing.T) {
	resp, err := NewServer(&billedCoveragePlugin{resp: evenSplit()}).BatchCost(t.Context(), &pbc.BatchCostRequest{
		QueryType: pbc.CostQueryType_COST_QUERY_TYPE_ACTUAL,
		Resources: []*pbc.ResourceDescriptor{{Provider: "custom", ResourceType: "vm"}},
		Start:     billedCoverageDay(1),
		End:       billedCoverageDay(splitExampleDays + 1),
	})
	require.NoError(t, err)
	require.Len(t, resp.GetResults(), 1)
	results := resp.GetResults()[0].GetCostData().GetActualCost().GetResults()
	require.Len(t, results, 2*splitExampleDays)
	assert.True(t, proto.Equal(tenDayFee(), results[1].GetSplitCharge()))
}

// TestHostSeparatesSharesFromDirectCosts recovers each charge from the marking alone.
func TestHostSeparatesSharesFromDirectCosts(t *testing.T) {
	tax := &pbc.ActualCostResult{
		Timestamp: billedCoverageDay(1), Cost: 3, Source: "custom",
		Provenance: pbc.CostProvenance_COST_PROVENANCE_BILLED,
		SplitCharge: &pbc.SplitCharge{
			ChargeId: "tax-1", ChargeCost: 93, Method: "by-usage",
			ChargeStart: billedCoverageDay(1), ChargeEnd: billedCoverageDay(32),
		},
	}
	direct, byCharge := 0.0, map[string][]*pbc.ActualCostResult{}
	for _, result := range append(evenSplit().GetResults()[:2], tax) {
		if charge := result.GetSplitCharge(); charge != nil {
			byCharge[charge.GetChargeId()] = append(byCharge[charge.GetChargeId()], result)
		} else {
			direct += result.GetCost()
		}
	}
	assert.InDelta(t, 12, direct, 1e-9)
	require.Len(t, byCharge, 2)
	require.Len(t, byCharge["support-1"], 1)
	assert.InDelta(t, 10, byCharge["support-1"][0].GetCost(), 1e-9)
	assert.True(t, proto.Equal(tenDayFee(), byCharge["support-1"][0].GetSplitCharge()))
	require.Len(t, byCharge["tax-1"], 1)
	assert.True(t, proto.Equal(tax.GetSplitCharge(), byCharge["tax-1"][0].GetSplitCharge()))
}

func TestSplitChargeErrorsMatchTheSharedRule(t *testing.T) {
	assert.Equal(t, plugintesting.ErrInvalidSplitCharge, ErrInvalidSplitCharge)
	assert.Equal(t, plugintesting.ErrSplitChargeMismatch, ErrSplitChargeMismatch)
	assert.Equal(t, plugintesting.ErrSplitChargeExceeded, ErrSplitChargeExceeded)
	assert.Equal(t, plugintesting.ErrSplitChargeIncomplete, ErrSplitChargeIncomplete)
	assert.Equal(t, plugintesting.ErrBilledResultNotDaily, ErrBilledResultNotDaily)

	half := evenSplit().GetResults()[:splitExampleDays]
	require.NoError(t, ValidateSplitCharges(half))
	require.ErrorIs(t, ValidateCompleteSplitCharges(half), ErrSplitChargeIncomplete)
}

// TestValidateActualCostResponseAcceptsABadSplit guards the rule that a bad split never
// costs a caller the answer.
func TestValidateActualCostResponseAcceptsABadSplit(t *testing.T) {
	resp := splitExample([splitExampleDays]float64{11, 11, 11, 11, 11, 11, 11, 11, 11, 11})
	require.ErrorIs(t, ValidateSplitCharges(resp.GetResults()), ErrSplitChargeExceeded)
	require.NoError(t, ValidateActualCostResponse(resp))
	assert.InDelta(t, 230, totalCost(resp.GetResults()), 1e-9)
}

func BenchmarkValidateSplitCharges(b *testing.B) {
	for name, results := range map[string][]*pbc.ActualCostResult{
		"shares": evenSplit().GetResults(), "no_shares": billedAnswer().GetResults(),
	} {
		b.Run(name, func(b *testing.B) {
			b.ReportAllocs()
			for range b.N {
				if err := ValidateSplitCharges(results); err != nil {
					b.Fatal(err)
				}
			}
		})
	}
}
