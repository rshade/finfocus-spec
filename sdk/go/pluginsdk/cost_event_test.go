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

package pluginsdk //nolint:testpackage // Uses unexported inferCapabilities and the shared in-package server helpers.

import (
	"context"
	"net"
	"net/http"
	"strings"
	"testing"
	"time"

	connect "connectrpc.com/connect/v2"
	"connectrpc.com/connect/v2/connecthttp"
	"github.com/rs/zerolog"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/credentials/insecure"
	healthpb "google.golang.org/grpc/health/grpc_health_v1"
	"google.golang.org/protobuf/types/known/timestamppb"

	pbc "github.com/rshade/finfocus-spec/sdk/go/proto/finfocus/v1"
	"github.com/rshade/finfocus-spec/sdk/go/proto/finfocus/v1/pbcconnect"
	plugintesting "github.com/rshade/finfocus-spec/sdk/go/testing"
)

const costEventSourceInferredWarning = "cost event source relies on inferred capabilities, which include " +
	"pricing capabilities; source-only plugins should set PluginInfo.Capabilities explicitly"

// costEventSourceTestPlugin is a cost-only plugin that also serves CostEventSourceService.
type costEventSourceTestPlugin struct {
	*BasePlugin

	inner CostEventSourceProvider
}

func newCostEventSourceTestPlugin(t *testing.T) *costEventSourceTestPlugin {
	t.Helper()
	t0 := time.Date(2026, 12, 16, 10, 0, 0, 0, time.UTC)
	amt := float64(500)
	src, err := plugintesting.NewMockCostEventSource([]*pbc.CostEvent{
		{
			Id:         "evt-1",
			Type:       pbc.CostEventType_COST_EVENT_TYPE_BUDGET_THRESHOLD,
			Severity:   pbc.CostEventSeverity_COST_EVENT_SEVERITY_WARNING,
			OccurredAt: timestamppb.New(t0),
			Title:      "Budget 80% crossed",
			Source:     "aws-budgets",
			Provider:   "aws",
			Amount:     &amt,
			Currency:   "USD",
		},
		{
			Id:         "evt-2",
			Type:       pbc.CostEventType_COST_EVENT_TYPE_SPEND_SPIKE,
			Severity:   pbc.CostEventSeverity_COST_EVENT_SEVERITY_CRITICAL,
			OccurredAt: timestamppb.New(t0.Add(time.Minute)),
			Title:      "Runaway token spike",
			Source:     "litellm",
			Provider:   "openai",
		},
	})
	require.NoError(t, err)
	return &costEventSourceTestPlugin{
		BasePlugin: NewBasePlugin("cost-event-source-test"),
		inner:      src,
	}
}

func (p *costEventSourceTestPlugin) ListCostEvents(
	ctx context.Context, req *pbc.ListCostEventsRequest,
) (*pbc.ListCostEventsResponse, error) {
	return p.inner.ListCostEvents(ctx, req)
}

type listCostEventsFunc func(
	ctx context.Context, req *pbc.ListCostEventsRequest,
) (*pbc.ListCostEventsResponse, error)

func startCostEventSourceServer(
	t *testing.T, plugin Plugin, web bool, opts ...func(*ServeConfig),
) (string, listCostEventsFunc) {
	t.Helper()

	listener, err := net.Listen("tcp", "127.0.0.1:0")
	require.NoError(t, err)
	addr := listener.Addr().String()

	config := ServeConfig{Plugin: plugin, Listener: listener, Web: WebConfig{Enabled: web}}
	for _, opt := range opts {
		opt(&config)
	}

	ctx, cancel := context.WithCancel(context.Background())
	errCh := make(chan error, 1)
	go func() { errCh <- Serve(ctx, config) }()
	t.Cleanup(func() {
		http.DefaultClient.CloseIdleConnections()
		cancel()
		select {
		case <-errCh:
		case <-time.After(usageCallTimeout):
			t.Error("server did not shut down in time")
		}
	})

	if web {
		client := pbcconnect.NewCostEventSourceServiceClient(
			connect.NewClient(connecthttp.NewTransport(http.DefaultClient, "http://"+addr)),
		)
		return addr, func(ctx context.Context, req *pbc.ListCostEventsRequest) (
			*pbc.ListCostEventsResponse, error,
		) {
			resp, callErr := client.ListCostEvents(ctx, req)
			if callErr != nil {
				return nil, callErr
			}
			return resp, nil
		}
	}

	conn, err := grpc.NewClient(addr, grpc.WithTransportCredentials(insecure.NewCredentials()))
	require.NoError(t, err)
	t.Cleanup(func() { _ = conn.Close() })
	client := pbc.NewCostEventSourceServiceClient(conn)
	return addr, func(ctx context.Context, req *pbc.ListCostEventsRequest) (
		*pbc.ListCostEventsResponse, error,
	) {
		return client.ListCostEvents(ctx, req)
	}
}

func callListCostEvents(
	t *testing.T, call listCostEventsFunc, req *pbc.ListCostEventsRequest,
) (*pbc.ListCostEventsResponse, error) {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), usageCallTimeout)
	defer cancel()
	return call(ctx, req)
}

func TestCostEventSourceTransportParity(t *testing.T) {
	for _, tr := range usageTransports {
		t.Run(tr.name, func(t *testing.T) {
			_, call := startCostEventSourceServer(t, newCostEventSourceTestPlugin(t), tr.web)
			req := &pbc.ListCostEventsRequest{PageSize: 1}

			resp, err := callListCostEvents(t, call, req)
			require.NoError(t, err)
			require.NoError(t, ValidateListCostEventsResponse(req, resp))
			require.Len(t, resp.GetEvents(), 1)
			assert.Equal(t, "evt-1", resp.GetEvents()[0].GetId())
			assert.NotEmpty(t, resp.GetNextCursor())

			page2Req := &pbc.ListCostEventsRequest{PageSize: 1, Cursor: resp.GetNextCursor()}
			page2, err := callListCostEvents(t, call, page2Req)
			require.NoError(t, err)
			require.NoError(t, ValidateListCostEventsResponse(page2Req, page2))
			require.Len(t, page2.GetEvents(), 1)
			assert.Equal(t, "evt-2", page2.GetEvents()[0].GetId())
			assert.Empty(t, page2.GetNextCursor())

			_, err = callListCostEvents(t, call, &pbc.ListCostEventsRequest{PageSize: -1})
			code, _ := wireCode(t, err, tr.web)
			assert.Equal(t, codes.InvalidArgument, code)
		})
	}
}

func checkCostEventSourceHealth(t *testing.T, addr string) (*healthpb.HealthCheckResponse, error) {
	t.Helper()
	client := connect.NewClient(connecthttp.NewTransport(http.DefaultClient, "http://"+addr))
	ctx, cancel := context.WithTimeout(context.Background(), usageCallTimeout)
	defer cancel()
	return healthCheckCall(ctx, client, &healthpb.HealthCheckRequest{
		Service: pbcconnect.CostEventSourceServiceName,
	})
}

func TestCostEventSourceNotRegistered(t *testing.T) {
	for _, tr := range usageTransports {
		t.Run(tr.name, func(t *testing.T) {
			addr, call := startCostEventSourceServer(t, NewBasePlugin("cost-only"), tr.web)

			_, err := callListCostEvents(t, call, &pbc.ListCostEventsRequest{})
			code, _ := wireCode(t, err, tr.web)
			assert.Equal(t, codes.Unimplemented, code)

			if tr.web {
				_, healthErr := checkCostEventSourceHealth(t, addr)
				assert.Equal(t, connect.CodeNotFound, connect.CodeOf(healthErr))
			}
		})
	}
}

func TestCostEventSourceHealth(t *testing.T) {
	addr, _ := startCostEventSourceServer(t, newCostEventSourceTestPlugin(t), true)

	resp, err := checkCostEventSourceHealth(t, addr)
	require.NoError(t, err)
	assert.Equal(t, healthpb.HealthCheckResponse_SERVING, resp.GetStatus())
}

func TestCostEventSourceCapability(t *testing.T) {
	const capability = pbc.PluginCapability_PLUGIN_CAPABILITY_COST_EVENT_SOURCE
	assert.Contains(t, inferCapabilities(newCostEventSourceTestPlugin(t)), capability)
	assert.NotContains(t, inferCapabilities(NewBasePlugin("cost-only")), capability)
	assert.True(t, IsValidCapability(capability))
	assert.Equal(t, "supports_cost_event_source", CapabilityToLegacyName(capability))
}

func TestCostEventSourceWarning(t *testing.T) {
	explicit := NewPluginInfo("cost-events", "v1.0.0",
		WithCapabilities(pbc.PluginCapability_PLUGIN_CAPABILITY_COST_EVENT_SOURCE))

	tests := []struct {
		name     string
		plugin   Plugin
		info     *PluginInfo
		wantWarn int
	}{
		{name: "inferred capabilities", plugin: newCostEventSourceTestPlugin(t), wantWarn: 1},
		{name: "explicit capabilities", plugin: newCostEventSourceTestPlugin(t), info: explicit},
		{name: "not a cost event source", plugin: NewBasePlugin("cost-only")},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var logs syncBuffer
			logger := zerolog.New(&logs)
			_, call := startCostEventSourceServer(t, tt.plugin, false, func(c *ServeConfig) {
				c.Logger = &logger
				c.PluginInfo = tt.info
			})

			_, _ = callListCostEvents(t, call, &pbc.ListCostEventsRequest{})

			assert.Equal(t, tt.wantWarn, strings.Count(logs.String(), costEventSourceInferredWarning))
		})
	}
}
