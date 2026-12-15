# Data Model: Plan format conventions

No new messages or fields. The rules constrain values already carried by `ParseRequest.format` and
`ParsedResource`.

## Plan format name

- Field: `ParseRequest.format` (string, existing grammar).
- Canonical values: `terraform_plan`, `opentofu_plan`, `cloudformation_changeset`.
- Any other value, including a declared-template name, is not a plan format.
- Vocabulary hint, not a request field: the first two names correspond to `SOURCE_FORMAT_TERRAFORM`.
  The change-set name corresponds to `SOURCE_FORMAT_CLOUDFORMATION`. Callers that do not have a plan
  format get an absent hint.

## Change tokens

Ordered list of exact, case-sensitive words.

| Format family | Shape | Examples |
| --- | --- | --- |
| Terraform and OpenTofu | 1 word, or 2 words for replace | `no-op`, `create`, `update`, `delete`, `delete`+`create`, `create`+`delete` |
| CloudFormation change set | 1 word, or action plus replacement for modify | `Add`, `Remove`, `Modify`+`False`, `Modify`+`True`, `Modify`+`Conditional` |

Unlisted words and the wrong arity do not produce an action.

## Plan action

Existing `ParsedResource.action`.

| Tokens | Action |
| --- | --- |
| `no-op` | unchanged |
| `create`, `Add` | create |
| `update`, `Modify`+`False` | update |
| `delete`, `Remove` | delete |
| `delete`+`create`, `create`+`delete`, `Modify`+`True`, `Modify`+`Conditional` | replace |
| unset, on a non-plan format | unset, still valid |
| unset, on a returned plan resource | invalid |

## Canonical source identity

Existing `ParsedResource.source_id`.

- Plan address (Terraform and OpenTofu), 1..2048 bytes: zero or more `module.<ident>` prefixes, each with
  zero or more indexes, then `<type>.<name>` with zero or more indexes. Idents start with a letter or
  underscore. Indexes are `[digits]` or `["text"]`. Quoted text is non-empty and has no backslash, quote,
  or byte below 0x20.
- Logical id (CloudFormation), 1..255 bytes: an ASCII letter followed only by ASCII letters and digits.
- Data-source addresses are outside the plan-address grammar.
- Uniqueness and non-emptiness stay the existing response rules.

## Unknown and unchanged properties

Existing `unknown_properties` and descriptor attributes. No new encoding.

- A listed path is unresolved and absent, including null.
- A known zero, false, or empty string may sit in attributes.
- An omitted known property is neither unknown nor a deletion.
- Create, update, replace, and unchanged attributes are the proposed configuration.
- Delete attributes are the configuration being removed.
- A plan result may omit unchanged resources. Inclusion uses the unchanged action.

## Validation states

1. Existing response checks run for every format (descriptor, identity presence and uniqueness, unknown-path
   absence, known action number, warnings, expiry).
2. Only a canonical plan format then requires a non-unset action and a grammar-matching identity on each
   returned resource. Action is reported first.
3. Zero resources skip step 2 and remain valid.

## Relationships

- One format name classifies many resources.
- One resource has one action and one source identity.
- Token order for replace is not a stored relationship.
