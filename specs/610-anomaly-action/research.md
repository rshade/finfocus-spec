# Research: Anomaly Details on ANOMALY Recommendations

All unknowns from the spec are settled here. Tags were read from `origin/main` (`17b6683`) on 2026-12-06.

## R1. Field tag

- **Decision**: `Recommendation.anomaly = 23`.
- **Rationale**: Read with `awk '/^message Recommendation \{/,/^}/'` on `proto/finfocus/v1/costsource.proto`.
  Oneof arms and ordinary fields share one number space. Arms are 5 to 9. The highest field is
  `target_license_model = 22` (spec 609, PR 697). A search of the message for `23`, `held`, and `reserved`
  finds nothing, so 23 is free and not held by a comment. The issue's "22 is the next free number" predates
  PR 697 and is out of date.
- **Alternatives considered**: Reusing 22: impossible, taken. Skipping to a higher number: no reason to.
- **Re-check**: Re-read at implementation time. Other proto work may land first.

## R2. Message placement and shape

- **Decision**: `AnomalyAction` goes in `costsource.proto` beside the other action messages
  (`RightsizeAction` to `ModifyAction`), with the 11 fields and comments from the issue. No new enum:
  `deviation_unit`, `detection_method`, `anomaly_type`, and `metric` are free text because vendors differ.
- **Rationale**: Matches every other arm. A fixed enum would break on the first vendor value it lacked.
- **Alternatives considered**: A currency field on the arm (rejected: duplicates
  `RecommendationImpact.currency` and invites disagreement). An enum for the unit (rejected: free text, with
  the three examples in the comment).

## R3. Resource requirement

- **Decision (provisional, Owner question 1)**: `ValidateRecommendation` requires `resource` today. When the
  `anomaly` arm is set and `dimensions` is non-empty, `resource` may be absent; a present resource is
  validated as before. The relaxation sits inside the existing `GetResource() == nil` branch, so a
  recommendation that has a resource pays nothing.
- **Rationale**: The issue's scope rule (resource or a dimension) is unsatisfiable otherwise.
- **Alternatives considered**: Placeholder resource (option B): rejected as dishonest and decorative.
  A host consuming recommendations must already use nil-safe getters.
- **Nil-safety check**: Every recommendation reader in `sdk/go/pluginsdk/helpers.go` (filters) and
  `sdk/go/testing/mock_plugin.go` (filters, summary) already goes through `GetResource()` getters and tests
  nil, so a nil resource does not panic them (verified 2026-12-06 by grep).
- **Risk**: A host that dereferences `Resource` without a nil check panics on a dimension-scoped anomaly.
  Documented in the guide; Go getters and TypeScript optional access are safe.

## R4. The rule and where it lives

- **Decision**: `plugintesting.ValidateRecommendationAnomaly(category, anomaly, hasResource)` checks, in
  order: category is ANOMALY; window start set and well formed; window end (when set) well formed and after
  start; expected, observed finite and non-negative; deviation finite; the four strings at most 128 bytes;
  scope (`hasResource` or a dimensions entry). `pluginsdk` aliases the sentinels, and
  `validateRecommendationAnomaly` wraps with `recommendation %q:` and also runs `validateMetadataMap` on
  `dimensions` (the cap rules and sentinels already live in `pluginsdk`).
- **Rationale**: The 604 and 609 layout. `sdk/go/testing` cannot import `pluginsdk`, and the metadata rule
  lives in `pluginsdk`, so the dimension entry caps run on the `pluginsdk` side. The testing rule checks only
  that the map is non-empty when scope depends on it.
- **Sentinels**: `ErrAnomalyWindowStartRequired`, `ErrAnomalyWindowOrder`, `ErrAnomalyInvalidValue`,
  `ErrAnomalyScopeRequired`, `ErrAnomalyCategory`, `ErrAnomalyFieldTooLong`. Errors name the field
  (`anomaly.window_start`, `anomaly.expected_cost`, and so on).
- **Alternatives considered**: One sentinel for all (rejected: tests and hosts match on cause).

## R5. Action type and category interplay

- **Decision**: The arm is valid with any non-unspecified action type. ANOMALY without the arm stays valid.
- **Rationale**: The existing comment says other action types are valid but discouraged; the issue lists five
  rules and none constrains action type. A rule on `INVESTIGATE` would break the comment's own allowance.
- **Alternatives considered**: Requiring INVESTIGATE (rejected, contradicts the comment).

## R6. Hot-path benchmark A/B

- **Decision**: Fold `rec.ActionDetail != nil ||` into the existing focus-fields guard, whose helper now also
  calls `validateRecommendationAnomaly` (which tests `GetAnomaly()` and the category). The resource check
  stays inline; a helper runs only when the resource is nil. Measure
  `BenchmarkValidateRecommendation` (about 7.5 ns/op, 0 allocs/op) A/B against an `origin/main` worktree.
- **Method**: Create a detached worktree of `origin/main`. Build both test binaries with
  `go test -c -o <dir>/main.test ./sdk/go/pluginsdk` and `-o <dir>/branch.test`. Run them alternately with
  `-test.run '^$' -test.bench BenchmarkValidateRecommendation -test.benchmem -test.count 10`, interleaved
  (A, B, A, B), because sequential runs on a loaded box drift 20 percent or more. Compare medians. Pass
  when the branch is within 10 percent and at 0 allocs/op.
- **Fallback if the guard costs more**: Merge the arm check into the existing focus-fields `if` by testing
  `rec.GetAnomaly() != nil` there, or compare `rec.GetCategory()` first. An `if false` variant separates
  layout shift from code cost (604, 586 findings).
- **Alternatives considered**: Calling the helper unconditionally (rejected: adds a call to every rec).

## R7. Scorer

- **Decision**: The scorer request validator does not apply the rule. A test sends a recommendation whose
  arm is malformed (no window start) and expects the request to validate, as `TestScoreRequestIgnoresSpotPair`
  does for the spot pair. `ResourceRecommendationInfo` is unchanged; the scorer's resource info is built from
  the recommendation's resource, which a dimension-scoped anomaly lacks. The test confirms how the scorer
  request treats a missing resource (see tasks).
- **Rationale**: One failing entry never fails a batch.

## R8. Mock plugin, builder, and conformance

- **Decision**: The mock's existing anomaly recommendations gain typed arms and three new cases: resource
  scoped, dimension scoped (no resource), and ongoing (no `window_end`). `NewAnomalyRecommendation(id,
  windowStart, currency)` in `sdk/go/testing` builds a valid INVESTIGATE recommendation with the placeholder
  resource `resource-1` (documented, as `NewSpotRecommendation` does); `pluginsdk` delegates. No new
  Standard conformance check unless a check can follow the 604 pattern without judging values; the existing
  `anomaly_conformance_test.go` asserts the three cases instead. A Standard check was considered and
  dropped: anomaly data is vendor-specific and the existing category filter test already exercises the RPC.
- **Alternatives considered**: A new Standard check (rejected for the reason above).

## R9. Examples

- **Decision**: `examples/anomaly/` holds one `Recommendation` JSON (protojson) per provider: AWS (service
  and account dimensions, no resource), Azure (resource scoped), GCP (project and SKU dimensions with an
  ongoing window), Kubernetes (namespace dimensions and a workload resource). An every-file test globs the
  directory, decodes with protojson, and runs `ValidateRecommendation`. A directory with no file fails.
- **Rationale**: Constitution II; spec 609's `support-lifecycle` examples test.

## R10. TypeScript

- **Decision**: `AnomalyActionBuilder` in `src/builders/anomaly-action.ts` (clones inputs, does not validate,
  copies dimensions), exported from `index.ts`, with a vitest file. It does not repeat the Go rules.
- **Rationale**: Matches `SupportLifecycleBuilder`. Parity is on construction, not validation.

## R11. Docs

- **Decision**: New `docs/anomaly-action.md`; link from `docs/README.md` and `README.md`; the SDK guide
  (`sdk/go/pluginsdk/README.md`) and `PLUGIN_DEVELOPER_GUIDE` section on recommendations (if present) name the
  arm; update the proto comments on `RECOMMENDATION_CATEGORY_ANOMALY` and `RECOMMENDATION_ACTION_TYPE_INVESTIGATE`.
  CLAUDE.md gets a pattern section, a Recent Changes entry, and an Active Technologies entry, by hand
  (`update-agent-context.sh` mangles it). AGENTS.md and GEMINI.md follow only where they carry those sections.

## Implementation results (2026-12-06)

- **R6 numbers**: `BenchmarkValidateRecommendation`, 15 interleaved runs of prebuilt test binaries, median of
  `main` 7.80 ns/op and of the branch 8.00 ns/op (+2.6 percent; minimums 7.60 and 7.66), 0 allocs/op on both.
  A first design (a separate `ActionDetail` guard plus a non-inlined resource helper) measured +12 percent and
  was rejected. The shipped design folds `rec.ActionDetail != nil` into the existing focus-fields guard and
  keeps the resource check inline, calling a helper only when the resource is nil.
- **R7**: The scorer request validator accepts a recommendation with a malformed arm and with no resource
  (`TestScoreRequestIgnoresAnomalyArm`, both cases).
- **R8**: The mock rotates anomaly kinds by ordinal (category index divided by the category count). Twelve
  default samples held only two anomalies, so `defaultRecommendationCount` is now 15. The mock's existing
  overspend savings are negative, which `ValidateRecommendationImpact` rejects; the conformance test runs the
  anomaly rule on the original and the full validator on a copy with the savings zeroed. No Standard
  conformance check was added.
- **Existing test changed**: `TestGetRecommendations_BasicRequest` required a resource on every
  recommendation; it now allows none when the arm carries dimensions.
