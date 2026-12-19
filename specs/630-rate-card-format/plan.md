# Implementation Plan: Shared Rate Card Format

**Branch**: `630-rate-card-format` | **Date**: 2026-12-18 | **Spec**: [spec.md](spec.md)

**Input**: Feature specification from `specs/630-rate-card-format/spec.md`

## Summary

Add a Go package, `sdk/go/ratecard`, that reads a user's rate card strictly and looks up one exact rate. The format's
rules and a set of language-neutral cases are the contract; the Go package is the reference parser. The release also
adds an editor schema, a docs page and two examples. Nothing in it takes a quantity or calculates a price.

## Technical Context

**Language/Version**: Go 1.27.1 (`go.mod`); Python 3.10 or later for the Python SDK

**Primary Dependencies**: `gopkg.in/yaml.v3` (already direct), the standard library, and `sdk/go/currency` for ISO 4217.
Tests use `testify` and `santhosh-tekuri/jsonschema/v6`, both already direct. No new Go dependency. The Python
SDK gains `PyYAML>=6.0.2,<7`.

**Storage**: N/A. The caller reads the card and passes its bytes.

**Testing**: `go test`, with shared cases, unit tests, a fuzz test and benchmarks; `ajv` compiles the schema

**Target Platform**: Any platform Go supports

**Project Type**: Library package in the Go SDK, plus a schema, docs and examples

**Performance Goals**: A 1,000-line card loads in under 100 ms (SC-006). A successful lookup makes 0 allocations.

**Constraints**: Rates never pass through floating point. No clock, network or file access in the package. Cards over
1 MiB are refused before they are decoded.

**Scale/Scope**: One package of about 500 lines without tests, about 70 shared cases

## Constitution Check

*GATE: Must pass before Phase 0 research. Re-check after Phase 1 design.*

| Principle | Before | After design | Reason |
| --- | --- | --- | --- |
| I Proto first | Pass | Pass | No protocol change. A card never crosses gRPC |
| II Multi-provider | Pass | Pass | No provider is named in the format, cases or examples |
| III Does not calculate | Pass | Pass | No function takes a quantity. Plugins multiply; the owner confirmed this |
| IV Separation | Pass | Pass | The package depends only on `currency` in this repository |
| V Test-first | Pass | Pass | Cases and tests come before the code they cover |
| VI Compatibility | Pass | Pass | New package only. `buf breaking` has nothing to compare |
| VII, XIV Documentation | Pass | Pass | Docs page, package README, godoc and index updates in the same PR |
| VIII Performance | Pass | Pass | Benchmarks for load and lookup; lookup allocation test |
| X Patterns | Pass | Pass | Typed errors and a schema drift test, as in `registry` and `pluginsdk` |
| XI Copyright headers | Pass | Pass | Every new Go file has the header. JSON cannot hold comments |
| XII Capabilities | N/A | N/A | No capability |
| XIII Multi-language | Pass | Pass | Go and Python parsers pass the same cases. TypeScript is for hosts, which read no cards |

## Project Structure

### Documentation (this feature)

```text
specs/630-rate-card-format/
├── spec.md
├── plan.md
├── research.md
├── data-model.md
├── quickstart.md
├── contracts/
│   ├── card-format.md     # The rules every parser follows
│   ├── cases-format.md    # The shape of cases.json
│   ├── go-api.md          # Exported Go symbols
│   └── python-api.md      # Public Python names
├── checklists/requirements.md
└── tasks.md               # Written by /speckit-tasks
```

### Source Code (repository root)

```text
sdk/go/ratecard/
├── ratecard.go            # Package doc, Card, Line, Vocabulary, Parse
├── units.go               # Standard unit names
├── decode.go              # YAML nodes to fields: structure and forbidden YAML features
├── scalar.go              # Rate, text and date rules
├── rules.go               # Region-mix and overlap rules
├── lookup.go              # Query, Lookup, IsStale
├── errors.go              # CardError, LookupError and sentinels
├── README.md
├── cases_test.go          # Runs testdata/cases.json and checks rule coverage
├── ratecard_test.go       # Go-only behavior: copies, error types, bad arguments
├── schema_test.go         # Schema drift; examples and valid cases against the schema
├── fuzz_test.go
├── benchmark_test.go
└── testdata/cases.json

sdk/python/
├── src/finfocus/ratecard.py      # Parser and lookup
├── src/finfocus/_currencies.py   # ISO 4217 codes, shared with plugin/validation.py
└── tests/test_ratecard.py        # Runs the same cases.json, on both PyYAML scanners

schemas/rate_card.schema.json
examples/rate-cards/{gpu-cloud.yaml,self-hosted-vm.yaml,README.md}
docs/rate-card.md
```

Edited: `package.json` (compile the new schema in `npm run validate`), `README.md`, `docs/README.md`,
`examples/README.md`, `sdk/go/CLAUDE.md`, `CLAUDE.md`, `AGENTS.md`, `GEMINI.md`.

**Structure Decision**: One new package beside `pricing`, `registry` and `currency`. It isn't part of `pluginsdk`, so a
tool that only checks cards doesn't import gRPC. It isn't part of `pricing`, because `PricingSpec` is plugin output and
a card is user input.

## Delivery Order

1. Cases, card loading and lookup (User Stories 1 and 2). These ship together: a lookup is only safe on a card that the
   load rules have checked.
2. The independent check of the cases with a second parser (User Story 3).
3. Schema, examples and docs (User Story 4).

All of it fits in one PR. Nothing else in the SDK changes.

## Complexity Tracking

No constitution violations.
