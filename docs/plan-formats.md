# Plan formats

`CostParseService` can describe a shift-left plan without a new wire field. Three `ParseRequest.format` names
use `ParsedResource.action` and a canonical `source_id`. Helpers classify change tokens. They do not read
Terraform, OpenTofu, or CloudFormation bytes, and they do not calculate a price. Document parsing stays in the
plugin. The shared parser conformance suite is unchanged; these cases live in
`sdk/go/testing/testdata/plan_format_cases.json`.

| Format name | Document the plugin reads | Resource-type vocabulary |
| --- | --- | --- |
| `terraform_plan` | Terraform plan JSON | `SOURCE_FORMAT_TERRAFORM` |
| `opentofu_plan` | OpenTofu plan JSON | `SOURCE_FORMAT_TERRAFORM` |
| `cloudformation_changeset` | CloudFormation change set | `SOURCE_FORMAT_CLOUDFORMATION` |

The vocabulary hint is for callers that still resolve native type strings. The request format stays a string.
`ParsedResource.resource.resource_type` remains the priceable type token.

Any other format name, including a CloudFormation template, Helm chart, or Kustomize tree, is not a plan
format. Those parsers leave `action` unset. Hosts must not require it there.

## Change tokens

Token match is case-sensitive. An unlisted token is unmapped. Omit that resource and emit `resource_skipped`.
Do not invent an action. `read` (a Terraform data source), `Import`, and `Dynamic` are unmapped.

Terraform and OpenTofu share one table. Both replacement orders are `REPLACE`. The order is not stored.

| Tokens | Action |
| --- | --- |
| `no-op` | `NO_CHANGE` |
| `create` | `CREATE` |
| `update` | `UPDATE` |
| `delete` | `DELETE` |
| `delete`, `create` | `REPLACE` |
| `create`, `delete` | `REPLACE` |

CloudFormation uses the change-set action and, for `Modify`, the replacement word. `Add` and `Remove` are
unmapped when a replacement word is present. `Modify` is unmapped without `True`, `False`, or `Conditional`.

| Action | Replacement | Parse action |
| --- | --- | --- |
| `Add` | empty | `CREATE` |
| `Remove` | empty | `DELETE` |
| `Modify` | `False` | `UPDATE` |
| `Modify` | `True` | `REPLACE` |
| `Modify` | `Conditional` | `REPLACE` |

`Conditional` is replace so a possible replacement is not reported as a guaranteed in-place update. When the
deciding property is unresolved, list it in `unknown_properties`.

## Source identity

Terraform and OpenTofu use the managed resource address, at most 2048 bytes. Examples: `aws_instance.web`,
`module.vpc.aws_subnet.public[0]`, `module.child["a"].aws_instance.web["b"]`. A name starts with a letter or
underscore and may contain letters, digits, underscores, and hyphens. An index is decimal digits or a
non-empty quoted string. Quoted text may contain spaces and non-ASCII characters. It may not contain a
backslash, a raw quote, or a byte below 0x20. Data-source addresses such as `data.aws_ami.ubuntu` are rejected.

CloudFormation uses the logical id, 1 to 255 bytes: an ASCII letter followed only by ASCII letters and digits.
`WebServer` is valid. `web-server` and `aws_instance.web` are not.

A returned plan resource with no action is invalid. When the action is unset and the identity is also wrong,
the error names the unset action. A plan result with zero resources is valid.

## Unchanged and unknown properties

A change set or plan may omit unchanged resources. Omission is not deletion. A resource you include and that
does not change uses `NO_CHANGE`.

Unresolved values are listed in `unknown_properties` and are absent from attributes, including null. A known
zero, false, or empty string stays in attributes. An omitted known property is neither unknown nor a deletion.

For `CREATE`, `UPDATE`, `REPLACE`, and `NO_CHANGE`, attributes are the proposed configuration. For `DELETE`,
attributes are the configuration being removed. How a host prices any of those actions is the host's concern.

## Declared templates

Do not advertise a template under a plan format name. A result whose format is `cfn`, `helm`, `kustomize`, or
any other non-plan name keeps today's rules: unset action is valid, and the source id is the format's existing
native identity, such as a logical id or `Deployment/api`.

Go `ValidateParseResponse` applies the plan rules only for the three names. TypeScript
`validatePlanResources` returns immediately for every other name.
