# Data Model: Estimate Cost Component Breakdown

## EstimateCostResponse.cost_breakdown

| Property | Value |
|----------|-------|
| Wire name | `cost_breakdown` |
| Field number | 16 |
| Type | `map<string, double>` |
| Compared with | `cost_monthly` (field 2) |
| Empty | Not supplied. Not a zero total. |
| Max entries | 32 |
| Key | 1-64 bytes, `[a-z][a-z0-9_]*` |
| Value | Finite and `>= 0` |
| Sum tolerance | `max(0.01, 0.001 × cost_monthly)` |
| Dry-run | Not applicable on this message |

## Relationship to other estimate fields

- `cost_monthly` stays the selected total. The map is not added to it.
- `price_options` (field 6) lists other prices. It is not compared with the map.
- `region_prices` (field 7) lists other regions. It is not compared with the map.
- License and support fields stay advisory and are not compared with the map.

## Projected cost

`GetProjectedCostResponse.cost_breakdown` (field 15) keeps its comparison with
`cost_per_month` and its dry-run exclusion. The two messages share the rule and the
sentinel values. They do not share a dry-run flag.

## Validation states

| Input | Result |
|-------|--------|
| Nil or empty map | Valid |
| Matching finite non-negative entries | Valid |
| Sum outside tolerance | `ErrCostBreakdownSumMismatch` |
| Bad key | `ErrCostBreakdownInvalidKey` |
| NaN, infinite, or negative amount | `ErrCostBreakdownInvalidValue` |
| More than 32 entries | `ErrCostBreakdownTooManyEntries` |
| Non-empty map and projected dry-run | `ErrCostBreakdownWithDryRun` |
| Non-finite total with a non-empty map | `ErrCostBreakdownSumMismatch` |
