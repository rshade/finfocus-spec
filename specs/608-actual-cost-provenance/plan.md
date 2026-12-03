# Implementation Plan: Billed or Estimated Actual Cost

**Branch**: `608-actual-cost-provenance` | **Date**: 2026-12-02 | **Spec**: [spec.md](spec.md)

**Input**: Feature specification from `specs/608-actual-cost-provenance/spec.md`

## Summary

Add the enum `CostProvenance` (UNSPECIFIED, BILLED, ESTIMATED) and `ActualCostResult.provenance`
(field 10), so each actual-cost result says whether its number came from billing data or was
computed by the plugin. The proto comment carries the host guidance: rank billed, then
unspecified, then estimated; priority breaks ties; an estimate lets the host keep asking. The rule
(only defined values) lives in `sdk/go/testing` and is applied by both actual-cost response
validators. `pluginsdk` adds a per-result option and a host reader that turns unknown values into
UNSPECIFIED with one warning per value, sharing the warn-once state type that 606's
`RequestedCapability` now uses too. The mock can mark its results, a Standard conformance check
pages through actual cost and rejects undefined values, and the TypeScript client gains the same
reader. Design decisions are in [research.md](research.md).

## Technical Context

**Language/Version**: Go 1.27.1 (per go.mod), Protocol Buffers v3, TypeScript (SDK)

**Primary Dependencies**: google.golang.org/protobuf, google.golang.org/grpc, zerolog,
buf v1.32.1; no new dependencies

**Storage**: N/A (one enum field on ActualCostResult)

**Testing**: `go test` (table tests, conformance harness over bufconn, benchmarks), vitest

**Target Platform**: Library SDKs and wire protocol

**Project Type**: Protocol specification with Go and TypeScript SDKs

**Performance Goals**: Both actual-cost response validators stay at 0 allocs/op for unmarked and
validly marked results. Against the stack base (861c38e) a three-result response shows no change,
and the added cost is at most one field read and compare per result (about 0.1-0.15 ns, R6).
`ActualCostProvenance` and `IsValidCostProvenance` 0 allocs/op on known values

**Constraints**: Additive only (`buf breaking` clean). Generated code is never hand-edited. The
fallback hint and `source` keep their meaning. Batch paths pass results through unchanged

**Scale/Scope**: One enum and one field in `costsource.proto`, one rule file, one conformance
check, one pluginsdk file, a shared warn-once type, one mock field, one TS util, five docs

## Constitution Check

*GATE: Must pass before Phase 0 research. Re-check after Phase 1 design.*

| Principle | Status | Notes |
| --- | --- | --- |
| I. Proto first | PASS | Enum and field 10 land, then `make generate`, before SDK code |
| II. Multi-provider consistency | PASS | Provider-independent marker; tests use `custom` only |
| III. Spec consumes, does not calculate | PASS | A label on the plugin's number; no pricing math |
| IV. Separation of concerns | PASS | Ranking across plugins stays in the host (finfocus issue 2341) |
| V. Test-first | PASS | Rule, validator, reader, mock, conformance, and TS tests precede the code they cover |
| VI. Backward compatibility | PASS | New enum and field number; UNSPECIFIED is the old meaning; `buf breaking` clean |
| VII. Documentation | PASS | Proto comments, developer guide with migration note, pluginsdk, testing, and TS READMEs |
| VIII. Performance | PASS | Call-free valid path, error built in a helper; A/B against the stack base (R6) |
| IX. Observability and validation | PASS | One rule for both validators; reader warns once per unknown value |
| X. Follow established patterns | PASS | Rules in `testing`, `pluginsdk` aliases and delegates (601/604); option as in expires_at |
| XI. Copyright headers | PASS | Every new Go and TypeScript source file carries the Apache 2.0 header |
| XII. Automatic capability declaration | PASS | No capability is added; the check runs under ACTUAL_COSTS |
| XIII. SDK synchronization | PASS | Go and TS bindings regenerated; TS gets the matching reader |
| XIV. Documentation integrity | PASS | README examples use exported names; exported symbols have godoc |

Post-design re-check: unchanged, all PASS. No complexity tracking needed.

## Project Structure

### Documentation (this feature)

```text
specs/608-actual-cost-provenance/
├── plan.md
├── research.md
├── data-model.md
├── quickstart.md
├── contracts/
│   ├── proto.md
│   ├── go-sdk.md
│   └── typescript-sdk.md
├── checklists/
│   └── requirements.md
└── tasks.md             # /speckit-tasks
```

### Source Code (repository root)

```text
proto/finfocus/v1/costsource.proto                    # CostProvenance enum, ActualCostResult field 10
sdk/go/proto/finfocus/v1/                             # regenerated
sdk/typescript/packages/client/src/generated/         # regenerated
sdk/go/testing/cost_provenance.go                     # ErrInvalidCostProvenance, IsValidCostProvenance, ValidateCostProvenance
sdk/go/testing/cost_provenance_test.go                # rule table, allocs, benchmark
sdk/go/testing/cost_provenance_conformance.go         # Standard check, paged
sdk/go/testing/cost_provenance_conformance_test.go
sdk/go/testing/harness.go                             # ValidateActualCostResult applies the rule
sdk/go/testing/rpc_correctness.go                     # registers the check
sdk/go/testing/mock_plugin.go                         # ActualCostProvenance
sdk/go/testing/mock_plugin_cost_provenance_test.go    # paged and batch paths
sdk/go/pluginsdk/cost_provenance.go                   # alias, option, ActualCostProvenance reader
sdk/go/pluginsdk/cost_provenance_test.go              # option, reader, warn-once, validator, benchmark
sdk/go/pluginsdk/unknown_value_warner.go              # shared warn-once state (606 and 608)
sdk/go/pluginsdk/supports_capability.go               # uses the shared warner
sdk/go/pluginsdk/supports_capability_test.go          # log capture resets the shared warner
sdk/go/pluginsdk/helpers.go                           # ValidateActualCostResponse applies the rule
sdk/typescript/packages/client/src/utils/cost-provenance.ts
sdk/typescript/packages/client/src/index.ts           # exports
sdk/typescript/packages/client/test/cost-provenance.test.ts
sdk/typescript/packages/client/test/index-exports.test.ts
PLUGIN_DEVELOPER_GUIDE.md                             # values, ranking, migration note
docs/ADVANCED_PATTERNS.md                             # host orchestration example ranks provenance
sdk/go/pluginsdk/README.md
sdk/go/testing/README.md                              # conformance check list
sdk/typescript/README.md
CLAUDE.md / AGENTS.md / GEMINI.md                     # edited by hand
```

**Structure Decision**: Existing layout. The rule sits in `sdk/go/testing` because the harness
validator needs it and `testing` cannot import `pluginsdk`. The warn-once state becomes one small
unexported type in `pluginsdk` instead of a second copy of 606's globals.

## Complexity Tracking

None.
