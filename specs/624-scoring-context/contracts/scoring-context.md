# Contract: Scoring context and history discovery

## Policy attachment

- Field: `ResourceRecommendationInfo.policy_evaluation` = 11, `google.protobuf.Any`.
- Allowed type URL: `type.googleapis.com/finfocus.v1.PolicyEvaluation`.
- Go: `PackPolicyEvaluation`, `UnpackPolicyEvaluation`, `ValidatePackedPolicyEvaluation` in `sdk/go/testing`, delegated
  from `pluginsdk`.
- TypeScript: `packPolicyEvaluation`, `unpackPolicyEvaluation`, `packedPolicyEvaluationError` in the client package.
- `ValidateScoreRecommendationsRequest` calls the packed-policy check only when the field is set. Errors wrap
  `ErrInvalidScoreRequest`, use `InvalidArgument`, and name `recommendations[i].resource.policy_evaluation`.
- Hosts that withhold the field list `resource.policy_evaluation` in `omitted_fields`.

## Sustainability

- `RECOMMENDATION_CATEGORY_SUSTAINABILITY` = 6.
- `ValidateRecommendation` accepts it whenever category is specified, which it already does for every known non-zero
  category.
- `CalculateRecommendationSummary` is unchanged. Sustainability is not anomaly, so its money savings count.

## Cache hint

- `ScorerInfo.valid_for` = 7, `google.protobuf.Duration`.
- `ValidateScoreRecommendationsResponse` rejects a negative or ill-formed hint through `ErrInvalidScoreResponse`.
- The cache-key table in `docs/recommendation-scoring.md` does not gain this field. The prose says hosts may use it as
  the suggested maximum age.

## History capability

- `PLUGIN_CAPABILITY_RECOMMENDATION_HISTORY` = 25.
- Legacy key `supports_recommendation_history`. Manifest and registry enums include `recommendation_history`.
- `IsValidCapability` accepts 25. `inferCapabilities` appends 25 when the plugin implements
  `RecommendationHistorySupport` and `SupportsRecommendationHistory` returns true. That interface embeds
  `RecommendationHistoryProvider`. The provider interface alone does not append 25. An embedded
  `UnimplementedCostSourceServiceServer` does not implement the discovery interface.
- `WithCapabilities` replaces the inferred list.
- `RPCCorrectness_GetRecommendationHistory` is wrapped with `withCapability`. `checkUnsupportedCapability` calls
  `GetRecommendationHistory`. The check's own `Unimplemented` path uses `optionalUnimplemented`.
- `MockPlugin.RecommendationHistory`, when non-nil, is the history response. Nil keeps `Unimplemented`.

## Conformance scenarios added

- `policy_context_accepted`: one recommendation carrying a packed passing evaluation is answered.
- `policy_context_rejected`: a wrong type URL, and a `FAIL` without severity, each return `InvalidArgument`.

Scorer conformance stays model-agnostic. It does not read score values.
