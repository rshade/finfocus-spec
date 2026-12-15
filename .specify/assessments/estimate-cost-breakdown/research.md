# Idea Research: Estimate cost component breakdown

- **Slug**: estimate-cost-breakdown
- **Created**: 2026-12-14
- **Evidence confidence (overall)**: high

No pages were fetched. The user asked for local sources only.

## Users & Demand

- Plugin authors who already split a projected monthly cost into components cannot do
  the same on a pre-deployment estimate. Hosts then have to parse free text.
  — [source: proto/finfocus/v1/costsource.proto GetProjectedCostResponse.cost_breakdown
  comment, and the EstimateCostResponse comment that held field 16+] (confidence: high)
- ROADMAP.md lists the change as a small proposed feature for issue #734.
  — [source: ROADMAP.md] (confidence: high)

## Prior Art

- specs/053-projected-cost-breakdown added map<string, double> cost_breakdown = 15 on
  GetProjectedCostResponse. The rules are at most 32 lowercase snake_case keys, finite
  non-negative values, and a sum within max(0.01, 0.001 * cost_per_month). A dry-run
  projected response must leave the map empty. The conformance harness does not apply
  that rule; only pluginsdk.ValidateGetProjectedCostResponse does.
  — [source: specs/053-projected-cost-breakdown/plan.md, sdk/go/pluginsdk/validation.go] (confidence: high)
- Later advisory lists (price options, region prices) were explicitly not compared
  with the breakdown. — [source: costsource.proto PriceOption comment] (confidence: high)

## Market & Context

- Doing nothing leaves estimate consumers with a single monthly total. Component names
  stay inside billing text on the projected path only.
  — [source: GetProjectedCostResponse.cost_breakdown comment] (confidence: high)

## Data & Constraints

- CONTEXT.md forbids calculating tiered prices, amortization, or committed-use discounts.
  The breakdown carries upstream numbers. The existing sum check compares those numbers
  with the total the plugin already supplied. It does not price the resource.
  — [source: CONTEXT.md Technical Boundaries] (confidence: high)
- EstimateCostResponse fields 1 through 15 are already assigned. The held comment names
  field 16 or later. — [source: costsource.proto before this change] (confidence: high)
- Adding a proto field regenerates Go and TypeScript bindings. — [source: AGENTS.md] (confidence: high)

## Evidence Against the Idea

- A second copy of the rule could drift from the projected rule and reject a breakdown
  one path accepts. Sharing one rule removes that risk. — [source: issue direction and
  the 053 note that the harness did not check the map] (confidence: high)
- Requiring every estimate to include a breakdown would break plugins that only know a
  total. The projected field treats an empty map as "no breakdown", not zero.
  — [source: costsource.proto cost_breakdown comment] (confidence: high)

## Gaps & Open Questions

- The dry-run question is closed by the message shape: EstimateCostResponse has no
  dry-run result. The projected exclusion stays on the projected response.
- The comparison total is cost_monthly, because that is the estimate's monthly total.

## Sources

- Local files only. No URL was fetched.
