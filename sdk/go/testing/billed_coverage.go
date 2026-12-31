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
	"math"
	"time"

	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/types/known/timestamppb"

	pbc "github.com/rshade/finfocus-spec/sdk/go/proto/finfocus/v1"
)

const secondsPerDay = 24 * 60 * 60

var (
	// ErrInvalidBilledCoverage reports a malformed BilledCoverage, a BILLED or ESTIMATED
	// result whose timestamp cannot be placed on a UTC day, or a BILLED cost that is
	// negative or not finite.
	ErrInvalidBilledCoverage = errors.New("invalid billed coverage")

	// ErrMissingBilledDay reports a settled day with no BILLED result.
	ErrMissingBilledDay = errors.New("settled day has no billed result")

	// ErrEstimatedSettledDay reports an ESTIMATED result on a settled day.
	ErrEstimatedSettledDay = errors.New("estimated result on a settled day")

	// ErrBilledCoveragePages reports pages that carry different coverage or that are
	// not exactly one whole answer.
	ErrBilledCoveragePages = errors.New("billed coverage pages do not form one answer")

	// ErrBilledResultNotDaily reports a BILLED result whose stated charge period is not
	// inside the UTC day it is dated.
	ErrBilledResultNotDaily = errors.New("billed result is not one UTC day")
)

// BilledDay is one settled UTC day of an answer and its BILLED results, in the
// order the plugin sent them. A day may have several, for example one per service.
type BilledDay struct {
	// Day is the UTC midnight that starts the day.
	Day time.Time
	// Results holds the day's BILLED results that report a cost. It is never empty.
	Results []*pbc.ActualCostResult
}

// ValidateBilledCoverage checks one response against the plugin rules on
// BilledCoverage. A response without coverage passes.
//
// Missing settled days are reported only when the response can be a whole answer. A
// response with a next_page_token, or with a total_count above its number of
// results, is one page: its missing days may be on other pages. The last page of an
// answer that sets no total_count looks like a whole answer, so check such pages
// together with ValidateBilledCoveragePages.
func ValidateBilledCoverage(resp *pbc.GetActualCostResponse) error {
	coverage := resp.GetBilledCoverage()
	if coverage == nil {
		return nil
	}
	if err := validateCoverageFields(coverage); err != nil {
		return err
	}
	bills := map[int64][]*pbc.ActualCostResult{}
	if err := collectSettledBills(coverage, resp.GetResults(), bills); err != nil {
		return err
	}
	if resp.GetNextPageToken() != "" || int(resp.GetTotalCount()) > len(resp.GetResults()) {
		return nil
	}
	return requireEverySettledDay(coverage, bills)
}

// ValidateBilledCoveragePages checks every page of one answer, in order, against the
// plugin rules on BilledCoverage: each page carries the same coverage, only the last
// page has no next_page_token, no token repeats, a total_count that is set equals the
// number of joined results, and the rules hold for those results. Pages that all lack
// coverage pass. It checks coverage only; validate each page for
// the other rules.
//
// Pass every page you fetched. A lost page before the last is found only when a settled
// day is left without a bill or total_count is set. Pages read before and after a
// billing correction cannot be told apart: see the snapshot rule on BilledCoverage.
func ValidateBilledCoveragePages(pages []*pbc.GetActualCostResponse) error {
	_, err := settledBills(pages)
	return err
}

// KeepableBilledDays returns the days of one answer that a host can keep, in date
// order: every settled day with its BILLED results. Pass every page, in order: a lost page can
// go unnoticed and leave a day with only some of its charges. Pages
// without coverage give no days, because the plugin makes no promise. Pages that
// break a rule of ValidateBilledCoveragePages give its error and no days. Results on a
// settled day that are not marked BILLED are left out.
//
// Pages with coverage also give an error and no days when a BILLED result states a charge
// period outside its UTC day, or when shares break a rule of ValidateSplitCharges. The
// answer itself stays valid: keep counting its costs, but don't store them as daily bills.
func KeepableBilledDays(pages []*pbc.GetActualCostResponse) ([]BilledDay, error) {
	bills, err := settledBills(pages)
	if err != nil {
		return nil, err
	}
	if len(pages) == 0 || pages[0].GetBilledCoverage() == nil {
		return nil, nil
	}
	if _, err = validateSharesAndDailyBills(pages); err != nil || len(bills) == 0 {
		return nil, err
	}
	coverage := pages[0].GetBilledCoverage()
	days := make([]BilledDay, 0, len(bills))
	for day := coverage.GetStart().GetSeconds(); day < coverage.GetSettledBefore().GetSeconds(); day += secondsPerDay {
		days = append(days, BilledDay{Day: time.Unix(day, 0).UTC(), Results: bills[day]})
	}
	return days, nil
}

// validateSharesAndDailyBills applies the rules on shares to all pages together, and the
// daily rule to each page with coverage. They stay out of ValidateBilledCoveragePages
// because an answer that breaks them still has a correct total. It returns the shares of
// all pages, added up by charge.
func validateSharesAndDailyBills(pages []*pbc.GetActualCostResponse) (splitLedger, error) {
	ledger, err := validateEachShareAndDailyBill(pages)
	if err != nil {
		return splitLedger{}, err
	}
	return ledger, ledger.checkNotExceeded()
}

// validateEachShareAndDailyBill applies the rules that hold even when the pages repeat a
// result. The totals in the ledger it returns are unchecked.
func validateEachShareAndDailyBill(pages []*pbc.GetActualCostResponse) (splitLedger, error) {
	var ledger splitLedger
	for i, page := range pages {
		if page.GetBilledCoverage() != nil {
			if err := requireDailyBills(page.GetResults()); err != nil {
				return splitLedger{}, fmt.Errorf("page %d %w", i, err)
			}
		}
		if err := ledger.addAll(page.GetResults()); err != nil {
			return splitLedger{}, fmt.Errorf("page %d %w", i, err)
		}
	}
	return ledger, nil
}

// requireDailyBills checks every BILLED result that reports a cost, settled or not.
func requireDailyBills(results []*pbc.ActualCostResult) error {
	for i, result := range results {
		focus := result.GetFocusRecord()
		if focus == nil || result.GetCostNotReported() ||
			result.GetProvenance() != pbc.CostProvenance_COST_PROVENANCE_BILLED {
			continue
		}
		start, end := focus.GetChargePeriodStart(), focus.GetChargePeriodEnd()
		day := utcDay(result.GetTimestamp())
		if !periodInside(start, end, day, day.AddDate(0, 0, 1)) {
			return fmt.Errorf("results[%d]: %w: dated %s but its charge period is %s to %s; "+
				"return a longer charge as daily shares with split_charge",
				i, ErrBilledResultNotDaily, day.Format(time.DateOnly), formatInstant(start), formatInstant(end))
		}
	}
	return nil
}

// settledBills validates the pages of one answer and returns its BILLED results by
// settled day, keyed by the Unix seconds of the day's midnight. The map is empty when
// the pages carry no coverage.
func settledBills(pages []*pbc.GetActualCostResponse) (map[int64][]*pbc.ActualCostResult, error) {
	coverage, err := sharedCoverage(pages)
	if err != nil || coverage == nil {
		return nil, err
	}
	if err = requireWholeAnswer(pages); err != nil {
		return nil, err
	}
	bills, err := collectPages(coverage, pages)
	if err != nil {
		return nil, err
	}
	if err = requireEverySettledDay(coverage, bills); err != nil {
		return nil, err
	}
	return bills, nil
}

// validatePartialAnswer applies the rules that hold for any run of pages: the same well
// formed coverage on each, and valid BILLED and ESTIMATED results. It does not report
// missing days or missing pages.
func validatePartialAnswer(pages []*pbc.GetActualCostResponse) error {
	coverage, err := sharedCoverage(pages)
	if err != nil || coverage == nil {
		return err
	}
	_, err = collectPages(coverage, pages)
	return err
}

// sharedCoverage returns the well formed coverage that every page carries, or nil when
// no page carries any.
func sharedCoverage(pages []*pbc.GetActualCostResponse) (*pbc.BilledCoverage, error) {
	var coverage *pbc.BilledCoverage
	for i, page := range pages {
		if i == 0 {
			coverage = page.GetBilledCoverage()
		} else if !proto.Equal(coverage, page.GetBilledCoverage()) {
			return nil, fmt.Errorf("%w: page %d has different billed_coverage than page 0",
				ErrBilledCoveragePages, i)
		}
	}
	if coverage != nil {
		if err := validateCoverageFields(coverage); err != nil {
			return nil, err
		}
	}
	return coverage, nil
}

func collectPages(
	coverage *pbc.BilledCoverage,
	pages []*pbc.GetActualCostResponse,
) (map[int64][]*pbc.ActualCostResult, error) {
	bills := map[int64][]*pbc.ActualCostResult{}
	for i, page := range pages {
		if err := collectSettledBills(coverage, page.GetResults(), bills); err != nil {
			return nil, fmt.Errorf("page %d %w", i, err)
		}
	}
	return bills, nil
}

// requireWholeAnswer rejects pages that show they are not exactly one answer. A lost page
// would leave a day with only some of its charges, and a repeated page or a second answer
// would count charges twice.
func requireWholeAnswer(pages []*pbc.GetActualCostResponse) error {
	last, joined := len(pages)-1, 0
	tokens := make(map[string]struct{}, last)
	for i, page := range pages {
		joined += len(page.GetResults())
		token := page.GetNextPageToken()
		_, repeated := tokens[token]
		switch {
		case i == last && token != "":
			return fmt.Errorf("%w: the last page has a next_page_token", ErrBilledCoveragePages)
		case i < last && token == "":
			return fmt.Errorf("%w: page %d has no next_page_token but is not the last", ErrBilledCoveragePages, i)
		case repeated:
			return fmt.Errorf("%w: page %d repeats an earlier next_page_token", ErrBilledCoveragePages, i)
		}
		tokens[token] = struct{}{}
	}
	for i, page := range pages {
		if total := int(page.GetTotalCount()); total != 0 && total != joined {
			return fmt.Errorf("%w: pages hold %d results but total_count is %d on page %d",
				ErrBilledCoveragePages, joined, total, i)
		}
	}
	return nil
}

func validateCoverageFields(coverage *pbc.BilledCoverage) error {
	start, end, settled := coverage.GetStart(), coverage.GetEnd(), coverage.GetSettledBefore()
	switch {
	case !isUTCMidnight(start):
		return coverageFieldError("start", "must be a UTC midnight")
	case !isUTCMidnight(end):
		return coverageFieldError("end", "must be a UTC midnight")
	case !isUTCMidnight(settled):
		return coverageFieldError("settled_before", "must be a UTC midnight")
	case start.GetSeconds() >= end.GetSeconds():
		return coverageFieldError("end", "must be after start")
	case settled.GetSeconds() < start.GetSeconds() || settled.GetSeconds() > end.GetSeconds():
		return coverageFieldError("settled_before", "must be from start to end")
	}
	if retention := coverage.GetSourceRetention(); retention != nil {
		if retention.CheckValid() != nil || retention.AsDuration() <= 0 {
			return coverageFieldError("source_retention", "must be greater than zero")
		}
	}
	return nil
}

func coverageFieldError(field, reason string) error {
	return fmt.Errorf("%w: billed_coverage.%s %s", ErrInvalidBilledCoverage, field, reason)
}

func isUTCMidnight(ts *timestamppb.Timestamp) bool {
	return ts.IsValid() && ts.GetNanos() == 0 && ts.GetSeconds()%secondsPerDay == 0
}

// collectSettledBills adds each settled day's BILLED results to bills. Results that
// report no cost are skipped.
func collectSettledBills(
	coverage *pbc.BilledCoverage,
	results []*pbc.ActualCostResult,
	bills map[int64][]*pbc.ActualCostResult,
) error {
	start, settled := coverage.GetStart().GetSeconds(), coverage.GetSettledBefore().GetSeconds()
	for i, result := range results {
		if result.GetCostNotReported() {
			continue
		}
		ts := result.GetTimestamp()
		onSettledDay := ts.GetSeconds() >= start && ts.GetSeconds() < settled
		switch result.GetProvenance() {
		case pbc.CostProvenance_COST_PROVENANCE_BILLED:
			if err := validateBilledResult(result); err != nil {
				return fmt.Errorf("results[%d].%w", i, err)
			}
			if onSettledDay {
				bills[ts.GetSeconds()] = append(bills[ts.GetSeconds()], result)
			}
		case pbc.CostProvenance_COST_PROVENANCE_ESTIMATED:
			if !ts.IsValid() {
				return fmt.Errorf("results[%d].timestamp: %w: an estimated result needs a valid timestamp",
					i, ErrInvalidBilledCoverage)
			}
			if onSettledDay {
				return fmt.Errorf("results[%d]: %w %s", i, ErrEstimatedSettledDay, formatDay(ts.GetSeconds()))
			}
		case pbc.CostProvenance_COST_PROVENANCE_UNSPECIFIED:
		}
	}
	return nil
}

func validateBilledResult(result *pbc.ActualCostResult) error {
	if !isUTCMidnight(result.GetTimestamp()) {
		return fmt.Errorf("timestamp: %w: a billed result must start at UTC midnight", ErrInvalidBilledCoverage)
	}
	if cost := result.GetCost(); cost < 0 || math.IsNaN(cost) || math.IsInf(cost, 0) {
		return fmt.Errorf("cost: %w: a billed cost must be finite and not negative", ErrInvalidBilledCoverage)
	}
	return nil
}

// requireEverySettledDay stops at the first gap, so its work is bounded by the number
// of billed days and not by the length of the declared range.
func requireEverySettledDay(coverage *pbc.BilledCoverage, bills map[int64][]*pbc.ActualCostResult) error {
	for day := coverage.GetStart().GetSeconds(); day < coverage.GetSettledBefore().GetSeconds(); day += secondsPerDay {
		if len(bills[day]) == 0 {
			return fmt.Errorf("billed_coverage: %w: %s", ErrMissingBilledDay, formatDay(day))
		}
	}
	return nil
}

func formatDay(seconds int64) string {
	return time.Unix(seconds, 0).UTC().Format(time.DateOnly)
}

func formatInstant(ts *timestamppb.Timestamp) string {
	switch {
	case ts == nil:
		return "unset"
	case !ts.IsValid():
		return "invalid"
	}
	return ts.AsTime().Format(time.RFC3339)
}
