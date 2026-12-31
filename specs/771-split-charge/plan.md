# Implementation Plan: Split Charges on Actual Cost Results

**Branch**: `771-split-charge`

**Date**: 2026-12-29

**Spec**: [spec.md](spec.md)

## Summary

Add an optional `SplitCharge` message to `ActualCostResult`, so a plugin can mark a result as its own share of a larger
charge. Two new checks in `sdk/go/testing` test a set of shares: one for any answer, one for a set the author says is
complete. `KeepableBilledDays` refuses a bad split and a billed result that is not one UTC day. Answer validation does
not change, so no cost is ever rejected. TypeScript and Python mirror the checks, and all three read one case file.

## Technical Context

**Language/Version**: Protocol Buffers v3; Go, Node, and buf as pinned in `mise.toml`; Python as in
`sdk/python/pyproject.toml`

**Primary Dependencies**: `google.golang.org/protobuf`, `@bufbuild/protobuf`, `protobuf` (Python). Nothing new.

**Storage**: N/A

**Testing**: `go test`, bufconn harness, vitest, pytest, and
`sdk/go/testing/testdata/split_charge_cases.json` for parity across the three SDKs

**Target Platform**: SDK libraries

**Project Type**: Protocol specification with SDKs

**Performance Goals**: `ValidateActualCostResponse` is untouched. The split check makes 0 allocs/op when no result is a
share.

**Constraints**: Additive only. `sdk/go/testing` cannot import `pluginsdk`, so the rules live in `testing`. No new rule
may run inside `ValidateActualCostResponse`, `ValidateBilledCoverage`, or `ValidateBilledCoveragePages` (FR-019).

**Scale/Scope**: 1 message, 1 field, 2 checks, 1 changed helper, 1 conformance check, 3 SDKs

## Constitution Check

| Principle | Status |
| --- | --- |
| I Proto first | PASS: the proto changes first, then generated code, then SDK code |
| II Provider neutral | PASS: no provider names in the contract; tests use the `custom` source. No billing mode is added |
| III Consumes, does not calculate | PASS: the plugin divides the charge. The SDK only compares a sum with a stated amount |
| IV Separation | PASS: storing and showing shares stays in the host |
| V Test first | PASS: T002 writes a failing test before the proto changes; each story's tests fail before its code |
| VI Compatibility | PASS: new message, new field 12; `buf breaking` runs in verification |
| VII, XIV Documentation | PASS: every proto field has a comment; guide, SDK READMEs, and conformance list change in the same PR |
| VIII Performance | PASS: benchmarked with and without shares |
| X Patterns | PASS: follows 770 (rule in `testing`, delegation in `pluginsdk`) |
| XI Headers | PASS: every new source file has the Apache 2.0 header |
| XII Capabilities | PASS: no new capability; the field announces itself |
| XIII SDK parity | PASS: Go, TypeScript, and Python in the same PR |

Re-checked after design: no change, no violations.

## Project Structure

### Documentation (this feature)

```text
specs/771-split-charge/
├── spec.md
├── plan.md
├── research.md
├── data-model.md
├── quickstart.md
├── contracts/split-charge.md
├── checklists/requirements.md
└── tasks.md                    # created by /speckit-tasks
```

### Source Code (repository root)

```text
proto/finfocus/v1/costsource.proto                 # SplitCharge, ActualCostResult 12, BilledCoverage comment
sdk/go/testing/split_charge.go                     # rules, errors, both checks
sdk/go/testing/split_charge_conformance.go         # RPCCorrectness_GetActualCostSplitCharges
sdk/go/testing/testdata/split_charge_cases.json    # cases read by all three SDKs
sdk/go/testing/billed_coverage.go                  # KeepableBilledDays only
sdk/go/testing/{rpc_correctness,mock_plugin}.go
sdk/go/pluginsdk/split_charge.go                   # result option, error aliases, delegation
sdk/typescript/packages/client/src/utils/{split-charge,billed-coverage}.ts
sdk/typescript/packages/client/src/index.ts
sdk/python/src/finfocus/plugin/split_charge.py
PLUGIN_DEVELOPER_GUIDE.md, sdk/go/{pluginsdk,testing}/README.md, sdk/typescript/README.md, sdk/python/README.md
.claude/rules/cost-responses.md, AGENTS.md         # notes, and `paths` for the new files
```

Generated code for the three languages changes through `make generate`.

**Structure Decision**: One new file per SDK for the rules. The only changed behavior is in `KeepableBilledDays` and its
TypeScript mirror.
