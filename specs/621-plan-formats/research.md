# Research: Plan format conventions

## Decision: Three format strings, no new proto field

**Decision**: Canonical names are `terraform_plan`, `opentofu_plan`, and `cloudformation_changeset`.
`ParseRequest.format` stays a string. `SourceFormat` is only a vocabulary hint for resource-type resolution:
the first two names map to `SOURCE_FORMAT_TERRAFORM`, and the change-set name maps to
`SOURCE_FORMAT_CLOUDFORMATION`.

**Rationale**: The format grammar already admits these names. The enum comment already treats Terraform and
OpenTofu type strings as one vocabulary. Putting the enum on the request would be a new wire contract.

**Alternatives considered**: Reuse `SourceFormat` as the request format (rejects the issue boundary). One
shared name for Terraform and OpenTofu (plugins could not advertise one tool).

## Decision: Both replacement orders are REPLACE

**Decision**: Tokens `delete`+`create` and `create`+`delete` both map to `PARSE_ACTION_REPLACE`. The order is
not stored.

**Rationale**: `ParseAction` has one replace value. A new field would violate the boundary.

**Alternatives considered**: Map create-then-delete to update (misstates a replacement). Reject one of the
orders (drops legal plans).

## Decision: Conditional CloudFormation replacement is REPLACE

**Decision**: `Modify` + `Conditional` is replace. `Modify` + `False` is update. `Modify` + `True` is replace.
`Add` and `Remove` require an empty replacement word.

**Rationale**: Update means known in-place. Conditional may still replace. Failing closed on a missing
replacement word avoids guessing.

**Alternatives considered**: Map Conditional to update. Leave Conditional unmapped and force every such
resource to be skipped (drops the common signal the issue asked to exercise).

## Decision: Unlisted tokens are unmapped

**Decision**: `read`, `Import`, `Dynamic`, wrong case, and wrong arity return an unmapped error. Plugins omit
those resources and may attach the existing `resource_skipped` warning. Helpers do not read bytes.

**Rationale**: A guessed action would price a data source or an import as a create. Parsing the document
belongs in the plugin.

**Alternatives considered**: Map `read` to unchanged. Map `Import` to unchanged.

## Decision: Stricter checks only for the three names

**Decision**: `ValidateParseResponse` runs the plan identity and action rules only when the format is
canonical. Other formats, including fixtures and declared templates, keep unset action and free native ids.
An empty plan result stays valid.

**Rationale**: FR-008 and the declared-template story. The shared conformance registration is not extended.

**Alternatives considered**: Require an action on every parse result (breaks templates). A second response
validator that callers can forget (the Serve path would not enforce the rule).

## Decision: Identity grammars

**Decision**: Terraform and OpenTofu source ids are managed addresses: optional `module.<ident>` prefixes with
optional indexes, then `<type>.<name>` with optional indexes. An ident starts with a letter or underscore and
continues with letters, digits, underscores, and hyphens. An index is decimal digits or a non-empty quoted
string without backslash, raw quote, or bytes below 0x20. Maximum 2048 bytes. CloudFormation logical ids are
1..255 bytes, an ASCII letter followed by ASCII letters and digits.

**Rationale**: These are the native identities already cited for CloudFormation logical ids, extended to plan
addresses so the two families cannot be swapped. The caps reject pathological strings without a new field.

**Alternatives considered**: Accept any non-empty string for plan formats (FR-002 would be unenforceable).
Accept data-source addresses (those actions are unmapped).

## Decision: Shared case table, zero allocs on the success path

**Decision**: `sdk/go/testing/testdata/plan_format_cases.json` is the one token and identity table. Go and
TypeScript tests both read it. Mapping and identity checks allocate nothing on success. The existing response
validator's fixture benchmark stays on the non-plan path, which only pays a format-name compare.

**Rationale**: Constitution VIII, and the repo pattern used by resource-type patterns.
