# Contract: Estimate cost_breakdown

## Proto

`EstimateCostResponse.cost_breakdown` is field 16, `map<string, double>`.

An empty map is omitted on the wire. A populated map round-trips. Older readers skip
field 16.

## Shared rule

`testing.ValidateCostBreakdown(breakdown, total, totalName, isDryRun) error`

| Argument | Estimate | Projected |
|----------|----------|-----------|
| total | `cost_monthly` | `cost_per_month` |
| totalName | `cost_monthly` | `cost_per_month` |
| isDryRun | `false` | `dry_run_result != nil` |

Sentinels, also aliased from `pluginsdk`:

- `ErrCostBreakdownTooManyEntries`
- `ErrCostBreakdownInvalidKey`
- `ErrCostBreakdownInvalidValue`
- `ErrCostBreakdownSumMismatch` (text remains `cost_breakdown does not sum to cost_per_month`)
- `ErrCostBreakdownWithDryRun`

Plugin checkers prefix the error with `EstimateCostResponse:` or
`GetProjectedCostResponse:`. The conformance estimate checker returns the shared
error without that prefix. `errors.Is` matches the sentinel on both.

## Builders and mock

- `pluginsdk.WithEstimateCostBreakdown` copies with `maps.Clone`. Nil and empty leave
  the field unset. The option does not validate.
- `MockPlugin.EstimateCostBreakdown` holds weights scaled to `cost_monthly`. Invalid
  weights return `codes.FailedPrecondition`. The batch estimate path returns the
  same response message, so the map is included there without a new batch field.

## TypeScript

Generated `EstimateCostResponse.costBreakdown` is `{ [key: string]: number }`. The
client test reads `compute` and `root_volume` and checks that they sum to
`costMonthly`.
