# Tasks: Billed or Estimated Actual Cost

**Input**: Design documents from `specs/608-actual-cost-provenance/`

**Prerequisites**: plan.md, spec.md, research.md, data-model.md, contracts/, quickstart.md

**Tests**: Required. Constitution Principle V (test-first) applies. Tests that name generated
types cannot compile before Phase 2. After `make generate`, write each story's tests before the
code they cover and confirm they fail (a compile failure on a missing symbol counts). Stories share
the `sdk/go/testing` and `sdk/go/pluginsdk` test packages, so a story's tests cannot run until the
symbols every written test names exist: write a story's tests, then its code, then run it, before
starting the next story. Do not mark `checklists/contract.md`; those items stay reviewer-owned.

**Organization**: Tasks are grouped by user story so each story can be checked on its own.

## Format: `[ID] [P?] [Story] Description`

- **[P]**: Can run in parallel (different files, no dependency on an incomplete task)
- **[Story]**: The user story the task belongs to (US1-US5)
- New Go and TypeScript files carry the Apache 2.0 header used by their neighbors
- Tests are provider-neutral: use the `custom` provider and `custom:*` resource types only, and
  describe plugins by kind (list-price fallback, billing data), never by product name

## Phase 1: Setup

- [X] T001 Confirm the worktree baseline on branch `608-actual-cost-provenance` (stacked on
  `607-plugin-info-supported-resources` at 861c38e): `make generate && git diff --exit-code -- sdk/`
  is clean, and `go test ./sdk/go/pluginsdk/ ./sdk/go/testing/` passes before any change.
  Re-check `gh issue list --label processing:roadmap` and stop if another proto-lane issue holds
  the label besides #686

## Phase 2: Foundational (proto first, then the shared rule; blocks every story)

- [X] T002 In proto/finfocus/v1/costsource.proto add the `CostProvenance` enum directly after the
  `FallbackHint` enum, and `CostProvenance provenance = 10;` as the last field of
  `ActualCostResult`, with the comment text from contracts/proto.md verbatim. Values:
  `COST_PROVENANCE_UNSPECIFIED = 0`, `COST_PROVENANCE_BILLED = 1`, `COST_PROVENANCE_ESTIMATED = 2`.
  Do not change `FallbackHint`, `GetActualCostResponse`, or any batch message
- [X] T003 Run `make generate` to regenerate sdk/go/proto/finfocus/v1/ and
  sdk/typescript/packages/client/src/generated/. Confirm `GetProvenance()` and the
  `CostProvenance_COST_PROVENANCE_*` constants exist in Go and `provenance` / `CostProvenance`
  exist in TS. Never hand-edit generated files. If `*.connect.go` changes to connect v2, stop: the
  `buf.build/connectrpc/go:v1.21.0` pin was lost
- [X] T004 Run `make buf-lint` and `buf breaking` against a `git archive origin/main proto buf.yaml`
  extract in the scratchpad; both must pass. A clean `buf breaking` plus proto3's unknown-field
  rule is the evidence for US2 scenario 2 (a host built before this change ignores field 10)
- [X] T005 [P] Write sdk/go/testing/cost_provenance_test.go (package `testing_test`):
  `TestValidateCostProvenance` table: 0, 1, 2 return nil; -1, 3, 7, 1000 return an error that
  `errors.Is` `plugintesting.ErrInvalidCostProvenance` with text exactly
  `invalid cost provenance <n>`; `TestIsValidCostProvenance` mirrors it; an allocation test
  (`testing.AllocsPerRun`) proving 0 allocs for `IsValidCostProvenance` and for
  `ValidateCostProvenance` on 0, 1, 2; `BenchmarkValidateCostProvenance`. Confirm it fails to
  compile
- [X] T006 Create sdk/go/testing/cost_provenance.go: `ErrInvalidCostProvenance =
  errors.New("invalid cost provenance")`, `IsValidCostProvenance` (a `switch` on the three values),
  and `ValidateCostProvenance` returning `fmt.Errorf("%w %d", ErrInvalidCostProvenance,
  int32(p))` for an undefined value. Godoc on all three. Run T005 until it passes

**Checkpoint**: proto generated, rule in place; stories can start.

## Phase 3: User Story 1 - A host prefers a billed result over an estimate (P1)

**Goal**: plugin authors can mark results; hosts can read the mark; the reference plugin marks
its results on the paged and batch paths.

**Independent Test**: configure the mock as estimated and as billed, call actual cost and batch
actual cost, and read every result's mark with `pluginsdk.ActualCostProvenance`.

### Tests

- [X] T007 [P] [US1] Write sdk/go/pluginsdk/cost_provenance_test.go (package `pluginsdk`):
  `TestWithActualCostResultProvenance` (BILLED and ESTIMATED set through
  `ApplyActualCostResultOptions`; UNSPECIFIED clears a previous value; the option does not
  validate, so 7 is stored as 7); `TestActualCostProvenanceDefined` (nil result → UNSPECIFIED;
  0, 1, 2 returned unchanged); `TestIsValidCostProvenanceDelegates` (same answers as
  `plugintesting.IsValidCostProvenance` for -1, 0, 1, 2, 3); and `ErrInvalidCostProvenance` is
  the same value as the `plugintesting` sentinel
- [X] T008 [P] [US1] Write sdk/go/testing/mock_plugin_cost_provenance_test.go: with
  `ActualCostProvenance = ESTIMATED`, every result on every page of a paged `GetActualCost`
  (page_size 3 over 10 data points) carries ESTIMATED; with BILLED, `BatchCost` actual-cost items
  carry BILLED on every result. Use `custom` resources
- [X] T009 [P] [US1] In sdk/go/pluginsdk/cost_provenance_test.go add
  `TestBatchCostFallbackKeepsProvenance`: a plugin without a custom BatchCost handler whose
  `GetActualCost` returns results marked BILLED and ESTIMATED; the batch fallback response carries
  both marks unchanged and in order (guards the 588 field-by-field rebuild hazard)

### Implementation

- [X] T010 [US1] Create sdk/go/pluginsdk/cost_provenance.go: `ErrInvalidCostProvenance` alias,
  `IsValidCostProvenance` delegating to `plugintesting`, `WithActualCostResultProvenance(p)` as an
  `ActualCostResultOption` (sets the field, no validation, like `WithActualCostResultExpiresAt`),
  and `ActualCostProvenance(result)` returning UNSPECIFIED for nil and for undefined values and the
  value otherwise (warning added in US5). Godoc with a ranking example
- [X] T011 [US1] In sdk/go/testing/mock_plugin.go add the exported field
  `ActualCostProvenance pbc.CostProvenance` (godoc: zero leaves results unmarked) and set
  `result.Provenance = m.ActualCostProvenance` in the `GetActualCost` result loop before
  pagination. `batchActualCost` reuses `GetActualCost`, so no batch change. Run T007-T009

**Checkpoint**: US1 passes on its own.

## Phase 4: User Story 2 - Plugins and hosts that ignore the marker keep working (P1)

**Goal**: unmarked plugins and older hosts are unaffected.

**Independent Test**: the default mock returns unmarked results; existing suites are unchanged.

- [X] T012 [US2] In sdk/go/testing/mock_plugin_cost_provenance_test.go add
  `TestMockPluginProvenanceDefaultUnset`: `NewMockPlugin()` results report
  `COST_PROVENANCE_UNSPECIFIED` and their wire encoding has no field 10 (`proto.Marshal` of a
  result equals the encoding of the same result with the field cleared)
- [X] T013 [US2] Run `go test ./sdk/go/...`, `go test -tags=integration ./sdk/go/testing/`, and
  `go test -v -run TestConformance ./sdk/go/testing/` with no mock marker configured; every
  pre-existing test passes unchanged

## Phase 5: User Story 3 - A plugin author sets the marker and gets a bad value rejected (P2)

**Goal**: both actual-cost response validators reject undefined marks.

**Independent Test**: build marked responses with the option and validate them; set 7 on one
result and validate again.

### Tests

- [X] T014 [P] [US3] In sdk/go/pluginsdk/cost_provenance_test.go add
  `TestValidateActualCostResponseProvenance`: unmarked, BILLED, ESTIMATED, and a mix of all three
  pass; 7 on `results[1]` fails with exactly `results[1].provenance: invalid cost provenance 7`
  and `errors.Is` `ErrInvalidCostProvenance`; -1 fails likewise. Add
  `TestValidateActualCostResponseProvenanceAllocs` (0 allocs/op for a 3-result response, unmarked
  and marked) and `BenchmarkValidateActualCostResponse` (3 valid unmarked results)
- [X] T015 [P] [US3] In sdk/go/testing/cost_provenance_test.go add
  `TestHarnessValidateActualCostResponseProvenance`: the same cases through
  `plugintesting.ValidateActualCostResponse`; 7 on the second result fails with exactly
  `result[1]: provenance: invalid cost provenance 7`

### Implementation

- [X] T016 [US3] In sdk/go/pluginsdk/helpers.go, inside `ValidateActualCostResponse`'s result
  loop and before the `expires_at` block, add only `if p := result.GetProvenance();
  !IsValidCostProvenance(p) { return invalidResultProvenance(i, p) }`; the unexported helper builds
  `fmt.Errorf("results[%d].provenance: %w", ...)` around `plugintesting.ValidateCostProvenance`
  (557 frame-size lesson; R6 explains why the valid path must not call out)
- [X] T017 [US3] In sdk/go/testing/harness.go, in `ValidateActualCostResult`, add the same
  `!IsValidCostProvenance(p)` check returning `invalidResultProvenance(p)`, which wraps as
  `provenance: %w`, so the response validator reports `result[<i>]: provenance: ...`. Add an
  allocation test for `plugintesting.ValidateActualCostResponse` with unmarked and marked results.
  Run T014-T015

## Phase 6: User Story 4 - Conformance catches an undefined marker (P2)

**Goal**: a named Standard check pages through actual cost and fails undefined marks.

**Independent Test**: run the check against plugins returning no mark, defined marks, an undefined
mark on the second page, NotFound, and Unimplemented with no declared capabilities.

### Tests

- [X] T018 [P] [US4] Write sdk/go/testing/cost_provenance_conformance_test.go: a stub plugin that
  wraps `MockPlugin` and rewrites results by page. Subtests: no mark, BILLED, ESTIMATED, and a
  mixed response pass; 7 on page 2 fails with `ErrInvalidCostProvenance` and the error names the
  page, the result index, and 7; `NotFound` and `Unavailable` pass; a plugin declaring no
  capabilities and answering `Unimplemented` passes; a plugin declaring ACTUAL_COSTS and answering
  `Unimplemented` fails; a plugin declaring capabilities without ACTUAL_COSTS and answering
  `Unimplemented` passes (through `withCapability`); a plugin whose `next_page_token` repeats stops
  after the repeat and passes. `TestCostProvenanceCheckRegistered`: `RPCCorrectness_GetActualCostProvenance`
  is in `RPCCorrectnessTests()` at `ConformanceLevelStandard` in `CategoryRPCCorrectness`, and no
  other test name changed. Shared-harness subtests do not call `t.Parallel()`

### Implementation

- [X] T019 [US4] Create sdk/go/testing/cost_provenance_conformance.go: the check
  `RPCCorrectness_GetActualCostProvenance` with description "Validates every actual-cost result's
  provenance is a defined value, on every page". It sends `GetActualCostRequest` with the sample
  resource (`harness.SampleResource()`), `CreateTimeRange(HoursPerDay)`, and `PageSize: 10`,
  follows `next_page_token` for at most 100 pages, stops on a repeated token, passes on
  `NotFound` / `Unavailable` (`detailsNoDataAvailable`). A first-page `Unimplemented` passes only
  when the plugin declares no capabilities (`h.capabilities.values` empty, the 604
  `unimplementedRecommendationsResult` rule); a plugin that declares ACTUAL_COSTS and answers
  `Unimplemented` fails. Any other error fails. On the first undefined value it fails with
  `fmt.Errorf("page %d results[%d]: %w", page, i, err)`
- [X] T020 [US4] In sdk/go/testing/rpc_correctness.go register the check through its own
  `actualCostProvenanceTest()` appended in `RPCCorrectnessTests()` (the base
  `coreRPCCorrectnessTests` is at the funlen limit, as for the 604, 606, and 607 checks), wrapped in
  `withCapability(pbc.PluginCapability_PLUGIN_CAPABILITY_ACTUAL_COSTS, ...)`, `MinLevel:
  ConformanceLevelStandard`. Update any existing test that pins the Standard check count. Run T018

## Phase 7: User Story 5 - Hosts read the marker the same way in Go and TypeScript (P3)

**Goal**: unknown values read as UNSPECIFIED with one warning per value; TS answers match Go.

**Independent Test**: read defined, unknown, and missing results through both readers.

### Tests

- [X] T021 [P] [US5] In sdk/go/pluginsdk/cost_provenance_test.go add
  `TestActualCostProvenanceWarnsOncePerValue`: reading 7 three times and 8 once logs exactly two
  warnings naming 7 and 8; after 64 distinct unknown values, a 65th is not logged. Capture the log
  the way `captureUnknownCapabilityLog` does and reset the provenance warner first, so it passes
  under `-count=2`. Add `TestActualCostProvenanceKnownAllocs` (0 allocs for nil, 0, 1, 2)
- [X] T022 [P] [US5] Write sdk/typescript/packages/client/test/cost-provenance.test.ts:
  `isValidCostProvenance` for UNSPECIFIED, BILLED, ESTIMATED (true) and 3, -1 (false);
  `actualCostProvenance` for undefined (UNSPECIFIED), a result per defined value (itself), and a
  result carrying 7 (UNSPECIFIED, one `console.warn`; a second read of 7 does not warn again);
  after 64 distinct unknown values a 65th is not warned about. Export a test-only reset of the
  warn-once set so the cases do not depend on order.
  Add the two names to test/index-exports.test.ts. Use `create(ActualCostResultSchema, ...)`

### Implementation

- [X] T023 [US5] Create sdk/go/pluginsdk/unknown_value_warner.go: unexported
  `unknownValueWarner` with a `sync.Map`, an `atomic.Int32` count, the field name, the per-value
  message, and the limit message; `warn(raw int32)` keeps 606's logic (cap
  `maxUnknownValuesTracked = 64`, overshoot by racing goroutines at most), and `reset()` for tests.
  Move `RequestedCapability` in sdk/go/pluginsdk/supports_capability.go onto one instance with the
  same messages ("Unknown Supports capability, treating as UNSPECIFIED", "Too many unknown Supports
  capabilities, no longer logging new values") and field `capability`; update
  `captureUnknownCapabilityLog` in sdk/go/pluginsdk/supports_capability_test.go to call `reset()`.
  606 tests must pass unchanged otherwise
- [X] T024 [US5] In sdk/go/pluginsdk/cost_provenance.go give `ActualCostProvenance` a second
  warner instance (field `provenance`, messages "Unknown actual cost provenance, treating as
  UNSPECIFIED" and "Too many unknown actual cost provenance values, no longer logging new
  values"). Run T021
- [X] T025 [US5] Create sdk/typescript/packages/client/src/utils/cost-provenance.ts per
  contracts/typescript-sdk.md (a module `Set<number>` capped at 64 for the warn-once state) and
  export both functions from src/index.ts. Run T022 with `npx vitest run`

## Phase 8: Polish and Cross-Cutting

- [X] T026 [P] PLUGIN_DEVELOPER_GUIDE.md: an "Actual cost provenance" section after the actual-cost
  material: the three values, the ranking guidance, the fallback-hint rule, and a migration note
  (list-price fallback plugins set ESTIMATED; plugins that read billing data set BILLED), with a
  `WithActualCostResultProvenance` example. No product names. In docs/ADVANCED_PATTERNS.md,
  "Plugin Orchestration with FallbackHint": add a provenance subsection and change the host
  example so an ESTIMATED result keeps the host asking later plugins and a BILLED result outranks
  it (constitution: root README, `docs/`, and SDK READMEs stay in sync)
- [X] T027 [P] sdk/go/pluginsdk/README.md: a `### Actual Cost Provenance` section with the option,
  the reader, and a host ranking example; sdk/go/testing/README.md: list
  `RPCCorrectness_GetActualCostProvenance` with the other actual-cost checks and document
  `MockPlugin.ActualCostProvenance`; sdk/typescript/README.md: an `actualCostProvenance` example.
  Compile-check the TS block with `tsc --ignoreConfig` as in 607
- [X] T028 CLAUDE.md: add "### Actual Cost Provenance Pattern (608-actual-cost-provenance)" before
  "## Active Technologies" (rule location, guard placement, shared warner, ranking guidance, the
  check, batch passthrough). Confirm the Active Technologies and Recent Changes entries added in
  planning in CLAUDE.md, AGENTS.md, and GEMINI.md match what shipped
- [X] T029 A/B `BenchmarkValidateActualCostResponse` in both sdk/go/pluginsdk and sdk/go/testing
  against the stack base 861c38e: build prebuilt test binaries (`go test -c`) from a detached
  861c38e worktree (copy the new pluginsdk benchmark into it, since the base lacks it) and from the
  head, pinned to one CPU, `-count=20` alternating on a quiet machine, plus a head build with the
  check compiled out to separate layout from check cost; compare with benchstat. Every path stays
  0 allocs/op, the three-result case shows no change, and the added cost is at most 0.2 ns per
  result (FR-014, SC-005); record the numbers in R6 and the PR body. Remove the worktree
- [X] T030 Run the Phase 4 gates: `make generate && git diff --exit-code -- sdk/`, `make buf-lint`,
  `buf breaking` (T004 method), `make test`, integration and conformance tests, `make lint-go`,
  `make lint-markdown`, `make lint-yaml`, `make validate-npm`, and in sdk/typescript `npm run
  build`, `npm test`, `npm run lint`
- [X] T031 Godoc check: every new exported symbol in sdk/go/testing and sdk/go/pluginsdk has a
  comment (`go doc` each); every new source file carries the Apache 2.0 header

## Dependencies

- Phase 2 blocks everything. US1 (Phase 3) before US3 and US5, which extend
  sdk/go/pluginsdk/cost_provenance.go. US2 needs US1's mock field. US4 needs only Phase 2 and
  T017 for the harness validator to be in place when the full suite runs
- Polish after all stories; T029 after T016-T017 and T023-T024

## Parallel Examples

- Phase 2 is sequential: the rule tests (T005) need the generated types from T003
- US1: T007, T008, T009 in parallel (different files or independent tests); then T010, T011
- US3: T014 and T015 in parallel; then T016 and T017
- US5: T021 and T022 in parallel; T025 is independent of T023-T024
- Polish: T026 and T027 in parallel

## Implementation Strategy

MVP is Phase 2 plus US1: the field, the option, the reader, and the mock let finfocus issue 2341
start. US2 pins compatibility, US3 and US4 add the defect gates, US5 completes parity. Each
checkpoint leaves the tree passing.
