//go:build python_conformance

package python_test

import (
	"os/exec"
	"testing"

	pbc "github.com/rshade/finfocus-spec/sdk/go/proto/finfocus/v1"
	plugintesting "github.com/rshade/finfocus-spec/sdk/go/testing"
)

func TestPythonPlugin(t *testing.T) {
	python, err := exec.LookPath("python")
	if err != nil {
		t.Fatal(err)
	}
	result, err := plugintesting.RunBinaryConformance(plugintesting.BinaryConfig{
		BinaryPath: python, Args: []string{"examples/plugin.py"},
	}, plugintesting.ConformanceLevelBasic,
		plugintesting.WithExpectedName("python-example"),
		plugintesting.WithSampleResource(&pbc.ResourceDescriptor{
			Provider: "custom", ResourceType: "instance", Sku: "standard", Region: "region-1",
		}),
	)
	if err != nil {
		t.Fatal(err)
	}
	if !result.Passed() || result.Summary.Passed == 0 {
		for name, category := range result.Categories {
			t.Logf("%s: %+v", name, category)
		}
		t.Fatalf("Python conformance failed: %+v", result.Summary)
	}
	t.Logf("Basic checks passed: %d", result.Summary.Passed)
}

func TestPythonUsageSource(t *testing.T) {
	python, err := exec.LookPath("python")
	if err != nil {
		t.Fatal(err)
	}
	harness := plugintesting.NewBinaryHarness(plugintesting.BinaryConfig{
		BinaryPath: python, Args: []string{"examples/multi_service.py"},
	})
	if err = harness.Start(t.Context()); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if stopErr := harness.Stop(); stopErr != nil {
			t.Error(stopErr)
		}
	})
	plugintesting.RunUsageSourceConformanceWithConn(t, harness.Conn())
}
