# Research: Scoring context and history discovery

- **Slug**: scoring-context
- **Created**: 2026-12-14

## Evidence in this repository

- `ResourceRecommendationInfo` ends at `vulnerabilities` (field 10). `support_lifecycle` (9) and `vulnerabilities` (10)
  are host-supplied scorer context. The score request validator checks the envelope only, so a malformed lifecycle or
  summary does not fail the batch (`sdk/go/testing/scoring.go`, `docs/recommendation-scoring.md`).
- `PolicyEvaluation` lives in `policy_source.proto`, which imports `costsource.proto`. `ResourceRecommendationInfo`
  lives in `costsource.proto`. Importing `policy_source.proto` from `costsource.proto` is a cycle. Moving the message
  changes its file and fails buf `FILE`. A public import does not keep the declaring file.
- `docs/recommendation-scoring.md` says the contract has no `valid_for` hint. The cache key already includes scorer
  name, model, models, calibration, and plugin version. The missing piece is a suggested maximum age when a backend can
  change without those fields changing. The same section says a hint would let the scorer suggest that age.
- `GetRecommendationHistory` already exists. `RecommendationHistoryProvider` matches the generated RPC method.
  `HistoricalCarbonProvider` documents the same shape and is not inferred, because embedding
  `UnimplementedCostSourceServiceServer` satisfies the interface. Spec 620 left history ungated until a history
  capability exists (`docs/conformance.md`).
- Capability 24 is `PLUGIN_CAPABILITY_POLICY_SOURCE`. Tests treat 25 as the first invalid value
  (`sdk/go/pluginsdk/conformance_test.go`, `parse_info_test.go`). Manifest and registry schemas list `policy_source` as
  the last protocol capability. `registry.AllPluginCapabilities` length is 38 (14 manifest strings plus 24 protocol
  values).
- Constitution principles I, III, V, and VI require proto-first changes, no scoring math in the spec, tests before the
  contract is considered done, and buf compatibility with no weakened checks. `google.protobuf.Any` is already used for
  forwarded status details. Limiting one field to a single message type is compatible with those principles.

## What this does not show

No production trace shows how often hosts re-score the same recommendation or how often they probe history. The issue
and the existing docs are the evidence. That is enough to specify the contract, not enough to claim a latency saving.
