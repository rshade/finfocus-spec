# Idea Intake: Plan format conventions

- **Slug**: plan-formats
- **Created**: 2026-12-14
- **Source**: pasted text (issue #741, as supplied for this worktree)
- **Type**: new-capability

## Idea (as captured)

> feat(parse): support Terraform Plan JSON, OpenTofu, and CloudFormation ChangeSet parsing via ParseAction
>
> Define conventions, validation, conformance test cases, and Go + TypeScript helpers for `CostParseService`
> (`proto/finfocus/v1/parse.proto`) covering shift-left IaC plan/diff formats (`SOURCE_FORMAT_CLOUDFORMATION`,
> Terraform Plan JSON / OpenTofu plans) exercising the existing `ParseAction` enum
> (`create`/`update`/`replace`/`delete`).
>
> Boundary Check (`CONTEXT.md`): OK — contract & parser SDK helpers; actual parsing/pricing stays in plugins.
> Additional notes: Use existing wire fields and enums, ParseRequest.format is string. Canonical plan identifiers,
> both replacement orders, unchanged and unknown properties, declared template backward compatibility. No new proto
> fields required. Keep changes in parse-related files, dedicated docs and TS exports. No actual parsing, no
> modifications to shared conformance registration, coordinate if needed.

## Restated

Define how plan and change-set results use the existing parse result shape, so hosts and parser plugins agree on
identifiers, change kinds, unchanged resources, and unknown properties. Document bytes stay out of this repository.

## Origin & Context

- **Raised by**: issue #741 on the FinFocus spec roadmap (future tier, as routed for this worktree)
- **Trigger**: `ParseAction` already exists on `ParsedResource`, and the cost-parse guide still treats plan-style
  results as a future plugin concern (`docs/cost-parse.md`)

## First-Glance Unknowns

- [NEEDS CLARIFICATION: which format strings are canonical, given `ParseRequest.format` is a free string]
- [NEEDS CLARIFICATION: whether both Terraform replacement orders share one action]
- [NEEDS CLARIFICATION: whether a change set must list unchanged resources]
- [NEEDS CLARIFICATION: whether declared templates that leave action unset stay valid]
