# Idea Research: Plan format conventions

- **Slug**: plan-formats
- **Created**: 2026-12-14
- **Evidence confidence (overall)**: medium

Official vendor pages were not fetched. Their hosts are outside the assessment URL allowlist, so token spellings
below are marked assumption. The local contract evidence is high confidence.

## Users & Demand

- Plugin authors and hosts need one meaning for plan-style `ParsedResource.action` values. The field has existed
  since the parse service, and the guide still says a future plugin may set it.
  [source: `proto/finfocus/v1/parse.proto` comments on `ParsedResource.action` and `ParseAction`;
  `docs/cost-parse.md` "Optional action hint"] (confidence: high)
- Roadmap item #741 asks for conventions, validation, conformance cases, and SDK helpers for Terraform Plan JSON,
  OpenTofu plans, and CloudFormation change sets, and it names the existing action enum.
  [source: pasted issue #741; `ROADMAP.md` entry for #741] (confidence: high)
- `CONTEXT.md` places parsing and pricing in plugins. This repository defines the contract and helper checks.
  [source: `CONTEXT.md` "No Direct Cloud API Consumption" and "No Financial Logic/Calculation"] (confidence: high)

## Prior Art

- `CostParseService` already carries `format` as a 1..32 byte string, `source_id`, `unknown_properties`, and
  `ParseAction` including `NO_CHANGE`. Response validation accepts the zero action and rejects unknown numbers.
  [source: `proto/finfocus/v1/parse.proto`; `sdk/go/testing/parse.go` `ValidateParseResponse`] (confidence: high)
- `SourceFormat` is a different enum, used when resolving resource type strings. Its Terraform value is documented
  as covering OpenTofu type strings, and CloudFormation is a separate value. `ParseRequest` does not use that enum.
  [source: `proto/finfocus/v1/enums.proto` `SourceFormat`] (confidence: high)
- Shared parser conformance (`RunCostParseConformance`) checks structure for a caller's own format. It does not
  encode vendor plan tokens. [source: `sdk/go/testing/README.md` "Cost parser conformance"] (confidence: high)
- Go rules live in `sdk/go/testing` and `pluginsdk` delegates. TypeScript helpers mirror small readers and share
  case tables under `sdk/go/testing/testdata/`. [source: `sdk/go/pluginsdk/parse.go`;
  `sdk/typescript/packages/client/test/supported-resources.test.ts`] (confidence: high)

## Market & Context

- Hosts that want shift-left cost signals today each invent a mapping from plan actions to a priceable resource.
  Doing nothing leaves `ParseAction` unused and lets two plugins disagree on replace and on source identity.
  [source: `docs/cost-parse.md` lines describing plan-style input as future work; ASSUMPTION that hosts diverge
  without a written table] (confidence: medium)
- Terraform plan JSON represents replace as an ordered pair, destroy-then-create or create-then-destroy.
  OpenTofu publishes the same plan JSON shape. CloudFormation change sets use Add, Modify, and Remove, plus a
  replacement flag of True, False, or Conditional. [ASSUMPTION: published plan and change-set schemas; not
  re-fetched this session] (confidence: medium)

## Data & Constraints

- No new proto field is available for replacement order or for a native action string. Both replace orders must
  share `PARSE_ACTION_REPLACE` if they are represented at all. [source: issue boundary notes; `parse.proto`
  field numbers] (confidence: high)
- Format names must match `[a-z][a-z0-9_-]*` and be 1..32 bytes. [source: `parse.proto` `format` comment and
  `ValidateParseRequest`] (confidence: high)
- Unknown properties are already required to be unique, dot-separated, and absent from attributes, including null.
  [source: `parse.proto` `unknown_properties`; `validateParseUnknowns`] (confidence: high)
- Declared-template parsers are required to leave action unset, and hosts must not require it for those results.
  [source: `docs/cost-parse.md` "Optional action hint"] (confidence: high)
- A full document parser would read untrusted vendor JSON and would violate the boundary that parsing stays in
  plugins. [source: `CONTEXT.md`; issue boundary notes] (confidence: high)

## Evidence Against the Idea

- The replace-order distinction is real for Terraform lifecycle (`create_before_destroy`) and cannot be recovered
  from a single `REPLACE` value. Shipping the mapping drops that distinction on purpose.
  [ASSUMPTION on the lifecycle flag; high confidence that the enum has no order field]
- CloudFormation `Conditional` replacement is not yet known to be a replacement. Mapping it to `REPLACE` can
  overstate an in-place change. Mapping it to `UPDATE` can understate a replacement. Either choice is a judgment.
  [ASSUMPTION]
- Vendor tokens can gain new values. A closed table will reject them until this spec is revised. That is safer
  than guessing, and it is also a maintenance burden. [ASSUMPTION]
- Helpers that do not parse bytes do not prove a plugin read a plan correctly. Conformance can lock the table,
  not a vendor document. [source: issue boundary "No actual parsing"] (confidence: high)

## Gaps & Open Questions

- Resolved for the handoff, not left open: canonical names are `terraform_plan`, `opentofu_plan`, and
  `cloudformation_changeset`. Both replace orders are `REPLACE`. Conditional CloudFormation replacement is
  `REPLACE`. Unlisted tokens are unmapped. Unchanged resources may be omitted. Declared templates stay unset.
- [NEEDS CLARIFICATION: none that block a concept. Vendor pages were not re-fetched; the normative token table
  is defined by this repository.]

## Sources

- `proto/finfocus/v1/parse.proto` (repo path)
- `proto/finfocus/v1/enums.proto` (repo path)
- `docs/cost-parse.md` (repo path)
- `CONTEXT.md` (repo path)
- `ROADMAP.md` (repo path)
- `sdk/go/testing/parse.go` (repo path)
- pasted issue #741 (user supplied; no fetch). Policy: not a URL.
