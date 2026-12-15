# Concept: Estimate cost component breakdown

- **Slug**: estimate-cost-breakdown
- **Created**: 2026-12-14
- **Recommended option**: Same map, one shared rule

## Options

### Option A — Same map, one shared rule

- **Sketch**: The estimate gains the same optional named-component map the projected
  response already has. One rule checks both. The estimate compares the sum with its
  monthly total. The projected response keeps its dry-run exclusion. An empty map
  means the plugin did not supply a split.
- **Appetite**: small
- **Trade-offs**: Plugin authors learn one rule. The SDK must alias the existing
  error identities so current projected checks keep working. The work touches the
  proto and both SDKs.
- **Rabbit holes**: Rewriting the projected validator's hot path, judging breakdown
  values in conformance, or summing the map into the monthly total.

### Option B — Estimate-only copy of the rule

- **Sketch**: Add the map and a separate checker that only the estimate path calls.
  Leave the projected checker where it is.
- **Appetite**: small
- **Trade-offs**: Smaller diff on the projected path. Two copies will drift the
  first time a limit or a tolerance changes.
- **Rabbit holes**: Keeping the error text identical by hand.

### Option C — Do nothing

- **Sketch**: Leave the held comment in place. Hosts keep a single monthly total
  on estimates.
- **Appetite**: small
- **Trade-offs**: No compatibility risk. The gap the roadmap already accepted stays open.
- **Rabbit holes**: None.

## Recommendation

Option A. The goals are parity with the projected breakdown and one rule, and the
appetite is a single field plus the checkers and docs that every proto field in
this repo already requires. Option C leaves the stated gap. Option B meets the
field goal and fails the "one rule" goal.

## Out of Scope (for the recommended option)

- Computing component prices or discounts
- A new dry-run field on the estimate
- A conformance check that fails a plugin for omitting the map
- Changing projected dry-run behavior

## Assumptions to Validate

- Field 16 is free on EstimateCostResponse
- Empty stays "not supplied", including a zero monthly total
- The tolerance numbers stay max(0.01, 0.001 times the monthly total)
- Callers that match today's projected error identities still match them
