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
	"strings"
	"testing"
	"time"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/types/known/timestamppb"

	pbc "github.com/rshade/finfocus-spec/sdk/go/proto/finfocus/v1"
	plugintesting "github.com/rshade/finfocus-spec/sdk/go/testing"
)

type unimplementedProjectedCostPlugin struct {
	*plugintesting.MockPlugin
}

func (p *unimplementedProjectedCostPlugin) GetProjectedCost(
	context.Context, *pbc.GetProjectedCostRequest,
) (*pbc.GetProjectedCostResponse, error) {
	return nil, status.Error(codes.Unimplemented, "projected cost not served")
}

func TestRPCCorrectness_GetProjectedCostSupportLifecycle(t *testing.T) {
	var test plugintesting.ConformanceSuiteTest
	for _, candidate := range plugintesting.RPCCorrectnessTests() {
		if candidate.Name == "RPCCorrectness_GetProjectedCostSupportLifecycle" {
			test = candidate
		}
	}
	if test.TestFunc == nil {
		t.Fatal("RPCCorrectness_GetProjectedCostSupportLifecycle is not registered")
	}
	if test.MinLevel != plugintesting.ConformanceLevelStandard {
		t.Errorf("MinLevel = %v, want Standard", test.MinLevel)
	}
	if test.Category != plugintesting.CategoryRPCCorrectness {
		t.Errorf("Category = %v, want %v", test.Category, plugintesting.CategoryRPCCorrectness)
	}

	overlapping := &pbc.SupportLifecycle{Phases: []*pbc.SupportPhaseWindow{
		{
			Phase: pbc.SupportPhase_SUPPORT_PHASE_STANDARD,
			Start: timestamppb.New(supportCheckEpoch()),
			End:   timestamppb.New(supportCheckEpoch().AddDate(0, 6, 0)),
		},
		{
			Phase: pbc.SupportPhase_SUPPORT_PHASE_EXTENDED,
			Start: timestamppb.New(supportCheckEpoch().AddDate(0, 3, 0)),
		},
	}}

	tests := []struct {
		name        string
		plugin      pbc.CostSourceServiceServer
		wantSuccess bool
		wantInError string
	}{
		{
			name:        "mock without a lifecycle passes",
			plugin:      plugintesting.NewMockPlugin(),
			wantSuccess: true,
		},
		{
			name: "mock with a well-formed lifecycle in every phase passes",
			plugin: func() pbc.CostSourceServiceServer {
				m := plugintesting.NewMockPlugin()
				m.SupportLifecycle = &pbc.SupportLifecycle{
					Product:      "postgresql",
					CurrentPhase: pbc.SupportPhase_SUPPORT_PHASE_STANDARD,
					Phases: []*pbc.SupportPhaseWindow{
						{
							Phase: pbc.SupportPhase_SUPPORT_PHASE_STANDARD,
							Start: timestamppb.New(supportCheckEpoch()),
							End:   timestamppb.New(supportCheckEpoch().AddDate(0, 6, 0)),
						},
						{
							Phase: pbc.SupportPhase_SUPPORT_PHASE_EXTENDED,
							Start: timestamppb.New(supportCheckEpoch().AddDate(0, 6, 0)),
							End:   timestamppb.New(supportCheckEpoch().AddDate(1, 0, 0)),
						},
						{
							Phase: pbc.SupportPhase_SUPPORT_PHASE_END_OF_LIFE,
							Start: timestamppb.New(supportCheckEpoch().AddDate(1, 0, 0)),
						},
					},
				}
				return m
			}(),
			wantSuccess: true,
		},
		{
			name: "mock with overlapping windows fails and names the end",
			plugin: func() pbc.CostSourceServiceServer {
				m := plugintesting.NewMockPlugin()
				m.SupportLifecycle = overlapping
				return m
			}(),
			wantInError: "support_lifecycle.phases[0].end",
		},
		{
			name:        "plugin that does not serve projected cost passes",
			plugin:      &unimplementedProjectedCostPlugin{MockPlugin: plugintesting.NewMockPlugin()},
			wantSuccess: true,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			harness := plugintesting.NewTestHarness(tc.plugin)
			harness.Start(t)
			defer harness.Stop()

			result := test.TestFunc(harness)
			if result.Success != tc.wantSuccess {
				t.Fatalf("Success = %v, want %v (error: %v, details: %s)",
					result.Success, tc.wantSuccess, result.Error, result.Details)
			}
			if tc.wantInError != "" &&
				(result.Error == nil || !strings.Contains(result.Error.Error(), tc.wantInError)) {
				t.Errorf("Error = %v, want it to contain %q", result.Error, tc.wantInError)
			}
		})
	}
}

func supportCheckEpoch() time.Time {
	return time.Date(2027, time.January, 1, 0, 0, 0, 0, time.UTC)
}
