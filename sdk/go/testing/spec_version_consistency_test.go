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
	"errors"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	pbc "github.com/rshade/finfocus-spec/sdk/go/proto/finfocus/v1"
	plugintesting "github.com/rshade/finfocus-spec/sdk/go/testing"
)

const (
	reportedSpecVersion = "v1.2.3"
	manifestSpecVersion = "1.2.3"
)

func specVersionPlugin(reported string) *plugintesting.MockPlugin {
	mock := plugintesting.NewMockPlugin()
	mock.PluginName = "cost-plugin"
	mock.SpecVersion = reported
	return mock
}

func specVersionMismatches(result *plugintesting.ConformanceResult) []string {
	var details []string
	for _, category := range result.Categories {
		for _, r := range category.Results {
			if !r.Success && errors.Is(r.Error, plugintesting.ErrSpecVersionMismatch) {
				details = append(details, r.Details+": "+r.Error.Error())
			}
		}
	}
	return details
}

func TestSpecVersionCheckIsNotInTheDefaultList(t *testing.T) {
	for _, test := range plugintesting.RPCCorrectnessTests() {
		assert.NotEqual(t, "RPCCorrectness_SpecVersionMatchesManifest", test.Name)
	}
}

func TestConformanceSpecVersionCheckIsOptIn(t *testing.T) {
	agreeing, err := plugintesting.RunConformance(
		specVersionPlugin(reportedSpecVersion), plugintesting.ConformanceLevelBasic)
	require.NoError(t, err)
	drifting, err := plugintesting.RunConformance(
		specVersionPlugin("v9.9.9"), plugintesting.ConformanceLevelBasic)
	require.NoError(t, err)
	withVersion, err := plugintesting.RunConformance(
		specVersionPlugin(reportedSpecVersion), plugintesting.ConformanceLevelBasic,
		plugintesting.WithManifestSpecVersion(manifestSpecVersion))
	require.NoError(t, err)

	assert.Empty(t, specVersionMismatches(drifting), "spec-version check must not run without the option")
	assert.Equal(t, agreeing.Summary.Total, drifting.Summary.Total)
	assert.Equal(t, agreeing.Summary.Passed, drifting.Summary.Passed)
	assert.Equal(t, agreeing.Summary.Total+1, withVersion.Summary.Total)
	assert.Equal(t, agreeing.Summary.Passed+1, withVersion.Summary.Passed)
}

func TestConformanceSpecVersionConsistency(t *testing.T) {
	tests := []struct {
		name      string
		reported  string
		opts      []plugintesting.ConformanceOption
		wantCount int
		wantText  []string
		plugin    pbc.CostSourceServiceServer
	}{
		{
			name:     "manifest spelling matches plugin info",
			reported: reportedSpecVersion,
			opts:     []plugintesting.ConformanceOption{plugintesting.WithManifestSpecVersion(manifestSpecVersion)},
		},
		{
			name:     "plugin info spelling matches itself",
			reported: reportedSpecVersion,
			opts:     []plugintesting.ConformanceOption{plugintesting.WithManifestSpecVersion(reportedSpecVersion)},
		},
		{
			name:      "versions differ",
			reported:  reportedSpecVersion,
			opts:      []plugintesting.ConformanceOption{plugintesting.WithManifestSpecVersion("0.1.0")},
			wantCount: 1,
			wantText:  []string{`"0.1.0"`, `"v1.2.3"`},
		},
		{
			name:   "no plugin info is not compared",
			plugin: plugintesting.NewMockLegacyPlugin("legacy-plugin"),
			opts:   []plugintesting.ConformanceOption{plugintesting.WithManifestSpecVersion(manifestSpecVersion)},
		},
		{
			name:     "empty option runs no spec-version check",
			reported: "v9.9.9",
			opts:     []plugintesting.ConformanceOption{plugintesting.WithManifestSpecVersion("")},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			plugin := tt.plugin
			if plugin == nil {
				plugin = specVersionPlugin(tt.reported)
			}
			result, err := plugintesting.RunConformance(plugin, plugintesting.ConformanceLevelBasic, tt.opts...)
			require.NoError(t, err)

			mismatches := specVersionMismatches(result)
			require.Len(t, mismatches, tt.wantCount, "spec version mismatches: %v", mismatches)
			for _, text := range tt.wantText {
				assert.Contains(t, mismatches[0], text)
			}
			if tt.wantCount > 0 {
				assert.Positive(t, result.Summary.Failed)
			}
		})
	}
}

func TestConformanceSpecVersionCheckInRunCategory(t *testing.T) {
	tests := []struct {
		name    string
		version string
		want    int
	}{
		{name: "manifest version set", version: manifestSpecVersion, want: 1},
		{name: "no manifest version", want: 0},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			config := plugintesting.DefaultSuiteConfig()
			config.TargetLevel = plugintesting.ConformanceLevelBasic
			config.ManifestSpecVersion = tt.version
			suite := plugintesting.NewConformanceSuiteWithConfig(config)
			plugintesting.RegisterRPCCorrectnessTests(suite)

			category, err := suite.RunCategory(
				specVersionPlugin("v9.9.9"), plugintesting.CategoryRPCCorrectness)
			require.NoError(t, err)

			var mismatches int
			for _, r := range category.Results {
				if !r.Success && errors.Is(r.Error, plugintesting.ErrSpecVersionMismatch) {
					mismatches++
				}
			}
			assert.Equal(t, tt.want, mismatches)
		})
	}
}

func TestConformanceSpecVersionClearedAfterRegistrationIsNotCompared(t *testing.T) {
	config := plugintesting.DefaultSuiteConfig()
	config.TargetLevel = plugintesting.ConformanceLevelBasic
	config.ManifestSpecVersion = manifestSpecVersion
	suite := plugintesting.NewConformanceSuiteWithConfig(config)
	plugintesting.RegisterRPCCorrectnessTests(suite)

	cleared := config
	cleared.ManifestSpecVersion = ""
	suite.SetConfig(cleared)

	category, err := suite.RunCategory(
		specVersionPlugin("v9.9.9"), plugintesting.CategoryRPCCorrectness)
	require.NoError(t, err)

	var skipped bool
	for _, result := range category.Results {
		if errors.Is(result.Error, plugintesting.ErrSpecVersionMismatch) {
			t.Fatalf("cleared manifest version was compared: %v", result.Error)
		}
		if strings.Contains(result.Details, "No manifest spec version set") {
			assert.True(t, result.Success)
			skipped = true
		}
	}
	assert.True(t, skipped, "the registered spec-version check should skip after SetConfig clears it")
}
