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
	"fmt"
	"strings"
	"testing"
	"time"

	"google.golang.org/grpc"
	"google.golang.org/protobuf/types/known/timestamppb"

	pbc "github.com/rshade/finfocus-spec/sdk/go/proto/finfocus/v1"
)

// UnitMetricSourceServer is the server surface the unit metric harness and conformance
// runner drive. Every pluginsdk.UnitMetricSourceProvider satisfies it.
type UnitMetricSourceServer interface {
	GetUnitMetrics(ctx context.Context, req *pbc.GetUnitMetricsRequest) (*pbc.GetUnitMetricsResponse, error)
}

type unitMetricSourceAdapter struct {
	pbc.UnimplementedUnitMetricSourceServiceServer

	impl UnitMetricSourceServer
}

func (a *unitMetricSourceAdapter) GetUnitMetrics(
	ctx context.Context, req *pbc.GetUnitMetricsRequest,
) (*pbc.GetUnitMetricsResponse, error) {
	return a.impl.GetUnitMetrics(ctx, req)
}

// UnitMetricSourceHarness serves a UnitMetricSourceServer over an in-memory bufconn.
type UnitMetricSourceHarness struct {
	bufconnHarness[pbc.UnitMetricSourceServiceClient]
}

// NewUnitMetricSourceHarness creates a harness serving impl as UnitMetricSourceService.
func NewUnitMetricSourceHarness(impl UnitMetricSourceServer) *UnitMetricSourceHarness {
	return &UnitMetricSourceHarness{newBufconnHarness(func(s *grpc.Server) {
		pbc.RegisterUnitMetricSourceServiceServer(s, &unitMetricSourceAdapter{impl: impl})
	}, pbc.NewUnitMetricSourceServiceClient)}
}

// Client returns the connected UnitMetricSourceService client, or nil before Start.
func (h *UnitMetricSourceHarness) Client() pbc.UnitMetricSourceServiceClient {
	return h.client
}

// RunUnitMetricSourceConformance serves impl over a UnitMetricSourceHarness and checks
// valid half-open windows, unknown-metric warnings, and InvalidArgument rejection on
// missing, zero-width, or inverted windows, empty selector keys, and blank metric names.
func RunUnitMetricSourceConformance(t *testing.T, impl UnitMetricSourceServer) {
	t.Helper()
	harness := NewUnitMetricSourceHarness(impl)
	harness.Start(t)
	defer harness.Stop()
	runSourceScenarios(t, unitMetricSourceScenarios(harness.Client()))
}

// RunUnitMetricSourceConformanceWithConnContext runs the unit metric contract checks over
// an existing gRPC client connection without requiring *testing.T.
func RunUnitMetricSourceConformanceWithConnContext(
	ctx context.Context, conn grpc.ClientConnInterface,
) (*ConformanceResult, error) {
	if err := checkConn(conn); err != nil {
		return nil, err
	}
	scenarios := sourceScenariosToOptional(
		"GetUnitMetrics",
		unitMetricSourceScenarios(pbc.NewUnitMetricSourceServiceClient(conn)),
	)
	return runOptionalScenarios(ctx, TestCategory("unit_metric_source"), commitmentScenarioTimeout, scenarios)
}

// RunUnitMetricSourceConformanceWithConn runs the unit metric contract checks over an
// existing gRPC client connection.
func RunUnitMetricSourceConformanceWithConn(t *testing.T, conn grpc.ClientConnInterface) {
	t.Helper()
	res, err := RunUnitMetricSourceConformanceWithConnContext(t.Context(), conn)
	reportOptionalConformance(t, res, err)
}

func unitMetricSourceScenarios(client pbc.UnitMetricSourceServiceClient) []sourceScenario {
	start := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	end := start.Add(time.Hour)
	validWindow := func() *pbc.GetUnitMetricsRequest {
		return &pbc.GetUnitMetricsRequest{
			Start: timestamppb.New(start),
			End:   timestamppb.New(end),
		}
	}
	reject := func(ctx context.Context, req *pbc.GetUnitMetricsRequest, what string) error {
		_, err := client.GetUnitMetrics(ctx, req)
		return wantInvalidArgument(err, what)
	}
	return []sourceScenario{
		{name: "valid_window", run: func(ctx context.Context) error {
			resp, err := client.GetUnitMetrics(ctx, validWindow())
			if err != nil {
				return fmt.Errorf("valid window failed: %w", err)
			}
			return ValidateGetUnitMetricsResponse(resp)
		}},
		{name: "unknown_metric_warns", run: func(ctx context.Context) error {
			const unknown = "conformance_unknown_unit_metric"
			req := validWindow()
			req.Metrics = []string{unknown}
			resp, err := client.GetUnitMetrics(ctx, req)
			if err != nil {
				return fmt.Errorf("unknown metric failed: %w", err)
			}
			if valErr := ValidateGetUnitMetricsResponse(resp); valErr != nil {
				return valErr
			}
			if len(resp.GetRows()) != 0 {
				return fmt.Errorf("expected no rows when only %q was requested", unknown)
			}
			for _, warning := range resp.GetWarnings() {
				if strings.TrimSpace(warning) != "" {
					return nil
				}
			}
			return fmt.Errorf("expected a nonblank warning for %q", unknown)
		}},
		{name: "missing_start", run: func(ctx context.Context) error {
			return reject(ctx, &pbc.GetUnitMetricsRequest{End: timestamppb.New(end)}, "a request without start")
		}},
		{name: "missing_end", run: func(ctx context.Context) error {
			return reject(ctx, &pbc.GetUnitMetricsRequest{Start: timestamppb.New(start)}, "a request without end")
		}},
		{name: "zero_width_window", run: func(ctx context.Context) error {
			ts := timestamppb.New(start)
			return reject(ctx, &pbc.GetUnitMetricsRequest{Start: ts, End: ts}, "a zero-width window")
		}},
		{name: "inverted_window", run: func(ctx context.Context) error {
			return reject(ctx, &pbc.GetUnitMetricsRequest{
				Start: timestamppb.New(end), End: timestamppb.New(start),
			}, "an inverted window")
		}},
		{name: "empty_selector_key", run: func(ctx context.Context) error {
			req := validWindow()
			req.Selector = map[string]string{"": "x"}
			return reject(ctx, req, "an empty selector key")
		}},
		{name: "blank_metric_name", run: func(ctx context.Context) error {
			req := validWindow()
			req.Metrics = []string{"  "}
			return reject(ctx, req, "a blank metric name")
		}},
	}
}
