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
	"sync/atomic"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	pbc "github.com/rshade/finfocus-spec/sdk/go/proto/finfocus/v1"
	plugintesting "github.com/rshade/finfocus-spec/sdk/go/testing"
)

const (
	supportedResourcesCheckName = "RPCCorrectness_SupportedResourcesMatchSupports"
	widgetType                  = "custom:widget:Thing"
)

// pluginInfoOverride replaces the mock's GetPluginInfo and counts the calls.
type pluginInfoOverride struct {
	*plugintesting.MockPlugin

	info  func() (*pbc.GetPluginInfoResponse, error)
	calls atomic.Int32
}

func (p *pluginInfoOverride) GetPluginInfo(
	ctx context.Context, req *pbc.GetPluginInfoRequest,
) (*pbc.GetPluginInfoResponse, error) {
	p.calls.Add(1)
	if p.info == nil {
		return p.MockPlugin.GetPluginInfo(ctx, req)
	}
	return p.info()
}

func newWidgetMock(advertised map[string][]string) *plugintesting.MockPlugin {
	mock := plugintesting.NewMockPlugin()
	mock.SupportedProviders = []string{customProvider}
	mock.SupportedResources = map[string][]string{customProvider: {widgetType}}
	mock.AdvertisedResourceTypes = advertised
	return mock
}

func supportedResourcesCheck(t *testing.T) plugintesting.ConformanceSuiteTest {
	t.Helper()
	for _, test := range plugintesting.RPCCorrectnessTests() {
		if test.Name == supportedResourcesCheckName {
			return test
		}
	}
	t.Fatalf("%s is not registered", supportedResourcesCheckName)
	return plugintesting.ConformanceSuiteTest{}
}

func runSupportedResourcesCheck(t *testing.T, impl pbc.CostSourceServiceServer) plugintesting.TestResult {
	t.Helper()
	harness := plugintesting.NewTestHarness(impl)
	harness.Start(t)
	defer harness.Stop()
	plugintesting.SetSampleResourceForTest(harness, &pbc.ResourceDescriptor{
		Provider:     customProvider,
		ResourceType: widgetType,
		Region:       "custom-region-1",
	})
	return supportedResourcesCheck(t).TestFunc(harness)
}

func TestSupportedResourcesMatchSupports(t *testing.T) {
	t.Run("matching list passes", func(t *testing.T) {
		result := runSupportedResourcesCheck(t, newWidgetMock(map[string][]string{customProvider: {"custom:widget:*"}}))
		assert.True(t, result.Success, "%v: %s", result.Error, result.Details)
	})

	t.Run("hiding list fails", func(t *testing.T) {
		result := runSupportedResourcesCheck(t, newWidgetMock(map[string][]string{customProvider: {"custom:gadget:*"}}))
		require.False(t, result.Success)
		require.ErrorIs(t, result.Error, plugintesting.ErrSupportedResourcesHideType)
		assert.Contains(t, result.Error.Error(), `"custom"`)
		assert.Contains(t, result.Error.Error(), `"custom:widget:Thing"`)
	})

	t.Run("no list passes", func(t *testing.T) {
		result := runSupportedResourcesCheck(t, newWidgetMock(nil))
		assert.True(t, result.Success, "%v: %s", result.Error, result.Details)
	})

	t.Run("no key for the sample cloud passes", func(t *testing.T) {
		mock := newWidgetMock(nil)
		plugin := &pluginInfoOverride{MockPlugin: mock, info: func() (*pbc.GetPluginInfoResponse, error) {
			return &pbc.GetPluginInfoResponse{
				Name: mock.PluginName, Version: mock.PluginVersion, SpecVersion: mock.SpecVersion,
				Providers: []string{customProvider, "gcp"},
				SupportedResources: map[string]*pbc.ProviderResources{
					"gcp": {ResourceTypes: []string{"gcp:compute:*"}},
				},
			}, nil
		}}
		result := runSupportedResourcesCheck(t, plugin)
		assert.True(t, result.Success, "%v: %s", result.Error, result.Details)
	})

	t.Run("Supports declines passes", func(t *testing.T) {
		mock := newWidgetMock(map[string][]string{customProvider: {"custom:gadget:*"}})
		mock.SupportedResources = map[string][]string{customProvider: {"custom:gadget:Other"}}
		result := runSupportedResourcesCheck(t, mock)
		assert.True(t, result.Success, "%v: %s", result.Error, result.Details)
	})

	t.Run("malformed list fails", func(t *testing.T) {
		result := runSupportedResourcesCheck(t,
			newWidgetMock(map[string][]string{customProvider: {"custom:widget:*", "custom:widget:*"}}))
		require.False(t, result.Success)
		require.ErrorIs(t, result.Error, plugintesting.ErrInvalidSupportedResources)
	})

	t.Run("Supports error fails", func(t *testing.T) {
		mock := newWidgetMock(map[string][]string{customProvider: {"custom:widget:*"}})
		mock.ShouldErrorOnSupports = true
		result := runSupportedResourcesCheck(t, mock)
		require.False(t, result.Success)
		require.Error(t, result.Error)
	})

	t.Run("unimplemented plugin info passes", func(t *testing.T) {
		plugin := &pluginInfoOverride{MockPlugin: newWidgetMock(nil), info: func() (*pbc.GetPluginInfoResponse, error) {
			return nil, status.Error(codes.Unimplemented, "not implemented")
		}}
		result := runSupportedResourcesCheck(t, plugin)
		assert.True(t, result.Success, "%v: %s", result.Error, result.Details)
	})

	t.Run("plugin info error fails", func(t *testing.T) {
		mock := newWidgetMock(nil)
		mock.ShouldErrorOnGetPluginInfo = true
		result := runSupportedResourcesCheck(t, mock)
		require.False(t, result.Success)
		assert.Equal(t, "Capability discovery failed", result.Details)
	})

	t.Run("one plugin info call", func(t *testing.T) {
		plugin := &pluginInfoOverride{
			MockPlugin: newWidgetMock(map[string][]string{customProvider: {"custom:widget:*"}}),
		}
		result := runSupportedResourcesCheck(t, plugin)
		assert.True(t, result.Success, "%v: %s", result.Error, result.Details)
		assert.Equal(t, int32(1), plugin.calls.Load())
	})
}

func TestSupportedResourcesCheckRegistered(t *testing.T) {
	count := 0
	for _, test := range plugintesting.RPCCorrectnessTests() {
		if test.Name != supportedResourcesCheckName {
			continue
		}
		count++
		assert.Equal(t, plugintesting.CategoryRPCCorrectness, test.Category)
		assert.Equal(t, plugintesting.ConformanceLevelStandard, test.MinLevel)
	}
	assert.Equal(t, 1, count)

	result, err := plugintesting.RunStandardConformance(plugintesting.NewMockPlugin())
	require.NoError(t, err)
	assert.True(t, result.Passed(), "standard conformance: %+v", result.Summary)
}
