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
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	pbc "github.com/rshade/finfocus-spec/sdk/go/proto/finfocus/v1"
	plugintesting "github.com/rshade/finfocus-spec/sdk/go/testing"
)

func TestMockPluginAdvertisedResourceTypes(t *testing.T) {
	plugin := plugintesting.NewMockPlugin()
	plugin.SupportedProviders = []string{"custom"}
	types := []string{"custom:storage:*", "custom:compute:Instance"}
	plugin.AdvertisedResourceTypes = map[string][]string{"custom": types}

	harness := plugintesting.NewTestHarness(plugin)
	harness.Start(t)
	defer harness.Stop()

	resp, err := harness.Client().GetPluginInfo(context.Background(), &pbc.GetPluginInfoRequest{})
	require.NoError(t, err)
	require.Len(t, resp.GetSupportedResources(), 1)
	custom := resp.GetSupportedResources()["custom"]
	require.NotNil(t, custom)
	assert.Equal(t, []string{"custom:storage:*", "custom:compute:Instance"}, custom.GetResourceTypes())
	assert.Empty(t, custom.GetBillingModes())
	assert.Empty(t, custom.GetRegions())

	direct, err := plugin.GetPluginInfo(context.Background(), &pbc.GetPluginInfoRequest{})
	require.NoError(t, err)
	types[0] = "custom:changed"
	assert.Equal(t, "custom:storage:*", direct.GetSupportedResources()["custom"].GetResourceTypes()[0])
}

func TestMockPluginAdvertisedFilters(t *testing.T) {
	plugin := plugintesting.NewMockPlugin()
	modes := []string{"per_hour", "spot"}
	regions := []string{"us-east-1"}
	plugin.AdvertisedResourceTypes = map[string][]string{"custom": {"custom:db"}}
	plugin.AdvertisedBillingModes = map[string][]string{"custom": modes, "gcp": {"on_demand"}}
	plugin.AdvertisedRegions = map[string][]string{"custom": regions}

	resp, err := plugin.GetPluginInfo(context.Background(), &pbc.GetPluginInfoRequest{})
	require.NoError(t, err)
	custom := resp.GetSupportedResources()["custom"]
	require.NotNil(t, custom)
	assert.Equal(t, []string{"custom:db"}, custom.GetResourceTypes())
	assert.Equal(t, []string{"per_hour", "spot"}, custom.GetBillingModes())
	assert.Equal(t, []string{"us-east-1"}, custom.GetRegions())
	gcp := resp.GetSupportedResources()["gcp"]
	require.NotNil(t, gcp)
	assert.Empty(t, gcp.GetResourceTypes())
	assert.Equal(t, []string{"on_demand"}, gcp.GetBillingModes())
	assert.Empty(t, gcp.GetRegions())

	modes[0] = "changed"
	regions[0] = "changed"
	assert.Equal(t, "per_hour", custom.GetBillingModes()[0])
	assert.Equal(t, "us-east-1", custom.GetRegions()[0])
}

func TestMockPluginNoAdvertisedResourceTypes(t *testing.T) {
	plugin := plugintesting.NewMockPlugin()
	harness := plugintesting.NewTestHarness(plugin)
	harness.Start(t)
	defer harness.Stop()

	resp, err := harness.Client().GetPluginInfo(context.Background(), &pbc.GetPluginInfoRequest{})
	require.NoError(t, err)
	assert.Empty(t, resp.GetSupportedResources())
	assert.Equal(t, plugin.PluginName, resp.GetName())
	assert.Equal(t, plugin.PluginVersion, resp.GetVersion())
	assert.Equal(t, plugin.SpecVersion, resp.GetSpecVersion())
	assert.Equal(t, plugin.SupportedProviders, resp.GetProviders())
}
