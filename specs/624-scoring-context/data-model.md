# Data model: Scoring context and history discovery

## `ResourceRecommendationInfo.policy_evaluation` (field 11)

| State | Meaning |
| --- | --- |
| Unset | The host sent no policy context. |
| `Any` whose type URL is `type.googleapis.com/finfocus.v1.PolicyEvaluation` and whose value passes the existing policy rules | The scorer may read that evaluation. An empty outcome list means no rule applies. |
| Any other type URL, undecodable bytes, or an evaluation that fails the policy rules | The score request is invalid. |

Field 12 stays unused, noted in a comment, not `reserved`.

The wire type is `google.protobuf.Any` because `PolicyEvaluation` cannot move into this file.

## `RecommendationCategory`

| Name | Number |
| --- | --- |
| `RECOMMENDATION_CATEGORY_SUSTAINABILITY` | 6 |

Primary outcome is carbon, energy, or water. `RecommendationImpact` still holds money and the impact metrics. No new
`RecommendationActionType`. Summary rules treat it like every category other than anomaly.

## `ScorerInfo.valid_for` (field 7)

`google.protobuf.Duration`.

| State | Meaning |
| --- | --- |
| Unset | No hint. The host's maximum age is unchanged. |
| Zero | Do not reuse these scores. |
| Positive, well-formed | Suggested maximum age. The host may use a shorter age. |
| Negative, or nanos out of range, or sign mismatch | Invalid response. |

Not part of the score cache key. Field 8 stays unused, noted in a comment, not `reserved`.

## `PluginCapability`

| Name | Number | Legacy metadata | Manifest string | Inferred |
| --- | --- | --- | --- | --- |
| `PLUGIN_CAPABILITY_RECOMMENDATION_HISTORY` | 25 | `supports_recommendation_history` | `recommendation_history` | When `SupportsRecommendationHistory` returns true |

`maxValidCapability` is 25. `optionalCapabilities` is 17 because `RecommendationHistorySupport` is inferred.
The first invalid test value is 26. `RecommendationHistoryProvider` alone does not infer the capability.
`WithCapabilities` replaces the inferred list.
