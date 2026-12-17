# Tasks: Scoring context and history discovery

**Input**: Design documents from `specs/624-scoring-context/`

**Prerequisites**: plan.md, spec.md, research.md, data-model.md, contracts/

## Phase 1: Contract

- [X] T001 Add `RECOMMENDATION_CATEGORY_SUSTAINABILITY` = 6 and `policy_evaluation` = 11 on `ResourceRecommendationInfo`
      in `proto/finfocus/v1/costsource.proto` (FR-001, FR-002, FR-004)
- [X] T002 Add `PLUGIN_CAPABILITY_RECOMMENDATION_HISTORY` = 25 in `proto/finfocus/v1/enums.proto` (FR-007)
- [X] T003 Add `ScorerInfo.valid_for` = 7 in `proto/finfocus/v1/scoring.proto` (FR-005)
- [X] T004 Run `make generate` and do not hand-edit generated bindings

## Phase 2: User Story 1 — policy attachment (P1)

- [X] T005 Add pack, unpack, and validate helpers in `sdk/go/testing` and delegate them from `pluginsdk` (FR-002,
      FR-009)
- [X] T006 Reject a set attachment that has the wrong type or fails policy rules in
      `ValidateScoreRecommendationsRequest` (FR-003)
- [X] T007 Add `policy_context_accepted` and `policy_context_rejected` to scorer conformance (FR-001, FR-003)
- [X] T008 Add TypeScript pack, unpack, and the same type check (FR-009)

## Phase 3: User Story 2 — sustainability (P2)

- [X] T009 Accept the new category in recommendation validation tests without changing the sample rotation (FR-004)

## Phase 4: User Story 3 — cache hint (P2)

- [X] T010 Reject a negative or ill-formed `valid_for` in `ValidateScoreRecommendationsResponse` (FR-005)
- [X] T011 Document that the hint is not a cache-key part (FR-006)

## Phase 5: User Story 4 — history capability (P1)

- [X] T012 Register the legacy name, raise `maxValidCapability` to 25, and infer capability 25 from
      `RecommendationHistorySupport` when `SupportsRecommendationHistory` returns true (FR-007)
- [X] T013 Add `recommendation_history` to the manifest and registry schemas (FR-007)
- [X] T014 Gate `RPCCorrectness_GetRecommendationHistory` on the capability and teach the mock to serve history when
      configured (FR-008)

## Phase 6: Docs

- [X] T015 Update `docs/recommendation-scoring.md`, `docs/conformance.md`, the pluginsdk and testing READMEs, and
      `PR_MESSAGE.md` (FR-010)
