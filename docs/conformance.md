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

## Black-Box TCP and Binary Conformance

To certify a compiled plugin binary in any language (Go, TypeScript, Python, Rust, etc.) or test an already-running
gRPC TCP endpoint without importing Go server structs, `sdk/go/testing` (and re-exports in `sdk/go/pluginsdk`)
provides black-box runners built around `grpc.ClientConnInterface`:

| Entry Point | Purpose |
| ----------- | ------- |
| `RunBinaryConformance` / `RunBinaryConformanceContext` | Launch a binary via `PORT=<n>`, run conformance, send `SIGTERM` |
| `RunConformanceOnAddress` / `RunConformanceOnAddressContext` | Dial a running `host:port` over TCP gRPC and run conformance |
| `RunConformanceWithConn` / `ConformanceSuite.RunConn` | Run core conformance against any existing `grpc.ClientConnInterface` |
| `NewBinaryHarness` | Manage binary lifecycle (`Start`, `Conn`, `Client`, `Port`, `Address`, `Stderr`, `Stop`) |
| `DialTCP` / `ParsePortAnnouncement` | Open a ready TCP gRPC `ClientConn` or parse the `PORT=<n>` handshake line |

### Certifying a Compiled Binary

```go
result, err := plugintesting.RunBinaryConformance(
    plugintesting.BinaryConfig{
        BinaryPath:      "./my-plugin",
        Args:            []string{"--port=0"},
        Env:             []string{"FINFOCUS_LOG_LEVEL=warn"},
        StartupTimeout:  plugintesting.DefaultBinaryStartupTimeout,
        ShutdownTimeout: plugintesting.DefaultBinaryShutdownTimeout,
    },
    plugintesting.ConformanceLevelStandard,
    plugintesting.WithExpectedName("my-plugin"),
)
```

`BinaryHarness` implements [the startup protocol](PLUGIN_STARTUP_PROTOCOL.md):

1. Spawns the binary and reads the first line from stdout (`PORT=<n>`), rejecting missing or out-of-range ports,
   and a first line over 64 bytes, with `ErrInvalidPortAnnouncement`.
2. Continuously drains stdout and captures up to 64 KiB of stderr so long conformance runs never block on full pipes.
3. Connects to `127.0.0.1:<n>` over gRPC TCP and waits for `connectivity.Ready`, failing immediately with
   `ErrBinaryExited` if the child exits prematurely or `ErrStartupTimeout` on timeout.
4. On `Stop()`, closes the client connection before sending `SIGTERM` so `GracefulStop()` is unblocked, waits up to
   `ShutdownTimeout`, and escalates to `SIGKILL` (`ErrShutdownTimeout`) if needed. Non-zero exit returns
   `ErrUncleanShutdown`, and so does a plugin that the `SIGTERM` itself ended because it installs no handler.
   A `Stop()` while `Start` is still waiting cancels the start and stops the plugin; that `Start`, and any
   later one, returns `ErrHarnessStopped`.
5. On Unix, starts the plugin in its own process group and signals the whole group, so a plugin started by a
   launcher (a shell script that does not `exec`, `npx`) is stopped too, and processes that outlive the plugin
   are killed at `ShutdownTimeout`. Because the plugin leaves the terminal's foreground group, Ctrl-C does not
   reach it; on Linux the kernel kills it if the test process dies first. On Windows only the launched process
   is stopped, and it is killed rather than signaled, so a Windows run does not check graceful shutdown.

### Certifying an External or Multi-Language Plugin

Any plugin binary outside Go can run the exact same suite as long as it binds loopback TCP, flushes `PORT=<n>\n`
on stdout before serving, logs to stderr, and handles `SIGTERM` gracefully with exit code `0`.

For plugins already managed externally (for example, Docker containers or language-specific test fixtures), use
`RunConformanceOnAddress(addr, level, opts...)` or `BinaryHarness.Conn()` with optional service `*WithConn` runners:

- `RunAllocatorConformanceWithConn`
- `RunContractCommitmentConformanceWithConn`
- `RunCostEventSourceConformanceWithConn`
- `RunCostParseConformanceWithConn`
- `RunInvoiceDatasetConformanceWithConn`
- `RunLicenseEntitlementConformanceWithConn`
- `RunPolicySourceConformanceWithConn`
- `RunScorerConformanceWithConn`
- `RunSupportLifecycleSourceConformanceWithConn`
- `RunUsageSourceConformanceWithConn`
- `RunVulnerabilitySourceConformanceWithConn`

These take a `*testing.T`. A program outside `go test`, such as a host CLI, calls the same name with a `Context`
suffix (`RunAllocatorConformanceWithConnContext(ctx, conn)`) and gets a `*ConformanceResult` back. Judge
it by the counts in `Summary`, because `LevelAchieved` certifies a plugin only when the core suite ran.

To check a parser without fixtures, call `RunCostParseBlackBoxConformanceWithConnContext(ctx, conn)`.

### Spec-Version Check Against Compiled Binaries

Pass `WithManifestSpecVersion` alongside `WithExpectedName` to verify both binary identity and
`specification.spec_version` end-to-end. Read the version from the plugin's own manifest, so that the
check compares the two values the plugin ships:

```go
manifest, err := pluginsdk.LoadManifest("plugin.json")
if err != nil {
    t.Fatal(err)
}

result, err := pluginsdk.RunBinaryConformance(
    pluginsdk.BinaryConfig{BinaryPath: "./my-plugin"},
    pluginsdk.ConformanceLevelStandard,
    pluginsdk.WithExpectedName("my-plugin"),
    pluginsdk.WithManifestSpecVersion(manifest.GetSpecification().GetSpecVersion()),
)
```
