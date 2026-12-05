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

package pluginsdk_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"google.golang.org/protobuf/encoding/protojson"

	"github.com/rshade/finfocus-spec/sdk/go/pluginsdk"
	pbc "github.com/rshade/finfocus-spec/sdk/go/proto/finfocus/v1"
)

const licenseExamplesDir = "../../../examples/support-lifecycle/license"

func loadLicenseExamples(t *testing.T) map[string]*pbc.GetProjectedCostResponse {
	t.Helper()
	paths, err := filepath.Glob(filepath.Join(licenseExamplesDir, "*.json"))
	require.NoError(t, err)
	require.NotEmpty(t, paths)

	examples := make(map[string]*pbc.GetProjectedCostResponse, len(paths))
	for _, path := range paths {
		raw, readErr := os.ReadFile(path)
		require.NoError(t, readErr)
		var resp pbc.GetProjectedCostResponse
		require.NoError(t, protojson.Unmarshal(raw, &resp), path)
		examples[filepath.Base(path)] = &resp
	}
	return examples
}

func TestLicenseExamplesValidate(t *testing.T) {
	for name, resp := range loadLicenseExamples(t) {
		t.Run(name, func(t *testing.T) {
			require.NoError(t, pluginsdk.ValidateGetProjectedCostResponse(resp))
		})
	}
}

func TestLicenseExamplesCoverProvidersAndModels(t *testing.T) {
	examples := loadLicenseExamples(t)
	for _, provider := range []string{"aws", "azure", "gcp", "kubernetes"} {
		found := false
		for name := range examples {
			if strings.HasPrefix(name, provider) {
				found = true
				break
			}
		}
		assert.True(t, found, "missing license example for provider %s", provider)
	}

	for _, provider := range []string{"aws-rds", "azure-hybrid-benefit"} {
		included := examples[provider+"-license-included.json"]
		byol := examples[provider+"-bring-your-own.json"]
		require.NotNil(t, included, provider)
		require.NotNil(t, byol, provider)
		assert.Equal(t, pbc.LicenseModel_LICENSE_MODEL_INCLUDED, included.GetLicenseModel())
		assert.Equal(t, pbc.LicenseModel_LICENSE_MODEL_BRING_YOUR_OWN, byol.GetLicenseModel())
		assert.NotNil(t, included.LicenseIncludedMonthlyCost, "both prices are reported for "+provider)
		assert.NotNil(t, included.BringYourOwnMonthlyCost, "both prices are reported for "+provider)
	}

	for _, name := range []string{"gcp-compute-linux-none.json", "kubernetes-none.json"} {
		assert.Equal(t, pbc.LicenseModel_LICENSE_MODEL_NONE, examples[name].GetLicenseModel(), name)
	}
}
