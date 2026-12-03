# Data Model: Billed or Estimated Actual Cost

## CostProvenance (enum, new)

| Value | Number | Meaning |
| --- | --- | --- |
| `COST_PROVENANCE_UNSPECIFIED` | 0 | Not stated. Default, and the meaning of every result from a plugin built before this field |
| `COST_PROVENANCE_BILLED` | 1 | Read from the provider's billing data, including an open billing period |
| `COST_PROVENANCE_ESTIMATED` | 2 | Computed by the plugin, for example list price times usage or runtime |

Host ranking for results of one resource: BILLED > UNSPECIFIED > ESTIMATED. Plugin priority
breaks ties within a rank. An ESTIMATED result lets the host keep asking later plugins, whatever
the response's `fallback_hint`.

## ActualCostResult (existing, one field added)

| Field | Number | Type | Rule |
| --- | --- | --- | --- |
| `provenance` | 10 | `CostProvenance` | Optional. Must be one of the three values above |

Every other field keeps its meaning. `source` stays free text and is not a provenance signal.

## Validation

- `ValidateCostProvenance(p)`: nil for 0, 1, 2; otherwise an error wrapping
  `ErrInvalidCostProvenance` with text `invalid cost provenance <n>`.
- `pluginsdk.ValidateActualCostResponse`: `results[<i>].provenance: invalid cost provenance <n>`.
- Harness `ValidateActualCostResponse`: `result[<i>]: provenance: invalid cost provenance <n>`.
- Results are checked in order; the first failing result is reported.

## Reading

- `ActualCostProvenance(result)`: nil result → UNSPECIFIED; defined value → itself; any other
  value → UNSPECIFIED, with one warning per distinct value per process (at most 64 values logged).

## Unchanged

- `GetActualCostResponse.fallback_hint`, `BatchCostResponse`, `ActualCostData`, FOCUS records.
