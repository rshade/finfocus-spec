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
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"google.golang.org/protobuf/encoding/protojson"

	"github.com/rshade/finfocus-spec/sdk/go/pluginsdk"
	pbc "github.com/rshade/finfocus-spec/sdk/go/proto/finfocus/v1"
)

const supportLifecycleExamplesDir = "../../../examples/support-lifecycle"

func TestSupportLifecycleExamplesValidate(t *testing.T) {
	paths, err := filepath.Glob(filepath.Join(supportLifecycleExamplesDir, "*.json"))
	require.NoError(t, err)
	require.NotEmpty(t, paths)

	for _, path := range paths {
		t.Run(filepath.Base(path), func(t *testing.T) {
			raw, readErr := os.ReadFile(path)
			require.NoError(t, readErr)
			var resp pbc.GetProjectedCostResponse
			require.NoError(t, protojson.Unmarshal(raw, &resp))
			lifecycle := resp.GetSupportLifecycle()
			require.NotNil(t, lifecycle)
			require.NoError(t, pluginsdk.ValidateGetProjectedCostResponse(&resp))
			_, _, mismatch := pluginsdk.SupportPhaseMismatch(lifecycle, lifecycle.GetAsOf().AsTime())
			assert.False(t, mismatch, "reported phase disagrees with the dates at as_of")
		})
	}
}

func TestSupportLifecycleExamplesCoverProviders(t *testing.T) {
	paths, err := filepath.Glob(filepath.Join(supportLifecycleExamplesDir, "*.json"))
	require.NoError(t, err)
	for _, provider := range []string{"aws", "azure", "gcp", "kubernetes"} {
		found := false
		for _, path := range paths {
			if strings.HasPrefix(filepath.Base(path), provider) {
				found = true
			}
		}
		assert.True(t, found, "no %s example", provider)
	}
}

func TestSupportLifecycleAWSExampleTiers(t *testing.T) {
	raw, err := os.ReadFile(filepath.Join(supportLifecycleExamplesDir, "aws-eks-extended.json"))
	require.NoError(t, err)
	var resp pbc.GetProjectedCostResponse
	require.NoError(t, protojson.Unmarshal(raw, &resp))

	lifecycle := resp.GetSupportLifecycle()
	atFirstTier := time.Date(2026, time.March, 1, 0, 0, 0, 0, time.UTC)
	phase, ok := pluginsdk.SupportPhaseAt(lifecycle, atFirstTier)
	require.True(t, ok)
	assert.Equal(t, pbc.SupportPhase_SUPPORT_PHASE_EXTENDED, phase)
	assert.InDelta(t, resp.GetCostPerMonth(), lifecycle.GetPhases()[1].GetMonthlyCost(), 1e-9)
	reported, implied, mismatch := pluginsdk.SupportPhaseMismatch(lifecycle, atFirstTier)
	assert.Equal(t, pbc.SupportPhase_SUPPORT_PHASE_EXTENDED, reported)
	assert.Equal(t, pbc.SupportPhase_SUPPORT_PHASE_EXTENDED, implied)
	assert.False(t, mismatch)
}

func jsonFilesUnder(t *testing.T, dir string) []string {
	t.Helper()
	var paths []string
	err := filepath.WalkDir(dir, func(path string, entry fs.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		if !entry.IsDir() && filepath.Ext(path) == ".json" {
			paths = append(paths, path)
		}
		return nil
	})
	require.NoError(t, err)
	return paths
}

func TestSupportLifecycleExamplesEveryFile(t *testing.T) {
	jsonFiles := jsonFilesUnder(t, supportLifecycleExamplesDir)
	require.NotEmpty(t, jsonFiles)

	validated := 0
	for _, path := range jsonFiles {
		t.Run(strings.TrimPrefix(path, supportLifecycleExamplesDir+string(filepath.Separator)), func(t *testing.T) {
			raw, readErr := os.ReadFile(path)
			require.NoError(t, readErr)
			var resp pbc.GetProjectedCostResponse
			require.NoError(t, protojson.Unmarshal(raw, &resp))
			require.NoError(t, pluginsdk.ValidateGetProjectedCostResponse(&resp))
			validated++
		})
	}
	assert.Equal(t, len(jsonFiles), validated, "every example file must be validated")
}
