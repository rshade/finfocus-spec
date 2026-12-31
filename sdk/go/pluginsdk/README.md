# pluginsdk - FinFocus Plugin Development SDK

The `pluginsdk` package provides a comprehensive development SDK for building FinFocus plugins. It includes
the core plugin interface, helper utilities for cost calculations, structured logging with zerolog, and testing
utilities for plugin development.

## Table of Contents

- [Installation](#installation)
- [Quick Start](#quick-start)
- [CLI Surface (ax-go)](#cli-surface-ax-go)
- [Server Configuration](#server-configuration)
- [Multi-Protocol Support](#multi-protocol-support-grpc-grpc-web-connect)
- [Go Client SDK](#go-client-sdk)
- [Plugin Info (GetPluginInfo RPC)](#plugin-info-getplugininfo-rpc)
- [Per-Request Credentials](#per-request-credentials)
- [Environment Variables](#environment-variables)
- [Core Components](#core-components)
- [Structured Logging](#structured-logging)
- [Prometheus Metrics](#prometheus-metrics)
- [Testing Utilities](#testing-utilities)
- [Error Helpers](#error-helpers)
- [Cost Breakdown Helpers](#cost-breakdown-helpers-cost_breakdown)
- [Price Option Helpers](#price-option-helpers-price_options)
- [Pagination Helpers](#pagination-helpers)
- [FOCUS 1.2 Cost Records](#focus-12-cost-records)
- [FOCUS 1.3 Extensions](#focus-13-extensions)
- [FOCUS 1.4 Cost and Usage Columns](#focus-14-cost-and-usage-columns)
- [FOCUS 1.5 Cost and Usage Columns](#focus-15-cost-and-usage-columns)
- [Contract Commitment Dataset](#contract-commitment-dataset-focus-13)
- [Serving Contract Commitments](#serving-contract-commitments-supplementaldatasetservice)
- [Serving Invoice Datasets](#serving-invoice-datasets-supplementaldatasetservice)
- [Manifest Management](#manifest-management)
- [Property Mapping](#property-mapping-mapping-subpackage)
- [Dry Run Mode](#dry-run-mode)
- [Thread Safety](#thread-safety)
- [Rate Limiting](#rate-limiting)
- [Performance Tuning](#performance-tuning)
- [CORS Configuration](#cors-configuration)
- [Migration](#migration-from-finfocus-core)
- [API Reference](#api-reference)

## Installation

```go
import "github.com/rshade/finfocus-spec/sdk/go/pluginsdk"
```

## Quick Start

The simplest possible plugin implementation. `Run()` gives every plugin binary
`--version`, `--help`, `dry-run`, and structured JSON errors with no extra CLI
code. Host launches (`--port` or no args) still print only `PORT=<n>` on stdout.

```go
package main

import (
    "context"
    "os"

    "github.com/rshade/finfocus-spec/sdk/go/pluginsdk"
    pbc "github.com/rshade/finfocus-spec/sdk/go/proto/finfocus/v1"
)

// MyPlugin implements the pluginsdk.Plugin interface.
type MyPlugin struct{}

func (p *MyPlugin) Name() string {
    return "my-cost-plugin"
}

func (p *MyPlugin) GetProjectedCost(
    ctx context.Context,
    req *pbc.GetProjectedCostRequest,
) (*pbc.GetProjectedCostResponse, error) {
    // Implement projected cost calculation
    return &pbc.GetProjectedCostResponse{}, nil
}

func (p *MyPlugin) GetActualCost(
    ctx context.Context,
    req *pbc.GetActualCostRequest,
) (*pbc.GetActualCostResponse, error) {
    // Implement actual cost retrieval
    return &pbc.GetActualCostResponse{}, nil
}

func (p *MyPlugin) GetPricingSpec(
    ctx context.Context,
    req *pbc.GetPricingSpecRequest,
) (*pbc.GetPricingSpecResponse, error) {
    // Implement pricing spec lookup
    return &pbc.GetPricingSpecResponse{}, nil
}

func (p *MyPlugin) EstimateCost(
    ctx context.Context,
    req *pbc.EstimateCostRequest,
) (*pbc.EstimateCostResponse, error) {
    // Implement cost estimation
    return &pbc.EstimateCostResponse{}, nil
}

func main() {
    os.Exit(pluginsdk.Run(pluginsdk.ServeConfig{
        Plugin:     &MyPlugin{},
        PluginInfo: pluginsdk.NewPluginInfo("my-cost-plugin", "v1.0.0"),
    }))
}
```

## CLI Surface (ax-go)

`pluginsdk.Run()` wraps [ax-go](https://github.com/rshade/ax-go) v0.6.0 so plugin
binaries share the same agent-safety conventions as the `finfocus` host CLI.

| Invocation | Behavior |
| --- | --- |
| `myplugin` / `myplugin --port 50051` / `myplugin serve --port 50051` | Handshake path: starts gRPC via `Serve()`, stdout is `PORT=<n>` only |
| `myplugin --help` / `myplugin --version` | Cobra/ax help and version |
| `myplugin manifest --author "Ada" --description "Estimates cost" --installation-method binary` | Writes a canonical plugin manifest to stdout, or to `--output` |
| `myplugin info` | Prints reported name, capabilities, and settings. Secret defaults are omitted |
| `myplugin validate-config` | Checks advertised settings against the environment. Values are not printed |
| `myplugin refresh-data` | Downloads or refreshes local data. Registered only when `ServeConfig.Commands` has `CommandRefreshData` |
| `myplugin dry-run --provider aws --resource-type ec2 --format=json` | In-process `DryRunHandler`; prints an `ax.Envelope` on stdout |
| `myplugin __schema` | ax-go command schema for agents |
| Unknown commands / invalid flags | `ax.Error` JSON envelope on stderr, never on stdout |

The handshake path is **outside** `ax.Execute`, matching `finfocus`'s Pulumi
analyzer serve path: flag-mounting and mode resolution must not write to stdout
when the host is parsing `PORT=<n>`.

`ServeConfig.Logger` remains `*zerolog.Logger`. gRPC trace-ID metadata
(`x-finfocus-trace-id`) is unchanged; ax-go logging applies only to the CLI
process, not per-RPC propagation.

### Plugins that need local data

Set `ServeConfig.PrepareServe` to load data that serving needs. It runs before the port is bound, and
the other commands skip it. Return `pluginsdk.ErrDataMissing` when the data has not been downloaded
yet: `Run` then exits with `pluginsdk.ExitDataMissing` (`10`) and prints no `PORT=` line, so the host
knows to run `refresh-data` and start the plugin again. See
[Plugin commands](../../../docs/plugin-commands.md#init-contract-and-exitdatamissing) for the full
contract.

### Binary size

The root `ax` package (needed for `ax.Execute`) links Cobra and the OTel SDK.
Isolated `ax-go/logging` is much smaller but does not provide the CLI shell.
Plugin authors who only need `Serve()` as a library should keep calling
`Serve()` directly.

### Migrating existing plugins

`flag.Parse()` + `ParsePortFlag()` + `Serve()` still works. Prefer `Run()`:

```go
// Before
flag.Parse()
if err := pluginsdk.Serve(ctx, pluginsdk.ServeConfig{
    Plugin: &MyPlugin{},
    Port:   pluginsdk.ParsePortFlag(),
}); err != nil && !errors.Is(err, context.Canceled) {
    log.Fatal(err)
}

// After
os.Exit(pluginsdk.Run(pluginsdk.ServeConfig{
    Plugin:     &MyPlugin{},
    PluginInfo: pluginsdk.NewPluginInfo("my-plugin", "v1.0.0"),
}))
```

`ParsePortFlag()` is kept for that legacy `main()`. `Run()` parses `--port`
itself and does not require `flag.Parse()`.

`Serve()` is unchanged for tests and programmatic hosts: inject
`ServeConfig.Listener` and cancel the context to stop.

## Server Configuration

The `pluginsdk.Serve()` function starts the plugin gRPC (or Connect) server.
Plugin binaries should call `Run()`, which invokes `Serve()` on the handshake
path. Tests and custom process managers may call `Serve()` directly.

### Function Signature

```go
func Serve(ctx context.Context, config ServeConfig) error
```

`Serve` starts the gRPC server and blocks until the context is canceled or a fatal error occurs. It automatically handles:

- Port resolution (flag, env var, or ephemeral)
- Graceful shutdown on context cancellation
- Trace ID propagation
- Port announcement to stdout (`PORT=<port>`)

### ServeConfig

Configuration for the server is provided via the `ServeConfig` struct:

```go
type ServeConfig struct {
    // Required: The plugin implementation
    Plugin Plugin

    // Optional: TCP port to listen on.
    // If 0, uses FINFOCUS_PLUGIN_PORT env var or an ephemeral port.
    Port int

    // Optional: Registry for looking up plugins (used for Supports validation).
    // If nil, Supports skips provider/region validation and delegates
    // directly to the plugin's Supports method.
    Registry RegistryLookup

    // Optional: Custom logger.
    // If nil, a default stderr logger is used.
    Logger *zerolog.Logger

    // Optional: Additional gRPC unary interceptors.
    // Chained after the built-in tracing interceptor.
    UnaryInterceptors []grpc.UnaryServerInterceptor

    // Optional: Max resources accepted by BatchCost.
    // Defaults to 100; hard-clamped to 1000.
    MaxBatchSize int

    // Optional: Fallback worker count for BatchCost when plugin does not
    // implement BatchCostHandler.
    // Defaults to 10. Non-positive values (<= 0) reset to 10.
    // Positive values above 50 are clamped to 50.
    BatchWorkers int
}
```

### Port Resolution

The server port is determined with the following priority:

1. **Explicit configuration**: `ServeConfig.Port` (if > 0)
2. **Environment variable**: `FINFOCUS_PLUGIN_PORT` (if set)
3. **Ephemeral port**: The OS assigns an available port (if both above are 0/unset)

The generic `PORT` environment variable is **not supported** to avoid conflicts when multiple plugins run on the same machine.

### Port Announcement

Upon starting, the server prints the selected port to stdout in the format:

```text
PORT=50051
```

This allows the parent process (e.g., finfocus-core) to discover the ephemeral port.

### ParsePortFlag

The `pluginsdk` package still provides a helper for the stdlib `--port` flag used by
legacy `main()` functions that call `Serve()` themselves:

```go
// Returns value of --port flag (or 0 if not set)
port := pluginsdk.ParsePortFlag()
```

**Important**: You MUST call `flag.Parse()` before calling `pluginsdk.ParsePortFlag()`.
`Run()` parses `--port` itself and does not use this helper.

### Configuration Examples

**Using the `--port` flag:**

```bash
./my-plugin --port 50051
```

**Using Environment Variable:**

```bash
export FINFOCUS_PLUGIN_PORT=50052
./my-plugin
```

**Using Ephemeral Port:**

```bash
./my-plugin
# Output: PORT=54321
```

### Multi-Plugin Orchestration

When running multiple plugins on the same host (e.g., orchestrated by `finfocus-core`),
you must avoid port conflicts. This is why the generic `PORT` environment variable is **not supported**.

Instead, assign unique ports using the `--port` flag or let the OS assign ephemeral ports:

```bash
# Plugin 1 (AWS)
./aws-plugin --port 50051 &

# Plugin 2 (Azure)
./azure-plugin --port 50052 &
```

Or using ephemeral ports (recommended for dynamic orchestration):

```bash
# Plugins report their ports to stdout
./aws-plugin    # Output: PORT=43291
./azure-plugin  # Output: PORT=39102
```

### Graceful Shutdown

The `Serve()` function monitors the provided `context.Context`. When the context is canceled (e.g., via SIGINT/SIGTERM handling):

1. The server stops accepting new connections.
2. `grpcServer.GracefulStop()` is called.
3. Existing RPCs are allowed to complete.
4. The function returns `context.Canceled` (or the cancellation error).

This behavior ensures no in-flight requests are dropped during rolling updates or shutdown.

## Multi-Protocol Support (gRPC, gRPC-Web, Connect)

The SDK supports serving plugins over multiple protocols simultaneously using the
[Connect](https://connectrpc.com/) framework:

| Protocol     | Use Case                   | Client Support                    |
| ------------ | -------------------------- | --------------------------------- |
| **gRPC**     | Server-to-server (HTTP/2)  | All gRPC clients                  |
| **gRPC-Web** | Browser clients (HTTP/1.1) | grpc-web, @connectrpc/connect-web |
| **Connect**  | Simple JSON over HTTP      | fetch(), curl, any HTTP client    |

### Enabling Web Support

To enable browser access (gRPC-Web and Connect protocols), set `Web.Enabled = true` in your server config:

```go
err := pluginsdk.Serve(ctx, pluginsdk.ServeConfig{
    Plugin: &MyPlugin{},
    Port:   8080,
    Web: pluginsdk.WebConfig{
        Enabled:              true,              // Enable web protocols
        AllowedOrigins:       []string{"*"},     // CORS origins (use specific domains in production)
        AllowCredentials:     true,              // Allow cookies/auth headers
        EnableHealthEndpoint: true,              // Add /healthz endpoint
    },
})
```

### WebConfig Options

| Field                  | Type       | Default | Description                                    |
| ---------------------- | ---------- | ------- | ---------------------------------------------- |
| `Enabled`              | `bool`     | `false` | Enable Connect/gRPC-Web protocols              |
| `AllowedOrigins`       | `[]string` | `nil`   | CORS allowed origins (empty = no CORS headers) |
| `AllowCredentials`     | `bool`     | `false` | Include credentials in CORS                    |
| `EnableHealthEndpoint` | `bool`     | `false` | Add `/healthz` health check endpoint           |
| `AllowedHeaders`       | `[]string` | `nil`   | Custom allowed headers (nil = defaults)        |
| `ExposedHeaders`       | `[]string` | `nil`   | Custom exposed headers (nil = defaults)        |

### Builder Pattern

Use the fluent builder for configuration:

```go
cfg := pluginsdk.DefaultWebConfig().
    WithWebEnabled(true).
    WithAllowedOrigins([]string{"https://app.example.com"}).
    WithAllowCredentials(true).
    WithHealthEndpoint(true).
    WithAllowedHeaders([]string{"Content-Type", "Authorization"}).
    WithExposedHeaders([]string{"X-Request-ID"})
```

### Calling from Browsers

With `Web.Enabled = true`, you can call your plugin using simple `fetch()`:

```javascript
// Get plugin name
const response = await fetch(
  "http://localhost:8080/finfocus.v1.CostSourceService/Name",
  {
    method: "POST",
    headers: { "Content-Type": "application/json" },
    body: JSON.stringify({}),
  },
);
const data = await response.json();
console.log(data.name); // "my-cost-plugin"
```

### Calling with curl

```bash
# Get plugin name
curl -X POST http://localhost:8080/finfocus.v1.CostSourceService/Name \
  -H "Content-Type: application/json" \
  -d '{}'

# Estimate cost
curl -X POST http://localhost:8080/finfocus.v1.CostSourceService/EstimateCost \
  -H "Content-Type: application/json" \
  -d '{"resource_type": "aws:ec2/instance:Instance"}'
```

### Legacy Mode

When `Web.Enabled = false` (default), the server uses pure gRPC over HTTP/2. This is suitable for:

- Server-to-server communication with gRPC clients
- Environments requiring binary protobuf only
- Maximum performance (no HTTP/1.1 overhead)

## Go Client SDK

The SDK provides a convenient Go client for communicating with FinFocus plugins:

### Quick Start

```go
import "github.com/rshade/finfocus-spec/sdk/go/pluginsdk"

// Create client using Connect protocol (recommended)
client := pluginsdk.NewConnectClient("http://localhost:8080")

// Get plugin name
name, err := client.Name(ctx)
if err != nil {
    log.Fatal(err)
}
fmt.Println("Plugin:", name)

// Estimate cost
resp, err := client.EstimateCost(ctx, &pbc.EstimateCostRequest{
    ResourceType: "aws:ec2/instance:Instance",
})
fmt.Printf("Monthly cost: %s %.2f\n", resp.Currency, resp.CostMonthly)
```

### Protocol Selection

Create clients using different protocols:

```go
// Connect protocol (JSON over HTTP, best browser compatibility)
client := pluginsdk.NewConnectClient("http://localhost:8080")

// gRPC protocol (HTTP/2, best for server-to-server)
client := pluginsdk.NewGRPCClient("http://localhost:8080")

// gRPC-Web protocol (HTTP/1.1 compatible gRPC)
client := pluginsdk.NewGRPCWebClient("http://localhost:8080")
```

### Client Configuration

For advanced configuration:

```go
import (
    "net/http"
    "time"
    "github.com/rshade/finfocus-spec/sdk/go/pluginsdk"
)

cfg := pluginsdk.ClientConfig{
    BaseURL:  "http://localhost:8080",
    Protocol: pluginsdk.ProtocolConnect,
    HTTPClient: &http.Client{
        Timeout: 60 * time.Second,
    },
}
client := pluginsdk.NewClient(cfg)
```

### Available Methods

| Method                                    | Description                             |
| ----------------------------------------- | --------------------------------------- |
| `Name(ctx)`                               | Get plugin name                         |
| `Supports(ctx, resource)`                 | Check resource support                  |
| `SupportsFor(ctx, resource, capability)`  | Check support for one capability        |
| `SupportsResourceType(ctx, resourceType)` | Convenience for checking by type string |
| `EstimateCost(ctx, req)`                  | Estimate monthly cost                   |
| `GetActualCost(ctx, req)`                 | Get historical cost data                |
| `GetProjectedCost(ctx, req)`              | Get projected cost                      |
| `GetPricingSpec(ctx, req)`                | Get pricing specification               |
| `GetRecommendations(ctx, req)`            | Get cost recommendations                |
| `DismissRecommendation(ctx, req)`         | Dismiss a recommendation                |
| `GetRecommendationHistory(ctx, req)`      | Retrieve plugin lifecycle history       |
| `GetBudgets(ctx, req)`                    | Get budget information                  |
| `GetPluginInfo(ctx, req)`                 | Get plugin metadata                     |
| `DryRun(ctx, req)`                        | Inspect field mapping without cost data |
| `ResolveResourceTypes(ctx, req)`          | Resolve caller source types             |
| `GetCarbonEmissions(ctx, req)`            | Get one page of historical emissions    |
| `IterateRecommendations(ctx, req)`        | Walk every recommendations page         |
| `IterateCarbonEmissions(ctx, req)`        | Walk every historical emissions page    |
| `UsageSource()` and the other accessors   | Call the other ten plugin services      |
| `Inner()`                                 | Access underlying connect client        |

`GetPluginInfo`, `DryRun`, `ResolveResourceTypes`, and `GetCarbonEmissions` use the same
timeout, protocol, credential headers, and error wrapping as the methods above. A nil request
fails before the client dials.

### Other services and page walks

`UsageSource`, `Allocator`, `SupplementalDataset`, `RecommendationScorer`, `CostParse`,
`SupportLifecycleSource`, `LicenseEntitlementSource`, `VulnerabilitySource`, `PolicySource`, and
`CostEventSource` each return a typed client on this same transport. `IterateRecommendations` and
`IterateCarbonEmissions` send the caller's page size unchanged. The supplemental, license, and cost
event iterators send a zero page size as `DefaultPageSize` (50). Tokens stay opaque strings. A
repeated next token stops the walk with `ErrRepeatedPageToken`, and the caller's request stays
unchanged. The iterator returns an error after ten consecutive empty pages with continuation
tokens. The guide is [Go client](../../../docs/go-client.md).

### Using the Raw Connect Client

For advanced use cases, access the underlying connect-generated client:

```go
import (
    pbc "github.com/rshade/finfocus-spec/sdk/go/proto/finfocus/v1"
    "google.golang.org/protobuf/types/known/structpb"
)

inner := client.Inner()

// Attributes is a protobuf Struct, not a Go map
attrs, _ := structpb.NewStruct(map[string]any{
    "instanceType": "t3.micro",
    "region":       "us-east-1",
})

resp, err := inner.EstimateCost(ctx, &pbc.EstimateCostRequest{
    ResourceType: "aws:ec2/instance:Instance",
    Attributes:   attrs,
})
```

#### Example: Signal Handling

```go
ctx, cancel := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
defer cancel()

if err := pluginsdk.Serve(ctx, config); err != nil {
    // ...
}
```

### Error Handling

`Serve()` may return the following errors:

- **"failed to listen: address already in use"**: The configured port is taken.
- **"failed to listen: permission denied"**: The process lacks permission to bind to the port (e.g., ports < 1024).
- **context.Canceled**: The server shut down gracefully due to context cancellation.

**Common Mistake**: Calling `ParsePortFlag()` before `flag.Parse()` will always return 0,
causing the server to use an ephemeral port (or env var) unexpectedly. Always call `flag.Parse()` first
when using the legacy `main()`. New binaries should call `Run()` instead, which parses `--port` itself.

## Plugin Info (GetPluginInfo RPC)

The `GetPluginInfo` RPC allows the Core System to retrieve metadata about the plugin, including its
version, the spec version it was compiled against, and supported providers.

### Configuration via ServeConfig

The simplest way to support `GetPluginInfo` is to provide the `PluginInfo` struct in your
`ServeConfig`. The `Serve` function will automatically handle the RPC using this data.

```go
config := pluginsdk.ServeConfig{
    Plugin: &MyPlugin{},
    // Metadata for GetPluginInfo RPC
    PluginInfo: &pluginsdk.PluginInfo{
        Name:        "aws-cost-plugin",
        Version:     "1.2.0",
        SpecVersion: pluginsdk.SpecVersion,
        Providers:   []string{"aws"},
        Metadata: map[string]string{
            "build_hash": "abc1234",
        },
    },
}
```

### Settings

`WithSettings` clones each entry. Declaration order is the response order. The host reads
`GetPluginInfoResponse.settings` and injects each value under `env`. An empty `default_value`
means no default. `secret` tells the host to keep the value off screens and logs. Put neither
setting keys nor secret values in `Metadata`. An empty list means no settings. `PluginInfo.Validate`
rejects a malformed list, and `Serve` returns that error before it listens. A `PluginInfoProvider`
that returns a malformed list fails the RPC with `codes.Internal` and the message
`plugin settings are invalid`.

```go
info := pluginsdk.NewPluginInfo("jev", "v1.0.0",
    pluginsdk.WithSettings(
        &pbc.PluginSetting{
            Key:      "api_key",
            Type:     pbc.PluginSettingType_PLUGIN_SETTING_TYPE_STRING,
            Required: true,
            Secret:   true,
            Env:      "TYPESAFE_API_KEY",
        },
        &pbc.PluginSetting{
            Key:          "timeout",
            Type:         pbc.PluginSettingType_PLUGIN_SETTING_TYPE_DURATION,
            DefaultValue: "30s",
            Env:          "JEV_TIMEOUT",
        },
    ),
)
```

### Supported Resources

`WithSupportedResourceTypes(provider, patterns...)` appends resource-type patterns for one cloud.
`WithSupportedBillingModes` and `WithSupportedRegions` replace that one dimension; an empty list
clears it. `WithSupportedResources(map)` sets the whole map. Each option copies what it is given.
The host reads `GetPluginInfoResponse.supported_resources` as a pre-filter hint. It skips the
plugin only when the map has a key for the resource's cloud and the type misses, or a non-empty
`regions` or `billing_modes` list excludes the region or billing mode the host asked about. An
omitted region or billing mode does not exclude the plugin, and an empty list is no hint for that
dimension. `Supports` stays final. Resource types match the descriptor's `resource_type` as sent;
`*` matches any run including `/` and `:`, `?` matches one character. Regions and billing modes
match exactly, with no globs. `PluginInfo.Validate` rejects a malformed list with
`ErrInvalidSupportedResources` (unknown or unlisted cloud, a cloud with no entries or more than
`MaxSupportedResourceTypes`, an empty, long, duplicate, or out-of-charset type, a billing mode that
is not a manifest mode, or a region outside 2 to 30 characters), and `Serve` returns that error
before it listens. A `PluginInfoProvider` that returns a malformed list fails the RPC with
`codes.Internal` and the message `plugin reported invalid supported resources`. The list is never
copied into `Metadata`.

```go
info := pluginsdk.NewPluginInfo("widget-pricer", "v1.0.0",
    pluginsdk.WithProviders("custom"),
    pluginsdk.WithSupportedResourceTypes("custom", "custom:widget:*", "widget"),
)
```

A host that knows the region or billing mode uses `AdvertisesResource`. `AdvertisesResourceType`
ignores both dimensions. Neither helper allocates:

```go
if !pluginsdk.AdvertisesResource(info, resource.GetProvider(), resource.GetResourceType(),
    resource.GetRegion(), billingMode) {
    return false, nil // The plugin lists this cloud and a filter excludes the request.
}
```

`AdvertisesResourceType` remains the type-only decision:

```go
func pluginPrices(
    ctx context.Context,
    client pbc.CostSourceServiceClient,
    info *pbc.GetPluginInfoResponse,
    resource *pbc.ResourceDescriptor,
) (bool, error) {
    if !pluginsdk.AdvertisesResourceType(info, resource.GetProvider(), resource.GetResourceType()) {
        return false, nil // The plugin lists this cloud and no entry matches: skip it.
    }
    resp, err := client.Supports(ctx, &pbc.SupportsRequest{Resource: resource})
    if err != nil {
        return false, err
    }
    return resp.GetSupported(), nil // Supports decides.
}
```

### Dynamic Metadata (Advanced)

If your plugin needs to determine metadata at runtime (e.g., list of providers depends on
configuration), you can implement the `PluginInfoProvider` interface directly on your plugin struct.
This takes precedence over `ServeConfig.PluginInfo`.

Leave `Capabilities` unset to inherit the capabilities the SDK infers from the interfaces your
plugin implements. Setting it replaces the inferred set entirely, so list every capability you
want advertised. Use this to hide methods that only return `Unimplemented`. Either way, the
SDK adds any missing legacy `supports_*` metadata keys and keeps the ones you set.

```go
// Implement PluginInfoProvider interface
func (p *MyPlugin) GetPluginInfo(
    ctx context.Context,
    req *pbc.GetPluginInfoRequest,
) (*pbc.GetPluginInfoResponse, error) {
    return &pbc.GetPluginInfoResponse{
        Name:        p.Name(),
        Version:     "1.0.0",
        SpecVersion: pluginsdk.SpecVersion,
        Providers:   p.detectProviders(), // Dynamic
        // Capabilities omitted: inherits the inferred set.
    }, nil
}
```

### Spec Version

You should always use the `pluginsdk.SpecVersion` constant to ensure your plugin reports the
correct SDK version it was compiled against.

### Migrating to GetPluginInfo

The `GetPluginInfo` RPC is a new requirement for all plugins. It allows the core system to
discover capabilities and validate compatibility.

#### Static Metadata (Recommended)

For most plugins, metadata is static. Use the `NewPluginInfo` helper:

```go
pluginsdk.Serve(ctx, pluginsdk.ServeConfig{
    Plugin: &MyPlugin{},
    // Add this field:
    PluginInfo: pluginsdk.NewPluginInfo(
        "my-cost-plugin",
        "v1.0.0",
        pluginsdk.WithProviders("aws", "azure"),
        pluginsdk.WithDescription("Cost analysis for AWS and Azure"),
    ),
})
```

#### Dynamic Metadata

If your plugin's capabilities change at runtime (e.g., based on credentials), implement
the `PluginInfoProvider` interface. An empty `Capabilities` list inherits the inferred
capabilities; a non-empty list replaces them:

```go
func (p *MyPlugin) GetPluginInfo(ctx context.Context, req *pbc.GetPluginInfoRequest) (
    *pbc.GetPluginInfoResponse, error) {
    return &pbc.GetPluginInfoResponse{
        Name:         "my-cost-plugin",
        Version:      "v1.0.0",
        SpecVersion:  pluginsdk.SpecVersion,
        Providers:    p.discoverProviders(),   // Dynamic logic
        Capabilities: p.enabledCapabilities(), // Replaces the inferred set
    }, nil
}
```

#### Backward Compatibility

Legacy plugins that do not implement `GetPluginInfo` will return a gRPC `Unimplemented`
status. Clients should handle this gracefully:

```go
info, err := client.GetPluginInfo(ctx, req)
if status.Code(err) == codes.Unimplemented {
    // Legacy plugin - assume default behavior
}
```

## Per-Request Credentials

The default is still one plugin process per organization, with that organization's cloud
credentials in the process environment. This SDK does not launch, route, or cap processes.

A plugin that can read credentials for a single call opts in by implementing
`PerRequestCredentialConsumer`. `GetPluginInfo` then sets metadata
`supports_per_request_credentials` to `true`. That note is not a new `PluginCapability`,
and it is not CORS `AllowCredentials`. A hand-written note cannot claim support the plugin
did not declare.

Hosts attach a set to one call with `WithCredentials`. The set is not stored on the client.
The next call does not see it. An opted-in plugin reads it with `ExtractCredentials`.
No set is not an error: the plugin keeps using its process environment. This SDK does not
copy the values into the environment.

`String` on a set reports only how many entries were redacted. Do not log `Get`. Values
that cannot travel as gRPC metadata are rejected with a fixed error that does not include
the name or the value.

```go
creds, err := pluginsdk.NewCredentials(map[string]string{
    "token": "example-value",
})
if err != nil {
    return err
}
ctx = pluginsdk.WithCredentials(ctx, creds)
resp, err := client.GetActualCost(ctx, req)
```

Inside the plugin:

```go
func (p *MyPlugin) ConsumesPerRequestCredentials() {}

func (p *MyPlugin) GetActualCost(
    ctx context.Context,
    req *pbc.GetActualCostRequest,
) (*pbc.GetActualCostResponse, error) {
    creds, err := pluginsdk.ExtractCredentials(ctx)
    if err != nil {
        return nil, err // fixed text, no secret
    }
    if creds.Len() == 0 {
        // No per-request credentials. Use the process environment.
    }
    return &pbc.GetActualCostResponse{}, nil
}
```

### Optional Services

Per-request credentials apply to every service the plugin serves, not only the cost RPCs.
That includes `UsageSourceService` (`GetStats`), `AllocatorService` (`Allocate`),
`RecommendationScorerService` (`ScoreRecommendations`), and `SupplementalDatasetService`
(`GetContractCommitments`, `GetBillingPeriods`, `GetInvoiceDetails`). In gRPC mode one
interceptor chain covers all of them. In Connect mode one HTTP middleware wraps the whole mux.
`ExtractCredentials` works the same way inside each handler on both transports.
`TestPerRequestCredentialsOptionalServices` proves it for each RPC.

Opting in is still one marker method on the plugin, regardless of which services it serves:

```go
func (p *MyScorer) ConsumesPerRequestCredentials() {}

func (p *MyScorer) ScoreRecommendations(
    ctx context.Context,
    req *pbc.ScoreRecommendationsRequest,
) (*pbc.ScoreRecommendationsResponse, error) {
    creds, err := pluginsdk.ExtractCredentials(ctx)
    if err != nil {
        return nil, err // fixed text, no secret
    }
    if apiKey, ok := creds.Get("api_key"); ok {
        // Call the scoring backend as the identity the host asked for.
        _ = apiKey
    }
    return &pbc.ScoreRecommendationsResponse{}, nil
}
```

### Conventional Credential Names

The names are free-form. These are suggestions so hosts and plugins can agree without a
convention per pair. The SDK does not enforce them, and a plugin may read other names.

| Name      | Typical use                                                |
| --------- | ---------------------------------------------------------- |
| `token`   | Bearer token, such as a Kubernetes service account token   |
| `api_key` | API key for a scoring or other third-party backend         |

Names are lowercased on the wire, start with a letter, and are at most `MaxCredentialNameLen`
characters. Values are printable ASCII on one line and at most `MaxCredentialValueLen`
characters, so a multi-line kubeconfig cannot travel as a value. Send a token instead.

### Handling Credentials Safely

The SDK cannot enforce either of these rules. The plugin must follow both.

**Fail closed.** `ExtractCredentials` returns `ErrMalformedCredentials` when credential
metadata arrived but cannot be used. It never returns part of a set. Return that error. Do
not fall back to the process environment: the host asked for this call to run as a specific
identity, and the plugin's own credentials would run it as a different one (a confused
deputy). Only a nil error with an empty set means the plugin uses its process environment.

```go
creds, err := pluginsdk.ExtractCredentials(ctx)
if err != nil {
    return nil, err // never retry with environment credentials
}
```

**Filter your own logging.** `Credentials.String`, `GoString`, and the SDK's interceptors
and middleware never log credential values. That protection covers only SDK code. In gRPC
mode the incoming metadata still holds every `x-finfocus-credential-*` key, and interceptors
in `ServeConfig.UnaryInterceptors` see it. In Connect mode the same names arrive as HTTP
headers, which only HTTP middleware sees. Skip those keys before logging metadata or headers.
gRPC metadata keys are lowercase and match `pluginsdk.CredentialMetadataPrefix` directly. Go
stores HTTP header names in canonical form (`X-Finfocus-Credential-...`), so lowercase a
header name before comparing it.

```go
func logMetadata(
    ctx context.Context, req any, info *grpc.UnaryServerInfo, handler grpc.UnaryHandler,
) (any, error) {
    md, _ := metadata.FromIncomingContext(ctx)
    for key, values := range md {
        if strings.HasPrefix(key, pluginsdk.CredentialMetadataPrefix) {
            continue
        }
        log.Debug().Str("key", key).Int("values", len(values)).Msg("incoming metadata")
    }
    return handler(ctx, req)
}
```

## Developer Experience Improvements

The SDK includes several helpers to simplify plugin development.

### Health Checking

Plugins can implement the `HealthChecker` interface to provide custom health logic:

```go
func (p *MyPlugin) Check(ctx context.Context) error {
    if err := p.db.PingContext(ctx); err != nil {
        return fmt.Errorf("database unavailable: %w", err)
    }
    return nil
}
```

The SDK automatically registers a `/healthz` endpoint when `Web.EnableHealthEndpoint` is true.

### Context Validation

Validate contexts before performing work to fail fast:

```go
func (p *MyPlugin) GetActualCost(ctx context.Context, req *pbc.GetActualCostRequest) (*pbc.GetActualCostResponse, error) {
    if err := pluginsdk.ValidateContext(ctx); err != nil {
        return nil, status.Error(codes.Canceled, err.Error())
    }
    // ...
}
```

### ARN Helpers

Parse and validate cloud resource identifiers:

```go
provider := pluginsdk.DetectARNProvider(resource.Id)
if provider == "aws" { // Returns "" for unrecognized formats
    // Handle AWS resource
}

if err := pluginsdk.ValidateARNConsistency(resource.Id, "aws"); err != nil {
    return nil, status.Error(codes.InvalidArgument, "invalid ARN for provider")
}
```

### Client Timeouts

Configure timeouts when creating clients:

```go
client := pluginsdk.NewClient(pluginsdk.ClientConfig{
    BaseURL: "http://localhost:8080",
    Timeout: 2 * time.Minute, // Override default 30s
})
```

## Capability Discovery

The SDK automatically discovers capabilities by checking which interfaces your plugin implements.
This simplifies configuration and ensures metadata matches implementation.

### Automatic Discovery

Simply implement the standard interfaces:

| Interface                        | Required Method          | Capability Enum                                |
| -------------------------------- | ------------------------ | ---------------------------------------------- |
| `DryRunHandler`                  | `HandleDryRun`           | `PLUGIN_CAPABILITY_DRY_RUN`                    |
| `RecommendationsProvider`        | `GetRecommendations`     | `PLUGIN_CAPABILITY_RECOMMENDATIONS`            |
| `BudgetsProvider`                | `GetBudgets`             | `PLUGIN_CAPABILITY_BUDGETS`                    |
| `DismissProvider`                | `DismissRecommendation`  | `PLUGIN_CAPABILITY_DISMISS_RECOMMENDATIONS`    |
| `BatchCostHandler`               | `BatchCost`              | `PLUGIN_CAPABILITY_BATCH_COST`                 |
| `ResolveResourceTypesProvider`   | `ResolveResourceTypes`   | `PLUGIN_CAPABILITY_RESOLVE_RESOURCE_TYPES`     |
| `UsageSourceProvider`            | `GetStats`               | `PLUGIN_CAPABILITY_USAGE_STATS`                |
| `AllocatorProvider`              | `Allocate`               | `PLUGIN_CAPABILITY_ALLOCATION`                 |
| `RecommendationScorerProvider`   | `ScoreRecommendations`   | `PLUGIN_CAPABILITY_RECOMMENDATION_SCORING`     |
| `ContractCommitmentProvider`     | `GetContractCommitments` | `PLUGIN_CAPABILITY_CONTRACT_COMMITMENTS`       |
| `InvoiceDatasetProvider`         | `GetBillingPeriods`, `GetInvoiceDetails` | `PLUGIN_CAPABILITY_INVOICE_DATA` |
| `RecommendationHistorySupport`   | `SupportsRecommendationHistory` returns true | `PLUGIN_CAPABILITY_RECOMMENDATION_HISTORY` |

`RecommendationHistorySupport` embeds `RecommendationHistoryProvider`. Inference adds
`PLUGIN_CAPABILITY_RECOMMENDATION_HISTORY` only when `SupportsRecommendationHistory` returns
true. Implementing `RecommendationHistoryProvider` alone serves the RPC and leaves the
capability unset. Historical carbon stays an explicit capability.

A scorer reads `ScoreRecommendationsRequest.omitted_fields` to learn which `Recommendation` fields the
host cleared by policy. An omitted field is empty by choice, so it must not lower confidence or raise
`insufficient_evidence`; see [Omitted fields](../../../docs/recommendation-scoring.md#omitted-fields).
`ValidateScoreRecommendationsRequest` validates the list, so a scorer that calls it needs no extra code.

```go
// Example: Implementing DryRunHandler
func (p *MyPlugin) HandleDryRun(ctx context.Context, req *pbc.DryRunRequest) (*pbc.DryRunResponse, error) {
    // ...
    return &pbc.DryRunResponse{}, nil
}

func main() {
    // PLUGIN_CAPABILITY_DRY_RUN is automatically added to capabilities
    info := pluginsdk.NewPluginInfo("my-plugin", "v1.0.0")
    pluginsdk.Serve(context.Background(), pluginsdk.ServeConfig{
        Plugin: &MyPlugin{},
        PluginInfo: info,
    })
}
```

### Manual Override

To override auto-discovery (e.g., to disable a feature or when using a proxy), use `WithCapabilities()`:

```go
info := pluginsdk.NewPluginInfo("my-plugin", "v1.0.0",
    // Explicitly set capabilities (ignores interfaces)
    pluginsdk.WithCapabilities(
        pbc.PluginCapability_PLUGIN_CAPABILITY_DRY_RUN,
    ),
)
```

**Backward Compatibility**: The SDK automatically populates the legacy `metadata` map
(e.g., `"supports_dry_run": "true"`) derived from your capabilities to support older hosts.

### Usage-Only Plugins

A usage source reports CPU, memory, fractional GPU shares and token counts through
`UsageSourceService.GetStats` instead of pricing. See [docs/usage-source.md](../../../docs/usage-source.md)
for the row, subject, and priceable-resource semantics. Use `MetricGPUUsage` with `UnitGPU` or
`UnitGPUHours` and `MetricTokensInput` with `UnitTokens`. Read descriptor metadata with
`mapping.ExtractInferenceAttributes(resource.GetAttributes())`.

`ServeConfig.Plugin` is typed `Plugin`, which requires the four cost methods. Embed
`*pluginsdk.BasePlugin` to supply those stubs; `GetStats` is then the only method you write.
When the plugin implements `UsageSourceProvider`, `Serve` registers `UsageSourceService` in both
gRPC and Connect modes, reports it in the Connect health check, and legacy hosts see
`supports_usage_stats=true` in the metadata.

```go
type clusterUsageSource struct {
    *pluginsdk.BasePlugin
}

func (s *clusterUsageSource) GetStats(
    ctx context.Context, req *pbc.GetStatsRequest,
) (*pbc.GetStatsResponse, error) {
    return &pbc.GetStatsResponse{
        Mode: pbc.StatsMode_STATS_MODE_RUN_RATE,
        Rows: []*pbc.UsageRow{{
            Subject: map[string]string{
                pluginsdk.SubjectKind:      pluginsdk.KindWorkload,
                pluginsdk.SubjectNamespace: "payments",
                pluginsdk.SubjectPod:       "api-7d9f",
                pluginsdk.SubjectNode:      "ip-10-0-1-5",
            },
            Metric: pluginsdk.MetricCPURequest,
            Amount: 0.5,
            Unit:   pluginsdk.UnitCore,
        }},
    }, nil
}

func main() {
    os.Exit(pluginsdk.Run(pluginsdk.ServeConfig{
        Plugin: &clusterUsageSource{BasePlugin: pluginsdk.NewBasePlugin("k8s-usage")},
        PluginInfo: pluginsdk.NewPluginInfo("k8s-usage", "v1.0.0",
            pluginsdk.WithCapabilities(pbc.PluginCapability_PLUGIN_CAPABILITY_USAGE_STATS),
        ),
    }))
}
```

**Declare capabilities explicitly.** Auto-discovery always includes the four pricing capabilities
from the `Plugin` interface, so a usage-only plugin that relies on it advertises pricing it does not
offer. Hosts can tell a usage-only plugin apart from a pricing plugin only when its capabilities are
explicit. If a usage source starts with no explicit `PluginInfo.Capabilities` and does not implement
`PluginInfoProvider`, `Serve` logs one warning at startup telling you to set them. A plugin that
really does both pricing and usage can ignore the warning.

The compiled version of this snippet is `Example_usageSource` in `example_test.go`.

### Allocation-Only Plugins

An allocator divides priced infrastructure across workloads, reporting idle and cluster cost, and
serves `AllocatorService.Allocate`. See [docs/allocator.md](../../../docs/allocator.md) for the
invariants, policy rules, and errors. When `AllocationRow.CostComponents` is populated,
`ValidateAllocateResponse` checks its sum and any CPU and memory mirrors. Empty maps keep
the legacy rules. Run `CheckConservation` separately for response-wide totals.

Embed `*pluginsdk.BasePlugin` and implement `Allocate`. When the plugin implements
`AllocatorProvider`, `Serve` registers `AllocatorService` in both gRPC and Connect modes, reports it
in the Connect health check, and legacy hosts see `supports_allocation=true` in the metadata.

**Declare capabilities explicitly** with
`WithCapabilities(pbc.PluginCapability_PLUGIN_CAPABILITY_ALLOCATION)`, for the same reason as
usage-only plugins. `Serve` logs one warning at startup for an allocator with no explicit
`PluginInfo.Capabilities` that does not implement `PluginInfoProvider`.

The SDK provides the building blocks every allocator and host needs:

| Function | Purpose |
| -------- | ------- |
| `ValidateAllocateRequest(req)` | Rejects unpriced entries with nonzero cost, negative or non-finite costs, mixed currencies, duplicate `(tags.kind, id)`, priced nodes without an id, and a `start`/`end` window with one bound or inverted |
| `DecodePolicy(data, &target)` | Strictly applies a JSON policy onto defaults: unknown fields, malformed JSON, trailing data, and type mismatches fail with the field's path (`node_split.cpu`); nested objects merge, arrays replace |
| `ResolveCurrency(priced)` | The single non-empty currency across priced entries, or `USD` when all are empty |
| `CheckConservation(req, resp, eps)` | Host-side check that rows sum to the priced total within `max(eps × abs(expected), 1e-9)`; use `DefaultConservationEpsilon` |
| `ValidateAllocateResponse(req, resp)` | Host-side check of every other response invariant: row kinds, idle row per priced node, non-negative costs, portion totals, currency, and an echoed period that matches the request (a missing echo passes), and that a row with `allocated_method_id` also has `allocated_resource_id` (FOCUS 1.3 provenance, see [docs/allocator.md](../../../docs/allocator.md#row-provenance)) |

A non-empty `AllocateRequest.selector` marks a partial selection: node capacity still covers every
workload, so idle and cluster rows include capacity used by unselected workloads. Every invariant
still holds. Allocators should add a warning, and hosts should omit or label idle and cluster rows.
See [Partial Selections](../../../docs/allocator.md#partial-selections).

The validation and decoding errors carry `codes.InvalidArgument` and have no `rpc error:` prefix,
so `Allocate` can return them unchanged. `ErrInvalidPolicy` is wrapped by every `DecodePolicy`
input error.

The compiled versions are `ExampleAllocatorProvider` and `ExampleDecodePolicy` in
`example_test.go`.

### BatchCost RPC

Plugins can opt into a custom batch implementation by adding the `BatchCostHandler`
interface. If not implemented, the SDK executes a bounded-concurrency fallback that
fans out to `EstimateCost`, `GetActualCost`, or `GetProjectedCost` per resource.

The actual-cost fallback passes a copy of the batch item's descriptor on
`GetActualCostRequest.resource`, including `attributes`. `resource_id`, `tags`, and
`arn` are still set from that item. A handler that changes the copy does not change
the batch request or another item. Projected cost and dry-run use the same copy.
The estimate fallback still sends only the resource type.

```go
type BatchCostHandler interface {
    BatchCost(ctx context.Context, req *pbc.BatchCostRequest) (*pbc.BatchCostResponse, error)
}
```

`GetPluginInfo` metadata includes:

- `supports_batch_cost`: `"true"` when `PLUGIN_CAPABILITY_BATCH_COST` is present
- `max_batch_size`: configured batch limit (default `"100"`)

### Resource Descriptor Limits and Attributes

`ValidateResourceDescriptor` is the SDK's denial-of-service guard for a `ResourceDescriptor`.
`ValidateBatchCostRequest` applies it to every resource, `ValidateActualCostRequest` applies it to
`GetActualCostRequest.resource` when that is set, and plugins can call it directly. Lengths
are in bytes, and a violation returns `codes.InvalidArgument`:

| Field | Constant | Limit |
|-------|----------|-------|
| `provider` | `MaxProviderLength` | 32 |
| `resource_type` | `MaxResourceTypeLength` | 256 |
| `id` | `MaxIDLength` | 1024 |
| `arn` | `MaxARNLength` | 2048 |
| `sku` | `MaxSKULength` | 128 |
| `region` | `MaxRegionLength` | 64 |
| `tags` count | `MaxTagsPerResource` | 256 |
| tag key | `MaxTagKeyLength` | 128 |
| tag value | `MaxTagValueLength` | 2048 |
| `attributes` | `MaxAttributesBytes` | 65536 (protobuf wire size) |

`ResourceDescriptor.attributes` carries the resource's declared properties as a nested
`google.protobuf.Struct`, without flattening. Prefer it, and fall back to `tags` when it is unset;
older hosts send only `tags`. Hosts redact secrets and credential-like keys before sending it, and
plugins must not log it verbatim. A whole request still has to fit the transport limit (1 MB on
Connect/HTTP, 4 MB by default on gRPC), so hosts split batches by encoded size. See
[Structured Attributes](../../../docs/PROPERTY_MAPPING.md#structured-attributes) for the full rules.

`AttributeValue` reads a dot-separated path, where a numeric segment indexes a list. Any miss returns
`(nil, false)`, never an error, and an explicit JSON `null` is found as a `NullValue`. The walk does not
allocate:

```go
attrs := req.GetResource().GetAttributes()

if v, ok := pluginsdk.AttributeValue(attrs, "spec.template.spec.containers.0.resources.requests.cpu"); ok {
    cpu := v.GetStringValue() // "250m"
    _ = cpu
}

if v, ok := pluginsdk.AttributeValue(attrs, "spec.replicas"); ok {
    replicas := int(v.GetNumberValue())
    _ = replicas
}
```

A key that itself contains `.` cannot be addressed by path; read it from `attrs.GetFields()`. The
accessor also works on `EstimateCostRequest.attributes`.

### Pagination Continuation for Batch Actual Cost Results

`BatchCostRequest` does not accept page tokens. When `query_type` is `ACTUAL`,
each resource's `ActualCostData` may include a non-empty `next_page_token`
indicating that additional cost records are available. To retrieve them, fall
back to the per-resource `GetActualCost` RPC:

1. Call `BatchCost` with the desired resources and `query_type = COST_QUERY_TYPE_ACTUAL`.
2. For each `ResourceCostResult` whose `ActualCostData.next_page_token` is non-empty:
   a. Call `GetActualCost` with the plugin-specific lookup identifier in
      `GetActualCostRequest.ResourceId` (the same value used for the initial
      lookup). `ResourceDescriptor.id` is often correlation-only; if the plugin
      expects ARN-based lookup, forward `ResourceDescriptor.arn` and use it as
      the lookup identifier.
   b. Continue calling `GetActualCost`, passing each returned
      `next_page_token` unchanged as `page_token`, until `next_page_token` is
      empty.

The `next_page_token` from `ActualCostData` is guaranteed to be a valid
`page_token` for the corresponding `GetActualCost` call. Pass it
unchanged — do not decode, modify, or persist it across sessions.

> **Note**: If many resources require continuation, the sequential
> `GetActualCost` calls partially offset the batch efficiency gain. Consider
> requesting smaller batch sizes or adjusting the first-page size limit to
> minimize truncation.

```go
// Example: paginate remaining results for a batched resource
batchResp, err := client.BatchCost(ctx, batchReq)
if err != nil {
    return err
}

for _, res := range batchResp.GetResults() {
    // Check for per-resource errors before accessing cost data.
    if resErr := res.GetError(); resErr != nil {
        log.Printf("resource %s failed: code=%d msg=%s",
            res.GetResource().GetId(), resErr.GetCode(), resErr.GetMessage())
        continue
    }
    data := res.GetCostData().GetActualCost()
    if data == nil {
        continue // projected, estimate, or dry_run result
    }

    // Process the first page returned by BatchCost.
    processResults(data.GetResults())

    // Resolve the plugin-specific lookup identifier used for this resource.
    // ResourceDescriptor.id may be correlation-only; use ARN if lookup is ARN-based.
    lookupID := pluginLookupIDForResource(res.GetResource())

    // Fetch remaining pages via GetActualCost.
    pageToken := data.GetNextPageToken()
    for pageToken != "" {
        resp, err := client.GetActualCost(ctx, &pbc.GetActualCostRequest{
            ResourceId: lookupID,
            Arn:        res.GetResource().GetArn(),  // forward when plugin expects ARN lookup
            Tags:       res.GetResource().GetTags(), // forward for consistent filtering
            Start:      batchReq.GetStart(),
            End:        batchReq.GetEnd(),
            PageToken:  pageToken, // pass through unchanged from the previous response
            PageSize:   100, // server default is 50 (DefaultPageSize); omit to use it
        })
        if err != nil {
            return fmt.Errorf("pagination for %s: %w",
                res.GetResource().GetId(), err)
        }
        processResults(resp.GetResults())
        pageToken = resp.GetNextPageToken()
    }
}
```

Alternatively, use the `ActualCostIterator` (see [Pagination Helpers](#pagination-helpers))
to handle token management automatically for each resource that needs continuation.

### ResolveResourceTypes RPC

The `ResolveResourceTypes` RPC translates IaC-format resource type strings
(e.g., Terraform types) into Pulumi type tokens. Plugins can provide type
resolution via two approaches:

#### Option 1: TypeRegistry (recommended)

Register mappings declaratively and the SDK handles the RPC automatically:

```go
registry := pluginsdk.NewTypeRegistry()
registry.RegisterMappings(pbc.SourceFormat_SOURCE_FORMAT_TERRAFORM, map[string]string{
    "aws_instance":        "aws:ec2/instance:Instance",
    "aws_s3_bucket":       "aws:s3/bucket:Bucket",
    "aws_lambda_function": "aws:lambda/function:Function",
})

pluginsdk.Serve(ctx, pluginsdk.ServeConfig{
    Plugin:       &MyPlugin{},
    PluginInfo:   info,
    TypeRegistry: registry,
})
```

Setting `TypeRegistry` also advertises `PLUGIN_CAPABILITY_RESOLVE_RESOURCE_TYPES`, so the
host knows to call the RPC. If you list `PluginInfo.Capabilities` explicitly, include it
yourself.

#### Option 2: ResolveResourceTypesProvider interface

Implement the interface for dynamic type resolution. This takes precedence
over TypeRegistry if both are configured:

```go
type ResolveResourceTypesProvider interface {
    ResolveResourceTypes(ctx context.Context, req *pbc.ResolveResourceTypesRequest) (
        *pbc.ResolveResourceTypesResponse, error)
}
```

Plugins that implement neither return an empty response (not an error),
allowing the core to fall back to heuristic type conversion.

#### Limits

`ResolveResourceTypesRequest.source_types` is capped at `pluginsdk.DefaultMaxSourceTypes`
(200) by default, with a hard ceiling of `pluginsdk.MaxSourceTypes` (2000). A request
exceeding the configured limit is rejected with `InvalidArgument` before any custom
provider or `TypeRegistry` code runs. Configure a different default via
`ServeConfig.MaxSourceTypes`:

```go
pluginsdk.Serve(ctx, pluginsdk.ServeConfig{
    Plugin:         &MyPlugin{},
    TypeRegistry:   registry,
    MaxSourceTypes: 500, // optional; defaults to pluginsdk.DefaultMaxSourceTypes
})
```

The limit is deliberately higher than `BatchCost`'s (`DefaultMaxBatchSize` = 100):
`source_types` is a de-duplicated list of type strings, not a per-resource list, so
even large Terraform states have a much smaller distinct-type count.

#### Caching hint

`ResolveResourceTypesResponse` carries an advisory `expires_at` timestamp, following
the same convention as the `expires_at` fields on `GetActualCost`, `GetProjectedCost`,
and `EstimateCost` responses: unset means no caching guidance (always refetch), a past
timestamp means stale, and a future timestamp means valid until then.

Type mappings are near-static -- they change only when a plugin's own mapping data or
version changes -- so `TypeRegistry` supports a registry-wide default instead of
requiring a per-response setting:

```go
registry := pluginsdk.NewTypeRegistry(
    pluginsdk.WithDefaultTTL(24 * time.Hour),
)
registry.RegisterMappings(pbc.SourceFormat_SOURCE_FORMAT_TERRAFORM, map[string]string{
    "aws_instance": "aws:ec2/instance:Instance",
})
// Every Resolve() response now carries expires_at = now + 24h automatically.
```

Plugins implementing `ResolveResourceTypesProvider` directly can set it per response
instead:

```go
resp := pluginsdk.NewResolveResourceTypesResponse(
    pluginsdk.WithResolveResourceTypesExpiresAt(time.Now().Add(24 * time.Hour)),
)
resp.Mappings = mappings
```

Callers check it with `pluginsdk.IsResolveResourceTypesExpired(resp, time.Now())` or
`pluginsdk.ResolveResourceTypesExpiresAt(resp)`, mirroring the equivalent helpers for
the other three cost RPCs.

#### Property name overrides

Most Terraform-to-Pulumi property renames are mechanical (`snake_case` to `camelCase`)
and need no special handling -- the core applies that conversion automatically when
`property_mappings` is empty. Register those types with the plain `RegisterMappings`
shown above.

For a genuinely non-mechanical rename -- one `snake_to_camel` would get wrong -- use
`RegisterMappingWithProperties` (single) or `RegisterMappingsWithProperties` (batch) to
attach overrides:

```go
registry.RegisterMappingsWithProperties(pbc.SourceFormat_SOURCE_FORMAT_TERRAFORM, map[string]pluginsdk.TypeMapping{
    "aws_instance": {
        PulumiToken: "aws:ec2/instance:Instance",
        // Mechanical conversion handles this fine -- no override needed.
    },
    "aws_some_resource": {
        PulumiToken: "aws:service/someResource:SomeResource",
        PropertyMappings: map[string]string{
            // A hypothetical non-mechanical rename plain snake_to_camel would miss.
            "legacy_field_name": "modernFieldName",
        },
    },
})
```

`property_mappings` is stored and round-trips over the wire correctly, but
finfocus-spec only stores this data -- applying it during resource-shape translation
remains the core's responsibility (unchanged from spec 049).

#### Option 1b: Loading mappings from a data file

For plugins with large mapping tables, `TypeRegistry` can load entries from an
externally-maintained JSON file instead of hardcoded `RegisterMapping` calls:

```go
registry := pluginsdk.NewTypeRegistry()
if err := registry.LoadMappingsFromFile("mappings/terraform-aws.json"); err != nil {
    log.Fatal(err)
}
```

`mappings/terraform-aws.json`:

```json
{
  "source_format": "TERRAFORM",
  "mappings": {
    "aws_instance": {
      "pulumi_token": "aws:ec2/instance:Instance",
      "supported": true
    }
  }
}
```

**finfocus-spec does not ship or maintain any mapping data file of its own.** This is
purely a loading mechanism for plugin- or community-maintained files, consistent with
this project's separation of concerns: mapping data lives outside finfocus-spec (spec
049), and this loader adds no exception to that -- it ships zero provider-specific
data, only a deserializer.

One `source_format` per file; a plugin supporting both Terraform and CloudFormation
loads two files, one per format, both calling `LoadMappingsFromJSON`/`LoadMappingsFromFile`
on the same registry. Unrecognized `source_format` values or entries missing
`pulumi_token` fail loudly (a descriptive error, nothing registered) rather than
silently loading partial data.

## Support Lifecycle, License, and Vulnerability Sources

Lifecycle, license, and vulnerability context reach hosts and scorers through one set of rules. The
SDK validates each record in `sdk/go/testing` and `pluginsdk` delegates to it, so a plugin and its
conformance suite enforce the same rule.

| Surface | Names |
| ------- | ----- |
| Source providers | `SupportLifecycleSourceProvider`, `LicenseEntitlementProvider`, `VulnerabilitySourceProvider` |
| Capabilities | `PLUGIN_CAPABILITY_LIFECYCLE_SOURCE` (21), `PLUGIN_CAPABILITY_LICENSE_ENTITLEMENTS` (22), `PLUGIN_CAPABILITY_VULNERABILITY_SOURCE` (23) |
| Cost response options | `WithProjectedCostSupportLifecycle`, `WithEstimateSupportLifecycle`, `WithProjectedCostLicense`, `WithEstimateLicense` |
| Lifecycle readers | `SupportPhaseAt`, `NextSupportTransition`, `TimeToEndOfLife`, `SupportPhaseMismatch`, `CheckSupportLifecycleConsistency` |
| Recommendation license | `NewLicenseRecommendation` (the testing package also has `ValidateRecommendationLicense`) |
| Entitlements | `PaginateLicenseEntitlements`, `ValidateLicenseEntitlement`, `CheckLicenseEntitlementArithmetic` |
| Source validators | `ValidateProductLookup`, `ValidateGetSupportLifecyclesRequest`, `ValidateGetSupportLifecyclesResponse`, `ValidateSourceSupportLifecycle`, `ValidateGetLicenseEntitlementsRequest`, `ValidateGetLicenseEntitlementsResponse`, `ValidateGetVulnerabilitiesRequest`, `ValidateGetVulnerabilitiesResponse`, `ValidateVulnerabilitySummary` |
| Merge | `MergeSupportLifecycle(plugin, source)` returns a copy with missing dates filled and a warning flag |
| Coverage | `WithSupportedLifecycle`, `WithSupportedVulnerabilities`, `AdvertisesLifecycle`, `AdvertisesVulnerabilities` |

Coverage maps follow the `supported_resources` resource-type rules. `billing_modes` and `regions`
must be empty on the lifecycle and vulnerability maps. A host skips a source for a resource only
when the map has a key for its provider and no entry matches its type. A missing map or key means
the host asks the source.

A source-only plugin should set `PluginInfo.Capabilities` explicitly. Inference also adds the four pricing
capabilities, and `Serve` logs a warning otherwise.

Anomaly recommendations carry typed details in the `anomaly` arm of `Recommendation.action_detail`. Build one
with `pluginsdk.NewAnomalyRecommendation` (its resource is a placeholder) and see
[docs/anomaly-action.md](../../../docs/anomaly-action.md) for the rules and the dimension-scoped case.

See [docs/support-lifecycle.md](../../../docs/support-lifecycle.md), [docs/license-model.md](../../../docs/license-model.md),
and [docs/vulnerability-source.md](../../../docs/vulnerability-source.md) for the rules.

## Policy Source

`PolicySourceProvider` (one method, `EvaluatePolicies`) lets a plugin report rule outcomes per resource.
`Serve` registers `PolicySourceService` and infers `PLUGIN_CAPABILITY_POLICY_SOURCE` (24). Call
`ValidateEvaluatePoliciesRequest` first, because `Serve` does not. Hosts call
`ValidateEvaluatePoliciesResponse` on every answer. A source-only plugin should set
`PluginInfo.Capabilities` explicitly. See [docs/policy-source.md](../../../docs/policy-source.md).

## Cost Event Source

`CostEventSourceProvider` (one method, `ListCostEvents`) serves a stateless, read-only, cursor-polled feed of
normalized cost events. `Serve` registers `CostEventSourceService` and infers
`PLUGIN_CAPABILITY_COST_EVENT_SOURCE` (26). Call `ValidateListCostEventsRequest` first, filter with
`CostEventMatchesFilter`, sort with `SortCostEvents` (or `CompareCostEvents`), and paginate with keyset-based
`PaginateCostEvents`. Hosts call `ValidateListCostEventsResponse` on every page and can walk pages with
`client.CostEventSource().IterateCostEvents(ctx, req)`. Source-only plugins should set `PluginInfo.Capabilities`
explicitly. See [docs/cost-event-source.md](../../../docs/cost-event-source.md).

## Environment Variables

Plugins can be configured using standard environment variables. The SDK provides backward compatibility
for legacy environment variables during the migration from PulumiCost to FinFocus.

| Variable               | Legacy Fallback          | Purpose                                          | Default       |
| ---------------------- | ------------------------ | ------------------------------------------------ | ------------- |
| `FINFOCUS_PLUGIN_PORT` | `PULUMICOST_PLUGIN_PORT` | gRPC server port (overridden by `--port`)        | Ephemeral (0) |
| `FINFOCUS_LOG_LEVEL`   | `PULUMICOST_LOG_LEVEL`   | Log verbosity (`debug`, `info`, `warn`, `error`) | `info`        |
| `FINFOCUS_LOG_FORMAT`  | `PULUMICOST_LOG_FORMAT`  | Log output format (`json`, `text`)               | `json`        |
| `FINFOCUS_LOG_FILE`    | `PULUMICOST_LOG_FILE`    | Path to log file (empty = stderr)                | stderr        |
| `FINFOCUS_TRACE_ID`    | `PULUMICOST_TRACE_ID`    | Distributed trace ID for correlation             | (none)        |
| `FINFOCUS_TEST_MODE`   | `PULUMICOST_TEST_MODE`   | Enable test mode features (`true` / `false`)     | `false`       |

### Backward Compatibility

When a `FINFOCUS_*` environment variable is not set, the SDK automatically checks for the corresponding
`PULUMICOST_*` legacy variable. If a legacy variable is used, the SDK logs a **deprecation warning**
advising migration to the new canonical variable.

### Logging Configuration

- **FINFOCUS_LOG_LEVEL**: Controls the verbosity of the logger.
  - `debug`: Detailed debugging information
  - `info`: Standard operational events
  - `warn`: Warning conditions
  - `error`: Error conditions
  - **Fallback**: If `FINFOCUS_LOG_LEVEL` is not set, `GetLogLevel()` checks `PULUMICOST_LOG_LEVEL`,
    then finally falls back to the generic `LOG_LEVEL` environment variable.
- **FINFOCUS_LOG_FORMAT**: Controls the output structure.
  - `json`: Structured JSON for production (default)
  - `text`: Human-readable text for development
- **FINFOCUS_LOG_FILE**: Redirects logs to a file instead of stderr.
- **FINFOCUS_TEST_MODE**: Enables test mode features. Only `"true"` enables test mode; all other
  values disable it. `GetTestMode()` logs a warning when the value is set but is not `"true"` or
  `"false"`.

### Distributed Tracing

- **FINFOCUS_TRACE_ID**: If set, this ID is automatically attached to the logger and propagated
  in gRPC contexts. This allows correlating plugin activity with the caller's trace.

### Helper Functions

The SDK provides getter functions to access these values type-safely:

```go
port := pluginsdk.GetPort()           // Returns int
level := pluginsdk.GetLogLevel()      // Returns string (checks FINFOCUS_LOG_LEVEL, falls back to LOG_LEVEL)
format := pluginsdk.GetLogFormat()    // Returns string
file := pluginsdk.GetLogFile()        // Returns string
traceID := pluginsdk.GetTraceID()     // Returns string
isTest := pluginsdk.GetTestMode()     // Returns bool, logs warnings for invalid values
isTest := pluginsdk.IsTestMode()      // Returns bool, silent version for repeated checks
```

## Core Components

### Plugin Interface

The `Plugin` interface defines the core methods that every FinFocus plugin must implement:

```go
type Plugin interface {
    Name() string
    GetProjectedCost(ctx context.Context, req *pbc.GetProjectedCostRequest) (*pbc.GetProjectedCostResponse, error)
    GetActualCost(ctx context.Context, req *pbc.GetActualCostRequest) (*pbc.GetActualCostResponse, error)
    GetPricingSpec(ctx context.Context, req *pbc.GetPricingSpecRequest) (*pbc.GetPricingSpecResponse, error)
    EstimateCost(ctx context.Context, req *pbc.EstimateCostRequest) (*pbc.EstimateCostResponse, error)
}
```

### Optional Interfaces

Plugins can optionally implement these interfaces to provide advanced capabilities:

**SupportsProvider** - Enables the plugin to declare which resources it supports.

```go
type SupportsProvider interface {
    Supports(ctx context.Context, req *pbc.SupportsRequest) (*pbc.SupportsResponse, error)
}
```

A host can say which capability it is about to call through `SupportsRequest.capability`. Read it with
`RequestedCapability(req)`. It returns `PLUGIN_CAPABILITY_UNSPECIFIED` ("any capability", the default) for a
request without one, and also for a value this SDK version does not define, logging that value as a warning the
first time it is seen. Answer an unspecified request as before; answer a specific capability for that operation
only. Hosts send one with `Client.SupportsFor(ctx, resource, capability)`. See
[Answering per capability](../../../PLUGIN_DEVELOPER_GUIDE.md#answering-per-capability).

```go
func (p *MyPlugin) Supports(ctx context.Context, req *pbc.SupportsRequest) (*pbc.SupportsResponse, error) {
    if pluginsdk.RequestedCapability(req) == pbc.PluginCapability_PLUGIN_CAPABILITY_PROJECTED_COSTS {
        return &pbc.SupportsResponse{Supported: false, Reason: "projected cost is not priced"}, nil
    }
    return &pbc.SupportsResponse{Supported: true}, nil
}
```

**RecommendationsProvider** - Enables the plugin to provide cost optimization recommendations.

```go
type RecommendationsProvider interface {
    GetRecommendations(ctx context.Context, req *pbc.GetRecommendationsRequest) (*pbc.GetRecommendationsResponse, error)
}
```

`ValidateRecommendation` checks a recommendation before it is returned. It also enforces the spot pricing
fields: `spot_interruption_risk_score` must be finite and between 0.0 and 1.0, and a non-zero value needs
`pricing_category` `DYNAMIC`. Match the failures with `errors.Is`:

```go
if err := pluginsdk.ValidateRecommendation(rec); err != nil {
    switch {
    case errors.Is(err, pluginsdk.ErrRecommendationSpotInvalidCategory):
        // non-zero risk without DYNAMIC pricing
    case errors.Is(err, pluginsdk.ErrRecommendationSpotInvalidValue):
        // NaN, infinite, negative, or above 1.0
    }
    return nil, err
}
```

`ValidateRecommendationImpact` (called by `ValidateRecommendation`) also checks the impact's
`current_impact_metrics` and `projected_impact_metrics` when either is set: each entry needs a known kind, a
finite non-negative value (0 is valid), and exactly its kind's canonical unit (`gCO2e`, `kWh`, `L`), and a kind
may appear once per list. An empty list means unknown. Build entries with `NewImpactMetric(kind, value)`, which
fills in the unit; `CanonicalImpactMetricUnit(kind)` returns it. Failures wrap
`ErrRecommendationImpactMetricNil`, `ErrRecommendationImpactMetricInvalidKind`,
`ErrRecommendationImpactMetricInvalidValue`, `ErrRecommendationImpactMetricInvalidUnit`, or
`ErrRecommendationImpactMetricDuplicateKind` and name the list and index. See
[Recommendation Impact Metrics](../../../PLUGIN_DEVELOPER_GUIDE.md#recommendation-impact-metrics).

```go
impact.CurrentImpactMetrics = []*pbc.ImpactMetric{
    pluginsdk.NewImpactMetric(pbc.MetricKind_METRIC_KIND_CARBON_FOOTPRINT, 1200),
}
impact.ProjectedImpactMetrics = []*pbc.ImpactMetric{
    pluginsdk.NewImpactMetric(pbc.MetricKind_METRIC_KIND_CARBON_FOOTPRINT, 950),
}
```

**AllocatorProvider** - Serves `AllocatorService.Allocate`; see
[Allocation-Only Plugins](#allocation-only-plugins).

```go
type AllocatorProvider interface {
    Allocate(ctx context.Context, req *pbc.AllocateRequest) (*pbc.AllocateResponse, error)
}
```

**ContractCommitmentProvider** - Serves `SupplementalDatasetService.GetContractCommitments`; see
[Serving Contract Commitments](#serving-contract-commitments-supplementaldatasetservice).

```go
type ContractCommitmentProvider interface {
    GetContractCommitments(ctx context.Context, req *pbc.GetContractCommitmentsRequest) (
        *pbc.GetContractCommitmentsResponse, error)
}
```

**InvoiceDatasetProvider** - Serves `GetBillingPeriods` and `GetInvoiceDetails`; see
[Serving Invoice Datasets](#serving-invoice-datasets-supplementaldatasetservice).

```go
type InvoiceDatasetProvider interface {
    GetBillingPeriods(ctx context.Context, req *pbc.GetBillingPeriodsRequest) (
        *pbc.GetBillingPeriodsResponse, error)
    GetInvoiceDetails(ctx context.Context, req *pbc.GetInvoiceDetailsRequest) (
        *pbc.GetInvoiceDetailsResponse, error)
}
```

### BasePlugin

`BasePlugin` provides a scaffold with default implementations for all methods. Extend it and override
the methods you need:

```go
plugin := pluginsdk.NewBasePlugin("my-plugin")

// Access helpers
matcher := plugin.Matcher()      // ResourceMatcher for filtering resources
calc := plugin.Calculator()      // CostCalculator for cost computations
name := plugin.Name()            // Returns "my-plugin"
```

### ResourceMatcher

Helps filter which resources your plugin supports:

```go
matcher := pluginsdk.NewResourceMatcher()
matcher.AddProvider("aws")
matcher.AddProvider("azure")
matcher.AddResourceType("aws:ec2:Instance")
matcher.AddResourceType("azure:compute:VirtualMachine")

// Check if a resource is supported
if matcher.Supports(resource) {
    // Process the resource
}
```

**Thread Safety**: ResourceMatcher is NOT safe for concurrent use. Configure it during plugin
initialization before calling `Serve()`.

### CostCalculator

Provides utilities for cost calculations:

```go
calc := pluginsdk.NewCostCalculator()

// Convert hourly to monthly (using 730 hours/month)
monthly := calc.HourlyToMonthly(0.10)  // Returns 73.0

// Convert monthly to hourly
hourly := calc.MonthlyToHourly(73.0)   // Returns 0.10

// Create standard response
resp := calc.CreateProjectedCostResponse("USD", 0.10, "Hourly pricing")
```

### Constants

```go
pluginsdk.HoursPerMonth  // 730.0 - standard hours for monthly calculations
```

## Structured Logging

The SDK uses zerolog for structured logging with standardized field names.

### Log File Configuration

By default, plugins log to stderr. Set `FINFOCUS_LOG_FILE` to redirect logs to a file:

```bash
# Direct all plugin logs to a file
export FINFOCUS_LOG_FILE=/var/log/finfocus/plugins.log
./my-plugin

# Or per-plugin for separate log files
FINFOCUS_LOG_FILE=/var/log/finfocus/aws.log ./aws-plugin &
FINFOCUS_LOG_FILE=/var/log/finfocus/azure.log ./azure-plugin &
```

When the environment variable is not set or empty, logs go to stderr (default behavior).

### NewLogWriter

Use `NewLogWriter()` to get an `io.Writer` that respects the log file configuration:

```go
import "github.com/rshade/finfocus-spec/sdk/go/pluginsdk"

// Get writer that respects FINFOCUS_LOG_FILE
writer := pluginsdk.NewLogWriter()

// Create logger with the configured writer
logger := pluginsdk.NewPluginLogger(
    "my-plugin",
    "v1.0.0",
    zerolog.InfoLevel,
    writer,
)
```

**Behavior**:

| Scenario                             | Result                                                     |
| ------------------------------------ | ---------------------------------------------------------- |
| `FINFOCUS_LOG_FILE` not set          | Returns `os.Stderr`                                        |
| `FINFOCUS_LOG_FILE=""` (empty)       | Returns `os.Stderr`                                        |
| `FINFOCUS_LOG_FILE=/valid/path.log`  | Returns file writer (creates if needed, appends if exists) |
| `FINFOCUS_LOG_FILE=/invalid/path`    | Logs warning to stderr, returns `os.Stderr`                |
| `FINFOCUS_LOG_FILE=/some/directory/` | Logs warning to stderr, returns `os.Stderr`                |

**File Handling**:

- Files are created with `0644` permissions
- Existing files are appended to (not truncated)
- Multiple plugins can safely write to the same log file (append mode)
- Parent directories must exist (SDK does not create them)

### Creating a Plugin Logger

```go
import "github.com/rs/zerolog"

// Create a configured plugin logger
logger := pluginsdk.NewPluginLogger(
    "my-plugin",           // Plugin name
    "v1.0.0",              // Version
    zerolog.InfoLevel,     // Log level
    os.Stderr,             // Output writer (nil for os.Stderr)
)

// WithTrace copies the host trace id from the handler context once.
// The gRPC server already stores that id. Do not also set FieldTraceID.
logger = pluginsdk.WithTrace(ctx, logger)
logger.Info().
    Str(pluginsdk.FieldOperation, "GetProjectedCost").
    Str(pluginsdk.FieldResourceType, "aws:ec2:Instance").
    Float64(pluginsdk.FieldCostMonthly, 73.0).
    Msg("calculated cost")
```

The Go client sends a context trace ID as `x-finfocus-trace-id` on Connect and gRPC-Web calls.
The server validates the first value and generates an ID for missing or invalid input.
Use `TraceIDFromContext(ctx)` in the handler to read it.

A failed RPC logs that same id on the plugin logger and, when the
handler returns `*ValidationError` with an empty `TraceID`, appends
`trace_id=<id>` to the error text.

### Available Field Constants

| Constant             | Value            | Description              |
| -------------------- | ---------------- | ------------------------ |
| `FieldTraceID`       | `trace_id`       | Request trace identifier |
| `FieldComponent`     | `component`      | System component         |
| `FieldOperation`     | `operation`      | RPC operation name       |
| `FieldDurationMs`    | `duration_ms`    | Operation duration       |
| `FieldResourceURN`   | `resource_urn`   | Pulumi resource URN      |
| `FieldResourceType`  | `resource_type`  | Resource type            |
| `FieldProvider`      | `provider`       | Cloud provider           |
| `FieldRegion`        | `region`         | Cloud region             |
| `FieldPluginName`    | `plugin_name`    | Plugin identifier        |
| `FieldPluginVersion` | `plugin_version` | Plugin version           |
| `FieldCostMonthly`   | `cost_monthly`   | Monthly cost value       |
| `FieldAdapter`       | `adapter`        | Adapter name             |
| `FieldErrorCode`     | `error_code`     | Error code               |

### Log Levels for Handler Errors

When a handler fails, the SDK logs the failure once in the RPC wrapper (`<RPC> handler error`) and once in
the tracing interceptor (`rpc failed`). The level follows the gRPC code the handler returned:

| Handler returns                                                  | Host sees                  | SDK log level |
| ---------------------------------------------------------------- | -------------------------- | ------------- |
| `InvalidArgument`, `NotFound`, `FailedPrecondition`              | The handler's status       | debug         |
| `Unimplemented`                                                  | The SDK default answer     | debug         |
| `Internal`, `Unavailable`, `DataLoss`, any other status          | The handler's status       | ERROR         |
| `Unknown`, or an error that carries no status                    | `Internal`, generic text   | ERROR         |

A decline is an answer the contract allows, such as a plugin rejecting a resource from a provider it does
not serve. It keeps its trace ID, operation, and error fields at debug level, and no longer fills the
ERROR log. The status and message the host receives do not change.

Plugins must rebuild on this SDK version to pick up the new levels. A binary built on an earlier
version keeps logging these declines at ERROR.

### Trace ID Propagation

The SDK includes a gRPC interceptor for trace ID propagation:

```go
// Interceptor automatically extracts/generates trace IDs
// Already integrated into Serve() function

// Access trace ID in your handlers
traceID := pluginsdk.TraceIDFromContext(ctx)

// Manually inject trace ID (for testing)
ctx = pluginsdk.ContextWithTraceID(ctx, "abc123def456...")

// Generate a new trace ID
traceID, err := pluginsdk.GenerateTraceID()
```

### Operation Timing

```go
done := pluginsdk.LogOperation(logger, "GetProjectedCost")
defer done()  // Logs operation completion with duration
```

## Prometheus Metrics

The SDK provides optional Prometheus metrics instrumentation for monitoring plugin performance.

### Quick Start

Add the metrics interceptor to your plugin:

```go
config := pluginsdk.ServeConfig{
    Plugin: plugin,
    UnaryInterceptors: []grpc.UnaryServerInterceptor{
        pluginsdk.MetricsUnaryServerInterceptor("my-plugin"),
    },
}
```

### Exposing Metrics

#### Option A: Built-in HTTP Server (Simple)

```go
server, err := pluginsdk.StartMetricsServer(pluginsdk.MetricsServerConfig{
    Port: 9090,  // Default: 9090
})
if err != nil {
    log.Fatal(err)
}
defer server.Shutdown(context.Background())
```

Then scrape `http://localhost:9090/metrics`.

#### Option B: Custom Registry (Production)

```go
metrics := pluginsdk.NewPluginMetrics("my-plugin")
interceptor := pluginsdk.MetricsInterceptorWithRegistry(metrics)

// Add to your existing HTTP server
http.Handle("/metrics", promhttp.HandlerFor(
    metrics.Registry,
    promhttp.HandlerOpts{},
))
```

### Available Metrics

| Metric                                     | Type      | Labels                                    | Description                  |
| ------------------------------------------ | --------- | ----------------------------------------- | ---------------------------- |
| `finfocus_plugin_requests_total`           | Counter   | `grpc_method`, `grpc_code`, `plugin_name` | Total gRPC requests          |
| `finfocus_plugin_request_duration_seconds` | Histogram | `grpc_method`, `plugin_name`              | Request latency distribution |

**Histogram Buckets**: 5ms, 10ms, 25ms, 50ms, 100ms, 250ms, 500ms, 1s, 2.5s, 5s

### Example PromQL Queries

```promql
# Request rate by method
sum(rate(finfocus_plugin_requests_total[5m])) by (grpc_method)

# Error rate
sum(rate(finfocus_plugin_requests_total{grpc_code!="OK"}[5m]))
/ sum(rate(finfocus_plugin_requests_total[5m]))

# P99 latency by method
histogram_quantile(0.99, sum(rate(finfocus_plugin_request_duration_seconds_bucket[5m])) by (le, grpc_method))
```

### Performance

Benchmark results show <1% overhead for realistic handler workloads:

```text
BenchmarkMetricsInterceptor_Overhead    1000000    1391 ns/op    0 B/op    0 allocs/op
BenchmarkMetricsInterceptor_NoMetrics   830516698  1.82 ns/op    0 B/op    0 allocs/op
```

For handlers with typical work (1ms+), the metrics overhead is under 1% of total request time.

### Metrics Functions

| Function                                    | Description                              |
| ------------------------------------------- | ---------------------------------------- |
| `NewPluginMetrics(pluginName)`              | Create metrics with custom registry      |
| `MetricsUnaryServerInterceptor(pluginName)` | Create interceptor with default registry |
| `MetricsInterceptorWithRegistry(metrics)`   | Create interceptor with custom registry  |
| `StartMetricsServer(config)`                | Start optional HTTP metrics server       |

### Metrics Constants

| Constant             | Value      | Description          |
| -------------------- | ---------- | -------------------- |
| `MetricNamespace`    | `finfocus` | Prometheus namespace |
| `MetricSubsystem`    | `plugin`   | Prometheus subsystem |
| `DefaultMetricsPort` | `9090`     | Default HTTP port    |
| `DefaultMetricsPath` | `/metrics` | Default URL path     |

## Testing Utilities

The SDK provides testing utilities for plugin development:

### TestPlugin (Quick Testing)

```go
func TestMyPlugin(t *testing.T) {
    plugin := NewMyPlugin()

    // Creates an in-process gRPC server with cleanup
    tp := pluginsdk.NewTestPlugin(t, plugin)

    // Test name
    tp.TestName("my-plugin")

    // Test projected cost (expectError=false for success)
    resource := pluginsdk.CreateTestResource("aws", "aws:ec2:Instance", nil)
    resp := tp.TestProjectedCost(resource, false)

    // Validate response
    if resp.GetCostPerMonth() != 73.0 {
        t.Errorf("unexpected cost: %f", resp.GetCostPerMonth())
    }
}
```

### TestServer (Lower-Level Control)

```go
func TestWithServer(t *testing.T) {
    plugin := NewMyPlugin()
    ts := pluginsdk.NewTestServer(t, plugin)
    defer ts.Close()

    // Use the gRPC client directly
    client := ts.Client()
    resp, err := client.Name(ctx, &pbc.NameRequest{})
    // ...
}
```

### CreateTestResource

```go
// Create a test resource with properties
resource := pluginsdk.CreateTestResource(
    "aws",
    "aws:ec2:Instance",
    map[string]string{
        "instance_type": "t2.micro",
        "region":        "us-east-1",
    },
)
```

### Recommendation History

Implement the optional `RecommendationHistoryProvider` interface to return server-side
lifecycle events through `GetRecommendationHistory`. The request requires a non-empty
`recommendation_id`. Each `LifecycleEvent` carries string `action`, `reason`, `custom_reason`,
and `actor` fields, plus `timestamp` and `expires_at` timestamps when available.

Return an empty `GetRecommendationHistoryResponse` when there are no recorded events.
Event order is unspecified; hosts can merge the events with local history and sort by timestamp.
Plugins that do not implement the provider, including older plugins, return `Unimplemented`,
so hosts can use local history alone.

`PLUGIN_CAPABILITY_RECOMMENDATION_HISTORY` (25, legacy `supports_recommendation_history`) is
inferred when the plugin implements `RecommendationHistorySupport` and
`SupportsRecommendationHistory` returns true. That interface embeds
`RecommendationHistoryProvider`. A plugin that implements only `RecommendationHistoryProvider`
still serves the RPC and leaves the capability unset, so existing providers stay
source-compatible. Embedding `UnimplementedCostSourceServiceServer` promotes
`GetRecommendationHistory` and does not implement `RecommendationHistorySupport`, so the
capability stays unset. `WithCapabilities` replaces inference: an explicit list can include
history when the method returns false, and can omit history when the method returns true.

Standard certification follows the declared capability. When a plugin reports a non-empty
capability list without `PLUGIN_CAPABILITY_RECOMMENDATION_HISTORY`, `RPCCorrectness_GetRecommendationHistory`
expects `Unimplemented`. A provider-only plugin that serves history therefore fails that check
until it declares the capability: implement `SupportsRecommendationHistory` returning true, or
list the capability in `WithCapabilities`.

A `PluginInfoProvider` plugin that returns a non-empty capability list must put
`PLUGIN_CAPABILITY_RECOMMENDATION_HISTORY` in that list itself: `GetPluginInfo` returns a non-empty
provider list unchanged. Only an empty provider list is filled from `WithCapabilities`, or from
inference when no explicit list is set.

### Handler Errors

`Server` calls your optional handlers (`HandleDryRun`, `Supports`, `GetRecommendations`,
`GetBudgets`, `DismissRecommendation`, `GetRecommendationHistory`, `BatchCost`,
`ResolveResourceTypes`, `GetPluginInfo`) and
turns their errors into what the host sees, over gRPC and Connect alike:

| Your handler returns | The host receives |
| --- | --- |
| A gRPC status (`status.Error`, a `%w`-wrapped one, or a type with `GRPCStatus()`) | That code and message |
| `codes.Unimplemented` | The SDK default, as if you did not implement the interface |
| Any other error (plain, context, `codes.Unknown`) | `codes.Internal` with a generic message |

Return a status when the code matters to the host, for example `InvalidArgument` for a request your
plugin cannot price or `NotFound` so the host can try another plugin. Plain errors are logged
server-side and never reach the host, so their text cannot leak. A wrapped status sends only its
own code and message, never the wrapping text.

Do not return a status from an upstream call (a pricing API or another gRPC service) as is. Its
code, message, and details reach the host unchanged and can expose upstream internals. Log the
upstream error and return your own status, for example
`status.Error(codes.Unavailable, "pricing source unavailable")`.

`Unimplemented` means "use the SDK default", not "refuse". For `BatchCost` the default runs your
`GetProjectedCost` or `GetActualCost` once per resource. To refuse a request, return another code,
such as `FailedPrecondition` or `PermissionDenied`.

```go
func (p *MyPlugin) Supports(_ context.Context, req *pbc.SupportsRequest) (*pbc.SupportsResponse, error) {
    if req.GetResource().GetSku() == "" {
        return nil, status.Error(codes.InvalidArgument, "sku is required")
    }
    return &pbc.SupportsResponse{Supported: true}, nil
}
```

Embedding `pbc.UnimplementedCostSourceServiceServer` is safe. Its methods satisfy several of these
interfaces and return `Unimplemented`, so the SDK answers with its defaults: the default `Supports`
response, an empty recommendation list, its own per-resource `BatchCost`, the `TypeRegistry` or an
empty `ResolveResourceTypes` response, your configured `PluginInfo`, and `Unimplemented` for
`GetBudgets`, `DismissRecommendation`, and `GetRecommendationHistory`. Embedding the stub
does not advertise `PLUGIN_CAPABILITY_RECOMMENDATION_HISTORY`.

### Conformance Testing

The pluginsdk package provides adapter functions for running conformance tests directly on your
`Plugin` implementation without manual conversion to the gRPC server interface:

```go
func TestPluginConformance(t *testing.T) {
    plugin := NewMyPlugin()

    // Run basic conformance (core functionality)
    result, err := pluginsdk.RunBasicConformance(plugin)
    if err != nil {
        t.Fatalf("Conformance test error: %v", err)
    }

    // Print formatted report
    pluginsdk.PrintConformanceReport(t, result)

    if !result.Passed() {
        t.Errorf("Basic conformance failed: %d/%d tests passed",
            result.Summary.Passed, result.Summary.Total)
    }
}
```

**Conformance Levels**:

| Level                            | Description                                | Use Case                       |
| -------------------------------- | ------------------------------------------ | ------------------------------ |
| `RunBasicConformance(plugin)`    | Core functionality, required for all       | Minimum validation             |
| `RunStandardConformance(plugin)` | Production-ready (includes error handling) | Production deployments         |
| `RunAdvancedConformance(plugin)` | High performance (strict latency limits)   | Performance-critical scenarios |

**Sample Resource**:

Every check that sends a resource descriptor sends one sample resource. The default is
`aws`/`ec2`/`t3.micro`/`us-east-1`, kept for compatibility. If your plugin does not price it,
pass one it does with `RunConformance`, which takes any level:

```go
func TestPluginConformanceWithSample(t *testing.T) {
    plugin := NewMyPlugin()

    sample := &pbc.ResourceDescriptor{
        Provider:     "custom",
        ResourceType: "instance",
        Sku:          "standard",
        Region:       "region-1",
    }
    result, err := pluginsdk.RunConformance(plugin, pluginsdk.ConformanceLevelStandard,
        pluginsdk.WithSampleResource(sample))
    if err != nil {
        t.Fatalf("Conformance test error: %v", err)
    }
    if !result.Passed() {
        t.Errorf("Standard conformance failed: %d/%d tests passed",
            result.Summary.Passed, result.Summary.Total)
    }
}
```

The `GetActualCost` checks send the sample in `GetActualCostRequest.resource`; no check sends an
actual-cost request without one. An invalid sample resource or an unknown level returns an error
before any check runs. See the
[testing README](../testing/README.md#sample-resource) for the full rules.

**Plugin Name**:

A plugin reports one name, its install name (the plugin directory a host installs it under), from
both `Name()` and its plugin info. The name checks are opt-in: pass your install name with
`WithExpectedName` and every level adds two Basic checks. Without the option neither check runs, so
results and counts stay as they were.

- `RPCCorrectness_NameMatchesExpected` fails when `Name()` differs from the name you pass.
- `RPCCorrectness_NameMatchesPluginInfo` fails when the plugin info name differs from `Name()`. A
  plugin with no plugin info (`GetPluginInfo` answers `Unimplemented`) passes without a comparison.

A failed name check is an ordinary failed check: its error wraps `plugintesting.ErrPluginNameMismatch`
and names both values.

```go
result, err := pluginsdk.RunConformance(NewMyPlugin(), pluginsdk.ConformanceLevelBasic,
    pluginsdk.WithExpectedName("my-plugin"))
```

**Manifest spec version**:

The manifest field `specification.spec_version` and `GetPluginInfo` `spec_version` name one
spec version. The check is opt-in. Pass the manifest version with `WithManifestSpecVersion`
and every level adds one Basic check, `RPCCorrectness_SpecVersionMatchesManifest`. Without
the option the check does not run, so results and counts stay as they were.

The manifest schema writes `0.8.1`. `GetPluginInfo` writes `v0.8.1`. One leading `v` is
ignored. A mismatch wraps `ErrSpecVersionMismatch` and quotes both versions. A plugin with
no plugin info passes without a comparison.

```go
manifest, err := pluginsdk.LoadManifest("plugin.json")
if err != nil {
    t.Fatal(err)
}

result, err := pluginsdk.RunConformance(NewMyPlugin(), pluginsdk.ConformanceLevelBasic,
    pluginsdk.WithManifestSpecVersion(manifest.GetSpecification().GetSpecVersion()))
```

A test that only loads the manifest compares it with the SDK version the binary was built with:

```go
manifest, err := pluginsdk.LoadManifest("plugin.json")
if err != nil {
    t.Fatal(err)
}
if err := pluginsdk.CheckManifestSpecVersion(manifest); err != nil {
    t.Fatal(err)
}
```

`RunConformance(plugin, ...)` builds its server with `NewServer`, so the only plugin info it sees comes
from a `PluginInfoProvider`. To check the `PluginInfo` you pass in `ServeConfig`, give the suite the
same server `Serve` builds:

```go
info := pluginsdk.NewPluginInfo("my-plugin", "v1.0.0")
server := pluginsdk.NewServerWithOptions(NewMyPlugin(), nil, nil, info)
result, err := plugintesting.RunConformance(server, plugintesting.ConformanceLevelBasic,
    plugintesting.WithExpectedName("my-plugin"))
```

**Type Aliases**:

The package re-exports key types from `sdk/go/testing` for convenience:

```go
// Use directly from pluginsdk
var level pluginsdk.ConformanceLevel = pluginsdk.ConformanceLevelStandard
var result *pluginsdk.ConformanceResult
var summary pluginsdk.ResultSummary
var option pluginsdk.ConformanceOption = pluginsdk.WithSampleResource(nil) // nil keeps the default
var nameOption pluginsdk.ConformanceOption = pluginsdk.WithExpectedName("my-plugin")
var specOption pluginsdk.ConformanceOption = pluginsdk.WithManifestSpecVersion(
    manifest.GetSpecification().GetSpecVersion())
```

**Complete Example**:

```go
func TestConformance(t *testing.T) {
    plugin := NewMyPlugin()

    t.Run("Basic", func(t *testing.T) {
        result, err := pluginsdk.RunBasicConformance(plugin)
        if err != nil {
            t.Fatalf("Error: %v", err)
        }
        if result.Summary.Failed > 0 {
            pluginsdk.PrintConformanceReport(t, result)
            t.Fail()
        }
    })

    t.Run("Standard", func(t *testing.T) {
        result, err := pluginsdk.RunStandardConformance(plugin)
        if err != nil {
            t.Fatalf("Error: %v", err)
        }
        pluginsdk.PrintConformanceReport(t, result)
        if result.LevelAchieved < pluginsdk.ConformanceLevelStandard {
            t.Errorf("Expected Standard conformance, achieved: %s",
                result.LevelAchievedStr)
        }
    })
}
```

### Advanced Testing with sdk/go/testing

For more advanced testing scenarios including mock plugins with error injection,
custom configurations, and performance benchmarks, use the `sdk/go/testing` package directly:

```go
import plugintesting "github.com/rshade/finfocus-spec/sdk/go/testing"

// Create configurable mock
mock := plugintesting.NewMockPlugin()
mock.ShouldErrorOnName = true  // Inject errors

// Convert plugin to server and use test harness for in-memory gRPC
plugin := NewMyPlugin()
server := pluginsdk.NewServer(plugin)
harness := plugintesting.NewTestHarness(server)
harness.Start(t)
defer harness.Stop()
```

## Error Helpers

```go
// Resource not supported
err := pluginsdk.NotSupportedError(resource)
// Returns: "resource type X from provider Y is not supported"

// No cost data available
err := pluginsdk.NoDataError("resource-id")
// Returns: "no cost data available for resource resource-id"
```

## Response Builders and Validation

### NewActualCostResponse

Create `GetActualCostResponse` using functional options for explicit control:

```go
import (
    "github.com/rshade/finfocus-spec/sdk/go/pluginsdk"
    pbc "github.com/rshade/finfocus-spec/sdk/go/proto/finfocus/v1"
)

// Plugin found cost data - signal no fallback needed
resp := pluginsdk.NewActualCostResponse(
    pluginsdk.WithResults(results),
    pluginsdk.WithFallbackHint(pbc.FallbackHint_FALLBACK_HINT_NONE),
)

// Plugin has no data - recommend trying other plugins
resp := pluginsdk.NewActualCostResponse(
    pluginsdk.WithFallbackHint(pbc.FallbackHint_FALLBACK_HINT_RECOMMENDED),
)

// Plugin cannot handle this resource type at all
resp := pluginsdk.NewActualCostResponse(
    pluginsdk.WithFallbackHint(pbc.FallbackHint_FALLBACK_HINT_REQUIRED),
)
```

### Billing Account ID on GetActualCost

`GetActualCostRequest.billing_account_id` (field 9) carries the FOCUS billing account id the caller
knows for the resource. FOCUS validation rejects a record with an empty `billing_account_id`, so this
field is where a plugin without its own account data gets that value.

- **Empty**: the caller did not supply one. Do not invent a value. If you cannot build a valid record
  without it, leave `ActualCostResult.FocusRecord` unset and still return the cost.
- **Set**: any FOCUS record you attach must carry exactly this value.
- It is not a filter, it never changes `Cost`, and it is never carried in `Tags`.

```go
func attachFocusRecord(req *pbc.GetActualCostRequest, result *pbc.ActualCostResult,
    builder *pluginsdk.FocusRecordBuilder) {
    if req.GetBillingAccountId() == "" {
        return // no id supplied: return the cost without a FOCUS record
    }
    // builder already holds the billing period, charge, service, and cost fields.
    record, err := builder.
        WithIdentity("", req.GetBillingAccountId(), "").
        WithServiceProvider("Azure").
        Build()
    if err != nil {
        return // record is not valid: still return the cost
    }
    result.FocusRecord = record
}
```

`plugintesting.ValidateActualCostBillingAccount` checks the echo rule for one response, and the
conformance test `RPCCorrectness_GetActualCostBillingAccount` runs it against your plugin.

### Resource Descriptor on GetActualCost

`GetActualCostRequest.resource` (field 11) is the same `ResourceDescriptor` that `GetProjectedCost`
receives, including `attributes`. A plugin that derives actual cost from list price reads the same
inputs on both paths, so the two agree.

- **Set**: read pricing dimensions (`provider`, `resource_type`, `sku`, `region`, `attributes`) from
  it, not from `Tags`. A cloud tag named `region` or `sku` is a label.
- **Unset**: the host sent none. Fall back to `Tags`, `ResourceId`, and `Arn`, as before.
- `Tags` keep their meaning (cloud tags, usable as billing filters), and `ResourceId` stays required.
- The host sends the same `resource` on every page of one query.

```go
func (p *MyPlugin) GetActualCost(
    ctx context.Context,
    req *pbc.GetActualCostRequest,
) (*pbc.GetActualCostResponse, error) {
    if err := pluginsdk.ValidateActualCostRequest(req); err != nil {
        return nil, err
    }
    sku, region := req.GetTags()["sku"], req.GetTags()["region"]
    if resource := req.GetResource(); resource != nil {
        sku, region = resource.GetSku(), resource.GetRegion()
    }
    _, _ = sku, region // price the period from sku and region
    return &pbc.GetActualCostResponse{}, nil
}
```

`ValidateActualCostRequest` checks the descriptor last, after the resource id and time range, with
`ValidateResourceDescriptor`. A request without one, or with one that has no `attributes`, validates
with zero allocations. The conformance test `RPCCorrectness_GetActualCostWithResource` (Standard) sends
a descriptor and passes plugins that ignore it. See
[What Reaches GetActualCost](../../../docs/PROPERTY_MAPPING.md#what-reaches-getactualcost).

### FallbackHint Enum

The `FallbackHint` enum signals to the core system whether it should query other plugins:

| Value | Description |
|-------|-------------|
| `FALLBACK_HINT_UNSPECIFIED` (0) | Default. Treated as "no fallback needed" |
| `FALLBACK_HINT_NONE` (1) | Plugin has data; do not attempt fallback |
| `FALLBACK_HINT_RECOMMENDED` (2) | Plugin has no data; core SHOULD try other plugins |
| `FALLBACK_HINT_REQUIRED` (3) | Plugin cannot handle request; core MUST try fallback |

**Important**: For actual errors (API failures, network timeouts), return a gRPC error instead
of using a fallback hint. Hints are for "no data" scenarios, not system failures.

### Actual Cost Provenance

Check `result.GetCostNotReported()` before adding money. `ImpactMetricProvenance(metric)` returns
unspecified for nil or unknown origins. `ValidateActualCostImpact` checks the marker and metric origins.
See [impact-only results](../../../docs/impact-only.md) for comparison rules.

`ActualCostResult.provenance` says who produced a result's cost: `COST_PROVENANCE_BILLED` for a number
read from the provider's billing data (an open billing period included), `COST_PROVENANCE_ESTIMATED` for
one the plugin computed, such as list price times runtime. Unset means `COST_PROVENANCE_UNSPECIFIED`, the
value every result from an older plugin carries. Each result has its own value, so a response may mix them.

Plugins set it per result with `WithActualCostResultProvenance`. The option does not validate;
`ValidateActualCostResponse` rejects a value outside the enum with an error that wraps
`ErrInvalidCostProvenance` and names the result, for example `results[1].provenance: invalid cost
provenance 7`. `IsValidCostProvenance` is the predicate.

```go
result := &pbc.ActualCostResult{Timestamp: ts, Cost: cost, Source: "my-plugin"}
pluginsdk.ApplyActualCostResultOptions(result,
    pluginsdk.WithActualCostResultProvenance(pbc.CostProvenance_COST_PROVENANCE_BILLED),
)
```

Hosts rank results for one resource as billed, then unspecified, then estimated, with plugin priority
breaking ties within a rank. An estimated result lets the host keep asking later plugins whatever the
fallback hint says. `ActualCostProvenance(result)` reads the value for ranking: a nil result and any
value this SDK does not define return `COST_PROVENANCE_UNSPECIFIED`, and each distinct unknown value is
logged once per process (up to 64 values). Never parse `source` for provenance.

```go
rank := map[pbc.CostProvenance]int{
    pbc.CostProvenance_COST_PROVENANCE_BILLED:      0,
    pbc.CostProvenance_COST_PROVENANCE_UNSPECIFIED: 1,
    pbc.CostProvenance_COST_PROVENANCE_ESTIMATED:   2,
}[pluginsdk.ActualCostProvenance(result)]
```

### Billed Coverage

`GetActualCostResponse.billed_coverage` says which UTC days an answer's billing data covers and which have
finished posting. Plugins set it with `WithBilledCoverage`; the
[plugin developer guide](../../../PLUGIN_DEVELOPER_GUIDE.md) lists the rules. `ValidateActualCostResponse`
checks one response, and `ValidateBilledCoveragePages(pages)` checks all pages of an answer together. Failures
wrap `ErrInvalidBilledCoverage`, `ErrMissingBilledDay`, `ErrEstimatedSettledDay`, or
`ErrBilledCoveragePages`.

A host that keeps history needs two calls. Pass every page of one answer and no others: use a new slice for each
resource and each refetch. A lost page before the last can go unnoticed when the plugin sets no `total_count`.
`KeepableBilledDays(pages)` returns each settled day with its billed results, in date order. It returns no days when
the plugin sets no coverage, and an error when the answer breaks a rule or has pages left to fetch. It also returns an
error when a billed result covers more than its UTC day (`ErrBilledResultNotDaily`) or a [split charge](#split-charges)
is wrong. Such an answer is still valid, so keep counting its costs. Results on a
settled day that are not marked `BILLED` are left out. `ShouldReplaceActualCost(stored, incoming)` decides whether a
new amount replaces a stored one: billed ranks above unspecified, which ranks above estimated, and an amount replaces
one of the same or lower rank.

`ActualCostIterator` yields results, not responses, so collect the pages in its fetch function:

```go
var pages []*pbc.GetActualCostResponse
fetch := func(ctx context.Context, token string, size int32) (*pbc.GetActualCostResponse, error) {
    page, err := client.GetActualCost(ctx, &pbc.GetActualCostRequest{
        ResourceId: "custom-1", Start: start, End: end, PageToken: token, PageSize: size,
    })
    if err != nil {
        return nil, err
    }
    next := page.GetNextPageToken()
    for _, earlier := range pages {
        if next != "" && earlier.GetNextPageToken() == next {
            return nil, pluginsdk.ErrRepeatedPageToken
        }
    }
    pages = append(pages, page)
    return page, nil
}
iter := pluginsdk.NewActualCostIterator(ctx, fetch, 100)
for iter.Next() {
    show(iter.Record())
}
if err := iter.Err(); err != nil {
    return err
}

days, err := pluginsdk.KeepableBilledDays(pages)
if err != nil {
    return err // the plugin broke its promise: keep nothing from this answer
}
for _, day := range days {
    save(day.Day, day.Results)
}
```

`BatchCost` returns the same value in `ActualCostData.billed_coverage`. Copy that message's four other
fields and the coverage into a `GetActualCostResponse` to use it as the first page.

### Split Charges

`ActualCostResult.split_charge` marks a result as one share of a larger charge, such as one day of a monthly support
fee. The plugin divides the charge its own way and marks each share with `WithActualCostResultSplitCharge`; the
[plugin developer guide](../../../PLUGIN_DEVELOPER_GUIDE.md) has an example and lists the rules.

`ValidateSplitCharges(results)` checks the shares of one answer. `ValidateCompleteSplitCharges(results)` also checks
that they total the full charge, so pass it every share. Failures wrap one of these errors:

| Error | Meaning |
| --- | --- |
| `ErrInvalidSplitCharge` | A field is missing or malformed, or the share is outside the charge's period |
| `ErrSplitChargeMismatch` | Shares with one `charge_id` differ in amount, period, method, or currency |
| `ErrSplitChargeExceeded` | The shares total more than the charge |
| `ErrSplitChargeIncomplete` | A complete set of shares totals less than the charge |

Use these checks in tests. `ValidateActualCostResponse` doesn't run them, so a bad split never costs a host the answer.

A host adds `cost` to its totals, as for any result, and never `charge_cost`. To show how much of an answer was billed
directly and how much was divided from a larger charge, when all its results are in one currency:

```go
direct, shared := 0.0, map[string]float64{}
for _, result := range resp.GetResults() {
    if charge := result.GetSplitCharge(); charge != nil {
        shared[charge.GetChargeId()] += result.GetCost()
    } else {
        direct += result.GetCost()
    }
}
```

### Validation Helpers

Validate responses before returning:

```go
// Validate actual cost response
resp := pluginsdk.NewActualCostResponse(
    pluginsdk.WithResults(results),
    pluginsdk.WithFallbackHint(pbc.FallbackHint_FALLBACK_HINT_NONE),
)
if err := pluginsdk.ValidateActualCostResponse(resp); err != nil {
    return nil, status.Errorf(codes.Internal, "invalid response: %v", err)
}

// Validate recommendations
if err := pluginsdk.ValidateRecommendation(rec); err != nil {
    return nil, status.Errorf(codes.Internal, "invalid recommendation: %v", err)
}
```

Available validation functions:

- `ValidateActualCostResponse(resp)` - Validates results are non-nil with non-negative costs and a
  defined `provenance`, and checks `billed_coverage` when it is set
- `ValidateBilledCoveragePages(pages)` - Validates `billed_coverage` over every page of one answer
- `ValidateSplitCharges(results)` - Validates `split_charge` over the results of one answer
- `ValidateCompleteSplitCharges(results)` - Also checks that all shares of a charge total its full amount
- `ValidateRecommendation(rec)` - Validates recommendation has all required fields
- `ValidateResourceRecommendationInfo(res)` - Validates resource info fields
- `ValidateRecommendationImpact(impact)` - Validates impact with ISO 4217 currency and finite,
  non-negative `estimated_savings`. `ValidateRecommendation` alone accepts negative savings, and only
  for the ANOMALY category, where they report a cost overspend

## Caching Hint Helpers (expires_at)

The SDK provides helper functions for checking whether cost data has expired,
enabling callers to manage local caches based on plugin-provided `expires_at` hints.

### Checking Expiration

```go
import "github.com/rshade/finfocus-spec/sdk/go/pluginsdk"

// Check if a cost result has expired
for _, result := range resp.Results {
    if pluginsdk.IsActualCostExpired(result, time.Now()) {
        // Data is stale, re-fetch from plugin
        continue
    }
    // Data is fresh, use cached version
    processResult(result)
}

// Check projected cost expiration
if pluginsdk.IsProjectedCostExpired(projResp, time.Now()) {
    // Pricing data is stale, re-fetch
}
```

### Extracting Expiration Time

```go
// Get TTL for cache management
if expiresAt, ok := pluginsdk.ActualCostExpiresAt(result); ok {
    ttl := time.Until(expiresAt)
    if ttl > 0 {
        cache.SetWithTTL(cacheKey, result, ttl)
    }
    // Past expires_at means data is already stale; skip caching
}

// Get projected cost expiration
if expiresAt, ok := pluginsdk.ProjectedCostExpiresAt(projResp); ok {
    log.Info().Time("expires_at", expiresAt).Msg("pricing valid until")
}
```

### Setting expires_at (Plugin Side)

For actual cost results, set `ExpiresAt` directly or use functional options:

```go
import "google.golang.org/protobuf/types/known/timestamppb"

// Option 1: Direct field assignment
for _, r := range results {
    r.ExpiresAt = timestamppb.New(time.Now().Add(6 * time.Hour))
}

// Option 2: Functional options
pluginsdk.ApplyActualCostResultOptions(result,
    pluginsdk.WithActualCostResultExpiresAt(time.Now().Add(6 * time.Hour)),
)
```

For projected cost responses, use the `WithProjectedCostExpiresAt` option:

```go
resp := pluginsdk.NewGetProjectedCostResponse(
    pluginsdk.WithProjectedCostExpiresAt(endOfBillingCycle()),
)
```

### Behavior Summary

| Input | `IsExpired` returns | `ExpiresAt` returns |
|-------|---------------------|---------------------|
| nil result/response | `false` | `zero, false` |
| nil expires_at | `false` | `zero, false` |
| Future timestamp | `false` | `time, true` |
| Past timestamp | `true` | `time, true` |

## Cost Breakdown Helpers (cost_breakdown)

`GetProjectedCostResponse.cost_breakdown` reports the monthly cost of each named component that
makes up `cost_per_month`, so consumers never have to parse component costs out of the free-text
`billing_detail`. An empty map means "no breakdown available". It never means zero cost, and
plugins that never set it stay valid.

### Rules

`ValidateGetProjectedCostResponse` and `ValidateEstimateCostResponse` enforce these rules as hard
errors. Both call the same rule. Projected responses compare the sum with `cost_per_month`.
Estimate responses compare it with `cost_monthly`.

| Rule | Constraint | Error |
|------|------------|-------|
| Entry count | At most 32 entries | `ErrCostBreakdownTooManyEntries` |
| Key format | 1-64 bytes, lowercase snake_case: `[a-z][a-z0-9_]*` | `ErrCostBreakdownInvalidKey` |
| Values | Finite and `>= 0`, with discounts already applied | `ErrCostBreakdownInvalidValue` |
| Sum | Within `max(0.01, 0.001 × total)` of the monthly total | `ErrCostBreakdownSumMismatch` |
| Dry run | Empty when `dry_run_result` is set on a projected response | `ErrCostBreakdownWithDryRun` |

`EstimateCostResponse` has no dry-run result, so that exclusion does not apply to estimates.
Values are monthly costs in the response `currency`, on the same basis as the monthly total. There
is no per-component currency. The map is not checked against `price_options`.

### Recommended Component Names

`compute`, `storage`, `root_volume`, `network`, `license`, `request`, `data_transfer`

The list is not exhaustive. Any name that matches the key format is valid, and consumers MUST
accept names they do not recognize.

### Setting a Breakdown (Plugin Side)

Use `WithProjectedCostBreakdown`. It copies the map and does not validate, because the sum rule
depends on `cost_per_month`, which another option sets. Validate the finished response:

```go
// EC2 t3.micro plus an 8 GB gp2 root volume
resp := pluginsdk.NewGetProjectedCostResponse(
    pluginsdk.WithProjectedCostDetails(0.0104, "USD", 8.392, "On-demand Linux + 8GB gp2 root"),
    pluginsdk.WithProjectedCostBreakdown(map[string]float64{
        "compute":     7.592,
        "root_volume": 0.80,
    }),
)
if err := pluginsdk.ValidateGetProjectedCostResponse(resp); err != nil {
    return nil, status.Errorf(codes.Internal, "invalid response: %v", err)
}

// Standalone EBS volume: a single component equal to the total
resp = pluginsdk.NewGetProjectedCostResponse(
    pluginsdk.WithProjectedCostDetails(0.08, "USD", 8.0, "100GB gp3"),
    pluginsdk.WithProjectedCostBreakdown(map[string]float64{"storage": 8.0}),
)
```

Check for a specific rule with `errors.Is`:

```go
err := pluginsdk.ValidateGetProjectedCostResponse(resp)
if errors.Is(err, pluginsdk.ErrCostBreakdownSumMismatch) {
    // Components do not add up to cost_per_month
}
```

`billing_detail` is unchanged. Plugins may keep describing components there for human readers.

### Estimate cost breakdown

Use `WithEstimateCostBreakdown`. It copies the map and does not validate. The sum is compared with
`cost_monthly`. There is no dry-run exclusion on this message.

```go
resp := pluginsdk.NewEstimateCostResponse(
    pluginsdk.WithEstimateCost("USD", 8.392),
    pluginsdk.WithEstimateCostBreakdown(map[string]float64{
        "compute":     7.592,
        "root_volume": 0.80,
    }),
)
if err := pluginsdk.ValidateEstimateCostResponse(resp); err != nil {
    return nil, status.Errorf(codes.Internal, "invalid response: %v", err)
}
```

## Price Option Helpers (price_options)

`GetProjectedCostResponse.price_options` (field 16) and `EstimateCostResponse.price_options`
(field 6) list alternative retail prices for the same resource, such as on-demand, reservation,
and savings-plan rates. Each entry is a `PriceOption`.

The list is advisory. It is never summed into, and never replaces, `cost_per_month` or
`cost_monthly`, which stay the one selected price. This is the difference from `cost_breakdown`:
a breakdown splits the selected price into components that must add up to it, while price options
are other prices a buyer could choose instead. An empty list means the plugin did not supply
alternatives, and plugins that never set it stay valid.

### Fields

| Field | Meaning |
|-------|---------|
| `category` | `FocusPricingCategory`: STANDARD (on-demand), COMMITTED (reservation, savings plan), DYNAMIC (spot) |
| `model` | Provider pricing model name, such as `Consumption`, `Reservation`, `SavingsPlan` (free text) |
| `term` | Empty when the model has no term; otherwise the provider's term string, such as `1 Year` |
| `unit_price` | Price per unit on the same basis as the parent response |
| `monthly_cost` | This option's monthly cost; never added to the parent's monthly cost |
| `upfront_cost` | Amount charged up front for the term; 0 when there is none |
| `savings_fraction` | `(primary - option) / primary`, unrounded; negative when the option costs more |

`savings_fraction` is computed by the plugin. The primary is the parent's selected price:

- `GetProjectedCostResponse`: the parent `unit_price` compared to the option's `unit_price`
- `EstimateCostResponse`, which has no unit price: `cost_monthly` compared to the option's `monthly_cost`

When the primary is 0, report `savings_fraction` as 0. A reservation published as a term total
goes in `upfront_cost`, with `unit_price` set to the hourly equivalent. The list may include an
entry for the selected price itself (`savings_fraction` 0); consumers must not count it twice.

### Rules

`ValidateGetProjectedCostResponse` and `ValidateEstimateCostResponse` enforce these rules as hard
errors. They check entries in index order and report the first failure with its index and field,
for example `price_options[1].upfront_cost`.

| Rule | Constraint | Error |
|------|------------|-------|
| Entry | Not nil | `ErrPriceOptionNil` |
| `unit_price`, `monthly_cost`, `upfront_cost` | Finite and `>= 0` | `ErrPriceOptionInvalidValue` |
| `savings_fraction` | Finite; may be negative | `ErrPriceOptionInvalidValue` |
| Dry run (projected cost only) | Empty when `dry_run_result` is set | `ErrPriceOptionsWithDryRun` |

The validators do not check `category`, `model`, or `term`, do not recompute `savings_fraction`,
and never compare the list to the selected price or to `cost_breakdown`. Validation does not
allocate, with or without options.

### Setting Price Options (Plugin Side)

`WithProjectedCostPriceOptions` and `WithEstimatePriceOptions` deep-copy their arguments and do
not validate. Validate the finished response.

Azure D2s v5 in East US, with the Consumption price selected:

```go
const consumption = 0.096 // per hour
resp := pluginsdk.NewGetProjectedCostResponse(
    pluginsdk.WithProjectedCostDetails(consumption, "USD", 70.08, "Consumption"),
    pluginsdk.WithProjectedCostPriceOptions(
        &pbc.PriceOption{
            Category:        pbc.FocusPricingCategory_FOCUS_PRICING_CATEGORY_COMMITTED,
            Model:           "Reservation",
            Term:            "1 Year",
            UnitPrice:       0.0573, // 502.00 term total / 8760 hours
            MonthlyCost:     41.83,
            UpfrontCost:     502.00,
            SavingsFraction: (consumption - 0.0573) / consumption,
        },
        &pbc.PriceOption{
            Category:        pbc.FocusPricingCategory_FOCUS_PRICING_CATEGORY_COMMITTED,
            Model:           "SavingsPlan",
            Term:            "3 Years",
            UnitPrice:       0.0612,
            MonthlyCost:     44.68,
            SavingsFraction: (consumption - 0.0612) / consumption,
        },
    ),
)
if err := pluginsdk.ValidateGetProjectedCostResponse(resp); err != nil {
    return nil, status.Errorf(codes.Internal, "invalid response: %v", err)
}
```

AWS t3.micro on `EstimateCost`, with the On-Demand price selected (illustrative rates):

```go
const onDemandMonthly = 7.592 // 0.0104 per hour
resp := pluginsdk.NewEstimateCostResponse(
    pluginsdk.WithEstimateCost("USD", onDemandMonthly),
    pluginsdk.WithEstimatePriceOptions(
        &pbc.PriceOption{
            Category:        pbc.FocusPricingCategory_FOCUS_PRICING_CATEGORY_COMMITTED,
            Model:           "Reserved Instance",
            Term:            "1 Year",
            UnitPrice:       0.0065,
            MonthlyCost:     4.745,
            UpfrontCost:     56.94,
            SavingsFraction: (onDemandMonthly - 4.745) / onDemandMonthly,
        },
        &pbc.PriceOption{
            Category:        pbc.FocusPricingCategory_FOCUS_PRICING_CATEGORY_COMMITTED,
            Model:           "Compute Savings Plan",
            Term:            "3 Years",
            UnitPrice:       0.0052,
            MonthlyCost:     3.796,
            SavingsFraction: (onDemandMonthly - 3.796) / onDemandMonthly,
        },
    ),
)
if err := pluginsdk.ValidateEstimateCostResponse(resp); err != nil {
    return nil, status.Errorf(codes.Internal, "invalid response: %v", err)
}
```

Check for a specific rule with `errors.Is`:

```go
err := pluginsdk.ValidateGetProjectedCostResponse(resp)
if errors.Is(err, pluginsdk.ErrPriceOptionInvalidValue) {
    // An option has a NaN, infinite, or negative price
}
```

## Region Prices (region_prices)

`GetProjectedCostResponse.region_prices` (field 17) and `EstimateCostResponse.region_prices`
(field 7) list the same resource's retail price in other regions. The list is advisory. The primary
cost fields stay the requested region's price, and no rule ties the rows to them, so the rows are
never summed or compared. An empty list means the plugin supplied no other regions.

```go
resp := pluginsdk.NewGetProjectedCostResponse(
    pluginsdk.WithProjectedCostDetails(0.096, "USD", 70.08, "Standard_B2s in eastus2"),
    pluginsdk.WithProjectedCostRegionPrices(
        &pbc.RegionPrice{Region: "eastus", UnitPrice: 0.09, MonthlyCost: 65.70, Currency: "USD"},
        &pbc.RegionPrice{Region: "westeurope", UnitPrice: 0.11, MonthlyCost: 80.30, Currency: "EUR"},
    ),
)
if err := pluginsdk.ValidateGetProjectedCostResponse(resp); err != nil {
    return nil, err
}
```

`WithEstimateCostRegionPrices` does the same for `EstimateCostResponse`. Both options deep-copy the
rows and do not validate. `ValidateGetProjectedCostResponse` and `ValidateEstimateCostResponse`
reject a row that:

- is nil
- has an empty `region`
- has a `unit_price` or `monthly_cost` that is NaN, infinite, or negative (zero is a real price)
- has a `currency` that is not an ISO 4217 code (rows are never converted to the parent currency)

Errors wrap `ErrInvalidRegionPrice` and name `region_prices[i]` and the field. A dry-run projected
response that carries rows fails with `ErrRegionPricesWithDryRun`. Omit a region you could not
price instead of sending a zero row. Validation does not reject duplicate regions, but list each
region once. A response without rows validates as before, with 0 allocations.

## On-Demand Equivalent

For a DYNAMIC spot result, `on_demand_equivalent_monthly_cost` gives the same resource's STANDARD
on-demand monthly price in the response currency and on the same monthly basis as the
primary cost. It is present only when the plugin knows that price. An absent value means savings
cannot be shown; a present `0.0` is a real price, so check pointer presence rather than the getter.
The field is advisory, never summed into the primary cost, and is not cross-checked with
`price_options`. It should agree with a STANDARD option describing the same equivalent. No rule
requires the on-demand price to exceed the spot price.

```go
resp := pluginsdk.NewGetProjectedCostResponse(
    pluginsdk.WithProjectedCostDetails(0.05, "USD", 36.50, "spot instance"),
    pluginsdk.WithProjectedCostPricingCategory(pbc.FocusPricingCategory_FOCUS_PRICING_CATEGORY_DYNAMIC),
    pluginsdk.WithProjectedCostOnDemandEquivalent(70.08),
)
if err := pluginsdk.ValidateGetProjectedCostResponse(resp); err != nil {
    return nil, err
}
```

For estimates, use `WithOnDemandEquivalent` and `ValidateEstimateCostResponse`. The options do not
validate or panic; validation rejects NaN, infinity, negative values, and a present value on any
non-DYNAMIC category with `ErrOnDemandEquivalentInvalidValue` or
`ErrOnDemandEquivalentInvalidCategory`. DYNAMIC with the field unset remains valid for legacy
plugins. `CheckOnDemandEquivalentConsistency` warns when a DYNAMIC response lacks the field.

## Pagination Helpers

The SDK provides pagination helpers for both `GetRecommendations` and `GetActualCost` RPCs.

### Plugin-Side: PaginateActualCosts

Use `PaginateActualCosts` in your plugin's `GetActualCost` handler to paginate results:

```go
func (p *MyPlugin) GetActualCost(
    ctx context.Context,
    req *pbc.GetActualCostRequest,
) (*pbc.GetActualCostResponse, error) {
    allResults, err := p.fetchCostData(ctx, req)
    if err != nil {
        return nil, err
    }
    page, nextToken, totalCount, err := pluginsdk.PaginateActualCosts(
        allResults, req.PageSize, req.PageToken,
    )
    if err != nil {
        return nil, status.Errorf(codes.InvalidArgument, "%v", err)
    }
    return pluginsdk.NewActualCostResponse(
        pluginsdk.WithResults(page),
        pluginsdk.WithNextPageToken(nextToken),
        pluginsdk.WithTotalCount(totalCount),
    ), nil
}
```

Constants:

- `DefaultPageSize = 50` - Used when `page_size` is 0 with a non-empty `page_token`
  (i.e., when pagination has been explicitly started)
- `MaxPageSize = 1000` - Maximum allowed page size (larger values are clamped)
- When both `page_size <= 0` AND `page_token == ""` (proto3 defaults), the helper
  returns all results for backward compatibility with legacy/unpaginated callers

### Host-Side: ActualCostIterator

Use `ActualCostIterator` to consume paginated responses without managing tokens manually:

```go
iter := pluginsdk.NewActualCostIterator(ctx,
    func(ctx context.Context, pageToken string, pageSize int32) (*pbc.GetActualCostResponse, error) {
        return client.GetActualCost(ctx, &pbc.GetActualCostRequest{
            ResourceId: "i-abc123",
            PageSize:   pageSize,
            PageToken:  pageToken,
        })
    },
    100, // page size
)

for iter.Next() {
    record := iter.Record()
    // process record
}
if err := iter.Err(); err != nil {
    // handle error
}
fmt.Printf("Total records: %d\n", iter.TotalCount())
```

`TotalCount()` reflects the most recent page response; for a stable final value,
read it after the iteration loop completes.

### Response Options

- `WithNextPageToken(token)` - Sets the continuation token on the response
- `WithTotalCount(count)` - Sets the total record count on the response

### Token Opacity

Page tokens (`page_token` / `NextPageToken`) are **opaque** values. Clients MUST NOT
parse, construct, modify, or persist tokens across sessions. The internal token format
may change between SDK versions without notice.

The correct usage pattern is pass-through: take the `NextPageToken` from a response and
pass it unchanged as the `PageToken` in the next request. Submitting an invalid or
malformed token returns an `InvalidArgument` gRPC error.

```go
// Correct: pass token through unchanged
nextReq.PageToken = resp.GetNextPageToken()

// Incorrect: never decode, construct, or modify tokens
// decoded, _ := base64.StdEncoding.DecodeString(resp.GetNextPageToken()) // DON'T
// offset, _ := strconv.Atoi(string(decoded)) // DON'T
```

### Edge Cases and Safety

| Scenario | Behavior |
|---|---|
| `page_size=0` AND `page_token=""` | All results returned (backward compatibility with legacy callers) |
| `page_size=0` AND `page_token!=""` | Uses `DefaultPageSize` (50) from the provided token offset |
| `page_size > MaxPageSize` (1000) | Clamped to `MaxPageSize`; a warning is logged |
| Empty page with continuation token | Iterator skips and fetches next page (up to 10 consecutive empty pages) |
| 10+ consecutive empty pages | Iterator stops with an error to prevent infinite loops |
| Data changes mid-iteration | Results may contain duplicates or gaps; pagination is not transactional |
| Out-of-bounds page token offset | Returns empty results with no `NextPageToken` (graceful termination) |
| Context cancellation during fetch | Iterator stops and returns the context error via `Err()` |

### Migration Guide

To add pagination support to an existing plugin:

1. **Wrap results** with `PaginateActualCosts()` in your `GetActualCost` handler:

   ```go
   page, nextToken, totalCount, err := pluginsdk.PaginateActualCosts(
       allResults, req.PageSize, req.PageToken,
   )
   ```

2. **Return pagination fields** in the response:

   ```go
   return pluginsdk.NewActualCostResponse(
       pluginsdk.WithResults(page),
       pluginsdk.WithNextPageToken(nextToken),
       pluginsdk.WithTotalCount(totalCount),
   ), nil
   ```

3. **No changes needed for existing callers** — when both `page_size=0` and
   `page_token=""` (proto3 defaults), all results are returned as before.

4. **Validate with the conformance suite**:

   ```bash
   go test -v -run TestActualCost ./sdk/go/pluginsdk/
   ```

## FOCUS 1.2 Cost Records

The SDK includes a comprehensive `FocusRecordBuilder` for constructing FinOps FOCUS 1.2 compliant cost records.
FOCUS (FinOps Open Cost and Usage Specification) is a standard for cloud billing data.

### Quick Start

```go
import (
    "github.com/rshade/finfocus-spec/sdk/go/pluginsdk"
    pbc "github.com/rshade/finfocus-spec/sdk/go/proto/finfocus/v1"
)

builder := pluginsdk.NewFocusRecordBuilder()

// Set mandatory fields
builder.WithIdentity("AWS", "123456789012", "Production Account")
builder.WithBillingPeriod(billingStart, billingEnd, "USD")
builder.WithChargePeriod(chargeStart, chargeEnd)
builder.WithChargeDetails(
    pbc.FocusChargeCategory_FOCUS_CHARGE_CATEGORY_USAGE,
    pbc.FocusPricingCategory_FOCUS_PRICING_CATEGORY_STANDARD,
)
builder.WithService(pbc.FocusServiceCategory_FOCUS_SERVICE_CATEGORY_COMPUTE, "Amazon EC2")
builder.WithFinancials(73.0, 80.0, 70.0, "USD", "INV-2025-11")
builder.WithContractedCost(65.0)  // New in FOCUS 1.2

record, err := builder.Build()
```

### FOCUS 1.2 Column Coverage

The `FocusCostRecord` proto message implements all 57 columns defined in FOCUS 1.2:

| Category             | Mandatory | Recommended | Conditional |
| -------------------- | --------- | ----------- | ----------- |
| Identity & Hierarchy | 3         | 0           | 4           |
| Billing Period       | 3         | 0           | 0           |
| Charge Period        | 2         | 0           | 0           |
| Charge Details       | 3         | 1           | 0           |
| Pricing              | 0         | 0           | 10          |
| Service & Product    | 1         | 0           | 3           |
| Resource Details     | 0         | 0           | 3           |
| SKU Details          | 0         | 0           | 4           |
| Location             | 0         | 0           | 3           |
| Financial Amounts    | 2         | 0           | 3           |
| Consumption/Usage    | 0         | 0           | 2           |
| Commitment Discounts | 0         | 0           | 7           |
| Capacity Reservation | 0         | 0           | 2           |
| Invoice              | 0         | 0           | 2           |
| Metadata             | 0         | 0           | 1           |
| **Total**            | **14**    | **1**       | **42**      |

### Builder Methods by Category

**Mandatory Fields (14 columns)**:

| Method                                                         | Fields Set                                            | FOCUS Section |
| -------------------------------------------------------------- | ----------------------------------------------------- | ------------- |
| `WithIdentity(provider, accountID, accountName)`               | ProviderName, BillingAccountId, BillingAccountName    | 2.1           |
| `WithBillingPeriod(start, end, currency)`                      | BillingPeriodStart, BillingPeriodEnd, BillingCurrency | 2.2           |
| `WithChargePeriod(start, end)`                                 | ChargePeriodStart, ChargePeriodEnd                    | 2.3           |
| `WithChargeDetails(chargeCat, pricingCat)`                     | ChargeCategory, PricingCategory                       | 2.4           |
| `WithChargeClassification(class, desc, freq)`                  | ChargeClass, ChargeDescription                        | 2.4           |
| `WithService(category, name)`                                  | ServiceCategory, ServiceName                          | 2.6           |
| `WithFinancials(billed, list, effective, currency, invoiceID)` | BilledCost, ListCost, EffectiveCost                   | 2.10          |
| `WithContractedCost(cost)`                                     | ContractedCost                                        | 3.20          |

**Conditional Fields - New in FOCUS 1.2**:

| Method                                                   | Fields Set                                       | FOCUS Section |
| -------------------------------------------------------- | ------------------------------------------------ | ------------- |
| `WithBillingAccountType(type)`                           | BillingAccountType                               | 3.3           |
| `WithSubAccountType(type)`                               | SubAccountType                                   | 3.45          |
| `WithCapacityReservation(id, status)`                    | CapacityReservationId, CapacityReservationStatus | 3.6, 3.7      |
| `WithCommitmentDiscountDetails(qty, status, type, unit)` | CommitmentDiscountQuantity, Status, Type, Unit   | 3.14-3.19     |
| `WithContractedUnitPrice(price)`                         | ContractedUnitPrice                              | 3.21          |
| `WithPricingCurrency(currency)`                          | PricingCurrency                                  | 3.34          |
| `WithPricingCurrencyPrices(contracted, effective, list)` | PricingCurrency\*Prices                          | 3.35-3.37     |
| `WithPublisher(publisher)`                               | Publisher                                        | 3.39          |
| `WithServiceSubcategory(subcategory)`                    | ServiceSubcategory                               | 3.43          |
| `WithSkuDetails(meter, priceDetails)`                    | SkuMeter, SkuPriceDetails                        | 3.46, 3.48    |

**Other Conditional Fields**:

| Method                                       | Fields Set                                  | FOCUS Section |
| -------------------------------------------- | ------------------------------------------- | ------------- |
| `WithSubAccount(id, name)`                   | SubAccountId, SubAccountName                | 2.1           |
| `WithLocation(regionID, regionName, az)`     | RegionId, RegionName, AvailabilityZone      | 2.9           |
| `WithResource(id, name, type)`               | ResourceId, ResourceName, ResourceType      | 2.7           |
| `WithSKU(skuID, skuPriceID)`                 | SkuId, SkuPriceId                           | 2.8           |
| `WithPricing(quantity, unit, listUnitPrice)` | PricingQuantity, PricingUnit, ListUnitPrice | 2.5           |
| `WithUsage(quantity, unit)`                  | ConsumedQuantity, ConsumedUnit              | 2.11          |
| `WithCommitmentDiscount(category, id, name)` | CommitmentDiscount\*                        | 2.12          |
| `WithInvoice(id, issuer)`                    | InvoiceId, InvoiceIssuer                    | 2.13          |
| `WithTag(key, value)` / `WithTags(map)`      | Tags                                        | 2.14          |
| `WithExtension(key, value)`                  | ExtendedColumns                             | 2.14          |

### Validation

The builder validates mandatory fields and business rules on `Build()`.
All validation errors are `*ValidationError` instances that can be inspected with
`errors.As` for structured field access (`FieldName`, `Constraint`, etc.).
Only errors created via `NewValidationErrorWithCause` wrap a sentinel, enabling
`errors.Is` to match through the chain; `NewValidationError` yields structured
errors without a wrapped sentinel, so `errors.Is` will not match sentinels on those:

```go
import (
    "errors"
    "fmt"

    "github.com/rshade/finfocus-spec/sdk/go/pluginsdk"
)

record, err := builder.Build()
if err != nil {
    // Extract structured error details
    var valErr *pluginsdk.ValidationError
    if errors.As(err, &valErr) {
        fmt.Printf("Field %s: %s\n", valErr.FieldName, valErr.Constraint)
    }

    // Match sentinel errors (backward compatible)
    if errors.Is(err, pluginsdk.ErrEffectiveCostExceedsBilledCost) {
        // handle cost hierarchy violation
    }
}
```

**Validated Rules**:

- BillingAccountId is required
- ChargePeriod (start/end) is required
- ServiceCategory must be specified (not UNSPECIFIED)
- ChargeCategory must be specified (not UNSPECIFIED)
- BillingCurrency is required
- Usage records must have non-zero ConsumedQuantity

### Migration Guide

If you're updating from an earlier version without FOCUS 1.2 support:

**New Mandatory Field**: `ContractedCost` is now mandatory in FOCUS 1.2. Add it to all records:

```go
builder.WithContractedCost(65.0)
```

**New Builder Methods**: 11 new builder methods for FOCUS 1.2 columns:

- `WithContractedCost`
- `WithBillingAccountType`
- `WithSubAccountType`
- `WithCapacityReservation`
- `WithCommitmentDiscountDetails`
- `WithContractedUnitPrice`
- `WithPricingCurrency`
- `WithPricingCurrencyPrices`
- `WithPublisher`
- `WithServiceSubcategory`
- `WithSkuDetails`

### Troubleshooting

**Common Validation Errors**:

| FieldName              | Constraint                           | Cause                                     | Solution                                         |
| ---------------------- | ------------------------------------ | ----------------------------------------- | ------------------------------------------------ |
| `billing_account_id`   | `required`                           | Missing identity                          | Call `WithIdentity()`                            |
| `charge_period.start`  | `required`                           | Missing charge period start               | Call `WithChargePeriod()`                        |
| `charge_period.end`    | `required`                           | Missing charge period end                 | Call `WithChargePeriod()`                        |
| `service_category`     | `required`                           | Unspecified category                      | Call `WithService()` or `WithServiceCategory()`  |
| `charge_category`      | `required`                           | Unspecified category                      | Call `WithChargeDetails()`                       |
| `billing_currency`     | `required`                           | Missing currency                          | Call `WithBillingPeriod()` or `WithFinancials()` |
| `consumed_quantity`    | `must be positive for usage charges` | Zero or negative usage for Usage category | Set positive usage via `WithUsage()`             |

### Complete Example

See `examples/plugins/focus_example.go` for a comprehensive example demonstrating all 57 FOCUS 1.2 columns.

## FOCUS 1.3 Extensions

The SDK extends FOCUS 1.2 support with new FOCUS 1.3 columns for split cost allocation,
provider identification, and contract commitment tracking.

### New FOCUS 1.3 Columns

| Column                 | Builder Method                      | Purpose                                     |
| ---------------------- | ----------------------------------- | ------------------------------------------- |
| AllocatedMethodId      | `WithAllocation(methodId, details)` | Allocation methodology identifier           |
| AllocatedMethodDetails | `WithAllocation(methodId, details)` | Human-readable allocation description       |
| AllocatedResourceId    | `WithAllocatedResource(id, name)`   | Target resource receiving allocated cost    |
| AllocatedResourceName  | `WithAllocatedResource(id, name)`   | Display name of allocated resource          |
| AllocatedTags          | `WithAllocatedTags(tags)`           | Tags for the allocated resource             |
| ServiceProviderName    | `WithServiceProvider(name)`         | Entity providing the service (ISV/reseller) |
| HostProviderName       | `WithHostProvider(name)`            | Entity hosting the resource (cloud vendor)  |
| ContractApplied        | `WithContractApplied(commitmentId)` | Link to ContractCommitment record           |

### Deprecated Fields (FOCUS 1.3)

| Deprecated Field | Replacement             | Migration                                                            |
| ---------------- | ----------------------- | -------------------------------------------------------------------- |
| `provider_name`  | `service_provider_name` | Use `WithServiceProvider()` instead of `WithIdentity()` for provider |
| `publisher`      | `host_provider_name`    | Use `WithHostProvider()` instead of `WithPublisher()`                |

When both deprecated and replacement fields are set, a warning is logged and the FOCUS 1.3
field takes precedence. FOCUS 1.4 removes both deprecated columns; validation accepts
`service_provider_name` in place of `provider_name` (see
[FOCUS 1.4 Cost and Usage Columns](#focus-14-cost-and-usage-columns)).

### FOCUS 1.3 Usage Examples

**Split Cost Allocation**:

```go
// Allocate shared infrastructure costs to workloads
builder := pluginsdk.NewFocusRecordBuilder()
builder.
    WithIdentity("AWS", "123456789012", "Shared Services").
    WithAllocation("proportional-cpu", "Costs split by CPU utilization percentage").
    WithAllocatedResource("workload-123", "Frontend Application").
    WithAllocatedTags(map[string]string{
        "team":        "frontend",
        "environment": "production",
    })

record, err := builder.Build()
```

**Marketplace Provider Identification**:

```go
// Distinguish ISV from hosting provider in marketplace scenarios
builder := pluginsdk.NewFocusRecordBuilder()
builder.
    WithServiceProvider("Datadog").      // ISV selling via marketplace
    WithHostProvider("AWS").             // Cloud platform hosting the service
    WithService(pbc.FocusServiceCategory_FOCUS_SERVICE_CATEGORY_OBSERVABILITY, "Datadog APM")

record, err := builder.Build()
```

**Contract Commitment Link**:

```go
// Link cost record to a contract commitment
builder := pluginsdk.NewFocusRecordBuilder()
builder.
    WithContractApplied("commit-2025-ri-001")  // References ContractCommitment.ContractCommitmentId

record, err := builder.Build()
```

### Validation Rules

- **Allocation**: If `AllocatedMethodId` is set, `AllocatedResourceId` must also be set
- **Deprecation**: Warnings logged when deprecated + replacement fields both present
- **ContractApplied**: Treated as opaque reference (no cross-dataset validation)

## FOCUS 1.4 Cost and Usage Columns

FOCUS 1.4 adds two Cost and Usage columns and removes `ProviderName` and `PublisherName`. The
wire change is additive: `provider_name` (field 1) and `publisher` (field 55) stay, deprecated.
`invoice_issuer` (field 40) carries the column FOCUS 1.4 renames to `InvoiceIssuerName`.

| Column                              | Builder Method                                         | Purpose                                        |
| ----------------------------------- | ------------------------------------------------------ | ---------------------------------------------- |
| InvoiceDetailId                     | `WithInvoiceDetailID(invoiceDetailID)`                 | Invoice line item this cost row contributes to |
| CommitmentProgramEligibilityDetails | `WithCommitmentProgramEligibilityDetails(detailsJSON)` | JSON object of eligible commitment programs    |

Both setters store the value as given, without validating or allocating. `Build()` and
`ValidateFocusRecord` apply these rules:

| Rule                                                                             | Error                                                  |
| -------------------------------------------------------------------------------- | ------------------------------------------------------ |
| `service_provider_name` or the deprecated `provider_name` is set                 | `*ValidationError` with `FieldName == "provider_name"` |
| `commitment_program_eligibility_details`, when set, is a well-formed JSON object | `ErrInvalidCommitmentProgramEligibilityDetails`        |
| `invoice_detail_id`, when set, has an `invoice_id`                               | `ErrInvoiceIDMissingForInvoiceDetail`                  |

Both sentinels work with `errors.Is`, and `errors.As` extracts the `*ValidationError`. The checks
allocate nothing on valid records. Matching `ProgramType` against `commitment_discount_type` and
the other cross-row FOCUS 1.4 rules are the producer's responsibility.

```go
// A FOCUS 1.4 record: no ProviderName, invoice line link, eligibility details
builder := pluginsdk.NewFocusRecordBuilder()
builder.
    WithIdentity("", "123456789012", "Production"). // FOCUS 1.4 has no ProviderName
    WithServiceProvider("AWS").
    WithInvoice("INV-2026-09", "Amazon Web Services, Inc.").
    WithInvoiceDetailID("INV-2026-09-L3").
    WithCommitmentProgramEligibilityDetails(
        `{"CommitmentPrograms":[{"ProgramType":"Savings Plan"}]}`,
    )

record, err := builder.Build()
if errors.Is(err, pluginsdk.ErrInvalidCommitmentProgramEligibilityDetails) {
    // the eligibility value is not a JSON object
}
```

`FocusFieldNames()` includes `invoice_detail_id` and `commitment_program_eligibility_details`.
See `ExampleFocusRecordBuilder_WithCommitmentProgramEligibilityDetails` for a runnable example and
the [FOCUS column reference](../../../docs/focus-columns.md#focus-14-changes-cost-and-usage) for
the full FOCUS 1.4 change list.

## FOCUS 1.5 Cost and Usage Columns

FOCUS 1.5 adds four Cost and Usage columns (fields 69 to 72; 73 to 80 stay held).

| Column               | Builder Method                       | Purpose                                                  |
| -------------------- | ------------------------------------ | -------------------------------------------------------- |
| AllocatedServiceName | `WithAllocatedServiceName(name)`     | Service that receives cost in a split cost allocation    |
| PrincipalId          | `WithPrincipalID(principalID)`       | Identifier of the principal that made the request        |
| CredentialId         | `WithCredentialID(credentialID)`     | Identifier of the credential presented on the request    |
| RequesterDetails     | `WithRequesterDetails(detailsJSON)`  | JSON array describing the requester (personal data)      |

The setters store the value as given. `Build()` and `ValidateFocusRecord` apply these rules:

| Rule                                                                              | Error                                  |
| --------------------------------------------------------------------------------- | -------------------------------------- |
| `allocated_service_name` set requires `allocated_method_id` set                   | `ErrAllocatedServiceNameWithoutMethod` |
| `principal_id` or `credential_id` set requires `requester_details` set            | `ErrRequesterDetailsMissing`           |
| `requester_details` matches the FOCUS 1.5 `RequesterDetailsObject` schema and IDs | `ErrInvalidRequesterDetails`           |

A FOCUS 1.3 allocation record that sets `allocated_method_id` without `allocated_service_name`
stays valid: the SDK does not enforce that direction of the FOCUS 1.5 rule. Requester-details
errors name the entry index and the rule and never quote the value, which can hold names and
email addresses. Do not log it. Records without the four columns skip these rules and allocate
nothing. The full rule list is in [FOCUS 1.5 Changes](../../../docs/focus-columns.md#focus-15-changes-cost-and-usage).

```go
builder.
    WithAllocation("proportional-cpu", "split by CPU").
    WithAllocatedResource("pod-1", "Pod 1").
    WithAllocatedServiceName("Compute").
    WithPrincipalID("user-0001").
    WithCredentialID("key-0001").
    WithRequesterDetails(`[{"key":"Principal","value":{"Type":"User"}},` +
        `{"key":"Credential","value":{"Type":"API Key"}}]`)
```

FOCUS 1.5 also changes two existing rules:

- **Consumption currency.** `pricing_currency` accepts a consumption currency such as `Credits`
  as well as an ISO 4217 code, but rejects a case variant of an ISO code (`usd`).
  `IsValidPricingCurrency(code)` exposes the rule (0 allocs/op). It returns false for an
  empty code, so treat an empty `pricing_currency` as null before calling it.
  `billing_currency` stays ISO 4217 only.
- **Commitment duration.** `ContractCommitmentBuilder.BuildFocus14` rejects a Quarter unit and a
  duration that is not in the largest whole unit (`12 Months`; use `1 Year`). `Build` does not
  check the duration.

## Contract Commitment Dataset (FOCUS 1.3)

FOCUS 1.3 introduces a supplemental dataset for tracking contractual obligations separately
from cost line items. The `ContractCommitmentBuilder` creates these records.

### Quick Start

```go
import (
    "time"
    "github.com/rshade/finfocus-spec/sdk/go/pluginsdk"
    pbc "github.com/rshade/finfocus-spec/sdk/go/proto/finfocus/v1"
)

builder := pluginsdk.NewContractCommitmentBuilder()

commitment, err := builder.
    WithIdentity("commit-2025-ri-001", "contract-ea-2025").
    WithCategory(pbc.FocusContractCommitmentCategory_FOCUS_CONTRACT_COMMITMENT_CATEGORY_SPEND).
    WithType("Reserved Instance").
    WithCommitmentPeriod(
        time.Date(2025, 1, 1, 0, 0, 0, 0, time.UTC),
        time.Date(2025, 12, 31, 23, 59, 59, 0, time.UTC),
    ).
    WithContractPeriod(
        time.Date(2025, 1, 1, 0, 0, 0, 0, time.UTC),
        time.Date(2027, 12, 31, 23, 59, 59, 0, time.UTC),
    ).
    WithFinancials(10000.00, 0, "", "USD").
    Build()
```

### ContractCommitment Fields

| Field                         | Builder Method                     | Required | Description                               |
| ----------------------------- | ---------------------------------- | -------- | ----------------------------------------- |
| ContractCommitmentId          | `WithIdentity(commitmentId, ...)`  | Yes      | Unique commitment identifier              |
| ContractId                    | `WithIdentity(..., contractId)`    | Yes      | Parent contract identifier                |
| ContractCommitmentCategory    | `WithCategory(category)`           | No       | SPEND or USAGE commitment type            |
| ContractCommitmentType        | `WithType(type)`                   | No       | Provider-specific type (e.g., "RI", "SP") |
| ContractCommitmentPeriodStart | `WithCommitmentPeriod(start, end)` | No       | Commitment period start                   |
| ContractCommitmentPeriodEnd   | `WithCommitmentPeriod(start, end)` | No       | Commitment period end                     |
| ContractPeriodStart           | `WithContractPeriod(start, end)`   | No       | Overall contract period start             |
| ContractPeriodEnd             | `WithContractPeriod(start, end)`   | No       | Overall contract period end               |
| ContractCommitmentCost        | `WithFinancials(cost, ...)`        | No       | Monetary commitment amount (SPEND)        |
| ContractCommitmentQuantity    | `WithFinancials(..., qty, ...)`    | No       | Quantity commitment (USAGE)               |
| ContractCommitmentUnit        | `WithFinancials(..., unit, ...)`   | No       | Unit of measure for quantity              |
| BillingCurrency               | `WithFinancials(..., currency)`    | Yes      | ISO 4217 currency code                    |

### Commitment Categories

| Category | Enum Value                                 | Use Case                                    |
| -------- | ------------------------------------------ | ------------------------------------------- |
| SPEND    | `FOCUS_CONTRACT_COMMITMENT_CATEGORY_SPEND` | Dollar-based commitments (e.g., $10K/month) |
| USAGE    | `FOCUS_CONTRACT_COMMITMENT_CATEGORY_USAGE` | Usage-based commitments (e.g., 1000 hours)  |

### Example: SPEND Commitment (Reserved Instance)

```go
commitment, err := pluginsdk.NewContractCommitmentBuilder().
    WithIdentity("ri-ec2-2025-001", "aws-ea-2025").
    WithCategory(pbc.FocusContractCommitmentCategory_FOCUS_CONTRACT_COMMITMENT_CATEGORY_SPEND).
    WithType("Reserved Instance").
    WithCommitmentPeriod(commitStart, commitEnd).
    WithFinancials(50000.00, 0, "", "USD").  // $50,000 commitment
    Build()
```

### Example: USAGE Commitment (Committed Use Discount)

```go
commitment, err := pluginsdk.NewContractCommitmentBuilder().
    WithIdentity("cud-gce-2025-001", "gcp-cud-2025").
    WithCategory(pbc.FocusContractCommitmentCategory_FOCUS_CONTRACT_COMMITMENT_CATEGORY_USAGE).
    WithType("Committed Use Discount").
    WithCommitmentPeriod(commitStart, commitEnd).
    WithFinancials(0, 1000, "vCPU-Hours", "USD").  // 1000 vCPU-Hours commitment
    Build()
```

### Linking Cost Records to Commitments

Use `WithContractApplied()` on `FocusRecordBuilder` to link cost records to commitments:

```go
// Create the commitment
commitment, _ := pluginsdk.NewContractCommitmentBuilder().
    WithIdentity("commit-001", "contract-2025").
    WithFinancials(10000.00, 0, "", "USD").
    Build()

// Link cost records to the commitment
costRecord, _ := pluginsdk.NewFocusRecordBuilder().
    WithContractApplied(commitment.ContractCommitmentId).  // "commit-001"
    // ... other fields
    Build()
```

### Validation Rules

| Rule                           | Description                                              |
| ------------------------------ | -------------------------------------------------------- |
| Required: ContractCommitmentId | Must be non-empty                                        |
| Required: ContractId           | Must be non-empty                                        |
| Required: BillingCurrency      | Must be valid ISO 4217 code (validated via currency pkg) |
| Category                       | SPEND or USAGE (UNSPECIFIED is rejected)                 |
| Period Consistency             | commitment_period_end >= commitment_period_start         |
| Period Consistency             | contract_period_end >= contract_period_start             |
| Non-negative Values            | cost >= 0, quantity >= 0                                 |
| Finite Values                  | cost and quantity are not NaN or infinite                |

`Build()` applies exactly the rules of `ValidateContractCommitment`, which hosts and the
conformance suite also use, so a built record always passes them.

### Error Handling

```go
commitment, err := builder.Build()
if err != nil {
    switch {
    case strings.Contains(err.Error(), "contract_commitment_id is required"):
        // Missing commitment ID
    case strings.Contains(err.Error(), "billing_currency"):
        // Invalid or missing currency
    case strings.Contains(err.Error(), "period_end must be >="):
        // Invalid period range
    }
}
```

## Serving Contract Commitments (SupplementalDatasetService)

`SupplementalDatasetService.GetContractCommitments` delivers Contract Commitment records to hosts,
paged and filtered by an optional time window. See
[docs/supplemental-datasets.md](../../../docs/supplemental-datasets.md) for the window rule,
pagination, snapshot semantics, and errors.

Embed `*pluginsdk.BasePlugin` (or your cost plugin) and implement `GetContractCommitments`. When
the plugin implements `ContractCommitmentProvider`, `Serve` registers `SupplementalDatasetService`
in both gRPC and Connect modes, reports it in the Connect health check, and infers
`PLUGIN_CAPABILITY_CONTRACT_COMMITMENTS` (legacy metadata `supports_contract_commitments=true`).
Plugins that do not implement it are unchanged.

Commitment data usually comes from billing plugins that also serve costs, so `Serve` does not warn
about inferred capabilities here. A commitment-only plugin should still set
`WithCapabilities(pbc.PluginCapability_PLUGIN_CAPABILITY_CONTRACT_COMMITMENTS)` so hosts do not
route pricing calls to it.

```go
func (p *MyPlugin) GetContractCommitments(
    ctx context.Context, req *pbc.GetContractCommitmentsRequest,
) (*pbc.GetContractCommitmentsResponse, error) {
    if err := pluginsdk.ValidateGetContractCommitmentsRequest(req); err != nil {
        return nil, err // already codes.InvalidArgument
    }
    var matching []*pbc.ContractCommitment
    for _, c := range p.commitments { // stable order across calls
        if pluginsdk.ContractCommitmentMatchesWindow(c, req.GetStart(), req.GetEnd()) {
            matching = append(matching, c)
        }
    }
    page, next, total, err := pluginsdk.PaginateContractCommitments(
        matching, req.GetPageSize(), req.GetPageToken())
    if err != nil {
        return nil, err
    }
    return &pbc.GetContractCommitmentsResponse{
        Commitments: page, NextPageToken: next, TotalCount: total,
    }, nil
}
```

| Function | Purpose | Allocations |
| -------- | ------- | ----------- |
| `ValidateContractCommitment(c)` | The builder's record rules | 0 |
| `ValidateGetContractCommitmentsRequest(req)` | Window bounds set together, valid, end after start; `page_size` not negative | 0 |
| `ContractCommitmentMatchesWindow(c, start, end)` | Overlap of the commitment period (or contract period) with `[start, end)` | 0 |
| `PaginateContractCommitments(list, size, token)` | One page; 0 means 50, above 1000 means 1000; `EncodePageToken` tokens | only the next token |
| `ValidateGetContractCommitmentsResponse(req, resp)` | Host-side check: page size bound, valid records in the window, unique IDs, `total_count` | 0 up to 64 records |

Every validation error carries `codes.InvalidArgument` and has no `rpc error:` prefix, so the
provider can return it unchanged over both transports. Measured on a laptop (Go 1.27):
`ValidateContractCommitment` about 15 ns, request validation about 8 ns, window match about 9 ns,
and response validation about 4 µs for a 50-record page (0 allocs) and 57 µs for 1000 records
(5 allocs, one map).

The compiled version is `Example_contractCommitmentProvider` in `example_test.go`. Test a provider
with `plugintesting.RunContractCommitmentConformance` (see the testing package README).

## Serving Invoice Datasets (SupplementalDatasetService)

`GetBillingPeriods` and `GetInvoiceDetails` deliver FOCUS 1.4 Billing Period and Invoice Detail
records. They share `PLUGIN_CAPABILITY_INVOICE_DATA` (legacy metadata `supports_invoice_data=true`)
because the datasets join. The window, page size, and token rules are the same rules as
[Serving Contract Commitments](#serving-contract-commitments-supplementaldatasetservice). See
[docs/supplemental-datasets.md](../../../docs/supplemental-datasets.md).

Implement both methods. `Serve` registers `SupplementalDatasetService` when this provider or
`ContractCommitmentProvider` is present, and returns `codes.Unimplemented` for the RPCs whose
provider is absent. The service is listed once in the Connect health check.

```go
func (p *MyPlugin) GetBillingPeriods(
    ctx context.Context, req *pbc.GetBillingPeriodsRequest,
) (*pbc.GetBillingPeriodsResponse, error) {
    if err := pluginsdk.ValidateGetBillingPeriodsRequest(req); err != nil {
        return nil, err
    }
    var matching []*pbc.BillingPeriod
    for _, period := range p.periods {
        if pluginsdk.BillingPeriodMatchesWindow(period, req.GetStart(), req.GetEnd()) {
            matching = append(matching, period)
        }
    }
    page, next, total, err := pluginsdk.PaginateBillingPeriods(matching, req.GetPageSize(), req.GetPageToken())
    if err != nil {
        return nil, err
    }
    return &pbc.GetBillingPeriodsResponse{BillingPeriods: page, NextPageToken: next, TotalCount: total}, nil
}
```

`GetInvoiceDetails` is the same shape with `InvoiceDetailMatchesWindow` and `PaginateInvoiceDetails`.
Valid request checks, window checks, and duplicate checks on a page of at most 64 records allocate
nothing. Test a provider with `plugintesting.RunInvoiceDatasetConformance`.

## Manifest Management

Load and save plugin manifests:

```go
// Load from YAML or JSON
manifest, err := pluginsdk.LoadManifest("plugin-manifest.yaml")

// Save to file (format determined by extension)
err := pluginsdk.SaveManifest("plugin-manifest.json", manifest)
```

`SaveManifest` writes the canonical form that `schemas/plugin_manifest.schema.json` and
`registry.ValidatePluginManifest` expect, with no translation step:

- snake_case keys (`spec_version`, `supported_resources`) in JSON and YAML
- schema enum strings: `installation_method: binary`, `security_level: verified`
- RFC 3339 timestamps, and keys sorted at every level with list order kept
- the same bytes every time for the same manifest, so a generated manifest does not churn

`MarshalManifestJSON` and `MarshalManifestYAML` return the same bytes without writing a file, so a
plugin can validate before it saves. Build the capability list from the `PluginCapability` values the
plugin reports through `GetPluginInfo`:

```go
caps := []string{}
for _, c := range []pbc.PluginCapability{
    pbc.PluginCapability_PLUGIN_CAPABILITY_PROJECTED_COSTS,
    pbc.PluginCapability_PLUGIN_CAPABILITY_DRY_RUN,
} {
    caps = append(caps, registry.ManifestCapabilityName(c)) // "projected_costs", "dry_run"
}
manifest.Specification.Capabilities = caps

data, err := pluginsdk.MarshalManifestJSON(manifest)
if err != nil {
    return err
}
if err := registry.ValidatePluginManifest(data); err != nil {
    return fmt.Errorf("invalid manifest: %w", err)
}
return pluginsdk.SaveManifest("plugin-manifest.yaml", manifest)
```

`LoadManifest` also reads files written by earlier SDK versions: protojson camelCase keys, full enum
names (`INSTALLATION_METHOD_BINARY`), integer enums, and YAML with lowercased Go field names. It
ignores unknown keys and does not validate. An enum value it cannot match, or two spellings of one
field in the same object (`spec_version` and `specVersion`), is an error that names the field.

## Property Mapping (mapping subpackage)

The `mapping` subpackage provides helper functions for extracting SKU, region, and other
pricing-relevant fields from Pulumi resource properties. This package enables plugin developers
to decouple cloud-specific property extraction from their plugin logic.

### Installation

```go
import "github.com/rshade/finfocus-spec/sdk/go/pluginsdk/mapping"
```

### Provider-Specific Extraction

Each cloud provider has dedicated extraction functions:

**AWS**:

```go
// EC2, RDS, EBS property extraction
props := map[string]string{
    "instanceType":     "t3.medium",
    "availabilityZone": "us-east-1a",
}
sku := mapping.ExtractAWSSKU(props)       // "t3.medium"
region := mapping.ExtractAWSRegion(props) // "us-east-1"

// Direct AZ to region conversion
region := mapping.ExtractAWSRegionFromAZ("us-west-2b") // "us-west-2"
```

**Azure**:

```go
// VM and service property extraction
props := map[string]string{
    "vmSize":   "Standard_D2s_v3",
    "location": "eastus",
}
sku := mapping.ExtractAzureSKU(props)       // "Standard_D2s_v3"
region := mapping.ExtractAzureRegion(props) // "eastus"
```

**GCP**:

```go
// Compute Engine property extraction with region validation
props := map[string]string{
    "machineType": "n1-standard-4",
    "zone":        "us-central1-a",
}
sku := mapping.ExtractGCPSKU(props)       // "n1-standard-4"
region := mapping.ExtractGCPRegion(props) // "us-central1"

// Direct zone to region conversion with validation
region := mapping.ExtractGCPRegionFromZone("europe-west1-b") // "europe-west1"

// Check if a region is valid
if mapping.IsValidGCPRegion("us-central1") {
    // Valid GCP region
}
```

### Generic Extraction

For custom resources or FinOps tools, use generic extractors with custom key lists:

```go
// With default keys (sku, type, tier for SKU; region, location, zone for region)
props := map[string]string{"sku": "custom-sku", "region": "custom-region"}
sku := mapping.ExtractSKU(props)       // "custom-sku"
region := mapping.ExtractRegion(props) // "custom-region"

// With custom keys (checked in order)
props := map[string]string{"customField": "value"}
sku := mapping.ExtractSKU(props, "customField", "fallbackField")
```

### Plugin Integration Example

```go
// convertProperties is a plugin-specific helper that converts Pulumi resource
// properties to map[string]string. Implementation varies by plugin - typically
// iterates resource.Properties and extracts string values.
func convertProperties(props map[string]interface{}) map[string]string {
    result := make(map[string]string)
    for k, v := range props {
        if s, ok := v.(string); ok {
            result[k] = s
        }
    }
    return result
}

func (p *MyPlugin) GetProjectedCost(ctx context.Context, req *pbc.GetProjectedCostRequest) (
    *pbc.GetProjectedCostResponse, error,
) {
    for _, resource := range req.Resources {
        props := convertProperties(resource.Properties)

        var sku, region string
        switch resource.Provider {
        case "aws":
            sku = mapping.ExtractAWSSKU(props)
            region = mapping.ExtractAWSRegion(props)
        case "azure":
            sku = mapping.ExtractAzureSKU(props)
            region = mapping.ExtractAzureRegion(props)
        case "gcp":
            sku = mapping.ExtractGCPSKU(props)
            region = mapping.ExtractGCPRegion(props)
        default:
            sku = mapping.ExtractSKU(props)
            region = mapping.ExtractRegion(props)
        }

        // Use sku and region for pricing lookup...
    }
    // ...
}
```

### Error Handling

All mapping functions are designed to never panic:

- Returns empty string for `nil` or empty input maps
- Returns empty string when no matching keys are found
- GCP functions validate against known regions list

```go
mapping.ExtractAWSSKU(nil)                  // ""
mapping.ExtractGCPRegionFromZone("invalid") // "" (invalid region)
```

### Migration from finfocus-core

If you have cloud-specific extraction logic in your plugin or core adapter,
you can replace it with the mapping package functions:

```go
// Before: inline extraction logic
var sku string
if v, ok := props["instanceType"]; ok {
    sku = v
} else if v, ok := props["instanceClass"]; ok {
    sku = v
}

// After: use mapping package
sku := mapping.ExtractAWSSKU(props)
```

## Dry Run Mode

The DryRun feature allows hosts to query a plugin for its FOCUS field mapping capabilities
without triggering actual cost data retrieval. This is useful for:

- **Debugging**: Understand which fields a plugin populates for a resource type
- **Validation**: Verify plugin configuration before production deployment
- **Comparison**: Compare capabilities across different plugins

### Quick Start

```go
import (
    "github.com/rshade/finfocus-spec/sdk/go/pluginsdk"
    pbc "github.com/rshade/finfocus-spec/sdk/go/proto/finfocus/v1"
)

// Create field mappings for a supported resource type
mappings := pluginsdk.AllFieldsWithStatus(pbc.FieldSupportStatus_FIELD_SUPPORT_STATUS_SUPPORTED)

// Customize specific field statuses
mappings = pluginsdk.SetFieldStatus(mappings, "availability_zone",
    pbc.FieldSupportStatus_FIELD_SUPPORT_STATUS_CONDITIONAL,
    pluginsdk.WithConditionDescription("Only for regional resources"))

// Build the response
resp := pluginsdk.NewDryRunResponse(
    pluginsdk.WithFieldMappings(mappings),
    pluginsdk.WithResourceTypeSupported(true),
    pluginsdk.WithConfigurationValid(true),
)
```

### CLI dry-run

Plugins that implement `DryRunHandler` can be queried without starting the gRPC
server:

```bash
myplugin dry-run --provider aws --resource-type ec2 --format=json
```

Stdout is an `ax.Envelope` whose `data` field is the `DryRunResponse` JSON
(proto field names). Errors are `ax.Error` envelopes on stderr.

### DryRun RPC

The `DryRun` RPC allows hosts to query a plugin's field mapping capabilities.
Implement `DryRunHandler`; the SDK serves the `DryRun` RPC over gRPC and Connect
by calling `HandleDryRun`, and advertises `PLUGIN_CAPABILITY_DRY_RUN`. Plugins
without `DryRunHandler` answer `Unimplemented`.

```go
func (p *MyPlugin) HandleDryRun(
    ctx context.Context,
    req *pbc.DryRunRequest,
) (*pbc.DryRunResponse, error) {
    resource := req.GetResource()

    // Check if resource type is supported
    if !p.supports(resource.GetResourceType()) {
        return pluginsdk.NewDryRunResponse(
            pluginsdk.WithResourceTypeSupported(false),
        ), nil
    }

    // Return field mappings for supported resource
    mappings := pluginsdk.AllFieldsWithStatus(
        pbc.FieldSupportStatus_FIELD_SUPPORT_STATUS_SUPPORTED,
    )

    return pluginsdk.NewDryRunResponse(
        pluginsdk.WithFieldMappings(mappings),
        pluginsdk.WithResourceTypeSupported(true),
        pluginsdk.WithConfigurationValid(true),
    ), nil
}
```

### FieldSupportStatus Enum

Each FOCUS field can have one of the following support statuses:

| Status        | Value | Description                                                               |
| ------------- | ----- | ------------------------------------------------------------------------- |
| `UNSPECIFIED` | 0     | Status not specified (default)                                            |
| `SUPPORTED`   | 1     | Field is always populated by the plugin                                   |
| `UNSUPPORTED` | 2     | Field is never populated by the plugin                                    |
| `CONDITIONAL` | 3     | Field is populated under certain conditions (use `condition_description`) |
| `DYNAMIC`     | 4     | Field population depends on runtime data or simulation parameters         |

### Field Mapping Helpers

**FocusFieldNames()** - Returns all ~72 FOCUS 1.2-1.5 field names:

```go
fields := pluginsdk.FocusFieldNames()
// Returns: ["provider_name", "billing_account_id", "billing_account_name", ...]
```

**NewFieldMapping()** - Creates a single field mapping:

```go
fm := pluginsdk.NewFieldMapping(
    "availability_zone",
    pbc.FieldSupportStatus_FIELD_SUPPORT_STATUS_CONDITIONAL,
    pluginsdk.WithConditionDescription("Only for multi-AZ resources"),
    pluginsdk.WithExpectedType("string"),
)
```

**AllFieldsWithStatus()** - Creates mappings for all FOCUS fields:

```go
// All fields supported
mappings := pluginsdk.AllFieldsWithStatus(
    pbc.FieldSupportStatus_FIELD_SUPPORT_STATUS_SUPPORTED,
)
```

**SetFieldStatus()** - Updates a specific field's status:

```go
mappings = pluginsdk.SetFieldStatus(
    mappings,
    "commitment_discount_id",
    pbc.FieldSupportStatus_FIELD_SUPPORT_STATUS_UNSUPPORTED,
)
```

### DryRunResponse Builder Options

| Option                              | Description                                 |
| ----------------------------------- | ------------------------------------------- |
| `WithFieldMappings(mappings)`       | Sets the field_mappings array               |
| `WithResourceTypeSupported(bool)`   | Sets whether the resource type is supported |
| `WithConfigurationValid(bool)`      | Sets whether plugin configuration is valid  |
| `WithConfigurationErrors([]string)` | Sets configuration error messages           |

### dry_run Flag on Cost RPCs

The `dry_run` flag can also be set on `GetActualCostRequest` and `GetProjectedCostRequest`
to get field mapping information embedded in the response:

```go
// Request with dry_run=true
req := &pbc.GetActualCostRequest{
    ResourceId: "i-1234567890abcdef0",
    Start:      timestamppb.New(start),
    End:        timestamppb.New(end),
    DryRun:     true, // Enable dry-run mode
}

resp, err := client.GetActualCost(ctx, req)
if err != nil {
    return err
}

// When dry_run=true, dry_run_result is populated instead of actual costs
dryRunResult := resp.GetDryRunResult()
if dryRunResult != nil {
    for _, mapping := range dryRunResult.GetFieldMappings() {
        fmt.Printf("Field: %s, Status: %v\n",
            mapping.GetFieldName(),
            mapping.GetSupportStatus(),
        )
    }
}
```

### Implementing Configuration Validation

Plugins can optionally implement the `ConfigValidator` interface:

```go
type ConfigValidator interface {
    ValidateConfiguration() []string
}

// Example implementation
func (p *MyPlugin) ValidateConfiguration() []string {
    var errors []string

    if p.apiKey == "" {
        errors = append(errors, "API key is required")
    }

    if p.region == "" {
        errors = append(errors, "Region must be specified")
    }

    return errors
}

// In DryRun handler, call validation
func (p *MyPlugin) DryRun(ctx context.Context, req *pbc.DryRunRequest) (
    *pbc.DryRunResponse, error,
) {
    configErrors := p.ValidateConfiguration()

    return pluginsdk.NewDryRunResponse(
        pluginsdk.WithFieldMappings(p.getFieldMappings(req.GetResource())),
        pluginsdk.WithResourceTypeSupported(true),
        pluginsdk.WithConfigurationValid(len(configErrors) == 0),
        pluginsdk.WithConfigurationErrors(configErrors),
    ), nil
}
```

### Simulation Parameters

The DryRunRequest includes a `simulation_parameters` map for parameterized dry-runs:

```go
// Request with simulation parameters
req := &pbc.DryRunRequest{
    Resource: resource,
    SimulationParameters: map[string]string{
        "pricing_tier": "enterprise",
        "region":       "us-east-1",
    },
}

// In handler, check simulation parameters
func (p *MyPlugin) DryRun(ctx context.Context, req *pbc.DryRunRequest) (
    *pbc.DryRunResponse, error,
) {
    params := req.GetSimulationParameters()

    mappings := pluginsdk.AllFieldsWithStatus(
        pbc.FieldSupportStatus_FIELD_SUPPORT_STATUS_SUPPORTED,
    )

    // Adjust field status based on simulation parameters
    if params["pricing_tier"] == "basic" {
        mappings = pluginsdk.SetFieldStatus(
            mappings,
            "commitment_discount_id",
            pbc.FieldSupportStatus_FIELD_SUPPORT_STATUS_DYNAMIC,
            pluginsdk.WithConditionDescription("Only available on enterprise tier"),
        )
    }

    return pluginsdk.NewDryRunResponse(
        pluginsdk.WithFieldMappings(mappings),
        pluginsdk.WithResourceTypeSupported(true),
        pluginsdk.WithConfigurationValid(true),
    ), nil
}
```

### Profile-Aware DryRun Responses (FR-007)

Plugins SHOULD document profile-specific behavior through DryRun simulation parameters.
Use the reserved `"usage_profile"` key in `simulation_parameters` to indicate how field
support varies by workload context:

```go
// Request DryRun with profile context
req := &pbc.DryRunRequest{
    Resource: resource,
    SimulationParameters: map[string]string{
        "usage_profile": "prod",
    },
}

// In handler, adjust field mappings based on profile
func (p *MyPlugin) DryRun(ctx context.Context, req *pbc.DryRunRequest) (
    *pbc.DryRunResponse, error,
) {
    params := req.GetSimulationParameters()
    profile, _ := pluginsdk.ParseUsageProfile(params["usage_profile"])

    mappings := pluginsdk.AllFieldsWithStatus(
        pbc.FieldSupportStatus_FIELD_SUPPORT_STATUS_SUPPORTED,
    )

    // Profile-dependent field support
    if profile == pbc.UsageProfile_USAGE_PROFILE_DEV {
        mappings = pluginsdk.SetFieldStatus(
            mappings,
            "commitment_discount_id",
            pbc.FieldSupportStatus_FIELD_SUPPORT_STATUS_UNSUPPORTED,
            pluginsdk.WithConditionDescription("Commitments not applicable for DEV"),
        )
    }

    return pluginsdk.NewDryRunResponse(
        pluginsdk.WithFieldMappings(mappings),
        pluginsdk.WithResourceTypeSupported(true),
        pluginsdk.WithConfigurationValid(true),
    ), nil
}
```

### Performance Requirements

DryRun operations should be fast and not make external API calls:

| Metric             | Requirement   |
| ------------------ | ------------- |
| Response time      | < 100ms (p99) |
| External API calls | None          |
| Memory allocation  | Minimal       |

### Capability Discovery

Advertise DryRun support via the `Supports` RPC:

```go
func (p *MyPlugin) Supports(
    ctx context.Context,
    req *pbc.SupportsRequest,
) (*pbc.SupportsResponse, error) {
    return &pbc.SupportsResponse{
        IsSupported: true,
        Capabilities: map[string]bool{
            "dry_run": true, // Advertise DryRun support
        },
    }, nil
}
```

## Thread Safety

This section documents thread safety guarantees for SDK components.

### Component Thread Safety Summary

| Component              | Thread-Safe | Notes                                                  |
| ---------------------- | ----------- | ------------------------------------------------------ |
| **Client**             | ✅ YES      | Safe for concurrent RPC calls from multiple goroutines |
| **Server**             | ✅ YES      | Assumes Plugin implementation is thread-safe           |
| **WebConfig**          | ✅ YES      | Read-only after construction (value semantics)         |
| **PluginMetrics**      | ✅ YES      | Uses Prometheus internal atomics                       |
| **ResourceMatcher**    | ❌ NO       | Configure before Serve(), then read-only               |
| **FocusRecordBuilder** | ❌ NO       | Single-threaded builder pattern                        |

### Client Errors and gRPC Status

When a `Client` method's RPC reaches the child and fails, the error reports the call's gRPC status through
`GRPCStatus()`, so `status.Code(err)` returns the code the child plugin sent. Errors raised locally before
the call, such as a nil request or a missing resource type, are plain errors with no status. The status
carries the child's own message and details. A detail whose message type your plugin has not linked is
forwarded as its raw type name and bytes.

A routing plugin can return the client's error from its own handler:

- For an RPC the plugin implements directly (the cost RPCs), the host sees `InvalidArgument`, `NotFound`, and
  the other codes unchanged instead of `Unknown`.
- For an RPC the SDK wraps with a provider interface (`Supports`, `GetBudgets`, and the others), the existing
  handler rules still apply after the status is read: `Unimplemented` takes the SDK default answer, and
  `Unknown` becomes `Internal` with a generic message.

The error text depends on the call. A failed call reads `<Operation> RPC failed: <child error>`. When the
context is already cancelled or timed out, the text is the `<Operation> RPC cancelled or timed out` line
followed by the context error and the child error. In both cases `errors.As` still finds the underlying
`*connect.Error`; in the cancelled case `errors.Is` also finds the context error.

Plugins must rebuild on this SDK version to pick up the change.

### Client Thread Safety

The `Client` struct wraps `http.Client` which is explicitly designed for concurrent use.
All methods are stateless request/response operations.

```go
// Create once, use from multiple goroutines
client := pluginsdk.NewConnectClient("http://localhost:8080")
defer client.Close()

var wg sync.WaitGroup
for i := 0; i < 10; i++ {
    wg.Add(1)
    go func() {
        defer wg.Done()
        name, err := client.Name(ctx) // Safe concurrent call
        // ...
    }()
}
wg.Wait()
```

### Server Thread Safety

The `Server` struct is thread-safe for concurrent RPC handling. However, it
delegates all business logic to the `Plugin` interface implementation.

**Plugin Implementation Requirements**:

- Plugin methods (`Name`, `Supports`, `GetActualCost`, etc.) MUST be thread-safe
- The gRPC framework calls plugin methods from multiple goroutines concurrently
- Plugin state (if any) must use appropriate synchronization (mutexes, atomic operations, etc.)

**Best Practice**: Design plugins to be stateless where possible. For stateful plugins,
use `sync.RWMutex` for cache-like state or `sync.Mutex` for mutable configuration.

### ResourceMatcher Thread Safety

**NOT thread-safe** - Must be configured before `Serve()` is called:

```go
// CORRECT: Configure during initialization
matcher := pluginsdk.NewResourceMatcher()
matcher.AddProvider("aws")
matcher.AddResourceType("aws:ec2/instance:Instance")
// ... complete all configuration ...

// After Serve() is called, matcher becomes effectively read-only
pluginsdk.Serve(ctx, config)
```

### FocusRecordBuilder Thread Safety

**NOT thread-safe** - Each goroutine should create its own builder:

```go
// CORRECT: One builder per goroutine
go func() {
    builder := pluginsdk.NewFocusRecordBuilder()
    builder.WithIdentity("AWS", "123456789012", "Production")
    // ...
    record, err := builder.Build()
}()
```

## Rate Limiting

When calling cloud provider APIs, implement rate limiting to avoid throttling.

### Token Bucket Pattern

Use `golang.org/x/time/rate` for efficient rate limiting:

```go
import "golang.org/x/time/rate"

// Create rate limiter: 100 requests per second, burst of 200
limiter := rate.NewLimiter(rate.Limit(100), 200)

func (p *MyPlugin) GetActualCost(
    ctx context.Context,
    req *pbc.GetActualCostRequest,
) (*pbc.GetActualCostResponse, error) {
    // Check rate limit
    if !limiter.Allow() {
        return nil, status.Error(codes.ResourceExhausted, "rate limit exceeded")
    }
    // Proceed with request...
}
```

### Cloud Provider Rate Limits (Reference - Verify Current Values)

**Note**: These limits were accurate as of December 2024. Always verify current
limits in provider documentation as they change frequently.

| Provider   | Service         | Default Limit (2024) | Suggested Local Limit    | Source                                                                                                           |
| ---------- | --------------- | -------------------- | ------------------------ | ---------------------------------------------------------------------------------------------------------------- |
| AWS        | Cost Explorer   | 5 req/sec            | 3 req/sec (60% headroom) | [AWS Docs](https://docs.aws.amazon.com/awsaccountbilling/latest/aboutv2/ce-api.html#ce-api-limits)               |
| Azure      | Cost Management | 100 req/5min         | 15 req/min               | [Azure Docs](https://learn.microsoft.com/en-us/azure/cost-management-billing/costs/scalability-limits)           |
| GCP        | Billing API     | 1000 req/min         | 800 req/min              | [GCP Docs](https://cloud.google.com/billing/docs/reference/rest/v1/billingAccounts/get#authorization-and-quotas) |
| Kubernetes | Metrics API     | Varies               | 50 req/sec               | [K8s Docs](https://kubernetes.io/docs/reference/using-api/api-concepts/#rate-limiting)                           |

### Backoff Strategies

Implement exponential backoff with jitter for retry logic:

```go
func backoff(attempt int) time.Duration {
    base := 100 * time.Millisecond
    max := 30 * time.Second

    // Exponential: 100ms, 200ms, 400ms, 800ms, ...
    delay := base * time.Duration(1<<attempt)
    if delay > max {
        delay = max
    }

    // Add jitter (±25%)
    jitter := time.Duration((rand.Float64() - 0.5) * 0.5 * float64(delay))
    return delay + jitter
}
```

### gRPC Status Codes for Rate Limiting

| Situation           | Status Code         | Description                     |
| ------------------- | ------------------- | ------------------------------- |
| Local rate limit    | `ResourceExhausted` | Plugin's internal limit reached |
| Upstream throttling | `Unavailable`       | Backend API returned 429        |
| Retry recommended   | `Unavailable`       | Include Retry-After header      |

## Performance Tuning

### Connection Pool Configuration

For high-throughput scenarios, use `HighThroughputClientConfig`:

```go
cfg := pluginsdk.HighThroughputClientConfig("http://localhost:8080")
client := pluginsdk.NewClient(cfg)
defer client.Close()
```

Default connection pool settings:

| Setting               | Default Value | Description                           |
| --------------------- | ------------- | ------------------------------------- |
| `MaxIdleConns`        | 100           | Max idle connections across all hosts |
| `MaxIdleConnsPerHost` | 10            | Max idle connections per host         |
| `IdleConnTimeout`     | 90s           | How long idle connections are kept    |
| `Timeout`             | 30s           | HTTP client timeout                   |

### Server Timeouts

Configure server timeouts for DoS protection:

```go
type ServerTimeouts struct {
    ReadHeaderTimeout time.Duration // Time to read request headers
    ReadTimeout       time.Duration // Time to read entire request
    WriteTimeout      time.Duration // Time to write response
    IdleTimeout       time.Duration // Keep-alive timeout
}
```

Recommended production values:

| Timeout           | Recommended | Rationale                             |
| ----------------- | ----------- | ------------------------------------- |
| ReadHeaderTimeout | 5s          | Prevent slow loris attacks            |
| ReadTimeout       | 30s         | Allow time for large requests         |
| WriteTimeout      | 60s         | Allow time for cost calculations      |
| IdleTimeout       | 120s        | Balance connection reuse vs resources |

### Protocol Performance Trade-offs

| Protocol     | Transport   | Performance            | Use Case                         |
| ------------ | ----------- | ---------------------- | -------------------------------- |
| **gRPC**     | HTTP/2 only | Best (binary protobuf) | Server-to-server, native clients |
| **Connect**  | HTTP/1.1+   | Good (JSON)            | Web dashboards, REST clients     |
| **gRPC-Web** | HTTP/1.1+   | Good (binary)          | Browser clients needing binary   |

### Benchmark Reference Values

Response time baselines from conformance tests.

**Note**: These are proposed performance targets. Some conformance levels currently
use shared thresholds (e.g., 100ms for simple RPCs) while these more granular
targets are being phased into the testing suite.

| Method             | Standard   | Advanced    |
| ------------------ | ---------- | ----------- |
| Name()             | < 100ms    | < 50ms      |
| Supports()         | < 50ms     | < 25ms      |
| GetProjectedCost() | < 200ms    | < 100ms     |
| GetPricingSpec()   | < 200ms    | < 100ms     |
| GetActualCost()    | < 2s (24h) | < 10s (30d) |

## CORS Configuration

When enabling web support (`Web.Enabled = true`), configure CORS appropriately for your deployment scenario.

### Deployment Scenarios

#### 1. Local Development

```go
cfg := pluginsdk.DefaultWebConfig().
    WithWebEnabled(true).
    WithAllowedOrigins([]string{"http://localhost:3000", "http://127.0.0.1:3000"}).
    WithHealthEndpoint(true)
```

- Multiple localhost aliases handled
- No credentials needed for local CORS
- Health endpoint useful for testing

#### 2. Single-Origin Production

```go
cfg := pluginsdk.DefaultWebConfig().
    WithWebEnabled(true).
    WithAllowedOrigins([]string{"https://app.example.com"}).
    WithAllowCredentials(true)
```

- Specific origin prevents unauthorized access
- HTTPS required before sending credentials
- Most restrictive and secure option

#### 3. Multi-Origin (Trusted Partners)

```go
cfg := pluginsdk.DefaultWebConfig().
    WithWebEnabled(true).
    WithAllowedOrigins([]string{
        "https://app.example.com",
        "https://dashboard.example.com",
        "https://partner.trusted.com",
    }).
    WithAllowCredentials(true)
```

- Explicit whitelist for partner integrations
- If origin list > 10, consider API gateway pattern

**Security Warning**: With `AllowCredentials(true)`, every origin in the list can
send authenticated requests. Carefully audit all origins - a compromised or malicious
origin can access user credentials. Consider these alternatives:

1. **Single-Origin per deployment**: Deploy separate plugin instances per origin
2. **Dynamic origin validation**: Implement custom middleware to validate origins
   against a database rather than static config
3. **API Gateway pattern**: Handle CORS at the gateway level (see scenario #4)

#### 4. API Gateway Pattern

When plugins run behind an API gateway:

- Plugins don't need CORS (gateway handles it)
- Gateway provides centralized authentication
- Better observability and rate limiting
- Recommended for production deployments

#### 5. Multi-Tenant SaaS

For multi-tenant deployments:

- Each tenant gets own plugin server instance
- Complete isolation between tenant origins
- Per-tenant rate limiting possible

### Custom CORS Headers

The SDK provides configurable CORS headers for security compliance and observability requirements.

#### Default Headers

When `AllowedHeaders` and `ExposedHeaders` are `nil`, sensible defaults are used:

| Header Type      | Default Value                                                                                                                                                                              |
| ---------------- | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------ |
| `AllowedHeaders` | Accept, Content-Type, Content-Length, Accept-Encoding, Authorization, X-CSRF-Token, X-Requested-With, Connect-Protocol-Version, Connect-Timeout-Ms, Grpc-Timeout, X-Grpc-Web, X-User-Agent |
| `ExposedHeaders` | Grpc-Status, Grpc-Message, Grpc-Status-Details-Bin, Connect-Content-Encoding, Connect-Content-Type                                                                                         |

#### Customizing Headers

Use the builder methods to customize which headers are allowed or exposed:

```go
// Minimal security footprint (omit Authorization if using different auth)
cfg := pluginsdk.DefaultWebConfig().
    WithWebEnabled(true).
    WithAllowedOrigins([]string{"https://app.example.com"}).
    WithAllowedHeaders([]string{
        "Accept",
        "Content-Type",
        "Connect-Protocol-Version",
        "Connect-Timeout-Ms",
        "Grpc-Timeout",
        "X-Grpc-Web",
    })
```

```go
// Add observability headers for tracing
cfg := pluginsdk.DefaultWebConfig().
    WithWebEnabled(true).
    WithAllowedOrigins([]string{"https://app.example.com"}).
    WithAllowedHeaders([]string{
        "Content-Type",
        "Authorization",
        "X-Request-ID",       // Custom tracing header
        "X-Correlation-ID",   // Custom tracing header
        "Connect-Protocol-Version",
    }).
    WithExposedHeaders([]string{
        "Grpc-Status",
        "Grpc-Message",
        "X-Request-ID",       // Expose for client correlation
        "X-Trace-ID",         // Expose for client tracing
    })
```

```go
// Strict compliance: only CORS-safelisted headers
cfg := pluginsdk.DefaultWebConfig().
    WithWebEnabled(true).
    WithAllowedOrigins([]string{"https://app.example.com"}).
    WithAllowedHeaders([]string{}).  // Empty = simple headers only
    WithExposedHeaders([]string{})   // Empty = no custom headers exposed
```

#### Header Configuration Semantics

| Config Value         | Behavior                                                |
| -------------------- | ------------------------------------------------------- |
| `nil` (default)      | Use default headers for Connect/gRPC-Web compatibility  |
| `[]string{}` (empty) | Set empty header (only CORS-safelisted headers allowed) |
| `[]string{"A", "B"}` | Use exactly these headers, joined by ", "               |

#### Accessing Default Header Constants

The default header values are available as package constants:

```go
// Use in documentation or comparisons
fmt.Println(pluginsdk.DefaultAllowedHeaders)
fmt.Println(pluginsdk.DefaultExposedHeaders)
fmt.Println(pluginsdk.DefaultMaxAge) // 86400 seconds (24 hours)
```

### Preflight Cache (Max-Age)

The `MaxAge` setting controls how long browsers cache CORS preflight responses. This affects performance
(fewer OPTIONS requests) versus security (faster policy propagation).

```go
// Default: 24 hours (maximum for most browsers)
cfg := pluginsdk.DefaultWebConfig().
    WithWebEnabled(true).
    WithAllowedOrigins([]string{"https://app.example.com"})
// MaxAge is nil, uses DefaultMaxAge (86400 seconds)

// Custom: 1 hour for faster policy updates
cfg := pluginsdk.DefaultWebConfig().
    WithWebEnabled(true).
    WithAllowedOrigins([]string{"https://app.example.com"}).
    WithMaxAge(3600)

// Disable caching: useful for development or high-security environments
cfg := pluginsdk.DefaultWebConfig().
    WithWebEnabled(true).
    WithAllowedOrigins([]string{"http://localhost:3000"}).
    WithMaxAge(0)
```

| Value           | Use Case                                                           |
| --------------- | ------------------------------------------------------------------ |
| `nil` (default) | Production - uses 86400s (24 hours)                                |
| `3600`          | Balanced - policy updates within 1 hour                            |
| `0`             | Development/High-security - no caching, preflight on every request |

**Note**: Most browsers cap max-age at 24 hours regardless of the value set.

### Security Guidelines

**When to Avoid Wildcard Origin (`*`)**:

- Cannot send credentials (browser blocks it)
- No protection against CSRF-like attacks
- Only legitimate for public APIs with no sensitive data

**Credentials Handling**:

- HTTPS required (browser enforces)
- Enable credentials ONLY for trusted origins
- Prefer Authorization headers over cookies for cross-origin

### Debugging CORS Issues

1. **Browser DevTools**: Check Network tab for CORS headers
2. **curl Testing**: Simulate browser with Origin header:

   ```bash
   curl -X OPTIONS http://localhost:8080/finfocus.v1.CostSourceService/Name \
     -H "Origin: http://localhost:3000" \
     -H "Access-Control-Request-Method: POST" \
     -v
   ```

3. **Server-side Logging**: Log origin, method, allowed status
4. **Integration Tests**: Test preflight and actual requests

## Migration from finfocus-core

If you're migrating from `finfocus-core`, update your imports:

```go
// Before
import "github.com/rshade/finfocus-core/pluginsdk"

// After
import "github.com/rshade/finfocus-spec/sdk/go/pluginsdk"
```

Key changes:

1. **Logging**: Now uses zerolog instead of slog
2. **Server.logger**: Changed from `*slog.Logger` to `zerolog.Logger`
3. **HoursPerMonth**: Now exported (was `hoursPerMonth`)
4. **ServeConfig.Logger**: New field for custom logger injection
5. **TracingUnaryServerInterceptor**: Now automatically integrated in `Serve()`

### Proto Package Path Change (v0.5.0+)

The proto `go_package` path has changed to support connect-go code generation:

```diff
// Before
-option go_package = "github.com/rshade/finfocus-spec/sdk/go/proto;pbc";

// After
+option go_package = "github.com/rshade/finfocus-spec/sdk/go/proto/finfocus/v1;pbc";
```

**Impact**: If you import proto types directly, update your imports:

```go
// Before
import pbc "github.com/rshade/finfocus-spec/sdk/go/proto"

// After
import pbc "github.com/rshade/finfocus-spec/sdk/go/proto/finfocus/v1"
```

The `pbc` alias remains the same, so no other code changes are required.

### connect-go v2 (breaking change)

The Connect layer moved from `connectrpc.com/connect` to `connectrpc.com/connect/v2` and
`connectrpc.com/grpchealth/v2`. The wire protocols (Connect, gRPC, and gRPC-Web) and the status codes they
carry are unchanged. The Go API is not. Rebuild every plugin and host against this SDK version.

| Surface | Before (connect-go v1) | After (connect-go v2) |
| --- | --- | --- |
| `ClientConfig.ConnectOptions` | `[]connect.ClientOption` | `[]connecthttp.Option` (transport options only) |
| `Client.Inner()` | Generated client; methods take `*connect.Request[T]` and return `*connect.Response[T]` | Generated client; methods take `*T` and return `*T` |
| `pbcconnect.New*Client` | `New*Client(httpClient, baseURL, opts...)` | `New*Client(*connect.Client)`, built from `connect.NewClient(connecthttp.NewTransport(httpClient, baseURL, opts...))` |
| `pbcconnect.New*Handler` | `New*Handler(impl, opts...) (path, http.Handler)` | `Register*Handler(*connect.Server, impl)`, mounted once with `connecthttp.Mount` |
| Handler method signatures | `func(ctx, *connect.Request[T]) (*connect.Response[T], error)` | `func(ctx, *T) (*T, error)` |
| Per-call request headers | `req.Header()` | `connect.NewClientContext(ctx)` and `info.RequestHeader()` |
| Health handler | `grpchealth.NewHandler` | `grpchealth.Register(server, checker)` on the `connect.Server` |

Plugin authors who only implement the SDK provider interfaces and call `pluginsdk.Serve` rebuild
without source changes. A provider that returns a Connect error must build it with
`connectrpc.com/connect/v2`: a `*connect.Error` from the v1 module is not recognised, so it reaches callers
as `Unknown` instead of keeping its code. Return a gRPC `status` error to stay independent of either
module. Code that imports `pbcconnect` directly, or calls `Client.Inner()`, must move to the
v2 shapes above. Interceptors are not carried by `ConnectOptions`; the v2 client takes `connect.ClientInterceptor`
values through `connect.NewClient` when a caller builds its own client.

The raw v2 transport limits a response message to 4 MiB, where v1 did not limit it. A caller that builds its own
client with `connecthttp.NewTransport` should set `connecthttp.WithReadMaxBytes` to a limit that fits its workload;
`0` restores the unbounded v1 behavior. `pluginsdk.NewClient` already sets it to `0` before applying
`ConnectOptions`, so a `ConnectOptions` entry can still lower it.

Error details (for example `google.rpc.ErrorInfo` on `BATCH_TOO_LARGE`) still reach gRPC and Connect callers. They
are converted with `connectproto.NewErrorDetail` and read with `connectproto.UnmarshalErrorDetail`.

## API Reference

### Types

| Type                | Description                                  |
| ------------------- | -------------------------------------------- |
| `Plugin`            | Core interface for plugin implementations    |
| `SupportsProvider`  | Optional interface for Supports() capability |
| `BasePlugin`        | Scaffold with default implementations        |
| `ResourceMatcher`   | Resource filtering by provider/type          |
| `CostCalculator`    | Cost calculation utilities                   |
| `Server`            | gRPC server wrapper                          |
| `ServeConfig`       | Configuration for Serve()                    |
| `TestServer`        | Testing server with cleanup                  |
| `TestPlugin`        | High-level testing utilities                 |
| `ValidationErrors`  | Multiple validation errors                   |
| `ConformanceResult` | Result of conformance suite execution        |
| `ConformanceLevel`  | Conformance certification level              |
| `ResultSummary`     | Aggregate test counts                        |

### Functions

| Function                                               | Description                         |
| ------------------------------------------------------ | ----------------------------------- |
| `NewServer(plugin)`                                    | Create server with default registry |
| `NewServerWithRegistry(plugin, registry)`              | Create server with custom registry  |
| `NewServerWithOptions(plugin, registry, logger, info)` | Create server with all options      |
| `RequestedCapability(req)`                             | Capability asked by Supports        |
| `Run(config)`                                          | Plugin CLI entry (ax-go + Serve)    |
| `Serve(ctx, config)`                                   | Start gRPC server                   |
| `NewLogWriter()`                                       | Get log writer respecting env var   |
| `NewPluginLogger(name, version, level, writer)`        | Create configured logger            |
| `TracingUnaryServerInterceptor()`                      | gRPC interceptor for trace IDs      |
| `TraceIDFromContext(ctx)`                              | Extract trace ID from context       |
| `ContextWithTraceID(ctx, traceID)`                     | Inject trace ID into context        |
| `GenerateTraceID()`                                    | Generate new trace ID               |
| `LogOperation(logger, operation)`                      | Log operation with timing           |
| `NotSupportedError(resource)`                          | Create not-supported error          |
| `NoDataError(resourceID)`                              | Create no-data error                |
| `LoadManifest(path)`                                   | Load manifest from file             |
| `SaveManifest(path, manifest)`                         | Save manifest to file               |
| `MarshalManifestJSON(manifest)`                        | Canonical manifest JSON bytes       |
| `MarshalManifestYAML(manifest)`                        | Canonical manifest YAML bytes       |
| `NewTestServer(t, plugin)`                             | Create test server                  |
| `NewTestPlugin(t, plugin)`                             | Create test plugin helper           |
| `CreateTestResource(provider, type, props)`            | Create test resource                |
| `RunBasicConformance(plugin)`                          | Run basic conformance tests         |
| `RunStandardConformance(plugin)`                       | Run standard conformance tests      |
| `RunAdvancedConformance(plugin)`                       | Run advanced conformance tests      |
| `PrintConformanceReport(t, result)`                    | Print formatted report to test log  |
| `PrintConformanceReportTo(result, writer)`             | Print formatted report to io.Writer |

## Optional cost parsing

Implement CostParseProvider.Parse(context.Context, *pbc.ParseRequest) (*pbc.ParseResponse, error).
Serve registers the interface on gRPC and Connect and infers COST_PARSE alongside existing capabilities.
Configure parser limits before Serve; malformed/missing limits reject startup without invoking Parse.

```go
info := pluginsdk.NewPluginInfo("my-parser", "1.0.0",
    pluginsdk.WithParseLimits([]string{"cfn"}, []string{"content", "path"}, 1048576),
    pluginsdk.WithCapabilities(pbc.PluginCapability_PLUGIN_CAPABILITY_COST_PARSE),
)
// Pass info as ServeConfig.PluginInfo and your implementation as ServeConfig.Plugin.
```

The explicit override is for parser-only operation; mixed pricing/parser plugins can retain automatic inference.
Providers enforce format options, contained filesystem reads and consumed-byte limits. Shared request/response
validators and separate mock/conformance tools are available in sdk/go/testing.
See [cost parsing](../../../docs/cost-parse.md) for source-linked partial results, warnings, errors, client transport caps,
provider selection and caching. Terraform/Pulumi ingestion remain core-native.

## Resource ownership

Implement [OwnershipSourceProvider](../../../docs/ownership-source.md) for catalog lookups.
Call `client.OwnershipSource().ResolveOwnership(ctx, req)` to fetch records.

## SKU prices

Implement [SkuPriceProvider](../../../docs/sku-prices.md) and page filtered records with `PaginateSkuPrices`.

## Functional-unit counts

Implement [UnitMetricSourceProvider](../../../docs/unit-metric-source.md) to supply raw counts.
Use `client.UnitMetricSource().GetUnitMetrics(ctx, req)` for a half-open window.

## Scoped costs

Implement [ScopedCostSourceProvider](../../../docs/scoped-cost.md) to report costs without resource identifiers.

Scoped rows accept [unit costs and SCI](../../../docs/scoped-cost.md#unit-economics-and-carbon-intensity).
