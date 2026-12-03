# Contract: Go SDK

## `sdk/go/testing` (package `testing`, imported as `plugintesting`)

```go
// ErrInvalidCostProvenance reports a CostProvenance value outside the defined set.
var ErrInvalidCostProvenance = errors.New("invalid cost provenance")

// IsValidCostProvenance reports whether p is UNSPECIFIED, BILLED, or ESTIMATED.
func IsValidCostProvenance(p pbc.CostProvenance) bool

// ValidateCostProvenance returns nil for a defined value, otherwise an error
// wrapping ErrInvalidCostProvenance that names the number.
func ValidateCostProvenance(p pbc.CostProvenance) error
```

`ValidateActualCostResult` (and so `ValidateActualCostResponse`) applies it when the value is
non-zero.

Conformance: `RPCCorrectness_GetActualCostProvenance`, `CategoryRPCCorrectness`,
`ConformanceLevelStandard`, listed in `RPCCorrectnessTests()`.

`MockPlugin.ActualCostProvenance pbc.CostProvenance`: when non-zero, set on every generated
actual-cost result (paged and batch paths). Zero leaves results unchanged.

## `sdk/go/pluginsdk`

```go
// ErrInvalidCostProvenance aliases plugintesting.ErrInvalidCostProvenance.
var ErrInvalidCostProvenance = plugintesting.ErrInvalidCostProvenance

// IsValidCostProvenance reports whether p is a defined CostProvenance value.
func IsValidCostProvenance(p pbc.CostProvenance) bool

// WithActualCostResultProvenance sets result.provenance. It does not validate;
// ValidateActualCostResponse does.
func WithActualCostResultProvenance(p pbc.CostProvenance) ActualCostResultOption

// ActualCostProvenance returns a result's provenance for host ranking. A nil
// result and an undefined value return COST_PROVENANCE_UNSPECIFIED; each distinct
// undefined value is logged once per process, up to 64 values.
func ActualCostProvenance(result *pbc.ActualCostResult) pbc.CostProvenance
```

`ValidateActualCostResponse` rejects an undefined value as
`results[<i>].provenance: invalid cost provenance <n>` (wraps `ErrInvalidCostProvenance`).

Internal: `unknownValueWarner` replaces 606's `unknownCapabilitiesSeen` /
`unknownCapabilitiesTracked` globals; `RequestedCapability` behavior and log text are unchanged.
