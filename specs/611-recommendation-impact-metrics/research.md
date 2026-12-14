# Research: Impact Metrics on Recommendation Impact

## R1. Where the rule lives

- **Decision**: `sdk/go/testing/recommendation_impact_metrics.go`, called by `pluginsdk` and by the
  conformance check.
- **Rationale**: `sdk/go/testing` cannot import `pluginsdk`, and conformance needs the rule. Specs 604
  (spot), 609 (license), and 610 (anomaly) put recommendation rules in `testing` for the same reason.
- **Alternatives**: A copy in each package (drifts); the rule in `pluginsdk` only (conformance cannot
  reach it).

## R2. Unit rule and kind validity

- **Decision**: Exact match against one canonical unit per kind: `gCO2e`, `kWh`, `L`. One switch,
  `CanonicalImpactMetricUnit`, defines both the units and the valid kinds.
- **Rationale**: The `MetricKind` comments already name these units and the mock emits them on cost
  results. Exact units mean a host never converts and the change per kind is a plain subtraction.
  Deriving kind validity from the same switch means a future kind cannot pass without a unit.
  `pluginsdk.IsValidMetricKind` is unreachable from `testing`.
- **Alternatives**: Accept scaled or case-variant units (`kgCO2e`, `Wh`): hosts would have to convert,
  and the issue asks for the cost-result units. Accept an empty unit as "canonical": two spellings of
  one value.

## R3. Allocation-free duplicate check

- **Decision**: A `uint8` bit set indexed by kind, reset per list.
- **Rationale**: Kinds are 1 to 3, so a bit set is exact and costs nothing; a map would allocate.
- **Alternatives**: Pairwise scan (fine, but more code than a bit set); `findDuplicate` (built for
  string keys over arbitrary lists).

## R4. Call site and performance

- **Decision**: In `ValidateRecommendationImpact`, after the currency and savings checks, call the rule
  only when `len(current) > 0 || len(projected) > 0`. The rule formats errors only on failure.
- **Rationale**: Every recommendation passes through this function. The 053, 557, and 604 notes show
  that a wrap or extra call on the always-taken path costs measurable time on the ~7 ns benchmark; two
  length checks are two loads and compares. A/B against `main` with prebuilt test binaries confirms it.
- **Alternatives**: Call unconditionally (pays a call on every recommendation); add the guard in
  `ValidateRecommendation` (the impact validator is also public and must enforce the rule itself).

## R5. Conformance

- **Decision**: Add the rule to `checkRecommendationFocusFields`, which
  `RPCCorrectness_GetRecommendationsSpot` already runs over every page of returned recommendations.
  Result details change from "Checked spot fields" to name spot, license, and impact metric fields.
- **Rationale**: One recommendation walk already exists with paging, caps, and the capability rules
  from issue 668. A second check would repeat that walk. The check name stays for compatibility.
- **Alternatives**: A new Standard check (duplicate RPC traffic and a new result row).

## R6. Helpers and fixtures

- **Decision**: `plugintesting.NewImpactMetric(kind, value)` with the canonical unit (wrapped by
  `pluginsdk.NewImpactMetric`), and `plugintesting.NewImpactMetricsRecommendation(id, current,
  projected)`. `GenerateSampleRecommendations` and the mock's generated recommendations are unchanged.
- **Rationale**: The mock already serves any `RecommendationsConfig.Recommendations`, so a builder is
  all tests need. Changing generators would shift counts and fixtures other tests pin (604 note).

## R7. Scorer request validator

- **Decision**: Unchanged; a test pins that a scoring request with invalid metrics still validates.
- **Rationale**: Same as 604 and 610: the scorer validator checks the envelope, and the scorer decides
  how to treat embedded data.

## R8. TypeScript

- **Decision**: Regenerated bindings and a vitest proto3-JSON round trip; no TS validator.
- **Rationale**: The TS client does not repeat Go validation rules (546 note); 604 shipped the same
  round-trip test.
