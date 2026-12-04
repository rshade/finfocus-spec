# Decision: Where Support-Lifecycle Data Lives in the Spec

- **Slug**: support-lifecycle-placement
- **Decided**: 2026-12-04
- **Verdict**: go (Option C, staged)
- **Artifacts reviewed**: intake.md, research.md, problem.md, concept.md

## Scorecard

| Criterion | Rating | Justification |
|-----------|--------|---------------|
| Problem validity | strong | Two plugins already price by phase and by license model, but cannot report either in typed form (aws-public PR 520 and 521, azure-public `aks.go` and `cost.go`). |
| Evidence strength | adequate | The in-repo and plugin evidence is high and cited. The external date-source evidence is low (flexera#42 has no verdict; endoflife.date was not fetched). The verdict admits only what the high-confidence evidence supports, and defers the rest. |
| Value vs. inaction | strong | Thirteen downstream issues are blocked, and inaction pushes plugins toward forbidden `metadata` stand-ins. |
| Feasibility / appetite | strong | The first stage is medium, the size of #647 (26 files), and uses established side-list and held-field patterns. |
| Strategic fit | strong | Every admitted field has two fillers (II). The spec only stores values (III). It uses established patterns (X) and keeps the SDK cost proportionate (XIII). Core gets no provider logic. |
| Risk posture | adequate | Concept.md names the risks: product and version must be catalog-lookup keys, a tagged phase can conflict with a catalog date, and `PriceOption.model` is already the pricing model. The first is a hard requirement on #692. The other two belong to the stages that meet them. |

## Verdict & Rationale

**Go on Option C.** Support-lifecycle data lives **on the cost responses**, as a typed record on
`GetProjectedCostResponse` and `EstimateCostResponse` at the next free tags. Pricing plugins fill
it.

1. **Ships now (#692)**: the current support phase, the monthly cost of each phase the plugin can
   price, the product and version in a form a catalog can look up, and the source. Both
   aws-public and azure-public fill all of these today. They come from a declared tag and the
   price list, never inferred from the presence of a price.
2. **Held by comment**: phase start and end dates. They ship when **two date sources** exist,
   for example aws-public#512 and azure-public#120 calendars, or one pricing plugin plus one
   lifecycle source. Until then, the #692 check that "`current_phase` matches the window containing
   now" waits with them, and #2389 and #2390 stay blocked.
3. **Deferred service**: a price-free lifecycle-source service, on the `UsageSourceService`
   pattern, is added only when a catalog source is confirmed: flexera#42 returns "go", or an
   endoflife.date-backed plugin is filed. It fills the same record's dates through a core join
   keyed on the plugin-supplied product and version. Core never maps provider products itself.
4. **License model (#693)**: a typed license-model enum on the same two cost responses (both
   plugins fill it). The price of the other model reuses `PriceOption` before any new field is
   added. The license entitlements RPC is **parked** until a second source of license position
   exists besides Flexera (flexera#43).
5. **Rejected**: `metadata` keys (Option D) and a service-only design (Option B, which has zero
   implementers today and still needs Option A's record for prices).

Evidence strength is `adequate` rather than `strong`, because the date sources are unconfirmed.
That is why the dates and the service are deferred behind named triggers instead of being decided
now.

## If needs-clarification

Not applicable. The open questions below gate the deferred stages, not the first stage.

## If go — Handoff to `/speckit-specify`

The handoff goes to **#692**, together with #693 and #694. Their own plans require one design
spec covering all three ("Design the ITAM changes together"). This assessment does not run
`/speckit-specify`: the spike's deliverable is the decision, and the specification is #692's work.

- **Problem**: plugins price by support phase and license model but cannot report either in typed
  form, so hosts cannot warn before a price change or show the license choice.
- **Chosen approach**: Option C, stage 1. A support-lifecycle record (phase, per-phase monthly
  cost, product, version, source) and a license-model enum on both cost responses. Dates are held
  by comment.
- **In scope / out of scope**:
  - In: the record, the enum, validators, mock, conformance, and the TS SDK.
  - Out: dates, the lifecycle-source service, the entitlements RPC, new other-license-model price
    doubles, and any date source.
- **Success metrics**: every shipped field has two fillers. #692 starts without waiting on
  flexera#42. #694 reads the phase from the cost response.
- **Carried-forward open questions**:
  - [NEEDS CLARIFICATION: flexera#42 verdict (dates trigger and service trigger).]
  - [NEEDS CLARIFICATION: will the aws-public and azure-public owners accept embedded support
    calendars (dates trigger)?]
  - [NEEDS CLARIFICATION: is an endoflife.date-backed lifecycle-source plugin wanted (service
    trigger)?]
  - [NEEDS CLARIFICATION: a second license-position source besides Flexera (entitlements
    trigger)?]
  - [NEEDS CLARIFICATION: when dates ship, which wins when a declared tag and a catalog date
    disagree?]
