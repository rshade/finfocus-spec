# Tasks: Programmatic Conformance Runners for CLI Hosts

**Input**: Design documents from `/specs/631-cli-conformance-runners/`

**Prerequisites**: `plan.md`, `spec.md`, `research.md`, `data-model.md`, `contracts/conformance-runners.md`,
`quickstart.md`

**Tests**: Included per Constitution Principle V (Test-First Protocol) and `quickstart.md`.

**Organization**: Tasks are grouped by user story so each story can be implemented and validated independently.

## Format: `[ID] [P?] [Story] Description`

- **[P]**: Can run in parallel (different files, no dependencies)
- **[Story]**: User story label (`US1`, `US2`, `US3`) for user story phases only
- Exact repository-relative file paths included in every task

---

## Phase 1: Foundational (Shared Infrastructure)

**Purpose**: Shared `TestResult.Name` field and optional-service scenario execution helpers used across user stories.

- [X] T001 Create shared optional-service scenario runner helper (`errScenarioSkipped`,
  `skippedDetailPrefix = "skipped: "`, `optionalScenario`, `normalizeContext` treating `nil` `ctx` as
  `context.Background()`, `runOptionalScenarios`, `runOptionalResultSubtests`, `servedCoverageScenario`) with Apache
  2.0 header and godoc in `sdk/go/testing/optional_conformance.go`
- [X] T002 Add `Name string` field with godoc comment to `TestResult` in `sdk/go/testing/harness.go`

**Checkpoint**: Shared helper and `TestResult.Name` field exist; all user stories can proceed.

---

## Phase 2: User Story 2 - Preserve Canonical Check Names on `TestResult` (Priority: P2)

**Goal**: Ensure `ConformanceSuite.runWithHarness` populates `TestResult.Name = test.Name` alongside `Category` so
downstream callers never synthesize positional `#N` names.

**Independent Test**: Run `ConformanceSuite` via `RunConformanceWithConn` against a mock plugin and confirm every
returned `TestResult` has non-empty `Name` matching its registered `Test.Name`, and checks sharing `Method` (e.g.,
`GetActualCost`) have distinct `Name` values.

- [X] T003 [US2] Write failing test verifying `TestResult.Name` is populated and distinct for checks sharing `Method`
  in `sdk/go/testing/optional_conformance_test.go`
- [X] T004 [US2] Assign `testResult.Name = test.Name` right next to `testResult.Category = category` in
  `runWithHarness` in `sdk/go/testing/conformance.go`

**Checkpoint**: US2 is independently testable and green.

---

## Phase 3: User Story 1 - Non-`*testing.T` Runners for All 11 Optional Services (Priority: P1) 🎯 MVP

**Goal**: Expose `Run<Service>ConformanceWithConnContext(ctx, conn[, config]) (*ConformanceResult, error)`
for all 11 optional services, returning `ErrNilConnection` on nil `conn`, honoring `ctx` deadlines/cancellation,
recording failures/skips in `*ConformanceResult`, and delegating all 11 existing `*testing.T`
`Run*ConformanceWithConn` wrappers to them.

**Independent Test**: From a test in a separate `_test` package (using zero `*testing.T` inside the runner calls),
invoke all 11 `*WithConnContext` runners with nil `conn` (expect `ErrNilConnection`), cancelled `ctx`, passing mock
servers, and failing mock servers; confirm existing `*testing.T` wrappers pass via delegation.

### Tests for User Story 1

- [X] T005 [US1] Add unit tests covering nil-connection (`ErrNilConnection`), `nil` context normalization, context
  cancellation, passing summary counts (`Total == Passed + Failed + Skipped`), skipped-result `Details` prefix
  (`"skipped: "`), and failing check recording across all 11 `*WithConnContext` runners in
  `sdk/go/testing/optional_conformance_test.go`

### Implementation for User Story 1 (Parallelizable across distinct files)

- [X] T006 [P] [US1] Add `RunAllocatorConformanceWithConnContext(ctx, conn) (*ConformanceResult, error)`
  (`TestCategory("allocator")`, method `"Allocate"`) and delegate `RunAllocatorConformanceWithConn` in
  `sdk/go/testing/allocator_conformance.go`
- [X] T007 [P] [US1] Add `RunUsageSourceConformanceWithConnContext(ctx, conn) (*ConformanceResult, error)`
  (`TestCategory("usage_source")`, method `"GetStats"`) and delegate `RunUsageSourceConformanceWithConn` in
  `sdk/go/testing/usage_source_conformance.go`
- [X] T008 [P] [US1] Add `RunVulnerabilitySourceConformanceWithConnContext(ctx, conn) (*ConformanceResult, error)`
  (`TestCategory("vulnerability_source")`, method `"GetVulnerabilities"`) and delegate
  `RunVulnerabilitySourceConformanceWithConn` in `sdk/go/testing/vulnerability_conformance.go`
- [X] T009 [P] [US1] Add `RunSupportLifecycleSourceConformanceWithConnContext(ctx, conn) (*ConformanceResult, error)`
  (`TestCategory("support_lifecycle_source")`, method `"GetSupportLifecycles"`) and delegate
  `RunSupportLifecycleSourceConformanceWithConn` in `sdk/go/testing/support_lifecycle_source_conformance.go`
- [X] T010 [P] [US1] Add `RunLicenseEntitlementConformanceWithConnContext(ctx, conn) (*ConformanceResult, error)`
  (`TestCategory("license_entitlement")`, method `"GetLicenseEntitlements"`) and delegate
  `RunLicenseEntitlementConformanceWithConn` in `sdk/go/testing/license_conformance.go`
- [X] T011 [P] [US1] Add `RunContractCommitmentConformanceWithConnContext(ctx, conn) (*ConformanceResult, error)`
  (`TestCategory("contract_commitment")`, method `"GetContractCommitments"`) and delegate
  `RunContractCommitmentConformanceWithConn` in `sdk/go/testing/contract_commitment_conformance.go`
- [X] T012 [P] [US1] Add `RunInvoiceDatasetConformanceWithConnContext(ctx, conn) (*ConformanceResult, error)`
  (`TestCategory("invoice_dataset")`, methods `"GetBillingPeriods"` / `"GetInvoiceDetails"`) and delegate
  `RunInvoiceDatasetConformanceWithConn` in `sdk/go/testing/invoice_dataset_conformance.go`
- [X] T013 [P] [US1] Add `RunCostEventSourceConformanceWithConnContext(ctx, conn) (*ConformanceResult, error)`
  (`TestCategory("cost_event_source")`, method `"ListCostEvents"`) and delegate
  `RunCostEventSourceConformanceWithConn` in `sdk/go/testing/cost_event_conformance.go`
- [X] T014 [P] [US1] Add `RunPolicySourceConformanceWithConnContext(ctx, conn) (*ConformanceResult, error)`
  (`TestCategory("policy_source")`, method `"EvaluatePolicies"`) and delegate `RunPolicySourceConformanceWithConn` in
  `sdk/go/testing/policy_source_conformance.go`
- [X] T015 [P] [US1] Add `RunScorerConformanceWithConnContext(ctx, conn) (*ConformanceResult, error)`
  (`TestCategory("scorer")`, method `"ScoreRecommendations"`) and delegate `RunScorerConformanceWithConn` in
  `sdk/go/testing/scorer_conformance.go`
- [X] T016 [P] [US1] Add `RunCostParseConformanceWithConnContext(ctx, conn, config) (*ConformanceResult, error)`
  (`TestCategory("cost_parse")`, method `"Parse"`) returning `(nil, err)` on invalid `config` or nil `conn`, using
  `os.MkdirTemp` with cleanup instead of `t.TempDir()`, and delegate `RunCostParseConformanceWithConn` in
  `sdk/go/testing/parse_conformance.go`

**Checkpoint**: All 11 optional-service conformance suites run programmatically without `*testing.T`, and all 11
existing `*testing.T` wrappers delegate cleanly.

---

## Phase 4: User Story 3 - Fixture-Free Black-Box `CostParseService` Conformance (Priority: P3)

**Goal**: Expose `RunCostParseBlackBoxConformanceWithConnContext(ctx, conn) (*ConformanceResult, error)` implementing
the Option A fixture-free contract subset (`metadata_valid`, `format_rejected`, `input_mode_xor`,
`unsupported_input_mode`) so a CLI runner can validate any `CostParseService` binary with zero config.

**Independent Test**: Run `RunCostParseBlackBoxConformanceWithConnContext` against mock `CostParseService` servers
(with and without `GetPluginInfo`, single-mode and dual-mode metadata, and intentionally failing format/XOR handlers)
and verify each of the 4 checks passes, fails, or skips as specified.

- [X] T017 [US3] Add tests for `RunCostParseBlackBoxConformanceWithConnContext` covering nil `conn`, `metadata_valid`
  (valid, missing capability, unimplemented `GetPluginInfo` skip), `format_rejected`, `input_mode_xor`, and
  `unsupported_input_mode` (single-mode pass/fail, dual-mode skip) in `sdk/go/testing/optional_conformance_test.go`
- [X] T018 [US3] Implement `RunCostParseBlackBoxConformanceWithConnContext` and reuse shared `checkParseCode` /
  `parseMetadataCheck` helpers in `sdk/go/testing/parse_conformance.go` (depends on T016)

**Checkpoint**: Zero-config CLI parser conformance works against any `CostParseService` binary without fixtures or Go
test code.

---

## Phase 5: Polish & Cross-Cutting Verification

**Purpose**: Documentation, linting, and full test validation.

- [X] T019 [P] Document the 12 new `*WithConnContext` runners (including
  `RunCostParseBlackBoxConformanceWithConnContext`) and `TestResult.Name` in `sdk/go/testing/README.md`
- [X] T020 Run `go test ./sdk/go/testing/...` and `golangci-lint run ./sdk/go/testing/...` (verifying godoc comments
  on all 12 new exported functions and `TestResult.Name`) and fix any reported issues
- [X] T021 Run `make test` to confirm zero regressions across the repository

---

## Dependencies & Execution Order

- **Phase 1 (Foundational)**: T001, T002 — no dependencies, can run in parallel.
- **Phase 2 (US2)**: T003 → T004 (depends on T002).
- **Phase 3 (US1)**: T005 → T006–T016 in parallel (all depend on T001, T002).
- **Phase 4 (US3)**: T017 → T018 (depends on T016 in `parse_conformance.go`).
- **Phase 5 (Polish)**: T019–T021 after implementation phases complete.

## Parallel Opportunities

- T001 and T002 edit different files and can run in parallel.
- T006 through T016 each edit a distinct `*_conformance.go` file and can all run in parallel!
- T019 (README) can run in parallel with T018 (or right after).

## Implementation Strategy

### MVP Scope

- **Phase 1 + Phase 2 + Phase 3 (US1 + US2)** unblock `finfocus-core`'s CLI conformance runner immediately with zero
  breaking changes.
- **Phase 4 (US3)** adds the zero-config fixture-free `CostParseService` black-box runner in the same tight PR.
