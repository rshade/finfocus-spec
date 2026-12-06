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
	"net"
	"net/http"
	"testing"
	"time"

	"connectrpc.com/connect"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/credentials/insecure"
	healthpb "google.golang.org/grpc/health/grpc_health_v1"

	pbc "github.com/rshade/finfocus-spec/sdk/go/proto/finfocus/v1"
	"github.com/rshade/finfocus-spec/sdk/go/proto/finfocus/v1/pbcconnect"
	plugintesting "github.com/rshade/finfocus-spec/sdk/go/testing"
)

// licenseEntitlementTestPlugin is a cost-only plugin that also serves
// LicenseEntitlementSourceService by delegating to inner.
type licenseEntitlementTestPlugin struct {
	*BasePlugin

	inner LicenseEntitlementProvider
}

func (p *licenseEntitlementTestPlugin) GetLicenseEntitlements(
	ctx context.Context, req *pbc.GetLicenseEntitlementsRequest,
) (*pbc.GetLicenseEntitlementsResponse, error) {
	return p.inner.GetLicenseEntitlements(ctx, req)
}

func newLicenseEntitlementTestPlugin(inner LicenseEntitlementProvider) *licenseEntitlementTestPlugin {
	return &licenseEntitlementTestPlugin{BasePlugin: NewBasePlugin("license-entitlement-test"), inner: inner}
}

func licenseEntitlementMock(t *testing.T) *plugintesting.MockLicenseEntitlementSource {
	t.Helper()
	src, err := plugintesting.NewMockLicenseEntitlementSource([]*pbc.LicenseEntitlement{
		{Publisher: "acme", Product: "db", Edition: "enterprise", Metric: pbc.LicenseMetric_LICENSE_METRIC_CORE,
			Owned: 16, Consumed: licenseFloat(12), Available: licenseFloat(4)},
		{Publisher: "acme", Product: "db", Edition: "standard", Metric: pbc.LicenseMetric_LICENSE_METRIC_USER,
			Owned: 50},
		{Publisher: "acme", Product: "web", Metric: pbc.LicenseMetric_LICENSE_METRIC_DEVICE, Owned: 3},
	})
	require.NoError(t, err)
	return src
}

func licenseFloat(v float64) *float64 { return &v }

// startLicenseEntitlementServer serves plugin through Serve on an injected loopback
// listener and returns its address and a GetLicenseEntitlements call for the
// selected transport.
func startLicenseEntitlementServer(
	t *testing.T, plugin Plugin, web bool, opts ...func(*ServeConfig),
) (string, func(context.Context, *pbc.GetLicenseEntitlementsRequest) (*pbc.GetLicenseEntitlementsResponse, error)) {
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
		client := pbcconnect.NewLicenseEntitlementSourceServiceClient(http.DefaultClient, "http://"+addr)
		return addr, func(ctx context.Context, req *pbc.GetLicenseEntitlementsRequest) (
			*pbc.GetLicenseEntitlementsResponse, error,
		) {
			resp, callErr := client.GetLicenseEntitlements(ctx, connect.NewRequest(req))
			if callErr != nil {
				return nil, callErr
			}
			return resp.Msg, nil
		}
	}

	conn, err := grpc.NewClient(addr, grpc.WithTransportCredentials(insecure.NewCredentials()))
	require.NoError(t, err)
	t.Cleanup(func() { _ = conn.Close() })
	client := pbc.NewLicenseEntitlementSourceServiceClient(conn)
	return addr, func(ctx context.Context, req *pbc.GetLicenseEntitlementsRequest) (
		*pbc.GetLicenseEntitlementsResponse, error,
	) {
		return client.GetLicenseEntitlements(ctx, req)
	}
}

func TestLicenseEntitlementWithoutFilters(t *testing.T) {
	for _, tr := range usageTransports {
		t.Run(tr.name, func(t *testing.T) {
			_, call := startLicenseEntitlementServer(
				t,
				newLicenseEntitlementTestPlugin(licenseEntitlementMock(t)),
				tr.web,
			)
			ctx, cancel := context.WithTimeout(context.Background(), usageCallTimeout)
			defer cancel()

			req := &pbc.GetLicenseEntitlementsRequest{PageSize: 2}
			resp, err := call(ctx, req)
			require.NoError(t, err)
			require.NoError(t, ValidateGetLicenseEntitlementsResponse(req, resp))
			assert.Len(t, resp.GetEntitlements(), 2)
			assert.Equal(t, int32(3), resp.GetTotalCount())
			assert.NotEmpty(t, resp.GetNextPageToken())

			filtered, err := call(ctx, &pbc.GetLicenseEntitlementsRequest{Product: "web"})
			require.NoError(t, err)
			assert.Len(t, filtered.GetEntitlements(), 1)
			assert.Equal(t, int32(1), filtered.GetTotalCount())
		})
	}
}

func TestLicenseEntitlementInvalidRequestParity(t *testing.T) {
	for _, tr := range usageTransports {
		t.Run(tr.name, func(t *testing.T) {
			_, call := startLicenseEntitlementServer(
				t,
				newLicenseEntitlementTestPlugin(licenseEntitlementMock(t)),
				tr.web,
			)
			ctx, cancel := context.WithTimeout(context.Background(), usageCallTimeout)
			defer cancel()

			_, err := call(ctx, &pbc.GetLicenseEntitlementsRequest{PageSize: -1})
			code, _ := wireCode(t, err, tr.web)
			assert.Equal(t, codes.InvalidArgument, code)
		})
	}
}

func TestLicenseEntitlementNotRegistered(t *testing.T) {
	for _, tr := range usageTransports {
		t.Run(tr.name, func(t *testing.T) {
			addr, call := startLicenseEntitlementServer(t, NewBasePlugin("cost-only"), tr.web)
			ctx, cancel := context.WithTimeout(context.Background(), usageCallTimeout)
			defer cancel()

			_, err := call(ctx, &pbc.GetLicenseEntitlementsRequest{})
			code, _ := wireCode(t, err, tr.web)
			assert.Equal(t, codes.Unimplemented, code)

			if tr.web {
				_, healthErr := checkLicenseEntitlementHealth(t, addr)
				assert.Equal(t, connect.CodeNotFound, connect.CodeOf(healthErr))
			}
		})
	}
}

func checkLicenseEntitlementHealth(t *testing.T, addr string) (*healthpb.HealthCheckResponse, error) {
	t.Helper()
	client := connect.NewClient[healthpb.HealthCheckRequest, healthpb.HealthCheckResponse](
		http.DefaultClient, "http://"+addr+"/grpc.health.v1.Health/Check")
	ctx, cancel := context.WithTimeout(context.Background(), usageCallTimeout)
	defer cancel()
	resp, err := client.CallUnary(ctx, connect.NewRequest(&healthpb.HealthCheckRequest{
		Service: pbcconnect.LicenseEntitlementSourceServiceName,
	}))
	if err != nil {
		return nil, err
	}
	return resp.Msg, nil
}

func TestLicenseEntitlementHealth(t *testing.T) {
	addr, _ := startLicenseEntitlementServer(t, newLicenseEntitlementTestPlugin(licenseEntitlementMock(t)), true)

	resp, err := checkLicenseEntitlementHealth(t, addr)
	require.NoError(t, err)
	assert.Equal(t, healthpb.HealthCheckResponse_SERVING, resp.GetStatus())
}

func TestLicenseEntitlementCapabilityInference(t *testing.T) {
	plugin := newLicenseEntitlementTestPlugin(licenseEntitlementMock(t))
	assert.Contains(t, inferCapabilities(plugin), pbc.PluginCapability_PLUGIN_CAPABILITY_LICENSE_ENTITLEMENTS)
	assert.NotContains(t, inferCapabilities(NewBasePlugin("cost-only")),
		pbc.PluginCapability_PLUGIN_CAPABILITY_LICENSE_ENTITLEMENTS)
}

func TestLicenseEntitlementPagesThroughWalk(t *testing.T) {
	_, call := startLicenseEntitlementServer(t, newLicenseEntitlementTestPlugin(licenseEntitlementMock(t)), false)
	ctx, cancel := context.WithTimeout(context.Background(), usageCallTimeout)
	defer cancel()

	seen := 0
	token := ""
	for range 5 {
		req := &pbc.GetLicenseEntitlementsRequest{PageSize: 1, PageToken: token}
		resp, err := call(ctx, req)
		require.NoError(t, err, "page with token %q", token)
		seen += len(resp.GetEntitlements())
		if resp.GetNextPageToken() == "" {
			break
		}
		token = resp.GetNextPageToken()
	}
	assert.Equal(t, 3, seen)
}
