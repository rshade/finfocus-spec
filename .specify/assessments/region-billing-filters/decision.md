# Decision: Region and billing-mode pre-filters

- **Slug**: region-billing-filters
- **Decided**: 2026-12-14
- **Verdict**: go
- **Artifacts reviewed**: intake.md | research.md | problem.md | concept.md

## Scorecard

| Criterion | Rating | Justification |
|-----------|--------|---------------|
| Problem validity | strong | Hosts can skip on resource kind and cannot skip on region or billing mode, while the lists already exist and are rejected |
| Evidence strength | adequate | The reservation, the manifest rules, and the issue notes are in the tree. No call-volume measurement |
| Value vs. inaction | adequate | Skipping a plugin that excluded the request saves a `Supports` call. Doing nothing keeps that call and rejects a filled list |
| Feasibility / appetite | strong | No new field numbers. The manifest already defines the values. Both SDKs already have the type-only helper to extend |
| Strategic fit | strong | A stateless routing hint. Orchestration stays in finfocus-core. `Supports` stays the authority, which matches the constitution's separation of spec and core |
| Risk posture | strong | Empty lists and omitted request dimensions keep today's "ask the plugin" result. Lifecycle and vulnerability stay restricted. The wire format is unchanged |

## Verdict & Rationale

Go. The problem is the empty-list reservation on a message that already carries the two lists, and the issue states the
behavior that keeps existing announcements working. Evidence is the code and the prior specs, which is enough to
specify. The recommended concept is option A.

## If go — Handoff to `/speckit-specify`

- **Problem**: Pricing announcements cannot name regions or billing modes, so hosts cannot skip a plugin on those
  dimensions before asking it.
- **Chosen approach**: Optional exact lists on the pricing announcement only. Empty list means no hint. An omitted
  request dimension does not exclude the plugin. An explicit billing mode is matched as given. `Supports` stays final.
  Type-only helpers stay. Lifecycle and vulnerability lists stay empty.
- **In scope / out of scope**: In scope are the pricing announcement, both SDK helpers, the mock, the existing
  conformance check, and the docs that describe the empty-list rule. Out of scope are patterns, a billing mode on the
  resource, manifest schema edits, and filters on the other two coverage maps.
- **Success metrics**: Known exclusions skip. Unknown dimensions and empty lists do not. Kind-only announcements and the
  other two maps keep their current accept and reject results.
- **Carried-forward open questions**: None. Clarification is not required.
