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

// conformanceUsageSource is run-rate only. Historical windows are declined, and an
// unknown metric is reported in warnings rather than as a row.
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
