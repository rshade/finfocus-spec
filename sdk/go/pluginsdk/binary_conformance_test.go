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
	"os/exec"
	"path/filepath"
	"runtime"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/rshade/finfocus-spec/sdk/go/pluginsdk"
	pbc "github.com/rshade/finfocus-spec/sdk/go/proto/finfocus/v1"
	plugintesting "github.com/rshade/finfocus-spec/sdk/go/testing"
)

const exampleStartupTimeout = 60 * time.Second

func exampleSampleResource() *pbc.ResourceDescriptor {
	return &pbc.ResourceDescriptor{
		Provider:     "custom",
		ResourceType: "instance",
		Sku:          "standard",
		Region:       "region-1",
	}
}

func buildExamplePluginBinary(t *testing.T) string {
	t.Helper()

	binName := "exampleplugin"
	if runtime.GOOS == "windows" {
		binName += ".exe"
	}
	binPath := filepath.Join(t.TempDir(), binName)

	cmd := exec.CommandContext(t.Context(), "go", "build", "-o", binPath, "./testdata/exampleplugin")
	out, err := cmd.CombinedOutput()
	require.NoError(t, err, "build exampleplugin failed: %s", string(out))
	return binPath
}

func TestPluginsdkRunBinaryConformance(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping binary compilation test in short mode")
	}

	binPath := buildExamplePluginBinary(t)

	res, err := pluginsdk.RunBinaryConformance(
		pluginsdk.BinaryConfig{
			BinaryPath:      binPath,
			StartupTimeout:  exampleStartupTimeout,
			ShutdownTimeout: plugintesting.DefaultBinaryShutdownTimeout,
		},
		pluginsdk.ConformanceLevelStandard,
		pluginsdk.WithExpectedName("example-binary-plugin"),
		pluginsdk.WithManifestSpecVersion(pluginsdk.SpecVersion),
		pluginsdk.WithSampleResource(exampleSampleResource()),
	)
	require.NoError(t, err)
	require.NotNil(t, res)
	if !assert.True(t, res.Passed()) {
		pluginsdk.PrintConformanceReport(t, res)
	}
	assert.Equal(t, "example-binary-plugin", res.PluginName)

	t.Run("RunConformanceOnAddress", func(t *testing.T) {
		harness := plugintesting.NewBinaryHarness(pluginsdk.BinaryConfig{
			BinaryPath:     binPath,
			StartupTimeout: exampleStartupTimeout,
		})
		require.NoError(t, harness.Start(t.Context()))
		defer func() {
			assert.NoError(t, harness.Stop())
		}()

		addrRes, addrErr := pluginsdk.RunConformanceOnAddress(
			harness.Address(),
			pluginsdk.ConformanceLevelBasic,
			pluginsdk.WithExpectedName("example-binary-plugin"),
			pluginsdk.WithSampleResource(exampleSampleResource()),
		)
		require.NoError(t, addrErr)
		require.NotNil(t, addrRes)
		assert.True(t, addrRes.Passed())
	})
}
