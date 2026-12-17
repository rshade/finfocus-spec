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
	"sync"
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

func TestDeclaredHistoryUnimplementedFails(t *testing.T) {
	history := pbc.PluginCapability_PLUGIN_CAPABILITY_RECOMMENDATION_HISTORY
	plugin := &capabilityPlugin{
		MockPlugin:   plugintesting.NewMockPlugin(),
		capabilities: servedCostCapabilities(history),
		implemented:  servedCostCapabilities(history),
	}
	result, err := plugintesting.RunStandardConformance(plugin)
	if err != nil {
		t.Fatal(err)
	}
	if result.Passed() {
		t.Fatal("advertised recommendation history returned Unimplemented and passed")
	}
	if !slices.Contains(failedMethods(result), "GetRecommendationHistory") {
		t.Fatalf("history check did not fail: %s", plugintesting.FormatCategoryResults(result.Categories))
	}
}

func TestDeclaredHistoryEmptyPagePasses(t *testing.T) {
	history := pbc.PluginCapability_PLUGIN_CAPABILITY_RECOMMENDATION_HISTORY
	plugin := &capabilityPlugin{
		MockPlugin:   plugintesting.NewMockPlugin(),
		capabilities: servedCostCapabilities(history),
		implemented:  servedCostCapabilities(history),
	}
	plugin.RecommendationHistory = &pbc.GetRecommendationHistoryResponse{}
	result, err := plugintesting.RunStandardConformance(plugin)
	if err != nil {
		t.Fatal(err)
	}
	if !result.Passed() {
		t.Fatalf("advertised history with an empty page failed: %s",
			plugintesting.FormatCategoryResults(result.Categories))
	}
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

// fixedLiveRecommendationID is the old fixed dismiss probe. A plugin that already
// serves it must keep that recommendation when the suite probes dismiss.
const fixedLiveRecommendationID = "conformance-disposable-dismiss"

// liveRecommendationPlugin records every dismiss id. A match removes the planted
// recommendation, which is what a fixed probe id would do.
type liveRecommendationPlugin struct {
	capabilityPlugin

	mu            sync.Mutex
	seen          []string
	dismissedLive bool
}

func newLiveRecommendationPlugin(t *testing.T, serveDismiss bool) *liveRecommendationPlugin {
	t.Helper()
	mock := plugintesting.NewMockPlugin()
	recs := mock.RecommendationsConfig.Recommendations
	if len(recs) == 0 || recs[0] == nil {
		t.Fatal("mock recommendations are empty")
	}
	recs[0].Id = fixedLiveRecommendationID
	caps := servedCostCapabilities()
	implemented := servedCostCapabilities()
	if serveDismiss {
		dismiss := pbc.PluginCapability_PLUGIN_CAPABILITY_DISMISS_RECOMMENDATIONS
		caps = append(caps, dismiss)
		implemented = append(implemented, dismiss)
	}
	return &liveRecommendationPlugin{capabilityPlugin: capabilityPlugin{
		MockPlugin:   mock,
		capabilities: caps,
		implemented:  implemented,
	}}
}

func (p *liveRecommendationPlugin) DismissRecommendation(
	_ context.Context, req *pbc.DismissRecommendationRequest,
) (*pbc.DismissRecommendationResponse, error) {
	id := req.GetRecommendationId()
	p.mu.Lock()
	p.seen = append(p.seen, id)
	if id == fixedLiveRecommendationID {
		p.dismissedLive = true
		p.RecommendationsConfig.DismissedIDs = append(p.RecommendationsConfig.DismissedIDs, id)
	}
	serve := slices.Contains(p.implemented, pbc.PluginCapability_PLUGIN_CAPABILITY_DISMISS_RECOMMENDATIONS)
	p.mu.Unlock()
	if !serve {
		return nil, status.Error(codes.Unimplemented, "dismiss is not served")
	}
	return &pbc.DismissRecommendationResponse{Success: true, RecommendationId: id}, nil
}

func (p *liveRecommendationPlugin) assertProbeMissedLive(t *testing.T, wantCalls int) {
	t.Helper()
	p.mu.Lock()
	seen := slices.Clone(p.seen)
	dismissed := p.dismissedLive
	p.mu.Unlock()
	if dismissed {
		t.Fatalf("dismiss probe matched live recommendation %s; ids %q", fixedLiveRecommendationID, seen)
	}
	if len(seen) != wantCalls {
		t.Fatalf("dismiss calls = %d, want %d (%q)", len(seen), wantCalls, seen)
	}
	distinct := make(map[string]struct{}, len(seen))
	for _, id := range seen {
		if id == "" || id == fixedLiveRecommendationID {
			t.Fatalf("probe id %q", id)
		}
		if _, ok := distinct[id]; ok {
			t.Fatalf("probe id repeated: %s", id)
		}
		distinct[id] = struct{}{}
	}
	resp, err := p.GetRecommendations(context.Background(), &pbc.GetRecommendationsRequest{})
	if err != nil {
		t.Fatalf("GetRecommendations: %v", err)
	}
	for _, rec := range resp.GetRecommendations() {
		if rec.GetId() == fixedLiveRecommendationID {
			return
		}
	}
	t.Fatalf("live recommendation %s is missing", fixedLiveRecommendationID)
}

func TestDismissProbeSkipsFixedRecommendation(t *testing.T) {
	t.Run("standard", func(t *testing.T) {
		plugin := newLiveRecommendationPlugin(t, true)
		result, err := plugintesting.RunStandardConformance(plugin)
		if err != nil {
			t.Fatal(err)
		}
		if !result.Passed() {
			t.Fatalf("standard conformance: %s", plugintesting.FormatCategoryResults(result.Categories))
		}
		plugin.assertProbeMissedLive(t, 1)
	})
	t.Run("undeclared", func(t *testing.T) {
		plugin := newLiveRecommendationPlugin(t, false)
		result, err := plugintesting.RunStandardConformance(plugin)
		if err != nil {
			t.Fatal(err)
		}
		if !result.Passed() {
			t.Fatalf("undeclared dismiss: %s", plugintesting.FormatCategoryResults(result.Categories))
		}
		plugin.assertProbeMissedLive(t, 1)
	})
	t.Run("grpc_and_connect", func(t *testing.T) {
		plugin := newLiveRecommendationPlugin(t, true)
		plugintesting.RunConnectTransportConformance(t, plugin)
		plugin.assertProbeMissedLive(t, 2)
	})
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
