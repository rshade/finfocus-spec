# Implementation Plan: Plan format conventions

**Branch**: `621-plan-formats` | **Date**: 2026-12-14 | **Spec**: [spec.md](spec.md)

**Input**: Feature specification from `/specs/621-plan-formats/spec.md`

## Summary

Publish canonical format names, change-token tables, and source-identity grammars for Terraform Plan JSON,
OpenTofu plans, and CloudFormation change sets. Enforce the plan action and identity rules inside the existing
parse response check only when the format name is canonical. Share one case table between Go and TypeScript.
Do not parse documents, add proto fields, or register cases on the shared conformance suite.

## Technical Context

**Language/Version**: Go 1.27.1 and TypeScript (sdk/typescript client workspace)

**Primary Dependencies**: Existing parse messages, `sdk/go/testing` rules, `pluginsdk` delegates, protobuf-es client

**Storage**: N/A

**Testing**: `go test` for `sdk/go/testing` and `sdk/go/pluginsdk`; vitest for the client workspace

**Target Platform**: Plugin SDK library (Linux CI)

**Project Type**: Specification and SDK helpers

**Performance Goals**: Successful token mapping and identity checks allocate nothing. Non-plan response
validation keeps its current shape aside from one canonical-name compare.

**Constraints**: No new proto fields. No document parser. No edit to shared conformance registration.
No edits to `CLAUDE.md`, `AGENTS.md`, or `GEMINI.md` in this change (the plan's agent-context script is skipped
on purpose; those files are coordinated separately).

**Scale/Scope**: Three format names, one shared case table, Go and TypeScript helpers, one guide.

## Constitution Check

*GATE: Must pass before Phase 0 research. Re-check after Phase 1 design.*

- **I. Proto first**: Pass with no proto edit. The wire contract already has `format`, `source_id`,
  `unknown_properties`, and `ParseAction`. Research records why a new field is rejected.
- **II. Multi-provider examples**: Pass. This is not a billing mode. Descriptors stay provider-agnostic.
  The two plan families cover Terraform/OpenTofu (any cloud type string) and CloudFormation.
- **III. No calculation**: Pass. Helpers classify tokens. They do not price delete, replace, or unchanged.
- **IV. Separation**: Pass. Parsing stays in plugins. This repo does not call cloud APIs.
- **V. Test-first**: Pass. The shared case table and the response cases are the tests. They fail until the
  helpers exist. No proto change is required to make them pass.
- **VI. Wire compatibility**: Pass. Non-plan results, including unset action, stay valid. `buf breaking` is
  unchanged because proto files are unchanged.
- **VII. Documentation**: Pass via `docs/plan-formats.md`, the cost-parse pointer, the doc index, and the
  short SDK notes. `CHANGELOG.md` is left to release-please.
- **VIII. Performance**: Pass. Success-path mapping and identity scans do not allocate. A benchmark covers them.
- **IX. Validation**: Pass. The rule sits in `sdk/go/testing` and the Serve path already calls
  `ValidateParseResponse`.
- **X. Patterns**: Pass. `pluginsdk` delegates. TypeScript reads the Go case table.
- **XI. Headers**: Pass. New Go and TypeScript sources carry the Apache header.
- **XII. Capabilities**: Pass. No new capability. Advertising a plan format still uses parse metadata.

Post-design result: all gates pass. No constitutional exception.

## Project Structure

### Documentation (this feature)

```text
specs/621-plan-formats/
├── plan.md
├── research.md
├── data-model.md
├── quickstart.md
├── contracts/plan-formats.md
├── tasks.md
└── checklists/
    ├── requirements.md
    └── conventions.md
```

### Source Code (repository root)

```text
sdk/go/testing/plan_format.go
sdk/go/testing/plan_format_test.go
sdk/go/testing/plan_format_benchmark_test.go
sdk/go/testing/testdata/plan_format_cases.json
sdk/go/testing/parse.go                         # plan guard at the end of ValidateParseResponse
sdk/go/pluginsdk/plan_format.go                 # delegates and sentinels
sdk/go/pluginsdk/plan_format_test.go
sdk/typescript/packages/client/src/utils/plan-format.ts
sdk/typescript/packages/client/src/index.ts
sdk/typescript/packages/client/test/plan-format.test.ts
sdk/typescript/packages/client/test/index-exports.test.ts
docs/plan-formats.md
docs/cost-parse.md
docs/README.md
```

## Complexity Tracking

No constitutional violations.

Agent-context update: skipped. `update-agent-context.sh` rewrites shared `CLAUDE.md`, `AGENTS.md`, and
`GEMINI.md`, which this change leaves untouched.
