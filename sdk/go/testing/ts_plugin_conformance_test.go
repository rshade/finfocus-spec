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
	"context"
	"os"
	"path/filepath"
	"runtime"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	healthpb "google.golang.org/grpc/health/grpc_health_v1"

	plugintesting "github.com/rshade/finfocus-spec/sdk/go/testing"
)

func TestTypeScriptServePluginBlackBoxConformance(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("POSIX shell launcher not used on Windows")
	}

	repoRoot, err := filepath.Abs(filepath.Join("..", "..", ".."))
	require.NoError(t, err)

	tsxBin := filepath.Join(repoRoot, "sdk", "typescript", "node_modules", ".bin", "tsx")
	nodeModules := filepath.Join(repoRoot, "sdk", "typescript", "node_modules")
	middlewareDist := filepath.Join(repoRoot, "sdk", "typescript", "packages", "middleware", "dist", "index.js")
	pluginEntry := filepath.Join(repoRoot, "examples", "plugins", "ts-minimal", "plugin.ts")

	for _, path := range []string{tsxBin, middlewareDist, pluginEntry} {
		if _, statErr := os.Stat(path); statErr != nil {
			t.Skipf("TypeScript SDK artifact %s not present: %v", path, statErr)
		}
	}

	harness := plugintesting.NewBinaryHarness(plugintesting.BinaryConfig{
		BinaryPath:      tsxBin,
		Args:            []string{pluginEntry, "--port", "0"},
		Env:             []string{"NODE_PATH=" + nodeModules},
		StartupTimeout:  15 * time.Second,
		ShutdownTimeout: 5 * time.Second,
	})

	startCtx, cancelStart := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancelStart()

	require.NoError(t, harness.Start(startCtx))
	t.Cleanup(func() {
		assert.NoError(t, harness.Stop(), "stderr: %s", harness.Stderr())
	})

	// Verify grpc.health.v1.Health/Check over Go gRPC TCP client.
	healthClient := healthpb.NewHealthClient(harness.Conn())
	healthCtx, cancelHealth := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancelHealth()

	overallHealth, err := healthClient.Check(healthCtx, &healthpb.HealthCheckRequest{Service: ""})
	require.NoError(t, err)
	assert.Equal(t, healthpb.HealthCheckResponse_SERVING, overallHealth.GetStatus())

	svcHealth, err := healthClient.Check(healthCtx, &healthpb.HealthCheckRequest{
		Service: "finfocus.v1.CostSourceService",
	})
	require.NoError(t, err)
	assert.Equal(t, healthpb.HealthCheckResponse_SERVING, svcHealth.GetStatus())

	// Run Stage 1's Basic conformance suite black-box against the live TypeScript plugin.
	result, err := plugintesting.RunConformanceWithConn(harness.Conn(), plugintesting.ConformanceLevelBasic)
	require.NoError(t, err)
	require.NotNil(t, result)
	for cat, catResult := range result.Categories {
		for _, tr := range catResult.Results {
			if !tr.Success {
				t.Logf("FAIL [%s] %s: err=%v details=%s", cat, tr.Name, tr.Error, tr.Details)
			}
		}
	}
	assert.True(t, result.Passed(), "conformance failed: summary=%+v\nstderr:\n%s",
		result.Summary, harness.Stderr())
	assert.Equal(t, 0, result.Summary.Failed)
	assert.Positive(t, result.Summary.Passed)
}
