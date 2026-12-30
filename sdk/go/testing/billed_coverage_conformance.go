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
	"fmt"
	"slices"
	"time"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/types/known/timestamppb"

	pbc "github.com/rshade/finfocus-spec/sdk/go/proto/finfocus/v1"
)

const (
	// coverageCheckDays is long enough to hold settled days and short enough for
	// providers that keep resource-level data for two weeks.
	coverageCheckDays = 14
	// coverageCheckPageSize splits a daily answer for the window over two pages.
	coverageCheckPageSize = 10
	// maxCoverageCheckPages bounds how many pages the check follows.
	maxCoverageCheckPages = 100

	skipNoCoverage = "the plugin sets no billed coverage"
)

// testGetActualCostBilledCoverage asks for the last 14 whole UTC days and, when any
// page sets billed_coverage, checks the rules over every page. It skips, as a passing
// result, when no page sets coverage or the plugin does not answer the whole window and
// the pages it did return break no rule. Other checks judge the plugin's error codes.
func testGetActualCostBilledCoverage(harness *TestHarness) TestResult {
	start := time.Now()
	ctx, cancel := context.WithTimeout(context.Background(), DefaultTestTimeoutSeconds*time.Second)
	defer cancel()

	result := TestResult{Method: MethodGetActualCost, Category: CategoryRPCCorrectness}
	pages, skip, err := fetchCoveredPages(ctx, harness)
	if err == nil && skip == "" {
		err = ValidateBilledCoveragePages(pages)
	}
	result.Duration = time.Since(start)
	switch {
	case err != nil:
		result.Error = err
		result.Details = "Billed coverage does not hold for the answer"
	case skip != "":
		result.Success = true
		result.Details = skippedDetailPrefix + skip
	default:
		result.Success = true
		result.Details = fmt.Sprintf("Checked billed coverage on %d pages", len(pages))
	}
	return result
}

// fetchCoveredPages returns every page of the answer, or the reason the check does not
// apply. Coverage on only some pages breaks the rules, so one covered page is enough to
// return them all. A repeated page token leaves the last page with a token for
// ValidateBilledCoveragePages to reject.
func fetchCoveredPages(
	ctx context.Context,
	harness *TestHarness,
) ([]*pbc.GetActualCostResponse, string, error) {
	answer := fetchActualCostPages(ctx, harness, coverageCheckDays, lastUTCMidnight())
	covered := slices.ContainsFunc(answer.pages, hasBilledCoverage)
	switch {
	case len(answer.pages) > 0 && !covered:
		return nil, skipNoCoverage, nil
	case answer.err != nil:
		if skip := answer.skipReason(); skip != "" {
			return nil, skip, validatePartialAnswer(answer.pages)
		}
		return nil, "", fmt.Errorf("page %d: %w", len(answer.pages), answer.err)
	case answer.truncated:
		return nil, answer.skipReason(), validatePartialAnswer(answer.pages)
	}
	return answer.pages, "", nil
}

func hasBilledCoverage(page *pbc.GetActualCostResponse) bool { return page.GetBilledCoverage() != nil }

func lastUTCMidnight() time.Time {
	return time.Now().UTC().Truncate(HoursPerDay * time.Hour)
}

// actualCostAnswer is what a plugin returned for one window, as far as it could be read.
type actualCostAnswer struct {
	days  int
	pages []*pbc.GetActualCostResponse
	// err stopped the fetch after pages.
	err error
	// truncated reports that more than maxCoverageCheckPages pages follow.
	truncated bool
	// repeated reports that the last page's token was seen before.
	repeated bool
}

// whole reports that every page was read once.
func (a actualCostAnswer) whole() bool {
	return a.err == nil && !a.truncated && !a.repeated
}

// skipReason says why an answer that is not whole cannot be judged, or returns "" when
// the error is the plugin's fault. A plugin may refuse a window, and its backend may go
// away between pages.
func (a actualCostAnswer) skipReason() string {
	if a.truncated {
		return fmt.Sprintf("the answer has more than %d pages", maxCoverageCheckPages)
	}
	code := status.Code(a.err)
	switch {
	case len(a.pages) == 0, code == codes.NotFound, code == codes.Unavailable, code == codes.Aborted:
		return fmt.Sprintf("the plugin did not answer the %d-day window: %v", a.days, code)
	}
	return ""
}

// fetchActualCostPages asks for the whole UTC days before end and follows the pages until
// the answer ends, a call fails, or a page token repeats.
func fetchActualCostPages(ctx context.Context, harness *TestHarness, days int, end time.Time) actualCostAnswer {
	answer := actualCostAnswer{days: days}
	req := &pbc.GetActualCostRequest{
		ResourceId: testResourceID,
		Resource:   harness.SampleResource(),
		Start:      timestamppb.New(end.AddDate(0, 0, -days)),
		End:        timestamppb.New(end),
		PageSize:   coverageCheckPageSize,
	}
	seen := map[string]struct{}{}
	for range maxCoverageCheckPages {
		resp, err := harness.Client().GetActualCost(ctx, req)
		if err != nil {
			answer.err = err
			return answer
		}
		answer.pages = append(answer.pages, resp)
		token := resp.GetNextPageToken()
		if token == "" {
			return answer
		}
		if _, answer.repeated = seen[token]; answer.repeated {
			return answer
		}
		seen[token] = struct{}{}
		req.PageToken = token
	}
	answer.truncated = true
	return answer
}
