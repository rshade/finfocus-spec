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
	"encoding/json"
	"fmt"
	"os"
	"slices"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	pbc "github.com/rshade/finfocus-spec/sdk/go/proto/finfocus/v1"
	plugintesting "github.com/rshade/finfocus-spec/sdk/go/testing"
)

type resourceTypePatternCase struct {
	Pattern      string `json:"pattern"`
	ResourceType string `json:"resourceType"`
	Match        bool   `json:"match"`
}

const minSharedPatternCases = 20

func loadResourceTypePatternCases(t *testing.T) []resourceTypePatternCase {
	t.Helper()
	data, err := os.ReadFile("testdata/resource_type_patterns.json")
	require.NoError(t, err)
	var cases []resourceTypePatternCase
	require.NoError(t, json.Unmarshal(data, &cases))
	require.GreaterOrEqual(t, len(cases), minSharedPatternCases)
	return cases
}

func TestMatchResourceTypePatternTable(t *testing.T) {
	for _, tc := range loadResourceTypePatternCases(t) {
		got := plugintesting.MatchResourceTypePattern(tc.Pattern, tc.ResourceType)
		assert.Equal(t, tc.Match, got, "pattern %q, resource type %q", tc.Pattern, tc.ResourceType)
	}
}

func TestMatchResourceTypePatternAllocs(t *testing.T) {
	cases := []resourceTypePatternCase{
		{Pattern: "custom:*b*c", ResourceType: "custom:abxbc"},
		{Pattern: "custom:*b*c", ResourceType: "custom:abxbd"},
		{Pattern: "custom:?", ResourceType: "custom:é"},
	}
	for _, tc := range cases {
		allocs := testing.AllocsPerRun(100, func() {
			plugintesting.MatchResourceTypePattern(tc.Pattern, tc.ResourceType)
		})
		assert.Zero(t, allocs, "pattern %q", tc.Pattern)
	}
}

func BenchmarkMatchResourceTypePattern(b *testing.B) {
	b.ReportAllocs()
	for b.Loop() {
		plugintesting.MatchResourceTypePattern("custom:*:*Bucket", "custom:storage/bucket:Bucket")
	}
}

type supportedResources = map[string]*pbc.ProviderResources

func customTypes(types ...string) supportedResources {
	return supportedResources{"custom": {ResourceTypes: types}}
}

func uniqueTypes(n int) []string {
	types := make([]string, n)
	for i := range types {
		types[i] = fmt.Sprintf("custom:t%d", i)
	}
	return types
}

func TestValidateSupportedResources(t *testing.T) {
	long := "c" + strings.Repeat("x", plugintesting.MaxResourceTypeLength)
	rejects := []struct {
		name      string
		resources supportedResources
		providers []string
		want      string
	}{
		{"package name as key", supportedResources{"azure-native": {ResourceTypes: []string{"x"}}}, nil,
			`supported_resources["azure-native"]: unknown provider`},
		{
			"lowest unknown key",
			supportedResources{"zz": {ResourceTypes: []string{"x"}}, "aa": {ResourceTypes: []string{"x"}}},
			nil,
			`supported_resources["aa"]: unknown provider`,
		},
		{"key not in providers", customTypes("custom:db"), []string{"aws"},
			`supported_resources["custom"]: provider not in providers`},
		{"nil value", supportedResources{"custom": nil}, nil, `supported_resources["custom"]: no resource_types`},
		{"no entries", supportedResources{"custom": {}}, nil, `supported_resources["custom"]: no resource_types`},
		{"too many entries", customTypes(uniqueTypes(plugintesting.MaxSupportedResourceTypes + 1)...), nil,
			`supported_resources["custom"]: more than 1024 resource_types`},
		{
			"billing modes",
			supportedResources{"custom": {ResourceTypes: []string{"x"}, BillingModes: []string{"per_hour"}}},
			nil,
			`supported_resources["custom"].billing_modes: must be empty`,
		},
		{"regions", supportedResources{"custom": {ResourceTypes: []string{"x"}, Regions: []string{"r1"}}},
			nil, `supported_resources["custom"].regions: must be empty`},
		{"empty entry", customTypes(""), nil, `supported_resources["custom"].resource_types[0]: empty`},
		{"too long", customTypes(long), nil, `supported_resources["custom"].resource_types[0]: longer than 256 bytes`},
		{"duplicate", customTypes("custom:db", "custom:x", "custom:db"), nil,
			`supported_resources["custom"].resource_types[2]: duplicate of resource_types[0]`},
		{
			"provider order",
			supportedResources{"custom": {ResourceTypes: []string{""}}, "aws": {ResourceTypes: []string{""}}},
			nil,
			`supported_resources["aws"].resource_types[0]: empty`,
		},
	}
	for _, first := range []string{"1abc", "-x", ":x", "/x"} {
		rejects = append(rejects, struct {
			name      string
			resources supportedResources
			providers []string
			want      string
		}{"first byte " + first, customTypes(first), nil,
			`supported_resources["custom"].resource_types[0]: must start with a letter, "*", or "?"`})
	}
	for _, bad := range []string{"custom:[a]", "custom:a]", `custom:a\b`, "custom:a b", "custom:é"} {
		rejects = append(rejects, struct {
			name      string
			resources supportedResources
			providers []string
			want      string
		}{"character in " + bad, customTypes(bad), nil,
			fmt.Sprintf(`supported_resources["custom"].resource_types[0]: invalid character in %q`, bad)})
	}
	for _, tc := range rejects {
		t.Run(tc.name, func(t *testing.T) {
			err := plugintesting.ValidateSupportedResources(tc.resources, tc.providers)
			require.ErrorIs(t, err, plugintesting.ErrInvalidSupportedResources)
			assert.Equal(t, tc.want, err.Error())
		})
	}

	accepts := []struct {
		name      string
		resources supportedResources
		providers []string
	}{
		{"nil", nil, nil},
		{"empty", supportedResources{}, []string{"custom"}},
		{
			"patterns",
			customTypes("*", "?", "custom:*", "custom:storage/bucket:Bucket", "Custom_Type-1"),
			[]string{"custom"},
		},
		{"overlapping patterns", customTypes("custom:*", "custom:db"), []string{"custom"}},
		{"empty providers", customTypes("custom:db"), nil},
		{"wildcard providers", customTypes("custom:db"), []string{"*"}},
		{"cap", customTypes(uniqueTypes(plugintesting.MaxSupportedResourceTypes)...), nil},
		{"256 bytes", customTypes("c" + strings.Repeat("x", plugintesting.MaxResourceTypeLength-1)), nil},
	}
	for _, tc := range accepts {
		t.Run("accepts "+tc.name, func(t *testing.T) {
			assert.NoError(t, plugintesting.ValidateSupportedResources(tc.resources, tc.providers))
		})
	}
}

func TestValidateSupportedResourcesAllocs(t *testing.T) {
	valid := customTypes(uniqueTypes(64)...)
	providers := []string{"custom"}
	for name, resources := range map[string]supportedResources{"nil": nil, "empty": {}, "64 entries": valid} {
		allocs := testing.AllocsPerRun(100, func() {
			_ = plugintesting.ValidateSupportedResources(resources, providers)
		})
		assert.Zero(t, allocs, name)
	}
}

func BenchmarkValidateSupportedResources(b *testing.B) {
	valid := customTypes(uniqueTypes(64)...)
	providers := []string{"custom"}
	b.ReportAllocs()
	for b.Loop() {
		_ = plugintesting.ValidateSupportedResources(valid, providers)
	}
}

func TestValidateSupportedResourcesIgnoresDuplicateValidProviders(t *testing.T) {
	saved := plugintesting.ValidProviders
	t.Cleanup(func() { plugintesting.ValidProviders = saved }) //nolint:reassign // restore the exported list
	//nolint:reassign // a duplicate entry must not break the unknown-key check
	plugintesting.ValidProviders = append(slices.Clone(saved), "custom")

	resources := map[string]*pbc.ProviderResources{"custom": {ResourceTypes: []string{"custom:db"}}}
	require.NoError(t, plugintesting.ValidateSupportedResources(resources, nil))

	resources["azure-native"] = &pbc.ProviderResources{ResourceTypes: []string{"x"}}
	require.EqualError(t, plugintesting.ValidateSupportedResources(resources, nil),
		`supported_resources["azure-native"]: unknown provider`)
}

func TestValidateSourceCoverageMaps(t *testing.T) {
	long := "c" + strings.Repeat("x", plugintesting.MaxResourceTypeLength)
	coverage := []struct {
		name     string
		validate func(map[string]*pbc.ProviderResources) error
		field    string
		sentinel error
	}{
		{"lifecycle", plugintesting.ValidateSupportedLifecycle, "supported_lifecycle",
			plugintesting.ErrInvalidSupportedLifecycle},
		{"vulnerabilities", plugintesting.ValidateSupportedVulnerabilities, "supported_vulnerabilities",
			plugintesting.ErrInvalidSupportedVulnerabilities},
	}
	for _, c := range coverage {
		t.Run(c.name, func(t *testing.T) {
			rejects := []struct {
				name      string
				resources supportedResources
				want      string
			}{
				{"unknown provider", supportedResources{"azure-native": {ResourceTypes: []string{"x"}}},
					c.field + `["azure-native"]: unknown provider`},
				{"no entries", supportedResources{"custom": {}},
					c.field + `["custom"]: no resource_types`},
				{"empty pattern", customTypes(""), c.field + `["custom"].resource_types[0]: empty`},
				{"too long pattern", customTypes(long),
					c.field + `["custom"].resource_types[0]: longer than 256 bytes`},
				{"regions", supportedResources{"custom": {ResourceTypes: []string{"x"}, Regions: []string{"r1"}}},
					c.field + `["custom"].regions: must be empty`},
			}
			for _, tc := range rejects {
				t.Run("rejects "+tc.name, func(t *testing.T) {
					err := c.validate(tc.resources)
					require.ErrorIs(t, err, c.sentinel)
					assert.Equal(t, tc.want, err.Error())
				})
			}

			t.Run("accepts a key outside providers", func(t *testing.T) {
				assert.NoError(t, c.validate(customTypes("custom:db")))
			})
			t.Run("accepts nil", func(t *testing.T) {
				assert.NoError(t, c.validate(nil))
			})
		})
	}
}
