# Contract: Split Charges

Field rules and errors are in [data-model.md](../data-model.md).

## Proto

```protobuf
message ActualCostResult {
  // ...
  SplitCharge split_charge = 12;
}

message SplitCharge {
  string charge_id = 1;
  double charge_cost = 2;
  google.protobuf.Timestamp charge_start = 3;
  google.protobuf.Timestamp charge_end = 4;
  string method = 5;
}
```

The message comment states these rules.

For plugins:

- Divide the charge by any method. All shares, across every day and resource, total `charge_cost`.
- Put any rounding remainder on a share.
- Date a share on a UTC day that overlaps the charge's period. A charge that starts at 08:00 UTC can have a share dated
  at midnight of that day.
- Give a share the same amount whatever window, page size, or batch is asked for, unless the provider corrects the charge.
- Never return both the charge and its shares.
- Mark shares of a charge that was billed `BILLED`, and shares of a predicted charge `ESTIMATED`.
- Don't declare a day settled while a charge with a share on it can still change.

For hosts:

- Add `cost` to totals, never `charge_cost`.
- Don't interpret `method`.
- Don't drop a cost because its marking breaks a rule.

The `BilledCoverage` comment also says that a billed result's stated charge period is inside its UTC day.

## Go

```go
// sdk/go/testing (the rules)
func ValidateSplitCharges(results []*pbc.ActualCostResult) error
func ValidateCompleteSplitCharges(results []*pbc.ActualCostResult) error

// sdk/go/pluginsdk (what plugins and hosts import)
func WithActualCostResultSplitCharge(charge *pbc.SplitCharge) ActualCostResultOption
func ValidateSplitCharges(results []*pbc.ActualCostResult) error
func ValidateCompleteSplitCharges(results []*pbc.ActualCostResult) error
```

`pluginsdk` re-exports the five error values. `KeepableBilledDays` keeps its signature.

## TypeScript (`@rshade/finfocus-client`)

```typescript
function validateSplitCharges(results: readonly ActualCostResult[]): void
function validateCompleteSplitCharges(results: readonly ActualCostResult[]): void
```

Both throw `ValidationError`. `keepableBilledDays` applies the new rules; `validateBilledCoveragePages` does not.

## Python (`finfocus.plugin.split_charge`)

`validate_split_charges(results)` and `validate_complete_split_charges(results)` raise `ValidationError`.

## Conformance

`RPCCorrectness_GetActualCostSplitCharges`, Standard. Skips, as a passing result whose details start with `skipped:`,
when the plugin returns neither shares nor billed coverage, or does not answer the requested window.

## Mock

`MockPlugin.ActualCostSplitCharge bool`: add one share of a monthly fee for each whole UTC day in the window.
