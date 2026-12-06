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

//nolint:testpackage // Uses unexported inferCapabilities and the shared in-package server helpers.
package pluginsdk

import (
	"context"
	"strings"
	"testing"

	"github.com/rs/zerolog"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/proto"

	pbc "github.com/rshade/finfocus-spec/sdk/go/proto/finfocus/v1"
)

const licenseEntitlementInferredWarning = "license entitlement source relies on inferred capabilities, " +
	"which include pricing"

func TestSourceCapabilityInference(t *testing.T) {
	assert.Contains(t, inferCapabilities(newLifecycleSourceTestPlugin(lifecycleSourceMock())),
		pbc.PluginCapability_PLUGIN_CAPABILITY_LIFECYCLE_SOURCE)
	assert.Contains(t, inferCapabilities(newVulnerabilitySourceTestPlugin(vulnerabilitySourceMock())),
		pbc.PluginCapability_PLUGIN_CAPABILITY_VULNERABILITY_SOURCE)
	base := inferCapabilities(NewBasePlugin("cost-only"))
	assert.NotContains(t, base, pbc.PluginCapability_PLUGIN_CAPABILITY_LIFECYCLE_SOURCE)
	assert.NotContains(t, base, pbc.PluginCapability_PLUGIN_CAPABILITY_VULNERABILITY_SOURCE)
}

func TestLicenseEntitlementWarning(t *testing.T) {
	explicit := NewPluginInfo("license", "v1.0.0",
		WithCapabilities(pbc.PluginCapability_PLUGIN_CAPABILITY_LICENSE_ENTITLEMENTS))
	tests := []struct {
		name     string
		plugin   Plugin
		info     *PluginInfo
		wantWarn int
	}{
		{
			name:     "inferred capabilities",
			plugin:   newLicenseEntitlementTestPlugin(licenseEntitlementMock(t)),
			wantWarn: 1,
		},
		{
			name:   "explicit capabilities",
			plugin: newLicenseEntitlementTestPlugin(licenseEntitlementMock(t)),
			info:   explicit,
		},
		{name: "not a license source", plugin: NewBasePlugin("cost-only")},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var logs syncBuffer
			logger := zerolog.New(&logs)
			_, call := startLicenseEntitlementServer(t, tt.plugin, false, func(c *ServeConfig) {
				c.Logger = &logger
				c.PluginInfo = tt.info
			})
			ctx, cancel := context.WithTimeout(context.Background(), usageCallTimeout)
			defer cancel()
			_, _ = call(ctx, &pbc.GetLicenseEntitlementsRequest{})
			assert.Equal(t, tt.wantWarn, strings.Count(logs.String(), licenseEntitlementInferredWarning))
		})
	}
}

func TestWithSupportLifecycleOptionsCopyTheLifecycle(t *testing.T) {
	lifecycle := &pbc.SupportLifecycle{Product: "engine", Version: "1"}

	projected := &pbc.GetProjectedCostResponse{}
	WithProjectedCostSupportLifecycle(lifecycle)(projected)
	estimate := &pbc.EstimateCostResponse{}
	WithEstimateSupportLifecycle(lifecycle)(estimate)

	lifecycle.Product = "changed"
	assert.Equal(t, "engine", projected.GetSupportLifecycle().GetProduct())
	assert.Equal(t, "engine", estimate.GetSupportLifecycle().GetProduct())

	WithProjectedCostSupportLifecycle(nil)(projected)
	assert.Nil(t, projected.GetSupportLifecycle())
}

func TestGetPluginInfoAdvertisesSourceCoverage(t *testing.T) {
	coverage := map[string]*pbc.ProviderResources{"custom": {ResourceTypes: []string{"compute:*"}}}
	info := NewPluginInfo("sources", "v1.0.0",
		WithSupportedLifecycle(coverage), WithSupportedVulnerabilities(coverage))
	server := NewServerWithOptions(NewBasePlugin("sources"), nil, nil, info)

	resp, err := server.GetPluginInfo(context.Background(), &pbc.GetPluginInfoRequest{})
	require.NoError(t, err)
	assert.True(t, proto.Equal(coverage["custom"], resp.GetSupportedLifecycle()["custom"]))
	assert.True(t, proto.Equal(coverage["custom"], resp.GetSupportedVulnerabilities()["custom"]))

	bad := map[string]*pbc.ProviderResources{"custom": {ResourceTypes: []string{""}}}
	for name, opt := range map[string]PluginInfoOption{
		"lifecycle":       WithSupportedLifecycle(bad),
		"vulnerabilities": WithSupportedVulnerabilities(bad),
	} {
		badInfo := NewPluginInfo("sources", "v1.0.0", opt)
		badServer := NewServerWithOptions(NewBasePlugin("sources"), nil, nil, badInfo)
		_, badErr := badServer.GetPluginInfo(context.Background(), &pbc.GetPluginInfoRequest{})
		require.Error(t, badErr, name)
		assert.Equal(t, codes.Internal, status.Code(badErr), name)
	}
}

type badCoveragePlugin struct {
	*BasePlugin

	info *pbc.GetPluginInfoResponse
}

func (p *badCoveragePlugin) GetPluginInfo(
	context.Context, *pbc.GetPluginInfoRequest,
) (*pbc.GetPluginInfoResponse, error) {
	return proto.CloneOf(p.info), nil
}

func TestProviderPluginInfoRejectsBadSourceCoverage(t *testing.T) {
	bad := map[string]*pbc.ProviderResources{"custom": {ResourceTypes: []string{""}}}
	tests := map[string]*pbc.GetPluginInfoResponse{
		"lifecycle": {
			Name: "p", Version: "v1.0.0", SpecVersion: SpecVersion, SupportedLifecycle: bad,
		},
		"vulnerabilities": {
			Name: "p", Version: "v1.0.0", SpecVersion: SpecVersion, SupportedVulnerabilities: bad,
		},
	}
	wantMessage := map[string]string{
		"lifecycle":       "plugin reported invalid supported lifecycle",
		"vulnerabilities": "plugin reported invalid supported vulnerabilities",
	}
	for name, info := range tests {
		t.Run(name, func(t *testing.T) {
			server := NewServer(&badCoveragePlugin{BasePlugin: NewBasePlugin("p"), info: info})
			_, err := server.GetPluginInfo(context.Background(), &pbc.GetPluginInfoRequest{})
			require.Error(t, err)
			assert.Equal(t, codes.Internal, status.Code(err))
			assert.Equal(t, wantMessage[name], status.Convert(err).Message())
		})
	}
}
