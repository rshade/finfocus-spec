# Research: Estimate Cost Component Breakdown

## Decision: Field 16, same map type

- **Decision**: `map<string, double> cost_breakdown = 16` on `EstimateCostResponse`.
- **Rationale**: The held comment named field 16 or later. Fields 1 through 15 are
  taken. The projected field is the same map type at field 15.
- **Alternatives considered**: A new message type. Rejected. Callers already know the
  projected map, and a second shape would split the rule.

## Decision: One rule in sdk/go/testing

- **Decision**: `ValidateCostBreakdown(breakdown, total, totalName, isDryRun)` owns
  the limits, the key check, the value check, the tolerance, and the dry-run
  rejection. `pluginsdk` aliases the five sentinels. The sum-mismatch detail names
  `cost_per_month` or `cost_monthly`. The sentinel text stays
  `cost_breakdown does not sum to cost_per_month` so existing `errors.Is` checks and
  the projected example output stay stable.
- **Rationale**: Spec 053 left the rule in `pluginsdk`, which the testing package
  cannot import. Estimate conformance has to call the same function. Aliasing keeps
  plugin callers on `pluginsdk.ErrCostBreakdown*`.
- **Alternatives considered**: A copied function in each package. Rejected. The two
  copies would drift.

## Decision: Where the wrap lives

- **Decision**: `validateProjectedCostBreakdown` and `validateEstimateCostBreakdown`
  hold the `fmt.Errorf` prefix. The public validators only call them when
  `len(breakdown) > 0`.
- **Rationale**: An inline wrap in the public validator grows its stack frame. The
  same split is already used for price options and region prices.
- **Alternatives considered**: Leaving the projected wrap inline. Rejected once the
  rule moved, because the prefix would have been split from the rule.

## Decision: Estimate has no dry-run exclusion

- **Decision**: Estimate callers pass `isDryRun=false`. Projected callers pass
  `dry_run_result != nil`.
- **Rationale**: `EstimateCostResponse` has no dry-run field. Applying the exclusion
  there would reject breakdowns that have nowhere else to go.
- **Alternatives considered**: Adding a dry-run field. Out of scope.

## Decision: Conformance does not require the map

- **Decision**: `plugintesting.ValidateEstimateCostResponse` checks a non-empty map
  and accepts an empty one. No new standard scenario fails a plugin for omitting it.
- **Rationale**: The map is optional. Requiring it would fail every current plugin.
- **Alternatives considered**: A standard check that the mock's configured weights
  round-trip. Covered by harness tests instead of the shared suite, matching spec 053.

## Decision: Mock scales weights

- **Decision**: `MockPlugin.EstimateCostBreakdown` stores weights. The mock scales
  them to `cost_monthly` with the existing `scaleCostBreakdown` helper and returns a
  new map. Invalid weights return `FailedPrecondition`.
- **Rationale**: That is how `ProjectedCostBreakdown` stays valid without each test
  knowing the mock's monthly total.
- **Alternatives considered**: Copying the weights unchanged. Rejected. They would
  fail the sum rule unless the test set them equal to the computed total.

## Decision: Non-finite monthly total

- **Decision**: When the map is non-empty and the total is NaN or infinite, the rule
  returns `ErrCostBreakdownSumMismatch`. The projected validator still rejects a
  non-finite `cost_per_month` before the breakdown call, so its error text is unchanged.
- **Rationale**: A NaN comparison does not fail the tolerance check. The estimate
  validator does not pre-check `cost_monthly`. The mismatch sentinel is the honest
  result: the components cannot equal a non-finite total.
- **Alternatives considered**: A new sentinel. Rejected. The issue says to reuse the
  existing sentinels.
