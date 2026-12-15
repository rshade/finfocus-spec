# Tasks: Plan format conventions

**Input**: Design documents from `/specs/621-plan-formats/`

**Prerequisites**: plan.md, spec.md, research.md, data-model.md, contracts/plan-formats.md

**Tests**: Required by FR-011 and constitution V. The shared case table is the contract test.

**Organization**: Tasks follow the user stories in spec.md.

## Format: `[ID] [P?] [Story] Description`

- **[P]**: Can run in parallel (different files, no dependencies)
- **[Story]**: Which user story this task belongs to (US1, US2, US3, US4)

## Phase 1: Foundational

**Purpose**: The case table and sentinels every story shares.

- [x] T001 Add `sdk/go/testing/testdata/plan_format_cases.json` with the token rows, identity rows, and
      the 2048 and 255 byte limits from `contracts/plan-formats.md`
- [x] T002 Add format-name constants, sentinels, and `IsCanonicalPlanFormat` / `SourceFormatForPlan` in `sdk/go/testing/plan_format.go`

---

## Phase 2: User Story 1 - Read a plan change as one action (Priority: P1)

**Goal**: Both replacement orders and the CloudFormation words map onto the existing actions. Unlisted tokens fail.

**Independent Test**: `TestPlanFormatMappings` reads the shared table in Go and TypeScript.

- [x] T003 [US1] Implement `MapTerraformPlanActions`, `MapCloudFormationChange`, and `MapPlanChange` in
      `sdk/go/testing/plan_format.go` with no allocation on success
- [x] T004 [P] [US1] Mirror the mappers in `sdk/typescript/packages/client/src/utils/plan-format.ts`
- [x] T005 [US1] Load the shared table from `sdk/go/testing/plan_format_test.go` and from
      `sdk/typescript/packages/client/test/plan-format.test.ts`

---

## Phase 3: User Story 2 - Canonical identities (Priority: P2)

**Goal**: Plan addresses and logical ids are checked, and the families are not interchangeable.

**Independent Test**: `TestPlanFormatSourceIDs` plus the length caps.

- [x] T006 [US2] Implement `ValidPlanSourceID` in `sdk/go/testing/plan_format.go` (address scanner and
      logical-id scan, 0 allocs)
- [x] T007 [P] [US2] Mirror `validPlanSourceId` and the byte limits in the TypeScript helper

---

## Phase 4: User Story 3 - Declared templates stay valid (Priority: P1)

**Goal**: Only the three format names gain the stricter response rule. Empty plan results stay valid.

**Independent Test**: `TestPlanFormatResponse` covers unset action on `fixture`, unset action on
`terraform_plan`, and an empty plan result.

- [x] T008 [US3] Call `validatePlanResources` from `ValidateParseResponse` in `sdk/go/testing/parse.go`
      only when the format is canonical. Report unset action before a bad identity
- [x] T009 [P] [US3] Add `validatePlanResources` in TypeScript so a non-plan format returns without
      rejecting unset action
- [x] T010 [US3] Delegate the helpers and sentinels from `sdk/go/pluginsdk/plan_format.go` and cover
      the response rule in `sdk/go/pluginsdk/plan_format_test.go`

---

## Phase 5: User Story 4 - Unknown and unchanged properties (Priority: P2)

**Goal**: The existing absence rule still applies on plan results, and unchanged is a legal plan action.

**Independent Test**: A plan resource with an absent unknown path passes. The same path present in
attributes fails. `no-op` maps to unchanged.

- [x] T011 [US4] Extend `TestPlanFormatResponse` with an absent unknown path, a present unknown path,
      and `NO_CHANGE` on a plan address
- [x] T012 [P] [US4] Document proposed versus removed attributes, omission of unchanged resources,
      and unmapped skips in `docs/plan-formats.md`

---

## Phase 6: Polish

- [x] T013 [P] Point `docs/cost-parse.md`, `docs/README.md`, `sdk/go/testing/README.md`, and
      `sdk/typescript/README.md` at the plan-format guide without registering a shared conformance
      scenario
- [x] T014 Export the TypeScript helpers from `sdk/typescript/packages/client/src/index.ts` and extend `test/index-exports.test.ts`
- [x] T015 Add a 0-alloc success-path benchmark in `sdk/go/testing/plan_format_benchmark_test.go`
- [x] T016 Run the focused Go and TypeScript tests and fix failures

## Dependencies

- T003 depends on T001 and T002
- T005 depends on T003 and T004
- T008 depends on T006
- T010 depends on T008
- T011 depends on T008
- T016 depends on the story tasks

## Parallel example

T004 and T007 touch only TypeScript and can proceed beside the Go mapper once the case table (T001) exists.

## Implementation strategy

Ship the token table first (US1), then identities (US2), then the response guard that protects
templates (US3), then the unknown-property cases and the guide (US4). Do not edit generated proto
code or the shared conformance registration.
