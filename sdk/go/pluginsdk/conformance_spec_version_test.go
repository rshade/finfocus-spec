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

//nolint:testpackage // Uses the internal conformanceMockPlugin fixture.
package pluginsdk

import (
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	pbc "github.com/rshade/finfocus-spec/sdk/go/proto/finfocus/v1"
	plugintesting "github.com/rshade/finfocus-spec/sdk/go/testing"
)

// specVersionProviderPlugin reports specVersion through PluginInfoProvider.
type specVersionProviderPlugin struct {
	conformanceMockPlugin

	specVersion string
}

func (p *specVersionProviderPlugin) GetPluginInfo(
	_ context.Context,
	_ *pbc.GetPluginInfoRequest,
) (*pbc.GetPluginInfoResponse, error) {
	return &pbc.GetPluginInfoResponse{
		Name: p.name, Version: "v1.0.0", SpecVersion: p.specVersion,
	}, nil
}

func countSpecVersionMismatches(result *ConformanceResult) int {
	var count int
	for _, category := range result.Categories {
		for _, r := range category.Results {
			if !r.Success && errors.Is(r.Error, plugintesting.ErrSpecVersionMismatch) {
				count++
			}
		}
	}
	return count
}

func TestRunConformanceSpecVersionProvider(t *testing.T) {
	core := strings.TrimPrefix(SpecVersion, "v")
	const other = "v0.0.1"
	require.NotEqual(t, SpecVersion, other)

	matching := &specVersionProviderPlugin{conformanceMockPlugin{name: "cost-plugin"}, SpecVersion}
	drifting := &specVersionProviderPlugin{conformanceMockPlugin{name: "cost-plugin"}, other}

	base, err := RunConformance(matching, ConformanceLevelBasic)
	require.NoError(t, err)
	unconfigured, err := RunConformance(drifting, ConformanceLevelBasic)
	require.NoError(t, err)
	matched, err := RunConformance(matching, ConformanceLevelBasic, WithManifestSpecVersion(core))
	require.NoError(t, err)
	mismatched, err := RunConformance(drifting, ConformanceLevelBasic, WithManifestSpecVersion(core))
	require.NoError(t, err)

	assert.Equal(t, base.Summary.Total, unconfigured.Summary.Total)
	assert.Equal(t, 0, countSpecVersionMismatches(unconfigured))
	assert.Equal(t, base.Summary.Total+1, matched.Summary.Total)
	assert.Equal(t, base.Summary.Passed+1, matched.Summary.Passed)
	assert.Equal(t, 0, countSpecVersionMismatches(matched))
	assert.Equal(t, 1, countSpecVersionMismatches(mismatched))
}

func TestRunConformanceSpecVersionConfiguredInfo(t *testing.T) {
	core := strings.TrimPrefix(SpecVersion, "v")
	plugin := &conformanceMockPlugin{name: "cost-plugin"}
	info := NewPluginInfo("cost-plugin", "v1.0.0", WithSpecVersion("v0.0.1"))
	require.NotEqual(t, SpecVersion, info.SpecVersion)
	server := NewServerWithOptions(plugin, nil, nil, info)

	result, err := plugintesting.RunConformance(server, plugintesting.ConformanceLevelBasic,
		plugintesting.WithManifestSpecVersion(core))
	require.NoError(t, err)
	assert.Equal(t, 1, countSpecVersionMismatches(result))
}
