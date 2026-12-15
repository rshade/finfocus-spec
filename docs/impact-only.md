# Impact-only actual costs

A carbon plugin can report an observation without supplying a price. For example, this bucket
from a custom provider carries 8 grams of estimated carbon dioxide equivalent.

```json
{
  "timestamp": "2026-01-01T00:00:00Z",
  "source": "custom",
  "costNotReported": true,
  "impactMetrics": [{
    "kind": "METRIC_KIND_CARBON_FOOTPRINT",
    "value": 8,
    "unit": "gCO2e",
    "provenance": "COST_PROVENANCE_ESTIMATED"
  }]
}
```

Hosts must exclude marked rows from money totals and continue looking for a monetary source.
The cost field must be zero and the row must carry at least one observation.
An absent or false marker preserves the original meaning of zero as a reported price.

A metric has its own provenance, independent of any price. For the same resource, window, metric
kind and unit, prefer BILLED, then UNSPECIFIED, then ESTIMATED. Break ties by plugin priority.
Readers treat unknown provenance as unspecified. Validators reject unknown values from producers.

Keep account-level GetCarbonEmissions data separate from resource observations. An account
can cover many resources. Ranking these records against individual resources or adding the two
sets together would misrepresent their coverage.
