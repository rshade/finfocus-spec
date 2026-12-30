# FinFocus Documentation Index

This directory contains comprehensive documentation for the FinFocus specification
and SDK. Use this guide to navigate to the appropriate documentation for your needs.

## Quick Links

| Document | Description |
|----------|-------------|
| [Main README](../README.md) | Project overview, quick start, and core concepts |
| [Plugin Developer Guide](../PLUGIN_DEVELOPER_GUIDE.md) | Complete guide to building cost source plugins |
| [Observability Guide](../OBSERVABILITY_GUIDE.md) | Telemetry, health checks, and metrics implementation |
| [SDK Documentation](../sdk/go/pluginsdk/README.md) | Go SDK reference and API documentation |
| [Go client](go-client.md) | Host client for every plugin service, including page walks |

## Documentation by Topic

### Getting Started

- **[Main README](../README.md)** - Project overview, installation, and quick start guide
- **[Plugin Developer Guide](../PLUGIN_DEVELOPER_GUIDE.md)** - Step-by-step plugin development tutorial
- **[SDK README](../sdk/go/pluginsdk/README.md)** - SDK overview and usage patterns

### Plugin Development

- **[Plugin Developer Guide](../PLUGIN_DEVELOPER_GUIDE.md)** - Complete plugin implementation guide
  - gRPC service interface (15 CostSourceService RPC methods)
  - Request/response message formats
  - Error handling and validation
  - Packaging and distribution
  - Testing and validation

- **[Plugin Startup Protocol](PLUGIN_STARTUP_PROTOCOL.md)** - Plugin lifecycle and startup sequence
  - Port resolution and binding
  - Environment variable handling
  - Health check implementation
  - Graceful shutdown

- **[Usage Source Service](usage-source.md)** - `UsageSourceService.GetStats` semantics
  - Subject keys, kinds, metrics, and units per mode
  - Priceable node and control-plane tagging (AWS, Azure, GCP)
  - Error codes and the usage-only capability rule

- **[Allocator Service](allocator.md)** - `AllocatorService.Allocate` semantics
  - Priced resources, currency resolution, and row kinds
  - The five invariants, including conservation and its tolerance
  - Strict policy decoding, errors, and host verification

- **[Recommendation Scoring](recommendation-scoring.md)** - `RecommendationScorerService.ScoreRecommendations`
  - Signals, ranges, calibration, and index-aligned results
  - Normative trust rules and identifier-mode data handling
  - Non-normative threshold guidance from synthetic data

- **[Supplemental Dataset Service](supplemental-datasets.md)** - FOCUS supplemental datasets
  - `GetContractCommitments`: window matching, pagination, and snapshot semantics
  - Record rules, provider examples, and error codes

- **[Support Lifecycle](support-lifecycle.md)** - Phase windows on cost responses and the lifecycle source
  - Fields, validation, windows and dates, and readers
  - `SupportLifecycleSourceService` batches, coverage, and merging a source answer

- **[Anomaly Details](anomaly-action.md)** - Typed details of ANOMALY recommendations
  - Window, expected and observed cost, deviation, and dimension scope
  - Validation rules, builders, and examples

- **[License Model](license-model.md)** - License model, prices, and entitlements on cost responses
  - Included and bring-your-own prices, the saving, and license recommendations
  - `LicenseEntitlementSourceService` paging, filters, and validation

- **[Vulnerability Source](vulnerability-source.md)** - `VulnerabilitySourceService.GetVulnerabilities`
  - CVSS v3 band counts, where unset means unknown and zero means none known
  - Batches, coverage, and the scorer input

- **[Plan formats](plan-formats.md)** - Terraform Plan JSON, OpenTofu, and CloudFormation change sets
  - Canonical format names, source identities, and `ParseAction` mapping
  - Unchanged and unknown properties, and declared-template compatibility

- **[Policy Source](policy-source.md)** - `PolicySourceService.EvaluatePolicies`
  - Write a plugin that reports pass, fail, or not applicable for your own rules
  - The result contract, resource inputs, and conformance

- **[Cost Event Source](cost-event-source.md)** - `CostEventSourceService.ListCostEvents`
  - Stateless, read-only, cursor-polled feed of normalized cost events
  - Request filters, chronological ordering, deduplication, and conformance

- **[Rate Cards](rate-card.md)** - A price list that the user writes, for prices a plugin can't get any other way
  - Write a card: fields, units, dates, regions, and how to fix mistakes
  - Use cards in a plugin: what the plugin must calculate, check, and show

- **[Plugin commands](plugin-commands.md)** - `manifest`, `info`, `validate-config`, and `refresh-data` on
  `pluginsdk.Run`
  - Canonical manifest from reported plugin info
  - Capability and setting inspection that omits secret values
  - First download and refresh of local plugin data

- **[Plugin Migration Guide](PLUGIN_MIGRATION_GUIDE.md)** - Breaking change migrations
  - Version upgrade paths
  - Backwards compatibility
  - Deprecation timelines

### FOCUS 1.5 (Cost & Usage)

- **[FOCUS Columns Reference](focus-columns.md)** - FinOps FOCUS 1.5 Cost and Usage column mapping
  - Required column definitions
  - Data type specifications
  - Mapping from cloud providers

### SDK Reference

- **[SDK Documentation](../sdk/go/pluginsdk/README.md)** - Go SDK comprehensive guide
  - `Serve()` function and ServeConfig
  - Environment variable handling
  - Structured logging with zerolog
  - Prometheus metrics integration
  - FOCUS cost record builder
  - Response validation helpers

- **[Property Mapping](PROPERTY_MAPPING.md)** - Cloud provider property extraction
  - AWS property mapping (ARN, region, SKU)
  - Azure property mapping
  - GCP property mapping
  - How the host flattens Pulumi inputs into `tags`

- **[Testing Framework](../sdk/go/testing/README.md)** - Plugin testing reference
  - Test harness with bufconn
  - Mock plugin implementation
  - Conformance testing (Basic/Standard/Advanced)
  - Performance benchmarks

- **[SDK Conformance Testing](conformance.md)** - Conformance checks and black-box binary runner
  - Opt-in spec version and standard cost RPC gates
  - Connect transport parity checks
  - Black-box TCP and compiled binary conformance (`PORT=<n>` startup protocol)

### Observability

- **[Observability Guide](../OBSERVABILITY_GUIDE.md)** - Comprehensive observability implementation
  - Health check endpoints
  - Metrics collection
  - Service Level Indicators (SLIs)
  - Distributed tracing with OpenTelemetry
  - Structured logging
  - Dashboard templates

### Plugin Registry

- **[Plugin Registry Specification](plugin-registry-specification.md)** - Registry design and implementation
  - Plugin discovery and versioning
  - Security and validation
  - Registration workflow

### Examples

- **[Examples Directory](../examples/README.md)** - Reference implementations
  - PricingSpec JSON examples (10 cross-provider examples)
  - gRPC request samples
  - Billing model demonstrations

## SDK Package Reference

The Go SDK consists of these packages:

| Package | Description | Documentation |
|---------|-------------|---------------|
| `sdk/go/proto` | Generated protobuf code | [Go Reference](https://pkg.go.dev/github.com/rshade/finfocus-spec/sdk/go/proto) |
| `sdk/go/pluginsdk` | Plugin development SDK | [README](../sdk/go/pluginsdk/README.md) |
| `sdk/go/pluginsdk/mapping` | Property extraction helpers | [Property Mapping](PROPERTY_MAPPING.md) |
| `sdk/go/pricing` | Domain types and validation | [SDK CLAUDE.md](../sdk/go/CLAUDE.md) |
| `sdk/go/ratecard` | Rate card parser and lookup | [README](../sdk/go/ratecard/README.md) |
| `sdk/go/currency` | ISO 4217 currency validation | [SDK CLAUDE.md](../sdk/go/CLAUDE.md) |
| `sdk/go/registry` | Plugin registry domain types | [SDK CLAUDE.md](../sdk/go/CLAUDE.md) |
| `sdk/go/testing` | Testing framework | [README](../sdk/go/testing/README.md) |

## gRPC Service Reference

The [v1 contract](../proto/finfocus/v1/) defines 13 services and 38 RPCs, including the deprecated
`ObservabilityService` and its three methods.
See the [migration checklist](PLUGIN_MIGRATION_GUIDE.md#v20-removal-checklist).
The core `CostSourceService` provides 15 RPC methods.

| RPC Method | Description | Documentation |
|------------|-------------|---------------|
| `Name` | Plugin identification | [Developer Guide](../PLUGIN_DEVELOPER_GUIDE.md#name-rpc) |
| `Supports` | Resource support check | [Developer Guide](../PLUGIN_DEVELOPER_GUIDE.md#supports-rpc) |
| `GetActualCost` | Historical cost data | [Developer Guide](../PLUGIN_DEVELOPER_GUIDE.md#getactualcost-rpc) |
| `GetProjectedCost` | Cost projections | [Developer Guide](../PLUGIN_DEVELOPER_GUIDE.md#getprojectedcost-rpc) |
| `GetPricingSpec` | Pricing specifications | [Developer Guide](../PLUGIN_DEVELOPER_GUIDE.md#getpricingspec-rpc) |
| `EstimateCost` | Pre-deployment cost estimation | [Developer Guide](../PLUGIN_DEVELOPER_GUIDE.md#estimatecost-rpc) |
| `GetRecommendations` | Cost optimization advice | [Developer Guide](../PLUGIN_DEVELOPER_GUIDE.md#getrecommendations-rpc) |
| `GetBudgets` | Budget tracking and alerts | [Developer Guide](../PLUGIN_DEVELOPER_GUIDE.md#getbudgets-rpc) |
| `GetPluginInfo` | Plugin metadata and capabilities | [Contract](../proto/finfocus/v1/costsource.proto) |
| `GetCarbonEmissions` | Historical emissions | [Contract](../proto/finfocus/v1/costsource.proto) |
| `BatchCost` | Batch cost queries | [Contract](../proto/finfocus/v1/costsource.proto) |
| `ResolveResourceTypes` | Resource type mapping | [Contract](../proto/finfocus/v1/costsource.proto) |
| `DryRun` | Field mapping introspection | [Contract](../proto/finfocus/v1/costsource.proto) |
| `DismissRecommendation` | Record a dismissal | [Contract](../proto/finfocus/v1/costsource.proto) |
| `GetRecommendationHistory` | Recommendation lifecycle events | [Contract](../proto/finfocus/v1/costsource.proto) |

## Contributing to Documentation

When adding or updating documentation:

1. Follow the existing structure and formatting
2. Use proper markdown syntax
3. Include code examples where appropriate
4. Run `make lint-markdown` to validate formatting
5. Update this index when adding new documents

## Version Information

- **Specification Version**: [Current release](../.release-please-manifest.json) (root entry)
- **Go SDK**: go 1.27.3
- **Node.js**: v24.21.0 (see mise.toml)
- **FOCUS Version**: 1.5 (Cost & Usage)
