# Research: Programmatic Conformance Runners for CLI Hosts

**Feature**: `631-cli-conformance-runners`
**Date**: 2026-12-20

## Decisions

### 1. Naming & Signature Convention for the 11 Programmatic Optional-Service Runners

- **Decision**: Name each runner `Run<Service>ConformanceWithConnContext`. It takes `(ctx, conn)` and returns
  `(*ConformanceResult, error)`. `RunCostParseConformanceWithConnContext` also takes a `CostParseConformanceConfig`, and
  `RunCostParseBlackBoxConformanceWithConnContext` is the version that needs no fixtures. The
  [contract](./contracts/conformance-runners.md) lists all 12 signatures.
- **Rationale**:
  - Follows Go stdlib convention (`*Context` suffix when adding a `context.Context` parameter to an existing function
    without breaking backward compatibility).
  - Existing `Run<Service>ConformanceWithConn(t *testing.T, conn ...)` wrappers remain untouched in signature and
    delegate directly to `Run<Service>ConformanceWithConnContext(t.Context(), conn, ...)`.
  - Returning `(*ConformanceResult, error)` directly matches `RunConformanceWithConn`.
- **Alternatives considered**:
  - Changing the signature of `Run*ConformanceWithConn` in place: rejected (breaking API change, violates FR-009).
  - Introducing a single `RunOptionalConformance(ctx, conn, service)` switch function only: rejected (callers asked
    for programmatic equivalents for all 11 runners; per-service functions are directly discoverable and type-safe for
    `CostParseConformanceConfig`).

### 2. Shared Scenario-Execution Helper Returning `*ConformanceResult`

- **Decision**: Introduce an unexported helper
  `runOptionalScenarios(ctx context.Context, category TestCategory, method string, scenarios []sourceScenario) *ConformanceResult`
  (plus a small `optionalResult` / `runOptionalResultSubtests(t *testing.T, res *ConformanceResult)` helper for the
  `*testing.T` wrappers).
- **Rationale**:
  - Inspection of `sdk/go/testing/*_conformance.go` shows that nearly every optional suite (`policy_source`,
    `cost_event`, `license`, `vulnerability`, `support_lifecycle_source`, `allocator`, `contract_commitment`,
    `scorer`, `invoice_dataset`, `usage_source`) already expresses checks as
    `(name string, run func(ctx context.Context) error)` pairs.
  - Centralizing execution in one helper guarantees uniform `TestResult` fields (`Name`, `Category`, `Method`,
    `Success`, `Duration`, `Error`, `Details`), uniform `CategoryResult` / `ResultSummary` accounting
    (`Total = Passed + Failed + Skipped`), and zero duplicated timeout/error handling.
  - Using `errors.Is(err, errScenarioSkipped)` (or a `skip` field / sentinel) lets runners distinguish skipped checks
    (e.g., optional `path_traversal_rejected`, `unsupported_input_mode`, or missing `GetPluginInfo` coverage map) from
    failures.
- **Alternatives considered**:
  - Copy-pasting result aggregation into each of the 11 files: rejected (unnecessary boilerplate, risk of drift).

### 3. `TestResult.Name` Field in `runWithHarness`

- **Decision**: Add `Name string` field to `plugintesting.TestResult` in `sdk/go/testing/harness.go`, and set
  `testResult.Name = test.Name` in `runWithHarness` (`sdk/go/testing/conformance.go`) right next to
  `testResult.Category = category`.
- **Rationale**:
  - Minimal, additive, backward-compatible change.
  - Fixes `finfocus-core` having to synthesize names like `spec/rpc_correctness/GetActualCost#2`.
- **Alternatives considered**:
  - Overloading `Method` with the check name: rejected (breaks callers that display or group by RPC method).

### 4. Fixture-Free Black-Box `CostParseService` Contract (Option A)

- **Decision**: Implement `RunCostParseBlackBoxConformanceWithConnContext(ctx, conn) (*ConformanceResult, error)`,
  executing only checks that require no vendor-specific payload fixture:
  1. `metadata_valid` — when `CostSourceService.GetPluginInfo` is implemented, parses
     `ParseParseLimits(info.GetMetadata())` and checks `PLUGIN_CAPABILITY_COST_PARSE` is present when
     `info.GetCapabilities()` is non-empty. If `GetPluginInfo` is not implemented, skips cleanly.
  2. `format_rejected` — sends a synthetic unsupported format string (guaranteed not in advertised formats, or
     `"unsupported_0"` when no metadata is advertised) with a minimal valid input mode and expects
     `FailedPrecondition` with `UnsupportedFormatReason`.
  3. `input_mode_xor` — sends a request with `Input: nil` (and an advertised format if known, or a synthetic format)
     and expects `InvalidArgument`.
  4. `unsupported_input_mode` — when metadata advertises exactly one of `content` / `path`, sends a probe request with
     the unadvertised mode and expects `FailedPrecondition` with `UnsupportedInputModeReason`. Skips when both modes
     are advertised or metadata is unavailable.
  - Also refactor `RunCostParseConformanceWithConn` to delegate to `RunCostParseConformanceWithConnContext` when a
    caller supplies `CostParseConformanceConfig`.
- **Rationale**:
  - Directly satisfies Option A from the clarified spec: unblocks zero-config CLI runs against any `CostParseService`
    binary without introducing a premature JSON/YAML fixture schema.
  - Reuses existing `readPluginInfo`, `ParseParseLimits`, `checkParseCode`, and `parseScenarioTimeout` helpers.
  - For `unsupported_input_mode`, use `os.MkdirTemp("", "finfocus-parse-probe-*")` with `defer os.RemoveAll(dir)`
    instead of `t.TempDir()` so it works outside `*testing.T`.
- **Alternatives considered**:
  - Defining a JSON/YAML fixture schema + loader now: deferred to a follow-up spec per user decision.

### 5. `sdk/go/pluginsdk` Re-exports

- **Decision**: Check whether `sdk/go/pluginsdk/conformance.go` should stay minimal. Currently it only re-exports
  `RunConformanceWithConn` (not any of the 11 optional-service runners). Leave `pluginsdk` unchanged in this feature
  to keep the diff tight; callers already import `sdk/go/testing` for optional-service conformance runners.
- **Rationale**: Minimal surface area; avoids duplicating 12 more thin wrappers in `pluginsdk` without a concrete
  request.
