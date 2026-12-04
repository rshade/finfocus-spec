# Problem Definition: Where Support-Lifecycle Data Lives in the Spec

- **Slug**: support-lifecycle-placement
- **Created**: 2026-12-04
- **Inputs used**: intake.md, research.md

## Problem Statement

Pricing plugins already price a resource differently by support phase and by license model, but
the spec gives them no typed way to report the phase, when it changes, what the next phase costs,
or which license model they priced. Hosts therefore cannot warn before a price rises at the end of
standard support. They cannot tell "bring your own license" from "no license", and every piece of
the ITAM epic that depends on this has nowhere to read it from.

## Affected Users & Stakeholders

- **Users**:
  - finfocus users who run managed databases, caches, and Kubernetes clusters (EKS, RDS,
    ElastiCache, AKS). Their projected cost rises when a version leaves standard support, with no
    warning and no date (research: aws-public PR 520, azure-public `aks.go`).
  - finfocus users on bring-your-own-license or Azure Hybrid Benefit. Their license choice is
    priced but not reported, so a host cannot show it or compare it with the alternative
    (research: aws-public PR 521, azure-public `cost.go:327`).
- **Stakeholders**:
  - Repository owner: decides the spec shape and owns every gated repo.
  - Pricing plugin maintainers (aws-public, azure-public). They must either supply phase dates or
    leave them empty, which touches their "Data Source of Truth" and "No Bulk Data Embedding"
    boundaries.
  - finfocus core: consumes the data for #2387 to #2393 and must not hold provider logic.
  - Potential date sources: Flexera (flexera#42 open) and an endoflife.date-backed plugin (not
    filed). Whether they get their own contract depends on this decision.
  - Scorer plugins: #694 reuses the support phase as ranking context.

## Goals

- One agreed placement for support phase, phase dates, phase prices, and license model, so #692,
  #693, and #694 can be designed together as one minor version.
- Plugins that price by phase or license can report what they priced in typed form, without
  `metadata` keys.
- Phase dates can come from whoever actually has a support calendar, without forcing a pricing
  plugin to break its own data boundary.
- The decision keeps the spec within its constitution: it stores values and never calculates them
  (III), it does not add one-off fields (II), it follows established patterns (X), and its SDK
  cost is proportionate (XIII).

## Non-Goals

- Choosing or building a date source: Flexera, endoflife.date, or embedded calendars.
- Implementing any proto, SDK, plugin, or core change. That is #692, #693, #694, and their
  downstream issues.
- License compliance or a license ledger. finfocus reads positions and never computes them
  (finfocus#2384 non-goals).
- Patching or upgrading resources, and vulnerability management.
- Deciding whether aws-public or azure-public widen their data boundaries. That is each plugin
  owner's call.

## Success Metrics

- A verdict is recorded on #691 and in `ROADMAP.md`, and #692 and #693 are updated to match
  (qualitative, binary; baseline: none recorded).
- Every field the verdict admits has at least two providers or plugins that would fill it today
  (baseline: phase prices in 2, aws-public and azure-public; license model in 2, the same; phase
  dates in 0; license entitlements in 1, Flexera, unconfirmed).
- The verdict names the condition that would change it, so a later answer from flexera#42 or a new
  lifecycle source does not reopen the whole question (qualitative).
- #692 can start without waiting on flexera#42 (binary; baseline: blocked).

## Cost of Inaction

Phase and license data keeps leaking into free text (`billing_detail`'s "extended support not
priced: …") and into amounts with no label (`cost_breakdown.extended_support`,
`cost_breakdown.license`). Core issues #2387 to #2391 and #2393, finfocus-action#179, aws-public#512
and #513, azure-public#120, and flexera#44 to #46 stay blocked. Plugins come under pressure to
invent `metadata` keys, which the epic forbids. Each plugin may then solve it differently, and a
later typed field would need a migration.

## Open Questions

- [NEEDS CLARIFICATION: flexera#42. Can Technopedia supply support dates by product and version?]
- [NEEDS CLARIFICATION: will the aws-public and azure-public owners accept a small embedded support
  calendar inside their data boundaries?]
- [NEEDS CLARIFICATION: is an endoflife.date-backed lifecycle-source plugin wanted, as a second
  date source?]
- [NEEDS CLARIFICATION: does any source besides Flexera report license position (flexera#43)?]
