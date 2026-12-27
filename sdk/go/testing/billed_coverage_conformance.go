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
// apply. It reads on after an uncovered page, because coverage on only some pages breaks
// the rules. A repeated page token ends the fetch, which leaves the last page with a token
// for ValidateBilledCoveragePages to reject.
func fetchCoveredPages(
	ctx context.Context,
	harness *TestHarness,
) ([]*pbc.GetActualCostResponse, string, error) {
	const day = HoursPerDay * time.Hour
	today := time.Now().UTC().Truncate(day)
	req := &pbc.GetActualCostRequest{
		ResourceId: testResourceID,
		Resource:   harness.SampleResource(),
		Start:      timestamppb.New(today.Add(-coverageCheckDays * day)),
		End:        timestamppb.New(today),
		PageSize:   coverageCheckPageSize,
	}
	var pages []*pbc.GetActualCostResponse
	covered := false
	seen := map[string]struct{}{}
	for range maxCoverageCheckPages {
		resp, err := harness.Client().GetActualCost(ctx, req)
		if err != nil {
			code := status.Code(err)
			switch {
			case len(pages) > 0 && !covered:
				return nil, skipNoCoverage, nil
			case len(pages) == 0, code == codes.NotFound, code == codes.Unavailable, code == codes.Aborted:
				skip := fmt.Sprintf("the plugin did not answer the %d-day window: %v", coverageCheckDays, code)
				return nil, skip, validatePartialAnswer(pages)
			default:
				return nil, "", fmt.Errorf("page %d: %w", len(pages), err)
			}
		}
		pages = append(pages, resp)
		covered = covered || resp.GetBilledCoverage() != nil
		token := resp.GetNextPageToken()
		if _, repeated := seen[token]; token == "" || repeated {
			if !covered {
				return nil, skipNoCoverage, nil
			}
			return pages, "", nil
		}
		seen[token] = struct{}{}
		req.PageToken = token
	}
	if !covered {
		return nil, skipNoCoverage, nil
	}
	return nil, fmt.Sprintf("the answer has more than %d pages", maxCoverageCheckPages), validatePartialAnswer(pages)
}
