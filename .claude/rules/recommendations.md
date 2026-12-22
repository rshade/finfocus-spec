---
paths:
  - "proto/finfocus/v1/costsource.proto"
  - "sdk/go/pluginsdk/{helpers,anomaly,impact_metrics,recommendation}*.go"
  - "sdk/go/testing/{recommendation,anomaly,mock_plugin}*.go"
  - "examples/{recommendations,anomaly}/**"
  - "docs/anomaly-action.md"
---

# Recommendations

## Recommendation Spot Fields Pattern (604-recommendation-spot-category, issue 663)

- `Recommendation.pricing_category` (20) and `spot_interruption_risk_score` (21) mean what the same-named
  fields mean on `GetProjectedCostResponse`: DYNAMIC is the spot signal, 0.0 is unknown, a non-zero score
  needs DYNAMIC, tolerance 1e-9 at zero, strict upper bound 1.0. There is no spot `RecommendationActionType`;
  `action_type` stays `MODIFY` or `MIGRATE`. Savings stay in `impact`; hosts annotate and never reorder by risk.
- The rule is `plugintesting.ValidateRecommendationSpot` (`sdk/go/testing/recommendation_spot.go`) with
  `ErrRecommendationSpotInvalidValue` and `ErrRecommendationSpotInvalidCategory`; `pluginsdk` aliases the
  sentinels. It cannot reuse `validateSpotRiskScore` (in `pluginsdk`, unreachable from `testing`).
  `TestRecommendationSpotEpsilonMatchesCostResponses` pins it to the cost-response validator.
- `ValidateRecommendation` calls `validateRecommendationFocusFields` only when the category is not UNSPECIFIED or the
  score is non-zero, and keeps the `fmt.Errorf` wrap in that helper. `BenchmarkValidateRecommendation` is the
  A/B guard (about 7.5 ns/op, 0 allocs/op on the unset path).
- `RPCCorrectness_GetRecommendationsSpot` (Standard) does not use `withCapability`: that wrapper probes an
  undeclared capability with an RPC, recommendations have no probe, and it would fail plugins that declare
  capabilities without recommendations. The check skips such plugins. It passes `Unimplemented` only when no
  capabilities are declared; declaring recommendations and answering `Unimplemented` fails (issue 668).
  It follows `next_page_token` (capped at 100 pages, stops on a repeated token) so later pages are checked too.
- The scorer request validator deliberately does not apply the rule (`TestScoreRequestIgnoresSpotPair`).
- `NewSpotRecommendation(id, risk)` builds a valid DYNAMIC recommendation; `GenerateSampleRecommendations` is
  unchanged so its count and rotation tests hold. `SpecVersion` is bumped by release-please, never by hand.
- `buf breaking` against a `git archive origin/main` of `proto` and `buf.yaml` passes; `make generate` changed
  only the proto and the two generated bindings.

## Anomaly Action Pattern (610-anomaly-action, issue 690)

- `Recommendation.anomaly = 23` (`AnomalyAction`, oneof arm). The issue said 22, but 22 became
  `target_license_model` in 609; oneof arms and fields share one number space, so check the whole message.
  Anomalies stay on `GetRecommendations`: no RPC, no capability.
- The rule is `plugintesting.ValidateRecommendationAnomaly(category, arm, hasResource)` (six `ErrAnomaly*`
  sentinels, `MaxAnomalyTextLength` 128). `pluginsdk` aliases them and `validateRecommendationAnomaly`
  (`anomaly.go`) wraps and also runs `validateMetadataMap` on `dimensions`. It is called behind
  `rec.ActionDetail != nil`; recommendations with no arm stay 0 allocs/op.
- A dimension-scoped anomaly has no resource, so `ValidateRecommendation` skips the resource-required check
  when the arm is present and lets the arm rule report scope. This was the provisional answer to an owner
  question; recommendations without the arm still need a resource.
- Nothing is computed or cross-checked: not the deviation, a drift, or agreement with `RecommendationImpact`.
  The scorer request validator ignores the arm (`TestScoreRequestIgnoresAnomalyArm`).
- The mock's anomalies rotate by ordinal: resource-scoped, dimension-scoped (no resource), ongoing.
  `defaultRecommendationCount` is 15 so all three appear.
  `NewAnomalyRecommendation` uses a placeholder resource `resource-1`.
- Overspend is a negative `estimated_savings` (issue 702). `ValidateRecommendation` accepts it only for
  ANOMALY; the public `ValidateRecommendationImpact` has no category and rejects it. Both reject NaN and
  ±Inf. `min_estimated_savings > 0` hides overspend anomalies.
- Summaries (issue 714) keep ANOMALY out of `total_estimated_savings` and the savings maps, and sum
  overspend magnitudes in `total_anomaly_overspend`. The one rule is
  `plugintesting.CalculateRecommendationSummary`; `pluginsdk` and `CalculateMockSummary` delegate.
- No Standard conformance check was added: anomaly data is vendor-specific and judging it would break the
  604 rule that checks never judge values.

## Recommendation Impact Metrics Pattern (611-recommendation-impact-metrics, issue 708)

- `RecommendationImpact.current_impact_metrics` (9) and `projected_impact_metrics` (10) reuse `ImpactMetric`.
  Units are exact: `gCO2e`, `kWh`, `L`. `CanonicalImpactMetricUnit` is the one switch for units and for valid
  kinds, so a new `MetricKind` value stays invalid until it gets a unit. Cost-result `impact_metrics` rules are
  unchanged.
- The rule is `plugintesting.ValidateRecommendationImpactMetrics` (`sdk/go/testing/recommendation_impact_metrics.go`);
  `pluginsdk/impact_metrics.go` aliases the five sentinels. Order: current list, then projected; per entry nil,
  kind, value, unit, duplicate. Duplicates use a `uint8` bit set, so valid lists stay 0 allocs/op.
- `ValidateRecommendationImpact` guards with `len(current) > 0 || len(projected) > 0` and calls the pointer helper
  `validateRecommendationImpactMetrics(impact)`. Passing both slices inline grew its frame from 64 to 72 bytes;
  the helper keeps it at 64. It returns the rule's error unwrapped: `ValidateRecommendation` adds
  the `recommendation.impact:` prefix.
- Conformance goes through `checkRecommendationFocusFields`, so `RPCCorrectness_GetRecommendationsSpot` covers it
  with no new check; its details now say "spot, license, and impact metric fields". The scorer request validator
  ignores the lists (`TestScoreRequestIgnoresImpactMetrics`). Nothing compares the lists with each other or with money.

## Recommendation History Discovery (624-scoring-context, issue 738)

- Constitution XII infers capability 25 from `RecommendationHistorySupport`. That interface embeds
  `RecommendationHistoryProvider` and adds `SupportsRecommendationHistory() bool`. `inferCapabilities`
  adds `PLUGIN_CAPABILITY_RECOMMENDATION_HISTORY` only when the method returns true.
- `RecommendationHistoryProvider` alone still serves `GetRecommendationHistory` and leaves the
  capability unset, so existing implementers stay source-compatible. A false return also leaves it unset
  and still serves the RPC.
- Embedding `UnimplementedCostSourceServiceServer` promotes `GetRecommendationHistory` and does not
  implement `RecommendationHistorySupport`, so it does not advertise history.
- `WithCapabilities` replaces the inferred list. Historical carbon stays explicit. `optionalCapabilities`
  was 17 here (now 18 after adding `CostEventSourceProvider` in 628-cost-event-source). This correction
  does not change proto: `enums.proto` still says capability 25 is never inferred.
