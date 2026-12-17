# SDK Conformance Testing

## Opt-in checks

These checks are registered only when the suite is given the value they compare. A run
that does not set the option keeps the same checks, results, and counts as before.

### Spec version

`RPCCorrectness_SpecVersionMatchesManifest` (Basic) compares the manifest field
`specification.spec_version` with the `spec_version` already read from `GetPluginInfo`.
It does not make its own call. Pass the manifest version with `WithManifestSpecVersion`
(`pluginsdk` or `sdk/go/testing`). An empty value leaves the check unregistered.

The manifest schema writes `0.8.1`. `GetPluginInfo` writes `v0.8.1`. Those name the
same version: one leading `v` is ignored, and the rest is compared exactly. Any other
difference fails with `ErrSpecVersionMismatch`, and the error quotes both versions.

A plugin whose `GetPluginInfo` answers `Unimplemented` passes without a comparison.

`pluginsdk.CheckManifestSpecVersion` compares a manifest from `LoadManifest` with the
spec version the test binary was built with. It returns the same sentinel.

## Standard cost RPCs

Standard certification calls six operations that were previously outside the suite. Basic
certification skips them.

| Check | Gate |
| ----- | ---- |
| `RPCCorrectness_DryRun` | Strict. Advertised dry run must answer. A published list that omits it must return Unimplemented |
| `RPCCorrectness_DismissRecommendation` | Strict, same rule. Each probe sends a new high-entropy id from `crypto/rand.Text` |
| `RPCCorrectness_GetCarbonEmissions` | Strict, on `PLUGIN_CAPABILITY_HISTORICAL_CARBON`. An empty page is valid |
| `RPCCorrectness_BatchCost` | Lenient. A success is validated even when the capability is absent. Advertised Unimplemented fails |
| `RPCCorrectness_ResolveResourceTypes` | Lenient, same rule as batch cost. The request uses the type `conformance_instance` |
| `RPCCorrectness_GetRecommendationHistory` | Strict, on `PLUGIN_CAPABILITY_RECOMMENDATION_HISTORY` (25). Inference adds it when `RecommendationHistorySupport.SupportsRecommendationHistory` returns true. `WithCapabilities` replaces that list. An embedded unimplemented server leaves it unset. An empty capability list still passes `Unimplemented`. A non-empty list without 25 must return `Unimplemented`, so a provider-only plugin that serves history fails until it declares 25. The id is `conformance-disposable` |

History accepts NotFound for `conformance-disposable`. Dismiss accepts NotFound for the probe id sent
on that call. The suite does not read a dismiss id from GetRecommendations. A successful dismiss
must echo that same id when `success` is true. `success` false passes. Run dismiss probes on an
isolated test plugin. A passing dismiss result answers the probe id. It does not inspect the
plugin's other recommendations, and a plugin that records dismissals can store the probe id.

The carbon check requires an id, a provider, an explicit finite nonnegative `gCO2e` value, a
resolved method and scope, and an end after start. It does not apply the one-month calendar rule
in `pluginsdk.ValidateGetCarbonEmissionsResponse`.

Dry run accepts an unsupported resource type. Each field mapping must be present and use a defined
status. The check does not measure the dry-run latency budget.

## Connect transport

`RunConnectTransportConformance` compares `Name` and those six operations over bufconn gRPC and a
Connect handler on an HTTP test server. It compares status codes. Each gRPC call and each Connect
call has its own timeout. A cancelled or expired local context fails the pass even when the status
codes match. Each dismiss call uses its own fresh id, chosen once for that call so an echo
comparison uses the id that was sent. History still uses `conformance-disposable` with a transport
suffix. Run the pass on an isolated test plugin. It is not a second Standard suite.

```go
plugintesting.RunConnectTransportConformance(t, plugin)
```

## Performance Conformance

### GetPluginInfo Latency

- **Standard Conformance**: ≤100ms average across 10 iterations
- **Advanced Conformance**: ≤50ms average across 10 iterations
- **Legacy Plugin Handling**: Unimplemented errors handled gracefully

### Running Performance Tests

```bash
# Standard conformance
go test -v ./sdk/go/testing -run Conformance

# Advanced conformance
CONFORMANCE_LEVEL=advanced go test -v ./sdk/go/testing -run Conformance
```
