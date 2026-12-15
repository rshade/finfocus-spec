# Quickstart: Plan format conventions

Classify tokens in the plugin. Check the result in the host. Do not parse the plan document with these helpers.

## Classify

Terraform and OpenTofu use the same token list. `["delete","create"]` and `["create","delete"]` are both
replace. CloudFormation passes the action and, for modify, the replacement word (`True`, `False`, or
`Conditional`). An unmapped token means skip that resource and emit `resource_skipped`. Do not guess an action.

Use `aws_instance.web` or `module.vpc.aws_subnet.public[0]` as the Terraform or OpenTofu source identity.
Use the logical id, such as `WebServer`, for a change set. Leave action unset for a declared template, and
do not advertise a template under a plan format name.

Proposed configuration goes in attributes for create, update, replace, and unchanged. The removed
configuration goes in attributes for delete. List unresolved paths in `unknown_properties` and omit those
values. Omit unchanged resources, or mark the ones you include as unchanged.

## Check

The Go response check applies the plan rules when `format` is one of the three names. Other formats skip
those rules. TypeScript callers run the plan-resource check themselves; it returns immediately for any other
format name.

## Verify

```bash
go test ./sdk/go/testing/ -count=1 -run 'TestPlanFormat'
go test ./sdk/go/pluginsdk/ -count=1 -run 'TestPlanFormat'
```

From `sdk/typescript/packages/client`, after `npm ci` in `sdk/typescript`:

```bash
npx vitest run test/plan-format.test.ts test/index-exports.test.ts
```

The shared rows live in `sdk/go/testing/testdata/plan_format_cases.json`. The guide is `docs/plan-formats.md`.
