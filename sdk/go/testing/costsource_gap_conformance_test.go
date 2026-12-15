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
	"context"
	"slices"
	"testing"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	pbc "github.com/rshade/finfocus-spec/sdk/go/proto/finfocus/v1"
	plugintesting "github.com/rshade/finfocus-spec/sdk/go/testing"
)

func TestCostSourceGapChecksRegistered(t *testing.T) {
	want := []string{
		"RPCCorrectness_DryRun",
		"RPCCorrectness_BatchCost",
		"RPCCorrectness_ResolveResourceTypes",
		"RPCCorrectness_GetCarbonEmissions",
		"RPCCorrectness_DismissRecommendation",
		"RPCCorrectness_GetRecommendationHistory",
	}
	found := map[string]plugintesting.ConformanceLevel{}
	for _, test := range plugintesting.RPCCorrectnessTests() {
		found[test.Name] = test.MinLevel
	}
	for _, name := range want {
		if found[name] != plugintesting.ConformanceLevelStandard {
			t.Errorf("%s min level = %v, want Standard", name, found[name])
		}
	}
}

func servedCostCapabilities(extra ...pbc.PluginCapability) []pbc.PluginCapability {
	base := []pbc.PluginCapability{
		pbc.PluginCapability_PLUGIN_CAPABILITY_ACTUAL_COSTS,
		pbc.PluginCapability_PLUGIN_CAPABILITY_PROJECTED_COSTS,
		pbc.PluginCapability_PLUGIN_CAPABILITY_PRICING_SPEC,
		pbc.PluginCapability_PLUGIN_CAPABILITY_BUDGETS,
		pbc.PluginCapability_PLUGIN_CAPABILITY_DRY_RUN,
	}
	return append(base, extra...)
}

func TestDeclaredCarbonUnimplementedFails(t *testing.T) {
	carbon := pbc.PluginCapability_PLUGIN_CAPABILITY_HISTORICAL_CARBON
	plugin := &capabilityPlugin{
		MockPlugin:   plugintesting.NewMockPlugin(),
		capabilities: servedCostCapabilities(carbon),
		implemented:  servedCostCapabilities(),
	}
	result, err := plugintesting.RunStandardConformance(plugin)
	if err != nil {
		t.Fatal(err)
	}
	if result.Passed() {
		t.Fatal("advertised historical carbon returned Unimplemented and passed")
	}
	if !slices.Contains(failedMethods(result), "GetCarbonEmissions") {
		t.Fatalf("carbon check did not fail: %s", plugintesting.FormatCategoryResults(result.Categories))
	}
}

type dismissNotFoundPlugin struct {
	capabilityPlugin
}

func (p *dismissNotFoundPlugin) DismissRecommendation(
	context.Context, *pbc.DismissRecommendationRequest,
) (*pbc.DismissRecommendationResponse, error) {
	return nil, status.Error(codes.NotFound, "unknown recommendation")
}

func TestDismissDisposableNotFoundPasses(t *testing.T) {
	dismiss := pbc.PluginCapability_PLUGIN_CAPABILITY_DISMISS_RECOMMENDATIONS
	plugin := &dismissNotFoundPlugin{capabilityPlugin: capabilityPlugin{
		MockPlugin:   plugintesting.NewMockPlugin(),
		capabilities: servedCostCapabilities(dismiss),
		implemented:  servedCostCapabilities(dismiss),
	}}
	result, err := plugintesting.RunStandardConformance(plugin)
	if err != nil {
		t.Fatal(err)
	}
	if !result.Passed() {
		t.Fatalf("dismiss NotFound failed: %s", plugintesting.FormatCategoryResults(result.Categories))
	}
	if result.Summary.Skipped != 2 {
		t.Fatalf("skipped = %d, want 2", result.Summary.Skipped)
	}
}

type batchUnimplementedPlugin struct {
	capabilityPlugin
}

func (p *batchUnimplementedPlugin) BatchCost(
	context.Context, *pbc.BatchCostRequest,
) (*pbc.BatchCostResponse, error) {
	return nil, status.Error(codes.Unimplemented, "batch is not served")
}

func TestAdvertisedBatchUnimplementedFails(t *testing.T) {
	batch := pbc.PluginCapability_PLUGIN_CAPABILITY_BATCH_COST
	plugin := &batchUnimplementedPlugin{capabilityPlugin: capabilityPlugin{
		MockPlugin:   plugintesting.NewMockPlugin(),
		capabilities: servedCostCapabilities(batch),
		implemented:  servedCostCapabilities(batch),
	}}
	result, err := plugintesting.RunStandardConformance(plugin)
	if err != nil {
		t.Fatal(err)
	}
	if result.Passed() {
		t.Fatal("advertised batch cost returned Unimplemented and passed")
	}
	if !slices.Contains(failedMethods(result), "BatchCost") {
		t.Fatalf("batch check did not fail: %s", plugintesting.FormatCategoryResults(result.Categories))
	}
}

func failedMethods(result *plugintesting.ConformanceResult) []string {
	var methods []string
	for _, category := range result.Categories {
		for _, item := range category.Results {
			if !item.Success {
				methods = append(methods, item.Method)
			}
		}
	}
	return methods
}
