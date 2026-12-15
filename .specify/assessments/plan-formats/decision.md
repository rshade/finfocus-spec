# Decision: Plan format conventions

- **Slug**: plan-formats
- **Decided**: 2026-12-14
- **Verdict**: go
- **Artifacts reviewed**: intake.md | research.md | problem.md | concept.md

## Scorecard

| Criterion | Rating | Justification |
|-----------|--------|---------------|
| Problem validity | strong | The action field exists and the guide still treats plan results as undefined. |
| Evidence strength | adequate | The local contract is cited. Vendor spellings are assumptions adopted as the normative table. |
| Value vs. inaction | strong | Waiting lets plugins diverge on identity and replace. |
| Feasibility / appetite | strong | Option A uses existing fields and stays inside a small appetite. |
| Strategic fit | strong | Matches the constitution: no pricing math, plugins own parsing, helpers stay in the SDKs. |
| Risk posture | adequate | Order is dropped on purpose. Conditional replacement is an explicit conservative mapping. New tokens fail closed. |

## Verdict & Rationale

Go. The problem is real, the local contract can express the answer, and Option A does it without a new wire
field or a document parser. Evidence is adequate because the behavior this repository will enforce is the
table it publishes; it does not depend on an unfetched vendor page staying unchanged. Risks are named: replace
order is not preserved, Conditional maps to replace, and unknown vendor tokens are rejected.

## If needs-clarification

- **Blocking questions**: none
- **Revisit stage**: n/a

## If go — Handoff to `/speckit-specify`

- **Problem**: Plan and change-set results have no shared reading of identity, change kind, unchanged
  resources, or unknown properties.
- **Chosen approach**: Option A, a convention table and checks for three format names, with no document parsing.
- **In scope / out of scope**: In scope are the three format names, both replacement orders as one replace
  action, canonical identities, unchanged and unknown properties, and declared-template compatibility.
  Out of scope are parsing bytes, pricing, new proto fields, and shared conformance registration.
- **Success metrics**: The shared token table is total for its rows. Template results with no action stay
  valid. An empty plan result stays valid. Both replacement orders classify as replace.
- **Carried-forward open questions**: none. Clarification during specify is not required.
