# Data Model: Impact Metrics on Recommendation Impact

## RecommendationImpact (existing message, two new fields)

| Field | Number | Type | Meaning |
|-------|--------|------|---------|
| `current_impact_metrics` | 9 | `repeated ImpactMetric` | The resource's metrics now, over `projection_period` |
| `projected_impact_metrics` | 10 | `repeated ImpactMetric` | The same metrics after the recommendation is applied |

Fields 1 to 8 are unchanged.

## ImpactMetric (existing, unchanged)

| Field | Type | Rule on recommendation impact |
|-------|------|-------------------------------|
| `kind` | `MetricKind` | CARBON_FOOTPRINT, ENERGY_CONSUMPTION, or WATER_USAGE |
| `value` | `double` | Finite and >= 0; 0 is a real zero |
| `unit` | `string` | Exactly the kind's canonical unit |

## Canonical units

| Kind | Unit |
|------|------|
| `METRIC_KIND_CARBON_FOOTPRINT` | `gCO2e` |
| `METRIC_KIND_ENERGY_CONSUMPTION` | `kWh` |
| `METRIC_KIND_WATER_USAGE` | `L` |

## List rules

- An entry must be present (not null).
- A kind appears at most once per list; the same kind in both lists is the comparison case.
- Either list may be empty (unknown). A kind in one list only means no comparison for that kind.
- The lists are never summed, compared with each other, or compared with the money fields.

## Errors

| Sentinel | Raised when |
|----------|-------------|
| `ErrRecommendationImpactMetricNil` | An entry is null |
| `ErrRecommendationImpactMetricInvalidKind` | Kind is UNSPECIFIED or undefined |
| `ErrRecommendationImpactMetricInvalidValue` | Value is negative, NaN, or infinite |
| `ErrRecommendationImpactMetricInvalidUnit` | Unit is not the kind's canonical unit |
| `ErrRecommendationImpactMetricDuplicateKind` | A kind repeats within one list |

Messages read `<list>[<index>]: <sentinel text>: got <value>`, for example
`projected_impact_metrics[1]: ...: got kind METRIC_KIND_CARBON_FOOTPRINT twice`.
