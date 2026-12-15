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

//nolint:testpackage // White-box tests of unexported manifest assembly and cost-source method selection.
package pluginsdk

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	pbc "github.com/rshade/finfocus-spec/sdk/go/proto/finfocus/v1"
	"github.com/rshade/finfocus-spec/sdk/go/registry"
)

func TestAssembleManifestKeepsPrerelease(t *testing.T) {
	t.Parallel()

	info := &pbc.GetPluginInfoResponse{
		Name: "pre-plugin", Version: "v1.2.3-rc.1", SpecVersion: SpecVersion, Providers: []string{"custom"},
	}
	flags := manifestFlags{
		author: "Example Author", description: "Estimates cost for custom resources", installationMethod: "binary",
	}
	manifest, err := assembleManifest(info, nil, flags, &mockPlugin{name: "pre-plugin"}, false)
	require.NoError(t, err)
	assert.Equal(t, "1.2.3-rc.1", manifest.GetMetadata().GetVersion())

	info.SpecVersion = "v1.2.3-rc.1"
	_, err = assembleManifest(info, nil, flags, &mockPlugin{name: "pre-plugin"}, false)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "major.minor.patch")
	assert.NotContains(t, err.Error(), "1.2.3-rc.1")
}

func TestStripManifestVersionPrefix(t *testing.T) {
	t.Parallel()

	assert.Equal(t, "1.2.3", stripManifestVersionPrefix(" v1.2.3 "))
	assert.Equal(t, "1.2.3", stripManifestVersionPrefix("V1.2.3"))
	assert.Equal(t, "1.2.3-rc.1", stripManifestVersionPrefix("v1.2.3-rc.1"))
	assert.True(t, isStrictSpecVersion("0.8.1"))
	assert.False(t, isStrictSpecVersion("1.2.3-rc.1"))
	assert.False(t, isStrictSpecVersion("01.2.3"))
}

func TestCostSourceMethods(t *testing.T) {
	t.Parallel()

	all := &allOptionalCLIPlugin{mockPlugin: mockPlugin{name: "all-methods"}}
	assert.Equal(t, registry.AllServiceMethods(), costSourceMethods(all, false))

	plain := &mockPlugin{name: "plain"}
	got := costSourceMethods(plain, false)
	assert.Contains(t, got, "BatchCost")
	assert.NotContains(t, got, "DryRun")
	assert.NotContains(t, got, "ResolveResourceTypes")
	assert.Contains(t, costSourceMethods(plain, true), "ResolveResourceTypes")
}

type allOptionalCLIPlugin struct {
	mockPlugin
}

func (p *allOptionalCLIPlugin) GetRecommendations(
	context.Context, *pbc.GetRecommendationsRequest,
) (*pbc.GetRecommendationsResponse, error) {
	return &pbc.GetRecommendationsResponse{}, nil
}

func (p *allOptionalCLIPlugin) DismissRecommendation(
	context.Context, *pbc.DismissRecommendationRequest,
) (*pbc.DismissRecommendationResponse, error) {
	return &pbc.DismissRecommendationResponse{}, nil
}

func (p *allOptionalCLIPlugin) GetRecommendationHistory(
	context.Context, *pbc.GetRecommendationHistoryRequest,
) (*pbc.GetRecommendationHistoryResponse, error) {
	return &pbc.GetRecommendationHistoryResponse{}, nil
}

func (p *allOptionalCLIPlugin) GetBudgets(
	context.Context, *pbc.GetBudgetsRequest,
) (*pbc.GetBudgetsResponse, error) {
	return &pbc.GetBudgetsResponse{}, nil
}

func (p *allOptionalCLIPlugin) GetCarbonEmissions(
	context.Context, *pbc.GetCarbonEmissionsRequest,
) (*pbc.GetCarbonEmissionsResponse, error) {
	return &pbc.GetCarbonEmissionsResponse{}, nil
}

func (p *allOptionalCLIPlugin) HandleDryRun(
	context.Context, *pbc.DryRunRequest,
) (*pbc.DryRunResponse, error) {
	return &pbc.DryRunResponse{}, nil
}

func (p *allOptionalCLIPlugin) ResolveResourceTypes(
	context.Context, *pbc.ResolveResourceTypesRequest,
) (*pbc.ResolveResourceTypesResponse, error) {
	return &pbc.ResolveResourceTypesResponse{}, nil
}

func (p *allOptionalCLIPlugin) BatchCost(
	context.Context, *pbc.BatchCostRequest,
) (*pbc.BatchCostResponse, error) {
	return &pbc.BatchCostResponse{}, nil
}
