# Implementation Plan: Billed Coverage on Actual Cost Answers

**Branch**: `770-billed-coverage`

**Date**: 2026-12-27

**Spec**: [spec.md](spec.md)

## Summary

Add an optional `BilledCoverage` message to `GetActualCostResponse` and to its batch mirror, `ActualCostData`. One
shared Go rule in `sdk/go/testing` enforces it for a single response and for joined pages. `pluginsdk` exposes that
rule plus two host helpers. TypeScript mirrors both. Python mirrors the validation. A Standard conformance check runs
the rule over a paged answer. The layout follows spec 608 (actual cost provenance).

## Technical Context

**Language/Version**: Protocol Buffers v3; Go, Node, and buf as pinned in `mise.toml`; Python as in
`sdk/python/pyproject.toml`

**Primary Dependencies**: `google.golang.org/protobuf`, `@bufbuild/protobuf`, `protobuf` (Python). Nothing new.

**Storage**: N/A

**Testing**: `go test`, bufconn harness, vitest, unittest/pytest, and `sdk/python/tests/cases.json` for Go and Python
parity

**Target Platform**: SDK libraries

**Project Type**: Protocol specification with SDKs

**Performance Goals**: 0 extra allocs/op and no measurable slowdown in `ValidateActualCostResponse` without coverage

**Constraints**: Additive only. `sdk/go/testing` cannot import `pluginsdk`, so the shared rule lives in `testing`.

**Scale/Scope**: 1 message, 2 fields, 1 conformance check, helpers in 3 SDKs

## Constitution Check

| Principle | Status |
| --- | --- |
| I Proto first | PASS: the proto changes first, then generated code, then SDK code |
| II Provider neutral | PASS: no provider names in the contract; tests use the `custom` source. No billing mode is added |
| III Consumes, does not calculate | PASS: the SDK groups results by day and never sums them |
| IV Separation | PASS: storage stays in the host |
| V Test first | PASS: each story's tests are written and seen failing before its code |
| VI Compatibility | PASS: new message, new fields 6 and 5; `buf breaking` runs in verification |
| VII, XIV Documentation | PASS: guide, SDK READMEs, and conformance list change in the same PR |
| VIII Performance | PASS: one nil check on the old path; benchmarked with and without coverage |
| X Patterns | PASS: follows 608 |
| XI Headers | PASS: every new source file has the Apache 2.0 header |
| XII Capabilities | PASS: no new capability; the field announces itself |
| XIII SDK parity | PASS: Go, TypeScript, and Python in the same PR |

Re-checked after design: no change, no violations.

## Project Structure

### Documentation (this feature)

```text
specs/770-billed-coverage/
├── spec.md
├── plan.md
├── research.md
├── data-model.md
├── quickstart.md
├── contracts/billed-coverage.md
├── checklists/
└── tasks.md
```

### Source Code (repository root)

```text
proto/finfocus/v1/costsource.proto               # BilledCoverage, GetActualCostResponse 6, ActualCostData 5
sdk/go/testing/billed_coverage.go                # shared rule, sentinels, page check, settled-day grouping
sdk/go/testing/billed_coverage_conformance.go    # RPCCorrectness_GetActualCostBilledCoverage
sdk/go/testing/{harness,rpc_correctness,mock_plugin}.go
sdk/go/pluginsdk/billed_coverage.go              # option, aliases, KeepableBilledDays, ShouldReplaceActualCost
sdk/go/pluginsdk/{helpers,batch}.go
sdk/typescript/packages/client/src/utils/billed-coverage.ts
sdk/python/src/finfocus/plugin/{validation,fallback}.py
sdk/python/tests/cases.json
PLUGIN_DEVELOPER_GUIDE.md, sdk/go/{pluginsdk,testing}/README.md, sdk/typescript/README.md, sdk/python/README.md
.claude/rules/cost-responses.md
```

**Structure Decision**: One new file per SDK for the rule, with one-line hooks in the existing validators and batch
paths.
