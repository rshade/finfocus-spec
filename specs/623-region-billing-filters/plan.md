# Implementation Plan: Region and billing-mode pre-filters

**Branch**: `623-region-billing-filters` | **Date**: 2026-12-14 | **Spec**: [spec.md](spec.md)

**Input**: Feature specification from `specs/623-region-billing-filters/spec.md`

## Summary

Lift the empty-list rule on `GetPluginInfoResponse.supported_resources` so a host can skip a pricing plugin whose
regions or billing modes exclude the request. An omitted dimension and an empty list do not skip. `Supports` stays
final. Lifecycle and vulnerability coverage stay type-only. The type-only helpers stay.

## Technical Context

**Language/Version**: Go 1.27.1 and TypeScript (protobuf-es, vitest), as pinned in the repo

**Primary Dependencies**: existing protobuf bindings, `sdk/go/registry` manifest billing modes

**Storage**: N/A

**Testing**: `go test` on `sdk/go/testing` and `sdk/go/pluginsdk`; vitest on the client supported-resources tests

**Target Platform**: Plugin SDK library (Linux CI)

**Project Type**: Proto contract and two SDKs

**Performance Goals**: `AdvertisesResource` and a valid `ValidateSupportedResources` stay at 0 allocs/op. The kind-only
benchmark input is unchanged.

**Constraints**: No new field numbers. Do not hand-edit generated code. Do not edit `CLAUDE.md`, `AGENTS.md`, or
`GEMINI.md` in this change.

**Scale/Scope**: One comment block, the coverage validator, two host helpers, the mock, one Standard check, docs that
still say the lists must be empty

## Constitution Check

*GATE: Must pass before Phase 0 research. Re-check after Phase 1 design.*

| Gate | Result |
| ---- | ------ |
| Proto first | Pass. Comments change before SDK code. `make generate` refreshes bindings. No hand edits. |
| Wire compatibility | Pass. No field numbers change. No `buf breaking` exception. |
| SDK parity | Pass. Go and TypeScript share one decision table. |
| Cross-provider examples | Pass (not applicable). No new billing mode. |
| Headers | Pass. New source files are not required. Edited sources keep their Apache headers. The shared JSON table is data, like the existing pattern table. |
| Test-first behavior | Pass. Decision, validation, mock, and conformance tests cover the new accept and reject paths. |
| Spec does not calculate | Pass. The lists are hints. Nothing is priced. |
| Separation of concerns | Pass. The host still calls `Supports`. Core keeps orchestration. |
| Zero-alloc hot path | Pass. Valid maps and both skip decisions allocate nothing. |
| Documentation integrity | Pass for the guides this change owns. Shared agent guides are left for the session owner. `update-agent-context.sh` is not run. |

## Project Structure

### Documentation (this feature)

```text
specs/623-region-billing-filters/
├── plan.md
├── research.md
├── data-model.md
├── quickstart.md
├── contracts/
│   ├── proto.md
│   ├── go-sdk.md
│   └── typescript-sdk.md
├── checklists/requirements.md
└── tasks.md
```

### Source Code (repository root)

```text
proto/finfocus/v1/costsource.proto
sdk/go/testing/supported_resources.go
sdk/go/testing/supported_resources_test.go
sdk/go/testing/supported_resources_conformance.go
sdk/go/testing/supported_resources_conformance_test.go
sdk/go/testing/testdata/supported_resource_filters.json
sdk/go/testing/mock_plugin.go
sdk/go/testing/conformance.go
sdk/go/testing/export_test.go
sdk/go/pluginsdk/supported_resources.go
sdk/go/pluginsdk/supported_resources_test.go
sdk/typescript/packages/client/src/utils/supported-resources.ts
sdk/typescript/packages/client/src/index.ts
sdk/typescript/packages/client/test/supported-resources.test.ts
PLUGIN_DEVELOPER_GUIDE.md
sdk/go/pluginsdk/README.md
sdk/go/testing/README.md
sdk/typescript/README.md
docs/support-lifecycle.md
docs/vulnerability-source.md
```

## Post-design constitution check

The design adds no field, no price calculation, and no second validator. Generated comments follow `make generate`.
Agent-context files stay untouched on purpose.
