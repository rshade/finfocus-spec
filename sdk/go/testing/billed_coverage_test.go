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
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"google.golang.org/protobuf/types/known/durationpb"
	"google.golang.org/protobuf/types/known/timestamppb"

	pbc "github.com/rshade/finfocus-spec/sdk/go/proto/finfocus/v1"
	plugintesting "github.com/rshade/finfocus-spec/sdk/go/testing"
)

const (
	billedCost      = pbc.CostProvenance_COST_PROVENANCE_BILLED
	estimatedCost   = pbc.CostProvenance_COST_PROVENANCE_ESTIMATED
	unspecifiedCost = pbc.CostProvenance_COST_PROVENANCE_UNSPECIFIED
)

// coverageDay returns the UTC midnight that starts the given day of March 2026.
func coverageDay(day int) *timestamppb.Timestamp {
	return timestamppb.New(time.Date(2026, time.March, day, 0, 0, 0, 0, time.UTC))
}

func coverage(start, end, settledBefore int) *pbc.BilledCoverage {
	return &pbc.BilledCoverage{
		Start: coverageDay(start), End: coverageDay(end), SettledBefore: coverageDay(settledBefore),
	}
}

func costRow(day int, provenance pbc.CostProvenance) *pbc.ActualCostResult {
	return &pbc.ActualCostResult{
		Timestamp: coverageDay(day), Cost: float64(day), Source: "custom", Provenance: provenance,
	}
}

func impactOnlyRow(day int, provenance pbc.CostProvenance) *pbc.ActualCostResult {
	row := costRow(day, provenance)
	row.Cost = 0
	row.CostNotReported = true
	row.ImpactMetrics = []*pbc.ImpactMetric{{}}
	return row
}

func answer(c *pbc.BilledCoverage, rows ...*pbc.ActualCostResult) *pbc.GetActualCostResponse {
	return &pbc.GetActualCostResponse{BilledCoverage: c, Results: rows}
}

func TestValidateBilledCoverageMessage(t *testing.T) {
	noon := timestamppb.New(coverageDay(2).AsTime().Add(12 * time.Hour))
	nanos := &timestamppb.Timestamp{Seconds: coverageDay(2).GetSeconds(), Nanos: 1}
	cases := []struct {
		name    string
		change  func(*pbc.BilledCoverage)
		wantErr string
	}{
		{name: "valid", change: func(*pbc.BilledCoverage) {}},
		{name: "retention set", change: func(c *pbc.BilledCoverage) {
			c.SourceRetention = durationpb.New(14 * 24 * time.Hour)
		}},
		{
			name:    "missing start",
			change:  func(c *pbc.BilledCoverage) { c.Start = nil },
			wantErr: "billed_coverage.start",
		},
		{name: "missing end", change: func(c *pbc.BilledCoverage) { c.End = nil }, wantErr: "billed_coverage.end"},
		{name: "missing settled_before", change: func(c *pbc.BilledCoverage) { c.SettledBefore = nil },
			wantErr: "billed_coverage.settled_before"},
		{name: "start not midnight", change: func(c *pbc.BilledCoverage) { c.Start = noon },
			wantErr: "billed_coverage.start"},
		{name: "end one nanosecond late", change: func(c *pbc.BilledCoverage) { c.End = nanos },
			wantErr: "billed_coverage.end"},
		{name: "settled_before not midnight", change: func(c *pbc.BilledCoverage) { c.SettledBefore = noon },
			wantErr: "billed_coverage.settled_before"},
		{name: "start out of range", change: func(c *pbc.BilledCoverage) {
			c.Start = &timestamppb.Timestamp{Seconds: -86400 * 1e6}
		}, wantErr: "billed_coverage.start"},
		{name: "start equals end", change: func(c *pbc.BilledCoverage) { c.End = c.GetStart() },
			wantErr: "billed_coverage.end"},
		{name: "start after end", change: func(c *pbc.BilledCoverage) { c.Start = coverageDay(9) },
			wantErr: "billed_coverage.end"},
		{name: "settled before start", change: func(c *pbc.BilledCoverage) {
			c.Start, c.SettledBefore = coverageDay(2), coverageDay(1)
		}, wantErr: "billed_coverage.settled_before"},
		{name: "settled after end", change: func(c *pbc.BilledCoverage) { c.SettledBefore = coverageDay(5) },
			wantErr: "billed_coverage.settled_before"},
		{name: "zero retention", change: func(c *pbc.BilledCoverage) { c.SourceRetention = durationpb.New(0) },
			wantErr: "billed_coverage.source_retention"},
		{name: "negative retention", change: func(c *pbc.BilledCoverage) { c.SourceRetention = durationpb.New(-1) },
			wantErr: "billed_coverage.source_retention"},
		{name: "invalid retention", change: func(c *pbc.BilledCoverage) {
			c.SourceRetention = &durationpb.Duration{Seconds: 1, Nanos: -1}
		}, wantErr: "billed_coverage.source_retention"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			c := coverage(1, 4, 3)
			tc.change(c)
			err := plugintesting.ValidateBilledCoverage(answer(c, costRow(1, billedCost), costRow(2, billedCost)))
			if tc.wantErr == "" {
				require.NoError(t, err)
				return
			}
			require.ErrorIs(t, err, plugintesting.ErrInvalidBilledCoverage)
			assert.Contains(t, err.Error(), tc.wantErr)
		})
	}
}

func TestValidateBilledCoverageResults(t *testing.T) {
	noonBill := costRow(1, billedCost)
	noonBill.Timestamp = timestamppb.New(coverageDay(1).AsTime().Add(12 * time.Hour))
	undatedBill := costRow(1, billedCost)
	undatedBill.Timestamp = nil
	undatedEstimate := costRow(1, estimatedCost)
	undatedEstimate.Timestamp = nil
	noonEstimate := costRow(2, estimatedCost)
	noonEstimate.Timestamp = timestamppb.New(coverageDay(2).AsTime().Add(12 * time.Hour))
	noCharge := costRow(2, billedCost)
	noCharge.Cost = 0

	cases := []struct {
		name    string
		resp    *pbc.GetActualCostResponse
		wantErr error
		wantMsg string
	}{
		{name: "nil response"},
		{name: "no coverage", resp: answer(nil, noonBill, costRow(1, estimatedCost))},
		{
			name: "every settled day billed",
			resp: answer(coverage(1, 4, 3), costRow(1, billedCost), costRow(2, billedCost)),
		},
		{name: "everything settled", resp: answer(coverage(1, 3, 3), costRow(1, billedCost), costRow(2, billedCost))},
		{name: "nothing settled", resp: answer(coverage(1, 4, 1))},
		{name: "day without a charge", resp: answer(coverage(1, 4, 3), costRow(1, billedCost), noCharge)},
		{
			name: "several bills on one day",
			resp: answer(coverage(1, 4, 2), costRow(1, billedCost), costRow(1, billedCost)),
		},
		{name: "results out of order", resp: answer(coverage(1, 3, 3), costRow(2, billedCost), costRow(1, billedCost))},
		{name: "estimates outside settled days", resp: answer(coverage(2, 5, 3),
			costRow(1, estimatedCost), costRow(2, billedCost), costRow(3, estimatedCost), costRow(5, estimatedCost))},
		{
			name: "bill outside coverage",
			resp: answer(coverage(2, 4, 3), costRow(1, billedCost), costRow(2, billedCost)),
		},
		{name: "unmarked result beside a bill", resp: answer(coverage(1, 3, 2),
			costRow(1, billedCost), costRow(1, unspecifiedCost))},
		{name: "impact-only estimate on a settled day", resp: answer(coverage(1, 3, 2),
			costRow(1, billedCost), impactOnlyRow(1, estimatedCost))},
		{name: "missing first day", resp: answer(coverage(1, 4, 3), costRow(2, billedCost)),
			wantErr: plugintesting.ErrMissingBilledDay, wantMsg: "2026-03-01"},
		{name: "missing last settled day", resp: answer(coverage(1, 4, 3), costRow(1, billedCost)),
			wantErr: plugintesting.ErrMissingBilledDay, wantMsg: "2026-03-02"},
		{name: "window total on the first day", resp: answer(coverage(1, 15, 13), costRow(1, billedCost)),
			wantErr: plugintesting.ErrMissingBilledDay, wantMsg: "2026-03-02"},
		{name: "no results", resp: answer(coverage(1, 4, 3)),
			wantErr: plugintesting.ErrMissingBilledDay, wantMsg: "2026-03-01"},
		{name: "unmarked result is not a bill", resp: answer(coverage(1, 3, 2), costRow(1, unspecifiedCost)),
			wantErr: plugintesting.ErrMissingBilledDay, wantMsg: "2026-03-01"},
		{name: "impact-only row is not a bill", resp: answer(coverage(1, 3, 2), impactOnlyRow(1, billedCost)),
			wantErr: plugintesting.ErrMissingBilledDay, wantMsg: "2026-03-01"},
		{name: "estimate on a settled day", resp: answer(coverage(1, 4, 3),
			costRow(1, billedCost), costRow(2, billedCost), noonEstimate),
			wantErr: plugintesting.ErrEstimatedSettledDay, wantMsg: "results[2]"},
		{name: "bill not at midnight", resp: answer(coverage(1, 3, 2), noonBill),
			wantErr: plugintesting.ErrInvalidBilledCoverage, wantMsg: "results[0].timestamp"},
		{name: "undated bill", resp: answer(coverage(1, 3, 1), undatedBill),
			wantErr: plugintesting.ErrInvalidBilledCoverage, wantMsg: "results[0].timestamp"},
		{name: "undated estimate", resp: answer(coverage(1, 3, 1), undatedEstimate),
			wantErr: plugintesting.ErrInvalidBilledCoverage, wantMsg: "results[0].timestamp"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			err := plugintesting.ValidateBilledCoverage(tc.resp)
			if tc.wantErr == nil {
				require.NoError(t, err)
				return
			}
			require.ErrorIs(t, err, tc.wantErr)
			assert.Contains(t, err.Error(), tc.wantMsg)
		})
	}
}

func TestValidateBilledCoveragePartialAnswer(t *testing.T) {
	missing := func() *pbc.GetActualCostResponse { return answer(coverage(1, 4, 3), costRow(2, billedCost)) }

	first := missing()
	first.NextPageToken = "next"
	require.NoError(t, plugintesting.ValidateBilledCoverage(first), "more pages follow")

	last := missing()
	last.TotalCount = 2
	require.NoError(t, plugintesting.ValidateBilledCoverage(last), "total_count shows earlier results")

	whole := missing()
	whole.TotalCount = 1
	require.ErrorIs(t, plugintesting.ValidateBilledCoverage(whole), plugintesting.ErrMissingBilledDay)

	first.Results = append(first.Results, costRow(1, estimatedCost))
	require.ErrorIs(t, plugintesting.ValidateBilledCoverage(first), plugintesting.ErrEstimatedSettledDay)

	first.BilledCoverage.End = nil
	require.ErrorIs(t, plugintesting.ValidateBilledCoverage(first), plugintesting.ErrInvalidBilledCoverage)
}

func TestValidateBilledCoverageLongRangeStopsAtFirstGap(t *testing.T) {
	c := &pbc.BilledCoverage{
		Start:         timestamppb.New(time.Date(1, 1, 1, 0, 0, 0, 0, time.UTC)),
		End:           timestamppb.New(time.Date(9999, 12, 31, 0, 0, 0, 0, time.UTC)),
		SettledBefore: timestamppb.New(time.Date(9999, 12, 31, 0, 0, 0, 0, time.UTC)),
	}
	err := plugintesting.ValidateBilledCoverage(answer(c, costRow(1, billedCost)))
	require.ErrorIs(t, err, plugintesting.ErrMissingBilledDay)
	assert.Contains(t, err.Error(), "0001-01-01")
}

func TestActualCostValidatorAppliesCoverage(t *testing.T) {
	require.NoError(t, plugintesting.ValidateActualCostResponse(answer(coverage(1, 3, 2), costRow(1, billedCost))))
	require.ErrorIs(t, plugintesting.ValidateActualCostResponse(answer(coverage(1, 3, 2), costRow(2, billedCost))),
		plugintesting.ErrMissingBilledDay)
	require.ErrorIs(t, plugintesting.ValidateActualCostResponse(answer(coverage(1, 3, 2))),
		plugintesting.ErrMissingBilledDay, "an empty answer is checked too")
	require.NoError(t, plugintesting.ValidateActualCostResponse(answer(nil)))
}

// coveragePages splits a valid three-day answer into one page per day.
func coveragePages() []*pbc.GetActualCostResponse {
	pages := []*pbc.GetActualCostResponse{
		answer(coverage(1, 5, 4), costRow(1, billedCost)),
		answer(coverage(1, 5, 4), costRow(2, billedCost)),
		answer(coverage(1, 5, 4), costRow(3, billedCost), costRow(4, estimatedCost)),
	}
	pages[0].NextPageToken = "1"
	pages[1].NextPageToken = "2"
	return pages
}

func TestValidateBilledCoveragePages(t *testing.T) {
	type pages = []*pbc.GetActualCostResponse
	cases := []struct {
		name    string
		change  func(pages) pages
		wantErr error
		wantMsg string
	}{
		{name: "valid split", change: func(p pages) pages { return p }},
		{name: "no pages", change: func(pages) pages { return nil }},
		{name: "no coverage, more pages to fetch", change: func(p pages) pages {
			p[0].BilledCoverage = nil
			return p[:1]
		}},
		{name: "missing day", change: func(p pages) pages { p[1].Results = nil; return p },
			wantErr: plugintesting.ErrMissingBilledDay, wantMsg: "2026-03-02"},
		{name: "coverage differs", change: func(p pages) pages { p[2].BilledCoverage = coverage(1, 5, 3); return p },
			wantErr: plugintesting.ErrBilledCoveragePages, wantMsg: "page 2"},
		{name: "coverage only on the first page", change: func(p pages) pages { p[1].BilledCoverage = nil; return p },
			wantErr: plugintesting.ErrBilledCoveragePages, wantMsg: "page 1"},
		{
			name:    "coverage missing on the first page",
			change:  func(p pages) pages { p[0].BilledCoverage = nil; return p },
			wantErr: plugintesting.ErrBilledCoveragePages,
			wantMsg: "page 1",
		},
		{name: "last page not fetched", change: func(p pages) pages { return p[:2] },
			wantErr: plugintesting.ErrBilledCoveragePages, wantMsg: "next_page_token"},
		{name: "total_count shows a charge from another page", change: func(p pages) pages {
			p[2].Results = append(p[2].Results, costRow(1, billedCost), costRow(2, billedCost))
			p[2].TotalCount = 6
			return p[2:]
		}, wantErr: plugintesting.ErrBilledCoveragePages, wantMsg: "4 results but total_count is 6"},
		{name: "two answers joined", change: func(p pages) pages {
			return append(p, coveragePages()...)
		}, wantErr: plugintesting.ErrBilledCoveragePages, wantMsg: "page 2 has no next_page_token"},
		{name: "a page twice", change: func(p pages) pages { return append(p[:1:1], p...) },
			wantErr: plugintesting.ErrBilledCoveragePages, wantMsg: "page 1 repeats"},
		{name: "more results than total_count", change: func(p pages) pages { p[0].TotalCount = 3; return p },
			wantErr: plugintesting.ErrBilledCoveragePages, wantMsg: "4 results but total_count is 3"},
		{name: "bill that is not a number", change: func(p pages) pages { p[0].Results[0].Cost = math.NaN(); return p },
			wantErr: plugintesting.ErrInvalidBilledCoverage, wantMsg: "results[0].cost"},
		{name: "infinite bill", change: func(p pages) pages { p[0].Results[0].Cost = math.Inf(1); return p },
			wantErr: plugintesting.ErrInvalidBilledCoverage, wantMsg: "results[0].cost"},
		{name: "negative bill", change: func(p pages) pages { p[0].Results[0].Cost = -1; return p },
			wantErr: plugintesting.ErrInvalidBilledCoverage, wantMsg: "results[0].cost"},
		{name: "total_count reached", change: func(p pages) pages { p[2].TotalCount = 4; return p }},
		{name: "estimate on a settled day of a later page", change: func(p pages) pages {
			p[2].Results = append(p[2].Results, costRow(1, estimatedCost))
			return p
		}, wantErr: plugintesting.ErrEstimatedSettledDay, wantMsg: "page 2 results[2]"},
		{name: "malformed coverage", change: func(p pages) pages {
			for _, page := range p {
				page.BilledCoverage.Start = nil
			}
			return p
		}, wantErr: plugintesting.ErrInvalidBilledCoverage, wantMsg: "billed_coverage.start"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			err := plugintesting.ValidateBilledCoveragePages(tc.change(coveragePages()))
			if tc.wantErr == nil {
				require.NoError(t, err)
				return
			}
			require.ErrorIs(t, err, tc.wantErr)
			assert.Contains(t, err.Error(), tc.wantMsg)
		})
	}
}

func TestKeepableBilledDays(t *testing.T) {
	pages := coveragePages()
	extra := costRow(1, billedCost)
	extra.Cost = 0.5
	pages[2].Results = append(
		pages[2].Results,
		extra,
		costRow(1, unspecifiedCost),
		costRow(9, billedCost),
		costRow(4, billedCost),
	)

	days, err := plugintesting.KeepableBilledDays(pages)
	require.NoError(t, err)
	require.Len(t, days, 3, "day 4 has not settled and day 9 is not covered")
	for i, day := range days {
		assert.Equal(t, coverageDay(i+1).AsTime(), day.Day)
	}
	assert.Equal(t, []*pbc.ActualCostResult{pages[0].GetResults()[0], extra}, days[0].Results,
		"bills for one day are joined across pages, without the unmarked row")
	assert.Len(t, days[1].Results, 1)
	assert.Len(t, days[2].Results, 1)
}

func TestKeepableBilledDaysWithoutDays(t *testing.T) {
	for name, pages := range map[string][]*pbc.GetActualCostResponse{
		"no pages":        nil,
		"no coverage":     {answer(nil, costRow(1, billedCost))},
		"nothing settled": {answer(coverage(1, 3, 1), costRow(1, billedCost))},
	} {
		days, err := plugintesting.KeepableBilledDays(pages)
		require.NoError(t, err, name)
		assert.Empty(t, days, name)
	}

	days, err := plugintesting.KeepableBilledDays(coveragePages()[:2])
	require.ErrorIs(t, err, plugintesting.ErrBilledCoveragePages)
	assert.Nil(t, days, "an incomplete answer yields no days")
}

// unsplitExample answers ten settled days of $12 usage and one $100 fee for all of them.
func unsplitExample(c *pbc.BilledCoverage) *pbc.GetActualCostResponse {
	var rows []*pbc.ActualCostResult
	for day := 1; day <= 10; day++ {
		usage := costRow(day, billedCost)
		usage.Cost = 12
		rows = append(rows, usage)
	}
	fee := costRow(1, billedCost)
	fee.Cost = 100
	fee.FocusRecord = &pbc.FocusCostRecord{ChargePeriodStart: coverageDay(1), ChargePeriodEnd: coverageDay(11)}
	return answer(c, append(rows, fee)...)
}

func TestUnsplitChargeKeepsItsPlaceInTheTotal(t *testing.T) {
	for name, c := range map[string]*pbc.BilledCoverage{"no coverage": nil, "coverage": coverage(1, 11, 11)} {
		t.Run(name, func(t *testing.T) {
			resp := unsplitExample(c)
			require.NoError(t, plugintesting.ValidateActualCostResponse(resp))
			require.NoError(t, plugintesting.ValidateBilledCoveragePages([]*pbc.GetActualCostResponse{resp}))
			total := 0.0
			for _, row := range resp.GetResults() {
				total += row.GetCost()
			}
			assert.InDelta(t, 220, total, 1e-9)
		})
	}

	days, err := plugintesting.KeepableBilledDays([]*pbc.GetActualCostResponse{unsplitExample(coverage(1, 11, 11))})
	require.ErrorIs(t, err, plugintesting.ErrBilledResultNotDaily)
	assert.Nil(t, days, "never a $112 day")
	for _, want := range []string{"results[10]", "2026-03-01", "2026-03-11", "split_charge"} {
		assert.Contains(t, err.Error(), want)
	}
}

func TestKeepableBilledDaysNeedsDailyBills(t *testing.T) {
	hour := func(day, hours int) *timestamppb.Timestamp {
		return timestamppb.New(coverageDay(day).AsTime().Add(time.Duration(hours) * time.Hour))
	}
	cases := []struct {
		name       string
		start, end *timestamppb.Timestamp
		wantErr    bool
	}{
		{name: "nothing stated"},
		{name: "exactly the day", start: coverageDay(2), end: coverageDay(3)},
		{name: "part of the day", start: hour(2, 5), end: hour(2, 6)},
		{name: "no length", start: coverageDay(2), end: coverageDay(2)},
		{name: "only a start on the day", start: hour(2, 23)},
		{name: "only an end at the next midnight", end: coverageDay(3)},
		{name: "several days", start: coverageDay(2), end: coverageDay(5), wantErr: true},
		{name: "across midnight", start: hour(2, 12), end: hour(3, 12), wantErr: true},
		{name: "another day", start: coverageDay(1), end: coverageDay(2), wantErr: true},
		{name: "only a start on another day", start: coverageDay(3), wantErr: true},
		{name: "only an end after the next midnight", end: hour(3, 1), wantErr: true},
		{name: "only an end at the start of the day", end: coverageDay(2), wantErr: true},
		{name: "start after end", start: hour(2, 6), end: hour(2, 5), wantErr: true},
		{name: "invalid start", start: &timestamppb.Timestamp{Nanos: -1}, wantErr: true},
	}
	for _, tc := range cases {
		for name, settledBefore := range map[string]int{"settled": 3, "not settled": 1} {
			t.Run(tc.name+", "+name, func(t *testing.T) {
				bill := costRow(2, billedCost)
				bill.FocusRecord = &pbc.FocusCostRecord{ChargePeriodStart: tc.start, ChargePeriodEnd: tc.end}
				pages := []*pbc.GetActualCostResponse{
					answer(coverage(1, 5, settledBefore), costRow(1, billedCost)),
					answer(coverage(1, 5, settledBefore), bill),
				}
				pages[0].NextPageToken = "1"
				require.NoError(t, plugintesting.ValidateBilledCoveragePages(pages))
				days, err := plugintesting.KeepableBilledDays(pages)
				if !tc.wantErr {
					require.NoError(t, err)
					assert.Len(t, days, settledBefore-1)
					return
				}
				require.ErrorIs(t, err, plugintesting.ErrBilledResultNotDaily)
				assert.Contains(t, err.Error(), "page 1 results[0]")
				assert.Nil(t, days)
			})
		}
	}

	estimate, impact := costRow(3, estimatedCost), impactOnlyRow(1, billedCost)
	long := &pbc.FocusCostRecord{ChargePeriodStart: coverageDay(1), ChargePeriodEnd: coverageDay(9)}
	estimate.FocusRecord, impact.FocusRecord = long, long
	_, err := plugintesting.KeepableBilledDays([]*pbc.GetActualCostResponse{
		answer(coverage(1, 5, 2), costRow(1, billedCost), estimate, impact),
	})
	require.NoError(t, err, "only bills that report a cost must be daily")
}

func TestKeepableBilledDaysRefusesABadSplit(t *testing.T) {
	badSplit := func(settledBefore int) []*pbc.GetActualCostResponse {
		pages := []*pbc.GetActualCostResponse{
			answer(coverage(1, 3, settledBefore), shareRow(1, 55)),
			answer(coverage(1, 3, settledBefore), shareRow(2, 55)),
		}
		pages[0].NextPageToken = "1"
		pages[0].TotalCount, pages[1].TotalCount = 2, 2
		return pages
	}
	for name, settledBefore := range map[string]int{"settled": 3, "nothing settled": 1} {
		t.Run(name, func(t *testing.T) {
			pages := badSplit(settledBefore)
			require.NoError(t, plugintesting.ValidateBilledCoveragePages(pages))
			for _, page := range pages {
				require.NoError(t, plugintesting.ValidateActualCostResponse(page))
			}
			days, err := plugintesting.KeepableBilledDays(pages)
			require.ErrorIs(t, err, plugintesting.ErrSplitChargeExceeded)
			assert.Nil(t, days)
		})
	}

	uncovered := badSplit(3)
	for _, page := range uncovered {
		page.BilledCoverage = nil
	}
	days, err := plugintesting.KeepableBilledDays(uncovered)
	require.NoError(t, err, "without coverage there are no days to keep")
	assert.Empty(t, days)
}
