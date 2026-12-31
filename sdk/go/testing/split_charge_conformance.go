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
// the answer holds shares, it asks for the last 7 days alone and compares those days. It skips, as a
// passing result, when the plugin returns neither shares nor coverage, or when it repeats a
// page token or does not answer the 14-day window and the pages it did return break no rule.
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
	longShares, err := long.validateShares()
	if err != nil {
		return "", err
	}
	if long.repeated {
		return skippedDetailPrefix + "the plugin repeats a page token", nil
	}
	if long.err != nil || long.truncated {
		if skip := long.skipReason(); skip != "" {
			return skippedDetailPrefix + skip, nil
		}
		return "", fmt.Errorf("page %d: %w", len(long.pages), long.err)
	}

	if len(longShares.charges) == 0 {
		return fmt.Sprintf("Checked split charges and daily bills on %d pages", len(long.pages)), nil
	}
	short := fetchActualCostPages(ctx, harness, splitCheckShortDays, end)
	shortShares, err := short.validateShares()
	if err == nil {
		err = longShares.checkSameCharges(shortShares)
	}
	if err != nil {
		return "", fmt.Errorf("%d-day window: %w", splitCheckShortDays, err)
	}
	if short.err != nil && short.skipReason() == "" {
		return "", fmt.Errorf("%d-day window: page %d: %w", splitCheckShortDays, len(short.pages), short.err)
	}
	if !short.whole() {
		return fmt.Sprintf("Checked split charges and daily bills on %d pages; the %d-day window was not answered",
			len(long.pages), splitCheckShortDays), nil
	}
	from := end.AddDate(0, 0, -splitCheckShortDays)
	if err = compareShares(sharesByTime(long.pages, from, end), sharesByTime(short.pages, from, end)); err != nil {
		return "", err
	}
	return fmt.Sprintf("Checked split charges and daily bills on %d pages and compared two windows",
		len(long.pages)), nil
}

// validateShares applies the rules on shares and daily bills to the pages that were read.
// Pages behind a repeated token may hold the same share twice, so their totals prove
// nothing and are not checked.
func (a actualCostAnswer) validateShares() (splitLedger, error) {
	if a.repeated {
		return validateEachShareAndDailyBill(a.pages)
	}
	return validateSharesAndDailyBills(a.pages)
}

func hasSharesOrCoverage(page *pbc.GetActualCostResponse) bool {
	return hasBilledCoverage(page) || slices.ContainsFunc(page.GetResults(), func(r *pbc.ActualCostResult) bool {
		return r.GetSplitCharge() != nil
	})
}

// shareTime identifies the shares of one charge that carry the same timestamp.
type shareTime struct {
	chargeID string
	at       time.Time
}

func sharesByTime(pages []*pbc.GetActualCostResponse, from, to time.Time) map[shareTime]float64 {
	shares := map[shareTime]float64{}
	for _, page := range pages {
		for _, result := range page.GetResults() {
			charge, at := result.GetSplitCharge(), result.GetTimestamp().AsTime()
			if charge == nil || at.Before(from) || !at.Before(to) {
				continue
			}
			shares[shareTime{chargeID: charge.GetChargeId(), at: at}] += result.GetCost()
		}
	}
	return shares
}

// compareShares reports a charge whose shares at one time differ between the two windows.
// A time without shares counts as zero. The tolerance follows the shares, not the charge,
// because one part in a million of a large charge can be a whole share.
func compareShares(long, short map[shareTime]float64) error {
	keys := make(map[shareTime]struct{}, len(long))
	for key := range long {
		keys[key] = struct{}{}
	}
	for key := range short {
		keys[key] = struct{}{}
	}
	var problems []string
	for key := range keys {
		tolerance := allocationTolerance(max(long[key], short[key]), DefaultConservationEpsilon)
		if math.Abs(long[key]-short[key]) > tolerance {
			problems = append(problems, fmt.Sprintf(
				"%s: shares of charge %q total %v in a %d-day window and %v in a %d-day one",
				key.at.Format(time.RFC3339), key.chargeID,
				long[key], coverageCheckDays, short[key], splitCheckShortDays))
		}
	}
	if len(problems) == 0 {
		return nil
	}
	slices.Sort(problems)
	return errors.New("a share must not depend on the requested window: " + problems[0])
}
