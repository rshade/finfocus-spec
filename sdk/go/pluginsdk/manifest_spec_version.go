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

package pluginsdk

import (
	"fmt"

	"github.com/rshade/finfocus-spec/sdk/go/internal/semver"
	pbc "github.com/rshade/finfocus-spec/sdk/go/proto/finfocus/v1"
	plugintesting "github.com/rshade/finfocus-spec/sdk/go/testing"
)

// CheckManifestSpecVersion reports whether m's specification.spec_version names the
// spec version this binary was built with (SpecVersion). Pass the manifest LoadManifest
// returns. A single leading "v" is ignored, because the manifest schema writes "0.8.1"
// and GetPluginInfo writes "v0.8.1".
//
// A nil manifest, a missing specification, or a different version returns
// ErrSpecVersionMismatch. The error text names the manifest version and SpecVersion.
func CheckManifestSpecVersion(m *pbc.PluginManifest) error {
	reported := SpecVersion
	if m == nil {
		return fmt.Errorf("%w: manifest is nil, SDK %q", plugintesting.ErrSpecVersionMismatch, reported)
	}
	manifestVersion := ""
	if spec := m.GetSpecification(); spec != nil {
		manifestVersion = spec.GetSpecVersion()
	}
	if semver.SameSpecVersion(manifestVersion, reported) {
		return nil
	}
	return fmt.Errorf("%w: manifest %q, SDK %q", plugintesting.ErrSpecVersionMismatch, manifestVersion, reported)
}
