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
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	connect "connectrpc.com/connect/v2"
	"connectrpc.com/connect/v2/connecthttp"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/protobuf/types/known/timestamppb"

	pbc "github.com/rshade/finfocus-spec/sdk/go/proto/finfocus/v1"
	"github.com/rshade/finfocus-spec/sdk/go/proto/finfocus/v1/pbcconnect"
)

// unknownUsageMetric is a name no usage vocabulary defines. Sources ignore it.
const unknownUsageMetric = "not_a_metric"

// statsCall is GetStats without gRPC call options, so a Connect client and a wrapped
// gRPC client both satisfy the usage scenarios.
type statsCall func(context.Context, *pbc.GetStatsRequest) (*pbc.GetStatsResponse, error)

func grpcStats(client pbc.UsageSourceServiceClient) statsCall {
	return func(ctx context.Context, req *pbc.GetStatsRequest) (*pbc.GetStatsResponse, error) {
		return client.GetStats(ctx, req)
	}
}

type usageConnectAdapter struct {
	impl UsageStatsServer
}

func (a usageConnectAdapter) GetStats(
	ctx context.Context, req *pbc.GetStatsRequest,
) (*pbc.GetStatsResponse, error) {
	resp, err := a.impl.GetStats(ctx, req)
	return resp, statusToConnect(err)
}

type usageScenario struct {
	name string
	run  func(context.Context, statsCall) error
}

// RunUsageSourceConformance serves impl over bufconn gRPC and over Connect and runs
// the usage scenarios on each. It checks structure and status codes, not which rows a
// source keeps. A historical window may be answered or declined with InvalidArgument.
func RunUsageSourceConformance(t *testing.T, impl UsageStatsServer) {
	t.Helper()
	if impl == nil {
		t.Fatal("usage source is nil")
	}
	t.Run("grpc", func(t *testing.T) {
		harness := NewUsageSourceHarness(impl)
		harness.Start(t)
		defer harness.Stop()
		reportUsageScenarios(t, grpcStats(harness.Client()))
	})
	t.Run("connect", func(t *testing.T) {
		client, stop := serveUsageConnect(impl)
		defer stop()
		reportUsageScenarios(t, client.GetStats)
	})
}

// RunUsageSourceConformanceWithConnContext runs the usage source contract scenarios
// over an existing gRPC client connection without requiring *testing.T. It returns
// ErrNilConnection when conn is nil and the context error when ctx is already done;
// check failures are recorded in the result.
func RunUsageSourceConformanceWithConnContext(
	ctx context.Context, conn grpc.ClientConnInterface,
) (*ConformanceResult, error) {
	if err := checkConn(conn); err != nil {
		return nil, err
	}
	call := grpcStats(pbc.NewUsageSourceServiceClient(conn))
	scenarios := usageScenarios()
	optScenarios := make([]optionalScenario, len(scenarios))
	for i, s := range scenarios {
		optScenarios[i] = optionalScenario{
			name:   s.name,
			method: "GetStats",
			run: func(scCtx context.Context) error {
				return s.run(scCtx, call)
			},
		}
	}
	ctx, cancel := context.WithTimeout(normalizeContext(ctx), DefaultTestTimeoutSeconds*time.Second)
	defer cancel()
	return runOptionalScenarios(ctx, TestCategory("usage_source"), 0, optScenarios)
}

// RunUsageSourceConformanceWithConn runs the usage source contract scenarios over
// an existing gRPC client connection.
func RunUsageSourceConformanceWithConn(t *testing.T, conn grpc.ClientConnInterface) {
	t.Helper()
	res, err := RunUsageSourceConformanceWithConnContext(t.Context(), conn)
	reportOptionalConformance(t, res, err)
}

func serveUsageConnect(impl UsageStatsServer) (pbcconnect.UsageSourceServiceClient, func()) {
	mux := http.NewServeMux()
	server := connect.NewServer()
	pbcconnect.RegisterUsageSourceServiceHandler(server, usageConnectAdapter{impl: impl})
	connecthttp.Mount(mux, server)
	httpServer := httptest.NewServer(mux)
	client := pbcconnect.NewUsageSourceServiceClient(
		connect.NewClient(connecthttp.NewTransport(httpServer.Client(), httpServer.URL)),
	)
	return client, httpServer.Close
}

func reportUsageScenarios(t *testing.T, call statsCall) {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), DefaultTestTimeoutSeconds*time.Second)
	defer cancel()
	results := runUsageScenarios(ctx, call)
	for _, scenario := range usageScenarios() {
		t.Run(scenario.name, func(t *testing.T) {
			if err := results[scenario.name]; err != nil {
				t.Error(err)
			}
		})
	}
}

func runUsageScenarios(ctx context.Context, call statsCall) map[string]error {
	scenarios := usageScenarios()
	results := make(map[string]error, len(scenarios))
	for _, scenario := range scenarios {
		results[scenario.name] = scenario.run(ctx, call)
	}
	return results
}

func usageScenarios() []usageScenario {
	return []usageScenario{
		{name: "run_rate", run: usageRunRate},
		{name: "historical_or_declined", run: usageHistoricalOrDeclined},
		{name: "inverted_window", run: usageInvertedWindow},
		{name: "one_sided_window", run: usageOneSidedWindow},
		{name: "selector_kept", run: usageSelectorKept},
		{name: "unknown_metric_accepted", run: usageUnknownMetric},
	}
}

func usageWindow() (*timestamppb.Timestamp, *timestamppb.Timestamp) {
	return timestamppb.New(time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)),
		timestamppb.New(time.Date(2026, 1, 2, 0, 0, 0, 0, time.UTC))
}

func usageRunRate(ctx context.Context, call statsCall) error {
	resp, err := call(ctx, &pbc.GetStatsRequest{})
	if err != nil {
		return fmt.Errorf("run_rate: %w", err)
	}
	if resp.GetMode() != pbc.StatsMode_STATS_MODE_RUN_RATE {
		return fmt.Errorf("run_rate: mode %s, want RUN_RATE", resp.GetMode())
	}
	if err = ValidateStatsResponse(resp); err != nil {
		return fmt.Errorf("run_rate: %w", err)
	}
	return nil
}

func usageHistoricalOrDeclined(ctx context.Context, call statsCall) error {
	start, end := usageWindow()
	resp, err := call(ctx, &pbc.GetStatsRequest{Start: start, End: end})
	if err != nil {
		return wantUsageCode(err, codes.InvalidArgument, "historical")
	}
	if resp.GetMode() != pbc.StatsMode_STATS_MODE_HISTORICAL {
		return fmt.Errorf("historical: mode %s, want HISTORICAL", resp.GetMode())
	}
	if err = ValidateStatsResponse(resp); err != nil {
		return fmt.Errorf("historical: %w", err)
	}
	return nil
}

func usageInvertedWindow(ctx context.Context, call statsCall) error {
	start, end := usageWindow()
	_, err := call(ctx, &pbc.GetStatsRequest{Start: end, End: start})
	return wantUsageCode(err, codes.InvalidArgument, "inverted window")
}

func usageOneSidedWindow(ctx context.Context, call statsCall) error {
	start, _ := usageWindow()
	_, err := call(ctx, &pbc.GetStatsRequest{Start: start})
	return wantUsageCode(err, codes.InvalidArgument, "one-sided window")
}

func usageSelectorKept(ctx context.Context, call statsCall) error {
	resp, err := call(ctx, &pbc.GetStatsRequest{
		Selector: map[string]string{subjectNamespace: fixtureNamespacePayments},
	})
	if err != nil {
		return fmt.Errorf("selector: %w", err)
	}
	if resp.GetMode() != pbc.StatsMode_STATS_MODE_RUN_RATE {
		return fmt.Errorf("selector: mode %s, want RUN_RATE", resp.GetMode())
	}
	if err = ValidateStatsResponse(resp); err != nil {
		return fmt.Errorf("selector: %w", err)
	}
	return nil
}

func usageUnknownMetric(ctx context.Context, call statsCall) error {
	resp, err := call(ctx, &pbc.GetStatsRequest{Metrics: []string{unknownUsageMetric}})
	if err != nil {
		return fmt.Errorf("unknown metric: %w", err)
	}
	// usage.proto ignores unknown names, reports them in warnings, and serves
	// an empty window as run-rate. A warning does not allow the metric back.
	if resp.GetMode() != pbc.StatsMode_STATS_MODE_RUN_RATE {
		return fmt.Errorf("unknown metric: mode %s, want RUN_RATE", resp.GetMode())
	}
	if err = ValidateStatsResponse(resp); err != nil {
		return fmt.Errorf("unknown metric: %w", err)
	}
	if !hasNonEmptyWarning(resp.GetWarnings()) {
		return fmt.Errorf("unknown metric %q produced no warning", unknownUsageMetric)
	}
	for _, row := range resp.GetRows() {
		if row.GetMetric() == unknownUsageMetric {
			return fmt.Errorf("unknown metric %q was returned", unknownUsageMetric)
		}
	}
	return nil
}

func hasNonEmptyWarning(warnings []string) bool {
	for _, warning := range warnings {
		if warning != "" {
			return true
		}
	}
	return false
}

func wantUsageCode(err error, want codes.Code, what string) error {
	if err == nil {
		return fmt.Errorf("%s was accepted; want %s", what, want)
	}
	if got := rpcCode(err); got != want {
		return fmt.Errorf("%s returned %s; want %s", what, got, want)
	}
	return nil
}
