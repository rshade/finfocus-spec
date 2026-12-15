# Impact-only actual cost (#725)

As a host, I must distinguish unreported money from a reported zero and compare impact
observations independently of cost. Clarification was unnecessary given the compatibility requirement.

- FR1. Preserve double cost and add cost_not_reported at 11. False preserves reported zero.
  A marker works per bucket, unlike a capability, and avoids breaking Go callers with optional cost.
- FR2. Marked rows must carry zero cost and at least one non-nil impact metric.
  Both Go validators and Standard conformance must reject violations and unknown metric provenance.
- FR3. ImpactMetric field 4 reuses CostProvenance. Omission means unspecified.
  Hosts rank billed above unspecified above estimated within matching scopes, windows, kinds and units.
  Hosts skip marked rows in money totals. Readers in both SDKs must tolerate unknown values.
- FR4. Mock responses must support impact-only rows and preserve legacy defaults.

Success requires backward compatibility, zero allocations on valid metric-free validation,
and tests for a reported zero, marked results, unknown provenance and invalid combinations.
