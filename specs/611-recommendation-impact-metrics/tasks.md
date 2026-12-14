# Tasks: Impact Metrics on Recommendation Impact

**Input**: [spec.md](spec.md), [plan.md](plan.md), [research.md](research.md),
[data-model.md](data-model.md), [contract](contracts/recommendation-impact-metrics.md), [quickstart.md](quickstart.md)

**Tests**: Required (spec FR-009, FR-012, FR-018; Constitution Principle V). A test that names a symbol or
field that does not exist yet fails to compile until it is added; that is the expected red state.

**Format**: `[ID] [P?] [Story?]` followed by an action and exact file path. `[P]` means the task touches a
different file from every other open task and needs nothing unfinished.

**Rules to quote verbatim** (from data-model.md and spec FR-005 to FR-009): an entry must be present
(`ErrRecommendationImpactMetricNil`); kind must be CARBON_FOOTPRINT, ENERGY_CONSUMPTION, or WATER_USAGE
(`ErrRecommendationImpactMetricInvalidKind`); value must be finite and >= 0, and 0 is a real zero
(`ErrRecommendationImpactMetricInvalidValue`); unit must be exactly `gCO2e`, `kWh`, or `L` for its kind
(`ErrRecommendationImpactMetricInvalidUnit`); a kind appears at most once per list
(`ErrRecommendationImpactMetricDuplicateKind`). Order: current list before projected, entries in order,
each entry missing, kind, value, unit, duplicate. Messages read `<list>[<index>]: <sentinel text>: got ...`.

## Phase 1: Setup

**Goal**: Confirm the baseline and record benchmark numbers before any change.

- [X] T001 Confirm in `proto/finfocus/v1/costsource.proto` that `RecommendationImpact` ends at field 8
  (`migration_effort_hours`) and that 9 and 10 are unused; confirm `git status` shows only
  `specs/611-recommendation-impact-metrics/` on branch `611-recommendation-impact-metrics`.
- [X] T002 Build the `sdk/go/pluginsdk` test binary from a detached `origin/main` worktree in the scratchpad,
  run `BenchmarkValidateRecommendation` with `-benchmem -count=10`, and record the median ns/op and
  allocs/op under a new "Baseline" heading in `specs/611-recommendation-impact-metrics/plan.md`.

## Phase 2: Foundational Wire Contract (blocks all stories)

**Goal**: Fields 9 and 10 exist on the wire in Go and TypeScript.

- [X] T003 Write `TestRecommendationImpactMetricFieldNumbers` in `sdk/go/recommendation_impact_metrics_test.go`
  (package `finfocus_test`, Apache header): `current_impact_metrics` is field 9 and
  `projected_impact_metrics` is field 10 on `RecommendationImpact`, both repeated message fields of
  `finfocus.v1.ImpactMetric`. Run it and see it fail.
- [X] T004 Add both fields to `RecommendationImpact` in `proto/finfocus/v1/costsource.proto` with the comments
  from the contract (projection period, canonical units, empty means unknown, one side only means no
  comparison, change is projected minus current).
- [X] T005 Run `make generate`; confirm only `sdk/go/proto/finfocus/v1/costsource.pb.go` and
  `sdk/typescript/packages/client/src/generated/finfocus/v1/costsource_pb.ts` change; run `buf lint` and
  `buf breaking` against `git archive origin/main proto buf.yaml | tar -x -C <scratch dir>`; T003 passes.

## Phase 3: User Story 1 - Report the emissions change (P1)

**Goal**: A valid impact with metrics validates and round-trips unchanged.
**Independent test**: build, validate, send through the harness, read back.

- [X] T006 [P] [US1] Write failing tests in `sdk/go/testing/recommendation_impact_metrics_test.go`:
  `TestCanonicalImpactMetricUnit` (three kinds map to `gCO2e`, `kWh`, `L`; UNSPECIFIED and 99 map to `""`),
  `TestNewImpactMetric` (fills the canonical unit), and `TestValidateRecommendationImpactMetricsValid`
  (carbon 1200 and 950; all three kinds on both sides; same kind in both lists).
- [X] T007 [P] [US1] Write a failing harness round-trip test in the same file:
  `NewImpactMetricsRecommendation` served through `MockPlugin.RecommendationsConfig` and the bufconn
  harness returns both lists unchanged (`proto.Equal`) and validates.
- [X] T008 [US1] Implement `CanonicalImpactMetricUnit`, `NewImpactMetric`, `NewImpactMetricsRecommendation`, the
  five sentinels, and `ValidateRecommendationImpactMetrics` in `sdk/go/testing/recommendation_impact_metrics.go`
  (Apache header; godoc on every export; bit-set duplicate check; no allocation on the valid path).
- [X] T009 [P] [US1] Write `sdk/typescript/packages/client/test/recommendation-impact-metrics.test.ts`: defaults
  are empty arrays; a carbon and energy pair round-trips through proto3 JSON (`toJson`/`fromJson`).

## Phase 4: User Story 2 - Unknown distinct from zero (P1)

**Goal**: Empty lists, one-sided lists, one-sided kinds, and zero values all validate.

- [X] T010 [US2] Add `TestValidateRecommendationImpactMetricsUnknown` to
  `sdk/go/testing/recommendation_impact_metrics_test.go`: nil and empty lists; current only; projected only;
  carbon on one side and water on the other; projected carbon value 0. All return nil.
- [X] T011 [US2] Write failing call-site tests `TestValidateRecommendationImpactMetrics` and
  `TestValidateRecommendationImpactMetricsNotCompared` in `sdk/go/pluginsdk/impact_metrics_test.go`:
  `ValidateRecommendationImpact` and `ValidateRecommendation` accept an impact with no metrics and with
  valid metrics, and reject one invalid entry with `errors.Is` on the `pluginsdk` alias; an impact whose
  projected carbon exceeds current carbon while `estimated_savings` is positive still validates (FR-011).

## Phase 5: User Story 3 - Reject malformed metrics (P1)

**Goal**: Each rule returns its own sentinel and a message naming the list and index.

- [X] T012 [US3] Add table-driven `TestValidateRecommendationImpactMetricsRejects` to
  `sdk/go/testing/recommendation_impact_metrics_test.go`, run for each list: nil entry; kind UNSPECIFIED and 99;
  value -1, NaN, +Inf, -Inf; carbon with `kWh`, energy with `""`, water with `l`; carbon twice. Assert the
  sentinel with `errors.Is` and the `<list>[<index>]` prefix; plus a multi-fault entry (kind UNSPECIFIED and
  value NaN) that reports the kind error, and a fault in both lists that reports the current list.
- [X] T013 [US3] Add `BenchmarkValidateRecommendationImpactMetrics` (valid, three kinds per list,
  `b.ReportAllocs()`) to `sdk/go/testing/recommendation_impact_metrics_test.go`; assert 0 allocs with
  `testing.AllocsPerRun` in a test.
- [X] T014 [US3] Create `sdk/go/pluginsdk/impact_metrics.go` (Apache header): alias the five sentinels and add
  `CanonicalImpactMetricUnit` and `NewImpactMetric` delegating to `plugintesting`.
- [X] T015 [US3] In `ValidateRecommendationImpact` in `sdk/go/pluginsdk/helpers.go`, after the savings check,
  call the rule only when `len(impact.GetCurrentImpactMetrics()) > 0 || len(impact.GetProjectedImpactMetrics()) > 0`;
  T011 passes.

## Phase 6: User Story 4 - Conformance and helpers (P2)

**Goal**: The recommendation conformance check applies the rule; scorer requests are unchanged.

- [X] T016 [US4] Write failing tests `TestGetRecommendationsSpotImpactMetrics*` in
  `sdk/go/testing/rpc_correctness_test.go`: `RPCCorrectness_GetRecommendationsSpot`
  passes for a mock serving metric-bearing recommendations and for one serving none, and fails naming the
  recommendation when one serves a negative carbon value.
- [X] T017 [US4] Add the rule to `checkRecommendationFocusFields` in `sdk/go/testing/rpc_correctness.go`
  ("has invalid impact metrics"), change the details to "Checked spot, license, and impact metric fields on
  %d recommendations", and move the misplaced `testGetRecommendationsSpot` doc comment to its function.
- [X] T018 [P] [US4] Add `TestScoreRequestIgnoresImpactMetrics` to
  `sdk/go/testing/recommendation_impact_metrics_test.go`: a scoring request whose recommendation carries a
  negative carbon value still passes `ValidateScoreRecommendationsRequest`.

## Phase 7: User Story 5 - Documentation (P2)

- [X] T019 [P] [US5] Add "#### Recommendation Impact Metrics" after "#### Spot Recommendations" in
  `PLUGIN_DEVELOPER_GUIDE.md`: the two lists, period, canonical units, both reading rules, the change rule,
  a Go example with `pluginsdk.NewImpactMetric`, and the errors.
- [X] T020 [P] [US5] Document `CanonicalImpactMetricUnit`, `NewImpactMetric`, the sentinels, and the rule in
  `sdk/go/pluginsdk/README.md`; document `ValidateRecommendationImpactMetrics`,
  `NewImpactMetricsRecommendation`, and the conformance coverage in `sdk/go/testing/README.md`.
- [X] T021 [P] [US5] Add a "Recommendation Impact Metrics Pattern (611)" section and a Recent Changes entry to
  `CLAUDE.md`, and the same Recent Changes entry to `AGENTS.md` and `GEMINI.md`, by hand (never run
  `update-agent-context.sh`).

## Phase 8: Polish and Verification

- [X] T022 Run `go test ./sdk/go/...`, the TS client `npx vitest run` and `npm run build`, `make test`, and
  `go test -v -tags=integration ./sdk/go/testing/`.
- [X] T023 Run `golangci-lint run ./...` (0 issues), `make buf-lint`, `make lint-markdown`, `make lint-yaml`,
  `make validate-npm`, and `make generate && git diff --exit-code -- sdk/`.
- [X] T024 A/B `BenchmarkValidateRecommendation` against the T002 baseline with prebuilt binaries, alternating
  runs, `-count=10`, medians; record the result under "Benchmarks" in `plan.md`. Pass: 0 allocs/op, and the median
  delta against main lies within the spread of an A/A run (main binary against itself) on the same box.
- [X] T025 Run every command in `quickstart.md` and mark `spec.md` Status Implemented.

## Dependencies

- Phase 1 → Phase 2 → US1 (T006 to T009). US2 and US3 depend on T008. T015 depends on T014.
- US4 depends on T008; US5 depends on the final API names (T008, T014). Phase 8 depends on everything.

## Parallel Opportunities

- T006, T007, and T009 (different files) after Phase 2.
- T018 alongside T016 and T017.
- T019, T020, and T021 (different files) once the API is final.

## Implementation Strategy

MVP is Phase 2 plus US1: the fields exist and valid metrics validate and round-trip. US2 and US3 complete
the rule at both call sites; US4 adds conformance; US5 and Phase 8 finish the PR. Everything lands in one
PR, as the constitution requires SDK parity in the same change.
