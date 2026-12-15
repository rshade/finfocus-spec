# Contract: Plan format conventions

Normative companion to [spec.md](../spec.md). Helpers implement this table. They do not parse documents.

## Format names

| Name | Vocabulary hint |
| --- | --- |
| `terraform_plan` | Terraform / OpenTofu resource-type vocabulary |
| `opentofu_plan` | Terraform / OpenTofu resource-type vocabulary |
| `cloudformation_changeset` | CloudFormation resource-type vocabulary |

Any other format name has no vocabulary hint. The plan-result rules do not apply to it.

## Token table

Terraform and OpenTofu (`MapTerraformPlanActions`, also used for `opentofu_plan`):

| Tokens | Result |
| --- | --- |
| `no-op` | unchanged |
| `create` | create |
| `update` | update |
| `delete` | delete |
| `delete`, `create` | replace |
| `create`, `delete` | replace |
| `read`, empty, 3 or more words, any other word | unmapped plan action |

CloudFormation change set (`MapCloudFormationChange`):

| Action | Replacement | Result |
| --- | --- | --- |
| `Add` | empty | create |
| `Remove` | empty | delete |
| `Modify` | `False` | update |
| `Modify` | `True` | replace |
| `Modify` | `Conditional` | replace |
| `Import` | any | unmapped plan action |
| `Dynamic` | any | unmapped plan action |
| `Add` or `Remove` | non-empty | unmapped plan action |
| `Modify` | empty or any other word | unmapped plan action |
| more than two words | | unmapped plan action |

Classifying a non-plan format name fails as invalid plan format. A successful classification returns only the
action. The zero action is not a successful classification.

## Identities

| Format | Accept | Reject |
| --- | --- | --- |
| `terraform_plan`, `opentofu_plan` | `aws_instance.web`, `module.vpc.aws_subnet.public[0]`, `module.child["a"].aws_instance.web["b"]` | `data.aws_ami.ubuntu`, `WebServer`, empty, longer than 2048 bytes |
| `cloudformation_changeset` | `WebServer`, `A`, a 255-byte letter-led id | `web-server`, `aws_instance.web`, empty, 256 bytes, a leading digit |

## Response rule

For a canonical plan format, after the existing response checks:

- Each returned resource has an action other than unset.
- Each returned source identity matches the format grammar.
- If both fail, the error names the unset action.
- Zero resources is success.

Sentinels, wrapped by the existing invalid-response sentinel where the response check reports them:

- `invalid plan format`
- `unmapped plan action`
- `invalid plan source id`
- `plan action required`

## Non-goals restated

No document bytes are inspected. No price is computed. The shared parser conformance registration does not
gain a plan scenario. Plugins omit unmapped resources themselves.
