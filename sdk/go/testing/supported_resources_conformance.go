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

package testing

import (
	"errors"
	"fmt"
	"time"

	pbc "github.com/rshade/finfocus-spec/sdk/go/proto/finfocus/v1"
)

// ErrSupportedResourcesHideType is reported by the conformance check when Supports
// accepts the sample resource but the advertised list for its cloud matches none of it.
var ErrSupportedResourcesHideType = errors.New("supported resources hide a supported resource type")

// supportedResourcesMatchSupportsTest returns the Standard check that an advertised
// supported_resources list does not hide a type Supports accepts.
func supportedResourcesMatchSupportsTest() ConformanceSuiteTest {
	return ConformanceSuiteTest{
		Name: "RPCCorrectness_SupportedResourcesMatchSupports",
		Description: "Validates the GetPluginInfo supported_resources list and, when it lists types for " +
			"the sample resource's cloud and Supports accepts the sample, that an entry matches its type; " +
			"a listed type Supports always declines is not checked",
		Category: CategoryRPCCorrectness,
		MinLevel: ConformanceLevelStandard,
		TestFunc: testSupportedResourcesMatchSupports,
	}
}

// testSupportedResourcesMatchSupports reads the list from the harness's one
// GetPluginInfo call. It passes when there is nothing to check and fails on a
// malformed list, a Supports error, or a list that hides the accepted sample.
func testSupportedResourcesMatchSupports(harness *TestHarness) TestResult {
	start := time.Now()
	result := func(method string, success bool, err error, details string) TestResult {
		return TestResult{Method: method, Category: CategoryRPCCorrectness, Success: success, Error: err,
			Duration: time.Since(start), Details: details}
	}

	harness.discoverCapabilities()
	profile := &harness.capabilities
	switch {
	case profile.err != nil:
		return result(MethodGetPluginInfo, false, profile.err, detailsCapabilityDiscoveryFailed)
	case !profile.infoProvided:
		return result(MethodGetPluginInfo, true, nil, "GetPluginInfo not implemented; no supported resources")
	case len(profile.supportedResources) == 0:
		return result(MethodGetPluginInfo, true, nil, "No supported resources advertised")
	}
	if err := ValidateSupportedResources(profile.supportedResources, profile.providers); err != nil {
		return result(MethodGetPluginInfo, false, err, "Advertised supported resources are invalid")
	}

	sample := harness.SampleResource()
	provider, resourceType := sample.GetProvider(), sample.GetResourceType()
	entry, listed := profile.supportedResources[provider]
	if !listed {
		return result(MethodGetPluginInfo, true, nil,
			fmt.Sprintf("No supported resources listed for provider %q", provider))
	}
	supported, err := supportsAnswer(harness, sample, pbc.PluginCapability_PLUGIN_CAPABILITY_UNSPECIFIED)
	if err != nil {
		return result(MethodSupports, false, err, "Supports failed for the sample resource")
	}
	if !supported {
		return result(MethodSupports, true, nil, "Supports declines the sample resource; nothing is hidden")
	}
	for _, pattern := range entry.GetResourceTypes() {
		if MatchResourceTypePattern(pattern, resourceType) {
			return result(MethodSupports, true, nil,
				fmt.Sprintf("Supported resources for %q match %q", provider, resourceType))
		}
	}
	return result(MethodSupports, false,
		fmt.Errorf("%w: provider %q, resource_type %q", ErrSupportedResourcesHideType, provider, resourceType),
		"Supports accepts the sample resource but the advertised list does not match it")
}
