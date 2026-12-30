# FinFocus Plugin Testing Framework

This package provides a comprehensive testing framework for FinFocus plugin
implementations, including integration tests, performance benchmarks, and conformance validation.

## Overview

The testing framework consists of several key components:

- **Test Harness**: In-memory gRPC testing environment using bufconn
- **Mock Plugin**: Configurable mock implementation for testing
- **Conformance Suite**: Four-category test suite with three conformance levels
- **Performance Benchmarks**: Standardized performance testing with latency baselines
- **Concurrency Tests**: Thread safety and parallel request handling validation

### Test Categories

The conformance suite organizes tests into four categories:

| Category            | Description                               | Example Tests                                               |
| ------------------- | ----------------------------------------- | ----------------------------------------------------------- |
| **Spec Validation** | JSON schema and data format compliance    | Billing mode enum, currency format, required fields         |
| **RPC Correctness** | Protocol behavior and response validation | Name response format, error handling, time range validation |
| **Performance**     | Latency thresholds and response time      | Method latency, baseline variance (< 10%)                   |
| **Concurrency**     | Thread safety and parallel execution      | Parallel requests, response consistency                     |

### Conformance Levels

| Level        | Description              | Requirements                                          |
| ------------ | ------------------------ | ----------------------------------------------------- |
| **Basic**    | Required for all plugins | Core functionality, spec compliance                   |
| **Standard** | Production-ready plugins | Reliability, consistency, 10 parallel requests        |
| **Advanced** | High-performance plugins | Strict latency, 50+ parallel requests, variance < 10% |

## Quick Start

### Basic Plugin Testing

```go
package main

import (
    "testing"

    plugintesting "github.com/rshade/finfocus-spec/sdk/go/testing"
    pbc "github.com/rshade/finfocus-spec/sdk/go/proto/finfocus/v1"
)

// Assume you have a plugin implementation
func TestMyPlugin(t *testing.T) {
    plugin := &MyPluginImpl{} // Your implementation

    // Run basic integration tests
    harness := plugintesting.NewTestHarness(plugin)
    harness.Start(t)
    defer harness.Stop()

    // Test individual methods
    client := harness.Client()
    ctx := context.Background()

    resp, err := client.Name(ctx, &pbc.NameRequest{})
    if err != nil {
        t.Fatalf("Name() failed: %v", err)
    }

    if err := plugintesting.ValidateNameResponse(resp); err != nil {
        t.Errorf("Invalid response: %v", err)
    }
}
```

### Running Conformance Tests

```go
func TestPluginConformance(t *testing.T) {
    plugin := &MyPluginImpl{}

    // Create conformance suite
    suite := plugintesting.NewConformanceSuite()

    // Register all test categories
    plugintesting.RegisterSpecValidationTests(suite)
    plugintesting.RegisterRPCCorrectnessTests(suite)
    plugintesting.RegisterPerformanceTests(suite)
    plugintesting.RegisterConcurrencyTests(suite)

    // Run tests at desired conformance level
    result := suite.Run(plugin, plugintesting.ConformanceLevelStandard)

    // Print detailed report
    plugintesting.PrintReportTo(result, os.Stdout)

    if !result.Passed() {
        t.Errorf("Plugin failed conformance tests")
    }
}

// Or use convenience functions
func TestPluginConformanceSimple(t *testing.T) {
    plugin := &MyPluginImpl{}

    // Run standard conformance (includes Basic + Standard tests)
    result, err := plugintesting.RunStandardConformance(plugin)
    if err != nil {
        t.Fatalf("conformance tests failed to run: %v", err)
    }
    plugintesting.PrintReportTo(result, os.Stdout)

    if !result.Passed() {
        t.Errorf("Plugin failed conformance: %d/%d tests failed",
            result.Summary.Failed, result.Summary.Total)
    }
}
```

### Sample Resource

Every check that sends a resource descriptor sends one sample resource. The default is
`plugintesting.DefaultSampleResource()` (provider `aws`, resource type `ec2`, SKU `t3.micro`,
region `us-east-1`), kept for compatibility. A plugin that does not price that resource fails
those checks however it behaves, so supply one your plugin prices:

```go
func TestPluginConformanceWithSample(t *testing.T) {
    plugin := &MyPluginImpl{}

    sample := plugintesting.CreateResourceDescriptor("custom", "instance", "standard", "region-1")
    result, err := plugintesting.RunConformance(plugin, plugintesting.ConformanceLevelStandard,
        plugintesting.WithSampleResource(sample))
    if err != nil {
        t.Fatalf("conformance tests failed to run: %v", err)
    }
    if !result.Passed() {
        t.Errorf("Plugin failed conformance: %d/%d tests failed",
            result.Summary.Failed, result.Summary.Total)
    }
}
```

- The sample must pass `ValidateResourceDescriptor`; otherwise `RunConformance` returns an error
  before any check runs. An unknown level is also an error, and options cannot change the level.
- The suite copies the sample when the option is built and again for every check, so neither
  your later edits nor one check's edits change what another check sends.
- The `GetActualCost` checks send the sample in `GetActualCostRequest.resource`, together with
  `resource_id` and the time window. No check sends an actual-cost request without a resource:
  such a request has no pricing inputs, so it has no correct answer for a list-price plugin.
- `SuiteConfig.SampleResource` sets the same thing for suites built with
  `NewConformanceSuiteWithConfig`. Custom checks read it with `harness.SampleResource()`, which
  returns a copy they may change.
- `RunBasicConformance`, `RunStandardConformance`, and `RunAdvancedConformance` are
  `RunConformance` with no options. The standalone runners (`RunSpecValidation`,
  `RunRPCCorrectness`, `RunPerformanceBenchmarks`, `RunConcurrencyTests`) use the default.

### Plugin Name

A plugin reports one name, its install name (the plugin directory a host installs it under), from
both the `Name` RPC and `GetPluginInfo`. The name checks are opt-in: set the install name with
`WithExpectedName` (or `SuiteConfig.ExpectedName`) and every level adds two Basic checks. Without it
neither check is registered, so results and counts stay as they were.

- `RPCCorrectness_NameMatchesExpected` compares the `Name` answer with the install name.
- `RPCCorrectness_NameMatchesPluginInfo` compares the `GetPluginInfo` name with the `Name` answer. A
  plugin whose `GetPluginInfo` answers `Unimplemented` passes without a comparison.

`RegisterRPCCorrectnessTests` reads `ExpectedName` when it registers, so a suite built with
`NewConformanceSuiteWithConfig` must set it in that configuration, not with a later `SetConfig`.

```go
result, err := plugintesting.RunConformance(plugin, plugintesting.ConformanceLevelBasic,
    plugintesting.WithExpectedName("my-plugin"))
```

A failed name check is reported like any other failed check. Its error wraps
`ErrPluginNameMismatch` and quotes both names, so `errors.Is` finds it in the results.

### Manifest spec version

A plugin names its spec version in the manifest (`specification.spec_version`) and again
in `GetPluginInfo`. The check is opt-in: pass the manifest version with
`WithManifestSpecVersion` (or `SuiteConfig.ManifestSpecVersion`) and every level adds one
Basic check, `RPCCorrectness_SpecVersionMatchesManifest`. Without it the check is not
registered, so results and counts stay as they were.

The check reads the `GetPluginInfo` snapshot the suite already took. It does not send
another RPC. The manifest schema writes `0.8.1` and `GetPluginInfo` writes `v0.8.1`; one
leading `v` is ignored. A plugin whose `GetPluginInfo` answers `Unimplemented` passes
without a comparison.

`RegisterRPCCorrectnessTests` reads `ManifestSpecVersion` when it registers, so a suite
built with `NewConformanceSuiteWithConfig` must set it in that configuration, not with a
later `SetConfig`.

```go
manifest, err := pluginsdk.LoadManifest("plugin.json")
if err != nil {
    t.Fatal(err)
}

result, err := plugintesting.RunConformance(plugin, plugintesting.ConformanceLevelBasic,
    plugintesting.WithManifestSpecVersion(manifest.GetSpecification().GetSpecVersion()))
```

A failed check wraps `ErrSpecVersionMismatch` and quotes both versions.

`pluginsdk.CheckManifestSpecVersion` does the same comparison for a `LoadManifest` result
against `pluginsdk.SpecVersion`, for a test that does not run the suite.

### Performance Testing

```go
func TestPluginPerformance(t *testing.T) {
    plugin := &MyPluginImpl{}
    suite := plugintesting.NewPerformanceTestSuite(plugin)
    suite.RunPerformanceTests(t)
}

func BenchmarkMyPlugin(b *testing.B) {
    plugin := &MyPluginImpl{}
    harness := plugintesting.NewTestHarness(plugin)
    harness.Start(&testing.T{})
    defer harness.Stop()

    client := harness.Client()
    ctx := context.Background()

    b.ResetTimer()
    for i := 0; i < b.N; i++ {
        _, err := client.Name(ctx, &pbc.NameRequest{})
        if err != nil {
            b.Fatalf("Name() failed: %v", err)
        }
    }
}
```

## Components

### Conformance Suite

The `ConformanceSuite` is the main entry point for plugin validation:

```go
// Create and configure suite
suite := plugintesting.NewConformanceSuite()

// Configure options
suite.WithConfig(plugintesting.SuiteConfig{
    Timeout:          60 * time.Second,
    ParallelRequests: 10,
})

// Register test categories
plugintesting.RegisterSpecValidationTests(suite)
plugintesting.RegisterRPCCorrectnessTests(suite)
plugintesting.RegisterPerformanceTests(suite)
plugintesting.RegisterConcurrencyTests(suite)

// Run at desired level
result := suite.Run(plugin, plugintesting.ConformanceLevelStandard)
```

**Convenience Functions:**

```go
// Run all tests at specific level
result, err := plugintesting.RunBasicConformance(plugin)
result, err := plugintesting.RunStandardConformance(plugin)
result, err := plugintesting.RunAdvancedConformance(plugin)

// Any level, with options such as a sample resource your plugin prices
sample := plugintesting.CreateResourceDescriptor("custom", "instance", "standard", "region-1")
result, err := plugintesting.RunConformance(plugin, plugintesting.ConformanceLevelBasic,
    plugintesting.WithSampleResource(sample))
if err != nil {
    t.Fatalf("conformance tests failed to run: %v", err)
}
```

See [Sample Resource](#sample-resource) for which resource the checks send.

### Test Harness

The `TestHarness` provides an in-memory gRPC testing environment. It and the other
harnesses (`AllocatorHarness`, `ScorerHarness`, `UsageSourceHarness`,
`ContractCommitmentHarness`, `InvoiceDatasetHarness`) share one bufconn lifecycle,
so `Start`, `Stop`, and `Client` behave the same on every harness.

**Key Methods:**

- `NewTestHarness(impl)`: Create harness for plugin implementation
- `Start(t)`: Initialize client connection
- `Stop()`: Clean up resources
- `Client()`: Get gRPC client for testing
- `SampleResource()`: Get a copy of the resource descriptor conformance checks send

### Mock Plugin

The `MockPlugin` provides a configurable test implementation:

```go
// Basic mock plugin
plugin := plugintesting.NewMockPlugin()

// Configure supported providers/resources
plugin.SupportedProviders = []string{"aws", "azure"}
plugin.SupportedResources["aws"] = []string{"ec2", "s3"}

// Answer "not supported" when Supports asks about these capabilities (nil ignores the capability)
plugin.UnsupportedCapabilities = []pbc.PluginCapability{pbc.PluginCapability_PLUGIN_CAPABILITY_PROJECTED_COSTS}

// Configure error behavior
plugin.ShouldErrorOnName = true

// Configure response delays
plugin.NameDelay = 100 * time.Millisecond
```

**Specialized Mock Plugins:**

- `ConfigurableErrorMockPlugin()`: For error testing
- `SlowMockPlugin()`: For timeout/performance testing

### Projected Cost Breakdown

`ProjectedCostBreakdown` makes `GetProjectedCost` return a `cost_breakdown`. The values are
weights, scaled so the components sum to the mock's computed `cost_per_month`, which keeps the
response valid under `pluginsdk.ValidateGetProjectedCostResponse`. Weights must be finite and
non-negative with a positive sum; otherwise `GetProjectedCost` returns `codes.FailedPrecondition`,
because no scaling can make them valid. Nil (the default) means no breakdown, and dry-run responses
never carry one. Batch `PROJECTED` results include it too.

```go
plugin := plugintesting.NewMockPlugin()
plugin.ProjectedCostBreakdown = map[string]float64{"compute": 3, "root_volume": 1} // 75% / 25%
```

### Price Options

`ProjectedCostPriceOptions` and `EstimateCostPriceOptions` make `GetProjectedCost` and
`EstimateCost` return `price_options`. Each response gets a deep copy, so changing a response
never changes the mock or a later response. Entries are returned as configured: the mock does not
validate them or compute `savings_fraction`, so a test can feed invalid options to a host on
purpose. `cost_per_month` and `cost_monthly` are unchanged. Nil (the default) means no options,
dry-run projected responses never carry them, and batch results include them.

```go
plugin := plugintesting.NewMockPlugin()
plugin.ProjectedCostPriceOptions = []*pbc.PriceOption{{
    Category:        pbc.FocusPricingCategory_FOCUS_PRICING_CATEGORY_COMMITTED,
    Model:           "Reservation",
    Term:            "1 Year",
    UnitPrice:       0.0065,
    MonthlyCost:     4.745,
    UpfrontCost:     56.94,
    SavingsFraction: 0.375,
}}
```

### Region Prices

`RegionPrices` makes `GetProjectedCost` and `EstimateCost` return `region_prices`. The rows are
cloned onto each response and never change `cost_per_month` or `cost_monthly`. Dry-run responses
never carry them.

```go
plugin := plugintesting.NewMockPlugin()
plugin.RegionPrices = []*pbc.RegionPrice{
    {Region: "eastus", UnitPrice: 0.09, MonthlyCost: 65.70, Currency: "USD"},
}
```

`ValidateRegionPrices(rows)` holds the row rules: a region, finite non-negative prices, and an ISO
4217 currency. Errors wrap `ErrInvalidRegionPrice`. `ValidateProjectedCostResponse` and
`ValidateEstimateCostResponse` apply it, and the projected validator also returns
`ErrRegionPricesWithDryRun` for rows on a dry-run response. `pluginsdk` uses the same function and
sentinels, so plugin self-validation and the conformance suite agree.

### On-Demand Equivalent

Set `MockPlugin.OnDemandEquivalentMonthlyCost` to a `*float64` to add the on-demand monthly
equivalent to DYNAMIC projected and estimate responses. Nil leaves it absent, and present zero is
preserved. Non-DYNAMIC and dry-run mock responses leave it absent. The shared
`ValidateOnDemandEquivalent` rule rejects present NaN, infinity, negative values, or a category
other than DYNAMIC. The projected and estimate harness validators apply this rule and return the
same `ErrOnDemandEquivalentInvalidValue` and `ErrOnDemandEquivalentInvalidCategory` sentinels as
`pluginsdk`.

### Batch Cost Testing

`MockPlugin` includes batch RPC controls for conformance and integration tests:

- `ShouldErrorOnBatchCost`: force top-level BatchCost RPC failure
- `BatchCostDelay`: add latency to simulate slower backends
- `UnsupportedBatchResourceTypes`: per-resource partial failure injection (`resource_type_unsupported=true`)

Example:

```go
plugin := plugintesting.NewMockPlugin()
plugin.UnsupportedBatchResourceTypes["unsupported_resource"] = true

harness := plugintesting.NewTestHarness(plugin)
harness.Start(t)
defer harness.Stop()

ctx := context.Background()
resp, err := harness.Client().BatchCost(ctx, &pbc.BatchCostRequest{
    QueryType: pbc.CostQueryType_COST_QUERY_TYPE_ESTIMATE,
    Resources: []*pbc.ResourceDescriptor{
        plugintesting.CreateResourceDescriptor("aws", "ec2", "t3.micro", "us-east-1"),
        plugintesting.CreateResourceDescriptor("aws", "unsupported_resource", "", "us-east-1"),
    },
})
require.NoError(t, err)
require.Len(t, resp.GetResults(), 2)
```

Batch conformance coverage includes:

- Query type behavior (`ESTIMATE`, `ACTUAL`, `PROJECTED`, `DRY_RUN`, `UNSPECIFIED`)
- Positional ordering (`results[i]` matches `resources[i]`)
- Partial failure semantics (mixed success/error in one response)
- Fallback path behavior for plugins without `BatchCostHandler`

### Validation Functions

The framework provides comprehensive response validation:

```go
// Validate individual responses
err := plugintesting.ValidateNameResponse(nameResp)
err := plugintesting.ValidateSupportsResponse(supportsResp)
err := plugintesting.ValidateActualCostResponse(actualCostResp)
err := plugintesting.ValidateActualCostBillingAccount(actualCostReq, actualCostResp)
err := plugintesting.ValidateProjectedCostResponse(projectedResp)
err := plugintesting.ValidatePricingSpecResponse(specResp)

// Validate protobuf messages
err := plugintesting.ValidatePricingSpec(spec)
err := plugintesting.ValidateActualCostResult(result)

// Validate request inputs against the contract limits
err := plugintesting.ValidateResourceDescriptor(resource)
err := plugintesting.ValidateTags(resource.GetTags())
err := plugintesting.ValidateGetActualCostRequest(actualCostReq) // checks req.Resource when set
```

`ValidateResourceDescriptor` applies the contract limits: at most `MaxTagCount` (50) tags, keys of at
most `MaxTagKeyLength` (128) bytes, values of at most `MaxTagValueLength` (2048) bytes, and an
`attributes` encoded size of at most `MaxAttributesBytes` (65536). An oversized `attributes` returns a
`*ContractError` with `Field` `attributes` that wraps `ErrAttributesTooLarge`:

```go
if errors.Is(err, plugintesting.ErrAttributesTooLarge) {
    // the host must trim or redact attributes before sending
}
```

`ValidateActualCostBillingAccount` enforces the `GetActualCostRequest.billing_account_id` echo rule:
when the request carries a non-empty id, every attached FOCUS record must carry the same id, or the
error wraps `ErrBillingAccountIDMismatch` and names the field, for example
`results[1].focus_record.billing_account_id`. Results without a FOCUS record pass, and an empty request
id places no constraint on the records. `MockPlugin` attaches a FOCUS record to each actual cost
result only when the request carries an id.

`ValidateGetActualCostRequest` checks `GetActualCostRequest.resource` last, with
`ValidateResourceDescriptor`, when it is set; an unset descriptor is not an error. When the request
carries a descriptor, `MockPlugin` copies its `resource_type`, `region`, and `sku` into the FOCUS
record's `resource_type`, `region_id`, and `sku_id`. Costs never depend on it.

### Usage Source Testing

Helpers for plugins that implement `UsageSourceService.GetStats` (see
[docs/usage-source.md](../../../docs/usage-source.md)).

#### `ValidateGetStatsRequest`

`ValidateGetStatsRequest(req)` (in `contract.go`) checks the request rules. A usage source can call
it first and return `codes.InvalidArgument` on failure.

| Rule | Check | Error |
| ---- | ----- | ----- |
| Q1 | Request is non-nil | `ErrNilRequest` |
| Q2 | `start` and `end` are set together or not at all | `*ContractError` wrapping `ErrNilStartTime` / `ErrNilEndTime` |
| Q3 | `start` is not after `end` | `*ContractError` wrapping `ErrInvertedStatsWindow` |

A request with neither timestamp is a run-rate request and is valid. There is no minimum or maximum
window length, so a 5-minute window is fine. `scope`, `selector`, and `metrics` are not checked:
unknown metrics belong in the response's `warnings`, not in an error.

#### `ValidateStatsResponse`

`ValidateStatsResponse(resp)` returns `nil` or the **first** violation. Every error wraps
`ErrInvalidStatsResponse` and names the offending `rows[i]` or `priceable[i]` entry.

| Rule | Check |
| ---- | ----- |
| V1 | Response is non-nil |
| V2 | `mode` is not `STATS_MODE_UNSPECIFIED` |
| V3 | Each row's subject has a `kind` key |
| V4 | `kind` is `workload` or `node` (`__idle__` and `__cluster__` are allocator-only) |
| V10 | A `kind=node` row has a non-empty `node` key |
| V5 | Each subject key is documented or has the form `label.<non-empty>` |
| V6 | `metric` and `unit` are nonblank and `amount` is finite and non-negative |
| V7 | Each (subject, metric) pair appears at most once |
| V8 | Each priceable entry is non-nil with a non-empty `id` |
| V9 | A priceable entry tagged `kind=node` has an `id` equal to some row's `node` value |

Rows are checked in index order (V3, V4, V10, V5, V6, V7 per row), then priceable entries (V8,
V9). The validator accepts node capacity rows with no priceable entry (for example Fargate), a
`kind=cluster` control plane with no matching rows, priceable entries without a `kind` tag, custom
metrics and units, and an empty response whose mode is set. It does not check unit/metric
consistency or duplicate priceable IDs.

#### `UsageSourceHarness`

`UsageSourceHarness` serves any type with a `GetStats` method over an in-memory bufconn, so a
usage-only plugin can be tested without `pluginsdk.Serve`:

```go
func TestMyUsageSource(t *testing.T) {
    h := plugintesting.NewUsageSourceHarness(&MyUsageSource{})
    h.Start(t)
    defer h.Stop()

    resp, err := h.Client().GetStats(context.Background(), &pbc.GetStatsRequest{})
    require.NoError(t, err)
    require.NoError(t, plugintesting.ValidateStatsResponse(resp))
}
```

#### `RunUsageSourceConformance`

`RunUsageSourceConformance(t, impl)` serves `impl` over the harness and over Connect. Both
transports run `run_rate`, `historical_or_declined`, `inverted_window`, `one_sided_window`,
`selector_kept`, and `unknown_metric_accepted`. A historical window may be a valid historical
response or `InvalidArgument`. The selector scenario does not judge filtering. An unknown metric
passes when the call succeeds, the mode is run-rate, the response validates, a warning is
non-empty, and no row uses that metric. A warning does not excuse returning it.

```go
func TestMyUsageSourceConformance(t *testing.T) {
    plugintesting.RunUsageSourceConformance(t, &MyUsageSource{})
}
```

### Optional Cost RPCs and Connect

Standard certification includes DryRun, BatchCost, ResolveResourceTypes, GetCarbonEmissions,
DismissRecommendation, and GetRecommendationHistory. See
[docs/conformance.md](../../../docs/conformance.md) for which of those are strict and which accept
the SDK fallback. History follows `PLUGIN_CAPABILITY_RECOMMENDATION_HISTORY`.

`RunConnectTransportConformance(t, impl)` compares `Name` and those six calls across bufconn and
Connect. It compares status codes and is separate from `RunStandardConformance`. Each call has its
own timeout. Each dismiss call uses a fresh high-entropy id, chosen once for that call. Run dismiss
probes on an isolated test plugin. A passing result does not inspect the plugin's other
recommendations.

```go
func TestMyPluginConnect(t *testing.T) {
    plugintesting.RunConnectTransportConformance(t, plugin)
}
```

### Spot Recommendation Helpers

`ValidateRecommendationSpot(category, score)` is the shared rule behind `pluginsdk.ValidateRecommendation`
and the `RPCCorrectness_GetRecommendationsSpot` check. It returns `ErrRecommendationSpotInvalidValue` or
`ErrRecommendationSpotInvalidCategory` and does not allocate on valid input. `NewSpotRecommendation(id, risk)`
builds a valid `DYNAMIC` recommendation for tests; a risk of `0` means unknown.

```go
plugin := plugintesting.NewMockPlugin()
plugin.SetRecommendationsConfig(plugintesting.RecommendationsConfig{
    Recommendations: []*pbc.Recommendation{plugintesting.NewSpotRecommendation("rec-1", 0.12)},
})
```

### Recommendation Impact Metric Helpers

`ValidateRecommendationImpactMetrics(current, projected)` is the shared rule behind
`pluginsdk.ValidateRecommendationImpact` and the `RPCCorrectness_GetRecommendationsSpot` check. Each entry
needs a known kind, a finite non-negative value, and exactly its kind's canonical unit, and a kind may appear
once per list; empty lists are valid. Errors wrap one of the five `ErrRecommendationImpactMetric*` sentinels
and start with the list and index. It does not allocate on valid input. `CanonicalImpactMetricUnit(kind)`
returns `gCO2e`, `kWh`, or `L`; `NewImpactMetric(kind, value)` builds an entry with that unit; and
`NewImpactMetricsRecommendation(id, current, projected)` builds a `MODIFY` recommendation carrying both lists.

```go
carbon := pbc.MetricKind_METRIC_KIND_CARBON_FOOTPRINT
plugin := plugintesting.NewMockPlugin()
plugin.SetRecommendationsConfig(plugintesting.RecommendationsConfig{
    Recommendations: []*pbc.Recommendation{plugintesting.NewImpactMetricsRecommendation("rec-1",
        []*pbc.ImpactMetric{plugintesting.NewImpactMetric(carbon, 1200)},
        []*pbc.ImpactMetric{plugintesting.NewImpactMetric(carbon, 950)},
    )},
})
```

### Supported Resource Helpers

`ValidateSupportedResources(resources, providers)` is the shared rule behind `pluginsdk.PluginInfo.Validate`,
both `pluginsdk` plugin-info paths, and the `RPCCorrectness_SupportedResourcesMatchSupports` check. Every
failure wraps `ErrInvalidSupportedResources` and names the cloud and the entry; a valid list of up to 64
entries per cloud does not allocate. `MatchResourceTypePattern(pattern, resourceType)` is the matcher for
entries: `*` matches any run including `/` and `:`, `?` matches one code point, and it does not allocate.
`MockPlugin.AdvertisedResourceTypes` makes the mock advertise a list; nil, the default, advertises none.

```go
plugin := plugintesting.NewMockPlugin()
plugin.SupportedProviders = []string{"custom"}
plugin.SupportedResources = map[string][]string{"custom": {"custom:widget:Thing"}}
plugin.AdvertisedResourceTypes = map[string][]string{"custom": {"custom:widget:*"}}
```

### Cost Provenance Helpers

Set `MockPlugin.ImpactOnly = true` to emit estimated carbon observations with zero cost.
The Standard provenance check runs `ValidateActualCostImpact` on each page. Marked rows require
zero cost and at least one observation.
See [impact-only results](../../../docs/impact-only.md) for comparison rules.

`ValidateCostProvenance(p)` is the rule behind both actual-cost response validators and the
`RPCCorrectness_GetActualCostProvenance` check: it accepts `COST_PROVENANCE_UNSPECIFIED`, `BILLED`, and
`ESTIMATED`, and otherwise returns an error wrapping `ErrInvalidCostProvenance` that names the number.
`ValidateActualCostResponse` applies it to every result (`result[1]: provenance: invalid cost provenance 7`).
`IsValidCostProvenance` is the predicate; both are allocation free.
`MockPlugin.ActualCostProvenance` marks every generated actual-cost result, on the paged and batch paths;
zero, the default, leaves results unmarked.

```go
plugin := plugintesting.NewMockPlugin()
plugin.ActualCostProvenance = pbc.CostProvenance_COST_PROVENANCE_ESTIMATED
```

### Billed Coverage Helpers

`ValidateBilledCoverage(resp)` is the rule behind both actual-cost response validators, and
`ValidateBilledCoveragePages(pages)` applies it to all pages of one answer. `KeepableBilledDays(pages)` returns
the settled days with their billed results. Failures wrap `ErrInvalidBilledCoverage`, `ErrMissingBilledDay`,
`ErrEstimatedSettledDay`, or `ErrBilledCoveragePages`. A response without coverage always passes.

`MockPlugin.ActualCostBilledCoverage` makes the mock return one billed result per whole UTC day in the
window, with matching coverage whose newest two days have not settled:

```go
plugin := plugintesting.NewMockPlugin()
plugin.ActualCostBilledCoverage = true
```

`KeepableBilledDays` also fails with `ErrBilledResultNotDaily` when a billed result states a charge period outside its
UTC day, and with the errors below when a split charge is wrong. The two validators accept both, because the answer's
total is still right.

### Split Charge Helpers

`ValidateSplitCharges(results)` checks the results that carry a `split_charge`, and `ValidateCompleteSplitCharges(results)`
also checks that the shares of each charge total its full amount. Failures wrap `ErrInvalidSplitCharge`,
`ErrSplitChargeMismatch`, `ErrSplitChargeExceeded`, or `ErrSplitChargeIncomplete`.

`MockPlugin.ActualCostSplitCharge` adds one share of a monthly fee for each whole UTC day in the window. Each
resource has its own fee of 1.00 for each day of the month, so every share is 1.00:

```go
plugin := plugintesting.NewMockPlugin()
plugin.ActualCostSplitCharge = true
```

### Recommendation Scorer Testing

Helpers for plugins that implement `RecommendationScorerService.ScoreRecommendations` (see
[docs/recommendation-scoring.md](../../../docs/recommendation-scoring.md)).

- `ValidateScoreRecommendationsRequest(req, maxBatchSize)` rejects an empty request, nil or repeated
  ids, a batch above `maxBatchSize`, undefined signals, an undefined `identifier_mode`, and a
  `session_id` over 128 characters or with non-printable characters, a malformed `omitted_fields` list
  (empty, duplicate, over 64 entries or 128 bytes, or a path that does not resolve against
  `Recommendation`), with `codes.InvalidArgument`. A batch above `maxBatchSize` also carries a
  `BATCH_TOO_LARGE` `ErrorInfo` detail (`IsBatchTooLarge`).
- `ValidateScoreRecommendationsResponse(req, resp)` checks index alignment, echoed ids, `[0, 1]` and
  `[0, 3]` ranges, `ResourceError` codes other than OK and no `resource_type_unsupported`,
  `max_batch_size`, signal support, the echoed `session_id`, duplicate groups (one-member groups are valid in a
  session), and the `ScorerInfo` lists (no empty `provider_request_ids` or `models` entry, and `model` equal to
  `models[0]` when `models` is set) and `scorer.valid_for` (unset or a non-negative duration; zero means
  do not reuse).
- `MockRecommendationScorer` is the reference scorer (fixed rules, no model by default). With a `session_id` it
  derives group ids from the session and the resource and action type, so they match across batches. It
  does not read a field listed in `omitted_fields` as thin evidence. It is not a `MockPlugin` method, so
  `MockPlugin` capabilities do not change. `WithScorerModels(...)` reports `models` and its first entry as
  `model`; `WithScorerProviderRequestIDs(...)` reports `provider_request_ids` and sets the deprecated
  `provider_request_id` to the first id. `WithScorerValidFor` sets `scorer.valid_for`.
- `RunScorerConformance(t, impl)` serves `impl` over a `ScorerHarness` and runs nineteen structural
  scenarios: `single_recommendation`, `mixed_batch`, `reversed_order`, `signal_subset`,
  `unsupported_signal`, `unspecified_signal`, `identifier_modes`, `empty_request`, `duplicate_ids`,
  `oversize_batch`, `session_echo`, `session_across_batches`, `session_isolation`,
  `omitted_fields_accepted`, `omitted_fields_rejected`, `unscorable_item` (a recommendation with no
  resource, sent alone when `max_batch_size` is 1; scores, a per-item error, or a whole-call
  `InvalidArgument` all pass, but a `BATCH_TOO_LARGE` rejection fails and any per-item error must
  follow the rules), `lifecycle_and_vulnerabilities` (a recommendation whose resource info
  carries a support lifecycle and a vulnerability summary must be answered), `policy_context_accepted`
  (a packed PASS `PolicyEvaluation` on the resource must be answered), and `policy_context_rejected`
  (a wrong Any type and a FAIL with no severity are each `InvalidArgument`). It checks no score
  values. `oversize_batch` requires the `BATCH_TOO_LARGE` `ErrorInfo` detail (`IsBatchTooLarge`). A
  twentieth scenario, `advertised_limits`, runs when `impl` serves `GetPluginInfo` (its served
  metadata is read; a scorer advertising neither key passes) or implements
  `AdvertisedScorerMetadataSource`. It compares the `scorer_max_batch_size` and
  `scorer_supported_signals` metadata with the response.

```go
func TestMyScorer(t *testing.T) {
    plugintesting.RunScorerConformance(t, &MyScorer{})
}
```

### Support Lifecycle, License, and Vulnerability Source Testing

Each source has a reference mock and a conformance runner. The runners serve the source over an in-memory
bufconn harness and check its answers, not its data, so a source that knows no products passes.

| Source | Mock | Runner |
| ------ | ---- | ------ |
| Support lifecycle | `MockSupportLifecycleSource` | `RunSupportLifecycleSourceConformance` |
| License entitlements | `MockLicenseEntitlementSource` | `RunLicenseEntitlementConformance` |
| Vulnerabilities | `MockVulnerabilitySource` | `RunVulnerabilitySourceConformance` |

The lifecycle and vulnerability runners cover batch alignment, unknown products as normal answers, the empty
batch, and the batch cap with the `BATCH_TOO_LARGE` reason. The vulnerability mock answers products in
`Summaries` with their counts. The lifecycle and vulnerability mocks advertise a coverage map through
`SupportedLifecycle()` and `SupportedVulnerabilities()`.

The validators are `ValidateSupportLifecycle`, `ValidateSourceSupportLifecycle`, `ValidateVulnerabilitySummary`, and the
request and response validators of each source. A valid response allocates nothing.

The scorer runner includes a `lifecycle_and_vulnerabilities` scenario that sends a recommendation whose resource
info carries a lifecycle and a vulnerability summary. The request validator checks only the envelope of those
two records, so a malformed lifecycle or summary on a resource is reported per item and does not fail the batch.
A set `resource.policy_evaluation` does fail the request when the Any type is wrong or the evaluation is invalid.
`policy_context_accepted` and `policy_context_rejected` cover that.

### Policy Source Testing

`MockPolicySource` answers from `Evaluations` and `Failures`, keyed by `resource_type`. An unlisted type is
unknown. `RunPolicySourceConformance(t, impl)` checks one resource, a batch of 100, an unlisted provider
name, and rejection of an empty batch, an oversize batch (with `BATCH_TOO_LARGE`), and a resource with no
provider or type. It does not judge your rules.

### Cost Event Source Testing

`NewMockCostEventSource(events)` builds a reference source sorted by `(occurred_at ASC, id ASC)` that
validates every event and rejects duplicate IDs. `RunCostEventSourceConformance(t, impl)` checks full
cursor walks, cross-page chronological order and ID uniqueness, stable ordering across page sizes,
`page_size > 1000` clamping, `since`, `until`, `types`, `min_severity`, `provider`, and `account_id` filters,
empty filter results, and `InvalidArgument` rejections for negative `page_size`, `until <= since`,
unspecified or unknown `types`, unknown `min_severity`, oversize `provider` or `account_id`, malformed
cursors, and cursors replayed under different filters. `CompareCostEvents` and `SortCostEvents` sort events
canonically, `PaginateCostEvents` provides keyset pagination, and `ValidateCostEvent`,
`ValidateListCostEventsRequest`, and `ValidateListCostEventsResponse` run in zero allocations on valid inputs
(pages up to 64 events).

### Allocator Testing

Helpers for plugins that implement `AllocatorService.Allocate` (see
[docs/allocator.md](../../../docs/allocator.md)). The same rules are available from production code
through `pluginsdk`, which delegates to these functions.

#### `ResolveCurrency` and `ValidateAllocateRequest`

`ResolveCurrency(priced)` returns the single distinct non-empty currency across `priced = true`
entries, or `USD` when all are empty. More than one returns an error wrapping `ErrMixedCurrency`.

`ValidateAllocateRequest(req)` returns the first violation. Every error carries
`codes.InvalidArgument`, has no `rpc error:` prefix, and names the `priced[i]` entry, so an
allocator can return it unchanged.

| Rule | Check | Error wraps |
| ---- | ----- | ----------- |
| Q1 | Request and every `priced` entry are non-nil | `ErrInvalidAllocateRequest` |
| Q2 | `priced = false` entries have `cost = 0` | `ErrInvalidAllocateRequest` |
| Q3 | `cost` is finite and non-negative | `ErrInvalidAllocateRequest` |
| Q4 | At most one non-empty currency over priced entries | `ErrInvalidAllocateRequest`, `ErrMixedCurrency` |
| Q5 | No two entries share `(tags.kind, id)` | `ErrInvalidAllocateRequest` |
| Q6 | `priced = true` node entries have a non-empty `id` | `ErrInvalidAllocateRequest` |
| Q7 | `start` and `end` are set together, and `start` is not after `end` | `ErrInvalidAllocateRequest` |

Usage rows and the `selector` are not validated; the allocator interprets them.

A non-empty `AllocateRequest.selector` marks a partial selection: node capacity still covers every
workload, so idle and cluster rows include capacity used by unselected workloads. Every invariant
still holds. Allocators should add a warning, and hosts should omit or label idle and cluster rows.
See [Partial Selections](../../../docs/allocator.md#partial-selections).

#### `ValidateAllocateResponse`

`ValidateAllocateResponse(req, resp)` returns `nil` or the first violation, wrapping
`ErrInvalidAllocateResponse` and naming the `rows[i]` entry.

| Rule | Check |
| ---- | ----- |
| P1 | Response is non-nil; `policy_digest` and `effective_policy_json` are non-empty |
| P2 | Each row's `kind` is `workload`, `__idle__`, or `__cluster__` |
| P3 | `__idle__` rows carry a `node` key |
| P4 | All component values, `cpu_cost`, `mem_cost`, and `total_cost` are finite and non-negative |
| P5 | Populated `cost_components` sum to the total with exact CPU and memory mirrors when present. Otherwise non-cluster rows sum CPU and memory within tolerance |
| P6 | Every row's currency equals the resolved currency |
| P7 | Each priced node has exactly one `__idle__` row with its `id` |
| P8 | An echoed `start` and `end`, when present, equal the request's in seconds and nanoseconds; a response with neither passes, so older allocators stay valid |

#### `CheckConservation`

`CheckConservation(req, resp, relEpsilon)` passes when the row totals equal the priced total
within `max(relEpsilon × abs(expected), ConservationAbsoluteFloor)`. Use
`DefaultConservationEpsilon` (1e-6); the floor is 1e-9. It returns an error, never a pass, for NaN
or infinite costs and totals and for a negative or non-finite epsilon. A mismatch is a
`*ConservationError` with `Expected`, `Actual`, `Difference` (actual minus expected), and
`Currency`, wrapping `ErrConservation`:

```go
var consErr *plugintesting.ConservationError
if errors.As(plugintesting.CheckConservation(req, resp, plugintesting.DefaultConservationEpsilon), &consErr) {
    t.Errorf("off by %+g %s", consErr.Difference, consErr.Currency)
}
```

#### Allocator Conformance

`RunAllocatorConformance(t, impl)` serves `impl` over an `AllocatorHarness` and runs fifteen
subtests. `impl` is any `AllocateServer`: a type with an `Allocate` method, such as a
`pluginsdk.AllocatorProvider` or a `pbc.AllocatorServiceServer`.

```go
func TestMyAllocator(t *testing.T) {
    plugintesting.RunAllocatorConformance(t, &MyAllocator{})
}
```

Every allocation scenario checks that the call succeeds, that `ValidateAllocateResponse` passes,
and that `CheckConservation` holds. Fixture usage is valid usage-source output (checked with
`ValidateStatsResponse`), with a distinct `namespace`/`pod` per workload.

| Subtest | Fixture | Extra check |
| ------- | ------- | ----------- |
| `single_node` | One priced node, two workloads | — |
| `three_nodes` | Three priced nodes with workloads | — |
| `empty_cluster` | Two priced nodes, no workloads | Idle rows total the node costs |
| `fully_packed_node` | Requests equal allocatable | Idle row present |
| `unpriced_node` | One priced and one unpriced node | Idle row required only for the priced node |
| `control_plane` | Three nodes plus a priced control plane | At least one `__cluster__` row |
| `over_requested_node` | Requests exceed allocatable | Idle row present and non-negative |
| `policy_unknown_field` | Effective policy plus an unknown top-level key | `InvalidArgument` naming the key |
| `policy_unknown_version` | Effective policy with `version` 2147483647 | `InvalidArgument` |
| `empty_request` | No usage, no priced | No rows; 64-character hex digest; integer `version` |
| `fingerprint_stable` | The same request twice | Equal digests and effective policies |
| `fingerprint_empty_equals_braces` | `policy_json` empty and `{}` | Equal digests |
| `row_provenance` | Single-node cluster | Any row with `allocated_method_id` also has `allocated_resource_id`; provenance itself is optional |
| `period_echoed` | Single node with a `start` and `end` (nanos set) | Response echoes the period exactly |
| `selector_keeps_invariants` | Single node with `selector` `{"namespace": "payments"}` | Every invariant and conservation still hold |

The assertions are policy-agnostic: bad policies are derived from the allocator's own effective
policy. Only the top level is probed for unknown keys, because a nested object may be a map field
that accepts any key.

`NewAllocatorHarness(impl)` with `Start(t)`, `Client()`, and `Stop()` serves an allocator for your
own tests, like `UsageSourceHarness`.

### Contract Commitment Testing

Rules for `SupplementalDatasetService.GetContractCommitments` live here, because this package
cannot import `pluginsdk`; the `pluginsdk` functions of the same names delegate to them. Every
failure wraps one sentinel (`ErrInvalidContractCommitment`, `ErrInvalidContractCommitmentsRequest`,
or `ErrInvalidContractCommitmentsResponse`) and carries `codes.InvalidArgument`.

- `ValidateContractCommitment(c)`: the rules `ContractCommitmentBuilder.BuildFocus14` applies, with
  the builder's messages, including the FOCUS 1.5 duration rule (no Quarter unit, largest whole
  unit). `ValidateContractCommitmentBase(c)` is the smaller set `Build` applies and does not check
  the duration.
- `IsValidPricingCurrency(code)`: the FOCUS 1.5 `PricingCurrency` rule shared with `pluginsdk`. An
  ISO 4217 code or a consumption currency (`Credits`) passes; a case variant of an ISO code (`usd`)
  and empty fail. It does not allocate.
- `ValidateGetContractCommitmentsRequest(req)`: `start` and `end` set together or not at all,
  valid, and `end` after `start`; `page_size` not negative.
- `ContractCommitmentMatchesWindow(c, start, end)`: overlap with the half-open window.
- `PaginateContractCommitments(list, pageSize, pageToken)`: one page, next token, and total.
- `ValidateGetContractCommitmentsResponse(req, resp)`: page size bound, valid records matching the
  window, unique IDs, and `total_count`.

#### `MockContractCommitmentSource`

The reference producer. `NewMockContractCommitmentSource(commitments)` rejects nil, invalid, or
duplicate commitments, so it never serves data that fails the validators above. It is a separate
type rather than a `MockPlugin` method, so `MockPlugin`'s capabilities do not change.

#### Contract Commitment Conformance

```go
func TestCommitmentConformance(t *testing.T) {
    plugintesting.RunContractCommitmentConformance(t, myPlugin)
}
```

`RunContractCommitmentConformance` serves the implementation over a `ContractCommitmentHarness`
(bufconn) and runs seven source-agnostic subtests: `full_walk`, `stable_order`, `window_filter`,
`window_one_bound`, `window_inverted`, `negative_page_size`, and `malformed_page_token`. They
check the source's own data for consistency (valid pages, no duplicates across pages, an exact
`total_count`, stable order, window matching) and that bad requests fail with InvalidArgument, so
they pass for an empty source too.

### Invoice Dataset Testing

`GetBillingPeriods` and `GetInvoiceDetails` use the same window and page rules. Failures wrap
`ErrInvalidBillingPeriodsRequest`, `ErrInvalidBillingPeriodsResponse`,
`ErrInvalidInvoiceDetailsRequest`, or `ErrInvalidInvoiceDetailsResponse`.

- `BillingPeriodMatchesWindow` and `InvoiceDetailMatchesWindow` compare the billing period to the
  half-open window without allocating. A period that ends exactly at the window start does not match.
- `ValidateGetBillingPeriodsResponse` requires a valid billing period and a unique
  `(invoice_issuer_name, billing_period_start)` on the page.
- `ValidateGetInvoiceDetailsResponse` requires a valid invoice line and a unique `invoice_detail_id`.
- `MockInvoiceDatasetSource` serves both datasets. It is not a `MockPlugin` method.
- `RunInvoiceDatasetConformance` serves the provider over bufconn and runs the commitment scenarios
  for each RPC.

### FOCUS Record Validation (Contextual FinOps)

The `pluginsdk` package provides comprehensive FOCUS 1.2/1.3 validation for cost records:

```go
import "github.com/rshade/finfocus-spec/sdk/go/pluginsdk"

// Basic validation (fail-fast mode)
err := pluginsdk.ValidateFocusRecord(record)

// Aggregate mode - collect all validation errors
opts := pluginsdk.ValidationOptions{Mode: pluginsdk.ValidationModeAggregate}
errs := pluginsdk.ValidateFocusRecordWithOptions(record, opts)
for _, err := range errs {
    log.Printf("Validation error: %v", err)
}
```

**Validation Rules Enforced:**

| Rule   | Severity | Description                                                   | Sentinel Error                         |
| ------ | -------- | ------------------------------------------------------------- | -------------------------------------- |
| FR-001 | Critical | EffectiveCost must not exceed BilledCost                      | `ErrEffectiveCostExceedsBilledCost`    |
| FR-002 | Critical | ListCost must be >= EffectiveCost                             | `ErrListCostLessThanEffectiveCost`     |
| FR-003 | Major    | CommitmentDiscountStatus required when ID set + Usage charges | `ErrCommitmentStatusMissing`           |
| FR-004 | Major    | CommitmentDiscountId required when Status is set              | `ErrCommitmentIDMissingForStatus`      |
| FR-005 | Major    | CapacityReservationStatus required when ID set + Usage        | `ErrCapacityReservationStatusMissing`  |
| FR-005 | Major    | CapacityReservationId required when Status is set             | `ErrCapacityReservationIDMissing`      |
| FR-006 | Minor    | PricingUnit required when PricingQuantity > 0                 | `ErrPricingUnitMissing`                |

**Error Checking with Sentinel Errors:**

```go
import "errors"

err := pluginsdk.ValidateFocusRecord(record)
if errors.Is(err, pluginsdk.ErrEffectiveCostExceedsBilledCost) {
    // Handle cost hierarchy violation
}
if errors.Is(err, pluginsdk.ErrCommitmentStatusMissing) {
    // Handle commitment discount consistency issue
}
```

**Exemptions:**

- ChargeClass `CORRECTION` is exempt from cost hierarchy rules (FR-001, FR-002) and contracted cost validation
- Negative costs (credits/refunds) are exempt from hierarchy validation (FR-001, FR-002)
- Zero costs (free tier) pass validation without error
- ChargeCategory `PURCHASE` does not require CommitmentDiscountStatus (FR-003) or CapacityReservationStatus (FR-005)

**Performance:**

- Zero allocations on valid records (sentinel error pattern)
- Benchmarks: ~1000 ns/op for full validation, 0 B/op, 0 allocs/op

### Conformance Result

The `ConformanceResult` contains detailed test execution information:

```go
type ConformanceResult struct {
    Version          string                           // Report schema version
    Timestamp        time.Time                        // When suite was executed
    PluginName       string                           // Name from plugin's Name() RPC
    LevelAchieved    ConformanceLevel                 // Highest level passed
    Summary          ResultSummary                    // Aggregate test counts
    Categories       map[TestCategory]*CategoryResult // Results by category
    Duration         time.Duration                    // Total execution time
}

type ResultSummary struct {
    Total   int // Total tests executed
    Passed  int // Tests that passed
    Failed  int // Tests that failed
    Skipped int // Tests skipped
}

type TestResult struct {
    Name     string        // Canonical check name
    Method   string        // RPC method tested
    Category TestCategory  // Test category
    Success  bool          // Pass/fail status
    Error    error         // Error if failed
    Duration time.Duration // Test execution time
    Details  string        // Additional information
}
```

**Reporting:**

```go
// Print to stdout
plugintesting.PrintReportTo(result, os.Stdout)

// Get JSON report
jsonReport := result.ToJSON()
```

### Helper Functions

```go
// Create test data
resource := plugintesting.CreateResourceDescriptor("aws", "ec2", "t3.micro", "us-east-1")
start, end := plugintesting.CreateTimeRange(24) // 24 hours ago to now

// Performance measurement
metrics, err := plugintesting.MeasurePerformance("TestName", 100, func() error {
    _, err := client.Name(ctx, &pbc.NameRequest{})
    return err
})
```

## Testing Levels

### 1. Basic Integration Tests

Tests core functionality of all RPC methods:

```go
func TestBasicPluginFunctionality(t *testing.T)
func TestErrorHandling(t *testing.T)
func TestInputValidation(t *testing.T)
func TestMultipleProviders(t *testing.T)
func TestConcurrentRequests(t *testing.T)
func TestDataConsistency(t *testing.T)
```

**Run with:**

```bash
go test -v -run TestBasicPluginFunctionality
```

### 2. Performance Benchmarks

Standardized performance tests for all RPC methods:

```go
func BenchmarkName(b *testing.B)
func BenchmarkSupports(b *testing.B)
func BenchmarkGetActualCost(b *testing.B)
func BenchmarkGetProjectedCost(b *testing.B)
func BenchmarkGetPricingSpec(b *testing.B)
func BenchmarkGetRecommendations_LargeResultSet(b *testing.B)
func BenchmarkGetRecommendations_LargeResultSetPagination(b *testing.B)
func BenchmarkAllMethods(b *testing.B)
func BenchmarkConcurrentRequests(b *testing.B)
```

**Run with:**

```bash
go test -bench=. -benchmem
```

### 3. Conformance Tests

The conformance suite provides multi-level validation across four test categories.

#### Test Categories

**Spec Validation Tests:**

- `SpecValidation_ValidPricingSpec` - Schema-compliant response validation
- `SpecValidation_BillingModeEnum` - Valid billing mode enumeration
- `SpecValidation_RequiredFields` - Required field presence

**RPC Correctness Tests:**

- `RPCCorrectness_NameResponse` - Valid Name response format
- `RPCCorrectness_NameMatchesPluginInfo` - The `GetPluginInfo` name equals the `Name` answer (Basic, only
  with `WithExpectedName`; a plugin whose `GetPluginInfo` answers `Unimplemented` passes). See
  [Plugin Name](#plugin-name)
- `RPCCorrectness_NameMatchesExpected` - The `Name` answer equals the install name set with
  `WithExpectedName` (Basic, only with that option)
- `RPCCorrectness_SpecVersionMatchesManifest` - `GetPluginInfo` `spec_version` names the manifest
  spec version set with `WithManifestSpecVersion` (Basic, only with that option; one leading `v` is
  ignored; `Unimplemented` passes without a comparison). See [Manifest spec version](#manifest-spec-version)
- `RPCCorrectness_SupportsValidation` - Supports validation behavior
- `RPCCorrectness_ErrorHandling` - Proper gRPC error codes
- `RPCCorrectness_TimeRangeValidation` - Time range validation
- `RPCCorrectness_ConsistentResponses` - Response consistency
- `RPCCorrectness_GetActualCostBillingAccount` - FOCUS records echo the request `billing_account_id`
  (Standard level; plugins without FOCUS records or with no data pass)
- `RPCCorrectness_GetActualCostWithResource` - GetActualCost accepts a request carrying `resource`, a
  descriptor with tags and nested `attributes` (Standard; a plugin that ignores the field or has no data
  passes, a plugin that rejects it fails)
- `RPCCorrectness_GetActualCostProvenance` - Every actual-cost result it reads (page size 10, up to 100
  pages) carries a defined `provenance` (Standard; unmarked, billed, estimated, and mixed results pass, as
  do no data and a plugin that declares no capabilities and answers `Unimplemented`; an undefined value
  fails with `ErrInvalidCostProvenance`, naming the page, result, and value)
- `RPCCorrectness_GetActualCostBilledCoverage` - When the plugin sets `billed_coverage`, the rules hold over
  every page for the last 14 whole UTC days (Standard; skipped, as a pass whose details start with
  `skipped:`, when no page sets coverage or the plugin does not answer the whole window)
- `RPCCorrectness_GetActualCostSplitCharges` - When the plugin returns split charges or `billed_coverage`, shares add
  up, bills are daily, and shares are the same in a 14-day and a 7-day window; otherwise skipped (Standard)
- `RPCCorrectness_GetProjectedCostWithAttributes` - GetProjectedCost accepts a descriptor carrying nested
  `attributes` (Basic; a plugin that ignores the field passes)
- `RPCCorrectness_GetRecommendationsSpot` - Every recommendation it reads (up to 100 pages) pairs a non-zero
  `spot_interruption_risk_score` with `DYNAMIC` pricing and keeps it within 0.0 to 1.0, sets a license target
  only on `MODIFY` or `MIGRATE`, and carries valid impact metric lists (Standard; plugins
  that never set the fields, return no recommendations, or declare capabilities without recommendations
  pass, and so do plugins that declare no capabilities and answer `Unimplemented`; a plugin that declares
  `PLUGIN_CAPABILITY_RECOMMENDATIONS` and answers `Unimplemented` fails)
- `RPCCorrectness_SupportsCapability` - Supports answers an unspecified request, then one request per declared
  resource-scoped capability (`PROJECTED_COSTS`, `ACTUAL_COSTS`, `CARBON`, `RECOMMENDATIONS`, `ENERGY`, `WATER`,
  `PRICING_SPEC`, `ESTIMATE_COST`, `BATCH_COST`, `HISTORICAL_CARBON`), or projected and actual cost when the
  plugin declares none (Standard). Each answer must be a valid response, and a failure names the capability.
  Answer values are never judged, so a plugin that ignores the field passes.
- `RPCCorrectness_SupportedResourcesMatchSupports` - Reads `supported_resources` from the harness's one
  `GetPluginInfo` call (Standard). It fails on a malformed list (`ErrInvalidSupportedResources`), on a
  Supports error, and when the list has a key for the sample resource's cloud, Supports (any capability)
  accepts the sample, and no entry matches its type (`ErrSupportedResourcesHideType`) or a non-empty region
  list excludes the sample region (`ErrSupportedResourcesHideRegion`). A non-empty billing-mode list is
  judged only when `WithBillingMode` supplies a mode (`ErrSupportedResourcesHideBillingMode`); an empty
  mode does not. It passes when plugin info is unimplemented, there is no list or no key for that cloud,
  or Supports declines the sample. A listed type that Supports always declines cannot be found by one
  probe and is not checked.
- `RPCCorrectness_GetRecommendations_Pagination` - Pagination token handling
- `RPCCorrectness_GetRecommendations_Filtering` - Filter criteria validation
- `RPCCorrectness_GetRecommendations_ActionDetails` - Action type details

**Performance Tests:**

- `Performance_NameLatency` - Name RPC latency threshold
- `Performance_SupportsLatency` - Supports RPC latency threshold
- `Performance_GetProjectedCostLatency` - GetProjectedCost latency
- `Performance_GetPricingSpecLatency` - GetPricingSpec latency
- `Performance_GetRecommendationsLatency` - GetRecommendations latency
- `Performance_GetRecommendations_LargeResultSet` - Large result set performance
- `Performance_BaselineVariance` - Variance within 10% (SC-003)

**Concurrency Tests:**

- `Concurrency_ParallelRequests` - Thread-safe parallel execution
- `Concurrency_ConsistentUnderLoad` - Consistent responses under load
- `Concurrency_NoRaceConditions` - Race condition detection

#### Conformance Levels

**Basic Conformance** (Required for all plugins):

- All Spec Validation tests
- Core RPC Correctness tests

**Standard Conformance** (Production-ready):

- All Basic tests
- All RPC Correctness tests
- Standard Performance tests (10 parallel requests)

**Advanced Conformance** (High-performance):

- All Standard tests
- All Performance tests (strict latency thresholds)
- All Concurrency tests (50+ parallel requests)

**Run conformance tests:**

```go
func TestConformance(t *testing.T) {
    plugin := &MyPluginImpl{}

    // Choose conformance level
    result, err := plugintesting.RunBasicConformance(plugin)
    // result, err := plugintesting.RunStandardConformance(plugin)
    // result, err := plugintesting.RunAdvancedConformance(plugin)
    if err != nil {
        t.Fatalf("conformance tests failed to run: %v", err)
    }

    plugintesting.PrintReportTo(result, os.Stdout)

    if !result.Passed() {
        t.Fatalf("Plugin failed conformance: %d/%d tests failed",
            result.Summary.Failed, result.Summary.Total)
    }
}
```

**Custom test selection:**

```go
func TestCustomConformance(t *testing.T) {
    plugin := &MyPluginImpl{}

    suite := plugintesting.NewConformanceSuite()

    // Register only specific categories
    plugintesting.RegisterSpecValidationTests(suite)
    plugintesting.RegisterRPCCorrectnessTests(suite)
    // Skip performance and concurrency tests

    result := suite.Run(plugin, plugintesting.ConformanceLevelBasic)
    plugintesting.PrintReportTo(result, os.Stdout)
}
```

## Test Requirements by RPC Method

### Name()

**Basic Requirements:**

- MUST return non-empty plugin name
- Name MUST be ≤ 100 characters
- MUST respond within 100ms (advanced conformance)

**Validation:**

```go
func ValidateNameResponse(response *pbc.NameResponse) error
```

### Supports()

**Basic Requirements:**

- MUST handle nil resource gracefully (return false or error)
- MUST provide reason when resource not supported
- MUST be consistent (same input → same output)

**Standard Requirements:**

- SHOULD respond within 50ms for supported providers
- MUST validate all resource descriptor fields

### GetActualCost()

**Basic Requirements:**

- MUST validate time range (end > start)
- MUST return valid cost data structure
- Cost values MUST be non-negative
- MUST include source in results

**Standard Requirements:**

- SHOULD handle missing data gracefully (return empty or appropriate error)
- SHOULD support reasonable time ranges (up to 30 days)
- MUST provide meaningful error messages

**Advanced Requirements:**

- SHOULD handle large datasets efficiently (30+ days)
- MUST respond within 10 seconds for large queries

### GetProjectedCost()

**Basic Requirements:**

- MUST return valid pricing data
- Unit price MUST be non-negative
- Currency MUST be valid 3-character ISO code
- MUST reject unsupported resources
- MUST accept a descriptor that carries `attributes`. Reading the field is optional; a plugin that
  ignores it falls back to `tags`

**Standard Requirements:**

- SHOULD be consistent across calls
- SHOULD provide cost per month calculation
- MUST include billing detail information

### GetPricingSpec()

**Basic Requirements:**

- MUST return complete pricing specification
- MUST include all required fields (provider, resource_type, billing_mode, rate_per_unit, currency)
- Rate per unit MUST be non-negative
- Currency MUST be valid 3-character ISO code

**Standard Requirements:**

- SHOULD include metric hints for cost calculation
- SHOULD be consistent across calls
- SHOULD provide meaningful descriptions

### GetRecommendations()

**Basic Requirements:**

- MUST return empty list (not error) if plugin doesn't support recommendations
- Recommendations MUST include valid category, action_type, and resource info
- Impact MUST include estimated_savings and currency
- Summary MUST accurately reflect aggregated statistics
- A non-zero `spot_interruption_risk_score` MUST come with `pricing_category` `DYNAMIC` and stay within
  0.0 to 1.0 (checked at Standard level by `RPCCorrectness_GetRecommendationsSpot`)

**Standard Requirements:**

- SHOULD support pagination with page_size and page_token
- SHOULD support filtering by provider, category, and action_type
- MUST respond within 500ms for typical result sets (< 100 recommendations)

**Advanced Requirements:**

- MUST handle large result sets efficiently (1000+ recommendations)
- Pagination MUST be stable and consistent across pages
- SHOULD respond within 100ms for paginated requests

**Usage Examples:**

```go
// Basic GetRecommendations call
func TestGetRecommendations(t *testing.T) {
    plugin := &MyPluginImpl{}
    harness := plugintesting.NewTestHarness(plugin)
    harness.Start(t)
    defer harness.Stop()

    client := harness.Client()
    ctx := context.Background()

    // Get all recommendations
    resp, err := client.GetRecommendations(ctx, &pbc.GetRecommendationsRequest{})
    if err != nil {
        t.Fatalf("GetRecommendations() failed: %v", err)
    }
    if resp == nil {
        t.Fatal("GetRecommendations() returned nil response")
    }

    // Validate response structure
    if resp.GetSummary() == nil {
        t.Error("Summary should not be nil")
    }
    if resp.GetSummary().GetTotalRecommendations() != int32(len(resp.GetRecommendations())) {
        t.Error("Summary count mismatch")
    }
}

// Test with filtering
func TestGetRecommendationsFiltered(t *testing.T) {
    plugin := plugintesting.NewMockPlugin()
    harness := plugintesting.NewTestHarness(plugin)
    harness.Start(t)
    defer harness.Stop()

    client := harness.Client()
    ctx := context.Background()

    // Filter by provider and category
    resp, err := client.GetRecommendations(ctx, &pbc.GetRecommendationsRequest{
        Filter: &pbc.RecommendationFilter{
            Provider: "aws",
            Category: pbc.RecommendationCategory_RECOMMENDATION_CATEGORY_COST,
        },
    })

    // The following examples demonstrate various filter configurations.
    // Error handling shown once at the end for brevity.

    // P0: Filter by priority and minimum savings threshold
    resp, err = client.GetRecommendations(ctx, &pbc.GetRecommendationsRequest{
        Filter: &pbc.RecommendationFilter{
            Priority:            pbc.RecommendationPriority_RECOMMENDATION_PRIORITY_HIGH,
            MinEstimatedSavings: 100.0, // Only recommendations saving $100+
            SortBy:              pbc.RecommendationSortBy_RECOMMENDATION_SORT_BY_ESTIMATED_SAVINGS,
            SortOrder:           pbc.SortOrder_SORT_ORDER_DESC,
        },
    })

    // P0: Filter by source for multi-source environments
    resp, err = client.GetRecommendations(ctx, &pbc.GetRecommendationsRequest{
        Filter: &pbc.RecommendationFilter{
            Source:   "kubecost",
            Provider: "kubernetes",
        },
    })

    // P1: Filter by account for enterprise multi-account setups
    resp, err = client.GetRecommendations(ctx, &pbc.GetRecommendationsRequest{
        Filter: &pbc.RecommendationFilter{
            AccountId: "123456789012",
            Provider:  "aws",
            SortBy:    pbc.RecommendationSortBy_RECOMMENDATION_SORT_BY_PRIORITY,
        },
    })

    // P2: Filter for automation pipelines - high confidence, recent only
    resp, err = client.GetRecommendations(ctx, &pbc.GetRecommendationsRequest{
        Filter: &pbc.RecommendationFilter{
            MinConfidenceScore: 0.8,
            MaxAgeDays:         7, // Recommendations from last 7 days
        },
    })

    // P2: Get recommendations for a specific resource
    resp, err = client.GetRecommendations(ctx, &pbc.GetRecommendationsRequest{
        Filter: &pbc.RecommendationFilter{
            ResourceId: "i-0abc123def456789",
        },
    })

    // Combined: SKU-based filtering with savings threshold
    resp, err = client.GetRecommendations(ctx, &pbc.GetRecommendationsRequest{
        Filter: &pbc.RecommendationFilter{
            Provider:            "aws",
            ResourceType:        "ec2",
            Sku:                 "t2.medium",
            Tags:                map[string]string{"env": "production"},
            MinEstimatedSavings: 50.0,
            Category:            pbc.RecommendationCategory_RECOMMENDATION_CATEGORY_COST,
        },
    })
    if err != nil {
        t.Fatalf("GetRecommendations() failed: %v", err)
    }
    if resp == nil {
        t.Fatal("GetRecommendations() returned nil response")
    }

    // Verify all recommendations match filter
    for _, rec := range resp.GetRecommendations() {
        if rec == nil {
            t.Error("Recommendation should not be nil")
            continue
        }
        if rec.GetResource() == nil {
            t.Error("Resource should not be nil")
            continue
        }
        if rec.GetResource().GetProvider() != "aws" {
            t.Errorf("Expected aws provider, got %s", rec.GetResource().GetProvider())
        }
        if rec.GetCategory() != pbc.RecommendationCategory_RECOMMENDATION_CATEGORY_COST {
            t.Errorf("Expected COST category, got %s", rec.GetCategory())
        }
    }
}

// Test pagination
func TestGetRecommendationsPagination(t *testing.T) {
    client := harness.Client()
    ctx := context.Background()

    // First page
    page1, err := client.GetRecommendations(ctx, &pbc.GetRecommendationsRequest{
        PageSize: 5,
    })
    if err != nil {
        t.Fatalf("GetRecommendations() page 1 failed: %v", err)
    }

    if len(page1.GetRecommendations()) > 5 {
        t.Errorf("Expected max 5 recommendations, got %d", len(page1.GetRecommendations()))
    }

    // Get next page if available
    if page1.GetNextPageToken() != "" {
        page2, err := client.GetRecommendations(ctx, &pbc.GetRecommendationsRequest{
            PageSize:  5,
            PageToken: page1.GetNextPageToken(),
        })
        if err != nil {
            t.Fatalf("GetRecommendations() page 2 failed: %v", err)
        }

        // Verify no duplicate IDs between pages
        page1IDs := make(map[string]bool)
        for _, rec := range page1.GetRecommendations() {
            page1IDs[rec.GetId()] = true
        }
        for _, rec := range page2.GetRecommendations() {
            if page1IDs[rec.GetId()] {
                t.Errorf("Duplicate recommendation ID across pages: %s", rec.GetId())
            }
        }
    }
}

// Test target_resources filtering (resource-scoped recommendations)
func TestGetRecommendationsTargetResources(t *testing.T) {
    client := harness.Client()
    ctx := context.Background()

    // Stack-scoped: Get recommendations for specific Pulumi stack resources
    resp, err := client.GetRecommendations(ctx, &pbc.GetRecommendationsRequest{
        TargetResources: []*pbc.ResourceDescriptor{
            {Provider: "aws", ResourceType: "ec2", Sku: "t3.large", Region: "us-east-1"},
            {Provider: "aws", ResourceType: "rds", Sku: "db.r5.large", Region: "us-east-1"},
        },
    })
    if err != nil {
        t.Fatalf("GetRecommendations() failed: %v", err)
    }
    // Only recommendations matching these resources are returned

    // Pre-deployment: Analyze proposed resources before creation
    resp, err = client.GetRecommendations(ctx, &pbc.GetRecommendationsRequest{
        TargetResources: []*pbc.ResourceDescriptor{
            {
                Provider:     "aws",
                ResourceType: "ec2",
                Sku:          "m5.4xlarge",  // SKU from Pulumi preview
                Region:       "us-west-2",
                Tags:         map[string]string{"env": "production"},
            },
        },
    })
    // Returns SKU-specific recommendations (e.g., "consider m5.2xlarge")

    // Batch + Filter: Combined target_resources AND filter (AND logic)
    resp, err = client.GetRecommendations(ctx, &pbc.GetRecommendationsRequest{
        TargetResources: []*pbc.ResourceDescriptor{
            {Provider: "aws", ResourceType: "ec2"},
            {Provider: "aws", ResourceType: "rds"},
        },
        Filter: &pbc.RecommendationFilter{
            Category: pbc.RecommendationCategory_RECOMMENDATION_CATEGORY_COST,
            Priority: pbc.RecommendationPriority_RECOMMENDATION_PRIORITY_HIGH,
        },
    })
    // Returns high-priority COST recommendations for ec2/rds resources only

    _ = resp // Use resp
}
```

**Target Resources Validation:**

```go
// Validate target_resources before request (max 100 resources)
targets := []*pbc.ResourceDescriptor{
    {Provider: "aws", ResourceType: "ec2"},
}
if err := plugintesting.ValidateTargetResources(targets); err != nil {
    t.Fatalf("Invalid target_resources: %v", err)
}
```

**Mock Plugin Configuration for Recommendations:**

```go
// Configure mock with recommendations
mock := plugintesting.NewMockPlugin()

// Default mock includes 12 sample recommendations
// Clear them for empty plugin test
mock.SetRecommendationsConfig(plugintesting.RecommendationsConfig{
    Recommendations: []*pbc.Recommendation{}, // Empty
})

// Or configure custom recommendations
mock.SetRecommendationsConfig(plugintesting.RecommendationsConfig{
    Recommendations: []*pbc.Recommendation{
        {
            Id:         "rec-001",
            Category:   pbc.RecommendationCategory_RECOMMENDATION_CATEGORY_COST,
            ActionType: pbc.RecommendationActionType_RECOMMENDATION_ACTION_TYPE_RIGHTSIZE,
            Resource: &pbc.ResourceRecommendationInfo{
                Id:       "i-abc123",
                Provider: "aws",
            },
            Impact: &pbc.RecommendationImpact{
                EstimatedSavings: 100.0,
                Currency:         "USD",
            },
        },
    },
})

// Configure error behavior
mock.SetRecommendationsConfig(plugintesting.RecommendationsConfig{
    ShouldError:  true,
    ErrorMessage: "mock recommendations error",
})
```

**Validating Recommendation Responses:**

```go
// Validate individual recommendations
if resp == nil {
    t.Fatal("Response cannot be nil")
}
if resp.GetSummary() == nil {
    t.Error("Summary cannot be nil in a valid response")
}
for _, rec := range resp.GetRecommendations() {
    if rec == nil {
        t.Error("Recommendation cannot be nil")
        continue
    }
    // Required fields
    if rec.GetId() == "" {
        t.Error("Recommendation ID is required")
    }
    if rec.GetCategory() == pbc.RecommendationCategory_RECOMMENDATION_CATEGORY_UNSPECIFIED {
        t.Error("Category must be specified")
    }
    if rec.GetResource() == nil {
        t.Error("Resource info is required")
    }

    // Validate impact
    if rec.GetImpact() != nil {
        if rec.GetImpact().GetCurrency() == "" {
            t.Error("Currency is required when impact provided")
        }
        if len(rec.GetImpact().GetCurrency()) != 3 {
            t.Error("Currency must be 3-character ISO code")
        }
    }

    // Validate action details based on type
    switch rec.GetActionType() {
    case pbc.RecommendationActionType_RECOMMENDATION_ACTION_TYPE_RIGHTSIZE:
        if rec.GetRightsize() == nil {
            t.Error("Rightsize action must have rightsize details")
        }
    case pbc.RecommendationActionType_RECOMMENDATION_ACTION_TYPE_ADJUST_REQUESTS:
        if rec.GetKubernetes() == nil {
            t.Error("Adjust requests must have kubernetes details")
        }
    }
}

// Validate summary calculations
var calcSavings float64
for _, rec := range resp.GetRecommendations() {
    if rec == nil {
        continue
    }
    if rec.GetImpact() != nil {
        calcSavings += rec.GetImpact().GetEstimatedSavings()
    }
}
if resp.GetSummary() == nil {
    t.Error("Cannot validate summary calculations without summary")
} else if math.Abs(calcSavings-resp.GetSummary().GetTotalEstimatedSavings()) > 0.01 {
    t.Errorf("Summary savings mismatch: calculated %.2f, reported %.2f",
        calcSavings, resp.GetSummary().GetTotalEstimatedSavings())
}
```

## Error Handling Requirements

### Expected Error Codes

- `InvalidArgument`: Invalid input parameters
- `NotFound`: Resource or data not found
- `Unavailable`: Service temporarily unavailable
- `PermissionDenied`: Access denied to resource/data
- `ResourceExhausted`: Rate limit or quota exceeded
- `Internal`: Internal service error

### Error Testing

```go
// Test error conditions
plugin.ShouldErrorOnName = true
_, err := client.Name(ctx, &pbc.NameRequest{})
if err == nil {
    t.Error("Expected error")
}

// Check error code
st, ok := status.FromError(err)
if !ok {
    t.Error("Expected gRPC status error")
}
if st.Code() != codes.Internal {
    t.Errorf("Expected Internal error, got %v", st.Code())
}
```

## Performance Requirements

### Latency Baselines

The conformance suite validates against these latency thresholds:

| Method                         | Standard | Advanced |
| ------------------------------ | -------- | -------- |
| Name()                         | 100ms    | 50ms     |
| Supports()                     | 50ms     | 25ms     |
| GetProjectedCost()             | 200ms    | 100ms    |
| GetPricingSpec()               | 200ms    | 100ms    |
| GetActualCost (24h)            | 2000ms   | 1000ms   |
| GetActualCost (30d)            | N/A      | 10000ms  |
| GetRecommendations (<100)      | 500ms    | 200ms    |
| GetRecommendations (paginated) | N/A      | 100ms    |

### Variance Requirements (SC-003)

- Advanced conformance requires benchmark variance ≤ 10% from baseline
- Measured over multiple iterations (default: 50 iterations)
- Helps ensure consistent performance under load

### Concurrency Requirements

| Level    | Parallel Requests | Requirements                    |
| -------- | ----------------- | ------------------------------- |
| Standard | 10                | Thread-safe, no race conditions |
| Advanced | 50                | Consistent responses under load |

### Memory Requirements

- Should not consume excessive memory for normal operations
- Must handle large datasets (30+ days) without memory issues
- Allocations tracked via benchmark tests

## CI/CD Integration

### GitHub Actions

Add to your `.github/workflows/test.yml`:

```yaml
name: Plugin Tests

on: [push, pull_request]

jobs:
  test:
    runs-on: ubuntu-latest
    steps:
      - uses: actions/checkout@v4
      - uses: actions/setup-go@v5
        with:
          go-version: "1.24"

      - name: Run Integration Tests
        run: go test -v ./...

      - name: Run Benchmarks
        run: go test -bench=. -benchmem

      - name: Run Conformance Tests
        run: go test -v -run TestConformance
```

### Makefile Integration

```makefile
.PHONY: test-integration test-conformance test-performance

test-integration:
 go test -v -run TestBasic

test-conformance:
 go test -v -run TestConformance

test-performance:
 go test -bench=. -benchmem

test-all: test-integration test-conformance test-performance
```

## Resource Identifier Fields

> **Import Note**: Examples in this section use the following import aliases:
>
> ```go
> import (
>     pbc "github.com/rshade/finfocus-spec/sdk/go/proto/finfocus/v1"
>     "github.com/rshade/finfocus-spec/sdk/go/pluginsdk"
> )
> ```

The `ResourceDescriptor` message supports two optional fields for resource identification:

### ID Field (Batch Correlation)

The `id` field enables request/response correlation in batch operations. When clients submit
multiple resources for recommendations, they can assign unique IDs to each resource and use
those IDs to match responses back to their original requests.

```go
// Create descriptors with unique IDs for batch correlation
descriptors := []*pbc.ResourceDescriptor{
    pluginsdk.NewResourceDescriptor(
        "aws", "ec2",
        pluginsdk.WithID("urn:pulumi:prod::myapp::aws:ec2/instance:Instance::web"),
        pluginsdk.WithSKU("t3.micro"),
        pluginsdk.WithRegion("us-east-1"),
    ),
    pluginsdk.NewResourceDescriptor(
        "aws", "ec2",
        pluginsdk.WithID("urn:pulumi:prod::myapp::aws:ec2/instance:Instance::api"),
        pluginsdk.WithSKU("t3.small"),
        pluginsdk.WithRegion("us-east-1"),
    ),
}

// Submit batch request
req := &pbc.GetRecommendationsRequest{TargetResources: descriptors}
resp, _ := client.GetRecommendations(ctx, req)

// Correlate responses by ID
for _, rec := range resp.GetRecommendations() {
    resourceID := rec.GetResource().GetId()  // Matches input ID
    // Match back to original request...
}
```

**Key points:**

- IDs are opaque strings - plugins MUST NOT validate or transform them
- Common formats: Pulumi URNs, UUIDs, application-specific identifiers
- Empty ID is valid and maintains backward compatibility

### ARN Field (Exact Matching)

The `arn` field enables exact resource lookup using canonical cloud identifiers.
When provided, plugins can use this for precise matching instead of fuzzy
type/sku/region/tags matching.

```go
// AWS resource with ARN for exact matching
desc := pluginsdk.NewResourceDescriptor(
    "aws", "ec2",
    pluginsdk.WithID("batch-001"),  // For correlation
    pluginsdk.WithARN("arn:aws:ec2:us-east-1:123456789012:instance/i-abc123"),  // For exact matching
)

// Azure resource with Resource ID
desc := pluginsdk.NewResourceDescriptor(
    "azure", "virtualMachines",
    pluginsdk.WithARN("/subscriptions/sub-1/resourceGroups/rg-1/providers/Microsoft.Compute/virtualMachines/vm-1"),
)

// GCP resource with Full Resource Name
desc := pluginsdk.NewResourceDescriptor(
    "gcp", "compute_engine",
    pluginsdk.WithARN("//compute.googleapis.com/projects/myproj/zones/us-central1-a/instances/vm1"),
)

// Kubernetes resource
desc := pluginsdk.NewResourceDescriptor(
    "kubernetes", "deployment",
    pluginsdk.WithARN("prod-cluster/default/Deployment/nginx"),
)
```

**Supported ARN formats:**

| Provider   | Format                                                           |
| ---------- | ---------------------------------------------------------------- |
| AWS        | `arn:aws:service:region:account:resource`                        |
| Azure      | `/subscriptions/{sub}/resourceGroups/{rg}/providers/...`         |
| GCP        | `//service.googleapis.com/projects/{project}/zones/{zone}/...`   |
| Kubernetes | `{cluster}/{namespace}/{kind}/{name}` or UID                     |
| Cloudflare | `{zone-id}/{resource-type}/{resource-id}`                        |

**Matching behavior:**

- ARN provided and valid → Use for exact resource lookup
- ARN empty or invalid → Fall back to type/sku/region/tags matching
- ARN format unrecognized → Log warning, use fallback matching

## Best Practices

### Plugin Implementation

1. **Implement all RPC methods** even if you return "not supported" errors
2. **Validate inputs** and return appropriate error codes
3. **Handle concurrency** safely - avoid shared mutable state
4. **Use timeouts** for external service calls
5. **Implement caching** for frequently requested data
6. **Provide meaningful error messages** to help users debug issues
7. **Preserve ID fields** - Copy `ResourceDescriptor.Id` to response fields for correlation

### Testing Implementation

1. **Test all supported providers and resource types**
2. **Test error conditions** and edge cases
3. **Test with realistic data sizes** (don't just test with 1-2 data points)
4. **Test concurrency** if your plugin will handle concurrent requests
5. **Test performance** under expected load

### Debugging Tips

1. **Use the mock plugin** to understand expected behavior
2. **Check validation errors** - they provide specific failure details
3. **Run conformance tests** to identify compliance issues
4. **Use performance tests** to identify bottlenecks
5. **Enable debug logging** in your plugin during testing

## Example Test Suite

```go
package myplugin_test

import (
    "os"
    "testing"

    "github.com/myplugin/internal"
    plugintesting "github.com/rshade/finfocus-spec/sdk/go/testing"
)

func TestMyPlugin(t *testing.T) {
    plugin := internal.NewMyPlugin()

    // Create test harness
    harness := plugintesting.NewTestHarness(plugin)
    harness.Start(t)
    defer harness.Stop()

    // Test individual methods
    t.Run("Name", func(t *testing.T) {
        resp, err := harness.Client().Name(context.Background(), &pbc.NameRequest{})
        if err != nil {
            t.Fatalf("Name() failed: %v", err)
        }
        if err := plugintesting.ValidateNameResponse(resp); err != nil {
            t.Errorf("Invalid response: %v", err)
        }
    })
}

func TestMyPluginConformance(t *testing.T) {
    plugin := internal.NewMyPlugin()

    // Run full conformance suite at Standard level
    result, err := plugintesting.RunStandardConformance(plugin)
    if err != nil {
        t.Fatalf("conformance tests failed to run: %v", err)
    }

    // Print detailed report
    plugintesting.PrintReportTo(result, os.Stdout)

    if !result.Passed() {
        t.Errorf("Plugin failed conformance: %d/%d tests failed",
            result.Summary.Failed, result.Summary.Total)
    }
}

func TestMyPluginCustomConformance(t *testing.T) {
    plugin := internal.NewMyPlugin()

    // Create custom suite with specific tests
    suite := plugintesting.NewConformanceSuite()
    plugintesting.RegisterSpecValidationTests(suite)
    plugintesting.RegisterRPCCorrectnessTests(suite)

    result, err := suite.Run(plugin, plugintesting.ConformanceLevelBasic)
    if err != nil {
        t.Fatalf("conformance tests failed to run: %v", err)
    }

    if !result.Passed() {
        t.Errorf("Plugin failed: %d/%d tests failed",
            result.Summary.Failed, result.Summary.Total)
    }
}

func BenchmarkMyPlugin(b *testing.B) {
    plugin := internal.NewMyPlugin()
    harness := plugintesting.NewTestHarness(plugin)
    harness.Start(&testing.T{})
    defer harness.Stop()

    client := harness.Client()
    ctx := context.Background()

    b.ResetTimer()
    for i := 0; i < b.N; i++ {
        _, _ = client.Name(ctx, &pbc.NameRequest{})
    }
}
```

## Capability-aware conformance

The built-in suite reads `GetPluginInfo.capabilities` once per run. A nonempty
list is authoritative for actual costs, projected costs, pricing specs, and
budgets. Advertised capabilities run the existing response validation checks.
For each unadvertised capability, the suite sends a valid request and requires
`Unimplemented`. These are executed protocol checks, not skipped tests. Pricing
spec support is independent of projected-cost support.

An empty list or an `Unimplemented` discovery RPC preserves the legacy contract:
pricing and actual-cost checks remain mandatory at their existing levels, and
budgets remain optional. Other discovery errors fail capability-dependent checks.
An advertised budgets capability must succeed; it cannot use the legacy optional
RPC exception. Unknown capabilities do not disable checks for known capabilities.

Use `RunConformance` with `ConformanceLevelStandard` to include the positive
actual-cost checks. Supply `WithSampleResource` when the default descriptor is
not suitable for the plugin. Always check both the returned error and
`result.Passed()`; validation failures are recorded in the result.

## Conformance Report Example

Running conformance tests produces a detailed report:

```text
================================================================================
                     FinFocus Plugin Conformance Report
================================================================================

Plugin:     my-cost-plugin
Level:      Standard
Duration:   1.234s

--------------------------------------------------------------------------------
                                Test Results
--------------------------------------------------------------------------------

Category: spec_validation
  ✓ SpecValidation_ValidPricingSpec                     [PASS]     12ms
  ✓ SpecValidation_BillingModeEnum                      [PASS]      8ms
  ✓ SpecValidation_RequiredFields                       [PASS]      5ms

Category: rpc_correctness
  ✓ RPCCorrectness_NameResponse                         [PASS]     15ms
  ✓ RPCCorrectness_SupportsValidation                   [PASS]     22ms
  ✓ RPCCorrectness_ErrorHandling                        [PASS]     18ms

Category: performance
  ✓ Performance_NameLatency                             [PASS]     45ms
  ✓ Performance_SupportsLatency                         [PASS]     32ms

--------------------------------------------------------------------------------
                                   Summary
--------------------------------------------------------------------------------

Total:    8 tests
Passed:   8
Failed:   0
Skipped:  0

Result:   PASS - Plugin conforms to Standard level
================================================================================
```

This testing framework ensures your plugin meets the FinFocus specification requirements and
provides a reliable, performant cost source for users.

## Cost parser conformance

Use a separate MockCostParser or your own ParseServer with fixtures valid for its advertised format.
The harness performs structural checks over gRPC and never prescribes vendor resources.

```go
package parser_test

import (
    "testing"

    pbc "github.com/rshade/finfocus-spec/sdk/go/proto/finfocus/v1"
    plugintesting "github.com/rshade/finfocus-spec/sdk/go/testing"
)

func TestParserConformance(t *testing.T) {
    limits := plugintesting.ParseLimits{
        Formats: []string{"fixture"}, InputModes: []string{"content"}, MaxInputBytes: 1024,
    }
    parser := plugintesting.NewMockCostParser(plugintesting.WithMockParseLimits(limits))
    request := &pbc.ParseRequest{
        Format: "fixture",
        Input: &pbc.ParseRequest_Files{Files: &pbc.ParseFileSet{Files: []*pbc.ParseFile{
            {Path: "input.fixture", Content: []byte("resource Example\n")},
        }}},
    }
    plugintesting.RunCostParseConformance(t, parser, plugintesting.CostParseConformanceConfig{
        Limits: limits, ValidRequest: request, ContentRequest: request,
    })
}
```

For path-capable providers, supply PathRequest referencing your own accessible stable temporary root.
Both advertised modes skip unsupported_input_mode; no content fixture skips path_traversal_rejected explicitly.
Checks are format_rejected, input_mode_xor, unsupported_input_mode, path_traversal_rejected, source_ids_unique,
unknown_not_absent, descriptors_valid and deterministic. Each call has a ten-second deadline. Determinism compares
100 responses per supplied fixture, excluding advisory expiration. Metadata is cross-checked when GetPluginInfo
is implemented. The descriptors_valid check also rejects a ParsedResource whose optional action is not a defined
ParseAction value; the zero UNSPECIFIED value is valid and fixtures need not set it.
Plan formats (`terraform_plan`, `opentofu_plan`, `cloudformation_changeset`) are not part of this registration.
Their token, identity, and action cases live in `testdata/plan_format_cases.json` and
[docs/plan-formats.md](../../../docs/plan-formats.md). `ValidateParseResponse` applies those rules only for
the three format names. Fixture and declared-template results still accept an unset action.
No advertised-limit-plus-one allocation or vendor-specific template is required.

Shared ValidateParseRequest performs no filesystem I/O. WithParseResource clones neutral fixture descriptors;
WithMockParseLimits controls small boundary cases. WithParseExpiration models a changing dependency, clones its
callback timestamp, and requires a concurrency-safe callback when shared. Ordinary pure-input mock results have no expiry.

## Black-Box TCP & Binary Conformance

Use `RunBinaryConformance`, `RunConformanceOnAddress`, `RunConformanceWithConn`, or `BinaryHarness` when certifying
compiled plugin binaries (including non-Go binaries implementing [PLUGIN_STARTUP_PROTOCOL.md](../../../docs/PLUGIN_STARTUP_PROTOCOL.md))
or already-running TCP endpoints over `grpc.ClientConnInterface`:

```go
result, err := plugintesting.RunBinaryConformance(
    plugintesting.BinaryConfig{
        BinaryPath: "./my-plugin",
    },
    plugintesting.ConformanceLevelStandard,
    plugintesting.WithExpectedName("my-plugin"),
)
```

For optional services over the same binary or TCP connection, call the `Run*ConformanceWithConn` helpers
(`RunPolicySourceConformanceWithConn`, `RunCostEventSourceConformanceWithConn`, `RunScorerConformanceWithConn`,
`RunAllocatorConformanceWithConn`, `RunCostParseConformanceWithConn`, `RunUsageSourceConformanceWithConn`,
`RunContractCommitmentConformanceWithConn`, `RunInvoiceDatasetConformanceWithConn`,
`RunLicenseEntitlementConformanceWithConn`, `RunSupportLifecycleSourceConformanceWithConn`,
`RunVulnerabilitySourceConformanceWithConn`). See [docs/conformance.md](../../../docs/conformance.md) for full details.

### Programmatic Optional-Service Runners (Non-`*testing.T`)

CLI hosts and standalone runners can invoke all 11 optional-service conformance suites directly without `*testing.T`.
Each function takes `(ctx context.Context, conn grpc.ClientConnInterface)` and returns `(*ConformanceResult, error)`.
Full parser conformance also takes a `CostParseConformanceConfig`. A nil `conn` returns `ErrNilConnection`, and a `ctx`
that is already done returns its own error. Plugin failures are recorded in the result. Judge it by the counts in
`Summary`: `LevelAchieved` certifies a plugin only when the core suite ran.

The runners are:

- `RunAllocatorConformanceWithConnContext`
- `RunUsageSourceConformanceWithConnContext`
- `RunVulnerabilitySourceConformanceWithConnContext`
- `RunSupportLifecycleSourceConformanceWithConnContext`
- `RunLicenseEntitlementConformanceWithConnContext`
- `RunContractCommitmentConformanceWithConnContext`
- `RunInvoiceDatasetConformanceWithConnContext`
- `RunCostEventSourceConformanceWithConnContext`
- `RunPolicySourceConformanceWithConnContext`
- `RunScorerConformanceWithConnContext`
- `RunCostParseConformanceWithConnContext`
- `RunCostParseBlackBoxConformanceWithConnContext` (needs no fixtures: `metadata_valid`, `format_rejected`,
  `input_mode_xor`, `input_mode_conflict`, `unsupported_input_mode`)

The existing `*testing.T` `Run*ConformanceWithConn` functions call these runners. `TestResult.Name` holds the check
name, both here and in the results of `ConformanceSuite.Run`, `RunConn`, and `RunCategory`.

## Resource ownership

Use `RunOwnershipSourceConformance` with `MockOwnershipSource` or your implementation.
Use `RunOwnershipSourceConformanceWithConn` for a [live catalog](../../../docs/ownership-source.md).

## SKU prices

Use [MockSkuPriceSource](../../../docs/sku-prices.md) with `RunSkuPriceConformance` to check price lists.

## Functional-unit counts

Run [RunUnitMetricSourceConformance](../../../docs/unit-metric-source.md) against a source or `MockUnitMetricSource`.

## Scoped costs

Use [RunScopedCostSourceConformance](../../../docs/scoped-cost.md) to check scope and window echoes.

Scoped rows accept [unit costs and SCI](../../../docs/scoped-cost.md#unit-economics-and-carbon-intensity).
