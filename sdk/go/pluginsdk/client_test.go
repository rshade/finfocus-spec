package pluginsdk_test

import (
	"context"
	"net"
	"net/http"
	"testing"
	"time"

	pbc "github.com/rshade/finfocus-spec/sdk/go/proto/finfocus/v1"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/rshade/finfocus-spec/sdk/go/pluginsdk"
)

// waitForServer polls the server until it responds or times out.
func waitForServer(t *testing.T, addr string) {
	t.Helper()
	for range 50 { // 500ms total
		resp, err := http.Get("http://" + addr + "/healthz")
		if err == nil {
			_ = resp.Body.Close()
			return
		}
		time.Sleep(10 * time.Millisecond)
	}
	t.Fatal("server did not start in time")
}

const clientTestShutdownTimeout = time.Second

// startClientTestServer serves plugin over Connect with the health endpoint and returns
// a client for it. Cleanup closes the client's and the health probe's idle connections
// before stopping the server: http.Server.Shutdown waits up to 5s on a pooled dial that
// never carried a request, which made these tests fail their shutdown deadline.
func startClientTestServer(t *testing.T, plugin pluginsdk.Plugin) *pluginsdk.Client {
	t.Helper()
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	require.NoError(t, err)

	ctx, cancel := context.WithCancel(context.Background())
	errCh := make(chan error, 1)
	go func() {
		errCh <- pluginsdk.Serve(ctx, pluginsdk.ServeConfig{
			Plugin:   plugin,
			Listener: listener,
			Web: pluginsdk.WebConfig{
				Enabled:              true,
				EnableHealthEndpoint: true,
			},
		})
	}()

	addr := listener.Addr().String()
	client := pluginsdk.NewConnectClient("http://" + addr)
	t.Cleanup(func() {
		client.Close()
		http.DefaultClient.CloseIdleConnections()
		cancel()
		select {
		case <-errCh:
		case <-time.After(clientTestShutdownTimeout):
			t.Error("server did not shut down in time")
		}
	})

	waitForServer(t, addr)
	return client
}

// clientTestPlugin implements the pluginsdk.Plugin interface for client testing.
type clientTestPlugin struct {
	name string
}

func (m *clientTestPlugin) Name() string { return m.name }

func (m *clientTestPlugin) GetProjectedCost(
	_ context.Context,
	_ *pbc.GetProjectedCostRequest,
) (*pbc.GetProjectedCostResponse, error) {
	return &pbc.GetProjectedCostResponse{}, nil
}

func (m *clientTestPlugin) GetActualCost(
	_ context.Context,
	_ *pbc.GetActualCostRequest,
) (*pbc.GetActualCostResponse, error) {
	return &pbc.GetActualCostResponse{}, nil
}

func (m *clientTestPlugin) GetPricingSpec(
	_ context.Context,
	_ *pbc.GetPricingSpecRequest,
) (*pbc.GetPricingSpecResponse, error) {
	return &pbc.GetPricingSpecResponse{}, nil
}

func (m *clientTestPlugin) EstimateCost(
	_ context.Context,
	_ *pbc.EstimateCostRequest,
) (*pbc.EstimateCostResponse, error) {
	return &pbc.EstimateCostResponse{
		CostMonthly: 50.0,
		Currency:    "USD",
	}, nil
}

func TestClient_Name(t *testing.T) {
	plugin := &clientTestPlugin{name: "client-test-plugin"}
	client := startClientTestServer(t, plugin)
	ctx := t.Context()

	name, err := client.Name(ctx)
	require.NoError(t, err)
	assert.Equal(t, "client-test-plugin", name)
}

func TestClient_EstimateCost(t *testing.T) {
	plugin := &clientTestPlugin{name: "estimate-test-plugin"}
	client := startClientTestServer(t, plugin)
	ctx := t.Context()

	resp, err := client.EstimateCost(ctx, &pbc.EstimateCostRequest{
		ResourceType: "aws:ec2/instance:Instance",
	})
	require.NoError(t, err)
	assert.InDelta(t, 50.0, resp.GetCostMonthly(), 0.01)
	assert.Equal(t, "USD", resp.GetCurrency())
}

// supportsClientTestPlugin adds a SupportsProvider implementation to clientTestPlugin.
type supportsClientTestPlugin struct {
	clientTestPlugin
}

func (m *supportsClientTestPlugin) Supports(
	_ context.Context,
	req *pbc.SupportsRequest,
) (*pbc.SupportsResponse, error) {
	if req.GetResource().GetRegion() == "us-east-1" {
		return &pbc.SupportsResponse{Supported: true}, nil
	}
	return &pbc.SupportsResponse{Reason: "region not compiled in"}, nil
}

func TestClient_Supports(t *testing.T) {
	plugin := &supportsClientTestPlugin{clientTestPlugin{name: "supports-test-plugin"}}
	client := startClientTestServer(t, plugin)
	ctx := t.Context()

	// No Registry is configured, so Supports reaches the plugin's SupportsProvider.
	resp, err := client.Supports(ctx, &pbc.ResourceDescriptor{
		Provider:     "aws",
		ResourceType: "aws:ec2/instance:Instance",
		Region:       "us-east-1",
	})
	require.NoError(t, err)
	assert.True(t, resp.GetSupported())

	resp, err = client.Supports(ctx, &pbc.ResourceDescriptor{
		Provider:     "aws",
		ResourceType: "aws:ec2/instance:Instance",
		Region:       "eu-west-1",
	})
	require.NoError(t, err)
	assert.False(t, resp.GetSupported())
	assert.Equal(t, "region not compiled in", resp.GetReason())

	// SupportsResourceType sends only the resource type, as hosts do today.
	supported, err := client.SupportsResourceType(ctx, "aws:ec2/instance:Instance")
	require.NoError(t, err)
	assert.False(t, supported)
}

func TestClient_Protocol(t *testing.T) {
	t.Run("ProtocolConnect creates connect client", func(t *testing.T) {
		cfg := pluginsdk.DefaultClientConfig("http://localhost:8080")
		cfg.Protocol = pluginsdk.ProtocolConnect
		client := pluginsdk.NewClient(cfg)
		assert.NotNil(t, client)
		assert.NotNil(t, client.Inner())
	})

	t.Run("ProtocolGRPC creates gRPC client", func(t *testing.T) {
		cfg := pluginsdk.DefaultClientConfig("http://localhost:8080")
		cfg.Protocol = pluginsdk.ProtocolGRPC
		client := pluginsdk.NewClient(cfg)
		assert.NotNil(t, client)
	})

	t.Run("ProtocolGRPCWeb creates gRPC-Web client", func(t *testing.T) {
		cfg := pluginsdk.DefaultClientConfig("http://localhost:8080")
		cfg.Protocol = pluginsdk.ProtocolGRPCWeb
		client := pluginsdk.NewClient(cfg)
		assert.NotNil(t, client)
	})

	t.Run("invalid protocol defaults to Connect", func(t *testing.T) {
		cfg := pluginsdk.DefaultClientConfig("http://localhost:8080")
		cfg.Protocol = pluginsdk.Protocol(999) // Invalid protocol value
		client := pluginsdk.NewClient(cfg)
		assert.NotNil(t, client)
		// Client should be created successfully with Connect protocol as fallback
		assert.NotNil(t, client.Inner())
	})
}

func TestClientConfig_WithTimeout(t *testing.T) {
	cfg := pluginsdk.DefaultClientConfig("http://localhost:8080").WithTimeout(5 * time.Second)
	assert.Equal(t, 5*time.Second, cfg.Timeout)
	assert.Nil(t, cfg.HTTPClient) // Verify that default HTTP client is cleared so it gets rebuilt with new timeout

	client := pluginsdk.NewClient(cfg)
	assert.NotNil(t, client)
}

func TestDefaultClientConfig(t *testing.T) {
	cfg := pluginsdk.DefaultClientConfig("http://example.com")

	assert.Equal(t, "http://example.com", cfg.BaseURL)
	assert.Equal(t, pluginsdk.ProtocolConnect, cfg.Protocol)
	assert.NotNil(t, cfg.HTTPClient)
}

func TestHighThroughputClientConfig(t *testing.T) {
	cfg := pluginsdk.HighThroughputClientConfig("http://example.com")

	assert.Equal(t, "http://example.com", cfg.BaseURL)
	assert.Equal(t, pluginsdk.ProtocolConnect, cfg.Protocol)
	assert.NotNil(t, cfg.HTTPClient)
	// Verify transport is configured (should have custom transport, not nil)
	assert.NotNil(t, cfg.HTTPClient.Transport)
}

func TestNewConnectClient(t *testing.T) {
	client := pluginsdk.NewConnectClient("http://localhost:8080")
	assert.NotNil(t, client)
}

func TestNewGRPCClient(t *testing.T) {
	client := pluginsdk.NewGRPCClient("http://localhost:8080")
	assert.NotNil(t, client)
}

func TestNewGRPCWebClient(t *testing.T) {
	client := pluginsdk.NewGRPCWebClient("http://localhost:8080")
	assert.NotNil(t, client)
}

func TestClient_Supports_NilResource(t *testing.T) {
	client := pluginsdk.NewConnectClient("http://localhost:8080")

	// Calling Supports with nil resource should return an error
	_, err := client.Supports(context.Background(), nil)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "resource descriptor cannot be nil")
}

func TestClient_Supports_EmptyResourceType(t *testing.T) {
	client := pluginsdk.NewConnectClient("http://localhost:8080")

	// Calling Supports with empty resource type should return an error
	_, err := client.Supports(context.Background(), &pbc.ResourceDescriptor{
		ResourceType: "",
		Provider:     "aws",
	})
	require.Error(t, err)
	assert.Contains(t, err.Error(), "resource type is required")
}
