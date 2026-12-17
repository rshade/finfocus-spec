# Implementation Plan: Scoring context and history discovery

**Branch**: `624-scoring-context` | **Date**: 2026-12-14 | **Spec**: [spec.md](spec.md)

**Input**: Feature specification from `specs/624-scoring-context/spec.md`

## Summary

Attach a host's existing policy evaluation to scoring context, add a sustainability recommendation category, let a
scorer suggest a cache lifetime, and advertise recommendation history as capability 25. The policy message stays where
it is. The attachment is a `google.protobuf.Any` limited to that message. History is inferred from an optional
Go interface when that interface reports that the plugin serves it.

## History discovery

Constitution XII requires automatic capability discovery and permits an explicit override. Inferring
`PLUGIN_CAPABILITY_RECOMMENDATION_HISTORY` from `RecommendationHistoryProvider` would false-advertise history:
the provider method is `GetRecommendationHistory`, and the generated `UnimplementedCostSourceServiceServer`
already implements it. A plugin that embeds that stub satisfies `RecommendationHistoryProvider` while the call
still returns Unimplemented.

Discovery therefore uses `RecommendationHistorySupport`, which embeds `RecommendationHistoryProvider` and adds
`SupportsRecommendationHistory() bool`. `inferCapabilities` adds capability 25 only when the plugin implements
that interface and the method returns true. `RecommendationHistoryProvider` alone still serves the RPC and
leaves the capability unset, so existing implementers stay source-compatible. The generated stub does not
implement `RecommendationHistorySupport`. `WithCapabilities` still replaces the inferred list. Historical
carbon stays explicit: `HistoricalCarbonProvider` matches the stub's `GetCarbonEmissions`, and this correction
does not change that.

This correction does not change proto. The enum comment still says capability 25 is never inferred. The Go SDK
and the history docs are the discovery rule.

## Technical Context

**Language/Version**: Go 1.27.1 and TypeScript (protobuf-es v2, vitest), as pinned in the repo

**Primary Dependencies**: existing protobuf bindings, `google.protobuf.Any`, `google.protobuf.Duration`

**Storage**: N/A

**Testing**: `go test` on `sdk/go/testing` and `sdk/go/pluginsdk`; vitest on the client policy-context tests when
dependencies are installed

**Target Platform**: Plugin SDK library (Linux CI)

**Project Type**: Proto contract and two SDKs

**Performance Goals**: A score request with no policy attachment keeps the current validator allocation. The type check
runs only when the attachment is set. A response with no cache hint adds one nil check.

**Constraints**: Do not change proto and do not hand-edit generated code. Do not weaken buf breaking checks.
Do not move `PolicyEvaluation`. Infer capability 25 only from `RecommendationHistorySupport` when
`SupportsRecommendationHistory` returns true. Keep `WithCapabilities` as a full replacement for inference.

**Scale/Scope**: Two proto messages, one category, one capability, helpers in both SDKs, the history certification gate,
and the docs that still describe the old gaps

## Constitution Check

*GATE: Must pass before Phase 0 research. Re-check after Phase 1 design.*

| Gate | Result |
| --- | --- |
| I. Proto first | Pass. Fields and enums land in proto before SDK code. Generated files come from `make generate`. |
| III. Spec does not calculate | Pass. No score is computed from policy or from the cache hint. Sustainability quantities stay on impact metrics. |
| V. Test first | Pass. History certification, pack and unpack, and validator cases define the contract behavior. |
| VI. Buf compatibility | Pass. New fields and enum values only. The policy message is not moved, so `FILE` stays clean. |
| VIII. Performance | Pass. The common score-request path does not unpack an attachment that is unset. History inference is one type assertion and, when the interface matches, one bool call at server construction. |
| XII. Automatic capability declaration | Pass. `RecommendationHistorySupport` is discovered by interface. `SupportsRecommendationHistory` returning true adds capability 25. `WithCapabilities` remains the explicit override. The unimplemented server does not implement the interface. |

## Project Structure

### Documentation (this feature)

```text
specs/624-scoring-context/
├── plan.md
├── research.md
├── data-model.md
├── quickstart.md
├── contracts/scoring-context.md
├── checklists/requirements.md
└── tasks.md
```

### Source Code (repository root)

```text
proto/finfocus/v1/costsource.proto      # category, policy attachment, capability is in enums.proto
proto/finfocus/v1/enums.proto           # PLUGIN_CAPABILITY_RECOMMENDATION_HISTORY = 25
proto/finfocus/v1/scoring.proto         # ScorerInfo.valid_for
sdk/go/testing/                         # validators, mock, history and scorer conformance
sdk/go/pluginsdk/                       # delegated helpers, capability bounds, docs
sdk/typescript/packages/client/         # pack, unpack, cache-hint reader
schemas/plugin_manifest.schema.json
schemas/plugin_registry.schema.json
docs/recommendation-scoring.md
docs/conformance.md
```

## Agent context

The recent-changes note in `CLAUDE.md`, `AGENTS.md`, and `GEMINI.md` records this discovery rule:

624-scoring-context attaches a host policy evaluation to scoring context as an Any limited to PolicyEvaluation, adds
RECOMMENDATION_CATEGORY_SUSTAINABILITY, ScorerInfo.valid_for, and PLUGIN_CAPABILITY_RECOMMENDATION_HISTORY (25).
Capability 25 is inferred when RecommendationHistorySupport.SupportsRecommendationHistory returns true.
WithCapabilities replaces that inference. The generated unimplemented server does not advertise it (issue 738).

## Complexity Tracking

No constitution violation.
