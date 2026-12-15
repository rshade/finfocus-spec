# Quickstart: Estimate Cost Component Breakdown

## Report components on an estimate

```go
resp := pluginsdk.NewEstimateCostResponse(
    pluginsdk.WithEstimateCost("USD", 8.392),
    pluginsdk.WithEstimateCostBreakdown(map[string]float64{
        "compute":     7.592,
        "root_volume": 0.80,
    }),
)
if err := pluginsdk.ValidateEstimateCostResponse(resp); err != nil {
    return nil, err
}
```

`WithEstimateCostBreakdown` copies the map. Check the finished response, because the
sum depends on `cost_monthly`.

## Read a specific failure

```go
if errors.Is(err, pluginsdk.ErrCostBreakdownSumMismatch) {
    // Components do not add up to cost_monthly.
}
```

The same sentinel is returned for a projected response whose components miss
`cost_per_month`. Projected dry-run responses still return
`pluginsdk.ErrCostBreakdownWithDryRun`.

## Focused tests

```bash
go test ./sdk/go/pluginsdk/ -count=1 -run 'CostBreakdown|WithEstimateCostBreakdown'
go test ./sdk/go/testing/ -count=1 -run 'CostBreakdown|EstimateCostBreakdown'
```

Regenerate bindings with `make generate` after any proto edit. Do not hand-edit
`sdk/go/proto/` or `sdk/typescript/**/generated/`.
