# Tasks: Estimate Cost Component Breakdown

**Input**: Design documents from `specs/622-estimate-breakdown/`

**Prerequisites**: plan.md, spec.md, research.md, data-model.md, contracts/

**Tests**: Required. The spec's acceptance scenarios are the test list.

## Phase 1: Proto

- [X] T001 Add `map<string, double> cost_breakdown = 16` to `EstimateCostResponse` in
  `proto/finfocus/v1/costsource.proto`, replacing the held-field comment.
- [X] T002 Run `make generate`. Do not hand-edit `sdk/go/proto/` or the TypeScript
  generated bindings.

## Phase 2: Shared rule (US2, US3)

- [X] T003 Move the breakdown limits, sentinels, and checks to
  `sdk/go/testing/cost_breakdown.go` as `ValidateCostBreakdown`.
- [X] T004 Alias the five sentinels from `sdk/go/pluginsdk/validation.go`.
- [X] T005 Call the shared rule from `ValidateGetProjectedCostResponse` with
  `cost_per_month` and the dry-run flag, behind `len > 0`, with the prefix wrap in
  `validateProjectedCostBreakdown`.
- [X] T006 Call the shared rule from `ValidateEstimateCostResponse` with
  `cost_monthly` and `isDryRun=false`, behind `len > 0`.
- [X] T007 Call the shared rule from `plugintesting.ValidateEstimateCostResponse`
  in `sdk/go/testing/harness.go` when the map is non-empty.

## Phase 3: Builders, mock, and parity (US1)

- [X] T008 Add `WithEstimateCostBreakdown` in `sdk/go/pluginsdk/helpers.go`. It clones
  the map and does not validate.
- [X] T009 Add `MockPlugin.EstimateCostBreakdown` and scale it with
  `scaleCostBreakdown` in `sdk/go/testing/mock_plugin.go`.
- [X] T010 Cover the estimate read in
  `sdk/typescript/packages/client/test/mocks/handlers.ts` and
  `sdk/typescript/packages/client/test/integration.test.ts`.

## Phase 4: Tests

- [X] T011 Extend `sdk/go/pluginsdk/validation_pricing_test.go` for the estimate sum,
  bad entries, price-option independence, and 0 allocs.
- [X] T012 Extend `sdk/go/pluginsdk/helpers_test.go` and `example_test.go` for the copy
  and the runnable example.
- [X] T013 Extend `sdk/go/testing/cost_breakdown_test.go` for the gRPC round-trip, nil
  map, invalid weights, copy, batch path, wire field 16, the shared dry-run rule, and
  the harness checker.

## Phase 5: Docs

- [X] T014 Document the estimate map in `sdk/go/pluginsdk/README.md` and
  `PLUGIN_DEVELOPER_GUIDE.md`.
- [X] T015 Leave `CLAUDE.md`, `AGENTS.md`, and `GEMINI.md` for a later coordinated edit.

## Dependencies

T003 blocks T004–T007. T001 blocks every Go or TypeScript use of the new field.
T008 and T009 are independent of each other after T001. T014 follows the helpers.
