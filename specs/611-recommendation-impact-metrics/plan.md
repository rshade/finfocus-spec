# Implementation Plan: Impact Metrics on Recommendation Impact

**Branch**: `611-recommendation-impact-metrics` | **Date**: 2026-12-13 | **Spec**: [spec.md](./spec.md)

**Input**: Feature specification from `specs/611-recommendation-impact-metrics/spec.md`

## Summary

Add `repeated ImpactMetric current_impact_metrics = 9` and `projected_impact_metrics = 10` to
`RecommendationImpact`, mirroring `current_cost` and `projected_cost` over `projection_period`. One
shared rule, `plugintesting.ValidateRecommendationImpactMetrics`, checks each entry (present, known
kind, finite non-negative value, the kind's canonical unit, one entry per kind per list).
`pluginsdk.ValidateRecommendationImpact` calls it behind a length guard, and the conformance
recommendation check applies it to returned recommendations. Helpers build canonical metrics and a
metric-bearing recommendation. The TypeScript bindings are regenerated and covered by a round-trip
test. Docs land in the developer guide and both Go SDK READMEs.

## Technical Context

**Language/Version**: Go 1.27.1 (go.mod), Protocol Buffers v3 via buf 1.32.1, TypeScript (client SDK)

**Primary Dependencies**: google.golang.org/protobuf, google.golang.org/grpc, @bufbuild/protobuf v2;
no new dependencies

**Storage**: N/A (stateless wire contract and validation)

**Testing**: `go test` with testify, the bufconn harness and conformance suite in `sdk/go/testing`,
vitest for the TypeScript client

**Target Platform**: Go and TypeScript SDK libraries consumed by plugins and hosts

**Project Type**: Library (proto contract plus SDKs)

**Performance Goals**: `ValidateRecommendation` with neither list set: no new allocations and no
measurable change on `BenchmarkValidateRecommendation`; the rule itself is 0 allocs/op on valid input

**Constraints**: Additive only (`buf breaking` passes); generated code is never hand-edited;
`sdk/go/testing` cannot import `pluginsdk`

**Scale/Scope**: Two proto fields, one rule file, two call sites (SDK validator and conformance), two
helpers, docs

## Constitution Check

*GATE: Passed before research; re-checked after design (unchanged).*

| Principle | Status | Note |
|-----------|--------|------|
| I. Proto-first | Pass | Fields land in `costsource.proto`; Go and TS code regenerated, never edited |
| II. Multi-provider consistency | Pass | Metric kinds and units are provider-neutral; no provider data |
| III. Consume, don't calculate | Pass | Values are plugin-supplied; no delta is computed or cross-checked |
| IV. Separation of concerns | Pass | Filling (aws-public) and display (core) stay out of scope |
| V. Test-first | Pass | Tasks write failing rule, call-site, conformance, and round-trip tests before the proto change |
| VI. Backward compatibility | Pass | Additive fields 9 and 10; empty lists keep old plugins valid; `buf breaking` gate |
| VII. Documentation | Pass | Same-PR updates to developer guide, both Go SDK READMEs, proto comments |
| VIII. Performance | Pass | Length-guarded call site, 0-alloc rule, benchmark A/B against `main` |
| IX. Observability and validation | Pass | Five named sentinels; messages name list and index |
| X. Established patterns | Pass | Mirrors 604 and 609: rule in `testing`, aliases and wrappers in `pluginsdk` |
| XI. Copyright headers | Pass | New Go and TS test files carry the Apache 2.0 header where the package does |
| XII. Capability declaration | Pass | No new capability; recommendations reuse `PLUGIN_CAPABILITY_RECOMMENDATIONS` |
| XIII. SDK synchronization | Pass | `make generate` regenerates TS; a vitest round-trip covers it |
| XIV. Documentation integrity | Pass | README snippets use exported names; godoc on every new export |

No violations, so Complexity Tracking is empty.

## Design Decisions

Full reasoning is in [research.md](./research.md).

1. **One rule in `sdk/go/testing`** (`recommendation_impact_metrics.go`):
   `ValidateRecommendationImpactMetrics(current, projected []*pbc.ImpactMetric) error` with sentinels
   `ErrRecommendationImpactMetricNil`, `...InvalidKind`, `...InvalidValue`, `...InvalidUnit`, and
   `...DuplicateKind`. `pluginsdk` aliases all five. Check order per entry: nil, kind, value, unit,
   duplicate; `current` before `projected`. Errors read `<list>[<i>]: <sentinel>: got ...`.
2. **Canonical units** come from one switch, `CanonicalImpactMetricUnit(kind) string`: `gCO2e`, `kWh`,
   `L`, and `""` for any other kind. The kind check is "canonical unit is non-empty", so a new
   `MetricKind` value stays invalid until it gets a unit (R2).
3. **Duplicate check** uses a bit set over the three kinds, so the valid path never allocates (R3).
4. **Guarded call site.** `ValidateRecommendationImpact` calls the rule only when either list is
   non-empty, after the money checks. Recommendations without metrics stay on the old path (R4).
5. **Conformance.** `checkRecommendationFocusFields` adds the rule, so the existing Standard check
   `RPCCorrectness_GetRecommendationsSpot` covers it; its result details name all three field groups.
   The misplaced doc comment for `testGetRecommendationsSpot` moves to its function (R5).
6. **Helpers.** `NewImpactMetric(kind, value)` fills the canonical unit (in `testing`, wrapped by
   `pluginsdk` with `CanonicalImpactMetricUnit`). `plugintesting.NewImpactMetricsRecommendation(id,
   current, projected)` returns a valid MODIFY recommendation. Existing generators are unchanged (R6).
7. **Scorer request validator unchanged**, pinned by `TestScoreRequestIgnoresImpactMetrics` (R7).
8. **TypeScript**: regenerated bindings plus a vitest round-trip; no TS rule copy (R8).

## Project Structure

### Documentation (this feature)

```text
specs/611-recommendation-impact-metrics/
├── plan.md
├── research.md
├── data-model.md
├── quickstart.md
├── contracts/recommendation-impact-metrics.md
├── checklists/requirements.md
└── tasks.md
```

### Source Code (repository root)

```text
proto/finfocus/v1/costsource.proto                 # fields 9 and 10 on RecommendationImpact
sdk/go/proto/finfocus/v1/                          # regenerated (make generate)
sdk/typescript/packages/client/src/generated/      # regenerated (make generate)
sdk/go/testing/recommendation_impact_metrics.go    # rule, sentinels, canonical units, helpers (new)
sdk/go/testing/recommendation_impact_metrics_test.go  # incl. TestScoreRequestIgnoresImpactMetrics
sdk/go/testing/rpc_correctness.go                  # checkRecommendationFocusFields
sdk/go/testing/rpc_correctness_test.go
sdk/go/pluginsdk/helpers.go                        # guarded call in ValidateRecommendationImpact
sdk/go/pluginsdk/impact_metrics.go                 # aliases and wrappers (new)
sdk/go/pluginsdk/helpers_test.go                   # call-site tests and benchmark
sdk/go/recommendation_impact_metrics_test.go       # field numbers pinned (new)
sdk/typescript/packages/client/test/recommendation-impact-metrics.test.ts  # round trip (new)
PLUGIN_DEVELOPER_GUIDE.md, sdk/go/pluginsdk/README.md, sdk/go/testing/README.md
CLAUDE.md, AGENTS.md, GEMINI.md                    # by hand; update-agent-context.sh is not run
```

**Structure Decision**: Single library layout; the feature touches the proto, the two Go SDK packages,
the TypeScript client tests, and docs.

## Analysis

`/speckit-analyze` ran on 2026-12-13 after `/speckit-tasks`: three findings (benchmark pass threshold,
FR-011 test coverage, quickstart test names), all fixed in tasks.md and quickstart.md; the re-run was clean.

## Baseline

`BenchmarkValidateRecommendation` on a detached `origin/main` (567eb2e) test binary, `-count=10`: median
7.75 ns/op (range 7.66 to 8.22), 0 B/op, 0 allocs/op.

## Benchmarks

Prebuilt test binaries, main (567eb2e) and branch alternated four times at `-count=5` (n=20 each),
`BenchmarkValidateRecommendation` (lists unset):

| Build | Median ns/op | Range | allocs/op |
|-------|--------------|-------|-----------|
| main | 8.06 | 7.80 to 9.75 | 0 |
| branch | 8.20 | 7.94 to 8.36 | 0 |

The +0.14 ns delta is inside the A/A spread (main's two halves: medians 8.70 and 8.06, 0.65 ns apart), so it
passes. `ValidateRecommendation` keeps its 112-byte frame and `ValidateRecommendationImpact` its 64-byte frame
(passing both lists inline had grown it to 72 bytes). With four metrics set,
`BenchmarkValidateRecommendationWithImpactMetrics` is about 21 ns/op and 0 allocs/op;
`BenchmarkValidateRecommendationImpactMetrics` (six entries) is about 17 ns/op and 0 allocs/op.

## Complexity Tracking

None.
