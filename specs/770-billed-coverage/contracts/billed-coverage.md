# Contract: Billed Coverage

Field rules and errors are in [data-model.md](../data-model.md).

## Go

```go
// sdk/go/testing (the shared rule)
func ValidateBilledCoverage(resp *pbc.GetActualCostResponse) error
func ValidateBilledCoveragePages(pages []*pbc.GetActualCostResponse) error
type BilledDay struct {
    Day     time.Time
    Results []*pbc.ActualCostResult
}
func KeepableBilledDays(pages []*pbc.GetActualCostResponse) ([]BilledDay, error)

// sdk/go/pluginsdk (what plugins and hosts import)
func WithBilledCoverage(coverage *pbc.BilledCoverage) ActualCostResponseOption
func ValidateBilledCoveragePages(pages []*pbc.GetActualCostResponse) error
type BilledDay = plugintesting.BilledDay
func KeepableBilledDays(pages []*pbc.GetActualCostResponse) ([]BilledDay, error)
func ShouldReplaceActualCost(stored, incoming pbc.CostProvenance) bool
```

`ValidateActualCostResponse` in both packages calls `ValidateBilledCoverage` when coverage is set.

## TypeScript (`@rshade/finfocus-client`)

```typescript
interface BilledDay { day: Date; results: ActualCostResult[] }
function validateBilledCoverage(response: GetActualCostResponse): void
function validateBilledCoveragePages(pages: GetActualCostResponse[]): void
function keepableBilledDays(pages: GetActualCostResponse[]): BilledDay[]
function shouldReplaceActualCost(stored: CostProvenance, incoming: CostProvenance): boolean
```

Validators throw `ValidationError`.

## Python (`finfocus.plugin.validation`)

`validate_actual_response(resp)` applies the single-response rules. `validate_actual_pages(pages)` applies the page
rules. Both raise `ValidationError`.

## Conformance

`RPCCorrectness_GetActualCostBilledCoverage`, Standard. Skips, as a passing result whose details start with
`skipped:`, for a plugin that sets no coverage.

## Mock

`MockPlugin.ActualCostBilledCoverage bool`: answer one `BILLED` result per whole UTC day in the window, with matching
coverage.
