# Tasks: Split Charges on Actual Cost Results

**Input**: Design documents from `specs/771-split-charge/`

**Prerequisites**: [plan.md](plan.md), [spec.md](spec.md), [research.md](research.md), [data-model.md](data-model.md),
[contracts/split-charge.md](contracts/split-charge.md), [quickstart.md](quickstart.md)

**Tests**: Required (constitution V). Write each story's tests first and see them fail. A test marked "guard" protects
behavior that already holds, so it passes at once.

**Hard limit (FR-019)**: no task may add a rule to `ValidateActualCostResponse`, `ValidateBilledCoverage`, or
`ValidateBilledCoveragePages`, or to their TypeScript and Python mirrors.

**Every new source file** has the Apache 2.0 header, and every new proto field has its own comment (constitution VII,
XI).

**Format**: `[ID] [P?] [Story?] Description`. `[P]` tasks touch different files and depend on no unfinished task.

## Phase 1: Setup

- [X] T001 Record the `ValidateActualCostResponse` benchmarks on unmodified code in `sdk/go/pluginsdk/` for comparison
  in T028

## Phase 2: Foundational

- [X] T002 Before the proto changes, write a test in `sdk/go/pluginsdk/split_charge_test.go` that builds the ten-day
  example with ten $10 shares through `WithActualCostResultSplitCharge`: `ValidateActualCostResponse` passes and the
  costs total $220. Record that it fails to compile (constitution V). It passes after T005
- [X] T003 Add `message SplitCharge` (`charge_id` 1, `charge_cost` 2, `charge_start` 3, `charge_end` 4, `method` 5) and
  `ActualCostResult.split_charge = 12` to `proto/finfocus/v1/costsource.proto`. Put the plugin and host rules from
  `contracts/split-charge.md` in the message comment (FR-003, FR-004, FR-012 to FR-016). Add to the `BilledCoverage`
  comment that a billed result's stated charge period is inside the UTC day it is dated (FR-017). Run `make generate`
  for `sdk/go/proto/`, `sdk/typescript/packages/client/src/generated/`, and `sdk/python/src/finfocus/v1/`, then compare
  `proto/` with an extracted `origin/main` using `buf breaking` (FR-006)

## Phase 3: User Story 1 - A plugin splits a charge its own way (P1)

**Goal**: A plugin returns marked shares, and totals and days to keep are right.

**Independent test**: The ten-day example with $10 shares validates, totals $220, and gives ten days of $22 with the
marking kept.

- [X] T004 [US1] Extend the T002 test in `sdk/go/pluginsdk/split_charge_test.go` with the example split as $55 then
  nine $5 shares, and check for both splits that `KeepableBilledDays` returns ten days whose shares still carry
  `split_charge`
- [X] T005 [US1] Implement `WithActualCostResultSplitCharge` in `sdk/go/pluginsdk/split_charge.go`
- [X] T006 [US1] Write guard tests in `sdk/go/pluginsdk/split_charge_test.go` that `PaginateActualCosts` and the
  `BatchCost` fallback carry `split_charge` unchanged (FR-007)
- [X] T007 [P] [US1] Write a guard test in `sdk/python/tests/test_batch.py` that the batch fallback carries
  `split_charge` unchanged (FR-007)
- [X] T008 [US1] Write failing tests for `MockPlugin.ActualCostSplitCharge` in
  `sdk/go/testing/split_charge_conformance_test.go`: one share per whole UTC day, equal amounts for overlapping windows,
  a `charge_id` for each month, correct paging and `total_count`, the batch path, and no shares when `ImpactOnly` is set
- [X] T009 [US1] Add `ActualCostSplitCharge bool` to `sdk/go/testing/mock_plugin.go` per research R9: a monthly fee of
  1.00 per day of that month

## Phase 4: User Story 2 - An unsplit charge keeps its place in the total (P1)

**Goal**: A multi-day charge returned whole never fails validation and never becomes one day's bill.

**Independent test**: The example with one $100 result validates and totals $220 with and without coverage, and asking
for the days to keep gives an error and no days.

- [X] T010 [US2] Write tests in `sdk/go/testing/billed_coverage_test.go`. Guard: the unsplit example passes
  `ValidateActualCostResponse` with and without coverage, and `ValidateBilledCoveragePages`, and still totals $220
  (FR-019). Failing: `KeepableBilledDays` returns `ErrBilledResultNotDaily` and no days, naming the result and period,
  for a period over several days, across midnight, with only a start on another day, with only an end after the next
  midnight, with start after end, and for an unsettled bill when no day is settled. Guard: a period of exactly one UTC
  day, and no stated period, both pass
- [X] T011 [US2] Add `ErrBilledResultNotDaily` and the daily rule (research R7) to `KeepableBilledDays` in
  `sdk/go/testing/billed_coverage.go`, after `settledBills` returns and before the early return for no settled days,
  when coverage is set, for every billed result that reports a cost, settled or not. The error says that the charge can
  be split. Alias it in `sdk/go/pluginsdk/split_charge.go`
- [X] T012 [US2] In `sdk/typescript/packages/client/src/utils/billed-coverage.ts`, move the body of `keepableBilledDays`
  into a private function that both it and `validateBilledCoveragePages` call, with no change in behavior; the existing
  tests must pass unchanged
- [X] T013 [US2] Write the T010 cases in `sdk/typescript/packages/client/test/billed-coverage.test.ts`, then add the
  daily rule to `keepableBilledDays` only, in `sdk/typescript/packages/client/src/utils/billed-coverage.ts`
- [X] T014 [P] [US2] Write a guard test in `sdk/python/tests/test_plugin.py` that `validate_actual_response` and
  `validate_actual_pages` accept the unsplit example

## Phase 5: User Story 3 - A reader can tell a share from a direct charge (P2)

**Goal**: A host recovers the original charge from the marking alone.

**Independent test**: Group one answer's shares by `charge_id` and read back the amount, period, and method.

- [X] T015 [US3] Write a guard test in `sdk/go/pluginsdk/split_charge_test.go` with two charges on one day beside a
  direct result: grouping by `charge_id` keeps them apart, and each group gives its `charge_cost`, period, and `method`
  (SC-007)
- [X] T016 [P] [US3] Document for hosts how to separate shares from direct charges, and never to add `charge_cost`, in
  `sdk/go/pluginsdk/README.md` and `sdk/typescript/README.md`

## Phase 6: User Story 4 - A plugin author catches a bad split (P2)

**Goal**: Author checks and conformance find splits that lose money, invent money, or change with the window.

**Independent test**: The shared cases give the same result in Go, TypeScript, and Python, and the conformance check
fails a plugin whose shares depend on the window.

- [X] T017 [US4] Create `sdk/go/testing/testdata/split_charge_cases.json` (research R10): protobuf JSON results, the
  check to run, and the expected error kind. Give each rule at least one passing and one failing case: FR-008
  ("Required, not blank" for `charge_id` and `method`; "Required, finite, greater than zero" for `charge_cost`;
  "Required, before `charge_end`" for `charge_start`; "Required, exclusive" for `charge_end`), FR-009, FR-010, FR-011,
  and FR-022, including a charge from 08:00 UTC with a share dated that midnight (passes) and one dated the day before
  (fails), shares whose `charge_cost` differs slightly (fails), $60 and $40 across two resources, a $0 share, a part
  window, and three $33.33 shares of $100
- [X] T018 [US4] Write failing tests in `sdk/go/testing/split_charge_test.go` that run every shared case, and check that
  errors name the charge, that shares with no stated currency agree with any other, and that results without shares pass
  with 0 allocations
- [X] T019 [US4] Implement `ErrInvalidSplitCharge`, `ErrSplitChargeMismatch`, `ErrSplitChargeExceeded`,
  `ErrSplitChargeIncomplete`, `ValidateSplitCharges`, and `ValidateCompleteSplitCharges` in
  `sdk/go/testing/split_charge.go`, grouping by `charge_id` and reusing `allocationTolerance`
- [X] T020 [US4] Expose both checks and the four errors in `sdk/go/pluginsdk/split_charge.go`, with a test that they are
  the shared values in `sdk/go/pluginsdk/split_charge_test.go`
- [X] T021 [US4] Write a failing test in `sdk/go/testing/billed_coverage_test.go` that `KeepableBilledDays` returns an
  error and no days for shares of $110 of a $100 charge spread over two pages, while `ValidateBilledCoveragePages`
  and `ValidateActualCostResponse` on each page pass (FR-019). Repeat with no settled day, and check that pages without
  coverage give no days and no error. Then call `ValidateSplitCharges` on the joined results beside the daily rule in
  `sdk/go/testing/billed_coverage.go` (FR-018)
- [X] T022 [P] [US4] Write failing tests over the shared cases in
  `sdk/typescript/packages/client/test/split-charge.test.ts`, implement both checks in
  `sdk/typescript/packages/client/src/utils/split-charge.ts`, call the first from `keepableBilledDays` in
  `src/utils/billed-coverage.ts` with a guard test that `validateBilledCoveragePages` still accepts a bad split, export
  both from `src/index.ts`, and extend `test/index-exports.test.ts`
- [X] T023 [P] [US4] Write failing tests over the shared cases in `sdk/python/tests/test_split_charge.py`, then
  implement `validate_split_charges` and `validate_complete_split_charges` in
  `sdk/python/src/finfocus/plugin/split_charge.py`. Guard: `validate_actual_response` still accepts a bad split
- [X] T024 [US4] Move the page loop of `fetchCoveredPages` in `sdk/go/testing/billed_coverage_conformance.go` into a
  helper that takes a window and leaves the skip decision to its caller; the existing conformance tests must pass
  unchanged
- [X] T025 [US4] Write failing conformance tests in `sdk/go/testing/split_charge_conformance_test.go` per research R8:
  pass for the mock with shares, with and without coverage; skip for the default mock and for a refused first window;
  keep the first result when only the 7-day window is refused; fail for an exceeded charge, an unsplit multi-day bill
  with coverage, and shares that depend on the window, naming the charge and day; pass when shares differ between
  windows only within the tolerance. Raise the expected request count in `sdk/go/testing/sample_resource_test.go`
- [X] T026 [US4] Implement `RPCCorrectness_GetActualCostSplitCharges` at the Standard level in
  `sdk/go/testing/split_charge_conformance.go` and register it in `sdk/go/testing/rpc_correctness.go`

## Phase 7: Polish

- [X] T027 [P] Add the ten-day fee example to `PLUGIN_DEVELOPER_GUIDE.md`: when to split and when to return the charge
  whole, the rounding remainder, one `charge_id` per period of a recurring fee, the settlement delay while a fee can
  still change, that an unmarked whole charge beside its shares can't be detected, and using the split check in tests
  without discarding an answer that fails it (FR-021, FR-027)
- [X] T028 Add benchmarks for the split check with and without shares in `sdk/go/pluginsdk/split_charge_test.go`, and
  compare the T001 benchmarks (SC-006)
- [X] T029 [P] Document the checks, errors, option, mock field, and conformance check in `sdk/go/pluginsdk/README.md`,
  `sdk/go/testing/README.md`, `sdk/typescript/README.md`, and `sdk/python/README.md`
- [X] T030 [P] Add a pattern note and the new files' `paths` to `.claude/rules/cost-responses.md`, including why the new
  rules stay out of answer validation, and a short entry in `AGENTS.md`
- [X] T031 Compile every new README and guide example, then run the commands in
  `specs/771-split-charge/quickstart.md`, `make validate`, and the full TypeScript and Python test suites

## Dependencies

- Phase 2 blocks every story.
- US1, US2, and US3 don't depend on each other, except that T005 must come before T015, because
  the test file from T002 doesn't compile without it.
- US4 needs T009 for its conformance tests, T011 for the daily rule, and T013 before T022, because both edit
  `billed-coverage.ts`.
- T027 to T031 follow US4. Within a phase, tasks run in numeric order unless marked `[P]`.

## Parallel Opportunities

- US1: T007 beside T004 to T006.
- US2: T014 beside T010 to T013. T012 and T013 can also run beside T010 and T011.
- US3: T016 beside T015.
- US4: T022 and T023 together, once T017 has fixed the shared cases and T019 the rules.
- Polish: T027, T029, and T030 together.

## Implementation Strategy

US1 is the smallest useful step: plugins can return marked shares and every host's total is right. US2 stops a multi-day
charge from being kept as one day's bill. Both are P1. All four stories ship in one PR, because plugin authors
need the checks from US4 as soon as they can split.
