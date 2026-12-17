// Package pluginsdk provides a development SDK for FinFocus plugins.
package pluginsdk

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"time"

	connect "connectrpc.com/connect/v2"
	"connectrpc.com/connect/v2/connecthttp"

	pbc "github.com/rshade/finfocus-spec/sdk/go/proto/finfocus/v1"
	"github.com/rshade/finfocus-spec/sdk/go/proto/finfocus/v1/pbcconnect"
)

// Protocol specifies the RPC protocol to use for client connections.
type Protocol int

const (
	// ProtocolConnect uses the Connect protocol (default).
	// This provides the best browser compatibility with simple JSON over HTTP.
	ProtocolConnect Protocol = iota

	// ProtocolGRPC uses the gRPC protocol.
	// Requires HTTP/2 and is ideal for server-to-server communication.
	ProtocolGRPC

	// ProtocolGRPCWeb uses the gRPC-Web protocol.
	// Provides gRPC compatibility for browser clients.
	ProtocolGRPCWeb
)

// allProtocols is the exhaustive list of valid Protocol values.
// Used for zero-allocation validation following the registry package pattern.
//
//nolint:gochecknoglobals // Intentional optimization for zero-allocation validation
var allProtocols = []Protocol{ProtocolConnect, ProtocolGRPC, ProtocolGRPCWeb}

// AllProtocols returns all valid Protocol values.
func AllProtocols() []Protocol {
	return allProtocols
}

// IsValidProtocol returns true if the protocol is a known valid value.
func IsValidProtocol(p Protocol) bool {
	for _, valid := range allProtocols {
		if p == valid {
			return true
		}
	}
	return false
}

// String returns the string representation of the Protocol.
func (p Protocol) String() string {
	switch p {
	case ProtocolConnect:
		return "Connect"
	case ProtocolGRPC:
		return "gRPC"
	case ProtocolGRPCWeb:
		return "gRPC-Web"
	default:
		return "Unknown"
	}
}

// DefaultClientTimeout is the default HTTP client timeout for plugin requests.
const DefaultClientTimeout = 30 * time.Second

// defaultTransportOptionCount is the number of options NewClient adds before the caller's: the read limit and the protocol.
const defaultTransportOptionCount = 2

// Default connection pool settings for high-throughput scenarios.
const (
	// DefaultMaxIdleConns is the max idle connections across all hosts.
	DefaultMaxIdleConns = 100
	// DefaultMaxIdleConnsPerHost is the max idle connections per host.
	DefaultMaxIdleConnsPerHost = 10
	// DefaultIdleConnTimeout is how long idle connections are kept in the pool.
	DefaultIdleConnTimeout = 90 * time.Second
)

// ClientConfig configures a FinFocus client.
type ClientConfig struct {
	// BaseURL is the server's base URL (e.g., "http://localhost:8080").
	BaseURL string

	// Protocol specifies the RPC protocol to use.
	// Defaults to ProtocolConnect.
	Protocol Protocol

	// HTTPClient is the HTTP client to use for requests.
	// If nil, a default client is created using cfg.Timeout (or DefaultClientTimeout when Timeout is 0).
	HTTPClient *http.Client

	// Timeout is the per-client default timeout for RPC calls.
	// This field is only applied if cfg.HTTPClient is nil (i.e., when NewClient creates the HTTP client).
	// If a custom cfg.HTTPClient is provided, the caller must set HTTPClient.Timeout directly.
	// A value of 0 (default) means use the DefaultClientTimeout (30 seconds).
	// Context deadlines (if set) take precedence over this per-client timeout.
	Timeout time.Duration

	// ConnectOptions allows passing additional connecthttp.Option values to the HTTP transport.
	ConnectOptions []connecthttp.Option
}

// DefaultClientConfig returns a ClientConfig with sensible defaults.
func DefaultClientConfig(baseURL string) ClientConfig {
	return ClientConfig{
		BaseURL:  baseURL,
		Protocol: ProtocolConnect,
		HTTPClient: &http.Client{
			Timeout: DefaultClientTimeout,
		},
	}
}

// WithTimeout returns a copy of the configuration with the specified timeout.
// This allows for fluent configuration chaining:
//
//	cfg := pluginsdk.DefaultClientConfig(url).WithTimeout(5 * time.Minute)
func (c ClientConfig) WithTimeout(timeout time.Duration) ClientConfig {
	c.Timeout = timeout
	// If we have a default HTTP client, update its timeout too
	// (but only if we own it/it was created by DefaultClientConfig)
	if c.HTTPClient != nil && c.HTTPClient.Transport == nil {
		// Determine if this is likely a default client we can modify safely
		// or if we should just clear it to let NewClient create a new one.
		// Safest is to clear HTTPClient if it was just the default one,
		// forcing NewClient to rebuild it with the new timeout.
		c.HTTPClient = nil
	}
	return c
}

// HighThroughputClientConfig returns a ClientConfig optimized for high-throughput scenarios.// It configures connection pooling for better performance when making many requests.
func HighThroughputClientConfig(baseURL string) ClientConfig {
	transport := &http.Transport{
		MaxIdleConns:        DefaultMaxIdleConns,
		MaxIdleConnsPerHost: DefaultMaxIdleConnsPerHost,
		IdleConnTimeout:     DefaultIdleConnTimeout,
	}

	return ClientConfig{
		BaseURL:  baseURL,
		Protocol: ProtocolConnect,
		HTTPClient: &http.Client{
			Timeout:   DefaultClientTimeout,
			Transport: transport,
		},
	}
}

// errNilClientRequest is the shared rejection for a nil RPC request.
// A nil request is not sent, so callers can tell it from a transport failure.
var errNilClientRequest = errors.New("request cannot be nil")

// Client provides a simplified interface for communicating with FinFocus plugins.
// It wraps generated connect clients for every plugin-served service.
// CostSourceService methods are on Client. The other nine services are typed
// clients from the accessor methods, and they share this client's transport.
//
// Clients should be reused for multiple calls rather than creating a new client
// for each request. When done, call Close() to release connection pool resources.
type Client struct {
	inner      pbcconnect.CostSourceServiceClient
	rpc        *connect.Client
	httpClient *http.Client
	ownsClient bool // true if we created the http.Client and should close it
}

// clientCallContext returns a context whose client CallInfo carries the credential headers for one RPC.
// When ctx holds a validated credential set, it builds a new CallInfo for this call, copies the request
// headers of the CallInfo the caller attached (without any credential headers), and applies the credentials
// from ctx. The caller's CallInfo is never changed, so credentials cannot leak into another call that
// reuses it. A context trace ID overrides the caller header for this call only.
func clientCallContext(ctx context.Context) context.Context {
	creds, err := ExtractCredentials(ctx)
	traceID := TraceIDFromContext(ctx)
	hasCredentials := err == nil && creds.Len() > 0
	if !hasCredentials && traceID == "" {
		return ctx
	}
	callCtx, info := connect.NewClientContext(ctx)
	if caller, ok := connect.CallInfoForClientContext(ctx); ok {
		for name, values := range caller.RequestHeader().All() {
			if !hasCredentials || !strings.HasPrefix(strings.ToLower(name), strings.ToLower(credentialHTTPPrefix)) {
				info.RequestHeader().SetValues(name, values)
			}
		}
	}
	if traceID != "" {
		info.RequestHeader().Set(TraceIDMetadataKey, traceID)
	}
	applyCredentialHTTPHeaders(callCtx, info.RequestHeader())
	return callCtx
}

// wrapRPCError wraps an RPC error with context about the operation.
// It distinguishes context cancellation/timeout from other errors for better debugging.
// When the context error is available, it is included using errors.Join to preserve
// both the context error type (DeadlineExceeded vs Canceled) and the original error.
//
// The returned error also reports the gRPC status of a failed call through GRPCStatus, so a plugin
// that returns it from a gRPC handler keeps the child's code instead of becoming codes.Unknown.
func wrapRPCError(ctx context.Context, operation string, err error) error {
	if ctxErr := ctx.Err(); ctxErr != nil {
		return withGRPCStatus(errors.Join(
			fmt.Errorf("%s RPC cancelled or timed out", operation),
			ctxErr,
			err,
		))
	}
	return withGRPCStatus(fmt.Errorf("%s RPC failed: %w", operation, err))
}

// finishCall wraps a unary RPC failure and passes a successful response through.
func finishCall[T any](ctx context.Context, operation string, resp *T, err error) (*T, error) {
	if err != nil {
		return nil, wrapRPCError(ctx, operation, err)
	}
	return resp, nil
}

// NewClient creates a new FinFocus client with the given configuration.
// If an invalid protocol is specified, it defaults to ProtocolConnect for backward compatibility.
//
// HTTP Client Ownership:
//   - If HTTPClient is nil, an internal HTTP client is created and owned by this Client.
//     Call Close() when done to release connection pool resources.
//   - If HTTPClient is provided, the caller retains ownership. Close() is a no-op;
//     the caller is responsible for closing the HTTP client.
//
// NewClient creates a Client configured according to cfg and is safe for concurrent use.
//
// If cfg.Protocol is not a known Protocol value it defaults to ProtocolConnect.
// If cfg.HTTPClient is nil, NewClient constructs an http.Client using cfg.Timeout (or
// DefaultClientTimeout when Timeout is 0); in that case the returned Client is considered
// to own the HTTP client and will close idle connections when Close is called. If a
// user-provided HTTPClient is supplied, ownership remains with the caller and Close is a no-op.
// The returned Client is configured to use the requested RPC protocol (Connect, gRPC, or
// gRPC-Web) and includes any provided ConnectOptions.
//
// NewClient returns a pointer to the constructed Client.
func NewClient(cfg ClientConfig) *Client {
	// Validate protocol - default to Connect for invalid values
	if !IsValidProtocol(cfg.Protocol) {
		cfg.Protocol = ProtocolConnect
	}

	httpClient := cfg.HTTPClient
	ownsClient := false
	if httpClient == nil {
		timeout := cfg.Timeout
		if timeout == 0 {
			timeout = DefaultClientTimeout
		}
		httpClient = &http.Client{Timeout: timeout}
		ownsClient = true
	}

	transportOpts := make([]connecthttp.Option, 0, len(cfg.ConnectOptions)+defaultTransportOptionCount)
	// connect-go v2 caps a response message at 4 MiB; v1 did not. Callers can still override it.
	transportOpts = append(transportOpts, connecthttp.WithReadMaxBytes(0))
	switch cfg.Protocol {
	case ProtocolConnect:
	case ProtocolGRPC:
		transportOpts = append(transportOpts, connecthttp.WithGRPC())
	case ProtocolGRPCWeb:
		transportOpts = append(transportOpts, connecthttp.WithGRPCWeb())
	}
	transportOpts = append(transportOpts, cfg.ConnectOptions...)
	transport := connecthttp.NewTransport(httpClient, cfg.BaseURL, transportOpts...)
	rpcClient := connect.NewClient(transport)

	return &Client{
		inner:      pbcconnect.NewCostSourceServiceClient(rpcClient),
		rpc:        rpcClient,
		httpClient: httpClient,
		ownsClient: ownsClient,
	}
}

// NewConnectClient creates a client using the Connect protocol (JSON over HTTP).
// This is the recommended protocol for browser clients.
//
// The SDK owns the created HTTP client. Call Close() when done to release
// connection pool resources.
func NewConnectClient(baseURL string) *Client {
	cfg := DefaultClientConfig(baseURL)
	cfg.Protocol = ProtocolConnect
	client := NewClient(cfg)
	// Clients created via convenience constructors are SDK-owned:
	// Close() should release connection pool resources.
	client.ownsClient = true
	return client
}

// NewGRPCClient creates a client using the gRPC protocol.
// Requires HTTP/2 support on both client and server.
//
// The SDK owns the created HTTP client. Call Close() when done to release
// connection pool resources.
func NewGRPCClient(baseURL string) *Client {
	cfg := DefaultClientConfig(baseURL)
	cfg.Protocol = ProtocolGRPC
	client := NewClient(cfg)
	// Clients created via convenience constructors are SDK-owned:
	// Close() should release connection pool resources.
	client.ownsClient = true
	return client
}

// NewGRPCWebClient creates a client using the gRPC-Web protocol.
// Useful for browser clients that need gRPC compatibility.
//
// The SDK owns the created HTTP client. Call Close() when done to release
// connection pool resources.
func NewGRPCWebClient(baseURL string) *Client {
	cfg := DefaultClientConfig(baseURL)
	cfg.Protocol = ProtocolGRPCWeb
	client := NewClient(cfg)
	// Clients created via convenience constructors are SDK-owned:
	// Close() should release connection pool resources.
	client.ownsClient = true
	return client
}

// Name returns the display name of the cost source plugin.
func (c *Client) Name(ctx context.Context) (string, error) {
	resp, err := c.inner.Name(clientCallContext(ctx), &pbc.NameRequest{})
	if err != nil {
		return "", wrapRPCError(ctx, "Name", err)
	}
	return resp.GetName(), nil
}

// Supports checks if the cost source supports pricing for a given resource.
// It asks about any capability (PLUGIN_CAPABILITY_UNSPECIFIED); use SupportsFor
// to ask about the one capability the host is about to call.
func (c *Client) Supports(ctx context.Context, resource *pbc.ResourceDescriptor) (*pbc.SupportsResponse, error) {
	return c.SupportsFor(ctx, resource, pbc.PluginCapability_PLUGIN_CAPABILITY_UNSPECIFIED)
}

// SupportsFor checks if the cost source supports a resource for one capability,
// such as PLUGIN_CAPABILITY_PROJECTED_COSTS. It applies the same input checks as
// Supports and sends capability unchanged. A plugin built before the field existed
// ignores it and answers for any capability.
func (c *Client) SupportsFor(
	ctx context.Context,
	resource *pbc.ResourceDescriptor,
	capability pbc.PluginCapability,
) (*pbc.SupportsResponse, error) {
	if resource == nil {
		return nil, errors.New("resource descriptor cannot be nil")
	}
	if resource.GetResourceType() == "" {
		return nil, errors.New("resource type is required")
	}
	resp, err := c.inner.Supports(clientCallContext(ctx), &pbc.SupportsRequest{
		Resource:   resource,
		Capability: capability,
	})
	if err != nil {
		return nil, wrapRPCError(ctx, "Supports", err)
	}
	return resp, nil
}

// SupportsResourceType is a convenience method to check support by resource type string.
func (c *Client) SupportsResourceType(ctx context.Context, resourceType string) (bool, error) {
	resp, err := c.Supports(ctx, &pbc.ResourceDescriptor{
		ResourceType: resourceType,
	})
	if err != nil {
		return false, err
	}
	return resp.GetSupported(), nil
}

// EstimateCost returns an estimated monthly cost for a resource.
func (c *Client) EstimateCost(ctx context.Context, req *pbc.EstimateCostRequest) (*pbc.EstimateCostResponse, error) {
	if req == nil {
		return nil, errors.New("request cannot be nil")
	}
	resp, err := c.inner.EstimateCost(clientCallContext(ctx), req)
	if err != nil {
		return nil, wrapRPCError(ctx, "EstimateCost", err)
	}
	return resp, nil
}

// BatchCost queries cost data for multiple resources in a single request.
func (c *Client) BatchCost(ctx context.Context, req *pbc.BatchCostRequest) (*pbc.BatchCostResponse, error) {
	if req == nil {
		return nil, errors.New("request cannot be nil")
	}

	resp, err := c.inner.BatchCost(clientCallContext(ctx), req)
	if err != nil {
		return nil, wrapRPCError(ctx, "BatchCost", err)
	}
	return resp, nil
}

// GetActualCost retrieves historical cost data for a specific resource.
func (c *Client) GetActualCost(ctx context.Context, req *pbc.GetActualCostRequest) (*pbc.GetActualCostResponse, error) {
	if req == nil {
		return nil, errors.New("request cannot be nil")
	}
	resp, err := c.inner.GetActualCost(clientCallContext(ctx), req)
	if err != nil {
		return nil, wrapRPCError(ctx, "GetActualCost", err)
	}
	return resp, nil
}

// GetProjectedCost calculates projected cost information for a resource.
func (c *Client) GetProjectedCost(
	ctx context.Context,
	req *pbc.GetProjectedCostRequest,
) (*pbc.GetProjectedCostResponse, error) {
	if req == nil {
		return nil, errors.New("request cannot be nil")
	}
	resp, err := c.inner.GetProjectedCost(clientCallContext(ctx), req)
	if err != nil {
		return nil, wrapRPCError(ctx, "GetProjectedCost", err)
	}
	return resp, nil
}

// GetPricingSpec returns detailed pricing specification for a resource type.
func (c *Client) GetPricingSpec(
	ctx context.Context,
	req *pbc.GetPricingSpecRequest,
) (*pbc.GetPricingSpecResponse, error) {
	if req == nil {
		return nil, errors.New("request cannot be nil")
	}
	resp, err := c.inner.GetPricingSpec(clientCallContext(ctx), req)
	if err != nil {
		return nil, wrapRPCError(ctx, "GetPricingSpec", err)
	}
	return resp, nil
}

// GetRecommendations retrieves cost optimization recommendations.
func (c *Client) GetRecommendations(
	ctx context.Context,
	req *pbc.GetRecommendationsRequest,
) (*pbc.GetRecommendationsResponse, error) {
	if req == nil {
		return nil, errors.New("request cannot be nil")
	}
	resp, err := c.inner.GetRecommendations(clientCallContext(ctx), req)
	if err != nil {
		return nil, wrapRPCError(ctx, "GetRecommendations", err)
	}
	return resp, nil
}

// DismissRecommendation marks a recommendation as dismissed/ignored.
func (c *Client) DismissRecommendation(
	ctx context.Context,
	req *pbc.DismissRecommendationRequest,
) (*pbc.DismissRecommendationResponse, error) {
	if req == nil {
		return nil, errors.New("request cannot be nil")
	}
	resp, err := c.inner.DismissRecommendation(clientCallContext(ctx), req)
	if err != nil {
		return nil, wrapRPCError(ctx, "DismissRecommendation", err)
	}
	return resp, nil
}

// GetRecommendationHistory retrieves plugin-maintained recommendation lifecycle events.
func (c *Client) GetRecommendationHistory(
	ctx context.Context,
	req *pbc.GetRecommendationHistoryRequest,
) (*pbc.GetRecommendationHistoryResponse, error) {
	if req == nil {
		return nil, errors.New("request cannot be nil")
	}
	resp, err := c.inner.GetRecommendationHistory(clientCallContext(ctx), req)
	if err != nil {
		return nil, wrapRPCError(ctx, "GetRecommendationHistory", err)
	}
	return resp, nil
}

// GetBudgets returns budget information from the cost management service.
func (c *Client) GetBudgets(ctx context.Context, req *pbc.GetBudgetsRequest) (*pbc.GetBudgetsResponse, error) {
	if req == nil {
		return nil, errors.New("request cannot be nil")
	}
	resp, err := c.inner.GetBudgets(clientCallContext(ctx), req)
	if err != nil {
		return nil, wrapRPCError(ctx, "GetBudgets", err)
	}
	return resp, nil
}

// GetPluginInfo returns the plugin metadata reported by GetPluginInfo.
func (c *Client) GetPluginInfo(
	ctx context.Context, req *pbc.GetPluginInfoRequest,
) (*pbc.GetPluginInfoResponse, error) {
	if req == nil {
		return nil, errNilClientRequest
	}
	resp, err := c.inner.GetPluginInfo(clientCallContext(ctx), req)
	return finishCall(ctx, "GetPluginInfo", resp, err)
}

// DryRun returns field-mapping capabilities for a resource without retrieving cost data.
func (c *Client) DryRun(ctx context.Context, req *pbc.DryRunRequest) (*pbc.DryRunResponse, error) {
	if req == nil {
		return nil, errNilClientRequest
	}
	resp, err := c.inner.DryRun(clientCallContext(ctx), req)
	return finishCall(ctx, "DryRun", resp, err)
}

// ResolveResourceTypes translates caller source types into the plugin's resource type mappings.
func (c *Client) ResolveResourceTypes(
	ctx context.Context, req *pbc.ResolveResourceTypesRequest,
) (*pbc.ResolveResourceTypesResponse, error) {
	if req == nil {
		return nil, errNilClientRequest
	}
	resp, err := c.inner.ResolveResourceTypes(clientCallContext(ctx), req)
	return finishCall(ctx, "ResolveResourceTypes", resp, err)
}

// GetCarbonEmissions returns one page of provider-reported historical emissions.
func (c *Client) GetCarbonEmissions(
	ctx context.Context, req *pbc.GetCarbonEmissionsRequest,
) (*pbc.GetCarbonEmissionsResponse, error) {
	if req == nil {
		return nil, errNilClientRequest
	}
	resp, err := c.inner.GetCarbonEmissions(clientCallContext(ctx), req)
	return finishCall(ctx, "GetCarbonEmissions", resp, err)
}

// Inner returns the underlying connect client for advanced use cases.
func (c *Client) Inner() pbcconnect.CostSourceServiceClient {
	return c.inner
}

// Close releases resources associated with the client.
// It closes idle connections in the underlying HTTP transport pool.
// Active connections are not forcibly closed - they will be cleaned up
// after the current requests complete. For immediate cleanup, cancel
// the request contexts before calling Close().
//
// This is a no-op if the client was created with a user-provided HTTPClient
// (in that case, the caller is responsible for closing it).
//
// Close is safe to call multiple times.
func (c *Client) Close() {
	if !c.ownsClient || c.httpClient == nil {
		return
	}
	c.httpClient.CloseIdleConnections()
}
