---
paths:
  - "proto/finfocus/v1/scoring.proto"
  - "sdk/go/testing/scor*.go"
  - "sdk/go/pluginsdk/scorer*.go"
  - "docs/recommendation-scoring.md"
---

# Recommendation Scoring

## Recommendation Scorer Pattern (556-recommendation-scoring)

- `RecommendationScorerService` (`scoring.proto`) maps to `PLUGIN_CAPABILITY_RECOMMENDATION_SCORING = 18`
  (legacy `supports_recommendation_scoring`). The issue text said 17, but 17 is `INVOICE_DATA`.
- `RecommendationScorerProvider` is a field on `optionalServices` (`scorer`), with adapters in
  `pluginsdk/scorer.go`. Rules live in `sdk/go/testing/scoring.go`; `pluginsdk` delegates.
- `ValidateScoreRecommendationsRequest(req, maxBatchSize)` (0 means no limit) returns InvalidArgument
  errors; `ValidateScoreRecommendationsResponse` checks alignment, ranges, signal support, and that a
  duplicate group has at least two members. The SDK does not cap `max_batch_size`.
- `MockRecommendationScorer` (fixed rules) and `RunScorerConformance` are model-agnostic; they never
  check score values. Scenario funcs are named `scorerCheck*` to avoid clashing with allocator ones.
- Trust rules and threshold guidance (non-normative, synthetic data) are in `docs/recommendation-scoring.md`.
- Score caching (issue 581) is docs-only. The key table in `docs/recommendation-scoring.md` is the authority; it
  includes `identifier_mode`, `omitted_fields`, and every `models` entry. `ScorerInfo.valid_for` (7) is a reuse hint,
  never a key part, and a negative value is invalid.

## Scorer Advertised Limits Pattern (591-scorer-advertised-limits)

- A scorer publishes its limit and signals through `GetPluginInfo` metadata keys `scorer_max_batch_size`
  and `scorer_supported_signals` (lowercase names, no `SCORE_SIGNAL_` prefix), set with
  `pluginsdk.WithScorerLimits`. No proto field was added; response fields stay authoritative.
  `PluginInfo.Validate` rejects a malformed pair via `ParseScorerLimits`.
- The oversize-batch error keeps `InvalidArgument` (existing hosts keep working) and gains a
  `google.rpc.ErrorInfo` detail, reason `BATCH_TOO_LARGE`; test it with `IsBatchTooLarge`, which also reads a raw
  `*connect.Error` (`grpcconv.StatusFromConnect`, shared with `Client`; `status.FromError` alone misses it). `toConnectError`
  now copies status details onto the `connect.Error`.
- Helpers live in `sdk/go/testing/scorer_limits.go` (import cycle); `pluginsdk/scorer.go` delegates.
  `RunScorerConformance` adds `advertised_limits` only for impls with `AdvertisedScorerMetadata()`.
- `sdk/typescript` needs `npm ci` in a fresh worktree before the client tests run.

## Scorer Session Pattern (592-cross-batch-scoring-groups)

- `ScoreRecommendationsRequest.session_id` (4) and the response echo (5) let the batches of one host
  operation share duplicate group ids and pseudonym tokens. Empty means no session and unchanged rules.
  The scorer derives `duplicate_group_id` from `session_id` and its duplicate key and stores nothing.
- With a session the echo must match, and a response may hold a lone group member; a declined session
  (empty echo) keeps the two-member rule. `isValidSessionID` is 1 to 128 printable ASCII.
- Session conformance scenarios (`session_echo`, `session_across_batches`, `session_isolation`) live in
  `sdk/go/testing/scorer_session.go` and pass for a scorer that declines sessions or does not group the pair.
- Cached items left out of every batch are never grouped; this is documented, not a field.

## Multi-Call Scorer Pattern (589-scorer-multi-call)

- `ScorerInfo.provider_request_ids` (5) and `models` (6) are new; `provider_request_id` (4) is deprecated
  and still set by the mock (with a targeted `//nolint:staticcheck`). `model` must equal `models[0]`, and
  `models` joins the score cache key; request ids never do.
- Scorers must not set `ResourceError.resource_type_unsupported` on per-item errors. The
  `unscorable_item` conformance scenario is the only one that elicits a per-item error, so it is what
  catches that flag.

## Scorer Omitted Fields Pattern (593-omitted-fields)

- `ScoreRecommendationsRequest.omitted_fields` (field 5) names `Recommendation` paths the host cleared by
  policy. Field 4 is `session_id`; `omitted_fields` is field 5 on the request only (the response's field 5 is
  the `session_id` echo). Paths are dot-separated
  proto field names (`resource.tags`, `kubernetes.cluster_id`); the `action_detail` oneof name is accepted;
  map and scalar fields end a path. At most 64 unique entries of 1-128 bytes.
- The rule lives in `validateOmittedFields` (`sdk/go/testing/scoring.go`), guarded by `len() > 0` at the
  call site; it resolves paths with `protoreflect`, so a new `Recommendation` field needs no list update.
- Conformance stays model-agnostic: `omitted_fields_accepted` / `omitted_fields_rejected` check structure
  and `InvalidArgument`, never score values. The mock proves the rule in its own tests.
