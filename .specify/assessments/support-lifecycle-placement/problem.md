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
  (III), it gives every new field a cross-provider example (II), it follows established patterns (X), and its SDK
  cost is proportionate (XIII).

## Non-Goals

- Choosing or building a date source or a vulnerability source: Flexera, endoflife.date, or
  embedded calendars. The spec defines the contracts, and plugin owners decide what to build.
- Implementing any proto, SDK, plugin, or core change. That is #692, #693, #694, and their
  downstream issues.
- License compliance or a license ledger. finfocus reads positions and never computes them
  (finfocus#2384 non-goals).
- Patching or upgrading resources, and vulnerability management beyond reporting counts.
- Deciding whether aws-public or azure-public widen their data boundaries. That is each plugin
  owner's call.

## Success Metrics

- A verdict is recorded on #691 and in `ROADMAP.md`, and #692, #693, and #694 are updated to match
  (qualitative, binary; baseline: none recorded).
- Every field and RPC the verdict admits has a cross-provider example (constitution II): AWS,
  Azure, GCP, and Kubernetes, or a stated reason a provider has none (qualitative).
- One design spec covers #692, #693, and #694, so they ship as one minor version (binary).
- #692 can start without waiting on flexera#42 (binary; baseline: blocked).

## Cost of Inaction

Phase and license data keeps leaking into free text (`billing_detail`'s "extended support not
priced: …") and into amounts with no label (`cost_breakdown.extended_support`,
`cost_breakdown.license`). Core issues #2387 to #2393, finfocus-action#179, aws-public#512
and #513, azure-public#120, and flexera#44 to #46 stay blocked. Plugins come under pressure to
invent `metadata` keys, which the epic forbids. Each plugin may then solve it differently, and a
later typed field would need a migration.

## Open Questions

- [NEEDS CLARIFICATION: flexera#42. Can Technopedia supply support dates by product and version?
  This decides what a source plugin can fill, not the contract.]
- [NEEDS CLARIFICATION: will aws-public compute support dates itself, or leave them to a source?
  The spec accepts either.]
- [NEEDS CLARIFICATION: which source reports license position beyond Flexera (flexera#43), and
  which reports vulnerability counts (flexera#46)?]
