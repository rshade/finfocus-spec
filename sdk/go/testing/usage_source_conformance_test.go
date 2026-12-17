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
	"testing"
	"time"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	pbc "github.com/rshade/finfocus-spec/sdk/go/proto/finfocus/v1"
	plugintesting "github.com/rshade/finfocus-spec/sdk/go/testing"
)

// conformanceUsageSource is run-rate only. Historical windows are declined. An
// unknown metric produces a non-empty warning and is not returned as a row.
type conformanceUsageSource struct{}

func (conformanceUsageSource) GetStats(
	_ context.Context, req *pbc.GetStatsRequest,
) (*pbc.GetStatsResponse, error) {
	if err := plugintesting.ValidateGetStatsRequest(req); err != nil {
		return nil, status.Error(codes.InvalidArgument, err.Error())
	}
	if req.GetStart() != nil || req.GetEnd() != nil {
		return nil, status.Error(codes.InvalidArgument, "historical mode is not served")
	}
	resp := validStatsResponse()
	gpu := workloadRow("gpu_usage", 0.5)
	gpu.Unit = "gpu"
	tokens := workloadRow("tokens_input", 128)
	tokens.Unit = "tokens"
	resp.Rows = append(resp.Rows, gpu, tokens)
	for _, metric := range req.GetMetrics() {
		if metric == "not_a_metric" {
			resp.Warnings = append(resp.Warnings, `unknown metric "not_a_metric" ignored`)
		}
	}
	return resp, nil
}

type unspecifiedUsageSource struct{}

func (unspecifiedUsageSource) GetStats(
	_ context.Context, req *pbc.GetStatsRequest,
) (*pbc.GetStatsResponse, error) {
	if err := plugintesting.ValidateGetStatsRequest(req); err != nil {
		return nil, status.Error(codes.InvalidArgument, err.Error())
	}
	if req.GetStart() != nil || req.GetEnd() != nil {
		return nil, status.Error(codes.InvalidArgument, "historical mode is not served")
	}
	return &pbc.GetStatsResponse{}, nil
}

func TestUsageSourceConformanceReference(t *testing.T) {
	plugintesting.RunUsageSourceConformance(t, conformanceUsageSource{})
}

// unknownMetricFixture serves a valid run-rate and declines historical windows.
// Only a request that names not_a_metric applies the scripted mode, warning, and row.
type unknownMetricFixture struct {
	mode         pbc.StatsMode
	warnings     []string
	returnMetric bool
}

func (f unknownMetricFixture) GetStats(
	_ context.Context, req *pbc.GetStatsRequest,
) (*pbc.GetStatsResponse, error) {
	if err := plugintesting.ValidateGetStatsRequest(req); err != nil {
		return nil, status.Error(codes.InvalidArgument, err.Error())
	}
	if req.GetStart() != nil || req.GetEnd() != nil {
		return nil, status.Error(codes.InvalidArgument, "historical mode is not served")
	}
	resp := validStatsResponse()
	for _, metric := range req.GetMetrics() {
		if metric != "not_a_metric" {
			continue
		}
		if f.mode != pbc.StatsMode_STATS_MODE_UNSPECIFIED {
			resp.Mode = f.mode
		}
		resp.Warnings = append(resp.Warnings, f.warnings...)
		if f.returnMetric {
			resp.Rows = append(resp.Rows, &pbc.UsageRow{
				Subject: map[string]string{"kind": "workload", "pod": "extra"},
				Metric:  metric,
				Amount:  1,
				Unit:    "core",
			})
		}
	}
	return resp, nil
}

func TestUnknownMetricScenario(t *testing.T) {
	tests := []struct {
		name string
		src  unknownMetricFixture
	}{
		{
			name: "returned with warning",
			src: unknownMetricFixture{
				warnings:     []string{`unknown metric "not_a_metric" ignored`},
				returnMetric: true,
			},
		},
		{name: "no warning", src: unknownMetricFixture{}},
		{name: "blank warning", src: unknownMetricFixture{warnings: []string{""}}},
		{
			name: "historical mode",
			src: unknownMetricFixture{
				mode:     pbc.StatsMode_STATS_MODE_HISTORICAL,
				warnings: []string{"unknown metric ignored"},
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			results := usageScenarioResults(t, tt.src)
			if results["unknown_metric_accepted"] == nil {
				t.Fatal("unknown metric scenario passed")
			}
			if results["run_rate"] != nil {
				t.Fatalf("run_rate: %v", results["run_rate"])
			}
			if results["inverted_window"] != nil {
				t.Fatalf("inverted window: %v", results["inverted_window"])
			}
		})
	}
}

func usageScenarioResults(t *testing.T, impl plugintesting.UsageStatsServer) map[string]error {
	t.Helper()
	harness := plugintesting.NewUsageSourceHarness(impl)
	harness.Start(t)
	defer harness.Stop()
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	return plugintesting.RunUsageScenariosForTest(ctx, harness.Client())
}

func TestUsageSourceConformanceUnspecifiedMode(t *testing.T) {
	harness := plugintesting.NewUsageSourceHarness(unspecifiedUsageSource{})
	harness.Start(t)
	defer harness.Stop()

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	results := plugintesting.RunUsageScenariosForTest(ctx, harness.Client())
	if results["run_rate"] == nil {
		t.Fatal("unspecified mode passed run_rate")
	}
	if results["inverted_window"] != nil {
		t.Fatalf("inverted window: %v", results["inverted_window"])
	}
}
