# Implementation Plan: Scoring context and history discovery

**Branch**: `624-scoring-context` | **Date**: 2026-12-14 | **Spec**: [spec.md](spec.md)

**Input**: Feature specification from `specs/624-scoring-context/spec.md`

## Summary

Attach a host's existing policy evaluation to scoring context, add a sustainability recommendation category, let a
scorer suggest a cache lifetime, and advertise recommendation history as capability 25. The policy message stays where
it is. The attachment is a `google.protobuf.Any` limited to that message. History is declared, not inferred.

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

**Constraints**: Proto first, then `make generate`. Do not hand-edit generated code. Do not weaken buf breaking checks.
Do not move `PolicyEvaluation`. Do not infer capability 25. Do not edit `CLAUDE.md`, `AGENTS.md`, or `GEMINI.md`.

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
| VIII. Performance | Pass. The common score-request path does not unpack an attachment that is unset. |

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

`CLAUDE.md`, `AGENTS.md`, and `GEMINI.md` are not edited here. The coordinator applies the recent-changes note after
review. Suggested text:

624-scoring-context attaches a host policy evaluation to scoring context as an Any limited to PolicyEvaluation, adds
RECOMMENDATION_CATEGORY_SUSTAINABILITY, ScorerInfo.valid_for, and PLUGIN_CAPABILITY_RECOMMENDATION_HISTORY (25, not
inferred). History certification follows that capability (issue 738).

## Complexity Tracking

No constitution violation.
