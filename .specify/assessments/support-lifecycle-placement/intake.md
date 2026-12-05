# Idea Intake: Where Support-Lifecycle Data Lives in the Spec

- **Slug**: support-lifecycle-placement
- **Created**: 2026-12-04
- **Source**: <https://github.com/rshade/finfocus-spec/issues/691> (host: github.com, policy: allowlisted)
- **Type**: exploration

## Idea (as captured)

GitHub issue #691, opened 2026-12-03, open, no comments before this run. Labels: `spike`,
`cross-repo`, `timebox/1d` (no roadmap tier). Title: "spike: where should support-lifecycle data
live in the spec?". Fetched with `gh issue view` (no query or fragment). No secrets were present.

Quoted body (wording preserved, trimmed of the "Before starting" checklist, which is process
guidance rather than the idea):

> ## Question
>
> Plugins can price extended support (aws-public prices EKS extended support
> today). Nothing in the spec says when a resource moves between support phases,
> or what it will cost afterwards. Where should that live?
>
> The deliverable is a decision, not code.
>
> ## Evidence (origin/main)
>
> - `GetProjectedCostResponse` (`costsource.proto:429-661`) ends at
>   `on_demand_equivalent_monthly_cost = 18`; the next free tag is 19.
>   `EstimateCostResponse` (1444-1521) ends at 8.
> - No message models a price that changes on a date. `expires_at` is data
>   staleness. `GrowthType` (`enums.proto:124`) is a per-period rate.
>   `PriceOption.term` is a string. Only FOCUS commitment records have period
>   dates (`focus.proto:558-577`).
> - The name "lifecycle" is taken twice: `LifecycleEvent` (costsource 2086,
>   recommendation history) and `FocusContractCommitmentLifecycleStatus`
>   (focus.proto 59). A new message should not reuse it bare; for example,
>   `SupportLifecycle`.
> - `cost_breakdown` (field 15) can hold an `extended_support` key, but not
>   dates.
>
> ## Options
>
> 1. **Fields on the cost responses:** `SupportLifecycle support_lifecycle = 19`
>    on `GetProjectedCostResponse` and `= 9` on `EstimateCostResponse`. Contents:
>    current phase (standard, extended, end of life), each phase's start and end
>    dates, and the monthly cost in the next phase. Pricing plugins own the dates.
> 2. **A lifecycle-source service:** a service with no prices that returns
>    phases and dates per product and version, from a catalog such as
>    endoflife.date or Flexera Technopedia. Core joins it with pricing plugins'
>    phase prices, the way usage sources carry no prices.
> 3. **Both:** a pricing plugin can fill option 1 directly. Core fills it from a
>    lifecycle source when the pricing plugin does not.
> 4. **`metadata` keys only.** Rejected unless the others fail: untyped.
>
> Also decide how a license model is flagged (license-included vs
> bring-your-own-license). `cost_breakdown.license` can only imply it by amount.
>
> ## Inputs
>
> - Flexera spike rshade/finfocus-plugin-flexera#42 (whether Technopedia can supply dates).
> - Plugin boundaries: aws-public's "Data Source of Truth" lists only the AWS
>   Price List and CCF; aws-ce forbids financial modeling; azure-public forbids
>   bulk data embedding.
>
> ## Done when
>
> A verdict is recorded here and in ROADMAP.md, and #692 and #693 are
> updated to match.

The trimmed checklist asks the assessor to confirm the question is still open, re-check the cited
inputs, keep any resulting field within the issues' own no-one-off rule and constitution II's cross-provider
examples, and weigh option 2
against "Follow Established Patterns" (X) and SDK synchronization (XIII).

## Restated

Decide where the spec should carry the support phase of a priced resource (standard, extended,
end of life), the dates the phase changes, and the cost after the change. Decide also how a cost
response says which license model was priced. The output is a placement decision that issues #692, #693,
and #694 implement.

## Origin & Context

- **Raised by**: the repository owner, as the spec gate of the ITAM and lifecycle cost epic
  (rshade/finfocus#2384, Phase 2).
- **Trigger**: plugins already price extended support and license variants. aws-public prices EKS
  extended support, and RDS and ElastiCache extended support through
  `cost_breakdown.extended_support` (aws-public PR 520, merged 2026-12-04). aws-public prices RDS
  by license model (PR 521). azure-public prices Azure Hybrid Benefit and the AKS Long Term
  Support plan. None of them can say when the phase changes or which license model they chose.
- **Gates**: #692 (support lifecycle on cost responses), #693 (license model and license
  entitlements), and #694 (scorer inputs). Downstream: core #2387-#2393, aws-public #512 and #513, azure-public #120, and
  flexera #44 to #46, and finfocus-action #179.

## First-Glance Unknowns

- [NEEDS CLARIFICATION: Can Flexera Technopedia supply support dates for managed-service versions?
  The input spike rshade/finfocus-plugin-flexera#42 is open with no verdict.]
- [NEEDS CLARIFICATION: Which providers and plugins would fill typed phase dates? Constitution II
  asks for cross-provider examples, and the issues' own "Before implementation" text adds a
  no-one-off rule.]
- [NEEDS CLARIFICATION: Is a separate lifecycle-source service an established pattern, or a new
  one that X and XIII make expensive?]
- [NEEDS CLARIFICATION: Can existing fields (`cost_breakdown`, `PriceOption`, `expires_at`) express
  any part of the phase prices without a new message?]
- [NEEDS CLARIFICATION: Does FOCUS already define a license or support-phase column?]
- [NEEDS CLARIFICATION: Who owns the support calendar when the pricing plugin's boundary forbids
  embedding one (aws-public "Data Source of Truth", azure-public "no bulk catalog embedding")?]
