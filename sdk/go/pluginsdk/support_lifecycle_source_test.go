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

package pluginsdk //nolint:testpackage // Uses the unexported usage-source test helpers.

import (
	"context"
	"fmt"
	"net"
	"net/http"
	"strings"
	"testing"
	"time"

	"connectrpc.com/connect"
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

const lifecycleSourceInferredWarning = "lifecycle source relies on inferred capabilities, which include pricing " +
	"capabilities; source-only plugins should set PluginInfo.Capabilities explicitly"

// lifecycleSourceTestPlugin is a cost-only plugin that also serves
// SupportLifecycleSourceService by delegating to inner.
type lifecycleSourceTestPlugin struct {
	*BasePlugin

	inner SupportLifecycleSourceProvider
}

func newLifecycleSourceTestPlugin(inner SupportLifecycleSourceProvider) *lifecycleSourceTestPlugin {
	return &lifecycleSourceTestPlugin{BasePlugin: NewBasePlugin("lifecycle-source-test"), inner: inner}
}

func (p *lifecycleSourceTestPlugin) GetSupportLifecycles(
	ctx context.Context, req *pbc.GetSupportLifecyclesRequest,
) (*pbc.GetSupportLifecyclesResponse, error) {
	return p.inner.GetSupportLifecycles(ctx, req)
}

type getSupportLifecyclesFunc func(
	ctx context.Context, req *pbc.GetSupportLifecyclesRequest,
) (*pbc.GetSupportLifecyclesResponse, error)

// startLifecycleSourceServer serves plugin through Serve on an injected loopback
// listener and returns its address and a GetSupportLifecycles client for the
// selected transport.
func startLifecycleSourceServer(
	t *testing.T, plugin Plugin, web bool, opts ...func(*ServeConfig),
) (string, getSupportLifecyclesFunc) {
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
		client := pbcconnect.NewSupportLifecycleSourceServiceClient(http.DefaultClient, "http://"+addr)
		return addr, func(ctx context.Context, req *pbc.GetSupportLifecyclesRequest) (
			*pbc.GetSupportLifecyclesResponse, error,
		) {
			resp, callErr := client.GetSupportLifecycles(ctx, connect.NewRequest(req))
			if callErr != nil {
				return nil, callErr
			}
			return resp.Msg, nil
		}
	}

	conn, err := grpc.NewClient(addr, grpc.WithTransportCredentials(insecure.NewCredentials()))
	require.NoError(t, err)
	t.Cleanup(func() { _ = conn.Close() })
	client := pbc.NewSupportLifecycleSourceServiceClient(conn)
	return addr, func(ctx context.Context, req *pbc.GetSupportLifecyclesRequest) (
		*pbc.GetSupportLifecyclesResponse, error,
	) {
		return client.GetSupportLifecycles(ctx, req)
	}
}

func callGetSupportLifecycles(
	t *testing.T, call getSupportLifecyclesFunc, req *pbc.GetSupportLifecyclesRequest,
) (*pbc.GetSupportLifecyclesResponse, error) {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), usageCallTimeout)
	defer cancel()
	return call(ctx, req)
}

func lifecycleSourceLookups(n int) []*pbc.ProductLookup {
	items := make([]*pbc.ProductLookup, n)
	for i := range items {
		items[i] = &pbc.ProductLookup{
			Resource: &pbc.ResourceDescriptor{Provider: "custom", ResourceType: "compute:instance"},
			Product:  "engine",
		}
	}
	return items
}

func lifecycleSourceMock() *plugintesting.MockSupportLifecycleSource {
	return &plugintesting.MockSupportLifecycleSource{
		Lifecycles: map[string]*pbc.SupportLifecycle{
			"engine": {
				Product: "engine",
				Phases: []*pbc.SupportPhaseWindow{{
					Phase: pbc.SupportPhase_SUPPORT_PHASE_STANDARD,
					End:   timestampAt("2027-01-01T00:00:00Z"),
				}},
			},
		},
	}
}

func timestampAt(s string) *timestamppb.Timestamp {
	parsed, err := time.Parse(time.RFC3339, s)
	if err != nil {
		panic(fmt.Sprintf("bad fixture time %q: %v", s, err))
	}
	return timestamppb.New(parsed)
}

func TestSupportLifecycleSourceTransportParity(t *testing.T) {
	for _, tr := range usageTransports {
		t.Run(tr.name, func(t *testing.T) {
			_, call := startLifecycleSourceServer(t, newLifecycleSourceTestPlugin(lifecycleSourceMock()), tr.web)
			req := &pbc.GetSupportLifecyclesRequest{Items: append(lifecycleSourceLookups(1), &pbc.ProductLookup{
				Resource: &pbc.ResourceDescriptor{Provider: "custom", ResourceType: "compute:instance"},
				Product:  "unknown-product",
			})}

			resp, err := callGetSupportLifecycles(t, call, req)
			require.NoError(t, err)
			require.NoError(t, plugintesting.ValidateGetSupportLifecyclesResponse(req, resp))
			require.Len(t, resp.GetResults(), 2)
			assert.Equal(t, "engine", resp.GetResults()[0].GetLifecycle().GetProduct())
			assert.Nil(t, resp.GetResults()[1].GetResult())
		})
	}
}

func TestSupportLifecycleSourceBatchTooLargeParity(t *testing.T) {
	for _, tr := range usageTransports {
		t.Run(tr.name, func(t *testing.T) {
			_, call := startLifecycleSourceServer(t, newLifecycleSourceTestPlugin(lifecycleSourceMock()), tr.web)

			_, err := callGetSupportLifecycles(t, call, &pbc.GetSupportLifecyclesRequest{
				Items: lifecycleSourceLookups(plugintesting.MaxSourceBatchSize + 1),
			})
			require.Error(t, err)
			if tr.web {
				var connectErr *connect.Error
				require.ErrorAs(t, err, &connectErr)
				assert.Equal(t, connect.CodeInvalidArgument, connectErr.Code())
				require.Len(t, connectErr.Details(), 1)
				return
			}
			assert.True(t, IsBatchTooLarge(err))
		})
	}
}

func TestSupportLifecycleSourceNotRegistered(t *testing.T) {
	for _, tr := range usageTransports {
		t.Run(tr.name, func(t *testing.T) {
			addr, call := startLifecycleSourceServer(t, NewBasePlugin("cost-only"), tr.web)

			_, err := callGetSupportLifecycles(t, call, &pbc.GetSupportLifecyclesRequest{})
			code, _ := wireCode(t, err, tr.web)
			assert.Equal(t, codes.Unimplemented, code)

			if tr.web {
				_, healthErr := checkLifecycleSourceHealth(t, addr)
				assert.Equal(t, connect.CodeNotFound, connect.CodeOf(healthErr))
			}
		})
	}
}

func checkLifecycleSourceHealth(t *testing.T, addr string) (*healthpb.HealthCheckResponse, error) {
	t.Helper()
	client := connect.NewClient[healthpb.HealthCheckRequest, healthpb.HealthCheckResponse](
		http.DefaultClient, "http://"+addr+"/grpc.health.v1.Health/Check")
	ctx, cancel := context.WithTimeout(context.Background(), usageCallTimeout)
	defer cancel()
	resp, err := client.CallUnary(ctx, connect.NewRequest(&healthpb.HealthCheckRequest{
		Service: pbcconnect.SupportLifecycleSourceServiceName,
	}))
	if err != nil {
		return nil, err
	}
	return resp.Msg, nil
}

func TestSupportLifecycleSourceHealth(t *testing.T) {
	addr, _ := startLifecycleSourceServer(t, newLifecycleSourceTestPlugin(lifecycleSourceMock()), true)

	resp, err := checkLifecycleSourceHealth(t, addr)
	require.NoError(t, err)
	assert.Equal(t, healthpb.HealthCheckResponse_SERVING, resp.GetStatus())
}

func TestSupportLifecycleSourceWarning(t *testing.T) {
	explicit := NewPluginInfo("lifecycle", "v1.0.0",
		WithCapabilities(pbc.PluginCapability_PLUGIN_CAPABILITY_LIFECYCLE_SOURCE))

	tests := []struct {
		name     string
		plugin   Plugin
		info     *PluginInfo
		wantWarn int
	}{
		{name: "inferred capabilities", plugin: newLifecycleSourceTestPlugin(lifecycleSourceMock()), wantWarn: 1},
		{name: "explicit capabilities", plugin: newLifecycleSourceTestPlugin(lifecycleSourceMock()), info: explicit},
		{name: "not a lifecycle source", plugin: NewBasePlugin("cost-only")},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var logs syncBuffer
			logger := zerolog.New(&logs)
			_, call := startLifecycleSourceServer(t, tt.plugin, false, func(c *ServeConfig) {
				c.Logger = &logger
				c.PluginInfo = tt.info
			})

			_, _ = callGetSupportLifecycles(t, call, &pbc.GetSupportLifecyclesRequest{})

			assert.Equal(t, tt.wantWarn, strings.Count(logs.String(), lifecycleSourceInferredWarning))
		})
	}
}
