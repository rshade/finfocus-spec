# Implementation Plan: Estimate Cost Component Breakdown

**Branch**: `622-estimate-breakdown` | **Date**: 2026-12-14 | **Spec**: [spec.md](spec.md)

**Input**: Feature specification from `specs/622-estimate-breakdown/spec.md`

## Summary

Add `map<string, double> cost_breakdown = 16` to `EstimateCostResponse`. Move the
projected breakdown rule into `sdk/go/testing` and alias its sentinels from
`pluginsdk`. Both estimate validators call it against `cost_monthly`. The projected
validator keeps the dry-run exclusion and the `GetProjectedCostResponse:` prefix.
Builders and the mock clone or scale a fresh map. TypeScript receives the field
through `make generate`.

## Technical Context

**Language/Version**: Go 1.27.1 and TypeScript (protobuf-es v2), the versions already pinned

**Primary Dependencies**: buf, google.golang.org/protobuf, the existing pluginsdk and testing packages

**Storage**: N/A

**Testing**: `go test` for pluginsdk and sdk/go/testing, vitest for the client estimate read

**Target Platform**: Library and proto contract

**Performance Goals**: A valid breakdown check stays at 0 allocs/op. The no-breakdown
path stays behind a `len > 0` guard so the empty estimate path does not gain a call.

**Constraints**: Proto first. Do not hand-edit generated files. Do not compute prices.
Do not edit CLAUDE.md, AGENTS.md, or GEMINI.md in this change.

**Scale/Scope**: One field, one shared rule, both SDKs, docs for plugin authors

## Constitution Check

*GATE: Must pass before Phase 0 research. Re-check after Phase 1 design.*

- **I. Proto first**: The field is added in `costsource.proto` and bindings come from
  `make generate`. Pass.
- **III. Consume, do not calculate**: The rule compares plugin-supplied amounts with
  the plugin-supplied monthly total. It does not price components. Pass.
- **V. Test-first**: Conformance and validator tests define the map, the sum, the
  copy, and the preserved dry-run error before the behavior is accepted. Pass.
- **VI. Backward compatibility**: Field 16 is additive. An empty map omits the field
  on the wire. No `reserved` statement. Pass.
- **Headers**: The new Go file carries the Apache 2.0 header. Pass.
- **SDK parity**: Go helpers, the mock, both estimate validators, the TypeScript
  generated field, and the client test land together. Pass.

Re-check after design: the same gates hold. The projected harness still does not
apply the rule, matching spec 053. That is intentional.

## Project Structure

### Documentation (this feature)

```text
specs/622-estimate-breakdown/
├── plan.md
├── research.md
├── data-model.md
├── quickstart.md
├── contracts/
│   └── cost-breakdown.md
├── checklists/
│   ├── requirements.md
│   └── review.md
└── tasks.md
```

### Source Code (repository root)

```text
proto/finfocus/v1/costsource.proto
sdk/go/pluginsdk/validation.go
sdk/go/pluginsdk/helpers.go
sdk/go/testing/cost_breakdown.go
sdk/go/testing/harness.go
sdk/go/testing/mock_plugin.go
sdk/go/testing/cost_breakdown_test.go
sdk/typescript/packages/client/src/generated/finfocus/v1/costsource_pb.ts
sdk/go/pluginsdk/README.md
PLUGIN_DEVELOPER_GUIDE.md
```

## Complexity Tracking

No constitution violation needs a justification.
