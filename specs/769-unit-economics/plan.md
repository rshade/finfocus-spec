# Unit cost and software carbon intensity implementation

Add repeated UnitCost and SciMetric fields to scoped actual rows. Retain the original
functional-unit label and its definition. Multiple measures can describe one row.
Resource-level ActualCostResult support is optional and outside this scoped change.

Use additive messages and check the row currency and SCI numerator. Do not derive
ratios, reconcile totals, convert currencies or infer functional-unit descriptions.

Use additive protobuf changes and generated Go, TypeScript and Python bindings.
Keep provider detection optional and share validator behavior with conformance.
Check compatibility against main and measure allocations on valid records.
