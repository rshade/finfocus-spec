# Data Model: Programmatic Conformance Runners for CLI Hosts

**Feature**: `631-cli-conformance-runners`
**Date**: 2026-12-20

No protobuf messages or JSON schemas are added or changed. The changes are strictly additive Go SDK types and helper
structures in `sdk/go/testing`.

## Existing Entities Updated

### `TestResult` (`sdk/go/testing/harness.go`)

Represents the outcome of a single conformance check.

| Field | Type | Change | Notes |
|-------|------|--------|-------|
| `Name` | `string` | **Added** | Canonical registered check name (e.g., `RPCCorrectness_GetActualCostProvenance` or optional-suite scenario name such as `single_resource`, `format_rejected`). |
| `Method` | `string` | Unchanged | RPC method name or service identifier for the check. |
| `Success` | `bool` | Unchanged | `true` when the check passed (or was skipped; see `Details` / `Skipped` counter). |
| `Error` | `error` | Unchanged | Failure reason when `Success == false`; `nil` otherwise. |
| `Duration` | `time.Duration` | Unchanged | Elapsed wall-clock time for the check. |
| `Details` | `string` | Unchanged | Optional human-readable detail (e.g., skip reason). |
| `Category` | `TestCategory` | Unchanged | Category identifier (e.g., `rpc_correctness`, or optional-service category slug). |

**Validation / Invariants**:

- In `runWithHarness`, `testResult.Name = test.Name` MUST be set unconditionally for every executed check.
- When checks are skipped inside optional-service suites, they are recorded in `CategoryResult.Skipped` (and
  `ResultSummary.Skipped`) rather than `Failed`, with `Details` prefixed by `"skipped: "` (e.g.,
  `"skipped: GetPluginInfo not implemented"`) so `TestResult` consumers and `*testing.T` wrappers can reliably
  distinguish skipped checks from passed checks.

### `CategoryResult` & `ConformanceResult` (`sdk/go/testing/conformance.go`)

Unchanged struct definitions. Returned by all 11+1 programmatic runners:

- `Results map[TestCategory]*CategoryResult` contains a single entry keyed by the optional service's `TestCategory`
  (e.g., `TestCategory("allocator")`, `TestCategory("cost_parse")`).
- `Summary.Total == Summary.Passed + Summary.Failed + Summary.Skipped`.
- `CategoryResult.Passed + CategoryResult.Failed + CategoryResult.Skipped == Summary.Total`.
- `LevelAchieved`: `ConformanceLevelStandard` when `Summary.Failed == 0`, otherwise `ConformanceLevelBasic`
  (informational; callers should inspect `Summary.Failed` and `Results`).

## Internal Helpers

### `optionalScenario` (unexported)

Unifies execution across the 11 optional-service conformance files (reusing `sourceScenario` where already used):

- `name string` — canonical check name (`TestResult.Name`).
- `method string` — RPC method name (`TestResult.Method`).
- `run func(ctx context.Context) error` — check implementation returning `nil` on pass, `errScenarioSkipped` (wrapped
  with reason) on skip, or any other error on failure.

### Optional-Service Category Identifiers & RPC Methods

| Service | `TestCategory` value | Default `TestResult.Method` |
|---------|----------------------|-----------------------------|
| Allocator | `TestCategory("allocator")` | `"Allocate"` |
| Usage Source | `TestCategory("usage_source")` | `"GetStats"` |
| Vulnerability Source | `TestCategory("vulnerability_source")` | `"GetVulnerabilities"` |
| Support Lifecycle Source | `TestCategory("support_lifecycle_source")` | `"GetSupportLifecycles"` |
| License Entitlement | `TestCategory("license_entitlement")` | `"GetLicenseEntitlements"` |
| Contract Commitment | `TestCategory("contract_commitment")` | `"GetContractCommitments"` |
| Invoice Dataset | `TestCategory("invoice_dataset")` | `"GetBillingPeriods"` / `"GetInvoiceDetails"` |
| Cost Event Source | `TestCategory("cost_event_source")` | `"ListCostEvents"` |
| Policy Source | `TestCategory("policy_source")` | `"EvaluatePolicies"` |
| Scorer | `TestCategory("scorer")` | `"ScoreRecommendations"` |
| Cost Parse | `TestCategory("cost_parse")` | `"Parse"` |

`metadata_valid` and `coverage_map_valid` read only plugin metadata, so their `Method` is `"GetPluginInfo"`.
