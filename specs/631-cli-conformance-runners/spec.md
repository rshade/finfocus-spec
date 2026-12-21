# Feature Specification: Programmatic Conformance Runners for CLI Hosts

**Feature Branch**: `631-cli-conformance-runners`

**Created**: 2026-12-20

**Status**: Draft

**Input**: User description: "Three concrete issues to make finfocus plugin conformance cover the full spec suite
cleanly: (1) Non-*testing.T runners for the 11 optional-service conformance suites (blocker), returning
(*ConformanceResult, error) with existing *testing.T wrappers delegating to them; (2) Preserve Test.Name on TestResult
in runWithHarness so callers do not have to synthesize names when multiple checks share the same Method; (3) Black-box
contract for CostParseService conformance (fixture-free contract subset and/or standard fixture format so a CLI runner
can run parser conformance against any binary without Go test code)."

## User Scenarios & Testing *(mandatory)*

### User Story 1 - Run Optional-Service Conformance Suites Without a Test Harness (Priority: P1)

A host CLI or standalone conformance tool connects to a running plugin binary and runs any of the 11 optional-service
conformance suites—Allocator, Usage Source, Vulnerability Source, Support Lifecycle Source, License Entitlement,
Contract Commitment, Invoice Dataset, Cost Event Source, Policy Source, Scorer, and Cost Parse—receiving structured
pass/fail/skip results and errors directly, without requiring a Go unit-test context (`*testing.T`).

**Why this priority**: This is a blocker for production CLI conformance tooling. Today, all 11 optional-service
connection runners require `*testing.T`, preventing non-test callers from executing them directly.

**Independent Test**: Invoke each of the 11 programmatic optional-service runners from a regular CLI program (outside
`go test`) against an active plugin connection and verify each returns a structured conformance result summarizing
every executed check, plus a clear error on invalid input (such as a nil connection or invalid config). Verify that
the existing `*testing.T` wrappers still behave identically by delegating to the programmatic runners.

**Acceptance Scenarios**:

1. **Given** an active client connection to a compliant plugin implementing an optional service, **When** a caller
   invokes that service's programmatic runner with a context and connection, **Then** it executes all applicable
   checks for that service and returns a structured result containing individual check outcomes (name, category,
   method, pass/fail/skip status, duration, details, error) and aggregate counts, with a nil error.
2. **Given** a caller passes a nil connection (or cancelled context), **When** it invokes any of the 11 programmatic
   runners, **Then** the runner returns an explicit error instead of panicking or calling test-failure hooks.
3. **Given** a plugin that fails one or more optional-service checks, **When** a caller invokes the programmatic
   runner, **Then** the runner returns a non-nil result recording each failing check with its error/details and
   increments the failed summary count (without aborting the process or returning a fatal runner error solely for
   check failures).
4. **Given** an existing test suite calling any of the 11 `*testing.T` wrappers, **When** the test runs against a
   passing or failing plugin, **Then** it produces the same pass/fail behavior and failure reporting as before by
   delegating to the new programmatic runner.

---

### User Story 2 - Identify Individual Conformance Checks by Their Canonical Name (Priority: P2)

A host CLI or reporting tool displaying conformance results receives the exact canonical check name (for example,
`RPCCorrectness_GetActualCostProvenance`) on every test result item, even when multiple checks invoke the same RPC
method (for example, `GetActualCost`).

**Why this priority**: Without the canonical name on each result, downstream hosts like `finfocus-core` must
synthesize brittle index-based names (such as `spec/rpc_correctness/GetActualCost#2`) that break when checks are
added, reordered, or skipped.

**Independent Test**: Run the core conformance suite against a plugin and inspect every returned `TestResult` entry;
confirm each entry carries a non-empty canonical name matching its registered check name, and that checks sharing the
same `Method` have distinct `Name` values.

**Acceptance Scenarios**:

1. **Given** a conformance suite with multiple registered checks targeting the same RPC method, **When** the suite
   runs against a plugin, **Then** each resulting `TestResult` carries the exact `Name` of its registered check
   alongside its `Category` and `Method`.
2. **Given** any single-check or multi-check category executed through the conformance suite, **When** results are
   collected, **Then** callers can uniquely identify each check using its returned `Name` without synthesizing
   positional suffixes.

---

### User Story 3 - Run Parser Conformance Against Any Binary Without Go Test Code (Priority: P3)

A host CLI or plugin author runs `CostParseService` conformance against an arbitrary compiled plugin binary without
writing Go test code or hardcoding vendor-specific parser fixtures inside the CLI runner.

**Why this priority**: Unlike the other 10 optional services, parser conformance currently requires a caller-supplied
configuration with valid vendor fixtures and limits. Without a black-box contract, a generic CLI cannot run parser
conformance out of the box.

**Independent Test**: Run the CLI parser conformance runner against a compiled plugin binary exposing
`CostParseService` with no Go test harness; verify the runner executes the agreed black-box contract and reports
structured pass/fail/skip outcomes.

**Acceptance Scenarios**:

1. **Given** a compiled plugin binary exposing `CostParseService` and `GetPluginInfo`, **When** a CLI runner invokes
   black-box parser conformance without Go test code, **Then** the runner validates metadata consistency and protocol
   error handling (such as unsupported format rejection and missing/conflicting input-mode rejection) and returns a
   structured result.
2. **Given** a parser plugin that violates metadata or input-validation rules (for example, accepting an unadvertised
   format or missing input mode), **When** the black-box runner executes, **Then** the corresponding check is reported
   as failed with actionable details.
3. **Given** a caller who also wants full fixture-driven coverage (path traversal, uniqueness, unknown-vs-absent
   semantics, descriptor validity, determinism), **When** the caller runs parser conformance with valid fixtures and
   limits, **Then** the full suite runs programmatically and returns a structured result covering all checks.

---

### Edge Cases

- What happens when a nil connection is passed to any of the 11 programmatic runners? It must return
  `ErrNilConnection` (matching `RunConformanceWithConn`) without panicking.
- What happens when a caller passes a context with a deadline or cancels it mid-suite? Remaining RPC calls respect the
  context cancellation and fail/stop cleanly rather than hanging.
- What happens when a plugin skips optional checks (for example, both input modes are advertised or no content-mode
  fixture is supplied)? Skipped checks must be counted in `Skipped` rather than failing or disappearing silently.
- What happens when an optional-service check triggers an RPC error vs. a runner configuration error (like an invalid
  `CostParseConformanceConfig` or nil connection)? Configuration/input errors return `(nil, err)`; plugin contract
  violations are captured inside `(*ConformanceResult, nil)` as failed check results.
- What happens when multiple conformance checks target the same RPC method or run in different categories? Each
  `TestResult` preserves its registered `Test.Name` verbatim without truncation or suffixing.
- What happens when a caller runs black-box `CostParseService` conformance against a binary that does not implement
  `GetPluginInfo`? The metadata cross-check either skips clearly or reports the missing metadata consistently with
  existing `connPluginInfo` behavior.

## Requirements *(mandatory)*

### Functional Requirements

- **FR-001**: The conformance package MUST expose programmatic (non-`*testing.T`) runner functions accepting
  `(ctx context.Context, conn grpc.ClientConnInterface)` (plus configuration where required) and returning
  `(*ConformanceResult, error)` for all 11 optional services:
  - Allocator
  - Usage Source
  - Vulnerability Source
  - Support Lifecycle Source
  - License Entitlement
  - Contract Commitment
  - Invoice Dataset
  - Cost Event Source
  - Policy Source
  - Scorer
  - Cost Parse
- **FR-002**: All 11 programmatic runners MUST validate that `conn` is non-nil and return `ErrNilConnection` when it
  is nil, matching the behavior of `RunConformanceWithConn`.
- **FR-003**: All 11 programmatic runners MUST honor the caller-supplied `ctx` for RPC deadlines and cancellation.
- **FR-004**: Each programmatic runner MUST distinguish runner/setup errors (returned as non-nil `error` with nil
  result) from plugin conformance failures (recorded as failed `TestResult` entries in the returned
  `*ConformanceResult` with nil error).
- **FR-005**: The existing 11 `*testing.T` `Run*ConformanceWithConn` wrappers MUST delegate to the corresponding
  programmatic runners so both entry points stay behaviorally identical with a single source of truth.
- **FR-006**: `TestResult` MUST include a `Name string` field, and `runWithHarness` MUST populate
  `testResult.Name = test.Name` for every executed check alongside `testResult.Category`.
- **FR-007**: Returned `TestResult` entries from the programmatic optional-service runners MUST populate `Name`,
  `Category`, `Success`, `Duration`, `Details`, and `Error` (and `Method` where applicable), and aggregate counts MUST
  match the individual results (`Total = Passed + Failed + Skipped`).
- **FR-008**: Black-box `CostParseService` conformance MUST support zero-config execution by a CLI runner against any
  compiled plugin binary via a fixture-free contract subset covering: metadata cross-check (when `GetPluginInfo` is
  implemented), unsupported format rejection, input-mode XOR rejection, and unsupported input-mode rejection. Full
  fixture-driven checks (path traversal, source ID uniqueness, unknown-vs-absent semantics, descriptor validity,
  determinism) remain available when callers pass `CostParseConformanceConfig` programmatically.
- **FR-009**: All existing `*testing.T` callers of `RunConformance`, `RunConformanceWithConn`, and the 11
  `Run*ConformanceWithConn` functions MUST remain backward-compatible.

### Key Entities

- **ConformanceResult**: Structured report returned by programmatic conformance runners containing aggregate summary
  counts (`Total`, `Passed`, `Failed`, `Skipped`), category-grouped results, and level/status metadata.
- **CategoryResult**: Grouping of `TestResult` entries for a single category or optional-service suite, with `Passed`,
  `Failed`, and `Skipped` counters.
- **TestResult**: Outcome of a single conformance check, now carrying canonical check `Name` in addition to
  `Category`, `Method`, `Success`, `Error`, `Duration`, and `Details`.
- **CostParseConformanceConfig**: Caller-supplied parser conformance configuration holding advertised limits and
  optional/required valid request fixtures.

## Success Criteria *(mandatory)*

### Measurable Outcomes

- **SC-001**: 100% (11 of 11) of the optional-service conformance suites can be executed from a standalone CLI program
  without importing or referencing `testing.T`.
- **SC-002**: 100% of existing `*testing.T` wrapper functions delegate to their programmatic counterparts with zero
  duplicated check logic and zero regressions in existing tests.
- **SC-003**: 100% of checks executed by `runWithHarness` emit a non-empty `TestResult.Name` matching their registered
  `Test.Name`, enabling downstream hosts to eliminate positional `#N` name synthesis.
- **SC-004**: A generic CLI conformance runner can execute black-box `CostParseService` conformance against a compiled
  plugin binary in a single invocation without writing Go test code.

## Assumptions

- Existing optional-service check logic in `sdk/go/testing/*_conformance.go` defines the canonical behavior for each
  suite; this feature exposes programmatic entry points without changing the underlying protocol rules.
- Programmatic runner naming should follow existing conventions in `sdk/go/testing` (e.g., matching
  `RunConformanceWithConn` patterns), finalized during planning.
- Adding `Name string` to `TestResult` is an additive, backward-compatible change for existing Go callers.
- No protobuf wire-format changes are required for these three items.
- Standardized external fixture file formats (JSON/YAML schema + loader) for non-Go plugin authors are deferred to a
  follow-up spec so this feature stays minimal and unblocks zero-config CLI runs immediately.
