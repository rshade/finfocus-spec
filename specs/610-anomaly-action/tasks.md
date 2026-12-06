# Tasks: Anomaly Details on ANOMALY Recommendations

**Input**: Design documents from `specs/610-anomaly-action/`

**Prerequisites**: plan.md, spec.md, research.md, data-model.md, contracts/wire-contract.md,
contracts/sdk-contract.md, quickstart.md

**Tests**: Required. The constitution is test-first: each story writes its tests before the code, and the
tests fail until the code exists. Tests are table-driven, with no redundant cases.

**Organization**: Tasks are grouped by user story. The one proto change lands in Phase 2 because generated
code is shared. Run all commands from the repository root. Never commit or stage.

## Format: `[ID] [P?] [Story] Description`

- **[P]**: Can run in parallel (different files, no dependency on an unfinished task)
- **[Story]**: US1 to US5, from spec.md
- Every new Go and TypeScript file carries the Apache 2.0 header used by its neighbors
- Never edit `sdk/go/proto/` or generated TypeScript by hand. No comments that restate code.
- Never run `.specify/scripts/bash/update-agent-context.sh`. Do not change `.golangci-lint.yml`.

## Phase 1: Setup

- [X] T001 Re-verify on `origin/main` that tag 23 is free in `Recommendation` (highest field
  `target_license_model = 22`, nothing held or reserved) with
  `awk '/^message Recommendation \{/,/^}/' proto/finfocus/v1/costsource.proto`. Record any change at the top
  of `specs/610-anomaly-action/research.md` R1.
- [X] T002 Run `make generate` once and confirm `git status --short` shows no change under `sdk/`.

---

## Phase 2: Foundational (blocks every story)

- [X] T003 Add `message AnomalyAction` to `proto/finfocus/v1/costsource.proto` beside `ModifyAction`, with the
  11 fields, tags, and comments of `contracts/wire-contract.md`: `window_start = 1` (REQUIRED, inclusive),
  `window_end = 2` (exclusive, unset while ongoing), `detected_at = 3`, `optional double expected_cost = 4`,
  `optional double observed_cost = 5`, `optional double deviation = 6`, `deviation_unit = 7`,
  `detection_method = 8`, `anomaly_type = 9`, `metric = 10`, `map<string, string> dimensions = 11`.
- [X] T004 Add `AnomalyAction anomaly = 23;` to `oneof action_detail` in `Recommendation` in
  `proto/finfocus/v1/costsource.proto`, with a comment. Update the comments on
  `RECOMMENDATION_CATEGORY_ANOMALY` and `RECOMMENDATION_ACTION_TYPE_INVESTIGATE` to name the arm.
- [X] T005 Run `make generate` twice. Confirm the second run leaves `git diff` unchanged and that only
  `sdk/go/proto/finfocus/v1/costsource.pb.go` and the TypeScript `costsource_pb.ts` changed, and nothing
  under `pbcconnect` (if a connect file changed, the plugin pin was lost: stop and investigate).
- [X] T006 Run `buf lint`, then `buf breaking` against an archive of `origin/main`:
  `git archive origin/main proto buf.yaml | tar -x -C "$SCRATCH/base"`, `buf breaking --against "$SCRATCH/base"`.
- [X] T007 Run `go build ./...` and fix nothing outside this change if it fails; stop and report.

---

## Phase 3: User Story 1 - A host reads an anomaly without parsing text (P1)

**Goal**: A valid anomaly recommendation, built by a helper, validates and round-trips in Go and TypeScript.

**Independent test**: `go test -run Anomaly ./sdk/go/testing/ ./sdk/go/pluginsdk/` and the TypeScript builder test.

- [X] T008 [P] [US1] Write tests first in `sdk/go/testing/recommendation_anomaly_test.go`: a table test for
  `ValidateRecommendationAnomaly(category, anomaly, hasResource)` valid cases (start only with a resource,
  both costs, deviation with unit, ongoing, all fields), and `TestNewAnomalyRecommendationValid`. Expect
  compile failure until T010.
- [X] T009 [P] [US1] Write tests first in `sdk/go/pluginsdk/anomaly_test.go`: `ValidateRecommendation` accepts
  the helper's output and a fully populated arm, the sentinels alias the testing ones
  (`errors.Is(pluginsdk.ErrAnomalyScopeRequired, plugintesting.ErrAnomalyScopeRequired)`), and
  `pluginsdk.NewAnomalyRecommendation` delegates.
- [X] T010 [US1] Create `sdk/go/testing/recommendation_anomaly.go`: the six sentinels
  `ErrAnomalyWindowStartRequired`, `ErrAnomalyWindowOrder`, `ErrAnomalyInvalidValue`,
  `ErrAnomalyScopeRequired`, `ErrAnomalyCategory`, `ErrAnomalyFieldTooLong`; `ValidateRecommendationAnomaly`
  implementing the order in research R4 (category ANOMALY; `window_start` set and `CheckValid`; `window_end`
  when set valid and strictly after start; expected and observed "when set: finite, not negative";
  deviation "when set: finite, may be negative"; `deviation_unit`, `detection_method`, `anomaly_type`,
  `metric` "at most 128 bytes"; scope = `hasResource` or at least one dimensions entry); and
  `NewAnomalyRecommendation(id, windowStart, currency)` returning a valid INVESTIGATE recommendation of
  category ANOMALY with the arm `AnomalyAction{WindowStart: windowStart}` set, the placeholder resource
  `resource-1` (documented as a placeholder), an impact with the currency, and priority MEDIUM.
  Errors name the field (`anomaly.window_start`). Zero allocations on the valid path.
- [X] T011 [US1] Create `sdk/go/pluginsdk/anomaly.go`: alias the six sentinels and
  `NewAnomalyRecommendation`; add `validateRecommendationAnomaly(rec)` that returns nil when `GetAnomaly()`
  is nil, otherwise calls `plugintesting.ValidateRecommendationAnomaly(rec.GetCategory(), a,
  rec.GetResource() != nil)`, then `validateMetadataMap(a.GetDimensions())` wrapped as
  `dimensions`, and wraps with `recommendation %q:`. Keep every `fmt.Errorf` in this helper.
- [X] T012 [US1] Edit `ValidateRecommendation` in `sdk/go/pluginsdk/helpers.go`: add `rec.ActionDetail != nil ||`
  to the existing focus-fields `if` and call `validateRecommendationAnomaly` at the end of
  `validateRecommendationFocusFields` (the first design, a separate guard, measured +12 percent; see research
  R6 results).
- [X] T013 [P] [US1] Add `AnomalyActionBuilder` in `sdk/typescript/packages/client/src/builders/anomaly-action.ts`
  per `contracts/sdk-contract.md` (clone inputs, fresh message per `build()`, no validation) and export it
  from `sdk/typescript/packages/client/src/index.ts`.
- [X] T014 [P] [US1] Write `sdk/typescript/packages/client/test/anomaly-action.test.ts` (builder sets every
  field, `build()` returns independent copies, edits to input after `withDimensions` do not leak, builder
  output sits in a `Recommendation.actionDetail` of case `anomaly`), and extend
  `test/index-exports.test.ts` for the new export.
- [X] T015 [US1] Run `go test -run Anomaly ./sdk/go/testing/ ./sdk/go/pluginsdk/` and
  `cd sdk/typescript/packages/client && npx vitest run anomaly-action`.

---

## Phase 4: User Story 2 - Dimension-scoped anomalies (P1)

**Goal**: An anomaly with dimensions and no resource validates; neither scope fails (Owner question 1,
option A, provisional).

- [X] T016 [P] [US2] Add failing cases to `sdk/go/pluginsdk/anomaly_test.go`: dimension-only with no resource
  is valid; neither resource nor dimensions is rejected with `ErrAnomalyScopeRequired`; resource plus
  dimensions valid; a present resource with an empty id is still rejected; a non-anomaly recommendation with
  no resource is still rejected with "recommendation.resource is required".
- [X] T017 [P] [US2] Add failing dimension cases: 33 entries rejected, an empty key rejected, a 65-byte key
  rejected, a 1025-byte value rejected, a value with a control character rejected (the metadata map rules,
  data-model).
- [X] T018 [US2] Edit `ValidateRecommendation` in `sdk/go/pluginsdk/helpers.go`: change the
  `rec.GetResource() == nil` check so it returns "recommendation.resource is required" only when
  `rec.GetAnomaly() == nil`; when the arm is present and the resource is nil, skip the resource checks and
  let the arm rule report scope (`ErrAnomalyScopeRequired` when `dimensions` is empty). Validate a present
  resource as before. Keep the `ActionDetail` guard from T012.
- [X] T019 [US2] Run the pluginsdk tests and confirm T016 and T017 pass.

---

## Phase 5: User Story 3 - Ongoing anomaly and window rules (P2)

- [X] T020 [P] [US3] Add failing cases to `sdk/go/testing/recommendation_anomaly_test.go`: no `window_end`
  valid; end equal to start rejected; end before start rejected; no start rejected
  (`ErrAnomalyWindowStartRequired`); start unset with end set reports the start first; invalid timestamp
  (nanos out of range) rejected; `detected_at` before the start and after the end valid; invalid
  `detected_at` rejected.
- [X] T021 [US3] Make the cases pass in `sdk/go/testing/recommendation_anomaly.go` (T010 holds the rule; fix
  only what the tests show).

---

## Phase 6: User Story 4 - Bad values and misplaced arms (P2)

- [X] T022 [P] [US4] Add failing cases to `sdk/go/testing/recommendation_anomaly_test.go`: expected cost -1,
  NaN, +Inf rejected; observed cost likewise; deviation NaN and -Inf rejected; deviation -2.5 valid; zero
  costs valid (zero is a real zero); each of the four strings at 128 bytes valid and 129 rejected with
  `ErrAnomalyFieldTooLong`; arm on RIGHTSIZING rejected with `ErrAnomalyCategory`; ANOMALY with no arm valid
  (in `sdk/go/pluginsdk/anomaly_test.go`); arm with an unspecified action type rejected by the existing rule;
  arm with action type MODIFY valid; costs and deviation that disagree with each other or with
  `RecommendationImpact` are still valid (FR-013: nothing is cross-checked).
- [X] T023 [US4] Make the cases pass (fix only what the tests show) in
  `sdk/go/testing/recommendation_anomaly.go`.
- [X] T024 [P] [US4] Add `TestAnomalyValidatorAllocationFree` (`testing.AllocsPerRun` is 0 for the valid path
  of `ValidateRecommendationAnomaly` and of `ValidateRecommendation` with no arm) in
  `sdk/go/testing/recommendation_anomaly_test.go`.
- [X] T025 [P] [US4] Add `TestScoreRequestIgnoresAnomalyArm` in `sdk/go/testing/recommendation_spot_test.go`
  style (in `sdk/go/testing/recommendation_anomaly_test.go`): a scoring request whose
  recommendation carries a malformed arm (no window start) and, in a second case, no resource, validates
  with `ValidateScoreRecommendationsRequest`. If the scorer rejects a missing resource, record that in
  `research.md` R7 and adjust the case to keep a resource.
- [X] T026 [US4] Run `go test ./sdk/go/testing/ ./sdk/go/pluginsdk/`.

---

## Phase 7: User Story 5 - Mock, conformance, and examples (P3)

- [X] T027 [P] [US5] Write failing tests first in `sdk/go/testing/anomaly_conformance_test.go`: the mock's
  anomaly recommendations include a resource-scoped one, a dimension-scoped one with no resource, and an
  ongoing one with no `window_end`; every one passes `pluginsdk` validation through the harness (use the
  same import style the file already uses; if `ValidateRecommendation` is unreachable from this package, use
  `ValidateRecommendationAnomaly`); `InvestigateAction` and filter tests keep passing.
- [X] T028 [US5] Edit `generateAnomalyRecommendation` in `sdk/go/testing/mock_plugin.go`: attach an
  `AnomalyAction` arm to the generated anomalies, rotating by index among resource-scoped (keeps the base
  resource and a window with an end), dimension-scoped (dimensions such as `account` and `service`, resource
  nil), and ongoing (no end). Keep ids, count, and the percentage text so existing tests hold. Costs use the
  impact currency. Nothing is computed beyond fixed fixture numbers.
- [X] T029 [P] [US5] Create `examples/anomaly/aws-service-spike.json` (dimension-scoped, no resource),
  `azure-vm-spike.json` (resource-scoped), `gcp-project-ongoing.json` (dimensions, no `window_end`), and
  `kubernetes-namespace-spike.json` (namespace dimensions plus a workload resource), each a protojson
  `Recommendation`, category ANOMALY, action INVESTIGATE, with an impact currency.
- [X] T030 [US5] Write the examples test in `sdk/go/pluginsdk/anomaly_test.go` (it needs
  `ValidateRecommendation`): glob `examples/anomaly/*.json` relative to the test file, fail if the glob is
  empty, decode each with `protojson` (`DiscardUnknown` false), and validate with `ValidateRecommendation`.
  Also assert the four providers by file name and that one example has no resource and one has no
  `window_end`.
- [X] T031 [US5] Decide on a Standard conformance check per research R8: add none, and record in
  `research.md` R8 that the decision stands after implementation.
- [X] T032 [US5] Run `go test -v -run 'TestAnomaly|TestConformance' ./sdk/go/testing/`.

---

## Phase 8: Documentation

- [X] T033 [P] Create `docs/anomaly-action.md`: the arm and its fields, scope (resource or dimensions), the
  currency rule, the units rule, ongoing windows, what the SDK never computes, a nil-resource warning for
  hosts, validator rules and sentinels, the Go and TypeScript builders, and a link to `examples/anomaly/`.
  Use repo-relative links only.
- [X] T034 [P] Link it from `docs/README.md` and `README.md` (the same lists spec 609 updated), and add a short
  section to `sdk/go/pluginsdk/README.md` and the recommendations part of `docs/` or the plugin developer guide
  if one names the anomaly category (grep `ANOMALY` and `anomaly` first). Update `examples/README.md` with
  the `anomaly/` directory.
- [X] T035 [P] Edit `CLAUDE.md` by hand: add an "Anomaly Action Pattern (610-anomaly-action, issue 690)"
  section after the 609 sections (arm 23, rule in testing with pluginsdk delegating, call-site guard,
  resource relaxation provisional, scorer ignores it, mock rotation, no Standard check), one line in
  "Active Technologies", and one entry in "Recent Changes". Do the same in `AGENTS.md` and `GEMINI.md` only
  where they carry those sections (check with grep first).

---

## Phase 9: Polish and gates

- [X] T036 Benchmark A/B per research R6. Create a detached worktree of `origin/main` in `$SCRATCH`, build
  `main.test` and `branch.test` for `./sdk/go/pluginsdk` with `go test -c`, run
  `BenchmarkValidateRecommendation` interleaved with `-test.count 10 -test.benchmem`, and compare medians.
  Require 0 allocs/op and at most 10 percent slower. If it fails, apply the fallback in R6 and re-measure.
  Record the numbers in `research.md`. Remove the worktree with `git worktree remove` (never `--force`).
- [X] T037 Run `golangci-lint run ./...` (extended timeout) and fix every finding. List any `//nolint` with its
  reason.
- [X] T038 Run `make test`, `go test -v -tags=integration ./sdk/go/testing/`, and
  `go test -v -run TestConformance ./sdk/go/testing/`.
- [X] T039 Run `make lint-markdown`, `make lint-yaml`, and `make validate-npm`.
- [X] T040 Run `cd sdk/typescript && npm ci && npm run build`, `npx vitest run` in `packages/client`, and
  `npm run lint --workspaces --if-present`.
- [X] T041 Run `make generate` a final time and confirm `git diff` shows no generated change beyond T005.
- [X] T042 Write `PR_MESSAGE.md` (gitignored): header `feat(proto): carry anomaly details on ANOMALY
  recommendations` (72 characters or fewer), body lines at most 100, no body line starting with `#NNN` or
  `word:` followed by text, final line `Closes #690`. Validate with `cat PR_MESSAGE.md | npx commitlint`.
- [X] T043 Confirm no file contains a machine-specific absolute path, CRLF, or a missing final newline, and
  that `git status` shows only intended files. Do not stage.

---

## Dependencies and Execution Order

- Phase 1 then Phase 2 (blocks everything). Phase 3 is the MVP. Phases 4 to 6 build on T010 to T012 and run
  in order because they share `recommendation_anomaly.go` and `helpers.go`. Phase 7 needs Phase 3. Phase 8
  can start after Phase 3 and finish after Phase 7. Phase 9 is last.
- Parallel: T008, T009, T013, T014 together; T016 and T017; T020; T022, T024, T025; T027 and T029; T033 to T035.

## Implementation Strategy

MVP is Phase 2 plus Phase 3: the arm, the rule, and the builders. Then add dimension scope, window and value
rules, mock and examples, docs, and run the gates. Stop at T036 if the benchmark bound fails and apply the
fallback before continuing.

---

## Phase 10: Convergence

- [X] T044 Reword FR-017, User Story 5 acceptance scenario 1, and SC-005 in `spec.md` so "valid" for the mock
  anomalies means they pass the anomaly rule and, with savings zeroed, the full recommendation validator. The
  mock keeps the negative overspend savings that spec 040's conformance requires, and
  `ValidateRecommendationImpact` rejects them, so the code cannot meet the old wording per FR-017 (partial)
- [X] T045 Align `plan.md` R6 (in `research.md`) and the T012 description with the shipped guard: the arm check
  is folded into the existing focus-fields `if` (`rec.ActionDetail != nil ||`), and the resource check stays
  inline with a helper only for the nil case, per FR-019 (partial)
