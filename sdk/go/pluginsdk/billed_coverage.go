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

// Errors from the BilledCoverage rules. Each is the same value as the
// plugintesting error of that name.
var (
	// ErrInvalidBilledCoverage reports a malformed BilledCoverage, a BILLED or ESTIMATED
	// result whose timestamp cannot be placed on a UTC day, or a BILLED cost that is
	// negative or not finite.
	ErrInvalidBilledCoverage = plugintesting.ErrInvalidBilledCoverage

	// ErrMissingBilledDay reports a settled day with no BILLED result.
	ErrMissingBilledDay = plugintesting.ErrMissingBilledDay

	// ErrEstimatedSettledDay reports an ESTIMATED result on a settled day.
	ErrEstimatedSettledDay = plugintesting.ErrEstimatedSettledDay

	// ErrBilledCoveragePages reports pages that carry different coverage or that are
	// not exactly one whole answer.
	ErrBilledCoveragePages = plugintesting.ErrBilledCoveragePages
)

// BilledDay is one settled UTC day of an answer and its BILLED results.
type BilledDay = plugintesting.BilledDay

// WithBilledCoverage declares which UTC days the answer's billing data covers. Set it
// only when every BILLED result is one UTC day (see WithActualCostResultSplitCharge), and set the same value on every page.
// It does not validate; ValidateActualCostResponse and ValidateBilledCoveragePages do.
//
// Example:
//
//	resp := pluginsdk.NewActualCostResponse(
//	    pluginsdk.WithResults(results),
//	    pluginsdk.WithBilledCoverage(&pbc.BilledCoverage{
//	        Start:           timestamppb.New(firstDay),
//	        End:             timestamppb.New(today),
//	        SettledBefore:   timestamppb.New(today.AddDate(0, 0, -2)),
//	        SourceRetention: durationpb.New(14 * 24 * time.Hour),
//	    }),
//	)
func WithBilledCoverage(coverage *pbc.BilledCoverage) ActualCostResponseOption {
	return func(resp *pbc.GetActualCostResponse) {
		resp.BilledCoverage = coverage
	}
}

// ValidateBilledCoveragePages checks every page of one answer, in order, against the
// plugin rules on BilledCoverage: each page carries the same coverage, only the last
// page has no next_page_token, no token repeats, a total_count that is set equals the
// number of joined results, and the rules hold for those results. Pages that all lack
// coverage pass. It checks coverage only;
// ValidateActualCostResponse checks the other rules for each page.
//
// Pass every page you fetched. A lost page before the last is found only when a settled
// day is left without a bill or total_count is set. Pages read before and after a
// billing correction cannot be told apart: see the snapshot rule on BilledCoverage.
func ValidateBilledCoveragePages(pages []*pbc.GetActualCostResponse) error {
	return plugintesting.ValidateBilledCoveragePages(pages)
}

// KeepableBilledDays returns the days of one answer that a host can keep, in date
// order: every settled day with its BILLED results. Pass every page, in order: a lost page can
// go unnoticed and leave a day with only some of its charges. Pages
// without coverage give no days, because the plugin makes no promise. Pages that
// break a rule of ValidateBilledCoveragePages give its error and no days. Results on a
// settled day that are not marked BILLED are left out.
//
// Pages with coverage also give an error and no days when a BILLED result states a charge
// period outside its UTC day (ErrBilledResultNotDaily), or when shares break a rule of
// ValidateSplitCharges. The answer itself stays valid: keep counting its costs, but don't
// store them as daily bills.
//
// Results are not summed: they may differ in service or currency.
func KeepableBilledDays(pages []*pbc.GetActualCostResponse) ([]BilledDay, error) {
	return plugintesting.KeepableBilledDays(pages)
}

// ShouldReplaceActualCost reports whether a new amount for a day replaces the stored
// one. BILLED ranks above UNSPECIFIED, which ranks above ESTIMATED, and an amount
// replaces one of the same or lower rank: a later bill corrects an earlier bill, and
// nothing but a bill replaces a bill. Values this SDK does not define rank as
// UNSPECIFIED.
func ShouldReplaceActualCost(stored, incoming pbc.CostProvenance) bool {
	return provenanceStrength(incoming) >= provenanceStrength(stored)
}

func provenanceStrength(p pbc.CostProvenance) int {
	switch p {
	case pbc.CostProvenance_COST_PROVENANCE_BILLED:
		return 1
	case pbc.CostProvenance_COST_PROVENANCE_ESTIMATED:
		return -1
	case pbc.CostProvenance_COST_PROVENANCE_UNSPECIFIED:
		return 0
	default:
		return 0
	}
}
