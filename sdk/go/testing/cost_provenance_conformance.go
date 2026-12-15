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
	"time"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	pbc "github.com/rshade/finfocus-spec/sdk/go/proto/finfocus/v1"
)

const (
	// maxProvenanceCheckPages bounds how many actual-cost pages the provenance check follows.
	maxProvenanceCheckPages = 100
	// provenanceCheckPageSize keeps pages small so the check reaches pages past the first.
	provenanceCheckPageSize = 10
)

func createGetActualCostProvenanceRPCTest() func(*TestHarness) TestResult {
	return testGetActualCostProvenance
}

// testGetActualCostProvenance checks that every actual-cost result carries a defined
// provenance, following page tokens until the last page, a repeated token, or
// maxProvenanceCheckPages. NotFound and Unavailable mean no data and pass. A first-page
// Unimplemented passes only for a plugin that declares no capabilities; a plugin that
// declares actual cost and answers Unimplemented fails. An undefined provenance and an
// invalid impact-only marker are separate failures, and the details name which one.
func testGetActualCostProvenance(harness *TestHarness) TestResult {
	start := time.Now()
	ctx, cancel := context.WithTimeout(context.Background(), DefaultTestTimeoutSeconds*time.Second)
	defer cancel()

	from, to := CreateTimeRange(HoursPerDay)
	req := &pbc.GetActualCostRequest{
		ResourceId: testResourceID,
		Resource:   harness.SampleResource(),
		Start:      from,
		End:        to,
		PageSize:   provenanceCheckPageSize,
	}
	checked := 0
	seen := map[string]struct{}{}
	for page := range maxProvenanceCheckPages {
		resp, err := harness.Client().GetActualCost(ctx, req)
		if err != nil {
			return provenanceRPCErrorResult(harness, err, page, start)
		}
		if pageErr := checkPageProvenance(resp.GetResults(), page); pageErr != nil {
			return TestResult{
				Method: MethodGetActualCost, Category: CategoryRPCCorrectness, Duration: time.Since(start),
				Error: pageErr, Details: provenanceFailureDetails(pageErr),
			}
		}
		checked += len(resp.GetResults())
		token := resp.GetNextPageToken()
		if _, repeated := seen[token]; token == "" || repeated {
			break
		}
		seen[token] = struct{}{}
		req.PageToken = token
	}
	return TestResult{
		Method: MethodGetActualCost, Category: CategoryRPCCorrectness, Success: true,
		Duration: time.Since(start), Details: fmt.Sprintf("Checked provenance on %d actual cost results", checked),
	}
}

func provenanceFailureDetails(err error) string {
	if errors.Is(err, ErrInvalidImpactOnly) {
		return "Actual cost result has an invalid impact-only marker"
	}
	return "Actual cost result has an undefined provenance"
}

func checkPageProvenance(results []*pbc.ActualCostResult, page int) error {
	for i, result := range results {
		if err := ValidateActualCostImpact(result); err != nil {
			return fmt.Errorf("page %d results[%d]: %w", page, i, err)
		}
		if err := ValidateCostProvenance(result.GetProvenance()); err != nil {
			return fmt.Errorf("page %d results[%d]: %w", page, i, err)
		}
	}
	return nil
}

func provenanceRPCErrorResult(harness *TestHarness, err error, page int, start time.Time) TestResult {
	result := TestResult{Method: MethodGetActualCost, Category: CategoryRPCCorrectness, Duration: time.Since(start)}
	switch code := status.Code(err); {
	case code == codes.NotFound || code == codes.Unavailable:
		result.Success = true
		result.Details = detailsNoDataAvailable
	case code == codes.Unimplemented && page == 0 && len(harness.capabilities.values) == 0:
		result.Success = true
		result.Details = "Plugin does not serve actual cost; check skipped"
	case code == codes.Unimplemented && page == 0:
		result.Error = fmt.Errorf("declared %s but %s returned Unimplemented",
			pbc.PluginCapability_PLUGIN_CAPABILITY_ACTUAL_COSTS, MethodGetActualCost)
		result.Details = "Declared capability returned Unimplemented"
	default:
		result.Error = err
		result.Details = MethodGetActualCost + " RPC failed with unexpected error"
	}
	return result
}
