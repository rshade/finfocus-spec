# Research: Scoring context and history discovery

## R1. How to attach `PolicyEvaluation` without a cycle

**Decision**: `ResourceRecommendationInfo.policy_evaluation` (field 11) is `google.protobuf.Any`. Helpers pack and
unpack only `type.googleapis.com/finfocus.v1.PolicyEvaluation`. The score request validator rejects any other type URL
and any evaluation that fails `ValidatePolicyEvaluation`.

**Rationale**: `policy_source.proto` imports `costsource.proto`. A direct field would import the other way. Moving the
message fails buf `FILE` even with `import public`, because the declaring file changes. `Any` adds a field without
moving the message and without a new dependency from `costsource.proto` on `policy_source.proto`.

**Alternatives considered**: Moving the message (buf `FILE` failure). Duplicating a scoring-only message (two contracts
drift). Leaving policy off the recommendation (the issue's first requirement is unmet).

## R2. What the request validator checks

**Decision**: When the attachment is set, check the type and the existing policy rules, and fail the whole request with
`InvalidArgument`. Leave lifecycle and vulnerability records envelope-only.

**Rationale**: The host built the attachment and can fix it before scoring. A wrong type is a programming error, like an
unknown `omitted_fields` path. A lifecycle comes from another plugin and may be partial; one bad entry must not fail
that batch. The difference is documented.

**Alternatives considered**: Envelope-only for policy too (a wrong type would be scored). Per-item errors for a wrong
type (the host's mistake would look like a scorer refusal).

## R3. Shape of `valid_for`

**Decision**: `google.protobuf.Duration` on `ScorerInfo` field 7. Nil is no hint. Zero is do not reuse. Negative or
`durationpb.CheckValid` failure is `ErrInvalidScoreResponse`. Not a cache-key part.

**Rationale**: The scoring doc describes the hint as a suggested age, not a version. Version and model are already key
parts. A duration matches "validity". A version string would duplicate `model` and plugin version.

**Alternatives considered**: A free-form version string. A timestamp of expiry (hosts in different zones would compare
clocks; a duration does not).

## R4. History capability inference

**Decision**: `PLUGIN_CAPABILITY_RECOMMENDATION_HISTORY` = 25 is valid and has legacy name
`supports_recommendation_history`. `inferCapabilities` adds it when the plugin implements
`RecommendationHistorySupport` and `SupportsRecommendationHistory` returns true. That interface embeds
`RecommendationHistoryProvider` and adds the bool method. `RecommendationHistoryProvider` alone does not add the
capability. `WithCapabilities` replaces the inferred list. Certification still uses `withCapability`.

**Rationale**: Constitution XII requires automatic discovery and permits an explicit override. Inferring
`RecommendationHistoryProvider` would advertise history for every plugin that embeds
`UnimplementedCostSourceServiceServer`, because that stub already has `GetRecommendationHistory` and the call still
returns Unimplemented. The extra method is absent from the stub, so embedding it is not a false positive. Existing
providers keep compiling and serving history without advertising capability 25. Historical carbon stays explicit:
its provider method matches the stub, and this correction does not add a carbon discovery method.

**Alternatives considered**: Keep the explicit-only exception (fails Constitution XII). Infer
`RecommendationHistoryProvider` directly (false advertisement on the documented stub-embedding shape, and the history
gate would then fail those plugins). Rename `GetRecommendationHistory` (breaks existing implementers).

## R5. Sustainability and the sample generator

**Decision**: Category value 6. The sample generator's category list stays five entries so anomaly indexes 4, 9, and 14
remain anomalies when fifteen recommendations are built.

**Rationale**: Those three positions are how the three anomaly shapes appear. Inserting a category shifts them.

**Alternatives considered**: Append sustainability and update every count test. Add a new action type (out of scope).
