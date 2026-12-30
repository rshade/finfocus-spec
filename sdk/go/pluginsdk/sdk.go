// Package pluginsdk provides a development SDK for FinFocus plugins.
package pluginsdk

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"net"
	"net/http"
	"os"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"

	connect "connectrpc.com/connect/v2"
	"connectrpc.com/connect/v2/connecthttp"
	grpchealth "connectrpc.com/grpchealth/v2"
	"github.com/rs/zerolog"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/encoding"
	"google.golang.org/grpc/reflection"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/proto"

	pbc "github.com/rshade/finfocus-spec/sdk/go/proto/finfocus/v1"
	"github.com/rshade/finfocus-spec/sdk/go/proto/finfocus/v1/pbcconnect"
)

const (
	maxPayloadSize = 1 << 20 // 1MB
)

// portFlag is the --port command-line flag for specifying the gRPC server port.
// This is registered at package initialization time.
//
//nolint:gochecknoglobals // Package-level flag required for command-line parsing
var portFlag = flag.Int("port", 0, "TCP port for gRPC server (overrides FINFOCUS_PLUGIN_PORT)")

// ParsePortFlag returns the value of the --port command-line flag.
// Returns 0 if the flag was not specified or if flag.Parse() has not been called.
//
// IMPORTANT: The caller must call flag.Parse() before calling this function.
//
// New plugin binaries should call Run() instead of flag.Parse + ParsePortFlag +
// Serve. Run parses --port itself on the handshake path and does not require
// this helper. ParsePortFlag remains for existing plugins that still manage
// their own main() lifecycle.
//
// Example usage in plugin main() (legacy):
//
//	func main() {
//	    flag.Parse()  // Must be called first
//	    port := pluginsdk.ParsePortFlag()
//	    ctx := context.Background()
//	    if err := pluginsdk.Serve(ctx, pluginsdk.ServeConfig{
//	        Plugin: &MyPlugin{},
//	        Port:   port,
//	    }); err != nil {
//	        log.Fatal(err)
//	    }
//	}
func ParsePortFlag() int {
	if portFlag == nil {
		return 0
	}
	return *portFlag
}

// DefaultSupportsNotImplementedReason is the standardized message returned when
// a plugin does not implement the SupportsProvider interface.
const DefaultSupportsNotImplementedReason = "Supports capability not implemented by this plugin"

// DefaultReadHeaderTimeout is the timeout for reading HTTP headers.
// This prevents Slowloris-style attacks on the HTTP server.
const DefaultReadHeaderTimeout = 10 * time.Second

// DefaultReadTimeout is the timeout for reading the entire request including body.
// This prevents slow-read attacks where clients send data very slowly.
const DefaultReadTimeout = 60 * time.Second

// DefaultWriteTimeout is the timeout for writing the response.
// This prevents slow-write attacks and ensures resources are released.
const DefaultWriteTimeout = 30 * time.Second

// DefaultIdleTimeout is the maximum time to wait for the next request on a keep-alive connection.
// This prevents resource exhaustion from long-lived idle connections.
const DefaultIdleTimeout = 120 * time.Second

// DefaultShutdownTimeout is the timeout for graceful server shutdown.
// This prevents the server from blocking indefinitely during shutdown.
const DefaultShutdownTimeout = 30 * time.Second

// DefaultMaxHeaderBytes is the maximum size of request headers.
// This prevents header bomb attacks where clients send extremely large headers
// to exhaust server memory. Set to 1MB which is generous for normal use.
const DefaultMaxHeaderBytes = 1 << 20 // 1 MB

// ServerTimeouts configures HTTP server timeouts for the plugin server.
// All timeouts are optional - if not specified, sensible defaults are used.
// Consider increasing WriteTimeout for plugins with long-running operations
// like GetActualCost with large time ranges.
type ServerTimeouts struct {
	// ReadHeaderTimeout is the timeout for reading HTTP headers (default: 10s).
	// Prevents Slowloris-style attacks.
	ReadHeaderTimeout time.Duration

	// ReadTimeout is the timeout for reading the entire request (default: 60s).
	// Prevents slow-read attacks where clients send data very slowly.
	ReadTimeout time.Duration

	// WriteTimeout is the timeout for writing the response (default: 30s).
	// Consider increasing for long-running operations.
	WriteTimeout time.Duration

	// IdleTimeout is the max time for the next request on keep-alive (default: 120s).
	// Prevents resource exhaustion from long-lived idle connections.
	IdleTimeout time.Duration

	// ShutdownTimeout is the timeout for graceful server shutdown (default: 30s).
	ShutdownTimeout time.Duration
}

// DefaultServerTimeouts returns the default server timeout configuration.
func DefaultServerTimeouts() ServerTimeouts {
	return ServerTimeouts{
		ReadHeaderTimeout: DefaultReadHeaderTimeout,
		ReadTimeout:       DefaultReadTimeout,
		WriteTimeout:      DefaultWriteTimeout,
		IdleTimeout:       DefaultIdleTimeout,
		ShutdownTimeout:   DefaultShutdownTimeout,
	}
}

// applyDefaults fills in any zero values with defaults.
func (t ServerTimeouts) applyDefaults() ServerTimeouts {
	if t.ReadHeaderTimeout == 0 {
		t.ReadHeaderTimeout = DefaultReadHeaderTimeout
	}
	if t.ReadTimeout == 0 {
		t.ReadTimeout = DefaultReadTimeout
	}
	if t.WriteTimeout == 0 {
		t.WriteTimeout = DefaultWriteTimeout
	}
	if t.IdleTimeout == 0 {
		t.IdleTimeout = DefaultIdleTimeout
	}
	if t.ShutdownTimeout == 0 {
		t.ShutdownTimeout = DefaultShutdownTimeout
	}
	return t
}

// Plugin represents a FinFocus plugin implementation.
type Plugin interface {
	// Name returns the plugin name identifier.
	Name() string
	// GetProjectedCost calculates projected cost for a resource.
	GetProjectedCost(ctx context.Context, req *pbc.GetProjectedCostRequest) (*pbc.GetProjectedCostResponse, error)
	// GetActualCost retrieves actual cost for a resource.
	GetActualCost(ctx context.Context, req *pbc.GetActualCostRequest) (*pbc.GetActualCostResponse, error)
	// GetPricingSpec returns detailed pricing specification for a resource type.
	GetPricingSpec(ctx context.Context, req *pbc.GetPricingSpecRequest) (*pbc.GetPricingSpecResponse, error)
	// EstimateCost returns an estimated monthly cost for a resource based on its type and configuration attributes.
	EstimateCost(ctx context.Context, req *pbc.EstimateCostRequest) (*pbc.EstimateCostResponse, error)
}

// SupportsProvider is an optional interface that plugins can implement to indicate
// whether they support pricing for specific resource types. Plugins that do not
// implement this interface will receive a default "not supported" response.
type SupportsProvider interface {
	// Supports checks if the plugin supports pricing for the given resource.
	Supports(ctx context.Context, req *pbc.SupportsRequest) (*pbc.SupportsResponse, error)
}

// RecommendationsProvider is an optional interface that plugins can implement
// to provide cost optimization recommendations. Plugins that do not implement
// this interface will return an empty list when GetRecommendations is called.
type RecommendationsProvider interface {
	// GetRecommendations retrieves cost optimization recommendations.
	GetRecommendations(ctx context.Context, req *pbc.GetRecommendationsRequest) (
		*pbc.GetRecommendationsResponse, error)
}

// BudgetsProvider is an optional interface that plugins can implement
// to provide budget information from cloud cost management services.
// Plugins that do not implement this interface will return Unimplemented
// when GetBudgets is called.
type BudgetsProvider interface {
	// GetBudgets retrieves budget information from the cost management service.
	GetBudgets(ctx context.Context, req *pbc.GetBudgetsRequest) (
		*pbc.GetBudgetsResponse, error)
}

// DismissProvider is an optional interface that plugins can implement
// to allow dismissing cost optimization recommendations. Plugins that do not
// implement this interface will return Unimplemented when DismissRecommendation is called.
type DismissProvider interface {
	// DismissRecommendation marks a recommendation as dismissed/ignored.
	DismissRecommendation(ctx context.Context, req *pbc.DismissRecommendationRequest) (
		*pbc.DismissRecommendationResponse, error)
}

// PluginInfoProvider is an optional interface that plugins can implement
// to provide custom metadata via GetPluginInfo RPC. Plugins that do not
// implement this interface will return metadata from ServeConfig.PluginInfo
// if configured, or Unimplemented if no PluginInfo is provided.
//
// This interface is useful when plugins need dynamic metadata that can't
// be determined at startup, such as runtime-computed values.
//
// Capabilities: leave GetPluginInfoResponse.Capabilities empty to inherit the
// capabilities the SDK infers from the plugin's implemented interfaces (see
// Server.GetGlobalCapabilities). A non-empty list replaces the inferred set
// entirely; the two are never merged. In both cases the server adds the legacy
// supports_* metadata keys that are missing, keeping any the provider set.
// The returned response is copied, never modified.
type PluginInfoProvider interface {
	// GetPluginInfo returns metadata about the plugin including name, version,
	// spec version, supported providers, and optional key-value metadata.
	GetPluginInfo(ctx context.Context, req *pbc.GetPluginInfoRequest) (
		*pbc.GetPluginInfoResponse, error)
}

// ResolveResourceTypesProvider is an optional interface that plugins can implement
// to translate IaC-format resource type strings into Pulumi type tokens.
// Plugins that do not implement this interface return an empty response
// (not an error), enabling the core to fall back to heuristic type conversion.
type ResolveResourceTypesProvider interface {
	ResolveResourceTypes(ctx context.Context, req *pbc.ResolveResourceTypesRequest) (
		*pbc.ResolveResourceTypesResponse, error)
}

// UsageSourceProvider is an optional interface for plugins that serve
// UsageSourceService. When ServeConfig.Plugin implements it, Serve registers
// the service in gRPC and Connect modes and PLUGIN_CAPABILITY_USAGE_STATS is
// inferred. Usage-only plugins should set PluginInfo.Capabilities explicitly.
type UsageSourceProvider interface {
	GetStats(ctx context.Context, req *pbc.GetStatsRequest) (*pbc.GetStatsResponse, error)
}

// AllocatorProvider is an optional interface for plugins that serve
// AllocatorService. When ServeConfig.Plugin implements it, Serve registers the
// service in gRPC and Connect modes, reports it in the Connect health checker,
// and infers PLUGIN_CAPABILITY_ALLOCATION. Allocation-only plugins should set
// PluginInfo.Capabilities explicitly.
type AllocatorProvider interface {
	Allocate(ctx context.Context, req *pbc.AllocateRequest) (*pbc.AllocateResponse, error)
}

// CostParseProvider parses untrusted input into priceable descriptors. Serve
// registers this optional service and infers COST_PARSE. Advertise valid limits
// with WithParseLimits; parser-only plugins explicitly override capabilities.
type CostParseProvider interface {
	Parse(context.Context, *pbc.ParseRequest) (*pbc.ParseResponse, error)
}

// SupportLifecycleSourceProvider is an optional interface for plugins that serve
// SupportLifecycleSourceService, a price-free source of support dates. When
// ServeConfig.Plugin implements it, Serve registers the service in gRPC and
// Connect modes, reports it in the Connect health checker, and infers
// PLUGIN_CAPABILITY_LIFECYCLE_SOURCE. Source-only plugins should set
// PluginInfo.Capabilities explicitly. Implementations typically call
// ValidateGetSupportLifecyclesRequest first, and hosts check every response
// with ValidateGetSupportLifecyclesResponse.
type SupportLifecycleSourceProvider interface {
	GetSupportLifecycles(
		ctx context.Context, req *pbc.GetSupportLifecyclesRequest,
	) (*pbc.GetSupportLifecyclesResponse, error)
}

// VulnerabilitySourceProvider is an optional interface for plugins that serve
// VulnerabilitySourceService, a price-free source of vulnerability counts. It
// registers, reports health, and infers PLUGIN_CAPABILITY_VULNERABILITY_SOURCE
// the same way SupportLifecycleSourceProvider does.
type VulnerabilitySourceProvider interface {
	GetVulnerabilities(
		ctx context.Context, req *pbc.GetVulnerabilitiesRequest,
	) (*pbc.GetVulnerabilitiesResponse, error)
}

// PolicySourceProvider is an optional interface for plugins that serve
// PolicySourceService, a price-free source of policy outcomes. It registers,
// reports health, and infers PLUGIN_CAPABILITY_POLICY_SOURCE the same way
// SupportLifecycleSourceProvider does. Implementations call
// ValidateEvaluatePoliciesRequest first, and never report a pass for a resource
// they could not evaluate.
type PolicySourceProvider interface {
	EvaluatePolicies(
		ctx context.Context, req *pbc.EvaluatePoliciesRequest,
	) (*pbc.EvaluatePoliciesResponse, error)
}

// LicenseEntitlementProvider is an optional interface for plugins that serve
// LicenseEntitlementSourceService. It registers, reports health, and infers
// PLUGIN_CAPABILITY_LICENSE_ENTITLEMENTS the same way SupportLifecycleSourceProvider does.
type LicenseEntitlementProvider interface {
	GetLicenseEntitlements(
		ctx context.Context, req *pbc.GetLicenseEntitlementsRequest,
	) (*pbc.GetLicenseEntitlementsResponse, error)
}

// CostEventSourceProvider is an optional interface for plugins that serve
// CostEventSourceService, a stateless, read-only, cursor-polled feed of
// normalized cost events. It registers, reports health, and infers
// PLUGIN_CAPABILITY_COST_EVENT_SOURCE the same way PolicySourceProvider does.
// Implementations call ValidateListCostEventsRequest first, filter with
// CostEventMatchesFilter, and page chronologically with PaginateCostEvents.
type CostEventSourceProvider interface {
	ListCostEvents(
		ctx context.Context, req *pbc.ListCostEventsRequest,
	) (*pbc.ListCostEventsResponse, error)
}

// RecommendationScorerProvider is an optional interface for plugins that serve
// RecommendationScorerService, rating recommendations that other plugins
// produced. When ServeConfig.Plugin implements it, Serve registers the service
// in gRPC and Connect modes, reports it in the Connect health checker, and
// infers PLUGIN_CAPABILITY_RECOMMENDATION_SCORING. Scorer-only plugins should
// set PluginInfo.Capabilities explicitly. Implementations typically call
// ValidateScoreRecommendationsRequest first, and hosts check every response
// with ValidateScoreRecommendationsResponse. A score is never approval to act.
type RecommendationScorerProvider interface {
	ScoreRecommendations(
		ctx context.Context, req *pbc.ScoreRecommendationsRequest,
	) (*pbc.ScoreRecommendationsResponse, error)
}

// ContractCommitmentProvider is an optional interface for plugins that serve
// FOCUS Contract Commitment records through
// SupplementalDatasetService.GetContractCommitments. When ServeConfig.Plugin
// implements it, InvoiceDatasetProvider or SkuPriceProvider, Serve registers the service in
// gRPC and Connect modes and reports it once in the Connect health checker.
// Serve infers PLUGIN_CAPABILITY_CONTRACT_COMMITMENTS from this interface.
// The invoice RPCs return codes.Unimplemented when InvoiceDatasetProvider is
// absent. Implementations typically call ValidateGetContractCommitmentsRequest,
// filter with ContractCommitmentMatchesWindow, and page with
// PaginateContractCommitments. Commitment-only plugins should set
// PluginInfo.Capabilities explicitly.
type ContractCommitmentProvider interface {
	GetContractCommitments(ctx context.Context, req *pbc.GetContractCommitmentsRequest) (
		*pbc.GetContractCommitmentsResponse, error)
}

// InvoiceDatasetProvider is an optional interface for plugins that serve FOCUS
// Billing Period and Invoice Detail. The two datasets join, so one capability
// covers both methods. When ServeConfig.Plugin implements it, Serve registers
// SupplementalDatasetService (also registered for ContractCommitmentProvider),
// reports it once in the Connect health checker, and infers
// PLUGIN_CAPABILITY_INVOICE_DATA. GetContractCommitments returns
// codes.Unimplemented when ContractCommitmentProvider is absent.
// Implementations typically validate the request, filter with
// BillingPeriodMatchesWindow or InvoiceDetailMatchesWindow, and page with
// PaginateBillingPeriods or PaginateInvoiceDetails.
type InvoiceDatasetProvider interface {
	GetBillingPeriods(ctx context.Context, req *pbc.GetBillingPeriodsRequest) (
		*pbc.GetBillingPeriodsResponse, error)
	GetInvoiceDetails(ctx context.Context, req *pbc.GetInvoiceDetailsRequest) (
		*pbc.GetInvoiceDetailsResponse, error)
}

// BatchCostHandler is an optional interface that plugins can implement
// for optimized batch processing. Plugins that do not implement this
// interface are served via SDK fallback processing.
type BatchCostHandler interface {
	// BatchCost queries cost data for multiple resources in a single request.
	BatchCost(ctx context.Context, req *pbc.BatchCostRequest) (
		*pbc.BatchCostResponse, error)
}

// RegistryLookup defines the interface for looking up plugins by provider and region.
// When configured, Supports rejects requests whose provider/region combination has
// no registered plugin before consulting the plugin itself.
type RegistryLookup interface {
	// FindPlugin returns the plugin name for the given provider and region.
	// Returns empty string if no plugin is registered for the combination.
	FindPlugin(provider, region string) string
}

// DefaultRegistryLookup represents "no registry configured". It is installed when
// no RegistryLookup is supplied. With it, Supports skips the provider/region check
// and delegates straight to the plugin's SupportsProvider (or returns the default
// not-implemented response). FindPlugin always returns an empty string.
type DefaultRegistryLookup struct{}

// FindPlugin always returns empty string indicating no plugin is registered.
func (d *DefaultRegistryLookup) FindPlugin(_, _ string) string {
	return ""
}

// Server wraps a Plugin implementation with a gRPC server.
type Server struct {
	pbc.UnimplementedCostSourceServiceServer

	plugin   Plugin
	registry RegistryLookup
	logger   zerolog.Logger
	// pluginInfo is optional plugin metadata for GetPluginInfo RPC.
	//
	// Thread Safety: This field is set during NewServerWithOptions() construction
	// before the server accepts any requests. The happens-before relationship
	// established by the construction pattern (caller creates Server, then passes
	// it to gRPC registration) ensures all subsequent reads by concurrent
	// GetPluginInfo handlers see the initialized value without additional
	// synchronization required.
	pluginInfo *PluginInfo

	// globalCapabilities are the capabilities inferred from the plugin interface
	// or explicitly configured. Populated at server initialization.
	globalCapabilities []pbc.PluginCapability

	// maxBatchSize is the configured per-plugin batch size limit.
	// Defaults to DefaultMaxBatchSize when not configured.
	maxBatchSize int32

	// batchWorkers controls fallback concurrency when the plugin does not
	// implement BatchCostHandler. Defaults to DefaultBatchWorkers.
	batchWorkers int

	// typeRegistry is an optional declarative type mapping registry for
	// ResolveResourceTypes RPC fallback.
	typeRegistry *TypeRegistry

	// capabilityDriftOnce limits the PluginInfoProvider capability drift log to
	// one entry per server.
	capabilityDriftOnce sync.Once

	// maxSourceTypes is the configured per-plugin source_types size limit for
	// ResolveResourceTypes RPC. Defaults to DefaultMaxSourceTypes when not configured.
	maxSourceTypes int32
}

// NewServer creates a Server that wraps the provided Plugin and initializes sensible defaults.
//
// The returned Server uses DefaultRegistryLookup (no Supports provider/region check), a package-default logger,
// and infers global capabilities from the plugin. Batch-related defaults are applied: maxBatchSize is
// set to DefaultMaxBatchSize and batchWorkers to DefaultBatchWorkers.
func NewServer(plugin Plugin) *Server {
	return &Server{
		plugin:             plugin,
		registry:           &DefaultRegistryLookup{},
		logger:             newDefaultLogger(),
		globalCapabilities: inferCapabilities(plugin),
		maxBatchSize:       DefaultMaxBatchSize,
		batchWorkers:       DefaultBatchWorkers,
		maxSourceTypes:     DefaultMaxSourceTypes,
	}
}

// NewServerWithRegistry creates a Server with a custom registry lookup.
// If registry is nil, DefaultRegistryLookup is used and Supports skips provider/region validation.
// GetPluginInfo will return Unimplemented (legacy plugin behavior).
func NewServerWithRegistry(plugin Plugin, registry RegistryLookup) *Server {
	return NewServerWithOptions(plugin, registry, nil, nil)
}

// NewServerWithOptions creates a Server with custom registry, logger, and plugin info.
// If registry is nil, DefaultRegistryLookup is used and Supports skips provider/region validation.
// If logger is nil, a default logger is used.
// If info is nil, GetPluginInfo will return Unimplemented (legacy plugin behavior).
//
// Thread Safety: pluginInfo is set during construction before the server accepts
// connections, so it is safe for concurrent use once returned.
func NewServerWithOptions(plugin Plugin, registry RegistryLookup, logger *zerolog.Logger, info *PluginInfo) *Server {
	if registry == nil {
		registry = &DefaultRegistryLookup{}
	}
	var log zerolog.Logger
	if logger != nil {
		log = *logger
	} else {
		log = newDefaultLogger()
	}

	// Determine capabilities: use explicitly configured if available, otherwise infer
	var caps []pbc.PluginCapability
	if info != nil && len(info.Capabilities) > 0 {
		caps = append([]pbc.PluginCapability{}, info.Capabilities...)
	} else {
		caps = inferCapabilities(plugin)
	}

	return &Server{
		plugin:             plugin,
		registry:           registry,
		logger:             log,
		pluginInfo:         info, // Thread-safe: set during construction before requests accepted
		globalCapabilities: caps,
		maxBatchSize:       DefaultMaxBatchSize,
		batchWorkers:       DefaultBatchWorkers,
		maxSourceTypes:     DefaultMaxSourceTypes,
	}
}

// GetGlobalCapabilities returns a copy of the capabilities supported by this server.
func (s *Server) GetGlobalCapabilities() []pbc.PluginCapability {
	return append([]pbc.PluginCapability{}, s.globalCapabilities...)
}

// SetBatchWorkersForTesting sets the batch worker pool size for testing purposes.
// workers must be in the range [MinBatchWorkers, MaxBatchWorkers]. Values outside
// this range are clamped to the nearest bound.
//
// This method intentionally does NOT mirror resolveBatchWorkers semantics used by
// the Serve path: values below MinBatchWorkers clamp to MinBatchWorkers here,
// while Serve treats non-positive values as DefaultBatchWorkers. The stricter
// clamping behavior allows tests to force single-worker fallback execution.
//
// This method is exported to support cross-package integration tests and is not
// protected by build tags. Production code should configure BatchWorkers via
// ServeConfig to preserve production defaults.
//
// This method should only be used in tests to verify concurrency behavior.
// Returns the server to allow method chaining.
//
// Example:
//
//	server := pluginsdk.NewServer(plugin).SetBatchWorkersForTesting(1)
func (s *Server) SetBatchWorkersForTesting(workers int) *Server {
	if workers < MinBatchWorkers {
		workers = MinBatchWorkers
	}
	if workers > MaxBatchWorkers {
		workers = MaxBatchWorkers
	}
	s.batchWorkers = workers
	return s
}

// Name implements the gRPC Name method.
func (s *Server) Name(_ context.Context, _ *pbc.NameRequest) (*pbc.NameResponse, error) {
	return &pbc.NameResponse{Name: s.plugin.Name()}, nil
}

// GetPluginInfo implements the gRPC GetPluginInfo method.
// It retrieves metadata and capabilities from the plugin, with support for
// auto-discovery and backward compatibility.
//
// Priority order for response:
//  1. If the plugin implements PluginInfoProvider, delegate to it
//  2. If PluginInfo was configured via ServeConfig, return it
//  3. Return Unimplemented error (enables graceful degradation for legacy plugins)
//
// In paths 1 and 2, an empty capability list inherits the server's inferred
// capabilities, and a non-empty list replaces them. Legacy supports_* metadata
// keys and max_batch_size are derived from the final list.
//
// When calling GetPluginInfo on potentially legacy plugins, consumers should handle
// the Unimplemented error gracefully:
//
//	resp, err := client.GetPluginInfo(ctx, &pbc.GetPluginInfoRequest{})
//	if err != nil {
//	    if status.Code(err) == codes.Unimplemented {
//	        // Legacy plugin - use fallback values
//	        return &PluginMetadata{Name: "unknown", Version: "unknown"}
//	    }
//	    return nil, fmt.Errorf("GetPluginInfo failed: %w", err)
//	}
func (s *Server) GetPluginInfo(
	ctx context.Context,
	req *pbc.GetPluginInfoRequest,
) (*pbc.GetPluginInfoResponse, error) {
	// Check if plugin implements PluginInfoProvider interface
	if provider, ok := s.plugin.(PluginInfoProvider); ok {
		return s.handleProviderPluginInfo(ctx, req, provider)
	}

	return s.pluginInfoDefault()
}

// pluginInfoDefault answers GetPluginInfo for a plugin without a PluginInfoProvider:
// the configured PluginInfo when set, otherwise Unimplemented.
func (s *Server) pluginInfoDefault() (*pbc.GetPluginInfoResponse, error) {
	// Use configured PluginInfo if available
	if s.pluginInfo != nil {
		return s.handleConfiguredPluginInfo()
	}

	// Log at debug level to aid debugging while maintaining graceful degradation
	s.logger.Debug().
		Str("plugin", s.plugin.Name()).
		Msg("GetPluginInfo not implemented (legacy plugin)")

	// Return Unimplemented for legacy plugins (enables graceful degradation)
	return nil, status.Error(codes.Unimplemented, "GetPluginInfo not implemented")
}

// handlerStatus classifies an error returned by a plugin's provider handler and returns
// whether to use the RPC's not-a-provider answer, or else the error for the client. A
// gRPC status the handler chose reaches the client unchanged; when it is wrapped, only
// the status's own code and message are sent, never the wrapping text.
// Unimplemented selects the default, so a plugin that embeds the generated stub behaves
// like one that does not implement the interface. Anything else, including plain and
// Unknown errors, becomes Internal with internalMsg so the error's detail is not exposed.
func handlerStatus(err error, internalMsg string) (bool, error) {
	// errors.As finds the status itself; status.FromError on a wrapped error would
	// put the wrapping text (which may hold internal detail) into the message.
	var withStatus interface{ GRPCStatus() *status.Status }
	if !errors.As(err, &withStatus) {
		return false, status.Error(codes.Internal, internalMsg)
	}
	st := withStatus.GRPCStatus()
	if st.Code() == codes.OK || st.Code() == codes.Unknown {
		return false, status.Error(codes.Internal, internalMsg)
	}
	if st.Code() == codes.Unimplemented {
		return true, nil
	}
	return false, st.Err()
}

// logHandlerFallback records that a handler returned Unimplemented and the SDK default
// answered instead.
func (s *Server) logHandlerFallback(rpc string) {
	s.logger.Debug().Str("rpc", rpc).Msg("handler returned Unimplemented; using the SDK default")
}

// handleProviderPluginInfo handles GetPluginInfo for plugins implementing PluginInfoProvider.
func (s *Server) handleProviderPluginInfo(
	ctx context.Context,
	req *pbc.GetPluginInfoRequest,
	provider PluginInfoProvider,
) (*pbc.GetPluginInfoResponse, error) {
	resp, err := provider.GetPluginInfo(ctx, req)
	if err != nil {
		useDefault, clientErr := handlerStatus(err, "plugin failed to retrieve metadata")
		if useDefault {
			s.logHandlerFallback("GetPluginInfo")
			return s.pluginInfoDefault()
		}
		s.logger.WithLevel(handlerLogLevel(clientErr)).Err(err).Msg("GetPluginInfo handler error")
		return nil, clientErr
	}

	if resp == nil {
		s.logger.Error().Msg("GetPluginInfo returned nil response")
		return nil, status.Error(codes.Internal, "unable to retrieve plugin metadata")
	}

	if resp.GetName() == "" || resp.GetVersion() == "" || resp.GetSpecVersion() == "" {
		s.logger.Error().
			Str("name", resp.GetName()).
			Str("version", resp.GetVersion()).
			Str("spec_version", resp.GetSpecVersion()).
			Msg("GetPluginInfo returned incomplete response")
		return nil, status.Error(codes.Internal, "plugin metadata is incomplete")
	}

	if specErr := ValidateSpecVersion(resp.GetSpecVersion()); specErr != nil {
		s.logger.Error().Err(specErr).Msg("GetPluginInfo returned invalid spec_version")
		return nil, status.Error(codes.Internal, "plugin reported an invalid specification version")
	}

	// Work on a copy: the provider may cache or share the response it returns.
	out, ok := proto.Clone(resp).(*pbc.GetPluginInfoResponse)
	if !ok {
		return nil, status.Error(codes.Internal, "unable to copy plugin metadata")
	}

	if len(out.GetCapabilities()) == 0 {
		out.Capabilities = slices.Clone(s.globalCapabilities)
	} else {
		s.logCapabilityDrift(out.GetCapabilities())
	}
	if parseErr := validateParseAdvertisement(out.GetMetadata(), out.GetCapabilities()); parseErr != nil {
		s.logger.Error().Err(parseErr).Msg("GetPluginInfo returned invalid parser advertisement")
		return nil, status.Error(codes.Internal, "plugin reported invalid parser metadata")
	}
	out.Metadata = s.withLegacyCapabilityMetadata(out.GetCapabilities(), out.GetMetadata(), false)
	out.Metadata = s.applyPerRequestCredentialMetadata(out.GetMetadata())

	if settingsErr := s.rejectBadSettings(out.GetSettings()); settingsErr != nil {
		return nil, settingsErr
	}
	if resourcesErr := s.rejectBadSupportedResources(
		out.GetSupportedResources(),
		out.GetProviders(),
	); resourcesErr != nil {
		return nil, resourcesErr
	}
	if lifecycleErr := s.rejectBadSupportedLifecycle(out.GetSupportedLifecycle()); lifecycleErr != nil {
		return nil, lifecycleErr
	}
	if vulnErr := s.rejectBadSupportedVulnerabilities(out.GetSupportedVulnerabilities()); vulnErr != nil {
		return nil, vulnErr
	}
	return out, nil
}

// handleConfiguredPluginInfo handles GetPluginInfo using the server's configured PluginInfo.
func (s *Server) handleConfiguredPluginInfo() (*pbc.GetPluginInfoResponse, error) {
	// Create defensive copies to prevent concurrent modification
	providers := append([]string{}, s.pluginInfo.Providers...)

	var metadata map[string]string
	if s.pluginInfo.Metadata != nil {
		metadata = make(map[string]string, len(s.pluginInfo.Metadata))
		for k, v := range s.pluginInfo.Metadata {
			metadata[k] = v
		}
	}

	// Determine capabilities: use explicit if set, otherwise use globalCapabilities
	var capabilities []pbc.PluginCapability
	if len(s.pluginInfo.Capabilities) > 0 {
		capabilities = append([]pbc.PluginCapability{}, s.pluginInfo.Capabilities...)
	} else {
		capabilities = append([]pbc.PluginCapability{}, s.globalCapabilities...)
	}

	if parseErr := validateParseAdvertisement(metadata, capabilities); parseErr != nil {
		return nil, status.Error(codes.Internal, "plugin configured invalid parser metadata")
	}
	metadata = s.withLegacyCapabilityMetadata(capabilities, metadata, true)
	metadata = s.applyPerRequestCredentialMetadata(metadata)

	var settings []*pbc.PluginSetting
	if len(s.pluginInfo.Settings) > 0 {
		if err := s.rejectBadSettings(s.pluginInfo.Settings); err != nil {
			return nil, err
		}
		settings = clonePluginSettings(s.pluginInfo.Settings)
	}
	if err := s.rejectBadSupportedResources(s.pluginInfo.SupportedResources, s.pluginInfo.Providers); err != nil {
		return nil, err
	}
	if err := s.rejectBadSupportedLifecycle(s.pluginInfo.SupportedLifecycle); err != nil {
		return nil, err
	}
	if err := s.rejectBadSupportedVulnerabilities(s.pluginInfo.SupportedVulnerabilities); err != nil {
		return nil, err
	}

	return &pbc.GetPluginInfoResponse{
		Name:                     s.pluginInfo.Name,
		Version:                  s.pluginInfo.Version,
		SpecVersion:              s.pluginInfo.SpecVersion,
		Providers:                providers,
		Metadata:                 metadata,
		Capabilities:             capabilities,
		Settings:                 settings,
		SupportedResources:       cloneSupportedResources(s.pluginInfo.SupportedResources),
		SupportedLifecycle:       cloneSupportedResources(s.pluginInfo.SupportedLifecycle),
		SupportedVulnerabilities: cloneSupportedResources(s.pluginInfo.SupportedVulnerabilities),
	}, nil
}

// withLegacyCapabilityMetadata adds the legacy supports_* keys derived from
// capabilities, plus max_batch_size when BATCH_COST is present, to metadata and
// returns it. With overwrite false, legacy keys already in metadata are kept so a
// PluginInfoProvider's explicit values win. metadata must be owned by the caller;
// it is allocated when nil.
func (s *Server) withLegacyCapabilityMetadata(
	capabilities []pbc.PluginCapability,
	metadata map[string]string,
	overwrite bool,
) map[string]string {
	if len(capabilities) == 0 {
		return metadata
	}

	legacyMeta, warnings := CapabilitiesToLegacyMetadataWithWarnings(capabilities)
	for _, w := range warnings {
		s.logger.Warn().
			Int32("capability", int32(w.Capability)).
			Str("reason", w.Reason).
			Msg("Capability has no legacy metadata mapping")
	}

	if metadata == nil {
		metadata = make(map[string]string, len(legacyMeta)+1)
	}
	for key, val := range legacyMeta {
		if _, exists := metadata[key]; overwrite || !exists {
			metadata[key] = val
		}
	}

	if containsCapability(capabilities, pbc.PluginCapability_PLUGIN_CAPABILITY_BATCH_COST) {
		metadata["max_batch_size"] = strconv.Itoa(int(s.maxBatchSize))
	}
	return metadata
}

// applyPerRequestCredentialMetadata sets the acceptance note from the plugin
// interface. Opt-in overwrites a hand-written value. A plugin that did not opt
// in loses a hand-written claim. metadata is owned by the caller when non-nil.
func (s *Server) applyPerRequestCredentialMetadata(metadata map[string]string) map[string]string {
	if s == nil || s.plugin == nil {
		return metadata
	}
	if _, opted := s.plugin.(PerRequestCredentialConsumer); !opted {
		delete(metadata, MetadataSupportsPerRequestCredentials)
		return metadata
	}
	if metadata == nil {
		metadata = make(map[string]string, 1)
	}
	metadata[MetadataSupportsPerRequestCredentials] = ValueTrue
	return metadata
}

// logCapabilityDrift logs, once per server, the inferred capabilities that a
// PluginInfoProvider's explicit capability list leaves out. Omitting them can be
// deliberate (for example, methods that only return Unimplemented), so this is
// Debug-level guidance rather than a warning.
func (s *Server) logCapabilityDrift(explicit []pbc.PluginCapability) {
	s.capabilityDriftOnce.Do(func() {
		var omitted []string
		for _, c := range s.globalCapabilities {
			if !slices.Contains(explicit, c) {
				omitted = append(omitted, c.String())
			}
		}
		if len(omitted) > 0 {
			s.logger.Debug().
				Strs("omitted_capabilities", omitted).
				Msg("PluginInfoProvider capabilities omit inferred capabilities")
		}
	})
}

// setTypeRegistry installs the ResolveResourceTypes fallback registry. When the
// server's capabilities were inferred rather than explicitly configured, it also
// advertises RESOLVE_RESOURCE_TYPES: inferCapabilities only inspects the plugin's
// method set, so it cannot see a registry supplied through ServeConfig.
func (s *Server) setTypeRegistry(registry *TypeRegistry, capabilitiesExplicit bool) {
	s.typeRegistry = registry
	resolve := pbc.PluginCapability_PLUGIN_CAPABILITY_RESOLVE_RESOURCE_TYPES
	if registry == nil || capabilitiesExplicit || containsCapability(s.globalCapabilities, resolve) {
		return
	}
	s.globalCapabilities = append(s.globalCapabilities, resolve)
}

// DryRun implements the gRPC DryRun method by delegating to the plugin's
// DryRunHandler. Plugins that do not implement DryRunHandler return
// Unimplemented, matching the other optional-capability RPCs.
func (s *Server) DryRun(ctx context.Context, req *pbc.DryRunRequest) (*pbc.DryRunResponse, error) {
	if req.GetResource() == nil {
		return nil, status.Error(codes.InvalidArgument, "resource descriptor is required")
	}

	handler, ok := s.plugin.(DryRunHandler)
	if !ok {
		s.logger.Debug().Msg("DryRun returning Unimplemented (not supported by plugin)")
		return nil, dryRunUnsupported()
	}

	resp, err := handler.HandleDryRun(ctx, req)
	if err != nil {
		useDefault, clientErr := handlerStatus(err, "plugin failed to execute DryRun")
		if useDefault {
			s.logHandlerFallback("DryRun")
			return nil, dryRunUnsupported()
		}
		s.logger.WithLevel(handlerLogLevel(clientErr)).
			Err(err).
			Str(FieldResourceType, req.GetResource().GetResourceType()).
			Msg("DryRun handler error")
		return nil, clientErr
	}
	if resp == nil {
		s.logger.Error().Msg("DryRun handler returned a nil response")
		return nil, status.Error(codes.Internal, "plugin returned a nil response")
	}
	return resp, nil
}

// dryRunUnsupported is the DryRun answer for a plugin without a DryRunHandler.
func dryRunUnsupported() error {
	return status.Error(codes.Unimplemented, "plugin does not support DryRun")
}

// hasRegistry reports whether a real RegistryLookup was configured, as opposed to
// none (nil) or the DefaultRegistryLookup placeholder.
func (s *Server) hasRegistry() bool {
	if s.registry == nil {
		return false
	}
	_, isDefault := s.registry.(*DefaultRegistryLookup)
	return !isDefault
}

// containsCapability reports whether target is present in capabilities.
func containsCapability(capabilities []pbc.PluginCapability, target pbc.PluginCapability) bool {
	return slices.Contains(capabilities, target)
}

// GetProjectedCost implements the gRPC GetProjectedCost method.
func (s *Server) GetProjectedCost(
	ctx context.Context,
	req *pbc.GetProjectedCostRequest,
) (*pbc.GetProjectedCostResponse, error) {
	return s.plugin.GetProjectedCost(ctx, req)
}

// GetActualCost implements the gRPC GetActualCost method.
func (s *Server) GetActualCost(ctx context.Context, req *pbc.GetActualCostRequest) (*pbc.GetActualCostResponse, error) {
	return s.plugin.GetActualCost(ctx, req)
}

// GetPricingSpec implements the gRPC GetPricingSpec method.
func (s *Server) GetPricingSpec(
	ctx context.Context,
	req *pbc.GetPricingSpecRequest,
) (*pbc.GetPricingSpecResponse, error) {
	return s.plugin.GetPricingSpec(ctx, req)
}

// EstimateCost implements the gRPC EstimateCost method.
func (s *Server) EstimateCost(
	ctx context.Context,
	req *pbc.EstimateCostRequest,
) (*pbc.EstimateCostResponse, error) {
	return s.plugin.EstimateCost(ctx, req)
}

// Supports implements the gRPC Supports method.
// When a RegistryLookup is configured, it first rejects provider/region combinations
// with no registered plugin. It then delegates to the plugin's Supports method if
// implemented. With no registry (nil or DefaultRegistryLookup), the provider/region
// check is skipped.
func (s *Server) Supports(ctx context.Context, req *pbc.SupportsRequest) (*pbc.SupportsResponse, error) {
	// Validate request has resource descriptor
	if req.GetResource() == nil {
		return nil, status.Error(codes.InvalidArgument, "resource descriptor is required")
	}

	resource := req.GetResource()
	provider := resource.GetProvider()
	region := resource.GetRegion()

	// Step 1: Registry lookup - validate provider/region combination
	if s.hasRegistry() && s.registry.FindPlugin(provider, region) == "" {
		return nil, status.Errorf(
			codes.InvalidArgument,
			"no plugin registered for provider %q and region %q",
			provider,
			region,
		)
	}

	// Step 2: Check if plugin implements SupportsProvider
	supportsProvider, ok := s.plugin.(SupportsProvider)
	var resp *pbc.SupportsResponse
	var err error

	if !ok {
		// Plugin does not implement SupportsProvider - return default response
		resp = supportsDefault()
	} else {
		// Delegate to plugin's Supports method
		resp, err = supportsProvider.Supports(ctx, req)
		if err != nil {
			useDefault, clientErr := handlerStatus(err, "plugin failed to execute")
			if !useDefault {
				// Log the detailed error server-side for debugging
				s.logger.WithLevel(handlerLogLevel(clientErr)).
					Str(FieldResourceType, resource.GetResourceType()).
					Str(FieldProvider, provider).
					Str(FieldRegion, region).
					Str(FieldCapability, req.GetCapability().String()).
					Err(err).
					Msg("Supports handler error")
				// Internal errors carry a generic message (details not exposed)
				return nil, clientErr
			}
			s.logHandlerFallback("Supports")
			resp = supportsDefault()
		}
	}

	// Auto-populate capabilities based on implemented interfaces (User Story 1, Issue #194)
	if resp != nil {
		// Populate typed capabilities if not already set by the plugin (Inherit Global)
		if len(resp.GetCapabilitiesEnum()) == 0 {
			caps := append([]pbc.PluginCapability{}, s.globalCapabilities...)
			resp.CapabilitiesEnum = caps
		}

		// Always sync legacy capabilities map from enum to ensure consistency.
		// This handles both cases: plugin didn't set capabilities, or plugin manually set Capabilities map.
		// By always regenerating from the enum, we ensure both formats represent the same capabilities.
		if len(resp.GetCapabilitiesEnum()) > 0 {
			legacyMeta, warnings := CapabilitiesToLegacyMetadataWithWarnings(resp.GetCapabilitiesEnum())

			// Log any warnings about unmapped capabilities
			for _, w := range warnings {
				s.logger.Warn().
					Int32("capability", int32(w.Capability)).
					Str("reason", w.Reason).
					Msg("Capability has no legacy metadata mapping in Supports response")
			}

			// Convert map[string]string to map[string]bool for SupportsResponse
			boolMap := make(map[string]bool, len(legacyMeta))
			for k := range legacyMeta {
				boolMap[k] = true
			}
			resp.Capabilities = boolMap
		}
	}

	return resp, nil
}

// supportsDefault is the Supports answer for a plugin without a SupportsProvider.
func supportsDefault() *pbc.SupportsResponse {
	return &pbc.SupportsResponse{
		Supported: false,
		Reason:    DefaultSupportsNotImplementedReason,
	}
}

// GetRecommendations implements the gRPC GetRecommendations method.
// GetRecommendations handles GetRecommendations RPC requests.
// If the plugin implements RecommendationsProvider, delegates to it.
// Otherwise returns an empty list (not an error) per FR-012.
func (s *Server) GetRecommendations(
	ctx context.Context,
	req *pbc.GetRecommendationsRequest,
) (*pbc.GetRecommendationsResponse, error) {
	// Log incoming request with filter details
	filter := req.GetFilter()
	s.logger.Debug().
		Str(FieldFilterCategory, filter.GetCategory().String()).
		Str(FieldFilterActionType, filter.GetActionType().String()).
		Int32(FieldPageSize, req.GetPageSize()).
		Msg("GetRecommendations request received")

	// Check if plugin implements RecommendationsProvider
	recProvider, ok := s.plugin.(RecommendationsProvider)
	if !ok {
		return s.recommendationsDefault(req), nil
	}

	// Delegate to plugin's GetRecommendations method
	resp, err := recProvider.GetRecommendations(ctx, req)
	if err != nil {
		useDefault, clientErr := handlerStatus(err, "plugin failed to execute GetRecommendations")
		if useDefault {
			s.logHandlerFallback("GetRecommendations")
			return s.recommendationsDefault(req), nil
		}
		s.logger.WithLevel(handlerLogLevel(clientErr)).
			Str(FieldFilterCategory, filter.GetCategory().String()).
			Str(FieldFilterActionType, filter.GetActionType().String()).
			Err(err).
			Msg("GetRecommendations handler error")
		return nil, clientErr
	}

	// Guard against nil response from plugin.
	if resp == nil {
		s.logger.Error().
			Str(FieldFilterCategory, filter.GetCategory().String()).
			Str(FieldFilterActionType, filter.GetActionType().String()).
			Msg("GetRecommendations handler returned a nil response")
		return nil, status.Error(codes.Internal, "plugin returned a nil response")
	}

	// Log successful response with summary
	summary := resp.GetSummary()
	if summary == nil {
		s.logger.Error().
			Str(FieldFilterCategory, filter.GetCategory().String()).
			Str(FieldFilterActionType, filter.GetActionType().String()).
			Msg("GetRecommendations response has nil summary")
		return nil, status.Error(codes.Internal, "plugin returned response with nil summary")
	}
	s.logger.Info().
		Int32(FieldRecommendationCount, summary.GetTotalRecommendations()).
		Float64(FieldTotalSavings, summary.GetTotalEstimatedSavings()).
		Msg("GetRecommendations completed")

	return resp, nil
}

// recommendationsDefault answers GetRecommendations for a plugin without a
// RecommendationsProvider: an empty list per FR-012, echoing the projection period.
func (s *Server) recommendationsDefault(req *pbc.GetRecommendationsRequest) *pbc.GetRecommendationsResponse {
	s.logger.Debug().
		Int(FieldRecommendationCount, 0).
		Msg("GetRecommendations returning empty response (not implemented)")
	return &pbc.GetRecommendationsResponse{
		Recommendations: []*pbc.Recommendation{},
		Summary: &pbc.RecommendationSummary{
			TotalRecommendations: 0,
			ProjectionPeriod:     req.GetProjectionPeriod(),
		},
		NextPageToken: "",
	}
}

// GetBudgets implements the gRPC GetBudgets method.
// GetBudgets handles GetBudgets RPC requests.
// If the plugin implements BudgetsProvider, delegates to it.
// Otherwise returns Unimplemented error per specification.
func (s *Server) GetBudgets(
	ctx context.Context,
	req *pbc.GetBudgetsRequest,
) (*pbc.GetBudgetsResponse, error) {
	// Log incoming request
	s.logger.Debug().
		Bool(FieldIncludeStatus, req.GetIncludeStatus()).
		Msg("GetBudgets request received")

	// Check if plugin implements BudgetsProvider
	budgetsProvider, ok := s.plugin.(BudgetsProvider)
	if !ok {
		// Plugin does not implement budgets - return Unimplemented per spec
		s.logger.Debug().Msg("GetBudgets returning Unimplemented (not supported by plugin)")
		return nil, budgetsUnsupported()
	}

	// Delegate to plugin's GetBudgets method
	resp, err := budgetsProvider.GetBudgets(ctx, req)
	if err != nil {
		useDefault, clientErr := handlerStatus(err, "plugin failed to execute GetBudgets")
		if useDefault {
			s.logHandlerFallback("GetBudgets")
			return nil, budgetsUnsupported()
		}
		s.logger.WithLevel(handlerLogLevel(clientErr)).
			Err(err).
			Msg("GetBudgets handler error")
		return nil, clientErr
	}

	// Guard against nil response from plugin
	if resp == nil {
		s.logger.Error().Msg("GetBudgets handler returned a nil response")
		return nil, status.Error(codes.Internal, "plugin returned a nil response")
	}

	// Log successful response
	summary := resp.GetSummary()
	if summary != nil {
		s.logger.Info().
			Int32(FieldTotalBudgets, summary.GetTotalBudgets()).
			Int32(FieldBudgetsOk, summary.GetBudgetsOk()).
			Int32(FieldBudgetsWarning, summary.GetBudgetsWarning()).
			Int32(FieldBudgetsCritical, summary.GetBudgetsCritical()).
			Int32(FieldBudgetsExceeded, summary.GetBudgetsExceeded()).
			Msg("GetBudgets completed")
	}

	return resp, nil
}

// budgetsUnsupported is the GetBudgets answer for a plugin without a BudgetsProvider.
func budgetsUnsupported() error {
	return status.Error(codes.Unimplemented, "plugin does not support GetBudgets")
}

// DismissRecommendation implements the gRPC DismissRecommendation method.
// If the plugin implements DismissProvider, delegates to it.
// Otherwise returns Unimplemented error per specification.
func (s *Server) DismissRecommendation(
	ctx context.Context,
	req *pbc.DismissRecommendationRequest,
) (*pbc.DismissRecommendationResponse, error) {
	// Log incoming request
	s.logger.Debug().
		Str("recommendation_id", req.GetRecommendationId()).
		Msg("DismissRecommendation request received")

	// Check if plugin implements DismissProvider
	dismissProvider, ok := s.plugin.(DismissProvider)
	if !ok {
		// Plugin does not implement dismiss - return Unimplemented per spec
		s.logger.Debug().Msg("DismissRecommendation returning Unimplemented (not supported by plugin)")
		return nil, dismissUnsupported()
	}

	// Delegate to plugin's DismissRecommendation method
	resp, err := dismissProvider.DismissRecommendation(ctx, req)
	if err != nil {
		useDefault, clientErr := handlerStatus(err, "plugin failed to execute DismissRecommendation")
		if useDefault {
			s.logHandlerFallback("DismissRecommendation")
			return nil, dismissUnsupported()
		}
		s.logger.WithLevel(handlerLogLevel(clientErr)).
			Str("recommendation_id", req.GetRecommendationId()).
			Err(err).
			Msg("DismissRecommendation handler error")
		return nil, clientErr
	}

	// Guard against nil response from plugin
	if resp == nil {
		s.logger.Error().Msg("DismissRecommendation handler returned a nil response")
		return nil, status.Error(codes.Internal, "plugin returned a nil response")
	}

	// Log successful response
	s.logger.Info().
		Str("recommendation_id", req.GetRecommendationId()).
		Bool("success", resp.GetSuccess()).
		Msg("DismissRecommendation completed")

	return resp, nil
}

// dismissUnsupported is the DismissRecommendation answer for a plugin without a
// DismissProvider.
func dismissUnsupported() error {
	return status.Error(codes.Unimplemented, "plugin does not support DismissRecommendation")
}

// finishCustomBatchCost checks and logs a response from a plugin's BatchCostHandler.
func (s *Server) finishCustomBatchCost(
	startedAt time.Time,
	resp *pbc.BatchCostResponse,
) (*pbc.BatchCostResponse, error) {
	if resp == nil {
		return nil, status.Error(codes.Internal, "plugin returned nil BatchCost response")
	}
	if resp.GetMaxBatchSize() <= 0 {
		resp.MaxBatchSize = s.maxBatchSize
	}

	errorCount := logBatchCostResourceErrors(s.logger, resp.GetResults())
	logBatchCostCompletion(s.logger, startedAt, resp, errorCount)
	return resp, nil
}

// BatchCost implements the gRPC BatchCost method.
// It validates requests, dispatches to custom handler when available,
// and falls back to bounded parallel processing otherwise.
func (s *Server) BatchCost(
	ctx context.Context,
	req *pbc.BatchCostRequest,
) (*pbc.BatchCostResponse, error) {
	startedAt := logBatchCostRequest(s.logger, req)

	result, err := ValidateBatchCostRequest(req, s.maxBatchSize)
	if err != nil {
		return nil, err
	}
	if result.EarlyResponse != nil {
		errorCount := logBatchCostResourceErrors(s.logger, result.EarlyResponse.GetResults())
		logBatchCostCompletion(s.logger, startedAt, result.EarlyResponse, errorCount)
		return result.EarlyResponse, nil
	}

	if handler, hasCustomHandler := s.plugin.(BatchCostHandler); hasCustomHandler {
		req.QueryType = NormalizeCostQueryType(req.GetQueryType())
		resp, batchErr := handler.BatchCost(ctx, req)
		if batchErr == nil {
			return s.finishCustomBatchCost(startedAt, resp)
		}
		useDefault, clientErr := handlerStatus(batchErr, "plugin failed to execute BatchCost")
		if !useDefault {
			s.logger.WithLevel(handlerLogLevel(clientErr)).Err(batchErr).Msg("BatchCost handler error")
			return nil, clientErr
		}
		s.logHandlerFallback("BatchCost")
	}

	// Fallback path: skip proto.Clone because batchCostFallback is read-only on req.
	// It normalizes query_type into a local variable, never writing back to req.
	resp := batchCostFallback(ctx, s.plugin, req, s.maxBatchSize, s.batchWorkers)
	errorCount := logBatchCostResourceErrors(s.logger, resp.GetResults())
	logBatchCostCompletion(s.logger, startedAt, resp, errorCount)
	return resp, nil
}

// resolveDefault answers ResolveResourceTypes for a plugin without a
// ResolveResourceTypesProvider: the TypeRegistry when configured, else an empty response.
func (s *Server) resolveDefault(req *pbc.ResolveResourceTypesRequest) *pbc.ResolveResourceTypesResponse {
	if s.typeRegistry != nil {
		resp := s.typeRegistry.Resolve(req)
		s.logger.Debug().
			Int("resolved_count", len(resp.GetMappings())).
			Msg("ResolveResourceTypes served from TypeRegistry")
		return resp
	}
	s.logger.Debug().
		Int("resolved_count", 0).
		Msg("ResolveResourceTypes returning empty response (not implemented)")
	return &pbc.ResolveResourceTypesResponse{}
}

// ResolveResourceTypes handles ResolveResourceTypes RPC requests.
// If the plugin implements ResolveResourceTypesProvider, delegates to it.
// Otherwise returns an empty response (not an error) per FR-006.
func (s *Server) ResolveResourceTypes(
	ctx context.Context,
	req *pbc.ResolveResourceTypesRequest,
) (*pbc.ResolveResourceTypesResponse, error) {
	s.logger.Debug().
		Str("source_format", req.GetSourceFormat().String()).
		Int("source_types_count", len(req.GetSourceTypes())).
		Msg("ResolveResourceTypes request received")

	if err := ValidateResolveResourceTypesRequest(req, s.maxSourceTypes); err != nil {
		return nil, err
	}

	// Check if plugin implements ResolveResourceTypesProvider
	provider, ok := s.plugin.(ResolveResourceTypesProvider)
	if !ok {
		return s.resolveDefault(req), nil
	}

	// Delegate to plugin's ResolveResourceTypes method
	resp, err := provider.ResolveResourceTypes(ctx, req)
	if err != nil {
		useDefault, clientErr := handlerStatus(err, "plugin failed to execute ResolveResourceTypes")
		if useDefault {
			s.logHandlerFallback("ResolveResourceTypes")
			return s.resolveDefault(req), nil
		}
		s.logger.WithLevel(handlerLogLevel(clientErr)).
			Err(err).
			Str("source_format", req.GetSourceFormat().String()).
			Msg("ResolveResourceTypes handler error")
		return nil, clientErr
	}

	// Guard against nil response from plugin
	if resp == nil {
		s.logger.Error().
			Str("source_format", req.GetSourceFormat().String()).
			Msg("ResolveResourceTypes handler returned a nil response")
		return nil, status.Error(codes.Internal, "plugin returned a nil response")
	}

	// Log resolution summary
	resolved := len(resp.GetMappings())
	requested := len(req.GetSourceTypes())
	unresolvedNames := make([]string, 0, requested-resolved)
	mappings := resp.GetMappings()
	for _, st := range req.GetSourceTypes() {
		if _, found := mappings[st]; !found {
			unresolvedNames = append(unresolvedNames, st)
		}
	}

	s.logger.Debug().
		Int("requested_count", requested).
		Int("resolved_count", resolved).
		Strs("unresolved_types", unresolvedNames).
		Msg("ResolveResourceTypes completed")

	return resp, nil
}

// ExitDataMissing is the exit code returned by Run when a serve launch finds
// that required local plugin data is missing. It is distinct from ax-go's
// built-in exit codes (0..4) and signals hosts that refresh-data can initialize
// the plugin before starting it again.
const ExitDataMissing = 10

// ErrDataMissing is returned by ServeConfig.PrepareServe when local plugin data
// required to serve has not been downloaded yet. When returned to Run during a
// serve launch, the process exits with ExitDataMissing and writes no PORT= line.
var ErrDataMissing = errors.New("plugin data is missing")

// ServeConfig holds configuration for serving a plugin.
type ServeConfig struct {
	// Plugin is the implementation of the cost source service.
	Plugin Plugin

	// Registry is an optional registry lookup for validating Supports requests.
	// When nil, Supports skips provider/region validation and delegates directly
	// to the plugin.
	Registry RegistryLookup

	// PluginInfo is optional plugin metadata returned by GetPluginInfo RPC.
	// If set, the Server will return this information when GetPluginInfo is called.
	// If the Plugin implements PluginInfoProvider interface, that takes precedence.
	// If neither is set, GetPluginInfo returns Unimplemented (graceful degradation).
	PluginInfo *PluginInfo

	// Port is the TCP port to listen on. If 0, it reads from FINFOCUS_PLUGIN_PORT
	// environment variable or assigns a random available port if that's also 0.
	Port int

	// Listener is an optional pre-configured listener.
	// If provided, Port is ignored and this listener is used for serving.
	Listener net.Listener

	// Logger is an optional custom logger. If nil, a default logger is used.
	Logger *zerolog.Logger

	// UnaryInterceptors is an optional list of gRPC unary server interceptors
	// to chain after the built-in TracingUnaryServerInterceptor.
	UnaryInterceptors []grpc.UnaryServerInterceptor

	// Web holds configuration for gRPC-Web and CORS support.
	Web WebConfig

	// Timeouts configures HTTP server timeouts.
	Timeouts *ServerTimeouts

	// MaxBatchSize is the per-plugin batch size limit for BatchCost RPC.
	// Values <= 0 default to DefaultMaxBatchSize. Values > MaxBatchSize are clamped.
	MaxBatchSize int

	// BatchWorkers controls fallback concurrency for BatchCost when the plugin
	// does not implement BatchCostHandler.
	// Values <= 0 default to DefaultBatchWorkers.
	BatchWorkers int

	// TypeRegistry is an optional declarative type mapping registry for the
	// ResolveResourceTypes RPC. When set and the plugin does not implement
	// ResolveResourceTypesProvider, the server delegates to the registry's
	// Resolve() method. When both are set, the interface takes precedence.
	TypeRegistry *TypeRegistry

	// MaxSourceTypes is the per-plugin source_types size limit for the
	// ResolveResourceTypes RPC. Values <= 0 default to DefaultMaxSourceTypes.
	// Values > MaxSourceTypes are clamped.
	MaxSourceTypes int

	// PrepareServe is an optional hook called by Serve before binding a listener
	// or announcing PORT=<n>. Non-serving CLI commands (info, manifest,
	// validate-config, refresh-data, dry-run) skip it so plugins can run them
	// before local data exists. Returning ErrDataMissing (directly or wrapped)
	// causes Run to exit with ExitDataMissing. Any other *ax.Error keeps its code,
	// exit status, and hints, unless a requested shutdown caused it, which exits 0.
	PrepareServe func(ctx context.Context) error

	// Commands holds the optional commands that a host can run on the plugin
	// binary, such as CommandRefreshData. Run registers a subcommand for each
	// entry and lists it in info. An unknown key or a nil function makes Run
	// fail with a validation error on every launch.
	Commands map[Command]CommandFunc

	// handshakeWriter receives the PORT=<n> announcement line. When nil,
	// announcePort writes to os.Stdout. Run() sets this to its stdout writer
	// so tests can capture the handshake without replacing os.Stdout.
	handshakeWriter io.Writer
}

// resolvePort determines the port to use with the following priority:
//  1. requested (set from --port flag via ParsePortFlag(), or explicitly configured in ServeConfig.Port)
//  2. FINFOCUS_PLUGIN_PORT env var (via GetPort(), with fallback to PULUMICOST_PLUGIN_PORT)
//  3. 0 (ephemeral port - OS assigns available port)
//
// Note: The generic PORT env var is NOT supported to avoid multi-plugin conflicts.
// When finfocus-core spawns multiple plugins (e.g., aws-public + aws-ce), each
// needs a unique port. Using --port flag allows the core to allocate distinct ports.
func resolvePort(requested int) int {
	if requested > 0 {
		return requested
	}
	// Use centralized GetPort() which reads FINFOCUS_PLUGIN_PORT with legacy fallback
	return GetPort()
}

func listenOnLoopback(ctx context.Context, port int) (net.Listener, *net.TCPAddr, error) {
	address := "127.0.0.1:0"
	if port > 0 {
		address = net.JoinHostPort("127.0.0.1", strconv.Itoa(port))
	}
	listener, err := (&net.ListenConfig{}).Listen(ctx, "tcp", address)
	if err != nil {
		return nil, nil, fmt.Errorf("failed to listen: %w", err)
	}

	tcpAddr, ok := listener.Addr().(*net.TCPAddr)
	if !ok {
		closeErr := listener.Close()
		if closeErr != nil {
			return nil, nil, errors.Join(
				errors.New("listener address is not TCP"),
				fmt.Errorf("closing listener: %w", closeErr),
			)
		}
		return nil, nil, errors.New("listener address is not TCP")
	}

	return listener, tcpAddr, nil
}

func announcePort(listener net.Listener, addr *net.TCPAddr, w io.Writer) error {
	if w == nil {
		w = os.Stdout
	}
	if _, err := fmt.Fprintf(w, "PORT=%d\n", addr.Port); err != nil {
		closeErr := listener.Close()
		if closeErr != nil {
			return errors.Join(
				fmt.Errorf("writing port: %w", err),
				fmt.Errorf("closing listener: %w", closeErr),
			)
		}
		return fmt.Errorf("writing port: %w", err)
	}
	return nil
}

// validateCORSConfig checks WebConfig for invalid CORS configurations.
// Returns an error if wildcard is mixed with specific origins or if AllowCredentials
// is used with wildcard origin (which is a security risk per MDN documentation).
func validateCORSConfig(web WebConfig) error {
	if !web.Enabled || len(web.AllowedOrigins) == 0 {
		return nil
	}

	// Check for wildcard mixed with specific origins (undefined behavior)
	hasWildcard := false
	hasSpecific := false
	for _, origin := range web.AllowedOrigins {
		if origin == "*" {
			hasWildcard = true
		} else {
			hasSpecific = true
		}
		// Early exit: once we've found both types, no need to continue scanning
		if hasWildcard && hasSpecific {
			return errors.New("AllowedOrigins cannot mix wildcard '*' with specific origins; " +
				"use either '*' alone or a list of specific origins")
		}
	}

	// AllowCredentials with wildcard origin is a security risk
	// See: https://developer.mozilla.org/en-US/docs/Web/HTTP/CORS/Errors/CORSNotSupportingCredentials
	if web.AllowCredentials && hasWildcard {
		return errors.New("AllowCredentials cannot be used with wildcard origin '*'; " +
			"specify explicit origins instead for security")
	}

	return nil
}

// Serve starts a network server for the provided plugin according to the ServeConfig.
//
// It validates PluginInfo and CORS configuration early, announces the chosen port on stdout,
// constructs the server instance, and selects either gRPC or Connect (gRPC-Web + Connect)
// serving mode based on the Web configuration.
//
// When config.Web.Enabled is false (default), it starts a standard gRPC server.
// When config.Web.Enabled is true, it starts a connect-go server that supports
// gRPC, gRPC-Web, and Connect protocols simultaneously on the same port.
//
// It uses config.Port when > 0; if config.Port is 0 it reads the FINFOCUS_PLUGIN_PORT
// environment variable and falls back to an ephemeral port when none is provided.
// It returns an error if configuration validation fails, a listener cannot be created
// or announced, or if the server fails while serving (including context cancellation).
func Serve(ctx context.Context, config ServeConfig) error {
	// Validate PluginInfo early (before acquiring resources like listeners)
	// This prevents resource leaks if validation fails (T020)
	if config.PluginInfo != nil {
		if valErr := config.PluginInfo.Validate(); valErr != nil {
			return fmt.Errorf("invalid PluginInfo in ServeConfig: %w", valErr)
		}
	}

	parseLimits, parseErr := configuredParseLimits(ctx, config)
	if parseErr != nil {
		return fmt.Errorf("invalid parser configuration: %w", parseErr)
	}

	// Validate CORS configuration early (before acquiring resources)
	if corsErr := validateCORSConfig(config.Web); corsErr != nil {
		return corsErr
	}

	// Run optional serve-only preparation hook before binding or announcing PORT=.
	if config.PrepareServe != nil {
		if prepErr := config.PrepareServe(ctx); prepErr != nil {
			return prepErr
		}
		// Do not announce a port for a server that is already shutting down.
		if ctxErr := ctx.Err(); ctxErr != nil {
			return ctxErr
		}
	}

	var listener net.Listener
	var tcpAddr *net.TCPAddr
	var err error

	if config.Listener != nil {
		listener = config.Listener
		var ok bool
		tcpAddr, ok = listener.Addr().(*net.TCPAddr)
		if !ok {
			return errors.New("provided listener address is not TCP")
		}
	} else {
		port := resolvePort(config.Port)
		listener, tcpAddr, err = listenOnLoopback(ctx, port)
		if err != nil {
			return err
		}
	}

	if announceErr := announcePort(listener, tcpAddr, config.handshakeWriter); announceErr != nil {
		return announceErr
	}

	// Create the core server that wraps the plugin (pluginInfo set at construction)
	server := NewServerWithOptions(config.Plugin, config.Registry, config.Logger, config.PluginInfo)
	server.maxBatchSize = resolveBatchSize(config.MaxBatchSize)
	server.batchWorkers = resolveBatchWorkers(config.BatchWorkers)
	server.setTypeRegistry(config.TypeRegistry,
		config.PluginInfo != nil && len(config.PluginInfo.Capabilities) > 0)
	server.maxSourceTypes = resolveSourceTypesLimit(config.MaxSourceTypes)
	warnInferredOnlyCapabilities(&server.logger, config.Plugin, config.PluginInfo)

	services := newOptionalServices(config.Plugin)
	services.parseLimits = parseLimits

	// Choose serving mode based on WebConfig
	if config.Web.Enabled {
		return serveConnect(ctx, listener, server, services, config)
	}
	return serveGRPC(ctx, listener, server, services, config)
}

// optionalServices holds the optional services a plugin implements beside
// CostSourceService; each field is nil when the plugin does not serve it.
type optionalServices struct {
	usage       UsageSourceProvider
	allocator   AllocatorProvider
	commitments ContractCommitmentProvider
	invoices    InvoiceDatasetProvider
	prices      SkuPriceProvider
	scorer      RecommendationScorerProvider
	parser      CostParseProvider
	parseLimits *ParseLimits
	lifecycle   SupportLifecycleSourceProvider
	licenses    LicenseEntitlementProvider
	vulns       VulnerabilitySourceProvider
	policies    PolicySourceProvider
	ownership   OwnershipSourceProvider
	unitMetrics UnitMetricSourceProvider
	scopedCost  ScopedCostSourceProvider
	costEvents  CostEventSourceProvider
}

func newOptionalServices(plugin Plugin) optionalServices {
	var services optionalServices
	services.usage, _ = plugin.(UsageSourceProvider)
	services.allocator, _ = plugin.(AllocatorProvider)
	services.commitments, _ = plugin.(ContractCommitmentProvider)
	services.invoices, _ = plugin.(InvoiceDatasetProvider)
	services.prices, _ = plugin.(SkuPriceProvider)
	services.scorer, _ = plugin.(RecommendationScorerProvider)
	services.parser, _ = plugin.(CostParseProvider)
	services.lifecycle, _ = plugin.(SupportLifecycleSourceProvider)
	services.licenses, _ = plugin.(LicenseEntitlementProvider)
	services.vulns, _ = plugin.(VulnerabilitySourceProvider)
	services.policies, _ = plugin.(PolicySourceProvider)
	services.ownership, _ = plugin.(OwnershipSourceProvider)
	services.unitMetrics, _ = plugin.(UnitMetricSourceProvider)
	services.scopedCost, _ = plugin.(ScopedCostSourceProvider)
	services.costEvents, _ = plugin.(CostEventSourceProvider)
	return services
}

func (s optionalServices) servesSupplemental() bool {
	return s.commitments != nil || s.invoices != nil || s.prices != nil
}

// registerConnect registers each optional service that is non-nil on server.
func (s optionalServices) registerConnect(server *connect.Server) {
	if s.parser != nil {
		pbcconnect.RegisterCostParseServiceHandler(
			server,
			&costParseConnectHandler{provider: s.parser, limits: s.parseLimits},
		)
	}
	if s.usage != nil {
		pbcconnect.RegisterUsageSourceServiceHandler(server, &usageSourceConnectHandler{provider: s.usage})
	}
	if s.allocator != nil {
		pbcconnect.RegisterAllocatorServiceHandler(server, &allocatorConnectHandler{provider: s.allocator})
	}
	if s.servesSupplemental() {
		pbcconnect.RegisterSupplementalDatasetServiceHandler(server,
			&supplementalConnectHandler{commitments: s.commitments, invoices: s.invoices, prices: s.prices})
	}
	if s.scorer != nil {
		pbcconnect.RegisterRecommendationScorerServiceHandler(
			server,
			&recommendationScorerConnectHandler{provider: s.scorer},
		)
	}
	if s.lifecycle != nil {
		pbcconnect.RegisterSupportLifecycleSourceServiceHandler(
			server,
			&supportLifecycleConnectHandler{provider: s.lifecycle},
		)
	}
	if s.licenses != nil {
		pbcconnect.RegisterLicenseEntitlementSourceServiceHandler(
			server,
			&licenseEntitlementConnectHandler{provider: s.licenses},
		)
	}
	if s.vulns != nil {
		pbcconnect.RegisterVulnerabilitySourceServiceHandler(
			server,
			&vulnerabilitySourceConnectHandler{provider: s.vulns},
		)
	}
	if s.policies != nil {
		pbcconnect.RegisterPolicySourceServiceHandler(server, &policySourceConnectHandler{provider: s.policies})
	}
	if s.ownership != nil {
		pbcconnect.RegisterOwnershipSourceServiceHandler(server, &ownershipSourceConnectHandler{provider: s.ownership})
	}
	if s.unitMetrics != nil {
		pbcconnect.RegisterUnitMetricSourceServiceHandler(
			server,
			&unitMetricSourceConnectHandler{provider: s.unitMetrics},
		)
	}
	if s.scopedCost != nil {
		pbcconnect.RegisterScopedCostSourceServiceHandler(
			server,
			&scopedCostSourceConnectHandler{provider: s.scopedCost},
		)
	}
	if s.costEvents != nil {
		pbcconnect.RegisterCostEventSourceServiceHandler(
			server,
			&costEventSourceConnectHandler{provider: s.costEvents},
		)
	}
}

// healthServiceNames lists CostSourceService and each optional service that is
// non-nil, for the Connect health checker.
func (s optionalServices) healthServiceNames() []string {
	names := []string{pbcconnect.CostSourceServiceName}
	if s.parser != nil {
		names = append(names, pbcconnect.CostParseServiceName)
	}
	if s.usage != nil {
		names = append(names, pbcconnect.UsageSourceServiceName)
	}
	if s.allocator != nil {
		names = append(names, pbcconnect.AllocatorServiceName)
	}
	if s.servesSupplemental() {
		names = append(names, pbcconnect.SupplementalDatasetServiceName)
	}
	if s.scorer != nil {
		names = append(names, pbcconnect.RecommendationScorerServiceName)
	}
	if s.lifecycle != nil {
		names = append(names, pbcconnect.SupportLifecycleSourceServiceName)
	}
	if s.licenses != nil {
		names = append(names, pbcconnect.LicenseEntitlementSourceServiceName)
	}
	if s.vulns != nil {
		names = append(names, pbcconnect.VulnerabilitySourceServiceName)
	}
	if s.policies != nil {
		names = append(names, pbcconnect.PolicySourceServiceName)
	}
	if s.ownership != nil {
		names = append(names, pbcconnect.OwnershipSourceServiceName)
	}
	if s.unitMetrics != nil {
		names = append(names, pbcconnect.UnitMetricSourceServiceName)
	}
	if s.scopedCost != nil {
		names = append(names, pbcconnect.ScopedCostSourceServiceName)
	}
	if s.costEvents != nil {
		names = append(names, pbcconnect.CostEventSourceServiceName)
	}
	return names
}

// serveGRPC starts a standard gRPC server (legacy mode). It registers the
// CostSource service and each optional service in services that is non-nil;
// the interceptor chain applies to all of them.
func serveGRPC(
	ctx context.Context, listener net.Listener, server *Server, services optionalServices, config ServeConfig,
) error {
	// Build interceptor chain: tracing first, then user interceptors
	// Credential headers are read inside TracingUnaryServerInterceptorWithLogger
	// from the metadata copy it already made. A separate interceptor would call
	// metadata.FromIncomingContext again and copy every header on every call.
	interceptors := make([]grpc.UnaryServerInterceptor, 0, 1+len(config.UnaryInterceptors))
	interceptors = append(interceptors, TracingUnaryServerInterceptorWithLogger(server.logger))
	interceptors = append(interceptors, config.UnaryInterceptors...)

	// Create and register server with interceptor chain
	serverOptions := []grpc.ServerOption{grpc.ChainUnaryInterceptor(interceptors...)}
	if services.parser != nil {
		serverOptions = append(
			serverOptions,
			grpc.ForceServerCodecV2(&parseGRPCCodec{CodecV2: encoding.GetCodecV2("proto")}),
		)
	}
	grpcServer := grpc.NewServer(serverOptions...)
	pbc.RegisterCostSourceServiceServer(grpcServer, server)
	if services.parser != nil {
		pbc.RegisterCostParseServiceServer(
			grpcServer,
			&costParseGRPCServer{provider: services.parser, limits: services.parseLimits},
		)
	}
	if services.usage != nil {
		pbc.RegisterUsageSourceServiceServer(grpcServer, &usageSourceGRPCServer{provider: services.usage})
	}
	if services.allocator != nil {
		pbc.RegisterAllocatorServiceServer(grpcServer, &allocatorGRPCServer{provider: services.allocator})
	}
	if services.servesSupplemental() {
		pbc.RegisterSupplementalDatasetServiceServer(grpcServer, &supplementalGRPCServer{
			commitments: services.commitments, invoices: services.invoices, prices: services.prices,
		})
	}
	if services.scorer != nil {
		pbc.RegisterRecommendationScorerServiceServer(grpcServer,
			&recommendationScorerGRPCServer{provider: services.scorer})
	}
	if services.lifecycle != nil {
		pbc.RegisterSupportLifecycleSourceServiceServer(grpcServer,
			&supportLifecycleGRPCServer{provider: services.lifecycle})
	}
	if services.licenses != nil {
		pbc.RegisterLicenseEntitlementSourceServiceServer(grpcServer,
			&licenseEntitlementGRPCServer{provider: services.licenses})
	}
	if services.vulns != nil {
		pbc.RegisterVulnerabilitySourceServiceServer(grpcServer,
			&vulnerabilitySourceGRPCServer{provider: services.vulns})
	}
	if services.policies != nil {
		pbc.RegisterPolicySourceServiceServer(grpcServer, &policySourceGRPCServer{provider: services.policies})
	}
	if services.ownership != nil {
		pbc.RegisterOwnershipSourceServiceServer(grpcServer, &ownershipSourceGRPCServer{provider: services.ownership})
	}
	if services.unitMetrics != nil {
		pbc.RegisterUnitMetricSourceServiceServer(
			grpcServer,
			&unitMetricSourceGRPCServer{provider: services.unitMetrics},
		)
	}
	if services.scopedCost != nil {
		pbc.RegisterScopedCostSourceServiceServer(
			grpcServer,
			&scopedCostSourceGRPCServer{provider: services.scopedCost},
		)
	}
	if services.costEvents != nil {
		pbc.RegisterCostEventSourceServiceServer(
			grpcServer,
			&costEventSourceGRPCServer{provider: services.costEvents},
		)
	}
	reflection.Register(grpcServer)

	// Create channels for goroutine coordination
	shutdownComplete := make(chan struct{})
	serverDone := make(chan struct{})

	// Handle context cancellation with proper synchronization
	go func() {
		defer close(shutdownComplete)
		select {
		case <-ctx.Done():
			grpcServer.GracefulStop()
		case <-serverDone:
			// Server already stopped, no need to shut down
			return
		}
	}()

	// Start serving
	err := grpcServer.Serve(listener)
	close(serverDone)

	// Wait for shutdown goroutine to complete (prevents goroutine leak)
	<-shutdownComplete

	if err != nil {
		if ctx.Err() != nil {
			return ctx.Err()
		}
		return err
	}
	return nil
}

// serveConnect starts an HTTP server that exposes the plugin over Connect, gRPC-Web, and gRPC
// (using cleartext HTTP/2).
// It registers the CostSource service, each optional service in services that is non-nil (UsageSource,
// Allocator, SupplementalDataset), and the gRPC health service, optionally exposes a /healthz endpoint,
// applies CORS when configured, enforces a 1MB request payload limit, and uses the provided timeouts.
// The server shuts down gracefully when ctx is canceled.
// It returns ctx.Err() if shutdown was initiated by the provided context, or the underlying serve error otherwise.
func serveConnect(
	ctx context.Context, listener net.Listener, server *Server, services optionalServices, config ServeConfig,
) error {
	// Credential headers are copied by middleware below, not by a Connect interceptor.
	connectServer := connect.NewServer(traceServerInterceptor(server.logger))
	pbcconnect.RegisterCostSourceServiceHandler(connectServer, NewConnectHandler(server))
	services.registerConnect(connectServer)

	// Detect HealthChecker from plugin
	var customChecker HealthChecker
	if hc, ok := server.plugin.(HealthChecker); ok {
		customChecker = hc
	}

	// Register gRPC health check service (grpc.health.v1.Health/Check)
	// This provides standard gRPC health checking protocol support
	// Report CostSourceService, and each optional service when served, as serving
	grpchealth.Register(connectServer, grpchealth.NewStaticChecker(services.healthServiceNames()...))

	mux := http.NewServeMux()
	connecthttp.Mount(mux, connectServer, parseProcedureOptions())

	// Add simple HTTP health endpoint if enabled
	if config.Web.EnableHealthEndpoint {
		mux.Handle("/healthz", HealthHandler(customChecker))
	}

	// Copy per-request credential headers onto the request context before handlers.
	finalHandler := traceContextMiddleware(credentialContextMiddleware(mux))
	if len(config.Web.AllowedOrigins) > 0 {
		finalHandler = corsMiddleware(finalHandler, config.Web)
	}

	// Apply payload size limit (1MB) to prevent DoS
	finalHandler = payloadLimitMiddleware(finalHandler, maxPayloadSize)

	// Resolve timeouts with defaults
	timeouts := DefaultServerTimeouts()
	if config.Timeouts != nil {
		timeouts = config.Timeouts.applyDefaults()
	}

	// Accept HTTP/1.1 (Connect, gRPC-Web) and cleartext HTTP/2 (gRPC) on the same
	// listener, replacing the deprecated golang.org/x/net/http2/h2c wrapper.
	protocols := new(http.Protocols)
	protocols.SetHTTP1(true)
	protocols.SetUnencryptedHTTP2(true)

	// Create HTTP server with timeouts and limits to prevent DoS attacks
	httpServer := &http.Server{
		Handler:           finalHandler,
		Protocols:         protocols,
		ReadHeaderTimeout: timeouts.ReadHeaderTimeout,
		ReadTimeout:       timeouts.ReadTimeout,
		WriteTimeout:      timeouts.WriteTimeout,
		IdleTimeout:       timeouts.IdleTimeout,
		MaxHeaderBytes:    DefaultMaxHeaderBytes,
	}

	// Create channels for goroutine coordination
	shutdownComplete := make(chan struct{})
	serverDone := make(chan struct{})

	// Handle context cancellation with proper synchronization
	//nolint:gosec // G118: parent ctx is cancelled; fresh context needed for graceful shutdown
	go func() {
		defer close(shutdownComplete)
		select {
		case <-ctx.Done():
			shutdownCtx, cancel := context.WithTimeout(context.Background(), timeouts.ShutdownTimeout)
			defer cancel()
			_ = httpServer.Shutdown(shutdownCtx)
		case <-serverDone:
			// Server already stopped, no need to shut down
			return
		}
	}()

	// Start serving
	err := httpServer.Serve(listener)
	close(serverDone)

	// Wait for shutdown goroutine to complete (prevents goroutine leak)
	<-shutdownComplete

	if err != nil && err != http.ErrServerClosed {
		if ctx.Err() != nil {
			return ctx.Err()
		}
		return err
	}
	return nil
}

// resolveHeaderValue computes the header value based on nil/empty/populated semantics.
// If headers is nil, defaultValue is returned. If headers is an empty slice, the empty
// string is returned. Otherwise the slice elements are joined with ", ".
func resolveHeaderValue(headers []string, defaultValue string) string {
	if headers == nil {
		return defaultValue
	}
	if len(headers) == 0 {
		return ""
	}
	return strings.Join(headers, ", ")
}

// payloadLimitMiddleware wraps next and limits the size of the incoming request body.
// It first performs an early Content-Length check to reject obviously oversized requests
// without reading any data, then replaces r.Body with an http.MaxBytesReader that enforces
// the maxBytes limit for requests where Content-Length is missing, malformed, or incorrect.
func payloadLimitMiddleware(next http.Handler, maxBytes int64) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Early Content-Length check to reject oversized requests without reading data.
		// This is more efficient than streaming data only to reject it later.
		if contentLength := r.Header.Get("Content-Length"); contentLength != "" {
			if length, err := strconv.ParseInt(contentLength, 10, 64); err == nil && length > maxBytes {
				http.Error(w, "payload too large", http.StatusRequestEntityTooLarge)
				return
			}
		}
		// Fallback: http.MaxBytesReader handles missing/incorrect Content-Length headers
		r.Body = http.MaxBytesReader(w, r.Body, maxBytes)
		next.ServeHTTP(w, r)
	})
}

// corsMiddleware adds CORS headers to responses based on the provided WebConfig.
// It handles the Origin, Access-Control-Allow-Origin, Access-Control-Allow-Methods,
// Access-Control-Allow-Headers, Access-Control-Expose-Headers, Access-Control-Max-Age, and
// Access-Control-Allow-Credentials headers. It responds to preflight OPTIONS requests
// with HTTP 204 No Content.
func corsMiddleware(next http.Handler, webConfig WebConfig) http.Handler {
	// Pre-compute header values ONCE at middleware construction time (not per-request).
	// This avoids allocations from strings.Join on every HTTP request.
	allowedHeadersValue := resolveHeaderValue(webConfig.AllowedHeaders, DefaultAllowedHeaders)
	exposedHeadersValue := resolveHeaderValue(webConfig.ExposedHeaders, DefaultExposedHeaders)

	// Pre-compute max-age value (use default if not configured)
	maxAge := DefaultMaxAge
	if webConfig.MaxAge != nil {
		maxAge = *webConfig.MaxAge
	}
	maxAgeValue := strconv.Itoa(maxAge)

	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Always set Vary: Origin when CORS is configured to prevent cache pollution.
		// This tells caches that the response varies based on the Origin header,
		// even when no CORS headers are added (e.g., when origin is not allowed).
		w.Header().Set("Vary", "Origin")

		origin := r.Header.Get("Origin")
		if origin == "" {
			next.ServeHTTP(w, r)
			return
		}

		// Check if origin is allowed
		allowed := false
		for _, o := range webConfig.AllowedOrigins {
			if o == "*" || o == origin {
				allowed = true
				break
			}
		}

		if !allowed {
			next.ServeHTTP(w, r)
			return
		}

		// Set CORS headers (using pre-computed values for zero allocation)
		w.Header().Set("Access-Control-Allow-Origin", origin)
		w.Header().Set("Access-Control-Allow-Methods", "POST, GET, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", allowedHeadersValue)
		w.Header().Set("Access-Control-Expose-Headers", exposedHeadersValue)

		if webConfig.AllowCredentials {
			w.Header().Set("Access-Control-Allow-Credentials", "true")
		}

		// Handle preflight
		if r.Method == http.MethodOptions {
			w.Header().Set("Access-Control-Max-Age", maxAgeValue)
			w.WriteHeader(http.StatusNoContent)
			return
		}

		next.ServeHTTP(w, r)
	})
}
