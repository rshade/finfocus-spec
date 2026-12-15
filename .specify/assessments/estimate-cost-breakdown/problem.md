# Problem Definition: Estimate cost component breakdown

- **Slug**: estimate-cost-breakdown
- **Created**: 2026-12-14
- **Inputs used**: intake.md | research.md

## Problem Statement

A host that asks what a resource would cost before deployment receives one monthly
total. When that total is made of several components, the host cannot see which
component costs what, even though the same host can see that split on a projected
cost for a resource that already exists.

## Affected Users & Stakeholders

- **Users**: plugin authors who know component prices, and hosts that explain an
  estimate to a person — they can show a split for projected cost and only a total
  for an estimate
- **Stakeholders**: spec maintainers — a second, divergent rule would make the two
  responses disagree about the same map

## Goals

- A pre-deployment estimate can name each component's monthly cost
- A component list that does not add up to the estimate total is rejected
- An estimate with no component list stays valid
- Projected-cost breakdown behavior, including the dry-run exclusion, stays as it is

## Non-Goals

- Pricing the components inside the SDK
- Comparing the component list with alternative prices or other-region prices
- Requiring every plugin to send a component list
- Adding a dry-run result to the estimate message

## Success Metrics

- A host can read each named component on an estimate that supplies them
  (baseline: the estimate has no component list)
- An estimate whose components miss the monthly total by more than the existing
  tolerance is rejected (baseline: no such check, because the field does not exist)
- An estimate with no components is still accepted (baseline: all current estimates)
- A projected dry-run response that includes components is still rejected
  (baseline: already rejected)

## Cost of Inaction

Hosts keep guessing components from free text on the estimate path, or they show
only the total. The held field stays unused while the projected response already
has the map.

## Open Questions

- None that block specification. The comparison total is the estimate's monthly
  total. Dry-run rejection stays on the projected response only.
