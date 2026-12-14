# Implementation Plan: FOCUS 1.5 Cost and Usage Columns and Gap Decisions

**Branch**: `612-focus-15-cost-usage-columns` | **Date**: 2026-12-13 | **Spec**: [spec.md](spec.md)

**Input**: Feature specification from `specs/612-focus-15-cost-usage-columns/spec.md`

## Summary

Add the four FOCUS 1.5 Cost and Usage columns (`allocated_service_name` 69, `principal_id` 70,
`credential_id` 71, `requester_details` 72) to `FocusCostRecord`, with builder setters, record
validation, dry-run field names, the reference plugin's mappings, JSON-LD export (requester details
hashed by default, raw on opt-in), and TypeScript setters. Apply the owner's two validator decisions:
`pricing_currency` accepts a consumption currency, and the strict contract commitment path enforces
the FOCUS 1.5 duration rule. Record an add, document, or defer decision for every other item in
issue #704 and update the `focus.proto` comments that 1.5 changed.

The work follows spec 055 (FOCUS 1.4 Cost and Usage columns: proto, builder, `validateFocus14Rules`,
dry-run parity) and spec 545 (the base and strict contract commitment paths).

## Technical Context

**Language/Version**: Go 1.27.1 (go.mod), Protocol Buffers v3 via buf 1.32.1, TypeScript 6 (SDK)

**Primary Dependencies**: google.golang.org/protobuf, `sdk/go/currency`, `encoding/json`,
`crypto/sha256`, protobuf-es v2 (TypeScript)

**Storage**: N/A

**Testing**: `go test` (table-driven), `-tags=integration`, conformance suites, vitest, benchmarks
with `-benchmem`

**Target Platform**: Go and TypeScript SDK libraries; gRPC wire contract

**Project Type**: Protocol specification with Go and TypeScript SDKs (library)

**Performance Goals**: `ValidateFocusRecord` on records without the new columns stays at 0 allocs/op,
within benchmark noise of `main` (A/B with prebuilt binaries)

**Constraints**: Wire-compatible (`buf breaking` passes); no change for producers on the base
contract commitment path; no FOCUS badge change; requester details never logged or quoted in errors

**Scale/Scope**: 4 proto fields, about 12 Go files, 2 TypeScript files, 3 docs, comments on about 10
existing proto fields

## Constitution Check

*GATE: Must pass before Phase 0 research. Re-check after Phase 1 design.*

| Principle | Status | Notes |
| --- | --- | --- |
| I. Proto first | Pass | `focus.proto` changes and `make generate` come before SDK code (tasks order) |
| II. Multi-provider | Pass | Columns are provider-neutral; no billing mode added, so no new cross-provider examples |
| III. Spec consumes | Pass | Nothing is computed; the hash is an export encoding, not a cost calculation |
| IV. Separation | Pass | Rules stay in `pluginsdk` (cost records) and `sdk/go/testing` (commitments), as today |
| V. Test first | Pass | Failing tests (parity, rules, currency, duration, JSON-LD) precede each change |
| VI. Backward compatibility | Pass | New optional fields only; `buf breaking` against `origin/main` |
| VII. Documentation | Pass | `docs/focus-columns.md`, pluginsdk and jsonld READMEs, proto comments in the same PR |
| VIII. Performance | Pass | Guarded call; A/B benchmarks against `origin/main` |
| IX. Observability | Pass | Errors name the column and never echo requester details (FR-008, FR-013) |
| X. Patterns | Pass | 055 and 545 patterns |
| XI. Headers | Pass | New Go and TS files carry the Apache 2.0 header |
| XII. Capabilities | N/A | No new RPC or capability |
| XIII. SDK sync | Pass | TS bindings regenerated; TS builder setters added |
| XIV. Doc integrity | Pass | Godoc on every new exported identifier |

Post-design re-check: unchanged; no violations.

Intended behavior changes, each from an owner decision:

- `TestValidateFocusRecord_ISO4217Currency` case "invalid pricing currency" (`ZZZ`) changes from a
  rejection to an acceptance (item 3). A lowercase ISO case (`usd`) becomes the pricing-currency
  rejection case.
- Strict-path contract commitments with Quarter or a non-largest unit now fail (item 5). No fixture in
  the repository uses one: every duration in Go, TypeScript, and examples is `1 Year` or `3 Years`.

## Project Structure

### Documentation (this feature)

```text
specs/612-focus-15-cost-usage-columns/
├── spec.md
├── plan.md
├── research.md
├── data-model.md
├── quickstart.md
├── contracts/
│   └── focus15-contract.md
├── checklists/
│   └── requirements.md
└── tasks.md                 # /speckit-tasks
```

### Source Code (repository root)

```text
proto/finfocus/v1/focus.proto                 # fields 69-72, held range 73-80, 1.5 comment updates
sdk/go/proto/finfocus/v1/focus.pb.go          # generated
sdk/typescript/packages/client/src/generated/ # generated
sdk/go/pluginsdk/
├── focus15_rules.go          # NEW: validateFocus15Rules, requester details check, sentinels
├── focus15_rules_test.go     # NEW
├── focus_conformance.go      # guarded call; pricing currency via the shared rule
├── focus_conformance_test.go # column table entries; currency cases
├── focus_builder.go          # four setters
├── focus_builder_test.go
├── focus_benchmark_test.go   # benchmark with the new columns set
├── dry_run.go                # four field names
└── pricing_currency.go       # NEW: IsValidPricingCurrency (delegates)
sdk/go/testing/
├── pricing_currency.go       # NEW: IsValidPricingCurrency (shared rule)
├── pricing_currency_test.go  # NEW
├── commitment_focus14.go     # strict duration rule; pricing currency via the shared rule
├── supplemental_test.go      # strict and base duration cases
├── mock_plugin.go            # four names in default dry-run mappings
└── focus14_conformance_test.go # parity tests (unchanged logic; must pass)
sdk/go/jsonld/
├── serializer.go             # write new columns; hash or raw requester details
├── vocabulary.go             # four FOCUS terms
└── serializer_test.go
sdk/typescript/packages/client/
├── src/builders/focus-record.ts   # four setters
└── test/                          # setter tests
docs/focus-columns.md
sdk/go/pluginsdk/README.md
sdk/go/jsonld/README.md
CLAUDE.md, AGENTS.md, GEMINI.md      # by hand, last
```

**Structure Decision**: Existing layout. The cost-record rule goes in a new `pluginsdk/focus15_rules.go`
so `focus_conformance.go` only gains a guarded call in `validateBusinessRulesWithOptions`, next to
`validateFocus14Rules`. The pricing currency rule is shared by both packages, so it lives in
`sdk/go/testing` and `pluginsdk` delegates (the import cycle forbids the reverse).

## Complexity Tracking

No constitution violations to justify.

## Baseline

On the branch before any code change (code identical to `origin/main` 99e2a9a): `make test` passes
(16 packages ok) and `golangci-lint run ./...` reports 0 issues. Benchmark binaries for `pluginsdk`,
`testing`, and `jsonld` were built from that tree for the A/B in T035.

## Analysis

`/speckit-analyze` (first pass) found no critical issues and five findings; four were fixed in
tasks.md and data-model.md, and one (spec says "linked-data export", plan says JSON-LD) needs no
change because the spec uses the non-technical name on purpose:

- C1: US1's round trip had no task. T002 adds a Go marshal round trip; T033 a TS proto3 JSON one.
- C2: sdk/go/testing/README.md was missing from the docs tasks (and states the wrong builder for
  `ValidateContractCommitment`). Added to T034.
- U1: one error per malformed requester details value (first failing rule). Added to T015 and the
  data model.
- C3: T017 now also checks that different values hash differently.

Second pass: clean. 28 of 28 functional requirements and 6 of 6 success criteria have tasks.

## Benchmarks

A/B against test binaries built from `origin/main` (99e2a9a) at T001, six alternating 1 s runs per
side, compared with `benchstat` (AMD Ryzen AI 7 PRO 350):

| Benchmark | main | branch | Change | allocs/op (main → branch) |
| --- | --- | --- | --- | --- |
| `ValidateFocusRecord_ValidRecord` | 39.6 ns | 40.2 ns | not significant (p=0.59) | 0 → 0 |
| `ValidateFocusRecord_FullRecord` | 38.8 ns | 40.2 ns | not significant (p=0.13) | 0 → 0 |
| `ValidateFocusRecord_Focus14Fields` | 173.8 ns | 181.2 ns | not significant (p=0.08) | 1 → 1 |
| `PluginsdkValidateContractCommitment` | 66.0 ns | 66.3 ns | not significant (p=0.94) | 0 → 0 |
| `ValidateContractCommitment` (testing) | 68.1 ns | 67.6 ns | not significant (p=0.82) | 0 → 0 |

New: `ValidateFocusRecord_Focus15Fields` (all four columns set) is about 3.8 µs and 35 allocs/op,
all from decoding `requester_details`. `TestValidateFocusRecord_Focus15Allocs` pins 0 allocs/op
for records without the columns and for records that set only `allocated_service_name`.
`IsValidPricingCurrency` is 0 allocs/op on every path (`TestIsValidPricingCurrencyAllocationFree`).

After the lint fix that moved the 1.4 and 1.5 rules behind `validateCostAndUsageColumnRules`, the
three `ValidateFocusRecord` benchmarks were re-run (eight alternating rounds on a busier machine):
`ValidRecord` 47.1 → 46.7 ns (p=0.72), `FullRecord` 46.8 → 48.1 ns (p=0.88), `Focus14Fields`
191.5 → 215.7 ns (p=0.51, ±40% noise). None is significant and allocations are unchanged.
