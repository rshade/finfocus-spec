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
	"time"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	pbc "github.com/rshade/finfocus-spec/sdk/go/proto/finfocus/v1"
)

// supportLifecycleTest returns the Standard check that a support_lifecycle on a projected
// cost response is well formed. A plugin that omits the field, or does not serve projected
// cost, passes.
func supportLifecycleTest() ConformanceSuiteTest {
	return ConformanceSuiteTest{
		Name: "RPCCorrectness_GetProjectedCostSupportLifecycle",
		Description: "Validates that a support_lifecycle on a GetProjectedCost response is well formed; " +
			"a response without one passes",
		Category: CategoryRPCCorrectness,
		MinLevel: ConformanceLevelStandard,
		TestFunc: withCapability(
			pbc.PluginCapability_PLUGIN_CAPABILITY_PROJECTED_COSTS,
			testGetProjectedCostSupportLifecycle,
		),
	}
}

func testGetProjectedCostSupportLifecycle(harness *TestHarness) TestResult {
	start := time.Now()
	ctx, cancel := context.WithTimeout(context.Background(), DefaultTestTimeoutSeconds*time.Second)
	defer cancel()

	resp, err := harness.Client().GetProjectedCost(ctx, &pbc.GetProjectedCostRequest{
		Resource: harness.SampleResource(),
	})
	duration := time.Since(start)
	result := TestResult{Method: MethodGetProjectedCost, Category: CategoryRPCCorrectness, Duration: duration}

	if err != nil {
		if status.Code(err) == codes.Unimplemented {
			result.Success = true
			result.Details = "Plugin does not serve projected cost; check skipped"
			return result
		}
		result.Error = err
		result.Details = MethodGetProjectedCost + " RPC failed for the sample resource"
		return result
	}

	if lifecycle := resp.GetSupportLifecycle(); lifecycle != nil {
		if valErr := ValidateSupportLifecycle(lifecycle); valErr != nil {
			result.Error = valErr
			result.Details = "support_lifecycle on the projected cost response is invalid"
			return result
		}
	}
	result.Success = true
	result.Details = "support_lifecycle is absent or well formed"
	return result
}
