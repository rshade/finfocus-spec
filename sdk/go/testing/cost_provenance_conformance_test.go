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
	"strconv"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	pbc "github.com/rshade/finfocus-spec/sdk/go/proto/finfocus/v1"
	plugintesting "github.com/rshade/finfocus-spec/sdk/go/testing"
)

const provenanceCheckName = "RPCCorrectness_GetActualCostProvenance"

// provenancePagesPlugin serves one actual-cost page per entry of pages, each result
// carrying the listed provenance. repeatToken, when set, is returned as every page's
// next token, so a check that follows tokens sees it repeat.
type provenancePagesPlugin struct {
	*plugintesting.MockPlugin

	pages        [][]pbc.CostProvenance
	marked       bool
	err          error
	capabilities []pbc.PluginCapability
	repeatToken  string
	calls        int
}

func (p *provenancePagesPlugin) GetActualCost(
	_ context.Context,
	req *pbc.GetActualCostRequest,
) (*pbc.GetActualCostResponse, error) {
	p.calls++
	if p.err != nil {
		return nil, p.err
	}
	index := 0
	if token := req.GetPageToken(); token != "" && token != p.repeatToken {
		index, _ = strconv.Atoi(token)
	}
	start, _ := plugintesting.CreateTimeRange(plugintesting.HoursPerDay)
	results := make([]*pbc.ActualCostResult, 0, len(p.pages[index]))
	for _, provenance := range p.pages[index] {
		results = append(results, &pbc.ActualCostResult{
			Timestamp: start, Cost: 1, Source: "custom", Provenance: provenance,
		})
	}
	if p.marked {
		for _, result := range results {
			result.CostNotReported = true
			result.ImpactMetrics = []*pbc.ImpactMetric{{}}
		}
	}
	resp := &pbc.GetActualCostResponse{Results: results}
	switch {
	case p.repeatToken != "":
		resp.NextPageToken = p.repeatToken
	case index+1 < len(p.pages):
		resp.NextPageToken = strconv.Itoa(index + 1)
	}
	return resp, nil
}

func (p *provenancePagesPlugin) GetPluginInfo(
	ctx context.Context,
	req *pbc.GetPluginInfoRequest,
) (*pbc.GetPluginInfoResponse, error) {
	resp, err := p.MockPlugin.GetPluginInfo(ctx, req)
	if err != nil {
		return nil, err
	}
	resp.Capabilities = p.capabilities
	return resp, nil
}

func provenanceCheck(t *testing.T) plugintesting.ConformanceSuiteTest {
	t.Helper()
	for _, candidate := range plugintesting.RPCCorrectnessTests() {
		if candidate.Name == provenanceCheckName {
			return candidate
		}
	}
	t.Fatalf("%s is not registered", provenanceCheckName)
	return plugintesting.ConformanceSuiteTest{}
}

func TestCostProvenanceCheckRegistered(t *testing.T) {
	tests := plugintesting.RPCCorrectnessTests()
	found := 0
	for _, test := range tests {
		if test.Name != provenanceCheckName {
			continue
		}
		found++
		assert.Equal(t, plugintesting.ConformanceLevelStandard, test.MinLevel)
		assert.Equal(t, plugintesting.CategoryRPCCorrectness, test.Category)
	}
	assert.Equal(t, 1, found)
}

func TestRPCCorrectness_GetActualCostProvenance(t *testing.T) {
	check := provenanceCheck(t)
	billed := pbc.CostProvenance_COST_PROVENANCE_BILLED
	estimated := pbc.CostProvenance_COST_PROVENANCE_ESTIMATED
	actual := []pbc.PluginCapability{pbc.PluginCapability_PLUGIN_CAPABILITY_ACTUAL_COSTS}
	projectedOnly := []pbc.PluginCapability{pbc.PluginCapability_PLUGIN_CAPABILITY_PROJECTED_COSTS}

	cases := []struct {
		name        string
		plugin      *provenancePagesPlugin
		wantSuccess bool
		wantErr     string
	}{
		{
			name:        "no mark",
			plugin:      &provenancePagesPlugin{pages: [][]pbc.CostProvenance{{0, 0}, {0}}},
			wantSuccess: true,
		},
		{
			name:        "billed",
			plugin:      &provenancePagesPlugin{pages: [][]pbc.CostProvenance{{billed}, {billed}}},
			wantSuccess: true,
		},
		{
			name:        "estimated",
			plugin:      &provenancePagesPlugin{pages: [][]pbc.CostProvenance{{estimated}}},
			wantSuccess: true,
		},
		{
			name: "mixed",
			plugin: &provenancePagesPlugin{
				pages:        [][]pbc.CostProvenance{{billed, estimated, 0}},
				capabilities: actual,
			},
			wantSuccess: true,
		},
		{
			name:    "undefined value on the second page",
			plugin:  &provenancePagesPlugin{pages: [][]pbc.CostProvenance{{billed, billed}, {estimated, 7}}},
			wantErr: "page 1 results[1]: invalid cost provenance 7",
		},
		{
			name:        "no data",
			plugin:      &provenancePagesPlugin{err: status.Error(codes.NotFound, "no data")},
			wantSuccess: true,
		},
		{
			name:        "unavailable",
			plugin:      &provenancePagesPlugin{err: status.Error(codes.Unavailable, "backend down")},
			wantSuccess: true,
		},
		{
			name:        "legacy plugin without actual cost",
			plugin:      &provenancePagesPlugin{err: status.Error(codes.Unimplemented, "no actual cost")},
			wantSuccess: true,
		},
		{
			name: "declares actual cost but answers Unimplemented",
			plugin: &provenancePagesPlugin{
				err: status.Error(codes.Unimplemented, "no actual cost"), capabilities: actual,
			},
		},
		{
			name: "does not declare actual cost",
			plugin: &provenancePagesPlugin{
				err: status.Error(codes.Unimplemented, "no actual cost"), capabilities: projectedOnly,
			},
			wantSuccess: true,
		},
		{
			name:        "other error",
			plugin:      &provenancePagesPlugin{err: status.Error(codes.Internal, "boom")},
			wantSuccess: false,
		},
		{
			name: "repeated page token stops",
			plugin: &provenancePagesPlugin{
				pages: [][]pbc.CostProvenance{{billed}}, repeatToken: "again",
			},
			wantSuccess: true,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			tc.plugin.MockPlugin = plugintesting.NewMockPlugin()
			harness := plugintesting.NewTestHarness(tc.plugin)
			harness.Start(t)
			defer harness.Stop()

			result := check.TestFunc(harness)
			require.Equal(t, tc.wantSuccess, result.Success,
				"error: %v, details: %s", result.Error, result.Details)
			if tc.wantErr != "" {
				require.ErrorIs(t, result.Error, plugintesting.ErrInvalidCostProvenance)
				require.EqualError(t, result.Error, tc.wantErr)
				assert.Contains(t, result.Details, "undefined provenance")
			}
			if tc.plugin.repeatToken != "" {
				assert.Equal(t, 2, tc.plugin.calls, "the check stops when a page token repeats")
			}
		})
	}
}

func TestImpactOnlyConformance(t *testing.T) {
	mock := plugintesting.NewMockPlugin()
	mock.ImpactOnly = true
	start, end := plugintesting.CreateTimeRange(plugintesting.HoursPerDay)
	resp, err := mock.GetActualCost(
		t.Context(),
		&pbc.GetActualCostRequest{ResourceId: "custom", Start: start, End: end},
	)
	require.NoError(t, err)
	require.NotEmpty(t, resp.GetResults())
	row := resp.GetResults()[0]
	require.True(t, row.GetCostNotReported())
	require.Zero(t, row.GetCost())
	require.NotEmpty(t, row.GetImpactMetrics())
	check := provenanceCheck(t)
	harness := plugintesting.NewTestHarness(mock)
	harness.Start(t)
	defer harness.Stop()
	require.True(t, check.TestFunc(harness).Success)
	broken := plugintesting.NewTestHarness(
		&provenancePagesPlugin{
			MockPlugin: plugintesting.NewMockPlugin(),
			marked:     true,
			pages:      [][]pbc.CostProvenance{{0}},
		},
	)
	broken.Start(t)
	defer broken.Stop()
	failed := check.TestFunc(broken)
	require.ErrorIs(t, failed.Error, plugintesting.ErrInvalidImpactOnly)
	assert.Contains(t, failed.Details, "invalid impact-only marker")
	assert.NotContains(t, failed.Details, "undefined provenance")
}
