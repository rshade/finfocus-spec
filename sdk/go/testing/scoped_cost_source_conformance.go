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
	"context"

	"testing"
	"time"

	"google.golang.org/grpc"
	"google.golang.org/protobuf/types/known/timestamppb"

	pbc "github.com/rshade/finfocus-spec/sdk/go/proto/finfocus/v1"
)

// ScopedCostSourceServer is the server surface the scoped cost harness and conformance
// runner drive. Every pluginsdk.ScopedCostSourceProvider satisfies it.
type ScopedCostSourceServer interface {
	GetScopedCost(ctx context.Context, req *pbc.GetScopedCostRequest) (*pbc.GetScopedCostResponse, error)
}

type scopedCostSourceAdapter struct {
	pbc.UnimplementedScopedCostSourceServiceServer

	impl ScopedCostSourceServer
}

func (a *scopedCostSourceAdapter) GetScopedCost(
	ctx context.Context, req *pbc.GetScopedCostRequest,
) (*pbc.GetScopedCostResponse, error) {
	return a.impl.GetScopedCost(ctx, req)
}

// ScopedCostSourceHarness serves a ScopedCostSourceServer over an in-memory bufconn.
type ScopedCostSourceHarness struct {
	bufconnHarness[pbc.ScopedCostSourceServiceClient]
}

// NewScopedCostSourceHarness creates a harness serving impl as ScopedCostSourceService.
func NewScopedCostSourceHarness(impl ScopedCostSourceServer) *ScopedCostSourceHarness {
	return &ScopedCostSourceHarness{newBufconnHarness(func(s *grpc.Server) {
		pbc.RegisterScopedCostSourceServiceServer(s, &scopedCostSourceAdapter{impl: impl})
	}, pbc.NewScopedCostSourceServiceClient)}
}

// Client returns the connected ScopedCostSourceService client, or nil before Start.
func (h *ScopedCostSourceHarness) Client() pbc.ScopedCostSourceServiceClient {
	return h.client
}

// RunScopedCostSourceConformance checks scope, window and request rejection.
func RunScopedCostSourceConformance(t *testing.T, impl ScopedCostSourceServer) {
	t.Helper()
	harness := NewScopedCostSourceHarness(impl)
	harness.Start(t)
	defer harness.Stop()
	runSourceScenarios(t, scopedCostSourceScenarios(harness.Client()))
}

// RunScopedCostSourceConformanceWithConnContext runs the scoped cost contract checks over
// an existing gRPC client connection without requiring *testing.T.
func RunScopedCostSourceConformanceWithConnContext(
	ctx context.Context, conn grpc.ClientConnInterface,
) (*ConformanceResult, error) {
	if err := checkConn(conn); err != nil {
		return nil, err
	}
	scenarios := sourceScenariosToOptional(
		"GetScopedCost",
		scopedCostSourceScenarios(pbc.NewScopedCostSourceServiceClient(conn)),
	)
	return runOptionalScenarios(ctx, TestCategory("scoped_cost_source"), commitmentScenarioTimeout, scenarios)
}

// RunScopedCostSourceConformanceWithConn runs the scoped cost contract checks over an
// existing gRPC client connection.
func RunScopedCostSourceConformanceWithConn(t *testing.T, conn grpc.ClientConnInterface) {
	t.Helper()
	res, err := RunScopedCostSourceConformanceWithConnContext(t.Context(), conn)
	reportOptionalConformance(t, res, err)
}

func scopedCostSourceScenarios(client pbc.ScopedCostSourceServiceClient) []sourceScenario {
	start := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	query := func() *pbc.GetScopedCostRequest {
		return &pbc.GetScopedCostRequest{
			Scope: &pbc.CostScope{Provider: sourceConformanceProvider, ServiceName: resourceTypeCompute},
			Start: timestamppb.New(start),
			End:   timestamppb.New(start.Add(time.Hour)),
		}
	}
	return []sourceScenario{
		{name: "scope_and_window", run: func(ctx context.Context) error {
			req := query()
			resp, err := client.GetScopedCost(ctx, req)
			if err != nil {
				return err
			}
			return ValidateGetScopedCostResponse(req, resp)
		}},
		{name: "no_dimension", run: func(ctx context.Context) error {
			req := query()
			req.Scope.ServiceName = ""
			_, err := client.GetScopedCost(ctx, req)
			return wantInvalidArgument(err, "a provider without a dimension")
		}},
		{name: "empty_window", run: func(ctx context.Context) error {
			req := query()
			req.End = req.GetStart()
			_, err := client.GetScopedCost(ctx, req)
			return wantInvalidArgument(err, "empty scoped cost window")
		}},
	}
}
