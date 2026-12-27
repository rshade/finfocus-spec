# Tasks: Billed Coverage on Actual Cost Answers

**Input**: Design documents from `specs/770-billed-coverage/`

**Tests**: Required (constitution V). Write each story's tests first and see them fail.

## Phase 1: Setup

- [X] T001 Record the `ValidateActualCostResponse` benchmark on unmodified code in `sdk/go/pluginsdk/`

## Phase 2: Foundational

- [X] T002 Add `BilledCoverage`, `GetActualCostResponse.billed_coverage` = 6, and `ActualCostData.billed_coverage` =
  5, with the plugin rules and host rules (FR-014) as comments, and point the `ActualCostResult.expires_at` comment at
  the host rule, in `proto/finfocus/v1/costsource.proto`
- [X] T003 Run `make generate` for `sdk/go/proto/`, `sdk/typescript/packages/client/src/generated/`, and
  `sdk/python/src/finfocus/v1/`, then run `buf breaking` against `origin/main` (FR-004)

## Phase 3: User Story 1 - Declare covered days (P1)

**Goal**: One answer with coverage is accepted or rejected by the plugin rules.

**Independent test**: Table tests on one response, with and without coverage.

- [X] T004 [US1] Write failing single-response tests for FR-005 ("required, UTC midnight, `start` before `end`,
  `settled_before` from `start` to `end` inclusive, retention greater than zero when set"), FR-006, FR-007, FR-008,
  and FR-010 in `sdk/go/testing/billed_coverage_test.go`
- [X] T005 [US1] Write failing tests for the option, sentinels, validator, and unchanged no-coverage results in
  `sdk/go/pluginsdk/billed_coverage_test.go`
- [X] T006 [US1] Implement the sentinels and `ValidateBilledCoverage` in `sdk/go/testing/billed_coverage.go`
- [X] T007 [US1] Call it from `ValidateActualCostResponse` in `sdk/go/testing/harness.go` (also for empty results) and
  `sdk/go/pluginsdk/helpers.go`; add `WithBilledCoverage` and aliases in `sdk/go/pluginsdk/billed_coverage.go`
- [X] T008 [P] [US1] Add shared cases to `sdk/python/tests/cases.json`, then mirror the rules in
  `sdk/python/src/finfocus/plugin/validation.py`
- [X] T009 [P] [US1] Write failing tests in `sdk/typescript/packages/client/test/billed-coverage.test.ts`, then
  implement `validateBilledCoverage` in `sdk/typescript/packages/client/src/utils/billed-coverage.ts` and export it
  from `src/index.ts`

## Phase 4: User Story 2 - Keep billed days (P1)

**Goal**: A host gets storable days and a replacement decision from a whole answer.

**Independent test**: Whole answers in, days out; all nine provenance pairs. The page rule is here because the host
helper validates the whole answer.

- [X] T010 [US2] Write failing page tests (valid split, missing day, differing coverage, coverage on some pages,
  incomplete set) and `KeepableBilledDays` tests in `sdk/go/testing/billed_coverage_test.go`, and tests for all pairs
  of `ShouldReplaceActualCost` plus an unknown value in `sdk/go/pluginsdk/billed_coverage_test.go`
- [X] T011 [US2] Implement `ValidateBilledCoveragePages` in `sdk/go/testing/billed_coverage.go`
- [X] T012 [US2] Implement `BilledDay` and `KeepableBilledDays` in `sdk/go/testing/billed_coverage.go`; expose them
  with the page rule and add `ShouldReplaceActualCost` in `sdk/go/pluginsdk/billed_coverage.go`
- [X] T013 [P] [US2] Test, then implement `validateBilledCoveragePages`, `keepableBilledDays`, and
  `shouldReplaceActualCost` in `sdk/typescript/packages/client/src/utils/billed-coverage.ts`

## Phase 5: User Story 3 - Pages and batches (P2)

**Goal**: Plugins can check paged answers, and batches carry coverage.

**Independent test**: Page an answer with the SDK paginator and validate each page and the set; compare a batch with a
single query.

- [X] T014 [US3] Write a failing test that pages an answer with `PaginateActualCosts` and validates every page alone
  and all pages together, in `sdk/go/pluginsdk/billed_coverage_test.go`
- [X] T015 [US3] Write a failing batch test in `sdk/go/pluginsdk/billed_coverage_test.go`, then copy coverage in
  `sdk/go/pluginsdk/batch.go`
- [X] T016 [P] [US3] Test, then implement `validate_actual_pages` in `sdk/python/src/finfocus/plugin/validation.py`
  (tests in `sdk/python/tests/test_plugin.py`)
- [X] T017 [P] [US3] Test in `sdk/python/tests/test_batch.py`, then copy coverage in
  `sdk/python/src/finfocus/plugin/fallback.py`

## Phase 6: User Story 4 - Conformance (P2)

**Goal**: The suite fails a false declaration and skips plugins without one.

**Independent test**: Run the check against compliant, omitting, erroring, and uncovered plugins.

- [X] T018 [US4] Write failing mock tests (daily billed results, coverage, pages, batch) in
  `sdk/go/testing/billed_coverage_conformance_test.go`
- [X] T019 [US4] Add `ActualCostBilledCoverage` to `sdk/go/testing/mock_plugin.go`, including its batch path
- [X] T020 [US4] Write failing conformance tests per research R8 in
  `sdk/go/testing/billed_coverage_conformance_test.go`; raise the count in `sdk/go/testing/sample_resource_test.go`
  from 5 to 6
- [X] T021 [US4] Implement the check in `sdk/go/testing/billed_coverage_conformance.go` and register it in
  `sdk/go/testing/rpc_correctness.go`

## Phase 7: Polish

- [X] T022 Add benchmarks and a zero-extra-allocation test in `sdk/go/pluginsdk/billed_coverage_test.go`; compare with
  T001
- [X] T023 [P] Document the field, both rule sets, pagination, and helpers in `PLUGIN_DEVELOPER_GUIDE.md`,
  `sdk/go/pluginsdk/README.md`, `sdk/go/testing/README.md`, `sdk/typescript/README.md`, and `sdk/python/README.md`
- [X] T024 [P] Add the pattern note and file globs to `.claude/rules/cost-responses.md`, and a short entry to
  `AGENTS.md`
- [X] T025 Compile every new README example, then run the `quickstart.md` commands and the Phase 4 gates of
  `/pick-issue`

## Dependencies

- Phase 2 blocks every story. US1 blocks US2; US2 blocks US3 and US4. Tasks run in numeric order.

## Parallel Opportunities

- T008 and T009 after T006; T013 with T011; T016 and T017 after T013; T023 and T024 after US4.

## Implementation Strategy

US1 is the smallest useful step: plugins can declare coverage, and false declarations are rejected. All four stories
ship in one PR, because the issue's acceptance criteria need all of them.

## Phase 8: Convergence

- [X] T026 Add a test in `sdk/go/pluginsdk/billed_coverage_test.go` that validating an answer without coverage allocates
  nothing per SC-004 (missing)
