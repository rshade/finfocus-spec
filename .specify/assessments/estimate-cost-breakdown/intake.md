# Idea Intake: Estimate cost component breakdown

- **Slug**: estimate-cost-breakdown
- **Created**: 2026-12-14
- **Source**: pasted text (GitHub issue #734, already claimed)
- **Type**: improvement

## Idea (as captured)

feat(proto): add optional cost_breakdown map to EstimateCostResponse.

Fill held field 16+ on EstimateCostResponse (proto/finfocus/v1/costsource.proto) with
map<string, double> cost_breakdown matching GetProjectedCostResponse.cost_breakdown (field 15).

Scope: proto addition, validation, Go and TypeScript SDK parity, conformance coverage,
and a documentation update.

Boundary check (CONTEXT.md): OK. Carries an upstream-supplied component breakdown.
No financial math.

Additional direction recorded with the request: reuse the projected breakdown validation
and sentinels as a shared rule in sdk/go/testing, with pluginsdk aliasing. Apply it to
both estimate validators against cost_monthly. Preserve projected dry-run semantics.
Clone maps. Proto first, then generate. Do not hand-edit generated files.

## Restated

A pre-deployment cost estimate should be able to name the monthly cost of each component,
using the same component rules the projected-cost response already uses.

## Origin & Context

- **Raised by**: roadmap issue #734, tier roadmap/future, title scope proto
- **Trigger**: EstimateCostResponse held field 16 or later for a breakdown that
  GetProjectedCostResponse already ships as field 15 (specs/053-projected-cost-breakdown,
  ROADMAP.md proposed feature)

## First-Glance Unknowns

- Whether an estimate, which has no dry-run result, still rejects a breakdown on dry-run
- Whether the sum is compared with cost_monthly or with cost_per_month
- Whether conformance should require every plugin to send a breakdown
