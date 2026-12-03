# Contract: Proto

`proto/finfocus/v1/costsource.proto`

```proto
// CostProvenance says who produced an actual-cost number. It does not say whether
// the billing period is closed; FOCUS BillingPeriod status carries that.
enum CostProvenance {
  // Not stated. Results from plugins built before this field carry this value.
  COST_PROVENANCE_UNSPECIFIED = 0;

  // Read from the provider's billing data, including a billing period that is
  // still open.
  COST_PROVENANCE_BILLED = 1;

  // Computed by the plugin, for example list price times usage or runtime.
  COST_PROVENANCE_ESTIMATED = 2;
}

message ActualCostResult {
  // ... fields 1-9 unchanged ...

  // provenance says whether this result's cost came from billing data or was
  // computed by the plugin. OPTIONAL; unset means COST_PROVENANCE_UNSPECIFIED.
  // Each result carries its own value, so one response may mix them (for
  // example billed days followed by an estimate for today).
  //
  // Hosts ranking results for one resource from several plugins SHOULD prefer
  // BILLED, then UNSPECIFIED, then ESTIMATED, and use plugin priority to break
  // ties within a rank. An ESTIMATED result lets the host keep asking later
  // plugins for the same resource, whatever fallback_hint says. source is free
  // text and MUST NOT be parsed for provenance.
  //
  // Plugins that read the provider's billing data set BILLED. Plugins that
  // compute cost from list prices set ESTIMATED.
  CostProvenance provenance = 10;
}
```

Compatibility: a new enum and a new field number; `buf breaking` against `main` stays clean.
