# Concept: Scoring context and history discovery

- **Slug**: scoring-context
- **Created**: 2026-12-14

## Options

### A. Typed Any, duration hint, explicit history capability (recommended)

Attach `google.protobuf.Any` as `ResourceRecommendationInfo.policy_evaluation` (field 11). Pack and unpack helpers
accept only `finfocus.v1.PolicyEvaluation`. The score request validator checks the type and the existing policy rules
when the field is set. Other message types and a failing evaluation fail the request with `InvalidArgument`. Lifecycle
and vulnerability records stay envelope-only.

Add `RECOMMENDATION_CATEGORY_SUSTAINABILITY` = 6. No new action type. Savings stay money. Impact metrics stay the
quantities. The sample recommendation rotation stays as it is so anomaly positions do not move.

Add `ScorerInfo.valid_for` (field 7) as `google.protobuf.Duration`. Unset means no hint. Zero means do not reuse.
Negative or ill-formed values fail response validation. The field is not a cache-key part.

Add `PLUGIN_CAPABILITY_RECOMMENDATION_HISTORY` = 25, legacy `supports_recommendation_history`, manifest value
`recommendation_history`. Do not infer it. Hosts set it with `WithCapabilities`. Standard history conformance uses the
same gate as historical carbon.

### B. Move `PolicyEvaluation` into `costsource.proto`

Gives a direct field type. Fails buf `FILE` because the message's declaring file changes. A public import does not avoid
that. Rejected.

### C. Duplicate a scoring-only policy message

Avoids the cycle and the move. Two messages drift. Hosts would translate every evaluation. Rejected.

### D. Infer history from `RecommendationHistoryProvider`

Every plugin that embeds the unimplemented server would advertise history and then fail the new certification check. The
carbon capability already documents this and stays explicit. Rejected.

## Appetite

One proto change, both SDKs, the history certification gate, and the docs that still say history has no capability and
that no cache hint exists. No new RPC.

## Trade-off

Callers see an `Any` on the wire instead of a generated `PolicyEvaluation` field. The helpers and the validator are what
make that safe. The alternative is a breaking file move.
