# Idea Intake: Scoring context and history discovery

- **Slug**: scoring-context
- **Created**: 2026-12-14
- **Source**: GitHub issue #738, pasted into this session (claim and spec number 624 already reserved)
- **Type**: new-capability

## Idea (as captured)

feat(proto): policy and sustainability scoring context, ScorerInfo cache hint, and recommendation history capability

Connect recently shipped specs 609, 611, and 613 into scoring and capability discovery:

1. Attach `PolicyEvaluation` (`proto/finfocus/v1/policy_source.proto`) to `ResourceRecommendationInfo` alongside
   `support_lifecycle(9)` and `vulnerabilities(10)`.
2. Add `RECOMMENDATION_CATEGORY_SUSTAINABILITY`.
3. Add optional cache validity/version hint (`valid_for`) to `ScorerInfo` (`proto/finfocus/v1/scoring.proto`, documented
   in `docs/recommendation-scoring.md`).
4. Add `PLUGIN_CAPABILITY_RECOMMENDATION_HISTORY` (`25`) so hosts discover `GetRecommendationHistory` via
   `GetPluginInfo`.
5. Full Go + TypeScript SDK parity, conformance tests, and docs.

Boundary check in `CONTEXT.md` is OK: context passing and capability metadata only; scoring math stays in scorer
plugins. `PolicyEvaluation` stays in `policy_source.proto` because that file imports `costsource.proto`. Moving the
message fails buf `FILE` even with a public import. Avoid the cycle without weakening buf checks, for example with
`google.protobuf.Any` limited to the existing `PolicyEvaluation`, plus typed pack and unpack helpers. Update the history
conformance from #736 for capability 25. Include all four features.

## Restated

Hosts should be able to pass an existing policy evaluation into scoring, classify a recommendation as sustainability,
read a scorer's suggested cache lifetime, and discover which plugins serve recommendation history.

## Origin & Context

- **Raised by**: issue #738 on the finfocus-spec roadmap (`roadmap/future`)
- **Trigger**: specs 609, 611, and 613 shipped lifecycle, impact metrics, and policy outcomes, and scoring plus history
  discovery do not carry them yet

## First-Glance Unknowns

- [NEEDS CLARIFICATION: how to attach `PolicyEvaluation` without a proto import cycle or a buf `FILE` break]
- [NEEDS CLARIFICATION: whether `valid_for` is a duration, a version string, or both]
- [NEEDS CLARIFICATION: whether history capability 25 is inferred or declared, given the unimplemented server already
  has the RPC method]
