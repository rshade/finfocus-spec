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
	"context"
	"errors"
	"fmt"
	"math"
	"slices"
	"time"

	pbc "github.com/rshade/finfocus-spec/sdk/go/proto/finfocus/v1"
)

// splitCheckShortDays is the second window. It lies inside the first one, so each of its
// days must have the same shares in both answers.
const splitCheckShortDays = 7

// testGetActualCostSplitCharges asks for the last 14 whole UTC days and checks the shares
// of split charges and, on pages with billed_coverage, that every bill is one UTC day. When
// the last 7 days hold shares, it asks for those days alone and compares. It skips, as a
// passing result, when the plugin returns neither shares nor coverage, or does not answer
// the 14-day window and the pages it did return break no rule.
func testGetActualCostSplitCharges(harness *TestHarness) TestResult {
	start := time.Now()
	ctx, cancel := context.WithTimeout(context.Background(), DefaultTestTimeoutSeconds*time.Second)
	defer cancel()

	result := TestResult{Method: MethodGetActualCost, Category: CategoryRPCCorrectness}
	details, err := checkSplitCharges(ctx, harness)
	result.Duration = time.Since(start)
	result.Success, result.Error, result.Details = err == nil, err, details
	if err != nil {
		result.Details = "Split charges or daily bills do not hold for the answer"
	}
	return result
}

func checkSplitCharges(ctx context.Context, harness *TestHarness) (string, error) {
	end := lastUTCMidnight()
	long := fetchActualCostPages(ctx, harness, coverageCheckDays, end)
	if len(long.pages) > 0 && !slices.ContainsFunc(long.pages, hasSharesOrCoverage) {
		return skippedDetailPrefix + "the plugin returns neither split charges nor billed coverage", nil
	}
	if long.repeated {
		// The pages may hold the same share twice, so their totals prove nothing.
		return skippedDetailPrefix + "the plugin repeats a page token", nil
	}
	longShares, err := validateSharesAndDailyBills(long.pages)
	if err != nil {
		return "", err
	}
	if long.err != nil || long.truncated {
		if skip := long.skipReason(); skip != "" {
			return skippedDetailPrefix + skip, nil
		}
		return "", fmt.Errorf("page %d: %w", len(long.pages), long.err)
	}

	from := end.AddDate(0, 0, -splitCheckShortDays)
	want := sharesByDay(long.pages, from, end)
	if len(want) == 0 {
		return fmt.Sprintf("Checked split charges and daily bills on %d pages", len(long.pages)), nil
	}
	short := fetchActualCostPages(ctx, harness, splitCheckShortDays, end)
	if !short.repeated {
		shortShares, shortErr := validateSharesAndDailyBills(short.pages)
		if shortErr == nil {
			shortErr = longShares.checkSameCharges(shortShares)
		}
		if shortErr != nil {
			return "", fmt.Errorf("%d-day window: %w", splitCheckShortDays, shortErr)
		}
	}
	if !short.whole() {
		return fmt.Sprintf("Checked split charges and daily bills on %d pages; the %d-day window was not answered",
			len(long.pages), splitCheckShortDays), nil
	}
	if err = compareShares(want, sharesByDay(short.pages, from, end)); err != nil {
		return "", err
	}
	return fmt.Sprintf("Checked split charges and daily bills on %d pages and compared two windows",
		len(long.pages)), nil
}

func hasSharesOrCoverage(page *pbc.GetActualCostResponse) bool {
	return hasBilledCoverage(page) || slices.ContainsFunc(page.GetResults(), func(r *pbc.ActualCostResult) bool {
		return r.GetSplitCharge() != nil
	})
}

// shareDay identifies the shares of one charge on one UTC day.
type shareDay struct {
	chargeID string
	day      time.Time
}

// dayShares is the total of a charge's shares on one day.
type dayShares struct {
	total, chargeCost float64
}

func sharesByDay(pages []*pbc.GetActualCostResponse, from, to time.Time) map[shareDay]dayShares {
	shares := map[shareDay]dayShares{}
	for _, page := range pages {
		for _, result := range page.GetResults() {
			charge, day := result.GetSplitCharge(), utcDay(result.GetTimestamp())
			if charge == nil || day.Before(from) || !day.Before(to) {
				continue
			}
			key := shareDay{chargeID: charge.GetChargeId(), day: day}
			shares[key] = dayShares{total: shares[key].total + result.GetCost(), chargeCost: charge.GetChargeCost()}
		}
	}
	return shares
}

// compareShares reports a charge whose shares on a day differ between the two windows. A
// day without shares counts as zero.
func compareShares(long, short map[shareDay]dayShares) error {
	keys := make(map[shareDay]struct{}, len(long))
	for key := range long {
		keys[key] = struct{}{}
	}
	for key := range short {
		keys[key] = struct{}{}
	}
	var problems []string
	for key := range keys {
		tolerance := allocationTolerance(max(long[key].chargeCost, short[key].chargeCost), DefaultConservationEpsilon)
		if math.Abs(long[key].total-short[key].total) > tolerance {
			problems = append(problems, fmt.Sprintf(
				"%s: shares of charge %q total %v in a %d-day window and %v in a %d-day one",
				key.day.Format(time.DateOnly), key.chargeID,
				long[key].total, coverageCheckDays, short[key].total, splitCheckShortDays))
		}
	}
	if len(problems) == 0 {
		return nil
	}
	slices.Sort(problems)
	return errors.New("a share must not depend on the requested window: " + problems[0])
}
