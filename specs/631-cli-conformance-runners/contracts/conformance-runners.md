# Contract: Programmatic Conformance Runners (`sdk/go/testing`)

**Feature**: `631-cli-conformance-runners`
**Package**: `github.com/rshade/finfocus-spec/sdk/go/testing`

## Exported Functions

All functions below:

- Accept `ctx context.Context` (respecting deadlines and cancellation; `ctx == nil` is treated as
  `context.Background()`).
- Validate `conn != nil`; return `(nil, ErrNilConnection)` when `conn == nil`.
- Return `(nil, ctx.Err())` when `ctx` is already done. A context that ends mid-suite fails the remaining checks.
- Return `(nil, err)` only for these setup errors, an invalid `CostParseConformanceConfig`, and a temporary directory the
  runner cannot create.
- Record plugin contract violations as failed `TestResult` entries inside `(*ConformanceResult, nil)`.
- Never call `t.Fatal` / `t.Error` / `testing.T`.

```go
func RunAllocatorConformanceWithConnContext(ctx context.Context, conn grpc.ClientConnInterface) (*ConformanceResult, error)
func RunUsageSourceConformanceWithConnContext(ctx context.Context, conn grpc.ClientConnInterface) (*ConformanceResult, error)
func RunVulnerabilitySourceConformanceWithConnContext(ctx context.Context, conn grpc.ClientConnInterface) (*ConformanceResult, error)
func RunSupportLifecycleSourceConformanceWithConnContext(ctx context.Context, conn grpc.ClientConnInterface) (*ConformanceResult, error)
func RunLicenseEntitlementConformanceWithConnContext(ctx context.Context, conn grpc.ClientConnInterface) (*ConformanceResult, error)
func RunContractCommitmentConformanceWithConnContext(ctx context.Context, conn grpc.ClientConnInterface) (*ConformanceResult, error)
func RunInvoiceDatasetConformanceWithConnContext(ctx context.Context, conn grpc.ClientConnInterface) (*ConformanceResult, error)
func RunCostEventSourceConformanceWithConnContext(ctx context.Context, conn grpc.ClientConnInterface) (*ConformanceResult, error)
func RunPolicySourceConformanceWithConnContext(ctx context.Context, conn grpc.ClientConnInterface) (*ConformanceResult, error)
func RunScorerConformanceWithConnContext(ctx context.Context, conn grpc.ClientConnInterface) (*ConformanceResult, error)
func RunCostParseConformanceWithConnContext(ctx context.Context, conn grpc.ClientConnInterface, config CostParseConformanceConfig) (*ConformanceResult, error)
func RunCostParseBlackBoxConformanceWithConnContext(ctx context.Context, conn grpc.ClientConnInterface) (*ConformanceResult, error)
```

## Backward-Compatible `*testing.T` Wrappers

All 11 existing
`Run*ConformanceWithConn(t *testing.T, conn grpc.ClientConnInterface[, config CostParseConformanceConfig])` signatures
remain unchanged. Each wrapper:

1. Calls its `*WithConnContext(t.Context(), conn[, config])` counterpart.
2. Fails with `t.Fatal` if the runner returns an error, including `ErrNilConnection`.
3. Reports each check as a subtest named after `TestResult.Name`: `t.Error` on failure, `t.Skip` with the reason when
   `Details` starts with `skipped:`, and a pass otherwise.

## `TestResult` Field Addition

```go
type TestResult struct {
    Name     string       // Added: canonical check name (e.g., "RPCCorrectness_GetActualCostProvenance")
    Method   string
    Success  bool
    Error    error
    Duration time.Duration
    Details  string
    Category TestCategory
}
```

In `ConformanceSuite.runWithHarness`, `testResult.Name = test.Name` is assigned alongside
`testResult.Category = category`.

## Time Limits

Each `Parse` and `GetPluginInfo` call has its own ten-second limit. The `deterministic` check makes 100 calls per
fixture, so a limit on the whole check would fail a correct but slow parser. The usage suite shares one 60-second
limit across its checks, and `coverage_map_valid` gives `GetPluginInfo` ten seconds, as before this change.

## Fixture-Free `CostParseService` Black-Box Checks

Executed by `RunCostParseBlackBoxConformanceWithConnContext`:

| Check Name | Behavior | When Skipped |
|------------|----------|--------------|
| `metadata_valid` | When `CostSourceService.GetPluginInfo` is implemented, verifies `ParseParseLimits(info.GetMetadata())` succeeds and `PLUGIN_CAPABILITY_COST_PARSE` is present if `info.GetCapabilities()` is non-empty. | `GetPluginInfo` is unimplemented. |
| `format_rejected` | Sends a synthetic format not in advertised limits with a minimal input in an advertised mode (content mode when limits are absent) and requires `codes.FailedPrecondition` with `UnsupportedFormatReason`. | `GetPluginInfo` gives no limits, and the parser accepts the guessed format or rejects the guessed input mode first. |
| `input_mode_xor` | Sends a request with `Input: nil` and requires `codes.InvalidArgument`. | `GetPluginInfo` gives no limits, and the parser rejects the guessed format first. |
| `input_mode_conflict` | Sends both input members on the wire and requires `codes.InvalidArgument`, as `parse.proto` demands. The member that standard decoding keeps is the unadvertised mode when the parser has only one. Not part of the full suite, so existing `*testing.T` callers see no new check. | Same as `input_mode_xor`, or the parser rejects the kept member alone with `InvalidArgument`, so a conflict cannot be told apart. |
| `unsupported_input_mode` | When metadata advertises exactly one of `content` or `path`, sends the unadvertised mode (using a temporary directory removed on return for `path`) and requires `codes.FailedPrecondition` with `UnsupportedInputModeReason`. | Metadata unavailable or both input modes are advertised. |

## Conformance Level

`LevelAchieved` is `Standard` when no check fails and `Basic` otherwise. It does not certify the plugin, because an
optional suite does not run the core checks. Hosts judge these results by `Summary`.
