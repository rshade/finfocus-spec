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
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/types/known/timestamppb"

	pbc "github.com/rshade/finfocus-spec/sdk/go/proto/finfocus/v1"
	plugintesting "github.com/rshade/finfocus-spec/sdk/go/testing"
)

const splitChargeCheckName = "RPCCorrectness_GetActualCostSplitCharges"

func splitMock(covered bool) *plugintesting.MockPlugin {
	mock := plugintesting.NewMockPlugin()
	mock.ActualCostSplitCharge = true
	mock.ActualCostBilledCoverage = covered
	return mock
}

func sharesOf(results []*pbc.ActualCostResult) []*pbc.ActualCostResult {
	var shares []*pbc.ActualCostResult
	for _, result := range results {
		if result.GetSplitCharge() != nil {
			shares = append(shares, result)
		}
	}
	return shares
}

func TestMockPluginSplitCharge(t *testing.T) {
	window := func(start, end time.Time) *pbc.GetActualCostRequest {
		return &pbc.GetActualCostRequest{
			ResourceId: "custom-1", BillingAccountId: "account-1",
			Start: timestamppb.New(start), End: timestamppb.New(end),
		}
	}
	february := time.Date(2026, time.February, 1, 0, 0, 0, 0, time.UTC)
	april := time.Date(2026, time.April, 1, 0, 0, 0, 0, time.UTC)

	for name, covered := range map[string]bool{"with coverage": true, "without coverage": false} {
		t.Run(name, func(t *testing.T) {
			mock := splitMock(covered)
			whole, err := mock.GetActualCost(t.Context(), window(february, april))
			require.NoError(t, err)
			require.NoError(t, plugintesting.ValidateActualCostResponse(whole))
			shares := sharesOf(whole.GetResults())
			require.Len(t, shares, 28+31, "one share for each whole UTC day")
			require.NoError(t, plugintesting.ValidateCompleteSplitCharges(shares), "both months are complete")
			ids := map[string]float64{}
			for _, share := range shares {
				ids[share.GetSplitCharge().GetChargeId()] = share.GetSplitCharge().GetChargeCost()
			}
			assert.Len(t, ids, 2, "each month is its own charge: %v", ids)

			part, err := mock.GetActualCost(t.Context(),
				window(coverageDay(3).AsTime().Add(-time.Hour), coverageDay(5).AsTime().Add(time.Hour)))
			require.NoError(t, err)
			partShares := sharesOf(part.GetResults())
			require.Len(t, partShares, 2)
			for i, share := range partShares {
				assert.True(t, proto.Equal(shares[28+2+i], share), "a share does not depend on the window")
			}

			var paged []*pbc.ActualCostResult
			req := window(february, april)
			req.PageSize = 7
			for {
				page, pageErr := mock.GetActualCost(t.Context(), req)
				require.NoError(t, pageErr)
				assert.Equal(t, whole.GetTotalCount(), page.GetTotalCount())
				paged = append(paged, page.GetResults()...)
				if req.PageToken = page.GetNextPageToken(); req.GetPageToken() == "" {
					break
				}
			}
			assert.Len(t, paged, int(whole.GetTotalCount()))
			assert.Len(t, sharesOf(paged), len(shares))

			batch, err := mock.BatchCost(t.Context(), &pbc.BatchCostRequest{
				QueryType: pbc.CostQueryType_COST_QUERY_TYPE_ACTUAL,
				Resources: []*pbc.ResourceDescriptor{
					{Provider: "custom", ResourceType: "vm"}, {Provider: "custom", ResourceType: "disk"},
				},
				Start: timestamppb.New(february), End: timestamppb.New(april),
			})
			require.NoError(t, err)
			require.Len(t, batch.GetResults(), 2)
			var batched []*pbc.ActualCostResult
			for _, resource := range batch.GetResults() {
				batched = append(batched, resource.GetCostData().GetActualCost().GetResults()...)
			}
			assert.Len(t, sharesOf(batched), 2*len(shares))
			require.NoError(t, plugintesting.ValidateCompleteSplitCharges(batched), "each resource has its own fee")
		})
	}

	covered, err := splitMock(true).GetActualCost(t.Context(), window(february, april))
	require.NoError(t, err)
	days, err := plugintesting.KeepableBilledDays([]*pbc.GetActualCostResponse{covered})
	require.NoError(t, err)
	assert.Len(t, days[0].Results, 2)

	impact := splitMock(false)
	impact.ImpactOnly = true
	resp, err := impact.GetActualCost(t.Context(), window(february, april))
	require.NoError(t, err)
	assert.Empty(t, sharesOf(resp.GetResults()))
}

func splitChargeCheck(t *testing.T) plugintesting.ConformanceSuiteTest {
	t.Helper()
	for _, candidate := range plugintesting.RPCCorrectnessTests() {
		if candidate.Name == splitChargeCheckName {
			return candidate
		}
	}
	t.Fatalf("%s is not registered", splitChargeCheckName)
	return plugintesting.ConformanceSuiteTest{}
}

// changeShares changes the shares on every page after the first skipCalls. The check asks
// for the 7-day window after it has read the pages of the 14-day one.
func changeShares(skipCalls int, change func(*pbc.ActualCostResult)) func(int, *pbc.GetActualCostResponse) error {
	return func(call int, resp *pbc.GetActualCostResponse) error {
		if call <= skipCalls {
			return nil
		}
		for _, share := range sharesOf(resp.GetResults()) {
			change(share)
		}
		return nil
	}
}

func addCost(amount float64) func(*pbc.ActualCostResult) {
	return func(share *pbc.ActualCostResult) { share.Cost += amount }
}

// keepShareAt unmarks every share except the one dated daysBack days before today. The
// pages after the first longCalls keep the one shortDaysBack days before today instead.
func keepShareAt(longCalls, daysBack, shortDaysBack int) func(int, *pbc.GetActualCostResponse) error {
	today := time.Now().UTC().Truncate(24 * time.Hour)
	return func(call int, resp *pbc.GetActualCostResponse) error {
		if call > longCalls {
			daysBack = shortDaysBack
		}
		for _, share := range sharesOf(resp.GetResults()) {
			if !share.GetTimestamp().AsTime().Equal(today.AddDate(0, 0, -daysBack)) {
				share.SplitCharge = nil
			}
		}
		return nil
	}
}

// splitHourly replaces each share with two, at 05:00 and 06:00, that total the same. The
// first one costs part of the share before the 7-day window and rest of it from then on.
func splitHourly(longCalls int, part, rest float64) func(int, *pbc.GetActualCostResponse) error {
	return func(call int, resp *pbc.GetActualCostResponse) error {
		if call > longCalls {
			part = rest
		}
		for _, share := range sharesOf(resp.GetResults()) {
			midnight, cost := share.GetTimestamp().AsTime(), share.GetCost()
			second := proto.CloneOf(share)
			share.Timestamp, share.Cost = timestamppb.New(midnight.Add(5*time.Hour)), cost*part
			second.Timestamp, second.Cost = timestamppb.New(midnight.Add(6*time.Hour)), cost*(1-part)
			resp.Results = append(resp.Results, second)
		}
		return nil
	}
}

// blankMethodAndRepeat breaks a rule on every share after the first skipCalls and repeats
// the page token.
func blankMethodAndRepeat(skipCalls int) func(int, *pbc.GetActualCostResponse) error {
	blank := changeShares(skipCalls, func(share *pbc.ActualCostResult) { share.SplitCharge.Method = "" })
	return func(call int, resp *pbc.GetActualCostResponse) error {
		if call > skipCalls {
			resp.NextPageToken = repeatedToken
		}
		return blank(call, resp)
	}
}

func refuseCall(want int, code codes.Code) func(int, *pbc.GetActualCostResponse) error {
	return func(call int, _ *pbc.GetActualCostResponse) error {
		if call == want {
			return status.Error(code, "refused")
		}
		return nil
	}
}

func TestRPCCorrectness_GetActualCostSplitCharges(t *testing.T) {
	check := splitChargeCheck(t)
	assert.Equal(t, plugintesting.ConformanceLevelStandard, check.MinLevel)

	const coveredFirstCalls = 3      // 14 usage results and 14 shares, ten to a page
	const mostlySharesFirstCalls = 2 // one usage result and 14 shares
	unsplitBill := onPage(1, func(resp *pbc.GetActualCostResponse) {
		first := resp.GetResults()[0]
		first.FocusRecord = &pbc.FocusCostRecord{
			ChargePeriodStart: first.GetTimestamp(),
			ChargePeriodEnd:   timestamppb.New(first.GetTimestamp().AsTime().AddDate(0, 0, 10)),
		}
	})
	exceed := changeShares(0, addCost(100))
	// Few enough usage results that the first page holds shares.
	mostlyShares := splitMock(false)
	mostlyShares.SetActualCostDataPoints(1)
	uncoveredBills := splitMock(false)
	uncoveredBills.ActualCostProvenance = billedCost

	cases := []struct {
		name     string
		plugin   *plugintesting.MockPlugin
		change   func(int, *pbc.GetActualCostResponse) error
		wantSkip bool
		wantErr  error
		wantMsgs []string
	}{
		{name: "shares with coverage", plugin: splitMock(true)},
		{name: "shares without coverage", plugin: splitMock(false)},
		{name: "coverage without shares", plugin: coveredMock()},
		{name: "neither", plugin: plugintesting.NewMockPlugin(), wantSkip: true},
		{
			name:     "refuses the window",
			plugin:   splitMock(true),
			change:   refuseCall(1, codes.InvalidArgument),
			wantSkip: true,
		},
		{
			name:     "goes away between pages",
			plugin:   splitMock(true),
			change:   refuseCall(2, codes.Unavailable),
			wantSkip: true,
		},
		{name: "fails between pages", plugin: splitMock(true), change: refuseCall(2, codes.Internal),
			wantMsgs: []string{"page 1", "refused"}},
		{name: "breaks a rule before it goes away", plugin: splitMock(true),
			change: func(call int, resp *pbc.GetActualCostResponse) error {
				if call == 3 {
					return status.Error(codes.Unavailable, "refused")
				}
				return exceed(call, resp)
			}, wantErr: plugintesting.ErrSplitChargeExceeded},
		{name: "repeats a page token", plugin: mostlyShares,
			change: func(_ int, resp *pbc.GetActualCostResponse) error {
				resp.NextPageToken = repeatedToken
				return nil
			}, wantSkip: true},
		{name: "repeats a page token and shares total too much", plugin: mostlyShares,
			change: func(call int, resp *pbc.GetActualCostResponse) error {
				resp.NextPageToken = repeatedToken
				return changeShares(0, addCost(10))(call, resp)
			}, wantSkip: true},
		{name: "breaks a rule and repeats a page token", plugin: mostlyShares,
			change: blankMethodAndRepeat(0), wantErr: plugintesting.ErrInvalidSplitCharge},
		{name: "breaks a rule and repeats a page token in the short window", plugin: mostlyShares,
			change:  blankMethodAndRepeat(mostlySharesFirstCalls),
			wantErr: plugintesting.ErrInvalidSplitCharge, wantMsgs: []string{"7-day window"}},
		{name: "hourly shares stay the same", plugin: mostlyShares,
			change: splitHourly(mostlySharesFirstCalls, 0.25, 0.25)},
		{name: "hourly shares change and the day's total does not", plugin: mostlyShares,
			change: splitHourly(mostlySharesFirstCalls, 0.25, 0.5), wantMsgs: []string{"mock-support-", "T05:00:00Z"}},
		{name: "a small share of a large charge depends on the window", plugin: splitMock(true),
			change: func(call int, resp *pbc.GetActualCostResponse) error {
				for _, share := range sharesOf(resp.GetResults()) {
					share.SplitCharge.ChargeCost = 1e6
				}
				return changeShares(coveredFirstCalls, addCost(0.5))(call, resp)
			}, wantMsgs: []string{"mock-support-"}},
		{name: "refuses only the short window", plugin: splitMock(true),
			change: refuseCall(coveredFirstCalls+1, codes.InvalidArgument)},
		{name: "goes away between pages of the short window", plugin: splitMock(true),
			change: refuseCall(coveredFirstCalls+2, codes.Unavailable)},
		{
			name:   "fails between pages of the short window",
			plugin: splitMock(true),
			change: refuseCall(
				coveredFirstCalls+2,
				codes.Internal,
			),
			wantMsgs: []string{"7-day window", "page 1", "refused"},
		},
		{name: "only the first week has a share", plugin: splitMock(true),
			change: keepShareAt(coveredFirstCalls, 14, 14)},
		{
			name:   "a share moves with the start of the window",
			plugin: splitMock(true),
			change: keepShareAt(
				coveredFirstCalls,
				14,
				7,
			),
			wantMsgs: []string{"mock-support-", "total 0 in a 14-day window"},
		},
		{name: "exceeds a charge", plugin: splitMock(false), change: exceed,
			wantErr: plugintesting.ErrSplitChargeExceeded, wantMsgs: []string{"mock-support-"}},
		{name: "returns a long bill with coverage", plugin: coveredMock(), change: unsplitBill,
			wantErr: plugintesting.ErrBilledResultNotDaily},
		{name: "returns a long bill without coverage", plugin: uncoveredBills, change: unsplitBill},
		{name: "breaks a rule in the short window before it goes away", plugin: splitMock(true),
			change: func(call int, resp *pbc.GetActualCostResponse) error {
				if call == coveredFirstCalls+2 {
					return status.Error(codes.Unavailable, "refused")
				}
				return changeShares(coveredFirstCalls, addCost(100))(call, resp)
			}, wantErr: plugintesting.ErrSplitChargeExceeded},
		{name: "adds a charge only to the short window", plugin: splitMock(true),
			change: func(call int, resp *pbc.GetActualCostResponse) error {
				if call == coveredFirstCalls+1 {
					extra := proto.CloneOf(sharesOf(resp.GetResults())[0])
					extra.SplitCharge.ChargeId = "extra-charge"
					resp.Results = append(resp.Results, extra)
				}
				return nil
			}, wantMsgs: []string{"extra-charge"}},
		{name: "shares depend on the window", plugin: splitMock(true),
			change:   changeShares(coveredFirstCalls, addCost(0.5)),
			wantMsgs: []string{"mock-support-", time.Now().UTC().AddDate(0, 0, -7).Format("2006-01")}},
		{name: "charge amount depends on the window", plugin: splitMock(true),
			change: changeShares(coveredFirstCalls, func(share *pbc.ActualCostResult) {
				share.SplitCharge.ChargeCost *= 2
			}), wantErr: plugintesting.ErrSplitChargeMismatch, wantMsgs: []string{"mock-support-", "charge_cost"}},
		{name: "shares differ by a rounding error", plugin: splitMock(true),
			change: changeShares(coveredFirstCalls, addCost(1e-9))},
		{name: "drops the shares from the short window", plugin: splitMock(true),
			change: changeShares(coveredFirstCalls, func(share *pbc.ActualCostResult) {
				share.SplitCharge = nil
			}), wantMsgs: []string{"mock-support-"}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			harness := plugintesting.NewTestHarness(&coverageCheckPlugin{MockPlugin: tc.plugin, change: tc.change})
			harness.Start(t)
			defer harness.Stop()

			result := check.TestFunc(harness)
			assert.Equal(t, plugintesting.MethodGetActualCost, result.Method)
			assert.Equal(t, tc.wantErr == nil && tc.wantMsgs == nil, result.Success,
				"error: %v, details: %s", result.Error, result.Details)
			assert.Equal(t, tc.wantSkip, strings.HasPrefix(result.Details, "skipped: "), result.Details)
			if tc.wantErr != nil {
				require.ErrorIs(t, result.Error, tc.wantErr)
			}
			for _, want := range tc.wantMsgs {
				require.ErrorContains(t, result.Error, want)
			}
		})
	}
}
