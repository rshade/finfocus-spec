# Implementation Plan: Anomaly Details on ANOMALY Recommendations

**Branch**: `610-anomaly-action` | **Date**: 2026-12-06 | **Spec**: [spec.md](spec.md)

**Input**: Feature specification from `specs/610-anomaly-action/spec.md`

## Summary

Add one message, `AnomalyAction`, and one `action_detail` arm, `anomaly = 23`, to `Recommendation`. The
rule that checks it lives in `sdk/go/testing` (`ValidateRecommendationAnomaly`), `pluginsdk` delegates from
`ValidateRecommendation` behind a call-site guard, and the wrap lives in a helper. A dimension-scoped
anomaly may omit `resource` (Owner question 1, option A, provisional). The mock plugin, the anomaly
conformance tests, a `NewAnomalyRecommendation` builder, a TypeScript builder, four provider examples with an
every-file test, and docs complete the change. No RPC, no capability.

## Technical Context

**Language/Version**: Go 1.27.1 (per go.mod), Protocol Buffers v3, TypeScript (SDK)

**Primary Dependencies**: google.golang.org/protobuf, google.golang.org/grpc, buf v1.32.1; no new
dependencies. `buf.gen.yaml` keeps `buf.build/connectrpc/go:v1.21.0`.

**Storage**: N/A (one oneof arm and one message; stateless validation)

**Testing**: `go test` with testify, bufconn harness, conformance, `buf lint` and `buf breaking`, vitest for
the TypeScript client, JSON examples loaded through protojson

**Target Platform**: Go and TypeScript SDKs for plugin and host authors

**Project Type**: Protocol specification repository with generated bindings and two SDKs

**Performance Goals**: `BenchmarkValidateRecommendation` (about 7.5 ns/op, 0 allocs/op on the unset path)
stays within 10 percent of `main` for a recommendation with no arm

**Constraints**: additive only (no renumbering, no `reserved`); advisory, nothing computed; no clock reads;
Go and TypeScript in one PR; `sdk/go/testing` cannot import `pluginsdk`; `make generate` changes only
`costsource.pb.go` and the TypeScript `costsource_pb.ts`, never the connect files

**Scale/Scope**: 1 message, 1 oneof arm, 6 sentinels, 1 rule, 1 builder per SDK, 4 examples

## Constitution Check

*GATE: Must pass before Phase 0 research. Re-checked after Phase 1 design: no change.*

| Principle | Check | Result |
| --- | --- | --- |
| I. Proto first | Proto and generated code change first; no schema change (no PricingSpec, no capability value) | Pass |
| II. Multi-provider | AWS, Azure, GCP, and Kubernetes examples; fields are provider-neutral free text and a dimensions map | Pass |
| III. Spec consumes | Every value is vendor-supplied. No deviation, percent drift, or difference is computed or cross-checked | Pass |
| IV. Separation | Display and mapping stay with core and plugins | Pass |
| V. Test first | Tasks write table tests, conformance, and examples tests before the proto-dependent code | Pass |
| VI. Backward compat | One new message and one new oneof arm; old payloads validate unchanged; `buf breaking` gates | Pass |
| VII. Documentation | New `docs/anomaly-action.md`, README and guide updates | Pass |
| VIII. Performance | Call-site guard; A/B benchmark against `main` (R6) | Pass, gated by R6 |
| IX. Validation | Structure-only rule with named sentinels | Pass |
| X. Established patterns | 604 spot rule and 609 license rule layout reused | Pass |
| XI. Headers | New source files carry the Apache 2.0 header | Pass |
| XII. Capability declaration | No new capability; anomalies ride the recommendations capability | Pass |
| XIII. SDK sync | Go and TypeScript builders and tests in one PR | Pass |
| XIV. Doc integrity | Docs touched by name below; markdown and drift checks run | Pass |

No violations, so Complexity Tracking is empty.

## Project Structure

### Documentation (this feature)

```text
specs/610-anomaly-action/
├── plan.md
├── research.md
├── data-model.md
├── quickstart.md
├── contracts/
│   ├── wire-contract.md      # proto additions, tag, rules
│   └── sdk-contract.md       # Go and TypeScript names and rules
├── checklists/requirements.md
└── tasks.md                  # created by /speckit-tasks
```

### Source Code (repository root)

```text
proto/finfocus/v1/
└── costsource.proto          # AnomalyAction, Recommendation.anomaly = 23, category and action comments

sdk/go/proto/                 # regenerated, never edited
sdk/typescript/packages/client/src/generated/   # regenerated, never edited
sdk/go/testing/
├── recommendation_anomaly.go       # ValidateRecommendationAnomaly, sentinels, NewAnomalyRecommendation
├── recommendation_anomaly_test.go  # table tests, allocation guard
├── mock_plugin.go                  # typed anomalies (resource, dimension, ongoing)
└── anomaly_conformance_test.go     # asserts the three anomalies and the rules
sdk/go/pluginsdk/
├── helpers.go                      # ValidateRecommendation guard + resource relaxation
├── anomaly.go                      # sentinel aliases, validateRecommendationAnomaly wrap, NewAnomalyRecommendation
└── anomaly_test.go                 # delegation, resource relaxation, every-file test for examples/anomaly/
sdk/typescript/packages/client/
├── src/builders/anomaly-action.ts  # AnomalyActionBuilder
├── src/index.ts                    # export
└── test/anomaly-action.test.ts
examples/anomaly/                   # aws, azure, gcp, kubernetes (+ ongoing, dimension-only cases)
examples/README.md                  # lists the new directory
docs/anomaly-action.md              # new guide; docs/README.md, README.md, pluginsdk README, CLAUDE.md, AGENTS.md
```

**Structure Decision**: Follow the 604 and 609 layout: rule in `sdk/go/testing`, delegation and wrap in
`pluginsdk`, one guide in `docs/`. Everything lives beside the recommendation code already there.

## Complexity Tracking

None.
