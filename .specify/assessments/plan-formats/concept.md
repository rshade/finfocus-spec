# Concept: Plan format conventions

- **Slug**: plan-formats
- **Created**: 2026-12-14
- **Recommended option**: Convention table and checks

## Options

### Option A — Convention table and checks

- **Sketch**: Name three format strings. Publish the token-to-action table, the identity grammar, and the
  rules for unchanged and unknown values. Shared checks accept a result only when a named plan format follows
  that table. Declared templates are unchanged. No document bytes are read.
- **Appetite**: small
- **Trade-offs**: Plugins can classify a change without waiting for a parser, and hosts can reject a drifted
  result. The table cannot prove that a plugin read the document correctly. Replacement order is not stored.
- **Rabbit holes**: Growing the table into a JSON parser, or registering the cases on the shared conformance
  suite, which every plugin run would then have to satisfy.

### Option B — Do nothing

- **Sketch**: Leave the action field optional and undocumented beyond "a future plugin may set it."
- **Appetite**: small
- **Trade-offs**: No compatibility risk. The problem in `problem.md` remains, and the roadmap item stays open.
- **Rabbit holes**: None.

### Option C — In-repo plan parsers

- **Sketch**: Accept plan JSON and change-set JSON in the SDK and emit resources directly.
- **Appetite**: large
- **Trade-offs**: Hosts would get resources without a plugin. It breaks the boundary that parsing stays in
  plugins, it takes on untrusted vendor bytes, and it churns whenever a vendor adds a token.
- **Rabbit holes**: Schema drift, filesystem path mode, and pricing behavior for delete and replace.

## Recommendation

Option A. It meets the goals and the success metrics within a small appetite, and it respects the non-goals.
Option C solves a different problem than the one defined. Option B leaves the action field unused.

## Out of Scope (for the recommended option)

- Document parsing and price calculation
- New wire fields
- Shared conformance-suite registration
- Helm, Kustomize, and Pulumi plan formats
- Preserving Terraform replacement order

## Assumptions to Validate

- The three format strings fit the existing format grammar and are not already reserved by a shipped parser
  in this repository
- Classifying Conditional replacement as replace is the conservative reading hosts need
- Omitting an unchanged resource stays a valid empty or partial result
- Applying the stricter action and identity rules only for the three names leaves fixture and template
  results valid
