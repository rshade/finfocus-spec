# Implementation Plan: JSON-LD for carbon, recommendation, and allocation records

**Branch**: `617-jsonld-records` | **Date**: 2026-12-14 | **Spec**: [spec.md](./spec.md)

**Input**: Feature specification from `specs/617-jsonld-records/spec.md`

## Summary

Extend `sdk/go/jsonld` so one serializer writes CarbonEmissionRecord, Recommendation, and
AllocationRow as JSON-LD. Free-form personal text is hashed by default. Impact-metric deltas are a
non-money presentation of published values. NDJSON sits beside the existing JSON-array stream.
No protobuf or TypeScript change.

## Technical Context

**Language/Version**: Go 1.27.1 (go.mod)

**Primary Dependencies**: google.golang.org/protobuf, existing `sdk/go/jsonld` (no new module)

**Storage**: N/A. Stateless serialization. The only new bytes are the caller's output buffer.

**Testing**: `go test ./sdk/go/jsonld/` and `golangci-lint run ./sdk/go/jsonld/...`

**Target Platform**: Library consumed by hosts and plugins

**Performance Goals**: Report measured ns/op and allocs/op. Do not claim zero allocations.

**Constraints**: No proto change. Do not import `pluginsdk` or `sdk/go/testing` (jsonld stays
proto-only). Personal hash must not reveal requester details. Deltas must not enter money fields.
120-character lines. Apache 2.0 header on new Go files. Do not edit generated code.

**Scale/Scope**: Three document types, one privacy option, six NDJSON entry points, package docs,
and four example files.

## Constitution Check

*GATE: Must pass before Phase 0 research. Re-check after Phase 1 design.*

| Principle | Status | Notes |
| --- | --- | --- |
| I. Proto first | Pass | No proto change. Serializers consume existing messages. |
| II. Multi-provider | Pass | Examples use the provider-neutral name `example`. No billing mode added. |
| III. Spec consumes | Pass | The delta is projected minus current only when both sides were published with the same unit. It is not added to savings or any other money field. A missing side is not zero. |
| IV. Separation | Pass | Encoding stays in `sdk/go/jsonld`. No host application logic. |
| V. Test first | Pass | Records tests cover zero, privacy, delta, unit mismatch, allocation id, and NDJSON limits. |
| VI. Backward compatibility | Pass | New methods and one option defaulting to false. Array stream and requester details unchanged. |
| VII. Documentation | Pass | `doc.go`, package README, `examples/jsonld/`. Shared agent files are out of this change. |
| VIII. Performance | Pass | Benchmarks recorded in the README from one measured run. JSON encoding allocates. |
| IX. Observability | Pass | Validation errors name the field. Hashed text is not copied into the error. |
| X. Patterns | Pass | Same context, omit-empty, `sha256:` digest, and nil-versus-zero presence as billing records. |
| XI. Headers | Pass | New Go files carry the Apache 2.0 header. Existing jsonld files are not retrofitted. |
| XII. Capabilities | N/A | No RPC or capability. |
| XIII. SDK sync | N/A | No proto change, and there is no TypeScript JSON-LD package. |
| XIV. Doc integrity | Pass | Exported methods are documented. Examples were generated from the serializer. |

Post-design re-check: unchanged. The delta stays out of money fields. NDJSON does not mutate
serializer options.

## Project Structure

### Documentation (this feature)

```text
specs/617-jsonld-records/
├── plan.md
├── research.md
├── data-model.md
├── quickstart.md
├── contracts/jsonld-records.md
├── tasks.md
└── checklists/requirements.md
```

### Source Code (repository root)

```text
sdk/go/jsonld/
├── carbon_emission.go
├── recommendation.go
├── recommendation_action.go
├── recommendation_impact.go
├── recommendation_resource.go
├── allocation_row.go
├── records_fields.go
├── ndjson.go
├── records_test.go
└── records_benchmark_test.go
examples/jsonld/
├── carbon_emission.jsonld
├── carbon_emissions.ndjson
├── recommendation.jsonld
└── allocation_row.jsonld
```

**Structure Decision**: New files in the existing `jsonld` package. Shared field helpers live in
`records_fields.go` so the three serializers do not copy the finite-number and hash rules.
`update-agent-context.sh` is not run; shared agent files stay untouched.

## Complexity Tracking

No constitution violations.
