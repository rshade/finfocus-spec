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

	"github.com/rshade/finfocus-spec/sdk/go/internal/semver"
)

// ErrSpecVersionMismatch is the error of a failed spec-version check. The
// manifest and GetPluginInfo name different spec versions. The error text
// quotes both versions.
var ErrSpecVersionMismatch = errors.New("spec version mismatch")

// specVersionConsistencyTests returns the Basic check that GetPluginInfo reports
// the manifest spec version. It is registered only when SuiteConfig.ManifestSpecVersion
// is set.
func specVersionConsistencyTests() []ConformanceSuiteTest {
	return []ConformanceSuiteTest{
		{
			Name: "RPCCorrectness_SpecVersionMatchesManifest",
			Description: "Validates that GetPluginInfo spec_version names the manifest spec version " +
				"set with WithManifestSpecVersion; a leading v is ignored, and Unimplemented is not compared",
			Category: CategoryRPCCorrectness,
			MinLevel: ConformanceLevelBasic,
			TestFunc: testSpecVersionMatchesManifest,
		},
	}
}

// testSpecVersionMatchesManifest compares the manifest version on the harness with the
// spec version already stored on the capability profile. It does not call GetPluginInfo
// itself; discoverCapabilities reuses the suite's one snapshot. Registration keeps the
// check when a version was set at that moment. SetConfig can clear the version later,
// and an empty version then skips the comparison.
func testSpecVersionMatchesManifest(harness *TestHarness) TestResult {
	start := time.Now()
	manifestVersion := harness.manifestSpecVersion
	if manifestVersion == "" {
		return TestResult{Method: MethodGetPluginInfo, Category: CategoryRPCCorrectness, Success: true,
			Duration: time.Since(start),
			Details:  "No manifest spec version set (WithManifestSpecVersion); not compared"}
	}
	harness.discoverCapabilities()
	profile := &harness.capabilities
	if profile.err != nil {
		return TestResult{Method: MethodGetPluginInfo, Category: CategoryRPCCorrectness,
			Error: profile.err, Duration: time.Since(start), Details: detailsCapabilityDiscoveryFailed}
	}
	if !profile.infoProvided {
		return TestResult{Method: MethodGetPluginInfo, Category: CategoryRPCCorrectness, Success: true,
			Duration: time.Since(start),
			Details:  "GetPluginInfo is Unimplemented; spec version not compared"}
	}
	reported := profile.infoSpecVersion
	if !semver.SameSpecVersion(manifestVersion, reported) {
		return TestResult{Method: MethodGetPluginInfo, Category: CategoryRPCCorrectness,
			Error: fmt.Errorf("%w: manifest %q, GetPluginInfo %q",
				ErrSpecVersionMismatch, manifestVersion, reported),
			Duration: time.Since(start),
			Details:  "GetPluginInfo spec_version differs from the manifest"}
	}
	return TestResult{Method: MethodGetPluginInfo, Category: CategoryRPCCorrectness, Success: true,
		Duration: time.Since(start),
		Details:  fmt.Sprintf("GetPluginInfo spec_version matches the manifest: %s", reported)}
}
